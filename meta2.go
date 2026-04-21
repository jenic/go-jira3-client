package jira

import (
	"context"
	"net/http"
)

// Reference metadata helpers in this file cover priorities, statuses, and resolutions.

// Priority represents a Jira priority entry.
type Priority struct {
	// ID is the Jira priority identifier.
	ID string `json:"id"`
	// Name is the display name of the priority.
	Name string `json:"name"`
}

// Status represents a Jira status entry.
type Status struct {
	// ID is the Jira status identifier.
	ID string `json:"id"`
	// Name is the display name of the status.
	Name string `json:"name"`
}

// Resolution represents a Jira resolution entry.
type Resolution struct {
	// ID is the Jira resolution identifier.
	ID string `json:"id"`
	// Name is the display name of the resolution.
	Name string `json:"name"`
}

// ListPriorities returns all configured priorities.
func (c *Client) ListPriorities(ctx context.Context) ([]Priority, error) {
	var out []Priority
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/priority", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListStatuses returns all configured statuses.
func (c *Client) ListStatuses(ctx context.Context) ([]Status, error) {
	var out []Status
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/status", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListResolutions returns all configured resolutions.
func (c *Client) ListResolutions(ctx context.Context) ([]Resolution, error) {
	var out []Resolution
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/resolution", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
