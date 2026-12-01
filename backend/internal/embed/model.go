package embed

import (
	"time"

	"github.com/google/uuid"
)

const TokenPrefix = "rdk_"

// Token is the persisted embed credential metadata (never includes the raw secret).
type Token struct {
	ID                 uuid.UUID
	OrgID              uuid.UUID
	Name               string
	TokenPrefix        string
	AllowedOrigins     []string
	RateLimitPerMinute int
	CreatedByUserID    *uuid.UUID
	RevokedAt          *time.Time
	CreatedAt          time.Time
}

// CreateInput is an admin request to mint a token.
type CreateInput struct {
	OrgID              uuid.UUID
	CreatedByUserID    uuid.UUID
	Name               string
	AllowedOrigins     []string
	RateLimitPerMinute int
}

// CreateResult returns the one-time raw token alongside metadata.
type CreateResult struct {
	Token Token
	Raw   string
}
