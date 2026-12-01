package document

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultListLimit = 50
	MaxListLimit     = 100
)

type ListFilter struct {
	Status        string
	CreatedBefore *time.Time
	Limit         int
}

type Repository interface {
	CreateDocument(ctx context.Context, doc NewDocument) (Document, error)
	GetDocumentByID(ctx context.Context, orgID, id uuid.UUID) (Document, error)
	GetDocumentByContentHash(ctx context.Context, orgID uuid.UUID, contentHash string) (Document, error)
	ListDocumentsByOrg(ctx context.Context, orgID uuid.UUID) ([]Document, error)
	ListDocuments(ctx context.Context, orgID uuid.UUID, filter ListFilter) ([]Document, error)
	// UpdateDocumentStatus sets status. When from is non-empty the write is CAS.
	UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status Status, from ...Status) error
	DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error
}
