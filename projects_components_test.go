package jira

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestCreateComponent_RequestPayloadAndContentType(t *testing.T) {
	var gotCT string
	var gotBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/component", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		gotCT = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "c2", "name": "UI"})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	c, err := cl.CreateComponent(ctx, "UI", "ABC")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if c == nil || c.ID != "c2" {
		t.Fatalf("create component result: %#v", c)
	}
	if !strings.HasPrefix(strings.ToLower(gotCT), "application/json") {
		t.Fatalf("content-type not set correctly: %q", gotCT)
	}
	if gotBody == nil || gotBody["project"] != "ABC" || gotBody["name"] != "UI" {
		t.Fatalf("payload mismatch: %#v", gotBody)
	}
	if _, has := gotBody["projectId"]; has {
		t.Fatalf("unexpected projectId in payload: %#v", gotBody)
	}
}
