package jira

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// Issue fetch and link-type helpers in this file cover basic issue retrieval endpoints.

// IssueLinkType describes an issue link type with inward/outward labels.
type IssueLinkType struct {
	// ID is the Jira issue link type identifier.
	ID string `json:"id"`
	// Name is the display name of the link type.
	Name string `json:"name"`
	// Inward is the label Jira uses from the inward issue perspective.
	Inward string `json:"inward"`
	// Outward is the label Jira uses from the outward issue perspective.
	Outward string `json:"outward"`
}

// ListIssueLinkTypes lists all available issue link types.
func (c *Client) ListIssueLinkTypes(ctx context.Context) ([]IssueLinkType, error) {
	var out struct {
		IssueLinkTypes []IssueLinkType `json:"issueLinkTypes"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issueLinkType", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.IssueLinkTypes, nil
}

// GetIssue fetches a single issue with optional fields.
func (c *Client) GetIssue(ctx context.Context, idOrKey string, fields []string) (*Issue, error) {
	var q url.Values
	if len(fields) > 0 {
		q = url.Values{}
		q.Set("fields", strings.Join(fields, ","))
	}
	var out Issue
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RawIssue represents a minimally typed issue with all fields preserved as a map.
// RawIssue should be used when callers need access to custom fields or arbitrary
// field values that are not modeled by the Issue struct.
type RawIssue struct {
	// Key is the Jira issue key.
	Key string `json:"key"`
	// Fields contains the raw field payload as returned by Jira.
	Fields map[string]any `json:"fields"`
}

// GetIssueRaw fetches a single issue and decodes the response with a generic
// fields map so that callers can inspect custom fields and arbitrary values.
// If fields is non-empty, only those fields will be returned by Jira.
func (c *Client) GetIssueRaw(ctx context.Context, idOrKey string, fields []string) (*RawIssue, error) {
	var q url.Values
	if len(fields) > 0 {
		q = url.Values{}
		q.Set("fields", strings.Join(fields, ","))
	}
	var out RawIssue
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
