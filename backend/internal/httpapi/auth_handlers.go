package httpapi

import (
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func cookieOpts(cfg config.Config) auth.CookieOptions {
	return auth.CookieOptions{
		Secure: cfg.AppEnv == "production",
	}
}

func writeForbiddenCSRF(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, map[string]any{"error": "csrf validation failed"})
}
