package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SessionInfo is a live session joined with its user and organization.
type SessionInfo struct {
	SessionID uuid.UUID
	User      User
	Org       Organization
}

type Repository interface {
	GetOrganizationBySlug(
		ctx context.Context,
		slug string,
	) (Organization, error)

	GetUserByEmail(
		ctx context.Context,
		orgID uuid.UUID,
		email string,
	) (User, error)

	CreateSession(
		ctx context.Context,
		userID uuid.UUID,
		tokenHash string,
		expires time.Time,
	) error

	GetSessionWithUser(
		ctx context.Context,
		tokenHash string,
	) (SessionInfo, error)

	DeleteSessionByTokenHash(
		ctx context.Context,
		tokenHash string,
	) error
}
