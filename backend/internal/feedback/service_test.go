package feedback

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/uuid"
)

type fakeRepo struct {
	inOrg   bool
	rating  int
	comment *string
	calls   int
}

func (f *fakeRepo) QueryInOrg(context.Context, uuid.UUID, uuid.UUID) error {
	if !f.inOrg {
		return ErrQueryNotFound
	}
	return nil
}

func (f *fakeRepo) Upsert(_ context.Context, queryID, userID uuid.UUID, rating int, comment *string) (Feedback, error) {
	f.calls++
	f.rating = rating
	f.comment = comment
	out := Feedback{QueryID: queryID, UserID: userID, Rating: rating}
	if comment != nil {
		out.Comment = *comment
	}
	return out, nil
}

func TestUpsertRejectsBadRating(t *testing.T) {
	repo := &fakeRepo{inOrg: true}
	_, err := NewService(repo).Upsert(context.Background(), Input{
		QueryID: uuid.New(),
		UserID:  uuid.New(),
		OrgID:   uuid.New(),
		Rating:  0,
	})
	if err != ErrMalformed {
		t.Fatalf("got %v", err)
	}
	if repo.calls != 0 {
		t.Fatalf("upsert calls = %d", repo.calls)
	}
}

func TestUpsertTrimsAndCapsComment(t *testing.T) {
	repo := &fakeRepo{inOrg: true}
	svc := NewService(repo)
	id := uuid.New()
	got, err := svc.Upsert(context.Background(), Input{
		QueryID: id,
		UserID:  uuid.New(),
		OrgID:   uuid.New(),
		Rating:  1,
		Comment: "  hello  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Comment != "hello" || repo.comment == nil || *repo.comment != "hello" {
		t.Fatalf("comment = %q stored %#v", got.Comment, repo.comment)
	}

	_, err = svc.Upsert(context.Background(), Input{
		QueryID: id,
		Rating:  -1,
		Comment: strings.Repeat("a", MaxCommentRunes+1),
	})
	if err != ErrMalformed {
		t.Fatalf("cap got %v", err)
	}
	if utf8.RuneCountInString(strings.Repeat("é", MaxCommentRunes)) != MaxCommentRunes {
		t.Fatal("rune length fixture")
	}
	_, err = svc.Upsert(context.Background(), Input{
		QueryID: id,
		Rating:  1,
		Comment: strings.Repeat("é", MaxCommentRunes),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpsertMissingQuery(t *testing.T) {
	repo := &fakeRepo{}
	_, err := NewService(repo).Upsert(context.Background(), Input{
		QueryID: uuid.New(),
		UserID:  uuid.New(),
		OrgID:   uuid.New(),
		Rating:  1,
		Comment: "ok",
	})
	if err != ErrQueryNotFound {
		t.Fatalf("got %v", err)
	}
	if repo.calls != 0 {
		t.Fatalf("upsert calls = %d", repo.calls)
	}
}

func TestUpsertReplacesRatingAndComment(t *testing.T) {
	repo := &fakeRepo{inOrg: true}
	svc := NewService(repo)
	queryID := uuid.New()
	userID := uuid.New()
	first, err := svc.Upsert(context.Background(), Input{
		QueryID: queryID,
		UserID:  userID,
		OrgID:   uuid.New(),
		Rating:  1,
		Comment: "up",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Upsert(context.Background(), Input{
		QueryID: queryID,
		UserID:  userID,
		OrgID:   uuid.New(),
		Rating:  -1,
		Comment: "   ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.Rating != 1 || second.Rating != -1 {
		t.Fatalf("ratings %d then %d", first.Rating, second.Rating)
	}
	if second.Comment != "" || repo.comment != nil {
		t.Fatalf("empty comment stored as %#v response %q", repo.comment, second.Comment)
	}
	if repo.calls != 2 || repo.rating != -1 {
		t.Fatalf("calls=%d rating=%d", repo.calls, repo.rating)
	}
}
