package handler

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed tommm_overlay_items.json
var tommmOverlayItemsJSON string

//go:embed nnat_overlay_sections.json
var nnatOverlaySectionsJSON []byte

//go:embed tommm_filters.json
var tommmFiltersJSON string

type tommmFilterPack struct {
	FilterGroups  []map[string]any `json:"filterGroups"`
	RemoteFilters []map[string]any `json:"remoteFilters"`
	PickerFilters []string         `json:"pickerFilters"`
}

var validOverlayCaptionTypes = map[string]bool{
	"standard":       true,
	"color_palette":  true,
	"review":         true,
	"music":          true,
	"location":       true,
	"weather":        true,
	"time":           true,
	"streak":         true,
	"star_sign":      true,
	"locket_count":   true,
	"static_content": true,
}

func parseOverlaySectionsSlice(raw string) []map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var sections []map[string]any
	if err := json.Unmarshal([]byte(raw), &sections); err != nil {
		return nil
	}
	return sections
}

func cloneMapShallow(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func sanitizeOverlayItem(it map[string]any) (map[string]any, string, bool) {
	if it == nil {
		return nil, "", false
	}
	oid, _ := it["overlay_id"].(string)
	if oid == "" {
		return nil, "", false
	}
	capMap, _ := it["caption"].(map[string]any)
	if capMap == nil {
		return nil, "", false
	}
	ctype, _ := capMap["type"].(string)
	if !validOverlayCaptionTypes[ctype] {
		return nil, "", false
	}
	cp := cloneMapShallow(it)
	return cp, oid, true
}

// MergedOverlaySectionsList merges tommm, existing RC entries, and NNAT VIP overlay sections
// while keeping only Swift 2.75.0-valid caption types and preserving deterministic sort_order.
func MergedOverlaySectionsList(existingOverlayItemsJSON string) []map[string]any {
	sources := [][]map[string]any{
		parseOverlaySectionsSlice(tommmOverlayItemsJSON),
		parseOverlaySectionsSlice(existingOverlayItemsJSON),
		parseOverlaySectionsSlice(string(nnatOverlaySectionsJSON)),
	}

	sectionIdx := map[string]int{}
	sections := make([]map[string]any, 0, 32)
	seenItem := map[string]bool{}
	seenSectionItem := map[string]map[string]bool{}

	for _, src := range sources {
		for _, sec := range src {
			secName, _ := sec["section"].(string)
			secName = strings.TrimSpace(secName)
			if secName == "" {
				continue
			}
			secKey := strings.ToLower(secName)
			idx, exists := sectionIdx[secKey]
			if !exists {
				idx = len(sections)
				sectionIdx[secKey] = idx
				sections = append(sections, map[string]any{
					"section": secName,
					"items":   []map[string]any{},
				})
				seenSectionItem[secKey] = map[string]bool{}
			}
			curItems := sections[idx]["items"].([]map[string]any)
			for _, rawItem := range toMapSlice(sec["items"]) {
				cleanItem, oid, ok := sanitizeOverlayItem(rawItem)
				if !ok {
					continue
				}
				// Global dedup prevents duplicate captions across sections, while section map protects intra-section repeats.
				if seenItem[oid] || seenSectionItem[secKey][oid] {
					continue
				}
				seenItem[oid] = true
				seenSectionItem[secKey][oid] = true
				curItems = append(curItems, cleanItem)
			}
			sections[idx]["items"] = curItems
		}
	}

	nonEmpty := make([]map[string]any, 0, len(sections))
	order := 0
	for _, sec := range sections {
		items := sec["items"].([]map[string]any)
		if len(items) == 0 {
			continue
		}
		for _, it := range items {
			it["sort_order"] = order
			order++
		}
		sec["items"] = items
		nonEmpty = append(nonEmpty, sec)
	}
	return nonEmpty
}

func normalizedTommmOverlayItems(existing string) string {
	sections := MergedOverlaySectionsList(existing)
	if len(sections) == 0 {
		return strings.TrimSpace(tommmOverlayItemsJSON)
	}
	b, err := json.Marshal(sections)
	if err != nil {
		return strings.TrimSpace(tommmOverlayItemsJSON)
	}
	return string(b)
}

// ApplyTommmPackToRCEntries merges tommm's Rollcall/Rewind templates, all sanitized caption sections,
// and custom filter groups/presets into Firebase Remote Config entries.
func ApplyTommmPackToRCEntries(entries map[string]any, settings *GlobalLocketSettings) {
	if entries == nil {
		return
	}

	entries["rollcall_share_templates"] = `{"templates":["bold","pop_off","stacking","full_screen","shadow_box","collage","pop_collage"],"random_order":true}`
	entries["time_travel_rewind_v2_share_templates"] = `{"templates":["rounded_square","grid_collage","cutout_collage","rounded_square_bold","wall_calendar"],"random_order":false}`

	existingOI, _ := entries["overlay_items"].(string)
	if normOverlays := normalizedTommmOverlayItems(existingOI); normOverlays != "" {
		entries["overlay_items"] = normOverlays
	}

	// Merge overlay_dynamic_captions extras (include static_content + custom for dynamic overlays)
	if rawDyn, ok := entries["overlay_dynamic_captions"].(string); ok && rawDyn != "" {
		var dyn []string
		if json.Unmarshal([]byte(rawDyn), &dyn) == nil {
			dyn = mergeUniqueStrings(dyn, []string{
				"standard", "color_palette", "review", "music", "location",
				"weather", "time", "streak", "star_sign", "party_time",
				"locket_count", "good_morning", "goodnight", "ootd", "miss_you",
				"custom", "static_content",
			})
			if b, err := json.Marshal(dyn); err == nil {
				entries["overlay_dynamic_captions"] = string(b)
			}
		}
	}

	// Merge tommm filter groups & presets into camera_filter_config
	rawCfg, ok := entries["camera_filter_config"].(string)
	if !ok || rawCfg == "" {
		return
	}
	var cfg map[string]any
	if json.Unmarshal([]byte(rawCfg), &cfg) != nil || cfg == nil {
		return
	}
	pack, ok := resolveTommmFilterPack()
	if !ok {
		return
	}

	existingRemote := toMapSlice(cfg["remoteFilters"])
	haveRemote := map[string]bool{}
	for _, item := range existingRemote {
		if id, _ := item["id"].(string); id != "" {
			haveRemote[strings.ToLower(id)] = true
		}
	}
	for _, rf := range pack.RemoteFilters {
		id, _ := rf["id"].(string)
		if id == "" {
			id, _ = rf["uid"].(string)
		}
		if id != "" && !haveRemote[strings.ToLower(id)] {
			haveRemote[strings.ToLower(id)] = true
			existingRemote = append(existingRemote, rf)
		}
	}
	cfg["remoteFilters"] = existingRemote

	existingGroups := toMapSlice(cfg["filterGroups"])
	haveGroup := map[string]bool{}
	for _, g := range existingGroups {
		if id, _ := g["id"].(string); id != "" {
			haveGroup[strings.ToLower(id)] = true
		}
	}
	for _, g := range pack.FilterGroups {
		id, _ := g["id"].(string)
		if id != "" && !haveGroup[strings.ToLower(id)] {
			haveGroup[strings.ToLower(id)] = true
			existingGroups = append(existingGroups, g)
		}
	}
	cfg["filterGroups"] = existingGroups
	cfg["filter_groups"] = existingGroups
	cfg["sheetFilters"] = existingGroups
	cfg["sheet_filters"] = existingGroups

	for _, lk := range []string{"pickerFilters", "picker_filters"} {
		cfg[lk] = mergeUniqueStrings(toStringSlice(cfg[lk]), pack.PickerFilters)
	}

	if out, err := json.Marshal(cfg); err == nil {
		entries["camera_filter_config"] = string(out)
	}
}

func resolveTommmFilterPack() (tommmFilterPack, bool) {
	var pack tommmFilterPack
	base := assetLocalBase()
	if base == "" {
		base = "https://locketgoldletuan.click"
	}
	resolved := strings.ReplaceAll(tommmFiltersJSON, "__TOMMM_ASSET_BASE__", base+"/cdn/tommm")
	if err := json.Unmarshal([]byte(resolved), &pack); err != nil {
		return tommmFilterPack{}, false
	}
	return pack, true
}
