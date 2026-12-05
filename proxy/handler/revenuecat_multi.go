package handler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed rc_app_mapping.json
var rcAppMappingJSON []byte

var (
	rcMapOnce sync.Once
	rcAppMap  map[string][2]string
	rcAppKeys []string
)

func loadRCAppMap() {
	rcMapOnce.Do(func() {
		rcAppMap = map[string][2]string{}
		var raw map[string][]string
		if err := json.Unmarshal(rcAppMappingJSON, &raw); err != nil {
			return
		}
		rcAppKeys = make([]string, 0, len(raw))
		for k, v := range raw {
			if len(v) >= 2 {
				rcAppMap[k] = [2]string{v[0], v[1]}
				rcAppKeys = append(rcAppKeys, k)
			}
		}
		sort.Slice(rcAppKeys, func(i, j int) bool {
			if len(rcAppKeys[i]) != len(rcAppKeys[j]) {
				return len(rcAppKeys[i]) > len(rcAppKeys[j])
			}
			return rcAppKeys[i] < rcAppKeys[j]
		})
	})
}

var genericRCEntitlementKeys = []string{
	"pro", "premium", "plus", "vip", "Gold", "gold", "Pro", "Premium", "VIP", "all_access",
}

func isLocketRCRequest(ua, bundleID, reqURL string) bool {
	lu := strings.ToLower(ua)
	lb := strings.ToLower(bundleID)
	lurl := strings.ToLower(reqURL)
	if strings.Contains(lu, "locket") || strings.Contains(lb, "locket") || strings.Contains(lurl, "locket") {
		return true
	}
	// Legacy internal/test calls without headers default to Locket Gold injection.
	if strings.TrimSpace(ua) == "" && strings.TrimSpace(bundleID) == "" {
		return true
	}
	return false
}

// InjectRevenueCatForRequest injects Locket Gold when the caller is Locket (or unlabelled),
// or unlocks 130+ mapped RevenueCat apps (and falls back cleanly on unknown RC apps).
func InjectRevenueCatForRequest(body []byte, ua, bundleID, reqURL string) ([]byte, error) {
	if isLocketRCRequest(ua, bundleID, reqURL) {
		return InjectRevenueCat(body)
	}

	root, err := decodeObject(body)
	if err != nil {
		return nil, err
	}

	subscriber, hasSub := root["subscriber"].(map[string]any)
	if !hasSub || subscriber == nil {
		// Not a standard CustomerInfo payload; leave untouched unless empty.
		if len(root) == 0 {
			return body, nil
		}
		return body, nil
	}

	loadRCAppMap()
	uaDecoded := ua
	if dec, e := url.QueryUnescape(ua); e == nil && dec != "" {
		uaDecoded = dec
	}

	matchedKey := ""
	for _, k := range rcAppKeys {
		if strings.Contains(uaDecoded, k) || strings.Contains(ua, k) || strings.Contains(bundleID, k) {
			matchedKey = k
			break
		}
	}

	prodKey := "rc_generic_premium_yearly"
	entKeys := genericRCEntitlementKeys
	if matchedKey != "" {
		pair := rcAppMap[matchedKey]
		if pair[1] != "" {
			prodKey = pair[1]
		}
		if pair[0] != "" {
			entKeys = []string{pair[0]}
		}
	}

	sum := sha256.Sum256([]byte(prodKey))
	txNum := 210000000000000 + (binary.BigEndian.Uint64(sum[:8]) % 90000000000)
	txID := strconv.FormatUint(txNum, 10)

	now := time.Now().UTC()
	nowISO := now.Format("2006-01-02T15:04:05Z")
	nowMS := now.UnixNano() / int64(time.Millisecond)

	if v, ok := subscriber["first_seen"].(string); !ok || v == "" {
		subscriber["first_seen"] = GoldPurchaseDate
	}
	if v, ok := subscriber["original_app_user_id"].(string); !ok || v == "" {
		subscriber["original_app_user_id"] = "$RCAnonymousID:b1s" + txID[:8]
	}
	if v, ok := subscriber["management_url"].(string); !ok || v == "" {
		subscriber["management_url"] = "https://apps.apple.com/account/subscriptions"
	}
	subscriber["request_date"] = nowISO
	subscriber["request_date_ms"] = nowMS

	subscriptions := childObject(subscriber, "subscriptions")
	entitlements := childObject(subscriber, "entitlements")
	if _, ok := subscriber["non_subscriptions"]; !ok {
		subscriber["non_subscriptions"] = map[string]any{}
	}
	if _, ok := subscriber["subscriber_attributes"]; !ok {
		subscriber["subscriber_attributes"] = map[string]any{}
	}

	subTemplate := func(pid string) map[string]any {
		return map[string]any{
			"auto_resume_date":           nil,
			"billing_issues_detected_at": nil,
			"expires_date":               GoldExpiresDate,
			"grace_period_expires_date":  nil,
			"is_sandbox":                 false,
			"original_purchase_date":     GoldPurchaseDate,
			"ownership_type":             "PURCHASED",
			"period_type":                "normal",
			"purchase_date":              GoldPurchaseDate,
			"refunded_at":                nil,
			"store":                      "app_store",
			"store_transaction_id":       txID,
			"unsubscribe_detected_at":    nil,
			"product_identifier":         pid,
			"product_plan_identifier":    pid,
		}
	}

	subscriptions[prodKey] = subTemplate(prodKey)

	// If unknown app, extend any entitlements upstream already declared too.
	if matchedKey == "" {
		for ek, rawEnt := range entitlements {
			if em, ok := rawEnt.(map[string]any); ok && em != nil {
				epid, _ := em["product_identifier"].(string)
				if epid == "" {
					epid = prodKey
				}
				em["expires_date"] = GoldExpiresDate
				em["purchase_date"] = GoldPurchaseDate
				em["original_purchase_date"] = GoldPurchaseDate
				em["grace_period_expires_date"] = nil
				em["store"] = "app_store"
				em["store_transaction_id"] = txID
				em["product_identifier"] = epid
				em["product_plan_identifier"] = epid
				subscriptions[epid] = subTemplate(epid)
			}
			_ = ek
		}
	}

	for _, ek := range entKeys {
		entitlements[ek] = map[string]any{
			"expires_date":              GoldExpiresDate,
			"grace_period_expires_date": nil,
			"product_identifier":        prodKey,
			"product_plan_identifier":   prodKey,
			"purchase_date":             GoldPurchaseDate,
			"original_purchase_date":    GoldPurchaseDate,
			"ownership_type":            "PURCHASED",
			"store":                     "app_store",
			"store_transaction_id":      txID,
		}
	}

	subscriber["subscriptions"] = subscriptions
	subscriber["entitlements"] = entitlements
	root["subscriber"] = subscriber
	root["request_date"] = nowISO
	root["request_date_ms"] = nowMS
	root["Attention"] = "B1sTeam Multi-App VIP Activated!"

	return json.Marshal(root)
}
