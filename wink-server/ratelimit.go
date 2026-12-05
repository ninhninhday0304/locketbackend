package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	limiterMaxBuckets = 20000
	limiterBucketTTL  = 10 * time.Minute
)

type rateBucket struct {
	tokens float64
	last   time.Time
}

// Limiter implements a thread-safe per-IP token bucket.
type Limiter struct {
	mu           sync.Mutex
	buckets      map[string]*rateBucket
	burst        float64
	refillPerSec float64
}

func NewLimiter(burst, refillPerMin int) *Limiter {
	if burst <= 0 {
		burst = 1
	}
	if refillPerMin <= 0 {
		refillPerMin = 1
	}
	return &Limiter{
		buckets:      make(map[string]*rateBucket),
		burst:        float64(burst),
		refillPerSec: float64(refillPerMin) / 60.0,
	}
}

func (l *Limiter) Allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	for k, v := range l.buckets {
		if now.Sub(v.last) > limiterBucketTTL {
			delete(l.buckets, k)
		}
	}
	if len(l.buckets) >= limiterMaxBuckets {
		cutoff := now.Add(-2 * time.Minute)
		for k, v := range l.buckets {
			if v.last.Before(cutoff) {
				delete(l.buckets, k)
			}
		}
	}

	b, ok := l.buckets[key]
	if !ok {
		b = &rateBucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens += elapsed * l.refillPerSec
	}
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func clientIPFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	ip := net.ParseIP(peer)
	if ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if parsed := net.ParseIP(xri); parsed != nil {
				return parsed.String()
			}
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			first := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
			if parsed := net.ParseIP(first); parsed != nil {
				return parsed.String()
			}
		}
	}
	return peer
}
