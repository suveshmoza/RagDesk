package document

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrDocumentAlreadyExists = errors.New("document already exists")
	ErrDocumentNotFound      = errors.New("document not found")
	ErrJobNotFound           = errors.New("job not found")
	ErrRetryNotAllowed       = errors.New("retry not allowed")
)

type DuplicateError struct {
	DocumentID uuid.UUID
}

func (e *DuplicateError) Error() string { return ErrDocumentAlreadyExists.Error() }

func (e *DuplicateError) Unwrap() error { return ErrDocumentAlreadyExists }
