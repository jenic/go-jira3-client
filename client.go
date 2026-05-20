package jira

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// Core client types and shared search models in this file define the reusable Jira transport layer.

// Client is a minimal Jira REST v3 client.
type Client struct {
	baseURL    string
	hc         *http.Client
	headers    map[string]string
	authHeader string
	logPrefix  string
	beginWork  func() func()
	opts       options
}

// Config configures a reusable Jira REST v3 client.
type Config struct {
	// BaseURL is the Jira Cloud base URL, such as https://example.atlassian.net.
	BaseURL string
	// HTTPClient overrides the default transport. When nil, NewClient creates one from the timeout and proxy settings below.
	HTTPClient *http.Client
	// Headers are merged into every request after the default Accept header and before any per-request overrides.
	Headers map[string]string
	// AuthHeader is written to the Authorization header on every request.
	AuthHeader string
	// UserAgent is used only when Headers does not already provide a User-Agent value.
	UserAgent string
	// LogPrefix is used in debug logging output. It defaults to "jira" when empty.
	LogPrefix string
	// Timeout controls the default HTTP client timeout when HTTPClient is nil.
	Timeout time.Duration
	// DisableHTTP2 disables HTTP/2 on the default transport when set.
	DisableHTTP2 bool
	// ProxyURL overrides environment proxy settings for the default transport when non-empty.
	ProxyURL string
	// MaxResults supplies the package-level default page size for endpoints that support it.
	MaxResults int
	// Retries controls how many retry attempts are made after the initial request for retryable failures.
	Retries int
	// AttachmentAllowHosts extends the host allowlist used by DownloadAttachment.
	AttachmentAllowHosts []string
	// UnsafeAllowRawPathSegments preserves legacy raw path segment handling. By default caller-supplied path segments are escaped.
	UnsafeAllowRawPathSegments bool
	// AllowInsecureAttachmentDownloads permits HTTP attachment downloads even when BaseURL uses HTTPS.
	AllowInsecureAttachmentDownloads bool
	// BeginRequest is an optional hook invoked around each request attempt, typically for progress or tracing.
	BeginRequest func() func()
}

type options struct {
	maxResults           int
	retries              int
	attachmentAllowHosts []string
	unsafeRawPath        bool
	allowInsecureAttach  bool
}

const modulePath = "github.com/jenic/go-jira3-client"

// DefaultHTTPClient returns an HTTP client configured with sane Jira defaults.
func DefaultHTTPClient(timeout time.Duration, disableHTTP2 bool) *http.Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: !disableHTTP2}
	applyTestDialer(tr)
	return &http.Client{Timeout: timeout, Transport: tr}
}

// DefaultHTTPClientWithProxy allows forcing a specific proxy URL (overrides env).
func DefaultHTTPClientWithProxy(timeout time.Duration, disableHTTP2 bool, proxyURL string) *http.Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	tr := &http.Transport{ForceAttemptHTTP2: !disableHTTP2}
	if strings.TrimSpace(proxyURL) == "" {
		tr.Proxy = http.ProxyFromEnvironment
	} else {
		tr.Proxy = func(req *http.Request) (*url.URL, error) { return url.Parse(proxyURL) }
	}
	applyTestDialer(tr)
	return &http.Client{Timeout: timeout, Transport: tr}
}

// NewClient constructs a Jira client from explicit reusable configuration.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, errors.New("base url is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = DefaultHTTPClientWithProxy(cfg.Timeout, cfg.DisableHTTP2, cfg.ProxyURL)
	}
	auth := strings.TrimSpace(cfg.AuthHeader)
	if auth == "" {
		return nil, errors.New("auth header is required")
	}
	headers := map[string]string{}
	for k, v := range cfg.Headers {
		headers[k] = v
	}
	if _, ok := headers["User-Agent"]; !ok {
		if ua := strings.TrimSpace(cfg.UserAgent); ua != "" {
			headers["User-Agent"] = ua
		} else {
			headers["User-Agent"] = defaultUserAgent()
		}
	}
	return &Client{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		hc:         hc,
		headers:    headers,
		authHeader: auth,
		logPrefix:  strings.TrimSpace(cfg.LogPrefix),
		beginWork:  cfg.BeginRequest,
		opts: options{
			maxResults:           cfg.MaxResults,
			retries:              cfg.Retries,
			attachmentAllowHosts: append([]string{}, cfg.AttachmentAllowHosts...),
			unsafeRawPath:        cfg.UnsafeAllowRawPathSegments,
			allowInsecureAttach:  cfg.AllowInsecureAttachmentDownloads,
		},
	}, nil
}

// BasicAuthHeader returns an HTTP Basic Authorization header value.
func BasicAuthHeader(user, pass string) string {
	s := user + ":" + pass
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(s))
}

// do performs an HTTP request with auth and default headers.
func (c *Client) do(ctx context.Context, method, p string, q url.Values, body io.Reader, v any) error {
	return c.doWithRetry(ctx, method, p, q, body, v, nil)
}

// doWithHeaders performs an HTTP request with additional headers merged on top
// of the client's defaults. Authorization is always set and never overridden.
func (c *Client) doWithHeaders(ctx context.Context, method, p string, q url.Values, body io.Reader, v any, extra map[string]string) error {
	return c.doWithRetry(ctx, method, p, q, body, v, extra)
}

// doWithRetry performs a request and retries retryable failures when the request body can be replayed.
func (c *Client) doWithRetry(ctx context.Context, method, p string, q url.Values, body io.Reader, v any, extra map[string]string) error {
	stopWork := noOpStop
	if c.beginWork != nil {
		if stop := c.beginWork(); stop != nil {
			stopWork = stop
		}
	}
	defer stopWork()
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	if c.opts.unsafeRawPath {
		u.Path = path.Join(u.Path, p)
		u.RawPath = ""
	} else {
		u.Path, u.RawPath = escapedURLPath(u.EscapedPath(), p)
	}
	if len(q) > 0 {
		u.RawQuery = q.Encode()
	}
	seeker, canSeek := body.(io.Seeker)
	canRetry := body == nil || canSeek
	attempts := c.opts.retries + 1
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if seeker != nil {
			if _, err := seeker.Seek(0, io.SeekStart); err != nil {
				return err
			}
		}
		lastErr = c.doOnce(ctx, method, u.String(), u.Path, body, v, extra)
		if lastErr == nil {
			return nil
		}
		if attempt == attempts || !canRetry || !isRetryableErr(lastErr) || ctx.Err() != nil {
			return lastErr
		}
		wait := retryDelay(attempt, lastErr)
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return lastErr
			case <-timer.C:
			}
		}
	}
	return lastErr
}

// pathSegment returns a URL path segment using the client's path safety policy.
func (c *Client) pathSegment(value string) string {
	if c.opts.unsafeRawPath {
		return value
	}
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}
	return url.PathEscape(value)
}

// escapedURLPath joins an escaped base path with an escaped request path.
func escapedURLPath(basePath, requestPath string) (string, string) {
	basePath = strings.TrimRight(basePath, "/")
	requestPath = strings.TrimLeft(requestPath, "/")

	raw := "/" + requestPath
	if basePath != "" {
		if requestPath == "" {
			raw = basePath
		} else {
			raw = basePath + "/" + requestPath
		}
	}
	if raw == "" {
		raw = "/"
	}

	decoded, err := url.PathUnescape(raw)
	if err != nil || decoded == raw {
		return raw, ""
	}
	return decoded, raw
}

// doOnce performs a single HTTP round trip and decodes the response into v when provided.
func (c *Client) doOnce(ctx context.Context, method, urlStr, urlPath string, body io.Reader, v any, extra map[string]string) error {
	var reqBody io.Reader = body
	var reqPreview []byte
	if debugAtLeast(2) && body != nil {
		if b, _ := io.ReadAll(body); len(b) > 0 {
			reqPreview = b
			reqBody = bytes.NewReader(b)
		} else {
			reqBody = bytes.NewReader(nil)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, urlStr, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/json")
	if c.headers != nil {
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
	}
	if extra != nil {
		for k, v := range extra {
			req.Header.Set(k, v)
		}
	}
	if body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if debugEnabled() {
		hdr := map[string]string{}
		for k, v := range req.Header {
			if len(v) > 0 {
				hdr[k] = v[0]
			}
		}
		debugHdr := map[string]string{}
		for k, v := range hdr {
			lk := strings.ToLower(k)
			if lk == "authorization" || lk == "proxy-authorization" || lk == "cookie" {
				debugHdr[k] = "REDACTED"
				continue
			}
			debugHdr[k] = debugPreviewText(v, 512)
		}
		fmt.Fprintf(os.Stderr, "[%s] %s %s headers=%v\n", c.debugPrefix(), debugPreviewText(method, 16), debugPreviewText(urlStr, 1024), debugHdr) // #nosec G705 -- debug stderr output only; request values are escaped and length-limited for safe logging.
		if debugAtLeast(2) && len(reqPreview) > 0 {
			pb := reqPreview
			if len(pb) > 2048 {
				pb = pb[:2048]
			}
			fmt.Fprintf(os.Stderr, "[%s] req body: %s\n", c.debugPrefix(), debugPreviewText(string(pb), 2048)) // #nosec G705 -- debug stderr output only; request values are escaped and length-limited for safe logging.
		}
	}
	res, err := c.hc.Do(req) // #nosec G704 -- requests are constrained to configured Jira base_url and profile-controlled paths.
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if debugEnabled() {
		fmt.Fprintf(os.Stderr, "[%s] <- %s\n", c.debugPrefix(), debugPreviewText(res.Status, 128)) // #nosec G705 -- debug stderr output only; response values are escaped and length-limited for safe logging.
	}
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return &apiError{
			method:      method,
			path:        urlPath,
			status:      res.Status,
			statusCode:  res.StatusCode,
			body:        strings.TrimSpace(string(b)),
			retryAfter:  parseRetryAfter(res.Header.Get("Retry-After")),
			rateLimited: res.StatusCode == http.StatusTooManyRequests,
		}
	}
	if v == nil {
		if debugAtLeast(2) {
			b, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
			if len(b) > 0 {
				fmt.Fprintf(os.Stderr, "[%s] body: %s\n", c.debugPrefix(), debugPreviewText(string(b), 2048)) // #nosec G705 -- debug stderr output only; response values are escaped and length-limited for safe logging.
			}
		}
		return nil
	}
	if debugAtLeast(2) {
		var cap capWriter
		cap.limit = 2048
		tee := io.TeeReader(res.Body, &cap)
		dec := json.NewDecoder(tee)
		err := dec.Decode(v)
		if len(cap.buf) > 0 {
			fmt.Fprintf(os.Stderr, "[%s] body: %s\n", c.debugPrefix(), debugPreviewText(string(cap.buf), 2048)) // #nosec G705 -- debug stderr output only; response values are escaped and length-limited for safe logging.
		}
		return err
	}
	dec := json.NewDecoder(res.Body)
	return dec.Decode(v)
}

// noOpStop is used when no request lifecycle hook is configured.
func noOpStop() {}

// debugPreviewText renders untrusted debug content as a bounded ASCII-escaped string.
func debugPreviewText(s string, limit int) string {
	s = strings.TrimSpace(s)
	if limit > 0 && len(s) > limit {
		s = s[:limit] + "...(truncated)"
	}
	return strconv.QuoteToASCII(s)
}

// debugPrefix returns the logger prefix used in debug output.
func (c *Client) debugPrefix() string {
	if strings.TrimSpace(c.logPrefix) == "" {
		return "jira"
	}
	return c.logPrefix
}

// retryDelay returns the backoff delay for a retry attempt.
func retryDelay(attempt int, err error) time.Duration {
	var ae *apiError
	if errors.As(err, &ae) && ae.retryAfter > 0 {
		return ae.retryAfter
	}
	if attempt <= 0 {
		return 0
	}
	return time.Duration(attempt) * 200 * time.Millisecond
}

// isRetryableErr reports whether err is safe to retry with the current request policy.
func isRetryableErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var ae *apiError
	if errors.As(err, &ae) {
		switch ae.statusCode {
		case http.StatusTooManyRequests, http.StatusRequestTimeout, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

type apiError struct {
	method      string
	path        string
	status      string
	statusCode  int
	body        string
	retryAfter  time.Duration
	rateLimited bool
}

// Error returns a formatted message describing the failed Jira API call.
func (e *apiError) Error() string {
	return fmt.Sprintf("jira API %s %s: %s: %s", e.method, e.path, e.status, e.body)
}

// parseRetryAfter parses either a delta-seconds or HTTP-date Retry-After header.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}

// capWriter captures up to limit bytes into an internal buffer while reporting full writes.
type capWriter struct {
	buf   []byte
	limit int
}

// Write captures up to limit bytes while reporting the full write length to callers.
func (w *capWriter) Write(p []byte) (int, error) {
	if w.limit <= 0 {
		return len(p), nil
	}
	rem := w.limit - len(w.buf)
	if rem > 0 {
		if len(p) > rem {
			w.buf = append(w.buf, p[:rem]...)
		} else {
			w.buf = append(w.buf, p...)
		}
	}
	return len(p), nil
}

// defaultUserAgent returns the fallback User-Agent string used by NewClient.
func defaultUserAgent() string {
	return modulePath + "/" + defaultUserAgentVersion()
}

func defaultUserAgentVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	return moduleVersionFromBuildInfo(info)
}

func moduleVersionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return "dev"
	}
	if info.Main.Path == modulePath {
		return normalizeModuleVersion(info.Main.Version)
	}
	for _, dep := range info.Deps {
		if dep != nil && dep.Path == modulePath {
			return normalizeModuleVersion(dep.Version)
		}
	}
	return "dev"
}

func normalizeModuleVersion(version string) string {
	version = strings.TrimSpace(version)
	if version == "" || version == "(devel)" {
		return "dev"
	}
	return version
}

// MyselfResponse is the minimal response shape returned by /myself.
type MyselfResponse struct {
	// AccountID is the Atlassian account identifier for the authenticated user.
	AccountID string `json:"accountId"`
	// EmailAddress is the user's email when Jira is configured to expose it.
	EmailAddress string `json:"emailAddress"`
	// DisplayName is the human-readable name shown in Jira.
	DisplayName string `json:"displayName"`
	// TimeZone is the Jira profile time zone identifier for the user.
	TimeZone string `json:"timeZone"`
}

// Project represents a Jira project entry from search endpoints.
type Project struct {
	// ID is the Jira numeric project identifier.
	ID int64 `json:"id,string"`
	// Key is the short Jira project key, such as ENG.
	Key string `json:"key"`
	// Name is the display name of the project.
	Name string `json:"name"`
}

type projectSearchResp struct {
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	Values     []Project `json:"values"`
}

// Myself fetches the current authenticated user.
func (c *Client) Myself(ctx context.Context) (*MyselfResponse, error) {
	var out MyselfResponse
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/myself", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProjectsSearchParams holds filters for project search.
type ProjectsSearchParams struct {
	// Query is the free-text filter sent as the query parameter.
	Query string
	// Status filters projects by Jira status, such as live or archived.
	Status string
	// IDs filters by numeric Jira project IDs encoded as strings.
	IDs []string
	// Keys filters by Jira project keys.
	Keys []string
	// CategoryIDs filters by numeric project category IDs encoded as strings.
	CategoryIDs []string
	// OrderBy requests Jira server-side ordering, such as key or name.
	OrderBy string
	// PageSize overrides the default per-page maxResults value for this search.
	PageSize int
	// Limit caps the total number of returned projects. Zero means no client-side cap.
	Limit int
}

// ListProjects returns all projects visible to the authenticated user.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	max := c.opts.maxResults
	if max <= 0 {
		max = 50
	}
	var all []Project
	startAt := 0
	for {
		q := url.Values{}
		q.Set("expand", "")
		q.Set("maxResults", strconv.Itoa(max))
		q.Set("startAt", strconv.Itoa(startAt))
		var out projectSearchResp
		if err := c.do(ctx, http.MethodGet, "/rest/api/3/project/search", q, nil, &out); err != nil {
			return nil, err
		}
		all = append(all, out.Values...)
		// Determine stop conditions
		reachedTotal := out.Total > 0 && (startAt+len(out.Values)) >= out.Total
		if reachedTotal || len(out.Values) == 0 || (out.Total == 0 && len(out.Values) < max) {
			break
		}
		startAt += len(out.Values)
	}
	return all, nil
}

// SearchProjects lists projects with server-side filtering and paging.
func (c *Client) SearchProjects(ctx context.Context, p ProjectsSearchParams) ([]Project, error) {
	max := p.PageSize
	if max <= 0 {
		max = c.opts.maxResults
	}
	if max <= 0 {
		max = 50
	}
	var all []Project
	startAt := 0
	for {
		q := url.Values{}
		q.Set("expand", "")
		q.Set("maxResults", strconv.Itoa(max))
		q.Set("startAt", strconv.Itoa(startAt))
		if s := strings.TrimSpace(p.Query); s != "" {
			q.Set("query", s)
		}
		if s := strings.TrimSpace(p.Status); s != "" {
			q.Set("status", s)
		}
		if len(p.IDs) > 0 {
			q.Set("ids", strings.Join(p.IDs, ","))
		}
		if len(p.Keys) > 0 {
			q.Set("keys", strings.Join(p.Keys, ","))
		}
		if len(p.CategoryIDs) > 0 {
			q.Set("categoryIds", strings.Join(p.CategoryIDs, ","))
		}
		if s := strings.TrimSpace(p.OrderBy); s != "" {
			q.Set("orderBy", s)
		}
		var out projectSearchResp
		if err := c.do(ctx, http.MethodGet, "/rest/api/3/project/search", q, nil, &out); err != nil {
			return nil, err
		}
		all = append(all, out.Values...)
		if p.Limit > 0 && len(all) >= p.Limit {
			if len(all) > p.Limit {
				all = all[:p.Limit]
			}
			break
		}
		reachedTotal := out.Total > 0 && (startAt+len(out.Values)) >= out.Total
		if reachedTotal || len(out.Values) == 0 || (out.Total == 0 && len(out.Values) < max) {
			break
		}
		startAt += len(out.Values)
	}
	return all, nil
}

// GetProjectByKeyOrID fetches a project by key or id.
func (c *Client) GetProjectByKeyOrID(ctx context.Context, keyOrID string) (*Project, error) {
	// Prefer direct GET which accepts idOrKey
	var out Project
	path := "/rest/api/3/project/" + c.pathSegment(keyOrID)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// IssueType represents an issue type entry for a project.
type IssueType struct {
	// ID is the Jira numeric issue type identifier.
	ID int64 `json:"id,string"`
	// Name is the display name of the issue type.
	Name string `json:"name"`
	// HierarchyLevel is the Jira hierarchy level when provided by the endpoint.
	HierarchyLevel int `json:"hierarchyLevel"`
	// Subtask reports whether the issue type is a subtask type.
	Subtask bool `json:"subtask"`
}

// createmeta response minimal subset
type createMetaResp struct {
	Projects []struct {
		ID         int64       `json:"id,string"`
		Key        string      `json:"key"`
		IssueTypes []IssueType `json:"issuetypes"`
	} `json:"projects"`
}

// ProjectIssueTypes lists issue types available for a project.
func (c *Client) ProjectIssueTypes(ctx context.Context, projectID int64) ([]IssueType, error) {
	q := url.Values{}
	q.Set("projectIds", strconv.FormatInt(projectID, 10))
	var out createMetaResp
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/createmeta", q, nil, &out); err != nil {
		return nil, err
	}
	if len(out.Projects) == 0 {
		return nil, fmt.Errorf("project %d not found in createmeta", projectID)
	}
	return out.Projects[0].IssueTypes, nil
}

// Issue represents a minimally typed issue as returned by search endpoints.
type Issue struct {
	// ID is the Jira numeric issue identifier.
	ID int64 `json:"id,string"`
	// Key is the Jira issue key, such as ENG-123.
	Key    string `json:"key"`
	Fields struct {
		// Summary is the issue summary field.
		Summary string `json:"summary"`
		// Description holds the issue description. Jira Cloud often returns
		// description as an Atlassian Document Format (ADF) object; use any to
		// preserve whatever shape is returned without decoding errors.
		Description any `json:"description"`
		Status      struct {
			Name           string `json:"name"`
			StatusCategory struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			} `json:"statusCategory"`
		} `json:"status"`
		IssueType *struct {
			Name string `json:"name"`
		} `json:"issuetype"`
		Assignee *struct {
			DisplayName string `json:"displayName"`
		} `json:"assignee"`
		Reporter *struct {
			DisplayName string `json:"displayName"`
		} `json:"reporter"`
		Priority *struct {
			Name string `json:"name"`
		} `json:"priority"`
		Parent *struct {
			// ID is the parent issue numeric identifier.
			ID int64 `json:"id,string"`
			// Key is the parent issue key, such as ENG-122.
			Key string `json:"key"`
			// Self is the URL of the parent issue.
			Self   string `json:"self"`
			Fields struct {
				// Summary is the parent issue summary field.
				Summary string `json:"summary"`
				// Status is the parent issue workflow status.
				Status struct {
					Name           string `json:"name"`
					StatusCategory struct {
						Key  string `json:"key"`
						Name string `json:"name"`
					} `json:"statusCategory"`
				} `json:"status"`
				// IssueType is the parent issue type.
				IssueType *struct {
					Name string `json:"name"`
				} `json:"issuetype"`
				// Priority is the parent issue priority.
				Priority *struct {
					Name string `json:"name"`
				} `json:"priority"`
				// Assignee is the parent issue assignee.
				Assignee *struct {
					DisplayName string `json:"displayName"`
				} `json:"assignee"`
			} `json:"fields"`
		} `json:"parent"`
		// Subtasks contains lightweight child issue references when the
		// "subtasks" field is requested. Each subtask typically includes
		// key and a minimal fields object with summary, status, and assignee.
		Subtasks []struct {
			ID     int64  `json:"id,string"`
			Key    string `json:"key"`
			Fields struct {
				Summary string `json:"summary"`
				Status  struct {
					Name string `json:"name"`
				} `json:"status"`
				Assignee *struct {
					DisplayName string `json:"displayName"`
				} `json:"assignee"`
			} `json:"fields"`
		} `json:"subtasks"`
		// Created is the issue creation timestamp in Jira's wire format.
		Created string `json:"created"`
		// Updated is the issue update timestamp in Jira's wire format.
		Updated string `json:"updated"`
	} `json:"fields"`
}

// SearchResult is the response envelope for issue search endpoints.
type SearchResult struct {
	// StartAt is the offset Jira reports for offset-based searches.
	StartAt int `json:"startAt"`
	// MaxResults is the page size Jira applied to the search.
	MaxResults int `json:"maxResults"`
	// Total is the total result count when Jira provides it.
	Total int `json:"total"`
	// IsLast reports whether Jira considers the token-based search complete.
	IsLast bool `json:"isLast"`
	// NextPageToken, when non-empty, can be passed back to the
	// /rest/api/3/search/jql endpoint to retrieve the next page.
	// When the last page is reached, Jira omits this field.
	NextPageToken string `json:"nextPageToken"`
	// Issues contains the issues returned for the current page.
	Issues []Issue `json:"issues"`
}

// SearchIssues performs a JQL search using offset pagination.
func (c *Client) SearchIssues(ctx context.Context, jql string, fields []string, startAt, maxResults int) (*SearchResult, error) {
	if strings.TrimSpace(jql) == "" {
		return nil, fmt.Errorf("jql is required")
	}
	q := url.Values{}
	q.Set("jql", jql)
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	} else {
		q.Set("maxResults", strconv.Itoa(c.opts.maxResults))
	}
	if len(fields) > 0 {
		q.Set("fields", strings.Join(fields, ","))
	} else {
		// Ensure we at least get the issue key when using /search/jql
		q.Set("fields", "key")
	}
	var out SearchResult
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/search/jql", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchIssuesJQL performs a JQL search using token-based pagination.
// Pass an empty nextPageToken for the first page. When the response's
// NextPageToken is non-empty, pass it back to fetch the subsequent page.
func (c *Client) SearchIssuesJQL(ctx context.Context, jql string, fields []string, maxResults int, nextPageToken string) (*SearchResult, error) {
	if strings.TrimSpace(jql) == "" {
		return nil, fmt.Errorf("jql is required")
	}
	q := url.Values{}
	q.Set("jql", jql)
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	} else {
		q.Set("maxResults", strconv.Itoa(c.opts.maxResults))
	}
	if nextPageToken != "" {
		q.Set("nextPageToken", nextPageToken)
	}
	if len(fields) > 0 {
		q.Set("fields", strings.Join(fields, ","))
	} else {
		q.Set("fields", "key")
	}
	var out SearchResult
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/search/jql", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
