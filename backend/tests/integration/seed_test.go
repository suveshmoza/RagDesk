//go:build integration

package integration

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/authrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/documentrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/seed"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestSeedIdempotent(t *testing.T) {
	s := openStore(t)
	slug := "seed-" + uuid.NewString()[:8]
	org, _ := seedOrgAdmin(t, s, slug)

	// Point at repo seed-data/docs via relative path from backend/tests/integration.
	dataDir := filepath.Join("..", "..", "..", "seed-data")
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := filepath.Glob(filepath.Join(abs, "docs", "*.md")); err != nil {
		t.Fatal(err)
	}

	orgs, docSvc := seedDeps(s)
	res1, err := seed.Run(ctx(t), orgs, docSvc, seed.Options{DataDir: abs, OrgSlug: slug})
	if err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if res1.Inserted < 3 || res1.Enqueued != res1.Inserted {
		t.Fatalf("first seed result: %+v", res1)
	}
	if res1.OrgID != org.ID {
		t.Fatalf("org mismatch")
	}

	res2, err := seed.Run(ctx(t), orgs, docSvc, seed.Options{DataDir: abs, OrgSlug: slug})
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if res2.Inserted != 0 {
		t.Fatalf("second run inserted=%d want 0", res2.Inserted)
	}
	if res2.Skipped < res1.Inserted {
		t.Fatalf("second skipped=%d want >= %d", res2.Skipped, res1.Inserted)
	}

	listed, err := s.ListDocumentsByOrg(ctx(t), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	seeds := 0
	for _, d := range listed {
		if d.SourceType == "seed" {
			seeds++
		}
	}
	if seeds != res1.Inserted {
		t.Fatalf("seed docs in db=%d inserted=%d", seeds, res1.Inserted)
	}
}

func seedDeps(s *postgres.Store) (seed.OrgLookup, *document.Service) {
	q := s.Queries()
	return authrepo.NewRepository(q), document.NewService(documentrepo.NewDocumentRepository(q), document.JobsFrom(s.Jobs())).WithTx(documentrepo.NewTxRunner(s))
}
