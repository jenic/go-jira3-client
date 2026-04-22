package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestUsers_SearchAndAssignable(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/user/search", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"accountId": "acc1", "displayName": "Alice", "emailAddress": "alice@example.com"}})
	})
	mux.HandleFunc("/rest/api/3/user/assignable/search", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"accountId": "acc2", "displayName": "Bob"}})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if xs, err := cl.SearchUsers(ctx, "a", 50); err != nil || len(xs) != 1 {
		t.Fatalf("search: %v %v", err, xs)
	}
	if xs, err := cl.SearchAssignableUsers(ctx, "ABC", "b"); err != nil || len(xs) != 1 {
		t.Fatalf("assignable: %v %v", err, xs)
	}
}

func TestResolveAccountID(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/user/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		switch q {
		case "acc1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"accountId": "acc1", "displayName": "A", "emailAddress": "a@example.com"}})
		case "jsmith":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"accountId": "acc-jsmith", "displayName": "John Smith", "emailAddress": "jsmith@example.com"}})
		case "smith":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"accountId": "acc-1", "displayName": "J Smith", "emailAddress": "smith1@example.com"}, {"accountId": "acc-2", "displayName": "J Smith", "emailAddress": "smith2@example.com"}})
		default:
			_ = json.NewEncoder(w).Encode([]any{})
		}
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if id, err := cl.ResolveAccountID(ctx, "acc1"); err != nil || id != "acc1" {
		t.Fatalf("accountId resolve: %v %s", err, id)
	}
	if id, err := cl.ResolveAccountID(ctx, "jsmith"); err != nil || id != "acc-jsmith" {
		t.Fatalf("name resolve: %v %s", err, id)
	}
	if _, err := cl.ResolveAccountID(ctx, "smith"); err == nil {
		t.Fatalf("expected ambiguity error")
	}
	if _, err := cl.ResolveAccountID(ctx, "unknown"); err == nil {
		t.Fatalf("expected not-found error")
	}
}
