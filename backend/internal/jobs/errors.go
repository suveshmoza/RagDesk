package jobs

import "errors"

var (
	ErrJobNotFound      = errors.New("job not found")
	ErrNilJob           = errors.New("job is nil")
	ErrInvalidOperation = errors.New("invalid job operation")
	ErrLeaseLost        = errors.New("job lease lost")
)
