package handler

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// UserGateRule controls per-user Locket Gold access & JayTeam-style Welcome/Gate overrides (`setgate`).
type UserGateRule struct {
	UserKey           string `json:"user_key"` // UID, @username, or * for default
	TenantID          string `json:"tenant_id"`
	Mode              string `json:"mode"` // allow | welcome_only | block_ai | blocked
	CustomBadgeLabel  string `json:"custom_badge_label,omitempty"`
	WelcomeEnabled    *bool  `json:"welcome_enabled,omitempty"`
	WelcomeTagPill    string `json:"welcome_tag_pill,omitempty"`
	WelcomeTitle      string `json:"welcome_title,omitempty"`
	WelcomeSubtitle   string `json:"welcome_subtitle,omitempty"`
	WelcomeBody       string `json:"welcome_body,omitempty"`
	WelcomeButtonText string `json:"welcome_button_text,omitempty"`
	WelcomeBannerURL  string `json:"welcome_banner_url,omitempty"`
	Note              string `json:"note,omitempty"`
	UpdatedAt         string `json:"updated_at"`
}

// GateDecision is the resolved enforcement decision for an incoming Locket user + tenant.
type GateDecision struct {
	UserKey          string
	Mode             string
	AllowedGold      bool
	AllowedAI        bool
	GateBlocked      bool
	GateMessage      string
	CustomBadgeLabel string
	Popup            *PopupWelcomeConfig
}

func normalizeUserGateKey(k string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(k, "@")))
}

// ListUserGates returns sorted setgate rules, optionally filtered by tenantID.
func (s *LocketSettingsStore) ListUserGates(tenantID string) []UserGateRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tid := strings.TrimSpace(tenantID)
	out := make([]UserGateRule, 0, len(s.data.UserGates))
	for _, r := range s.data.UserGates {
		if tid != "" && !strings.EqualFold(r.TenantID, tid) {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

// UpsertUserGate creates or updates a JayTeam-style setgate / welcome rule for a user.
func (s *LocketSettingsStore) UpsertUserGate(rule UserGateRule) (UserGateRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := normalizeUserGateKey(rule.UserKey)
	if key == "" {
		return UserGateRule{}, fmt.Errorf("user_key (UID hoặc username) không được để trống")
	}
	rule.UserKey = key
	if strings.TrimSpace(rule.TenantID) == "" {
		rule.TenantID = "master"
	}
	switch rule.Mode {
	case "allow", "welcome_only", "block_ai", "blocked":
	default:
		rule.Mode = "allow"
	}
	rule.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if s.data.UserGates == nil {
		s.data.UserGates = map[string]UserGateRule{}
	}
	s.data.UserGates[key] = rule
	return rule, s.saveLocked()
}

// DeleteUserGate removes a user gate rule.
func (s *LocketSettingsStore) DeleteUserGate(userKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data.UserGates, normalizeUserGateKey(userKey))
	return s.saveLocked()
}

// BulkUserGateAction applies batch setgate changes across multiple user keys.
func (s *LocketSettingsStore) BulkUserGateAction(action string, keys []string, tenantFilter string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.UserGates == nil {
		return 0, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0
	for _, rawKey := range keys {
		k := normalizeUserGateKey(rawKey)
		if k == "" {
			continue
		}
		rule, ok := s.data.UserGates[k]
		if !ok {
			if action == "delete" {
				continue
			}
			tid := tenantFilter
			if tid == "" {
				tid = "master"
			}
			rule = UserGateRule{UserKey: k, TenantID: tid}
		} else if tenantFilter != "" && !strings.EqualFold(rule.TenantID, tenantFilter) {
			continue
		}

		switch action {
		case "allow", "welcome_only", "block_ai", "blocked":
			rule.Mode = action
			rule.UpdatedAt = now
			s.data.UserGates[k] = rule
			affected++
		case "delete":
			delete(s.data.UserGates, k)
			affected++
		default:
			return 0, fmt.Errorf("unsupported setgate action: %s", action)
		}
	}
	return affected, s.saveLocked()
}

// SetGlobalGate updates global gate_mode & gate_message atomically.
func (s *LocketSettingsStore) SetGlobalGate(mode, msg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch mode {
	case "open", "welcome_only", "whitelist_only", "maintenance":
		s.data.Global.GateMode = mode
	case "":
	default:
		return fmt.Errorf("invalid global gate_mode: %s", mode)
	}
	if msg != "" {
		s.data.Global.GateMessage = msg
	}
	s.data.Global.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return s.saveLocked()
}

// ResolveUserGate computes effective JayTeam access, AI allowance, and custom Welcome popup for user+tenant.
func (s *LocketSettingsStore) ResolveUserGate(userHint, tenantID string) GateDecision {
	eff := s.EffectiveForHost(tenantID)
	s.mu.RLock()
	defer s.mu.RUnlock()

	dec := GateDecision{
		UserKey:     normalizeUserGateKey(userHint),
		Mode:        eff.GateMode,
		AllowedGold: true,
		AllowedAI:   eff.AICameraEnabled,
	}
	if dec.Mode == "" {
		dec.Mode = "open"
	}

	// Global gate enforcement
	switch dec.Mode {
	case "maintenance":
		dec.AllowedGold = false
		dec.AllowedAI = false
		dec.GateBlocked = true
		dec.GateMessage = eff.GateMessage
		if dec.GateMessage == "" {
			dec.GateMessage = "Hệ thống đang bảo trì, vui lòng quay lại sau."
		}
	case "whitelist_only":
		_, hasCust := s.findCustomerLocked(userHint)
		rule, hasRule := s.data.UserGates[dec.UserKey]
		if !hasCust && (!hasRule || rule.Mode == "blocked") {
			dec.AllowedGold = false
			dec.AllowedAI = false
			dec.GateBlocked = true
			dec.GateMessage = eff.GateMessage
			if dec.GateMessage == "" {
				dec.GateMessage = "Tài khoản chưa được kích hoạt trên hệ thống."
			}
		}
	}

	// Per-user setgate rule overrides global gate cleanly
	if dec.UserKey != "" {
		if rule, ok := s.data.UserGates[dec.UserKey]; ok {
			dec.Mode = rule.Mode
			switch rule.Mode {
			case "blocked":
				dec.AllowedGold = false
				dec.AllowedAI = false
				dec.GateBlocked = true
				dec.GateMessage = rule.Note
				if dec.GateMessage == "" {
					dec.GateMessage = "Quyền truy cập Locket Gold của tài khoản này đã bị tạm khóa."
				}
			case "block_ai":
				dec.AllowedGold = true
				dec.AllowedAI = false
				dec.GateBlocked = false
			case "welcome_only":
				dec.AllowedGold = true
				dec.AllowedAI = eff.AICameraEnabled
				dec.GateBlocked = false
			case "allow":
				dec.AllowedGold = true
				dec.AllowedAI = eff.AICameraEnabled
				dec.GateBlocked = false
			}
			if rule.CustomBadgeLabel != "" {
				dec.CustomBadgeLabel = rule.CustomBadgeLabel
			}

			// Build custom per-user Welcome popup override if configured
			if rule.WelcomeEnabled != nil || rule.WelcomeTitle != "" || rule.WelcomeBody != "" || rule.WelcomeBannerURL != "" {
				pw := eff.PopupWelcome
				if rule.WelcomeEnabled != nil {
					pw.Enabled = *rule.WelcomeEnabled
				} else {
					pw.Enabled = true
				}
				if rule.WelcomeTagPill != "" {
					pw.TagPill = rule.WelcomeTagPill
				}
				if rule.WelcomeSubtitle != "" {
					pw.Subtitle = rule.WelcomeSubtitle
				}
				if rule.WelcomeTitle != "" {
					pw.Title = rule.WelcomeTitle
				}
				if rule.WelcomeBody != "" {
					pw.Body = rule.WelcomeBody
				}
				if rule.WelcomeButtonText != "" {
					pw.ButtonText = rule.WelcomeButtonText
				}
				if rule.WelcomeBannerURL != "" {
					pw.BannerURL = rule.WelcomeBannerURL
				}
				dec.Popup = &pw
			}
		}
	}

	if dec.GateBlocked && dec.Popup == nil {
		dec.Popup = &PopupWelcomeConfig{
			Enabled:    true,
			TagPill:    "THÔNG BÁO HỆ THỐNG",
			Subtitle:   "Yêu cầu kích hoạt",
			Title:      "Tài khoản chưa kích hoạt Locket Gold",
			Body:       dec.GateMessage,
			ButtonText: "Đóng",
			BannerURL:  eff.PopupWelcome.BannerURL,
		}
	}
	return dec
}
