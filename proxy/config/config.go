// Package config holds runtime configuration for the self-hosted VPS Hybrid MITM Proxy,
// DoH Gateway, Frame Compositor, Spotify/YouTube Mutator, and AI Filter Bridge.
package config

import (
	"encoding/json"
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
	"api.rc-backup.com",
	"rc-backup.com",
	"rev.cat",
	"firebaseremoteconfig.googleapis.com",
	"firebaseremoteconfig.google.com",
	"www.remoteconfig.googleapis.com",
	"api.locketcamera.com",
	"cdn.locketcamera.com",
	"public.locketcamera.com",
	"locket.camera",
	"us-central1-locket-4252a.cloudfunctions.net",
	"firebasestorage.googleapis.com",
	"storage.googleapis.com",
	"spclient.wg.spotify.com",
	"apresolve.spotify.com",
	"api.us-east1.picsart.com",
	"api-skinai-us.camscanner.com",
	"cc-api-cp.adobe.io",
	"*.wink.com",
	"*.b612kaji.com",
	"*.snow.me",
	"*.beautyplus.com",
	"*.pixocial.com",
	"*.kinemaster.com",
	"*.kinemasters.com",
	"*.alightcreative.com",
	"youtubei.googleapis.com",
	"*.googlevideo.com",
	"s.youtube.com",
	"www.youtube.com",
	// Vietnamese youth-popular apps (auto-unlocked via iPhone DNS profile; Meitu feature APIs passthrough due to TLS pinning, keep Wink)
	"api-sub.meitu.com",
	"api-sub-backup.meitu.com",
	"api.wink.meitu.com",
	"user-kaji-api.b612kaji.com",
	"api.mr.pixocial.com",
	"newbeee-api.beautyplus.com",
	"user-snow-api.snow.me",
	"api.picsart.com",
	"photos.adobe.io",
	"api-mobile.soundcloud.com",
	"us-central1-alight-creative.cloudfunctions.net",
	"europe-west1-alight-creative.cloudfunctions.net",
	"asia-east1-alight-creative.cloudfunctions.net",
	"api-account.kinemasters.com",
	"api-asset.kinemasters.com",
	"api-assetstore.kinemasters.com",
	"api-kinemaster-assetstore.kinemasters.com",
	"api-account.kinemaster.com",
	"api-assetstore.kinemaster.com",
	"api.alightcreative.com",
	// Wildcards so generated .mobileconfig covers every regional subdomain.
	"*.truecaller.com",
	"*.intsig.net",
	// Extended VN-app coverage (extra hosts each app actually talks to).
	"api.wink.com",
	"api-kubernetes.wink.com",
	"api.b612kaji.com",
	"api.beautyplus.com",
	"api.snow.me",
	"lr.adobe.io",
	"premium.truecaller.com",
	"api.kinemaster.com",
	"api-v2.soundcloud.com",
	"api.intsig.net",
	"api-cn.intsig.net",
	"api-cam.intsig.net",
	"vsco.co",
	"lapi.photomath.net",
	"www.xmind.app",
	"www.xmind.net",
	"www.xmind.cn",
	"api.funimate.com",
	"api.busuu.com",
	"api.duolingo.com",
	"ios-api-cdn.duolingo.com",
	"ios-api-cf.duolingo.com",
	"ios-api-2.duolingo.com",
	"api2.duolingo.com",
	"ios-api.duolingo.com",
	"excess.duolingo.com",
	"goals-api.duolingo.com",
	"pool.elsanow.io",
	"api.elsaspeak.com",
	"mobile-api.adguard.org",
	"subscription.grammarly.com",
	"*.grammarly.com",
	"api.mycake.me",
	"quizlet.com",
	"app.algoriddim.com",
	"api.prod.headspace.com",
	"lcs-mobile-cops.adobe.io",
	"mb3admin.com",
	"api.rophim1.vip",
	"rophimapi.net",
	"account.wps.com",
	"account.wps.cn",
	"*.account.wps.com",
	"api.analogcam.com",
	"server.yoyiapp.com",
	"api.calm.com",
	"*.oracle.bendingspoonsapps.com",
	"license.pdfexpert.com",
	"app.bilibili.com",
	"api.flexibits.com",
	"ssl-api.itranslateapp.com",
	"payment-api.lingvist.com",
	"accounts.agenda.com",
	"service.ilovepdf.com",
	"api.mondlylanguages.com",
	"api.memrise.com",
	"api.alohaprofile.com",
	"pre.dailyyoga.com",
	"app-subscription-proxy.accuweather.com",
	"api-production.endel.io",
	"flomoapp.com",
	"backend.getdrafts.com",
	"api.gotokeep.com",
	"payments.invideo.io",
	"restore-access.indream.app",
	"ars.alar.my",
	"notability.com",
	"pro.smallpdf.com",
	"billing.peakcloud.org",
	"api.polaxiong.com",
	"premium-api.myfitnesspal.com",
	"apic.musixmatch.com",
	"mid.zineapi.com",
	"apimboom2.globaldelight.net",
	"api.craft.do",
	"api.sortedapp.com",
	"buy.itunes.apple.com",
	"dayone.app",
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
	"firebaseremoteconfigrealtime.googleapis.com",
	"sentry.io",
	"ingest.sentry.io",
	"*.sentry.io",
	"gads.current.spotify.com",
	"crashdump.spotify.com",
	"adclick.g.doubleclick.net",
	"adeventtracker.spotify.com",
	"ads-fa.spotify.com",
	"analytics.spotify.com",
	"log.spotify.com",
	"amplitude.com",
	"googlesyndication.com",
	"imasdk.googleapis.com",
	"ad.youtube.com",
	"ad.doubleclick.net",
	"pubads.g.doubleclick.net",
	"securepubads.g.doubleclick.net",
	"2mdn.net",
	"adservice.google.com.vn",
	"admob.com",
	"firebaselogging.googleapis.com",
	"firebaselogging-pa.googleapis.com",
	"ads-bridge.pixocial.com",
	// Mobile in-app ad SDKs (Pangle/ByteDance, AppLovin, Vungle, Unity Ads, InMobi, IronSource)
	"pangle.io",
	"pangolin-sdk-toutiao.com",
	"pangolin.snssdk.com",
	"pglstatp-toutiao.com",
	"applovin.com",
	"applvn.com",
	"vungle.com",
	"unityads.unity3d.com",
	"inmobi.com",
	"inmobicdn.net",
	"ironsrc.com",
	"supersonicads.com",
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
		"assets/rc/frames",
		"assets/rc/thumbs",
		"assets/frames",
		"assets/ext/uploads/frames",
		"assets/tommm/frames",
		"Locket_Camera_Engine/Locket_Camera_Engine/assets/frames",
		"uploads/frames",
		"/var/www/locket/assets/frames",
	}
	if customDir := envString("LOCAL_FRAMES_DIR", ""); customDir != "" {
		frameDirs = append([]string{customDir}, frameDirs...)
	}

	return &Config{
		Version:             VERSION,
		Service:             ServiceName,
		Port:                envString("PORT", "8443"),
		StaticPort:          staticPort,
		VPSIP:               vpsIP,
		FlyIP:               vpsIP,
		PublicBaseURL:       publicBase,
		DoHURL:              envString("DOH_URL", defaultDoH),
		UpstreamDoH:         envString("UPSTREAM_DOH", "https://1.1.1.1/dns-query"),
		AllowedHosts:        mergeHostLists(mergeHostLists(DefaultSANS, parseHostList(envString("MITM_SANS", ""), nil)), loadAppScopeHosts(envString("APPS_SPEC_FILE", "assets/apps_spec.json"))),
		AuthPassthrough:     parseHostList(envString("AUTH_PASSTHROUGH_HOSTS", ""), DefaultAuthPassthrough),
		AdSinkhole:          parseHostList(envString("AD_SINKHOLE_HOSTS", ""), DefaultAdSinkhole),
		WildcardSANs:        envBool("MITM_WILDCARD_SANS", true),
		EnableBuiltInDoH:    envBool("ENABLE_BUILTIN_DOH", true),
		FrameWorkers:        defaultFrameWorkers,
		FrameDrawWorker:     envString("FRAME_DRAW_WORKER", ""),
		FrameDrawKey:        envString("FRAME_DRAW_KEY", ""),
		LocalFramesDirs:     frameDirs,
		AIFilterURL:         envString("AI_FILTER_URL", "http://127.0.0.1:8088/generateFilteredImage"),
		WidgetFrameSize:     envInt("WIDGET_FRAME_SIZE", 2048),
		WidgetCacheDir:      envString("WIDGET_CACHE_DIR", "uploads/widget_framed"),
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

// DoHMatchDomains returns SupplementalMatchDomains for iOS .mobileconfig, including
// parent domains for regional MITM subdomains and ad-sinkhole roots so ad/tracking lookups
// also reach the VPS DoH gateway (non-MITM, non-sinkhole subdomains pass through to UpstreamDoH).
func (c *Config) DoHMatchDomains() []string {
	extras := []string{
		"spotify.com", "truecaller.com", "intsig.net", "duolingo.com",
		"wink.com", "rc-backup.com", "kinemaster.com", "kinemasters.com",
		"alightcreative.com", "buy.itunes.apple.com",
	}
	extraLen := len(extras) + len(c.AdSinkhole)
	seen := make(map[string]bool, len(c.AllowedHosts)+extraLen)
	out := make([]string, 0, len(c.AllowedHosts)+extraLen)
	combined := make([]string, 0, len(c.AllowedHosts)+extraLen)
	combined = append(combined, c.AllowedHosts...)
	combined = append(combined, extras...)
	combined = append(combined, c.AdSinkhole...)
	for _, h := range combined {
		// iOS SupplementalMatchDomains expects suffix domains, not leading "*.".
		n := strings.TrimPrefix(NormalizeHost(h), "*.")
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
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
		a := strings.TrimPrefix(NormalizeHost(ad), "*.")
		if h == a || strings.HasSuffix(h, "."+a) {
			return true
		}
	}
	return false
}

// IsAllowedHost checks whether host is permitted for TLS MITM interception.
func (c *Config) IsAllowedHost(host string) bool {
	h := NormalizeHost(host)
	if strings.HasPrefix(h, "redirector") && strings.HasSuffix(h, ".googlevideo.com") {
		return false
	}
	if h == "" || c.IsAuthPassthroughHost(h) {
		return false
	}
	for _, allowed := range c.AllowedHosts {
		a := NormalizeHost(allowed)
		if a == h {
			return true
		}
		// Wildcard "*.example.com": chap nhan moi subdomain (khong khop domain goc).
		if strings.HasPrefix(a, "*.") && strings.HasSuffix(h, a[1:]) && len(h) > len(a)-1 {
			return true
		}
	}
	// Regional Spotify edge hosts (*-spclient.spotify.com)
	if ((strings.HasPrefix(h, "ios-api-") || strings.HasPrefix(h, "api")) && strings.HasSuffix(h, ".duolingo.com")) ||
		h == "excess.duolingo.com" || h == "goals-api.duolingo.com" {
		return true
	}
	if strings.HasSuffix(h, "-spclient.spotify.com") || strings.HasSuffix(h, ".spclient.spotify.com") {
		return true
	}
	// Truecaller, CamScanner, KineMaster & Alight Motion regional/multi-estate hosts
	if (strings.HasPrefix(h, "premium-") && strings.HasSuffix(h, ".truecaller.com")) ||
		(strings.HasPrefix(h, "api") && strings.HasSuffix(h, ".intsig.net")) ||
		strings.HasSuffix(h, ".kinemasters.com") || h == "kinemasters.com" ||
		strings.HasSuffix(h, ".kinemaster.com") || h == "kinemaster.com" ||
		strings.HasSuffix(h, "-alight-creative.cloudfunctions.net") ||
		h == "buy.itunes.apple.com" {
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

// mergeHostLists gop 2 danh sach host, bo trung lap (giu thu tu).
func mergeHostLists(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, list := range [][]string{a, b} {
		for _, h := range list {
			h = strings.TrimSpace(strings.ToLower(h))
			if h == "" || seen[h] {
				continue
			}
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

// loadAppScopeHosts pulls every host from the per-app spec so the DoH gateway and
// the TLS layer accept exactly the domains the profiles advertise.
func loadAppScopeHosts(path string) []string {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return nil
	}
	var spec struct {
		Apps []struct {
			Hosts []string `json:"hosts"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil
	}
	out := make([]string, 0, len(spec.Apps)*4)
	for _, a := range spec.Apps {
		out = append(out, a.Hosts...)
	}
	return out
}
