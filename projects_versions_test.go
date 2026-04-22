package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestVersions_ListAndUpdate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/project/ABC/versions", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "v1", "name": "1.0", "released": false, "archived": false}})
	})
	mux.HandleFunc("/rest/api/3/version", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "v2", "name": "2.0"})
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/rest/api/3/version/v2", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "v2", "released": true})
			return
		}
		http.NotFound(w, r)
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if xs, err := cl.ListVersions(ctx, "ABC"); err != nil || len(xs) != 1 {
		t.Fatalf("list: %v %v", err, xs)
	}
	if v, err := cl.CreateVersion(ctx, "2.0", 10001); err != nil || v.ID != "v2" {
		t.Fatalf("create: %v %v", err, v)
	}
	if v, err := cl.UpdateVersion(ctx, "v2", map[string]any{"released": true}); err != nil || !v.Released {
		t.Fatalf("update: %v %v", err, v)
	}
}

func TestComponents_ListCreateDelete(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/project/ABC/components", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "c1", "name": "Backend"}})
	})
	mux.HandleFunc("/rest/api/3/component", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "c2", "name": "UI"})
			return
		}
	})
	mux.HandleFunc("/rest/api/3/component/c2", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if xs, err := cl.ListComponents(ctx, "ABC"); err != nil || len(xs) != 1 {
		t.Fatalf("list: %v %v", err, xs)
	}
	if c, err := cl.CreateComponent(ctx, "UI", "ABC"); err != nil || c.ID != "c2" {
		t.Fatalf("create: %v %v", err, c)
	}
	if err := cl.DeleteComponent(ctx, "c2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
