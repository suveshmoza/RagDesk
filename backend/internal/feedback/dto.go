package feedback

import "github.com/google/uuid"

type upsertRequest struct {
	Rating  int     `json:"rating"`
	Comment *string `json:"comment"`
}

type feedbackResponse struct {
	QueryID uuid.UUID `json:"query_id"`
	Rating  int       `json:"rating"`
	Comment *string   `json:"comment,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}
