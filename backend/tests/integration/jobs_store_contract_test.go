//go:build integration

package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs/jobstest"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/jobrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestPostgresJobsRepositoryContract(t *testing.T) {
	s := openStore(t)
	jobstest.Contract(t, func(t *testing.T) (jobs.Repository, jobstest.Fixture) {
		t.Helper()
		c := ctx(t)
		if err := s.ClearIngestionJobs(c); err != nil {
			t.Fatalf("clear jobs: %v", err)
		}
		org, _ := seedOrgAdmin(t, s, "jobs-contract-"+uuid.NewString()[:8])
		var doc postgres.Document
		err := s.InTx(c, func(tx *postgres.Store) error {
			var err error
			doc, err = tx.CreateDocument(c, postgres.CreateDocumentParams{
				OrgID:       org.ID,
				SourceType:  "upload",
				Title:       "contract",
				RawContent:  "body",
				ContentHash: "h-" + uuid.NewString(),
			})
			return err
		})
		if err != nil {
			t.Fatalf("create doc: %v", err)
		}
		return jobrepo.NewJobRepository(s.Queries()), jobstest.Fixture{
			OrgID:      org.ID,
			DocumentID: doc.ID,
		}
	})
}
