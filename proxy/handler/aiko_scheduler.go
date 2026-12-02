package handler

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// AikoLogEntry captures a structured MITM/DoH request event for the Admin Live Logs viewer.
type AikoLogEntry struct {
	Timestamp string `json:"ts"`
	Service   string `json:"service"`
	ClientIP  string `json:"ip"`
	Method    string `json:"method"`
	Host      string `json:"host"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
	BytesIn   int64  `json:"bytes_in"`
	BytesOut  int64  `json:"bytes_out"`
	Action    string `json:"action"`
}

// ServiceStats holds lock-free atomic telemetry inspired by Aiko-Server/common/counter.
type ServiceStats struct {
	Requests  atomic.Int64
	Errors    atomic.Int64
	BytesUp   atomic.Int64
	BytesDown atomic.Int64
	Active    atomic.Int64
}

// AikoConnEntry tracks per-IP concurrent connections and last-seen time (Aiko-Server/limiter/conn.go).
type AikoConnEntry struct {
	Active   atomic.Int64
	LastSeen atomic.Int64
}

// AikoScheduler manages Aiko-style multi-lane load shedding, per-IP connection limits,
// lock-free Rx/Tx traffic counters, a pooled copy buffer, and a live ring log buffer.
type AikoScheduler struct {
	maxConnsPerIP int64
	conns         sync.Map // ip -> *AikoConnEntry
	stats         sync.Map // service -> *ServiceStats

	totalActive atomic.Int64
	totalUp     atomic.Int64
	totalDown   atomic.Int64

	logMu   sync.RWMutex
	logs    []AikoLogEntry
	logHead int
	logCap  int

	bufPool sync.Pool
	stopCh  chan struct{}
}

// NewAikoScheduler creates the scheduler and starts Aiko-style periodic stale-IP sweeping.
func NewAikoScheduler(maxConnsPerIP, logCapacity int) *AikoScheduler {
	if maxConnsPerIP <= 0 {
		maxConnsPerIP = 64
	}
	if logCapacity <= 0 {
		logCapacity = 500
	}
	s := &AikoScheduler{
		maxConnsPerIP: int64(maxConnsPerIP),
		logs:          make([]AikoLogEntry, 0, logCapacity),
		logCap:        logCapacity,
		stopCh:        make(chan struct{}),
		bufPool: sync.Pool{
			New: func() any {
				b := make([]byte, 64*1024)
				return &b
			},
		},
	}
	go s.periodicSweep(2 * time.Minute)
	return s
}

func (s *AikoScheduler) periodicSweep(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			cutoff := time.Now().Add(-3 * time.Minute).Unix()
			s.conns.Range(func(k, v any) bool {
				entry := v.(*AikoConnEntry)
				if entry.Active.Load() <= 0 && entry.LastSeen.Load() < cutoff {
					s.conns.Delete(k)
				}
				return true
			})
		case <-s.stopCh:
			return
		}
	}
}

// Close stops background sweep tasks.
func (s *AikoScheduler) Close() {
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
}

// TotalActiveConns returns current global active connections across all lanes.
func (s *AikoScheduler) TotalActiveConns() int64 {
	return s.totalActive.Load()
}

// AcquireConn checks per-IP active connection limits (non-blocking) and increments counters.
func (s *AikoScheduler) AcquireConn(ip, service string) bool {
	now := time.Now().Unix()
	v, _ := s.conns.LoadOrStore(ip, &AikoConnEntry{})
	entry := v.(*AikoConnEntry)
	cur := entry.Active.Add(1)
	if cur > s.maxConnsPerIP {
		entry.Active.Add(-1)
		return false
	}
	entry.LastSeen.Store(now)
	s.totalActive.Add(1)
	st := s.getServiceStats(service)
	st.Active.Add(1)
	st.Requests.Add(1)
	return true
}

// ReleaseConn decrements active connection counts.
func (s *AikoScheduler) ReleaseConn(ip, service string) {
	if v, ok := s.conns.Load(ip); ok {
		entry := v.(*AikoConnEntry)
		if entry.Active.Add(-1) < 0 {
			entry.Active.Store(0)
		}
		entry.LastSeen.Store(time.Now().Unix())
	}
	if s.totalActive.Add(-1) < 0 {
		s.totalActive.Store(0)
	}
	st := s.getServiceStats(service)
	if st.Active.Add(-1) < 0 {
		st.Active.Store(0)
	}
}

// RecordTraffic records atomic Rx/Tx bytes and appends a structured entry to the live ring buffer.
func (s *AikoScheduler) RecordTraffic(service, ip, method, host, path string, status int, dur time.Duration, bytesIn, bytesOut int64, action string) {
	st := s.getServiceStats(service)
	if bytesIn > 0 {
		st.BytesUp.Add(bytesIn)
		s.totalUp.Add(bytesIn)
	}
	if bytesOut > 0 {
		st.BytesDown.Add(bytesOut)
		s.totalDown.Add(bytesOut)
	}
	if status >= 400 {
		st.Errors.Add(1)
	}

	entry := AikoLogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Service:   service,
		ClientIP:  ip,
		Method:    method,
		Host:      host,
		Path:      truncateStr(path, 140),
		Status:    status,
		LatencyMs: dur.Milliseconds(),
		BytesIn:   bytesIn,
		BytesOut:  bytesOut,
		Action:    action,
	}

	s.logMu.Lock()
	if len(s.logs) < s.logCap {
		s.logs = append(s.logs, entry)
	} else {
		s.logs[s.logHead] = entry
		s.logHead = (s.logHead + 1) % s.logCap
	}
	s.logMu.Unlock()
}

// SnapshotTelemetry returns real-time throughput, active connections, and per-service stats.
func (s *AikoScheduler) SnapshotTelemetry() map[string]any {
	services := map[string]any{}
	s.stats.Range(func(k, v any) bool {
		st := v.(*ServiceStats)
		services[k.(string)] = map[string]int64{
			"requests":   st.Requests.Load(),
			"errors":     st.Errors.Load(),
			"active":     st.Active.Load(),
			"bytes_up":   st.BytesUp.Load(),
			"bytes_down": st.BytesDown.Load(),
		}
		return true
	})

	onlineIPs := 0
	s.conns.Range(func(_, v any) bool {
		if v.(*AikoConnEntry).Active.Load() > 0 {
			onlineIPs++
		}
		return true
	})

	return map[string]any{
		"active_connections": s.totalActive.Load(),
		"online_ips":         onlineIPs,
		"max_conns_per_ip":   s.maxConnsPerIP,
		"total_bytes_up":     s.totalUp.Load(),
		"total_bytes_down":   s.totalDown.Load(),
		"services":           services,
	}
}

// RecentLogs returns the most recent log entries (newest first), optionally filtered.
func (s *AikoScheduler) RecentLogs(serviceFilter, query string, limit int) []AikoLogEntry {
	if limit <= 0 || limit > s.logCap {
		limit = 200
	}
	sf := strings.ToLower(strings.TrimSpace(serviceFilter))
	q := strings.ToLower(strings.TrimSpace(query))

	s.logMu.RLock()
	n := len(s.logs)
	ordered := make([]AikoLogEntry, 0, n)
	if n < s.logCap {
		for i := n - 1; i >= 0; i-- {
			ordered = append(ordered, s.logs[i])
		}
	} else {
		for i := 0; i < n; i++ {
			idx := (s.logHead - 1 - i + n) % n
			ordered = append(ordered, s.logs[idx])
		}
	}
	s.logMu.RUnlock()

	if sf == "" && q == "" {
		if len(ordered) > limit {
			return ordered[:limit]
		}
		return ordered
	}

	out := make([]AikoLogEntry, 0, limit)
	for _, e := range ordered {
		if sf != "" && strings.ToLower(e.Service) != sf {
			continue
		}
		if q != "" {
			hay := strings.ToLower(e.ClientIP + " " + e.Host + " " + e.Path + " " + e.Action)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, e)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// GetCopyBuffer implements httputil.BufferPool so zero-copy streaming lanes reuse 64KB slices.
func (s *AikoScheduler) Get() []byte {
	return *(s.bufPool.Get().(*[]byte))
}

// Put returns a buffer slice to the pool.
func (s *AikoScheduler) Put(b []byte) {
	if cap(b) >= 64*1024 {
		b = b[:64*1024]
		s.bufPool.Put(&b)
	}
}

func (s *AikoScheduler) getServiceStats(service string) *ServiceStats {
	if v, ok := s.stats.Load(service); ok {
		return v.(*ServiceStats)
	}
	st := &ServiceStats{}
	actual, _ := s.stats.LoadOrStore(service, st)
	return actual.(*ServiceStats)
}

// CountingReader wraps an io.Reader to measure upload/download byte volumes in streaming lanes.
type CountingReader struct {
	R     io.Reader
	Bytes int64
}

func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	c.Bytes += int64(n)
	return n, err
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// StatusFromResponse safely reads status code from http.Response.
func StatusFromResponse(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}
