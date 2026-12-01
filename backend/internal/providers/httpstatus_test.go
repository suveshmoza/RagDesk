package providers_test

import (
	"testing"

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
