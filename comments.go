package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Comment operations in this file cover Jira issue comments and simple ADF helpers.

// Comment represents a minimal comment structure.
type Comment struct {
	// ID is the Jira comment identifier.
	ID string `json:"id"`
	// Body is the raw Jira comment body, typically Atlassian Document Format content.
	Body   any `json:"body"`
	Author *struct {
		// AccountID is the Atlassian account identifier of the comment author.
		AccountID string `json:"accountId"`
		// DisplayName is the comment author's display name.
		DisplayName string `json:"displayName"`
	} `json:"author"`
	// Created is the comment creation timestamp in Jira's wire format.
	Created string `json:"created"`
	// Updated is the comment update timestamp in Jira's wire format.
	Updated string `json:"updated"`
}

// CommentList is the paged response envelope returned by Jira comment listing endpoints.
type CommentList struct {
	// StartAt is the offset Jira reports for the current page.
	StartAt int `json:"startAt"`
	// MaxResults is the page size Jira applied to the request.
	MaxResults int `json:"maxResults"`
	// Total is the total number of comments when Jira provides it.
	Total int `json:"total"`
	// Comments contains the comments returned for the current page.
	Comments []Comment `json:"comments"`
}

// ListComments returns a [CommentList] page for an issue.
func (c *Client) ListComments(ctx context.Context, idOrKey string, startAt, maxResults int) (*CommentList, error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out CommentList
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/comment", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddComment posts a new comment. The body is expected as Atlassian Document Format (ADF) structure.
func (c *Client) AddComment(ctx context.Context, idOrKey string, adf map[string]any) (*Comment, error) {
	var out Comment
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/comment", nil, toJSONReader(map[string]any{"body": adf}), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteComment removes a comment from an issue.
func (c *Client) DeleteComment(ctx context.Context, idOrKey, commentID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/comment/"+c.pathSegment(commentID), nil, nil, nil)
}

// BuildADFParagraph creates a basic ADF document from plain text.
func BuildADFParagraph(text string) map[string]any {
	return map[string]any{
		"type":    "doc",
		"version": 1,
		"content": []any{
			map[string]any{
				"type": "paragraph",
				"content": []any{
					map[string]any{"type": "text", "text": text},
				},
			},
		},
	}
}
