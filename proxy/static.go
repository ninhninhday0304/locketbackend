package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

var transparent1x1PNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
	0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

func (s *proxyServer) newStaticServer() *http.Server {
	return &http.Server{
		Addr:              ":" + s.cfg.StaticPort,
		Handler:           s.newStaticHandler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
}

func (s *proxyServer) newStaticHandler() http.Handler {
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
	mux.HandleFunc("/robots.txt", robotsHandler)

	// Built-in VPS DoH Gateway (RFC 8484 wire + JSON + tenant-scoped /dns-query/<tenant>)
	if s.doh != nil {
		mux.Handle("/dns-query", s.doh)
		mux.Handle("/dns-query/", s.doh)
		mux.Handle("/fly/dns-query", s.doh)
		mux.Handle("/fly/dns-query/", s.doh)
	}

	// Local VPS frame catalog & PNG asset endpoints
	mux.HandleFunc("/frames", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(handler.ManifestJSON())
	})

	mux.HandleFunc("/f/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/f/")
		id = strings.TrimSpace(strings.SplitN(id, "/", 2)[0])
		if id == "" || strings.Contains(id, "..") {
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(transparent1x1PNG)
			return
		}
		target := id
		if s.catalog != nil {
			for _, f := range s.catalog.Frames {
				if strings.EqualFold(f.ID, id) && f.File != "" {
					target = f.File
					break
				}
			}
		}
		if p := handler.ResolveLocalFrameFile(target, s.cfg.LocalFramesDirs); p != "" {
			if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "public, max-age=86400")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
				return
			}
		}
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(transparent1x1PNG)
	})

	mux.HandleFunc("/widget-framed/", func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		if name == "" || name == "." || strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		fullPath := filepath.Join(s.cfg.WidgetCacheDir, name)
		data, err := os.ReadFile(fullPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	// Public feature flags endpoint for Web Photobooth & clients (no restart needed)
	mux.HandleFunc("/api/features", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		tenant := r.URL.Query().Get("tenant")
		if tenant == "" {
			tenant = r.Header.Get("X-Locket-Tenant")
		}
		f := s.settings.GetFeatures(tenant)
		writeJSON(w, map[string]any{
			"ok":          true,
			"dazz_cam":    f.DazzCam,
			"rv_map":      f.RVMap,
			"tag_mention": f.TagMention,
			"updated_at":  f.UpdatedAt,
		})
	})

	// Admin feature switches endpoint (GET/PUT)
	mux.HandleFunc("/admin/api/features", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			f := s.settings.GetFeatures("")
			writeJSON(w, map[string]any{
				"ok":          true,
				"dazz_cam":    f.DazzCam,
				"rv_map":      f.RVMap,
				"tag_mention": f.TagMention,
				"updated_at":  f.UpdatedAt,
			})
			return
		}
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			raw, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read body failed"})
				return
			}
			cur := s.settings.GetFeatures("")
			var req struct {
				DazzCam    *bool `json:"dazz_cam"`
				RVMap      *bool `json:"rv_map"`
				TagMention *bool `json:"tag_mention"`
			}
			if err := json.Unmarshal(raw, &req); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
				return
			}
			dazz, rv, tag := cur.DazzCam, cur.RVMap, cur.TagMention
			if req.DazzCam != nil {
				dazz = *req.DazzCam
			}
			if req.RVMap != nil {
				rv = *req.RVMap
			}
			if req.TagMention != nil {
				tag = *req.TagMention
			}
			updated, err := s.settings.SetFeatures(dazz, rv, tag)
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{
				"ok":          true,
				"dazz_cam":    updated.DazzCam,
				"rv_map":      updated.RVMap,
				"tag_mention": updated.TagMention,
				"updated_at":  updated.UpdatedAt,
			})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	// --- Admin Telemetry, Live Logs, Locket Settings & Web Con (CTV) API ---
	mux.HandleFunc("/admin/api/telemetry", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		snap := map[string]any{
			"ok":         true,
			"service":    s.cfg.Service,
			"version":    s.cfg.Version,
			"uptime_s":   int64(time.Since(s.startedAt).Seconds()),
			"cert_cache": s.cache.Len(),
		}
		if s.aiko != nil {
			snap["aiko"] = s.aiko.SnapshotTelemetry()
		}
		if s.catalog != nil {
			snap["frames_count"] = len(s.catalog.Frames)
		}
		writeJSON(w, snap)
	}))

	mux.HandleFunc("/admin/api/logs", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		q := r.URL.Query().Get("q")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		var logs []handler.AikoLogEntry
		if s.aiko != nil {
			logs = s.aiko.RecentLogs(svc, q, limit)
		}
		writeJSON(w, map[string]any{
			"ok":    true,
			"count": len(logs),
			"logs":  logs,
		})
	}))

	mux.HandleFunc("/admin/api/locket-settings", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSON(w, map[string]any{
				"ok":   true,
				"data": s.settings.SanitizedSnapshot(),
			})
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read body failed"})
				return
			}
			var g handler.GlobalLocketSettings
			if err := json.Unmarshal(raw, &g); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
				return
			}
			if err := s.settings.UpdateGlobal(g); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "data": s.settings.SanitizedSnapshot()})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	s.registerAdminExtendedRoutes(mux)

	mux.HandleFunc("/admin/api/ctv-tenants", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{
				"ok":      true,
				"tenants": s.settings.Snapshot().Tenants,
			})
		case http.MethodPost, http.MethodPut:
			raw, err := io.ReadAll(io.LimitReader(r.Body, 512*1024))
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read body failed"})
				return
			}
			var t handler.CTVTenantConfig
			if err := json.Unmarshal(raw, &t); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
				return
			}
			if err := s.settings.UpsertTenant(t); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "tenants": s.settings.Snapshot().Tenants})
		case http.MethodDelete:
			id := strings.TrimSpace(r.URL.Query().Get("tenant_id"))
			if id == "" {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "tenant_id required"})
				return
			}
			if err := s.settings.DeleteTenant(id); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "tenants": s.settings.Snapshot().Tenants})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	s.registerTopupAndPartnerRoutes(mux)

	serveMobileConfig := func(w http.ResponseWriter, r *http.Request) {
		clientIP := handler.ClientIPFromRequest(r)
		if s.shield != nil {
			var active int64
			if s.aiko != nil {
				active = s.aiko.TotalActiveConns()
			}
			if ok, reason := s.shield.Allow(clientIP, active); !ok {
				handler.WriteAikoBlocked(w, reason)
				return
			}
		}
		if !s.staticLimiter.Allow(clientIP) {
			if s.shield != nil {
				s.shield.RecordStrike(clientIP, "static_rate_limit")
			}
			writeStaticRateLimited(w)
			return
		}
		tenant := strings.TrimSpace(r.URL.Query().Get("tenant"))
		dohURL := s.cfg.DoHURL
		if (strings.HasPrefix(strings.ToLower(dohURL), "http://") || strings.Contains(dohURL, "127.0.0.1") || strings.Contains(dohURL, "localhost")) &&
			r.Host != "" && !strings.Contains(r.Host, "127.0.0.1") && !strings.Contains(r.Host, "localhost") {
			dohURL = "https://" + r.Host + "/dns-query"
		}
		if tenant != "" {
			dohURL = strings.TrimRight(dohURL, "/") + "/" + tenant
		}
		var body []byte
		if tenant == "" {
			if b, err := os.ReadFile(s.cfg.MobileConfigPath); err == nil {
				body = b
			}
		}
		if len(body) == 0 {
			body = buildMobileConfig(s.ca.RootDER(), dohURL, s.cfg.AllowedHosts)
		}
		setSecurityHeaders(w)
		w.Header().Set("Content-Type", "application/x-apple-aspen-config")
		w.Header().Set("Content-Disposition", `attachment; filename="LocketGold-VPS.mobileconfig"`)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
	mux.HandleFunc("/LocketGold-VPS.mobileconfig", serveMobileConfig)
	mux.HandleFunc("/B1sTeam-LocketGold.mobileconfig", serveMobileConfig)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		setSecurityHeaders(w)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      true,
			"service": s.cfg.Service,
			"version": s.cfg.Version,
			"mode":    "vps-self-hosted",
			"endpoints": []string{
				"/healthz",
				"/version",
				"/dns-query",
				"/frames",
				"/f/{id}",
				"/widget-framed/{file}",
				"/LocketGold-VPS.mobileconfig",
				"/admin/api/telemetry",
				"/admin/api/logs",
				"/admin/api/locket-settings",
				"/admin/api/ctv-tenants",
			},
		})
	})

	return mux
}

func (s *proxyServer) withAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Admin-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		expected := ""
		if s.cfg != nil {
			expected = strings.TrimSpace(s.cfg.AdminAPISecret)
		}
		if expected == "" {
			writeJSONStatus(w, http.StatusServiceUnavailable, map[string]any{
				"ok":    false,
				"error": "admin_api_disabled_missing_secret",
			})
			return
		}

		provided := strings.TrimSpace(r.Header.Get("X-Admin-Key"))
		if provided == "" {
			provided = strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Authorization")), "Bearer ")
		}
		if len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			writeJSONStatus(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func robotsHandler(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
}

func setSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("X-Permitted-Cross-Domain-Policies", "none")
	h.Set("X-Robots-Tag", "noindex, nofollow")
}

func writeJSON(w http.ResponseWriter, payload map[string]any) {
	writeJSONStatus(w, http.StatusOK, payload)
}

func writeJSONStatus(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeStaticRateLimited(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Retry-After", "60")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(`{"ok":false,"error":"rate_limited","service":"locket-vps-gateway"}`))
}

func buildMobileConfig(caDER []byte, dohURL string, domains []string) []byte {
	var b strings.Builder

	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>PayloadContent</key>\n\t<array>\n")

	b.WriteString("\t\t<dict>\n")
	b.WriteString("\t\t\t<key>PayloadCertificateFileName</key>\n\t\t\t<string>LocketVPS-Root-CA.cer</string>\n")
	b.WriteString("\t\t\t<key>PayloadContent</key>\n\t\t\t<data>\n")
	b.WriteString(wrapBase64(base64.StdEncoding.EncodeToString(caDER), 76))
	b.WriteString("\n\t\t\t</data>\n")
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>Root CA noi bo cho VPS MITM Gateway (Locket / Spotify / YouTube / VN Apps).</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>LocketVPS Root CA</string>\n")
	b.WriteString("\t\t\t<key>PayloadEnabled</key>\n\t\t\t<true/>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>vn.locketvps.rootca</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>LocketVPS</string>\n")
	b.WriteString("\t\t\t<key>PayloadType</key>\n\t\t\t<string>com.apple.security.root</string>\n")
	b.WriteString("\t\t\t<key>PayloadUUID</key>\n\t\t\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadVersion</key>\n\t\t\t<integer>1</integer>\n")
	b.WriteString("\t\t</dict>\n")

	b.WriteString("\t\t<dict>\n")
	b.WriteString("\t\t\t<key>DNSSettings</key>\n\t\t\t<dict>\n")
	b.WriteString("\t\t\t\t<key>DNSProtocol</key>\n\t\t\t\t<string>HTTPS</string>\n")
	b.WriteString("\t\t\t\t<key>ServerURL</key>\n\t\t\t\t<string>" + xmlEscape(dohURL) + "</string>\n")
	b.WriteString("\t\t\t\t<key>SupplementalMatchDomains</key>\n\t\t\t\t<array>\n")
	for _, d := range domains {
		b.WriteString("\t\t\t\t\t<string>" + xmlEscape(d) + "</string>\n")
	}
	b.WriteString("\t\t\t\t</array>\n")
	b.WriteString("\t\t\t</dict>\n")
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>DoH Gateway tu host tren VPS cho Locket / Spotify / YouTube / VN Apps.</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>LocketVPS — DoH Gateway</string>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>vn.locketvps.dns</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>LocketVPS</string>\n")
	b.WriteString("\t\t\t<key>PayloadType</key>\n\t\t\t<string>com.apple.dnsSettings.managed</string>\n")
	b.WriteString("\t\t\t<key>PayloadUUID</key>\n\t\t\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadVersion</key>\n\t\t\t<integer>1</integer>\n")
	b.WriteString("\t\t\t<key>ProhibitDisablement</key>\n\t\t\t<false/>\n")
	b.WriteString("\t\t</dict>\n")

	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>PayloadDescription</key>\n\t<string>LocketVPS Hybrid MITM + DoH Profile — Gold + Frames + AI + YouTube + Spotify + VN Apps.</string>\n")
	b.WriteString("\t<key>PayloadDisplayName</key>\n\t<string>LocketVPS All-In-One (MITM + DoH)</string>\n")
	b.WriteString("\t<key>PayloadIdentifier</key>\n\t<string>vn.locketvps.profile</string>\n")
	b.WriteString("\t<key>PayloadOrganization</key>\n\t<string>LocketVPS</string>\n")
	b.WriteString("\t<key>PayloadRemovalDisallowed</key>\n\t<false/>\n")
	b.WriteString("\t<key>PayloadScope</key>\n\t<string>System</string>\n")
	b.WriteString("\t<key>PayloadType</key>\n\t<string>Configuration</string>\n")
	b.WriteString("\t<key>PayloadUUID</key>\n\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t<key>PayloadVersion</key>\n\t<integer>1</integer>\n")
	b.WriteString("</dict>\n</plist>\n")

	return []byte(b.String())
}

func wrapBase64(s string, width int) string {
	if width <= 0 {
		width = 76
	}
	var lines []string
	for len(s) > width {
		lines = append(lines, s[:width])
		s = s[width:]
	}
	if len(s) > 0 {
		lines = append(lines, s)
	}
	return strings.Join(lines, "\n")
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		now := uint64(time.Now().UnixNano())
		for i := 0; i < 8; i++ {
			b[i] = byte(now >> (8 * i))
		}
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func xmlEscape(s string) string {
	var buf strings.Builder
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}
