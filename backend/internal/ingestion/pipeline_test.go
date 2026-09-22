package ingestion_test

import (
	"errors"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

func TestIsPermanent(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"empty", ingestion.ErrEmptyContent, true},
		{"notfound", store.ErrNotFound, true},
		{"auth", providers.NewError(providers.KindAuth, "nope"), true},
		{"invalid", providers.NewError(providers.KindInvalidRequest, "bad"), true},
		{"timeout", providers.NewError(providers.KindTimeout, "slow"), false},
		{"unavailable", providers.NewError(providers.KindUnavailable, "down"), false},
		{"plain", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ingestion.IsPermanent(tc.err); got != tc.want {
				t.Fatalf("IsPermanent(%v)=%v want %v", tc.err, got, tc.want)
			}
		})
	}
}
