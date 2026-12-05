package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInjectRevenueCatMultiAppsAndLocket(t *testing.T) {
	base := `{"request_date":"2026-01-01T00:00:00Z","subscriber":{"entitlements":{},"subscriptions":{}}}`

	// 1. Locket request preserves Locket Gold keys
	locketOut, err := InjectRevenueCatForRequest([]byte(base), "Locket/2.75.0 CFNetwork/1498 Darwin/23.6.0", "co.locket.Locket", "https://api.revenuecat.com/v1/subscribers/u1")
	if err != nil {
		t.Fatalf("locket RC error: %v", err)
	}
	if !strings.Contains(string(locketOut), `"locket_1600_1y"`) || !strings.Contains(string(locketOut), `"Gold"`) {
		t.Fatalf("locket RC missing Gold/product: %s", locketOut)
	}

	// 2. Mapped app (Notability) gets exact Notability entitlement & product
	notaOut, err := InjectRevenueCatForRequest([]byte(base), "Notability/14.0 CFNetwork/1498", "com.gingerlabs.Notability", "https://api.revenuecat.com/v1/subscribers/u2")
	if err != nil {
		t.Fatalf("notability RC error: %v", err)
	}
	if !strings.Contains(string(notaOut), `"com.gingerlabs.Notability.premium_subscription"`) || !strings.Contains(string(notaOut), `"premium"`) {
		t.Fatalf("notability RC missing expected entitlement: %s", notaOut)
	}

	// 3. Unknown RC app gets fallback + extends upstream existing entitlement
	unk := `{"subscriber":{"entitlements":{"custom_ent":{"expires_date":"2020-01-01T00:00:00Z","product_identifier":"old_pid"}},"subscriptions":{}}}`
	unkOut, err := InjectRevenueCatForRequest([]byte(unk), "SomeRandomApp/1.0", "com.random.app", "https://api.revenuecat.com/v1/subscribers/u3")
	if err != nil {
		t.Fatalf("unknown RC error: %v", err)
	}
	if !strings.Contains(string(unkOut), `"custom_ent"`) || !strings.Contains(string(unkOut), `"all_access"`) || !strings.Contains(string(unkOut), `"9999-01-09T10:10:14Z"`) {
		t.Fatalf("unknown RC fallback missing expected fields: %s", unkOut)
	}
}

func TestNNATPreRequestAndResponses(t *testing.T) {
	// Pre-requests
	for _, tc := range []struct {
		host, path, want string
	}{
		{"ssl-api.itranslateapp.com", "/accounts/v1/subscriptions/verify/ios", "com.itranslate.pro.yearly"},
		{"license.pdfexpert.com", "/api/2.0/pdfexpert6/subscription/refresh", "com.readdle.PDFExpert5"},
		{"license.pdfexpert.com", "/api/2.0/documents/subscription/refresh", "com.readdle.ReaddleDocsIPad"},
		{"restore-access.indream.app", "/restoreAccess?id=123", `"premiumAccess":true`},
	} {
		out, ok := HandleNNATPreRequest(tc.host, tc.path)
		if !ok || !strings.Contains(string(out), tc.want) {
			t.Fatalf("HandleNNATPreRequest(%s%s) got (%v, %s) want %s", tc.host, tc.path, ok, out, tc.want)
		}
	}

	// Response mutations
	cases := []struct {
		host, path, body, want string
	}{
		{"api.duolingo.com", "/2017-06-30/users/123", `{"gems":10,"health":{}}`, `"hasSuper":true`},
		{"pool.elsanow.io", "/entitlement/api/v1/user/entitlements", `{"tier":{},"entitlements":{"features":[{"credit_total":5,"start_at":0,"owner_id":"u"}]}}`, `"credit_total":999`},
		{"api.busuu.com", "/users/me", `{"user":{"id":1}}`, `"subscription_type":"premium_plus"`},
		{"api.mycake.me", "/v1/users/me", `{"id":1,"data":{}}`, `"is_plus":true`},
		{"quizlet.com", "/webapi/3.4/users/1", `{"responses":[{"models":{"user":[{"id":1,"is_plus":false}]}}]}`, `"self_study_subscription_type":2`},
		{"lapi.photomath.net", "/v4/me", `{"content":{"subscription":{},"tier":{},"scope":[]}}`, `"paid:solution"`},
		{"subscription.grammarly.com", "/api/v1/subscription", `{"isPremium":false}`, `"plagiarismOn":true`},
		{"vsco.co", "/api/subscriptions/2.1/user-subscriptions", `{"user_subscription":{}}`, `"VSCO_MEMBERSHIP"`},
		{"v1.darkroom.co", "/v1/receipts/apple", `{"profile":{}}`, `"membership_type":"forever"`},
		{"com.zijayrate.analogcam", "/vipforever10", `{"result":{}}`, `"vip_type":"forever"`},
		{"server.yoyiapp.com", "/fimo-user/user", `{"user":{}}`, `"isSubscribe":true`},
		{"api.funimate.com", "/users/me", `{"user":{}}`, `"is_pro":true`},
		{"lcs-mobile-cops.adobe.io", "/mobile_profile", `{}`, `"PHOTOSHOP_EXPRESS_PREMIUM"`},
		{"lcs-mobile-cops.adobe.io", "/v1/entitlements", `{}`, `"AcrobatPlus"`},
		{"account.wps.com", "/api/users/123/overview", `{"level":0}`, `"level":88`},
		{"www.xmind.app", "/_res/devices", `{"license":{}}`, `"status":"sub"`},
		{"api.calm.com", "/me", `{"is_lifetime":false}`, `"is_lifetime":true`},
		{"api.prod.headspace.com", "/v1/user-subscriptions", `{"has_subscription":false}`, `"com.headspace.annual"`},
		{"mobile-api.adguard.org", "/api/1.0/ios_validate_receipt/", `{}`, `"com.adguard.lifetimePurchase"`},
		{"app.algoriddim.com", "/api/v1/validate-receipt", `{}`, `"com.algoriddim.djay_pro_yearly"`},
		{"mb3admin.com", "/admin/service/registration/validateDevice", `{}`, `"resultCode":"GOOD"`},
		{"api.rophim1.vip", "/baseapi/api/v1/tcoin/me", `{"balance":0}`, `"thungBalance":999999999`},
		{"remini.oracle.bendingspoonsapps.com", "/v1/users/remini", `{}`, `"com.bigwinepot.nwdn.international.1y_p99_99_ft_pro"`},
		{"notability.com", "/subscriptions", `{}`, `"com.gingerlabs.Notability.premium_subscription"`},
		{"dayone.app", "/api/v2/users/account-status", `{}`, `"subscriptionName":"premium"`},
	}
	for _, tc := range cases {
		out, changed := RewriteNNATResponse(tc.host, tc.path, "", []byte(tc.body))
		if !changed {
			t.Fatalf("%s%s expected changed=true, got false", tc.host, tc.path)
		}
		var m map[string]any
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatalf("%s%s invalid JSON output: %v (%s)", tc.host, tc.path, err, out)
		}
		if !strings.Contains(string(out), tc.want) {
			t.Fatalf("%s%s missing %s in %s", tc.host, tc.path, tc.want, out)
		}
	}

	// Non-entitlement web route on quizlet.com must stay untouched
	html := `<html>hello</html>`
	out, changed := RewriteNNATResponse("quizlet.com", "/latest", "", []byte(html))
	if changed || string(out) != html {
		t.Fatalf("quizlet HTML path mutated unexpectedly: %v %s", changed, out)
	}
}
