package feedback

import "github.com/google/uuid"

const MaxCommentRunes = 2000

type Feedback struct {
	QueryID uuid.UUID
	UserID  uuid.UUID
	Rating  int
	Comment string
}

type Input struct {
	QueryID uuid.UUID
	UserID  uuid.UUID
	OrgID   uuid.UUID
	Rating  int
	Comment string
}
