package jobstest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
)

// Fixture holds org/document IDs required by FK-backed stores.
type Fixture struct {
	OrgID      uuid.UUID
	DocumentID uuid.UUID
}

// Contract exercises shared jobs.Repository behaviour.
// newRepo returns a repo and fixture (org + document already exist for Postgres).
func Contract(t *testing.T, newRepo func(t *testing.T) (jobs.Repository, Fixture)) {
	t.Helper()
	ctx := context.Background()

	t.Run("enqueue_claim_complete", func(t *testing.T) {
		repo, fx := newRepo(t)
		job, err := repo.Enqueue(ctx, fx.OrgID, fx.DocumentID, jobs.OperationIndex, nil)
		if err != nil {
			t.Fatal(err)
		}
		if job.Status != jobs.StatusQueued || job.AttemptCount != 0 {
			t.Fatalf("job=%#v", job)
		}
		claimed, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if claimed.ID != job.ID || claimed.Status != jobs.StatusRunning || claimed.AttemptCount != 1 {
			t.Fatalf("claimed=%#v", claimed)
		}
		if claimed.LockedBy == nil || *claimed.LockedBy != "w1" {
			t.Fatalf("locked_by=%v", claimed.LockedBy)
		}
		if err := repo.Complete(ctx, claimed.ID, "w1"); err != nil {
			t.Fatal(err)
		}
		_, err = repo.Claim(ctx, "w2", time.Now().UTC().Add(time.Minute))
		if !errors.Is(err, jobs.ErrJobNotFound) {
			t.Fatalf("want empty queue, got %v", err)
		}
		latest, err := repo.LatestByDocument(ctx, fx.OrgID, fx.DocumentID)
		if err != nil || latest.Status != jobs.StatusSucceeded {
			t.Fatalf("latest=%#v err=%v", latest, err)
		}
	})

	t.Run("claim_empty", func(t *testing.T) {
		repo, _ := newRepo(t)
		_, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if !errors.Is(err, jobs.ErrJobNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})

	t.Run("fail_retry_then_reclaim", func(t *testing.T) {
		repo, fx := newRepo(t)
		job, err := repo.Enqueue(ctx, fx.OrgID, fx.DocumentID, jobs.OperationIndex, nil)
		if err != nil {
			t.Fatal(err)
		}
		claimed, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		avail := time.Now().UTC().Add(-time.Second)
		if err := repo.FailRetry(ctx, claimed.ID, "w1", avail, "boom"); err != nil {
			t.Fatal(err)
		}
		n, err := repo.CountActive(ctx, fx.OrgID, fx.DocumentID, jobs.OperationIndex)
		if err != nil || n != 1 {
			t.Fatalf("active=%d err=%v", n, err)
		}
		again, err := repo.Claim(ctx, "w2", time.Now().UTC().Add(time.Minute))
		if err != nil || again.ID != job.ID || again.AttemptCount != 2 {
			t.Fatalf("again=%#v err=%v", again, err)
		}
	})

	t.Run("release_without_burning_attempt", func(t *testing.T) {
		repo, fx := newRepo(t)
		job, err := repo.Enqueue(ctx, fx.OrgID, fx.DocumentID, jobs.OperationDelete, nil)
		if err != nil {
			t.Fatal(err)
		}
		claimed, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if claimed.AttemptCount != 1 {
			t.Fatalf("attempt=%d", claimed.AttemptCount)
		}
		if err := repo.Release(ctx, claimed.ID, "w1"); err != nil {
			t.Fatal(err)
		}
		again, err := repo.Claim(ctx, "w2", time.Now().UTC().Add(time.Minute))
		if err != nil || again.ID != job.ID || again.AttemptCount != 1 {
			t.Fatalf("again=%#v err=%v", again, err)
		}
	})

	t.Run("dead_letter_not_claimable", func(t *testing.T) {
		repo, fx := newRepo(t)
		_, err := repo.Enqueue(ctx, fx.OrgID, fx.DocumentID, jobs.OperationIndex, nil)
		if err != nil {
			t.Fatal(err)
		}
		claimed, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.DeadLetter(ctx, claimed.ID, "w1", "fatal"); err != nil {
			t.Fatal(err)
		}
		_, err = repo.Claim(ctx, "w2", time.Now().UTC().Add(time.Minute))
		if !errors.Is(err, jobs.ErrJobNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})

	t.Run("wrong_worker_complete", func(t *testing.T) {
		repo, fx := newRepo(t)
		_, err := repo.Enqueue(ctx, fx.OrgID, fx.DocumentID, jobs.OperationIndex, nil)
		if err != nil {
			t.Fatal(err)
		}
		claimed, err := repo.Claim(ctx, "w1", time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Complete(ctx, claimed.ID, "other"); !errors.Is(err, jobs.ErrJobNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})
}
