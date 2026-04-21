package jira

import (
	"context"
	"net/http"
	"net/url"
)

// Project component helpers in this file cover listing, creation, and deletion of components.

// Component represents a Jira project component.
type Component struct {
	// ID is the Jira component identifier.
	ID string `json:"id"`
	// Name is the display name of the component.
	Name string `json:"name"`
	// ProjectID is the numeric Jira project identifier that owns the component.
	ProjectID int64 `json:"projectId"`
}

// ListComponents returns components for a project.
func (c *Client) ListComponents(ctx context.Context, projectIdOrKey string) ([]Component, error) {
	var out []Component
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/project/"+url.PathEscape(projectIdOrKey)+"/components", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateComponent creates a component using project key per v3 API.
// The API expects the "project" field to be the project key (string).
func (c *Client) CreateComponent(ctx context.Context, name string, projectKey string) (*Component, error) {
	body := map[string]any{"name": name, "project": projectKey}
	var out Component
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/component", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteComponent removes a component by id.
func (c *Client) DeleteComponent(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/component/"+url.PathEscape(id), nil, nil, nil)
}
