// Package jira provides a reusable Jira Cloud REST v3 client with small, focused
// helpers for common Jira resources such as issues, projects, users, Agile
// boards, comments, attachments, and workflow transitions.
//
// The package is transport-focused: callers provide authentication and any
// application-specific configuration, then use Client methods to interact with
// Jira endpoints directly. See Config and NewClient for the primary entry point.
package jira
