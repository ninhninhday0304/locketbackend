package handler

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// IsSpotifyHost checks whether host is a Spotify spclient edge host.
func IsSpotifyHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	return h == "spclient.wg.spotify.com" ||
		strings.HasSuffix(h, "-spclient.spotify.com") ||
		strings.HasSuffix(h, ".spclient.spotify.com")
}

// RewriteSpotifyRequest enforces iPad layout on artist/album views and VERY_HIGH audio bitrate on storage-resolve.
func RewriteSpotifyRequest(req *http.Request, body []byte) []byte {
	if req == nil || req.URL == nil {
		return body
	}
	p := strings.ToLower(req.URL.Path)

	if strings.Contains(p, "/artistview/v1/artist") || strings.Contains(p, "/album-entity-view/v2/album") {
		q := req.URL.Query()
		if strings.EqualFold(q.Get("platform"), "iphone") {
			q.Set("platform", "ipad")
			req.URL.RawQuery = q.Encode()
		}
	}

	if strings.Contains(p, "/storage-resolve/files/audio/interactive") || strings.Contains(p, "/playplay/v1/key") {
		q := req.URL.Query()
		if q.Has("quality") || q.Has("audio_quality") || q.Has("bitrate") {
			q.Set("quality", "VERY_HIGH")
			q.Set("audio_quality", "VERY_HIGH")
			q.Set("bitrate", "320000")
			req.URL.RawQuery = q.Encode()
		}
		if len(body) > 0 {
			body = forceVeryHighBitratePayload(body)
		}
	}

	// Strip conditional ETag on customize & remote-config so upstream returns fresh UCS payload.
	if strings.Contains(p, "/user-customization-service/") ||
		strings.Contains(p, "/bootstrap/v1/bootstrap") ||
		strings.Contains(p, "/remote-config-resolver/") ||
		strings.Contains(p, "/nebula/") {
		req.Header.Del("If-None-Match")
		req.Header.Del("If-Modified-Since")
	}
	return body
}

// IsSpotifyAdRejectEndpoint checks whether path is a Spotify ad/upsell endpoint to short-circuit cleanly.
func IsSpotifyAdRejectEndpoint(path string) bool {
	p := strings.ToLower(path)
	return strings.Contains(p, "/pendragon") ||
		strings.Contains(p, "/ads/") ||
		strings.Contains(p, "/ad-logic/") ||
		strings.Contains(p, "/ad-on-app-open") ||
		strings.Contains(p, "/premium-marketing/upselloffer")
}

// RewriteSpotifyResponse mutates Spotify Bootstrap/UCS protobuf responses, PAM badge strings,
// and /storage-resolve/ CDN audio resolution responses.
func RewriteSpotifyResponse(path string, body []byte) []byte {
	if len(body) == 0 {
		return body
	}
	p := strings.ToLower(path)

	switch {
	case strings.Contains(p, "/bootstrap/v1/bootstrap"):
		if patched, err := PatchSpotifyBootstrap(body); err == nil {
			return patched
		}
	case strings.Contains(p, "/user-customization-service/"):
		if patched, err := PatchSpotifyCustomize(body); err == nil {
			return patched
		}
	case strings.Contains(p, "/remote-config-resolver/") || strings.Contains(p, "/nebula/"):
		if patched, err := patchAccountAttributesResponse(body); err == nil {
			return patched
		}
		if patched, err := PatchSpotifyCustomize(body); err == nil {
			return patched
		}
	case strings.Contains(p, "pam-view-service"):
		return PatchSpotifyPam(body)
	case strings.Contains(p, "/storage-resolve/files/audio/interactive") || strings.Contains(p, "/playplay/v1/key"):
		return forceVeryHighBitratePayload(body)
	}
	return body
}

type spAttrVal struct {
	isBool  bool
	boolVal bool
	strVal  string
}

var spotifyPremiumAttrs = map[string]spAttrVal{
	"catalogue":                                  {strVal: "premium"},
	"type":                                       {strVal: "premium"},
	"player-license":                             {strVal: "premium"},
	"name":                                       {strVal: "Spotify Premium"},
	"financial-product":                          {strVal: "pr:premium,tc:0"},
	"audio-quality":                              {strVal: "1"},
	"smart-shuffle":                              {strVal: "AVAILABLE"},
	"shuffle-algorithm":                          {strVal: "RANDOM"},
	"offline-backup":                             {strVal: "UNRESTRICTED"},
	"streaming-rules":                            {strVal: ""},
	"jam-social-session":                         {strVal: "EXPANDED"},
	"mixing-tools":                               {strVal: "EDIT"},
	"payments-initial-campaign":                  {strVal: "prepaid"},
	"subscription-enddate":                       {strVal: "2099-01-01T00:00:00Z"},
	"product-expiry":                             {strVal: "2099-01-01T00:00:00Z"},
	"loudness-levels":                            {strVal: "1:-5.0,0.0,3.0:-2.0"},
	"nft-disabled":                               {strVal: "1"},
	"on-demand":                                  {isBool: true, boolVal: true},
	"shuffle":                                    {isBool: true, boolVal: false},
	"shuffle_restricted":                         {isBool: true, boolVal: false},
	"pick-and-shuffle":                           {isBool: true, boolVal: false},
	"ads":                                        {isBool: true, boolVal: false},
	"high-bitrate":                               {isBool: true, boolVal: true},
	"unrestricted":                               {isBool: true, boolVal: true},
	"offline":                                    {isBool: true, boolVal: true},
	"lyrics-offline":                             {isBool: true, boolVal: true},
	"mobile":                                     {isBool: true, boolVal: true},
	"libspotify":                                 {isBool: true, boolVal: true},
	"is-euterpe":                                 {isBool: true, boolVal: true},
	"is-thalia":                                  {isBool: true, boolVal: true},
	"is-pigeon":                                  {isBool: true, boolVal: true},
	"has-audiobooks-subscription":                {isBool: true, boolVal: true},
	"can_use_superbird":                          {isBool: true, boolVal: true},
	"social-session":                             {isBool: true, boolVal: true},
	"social-session-free-tier":                   {isBool: true, boolVal: false},
	"com.spotify.madprops.use.ucs.product.state": {isBool: true, boolVal: true},
	"com.spotify.madprops.delivered.by.ucs":      {isBool: true, boolVal: true},
}

// PatchSpotifyBootstrap mutates BootstrapResponse (field 2 ucsResponseV0 -> field 1 success ->
// field 1 customization -> field 1 success -> field 3 accountAttributesSuccess).
func PatchSpotifyBootstrap(data []byte) ([]byte, error) {
	return rewriteProtoField(data, 2, func(ucsV0 []byte) ([]byte, error) {
		return rewriteProtoField(ucsV0, 1, func(ucsSucc []byte) ([]byte, error) {
			return rewriteProtoField(ucsSucc, 1, PatchSpotifyCustomize)
		})
	})
}

// PatchSpotifyCustomize mutates UcsResponseWrapper (field 1 success -> field 3 accountAttributesSuccess).
func PatchSpotifyCustomize(data []byte) ([]byte, error) {
	return rewriteProtoField(data, 1, func(ucsResp []byte) ([]byte, error) {
		return rewriteProtoField(ucsResp, 3, patchAccountAttributesResponse)
	})
}

// patchAccountAttributesResponse mutates AccountAttributesResponse (repeated field 1 map<string, AccountAttribute>).
func patchAccountAttributesResponse(data []byte) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	seen := make(map[string]bool, len(spotifyPremiumAttrs))

	for _, f := range fields {
		if f.num == 1 && f.wireType == 2 {
			key, ok := extractMapEntryKey(f.rawVal)
			if ok {
				if override, exists := spotifyPremiumAttrs[key]; exists {
					seen[key] = true
					entry := encodeAccountAttributeMapEntry(key, override)
					writeProtoFieldBytes(&out, 1, 2, entry)
					continue
				}
			}
		}
		out.Write(f.rawFull)
	}

	// Upsert any premium attributes that were missing in upstream response.
	for key, val := range spotifyPremiumAttrs {
		if !seen[key] {
			entry := encodeAccountAttributeMapEntry(key, val)
			writeProtoFieldBytes(&out, 1, 2, entry)
		}
	}
	return out.Bytes(), nil
}

// PatchSpotifyPam rewrites length-delimited strings in PAM protobuf payloads safely.
func PatchSpotifyPam(data []byte) []byte {
	out, changed, err := rewriteStringsProto(data, 0)
	if err != nil || !changed {
		return data
	}
	return out
}

func rewriteStringsProto(data []byte, depth int) ([]byte, bool, error) {
	if depth > 6 {
		return data, false, nil
	}
	fields, err := parseProtoFields(data)
	if err != nil {
		return data, false, err
	}
	var out bytes.Buffer
	changed := false
	for _, f := range fields {
		if f.wireType != 2 {
			out.Write(f.rawFull)
			continue
		}
		val := f.rawVal
		if bytes.Equal(val, []byte("Spotify Free")) {
			val = []byte("Spotify Premium")
			changed = true
		} else if bytes.Equal(val, []byte("#B3B3B3")) {
			val = []byte("#1DB954")
			changed = true
		} else if len(val) > 2 && depth < 6 {
			if sub, subChanged, subErr := rewriteStringsProto(val, depth+1); subErr == nil && subChanged {
				val = sub
				changed = true
			}
		}
		writeProtoFieldBytes(&out, f.num, 2, val)
	}
	return out.Bytes(), changed, nil
}

func forceVeryHighBitratePayload(body []byte) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var root any
		if err := json.Unmarshal(body, &root); err == nil {
			mutateStorageResolveJSON(root)
			if b, err := json.Marshal(root); err == nil {
				return b
			}
		}
	}
	// Wire-safe ASCII token swap for non-JSON payloads with same-length or protobuf-level strings.
	s := string(body)
	if strings.Contains(s, "HIGH") || strings.Contains(s, "NORMAL") || strings.Contains(s, "LOW") {
		if fields, err := parseProtoFields(body); err == nil && len(fields) > 0 {
			if patched, changed := rewriteBitrateProto(fields); changed {
				return patched
			}
		}
	}
	return body
}

func mutateStorageResolveJSON(node any) {
	switch v := node.(type) {
	case map[string]any:
		for k, val := range v {
			kl := strings.ToLower(k)
			switch kl {
			case "audio_quality", "quality", "bitrate_level":
				v[k] = "VERY_HIGH"
			case "bitrate":
				v[k] = 320000
			case "format":
				if s, ok := val.(string); ok && strings.Contains(strings.ToUpper(s), "OGG") {
					v[k] = "OGG_VORBIS_320"
				}
			default:
				mutateStorageResolveJSON(val)
			}
		}
	case []any:
		for _, item := range v {
			mutateStorageResolveJSON(item)
		}
	}
}

func rewriteBitrateProto(fields []protoField) ([]byte, bool) {
	var out bytes.Buffer
	changed := false
	for _, f := range fields {
		if f.wireType == 2 {
			s := string(f.rawVal)
			switch s {
			case "NORMAL", "HIGH", "LOW":
				writeProtoFieldBytes(&out, f.num, 2, []byte("VERY_HIGH"))
				changed = true
				continue
			case "OGG_VORBIS_96", "OGG_VORBIS_160":
				writeProtoFieldBytes(&out, f.num, 2, []byte("OGG_VORBIS_320"))
				changed = true
				continue
			}
		}
		out.Write(f.rawFull)
	}
	return out.Bytes(), changed
}

// --- Pure Go stdlib Protobuf Wire Helpers ---

type protoField struct {
	num      uint64
	wireType uint64
	rawVal   []byte
	rawFull  []byte
}

func parseProtoFields(data []byte) ([]protoField, error) {
	var fields []protoField
	pos := 0
	for pos < len(data) {
		start := pos
		tag, n := binary.Uvarint(data[pos:])
		if n <= 0 {
			return nil, errors.New("invalid proto tag varint")
		}
		pos += n
		fieldNum := tag >> 3
		wireType := tag & 0x7
		if fieldNum == 0 {
			return nil, errors.New("invalid proto field number 0")
		}
		var rawVal []byte
		switch wireType {
		case 0: // Varint
			_, vn := binary.Uvarint(data[pos:])
			if vn <= 0 {
				return nil, errors.New("invalid proto varint")
			}
			rawVal = data[pos : pos+vn]
			pos += vn
		case 1: // 64-bit
			if pos+8 > len(data) {
				return nil, errors.New("truncated 64-bit field")
			}
			rawVal = data[pos : pos+8]
			pos += 8
		case 2: // Length-delimited
			l, ln := binary.Uvarint(data[pos:])
			if ln <= 0 {
				return nil, errors.New("invalid length-delimited size")
			}
			pos += ln
			if uint64(len(data)-pos) < l {
				return nil, errors.New("truncated length-delimited field")
			}
			rawVal = data[pos : pos+int(l)]
			pos += int(l)
		case 5: // 32-bit
			if pos+4 > len(data) {
				return nil, errors.New("truncated 32-bit field")
			}
			rawVal = data[pos : pos+4]
			pos += 4
		default:
			return nil, errors.New("unsupported wire type")
		}
		fields = append(fields, protoField{
			num:      fieldNum,
			wireType: wireType,
			rawVal:   rawVal,
			rawFull:  data[start:pos],
		})
	}
	return fields, nil
}

func rewriteProtoField(data []byte, targetField uint64, fn func([]byte) ([]byte, error)) ([]byte, error) {
	fields, err := parseProtoFields(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	found := false
	for _, f := range fields {
		if f.num == targetField && f.wireType == 2 {
			updated, err := fn(f.rawVal)
			if err != nil {
				return nil, err
			}
			writeProtoFieldBytes(&out, f.num, 2, updated)
			found = true
			continue
		}
		out.Write(f.rawFull)
	}
	if !found {
		return nil, errors.New("target proto field not present")
	}
	return out.Bytes(), nil
}

func extractMapEntryKey(entry []byte) (string, bool) {
	fields, err := parseProtoFields(entry)
	if err != nil {
		return "", false
	}
	for _, f := range fields {
		if f.num == 1 && f.wireType == 2 {
			return string(f.rawVal), true
		}
	}
	return "", false
}

func encodeAccountAttributeMapEntry(key string, val spAttrVal) []byte {
	var attrBuf bytes.Buffer
	if val.isBool {
		var b byte
		if val.boolVal {
			b = 1
		}
		writeProtoTag(&attrBuf, 2, 0)
		attrBuf.WriteByte(b)
	} else {
		writeProtoFieldBytes(&attrBuf, 4, 2, []byte(val.strVal))
	}

	var entryBuf bytes.Buffer
	writeProtoFieldBytes(&entryBuf, 1, 2, []byte(key))
	writeProtoFieldBytes(&entryBuf, 2, 2, attrBuf.Bytes())
	return entryBuf.Bytes()
}

func writeProtoTag(buf *bytes.Buffer, fieldNum, wireType uint64) {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], (fieldNum<<3)|wireType)
	buf.Write(tmp[:n])
}

func writeProtoFieldBytes(buf *bytes.Buffer, fieldNum, wireType uint64, val []byte) {
	writeProtoTag(buf, fieldNum, wireType)
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], uint64(len(val)))
	buf.Write(tmp[:n])
	buf.Write(val)
}
