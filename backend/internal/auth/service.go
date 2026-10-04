package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	orgSlug := strings.ToLower(strings.TrimSpace(input.OrgSlug))
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if orgSlug == "" || email == "" || input.Password == "" {
		return LoginResult{}, ErrMalformed
	}

	org, err := s.repo.GetOrganizationBySlug(ctx, orgSlug)
	if err != nil {
		return LoginResult{}, credentialOr(err)
	}
	user, err := s.repo.GetUserByEmail(ctx, org.ID, email)

	if err != nil {
		return LoginResult{}, credentialOr(err)
	}

	if !VerifyPassword(user.PasswordHash, input.Password) {
		return LoginResult{}, ErrInvalidCredentials
	}

	raw, hash, err := NewSessionToken()
	if err != nil {
		return LoginResult{}, err
	}
	csrfToken, err := NewCSRFToken()
	if err != nil {
		return LoginResult{}, err
	}
	expires := SessionExpires(time.Now(), DefaultSessionTTL)
	if err := s.repo.CreateSession(ctx, user.ID, hash, expires); err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		User:      user,
		Org:       org,
		RawToken:  raw,
		CSRFToken: csrfToken,
		Expires:   expires,
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}

	hash := HashSessionToken(rawToken)
	return s.repo.DeleteSessionByTokenHash(ctx, hash)
}

func credentialOr(err error) error {
	if errors.Is(err, ErrOrganizationNotFound) || errors.Is(err, ErrUserNotFound) || errors.Is(err, store.ErrNotFound) {
		return ErrInvalidCredentials
	}
	return err
}
