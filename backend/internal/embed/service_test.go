package embed_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/embed"
)

type memRepo struct {
	byHash map[string]embed.Token
	byID   map[uuid.UUID]embed.Token
}

func newMem() *memRepo {
	return &memRepo{byHash: map[string]embed.Token{}, byID: map[uuid.UUID]embed.Token{}}
}

func (m *memRepo) Create(_ context.Context, orgID uuid.UUID, name, tokenHash, tokenPrefix string, origins []string, rateLimit int, createdBy *uuid.UUID) (embed.Token, error) {
	tok := embed.Token{
		ID:                 uuid.New(),
		OrgID:              orgID,
		Name:               name,
		TokenPrefix:        tokenPrefix,
		AllowedOrigins:     append([]string(nil), origins...),
		RateLimitPerMinute: rateLimit,
		CreatedByUserID:    createdBy,
	}
	m.byHash[tokenHash] = tok
	m.byID[tok.ID] = tok
	return tok, nil
}

func (m *memRepo) List(_ context.Context, orgID uuid.UUID) ([]embed.Token, error) {
	out := []embed.Token{}
	for _, t := range m.byID {
		if t.OrgID == orgID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *memRepo) GetByHash(_ context.Context, tokenHash string) (embed.Token, error) {
	tok, ok := m.byHash[tokenHash]
	if !ok {
		return embed.Token{}, embed.ErrNotFound
	}
	return tok, nil
}

func (m *memRepo) Get(_ context.Context, orgID, id uuid.UUID) (embed.Token, error) {
	tok, ok := m.byID[id]
	if !ok || tok.OrgID != orgID {
		return embed.Token{}, embed.ErrNotFound
	}
	return tok, nil
}

func (m *memRepo) Revoke(_ context.Context, orgID, id uuid.UUID) (embed.Token, error) {
	tok, err := m.Get(context.Background(), orgID, id)
	if err != nil {
		return embed.Token{}, err
	}
	now := tok.CreatedAt
	tok.RevokedAt = &now
	m.byID[id] = tok
	m.byHash[embed.HashRawToken("unused")] = tok // hash key unchanged; update by scanning
	for h, t := range m.byHash {
		if t.ID == id {
			m.byHash[h] = tok
		}
	}
	return tok, nil
}

func TestServiceCreateAuthenticate(t *testing.T) {
	svc := embed.NewService(newMem())
	org := uuid.New()
	user := uuid.New()
	res, err := svc.Create(context.Background(), embed.CreateInput{
		OrgID:          org,
		CreatedByUserID: user,
		Name:           "docs",
		AllowedOrigins: []string{"https://docs.example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Raw == "" || res.Token.TokenPrefix == "" {
		t.Fatal("expected raw token")
	}
	tok, err := svc.Authenticate(context.Background(), res.Raw, "https://docs.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if tok.OrgID != org {
		t.Fatalf("org mismatch")
	}
	if _, err := svc.Authenticate(context.Background(), res.Raw, "https://evil.example.com"); err != embed.ErrOriginDenied {
		t.Fatalf("want origin denied, got %v", err)
	}
}
