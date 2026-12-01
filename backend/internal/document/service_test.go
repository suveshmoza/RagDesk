package document

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type fakeRepo struct {
	docs      map[uuid.UUID]Document
	createErr error
	statusErr error
	created   int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{docs: map[uuid.UUID]Document{}} }

func (r *fakeRepo) CreateDocument(_ context.Context, in NewDocument) (Document, error) {
	if r.createErr != nil {
		return Document{}, r.createErr
	}
	d := Document{ID: uuid.New(), OrgID: in.OrgID, Status: in.Status, ContentHash: in.ContentHash}
	r.docs[d.ID] = d
	r.created++
	return d, nil
}

func (r *fakeRepo) GetDocumentByID(_ context.Context, _, id uuid.UUID) (Document, error) {
	d, ok := r.docs[id]
	if !ok {
		return Document{}, ErrDocumentNotFound
	}
	return d, nil
}

func (r *fakeRepo) GetDocumentByContentHash(context.Context, uuid.UUID, string) (Document, error) {
	return Document{}, ErrDocumentNotFound
}

func (r *fakeRepo) ListDocumentsByOrg(context.Context, uuid.UUID) ([]Document, error) {
	return nil, nil
}

func (r *fakeRepo) ListDocuments(context.Context, uuid.UUID, ListFilter) ([]Document, error) {
	return nil, nil
}

func (r *fakeRepo) UpdateDocumentStatus(_ context.Context, _, id uuid.UUID, status Status, _ ...Status) error {
	if r.statusErr != nil {
		return r.statusErr
	}
	d := r.docs[id]
	d.Status = status
	r.docs[id] = d
	return nil
}

func (r *fakeRepo) DeleteDocument(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type fakeJobs struct {
	enqueueErr error
	index      int
	del        int
}

func (j *fakeJobs) EnqueueIndex(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error) {
	if j.enqueueErr != nil {
		return uuid.Nil, j.enqueueErr
	}
	j.index++
	return uuid.New(), nil
}

func (j *fakeJobs) EnqueueDelete(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error) {
	if j.enqueueErr != nil {
		return uuid.Nil, j.enqueueErr
	}
	j.del++
	return uuid.New(), nil
}

func (j *fakeJobs) CountActive(context.Context, uuid.UUID, uuid.UUID, string) (int64, error) {
	return 0, nil
}

func (j *fakeJobs) Latest(context.Context, uuid.UUID, uuid.UUID) (JobSummary, error) {
	return JobSummary{}, ErrJobNotFound
}

// fakeTx snapshots the repo on entry and restores it when fn fails, like a rollback.
type fakeTx struct {
	repo  *fakeRepo
	jobs  *fakeJobs
	calls int
}

func (t *fakeTx) InTx(_ context.Context, fn func(Repository, Jobs) error) error {
	t.calls++
	saved := make(map[uuid.UUID]Document, len(t.repo.docs))
	for k, v := range t.repo.docs {
		saved[k] = v
	}
	if err := fn(t.repo, t.jobs); err != nil {
		t.repo.docs = saved
		return err
	}
	return nil
}

func TestCreateDocumentUsesTxAndRollsBackOnEnqueueFailure(t *testing.T) {
	repo, jobs := newFakeRepo(), &fakeJobs{enqueueErr: errors.New("queue down")}
	tx := &fakeTx{repo: repo, jobs: jobs}
	svc := NewService(repo, jobs).WithTx(tx)

	if _, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body"); err == nil {
		t.Fatal("want error")
	}
	if tx.calls != 1 {
		t.Fatalf("tx calls=%d", tx.calls)
	}
	if len(repo.docs) != 0 {
		t.Fatalf("document persisted despite failed enqueue: %d", len(repo.docs))
	}
}

func TestCreateDocumentCommitsDocumentAndJob(t *testing.T) {
	repo, jobs := newFakeRepo(), &fakeJobs{}
	svc := NewService(repo, jobs).WithTx(&fakeTx{repo: repo, jobs: jobs})

	res, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body")
	if err != nil {
		t.Fatal(err)
	}
	if res.JobID == uuid.Nil || len(repo.docs) != 1 || jobs.index != 1 {
		t.Fatalf("res=%+v docs=%d index=%d", res, len(repo.docs), jobs.index)
	}
}

func TestCreateDocumentDuplicateLooksUpOutsideTx(t *testing.T) {
	repo, jobs := newFakeRepo(), &fakeJobs{}
	repo.createErr = ErrDocumentAlreadyExists
	svc := NewService(repo, jobs).WithTx(&fakeTx{repo: repo, jobs: jobs})

	_, err := svc.CreateDocument(context.Background(), uuid.New(), "t", "body")
	// fake lookup returns not found, which surfaces instead of a DuplicateError.
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("err=%v", err)
	}
	if jobs.index != 0 {
		t.Fatalf("enqueued on duplicate: %d", jobs.index)
	}
}

func TestDeleteDocumentRollsBackStatusOnEnqueueFailure(t *testing.T) {
	repo, jobs := newFakeRepo(), &fakeJobs{}
	org := uuid.New()
	doc := Document{ID: uuid.New(), OrgID: org, Status: StatusReady}
	repo.docs[doc.ID] = doc
	jobs.enqueueErr = errors.New("queue down")
	svc := NewService(repo, jobs).WithTx(&fakeTx{repo: repo, jobs: jobs})

	if _, err := svc.DeleteDocument(context.Background(), org, doc.ID); err == nil {
		t.Fatal("want error")
	}
	if got := repo.docs[doc.ID].Status; got != StatusReady {
		t.Fatalf("status=%q want %q", got, StatusReady)
	}

	jobs.enqueueErr = nil
	res, err := svc.DeleteDocument(context.Background(), org, doc.ID)
	if err != nil || res.JobID == uuid.Nil {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if repo.docs[doc.ID].Status != StatusDeleting || jobs.del != 1 {
		t.Fatalf("status=%q del=%d", repo.docs[doc.ID].Status, jobs.del)
	}
}
