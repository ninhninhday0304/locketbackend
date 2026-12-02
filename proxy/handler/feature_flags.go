package handler

import (
	"encoding/json"
	"strings"
)

type dazzPreset struct {
	ID     string
	Name   string
	Colors []string
	Symbol string
	Emoji  string
}

var dazzCamPresets = []dazzPreset{
	{ID: "dazz_35mm", Name: "Dazz 35mm", Colors: []string{"#D97706", "#78350F"}, Symbol: "camera.aperture", Emoji: "🎞️"},
	{ID: "dazz_bw", Name: "Dazz B&W", Colors: []string{"#52525B", "#18181B"}, Symbol: "camera.filters", Emoji: "🖤"},
	{ID: "dazz_ccd", Name: "CCD 2000s", Colors: []string{"#0284C7", "#1E3A8A"}, Symbol: "camera", Emoji: "📷"},
	{ID: "dazz_disposable", Name: "Dazz Disposable", Colors: []string{"#16A34A", "#14532D"}, Symbol: "photo", Emoji: "🟩"},
	{ID: "dazz_film90s", Name: "Retro Film 90s", Colors: []string{"#EA580C", "#7C2D12"}, Symbol: "film", Emoji: "📼"},
	{ID: "dazz_fuji", Name: "Dazz Fuji", Colors: []string{"#059669", "#064E3B"}, Symbol: "camera.macro", Emoji: "🌿"},
	{ID: "dazz_lomo", Name: "Dazz Lomo", Colors: []string{"#DC2626", "#450A0A"}, Symbol: "circle.hexagongrid", Emoji: "🔴"},
	{ID: "dazz_neon", Name: "Dazz Neon", Colors: []string{"#9333EA", "#3B0764"}, Symbol: "sparkles", Emoji: "🟣"},
	{ID: "dazz_polaroid", Name: "Dazz Polaroid", Colors: []string{"#EAB308", "#713F12"}, Symbol: "photo.stack", Emoji: "🖼️"},
	{ID: "dazz_retro_tv", Name: "Dazz Retro TV", Colors: []string{"#2563EB", "#172554"}, Symbol: "tv", Emoji: "📺"},
	{ID: "dazz_vhs", Name: "Dazz VHS", Colors: []string{"#DB2777", "#500724"}, Symbol: "video", Emoji: "📹"},
	{ID: "dazz_y2k", Name: "Dazz Y2K", Colors: []string{"#06B6D4", "#164E63"}, Symbol: "sparkle", Emoji: "💿"},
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

	// 1. Dazz Cam
	aiOn := true
	if settings != nil {
		aiOn = settings.AICameraEnabled
	}
	if dazzOn {
		entries["dazz_cam_enabled"] = "true"
		entries["dazz_cam"] = "true"
		entries["camera_filter_free"] = "true"
		entries["all_filters_unlocked"] = "true"
		entries["camera_filter_ai_enabled"] = "true"
	} else {
		entries["dazz_cam_enabled"] = "false"
		entries["dazz_cam"] = "false"
	}
	if rawCfg, ok := entries["camera_filter_config"].(string); ok && rawCfg != "" {
		var disabledPrompts map[string]bool
		if settings != nil {
			disabledPrompts = settings.DisabledAIPrompts
		}
		mutatedCfg := mutateCameraFilterDazz(rawCfg, dazzOn)
		mutatedCfg = mutateCameraFilterAIPrompts(mutatedCfg, aiOn, disabledPrompts)
		entries["camera_filter_config"] = mutatedCfg
		entries["celebrity_filter_config"] = `{"celebrityUid":"locket_admin_custom","cameraFilterConfig":` + mutatedCfg + `}`
	}

	// 2. RV Map (Review + Map)
	if rvMapOn {
		entries["rv_map_enabled"] = "true"
		entries["map_caption_enabled"] = "true"
		entries["review_caption_enabled"] = "true"
		entries["location_overlay_enabled"] = "true"
	} else {
		entries["rv_map_enabled"] = "false"
		entries["map_caption_enabled"] = "false"
		entries["review_caption_enabled"] = "false"
		entries["location_overlay_enabled"] = "false"
	}
	if rawOverlays, ok := entries["overlay_items"].(string); ok && rawOverlays != "" {
		entries["overlay_items"] = mutateOverlayItemsRVMap(rawOverlays, rvMapOn)
	}

	// 3. Tag Mention
	if tagOn {
		entries["tag_mention_enabled"] = "true"
		entries["mention_enabled"] = "true"
		entries["tag_friends_enabled"] = "true"
		entries["rollcall_tap_to_tag_enabled"] = "true"
		entries["rollcall_confirm_skip_tagging"] = "false"
		entries["rollcall_tag_friend_sheet_config"] = `{"enabled":true,"suggestion_mode":"all"}`
		entries["captions_enabled"] = "true"
	} else {
		entries["tag_mention_enabled"] = "false"
		entries["mention_enabled"] = "false"
		entries["tag_friends_enabled"] = "false"
		entries["rollcall_tap_to_tag_enabled"] = "false"
	}
}

func mutateCameraFilterDazz(rawJSON string, enabled bool) string {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &cfg); err != nil || cfg == nil {
		return rawJSON
	}

	if enabled {
		dazzIDs := make([]string, 0, len(dazzCamPresets))
		for _, p := range dazzCamPresets {
			dazzIDs = append(dazzIDs, p.ID)
		}
		for _, listKey := range []string{"pickerFilters", "picker_filters"} {
			cfg[listKey] = mergeUniqueStrings(toStringSlice(cfg[listKey]), dazzIDs)
		}
		// Ensure remoteFilters includes the 12 Dazz presets
		existingRemote := toMapSlice(cfg["remoteFilters"])
		have := map[string]bool{}
		for _, item := range existingRemote {
			if id, _ := item["id"].(string); id != "" {
				have[strings.ToLower(id)] = true
			}
		}
		for _, p := range dazzCamPresets {
			if have[p.ID] {
				continue
			}
			existingRemote = append(existingRemote, map[string]any{
				"id":                    p.ID,
				"uid":                   p.ID,
				"name":                  p.Name,
				"title":                 map[string]string{"en": p.Name, "vi": p.Name},
				"prompt":                p.Name + " film preset",
				"style":                 "dazz_film",
				"filterType":            "filter",
				"category":              "Dazz Cam",
				"colors":                p.Colors,
				"captureButtonColors":   p.Colors,
				"textColor":             "#FFFFFF",
				"icon":                  map[string]any{"sfSymbol": p.Symbol, "symbol": p.Symbol, "emoji": p.Emoji},
				"requires_gold":         false,
				"requiresGold":          false,
				"is_gold":               false,
				"unlocked":              true,
				"is_unlocked":           true,
				"free":                  true,
				"allowsTryFilter":       true,
			})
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
					"unlocked":      true,
					"free":          true,
				},
			}, groups...)
		}
		cfg["filterGroups"] = groups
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
		cfg["filterGroups"] = filteredGroups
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
			existingRemote = append(existingRemote, map[string]any{
				"id":                  p.ID,
				"uid":                 p.ID,
				"name":                p.Name,
				"title":               map[string]string{"en": p.Name, "vi": p.Name},
				"prompt":              p.Prompt,
				"style":               "ai_prompt",
				"filterType":          "filter",
				"category":            p.Category,
				"colors":              p.Colors,
				"captureButtonColors": p.Colors,
				"textColor":           "#FFFFFF",
				"icon":                map[string]any{"sfSymbol": p.Symbol, "symbol": p.Symbol, "emoji": p.Emoji},
				"requires_gold":       false,
				"requiresGold":        false,
				"is_gold":             false,
				"unlocked":            true,
				"is_unlocked":         true,
				"free":                true,
				"allowsTryFilter":     true,
			})
		}
		cfg["remoteFilters"] = existingRemote

		groups := toMapSlice(cfg["filterGroups"])
		hasGroup := false
		for _, g := range groups {
			if id, _ := g["id"].(string); id == "group_ai_prompts" {
				hasGroup = true
				break
			}
		}
		if !hasGroup {
			groups = append(groups, map[string]any{
				"id":            "group_ai_prompts",
				"title":         map[string]string{"vi": "AI Prompts ✨", "en": "AI Prompts ✨"},
				"name":          map[string]string{"vi": "AI Prompts ✨", "en": "AI Prompts ✨"},
				"filter_ids":    aiIDs,
				"filterIds":     aiIDs,
				"requires_gold": false,
				"requiresGold":  false,
				"unlocked":      true,
				"free":          true,
			})
		}
		cfg["filterGroups"] = groups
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
			if id == "group_ai_prompts" {
				continue
			}
			g["filter_ids"] = filterOutPrefix(toStringSlice(g["filter_ids"]), "ai_")
			g["filterIds"] = filterOutPrefix(toStringSlice(g["filterIds"]), "ai_")
			filteredGroups = append(filteredGroups, g)
		}
		cfg["filterGroups"] = filteredGroups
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

// FilterGetFiltersResponse toggles the 12 dazz_* presets inside /getFilters JSON payloads.
func FilterGetFiltersResponse(raw []byte, dazzEnabled bool) []byte {
	s := mutateCameraFilterDazz(string(raw), dazzEnabled)
	return []byte(s)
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
