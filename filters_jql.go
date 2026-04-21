package jira

import (
	"context"
	"net/http"
)

// Filter and JQL helpers in this file cover saved filters and parser endpoints.

// Filter represents a saved Jira filter.
type Filter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	JQL  string `json:"jql"`
}

// ListMyFilters returns the current user's filters.
func (c *Client) ListMyFilters(ctx context.Context) ([]Filter, error) {
	var out []Filter
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/my", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetFilter fetches a filter by id.
func (c *Client) GetFilter(ctx context.Context, id string) (*Filter, error) {
	var out Filter
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/"+id, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// JQLParseResult summarizes the first query's validity and any parse errors.
type JQLParseResult struct {
	Valid  bool       `json:"valid"`
	Errors []JQLError `json:"errors,omitempty"`
}

// JQLError describes a single parse error returned by the JQL parser.
type JQLError struct {
	Message string `json:"message"`
	Type    string `json:"type,omitempty"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
}

// ParseJQL posts to the JQL parse endpoint and returns a simplified result.
func (c *Client) ParseJQL(ctx context.Context, jql string) (*JQLParseResult, error) {
	body := map[string]any{"queries": []string{jql}}
	var out struct {
		// Some responses use queryStrings, others queries; support both
		QueryStrings []struct {
			Valid  bool       `json:"valid"`
			Errors []JQLError `json:"errors"`
		} `json:"queryStrings"`
		Queries []struct {
			Valid  bool       `json:"valid"`
			Errors []JQLError `json:"errors"`
		} `json:"queries"`
	}
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/jql/parse", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	if len(out.QueryStrings) > 0 {
		qs := out.QueryStrings[0]
		return &JQLParseResult{Valid: qs.Valid, Errors: qs.Errors}, nil
	}
	if len(out.Queries) > 0 {
		q := out.Queries[0]
		return &JQLParseResult{Valid: q.Valid, Errors: q.Errors}, nil
	}
	// No entries; treat as invalid with no details
	return &JQLParseResult{Valid: false}, nil
}

// ValidateJQL returns only the validity as a convenience wrapper.
func (c *Client) ValidateJQL(ctx context.Context, jql string) (bool, error) {
	res, err := c.ParseJQL(ctx, jql)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, nil
	}
	return res.Valid, nil
}
