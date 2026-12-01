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

// dummyPasswordHash equalises Argon2id cost when the org or user is missing,
// so login latency does not reveal whether an account exists.
var dummyPasswordHash = mustDummyHash()

func mustDummyHash() string {
	h, err := HashPassword("ragdesk-timing-equaliser")
	if err != nil {
		panic("auth: dummy password hash: " + err.Error())
	}
	return h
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
		_ = VerifyPassword(dummyPasswordHash, input.Password)
		return LoginResult{}, credentialOr(err)
	}
	user, err := s.repo.GetUserByEmail(ctx, org.ID, email)
	if err != nil {
		_ = VerifyPassword(dummyPasswordHash, input.Password)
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

// ResolveSession loads a principal from a raw session cookie value.
// Missing or expired sessions return ErrSessionNotFound.
func (s *Service) ResolveSession(ctx context.Context, rawToken string) (Context, error) {
	if s == nil || s.repo == nil || strings.TrimSpace(rawToken) == "" {
		return Context{}, ErrSessionNotFound
	}
	info, err := s.repo.GetSessionWithUser(ctx, HashSessionToken(rawToken))
	if err != nil {
		return Context{}, err
	}
	return Context{
		UserID:    info.User.ID,
		OrgID:     info.User.OrgID,
		OrgSlug:   info.Org.Slug,
		OrgName:   info.Org.Name,
		Role:      info.User.Role,
		Email:     info.User.Email,
		SessionID: info.SessionID,
	}, nil
}

func credentialOr(err error) error {
	if errors.Is(err, ErrOrganizationNotFound) || errors.Is(err, ErrUserNotFound) || errors.Is(err, store.ErrNotFound) {
		return ErrInvalidCredentials
	}
	return err
}
