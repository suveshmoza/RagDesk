package jobs

import "fmt"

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

func Transition(current Status, event Event) (Status, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", fmt.Errorf(
			"invalid job transition: %s -> %s",
			current, event,
		)
	}
	return next, nil
}
