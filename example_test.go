package jira_test

import (
	"fmt"

	jira "github.com/jenic/go-jira3-client"
)

func ExampleNewClient() {
	client, err := jira.NewClient(jira.Config{
		BaseURL:    "https://example.atlassian.net",
		AuthHeader: jira.BasicAuthHeader("me@example.com", "api-token"),
		UserAgent:  "example-app/1.0",
		MaxResults: 100,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(client != nil)
	// Output: true
}
