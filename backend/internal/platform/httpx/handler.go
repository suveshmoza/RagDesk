package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/feedback"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

// Error is an explicit HTTP error. It takes precedence over domain error mapping.
type Error struct {
	Status  int
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

var (
	ErrBadJSON         = &Error{Status: http.StatusBadRequest, Message: "malformed request"}
	ErrPayloadTooLarge = &Error{Status: http.StatusRequestEntityTooLarge, Message: "payload too large"}
)

// Handler returns an error instead of writing it. Serve maps the error once.
type Handler func(w http.ResponseWriter, r *http.Request) error

// Serve adapts Handler to http.Handler with central error mapping.
func Serve(h Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			WriteError(w, err)
		}
	})
}

// WriteError maps err to an HTTP status and JSON body. Unknown errors are 500.
func WriteError(w http.ResponseWriter, err error) {
	status, msg := MapError(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

// MapError chooses status and public message. It never returns secret details.
func MapError(err error) (status int, message string) {
	if httpErr, ok := errors.AsType[*Error](err); ok {
		return httpErr.Status, httpErr.Message
	}
	switch {
	case err == nil:
		return http.StatusOK, ""
	case errors.Is(err, auth.ErrMalformed), errors.Is(err, feedback.ErrMalformed):
		return http.StatusBadRequest, "malformed request"
	case errors.Is(err, auth.ErrInvalidCredentials):
		return http.StatusUnauthorized, "invalid credentials"
	case errors.Is(err, auth.ErrSessionNotFound):
		return http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, store.ErrNotFound), errors.Is(err, document.ErrDocumentNotFound),
		errors.Is(err, query.ErrQueryNotFound), errors.Is(err, feedback.ErrQueryNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, document.ErrDocumentAlreadyExists):
		return http.StatusConflict, "already exists"
	case errors.Is(err, document.ErrRetryNotAllowed):
		return http.StatusConflict, "retry not allowed"
	case errors.Is(err, query.ErrPipelineUnavailable):
		return http.StatusServiceUnavailable, "query pipeline unavailable"
	default:
		return http.StatusInternalServerError, "internal error"
	}
}

// DefaultMaxJSONBytes bounds DecodeJSON when maxBytes is not positive.
const DefaultMaxJSONBytes int64 = 1 << 20

// DecodeJSON decodes one JSON value from the request body. It reads at most
// maxBytes, rejects unknown fields and trailing data. Failures are ErrBadJSON
// or ErrPayloadTooLarge so Serve maps them without echoing input.
func DecodeJSON[T any](w http.ResponseWriter, r *http.Request, maxBytes int64) (T, error) {
	var out T
	if maxBytes <= 0 {
		maxBytes = DefaultMaxJSONBytes
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, decodeErr(err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return out, decodeErr(err)
		}
		return out, ErrBadJSON
	}
	return out, nil
}

func decodeErr(err error) error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return ErrPayloadTooLarge
	}
	return ErrBadJSON
}
