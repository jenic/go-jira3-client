package jira

import (
	"context"
	"net/http"
)

// ListIssueTypeSchemes lists issue type schemes.
func (c *Client) ListIssueTypeSchemes(ctx context.Context, startAt, maxResults int, IDs []string) (*Page[IssueTypeScheme], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range IDs {
		q.Add("id", id)
	}
	var out Page[IssueTypeScheme]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescheme", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateIssueTypeScheme creates an issue type scheme.
func (c *Client) CreateIssueTypeScheme(ctx context.Context, payload map[string]any) (*IssueTypeScheme, error) {
	var out IssueTypeScheme
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issuetypescheme", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateIssueTypeScheme updates an issue type scheme.
func (c *Client) UpdateIssueTypeScheme(ctx context.Context, schemeID string, payload map[string]any) (*IssueTypeScheme, error) {
	var out IssueTypeScheme
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescheme/"+c.pathSegment(schemeID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssueTypeScheme deletes an issue type scheme.
func (c *Client) DeleteIssueTypeScheme(ctx context.Context, schemeID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuetypescheme/"+c.pathSegment(schemeID), nil, nil, nil)
}

// ListIssueTypeSchemeMappings lists issue type scheme mappings.
func (c *Client) ListIssueTypeSchemeMappings(ctx context.Context, startAt, maxResults int, schemeIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range schemeIDs {
		q.Add("issueTypeSchemeId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescheme/mapping", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListIssueTypeSchemesForProjects lists issue type schemes assigned to projects.
func (c *Client) ListIssueTypeSchemesForProjects(ctx context.Context, startAt, maxResults int, projectIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range projectIDs {
		q.Add("projectId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescheme/project", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AssignIssueTypeSchemeToProject assigns an issue type scheme to a project.
func (c *Client) AssignIssueTypeSchemeToProject(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescheme/project", nil, toJSONReader(payload), nil)
}

// AddIssueTypesToIssueTypeScheme adds issue types to an issue type scheme.
func (c *Client) AddIssueTypesToIssueTypeScheme(ctx context.Context, schemeID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescheme/"+c.pathSegment(schemeID)+"/issuetype", nil, toJSONReader(payload), nil)
}

// MoveIssueTypesInIssueTypeScheme changes issue type order in an issue type scheme.
func (c *Client) MoveIssueTypesInIssueTypeScheme(ctx context.Context, schemeID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescheme/"+c.pathSegment(schemeID)+"/issuetype/move", nil, toJSONReader(payload), nil)
}

// RemoveIssueTypeFromIssueTypeScheme removes an issue type from an issue type scheme.
func (c *Client) RemoveIssueTypeFromIssueTypeScheme(ctx context.Context, schemeID, issueTypeID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuetypescheme/"+c.pathSegment(schemeID)+"/issuetype/"+c.pathSegment(issueTypeID), nil, nil, nil)
}

// ListIssueTypeScreenSchemes lists issue type screen schemes.
func (c *Client) ListIssueTypeScreenSchemes(ctx context.Context, startAt, maxResults int, IDs []string) (*Page[IssueTypeScreenScheme], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range IDs {
		q.Add("id", id)
	}
	var out Page[IssueTypeScreenScheme]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescreenscheme", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateIssueTypeScreenScheme creates an issue type screen scheme.
func (c *Client) CreateIssueTypeScreenScheme(ctx context.Context, payload map[string]any) (*IssueTypeScreenScheme, error) {
	var out IssueTypeScreenScheme
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issuetypescreenscheme", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateIssueTypeScreenScheme updates an issue type screen scheme.
func (c *Client) UpdateIssueTypeScreenScheme(ctx context.Context, schemeID string, payload map[string]any) (*IssueTypeScreenScheme, error) {
	var out IssueTypeScreenScheme
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssueTypeScreenScheme deletes an issue type screen scheme.
func (c *Client) DeleteIssueTypeScreenScheme(ctx context.Context, schemeID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID), nil, nil, nil)
}

// ListIssueTypeScreenSchemeMappings lists issue type screen scheme mappings.
func (c *Client) ListIssueTypeScreenSchemeMappings(ctx context.Context, startAt, maxResults int, schemeIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range schemeIDs {
		q.Add("issueTypeScreenSchemeId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescreenscheme/mapping", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListIssueTypeScreenSchemesForProjects lists issue type screen schemes assigned to projects.
func (c *Client) ListIssueTypeScreenSchemesForProjects(ctx context.Context, startAt, maxResults int, projectIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range projectIDs {
		q.Add("projectId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescreenscheme/project", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProjectsForIssueTypeScreenScheme lists projects assigned to one issue type screen scheme.
func (c *Client) ListProjectsForIssueTypeScreenScheme(ctx context.Context, schemeID string, startAt, maxResults int, query string) (*Page[Project], error) {
	q := pageQuery(startAt, maxResults)
	if query != "" {
		q.Set("query", query)
	}
	var out Page[Project]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID)+"/project", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AssignIssueTypeScreenSchemeToProject assigns an issue type screen scheme to a project.
func (c *Client) AssignIssueTypeScreenSchemeToProject(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescreenscheme/project", nil, toJSONReader(payload), nil)
}

// AppendIssueTypeScreenSchemeMappings appends mappings to an issue type screen scheme.
func (c *Client) AppendIssueTypeScreenSchemeMappings(ctx context.Context, schemeID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID)+"/mapping", nil, toJSONReader(payload), nil)
}

// UpdateIssueTypeScreenSchemeDefault updates the default screen scheme for an issue type screen scheme.
func (c *Client) UpdateIssueTypeScreenSchemeDefault(ctx context.Context, schemeID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID)+"/mapping/default", nil, toJSONReader(payload), nil)
}

// RemoveIssueTypeScreenSchemeMappings removes mappings from an issue type screen scheme.
func (c *Client) RemoveIssueTypeScreenSchemeMappings(ctx context.Context, schemeID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issuetypescreenscheme/"+c.pathSegment(schemeID)+"/mapping/remove", nil, toJSONReader(payload), nil)
}
