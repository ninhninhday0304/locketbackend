package handler

import (
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// AikoIPRecord tracks strike score and temporary auto-ban state per IP (inspired by Aiko-Server limiter).
type AikoIPRecord struct {
	Strikes     int       `json:"strikes"`
	BannedUntil time.Time `json:"banned_until"`
	LastReason  string    `json:"last_reason"`
	LastSeen    time.Time `json:"last_seen"`
}

// AikoShield provides Aiko-style L4/L7 Anti-DDoS mitigation:
// auto-banning flooders on strike overflow, global connection ceiling, whitelist, and under-attack tightening.
type AikoShield struct {
	mu          sync.RWMutex
	records     map[string]*AikoIPRecord
	whitelist   map[string]bool
	strikeLimit int
	banDuration time.Duration
	maxGlobal   int64
	underAttack atomic.Bool
	blockedHits atomic.Int64
	stopCh      chan struct{}
}

// NewAikoShield constructs an AikoShield instance with background cleanup.
func NewAikoShield(maxGlobal int, strikeLimit int, banDuration time.Duration) *AikoShield {
	if maxGlobal <= 0 {
		maxGlobal = 4096
	}
	if strikeLimit <= 0 {
		strikeLimit = 15
	}
	if banDuration <= 0 {
		banDuration = 5 * time.Minute
	}
	s := &AikoShield{
		records: map[string]*AikoIPRecord{},
		whitelist: map[string]bool{
			"127.0.0.1": true,
			"::1":       true,
		},
		strikeLimit: strikeLimit,
		banDuration: banDuration,
		maxGlobal:   int64(maxGlobal),
		stopCh:      make(chan struct{}),
	}
	go s.sweepLoop()
	return s
}

func (s *AikoShield) sweepLoop() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			s.mu.Lock()
			for ip, rec := range s.records {
				if now.After(rec.BannedUntil) && now.Sub(rec.LastSeen) > 10*time.Minute {
					delete(s.records, ip)
				}
			}
			s.mu.Unlock()
		case <-s.stopCh:
			return
		}
	}
}

// Close stops background sweeps cleanly.
func (s *AikoShield) Close() {
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
}

// SetUnderAttack toggles strict DDoS shedding mode (halves strike threshold & doubles ban TTL).
func (s *AikoShield) SetUnderAttack(on bool) {
	s.underAttack.Store(on)
}

func isInternalInfraIP(ip string) bool {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return false
	}
	return parsed.IsLoopback() || parsed.IsPrivate()
}

// Allow checks whitelist and active temporary ban before accepting a request.
func (s *AikoShield) Allow(ip string, globalActive int64) (bool, string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return true, ""
	}
	s.mu.RLock()
	whitelisted := s.whitelist[ip] || isInternalInfraIP(ip)
	if whitelisted {
		s.mu.RUnlock()
		return true, ""
	}
	rec := s.records[ip]
	var bannedUntil time.Time
	if rec != nil {
		bannedUntil = rec.BannedUntil
	}
	s.mu.RUnlock()

	if !bannedUntil.IsZero() && time.Now().Before(bannedUntil) {
		s.blockedHits.Add(1)
		return false, "aiko_ip_banned"
	}

	limit := s.maxGlobal
	if s.underAttack.Load() {
		limit = limit / 2
		if limit < 128 {
			limit = 128
		}
	}
	if globalActive >= limit {
		s.blockedHits.Add(1)
		return false, "aiko_global_shed"
	}
	return true, ""
}

// RecordStrike increments an IP's anomaly score and triggers auto-ban on threshold overflow.
func (s *AikoShield) RecordStrike(ip, reason string) bool {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return false
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.whitelist[ip] || isInternalInfraIP(ip) {
		return false
	}
	rec, ok := s.records[ip]
	if !ok {
		rec = &AikoIPRecord{}
		s.records[ip] = rec
	}
	if now.Sub(rec.LastSeen) > 2*time.Minute && now.After(rec.BannedUntil) {
		rec.Strikes = 0
	}
	rec.Strikes++
	rec.LastSeen = now
	rec.LastReason = reason

	thresh := s.strikeLimit
	dur := s.banDuration
	if s.underAttack.Load() {
		thresh = (thresh + 1) / 2
		dur = dur * 2
	}
	if rec.Strikes >= thresh {
		rec.BannedUntil = now.Add(dur)
		return true
	}
	return false
}

// BanIP manually bans an IP for dur.
func (s *AikoShield) BanIP(ip, reason string, dur time.Duration) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	if dur <= 0 {
		dur = s.banDuration
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.whitelist, ip)
	s.records[ip] = &AikoIPRecord{
		Strikes:     s.strikeLimit,
		BannedUntil: time.Now().Add(dur),
		LastReason:  reason,
		LastSeen:    time.Now(),
	}
}

// UnbanIP releases any temporary ban and clears strikes for ip.
func (s *AikoShield) UnbanIP(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.records, strings.TrimSpace(ip))
}

// AddWhitelist adds an IP (e.g. admin / CDN edge) to permanent bypass.
func (s *AikoShield) AddWhitelist(ip string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.whitelist[ip] = true
	delete(s.records, ip)
}

// Snapshot returns current Anti-DDoS metrics, banned IPs, and whitelist for Admin telemetry.
func (s *AikoShield) Snapshot() map[string]any {
	now := time.Now()
	s.mu.RLock()
	defer s.mu.RUnlock()

	type row struct {
		IP          string `json:"ip"`
		Strikes     int    `json:"strikes"`
		Banned      bool   `json:"banned"`
		BannedUntil string `json:"banned_until,omitempty"`
		Reason      string `json:"reason"`
	}
	rows := make([]row, 0, len(s.records))
	bannedCount := 0
	for ip, rec := range s.records {
		isBanned := now.Before(rec.BannedUntil)
		if isBanned {
			bannedCount++
		}
		if rec.Strikes > 0 || isBanned {
			until := ""
			if isBanned {
				until = rec.BannedUntil.UTC().Format(time.RFC3339)
			}
			rows = append(rows, row{
				IP:          ip,
				Strikes:     rec.Strikes,
				Banned:      isBanned,
				BannedUntil: until,
				Reason:      rec.LastReason,
			})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Strikes > rows[j].Strikes })
	if len(rows) > 50 {
		rows = rows[:50]
	}

	wl := make([]string, 0, len(s.whitelist))
	for ip := range s.whitelist {
		wl = append(wl, ip)
	}
	sort.Strings(wl)

	return map[string]any{
		"under_attack":   s.underAttack.Load(),
		"blocked_hits":   s.blockedHits.Load(),
		"banned_count":   bannedCount,
		"max_global":     s.maxGlobal,
		"strike_limit":   s.strikeLimit,
		"tracked_ips":    len(s.records),
		"whitelist":      wl,
		"top_violators":  rows,
	}
}

// WriteAikoBlocked writes a fast zero-allocation 403/429 response for blocked flooders.
func WriteAikoBlocked(w http.ResponseWriter, reason string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Aiko-Shield", reason)
	w.Header().Set("Retry-After", "300")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(`{"ok":false,"error":"` + reason + `"}`))
}
