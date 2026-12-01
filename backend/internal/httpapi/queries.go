package httpapi

import (
	"net/http"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

const (
	defaultQueryLimit  = 30
	defaultQueryWindow = time.Minute
)

// QueryPipeline wires retrieval + generation for POST /api/v1/queries.
// Nil pipeline → endpoint returns 503 via query.Service.
type QueryPipeline struct {
	Retrieve *retrieval.Service
	Assemble *generation.Assembler
	LLM      llm.Client
}

func authMutatingStack(sessions SessionResolver, next http.Handler) http.Handler {
	return Authenticate(sessions, RequireAuth(RequireCSRF(next)))
}
