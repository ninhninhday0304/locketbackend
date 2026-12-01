package handler

import (
	"bytes"
	"encoding/json"
	"strings"
)

// IsYouTubeHost checks whether host is a YouTube InnerTube API host.
func IsYouTubeHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	return h == "youtubei.googleapis.com" || h == "www.youtube.com" || h == "s.youtube.com"
}

// IsYouTubeAdEndpoint checks whether the path is a YouTube telemetry/ad endpoint that can return 200 empty.
func IsYouTubeAdEndpoint(path string) bool {
	p := strings.ToLower(path)
	return strings.Contains(p, "/api/stats/ads") ||
		strings.Contains(p, "/pagead") ||
		strings.Contains(p, "/ptracking") ||
		strings.Contains(p, "/api/stats/qoe") && strings.Contains(p, "adcontext")
}

// IsYouTubeMutateEndpoint checks whether path is a YouTube API endpoint to strip ads & enable background/PiP.
func IsYouTubeMutateEndpoint(path string) bool {
	p := strings.ToLower(path)
	return strings.Contains(p, "/youtubei/v1/player") ||
		strings.Contains(p, "/youtubei/v1/next") ||
		strings.Contains(p, "/youtubei/v1/browse") ||
		strings.Contains(p, "/youtubei/v1/search") ||
		strings.Contains(p, "/youtubei/v1/get_watch") ||
		strings.Contains(p, "/youtubei/v1/reel/reel_watch_sequence")
}

var youtubeStripKeys = map[string]bool{
	"adPlacements":                          true,
	"playerAds":                             true,
	"adSlots":                               true,
	"adBreakHeartbeatParams":                true,
	"adInfoRenderer":                        true,
	"playerLegacyDesktopWatchAdsRenderer":   true,
	"promotedSparklesWebRenderer":           true,
	"adSlotRenderer":                        true,
	"instreamAdPlayerOverlayRenderer":       true,
	"actionCompanionAdRenderer":             true,
	"linearAdSequenceRenderer":              true,
}

// RewriteYouTubeResponse strips ad branches recursively and unlocks Background Play + PiP.
// Supports both JSON responses and binary InnerTube Protobuf Player responses.
func RewriteYouTubeResponse(path string, body []byte) []byte {
	if len(body) == 0 {
		return body
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var root any
		if err := json.Unmarshal(body, &root); err == nil {
			stripYouTubeAdsRecursive(root)
			if strings.Contains(strings.ToLower(path), "/player") || strings.Contains(strings.ToLower(path), "/get_watch") {
				enableYouTubeBackgroundAndPiP(root)
			}
			if encoded, err := json.Marshal(root); err == nil {
				return encoded
			}
		}
		return body
	}

	// Protobuf InnerTube fallback (e.g. iOS client sending alt=proto)
	if strings.Contains(strings.ToLower(path), "/player") {
		if stripped, err := stripYouTubePlayerProto(body); err == nil {
			return stripped
		}
	}
	return body
}

func stripYouTubeAdsRecursive(node any) {
	switch v := node.(type) {
	case map[string]any:
		for k := range v {
			if youtubeStripKeys[k] {
				delete(v, k)
			}
		}
		for _, child := range v {
			stripYouTubeAdsRecursive(child)
		}
	case []any:
		for _, item := range v {
			stripYouTubeAdsRecursive(item)
		}
	}
}

func enableYouTubeBackgroundAndPiP(node any) {
	root, ok := node.(map[string]any)
	if !ok || root == nil {
		return
	}

	ps := childObject(root, "playabilityStatus")
	bg := childObject(ps, "backgroundability")
	bgr := childObject(bg, "backgroundableRenderer")
	bgr["backgroundable"] = true
	bg["backgroundableRenderer"] = bgr
	ps["backgroundability"] = bg

	mp := childObject(ps, "miniplayer")
	mpr := childObject(mp, "miniplayerRenderer")
	mpr["playbackMode"] = "PLAYBACK_MODE_ALLOW"
	mp["miniplayerRenderer"] = mpr
	ps["miniplayer"] = mp

	root["playabilityStatus"] = ps

	// If /get_watch wraps playerResponse, recurse into it too.
	if pr, ok := root["playerResponse"].(map[string]any); ok {
		enableYouTubeBackgroundAndPiP(pr)
	}
	if arr, ok := root["responses"].([]any); ok {
		for _, item := range arr {
			enableYouTubeBackgroundAndPiP(item)
		}
	}
}

// stripYouTubePlayerProto removes top-level Player.adPlacements (field 7) and Player.adSlots (field 68).
func stripYouTubePlayerProto(data []byte) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, f := range fields {
		if f.num == 7 || f.num == 68 {
			continue
		}
		out.Write(f.rawFull)
	}
	return out.Bytes(), nil
}
