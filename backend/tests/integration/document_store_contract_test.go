//go:build integration

package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/document/documenttest"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/documentrepo"
)

func TestPostgresDocumentRepositoryContract(t *testing.T) {
	s := openStore(t)
	documenttest.Contract(t, func(t *testing.T) (document.Repository, documenttest.Fixture) {
		t.Helper()
		org, _ := seedOrgAdmin(t, s, "doc-contract-"+uuid.NewString()[:8])
		return documentrepo.NewDocumentRepository(s.Queries()), documenttest.Fixture{OrgID: org.ID}
	})
}
