package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"math/big"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nhb-1201/public_b1s_locket/config"
	"github.com/nhb-1201/public_b1s_locket/handler"
	tlspkg "github.com/nhb-1201/public_b1s_locket/tls"
)

var valid1x1GIF = []byte{
	0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00, 0x80, 0x00, 0x00,
	0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x21, 0xf9, 0x04, 0x01, 0x00, 0x00, 0x00,
	0x00, 0x2c, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02,
	0x44, 0x01, 0x00, 0x3b,
}

func newTestCustomizerServer(t *testing.T, tmp string, profiles *handler.UserProfileStore, catalog *handler.FrameCatalog) *proxyServer {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := tlspkg.LoadCA(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return &proxyServer{
		cfg: &config.Config{
			DoHURL:           "https://locketgoldletuan.click/dns-query",
			StaticPort:       "8080",
			SettingsFile:     filepath.Join(tmp, "locket_settings.json"),
			MobileConfigPath: filepath.Join(tmp, "none.mobileconfig"),
			AllowedHosts:     []string{"api.revenuecat.com", "firebaseremoteconfig.googleapis.com"},
		},
		log:           slog.New(slog.NewTextHandler(os.Stdout, nil)),
		ca:            ca,
		catalog:       catalog,
		settings:      handler.NewLocketSettingsStore(filepath.Join(tmp, "locket_settings.json")),
		profiles:      profiles,
		staticLimiter: handler.NewLimiter(100, 100),
		tenantBinder:  handler.NewTenantSessionBinder(time.Minute),
		startedAt:     time.Now(),
	}
}

func TestUserCustomProfileAndMobileConfig(t *testing.T) {
	tmp := t.TempDir()
	profiles := handler.NewUserProfileStore(filepath.Join(tmp, "user_profiles.json"), "test-salt")
	p, ok := profiles.GetOrCreate("https://locket.com/ninhng?ref=web")
	if !ok || p.Username != "ninhng" || len(p.DoHToken) != 64 {
		t.Fatalf("unexpected GetOrCreate result: ok=%v p=%+v", ok, p)
	}

	profiles.BindDoHTokenIP(p.DoHToken, "203.0.113.9")
	resolved := profiles.Resolve("", "203.0.113.9", "")
	if resolved == nil || resolved.Username != "ninhng" {
		t.Fatalf("expected IP resolution for DoH token, got %+v", resolved)
	}

	// Turn OFF SendToSelf & TabBar, add custom caption + GIF + photobooth PNG + widget PNG
	p.UIFlags.SendToSelf = false
	p.UIFlags.TabBar = false
	p.CustomWidgetURL = "https://locketgoldletuan.click/custom-assets/ninhng/widget_abc.png"
	p.CaptionFolders = []handler.CustomCaptionFolder{
		{
			ID:   "f1",
			Name: "Crush VIP",
			Items: []handler.CustomCaptionItem{
				{
					ID:        "c1",
					Text:      "Nhớ bé",
					TextColor: "#FFFFFF",
					BgColors:  []string{"#FF5F6D", "#FFC371"},
					AnimURL:   "https://locketgoldletuan.click/custom-assets/ninhng/anim_1.gif",
				},
			},
		},
	}
	p.CustomFilters = []handler.CustomPhotoboothFilter{
		{
			ID:       "user_pb_1",
			Name:     "Khung Demo",
			Folder:   "My Folder",
			ImageURL: "https://locketgoldletuan.click/custom-assets/ninhng/pb_1.png",
		},
	}
	saved, err := profiles.Save(p)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	rawRC := []byte(`{"entries":{}}`)
	outRC, err := handler.InjectFirebaseForProfile(rawRC, &handler.FrameCatalog{Frames: []handler.Frame{{ID: "f1", URL: "https://locketgoldletuan.click/f/f1"}}}, nil, nil, nil, &saved)
	if err != nil {
		t.Fatalf("InjectFirebaseForProfile failed: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(outRC, &root); err != nil {
		t.Fatal(err)
	}
	entries := root["entries"].(map[string]any)
	if entries["send_to_self"] != "false" {
		t.Fatalf("expected send_to_self=false when toggled off, got %v", entries["send_to_self"])
	}
	if !strings.Contains(entries["navigation_v2_config"].(string), `"tab_bar":false`) {
		t.Fatalf("expected navigation_v2_config tab_bar=false, got %v", entries["navigation_v2_config"])
	}
	if !strings.Contains(entries["overlay_items"].(string), "Crush VIP") || !strings.Contains(entries["overlay_items"].(string), "anim_1.gif") {
		t.Fatalf("custom caption folder / GIF missing in overlay_items")
	}
	if !strings.Contains(entries["widget_frame_event"].(string), "widget_abc.png") {
		t.Fatalf("custom widget URL missing in widget_frame_event: %v", entries["widget_frame_event"])
	}

	gf := handler.BuildAppGetFiltersPayloadForProfile([]byte(`{"result":{"data":{"filters":[]}}}`), handler.DefaultLocketSettings().Global, &saved)
	if !strings.Contains(string(gf), `"user_pb_1"`) || !strings.Contains(string(gf), "pb_1.png") {
		t.Fatalf("custom photobooth filter missing in /getFilters")
	}

	srv := newTestCustomizerServer(t, tmp, profiles, nil)
	h := srv.newStaticHandler()

	recPage := httptest.NewRecorder()
	h.ServeHTTP(recPage, httptest.NewRequest(http.MethodGet, "/tuy-chinh", nil))
	if recPage.Code != 200 || !strings.Contains(recPage.Body.String(), "Giao Diện Mới Locket iOS") {
		t.Fatalf("/tuy-chinh expected 200 UI, got %d", recPage.Code)
	}

	upBody, _ := json.Marshal(map[string]any{
		"username": "ninhng",
		"kind":     "widget",
		"data_url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(transparent1x1PNG),
	})
	recUp := httptest.NewRecorder()
	h.ServeHTTP(recUp, httptest.NewRequest(http.MethodPost, "/api/customizer/upload-asset", bytes.NewReader(upBody)))
	if recUp.Code != 200 || !strings.Contains(recUp.Body.String(), "/custom-assets/ninhng/widget_") {
		t.Fatalf("upload-asset failed: %d %s", recUp.Code, recUp.Body.String())
	}

	recMC := httptest.NewRecorder()
	h.ServeHTTP(recMC, httptest.NewRequest(http.MethodGet, "/LocketGold-VPS.mobileconfig?u=ninhng&mode=clean", nil))
	if recMC.Code != 200 {
		t.Fatalf("mobileconfig status=%d", recMC.Code)
	}
	mcStr := recMC.Body.String()
	if !strings.Contains(mcStr, "/dns-query/"+p.DoHToken) || !strings.Contains(mcStr, "com.locketgold.doh.ninhng") {
		t.Fatalf("expected per-user DoH URL and identifier in mobileconfig")
	}
	if !strings.Contains(mcStr, "firebaseremoteconfigrealtime.googleapis.com") {
		t.Fatalf("expected clean mode domains in mobileconfig")
	}
}

func TestLocketCamHTMLAndUIDExtraction(t *testing.T) {
	sampleHTML := `<!doctype html><html><head><title>An Chi Bảo on Locket</title></head><body>
<div class="profile-name">An Chi Bảo</div>
<img src="https://cdn2.locketcamera.com/users/WgbXu5qYukYhciGuIizdFlIxIjr2/profile_pic/avatar_1.jpg?alt=media" />
<meta property="og:url" content="https://locket.cam/invites/WgbXu5qYukYhciGuIizdFlIxIjr200" />
</body></html>`
	uid, dn, av := handler.ParseLocketCamHTML("acb", sampleHTML)
	if uid != "WgbXu5qYukYhciGuIizdFlIxIjr2" {
		t.Fatalf("expected UID WgbXu5qYukYhciGuIizdFlIxIjr2, got %q", uid)
	}
	if dn != "An Chi Bảo" {
		t.Fatalf("expected displayName 'An Chi Bảo', got %q", dn)
	}
	if !strings.Contains(av, "locketcamera.com") || !strings.Contains(av, "profile_pic") {
		t.Fatalf("expected avatar URL on locketcamera.com, got %q", av)
	}

	payloadJSON, _ := json.Marshal(map[string]any{"user_id": "FirebaseUidAbcDef123456789"})
	jwtTok := "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString(payloadJSON) + ".sig"
	reqJWT := httptest.NewRequest(http.MethodGet, "/v1/remoteConfig", nil)
	reqJWT.Header.Set("Authorization", "Bearer "+jwtTok)
	if got := handler.ExtractLocketUIDFromRequest(reqJWT); got != "FirebaseUidAbcDef123456789" {
		t.Fatalf("JWT UID extraction failed: got %q", got)
	}

	reqRC := httptest.NewRequest(http.MethodGet, "/v1/subscribers/SubscriberUid9876543210", nil)
	if got := handler.ExtractLocketUIDFromRequest(reqRC); got != "SubscriberUid9876543210" {
		t.Fatalf("RC subscriber path UID extraction failed: got %q", got)
	}

	reqAnon := httptest.NewRequest(http.MethodGet, "/v1/subscribers/$RCAnonymousID:abcdef1234567890", nil)
	if got := handler.ExtractLocketUIDFromRequest(reqAnon); got != "" {
		t.Fatalf("expected empty UID for $RCAnonymousID, got %q", got)
	}

	reqHdr := httptest.NewRequest(http.MethodPost, "/getAccountInfo", nil)
	reqHdr.Header.Set("X-Locket-UID", "DirectHeaderUid12345678")
	if got := handler.ExtractLocketUIDFromRequest(reqHdr); got != "DirectHeaderUid12345678" {
		t.Fatalf("X-Locket-UID extraction failed: got %q", got)
	}

	tmp := t.TempDir()
	profiles := handler.NewUserProfileStore(filepath.Join(tmp, "user_profiles.json"), "salt-2")
	profiles.GetOrCreate("acb")
	updated, ok := profiles.UpdateResolvedIdentity("acb", "WgbXu5qYukYhciGuIizdFlIxIjr2", "An Chi Bảo", av)
	if !ok || updated.UID != "WgbXu5qYukYhciGuIizdFlIxIjr2" {
		t.Fatalf("UpdateResolvedIdentity failed: ok=%v updated=%+v", ok, updated)
	}
	profiles.BindUIDIP("WgbXu5qYukYhciGuIizdFlIxIjr2", "198.51.100.77")
	resolved := profiles.Resolve("", "198.51.100.77", "")
	if resolved == nil || resolved.Username != "acb" {
		t.Fatalf("expected BindUIDIP + Resolve by new IP to return acb, got %+v", resolved)
	}
}

func TestLogoThemeRCAndEmptyTextGifOverlay(t *testing.T) {
	tmp := t.TempDir()
	profiles := handler.NewUserProfileStore(filepath.Join(tmp, "user_profiles.json"), "salt-3")
	p, ok := profiles.GetOrCreate("themecheck")
	if !ok {
		t.Fatal("GetOrCreate failed")
	}
	p.SelectedLogoID = "pastel_3d_pink"
	p.SelectedThemeID = "aurora"
	p.CaptionFolders = []handler.CustomCaptionFolder{
		{
			ID:   "gif-only",
			Name: "GIF Động",
			Items: []handler.CustomCaptionItem{
				{
					ID:        "cap_gif_only",
					Text:      "",
					TextColor: "#FFFFFF",
					BgColors:  []string{"#111111", "#222222", "#333333", "#444444", "#555555"},
					AnimURL:   "https://locketgoldletuan.click/cdn/tommm/captions_anim/snow_blue.gif",
				},
			},
		},
	}
	p.CustomFilters = []handler.CustomPhotoboothFilter{
		{ID: "pb_test_1", Name: "Khung 1", Folder: "Kỷ niệm", ImageURL: "https://locketgoldletuan.click/cdn/tommm/preview_model.png"},
	}
	saved, err := profiles.Save(p)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	mergedRaw := saved.MergeOverlaySections("[]")
	var merged []map[string]any
	if err := json.Unmarshal([]byte(mergedRaw), &merged); err != nil {
		t.Fatalf("MergeOverlaySections invalid JSON: %v", err)
	}
	if len(merged) != 1 || merged[0]["section"] != "GIF Động" {
		t.Fatalf("unexpected merged sections: %+v", merged)
	}
	items := merged[0]["items"].([]any)
	capObj := items[0].(map[string]any)["caption"].(map[string]any)
	if capObj["text"] != "" {
		t.Fatalf("expected empty text for GIF-only caption, got %v", capObj["text"])
	}
	if _, hasLoc := capObj["localized_text"]; hasLoc {
		t.Fatalf("expected localized_text omitted when text is empty")
	}
	bgMap := capObj["background"].(map[string]any)
	bgColors := bgMap["colors"].([]any)
	if len(bgColors) != 4 {
		t.Fatalf("expected BgColors clamped to 4, got %d", len(bgColors))
	}
	bgImg, _ := bgMap["image"].(map[string]any)
	if bgImg == nil || bgImg["type"] != "image" || bgImg["source"] != "url" || !strings.Contains(bgImg["data"].(string), "snow_blue.gif") {
		t.Fatalf("unexpected background.image object: %+v", bgImg)
	}
	if _, hasIcon := capObj["icon"]; hasIcon {
		t.Fatalf("expected animated GIF caption without separate icon to omit capObj.icon, got %+v", capObj["icon"])
	}
	if needsPillAspectCrop(1, 1) || needsPillAspectCrop(360, 80) || !needsPillAspectCrop(300, 300) || !needsPillAspectCrop(270, 480) {
		t.Fatalf("unexpected needsPillAspectCrop result")
	}

	baseEntriesBytes, err := os.ReadFile(filepath.Join("handler", "firebase_entries.json"))
	if err != nil {
		t.Fatalf("read firebase_entries.json: %v", err)
	}
	wrappedRC := append([]byte(`{"entries":`), baseEntriesBytes...)
	wrappedRC = append(wrappedRC, '}')
	outRC, err := handler.InjectFirebaseForProfile(wrappedRC, &handler.FrameCatalog{Frames: []handler.Frame{{ID: "f1", URL: "https://locketgoldletuan.click/f/f1"}}}, nil, nil, nil, &saved)
	if err != nil {
		t.Fatalf("InjectFirebaseForProfile failed: %v", err)
	}
	if len(outRC) >= 450000 {
		t.Fatalf("RC payload too large (%d bytes >= 450000)", len(outRC))
	}

	var rcRoot map[string]any
	if err := json.Unmarshal(outRC, &rcRoot); err != nil {
		t.Fatalf("unmarshal outRC: %v", err)
	}
	entries := rcRoot["entries"].(map[string]any)
	if entries["camera_theme"] != "enabled" {
		t.Fatalf("expected camera_theme=enabled, got %v", entries["camera_theme"])
	}
	if !strings.Contains(entries["camera_theme_config"].(string), `"default_theme":"aurora"`) || !strings.Contains(entries["camera_theme_config"].(string), `"selected_theme":"aurora"`) {
		t.Fatalf("camera_theme_config missing aurora selection: %v", entries["camera_theme_config"])
	}
	if !strings.Contains(entries["app_icon_config"].(string), `"default_icon":"pastel_3d_pink"`) {
		t.Fatalf("app_icon_config missing pastel_3d_pink: %v", entries["app_icon_config"])
	}
	if entries["app_icon_picker_enabled"] != "true" || entries["lunar_new_year_app_icon_enabled"] != "true" {
		t.Fatalf("expected app_icon_picker_enabled and lunar_new_year_app_icon_enabled = true")
	}
}

func TestCustomizerParityRoutesAndMultipartUpload(t *testing.T) {
	tmp := t.TempDir()
	profiles := handler.NewUserProfileStore(filepath.Join(tmp, "user_profiles.json"), "salt-4")
	profiles.GetOrCreate("uiduser")
	profiles.UpdateResolvedIdentity("uiduser", "WgbXu5qYukYhciGuIizdFlIxIjr2", "An Chi Bảo", "https://cdn2.locketcamera.com/users/WgbXu5qYukYhciGuIizdFlIxIjr2/profile_pic/av.jpg")

	catalog := &handler.FrameCatalog{
		Frames: []handler.Frame{{ID: "vip_1", Name: "VIP Frame", URL: "https://locketgoldletuan.click/cdn/vip_1.png"}},
	}
	srv := newTestCustomizerServer(t, tmp, profiles, catalog)
	h := srv.newStaticHandler()

	// Route parity: /filter-ai, /install-guide, /gioi-thieu, /g/<slug>, /g/<slug>?dl=1
	routeChecks := []struct {
		path string
		want string
	}{
		{"/filter-ai?u=acb", `"tab":"filter-ai"`},
		{"/install-guide", `"tab":"install"`},
		{"/gioi-thieu", `"tab":"install"`},
		{"/g/ninhng", `"user":"ninhng"`},
	}
	for _, tc := range routeChecks {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("route %s: status=%d missing %s", tc.path, rec.Code, tc.want)
		}
	}

	recDL := httptest.NewRecorder()
	h.ServeHTTP(recDL, httptest.NewRequest(http.MethodGet, "/g/ninhng?dl=1&mode=clean", nil))
	if recDL.Code != http.StatusFound || recDL.Header().Get("Location") != "/LocketGold-VPS.mobileconfig?u=ninhng&mode=clean" {
		t.Fatalf("/g/ninhng?dl=1 expected 302 redirect, got %d loc=%q", recDL.Code, recDL.Header().Get("Location"))
	}

	// Catalog parity counts: 35 app_logos, 14 camera_themes, 14 anim_presets, guide_video, 4 sample_photos
	recCat := httptest.NewRecorder()
	h.ServeHTTP(recCat, httptest.NewRequest(http.MethodGet, "/api/customizer/catalog", nil))
	if recCat.Code != 200 {
		t.Fatalf("catalog status=%d", recCat.Code)
	}
	var catResp struct {
		OK           bool              `json:"ok"`
		AppLogos     []map[string]any  `json:"app_logos"`
		CameraThemes []map[string]any  `json:"camera_themes"`
		AnimPresets  []map[string]any  `json:"anim_presets"`
		GuideVideo   map[string]string `json:"guide_video"`
		SamplePhotos []string          `json:"sample_photos"`
	}
	if err := json.Unmarshal(recCat.Body.Bytes(), &catResp); err != nil {
		t.Fatalf("unmarshal catalog: %v", err)
	}
	if !catResp.OK || len(catResp.AppLogos) != 35 || len(catResp.CameraThemes) != 14 || len(catResp.AnimPresets) != 14 || len(catResp.SamplePhotos) != 4 || catResp.GuideVideo["mp4"] == "" {
		t.Fatalf("unexpected catalog counts: ok=%v logos=%d themes=%d anim=%d photos=%d video=%+v",
			catResp.OK, len(catResp.AppLogos), len(catResp.CameraThemes), len(catResp.AnimPresets), len(catResp.SamplePhotos), catResp.GuideVideo)
	}

	// check-link with short context deadline (offline-safe since uiduser identity is pre-seeded)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	chkBody, _ := json.Marshal(map[string]string{"username": "uiduser"})
	reqChk := httptest.NewRequest(http.MethodPost, "/api/customizer/check-link", bytes.NewReader(chkBody)).WithContext(ctx)
	reqChk.Header.Set("Content-Type", "application/json")
	recChk := httptest.NewRecorder()
	h.ServeHTTP(recChk, reqChk)
	if recChk.Code != 200 {
		t.Fatalf("check-link status=%d body=%s", recChk.Code, recChk.Body.String())
	}
	var chkResp map[string]any
	if err := json.Unmarshal(recChk.Body.Bytes(), &chkResp); err != nil {
		t.Fatal(err)
	}
	if chkResp["ok"] != true || !strings.Contains(chkResp["short_link"].(string), "/g/uiduser") || !strings.Contains(chkResp["mobileconfig_clean"].(string), "mode=clean") {
		t.Fatalf("unexpected check-link response: %+v", chkResp)
	}

	// mobileconfig PayloadIdentifier uses UID + clean list includes rc-backup.com & api.rc-backup.com
	recMC := httptest.NewRecorder()
	h.ServeHTTP(recMC, httptest.NewRequest(http.MethodGet, "/LocketGold-VPS.mobileconfig?u=uiduser&mode=clean", nil))
	if recMC.Code != 200 {
		t.Fatalf("uiduser mobileconfig status=%d", recMC.Code)
	}
	mcBody := recMC.Body.String()
	if !strings.Contains(mcBody, "com.locketgold.doh.WgbXu5qYukYhciGuIizdFlIxIjr2") || !strings.Contains(mcBody, "api.rc-backup.com") || !strings.Contains(mcBody, "rc-backup.com") {
		t.Fatalf("mobileconfig missing UID payloadID or rc-backup domains")
	}

	// Multipart GIF upload & roundtrip fetch via /custom-assets/
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	_ = mw.WriteField("username", "ninhng")
	_ = mw.WriteField("kind", "anim")
	fw, err := mw.CreateFormFile("file", "sparkle.gif")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(valid1x1GIF)
	_ = mw.Close()

	reqMP := httptest.NewRequest(http.MethodPost, "/api/customizer/upload-asset", &mpBuf)
	reqMP.Header.Set("Content-Type", mw.FormDataContentType())
	recMP := httptest.NewRecorder()
	h.ServeHTTP(recMP, reqMP)
	if recMP.Code != 200 {
		t.Fatalf("multipart upload failed: %d %s", recMP.Code, recMP.Body.String())
	}
	var upResp map[string]any
	if err := json.Unmarshal(recMP.Body.Bytes(), &upResp); err != nil {
		t.Fatal(err)
	}
	assetURL, _ := upResp["url"].(string)
	if !strings.Contains(assetURL, "/custom-assets/ninhng/anim_") || !strings.HasSuffix(assetURL, ".gif") {
		t.Fatalf("unexpected uploaded asset URL: %q", assetURL)
	}
	idx := strings.Index(assetURL, "/custom-assets/")
	recAsset := httptest.NewRecorder()
	h.ServeHTTP(recAsset, httptest.NewRequest(http.MethodGet, assetURL[idx:], nil))
	if recAsset.Code != 200 || recAsset.Header().Get("Content-Type") != "image/gif" || !bytes.HasPrefix(recAsset.Body.Bytes(), []byte("GIF89a")) {
		t.Fatalf("custom asset serve check failed: status=%d ct=%q", recAsset.Code, recAsset.Header().Get("Content-Type"))
	}
}

func TestZicUserLockDisconnectRotateAndPerUserControl(t *testing.T) {
	tmp := t.TempDir()
	profiles := handler.NewUserProfileStore(filepath.Join(tmp, "profiles.json"), "salt-zic")
	catalog := &handler.FrameCatalog{Frames: []handler.Frame{{ID: "vip_1", Name: "VIP Frame", URL: "https://locketgoldletuan.click/cdn/vip_1.png"}}}
	srv := newTestCustomizerServer(t, tmp, profiles, catalog)
	srv.cfg.AdminAPISecret = "test-admin-secret"
	srv.cfg.VPSIP = "163.223.9.238"
	srv.cfg.AllowedHosts = []string{"api.revenuecat.com", "firebaseremoteconfig.googleapis.com", "youtubei.googleapis.com"}
	h := srv.newStaticHandler()

	// 1. Sync ZicBoard user with locked username and 2 subscription tokens
	syncBody := `{"owner_id":"zb_77","username":"zic_locked_user","uid":"uid_zic_77","active_tokens":["tok_pkg1_aaaa1111","tok_pkg2_bbbb2222"],"replace_tokens":true}`
	reqSync := httptest.NewRequest(http.MethodPost, "/admin/api/zic-user/sync", strings.NewReader(syncBody))
	reqSync.Header.Set("X-Admin-Key", "test-admin-secret")
	recSync := httptest.NewRecorder()
	h.ServeHTTP(recSync, reqSync)
	if recSync.Code != 200 {
		t.Fatalf("zic-user/sync failed: %d %s", recSync.Code, recSync.Body.String())
	}
	var syncResp struct {
		OK        bool                      `json:"ok"`
		ZicLocked bool                      `json:"zic_locked"`
		Profile   handler.UserCustomProfile `json:"profile"`
	}
	if err := json.Unmarshal(recSync.Body.Bytes(), &syncResp); err != nil {
		t.Fatal(err)
	}
	if !syncResp.OK || !syncResp.ZicLocked || len(syncResp.Profile.AuthTokens) != 2 {
		t.Fatalf("unexpected sync response: %+v", syncResp)
	}

	// 2. Public unauthenticated /api/customizer/save must be rejected with 403
	reqPubSave := httptest.NewRequest(http.MethodPost, "/api/customizer/save", strings.NewReader(`{"username":"zic_locked_user","custom_badge_label":"Hacked"}`))
	recPubSave := httptest.NewRecorder()
	h.ServeHTTP(recPubSave, reqPubSave)
	if recPubSave.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unauthenticated save on zic-owned profile, got %d %s", recPubSave.Code, recPubSave.Body.String())
	}

	// With valid X-Edit-Token (profile.DoHToken), save succeeds
	reqAuthSave := httptest.NewRequest(http.MethodPost, "/api/customizer/save", strings.NewReader(`{"username":"zic_locked_user","selected_theme_id":"gold"}`))
	reqAuthSave.Header.Set("X-Edit-Token", syncResp.Profile.DoHToken)
	recAuthSave := httptest.NewRecorder()
	h.ServeHTTP(recAuthSave, reqAuthSave)
	if recAuthSave.Code != 200 {
		t.Fatalf("expected 200 for edit-token save, got %d %s", recAuthSave.Code, recAuthSave.Body.String())
	}

	// 3. Per-user Studio + JayTeam control (CustomBadgeLabel, Welcome popup, DisabledApps=["youtube"], DisabledFeatures=["dazz_cam"])
	ctrlBody := `{
		"owner_id":"zb_77",
		"username":"zic_locked_user",
		"action":"save_studio",
		"custom_badge_label":"JayVIP #77",
		"disabled_features":["dazz_cam"],
		"disabled_apps":["youtube"],
		"welcome":{"enabled":true,"title":"Chào VIP #77","message":"Custom popup riêng user 77"}
	}`
	reqCtrl := httptest.NewRequest(http.MethodPost, "/admin/api/zic-user/control", strings.NewReader(ctrlBody))
	reqCtrl.Header.Set("X-Admin-Key", "test-admin-secret")
	recCtrl := httptest.NewRecorder()
	h.ServeHTTP(recCtrl, reqCtrl)
	if recCtrl.Code != 200 {
		t.Fatalf("save_studio failed: %d %s", recCtrl.Code, recCtrl.Body.String())
	}

	// 4. DoH query with pkg2 token binds IP 10.20.30.40 and steers RevenueCat to VPSIP
	upSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/dns-json")
		_, _ = w.Write([]byte(`{"Status":0,"Answer":[{"name":"api.revenuecat.com.","type":1,"TTL":60,"data":"1.2.3.4"}]}`))
	}))
	defer upSrv.Close()
	srv.cfg.UpstreamDoH = upSrv.URL
	dohH := handler.NewDoHHandler(srv.cfg)
	dohH.Binder = srv.tenantBinder
	dohH.Profiles = profiles
	reqDoH := httptest.NewRequest(http.MethodGet, "/dns-query?token=tok_pkg2_bbbb2222&name=api.revenuecat.com&type=A", nil)
	reqDoH.Header.Set("Accept", "application/dns-json")
	reqDoH.RemoteAddr = "10.20.30.40:55555"
	recDoH := httptest.NewRecorder()
	dohH.ServeHTTP(recDoH, reqDoH)
	if recDoH.Code != 200 || !strings.Contains(recDoH.Body.String(), "163.223.9.238") {
		t.Fatalf("expected pkg2 token DoH steer to VPSIP, got %d %s", recDoH.Code, recDoH.Body.String())
	}
	if bound := srv.tenantBinder.Lookup("10.20.30.40"); bound != "tok_pkg2_bbbb2222" {
		t.Fatalf("expected IP bound to tok_pkg2_bbbb2222, got %q", bound)
	}

	// Verify per-user control impacts user 77 without affecting unrelated users
	pResolved := profiles.Resolve("tok_pkg2_bbbb2222", "10.20.30.40", "uid_zic_77")
	if pResolved == nil || !pResolved.RequestIPAuthorized || !pResolved.IsAppDisabled("youtube") || pResolved.IsAppDisabled("duolingo") {
		t.Fatalf("unexpected resolved profile controls: %+v", pResolved)
	}
	eff := srv.settings.EffectiveForHost("")
	gate := srv.settings.ResolveUserGate("uid_zic_77", "")
	pResolved.ApplyPerUserControlToSettingsAndGate(&eff, &gate)
	if eff.DazzCamEnabled || gate.CustomBadgeLabel != "JayVIP #77" || gate.Popup == nil || gate.Popup.Title != "Chào VIP #77" {
		t.Fatalf("per-user control not applied properly: eff=%+v gate=%+v", eff, gate)
	}

	// Verify Firebase Remote Config uses custom welcome + disables dazz cam without affecting other users
	fbOut, err := handler.InjectFirebaseForProfile([]byte(`{"state":"NO_CHANGE","templateVersion":"42"}`), srv.catalog, nil, &eff, &gate, pResolved)
	if err != nil {
		t.Fatal(err)
	}
	var fbParsed struct {
		State   string            `json:"state"`
		Entries map[string]string `json:"entries"`
	}
	if err := json.Unmarshal(fbOut, &fbParsed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fbParsed.Entries["feature_discovery_popup_config"], "Chào VIP #77") {
		t.Fatalf("expected custom welcome in Firebase, entries=%+v", fbParsed.Entries["feature_discovery_popup_config"])
	}

	// 5. Pause user 77 -> DoH stops steering immediately AND resolves GateBlocked = true
	reqPause := httptest.NewRequest(http.MethodPost, "/admin/api/zic-user/control", strings.NewReader(`{"owner_id":"zb_77","username":"zic_locked_user","action":"pause"}`))
	reqPause.Header.Set("X-Admin-Key", "test-admin-secret")
	recPause := httptest.NewRecorder()
	h.ServeHTTP(recPause, reqPause)
	if recPause.Code != 200 {
		t.Fatalf("pause failed: %d", recPause.Code)
	}
	recDoHPause := httptest.NewRecorder()
	reqDoHPause := httptest.NewRequest(http.MethodGet, "/dns-query?token=tok_pkg2_bbbb2222&name=api.revenuecat.com&type=A", nil)
	reqDoHPause.Header.Set("Accept", "application/dns-json")
	dohH.ServeHTTP(recDoHPause, reqDoHPause)
	if strings.Contains(recDoHPause.Body.String(), "163.223.9.238") {
		t.Fatalf("paused user must NOT steer api.revenuecat.com to VPSIP: %s", recDoHPause.Body.String())
	}
	pPaused := profiles.Resolve("", "10.20.30.40", "uid_zic_77")
	gatePaused := handler.GateDecision{}
	pPaused.ApplyPerUserControlToSettingsAndGate(nil, &gatePaused)
	if !gatePaused.GateBlocked {
		t.Fatal("paused user must have GateBlocked=true")
	}

	// 6. Resume + rotate tokens -> old token tok_pkg2_bbbb2222 is revoked and RequireTokenRebind blocks cached UID hits
	reqRes := httptest.NewRequest(http.MethodPost, "/admin/api/zic-user/control", strings.NewReader(`{"owner_id":"zb_77","username":"zic_locked_user","action":"resume"}`))
	reqRes.Header.Set("X-Admin-Key", "test-admin-secret")
	h.ServeHTTP(httptest.NewRecorder(), reqRes)

	reqRot := httptest.NewRequest(http.MethodPost, "/admin/api/zic-user/control", strings.NewReader(`{"owner_id":"zb_77","username":"zic_locked_user","action":"rotate_tokens","rotate_doh":true,"revoked_tokens":["tok_pkg1_aaaa1111","tok_pkg2_bbbb2222"],"new_auth_tokens":["tok_pkg3_cccc3333"]}`))
	reqRot.Header.Set("X-Admin-Key", "test-admin-secret")
	recRot := httptest.NewRecorder()
	h.ServeHTTP(recRot, reqRot)
	if recRot.Code != 200 {
		t.Fatalf("rotate_tokens failed: %d %s", recRot.Code, recRot.Body.String())
	}

	// Old token on DoH must NOT steer to VPSIP
	recDoHOld := httptest.NewRecorder()
	reqDoHOld := httptest.NewRequest(http.MethodGet, "/dns-query/tok_pkg2_bbbb2222?name=api.revenuecat.com&type=A", nil)
	reqDoHOld.Header.Set("Accept", "application/dns-json")
	dohH.ServeHTTP(recDoHOld, reqDoHOld)
	if strings.Contains(recDoHOld.Body.String(), "163.223.9.238") {
		t.Fatalf("revoked token must not steer DoH to VPSIP: %s", recDoHOld.Body.String())
	}

	// Cached UID MITM request before new token DoH hit must be blocked (RequireTokenRebind = true)
	pRebind := profiles.Resolve("", "10.20.30.40", "uid_zic_77")
	gateRebind := handler.GateDecision{}
	pRebind.ApplyPerUserControlToSettingsAndGate(nil, &gateRebind)
	if !gateRebind.GateBlocked {
		t.Fatal("stale UID session after rotate_tokens must be GateBlocked until new DoH token connects")
	}

	// New token DoH hit clears RequireTokenRebind and restores access
	reqDoHNew := httptest.NewRequest(http.MethodGet, "/dns-query/tok_pkg3_cccc3333?name=api.revenuecat.com&type=A", nil)
	reqDoHNew.Header.Set("Accept", "application/dns-json")
	reqDoHNew.RemoteAddr = "10.20.30.99:44444"
	recDoHNew := httptest.NewRecorder()
	dohH.ServeHTTP(recDoHNew, reqDoHNew)
	if !strings.Contains(recDoHNew.Body.String(), "163.223.9.238") {
		t.Fatalf("new rotated token should steer DoH to VPSIP, got %s", recDoHNew.Body.String())
	}
	pRestored := profiles.Resolve("tok_pkg3_cccc3333", "10.20.30.99", "uid_zic_77")
	gateRestored := handler.GateDecision{}
	pRestored.ApplyPerUserControlToSettingsAndGate(nil, &gateRestored)
	if gateRestored.GateBlocked || gateRestored.CustomBadgeLabel != "JayVIP #77" {
		t.Fatalf("expected restored access after new token DoH bind, got gate=%+v", gateRestored)
	}
}
