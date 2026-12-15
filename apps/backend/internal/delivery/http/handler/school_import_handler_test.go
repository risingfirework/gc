package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"tka/apps/backend/internal/domain"
)

type schoolImportServiceStub struct {
	canManageErr error
}

func (s *schoolImportServiceStub) Create(context.Context, string, domain.CreateSchoolRequest) (*domain.School, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) List(context.Context, string) ([]domain.School, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) AddMember(context.Context, string, string, domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListMembers(context.Context, string, string) ([]domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListAuditLogs(context.Context, string, string, int) ([]domain.AuditLogEntry, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) CanManage(context.Context, string, string) (bool, error) {
	return false, s.canManageErr
}

func TestSchoolImportHandlerReturnsServerErrorWhenAuthorizationCheckFails(t *testing.T) {
	handler := NewSchoolImportHandler(
		&schoolImportServiceStub{canManageErr: errors.New("database unavailable")},
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/", nil)

	if handler.requireSchoolManager(response, request, "user-id", "school-id") {
		t.Fatal("requireSchoolManager() = true, want false when authorization query fails")
	}
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
