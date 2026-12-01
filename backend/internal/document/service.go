package document

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

const (
	operationDelete = "delete"
	jobStatusDead   = "dead"
)

// JobSummary is the part of a queue row this package needs.
type JobSummary struct {
	ID        uuid.UUID
	Operation string
	Status    string
}

// Jobs enqueues document work and reads the queue for that document.
// Latest returns ErrJobNotFound when the document has no job.
type Jobs interface {
	EnqueueIndex(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error)
	EnqueueDelete(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error)
	CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation string) (int64, error)
	Latest(ctx context.Context, orgID, documentID uuid.UUID) (JobSummary, error)
}

// TxRunner runs fn with a Repository and Jobs that share one database
// transaction. fn returning an error rolls the transaction back.
type TxRunner interface {
	InTx(ctx context.Context, fn func(Repository, Jobs) error) error
}

type Service struct {
	repo Repository
	jobs Jobs
	tx   TxRunner
}

func NewService(repo Repository, jobs Jobs) *Service {
	return &Service{repo: repo, jobs: jobs}
}

// WithTx makes status writes and enqueues atomic. Without a runner the
// service issues them as separate calls (fakes, tests).
func (s *Service) WithTx(tx TxRunner) *Service {
	s.tx = tx
	return s
}

func (s *Service) inTx(ctx context.Context, fn func(Repository, Jobs) error) error {
	if s.tx == nil {
		return fn(s.repo, s.jobs)
	}
	return s.tx.InTx(ctx, fn)
}

type CreateResult struct {
	Document Document
	JobID    uuid.UUID
}

type DeleteResult struct {
	DocumentID uuid.UUID
	JobID      uuid.UUID
}

func (s *Service) GetDocumentByID(ctx context.Context, orgID, id uuid.UUID) (Document, error) {
	return s.repo.GetDocumentByID(ctx, orgID, id)
}

func (s *Service) GetDocumentByContentHash(ctx context.Context, orgID uuid.UUID, contentHash string) (Document, error) {
	return s.repo.GetDocumentByContentHash(ctx, orgID, contentHash)
}

func (s *Service) ListDocuments(ctx context.Context, orgID uuid.UUID, filter ListFilter) ([]Document, error) {
	if filter.Limit <= 0 || filter.Limit > MaxListLimit {
		filter.Limit = DefaultListLimit
	}
	return s.repo.ListDocuments(ctx, orgID, filter)
}

func (s *Service) CreateDocument(ctx context.Context, orgID uuid.UUID, title, canonical string) (CreateResult, error) {
	return s.createAndEnqueue(ctx, NewDocument{
		OrgID:       orgID,
		SourceType:  SourceUpload,
		Title:       title,
		RawContent:  canonical,
		ContentHash: ingestion.ContentHash(canonical),
		Status:      StatusPending,
		Version:     1,
	})
}

// ImportSeed inserts a seed-sourced document and enqueues an index job.
func (s *Service) ImportSeed(ctx context.Context, orgID uuid.UUID, title, canonical, sourceURI string) (CreateResult, error) {
	uri := sourceURI
	return s.createAndEnqueue(ctx, NewDocument{
		OrgID:       orgID,
		SourceType:  SourceSeed,
		SourceUri:   &uri,
		Title:       title,
		RawContent:  canonical,
		ContentHash: ingestion.ContentHash(canonical),
		Status:      StatusPending,
		Version:     1,
		Metadata:    json.RawMessage(`{"seed":true}`),
	})
}

func (s *Service) createAndEnqueue(ctx context.Context, in NewDocument) (CreateResult, error) {
	if s.jobs == nil {
		return CreateResult{}, errors.New("index queue unavailable")
	}
	var out CreateResult
	err := s.inTx(ctx, func(repo Repository, jobs Jobs) error {
		doc, err := repo.CreateDocument(ctx, in)
		if err != nil {
			return err
		}
		jobID, err := jobs.EnqueueIndex(ctx, in.OrgID, doc.ID)
		if err != nil {
			return err
		}
		out = CreateResult{Document: doc, JobID: jobID}
		return nil
	})
	if errors.Is(err, ErrDocumentAlreadyExists) {
		// Look up outside the aborted transaction.
		existing, lookupErr := s.repo.GetDocumentByContentHash(ctx, in.OrgID, in.ContentHash)
		if lookupErr != nil {
			return CreateResult{}, lookupErr
		}
		return CreateResult{}, &DuplicateError{DocumentID: existing.ID}
	}
	if err != nil {
		return CreateResult{}, err
	}
	return out, nil
}

// DeleteDocument marks the document deleting and enqueues a delete job in one
// transaction when a TxRunner is set. A later delete enqueues again when the
// document is already deleting and no delete job is active.
func (s *Service) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) (DeleteResult, error) {
	if s.jobs == nil {
		return DeleteResult{}, errors.New("job queue unavailable")
	}
	var out DeleteResult
	err := s.inTx(ctx, func(repo Repository, jobs Jobs) error {
		doc, err := repo.GetDocumentByID(ctx, orgID, id)
		if err != nil {
			return err
		}
		if doc.Status == StatusDeleting {
			out, err = reuseOrEnqueueDelete(ctx, jobs, orgID, id)
			return err
		}
		if err := repo.UpdateDocumentStatus(ctx, orgID, id, StatusDeleting,
			StatusPending, StatusIndexing, StatusReady, StatusFailed); err != nil {
			return err
		}
		jobID, err := jobs.EnqueueDelete(ctx, orgID, id)
		if err != nil {
			return err
		}
		out = DeleteResult{DocumentID: id, JobID: jobID}
		return nil
	})
	if err != nil {
		return DeleteResult{}, err
	}
	return out, nil
}

func reuseOrEnqueueDelete(ctx context.Context, jobs Jobs, orgID, id uuid.UUID) (DeleteResult, error) {
	active, err := jobs.CountActive(ctx, orgID, id, operationDelete)
	if err != nil {
		return DeleteResult{}, err
	}
	if active > 0 {
		out := DeleteResult{DocumentID: id}
		latest, err := jobs.Latest(ctx, orgID, id)
		if err == nil && latest.Operation == operationDelete {
			out.JobID = latest.ID
		}
		return out, nil
	}
	jobID, err := jobs.EnqueueDelete(ctx, orgID, id)
	if err != nil {
		return DeleteResult{}, err
	}
	return DeleteResult{DocumentID: id, JobID: jobID}, nil
}

// RetryDocument sets a failed document, or one whose latest job is dead, back to pending and enqueues an index job.
// A document that is deleting, or that has no failed state and no dead job, returns ErrRetryNotAllowed.
func (s *Service) RetryDocument(ctx context.Context, orgID, id uuid.UUID) (CreateResult, error) {
	if s.jobs == nil {
		return CreateResult{}, errors.New("job queue unavailable")
	}
	var out CreateResult
	err := s.inTx(ctx, func(repo Repository, jobs Jobs) error {
		doc, err := repo.GetDocumentByID(ctx, orgID, id)
		if err != nil {
			return err
		}
		if doc.Status == StatusDeleting {
			return ErrRetryNotAllowed
		}
		if doc.Status != StatusFailed {
			latest, latestErr := jobs.Latest(ctx, orgID, id)
			if latestErr != nil && !errors.Is(latestErr, ErrJobNotFound) {
				return latestErr
			}
			if latestErr != nil || latest.Status != jobStatusDead {
				return ErrRetryNotAllowed
			}
		}
		if err := repo.UpdateDocumentStatus(ctx, orgID, id, StatusPending, StatusFailed, StatusReady, StatusIndexing); err != nil {
			return err
		}
		jobID, err := jobs.EnqueueIndex(ctx, orgID, id)
		if err != nil {
			return err
		}
		doc.Status = StatusPending
		out = CreateResult{Document: doc, JobID: jobID}
		return nil
	})
	if err != nil {
		return CreateResult{}, err
	}
	return out, nil
}
