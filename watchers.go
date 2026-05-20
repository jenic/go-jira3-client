package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// Watcher helpers in this file cover retrieval and mutation of issue watcher lists.

// Watchers represents watcher state and users for an issue.
type Watchers struct {
	// IsWatching reports whether the current authenticated user is watching the issue.
	IsWatching bool `json:"isWatching"`
	// WatchCount is the total number of watchers on the issue.
	WatchCount int `json:"watchCount"`
	// Watchers contains the watcher entries Jira returned for the issue.
	Watchers []struct {
		// AccountID is the Atlassian account identifier of the watcher.
		AccountID string `json:"accountId"`
		// DisplayName is the watcher's display name.
		DisplayName string `json:"displayName"`
		// Active reports whether Jira marks the watcher account as active.
		Active bool `json:"active"`
	} `json:"watchers"`
}

// GetWatchers returns watcher details for an issue.
func (c *Client) GetWatchers(ctx context.Context, idOrKey string) (*Watchers, error) {
	var out Watchers
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/watchers", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddWatcher requires a JSON string body containing the accountId.
func (c *Client) AddWatcher(ctx context.Context, idOrKey, accountId string) error {
	b, _ := json.Marshal(accountId)
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/watchers", nil, strings.NewReader(string(b)), nil)
}

// RemoveWatcher removes a user from an issue's watchers.
func (c *Client) RemoveWatcher(ctx context.Context, idOrKey, accountId string) error {
	q := url.Values{}
	q.Set("accountId", accountId)
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/watchers", q, nil, nil)
}
