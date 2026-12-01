package query

import "errors"

var (
	ErrQueryNotFound       = errors.New("query not found")
	ErrPipelineUnavailable = errors.New("query pipeline unavailable")
	ErrInvalidOrigin       = errors.New("invalid query origin")
)
