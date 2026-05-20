package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

func pageQuery(startAt, maxResults int) url.Values {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	return q
}

// CustomFieldContextParams contains filters for custom field context endpoints.
type CustomFieldContextParams struct {
	// StartAt is the first result offset.
	StartAt int
	// MaxResults is the requested page size.
	MaxResults int
	// ContextID filters by context IDs where supported.
	ContextID []string
	// IsAnyIssueType filters contexts assigned to all issue types.
	IsAnyIssueType *bool
	// IsGlobalContext filters global contexts.
	IsGlobalContext *bool
}

func customFieldContextQuery(p CustomFieldContextParams) url.Values {
	q := pageQuery(p.StartAt, p.MaxResults)
	for _, id := range p.ContextID {
		q.Add("contextId", id)
	}
	if p.IsAnyIssueType != nil {
		q.Set("isAnyIssueType", strconv.FormatBool(*p.IsAnyIssueType))
	}
	if p.IsGlobalContext != nil {
		q.Set("isGlobalContext", strconv.FormatBool(*p.IsGlobalContext))
	}
	return q
}

// ListFieldConfigurations lists field configurations.
func (c *Client) ListFieldConfigurations(ctx context.Context, startAt, maxResults int) (*Page[FieldConfiguration], error) {
	var out Page[FieldConfiguration]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/fieldconfiguration", pageQuery(startAt, maxResults), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateFieldConfiguration creates a field configuration.
func (c *Client) CreateFieldConfiguration(ctx context.Context, payload map[string]any) (*FieldConfiguration, error) {
	var out FieldConfiguration
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/fieldconfiguration", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateFieldConfiguration updates a field configuration.
func (c *Client) UpdateFieldConfiguration(ctx context.Context, id string, payload map[string]any) (*FieldConfiguration, error) {
	var out FieldConfiguration
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/fieldconfiguration/"+c.pathSegment(id), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFieldConfiguration deletes a field configuration.
func (c *Client) DeleteFieldConfiguration(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/fieldconfiguration/"+c.pathSegment(id), nil, nil, nil)
}

// ListFieldConfigurationItems lists fields in a field configuration.
func (c *Client) ListFieldConfigurationItems(ctx context.Context, id string, startAt, maxResults int) (*Page[map[string]any], error) {
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/fieldconfiguration/"+c.pathSegment(id)+"/fields", pageQuery(startAt, maxResults), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateFieldConfigurationItems updates fields in a field configuration.
func (c *Client) UpdateFieldConfigurationItems(ctx context.Context, id string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/fieldconfiguration/"+c.pathSegment(id)+"/fields", nil, toJSONReader(payload), nil)
}

// ListFieldConfigurationSchemes lists field configuration schemes.
func (c *Client) ListFieldConfigurationSchemes(ctx context.Context, startAt, maxResults int) (*Page[FieldConfigurationScheme], error) {
	var out Page[FieldConfigurationScheme]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/fieldconfigurationscheme", pageQuery(startAt, maxResults), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateFieldConfigurationScheme creates a field configuration scheme.
func (c *Client) CreateFieldConfigurationScheme(ctx context.Context, payload map[string]any) (*FieldConfigurationScheme, error) {
	var out FieldConfigurationScheme
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/fieldconfigurationscheme", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateFieldConfigurationScheme updates a field configuration scheme.
func (c *Client) UpdateFieldConfigurationScheme(ctx context.Context, id string, payload map[string]any) (*FieldConfigurationScheme, error) {
	var out FieldConfigurationScheme
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/fieldconfigurationscheme/"+c.pathSegment(id), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFieldConfigurationScheme deletes a field configuration scheme.
func (c *Client) DeleteFieldConfigurationScheme(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/fieldconfigurationscheme/"+c.pathSegment(id), nil, nil, nil)
}

// ListFieldConfigurationSchemeMappings lists issue type mappings for field configuration schemes.
func (c *Client) ListFieldConfigurationSchemeMappings(ctx context.Context, startAt, maxResults int, schemeIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range schemeIDs {
		q.Add("fieldConfigurationSchemeId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/fieldconfigurationscheme/mapping", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListFieldConfigurationSchemeProjectMappings lists project mappings for field configuration schemes.
func (c *Client) ListFieldConfigurationSchemeProjectMappings(ctx context.Context, startAt, maxResults int, projectIDs []string) (*Page[map[string]any], error) {
	q := pageQuery(startAt, maxResults)
	for _, id := range projectIDs {
		q.Add("projectId", id)
	}
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/fieldconfigurationscheme/project", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AssignFieldConfigurationSchemeToProject assigns a field configuration scheme to a project.
func (c *Client) AssignFieldConfigurationSchemeToProject(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/fieldconfigurationscheme/project", nil, toJSONReader(payload), nil)
}

// SetFieldConfigurationSchemeMapping assigns issue types to field configurations in a scheme.
func (c *Client) SetFieldConfigurationSchemeMapping(ctx context.Context, id string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/fieldconfigurationscheme/"+c.pathSegment(id)+"/mapping", nil, toJSONReader(payload), nil)
}

// RemoveIssueTypesFromFieldConfigurationScheme removes issue type mappings from a scheme.
func (c *Client) RemoveIssueTypesFromFieldConfigurationScheme(ctx context.Context, id string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/fieldconfigurationscheme/"+c.pathSegment(id)+"/mapping/delete", nil, toJSONReader(payload), nil)
}

// ListCustomFieldContexts lists contexts for a custom field.
func (c *Client) ListCustomFieldContexts(ctx context.Context, fieldID string, p CustomFieldContextParams) (*Page[CustomFieldContext], error) {
	var out Page[CustomFieldContext]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context", customFieldContextQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCustomFieldContext creates a custom field context.
func (c *Client) CreateCustomFieldContext(ctx context.Context, fieldID string, payload map[string]any) (*CustomFieldContext, error) {
	var out CustomFieldContext
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateCustomFieldContext updates a custom field context.
func (c *Client) UpdateCustomFieldContext(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID), nil, toJSONReader(payload), nil)
}

// DeleteCustomFieldContext deletes a custom field context.
func (c *Client) DeleteCustomFieldContext(ctx context.Context, fieldID, contextID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID), nil, nil, nil)
}

// GetCustomFieldContextDefaultValues gets default values for custom field contexts.
func (c *Client) GetCustomFieldContextDefaultValues(ctx context.Context, fieldID string, p CustomFieldContextParams) (*Page[map[string]any], error) {
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/defaultValue", customFieldContextQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetCustomFieldContextDefaultValues sets default values for custom field contexts.
func (c *Client) SetCustomFieldContextDefaultValues(ctx context.Context, fieldID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/defaultValue", nil, toJSONReader(payload), nil)
}

// GetIssueTypeMappingsForCustomFieldContexts gets issue type mappings for custom field contexts.
func (c *Client) GetIssueTypeMappingsForCustomFieldContexts(ctx context.Context, fieldID string, p CustomFieldContextParams) (*Page[map[string]any], error) {
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/issuetypemapping", customFieldContextQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProjectMappingsForCustomFieldContexts gets project mappings for custom field contexts.
func (c *Client) GetProjectMappingsForCustomFieldContexts(ctx context.Context, fieldID string, p CustomFieldContextParams) (*Page[map[string]any], error) {
	var out Page[map[string]any]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/projectmapping", customFieldContextQuery(p), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCustomFieldContextsForProjectsAndIssueTypes finds contexts for project and issue type pairs.
func (c *Client) GetCustomFieldContextsForProjectsAndIssueTypes(ctx context.Context, fieldID string, payload map[string]any) (*Page[CustomFieldContext], error) {
	var out Page[CustomFieldContext]
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/mapping", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddIssueTypesToCustomFieldContext adds issue types to a custom field context.
func (c *Client) AddIssueTypesToCustomFieldContext(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/issuetype", nil, toJSONReader(payload), nil)
}

// RemoveIssueTypesFromCustomFieldContext removes issue types from a custom field context.
func (c *Client) RemoveIssueTypesFromCustomFieldContext(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/issuetype/remove", nil, toJSONReader(payload), nil)
}

// AssignProjectsToCustomFieldContext assigns projects to a custom field context.
func (c *Client) AssignProjectsToCustomFieldContext(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/project", nil, toJSONReader(payload), nil)
}

// RemoveProjectsFromCustomFieldContext removes projects from a custom field context.
func (c *Client) RemoveProjectsFromCustomFieldContext(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/project/remove", nil, toJSONReader(payload), nil)
}

// GetCustomFieldOption fetches a custom field option by ID.
func (c *Client) GetCustomFieldOption(ctx context.Context, id string) (*CustomFieldOption, error) {
	var out CustomFieldOption
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/customFieldOption/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCustomFieldContextOptions lists options for a custom field context.
func (c *Client) ListCustomFieldContextOptions(ctx context.Context, fieldID, contextID string, startAt, maxResults int, onlyOptions bool) (*Page[CustomFieldOption], error) {
	q := pageQuery(startAt, maxResults)
	if onlyOptions {
		q.Set("onlyOptions", "true")
	}
	var out Page[CustomFieldOption]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCustomFieldOptions creates options in a custom field context.
func (c *Client) CreateCustomFieldOptions(ctx context.Context, fieldID, contextID string, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateCustomFieldOptions updates options in a custom field context.
func (c *Client) UpdateCustomFieldOptions(ctx context.Context, fieldID, contextID string, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MoveCustomFieldOptions reorders options in a custom field context.
func (c *Client) MoveCustomFieldOptions(ctx context.Context, fieldID, contextID string, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option/move", nil, toJSONReader(payload), nil)
}

// DeleteCustomFieldOption deletes an option from a custom field context.
func (c *Client) DeleteCustomFieldOption(ctx context.Context, fieldID, contextID, optionID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option/"+c.pathSegment(optionID), nil, nil, nil)
}

// ReplaceCustomFieldOption replaces an option on issues and deletes it.
func (c *Client) ReplaceCustomFieldOption(ctx context.Context, fieldID, contextID, optionID, replaceWith string) error {
	q := url.Values{}
	if replaceWith != "" {
		q.Set("replaceWith", replaceWith)
	}
	return c.do(ctx, http.MethodDelete, "/rest/api/3/field/"+c.pathSegment(fieldID)+"/context/"+c.pathSegment(contextID)+"/option/"+c.pathSegment(optionID)+"/issue", q, nil, nil)
}

// ListIssueFieldOptions lists app-managed issue field options.
func (c *Client) ListIssueFieldOptions(ctx context.Context, fieldKey string, startAt, maxResults int) (*Page[CustomFieldOption], error) {
	var out Page[CustomFieldOption]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option", pageQuery(startAt, maxResults), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIssueFieldOption fetches an app-managed issue field option.
func (c *Client) GetIssueFieldOption(ctx context.Context, fieldKey, optionID string) (*CustomFieldOption, error) {
	var out CustomFieldOption
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/"+c.pathSegment(optionID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateIssueFieldOption creates an app-managed issue field option.
func (c *Client) CreateIssueFieldOption(ctx context.Context, fieldKey string, payload map[string]any) (*CustomFieldOption, error) {
	var out CustomFieldOption
	if err := c.do(ctx, http.MethodPost, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateIssueFieldOption updates an app-managed issue field option.
func (c *Client) UpdateIssueFieldOption(ctx context.Context, fieldKey, optionID string, payload map[string]any) (*CustomFieldOption, error) {
	var out CustomFieldOption
	if err := c.do(ctx, http.MethodPut, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/"+c.pathSegment(optionID), nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssueFieldOption deletes an app-managed issue field option.
func (c *Client) DeleteIssueFieldOption(ctx context.Context, fieldKey, optionID string) error {
	return c.do(ctx, http.MethodDelete, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/"+c.pathSegment(optionID), nil, nil, nil)
}

// ReplaceIssueFieldOption replaces an app-managed issue field option on issues and deletes it.
func (c *Client) ReplaceIssueFieldOption(ctx context.Context, fieldKey, optionID, replaceWith string) error {
	q := url.Values{}
	if replaceWith != "" {
		q.Set("replaceWith", replaceWith)
	}
	return c.do(ctx, http.MethodDelete, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/"+c.pathSegment(optionID)+"/issue", q, nil, nil)
}

// ListSelectableIssueFieldOptions lists options selectable for the supplied context.
func (c *Client) ListSelectableIssueFieldOptions(ctx context.Context, fieldKey, projectID, issueTypeID, query string, startAt, maxResults int) (*Page[CustomFieldOption], error) {
	q := pageQuery(startAt, maxResults)
	if projectID != "" {
		q.Set("projectId", projectID)
	}
	if issueTypeID != "" {
		q.Set("issueTypeId", issueTypeID)
	}
	if query != "" {
		q.Set("query", query)
	}
	var out Page[CustomFieldOption]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/suggestions/edit", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListVisibleIssueFieldOptions lists options visible for searching.
func (c *Client) ListVisibleIssueFieldOptions(ctx context.Context, fieldKey, projectID, query string, startAt, maxResults int) (*Page[CustomFieldOption], error) {
	q := pageQuery(startAt, maxResults)
	if projectID != "" {
		q.Set("projectId", projectID)
	}
	if query != "" {
		q.Set("query", query)
	}
	var out Page[CustomFieldOption]
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/field/"+c.pathSegment(fieldKey)+"/option/suggestions/search", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
