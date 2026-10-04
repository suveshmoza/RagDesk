package jobs

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	OperationIndex  = "index"
	OperationDelete = "delete"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusRetrying  Status = "retrying"
	StatusSucceeded Status = "succeeded"
	StatusDead      Status = "dead"
)

type Event string

const (
	EventClaim        Event = "claim"
	EventComplete     Event = "complete"
	EventFail         Event = "fail"
	EventRecoverStale Event = "recover_stale"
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

var transitions = map[Status]map[Event]Status{
	StatusQueued: {
		EventClaim: StatusRunning,
	},
	StatusRunning: {
		EventComplete:     StatusSucceeded,
		EventFail:         StatusRetrying,
		EventRecoverStale: StatusRetrying,
	},
	StatusRetrying: {
		EventClaim: StatusRunning,
	},
	StatusSucceeded: {},
	StatusDead:      {},
}

func ValidOperation(operation string) bool {
	switch operation {
	case OperationIndex, OperationDelete:
		return true
	default:
		return false
	}
}

func Transition(current Status, event Event) (Status, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", &TransitionError{From: current, Event: event}
	}
	return next, nil
}

type TransitionError struct {
	From  Status
	Event Event
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("invalid job transition: %s -> %s", e.From, e.Event)
}

func (e *TransitionError) Unwrap() error { return ErrInvalidTransition }
