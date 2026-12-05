package handler

import (
	"strings"
	"sync"
	"time"
)

type ipTenantBinding struct {
	tenantID  string
	expiresAt time.Time
}

// TenantSessionBinder maps ClientIP -> Web Con TenantID learned via scoped DoH URLs (/dns-query/<tenant>),
// allowing native iOS traffic that omits custom headers to still receive the exact Web Con overrides.
type TenantSessionBinder struct {
	mu       sync.RWMutex
	bindings map[string]ipTenantBinding
	ttl      time.Duration
}

// NewTenantSessionBinder initializes an IP-to-Tenant binding cache with default 45-minute TTL.
func NewTenantSessionBinder(ttl time.Duration) *TenantSessionBinder {
	if ttl <= 0 {
		ttl = 45 * time.Minute
	}
	return &TenantSessionBinder{
		bindings: map[string]ipTenantBinding{},
		ttl:      ttl,
	}
}

// Bind associates a client IP with a sanitized tenant ID.
func (b *TenantSessionBinder) Bind(ip, tenantID string) {
	ip = strings.TrimSpace(ip)
	tenantID = strings.TrimSpace(tenantID)
	if ip == "" || tenantID == "" || strings.EqualFold(tenantID, "master") {
		return
	}
	b.mu.Lock()
	b.bindings[ip] = ipTenantBinding{
		tenantID:  tenantID,
		expiresAt: time.Now().Add(b.ttl),
	}
	if len(b.bindings) > 50000 {
		now := time.Now()
		for k, v := range b.bindings {
			if now.After(v.expiresAt) {
				delete(b.bindings, k)
			}
		}
	}
	b.mu.Unlock()
}

// Lookup returns the active tenant ID for an IP if still valid.
func (b *TenantSessionBinder) Lookup(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	b.mu.RLock()
	entry, ok := b.bindings[ip]
	b.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return ""
	}
	return entry.tenantID
}

// UnbindIP removes any cached tenant binding for an IP address.
func (b *TenantSessionBinder) UnbindIP(ip string) {
	if b == nil {
		return
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	b.mu.Lock()
	delete(b.bindings, ip)
	b.mu.Unlock()
}

// UnbindTenant drops all active IP bindings pointing at tenantID.
func (b *TenantSessionBinder) UnbindTenant(tenantID string) {
	if b == nil {
		return
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return
	}
	b.mu.Lock()
	for ip, ent := range b.bindings {
		if strings.EqualFold(ent.tenantID, tenantID) {
			delete(b.bindings, ip)
		}
	}
	b.mu.Unlock()
}
