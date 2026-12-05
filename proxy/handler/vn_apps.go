package handler

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

const (
	vnFarFutureMs  int64 = 4070908800000 // 2099-01-01T00:00:00Z (ms)
	vnFarFutureSec int64 = 4070908800    // 2099-01-01T00:00:00Z (s)
	vnFarFutureISO       = "2099-01-01T00:00:00Z"
)

// VNAppHostMatch identifies which Vietnamese youth-popular app an upstream host belongs to.
func VNAppHostMatch(host string) string {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch {
	// Wink (Meitu overseas) — checked before the generic meitu rule.
	case strings.HasPrefix(h, "api-sub") || h == "api.wink.meitu.com" || h == "api.wink.com" || h == "api-kubernetes.wink.com" || strings.HasSuffix(h, ".wink.com"):
		return "wink"
	// Meitu / XiuXiu: every api.* host of the meitu.com estate.
	case h == "api.meitu.com", h == "xiuxiu.meitu.com", strings.HasSuffix(h, ".xiuxiu.meitu.com"),
		h == "api.posters.meitu.com", h == "api.account.meitu.com", h == "api.data.meitu.com":
		return "meitu"
	case strings.HasPrefix(h, "api") && strings.HasSuffix(h, ".meitu.com"):
		return "meitu"
	case strings.HasSuffix(h, ".b612kaji.com"):
		return "b612"
	case h == "api.mr.pixocial.com", h == "newbeee-api.beautyplus.com", h == "api.beautyplus.com",
		h == "bpapi.beautyplus.com", h == "api.me.beautyplus.com":
		return "beautyplus"
	case strings.HasSuffix(h, ".beautyplus.com"), strings.HasSuffix(h, ".pixocial.com"):
		return "beautyplus"
	case strings.HasSuffix(h, ".snow.me"):
		return "snow"
	case strings.HasSuffix(h, ".picsart.com"):
		return "picsart"
	case h == "photos.adobe.io", h == "lr.adobe.io", h == "cc-api-cp.adobe.io", h == "api.adobe.io":
		return "lightroom"
	case h == "api-mobile.soundcloud.com", h == "api-v2.soundcloud.com", h == "api.soundcloud.com",
		h == "api-watch.soundcloud.com":
		return "soundcloud"
	case h == "premium.truecaller.com", h == "payments.truecaller.com",
		h == "promo-pay.truecaller.com", h == "api.truecaller.com":
		return "truecaller"
	case (strings.HasPrefix(h, "ios-api-") && strings.HasSuffix(h, ".duolingo.com")) ||
		h == "excess.duolingo.com" || h == "goals-api.duolingo.com" ||
		h == "api.duolingo.com" || h == "api2.duolingo.com":
		return "duolingo"
	case strings.HasPrefix(h, "premium-") && strings.HasSuffix(h, ".truecaller.com"):
		return "truecaller"
	case h == "api.intsig.net", h == "api-skinai-us.camscanner.com":
		return "camscanner"
	case strings.HasPrefix(h, "api") && strings.HasSuffix(h, ".intsig.net"):
		return "camscanner"
	case h == "us-central1-alight-creative.cloudfunctions.net" ||
		strings.HasSuffix(h, "-alight-creative.cloudfunctions.net") ||
		h == "alightcreative.com" || strings.HasSuffix(h, ".alightcreative.com"):
		return "alightmotion"
	case h == "kinemasters.com" || h == "kinemaster.com" ||
		(strings.HasPrefix(h, "api") && (strings.HasSuffix(h, ".kinemasters.com") || strings.HasSuffix(h, ".kinemaster.com"))):
		return "kinemaster"
	default:
		return ""
	}
}

type vnAppProfile struct {
	paths []string
	build func(root map[string]any)
	synth map[string]any
}

func vnPaths(names ...string) []string { return names }

var vnProfiles = map[string]vnAppProfile{
	"wink": {
		paths: vnPaths("vip", "subscri", "member", "purchase", "pay", "order", "profile", "user/info", "userinfo", "account"),
		build: vnBuildWink,
		synth: map[string]any{"data": map[string]any{
			"is_vip": true, "vip_type": 1, "sub_type": 1, "in_trial_period": false,
			"valid_time": vnFarFutureMs, "expire_date": vnFarFutureMs, "show_renew_tip": false,
		}},
	},
	"b612": {
		paths: vnPaths("subscri", "vip", "purchase", "receipt", "profile", "user", "account", "member"),
		build: vnBuildB612,
		synth: map[string]any{"result": vnSubscriberPayload("com.b612kaji.vip.1year")},
	},
	"snow": {
		paths: vnPaths("subscri", "vip", "purchase", "receipt", "profile", "user", "account", "member"),
		build: vnBuildB612,
		synth: map[string]any{"result": vnSubscriberPayload("com.campmobile.snow.vip.1year")},
	},
	"meitu": {
		paths: vnPaths("vip", "user", "center/", "/home/home", "splash", "popup", "banner", "ad_config", "adconfig", "/ad/", "/ads/", "advert", "member", "subscri", "purchase", "pay", "account", "profile"),
		build: vnBuildMeitu,
		synth: map[string]any{"code": 0, "data": map[string]any{
			"is_vip": true, "vip_type": 101, "valid": true, "expire_time": vnFarFutureSec,
		}},
	},
	"beautyplus": {
		paths: vnPaths("manual_unlock", "balance", "vip", "subscri", "purchase", "profile", "user", "account", "member"),
		build: vnBuildBeautyPlus,
		synth: map[string]any{"data": map[string]any{
			"is_vip": true, "status": 1, "balance": 99999, "expire_at": vnFarFutureSec,
		}},
	},
	"picsart": {
		paths: vnPaths("subscri", "purchase", "receipt", "entitle", "premium", "plan", "user", "profile", "account"),
		build: vnBuildPicsart,
		synth: map[string]any{"status": "success", "response": map[string]any{
			"is_eligible_for_grant": true, "subscription_granted": true,
			"plan": "gold", "expire_date": vnFarFutureMs,
		}},
	},
	"lightroom": {
		paths: vnPaths("accounts", "entitle", "subscri", "member", "profile", "user", "plan"),
		build: vnBuildLightroom,
		synth: map[string]any{"entitlement": map[string]any{
			"status": "subscriber",
			"current_subs": map[string]any{
				"product_id": "lightroom_pro_yearly", "store": "app_store", "expires_at": vnFarFutureISO,
			},
		}},
	},
	"soundcloud": {
		paths: vnPaths("configuration/ios", "subscri", "plan", "account", "me", "user", "premium"),
		build: vnBuildSoundCloud,
		synth: map[string]any{
			"plan": map[string]any{"id": "high_tier", "name": "SoundCloud Go+"},
			"features": map[string]any{
				"high_quality_streaming": true, "offline_sync": true, "no_audio_ads": true,
			},
		},
	},
	"duolingo": {
		paths: vnPaths("/users/", "/batch", "subscriberlevel", "available-features", "subscription-catalog"),
		build: nil,
		synth: map[string]any{
			"subscriberLevel":      "GOLD",
			"hasPlus":              true,
			"subscriptionFeatures": []string{"NO_NETWORK_ADS", "UNLIMITED_HEARTS", "LEGENDARY_LEVEL", "EXPLAIN_MY_ANSWER", "ROLEPLAY", "CHAT_TUTORS", "VIDEO_CALL_IN_PATH", "VIDEO_CALL_IN_PRACTICE_HUB"},
		},
	},
	"truecaller": {
		paths: vnPaths("subscri", "products/apple", "premium", "tier", "profile", "user", "me", "account"),
		build: vnBuildTruecaller,
		synth: map[string]any{
			"tier":      map[string]any{"id": "gold", "feature": []any{}},
			"isExpired": false, "inGracePeriod": false, "expire": vnFarFutureISO,
		},
	},
	"camscanner": {
		paths: vnPaths("query_property", "vip", "member", "subscri", "purchase", "user", "profile", "account"),
		build: vnBuildCamScanner,
		synth: map[string]any{"data": map[string]any{
			"psnl_vip_property": map[string]any{
				"expiry": "4070908800", "vip_type": "vip", "auto_renewal": true, "svip": 1,
			},
		}},
	},
	"alightmotion": {
		paths: vnPaths("getaccountstatusandlicenses", "getaccountstatus", "licen", "subscri", "vip", "purchase", "entitle", "verifyreceipt", "accountstatus"),
		build: vnBuildAlightMotion,
		synth: map[string]any{"result": map[string]any{
			"result":               "success",
			"accountCreatedMillis": nil,
			"licenses": []any{map[string]any{
				"benefits": []string{
					"RemoveWatermark",
					"MemberEffects",
					"ProjectPackageSharing",
					"FutureMemberFeatures",
					"AdvancedEasing",
					"CameraObjects",
					"LayerParenting",
					"CloudStorageLowTier",
				},
				"type":         "subscription",
				"store":        "apple_app_store",
				"autoRenewing": true,
				"orderNumber":  "300001752007005",
				"productId":    "alightcreative.motion.1y_t60_1w",
				"period":       "1y",
				"label":        nil,
				"details":      nil,
				"expires":      int64(32662137600000),
				"valid":        true,
				"linkStatus":   "linked-current",
			}},
			"warnings": []any{},
		}},
	},
	"kinemaster": {
		paths: vnPaths("subscribe", "subscri", "verifyreceipt", "receipt", "vip", "licen", "purchase", "entitle", "user/info", "user/status", "account/status"),
		build: vnBuildKinemaster,
		synth: map[string]any{
			"is_valid_device":         true,
			"has_valid_subscription":  true,
			"is_premium":              true,
			"expiration_date_ms":      int64(4071600000000),
			"expire_date":             vnFarFutureISO,
			"is_table_resettable":     true,
			"subscription_product_id": "com.kinemaster.sub.annual.ia2",
			"state_code":              0,
		},
	},
}

func vnPatchMeituVipNode(m map[string]any) {
	if m == nil {
		return
	}
	m["is_vip"] = true
	m["vip_type"] = 4
	m["old_vip_type"] = 4
	m["is_expire"] = 0
	m["expire_days"] = 9999
	m["exchange_vip"] = 0
	m["sub_type"] = 1
	m["use_vip"] = true
	m["have_valid_contract"] = true
	m["in_valid_time"] = true
	m["in_trial_period"] = false
	m["valid_time"] = vnFarFutureMs
	m["expire_date"] = vnFarFutureMs
	m["invalid_time"] = vnFarFutureMs
	m["show_renew_tip"] = false
	m["show_renew_tip_type"] = 0
}

func vnBuildWink(root map[string]any) {
	data := childObject(root, "data")
	vnPatchMeituVipNode(data)
	if vi, ok := data["vip_info"].(map[string]any); ok {
		vnPatchMeituVipNode(vi)
		data["vip_info"] = vi
	}
	if gl, ok := data["group_list"].([]any); ok {
		for i, raw := range gl {
			if item, ok := raw.(map[string]any); ok {
				vnPatchMeituVipNode(item)
				gl[i] = item
			}
		}
		data["group_list"] = gl
	}
	if al, ok := data["account_vip_info_list"].([]any); ok {
		for i, raw := range al {
			if item, ok := raw.(map[string]any); ok {
				vnPatchMeituVipNode(item)
				al[i] = item
			}
		}
		data["account_vip_info_list"] = al
	}
	root["data"] = data
}

func vnSubscriberPayload(productID string) map[string]any {
	return map[string]any{
		"activated": true, "vip": true, "is_vip": true, "status": "ACTIVE",
		"expirationDate": vnFarFutureMs, "expire_date": vnFarFutureMs,
		"products": []any{map[string]any{
			"productId": productID, "managed": false, "status": "ACTIVE",
			"expirationDate": vnFarFutureMs,
		}},
	}
}

func vnBuildB612(root map[string]any) {
	res := childObject(root, "result")
	for k, v := range vnSubscriberPayload("com.campmobile.snow.vip.1year") {
		res[k] = v
	}
	root["result"] = res
}

func vnBuildMeitu(root map[string]any) {
	data := childObject(root, "data")
	data["is_vip"] = true
	data["vip_type"] = 4
	data["old_vip_type"] = 4
	data["sub_type"] = 4
	data["is_expire"] = 0
	data["expire_days"] = 9999
	data["exchange_vip"] = 0
	data["valid"] = true
	data["valid_time"] = 1642350722
	data["invalid_time"] = vnFarFutureSec
	data["expire_time"] = vnFarFutureSec
	data["vip_status"] = 1
	data["is_svip"] = true
	data["svip"] = true
	data["vip_end_time"] = vnFarFutureSec
	data["vip_expire_time"] = vnFarFutureSec
	root["data"] = data
}

func vnBuildBeautyPlus(root map[string]any) {
	data := childObject(root, "data")
	data["is_vip"] = true
	data["status"] = 1
	data["balance"] = 99999
	data["expire_at"] = vnFarFutureSec
	root["data"] = data
}

func vnBuildPicsart(root map[string]any) {
	root["status"] = "success"
	resp := childObject(root, "response")
	resp["is_eligible_for_grant"] = true
	resp["subscription_granted"] = true
	resp["plan"] = "gold"
	resp["expire_date"] = vnFarFutureMs
	root["response"] = resp
}

func vnBuildLightroom(root map[string]any) {
	ent := childObject(root, "entitlement")
	ent["status"] = "subscriber"
	ent["current_subs"] = map[string]any{
		"product_id": "lightroom_pro_yearly",
		"store":      "app_store",
		"expires_at": vnFarFutureISO,
	}
	root["entitlement"] = ent
}

func vnBuildSoundCloud(root map[string]any) {
	plan := childObject(root, "plan")
	if v, ok := plan["vendor"].(string); !ok || strings.TrimSpace(v) == "" {
		plan["vendor"] = "apple"
	}
	plan["id"] = "mid_tier"
	plan["manageable"] = true
	plan["plan_upsells"] = []any{}
	plan["upsells"] = []any{}
	plan["plan_id"] = "go"
	plan["plan_name"] = "SoundCloud Go"
	if _, hasName := plan["name"]; hasName {
		plan["name"] = "SoundCloud Go"
	}
	root["plan"] = plan

	switch rawFeatures := root["features"].(type) {
	case []any:
		seenNoAds, seenHQ, seenOffline := false, false, false
		for _, item := range rawFeatures {
			feat, ok := item.(map[string]any)
			if !ok || feat == nil {
				continue
			}
			name, _ := feat["name"].(string)
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "no_audio_ads":
				feat["enabled"] = true
				feat["plans"] = []string{"mid_tier", "high_tier"}
				seenNoAds = true
			case "hq_audio", "high_quality_streaming":
				feat["enabled"] = false
				seenHQ = true
			case "offline_sync":
				feat["enabled"] = false
				seenOffline = true
			case "ads_krux", "audio_ads", "display_ads":
				feat["enabled"] = false
			}
		}
		if !seenNoAds {
			rawFeatures = append(rawFeatures, map[string]any{"name": "no_audio_ads", "enabled": true, "plans": []string{"mid_tier", "high_tier"}})
		}
		if !seenHQ {
			rawFeatures = append(rawFeatures, map[string]any{"name": "hq_audio", "enabled": false, "plans": []string{"high_tier"}})
		}
		if !seenOffline {
			rawFeatures = append(rawFeatures, map[string]any{"name": "offline_sync", "enabled": false, "plans": []string{"mid_tier", "high_tier"}})
		}
		root["features"] = rawFeatures
	case map[string]any:
		rawFeatures["no_audio_ads"] = true
		rawFeatures["high_quality_streaming"] = false
		rawFeatures["hq_audio"] = false
		rawFeatures["offline_sync"] = false
		root["features"] = rawFeatures
	default:
		root["features"] = []map[string]any{
			{"name": "offline_sync", "enabled": false, "plans": []string{"mid_tier", "high_tier"}},
			{"name": "no_audio_ads", "enabled": true, "plans": []string{"mid_tier", "high_tier"}},
			{"name": "hq_audio", "enabled": false, "plans": []string{"high_tier"}},
			{"name": "ads_krux", "enabled": false, "plans": []string{}},
		}
	}
}

func vnBuildTruecaller(root map[string]any) {
	root["tier"] = map[string]any{"id": "gold", "feature": []any{}}
	root["isExpired"] = false
	root["inGracePeriod"] = false
	root["expire"] = vnFarFutureISO
}

func vnBuildCamScanner(root map[string]any) {
	data := childObject(root, "data")
	data["psnl_vip_property"] = map[string]any{
		"expiry":       "4070908800",
		"vip_type":     "vip",
		"auto_renewal": true,
		"svip":         1,
	}
	root["data"] = data
}

func vnBuildAlightMotion(root map[string]any) {
	res := childObject(root, "result")
	res["result"] = "success"
	res["msTime"] = time.Now().UnixMilli()
	if _, hasCreated := res["accountCreatedMillis"]; !hasCreated {
		res["accountCreatedMillis"] = nil
	}
	res["warnings"] = []any{}
	res["licenses"] = []any{map[string]any{
		"benefits": []string{
			"RemoveWatermark",
			"MemberEffects",
			"ProjectPackageSharing",
			"FutureMemberFeatures",
			"AdvancedEasing",
			"CameraObjects",
			"LayerParenting",
			"CloudStorageLowTier",
		},
		"type":         "subscription",
		"store":        "apple_app_store",
		"autoRenewing": true,
		"orderNumber":  "300001752007005",
		"productId":    "alightcreative.motion.1y_t60_1w",
		"period":       "1y",
		"label":        nil,
		"details":      nil,
		"expires":      int64(32662137600000),
		"valid":        true,
		"linkStatus":   "linked-current",
	}}
	root["result"] = res
}

func vnBuildKinemaster(root map[string]any) {
	root["is_valid_device"] = true
	root["has_valid_subscription"] = true
	root["is_premium"] = true
	root["expiration_date_ms"] = int64(4071600000000)
	root["expire_date"] = vnFarFutureISO
	root["is_table_resettable"] = true
	root["subscription_product_id"] = "com.kinemaster.sub.annual.ia2"
	root["state_code"] = 0
}

func vnPathHits(p string, subs []string) bool {
	for _, s := range subs {
		if strings.Contains(p, s) {
			return true
		}
	}
	return false
}

// vnStripPrefix drops anti-JSON-hijacking prefixes like ")]}'" so a wrapper
// never hides a real entitlement payload from the rewriter.
func vnStripPrefix(raw []byte) []byte {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] == '{' || trimmed[0] == '[' {
		return trimmed
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == '{' || trimmed[i] == '[' {
			return trimmed[i:]
		}
	}
	return trimmed
}

// vnDecode accepts both JSON objects and JSON arrays.
func vnDecode(raw []byte) (any, bool, error) {
	trimmed := vnStripPrefix(raw)
	if len(trimmed) == 0 {
		return nil, false, errVNEmpty
	}
	var v any
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, false, err
	}
	switch v.(type) {
	case map[string]any, []any:
		return v, true, nil
	}
	return nil, false, errVNEmpty
}

type vnErr string

func (e vnErr) Error() string { return string(e) }

const errVNEmpty vnErr = "vn: empty or non-object body"

// IsVNAppAdRejectEndpoint checks whether path is a dedicated ad/splash/popup fetch that
// can be short-circuited cleanly at Layer 4 with an empty success payload.
func IsVNAppAdRejectEndpoint(app, path string) bool {
	if app != "meitu" {
		return false
	}
	p := strings.ToLower(path)
	return strings.Contains(p, "/ad/") ||
		strings.Contains(p, "/ads/") ||
		strings.Contains(p, "ad_config") ||
		strings.Contains(p, "adconfig") ||
		strings.Contains(p, "splash_ad") ||
		strings.Contains(p, "/splash/") ||
		strings.Contains(p, "sub_popup") ||
		strings.Contains(p, "popup_ad") ||
		strings.Contains(p, "opening_ad") ||
		strings.Contains(p, "boot_ad") ||
		strings.Contains(p, "/advert") ||
		strings.HasSuffix(p, "/ad") ||
		strings.HasSuffix(p, "_ad.json")
}

// IsVNAppMutateEndpoint checks whether path is a targeted subscription/entitlement endpoint for app.
func IsVNAppMutateEndpoint(app, path string) bool {
	p := strings.ToLower(path)
	switch app {
	case "duolingo":
		if strings.Contains(p, "/shop-items") {
			return false
		}
		return strings.Contains(p, "/users/") ||
			strings.HasSuffix(p, "/batch") ||
			strings.Contains(p, "/batch?") ||
			strings.Contains(p, "/batch/") ||
			strings.Contains(p, "subscriberlevel") ||
			strings.Contains(p, "available-features") ||
			strings.Contains(p, "subscription-catalog")
	case "soundcloud":
		return strings.Contains(p, "configuration/ios")
	default:
		if prof, ok := vnProfiles[app]; ok {
			return vnPathHits(p, prof.paths)
		}
		return false
	}
}

// StripDuolingoBatchCacheHeaders removes ETag revalidation headers inside Duolingo POST /batch
// request payloads so cached free profiles don't receive empty 304 sub-responses from upstream.
func StripDuolingoBatchCacheHeaders(body []byte) ([]byte, bool) {
	if len(bytes.TrimSpace(body)) == 0 {
		return body, false
	}
	root, err := decodeObject(body)
	if err != nil {
		return body, false
	}
	reqs, ok := root["requests"].([]any)
	if !ok {
		return body, false
	}
	changed := false
	for _, item := range reqs {
		reqMap, ok := item.(map[string]any)
		if !ok || reqMap == nil {
			continue
		}
		hdrs, ok := reqMap["headers"].(map[string]any)
		if !ok || hdrs == nil {
			continue
		}
		for k := range hdrs {
			kl := strings.ToLower(strings.TrimSpace(k))
			if kl == "if-none-match" || kl == "if-modified-since" {
				delete(hdrs, k)
				changed = true
			}
		}
	}
	if !changed {
		return body, false
	}
	out, err := json.Marshal(root)
	if err != nil {
		return body, false
	}
	return out, true
}

func meituVIPObj(withS bool, sVal int) map[string]any {
	m := map[string]any{
		"sub_type": 3, "valid_time": int64(4092599349), "renew": 1,
		"expire_days": -66666, "is_expire": 0, "in_valid_time": int64(4092599349),
		"sub_biz_type": 1, "vip_type": 101,
	}
	if withS {
		m["s"] = sVal
	}
	return m
}

func meituGroupVIPObj() map[string]any {
	return map[string]any{
		"active_sub_type": 2, "account_type": 1, "sub_type_name": "续期",
		"active_sub_order_id": "666666666666666666", "trial_period_invalid_time": "4092599349000",
		"current_order_invalid_time": "4092599349000", "active_order_id": "666666666666666666",
		"limit_type": 0, "active_sub_type_name": "续期", "use_vip": true, "have_valid_contract": false,
		"derive_type_name": "SVIP", "derive_type": 1, "in_trial_period": true, "is_vip": true,
		"membership":                   map[string]any{"id": "7", "display_name": "", "level": 2, "level_name": "SVIP"},
		"active_promotion_status_list": []int{2, 6}, "sub_type": 3, "account_id": "1666666666",
		"invalid_time": "4092599349000", "valid_time": "4092599349000", "active_product_id": "0",
		"active_promotion_status": 2, "show_renew_flag": false,
	}
}

func stripMeituAdsRecursive(v any, depth int) bool {
	if depth > 6 {
		return false
	}
	changed := false
	switch node := v.(type) {
	case map[string]any:
		for k, child := range node {
			kl := strings.ToLower(strings.TrimSpace(k))
			switch kl {
			case "ad_list", "ads", "ad_data", "ad_info", "ad_config", "ad_positions", "ad_slots",
				"splash", "splash_ad", "opening_ad", "popup_ad", "ad_banner", "banner_ad",
				"advert", "advertisements", "ad_sdk_config", "feed_ad", "screen_ad", "launch_ad",
				"pop_ups", "popup_list", "ad_switch_list":
				switch child.(type) {
				case []any:
					node[k] = []any{}
				case map[string]any:
					node[k] = map[string]any{}
				default:
					delete(node, k)
				}
				changed = true
			case "show_ad", "has_ad", "enable_ad", "ad_switch", "is_ad", "need_ad", "do_pop_up", "show_splash_ad", "show_renew_flag":
				if b, ok := child.(bool); !ok || b {
					node[k] = false
					changed = true
				}
			case "ad_enable", "splash_ad_enable", "popup_ad_enable":
				node[k] = 0
				changed = true
			default:
				if stripMeituAdsRecursive(child, depth+1) {
					changed = true
				}
			}
		}
	case []any:
		for _, item := range node {
			if stripMeituAdsRecursive(item, depth+1) {
				changed = true
			}
		}
	}
	return changed
}

func rewriteMeituResponse(p string, root map[string]any) bool {
	data := childObject(root, "data")
	mutated := false
	switch {
	case strings.Contains(p, "/vip/prompt/query"):
		data["home_btn_prompt"] = ""
		data["if_transfer"] = 0
		data["pay_interval"] = 3000
		data["beautify_prompt"] = ""
		data["home_prompt"] = "SVIP Active"
		data["svip_bubble_text"] = "SVIP: 2099/09/09"
		data["beautify_btn_prompt"] = ""
		data["is_vip"] = true
		data["vip_type"] = 101
		mutated = true
	case strings.Contains(p, "/vip/vip_show"):
		data["id"] = "666666666666666666"
		data["id_str"] = "666666666666666666"
		data["valid_time"] = int64(4092599349)
		data["in_valid_time"] = int64(4092599349)
		data["expire_time"] = int64(4092599349)
		data["sub_type"] = 3
		data["expire_days"] = -66666
		data["s"] = 1
		data["vip_type"] = 101
		data["platform"] = 2
		data["sub_name"] = "SVIP"
		data["renew"] = 2
		data["is_valid_user"] = 1
		data["sub_biz_type"] = 1
		data["is_expire"] = 0
		data["is_vip"] = true
		data["valid"] = true
		mutated = true
	case strings.Contains(p, "/user/show"):
		data["vip_type"] = 101
		data["is_vip"] = true
		data["valid"] = true
		data["expire_time"] = int64(4092599349)
		data["vip_icon"] = "https://xximg1.meitudata.com/6948531747980333892.png"
		mutated = true
	case strings.Contains(p, "/vip/new_sub_detail"):
		delete(data, "materials")
		delete(data, "prices")
		delete(data, "new_version_rotograms")
		data["vip_sign_info"] = map[string]any{
			"sub_type": 3, "renew_status": 1, "show_auto_renew": 1,
			"next_withhold_amount": 16800, "withhold_currency_symbol": "¥",
			"next_withhold_date": "2099-09-09", "pay_channel": "AppStore", "do_pop_up": false,
		}
		data["vip_power_num"] = 999999
		data["new_power_num"] = 999999
		data["welfare_center_num"] = 999999
		data["exchange_vip"] = 0
		data["platform"] = 2
		data["renew"] = 1
		data["is_new_vipsub"] = 0
		data["s"] = 1
		data["expire_days"] = -66666
		data["sub_type"] = 3
		data["old_vip_type"] = 4
		data["valid_time"] = int64(4092599349)
		data["invalid_time"] = int64(4092599349)
		data["is_expire"] = 0
		data["sub_biz_type"] = 1
		data["vip_type"] = 101
		data["is_vip"] = true
		data["hbp_vip"] = meituVIPObj(true, 0)
		data["xx_vip"] = meituVIPObj(true, 0)
		mutated = true
	case strings.Contains(p, "/vip/vip_navigation"):
		delete(data, "rights")
		delete(data, "navigation_card_list")
		delete(data, "config_list")
		delete(data, "pendant")
		data["vip_type"] = 101
		data["is_vip"] = true
		data["display_vip_time"] = 1
		data["display_vip_type"] = 2
		data["hbp_vip"] = meituVIPObj(true, 0)
		data["xx_vip"] = meituVIPObj(true, 0)
		mutated = true
	case strings.Contains(p, "/user/vip_info_by_group"):
		root["data"] = meituGroupVIPObj()
		data = childObject(root, "data")
		mutated = true
	case strings.Contains(p, "/center/user_info"):
		data["vip_end_time"] = int64(4092599349)
		data["is_vip"] = true
		data["vip_type"] = 101
		mutated = true
	case strings.Contains(p, "/user/info_by_entrance"):
		data["vip_info"] = meituGroupVIPObj()
		data["account_type"] = 1
		data["rights_info"] = []map[string]any{{
			"show_tips": "9999999", "commodity_unit": "2", "link_words": "9999999",
			"commodity_id": "shejishi.cutout", "commodity_count": 9999999,
		}}
		mutated = true
	case strings.Contains(p, "/center/user_rights_consume"):
		data["consume_result"] = true
		mutated = true
	case strings.Contains(p, "/center/user_rights"):
		data["cutout"] = map[string]any{"num_left": 9999999}
		mutated = true
	case strings.Contains(p, "/home/home"):
		delete(data, "banner")
		delete(data, "banners")
		mutated = true
	case IsVNAppAdRejectEndpoint("meitu", p):
		root["code"] = 0
		root["msg"] = "ok"
		root["data"] = map[string]any{}
		return true
	default:
		if strings.Contains(p, "vip") || strings.Contains(p, "user") {
			data["is_vip"] = true
			data["vip_type"] = 101
			data["valid"] = true
			data["is_expire"] = 0
			data["expire_time"] = int64(4092599349)
			mutated = true
		}
		if strings.Contains(p, "banner") || strings.Contains(p, "popup") || strings.Contains(p, "splash") {
			delete(data, "banner")
			delete(data, "banners")
			delete(data, "popup")
			delete(data, "popups")
			delete(data, "splash")
			mutated = true
		}
	}
	if stripMeituAdsRecursive(root, 0) {
		mutated = true
	}
	if mutated {
		root["data"] = data
	}
	return mutated
}

var duolingoMaxFeatures = []string{
	"NO_NETWORK_ADS", "UNLIMITED_HEARTS", "LEGENDARY_LEVEL", "MISTAKES_INBOX",
	"MASTERY_QUIZ", "NO_SUPER_PROMOS", "LICENSED_SONGS", "CHAT_TUTORS",
	"EXPLAIN_MY_ANSWER", "ROLEPLAY", "VIDEO_CALL_IN_PATH", "VIDEO_CALL_IN_PRACTICE_HUB",
}

func isDuolingoUserObject(m map[string]any) bool {
	if m == nil {
		return false
	}
	if _, ok := m["shopItems"]; ok {
		return true
	}
	if _, ok := m["subscriberLevel"]; ok {
		return true
	}
	if _, ok := m["trackingProperties"]; ok {
		return true
	}
	_, hasID := m["id"]
	_, hasUser := m["username"]
	return hasID && hasUser
}

func applyDuolingoCatalog(root map[string]any) {
	root["layout"] = "STANDARD"
	root["productExperiments"] = []any{}
	root["subscriptionFeatureGroupId"] = 4
	root["plusPackageViewModels"] = []map[string]any{{
		"productId":     "com.duolingo.DuolingoMobile.subscription.Gold.TwelveMonth.24Q2Max.168",
		"isFamilyPlan":  false,
		"isStudentPlan": false,
		"trackingProperties": map[string]any{
			"subscription_tier": "twelve_month", "subscription_item_type": "GOLD_SUBSCRIPTION",
			"is_family_plan": false, "free_trial_length": 7, "free_trial_period": true,
		},
		"type":                 "gold",
		"advertisableFeatures": []string{"NO_NETWORK_ADS", "UNLIMITED_HEARTS", "EXPLAIN_MY_ANSWER", "ROLEPLAY", "VIDEO_CALL_IN_PATH"},
	}}
}

func rewriteDuolingoResponse(p string, root map[string]any, nowUnix int64) bool {
	if strings.Contains(p, "/shop-items") {
		return false
	}
	switch {
	case strings.Contains(p, "subscriberlevel"):
		root["subscriberLevel"] = "GOLD"
		return true
	case strings.Contains(p, "available-features"):
		root["subscriptionFeatures"] = duolingoMaxFeatures
		root["purchasableFeatures"] = []string{"CAN_PURCHASE_IAP", "CAN_PURCHASE_SUBSCRIPTION"}
		return true
	case strings.Contains(p, "subscription-catalog"):
		applyDuolingoCatalog(root)
		return true
	case strings.HasSuffix(p, "/batch") || strings.Contains(p, "/batch?") || strings.Contains(p, "/batch/"):
		responses, ok := root["responses"].([]any)
		if !ok {
			return false
		}
		anyMutated := false
		for _, item := range responses {
			respObj, ok := item.(map[string]any)
			if !ok || respObj == nil {
				continue
			}
			mutateSubMap := func(sub map[string]any) bool {
				switch {
				case isDuolingoUserObject(sub):
					applyDuolingoMaxUser(sub)
					return true
				case sub["subscriberLevel"] != nil:
					sub["subscriberLevel"] = "GOLD"
					return true
				case sub["subscriptionFeatures"] != nil:
					sub["subscriptionFeatures"] = duolingoMaxFeatures
					return true
				case sub["plusPackageViewModels"] != nil:
					applyDuolingoCatalog(sub)
					return true
				default:
					return false
				}
			}
			stripSubEtag := func() {
				if hdrs, ok := respObj["headers"].(map[string]any); ok {
					delete(hdrs, "etag")
					delete(hdrs, "ETag")
				}
			}
			switch b := respObj["body"].(type) {
			case string:
				if strings.TrimSpace(b) == "" {
					continue
				}
				subMap, err := decodeObject([]byte(b))
				if err != nil {
					continue
				}
				if mutateSubMap(subMap) {
					if enc, err := json.Marshal(subMap); err == nil {
						respObj["body"] = string(enc)
						stripSubEtag()
						anyMutated = true
					}
				}
			case map[string]any:
				if mutateSubMap(b) {
					stripSubEtag()
					anyMutated = true
				}
			}
		}
		return anyMutated
	case strings.Contains(p, "/users/"):
		applyDuolingoMaxUser(root)
		return true
	default:
		return false
	}
}

// RewriteVNAppResponse keeps the historical signature (body only).
func RewriteVNAppResponse(app, path string, body []byte, enabledApps map[string]bool) []byte {
	out, _ := RewriteVNAppResponseEx(app, path, body, enabledApps)
	return out
}

// RewriteVNAppResponseEx rewrites entitlement responses so the app sees an active VIP/subscription.
// forceOK reports that the payload was unlocked and the upstream denial status must be replaced by 200.
func RewriteVNAppResponseEx(app, path string, body []byte, enabledApps map[string]bool) ([]byte, bool) {
	if app == "" {
		return body, false
	}
	if enabledApps != nil {
		if on, set := enabledApps[app]; set && !on {
			return body, false
		}
	}
	prof, ok := vnProfiles[app]
	if !ok {
		return body, false
	}

	p := strings.ToLower(path)
	if app == "duolingo" && strings.Contains(p, "/shop-items") {
		return body, false
	}
	hit := vnPathHits(p, prof.paths)

	prefix := ""
	raw := body
	trimmedAll := strings.TrimSpace(string(body))
	if app == "lightroom" && strings.HasPrefix(trimmedAll, "while (1) {}") {
		prefix = "while (1) {}"
		raw = []byte(strings.TrimSpace(strings.TrimPrefix(trimmedAll, "while (1) {}")))
	}

	val, ok, err := vnDecode(raw)
	if err != nil || !ok {
		// Upstream answered with an error/empty/non-JSON body: synthesize the unlocked payload
		// only on entitlement paths so unrelated blobs are never replaced.
		if hit {
			out, mErr := json.Marshal(prof.synth)
			if mErr == nil {
				return []byte(prefix + string(out)), true
			}
		}
		return body, false
	}

	changed := false
	switch t := val.(type) {
	case map[string]any:
		if app == "duolingo" {
			if rewriteDuolingoResponse(p, t, time.Now().Unix()) {
				changed = true
			}
		} else if app == "meitu" {
			if hit && rewriteMeituResponse(p, t) {
				changed = true
			}
		} else if hit && prof.build != nil {
			prof.build(t)
			changed = true
		}
		if hit {
			// A denial envelope sitting next to a granted payload is what clients
			// read first (B612/SNOW parse the error block), so drop it on hit paths.
			delete(t, "error")
			delete(t, "errors")
		}
	case []any:
		if hit && prof.build != nil {
			for _, it := range t {
				if m, isMap := it.(map[string]any); isMap {
					prof.build(m)
					changed = true
				}
			}
		}
	}
	if app != "duolingo" && app != "soundcloud" && !(app == "meitu" && strings.Contains(p, "/home/home")) {
		if vnDeepUnlock(val) {
			changed = true
		}
	}
	// Re-apply canonical builders for Alight Motion & KineMaster so vnDeepUnlock never rewrites
	// explicit status/product fields like linkStatus="linked-current" or state_code=0.
	if hit && (app == "alightmotion" || app == "kinemaster") && prof.build != nil {
		if t, isMap := val.(map[string]any); isMap {
			prof.build(t)
			changed = true
		}
	}
	if app == "meitu" && changed {
		vnClearMeituDenial(val)
	}
	if !changed {
		return body, false
	}
	out, mErr := json.Marshal(val)
	if mErr != nil {
		return body, false
	}
	return []byte(prefix + string(out)), true
}

var vnFlagKeys = map[string]bool{
	"isvip": true, "vip": true, "vipmember": true, "isvipmember": true, "svip": true,
	"vipstatus": true, "viptype": true, "viplevel": true,
	"ispremium": true, "premium": true, "premiumuser": true, "ispremiumuser": true, "premiumsubscriber": true,
	"ispro":        true,
	"issubscribed": true, "subscribed": true, "subscriptionactive": true,
	"hassubscription": true, "hasvalidsubscription": true, "haspro": true,
	"isvaliddevice": true, "activated": true, "isactivated": true,
	"iseligibleforgrant": true, "subscriptiongranted": true,
	"ispermanent": true, "permanent": true, "lifetime": true, "unlocked": true, "isunlocked": true,
}

func vnNormKey(lk string) string {
	return strings.ReplaceAll(strings.ReplaceAll(lk, "_", ""), "-", "")
}

func vnIsEntitlementKey(lk string) bool {
	c := vnNormKey(lk)
	if vnFlagKeys[c] {
		return true
	}
	if strings.HasSuffix(c, "vip") || strings.HasSuffix(c, "premium") || strings.HasSuffix(c, "subscribed") {
		return true
	}
	return strings.Contains(c, "subscription") || strings.Contains(c, "entitlement") || strings.Contains(c, "licen")
}

func vnIsTimeKey(lk string) bool {
	c := vnNormKey(lk)
	return strings.Contains(c, "expire") || strings.Contains(c, "expiry") ||
		strings.Contains(c, "expiration") || strings.Contains(c, "validuntil") ||
		strings.Contains(c, "enddate") || strings.Contains(c, "validtime") ||
		strings.HasSuffix(c, "expires") || strings.HasSuffix(c, "expireat") ||
		strings.Contains(c, "expiresat")
}

func vnIsStatusKey(lk string) bool {
	c := vnNormKey(lk)
	return strings.Contains(c, "status") || strings.HasSuffix(c, "state")
}

func vnIsTruthyString(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "active", "subscriber", "premium", "vip", "gold", "pro", "on", "linked-current":
		return true
	}
	return false
}

func vnUnlockValue(lk string, v any) (any, bool) {
	if vnIsTimeKey(lk) {
		switch t := v.(type) {
		case float64:
			if t > 1e11 && t < 3e12 {
				return float64(vnFarFutureMs), true
			}
			if t >= 0 && t < 1e11 {
				return float64(vnFarFutureSec), true
			}
			return nil, false
		case int64:
			if t > 1e11 {
				return vnFarFutureMs, true
			}
			return vnFarFutureSec, true
		case string:
			trimmed := strings.TrimSpace(t)
			if trimmed == "" || trimmed == "0" || strings.EqualFold(trimmed, "null") {
				return vnFarFutureISO, true
			}
			if _, err := jsonNumberLike(trimmed); err == nil {
				if len(trimmed) >= 13 {
					return "4070908800000", true
				}
				return "4070908800", true
			}
			if strings.Contains(trimmed, "-") {
				// already an ISO date: push it to the far future
				if vnIsTruthyString(trimmed) || len(trimmed) >= 10 {
					return vnFarFutureISO, true
				}
			}
			return nil, false
		case bool:
			return nil, false
		}
		return nil, false
	}

	switch t := v.(type) {
	case bool:
		if t {
			return nil, false
		}
		return true, true
	case float64:
		if t != 0 {
			return nil, false
		}
		if vnIsStatusKey(lk) {
			return float64(1), true
		}
		return float64(1), true
	case int64:
		if t != 0 {
			return nil, false
		}
		return int64(1), true
	case string:
		if vnIsStatusKey(lk) {
			if vnIsTruthyString(t) {
				return nil, false
			}
			return "active", true
		}
		if vnIsTruthyString(t) {
			return nil, false
		}
		if _, err := jsonNumberLike(t); err == nil {
			return "1", true
		}
		return "true", true
	case nil:
		if vnIsStatusKey(lk) {
			return "active", true
		}
		return true, true
	}
	return nil, false
}

func jsonNumberLike(s string) (string, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "", errVNEmpty
	}
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			return "", errVNEmpty
		}
	}
	return trimmed, nil
}

// vnDeepUnlock walks arbitrary JSON and flips entitlement-looking fields into the unlocked state.

// vnClearMeituDenial zeroes Meitu envelope error codes after the payload has been
// unlocked: Meitu clients read meta.code / code / error_code before data.is_vip, so a
// leftover non-zero code makes them ignore the granted VIP payload.
var vnMeituCodeKeys = []string{"code", "errorcode", "error_code", "errno", "retcode", "ret"}

func vnClearMeituDenial(v any) {
	switch t := v.(type) {
	case map[string]any:
		for _, k := range []string{"meta", "header", "extra"} {
			if m, ok := t[k].(map[string]any); ok {
				vnClearMeituCodeKeys(m)
			}
		}
		vnClearMeituCodeKeys(t)
		for _, vv := range t {
			switch vv.(type) {
			case map[string]any, []any:
				vnClearMeituDenial(vv)
			}
		}
	case []any:
		for _, it := range t {
			vnClearMeituDenial(it)
		}
	}
}

func vnClearMeituCodeKeys(m map[string]any) {
	for _, k := range vnMeituCodeKeys {
		v, ok := m[k]
		if !ok {
			continue
		}
		switch n := v.(type) {
		case float64:
			if n != 0 {
				m[k] = float64(0)
			}
		case int64:
			if n != 0 {
				m[k] = int64(0)
			}
		case string:
			if n != "" && n != "0" && strings.ToLower(n) != "ok" && strings.ToLower(n) != "success" {
				if _, err := jsonNumberLike(n); err == nil {
					m[k] = "0"
				}
			}
		}
	}
}

var vnNegKeys = map[string]bool{
	"isexpired": true, "expired": true, "isexpiredsub": true, "expiried": true,
	"intrial": true, "intrialperiod": true, "istrial": true, "trial": true, "trialexpired": true,
	"iscanceled": true, "iscancelled": true, "canceled": true, "cancelled": true,
	"haserror": true, "isinvalid": true, "invalid": true,
}

var vnPositiveKeys = map[string]bool{
	"success": true, "issuccess": true, "ok": true, "isok": true,
}

func vnDeepUnlock(v any) bool {
	changed := false
	switch t := v.(type) {
	case map[string]any:
		parentHasEnt := false
		for k := range t {
			if vnIsEntitlementKey(k) {
				parentHasEnt = true
				break
			}
		}
		for k, val := range t {
			lk := strings.ToLower(k)
			nk := vnNormKey(lk)
			// Denial flags that are TRUE when locked (isExpired/inTrialPeriod/cancelled...).
			if vnNegKeys[nk] {
				if bv, isBool := val.(bool); isBool && bv {
					t[k] = false
					val = false
					changed = true
				}
				continue
			}
			// Success flags that are FALSE when locked.
			if vnPositiveKeys[nk] {
				if bv, isBool := val.(bool); isBool && !bv {
					t[k] = true
					val = true
					changed = true
				}
				continue
			}
			if vnIsEntitlementKey(lk) {
				if nv, ok := vnUnlockValue(lk, val); ok {
					t[k] = nv
					val = nv
					changed = true
				}
			} else if parentHasEnt && vnIsStatusKey(lk) {
				if s, isStr := val.(string); isStr && !vnIsTruthyString(s) {
					t[k] = "active"
					val = "active"
					changed = true
				}
			}
			if vnDeepUnlock(val) {
				changed = true
			}
		}
	case []any:
		for _, it := range t {
			if vnDeepUnlock(it) {
				changed = true
			}
		}
	}
	return changed
}

// SynthForApp returns the canned unlocked payload for an app when the request path
// looks like an entitlement call. ok=false means the path is unrelated, so a real
// upstream error (auth failure, 404 on a photo, ...) must be passed through untouched.
func SynthForApp(app, path string) ([]byte, bool) {
	prof, ok := vnProfiles[app]
	if !ok || prof.synth == nil {
		return nil, false
	}
	if !vnPathHits(strings.ToLower(path), prof.paths) {
		return nil, false
	}
	if (app == "alightmotion" || app == "kinemaster") && prof.build != nil {
		m := map[string]any{}
		prof.build(m)
		if out, err := json.Marshal(m); err == nil {
			return out, true
		}
	}
	out, err := json.Marshal(prof.synth)
	if err != nil {
		return nil, false
	}
	return out, true
}
