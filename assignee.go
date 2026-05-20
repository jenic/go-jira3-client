package jira

import (
	"context"
	"net/http"
)

// Assignee operations in this file cover direct assignee updates on issues.

// SetAssignee sets the assignee using accountId. Pass empty accountId to unassign.
func (c *Client) SetAssignee(ctx context.Context, idOrKey, accountId string) error {
	body := map[string]any{"accountId": nil}
	if accountId != "" {
		body["accountId"] = accountId
	}
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/assignee", nil, toJSONReader(body), nil)
}
