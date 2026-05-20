package jira

import (
	"context"
	"net/http"
	"net/url"
)

// ListPermissionSchemes lists permission schemes.
func (c *Client) ListPermissionSchemes(ctx context.Context, expand string) (map[string]any, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/permissionscheme", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPermissionScheme fetches a permission scheme.
func (c *Client) GetPermissionScheme(ctx context.Context, schemeID, expand string) (*PermissionScheme, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out PermissionScheme
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreatePermissionScheme creates a permission scheme.
func (c *Client) CreatePermissionScheme(ctx context.Context, payload map[string]any, expand string) (*PermissionScheme, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out PermissionScheme
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/permissionscheme", q, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdatePermissionScheme updates a permission scheme.
func (c *Client) UpdatePermissionScheme(ctx context.Context, schemeID string, payload map[string]any, expand string) (*PermissionScheme, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out PermissionScheme
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID), q, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeletePermissionScheme deletes a permission scheme.
func (c *Client) DeletePermissionScheme(ctx context.Context, schemeID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID), nil, nil, nil)
}

// ListPermissionSchemeGrants lists grants in a permission scheme.
func (c *Client) ListPermissionSchemeGrants(ctx context.Context, schemeID, expand string) (map[string]any, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID)+"/permission", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPermissionSchemeGrant fetches one grant from a permission scheme.
func (c *Client) GetPermissionSchemeGrant(ctx context.Context, schemeID, permissionID, expand string) (*PermissionGrant, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out PermissionGrant
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID)+"/permission/"+c.pathSegment(permissionID), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreatePermissionGrant creates a grant in a permission scheme.
func (c *Client) CreatePermissionGrant(ctx context.Context, schemeID string, payload map[string]any, expand string) (*PermissionGrant, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out PermissionGrant
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID)+"/permission", q, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeletePermissionSchemeGrant deletes a grant from a permission scheme.
func (c *Client) DeletePermissionSchemeGrant(ctx context.Context, schemeID, permissionID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/permissionscheme/"+c.pathSegment(schemeID)+"/permission/"+c.pathSegment(permissionID), nil, nil, nil)
}
