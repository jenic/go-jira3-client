package jira

// Page is a generic Jira page response for endpoints that return values.
type Page[T any] struct {
	// Self is the URL of the current page when Jira includes it.
	Self string `json:"self,omitempty"`
	// NextPage is the URL of the next page when Jira includes it.
	NextPage string `json:"nextPage,omitempty"`
	// StartAt is the offset Jira reports for the current page.
	StartAt int `json:"startAt,omitempty"`
	// MaxResults is the page size Jira applied to the request.
	MaxResults int `json:"maxResults,omitempty"`
	// Total is the total result count when Jira provides it.
	Total int `json:"total,omitempty"`
	// IsLast reports whether Jira considers this page the final page.
	IsLast bool `json:"isLast,omitempty"`
	// Values contains the page items.
	Values []T `json:"values"`
}

// PropertyKey describes a Jira entity property key.
type PropertyKey struct {
	// Self is the URL of the property when Jira includes it.
	Self string `json:"self,omitempty"`
	// Key is the property key.
	Key string `json:"key"`
}

// PropertyKeys is the response envelope for Jira property-key listing endpoints.
type PropertyKeys struct {
	// Keys contains the available property keys.
	Keys []PropertyKey `json:"keys"`
}

// EntityProperty is a Jira entity property response.
type EntityProperty struct {
	// Key is the property key.
	Key string `json:"key"`
	// Value is the property value as stored by Jira.
	Value any `json:"value"`
}

// Dashboard represents a Jira dashboard payload.
type Dashboard map[string]any

// Gadget represents a Jira dashboard gadget payload.
type Gadget map[string]any

// FilterSharePermission represents a Jira filter share permission payload.
type FilterSharePermission map[string]any

// PermissionScheme represents a Jira permission scheme payload.
type PermissionScheme map[string]any

// PermissionGrant represents a Jira permission scheme grant payload.
type PermissionGrant map[string]any

// IssueSecurityScheme represents a Jira issue security scheme payload.
type IssueSecurityScheme map[string]any

// IssueSecurityLevel represents a Jira issue security level payload.
type IssueSecurityLevel map[string]any

// IssueSecurityLevelMember represents a Jira issue security level member payload.
type IssueSecurityLevelMember map[string]any

// FieldConfiguration represents a Jira field configuration payload.
type FieldConfiguration map[string]any

// FieldConfigurationScheme represents a Jira field configuration scheme payload.
type FieldConfigurationScheme map[string]any

// CustomFieldContext represents a Jira custom field context payload.
type CustomFieldContext map[string]any

// CustomFieldOption represents a Jira custom field option payload.
type CustomFieldOption map[string]any

// IssueTypeScheme represents a Jira issue type scheme payload.
type IssueTypeScheme map[string]any

// IssueTypeScreenScheme represents a Jira issue type screen scheme payload.
type IssueTypeScreenScheme map[string]any

// RemoteIssueLink represents a Jira remote issue link payload.
type RemoteIssueLink map[string]any

// Changelog represents a Jira issue changelog payload.
type Changelog map[string]any

// EditMeta represents Jira issue edit metadata.
type EditMeta map[string]any
