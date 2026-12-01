package providers_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestFromHTTPStatus(t *testing.T) {
	tests := []struct {
		code      int
		kind      providers.Kind
		retryable bool
	}{
		{400, providers.KindInvalidRequest, false},
		{413, providers.KindInvalidRequest, false},
		{422, providers.KindInvalidRequest, false},
		{418, providers.KindInvalidRequest, false},
		{401, providers.KindAuth, false},
		{403, providers.KindAuth, false},
		{404, providers.KindNotFound, false},
		{408, providers.KindUnavailable, true},
		{429, providers.KindRateLimit, true},
		{500, providers.KindUnavailable, true},
		{502, providers.KindUnavailable, true},
		{503, providers.KindUnavailable, true},
		{504, providers.KindUnavailable, true},
	}
	for _, tt := range tests {
		err := providers.FromHTTPStatus(tt.code)
		if got := providers.KindOf(err); got != tt.kind {
			t.Errorf("status %d: kind = %v, want %v", tt.code, got, tt.kind)
		}
		if got := providers.Retryable(err); got != tt.retryable {
			t.Errorf("status %d: retryable = %v, want %v", tt.code, got, tt.retryable)
		}
	}
}

func TestFromHTTPStatusSuccess(t *testing.T) {
	for _, code := range []int{200, 201, 204, 299} {
		if err := providers.FromHTTPStatus(code); err != nil {
			t.Errorf("status %d: err = %v, want nil", code, err)
		}
	}
}

func TestFromHTTPResponseRetryAfter(t *testing.T) {
	res := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"7"}},
	}
	err := providers.FromHTTPResponse(res)
	if providers.KindOf(err) != providers.KindRateLimit {
		t.Fatalf("kind=%v", providers.KindOf(err))
	}
	if got := providers.RetryAfterOf(err); got != 7*time.Second {
		t.Fatalf("RetryAfter=%v want 7s", got)
	}
}

func TestParseRetryAfter(t *testing.T) {
	d, ok := providers.ParseRetryAfter("12")
	if !ok || d != 12*time.Second {
		t.Fatalf("delta: %v %v", d, ok)
	}
	if _, ok := providers.ParseRetryAfter(""); ok {
		t.Fatal("empty should fail")
	}
	if _, ok := providers.ParseRetryAfter("nope"); ok {
		t.Fatal("junk should fail")
	}
}
