package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestTransitions_ListAndDo(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/transitions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"transitions": []map[string]any{{"id": "11", "name": "Done", "to": map[string]any{"name": "Done"}}}})
		case http.MethodPost:
			w.WriteHeader(204)
		default:
			http.NotFound(w, r)
		}
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	got, err := cl.ListTransitions(ctx, "ABC-1")
	if err != nil || len(got) != 1 || got[0].ID != "11" {
		t.Fatalf("list: err=%v got=%v", err, got)
	}
	if err := cl.DoTransition(ctx, "ABC-1", "11", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
}
