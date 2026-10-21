package query

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, q NewQuery) (Query, error)
	Finish(ctx context.Context, orgID, id uuid.UUID, finish Finish) error
}
