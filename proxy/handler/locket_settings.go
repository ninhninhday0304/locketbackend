package handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// QuickCaptionConfig mirrors JayTeam's pre-configured widget caption overlay.
type QuickCaptionConfig struct {
	Enabled   bool     `json:"enabled"`
	Text      string   `json:"text"`
	TextColor string   `json:"text_color"`
	Colors    []string `json:"colors"`
	Icon      string   `json:"icon"`
}

// PopupWelcomeConfig controls the first-open Locket Gold welcome popup.
type PopupWelcomeConfig struct {
	Enabled   bool   `json:"enabled"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	BannerURL string `json:"banner_url"`
}

// GlobalLocketSettings holds all JayTeam-style Locket Feature Flags + VN App toggles (Web Mẹ).
type GlobalLocketSettings struct {
	GoldBadgeEnabled    bool               `json:"gold_badge_enabled"`
	BadgeType           string             `json:"badge_type"`
	BadgeLabel          string             `json:"badge_label"`
	BadgeOwner          string             `json:"badge_owner"`
	AICameraEnabled     bool               `json:"ai_camera_enabled"`
	AIDailyQuota        int                `json:"ai_daily_quota"`
	AIModel             string             `json:"ai_model"`
	PhotoboothEnabled   bool               `json:"photobooth_enabled"`
	Video60sEnabled     bool               `json:"video_60s_enabled"`
	LongCaptionsEnabled bool               `json:"long_captions_enabled"`
	UnlimitedFriends    bool               `json:"unlimited_friends"`
	StreakRecovery      bool               `json:"streak_recovery"`
	RemoveAds           bool               `json:"remove_ads"`
	DazzCamEnabled      bool               `json:"dazz_cam_enabled"`
	RVMapEnabled        bool               `json:"rv_map_enabled"`
	TagMentionEnabled   bool               `json:"tag_mention_enabled"`
	CustomWidgetFrames  bool               `json:"custom_widget_frames"`
	WidgetFrameEnabled  bool               `json:"widget_frame_enabled"`
	WidgetFrameID       string             `json:"widget_frame_id"`
	WidgetFrameSize     int                `json:"widget_frame_size"`
	QuickCaption        QuickCaptionConfig `json:"quick_caption"`
	PopupWelcome        PopupWelcomeConfig `json:"popup_welcome"`
	EnabledVNApps       map[string]bool    `json:"enabled_vn_apps"`
	UpdatedAt           string             `json:"updated_at"`
}

// CTVTenantConfig represents a child reseller site (Web Con / CTV) overriding branding & Locket flags.
type CTVTenantConfig struct {
	TenantID         string `json:"tenant_id"`
	Name             string `json:"name"`
	Domain           string `json:"domain"`
	APIKey           string `json:"api_key"`
	Active           bool   `json:"active"`
	MaxUsers         int    `json:"max_users"`
	BadgeLabel       string `json:"badge_label"`
	BadgeOwner       string `json:"badge_owner"`
	WidgetFrameID    string `json:"widget_frame_id"`
	PopupTitle       string `json:"popup_title"`
	PopupBody        string `json:"popup_body"`
	PopupBannerURL   string `json:"popup_banner_url"`
	QuickCaptionText string `json:"quick_caption_text"`
	AICameraEnabled  *bool  `json:"ai_camera_enabled,omitempty"`
	DazzCamEnabled   *bool  `json:"dazz_cam_enabled,omitempty"`
	RVMapEnabled     *bool  `json:"rv_map_enabled,omitempty"`
	TagMentionEnabled *bool `json:"tag_mention_enabled,omitempty"`
	AIDailyQuota     int    `json:"ai_daily_quota"`
	UpdatedAt        string `json:"updated_at"`
}

// SettingsPayload is persisted atomically on disk for Web Mẹ & Web Con management.
type SettingsPayload struct {
	Global  GlobalLocketSettings       `json:"global"`
	Tenants map[string]CTVTenantConfig `json:"tenants"`
}

// LocketSettingsStore manages thread-safe runtime Locket settings and CTV tenants.
type LocketSettingsStore struct {
	mu       sync.RWMutex
	filePath string
	data     SettingsPayload
}

// DefaultLocketSettings returns production-ready JayTeam-equivalent defaults.
func DefaultLocketSettings() SettingsPayload {
	return SettingsPayload{
		Global: GlobalLocketSettings{
			GoldBadgeEnabled:    true,
			BadgeType:           "locket_gold",
			BadgeLabel:          "LocketVPS Gold",
			BadgeOwner:          "LocketVPS",
			AICameraEnabled:     true,
			AIDailyQuota:        25,
			AIModel:             "Nano-Banana-2",
			PhotoboothEnabled:   true,
			Video60sEnabled:     true,
			LongCaptionsEnabled: true,
			UnlimitedFriends:    true,
			StreakRecovery:      true,
			RemoveAds:           true,
			DazzCamEnabled:      true,
			RVMapEnabled:        true,
			TagMentionEnabled:   true,
			CustomWidgetFrames:  true,
			WidgetFrameEnabled:  true,
			WidgetFrameID:       "daily",
			WidgetFrameSize:     2048,
			QuickCaption: QuickCaptionConfig{
				Enabled:   false,
				Text:      "Locket Gold ✨",
				TextColor: "#FFFFFF",
				Colors:    []string{"#00000080", "#1E293B80"},
				Icon:      "✨",
			},
			PopupWelcome: PopupWelcomeConfig{
				Enabled:   true,
				Title:     "LocketVPS Gold 💛",
				Body:      "Kích hoạt Locket Gold, AI Filter, Photobooth, Khung Widget 2048px & App VIP thành công.",
				BannerURL: "https://raw.githubusercontent.com/nhb-1201/public_b1s_locket/main/assets/welcome_banner_wide.jpg",
			},
			EnabledVNApps: map[string]bool{
				"wink":         true,
				"b612":         true,
				"meitu":        true,
				"beautyplus":   true,
				"snow":         true,
				"picsart":      true,
				"lightroom":    true,
				"soundcloud":   true,
				"truecaller":   true,
				"camscanner":   true,
				"alightmotion": true,
				"kinemaster":   true,
			},
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		},
		Tenants: map[string]CTVTenantConfig{},
	}
}

// NewLocketSettingsStore loads settings from disk or initializes defaults.
func NewLocketSettingsStore(filePath string) *LocketSettingsStore {
	if strings.TrimSpace(filePath) == "" {
		filePath = "data/locket_settings.json"
	}
	store := &LocketSettingsStore{
		filePath: filePath,
		data:     DefaultLocketSettings(),
	}
	if raw, err := os.ReadFile(filePath); err == nil && len(raw) > 0 {
		var parsed SettingsPayload
		if json.Unmarshal(raw, &parsed) == nil {
			if parsed.Tenants == nil {
				parsed.Tenants = map[string]CTVTenantConfig{}
			}
			if parsed.Global.EnabledVNApps == nil {
				parsed.Global.EnabledVNApps = DefaultLocketSettings().Global.EnabledVNApps
			}
			store.data = parsed
		}
	}
	return store
}

// Snapshot returns a copy of all global + CTV tenant settings.
func (s *LocketSettingsStore) Snapshot() SettingsPayload {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.data
	apps := make(map[string]bool, len(s.data.Global.EnabledVNApps))
	for k, v := range s.data.Global.EnabledVNApps {
		apps[k] = v
	}
	out.Global.EnabledVNApps = apps
	tenants := make(map[string]CTVTenantConfig, len(s.data.Tenants))
	for k, v := range s.data.Tenants {
		tenants[k] = v
	}
	out.Tenants = tenants
	return out
}

// UpdateGlobal replaces global settings and persists atomically.
func (s *LocketSettingsStore) UpdateGlobal(g GlobalLocketSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g.WidgetFrameSize <= 0 {
		g.WidgetFrameSize = 2048
	}
	if g.EnabledVNApps == nil {
		g.EnabledVNApps = s.data.Global.EnabledVNApps
	}
	g.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data.Global = g
	return s.saveLocked()
}

// UpsertTenant creates or updates a Web Con (CTV) tenant override.
func (s *LocketSettingsStore) UpsertTenant(t CTVTenantConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.TenantID = strings.TrimSpace(t.TenantID)
	if t.TenantID == "" {
		t.TenantID = "ctv_" + time.Now().Format("20060102150405")
	}
	t.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if s.data.Tenants == nil {
		s.data.Tenants = map[string]CTVTenantConfig{}
	}
	s.data.Tenants[t.TenantID] = t
	return s.saveLocked()
}

// DeleteTenant removes a Web Con (CTV) tenant by ID.
func (s *LocketSettingsStore) DeleteTenant(tenantID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data.Tenants, tenantID)
	return s.saveLocked()
}

// EffectiveForHost resolves Web Mẹ global defaults merged with a matching Web Con (CTV) tenant by domain or tenant ID.
func (s *LocketSettingsStore) EffectiveForHost(tenantOrDomain string) GlobalLocketSettings {
	snap := s.Snapshot()
	g := snap.Global
	key := strings.ToLower(strings.TrimSpace(tenantOrDomain))
	if key == "" {
		return g
	}
	for _, t := range snap.Tenants {
		if !t.Active {
			continue
		}
		if strings.EqualFold(t.TenantID, key) || (t.Domain != "" && strings.EqualFold(t.Domain, key)) {
			if t.BadgeLabel != "" {
				g.BadgeLabel = t.BadgeLabel
			}
			if t.BadgeOwner != "" {
				g.BadgeOwner = t.BadgeOwner
			}
			if t.WidgetFrameID != "" {
				g.WidgetFrameID = t.WidgetFrameID
			}
			if t.PopupTitle != "" {
				g.PopupWelcome.Title = t.PopupTitle
			}
			if t.PopupBody != "" {
				g.PopupWelcome.Body = t.PopupBody
			}
			if t.PopupBannerURL != "" {
				g.PopupWelcome.BannerURL = t.PopupBannerURL
			}
			if t.QuickCaptionText != "" {
				g.QuickCaption.Text = t.QuickCaptionText
				g.QuickCaption.Enabled = true
			}
			if t.AICameraEnabled != nil {
				g.AICameraEnabled = *t.AICameraEnabled
			}
			if t.DazzCamEnabled != nil {
				g.DazzCamEnabled = *t.DazzCamEnabled
			}
			if t.RVMapEnabled != nil {
				g.RVMapEnabled = *t.RVMapEnabled
			}
			if t.TagMentionEnabled != nil {
				g.TagMentionEnabled = *t.TagMentionEnabled
			}
			if t.AIDailyQuota > 0 {
				g.AIDailyQuota = t.AIDailyQuota
			}
			break
		}
	}
	return g
}

func (s *LocketSettingsStore) saveLocked() error {
	dir := filepath.Dir(s.filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

// FeatureFlagsView exposes the 3 independent beta feature toggles (Dazz Cam, RV Map, Tag Mention).
type FeatureFlagsView struct {
	DazzCam    bool   `json:"dazz_cam"`
	RVMap      bool   `json:"rv_map"`
	TagMention bool   `json:"tag_mention"`
	UpdatedAt  string `json:"updated_at"`
}

// GetFeatures returns the current 3 beta feature switches (or tenant-merged if tenant provided).
func (s *LocketSettingsStore) GetFeatures(tenant string) FeatureFlagsView {
	eff := s.EffectiveForHost(tenant)
	return FeatureFlagsView{
		DazzCam:    eff.DazzCamEnabled,
		RVMap:      eff.RVMapEnabled,
		TagMention: eff.TagMentionEnabled,
		UpdatedAt:  eff.UpdatedAt,
	}
}

// SetFeatures updates only the 3 beta feature switches atomically.
func (s *LocketSettingsStore) SetFeatures(dazz, rvMap, tagMention bool) (FeatureFlagsView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Global.DazzCamEnabled = dazz
	s.data.Global.RVMapEnabled = rvMap
	s.data.Global.TagMentionEnabled = tagMention
	s.data.Global.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	err := s.saveLocked()
	return FeatureFlagsView{
		DazzCam:    s.data.Global.DazzCamEnabled,
		RVMap:      s.data.Global.RVMapEnabled,
		TagMention: s.data.Global.TagMentionEnabled,
		UpdatedAt:  s.data.Global.UpdatedAt,
	}, err
}
