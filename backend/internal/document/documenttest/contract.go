package documenttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
)

// Fixture holds an org ID required by FK-backed stores.
type Fixture struct {
	OrgID uuid.UUID
}

// Contract exercises shared document.Repository behaviour.
// newRepo must return a store and fixture (org already exists for Postgres).
func Contract(t *testing.T, newRepo func(t *testing.T) (document.Repository, Fixture)) {
	t.Helper()
	ctx := context.Background()

	t.Run("create_get_list", func(t *testing.T) {
		repo, fx := newRepo(t)
		doc, err := repo.CreateDocument(ctx, document.NewDocument{
			OrgID:       fx.OrgID,
			SourceType:  document.SourceUpload,
			Title:       "Guide",
			RawContent:  "# hi",
			ContentHash: "hash-" + uuid.NewString(),
			Status:      document.StatusPending,
		})
		if err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetDocumentByID(ctx, fx.OrgID, doc.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != doc.ID || got.Title != "Guide" || got.Status != document.StatusPending {
			t.Fatalf("got = %#v", got)
		}
		byHash, err := repo.GetDocumentByContentHash(ctx, fx.OrgID, doc.ContentHash)
		if err != nil || byHash.ID != doc.ID {
			t.Fatalf("byHash=%#v err=%v", byHash, err)
		}
		list, err := repo.ListDocumentsByOrg(ctx, fx.OrgID)
		if err != nil || len(list) != 1 || list[0].ID != doc.ID {
			t.Fatalf("list=%#v err=%v", list, err)
		}
	})

	t.Run("org_isolation", func(t *testing.T) {
		repo, fx := newRepo(t)
		other := uuid.New()
		doc, err := repo.CreateDocument(ctx, document.NewDocument{
			OrgID:       fx.OrgID,
			SourceType:  document.SourceUpload,
			Title:       "A",
			RawContent:  "a",
			ContentHash: "a-" + uuid.NewString(),
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.GetDocumentByID(ctx, other, doc.ID); !errors.Is(err, document.ErrDocumentNotFound) {
			t.Fatalf("want not found across orgs, got %v", err)
		}
		list, err := repo.ListDocumentsByOrg(ctx, other)
		if err != nil || len(list) != 0 {
			t.Fatalf("leaked into other org: %#v err=%v", list, err)
		}
	})

	t.Run("duplicate_content_hash", func(t *testing.T) {
		repo, fx := newRepo(t)
		hash := "dup-" + uuid.NewString()
		_, err := repo.CreateDocument(ctx, document.NewDocument{
			OrgID: fx.OrgID, SourceType: document.SourceUpload, Title: "1", RawContent: "x", ContentHash: hash,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = repo.CreateDocument(ctx, document.NewDocument{
			OrgID: fx.OrgID, SourceType: document.SourceUpload, Title: "2", RawContent: "x", ContentHash: hash,
		})
		if !errors.Is(err, document.ErrDocumentAlreadyExists) {
			t.Fatalf("want already exists, got %v", err)
		}
	})

	t.Run("status_cas_and_delete", func(t *testing.T) {
		repo, fx := newRepo(t)
		doc, err := repo.CreateDocument(ctx, document.NewDocument{
			OrgID: fx.OrgID, SourceType: document.SourceUpload, Title: "s", RawContent: "y",
			ContentHash: "s-" + uuid.NewString(), Status: document.StatusPending,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateDocumentStatus(ctx, fx.OrgID, doc.ID, document.StatusIndexing, document.StatusPending); err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateDocumentStatus(ctx, fx.OrgID, doc.ID, document.StatusReady, document.StatusPending); !errors.Is(err, document.ErrDocumentNotFound) {
			t.Fatalf("CAS should fail, got %v", err)
		}
		got, err := repo.GetDocumentByID(ctx, fx.OrgID, doc.ID)
		if err != nil || got.Status != document.StatusIndexing {
			t.Fatalf("got=%#v err=%v", got, err)
		}
		if err := repo.DeleteDocument(ctx, fx.OrgID, doc.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.GetDocumentByID(ctx, fx.OrgID, doc.ID); !errors.Is(err, document.ErrDocumentNotFound) {
			t.Fatalf("want not found after delete, got %v", err)
		}
	})

	t.Run("list_filter_status", func(t *testing.T) {
		repo, fx := newRepo(t)
		pending, err := repo.CreateDocument(ctx, document.NewDocument{
			OrgID: fx.OrgID, SourceType: document.SourceUpload, Title: "p", RawContent: "p",
			ContentHash: "p-" + uuid.NewString(), Status: document.StatusPending,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = repo.CreateDocument(ctx, document.NewDocument{
			OrgID: fx.OrgID, SourceType: document.SourceUpload, Title: "r", RawContent: "r",
			ContentHash: "r-" + uuid.NewString(), Status: document.StatusReady,
		})
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)

		filtered, err := repo.ListDocuments(ctx, fx.OrgID, document.ListFilter{Status: string(document.StatusPending)})
		if err != nil {
			t.Fatal(err)
		}
		if len(filtered) != 1 || filtered[0].ID != pending.ID {
			t.Fatalf("filtered=%#v", filtered)
		}
	})
}
