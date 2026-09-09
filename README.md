# go-jira3-client

`go-jira3-client` is a Go client for the Jira Cloud REST API v3.

It is designed as a small, transport-focused library:

- explicit configuration through `jira.Config`
- typed helpers for common Jira resources
- support for both typed and raw issue search flows
- no built-in secret sourcing, CLI behavior, or workflow orchestration

**Warning:**

* _This module is "vibe coded" within Codex CLI by OpenAI's gpt-5.4_
* This module is incomplete. Functionality was only built for portions used by
  an internal tool.

## Installation

```sh
go get github.com/jenic/go-jira3-client
```

```go
import jira "github.com/jenic/go-jira3-client"
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"time"

	jira "github.com/jenic/go-jira3-client"
)

func main() {
	client, err := jira.NewClient(jira.Config{
		BaseURL:    "https://example.atlassian.net",
		AuthHeader: jira.BasicAuthHeader("me@example.com", "api-token"),
		Timeout:    30 * time.Second,
		MaxResults: 100,
		UserAgent:  "my-app/1.0",
	})
	if err != nil {
		log.Fatal(err)
	}

	me, err := client.Myself(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("authenticated as %s", me.DisplayName)
}
```

## Configuration

`jira.Config` is the main entry point.

- `BaseURL`: Jira site URL such as `https://example.atlassian.net`
- `AuthHeader`: full `Authorization` header value
- `HTTPClient`: optional custom `*http.Client`
- `Timeout`: default timeout used when `HTTPClient` is nil
- `UserAgent`: optional user agent override
- `Headers`: default headers applied to every request
- `MaxResults`: default page size for paged endpoints
- `Retries`: retry count for retryable failures
- `AttachmentAllowHosts`: additional allowed hosts for attachment downloads
- `UnsafeAllowRawPathSegments`: opt out of default escaping for caller-supplied URL path segments
- `AllowInsecureAttachmentDownloads`: opt out of HTTPS-to-HTTP downgrade blocking for attachment downloads

For API token authentication:

```go
auth := jira.BasicAuthHeader("me@example.com", "api-token")
```

If you already manage authentication elsewhere, you can pass any valid Jira authorization header through `AuthHeader`.

## Security Defaults

The client escapes caller-supplied path segments before building Jira request
URLs. This keeps values such as issue keys, property keys, and attachment IDs
inside their intended endpoint path segment. If a legacy integration
intentionally depends on raw slash-bearing path values, set
`UnsafeAllowRawPathSegments`.

Attachment downloads are limited to the Jira host by default, plus any hosts in
`AttachmentAllowHosts`. When `BaseURL` uses HTTPS, the client also rejects HTTP
attachment URLs before sending `Authorization`. Set
`AllowInsecureAttachmentDownloads` only for environments that intentionally use
HTTP attachment content URLs.

## Common Usage

### Projects and Issue Types

```go
projects, err := client.ListProjects(ctx)
issueTypes, err := client.ProjectIssueTypes(ctx, 10000)
```

Use `SearchProjects` when you want server-side filtering and paging controls.

### Project Role Assignments

```go
roles, err := client.ListProjectRoleDetails(ctx, "ENG")
role, err := client.GetProjectRole(ctx, "ENG", 10002)
updated, err := client.AddProjectRoleActors(ctx, "ENG", 10002, jira.ProjectRoleActors{
	Users:    []string{"account-id"},
	GroupIDs: []string{"group-id"},
})
err = client.RemoveProjectRoleActor(ctx, "ENG", 10002, jira.ProjectRoleActorSelector{
	AccountID: "account-id",
})
```

Role discovery and actor lists are unpaginated. Discovery includes all roles
returned for the project, including scoped roles; reads retain inactive actors.
These are direct assignments, with groups represented as groups rather than
expanded users. A role-actor ID identifies an assignment and must not be used as
an account ID or group ID.

`ProjectRoleDetails.Type` retains Jira's role classification (`DEFAULT`,
`GUEST_ROLE`, or `AI_AGENT_ROLE`), including unknown future values. It is empty
when Jira omits the field and is distinct from scope and actor types.

Add uses POST and preserves existing assignments. `ProjectRoleActors.Groups`
accepts exact group names, but cannot be combined with `GroupIDs`; stable group
IDs are preferred. Removal selects exactly one account ID, group name, or group
ID per call and accepts Jira's 204 response. Removing an assignment does not
revoke access through other roles, groups, or project permissions.

The caller needs the permissions required by Jira, normally Administer Projects
for the project or Administer Jira. The library leaves role restrictions to Jira
and returns transport/API errors to the caller. Confirmation, batching,
deduplication, name resolution, and partial-application reporting belong in the
consumer. See the runnable project-role example in the package tests and the
[Jira role-actor reference](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-project-role-actors/).

### Paged User Lookup

`SearchUsersPage(ctx, query, startAt, maxResults)` returns one page of active
users matching an email or display-name query. It does not guess whether the
query is an account ID, choose a match, or change existing `SearchUsers` and
`ResolveAccountID` behavior.

Iterate with a page size of 50, increasing `startAt` by 50 until a page contains
fewer than 50 users. Check every error. Jira restricts this endpoint to the first
1000 matches: if a full final page reaches that ceiling, reject the search as
incomplete and ask for a narrower query or an explicit account ID. The helper
rejects page requests outside that window, including requests straddling its end.
It also rejects blank queries, negative offsets, and nonpositive page sizes.

Email addresses may be hidden by privacy settings, and callers without Browse
users and groups permission may receive empty results. Do not interpret an
empty result as proof that an account does not exist. Consumers should resolve
ambiguity only after reading all available pages. See the runnable
`ExampleClient_SearchUsersPage` in the tests and the
[Jira user-search reference](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-user-search/).

### Issue Search

Use typed search when the fields you need are modeled by the library:

```go
res, err := client.SearchIssues(ctx, `project = ENG ORDER BY created DESC`, []string{"summary", "status", "assignee"}, 0, 50)
```

Use token-based iteration for large searches:

```go
err := client.SearchIssuesJQLPages(ctx, `project = ENG`, []string{"summary"}, 100, func(issues []jira.Issue) (bool, error) {
	return true, nil
})
```

Use raw search when you need custom fields or unmodeled payloads:

```go
raw, err := client.SearchRawIssuesJQL(ctx, `project = ENG`, []string{"summary", "customfield_10010"}, 100, "")
```

### Issue CRUD and Bulk Operations

```go
created, err := client.CreateIssue(ctx, map[string]any{
	"fields": map[string]any{
		"project":   map[string]any{"key": "ENG"},
		"issuetype": map[string]any{"name": "Task"},
		"summary":   "New task",
	},
})

err = client.EditIssue(ctx, "ENG-123", map[string]any{
	"fields": map[string]any{"summary": "Updated summary"},
})

err = client.BulkDeleteIssues(ctx, []string{"ENG-123", "ENG-124"}, false)
```

### Comments

Build a simple Atlassian Document Format payload with `BuildADFParagraph`:

```go
comment, err := client.AddComment(ctx, "ENG-123", jira.BuildADFParagraph("hello from Go"))
```

### Attachments

```go
attachments, err := client.ListAttachments(ctx, "ENG-123")
uploaded, err := client.UploadAttachment(ctx, "ENG-123", "report.txt", reader)
meta, err := client.GetAttachment(ctx, "10001")
err = client.DownloadAttachment(ctx, meta.Content, writer)
```

### Transitions

```go
transitions, err := client.ListTransitions(ctx, "ENG-123")
err = client.DoTransition(ctx, "ENG-123", "31", nil, nil)
```

For bulk transition flows, use `BulkTransitionIssues`.

### Agile

```go
boards, err := client.AgileListBoards(ctx, "scrum", "", "", 0, 50)
sprints, err := client.AgileListSprints(ctx, 10, "active,future")
issues, err := client.AgileSprintIssues(ctx, 100, []string{"summary", "status"}, 0, 50)
estimation, err := client.AgileBoardEstimation(ctx, 10)
issueEstimate, err := client.AgileIssueEstimation(ctx, 10, "ENG-123")
updatedEstimate, err := client.AgileUpdateIssueEstimation(ctx, 10, "ENG-123", "8.0")
```

### Administrative APIs

Administrative Jira APIs are exposed as thin wrappers. Stable path and query
parameters are typed, while broad Jira request bodies use `map[string]any` so
callers can pass the exact payload described by Atlassian's REST API docs.

```go
filters, err := client.SearchFilters(ctx, jira.FilterSearchParams{FilterName: "team"})
dashboard, err := client.CreateDashboard(ctx, map[string]any{"name": "Team"})
err = client.SetIssueProperty(ctx, "ENG-123", "sync", map[string]any{"source": "tool"})
schemes, err := client.ListIssueTypeSchemes(ctx, 0, 50, nil)
```

This package includes wrappers for dashboards, filters and sharing, worklog
properties, issue properties, votes, remote links, changelogs, edit metadata,
permission schemes, issue security schemes, field configurations, custom field
contexts and options, issue type schemes, and issue type screen schemes.

### Users

```go
users, err := client.SearchUsers(ctx, "jsmith", 20)
accountID, err := client.ResolveAccountID(ctx, "jsmith")
```

## Best Practices

- Set explicit timeouts rather than relying on unlimited request duration.
- Set `MaxResults` deliberately for your workload so paging behavior is predictable.
- Inject your own `HTTPClient` when you need custom transports, tracing, proxy behavior, or certificate handling.
- Do not log `AuthHeader` or other secret-bearing headers.
- Prefer typed APIs where possible; use `RawIssue` and raw search only when you need custom or currently unmodeled fields.
- Keep attachment downloads constrained. `DownloadAttachment` validates outbound hosts against the Jira base host plus any configured allowlist entries.
- Treat retries as a resilience aid, not as a substitute for request shaping or rate-limit handling.

## Library Scope

This module intentionally focuses on Jira API access.

It does not provide:

- token discovery or secret management
- CLI or terminal behavior
- progress UI or spinners
- config file loading
- application-specific workflow orchestration

Those concerns are usually better handled by the consuming application.

## Documentation

- Package documentation: `go doc github.com/jenic/go-jira3-client`
- Runnable example: see [example_test.go](./example_test.go)

## Development

The repository uses local Go caches and a small Makefile-based workflow:

```sh
make fmt
make vet
make test
```
