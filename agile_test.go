package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestAgile_Boards_Sprints_Issues_Epics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/board", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": 10, "name": "Scrum", "type": "scrum"}}})
	})
	mux.HandleFunc("/rest/agile/1.0/board/10/sprint", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": 100, "name": "S1", "state": "active", "originBoardId": 10}}})
	})
	mux.HandleFunc("/rest/agile/1.0/sprint/100/issue", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"startAt": 0, "maxResults": 50, "total": 1, "issues": []map[string]any{{"key": "ABC-1", "fields": map[string]any{"summary": "Hello", "status": map[string]any{"name": "To Do"}}}}})
	})
	mux.HandleFunc("/rest/agile/1.0/board/10/epic", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": 200, "name": "E1"}}})
	})
	mux.HandleFunc("/rest/agile/1.0/epic/200/issue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]any{"startAt": 0, "maxResults": 50, "total": 0, "issues": []any{}})
			return
		}
		if r.Method == http.MethodPost {
			w.WriteHeader(204)
			return
		}
	})
	mux.HandleFunc("/rest/agile/1.0/epic/none/issue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(204)
			return
		}
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, _ := NewClient(newTestConfig(ts.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if bs, err := cl.AgileListBoards(ctx, "scrum", "", "", 0, 50); err != nil || len(bs) == 0 {
		t.Fatalf("boards: %v %v", err, bs)
	}
	if ss, err := cl.AgileListSprints(ctx, 10, "active"); err != nil || len(ss) == 0 {
		t.Fatalf("sprints: %v %v", err, ss)
	}
	if is, err := cl.AgileSprintIssues(ctx, 100, []string{"summary", "status"}, 0, 50); err != nil || is.Total != 1 {
		t.Fatalf("issues: %v %v", err, is)
	}
	if es, err := cl.AgileListEpics(ctx, 10, 0, 50); err != nil || len(es) == 0 {
		t.Fatalf("epics: %v %v", err, es)
	}
	if _, err := cl.AgileEpicIssues(ctx, 200, nil, 0, 50); err != nil {
		t.Fatalf("epic issues: %v", err)
	}
	if err := cl.AgileAddIssuesToEpic(ctx, 200, []string{"ABC-1"}); err != nil {
		t.Fatalf("add to epic: %v", err)
	}
	if err := cl.AgileRemoveIssuesFromEpic(ctx, []string{"ABC-1"}); err != nil {
		t.Fatalf("remove from epic: %v", err)
	}
}
