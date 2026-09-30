//go:build integration

package integration

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestClaimTwoWorkersOneJob(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	svc := jobs.NewService(s)
	enqueueJob(t, s, 5)

	var mu sync.Mutex
	var got []*jobs.Job
	var errs []error
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		id := "worker-" + uuid.NewString()[:8]
		go func(workerID string) {
			defer wg.Done()
			job, err := svc.Claim(c, workerID, time.Minute)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			got = append(got, job)
		}(id)
	}
	wg.Wait()

	if len(got) != 1 {
		t.Fatalf("winners=%d errs=%v", len(got), errs)
	}
	if len(errs) != 1 || !errors.Is(errs[0], store.ErrNotFound) {
		t.Fatalf("loser should be ErrNotFound, got %v", errs)
	}
}

func TestRecoverStaleLeaseThenClaim(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	svc := jobs.NewService(s)
	enqueueJob(t, s, 5)

	first, err := svc.Claim(c, "w1", time.Millisecond)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	time.Sleep(20 * time.Millisecond)

	n, err := svc.RecoverStale(c)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if n < 1 {
		t.Fatalf("recovered %d", n)
	}

	second, err := svc.Claim(c, "w2", time.Minute)
	if err != nil {
		t.Fatalf("reclaim: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("job id %s vs %s", second.ID, first.ID)
	}
	if second.LockedBy == nil || *second.LockedBy != "w2" {
		t.Fatalf("locked_by=%v", second.LockedBy)
	}
}

func TestFailRetryThenDead(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	svc := jobs.NewService(s)
	row := enqueueJob(t, s, 1)

	job, err := svc.Claim(c, "w1", time.Minute)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if job.AttemptCount != 1 || job.MaxAttempts != 1 {
		t.Fatalf("attempts %d/%d", job.AttemptCount, job.MaxAttempts)
	}
	if err := svc.Fail(c, job, "w1", errors.New("boom")); err != nil {
		t.Fatalf("fail: %v", err)
	}
	got, err := s.GetIngestionJob(c, row.OrgID, row.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != string(jobs.StatusDead) {
		t.Fatalf("status %s", got.Status)
	}

	_, err = svc.Claim(c, "w2", time.Minute)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("dead job still claimable: %v", err)
	}
}

func TestFailSanitizesLastError(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	svc := jobs.NewService(s)
	row := enqueueJob(t, s, 5)

	job, err := svc.Claim(c, "w1", time.Minute)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if err := svc.Fail(c, job, "w1", errors.New("provider sk-secret timeout")); err != nil {
		t.Fatalf("fail: %v", err)
	}
	got, err := s.GetIngestionJob(c, row.OrgID, row.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.LastError == nil {
		t.Fatal("expected last_error")
	}
	if strings.Contains(*got.LastError, "sk-secret") {
		t.Fatalf("leaked secret: %s", *got.LastError)
	}
	if got.Status != string(jobs.StatusRetrying) {
		t.Fatalf("status %s", got.Status)
	}
}

func enqueueJob(t *testing.T, s *postgres.Store, maxAttempts int32) postgres.IngestionJob {
	t.Helper()
	c := ctx(t)
	if err := s.ClearIngestionJobs(c); err != nil {
		t.Fatalf("clear jobs: %v", err)
	}
	org, _ := seedOrgAdmin(t, s, "job-"+uuid.NewString()[:8])
	var job postgres.IngestionJob
	err := s.InTx(c, func(tx *postgres.Store) error {
		doc, err := tx.CreateDocument(c, postgres.CreateDocumentParams{
			OrgID:       org.ID,
			SourceType:  "upload",
			Title:       "j",
			RawContent:  "x",
			ContentHash: "h-" + uuid.NewString(),
		})
		if err != nil {
			return err
		}
		job, err = tx.EnqueueIngestionJob(c, org.ID, doc.ID, "index", nil)
		if err != nil {
			return err
		}
		return tx.UpdateIngestionJobMaxAttempts(c, job.ID, maxAttempts)
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	job.MaxAttempts = maxAttempts
	return job
}
