package middleware

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type schoolMembershipResolverStub struct {
	membership *domain.SchoolMembership
	err        error
	userID     string
	schoolID   string
}

func (s *schoolMembershipResolverStub) GetMembership(_ context.Context, userID, schoolID string) (*domain.SchoolMembership, error) {
	s.userID = userID
	s.schoolID = schoolID
	return s.membership, s.err
}

func TestRequireSchoolMembershipAddsActiveMembershipToContext(t *testing.T) {
	resolver := &schoolMembershipResolverStub{
		membership: &domain.SchoolMembership{
			ID:       "membership-1",
			SchoolID: "school-1",
			UserID:   "user-1",
			Role:     domain.SchoolRoleTeacher,
			Status:   "active",
		},
	}
	router := chi.NewRouter()
	router.Route("/schools/{schoolID}", func(router chi.Router) {
		router.Use(RequireSchoolMembership(resolver, slog.New(slog.NewTextHandler(io.Discard, nil))))
		router.Get("/", func(w http.ResponseWriter, r *http.Request) {
			schoolContext, ok := SchoolContextFromContext(r.Context())
			if !ok {
				t.Error("school context missing")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if schoolContext.SchoolID != "school-1" ||
				schoolContext.MembershipID != "membership-1" ||
				schoolContext.MembershipRole != domain.SchoolRoleTeacher {
				t.Errorf("school context = %+v", schoolContext)
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
	request := httptest.NewRequest(http.MethodGet, "/schools/school-1/", nil)
	request = request.WithContext(context.WithValue(request.Context(), claimsContextKey{}, domain.AuthClaims{UserID: "user-1"}))
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if resolver.userID != "user-1" || resolver.schoolID != "school-1" {
		t.Fatalf("resolver arguments = (%q, %q)", resolver.userID, resolver.schoolID)
	}
}

func TestRequireSchoolMembershipRejectsDeniedAndUnavailableMembership(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		membership *domain.SchoolMembership
		err        error
		wantStatus int
	}{
		{name: "non-member", err: domain.ErrSchoolAccessDenied, wantStatus: http.StatusForbidden},
		{name: "database error", err: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
		{
			name: "inactive membership",
			membership: &domain.SchoolMembership{
				ID:       "membership-1",
				SchoolID: "school-1",
				UserID:   "user-1",
				Status:   "suspended",
			},
			wantStatus: http.StatusInternalServerError,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			router := chi.NewRouter()
			router.Route("/schools/{schoolID}", func(router chi.Router) {
				router.Use(RequireSchoolMembership(&schoolMembershipResolverStub{
					membership: testCase.membership,
					err:        testCase.err,
				}, slog.New(slog.NewTextHandler(io.Discard, nil))))
				router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})
			})
			request := httptest.NewRequest(http.MethodGet, "/schools/school-1/", nil)
			request = request.WithContext(context.WithValue(request.Context(), claimsContextKey{}, domain.AuthClaims{UserID: "user-1"}))
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != testCase.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, testCase.wantStatus, response.Body.String())
			}
		})
	}
}
