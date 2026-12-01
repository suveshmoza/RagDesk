package feedback

import "errors"

var (
	ErrQueryNotFound = errors.New("query not found")
	ErrMalformed     = errors.New("malformed request")
)
