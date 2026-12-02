package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// MaskedCKeyView exposes CKey (api.xah.io) settings safely to Admin UI without leaking the raw secret.
type MaskedCKeyView struct {
	Enabled         bool   `json:"enabled"`
	HasAPIKey       bool   `json:"has_api_key"`
	KeyMasked       string `json:"key_masked"`
	Endpoint        string `json:"endpoint"`
	Model           string `json:"model"`
	ResetMode       string `json:"reset_mode"`
	DailyLimit      int    `json:"daily_limit"`
	TotalAIShots    int    `json:"total_ai_shots"`
	TodayAIShots    int    `json:"today_ai_shots"`
	LastCheckStatus string `json:"last_check_status"`
	LastCheckAt     string `json:"last_check_at"`
}

// MaskAPIKey masks an API key leaving only prefix and last 4 characters visible.
func MaskAPIKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if len(raw) <= 8 {
		return strings.Repeat("•", len(raw))
	}
	return raw[:4] + strings.Repeat("•", 8) + raw[len(raw)-4:]
}

// SanitizedSnapshot returns a copy of SettingsPayload with raw CKey APIKey replaced by a masked flag.
func (s *LocketSettingsStore) SanitizedSnapshot() SettingsPayload {
	snap := s.Snapshot()
	if snap.Global.CKey.APIKey != "" {
		snap.Global.CKey.APIKey = MaskAPIKey(snap.Global.CKey.APIKey)
	}
	for id, t := range snap.Tenants {
		if t.CKeyAPIKey != "" {
			t.CKeyAPIKey = MaskAPIKey(t.CKeyAPIKey)
			snap.Tenants[id] = t
		}
	}
	return snap
}

// GetCKeyView returns masked CKey telemetry & quota settings.
func (s *LocketSettingsStore) GetCKeyView() MaskedCKeyView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ck := s.data.Global.CKey
	ep := strings.TrimSpace(ck.Endpoint)
	if ep == "" {
		ep = "https://api.xah.io/v1/images/generations"
	}
	model := strings.TrimSpace(ck.Model)
	if model == "" {
		model = "wowztools/Nano-Banana-2"
	}
	mode := strings.TrimSpace(ck.ResetMode)
	if mode == "" {
		mode = "daily_00"
	}
	return MaskedCKeyView{
		Enabled:         ck.Enabled,
		HasAPIKey:       strings.TrimSpace(ck.APIKey) != "",
		KeyMasked:       MaskAPIKey(ck.APIKey),
		Endpoint:        ep,
		Model:           model,
		ResetMode:       mode,
		DailyLimit:      ck.DailyLimit,
		TotalAIShots:    ck.TotalAIShots,
		TodayAIShots:    ck.TodayAIShots,
		LastCheckStatus: ck.LastCheckStatus,
		LastCheckAt:     ck.LastCheckAt,
	}
}

// CKeyUpdateRequest represents partial updates or multi-actions on CKey AI configuration.
type CKeyUpdateRequest struct {
	Action     string `json:"action,omitempty"`
	Enabled    *bool  `json:"enabled,omitempty"`
	APIKey     string `json:"api_key,omitempty"`
	Endpoint   string `json:"endpoint,omitempty"`
	Model      string `json:"model,omitempty"`
	ResetMode  string `json:"reset_mode,omitempty"`
	DailyLimit *int   `json:"daily_limit,omitempty"`
	Delta      int    `json:"delta,omitempty"`
}

// UpdateCKey updates CKey settings cleanly without overwriting existing key with masked placeholders.
func (s *LocketSettingsStore) UpdateCKey(req CKeyUpdateRequest) (MaskedCKeyView, error) {
	s.mu.Lock()
	ck := &s.data.Global.CKey
	if req.Enabled != nil {
		ck.Enabled = *req.Enabled
		s.data.Global.AICameraEnabled = *req.Enabled
	}
	if key := strings.TrimSpace(req.APIKey); key != "" && !strings.Contains(key, "•") {
		ck.APIKey = key
	}
	if ep := strings.TrimSpace(req.Endpoint); ep != "" {
		ck.Endpoint = ep
	}
	if m := strings.TrimSpace(req.Model); m != "" {
		ck.Model = m
		s.data.Global.AIModel = m
	}
	if mode := strings.TrimSpace(req.ResetMode); mode == "daily_00" || mode == "total" {
		ck.ResetMode = mode
	}
	if req.DailyLimit != nil && *req.DailyLimit >= 0 {
		ck.DailyLimit = *req.DailyLimit
		s.data.Global.AIDailyQuota = *req.DailyLimit
	}
	switch req.Action {
	case "reset_today":
		ck.TodayAIShots = 0
	case "apply_all_tenants":
		en := ck.Enabled
		for id, t := range s.data.Tenants {
			t.AICameraEnabled = &en
			t.AIDailyQuota = ck.DailyLimit
			t.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			s.data.Tenants[id] = t
		}
		for cid, c := range s.data.Customers {
			c.AIEnabled = en
			c.AILimit = ck.DailyLimit
			if ck.ResetMode != "" {
				c.AIMode = ck.ResetMode
			}
			c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			s.data.Customers[cid] = c
		}
	case "bulk_add_quota":
		if req.Delta != 0 {
			for cid, c := range s.data.Customers {
				if c.AILimit > 0 || req.Delta > 0 {
					c.AILimit += req.Delta
					if c.AILimit < 0 {
						c.AILimit = 0
					}
					c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
					s.data.Customers[cid] = c
				}
			}
		}
	}
	s.data.Global.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	err := s.saveLocked()
	s.mu.Unlock()
	if err != nil {
		return MaskedCKeyView{}, err
	}
	return s.GetCKeyView(), nil
}

// TestCKeyConnectivity verifies configured or candidate CKey against /v1/models on api.xah.io.
func (s *LocketSettingsStore) TestCKeyConnectivity(ctx context.Context, candidateKey string) (int, string) {
	s.mu.RLock()
	key := strings.TrimSpace(candidateKey)
	if key == "" || strings.Contains(key, "•") {
		key = strings.TrimSpace(s.data.Global.CKey.APIKey)
	}
	ep := strings.TrimSpace(s.data.Global.CKey.Endpoint)
	s.mu.RUnlock()

	if key == "" {
		return 0, "Chưa có CKey API key (api.xah.io)"
	}
	modelsURL := "https://api.xah.io/v1/models"
	if ep != "" {
		if idx := strings.Index(ep, "/v1/"); idx > 0 {
			modelsURL = ep[:idx] + "/v1/models"
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return 0, err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+key)
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	statusMsg := ""
	code := 0
	if err != nil {
		statusMsg = "Lỗi kết nối: " + err.Error()
	} else {
		code = resp.StatusCode
		resp.Body.Close()
		if code >= 200 && code < 300 {
			statusMsg = fmt.Sprintf("HTTP %d OK (api.xah.io hợp lệ)", code)
		} else {
			statusMsg = fmt.Sprintf("HTTP %d từ api.xah.io", code)
		}
	}

	s.mu.Lock()
	s.data.Global.CKey.LastCheckStatus = statusMsg
	s.data.Global.CKey.LastCheckAt = time.Now().UTC().Format(time.RFC3339)
	_ = s.saveLocked()
	s.mu.Unlock()
	return code, statusMsg
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ListCustomers returns sorted provisioned DNS customers.
func (s *LocketSettingsStore) ListCustomers() []ProvisionedCustomer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ProvisionedCustomer, 0, len(s.data.Customers))
	for _, c := range s.data.Customers {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

// UpsertCustomer adds or updates a DNS/Locket customer record.
func (s *LocketSettingsStore) UpsertCustomer(c ProvisionedCustomer) (ProvisionedCustomer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	c.CustomerID = strings.TrimSpace(c.CustomerID)
	if c.CustomerID == "" {
		c.CustomerID = "cust_" + randomHex(4)
	}
	c.Username = strings.TrimSpace(strings.TrimPrefix(c.Username, "@"))
	if c.UID == "" {
		c.UID = "UID_" + randomHex(8)
	}
	if c.TenantID == "" {
		c.TenantID = "master"
	}
	if c.DNSType == "" {
		c.DNSType = "4in1"
	}
	if c.AIMode == "" {
		c.AIMode = "daily_00"
	}
	if c.ExpiresAt == "" {
		c.ExpiresAt = "2099-12-31 23:59:59"
	}
	if existing, ok := s.data.Customers[c.CustomerID]; ok {
		c.CreatedAt = existing.CreatedAt
	} else {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if s.data.Customers == nil {
		s.data.Customers = map[string]ProvisionedCustomer{}
	}
	s.data.Customers[c.CustomerID] = c
	return c, s.saveLocked()
}

// BulkCustomerAction runs a batch mutation across selected customer IDs ("đa tác hàng loạt").
func (s *LocketSettingsStore) BulkCustomerAction(action string, ids []string, days int, delta int, dnsType string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.Customers == nil {
		return 0, nil
	}
	target := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			target[id] = true
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0
	for id, c := range s.data.Customers {
		if len(target) > 0 && !target[id] {
			continue
		}
		switch action {
		case "enable_dns":
			c.Active = true
		case "disable_dns":
			c.Active = false
		case "enable_ai":
			c.AIEnabled = true
		case "disable_ai":
			c.AIEnabled = false
		case "add_ai_quota":
			c.AILimit += delta
			if c.AILimit < 0 {
				c.AILimit = 0
			}
		case "set_ai_limit":
			if delta >= 0 {
				c.AILimit = delta
			}
		case "set_dns_type":
			if dnsType != "" {
				c.DNSType = dnsType
			}
		case "unlock_device":
			c.DeviceLocked = false
			c.DownloadLocked = false
		case "lock_download":
			c.DownloadLocked = true
		case "unlock_download":
			c.DownloadLocked = false
		case "extend_days":
			if days > 0 {
				base := time.Now().UTC()
				if parsed, err := time.Parse("2006-01-02 15:04:05", c.ExpiresAt); err == nil && parsed.After(base) && !strings.HasPrefix(c.ExpiresAt, "2099") {
					base = parsed
				}
				c.ExpiresAt = base.AddDate(0, 0, days).Format("2006-01-02 15:04:05")
			}
		case "delete":
			delete(s.data.Customers, id)
			affected++
			continue
		default:
			return 0, fmt.Errorf("unsupported customer bulk action: %s", action)
		}
		c.UpdatedAt = now
		s.data.Customers[id] = c
		affected++
	}
	return affected, s.saveLocked()
}

// ListPartnerKeys returns all issued downstream API keys.
func (s *LocketSettingsStore) ListPartnerKeys() []PartnerAPIKey {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]PartnerAPIKey, 0, len(s.data.PartnerKeys))
	for _, k := range s.data.PartnerKeys {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

// UpsertPartnerKey creates or updates a partner API key.
func (s *LocketSettingsStore) UpsertPartnerKey(k PartnerAPIKey) (PartnerAPIKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(k.KeyID) == "" {
		k.KeyID = "pk_" + randomHex(4)
	}
	if strings.TrimSpace(k.Token) == "" {
		k.Token = "kg_sec_" + randomHex(8)
	}
	if existing, ok := s.data.PartnerKeys[k.KeyID]; ok {
		k.CreatedAt = existing.CreatedAt
		if k.QuotaUsed == 0 {
			k.QuotaUsed = existing.QuotaUsed
		}
	} else {
		k.CreatedAt = now
	}
	k.UpdatedAt = now
	if s.data.PartnerKeys == nil {
		s.data.PartnerKeys = map[string]PartnerAPIKey{}
	}
	s.data.PartnerKeys[k.KeyID] = k
	return k, s.saveLocked()
}

// BulkPartnerKeyAction executes batch operations on partner keys.
func (s *LocketSettingsStore) BulkPartnerKeyAction(action string, ids []string, topup int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := map[string]bool{}
	for _, id := range ids {
		target[id] = true
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0
	for id, k := range s.data.PartnerKeys {
		if len(target) > 0 && !target[id] {
			continue
		}
		switch action {
		case "lock":
			k.Active = false
		case "unlock":
			k.Active = true
		case "topup":
			k.QuotaMax += topup
			if k.QuotaMax < 0 {
				k.QuotaMax = 0
			}
		case "delete":
			delete(s.data.PartnerKeys, id)
			affected++
			continue
		default:
			return 0, fmt.Errorf("unsupported partner key action: %s", action)
		}
		k.UpdatedAt = now
		s.data.PartnerKeys[id] = k
		affected++
	}
	return affected, s.saveLocked()
}

// ListCTV2Orders returns sorted CTV2 transfer orders.
func (s *LocketSettingsStore) ListCTV2Orders() []CTV2OrderRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]CTV2OrderRecord, 0, len(s.data.CTV2Orders))
	for _, o := range s.data.CTV2Orders {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

// UpsertCTV2Order creates or updates a CTV2 transfer order.
func (s *LocketSettingsStore) UpsertCTV2Order(o CTV2OrderRecord) (CTV2OrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(o.BillCode) == "" {
		o.BillCode = "TT" + strings.ToUpper(randomHex(3))
	}
	if o.Status == "" {
		o.Status = "pending"
	}
	if existing, ok := s.data.CTV2Orders[o.BillCode]; ok {
		o.CreatedAt = existing.CreatedAt
	} else {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	if s.data.CTV2Orders == nil {
		s.data.CTV2Orders = map[string]CTV2OrderRecord{}
	}
	s.data.CTV2Orders[o.BillCode] = o
	return o, s.saveLocked()
}

// BulkCTV2OrderAction approves, rejects, or deletes multiple CTV2 orders.
func (s *LocketSettingsStore) BulkCTV2OrderAction(action string, codes []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := map[string]bool{}
	for _, c := range codes {
		target[c] = true
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0
	for code, o := range s.data.CTV2Orders {
		if len(target) > 0 && !target[code] {
			continue
		}
		switch action {
		case "approve":
			o.Status = "paid"
		case "unpaid":
			o.Status = "unpaid"
		case "delete":
			delete(s.data.CTV2Orders, code)
			affected++
			continue
		default:
			return 0, fmt.Errorf("unsupported order action: %s", action)
		}
		o.UpdatedAt = now
		s.data.CTV2Orders[code] = o
		affected++
	}
	return affected, s.saveLocked()
}

// BulkTenantAction toggles active/suspended or quota across multiple CTV tenants.
func (s *LocketSettingsStore) BulkTenantAction(action string, ids []string, aiQuota int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := map[string]bool{}
	for _, id := range ids {
		target[id] = true
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0
	for id, t := range s.data.Tenants {
		if len(target) > 0 && !target[id] {
			continue
		}
		switch action {
		case "activate":
			t.Active = true
		case "suspend":
			t.Active = false
		case "set_quota":
			t.AIDailyQuota = aiQuota
		case "delete":
			delete(s.data.Tenants, id)
			affected++
			continue
		default:
			return 0, fmt.Errorf("unsupported tenant action: %s", action)
		}
		t.UpdatedAt = now
		s.data.Tenants[id] = t
		affected++
	}
	return affected, s.saveLocked()
}
