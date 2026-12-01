package embed

import (
	"context"

	"github.com/google/uuid"
)

// Repository persists embed tokens.
type Repository interface {
	Create(ctx context.Context, orgID uuid.UUID, name, tokenHash, tokenPrefix string, origins []string, rateLimit int, createdBy *uuid.UUID) (Token, error)
	List(ctx context.Context, orgID uuid.UUID) ([]Token, error)
	GetByHash(ctx context.Context, tokenHash string) (Token, error)
	Get(ctx context.Context, orgID, id uuid.UUID) (Token, error)
	Revoke(ctx context.Context, orgID, id uuid.UUID) (Token, error)
}
