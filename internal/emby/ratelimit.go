package emby

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// failureLimiter blocks a key after too many failures within a sliding window.
// It is intentionally in-memory: limits protect a single process and reset on
// restart, which is appropriate for brute-force mitigation on a home server.
type failureLimiter struct {
	mu      sync.Mutex
	entries map[string]*failureEntry
	now     func() time.Time
	window  time.Duration
	block   time.Duration
	max     int
}

type failureEntry struct {
	count        int
	windowStart  time.Time
	blockedUntil time.Time
}

func newFailureLimiter(max int, window, block time.Duration) *failureLimiter {
	return &failureLimiter{
		entries: map[string]*failureEntry{},
		now:     time.Now,
		window:  window,
		block:   block,
		max:     max,
	}
}

func (l *failureLimiter) allow(key string) (bool, time.Duration) {
	if l == nil || key == "" {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.entries) > 4096 {
		for k, e := range l.entries {
			if now.After(e.blockedUntil) && now.Sub(e.windowStart) > l.window {
				delete(l.entries, k)
			}
		}
	}
	e := l.entries[key]
	if e == nil {
		return true, 0
	}
	if now.Before(e.blockedUntil) {
		return false, e.blockedUntil.Sub(now)
	}
	if now.Sub(e.windowStart) > l.window {
		e.count = 0
		e.windowStart = time.Time{}
	}
	return true, 0
}

func (l *failureLimiter) fail(key string) {
	if l == nil || key == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e := l.entries[key]
	if e == nil || now.Sub(e.windowStart) > l.window {
		e = &failureEntry{windowStart: now}
		l.entries[key] = e
	}
	e.count++
	if e.count >= l.max {
		e.blockedUntil = now.Add(l.block)
		e.count = 0
		e.windowStart = now
	}
}

func (l *failureLimiter) reset(key string) {
	if l == nil || key == "" {
		return
	}
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}

// windowLimiter is a simple fixed-window request counter per key.
type windowLimiter struct {
	mu      sync.Mutex
	entries map[string]*windowEntry
	now     func() time.Time
	window  time.Duration
	max     int
}

type windowEntry struct {
	start time.Time
	count int
}

func newWindowLimiter(max int, window time.Duration) *windowLimiter {
	return &windowLimiter{
		entries: map[string]*windowEntry{},
		now:     time.Now,
		window:  window,
		max:     max,
	}
}

func (l *windowLimiter) allow(key string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.entries) > 4096 {
		for k, e := range l.entries {
			if now.Sub(e.start) > l.window {
				delete(l.entries, k)
			}
		}
	}
	e := l.entries[key]
	if e == nil || now.Sub(e.start) > l.window {
		l.entries[key] = &windowEntry{start: now, count: 1}
		return true
	}
	if e.count >= l.max {
		return false
	}
	e.count++
	return true
}

// clientIP returns the peer address without trusting X-Forwarded-For headers.
// Deployers behind a reverse proxy should enforce rate limits there as well.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func retryAfterSeconds(d time.Duration) int {
	sec := int((d + time.Second - 1) / time.Second)
	if sec < 1 {
		sec = 1
	}
	return sec
}
