package document

import (
	"time"

	"github.com/google/uuid"
)

type errorResponse struct {
	Error      string     `json:"error"`
	DocumentID *uuid.UUID `json:"document_id,omitempty"`
}

type acceptedDocumentResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	JobID      uuid.UUID `json:"job_id"`
	Status     string    `json:"status"`
}

type deleteDocumentResponse struct {
	DocumentID uuid.UUID  `json:"document_id"`
	JobID      *uuid.UUID `json:"job_id,omitempty"`
}

type documentListResponse struct {
	Documents  []documentResponse `json:"documents"`
	NextCursor string             `json:"next_cursor,omitempty"`
}

type documentResponse struct {
	ID          uuid.UUID `json:"id"`
	OrgID       uuid.UUID `json:"org_id"`
	Title       string    `json:"title"`
	SourceType  string    `json:"source_type"`
	Status      string    `json:"status"`
	Version     int       `json:"version"`
	ContentHash string    `json:"content_hash"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
	RawContent  *string   `json:"raw_content,omitempty"`
}

func publicDocument(doc Document, includeContent bool) documentResponse {
	out := documentResponse{
		ID:          doc.ID,
		OrgID:       doc.OrgID,
		Title:       doc.Title,
		SourceType:  doc.SourceType,
		Status:      string(doc.Status),
		Version:     doc.Version,
		ContentHash: doc.ContentHash,
		CreatedAt:   doc.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:   doc.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if includeContent {
		out.RawContent = &doc.RawContent
	}
	return out
}
