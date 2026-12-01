package document_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/document/documenttest"
)

func TestCreateDocumentUsesTxAndRollsBackOnEnqueueFailure(t *testing.T) {
	repo, jobs := documenttest.NewRepository(), documenttest.NewJobs()
	jobs.Err["EnqueueIndex"] = errors.New("queue down")
	svc := document.NewService(repo, jobs).WithTx(&documenttest.TxRunner{Repo: repo, Jobs: jobs})

	if _, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body"); err == nil {
		t.Fatal("want error")
	}
	if n := len(repo.Snapshot()); n != 0 {
		t.Fatalf("document persisted despite failed enqueue: %d", n)
	}
}

func TestCreateDocumentCommitsDocumentAndJob(t *testing.T) {
	repo, jobs := documenttest.NewRepository(), documenttest.NewJobs()
	svc := document.NewService(repo, jobs).WithTx(&documenttest.TxRunner{Repo: repo, Jobs: jobs})

	res, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body")
	if err != nil {
		t.Fatal(err)
	}
	if res.JobID == uuid.Nil || len(repo.Snapshot()) != 1 {
		t.Fatalf("res=%+v docs=%d", res, len(repo.Snapshot()))
	}
	if _, err := jobs.Latest(context.Background(), res.Document.OrgID, res.Document.ID); err != nil {
		t.Fatalf("job missing: %v", err)
	}
}

func TestCreateDocumentDuplicateLooksUpOutsideTx(t *testing.T) {
	repo, jobs := documenttest.NewRepository(), documenttest.NewJobs()
	repo.Err["CreateDocument"] = document.ErrDocumentAlreadyExists
	svc := document.NewService(repo, jobs).WithTx(&documenttest.TxRunner{Repo: repo, Jobs: jobs})

	_, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body")
	// fake lookup returns not found, which surfaces instead of a DuplicateError.
	if !errors.Is(err, document.ErrDocumentNotFound) {
		t.Fatalf("err=%v", err)
	}
}

func TestDeleteDocumentRollsBackStatusOnEnqueueFailure(t *testing.T) {
	repo, jobs := documenttest.NewRepository(), documenttest.NewJobs()
	org := uuid.New()
	doc, err := repo.CreateDocument(context.Background(), document.NewDocument{
		OrgID: org, SourceType: document.SourceUpload, Title: "t", RawContent: "b",
		ContentHash: "h-" + uuid.NewString(), Status: document.StatusReady,
	})
	if err != nil {
		t.Fatal(err)
	}
	jobs.Err["EnqueueDelete"] = errors.New("queue down")
	svc := document.NewService(repo, jobs).WithTx(&documenttest.TxRunner{Repo: repo, Jobs: jobs})

	if _, err := svc.DeleteDocument(context.Background(), org, doc.ID); err == nil {
		t.Fatal("want error")
	}
	got, err := repo.GetDocumentByID(context.Background(), org, doc.ID)
	if err != nil || got.Status != document.StatusReady {
		t.Fatalf("status=%q err=%v", got.Status, err)
	}

	delete(jobs.Err, "EnqueueDelete")
	res, err := svc.DeleteDocument(context.Background(), org, doc.ID)
	if err != nil || res.JobID == uuid.Nil {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	got, err = repo.GetDocumentByID(context.Background(), org, doc.ID)
	if err != nil || got.Status != document.StatusDeleting {
		t.Fatalf("status=%q err=%v", got.Status, err)
	}
}
