package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// User search helpers in this file cover Jira user lookup and account ID resolution.

// User represents a Jira user entry from search endpoints.
type User struct {
	// AccountID is the Atlassian account identifier.
	AccountID string `json:"accountId"`
	// DisplayName is the user's display name in Jira.
	DisplayName string `json:"displayName"`
	// Active reports whether Jira marks the user account as active.
	Active bool `json:"active"`
	// Email is the email address when Jira is configured to expose it.
	Email string `json:"emailAddress"`
}

// SearchUsers queries Jira users by the provided search string.
func (c *Client) SearchUsers(ctx context.Context, query string, maxResults int) ([]User, error) {
	q := url.Values{}
	if query != "" {
		q.Set("query", query)
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	} // let server default, keep simple
	var out []User
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/user/search", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchAssignableUsers returns users assignable within a project.
func (c *Client) SearchAssignableUsers(ctx context.Context, project string, query string) ([]User, error) {
	q := url.Values{}
	q.Set("project", project)
	if query != "" {
		q.Set("query", query)
	}
	var out []User
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/user/assignable/search", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUserByAccountID returns a user by accountId using /rest/api/3/user.
// The call verifies that an accountId exists and is accessible to the caller.
func (c *Client) GetUserByAccountID(ctx context.Context, accountId string) (*User, error) {
	q := url.Values{}
	q.Set("accountId", accountId)
	var out User
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/user", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResolveAccountID attempts to resolve a Jira user identifier into an accountId.
// Inputs may be an accountId, email address, or search query (display name or
// username). When the query matches multiple users an error is returned asking
// the caller to disambiguate.
func (c *Client) ResolveAccountID(ctx context.Context, input string) (string, error) {
	q := strings.TrimSpace(input)
	if q == "" {
		return "", fmt.Errorf("user identifier is required")
	}
	if looksLikeAccountID(q) {
		return q, nil
	}
	users, err := c.SearchUsers(ctx, q, 50)
	if err != nil {
		return "", err
	}
	if len(users) == 0 {
		return "", fmt.Errorf("no users found for %q", q)
	}
	var (
		emailMatches   []User
		localMatches   []User
		displayMatches []User
	)
	for _, u := range users {
		if strings.EqualFold(u.AccountID, q) {
			return u.AccountID, nil
		}
		if strings.EqualFold(strings.TrimSpace(u.Email), q) {
			emailMatches = append(emailMatches, u)
		}
		if idx := strings.Index(u.Email, "@"); idx > 0 {
			local := u.Email[:idx]
			if strings.EqualFold(local, q) {
				localMatches = append(localMatches, u)
			}
		}
		if strings.EqualFold(strings.TrimSpace(u.DisplayName), q) {
			displayMatches = append(displayMatches, u)
		}
	}
	if len(emailMatches) == 1 {
		return emailMatches[0].AccountID, nil
	}
	if len(localMatches) == 1 {
		return localMatches[0].AccountID, nil
	}
	if len(displayMatches) == 1 {
		return displayMatches[0].AccountID, nil
	}
	if len(users) == 1 {
		return users[0].AccountID, nil
	}
	return "", fmt.Errorf("multiple users match %q; refine the query or use the accountId", q)
}

// looksLikeAccountID reports whether s already resembles an Atlassian account identifier.
func looksLikeAccountID(s string) bool {
	if len(s) < 8 {
		return false
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == ':' {
			continue
		}
		return false
	}
	return true
}
