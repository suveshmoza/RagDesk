package vector

import (
	"context"

	"github.com/google/uuid"
)

type Metadata struct {
	ChunkID         uuid.UUID
	DocumentID      uuid.UUID
	OrgID           uuid.UUID
	HeadingPath     string
	DocumentVersion int
	ChunkerVersion  string
	EmbeddingModel  string
}

type Record struct {
	ID       uuid.UUID
	Vector   []float32
	Metadata Metadata
}

type QueryRequest struct {
	OrgID  uuid.UUID // required; zero UUID -> InvalidRequest
	Vector []float32
	TopK   int
}

type QueryHit struct {
	ID       uuid.UUID
	Score    float32
	Metadata Metadata
}

type Store interface {
	Provider() string // "memory" | "pgvector" | ...
	Dimensions() int
	Upsert(ctx context.Context, records []Record) error
	Query(ctx context.Context, req QueryRequest) ([]QueryHit, error)
	Delete(ctx context.Context, orgID uuid.UUID, vectorIDs []uuid.UUID) error
	Health(ctx context.Context) error
}
