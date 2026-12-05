package handler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "embed"
)

// FirebaseAttentionMessage — banner thông báo gắn vào Remote Config (branding).
const FirebaseAttentionMessage = "B1sTeam Activated (Gold Lifetime)!"

// camera_filter_config.json — bản snapshot đầy đủ (cascade từ app Locket gold account) camera_filter_config.
// Tải nguyên Xwuan19/locket-gold-hub/tree/main/proxy/handler/camera_filter_config.json — giữ nguyên
// nội dung: đây là cấu hình filter mà app Locket tự đọc để vẽ nút sheet, list picker_filters (81
// filter), sheet_filters, remote_filters, ... — nếu thiếu thì app chỉ hiện "Gold badge" mà thôi.
// Bundling trực tiếp vào binary để giữ deploy-simple; update file này nếu Locket thêm filter mới.
//
//go:embed camera_filter_config.json
var cameraFilterConfigJSON string

//go:embed nms_status_captions.json
var nmsStatusCaptionsJSON string

var celebrityFilterConfigJSON = fmt.Sprintf(`{"celebrityUid":"locket_admin_custom","cameraFilterConfig":%s}`, cameraFilterConfigJSON)

// FirebaseGoldFlags — bản thân chỉ tồn tại cho compat; mọi flag thật ở firebase_entries.go
// (build tự động từ _remote_entries.fragment.js — 327 entries).

// FirebasePremiumGates — danh sách mọi feature premium → "enabled".
var FirebasePremiumGates = []string{
	"app_icon_picker", "camera_roll", "camera_theme", "locket_views", "long_captions",
	"longer_video", "longer_videos", "longer_camera_roll_videos", "unlimited_friends",
	"priority_support", "profile_badge", "remove_ads", "video", "video_trimmer",
	"custom_widget_frames", "streak_recovery",
	"camera_filter", "camera_filters", "filters", "camera_filter_sheet",
	"camera_filters_sheet", "camera_filter_picker", "camera_theme_sheet",
	"camera_themes_sheet", "camera_theme_picker", "camera_themes_config",
	"camera_color", "camera_colors", "widget_frames", "widget_frame", "app_icons",
	"moment_views", "groups", "rollcall", "time_travel_rewind",
	"conversation_drafts", "chat_hyperlinks", "unsend_message",
	"celebrity_inbox", "user_data_export",
	"ai_filter", "ai_filters", "likeness", "ai_likeness", "create_likeness",
	"likeness_creation", "face_filter", "face_filters", "ai_styles", "ai_style",
	"avatars", "avatar", "can_record_30s_video", "can_upload_30s_video",
	"can_record_60s_video", "can_upload_60s_video", "camera_roll_video",
	"camera_roll_video_upload", "camera_roll_longer_videos",
	"reply_moment_photo", "rollcall_memories_streaks", "holiday_effects_gate",
	"photos_of_you_gate", "join_community", "widget_last_sent_indicator",
	"allows_custom_filters", "custom_filters", "custom_filter_generation",
	"ai_looks", "ai_generation", "create_look", "create_looks",
	"generative_filters", "generative_ai", "prompt_filters",
	"custom_appearance", "makeover", "verified_badge",
	"holiday_effects", "holiday_filters", "holiday_moments", "view_holiday_moments",
	"can_view_holiday_effects", "seasonal_effects", "seasonal_frames",
	"view_all_history", "past_moments", "all_access", "gold_entitlement",
	"camera_filter_holidays", "effects", "filter_packs",
	"moment_effects", "moment_reactions_effects", "calendar_rewind",
	"locket_yearbook", "yearbook", "year_in_review",
	"streak_freeze", "streak_shields", "unlimited_streak_restores",
	"ghost_mode", "stealth_views", "incognito_views",
	"music_caption_full_preview", "music_caption_lyrics",
	"camera_hdr", "camera_stabilization", "fps_60",
	"camera_roll_video_30s", "camera_roll_video_upload_30s", "camera_roll_longer_video",
	"camera_roll_longer_video_30s", "longer_video_30s", "extended_video_30s",
	"photo_library_video", "photo_library_video_30s", "gallery_video", "gallery_video_30s",
	"allow_longer_video_upload", "longer_video_upload", "profileBadge",
	"gold_since_badge", "goldSinceBadge", "gold_badge_profile_menu",
	"video_15s", "video_30s", "video_40s", "video_60s", "video_upload", "video_upload_30s",
	"streakRecovery", "streaks", "streak", "streak_visualizations", "streak_badge",
	"private_mode", "viewer_mode", "close_friends", "filter", "photo_filters",
	"holiday_filter", "ar_filters", "profile_cover", "profile_cover_photo", "profile_customization", "dazz_cam", "dazzCam", "disposable_camera", "retro_camera", "film_camera", "camera_presets", "camera_modes", "look_at_me",
	"camera_styles", "cameraStyles", "camera_styles_enabled", "camera_style_entry", "camera_style_library", "cameraTheme", "gold_camera_themes", "gold_badge", "goldBadge", "profileBadge", "camera_filter_selection", "filter_selection", "filter_studio", "camera_filter_button", "filter_button",
	"longer_video_30s", "extended_video_30s", "camera_roll_video_30s", "camera_roll_video_upload_30s", "camera_roll_longer_video", "camera_roll_longer_video_30s", "widget_frame_event", "video_upload",
}

// FirebaseLegacyOnRegex — cờ dạng cũ "gold*" khớp pattern → ép true / 999999.
// (Nội suy bằng chuỗi ; Go không có regex trong compile-time const.)
var firebaseLegacyOn = []string{
	"gold", "premium", "vip", "subscription", "ads", "no_ads", "unlimited",
	"infinite", "caption", "widget", "streak", "badge", "view", "views",
	"friend", "friends", "album", "hd_photo", "premium_icon", "camera_theme",
}

func isLegacyGoldParam(name string) bool {
	l := strings.ToLower(name)
	for _, k := range firebaseLegacyOn {
		if strings.Contains(l, k) {
			return true
		}
	}
	return false
}

// fnv1a32 — hash nhỏ gọn cho chọn worker xoay vòng ổn định theo id (mirror JS).
func fnv1a32(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// frameWorkerPick — chọn worker theo hash(id) để ổn định URL ảnh (không round-robin).
// widgetPickIds — 8 khung đẹp được chọn thủ công (verified 200 OK qua raw GitHub).
// Xoay vòng tuần tự mỗi ngày 1 khung, hết 8 quay lại đầu (UTC day-of-year).
var widgetPickIds = []string{
	"b1s_locketvip_sakura_tho_meo_torii",
	"b1s_locketvip_hello_kitty_hearts_pink",
	"b1s_locketvip_shinchan_neon",
	"b1s_locketvip_my_melody_plaid_hearts",
	"b1s_locketvip_frieren_ice",
	"b1s_locketvip_doraemon_besties",
	"b1s_locketvip_kawaii_banana_border_frame",
	"b1s_locketvip_dragonball_rainbow",
}

// DailyWidgetFrame — chọn 1 trong 8 khung đẹp theo ngày (UTC day-of-year % 8).
// Cùng một ngày luôn ra cùng một khung cho mọi request — lặp lại mỗi tuần.
func DailyWidgetFrame(frames []Frame) Frame {
	day := time.Now().UTC().YearDay()
	target := widgetPickIds[day%len(widgetPickIds)]
	for _, f := range frames {
		if f.ID == target {
			return f
		}
	}
	// fallback: khung đầu danh sách (phải tồn tại — catalog luôn có >= 1)
	return frames[0]
}

func frameWorkerPick(workers []string, id string) string {
	if len(workers) == 0 {
		return "https://b1steam-frames-1.nhb-120111.workers.dev" // fallback nếu không có pool
	}
	return strings.TrimRight(workers[int(fnv1a32(id))%len(workers)], "/")
}

// buildPremiumGates — feature_gates JSON string: mọi gate → "enabled".
func buildPremiumGates() string {
	m := make(map[string]string, len(FirebasePremiumGates))
	for _, g := range FirebasePremiumGates {
		m[g] = "enabled"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// buildUpsellFeatures — upsell_features JSON string: toàn bộ false (tắt mọi upsell).
func buildUpsellFeatures() string {
	m := map[string]bool{}
	for _, g := range FirebasePremiumGates {
		m[g] = false
	}
	// Core rollout switches expected true in upsell_features (NguyenNgocAnhTu parity)
	for _, k := range []string{
		"app_icon_picker", "camera_roll", "camera_theme",
		"locket_views", "remove_ads", "custom_widget_frames",
	} {
		m[k] = true
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// buildStreakConfig — streak_config JSON string (recovery vô hạn).
func buildStreakConfig() string {
	so := map[string]any{
		"minimum_recovery_count":             0,
		"minimum_display_count":              0,
		"streak_visualization":               true,
		"streak_visualization_style":         "gradient",
		"streak_header_minimum_count":        0,
		"streak_visualization_minimum_count": 2,
	}
	b, err := json.Marshal(so)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// buildCameraVideoRecording — camera_video_recording JSON string (60s @ 1080p Gold).
func buildCameraVideoRecording() string {
	so := map[string]any{
		"default": map[string]any{
			"maximum_duration": 60000,
			"size":             1080,
			"file_type":        "mp4",
			"video_codec":      "h265",
		},
		"gold": map[string]any{
			"maximum_duration": 60000,
			"size":             1080,
			"file_type":        "mp4",
			"video_codec":      "h265",
		},
	}
	b, _ := json.Marshal(so)
	return string(b)
}

// buildOverlayDynamicCaptions — overlay_dynamic_captions JSON array (caption VIP thật).
func buildOverlayDynamicCaptions() string {
	s := []string{
		"standard", "color_palette", "review", "music", "location",
		"weather", "time", "streak", "star_sign", "party_time",
		"locket_count", "good_morning", "goodnight", "ootd", "miss_you",
		"custom", "static_content", "quote", "breaking_news", "poll", "live",
	}
	b, _ := json.Marshal(s)
	return string(b)
}

func buildActiveOverlayHolidayCaptions() string {
	items := []map[string]any{
		{
			"start_at": "2026-12-01T00:00:00", "end_at": "2027-02-28T23:59:59",
			"overlay_id": "caption:winter_vibes_2026", "source": "remote",
			"caption": map[string]any{
				"type": "static_content", "text": "Winter Vibes",
				"localized_text": map[string]string{"en": "Winter Vibes", "vi": "Gió đông về rồi ❄️"},
				"text_color":     "#FFFFFF", "max_lines": 1,
				"icon":       map[string]any{"type": "emoji", "data": "❄️"},
				"background": map[string]any{"colors": []string{"#0EA5E9", "#1E3A8A"}},
			},
		},
		{
			"start_at": "2026-12-01T00:00:00", "end_at": "2027-01-15T23:59:59",
			"overlay_id": "caption:christmas_eve_2026", "source": "remote",
			"caption": map[string]any{
				"type": "static_content", "text": "Giáng sinh an lành",
				"localized_text": map[string]string{"en": "Christmas Eve", "vi": "Giáng sinh an lành"},
				"text_color":     "#FFFFFF", "max_lines": 1,
				"icon":       map[string]any{"type": "emoji", "data": "🕯️"},
				"background": map[string]any{"colors": []string{"#2FA85F", "#176B3A"}},
			},
		},
		{
			"start_at": "2026-12-01T00:00:00", "end_at": "2027-01-15T23:59:59",
			"overlay_id": "caption:noel_season_2026", "source": "remote",
			"caption": map[string]any{
				"type": "static_content", "text": "Merry Christmas!",
				"localized_text": map[string]string{"en": "Merry Christmas!", "vi": "Giáng sinh vui vẻ 🎄"},
				"text_color":     "#FFFFFF", "max_lines": 1,
				"icon":       map[string]any{"type": "emoji", "data": "🎄"},
				"background": map[string]any{"colors": []string{"#E53935", "#991B1B"}},
			},
		},
		{
			"start_at": "2026-12-01T00:00:00", "end_at": "2027-01-31T23:59:59",
			"overlay_id": "caption:new_years_eve_2026", "source": "remote",
			"caption": map[string]any{
				"type": "static_content", "text": "New Year's Eve",
				"localized_text": map[string]string{"en": "New Year's Eve", "vi": "Đón Giao Thừa 2027 🥂"},
				"text_color":     "#643F00", "max_lines": 1,
				"icon":       map[string]any{"type": "emoji", "data": "🥂"},
				"background": map[string]any{"colors": []string{"#FFC64B", "#FFEDBF"}},
			},
		},
		{
			"start_at": "2026-12-01T00:00:00", "end_at": "2027-02-28T23:59:59",
			"overlay_id": "caption:lunar_new_year_2027", "source": "remote",
			"caption": map[string]any{
				"type": "static_content", "text": "Chúc Mừng Năm Mới",
				"localized_text": map[string]string{"en": "Happy Lunar New Year", "vi": "Chúc Mừng Năm Mới 🧧"},
				"text_color":     "#FFE066", "max_lines": 1,
				"icon":       map[string]any{"type": "emoji", "data": "🧧"},
				"background": map[string]any{"colors": []string{"#B91C1C", "#F59E0B"}},
			},
		},
	}
	b, _ := json.Marshal(items)
	return string(b)
}

// buildOverlaysV2Config — overlays_v2_config JSON string matching Locket 2.75.0 schema.
func buildOverlaysV2Config() string {
	b, _ := json.Marshal(map[string]any{
		"suggestions_enabled":  true,
		"logging_enabled":      false,
		"remember_suggestions": true,
		"fetch_from_server":    true,
	})
	return string(b)
}

// buildPaywallPresentationConfig — paywall_presentation_config JSON string (tắt mọi paywall).
func buildPaywallPresentationConfig() string {
	b, _ := json.Marshal(map[string]any{
		"uid":               "paywall_disabled",
		"onboarding":        false,
		"after_sent_moment": false,
		"on_foreground":     false,
		"interval":          999999999,
		"profile_banner":    false,
	})
	return string(b)
}

// buildPopupWelcome — popup "B1sTeam Gold" (branding khi mở app lần đầu).
func buildPopupWelcome(now int64) string {
	so := map[string]any{
		"tag":          "LOCKET GOLD",
		"tag_gradient": true,
		"tag_style":    "gold_gradient",
		"title":        "B1sTeam Gold 💛",
		"feature_set": []map[string]any{
			{
				"title":    "Locket Gold — B1sTeam",
				"body":     "Chúc mừng! Bạn đã nâng cấp Locket Gold thành công bởi B1sTeam — Nguyễn Hoàng Bách · b1s.id.vn · @b1steam.",
				"imageURL": "https://raw.githubusercontent.com/ninhninhday0304/locketbackend/main/assets/welcome_banner_wide.jpg",
			},
		},
		"primary_button_title": "Xong",
		"campaign":             fmt.Sprintf("b1steam_gold_welcome_v4_%d", now),
		"start_at":             "2020-01-01T00:00:00",
		"end_at":               "2099-12-31T23:59:59",
		"use_local_time_zone":  true,
	}
	b, _ := json.Marshal(so)
	return string(b)
}

// FrameEntryFor — entry khung gửi cho Locket RC (name/group/url/premium).
func frameEntryFor(f Frame, _ string) map[string]any {
	return map[string]any{
		"id":      f.ID,
		"name":    f.Name,
		"group":   f.Group,
		"url":     f.URL,
		"premium": f.Premium,
	}
}

// WorkerPathOrName — trả worker_path (vd "/f/frame-12-gold") hoặc /f/<file>.
func (f Frame) WorkerPathOrName() string {
	if f.WorkerPath != "" {
		if strings.HasPrefix(f.WorkerPath, "/") {
			return strings.TrimPrefix(f.WorkerPath, "/")
		}
		return f.WorkerPath
	}
	if f.File != "" {
		return "f/" + f.File
	}
	return f.ID
}

// existingEntryString — đọc giá trị chuỗi của một entry (nếu có).
func existingEntryString(entries map[string]any, key string) string {
	switch v := entries[key].(type) {
	case string:
		return v
	case []any:
		if b, err := json.Marshal(v); err == nil {
			return string(b)
		}
	case map[string]any:
		if b, err := json.Marshal(v); err == nil {
			return string(b)
		}
	}
	return ""
}

// mergeFrameEntry — gộp catalog frame B1sTeam vào entry sẵn có.
func mergeFrameEntry(existing string, frames []Frame) string {
	merged := make([]Frame, 0, len(frames)+8)
	seen := make(map[string]bool, len(frames)+8)

	if existing != "" {
		var old []Frame
		if err := json.Unmarshal([]byte(existing), &old); err == nil {
			for _, f := range old {
				if f.ID == "" || seen[f.ID] {
					continue
				}
				seen[f.ID] = true
				merged = append(merged, f)
			}
		}
	}

	for _, f := range frames {
		if f.ID == "" || seen[f.ID] {
			continue
		}
		seen[f.ID] = true
		merged = append(merged, f)
	}

	b, err := json.Marshal(merged)
	if err != nil {
		return existing
	}
	return string(b)
}

// InjectFirebase — ép toàn bộ cờ Gold/VIP + merge catalog khung vào Remote Config.
//
// Mirrors the old on-device MITM injection 1:1 — same 327 real Locket entries
// ({entries:{flag:value}}) copied verbatim; these
// include camera//mic//captions/filters/frames keys and the B1sTeam branding.
// On top of that, we:
//  1. Set cache_ttl_seconds=0 to force the app to refetch after install
//  2. Set state=UPDATE and keep the numeric Firebase template version
//  3. Inject feature_gates (all premium gates → "enabled")
//  4. Inject upsell_features (all gates → false)
//  5. Merge the B1sTeam Kawaii frame catalog
//  6. feature_discovery_popup_config → B1sTeam Gold popup
//  7. Legacy: forceGoldParam for parameterGroups/parameters keys that look gold
func InjectFirebase(body []byte, catalog *FrameCatalog, workers []string) ([]byte, error) {
	return InjectFirebaseWithSettings(body, catalog, workers, nil)
}

func buildPopupWelcomeFromConfig(pw PopupWelcomeConfig, now int64) string {
	tagPill := pw.TagPill
	if tagPill == "" {
		tagPill = "LOCKET GOLD"
	}
	btnText := pw.ButtonText
	if btnText == "" {
		btnText = "Xong"
	}
	topTitle := pw.Subtitle
	if topTitle == "" {
		topTitle = pw.Title
	}
	so := map[string]any{
		"tag":          tagPill,
		"tag_gradient": true,
		"tag_style":    "gold_gradient",
		"title":        topTitle,
		"feature_set": []map[string]any{
			{
				"title":    pw.Title,
				"body":     pw.Body,
				"imageURL": pw.BannerURL,
			},
		},
		"primary_button_title": btnText,
		"campaign":             fmt.Sprintf("locketvps_welcome_%d", now),
		"start_at":             "2020-01-01T00:00:00",
		"end_at":               "2099-12-31T23:59:59",
		"use_local_time_zone":  true,
	}
	return toJSONString(so)
}

// slimCameraFilterConfig — bo cac ban sao day du cua danh muc (filters/remote_filters/
// filter_groups) vi app chi doc remoteFilters + filterGroups + pickerFilters.
// Payload RC truoc day 1.3MB (vuot han muc SDK) nen app bo luon ca bo config.

// capCameraFilterConfigForRC keeps entries["camera_filter_config"] compact under
// Firebase Remote Config's 512KB limit: preserves filterGroups, sheetFilters, pickerFilters,
// and compact dazz_* / custom remoteFilters while dropping duplicate snake_case arrays
// (full 550+ filter catalog with all aliases is still served on /getFilters).
func compactFilterForRC(rf map[string]any) (string, map[string]any) {
	if rf == nil {
		return "", nil
	}
	id := strings.TrimSpace(strVal(rf["id"]))
	if id == "" {
		id = strings.TrimSpace(strVal(rf["uid"]))
	}
	if id == "" {
		return "", nil
	}
	compact := map[string]any{
		"id":       id,
		"uid":      id,
		"name":     strVal(rf["name"]),
		"style":    strVal(rf["style"]),
		"type":     strVal(rf["type"]),
		"overlay":  rf["overlay"] == true,
		"unlocked": true,
		"free":     true,
	}
	if ft := strVal(rf["filterType"]); ft != "" {
		compact["filterType"] = ft
	}
	for _, k := range []string{"imageUrl", "iconUrl", "overlayImageUrl", "tintColor", "textColor"} {
		if s := strVal(rf[k]); s != "" {
			compact[k] = s
		}
	}
	if ic, ok := rf["icon"].(map[string]any); ok && ic != nil {
		miniIcon := map[string]any{}
		if u := strVal(ic["url"]); u != "" {
			miniIcon["url"] = u
		} else if u := strVal(ic["remoteImage"]); u != "" {
			miniIcon["url"] = u
		}
		if sf := strVal(ic["sfSymbol"]); sf != "" {
			miniIcon["sfSymbol"] = sf
		}
		if em := strVal(ic["emoji"]); em != "" {
			miniIcon["emoji"] = em
		}
		if len(miniIcon) > 0 {
			compact["icon"] = miniIcon
		}
	}
	return strings.ToLower(id), compact
}

// capCameraFilterConfigForRC keeps entries["camera_filter_config"] compact under
// Firebase Remote Config's budget while preserving active filterGroups and their
// referenced remoteFilters so categorized sheets render completely in the iOS app.
func capCameraFilterConfigForRC(raw string) string {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil || cfg == nil {
		return raw
	}
	delete(cfg, "remote_filters")
	delete(cfg, "filters")
	delete(cfg, "filter_groups")
	delete(cfg, "sheet_filters")
	delete(cfg, "picker_filters")

	byID := map[string]map[string]any{}
	allIDs := make([]string, 0, 320)
	for _, rf := range toMapSlice(cfg["remoteFilters"]) {
		k, mini := compactFilterForRC(rf)
		if k == "" || byID[k] != nil {
			continue
		}
		byID[k] = mini
		allIDs = append(allIDs, k)
	}

	rawGroups := toMapSlice(cfg["filterGroups"])
	if len(rawGroups) == 0 {
		rawGroups = toMapSlice(cfg["sheetFilters"])
	}
	cleanGroups := make([]map[string]any, 0, len(rawGroups))
	seenGrp := map[string]bool{}
	for _, g := range rawGroups {
		if g == nil {
			continue
		}
		gid := strings.TrimSpace(strVal(g["id"]))
		gKey := strings.ToLower(gid)
		if gKey != "" && seenGrp[gKey] {
			continue
		}
		fids := toStringSlice(g["filterIds"])
		if len(fids) == 0 {
			fids = toStringSlice(g["filter_ids"])
		}
		kept := make([]string, 0, len(fids))
		seenFID := map[string]bool{}
		for _, fid := range fids {
			lk := strings.ToLower(fid)
			if lk == "" || seenFID[lk] || byID[lk] == nil {
				continue
			}
			seenFID[lk] = true
			kept = append(kept, fid)
		}
		if len(kept) == 0 {
			continue
		}
		if gKey != "" {
			seenGrp[gKey] = true
		}
		ng := map[string]any{
			"id":        gid,
			"filterIds": kept,
			"unlocked":  true,
			"free":      true,
		}
		if t, ok := g["title"].(map[string]any); ok && t != nil {
			nt := map[string]any{}
			for k, v := range t {
				nt[k] = v
			}
			if _, hasEn := nt["en"]; !hasEn {
				for _, v := range nt {
					nt["en"] = v
					break
				}
			}
			ng["title"] = nt
		}
		cleanGroups = append(cleanGroups, ng)
	}

	// Build prioritized compact remoteFilters list under ~155KB budget so total RC stays safely below 450KB.
	const maxCFCBytes = 155000
	finalRemote := make([]map[string]any, 0, len(allIDs))
	included := map[string]bool{}
	addByKey := func(k string) {
		k = strings.ToLower(k)
		if k == "" || included[k] || byID[k] == nil {
			return
		}
		included[k] = true
		finalRemote = append(finalRemote, byID[k])
	}
	// Priority 1: Dazz, Custom User, and core Photobooth/Frames
	for _, k := range allIDs {
		if strings.HasPrefix(k, "dazz") || strings.HasPrefix(k, "user_") || strings.HasPrefix(k, "custom_") ||
			strings.HasPrefix(k, "c_") || strings.HasPrefix(k, "photobooth") ||
			k == "photoboot" || strings.HasPrefix(k, "pb_ripped") || strings.HasPrefix(k, "pb_denim") ||
			strings.HasPrefix(k, "pb_holo") || strings.HasPrefix(k, "pb_scrapbook") ||
			strings.HasPrefix(k, "pb_vintage") || k == "b1s_locketvip_shin_chan_ngay_nghi_khung_long_xanh" {
			addByKey(k)
		}
	}
	// Priority 2: Round-robin across every category group so no group is starved when capping tail
	groupIDLists := make([][]string, len(cleanGroups))
	maxGroupLen := 0
	for i, g := range cleanGroups {
		fids := toStringSlice(g["filterIds"])
		groupIDLists[i] = fids
		if len(fids) > maxGroupLen {
			maxGroupLen = len(fids)
		}
	}
	for slot := 0; slot < maxGroupLen; slot++ {
		for _, fids := range groupIDLists {
			if slot < len(fids) {
				addByKey(fids[slot])
			}
		}
	}
	for _, pid := range toStringSlice(cfg["pickerFilters"]) {
		addByKey(pid)
	}
	for _, k := range allIDs {
		addByKey(k)
	}

	// Trim trailing remoteFilters only if serialized camera_filter_config exceeds budget,
	// then prune filterGroups + pickerFilters to stay 100% consistent with remaining remoteFilters.
	cfg["remoteFilters"] = finalRemote
	cfg["filterGroups"] = cleanGroups
	cfg["sheetFilters"] = cleanGroups
	b, err := json.Marshal(cfg)
	for err == nil && len(b) > maxCFCBytes && len(finalRemote) > 48 {
		drop := len(finalRemote) / 8
		if drop < 16 {
			drop = 16
		}
		if len(finalRemote)-drop < 48 {
			drop = len(finalRemote) - 48
		}
		finalRemote = finalRemote[:len(finalRemote)-drop]
		alive := make(map[string]bool, len(finalRemote))
		for _, rf := range finalRemote {
			alive[strings.ToLower(strVal(rf["id"]))] = true
		}
		trimmedGroups := make([]map[string]any, 0, len(cleanGroups))
		for _, g := range cleanGroups {
			var kept []string
			for _, fid := range toStringSlice(g["filterIds"]) {
				if alive[strings.ToLower(fid)] {
					kept = append(kept, fid)
				}
			}
			if len(kept) == 0 {
				continue
			}
			ng := map[string]any{
				"id":        g["id"],
				"title":     g["title"],
				"filterIds": kept,
				"unlocked":  true,
				"free":      true,
			}
			trimmedGroups = append(trimmedGroups, ng)
		}
		cleanGroups = trimmedGroups
		var keptPicker []string
		for _, pid := range toStringSlice(cfg["pickerFilters"]) {
			if alive[strings.ToLower(pid)] {
				keptPicker = append(keptPicker, pid)
			}
		}
		cfg["remoteFilters"] = finalRemote
		cfg["filterGroups"] = cleanGroups
		cfg["sheetFilters"] = cleanGroups
		cfg["pickerFilters"] = keptPicker
		b, err = json.Marshal(cfg)
	}
	if err != nil {
		return raw
	}
	return string(b)
}

func capOverlayItemsForRC(raw string, maxBytes int, disableGIF bool) string {
	sections := parseOverlaySectionsSlice(raw)
	if disableGIF {
		sections = stripGIFOverlaysFromSections(sections)
	}
	if len(sections) == 0 {
		return raw
	}
	if maxBytes <= 0 {
		return raw
	}
	bFull, err := json.Marshal(sections)
	if err == nil && len(bFull) <= maxBytes {
		return string(bFull)
	}
	kept := make([]map[string]any, 0, len(sections))
	curBytes := 2 // "[]"
	for i, sec := range sections {
		sb, mErr := json.Marshal(sec)
		if mErr != nil {
			continue
		}
		// Always keep at least 15 sections (preserving General, GIFs, custom folders, VIP essentials)
		// and stop appending lower-priority static text sections once RC overlay budget is reached.
		if len(kept) >= 15 && curBytes+len(sb)+1 > maxBytes {
			continue
		}
		kept = append(kept, sec)
		curBytes += len(sb) + 1
		if i > 20 && curBytes > maxBytes {
			break
		}
	}
	out, err := json.Marshal(kept)
	if err != nil {
		return raw
	}
	return string(out)
}
func slimCameraFilterConfig(raw string) string {
	if raw == "" {
		return raw
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return raw
	}
	for _, k := range []string{"filters", "remote_filters", "filter_picker", "overlay_items"} {
		delete(m, k)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return string(b)
}

// InjectFirebaseWithSettings injects Gold flags, camera_filter_config, and catalog frames
// while honoring live Web Mẹ / Web Con (CTV) LocketSettings overrides.
func InjectFirebaseWithSettings(body []byte, catalog *FrameCatalog, workers []string, settings *GlobalLocketSettings) ([]byte, error) {
	return InjectFirebaseForUser(body, catalog, workers, settings, nil)
}

// InjectFirebaseForProfile applies Global/Tenant settings, JayTeam setgate, and per-user customizer profile overrides.
func InjectFirebaseForProfile(body []byte, catalog *FrameCatalog, workers []string, settings *GlobalLocketSettings, gate *GateDecision, profile *UserCustomProfile) ([]byte, error) {
	out, err := injectFirebaseForUserInner(body, catalog, workers, settings, gate, profile)
	if err != nil {
		return out, err
	}
	return LocalizeAssetURLs(out), nil
}

// injectFirebaseForUserInner applies Global/Tenant settings plus per-user JayTeam setgate / welcome rules.
func injectFirebaseForUserInner(body []byte, catalog *FrameCatalog, workers []string, settings *GlobalLocketSettings, gate *GateDecision, profile *UserCustomProfile) ([]byte, error) {
	root, err := decodeObject(body)
	if err != nil {
		return nil, err
	}

	var effective GlobalLocketSettings
	if settings != nil {
		effective = *settings
	} else {
		effective = DefaultLocketSettings().Global
	}
	var localGate GateDecision
	if gate != nil {
		localGate = *gate
	} else {
		localGate = GateDecision{AllowedGold: true, AllowedAI: effective.AICameraEnabled}
	}
	if profile != nil {
		profile.ApplyPerUserControlToSettingsAndGate(&effective, &localGate)
		settings = &effective
	} else if settings != nil {
		settings = &effective
	}
	gate = &localGate

	entries := childObject(root, "entries")
	if gate != nil && gate.GateBlocked {
		entries["cache_ttl_seconds"] = "0"
		entries["subscribed"] = "false"
		entries["is_gold"] = "false"
		entries["has_gold"] = "false"
		entries["ai_filters_enabled"] = "false"
		if gate.Popup != nil {
			entries["feature_discovery_popup_config"] = buildPopupWelcomeFromConfig(*gate.Popup, time.Now().Unix())
		}
		return json.Marshal(root)
	}

	// Preserve newer Locket 2.75.0+ upstream schemas/experiments before older static overlays run.
	preservedUpstream := map[string]any{}
	for k, v := range entries {
		s, ok := v.(string)
		if !ok || s == "" || s == "null" {
			continue
		}
		if k == "v2_refresh" || k == "capture_classification_config" || k == "functions_v2" ||
			k == "rollcall_banner_v2_config" ||
			k == "memory_notifications_config" || k == "widget_rewind_event" ||
			strings.HasPrefix(k, "flag_") || strings.HasPrefix(k, "android_flag_") ||
			strings.HasPrefix(k, "v2_") {
			preservedUpstream[k] = v
		}
	}
	// 1) Merge 327 entries thật của Locket (+ B1sTeam overlay) vào entries map.
	for k, v := range FirebaseRealEntries {
		if entries[k] == nil || entries[k] == "" {
			entries[k] = v
		} else if _, ok := entries[k].(string); ok {
			entries[k] = v // overwrite — B1sTeam wins
		}
	}

	// 1b) Overlay bổ sung từ RC bản A (224 key) — không ghi đè key B đã có.
	for k, v := range FirebaseExtraEntries {
		if cur, ok := entries[k]; !ok || cur == nil || cur == "" {
			entries[k] = v
		}
	}

	for k, v := range preservedUpstream {
		entries[k] = v
	}
	// 2) Force cache_ttl = 0 để app tự fetch ngay sau khi cài MITM.
	entries["cache_ttl_seconds"] = "0"
	entries["client_cache_ttl_sec"] = "0"

	// 2b) camera_filter_config ĐẦY ĐỦ (633KB — bundled). Thiếu nó thì app chỉ hiện Gold badge.
	entries["camera_filter_config"] = slimCameraFilterConfig(cameraFilterConfigJSON)
	// alias keys: app may read any of these spellings for the AI-look button and Dazz cam
	for _, k := range []string{"look_at_me_enabled", "lookatme_enabled", "look_at_me", "camera_look_at_me_enabled",
		"look_at_me_filter_enabled", "look_at_me_camera_enabled",
		"sparkle_enabled", "ai_sparkle_enabled", "camera_sparkle_enabled", "selfie_camera_enabled",
		"dazzcam_enabled", "dazz_enabled", "camera_dazz_enabled", "dazz_cam_presets_enabled", "dazz_camera_enabled", "dazz_filters_enabled", "dazz_presets_enabled", "disposable_camera_enabled", "retro_camera_enabled", "film_camera_enabled", "camera_presets_enabled", "camera_modes_enabled"} {
		entries[k] = "true"
	}
	entries["celebrity_filter_config"] = `{"celebrityUid":"locket_admin_custom","cameraFilterConfig":{"remoteFilters":[],"filterGroups":[],"pickerFilters":[],"sheetFilters":[],"showFilterButton":true,"show_filter_button":true,"sheetEnabled":true,"sheet_enabled":true,"allowsCustomFilters":true,"allows_custom_filters":true,"all_filters_free":true,"is_subscriber":true,"unlocked":true,"allow_saving_all":true}}`
	entries["celebrity_camera_filter_config"] = entries["celebrity_filter_config"]
	entries["filter_enabled"] = "true"
	entries["camera_filter"] = "enabled"
	entries["camera_filters"] = "enabled"
	entries["camera_filter_sheet"] = "enabled"
	entries["camera_filter_generation"] = "enabled"
	entries["camera_filter_pack"] = "enabled"
	entries["camera_themes"] = "enabled"
	entries["camera_theme_sheet"] = "enabled"
	entries["camera_themes_profile_menu"] = "true"
	entries["gold_camera_themes"] = "true"
	entries["gold_camera_themes_profile_menu"] = "true"
	entries["camera_filter_sheet_enabled"] = "true"
	entries["camera_filter_picker_enabled"] = "true"
	entries["camera_filter_sheet_selection_enabled"] = "true"
	entries["sheet_filters_selectable"] = "true"
	entries["ai_filters_enabled"] = "true"
	entries["camera_ai_filters_enabled"] = "true"
	entries["face_filters_enabled"] = "true"
	entries["ai_styles_enabled"] = "true"
	entries["likeness_creation_enabled"] = "true"
	entries["unlocked_filters"] = "true"

	// 3) JSON lồng nhau — caption / overlay / camera / upsell / streak/paywall / RC.
	entries["overlays_v2_config"] = buildOverlaysV2Config()
	entries["overlay_dynamic_captions"] = buildOverlayDynamicCaptions()
	entries["paywall_presentation_config"] = buildPaywallPresentationConfig()
	entries["upsell_features"] = buildUpsellFeatures()
	entries["camera_video_recording"] = buildCameraVideoRecording()
	entries["streak_config"] = buildStreakConfig()
	entries["feature_gates"] = buildPremiumGates()

	// 4) Popup branding + live settings overrides (JayTeam-style Locket Settings).
	entries["feature_discovery_popup_config"] = buildPopupWelcome(time.Now().Unix())
	if settings != nil {
		if !settings.AICameraEnabled {
			entries["ai_filters_enabled"] = "false"
			entries["camera_ai_filters_enabled"] = "false"
			entries["ai_camera_enabled"] = "false"
		} else {
			entries["ai_camera_enabled"] = "true"
			entries["enable_ai_filters"] = "true"
			entries["ai_moment_generation_enabled"] = "true"
			if settings.AIDailyQuota > 0 {
				entries["ai_quota_daily_limit"] = fmt.Sprintf("%d", settings.AIDailyQuota)
			}
		}
		if !settings.Video60sEnabled {
			delete(entries, "camera_video_recording")
		}
		if !settings.LongCaptionsEnabled {
			entries["long_captions"] = "false"
		}
		if !settings.StreakRecovery {
			delete(entries, "streak_config")
		}
		// 4a-bis) Map toggle panel -> dung ten key RC that ma app doc (truoc day panel
		// bat nhung RC van giu gia tri cu nen app khong thay gi thay doi).
		b2s := func(b bool) string {
			if b {
				return "true"
			}
			return "false"
		}
		entries["long_captions"] = b2s(settings.LongCaptionsEnabled)
		entries["gold_badge_in_profile_menu"] = b2s(settings.GoldBadgeEnabled)
		entries["custom_badge_enabled"] = b2s(settings.GoldBadgeEnabled)
		entries["streak_recovery"] = b2s(settings.StreakRecovery)
		entries["tag_mention_enabled"] = b2s(settings.TagMentionEnabled)
		entries["can_record_60s_video"] = b2s(settings.Video60sEnabled)
		entries["can_record_30s_video"] = b2s(settings.Video60sEnabled)
		entries["longer_video"] = b2s(settings.Video60sEnabled)
		entries["longer_camera_roll_videos_enabled"] = b2s(settings.Video60sEnabled)
		entries["remove_ads"] = b2s(settings.RemoveAds)
		if settings.RemoveAds {
			entries["history_ads_mode"] = "off"
			entries["history_ads_max_requests_per_minute"] = "0"
		}
		if settings.PopupWelcome.Enabled {
			entries["feature_discovery_popup_config"] = buildPopupWelcomeFromConfig(settings.PopupWelcome, time.Now().Unix())
		} else {
			delete(entries, "feature_discovery_popup_config")
		}
	}
	if gate != nil {
		if !gate.AllowedAI {
			entries["ai_filters_enabled"] = "false"
			entries["camera_ai_filters_enabled"] = "false"
			entries["ai_camera_enabled"] = "false"
		}
		if gate.Popup != nil && gate.Popup.Enabled {
			entries["feature_discovery_popup_config"] = buildPopupWelcomeFromConfig(*gate.Popup, time.Now().Unix())
		} else if gate.Popup != nil && !gate.Popup.Enabled {
			delete(entries, "feature_discovery_popup_config")
		}
	}

	// 4b) Apply the 3 independent beta feature flags (Dazz Cam, RV Map, Tag Mention).
	effective.AICameraEnabled = effective.AICameraEnabled && gate.AllowedAI
	ApplyTommmPackToRCEntries(entries, &effective)
	if profile != nil {
		if curOI, ok := entries["overlay_items"].(string); ok && curOI != "" {
			entries["overlay_items"] = profile.MergeOverlaySections(curOI)
		}
	}
	ApplyFeatureFlagsToRCEntries(entries, &effective)
	if profile != nil {
		if rawCFC, ok := entries["camera_filter_config"].(string); ok && rawCFC != "" {
			if cFilters, cGroups, cIDs := profile.CustomFilterEntries(); len(cFilters) > 0 {
				var cfg map[string]any
				if json.Unmarshal([]byte(rawCFC), &cfg) == nil && cfg != nil {
					for _, lk := range []string{"pickerFilters", "picker_filters"} {
						cfg[lk] = mergeUniqueStrings(cIDs, toStringSlice(cfg[lk]))
					}
					cfg["remoteFilters"] = append(cFilters, toMapSlice(cfg["remoteFilters"])...)
					grps := append(cGroups, toMapSlice(cfg["filterGroups"])...)
					setFilterGroups(cfg, grps)
					if b, err := json.Marshal(cfg); err == nil {
						entries["camera_filter_config"] = string(b)
					}
				}
			}
		}
	}
	if rawCFC, ok := entries["camera_filter_config"].(string); ok && rawCFC != "" {
		entries["camera_filter_config"] = capCameraFilterConfigForRC(rawCFC)
	}
	entries["activity_bar_enabled"] = "true"
	entries["moment_views_v2"] = "true"
	entries["record_moment_views"] = "true"
	entries["time_travel_rewind_v2_enabled"] = "true"
	entries["calendar_delete_moment_enabled"] = "true"
	entries["music_caption_enabled"] = "true"
	entries["link_caption_link_enabled"] = "true"
	entries["conversations_enabled"] = "true"
	entries["android_conversations_enabled"] = "true"
	entries["messages_integration"] = "true"
	entries["fetch_moments_in_conversation"] = "true"
	entries["widget_stale_state_enabled"] = "true"
	entries["widget_badge_enabled"] = "true"
	entries["widget_badge_v2"] = "true"
	entries["custom_profile_pics"] = "true"
	entries["signup_custom_profile_picture"] = "true"
	entries["gold_since_badge"] = "true"
	entries["share_history_prompt_enabled"] = "true"
	entries["share_history_config"] = `{"prompt_enabled":true,"fetching_enabled":true}`

	// 4c) Locket 2.75.0+ full beta flags (following filter-unlock flow: aliases + feature_gates + feature_gates_override)
	betaTrueKeys := []string{
		"beta_features_enabled", "betaFeaturesEnabled", "join_testflight_enabled",
		"debug_section_in_profile_menu", "debug_menu", "debug_menu_enabled", "developer_mode", "developer_mode_enabled",
		"liquid_glass_navigation_enabled", "caption_interaction_tips_enabled",
		"profile_menu_v2_enabled", "custom_profile_pics", "profile_badge_visible",
		"live_photos_enabled", "live_photos_capture", "live_photos_video", "live_photos_viewing", "live_photos_catch_up",
		"livePhotos", "livePhotosEnabled",
		"camera_viewfinder_controls", "camera_viewfinder_controls_enabled", "cameraViewfinderControls",
		"fps_60", "fps_60_enabled", "fps60",
		"camera_hdr", "camera_hdr_enabled", "camera_stabilization", "camera_stabilization_enabled",
		"ultra_wide", "ultra_wide_enabled", "telephoto", "telephoto_enabled",
		"video_15s_enabled", "video_30s_enabled", "video_45s_enabled",
		"groups_enabled", "group_contact_invites_enabled", "groups_onboarding_accept_invite_preview_enabled",
		"conversations_enabled", "messages_integration", "chat_reactions_enabled", "moment_reactions_v2",
		"conversation_reactions", "typing_indicators_enabled", "unsend_message_enabled", "reply_prototype_enabled",
		"reply_moment_photo_enabled", "reply_photo_enabled", "chat_photo_reply_enabled",
		"reply_with_photo", "reply_with_photo_enabled", "replyWithPhotoEnabled", "reply_photo",
		"moment_photo_reply", "moment_photo_reply_enabled", "moment_reply_photo_enabled",
		"photo_reply_enabled", "photo_replies_enabled", "chat_media_reply_enabled",
		"chat_image_reply_enabled", "conversation_photo_reply_enabled",
		"reply_moment_with_photo_enabled", "reply_with_camera_enabled",
		"conversation_drafts_enabled", "fetch_moments_in_conversation", "moments_in_conversation_enabled",
		"catch_up_enabled", "catch_up_show_nav_bar", "private_moments_enabled",
		"time_travel_rewind_v2_enabled", "calendar_rewind_enabled", "calendar_delete_moment_enabled",
		"locket_yearbook_story_sharing_encouraged",
		"moment_views_enabled", "moment_views_v2", "record_moment_views", "notify_moment_views",
		"get_moment_views_as_cloud_function",
		"ghost_mode", "ghost_mode_enabled", "stealth_views", "stealth_views_enabled",
		"incognito_views", "incognito_views_enabled",
		"activity_bar_enabled", "journal_activity_bar_enabled",
		"streak_freeze_enabled", "streak_shields_enabled", "unlimited_streak_restores_enabled", "streak_reminders",
		"holiday_effects_enabled", "holiday_effects_gate", "holiday_filters_enabled", "holiday_moments_enabled",
		"camera_filter_holidays_enabled", "can_view_holiday_effects", "view_holiday_moments",
		"photos_of_you_gate", "photos_of_you_enabled", "join_community_enabled",
		"widget_badge_enabled", "widget_badge_v2", "widget_last_sent_indicator",
		"live_activity_onboarding", "register_live_activity_push_to_start_token", "notification_preferences_live_activities",
		"custom_filters_unlocked", "unlimited_custom_filters",
		"photobooth", "photobooth_enabled", "pip_enabled",
		"app_icon_picker_enabled", "app_icons_enabled", "lunar_new_year_app_icon_enabled",
		"send_to_self", "send_to_self_enabled", "allow_self_moment", "self_moment", "self_moment_enabled", "self_post_enabled", "private_moments_self",
		"custom_overlay_items_enabled", "custom_titles_enabled", "title_customization_enabled", "caption_customization_enabled",
		"overlay_suggestions_enabled", "caption_suggestions_enabled",
		"rollcall_tag_friends_enabled", "rollcall_tagging_enabled", "rollcall_tap_to_tag",
		"is_gold_user", "user_is_gold", "gold_user", "gold_active", "is_us_user",
	}
	for _, k := range betaTrueKeys {
		entries[k] = "true"
	}
	entries["groups_feature_mode"] = "enabled"
	entries["chat_hyperlink_enabled_mode"] = "always_enabled"
	entries["live_photos"] = `{"capture":true,"video":true,"viewing":true,"catch_up":true,"widget_looping_mode":"never"}`
	entries["country_code"] = "US"
	entries["region_code"] = "US"
	entries["friend_limit_mode"] = "0"
	entries["capture_classification_config"] = `{"detection":true,"debug_caption":true,"expanded_sheet_legacy_support":true,"display_reaction_suggestions":true}`
	dynAllow := buildOverlayDynamicCaptions()
	entries["overlay_dynamic_captions"] = dynAllow
	entries["ios_overlay_items_enabled"] = dynAllow
	entries["overlay_items_enabled"] = dynAllow
	entries["android_overlay_dynamic_captions"] = dynAllow
	entries["android_overlay_items_enabled"] = dynAllow
	entries["overlay_navigator_enabled"] = "true"
	entries["android_rollcall_banner_config"] = `{"display_mode":"active","recurring_schedule":null,"profile_always":true}`
	entries["overlay_holiday_captions"] = buildActiveOverlayHolidayCaptions()
	entries["rollcall_badge_refresh_config"] = `{"ttl":{"sunday":0,"monday":7200,"tuesday":7200,"wednesday":7200,"thursday":7200,"friday":7200,"saturday":7200},"disabled_days":[]}`
	entries["rollcall_banner_config"] = `{"display_mode":"active","start_at":"2020-01-01T00:00:00Z","end_at":"2099-12-31T23:59:59Z","recurring_schedule":{"start_day":"monday","start_time":{"hour":0,"minute":0},"end_day":"sunday","end_time":{"hour":23,"minute":59},"time_zone":"UTC"}}`
	entries["max_file_size"] = "104857600"
	entries["widget_frame_styles"] = `["royal_gold_vip","verified_blue_vip","gold_luxury","classic"]`
	entries["seasonal_frames_config"] = `{"enabled":true,"auto_rotate":false,"override_default":true,"current_season_theme":"royal_gold_vip"}`
	entries["widget_frames_config"] = `{"enabled":true,"allow_custom_frames":true,"unlock_all_styles":true,"default_style":"royal_gold_vip","styles":[{"id":"royal_gold_vip","name":"👑 VIP Royal Gold","border_style":"ornate_gold","crown_badge":true,"badge_text":"VIP","corner_radius":28,"glow_effect":true,"glow_color":"#FFD700","overlay_asset":"royal_crown_frame"},{"id":"verified_blue_vip","name":"💎 Tích Xanh Verified VIP","border_style":"ornate_gold","crown_badge":true,"badge_text":"VERIFIED","corner_radius":28,"glow_effect":true,"glow_color":"#1D9BF0","overlay_asset":"https://locketgoldletuan.click/cdn/locket_gold.jpg"}]}`
	entries["history_ads_mode"] = "off"
	entries["history_ads_prefetch_count"] = "0"
	entries["history_ads_nimbus_interceptors"] = "[]"
	entries["history_ads_nimbus_formats"] = "[]"

	// Build unified feature_gates (strings) AND feature_gates_override (booleans per Swift Decodable) together.
	unifiedGates := buildUnifiedBetaGates(&effective)
	if profile != nil {
		unifiedGates = profile.ApplyUITogglesToRC(entries, unifiedGates)
	}
	entries["feature_gates"] = unifiedGates
	entries["feature_gates_override"] = buildFeatureGatesOverride(unifiedGates)
	gatedOff := map[string]bool{}
	if !effective.DazzCamEnabled {
		gatedOff["dazz"] = true
	}
	if !effective.RVMapEnabled {
		gatedOff["rv"] = true
		gatedOff["review"] = true
		gatedOff["location"] = true
	}
	if !effective.TagMentionEnabled {
		gatedOff["tag"] = true
		gatedOff["mention"] = true
	}
	if !effective.AICameraEnabled {
		gatedOff["ai"] = true
	}
	if profile != nil {
		flags := profile.UIFlags
		if !flags.SendToSelf {
			gatedOff["self"] = true
		}
		if !flags.LivePhotos {
			gatedOff["live"] = true
		}
		if !flags.ChatPhotoReply {
			gatedOff["reply"] = true
		}
		if !flags.OverlaysRVTag {
			gatedOff["tag"] = true
			gatedOff["overlay"] = true
		}
		if !flags.CamV2 {
			gatedOff["cam"] = true
		}
		if !flags.RollcallProfile {
			gatedOff["rollcall"] = true
		}
		if !flags.BetaFeatures {
			gatedOff["beta"] = true
		}
	}
	applyCamUIAutoDiscovery(entries, gatedOff)
	// Re-apply explicit switch gates after auto-discovery so user/admin OFF flags stay authoritative.
	if !effective.AICameraEnabled {
		entries["ai_filters_enabled"] = "false"
		entries["camera_ai_filters_enabled"] = "false"
		entries["ai_camera_enabled"] = "false"
	}
	if !effective.DazzCamEnabled {
		entries["dazz_cam_enabled"] = "false"
		entries["dazz_cam"] = "false"
		entries["camera_styles_enabled"] = "false"
		entries["camera_style_entry"] = "false"
		entries["camera_style_library"] = "false"
		for _, k := range nativeCameraStyleKeys {
			entries[k] = "false"
		}
	}
	if !effective.RVMapEnabled {
		entries["rv_map_enabled"] = "false"
	}
	if !effective.TagMentionEnabled {
		entries["tag_mention_enabled"] = "false"
	}
	if curOI, ok := entries["overlay_items"].(string); ok && curOI != "" {
		entries["overlay_items"] = capOverlayItemsForRC(curOI, 68000, profile != nil && profile.HasDisabledFeature("caption_gif"))
	}
	// 5) Catalog khung (150 khung — raw GitHub) + xoay vòng widget mỗi ngày 1 khung.
	if catalog != nil && len(catalog.Frames) > 0 {
		// Catalog → URL raw GitHub (verified 200, không qua worker).
		b1sCatalog := make([]map[string]any, 0, len(catalog.Frames))
		b1sURLs := make([]string, 0, len(catalog.Frames))
		slimFrames := make([]map[string]any, 0, len(catalog.Frames))
		for _, f := range catalog.Frames {
			b1sCatalog = append(b1sCatalog, frameEntryFor(f, ""))
			if f.URL != "" {
				b1sURLs = append(b1sURLs, f.URL)
			}
			slimFrames = append(slimFrames, map[string]any{
				"id":   f.ID,
				"name": f.Name,
				"url":  f.URL,
			})
		}

		// Xoay vòng 8 khung đẹp theo ngày (UTC day-of-year mod 8) hoặc dùng khung do Admin/CTV chọn.
		daily := DailyWidgetFrame(catalog.Frames)
		if settings != nil && settings.WidgetFrameID != "" && settings.WidgetFrameID != "daily" {
			for _, f := range catalog.Frames {
				if strings.EqualFold(f.ID, settings.WidgetFrameID) {
					daily = f
					break
				}
			}
		}
		dailyURL := daily.URL
		if profile != nil {
			if cu := profile.ActiveWidgetFrameURL(catalog); cu != "" {
				dailyURL = cu
				if profile.WidgetFrameID != "" {
					daily.ID = profile.WidgetFrameID
				} else {
					daily.ID = "custom_user_widget"
				}
			}
		}

		entries["b1s_frame_catalog"] = toJSONString(b1sCatalog)
		entries["b1s_frame_urls"] = toJSONString(b1sURLs)
		entries["camera_frame_config"] = toJSONString(map[string]any{
			"enabled":   true,
			"default":   daily.ID,
			"placement": "above",
			"frames":    slimFrames,
		})
		frameEvent := map[string]any{
			"uid":                 "b1steam_frame_event",
			"url":                 dailyURL,
			"placement":           "above",
			"use_local_time_zone": true,
			"start_at":            "2020-01-01T00:00:00",
			"end_at":              "2099-12-31T23:59:59",
		}
		entries["photo_frame_event"] = toJSONString(frameEvent)
		entries["widget_frame_event"] = toJSONString(frameEvent)
		ids := make([]string, 0, len(catalog.Frames))
		for _, f := range catalog.Frames {
			ids = append(ids, f.ID)
		}
		entries["custom_widget_frames_config"] = toJSONString(ids)
		if curWFC, _ := entries["widget_frames_config"].(string); curWFC == "" || strings.HasPrefix(curWFC, "[") {
			entries["widget_frames_config"] = toJSONString(ids)
		}
	}

	root["entries"] = entries

	// Top-level flags + branding.
	root["vip"] = true
	root["is_gold"] = true
	root["enable_gold"] = true
	root["Attention"] = FirebaseAttentionMessage
	// Bo moi truong loi cua upstream (403/4xx) - giu lai la SDK coi la fetch that bai.
	delete(root, "error")
	delete(root, "code")
	delete(root, "message")
	root["state"] = "UPDATE"
	version, _ := root["templateVersion"].(string)
	if _, tvErr := strconv.ParseUint(strings.TrimSpace(version), 10, 64); tvErr != nil {
		root["templateVersion"] = "0"
	}

	// legacy parameters/parameterGroups (khi app refactor sang format khác)
	if params := childObject(root, "parameters"); len(params) > 0 {
		for name, p := range params {
			forceLegacyParam(name, p)
		}
		root["parameters"] = params
	}
	if groups := childObject(root, "parameterGroups"); len(groups) > 0 {
		for name, g := range groups {
			gObj, ok := g.(map[string]any)
			if !ok {
				continue
			}
			params := childObject(gObj, "parameters")
			for pName, p := range params {
				forceLegacyParam(pName, p)
			}
			gObj["parameters"] = params
			groups[name] = gObj
		}
		root["parameterGroups"] = groups
	}

	return json.Marshal(root)
}

// forceLegacyParam — ép mọi cờ gold/premium/ads/unlimited trong format cũ.
func forceLegacyParam(name string, p any) {
	po, ok := p.(map[string]any)
	if !ok {
		return
	}
	if !isLegacyGoldParam(name) {
		return
	}
	def, _ := po["defaultValue"].(map[string]any)
	val := ""
	if def != nil {
		if s, ok := def["value"].(string); ok {
			val = s
		}
	}
	if isNumericLiteral(val) {
		po["defaultValue"] = map[string]any{"value": "999999"}
		return
	}
	po["defaultValue"] = map[string]any{"value": "true"}
}

// isNumericLiteral — chuỗi toàn chữ số (hoặc dấu trừ + chữ số).
func isNumericLiteral(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[0] == '-' {
		i++
	}
	if i >= len(s) {
		return false
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// toJSONString — marshal + string (dùng cho entries values là JSON lồng).
func toJSONString(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// FrameCatalog alias (compat với code cũ dùng Frame struct trực tiếp).
type FrameCatalogCompat = FrameCatalog

// InjectFirebaseForUser — bọc ngoài để localize URL asset (thay raw.githubusercontent bằng host riêng).
func InjectFirebaseForUser(body []byte, catalog *FrameCatalog, workers []string, settings *GlobalLocketSettings, gate *GateDecision) ([]byte, error) {
	return InjectFirebaseForProfile(body, catalog, workers, settings, gate, nil)
}

// FirebaseInstanceID doc app_instance_id tu body RC fetch de log theo tung may.
func FirebaseInstanceID(body []byte) string {
	var probe struct {
		A string `json:"app_instance_id"`
		B string `json:"appInstanceId"`
		C string `json:"installation_id"`
		D string `json:"installationId"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return ""
	}
	for _, v := range []string{probe.A, probe.B, probe.C, probe.D} {
		if v != "" {
			return v
		}
	}
	return ""
}

// buildUnifiedBetaGates emits both snake_case and camelCase feature gates for
// Locket 2.75.0+ filter + beta systems, respecting live Admin/CTV settings.
func buildUnifiedBetaGates(eff *GlobalLocketSettings) string {
	m := make(map[string]string, len(FirebasePremiumGates)+48)
	for _, g := range FirebasePremiumGates {
		m[g] = "enabled"
	}
	extraBeta := []string{
		// Filters / Dazz / Camera Pro & 13 Native Live Camera Styles
		"camera_viewfinder_controls", "cameraViewfinderControls",
		"camera_theme", "cameraTheme", "camera_themes", "gold_camera_themes",
		"camera_styles", "cameraStyles", "camera_styles_enabled",
		"camera_style_entry", "camera_style_library",
		"camera_filter", "camera_filters", "camera_filter_selection", "filter_selection",
		"filter_studio", "camera_filter_button", "filter_button",
		"dazz", "dazzcam", "dazz_cam", "dazzCam", "dazz_cam_enabled", "dazz_enabled",
		"dazz_filters", "dazz_presets", "disposable_camera", "retro_camera", "film_camera",
		"camera_presets", "camera_modes", "ai_looks", "aiLooks", "look_at_me", "lookAtMe",
		"fps_60", "fps60", "camera_hdr", "cameraHdr", "camera_stabilization", "cameraStabilization",
		"ultra_wide", "ultraWide", "telephoto", "srgb", "lanczos",
		// Live Photos
		"live_photos", "livePhotos", "live_photo", "live_photos_capture",
		"live_photos_video", "live_photos_viewing", "live_photos_catch_up",
		// RV Map & Dynamic Titles / Captions
		"rv_map", "rvMap", "map_caption", "mapCaption", "review_caption", "reviewCaption",
		"location_overlay", "locationOverlay", "overlay_navigator", "overlayNavigator",
		"overlays_v2", "overlaysV2", "dynamic_captions", "dynamicCaptions",
		"dynamic_titles", "dynamicTitles", "dynamic_title", "dynamic_overlays",
		"animated_captions", "smart_captions", "caption_suggestions", "overlay_suggestions",
		"overlay_recommendations", "status_captions", "caption_interaction_tips", "captions", "long_captions",
		"music_caption", "musicCaption", "link_caption", "linkCaption", "weather_caption", "poll_caption",
		// Tag Mention & Rollcall
		"tag_mention", "tagMention", "tag_friends", "tagFriends", "tag_friend",
		"friend_tagging", "moment_tagging", "caption_mentions", "mention", "mentions",
		"rollcall", "rollcall_comment_actions", "rollcallCommentActions",
		"rollcall_profile_button", "rollcallProfileButton", "rollcall_prompt_export_after_share",
		"rollcall_tap_to_tag", "rollcallTapToTag", "rollcall_tag_friends", "rollcall_tagging", "rollcall_memories_streaks",
		// Groups / Chat / Photo Reply / Reactions v2 / Catch-Up
		"groups", "groupsEnabled", "group_contact_invites", "groups_onboarding",
		"conversations", "conversationsEnabled", "messages_integration",
		"chat_reactions", "moment_reactions_v2", "conversation_reactions",
		"typing_indicators", "unsend_message", "reply_prototype",
		"reply_moment_photo", "replyMomentPhoto", "chat_photo_reply",
		"reply_with_photo", "replyWithPhoto", "reply_photo", "replyPhoto",
		"moment_photo_reply", "moment_reply_photo", "photo_reply", "photo_replies",
		"chat_media_reply", "chat_image_reply", "conversation_photo_reply",
		"reply_moment_with_photo", "reply_with_camera",
		"conversation_drafts", "chat_hyperlinks", "fetch_moments_in_conversation",
		"catch_up", "catchUp", "send_to_self", "sendToSelf", "self_moment", "selfMoment", "allow_self_moment", "private_moments_self",
		"private_mode", "private_moments", "viewer_mode", "close_friends",
		// Rewind / Views / Ghost / Journal / Streaks / Holiday / Widget / Beta UI
		"time_travel_rewind", "time_travel_rewind_v2", "timeTravelRewind",
		"calendar_rewind", "calendarRewind", "calendar_delete_moment",
		"locket_yearbook", "yearbook", "year_in_review", "past_moments", "view_all_history",
		"locket_views", "moment_views", "moment_views_v2", "record_moment_views", "notify_moment_views",
		"ghost_mode", "ghostMode", "stealth_views", "stealthViews", "incognito_views", "incognitoViews",
		"activity_bar", "journal_activity_bar", "streak_recovery", "streakRecovery",
		"streaks", "streak", "streak_visualizations", "streak_badge", "streak_freeze", "streak_shields",
		"holiday_effects", "holidayEffects", "holiday_effects_gate", "holiday_filters",
		"holiday_moments", "holidayMoments", "view_holiday_moments", "can_view_holiday_effects",
		"seasonal_effects", "seasonal_frames", "photos_of_you", "photos_of_you_gate", "photosOfYou",
		"custom_widget_frames", "customWidgetFrames", "widget_badge", "widget_badge_v2",
		"live_activities", "live_activity_onboarding", "photobooth", "pip",
		"beta_features", "betaFeatures", "debug_section_in_profile_menu", "debug_menu", "debugMenu", "developer_mode", "developerMode", "liquid_glass_navigation", "liquidGlassNavigation", "join_testflight", "profile_menu_v2",
		"custom_profile_pics", "verified_badge", "celebrity_inbox", "join_community", "user_data_export",
	}
	for _, g := range extraBeta {
		m[g] = "enabled"
	}
	for _, g := range nativeCameraStyleKeys {
		m[g] = "enabled"
	}
	if eff != nil {
		if !eff.DazzCamEnabled {
			for _, k := range []string{"dazz", "dazzcam", "dazz_cam", "dazzCam", "dazz_cam_enabled", "dazz_enabled", "dazz_filters", "dazz_presets", "disposable_camera", "retro_camera", "film_camera", "camera_styles", "cameraStyles", "camera_styles_enabled", "camera_style_entry", "camera_style_library"} {
				m[k] = "disabled"
			}
			for _, k := range nativeCameraStyleKeys {
				m[k] = "disabled"
			}
		}
		if !eff.RVMapEnabled {
			for _, k := range []string{"rv_map", "rvMap", "map_caption", "mapCaption", "review_caption", "reviewCaption", "location_overlay", "locationOverlay"} {
				m[k] = "disabled"
			}
		}
		if !eff.TagMentionEnabled {
			for _, k := range []string{"tag_mention", "tagMention", "tag_friends", "tagFriends", "tag_friend", "friend_tagging", "moment_tagging", "caption_mentions", "mention", "mentions", "rollcall_tap_to_tag", "rollcallTapToTag", "rollcall_tag_friends", "rollcall_tagging"} {
				m[k] = "disabled"
			}
		}
		if !eff.AICameraEnabled {
			for _, k := range []string{"ai_filter", "ai_filters", "ai_looks", "aiLooks", "ai_generation", "create_look", "create_looks", "generative_ai", "generative_filters"} {
				m[k] = "disabled"
			}
		}
		if !eff.Video60sEnabled {
			for _, k := range []string{"longer_video", "longer_videos", "can_record_60s_video", "can_upload_60s_video", "video_60s", "fps_60", "fps60"} {
				m[k] = "disabled"
			}
		}
		if !eff.LongCaptionsEnabled {
			m["long_captions"] = "disabled"
		}
		if !eff.StreakRecovery {
			for _, k := range []string{"streak_recovery", "streakRecovery", "streak_freeze", "streak_shields", "unlimited_streak_restores"} {
				m[k] = "disabled"
			}
		}
		if !eff.CustomWidgetFrames {
			for _, k := range []string{"custom_widget_frames", "customWidgetFrames"} {
				m[k] = "disabled"
			}
		}
		if !eff.RemoveAds {
			m["remove_ads"] = "disabled"
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// buildFeatureGatesOverride converts string feature_gates into a boolean map
// ([String: Bool] expected by Locket iOS feature_gates_override decoder).
func buildFeatureGatesOverride(gateJSON string) string {
	strMap := map[string]string{}
	if gateJSON != "" {
		_ = json.Unmarshal([]byte(gateJSON), &strMap)
	}
	out := make(map[string]bool, len(strMap)+8)
	for k, v := range strMap {
		out[k] = strings.EqualFold(strings.TrimSpace(v), "enabled") || strings.EqualFold(strings.TrimSpace(v), "true")
	}
	return toJSONString(out)
}

// applyCamUIAutoDiscovery ports Locket_CamUI.js (auto-discovery + experiment weight forcing)
// across all nested JSON/boolean RC entries while preserving NO_GO lists and explicit OFF switches.
func applyCamUIAutoDiscovery(entries map[string]any, gatedOff map[string]bool) {
	if entries == nil {
		return
	}
	noGoKeys := func(k string) bool {
		lk := strings.ToLower(k)
		if lk == "camera_filter_config" || lk == "remote_filters" || lk == "remotefilters" ||
			lk == "picker_filters" || lk == "pickerfilters" || lk == "upsell_features" ||
			lk == "overlay_items" || lk == "rollcall_confirm_skip_tagging" ||
			lk == "friend_limit_mode" || lk == "show_friend_limit_on_cam" ||
			lk == "friend_limit_geo_override" || lk == "country_code" || lk == "region_code" {
			return true
		}
		for _, p := range []string{
			"history_ad", "sentry_", "paywall_", "upload_main", "upload_use_heif",
			"hide_", "show_no_friends", "share_history", "android_subscribe",
			"flag_", "android_flag_", "v2_refresh", "functions_v2", "onboarding_contact",
			"amplitude_", "firestore_amplitude", "image_fetch_logging", "log_opened",
			"prompt_contacts_on_search", "prompt_friend_request", "sign_up_prompt",
			"use_directed_invite", "use_invite_links_for_temp", "pad_server_",
			"widget_stale_state", "widget_last_sent", "streak_reminders", "join_community",
			"require_gold", "requires_gold", "gold_only", "is_gold_required",
		} {
			if strings.HasPrefix(lk, p) || strings.Contains(lk, p) {
				return true
			}
		}
		return false
	}
	isBlockedByGate := func(name string) bool {
		if len(gatedOff) == 0 {
			return false
		}
		ln := strings.ToLower(name)
		for gateWord := range gatedOff {
			if strings.Contains(ln, gateWord) {
				return true
			}
		}
		return false
	}
	isUICatOrFlag := func(key, subPath string) bool {
		lk := strings.ToLower(key)
		for _, bad := range []string{
			"disable", "locked", "require", "block", "deny", "hidden_", "_hidden",
			"paywall", "limit", "ban", "logging", "reverse_", "rollback", "skip",
			"stale", "upsell", "heif", "reengagement", "survey", "error", "debug_caption",
		} {
			if strings.Contains(lk, bad) {
				return false
			}
		}
		ln := strings.ToLower(subPath)
		for _, w := range []string{
			"camera", "capture", "lens", "digicam", "point_shoot", "film_", "35mm", "golden",
			"booth", "tarot", "gieo", "fortune", "oracle", "zoom", "ultra_wide", "telephoto",
			"timer", "countdown", "delay", "video", "roll", "rewind", "filter", "face", "smile",
			"caption", "title", "overlay", "tag", "mention", "rollcall", "live_photo",
			"enable", "show_", "allow", "support", "visible", "active", "available", "unlock",
		} {
			if strings.Contains(ln, w) {
				return true
			}
		}
		return false
	}
	isDurationKey := func(k, path string) bool {
		lk, lp := strings.ToLower(k), strings.ToLower(path)
		durOK := strings.Contains(lp, "camera") || strings.Contains(lp, "video") ||
			strings.Contains(lp, "roll") || strings.Contains(lp, "capture") ||
			strings.Contains(lp, "moment") || strings.Contains(lp, "trim") || strings.Contains(lp, "upload")
		if !durOK {
			return false
		}
		return strings.Contains(lk, "max_duration") || strings.Contains(lk, "maxduration") ||
			strings.Contains(lk, "max_seconds") || strings.Contains(lk, "max_length") ||
			strings.Contains(lk, "duration_max") || strings.Contains(lk, "trim_max") ||
			strings.Contains(lk, "max_video")
	}

	var walkNode func(v any, path string) (any, bool)
	walkNode = func(v any, path string) (any, bool) {
		switch node := v.(type) {
		case map[string]any:
			changed := false
			for k, cv := range node {
				subPath := k
				if path != "" {
					subPath = path + "." + k
				}
				if noGoKeys(k) || noGoKeys(subPath) || isBlockedByGate(subPath) {
					continue
				}
				switch tv := cv.(type) {
				case bool:
					if !tv && isUICatOrFlag(k, subPath) {
						node[k] = true
						changed = true
					}
				case float64:
					if isDurationKey(k, subPath) && tv > 0 && tv < 60 {
						node[k] = float64(60)
						changed = true
					}
				case string:
					low := strings.ToLower(strings.TrimSpace(tv))
					if isUICatOrFlag(k, subPath) {
						switch low {
						case "false":
							node[k] = "true"
							changed = true
						case "disabled":
							node[k] = "enabled"
							changed = true
						case "off":
							node[k] = "on"
							changed = true
						case "hidden":
							node[k] = "visible"
							changed = true
						}
					}
				case map[string]any, []any:
					if nv, ch := walkNode(tv, subPath); ch {
						node[k] = nv
						changed = true
					}
				}
			}
			return node, changed
		case []any:
			changed := false
			for i, el := range node {
				if nv, ch := walkNode(el, path); ch {
					node[i] = nv
					changed = true
				}
			}
			return node, changed
		}
		return v, false
	}

	for k, v := range entries {
		if noGoKeys(k) || isBlockedByGate(k) {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			continue
		}
		// Force Firebase A/B experiments to latest group (Locket_CamUI.js forceExperiments)
		if strings.EqualFold(k, "experiments") && strings.HasPrefix(trimmed, "[") {
			var arr []map[string]any
			if json.Unmarshal([]byte(trimmed), &arr) == nil && len(arr) > 0 {
				hit := false
				for _, ex := range arr {
					if ex == nil {
						continue
					}
					if en, has := ex["enabled"].(bool); has && !en {
						ex["enabled"] = true
						hit = true
					}
					if gs, ok := ex["groups"].([]any); ok && len(gs) > 1 {
						for j, g := range gs {
							if gm, ok := g.(map[string]any); ok {
								if j == len(gs)-1 {
									gm["weight"] = 100
								} else {
									gm["weight"] = 0
								}
								hit = true
							}
						}
					}
				}
				if hit {
					if b, err := json.Marshal(arr); err == nil {
						entries[k] = string(b)
					}
				}
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{") {
			var obj map[string]any
			if json.Unmarshal([]byte(trimmed), &obj) == nil && obj != nil {
				if _, ch := walkNode(obj, k); ch {
					if b, err := json.Marshal(obj); err == nil {
						entries[k] = string(b)
					}
				}
			}
		} else if strings.HasPrefix(trimmed, "[") {
			var arr []any
			if json.Unmarshal([]byte(trimmed), &arr) == nil && len(arr) > 0 {
				if _, ch := walkNode(arr, k); ch {
					if b, err := json.Marshal(arr); err == nil {
						entries[k] = string(b)
					}
				}
			}
		}
	}
}
