package jira

import (
	"context"
	"net/http"
	"net/url"
)

// Issue link helpers in this file cover creation, retrieval, and deletion of issue links.

// CreateIssueLink creates a link between two issues.
// linkType is the link type name (e.g., "Relates", "Blocks").
// inwardKey/outwardKey are issue keys or IDs as per Jira API.
func (c *Client) CreateIssueLink(ctx context.Context, linkType, inwardKey, outwardKey string) error {
	body := map[string]any{
		"type":         map[string]any{"name": linkType},
		"inwardIssue":  map[string]any{"key": inwardKey},
		"outwardIssue": map[string]any{"key": outwardKey},
	}
	return c.do(ctx, http.MethodPost, "/rest/api/3/issueLink", url.Values{}, toJSONReader(body), nil)
}

// IssueLinks represents the minimal subset of issuelinks field necessary to find link IDs.
type IssueLinks struct {
	Fields struct {
		// IssueLinks contains the link entries Jira returned on the issue.
		IssueLinks []struct {
			// ID is the Jira issue link identifier.
			ID   string `json:"id"`
			Type struct {
				// Name is the display name of the link type.
				Name string `json:"name"`
				// Inward is the label Jira uses from the inward issue perspective.
				Inward string `json:"inward"`
				// Outward is the label Jira uses from the outward issue perspective.
				Outward string `json:"outward"`
			} `json:"type"`
			InwardIssue *struct {
				// Key is the related issue key from the inward perspective.
				Key string `json:"key"`
			} `json:"inwardIssue"`
			OutwardIssue *struct {
				// Key is the related issue key from the outward perspective.
				Key string `json:"key"`
			} `json:"outwardIssue"`
		} `json:"issuelinks"`
	} `json:"fields"`
}

// GetIssueLinks fetches issuelinks for an issue.
func (c *Client) GetIssueLinks(ctx context.Context, key string) (*IssueLinks, error) {
	var out IssueLinks
	q := url.Values{}
	q.Set("fields", "issuelinks")
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(key), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssueLink removes a link by its link ID.
func (c *Client) DeleteIssueLink(ctx context.Context, linkID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issueLink/"+c.pathSegment(linkID), nil, nil, nil)
}
