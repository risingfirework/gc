package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"tka/apps/backend/internal/domain"
)

func TestWriteMediaErrorHidesInternalDetail(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/media", nil)
	req = req.WithContext(context.WithValue(req.Context(), chimiddleware.RequestIDKey, "req-test-123"))
	rec := httptest.NewRecorder()

	handled := writeMediaError(logger, rec, req, errors.New("write /data/media: permission denied"))

	if !handled {
		t.Fatal("writeMediaError should report handled error")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if strings.Contains(payload["error"], "permission denied") {
		t.Fatalf("response leaks internal detail: %q", payload["error"])
	}
	if got := rec.Header().Get(chimiddleware.RequestIDHeader); got != "req-test-123" {
		t.Fatalf("request id header = %q, want %q", got, "req-test-123")
	}
	if !strings.Contains(logs.String(), "permission denied") {
		t.Fatalf("server log should contain internal detail, got %q", logs.String())
	}
	if !strings.Contains(logs.String(), "req-test-123") {
		t.Fatalf("server log should contain request id, got %q", logs.String())
	}
}

func TestWriteMediaErrorMapsKnownErrors(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/media/1", nil)
	rec := httptest.NewRecorder()

	handled := writeMediaError(logger, rec, req, domain.ErrMediaNotFound)

	if !handled {
		t.Fatal("writeMediaError should report handled error")
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
