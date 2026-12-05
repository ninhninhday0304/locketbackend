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
	Enabled        bool   `json:"enabled"`
	TagPill        string `json:"tag_pill,omitempty"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	Subtitle       string `json:"subtitle,omitempty"`
	ButtonText     string `json:"button_text,omitempty"`
	BannerURL      string `json:"banner_url"`
	BadgeZoom      int    `json:"badge_zoom,omitempty"`
	BadgeRadius    int    `json:"badge_radius,omitempty"`
	BadgeOffsetX   int    `json:"badge_offset_x,omitempty"`
	BadgeOffsetY   int    `json:"badge_offset_y,omitempty"`
	TitleWidthCh   int    `json:"title_width_ch,omitempty"`
	BodyWidthCh    int    `json:"body_width_ch,omitempty"`
	AutoWrapIphone bool   `json:"auto_wrap_iphone,omitempty"`
}

// CKeyConfig stores Admin-managed api.xah.io (C-Key) credentials & AI quota policy.
type CKeyConfig struct {
	Enabled         bool   `json:"enabled"`
	APIKey          string `json:"api_key,omitempty"`
	Endpoint        string `json:"endpoint"`
	Model           string `json:"model"`
	ResetMode       string `json:"reset_mode"` // daily_00 | total
	DailyLimit      int    `json:"daily_limit"`
	TotalAIShots    int    `json:"total_ai_shots"`
	TodayAIShots    int    `json:"today_ai_shots"`
	LastCheckStatus string `json:"last_check_status,omitempty"`
	LastCheckAt     string `json:"last_check_at,omitempty"`
}

// WhiteLabelPaymentConfig holds CTV VietQR & PayOS payment settings.
type WhiteLabelPaymentConfig struct {
	PayOSClientID    string `json:"payos_client_id,omitempty"`
	PayOSAPIKey      string `json:"payos_api_key,omitempty"`
	PayOSChecksumKey string `json:"payos_checksum_key,omitempty"`
	BankCode         string `json:"bank_code,omitempty"`
	BankAccountNo    string `json:"bank_account_no,omitempty"`
	BankAccountName  string `json:"bank_account_name,omitempty"`
}

// ProvisionedCustomer represents a managed DNS / Locket Gold customer record.
type ProvisionedCustomer struct {
	CustomerID     string `json:"customer_id"`
	Username       string `json:"username"`
	UID            string `json:"uid"`
	TenantID       string `json:"tenant_id"`
	PlanName       string `json:"plan_name"`
	DNSType        string `json:"dns_type"` // 4in1 | locket_only | all_in
	Active         bool   `json:"active"`
	AIEnabled      bool   `json:"ai_enabled"`
	AIUsed         int    `json:"ai_used"`
	AILimit        int    `json:"ai_limit"` // 0 = unlimited
	AIMode         string `json:"ai_mode"`  // daily_00 | total
	DeviceLocked   bool   `json:"device_locked"`
	DownloadLocked bool   `json:"download_locked"`
	ExpiresAt      string `json:"expires_at"`
	DNSURL         string `json:"dns_url"`
	PriceVND       int64  `json:"price_vnd"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// PartnerAPIKey represents an issued downstream reseller API key & kick quota.
type PartnerAPIKey struct {
	KeyID     string `json:"key_id"`
	Partner   string `json:"partner"`
	Token     string `json:"token"`
	Active    bool   `json:"active"`
	QuotaMax  int    `json:"quota_max"`
	QuotaUsed int    `json:"quota_used"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CTV2OrderRecord represents a downstream CTV2 transfer order awaiting verification.
type CTV2OrderRecord struct {
	BillCode  string `json:"bill_code"`
	CTVName   string `json:"ctv_name"`
	Customer  string `json:"customer"`
	PlanName  string `json:"plan_name"`
	AmountVND int64  `json:"amount_vnd"`
	Status    string `json:"status"` // pending | paid | unpaid
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// GlobalLocketSettings holds all JayTeam-style Locket Feature Flags + VN App toggles (Web Mẹ).
type GlobalLocketSettings struct {
	GoldBadgeEnabled    bool                    `json:"gold_badge_enabled"`
	BadgeType           string                  `json:"badge_type"`
	BadgeLabel          string                  `json:"badge_label"`
	BadgeOwner          string                  `json:"badge_owner"`
	AICameraEnabled     bool                    `json:"ai_camera_enabled"`
	AIDailyQuota        int                     `json:"ai_daily_quota"`
	AIModel             string                  `json:"ai_model"`
	PhotoboothEnabled   bool                    `json:"photobooth_enabled"`
	Video60sEnabled     bool                    `json:"video_60s_enabled"`
	LongCaptionsEnabled bool                    `json:"long_captions_enabled"`
	UnlimitedFriends    bool                    `json:"unlimited_friends"`
	StreakRecovery      bool                    `json:"streak_recovery"`
	RemoveAds           bool                    `json:"remove_ads"`
	DazzCamEnabled      bool                    `json:"dazz_cam_enabled"`
	RVMapEnabled        bool                    `json:"rv_map_enabled"`
	TagMentionEnabled   bool                    `json:"tag_mention_enabled"`
	CustomWidgetFrames  bool                    `json:"custom_widget_frames"`
	WidgetFrameEnabled  bool                    `json:"widget_frame_enabled"`
	WidgetFrameID       string                  `json:"widget_frame_id"`
	WidgetFrameSize     int                     `json:"widget_frame_size"`
	QuickCaption        QuickCaptionConfig      `json:"quick_caption"`
	PopupWelcome        PopupWelcomeConfig      `json:"popup_welcome"`
	CKey                CKeyConfig              `json:"ckey_config"`
	PaymentConfig       WhiteLabelPaymentConfig `json:"payment_config"`
	GateMode            string                  `json:"gate_mode,omitempty"`    // open | welcome_only | whitelist_only | maintenance
	GateMessage         string                  `json:"gate_message,omitempty"` // notice when gated
	DisabledAIPrompts   map[string]bool         `json:"disabled_ai_prompts,omitempty"`
	EnabledVNApps       map[string]bool         `json:"enabled_vn_apps"`
	UpdatedAt           string                  `json:"updated_at"`
}

// CTVTenantConfig represents a child reseller site (Web Con / CTV) overriding branding & Locket flags.
type CTVTenantConfig struct {
	TenantID          string `json:"tenant_id"`
	Name              string `json:"name"`
	Domain            string `json:"domain"`
	APIKey            string `json:"api_key"`
	Active            bool   `json:"active"`
	MaxUsers          int    `json:"max_users"`
	BadgeLabel        string `json:"badge_label"`
	BadgeOwner        string `json:"badge_owner"`
	WidgetFrameID     string `json:"widget_frame_id"`
	PopupTitle        string `json:"popup_title"`
	PopupBody         string `json:"popup_body"`
	PopupBannerURL    string `json:"popup_banner_url"`
	QuickCaptionText  string `json:"quick_caption_text"`
	AICameraEnabled   *bool  `json:"ai_camera_enabled,omitempty"`
	DazzCamEnabled    *bool  `json:"dazz_cam_enabled,omitempty"`
	RVMapEnabled      *bool  `json:"rv_map_enabled,omitempty"`
	TagMentionEnabled *bool  `json:"tag_mention_enabled,omitempty"`
	AIDailyQuota      int    `json:"ai_daily_quota"`
	CKeyEnabled       *bool  `json:"ckey_enabled,omitempty"`
	CKeyAPIKey        string `json:"ckey_api_key,omitempty"`
	CKeyResetMode     string `json:"ckey_reset_mode,omitempty"` // daily_00 | total
	CKeyTotalShots    int    `json:"ckey_total_shots"`
	CKeyTodayShots    int    `json:"ckey_today_shots"`
	GateMode          string `json:"gate_mode,omitempty"`
	UpdatedAt         string `json:"updated_at"`
}

// SettingsPayload is persisted atomically on disk for Web Mẹ & Web Con management.
type SettingsPayload struct {
	Global        GlobalLocketSettings           `json:"global"`
	Tenants       map[string]CTVTenantConfig     `json:"tenants"`
	Customers     map[string]ProvisionedCustomer `json:"customers"`
	PartnerKeys   map[string]PartnerAPIKey       `json:"partner_keys"`
	CTV2Orders    map[string]CTV2OrderRecord     `json:"ctv2_orders"`
	UserGates     map[string]UserGateRule        `json:"user_gates"`
	TopupPackages []CreditPackage                `json:"topup_packages"`
	TopupOrders   map[string]TopupOrderRecord    `json:"topup_orders"`
	LastResetDate string                         `json:"last_reset_date,omitempty"`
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
				Enabled:        true,
				Title:          "LocketVPS Gold 💛",
				Body:           "Kích hoạt Locket Gold, AI Filter, Photobooth, Khung Widget 2048px & App VIP thành công.",
				BannerURL:      "https://raw.githubusercontent.com/ninhninhday0304/locketbackend/main/assets/welcome_banner_wide.jpg",
				TagPill:        "LOCKET VIP SHOP",
				Subtitle:       "Cấu hình đã sẵn sàng",
				ButtonText:     "Xong",
				BadgeZoom:      100,
				TitleWidthCh:   18,
				BodyWidthCh:    25,
				AutoWrapIphone: true,
			},
			CKey: CKeyConfig{
				Enabled:    true,
				Endpoint:   "https://api.xah.io/v1/images/generations",
				Model:      "wowztools/Nano-Banana-2",
				ResetMode:  "daily_00",
				DailyLimit: 0,
			},
			DisabledAIPrompts: map[string]bool{},
			EnabledVNApps: map[string]bool{
				"wink":         true,
				"b612":         true,
				"meitu":        true,
				"beautyplus":   true,
				"snow":         true,
				"picsart":      true,
				"lightroom":    true,
				"soundcloud":   true,
				"duolingo":     true,
				"truecaller":   true,
				"camscanner":   true,
				"alightmotion": true,
				"kinemaster":   true,
			},
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		},
		Tenants:       map[string]CTVTenantConfig{},
		Customers:     map[string]ProvisionedCustomer{},
		PartnerKeys:   map[string]PartnerAPIKey{},
		CTV2Orders:    map[string]CTV2OrderRecord{},
		UserGates:     map[string]UserGateRule{},
		TopupPackages: DefaultCreditPackages(),
		TopupOrders:   map[string]TopupOrderRecord{},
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
		// Older settings files can omit these switches. JSON still overrides
		// the defaults when an administrator has explicitly switched one off.
		defaults := store.data.Global
		parsed := SettingsPayload{Global: GlobalLocketSettings{
			AICameraEnabled:   defaults.AICameraEnabled,
			DazzCamEnabled:    defaults.DazzCamEnabled,
			RVMapEnabled:      defaults.RVMapEnabled,
			TagMentionEnabled: defaults.TagMentionEnabled,
		}}
		if json.Unmarshal(raw, &parsed) == nil {
			if parsed.Tenants == nil {
				parsed.Tenants = map[string]CTVTenantConfig{}
			}
			if parsed.Customers == nil {
				parsed.Customers = map[string]ProvisionedCustomer{}
			}
			if parsed.PartnerKeys == nil {
				parsed.PartnerKeys = map[string]PartnerAPIKey{}
			}
			if parsed.CTV2Orders == nil {
				parsed.CTV2Orders = map[string]CTV2OrderRecord{}
			}
			if parsed.UserGates == nil {
				parsed.UserGates = map[string]UserGateRule{}
			}
			if parsed.TopupOrders == nil {
				parsed.TopupOrders = map[string]TopupOrderRecord{}
			}
			if len(parsed.TopupPackages) == 0 {
				parsed.TopupPackages = DefaultCreditPackages()
			}
			if parsed.Global.DisabledAIPrompts == nil {
				parsed.Global.DisabledAIPrompts = map[string]bool{}
			}
			if parsed.Global.EnabledVNApps == nil {
				parsed.Global.EnabledVNApps = defaults.EnabledVNApps
			} else {
				for k, v := range defaults.EnabledVNApps {
					if _, exists := parsed.Global.EnabledVNApps[k]; !exists {
						parsed.Global.EnabledVNApps[k] = v
					}
				}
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
	disabledPrompts := make(map[string]bool, len(s.data.Global.DisabledAIPrompts))
	for k, v := range s.data.Global.DisabledAIPrompts {
		disabledPrompts[k] = v
	}
	out.Global.DisabledAIPrompts = disabledPrompts
	tenants := make(map[string]CTVTenantConfig, len(s.data.Tenants))
	for k, v := range s.data.Tenants {
		tenants[k] = v
	}
	out.Tenants = tenants
	custs := make(map[string]ProvisionedCustomer, len(s.data.Customers))
	for k, v := range s.data.Customers {
		custs[k] = v
	}
	out.Customers = custs
	pkeys := make(map[string]PartnerAPIKey, len(s.data.PartnerKeys))
	for k, v := range s.data.PartnerKeys {
		pkeys[k] = v
	}
	out.PartnerKeys = pkeys
	orders := make(map[string]CTV2OrderRecord, len(s.data.CTV2Orders))
	for k, v := range s.data.CTV2Orders {
		orders[k] = v
	}
	out.CTV2Orders = orders
	gates := make(map[string]UserGateRule, len(s.data.UserGates))
	for k, v := range s.data.UserGates {
		gates[k] = v
	}
	out.UserGates = gates
	topupOrders := make(map[string]TopupOrderRecord, len(s.data.TopupOrders))
	for k, v := range s.data.TopupOrders {
		topupOrders[k] = v
	}
	out.TopupOrders = topupOrders
	pkgs := make([]CreditPackage, len(s.data.TopupPackages))
	copy(pkgs, s.data.TopupPackages)
	out.TopupPackages = pkgs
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
	if g.DisabledAIPrompts == nil {
		g.DisabledAIPrompts = s.data.Global.DisabledAIPrompts
	}
	// Preserve stored CKey API key when payload sends empty or masked placeholder.
	if strings.TrimSpace(g.CKey.APIKey) == "" || strings.Contains(g.CKey.APIKey, "•") {
		g.CKey.APIKey = s.data.Global.CKey.APIKey
	}
	if g.CKey.Endpoint == "" {
		g.CKey.Endpoint = s.data.Global.CKey.Endpoint
	}
	if g.CKey.Model == "" {
		g.CKey.Model = s.data.Global.CKey.Model
	}
	if g.CKey.ResetMode == "" {
		g.CKey.ResetMode = s.data.Global.CKey.ResetMode
	}
	if g.CKey.TotalAIShots == 0 && s.data.Global.CKey.TotalAIShots > 0 {
		g.CKey.TotalAIShots = s.data.Global.CKey.TotalAIShots
	}
	if g.CKey.TodayAIShots == 0 && s.data.Global.CKey.TodayAIShots > 0 {
		g.CKey.TodayAIShots = s.data.Global.CKey.TodayAIShots
	}
	g.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data.Global = g
	return s.saveLocked()
}

// UpsertTenant creates or updates a Web Con (CTV) tenant override while preserving secrets and counters.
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
	if prev, ok := s.data.Tenants[t.TenantID]; ok {
		if strings.TrimSpace(t.CKeyAPIKey) == "" || strings.Contains(t.CKeyAPIKey, "•") {
			t.CKeyAPIKey = prev.CKeyAPIKey
		}
		if t.CKeyTotalShots == 0 && prev.CKeyTotalShots > 0 {
			t.CKeyTotalShots = prev.CKeyTotalShots
		}
		if t.CKeyTodayShots == 0 && prev.CKeyTodayShots > 0 {
			t.CKeyTodayShots = prev.CKeyTodayShots
		}
		if t.CKeyResetMode == "" {
			t.CKeyResetMode = prev.CKeyResetMode
		}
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
			if t.GateMode != "" {
				g.GateMode = t.GateMode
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
