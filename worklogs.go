package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Worklog operations in this file cover Jira issue worklog listing and mutation endpoints.

// Worklog represents a Jira worklog entry.
type Worklog struct {
	// ID is the Jira worklog identifier.
	ID     string `json:"id"`
	Author *struct {
		// DisplayName is the worklog author's display name.
		DisplayName string `json:"displayName"`
		// AccountID is the Atlassian account identifier of the worklog author.
		AccountID string `json:"accountId"`
	} `json:"author"`
	// TimeSpent is Jira's human-readable duration string.
	TimeSpent string `json:"timeSpent"`
	// TimeSpentSeconds is the logged duration in seconds.
	TimeSpentSeconds int `json:"timeSpentSeconds"`
	// Started is the worklog start timestamp in Jira's wire format.
	Started string `json:"started"`
	// Comment is the raw worklog comment payload when Jira includes one.
	Comment any `json:"comment"`
}

// WorklogList is the paged response envelope returned by Jira worklog listing endpoints.
type WorklogList struct {
	// StartAt is the offset Jira reports for the current page.
	StartAt int `json:"startAt"`
	// MaxResults is the page size Jira applied to the request.
	MaxResults int `json:"maxResults"`
	// Total is the total number of worklogs when Jira provides it.
	Total int `json:"total"`
	// Worklogs contains the worklogs returned for the current page.
	Worklogs []Worklog `json:"worklogs"`
}

// ListWorklogs returns a [WorklogList] page for an issue.
func (c *Client) ListWorklogs(ctx context.Context, idOrKey string) (*WorklogList, error) {
	var out WorklogList
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListWorklogsPage returns a [WorklogList] page for an issue with explicit paging controls.
func (c *Client) ListWorklogsPage(ctx context.Context, idOrKey string, startAt, maxResults int) (*WorklogList, error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out WorklogList
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetWorklog fetches a single worklog entry from an issue.
func (c *Client) GetWorklog(ctx context.Context, idOrKey, worklogID string) (*Worklog, error) {
	var out Worklog
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddWorklog creates a worklog entry on an issue.
func (c *Client) AddWorklog(ctx context.Context, idOrKey string, timeSpentSeconds int, started string, adfComment map[string]any) (*Worklog, error) {
	body := map[string]any{"timeSpentSeconds": timeSpentSeconds}
	if started != "" {
		body["started"] = started
	}
	if adfComment != nil {
		body["comment"] = adfComment
	}
	var out Worklog
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateWorklog updates a worklog entry on an issue.
func (c *Client) UpdateWorklog(ctx context.Context, idOrKey, worklogID string, payload map[string]any) (*Worklog, error) {
	var out Worklog
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteWorklog removes a worklog entry from an issue.
func (c *Client) DeleteWorklog(ctx context.Context, idOrKey, worklogID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID), nil, nil, nil)
}

// BulkDeleteWorklogs removes multiple worklogs from an issue.
func (c *Client) BulkDeleteWorklogs(ctx context.Context, idOrKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog", nil, toJSONReader(payload), nil)
}

// MoveWorklogs moves worklogs from one issue to another using Jira's bulk move endpoint.
func (c *Client) MoveWorklogs(ctx context.Context, idOrKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/move", nil, toJSONReader(payload), nil)
}

// ListUpdatedWorklogs returns worklog IDs updated since the supplied timestamp.
func (c *Client) ListUpdatedWorklogs(ctx context.Context, since int64) (map[string]any, error) {
	q := url.Values{}
	if since > 0 {
		q.Set("since", strconv.FormatInt(since, 10))
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/worklog/updated", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListDeletedWorklogs returns worklog IDs deleted since the supplied timestamp.
func (c *Client) ListDeletedWorklogs(ctx context.Context, since int64) (map[string]any, error) {
	q := url.Values{}
	if since > 0 {
		q.Set("since", strconv.FormatInt(since, 10))
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/worklog/deleted", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetWorklogsByIDs fetches worklogs by ID using Jira's bulk worklog endpoint.
func (c *Client) GetWorklogsByIDs(ctx context.Context, ids []int64, expand string) ([]Worklog, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	bodyIDs := make([]any, 0, len(ids))
	for _, id := range ids {
		bodyIDs = append(bodyIDs, id)
	}
	var out []Worklog
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/worklog/list", q, toJSONReader(map[string]any{"ids": bodyIDs}), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListWorklogPropertyKeys lists property keys for a worklog.
func (c *Client) ListWorklogPropertyKeys(ctx context.Context, idOrKey, worklogID string) (*PropertyKeys, error) {
	var out PropertyKeys
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID)+"/properties", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetWorklogProperty fetches a worklog property by key.
func (c *Client) GetWorklogProperty(ctx context.Context, idOrKey, worklogID, propertyKey string) (*EntityProperty, error) {
	var out EntityProperty
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID)+"/properties/"+c.pathSegment(propertyKey), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetWorklogProperty sets a worklog property value.
func (c *Client) SetWorklogProperty(ctx context.Context, idOrKey, worklogID, propertyKey string, value any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID)+"/properties/"+c.pathSegment(propertyKey), nil, toJSONValueReader(value), nil)
}

// DeleteWorklogProperty removes a worklog property.
func (c *Client) DeleteWorklogProperty(ctx context.Context, idOrKey, worklogID, propertyKey string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/worklog/"+c.pathSegment(worklogID)+"/properties/"+c.pathSegment(propertyKey), nil, nil, nil)
}
