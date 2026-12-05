// Wink VIP Standalone MITM + DoH Server
//
// Isolated server dedicated solely to Wink (api-sub.meitu.com).
//   - :8443 TLS MITM (HTTP/2 + HTTP/1.1) with PROXY protocol support
//   - :8080 HTTP Static + RFC 8484 DoH Gateway + /wink.mobileconfig
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const maxResponseBytes = 8 << 20

type winkServer struct {
	cfg           *Config
	log           *slog.Logger
	ca            *CA
	cache         *CertCache
	doh           *DoHHandler
	proxy         *httputil.ReverseProxy
	mitmLimiter   *Limiter
	staticLimiter *Limiter
	upstreamSem   chan struct{}
	startedAt     time.Time
}

func main() {
	cfg := LoadConfig()
	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	logger.Info("Wink VIP standalone server starting",
		"version", cfg.Version,
		"port", cfg.Port,
		"static_port", cfg.StaticPort,
		"wink_hosts", cfg.AllowedHosts,
	)
	if cfg.VPSIP == "" || cfg.VPSIP == "203.0.113.10" {
		logger.Warn("VPS_IP is unset or placeholder — DoH will not route Wink host to this server", "vps_ip", cfg.VPSIP)
	}

	ca, err := loadRootCA(cfg)
	if err != nil {
		logger.Error("failed to load Root CA", "error", err)
		os.Exit(1)
	}
	ca.SetWildcardSANs(cfg.WildcardSANs)
	ca.SetSANs(cfg.AllowedHosts)
	logger.Info("Root CA ready", "subject", ca.Cert.Subject.String(), "sha256", ca.FingerprintSHA256())

	var dohHandler *DoHHandler
	if cfg.EnableBuiltInDoH {
		dohHandler = NewDoHHandler(cfg)
	}

	srv := &winkServer{
		cfg:           cfg,
		log:           logger,
		ca:            ca,
		cache:         NewCertCache(ca, cfg.CertCacheMax, cfg.CertCacheTTL),
		doh:           dohHandler,
		mitmLimiter:   NewLimiter(cfg.MITMBurst, cfg.MITMRefillPerMin),
		staticLimiter: NewLimiter(cfg.StaticBurst, cfg.StaticRefillPerMin),
		upstreamSem:   make(chan struct{}, cfg.UpstreamWorkers),
		startedAt:     time.Now(),
	}
	srv.proxy = srv.newReverseProxy()

	mitmSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           http.HandlerFunc(srv.handleMITM),
		TLSConfig:         srv.tlsConfig(),
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      90 * time.Second,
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
	logger.Info("Wink MITM TLS listener ready", "addr", mitmSrv.Addr)

	staticSrv := &http.Server{
		Addr:              ":" + cfg.StaticPort,
		Handler:           srv.newStaticHandler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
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
	logger.Info("Wink static + DoH HTTP listener ready", "addr", staticSrv.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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
	if raw := strings.ToLower(strings.TrimSpace(level)); raw != "" {
		if err := lvl.UnmarshalText([]byte(raw)); err != nil {
			lvl = slog.LevelInfo
		}
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}

func (s *winkServer) newReverseProxy() *httputil.ReverseProxy {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   s.cfg.MaxIdleConnsPerHost,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			if req.URL.Scheme == "" {
				req.URL.Scheme = "https"
			}
			if req.URL.Host == "" {
				req.URL.Host = req.Host
			}
			stripCacheHeaders(req.Header)
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("Alt-Svc")
			req := resp.Request
			if req == nil {
				return nil
			}
			host := normalizeHost(req.URL.Hostname())
			if !s.cfg.IsAllowedHost(host) {
				return nil
			}
			body, err := readAndClose(resp)
			if err != nil {
				return err
			}
			out := RewriteWinkResponse(req.URL.Path, body)
			replaceBody(resp, out)
			resp.Header.Del("ETag")
			resp.Header.Set("Cache-Control", "no-store")
			return nil
		},
		Transport: transport,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			s.log.Warn("upstream error", "host", r.Host, "path", r.URL.Path, "error", err)
			writeJSONStatus(w, http.StatusBadGateway, map[string]any{
				"ok":      false,
				"error":   "upstream_error",
				"service": s.cfg.Service,
			})
		},
		ErrorLog: slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
}

func (s *winkServer) handleMITM(w http.ResponseWriter, r *http.Request) {
	ip := clientIPFromRequest(r)
	if !s.mitmLimiter.Allow(ip) {
		w.Header().Set("Retry-After", "60")
		writeJSONStatus(w, http.StatusTooManyRequests, map[string]any{
			"ok":      false,
			"error":   "rate_limited",
			"service": s.cfg.Service,
		})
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

	host := normalizeHost(r.Host)
	if !s.cfg.IsAllowedHost(host) {
		writeJSONStatus(w, http.StatusForbidden, map[string]any{
			"ok":      false,
			"error":   "host_not_allowed",
			"service": s.cfg.Service,
		})
		return
	}

	select {
	case s.upstreamSem <- struct{}{}:
		defer func() { <-s.upstreamSem }()
	case <-r.Context().Done():
		writeJSONStatus(w, http.StatusServiceUnavailable, map[string]any{
			"ok":      false,
			"error":   "upstream_busy",
			"service": s.cfg.Service,
		})
		return
	}

	s.proxy.ServeHTTP(w, r)
}

func (s *winkServer) tlsConfig() *tls.Config {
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
			host := normalizeHost(hello.ServerName)
			if host == "" {
				return nil, errors.New("missing SNI, rejecting connection")
			}
			if !s.cfg.IsAllowedHost(host) {
				s.log.Warn("rejected non-wink host", "sni", hello.ServerName)
				return nil, fmt.Errorf("host %q not permitted", host)
			}
			cert, err := s.cache.GetOrForge(host)
			if err != nil {
				s.log.Error("leaf cert forge failed", "host", host, "error", err)
				return nil, err
			}
			return &tls.Config{
				Certificates: []tls.Certificate{*cert},
				MinVersion:   tls.VersionTLS12,
				MaxVersion:   tls.VersionTLS13,
				CipherSuites: cipherSuites,
				NextProtos:   nextProtos,
			}, nil
		},
	}
}

func (s *winkServer) newStaticHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		s.writeHealth(w)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		s.writeHealth(w)
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		s.writeVersion(w)
	})

	if s.doh != nil {
		mux.Handle("/dns-query", s.doh)
		mux.Handle("/dns-query/", s.doh)
	}

	serveMobileConfig := func(w http.ResponseWriter, r *http.Request) {
		ip := clientIPFromRequest(r)
		if !s.staticLimiter.Allow(ip) {
			w.Header().Set("Retry-After", "60")
			writeJSONStatus(w, http.StatusTooManyRequests, map[string]any{
				"ok":      false,
				"error":   "rate_limited",
				"service": s.cfg.Service,
			})
			return
		}
		dohURL := s.cfg.DoHURL
		if (strings.HasPrefix(strings.ToLower(dohURL), "http://") || strings.Contains(dohURL, "127.0.0.1") || strings.Contains(dohURL, "localhost")) &&
			r.Host != "" && !strings.Contains(r.Host, "127.0.0.1") && !strings.Contains(r.Host, "localhost") {
			dohURL = "https://" + r.Host + "/dns-query"
		}
		body := buildWinkMobileConfig(s.ca.RootDER(), dohURL, s.cfg.AllowedHosts)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", "application/x-apple-aspen-config")
		w.Header().Set("Content-Disposition", `attachment; filename="WinkVIP.mobileconfig"`)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
	mux.HandleFunc("/wink.mobileconfig", serveMobileConfig)
	mux.HandleFunc("/profile.mobileconfig", serveMobileConfig)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		writeJSONStatus(w, http.StatusOK, map[string]any{
			"ok":      true,
			"service": s.cfg.Service,
			"version": s.cfg.Version,
			"hosts":   s.cfg.AllowedHosts,
			"endpoints": []string{
				"/healthz",
				"/version",
				"/dns-query",
				"/wink.mobileconfig",
			},
		})
	})

	return mux
}

func (s *winkServer) writeHealth(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSONStatus(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": s.cfg.Service,
		"version": s.cfg.Version,
	})
}

func (s *winkServer) writeVersion(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSONStatus(w, http.StatusOK, map[string]any{
		"ok":            true,
		"service":       s.cfg.Service,
		"version":       s.cfg.Version,
		"started_at":    s.startedAt.UTC().Format(time.RFC3339),
		"uptime_s":      int64(time.Since(s.startedAt).Seconds()),
		"allowed_hosts": s.cfg.AllowedHosts,
		"cert_cache":    s.cache.Len(),
	})
}

func writeJSONStatus(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func stripCacheHeaders(h http.Header) {
	for key := range h {
		switch strings.ToLower(key) {
		case "accept-encoding", "if-none-match", "if-modified-since":
			h.Del(key)
		}
	}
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
