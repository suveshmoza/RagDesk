package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/store/pgconv"
)

// AsUUID maps a domain uuid into sqlc's pgtype.UUID (zero → invalid/null).
func AsUUID(id uuid.UUID) pgtype.UUID { return pgconv.AsUUID(id) }

// AsTimestamptz maps a domain time into sqlc's pgtype.Timestamptz.
func AsTimestamptz(t time.Time) pgtype.Timestamptz { return pgconv.AsTimestamptz(t) }

// TimePtr maps a nullable timestamptz into *time.Time.
func TimePtr(ts pgtype.Timestamptz) *time.Time { return pgconv.TimePtr(ts) }
