package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Issue mutation helpers in this file wrap Jira create, edit, delete, and bulk edit endpoints.

// CreateIssue creates a single issue via /rest/api/3/issue.
// payload must follow Jira v3 issue create schema: { "fields": { ... } }
func (c *Client) CreateIssue(ctx context.Context, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// BulkCreateIssues creates multiple issues in one request via /rest/api/3/issue/bulk.
// Supply an array of issue objects under key "issueUpdates".
func (c *Client) BulkCreateIssues(ctx context.Context, issues []map[string]any) (map[string]any, error) {
	body := map[string]any{"issueUpdates": issues}
	var out map[string]any
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/bulk", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// EditIssue updates an issue via PUT /rest/api/3/issue/{idOrKey}.
// payload can contain "fields" and/or "update" blocks.
func (c *Client) EditIssue(ctx context.Context, idOrKey string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/issue/"+c.pathSegment(idOrKey), nil, toJSONReader(payload), nil)
}

// DeleteIssue deletes an issue via DELETE /rest/api/3/issue/{idOrKey}.
func (c *Client) DeleteIssue(ctx context.Context, idOrKey string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey), nil, nil, nil)
}

// BulkDeleteIssues deletes multiple issues via POST /rest/api/3/bulk/issues/delete.
// If deleteSubtasks is true, subtasks of the specified issues are also deleted.
func (c *Client) BulkDeleteIssues(ctx context.Context, idsOrKeys []string, deleteSubtasks bool) error {
	// Jira Cloud v3 expects selectedIssueIdsOrKeys
	body := map[string]any{
		"selectedIssueIdsOrKeys": idsOrKeys,
		"deleteSubtasks":         deleteSubtasks,
	}
	return c.do(ctx, http.MethodPost, "/rest/api/3/bulk/issues/delete", nil, toJSONReader(body), nil)
}

// BulkEditIssuesFields edits fields for multiple issues via POST /rest/api/3/bulk/issues/fields.
// Provide either fields and/or update blocks consistent with the single-issue edit API.
// Payload conforms to the v3 Bulk Edit Fields spec requiring editedFieldsInput,
// selectedActions, and selectedIssueIdsOrKeys.
func (c *Client) BulkEditIssuesFields(ctx context.Context, idsOrKeys []string, fields map[string]any, update map[string]any) error {
	// Construct payload as per IssueBulkEditPayload:
	// {
	//   selectedIssueIdsOrKeys: [...],
	//   selectedActions: [fieldId,...],
	//   editedFieldsInput: { JiraIssueFields... }
	// }
	selectedActions := []any{}
	edited := map[string]any{}

	// Support labels via labelsFields with ADD semantics
	if v, ok := fields["labels"]; ok {
		var labelsArr []any
		switch vv := v.(type) {
		case []string:
			for _, s := range vv {
				s = strings.TrimSpace(s)
				if s != "" {
					labelsArr = append(labelsArr, map[string]any{"name": s})
				}
			}
		case []any:
			for _, it := range vv {
				switch x := it.(type) {
				case string:
					xs := strings.TrimSpace(x)
					if xs != "" {
						labelsArr = append(labelsArr, map[string]any{"name": xs})
					}
				case map[string]any:
					// accept pre-shaped {name:...}
					if n, _ := x["name"].(string); strings.TrimSpace(n) != "" {
						labelsArr = append(labelsArr, map[string]any{"name": n})
					}
				}
			}
		case string:
			s := strings.TrimSpace(vv)
			if s != "" {
				labelsArr = append(labelsArr, map[string]any{"name": s})
			}
		}
		if len(labelsArr) > 0 {
			edited["labelsFields"] = []any{
				map[string]any{
					"fieldId":                        "labels",
					"bulkEditMultiSelectFieldOption": "ADD",
					"labels":                         labelsArr,
				},
			}
			selectedActions = append(selectedActions, "labels")
		}
		delete(fields, "labels")
	}

	// Support summary via singleLineTextFields
	if v, ok := fields["summary"]; ok {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			edited["singleLineTextFields"] = []any{
				map[string]any{"fieldId": "summary", "text": s},
			}
			selectedActions = append(selectedActions, "summary")
		}
		delete(fields, "summary")
	}

	// If there are remaining fields, we don't have a generic mapping here.
	if len(fields) > 0 {
		// Best-effort: fail fast with a clear error to avoid sending an invalid payload.
		return fmt.Errorf("bulk edit: unsupported fields in bulk payload: %v", mapsKeys(fields))
	}

	body := map[string]any{
		"selectedIssueIdsOrKeys": idsOrKeys,
		"selectedActions":        selectedActions,
		"editedFieldsInput":      edited,
	}
	return c.do(ctx, http.MethodPost, "/rest/api/3/bulk/issues/fields", nil, toJSONReader(body), nil)
}

// mapsKeys returns the keys of m in unspecified order for error reporting.
func mapsKeys(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

// toJSONReader marshals m and returns a strings.Reader over the resulting JSON body.
func toJSONReader(m map[string]any) *strings.Reader {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	return strings.NewReader(string(b))
}

func toJSONValueReader(v any) *strings.Reader {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return strings.NewReader(string(b))
}
