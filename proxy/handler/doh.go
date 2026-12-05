package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/nhb-1201/public_b1s_locket/config"
)

const dohTTL = 60

// DoHHandler implements an RFC 8484 DNS-over-HTTPS gateway directly on the VPS.
//   - Ad domains -> 0.0.0.0 sinkhole
//   - Auth/Identity domains -> real upstream IP (passthrough, never MITM)
//   - Target MITM domains -> VPS_IP (A record) / NODATA (AAAA so iOS uses IPv4 MITM)
//   - Everything else -> forwarded to UpstreamDoH (default 1.1.1.1)
type DoHHandler struct {
	cfg      *config.Config
	client   *http.Client
	Binder   *TenantSessionBinder
	Profiles *UserProfileStore
	// Scope, when set, restricts VPS-IP answers to one app's hostnames.
	// Every other name is resolved upstream like normal (per-app isolation).
	Scope *AppScope
}

// NewDoHHandler creates a VPS DoH gateway handler.
func NewDoHHandler(cfg *config.Config) *DoHHandler {
	return &DoHHandler{
		cfg: cfg,
		client: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

func extractDoHTenant(r *http.Request) string {
	if t := strings.TrimSpace(r.URL.Query().Get("tenant")); t != "" {
		return t
	}
	if t := strings.TrimSpace(r.URL.Query().Get("token")); t != "" {
		return t
	}
	p := strings.TrimPrefix(r.URL.Path, "/fly")
	if strings.HasPrefix(p, "/dns-query/") {
		rest := strings.TrimPrefix(p, "/dns-query/")
		rest = strings.SplitN(rest, "/", 2)[0]
		return strings.TrimSpace(rest)
	}
	return ""
}

// ServeHTTP handles /dns-query, /dns-query/<tenant>, /fly/dns-query, and JSON queries.
func (d *DoHHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	dohTenant := extractDoHTenant(r)
	tokenBlocked := d.Profiles != nil && dohTenant != "" && d.Profiles.IsTokenBlockedOrPaused(dohTenant)
	if dohTenant != "" && !tokenBlocked {
		cip := ClientIPFromRequest(r)
		if d.Binder != nil {
			d.Binder.Bind(cip, dohTenant)
		}
		if d.Profiles != nil {
			d.Profiles.RecordDoHAccess(dohTenant, cip, r.Header.Get("User-Agent"))
		}
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "accept, content-type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	accept := strings.ToLower(r.Header.Get("Accept"))
	ctype := strings.ToLower(r.Header.Get("Content-Type"))

	// JSON DoH API (?name=example.com&type=A)
	if r.Method == http.MethodGet && (r.URL.Query().Get("name") != "" || strings.Contains(accept, "application/dns-json")) && r.URL.Query().Get("dns") == "" {
		d.handleJSON(w, r)
		return
	}

	// Friendly browser check when someone opens /dns-query?token=... directly in a browser
	if r.Method == http.MethodGet && r.URL.Query().Get("dns") == "" && r.URL.Query().Get("name") == "" && !strings.Contains(accept, "application/dns-message") {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"service":"LocketVPS DoH Gateway","status":"ready","note":"Đây là endpoint DNS-over-HTTPS (RFC 8484). Hãy tải file .mobileconfig hoặc dán link này vào Cài đặt DNS iOS / AdGuard / Shadowrocket."}`))
		return
	}

	// Wire RFC 8484 (POST body or GET ?dns=base64url)
	var wire []byte
	var err error
	if r.Method == http.MethodPost && (strings.Contains(ctype, "application/dns-message") || ctype == "") {
		wire, err = io.ReadAll(io.LimitReader(r.Body, 4096))
	} else if dnsParam := r.URL.Query().Get("dns"); dnsParam != "" {
		wire, err = base64.RawURLEncoding.DecodeString(dnsParam)
		if err != nil {
			wire, err = base64.StdEncoding.DecodeString(dnsParam)
		}
	}
	if err != nil || len(wire) < 12 {
		writeDoHJSONError(w, http.StatusBadRequest, "invalid DNS query")
		return
	}

	qName, qType, qEnd, ok := parseDNSWireQuestion(wire)
	if !ok {
		writeDoHJSONError(w, http.StatusBadRequest, "malformed DNS wire message")
		return
	}

	host := config.NormalizeHost(qName)

	// Per-app scope: only this app's hosts are pulled onto the VPS. Anything else
	// (other apps, Apple/Google services, the open internet) is resolved upstream
	// exactly as it would be without the profile installed.
	if d.Scope != nil && !d.Scope.Matches(host) {
		upWire, status, ferr := d.forwardWireUpstream(wire)
		if ferr != nil || len(upWire) < 12 {
			writeDoHJSONError(w, http.StatusBadGateway, "upstream DoH unreachable")
			return
		}
		w.Header().Set("Content-Type", "application/dns-message")
		w.Header().Set("Cache-Control", "max-age=60")
		w.WriteHeader(status)
		_, _ = w.Write(upWire)
		return
	}

	if tokenBlocked {
		upWire, status, ferr := d.forwardWireUpstream(wire)
		if ferr != nil || len(upWire) < 12 {
			writeDoHJSONError(w, http.StatusBadGateway, "upstream DoH unreachable")
			return
		}
		w.Header().Set("Content-Type", "application/dns-message")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		_, _ = w.Write(upWire)
		return
	}
	if d.cfg.IsAdSinkholeHost(host) {
		ip := ""
		if qType == 1 {
			ip = "0.0.0.0"
		}
		respWire := buildDNSWireAResponse(wire[:qEnd], ip, 300)
		writeWireResponse(w, respWire)
		return
	}

	if d.cfg.IsAllowedHost(host) && !d.cfg.IsAuthPassthroughHost(host) && d.cfg.VPSIP != "" {
		ip := ""
		if qType == 1 {
			ip = d.cfg.VPSIP
		}
		respWire := buildDNSWireAResponse(wire[:qEnd], ip, dohTTL)
		writeWireResponse(w, respWire)
		return
	}

	// Passthrough (including Auth/Identity) -> upstream DoH (1.1.1.1)
	upWire, status, err := d.forwardWireUpstream(wire)
	if err != nil || len(upWire) < 12 {
		writeDoHJSONError(w, http.StatusBadGateway, "upstream DoH unreachable")
		return
	}
	w.Header().Set("Content-Type", "application/dns-message")
	w.Header().Set("Cache-Control", "max-age=60")
	w.WriteHeader(status)
	_, _ = w.Write(upWire)
}

func (d *DoHHandler) handleJSON(w http.ResponseWriter, r *http.Request) {
	name := config.NormalizeHost(r.URL.Query().Get("name"))
	qType := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("type")))
	if qType == "" {
		qType = "A"
	}
	if name == "" {
		writeDoHJSONError(w, http.StatusBadRequest, "missing name parameter")
		return
	}

	jsonBlocked := d.Profiles != nil && extractDoHTenant(r) != "" && d.Profiles.IsTokenBlockedOrPaused(extractDoHTenant(r))
	scoped := !jsonBlocked && (d.Scope == nil || d.Scope.Matches(name))

	if scoped && d.cfg.IsAdSinkholeHost(name) {
		ans := []map[string]any{}
		if qType == "A" {
			ans = append(ans, map[string]any{"name": name, "type": 1, "TTL": 300, "data": "0.0.0.0"})
		}
		writeDoHJSON(w, name, qType, ans, "Sinkholed by VPS AdBlock")
		return
	}

	if scoped && d.cfg.IsAllowedHost(name) && !d.cfg.IsAuthPassthroughHost(name) && d.cfg.VPSIP != "" {
		ans := []map[string]any{}
		if qType == "A" {
			ans = append(ans, map[string]any{"name": name, "type": 1, "TTL": dohTTL, "data": d.cfg.VPSIP})
		}
		writeDoHJSON(w, name, qType, ans, "Routed to VPS MITM Proxy")
		return
	}

	// Passthrough via upstream JSON DoH
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, d.cfg.UpstreamDoH+"?name="+name+"&type="+qType, nil)
	if err != nil {
		writeDoHJSONError(w, http.StatusInternalServerError, "upstream request build failed")
		return
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := d.client.Do(req)
	if err != nil {
		writeDoHJSONError(w, http.StatusBadGateway, "upstream DoH error")
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	w.Header().Set("Content-Type", "application/dns-json; charset=utf-8")
	w.Header().Set("Cache-Control", "max-age=60")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}

func (d *DoHHandler) forwardWireUpstream(wire []byte) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodPost, d.cfg.UpstreamDoH, bytes.NewReader(wire))
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := d.client.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	return body, resp.StatusCode, err
}

func writeWireResponse(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "application/dns-message")
	w.Header().Set("Cache-Control", "max-age=60")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func writeDoHJSON(w http.ResponseWriter, name, qType string, answers []map[string]any, comment string) {
	typeCode := 1
	if qType == "AAAA" {
		typeCode = 28
	}
	payload := map[string]any{
		"Status": 0,
		"TC":     false,
		"RD":     true,
		"RA":     true,
		"AD":     false,
		"CD":     false,
		"Question": []map[string]any{
			{"name": name, "type": typeCode},
		},
		"Answer":  answers,
		"Comment": comment,
	}
	w.Header().Set("Content-Type", "application/dns-json; charset=utf-8")
	w.Header().Set("Cache-Control", "max-age=60")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeDoHJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"Status": 2, "error": msg})
}

func parseDNSWireQuestion(msg []byte) (name string, qType uint16, qEnd int, ok bool) {
	if len(msg) < 17 {
		return "", 0, 0, false
	}
	qdCount := binary.BigEndian.Uint16(msg[4:6])
	if qdCount == 0 {
		return "", 0, 0, false
	}
	idx := 12
	var labels []string
	for idx < len(msg) {
		l := int(msg[idx])
		idx++
		if l == 0 {
			break
		}
		if l > 63 || idx+l > len(msg) {
			return "", 0, 0, false
		}
		labels = append(labels, string(msg[idx:idx+l]))
		idx += l
	}
	if idx+4 > len(msg) || len(labels) == 0 {
		return "", 0, 0, false
	}
	qType = binary.BigEndian.Uint16(msg[idx : idx+2])
	qEnd = idx + 4
	return strings.Join(labels, "."), qType, qEnd, true
}

func buildDNSWireAResponse(question []byte, ipStr string, ttl uint32) []byte {
	out := make([]byte, len(question))
	copy(out, question)

	// Set QR=1, preserve RD, set RA=1, RCODE=0
	out[2] = 0x80 | (question[2] & 0x01)
	out[3] = 0x80
	binary.BigEndian.PutUint16(out[4:6], 1)
	binary.BigEndian.PutUint16(out[8:10], 0)
	binary.BigEndian.PutUint16(out[10:12], 0)

	ip := net.ParseIP(ipStr).To4()
	if ip == nil {
		binary.BigEndian.PutUint16(out[6:8], 0)
		return out
	}

	binary.BigEndian.PutUint16(out[6:8], 1)
	rr := make([]byte, 16)
	binary.BigEndian.PutUint16(rr[0:2], 0xC00C) // Pointer to offset 12
	binary.BigEndian.PutUint16(rr[2:4], 1)      // TYPE A
	binary.BigEndian.PutUint16(rr[4:6], 1)      // CLASS IN
	binary.BigEndian.PutUint32(rr[6:10], ttl)
	binary.BigEndian.PutUint16(rr[10:12], 4) // RDLENGTH
	copy(rr[12:16], ip)
	return append(out, rr...)
}
