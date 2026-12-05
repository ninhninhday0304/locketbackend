package handler

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CustomCaptionItem represents a user-authored static or GIF/animated caption.
type CustomCaptionItem struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	TextColor string   `json:"text_color"`
	BgColors  []string `json:"bg_colors"`
	Icon      string   `json:"icon"`
	IconType  string   `json:"icon_type"` // emoji | sf_symbol | image
	AnimURL   string   `json:"anim_url,omitempty"`
}

// CustomCaptionFolder groups custom user captions cleanly inside Locket's caption picker.
type CustomCaptionFolder struct {
	ID    string              `json:"id"`
	Name  string              `json:"name"`
	Items []CustomCaptionItem `json:"items"`
}

// CustomPhotoboothFilter represents a user-uploaded PNG frame synced to /getFilters & camera_filter_config.
type CustomPhotoboothFilter struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Folder   string `json:"folder,omitempty"`
	ImageURL string `json:"image_url"`
}

// CustomPhotoboothFolder groups saved/uploaded photobooth filter IDs by folder name.
type CustomPhotoboothFolder struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	FilterIDs []string `json:"filter_ids"`
}

// UIFeatureToggles holds all 15 individual Locket iOS UI feature switches (matching heylocket.xyz /tuy-chinh?tab=locket-ui).
type UIFeatureToggles struct {
	CamV2           bool `json:"cam_v2"`
	TabBar          bool `json:"tab_bar"`
	NavHeader       bool `json:"nav_header"`
	V2Refresh       bool `json:"v2_refresh"`
	ProfileV2       bool `json:"profile_v2"`
	SendToSelf      bool `json:"send_to_self"`
	PrivateGroups   bool `json:"private_groups"`
	ActivityViews   bool `json:"activity_views"`
	JournalCal      bool `json:"journal_cal"`
	LivePhotos      bool `json:"live_photos"`
	ChatPhotoReply  bool `json:"chat_photo_reply"`
	OverlaysRVTag   bool `json:"overlays_rv_tag"`
	RewindV2        bool `json:"rewind_v2"`
	RollcallProfile bool `json:"rollcall_profile"`
	BetaFeatures    bool `json:"beta_features"`
}

// ActiveSessionEntry tracks an observed active client IP session for a profile.
type ActiveSessionEntry struct {
	IP          string `json:"ip"`
	LastSeen    string `json:"last_seen"`
	TokenPrefix string `json:"token_prefix,omitempty"`
	UserAgent   string `json:"user_agent,omitempty"`
}

// UserCustomProfile persists per-username customization: DoH token, widget frame, captions, photobooth frames, and 15 iOS UI toggles.
type UserCustomProfile struct {
	Username            string                   `json:"username"`
	UID                 string                   `json:"uid,omitempty"`
	DisplayName         string                   `json:"display_name,omitempty"`
	AvatarURL           string                   `json:"avatar_url,omitempty"`
	OwnerZicUserID      string                   `json:"owner_zic_user_id,omitempty"`
	AuthTokens          []string                 `json:"auth_tokens,omitempty"`
	Paused              bool                     `json:"paused,omitempty"`
	PausedPackages      []string                 `json:"paused_packages,omitempty"`
	RequireTokenRebind  bool                     `json:"require_token_rebind,omitempty"`
	CustomBadgeLabel    string                   `json:"custom_badge_label,omitempty"`
	DisabledFeatures    []string                 `json:"disabled_features,omitempty"`
	DisabledApps        []string                 `json:"disabled_apps,omitempty"`
	Welcome             *PopupWelcomeConfig      `json:"welcome,omitempty"`
	SelectedLogoID      string                   `json:"selected_logo_id,omitempty"`
	SelectedThemeID     string                   `json:"selected_theme_id,omitempty"`
	DoHToken            string                   `json:"doh_token"`
	LastIP              string                   `json:"last_ip,omitempty"`
	DNSMode             string                   `json:"dns_mode,omitempty"` // full | clean
	UIPreset            string                   `json:"ui_preset"`          // full | compact | classic | custom
	UIFlags             UIFeatureToggles         `json:"ui_flags"`
	WidgetFrameID       string                   `json:"widget_frame_id,omitempty"`
	CustomWidgetURL     string                   `json:"custom_widget_url,omitempty"`
	CaptionFolders      []CustomCaptionFolder    `json:"caption_folders,omitempty"`
	CustomFilters       []CustomPhotoboothFilter `json:"custom_filters,omitempty"`
	PhotoboothFolders   []CustomPhotoboothFolder `json:"photobooth_folders,omitempty"`
	UpdatedAt           string                   `json:"updated_at"`
	RequestIPAuthorized bool                     `json:"-"`
}

type userProfilesFile struct {
	Profiles      map[string]UserCustomProfile `json:"profiles"`
	RevokedTokens []string                     `json:"revoked_tokens,omitempty"`
}

// UserProfileStore manages per-username custom profiles and DoH-token / IP lookups.
type UserProfileStore struct {
	mu            sync.RWMutex
	filePath      string
	salt          string
	profiles      map[string]UserCustomProfile
	byToken       map[string]string
	byUID         map[string]string
	byIP          map[string]string
	revokedTokens map[string]bool
	activeIPs     map[string]map[string]ActiveSessionEntry
}

var nonSlugRe = regexp.MustCompile(`[^a-z0-9._-]+`)

// NormalizeLocketUsername extracts a clean handle from "@user", "user", or "https://locket.com/user?..." links.
func NormalizeLocketUsername(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimRight(s, "/")
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimPrefix(s, "@")
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugRe.ReplaceAllString(s, "")
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

// DefaultUIFlagsForPreset returns the toggle matrix for "full" (15/15), "compact" (8/15), or "classic" (0/15).
func DefaultUIFlagsForPreset(preset string) UIFeatureToggles {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "classic":
		return UIFeatureToggles{}
	case "compact":
		return UIFeatureToggles{
			CamV2:          true,
			TabBar:         true,
			NavHeader:      true,
			V2Refresh:      true,
			ProfileV2:      true,
			SendToSelf:     true,
			ChatPhotoReply: true,
			OverlaysRVTag:  true,
		}
	default:
		return UIFeatureToggles{
			CamV2:           true,
			TabBar:          true,
			NavHeader:       true,
			V2Refresh:       true,
			ProfileV2:       true,
			SendToSelf:      true,
			PrivateGroups:   true,
			ActivityViews:   true,
			JournalCal:      true,
			LivePhotos:      true,
			ChatPhotoReply:  true,
			OverlaysRVTag:   true,
			RewindV2:        true,
			RollcallProfile: true,
			BetaFeatures:    true,
		}
	}
}

func computeDoHToken(salt, username string) string {
	sum := sha256.Sum256([]byte(salt + "|locketgold|" + strings.ToLower(strings.TrimSpace(username))))
	return hex.EncodeToString(sum[:])
}

// NewUserProfileStore loads or initializes persistent per-user customization state.
func sliceContainsCI(list []string, target string) bool {
	t := strings.ToLower(strings.TrimSpace(target))
	if t == "" {
		return false
	}
	for _, item := range list {
		if strings.ToLower(strings.TrimSpace(item)) == t {
			return true
		}
	}
	return false
}

func cleanUniqueTokens(list []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(list))
	for _, raw := range list {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		l := strings.ToLower(t)
		if !seen[l] {
			seen[l] = true
			out = append(out, t)
		}
	}
	return out
}

func NewUserProfileStore(filePath, salt string) *UserProfileStore {
	if strings.TrimSpace(salt) == "" {
		salt = "locketgold-vps-doh-salt"
	}
	st := &UserProfileStore{
		filePath:      filePath,
		salt:          salt,
		profiles:      map[string]UserCustomProfile{},
		byToken:       map[string]string{},
		byUID:         map[string]string{},
		byIP:          map[string]string{},
		revokedTokens: map[string]bool{},
		activeIPs:     map[string]map[string]ActiveSessionEntry{},
	}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil && len(raw) > 0 {
			var doc userProfilesFile
			if json.Unmarshal(raw, &doc) == nil {
				if doc.Profiles != nil {
					st.profiles = doc.Profiles
				}
				for _, rt := range doc.RevokedTokens {
					if lt := strings.ToLower(strings.TrimSpace(rt)); lt != "" {
						st.revokedTokens[lt] = true
					}
				}
			}
		}
	}
	st.rebuildIndexesLocked()
	return st
}

func (s *UserProfileStore) rebuildIndexesLocked() {
	s.byToken = make(map[string]string, len(s.profiles)*2)
	s.byUID = make(map[string]string, len(s.profiles))
	s.byIP = make(map[string]string, len(s.profiles))
	if s.revokedTokens == nil {
		s.revokedTokens = map[string]bool{}
	}
	if s.activeIPs == nil {
		s.activeIPs = map[string]map[string]ActiveSessionEntry{}
	}
	for uname, p := range s.profiles {
		if p.DoHToken != "" && !s.revokedTokens[strings.ToLower(p.DoHToken)] {
			s.byToken[strings.ToLower(p.DoHToken)] = uname
		}
		for _, at := range p.AuthTokens {
			lt := strings.ToLower(strings.TrimSpace(at))
			if lt != "" && !s.revokedTokens[lt] {
				s.byToken[lt] = uname
			}
		}
		if p.UID != "" {
			s.byUID[strings.ToLower(p.UID)] = uname
		}
		if p.LastIP != "" && !p.Paused && !p.RequireTokenRebind {
			s.byIP[p.LastIP] = uname
		}
	}
}

func (s *UserProfileStore) saveLocked() error {
	if s.filePath == "" {
		return nil
	}
	if dir := filepath.Dir(s.filePath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	revList := make([]string, 0, len(s.revokedTokens))
	for k := range s.revokedTokens {
		revList = append(revList, k)
	}
	sort.Strings(revList)
	if len(revList) > 2000 {
		revList = revList[len(revList)-2000:]
	}
	raw, err := json.MarshalIndent(userProfilesFile{Profiles: s.profiles, RevokedTokens: revList}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return os.WriteFile(s.filePath, raw, 0o644)
	}
	return os.Rename(tmp, s.filePath)
}

// Lookup returns a stored profile without auto-creating it.
func (s *UserProfileStore) Lookup(rawUsername string) (UserCustomProfile, bool) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.profiles[uname]
	return p, ok
}

// GetOrCreate fetches an existing user profile or initializes one with Full 15/15 defaults and deterministic DoH token.
func (s *UserProfileStore) GetOrCreate(rawUsername string) (UserCustomProfile, bool) {
	uname := NormalizeLocketUsername(rawUsername)
	if uname == "" {
		return UserCustomProfile{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.profiles[uname]; ok {
		if p.DoHToken == "" {
			p.DoHToken = computeDoHToken(s.salt, uname)
			s.profiles[uname] = p
			s.rebuildIndexesLocked()
			_ = s.saveLocked()
		}
		return p, true
	}
	p := UserCustomProfile{
		Username:  uname,
		DoHToken:  computeDoHToken(s.salt, uname),
		DNSMode:   "full",
		UIPreset:  "full",
		UIFlags:   DefaultUIFlagsForPreset("full"),
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	_ = s.saveLocked()
	return p, true
}

// Save updates a user's customization fields cleanly while preserving DoHToken & identity.
func (s *UserProfileStore) Save(in UserCustomProfile) (UserCustomProfile, error) {
	uname := NormalizeLocketUsername(in.Username)
	if uname == "" {
		return UserCustomProfile{}, os.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, exists := s.profiles[uname]
	if !exists {
		cur = UserCustomProfile{
			Username: uname,
			DoHToken: computeDoHToken(s.salt, uname),
			DNSMode:  "full",
			UIPreset: "full",
			UIFlags:  DefaultUIFlagsForPreset("full"),
		}
	}
	if cur.DoHToken == "" {
		cur.DoHToken = computeDoHToken(s.salt, uname)
	}
	if in.UID != "" {
		cur.UID = strings.TrimSpace(in.UID)
	}
	if in.DisplayName != "" {
		cur.DisplayName = strings.TrimSpace(in.DisplayName)
	}
	if in.AvatarURL != "" {
		cur.AvatarURL = strings.TrimSpace(in.AvatarURL)
	}
	cur.SelectedLogoID = strings.TrimSpace(in.SelectedLogoID)
	cur.SelectedThemeID = strings.TrimSpace(in.SelectedThemeID)
	if in.DNSMode == "clean" || in.DNSMode == "full" {
		cur.DNSMode = in.DNSMode
	}
	if in.UIPreset != "" {
		cur.UIPreset = in.UIPreset
	}
	cur.UIFlags = in.UIFlags
	cur.WidgetFrameID = strings.TrimSpace(in.WidgetFrameID)
	cur.CustomWidgetURL = strings.TrimSpace(in.CustomWidgetURL)
	cur.CaptionFolders = in.CaptionFolders
	cur.CustomFilters = in.CustomFilters
	cur.PhotoboothFolders = in.PhotoboothFolders
	cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	s.profiles[uname] = cur
	s.rebuildIndexesLocked()
	return cur, s.saveLocked()
}

func (s *UserProfileStore) recordIPSessionLocked(uname, ip, tokenPrefix, ua string) {
	if s.activeIPs[uname] == nil {
		s.activeIPs[uname] = map[string]ActiveSessionEntry{}
	}
	existing := s.activeIPs[uname][ip]
	if tokenPrefix == "" {
		tokenPrefix = existing.TokenPrefix
	}
	if ua == "" {
		ua = existing.UserAgent
	}
	if len(ua) > 120 {
		ua = ua[:120]
	}
	s.activeIPs[uname][ip] = ActiveSessionEntry{
		IP:          ip,
		LastSeen:    time.Now().UTC().Format(time.RFC3339),
		TokenPrefix: tokenPrefix,
		UserAgent:   ua,
	}
}

// IsTokenBlockedOrPaused checks whether a DoH token has been revoked, belongs to a paused profile, or paused package.
func (s *UserProfileStore) IsTokenBlockedOrPaused(token string) bool {
	if s == nil {
		return false
	}
	tok := strings.ToLower(strings.TrimSpace(token))
	if tok == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.revokedTokens[tok] {
		return true
	}
	uname, ok := s.byToken[tok]
	if !ok {
		return false
	}
	p := s.profiles[uname]
	return p.Paused || sliceContainsCI(p.PausedPackages, tok)
}

// BindDoHTokenIP binds a client IP seen on /dns-query/<token> to that token's profile.
func (s *UserProfileStore) BindDoHTokenIP(token, clientIP string) {
	s.RecordDoHAccess(token, clientIP, "")
}

// RecordDoHAccess validates active token status, updates IP binding and active session telemetry.
func (s *UserProfileStore) RecordDoHAccess(token, clientIP, ua string) bool {
	if s == nil {
		return false
	}
	tok := strings.ToLower(strings.TrimSpace(token))
	ip := strings.TrimSpace(clientIP)
	if tok == "" || ip == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.revokedTokens[tok] {
		return false
	}
	uname, ok := s.byToken[tok]
	if !ok {
		return false
	}
	p := s.profiles[uname]
	if p.Paused || sliceContainsCI(p.PausedPackages, tok) {
		return false
	}
	s.byIP[ip] = uname
	changed := false
	if p.LastIP != ip || p.RequireTokenRebind {
		p.LastIP = ip
		p.RequireTokenRebind = false
		s.profiles[uname] = p
		changed = true
	}
	pref := tok
	if len(pref) > 8 {
		pref = pref[:8]
	}
	s.recordIPSessionLocked(uname, ip, pref, ua)
	if changed {
		_ = s.saveLocked()
	}
	return true
}

// BindUIDIP updates the latest client IP associated with a resolved Firebase UID unless paused or waiting token rebind.
func (s *UserProfileStore) BindUIDIP(uid, clientIP string) {
	lu := strings.ToLower(strings.TrimSpace(uid))
	ip := strings.TrimSpace(clientIP)
	if s == nil || lu == "" || ip == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	uname, ok := s.byUID[lu]
	if !ok {
		return
	}
	p := s.profiles[uname]
	if p.Paused || p.RequireTokenRebind {
		return
	}
	if p.LastIP != ip {
		p.LastIP = ip
		s.profiles[uname] = p
		s.byIP[ip] = uname
	}
	s.recordIPSessionLocked(uname, ip, "", "")
}

// TouchSession refreshes active MITM IP/UA telemetry if authorized.
func (s *UserProfileStore) TouchSession(p *UserCustomProfile, ip, ua string) {
	if s == nil || p == nil || p.Username == "" || !p.RequestIPAuthorized || p.Paused {
		return
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	s.mu.Lock()
	s.recordIPSessionLocked(p.Username, ip, "", ua)
	s.mu.Unlock()
}

// ActiveSessionsFor returns sorted active IP sessions observed for rawUsername.
func (s *UserProfileStore) ActiveSessionsFor(rawUsername string) []ActiveSessionEntry {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	m := s.activeIPs[uname]
	out := make([]ActiveSessionEntry, 0, len(m))
	for _, ent := range m {
		out = append(out, ent)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen > out[j].LastSeen })
	return out
}

// DisconnectSessions removes active IP bindings for targetIP (or all IPs when targetIP is empty, requiring token rebind).
func (s *UserProfileStore) DisconnectSessions(rawUsername, targetIP string) (int, UserCustomProfile, bool) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return 0, UserCustomProfile{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.profiles[uname]
	if !ok {
		return 0, UserCustomProfile{}, false
	}
	dropped := 0
	tip := strings.TrimSpace(targetIP)
	if tip != "" {
		if curU, exists := s.byIP[tip]; exists && curU == uname {
			delete(s.byIP, tip)
			dropped++
		}
		if s.activeIPs[uname] != nil {
			if _, had := s.activeIPs[uname][tip]; had {
				delete(s.activeIPs[uname], tip)
				if dropped == 0 {
					dropped++
				}
			}
		}
		if p.LastIP == tip {
			p.LastIP = ""
		}
		p.RequireTokenRebind = true
	} else {
		for ip, ownerU := range s.byIP {
			if ownerU == uname {
				delete(s.byIP, ip)
				dropped++
			}
		}
		if s.activeIPs[uname] != nil {
			if len(s.activeIPs[uname]) > dropped {
				dropped = len(s.activeIPs[uname])
			}
			delete(s.activeIPs, uname)
		}
		p.LastIP = ""
		p.RequireTokenRebind = true
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	_ = s.saveLocked()
	return dropped, p, true
}

// RotateTokens revokes old tokens, drops active IPs, and binds fresh tokens requiring DNS rebind.
func (s *UserProfileStore) RotateTokens(rawUsername string, rotateDoH bool, newAuthTokens, revokedOld []string) (UserCustomProfile, error) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, os.ErrInvalid
	}
	_, _ = s.GetOrCreate(uname)
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.profiles[uname]
	for _, rt := range revokedOld {
		if lt := strings.ToLower(strings.TrimSpace(rt)); lt != "" {
			s.revokedTokens[lt] = true
		}
	}
	newSet := map[string]bool{}
	cleanedNew := cleanUniqueTokens(newAuthTokens)
	for _, nt := range cleanedNew {
		newSet[strings.ToLower(nt)] = true
		delete(s.revokedTokens, strings.ToLower(nt))
	}
	for _, old := range p.AuthTokens {
		lo := strings.ToLower(strings.TrimSpace(old))
		if lo != "" && !newSet[lo] {
			s.revokedTokens[lo] = true
		}
	}
	if rotateDoH {
		if p.DoHToken != "" {
			s.revokedTokens[strings.ToLower(p.DoHToken)] = true
		}
		p.DoHToken = computeDoHToken(s.salt, uname+"|"+strconv.FormatInt(time.Now().UnixNano(), 36))
	}
	p.AuthTokens = cleanedNew
	for ip, ownerU := range s.byIP {
		if ownerU == uname {
			delete(s.byIP, ip)
		}
	}
	delete(s.activeIPs, uname)
	p.LastIP = ""
	p.RequireTokenRebind = true
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	return p, s.saveLocked()
}

// SetPaused immediately pauses or resumes Locket Gold + DoH steering for rawUsername.
func (s *UserProfileStore) SetPaused(rawUsername string, paused bool) (UserCustomProfile, bool) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, false
	}
	_, _ = s.GetOrCreate(uname)
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.profiles[uname]
	p.Paused = paused
	if paused {
		for ip, ownerU := range s.byIP {
			if ownerU == uname {
				delete(s.byIP, ip)
			}
		}
		delete(s.activeIPs, uname)
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	_ = s.saveLocked()
	return p, true
}

// SyncZicUser binds a ZicBoard user ID + locked handle + multi-package tokens cleanly.
func (s *UserProfileStore) SyncZicUser(ownerID, rawUsername, uid, displayName, avatar string, activeTokens, pausedTokens []string, replaceTokens bool) (UserCustomProfile, error) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, os.ErrInvalid
	}
	_, _ = s.GetOrCreate(uname)
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.profiles[uname]
	if strings.TrimSpace(ownerID) != "" {
		p.OwnerZicUserID = strings.TrimSpace(ownerID)
	}
	if strings.TrimSpace(uid) != "" {
		p.UID = strings.TrimSpace(uid)
	}
	if strings.TrimSpace(displayName) != "" {
		p.DisplayName = strings.TrimSpace(displayName)
	}
	if strings.TrimSpace(avatar) != "" {
		p.AvatarURL = strings.TrimSpace(avatar)
	}
	cleanedActive := cleanUniqueTokens(activeTokens)
	if replaceTokens {
		keep := map[string]bool{}
		for _, t := range cleanedActive {
			lt := strings.ToLower(t)
			keep[lt] = true
			delete(s.revokedTokens, lt)
		}
		for _, old := range p.AuthTokens {
			lo := strings.ToLower(strings.TrimSpace(old))
			if lo != "" && !keep[lo] {
				s.revokedTokens[lo] = true
			}
		}
		p.AuthTokens = cleanedActive
	} else if len(cleanedActive) > 0 {
		for _, t := range cleanedActive {
			delete(s.revokedTokens, strings.ToLower(t))
		}
		p.AuthTokens = cleanUniqueTokens(append(p.AuthTokens, cleanedActive...))
	}
	if pausedTokens != nil {
		p.PausedPackages = cleanUniqueTokens(pausedTokens)
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	return p, s.saveLocked()
}

// UpdateZicStudioAndControl safely applies authenticated ZicBoard Studio + JayTeam control changes.
func (s *UserProfileStore) UpdateZicStudioAndControl(rawUsername, ownerID string, mutate func(*UserCustomProfile)) (UserCustomProfile, error) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, os.ErrInvalid
	}
	_, _ = s.GetOrCreate(uname)
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.profiles[uname]
	if strings.TrimSpace(ownerID) != "" && p.OwnerZicUserID == "" {
		p.OwnerZicUserID = strings.TrimSpace(ownerID)
	}
	if mutate != nil {
		mutate(&p)
	}
	p.Username = uname
	if p.DoHToken == "" {
		p.DoHToken = computeDoHToken(s.salt, uname)
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.profiles[uname] = p
	s.rebuildIndexesLocked()
	return p, s.saveLocked()
}

// UpdateResolvedIdentity stores Firebase UID, display name, and avatar resolved from public locket.cam lookup.
func (s *UserProfileStore) UpdateResolvedIdentity(rawUsername, uid, displayName, avatarURL string) (UserCustomProfile, bool) {
	uname := NormalizeLocketUsername(rawUsername)
	if s == nil || uname == "" {
		return UserCustomProfile{}, false
	}
	p, ok := s.GetOrCreate(uname)
	if !ok {
		return UserCustomProfile{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.profiles[uname]
	changed := false
	if u := strings.TrimSpace(uid); u != "" && cur.UID != u {
		cur.UID = u
		changed = true
	}
	if dn := strings.TrimSpace(displayName); dn != "" && cur.DisplayName != dn {
		cur.DisplayName = dn
		changed = true
	}
	if av := strings.TrimSpace(avatarURL); av != "" && cur.AvatarURL != av {
		cur.AvatarURL = av
		changed = true
	}
	if changed {
		cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.profiles[uname] = cur
		s.rebuildIndexesLocked()
		_ = s.saveLocked()
	} else {
		cur = p
	}
	return cur, true
}

// LookupByToken returns the profile matching a DoH token if registered.
func (s *UserProfileStore) LookupByToken(token string) (*UserCustomProfile, bool) {
	tok := strings.ToLower(strings.TrimSpace(token))
	if tok == "" {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if uname, ok := s.byToken[tok]; ok {
		p := s.profiles[uname]
		return &p, true
	}
	return nil, false
}

// Resolve locates the active UserCustomProfile for a MITM request via DoH token, client IP, or UID/username hint.
func (s *UserProfileStore) Resolve(tenantOrToken, clientIP, userHint string) *UserCustomProfile {
	if s == nil {
		return nil
	}
	ip := strings.TrimSpace(clientIP)
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, cand := range []string{tenantOrToken, userHint} {
		lc := strings.ToLower(strings.TrimSpace(cand))
		if lc == "" || s.revokedTokens[lc] {
			continue
		}
		if uname, ok := s.byToken[lc]; ok {
			p := s.profiles[uname]
			p.RequestIPAuthorized = !p.Paused && !sliceContainsCI(p.PausedPackages, lc)
			return &p
		}
		if uname, ok := s.byUID[lc]; ok {
			p := s.profiles[uname]
			p.RequestIPAuthorized = !p.Paused && (!p.RequireTokenRebind || (ip != "" && s.byIP[ip] == uname))
			return &p
		}
		if uname := NormalizeLocketUsername(lc); uname != "" {
			if p, ok := s.profiles[uname]; ok {
				cp := p
				cp.RequestIPAuthorized = !cp.Paused && (!cp.RequireTokenRebind || (ip != "" && s.byIP[ip] == uname))
				return &cp
			}
		}
	}
	if ip != "" {
		if uname, ok := s.byIP[ip]; ok {
			p := s.profiles[uname]
			p.RequestIPAuthorized = !p.Paused
			return &p
		}
	}
	return nil
}

// HasDisabledFeature reports whether feature is explicitly disabled for this user.
func (p *UserCustomProfile) HasDisabledFeature(feature string) bool {
	return p != nil && sliceContainsCI(p.DisabledFeatures, feature)
}

// IsAppDisabled reports whether an app (e.g. spotify, youtube, duolingo, meitu) is turned off by this user.
func (p *UserCustomProfile) IsAppDisabled(app string) bool {
	return p != nil && sliceContainsCI(p.DisabledApps, app)
}

// ApplyPerUserControlToSettingsAndGate applies per-user kill switch, JayTeam controls, and disabled features/apps safely.
func (p *UserCustomProfile) ApplyPerUserControlToSettingsAndGate(g *GlobalLocketSettings, gate *GateDecision) {
	if p == nil {
		return
	}
	if g != nil {
		p.ApplyUITogglesToSettings(g)
		// Clone EnabledVNApps before mutating so shared global map stays untouched
		if g.EnabledVNApps != nil {
			cloned := make(map[string]bool, len(g.EnabledVNApps)+len(p.DisabledApps))
			for k, v := range g.EnabledVNApps {
				cloned[k] = v
			}
			g.EnabledVNApps = cloned
		} else {
			g.EnabledVNApps = map[string]bool{}
		}
		for _, app := range p.DisabledApps {
			la := strings.ToLower(strings.TrimSpace(app))
			if la != "" {
				g.EnabledVNApps[la] = false
			}
		}
		for _, df := range p.DisabledFeatures {
			switch strings.ToLower(strings.TrimSpace(df)) {
			case "gold_badge":
				g.GoldBadgeEnabled = false
			case "ai_camera":
				g.AICameraEnabled = false
			case "dazz_cam":
				g.DazzCamEnabled = false
			case "rv_map":
				g.RVMapEnabled = false
			case "tag_mention":
				g.TagMentionEnabled = false
			case "photobooth":
				g.PhotoboothEnabled = false
			case "widget_frame":
				g.WidgetFrameEnabled = false
			case "video_60s":
				g.Video60sEnabled = false
			}
		}
	}
	if gate != nil {
		if p.Paused || (p.RequireTokenRebind && !p.RequestIPAuthorized) {
			gate.GateBlocked = true
			gate.AllowedGold = false
			gate.AllowedAI = false
			if p.Paused && gate.GateMessage == "" {
				gate.GateMessage = "Kết nối Locket Gold đã được tạm ngưng bởi chủ tài khoản."
			} else if p.RequireTokenRebind && gate.GateMessage == "" {
				gate.GateMessage = "Phiên DNS đã bị ngắt kết nối — hãy cài lại hồ sơ DNS mới từ trang cá nhân."
			}
		}
		if p.HasDisabledFeature("ai_camera") {
			gate.AllowedAI = false
		}
		if strings.TrimSpace(p.CustomBadgeLabel) != "" {
			gate.CustomBadgeLabel = strings.TrimSpace(p.CustomBadgeLabel)
		}
		if p.Welcome != nil {
			w := *p.Welcome
			gate.Popup = &w
		}
	}
}

// ActiveWidgetFrameURL resolves the user's chosen custom widget frame URL or manifest frame ID.
func (p *UserCustomProfile) ActiveWidgetFrameURL(catalog *FrameCatalog) string {
	if p == nil {
		return ""
	}
	if strings.TrimSpace(p.CustomWidgetURL) != "" {
		return strings.TrimSpace(p.CustomWidgetURL)
	}
	if p.WidgetFrameID != "" && catalog != nil {
		for _, f := range catalog.Frames {
			if strings.EqualFold(f.ID, p.WidgetFrameID) {
				return f.URL
			}
		}
	}
	return ""
}

// ApplyUITogglesToSettings maps profile UI switches onto GlobalLocketSettings before flag generation.
func (p *UserCustomProfile) ApplyUITogglesToSettings(g *GlobalLocketSettings) {
	if p == nil || g == nil {
		return
	}
	g.DazzCamEnabled = p.UIFlags.CamV2
	g.RVMapEnabled = p.UIFlags.OverlaysRVTag
	g.TagMentionEnabled = p.UIFlags.OverlaysRVTag
	if p.WidgetFrameID != "" {
		g.WidgetFrameID = p.WidgetFrameID
	}
}

// BuildCustomOverlaySections merges the user's custom caption folders & GIF captions into overlay_items JSON.
func (p *UserCustomProfile) MergeOverlaySections(rawJSON string) string {
	if p == nil || len(p.CaptionFolders) == 0 {
		return rawJSON
	}
	var sections []map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &sections); err != nil {
		sections = nil
	}
	customSections := make([]map[string]any, 0, len(p.CaptionFolders))
	for _, folder := range p.CaptionFolders {
		if len(folder.Items) == 0 {
			continue
		}
		secName := strings.TrimSpace(folder.Name)
		if secName == "" {
			secName = "✨ Custom"
		}
		items := make([]map[string]any, 0, len(folder.Items))
		for i, item := range folder.Items {
			id := strings.TrimSpace(item.ID)
			if id == "" {
				id = "caption:user_" + strconv.Itoa(i+1)
			} else if !strings.HasPrefix(id, "caption:") {
				id = "caption:" + id
			}
			bg := make([]string, 0, len(item.BgColors))
			for _, c := range item.BgColors {
				c = strings.TrimSpace(c)
				if c != "" && len(bg) < 4 {
					bg = append(bg, c)
				}
			}
			if len(bg) == 0 {
				bg = []string{"#FF8A00", "#E52E71"}
			}
			tc := strings.TrimSpace(item.TextColor)
			if tc == "" {
				tc = "#FFFFFF"
			}
			txt := strings.TrimSpace(item.Text)
			if runes := []rune(txt); len(runes) > 120 {
				txt = string(runes[:120])
			}
			capObj := map[string]any{
				"type":       "static_content",
				"text":       txt,
				"text_color": tc,
				"max_lines":  2,
				"background": map[string]any{"colors": bg},
			}
			if txt != "" {
				capObj["localized_text"] = map[string]string{"en": txt, "vi": txt}
			}
			if strings.TrimSpace(item.AnimURL) != "" && !p.HasDisabledFeature("caption_gif") {
				capObj["icon"] = map[string]any{"type": "image", "data": strings.TrimSpace(item.AnimURL), "source": "url"}
			} else if strings.TrimSpace(item.Icon) != "" {
				iType := item.IconType
				if iType == "" {
					iType = "emoji"
				}
				capObj["icon"] = map[string]any{"type": iType, "data": strings.TrimSpace(item.Icon)}
			}
			items = append(items, map[string]any{
				"overlay_id": id,
				"source":     "remote",
				"caption":    capObj,
			})
		}
		if len(items) > 0 {
			customSections = append(customSections, map[string]any{
				"section": secName,
				"items":   items,
			})
		}
	}
	if len(customSections) == 0 {
		return rawJSON
	}
	var merged []map[string]any
	if len(sections) > 0 {
		merged = append(merged, sections[0])
		merged = append(merged, customSections...)
		if len(sections) > 1 {
			merged = append(merged, sections[1:]...)
		}
	} else {
		merged = customSections
	}
	order := 0
	for _, sec := range merged {
		items := toMapSlice(sec["items"])
		for _, it := range items {
			it["sort_order"] = order
			order++
		}
		sec["items"] = items
	}
	b, err := json.Marshal(merged)
	if err != nil {
		return rawJSON
	}
	return string(b)
}

// FilterItems converts user-uploaded PNG photobooth frames into valid Locket cutout filter entries.
func (p *UserCustomProfile) CustomFilterEntries() ([]map[string]any, []map[string]any, []string) {
	if p == nil || (len(p.CustomFilters) == 0 && len(p.PhotoboothFolders) == 0) {
		return nil, nil, nil
	}
	filters := make([]map[string]any, 0, len(p.CustomFilters))
	ids := make([]string, 0, len(p.CustomFilters))
	byFolder := map[string][]string{}
	for i, cf := range p.CustomFilters {
		if strings.TrimSpace(cf.ImageURL) == "" {
			continue
		}
		id := strings.TrimSpace(cf.ID)
		if id == "" {
			id = "user_pb_" + strconv.Itoa(i+1)
		}
		name := strings.TrimSpace(cf.Name)
		if name == "" {
			name = "Custom Frame #" + strconv.Itoa(i+1)
		}
		folder := strings.TrimSpace(cf.Folder)
		if folder == "" {
			folder = "Khung Riêng Của Tôi"
		}
		imgURL := strings.TrimSpace(cf.ImageURL)
		filters = append(filters, map[string]any{
			"id":                  id,
			"uid":                 id,
			"name":                name,
			"title":               map[string]string{"en": name, "vi": name},
			"prompt":              name + " custom photobooth frame",
			"style":               "cutout",
			"type":                "normal",
			"filterType":          "cutout",
			"overlay":             true,
			"category":            folder,
			"imageUrl":            imgURL,
			"iconUrl":             imgURL,
			"overlayImageUrl":     imgURL,
			"overlayImageURL":     imgURL,
			"outputUrl":           imgURL,
			"colors":              []string{"#F59E0B", "#EC4899"},
			"captureButtonColors": []string{"#F59E0B", "#EC4899"},
			"textColor":           "#FFFFFF",
			"referenceImages":     []any{},
			"icon": map[string]any{
				"url":         imgURL,
				"iconUrl":     imgURL,
				"remoteImage": imgURL,
				"sfSymbol":    "photo.on.rectangle.angled",
				"symbol":      "photo.on.rectangle.angled",
				"emoji":       "🖼️",
			},
			"requires_gold":      false,
			"requiresGold":       false,
			"is_gold":            false,
			"isGold":             false,
			"unlocked":           true,
			"is_unlocked":        true,
			"isUnlocked":         true,
			"free":               true,
			"allowsTryFilter":    true,
			"allows_try_filter":  true,
			"tryButtonEnabled":   true,
			"try_button_enabled": true,
		})
		ids = append(ids, id)
		byFolder[folder] = append(byFolder[folder], id)
	}
	groups := make([]map[string]any, 0, len(byFolder)+len(p.PhotoboothFolders))
	seenG := map[string]bool{}
	for idx, f := range p.PhotoboothFolders {
		if len(f.FilterIDs) == 0 {
			continue
		}
		gid := strings.TrimSpace(f.ID)
		if gid == "" {
			gid = "group_user_pb_" + strconv.Itoa(idx+1)
		}
		seenG[strings.ToLower(gid)] = true
		gname := strings.TrimSpace(f.Name)
		if gname == "" {
			gname = "Photobooth Riêng"
		}
		groups = append(groups, map[string]any{
			"id":            gid,
			"title":         map[string]string{"vi": gname, "en": gname},
			"name":          map[string]string{"vi": gname, "en": gname},
			"filter_ids":    f.FilterIDs,
			"filterIds":     f.FilterIDs,
			"requires_gold": false,
			"requiresGold":  false,
			"is_gold":       false,
			"isGold":        false,
			"unlocked":      true,
			"is_unlocked":   true,
			"isUnlocked":    true,
			"free":          true,
		})
	}
	idx := 0
	for fname, fids := range byFolder {
		idx++
		gid := "group_custom_pb_" + strconv.Itoa(idx)
		if seenG[gid] {
			continue
		}
		groups = append(groups, map[string]any{
			"id":            gid,
			"title":         map[string]string{"vi": fname, "en": fname},
			"name":          map[string]string{"vi": fname, "en": fname},
			"filter_ids":    fids,
			"filterIds":     fids,
			"requires_gold": false,
			"requiresGold":  false,
			"is_gold":       false,
			"isGold":        false,
			"unlocked":      true,
			"is_unlocked":   true,
			"isUnlocked":    true,
			"free":          true,
		})
	}
	return filters, groups, ids
}

// ApplyUITogglesToRC maps all 15 individual Locket iOS UI toggles onto Remote Config entries & feature_gates.
func (p *UserCustomProfile) ApplyUITogglesToRC(entries map[string]any, gateJSON string) string {
	if p == nil || entries == nil {
		return gateJSON
	}
	f := p.UIFlags
	b := func(v bool) string { return strconv.FormatBool(v) }
	g := map[string]string{}
	if gateJSON != "" {
		_ = json.Unmarshal([]byte(gateJSON), &g)
	}
	setGate := func(v bool, keys ...string) {
		val := "disabled"
		if v {
			val = "enabled"
		}
		for _, k := range keys {
			g[k] = val
		}
	}
	setBool := func(v bool, keys ...string) {
		s := b(v)
		for _, k := range keys {
			entries[k] = s
		}
	}

	// 1. Cam v2 & History v2 + Native Camera Styles
	setBool(f.CamV2, "camera_viewfinder_controls", "camera_viewfinder_controls_enabled", "cameraViewfinderControls")
	setGate(f.CamV2, "camera_viewfinder_controls", "cameraViewfinderControls")
	camDazz := f.CamV2 && !p.HasDisabledFeature("dazz_cam")
	setBool(camDazz, "dazz_cam_enabled", "dazz_cam", "camera_styles_enabled", "camera_style_entry", "camera_style_library")
	setBool(camDazz, nativeCameraStyleKeys...)
	setGate(camDazz, "dazz_cam", "dazzCam", "camera_styles", "cameraStyles", "camera_styles_enabled", "camera_style_entry", "camera_style_library")
	setGate(camDazz, nativeCameraStyleKeys...)

	// 2 & 3. Bottom Tab Bar + New Nav Header
	entries["navigation_v2_config"] = toJSONString(map[string]any{"tab_bar": f.TabBar, "nav_header": f.NavHeader})
	setGate(f.TabBar, "navigation_tab_bar", "tab_bar")
	setGate(f.NavHeader, "navigation_header", "nav_header")

	// 4. V2 Refresh
	setBool(f.V2Refresh, "v2_refresh", "firestore_refresh_v2", "firestore_refresh_v3")
	setGate(f.V2Refresh, "v2_refresh")

	// 5. Profile Menu V2 & QR
	setBool(f.ProfileV2, "profile_menu_v2_enabled", "custom_profile_pics", "qr_code_discovery_tooltips_enabled")
	entries["profile_friends_button"] = toJSONString(map[string]any{"enabled": f.ProfileV2})
	entries["qr_code_config"] = toJSONString(map[string]any{"profile_enabled": f.ProfileV2, "scanning_enabled": f.ProfileV2})
	setGate(f.ProfileV2, "profile_menu_v2", "custom_profile_pics")

	// 6. Send to Self (Chỉ mình tôi / Gửi ảnh cá nhân)
	setBool(f.SendToSelf, "send_to_self", "send_to_self_enabled", "allow_self_moment", "self_moment", "self_moment_enabled", "self_post_enabled", "private_moments_self")
	setGate(f.SendToSelf, "send_to_self", "sendToSelf", "self_moment", "selfMoment", "allow_self_moment", "private_moments_self")

	// 7. Private, Close Friends & Groups
	setBool(f.PrivateGroups, "private_moments_enabled", "private_mode", "viewer_mode", "close_friends", "groups_enabled", "group_contact_invites_enabled", "groups_onboarding_accept_invite_preview_enabled")
	if f.PrivateGroups {
		entries["groups_feature_mode"] = "enabled"
	} else {
		entries["groups_feature_mode"] = "disabled"
	}
	setGate(f.PrivateGroups, "private_mode", "private_moments", "viewer_mode", "close_friends", "groups", "groupsEnabled", "group_contact_invites", "groups_onboarding")

	// 8. Activity Bar & Moment Views V2
	setBool(f.ActivityViews, "activity_bar_enabled", "journal_activity_bar_enabled", "moment_views_v2", "moment_views_enabled", "moment_reactions_v2", "record_moment_views", "notify_moment_views")
	setGate(f.ActivityViews, "activity_bar", "journal_activity_bar", "moment_views", "moment_views_v2", "moment_reactions_v2", "locket_views")

	// 9. Journal & Calendar
	setBool(f.JournalCal, "calendar_delete_moment_enabled", "memory_share_enabled")
	if rawJ, ok := entries["journal_settings"].(string); ok && rawJ != "" {
		var js map[string]any
		if json.Unmarshal([]byte(rawJ), &js) == nil && js != nil {
			js["debug_menu_enabled"] = f.BetaFeatures
			js["focus_animation"] = f.JournalCal
			js["friends_button"] = f.ProfileV2
			js["streak_visualization"] = f.JournalCal
			if jb, err := json.Marshal(js); err == nil {
				entries["journal_settings"] = string(jb)
			}
		}
	}

	// 10. Live Photos & Photos of You
	setBool(f.LivePhotos, "live_photos_enabled", "live_photos_capture", "live_photos_video", "live_photos_viewing", "live_photos_catch_up", "livePhotos", "livePhotosEnabled", "photos_of_you_gate", "photos_of_you_enabled")
	entries["live_photos"] = toJSONString(map[string]any{
		"capture":             f.LivePhotos,
		"video":               f.LivePhotos,
		"viewing":             true,
		"catch_up":            true,
		"widget_looping_mode": "never",
	})
	setGate(f.LivePhotos, "live_photos", "livePhotos", "live_photo", "live_photos_capture", "live_photos_video", "photos_of_you", "photos_of_you_gate", "photosOfYou")

	// 11. Chat Camera, Reply Photo & Chat V2
	setBool(f.ChatPhotoReply, "reply_moment_photo_enabled", "reply_photo_enabled", "chat_photo_reply_enabled", "reply_with_photo_enabled", "moment_photo_reply_enabled", "photo_reply_enabled", "conversations_enabled", "messages_integration", "chat_reactions_enabled", "conversation_reactions", "typing_indicators_enabled", "unsend_message_enabled")
	entries["conversation_config"] = toJSONString(map[string]any{"v2": f.ChatPhotoReply, "refresh": f.V2Refresh})
	setGate(f.ChatPhotoReply, "reply_moment_photo", "replyMomentPhoto", "chat_photo_reply", "reply_with_photo", "moment_photo_reply", "photo_reply", "conversations", "conversationsEnabled", "chat_reactions", "conversation_reactions", "typing_indicators", "unsend_message")

	// 12. Overlays, 5-star Review, Location & @mention
	setGate(f.OverlaysRVTag, "rv_map", "rvMap", "review_caption", "location_overlay", "overlays_v2", "tag_mention", "tagMention", "tag_friends", "rollcall_tap_to_tag")

	// 13. Time Travel Rewind V2 & Calendar Rewind
	setBool(f.RewindV2, "time_travel_rewind_v2_enabled", "calendar_rewind_enabled", "locket_yearbook_story_sharing_encouraged")
	setGate(f.RewindV2, "time_travel_rewind", "time_travel_rewind_v2", "timeTravelRewind", "calendar_rewind", "calendarRewind", "locket_yearbook", "yearbook")

	// 14. Rollcall Profile
	setBool(f.RollcallProfile, "rollcall_enabled", "rollcall_profile_button", "rollcall_comment_actions", "rollcall_memories_streaks_enabled", "rollcall_prompt_export_after_share")
	setGate(f.RollcallProfile, "rollcall", "rollcall_profile_button", "rollcallProfileButton", "rollcall_comment_actions", "rollcall_memories_streaks", "rollcall_prompt_export_after_share")

	// 15. Beta Features
	setBool(f.BetaFeatures, "beta_features_enabled", "betaFeaturesEnabled", "join_testflight_enabled", "debug_section_in_profile_menu", "debug_menu", "debug_menu_enabled", "developer_mode", "liquid_glass_navigation_enabled")
	setGate(f.BetaFeatures, "beta_features", "betaFeatures", "debug_section_in_profile_menu", "debug_menu", "debugMenu", "developer_mode", "developerMode", "join_testflight", "liquid_glass_navigation")

	if p.SelectedThemeID != "" {
		var tc map[string]any
		if rawTC, ok := entries["camera_theme_config"].(string); ok && rawTC != "" {
			_ = json.Unmarshal([]byte(rawTC), &tc)
		}
		if tc == nil {
			tc = map[string]any{}
		}
		tc["enabled"] = true
		tc["default_theme"] = p.SelectedThemeID
		tc["selected_theme"] = p.SelectedThemeID
		if tb, err := json.Marshal(tc); err == nil {
			entries["camera_theme_config"] = string(tb)
		}
		entries["camera_theme"] = "enabled"
		entries["camera_theme_enabled"] = "true"
	}
	if p.SelectedLogoID != "" {
		entries["app_icon_config"] = toJSONString(map[string]any{
			"enabled":      true,
			"default_icon": p.SelectedLogoID,
		})
		entries["app_icon_picker_enabled"] = "true"
		entries["lunar_new_year_app_icon_enabled"] = "true"
	}

	out, err := json.Marshal(g)
	if err != nil {
		return gateJSON
	}
	return string(out)
}

var (
	locketPicRe       = regexp.MustCompile(`https://[^"'\s<>]*locketcamera\.com/[^"'\s<>]+profile_pic[^"'\s<>]*`)
	locketUsersUIDRe  = regexp.MustCompile(`users(?:/|%2F)([A-Za-z0-9_-]{18,48})(?:/|%2F)`)
	locketInviteUIDRe = regexp.MustCompile(`invites(?:/|%2F)([A-Za-z0-9_-]{24,48})`)
	locketTitleRe     = regexp.MustCompile(`(?is)<title[^>]*>([^<]+)</title>`)
	locketH1Re        = regexp.MustCompile(`(?is)<div[^>]+class="[^"]*(?:display-name|profile-name|username)[^"]*"[^>]*>([^<]+)</div>`)
	rcSubUIDRe        = regexp.MustCompile(`/(?:v1/subscribers|v2/customers)/([^/?#]+)`)
)

// ExtractLocketUIDFromRequest parses the active user's Firebase UID from X-Locket-UID,
// Authorization Bearer JWT payload (sub/user_id), or RevenueCat subscriber paths.
func ExtractLocketUIDFromRequest(req *http.Request) string {
	if req == nil {
		return ""
	}
	if uid := strings.TrimSpace(req.Header.Get("X-Locket-UID")); uid != "" {
		return uid
	}
	if req.URL != nil {
		if m := rcSubUIDRe.FindStringSubmatch(req.URL.Path); len(m) == 2 {
			cand := strings.TrimSpace(m[1])
			if cand != "" && !strings.HasPrefix(cand, "$RCAnonymousID") && len(cand) >= 10 && len(cand) <= 64 {
				return cand
			}
		}
	}
	auth := strings.TrimSpace(req.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		tok := strings.TrimSpace(auth[7:])
		parts := strings.Split(tok, ".")
		if len(parts) == 3 {
			if raw, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
				var claims map[string]any
				if json.Unmarshal(raw, &claims) == nil {
					for _, k := range []string{"user_id", "sub", "uid"} {
						if v, ok := claims[k].(string); ok {
							v = strings.TrimSpace(v)
							if len(v) >= 12 && len(v) <= 64 && !strings.ContainsAny(v, " /\t\n") {
								return v
							}
						}
					}
				}
			}
		}
	}
	return ""
}

// ParseLocketCamHTML extracts Firebase UID, display name, and avatar URL from a public locket.cam/<user> page.
func ParseLocketCamHTML(username, body string) (uid, displayName, avatarURL string) {
	if m := locketPicRe.FindString(body); m != "" {
		avatarURL = html.UnescapeString(strings.TrimSpace(m))
	}
	if m := locketUsersUIDRe.FindStringSubmatch(body); len(m) == 2 {
		uid = strings.TrimSpace(m[1])
	} else if m := locketInviteUIDRe.FindStringSubmatch(body); len(m) == 2 {
		raw := strings.TrimSpace(m[1])
		if len(raw) >= 28 {
			uid = raw[:28]
		}
	}
	if m := locketH1Re.FindStringSubmatch(body); len(m) == 2 {
		dn := strings.TrimSpace(html.UnescapeString(m[1]))
		if dn != "" && !strings.Contains(strings.ToLower(dn), "add me on locket") {
			displayName = dn
		}
	}
	if displayName == "" {
		if m := locketTitleRe.FindStringSubmatch(body); len(m) == 2 {
			title := strings.TrimSpace(html.UnescapeString(m[1]))
			title = strings.TrimSuffix(title, "on Locket")
			title = strings.TrimSpace(strings.TrimSuffix(title, "·"))
			if title != "" && !strings.Contains(strings.ToLower(title), "add me on locket") {
				displayName = title
			}
		}
	}
	if displayName == "" && username != "" {
		displayName = "@" + username
	}
	return uid, displayName, avatarURL
}

// LookupPublicLocketProfile resolves public UID & profile photo from https://locket.cam/<username>.
// Fails open gracefully when offline or rate-limited.
func LookupPublicLocketProfile(ctx context.Context, raw string) (username, uid, displayName, avatarURL string, found bool) {
	username = NormalizeLocketUsername(raw)
	if username == "" {
		return "", "", "", "", false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, "https://locket.cam/"+username, nil)
	if err != nil {
		return username, "", "@" + username, "", false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return username, "", "@" + username, "", false
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil || len(bodyBytes) == 0 {
		return username, "", "@" + username, "", false
	}
	bodyStr := string(bodyBytes)
	if resp.StatusCode != http.StatusOK && !strings.Contains(bodyStr, "locketcamera.com") {
		return username, "", "@" + username, "", false
	}
	uid, displayName, avatarURL = ParseLocketCamHTML(username, bodyStr)
	found = uid != "" || avatarURL != ""
	return username, uid, displayName, avatarURL, found
}
