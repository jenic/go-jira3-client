# Repository Guidelines

## Project Structure & Module Organization
- The module root is the public package: `package jira`.
- Core transport and shared models live in files such as `client.go`, `types.go`, and `searchutil.go`.
- Resource-specific endpoint helpers are grouped by concern: `agile.go`, `attachments.go`, `comments.go`, `projects_*.go`, `transitions.go`, `users.go`, `watchers.go`, and `worklogs.go`.
- Test-only infrastructure belongs under `internal/testhttp` and `internal/testutil` so it does not leak into the public API.
- `README.md` documents consumer usage. `Makefile` defines the supported local workflows.

## Build, Test, and Development Commands
- `make fmt`: Run `go fmt ./...` with local Go caches.
- `make vet`: Run `go vet ./...` with local Go caches and `-mod=readonly`.
- `make test`: Run `fmt`, `vet`, `go mod verify`, and `go test ./...`.
- Prefer these `make` targets over invoking `go` directly.
- If you must run `go` manually, you MUST set `GOCACHE` and `GOMODCACHE` to local directories such as `.gocache` and `.gomodcache`.

### Toolchain Pinning
- `go.mod` pins both the Go language version and toolchain. Keep local verification aligned with the pinned toolchain.
- The Makefile uses `GOTOOLCHAIN=local`; do not silently rely on toolchain auto-downloads during normal verification.

## Coding Style & Naming Conventions
- Language: Go 1.24+. Use `go fmt`.
- Indentation: tabs as produced by `gofmt`.
- Names: packages lowercase, exported identifiers in CamelCase, avoid stutter (`jira.Client`, not `jira.JiraClient`).
- Import grouping: standard library first, then external or module imports.
- Follow Google's Go Style Guide when unclear: https://google.github.io/styleguide/go/guide

## Public API Design
- Treat this module as a reusable library, not an application. Keep it focused on Jira transport, endpoint wrappers, and typed models.
- Prefer explicit configuration and injected dependencies over application-specific globals or environment-driven behavior.
- Preserve backward compatibility for exported APIs whenever practical. Avoid changing method signatures, exported types, or field semantics casually.
- Keep application/business logic out of this module. Templating, CLI behavior, secret sourcing, progress UI, and workflow orchestration belong in consuming applications.
- Keep test helpers and test-only transport hooks internal-only unless there is a strong, reusable public need.

## API Usage Guidelines
- Implement paging carefully. Use `startAt`/`maxResults` loops or token-based pagination where the endpoint requires it.
- Prefer Jira v3 bulk APIs for bulk create, edit, transition, or delete flows when available.
- Validate or constrain outbound URLs for attachment/content downloads rather than issuing unconstrained requests.
- Keep retries conservative and tied to clearly retryable transport or HTTP conditions.
- When needed, consult the Jira Cloud REST v3 API and swagger references to match current request and response shapes.

## Testing Guidelines
- Framework: standard `testing` plus `httptest`-style patterns.
- Test files: `*_test.go`; prefer table-driven tests where useful.
- Run `make test` after substantive changes.
- Cover happy paths and key failure modes, especially pagination, retry behavior, host policy enforcement, and HTTP 4xx/5xx handling.
- Prefer hermetic tests using the local in-memory test helpers; do not introduce network-dependent tests into normal CI flows.

## Documentation
- README must be updated when changing the public module surface, configuration expectations, or consumer usage patterns.
- README is a Markdown document; use Markdown when editing it.
- All exported names must have Go-style doc comments.
- Exported field comments matter in this repository because `go doc` and pkgsite are part of the public consumer experience.
- Packages should clearly document intended usage. Add or update runnable examples in test files when introducing or materially changing public APIs.
- Keep comments consumer-oriented: explain semantics, defaults, constraints, and wire-format caveats rather than repeating identifier names mechanically.

## Security & Safety
- Never log Authorization headers, tokens, cookies, or other secret-bearing headers.
- Be explicit about which hosts are permitted for outbound attachment or content downloads.
- Avoid hidden side effects in constructors; callers should control auth, headers, timeouts, and HTTP clients through `Config`.

## Commit & Pull Request Guidelines
- Commits: short imperative subject, ideally 72 characters or fewer.
- Prefer Conventional-style subjects when helpful, such as `docs: clarify search pagination` or `fix: export comment list result type`.
- PRs should describe API changes, compatibility implications, and verification performed.

## Code Organization
- Keep endpoint wrappers thin and predictable.
- Put shared request/response helpers in common files only when they are genuinely reused across multiple resources.
- Prefer small typed result wrappers over leaking anonymous or unexported response structs through the public API.
