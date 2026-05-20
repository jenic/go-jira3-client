package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// DashboardSearchParams contains optional filters for dashboard search.
type DashboardSearchParams struct {
	// DashboardName filters by dashboard name.
	DashboardName string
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
	// OrderBy requests Jira server-side ordering.
	OrderBy string
	// Expand requests expanded response sections.
	Expand string
	// StartAt is the first result offset.
	StartAt int
	// MaxResults is the requested page size.
	MaxResults int
}

// ListDashboards returns all dashboards visible to the caller.
func (c *Client) ListDashboards(ctx context.Context, startAt, maxResults int) (*Page[Dashboard], error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out Page[Dashboard]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchDashboards searches dashboards.
func (c *Client) SearchDashboards(ctx context.Context, p DashboardSearchParams) (*Page[Dashboard], error) {
	q := url.Values{}
	if p.DashboardName != "" {
		q.Set("dashboardName", p.DashboardName)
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
	if p.OrderBy != "" {
		q.Set("orderBy", p.OrderBy)
	}
	if p.Expand != "" {
		q.Set("expand", p.Expand)
	}
	if p.StartAt > 0 {
		q.Set("startAt", strconv.Itoa(p.StartAt))
	}
	if p.MaxResults > 0 {
		q.Set("maxResults", strconv.Itoa(p.MaxResults))
	}
	var out Page[Dashboard]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/search", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDashboard fetches a dashboard by ID.
func (c *Client) GetDashboard(ctx context.Context, id string) (*Dashboard, error) {
	var out Dashboard
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateDashboard creates a dashboard.
func (c *Client) CreateDashboard(ctx context.Context, payload map[string]any) (*Dashboard, error) {
	var out Dashboard
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/dashboard", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDashboard updates a dashboard.
func (c *Client) UpdateDashboard(ctx context.Context, id string, payload map[string]any) (*Dashboard, error) {
	var out Dashboard
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/dashboard/"+c.pathSegment(id), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CopyDashboard copies a dashboard.
func (c *Client) CopyDashboard(ctx context.Context, id string, payload map[string]any) (*Dashboard, error) {
	var out Dashboard
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/dashboard/"+c.pathSegment(id)+"/copy", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDashboard deletes a dashboard.
func (c *Client) DeleteDashboard(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/dashboard/"+c.pathSegment(id), nil, nil, nil)
}

// BulkEditDashboards edits dashboards in bulk.
func (c *Client) BulkEditDashboards(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/dashboard/bulk/edit", nil, toJSONReader(payload), nil)
}

// ListAvailableDashboardGadgets lists dashboard gadgets available to add.
func (c *Client) ListAvailableDashboardGadgets(ctx context.Context) ([]Gadget, error) {
	var out struct {
		// Gadgets contains available gadget entries.
		Gadgets []Gadget `json:"gadgets"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/gadgets", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Gadgets, nil
}

// ListDashboardGadgets lists gadgets on a dashboard.
func (c *Client) ListDashboardGadgets(ctx context.Context, dashboardID string) ([]Gadget, error) {
	var out struct {
		// Gadgets contains dashboard gadget entries.
		Gadgets []Gadget `json:"gadgets"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/gadget", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Gadgets, nil
}

// AddDashboardGadget adds a gadget to a dashboard.
func (c *Client) AddDashboardGadget(ctx context.Context, dashboardID string, payload map[string]any) (*Gadget, error) {
	var out Gadget
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/gadget", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDashboardGadget updates a gadget on a dashboard.
func (c *Client) UpdateDashboardGadget(ctx context.Context, dashboardID, gadgetID string, payload map[string]any) (*Gadget, error) {
	var out Gadget
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/gadget/"+c.pathSegment(gadgetID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveDashboardGadget removes a gadget from a dashboard.
func (c *Client) RemoveDashboardGadget(ctx context.Context, dashboardID, gadgetID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/gadget/"+c.pathSegment(gadgetID), nil, nil, nil)
}

// ListDashboardItemPropertyKeys lists property keys for a dashboard item.
func (c *Client) ListDashboardItemPropertyKeys(ctx context.Context, dashboardID, itemID string) (*PropertyKeys, error) {
	var out PropertyKeys
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/items/"+c.pathSegment(itemID)+"/properties", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDashboardItemProperty fetches a dashboard item property.
func (c *Client) GetDashboardItemProperty(ctx context.Context, dashboardID, itemID, propertyKey string) (*EntityProperty, error) {
	var out EntityProperty
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/items/"+c.pathSegment(itemID)+"/properties/"+c.pathSegment(propertyKey), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetDashboardItemProperty sets a dashboard item property value.
func (c *Client) SetDashboardItemProperty(ctx context.Context, dashboardID, itemID, propertyKey string, value any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/items/"+c.pathSegment(itemID)+"/properties/"+c.pathSegment(propertyKey), nil, toJSONValueReader(value), nil)
}

// DeleteDashboardItemProperty removes a dashboard item property.
func (c *Client) DeleteDashboardItemProperty(ctx context.Context, dashboardID, itemID, propertyKey string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/dashboard/"+c.pathSegment(dashboardID)+"/items/"+c.pathSegment(itemID)+"/properties/"+c.pathSegment(propertyKey), nil, nil, nil)
}
