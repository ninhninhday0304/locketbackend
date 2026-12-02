// Package config holds runtime configuration for the self-hosted VPS Hybrid MITM Proxy,
// DoH Gateway, Frame Compositor, Spotify/YouTube Mutator, and AI Filter Bridge.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const VERSION = "5.0.0-vps"
const ServiceName = "locket-vps-gateway"

// DefaultSANS lists the exact target hosts allowed for TLS MITM interception.
// Auth/Identity hosts are intentionally excluded so Firebase/OAuth2 signatures remain valid.
var DefaultSANS = []string{
	"api.revenuecat.com",
	"revenuecat.com",
	"api.rc-backup.com",
	"rev.cat",
	"firebaseremoteconfig.googleapis.com",
	"firebaseremoteconfig.google.com",
	"www.remoteconfig.googleapis.com",
	"remoteconfig.googleapis.com",
	"firebaseremoteconfigrealtime.googleapis.com",
	"api.locketcamera.com",
	"cdn.locketcamera.com",
	"public.locketcamera.com",
	"locketcamera.com",
	"locket.camera",
	"us-central1-locket-4252a.cloudfunctions.net",
	"firebasestorage.googleapis.com",
	"storage.googleapis.com",
	"spclient.wg.spotify.com",
	"youtubei.googleapis.com",
	// Vietnamese youth-popular apps (auto-unlocked via iPhone DNS profile)
	"api-sub.meitu.com",
	"user-kaji-api.b612kaji.com",
	"h5.xiuxiu.meitu.com",
	"api.xiuxiu.meitu.com",
	"api.mr.pixocial.com",
	"newbeee-api.beautyplus.com",
	"user-snow-api.snow.me",
	"api.picsart.com",
	"photos.adobe.io",
	"api-mobile.soundcloud.com",
	"us-central1-alight-creative.cloudfunctions.net",
	"api-account.kinemasters.com",
}

// DefaultAuthPassthrough lists Auth/Identity domains that must NEVER be MITM'd.
var DefaultAuthPassthrough = []string{
	"identitytoolkit.googleapis.com",
	"securetoken.googleapis.com",
	"accounts.google.com",
	"oauth2.googleapis.com",
	"www.googleapis.com",
	"appleid.apple.com",
	"gsa.apple.com",
}

// DefaultAdSinkhole lists ad-serving domains sinkholed to 0.0.0.0 by the VPS DoH resolver.
var DefaultAdSinkhole = []string{
	"pagead2.googlesyndication.com",
	"pagead.l.google.com",
	"googleads.g.doubleclick.net",
	"doubleclick.net",
	"adservice.google.com",
	"ads.youtube.com",
	"googleadservices.com",
	"www.googleadservices.com",
}

// Config is the runtime snapshot loaded from environment variables.
type Config struct {
	Version string
	Service string

	Port       string
	StaticPort string

	// VPSIP is the public IPv4 of this VPS returned by DoH for target MITM domains.
	VPSIP string
	// FlyIP is kept as an alias for backwards compatibility with existing templates.
	FlyIP string
	// PublicBaseURL is the public HTTPS origin of this VPS (e.g. https://locket.example.com).
	PublicBaseURL string
	// DoHURL is embedded inside generated .mobileconfig DNS profiles.
	DoHURL string
	// UpstreamDoH is used by the VPS DoH gateway for non-MITM passthrough domains.
	UpstreamDoH string

	AllowedHosts        []string
	AuthPassthrough     []string
	AdSinkhole          []string
	WildcardSANs        bool
	EnableBuiltInDoH    bool
	FrameWorkers        []string
	FrameDrawWorker     string
	FrameDrawKey        string
	LocalFramesDirs     []string
	AIFilterURL         string
	WidgetFrameSize     int
	WidgetCacheDir      string
	SettingsFile        string
	AdminAPISecret      string
	MaxConnsPerIP       int
	MaxGlobalConns      int
	AntiDDoSStrikeLimit int
	AntiDDoSBanSec      int
	LocalRCAssetsDir    string

	MITMBurst          int
	MITMRefillPerMin   int
	StaticBurst        int
	StaticRefillPerMin int

	UpstreamWorkers     int
	MaxIdleConnsPerHost int

	CertCacheMax   int
	CertCacheTTL   time.Duration
	FrameHealthTTL time.Duration

	LogLevel string

	CAFile           string
	CAKeyFile        string
	MobileConfigPath string
	ReadmePath       string
}

// Load reads environment variables into Config with VPS-native defaults.
func Load() *Config {
	staticPort := envString("STATIC_PORT", "8080")
	vpsIP := envString("VPS_IP", envString("FLY_IP", ""))
	publicBase := strings.TrimRight(envString("PUBLIC_BASE_URL", "http://127.0.0.1:"+staticPort), "/")
	defaultDoH := publicBase + "/dns-query"

	defaultFrameWorkers := []string{"http://127.0.0.1:" + staticPort}
	if rawFW := strings.TrimSpace(os.Getenv("FRAME_WORKERS")); rawFW != "" {
		defaultFrameWorkers = parseHostList(rawFW, defaultFrameWorkers)
	}

	frameDirs := []string{
		"assets/frames",
		"Locket_Camera_Engine/Locket_Camera_Engine/assets/frames",
		"uploads/frames",
		"/var/www/locket/assets/frames",
	}
	if customDir := envString("LOCAL_FRAMES_DIR", ""); customDir != "" {
		frameDirs = append([]string{customDir}, frameDirs...)
	}

	return &Config{
		Version:          VERSION,
		Service:          ServiceName,
		Port:             envString("PORT", "8443"),
		StaticPort:       staticPort,
		VPSIP:            vpsIP,
		FlyIP:            vpsIP,
		PublicBaseURL:    publicBase,
		DoHURL:           envString("DOH_URL", defaultDoH),
		UpstreamDoH:      envString("UPSTREAM_DOH", "https://1.1.1.1/dns-query"),
		AllowedHosts:     parseHostList(envString("MITM_SANS", ""), DefaultSANS),
		AuthPassthrough:  parseHostList(envString("AUTH_PASSTHROUGH_HOSTS", ""), DefaultAuthPassthrough),
		AdSinkhole:       parseHostList(envString("AD_SINKHOLE_HOSTS", ""), DefaultAdSinkhole),
		WildcardSANs:     envBool("MITM_WILDCARD_SANS", true),
		EnableBuiltInDoH: envBool("ENABLE_BUILTIN_DOH", true),
		FrameWorkers:     defaultFrameWorkers,
		FrameDrawWorker:  envString("FRAME_DRAW_WORKER", ""),
		FrameDrawKey:     envString("FRAME_DRAW_KEY", ""),
		LocalFramesDirs:  frameDirs,
		AIFilterURL:      envString("AI_FILTER_URL", "http://127.0.0.1:8088/generateFilteredImage"),
		WidgetFrameSize:  envInt("WIDGET_FRAME_SIZE", 2048),
		WidgetCacheDir:   envString("WIDGET_CACHE_DIR", "uploads/widget_framed"),
		SettingsFile:        envString("LOCKET_SETTINGS_FILE", "data/locket_settings.json"),
		AdminAPISecret:      envString("ADMIN_API_SECRET", ""),
		MaxConnsPerIP:       envInt("MAX_CONNS_PER_IP", 64),
		MaxGlobalConns:      envInt("MAX_GLOBAL_CONNS", 4096),
		AntiDDoSStrikeLimit: envInt("ANTIDDOS_STRIKE_LIMIT", 15),
		AntiDDoSBanSec:      envInt("ANTIDDOS_BAN_SEC", 300),
		LocalRCAssetsDir:    envString("LOCAL_RC_ASSETS_DIR", "assets/rc"),

		MITMBurst:          envInt("RATE_MITM_BURST", 300),
		MITMRefillPerMin:   envInt("RATE_MITM_REFILL_PER_MIN", 600),
		StaticBurst:        envInt("RATE_STATIC_BURST", 60),
		StaticRefillPerMin: envInt("RATE_STATIC_REFILL_PER_MIN", 120),

		UpstreamWorkers:     envInt("UPSTREAM_WORKERS", 64),
		MaxIdleConnsPerHost: envInt("MAX_IDLE_CONNS_PER_HOST", 32),

		CertCacheMax:   envInt("CERT_CACHE_MAX", 256),
		CertCacheTTL:   time.Duration(envInt("CERT_CACHE_TTL_HOURS", 24)) * time.Hour,
		FrameHealthTTL: time.Duration(envInt("FRAME_HEALTH_TTL_SEC", 60)) * time.Second,

		LogLevel: envString("LOG_LEVEL", "info"),

		CAFile:           envString("ROOT_CA_FILE", "ca/root-ca.crt"),
		CAKeyFile:        envString("ROOT_CA_KEY_FILE", "ca/root-ca.key"),
		MobileConfigPath: envString("MOBILECONFIG_PATH", "mobileconfig/LocketGold-VPS.mobileconfig"),
		ReadmePath:       envString("README_PATH", "README.md"),
	}
}

// IsAuthPassthroughHost checks whether host must bypass MITM (Auth/Identity).
func (c *Config) IsAuthPassthroughHost(host string) bool {
	h := NormalizeHost(host)
	if h == "" {
		return false
	}
	for _, p := range c.AuthPassthrough {
		if NormalizeHost(p) == h {
			return true
		}
	}
	return false
}

// IsAdSinkholeHost checks whether host is an ad domain to sinkhole at DNS layer.
func (c *Config) IsAdSinkholeHost(host string) bool {
	h := NormalizeHost(host)
	if h == "" {
		return false
	}
	for _, ad := range c.AdSinkhole {
		a := NormalizeHost(ad)
		if h == a || strings.HasSuffix(h, "."+a) {
			return true
		}
	}
	return false
}

// IsAllowedHost checks whether host is permitted for TLS MITM interception.
func (c *Config) IsAllowedHost(host string) bool {
	h := NormalizeHost(host)
	if h == "" || c.IsAuthPassthroughHost(h) {
		return false
	}
	for _, allowed := range c.AllowedHosts {
		a := NormalizeHost(allowed)
		if a == h {
			return true
		}
	}
	// Regional Spotify edge hosts (*-spclient.spotify.com)
	if strings.HasSuffix(h, "-spclient.spotify.com") || strings.HasSuffix(h, ".spclient.spotify.com") {
		return true
	}
	// Truecaller & CamScanner regional subdomains
	if (strings.HasPrefix(h, "premium-") && strings.HasSuffix(h, ".truecaller.com")) ||
		(strings.HasPrefix(h, "api") && strings.HasSuffix(h, ".intsig.net")) {
		return true
	}
	return false
}

// NormalizeHost lowercases and strips trailing dot from a hostname.
func NormalizeHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if idx := strings.IndexByte(h, ':'); idx > 0 {
		h = h[:idx]
	}
	return strings.TrimSuffix(h, ".")
}

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return def
}

func envInt(key string, def int) int {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func envBool(key string, def bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func parseHostList(raw string, def []string) []string {
	if strings.TrimSpace(raw) == "" {
		return append([]string(nil), def...)
	}
	seen := make(map[string]bool)
	out := make([]string, 0, 16)
	for _, part := range strings.Split(raw, ",") {
		item := strings.ToLower(strings.TrimSpace(part))
		item = strings.TrimSuffix(item, ".")
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	if len(out) == 0 {
		return append([]string(nil), def...)
	}
	return out
}
