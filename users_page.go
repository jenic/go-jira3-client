package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SearchUsersPage returns one page of active users matching an email or display-name query.
// The query must be nonblank, startAt must be nonnegative, and maxResults must be
// positive. Jira exposes only the first 1000 matching users through this endpoint;
// requests outside that window are rejected rather than returning a misleading
// empty page. Pages must fit wholly within that window. If a full final page
// reaches 1000 users, consumers must treat the search as incomplete and refine
// the query or use an explicit account ID, rather than infer a unique match.
// User privacy settings can hide email addresses. Missing Browse users and groups
// permission may produce an empty result instead of an authorization error.
func (c *Client) SearchUsersPage(ctx context.Context, query string, startAt, maxResults int) ([]User, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("user search query is required")
	}
	if startAt < 0 || maxResults <= 0 {
		return nil, fmt.Errorf("startAt must be nonnegative and maxResults must be positive")
	}
	if startAt >= 1000 || maxResults > 1000-startAt {
		return nil, fmt.Errorf("user search is limited to the first 1000 matches; refine the query or use an account ID")
	}
	q := url.Values{
		"query":      {query},
		"startAt":    {strconv.Itoa(startAt)},
		"maxResults": {strconv.Itoa(maxResults)},
	}
	var out []User
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/user/search", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
