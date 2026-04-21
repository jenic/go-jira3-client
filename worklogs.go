package jira

import (
	"context"
	"net/http"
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
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+idOrKey+"/worklog", nil, nil, &out); err != nil {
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
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+idOrKey+"/worklog", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteWorklog removes a worklog entry from an issue.
func (c *Client) DeleteWorklog(ctx context.Context, idOrKey, worklogID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+idOrKey+"/worklog/"+worklogID, nil, nil, nil)
}
