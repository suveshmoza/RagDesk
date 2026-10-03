package httpapi

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func cookieOpts(cfg config.Config) auth.CookieOptions {
	return auth.CookieOptions{
		Secure: cfg.AppEnv == "production",
	}
}

func sessionTTL(cfg config.Config) time.Duration {
	return auth.DefaultSessionTTL
}

const invalidCredentials = "invalid credentials"

func writeUnauthorized(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]any{"error": invalidCredentials})
}

func writeMalformed(w http.ResponseWriter) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
}

func writeInternal(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
}

func writeForbiddenCSRF(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, map[string]any{"error": "csrf validation failed"})
}

func publicUser(id uuid.UUID, email, role string, orgID uuid.UUID) map[string]any {
	return map[string]any{
		"id":     id,
		"email":  email,
		"role":   role,
		"org_id": orgID,
	}
}
