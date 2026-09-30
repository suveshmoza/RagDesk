package eval

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestRetryProviderStopsOnSuccess(t *testing.T) {
	prev := providerRetryWait
	providerRetryWait = []time.Duration{0, 0, 0}
	t.Cleanup(func() { providerRetryWait = prev })

	calls := 0
	got, err := retryProvider(context.Background(), func() (string, error) {
		calls++
		if calls < 3 {
			return "", providers.RateLimit(errors.New("429"))
		}
		return "ok", nil
	})
	if err != nil || got != "ok" || calls != 3 {
		t.Fatalf("got %q err %v calls %d", got, err, calls)
	}
}

func TestRetryProviderDoesNotRetryAuth(t *testing.T) {
	calls := 0
	_, err := retryProvider(context.Background(), func() (int, error) {
		calls++
		return 0, providers.Auth(errors.New("no"))
	})
	if calls != 1 || !providers.Retryable(err) && providers.KindOf(err) != providers.KindAuth {
		t.Fatalf("calls %d err %v", calls, err)
	}
	if providers.KindOf(err) != providers.KindAuth {
		t.Fatalf("kind %v", providers.KindOf(err))
	}
}

func TestRetryProviderHonorsCancel(t *testing.T) {
	prev := providerRetryWait
	providerRetryWait = []time.Duration{time.Hour}
	t.Cleanup(func() { providerRetryWait = prev })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := retryProvider(ctx, func() (int, error) {
		return 0, providers.Unavailable(errors.New("down"))
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err %v", err)
	}
}
