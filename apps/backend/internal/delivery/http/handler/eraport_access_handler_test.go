package handler

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

type reportAccessAuth struct{ domain.AuthService }

func (reportAccessAuth) ValidateAccessToken(context.Context, string) (*domain.AuthClaims, error) {
	return &domain.AuthClaims{UserID: "teacher"}, nil
}

type deniedGradeService struct{ domain.ReportGradeService }

func (deniedGradeService) List(context.Context, string, string, string) ([]domain.ReportCardGrade, error) {
	return nil, domain.ErrGradeAccessDenied
}

type deniedApprovalService struct{ domain.ReportApprovalService }

func (deniedApprovalService) List(context.Context, string, string, string) ([]domain.ReportCardApproval, error) {
	return nil, domain.ErrApprovalAccessDenied
}

type deniedCommonService struct{ domain.ReportCommonService }

func (deniedCommonService) ListExtracurriculars(context.Context, string, string, string) ([]domain.ReportExtracurricular, error) {
	return nil, domain.ErrCommonReportAccessDenied
}

func (deniedCommonService) ListNotes(context.Context, string, string, string) ([]domain.ReportNote, error) {
	return nil, domain.ErrCommonReportAccessDenied
}

func TestReportComponentReadAccessDeniedReturnsForbidden(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	common := NewEReportCommonHandler(deniedCommonService{}, logger)
	cases := map[string]http.HandlerFunc{
		"grades":           NewEReportGradeHandler(deniedGradeService{}, logger).List,
		"approvals":        NewEReportApprovalHandler(deniedApprovalService{}, logger).List,
		"extracurriculars": common.ExtracurricularList,
		"notes":            common.NoteList,
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Authorization", "Bearer token")
			response := httptest.NewRecorder()
			middleware.RequireAuth(reportAccessAuth{})(handler).ServeHTTP(response, request)
			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403: %s", response.Code, response.Body.String())
			}
		})
	}
}
