package handler

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
)

//go:embed ptb_frames.json
var ptbFramesJSON []byte

type ptbRawFrame struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	URL      string `json:"url"`
	BG       string `json:"bg"`
}

func ptbCategorySlug(cat string) string {
	switch cat {
	case "PhotoBooth 4 ảnh":
		return "group_ptb_4cut"
	case "PhotoBooth 2 ảnh":
		return "group_ptb_2cut"
	case "PhotoBooth 3 ảnh":
		return "group_ptb_3cut"
	case "Khung 1 ảnh":
		return "group_ptb_1cut"
	case "Trend":
		return "group_ptb_trend"
	case "Frames":
		return "group_ptb_frames"
	case "Comment TikTok":
		return "group_ptb_comments"
	case "Tâm Trạng & Cà Khịa":
		return "group_ptb_mood"
	default:
		return "group_ptb_extra"
	}
}

func ptbFilterPack() tommmFilterPack {
	var raw map[string]ptbRawFrame
	if err := json.Unmarshal(ptbFramesJSON, &raw); err != nil || len(raw) == 0 {
		return tommmFilterPack{}
	}
	ids := make([]string, 0, len(raw))
	for id := range raw {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	filters := make([]map[string]any, 0, len(ids))
	groupOrder := []string{}
	groupMap := map[string][]string{}
	groupTitle := map[string]string{}

	for _, id := range ids {
		item := raw[id]
		if !strings.HasPrefix(item.URL, "https://") {
			continue
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = id
		}
		cat := strings.TrimSpace(item.Category)
		if cat == "" {
			cat = "PhotoBooth"
		}
		bg := strings.TrimSpace(item.BG)
		if bg == "" {
			bg = "#18181B"
		}
		colors := []string{bg, "#18181B"}
		filters = append(filters, map[string]any{
			"id":                  id,
			"uid":                 id,
			"name":                name,
			"prompt":              name + " frame",
			"style":               "legacy",
			"type":                "overlay",
			"filterType":          "overlay",
			"overlay":             true,
			"category":            cat,
			"tintColor":           bg,
			"imageUrl":            item.URL,
			"iconUrl":             item.URL,
			"overlayImageUrl":     item.URL,
			"overlayImageURL":     item.URL,
			"outputUrl":           item.URL,
			"productUrl":          nil,
			"colors":              colors,
			"captureButtonColors": colors,
			"textColor":           "#FFFFFF",
			"referenceImages":     []any{},
			"icon": map[string]any{
				"url":         item.URL,
				"iconUrl":     item.URL,
				"remoteImage": item.URL,
				"sfSymbol":    "camera.filters",
				"symbol":      "camera.filters",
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
		gid := ptbCategorySlug(cat)
		if _, seen := groupMap[gid]; !seen {
			groupOrder = append(groupOrder, gid)
			groupTitle[gid] = cat
		}
		groupMap[gid] = append(groupMap[gid], id)
	}

	groups := make([]map[string]any, 0, len(groupOrder))
	for _, gid := range groupOrder {
		gids := groupMap[gid]
		title := groupTitle[gid]
		groups = append(groups, map[string]any{
			"id":            gid,
			"title":         map[string]string{"vi": title, "en": title},
			"name":          map[string]string{"vi": title, "en": title},
			"filter_ids":    gids,
			"filterIds":     gids,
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
	return tommmFilterPack{
		FilterGroups:  groups,
		RemoteFilters: filters,
		PickerFilters: ids,
	}
}
