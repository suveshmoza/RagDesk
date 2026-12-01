package feedback

import (
	"context"
	"strings"
	"unicode/utf8"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Upsert(ctx context.Context, in Input) (Feedback, error) {
	if in.Rating != -1 && in.Rating != 1 {
		return Feedback{}, ErrMalformed
	}
	comment := strings.TrimSpace(in.Comment)
	if utf8.RuneCountInString(comment) > MaxCommentRunes {
		return Feedback{}, ErrMalformed
	}
	var stored *string
	if comment != "" {
		stored = &comment
	}
	if err := s.repo.QueryInOrg(ctx, in.OrgID, in.QueryID); err != nil {
		return Feedback{}, err
	}
	return s.repo.Upsert(ctx, in.QueryID, in.UserID, in.Rating, stored)
}
