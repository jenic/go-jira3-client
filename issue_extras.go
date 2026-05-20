package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Votes represents a Jira issue votes payload.
type Votes map[string]any

// ListIssuePropertyKeys lists property keys for an issue.
func (c *Client) ListIssuePropertyKeys(ctx context.Context, idOrKey string) (*PropertyKeys, error) {
	var out PropertyKeys
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/properties", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIssueProperty fetches an issue property by key.
func (c *Client) GetIssueProperty(ctx context.Context, idOrKey, propertyKey string) (*EntityProperty, error) {
	var out EntityProperty
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/properties/"+c.pathSegment(propertyKey), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetIssueProperty sets an issue property value.
func (c *Client) SetIssueProperty(ctx context.Context, idOrKey, propertyKey string, value any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/properties/"+c.pathSegment(propertyKey), nil, toJSONValueReader(value), nil)
}

// DeleteIssueProperty removes an issue property.
func (c *Client) DeleteIssueProperty(ctx context.Context, idOrKey, propertyKey string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/properties/"+c.pathSegment(propertyKey), nil, nil, nil)
}

// BulkSetIssueProperty sets one property across issues selected by the payload.
func (c *Client) BulkSetIssueProperty(ctx context.Context, propertyKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/properties/"+c.pathSegment(propertyKey), nil, toJSONReader(payload), nil)
}

// BulkDeleteIssueProperty deletes one property across issues selected by the payload.
func (c *Client) BulkDeleteIssueProperty(ctx context.Context, propertyKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/properties/"+c.pathSegment(propertyKey), nil, toJSONReader(payload), nil)
}

// BulkSetIssuePropertiesByList sets properties using Jira's list bulk-property payload.
func (c *Client) BulkSetIssuePropertiesByList(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/properties", nil, toJSONReader(payload), nil)
}

// BulkSetIssuePropertiesByIssue sets properties using Jira's per-issue bulk-property payload.
func (c *Client) BulkSetIssuePropertiesByIssue(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/properties/multi", nil, toJSONReader(payload), nil)
}

// GetVotes fetches vote information for an issue.
func (c *Client) GetVotes(ctx context.Context, idOrKey string) (*Votes, error) {
	var out Votes
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/votes", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddVote adds the current user's vote to an issue.
func (c *Client) AddVote(ctx context.Context, idOrKey string) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/votes", nil, nil, nil)
}

// RemoveVote removes the current user's vote from an issue.
func (c *Client) RemoveVote(ctx context.Context, idOrKey string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/votes", nil, nil, nil)
}

// ListRemoteIssueLinks lists remote links for an issue.
func (c *Client) ListRemoteIssueLinks(ctx context.Context, idOrKey, globalID string) ([]RemoteIssueLink, error) {
	q := url.Values{}
	if globalID != "" {
		q.Set("globalId", globalID)
	}
	var out []RemoteIssueLink
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateOrUpdateRemoteIssueLink creates or updates a remote link for an issue.
func (c *Client) CreateOrUpdateRemoteIssueLink(ctx context.Context, idOrKey string, payload map[string]any) (*RemoteIssueLink, error) {
	var out RemoteIssueLink
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRemoteIssueLink fetches a remote link by link ID.
func (c *Client) GetRemoteIssueLink(ctx context.Context, idOrKey, linkID string) (*RemoteIssueLink, error) {
	var out RemoteIssueLink
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink/"+c.pathSegment(linkID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRemoteIssueLink updates a remote link by link ID.
func (c *Client) UpdateRemoteIssueLink(ctx context.Context, idOrKey, linkID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink/"+c.pathSegment(linkID), nil, toJSONReader(payload), nil)
}

// DeleteRemoteIssueLink deletes a remote link by link ID.
func (c *Client) DeleteRemoteIssueLink(ctx context.Context, idOrKey, linkID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink/"+c.pathSegment(linkID), nil, nil, nil)
}

// DeleteRemoteIssueLinkByGlobalID deletes a remote link by global ID.
func (c *Client) DeleteRemoteIssueLinkByGlobalID(ctx context.Context, idOrKey, globalID string) error {
	q := url.Values{}
	if globalID != "" {
		q.Set("globalId", globalID)
	}
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/remotelink", q, nil, nil)
}

// ListChangelogs returns a page of changelog entries for an issue.
func (c *Client) ListChangelogs(ctx context.Context, idOrKey string, startAt, maxResults int) (*Page[Changelog], error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out Page[Changelog]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/changelog", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListChangelogsByIDs fetches issue changelogs by changelog IDs.
func (c *Client) ListChangelogsByIDs(ctx context.Context, idOrKey string, payload map[string]any) (*Page[Changelog], error) {
	var out Page[Changelog]
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/changelog/list", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkFetchChangelogs fetches changelogs across issues using Jira's bulk endpoint.
func (c *Client) BulkFetchChangelogs(ctx context.Context, payload map[string]any) (*Page[Changelog], error) {
	var out Page[Changelog]
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/changelog/bulkfetch", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEditMeta fetches edit metadata for an issue.
func (c *Client) GetEditMeta(ctx context.Context, idOrKey string) (*EditMeta, error) {
	var out EditMeta
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/editmeta", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NotifyIssue sends a Jira issue notification.
func (c *Client) NotifyIssue(ctx context.Context, idOrKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/notify", nil, toJSONReader(payload), nil)
}
