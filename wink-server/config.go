package main

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	serviceName = "wink-vip-server"
	version     = "1.0.0"
)

// Config holds runtime configuration for the standalone Wink MITM + DoH server.
type Config struct {
	Service string
	Version string

	Port       string
	StaticPort string

	VPSIP         string
	PublicBaseURL string
	DoHURL        string
	UpstreamDoH   string

	AllowedHosts     []string
	EnableBuiltInDoH bool
	WildcardSANs     bool

	MaxConnsPerIP       int
	UpstreamWorkers     int
	MaxIdleConnsPerHost int

	MITMBurst          int
	MITMRefillPerMin   int
	StaticBurst        int
	StaticRefillPerMin int

	CertCacheMax int
	CertCacheTTL time.Duration

	LogLevel string

	CAFile    string
	CAKeyFile string
}

var defaultWinkHosts = []string{
	"api-sub.meitu.com",
}

// LoadConfig reads environment variables into a Wink-only Config.
func LoadConfig() *Config {
	staticPort := envString("STATIC_PORT", "8080")
	publicBase := strings.TrimRight(envString("PUBLIC_BASE_URL", "http://127.0.0.1:"+staticPort), "/")
	defaultDoH := publicBase + "/dns-query"

	return &Config{
		Service:             serviceName,
		Version:             version,
		Port:                envString("PORT", "8443"),
		StaticPort:          staticPort,
		VPSIP:               envString("VPS_IP", envString("FLY_IP", "")),
		PublicBaseURL:       publicBase,
		DoHURL:              envString("DOH_URL", defaultDoH),
		UpstreamDoH:         envString("UPSTREAM_DOH", "https://1.1.1.1/dns-query"),
		AllowedHosts:        parseHostList(envString("WINK_HOSTS", ""), defaultWinkHosts),
		EnableBuiltInDoH:    envBool("ENABLE_BUILTIN_DOH", true),
		WildcardSANs:        envBool("MITM_WILDCARD_SANS", false),
		MaxConnsPerIP:       envInt("MAX_CONNS_PER_IP", 64),
		UpstreamWorkers:     envInt("UPSTREAM_WORKERS", 64),
		MaxIdleConnsPerHost: envInt("MAX_IDLE_CONNS_PER_HOST", 32),
		MITMBurst:           envInt("RATE_MITM_BURST", 200),
		MITMRefillPerMin:    envInt("RATE_MITM_REFILL_PER_MIN", 600),
		StaticBurst:         envInt("RATE_STATIC_BURST", 40),
		StaticRefillPerMin:  envInt("RATE_STATIC_REFILL_PER_MIN", 120),
		CertCacheMax:        envInt("CERT_CACHE_MAX", 64),
		CertCacheTTL:        time.Duration(envInt("CERT_CACHE_TTL_HOURS", 24)) * time.Hour,
		LogLevel:            envString("LOG_LEVEL", "info"),
		CAFile:              envString("ROOT_CA_FILE", "ca/root-ca.crt"),
		CAKeyFile:           envString("ROOT_CA_KEY_FILE", "ca/root-ca.key"),
	}
}

// IsAllowedHost permits only the configured Wink target host(s).
func (c *Config) IsAllowedHost(host string) bool {
	h := normalizeHost(host)
	if h == "" {
		return false
	}
	for _, allowed := range c.AllowedHosts {
		if normalizeHost(allowed) == h {
			return true
		}
	}
	return false
}

// normalizeHost lowercases, drops port, and strips trailing dot.
func normalizeHost(host string) string {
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
	n, err := strconv.Atoi(strings.TrimSpace(raw))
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
	out := make([]string, 0, 4)
	for _, part := range strings.Split(raw, ",") {
		item := normalizeHost(part)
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
