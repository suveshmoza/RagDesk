package httpapi

import (
	"net"
	"net/http"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

const (
	defaultFeedbackLimit  = 60
	defaultFeedbackWindow = time.Minute
)

// rateLimitByUser rejects when the authenticated user exceeds the sliding window.
// Authenticate must run first so ContextFromRequest is populated.
func rateLimitByUser(limiter *loginLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if limiter != nil && !limiter.Allow(ac.UserID.String()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// rateLimitByIP rejects when the client IP exceeds the sliding window.
func rateLimitByIP(limiter *loginLimiter, trustedProxies []*net.IPNet, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limiter != nil && !limiter.Allow(clientIP(r, trustedProxies)) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
