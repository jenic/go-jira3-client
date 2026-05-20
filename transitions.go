package jira

import (
	"context"
	"net/http"
)

// Workflow transition helpers in this file cover single-issue and bulk transitions.

// Transition represents an available workflow transition for an issue.
type Transition struct {
	// ID is the Jira transition identifier.
	ID string `json:"id"`
	// Name is the display name of the transition.
	Name string `json:"name"`
	To   struct {
		// Name is the destination workflow status name.
		Name           string `json:"name"`
		StatusCategory struct {
			// Name is the Jira status category name for the destination status.
			Name string `json:"name"`
		} `json:"statusCategory"`
	} `json:"to"`
}

type transitionsResp struct {
	Transitions []Transition `json:"transitions"`
}

// ListTransitions lists available transitions for an issue.
func (c *Client) ListTransitions(ctx context.Context, idOrKey string) ([]Transition, error) {
	var out transitionsResp
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/transitions", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Transitions, nil
}

// DoTransition performs a transition with optional fields and update blocks.
func (c *Client) DoTransition(ctx context.Context, idOrKey, transitionID string, fields map[string]any, update map[string]any) error {
	body := map[string]any{
		"transition": map[string]string{"id": transitionID},
	}
	if len(fields) > 0 {
		body["fields"] = fields
	}
	if len(update) > 0 {
		body["update"] = update
	}
	return c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/transitions", nil, toJSONReader(body), nil)
}

// BulkTransitionGroup represents a batch of issues to receive the same transition and optional payload.
type BulkTransitionGroup struct {
	// Issues is the list of issue IDs or keys to transition together.
	Issues []string
	// TransitionID is the Jira transition identifier to apply.
	TransitionID string
	// Fields is an optional fields payload sent with the transition.
	Fields map[string]any
	// Update is an optional update payload sent with the transition.
	Update map[string]any
}

// BulkTransitionIssues performs transitions for many issues using the v3 bulk API.
// POST /rest/api/3/bulk/issues/transition
func (c *Client) BulkTransitionIssues(ctx context.Context, groups []BulkTransitionGroup) error {
	var arr []map[string]any
	for _, g := range groups {
		if len(g.Issues) == 0 || g.TransitionID == "" {
			continue
		}
		// Jira Cloud v3 expects "selectedIssueIdsOrKeys" and "transitionId" per entry
		entry := map[string]any{
			"selectedIssueIdsOrKeys": g.Issues,
			"transitionId":           g.TransitionID,
		}
		if len(g.Fields) > 0 {
			entry["fields"] = g.Fields
		}
		if len(g.Update) > 0 {
			entry["update"] = g.Update
		}
		arr = append(arr, entry)
	}
	if len(arr) == 0 {
		return nil
	}
	// Jira Cloud v3 expects the top-level key to be "bulkTransitionInputs".
	body := map[string]any{"bulkTransitionInputs": arr}
	return c.do(ctx, http.MethodPost, "/rest/api/3/bulk/issues/transition", nil, toJSONReader(body), nil)
}
