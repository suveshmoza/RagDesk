package httpx_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		err    error
		status int
	}{
		{auth.ErrInvalidCredentials, http.StatusUnauthorized},
		{document.ErrDocumentNotFound, http.StatusNotFound},
		{store.ErrNotFound, http.StatusNotFound},
		{document.ErrRetryNotAllowed, http.StatusConflict},
		{errors.New("mystery"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		status, _ := httpx.MapError(tt.err)
		if status != tt.status {
			t.Fatalf("%v: status=%d want %d", tt.err, status, tt.status)
		}
	}
}

func TestServeWritesMappedError(t *testing.T) {
	h := httpx.Serve(func(http.ResponseWriter, *http.Request) error {
		return auth.ErrSessionNotFound
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "unauthorized") {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

type body struct {
	Name string `json:"name"`
}

func decode(t *testing.T, raw string, max int64) (body, error) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(raw))
	return httpx.DecodeJSON[body](httptest.NewRecorder(), r, max)
}

func TestDecodeJSON(t *testing.T) {
	got, err := decode(t, `{"name":"a"}`, 1024)
	if err != nil || got.Name != "a" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	for name, raw := range map[string]string{
		"unknown field": `{"name":"a","extra":1}`,
		"trailing data": `{"name":"a"} {"name":"b"}`,
		"invalid":       `{`,
		"empty":         ``,
	} {
		if _, err := decode(t, raw, 1024); !errors.Is(err, httpx.ErrBadJSON) {
			t.Fatalf("%s: err=%v", name, err)
		}
	}
}

func TestDecodeJSONTooLarge(t *testing.T) {
	_, err := decode(t, `{"name":"`+strings.Repeat("a", 64)+`"}`, 16)
	if !errors.Is(err, httpx.ErrPayloadTooLarge) {
		t.Fatalf("err=%v", err)
	}
	status, _ := httpx.MapError(err)
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d", status)
	}
}

func TestMapErrorExplicitError(t *testing.T) {
	status, msg := httpx.MapError(&httpx.Error{Status: http.StatusTeapot, Message: "short"})
	if status != http.StatusTeapot || msg != "short" {
		t.Fatalf("status=%d msg=%q", status, msg)
	}
}
