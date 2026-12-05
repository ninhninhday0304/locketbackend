package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

//go:embed tuy_chinh.html
var tuyChinhHTML string

func (s *proxyServer) customAssetsRoot() string {
	return filepath.Join(filepath.Dir(s.cfg.SettingsFile), "custom_assets")
}

func (s *proxyServer) registerCustomizerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/tuy-chinh", s.handleTuyChinhPage)
	mux.HandleFunc("/tuy-chinh/", s.handleTuyChinhPage)
	mux.HandleFunc("/filter-ai", s.handleRouteTabPage("filter-ai", "Filter AI & Dazz Cam (550+ Mẫu) — Locket Gold"))
	mux.HandleFunc("/filter-ai/", s.handleRouteTabPage("filter-ai", "Filter AI & Dazz Cam (550+ Mẫu) — Locket Gold"))
	mux.HandleFunc("/install-guide", s.handleRouteTabPage("install", "Hướng Dẫn Cài Đặt DNS Locket Gold (4 Bước Safari)"))
	mux.HandleFunc("/install-guide/", s.handleRouteTabPage("install", "Hướng Dẫn Cài Đặt DNS Locket Gold (4 Bước Safari)"))
	mux.HandleFunc("/cai-lai-dns", s.handleRouteTabPage("install", "Cài Lại Hồ Sơ DNS Locket Gold"))
	mux.HandleFunc("/cai-lai-dns/", s.handleRouteTabPage("install", "Cài Lại Hồ Sơ DNS Locket Gold"))
	mux.HandleFunc("/gioi-thieu", s.handleRouteTabPage("install", "Giới Thiệu Hệ Thống Locket Gold"))
	mux.HandleFunc("/g/", s.handleShortLink)

	mux.HandleFunc("/api/customizer/profile", s.handleCustomizerProfile)
	mux.HandleFunc("/api/customizer/check-link", s.handleCustomizerCheckLink)
	mux.HandleFunc("/api/customizer/save", s.handleCustomizerSave)
	mux.HandleFunc("/api/customizer/upload-asset", s.handleCustomizerUpload)
	mux.HandleFunc("/api/customizer/catalog", s.handleCustomizerCatalog)
	mux.HandleFunc("/custom-assets/", s.handleServeCustomAsset)

	// ZicBoard User Control & Personal Studio Bridge (server-to-server, X-Admin-Key required)
	mux.HandleFunc("/admin/api/zic-user/sync", s.withAdminAuth(s.handleAdminZicUserSync))
	mux.HandleFunc("/admin/api/zic-user/state", s.withAdminAuth(s.handleAdminZicUserState))
	mux.HandleFunc("/admin/api/zic-user/control", s.withAdminAuth(s.handleAdminZicUserControl))
}

func (s *proxyServer) renderTuyChinhWithInit(w http.ResponseWriter, initialTab, initialUser, pageTitle string) {
	out := tuyChinhHTML
	if initialTab != "" || initialUser != "" {
		cfg, _ := json.Marshal(map[string]string{
			"tab":  initialTab,
			"user": initialUser,
		})
		inject := fmt.Sprintf(`<script>window.__LOCKET_ROUTE_INIT=%s;</script></head>`, string(cfg))
		out = strings.Replace(out, "</head>", inject, 1)
	}
	if pageTitle != "" {
		if start := strings.Index(out, "<title>"); start >= 0 {
			if end := strings.Index(out[start:], "</title>"); end > 0 {
				out = out[:start] + "<title>" + pageTitle + "</title>" + out[start+end+len("</title>"):]
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(out))
}

func (s *proxyServer) handleRouteTabPage(tab, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawU := strings.TrimSpace(r.URL.Query().Get("u"))
		s.renderTuyChinhWithInit(w, tab, rawU, title)
	}
}

func (s *proxyServer) handleShortLink(w http.ResponseWriter, r *http.Request) {
	slug := strings.Trim(strings.TrimPrefix(r.URL.Path, "/g/"), "/")
	if idx := strings.Index(slug, "/"); idx >= 0 {
		slug = slug[:idx]
	}
	if slug == "" {
		http.Redirect(w, r, "/tuy-chinh", http.StatusFound)
		return
	}
	if strings.HasSuffix(strings.ToLower(slug), ".mobileconfig") || r.URL.Query().Get("dl") == "1" {
		uname := strings.TrimSuffix(slug, ".mobileconfig")
		target := "/LocketGold-VPS.mobileconfig?u=" + url.QueryEscape(uname)
		if m := strings.TrimSpace(r.URL.Query().Get("mode")); m != "" {
			target += "&mode=" + url.QueryEscape(m)
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	s.renderTuyChinhWithInit(w, "install", slug, "Locket Gold — @"+handler.NormalizeLocketUsername(slug))
}

func (s *proxyServer) resolveAndBindProfile(r *http.Request, rawU string, forceLookup bool) (handler.UserCustomProfile, bool, bool) {
	uname := handler.NormalizeLocketUsername(rawU)
	if uname == "" {
		return handler.UserCustomProfile{}, false, false
	}
	p, ok := s.profiles.GetOrCreate(uname)
	if !ok {
		return handler.UserCustomProfile{}, false, false
	}
	publicFound := p.UID != "" || p.AvatarURL != ""
	if forceLookup || !publicFound {
		_, uid, dn, av, found := handler.LookupPublicLocketProfile(r.Context(), rawU)
		if found {
			publicFound = true
			if updated, uok := s.profiles.UpdateResolvedIdentity(uname, uid, dn, av); uok {
				p = updated
			}
		}
	}
	return p, true, publicFound
}

func (s *proxyServer) customizerProfileResponse(r *http.Request, p handler.UserCustomProfile, publicFound bool) map[string]any {
	base := publicPortalBase(r)
	return map[string]any{
		"ok":                 true,
		"public_found":       publicFound,
		"zic_locked":         p.OwnerZicUserID != "",
		"paused":             p.Paused,
		"profile":            p,
		"doh_url":            strings.TrimRight(s.cfg.DoHURL, "/") + "/" + p.DoHToken,
		"mobileconfig_url":   fmt.Sprintf("%s/LocketGold-VPS.mobileconfig?u=%s&mode=%s", base, url.QueryEscape(p.Username), url.QueryEscape(nonEmptyOr(p.DNSMode, "full"))),
		"mobileconfig_clean": fmt.Sprintf("%s/LocketGold-VPS.mobileconfig?u=%s&mode=clean", base, url.QueryEscape(p.Username)),
		"short_link":         fmt.Sprintf("%s/g/%s", base, url.PathEscape(p.Username)),
	}
}

func (s *proxyServer) handleCustomizerCheckLink(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rawU := strings.TrimSpace(r.URL.Query().Get("u"))
	if rawU == "" {
		rawU = strings.TrimSpace(r.URL.Query().Get("link"))
	}
	if rawU == "" && r.Method == http.MethodPost {
		var body struct {
			Link     string `json:"link"`
			Username string `json:"username"`
			U        string `json:"u"`
		}
		if raw, err := io.ReadAll(io.LimitReader(r.Body, 16*1024)); err == nil {
			_ = json.Unmarshal(raw, &body)
		}
		rawU = nonEmptyOr(body.Link, nonEmptyOr(body.Username, body.U))
	}
	p, ok, publicFound := s.resolveAndBindProfile(r, rawU, true)
	if !ok {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "vui lòng dán link https://locket.cam/ten_cua_ban hoặc nhập username hợp lệ",
		})
		return
	}
	writeJSON(w, s.customizerProfileResponse(r, p, publicFound))
}

func (s *proxyServer) handleCustomizerProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	rawU := strings.TrimSpace(r.URL.Query().Get("u"))
	if rawU == "" {
		rawU = strings.TrimSpace(r.URL.Query().Get("username"))
	}
	forceRefresh := r.URL.Query().Get("refresh") == "1"
	p, ok, publicFound := s.resolveAndBindProfile(r, rawU, forceRefresh)
	if !ok {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "vui lòng nhập username hoặc link https://locket.cam/username hợp lệ"})
		return
	}
	writeJSON(w, s.customizerProfileResponse(r, p, publicFound))
}

func (s *proxyServer) handleCustomizerSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read failed"})
		return
	}
	var in handler.UserCustomProfile
	if err := json.Unmarshal(raw, &in); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if existing, has := s.profiles.Lookup(in.Username); has && existing.OwnerZicUserID != "" {
		editTok := strings.TrimSpace(r.Header.Get("X-Edit-Token"))
		if editTok == "" {
			var tokProbe struct {
				EditToken string `json:"edit_token"`
			}
			_ = json.Unmarshal(raw, &tokProbe)
			editTok = strings.TrimSpace(tokProbe.EditToken)
		}
		if editTok == "" || subtle.ConstantTimeCompare([]byte(strings.ToLower(editTok)), []byte(strings.ToLower(existing.DoHToken))) != 1 {
			writeJSONStatus(w, http.StatusForbidden, map[string]any{
				"ok":     false,
				"locked": true,
				"error":  "Tài khoản Locket này thuộc sở hữu ZicBoard — vui lòng đăng nhập tại /panel hoặc /locket-portal để tùy chỉnh cá nhân.",
			})
			return
		}
	}
	saved, err := s.profiles.Save(in)
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, s.customizerProfileResponse(r, saved, saved.UID != "" || saved.AvatarURL != ""))
}

func detectAssetKindExt(filename, metaMime string, data []byte) (ext string, isVideo bool) {
	lfn := strings.ToLower(strings.TrimSpace(filename))
	lm := strings.ToLower(strings.TrimSpace(metaMime))
	if len(data) >= 6 && (bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))) {
		return ".gif", false
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}) {
		return ".png", false
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return ".webp", false
	}
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return ".jpg", false
	}
	if (len(data) >= 12 && string(data[4:8]) == "ftyp") || strings.Contains(lm, "video/mp4") || strings.Contains(lm, "video/quicktime") ||
		strings.Contains(lm, "video/webm") || strings.HasSuffix(lfn, ".mp4") || strings.HasSuffix(lfn, ".mov") || strings.HasSuffix(lfn, ".webm") {
		if strings.HasSuffix(lfn, ".mov") || strings.Contains(lm, "quicktime") {
			return ".mov", true
		}
		if strings.HasSuffix(lfn, ".webm") || strings.Contains(lm, "webm") {
			return ".webm", true
		}
		return ".mp4", true
	}
	if strings.Contains(lm, "image/gif") || strings.HasSuffix(lfn, ".gif") {
		return ".gif", false
	}
	if strings.Contains(lm, "image/webp") || strings.HasSuffix(lfn, ".webp") {
		return ".webp", false
	}
	if strings.Contains(lm, "image/jpeg") || strings.HasSuffix(lfn, ".jpg") || strings.HasSuffix(lfn, ".jpeg") {
		return ".jpg", false
	}
	return ".png", false
}

const (
	// Target 4.5:1 pill banner (matches ~3.2:1..6:1 Locket pills without squishing or heavy vertical crop).
	captionPillGIFWidth  = 360
	captionPillGIFHeight = 80
	captionPillRatioMin  = 2.8
	captionPillRatioMax  = 7.0
)

func gifScreenSize(data []byte) (int, int, bool) {
	if len(data) < 10 {
		return 0, 0, false
	}
	hdr := string(data[:6])
	if hdr != "GIF87a" && hdr != "GIF89a" {
		return 0, 0, false
	}
	w := int(binary.LittleEndian.Uint16(data[6:8]))
	h := int(binary.LittleEndian.Uint16(data[8:10]))
	if w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func needsPillAspectCrop(w, h int) bool {
	// Skip degenerate 1x1 test images and assets already matching wide pill tolerances.
	if w <= 16 || h <= 16 {
		return false
	}
	r := float64(w) / float64(h)
	return r < captionPillRatioMin || r > captionPillRatioMax
}

// transcodeToPillGIF scales (aspect-fill) and center-crops video/GIF media to 360x80 (4.5:1)
// so animated caption backgrounds cover Locket pill dimensions cleanly.
func transcodeToPillGIF(mediaBytes []byte, srcExt string) ([]byte, error) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("máy chủ chưa bật bộ chuyển video ffmpeg; hãy chọn file .GIF (<=8MB)")
	}
	if srcExt == "" {
		srcExt = ".mp4"
	}
	inFile, err := os.CreateTemp("", "cap_in_*"+srcExt)
	if err != nil {
		return nil, err
	}
	inPath := inFile.Name()
	_, _ = inFile.Write(mediaBytes)
	_ = inFile.Close()
	defer os.Remove(inPath)

	outPath := inPath + ".gif"
	defer os.Remove(outPath)

	vf := fmt.Sprintf(
		"fps=12,scale=%d:%d:force_original_aspect_ratio=increase:flags=lanczos,crop=%d:%d,setsar=1,split[s0][s1];[s0]palettegen=max_colors=128:reserve_transparent=on[p];[s1][p]paletteuse=dither=bayer",
		captionPillGIFWidth, captionPillGIFHeight, captionPillGIFWidth, captionPillGIFHeight,
	)
	cmd := exec.Command(ffmpegPath,
		"-y", "-v", "error", "-i", inPath,
		"-t", "6",
		"-vf", vf,
		"-loop", "0",
		outPath,
	)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if runErr := cmd.Run(); runErr != nil {
		msg := strings.TrimSpace(errBuf.String())
		if msg == "" {
			msg = runErr.Error()
		}
		return nil, fmt.Errorf("không chuyển đổi được media sang GIF: %s", msg)
	}
	gifBytes, err := os.ReadFile(outPath)
	if err != nil || len(gifBytes) < 32 {
		return nil, fmt.Errorf("file GIF đầu ra không hợp lệ")
	}
	if len(gifBytes) > 8<<20 {
		return nil, fmt.Errorf("GIF sau chuyển đổi vượt quá 8MB — hãy chọn clip ngắn hơn (<=6 giây)")
	}
	return gifBytes, nil
}

func (s *proxyServer) handleCustomizerUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 18<<20)
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))

	var rawUser, kind, metaMime, origName string
	var data []byte
	var convertedVideo bool

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "file quá lớn (GIF <=8MB, MP4 <=15MB, PNG <=5MB)"})
			return
		}
		rawUser = r.FormValue("username")
		kind = r.FormValue("kind")
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "thiếu trường file"})
			return
		}
		defer file.Close()
		data, err = io.ReadAll(io.LimitReader(file, (15<<20)+1))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "đọc file thất bại"})
			return
		}
		if hdr != nil {
			origName = hdr.Filename
			metaMime = hdr.Header.Get("Content-Type")
		}
	} else {
		raw, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "dữ liệu quá lớn"})
			return
		}
		var req struct {
			Username string `json:"username"`
			Kind     string `json:"kind"` // widget | photobooth | anim
			DataURL  string `json:"data_url"`
		}
		if err := json.Unmarshal(raw, &req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		rawUser = req.Username
		kind = req.Kind
		b64 := strings.TrimSpace(req.DataURL)
		if strings.HasPrefix(b64, "data:") {
			if comma := strings.Index(b64, ","); comma > 0 {
				metaMime = strings.ToLower(b64[:comma])
				b64 = b64[comma+1:]
			}
		}
		data, err = base64.StdEncoding.DecodeString(b64)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "base64 không hợp lệ"})
			return
		}
	}

	uname := handler.NormalizeLocketUsername(rawUser)
	if uname == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "cần nhập username Locket trước"})
		return
	}
	if existing, has := s.profiles.Lookup(uname); has && existing.OwnerZicUserID != "" {
		editTok := strings.TrimSpace(r.Header.Get("X-Edit-Token"))
		if editTok == "" {
			editTok = strings.TrimSpace(r.URL.Query().Get("edit_token"))
		}
		if editTok == "" || subtle.ConstantTimeCompare([]byte(strings.ToLower(editTok)), []byte(strings.ToLower(existing.DoHToken))) != 1 {
			writeJSONStatus(w, http.StatusForbidden, map[string]any{
				"ok":     false,
				"locked": true,
				"error":  "Tài khoản Locket này đã khóa theo user ZicBoard — hãy upload từ Studio trong /locket-portal/.",
			})
			return
		}
	}

	ext, isVideo := detectAssetKindExt(origName, metaMime, data)
	normKind := strings.ToLower(strings.TrimSpace(kind))
	if isVideo {
		if normKind != "anim" {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "khung viền chỉ nhận PNG / WebP / JPG"})
			return
		}
		if len(data) < 32 || len(data) > 15<<20 {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "video MP4 phải <= 15MB"})
			return
		}
		gifBytes, convErr := transcodeToPillGIF(data, ext)
		if convErr != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": convErr.Error()})
			return
		}
		data = gifBytes
		ext = ".gif"
		convertedVideo = true
	} else if ext == ".gif" {
		if len(data) < 32 || len(data) > 8<<20 {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "file GIF phải <= 8MB"})
			return
		}
		if normKind == "anim" {
			if gw, gh, ok := gifScreenSize(data); ok && needsPillAspectCrop(gw, gh) {
				if cropped, convErr := transcodeToPillGIF(data, ".gif"); convErr == nil {
					data = cropped
				}
			}
		}
	} else {
		if len(data) < 32 || len(data) > 5<<20 {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "ảnh không hợp lệ hoặc > 5MB"})
			return
		}
	}

	sum := sha1.Sum(data)
	kindPrefix := "asset_"
	switch normKind {
	case "widget":
		kindPrefix = "widget_"
	case "photobooth":
		kindPrefix = "pb_"
	case "anim":
		kindPrefix = "anim_"
	}
	fname := kindPrefix + hex.EncodeToString(sum[:8]) + ext
	dir := filepath.Join(s.customAssetsRoot(), uname)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "mkdir failed"})
		return
	}
	if err := os.WriteFile(filepath.Join(dir, fname), data, 0o644); err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "write failed"})
		return
	}
	base := publicPortalBase(r)
	writeJSON(w, map[string]any{
		"ok":                   true,
		"url":                  fmt.Sprintf("%s/custom-assets/%s/%s", base, uname, fname),
		"converted_from_video": convertedVideo,
		"bytes":                len(data),
	})
}

func (s *proxyServer) handleServeCustomAsset(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/custom-assets/")
	rel = strings.TrimSpace(rel)
	parts := strings.Split(rel, "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	uname := handler.NormalizeLocketUsername(parts[0])
	fname := filepath.Base(parts[1])
	if uname == "" || fname == "" || fname == "." || strings.Contains(fname, "..") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(s.customAssetsRoot(), uname, fname)
	data, err := os.ReadFile(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := "image/png"
	switch strings.ToLower(filepath.Ext(fname)) {
	case ".gif":
		ct = "image/gif"
	case ".jpg", ".jpeg":
		ct = "image/jpeg"
	case ".webp":
		ct = "image/webp"
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func customizerAnimPresets() []map[string]string {
	return []map[string]string{
		{"id": "snow_blue", "emoji": "❄️", "label": "Trời trở lạnh rồi đó nha", "url": "/cdn/tommm/captions_anim/snow_blue.gif"},
		{"id": "snow_purple", "emoji": "❄️", "label": "Tuyết đêm cực quang", "url": "/cdn/tommm/captions_anim/snow_purple.gif"},
		{"id": "sakura_fall", "emoji": "🌸", "label": "Dịu dàng như hoa anh đào", "url": "/cdn/tommm/captions_anim/sakura_fall.gif"},
		{"id": "music_spotify_eq", "emoji": "🎵", "label": "Vibe hôm nay là đây", "url": "/cdn/tommm/captions_anim/music_spotify_eq.gif"},
		{"id": "music_lofi_violet", "emoji": "🎧", "label": "Chill lofi đêm muộn", "url": "/cdn/tommm/captions_anim/music_lofi_violet.gif"},
		{"id": "music_apple_pink", "emoji": "🎶", "label": "Giai điệu ngọt ngào", "url": "/cdn/tommm/captions_anim/music_apple_pink.gif"},
		{"id": "music_vinyl_gold", "emoji": "📀", "label": "Đĩa than Gold xoay", "url": "/cdn/tommm/captions_anim/music_vinyl_gold.gif"},
		{"id": "music_vinyl_rose", "emoji": "💿", "label": "Đĩa than hồng Pastel", "url": "/cdn/tommm/captions_anim/music_vinyl_rose.gif"},
		{"id": "vinyl_disc_icon", "emoji": "🎹", "label": "Đĩa xoay chill cuối ngày", "url": "/cdn/tommm/captions_anim/vinyl_disc_icon.gif"},
		{"id": "fireworks_night", "emoji": "🎆", "label": "Bùng cháy hết mình đi", "url": "/cdn/tommm/captions_anim/fireworks_night.gif"},
		{"id": "heart_pink", "emoji": "💗", "label": "Tim này gửi cậu nè", "url": "/cdn/tommm/captions_anim/heart_pink.gif"},
		{"id": "sparkle_red", "emoji": "✨", "label": "Lấp lánh dưới trời sao", "url": "/cdn/tommm/captions_anim/sparkle_red.gif"},
		{"id": "gold_shimmer", "emoji": "👑", "label": "Hào quang Gold VIP", "url": "/cdn/tommm/captions_anim/gold_shimmer.gif"},
		{"id": "neon_cyber", "emoji": "⚡", "label": "Cyber Neon đêm khuya", "url": "/cdn/tommm/captions_anim/neon_cyber.gif"},
	}
}

func customizerAppLogos() []map[string]string {
	return []map[string]string{
		{"id": "app_icon", "name": "Mặc định", "bg": "linear-gradient(135deg,#FFB800,#F59E0B)", "heart": "#7C4A00"},
		{"id": "black_on_gold", "name": "Black on Gold", "bg": "linear-gradient(135deg,#FCD34D,#D97706)", "heart": "#111827"},
		{"id": "flat_blue", "name": "Flat Blue", "bg": "#7DD3FC", "heart": "#FFFFFF", "outline": "#0F172A"},
		{"id": "flat_pink", "name": "Flat Pink", "bg": "#F472B6", "heart": "#FFFFFF", "outline": "#0F172A"},
		{"id": "flat_purple", "name": "Flat Purple", "bg": "#A78BFA", "heart": "#FFFFFF", "outline": "#0F172A"},
		{"id": "flat_yellow", "name": "Flat Yellow", "bg": "#FDE047", "heart": "#FFFFFF", "outline": "#0F172A"},
		{"id": "flowers_autumn", "name": "Flowers Autumn", "bg": "linear-gradient(135deg,#FB7185,#EA580C)", "heart": "#7F1D1D", "pattern": "🌸"},
		{"id": "flowers_beige", "name": "Flowers Beige", "bg": "linear-gradient(135deg,#FDE68A,#E7D3B5)", "heart": "#92400E", "pattern": "🌼"},
		{"id": "flowers_magenta", "name": "Flowers Magenta", "bg": "linear-gradient(135deg,#F472B6,#C026D3)", "heart": "#86198F", "pattern": "🌺"},
		{"id": "flowers_pink", "name": "Flowers Pink", "bg": "linear-gradient(135deg,#FBCFE8,#F9A8D4)", "heart": "#9D174D", "pattern": "🌷"},
		{"id": "gem_bg_candy", "name": "Gem Candy", "bg": "linear-gradient(135deg,#93C5FD,#DDD6FE,#F9A8D4)", "heart": "#FFFFFF", "pattern": "💎"},
		{"id": "gem_bg_mono", "name": "Gem Mono", "bg": "linear-gradient(135deg,#E5E7EB,#9CA3AF)", "heart": "#111827", "pattern": "💎"},
		{"id": "gem_bg_multi", "name": "Gem Multi", "bg": "linear-gradient(135deg,#38BDF8,#A855F7,#EC4899)", "heart": "#E0F2FE", "pattern": "💎"},
		{"id": "gem_bg_pink", "name": "Gem Pink", "bg": "linear-gradient(135deg,#E879F9,#EC4899,#6366F1)", "heart": "#FCE7F3", "pattern": "💎"},
		{"id": "gold_on_black", "name": "Gold on Black", "bg": "linear-gradient(135deg,#18181B,#09090B)", "heart": "#FBBF24"},
		{"id": "gold_on_black_outline", "name": "Gold Outline", "bg": "#09090B", "heart": "#09090B", "outline": "#FBBF24"},
		{"id": "light_hearts", "name": "Light Hearts", "bg": "radial-gradient(circle,#111,#000)", "heart": "#000000", "outline": "#38BDF8"},
		{"id": "neon_blue", "name": "Neon Blue", "bg": "linear-gradient(135deg,#0284C7,#2563EB)", "heart": "#38BDF8", "outline": "#E0F2FE"},
		{"id": "neon_green", "name": "Neon Green", "bg": "linear-gradient(135deg,#16A34A,#15803D)", "heart": "#4ADE80", "outline": "#DCFCE7"},
		{"id": "neon_pink", "name": "Neon Pink", "bg": "linear-gradient(135deg,#DB2777,#9333EA)", "heart": "#F472B6", "outline": "#FDF2F8"},
		{"id": "neon_yellow", "name": "Neon Yellow", "bg": "linear-gradient(135deg,#F59E0B,#D97706)", "heart": "#FDE047", "outline": "#FEFCE8"},
		{"id": "notebook", "name": "Notebook", "bg": "repeating-linear-gradient(#F8FAFC 0 7px,#CBD5E1 7px 8px)", "heart": "#FFFFFF", "outline": "#1E293B"},
		{"id": "pastel_3d_blue", "name": "Pastel 3D Blue", "bg": "linear-gradient(135deg,#BAE6FD,#38BDF8)", "heart": "#0284C7"},
		{"id": "pastel_3d_gold", "name": "Pastel 3D Gold", "bg": "linear-gradient(135deg,#FEF08A,#F59E0B)", "heart": "#B45309"},
		{"id": "pastel_3d_green", "name": "Pastel 3D Green", "bg": "linear-gradient(135deg,#BBF7D0,#34D399)", "heart": "#047857"},
		{"id": "pastel_3d_pink", "name": "Pastel 3D Pink", "bg": "linear-gradient(135deg,#FCE7F3,#F472B6)", "heart": "#BE185D"},
		{"id": "pendant", "name": "Gold Pendant", "bg": "linear-gradient(135deg,#FDE68A,#D97706)", "heart": "#78350F", "pattern": "🏅"},
		{"id": "photos_hearts", "name": "Photos Hearts", "bg": "conic-gradient(#EF4444,#F59E0B,#10B981,#3B82F6,#8B5CF6,#EC4899,#EF4444)", "heart": "#FFFFFF"},
		{"id": "photos_hearts_black", "name": "Photos Dark", "bg": "#09090B", "heart": "#F43F5E", "pattern": "🌈"},
		{"id": "tunnel", "name": "Tunnel Gold", "bg": "radial-gradient(circle,#78350F,#FCD34D,#FDE68A)", "heart": "#92400E"},
		{"id": "waves_black", "name": "Waves Black", "bg": "linear-gradient(160deg,#09090B,#27272A)", "heart": "#FDE68A"},
		{"id": "waves_blue", "name": "Waves Blue", "bg": "linear-gradient(160deg,#0284C7,#38BDF8,#1D4ED8)", "heart": "#BAE6FD"},
		{"id": "waves_gold", "name": "Waves Gold", "bg": "linear-gradient(160deg,#92400E,#F59E0B,#FDE047)", "heart": "#FEF3C7"},
		{"id": "waves_purple", "name": "Waves Purple", "bg": "linear-gradient(160deg,#4C1D95,#9333EA,#C084FC)", "heart": "#F3E8FF"},
		{"id": "year_of_the_horse", "name": "Year of the Horse", "bg": "linear-gradient(135deg,#DC2626,#991B1B)", "heart": "#FDE047", "pattern": "🐎"},
	}
}

func customizerCameraThemes() []map[string]string {
	return []map[string]string{
		{"id": "dark", "name": "Tối", "ring": "#f6b40e", "card": "#262629", "accent": "#f6b40e"},
		{"id": "glass", "name": "Kính", "ring": "#cfeaff", "card": "linear-gradient(180deg,rgba(255,255,255,.32),rgba(130,180,210,.5))", "accent": "#bae6fd"},
		{"id": "silver", "name": "Bạc", "ring": "#e4e4e4", "card": "linear-gradient(180deg,#a5a5a5,#6b7280)", "accent": "#e5e7eb"},
		{"id": "monochrome", "name": "Đen trắng", "ring": "#e8e8e8", "card": "#2c2c2e", "accent": "#d4d4d8"},
		{"id": "aurora", "name": "Cực quang", "ring": "conic-gradient(from 200deg,#6fd0ff,#c47bd8,#ff7ab0,#6fd0ff)", "card": "linear-gradient(170deg,#3d7b82,#6b4b7b 50%,#8e3e68)", "accent": "#c084fc"},
		{"id": "pink", "name": "Hồng", "ring": "#ff6fcf", "card": "linear-gradient(180deg,#b1618f,#88306a)", "accent": "#f472b6"},
		{"id": "purple", "name": "Tím", "ring": "#b996ff", "card": "linear-gradient(180deg,#7141b1,#45207a)", "accent": "#a78bfa"},
		{"id": "forest", "name": "Rừng", "ring": "conic-gradient(from 180deg,#6fe3ff,#7dff9a,#6fe3ff)", "card": "linear-gradient(180deg,#3a737e,#3a7a42 60%,#3c6a32)", "accent": "#4ade80"},
		{"id": "ocean", "name": "Đại dương", "ring": "#38c9ff", "card": "linear-gradient(180deg,#1a7989,#1a4298)", "accent": "#38bdf8"},
		{"id": "galaxy", "name": "Thiên hà", "ring": "#a8dcff", "card": "linear-gradient(160deg,#4a4098,#6a3a98 45%,#1a8078)", "accent": "#818cf8"},
		{"id": "crimson", "name": "Đỏ thẫm", "ring": "#ff3d63", "card": "linear-gradient(170deg,#a1205f,#932a2a)", "accent": "#fb7185"},
		{"id": "coral", "name": "San hô", "ring": "#ff6b57", "card": "linear-gradient(170deg,#a3412b,#932a37)", "accent": "#fb923c"},
		{"id": "gold_sand", "name": "Cát vàng", "ring": "linear-gradient(180deg,#ffe08a,#ffb800)", "card": "linear-gradient(180deg,#8d7f61,#815a14)", "accent": "#fbbf24"},
		{"id": "night_gold", "name": "Vàng đêm", "ring": "linear-gradient(180deg,#ffd36b,#f2a51a)", "card": "linear-gradient(180deg,#28261f,#4b3909)", "accent": "#f59e0b"},
	}
}

func (s *proxyServer) handleCustomizerCatalog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "public, max-age=1800")
	slim := r.URL.Query().Get("slim") == "1"
	frames := []handler.Frame{}
	if s.catalog != nil {
		if slim {
			for _, f := range s.catalog.Frames {
				frames = append(frames, handler.Frame{ID: f.ID, Name: f.Name, Group: f.Group})
			}
		} else {
			frames = s.catalog.Frames
		}
	}
	gfBytes := handler.BuildAppGetFiltersPayload([]byte(`{}`), s.settings.Snapshot().Global)
	var gf map[string]any
	_ = json.Unmarshal(gfBytes, &gf)
	filters := gf["remoteFilters"]
	if slim {
		if list, ok := filters.([]any); ok {
			compact := make([]map[string]any, 0, len(list))
			for _, it := range list {
				if m, ok := it.(map[string]any); ok {
					compact = append(compact, map[string]any{
						"id":       m["id"],
						"name":     m["name"],
						"category": m["category"],
						"imageUrl": m["imageUrl"],
						"iconUrl":  m["iconUrl"],
					})
				}
			}
			filters = compact
		}
	}
	payload := map[string]any{
		"ok":            true,
		"widget_frames": frames,
		"filters":       filters,
		"filter_groups": gf["filterGroups"],
		"anim_presets":  customizerAnimPresets(),
		"guide_video": map[string]string{
			"mp4":    "/cdn/tommm/video/huong_dan_locket_gold.mp4",
			"poster": "/cdn/tommm/video/guide_poster.jpg",
		},
		"sample_photos": []string{
			"/cdn/tommm/preview_model.png",
			"/cdn/tommm/ai/golden_hour.png",
			"/cdn/tommm/ai/rose_flower.png",
			"/cdn/welcome_banner_wide.jpg",
		},
	}
	if !slim {
		payload["app_logos"] = customizerAppLogos()
		payload["camera_themes"] = customizerCameraThemes()
	}
	writeJSON(w, payload)
}

func publicPortalBase(r *http.Request) string {
	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(r.Host)
	}
	if host == "" || strings.HasPrefix(host, "127.0.0.1") || strings.HasPrefix(host, "locket-proxy") {
		return "https://locketgoldletuan.click"
	}
	scheme := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if scheme == "" {
		scheme = "https"
	}
	return scheme + "://" + host
}

func nonEmptyOr(s, fallback string) string {
	if strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}

func (s *proxyServer) handleTuyChinhPage(w http.ResponseWriter, r *http.Request) {
	rawU := strings.TrimSpace(r.URL.Query().Get("u"))
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	s.renderTuyChinhWithInit(w, tab, rawU, "")
}

func (s *proxyServer) handleAdminZicUserSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var req struct {
		OwnerID       string   `json:"owner_id"`
		Username      string   `json:"username"`
		UID           string   `json:"uid"`
		DisplayName   string   `json:"display_name"`
		AvatarURL     string   `json:"avatar_url"`
		ActiveTokens  []string `json:"active_tokens"`
		PausedTokens  []string `json:"paused_tokens"`
		ReplaceTokens bool     `json:"replace_tokens"`
		ForceLookup   bool     `json:"force_lookup"`
	}
	if !decodeJSONBody(w, r, 512*1024, &req) {
		return
	}
	uname := handler.NormalizeLocketUsername(req.Username)
	if uname == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "username required"})
		return
	}
	uid, dn, av := strings.TrimSpace(req.UID), strings.TrimSpace(req.DisplayName), strings.TrimSpace(req.AvatarURL)
	if req.ForceLookup || (uid == "" && av == "") {
		if _, fuid, fdn, fav, found := handler.LookupPublicLocketProfile(r.Context(), uname); found {
			if uid == "" {
				uid = fuid
			}
			if dn == "" {
				dn = fdn
			}
			if av == "" {
				av = fav
			}
		}
	}
	p, err := s.profiles.SyncZicUser(req.OwnerID, uname, uid, dn, av, req.ActiveTokens, req.PausedTokens, req.ReplaceTokens)
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	resp := s.customizerProfileResponse(r, p, p.UID != "" || p.AvatarURL != "")
	resp["sessions"] = s.profiles.ActiveSessionsFor(p.Username)
	writeJSON(w, resp)
}

func (s *proxyServer) handleAdminZicUserState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	rawU := strings.TrimSpace(r.URL.Query().Get("username"))
	if rawU == "" {
		rawU = strings.TrimSpace(r.URL.Query().Get("u"))
	}
	uname := handler.NormalizeLocketUsername(rawU)
	if uname == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "username required"})
		return
	}
	p, ok := s.profiles.GetOrCreate(uname)
	if !ok {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid username"})
		return
	}
	resp := s.customizerProfileResponse(r, p, p.UID != "" || p.AvatarURL != "")
	resp["sessions"] = s.profiles.ActiveSessionsFor(p.Username)
	writeJSON(w, resp)
}

func (s *proxyServer) handleAdminZicUserControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var req struct {
		OwnerID           string                           `json:"owner_id"`
		Username          string                           `json:"username"`
		Action            string                           `json:"action"` // disconnect_ip | disconnect_all | rotate_tokens | pause | resume | save_studio
		TargetIP          string                           `json:"target_ip"`
		RotateDoH         bool                             `json:"rotate_doh"`
		NewAuthTokens     []string                         `json:"new_auth_tokens"`
		RevokedTokens     []string                         `json:"revoked_tokens"`
		Paused            *bool                            `json:"paused"`
		PausedPackages    []string                         `json:"paused_packages"`
		DNSMode           string                           `json:"dns_mode"`
		UIPreset          string                           `json:"ui_preset"`
		UIFlags           *handler.UIFeatureToggles        `json:"ui_flags"`
		WidgetFrameID     *string                          `json:"widget_frame_id"`
		CustomWidgetURL   *string                          `json:"custom_widget_url"`
		SelectedLogoID    *string                          `json:"selected_logo_id"`
		SelectedThemeID   *string                          `json:"selected_theme_id"`
		CaptionFolders    []handler.CustomCaptionFolder    `json:"caption_folders"`
		CustomFilters     []handler.CustomPhotoboothFilter `json:"custom_filters"`
		PhotoboothFolders []handler.CustomPhotoboothFolder `json:"photobooth_folders"`
		CustomBadgeLabel  *string                          `json:"custom_badge_label"`
		DisabledFeatures  []string                         `json:"disabled_features"`
		DisabledApps      []string                         `json:"disabled_apps"`
		Welcome           *handler.PopupWelcomeConfig      `json:"welcome"`
		ClearWelcome      bool                             `json:"clear_welcome"`
	}
	if !decodeJSONBody(w, r, 2<<20, &req) {
		return
	}
	uname := handler.NormalizeLocketUsername(req.Username)
	if uname == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "username required"})
		return
	}

	var p handler.UserCustomProfile
	var err error
	dropped := 0

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case "disconnect_ip", "disconnect_all":
		sessionsBefore := s.profiles.ActiveSessionsFor(uname)
		p, _ = s.profiles.GetOrCreate(uname)
		targetIP := ""
		if strings.ToLower(req.Action) == "disconnect_ip" {
			targetIP = strings.TrimSpace(req.TargetIP)
		}
		dropped, p, _ = s.profiles.DisconnectSessions(uname, targetIP)
		if s.tenantBinder != nil {
			if targetIP != "" {
				s.tenantBinder.UnbindIP(targetIP)
			} else {
				for _, ss := range sessionsBefore {
					s.tenantBinder.UnbindIP(ss.IP)
				}
				if p.DoHToken != "" {
					s.tenantBinder.UnbindTenant(p.DoHToken)
				}
			}
		}

	case "rotate_tokens":
		sessionsBefore := s.profiles.ActiveSessionsFor(uname)
		cur, _ := s.profiles.GetOrCreate(uname)
		p, err = s.profiles.RotateTokens(uname, req.RotateDoH, req.NewAuthTokens, req.RevokedTokens)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if s.tenantBinder != nil {
			for _, ss := range sessionsBefore {
				s.tenantBinder.UnbindIP(ss.IP)
			}
			if cur.DoHToken != "" {
				s.tenantBinder.UnbindTenant(cur.DoHToken)
			}
		}
		dropped = len(sessionsBefore)

	case "pause", "resume":
		wantPause := strings.ToLower(req.Action) == "pause"
		sessionsBefore := s.profiles.ActiveSessionsFor(uname)
		p, _ = s.profiles.SetPaused(uname, wantPause)
		if wantPause && s.tenantBinder != nil {
			for _, ss := range sessionsBefore {
				s.tenantBinder.UnbindIP(ss.IP)
			}
		}
		if strings.HasPrefix(req.OwnerID, "zb_") {
			act := "enable_dns"
			if wantPause {
				act = "disable_dns"
			}
			_, _ = s.settings.BulkCustomerAction(act, []string{req.OwnerID}, 0, 0, "")
		}

	case "save_studio", "":
		p, err = s.profiles.UpdateZicStudioAndControl(uname, req.OwnerID, func(cur *handler.UserCustomProfile) {
			if req.Paused != nil {
				cur.Paused = *req.Paused
			}
			if req.PausedPackages != nil {
				cur.PausedPackages = req.PausedPackages
			}
			if req.DNSMode == "clean" || req.DNSMode == "full" {
				cur.DNSMode = req.DNSMode
			}
			if req.UIPreset != "" {
				cur.UIPreset = req.UIPreset
			}
			if req.UIFlags != nil {
				cur.UIFlags = *req.UIFlags
			}
			if req.WidgetFrameID != nil {
				cur.WidgetFrameID = strings.TrimSpace(*req.WidgetFrameID)
			}
			if req.CustomWidgetURL != nil {
				cur.CustomWidgetURL = strings.TrimSpace(*req.CustomWidgetURL)
			}
			if req.SelectedLogoID != nil {
				cur.SelectedLogoID = strings.TrimSpace(*req.SelectedLogoID)
			}
			if req.SelectedThemeID != nil {
				cur.SelectedThemeID = strings.TrimSpace(*req.SelectedThemeID)
			}
			if req.CaptionFolders != nil {
				cur.CaptionFolders = req.CaptionFolders
			}
			if req.CustomFilters != nil {
				cur.CustomFilters = req.CustomFilters
			}
			if req.PhotoboothFolders != nil {
				cur.PhotoboothFolders = req.PhotoboothFolders
			}
			if req.CustomBadgeLabel != nil {
				cur.CustomBadgeLabel = strings.TrimSpace(*req.CustomBadgeLabel)
			}
			if req.DisabledFeatures != nil {
				cleanF := make([]string, 0, len(req.DisabledFeatures))
				for _, x := range req.DisabledFeatures {
					if tx := strings.ToLower(strings.TrimSpace(x)); tx != "" {
						cleanF = append(cleanF, tx)
					}
				}
				cur.DisabledFeatures = cleanF
			}
			if req.DisabledApps != nil {
				cleanA := make([]string, 0, len(req.DisabledApps))
				for _, x := range req.DisabledApps {
					if tx := strings.ToLower(strings.TrimSpace(x)); tx != "" {
						cleanA = append(cleanA, tx)
					}
				}
				cur.DisabledApps = cleanA
			}
			if req.ClearWelcome {
				cur.Welcome = nil
			} else if req.Welcome != nil {
				wCopy := *req.Welcome
				cur.Welcome = &wCopy
			}
		})
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if strings.HasPrefix(req.OwnerID, "zb_") && req.Paused != nil {
			act := "enable_dns"
			if *req.Paused {
				act = "disable_dns"
			}
			_, _ = s.settings.BulkCustomerAction(act, []string{req.OwnerID}, 0, 0, "")
		}

	default:
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported control action: " + strconv.Quote(req.Action)})
		return
	}

	resp := s.customizerProfileResponse(r, p, p.UID != "" || p.AvatarURL != "")
	resp["dropped_sessions"] = dropped
	resp["sessions"] = s.profiles.ActiveSessionsFor(p.Username)
	writeJSON(w, resp)
}
