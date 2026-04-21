package jira

import (
	"context"
	"strings"
)

// Search iteration helpers in this file build on the token-based search endpoints.

// SearchIssuesJQLPages iterates pages of JQL search results using token-based
// pagination for the /rest/api/3/search/jql endpoint. The callback fn receives
// each page's issues slice. If fn returns false, iteration stops early. Any
// error returned by fn or the underlying API halts iteration and is returned.
func (c *Client) SearchIssuesJQLPages(ctx context.Context, jql string, fields []string, maxResults int, fn func([]Issue) (bool, error)) error {
	token := ""
	for {
		res, err := c.SearchIssuesJQL(ctx, jql, fields, maxResults, token)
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

// SearchAllIssuesJQL returns all issues for a JQL query by following
// nextPageToken responses. The maxResults parameter controls the page size.
// If limit > 0, iteration stops once that many issues have been collected.
func (c *Client) SearchAllIssuesJQL(ctx context.Context, jql string, fields []string, maxResults, limit int) ([]Issue, error) {
	var out []Issue
	err := c.SearchIssuesJQLPages(ctx, jql, fields, maxResults, func(issues []Issue) (bool, error) {
		if limit > 0 {
			// append up to remaining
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
