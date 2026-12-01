package jobs

import (
	"time"

	"github.com/google/uuid"
)

type Operation string

const (
	OperationIndex  Operation = "index"
	OperationDelete Operation = "delete"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusRetrying  Status = "retrying"
	StatusSucceeded Status = "succeeded"
	StatusDead      Status = "dead"
)

type Job struct {
	ID             uuid.UUID
	OrgID          uuid.UUID
	DocumentID     uuid.UUID
	Operation      Operation
	Status         Status
	LockedBy       *string
	LeaseExpiresAt *time.Time
	AvailableAt    time.Time
	AttemptCount   int
	MaxAttempts    int
	LastError      *string
	Traceparent    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func ValidOperation(operation Operation) bool {
	switch operation {
	case OperationIndex, OperationDelete:
		return true
	default:
		return false
	}
}

func (o Operation) String() string { return string(o) }
