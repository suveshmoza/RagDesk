package ingestion

import (
	"time"

	"github.com/google/uuid"
)

// Document is the pipeline view of a documents row (no sqlc/pgtype).
type Document struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	Title      string
	RawContent string
	Status     string
	Version    int
	UpdatedAt  time.Time
}

// ChunkRow is the pipeline view of a chunks row.
type ChunkRow struct {
	ID                uuid.UUID
	OrgID             uuid.UUID
	DocumentID        uuid.UUID
	VectorID          string
	Content           string
	ContentHash       string
	TokenCount        int
	HeadingPath       string
	ChunkIndex        int
	ChunkerVersion    string
	EmbeddingProvider string
	EmbeddingModel    string
}

// NewChunk is one row to insert during staging.
type NewChunk struct {
	ID                uuid.UUID
	OrgID             uuid.UUID
	DocumentID        uuid.UUID
	VectorID          string
	Content           string
	ContentHash       string
	TokenCount        int
	HeadingPath       string
	ChunkIndex        int
	ChunkerVersion    string
	EmbeddingProvider string
	EmbeddingModel    string
}
