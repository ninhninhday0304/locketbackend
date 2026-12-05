package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

type cachedFrameThumb struct {
	data []byte
	etag string
}

var frameThumbCache sync.Map

func buildDownscaledFramePNG(src []byte, maxDim int) []byte {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return src
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || (w <= maxDim && h <= maxDim) {
		return src
	}
	nw, nh := w, h
	if w >= h {
		nw = maxDim
		nh = h * maxDim / w
	} else {
		nh = maxDim
		nw = w * maxDim / h
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	rgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy := y * h / nh
		for x := 0; x < nw; x++ {
			sx := x * w / nw
			offS := rgba.PixOffset(sx, sy)
			offD := dst.PixOffset(x, y)
			copy(dst.Pix[offD:offD+4], rgba.Pix[offS:offS+4])
		}
	}
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&out, dst); err != nil || out.Len() == 0 {
		return src
	}
	return out.Bytes()
}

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

	if engine, err := url.Parse(s.cfg.AIFilterURL); err == nil && engine.Host != "" &&
		(engine.Scheme == "http" || engine.Scheme == "https") {
		mux.Handle("/api/locket/getFilters", &httputil.ReverseProxy{
			Rewrite: func(req *httputil.ProxyRequest) {
				req.SetURL(&url.URL{Scheme: engine.Scheme, Host: engine.Host})
				req.SetXForwarded()
				req.Out.URL.Path = "/getFilters"
				req.Out.URL.RawPath = ""
				stripCacheHeaders(req.Out.Header)
			},
			ModifyResponse: func(resp *http.Response) error {
				req := resp.Request
				tenant := s.resolveTenant(req)
				userHint := strings.TrimSpace(req.Header.Get("X-Locket-UID"))
				if userHint == "" {
					userHint = strings.TrimSpace(req.Header.Get("X-Locket-Username"))
				}
				effective := s.settings.EffectiveForHost(tenant)
				gate := s.settings.ResolveUserGate(userHint, tenant)
				effective.DazzCamEnabled = effective.DazzCamEnabled && !gate.GateBlocked
				effective.AICameraEnabled = effective.AICameraEnabled && gate.AllowedAI && !gate.GateBlocked
				body, err := readAndClose(resp)
				if err != nil {
					return err
				}
				if resp.StatusCode != http.StatusOK {
					// Upstream loi (400/403...) thi van tra catalog cua VPS, app khong duoc thay loi.
					body = nil
				}
				profile := s.profiles.Resolve(tenant, handler.ClientIPFromRequest(req), userHint)
				if profile != nil {
					profile.ApplyPerUserControlToSettingsAndGate(&effective, &gate)
				}
				replaceBody(resp, handler.BuildAppGetFiltersPayloadForProfile(body, effective, profile))
				resp.StatusCode = http.StatusOK
				resp.Header.Set("Content-Type", "application/json; charset=utf-8")
				resp.Header.Del("ETag")
				resp.Header.Set("Cache-Control", "no-store")
				return nil
			},
		})
	}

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

	// ---- Per-app DoH scopes + one installable profile per app (no token) ----
	appBase := strings.TrimRight(strings.TrimSuffix(strings.TrimRight(s.cfg.DoHURL, "/"), "/dns-query"), "/")
	if appBase == "" {
		appBase = strings.TrimRight(s.cfg.PublicBaseURL, "/")
	}
	appBySlug := make(map[string]handler.AppScope, len(s.appScopes))
	for i := range s.appScopes {
		sc := s.appScopes[i]
		appBySlug[sc.Slug] = sc
		scoped := *s.doh
		scoped.Scope = &s.appScopes[i]
		mux.Handle("/d/"+sc.Slug+"/dns-query", &scoped)
		mux.Handle("/d/"+sc.Slug+"/dns-query/", &scoped)
	}

	mux.HandleFunc("/d/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/d/"), "/")
		if rest == "" || rest == "index.html" {
			writeAppProfileIndex(w, appBase, s.appScopes)
			return
		}
		if !strings.HasSuffix(rest, ".mobileconfig") {
			http.NotFound(w, r)
			return
		}
		slug := strings.ToLower(strings.TrimSuffix(rest, ".mobileconfig"))
		sc, ok := appBySlug[slug]
		if !ok {
			http.NotFound(w, r)
			return
		}
		profileDomains := make([]string, 0, len(sc.Hosts))
		seenDomain := make(map[string]bool, len(sc.Hosts))
		for _, h := range sc.Hosts {
			// iOS SupplementalMatchDomains takes a suffix, not "*.example.com".
			d := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(h)), "*.")
			if d == "" || seenDomain[d] {
				continue
			}
			seenDomain[d] = true
			profileDomains = append(profileDomains, d)
		}
		body := buildAppMobileConfig(s.ca.RootDER(), appBase+"/d/"+sc.Slug+"/dns-query", sc.Name, sc.Slug, profileDomains)
		w.Header().Set("Content-Type", "application/x-apple-aspen-config")
		w.Header().Set("Content-Disposition", `attachment; filename="DNS-`+sc.Slug+`.mobileconfig"`)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})

	mux.HandleFunc("/dns", func(w http.ResponseWriter, r *http.Request) {
		writeAppProfileIndex(w, appBase, s.appScopes)
	})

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
			wantThumb := r.URL.Query().Get("thumb") == "1" || r.URL.Query().Get("w") != ""
			maxDim := 160
			if wq, err := strconv.Atoi(r.URL.Query().Get("w")); err == nil && wq >= 64 && wq <= 400 {
				maxDim = wq
				wantThumb = true
			}
			cacheKey := ""
			if wantThumb {
				cacheKey = p + "@" + strconv.Itoa(maxDim)
				if v, ok := frameThumbCache.Load(cacheKey); ok {
					cached := v.(cachedFrameThumb)
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "image/png")
					w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
					w.Header().Set("ETag", cached.etag)
					if r.Header.Get("If-None-Match") == cached.etag {
						w.WriteHeader(http.StatusNotModified)
						return
					}
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(cached.data)
					return
				}
			}
			if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
				out := data
				if wantThumb {
					out = buildDownscaledFramePNG(data, maxDim)
				}
				sum := sha1.Sum(out)
				etag := `"` + hex.EncodeToString(sum[:8]) + `"`
				if wantThumb && cacheKey != "" {
					frameThumbCache.Store(cacheKey, cachedFrameThumb{data: out, etag: etag})
				}
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
				w.Header().Set("ETag", etag)
				if r.Header.Get("If-None-Match") == etag {
					w.WriteHeader(http.StatusNotModified)
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(out)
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
	s.registerCustomizerRoutes(mux)

	serveMobileConfig := func(w http.ResponseWriter, r *http.Request) {
		if s.shield != nil {
			var active int64
			if s.aiko != nil {
				active = s.aiko.TotalActiveConns()
			}
			if ok, reason := s.shield.Allow(handler.ClientIP(r.RemoteAddr), active); !ok {
				handler.WriteAikoBlocked(w, reason)
				return
			}
		}
		if !s.staticLimiter.Allow(handler.ClientIP(r.RemoteAddr)) {
			if s.shield != nil {
				s.shield.RecordStrike(handler.ClientIP(r.RemoteAddr), "static_rate_limit")
			}
			writeStaticRateLimited(w)
			return
		}
		tenant := strings.TrimSpace(r.URL.Query().Get("tenant"))
		rawUser := strings.TrimSpace(r.URL.Query().Get("u"))
		if rawUser == "" {
			rawUser = strings.TrimSpace(r.URL.Query().Get("username"))
		}
		mode := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("mode")))
		dohURL := s.cfg.DoHURL
		profileName := "LocketVPS All-In-One (MITM + DoH)"
		payloadID := "vn.locketvps.profile"
		fileName := "LocketGold-VPS.mobileconfig"
		if s.profiles != nil && rawUser != "" {
			if p, ok := s.profiles.GetOrCreate(rawUser); ok {
				dohURL = strings.TrimRight(dohURL, "/") + "/" + p.DoHToken
				profileName = "LocketGold — @" + p.Username
				idSuffix := p.UID
				if idSuffix == "" {
					idSuffix = p.Username
				}
				payloadID = "com.locketgold.doh." + idSuffix
				fileName = "LocketGold_" + p.Username + ".mobileconfig"
				if mode == "" && p.DNSMode != "" {
					mode = p.DNSMode
				}
			}
		} else if tenant != "" {
			dohURL = strings.TrimRight(dohURL, "/") + "/" + tenant
			payloadID = "com.locketgold.doh." + handler.NormalizeLocketUsername(tenant)
		}

		var domains []string
		if mode == "clean" {
			domains = cleanHeyLocketDomains()
		} else {
			domains = s.cfg.DoHMatchDomains()
			hasRT := false
			for _, d := range domains {
				if d == "firebaseremoteconfigrealtime.googleapis.com" {
					hasRT = true
					break
				}
			}
			if !hasRT {
				domains = append(domains, "firebaseremoteconfigrealtime.googleapis.com")
			}
		}

		var body []byte
		if tenant == "" && rawUser == "" && mode != "clean" {
			if b, err := os.ReadFile(s.cfg.MobileConfigPath); err == nil {
				body = b
			}
		}
		if len(body) == 0 {
			body = buildCustomMobileConfig(s.ca.RootDER(), dohURL, domains, profileName, payloadID)
		}
		body = signMobileConfigPKCS7(body)
		setSecurityHeaders(w)
		w.Header().Set("Content-Type", "application/x-apple-aspen-config")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
		w.Header().Set("Cache-Control", "no-store")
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

func cleanHeyLocketDomains() []string {
	return []string{
		"api.revenuecat.com", "revenuecat.com", "analytics.revenuecat.com", "rc-cdn.revenuecat.com",
		"sdk.revenuecat.com", "gateway.revenuecat.com", "errors.revenuecat.com", "identity.revenuecat.com",
		"customer.revenuecat.com", "subscriptions.revenuecat.com", "api.rc-backup.com", "rc-backup.com",
		"firebaseremoteconfig.googleapis.com", "firebaseremoteconfigrealtime.googleapis.com",
		"us-central1-locket-4252a.cloudfunctions.net", "api.locketcamera.com",
		"spclient.wg.spotify.com", "spclient.spotify.com", "gae2-spclient.spotify.com", "gew4-spclient.spotify.com", "guc3-spclient.spotify.com", "spotify.com", "audio-ak-spotify-com.akamaized.net",
		"youtubei.googleapis.com", "youtube.googleapis.com", "www.youtube.com", "m.youtube.com", "youtube.com", "*.youtube.com",
		"redirector.googlevideo.com", "s.youtube.com", "s2.youtube.com", "ytimg.com", "ggpht.com",
		"api-mobile.soundcloud.com", "soundcloud.com",
		"googleads.g.doubleclick.net", "pagead2.googlesyndication.com", "ad.doubleclick.net", "pubads.g.doubleclick.net",
		"securepubads.g.doubleclick.net", "imasdk.googleapis.com", "ads.youtube.com", "ad.youtube.com", "googlesyndication.com",
		"doubleclick.net", "googleadservices.com", "adservice.google.com", "adservice.google.com.vn", "2mdn.net", "ads6.youtube.com",
		"video-ad-stats.googlevideo.com", "partnerad.l.google.com", "video-stats.l.google.com", "oad.googlevideo.com", "ctier.googlevideo.com",
		"gads.current.spotify.com", "crashdump.spotify.com", "adclick.g.doubleclick.net", "adeventtracker.spotify.com",
		"ads-fa.spotify.com", "analytics.spotify.com", "log.spotify.com", "amplitude.com",
	}
}

func signMobileConfigPKCS7(xmlBody []byte) []byte {
	if len(xmlBody) == 0 || xmlBody[0] != '<' {
		return xmlBody
	}
	certPath, keyPath := "/app/certs/fullchain.pem", "/app/certs/privkey.pem"
	if _, err := os.Stat(certPath); err != nil {
		certPath, keyPath = "/app/ca/root-ca.crt", "/app/ca/root-ca.key"
	}
	if _, err := os.Stat(certPath); err != nil {
		return xmlBody
	}
	if _, err := os.Stat(keyPath); err != nil {
		return xmlBody
	}
	tmpIn, err := os.CreateTemp("", "mc_in_*.mobileconfig")
	if err != nil {
		return xmlBody
	}
	inPath := tmpIn.Name()
	_, _ = tmpIn.Write(xmlBody)
	_ = tmpIn.Close()
	defer os.Remove(inPath)

	tmpOut, err := os.CreateTemp("", "mc_out_*.mobileconfig")
	if err != nil {
		return xmlBody
	}
	outPath := tmpOut.Name()
	_ = tmpOut.Close()
	defer os.Remove(outPath)

	cmd := exec.Command("openssl", "smime", "-sign",
		"-in", inPath, "-out", outPath,
		"-signer", certPath, "-inkey", keyPath, "-certfile", certPath,
		"-outform", "DER", "-nodetach")
	if cmd.Run() == nil {
		if signed, err := os.ReadFile(outPath); err == nil && len(signed) > len(xmlBody) {
			return signed
		}
	}
	return xmlBody
}

func buildMobileConfig(caDER []byte, dohURL string, domains []string) []byte {
	return buildCustomMobileConfig(caDER, dohURL, domains, "LocketVPS All-In-One (MITM + DoH)", "vn.locketvps.profile")
}

func buildCustomMobileConfig(caDER []byte, dohURL string, domains []string, profileName, payloadID string) []byte {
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
	b.WriteString("\t<key>PayloadDisplayName</key>\n\t<string>" + xmlEscape(profileName) + "</string>\n")
	b.WriteString("\t<key>PayloadIdentifier</key>\n\t<string>" + xmlEscape(payloadID) + "</string>\n")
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
