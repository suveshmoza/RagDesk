package jobs

import (
	"context"
	"fmt"
)

// HandlerFunc processes one claimed job for a single operation.
type HandlerFunc func(ctx context.Context, job Job, workerID string) error

// MapProcessor dispatches by Operation. Unknown operations return a permanent error.
func MapProcessor(handlers map[Operation]HandlerFunc) Processor {
	return mapProcessor{handlers: handlers}
}

type mapProcessor struct {
	handlers map[Operation]HandlerFunc
}

func (m mapProcessor) Process(ctx context.Context, job Job, workerID string) error {
	h, ok := m.handlers[job.Operation]
	if !ok || h == nil {
		return permanentOpError{op: job.Operation}
	}
	return h(ctx, job, workerID)
}

type permanentOpError struct {
	op Operation
}

func (e permanentOpError) Error() string {
	return fmt.Sprintf("unknown job operation %q", e.op)
}

func (e permanentOpError) Permanent() bool { return true }
