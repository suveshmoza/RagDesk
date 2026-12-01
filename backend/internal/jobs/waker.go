package jobs

import "context"

// Waker wakes an idle runner when new work may be available.
// Implementations should return when work arrives, the timeout/context ends, or an error occurs.
type Waker interface {
	Wait(ctx context.Context) error
}
