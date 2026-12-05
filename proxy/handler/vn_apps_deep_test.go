package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func vnCase(t *testing.T, app, path, locked string) map[string]any {
	t.Helper()
	out, forceOK := RewriteVNAppResponseEx(app, path, []byte(locked), nil)
	if !forceOK {
		t.Fatalf("%s: expected forceOK on %s, got body %s", app, path, out)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("%s: output is not valid JSON: %v (%s)", app, err, out)
	}
	return m
}

func vnFlat(t *testing.T, m map[string]any) string {
	t.Helper()
	b, _ := json.Marshal(m)
	return strings.ToLower(string(b))
}

func TestVNAllAppsDeepUnlock(t *testing.T) {
	cases := []struct {
		app    string
		path   string
		locked string
		want   []string
	}{
		{"wink", "/v2/user/vip_info_by_group.json", `{"data":{"is_vip":false,"vip_type":0}}`, []string{`"is_vip":true`}},
		{"b612", "/v1/purchase/subscription/subscriber/status", `{"result":{"vip":false,"activated":false}}`, []string{`"activated":true`}},
		{"snow", "/v2/subscriber/status", `{"result":{"is_vip":false}}`, []string{`"is_vip":true`}},
		{"meitu", "/v1/user/vip/info", `{"data":{"is_vip":false,"vip_type":0}}`, []string{`"is_vip":true`}},
		{"beautyplus", "/v1/asset/balance/manual_unlock", `{"data":{"is_vip":false,"balance":0}}`, []string{`"is_vip":true`}},
		{"picsart", "/v1/subscription/apple/purchases", `{"status":"error","response":{"subscription_granted":false}}`, []string{`"subscription_granted":true`}},
		{"lightroom", "/v2/accounts/login", `{"entitlement":{"status":"free"}}`, []string{`"status":"subscriber"`}},
		{"soundcloud", "/configuration/ios", `{"plan":{"id":"free"},"features":{"offline_sync":false,"no_audio_ads":false}}`, []string{`"offline_sync":true`}},
		{"truecaller", "/v2/subscriptions/status", `{"tier":{"id":"free"},"isExpired":true}`, []string{`"isexpired":false`}},
		{"camscanner", "/api/v1/query_property", `{"data":{"psnl_vip_property":{"vip_type":"none","expiry":"0"}}}`, []string{`"vip_type":"vip"`}},
		{"alightmotion", "/getAccountStatusAndLicenses", `{"error":{"status":"UNAUTHENTICATED","message":"missing token"}}`, []string{`"result":"success"`, `"RemoveWatermark"`, `"MemberEffects"`, `"alightcreative.motion.1y_t60_1w"`, `"autoRenewing":true`, `"linkStatus":"linked-current"`, `"valid":true`}},
		{"kinemaster", "/v1/user/subscribe/status", `{"is_valid_device":false,"has_valid_subscription":false,"state_code":1001}`, []string{`"has_valid_subscription":true`, `"expiration_date_ms":4071600000000`, `"subscription_product_id":"com.kinemaster.sub.annual.ia2"`, `"is_table_resettable":true`, `"state_code":0`}},
		{"kinemaster", "/v1/product/verifyReceipt", `{"state_code":403}`, []string{`"has_valid_subscription":true`, `"subscription_product_id":"com.kinemaster.sub.annual.ia2"`}},
	}

	for _, c := range cases {
		m := vnCase(t, c.app, c.path, c.locked)
		flat := vnFlat(t, m)
		for _, w := range c.want {
			if !strings.Contains(flat, strings.ToLower(w)) {
				t.Errorf("%s: missing %s in %s", c.app, w, flat)
			}
		}
	}
}

func TestVNAppsSynthesizeOnDeniedBody(t *testing.T) {
	// Upstream denies with a non-JSON / empty body on an entitlement path.
	for _, app := range []string{"wink", "b612", "snow", "meitu", "beautyplus", "picsart",
		"lightroom", "soundcloud", "truecaller", "camscanner", "alightmotion", "kinemaster"} {
		prof := vnProfiles[app]
		if len(prof.paths) == 0 {
			t.Fatalf("%s has no paths", app)
		}
		out, forceOK := RewriteVNAppResponseEx(app, "/"+prof.paths[0], []byte(""), nil)
		if !forceOK || len(out) == 0 {
			t.Fatalf("%s: expected synthesized payload, got %q", app, out)
		}
		var m map[string]any
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatalf("%s: synthesized payload invalid: %v", app, err)
		}
	}
}

func TestVNAppsUntouchedCases(t *testing.T) {
	// Non-entitlement path must stay byte-identical.
	locked := `{"data":{"foo":"bar"}}`
	out, forceOK := RewriteVNAppResponseEx("wink", "/v2/feed/list", []byte(locked), nil)
	if forceOK || string(out) != locked {
		t.Fatalf("non-entitlement path mutated: %s", out)
	}

	// Disabled app must stay byte-identical even on entitlement paths.
	out, forceOK = RewriteVNAppResponseEx("wink", "/v2/user/vip_info", []byte(locked), map[string]bool{"wink": false})
	if forceOK || string(out) != locked {
		t.Fatalf("disabled app mutated: %s", out)
	}

	// Root arrays are supported.
	arr := `[{"is_vip":false},{"is_vip":false}]`
	out, forceOK = RewriteVNAppResponseEx("meitu", "/v1/user/vip/list", []byte(arr), nil)
	if !forceOK || !strings.Contains(string(out), `"is_vip":true`) {
		t.Fatalf("array root not unlocked: %s", out)
	}

	// Lightroom while(1) prefix is preserved.
	out, forceOK = RewriteVNAppResponseEx("lightroom", "/v2/accounts/x", []byte(`while (1) {} {"entitlement":{"status":"free"}}`), nil)
	if !forceOK || !strings.HasPrefix(string(out), "while (1) {}") {
		t.Fatalf("lightroom prefix lost: %s", out)
	}
}

func TestVNAppHostMatchCoverage(t *testing.T) {
	pairs := map[string]string{
		"api-sub.meitu.com":                              "wink",
		"api.meitu.com":                                  "meitu",
		"h5.xiuxiu.meitu.com":                            "meitu",
		"user-kaji-api.b612kaji.com":                     "b612",
		"api.b612kaji.com":                               "b612",
		"api.mr.pixocial.com":                            "beautyplus",
		"api.beautyplus.com":                             "beautyplus",
		"user-snow-api.snow.me":                          "snow",
		"api.picsart.com":                                "picsart",
		"photos.adobe.io":                                "lightroom",
		"lr.adobe.io":                                    "lightroom",
		"api-mobile.soundcloud.com":                      "soundcloud",
		"api-v2.soundcloud.com":                          "soundcloud",
		"premium-3.truecaller.com":                       "truecaller",
		"premium.truecaller.com":                         "truecaller",
		"api-cn.intsig.net":                              "camscanner",
		"api.intsig.net":                                 "camscanner",
		"us-central1-alight-creative.cloudfunctions.net": "alightmotion",
		"europe-west1-alight-creative.cloudfunctions.net": "alightmotion",
		"api.alightcreative.com":                         "alightmotion",
		"api-account.kinemasters.com":                    "kinemaster",
		"api-asset.kinemasters.com":                      "kinemaster",
		"api-assetstore.kinemasters.com":                 "kinemaster",
		"api-kinemaster-assetstore.kinemasters.com":      "kinemaster",
		"api.kinemaster.com":                             "kinemaster",
	}
	for host, want := range pairs {
		if got := VNAppHostMatch(host); got != want {
			t.Errorf("VNAppHostMatch(%q)=%q want %q", host, got, want)
		}
	}
}

func TestAlightMotionAndKineMasterExactSchemasAndBypass(t *testing.T) {
	// Login/token paths on KineMaster & unrelated account deletion paths on AlightMotion stay untouched.
	loginBody := `{"token":"abc","ok":true}`
	if out, forceOK := RewriteVNAppResponseEx("kinemaster", "/v1/user/login", []byte(loginBody), nil); forceOK || string(out) != loginBody {
		t.Fatalf("kinemaster login must remain untouched: forceOK=%v out=%s", forceOK, out)
	}
	if out, ok := SynthForApp("alightmotion", "/getAccountStatusAndLicenses"); !ok || !strings.Contains(string(out), `"RemoveWatermark"`) || !strings.Contains(string(out), `"result":"success"`) {
		t.Fatalf("alightmotion SynthForApp missing canonical fields: ok=%v out=%s", ok, out)
	}
	// Error key must be stripped when AlightMotion cloud function responds with error envelope.
	amErrOut, amOK := RewriteVNAppResponseEx("alightmotion", "/getAccountStatusAndLicenses", []byte(`{"error":{"status":"UNAUTHENTICATED"}}`), nil)
	if !amOK || strings.Contains(string(amErrOut), `"error"`) || !strings.Contains(string(amErrOut), `"linkStatus":"linked-current"`) {
		t.Fatalf("alightmotion rewrite did not strip error / keep linkStatus: %s", amErrOut)
	}
	// iTunes verifyReceipt restore fallback maps KineMaster & AlightMotion exact SKUs.
	kmRcp, ok := RewriteNNATResponse("buy.itunes.apple.com", "/verifyReceipt", "KineMaster/7.0", []byte(`{"receipt":{"bundle_id":"com.kinemaster.kios"}}`))
	if !ok || !strings.Contains(string(kmRcp), `"com.kinemaster.sub.annual.ia2"`) {
		t.Fatalf("expected KineMaster iTunes SKU mapping, got ok=%v out=%s", ok, kmRcp)
	}
	amRcp, ok := RewriteNNATResponse("buy.itunes.apple.com", "/verifyReceipt", "AlightMotion/5.0", []byte(`{"receipt":{"bundle_id":"com.alightcreative.motion"}}`))
	if !ok || !strings.Contains(string(amRcp), `"alightcreative.motion.1y_t60_1w"`) {
		t.Fatalf("expected AlightMotion iTunes SKU mapping, got ok=%v out=%s", ok, amRcp)
	}
}
