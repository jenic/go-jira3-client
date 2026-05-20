package jira

import (
	"fmt"
	"net/url"
	"strings"
)

// Host policy helpers in this file constrain outbound attachment downloads to approved hosts.

// ValidateOutboundURL validates an outbound URL against same-host and allowlist policy.
func ValidateOutboundURL(rawURL, baseURL string, allowHosts []string) (*url.URL, error) {
	return validateOutboundURL(rawURL, baseURL, allowHosts, false)
}

func validateOutboundURL(rawURL, baseURL string, allowHosts []string, allowInsecure bool) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}
	if !u.IsAbs() || strings.TrimSpace(u.Hostname()) == "" {
		return nil, fmt.Errorf("URL must be absolute: %q", rawURL)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}

	targetHost := strings.ToLower(strings.TrimSpace(u.Hostname()))
	baseHost := ""
	baseScheme := ""
	if strings.TrimSpace(baseURL) != "" {
		bu, berr := url.Parse(strings.TrimSpace(baseURL))
		if berr == nil {
			baseHost = strings.ToLower(strings.TrimSpace(bu.Hostname()))
			baseScheme = strings.ToLower(strings.TrimSpace(bu.Scheme))
		}
	}
	if !allowInsecure && baseScheme == "https" && u.Scheme == "http" {
		return nil, fmt.Errorf("insecure URL scheme %q is not allowed for HTTPS base URL", u.Scheme)
	}

	normalized := normalizeHostAllowlist(allowHosts)
	if len(normalized) == 0 {
		if baseHost == "" {
			return nil, fmt.Errorf("host policy unavailable: missing base host and empty allowlist")
		}
		if targetHost != baseHost {
			return nil, fmt.Errorf("host %q is not allowed; expected %q", targetHost, baseHost)
		}
		return u, nil
	}

	if targetHost == baseHost || hostAllowedByPolicy(targetHost, normalized) {
		return u, nil
	}
	return nil, fmt.Errorf("host %q is not allowed by configured host policy", targetHost)
}

// normalizeHostAllowlist canonicalizes host rules and removes duplicates.
func normalizeHostAllowlist(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, raw := range in {
		h := strings.ToLower(strings.TrimSpace(raw))
		if h == "" {
			continue
		}
		if strings.Contains(h, "://") {
			if u, err := url.Parse(h); err == nil && u.Hostname() != "" {
				h = strings.ToLower(strings.TrimSpace(u.Hostname()))
			}
		}
		if _, ok := seen[h]; ok {
			continue
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}
	return out
}

// hostAllowedByPolicy reports whether host matches any host allowlist rule.
func hostAllowedByPolicy(host string, allowlist []string) bool {
	for _, rule := range allowlist {
		if rule == host {
			return true
		}
		if strings.HasPrefix(rule, "*.") {
			suffix := strings.TrimPrefix(rule, "*.")
			if strings.HasSuffix(host, "."+suffix) {
				return true
			}
		}
		if strings.HasPrefix(rule, ".") {
			if strings.HasSuffix(host, rule) {
				return true
			}
		}
	}
	return false
}
