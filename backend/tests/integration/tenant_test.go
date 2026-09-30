//go:build integration

package integration

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestInTxCreatesOrgAndAdmin(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	slug := "org-" + uuid.NewString()[:8]

	var org postgres.Organization
	var user postgres.User
	err := s.InTx(c, func(tx *postgres.Store) error {
		var err error
		org, err = tx.CreateOrganization(c, slug, "Acme")
		if err != nil {
			return err
		}
		user, err = tx.CreateUser(c, org.ID, "admin@"+slug+".test", "admin", nil)
		return err
	})
	if err != nil {
		t.Fatalf("InTx: %v", err)
	}

	gotOrg, err := s.GetOrganizationBySlug(c, slug)
	if err != nil {
		t.Fatalf("GetOrganizationBySlug: %v", err)
	}
	if gotOrg.ID != org.ID {
		t.Fatalf("org id: got %s want %s", gotOrg.ID, org.ID)
	}
	gotUser, err := s.GetUserByID(c, org.ID, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if gotUser.Email != "admin@"+slug+".test" {
		t.Fatalf("email: %s", gotUser.Email)
	}
}

func TestInTxRollback(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	slug := "rollback-" + uuid.NewString()[:8]
	boom := errors.New("boom")

	err := s.InTx(c, func(tx *postgres.Store) error {
		if _, err := tx.CreateOrganization(c, slug, "Nope"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	_, err = s.GetOrganizationBySlug(c, slug)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected rolled-back org missing, got %v", err)
	}
}

func TestTenantIsolation(t *testing.T) {
	s := openStore(t)
	c := ctx(t)

	orgA, userA := seedOrgAdmin(t, s, "a-"+uuid.NewString()[:8])
	orgB, _ := seedOrgAdmin(t, s, "b-"+uuid.NewString()[:8])

	_, err := s.GetUserByID(c, orgB.ID, userA.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-org GetUserByID: %v", err)
	}

	var docA postgres.Document
	var jobA postgres.IngestionJob
	err = s.InTx(c, func(tx *postgres.Store) error {
		var err error
		docA, err = tx.CreateDocument(c, postgres.CreateDocumentParams{
			OrgID:       orgA.ID,
			SourceType:  "upload",
			Title:       "Alpha",
			RawContent:  "# hello",
			ContentHash: "hash-" + uuid.NewString(),
		})
		if err != nil {
			return err
		}
		jobA, err = tx.EnqueueIngestionJob(c, orgA.ID, docA.ID, "index", nil)
		return err
	})
	if err != nil {
		t.Fatalf("create doc+job: %v", err)
	}

	_, err = s.GetDocument(c, orgB.ID, docA.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-org GetDocument: %v", err)
	}
	assertNoLeak(t, err)

	_, err = s.GetIngestionJob(c, orgB.ID, jobA.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-org GetIngestionJob: %v", err)
	}

	err = s.UpdateDocumentStatus(c, orgB.ID, docA.ID, "ready")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-org UpdateDocumentStatus: %v", err)
	}

	listed, err := s.ListDocumentsByOrg(c, orgB.ID)
	if err != nil {
		t.Fatalf("ListDocumentsByOrg: %v", err)
	}
	for _, d := range listed {
		if d.ID == docA.ID || d.OrgID == orgA.ID {
			t.Fatalf("list leaked org A document %s", d.ID)
		}
	}

	chunkID := uuid.New()
	heading := "Intro"
	err = s.InsertChunks(c, []postgres.InsertChunksParams{{
		ID:                chunkID,
		OrgID:             orgA.ID,
		DocumentID:        docA.ID,
		VectorID:          fmt.Sprintf("%s/%s/1/0", orgA.ID, docA.ID),
		Content:           "hello",
		ContentHash:       "chunk-hash",
		TokenCount:        1,
		HeadingPath:       &heading,
		ChunkIndex:        0,
		ChunkerVersion:    "v1",
		EmbeddingProvider: "ollama",
		EmbeddingModel:    "nomic-embed-text",
	}})
	if err != nil {
		t.Fatalf("InsertChunks: %v", err)
	}

	fromB, err := s.ListChunksByDocument(c, orgB.ID, docA.ID)
	if err != nil {
		t.Fatalf("ListChunksByDocument: %v", err)
	}
	if len(fromB) != 0 {
		t.Fatalf("chunk list leaked %d rows", len(fromB))
	}
	gotIDs, err := s.GetChunksByIDs(c, orgB.ID, []uuid.UUID{chunkID})
	if err != nil {
		t.Fatalf("GetChunksByIDs: %v", err)
	}
	if len(gotIDs) != 0 {
		t.Fatalf("GetChunksByIDs leaked %d rows", len(gotIDs))
	}

	fromA, err := s.ListChunksByDocument(c, orgA.ID, docA.ID)
	if err != nil {
		t.Fatalf("ListChunksByDocument A: %v", err)
	}
	if len(fromA) != 1 {
		t.Fatalf("want 1 chunk, got %d", len(fromA))
	}

	if err := s.DeleteChunksByDocument(c, orgB.ID, docA.ID); err != nil {
		t.Fatalf("cross-org delete: %v", err)
	}
	still, err := s.ListChunksByDocument(c, orgA.ID, docA.ID)
	if err != nil {
		t.Fatalf("list after cross-org delete: %v", err)
	}
	if len(still) != 1 {
		t.Fatalf("cross-org delete removed org A chunks")
	}
}

func TestDocumentContentHashConflict(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	org, _ := seedOrgAdmin(t, s, "dup-"+uuid.NewString()[:8])
	hash := "same-" + uuid.NewString()

	_, err := s.CreateDocument(c, postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "One",
		RawContent:  "a",
		ContentHash: hash,
	})
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err = s.CreateDocument(c, postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "Two",
		RawContent:  "b",
		ContentHash: hash,
	})
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	assertNoLeak(t, err)
}

func TestSameEmailDifferentOrgs(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	orgA, _ := seedOrgAdmin(t, s, "ea-"+uuid.NewString()[:8])
	orgB, _ := seedOrgAdmin(t, s, "eb-"+uuid.NewString()[:8])
	email := "shared@example.test"

	if _, err := s.CreateUser(c, orgA.ID, email, "member", nil); err != nil {
		t.Fatalf("org A user: %v", err)
	}
	if _, err := s.CreateUser(c, orgB.ID, email, "member", nil); err != nil {
		t.Fatalf("org B user: %v", err)
	}
	_, err := s.GetUserByEmail(c, orgB.ID, email)
	if err != nil {
		t.Fatalf("GetUserByEmail B: %v", err)
	}
	_, err = s.GetUserByEmail(c, orgA.ID, "nobody@example.test")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func seedOrgAdmin(t *testing.T, s *postgres.Store, slug string) (postgres.Organization, postgres.User) {
	t.Helper()
	c := ctx(t)
	var org postgres.Organization
	var user postgres.User
	err := s.InTx(c, func(tx *postgres.Store) error {
		var err error
		org, err = tx.CreateOrganization(c, slug, slug)
		if err != nil {
			return err
		}
		user, err = tx.CreateUser(c, org.ID, "admin@"+slug+".test", "admin", nil)
		return err
	})
	if err != nil {
		t.Fatalf("seed org+admin: %v", err)
	}
	return org, user
}

func assertNoLeak(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		return
	}
	msg := err.Error()
	for _, needle := range []string{"postgres://", "SELECT", "duplicate", "SQLSTATE"} {
		if strings.Contains(msg, needle) {
			t.Fatalf("leaked driver/SQL text: %s", msg)
		}
	}
}
