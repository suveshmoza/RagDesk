package documentrepo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type DocumentRepository struct {
	queries *sqlc.Queries
}

func NewDocumentRepository(queries *sqlc.Queries) *DocumentRepository {
	return &DocumentRepository{queries: queries}
}

var _ document.Repository = (*DocumentRepository)(nil)

func (r *DocumentRepository) CreateDocument(ctx context.Context, newDoc document.NewDocument) (document.Document, error) {
	meta := newDoc.Metadata
	if len(meta) == 0 {
		meta = json.RawMessage(`{}`)
	}
	status := newDoc.Status
	if status == "" {
		status = document.StatusPending
	}
	version := newDoc.Version
	if version == 0 {
		version = 1
	}

	row, err := r.queries.CreateDocument(ctx, sqlc.CreateDocumentParams{
		OrgID:       newDoc.OrgID,
		SourceType:  newDoc.SourceType,
		SourceUri:   newDoc.SourceUri,
		Title:       newDoc.Title,
		RawContent:  newDoc.RawContent,
		ContentHash: newDoc.ContentHash,
		Status:      string(status),
		Version:     version,
		Metadata:    meta,
	})
	if err != nil {
		return document.Document{}, mapErr(err)
	}
	return toDocument(row), nil
}

func (r *DocumentRepository) GetDocumentByID(ctx context.Context, orgID, id uuid.UUID) (document.Document, error) {
	row, err := r.queries.GetDocument(ctx, sqlc.GetDocumentParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		return document.Document{}, mapErr(err)
	}
	return toDocument(row), nil
}

func (r *DocumentRepository) GetDocumentByContentHash(ctx context.Context, orgID uuid.UUID, contentHash string) (document.Document, error) {
	row, err := r.queries.GetDocumentByContentHash(ctx, sqlc.GetDocumentByContentHashParams{
		OrgID:       orgID,
		ContentHash: contentHash,
	})
	if err != nil {
		return document.Document{}, mapErr(err)
	}
	return toDocument(row), nil
}

func (r *DocumentRepository) ListDocuments(ctx context.Context, orgID uuid.UUID, filter document.ListFilter) ([]document.Document, error) {
	arg := sqlc.ListDocumentsFilteredParams{
		OrgID: orgID,
		Lim:   listLimit(filter.Limit),
	}
	if filter.Status != "" {
		status := filter.Status
		arg.Status = &status
	}
	if filter.CreatedBefore != nil {
		arg.CreatedBefore = pgtype.Timestamptz{Time: filter.CreatedBefore.UTC(), Valid: true}
		arg.IDBefore = pgtype.UUID{Bytes: uuid.Nil, Valid: true}
	}
	rows, err := r.queries.ListDocumentsFiltered(ctx, arg)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]document.Document, len(rows))
	for i := range rows {
		out[i] = toDocument(rows[i])
	}
	return out, nil
}

func (r *DocumentRepository) ListDocumentsByOrg(ctx context.Context, orgID uuid.UUID) ([]document.Document, error) {
	rows, err := r.queries.ListDocumentsByOrg(ctx, orgID)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]document.Document, len(rows))
	for i := range rows {
		out[i] = toDocument(rows[i])
	}
	return out, nil
}

func (r *DocumentRepository) UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status document.Status, from ...document.Status) error {
	arg := sqlc.UpdateDocumentStatusParams{
		OrgID:  orgID,
		ID:     id,
		Status: string(status),
	}
	if len(from) > 0 {
		arg.FromStatuses = make([]string, len(from))
		for i, s := range from {
			arg.FromStatuses[i] = string(s)
		}
	}
	n, err := r.queries.UpdateDocumentStatus(ctx, arg)
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return document.ErrDocumentNotFound
	}
	return nil
}

func (r *DocumentRepository) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error {
	n, err := r.queries.DeleteDocument(ctx, sqlc.DeleteDocumentParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return document.ErrDocumentNotFound
	}
	return nil
}

func toDocument(row sqlc.Document) document.Document {
	uri := ""
	if row.SourceUri != nil {
		uri = *row.SourceUri
	}
	return document.Document{
		ID:          row.ID,
		OrgID:       row.OrgID,
		SourceType:  row.SourceType,
		SourceURI:   uri,
		Title:       row.Title,
		RawContent:  row.RawContent,
		ContentHash: row.ContentHash,
		Status:      document.Status(row.Status),
		Version:     int(row.Version),
		Metadata:    row.Metadata,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return document.ErrDocumentNotFound
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return document.ErrDocumentAlreadyExists
		case "23503":
			return document.ErrDocumentNotFound
		}
	}
	return errors.New("database error")
}

func listLimit(n int) int32 {
	if n <= 0 || n > document.MaxListLimit {
		return document.DefaultListLimit
	}
	return int32(n)
}
