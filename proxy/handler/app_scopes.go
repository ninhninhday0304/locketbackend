package handler

import (
	"encoding/json"
	"os"
	"strings"
)

// AppScope describes one unlockable app: its slug, display name and every hostname
// that belongs to it. One list drives three layers so they can never drift apart:
//
//  1. DoH scoping   -> /d/<slug>/dns-query only answers these hosts with the VPS IP
//  2. iOS profile   -> SupplementalMatchDomains = these hosts only
//  3. MITM allow-list + edge SNI routing (loaded by config / nginx)
type AppScope struct {
	Slug  string   `json:"slug"`
	Name  string   `json:"name"`
	Hosts []string `json:"hosts"`
}

type appSpecFile struct {
	Apps []AppScope `json:"apps"`
}

// LoadAppScopes reads the per-app host spec. A missing or broken file disables the
// feature (returns nil) instead of crashing the gateway.
func LoadAppScopes(path string) []AppScope {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return nil
	}
	var spec appSpecFile
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil
	}
	out := make([]AppScope, 0, len(spec.Apps))
	for _, a := range spec.Apps {
		a.Slug = strings.ToLower(strings.TrimSpace(a.Slug))
		if a.Slug == "" || len(a.Hosts) == 0 {
			continue
		}
		out = append(out, a)
	}
	return out
}

// Matches reports whether host belongs to this app scope (exact or *.suffix wildcard).
func (a AppScope) Matches(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" {
		return false
	}
	for _, raw := range a.Hosts {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		if p == h {
			return true
		}
		if strings.HasPrefix(p, "*.") {
			suf := p[1:] // ".example.com"
			if strings.HasSuffix(h, suf) && len(h) > len(suf) {
				return true
			}
		}
	}
	return false
}

// ScopeForHost returns the slug owning host ("" when no scope claims it).
func ScopeForHost(scopes []AppScope, host string) string {
	for _, s := range scopes {
		if s.Matches(host) {
			return s.Slug
		}
	}
	return ""
}

// AllScopeHosts flattens every host from every scope, deduplicated and lowercased.
func AllScopeHosts(scopes []AppScope) []string {
	seen := make(map[string]bool, len(scopes)*4)
	out := make([]string, 0, len(scopes)*4)
	for _, s := range scopes {
		for _, h := range s.Hosts {
			h = strings.ToLower(strings.TrimSpace(h))
			if h == "" || seen[h] {
				continue
			}
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}
