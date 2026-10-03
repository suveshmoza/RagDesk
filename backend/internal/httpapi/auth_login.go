package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type loginRequest struct {
	OrgSlug  string `json:"org_slug"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func handleLogin(cfg config.Config, db *postgres.Store, limiter *loginLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)

		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeMalformed(w)
			return
		}

		orgSlug := strings.ToLower(strings.TrimSpace(req.OrgSlug))
		email := strings.ToLower(strings.TrimSpace(req.Email))
		if orgSlug == "" || email == "" || req.Password == "" {
			writeMalformed(w)
			return
		}

		if limiter != nil && !limiter.Allow(clientIP(r)) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}

		if db == nil {
			writeInternal(w)
			return
		}

		org, err := db.GetOrganizationBySlug(r.Context(), orgSlug)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeUnauthorized(w)
				return
			}
			writeInternal(w)
			return
		}

		user, err := db.GetUserByEmail(r.Context(), org.ID, email)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeUnauthorized(w)
				return
			}
			writeInternal(w)
			return
		}

		if user.PasswordHash == nil || !auth.VerifyPassword(*user.PasswordHash, req.Password) {
			writeUnauthorized(w)
			return
		}

		raw, hash, err := auth.NewSessionToken()
		if err != nil {
			writeInternal(w)
			return
		}
		csrf, err := auth.NewCSRFToken()
		if err != nil {
			writeInternal(w)
			return
		}

		expires := auth.SessionExpires(time.Now(), sessionTTL(cfg))
		if _, err := db.CreateSession(r.Context(), user.ID, hash, expires); err != nil {
			writeInternal(w)
			return
		}

		opts := cookieOpts(cfg)
		auth.SetSessionCookie(w, raw, expires, opts)
		auth.SetCSRFCookie(w, csrf, expires, opts)

		writeJSON(w, http.StatusOK, map[string]any{
			"user": publicUser(user.ID, user.Email, user.Role, user.OrgID),
		})
	})
}
