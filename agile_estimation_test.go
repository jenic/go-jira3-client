package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestAgile_BoardEstimation(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/board/10/configuration", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"estimation": map[string]any{
				"type": "field",
				"field": map[string]any{
					"fieldId":     " customfield_10016 ",
					"displayName": " Story Points ",
				},
			},
		})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	got, err := cl.AgileBoardEstimation(ctx, 10)
	if err != nil {
		t.Fatalf("board estimation: %v", err)
	}
	if got == nil || got.Type != "field" || got.FieldID != "customfield_10016" || got.DisplayName != "Story Points" {
		t.Fatalf("estimation=%+v", got)
	}
}

func TestAgile_BoardEstimationNone(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/board/10/configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"estimation": map[string]any{"type": "none"},
		})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	got, err := cl.AgileBoardEstimation(ctx, 10)
	if err != nil {
		t.Fatalf("board estimation: %v", err)
	}
	if got == nil || got.Type != "none" || got.FieldID != "" || got.DisplayName != "" {
		t.Fatalf("estimation=%+v", got)
	}
}

func TestAgile_IssueEstimation(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
		want string
	}{
		{name: "string", body: map[string]any{"fieldId": " customfield_10016 ", "value": " 8.0 "}, want: "8.0"},
		{name: "number", body: map[string]any{"fieldId": "customfield_10016", "value": 21}, want: "21"},
		{name: "decimal", body: map[string]any{"fieldId": "customfield_10016", "value": 2.5}, want: "2.5"},
		{name: "null", body: map[string]any{"fieldId": "customfield_10016", "value": nil}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/rest/agile/1.0/issue/ABC-1/estimation", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Fatalf("method=%s", r.Method)
				}
				if got := r.URL.Query().Get("boardId"); got != "10" {
					t.Fatalf("boardId=%q", got)
				}
				_ = json.NewEncoder(w).Encode(tt.body)
			})
			ts := testutil.NewServer(t, mux)
			defer ts.Close()

			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatalf("client: %v", err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			got, err := cl.AgileIssueEstimation(ctx, 10, "ABC-1")
			if err != nil {
				t.Fatalf("issue estimation: %v", err)
			}
			if got == nil || got.FieldID != "customfield_10016" || got.Value != tt.want {
				t.Fatalf("estimation=%+v want value %q", got, tt.want)
			}
		})
	}
}

func TestAgile_UpdateIssueEstimation(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/agile/1.0/issue/ABC-1/estimation", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method=%s", r.Method)
		}
		if got := r.URL.Query().Get("boardId"); got != "10" {
			t.Fatalf("boardId=%q", got)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["value"] != "8.0" {
			t.Fatalf("value=%q", body["value"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"fieldId": "customfield_10016", "value": "8.0"})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	got, err := cl.AgileUpdateIssueEstimation(ctx, 10, "ABC-1", "8.0")
	if err != nil {
		t.Fatalf("update issue estimation: %v", err)
	}
	if got == nil || got.FieldID != "customfield_10016" || got.Value != "8.0" {
		t.Fatalf("estimation=%+v", got)
	}
}

func TestAgile_EstimationGuards(t *testing.T) {
	mux := http.NewServeMux()
	var requests int
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if got, err := cl.AgileBoardEstimation(ctx, 0); got != nil || err != nil {
		t.Fatalf("board guard got=%+v err=%v", got, err)
	}
	if got, err := cl.AgileIssueEstimation(ctx, 0, "ABC-1"); got != nil || err != nil {
		t.Fatalf("issue board guard got=%+v err=%v", got, err)
	}
	if got, err := cl.AgileIssueEstimation(ctx, 10, " "); got != nil || err != nil {
		t.Fatalf("issue key guard got=%+v err=%v", got, err)
	}
	if got, err := cl.AgileUpdateIssueEstimation(ctx, 0, "ABC-1", "8.0"); got != nil || err != nil {
		t.Fatalf("update board guard got=%+v err=%v", got, err)
	}
	if got, err := cl.AgileUpdateIssueEstimation(ctx, 10, " ", "8.0"); got != nil || err != nil {
		t.Fatalf("update key guard got=%+v err=%v", got, err)
	}
	if requests != 0 {
		t.Fatalf("requests=%d", requests)
	}
}
