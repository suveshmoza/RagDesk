// Package pgconv maps domain values to sqlc pgtype fields without importing
// the postgres store (avoids cycles with *repo packages).
package pgconv

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// AsUUID maps a domain uuid into sqlc's pgtype.UUID (zero → invalid/null).
func AsUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

// AsUUIDPtr maps a nullable domain uuid into sqlc's pgtype.UUID.
func AsUUIDPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil || *id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

// UUIDPtr maps sqlc's pgtype.UUID into a nullable domain uuid.
func UUIDPtr(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	out := uuid.UUID(id.Bytes)
	return &out
}

// AsTimestamptz maps a domain time into sqlc's pgtype.Timestamptz.
func AsTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

// TimePtr maps a nullable timestamptz into *time.Time.
func TimePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}
