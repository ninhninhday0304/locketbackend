package handler

import (
	"encoding/json"
	"strings"
	"time"
)

const (
	nnatFarFutureISO = "2099-12-31T23:59:59.000Z"
	nnatFarFutureSec = int64(4102444800)
	nnatFarFutureMs  = int64(4102444800000)
)

// IsNNATHost reports whether host is covered by the NguyenNgocAnhTu multi-app rewriter.
func isDuolingoHost(h string) bool {
	h = normalizeNNATHost(h)
	if h == "api.duolingo.com" || h == "ios-api-cdn.duolingo.com" {
		return true
	}
	if strings.HasSuffix(h, ".duolingo.com") || strings.HasSuffix(h, ".duolingo.cn") {
		sub := strings.TrimSuffix(strings.TrimSuffix(h, ".duolingo.com"), ".duolingo.cn")
		if strings.HasPrefix(sub, "ios-api-") || sub == "ios-api" || strings.HasPrefix(sub, "api") {
			return true
		}
	}
	return false
}

func IsNNATHost(host string) bool {
	if isDuolingoHost(host) {
		return true
	}
	h := normalizeNNATHost(host)
	if h == "" {
		return false
	}
	if _, ok := nnatExactHosts[h]; ok {
		return true
	}
	return strings.HasSuffix(h, ".oracle.bendingspoonsapps.com") ||
		strings.HasSuffix(h, ".grammarly.com") ||
		strings.HasSuffix(h, ".account.wps.com")
}

func normalizeNNATHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if idx := strings.IndexByte(h, ':'); idx > 0 {
		h = h[:idx]
	}
	return strings.TrimSuffix(h, ".")
}

var nnatExactHosts = map[string]bool{
	"vsco.co":                                true,
	"lapi.photomath.net":                     true,
	"www.xmind.app":                          true,
	"www.xmind.net":                          true,
	"www.xmind.cn":                           true,
	"api.funimate.com":                       true,
	"api.busuu.com":                          true,
	"api.duolingo.com":                       true,
	"ios-api-cdn.duolingo.com":               true,
	"pool.elsanow.io":                        true,
	"api.elsaspeak.com":                      true,
	"mobile-api.adguard.org":                 true,
	"subscription.grammarly.com":             true,
	"api.mycake.me":                          true,
	"quizlet.com":                            true,
	"app.algoriddim.com":                     true,
	"api.prod.headspace.com":                 true,
	"lcs-mobile-cops.adobe.io":               true,
	"mb3admin.com":                           true,
	"api.rophim1.vip":                        true,
	"rophimapi.net":                          true,
	"account.wps.com":                        true,
	"account.wps.cn":                         true,
	"v1.darkroom.co":                         true,
	"com.zijayrate.analogcam":                true,
	"server.yoyiapp.com":                     true,
	"api.calm.com":                           true,
	"license.pdfexpert.com":                  true,
	"app.bilibili.com":                       true,
	"api.flexibits.com":                      true,
	"ssl-api.itranslateapp.com":              true,
	"payment-api.lingvist.com":               true,
	"accounts.agenda.com":                    true,
	"service.ilovepdf.com":                   true,
	"api.mondlylanguages.com":                true,
	"api.memrise.com":                        true,
	"api.alohaprofile.com":                   true,
	"pre.dailyyoga.com":                      true,
	"app-subscription-proxy.accuweather.com": true,
	"api-production.endel.io":                true,
	"flomoapp.com":                           true,
	"backend.getdrafts.com":                  true,
	"api.gotokeep.com":                       true,
	"payments.invideo.io":                    true,
	"restore-access.indream.app":             true,
	"ars.alar.my":                            true,
	"notability.com":                         true,
	"pro.smallpdf.com":                       true,
	"billing.peakcloud.org":                  true,
	"api.polaxiong.com":                      true,
	"premium-api.myfitnesspal.com":           true,
	"apic.musixmatch.com":                    true,
	"mid.zineapi.com":                        true,
	"apimboom2.globaldelight.net":            true,
	"api.craft.do":                           true,
	"api.sortedapp.com":                      true,
	"buy.itunes.apple.com":                   true,
	"dayone.app":                             true,
	"api.picsart.cn":                         true,
	"api.meiease.com":                        true,
	"api.meiease.cn":                         true,
}

// HandleNNATPreRequest returns an immediate synthetic 200 JSON response for endpoints
// that expect a pre-upstream http-request intercept (iTranslate, PDFExpert refresh, Nicegram).
func HandleNNATPreRequest(host, path string) ([]byte, bool) {
	h := normalizeNNATHost(host)
	lp := strings.ToLower(path)

	switch {
	case h == "ssl-api.itranslateapp.com" && strings.Contains(lp, "/subscriptions/verify/ios"):
		b, _ := json.Marshal(map[string]any{
			"licenses": []any{
				map[string]any{
					"bundle_id":               "com.outerspaceapps.itranslate",
					"expires_date_ms":         nnatFarFutureMs,
					"is_trial_period":         false,
					"original_transaction_id": "160000714859958",
					"product_id":              "com.itranslate.pro.yearly",
					"transaction_id":          "160000714859958",
				},
			},
		})
		return b, true

	case h == "license.pdfexpert.com" && strings.Contains(lp, "/subscription/refresh"):
		bundle := "com.readdle.PDFExpert5"
		if strings.Contains(lp, "/documents/") {
			bundle = "com.readdle.ReaddleDocsIPad"
		}
		b, _ := json.Marshal(map[string]any{
			"bundleId":                   bundle,
			"chargingPlatform":           "iOS AppStore",
			"receiptStatus":              "ok",
			"subscriptionState":          "active",
			"subscriptionExpirationDate": "23:59 31/12/2099",
			"isPDFExpert6User":           true,
		})
		return b, true

	case h == "restore-access.indream.app" && strings.Contains(lp, "/restoreaccess"):
		return []byte(`{"data":{"premiumAccess":true}}`), true
	}

	return nil, false
}

// RewriteNNATResponse mutates JSON responses for all supported multi-app endpoints.
func RewriteNNATResponse(host, path, ua string, body []byte) ([]byte, bool) {
	h := normalizeNNATHost(host)
	lp := strings.ToLower(path)
	if h == "" || !nnatPathAllowed(h, lp) {
		return body, false
	}

	val, ok, err := vnDecode(body)
	var obj map[string]any
	if err == nil && ok {
		obj, _ = val.(map[string]any)
	}

	switch {
	case h == "buy.itunes.apple.com":
		return rewriteITunesReceipt(obj, ua, body)

	case h == "mb3admin.com":
		if obj == nil {
			obj = map[string]any{}
		}
		obj["cacheExpirationDays"] = 999
		obj["message"] = "Device is valid"
		obj["resultCode"] = "GOOD"
		return mustMarshal(obj, body)

	case h == "lcs-mobile-cops.adobe.io":
		if strings.Contains(lp, "/mobile_profile") {
			return mustMarshal(map[string]any{
				"mobileProfile": map[string]any{
					"profileStatus": "PROFILE_AVAILABLE",
					"relationshipProfile": map[string]any{
						"commerce": map[string]any{
							"subscriptions": []any{
								map[string]any{
									"productArrangement": "INDIVIDUAL",
									"productName":        "PHOTOSHOP_EXPRESS_PREMIUM",
									"status":             "ACTIVE",
									"store":              "APPLE_APPSTORE",
									"contractId":         "b1steam_premium_2026",
								},
							},
						},
					},
				},
			}, body)
		}
		if obj == nil {
			return body, false
		}
		obj["subscriptions"] = []any{
			map[string]any{"subscription_name": "AcrobatPlus", "subscription_level": "Plus", "subscription_state": "ACTIVE", "sub_ref": "", "biz_source": "CCC", "billing_term": nil},
			map[string]any{"subscription_name": "ESign", "subscription_level": "Basic", "subscription_state": "ACTIVE", "sub_ref": "", "biz_source": "CCC", "billing_term": nil},
			map[string]any{"subscription_name": "PDFPack", "subscription_level": "Plus", "subscription_state": "ACTIVE", "sub_ref": "", "biz_source": "", "billing_term": nil},
			map[string]any{"subscription_name": "CreatePDF", "subscription_level": "Basic", "subscription_state": "ACTIVE", "sub_ref": "", "biz_source": "CCC", "billing_term": nil},
		}
		return mustMarshal(obj, body)

	case h == "app.algoriddim.com":
		if obj == nil {
			obj = map[string]any{}
		}
		item := map[string]any{
			"quantity":                "1",
			"product_id":              "com.algoriddim.djay_pro_yearly",
			"transaction_id":          "2000001108724193",
			"original_transaction_id": "2000001108724193",
			"purchase_date":           "2024-01-09 02:00:00 Etc/GMT",
			"original_purchase_date":  "2024-01-09 02:00:00 Etc/GMT",
			"expires_date":            "2099-12-31 23:59:59 Etc/GMT",
			"is_trial_period":         "false",
		}
		obj["status"] = 0
		obj["receipt"] = map[string]any{
			"receipt_type": "Production",
			"bundle_id":    "com.algoriddim.djay-iphone",
			"in_app":       []any{item},
		}
		obj["latest_receipt_info"] = []any{item}
		return mustMarshal(obj, body)
	}

	if obj == nil {
		return body, false
	}

	switch {
	case isDuolingoHost(h):
		rewriteDuolingoMax(obj)

	case h == "pool.elsanow.io" || h == "api.elsaspeak.com":
		rewriteElsa(obj, lp)

	case h == "api.busuu.com":
		user, hasUser := obj["user"].(map[string]any)
		if !hasUser || user == nil {
			return body, false
		}
		user["premium"] = true
		user["premium_until"] = nnatFarFutureISO
		user["subscription_type"] = "premium_plus"
		user["is_trial"] = false
		user["features"] = map[string]any{
			"offline_mode": true, "grammar_review": true, "vocabulary_trainer": true,
			"travel_courses": true, "business_courses": true, "certificates": true,
		}

	case h == "api.mycake.me":
		memTemplate := map[string]any{
			"type": "PLUS", "status": "ACTIVE", "is_active": true,
			"started_at": "2024-01-01T00:00:00Z", "expire_at": nnatFarFutureISO,
			"expired_at": nnatFarFutureISO, "payment_type": "APP_STORE", "auto_renew": true,
		}
		if _, has := obj["membership"]; has || obj["id"] != nil {
			m := childObject(obj, "membership")
			for k, v := range memTemplate {
				m[k] = v
			}
		}
		if d, ok := obj["data"].(map[string]any); ok && d != nil {
			d["is_plus"] = true
			dm := childObject(d, "membership")
			for k, v := range memTemplate {
				dm[k] = v
			}
		}

	case h == "quizlet.com":
		if responses, ok := obj["responses"].([]any); ok {
			for _, item := range responses {
				im, _ := item.(map[string]any)
				if im == nil {
					continue
				}
				models, _ := im["models"].(map[string]any)
				if models == nil {
					continue
				}
				users, _ := models["user"].([]any)
				for _, u := range users {
					if um, ok := u.(map[string]any); ok && um != nil {
						patchQuizletUser(um)
					}
				}
			}
		}
		if _, ok := obj["is_plus"]; ok || obj["username"] != nil {
			patchQuizletUser(obj)
		}

	case h == "lapi.photomath.net":
		c := obj
		if cm, ok := obj["content"].(map[string]any); ok && cm != nil {
			c = cm
		}
		sub := childObject(c, "subscription")
		if _, ok := sub["packageName"]; !ok {
			sub["packageName"] = "com.microblink.PhotoMath"
		}
		if _, ok := sub["productId"]; !ok {
			sub["productId"] = "com.microblink.PhotoMath.purchase.genius.one_year"
		}
		if _, ok := sub["orderId"]; !ok {
			sub["orderId"] = "320000813070599"
		}
		sub["expiry"] = nnatFarFutureISO
		if _, ok := sub["started"]; !ok {
			sub["started"] = "2021-01-01T00:00:00.000Z"
		}
		sub["autoRenewing"] = true
		sub["status"] = "active"
		sub["inGracePeriod"] = false
		tier := childObject(c, "tier")
		tier["level"] = "genius"
		if _, ok := tier["added"]; !ok {
			tier["added"] = "2021-01-01T00:00:00.000Z"
		}
		if scope, ok := c["scope"].([]any); ok {
			c["scope"] = append(scope, "paid:solution")
		}

	case h == "subscription.grammarly.com" || strings.HasSuffix(h, ".grammarly.com"):
		obj["isPremium"] = true
		obj["description"] = "1-year Grammarly Subscription"
		obj["title"] = "Annual"
		obj["type"] = "Premium"
		obj["freemium"] = false
		obj["grammarlyEdu"] = true
		obj["free"] = false
		obj["institutionProofit"] = true
		obj["Proofit"] = true
		obj["isAppleSubscription"] = true
		obj["plagiarismOn"] = true

	case h == "vsco.co":
		us := childObject(obj, "user_subscription")
		us["subscription_code"] = "VSCO_MEMBERSHIP"
		us["expires_on_sec"] = int64(32662137600)
		us["is_active"] = true
		us["is_trial_period"] = false
		us["payment_type"] = 1
		us["subscription_type"] = "yearly"
		us["granted_by"] = "apple"

	case h == "v1.darkroom.co":
		p := childObject(obj, "profile")
		p["membership_type"] = "forever"
		p["is_subscriber"] = true
		p["is_active"] = true
		p["subscription_expiration_date"] = int64(32662137600000)

	case h == "com.zijayrate.analogcam":
		r := childObject(obj, "result")
		r["is_vip"] = true
		r["vip_type"] = "forever"
		r["expire_time"] = int64(32662137600000)

	case h == "server.yoyiapp.com":
		u := childObject(obj, "user")
		u["subscribe"] = 1
		u["expireTime"] = int64(32662137600000)
		u["isSubscribe"] = true

	case h == "api.funimate.com":
		if u, ok := obj["user"].(map[string]any); ok && u != nil {
			u["is_pro"] = true
			u["pro_status"] = "active"
			u["pro_expires_at"] = nnatFarFutureISO
			u["subscription_type"] = "yearly"
		}

	case h == "account.wps.com" || h == "account.wps.cn" || strings.HasSuffix(h, ".account.wps.com"):
		obj["result"] = "ok"
		obj["level"] = 88
		obj["vip"] = map[string]any{
			"name":   "è¶…çº§ä¼å‘˜",
			"has_ad": 0,
			"enabled": []any{
				map[string]any{"id": 12, "name": "ç¨»å£³ä¼å‘˜", "expire_time": 32662137600},
				map[string]any{"id": 20, "name": "WPSä¼å‘˜", "expire_time": 32662137600},
				map[string]any{"id": 40, "name": "è¶…çº§ä¼å‘˜", "expire_time": 32662137600},
			},
		}

	case h == "www.xmind.app" || h == "www.xmind.net" || h == "www.xmind.cn":
		lic := childObject(obj, "license")
		lic["status"] = "sub"
		lic["expireTime"] = int64(4071600000000)

	case h == "api.calm.com":
		obj["is_lifetime"] = true
		obj["valid"] = true
		obj["expires"] = nnatFarFutureISO
		obj["is_free"] = false
		if _, ok := obj["subscription_plan"]; !ok {
			obj["subscription_plan"] = "com.calm.yearly.trial.one_week.usd_50"
		}
		obj["has_ever_done_free_trial"] = true
		obj["in_free_trial_window"] = false
		obj["is_renewable"] = true
		obj["will_renew"] = true
		if u, ok := obj["user"].(map[string]any); ok && u != nil {
			u["is_lifetime"] = true
			u["valid"] = true
			u["expires"] = nnatFarFutureISO
			u["is_free"] = false
		}

	case h == "api.prod.headspace.com":
		obj["subscriptions"] = []any{
			map[string]any{
				"sku":        "com.headspace.annual",
				"status":     "active",
				"store":      "apple",
				"is_trial":   false,
				"expires_at": nnatFarFutureISO,
				"started_at": "2024-01-09T02:00:00Z",
				"product_id": "com.headspace.annual",
			},
		}
		obj["has_subscription"] = true

	case h == "mobile-api.adguard.org":
		obj["products"] = []any{
			map[string]any{
				"premium_status": "ACTIVE",
				"product_id":     "com.adguard.lifetimePurchase",
			},
		}

	case h == "api.rophim1.vip" || h == "rophimapi.net":
		rewriteRophim(obj, lp)

	case h == "api.picsart.cn" || h == "api.meiease.com" || h == "api.meiease.cn":
		if strings.Contains(lp, "/storages") {
			return mustMarshal(map[string]any{
				"status": "success",
				"response": map[string]any{
					"storages": []any{map[string]any{
						"storage_id": "cloud_storage_premium", "storage_limit_in_mb": 102400, "used_storage_in_mb": 0,
					}},
				},
			}, body)
		}
		vnBuildPicsart(obj)

	case strings.HasSuffix(h, ".oracle.bendingspoonsapps.com"):
		bsID := "com.focos.1y_t130_bundle_creator"
		switch {
		case strings.Contains(lp, "splice"):
			bsID = "com.path36.SpliceFree.1y_t150_bundle"
		case strings.Contains(lp, "filmicpro"):
			bsID = "com.cinegenix.filmic.pro.1y_t130_bundle_creator"
		case strings.Contains(lp, "firstlight"):
			bsID = "com.filmicpro.firstlight.1y_t130_bundle_creator"
		case strings.Contains(lp, "doubletake"):
			bsID = "com.filmicpro.doubletake.1w_t20_bundle_creator"
		case strings.Contains(lp, "remini"):
			bsID = "com.bigwinepot.nwdn.international.1y_p99_99_ft_pro"
		case strings.Contains(lp, "focoslive"):
			bsID = "com.focoslive.1y_t130_adj"
		case strings.Contains(lp, "thirtydayfitness"):
			bsID = "com.vigorapps.30DayFitness.1y_t130_bundle_adj"
		case strings.Contains(lp, "sleep"):
			bsID = "com.bendingspoonsapps.SleepHelp.1y_t100_bundle_adj"
		case strings.Contains(lp, "yoga"):
			bsID = "com.flyingnayeem.yoga.1y_t100_1w_bundle_adj"
		}
		me := childObject(obj, "me")
		me["active_subscriptions_ids"] = []string{bsID}
		me["active_bundle_subscriptions"] = []any{map[string]any{
			"expiry": "2099-09-09T09:09:09+00:00", "product_id": bsID, "features": []string{"unlock"},
		}}
		st := childObject(obj, "settings")
		idObj := childObject(st, "__identity__")
		idObj["expiration"] = "2099-09-09T09:09:09+00:00"

	case h == "license.pdfexpert.com":
		obj["isEligibleForTrial"] = false
		obj["subscriptionState"] = "active"
		obj["subscriptionExpirationDate"] = "23:59 31/12/2099"
		obj["isPDFExpert6User"] = true
		obj["isReaddleStorageUser"] = true
		obj["subscriptionAutoRenewStatus"] = "autoRenewOn"

	case h == "app.bilibili.com":
		d := childObject(obj, "data")
		vip := childObject(d, "vip")
		vip["type"] = 2
		vip["status"] = 1
		vip["vip_pay_type"] = 1
		vip["due_date"] = nnatFarFutureMs
		vip["role"] = 3

	case h == "api.flexibits.com":
		obj["subscription"] = map[string]any{
			"autorenew": true, "expiration": "2099-02-15T09:09:14Z", "expires": "2099-02-15T09:09:14Z",
			"subscription_type": "AppStore", "is_expired": false, "trial": false,
		}

	case h == "payment-api.lingvist.com":
		obj["services"] = []any{map[string]any{
			"service": "unlimited", "is_infinite": true, "active_since_ts": "2023-09-26T05:56:06.980051Z",
			"subscription": map[string]any{"uuid": "b1steam-vip", "period": "P1Y", "is_recurring": true, "group_name": "unlimited", "expiration_ts": "2099-10-10T05:56:01Z", "status": "active"},
			"title":        "Lingvist Unlimited. 1-year subscription", "duration": "P1Y", "payment_provider": "apple-in-app",
			"active_until_ts": "2099-10-10T05:56:06.980051Z", "is_active": true, "product_name": "unlimited-12-months",
		}}

	case h == "accounts.agenda.com":
		obj["error"] = 0
		obj["universalPurchaseAvailable"] = true
		obj["informUserOfPendingBonus"] = true
		obj["licenseStatus"] = 1
		obj["isSubscribed"] = true
		obj["unlockExpiry"] = nnatFarFutureSec
		obj["isSubscribedMobile"] = true
		obj["licenseStatusMobile"] = 1
		obj["unlockExpiryMobile"] = nnatFarFutureSec

	case h == "service.ilovepdf.com":
		obj["limits"] = map[string]any{
			"merge":    map[string]any{"mb": 4000, "files": 500},
			"split":    map[string]any{"mb": 4000, "files": 1},
			"compress": map[string]any{"mb": 4000, "files": 10},
		}
		obj["premium"] = true
		obj["sus_rbt"] = true

	case h == "api.mondlylanguages.com":
		obj["purchased_products"] = []any{
			map[string]any{"is_from_current_platform": true, "id": "12month_all_4_trial", "role": "12month", "is_grace_period": false, "is_auto_renewing": true, "expiration_date": nnatFarFutureSec, "is_billing_retry_period": false, "is_initial_purchase": false, "is_in_free_trial_period": false, "is_upgraded": false},
			map[string]any{"is_from_current_platform": true, "id": "categ22", "role": "categ22", "is_grace_period": false, "is_auto_renewing": true, "expiration_date": nnatFarFutureSec, "is_billing_retry_period": false, "is_initial_purchase": false, "is_in_free_trial_period": false, "is_upgraded": false},
		}

	case h == "api.memrise.com":
		u := childObject(obj, "user")
		u["is_pro"] = true
		u["is_premium"] = true

	case h == "api.alohaprofile.com":
		p := childObject(obj, "profile")
		p["is_premium"] = true
		p["end_of_premium"] = nnatFarFutureSec
		p["_end_of_premium"] = "2099-12-31 23:59:59"

	case h == "pre.dailyyoga.com":
		r := childObject(obj, "result")
		r["memberType"] = 12
		r["StartTime"] = "2022-04-23 16:20:35"
		r["EndTime"] = "2099-12-31 23:59:59"
		r["isSuperVip"] = 3
		r["superStartTime"] = "2022-04-23 16:20:35"
		r["superEndTime"] = "2099-12-31 23:59:59"
		r["pro_center_data"] = map[string]any{
			"pro_type": 2, "pro_type_title": "Super VIP", "pro_end_date": "2099-12-31", "is_pro_center_red_dot": 0,
		}

	case h == "app-subscription-proxy.accuweather.com":
		obj["isValid"] = true
		obj["autoRenewalStatus"] = 1
		obj["productId"] = "com.accuweather.annual.subscription"
		obj["expiryDateEpoch"] = nnatFarFutureMs
		obj["expirationDate"] = "2099-12-31T23:59:59+00:00"
		obj["isTrial"] = false
		obj["isIntro"] = false
		obj["status"] = 0

	case h == "api-production.endel.io":
		obj["subscription"] = map[string]any{
			"promo_type": "DEFAULT", "period": "NOPERIOD", "store_trial": false,
			"time_left": nnatFarFutureSec, "price_id": "unknown", "valid_until": nnatFarFutureSec,
			"type": "ACTIVE", "trial_type": "CALENDAR_BASED", "cancel_at_period_end": false,
			"multiple_subscriptions": true, "store": "APP_STORE", "trial_canceled": false,
		}

	case h == "flomoapp.com":
		d := childObject(obj, "data")
		d["pro_expired_at"] = "2099-10-26 23:59:59"
		d["referee_pro_days"] = 9999

	case h == "backend.getdrafts.com":
		obj["active_expires_at"] = "2099-01-01T00:00:00Z"
		obj["is_subscription_active"] = true
		obj["active_subscription_type"] = "premium"
		obj["is_blocked"] = false

	case h == "api.gotokeep.com":
		obj["errorCode"] = 0
		d := childObject(obj, "data")
		d["hasPaid"] = true
		d["downLoadAll"] = true
		d["startEnable"] = true
		d["memberStatus"] = 1
		d["preview"] = true

	case h == "payments.invideo.io":
		obj["purchase_id"] = "480000515251249"
		obj["purchase_date"] = "2022-04-16T11:27:44Z"
		obj["next_renewal_date"] = "2099-04-19T11:27:43Z"
		obj["title"] = "FILMR PRO"
		obj["duration"] = "YEARLY"
		obj["plan"] = "FILMR_PRO"
		obj["includes_access_to"] = []string{"Filmr Pro"}
		obj["is_iap_linked"] = true
		obj["status"] = "ACTIVE"
		obj["is_free_user"] = false

	case h == "ars.alar.my":
		obj["subscription"] = []any{map[string]any{
			"originalTransactionID": "490001314520000", "productID": "droom.sleepIfUCanFree.premium.yearly01.4",
			"willAutoRenew": true, "isActive": true, "expiresDateMs": nnatFarFutureMs,
			"periodType": "NORMAL", "latestPurchaseDateMs": int64(1651590191000), "originalPurchaseDateMs": int64(1651590191000),
		}}

	case h == "notability.com":
		obj["data"] = map[string]any{
			"processAppleReceipt": map[string]any{
				"__typename": "SubscriptionResult",
				"error":      0,
				"subscription": map[string]any{
					"__typename":            "AppStoreSubscription",
					"status":                "active",
					"originalPurchaseDate":  "2021-11-09T03:14:18.000Z",
					"originalTransactionId": "710000869822929",
					"expirationDate":        "2099-12-31T03:14:17.000Z",
					"productId":             "com.gingerlabs.Notability.premium_subscription",
					"tier":                  "premium",
				},
			},
		}

	case h == "pro.smallpdf.com":
		obj["success"] = true
		d := childObject(obj, "data")
		d["email_verified"] = true
		d["app_metadata"] = map[string]any{
			"mobile_user": true, "is_in_free_trial_period": true,
			"expirationDate": "2099-04-16", "signedUp": true,
			"subscription_platform": "ios", "free_trial_user": true, "has_business_email": true,
		}

	case h == "billing.peakcloud.org":
		obj["response"] = map[string]any{
			"bbuid": "jwDeFNKzxk", "class": "UserModuleBillingResponse", "is_in_billing_retry": false,
			"modules": []any{map[string]any{
				"class": "BillingModuleResponse", "name": "com.brainbow.module.peak.PeakModule",
				"subscription": map[string]any{
					"status": 0, "endTime": int64(4070880000000), "startTime": int64(1672502400000), "pro": true,
					"source": map[string]any{"id": "com.brainbow.peak.arsub_1wtrial_12m3499", "provider": "itunes", "type": "trial"},
				},
			}},
		}
		obj["metaResponse"] = map[string]any{"code": 0}

	case h == "api.polaxiong.com":
		obj["isSubscribed"] = true
		obj["planId"] = "co.polarr.ppe.premium.studio.yearly"
		obj["subscriptionProduct"] = "yearly"
		obj["isTrial"] = false
		obj["app"] = "PPE"
		obj["isUnlimited"] = true
		obj["expiryDate"] = "2099-08-17T19:38:37.000Z"
		obj["planType"] = "yearly"
		obj["planTier"] = "studio"
		obj["subscriptionTier"] = "studio"
		obj["membershipExpiryDate"] = "2099-08-17T19:38:37.000Z"

	case h == "premium-api.myfitnesspal.com":
		obj["subscriptionEndDate"] = "2099-05-01T10:10:53.929Z"
		obj["subscriptionStartDate"] = "2022-05-01T10:10:53.929Z"
		obj["hasPremium"] = true

	case h == "apic.musixmatch.com":
		msg := childObject(obj, "message")
		bd := childObject(msg, "body")
		ac := childObject(bd, "app_config")
		ac["reference"] = "active"
		ac["trial"] = false
		ac["active_products"] = []any{map[string]any{
			"product_id":   "com.musixmatch.offers.removeads.autorenewable.oneyear",
			"start_date":   "2022-03-27T16:27:38.000Z",
			"end_date":     "2099-11-03T17:27:38.000Z",
			"credits":      10,
			"product_type": "subscription",
			"features":     map[string]any{"no_ads": 1, "clean_metadata": 1, "party_mode": 1, "lyrics_offline": 1},
		}}

	case h == "mid.zineapi.com":
		obj["success"] = true
		d := childObject(obj, "data")
		d["is_pro"] = true
		d["membership"] = map[string]any{
			"role_name": "pro", "begin_time": "2022-09-28T15:24:55.421Z",
			"end_time": "2099-10-01T15:24:51Z", "begin_time_ms": int64(1664378695421), "end_time_ms": int64(4094513091000),
		}

	case h == "apimboom2.globaldelight.net":
		bItem := map[string]any{
			"quantity": "1", "purchase_date_ms": "1555474256000",
			"expires_date": "2099-04-17 04:10:56 Etc/GMT", "is_trial_period": "false",
			"transaction_id": "470000445785125", "original_transaction_id": "470000445785125",
			"product_id": "com.globaldelight.iBoom.LifetimeDiscountPack", "expires_date_ms": "4080082256000",
		}
		obj["status"] = "0"
		obj["receipt-data"] = map[string]any{
			"status": 0, "environment": "Production",
			"receipt":             map[string]any{"receipt_type": "Production", "bundle_id": "com.globaldelight.iBoom", "in_app": []any{bItem}},
			"latest_receipt_info": []any{bItem},
		}

	case h == "api.craft.do":
		obj["subscription"] = map[string]any{
			"tier": "Pro", "subscriptionActive": true, "expirationDate": int64(4096161426000),
			"subscriptionType": "yearly", "rawSubscriptionType": "AppStore",
			"productId": "com.lukilabs.lukiapp.pro.sub.yearly",
		}

	case h == "api.sortedapp.com":
		obj["environment"] = "Production"
		obj["status"] = 0
		obj["isCustomer"] = true
		obj["isPro"] = true
		obj["flagged"] = false
		obj["isBundleEnabled"] = true

	case h == "dayone.app":
		if strings.Contains(lp, "/account-status") {
			obj["expirationDate"] = int64(4099766400000)
			obj["startDate"] = int64(1582805832000)
			obj["subscriptionPlan"] = "com.bloombuilt.dayoneios.subscription.premium.yearly_discounted_trial"
			obj["subscriptionName"] = "premium"
			obj["bundleReason"] = "purchase"
			obj["cancellationDate"] = 0
		} else {
			obj["reason"] = "purchase"
			obj["bundle"] = map[string]any{
				"bundleName": "premium",
				"features": []any{
					map[string]any{"name": "imagesPerEntry", "limit": 30, "canUpgrade": false},
					map[string]any{"name": "journalLimit", "limit": 100, "canUpgrade": false},
					map[string]any{"name": "audioPerEntry", "limit": 10, "canUpgrade": false},
					map[string]any{"name": "sync", "limit": nil, "canUpgrade": false},
					map[string]any{"name": "backup", "limit": nil, "canUpgrade": false},
				},
			}
		}

	default:
		return body, false
	}

	return mustMarshal(obj, body)
}

func nnatPathAllowed(h, lp string) bool {
	switch {
	case h == "vsco.co":
		return strings.Contains(lp, "/api/subscriptions/2.1/user-subscriptions")
	case h == "lapi.photomath.net":
		return strings.Contains(lp, "/v4/me")
	case h == "www.xmind.app" || h == "www.xmind.net" || h == "www.xmind.cn":
		return strings.Contains(lp, "/_res/devices")
	case h == "api.funimate.com" || h == "api.busuu.com":
		return strings.Contains(lp, "/users/me")
	case h == "api.duolingo.com" || h == "ios-api-cdn.duolingo.com":
		return strings.Contains(lp, "/users/")
	case h == "pool.elsanow.io" || h == "api.elsaspeak.com":
		return strings.Contains(lp, "/purchase") || strings.Contains(lp, "/entitlement")
	case h == "mobile-api.adguard.org":
		return strings.Contains(lp, "/ios_validate_receipt")
	case h == "subscription.grammarly.com" || strings.HasSuffix(h, ".grammarly.com"):
		return strings.Contains(lp, "/subscription") || strings.Contains(lp, "/oranonymous")
	case h == "api.mycake.me":
		return strings.Contains(lp, "/users/me")
	case h == "quizlet.com":
		return strings.Contains(lp, "/webapi/3.4/users/")
	case h == "app.algoriddim.com":
		return strings.Contains(lp, "/validate-receipt")
	case h == "api.prod.headspace.com":
		return strings.Contains(lp, "/user-subscriptions")
	case h == "buy.itunes.apple.com":
		return strings.Contains(lp, "/verifyreceipt")
	case h == "mb3admin.com":
		return strings.Contains(lp, "/validatedevice")
	case h == "api.rophim1.vip" || h == "rophimapi.net":
		return strings.Contains(lp, "/tcoin/me") || strings.Contains(lp, "/api/auth/session") || strings.Contains(lp, "/vip") || strings.Contains(lp, "/user")
	case h == "account.wps.com" || h == "account.wps.cn" || strings.HasSuffix(h, ".account.wps.com"):
		return strings.Contains(lp, "/api/users/") && strings.Contains(lp, "/overview")
	case h == "v1.darkroom.co":
		return strings.Contains(lp, "/v1/receipts/apple")
	case h == "com.zijayrate.analogcam":
		return strings.Contains(lp, "/vipforever10")
	case h == "server.yoyiapp.com":
		return strings.Contains(lp, "/fimo-user/user")
	case h == "api.calm.com":
		return strings.HasPrefix(lp, "/me") || strings.HasPrefix(lp, "/device") || strings.Contains(lp, "/ios/receipt")
	case strings.HasSuffix(h, ".oracle.bendingspoonsapps.com"):
		return strings.Contains(lp, "/users/") || strings.Contains(lp, "/purchases/verify")
	case h == "license.pdfexpert.com":
		return strings.Contains(lp, "/subscription")
	case h == "app.bilibili.com":
		return strings.Contains(lp, "/x/v2/account/myinfo") || strings.Contains(lp, "/x/v2/account/mine")
	case h == "api.flexibits.com":
		return strings.Contains(lp, "/v1/auth/device") || strings.Contains(lp, "/v1/account/details")
	case h == "payment-api.lingvist.com":
		return strings.Contains(lp, "/user/services")
	case h == "accounts.agenda.com":
		return strings.Contains(lp, "/license")
	case h == "service.ilovepdf.com":
		return strings.Contains(lp, "/v1/user")
	case h == "api.mondlylanguages.com":
		return strings.Contains(lp, "/user/sync")
	case h == "api.memrise.com":
		return strings.Contains(lp, "/v1.18")
	case h == "api.alohaprofile.com":
		return strings.Contains(lp, "/v1/profile_info")
	case h == "pre.dailyyoga.com":
		return strings.Contains(lp, "/getuserdetail")
	case h == "app-subscription-proxy.accuweather.com":
		return strings.Contains(lp, "/apple/validate")
	case h == "api-production.endel.io":
		return strings.Contains(lp, "/v4/call")
	case h == "flomoapp.com":
		return strings.Contains(lp, "/api/v1/user/me")
	case h == "backend.getdrafts.com":
		return strings.Contains(lp, "/verify_receipt")
	case h == "payments.invideo.io":
		return strings.Contains(lp, "/verify_purchase") || strings.Contains(lp, "/subscription")
	case h == "ars.alar.my":
		return strings.Contains(lp, "/api/v2/user/sync")
	case h == "notability.com":
		return strings.Contains(lp, "/subscriptions")
	case h == "pro.smallpdf.com":
		return strings.Contains(lp, "/pro/account")
	case h == "billing.peakcloud.org":
		return strings.Contains(lp, "/billing/2/user/me")
	case h == "api.polaxiong.com":
		return strings.Contains(lp, "/receipts/confirmation")
	case h == "premium-api.myfitnesspal.com":
		return strings.Contains(lp, "/v3/subscriptions/mfp")
	case h == "apic.musixmatch.com":
		return strings.Contains(lp, "/ws/1.1/config.get")
	case h == "mid.zineapi.com":
		return strings.Contains(lp, "/@varlens/api/user/info")
	case h == "apimboom2.globaldelight.net":
		return strings.Contains(lp, "/itunesreceipt_v2.php")
	case h == "api.craft.do":
		return strings.Contains(lp, "/auth/v2/profile")
	case h == "api.sortedapp.com":
		return strings.Contains(lp, "/receipts/verify")
	case h == "dayone.app":
		return strings.Contains(lp, "/api/v2/users/receipt") || strings.Contains(lp, "/api/v2/users/account-status")
	case h == "lcs-mobile-cops.adobe.io":
		return true
	case h == "api.gotokeep.com":
		return true
	case h == "api.picsart.cn" || h == "api.meiease.com" || h == "api.meiease.cn":
		return strings.Contains(lp, "/users/show/me.json") || strings.Contains(lp, "/storages") || strings.Contains(lp, "/purchases")
	}
	return false
}

func mustMarshal(v any, fallback []byte) ([]byte, bool) {
	b, err := json.Marshal(v)
	if err != nil {
		return fallback, false
	}
	return b, true
}

func patchQuizletUser(u map[string]any) {
	u["is_plus"] = true
	u["is_premium"] = true
	u["has_free_trial"] = false
	u["has_verified_email"] = true
	u["self_study_subscription_type"] = 2
	u["subscription_expiration_date"] = nnatFarFutureSec
	u["can_create_rich_text"] = true
	u["can_upload_custom_audio"] = true
	u["can_upload_custom_images"] = true
}

func rewriteElsa(data map[string]any, lp string) {
	const fixedExp = int64(4092599349)
	startAt := time.Now().Unix()
	ownerID := "1Aaa2Bbb3Ccc4Ddd5Eee6Fff7Ggg8Hhh"
	if t, ok := data["tier"].(map[string]any); ok && t != nil {
		if oid, ok := t["owner_id"].(string); ok && oid != "" {
			ownerID = oid
		}
	}
	if strings.Contains(lp, "purchase") {
		days := (fixedExp - startAt) / 86400
		data["subscriptions"] = []any{map[string]any{
			"expire_at": "20990909", "store": "ios", "subscription": "one_year_dc_premium_membership",
			"days_to_end": days, "created_at": "20240909090909",
		}}
		pids := []string{"273", "92", "323", "329", "330", "331", "263", "253", "260", "259", "251", "80", "334", "261", "328", "321", "326", "322", "319", "344"}
		otp := make([]any, 0, len(pids))
		for _, id := range pids {
			otp = append(otp, map[string]any{
				"created_at": "20240909090909", "expire_at": fixedExp, "content_object_id": id,
				"store": "default", "content_object_type": "topic",
			})
		}
		data["one_time_products"] = otp
	}
	if strings.Contains(lp, "entitlement") || data["entitlements"] != nil {
		ent := childObject(data, "entitlements")
		ent["memberships"] = []any{
			map[string]any{"credit_total": nil, "start_at": startAt, "expire_at": fixedExp, "code": "elsa_speak.membership.elsa_speak", "owner_type": "individual", "application": "elsa_speak", "owner_id": ownerID},
			map[string]any{"credit_total": nil, "start_at": startAt, "expire_at": fixedExp, "code": "speech_analyzer.membership.speech_analyzer", "owner_type": "individual", "application": "speech_analyzer", "owner_id": ownerID},
		}
		if feats, ok := ent["features"].([]any); ok {
			for _, f := range feats {
				if fm, ok := f.(map[string]any); ok && fm != nil {
					if _, has := fm["credit_total"]; has {
						fm["credit_total"] = 999
						fm["start_at"] = startAt
						fm["owner_id"] = ownerID
					}
				}
			}
		}
		topics := []string{
			"eiken", "english_for_ground_crew", "get_ready_for_ielts_by_harpercollins",
			"ielts_band_6", "ielts_band_7", "ielts_band_9", "oxford_advanced", "oxford_elementary",
			"oxford_intermediate", "oxford_pre_intermediate", "oxford_starter",
			"oxford_university_press_english_for_aviation_pilots_and_atc",
			"oxford_university_press_english_for_cabin_crew", "oxford_upper_intermediate",
			"pearson_pte_prep_b1", "pearson_pte_prep_b2", "speaking_for_ielts_by_harpercollins",
			"toefl_by_harpercollins", "toeic_by_harpercollins", "us_citizenship",
		}
		contents := make([]any, 0, len(topics))
		for _, tp := range topics {
			contents = append(contents, map[string]any{
				"expire_at": fixedExp, "owner_id": ownerID, "application": "elsa_speak",
				"owner_type": "individual", "start_at": startAt, "code": "elsa_speak.topic." + tp,
			})
		}
		ent["contents"] = contents
		data["tier"] = map[string]any{
			"code": "premium", "expire_at": fixedExp, "owner_id": ownerID, "owner_type": "individual", "start_at": startAt,
		}
		data["transactions"] = []any{map[string]any{
			"store": "ios", "order_id": "GPA.3381-5386-9184-26994", "interval": "subscription",
			"status": "granted", "created_at": startAt, "rf_id": "GPA.3381-5386-9184-26994",
			"duration": "one_year", "owner_type": "individual", "updated_at": startAt, "owner_id": ownerID, "catalog": "premium",
		}}
		data["tiers"] = []any{data["tier"]}
	}
}

func rewriteRophim(data map[string]any, lp string) {
	const expTS = int64(4087113600)
	const expISO = "2099-07-18T00:00:00.000Z"
	const coins = int64(999999999)
	if strings.Contains(lp, "/tcoin/me") {
		data["thungBalance"] = coins
		data["balance"] = coins
		data["coin_balance"] = coins
		data["total"] = coins
		return
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				walk(item)
			}
		case map[string]any:
			_, hasVIP := x["is_vip"]
			_, hasExp := x["vip_expires_at"]
			_, hasCoin := x["coin_balance"]
			_, hasThung := x["thungBalance"]
			if hasVIP || hasExp || hasCoin || hasThung {
				x["is_vip"] = true
				x["vip_expires_at"] = expTS
				x["coin_balance"] = coins
				x["thungBalance"] = coins
			}
			for _, key := range []string{"result", "user", "data"} {
				if sub, ok := x[key]; ok {
					walk(sub)
				}
			}
		}
	}
	walk(data)
	if strings.Contains(lp, "/api/auth/session") || strings.Contains(lp, "/user/") {
		u := childObject(data, "user")
		u["is_vip"] = true
		u["vip_expires_at"] = expTS
		u["thungBalance"] = coins
		u["coin_balance"] = coins
		u["role"] = "VIP"
		data["expires"] = expISO
		if d, ok := data["data"].(map[string]any); ok && d != nil {
			d["is_vip"] = true
			d["vip_expires_at"] = expTS
			d["role"] = "VIP"
		}
	} else if data["user"] == nil && data["data"] == nil && data["result"] == nil {
		data["is_vip"] = true
		data["vip_expires_at"] = expTS
		data["thungBalance"] = coins
		data["coin_balance"] = coins
	}
}

func applyDuolingoMaxUser(userdata map[string]any) {
	if userdata == nil {
		return
	}
	now := time.Now().Unix()
	userdata["subscriberLevel"] = "GOLD"
	userdata["hasPlus"] = true
	userdata["hasSuper"] = true
	userdata["hasPremium"] = true
	userdata["isSubscribed"] = true
	userdata["plus_membership"] = true
	userdata["gold_subscription"] = true
	userdata["adsEnabled"] = false

	tp := childObject(userdata, "trackingProperties")
	tp["has_item_immersive_subscription"] = true
	tp["has_item_premium_subscription"] = true
	tp["has_item_live_subscription"] = true
	tp["has_item_gold_subscription"] = true
	tp["has_item_max_subscription"] = true
	tp["has_plus"] = true
	tp["has_super"] = true
	tp["is_subscribed"] = true
	tp["gold_subscription"] = true
	userdata["trackingProperties"] = tp

	subInfo := map[string]any{
		"expectedExpiration": now + 31536000,
		"productId":          "com.duolingo.DuolingoMobile.subscription.Gold.TwelveMonth.24Q2Max.168",
		"renewer":            "APPLE",
		"vendor":             "STRIPE",
		"renewing":           true,
		"isFamilyPlan":       true,
		"tier":               "twelve_month",
		"type":               "gold",
	}
	goldItem := map[string]any{
		"id":               "gold_subscription",
		"itemName":         "gold_subscription",
		"purchaseDate":     now - 172800,
		"purchasePrice":    0,
		"subscriptionInfo": subInfo,
	}
	switch items := userdata["shopItems"].(type) {
	case map[string]any:
		items["gold_subscription"] = goldItem
		items["immersive_subscription"] = map[string]any{
			"itemName":         "immersive_subscription",
			"subscriptionInfo": subInfo,
		}
		userdata["shopItems"] = items
	case []any:
		replaced := false
		for i, raw := range items {
			if m, ok := raw.(map[string]any); ok && m != nil {
				idStr, _ := m["id"].(string)
				nameStr, _ := m["itemName"].(string)
				if idStr == "gold_subscription" || nameStr == "gold_subscription" {
					items[i] = goldItem
					replaced = true
					break
				}
			}
		}
		if !replaced {
			items = append(items, goldItem)
		}
		userdata["shopItems"] = items
	default:
		userdata["shopItems"] = []any{goldItem}
	}
}

func isDuolingoUserObj(m map[string]any) bool {
	if m == nil {
		return false
	}
	if _, ok := m["shopItems"]; ok {
		return true
	}
	if _, ok := m["subscriberLevel"]; ok {
		return true
	}
	if _, ok := m["gems"]; ok {
		return true
	}
	if m["id"] != nil && m["trackingProperties"] != nil {
		return true
	}
	return false
}

func rewriteDuolingoMax(obj map[string]any) {
	if resps, ok := obj["responses"].([]any); ok && len(resps) >= 1 {
		changed := false
		for i, item := range resps {
			r, ok := item.(map[string]any)
			if !ok {
				continue
			}
			switch b := r["body"].(type) {
			case string:
				var ud map[string]any
				if err := json.Unmarshal([]byte(b), &ud); err == nil && isDuolingoUserObj(ud) {
					applyDuolingoMaxUser(ud)
					if nb, err := json.Marshal(ud); err == nil {
						r["body"] = string(nb)
						resps[i] = r
						changed = true
					}
				}
			case map[string]any:
				if isDuolingoUserObj(b) {
					applyDuolingoMaxUser(b)
					r["body"] = b
					resps[i] = r
					changed = true
				}
			}
		}
		if changed {
			obj["responses"] = resps
		}
		return
	}
	if isDuolingoUserObj(obj) {
		applyDuolingoMaxUser(obj)
	}
}

var itunesBundleMap = map[string]string{
	"dazz":                          "com.haocai.dazzcam.forever",
	"com.haocai.dazzcam":            "com.haocai.dazzcam.forever",
	"dazz.camera":                   "com.haocai.dazzcam.forever",
	"com.haocai.dazz":               "com.haocai.dazzcam.forever",
	"proccd":                        "com.yengshine.proccd.yearly",
	"com.yengshine.proccd":          "com.yengshine.proccd.yearly",
	"com.yengshine.proccd.lifetime": "com.yengshine.proccd.yearly",
	"ee35":                          "com.eightivedesign.ee35.lifetime",
	"com.eightivedesign.ee35":       "com.eightivedesign.ee35.lifetime",
	"nomo":                          "com.farlens.nomo.pro",
	"com.farlens.nomo":              "com.farlens.nomo.pro",
	"nomo point":                    "com.farlens.point.pro",
	"com.farlens.point":             "com.farlens.point.pro",
	"kuni":                          "com.ginnypix.kunicam.forever",
	"com.ginnypix.kunicam":          "com.ginnypix.kunicam.forever",
	"1998cam":                       "com.canhtran.1998cam.yearly",
	"com.canhtran.1998cam":          "com.canhtran.1998cam.yearly",
	"loficam":                       "com.loficam.pro",
	"com.loficam":                   "com.loficam.pro",
	"bazaart":                       "Bazaart_Super_Three_Months_v4",
	"com.kinemaster.kios":           "com.kinemaster.sub.annual.ia2",
	"com.nexstreaming.app.kinemasterfree": "com.kinemaster.sub.annual.ia2",
	"kinemaster":                    "com.kinemaster.sub.annual.ia2",
	"com.alightcreative.motion":     "alightcreative.motion.1y_t60_1w",
	"alightcreative":                "alightcreative.motion.1y_t60_1w",
	"alightmotion":                  "alightcreative.motion.1y_t60_1w",
}

func rewriteITunesReceipt(obj map[string]any, ua string, body []byte) ([]byte, bool) {
	if obj == nil {
		return body, false
	}
	rcp, _ := obj["receipt"].(map[string]any)
	if rcp == nil {
		return body, false
	}
	bid, _ := rcp["bundle_id"].(string)
	if bid == "" {
		bid, _ = rcp["Bundle_Id"].(string)
	}
	lb := strings.ToLower(strings.TrimSpace(bid))
	lu := strings.ToLower(ua)
	prodID := ""
	for k, pid := range itunesBundleMap {
		if lb == k || strings.Contains(lb, k) || strings.Contains(lu, k) {
			prodID = pid
			break
		}
	}
	if prodID == "" {
		if lb != "" {
			prodID = lb + ".yearly"
		} else {
			return body, false
		}
	}
	txID := "490001234567890"
	entry := map[string]any{
		"quantity":                   "1",
		"product_id":                 prodID,
		"transaction_id":             txID,
		"original_transaction_id":    txID,
		"purchase_date":              "2024-01-01 00:00:00 Etc/GMT",
		"purchase_date_ms":           "1704067200000",
		"purchase_date_pst":          "2023-12-31 16:00:00 America/Los_Angeles",
		"original_purchase_date":     "2024-01-01 00:00:00 Etc/GMT",
		"original_purchase_date_ms":  "1704067200000",
		"original_purchase_date_pst": "2023-12-31 16:00:00 America/Los_Angeles",
		"expires_date":               "2099-12-31 23:59:59 Etc/GMT",
		"expires_date_ms":            "4102444799000",
		"expires_date_pst":           "2099-12-31 15:59:59 America/Los_Angeles",
		"web_order_line_item_id":     "490001234567891",
		"is_trial_period":            "false",
		"is_in_intro_offer_period":   "false",
		"in_app_ownership_type":      "PURCHASED",
	}
	rcp["in_app"] = []any{entry}
	obj["receipt"] = rcp
	obj["latest_receipt_info"] = []any{entry}
	obj["pending_renewal_info"] = []any{map[string]any{
		"product_id":              prodID,
		"original_transaction_id": txID,
		"auto_renew_product_id":   prodID,
		"auto_renew_status":       "1",
	}}
	obj["status"] = 0
	return mustMarshal(obj, body)
}
