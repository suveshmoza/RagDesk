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
	UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string) error
	DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error
}
