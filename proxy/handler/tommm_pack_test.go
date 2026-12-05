package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTommmPackIntegration(t *testing.T) {
	raw := []byte(`{"entries":{"camera_filter_config":"{\"filterGroups\":[],\"remoteFilters\":[],\"pickerFilters\":[]}","overlay_dynamic_captions":"[\"music\",\"location\"]"}}`)
	out, err := InjectFirebaseForUser(raw, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("InjectFirebaseForUser error: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	entries, _ := parsed["entries"].(map[string]any)
	if entries == nil {
		t.Fatalf("missing entries")
	}
	if _, ok := entries["rollcall_share_templates"].(string); !ok {
		t.Fatalf("missing rollcall_share_templates")
	}
	if _, ok := entries["time_travel_rewind_v2_share_templates"].(string); !ok {
		t.Fatalf("missing time_travel_rewind_v2_share_templates")
	}
	oiStr, _ := entries["overlay_items"].(string)
	var oi []map[string]any
	if err := json.Unmarshal([]byte(oiStr), &oi); err != nil || len(oi) < 15 {
		t.Fatalf("expected >=15 merged overlay_items sections, got %d (err=%v)", len(oi), err)
	}
	cfgStr, _ := entries["camera_filter_config"].(string)
	if !strings.Contains(cfgStr, "group_hot_ai_3d") {
		t.Fatalf("camera_filter_config missing group_hot_ai_3d")
	}
	gf := BuildAppGetFiltersPayload([]byte(`{}`), DefaultLocketSettings().Global)
	if !strings.Contains(string(gf), "/cdn/tommm/") {
		t.Fatalf("getFilters missing localized /cdn/tommm/ URL")
	}
}
