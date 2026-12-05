package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBetaFlagsFollowFilterFlow(t *testing.T) {
	upstream := []byte(`{"entries":{"flag_29":"beta_v29","v2_refresh":"true"},"state":"NO_CHANGE","templateVersion":"1"}`)
	out, err := InjectFirebaseForUser(upstream, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("InjectFirebaseForUser failed: %v", err)
	}
	if len(out) >= 450000 {
		t.Fatalf("RC payload too large for Firebase SDK: %d bytes", len(out))
	}
	var root map[string]any
	if err := json.Unmarshal(out, &root); err != nil {
		t.Fatalf("invalid root json: %v", err)
	}
	entries := root["entries"].(map[string]any)
	if entries["flag_29"] != "beta_v29" {
		t.Fatalf("expected upstream flag_29 preserved, got %v", entries["flag_29"])
	}
	if entries["v2_refresh"] != "true" {
		t.Fatalf("expected upstream v2_refresh preserved, got %v", entries["v2_refresh"])
	}
	var lp map[string]any
	if err := json.Unmarshal([]byte(entries["live_photos"].(string)), &lp); err != nil || lp["video"] != true {
		t.Fatalf("live_photos missing video=true: %v", entries["live_photos"])
	}
	var js map[string]any
	if err := json.Unmarshal([]byte(entries["journal_settings"].(string)), &js); err != nil {
		t.Fatalf("invalid journal_settings: %v", err)
	}
	ind := js["overlay_indicators"].(map[string]any)
	if ind["location"] != true || js["focus_animation"] != true || js["friends_button"] != true {
		t.Fatalf("journal_settings beta fields not enabled: %v", js)
	}
	var fg map[string]string
	if err := json.Unmarshal([]byte(entries["feature_gates"].(string)), &fg); err != nil {
		t.Fatalf("invalid feature_gates: %v", err)
	}
	var fgo map[string]bool
	if err := json.Unmarshal([]byte(entries["feature_gates_override"].(string)), &fgo); err != nil {
		t.Fatalf("invalid feature_gates_override (must decode [String: Bool]): %v", err)
	}
	wants := []string{"live_photos", "livePhotos", "rv_map", "rvMap", "dazz_cam", "dazzCam", "camera_styles", "cameraStyles", "camera_styles_enabled", "camera_viewfinder_controls", "cameraViewfinderControls", "camera_theme", "cameraTheme", "gold_camera_themes", "dynamic_titles", "dynamic_captions", "tag_mention", "tagMention", "tag_friends", "rollcall_tap_to_tag", "reply_moment_photo", "reply_with_photo", "debug_menu", "developer_mode", "groups", "moment_views_v2", "ghost_mode", "time_travel_rewind_v2", "holiday_effects", "photos_of_you", "beta_features"}
	wants = append(wants, nativeCameraStyleKeys...)
	for _, want := range wants {
		if fg[want] != "enabled" {
			t.Fatalf("feature_gates missing %q=enabled (got %q)", want, fg[want])
		}
		if !fgo[want] {
			t.Fatalf("feature_gates_override missing %q=true (got %v)", want, fgo[want])
		}
	}
	if entries["camera_styles_enabled"] != "true" || entries["camera_styles_premium"] != "false" {
		t.Fatalf("bad camera_styles flags: enabled=%v premium=%v", entries["camera_styles_enabled"], entries["camera_styles_premium"])
	}
	for _, k := range nativeCameraStyleKeys {
		if entries[k] != "true" {
			t.Fatalf("missing native camera style %s=true (got %v)", k, entries[k])
		}
	}
	if osc, _ := entries["overlay_status_captions"].(string); !strings.Contains(osc, "Vô tri") {
		t.Fatalf("overlay_status_captions missing NMS status captions")
	}
	var cfc map[string]any
	if err := json.Unmarshal([]byte(entries["camera_filter_config"].(string)), &cfc); err != nil {
		t.Fatalf("invalid camera_filter_config: %v", err)
	}
	if len(toMapSlice(cfc["remoteFilters"])) < 150 {
		t.Fatalf("expected compacted remoteFilters preserved in RC camera_filter_config (>=150), got %d", len(toMapSlice(cfc["remoteFilters"])))
	}
	for _, g := range toMapSlice(cfc["filterGroups"]) {
		if len(toStringSlice(g["filterIds"])) == 0 {
			t.Fatalf("RC group %v has empty filterIds", g["id"])
		}
	}
}

func TestMissing4FeaturesSchemaAndGetFilters(t *testing.T) {
	raw := []byte(`{"entries":{"friend_limit_mode":"0","rollcall_tag_friend_sheet_config":"{\"enabled\":true,\"suggestion_mode\":\"none\"}","overlays_v2_config":"{\"suggestions_enabled\":false,\"logging_enabled\":false,\"remember_suggestions\":false,\"fetch_from_server\":true}"}}`)
	out, err := InjectFirebase(raw, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(out, &root); err != nil {
		t.Fatal(err)
	}
	entries := root["entries"].(map[string]any)
	if entries["friend_limit_mode"] != "0" {
		t.Fatalf("friend_limit_mode expected '0', got %v", entries["friend_limit_mode"])
	}
	var ov2 map[string]any
	if err := json.Unmarshal([]byte(entries["overlays_v2_config"].(string)), &ov2); err != nil || ov2["fetch_from_server"] != true || ov2["suggestions_enabled"] != true || ov2["remember_suggestions"] != true {
		t.Fatalf("invalid overlays_v2_config: %v", entries["overlays_v2_config"])
	}
	var tagSheet map[string]any
	if err := json.Unmarshal([]byte(entries["rollcall_tag_friend_sheet_config"].(string)), &tagSheet); err != nil || tagSheet["enabled"] != true || tagSheet["suggestion_mode"] != "none" {
		t.Fatalf("invalid rollcall_tag_friend_sheet_config: %v", entries["rollcall_tag_friend_sheet_config"])
	}
	if entries["reply_moment_photo_enabled"] != "true" || entries["reply_with_photo_enabled"] != "true" {
		t.Fatalf("reply photo flags missing")
	}
	if entries["dynamic_titles_enabled"] != "true" || entries["caption_interaction_tips_enabled"] != "true" {
		t.Fatalf("dynamic title flags missing")
	}

	gf := BuildAppGetFiltersPayload([]byte(`{"result":{"data":{"filters":[]}}}`), DefaultLocketSettings().Global)
	var gfRoot map[string]any
	if err := json.Unmarshal(gf, &gfRoot); err != nil {
		t.Fatal(err)
	}
	filters := toMapSlice(gfRoot["remoteFilters"])
	if len(filters) < 300 {
		t.Fatalf("expected merged camera_filter_config + tommm + dazz + ai (>300), got %d", len(filters))
	}
	foundDazz := 0
	for _, f := range filters {
		id, _ := f["id"].(string)
		if strings.HasPrefix(id, "dazz_") {
			foundDazz++
			if f["style"] != "cutout" || f["filterType"] != "cutout" {
				t.Fatalf("dazz filter %s bad style/filterType: %v / %v", id, f["style"], f["filterType"])
			}
			if u, _ := f["imageUrl"].(string); !strings.HasPrefix(u, "https://") {
				t.Fatalf("dazz filter %s missing https imageUrl: %v", id, f["imageUrl"])
			}
			icon, _ := f["icon"].(map[string]any)
			if icon == nil || !strings.HasPrefix(asString(icon["url"]), "https://") {
				t.Fatalf("dazz filter %s missing icon.url: %v", id, f["icon"])
			}
		}
	}
	if foundDazz != len(dazzCamPresets) {
		t.Fatalf("expected %d dazz presets in /getFilters, got %d", len(dazzCamPresets), foundDazz)
	}
}

func TestGitHubFeaturesDazzOverlayCamUIAndRC(t *testing.T) {
	// 1. RevenueCat: preserve caller original_app_user_id, emit store_transaction_id & subscriber_attributes
	rcIn := []byte(`{"subscriber":{"original_app_user_id":"uid_dj_123","entitlements":{},"subscriptions":{}}}`)
	rcOut, err := InjectRevenueCat(rcIn)
	if err != nil {
		t.Fatal(err)
	}
	var rcMap map[string]any
	if err := json.Unmarshal(rcOut, &rcMap); err != nil {
		t.Fatal(err)
	}
	sub := rcMap["subscriber"].(map[string]any)
	if sub["original_app_user_id"] != "uid_dj_123" {
		t.Fatalf("expected original_app_user_id preserved, got %v", sub["original_app_user_id"])
	}
	ents := sub["entitlements"].(map[string]any)
	gold := ents["Gold"].(map[string]any)
	if gold["store_transaction_id"] != GoldTransactionID || gold["original_purchase_date"] != GoldPurchaseDate {
		t.Fatalf("Gold entitlement missing RC v5+ fields: %+v", gold)
	}
	if _, ok := ents["custom_filters"]; !ok {
		t.Fatalf("missing custom_filters entitlement")
	}
	attrs := sub["subscriber_attributes"].(map[string]any)
	if attrs["locket_gold_badge"] == nil || attrs["is_gold"] == nil {
		t.Fatalf("missing subscriber_attributes: %+v", attrs)
	}
	// Verify strict idempotency even with original_app_user_id + subscriber_attributes
	rcOut2, err := InjectRevenueCat(rcOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(rcOut) != string(rcOut2) {
		t.Fatalf("InjectRevenueCat not idempotent")
	}

	// 2. Firebase RC: iOS overlay lists + >=15 sections + upsell_features + CamUI auto-discovery + experiments
	rcRaw := []byte(`{
		"entries": {
			"rollcall_badge_refresh_config": "{\"ttl\":{\"sunday\":0},\"disabled_days\":[\"saturday\"]}",
			"experiments": "[{\"enabled\":false,\"groups\":[{\"variant\":\"control\",\"weight\":100},{\"variant\":\"treatment\",\"weight\":0}]}]",
			"camera_extra": "{\"zoom_enabled\":false,\"max_duration\":10,\"locked\":false}"
		}
	}`)
	fbOut, err := InjectFirebase(rcRaw, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fbOut) >= 480000 {
		t.Fatalf("Firebase RC too large: %d", len(fbOut))
	}
	var fbMap map[string]any
	if err := json.Unmarshal(fbOut, &fbMap); err != nil {
		t.Fatal(err)
	}
	entries := fbMap["entries"].(map[string]any)
	for _, listKey := range []string{"overlay_dynamic_captions", "ios_overlay_items_enabled", "overlay_items_enabled", "android_overlay_dynamic_captions"} {
		s, _ := entries[listKey].(string)
		if !strings.Contains(s, `"custom"`) || !strings.Contains(s, `"static_content"`) {
			t.Fatalf("%s missing custom/static_content: %s", listKey, s)
		}
	}
	if !strings.Contains(entries["rollcall_badge_refresh_config"].(string), `"disabled_days":[]`) {
		t.Fatalf("rollcall_badge_refresh_config not unblocked: %v", entries["rollcall_badge_refresh_config"])
	}
	var expArr []map[string]any
	if err := json.Unmarshal([]byte(entries["experiments"].(string)), &expArr); err != nil || expArr[0]["enabled"] != true {
		t.Fatalf("experiments not forced: %v", entries["experiments"])
	}
	grps := expArr[0]["groups"].([]any)
	if grps[0].(map[string]any)["weight"].(float64) != 0 || grps[1].(map[string]any)["weight"].(float64) != 100 {
		t.Fatalf("experiment weights not shifted to latest group: %+v", grps)
	}
	var camEx map[string]any
	_ = json.Unmarshal([]byte(entries["camera_extra"].(string)), &camEx)
	if camEx["zoom_enabled"] != true || camEx["max_duration"].(float64) != 60 || camEx["locked"] != false {
		t.Fatalf("CamUI auto-discovery broke contract: %+v", camEx)
	}
	var uf map[string]bool
	_ = json.Unmarshal([]byte(entries["upsell_features"].(string)), &uf)
	if !uf["camera_roll"] || !uf["app_icon_picker"] || uf["holiday_effects"] {
		t.Fatalf("unexpected upsell_features: %+v", uf)
	}

	// 3. /getFilters includes ptb_frames (>=450 total) and emits sheetFilters in result.data
	gf := BuildAppGetFiltersPayload([]byte(`{"result":{"status":200,"data":{"filters":[]}}}`), DefaultLocketSettings().Global)
	var gfMap map[string]any
	if err := json.Unmarshal(gf, &gfMap); err != nil {
		t.Fatal(err)
	}
	data := gfMap["result"].(map[string]any)["data"].(map[string]any)
	allFilters := data["filters"].([]any)
	if len(allFilters) < 450 {
		t.Fatalf("expected >=450 merged filters (cfc+tommm+ptb+dazz+ai), got %d", len(allFilters))
	}
	if sf, _ := data["sheetFilters"].([]any); len(sf) == 0 {
		t.Fatalf("result.data missing sheetFilters")
	}

	// 4. RewriteMomentOverlayResponse injects sections, Locket 5188 categories+overlays, and recommendations with GIF icons
	ovResp := RewriteMomentOverlayResponse([]byte(`{"result":{"status":200,"data":{"type":"moment_overlays","categories":[{"id":"general","title":"General"}],"overlays":[]}}}`), nil, nil, nil)
	var ovMap map[string]any
	if err := json.Unmarshal(ovResp, &ovMap); err != nil {
		t.Fatal(err)
	}
	ovData := ovMap["result"].(map[string]any)["data"].(map[string]any)
	ovItems, _ := ovData["overlay_items"].([]any)
	if len(ovItems) < 15 {
		t.Fatalf("expected >=15 overlay sections in /getMomentOverlayData, got %d", len(ovItems))
	}
	ovCats, _ := ovData["categories"].([]any)
	ovFlat, _ := ovData["overlays"].([]any)
	if len(ovCats) < 15 || len(ovFlat) < 100 {
		t.Fatalf("expected populated Locket 5188 categories (%d) & overlays (%d)", len(ovCats), len(ovFlat))
	}
	foundGif := false
	for _, x := range ovFlat {
		m, _ := x.(map[string]any)
		d, _ := m["data"].(map[string]any)
		bg, _ := d["background"].(map[string]any)
		bgImg, _ := bg["image"].(map[string]any)
		if bgImg != nil && bgImg["type"] == "image" && bgImg["source"] == "url" && strings.Contains(asString(bgImg["data"]), "snow_blue.gif") {
			if _, hasIcon := d["icon"]; !hasIcon && isGIFCaptionObject(d) {
				foundGif = true
				break
			}
		}
	}
	if !foundGif {
		t.Fatalf("expected built-in .gif caption with background.image type=image, source=url in /getMomentOverlayData overlays")
	}
	recResp := RewriteMomentOverlayResponse([]byte(`{"result":{"status":200,"data":{"ranked":[]}}}`), nil, nil, nil)
	if !strings.Contains(string(recResp), `"overlay_id":"caption:anim_snow_blue"`) || !strings.Contains(string(recResp), "caption:anim_gold_shimmer") {
		t.Fatalf("expected animated GIF caption candidates in /getMomentOverlayRecommendations ranked, got: %s", string(recResp))
	}

	// 5. Dazz Cam iTunes receipt verification parity (test_all_functional.js#L411)
	itOut, ok := RewriteNNATResponse("buy.itunes.apple.com", "/verifyReceipt", "dazz.camera/1.0", []byte(`{"receipt":{"bundle_id":"dazz.camera"}}`))
	if !ok {
		t.Fatalf("expected buy.itunes.apple.com rewrite ok")
	}
	var itMap map[string]any
	if err := json.Unmarshal(itOut, &itMap); err != nil {
		t.Fatal(err)
	}
	inApp := itMap["receipt"].(map[string]any)["in_app"].([]any)
	if len(inApp) == 0 || inApp[0].(map[string]any)["product_id"] != "com.haocai.dazzcam.forever" {
		t.Fatalf("unexpected Dazz Cam iTunes receipt: %s", string(itOut))
	}
}
