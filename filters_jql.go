package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Filter and JQL helpers in this file cover saved filters and parser endpoints.

// Filter represents a saved Jira filter.
type Filter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	JQL  string `json:"jql"`
}

// FilterColumn represents a configured saved-filter column.
type FilterColumn map[string]any

// FilterSearchParams contains optional filters for saved-filter search.
type FilterSearchParams struct {
	// FilterName filters by filter name.
	FilterName string
	// AccountID filters by owner account ID.
	AccountID string
	// Owner filters by owner name when Jira supports it.
	Owner string
	// GroupName filters by share group name.
	GroupName string
	// GroupID filters by share group ID.
	GroupID string
	// ProjectID filters by shared project ID.
	ProjectID string
	// ID filters by filter IDs.
	ID []string
	// OrderBy requests Jira server-side ordering.
	OrderBy string
	// Expand requests expanded response sections.
	Expand string
	// OverrideSharePermissions requests permission override where Jira allows it.
	OverrideSharePermissions bool
	// StartAt is the first result offset.
	StartAt int
	// MaxResults is the requested page size.
	MaxResults int
}

// ListMyFilters returns the current user's filters.
func (c *Client) ListMyFilters(ctx context.Context) ([]Filter, error) {
	var out []Filter
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/my", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListFavouriteFilters returns the current user's favorite filters.
func (c *Client) ListFavouriteFilters(ctx context.Context, expand string) ([]Filter, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out []Filter
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/favourite", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchFilters searches saved filters.
func (c *Client) SearchFilters(ctx context.Context, p FilterSearchParams) (*Page[Filter], error) {
	q := url.Values{}
	if p.FilterName != "" {
		q.Set("filterName", p.FilterName)
	}
	if p.AccountID != "" {
		q.Set("accountId", p.AccountID)
	}
	if p.Owner != "" {
		q.Set("owner", p.Owner)
	}
	if p.GroupName != "" {
		q.Set("groupname", p.GroupName)
	}
	if p.GroupID != "" {
		q.Set("groupId", p.GroupID)
	}
	if p.ProjectID != "" {
		q.Set("projectId", p.ProjectID)
	}
	for _, id := range p.ID {
		q.Add("id", id)
	}
	if p.OrderBy != "" {
		q.Set("orderBy", p.OrderBy)
	}
	if p.Expand != "" {
		q.Set("expand", p.Expand)
	}
	if p.OverrideSharePermissions {
		q.Set("overrideSharePermissions", "true")
	}
	if p.StartAt > 0 {
		q.Set("startAt", strconv.Itoa(p.StartAt))
	}
	if p.MaxResults > 0 {
		q.Set("maxResults", strconv.Itoa(p.MaxResults))
	}
	var out Page[Filter]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/search", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFilter fetches a filter by id.
func (c *Client) GetFilter(ctx context.Context, id string) (*Filter, error) {
	var out Filter
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateFilter creates a saved filter.
func (c *Client) CreateFilter(ctx context.Context, payload map[string]any, expand string, overrideSharePermissions bool) (*Filter, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	if overrideSharePermissions {
		q.Set("overrideSharePermissions", "true")
	}
	var out Filter
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/filter", q, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateFilter updates a saved filter.
func (c *Client) UpdateFilter(ctx context.Context, id string, payload map[string]any, expand string, overrideSharePermissions bool) (*Filter, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	if overrideSharePermissions {
		q.Set("overrideSharePermissions", "true")
	}
	var out Filter
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/filter/"+c.pathSegment(id), q, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFilter deletes a saved filter.
func (c *Client) DeleteFilter(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/filter/"+c.pathSegment(id), nil, nil, nil)
}

// SetFilterFavourite marks a filter as a favorite.
func (c *Client) SetFilterFavourite(ctx context.Context, id string, expand string) (*Filter, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out Filter
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/filter/"+c.pathSegment(id)+"/favourite", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFilterFavourite removes a filter from favorites.
func (c *Client) DeleteFilterFavourite(ctx context.Context, id string, expand string) (*Filter, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	}
	var out Filter
	if err := c.do(ctx, http.MethodDelete, "/rest/api/3/filter/"+c.pathSegment(id)+"/favourite", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChangeFilterOwner changes the owner of a saved filter.
func (c *Client) ChangeFilterOwner(ctx context.Context, id, accountID string) (*Filter, error) {
	q := url.Values{}
	q.Set("accountId", accountID)
	var out Filter
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/filter/"+c.pathSegment(id)+"/owner", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFilterColumns returns the configured columns for a filter.
func (c *Client) GetFilterColumns(ctx context.Context, id string) ([]FilterColumn, error) {
	var out []FilterColumn
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/"+c.pathSegment(id)+"/columns", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetFilterColumns sets the configured columns for a filter.
func (c *Client) SetFilterColumns(ctx context.Context, id string, columns []string) error {
	body := map[string]any{"columns": columns}
	return c.do(ctx, http.MethodPut, "/rest/api/3/filter/"+c.pathSegment(id)+"/columns", nil, toJSONReader(body), nil)
}

// ResetFilterColumns resets a filter's columns to defaults.
func (c *Client) ResetFilterColumns(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/filter/"+c.pathSegment(id)+"/columns", nil, nil, nil)
}

// GetDefaultShareScope fetches the default filter share scope.
func (c *Client) GetDefaultShareScope(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/defaultShareScope", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetDefaultShareScope updates the default filter share scope.
func (c *Client) SetDefaultShareScope(ctx context.Context, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/filter/defaultShareScope", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListFilterSharePermissions lists share permissions for a filter.
func (c *Client) ListFilterSharePermissions(ctx context.Context, id string) ([]FilterSharePermission, error) {
	var out []FilterSharePermission
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/"+c.pathSegment(id)+"/permission", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetFilterSharePermission fetches one filter share permission.
func (c *Client) GetFilterSharePermission(ctx context.Context, id, permissionID string) (*FilterSharePermission, error) {
	var out FilterSharePermission
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/filter/"+c.pathSegment(id)+"/permission/"+c.pathSegment(permissionID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddFilterSharePermission adds a share permission to a filter.
func (c *Client) AddFilterSharePermission(ctx context.Context, id string, payload map[string]any) (*FilterSharePermission, error) {
	var out FilterSharePermission
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/filter/"+c.pathSegment(id)+"/permission", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFilterSharePermission deletes one filter share permission.
func (c *Client) DeleteFilterSharePermission(ctx context.Context, id, permissionID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/filter/"+c.pathSegment(id)+"/permission/"+c.pathSegment(permissionID), nil, nil, nil)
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
		QueryStrings *[]struct {
			Valid  bool       `json:"valid"`
			Errors []JQLError `json:"errors"`
		} `json:"queryStrings"`
		Queries *[]struct {
			Valid  *bool           `json:"valid,omitempty"`
			Errors json.RawMessage `json:"errors"`
		} `json:"queries"`
	}
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/jql/parse", nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	if out.QueryStrings != nil {
		if len(*out.QueryStrings) == 0 {
			return &JQLParseResult{Valid: false}, nil
		}
		qs := (*out.QueryStrings)[0]
		return &JQLParseResult{Valid: qs.Valid, Errors: qs.Errors}, nil
	}
	if out.Queries != nil {
		if len(*out.Queries) == 0 {
			return &JQLParseResult{Valid: false}, nil
		}
		q := (*out.Queries)[0]
		errs, err := decodeJQLParseErrors(q.Errors)
		if err != nil {
			return nil, err
		}
		valid := len(errs) == 0
		if q.Valid != nil {
			valid = *q.Valid
		}
		return &JQLParseResult{Valid: valid, Errors: errs}, nil
	}
	return nil, fmt.Errorf("parse jql: unrecognized response shape")
}

func decodeJQLParseErrors(raw json.RawMessage) ([]JQLError, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var messages []string
	if err := json.Unmarshal(trimmed, &messages); err == nil {
		errs := make([]JQLError, 0, len(messages))
		for _, msg := range messages {
			errs = append(errs, JQLError{Message: msg})
		}
		return errs, nil
	}
	var errs []JQLError
	if err := json.Unmarshal(trimmed, &errs); err == nil {
		return errs, nil
	}
	return nil, fmt.Errorf("decode jql parse errors: unsupported JSON value %s", string(trimmed))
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
