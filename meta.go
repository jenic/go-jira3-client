package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Metadata helpers in this file cover fields and create-meta field availability.

// Field represents a global field entry from /rest/api/3/field.
type Field struct {
	// ID is the Jira field identifier, such as summary or customfield_10010.
	ID string `json:"id"`
	// Name is the display name of the field.
	Name   string `json:"name"`
	Schema struct {
		// Type is the Jira field schema type, such as string or array.
		Type string `json:"type"`
		// System is the built-in Jira system field name when the field is not custom.
		System string `json:"system"`
		// Custom is the custom field type key when Jira reports one.
		Custom string `json:"custom"`
	} `json:"schema"`
}

// ListFields returns all global field definitions.
func (c *Client) ListFields(ctx context.Context) ([]Field, error) {
	var out []Field
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FieldMeta represents field metadata from createmeta/editmeta, keyed by field id.
type FieldMeta struct {
	// Name is the display name of the field.
	Name string `json:"name"`
	// Required reports whether Jira marks the field as required for the create request.
	Required bool `json:"required"`
	Schema   struct {
		// Type is the Jira field schema type, such as string or array.
		Type string `json:"type"`
		// System is the built-in Jira system field name when the field is not custom.
		System string `json:"system"`
		// Custom is the custom field type key when Jira reports one.
		Custom string `json:"custom"`
	} `json:"schema"`
}

// CreateMetaFields fetches fields available for creation for a specific project and issue type.
func (c *Client) CreateMetaFields(ctx context.Context, projectID int64, issueTypeID int64) (map[string]FieldMeta, error) {
	q := url.Values{}
	q.Set("projectIds", strconv.FormatInt(projectID, 10))
	q.Set("issuetypeIds", strconv.FormatInt(issueTypeID, 10))
	q.Set("expand", "projects.issuetypes.fields")
	// Response shape: projects[0].issuetypes[0].fields is a map of fieldId -> FieldMeta
	var resp struct {
		Projects []struct {
			IssueTypes []struct {
				Fields map[string]FieldMeta `json:"fields"`
			} `json:"issuetypes"`
		} `json:"projects"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/createmeta", q, nil, &resp); err != nil {
		return nil, err
	}
	if len(resp.Projects) == 0 || len(resp.Projects[0].IssueTypes) == 0 {
		return map[string]FieldMeta{}, nil
	}
	return resp.Projects[0].IssueTypes[0].Fields, nil
}
