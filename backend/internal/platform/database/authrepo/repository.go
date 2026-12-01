package authrepo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type Repository struct {
	queries *sqlc.Queries
}

func NewRepository(queries *sqlc.Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) GetOrganizationBySlug(
	ctx context.Context,
	slug string,
) (auth.Organization, error) {
	row, err := r.queries.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.Organization{}, auth.ErrOrganizationNotFound
		}

		return auth.Organization{}, err
	}

	return auth.Organization{
		ID:   row.ID,
		Slug: row.Slug,
		Name: row.Name,
	}, nil
}

func (r *Repository) GetUserByEmail(
	ctx context.Context,
	orgID uuid.UUID,
	email string,
) (auth.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, sqlc.GetUserByEmailParams{OrgID: orgID, Email: email})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.User{}, auth.ErrUserNotFound
		}
		return auth.User{}, err
	}

	hash := ""
	if row.PasswordHash != nil {
		hash = *row.PasswordHash
	}

	return auth.User{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Email:        row.Email,
		Role:         row.Role,
		PasswordHash: hash,
	}, nil
}

func (r *Repository) CreateSession(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash string,
	expires time.Time,
) error {
	_, err := r.queries.CreateSession(ctx, sqlc.CreateSessionParams{UserID: userID, TokenHash: tokenHash, ExpiresAt: expires})
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) DeleteSessionByTokenHash(
	ctx context.Context,
	tokenHash string,
) error {
	if err := r.queries.DeleteSessionByTokenHash(ctx, tokenHash); err != nil {
		return err
	}
	return nil
}

func (r *Repository) GetSessionWithUser(
	ctx context.Context,
	tokenHash string,
) (auth.SessionInfo, error) {
	row, err := r.queries.GetSessionWithUser(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.SessionInfo{}, auth.ErrSessionNotFound
		}
		return auth.SessionInfo{}, err
	}
	hash := ""
	if row.User.PasswordHash != nil {
		hash = *row.User.PasswordHash
	}
	return auth.SessionInfo{
		SessionID: row.Session.ID,
		User: auth.User{
			ID:           row.User.ID,
			OrgID:        row.User.OrgID,
			Email:        row.User.Email,
			Role:         row.User.Role,
			PasswordHash: hash,
		},
		Org: auth.Organization{
			ID:   row.Organization.ID,
			Slug: row.Organization.Slug,
			Name: row.Organization.Name,
		},
	}, nil
}
