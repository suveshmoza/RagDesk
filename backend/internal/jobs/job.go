package jobs

import (
	"time"

	"github.com/google/uuid"
)

type Job struct {
	ID             uuid.UUID
	OrgID          uuid.UUID
	DocumentID     uuid.UUID
	Operation      string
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
