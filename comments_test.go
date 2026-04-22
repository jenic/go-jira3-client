package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestComments_ListAddDelete(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/comment", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"startAt": 0, "maxResults": 50, "total": 1,
				"comments": []map[string]any{{"id": "c1", "body": map[string]any{"type": "doc", "version": 1}}},
			})
		case http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "c2", "body": map[string]any{"type": "doc", "version": 1}})
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/comment/c2", func(w http.ResponseWriter, r *http.Request) {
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
		t.Fatalf("new client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	lst, err := cl.ListComments(ctx, "ABC-1", 0, 0)
	if err != nil || lst.Total != 1 {
		t.Fatalf("list err=%v resp=%v", err, lst)
	}
	cmt, err := cl.AddComment(ctx, "ABC-1", BuildADFParagraph("hi"))
	if err != nil || cmt.ID != "c2" {
		t.Fatalf("add err=%v cmt=%v", err, cmt)
	}
	if err := cl.DeleteComment(ctx, "ABC-1", "c2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
