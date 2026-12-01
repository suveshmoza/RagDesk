package postgres

import (
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/jobrepo"
)

// Jobs returns the queue service backed by this store's sqlc queries
// (including an open transaction when called on an InTx store).
func (s *Store) Jobs() *jobs.Service {
	if s == nil {
		return nil
	}
	return jobs.NewService(jobrepo.NewJobRepository(s.q)).WithNotifier(s)
}
