package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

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

	DeleteSessionByTokenHash(
		ctx context.Context,
		tokenHash string,
	) error
}
