package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// GoldExpiresDate la ngay het han "vinh vien" (nam 9999) cho entitlement.
const GoldExpiresDate = "9999-01-09T10:10:14Z"

// GoldPurchaseDate la ngay mua gia lap (fix de moi lan inject deu giong nhau).
const GoldPurchaseDate = "2024-01-01T00:00:00Z"

// GoldTransactionID la ma giao dich App Store chuan RevenueCat v5+ (NguyenNgocAnhTu parity).
const GoldTransactionID = "2000001108724193"

// GoldAttentionMessage la thong bao gan vao response RevenueCat.
const GoldAttentionMessage = "B1sTeam Activated (Gold Lifetime)!"

// GoldProductIDs la danh sach product id Locket dang kiem tra.
var GoldProductIDs = []string{
	"locket_1600_1y",
	"locket_199_1m",
	"locket_3600_1y",
	"locket.premium.yearly",
	"com.locket02.premium.yearly",
	"locket_gold_lifetime",
	"locket_gold_yearly",
	"locket_gold_monthly",
	"com.locket.Locket.CustomFilters",
	"com.locket.Locket.AILooks",
	"com.locket.Locket.FilterPack_10Photos_400",
	"com.locket.Locket.FilterPack_20Photos_500",
	"com.locket.Locket.FilterPack_10Photo",
	"com.locket.Locket.FilterPack_20Photo",
}

// GoldEntitlementKeys la danh sach entitlement key can mo khoa (Gold + AI/Filters/Holidays/Rollcall).
var GoldEntitlementKeys = []string{
	"Gold",
	"gold",
	"pro",
	"premium",
	"locket_gold",
	"all_access",
	"custom_filters",
	"custom_filter",
	"allows_custom_filters",
	"create_look",
	"create_looks",
	"ai_looks",
	"ai_look",
	"ai_filters",
	"ai_filter",
	"looks",
	"look",
	"makeover",
	"appearance",
	"custom_appearance",
	"generative_filters",
	"generative_ai",
	"ai",
	"gen_ai",
	"ai_generation",
	"prompts",
	"prompt_filters",
	"avatar_generation",
	"ai_credits",
	"credits",
	"camera_filters",
	"camera_filter_custom",
	"camera_custom_filters",
	"custom_camera_filters",
	"custom_filter_pack",
	"filter_generation",
	"effect_pack_10",
	"effect_pack_20",
	"filter_pack_10",
	"filter_pack_20",
	"filters",
	"filter_pack",
	"effects",
	"holiday_effects",
	"holiday_filters",
	"holiday_moments",
	"view_holiday_moments",
	"seasonal_effects",
	"seasonal_frames",
	"custom_frames",
	"frames",
	"widget_frames",
	"view_all_history",
	"view_history",
	"past_moments",
	"camera_filter_holidays",
	"yearbook",
	"recap",
	"calendar_rewind",
	"streak_freeze",
	"ghost_mode",
	"stealth_views",
	"music_preview",
	"dazz_cam",
}

// InjectRevenueCat them entitlement Gold vĩnh viễn vao response RevenueCat.
//
// Ham phai IDEMPOTENT: inject 2 lan cho cung 1 input se cho ra 2 output giống
// hệt nhau (dung de proxy chay nhiều lớp hoặc app retry).
func InjectRevenueCat(body []byte) ([]byte, error) {
	root, err := decodeObject(body)
	if err != nil {
		return nil, err
	}

	subscriber := childObject(root, "subscriber")
	subscriptions := childObject(subscriber, "subscriptions")
	entitlements := childObject(subscriber, "entitlements")

	for _, productID := range GoldProductIDs {
		subscriptions[productID] = goldSubscription(productID)
	}
	for _, key := range GoldEntitlementKeys {
		entitlements[key] = goldEntitlement(key)
	}
	// Non_subscriptions — lịch sử mua vĩnh viễn (Locket kiểm tra thêm key này)
	nonSubscriptions := childObject(subscriber, "non_subscriptions")
	for _, productID := range GoldProductIDs {
		nonSubscriptions[productID] = []map[string]any{
			{
				"id":                     GoldTransactionID,
				"purchase_date":          GoldPurchaseDate,
				"original_purchase_date": GoldPurchaseDate,
				"expires_date":           GoldExpiresDate,
				"ownership_type":         "PURCHASED",
				"store":                  "app_store",
				"store_transaction_id":   GoldTransactionID,
				"is_sandbox":             false,
			},
		}
	}

	// Preserve upstream request_date/request_date_ms if present; otherwise anchor deterministically once.
	reqDateISO, _ := root["request_date"].(string)
	if reqDateISO == "" {
		reqDateISO, _ = subscriber["request_date"].(string)
	}
	var reqDateMS int64
	switch v := root["request_date_ms"].(type) {
	case float64:
		reqDateMS = int64(v)
	case int64:
		reqDateMS = v
	}
	if reqDateISO == "" || reqDateMS == 0 {
		now := time.Now().UTC().Truncate(time.Second)
		if reqDateISO == "" {
			reqDateISO = now.Format("2006-01-02T15:04:05Z")
		}
		if reqDateMS == 0 {
			reqDateMS = now.UnixNano() / int64(time.Millisecond)
		}
	}

	// Preserve caller's original_app_user_id for RC SDK v5+ validation; fall back cleanly if empty.
	if origUID, _ := subscriber["original_app_user_id"].(string); origUID == "" {
		subscriber["original_app_user_id"] = "b1steam-gold"
	}
	subscriber["management_url"] = nil
	if firstSeen, _ := subscriber["first_seen"].(string); firstSeen == "" {
		subscriber["first_seen"] = GoldPurchaseDate
	}
	if origPurchase, _ := subscriber["original_purchase_date"].(string); origPurchase == "" {
		subscriber["original_purchase_date"] = GoldPurchaseDate
	}
	subscriber["original_application_version"] = "1600"
	subscriber["original_platform"] = "ios"
	subscriber["request_date"] = reqDateISO
	subscriber["request_date_ms"] = reqDateMS

	// Subscriber attributes: Huy hieu Gold / Verified trên profile (NguyenNgocAnhTu parity)
	attrs := childObject(subscriber, "subscriber_attributes")
	sinceVal := GoldPurchaseDate
	if fs, _ := subscriber["first_seen"].(string); fs != "" {
		sinceVal = fs
	}
	attrUpdates := map[string]string{
		"locket_gold_badge":        "true",
		"locket_gold_badge_small":  "true",
		"locket_gold_badge_text":   "LOCKET GOLD",
		"locket_gold_since":        sinceVal,
		"locket_verified":          "true",
		"verified":                 "true",
		"badge":                    "verified",
		"subscription_entitlement": "locket_gold",
		"is_gold":                  "true",
	}
	for k, val := range attrUpdates {
		attrs[k] = map[string]any{
			"value":         val,
			"updated_at_ms": reqDateMS,
		}
	}

	subscriber["subscriber_attributes"] = attrs
	subscriber["subscriptions"] = subscriptions
	subscriber["entitlements"] = entitlements
	subscriber["non_subscriptions"] = nonSubscriptions
	root["subscriber"] = subscriber
	root["request_date"] = reqDateISO
	root["request_date_ms"] = reqDateMS
	root["Attention"] = GoldAttentionMessage
	root["attention_banner"] = map[string]any{
		"type":        "info",
		"title":       "B1sTeam — LocketGold",
		"body":        "Chúc mừng! Bạn đã nâng cấp Locket Gold vĩnh viễn — B1sTeam.",
		"icon":        goldIconURL(),
		"dismissible": false,
		"show_once":   false,
		"version":     "4.0.0",
	}

	return json.Marshal(root)
}

// goldIconURL tra ve icon banner Gold: uu tien asset cuc bo, fallback ve GitHub.
func goldIconURL() string {
	if b := assetLocalBase(); b != "" {
		return b + "/cdn/locket_gold.jpg"
	}
	return ghAssetPrefix + "locket_gold.jpg"
}

// SyntheticETag returns a deterministic weak ETag for spoofed RevenueCat responses
// so the iOS app caches the Gold entitlement state without excessive re-validation.
func SyntheticETag(body []byte) string {
	sum := sha256.Sum256(body)
	return `W/"rc-gold-` + hex.EncodeToString(sum[:8]) + `"`
}

// goldSubscription tao object subscription cho 1 product id.
func goldSubscription(productID string) map[string]any {
	return map[string]any{
		"auto_resume_date":           nil,
		"billing_issues_detected_at": nil,
		"display_name":               productID,
		"expires_date":               GoldExpiresDate,
		"grace_period_expires_date":  nil,
		"is_sandbox":                 false,
		"management_url":             "https://apps.apple.com/account/subscriptions",
		"original_purchase_date":     GoldPurchaseDate,
		"ownership_type":             "PURCHASED",
		"period_type":                "normal",
		"price": map[string]any{
			"amount":   399000,
			"currency": "VND",
		},
		"purchase_date":           GoldPurchaseDate,
		"refunded_at":             nil,
		"store":                   "app_store",
		"store_transaction_id":    GoldTransactionID,
		"unsubscribe_detected_at": nil,
	}
}

// goldEntitlement tao object entitlement cho 1 entitlement key.
func goldEntitlement(key string) map[string]any {
	products := make([]string, 0, len(GoldProductIDs))
	products = append(products, GoldProductIDs...)

	return map[string]any{
		"entitlement_id":            key,
		"expires_date":              GoldExpiresDate,
		"grace_period_expires_date": nil,
		"is_sandbox":                false,
		"original_purchase_date":    GoldPurchaseDate,
		"ownership_type":            "PURCHASED",
		"period_type":               "normal",
		"product_identifier":        GoldProductIDs[0],
		"product_plan_identifier":   GoldProductIDs[0],
		"product_identifiers":       products,
		"purchase_date":             GoldPurchaseDate,
		"store":                     "app_store",
		"store_transaction_id":      GoldTransactionID,
	}
}

// decodeObject parse JSON object (tra loi neu body khong phai object hop le).
func decodeObject(body []byte) (map[string]any, error) {
	if len(body) == 0 {
		return map[string]any{}, nil
	}
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	if root == nil {
		root = map[string]any{}
	}
	return root, nil
}

// childObject lay (hoac tao) object con tu mot map.
func childObject(parent map[string]any, key string) map[string]any {
	if parent == nil {
		return map[string]any{}
	}
	if existing, ok := parent[key].(map[string]any); ok && existing != nil {
		return existing
	}
	child := map[string]any{}
	parent[key] = child
	return child
}
