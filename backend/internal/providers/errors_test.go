package providers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestRetryableKinds(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{providers.Timeout(context.DeadlineExceeded), true},
		{providers.RateLimit(errors.New("429")), true},
		{providers.Unavailable(errors.New("down")), true},
		{providers.Auth(errors.New("401")), false},
		{providers.InvalidRequest(errors.New("bad")), false},
		{providers.NotFound(errors.New("gone")), false},
		{providers.Canceled(context.Canceled), false},
		{nil, false},
	}
	for _, tc := range cases {
		if got := providers.Retryable(tc.err); got != tc.want {
			t.Fatalf("Retryable(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

func TestKindOfContextAndWrap(t *testing.T) {
	if providers.KindOf(context.DeadlineExceeded) != providers.KindTimeout {
		t.Fatal("deadline")
	}
	if providers.KindOf(context.Canceled) != providers.KindCancelled {
		t.Fatal("canceled")
	}
	err := providers.Wrap(providers.KindAuth, "nope", errors.New("x"))
	if !errors.Is(err, providers.NewError(providers.KindAuth, "")) {
		t.Fatalf("Is kind: %v", err)
	}
	var pe *providers.Error
	if !errors.As(err, &pe) || pe.Kind != providers.KindAuth {
		t.Fatalf("As: %#v", pe)
	}
	if errors.Unwrap(err) == nil {
		t.Fatal("expected unwrap")
	}
}

func TestNewErrorMessage(t *testing.T) {
	err := providers.NewError(providers.KindInvalidRequest, "bad input")
	if err.Error() != "bad input" {
		t.Fatalf("Error() = %q", err.Error())
	}
}
