package jira

import "testing"

func TestValidateOutboundURL_SameHostDefault(t *testing.T) {
	if _, err := ValidateOutboundURL("https://api.example.com/file", "https://api.example.com", nil); err != nil {
		t.Fatalf("same-host URL should be allowed: %v", err)
	}
	if _, err := ValidateOutboundURL("https://media.example.com/file", "https://api.example.com", nil); err == nil {
		t.Fatalf("cross-host URL should be blocked without allowlist")
	}
}

func TestValidateOutboundURL_Allowlist(t *testing.T) {
	if _, err := ValidateOutboundURL("https://media.atlassian.com/file", "https://api.atlassian.com", []string{"media.atlassian.com"}); err != nil {
		t.Fatalf("exact allowlist host should be allowed: %v", err)
	}
	if _, err := ValidateOutboundURL("https://cdn.media.atlassian.com/file", "https://api.atlassian.com", []string{"*.media.atlassian.com"}); err != nil {
		t.Fatalf("wildcard allowlist host should be allowed: %v", err)
	}
}

func TestValidateOutboundURL_BlocksHTTPSDowngrade(t *testing.T) {
	if _, err := ValidateOutboundURL("http://api.example.com/file", "https://api.example.com", nil); err == nil {
		t.Fatalf("HTTP URL should be blocked for HTTPS base URL")
	}
	if _, err := ValidateOutboundURL("http://api.example.com/file", "http://api.example.com", nil); err != nil {
		t.Fatalf("HTTP URL should be allowed for HTTP base URL: %v", err)
	}
}
