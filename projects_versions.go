package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Project version helpers in this file cover listing and mutation of versions.

// Version represents a Jira project version entry.
type Version struct {
	// ID is the Jira version identifier.
	ID string `json:"id"`
	// Name is the display name of the version.
	Name string `json:"name"`
	// Released reports whether Jira marks the version as released.
	Released bool `json:"released"`
	// Archived reports whether Jira marks the version as archived.
	Archived bool `json:"archived"`
	// ProjectID is the numeric Jira project identifier that owns the version.
	ProjectID int64 `json:"projectId"`
}

// ListVersions returns versions for a project.
func (c *Client) ListVersions(ctx context.Context, projectIdOrKey string) ([]Version, error) {
	var out []Version
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/project/"+url.PathEscape(projectIdOrKey)+"/versions", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateVersion creates a version for a project by id.
func (c *Client) CreateVersion(ctx context.Context, name string, projectID int64) (*Version, error) {
	body := map[string]any{"name": name, "projectId": strconv.FormatInt(projectID, 10)}
	var out Version
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/version", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateVersion updates a version's fields by id.
func (c *Client) UpdateVersion(ctx context.Context, id string, fields map[string]any) (*Version, error) {
	var out Version
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/version/"+url.PathEscape(id), nil, toJSONReader(fields), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
