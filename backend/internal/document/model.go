package document

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	SourceUpload = "upload"
	SourceURL    = "url"
	SourceSeed   = "seed"

	StatusPending  = "pending"
	StatusIndexing = "indexing"
	StatusReady    = "ready"
	StatusFailed   = "failed"
	StatusDeleting = "deleting"
)

func ValidStatus(status string) bool {
	switch status {
	case StatusPending, StatusIndexing, StatusReady, StatusFailed, StatusDeleting:
		return true
	default:
		return false
	}
}

type NewDocument struct {
	OrgID       uuid.UUID
	SourceType  string
	SourceUri   *string
	Title       string
	RawContent  string
	ContentHash string
	Status      string
	Version     int32
	Metadata    json.RawMessage
}

type Document struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	SourceType  string
	SourceURI   string
	Title       string
	RawContent  string
	ContentHash string
	Status      string
	Version     int
	Metadata    json.RawMessage
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
