package auth

import "errors"

var (
	ErrMalformed            = errors.New("malformed request")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrSessionNotFound      = errors.New("session not found")
)
