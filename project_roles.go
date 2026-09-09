package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ProjectRoleDetails describes a role available in a particular project.
type ProjectRoleDetails struct {
	// ID is the numeric role identifier, not a role-actor identifier.
	ID int64 `json:"id"`
	// Name is the role name returned by Jira.
	Name string `json:"name"`
	// Type is Jira's role classification, such as DEFAULT, GUEST_ROLE, or AI_AGENT_ROLE.
	// Unknown values are preserved; an empty string means Jira omitted the classification.
	// This is distinct from Scope.Type and RoleActor.Type.
	Type string `json:"type,omitempty"`
	// Description explains the role's purpose.
	Description string `json:"description"`
	// Self is Jira's informational URL for the role.
	Self string `json:"self"`
	// Admin indicates whether this is an administrator role.
	Admin bool `json:"admin"`
	// Default indicates whether this is a default role.
	Default bool `json:"default"`
	// RoleConfigurable reports Jira's role configuration capability.
	RoleConfigurable bool `json:"roleConfigurable"`
	// TranslatedName is the localized role name when supplied.
	TranslatedName string `json:"translatedName"`
	// Scope identifies a project-scoped role when supplied by Jira.
	Scope *ProjectRoleScope `json:"scope,omitempty"`
}

// ProjectRoleScope describes the scope of a project role.
type ProjectRoleScope struct {
	// Type is Jira's scope type, such as PROJECT.
	Type string `json:"type"`
	// Project identifies the owning project when the scope is project-specific.
	Project *ProjectRoleScopeProject `json:"project,omitempty"`
}

// ProjectRoleScopeProject identifies the project that owns a scoped role.
type ProjectRoleScopeProject struct {
	// ID is the project identifier encoded as a string by Jira.
	ID string `json:"id"`
	// Key is the project key when supplied.
	Key string `json:"key"`
	// Name is the project name when supplied.
	Name string `json:"name"`
}

// ProjectRole contains a project's direct role assignments, without group expansion.
type ProjectRole struct {
	// ProjectRoleDetails contains the role identity and configuration metadata.
	ProjectRoleDetails
	// CurrentUserRole reports whether Jira considers the caller part of this role.
	CurrentUserRole bool `json:"currentUserRole"`
	// Actors contains direct user and group assignments, including inactive users.
	Actors []RoleActor `json:"actors"`
}

// RoleActor represents a direct assignment of a user or group to a role.
type RoleActor struct {
	// ID identifies the assignment; it is not an account ID or group ID.
	ID int64 `json:"id"`
	// Type is Jira's actor type, normally atlassian-user-role-actor or atlassian-group-role-actor.
	Type string `json:"type"`
	// DisplayName is the privacy-filtered name returned by Jira.
	DisplayName string `json:"displayName"`
	// ActorUser identifies a directly assigned user when present.
	ActorUser *ProjectRoleUser `json:"actorUser,omitempty"`
	// ActorGroup identifies an assigned group when present.
	ActorGroup *ProjectRoleGroup `json:"actorGroup,omitempty"`
}

// ProjectRoleUser identifies a directly assigned Atlassian account.
type ProjectRoleUser struct {
	// AccountID is the opaque Atlassian account identifier used for mutations.
	AccountID string `json:"accountId"`
}

// ProjectRoleGroup identifies a group assigned to a project role.
type ProjectRoleGroup struct {
	// GroupID is the stable group identifier, preferred over its mutable name.
	GroupID string `json:"groupId"`
	// Name is the exact group name when supplied.
	Name string `json:"name"`
	// DisplayName is the group's display name when supplied.
	DisplayName string `json:"displayName"`
}

// ProjectRoleActors specifies actors to add while preserving existing assignments.
type ProjectRoleActors struct {
	// Users contains Atlassian account IDs, not usernames or assignment IDs.
	Users []string `json:"user,omitempty"`
	// Groups contains exact group names and cannot be combined with GroupIDs.
	Groups []string `json:"group,omitempty"`
	// GroupIDs contains stable group IDs and cannot be combined with Groups.
	GroupIDs []string `json:"groupId,omitempty"`
}

// ProjectRoleActorSelector selects exactly one direct assignment for removal.
type ProjectRoleActorSelector struct {
	// AccountID selects an Atlassian account, not a role-actor ID.
	AccountID string
	// Group selects a group by its exact name.
	Group string
	// GroupID selects a group by its stable identifier.
	GroupID string
}

// ListProjectRoleDetails returns all roles available in the project, including scoped roles.
// This endpoint is unpaginated and does not include role actors.
func (c *Client) ListProjectRoleDetails(ctx context.Context, project string) ([]ProjectRoleDetails, error) {
	if strings.TrimSpace(project) == "" {
		return nil, fmt.Errorf("project is required")
	}
	q := url.Values{"currentMember": {"false"}, "excludeConnectAddons": {"false"}}
	var out []ProjectRoleDetails
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/project/"+c.pathSegment(project)+"/roledetails", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetProjectRole returns the role and all its direct actors, including inactive users.
// The actor list is unpaginated; assigned groups are not expanded into their users.
func (c *Client) GetProjectRole(ctx context.Context, project string, roleID int64) (*ProjectRole, error) {
	p, err := c.projectRolePath(project, roleID)
	if err != nil {
		return nil, err
	}
	var out ProjectRole
	if err := c.do(ctx, http.MethodGet, p, url.Values{"excludeInactiveUsers": {"false"}}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddProjectRoleActors adds users and groups without replacing existing assignments.
// At least one actor is required; group names and group IDs cannot be combined.
func (c *Client) AddProjectRoleActors(ctx context.Context, project string, roleID int64, actors ProjectRoleActors) (*ProjectRole, error) {
	p, err := c.projectRolePath(project, roleID)
	if err != nil {
		return nil, err
	}
	if len(actors.Users)+len(actors.Groups)+len(actors.GroupIDs) == 0 {
		return nil, fmt.Errorf("at least one role actor is required")
	}
	if len(actors.Groups) > 0 && len(actors.GroupIDs) > 0 {
		return nil, fmt.Errorf("group names and group IDs are mutually exclusive")
	}
	body := map[string]any{}
	for _, field := range []struct {
		key    string
		values []string
	}{{"user", actors.Users}, {"group", actors.Groups}, {"groupId", actors.GroupIDs}} {
		for _, value := range field.values {
			if strings.TrimSpace(value) == "" {
				return nil, fmt.Errorf("%s contains an empty role actor", field.key)
			}
		}
		if len(field.values) > 0 {
			body[field.key] = field.values
		}
	}
	var out ProjectRole
	if err := c.do(ctx, http.MethodPost, p, nil, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveProjectRoleActor removes exactly one direct user or group assignment.
// It does not remove group membership, other roles, or access granted elsewhere.
func (c *Client) RemoveProjectRoleActor(ctx context.Context, project string, roleID int64, actor ProjectRoleActorSelector) error {
	p, err := c.projectRolePath(project, roleID)
	if err != nil {
		return err
	}
	q := url.Values{}
	for _, field := range []struct {
		key   string
		value string
	}{{"user", actor.AccountID}, {"group", actor.Group}, {"groupId", actor.GroupID}} {
		if field.value != "" {
			if strings.TrimSpace(field.value) == "" {
				return fmt.Errorf("%s must not be blank", field.key)
			}
			q.Set(field.key, field.value)
		}
	}
	if len(q) != 1 {
		return fmt.Errorf("exactly one account ID, group name, or group ID is required")
	}
	return c.do(ctx, http.MethodDelete, p, q, nil, nil)
}

func (c *Client) projectRolePath(project string, roleID int64) (string, error) {
	if strings.TrimSpace(project) == "" || roleID <= 0 {
		return "", fmt.Errorf("project and positive role ID are required")
	}
	return "/rest/api/3/project/" + c.pathSegment(project) + "/role/" + strconv.FormatInt(roleID, 10), nil
}
