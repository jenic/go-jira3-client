package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Raw search helpers in this file preserve arbitrary field payloads for callers that need custom data.

// RawSearchResult is the response envelope for raw issue search endpoints.
type RawSearchResult struct {
	// StartAt is the offset Jira reports for offset-based searches.
	StartAt int `json:"startAt"`
	// MaxResults is the page size Jira applied to the search.
	MaxResults int `json:"maxResults"`
	// Total is the total result count when Jira provides it.
	Total int `json:"total"`
	// IsLast reports whether Jira considers the token-based search complete.
	IsLast bool `json:"isLast"`
	// NextPageToken is the token to pass into the next token-based search request, when present.
	NextPageToken string `json:"nextPageToken"`
	// Issues contains the raw issues returned for the current page.
	Issues []RawIssue `json:"issues"`
}

// SearchRawIssuesJQL performs a JQL search and preserves all returned fields.
func (c *Client) SearchRawIssuesJQL(ctx context.Context, jql string, fields []string, maxResults int, nextPageToken string) (*RawSearchResult, error) {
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
	var out RawSearchResult
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/search/jql", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchRawIssuesJQLPages iterates pages of raw JQL results.
func (c *Client) SearchRawIssuesJQLPages(ctx context.Context, jql string, fields []string, maxResults int, fn func([]RawIssue) (bool, error)) error {
	token := ""
	for {
		res, err := c.SearchRawIssuesJQL(ctx, jql, fields, maxResults, token)
		if err != nil {
			return err
		}
		cont, err := fn(res.Issues)
		if err != nil {
			return err
		}
		if !cont || len(res.Issues) == 0 || res.IsLast || strings.TrimSpace(res.NextPageToken) == "" {
			return nil
		}
		token = res.NextPageToken
	}
}

// SearchAllRawIssuesJQL returns all raw issues for a JQL query.
func (c *Client) SearchAllRawIssuesJQL(ctx context.Context, jql string, fields []string, maxResults, limit int) ([]RawIssue, error) {
	var out []RawIssue
	err := c.SearchRawIssuesJQLPages(ctx, jql, fields, maxResults, func(issues []RawIssue) (bool, error) {
		if limit > 0 {
			rem := limit - len(out)
			if rem <= 0 {
				return false, nil
			}
			if len(issues) > rem {
				out = append(out, issues[:rem]...)
				return false, nil
			}
		}
		out = append(out, issues...)
		return true, nil
	})
	return out, err
}
