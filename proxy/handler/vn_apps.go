package handler

import (
	"encoding/json"
	"strings"
)

// VNAppHostMatch identifies which Vietnamese youth-popular app an upstream host belongs to.
func VNAppHostMatch(host string) string {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch {
	case h == "api-sub.meitu.com":
		return "wink"
	case h == "user-kaji-api.b612kaji.com":
		return "b612"
	case h == "h5.xiuxiu.meitu.com" || h == "api.xiuxiu.meitu.com":
		return "meitu"
	case h == "api.mr.pixocial.com" || h == "newbeee-api.beautyplus.com":
		return "beautyplus"
	case h == "user-snow-api.snow.me":
		return "snow"
	case h == "api.picsart.com":
		return "picsart"
	case h == "photos.adobe.io":
		return "lightroom"
	case h == "api-mobile.soundcloud.com":
		return "soundcloud"
	case strings.HasPrefix(h, "premium-") && strings.HasSuffix(h, ".truecaller.com"):
		return "truecaller"
	case strings.HasPrefix(h, "api") && strings.HasSuffix(h, ".intsig.net"):
		return "camscanner"
	case h == "us-central1-alight-creative.cloudfunctions.net":
		return "alightmotion"
	case h == "api-account.kinemasters.com":
		return "kinemaster"
	default:
		return ""
	}
}

// RewriteVNAppResponse applies non-destructive VIP entitlement mutations for popular VN iOS apps
// when the user only installs the DNS .mobileconfig (no Shadowrocket required).
func RewriteVNAppResponse(app, path string, body []byte, enabledApps map[string]bool) []byte {
	if app == "" {
		return body
	}
	if enabledApps != nil {
		if on, set := enabledApps[app]; set && !on {
			return body
		}
	}

	p := strings.ToLower(path)
	root, err := decodeObject(body)
	if err != nil {
		// Adobe Lightroom responses sometimes contain a while(1){} JSON prefix.
		if app == "lightroom" {
			trimmed := strings.TrimPrefix(strings.TrimSpace(string(body)), "while (1) {}")
			if r2, e2 := decodeObject([]byte(trimmed)); e2 == nil {
				root = r2
			} else {
				return body
			}
		} else {
			return body
		}
	}

	switch app {
	case "wink":
		if strings.Contains(p, "vip_info") {
			data := childObject(root, "data")
			data["is_vip"] = true
			data["vip_type"] = 1
			data["sub_type"] = 1
			data["in_trial_period"] = false
			data["valid_time"] = int64(4070908800000)
			data["expire_date"] = int64(4070908800000)
			data["show_renew_tip"] = false
			root["data"] = data
		}
	case "b612", "snow":
		if strings.Contains(p, "subscriber/status") {
			res := childObject(root, "result")
			res["activated"] = true
			res["vip"] = true
			res["is_vip"] = true
			res["status"] = "ACTIVE"
			res["expirationDate"] = int64(4070908800000)
			res["products"] = []map[string]any{
				{
					"productId":      "com.campmobile.snow.vip.1year",
					"managed":        false,
					"status":         "ACTIVE",
					"expirationDate": int64(4070908800000),
				},
			}
			root["result"] = res
		}
	case "meitu":
		if strings.Contains(p, "vip") || strings.Contains(p, "user") {
			data := childObject(root, "data")
			data["is_vip"] = true
			data["vip_type"] = 2
			data["valid"] = true
			data["expire_time"] = int64(4070908800)
			root["data"] = data
		}
	case "beautyplus":
		if strings.Contains(p, "manual_unlock") || strings.Contains(p, "asset/balance") {
			data := childObject(root, "data")
			data["is_vip"] = true
			data["status"] = 1
			data["balance"] = 99999
			data["expire_at"] = int64(4070908800)
			root["data"] = data
		}
	case "picsart":
		if strings.Contains(p, "subscription/apple/purchases") {
			root["status"] = "success"
			resp := childObject(root, "response")
			resp["is_eligible_for_grant"] = true
			resp["subscription_granted"] = true
			resp["plan"] = "gold"
			resp["expire_date"] = int64(4070908800000)
			root["response"] = resp
		}
	case "lightroom":
		if strings.Contains(p, "accounts") {
			ent := childObject(root, "entitlement")
			ent["status"] = "subscriber"
			ent["current_subs"] = map[string]any{
				"product_id": "lightroom_pro_yearly",
				"store":      "app_store",
				"expires_at": "2099-01-01T00:00:00Z",
			}
			root["entitlement"] = ent
		}
	case "soundcloud":
		if strings.Contains(p, "configuration/ios") {
			root["plan"] = map[string]any{
				"id":   "high_tier",
				"name": "SoundCloud Go+",
			}
			features := childObject(root, "features")
			features["high_quality_streaming"] = true
			features["offline_sync"] = true
			features["no_audio_ads"] = true
			root["features"] = features
		}
	case "truecaller":
		if strings.Contains(p, "subscriptions/status") || strings.Contains(p, "products/apple") {
			root["tier"] = map[string]any{"id": "gold", "feature": []any{}}
			root["isExpired"] = false
			root["inGracePeriod"] = false
			root["expire"] = "2099-01-01T00:00:00Z"
		}
	case "camscanner":
		if strings.Contains(p, "query_property") {
			data := childObject(root, "data")
			data["psnl_vip_property"] = map[string]any{
				"expiry":       "4070908800",
				"vip_type":     "vip",
				"auto_renewal": true,
				"svip":         1,
			}
			root["data"] = data
		}
	case "alightmotion":
		if strings.Contains(p, "getaccountstatusandlicenses") {
			res := childObject(root, "result")
			res["licenses"] = []map[string]any{
				{
					"type":       "subscription",
					"valid":      true,
					"productId":  "alightmotion_pro_1y",
					"expires":    int64(4070908800000),
					"autoRenew":  true,
				},
			}
			root["result"] = res
		}
	case "kinemaster":
		if strings.Contains(p, "user/subscribe") {
			root["is_valid_device"] = true
			root["has_valid_subscription"] = true
			root["expire_date"] = "2099-01-01T00:00:00Z"
		}
	}

	out, err := json.Marshal(root)
	if err != nil {
		return body
	}
	if app == "lightroom" && strings.HasPrefix(strings.TrimSpace(string(body)), "while (1) {}") {
		return append([]byte("while (1) {}"), out...)
	}
	return out
}
