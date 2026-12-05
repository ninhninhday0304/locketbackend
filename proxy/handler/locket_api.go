package handler

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
)

// LocketFalseFlags: các cờ bị ép `false` (xoá paywall / mo khoa).
var LocketFalseFlags = []string{
	"is_locked",
	"locked",
	"requires_gold",
	"require_gold",
	"gold_only",
	"is_gold_only",
	"paywall",
	"show_paywall",
	"blurred",
	"is_blurred",
	"show_upsell",
	"upsell",
	"needs_gold",
}

// LocketTrueFlags: các cờ bị ép `true` (được xem / dùng miễn phí).
var LocketTrueFlags = []string{
	"can_view",
	"unlocked",
	"is_unlocked",
	"is_free",
	"free",
	"can_use_filter",
	"can_use_filters",
	"can_use_gold_features",
	"can_generate_filtered_image",
	"can_create_filtered_image",
	"has_ai_access",
	"filter_access",
	"allowed",
}

// LocketClearURLKeys: các key chứa URL ảnh gốc (không làm mờ).
var LocketClearURLKeys = []string{
	"unblurred_url",
	"unlocked_url",
	"original_url",
	"clear_url",
	"result_url",
	"transformed_image_url",
	"source_url",
}

// LocketBlurURLKeys: các key chứa URL ảnh làm mờ (sẽ bị thay bằng URL gốc).
var LocketBlurURLKeys = []string{
	"blurred_url",
	"blurred_image_url",
	"preview_url",
}

// feedEndpoints là các endpoint KHÔNG được đổi 400/402/403 sang 200.
//
// Danh sách bạn bè / feed phải giữ nguyên status để app không bị "vỡ" layout.
var feedEndpoints = []string{
	"getFriends",
	"getUsers",
	"fetchFriends",
	"getRecipients",
	"moments",
	"contacts",
}

// IsFeedOrFriendsEndpoint kiểm tra path có thuộc nhóm feed/bạn bè hay không.
func IsFeedOrFriendsEndpoint(path string) bool {
	p := strings.ToLower(path)
	for _, key := range feedEndpoints {
		if strings.Contains(p, strings.ToLower(key)) {
			return true
		}
	}
	return false
}

// IsChangeProfileInfo kiểm tra request đổi profile (luôn trả 200 + badge Gold).
func IsChangeProfileInfo(path string) bool {
	return strings.Contains(strings.ToLower(path), "changeprofileinfo")
}

// ChangeProfileInfoMockResponse trả JSON giả cho changeProfileInfo.
//
// App cần phản hồi 200 ngay lập tức để hiện badge Gold lên profile.
func ChangeProfileInfoMockResponse() []byte {
	return []byte(`{"ok":true,"data":{"badge":"locket_gold","badge_tier":"gold","badge_label":"B1sTeam Gold","badge_owner":"B1sTeam","show_badge":true,"is_gold":true,"has_gold":true,"gold":true,"gold_subscription":true,"has_gold_subscription":true,"tier":"gold","subscription_status":"active","success":true},"result":{"badge":"locket_gold","badge_tier":"gold","badge_label":"B1sTeam Gold","badge_owner":"B1sTeam","show_badge":true,"is_gold":true,"has_gold":true,"gold":true,"gold_subscription":true,"has_gold_subscription":true,"tier":"gold","subscription_status":"active","success":true}}`)
}

// ApplyGoldBadge gắn các trường badge Gold vào 1 object.
func ApplyGoldBadge(target map[string]any) {
	ApplyGoldBadgeWithSettings(target, nil)
}

// ApplyGoldBadgeWithSettings attaches Gold/Celebrity/Custom badge fields using live Locket settings.
func ApplyGoldBadgeWithSettings(target map[string]any, settings *GlobalLocketSettings) {
	if target == nil {
		return
	}
	badgeType := "locket_gold"
	badgeLabel := "LocketVPS Gold"
	badgeOwner := "LocketVPS"
	if settings != nil {
		if !settings.GoldBadgeEnabled {
			return
		}
		if settings.BadgeType != "" {
			badgeType = settings.BadgeType
		}
		if settings.BadgeLabel != "" {
			badgeLabel = settings.BadgeLabel
		}
		if settings.BadgeOwner != "" {
			badgeOwner = settings.BadgeOwner
		}
	}
	target["badge"] = badgeType
	target["badge_tier"] = "gold"
	target["badge_label"] = badgeLabel
	target["badge_owner"] = badgeOwner
	target["show_badge"] = true
	target["is_gold"] = true
	target["has_gold"] = true
	target["gold"] = true
	target["gold_subscription"] = true
	target["has_gold_subscription"] = true
	target["tier"] = "gold"
	target["subscription_status"] = "active"
	target["beta_features_enabled"] = true
	target["has_beta_access"] = true
	target["can_use_live_photos"] = true
	target["can_use_groups"] = true
	target["can_use_rollcall"] = true
	target["can_use_rewind"] = true
	target["can_use_streak_recovery"] = true
	target["can_view_moment_views"] = true
	target["can_use_camera_themes"] = true
}

// RewriteLocketAPI xử lý JSON từ API Locket:
//
//   - gỡ paywall / mở khoá ảnh (xoá blurred, thay URL ảnh mờ bằng URL gốc)
//   - gắn badge Gold cho mọi object có `uid`
//
// Hàm idempotent: chạy lại trên output cũng cho ra kết quả giống hệt.
func RewriteLocketAPI(body []byte) []byte {
	return RewriteLocketAPIWithSettings(body, nil)
}

// RewriteLocketAPIWithSettings unlocks paywalls/blurred moments and attaches configured badges.
func RewriteLocketAPIWithSettings(body []byte, settings *GlobalLocketSettings) []byte {
	return RewriteLocketAPIForUser(body, settings, nil)
}

// RewriteLocketAPIForUser enforces per-user setgate blocking & custom badge overrides on Locket API responses.
func RewriteLocketAPIForUser(body []byte, settings *GlobalLocketSettings, gate *GateDecision) []byte {
	if len(body) == 0 {
		return body
	}
	if gate != nil && gate.GateBlocked {
		return body
	}
	eff := settings
	if gate != nil && gate.CustomBadgeLabel != "" {
		var copied GlobalLocketSettings
		if settings != nil {
			copied = *settings
		} else {
			copied = DefaultLocketSettings().Global
		}
		copied.BadgeLabel = gate.CustomBadgeLabel
		eff = &copied
	}
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return body
	}

	rewriteLocketNode(root, eff)

	cleaned, err := json.Marshal(root)
	if err != nil {
		return body
	}
	return cleaned
}

// rewriteLocketNode duyệt cây JSON và áp dụng quy tắc Gold cho từng object.
func rewriteLocketNode(node any, settings *GlobalLocketSettings) {
	switch v := node.(type) {
	case map[string]any:
		clearURL := findClearURL(v)

		for _, flag := range LocketFalseFlags {
			v[flag] = false
		}
		for _, flag := range LocketTrueFlags {
			v[flag] = true
		}

		if clearURL != "" {
			for _, key := range LocketBlurURLKeys {
				if _, exists := v[key]; exists {
					v[key] = clearURL
				}
			}
		}

		if _, hasUID := v["uid"]; hasUID {
			ApplyGoldBadgeWithSettings(v, settings)
		} else if _, hasEmail := v["email"]; hasEmail {
			ApplyGoldBadgeWithSettings(v, settings)
		} else if _, hasUserID := v["user_id"]; hasUserID {
			ApplyGoldBadgeWithSettings(v, settings)
		}

		for _, val := range v {
			rewriteLocketNode(val, settings)
		}
	case []any:
		for _, item := range v {
			rewriteLocketNode(item, settings)
		}
	}
}

// findClearURL tìm URL ảnh gốc (không làm mờ) trong 1 object.
func findClearURL(obj map[string]any) string {
	for _, key := range LocketClearURLKeys {
		if s, ok := obj[key].(string); ok && strings.HasPrefix(s, "http") {
			return s
		}
	}
	return ""
}

// IsGetLatestMoment checks whether path is the iOS WidgetKit getLatestMoment endpoint.
func IsGetLatestMoment(path string) bool {
	return strings.Contains(strings.ToLower(path), "getlatestmoment")
}

// RewriteGetLatestMomentWidget overlays the active widget frame onto result.data[0].thumbnail_url
// at 2048x2048 Lossless PNG in VPS RAM and preserves the rest of result.data intact.
func RewriteGetLatestMomentWidget(ctx context.Context, body []byte, frameURL string, localDirs []string, cacheDir, publicBaseURL string, dim int) []byte {
	if len(body) == 0 || strings.TrimSpace(frameURL) == "" {
		return body
	}
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil || root == nil {
		return body
	}
	res, ok := root["result"].(map[string]any)
	if !ok || res == nil {
		return body
	}
	arr, ok := res["data"].([]any)
	if !ok || len(arr) == 0 {
		return body
	}
	first, ok := arr[0].(map[string]any)
	if !ok || first == nil {
		return body
	}
	origThumb, _ := first["thumbnail_url"].(string)
	if origThumb == "" {
		return body
	}

	framedURL, err := CompositeWidgetMomentPNG2048(ctx, origThumb, frameURL, localDirs, cacheDir, publicBaseURL, dim)
	if err != nil || framedURL == "" || framedURL == origThumb {
		return body
	}

	first["thumbnail_url"] = framedURL
	sum := md5.Sum([]byte(framedURL))
	first["md5"] = hex.EncodeToString(sum[:])
	arr[0] = first
	res["data"] = arr
	root["result"] = res

	out, err := json.Marshal(root)
	if err != nil {
		return body
	}
	return out
}

// RewriteMomentOverlayResponse unlocks paywalled overlay recommendations/items from
// /getMomentOverlayData and /getMomentOverlayRecommendations and merges custom VIP sections.
func RewriteMomentOverlayResponse(body []byte, settings *GlobalLocketSettings, gate *GateDecision, profile *UserCustomProfile) []byte {
	if gate != nil && gate.GateBlocked {
		return body
	}
	var root map[string]any
	if len(body) > 0 {
		_ = json.Unmarshal(body, &root)
	}
	if root == nil {
		root = map[string]any{"result": map[string]any{"status": 200, "data": map[string]any{}}}
	}
	delete(root, "error")
	delete(root, "errors")

	rewriteLocketNode(root, settings)

	// Build merged sections including built-in animated GIFs & per-user custom overlays from /tuy-chinh
	mergedJSON := normalizedTommmOverlayItems("")
	if profile != nil && mergedJSON != "" {
		mergedJSON = profile.MergeOverlaySections(mergedJSON)
	}
	sections := parseOverlaySectionsSlice(mergedJSON)
	if profile != nil && profile.HasDisabledFeature("caption_gif") {
		sections = stripGIFOverlaysFromSections(sections)
	}
	if len(sections) == 0 {
		out, err := json.Marshal(root)
		if err != nil {
			return body
		}
		return out
	}

	mergeSectionsIntoSlice := func(existing []any) []any {
		haveSec := map[string]bool{}
		out := make([]any, 0, len(existing)+len(sections))
		for _, el := range existing {
			out = append(out, el)
			if m, ok := el.(map[string]any); ok {
				if sName, _ := m["section"].(string); sName != "" {
					haveSec[strings.ToLower(strings.TrimSpace(sName))] = true
				}
			}
		}
		for _, sec := range sections {
			sName, _ := sec["section"].(string)
			if sName == "" || haveSec[strings.ToLower(strings.TrimSpace(sName))] {
				continue
			}
			out = append(out, sec)
		}
		return out
	}

	cats, flatOverlays, rankedExtras := convertSectionsToOverlayV2(sections)

	mergeOverlayV2Data := func(dMap map[string]any) {
		if exRanked, ok := dMap["ranked"].([]any); ok {
			dMap["ranked"] = mergeRankedOverlays(exRanked, rankedExtras)
			return
		}
		for _, lk := range []string{"overlay_items", "sections", "items", "recommendations"} {
			if arr, ok := dMap[lk].([]any); ok {
				dMap[lk] = mergeSectionsIntoSlice(arr)
			}
		}
		if _, has := dMap["overlay_items"]; !has {
			dMap["overlay_items"] = sections
		}
		if _, has := dMap["sections"]; !has {
			dMap["sections"] = sections
		}
		if _, has := dMap["type"]; !has {
			dMap["type"] = "moment_overlays"
		}
		exCats, _ := dMap["categories"].([]any)
		exOverlays, _ := dMap["overlays"].([]any)
		dMap["categories"] = mergeOverlayCategories(exCats, cats)
		dMap["overlays"] = mergeOverlayFlatItems(exOverlays, flatOverlays)
	}

	injected := false
	resMap, _ := root["result"].(map[string]any)
	if resMap != nil {
		if dMap, ok := resMap["data"].(map[string]any); ok && dMap != nil {
			mergeOverlayV2Data(dMap)
			injected = true
		} else if arr, ok := resMap["data"].([]any); ok {
			if len(arr) == 0 {
				resMap["data"] = sections
				injected = true
			} else if first, ok := arr[0].(map[string]any); ok {
				if _, hasSec := first["section"]; hasSec {
					resMap["data"] = mergeSectionsIntoSlice(arr)
					injected = true
				}
			}
		}
		for _, lk := range []string{"overlay_items", "sections"} {
			if arr, ok := resMap[lk].([]any); ok {
				resMap[lk] = mergeSectionsIntoSlice(arr)
				injected = true
			}
		}
	}
	if !injected {
		if dMap, ok := root["data"].(map[string]any); ok && dMap != nil {
			mergeOverlayV2Data(dMap)
			injected = true
		} else {
			for _, lk := range []string{"overlay_items", "sections"} {
				if arr, ok := root[lk].([]any); ok {
					root[lk] = mergeSectionsIntoSlice(arr)
					injected = true
				}
			}
		}
	}
	if !injected {
		if resMap == nil {
			resMap = map[string]any{}
		}
		delete(resMap, "error")
		delete(resMap, "errors")
		resMap["status"] = 200
		d := map[string]any{"type": "moment_overlays"}
		mergeOverlayV2Data(d)
		resMap["data"] = d
		root["result"] = resMap
	}

	out, err := json.Marshal(root)
	if err != nil {
		return body
	}
	return out
}

func isGIFImageRef(ref any) bool {
	m, ok := ref.(map[string]any)
	if !ok || m == nil {
		return false
	}
	u := strings.ToLower(strings.TrimSpace(strVal(m["data"])))
	if u == "" {
		return false
	}
	cleanURL := strings.SplitN(u, "?", 2)[0]
	return strings.HasSuffix(cleanURL, ".gif") || strings.Contains(u, "/captions_anim/")
}

func isGIFCaptionObject(capMap map[string]any) bool {
	if capMap == nil {
		return false
	}
	if bg, ok := capMap["background"].(map[string]any); ok && isGIFImageRef(bg["image"]) {
		return true
	}
	return isGIFImageRef(capMap["icon"])
}

func stripGIFOverlaysFromSections(sections []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(sections))
	for _, sec := range sections {
		kept := make([]map[string]any, 0)
		for _, it := range toMapSlice(sec["items"]) {
			capMap, _ := it["caption"].(map[string]any)
			if isGIFCaptionObject(capMap) {
				continue
			}
			kept = append(kept, it)
		}
		if len(kept) > 0 {
			cp := cloneMapShallow(sec)
			cp["items"] = kept
			out = append(out, cp)
		}
	}
	return out
}

func overlayCategoryID(secName string, idx int) string {
	low := strings.ToLower(strings.TrimSpace(secName))
	switch {
	case low == "general" || strings.HasSuffix(low, " general"):
		return "general"
	case low == "decorative" || strings.Contains(low, "decorative by locket"):
		return "decorative"
	case strings.Contains(low, "holiday"):
		return "seasonal"
	case strings.Contains(low, "gif") || strings.Contains(low, "mp4"):
		return "gif_mp4_animated"
	}
	var sb strings.Builder
	prevUnderscore := false
	for _, r := range low {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && sb.Len() > 0 {
			sb.WriteByte('_')
			prevUnderscore = true
		}
	}
	slug := strings.Trim(sb.String(), "_")
	if slug == "" {
		return "custom_" + strconv.Itoa(idx+1)
	}
	return slug
}

func convertSectionsToOverlayV2(sections []map[string]any) ([]map[string]any, []map[string]any, []map[string]any) {
	cats := make([]map[string]any, 0, len(sections))
	catSeen := map[string]bool{}
	overlays := make([]map[string]any, 0, len(sections)*8)
	ranked := make([]map[string]any, 0, 48)
	order := 2000
	prob := 0.96
	for si, sec := range sections {
		secName, _ := sec["section"].(string)
		secName = strings.TrimSpace(secName)
		if secName == "" {
			continue
		}
		catID := overlayCategoryID(secName, si)
		if !catSeen[catID] {
			catSeen[catID] = true
			cats = append(cats, map[string]any{"id": catID, "title": secName})
		}
		for _, it := range toMapSlice(sec["items"]) {
			oid, _ := it["overlay_id"].(string)
			capObj, _ := it["caption"].(map[string]any)
			if oid == "" || capObj == nil {
				continue
			}
			alt := strings.TrimSpace(strVal(capObj["text"]))
			if alt == "" {
				alt = secName
			}
			ov := map[string]any{
				"overlay_id":   oid,
				"overlay_type": "caption",
				"category":     catID,
				"sort_order":   order,
				"alt_text":     alt,
				"data":         capObj,
			}
			overlays = append(overlays, ov)
			order++
			if len(ranked) < 48 && (catID == "gif_mp4_animated" || isGIFCaptionObject(capObj) || strings.HasPrefix(oid, "caption:user_")) {
				ctype := strVal(capObj["type"])
				if ctype == "" {
					ctype = "static_content"
				}
				ranked = append(ranked, map[string]any{
					"candidate": map[string]any{
						"id":              oid,
						"overlay_id":      oid,
						"caption_type":    ctype,
						"display_text":    alt,
						"use_count":       0,
						"suggested_count": 0,
						"availability":    "evergreen",
					},
					"probability": prob,
				})
				if prob > 0.55 {
					prob -= 0.01
				}
			}
		}
	}
	return cats, overlays, ranked
}

func mergeOverlayCategories(existing []any, extra []map[string]any) []any {
	have := map[string]bool{}
	out := make([]any, 0, len(existing)+len(extra))
	var generalEl any
	for _, el := range existing {
		m, ok := el.(map[string]any)
		if !ok {
			continue
		}
		cid := strings.ToLower(strVal(m["id"]))
		if cid == "" || have[cid] {
			continue
		}
		have[cid] = true
		if cid == "general" && generalEl == nil {
			generalEl = m
		} else {
			out = append(out, m)
		}
	}
	customTop := make([]any, 0, len(extra))
	for _, c := range extra {
		cid := strings.ToLower(strVal(c["id"]))
		if cid == "" || have[cid] {
			continue
		}
		have[cid] = true
		customTop = append(customTop, c)
	}
	res := make([]any, 0, len(customTop)+len(out)+1)
	if generalEl != nil {
		res = append(res, generalEl)
	}
	res = append(res, customTop...)
	res = append(res, out...)
	return res
}

func mergeOverlayFlatItems(existing []any, extra []map[string]any) []any {
	have := map[string]bool{}
	out := make([]any, 0, len(existing)+len(extra))
	for _, ov := range extra {
		oid := strings.ToLower(strVal(ov["overlay_id"]))
		if oid == "" || have[oid] {
			continue
		}
		have[oid] = true
		out = append(out, ov)
	}
	for _, el := range existing {
		m, ok := el.(map[string]any)
		if !ok {
			continue
		}
		oid := strings.ToLower(strVal(m["overlay_id"]))
		if oid == "" || have[oid] {
			continue
		}
		have[oid] = true
		out = append(out, m)
	}
	return out
}

func mergeRankedOverlays(existing []any, extra []map[string]any) []any {
	have := map[string]bool{}
	out := make([]any, 0, len(existing)+len(extra))
	for _, r := range extra {
		cand, _ := r["candidate"].(map[string]any)
		oid := strings.ToLower(strVal(cand["overlay_id"]))
		if oid == "" || have[oid] {
			continue
		}
		have[oid] = true
		out = append(out, r)
	}
	for _, el := range existing {
		m, ok := el.(map[string]any)
		if !ok {
			continue
		}
		cand, _ := m["candidate"].(map[string]any)
		oid := strings.ToLower(strVal(cand["overlay_id"]))
		if oid != "" && have[oid] {
			continue
		}
		if oid != "" {
			have[oid] = true
		}
		out = append(out, m)
	}
	return out
}
