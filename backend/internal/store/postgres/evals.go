package postgres

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

var (
	errEmptyDatasetHash     = errors.New("empty dataset hash")
	errInvalidEvalRunStatus = errors.New("invalid eval run status")
)

// EvalCaseWrite is one case stored under a dataset version.
// ExpectedSources is JSON [{doc, heading_path}]. Expected chunk ids stay unset until a run resolves them.
type EvalCaseWrite struct {
	CaseKey         string
	Question        string
	ExpectedAnswer  *string
	ExpectedSources jsontext.Value
	ExpectAbstain   bool
	Tags            []string
}

// EvalDatasetWrite is the immutable payload for one org, name, and version.
type EvalDatasetWrite struct {
	Name        string
	Version     string
	ContentHash string
	Cases       []EvalCaseWrite
}

func (s *Store) GetEvalDatasetByKey(ctx context.Context, orgID uuid.UUID, name, version string) (EvalDataset, error) {
	return mapped(s.q.GetEvalDatasetByKey(ctx, sqlc.GetEvalDatasetByKeyParams{
		OrgID:   orgID,
		Name:    name,
		Version: version,
	}))
}

// EnsureEvalDataset inserts a dataset and its cases, or returns the existing row
// when org, name, version, and content hash all match.
// A different hash for that version returns store.ErrDatasetChanged and writes nothing.
func (s *Store) EnsureEvalDataset(ctx context.Context, orgID uuid.UUID, ds EvalDatasetWrite) (EvalDataset, error) {
	if ds.ContentHash == "" {
		return EvalDataset{}, errEmptyDatasetHash
	}
	if ds.Name == "" || ds.Version == "" {
		return EvalDataset{}, fmt.Errorf("eval dataset name and version are required")
	}
	var out EvalDataset
	err := s.InTx(ctx, func(tx *Store) error {
		var err error
		out, err = tx.ensureEvalDataset(ctx, orgID, ds)
		return err
	})
	return out, err
}

func (s *Store) ensureEvalDataset(ctx context.Context, orgID uuid.UUID, ds EvalDatasetWrite) (EvalDataset, error) {
	existing, err := s.GetEvalDatasetByKey(ctx, orgID, ds.Name, ds.Version)
	if err == nil {
		if existing.ContentHash != ds.ContentHash {
			return EvalDataset{}, store.ErrDatasetChanged
		}
		return existing, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return EvalDataset{}, err
	}
	if len(ds.Cases) == 0 {
		return EvalDataset{}, fmt.Errorf("eval dataset has no cases")
	}

	inserted, err := mapped(s.q.InsertEvalDataset(ctx, sqlc.InsertEvalDatasetParams{
		OrgID:       orgID,
		Name:        ds.Name,
		Version:     ds.Version,
		ContentHash: ds.ContentHash,
	}))
	if errors.Is(err, store.ErrConflict) {
		existing, err = s.GetEvalDatasetByKey(ctx, orgID, ds.Name, ds.Version)
		if err != nil {
			return EvalDataset{}, err
		}
		if existing.ContentHash != ds.ContentHash {
			return EvalDataset{}, store.ErrDatasetChanged
		}
		return existing, nil
	}
	if err != nil {
		return EvalDataset{}, err
	}

	for _, c := range ds.Cases {
		sources := c.ExpectedSources
		if len(sources) == 0 {
			sources = jsontext.Value(`[]`)
		}
		tags := c.Tags
		if tags == nil {
			tags = []string{}
		}
		if _, err := mapped(s.q.InsertEvalCase(ctx, sqlc.InsertEvalCaseParams{
			DatasetID:       inserted.ID,
			CaseKey:         c.CaseKey,
			Question:        c.Question,
			ExpectedAnswer:  c.ExpectedAnswer,
			ExpectedSources: sources,
			ExpectAbstain:   c.ExpectAbstain,
			Tags:            tags,
		})); err != nil {
			return EvalDataset{}, err
		}
	}
	return inserted, nil
}

func (s *Store) SetEvalCaseChunkIDs(ctx context.Context, datasetID uuid.UUID, caseKey string, chunkIDs []uuid.UUID) error {
	if chunkIDs == nil {
		chunkIDs = []uuid.UUID{}
	}
	err := s.q.SetEvalCaseChunkIDs(ctx, sqlc.SetEvalCaseChunkIDsParams{
		DatasetID:        datasetID,
		CaseKey:          caseKey,
		ExpectedChunkIds: chunkIDs,
	})
	if err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) ListEvalCasesByDataset(ctx context.Context, datasetID uuid.UUID) ([]EvalCase, error) {
	return mapped(s.q.ListEvalCasesByDataset(ctx, datasetID))
}

func (s *Store) InsertEvalRun(ctx context.Context, arg InsertEvalRunParams) (EvalRun, error) {
	if len(arg.ConfigSnapshot) == 0 {
		arg.ConfigSnapshot = jsontext.Value(`{}`)
	}
	return mapped(s.q.InsertEvalRun(ctx, arg))
}

func (s *Store) FinishEvalRun(ctx context.Context, id uuid.UUID, status string) (EvalRun, error) {
	if status != "completed" && status != "failed" {
		return EvalRun{}, errInvalidEvalRunStatus
	}
	return mapped(s.q.FinishEvalRun(ctx, sqlc.FinishEvalRunParams{
		ID:     id,
		Status: status,
	}))
}

func (s *Store) InsertEvalResult(ctx context.Context, arg InsertEvalResultParams) (EvalResult, error) {
	return mapped(s.q.InsertEvalResult(ctx, arg))
}

func (s *Store) ListEvalResultsByRun(ctx context.Context, runID uuid.UUID) ([]EvalResult, error) {
	return mapped(s.q.ListEvalResultsByRun(ctx, runID))
}
