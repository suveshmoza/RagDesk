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

type Service struct {
	repo Repository
	jobs Jobs
}

func NewService(repo Repository, jobs Jobs) *Service {
	return &Service{repo: repo, jobs: jobs}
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
	doc, err := s.repo.CreateDocument(ctx, in)
	if errors.Is(err, ErrDocumentAlreadyExists) {
		existing, lookupErr := s.repo.GetDocumentByContentHash(ctx, in.OrgID, in.ContentHash)
		if lookupErr != nil {
			return CreateResult{}, lookupErr
		}
		return CreateResult{}, &DuplicateError{DocumentID: existing.ID}
	}
	if err != nil {
		return CreateResult{}, err
	}
	if s.jobs == nil {
		return CreateResult{}, errors.New("index queue unavailable")
	}
	jobID, err := s.jobs.EnqueueIndex(ctx, in.OrgID, doc.ID)
	if err != nil {
		return CreateResult{}, err
	}
	return CreateResult{Document: doc, JobID: jobID}, nil
}

// DeleteDocument marks the document deleting and enqueues a delete job.
// The status write and the enqueue are separate calls. A later delete
// enqueues again when the document is already deleting and no delete job is active.
func (s *Service) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) (DeleteResult, error) {
	if s.jobs == nil {
		return DeleteResult{}, errors.New("job queue unavailable")
	}
	doc, err := s.repo.GetDocumentByID(ctx, orgID, id)
	if err != nil {
		return DeleteResult{}, err
	}
	if doc.Status == StatusDeleting {
		return s.reuseOrEnqueueDelete(ctx, orgID, id)
	}
	if err := s.repo.UpdateDocumentStatus(ctx, orgID, id, StatusDeleting); err != nil {
		return DeleteResult{}, err
	}
	jobID, err := s.jobs.EnqueueDelete(ctx, orgID, id)
	if err != nil {
		return DeleteResult{}, err
	}
	return DeleteResult{DocumentID: id, JobID: jobID}, nil
}

func (s *Service) reuseOrEnqueueDelete(ctx context.Context, orgID, id uuid.UUID) (DeleteResult, error) {
	active, err := s.jobs.CountActive(ctx, orgID, id, operationDelete)
	if err != nil {
		return DeleteResult{}, err
	}
	if active > 0 {
		out := DeleteResult{DocumentID: id}
		latest, err := s.jobs.Latest(ctx, orgID, id)
		if err == nil && latest.Operation == operationDelete {
			out.JobID = latest.ID
		}
		return out, nil
	}
	jobID, err := s.jobs.EnqueueDelete(ctx, orgID, id)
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
	doc, err := s.repo.GetDocumentByID(ctx, orgID, id)
	if err != nil {
		return CreateResult{}, err
	}
	if doc.Status == StatusDeleting {
		return CreateResult{}, ErrRetryNotAllowed
	}
	if doc.Status != StatusFailed {
		latest, latestErr := s.jobs.Latest(ctx, orgID, id)
		if latestErr != nil && !errors.Is(latestErr, ErrJobNotFound) {
			return CreateResult{}, latestErr
		}
		if latestErr != nil || latest.Status != jobStatusDead {
			return CreateResult{}, ErrRetryNotAllowed
		}
	}
	if err := s.repo.UpdateDocumentStatus(ctx, orgID, id, StatusPending); err != nil {
		return CreateResult{}, err
	}
	jobID, err := s.jobs.EnqueueIndex(ctx, orgID, id)
	if err != nil {
		return CreateResult{}, err
	}
	doc.Status = StatusPending
	return CreateResult{Document: doc, JobID: jobID}, nil
}
