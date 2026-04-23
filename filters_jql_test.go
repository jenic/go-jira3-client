package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestFilters_AndJQLValidate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/filter/my", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "f1", "name": "Mine", "jql": "project=ABC"}})
	})
	mux.HandleFunc("/rest/api/3/filter/f1", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "f1", "name": "Mine", "jql": "project=ABC"})
	})
	mux.HandleFunc("/rest/api/3/jql/parse", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"queryStrings": []map[string]any{{"valid": true}}})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if xs, err := cl.ListMyFilters(ctx); err != nil || len(xs) != 1 {
		t.Fatalf("filters: %v %v", err, xs)
	}
	if f, err := cl.GetFilter(ctx, "f1"); err != nil || f.JQL == "" {
		t.Fatalf("get filter: %v %v", err, f)
	}
	if ok, err := cl.ValidateJQL(ctx, "project=ABC"); err != nil || !ok {
		t.Fatalf("validate: %v %v", err, ok)
	}
}

func TestParseJQL_LiveQueriesShape(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/jql/parse", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"queries": []map[string]any{{
				"query":    "key = ABC-1234",
				"errors":   []string{},
				"warnings": []string{},
			}},
		})
	})
	cl := newTestClient(t, mux)
	res, err := cl.ParseJQL(context.Background(), "key = ABC-1234")
	if err != nil {
		t.Fatalf("ParseJQL returned error: %v", err)
	}
	if res == nil || !res.Valid || len(res.Errors) != 0 {
		t.Fatalf("want valid result, got %#v", res)
	}
}

func TestParseJQL_LiveQueriesShapeErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/jql/parse", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"queries": []map[string]any{{
				"query":  "project = INVALID",
				"errors": []string{"The value 'INVALID' does not exist for the field 'project'."},
			}},
		})
	})
	cl := newTestClient(t, mux)
	res, err := cl.ParseJQL(context.Background(), "project = INVALID")
	if err != nil {
		t.Fatalf("ParseJQL returned error: %v", err)
	}
	if res == nil || res.Valid {
		t.Fatalf("want invalid result, got %#v", res)
	}
	if len(res.Errors) != 1 || res.Errors[0].Message == "" {
		t.Fatalf("want parsed errors, got %#v", res)
	}
}

func TestParseJQL_UnrecognizedPayload(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/jql/parse", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"foo": "bar"})
	})
	cl := newTestClient(t, mux)
	if _, err := cl.ParseJQL(context.Background(), "key = ABC-1234"); err == nil {
		t.Fatalf("expected error for unrecognized payload")
	}
}
