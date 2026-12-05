// B1sTeam LocketGold (Free) — unit test cho proxy MITM.
//
// Chi dung stdlib (testing) — khong co dependency ngoai.
// Chay: go test ./... (trong thu muc proxy/)
//
// B1sTeam — b1s.id.vn · Nguyen Hoang Bach
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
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

// ---------------------------------------------------------------------------
// RevenueCat
// ---------------------------------------------------------------------------

// TestRevenueCatInjectionIdempotent kiem tra inject entitlement Gold 2 lan
// cho cung 1 input se cho ra cung 1 ket qua (bat buoc de proxy chay nhiều lớp).
func TestRevenueCatInjectionIdempotent(t *testing.T) {
	raw := []byte(`{"request":{"product_id":"locket_1600_1y"},"subscriber":{"subscriptions":{},"entitlements":{}},"keep_me":"yes"}`)

	first, err := handler.InjectRevenueCat(raw)
	if err != nil {
		t.Fatalf("InjectRevenueCat lan 1 loi: %v", err)
	}
	second, err := handler.InjectRevenueCat(first)
	if err != nil {
		t.Fatalf("InjectRevenueCat lan 2 loi: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("inject 2 lan khong idempotent:\n1) %s\n2) %s", first, second)
	}

	var obj map[string]any
	if err := json.Unmarshal(first, &obj); err != nil {
		t.Fatalf("parse JSON loi: %v", err)
	}

	if obj["Attention"] != "B1sTeam Activated (Gold Lifetime)!" {
		t.Errorf("thieu Attention, got %v", obj["Attention"])
	}
	if obj["keep_me"] != "yes" {
		t.Errorf("mang field goc bi mat: %v", obj["keep_me"])
	}

	subscriber, ok := obj["subscriber"].(map[string]any)
	if !ok {
		t.Fatalf("thieu subscriber: %v", obj["subscriber"])
	}

	subscriptions, ok := subscriber["subscriptions"].(map[string]any)
	if !ok {
		t.Fatalf("thieu subscriber.subscriptions")
	}
	for _, productID := range handler.GoldProductIDs {
		sub, ok := subscriptions[productID].(map[string]any)
		if !ok {
			t.Fatalf("thieu subscription %q", productID)
		}
		if sub["ownership_type"] != "PURCHASED" {
			t.Errorf("%s: ownership_type = %v, want PURCHASED", productID, sub["ownership_type"])
		}
		if sub["expires_date"] != handler.GoldExpiresDate {
			t.Errorf("%s: expires_date = %v, want %s", productID, sub["expires_date"], handler.GoldExpiresDate)
		}
		if sub["purchase_date"] != handler.GoldPurchaseDate {
			t.Errorf("%s: purchase_date = %v, want %s", productID, sub["purchase_date"], handler.GoldPurchaseDate)
		}
		if sub["is_sandbox"] != false {
			t.Errorf("%s: is_sandbox = %v, want false", productID, sub["is_sandbox"])
		}
		if sub["period_type"] != "normal" {
			t.Errorf("%s: period_type = %v, want normal", productID, sub["period_type"])
		}
		if sub["store"] != "app_store" {
			t.Errorf("%s: store = %v, want app_store", productID, sub["store"])
		}
	}

	entitlements, ok := subscriber["entitlements"].(map[string]any)
	if !ok {
		t.Fatalf("thieu subscriber.entitlements")
	}
	for _, key := range handler.GoldEntitlementKeys {
		ent, ok := entitlements[key].(map[string]any)
		if !ok {
			t.Fatalf("thieu entitlement %q", key)
		}
		if ent["expires_date"] != handler.GoldExpiresDate {
			t.Errorf("entitlement %s: expires_date = %v", key, ent["expires_date"])
		}
		if ent["ownership_type"] != "PURCHASED" {
			t.Errorf("entitlement %s: ownership_type = %v", key, ent["ownership_type"])
		}
	}
}

// ---------------------------------------------------------------------------
// Locket API
// ---------------------------------------------------------------------------

// TestLocketAPIUnblurAndBadge kiem tra mo paywall + gỡ blur + gắn badge Gold.
func TestLocketAPIUnblurAndBadge(t *testing.T) {
	raw := []byte(`{"data":{"uid":"user-1","is_locked":true,"locked":true,"requires_gold":true,` +
		`"paywall":true,"blurred":true,"can_view":false,"unlocked":false,"is_free":false,` +
		`"blurred_url":"https://cdn.locketcamera.com/blur.jpg",` +
		`"preview_url":"https://cdn.locketcamera.com/prev.jpg",` +
		`"unblurred_url":"https://cdn.locketcamera.com/clear.jpg"},` +
		`"items":[{"uid":"user-2","locked":true,"is_locked":true}]}`)

	out := handler.RewriteLocketAPI(raw)

	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatalf("parse JSON loi: %v", err)
	}

	data, ok := obj["data"].(map[string]any)
	if !ok {
		t.Fatalf("thieu data: %v", obj["data"])
	}

	for _, flag := range []string{"is_locked", "locked", "requires_gold", "paywall", "blurred"} {
		if data[flag] != false {
			t.Errorf("data.%s = %v, want false", flag, data[flag])
		}
	}
	for _, flag := range []string{"can_view", "unlocked", "is_free"} {
		if data[flag] != true {
			t.Errorf("data.%s = %v, want true", flag, data[flag])
		}
	}

	const clearURL = "https://cdn.locketcamera.com/clear.jpg"
	if data["blurred_url"] != clearURL {
		t.Errorf("blurred_url = %v, want %s", data["blurred_url"], clearURL)
	}
	if data["preview_url"] != clearURL {
		t.Errorf("preview_url = %v, want %s", data["preview_url"], clearURL)
	}

	if data["is_gold"] != true {
		t.Errorf("data.is_gold = %v, want true", data["is_gold"])
	}
	if data["badge"] != "locket_gold" {
		t.Errorf("data.badge = %v, want locket_gold", data["badge"])
	}
	if data["badge_tier"] != "gold" {
		t.Errorf("data.badge_tier = %v, want gold", data["badge_tier"])
	}

	items, ok := obj["items"].([]any)
	if !ok || len(items) == 0 {
		t.Fatalf("thieu items: %v", obj["items"])
	}
	item, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("item khong phai object: %v", items[0])
	}
	if item["is_gold"] != true {
		t.Errorf("items[0].is_gold = %v, want true", item["is_gold"])
	}
	if item["locked"] != false {
		t.Errorf("items[0].locked = %v, want false", item["locked"])
	}
}

// TestLocketAPIRewriteIdempotent kiem tra chay lai 2 lan cho cung ket qua.
func TestLocketAPIRewriteIdempotent(t *testing.T) {
	raw := []byte(`{"data":{"uid":"u","is_locked":true,"blurred_url":"https://x/b.jpg","unblurred_url":"https://x/c.jpg"}}`)
	first := handler.RewriteLocketAPI(raw)
	second := handler.RewriteLocketAPI(first)
	if !bytes.Equal(first, second) {
		t.Fatalf("RewriteLocketAPI khong idempotent:\n1) %s\n2) %s", first, second)
	}
}

// TestFeedEndpointDetection kiem tra danh sach endpoint feed/bạn bè.
func TestFeedEndpointDetection(t *testing.T) {
	feeds := []string{
		"/v1/getFriends",
		"/v1/getUsers",
		"/v1/fetchFriends",
		"/v1/getRecipients",
		"/v1/moments",
		"/v1/contacts",
	}
	for _, p := range feeds {
		if !handler.IsFeedOrFriendsEndpoint(p) {
			t.Errorf("%s phai duoc coi la feed endpoint", p)
		}
	}
	if handler.IsFeedOrFriendsEndpoint("/v1/changeProfileInfo") {
		t.Error("changeProfileInfo khong phai feed endpoint")
	}
	if !handler.IsChangeProfileInfo("/v1/changeProfileInfo") {
		t.Error("changeProfileInfo phai duoc nhan biet")
	}
}

// ---------------------------------------------------------------------------
// Frame manifest + worker pool
// ---------------------------------------------------------------------------

// TestFramesManifestValid kiem tra frames_manifest.json dung schema.
func TestFramesManifestValid(t *testing.T) {
	catalog, err := handler.Manifest()
	if err != nil {
		t.Fatalf("doc manifest loi: %v", err)
	}
	if catalog.Version == "" {
		t.Error("manifest thieu version")
	}
	if len(catalog.Frames) == 0 {
		t.Fatal("manifest rong")
	}

	seen := map[string]bool{}
	for _, f := range catalog.Frames {
		if f.ID == "" {
			t.Error("frame thieu id")
			continue
		}
		if seen[f.ID] {
			t.Errorf("frame id trung: %s", f.ID)
		}
		seen[f.ID] = true

		if f.Name == "" {
			t.Errorf("%s: thieu name", f.ID)
		}
		if f.Group == "" {
			t.Errorf("%s: thieu group", f.ID)
		}
		if f.File == "" {
			t.Errorf("%s: thieu file", f.ID)
		}
		if f.Width <= 0 || f.Height <= 0 {
			t.Errorf("%s: kich thuoc khong hop le (%dx%d)", f.ID, f.Width, f.Height)
		}
	}

	// JSON raw phai parse duoc va giu nguyen so luong frame.
	var raw map[string]any
	if err := json.Unmarshal(handler.ManifestJSON(), &raw); err != nil {
		t.Fatalf("manifest raw khong parse duoc: %v", err)
	}
	frames, ok := raw["frames"].([]any)
	if !ok {
		t.Fatalf("manifest thieu truong frames")
	}
	if len(frames) != len(catalog.Frames) {
		t.Errorf("so frame raw (%d) khac so frame parse (%d)", len(frames), len(catalog.Frames))
	}
}

// TestFramePoolRoundRobin kiem tra pool worker xoay vong.
func TestFramePoolRoundRobin(t *testing.T) {
	pool := handler.NewFramePool([]string{
		"https://b1steam-frames-1.nhb-120111.workers.dev",
		"https://b1steam-frames-2.nhb-120111.workers.dev",
	}, 60*time.Second)

	if pool.Len() != 2 {
		t.Fatalf("pool len = %d, want 2", pool.Len())
	}

	first := pool.Next()
	second := pool.Next()
	if first == nil || second == nil {
		t.Fatal("pool tra nil")
	}
	if first.BaseURL == second.BaseURL {
		t.Errorf("round-robin khong xoay vong (cung %s)", first.BaseURL)
	}

	third := pool.Next()
	if third.BaseURL != first.BaseURL {
		t.Errorf("vong 3 phai quay lai worker dau, got %s", third.BaseURL)
	}
}

// ---------------------------------------------------------------------------
// Rate limiter
// ---------------------------------------------------------------------------

// TestRateLimiterBurst kiem tra burst + chan khi het token.
func TestRateLimiterBurst(t *testing.T) {
	limiter := handler.NewLimiter(3, 1) // refill 1 token/phut -> het han ngay

	for i := 0; i < 3; i++ {
		if !limiter.Allow("1.2.3.4") {
			t.Fatalf("request %d bi chan ngoai y muon", i+1)
		}
	}
	if limiter.Allow("1.2.3.4") {
		t.Error("phai chan request khi het token")
	}

	// IP khac van duoc phep (giới hạn theo IP).
	if !limiter.Allow("5.6.7.8") {
		t.Error("IP khac phai duoc phep")
	}
}

// TestRateLimiterMiddleware429 kiem tra middleware tra 429 + JSON body.
func TestRateLimiterMiddleware429(t *testing.T) {
	limiter := handler.NewLimiter(1, 1)
	called := 0
	wrapped := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "9.9.9.9:5555"

	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("request 1 status = %d, want 200", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("request 2 status = %d, want 429", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), "rate_limited") {
		t.Errorf("body 429 khong phai JSON hop le: %s", rec2.Body.String())
	}
	if called != 1 {
		t.Errorf("handler bi goi %d lan, want 1", called)
	}
}

// ---------------------------------------------------------------------------
// CA / leaf certificate
// ---------------------------------------------------------------------------

// newTestCA tao Root CA ECDSA P-256 self-signed phuc vu test.
func newTestCA(t *testing.T) *tlspkg.CA {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("sinh key loi: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(20261115),
		Subject:               pkix.Name{CommonName: "B1sTeam Root CA", Organization: []string{"B1sTeam"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("ky root CA loi: %v", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key loi: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	ca, err := tlspkg.LoadCA(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("LoadCA loi: %v", err)
	}
	return ca
}

// TestCALeafForgingSAN kiem tra leaf certificate co dung SAN + hieu luc 397 ngay.
func TestCALeafForgingSAN(t *testing.T) {
	ca := newTestCA(t)

	sans := []string{"api.revenuecat.com", "api.locketcamera.com"}
	ca.SetSANs(sans)

	leaf, err := ca.ForgeLeaf("cdn.locketcamera.com")
	if err != nil {
		t.Fatalf("ForgeLeaf loi: %v", err)
	}
	if len(leaf.Certificate) < 2 {
		t.Fatalf("chu thieu leaf + root CA, nhan %d chung thu", len(leaf.Certificate))
	}

	parsed, err := x509.ParseCertificate(leaf.Certificate[0])
	if err != nil {
		t.Fatalf("parse leaf loi: %v", err)
	}

	got := map[string]bool{}
	for _, n := range parsed.DNSNames {
		got[n] = true
	}
	want := []string{"cdn.locketcamera.com", "api.revenuecat.com", "api.locketcamera.com"}
	for _, w := range want {
		if !got[w] {
			t.Errorf("thieu SAN %q (co %v)", w, parsed.DNSNames)
		}
	}

	// Hieu luc ~397 ngay.
	days := parsed.NotAfter.Sub(parsed.NotBefore).Hours() / 24
	if days < 396 || days > 398 {
		t.Errorf("hieu luc leaf = %.2f ngay, want ~397", days)
	}

	// Chu ky bang Root CA.
	if err := parsed.CheckSignatureFrom(ca.Cert); err != nil {
		t.Errorf("chu ky leaf khong dung Root CA: %v", err)
	}

	// Host rong phai fail.
	if _, err := ca.ForgeLeaf(""); err == nil {
		t.Error("ForgeLeaf voi host rong phai tra loi")
	}
}

// TestCertCache kiem tra cache leaf + khong cache loi.
func TestCertCache(t *testing.T) {
	ca := newTestCA(t)
	cache := tlspkg.NewCertCache(ca, 4, time.Hour)

	first, err := cache.GetOrForge("api.revenuecat.com")
	if err != nil {
		t.Fatalf("GetOrForge loi: %v", err)
	}
	second, err := cache.GetOrForge("api.revenuecat.com")
	if err != nil {
		t.Fatalf("GetOrForge lan 2 loi: %v", err)
	}
	if first != second {
		t.Error("phai dung lai cert da cache")
	}
	if cache.Len() != 1 {
		t.Errorf("cache len = %d, want 1", cache.Len())
	}

	// Loi khong duoc cache.
	if _, err := cache.GetOrForge(""); err == nil {
		t.Error("GetOrForge voi host rong phai tra loi")
	}
	if cache.Len() != 1 {
		t.Errorf("loi bi cache: len = %d, want 1", cache.Len())
	}

	// Day cache -> phai eviction.
	for i := 0; i < 8; i++ {
		if _, err := cache.GetOrForge("host-" + string(rune('a'+i)) + ".example.test"); err != nil {
			t.Fatalf("GetOrForge host moi loi: %v", err)
		}
	}
	if cache.Len() > 4 {
		t.Errorf("cache len = %d, vu qua gioi han 4", cache.Len())
	}
}

// ---------------------------------------------------------------------------
// Config + health endpoint
// ---------------------------------------------------------------------------

// TestAllowList kiem tra allow-list MITM.
func TestAllowList(t *testing.T) {
	cfg := &config.Config{AllowedHosts: config.DefaultSANS}

	if !cfg.IsAllowedHost("api.revenuecat.com") {
		t.Error("api.revenuecat.com phai duoc phep")
	}
	if !cfg.IsAllowedHost("API.REVENUECAT.COM") {
		t.Error("so sanh host phai khong phan biet hoa thuong")
	}
	if cfg.IsAllowedHost("evil.example.com") {
		t.Error("host ngoai danh sach phai bi chan")
	}
	if cfg.IsAllowedHost("") {
		t.Error("host rong phai bi chan")
	}
}

// TestHealthPayload kiem tra JSON health dung format yeu cau.
func TestHealthPayload(t *testing.T) {
	srv := &proxyServer{
		cfg: &config.Config{Version: config.VERSION, Service: config.ServiceName},
		log: newLogger("error"),
	}

	rec := httptest.NewRecorder()
	srv.writeHealth(rec)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := strings.TrimSpace(rec.Body.String())
	want := `{"ok":true,"service":"` + config.ServiceName + `","version":"` + config.VERSION + `"}`
	if body != want {
		t.Errorf("health body =\n%s\nwant\n%s", body, want)
	}
}

// TestBuildMobileConfig kiem tra plist sinh ra co 2 payload dung chuan.
func TestBuildMobileConfig(t *testing.T) {
	ca := newTestCA(t)
	body := buildMobileConfig(ca.RootDER(), "https://doh.b1s.id.vn/fly/dns-query", config.DefaultSANS)

	xml := string(body)
	for _, needle := range []string{
		"com.apple.security.root",
		"com.apple.dnsSettings.managed",
		"https://doh.b1s.id.vn/fly/dns-query",
		"<key>PayloadEnabled</key>",
		"<data>",
	} {
		if !strings.Contains(xml, needle) {
			t.Errorf("mobileconfig thieu %q", needle)
		}
	}

	// Base64 trong <data> phai xong 76 ky tu/dong.
	for _, line := range strings.Split(xml, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "<") {
			continue
		}
		if len(trimmed) > 76 {
			t.Errorf("dong base64 dai %d ky tu (>76)", len(trimmed))
		}
	}
}

func TestDoHGatewayRouting(t *testing.T) {
	cfg := config.Load()
	cfg.VPSIP = "203.0.113.10"
	doh := handler.NewDoHHandler(cfg)

	// 1. Target MITM host -> VPS_IP
	req := httptest.NewRequest(http.MethodGet, "/dns-query?name=api.revenuecat.com&type=A", nil)
	req.Header.Set("Accept", "application/dns-json")
	rec := httptest.NewRecorder()
	doh.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DoH MITM status = %d", rec.Code)
	}
	var ans map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &ans)
	arr, _ := ans["Answer"].([]any)
	if len(arr) == 0 || arr[0].(map[string]any)["data"] != "203.0.113.10" {
		t.Fatalf("expected VPSIP 203.0.113.10, got %v", ans)
	}

	// 2. Ad domain -> 0.0.0.0 sinkhole
	reqAd := httptest.NewRequest(http.MethodGet, "/dns-query?name=pagead2.googlesyndication.com&type=A", nil)
	reqAd.Header.Set("Accept", "application/dns-json")
	recAd := httptest.NewRecorder()
	doh.ServeHTTP(recAd, reqAd)
	var ansAd map[string]any
	_ = json.Unmarshal(recAd.Body.Bytes(), &ansAd)
	arrAd, _ := ansAd["Answer"].([]any)
	if len(arrAd) == 0 || arrAd[0].(map[string]any)["data"] != "0.0.0.0" {
		t.Fatalf("expected sinkhole 0.0.0.0, got %v", ansAd)
	}

	// 3. Auth passthrough must NOT be MITM-allowed
	if cfg.IsAllowedHost("identitytoolkit.googleapis.com") {
		t.Fatal("identitytoolkit.googleapis.com must bypass MITM")
	}
}

func TestSpotifyBitrateAndYouTubeStripping(t *testing.T) {
	// Spotify storage-resolve JSON -> VERY_HIGH + 320000
	spOut := handler.RewriteSpotifyResponse("/storage-resolve/files/audio/interactive/123", []byte(`{"audio_quality":"NORMAL","bitrate":96000,"format":"OGG_VORBIS_96"}`))
	if !strings.Contains(string(spOut), "VERY_HIGH") || !strings.Contains(string(spOut), "320000") {
		t.Fatalf("spotify bitrate override failed: %s", spOut)
	}

	// YouTube /youtubei/v1/player -> strip adPlacements/playerAds/adSlots + backgroundable + PiP
	ytIn := []byte(`{"adPlacements":[{}],"playerAds":[{}],"adSlots":[{}],"playabilityStatus":{"status":"OK"},"videoDetails":{"videoId":"abc"}}`)
	ytOut := handler.RewriteYouTubeResponse("/youtubei/v1/player", ytIn)
	var ytObj map[string]any
	if err := json.Unmarshal(ytOut, &ytObj); err != nil {
		t.Fatalf("yt json invalid: %v", err)
	}
	for _, k := range []string{"adPlacements", "playerAds", "adSlots"} {
		if _, exists := ytObj[k]; exists {
			t.Errorf("key %s was not stripped", k)
		}
	}
	ps := ytObj["playabilityStatus"].(map[string]any)
	bg := ps["backgroundability"].(map[string]any)["backgroundableRenderer"].(map[string]any)
	if bg["backgroundable"] != true {
		t.Errorf("backgroundable != true")
	}
}

func TestRSAWildcardCA(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "RSA Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create ca: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	ca, err := tlspkg.LoadCA(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("LoadCA RSA: %v", err)
	}
	ca.SetWildcardSANs(true)
	ca.SetSANs([]string{"api.locketcamera.com"})
	leaf, err := ca.ForgeLeaf("spclient.wg.spotify.com")
	if err != nil {
		t.Fatalf("ForgeLeaf RSA: %v", err)
	}
	parsed, _ := x509.ParseCertificate(leaf.Certificate[0])
	hasWildcard := false
	for _, s := range parsed.DNSNames {
		if s == "*.locketcamera.com" {
			hasWildcard = true
		}
	}
	if !hasWildcard {
		t.Errorf("missing wildcard SAN *.locketcamera.com in %v", parsed.DNSNames)
	}
}

func TestAikoSchedulerAndVNAppsAndSettings(t *testing.T) {
	// 1. AikoScheduler conn limiting, atomic counters & ring logs
	aiko := handler.NewAikoScheduler(2, 10)
	defer aiko.Close()

	if !aiko.AcquireConn("1.2.3.4", "locket") || !aiko.AcquireConn("1.2.3.4", "locket") {
		t.Fatal("first 2 conns should succeed")
	}
	if aiko.AcquireConn("1.2.3.4", "locket") {
		t.Fatal("3rd concurrent conn for same IP should be rejected")
	}
	aiko.ReleaseConn("1.2.3.4", "locket")
	aiko.RecordTraffic("locket", "1.2.3.4", "POST", "api.locketcamera.com", "/getLatestMoment", 200, 15*time.Millisecond, 512, 2048, "frame-png-2048")
	snap := aiko.SnapshotTelemetry()
	if snap["total_bytes_up"].(int64) != 512 || snap["total_bytes_down"].(int64) != 2048 {
		t.Fatalf("unexpected telemetry counters: %v", snap)
	}
	logs := aiko.RecentLogs("locket", "getLatestMoment", 10)
	if len(logs) != 1 || logs[0].Action != "frame-png-2048" {
		t.Fatalf("unexpected logs: %v", logs)
	}

	// 2. VN Youth Apps VIP rewrites
	winkOut := handler.RewriteVNAppResponse("wink", "/v2/user/vip_info_by_group.json", []byte(`{"data":{"is_vip":false}}`), nil)
	if !strings.Contains(string(winkOut), `"is_vip":true`) {
		t.Fatalf("wink VIP rewrite failed: %s", winkOut)
	}
	b612Out := handler.RewriteVNAppResponse("b612", "/v1/purchase/subscription/subscriber/status", []byte(`{"result":{"vip":false}}`), nil)
	if !strings.Contains(string(b612Out), `"activated":true`) {
		t.Fatalf("b612 VIP rewrite failed: %s", b612Out)
	}

	// 3. JayTeam-style Web Me / Web Con (CTV) settings store
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")
	_ = store.UpsertTenant(handler.CTVTenantConfig{
		TenantID:      "staff_9",
		Domain:        "ctv9.example.com",
		Active:        true,
		BadgeLabel:    "CTV 9 Gold",
		WidgetFrameID: "frame_gold_vip",
	})
	eff := store.EffectiveForHost("ctv9.example.com")
	if eff.BadgeLabel != "CTV 9 Gold" || eff.WidgetFrameID != "frame_gold_vip" {
		t.Fatalf("tenant override failed: %+v", eff)
	}
}

func TestBetaFeatureFlagsDazzRVMapTagMention(t *testing.T) {
	// 1. All 3 flags ON
	on := handler.DefaultLocketSettings().Global
	rcOn, err := handler.InjectFirebaseWithSettings([]byte(`{"entries":{}}`), nil, nil, &on)
	if err != nil {
		t.Fatalf("InjectFirebase ON failed: %v", err)
	}
	var objOn map[string]any
	_ = json.Unmarshal(rcOn, &objOn)
	entriesOn := objOn["entries"].(map[string]any)
	for _, k := range []string{
		"dazz_cam_enabled", "dazz_cam", "camera_filter_free", "all_filters_unlocked",
		"rv_map_enabled", "map_caption_enabled", "review_caption_enabled", "location_overlay_enabled",
		"tag_mention_enabled", "mention_enabled", "tag_friends_enabled", "rollcall_tap_to_tag_enabled", "captions_enabled",
	} {
		if entriesOn[k] != "true" {
			t.Errorf("expected %s=true, got %v", k, entriesOn[k])
		}
	}
	if !strings.Contains(entriesOn["camera_filter_config"].(string), "dazz_35mm") {
		t.Errorf("expected dazz_35mm in camera_filter_config when dazz_cam ON")
	}
	if !strings.Contains(entriesOn["overlay_items"].(string), "caption:review") || !strings.Contains(entriesOn["overlay_items"].(string), "caption:location") {
		t.Errorf("expected caption:review and caption:location in overlay_items when rv_map ON")
	}

	// 2. Toggle all 3 OFF -> dazz_* stripped, flags false, caption:review/location stripped
	off := on
	off.DazzCamEnabled = false
	off.RVMapEnabled = false
	off.TagMentionEnabled = false
	rcOff, err := handler.InjectFirebaseWithSettings([]byte(`{"entries":{}}`), nil, nil, &off)
	if err != nil {
		t.Fatalf("InjectFirebase OFF failed: %v", err)
	}
	var objOff map[string]any
	_ = json.Unmarshal(rcOff, &objOff)
	entriesOff := objOff["entries"].(map[string]any)
	if entriesOff["dazz_cam_enabled"] != "false" || entriesOff["rv_map_enabled"] != "false" || entriesOff["tag_mention_enabled"] != "false" {
		t.Errorf("expected flags false when disabled")
	}
	if strings.Contains(entriesOff["camera_filter_config"].(string), `"dazz_`) {
		t.Errorf("dazz_* presets must be stripped when dazz_cam OFF")
	}
	if strings.Contains(entriesOff["overlay_items"].(string), "caption:review") {
		t.Errorf("caption:review must be stripped when rv_map OFF")
	}
}

func TestLegacyBetaSettingsAndCameraEngineFilters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"global":{"tag_mention_enabled":false}}`), 0600); err != nil {
		t.Fatal(err)
	}
	settings := handler.NewLocketSettingsStore(path)
	flags := settings.GetFeatures("")
	if !flags.DazzCam || !flags.RVMap || flags.TagMention {
		t.Fatalf("missing fields should default on and explicit false should persist: %+v", flags)
	}
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/getFilters" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"camera_engine_only":true,"filterGroups":[],"remoteFilters":[]}`))
	}))
	defer engine.Close()
	srv := &proxyServer{cfg: &config.Config{AIFilterURL: engine.URL + "/generateFilteredImage"}, settings: settings}
	resp := httptest.NewRecorder()
	srv.newStaticHandler().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/locket/getFilters", nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("getFilters status: %d", resp.Code)
	}
	var payload struct {
		EngineField  bool                  `json:"camera_engine_only"`
		CreateLook   bool                  `json:"create_look_button_enabled"`
		SheetFilters []struct{ ID string } `json:"sheet_filters"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	hasDazz, hasAI, hasPTB := false, false, false
	for _, sf := range payload.SheetFilters {
		switch sf.ID {
		case "group_dazz_cam":
			hasDazz = true
		case "group_ai_prompts":
			hasAI = true
		case "group_ptb_4cut":
			hasPTB = true
		}
	}
	if !payload.EngineField || !payload.CreateLook || len(payload.SheetFilters) < 2 ||
		payload.SheetFilters[0].ID != "group_dazz_cam" || !hasDazz || !hasAI || !hasPTB {
		t.Fatalf("unexpected engine catalog: %+v", payload)
	}

	global := settings.Snapshot().Global
	rc, err := handler.InjectFirebaseForUser([]byte(`{"entries":{}}`), nil, nil, &global,
		&handler.GateDecision{AllowedAI: false})
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Entries map[string]any `json:"entries"`
	}
	if err := json.Unmarshal(rc, &config); err != nil {
		t.Fatal(err)
	}
	if config.Entries["camera_filter_ai_enabled"] != "false" ||
		config.Entries["dazz_cam_enabled"] != "true" ||
		!strings.Contains(config.Entries["camera_filter_config"].(string), `"create_look_button_enabled":false`) ||
		strings.Contains(config.Entries["camera_filter_config"].(string), "group_ai_prompts") {
		t.Fatal("restricting AI should remove AI prompts while keeping Dazz Cam")
	}
}

func TestDNSFirebaseFetchIncludesCameraControls(t *testing.T) {
	settings := handler.NewLocketSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	srv := &proxyServer{cfg: &config.Config{}, settings: settings}
	resp := &http.Response{
		Request:    httptest.NewRequest(http.MethodPost, "https://firebaseremoteconfig.googleapis.com/v1/projects/test/namespaces/firebase:fetch", nil),
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"state":"NO_CHANGE","templateVersion":"42"}`)),
	}
	if err := srv.modify(resp); err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var config struct {
		State           string            `json:"state"`
		TemplateVersion string            `json:"templateVersion"`
		Entries         map[string]string `json:"entries"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
		t.Fatal(err)
	}
	if config.TemplateVersion != "42" || resp.Header.Get("ETag") == "" {
		t.Fatalf("missing Firebase activation metadata: template version %q, ETag %q", config.TemplateVersion, resp.Header.Get("ETag"))
	}
	var camera struct {
		ShowFilter   bool `json:"show_filter_button"`
		CreateLook   bool `json:"create_look_button_enabled"`
		SheetEnabled bool `json:"sheet_enabled"`
		Generate     bool `json:"custom_filter_generation_enabled"`
	}
	if err := json.Unmarshal([]byte(config.Entries["camera_filter_config"]), &camera); err != nil {
		t.Fatal(err)
	}
	if config.State != "UPDATE" || config.Entries["show_filter_button"] != "true" ||
		config.Entries["create_look_enabled"] != "true" || config.Entries["ai_looks_enabled"] != "true" ||
		!camera.ShowFilter || !camera.CreateLook || !camera.SheetEnabled || !camera.Generate {
		t.Fatalf("expected active camera controls in Firebase update, got state %q and controls %+v", config.State, camera)
	}
}

func TestAdminAuthFailClosedEmptySecret(t *testing.T) {
	srv := &proxyServer{
		cfg: &config.Config{
			Service:        "test-svc",
			Version:        "1.0.0",
			AdminAPISecret: "",
		},
	}
	h := srv.newStaticHandler()

	for _, path := range []string{"/admin/api/logs", "/admin/api/features", "/admin/api/locket-settings"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Admin-Key", "any-key")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s expected 503 when ADMIN_API_SECRET is empty, got %d (%s)", path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "admin_api_disabled_missing_secret") {
			t.Fatalf("%s unexpected body: %s", path, rec.Body.String())
		}
	}
}

func TestAdminAuthRejectsMissingOrWrongKey(t *testing.T) {
	srv := &proxyServer{
		cfg: &config.Config{
			Service:        "test-svc",
			Version:        "1.0.0",
			AdminAPISecret: "super-secret-admin-key",
		},
	}
	h := srv.newStaticHandler()

	cases := []struct {
		name   string
		header string
		value  string
	}{
		{name: "missing_header"},
		{name: "wrong_x_admin_key", header: "X-Admin-Key", value: "wrong-key"},
		{name: "wrong_bearer", header: "Authorization", value: "Bearer wrong-key"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/api/logs", nil)
			if tc.header != "" {
				req.Header.Set(tc.header, tc.value)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s expected 401, got %d (%s)", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminAuthAllowsValidKey(t *testing.T) {
	srv := &proxyServer{
		cfg: &config.Config{
			Service:        "test-svc",
			Version:        "1.0.0",
			AdminAPISecret: "super-secret-admin-key",
		},
	}
	h := srv.newStaticHandler()

	cases := []struct {
		name   string
		header string
		value  string
	}{
		{name: "x_admin_key", header: "X-Admin-Key", value: "super-secret-admin-key"},
		{name: "bearer_token", header: "Authorization", value: "Bearer super-secret-admin-key"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/api/logs", nil)
			req.Header.Set(tc.header, tc.value)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("%s expected 200, got %d (%s)", tc.name, rec.Code, rec.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("%s invalid json response: %v", tc.name, err)
			}
			if ok, _ := body["ok"].(bool); !ok {
				t.Fatalf("%s expected ok=true, got %v", tc.name, body)
			}
		})
	}
}

func TestCKeyAdminControlAndMasking(t *testing.T) {
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")
	srv := &proxyServer{
		cfg:      &config.Config{Service: "test-svc", Version: "1.0.0", AdminAPISecret: "sec-123"},
		settings: store,
	}
	h := srv.newStaticHandler()

	// 1. Save raw CKey secret via POST /admin/api/ckey
	payload := `{"enabled":true,"api_key":"sk-live-secret-998877","model":"wowztools/Nano-Banana-2","reset_mode":"daily_00","daily_limit":40}`
	req := httptest.NewRequest(http.MethodPost, "/admin/api/ckey", strings.NewReader(payload))
	req.Header.Set("X-Admin-Key", "sec-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /admin/api/ckey expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "sk-live-secret-998877") {
		t.Fatalf("POST /admin/api/ckey leaked raw key in response: %s", rec.Body.String())
	}

	// 2. GET /admin/api/locket-settings must also mask the stored CKey
	reqGet := httptest.NewRequest(http.MethodGet, "/admin/api/locket-settings", nil)
	reqGet.Header.Set("X-Admin-Key", "sec-123")
	recGet := httptest.NewRecorder()
	h.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET /admin/api/locket-settings expected 200, got %d", recGet.Code)
	}
	if strings.Contains(recGet.Body.String(), "sk-live-secret-998877") {
		t.Fatalf("GET /admin/api/locket-settings leaked raw CKey secret")
	}
}

func TestBulkCustomerPartnerAndAIPromptsMultiActions(t *testing.T) {
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")
	srv := &proxyServer{
		cfg:      &config.Config{Service: "test-svc", Version: "1.0.0", AdminAPISecret: "sec-123"},
		settings: store,
	}
	h := srv.newStaticHandler()

	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Admin-Key", "sec-123")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	// Provision two customers
	if w := call(http.MethodPost, "/admin/api/customers", `{"customer_id":"c1","username":"alice","active":true,"ai_enabled":true,"ai_limit":10}`); w.Code != 200 {
		t.Fatalf("create c1 failed: %d", w.Code)
	}
	if w := call(http.MethodPost, "/admin/api/customers", `{"customer_id":"c2","username":"bob","active":false,"ai_enabled":true,"ai_limit":20}`); w.Code != 200 {
		t.Fatalf("create c2 failed: %d", w.Code)
	}

	// Bulk add +50 AI quota and enable_dns on both
	if w := call(http.MethodPost, "/admin/api/customers/bulk", `{"action":"add_ai_quota","ids":["c1","c2"],"delta":50}`); w.Code != 200 {
		t.Fatalf("bulk add_ai_quota failed: %d", w.Code)
	}
	if w := call(http.MethodPost, "/admin/api/customers/bulk", `{"action":"enable_dns","ids":["c1","c2"]}`); w.Code != 200 {
		t.Fatalf("bulk enable_dns failed: %d", w.Code)
	}
	for _, c := range store.ListCustomers() {
		if !c.Active || c.AILimit < 60 {
			t.Fatalf("unexpected customer state after bulk: %+v", c)
		}
	}

	// Check 42 curated AI prompts endpoint & toggle
	wPrompts := call(http.MethodGet, "/admin/api/ai-prompts", "")
	if wPrompts.Code != 200 || !strings.Contains(wPrompts.Body.String(), `"count":42`) {
		t.Fatalf("expected 42 curated AI prompts, got %d: %s", wPrompts.Code, wPrompts.Body.String())
	}

	// Check RC injection includes curated AI prompt filters when AICameraEnabled=true
	on := handler.DefaultLocketSettings().Global
	rc, err := handler.InjectFirebaseWithSettings([]byte(`{"entries":{}}`), nil, nil, &on)
	if err != nil {
		t.Fatalf("InjectFirebaseWithSettings failed: %v", err)
	}
	if !strings.Contains(string(rc), "ai_natural_window") || !strings.Contains(string(rc), "group_ai_prompts") {
		t.Fatalf("expected ai_natural_window and group_ai_prompts in RC camera_filter_config")
	}
}

func TestAikoShieldAndDoHTenantBinder(t *testing.T) {
	// 1. AikoShield auto-bans flooder IP after strike threshold
	shield := handler.NewAikoShield(100, 3, 2*time.Minute)
	defer shield.Close()

	if ok, _ := shield.Allow("203.0.113.5", 10); !ok {
		t.Fatal("fresh IP should be allowed")
	}
	shield.RecordStrike("203.0.113.5", "rate_flood")
	shield.RecordStrike("203.0.113.5", "rate_flood")
	banned := shield.RecordStrike("203.0.113.5", "rate_flood")
	if !banned {
		t.Fatal("expected IP to be auto-banned on 3rd strike")
	}
	if ok, reason := shield.Allow("203.0.113.5", 10); ok || reason != "aiko_ip_banned" {
		t.Fatalf("expected banned IP rejection, got ok=%v reason=%s", ok, reason)
	}
	shield.UnbanIP("203.0.113.5")
	if ok, _ := shield.Allow("203.0.113.5", 10); !ok {
		t.Fatal("unbanned IP should be allowed again")
	}

	// 2. DoH TenantSessionBinder binds ClientIP from scoped DoH path /dns-query/<tenant>
	binder := handler.NewTenantSessionBinder(5 * time.Minute)
	doh := handler.NewDoHHandler(config.Load())
	doh.Binder = binder

	req := httptest.NewRequest(http.MethodGet, "/dns-query/pk_partner_1?name=api.revenuecat.com&type=A", nil)
	req.RemoteAddr = "198.51.100.42:54321"
	rec := httptest.NewRecorder()
	doh.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DoH request failed: %d", rec.Code)
	}
	if got := binder.Lookup("198.51.100.42"); got != "pk_partner_1" {
		t.Fatalf("expected bound tenant pk_partner_1, got %q", got)
	}
}

func TestTopupCreditsAndPartnerOpenAPI(t *testing.T) {
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")
	shield := handler.NewAikoShield(100, 10, time.Minute)
	defer shield.Close()
	srv := &proxyServer{
		cfg:      &config.Config{Service: "test-svc", Version: "1.0.0", AdminAPISecret: "sec-123", PublicBaseURL: "https://locket.test"},
		settings: store,
		shield:   shield,
	}
	h := srv.newStaticHandler()

	// 1. Create a Partner Key via Admin API
	pk, err := store.UpsertPartnerKey(handler.PartnerAPIKey{
		KeyID:    "pk_bot1",
		Partner:  "TeleBot CTV",
		Token:    "kg_sec_bot_test_token",
		Active:   true,
		QuotaMax: 5,
	})
	if err != nil {
		t.Fatalf("UpsertPartnerKey failed: %v", err)
	}

	// 2. Partner creates a customer independently via Open API v1
	rProv := httptest.NewRequest(http.MethodPost, "/api/v1/partner/customers", strings.NewReader(`{"username":"khach_bot","plan_name":"VIP 1Y","ai_limit":10}`))
	rProv.Header.Set("X-Partner-Key", pk.Token)
	wProv := httptest.NewRecorder()
	h.ServeHTTP(wProv, rProv)
	if wProv.Code != http.StatusOK || !strings.Contains(wProv.Body.String(), "khach_bot") {
		t.Fatalf("partner provision failed: %d %s", wProv.Code, wProv.Body.String())
	}

	// 3. Customer topups 50 AI shots via public /api/topup/orders + PayOS webhook HMAC
	g := store.Snapshot().Global
	g.PaymentConfig.PayOSChecksumKey = "payos_test_checksum_key"
	_ = store.UpdateGlobal(g)

	rOrd := httptest.NewRequest(http.MethodPost, "/api/topup/orders", strings.NewReader(`{"username":"khach_bot","package_id":"pack_50"}`))
	wOrd := httptest.NewRecorder()
	h.ServeHTTP(wOrd, rOrd)
	if wOrd.Code != http.StatusOK {
		t.Fatalf("create topup order failed: %d %s", wOrd.Code, wOrd.Body.String())
	}
	var ordResp struct {
		OK    bool                     `json:"ok"`
		Order handler.TopupOrderRecord `json:"order"`
	}
	_ = json.Unmarshal(wOrd.Body.Bytes(), &ordResp)
	if ordResp.Order.OrderCode == "" || ordResp.Order.Shots != 50 {
		t.Fatalf("unexpected topup order: %+v", ordResp.Order)
	}

	// 4. Approve topup order via Admin Credits API (simulating confirmed payment) and verify AI quota increased (10 + 50 = 60)
	if _, err := store.ApproveTopupOrder(ordResp.Order.OrderCode, "PAY_REF_1", ordResp.Order.AmountVND); err != nil {
		t.Fatalf("ApproveTopupOrder failed: %v", err)
	}
	view := store.GetCustomerCreditView("khach_bot")
	if view["ai_limit"] != 60 {
		t.Fatalf("expected updated ai_limit=60 after pack_50 topup, got %v", view)
	}
	if ok, reason := store.CheckAndConsumeAICredit("khach_bot", "pk_bot1"); !ok {
		t.Fatalf("expected CheckAndConsumeAICredit allowed, got %s", reason)
	}
}

func TestStrictMasterVsWebConCKeyIsolation(t *testing.T) {
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")

	// Enable Web Me CKey with 100 daily limit
	g := store.Snapshot().Global
	g.CKey.Enabled = true
	g.CKey.APIKey = "sk-master-key-001"
	g.CKey.DailyLimit = 100
	if err := store.UpdateGlobal(g); err != nil {
		t.Fatalf("UpdateGlobal failed: %v", err)
	}

	// Create Web Con without CKey -> must refuse AI credit (never fall back to Web Me)
	if err := store.UpsertTenant(handler.CTVTenantConfig{
		TenantID:     "ctv_nokey",
		Name:         "CTV No Key",
		Active:       true,
		AIDailyQuota: 10,
	}); err != nil {
		t.Fatalf("UpsertTenant ctv_nokey failed: %v", err)
	}
	if ok, reason := store.CheckAndConsumeAICredit("anon_user", "ctv_nokey"); ok || reason != "tenant_ckey_missing" {
		t.Fatalf("expected tenant_ckey_missing when Web Con has no CKey, got ok=%v reason=%q", ok, reason)
	}

	// Create Web Con WITH its own CKey -> must deduct ONLY Web Con counters, leaving Web Me at 0
	ckOn := true
	if err := store.UpsertTenant(handler.CTVTenantConfig{
		TenantID:      "ctv_shop1",
		Name:          "CTV Shop 1",
		Active:        true,
		AIDailyQuota:  5,
		CKeyEnabled:   &ckOn,
		CKeyAPIKey:    "sk-ctv-shop1-key",
		CKeyResetMode: "daily_00",
	}); err != nil {
		t.Fatalf("UpsertTenant ctv_shop1 failed: %v", err)
	}

	if ok, reason := store.CheckAndConsumeAICredit("cust_shop1", "ctv_shop1"); !ok {
		t.Fatalf("expected Web Con AI credit allowed, got %s", reason)
	}
	snapAfterWebCon := store.Snapshot()
	if snapAfterWebCon.Global.CKey.TotalAIShots != 0 || snapAfterWebCon.Global.CKey.TodayAIShots != 0 {
		t.Fatalf("Web Con shot leaked into Web Me counters: %+v", snapAfterWebCon.Global.CKey)
	}
	if snapAfterWebCon.Tenants["ctv_shop1"].CKeyTotalShots != 1 || snapAfterWebCon.Tenants["ctv_shop1"].CKeyTodayShots != 1 {
		t.Fatalf("expected Web Con shots=1, got %+v", snapAfterWebCon.Tenants["ctv_shop1"])
	}

	// Web Me customer deducts ONLY Web Me counters, leaving Web Con untouched at 1
	if ok, reason := store.CheckAndConsumeAICredit("cust_master", "master"); !ok {
		t.Fatalf("expected Web Me AI credit allowed, got %s", reason)
	}
	snapFinal := store.Snapshot()
	if snapFinal.Global.CKey.TotalAIShots != 1 || snapFinal.Tenants["ctv_shop1"].CKeyTotalShots != 1 {
		t.Fatalf("expected isolated counters (master=1, ctv_shop1=1), got master=%d ctv=%d",
			snapFinal.Global.CKey.TotalAIShots, snapFinal.Tenants["ctv_shop1"].CKeyTotalShots)
	}
}

func TestJayTeamUserGateAndWelcomePopup(t *testing.T) {
	store := handler.NewLocketSettingsStore(t.TempDir() + "/settings.json")
	shield := handler.NewAikoShield(100, 10, time.Minute)
	defer shield.Close()
	srv := &proxyServer{
		cfg:      &config.Config{Service: "test-svc", Version: "1.0.0", AdminAPISecret: "sec-123"},
		settings: store,
		shield:   shield,
	}
	h := srv.newStaticHandler()

	// 1. Admin sets per-user setgate with custom welcome popup + badge via /admin/api/user-gates
	req := httptest.NewRequest(http.MethodPost, "/admin/api/user-gates", strings.NewReader(`{
		"user_key":"@vip_jay",
		"tenant_id":"master",
		"mode":"block_ai",
		"custom_badge_label":"JayTeam VIP",
		"welcome_enabled":true,
		"welcome_tag_pill":"JAYTEAM VIP",
		"welcome_title":"Chào VIP Jay",
		"welcome_body":"Đã kích hoạt cấu hình riêng.",
		"welcome_button_text":"Bắt đầu",
		"welcome_banner_url":"https://cdn.example.com/vip.png"
	}`))
	req.Header.Set("X-Admin-Key", "sec-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /admin/api/user-gates failed: %d %s", rec.Code, rec.Body.String())
	}

	gate := store.ResolveUserGate("@vip_jay", "master")
	if !gate.AllowedGold || gate.AllowedAI || gate.GateBlocked {
		t.Fatalf("unexpected block_ai gate decision: %+v", gate)
	}
	if gate.CustomBadgeLabel != "JayTeam VIP" || gate.Popup == nil || gate.Popup.Title != "Chào VIP Jay" {
		t.Fatalf("expected custom badge & popup override, got %+v", gate)
	}

	// Verify RewriteLocketAPIForUser applies custom badge
	snapGlobal := store.Snapshot().Global
	apiOut := handler.RewriteLocketAPIForUser([]byte(`{"result":{"uid":"u1"}}`), &snapGlobal, &gate)
	if !strings.Contains(string(apiOut), "JayTeam VIP") {
		t.Fatalf("expected custom badge in Locket API output, got %s", string(apiOut))
	}

	// Verify InjectFirebaseForUser applies custom welcome popup & disables AI filter flags
	fbIn := []byte(`{"entries":{"cache_ttl_seconds":"3600"},"state":"UPDATE"}`)
	fbOut, err := handler.InjectFirebaseForUser(fbIn, nil, nil, &snapGlobal, &gate)
	if err != nil {
		t.Fatalf("InjectFirebaseForUser failed: %v", err)
	}
	fbStr := string(fbOut)
	if !strings.Contains(fbStr, "Chào VIP Jay") || !strings.Contains(fbStr, `"ai_filters_enabled":"false"`) {
		t.Fatalf("expected custom welcome & ai_filters_enabled=false, got %s", fbStr)
	}

	// 2. Global whitelist_only blocks unknown user while bulk setgate allows batch update
	if err := store.SetGlobalGate("whitelist_only", "Cần kích hoạt từ admin"); err != nil {
		t.Fatalf("SetGlobalGate failed: %v", err)
	}
	stranger := store.ResolveUserGate("unknown_user_99", "master")
	if !stranger.GateBlocked || stranger.AllowedGold {
		t.Fatalf("expected unknown user blocked under whitelist_only, got %+v", stranger)
	}
	allowedVIP := store.ResolveUserGate("vip_jay", "master")
	if allowedVIP.GateBlocked {
		t.Fatalf("expected whitelisted user allowed under whitelist_only, got %+v", allowedVIP)
	}

	if n, err := store.BulkUserGateAction("blocked", []string{"vip_jay"}, ""); err != nil || n != 1 {
		t.Fatalf("BulkUserGateAction blocked failed: n=%d err=%v", n, err)
	}
	blockedVIP := store.ResolveUserGate("vip_jay", "master")
	if !blockedVIP.GateBlocked || blockedVIP.AllowedGold {
		t.Fatalf("expected vip_jay blocked after bulk action, got %+v", blockedVIP)
	}
}

func TestSoundCloudProxyPassthroughAndConfigRewrite(t *testing.T) {
	settings := handler.NewLocketSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	srv := &proxyServer{cfg: &config.Config{}, settings: settings}

	// 1. /media/.../stream/... must route through zero-copy media lane and direct() must keep cache/encoding headers
	mediaReq := httptest.NewRequest(http.MethodGet, "https://api-mobile.soundcloud.com/media/soundcloud:tracks:1/uuid/stream/hls", nil)
	mediaReq.Header.Set("Accept-Encoding", "gzip, br")
	mediaReq.Header.Set("If-None-Match", `"etag-1"`)
	if !isMediaUploadOrStream("api-mobile.soundcloud.com", mediaReq) {
		t.Fatal("soundcloud /media stream must route to zero-copy media lane")
	}
	srv.direct(mediaReq)
	if mediaReq.Header.Get("Accept-Encoding") != "gzip, br" || mediaReq.Header.Get("If-None-Match") != `"etag-1"` {
		t.Fatalf("direct() must preserve headers on non-config SoundCloud path, got %+v", mediaReq.Header)
	}

	// 2. 204 No Content and 401 empty responses must stay empty (never turned into "{}")
	resp204 := &http.Response{
		Request:    httptest.NewRequest(http.MethodPost, "https://api-mobile.soundcloud.com/me/play-history/tracks", nil),
		StatusCode: http.StatusNoContent,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("")),
	}
	if err := srv.modify(resp204); err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(resp204.Body); len(b) != 0 || resp204.Header.Get("Content-Length") != "" {
		t.Fatalf("204 response corrupted: body=%q len=%q", b, resp204.Header.Get("Content-Length"))
	}

	resp401 := &http.Response{
		Request:    httptest.NewRequest(http.MethodGet, "https://api-mobile.soundcloud.com/configuration/ios", nil),
		StatusCode: http.StatusUnauthorized,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("")),
	}
	if err := srv.modify(resp401); err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(resp401.Body); len(b) != 0 {
		t.Fatalf("401 empty response corrupted: body=%q", b)
	}

	// 3. 200 /configuration/ios strips cache on request and mutates plan/features cleanly
	cfgReq := httptest.NewRequest(http.MethodGet, "https://api-mobile.soundcloud.com/configuration/ios", nil)
	cfgReq.Header.Set("If-None-Match", `"old-etag"`)
	srv.direct(cfgReq)
	if cfgReq.Header.Get("If-None-Match") != "" {
		t.Fatal("direct() should strip If-None-Match on /configuration/ios")
	}

	respCfg := &http.Response{
		Request:    cfgReq,
		StatusCode: http.StatusOK,
		Header:     http.Header{"ETag": []string{`"upstream-etag"`}},
		Body:       io.NopCloser(strings.NewReader(`{"plan":{"id":"free","plan_name":"Free"},"features":[{"name":"no_audio_ads","enabled":false,"plans":["mid_tier","high_tier"]},{"name":"hq_audio","enabled":false,"plans":["high_tier"]}]}`)),
	}
	if err := srv.modify(respCfg); err != nil {
		t.Fatal(err)
	}
	defer respCfg.Body.Close()
	if respCfg.Header.Get("ETag") != "" || respCfg.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("expected ETag cleared and Cache-Control no-store on rewritten config, got %+v", respCfg.Header)
	}
	var cfgOut struct {
		Plan     map[string]any   `json:"plan"`
		Features []map[string]any `json:"features"`
	}
	if err := json.NewDecoder(respCfg.Body).Decode(&cfgOut); err != nil {
		t.Fatalf("decode modified /configuration/ios failed: %v", err)
	}
	if cfgOut.Plan["id"] != "mid_tier" {
		t.Fatalf("expected mid_tier plan, got %+v", cfgOut.Plan)
	}
}

func TestDuolingoMaxAndMeituAdStripping(t *testing.T) {
	for _, host := range []string{"ios-api-2.duolingo.com", "ios-api-cf.duolingo.com", "excess.duolingo.com", "goals-api.duolingo.com"} {
		if got := handler.VNAppHostMatch(host); got != "duolingo" {
			t.Fatalf("expected VNAppHostMatch(%q)=duolingo, got %q", host, got)
		}
	}
	if got := handler.VNAppHostMatch("www.duolingo.com"); got != "" {
		t.Fatalf("www.duolingo.com must bypass MITM, got %q", got)
	}
	if handler.IsVNAppMutateEndpoint("duolingo", "/2023-05-23/users/12345/shop-items") {
		t.Fatal("duolingo /shop-items must pass through untouched")
	}

	userOut := handler.RewriteVNAppResponse("duolingo", "/2023-05-23/users/12345", []byte(`{"id":12345,"username":"hocvien","hasPlus":false,"subscriberLevel":"FREE","shopItems":[{"id":"streak_freeze"}],"trackingProperties":{}}`), nil)
	var userParsed struct {
		HasPlus            bool             `json:"hasPlus"`
		SubscriberLevel    string           `json:"subscriberLevel"`
		ShopItems          []map[string]any `json:"shopItems"`
		TrackingProperties map[string]any   `json:"trackingProperties"`
	}
	if err := json.Unmarshal(userOut, &userParsed); err != nil {
		t.Fatalf("unmarshal duolingo user failed: %v (%s)", err, userOut)
	}
	if !userParsed.HasPlus || userParsed.SubscriberLevel != "GOLD" {
		t.Fatalf("expected Duolingo Max GOLD + hasPlus=true, got %+v", userParsed)
	}
	if userParsed.TrackingProperties["has_item_gold_subscription"] != true ||
		userParsed.TrackingProperties["has_item_immersive_subscription"] != true ||
		userParsed.TrackingProperties["has_item_max_subscription"] != true {
		t.Fatalf("missing Duolingo Max trackingProperties: %+v", userParsed.TrackingProperties)
	}
	foundGold := false
	for _, item := range userParsed.ShopItems {
		if item["id"] == "gold_subscription" {
			foundGold = true
		}
	}
	if !foundGold || len(userParsed.ShopItems) < 2 {
		t.Fatalf("expected gold_subscription merged while keeping existing items: %+v", userParsed.ShopItems)
	}

	batchIn := []byte(`{"responses":[{"body":"{\"id\":99,\"subscriberLevel\":\"PREMIUM\",\"shopItems\":[],\"trackingProperties\":{}}","headers":{"etag":"\"v1\""}},{"body":"","status":304}]}`)
	batchOut := handler.RewriteVNAppResponse("duolingo", "/2023-05-23/batch", batchIn, nil)
	var batchParsed struct {
		Responses []struct {
			Body    string         `json:"body"`
			Headers map[string]any `json:"headers"`
		} `json:"responses"`
	}
	if err := json.Unmarshal(batchOut, &batchParsed); err != nil {
		t.Fatalf("unmarshal duolingo /batch failed: %v (%s)", err, batchOut)
	}
	if !strings.Contains(batchParsed.Responses[0].Body, `"GOLD"`) || !strings.Contains(batchParsed.Responses[0].Body, `gold_subscription`) {
		t.Fatalf("expected batch sub-response upgraded to GOLD: %s", batchParsed.Responses[0].Body)
	}
	if _, hasEtag := batchParsed.Responses[0].Headers["etag"]; hasEtag {
		t.Fatalf("expected sub-response etag stripped from batch headers: %+v", batchParsed.Responses[0].Headers)
	}

	featOut := handler.RewriteVNAppResponse("duolingo", "/2023-05-23/available-features", []byte(`{"subscriptionFeatures":[],"purchasableFeatures":[]}`), nil)
	for _, f := range []string{"EXPLAIN_MY_ANSWER", "ROLEPLAY", "CHAT_TUTORS", "VIDEO_CALL_IN_PATH", "VIDEO_CALL_IN_PRACTICE_HUB"} {
		if !strings.Contains(string(featOut), f) {
			t.Fatalf("duolingo available-features missing %s: %s", f, featOut)
		}
	}
	lvlOut := handler.RewriteVNAppResponse("duolingo", "/2023-05-23/subscriberLevel", []byte(`{"subscriberLevel":"FREE"}`), nil)
	if !strings.Contains(string(lvlOut), `"GOLD"`) {
		t.Fatalf("duolingo subscriberLevel expected GOLD, got %s", lvlOut)
	}

	batchReq := httptest.NewRequest(http.MethodPost, "https://ios-api-2.duolingo.com/2023-05-23/batch", strings.NewReader(`{"requests":[{"url":"/2023-05-23/users/1","headers":{"If-None-Match":"\"stale\""}}]}`))
	batchReq.Header.Set("If-None-Match", `"outer-stale"`)
	srv := &proxyServer{cfg: &config.Config{}, settings: handler.NewLocketSettingsStore(filepath.Join(t.TempDir(), "settings.json"))}
	srv.direct(batchReq)
	rewrittenBatchReqBody, _ := io.ReadAll(batchReq.Body)
	if strings.Contains(string(rewrittenBatchReqBody), "If-None-Match") || batchReq.Header.Get("If-None-Match") != "" {
		t.Fatalf("expected Duolingo /batch If-None-Match stripped, got reqHdr=%+v body=%s", batchReq.Header, rewrittenBatchReqBody)
	}

	if got := handler.VNAppHostMatch("api.posters.meitu.com"); got != "meitu" {
		t.Fatalf("expected api.posters.meitu.com -> meitu, got %q", got)
	}
	homeOut := handler.RewriteVNAppResponse("meitu", "/v1/home/home.json", []byte(`{"code":0,"data":{"banner":{"id":1},"ad_list":[{"id":"ad1"}],"show_ad":true,"items":["keep"]}}`), nil)
	if strings.Contains(string(homeOut), `"banner"`) || strings.Contains(string(homeOut), `"ad1"`) || !strings.Contains(string(homeOut), `"show_ad":false`) || !strings.Contains(string(homeOut), `"keep"`) {
		t.Fatalf("meitu /home/home.json ad stripping failed: %s", homeOut)
	}
	vipShowOut := handler.RewriteVNAppResponse("meitu", "/v1/vip/vip_show.json", []byte(`{"code":0,"data":{}}`), nil)
	if !strings.Contains(string(vipShowOut), `"vip_type":101`) || !strings.Contains(string(vipShowOut), `"is_vip":true`) {
		t.Fatalf("meitu /vip/vip_show.json SVIP rewrite failed: %s", vipShowOut)
	}

	aiko := handler.NewAikoScheduler(10, 50)
	defer aiko.Close()
	srvMITM := &proxyServer{
		cfg:         config.Load(),
		aiko:        aiko,
		mitmLimiter: handler.NewLimiter(100, 60),
		settings:    handler.NewLocketSettingsStore(filepath.Join(t.TempDir(), "s2.json")),
	}
	adRec := httptest.NewRecorder()
	adReq := httptest.NewRequest(http.MethodGet, "https://api.xiuxiu.meitu.com/v1/ad/splash_ad.json", nil)
	adReq.Host = "api.xiuxiu.meitu.com"
	srvMITM.handleMITM(adRec, adReq)
	if adRec.Code != http.StatusOK || !strings.Contains(adRec.Body.String(), `"code":0`) {
		t.Fatalf("expected Meitu ad short-circuit 200, got %d %s", adRec.Code, adRec.Body.String())
	}

	cfg := config.Load()
	matchDomains := cfg.DoHMatchDomains()
	hasDomain := func(target string) bool {
		for _, d := range matchDomains {
			if d == target {
				return true
			}
		}
		return false
	}
	for _, d := range []string{"wink.com", "duolingo.com", "pagead2.googlesyndication.com", "api-sub.meitu.com", "api-sub-backup.meitu.com", "kinemasters.com", "kinemaster.com", "us-central1-alight-creative.cloudfunctions.net"} {
		if !hasDomain(d) {
			t.Fatalf("DoHMatchDomains missing %q", d)
		}
	}
	for _, excluded := range []string{"xiuxiu.meitu.com", "api.xiuxiu.meitu.com", "api.posters.meitu.com", "adui.tg.meitu.com", "mdc.meitustat.com"} {
		if hasDomain(excluded) {
			t.Fatalf("DoHMatchDomains must NOT intercept/sinkhole pinned Meitu host %q", excluded)
		}
		if cfg.IsAllowedHost(excluded) || cfg.IsAdSinkholeHost(excluded) {
			t.Fatalf("Meitu host %q must bypass MITM and AdSinkhole", excluded)
		}
	}
	for _, d := range matchDomains {
		if strings.HasPrefix(d, "*.") {
			t.Fatalf("DoHMatchDomains must strip *. for iOS SupplementalMatchDomains, got %q", d)
		}
	}
	for _, h := range []string{"api-account.kinemasters.com", "api-assetstore.kinemasters.com", "api.kinemaster.com", "us-central1-alight-creative.cloudfunctions.net", "europe-west1-alight-creative.cloudfunctions.net", "buy.itunes.apple.com", "api-sub.meitu.com", "api-sub-backup.meitu.com"} {
		if !cfg.IsAllowedHost(h) {
			t.Fatalf("expected IsAllowedHost(%q)=true", h)
		}
	}
	if cfg.IsAdSinkholeHost("xximg1.meitudata.com") {
		t.Fatal("Meitu media CDN xximg1.meitudata.com must not be sinkholed")
	}
}
