package main

import (
	"encoding/json"
	"errors"
	"strings"
)

const winkExpireMS int64 = 4070908800000 // 2099-01-01T00:00:00Z

// RewriteWinkResponse patches Wink VIP entitlement fields on vip_info endpoints.
func RewriteWinkResponse(path string, body []byte) []byte {
	p := strings.ToLower(path)
	if !strings.Contains(p, "vip_info") {
		return body
	}

	root, err := decodeJSONObject(body)
	if err != nil {
		return body
	}

	data := childJSONObject(root, "data")
	data["is_vip"] = true
	data["vip_type"] = 1
	data["sub_type"] = 1
	data["in_trial_period"] = false
	data["valid_time"] = winkExpireMS
	data["expire_date"] = winkExpireMS
	data["show_renew_tip"] = false
	root["data"] = data

	out, err := json.Marshal(root)
	if err != nil {
		return body
	}
	return out
}

func decodeJSONObject(body []byte) (map[string]any, error) {
	if len(body) == 0 {
		return nil, errors.New("empty body")
	}
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil || root == nil {
		return nil, errors.New("invalid json object")
	}
	return root, nil
}

func childJSONObject(parent map[string]any, key string) map[string]any {
	if parent == nil {
		return map[string]any{}
	}
	if cur, ok := parent[key].(map[string]any); ok && cur != nil {
		return cur
	}
	next := map[string]any{}
	parent[key] = next
	return next
}
