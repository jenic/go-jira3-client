package jira

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

const roleFixture = `{"id":10002,"name":"Developers","scope":{"type":"PROJECT","project":{"id":"10000","key":"ABC"}},"actors":[{"id":901,"type":"atlassian-user-role-actor","displayName":"Alice","actorUser":{"accountId":"account:alice"}},{"id":902,"type":"atlassian-group-role-actor","displayName":"Engineering","actorGroup":{"groupId":"group-123","name":"engineering","displayName":"Engineering"}}]}`

func TestProjectRoleReads(t *testing.T) {
	requests := 0
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != BasicAuthHeader("me@example.com", "tok") {
			t.Errorf("unexpected method or missing configured authentication")
		}
		switch r.URL.Path {
		case "/rest/api/3/project/ABC/roledetails":
			if r.URL.Query().Get("currentMember") != "false" || r.URL.Query().Get("excludeConnectAddons") != "false" {
				t.Errorf("role filtering: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[{"id":10002,"name":"Developers","roleConfigurable":true,"scope":{"type":"PROJECT","project":{"id":"10000"}},"self":"https://untrusted.invalid/role"}]`))
		case "/rest/api/3/project/ABC/role/10002":
			if r.URL.Query().Get("excludeInactiveUsers") != "false" {
				t.Errorf("inactive users excluded: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(roleFixture))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	roles, err := cl.ListProjectRoleDetails(context.Background(), "ABC")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 1 || roles[0].ID != 10002 || !roles[0].RoleConfigurable || roles[0].Scope.Project.ID != "10000" {
		t.Fatalf("roles: %+v", roles)
	}
	role, err := cl.GetProjectRole(context.Background(), "ABC", roles[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if role.ID != 10002 || role.Name != "Developers" || role.Scope.Project.Key != "ABC" || len(role.Actors) != 2 {
		t.Fatalf("role: %+v", role)
	}
	if role.Actors[0].ID != 901 || role.Actors[0].ActorUser.AccountID != "account:alice" || role.Actors[0].ActorGroup != nil {
		t.Fatalf("user actor: %+v", role.Actors[0])
	}
	if role.Actors[1].ActorGroup.GroupID != "group-123" || role.Actors[1].ActorGroup.Name != "engineering" || role.Actors[1].ActorUser != nil {
		t.Fatalf("group actor: %+v", role.Actors[1])
	}
	if requests != 2 {
		t.Fatalf("unexpected pagination or self URL request: %d", requests)
	}
}

func TestListProjectRoleDetailsTypes(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[
			{"id":1,"type":"DEFAULT","scope":{"type":"PROJECT"}},
			{"id":2,"type":"GUEST_ROLE"},
			{"id":3,"type":"AI_AGENT_ROLE"},
			{"id":4,"type":"FUTURE_ROLE"},
			{"id":5}
		]`))
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	roles, err := cl.ListProjectRoleDetails(context.Background(), "ABC")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"DEFAULT", "GUEST_ROLE", "AI_AGENT_ROLE", "FUTURE_ROLE", ""}
	if len(roles) != len(want) {
		t.Fatalf("got %d roles, want %d", len(roles), len(want))
	}
	for i, roleType := range want {
		if roles[i].Type != roleType {
			t.Errorf("role %d type = %q, want %q", i, roles[i].Type, roleType)
		}
	}
	if roles[0].Scope == nil || roles[0].Scope.Type != "PROJECT" {
		t.Fatalf("scope type not retained independently: %+v", roles[0].Scope)
	}
}

func TestAddProjectRoleActorsPayloads(t *testing.T) {
	for _, tc := range []struct {
		name   string
		actors ProjectRoleActors
		want   map[string][]string
	}{
		{"users", ProjectRoleActors{Users: []string{"account:alice", "account:bob"}}, map[string][]string{"user": {"account:alice", "account:bob"}}},
		{"names", ProjectRoleActors{Groups: []string{"Research & Development"}}, map[string][]string{"group": {"Research & Development"}}},
		{"ids", ProjectRoleActors{GroupIDs: []string{"group-123"}}, map[string][]string{"groupId": {"group-123"}}},
		{"mixed", ProjectRoleActors{Users: []string{"account:alice"}, GroupIDs: []string{"group-123"}}, map[string][]string{"user": {"account:alice"}, "groupId": {"group-123"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/rest/api/3/project/ABC/role/10002" || r.URL.RawQuery != "" {
					t.Errorf("request: %s %s", r.Method, r.URL)
				}
				var got map[string][]string
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
				}
				if !reflect.DeepEqual(got, tc.want) {
					t.Errorf("payload: %#v, want %#v", got, tc.want)
				}
				_, _ = w.Write([]byte(roleFixture))
			}))
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatal(err)
			}
			role, err := cl.AddProjectRoleActors(context.Background(), "ABC", 10002, tc.actors)
			if err != nil {
				t.Fatal(err)
			}
			if len(role.Actors) != 2 {
				t.Fatalf("complete response not retained: %+v", role)
			}
		})
	}
}

func TestRemoveProjectRoleActorEncoding(t *testing.T) {
	for _, tc := range []struct {
		name  string
		actor ProjectRoleActorSelector
		query url.Values
	}{
		{"user", ProjectRoleActorSelector{AccountID: "account:a+b&c"}, url.Values{"user": {"account:a+b&c"}}},
		{"group", ProjectRoleActorSelector{Group: "R&D / + team"}, url.Values{"group": {"R&D / + team"}}},
		{"groupId", ProjectRoleActorSelector{GroupID: "id+&/"}, url.Values{"groupId": {"id+&/"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete || !reflect.DeepEqual(r.URL.Query(), tc.query) {
					t.Errorf("request: %s %s", r.Method, r.URL)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatal(err)
			}
			if err := cl.RemoveProjectRoleActor(context.Background(), "ABC", 10002, tc.actor); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func roleOperations(cl *Client, ctx context.Context, project string) map[string]func() error {
	return map[string]func() error{
		"list": func() error { _, err := cl.ListProjectRoleDetails(ctx, project); return err },
		"get":  func() error { _, err := cl.GetProjectRole(ctx, project, 10002); return err },
		"add": func() error {
			_, err := cl.AddProjectRoleActors(ctx, project, 10002, ProjectRoleActors{Users: []string{"alice"}})
			return err
		},
		"remove": func() error {
			return cl.RemoveProjectRoleActor(ctx, project, 10002, ProjectRoleActorSelector{AccountID: "alice"})
		},
	}
}

func TestProjectRolePathEscaping(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.EscapedPath(), "/jira/rest/api/3/project/A%2FB%3F%23/role") || r.URL.Query().Has("injected") {
			t.Errorf("unescaped project: %s", r.URL)
		}
		if strings.HasSuffix(r.URL.Path, "roledetails") {
			_, _ = w.Write([]byte(`[]`))
		} else {
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL + "/jira"))
	if err != nil {
		t.Fatal(err)
	}
	for name, op := range roleOperations(cl, context.Background(), "A/B?#") {
		t.Run(name, func(t *testing.T) {
			if err := op(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProjectRoleErrorsAndCancellation(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"errorMessages":["role operation failed"]}`))
			}))
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatal(err)
			}
			for name, op := range roleOperations(cl, context.Background(), "ABC") {
				t.Run(name, func(t *testing.T) {
					if err := op(); err == nil || !strings.Contains(err.Error(), "role operation failed") {
						t.Fatalf("error: %v", err)
					}
				})
			}
		})
	}
	cl, err := NewClient(newTestConfig("http://unused.invalid"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, op := range roleOperations(cl, ctx, "ABC") {
		t.Run(name, func(t *testing.T) {
			if err := op(); !errors.Is(err, context.Canceled) {
				t.Fatalf("error: %v", err)
			}
		})
	}
}

func TestProjectRoleValidation(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid request reached transport") }))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for name, op := range roleOperations(cl, ctx, " ") {
		t.Run("project/"+name, func(t *testing.T) {
			if err := op(); err == nil {
				t.Fatal("missing validation")
			}
		})
	}
	for _, id := range []int64{0, -1} {
		if _, err := cl.GetProjectRole(ctx, "ABC", id); err == nil {
			t.Fatal("invalid role accepted")
		}
		if _, err := cl.AddProjectRoleActors(ctx, "ABC", id, ProjectRoleActors{Users: []string{"alice"}}); err == nil {
			t.Fatal("invalid role accepted")
		}
		if err := cl.RemoveProjectRoleActor(ctx, "ABC", id, ProjectRoleActorSelector{AccountID: "alice"}); err == nil {
			t.Fatal("invalid role accepted")
		}
	}
	for _, actors := range []ProjectRoleActors{{}, {Groups: []string{"g"}, GroupIDs: []string{"id"}}, {Users: []string{" "}}, {Groups: []string{""}}, {GroupIDs: []string{""}}} {
		if _, err := cl.AddProjectRoleActors(ctx, "ABC", 1, actors); err == nil {
			t.Fatalf("accepted: %+v", actors)
		}
	}
	for _, actor := range []ProjectRoleActorSelector{{}, {AccountID: "a", Group: "g"}, {AccountID: "a", GroupID: "g"}, {Group: "g", GroupID: "id"}, {AccountID: " "}, {Group: " "}, {GroupID: " "}} {
		if err := cl.RemoveProjectRoleActor(ctx, "ABC", 1, actor); err == nil {
			t.Fatalf("accepted: %+v", actor)
		}
	}
}

func TestProjectRoleEmptyAndMalformedResponses(t *testing.T) {
	for _, body := range []string{`[]`, `[`, `{"id":10002,"actors":[]}`, `{"actors":[{"id":3,"type":"future-type"}]}`} {
		t.Run(body, func(t *testing.T) {
			ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatal(err)
			}
			switch body {
			case `[]`:
				roles, err := cl.ListProjectRoleDetails(context.Background(), "ABC")
				if err != nil || len(roles) != 0 {
					t.Fatalf("roles=%v err=%v", roles, err)
				}
			case `[`:
				if _, err := cl.ListProjectRoleDetails(context.Background(), "ABC"); err == nil {
					t.Fatal("malformed response accepted")
				}
				if _, err := cl.GetProjectRole(context.Background(), "ABC", 1); err == nil {
					t.Fatal("malformed response accepted")
				}
				if _, err := cl.AddProjectRoleActors(context.Background(), "ABC", 1, ProjectRoleActors{Users: []string{"a"}}); err == nil {
					t.Fatal("malformed response accepted")
				}
			default:
				role, err := cl.GetProjectRole(context.Background(), "ABC", 1)
				if err != nil {
					t.Fatal(err)
				}
				if role.Scope != nil {
					t.Fatal("unexpected scope")
				}
				if len(role.Actors) > 0 && (role.Actors[0].Type != "future-type" || role.Actors[0].ActorUser != nil || role.Actors[0].ActorGroup != nil) {
					t.Fatalf("actor: %+v", role.Actors[0])
				}
			}
		})
	}
}
