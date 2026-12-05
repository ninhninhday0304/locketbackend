package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRewriteWinkResponse(t *testing.T) {
	in := []byte(`{"code":0,"data":{"is_vip":false,"vip_type":0,"in_trial_period":true}}`)
	out := RewriteWinkResponse("/v2/user/vip_info_by_group.json", in)

	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := parsed["data"].(map[string]any)
	if !ok {
		t.Fatalf("missing data object: %s", out)
	}
	if data["is_vip"] != true {
		t.Fatalf("expected is_vip=true, got %v", data["is_vip"])
	}
	if int64(data["expire_date"].(float64)) != winkExpireMS {
		t.Fatalf("unexpected expire_date: %v", data["expire_date"])
	}

	untouched := RewriteWinkResponse("/v2/user/profile.json", in)
	if string(untouched) != string(in) {
		t.Fatalf("non-vip_info endpoint should pass through untouched")
	}
}

func TestIsAllowedHostStrictWinkOnly(t *testing.T) {
	cfg := LoadConfig()
	if !cfg.IsAllowedHost("api-sub.meitu.com") {
		t.Fatal("api-sub.meitu.com must be allowed")
	}
	if !cfg.IsAllowedHost("API-SUB.MEITU.COM:443") {
		t.Fatal("normalized api-sub.meitu.com must be allowed")
	}
	for _, other := range []string{
		"api.locketcamera.com",
		"api.revenuecat.com",
		"h5.xiuxiu.meitu.com",
		"api.xiuxiu.meitu.com",
		"user-kaji-api.b612kaji.com",
		"spclient.wg.spotify.com",
		"youtubei.googleapis.com",
	} {
		if cfg.IsAllowedHost(other) {
			t.Fatalf("non-wink host %q must be rejected", other)
		}
	}
}

func TestDoHJSONRoutesOnlyWink(t *testing.T) {
	cfg := &Config{
		VPSIP:        "198.51.100.42",
		AllowedHosts: []string{"api-sub.meitu.com"},
	}
	doh := NewDoHHandler(cfg)

	req := httptest.NewRequest(http.MethodGet, "/dns-query?name=api-sub.meitu.com&type=A", nil)
	rec := httptest.NewRecorder()
	doh.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "198.51.100.42") {
		t.Fatalf("expected VPS_IP in DoH answer: %s", rec.Body.String())
	}
}

func TestBuildWinkMobileConfigAndCertForge(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "Wink Test CA"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	ca := &CA{Cert: parsed, Key: key}
	ca.SetSANs([]string{"api-sub.meitu.com"})

	leaf, err := ca.ForgeLeaf("api-sub.meitu.com")
	if err != nil {
		t.Fatalf("ForgeLeaf failed: %v", err)
	}
	if len(leaf.Leaf.DNSNames) != 1 || leaf.Leaf.DNSNames[0] != "api-sub.meitu.com" {
		t.Fatalf("unexpected leaf SANs: %v", leaf.Leaf.DNSNames)
	}

	mc := string(buildWinkMobileConfig(ca.RootDER(), "https://wink.example.com/dns-query", []string{"api-sub.meitu.com"}))
	if !strings.Contains(mc, "api-sub.meitu.com") || strings.Contains(mc, "locketcamera") {
		t.Fatalf("mobileconfig must contain only Wink host: %s", mc)
	}
}
