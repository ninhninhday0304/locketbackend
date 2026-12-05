package handler

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const ghAssetPrefix = "https://raw.githubusercontent.com/ninhninhday0304/locketbackend/main/assets/"

var (
	assetOnce  sync.Once
	assetBase  string
	assetExist map[string]bool
)

func assetLocalBase() string {
	assetOnce.Do(func() {
		assetBase = strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
		assetExist = map[string]bool{}
		root := os.Getenv("ASSET_ROOT")
		if root == "" {
			root = "/app/assets"
		}
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err == nil && info != nil && !info.IsDir() {
				if rel, e := filepath.Rel(root, p); e == nil {
					assetExist[filepath.ToSlash(rel)] = true
				}
			}
			return nil
		})
	})
	return assetBase
}

func isAssetURLChar(c byte) bool {
	switch c {
	case '"', '\\', '\'', ' ', '\n', '\r', '\t', '?', '#', ',', ')', ']', '}':
		return false
	}
	return true
}

// LocalizeAssetURLs — thay URL asset GitHub đã chết bằng host riêng (nếu file có sẵn cục bộ).
func LocalizeAssetURLs(body []byte) []byte {
	if len(body) == 0 {
		return body
	}
	base := assetLocalBase()
	if base == "" {
		return body
	}
	s := string(body)
	if !strings.Contains(s, ghAssetPrefix) {
		return body
	}
	var b strings.Builder
	rest := s
	for {
		i := strings.Index(rest, ghAssetPrefix)
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		tail := rest[i+len(ghAssetPrefix):]
		end := 0
		for end < len(tail) && isAssetURLChar(tail[end]) {
			end++
		}
		name := tail[:end]
		if name != "" && assetExist[name] {
			b.WriteString(base + "/cdn/" + name)
		} else {
			b.WriteString(ghAssetPrefix + name)
		}
		rest = tail[end:]
	}
	return []byte(b.String())
}
