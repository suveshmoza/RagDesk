package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
	ErrUnauthorized    = &Error{Status: http.StatusUnauthorized, Message: "unauthorized"}
	ErrNotFound        = &Error{Status: http.StatusNotFound, Message: "not found"}
	ErrConflict        = &Error{Status: http.StatusConflict, Message: "conflict"}
	ErrUnavailable     = &Error{Status: http.StatusServiceUnavailable, Message: "service unavailable"}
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

// MapError chooses status and public message. Domain packages convert their
// errors to *Error before returning so this package stays import-cycle free.
func MapError(err error) (status int, message string) {
	if httpErr, ok := errors.AsType[*Error](err); ok {
		return httpErr.Status, httpErr.Message
	}
	if err == nil {
		return http.StatusOK, ""
	}
	return http.StatusInternalServerError, "internal error"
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
