package jira

import "time"

func newTestConfig(baseURL string, opts ...func(*Config)) Config {
	cfg := Config{
		BaseURL:    baseURL,
		AuthHeader: BasicAuthHeader("me@example.com", "tok"),
		Timeout:    5 * time.Second,
		MaxResults: 50,
		LogPrefix:  "test",
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}
