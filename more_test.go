package jira

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	ts := testutil.NewServer(t, handler)
	t.Cleanup(ts.Close)
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	return cl
}

func TestWatchers_CRUD(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/watchers", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"isWatching": true, "watchCount": 1, "watchers": []map[string]any{{"accountId": "u1", "displayName": "User1", "active": true}}})
		case http.MethodPost:
			b, _ := io.ReadAll(r.Body)
			// Body is a JSON string of accountId
			if !strings.Contains(string(b), "u2") {
				t.Fatalf("add watcher body=%s", string(b))
			}
			w.WriteHeader(204)
		case http.MethodDelete:
			if got := r.URL.Query().Get("accountId"); got != "u2" {
				t.Fatalf("remove watcher accountId=%s", got)
			}
			w.WriteHeader(204)
		default:
			http.NotFound(w, r)
		}
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ws, err := cl.GetWatchers(ctx, "ABC-1")
	if err != nil || ws.WatchCount != 1 || !ws.IsWatching {
		t.Fatalf("get watchers: %v %#v", err, ws)
	}
	if err := cl.AddWatcher(ctx, "ABC-1", "u2"); err != nil {
		t.Fatalf("add watcher: %v", err)
	}
	if err := cl.RemoveWatcher(ctx, "ABC-1", "u2"); err != nil {
		t.Fatalf("remove watcher: %v", err)
	}
}

func TestIssueLinks_CRUD(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issueLink", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method: %s", r.Method)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		typ := body["type"].(map[string]any)["name"].(string)
		in := body["inwardIssue"].(map[string]any)["key"].(string)
		out := body["outwardIssue"].(map[string]any)["key"].(string)
		if typ == "" || in == "" || out == "" {
			t.Fatalf("bad body: %#v", body)
		}
		w.WriteHeader(201)
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1", func(w http.ResponseWriter, r *http.Request) {
		// should request fields=issuelinks
		if r.URL.Query().Get("fields") != "issuelinks" {
			t.Fatalf("fields=%s", r.URL.Query().Get("fields"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"fields": map[string]any{"issuelinks": []map[string]any{
			{"id": "L1", "type": map[string]any{"name": "Relates", "inward": "relates to", "outward": "relates to"}, "inwardIssue": map[string]any{"key": "ABC-2"}},
		}}})
	})
	mux.HandleFunc("/rest/api/3/issueLink/L1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method=%s", r.Method)
		}
		w.WriteHeader(204)
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := cl.CreateIssueLink(ctx, "Relates", "ABC-1", "ABC-2"); err != nil {
		t.Fatalf("create link: %v", err)
	}
	il, err := cl.GetIssueLinks(ctx, "ABC-1")
	if err != nil || len(il.Fields.IssueLinks) != 1 {
		t.Fatalf("get links: %v %#v", err, il)
	}
	if err := cl.DeleteIssueLink(ctx, il.Fields.IssueLinks[0].ID); err != nil {
		t.Fatalf("delete link: %v", err)
	}
}

func TestComponents_CRUD(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/project/ABC/components", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "1", "name": "Backend", "projectId": 10001}})
	})
	mux.HandleFunc("/rest/api/3/component", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "2", "name": "Frontend", "projectId": 10001})
	})
	mux.HandleFunc("/rest/api/3/component/2", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method=%s", r.Method)
		}
		w.WriteHeader(204)
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cs, err := cl.ListComponents(ctx, "ABC")
	if err != nil || len(cs) != 1 {
		t.Fatalf("list components: %v %#v", err, cs)
	}
	c, err := cl.CreateComponent(ctx, "Frontend", "ABC")
	if err != nil || c.ID != "2" {
		t.Fatalf("create: %v %#v", err, c)
	}
	if err := cl.DeleteComponent(ctx, "2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestListIssueLinkTypes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issueLinkType", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issueLinkTypes": []map[string]any{{"id": "1", "name": "Relates"}}})
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	xs, err := cl.ListIssueLinkTypes(ctx)
	if err != nil || len(xs) != 1 {
		t.Fatalf("link types: %v %#v", err, xs)
	}
}

func TestMeta_ListFields_and_CreateMeta(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/field", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "summary", "name": "Summary", "schema": map[string]any{"type": "string", "system": "summary"}}})
	})
	mux.HandleFunc("/rest/api/3/issue/createmeta", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("projectIds") != "10001" || q.Get("issuetypeIds") != "3" || !strings.Contains(q.Get("expand"), "fields") {
			t.Fatalf("createmeta query: %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"projects": []any{map[string]any{"issuetypes": []any{map[string]any{"fields": map[string]any{
				"summary": map[string]any{"name": "Summary", "required": false, "schema": map[string]any{"type": "string", "system": "summary"}},
			}}}}},
		})
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	fl, err := cl.ListFields(ctx)
	if err != nil || len(fl) != 1 {
		t.Fatalf("list fields: %v %#v", err, fl)
	}
	fm, err := cl.CreateMetaFields(ctx, 10001, 3)
	if err != nil || len(fm) != 1 {
		t.Fatalf("createmeta: %v %#v", err, fm)
	}
}

func TestSearchIssuesJQLPages_StopsOnIsLastEvenWithNextPageToken(t *testing.T) {
	mux := http.NewServeMux()
	calls := 0
	mux.HandleFunc("/rest/api/3/search/jql", func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issues":        []map[string]any{{"key": "ABC-1"}},
				"nextPageToken": "t2",
			})
		case 2:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issues":        []map[string]any{{"key": "ABC-2"}},
				"isLast":        true,
				"nextPageToken": "should-not-be-followed",
			})
		default:
			t.Fatalf("unexpected extra pagination call %d", calls)
		}
	})
	cl := newTestClient(t, mux)
	var got []string
	err := cl.SearchIssuesJQLPages(context.Background(), "project = ABC", []string{"key"}, 50, func(issues []Issue) (bool, error) {
		for _, issue := range issues {
			got = append(got, issue.Key)
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("search pages: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls=%d, want 2", calls)
	}
	if strings.Join(got, ",") != "ABC-1,ABC-2" {
		t.Fatalf("got keys=%v", got)
	}
}

func TestSearchRawIssuesJQLPages_StopsOnIsLastEvenWithNextPageToken(t *testing.T) {
	mux := http.NewServeMux()
	calls := 0
	mux.HandleFunc("/rest/api/3/search/jql", func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issues":        []map[string]any{{"key": "ABC-1", "fields": map[string]any{"summary": "One"}}},
				"nextPageToken": "t2",
			})
		case 2:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issues":        []map[string]any{{"key": "ABC-2", "fields": map[string]any{"summary": "Two"}}},
				"isLast":        true,
				"nextPageToken": "should-not-be-followed",
			})
		default:
			t.Fatalf("unexpected extra pagination call %d", calls)
		}
	})
	cl := newTestClient(t, mux)
	var got []string
	err := cl.SearchRawIssuesJQLPages(context.Background(), "project = ABC", []string{"summary"}, 50, func(issues []RawIssue) (bool, error) {
		for _, issue := range issues {
			got = append(got, issue.Key)
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("raw search pages: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls=%d, want 2", calls)
	}
	if strings.Join(got, ",") != "ABC-1,ABC-2" {
		t.Fatalf("got keys=%v", got)
	}
}

func TestGetIssue_WithFieldsAndBulkCreate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if r.URL.Query().Get("fields") != "summary,status" {
				t.Fatalf("fields=%s", r.URL.Query().Get("fields"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "10010", "key": "ABC-1", "fields": map[string]any{"summary": "X", "status": map[string]any{"name": "To Do"}}})
		} else if r.Method == http.MethodPut {
			w.WriteHeader(204)
		} else {
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/rest/api/3/issue/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, ok := body["issueUpdates"].([]any); !ok {
			t.Fatalf("bulk body: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"issues": []map[string]any{{"key": "ABC-2"}}})
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	iss, err := cl.GetIssue(ctx, "ABC-1", []string{"summary", "status"})
	if err != nil || iss.Key != "ABC-1" {
		t.Fatalf("get: %v %#v", err, iss)
	}
	out, err := cl.BulkCreateIssues(ctx, []map[string]any{{"fields": map[string]any{"summary": "x"}}})
	if err != nil || out["issues"] == nil {
		t.Fatalf("bulk create: %v %#v", err, out)
	}
}

func TestClient_ErrorPropagation(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "oops", http.StatusBadRequest)
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := cl.GetIssue(ctx, "ABC-1", nil)
	if err == nil || !strings.Contains(err.Error(), "jira API GET /rest/api/3/issue/ABC-1: 400") || !strings.Contains(err.Error(), "oops") {
		t.Fatalf("want formatted error, got: %v", err)
	}
}

func TestAssignee_SetAndUnassign(t *testing.T) {
	var bodies []string
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/assignee", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		w.WriteHeader(204)
	})
	cl := newTestClient(t, mux)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := cl.SetAssignee(ctx, "ABC-1", "u1"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := cl.SetAssignee(ctx, "ABC-1", ""); err != nil {
		t.Fatalf("unset: %v", err)
	}
	if !strings.Contains(bodies[0], "u1") || !strings.Contains(bodies[1], "null") {
		t.Fatalf("bodies=%v", bodies)
	}
}

func TestHTTPClient_ProxyAndDisableHTTP2(t *testing.T) {
	// Build client via NewClient to exercise DefaultHTTPClientWithProxy
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/myself", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "me"})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cfg := newTestConfig(ts.URL, func(c *Config) {
		c.DisableHTTP2 = true
		c.ProxyURL = "http://proxy:8080"
	})
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	// transport should be *http.Transport with ForceAttemptHTTP2=false
	tr, ok := cl.hc.Transport.(*http.Transport)
	if !ok || tr.ForceAttemptHTTP2 {
		t.Fatalf("transport not configured for disable http2: %#v", tr)
	}
	if tr.Proxy == nil {
		t.Fatalf("expected proxy function to be set")
	}
}

func TestNewClient_RequiresAuthHeader(t *testing.T) {
	if _, err := NewClient(Config{BaseURL: "http://example", Timeout: time.Second}); err == nil {
		t.Fatalf("expected auth header error")
	}
}

func TestValidateJQL_FalseWhenEmpty(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/jql/parse", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"queryStrings": []any{}})
	})
	cl := newTestClient(t, mux)
	ok, err := cl.ValidateJQL(context.Background(), "project=ABC")
	if err != nil || ok {
		t.Fatalf("want false,nil got %v %v", ok, err)
	}
}

func TestCreateMetaFields_EmptyProjects(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/createmeta", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"projects": []any{}})
	})
	cl := newTestClient(t, mux)
	fm, err := cl.CreateMetaFields(context.Background(), 1, 2)
	if err != nil || len(fm) != 0 {
		t.Fatalf("fm=%v err=%v", fm, err)
	}
}

func TestListComponents_PathEscapes(t *testing.T) {
	gotPath := ""
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/project/", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode([]any{})
	})
	cl := newTestClient(t, mux)
	_, _ = cl.ListComponents(context.Background(), "KEY 1")
	if !strings.HasSuffix(gotPath, "/components") {
		t.Fatalf("path=%s", gotPath)
	}
}

func TestRequestPath_EscapesDynamicSegments(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{name: "slash", key: "ABC/1", want: "/rest/api/3/issue/ABC%2F1"},
		{name: "dotdot", key: "..", want: "/rest/api/3/issue/%2E%2E"},
		{name: "encoded slash", key: "ABC%2F1", want: "/rest/api/3/issue/ABC%252F1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath := ""
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.EscapedPath()
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "1", "key": "ABC-1"})
			})
			ts := testutil.NewServer(t, handler)
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatalf("client: %v", err)
			}
			if _, err := cl.GetIssue(context.Background(), tt.key, nil); err != nil {
				t.Fatalf("get issue: %v", err)
			}
			if gotPath != tt.want {
				t.Fatalf("path=%q want %q", gotPath, tt.want)
			}
		})
	}
}

func TestRequestPath_UnsafeRawPathSegments(t *testing.T) {
	gotPath := ""
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "1", "key": "ABC-1"})
	})
	ts := testutil.NewServer(t, handler)
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL, func(c *Config) {
		c.UnsafeAllowRawPathSegments = true
	}))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if _, err := cl.GetIssue(context.Background(), "ABC/1", nil); err != nil {
		t.Fatalf("get issue: %v", err)
	}
	if gotPath != "/rest/api/3/issue/ABC/1" {
		t.Fatalf("path=%q", gotPath)
	}
}

func TestToJSONReader_Nil(t *testing.T) {
	if r := toJSONReader(nil); r != nil {
		t.Fatalf("expected nil reader")
	}
}

func TestDebugLogging_Paths(t *testing.T) {
	// Enable debug and hit endpoints to exercise logging branches
	SetDebug(true)
	defer SetDebug(false)
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/myself", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "me"})
	})
	cl := newTestClient(t, mux)
	if _, err := cl.Myself(context.Background()); err != nil {
		t.Fatalf("myself: %v", err)
	}
}

func TestDefaultHTTPClients(t *testing.T) {
	hc := DefaultHTTPClient(0, false)
	if hc.Timeout <= 0 {
		t.Fatalf("expected default timeout, got %v", hc.Timeout)
	}
	hc2 := DefaultHTTPClientWithProxy(0, true, "")
	if hc2.Timeout <= 0 {
		t.Fatalf("default timeout missing")
	}
	if tr, ok := hc2.Transport.(*http.Transport); !ok || tr.ForceAttemptHTTP2 {
		t.Fatalf("ForceAttemptHTTP2 should be false when disabled")
	}
}

type errRT struct{}

func (errRT) RoundTrip(*http.Request) (*http.Response, error) { return nil, io.EOF }

func TestClient_Do_TransportError(t *testing.T) {
	// Build client with failing transport
	hc := &http.Client{Transport: errRT{}, Timeout: 1 * time.Second}
	cfg := newTestConfig("http://example", func(c *Config) {
		c.HTTPClient = hc
	})
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	if _, err := cl.ListProjects(context.Background()); err == nil {
		t.Fatalf("expected transport error")
	}
}

func TestUserAgent_Override(t *testing.T) {
	gotUA := ""
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/myself", func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "me"})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cfg := newTestConfig(ts.URL, func(c *Config) {
		c.Headers = map[string]string{"User-Agent": "custom-UA"}
	})
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if _, err := cl.Myself(context.Background()); err != nil {
		t.Fatalf("myself: %v", err)
	}
	if gotUA != "custom-UA" {
		t.Fatalf("ua=%q", gotUA)
	}
}

func TestDefaultUserAgent_Format(t *testing.T) {
	got := defaultUserAgent()
	want := modulePath + "/" + defaultUserAgentVersion()
	if got != want {
		t.Fatalf("defaultUserAgent() = %q, want %q", got, want)
	}
	if strings.Contains(got, "(") || strings.Contains(got, ")") {
		t.Fatalf("defaultUserAgent() should not include runtime suffixes: %q", got)
	}
}

func TestModuleVersionFromBuildInfo(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "nil build info",
			info: nil,
			want: "dev",
		},
		{
			name: "main module version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "v1.2.3"},
			},
			want: "v1.2.3",
		},
		{
			name: "main module devel",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "(devel)"},
			},
			want: "dev",
		},
		{
			name: "dependency version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "v0.0.1"},
				Deps: []*debug.Module{
					{Path: modulePath, Version: "v2.0.0"},
				},
			},
			want: "v2.0.0",
		},
		{
			name: "missing module version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "v0.0.1"},
			},
			want: "dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := moduleVersionFromBuildInfo(tt.info); got != tt.want {
				t.Fatalf("moduleVersionFromBuildInfo() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAttachments_HeaderOverride(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/attachments", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Atlassian-Token") != "no-check" {
			t.Fatalf("override failed: %s", r.Header.Get("X-Atlassian-Token"))
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	})
	cfg := newTestConfig("http://example", func(c *Config) {
		c.Headers = map[string]string{"X-Atlassian-Token": "some"}
	})
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	// point client baseURL to test server
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl.baseURL = ts.URL
	if _, err := cl.UploadAttachment(context.Background(), "ABC-1", "a.txt", strings.NewReader("x")); err != nil {
		t.Fatalf("upload: %v", err)
	}
}

func TestContentType_AutoSetForJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue", func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Fatalf("ct=%s", ct)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"key": "X-1"})
	})
	cl := newTestClient(t, mux)
	if _, err := cl.CreateIssue(context.Background(), map[string]any{"fields": map[string]any{"summary": "x"}}); err != nil {
		t.Fatalf("create: %v", err)
	}
}

func TestGetProjectByKeyOrID_And_ProjectIssueTypes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/project/ABC", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "10001", "key": "ABC", "name": "Proj"})
	})
	mux.HandleFunc("/rest/api/3/issue/createmeta", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("projectIds") != "10001" {
			t.Fatalf("q=%s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"projects": []map[string]any{{"id": "10001", "key": "ABC", "issuetypes": []map[string]any{{"id": "3", "name": "Task"}}}}})
	})
	cl := newTestClient(t, mux)
	ctx := context.Background()
	p, err := cl.GetProjectByKeyOrID(ctx, "ABC")
	if err != nil || p.Key != "ABC" {
		t.Fatalf("proj: %v %#v", err, p)
	}
	xs, err := cl.ProjectIssueTypes(ctx, 10001)
	if err != nil || len(xs) != 1 || xs[0].Name != "Task" {
		t.Fatalf("types: %v %#v", err, xs)
	}
}

func TestProjectIssueTypesWithHierarchy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issuetype/project", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("projectId"); got != "10001" {
			t.Fatalf("projectId=%q", got)
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "10009", "name": "Initiative", "hierarchyLevel": 2},
			{"id": "10007", "name": "Epic", "hierarchyLevel": 1},
			{"id": "10008", "name": "Story", "hierarchyLevel": 0},
			{"id": "10010", "name": "Sub-task", "hierarchyLevel": -1, "subtask": true},
		})
	})
	cl := newTestClient(t, mux)
	xs, err := cl.ProjectIssueTypesWithHierarchy(context.Background(), 10001)
	if err != nil {
		t.Fatalf("types: %v", err)
	}
	if len(xs) != 4 || xs[0].HierarchyLevel != 2 || !xs[3].Subtask {
		t.Fatalf("unexpected hierarchy response: %#v", xs)
	}
}

func TestProjectIssueTypes_NotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/createmeta", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"projects": []any{}})
	})
	cl := newTestClient(t, mux)
	if _, err := cl.ProjectIssueTypes(context.Background(), 42); err == nil {
		t.Fatalf("expected error")
	}
}

func TestProjectIssueTypesWithHierarchy_NotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issuetype/project", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]any{})
	})
	cl := newTestClient(t, mux)
	if _, err := cl.ProjectIssueTypesWithHierarchy(context.Background(), 42); err == nil {
		t.Fatalf("expected error")
	}
}

func TestAgile_ListSprintsPage_Params(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/board/10/sprint", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != "active" || q.Get("startAt") != "5" || q.Get("maxResults") != "10" {
			t.Fatalf("bad query: %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []any{}})
	})
	cl := newTestClient(t, mux)
	_, err := cl.AgileListSprintsPage(context.Background(), 10, "active", 5, 10)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestBulkTransitionIssues_Groups(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/bulk/issues/transition", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		// Accept v3 shape: bulkTransitionInputs with selectedIssueIdsOrKeys + transitionId
		arr, ok := body["bulkTransitionInputs"].([]any)
		if !ok || len(arr) != 2 {
			t.Fatalf("body=%#v", body)
		}
		// spot check first entry
		if m, ok := arr[0].(map[string]any); ok {
			if m["transitionId"] == nil || m["selectedIssueIdsOrKeys"] == nil {
				t.Fatalf("missing keys in entry: %#v", m)
			}
		}
		w.WriteHeader(204)
	})
	cl := newTestClient(t, mux)
	groups := []BulkTransitionGroup{
		{Issues: []string{"A-1", "A-2"}, TransitionID: "11"},
		{Issues: []string{}, TransitionID: "12"}, // ignored
		{Issues: []string{"B-1"}, TransitionID: "12", Fields: map[string]any{"summary": "x"}},
	}
	if err := cl.BulkTransitionIssues(context.Background(), groups); err != nil {
		t.Fatalf("err: %v", err)
	}
}
