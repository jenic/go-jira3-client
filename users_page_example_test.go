package jira_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	jira "github.com/jenic/go-jira3-client"
)

type userPageExampleTransport func(*http.Request) (*http.Response, error)

func (f userPageExampleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func ExampleClient_SearchUsersPage() {
	client, err := jira.NewClient(jira.Config{
		BaseURL:    "https://example.atlassian.net",
		AuthHeader: "Bearer example-only",
		HTTPClient: &http.Client{Transport: userPageExampleTransport(func(r *http.Request) (*http.Response, error) {
			body := `[{"accountId":"alice-1"},{"accountId":"alice-2"}]`
			if r.URL.Query().Get("startAt") != "0" {
				body = `[{"accountId":"alice-3"}]`
			}
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
		})},
	})
	if err != nil {
		panic(err)
	}
	const pageSize = 2
	var users []jira.User
	for start := 0; ; start += pageSize {
		page, err := client.SearchUsersPage(context.Background(), "Alice", start, pageSize)
		if err != nil {
			panic(err)
		}
		users = append(users, page...)
		if start+len(page) >= 1000 {
			panic("search may be incomplete; refine query or use an account ID")
		}
		if len(page) < pageSize {
			break
		}
	}
	fmt.Println(len(users))
	fmt.Println(users[2].AccountID)
	// Output:
	// 3
	// alice-3
}
