package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestMeta_Lists(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/priority", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "1", "name": "High"}})
	})
	mux.HandleFunc("/rest/api/3/status", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "2", "name": "To Do"}})
	})
	mux.HandleFunc("/rest/api/3/resolution", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "3", "name": "Fixed"}})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()
	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if ps, err := cl.ListPriorities(ctx); err != nil || len(ps) != 1 {
		t.Fatalf("priorities: %v %v", err, ps)
	}
	if ss, err := cl.ListStatuses(ctx); err != nil || len(ss) != 1 {
		t.Fatalf("statuses: %v %v", err, ss)
	}
	if rs, err := cl.ListResolutions(ctx); err != nil || len(rs) != 1 {
		t.Fatalf("resolutions: %v %v", err, rs)
	}
}
