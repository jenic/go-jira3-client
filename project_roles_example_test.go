package jira_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	jira "github.com/jenic/go-jira3-client"
)

type roleExampleTransport func(*http.Request) (*http.Response, error)

func (f roleExampleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func ExampleClient_ListProjectRoleDetails() {
	// Inject a transport to make this example runnable without credentials or a Jira site.
	client, err := jira.NewClient(jira.Config{
		BaseURL:    "https://example.atlassian.net",
		AuthHeader: "Bearer example-only",
		HTTPClient: &http.Client{Transport: roleExampleTransport(func(r *http.Request) (*http.Response, error) {
			body := `{"id":10002,"name":"Developers","actors":[{"actorUser":{"accountId":"account-alice"}}]}`
			status := http.StatusOK
			if strings.HasSuffix(r.URL.Path, "/roledetails") {
				body = `[{"id":10002,"name":"Developers","type":"DEFAULT"}]`
			}
			if r.Method == http.MethodDelete {
				status, body = http.StatusNoContent, ""
			}
			return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
		})},
	})
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	roles, err := client.ListProjectRoleDetails(ctx, "ABC")
	if err != nil {
		panic(err)
	}
	fmt.Println(roles[0].ID, roles[0].Name, roles[0].Type)
	role, err := client.AddProjectRoleActors(ctx, "ABC", roles[0].ID, jira.ProjectRoleActors{Users: []string{"account-alice"}})
	if err != nil {
		panic(err)
	}
	fmt.Println(role.Actors[0].ActorUser.AccountID)
	if err := client.RemoveProjectRoleActor(ctx, "ABC", roles[0].ID, jira.ProjectRoleActorSelector{AccountID: "account-alice"}); err != nil {
		panic(err)
	}
	fmt.Println("removed direct assignment")
	// Output:
	// 10002 Developers DEFAULT
	// account-alice
	// removed direct assignment
}
