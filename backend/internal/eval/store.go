package eval

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// Store persists eval datasets, runs, and results.
// *postgres.Store satisfies it.
type Store interface {
	EnsureEvalDataset(ctx context.Context, orgID uuid.UUID, ds postgres.EvalDatasetWrite) (postgres.EvalDataset, error)
	ListEvalCasesByDataset(ctx context.Context, datasetID uuid.UUID) ([]postgres.EvalCase, error)
	InsertEvalRun(ctx context.Context, arg postgres.InsertEvalRunParams) (postgres.EvalRun, error)
	FinishEvalRun(ctx context.Context, id uuid.UUID, status string) (postgres.EvalRun, error)
	SetEvalCaseChunkIDs(ctx context.Context, datasetID uuid.UUID, caseKey string, chunkIDs []uuid.UUID) error
	InsertEvalResult(ctx context.Context, arg postgres.InsertEvalResultParams) (postgres.EvalResult, error)
}

// CatalogStore loads document/chunk rows used to resolve expected sources.
// *postgres.Store satisfies it.
type CatalogStore interface {
	ListDocumentsByOrg(ctx context.Context, orgID uuid.UUID) ([]postgres.Document, error)
	ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]postgres.Chunk, error)
}
