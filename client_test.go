package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestMyself(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/myself" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got == "" {
			t.Fatalf("missing auth")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "abc", "displayName": "Me"})
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	me, err := cl.Myself(ctx)
	if err != nil {
		t.Fatalf("myself err: %v", err)
	}
	if me.AccountID != "abc" {
		t.Fatalf("accountId=%s", me.AccountID)
	}
}

func TestListProjects(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/project/search" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "10001", "key": "ABC", "name": "Proj"}}})
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ps, err := cl.ListProjects(ctx)
	if err != nil {
		t.Fatalf("list err: %v", err)
	}
	if len(ps) != 1 || ps[0].Key != "ABC" {
		t.Fatalf("projects=%v", ps)
	}
}

func TestListProjects_Paging(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/project/search" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		startAt := r.URL.Query().Get("startAt")
		switch startAt {
		case "0", "":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"startAt":    0,
				"maxResults": 2,
				"total":      3,
				"values": []map[string]any{
					{"id": "10001", "key": "A1", "name": "P1"},
					{"id": "10002", "key": "A2", "name": "P2"},
				},
			})
		case "2":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"startAt":    2,
				"maxResults": 2,
				"total":      3,
				"values": []map[string]any{
					{"id": "10003", "key": "A3", "name": "P3"},
				},
			})
		default:
			t.Fatalf("unexpected startAt=%s", startAt)
		}
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ps, err := cl.ListProjects(ctx)
	if err != nil {
		t.Fatalf("list err: %v", err)
	}
	if len(ps) != 3 || ps[0].Key != "A1" || ps[2].Key != "A3" {
		t.Fatalf("projects=%v", ps)
	}
}

func TestSearchProjects_FiltersAndPaging(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/project/search" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		q := r.URL.Query()
		// Verify filters are forwarded
		if q.Get("query") != "Foo" {
			t.Fatalf("query=%q", q.Get("query"))
		}
		if q.Get("status") != "live" {
			t.Fatalf("status=%q", q.Get("status"))
		}
		if q.Get("ids") != "10001,10002" {
			t.Fatalf("ids=%q", q.Get("ids"))
		}
		if q.Get("keys") != "ABC,DEF" {
			t.Fatalf("keys=%q", q.Get("keys"))
		}
		if q.Get("categoryIds") != "10,20" {
			t.Fatalf("catIds=%q", q.Get("categoryIds"))
		}
		if q.Get("orderBy") != "name" {
			t.Fatalf("orderBy=%q", q.Get("orderBy"))
		}
		// Simulate paging: return 2 items then 1
		start := q.Get("startAt")
		switch start {
		case "0", "":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"startAt":    0,
				"maxResults": 2,
				"total":      3,
				"values": []map[string]any{
					{"id": "10001", "key": "A1", "name": "P1"},
					{"id": "10002", "key": "A2", "name": "P2"},
				},
			})
		case "2":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"startAt":    2,
				"maxResults": 2,
				"total":      3,
				"values": []map[string]any{
					{"id": "10003", "key": "A3", "name": "P3"},
				},
			})
		default:
			t.Fatalf("unexpected startAt=%s", start)
		}
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ps, err := cl.SearchProjects(ctx, ProjectsSearchParams{
		Query:       "Foo",
		Status:      "live",
		IDs:         []string{"10001", "10002"},
		Keys:        []string{"ABC", "DEF"},
		CategoryIDs: []string{"10", "20"},
		OrderBy:     "name",
		PageSize:    2,
	})
	if err != nil {
		t.Fatalf("search err: %v", err)
	}
	if len(ps) != 3 {
		t.Fatalf("projects len=%d", len(ps))
	}
}

func TestSearchIssues(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/search/jql" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"startAt":    0,
			"maxResults": 2,
			"total":      1,
			"issues": []map[string]any{
				{
					"id":  "10010",
					"key": "ABC-1",
					"fields": map[string]any{
						"summary":  "Do the thing",
						"status":   map[string]any{"name": "To Do"},
						"assignee": map[string]any{"displayName": "Jane"},
						"parent": map[string]any{
							"id":   "10009",
							"key":  "ABC-0",
							"self": "https://example.atlassian.net/rest/api/3/issue/10009",
							"fields": map[string]any{
								"summary":   "Parent thing",
								"status":    map[string]any{"name": "In Progress", "statusCategory": map[string]any{"key": "indeterminate", "name": "In Progress"}},
								"issuetype": map[string]any{"name": "Story"},
								"priority":  map[string]any{"name": "High"},
								"assignee":  map[string]any{"displayName": "Alex"},
							},
						},
					},
				},
			},
		})
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := cl.SearchIssues(ctx, "project=ABC", []string{"summary", "status", "assignee"}, 0, 10)
	if err != nil {
		t.Fatalf("search err: %v", err)
	}
	if len(res.Issues) != 1 || res.Issues[0].Key != "ABC-1" {
		t.Fatalf("issues=%v", res.Issues)
	}
	parent := res.Issues[0].Fields.Parent
	if parent == nil || parent.ID != 10009 || parent.Key != "ABC-0" || parent.Self != "https://example.atlassian.net/rest/api/3/issue/10009" {
		t.Fatalf("parent=%v", parent)
	}
	if parent.Fields.Summary != "Parent thing" || parent.Fields.Status.Name != "In Progress" {
		t.Fatalf("parent fields=%v", parent.Fields)
	}
	if parent.Fields.Status.StatusCategory.Key != "indeterminate" || parent.Fields.Status.StatusCategory.Name != "In Progress" {
		t.Fatalf("parent status category=%v", parent.Fields.Status.StatusCategory)
	}
	if parent.Fields.IssueType == nil || parent.Fields.IssueType.Name != "Story" {
		t.Fatalf("parent issue type=%v", parent.Fields.IssueType)
	}
	if parent.Fields.Priority == nil || parent.Fields.Priority.Name != "High" {
		t.Fatalf("parent priority=%v", parent.Fields.Priority)
	}
	if parent.Fields.Assignee == nil || parent.Fields.Assignee.DisplayName != "Alex" {
		t.Fatalf("parent=%v", parent)
	}
}

func TestCreateEditDeleteIssue(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/api/3/issue":
			if r.Method == http.MethodPost {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "10010", "key": "ABC-10"})
				return
			}
		case "/rest/api/3/issue/ABC-10":
			switch r.Method {
			case http.MethodPut:
				w.WriteHeader(204)
				return
			case http.MethodDelete:
				w.WriteHeader(204)
				return
			}
		case "/rest/api/3/bulk/issues/delete":
			if r.Method == http.MethodPost {
				w.WriteHeader(204)
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := cl.CreateIssue(ctx, map[string]any{"fields": map[string]any{"summary": "x"}})
	if err != nil {
		t.Fatalf("create err: %v", err)
	}
	if out["key"].(string) != "ABC-10" {
		t.Fatalf("create out=%v", out)
	}
	if err := cl.EditIssue(ctx, "ABC-10", map[string]any{"fields": map[string]any{"summary": "y"}}); err != nil {
		t.Fatalf("edit err: %v", err)
	}
	if err := cl.DeleteIssue(ctx, "ABC-10"); err != nil {
		t.Fatalf("delete err: %v", err)
	}
	if err := cl.BulkDeleteIssues(ctx, []string{"ABC-10"}, true); err != nil {
		t.Fatalf("bulk delete err: %v", err)
	}
}
