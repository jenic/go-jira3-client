package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestWorklogs_ListAddDelete(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/worklog", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"startAt": 0, "maxResults": 50, "total": 1, "worklogs": []map[string]any{{"id": "w1", "timeSpent": "1h", "timeSpentSeconds": 3600}}})
		case http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "w2", "timeSpent": "2h", "timeSpentSeconds": 7200})
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/worklog/w2", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
		http.NotFound(w, r)
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	lst, err := cl.ListWorklogs(ctx, "ABC-1")
	if err != nil || lst.Total != 1 {
		t.Fatalf("list: %v %v", err, lst)
	}
	wk, err := cl.AddWorklog(ctx, "ABC-1", 120, "", nil)
	if err != nil || wk.ID != "w2" {
		t.Fatalf("add: %v %v", err, wk)
	}
	if err := cl.DeleteWorklog(ctx, "ABC-1", "w2"); err != nil {
		t.Fatalf("del: %v", err)
	}
}
