package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// IssueSecuritySearchParams contains paging controls for issue security searches.
type IssueSecuritySearchParams struct {
	// StartAt is the first result offset.
	StartAt int
	// MaxResults is the requested page size.
	MaxResults int
	// ID filters by security scheme IDs where supported.
	ID []string
	// ProjectID filters by project IDs where supported.
	ProjectID []string
}

func issueSecurityQuery(p IssueSecuritySearchParams) url.Values {
	q := url.Values{}
	if p.StartAt > 0 {
		q.Set("startAt", strconv.Itoa(p.StartAt))
	}
	if p.MaxResults > 0 {
		q.Set("maxResults", strconv.Itoa(p.MaxResults))
	}
	for _, id := range p.ID {
		q.Add("id", id)
	}
	for _, id := range p.ProjectID {
		q.Add("projectId", id)
	}
	return q
}

// ListIssueSecuritySchemes lists issue security schemes.
func (c *Client) ListIssueSecuritySchemes(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchIssueSecuritySchemes searches issue security schemes.
func (c *Client) SearchIssueSecuritySchemes(ctx context.Context, p IssueSecuritySearchParams) (*Page[IssueSecurityScheme], error) {
	var out Page[IssueSecurityScheme]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/search", issueSecurityQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIssueSecurityScheme fetches one issue security scheme.
func (c *Client) GetIssueSecurityScheme(ctx context.Context, id string) (*IssueSecurityScheme, error) {
	var out IssueSecurityScheme
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateIssueSecurityScheme creates an issue security scheme.
func (c *Client) CreateIssueSecurityScheme(ctx context.Context, payload map[string]any) (*IssueSecurityScheme, error) {
	var out IssueSecurityScheme
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issuesecurityschemes", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateIssueSecurityScheme updates an issue security scheme.
func (c *Client) UpdateIssueSecurityScheme(ctx context.Context, id string, payload map[string]any) (*IssueSecurityScheme, error) {
	var out IssueSecurityScheme
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(id), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssueSecurityScheme deletes an issue security scheme.
func (c *Client) DeleteIssueSecurityScheme(ctx context.Context, schemeID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID), nil, nil, nil)
}

// ListSecurityLevels lists issue security levels.
func (c *Client) ListSecurityLevels(ctx context.Context, p IssueSecuritySearchParams) (*Page[IssueSecurityLevel], error) {
	var out Page[IssueSecurityLevel]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/level", issueSecurityQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIssueSecurityLevel fetches an issue security level.
func (c *Client) GetIssueSecurityLevel(ctx context.Context, id string) (*IssueSecurityLevel, error) {
	var out IssueSecurityLevel
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/securitylevel/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSecurityLevelMembers lists issue security level members.
func (c *Client) ListSecurityLevelMembers(ctx context.Context, p IssueSecuritySearchParams) (*Page[IssueSecurityLevelMember], error) {
	var out Page[IssueSecurityLevelMember]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/level/member", issueSecurityQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListIssueSecuritySchemeMembers lists members for one issue security scheme.
func (c *Client) ListIssueSecuritySchemeMembers(ctx context.Context, issueSecuritySchemeID string, startAt, maxResults int) (*Page[IssueSecurityLevelMember], error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out Page[IssueSecurityLevelMember]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(issueSecuritySchemeID)+"/members", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchProjectsUsingIssueSecuritySchemes lists projects using issue security schemes.
func (c *Client) SearchProjectsUsingIssueSecuritySchemes(ctx context.Context, p IssueSecuritySearchParams) (*Page[map[string]any], error) {
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuesecurityschemes/project", issueSecurityQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetDefaultIssueSecurityLevels sets default issue security levels.
func (c *Client) SetDefaultIssueSecurityLevels(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/level/default", nil, toJSONReader(payload), nil)
}

// AssociateIssueSecuritySchemesToProjects associates issue security schemes to projects.
func (c *Client) AssociateIssueSecuritySchemesToProjects(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/project", nil, toJSONReader(payload), nil)
}

// AddSecurityLevel adds issue security levels to a scheme.
func (c *Client) AddSecurityLevel(ctx context.Context, schemeID string, payload map[string]any) (*IssueSecurityLevel, error) {
	var out IssueSecurityLevel
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID)+"/level", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSecurityLevel updates an issue security level.
func (c *Client) UpdateSecurityLevel(ctx context.Context, schemeID, levelID string, payload map[string]any) (*IssueSecurityLevel, error) {
	var out IssueSecurityLevel
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID)+"/level/"+c.pathSegment(levelID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveSecurityLevel removes an issue security level from a scheme.
func (c *Client) RemoveSecurityLevel(ctx context.Context, schemeID, levelID string, replaceWith string) error {
	q := url.Values{}
	if replaceWith != "" {
		q.Set("replaceWith", replaceWith)
	}
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID)+"/level/"+c.pathSegment(levelID), q, nil, nil)
}

// AddSecurityLevelMembers adds members to an issue security level.
func (c *Client) AddSecurityLevelMembers(ctx context.Context, schemeID, levelID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID)+"/level/"+c.pathSegment(levelID)+"/member", nil, toJSONReader(payload), nil)
}

// RemoveSecurityLevelMember removes a member from an issue security level.
func (c *Client) RemoveSecurityLevelMember(ctx context.Context, schemeID, levelID, memberID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issuesecurityschemes/"+c.pathSegment(schemeID)+"/level/"+c.pathSegment(levelID)+"/member/"+c.pathSegment(memberID), nil, nil, nil)
}
