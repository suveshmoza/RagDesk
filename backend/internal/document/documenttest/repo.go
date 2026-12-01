package documenttest

import (
	"context"
	"encoding/json/jsontext"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
)

// Repository is an in-memory document.Repository for unit tests.
type Repository struct {
	mu   sync.Mutex
	docs map[uuid.UUID]document.Document

	// Err injects per-method failures: "CreateDocument", "UpdateDocumentStatus", etc.
	Err map[string]error
}

// NewRepository returns an empty fake repository.
func NewRepository() *Repository {
	return &Repository{
		docs: make(map[uuid.UUID]document.Document),
		Err:  make(map[string]error),
	}
}

var _ document.Repository = (*Repository)(nil)

func (r *Repository) CreateDocument(_ context.Context, in document.NewDocument) (document.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["CreateDocument"]; err != nil {
		return document.Document{}, err
	}
	for _, d := range r.docs {
		if d.OrgID == in.OrgID && d.ContentHash == in.ContentHash {
			return document.Document{}, &document.DuplicateError{DocumentID: d.ID}
		}
	}
	now := time.Now().UTC()
	status := in.Status
	if status == "" {
		status = document.StatusPending
	}
	version := in.Version
	if version == 0 {
		version = 1
	}
	meta := in.Metadata
	if len(meta) == 0 {
		meta = jsontext.Value(`{}`)
	}
	uri := ""
	if in.SourceUri != nil {
		uri = *in.SourceUri
	}
	d := document.Document{
		ID:          uuid.New(),
		OrgID:       in.OrgID,
		SourceType:  in.SourceType,
		SourceURI:   uri,
		Title:       in.Title,
		RawContent:  in.RawContent,
		ContentHash: in.ContentHash,
		Status:      status,
		Version:     int(version),
		Metadata:    meta,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.docs[d.ID] = d
	return d, nil
}

func (r *Repository) GetDocumentByID(_ context.Context, orgID, id uuid.UUID) (document.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["GetDocumentByID"]; err != nil {
		return document.Document{}, err
	}
	d, ok := r.docs[id]
	if !ok || d.OrgID != orgID {
		return document.Document{}, document.ErrDocumentNotFound
	}
	return d, nil
}

func (r *Repository) GetDocumentByContentHash(_ context.Context, orgID uuid.UUID, contentHash string) (document.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["GetDocumentByContentHash"]; err != nil {
		return document.Document{}, err
	}
	for _, d := range r.docs {
		if d.OrgID == orgID && d.ContentHash == contentHash {
			return d, nil
		}
	}
	return document.Document{}, document.ErrDocumentNotFound
}

func (r *Repository) ListDocumentsByOrg(_ context.Context, orgID uuid.UUID) ([]document.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["ListDocumentsByOrg"]; err != nil {
		return nil, err
	}
	out := make([]document.Document, 0)
	for _, d := range r.docs {
		if d.OrgID == orgID {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() < out[j].ID.String()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *Repository) ListDocuments(_ context.Context, orgID uuid.UUID, filter document.ListFilter) ([]document.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["ListDocuments"]; err != nil {
		return nil, err
	}
	limit := filter.Limit
	if limit <= 0 || limit > document.MaxListLimit {
		limit = document.DefaultListLimit
	}
	out := make([]document.Document, 0)
	for _, d := range r.docs {
		if d.OrgID != orgID {
			continue
		}
		if filter.Status != "" && string(d.Status) != filter.Status {
			continue
		}
		if filter.CreatedBefore != nil {
			if !d.CreatedAt.Before(*filter.CreatedBefore) {
				continue
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() < out[j].ID.String()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *Repository) UpdateDocumentStatus(_ context.Context, orgID, id uuid.UUID, status document.Status, from ...document.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["UpdateDocumentStatus"]; err != nil {
		return err
	}
	d, ok := r.docs[id]
	if !ok || d.OrgID != orgID {
		return document.ErrDocumentNotFound
	}
	if len(from) > 0 {
		okFrom := false
		for _, s := range from {
			if d.Status == s {
				okFrom = true
				break
			}
		}
		if !okFrom {
			return document.ErrDocumentNotFound
		}
	}
	d.Status = status
	d.UpdatedAt = time.Now().UTC()
	r.docs[id] = d
	return nil
}

func (r *Repository) DeleteDocument(_ context.Context, orgID, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["DeleteDocument"]; err != nil {
		return err
	}
	d, ok := r.docs[id]
	if !ok || d.OrgID != orgID {
		return document.ErrDocumentNotFound
	}
	delete(r.docs, id)
	_ = d
	return nil
}

// Snapshot returns a copy of stored documents (for TxRunner rollback).
func (r *Repository) Snapshot() map[uuid.UUID]document.Document {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[uuid.UUID]document.Document, len(r.docs))
	for k, v := range r.docs {
		out[k] = v
	}
	return out
}

// Restore replaces the document map (for TxRunner rollback).
func (r *Repository) Restore(docs map[uuid.UUID]document.Document) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.docs = docs
}
