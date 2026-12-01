package jobstest_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs/jobstest"
)

func TestFakeRepositoryContract(t *testing.T) {
	jobstest.Contract(t, func(t *testing.T) (jobs.Repository, jobstest.Fixture) {
		t.Helper()
		return jobstest.NewRepository(), jobstest.Fixture{
			OrgID:      uuid.New(),
			DocumentID: uuid.New(),
		}
	})
}
