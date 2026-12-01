package embedrepo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/suveshmoza/ragdesk/backend/internal/embed"
	"github.com/suveshmoza/ragdesk/backend/internal/store/pgconv"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type Repository struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Repository {
	return &Repository{q: q}
}

var _ embed.Repository = (*Repository)(nil)

func (r *Repository) Create(ctx context.Context, orgID uuid.UUID, name, tokenHash, tokenPrefix string, origins []string, rateLimit int, createdBy *uuid.UUID) (embed.Token, error) {
	row, err := r.q.CreateEmbedToken(ctx, sqlc.CreateEmbedTokenParams{
		OrgID:              orgID,
		Name:               name,
		TokenHash:          tokenHash,
		TokenPrefix:        tokenPrefix,
		AllowedOrigins:     origins,
		RateLimitPerMinute: int32(rateLimit),
		CreatedByUserID:    pgconv.AsUUIDPtr(createdBy),
	})
	if err != nil {
		return embed.Token{}, err
	}
	return toToken(row), nil
}

func (r *Repository) List(ctx context.Context, orgID uuid.UUID) ([]embed.Token, error) {
	rows, err := r.q.ListEmbedTokens(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]embed.Token, 0, len(rows))
	for _, row := range rows {
		out = append(out, toToken(row))
	}
	return out, nil
}

func (r *Repository) GetByHash(ctx context.Context, tokenHash string) (embed.Token, error) {
	row, err := r.q.GetEmbedTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return embed.Token{}, embed.ErrNotFound
		}
		return embed.Token{}, err
	}
	return toToken(row), nil
}

func (r *Repository) Get(ctx context.Context, orgID, id uuid.UUID) (embed.Token, error) {
	row, err := r.q.GetEmbedToken(ctx, sqlc.GetEmbedTokenParams{OrgID: orgID, ID: id})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return embed.Token{}, embed.ErrNotFound
		}
		return embed.Token{}, err
	}
	return toToken(row), nil
}

func (r *Repository) Revoke(ctx context.Context, orgID, id uuid.UUID) (embed.Token, error) {
	row, err := r.q.RevokeEmbedToken(ctx, sqlc.RevokeEmbedTokenParams{OrgID: orgID, ID: id})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return embed.Token{}, embed.ErrNotFound
		}
		return embed.Token{}, err
	}
	return toToken(row), nil
}

func toToken(row sqlc.EmbedToken) embed.Token {
	origins := row.AllowedOrigins
	if origins == nil {
		origins = []string{}
	}
	return embed.Token{
		ID:                 row.ID,
		OrgID:              row.OrgID,
		Name:               row.Name,
		TokenPrefix:        row.TokenPrefix,
		AllowedOrigins:     append([]string(nil), origins...),
		RateLimitPerMinute: int(row.RateLimitPerMinute),
		CreatedByUserID:    pgconv.UUIDPtr(row.CreatedByUserID),
		RevokedAt:          pgconv.TimePtr(row.RevokedAt),
		CreatedAt:          row.CreatedAt,
	}
}
