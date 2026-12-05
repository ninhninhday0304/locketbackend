package handler

import (
	"encoding/json"
	"strings"
	"sync"
)

var overlayURLOnce sync.Once
var overlayURLByID map[string]string

func loadOverlayIndex() {
	overlayURLOnce.Do(func() {
		overlayURLByID = map[string]string{}
		indexFilter := func(id, url string) {
			key := strings.ToLower(strings.TrimSpace(id))
			if key == "" || url == "" || overlayURLByID[key] != "" {
				return
			}
			overlayURLByID[key] = url
		}
		var d struct {
			RemoteFilters []map[string]any `json:"remoteFilters"`
		}
		if err := json.Unmarshal([]byte(cameraFilterConfigJSON), &d); err == nil {
			for _, f := range d.RemoteFilters {
				id, _ := f["id"].(string)
				if id == "" {
					id, _ = f["uid"].(string)
				}
				url := ""
				for _, k := range []string{"overlayImageUrl", "overlayImageURL", "imageUrl", "iconUrl"} {
					if s, ok := f[k].(string); ok && s != "" {
						url = s
						break
					}
				}
				if url == "" {
					if ic, ok := f["icon"].(map[string]any); ok {
						if s, ok := ic["remoteImage"].(string); ok && s != "" {
							url = s
						} else if s, ok := ic["url"].(string); ok && s != "" {
							url = s
						}
					}
				}
				indexFilter(id, url)
			}
		}
		if pack, ok := resolveTommmFilterPack(); ok {
			for _, f := range pack.RemoteFilters {
				id, _ := f["id"].(string)
				url, _ := f["overlayImageUrl"].(string)
				if url == "" {
					url, _ = f["imageUrl"].(string)
				}
				indexFilter(id, url)
			}
		}
		var ptb map[string]ptbRawFrame
		if err := json.Unmarshal(ptbFramesJSON, &ptb); err == nil {
			for id, item := range ptb {
				indexFilter(id, item.URL)
			}
		}
	})
}

// ResolveOverlayFrameURL trả về URL ảnh khung cho filter id trong RC
// (overlayImageUrl || overlayImageURL || imageUrl || iconUrl || icon.remoteImage).
func ResolveOverlayFrameURL(fid string) string {
	fid = strings.ToLower(strings.TrimSpace(fid))
	if fid == "" {
		return ""
	}
	loadOverlayIndex()
	return overlayURLByID[fid]
}

// OverlayFilterCount — số khung đã được đăng ký trong RC (dùng cho diagnostics/tests).
func OverlayFilterCount() int {
	loadOverlayIndex()
	return len(overlayURLByID)
}
