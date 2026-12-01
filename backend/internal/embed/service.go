package embed

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("embed token not found")
	ErrInvalidInput  = errors.New("invalid embed token input")
	ErrUnauthorized  = errors.New("embed token unauthorized")
	ErrOriginDenied  = errors.New("embed origin not allowed")
	ErrTokenRevoked  = errors.New("embed token revoked")
	ErrMissingToken  = errors.New("missing embed token")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (CreateResult, error) {
	if s == nil || s.repo == nil {
		return CreateResult{}, ErrInvalidInput
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return CreateResult{}, ErrInvalidInput
	}
	origins, err := NormalizeOrigins(in.AllowedOrigins)
	if err != nil {
		return CreateResult{}, ErrInvalidInput
	}
	rate := in.RateLimitPerMinute
	if rate <= 0 {
		rate = 30
	}
	raw, hash, prefix, err := NewRawToken()
	if err != nil {
		return CreateResult{}, err
	}
	createdBy := in.CreatedByUserID
	tok, err := s.repo.Create(ctx, in.OrgID, name, hash, prefix, origins, rate, &createdBy)
	if err != nil {
		return CreateResult{}, err
	}
	return CreateResult{Token: tok, Raw: raw}, nil
}

func (s *Service) List(ctx context.Context, orgID uuid.UUID) ([]Token, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidInput
	}
	return s.repo.List(ctx, orgID)
}

func (s *Service) Revoke(ctx context.Context, orgID, id uuid.UUID) (Token, error) {
	if s == nil || s.repo == nil {
		return Token{}, ErrInvalidInput
	}
	tok, err := s.repo.Revoke(ctx, orgID, id)
	if err != nil {
		return Token{}, err
	}
	return tok, nil
}

// Authenticate validates a raw token and parent origin against the allowlist.
func (s *Service) Authenticate(ctx context.Context, rawToken, parentOrigin string) (Token, error) {
	if s == nil || s.repo == nil {
		return Token{}, ErrUnauthorized
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || !strings.HasPrefix(rawToken, TokenPrefix) {
		return Token{}, ErrMissingToken
	}
	tok, err := s.repo.GetByHash(ctx, HashRawToken(rawToken))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Token{}, ErrUnauthorized
		}
		return Token{}, err
	}
	if tok.RevokedAt != nil {
		return Token{}, ErrTokenRevoked
	}
	if !OriginAllowed(tok.AllowedOrigins, parentOrigin) {
		return Token{}, ErrOriginDenied
	}
	return tok, nil
}
