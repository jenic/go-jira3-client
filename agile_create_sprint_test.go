package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestAgile_CreateSprint(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/sprint", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body["name"] != "S1" {
			t.Fatalf("name=%v", body["name"])
		}
		if body["originBoardId"].(float64) != 10 {
			t.Fatalf("board=%v", body["originBoardId"])
		}
		// Return a stub sprint
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 100, "name": "S1", "state": "future", "originBoardId": 10})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(14 * 24 * time.Hour)
	sp, err := cl.AgileCreateSprint(ctx, "S1", start, end, 10, "")
	if err != nil {
		t.Fatalf("create sprint: %v", err)
	}
	if sp == nil || sp.ID == 0 || sp.Name != "S1" {
		t.Fatalf("resp=%+v", sp)
	}
}
