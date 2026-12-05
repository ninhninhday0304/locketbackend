// LocketVPS Hybrid MITM + DoH Gateway
//
// Self-hosted VPS architecture:
//   - :8443 TLS MITM (HTTP/2 + HTTP/1.1, ECDSA P-256 / RSA 4096-bit SAN Wildcard)
//   - :8080 HTTP static + RFC 8484 DoH Gateway + local frame CDN + Admin Telemetry/Logs/Settings API
//   - Aiko-Server inspired dual-lane streaming & concurrency scheduler (zero-copy media lane + bounded mutation lane)
//   - Layers 1-4: DoH & SNI, Locket Gold/RC/2048px PNG/AI, Spotify HTTP/2 Protobuf, YouTube Ads/PiP, + 12 VN Youth Apps
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/nhb-1201/public_b1s_locket/config"
	"github.com/nhb-1201/public_b1s_locket/handler"
	tlspkg "github.com/nhb-1201/public_b1s_locket/tls"
)

const (
	maxRequestBytes  = 8 << 20
	maxResponseBytes = 24 << 20
)

type ctxKey string

const ctxKeyFilter ctxKey = "locketvps.filter.info"

type filterInfo struct {
	ID       string
	PhotoURL string
}

type statusCaptureWriter struct {
	http.ResponseWriter
	status   int
	bytesOut int64
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytesOut += int64(n)
	return n, err
}

func (w *statusCaptureWriter) Flush() {
	if fl, ok := w.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (w *statusCaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusCaptureWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hj, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hj.Hijack()
	}
	return nil, nil, errors.New("hijacker not supported")
}

type proxyServer struct {
	cfg          *config.Config
	log          *slog.Logger
	ca           *tlspkg.CA
	cache        *tlspkg.CertCache
	frames       *handler.FramePool
	catalog      *handler.FrameCatalog
	doh          *handler.DoHHandler
	aiko         *handler.AikoScheduler
	shield       *handler.AikoShield
	tenantBinder *handler.TenantSessionBinder
	settings     *handler.LocketSettingsStore
	profiles     *handler.UserProfileStore
	proxy        *httputil.ReverseProxy
	mediaProxy   *httputil.ReverseProxy
	appScopes    []handler.AppScope

	mitmLimiter   *handler.Limiter
	staticLimiter *handler.Limiter
	upstream      *upstreamLimiter

	startedAt time.Time
}

type upstreamLimiter struct {
	sem chan struct{}
}

func newUpstreamLimiter(workers int) *upstreamLimiter {
	if workers <= 0 {
		workers = 1
	}
	return &upstreamLimiter{sem: make(chan struct{}, workers)}
}

func (u *upstreamLimiter) acquire(ctx context.Context) bool {
	select {
	case u.sem <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (u *upstreamLimiter) release() {
	select {
	case <-u.sem:
	default:
	}
}

func main() {
	cfg := config.Load()
	logger := newLogger(cfg.LogLevel)
	go handler.StartYouTubeNodeEngine(context.Background())
	slog.SetDefault(logger)

	logger.Info("LocketVPS Hybrid MITM + DoH Gateway starting",
		"version", cfg.Version,
		"port", cfg.Port,
		"static_port", cfg.StaticPort,
		"allowed_hosts", len(cfg.AllowedHosts),
		"wildcard_sans", cfg.WildcardSANs,
		"widget_frame_size", cfg.WidgetFrameSize,
	)

	ca, err := loadRootCA(cfg)
	if err != nil {
		logger.Error("failed to load Root CA — refusing to start", "error", err)
		os.Exit(1)
	}
	ca.SetWildcardSANs(cfg.WildcardSANs)
	ca.SetSANs(cfg.AllowedHosts)
	logger.Info("Root CA ready", "subject", ca.Cert.Subject.String(), "sha256", ca.FingerprintSHA256())

	catalog, err := handler.Manifest()
	if err != nil {
		logger.Warn("failed to parse frames_manifest.json", "error", err)
		catalog = nil
	}

	var dohHandler *handler.DoHHandler
	tenantBinder := handler.NewTenantSessionBinder(45 * time.Minute)
	if cfg.EnableBuiltInDoH {
		dohHandler = handler.NewDoHHandler(cfg)
		dohHandler.Binder = tenantBinder
	}

	aiko := handler.NewAikoScheduler(cfg.MaxConnsPerIP, 500)
	defer aiko.Close()

	shield := handler.NewAikoShield(cfg.MaxGlobalConns, cfg.AntiDDoSStrikeLimit, time.Duration(cfg.AntiDDoSBanSec)*time.Second)
	defer shield.Close()

	settingsStore := handler.NewLocketSettingsStore(cfg.SettingsFile)
	profilesStore := handler.NewUserProfileStore(filepath.Join(filepath.Dir(cfg.SettingsFile), "user_profiles.json"), cfg.AdminAPISecret)
	if dohHandler != nil {
		dohHandler.Profiles = profilesStore
	}
	resetStop := make(chan struct{})
	go settingsStore.StartDailyCreditResetLoop(resetStop)
	defer close(resetStop)

	srv := &proxyServer{
		cfg:           cfg,
		log:           logger,
		ca:            ca,
		cache:         tlspkg.NewCertCache(ca, cfg.CertCacheMax, cfg.CertCacheTTL),
		frames:        handler.NewFramePool(cfg.FrameWorkers, cfg.FrameHealthTTL),
		catalog:       catalog,
		doh:           dohHandler,
		aiko:          aiko,
		shield:        shield,
		tenantBinder:  tenantBinder,
		settings:      settingsStore,
		profiles:      profilesStore,
		mitmLimiter:   handler.NewLimiter(cfg.MITMBurst, cfg.MITMRefillPerMin),
		staticLimiter: handler.NewLimiter(cfg.StaticBurst, cfg.StaticRefillPerMin),
		upstream:      newUpstreamLimiter(cfg.UpstreamWorkers),
		startedAt:     time.Now(),
	}
	srv.appScopes = handler.LoadAppScopes(os.Getenv("APPS_SPEC_FILE"))
	srv.proxy = srv.newReverseProxy()
	srv.mediaProxy = srv.newMediaStreamingProxy()

	mitmSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           http.HandlerFunc(srv.handleMITM),
		TLSConfig:         srv.tlsConfig(),
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       120 * time.Second,
		WriteTimeout:      180 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	mitmLn, err := net.Listen("tcp", mitmSrv.Addr)
	if err != nil {
		logger.Error("failed to bind MITM port", "addr", mitmSrv.Addr, "error", err)
		os.Exit(1)
	}
	tlsLn := tls.NewListener(wrapProxyProtoListener(mitmLn), mitmSrv.TLSConfig)

	go func() {
		if err := mitmSrv.Serve(tlsLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("MITM server stopped", "error", err)
		}
	}()
	logger.Info("MITM TLS listener ready (HTTP/2 + HTTP/1.1)", "addr", mitmSrv.Addr)

	staticSrv := srv.newStaticServer()
	staticLn, err := net.Listen("tcp", staticSrv.Addr)
	if err != nil {
		logger.Error("failed to bind static/DoH port", "addr", staticSrv.Addr, "error", err)
		os.Exit(1)
	}
	go func() {
		if err := staticSrv.Serve(staticLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("static/DoH server stopped", "error", err)
		}
	}()
	logger.Info("static + DoH + Admin API HTTP listener ready", "addr", staticSrv.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := mitmSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error("MITM shutdown error", "error", err)
	}
	if err := staticSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error("static shutdown error", "error", err)
	}
	logger.Info("shutdown complete")
}

func newLogger(level string) *slog.Logger {
	lvl := slog.LevelInfo
	raw := strings.ToLower(strings.TrimSpace(level))
	if raw != "" {
		if err := lvl.UnmarshalText([]byte(raw)); err != nil {
			lvl = slog.LevelInfo
		}
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}

func loadRootCA(cfg *config.Config) (*tlspkg.CA, error) {
	crtEnv := strings.TrimSpace(os.Getenv("ROOT_CA_CRT"))
	keyEnv := strings.TrimSpace(os.Getenv("ROOT_CA_KEY"))

	if crtEnv != "" && keyEnv != "" {
		ca, err := tlspkg.LoadCA([]byte(crtEnv), []byte(keyEnv))
		if err != nil {
			return nil, fmt.Errorf("invalid ROOT_CA_CRT/ROOT_CA_KEY: %w", err)
		}
		return ca, nil
	}

	if crtEnv != "" || keyEnv != "" {
		return nil, errors.New("both ROOT_CA_CRT and ROOT_CA_KEY must be set together")
	}

	crt, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", cfg.CAFile, err)
	}
	key, err := os.ReadFile(cfg.CAKeyFile)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", cfg.CAKeyFile, err)
	}
	return tlspkg.LoadCA(crt, key)
}

// guardedDialContext caps the TCP connect time and refuses upstream targets on
// private/loopback ranges for the VN app hosts (several of them publish RFC1918 A
// records, which would otherwise hang until the dial timeout).
func guardedDialContext(connect, keepAlive time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	d := &net.Dialer{Timeout: connect, KeepAlive: keepAlive}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if host, _, err := net.SplitHostPort(addr); err == nil {
			if handler.VNAppHostMatch(host) != "" {
				if ips, rerr := net.DefaultResolver.LookupIPAddr(ctx, host); rerr == nil {
					for _, ip := range ips {
						p := ip.IP
						if p.IsPrivate() || p.IsLoopback() || p.IsUnspecified() || p.IsLinkLocalUnicast() {
							return nil, fmt.Errorf("upstream %s resolves to non-public address %s", host, p.String())
						}
					}
				}
			}
		}
		return d.DialContext(ctx, network, addr)
	}
}

func newBaseTransport(maxIdlePerHost int) *http.Transport {
	t := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           guardedDialContext(8*time.Second, 30*time.Second),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          512,
		MaxIdleConnsPerHost:   maxIdlePerHost,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		WriteBufferSize:       64 * 1024,
		ReadBufferSize:        64 * 1024,
	}
	applyScopedEgress(t)
	return t
}

// applyScopedEgress sends only the hosts that Cloudflare blocks at datacenter level
// through an alternate egress (UPSTREAM_PROXY_URL), everything else stays direct.
func applyScopedEgress(t *http.Transport) {
	rawURL := strings.TrimSpace(os.Getenv("UPSTREAM_PROXY_URL"))
	rawHosts := strings.TrimSpace(os.Getenv("UPSTREAM_PROXY_HOSTS"))
	if rawURL == "" || rawHosts == "" {
		return
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return
	}
	hosts := make([]string, 0, 8)
	for _, h := range strings.Split(rawHosts, ",") {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" {
			hosts = append(hosts, h)
		}
	}
	if len(hosts) == 0 {
		return
	}
	t.Proxy = func(r *http.Request) (*url.URL, error) {
		if r == nil || r.URL == nil {
			return nil, nil
		}
		h := strings.ToLower(strings.TrimSuffix(r.URL.Hostname(), "."))
		for _, x := range hosts {
			if x == h {
				return u, nil
			}
			if strings.HasPrefix(x, "*.") && strings.HasSuffix(h, x[1:]) && len(h) > len(x)-1 {
				return u, nil
			}
		}
		return nil, nil
	}
}

func (s *proxyServer) newReverseProxy() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Director:       s.direct,
		ModifyResponse: s.modify,
		Transport:      newBaseTransport(s.cfg.MaxIdleConnsPerHost),
		BufferPool:     s.aiko,
		ErrorHandler:   s.proxyError,
		ErrorLog:       slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
}

// newMediaStreamingProxy serves binary uploads/downloads (Firebase Storage, CDN media, X-Goog-Upload)
// on a dedicated zero-copy streaming lane with immediate FlushInterval (-1) so large payloads never block JSON/API lanes.
func (s *proxyServer) newMediaStreamingProxy() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			if req.URL.Scheme == "" {
				req.URL.Scheme = "https"
			}
			if req.URL.Host == "" {
				req.URL.Host = req.Host
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("Alt-Svc")
			return nil
		},
		Transport:     newBaseTransport(64),
		FlushInterval: -1,
		BufferPool:    s.aiko,
		ErrorHandler:  s.proxyError,
		ErrorLog:      slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
}

func (s *proxyServer) direct(req *http.Request) {
	if req.URL.Scheme == "" {
		req.URL.Scheme = "https"
	}
	if req.URL.Host == "" {
		req.URL.Host = req.Host
	}

	hostLC := config.NormalizeHost(req.URL.Hostname())
	if isStorageHost(hostLC) {
		return
	}

	if vnApp := handler.VNAppHostMatch(hostLC); vnApp != "" {
		if handler.IsVNAppMutateEndpoint(vnApp, req.URL.Path) {
			stripCacheHeaders(req.Header)
			if vnApp == "duolingo" && strings.Contains(strings.ToLower(req.URL.Path), "/batch") &&
				req.Method != http.MethodGet && req.Method != http.MethodHead && req.Body != nil && req.ContentLength != 0 {
				body, _ := io.ReadAll(io.LimitReader(req.Body, maxRequestBytes))
				_ = req.Body.Close()
				if out, changed := handler.StripDuolingoBatchCacheHeaders(body); changed {
					body = out
				}
				req.Body = io.NopCloser(bytes.NewReader(body))
				req.ContentLength = int64(len(body))
				req.Header.Set("Content-Length", strconv.Itoa(len(body)))
			}
		}
		return
	}

	if handler.IsYouTubeHost(hostLC) {
		stripCacheHeaders(req.Header)
		return
	}

	stripCacheHeaders(req.Header)

	if handler.IsSpotifyHost(hostLC) {
		if req.Method != http.MethodGet && req.Method != http.MethodHead && req.Body != nil && req.ContentLength != 0 {
			var body []byte
			body, _ = io.ReadAll(io.LimitReader(req.Body, maxRequestBytes))
			body = handler.RewriteSpotifyRequest(req, body)
			req.Body = io.NopCloser(bytes.NewReader(body))
			req.ContentLength = int64(len(body))
			req.Header.Set("Content-Length", strconv.Itoa(len(body)))
		} else {
			handler.RewriteSpotifyRequest(req, nil)
		}
		return
	}

	if !isMediaPath(req.URL.Path) {
		req.Header.Set("X-App-Region", "US")
		req.Header.Set("X-Country-Code", "US")
		req.Header.Set("X-Device-Country", "US")
		req.Header.Set("X-Timezone", "America/Los_Angeles")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")

		allow := strings.Contains(hostLC, "remoteconfig") ||
			strings.Contains(hostLC, "locketcamera") ||
			strings.Contains(hostLC, "cloudfunctions") ||
			strings.Contains(hostLC, "revenuecat")
		if allow {
			q := req.URL.Query()
			q.Set("country_code", "US")
			q.Set("time_zone", "America/Los_Angeles")
			q.Set("language_code", "en")
			req.URL.RawQuery = q.Encode()
		}
	}
}

func (s *proxyServer) resolveTenant(r *http.Request) string {
	if r == nil {
		return ""
	}
	if t := strings.TrimSpace(r.Header.Get("X-Locket-Tenant")); t != "" {
		return t
	}
	if s.tenantBinder != nil {
		if t := s.tenantBinder.Lookup(handler.ClientIPFromRequest(r)); t != "" {
			return t
		}
	}
	return ""
}

func (s *proxyServer) modify(resp *http.Response) error {
	req := resp.Request
	if req == nil {
		return nil
	}
	// Suppress HTTP/3 QUIC upgrades across all MITM hosts so iOS stays on HTTP/2 TCP.
	resp.Header.Del("Alt-Svc")

	// WebSocket / HTTP 101: must be handed back to ReverseProxy untouched so it can
	// hijack the client connection and pump bytes both ways. Any read of resp.Body
	// here (rewrite lanes below) blocks on the open duplex stream until the 120s
	// server timeout and then answers 502 — that is exactly what killed
	// wss_v2/chat and wss_v2/groups (client stuck "connecting" then failing).
	if resp.StatusCode == http.StatusSwitchingProtocols || strings.EqualFold(resp.Header.Get("Upgrade"), "websocket") {
		return nil
	}

	host := config.NormalizeHost(req.URL.Hostname())
	path := req.URL.Path
	if os.Getenv("APP_TRACE") == "1" {
		slog.Info("app-trace", "host", host, "path", path, "method", req.Method, "status", resp.StatusCode, "ct", resp.Header.Get("Content-Type"))
	}

	if isStorageHost(host) {
		return nil
	}

	if _, ok := filterInfoFrom(req.Context()); ok {
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		cleaned := handler.CleanFilterResponse(body)
		resp.StatusCode = http.StatusOK
		replaceBody(resp, cleaned)
		resp.Header.Set("Content-Type", "application/json; charset=utf-8")
		return nil
	}

	tenantKey := s.resolveTenant(req)
	userHint := strings.TrimSpace(req.Header.Get("X-Locket-UID"))
	if userHint == "" {
		userHint = strings.TrimSpace(req.Header.Get("X-Locket-Username"))
	}
	clientIP := handler.ClientIPFromRequest(req)
	effective := s.settings.EffectiveForHost(tenantKey)
	gate := s.settings.ResolveUserGate(userHint, tenantKey)
	profile := s.profiles.Resolve(tenantKey, clientIP, userHint)
	if profile != nil {
		profile.ApplyPerUserControlToSettingsAndGate(&effective, &gate)
		s.profiles.TouchSession(profile, clientIP, req.Header.Get("User-Agent"))
	}

	if vnApp := handler.VNAppHostMatch(host); vnApp != "" {
		if gate.GateBlocked || profile.IsAppDisabled(vnApp) {
			return nil
		}
		if vnApp == "soundcloud" && (resp.StatusCode != http.StatusOK || !handler.IsVNAppMutateEndpoint(vnApp, path)) {
			return nil
		}
		if resp.StatusCode == http.StatusNoContent || strings.EqualFold(req.Method, http.MethodHead) {
			return nil
		}
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		jsonish := strings.Contains(ct, "json")
		if !jsonish && resp.ContentLength > 4<<20 {
			return nil
		}
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		if resp.StatusCode >= 400 {
			if out, ok := handler.SynthForApp(vnApp, path); ok {
				resp.StatusCode = http.StatusOK
				resp.Status = "200 OK"
				replaceBody(resp, out)
				resp.Header.Set("Content-Type", "application/json; charset=utf-8")
				resp.Header.Del("ETag")
				resp.Header.Set("Cache-Control", "no-store")
				return nil
			}
		}
		trimmed := bytes.TrimSpace(body)
		if len(trimmed) == 0 && resp.StatusCode == http.StatusOK {
			if out, ok := handler.SynthForApp(vnApp, path); ok {
				replaceBody(resp, out)
				resp.Header.Set("Content-Type", "application/json; charset=utf-8")
				resp.Header.Del("ETag")
				resp.Header.Set("Cache-Control", "no-store")
				return nil
			}
			replaceBody(resp, body)
			return nil
		}
		isLightroomPrefix := vnApp == "lightroom" && bytes.HasPrefix(trimmed, []byte("while (1) {}"))
		if !jsonish && !isLightroomPrefix && len(trimmed) > 0 && trimmed[0] != '{' && trimmed[0] != '[' {
			replaceBody(resp, body)
			return nil
		}
		out, forceOK := handler.RewriteVNAppResponseEx(vnApp, path, body, effective.EnabledVNApps)
		replaceBody(resp, out)
		if forceOK {
			resp.StatusCode = http.StatusOK
			resp.Header.Set("Content-Type", "application/json; charset=utf-8")
			resp.Header.Del("ETag")
			resp.Header.Set("Cache-Control", "no-store")
		}
		return nil
	}

	if handler.IsNNATHost(host) && !gate.GateBlocked && !profile.IsAppDisabled("nnat") {
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		if (ct != "" && !strings.Contains(ct, "json") && !strings.Contains(ct, "text/plain") && !strings.Contains(ct, "javascript")) || resp.ContentLength > 4<<20 {
			return nil
		}
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		out, changed := handler.RewriteNNATResponse(host, path, req.Header.Get("User-Agent"), body)
		replaceBody(resp, out)
		if changed {
			if resp.StatusCode >= 400 {
				resp.StatusCode = http.StatusOK
				resp.Status = "200 OK"
			}
			resp.Header.Set("Content-Type", "application/json; charset=utf-8")
			resp.Header.Set("Cache-Control", "no-store, no-cache, must-revalidate")
			resp.Header.Del("ETag")
		}
		return nil
	}

	switch {
	case handler.IsSpotifyHost(host):
		if gate.GateBlocked || profile.IsAppDisabled("spotify") {
			return nil
		}
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		out := handler.RewriteSpotifyResponse(path, body)
		replaceBody(resp, out)
		resp.Header.Del("ETag")
		resp.Header.Set("Cache-Control", "no-store")

	case handler.IsYouTubeHost(host):
		if gate.GateBlocked || profile.IsAppDisabled("youtube") || !handler.IsYouTubeEngineRoute(path) {
			return nil
		}
		origEnc := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding")))
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		// readAndClose already gunzipped gzip bodies, while br stays compressed
		engInEnc := "identity"
		if origEnc == "br" {
			engInEnc = "br"
		}
		if out, outEnc, ok := handler.RewriteYouTubeViaEngine(req.Context(), req.URL.RequestURI(), engInEnc, req.Header.Get("User-Agent"), handler.ClientIPFromRequest(req), body); ok {
			replaceBody(resp, out)
			if outEnc != "" && outEnc != "identity" {
				resp.Header.Set("Content-Encoding", outEnc)
			}
			resp.Header.Set("Content-Type", "application/x-protobuf")
			return nil
		}
		out := handler.RewriteYouTubeResponse(path, body)
		replaceBody(resp, out)
		if origEnc == "br" {
			resp.Header.Set("Content-Encoding", "br")
		}

	case isFirebaseHost(host):
		if strings.Contains(path, "/projects/") && !strings.Contains(path, "locket-4252a") && !strings.Contains(path, "/projects/test/") {
			return nil
		}
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		if os.Getenv("RC_RAW_DUMP") == "1" && len(body) > 5000 && resp.StatusCode == 200 {
			_ = os.WriteFile("/app/data/rc_raw_dump.json", body, 0644)
		}
		if id := handler.FirebaseInstanceID(body); id != "" {
			slog.Info("rc-fetch-device", "host", host, "app_instance_id", id, "in", len(body))
		}
		out, err := handler.InjectFirebaseForProfile(body, s.catalog, s.cfg.FrameWorkers, &effective, &gate, profile)
		if err != nil {
			slog.Info("rc-inject-fail", "host", host, "path", path, "status", resp.StatusCode, "in", len(body), "err", err)
			replaceBody(resp, body)
			return nil
		}
		replaceBody(resp, out)
		// Upstream co the tra 403/4xx kem object "error" (vd thieu ?key=). App Firebase SDK
		// gap status != 200 la vut bo toan bo config -> khong co flag nao duoc ap.
		// Body da duoc bom day du entries nen ep ve 200 cho SDK doc.
		upstreamStatus := resp.StatusCode
		resp.StatusCode = http.StatusOK
		slog.Info("rc-inject-ok", "host", host, "path", path, "upstream", upstreamStatus, "in", len(body), "out", len(out))
		resp.Header.Set("Content-Type", "application/json; charset=utf-8")
		resp.Header.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(out)))
		resp.Header.Set("Cache-Control", "no-store")

	case isRevenueCatHost(host):
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		if gate.GateBlocked {
			replaceBody(resp, body)
			return nil
		}
		rcBundle := req.Header.Get("X-Client-Bundle-ID")
		if rcBundle == "" {
			rcBundle = req.Header.Get("X-RevenueCat-App-Bundle-ID")
		}
		out, err := handler.InjectRevenueCatForRequest(body, req.Header.Get("User-Agent"), rcBundle, req.URL.String())
		if err != nil {
			replaceBody(resp, body)
			return nil
		}
		resp.StatusCode = http.StatusOK
		replaceBody(resp, out)
		slog.Info("rc-revenuecat-ok", "host", host, "path", path, "in", len(body), "out", len(out))
		resp.Header.Set("Content-Type", "application/json; charset=utf-8")
		resp.Header.Del("ETag")
		resp.Header.Set("Cache-Control", "no-store")
		resp.Header.Set("ETag", handler.SyntheticETag(out))
		resp.Header.Set("Cache-Control", "max-age=300")

	case isLocketHost(host):
		if gate.GateBlocked {
			return nil
		}
		body, err := readAndClose(resp)
		if err != nil {
			return err
		}
		if handler.IsGetLatestMoment(path) && effective.WidgetFrameEnabled && !gate.GateBlocked {
			frameURL := ""
			if s.catalog != nil && len(s.catalog.Frames) > 0 {
				chosen := handler.DailyWidgetFrame(s.catalog.Frames)
				if effective.WidgetFrameID != "" && effective.WidgetFrameID != "daily" {
					for _, f := range s.catalog.Frames {
						if strings.EqualFold(f.ID, effective.WidgetFrameID) {
							chosen = f
							break
						}
					}
				}
				frameURL = chosen.URL
				if p := handler.ResolveLocalFrameFile(chosen.File, s.cfg.LocalFramesDirs); p != "" {
					frameURL = p
				}
			}
			localDirs := s.cfg.LocalFramesDirs
			if cu := profile.ActiveWidgetFrameURL(s.catalog); cu != "" {
				frameURL = cu
				if profile != nil {
					uDir := filepath.Join(filepath.Dir(s.cfg.SettingsFile), "custom_assets", profile.Username)
					localDirs = append([]string{uDir}, localDirs...)
				}
			}
			dim := effective.WidgetFrameSize
			if dim <= 0 {
				dim = s.cfg.WidgetFrameSize
			}
			out := handler.RewriteGetLatestMomentWidget(
				req.Context(),
				body,
				frameURL,
				localDirs,
				s.cfg.WidgetCacheDir,
				s.cfg.PublicBaseURL,
				dim,
			)
			replaceBody(resp, out)
			resp.Header.Set("Content-Type", "application/json; charset=utf-8")
			return nil
		}

		if handler.IsFeedOrFriendsEndpoint(path) {
			replaceBody(resp, body)
			return nil
		}
		if strings.Contains(strings.ToLower(path), "getfilters") {
			effective.DazzCamEnabled = effective.DazzCamEnabled && !gate.GateBlocked
			effective.AICameraEnabled = effective.AICameraEnabled && gate.AllowedAI && !gate.GateBlocked
			// App doc danh muc trong result.data.filters: gop catalog cua Locket
			// (remoteFilters/createdFilters) voi catalog khung cua VPS vao cung mot cho.
			filtered := handler.BuildAppGetFiltersPayloadForProfile(body, effective, profile)
			// App gap status != 200 la vut bo toan bo danh muc filter -> ep 200.
			if !gate.GateBlocked {
				resp.StatusCode = http.StatusOK
			}
			resp.Header.Del("Content-Length")
			resp.Header.Set("Content-Type", "application/json; charset=utf-8")
			resp.Header.Del("ETag")
			resp.Header.Set("Cache-Control", "no-store")
			replaceBody(resp, filtered)
			slog.Info("getfilters-ok", "host", host, "path", path, "upstream", len(body), "out", len(filtered))
			return nil
		}
		if !gate.GateBlocked {
			switch resp.StatusCode {
			case http.StatusBadRequest, http.StatusPaymentRequired, http.StatusForbidden:
				resp.StatusCode = http.StatusOK
			}
		}
		if os.Getenv("RC_RAW_DUMP") == "1" && resp.StatusCode == http.StatusOK && len(body) > 500 {
			lp := strings.ToLower(path)
			if strings.Contains(lp, "getmomentoverlaydata") {
				_ = os.WriteFile("/app/data/overlay_data_dump.json", body, 0644)
			} else if strings.Contains(lp, "getmomentoverlayrecommendations") {
				_ = os.WriteFile("/app/data/overlay_rec_dump.json", body, 0644)
			}
		}
		lpOverlay := strings.ToLower(path)
		if strings.Contains(lpOverlay, "getmomentoverlaydata") || strings.Contains(lpOverlay, "getmomentoverlayrecommendations") {
			out := handler.RewriteMomentOverlayResponse(body, &effective, &gate, profile)
			if !gate.GateBlocked {
				resp.StatusCode = http.StatusOK
			}
			replaceBody(resp, out)
			resp.Header.Set("Content-Type", "application/json; charset=utf-8")
			resp.Header.Del("ETag")
			resp.Header.Set("Cache-Control", "no-store")
			return nil
		}
		out := handler.RewriteLocketAPIForUser(body, &effective, &gate)
		replaceBody(resp, out)
		resp.Header.Set("Content-Type", "application/json; charset=utf-8")
		resp.Header.Del("ETag")
		resp.Header.Set("Cache-Control", "no-store")
	}

	return nil
}

func (s *proxyServer) proxyError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Warn("upstream error", "host", r.Host, "path", r.URL.Path, "error", err)
	// A dead upstream must not turn into a network error for the app: on entitlement
	// paths answer the unlocked payload, so the client still sees an active VIP.
	if app := handler.VNAppHostMatch(config.NormalizeHost(r.Host)); app != "" {
		if out, ok := handler.SynthForApp(app, r.URL.Path); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(out)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = w.Write([]byte(`{"ok":false,"error":"upstream_error","service":"locket-vps-gateway"}`))
}

func classifyService(host string) string {
	switch {
	case handler.IsSpotifyHost(host):
		return "spotify"
	case handler.IsYouTubeHost(host):
		return "youtube"
	case isStorageHost(host):
		return "storage"
	case isRevenueCatHost(host):
		return "revenuecat"
	case isFirebaseHost(host):
		return "firebase"
	case handler.VNAppHostMatch(host) != "":
		return handler.VNAppHostMatch(host)
	case handler.IsNNATHost(host):
		return "nnat"
	case isLocketHost(host):
		return "locket"
	default:
		return "other"
	}
}

func isMediaUploadOrStream(host string, r *http.Request) bool {
	if isStorageHost(host) || isMediaPath(r.URL.Path) {
		return true
	}
	if r.Header.Get("X-Goog-Upload-Protocol") != "" || r.Header.Get("X-Goog-Upload-Command") != "" {
		return true
	}
	if handler.VNAppHostMatch(host) == "soundcloud" {
		p := strings.ToLower(r.URL.Path)
		if strings.HasPrefix(p, "/media/") || strings.Contains(p, "/stream") {
			return true
		}
	}
	if handler.IsSpotifyHost(host) || handler.IsYouTubeHost(host) || isRevenueCatHost(host) ||
		isFirebaseHost(host) || isLocketHost(host) || handler.VNAppHostMatch(host) != "" || handler.IsNNATHost(host) {
		return false
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	return strings.Contains(ct, "octet-stream") || strings.Contains(ct, "video/") || strings.Contains(ct, "image/")
}

func (s *proxyServer) handleMITM(w http.ResponseWriter, r *http.Request) {
	ip := handler.ClientIPFromRequest(r)
	if uid := handler.ExtractLocketUIDFromRequest(r); uid != "" {
		if strings.TrimSpace(r.Header.Get("X-Locket-UID")) == "" {
			r.Header.Set("X-Locket-UID", uid)
		}
		if s.profiles != nil {
			s.profiles.BindUIDIP(uid, ip)
		}
	}
	if s.shield != nil {
		if ok, reason := s.shield.Allow(ip, s.aiko.TotalActiveConns()); !ok {
			handler.WriteAikoBlocked(w, reason)
			return
		}
	}
	if !s.mitmLimiter.Allow(ip) {
		if s.shield != nil {
			s.shield.RecordStrike(ip, "mitm_rate_limit")
		}
		handler.WriteRateLimited(w)
		return
	}

	switch r.URL.Path {
	case "/health", "/healthz":
		s.writeHealth(w)
		return
	case "/version":
		s.writeVersion(w)
		return
	}

	host := config.NormalizeHost(r.Host)
	service := classifyService(host)

	if !s.aiko.AcquireConn(ip, service) {
		if s.shield != nil {
			s.shield.RecordStrike(ip, "aiko_conn_limit")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"ok":false,"error":"aiko_conn_limit_exceeded"}`))
		return
	}
	defer s.aiko.ReleaseConn(ip, service)

	start := time.Now()
	action := "proxy"
	var bytesIn int64
	if r.Body != nil {
		cr := &handler.CountingReader{R: r.Body}
		r.Body = struct {
			io.Reader
			io.Closer
		}{cr, r.Body}
		defer func() {
			bytesIn = cr.Bytes
		}()
	}

	cw := &statusCaptureWriter{ResponseWriter: w}
	defer func() {
		status := cw.status
		if status == 0 {
			status = http.StatusOK
		}
		s.aiko.RecordTraffic(service, ip, r.Method, host, r.URL.Path, status, time.Since(start), bytesIn, cw.bytesOut, action)
	}()

	// Layer 2: Locket Camera Engine generated outputs (/uploads/...) on cloudfunctions host (before media-stream)
	if strings.Contains(host, "cloudfunctions") && strings.HasPrefix(r.URL.Path, "/uploads/") && s.cfg.AIFilterURL != "" {
		if aiTarget, uErr := url.Parse(s.cfg.AIFilterURL); uErr == nil && aiTarget.Host != "" {
			action = "ai-engine-upload"
			rp := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: aiTarget.Scheme, Host: aiTarget.Host})
			rp.ServeHTTP(cw, r)
			return
		}
	}

	// Dedicated zero-copy media upload/download lane (avoids head-of-line queue blocking)
	if isMediaUploadOrStream(host, r) && !isGenerateFilteredImage(r.URL.Path) {
		action = "media-stream"
		s.mediaProxy.ServeHTTP(cw, r)
		return
	}

	// Layer 4: YouTube 5 URL rules (googlevideo ctier=L 302, &oad 200, videoplayback stream, stats/pagead/ptracking/qoe 200)
	if strings.HasSuffix(host, ".googlevideo.com") && !strings.HasPrefix(host, "redirector") {
		q := r.URL.Query()
		if strings.EqualFold(q.Get("ctier"), "L") {
			action = "yt-ctier-302"
			q.Del("ctier")
			loc := "https://" + host + r.URL.Path
			if enc := q.Encode(); enc != "" {
				loc += "?" + enc
			}
			cw.Header().Set("Location", loc)
			cw.Header().Set("Cache-Control", "no-store")
			cw.WriteHeader(http.StatusFound)
			return
		}
		if q.Has("oad") || strings.Contains(strings.ToLower(r.URL.RawQuery), "&oad") {
			action = "yt-oad-200"
			cw.Header().Set("Cache-Control", "no-store")
			cw.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(strings.ToLower(r.URL.Path), "/videoplayback") {
			action = "yt-video-stream"
			s.mediaProxy.ServeHTTP(cw, r)
			return
		}
	}
	if handler.IsYouTubeHost(host) && handler.IsYouTubeAdEndpoint(r.URL.RequestURI()) {
		action = "yt-ad-strip"
		cw.Header().Set("Cache-Control", "no-store")
		cw.WriteHeader(http.StatusOK)
		return
	}

	// Layer 4: Meitu dedicated ad/splash/popup endpoint short-circuit
	if vnApp := handler.VNAppHostMatch(host); vnApp != "" && handler.IsVNAppAdRejectEndpoint(vnApp, r.URL.Path) {
		tenantKey := s.resolveTenant(r)
		userHint := strings.TrimSpace(r.Header.Get("X-Locket-UID"))
		if userHint == "" {
			userHint = strings.TrimSpace(r.Header.Get("X-Locket-Username"))
		}
		effective := s.settings.EffectiveForHost(tenantKey)
		gate := s.settings.ResolveUserGate(userHint, tenantKey)
		if profile := s.profiles.Resolve(tenantKey, ip, userHint); profile != nil {
			profile.ApplyPerUserControlToSettingsAndGate(&effective, &gate)
		}
		allowReject := !gate.GateBlocked
		if effective.EnabledVNApps != nil {
			if on, set := effective.EnabledVNApps[vnApp]; set && !on {
				allowReject = false
			}
		}
		if allowReject {
			action = vnApp + "-ad-strip"
			cw.Header().Set("Content-Type", "application/json; charset=utf-8")
			cw.Header().Set("Cache-Control", "no-store")
			cw.WriteHeader(http.StatusOK)
			_, _ = cw.Write([]byte(`{"code":0,"msg":"ok","data":{}}`))
			return
		}
	}

	// Layer 3: Spotify 9.1.98+ ad/upsell short-circuit (403 per SPOTIFY_REJECT_RULE_V1, 200 {} on /pendragon)
	if handler.IsSpotifyHost(host) && handler.IsSpotifyAdRejectEndpoint(r.URL.Path) {
		action = "sp-ad-reject"
		if strings.Contains(strings.ToLower(r.URL.Path), "/pendragon") {
			cw.Header().Set("Content-Type", "application/json; charset=utf-8")
			cw.WriteHeader(http.StatusOK)
			_, _ = cw.Write([]byte(`{}`))
			return
		}
		cw.WriteHeader(http.StatusForbidden)
		return
	}

	// Layer 1.5: Firebase RC real-time channel -> 204, khong cho upstream ghi de
	// config da inject (client chi cai DNS, khong co module chan).
	if strings.Contains(host, "remoteconfigrealtime") {
		action = "rc-realtime-blocked"
		cw.Header().Set("Cache-Control", "no-store")
		cw.WriteHeader(http.StatusNoContent)
		return
	}

	// Layer 2: changeProfileInfo -> 200 + Gold badge (honors JayTeam User Gate + per-user badge)
	if handler.IsChangeProfileInfo(r.URL.Path) {
		tenantKey := s.resolveTenant(r)
		userHint := strings.TrimSpace(r.Header.Get("X-Locket-UID"))
		if userHint == "" {
			userHint = strings.TrimSpace(r.Header.Get("X-Locket-Username"))
		}
		effective := s.settings.EffectiveForHost(tenantKey)
		gate := s.settings.ResolveUserGate(userHint, tenantKey)
		if profile := s.profiles.Resolve(tenantKey, ip, userHint); profile != nil {
			profile.ApplyPerUserControlToSettingsAndGate(&effective, &gate)
			s.profiles.TouchSession(profile, ip, r.Header.Get("User-Agent"))
		}
		if gate.GateBlocked {
			action = "gate-blocked"
			cw.Header().Set("Content-Type", "application/json; charset=utf-8")
			cw.Header().Set("X-LocketVPS-User-Gate", gate.Mode)
			cw.WriteHeader(http.StatusForbidden)
			_, _ = cw.Write([]byte(`{"ok":false,"error":"gate_blocked"}`))
			return
		}
		action = "gold-badge"
		out := handler.RewriteLocketAPIForUser(handler.ChangeProfileInfoMockResponse(), &effective, &gate)
		cw.Header().Set("Content-Type", "application/json; charset=utf-8")
		cw.WriteHeader(http.StatusOK)
		_, _ = cw.Write(out)
		return
	}

	// Layer 2: generateFilteredImage -> Multi-shot Photobooth (Locket_Camera_Engine) | 2048px PNG | AI Filter
	if isGenerateFilteredImage(r.URL.Path) && r.Body != nil {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBytes))
		if err != nil {
			r.Body = io.NopCloser(bytes.NewReader(nil))
		} else {
			r.Body = io.NopCloser(bytes.NewReader(body))
			photoURL, filterID := handler.ExtractPhotoURLAndFilterID(body)
			tenantKey := s.resolveTenant(r)
			userHint := strings.TrimSpace(r.Header.Get("X-Locket-UID"))
			if userHint == "" {
				userHint = strings.TrimSpace(r.Header.Get("X-Locket-Username"))
			}
			effective := s.settings.EffectiveForHost(tenantKey)
			gate := s.settings.ResolveUserGate(userHint, tenantKey)

			if gate.GateBlocked {
				action = "gate-blocked"
				if photoURL != "" {
					mock := handler.BuildMockFilterResponse(photoURL)
					cw.Header().Set("Content-Type", "application/json; charset=utf-8")
					cw.Header().Set("X-LocketVPS-User-Gate", gate.Mode)
					cw.WriteHeader(http.StatusOK)
					_, _ = cw.Write(mock)
					return
				}
			}

			if photoURL != "" && handler.IsMultiShotPhotobooth(filterID) && s.cfg.AIFilterURL != "" {
				frameURL := handler.ResolveOverlayFrameURL(filterID)
				pbBody := handler.InjectFrameURLIntoBody(body, frameURL)
				if pbOut, pbStatus, pbErr := handler.CallAIFilterEngineWithTenant(r.Context(), s.cfg.AIFilterURL, r.Header, pbBody, tenantKey); pbErr == nil && pbStatus == http.StatusOK {
					pbOut = handler.RewriteEngineOutputURLs(pbOut)
					action = "photobooth-engine"
					cw.Header().Set("Content-Type", "application/json; charset=utf-8")
					cw.Header().Set("Content-Length", strconv.Itoa(len(pbOut)))
					cw.Header().Set("X-LocketVPS-Frame-Source", "locket-camera-engine-pb")
					cw.WriteHeader(http.StatusOK)
					_, _ = cw.Write(pbOut)
					return
				}
			}

			if photoURL != "" && handler.IsOverlayOrPhotoboothFilter(filterID) {
				action = "frame-png-2048"
				frameURL := handler.ResolveOverlayFrameURL(filterID)
				if frameURL != "" {
					dim := effective.WidgetFrameSize
					if dim <= 0 {
						dim = s.cfg.WidgetFrameSize
					}
					if out, err := handler.BurnFrameWithDirs(r.Context(), photoURL, frameURL, s.cfg.LocalFramesDirs, dim, true); err == nil {
						cw.Header().Set("Content-Type", "application/json; charset=utf-8")
						cw.Header().Set("Content-Length", strconv.Itoa(len(out)))
						cw.Header().Set("X-LocketVPS-Frame-Source", "vps-png-2048")
						cw.WriteHeader(http.StatusOK)
						_, _ = cw.Write(out)
						return
					}
				}
				mock := handler.BuildMockFilterResponse(photoURL)
				cw.Header().Set("Content-Type", "application/json; charset=utf-8")
				cw.Header().Set("Content-Length", strconv.Itoa(len(mock)))
				cw.Header().Set("X-LocketVPS-Frame-Source", "client-composite")
				cw.WriteHeader(http.StatusOK)
				_, _ = cw.Write(mock)
				return
			}

			if !gate.AllowedAI && photoURL != "" {
				action = "gate-ai-blocked"
				mock := handler.BuildMockFilterResponse(photoURL)
				cw.Header().Set("Content-Type", "application/json; charset=utf-8")
				cw.Header().Set("X-LocketVPS-User-Gate", gate.Mode)
				cw.WriteHeader(http.StatusOK)
				_, _ = cw.Write(mock)
				return
			}

			if effective.AICameraEnabled && gate.AllowedAI && s.cfg.AIFilterURL != "" {
				uidHint := userHint
				if uidHint == "" {
					uidHint = ip
				}
				allowedCredit, denyReason := s.settings.CheckAndConsumeAICredit(uidHint, tenantKey)
				if !allowedCredit {
					action = "ai-" + denyReason
					if photoURL != "" {
						mock := handler.BuildMockFilterResponse(photoURL)
						cw.Header().Set("Content-Type", "application/json; charset=utf-8")
						cw.Header().Set("X-LocketVPS-AI-Credit", denyReason)
						cw.WriteHeader(http.StatusOK)
						_, _ = cw.Write(mock)
						return
					}
				} else if aiOut, aiStatus, aiErr := handler.CallAIFilterEngineWithTenant(r.Context(), s.cfg.AIFilterURL, r.Header, body, tenantKey); aiErr == nil && aiStatus == http.StatusOK {
					aiOut = handler.RewriteEngineOutputURLs(aiOut)
					action = "ai-filter"
					cw.Header().Set("Content-Type", "application/json; charset=utf-8")
					cw.Header().Set("Content-Length", strconv.Itoa(len(aiOut)))
					cw.Header().Set("X-LocketVPS-AI-Source", "locket-camera-engine")
					cw.WriteHeader(http.StatusOK)
					_, _ = cw.Write(aiOut)
					return
				}
			}

			r = r.WithContext(context.WithValue(r.Context(), ctxKeyFilter, &filterInfo{
				ID:       filterID,
				PhotoURL: photoURL,
			}))
		}
	}

	// [NNAT] Pre-upstream synthetic responses (iTranslate / PDFExpert refresh / Nicegram)
	if handler.IsNNATHost(host) {
		nnatTenant := s.resolveTenant(r)
		nnatHint := strings.TrimSpace(r.Header.Get("X-Locket-UID"))
		if nnatHint == "" {
			nnatHint = strings.TrimSpace(r.Header.Get("X-Locket-Username"))
		}
		nnatGate := s.settings.ResolveUserGate(nnatHint, nnatTenant)
		nnatBlocked := nnatGate.GateBlocked
		if profile := s.profiles.Resolve(nnatTenant, ip, nnatHint); profile != nil {
			profile.ApplyPerUserControlToSettingsAndGate(nil, &nnatGate)
			if nnatGate.GateBlocked || profile.IsAppDisabled("nnat") {
				nnatBlocked = true
			}
		}
		if !nnatBlocked {
			if preBody, ok := handler.HandleNNATPreRequest(host, r.URL.Path); ok {
				action = "nnat-pre"
				cw.Header().Set("Content-Type", "application/json; charset=utf-8")
				cw.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
				cw.Header().Set("Content-Length", strconv.Itoa(len(preBody)))
				cw.WriteHeader(http.StatusOK)
				_, _ = cw.Write(preBody)
				return
			}
		}
	}

	if !s.upstream.acquire(r.Context()) {
		action = "shed-503"
		cw.Header().Set("Content-Type", "application/json; charset=utf-8")
		cw.WriteHeader(http.StatusServiceUnavailable)
		_, _ = cw.Write([]byte(`{"ok":false,"error":"upstream_busy","service":"locket-vps-gateway"}`))
		return
	}
	defer s.upstream.release()

	action = "mitm-" + service
	s.proxy.ServeHTTP(cw, r)
}

func (s *proxyServer) tlsConfig() *tls.Config {
	cipherSuites := []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
	}
	nextProtos := []string{"h2", "http/1.1"}

	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		MaxVersion:   tls.VersionTLS13,
		CipherSuites: cipherSuites,
		NextProtos:   nextProtos,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			host := config.NormalizeHost(hello.ServerName)
			if host == "" {
				return nil, errors.New("missing SNI, rejecting connection")
			}
			if !s.cfg.IsAllowedHost(host) {
				s.log.Warn("rejected host outside allow-list or in auth passthrough", "sni", hello.ServerName)
				return nil, fmt.Errorf("host %q not permitted for MITM", host)
			}
			cert, err := s.cache.GetOrForge(host)
			if err != nil {
				s.log.Error("leaf cert forge failed", "host", host, "error", err)
				return nil, err
			}
			hostNextProtos := nextProtos
			if host == "api.locketcamera.com" {
				hostNextProtos = []string{"http/1.1"}
			}
			return &tls.Config{
				Certificates: []tls.Certificate{*cert},
				MinVersion:   tls.VersionTLS12,
				MaxVersion:   tls.VersionTLS13,
				CipherSuites: cipherSuites,
				NextProtos:   hostNextProtos,
			}, nil
		},
	}
}

func (s *proxyServer) writeHealth(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true,"service":"` + s.cfg.Service + `","version":"` + s.cfg.Version + `"}`))
}

func (s *proxyServer) writeVersion(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	frames := 0
	if s.catalog != nil {
		frames = len(s.catalog.Frames)
	}
	payload := map[string]any{
		"ok":                true,
		"service":           s.cfg.Service,
		"version":           s.cfg.Version,
		"started_at":        s.startedAt.UTC().Format(time.RFC3339),
		"uptime_s":          int64(time.Since(s.startedAt).Seconds()),
		"allowed_hosts":     s.cfg.AllowedHosts,
		"auth_passthrough":  s.cfg.AuthPassthrough,
		"frame_workers":     s.cfg.FrameWorkers,
		"frames":            frames,
		"widget_frame_size": s.cfg.WidgetFrameSize,
		"cert_cache":        s.cache.Len(),
	}
	writeJSON(w, payload)
}

func filterInfoFrom(ctx context.Context) (*filterInfo, bool) {
	if ctx == nil {
		return nil, false
	}
	info, ok := ctx.Value(ctxKeyFilter).(*filterInfo)
	if !ok || info == nil {
		return nil, false
	}
	return info, true
}

func isFirebaseHost(host string) bool {
	return strings.HasPrefix(host, "firebaseremoteconfig.") ||
		strings.HasPrefix(host, "www.remoteconfig.") ||
		host == "remoteconfig.googleapis.com"
}

func isRevenueCatHost(host string) bool {
	return host == "api.revenuecat.com" ||
		host == "api.rc-backup.com" ||
		host == "rev.cat" ||
		strings.HasSuffix(host, ".revenuecat.com")
}

func isLocketHost(host string) bool {
	return host == "locketcamera.com" || strings.HasSuffix(host, ".locketcamera.com") ||
		host == "locket.camera" || strings.HasSuffix(host, ".locket.camera") ||
		strings.HasSuffix(host, "cloudfunctions.net")
}

func isStorageHost(host string) bool {
	return host == "firebasestorage.googleapis.com" || host == "storage.googleapis.com"
}

func isGenerateFilteredImage(path string) bool {
	return strings.Contains(strings.ToLower(path), "generatefilteredimage")
}

func stripCacheHeaders(h http.Header) {
	for _, key := range []string{
		"Accept-Encoding",
		"If-None-Match",
		"If-Modified-Since",
		"X-RevenueCat-ETag",
		"X-Goog-If-None-Match",
		"X-Goog-ETag",
		"X-Firebase-RC-ETag",
		"Cache-Control",
		"Pragma",
	} {
		h.Del(key)
	}
	for key := range h {
		switch strings.ToLower(key) {
		case "accept-encoding", "if-none-match", "if-modified-since", "x-revenuecat-etag", "x-goog-if-none-match", "x-goog-etag", "x-firebase-rc-etag", "cache-control", "pragma":
			h.Del(key)
		}
	}
}

func isMediaPath(path string) bool {
	p := strings.ToLower(path)
	mediaExts := []string{
		".jpg", ".jpeg", ".jfif", ".png", ".webp", ".heic", ".heif", ".gif", ".bmp", ".tif", ".tiff",
		".mp4", ".mov", ".m4v", ".m3u8", ".ts", ".webm",
		".mp3", ".m4a", ".aac", ".wav", ".opus", ".flac",
	}
	for _, ext := range mediaExts {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}

func readAndClose(resp *http.Response) ([]byte, error) {
	if resp.Body == nil {
		return nil, nil
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") || (len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b) {
		gz, gzErr := gzip.NewReader(bytes.NewReader(raw))
		if gzErr == nil {
			defer gz.Close()
			if dec, decErr := io.ReadAll(io.LimitReader(gz, maxResponseBytes)); decErr == nil {
				return dec, nil
			}
		}
	}
	return raw, nil
}

func replaceBody(resp *http.Response, body []byte) {
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Transfer-Encoding")
}
