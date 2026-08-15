package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) CreateOrganization(ctx context.Context, slug, name string) (Organization, error) {
	return mapped(s.q.CreateOrganization(ctx, sqlc.CreateOrganizationParams{
		Slug: slug,
		Name: name,
	}))
}

func (s *Store) GetOrganizationByID(ctx context.Context, id uuid.UUID) (Organization, error) {
	return mapped(s.q.GetOrganizationByID(ctx, id))
}

func (s *Store) GetOrganizationBySlug(ctx context.Context, slug string) (Organization, error) {
	return mapped(s.q.GetOrganizationBySlug(ctx, slug))
}
