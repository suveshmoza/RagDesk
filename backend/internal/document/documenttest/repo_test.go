package documenttest_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/document/documenttest"
)

func TestFakeRepositoryContract(t *testing.T) {
	documenttest.Contract(t, func(t *testing.T) (document.Repository, documenttest.Fixture) {
		t.Helper()
		return documenttest.NewRepository(), documenttest.Fixture{OrgID: uuid.New()}
	})
}
