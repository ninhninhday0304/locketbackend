package handler

import (
	"encoding/json"
	"strconv"
	"strings"
)

type dazzPreset struct {
	ID       string
	Name     string
	Colors   []string
	Symbol   string
	Emoji    string
	IconFile string
}

var dazzCamPresets = []dazzPreset{
	{ID: "dazz_35mm", Name: "Dazz 35mm", Colors: []string{"#D97706", "#78350F"}, Symbol: "camera.aperture", Emoji: "🎞️", IconFile: "nm_film_35mm.png"},
	{ID: "dazz_bw", Name: "Dazz B&W", Colors: []string{"#52525B", "#18181B"}, Symbol: "camera.filters", Emoji: "🖤", IconFile: "dazz_grd.png"},
	{ID: "dazz_ccd", Name: "CCD 2000s", Colors: []string{"#0284C7", "#1E3A8A"}, Symbol: "camera", Emoji: "📷", IconFile: "dazz_cpm35.png"},
	{ID: "dazz_disposable", Name: "Dazz Disposable", Colors: []string{"#16A34A", "#14532D"}, Symbol: "photo", Emoji: "🟩", IconFile: "dazz_fqs.png"},
	{ID: "dazz_film90s", Name: "Retro Film 90s", Colors: []string{"#EA580C", "#7C2D12"}, Symbol: "film", Emoji: "📼", IconFile: "dazz_classic_u.png"},
	{ID: "dazz_fuji", Name: "Dazz Fuji", Colors: []string{"#059669", "#064E3B"}, Symbol: "camera.macro", Emoji: "🌿", IconFile: "nm_fuji_film.png"},
	{ID: "dazz_lomo", Name: "Dazz Lomo", Colors: []string{"#DC2626", "#450A0A"}, Symbol: "circle.hexagongrid", Emoji: "🔴", IconFile: "lut_kodak_portra.png"},
	{ID: "dazz_neon", Name: "Dazz Neon", Colors: []string{"#9333EA", "#3B0764"}, Symbol: "sparkles", Emoji: "🟣", IconFile: "lut_cinestill_800t.png"},
	{ID: "dazz_polaroid", Name: "Dazz Polaroid", Colors: []string{"#EAB308", "#713F12"}, Symbol: "photo.stack", Emoji: "🖼️", IconFile: "dazz_inst_c.png"},
	{ID: "dazz_retro_tv", Name: "Dazz Retro TV", Colors: []string{"#2563EB", "#172554"}, Symbol: "tv", Emoji: "📺", IconFile: "warp_fisheye_dazz.png"},
	{ID: "dazz_vhs", Name: "Dazz VHS", Colors: []string{"#DB2777", "#500724"}, Symbol: "video", Emoji: "📹", IconFile: "lut_vintage.png"},
	{ID: "dazz_y2k", Name: "Dazz Y2K", Colors: []string{"#06B6D4", "#164E63"}, Symbol: "sparkle", Emoji: "💿", IconFile: "lut_fuji_chrome.png"},
}

var nativeCameraStyleKeys = []string{
	"camera_style_lofi",
	"camera_style_cybershot_w80",
	"camera_style_digicam",
	"camera_style_fisheye",
	"camera_style_funsaver",
	"camera_style_instax_mini_12",
	"camera_style_laptop",
	"camera_style_leica_m6",
	"camera_style_polaroid_600",
	"camera_style_quicksnap",
	"camera_style_ricoh_gr_iii",
	"camera_style_super_8",
	"camera_style_vhs",
}

// ApplyFeatureFlagsToRCEntries applies the 3 independent beta feature switches
// (Dazz Cam, RV Map, Tag Mention) to Firebase Remote Config entries and camera_filter_config.
func ApplyFeatureFlagsToRCEntries(entries map[string]any, settings *GlobalLocketSettings) {
	if entries == nil {
		return
	}
	dazzOn, rvMapOn, tagOn := true, true, true
	if settings != nil {
		dazzOn = settings.DazzCamEnabled
		rvMapOn = settings.RVMapEnabled
		tagOn = settings.TagMentionEnabled
	}

	// 1. Dazz Cam & native Locket 13 Live LOFI/Retro camera_style_* flags (LocketGoldNMS parity)
	aiOn := true
	if settings != nil {
		aiOn = settings.AICameraEnabled
	}
	for _, key := range []string{
		"ai_filters_enabled", "camera_ai_filters_enabled", "ai_camera_enabled",
		"camera_filter_ai_enabled", "enable_ai_filters", "ai_moment_generation_enabled",
		"ai_looks_enabled", "create_look_enabled", "create_looks_enabled",
		"generative_filters_enabled", "custom_filters_enabled",
		"ai_filter_enabled", "generative_ai_enabled",
	} {
		entries[key] = strconv.FormatBool(aiOn)
	}
	entries["show_filter_button"] = "true"
	entries["camera_filter_button_enabled"] = "true"
	entries["filter_studio_enabled"] = "true"
	entries["camera_filter_storage_bucket"] = "gs://locket-filters"
	dazzStr := strconv.FormatBool(dazzOn)
	for _, key := range []string{
		"dazz_cam", "dazz_cam_enabled", "dazzCamEnabled", "dazzcam_enabled",
		"dazz_enabled", "camera_dazz_enabled", "dazz_cam_presets_enabled",
		"dazz_camera_enabled", "dazz_filters_enabled", "dazz_presets_enabled",
		"disposable_camera_enabled", "retro_camera_enabled", "film_camera_enabled",
		"camera_presets_enabled", "camera_modes_enabled",
		"camera_styles_enabled", "camera_style_entry", "camera_style_library",
		"camera_viewfinder_controls",
	} {
		entries[key] = dazzStr
	}
	for _, key := range nativeCameraStyleKeys {
		entries[key] = dazzStr
	}
	entries["camera_styles_premium"] = "false"
	entries["camera_style_upsell"] = "false"
	entries["camera_theme_upsell"] = "false"
	entries["camera_viewfinder_shop_button_hidden"] = "false"
	entries["camera_style_gold_badge"] = "true"
	entries["camera_style_tooltip_shown"] = "true"
	entries["camera_style_tooltip_tapped"] = "true"
	entries["camera_volume_button_enabled"] = "true"
	entries["gold_camera_themes"] = "true"
	entries["gold_camera_themes_profile_menu"] = "true"
	entries["opened_camera_theme_sheet"] = "true"
	entries["attempted_premium_camera_style_capture"] = "true"
	entries["gold_subscription_override"] = "true"
	entries["test_flight_purchase_override_enabled"] = "true"
	entries["video_max_size_bytes"] = "104857600"
	entries["video_bitrate_bytes"] = "8000000"
	entries["video_quality"] = "high"
	entries["always_show_widget_in_full_color"] = "true"
	entries["audience_selection_enabled"] = "true"
	entries["post_audience_selection_enabled"] = "true"
	entries["private_moment_enabled"] = "true"
	entries["friends_posting_enabled"] = "true"
	entries["can_create_friends_posting"] = "true"
	entries["history_activity_reply_enabled"] = "true"
	entries["save_qr_profile_menu"] = "true"
	entries["rollcall_comment_replies"] = "true"
	entries["rollcall_live_activity_enabled"] = "true"
	entries["emoji_reaction_numeric_text_transition_enabled"] = "true"
	entries["reaction_emoji"] = `["🫶","🥹","🫠","🔥","💯","✨"]`
	entries["quick_reaction_params"] = `{"suggestions_enabled":true,"time_weight":0.4,"frequency_weight":0.6,"default_bonus_count":6,"default_reactions":["🫶","🔥","🥹","✨"]}`
	if nmsStatusCaptionsJSON != "" {
		entries["overlay_status_captions"] = strings.TrimSpace(nmsStatusCaptionsJSON)
	}
	if dazzOn {
		entries["camera_filter_free"] = "true"
		entries["all_filters_unlocked"] = "true"
		entries["camera_filters_unlocked"] = "true"
	}
	if rawCfg, ok := entries["camera_filter_config"].(string); ok && rawCfg != "" {
		var disabledPrompts map[string]bool
		if settings != nil {
			disabledPrompts = settings.DisabledAIPrompts
		}
		mutatedCfg := mutateCameraFilterDazz(rawCfg, dazzOn)
		mutatedCfg = mutateCameraFilterAIPrompts(mutatedCfg, aiOn, disabledPrompts)
		entries["camera_filter_config"] = mutatedCfg
		entries["celebrity_filter_config"] = `{"celebrityUid":"locket_admin_custom","cameraFilterConfig":{"remoteFilters":[],"filterGroups":[],"pickerFilters":[],"sheetFilters":[],"showFilterButton":true,"show_filter_button":true,"sheetEnabled":true,"sheet_enabled":true,"allowsCustomFilters":true,"allows_custom_filters":true,"all_filters_free":true,"is_subscriber":true,"unlocked":true,"allow_saving_all":true}}`
	}

	// 2. RV Map (Review + Map + Dynamic Titles / Captions + Journal Location)
	rvStr := strconv.FormatBool(rvMapOn)
	for _, key := range []string{
		"rv_map", "rv_map_enabled", "rvMapEnabled",
		"map_caption", "map_caption_enabled", "mapCaptionEnabled",
		"review_caption", "review_caption_enabled", "reviewCaptionEnabled",
		"review_caption_location_enabled",
		"location_overlay", "location_overlay_enabled", "locationOverlayEnabled",
		"overlay_navigator", "overlay_navigator_enabled",
		"overlays_v2", "overlays_v2_enabled", "dynamic_captions", "dynamic_captions_enabled",
		"dynamic_titles_enabled", "dynamic_title_enabled", "animated_captions_enabled",
		"animated_titles_enabled", "smart_captions_enabled", "caption_suggestions_enabled",
		"overlay_suggestions_enabled", "overlay_recommendations_enabled",
		"status_captions_enabled", "custom_captions_enabled", "caption_interaction_tips_enabled",
		"weather_caption_enabled", "poll_caption_enabled",
		"music_caption_enabled", "music_caption_song_preview_enabled",
		"link_caption_link_enabled",
	} {
		entries[key] = rvStr
	}
	if !rvMapOn {
		// Keep base dynamic captions working even if only RV Map is off.
		entries["music_caption_enabled"] = "true"
		entries["link_caption_link_enabled"] = "true"
		entries["dynamic_captions_enabled"] = "true"
		entries["dynamic_titles_enabled"] = "true"
		entries["overlay_suggestions_enabled"] = "true"
	}
	if rawOverlays, ok := entries["overlay_items"].(string); ok && rawOverlays != "" {
		entries["overlay_items"] = mutateOverlayItemsRVMap(rawOverlays, rvMapOn)
	}
	if rawJournal, ok := entries["journal_settings"].(string); ok && rawJournal != "" {
		var js map[string]any
		if json.Unmarshal([]byte(rawJournal), &js) == nil && js != nil {
			js["debug_menu_enabled"] = true
			js["focus_animation"] = true
			js["friends_button"] = true
			js["streak_visualization"] = true
			ind, _ := js["overlay_indicators"].(map[string]any)
			if ind == nil {
				ind = map[string]any{}
			}
			ind["location"] = rvMapOn
			ind["music"] = true
			ind["static_content"] = true
			ind["weather"] = true
			js["overlay_indicators"] = ind
			if b, err := json.Marshal(js); err == nil {
				entries["journal_settings"] = string(b)
			}
		}
	}

	// 3. Tag Mention & Rollcall
	tagStr := strconv.FormatBool(tagOn)
	for _, key := range []string{
		"tag_mention", "tag_mention_enabled", "tagMentionEnabled",
		"mention", "mention_enabled", "mentions", "mentions_enabled",
		"caption_mentions_enabled", "moment_tagging_enabled", "friend_tagging_enabled",
		"tag_friends", "tag_friends_enabled", "tagFriendsEnabled", "tag_friend_enabled",
		"rollcall_tap_to_tag", "rollcall_tap_to_tag_enabled",
		"rollcall_tag_friends_enabled", "rollcall_tagging_enabled",
	} {
		entries[key] = tagStr
	}
	entries["rollcall_enabled"] = "true"
	entries["rollcall_comment_actions"] = "true"
	entries["rollcall_profile_button"] = "true"
	entries["rollcall_prompt_export_after_share"] = "true"
	entries["rollcall_memories_streaks_enabled"] = "true"
	entries["captions_enabled"] = "true"
	if tagOn {
		entries["rollcall_confirm_skip_tagging"] = "false"
		// Keep valid enum "none" on suggestion_mode so Swift Codable never drops the config.
		entries["rollcall_tag_friend_sheet_config"] = `{"enabled":true,"suggestion_mode":"none"}`
	} else {
		entries["rollcall_tag_friend_sheet_config"] = `{"enabled":false,"suggestion_mode":"none"}`
	}
}

func mutateCameraFilterDazz(rawJSON string, enabled bool) string {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &cfg); err != nil || cfg == nil {
		return rawJSON
	}
	if enabled {
		cfg["dazz_cam_enabled"] = true
		cfg["dazzCamEnabled"] = true
		cfg["dazz_enabled"] = true
	} else {
		delete(cfg, "dazz_cam_enabled")
		delete(cfg, "dazz_enabled")
		cfg["dazzCamEnabled"] = false
		cfg["cameraDazzEnabled"] = false
	}
	cfg["showFilterButton"] = true
	cfg["show_filter_button"] = true
	cfg["sheetEnabled"] = true
	cfg["sheet_enabled"] = true
	cfg["all_filters_free"] = true
	cfg["can_use_all_filters"] = true

	if enabled {
		dazzIDs := make([]string, 0, len(dazzCamPresets))
		dazzByID := make(map[string]dazzPreset, len(dazzCamPresets))
		for _, p := range dazzCamPresets {
			dazzIDs = append(dazzIDs, p.ID)
			dazzByID[strings.ToLower(p.ID)] = p
		}
		for _, listKey := range []string{"pickerFilters", "picker_filters"} {
			cfg[listKey] = mergeUniqueStrings(toStringSlice(cfg[listKey]), dazzIDs)
		}
		// Ensure remoteFilters includes valid cutout Dazz presets with real CDN icon URLs
		existingRemote := toMapSlice(cfg["remoteFilters"])
		have := map[string]bool{}
		for i, item := range existingRemote {
			id, _ := item["id"].(string)
			lk := strings.ToLower(id)
			if lk != "" {
				have[lk] = true
				if p, isDazz := dazzByID[lk]; isDazz {
					existingRemote[i] = dazzPresetFilterEntry(p)
				}
			}
		}
		for _, p := range dazzCamPresets {
			if have[strings.ToLower(p.ID)] {
				continue
			}
			existingRemote = append(existingRemote, dazzPresetFilterEntry(p))
		}
		cfg["remoteFilters"] = existingRemote

		// Ensure group_dazz_cam exists in filterGroups
		groups := toMapSlice(cfg["filterGroups"])
		hasGroup := false
		for _, g := range groups {
			if id, _ := g["id"].(string); id == "group_dazz_cam" {
				hasGroup = true
				break
			}
		}
		if !hasGroup {
			groups = append([]map[string]any{
				{
					"id":            "group_dazz_cam",
					"title":         map[string]string{"vi": "Dazz Cam", "en": "Dazz Cam"},
					"name":          map[string]string{"vi": "Dazz Cam", "en": "Dazz Cam"},
					"filter_ids":    dazzIDs,
					"filterIds":     dazzIDs,
					"requires_gold": false,
					"requiresGold":  false,
					"is_gold":       false,
					"isGold":        false,
					"unlocked":      true,
					"is_unlocked":   true,
					"isUnlocked":    true,
					"free":          true,
				},
			}, groups...)
		}
		setFilterGroups(cfg, groups)
	} else {
		// Strip all filter IDs starting with "dazz"
		for _, listKey := range []string{"pickerFilters", "picker_filters"} {
			cfg[listKey] = filterOutPrefix(toStringSlice(cfg[listKey]), "dazz")
		}
		filteredRemote := make([]map[string]any, 0)
		for _, item := range toMapSlice(cfg["remoteFilters"]) {
			id, _ := item["id"].(string)
			if strings.HasPrefix(strings.ToLower(id), "dazz") {
				continue
			}
			filteredRemote = append(filteredRemote, item)
		}
		cfg["remoteFilters"] = filteredRemote

		filteredGroups := make([]map[string]any, 0)
		for _, g := range toMapSlice(cfg["filterGroups"]) {
			id, _ := g["id"].(string)
			if id == "group_dazz_cam" {
				continue
			}
			g["filter_ids"] = filterOutPrefix(toStringSlice(g["filter_ids"]), "dazz")
			g["filterIds"] = filterOutPrefix(toStringSlice(g["filterIds"]), "dazz")
			filteredGroups = append(filteredGroups, g)
		}
		setFilterGroups(cfg, filteredGroups)
	}

	out, err := json.Marshal(cfg)
	if err != nil {
		return rawJSON
	}
	return string(out)
}

func mutateCameraFilterAIPrompts(rawJSON string, enabled bool, disabled map[string]bool) string {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &cfg); err != nil || cfg == nil {
		return rawJSON
	}

	cfg["createLookButtonEnabled"] = enabled
	cfg["create_look_button_enabled"] = enabled
	for _, key := range []string{
		"ai_filters_enabled", "ai_looks_enabled", "generative_filters_enabled",
		"custom_filters_enabled", "custom_filter_generation_enabled", "allows_custom_prompts",
	} {
		cfg[key] = enabled
	}
	if enabled {
		aiIDs := make([]string, 0, len(curatedAIPromptPresets))
		for _, p := range curatedAIPromptPresets {
			if disabled[p.ID] {
				continue
			}
			aiIDs = append(aiIDs, p.ID)
		}
		for _, listKey := range []string{"pickerFilters", "picker_filters"} {
			cfg[listKey] = mergeUniqueStrings(toStringSlice(cfg[listKey]), aiIDs)
		}
		existingRemote := toMapSlice(cfg["remoteFilters"])
		have := map[string]bool{}
		for _, item := range existingRemote {
			if id, _ := item["id"].(string); id != "" {
				have[strings.ToLower(id)] = true
			}
		}
		for _, p := range curatedAIPromptPresets {
			if disabled[p.ID] || have[p.ID] {
				continue
			}
			existingRemote = append(existingRemote, aiPromptFilterEntry(p))
		}
		cfg["remoteFilters"] = existingRemote

		groups := toMapSlice(cfg["filterGroups"])
		haveGrp := map[string]bool{}
		for _, g := range groups {
			if id, _ := g["id"].(string); id != "" {
				haveGrp[strings.ToLower(id)] = true
			}
		}
		var vibeIDs, makeupIDs, memeIDs []string
		for _, p := range curatedAIPromptPresets {
			if disabled[p.ID] {
				continue
			}
			switch {
			case strings.Contains(p.Category, "Beauty"), strings.Contains(p.Category, "Makeup"),
				strings.Contains(p.Category, "Eyes"), strings.Contains(p.Category, "Accessories"),
				strings.Contains(p.Category, "Decor"), strings.Contains(p.Category, "Phụ kiện tóc"):
				makeupIDs = append(makeupIDs, p.ID)
			case strings.Contains(p.Category, "Biến đổi"), strings.Contains(p.Category, "Playful"),
				strings.Contains(p.Category, "Pixel"), strings.Contains(p.Category, "Prank"),
				strings.Contains(p.Category, "Meme"):
				memeIDs = append(memeIDs, p.ID)
			default:
				vibeIDs = append(vibeIDs, p.ID)
			}
		}
		aiGroups := []struct {
			id    string
			title string
			ids   []string
		}{
			{"group_ai_prompts", "✨ AI Vibe & Ánh Sáng", vibeIDs},
			{"group_ai_makeup", "💄 Diện Mạo & Phụ Kiện AI", makeupIDs},
			{"group_ai_meme", "🎭 Tóc, Troll & Meme AI", memeIDs},
		}
		for _, ag := range aiGroups {
			if len(ag.ids) == 0 || haveGrp[ag.id] {
				continue
			}
			groups = append(groups, map[string]any{
				"id":           ag.id,
				"title":        map[string]string{"vi": ag.title, "en": ag.title},
				"filterIds":    ag.ids,
				"unlocked":     true,
				"free":         true,
				"requiresGold": false,
			})
		}
		setFilterGroups(cfg, groups)
	} else {
		for _, listKey := range []string{"pickerFilters", "picker_filters"} {
			cfg[listKey] = filterOutPrefix(toStringSlice(cfg[listKey]), "ai_")
		}
		filteredRemote := make([]map[string]any, 0)
		for _, item := range toMapSlice(cfg["remoteFilters"]) {
			id, _ := item["id"].(string)
			if strings.HasPrefix(strings.ToLower(id), "ai_") {
				continue
			}
			filteredRemote = append(filteredRemote, item)
		}
		cfg["remoteFilters"] = filteredRemote

		filteredGroups := make([]map[string]any, 0)
		for _, g := range toMapSlice(cfg["filterGroups"]) {
			id, _ := g["id"].(string)
			if strings.HasPrefix(strings.ToLower(id), "group_ai_") {
				continue
			}
			g["filter_ids"] = filterOutPrefix(toStringSlice(g["filter_ids"]), "ai_")
			g["filterIds"] = filterOutPrefix(toStringSlice(g["filterIds"]), "ai_")
			filteredGroups = append(filteredGroups, g)
		}
		setFilterGroups(cfg, filteredGroups)
	}

	out, err := json.Marshal(cfg)
	if err != nil {
		return rawJSON
	}
	return string(out)
}

func mutateOverlayItemsRVMap(rawJSON string, enabled bool) string {
	var sections []map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &sections); err != nil || len(sections) == 0 {
		return rawJSON
	}

	if enabled {
		hasReview, hasLocation := false, false
		for _, sec := range sections {
			for _, it := range toMapSlice(sec["items"]) {
				oid, _ := it["overlay_id"].(string)
				if oid == "caption:review" {
					hasReview = true
				}
				if oid == "caption:location" {
					hasLocation = true
				}
			}
		}
		items := toMapSlice(sections[0]["items"])
		if !hasReview {
			items = append(items, map[string]any{
				"overlay_id": "caption:review",
				"source":     "local",
				"caption":    map[string]any{"type": "review"},
			})
		}
		if !hasLocation {
			items = append(items, map[string]any{
				"overlay_id": "caption:location",
				"source":     "local",
				"caption":    map[string]any{"type": "location"},
			})
		}
		sections[0]["items"] = items
	} else {
		for _, sec := range sections {
			kept := make([]map[string]any, 0)
			for _, it := range toMapSlice(sec["items"]) {
				oid, _ := it["overlay_id"].(string)
				if oid == "caption:review" || oid == "caption:location" {
					continue
				}
				kept = append(kept, it)
			}
			sec["items"] = kept
		}
	}

	out, err := json.Marshal(sections)
	if err != nil {
		return rawJSON
	}
	return string(out)
}

func setFilterGroups(cfg map[string]any, groups []map[string]any) {
	cfg["filterGroups"] = groups
	cfg["filter_groups"] = groups
	cfg["sheetFilters"] = groups
	cfg["sheet_filters"] = groups
}

// FilterGetFiltersResponse applies the same filter switches as Remote Config.
func FilterGetFiltersResponse(raw []byte, settings GlobalLocketSettings) []byte {
	config := mutateCameraFilterDazz(string(raw), settings.DazzCamEnabled)
	config = mutateCameraFilterAIPrompts(config, settings.AICameraEnabled, settings.DisabledAIPrompts)
	// Gộp catalog khung self-host để app luôn thấy đủ khung dù upstream trả rỗng.
	merged := MergeLocalFilters(config)
	// Bo field "error" (vd Bad Request/INVALID_ARGUMENT) de app khong coi response la loi.
	var probe map[string]any
	if err := json.Unmarshal([]byte(merged), &probe); err == nil {
		if _, ok := probe["error"]; ok {
			delete(probe, "error")
		}
		if _, ok := probe["errors"]; ok {
			delete(probe, "errors")
		}
		if out, err2 := json.Marshal(probe); err2 == nil {
			return out
		}
	}
	return []byte(merged)
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		if ss, ok2 := v.([]string); ok2 {
			return ss
		}
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func toMapSlice(v any) []map[string]any {
	arr, ok := v.([]any)
	if !ok {
		if ms, ok2 := v.([]map[string]any); ok2 {
			return ms
		}
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func mergeUniqueStrings(base, extra []string) []string {
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]string, 0, len(base)+len(extra))
	for _, s := range base {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, s := range extra {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func filterOutPrefix(items []string, prefix string) []string {
	p := strings.ToLower(prefix)
	out := make([]string, 0, len(items))
	for _, s := range items {
		if strings.HasPrefix(strings.ToLower(s), p) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// OwnFilterCatalog — catalog khung self-host (remoteFilters trong camera_filter_config.json).
func OwnFilterCatalog() []map[string]any {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(cameraFilterConfigJSON), &cfg); err != nil {
		return nil
	}
	return toMapSlice(cfg["remoteFilters"])
}

func ownCatalogWithDazz() []map[string]any {
	mine := OwnFilterCatalog()
	have := map[string]bool{}
	for _, f := range mine {
		if id, _ := f["id"].(string); id != "" {
			have[strings.ToLower(id)] = true
		}
	}
	for _, p := range dazzCamPresets {
		if have[strings.ToLower(p.ID)] {
			continue
		}
		mine = append(mine, dazzPresetFilterEntry(p))
	}
	return mine
}

func filterIconBaseURL() string {
	base := assetLocalBase()
	if base == "" {
		base = "https://locketgoldletuan.click"
	}
	return strings.TrimRight(base, "/") + "/cdn/tommm/filters_v2/"
}

func buildCutoutFilterEntry(id, name, category, prompt, iconFile, symbol, emoji string, colors []string) map[string]any {
	if iconFile == "" {
		iconFile = "dazz_fqs.png"
	}
	tint := "#D97706"
	if len(colors) > 0 && colors[0] != "" {
		tint = colors[0]
	}
	iconURL := filterIconBaseURL() + iconFile
	return map[string]any{
		"id":                  id,
		"uid":                 id,
		"name":                name,
		"prompt":              prompt,
		"style":               "cutout",
		"type":                "normal",
		"filterType":          "cutout",
		"overlay":             true,
		"category":            category,
		"tintColor":           tint,
		"imageUrl":            iconURL,
		"iconUrl":             iconURL,
		"overlayImageUrl":     iconURL,
		"overlayImageURL":     iconURL,
		"outputUrl":           iconURL,
		"productUrl":          nil,
		"colors":              colors,
		"captureButtonColors": colors,
		"textColor":           "#FFFFFF",
		"referenceImages":     []any{},
		"icon": map[string]any{
			"url":         iconURL,
			"iconUrl":     iconURL,
			"remoteImage": iconURL,
			"sfSymbol":    symbol,
			"symbol":      symbol,
			"emoji":       emoji,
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
	}
}

func dazzPresetFilterEntry(p dazzPreset) map[string]any {
	return buildCutoutFilterEntry(p.ID, p.Name, "Dazz Cam", p.Name+" film preset", p.IconFile, p.Symbol, p.Emoji, p.Colors)
}

func aiPromptIconFile(id, category string) string {
	l := strings.ToLower(id)
	switch {
	case strings.Contains(l, "gigachad"), strings.Contains(l, "sigma"), strings.Contains(l, "mewing"), strings.Contains(l, "looks_maxxing"):
		return "warp_gigachad.png"
	case strings.Contains(l, "tiny_face"):
		return "warp_tiny_face.png"
	case strings.Contains(l, "big_eyes"):
		return "warp_bug_eyes.png"
	case strings.Contains(l, "long_face"):
		return "warp_alien_vline.png"
	case strings.Contains(l, "uncanny"), strings.Contains(l, "wide_mouth"):
		return "warp_wide_mouth.png"
	case strings.Contains(l, "aura"), strings.Contains(l, "glitchy"), strings.Contains(l, "cyber"):
		return "nm_dem_xanh.png"
	case strings.Contains(l, "subtle_bald"), strings.Contains(l, "wig"), strings.Contains(l, "bob_cut"), strings.Contains(l, "buns"), strings.Contains(l, "mohawk"):
		return "ai_doi_kieu_toc.png"
	case strings.Contains(l, "hair_color"), strings.Contains(l, "blonde"):
		return "ai_doi_mau_toc.png"
	case strings.Contains(l, "douyin"), strings.Contains(l, "clean_retouch"), strings.Contains(l, "soft_glow"):
		return "ai_makeup_idol.png"
	case strings.Contains(l, "peach_blush"), strings.Contains(l, "cold_girl"), strings.Contains(l, "latte"), strings.Contains(l, "siren"), strings.Contains(l, "cutesy"):
		return "ai_trang_diem_duyen.png"
	case strings.Contains(l, "butterflies"):
		return "fx_buom_xinh.png"
	case strings.Contains(l, "orchid"), strings.Contains(l, "daisy"), strings.Contains(l, "flower"):
		return "fx_canh_hoa.png"
	case strings.Contains(l, "winter_snow"), strings.Contains(l, "cool_blue"):
		return "fx_tuyet_roi.png"
	case strings.Contains(l, "golden_hour"), strings.Contains(l, "natural_window"):
		return "lut_nang_ban_mai.png"
	case strings.Contains(l, "blue_hour"), strings.Contains(l, "moonlit"), strings.Contains(l, "space_station"):
		return "nm_dem_xanh.png"
	case strings.Contains(l, "polaroid"), strings.Contains(l, "y2k"), strings.Contains(l, "vhs"):
		return "ai_polaroid_string.png"
	case strings.Contains(l, "fashion"), strings.Contains(l, "poetcore"):
		return "ai_old_money.png"
	case strings.Contains(l, "bunny"), strings.Contains(l, "puppy"), strings.Contains(l, "cat_cap"), strings.Contains(l, "pixel"):
		return "fx_sticker_doodle.png"
	case strings.Contains(l, "rhinestones"), strings.Contains(l, "pearl"), strings.Contains(l, "hairpin"), strings.Contains(l, "contacts"), strings.Contains(l, "glasses"), strings.Contains(l, "nose_stud"):
		return "fx_sao_lap_lanh.png"
	}
	switch {
	case strings.Contains(category, "Đô thị"):
		return "nm_dem_xanh.png"
	case strings.Contains(category, "Mùa"):
		return "lut_nang_ban_mai.png"
	case strings.Contains(category, "Retro"):
		return "ai_polaroid_string.png"
	case strings.Contains(category, "Xu hướng"):
		return "ai_cartoon_3d.png"
	case strings.Contains(category, "Du lịch"):
		return "lut_matcha.png"
	case strings.Contains(category, "Lễ hội"):
		return "fx_sao_lap_lanh.png"
	case strings.Contains(category, "Fantasy"):
		return "fx_cau_vong.png"
	default:
		return "ai_old_money.png"
	}
}

func aiPromptFilterEntry(p aiPromptPreset) map[string]any {
	return buildCutoutFilterEntry(p.ID, p.Name, p.Category, p.Prompt, aiPromptIconFile(p.ID, p.Category), p.Symbol, p.Emoji, p.Colors)
}

// BuildOwnGetFiltersResponse — envelope getFilters do VPS tu dung
// (dung khi upstream loi hoac khong tra ve danh sach filter).
func BuildOwnGetFiltersResponse() []byte {
	mine := ownCatalogWithDazz()
	payload := map[string]any{
		"result": map[string]any{
			"data": map[string]any{
				"createdFilters": mine,
				"filters":        mine,
			},
		},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return []byte(`{"result":{"data":{"createdFilters":[],"filters":[]}}}`)
	}
	return b
}

// MergeOwnFiltersIntoGetFilters — gop catalog VPS vao response that cua Locket.
func MergeOwnFiltersIntoGetFilters(raw []byte) ([]byte, bool) {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil || root == nil {
		return nil, false
	}
	data, _ := root["result"].(map[string]any)
	if data == nil {
		return nil, false
	}
	inner, _ := data["data"].(map[string]any)
	if inner == nil {
		return nil, false
	}
	key := "filters"
	existing := toMapSlice(inner["filters"])
	if len(existing) == 0 {
		existing = toMapSlice(inner["createdFilters"])
		key = "createdFilters"
	}
	if len(existing) == 0 {
		return nil, false
	}
	seen := map[string]bool{}
	for _, f := range existing {
		id, _ := f["id"].(string)
		if id == "" {
			id, _ = f["uid"].(string)
		}
		if id != "" {
			seen[strings.ToLower(id)] = true
		}
	}
	mine := ownCatalogWithDazz()
	added := make([]any, 0, len(mine))
	for _, f := range mine {
		id, _ := f["id"].(string)
		if id != "" && seen[strings.ToLower(id)] {
			continue
		}
		added = append(added, f)
	}
	if len(added) == 0 {
		return raw, true
	}
	merged := make([]any, 0, len(existing)+len(added))
	for _, f := range existing {
		merged = append(merged, f)
	}
	merged = append(merged, added...)
	inner[key] = merged
	inner["filters"] = merged
	inner["createdFilters"] = merged
	out, err := json.Marshal(root)
	if err != nil {
		return nil, false
	}
	return out, true
}

// BuildAppGetFiltersPayload — dong goi lai /getFilters theo dung schema app Locket doc:
// giu config phang (remoteFilters/filterGroups/pickerFilters) va them envelope
// result.data.filters + result.data.createdFilters de app hien du danh muc khung/filter.
// localFilterPayload lay catalog + nhom filter + co cau hinh tu config bundled,
// da ap dung bat/tat Dazz Cam va AI Prompts theo settings cua user.
func localFilterPayload(settings GlobalLocketSettings) ([]map[string]any, []map[string]any, map[string]any) {
	raw := cameraFilterConfigJSON
	if pack, ok := resolveTommmFilterPack(); ok {
		var baseCfg map[string]any
		if json.Unmarshal([]byte(raw), &baseCfg) == nil && baseCfg != nil {
			rem := toMapSlice(baseCfg["remoteFilters"])
			haveR := map[string]bool{}
			for _, it := range rem {
				if id, _ := it["id"].(string); id != "" {
					haveR[strings.ToLower(id)] = true
				}
			}
			for _, rf := range pack.RemoteFilters {
				id, _ := rf["id"].(string)
				if id == "" {
					id, _ = rf["uid"].(string)
				}
				if id != "" && !haveR[strings.ToLower(id)] {
					haveR[strings.ToLower(id)] = true
					rem = append(rem, rf)
				}
			}
			baseCfg["remoteFilters"] = rem
			grps := toMapSlice(baseCfg["filterGroups"])
			haveG := map[string]bool{}
			for _, g := range grps {
				if id, _ := g["id"].(string); id != "" {
					haveG[strings.ToLower(id)] = true
				}
			}
			for _, g := range pack.FilterGroups {
				if id, _ := g["id"].(string); id != "" && !haveG[strings.ToLower(id)] {
					haveG[strings.ToLower(id)] = true
					grps = append(grps, g)
				}
			}
			setFilterGroups(baseCfg, grps)
			baseCfg["pickerFilters"] = mergeUniqueStrings(toStringSlice(baseCfg["pickerFilters"]), pack.PickerFilters)
			baseCfg["picker_filters"] = baseCfg["pickerFilters"]
			if b, err := json.Marshal(baseCfg); err == nil {
				raw = string(b)
			}
		}
	}
	if ptb := ptbFilterPack(); len(ptb.RemoteFilters) > 0 {
		var baseCfg map[string]any
		if json.Unmarshal([]byte(raw), &baseCfg) == nil && baseCfg != nil {
			rem := toMapSlice(baseCfg["remoteFilters"])
			haveR := map[string]bool{}
			for _, it := range rem {
				if id, _ := it["id"].(string); id != "" {
					haveR[strings.ToLower(id)] = true
				}
			}
			for _, rf := range ptb.RemoteFilters {
				if id, _ := rf["id"].(string); id != "" && !haveR[strings.ToLower(id)] {
					haveR[strings.ToLower(id)] = true
					rem = append(rem, rf)
				}
			}
			baseCfg["remoteFilters"] = rem
			grps := toMapSlice(baseCfg["filterGroups"])
			haveG := map[string]bool{}
			for _, g := range grps {
				if id, _ := g["id"].(string); id != "" {
					haveG[strings.ToLower(id)] = true
				}
			}
			for _, g := range ptb.FilterGroups {
				if id, _ := g["id"].(string); id != "" && !haveG[strings.ToLower(id)] {
					haveG[strings.ToLower(id)] = true
					grps = append(grps, g)
				}
			}
			setFilterGroups(baseCfg, grps)
			baseCfg["pickerFilters"] = mergeUniqueStrings(toStringSlice(baseCfg["pickerFilters"]), ptb.PickerFilters)
			baseCfg["picker_filters"] = baseCfg["pickerFilters"]
			if b, err := json.Marshal(baseCfg); err == nil {
				raw = string(b)
			}
		}
	}
	raw = mutateCameraFilterDazz(raw, settings.DazzCamEnabled)
	raw = mutateCameraFilterAIPrompts(raw, settings.AICameraEnabled, nil)
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, nil, nil
	}
	catalog := toMapSlice(cfg["remoteFilters"])
	groups := toMapSlice(cfg["filterGroups"])
	extras := map[string]any{}
	for k, v := range cfg {
		switch k {
		case "remoteFilters", "remote_filters", "filters", "pickerFilters", "picker_filters",
			"filterGroups", "filter_groups", "sheetFilters", "sheet_filters":
			continue
		}
		extras[k] = v
	}
	return catalog, groups, extras
}

// BuildAppGetFiltersPayload merges upstream /getFilters with local catalog cleanly.
func BuildAppGetFiltersPayload(raw []byte, settings GlobalLocketSettings) []byte {
	return BuildAppGetFiltersPayloadForProfile(raw, settings, nil)
}

// BuildAppGetFiltersPayloadForProfile also prepends the active user's custom uploaded photobooth frames & folders.
func BuildAppGetFiltersPayloadForProfile(raw []byte, settings GlobalLocketSettings, profile *UserCustomProfile) []byte {
	root := map[string]any{}
	if len(raw) > 0 {
		var parsed map[string]any
		if err := json.Unmarshal(raw, &parsed); err == nil && parsed != nil {
			root = parsed
		}
	}
	delete(root, "error")
	delete(root, "errors")

	catalog := make([]any, 0, 400)
	seen := map[string]bool{}
	appendList := func(items []map[string]any) {
		for _, f := range items {
			if f == nil {
				continue
			}
			id, _ := f["id"].(string)
			if id == "" {
				id, _ = f["uid"].(string)
			}
			key := strings.ToLower(id)
			if key == "" || seen[key] {
				continue
			}
			if !settings.DazzCamEnabled && strings.HasPrefix(key, "dazz") {
				continue
			}
			seen[key] = true
			catalog = append(catalog, f)
		}
	}
	appendList(toMapSlice(root["remoteFilters"]))
	appendList(toMapSlice(root["remote_filters"]))
	if inner, ok := root["result"].(map[string]any); ok {
		if data, ok2 := inner["data"].(map[string]any); ok2 {
			appendList(toMapSlice(data["filters"]))
			appendList(toMapSlice(data["createdFilters"]))
		}
	}
	var customGroups []map[string]any
	if profile != nil {
		var cFilters []map[string]any
		cFilters, customGroups, _ = profile.CustomFilterEntries()
		appendList(cFilters)
	}
	localCatalog, localGroups, localExtras := localFilterPayload(settings)
	if len(localCatalog) > 0 {
		appendList(localCatalog)
	} else {
		appendList(ownCatalogWithDazz())
	}
	if len(catalog) == 0 {
		return BuildOwnGetFiltersResponse()
	}

	ids := make([]any, 0, len(catalog))
	for _, it := range catalog {
		m, _ := it.(map[string]any)
		if m == nil {
			continue
		}
		id, _ := m["id"].(string)
		if id == "" {
			id, _ = m["uid"].(string)
		}
		if id != "" {
			ids = append(ids, id)
		}
	}

	groups := make([]map[string]any, 0, 32)
	groupSeen := map[string]bool{}
	appendGroups := func(items []map[string]any) {
		for _, g := range items {
			if g == nil {
				continue
			}
			id, _ := g["id"].(string)
			key := strings.ToLower(id)
			if key != "" && groupSeen[key] {
				continue
			}
			if key != "" {
				groupSeen[key] = true
			}
			groups = append(groups, g)
		}
	}
	appendGroups(toMapSlice(root["filterGroups"]))
	appendGroups(toMapSlice(root["filter_groups"]))
	appendGroups(toMapSlice(root["sheetFilters"]))
	appendGroups(toMapSlice(root["sheet_filters"]))
	if inner, ok := root["result"].(map[string]any); ok {
		if data, ok2 := inner["data"].(map[string]any); ok2 {
			appendGroups(toMapSlice(data["filterGroups"]))
			appendGroups(toMapSlice(data["filter_groups"]))
		}
	}
	if len(customGroups) > 0 {
		appendGroups(customGroups)
	}
	appendGroups(localGroups)
	// Bo id khong co trong catalog de app khong dung o rong.
	saneGroups := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		ids := toStringSlice(g["filterIds"])
		if len(ids) == 0 {
			ids = toStringSlice(g["filter_ids"])
		}
		kept := make([]string, 0, len(ids))
		for _, id := range ids {
			if seen[strings.ToLower(id)] {
				kept = append(kept, id)
			}
		}
		if len(kept) == 0 {
			continue
		}
		g["filterIds"] = kept
		g["filter_ids"] = kept
		saneGroups = append(saneGroups, g)
	}
	groups = saneGroups

	for k, v := range localExtras {
		if _, exists := root[k]; !exists {
			root[k] = v
		}
	}
	root["remoteFilters"] = catalog
	root["remote_filters"] = catalog
	root["pickerFilters"] = ids
	root["picker_filters"] = ids
	if len(groups) > 0 {
		root["filterGroups"] = groups
		root["filter_groups"] = groups
		root["sheetFilters"] = groups
		root["sheet_filters"] = groups
	}

	result, _ := root["result"].(map[string]any)
	if result == nil {
		result = map[string]any{}
	}
	// Giu nguyen cac field khac cua result.data (cursor, total...) va chi de len
	// danh muc, de app that khong mat du lieu khi upstream tra 200.
	data, _ := result["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	data["filters"] = catalog
	data["createdFilters"] = []any{}
	data["pickerFilters"] = ids
	data["picker_filters"] = ids
	if len(groups) > 0 {
		data["filterGroups"] = groups
		data["filter_groups"] = groups
		data["sheetFilters"] = groups
		data["sheet_filters"] = groups
	}
	result["data"] = data
	root["result"] = result

	out, err := json.Marshal(root)
	if err != nil {
		return BuildOwnGetFiltersResponse()
	}
	return out
}
