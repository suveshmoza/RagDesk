package pgvector

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgv "github.com/pgvector/pgvector-go"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

const providerName = "pgvector"

// Options configures the pgvector-backed Store.
type Options struct {
	Dimensions     int
	EmbeddingModel string
}

// Store persists embeddings in chunk_embeddings_pgvector.
// Record.ID must equal Metadata.ChunkID (chunk UUID).
type Store struct {
	pool  *pgxpool.Pool
	dim   int
	model string
}

func New(pool *pgxpool.Pool, opts Options) (*Store, error) {
	if pool == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "pgvector pool is required")
	}
	if opts.Dimensions <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "pgvector dimensions must be > 0")
	}
	if opts.EmbeddingModel == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "pgvector embedding model is required")
	}
	return &Store{pool: pool, dim: opts.Dimensions, model: opts.EmbeddingModel}, nil
}

func (s *Store) Provider() string { return providerName }

func (s *Store) Dimensions() int { return s.dim }

func (s *Store) Upsert(ctx context.Context, records []vector.Record) error {
	if len(records) == 0 {
		return nil
	}
	for _, rec := range records {
		if err := s.validateRecord(rec); err != nil {
			return err
		}
	}

	batch := &pgx.Batch{}
	const q = `
INSERT INTO chunk_embeddings_pgvector (chunk_id, org_id, embedding, embedding_model)
VALUES ($1, $2, $3, $4)
ON CONFLICT (chunk_id) DO UPDATE SET
  org_id = EXCLUDED.org_id,
  embedding = EXCLUDED.embedding,
  embedding_model = EXCLUDED.embedding_model
`
	for _, rec := range records {
		model := rec.Metadata.EmbeddingModel
		if model == "" {
			model = s.model
		}
		batch.Queue(q, rec.Metadata.ChunkID, rec.Metadata.OrgID, pgv.NewVector(rec.Vector), model)
	}

	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range records {
		if _, err := br.Exec(); err != nil {
			return mapDBErr(err)
		}
	}
	return nil
}

func (s *Store) Query(ctx context.Context, req vector.QueryRequest) ([]vector.QueryHit, error) {
	if req.OrgID == uuid.Nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if req.TopK <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "top_k must be > 0")
	}
	if len(req.Vector) != s.dim {
		return nil, providers.NewError(providers.KindInvalidRequest, "query vector dimension mismatch")
	}

	const q = `
SELECT
  e.chunk_id,
  e.org_id,
  e.embedding_model,
  (1 - (e.embedding <=> $2::vector))::float4 AS score,
  COALESCE(c.document_id, '00000000-0000-0000-0000-000000000000'::uuid),
  COALESCE(c.heading_path, ''),
  COALESCE(c.chunker_version, ''),
  COALESCE(d.version, 1)
FROM chunk_embeddings_pgvector e
LEFT JOIN chunks c ON c.id = e.chunk_id AND c.org_id = e.org_id
LEFT JOIN documents d ON d.id = c.document_id AND d.org_id = e.org_id
WHERE e.org_id = $1
ORDER BY e.embedding <=> $2::vector
LIMIT $3
`

	rows, err := s.pool.Query(ctx, q, req.OrgID, pgv.NewVector(req.Vector), req.TopK)
	if err != nil {
		return nil, mapDBErr(err)
	}
	defer rows.Close()

	var hits []vector.QueryHit
	for rows.Next() {
		var (
			chunkID    uuid.UUID
			orgID      uuid.UUID
			model      string
			score      float32
			documentID uuid.UUID
			heading    string
			chunker    string
			docVer     int
		)
		if err := rows.Scan(&chunkID, &orgID, &model, &score, &documentID, &heading, &chunker, &docVer); err != nil {
			return nil, mapDBErr(err)
		}
		hits = append(hits, vector.QueryHit{
			ID:    chunkID,
			Score: score,
			Metadata: vector.Metadata{
				ChunkID:         chunkID,
				DocumentID:      documentID,
				OrgID:           orgID,
				HeadingPath:     heading,
				DocumentVersion: docVer,
				ChunkerVersion:  chunker,
				EmbeddingModel:  model,
			},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, mapDBErr(err)
	}
	return hits, nil
}

func (s *Store) Delete(ctx context.Context, orgID uuid.UUID, vectorIDs []uuid.UUID) error {
	if orgID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if len(vectorIDs) == 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
DELETE FROM chunk_embeddings_pgvector
WHERE org_id = $1 AND chunk_id = ANY($2::uuid[])
`, orgID, vectorIDs)
	if err != nil {
		return mapDBErr(err)
	}
	return nil
}

func (s *Store) Health(ctx context.Context) error {
	return mapDBErr(s.pool.Ping(ctx))
}

func (s *Store) validateRecord(rec vector.Record) error {
	if rec.ID == uuid.Nil || rec.Metadata.ChunkID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "chunk id is required")
	}
	if rec.ID != rec.Metadata.ChunkID {
		return providers.NewError(providers.KindInvalidRequest, "record id must equal metadata chunk_id")
	}
	if rec.Metadata.OrgID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if len(rec.Vector) != s.dim {
		return providers.NewError(providers.KindInvalidRequest, "vector dimension mismatch")
	}
	return nil
}

func mapDBErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return providers.Canceled(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return providers.Timeout(err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return providers.NotFound(err)
	}
	return providers.Unavailable(fmt.Errorf("database error"))
}
