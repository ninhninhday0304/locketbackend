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
		(strings.Contains(p, "/api/stats/qoe") && strings.Contains(p, "adcontext")) || strings.Contains(p, "&oad") || strings.Contains(p, "?oad")
}

// IsYouTubeMutateEndpoint checks whether path is a YouTube API endpoint to strip ads & enable background/PiP.
func IsYouTubeMutateEndpoint(path string) bool {
	p := strings.ToLower(path)
	return strings.Contains(p, "/youtubei/v1/player") ||
		strings.Contains(p, "/youtubei/v1/next") ||
		strings.Contains(p, "/youtubei/v1/browse") ||
		strings.Contains(p, "/youtubei/v1/search") ||
		strings.Contains(p, "/youtubei/v1/get_watch") ||
		strings.Contains(p, "/youtubei/v1/guide") ||
		strings.Contains(p, "/youtubei/v1/account/get_setting") ||
		strings.Contains(p, "/youtubei/v1/reel/reel_watch_sequence")
}

var youtubeStripKeys = map[string]bool{
	"adPlacements":                        true,
	"playerAds":                           true,
	"adSlots":                             true,
	"adBreakHeartbeatParams":              true,
	"adInfoRenderer":                      true,
	"playerLegacyDesktopWatchAdsRenderer": true,
	"promotedSparklesWebRenderer":         true,
	"promotedSparklesTextRenderer":        true,
	"compactPromotedItemRenderer":         true,
	"promotedVideoRenderer":               true,
	"adSlotRenderer":                      true,
	"clientSideAdSlotRenderer":            true,
	"instreamAdPlayerOverlayRenderer":     true,
	"actionCompanionAdRenderer":           true,
	"linearAdSequenceRenderer":            true,
	"displayAdRenderer":                   true,
	"searchPyvRenderer":                   true,
	"brandVideoShelfRenderer":             true,
	"videoMastheadAdV3Renderer":           true,
	"inFeedAdLayoutRenderer":              true,
	"adBreakServiceRenderer":              true,
	"adsEngagementPanelContentRenderer":   true,
	"adThumbnailOverlayViewModel":         true,
	"adSlotAndLayoutMetadata":             true,
	"playerAdParams":                      true,
	"adDurationRemaining":                 true,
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
	lp := strings.ToLower(path)
	switch {
	case strings.Contains(lp, "/player"):
		if patched, err := patchYouTubePlayerProto(body); err == nil {
			return patched
		}
	case strings.Contains(lp, "/get_watch"):
		if patched, err := patchYouTubeWatchProto(body); err == nil {
			return patched
		}
	case strings.Contains(lp, "/account/get_setting"):
		if patched, err := patchYouTubeSettingProto(body); err == nil {
			return patched
		}
	case strings.Contains(lp, "/browse") || strings.Contains(lp, "/next") || strings.Contains(lp, "/search"):
		if stripped, changed := stripYouTubeFeedAdProto(body, 0, 0); changed {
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

// patchYouTubePlayerProto removes Player.adPlacements (7) & Player.adSlots (68)
// and enables backgroundPlayerRender (11->64657230) & pictureInPictureRender (21->151635310).
func patchYouTubePlayerProto(data []byte) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, f := range fields {
		if f.num == 7 || f.num == 68 {
			continue
		}
		if f.num == 2 && f.wireType == 2 {
			if patchedPS, err := patchPlayabilityStatusProto(f.rawVal); err == nil {
				writeProtoFieldBytes(&out, 2, 2, patchedPS)
				continue
			}
		}
		out.Write(f.rawFull)
	}
	return out.Bytes(), nil
}

func patchPlayabilityStatusProto(data []byte) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, f := range fields {
		if f.num == 11 || f.num == 21 {
			continue
		}
		out.Write(f.rawFull)
	}
	var bgAbility bytes.Buffer
	writeProtoTag(&bgAbility, 1, 0)
	bgAbility.WriteByte(1)
	var bgSupported bytes.Buffer
	writeProtoFieldBytes(&bgSupported, 64657230, 2, bgAbility.Bytes())
	writeProtoFieldBytes(&out, 11, 2, bgSupported.Bytes())

	var pipAbility bytes.Buffer
	writeProtoTag(&pipAbility, 1, 0)
	pipAbility.WriteByte(1)
	writeProtoTag(&pipAbility, 8, 0)
	pipAbility.WriteByte(1)
	var pipSupported bytes.Buffer
	writeProtoFieldBytes(&pipSupported, 151635310, 2, pipAbility.Bytes())
	writeProtoFieldBytes(&out, 21, 2, pipSupported.Bytes())
	return out.Bytes(), nil
}

func patchYouTubeWatchProto(data []byte) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, f := range fields {
		if f.num == 1 && f.wireType == 2 {
			if cf, err := parseProtoFields(f.rawVal); err == nil {
				var contentBuf bytes.Buffer
				for _, sub := range cf {
					if sub.num == 2 && sub.wireType == 2 {
						if p, err := patchYouTubePlayerProto(sub.rawVal); err == nil {
							writeProtoFieldBytes(&contentBuf, 2, 2, p)
							continue
						}
					}
					if sub.num == 3 && sub.wireType == 2 {
						if n, changed := stripYouTubeFeedAdProto(sub.rawVal, 3, 0); changed {
							writeProtoFieldBytes(&contentBuf, 3, 2, n)
							continue
						}
					}
					contentBuf.Write(sub.rawFull)
				}
				writeProtoFieldBytes(&out, 1, 2, contentBuf.Bytes())
				continue
			}
		}
		out.Write(f.rawFull)
	}
	return out.Bytes(), nil
}

func patchYouTubeSettingProto(data []byte) ([]byte, error) {
	if _, err := parseProtoFields(data); err != nil {
		return nil, err
	}
	var bgSetting bytes.Buffer
	for _, fnum := range []uint64{2, 3, 9, 10} {
		writeProtoTag(&bgSetting, fnum, 0)
		bgSetting.WriteByte(1)
	}
	var item bytes.Buffer
	writeProtoFieldBytes(&item, 88478200, 2, bgSetting.Bytes())

	var out bytes.Buffer
	out.Write(data)
	writeProtoFieldBytes(&out, 6, 2, item.Bytes())
	return out.Bytes(), nil
}

var ytProtoAdMarkers = [][]byte{
	[]byte("inline_injection_entrypoint_layout.eml"),
	[]byte("feed_ad"),
	[]byte("ad_slot"),
	[]byte("adPlacementRenderer"),
	[]byte("in_feed_ad"),
	[]byte("product_carousel"),
}

func isYouTubeProtoAdChunk(raw []byte) bool {
	for _, marker := range ytProtoAdMarkers {
		if bytes.Contains(raw, marker) {
			return true
		}
	}
	return false
}

func stripYouTubeFeedAdProto(data []byte, parentNum uint64, depth int) ([]byte, bool) {
	if depth > 10 || len(data) < 2 {
		return data, false
	}
	fields, err := parseProtoFields(data)
	if err != nil {
		return data, false
	}
	var out bytes.Buffer
	changed := false
	for _, f := range fields {
		if f.wireType == 2 {
			// Only drop richItemContents (field 1) directly inside ItemSectionRenderer (50195462) or ReelShelfRenderer (51431404)
			if f.num == 1 && (parentNum == 50195462 || parentNum == 51431404) && isYouTubeProtoAdChunk(f.rawVal) {
				changed = true
				continue
			}
			if len(f.rawVal) > 4 {
				if sub, subChanged := stripYouTubeFeedAdProto(f.rawVal, f.num, depth+1); subChanged {
					writeProtoFieldBytes(&out, f.num, 2, sub)
					changed = true
					continue
				}
			}
		}
		out.Write(f.rawFull)
	}
	if !changed {
		return data, false
	}
	return out.Bytes(), true
}
