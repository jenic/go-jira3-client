package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Additional issue type helpers in this file expose endpoints that include hierarchy metadata.

// ProjectIssueTypesWithHierarchy lists issue types available for a project,
// including Jira's hierarchy level metadata for each type.
func (c *Client) ProjectIssueTypesWithHierarchy(ctx context.Context, projectID int64) ([]IssueType, error) {
	q := url.Values{}
	q.Set("projectId", strconv.FormatInt(projectID, 10))
	var out []IssueType
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issuetype/project", q, nil, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("project %d returned no issue types", projectID)
	}
	return out, nil
}
