package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestWorklogUpdateMoveAndProperties(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/worklog/10", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method=%s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body["timeSpentSeconds"].(float64) != 3600 {
			t.Fatalf("body=%v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "10", "timeSpentSeconds": 3600})
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/worklog/move", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/worklog/10/properties/team", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode property: %v", err)
			}
			if body["name"] != "platform" {
				t.Fatalf("property body=%v", body)
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"key": "team", "value": map[string]any{"name": "platform"}})
		default:
			t.Fatalf("method=%s", r.Method)
		}
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	wl, err := cl.UpdateWorklog(ctx, "ABC-1", "10", map[string]any{"timeSpentSeconds": 3600})
	if err != nil || wl.ID != "10" {
		t.Fatalf("update=%+v err=%v", wl, err)
	}
	if err := cl.MoveWorklogs(ctx, "ABC-1", map[string]any{"ids": []string{"10"}, "issueIdOrKey": "ABC-2"}); err != nil {
		t.Fatalf("move: %v", err)
	}
	if err := cl.SetWorklogProperty(ctx, "ABC-1", "10", "team", map[string]any{"name": "platform"}); err != nil {
		t.Fatalf("set property: %v", err)
	}
	prop, err := cl.GetWorklogProperty(ctx, "ABC-1", "10", "team")
	if err != nil || prop.Key != "team" {
		t.Fatalf("property=%+v err=%v", prop, err)
	}
}

func TestIssueExtras(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1/properties/team", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method=%s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode property: %v", err)
		}
		if body["name"] != "platform" {
			t.Fatalf("property body=%v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/votes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"votes": 2, "hasVoted": true})
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/remotelink", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "globalId": "gid"})
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/changelog", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("startAt") != "5" {
			t.Fatalf("startAt=%q", r.URL.Query().Get("startAt"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"startAt": 5, "values": []map[string]any{{"id": "100"}}})
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/editmeta", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"fields": map[string]any{"summary": map[string]any{}}})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := cl.SetIssueProperty(ctx, "ABC-1", "team", map[string]any{"name": "platform"}); err != nil {
		t.Fatalf("issue property: %v", err)
	}
	votes, err := cl.GetVotes(ctx, "ABC-1")
	if err != nil || (*votes)["votes"].(float64) != 2 {
		t.Fatalf("votes=%v err=%v", votes, err)
	}
	link, err := cl.CreateOrUpdateRemoteIssueLink(ctx, "ABC-1", map[string]any{"globalId": "gid"})
	if err != nil || (*link)["globalId"] != "gid" {
		t.Fatalf("link=%v err=%v", link, err)
	}
	changelog, err := cl.ListChangelogs(ctx, "ABC-1", 5, 50)
	if err != nil || changelog.StartAt != 5 || len(changelog.Values) != 1 {
		t.Fatalf("changelog=%+v err=%v", changelog, err)
	}
	meta, err := cl.GetEditMeta(ctx, "ABC-1")
	if err != nil || (*meta)["fields"] == nil {
		t.Fatalf("editmeta=%v err=%v", meta, err)
	}
}

func TestFiltersDashboardsAndSchemes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/filter/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("filterName") != "mine" || r.URL.Query().Get("maxResults") != "25" {
			t.Fatalf("query=%s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "1", "name": "mine"}}})
	})
	mux.HandleFunc("/rest/api/3/filter/1/permission", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 100, "type": "global"})
	})
	mux.HandleFunc("/rest/api/3/dashboard/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("dashboardName") != "team" {
			t.Fatalf("query=%s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "7", "name": "team"}}})
	})
	mux.HandleFunc("/rest/api/3/dashboard/7/gadget", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "9"})
	})
	mux.HandleFunc("/rest/api/3/permissionscheme/10/permission", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 11, "permission": "BROWSE_PROJECTS"})
	})
	mux.HandleFunc("/rest/api/3/issuesecurityschemes/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("projectId") != "10000" {
			t.Fatalf("query=%s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "20"}}})
	})
	mux.HandleFunc("/rest/api/3/fieldconfiguration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "30"}}})
	})
	mux.HandleFunc("/rest/api/3/field/customfield_1/context", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "40"}}})
	})
	mux.HandleFunc("/rest/api/3/issuetypescheme", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []map[string]any{{"id": "50"}}})
	})
	mux.HandleFunc("/rest/api/3/issuetypescreenscheme/60/mapping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method=%s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	filters, err := cl.SearchFilters(ctx, FilterSearchParams{FilterName: "mine", MaxResults: 25})
	if err != nil || len(filters.Values) != 1 {
		t.Fatalf("filters=%+v err=%v", filters, err)
	}
	perm, err := cl.AddFilterSharePermission(ctx, "1", map[string]any{"type": "global"})
	if err != nil || (*perm)["type"] != "global" {
		t.Fatalf("filter perm=%v err=%v", perm, err)
	}
	dashboards, err := cl.SearchDashboards(ctx, DashboardSearchParams{DashboardName: "team"})
	if err != nil || len(dashboards.Values) != 1 {
		t.Fatalf("dashboards=%+v err=%v", dashboards, err)
	}
	gadget, err := cl.AddDashboardGadget(ctx, "7", map[string]any{"moduleKey": "key"})
	if err != nil || (*gadget)["id"] != "9" {
		t.Fatalf("gadget=%v err=%v", gadget, err)
	}
	grant, err := cl.CreatePermissionGrant(ctx, "10", map[string]any{"permission": "BROWSE_PROJECTS"}, "")
	if err != nil || (*grant)["permission"] != "BROWSE_PROJECTS" {
		t.Fatalf("grant=%v err=%v", grant, err)
	}
	security, err := cl.SearchIssueSecuritySchemes(ctx, IssueSecuritySearchParams{ProjectID: []string{"10000"}})
	if err != nil || len(security.Values) != 1 {
		t.Fatalf("security=%+v err=%v", security, err)
	}
	configs, err := cl.ListFieldConfigurations(ctx, 0, 0)
	if err != nil || len(configs.Values) != 1 {
		t.Fatalf("configs=%+v err=%v", configs, err)
	}
	contexts, err := cl.ListCustomFieldContexts(ctx, "customfield_1", CustomFieldContextParams{})
	if err != nil || len(contexts.Values) != 1 {
		t.Fatalf("contexts=%+v err=%v", contexts, err)
	}
	schemes, err := cl.ListIssueTypeSchemes(ctx, 0, 0, nil)
	if err != nil || len(schemes.Values) != 1 {
		t.Fatalf("schemes=%+v err=%v", schemes, err)
	}
	if err := cl.AppendIssueTypeScreenSchemeMappings(ctx, "60", map[string]any{"issueTypeMappings": []any{}}); err != nil {
		t.Fatalf("screen scheme mapping: %v", err)
	}
}
