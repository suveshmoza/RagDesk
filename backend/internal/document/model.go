package document

import (
	"encoding/json/jsontext"
	"time"

	"github.com/google/uuid"
)

const (
	SourceUpload = "upload"
	SourceURL    = "url"
	SourceSeed   = "seed"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusIndexing Status = "indexing"
	StatusReady    Status = "ready"
	StatusFailed   Status = "failed"
	StatusDeleting Status = "deleting"
)

func ValidStatus(status string) bool {
	switch Status(status) {
	case StatusPending, StatusIndexing, StatusReady, StatusFailed, StatusDeleting:
		return true
	default:
		return false
	}
}

func (s Status) String() string { return string(s) }

type NewDocument struct {
	OrgID       uuid.UUID
	SourceType  string
	SourceUri   *string
	Title       string
	RawContent  string
	ContentHash string
	Status      Status
	Version     int32
	Metadata    jsontext.Value
}

type Document struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	SourceType  string
	SourceURI   string
	Title       string
	RawContent  string
	ContentHash string
	Status      Status
	Version     int
	Metadata    jsontext.Value
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
