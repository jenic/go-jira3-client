package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestBulkEditIssuesFields(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/bulk/issues/fields", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		ids, _ := body["selectedIssueIdsOrKeys"].([]any)
		if len(ids) != 2 {
			t.Fatalf("ids len=%d", len(ids))
		}
		// Validate required envelope fields
		if _, ok := body["selectedActions"]; !ok {
			t.Fatalf("missing selectedActions")
		}
		edited, _ := body["editedFieldsInput"].(map[string]any)
		if edited == nil {
			t.Fatalf("missing editedFieldsInput")
		}
		// Expect singleLineTextFields with summary text
		sl, _ := edited["singleLineTextFields"].([]any)
		if len(sl) == 0 {
			t.Fatalf("missing singleLineTextFields: %v", edited)
		}
		first, _ := sl[0].(map[string]any)
		if first["fieldId"] != "summary" || first["text"] != "New" {
			t.Fatalf("singleLineTextFields[0]=%v", first)
		}
		w.WriteHeader(204)
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := cl.BulkEditIssuesFields(ctx, []string{"ABC-1", "ABC-2"}, map[string]any{"summary": "New"}, nil); err != nil {
		t.Fatalf("bulk edit: %v", err)
	}
}
