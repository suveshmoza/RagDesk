package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
)

const jobsChannel = "ragdesk_jobs"

// NotifyJobs wakes LISTEN clients that a job may be available.
func (s *Store) NotifyJobs(ctx context.Context) error {
	if s == nil || s.pool == nil {
		return nil
	}
	_, err := s.pool.Exec(ctx, "SELECT pg_notify($1, '')", jobsChannel)
	return err
}

// ListenWaker blocks until Postgres NOTIFY on ragdesk_jobs or ctx ends.
// It holds one dedicated pool connection for the lifetime of the waker.
type ListenWaker struct {
	pool *pgxpool.Pool
	ch   chan struct{}
}

// NewListenWaker starts a background LISTEN loop. Cancel ctx to stop it.
func NewListenWaker(ctx context.Context, pool *pgxpool.Pool) (*ListenWaker, error) {
	if pool == nil {
		return nil, errors.New("pool is required")
	}
	w := &ListenWaker{pool: pool, ch: make(chan struct{}, 1)}
	go w.loop(ctx)
	return w, nil
}

func (w *ListenWaker) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-w.ch:
		return nil
	}
}

func (w *ListenWaker) signal() {
	select {
	case w.ch <- struct{}{}:
	default:
	}
}

func (w *ListenWaker) loop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		if err := w.listenOnce(ctx); err != nil && !errors.Is(err, context.Canceled) {
			// Brief backoff before reconnecting the listener.
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}
}

func (w *ListenWaker) listenOnce(ctx context.Context) error {
	conn, err := w.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "LISTEN "+jobsChannel); err != nil {
		return err
	}
	for {
		notification, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return err
		}
		if notification != nil {
			w.signal()
		}
	}
}

var _ jobs.Waker = (*ListenWaker)(nil)
