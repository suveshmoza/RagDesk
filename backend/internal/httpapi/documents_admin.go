package httpapi

import (
	"net/http"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

const (
	defaultUploadLimit  = 30
	defaultUploadWindow = time.Hour
)

func adminStack(sessions SessionResolver, next http.Handler) http.Handler {
	return Authenticate(sessions, RequireAuth(RequireRole(auth.RoleAdmin)(next)))
}

func adminMutatingStack(sessions SessionResolver, next http.Handler) http.Handler {
	return Authenticate(sessions, RequireAuth(RequireRole(auth.RoleAdmin)(RequireCSRF(next))))
}
