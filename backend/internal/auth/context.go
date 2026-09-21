package auth

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey string

const authContextKey ctxKey = "auth_context"

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

type Context struct {
	UserID    uuid.UUID
	OrgID     uuid.UUID
	OrgSlug   string
	OrgName   string
	Role      string
	Email     string
	SessionID uuid.UUID
}

func ContextFromRequest(ctx context.Context) (Context, bool) {
	if v, ok := ctx.Value(authContextKey).(Context); ok {
		return v, true
	}
	return Context{}, false
}

func WithContext(ctx context.Context, ac Context) context.Context {
	return context.WithValue(ctx, authContextKey, ac)
}
