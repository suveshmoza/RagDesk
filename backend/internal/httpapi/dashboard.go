package httpapi

import "net/http"

func authStack(sessions SessionResolver, next http.Handler) http.Handler {
	return Authenticate(sessions, RequireAuth(next))
}
