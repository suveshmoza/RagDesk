//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestReconcileReadyWithoutChunks(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "rec-ready-"+uuid.NewString()[:8])
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "orphan-ready",
		RawContent:  "hello",
		ContentHash: "hash-ready-" + uuid.NewString(),
		Status:      "ready",
		Version:     1,
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := ingestion.NewReconciler(ingestion.ReconcileConfig{DB: s, Jobs: jobs.NewService(s)})
	res, err := rec.Reconcile(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.ReadyMarkedFailed < 1 {
		t.Fatalf("ReadyMarkedFailed=%d", res.ReadyMarkedFailed)
	}
	got, err := s.GetDocument(ctx(t), org.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "failed" {
		t.Fatalf("status=%q", got.Status)
	}
}

func TestReconcileStuckDeletingRequeues(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "rec-del-"+uuid.NewString()[:8])
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "stuck-del",
		RawContent:  "bye",
		ContentHash: "hash-del-" + uuid.NewString(),
		Status:      "deleting",
		Version:     1,
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := ingestion.NewReconciler(ingestion.ReconcileConfig{
		DB:                 s,
		Jobs:               jobs.NewService(s),
		StuckDeletingAfter: time.Nanosecond,
	})
	res, err := rec.Reconcile(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.DeleteRequeued < 1 {
		t.Fatalf("DeleteRequeued=%d", res.DeleteRequeued)
	}
	active, err := jobs.NewService(s).CountActive(ctx(t), org.ID, doc.ID, "delete")
	if err != nil {
		t.Fatal(err)
	}
	if active < 1 {
		t.Fatalf("expected active delete job, got %d", active)
	}

	res2, err := rec.Reconcile(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if res2.DeleteRequeued != 0 {
		t.Fatalf("unexpected requeue while active: %d", res2.DeleteRequeued)
	}
}

func TestLatestJobDeadForRetry(t *testing.T) {
	s := openStore(t)
	if err := s.ClearIngestionJobs(ctx(t)); err != nil {
		t.Fatal(err)
	}
	org, _ := seedOrgAdmin(t, s, "rec-dead-"+uuid.NewString()[:8])
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "dead-retry",
		RawContent:  "retry me",
		ContentHash: "hash-dead-" + uuid.NewString(),
		Status:      "indexing",
		Version:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := jobs.NewService(s)
	if _, err := svc.Enqueue(ctx(t), org.ID, doc.ID, "index"); err != nil {
		t.Fatal(err)
	}
	claimed, err := svc.Claim(ctx(t), "w-dead", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.DocumentID != doc.ID {
		t.Fatalf("claimed unexpected doc %s", claimed.DocumentID)
	}
	if err := svc.FailPermanent(ctx(t), claimed, "w-dead", errTestDead); err != nil {
		t.Fatal(err)
	}
	latest, err := svc.LatestForDocument(ctx(t), org.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Status != jobs.StatusDead {
		t.Fatalf("latest status=%s", latest.Status)
	}
}

var errTestDead = errString("injected dead")

type errString string

func (e errString) Error() string { return string(e) }
