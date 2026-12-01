package httpapi

import (
	"sync"
	"time"
)

// tokenLimiter is an in-memory sliding-window limiter with a per-call limit.
// Used for embed tokens whose rate_limit_per_minute is stored on the token row.
type tokenLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	window   time.Duration
	now      func() time.Time
}

func newTokenLimiter(window time.Duration) *tokenLimiter {
	if window <= 0 {
		window = time.Minute
	}
	l := &tokenLimiter{
		attempts: make(map[string][]time.Time),
		window:   window,
		now:      time.Now,
	}
	go l.janitor()
	return l
}

func (l *tokenLimiter) Allow(key string, limit int) bool {
	if limit <= 0 {
		limit = 30
	}
	if key == "" {
		key = "unknown"
	}
	now := l.now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	prev := l.attempts[key]
	kept := make([]time.Time, 0, len(prev)+1)
	for _, t := range prev {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		l.attempts[key] = kept
		return false
	}
	l.attempts[key] = append(kept, now)
	return true
}

func (l *tokenLimiter) janitor() {
	ticker := time.NewTicker(l.window)
	defer ticker.Stop()
	for range ticker.C {
		l.sweep()
	}
}

func (l *tokenLimiter) sweep() {
	now := l.now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, times := range l.attempts {
		kept := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(l.attempts, key)
		} else {
			l.attempts[key] = kept
		}
	}
}
