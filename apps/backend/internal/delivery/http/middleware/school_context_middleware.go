package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolMembershipResolver interface {
	GetMembership(ctx context.Context, actorID, schoolID string) (*domain.SchoolMembership, error)
}

type schoolContextKey struct{}

type SchoolContext struct {
	SchoolID       string
	MembershipID   string
	MembershipRole string
}

func SchoolContextFromContext(ctx context.Context) (SchoolContext, bool) {
	value, ok := ctx.Value(schoolContextKey{}).(SchoolContext)
	return value, ok
}

func RequireSchoolMembership(resolver SchoolMembershipResolver, logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			schoolID := chi.URLParam(r, "schoolID")
			if schoolID == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "school context required"})
				return
			}
			if resolver == nil {
				logger.ErrorContext(r.Context(), "school membership resolver unavailable", "school_id", schoolID)
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "school authorization unavailable"})
				return
			}

			membership, err := resolver.GetMembership(r.Context(), claims.UserID, schoolID)
			if errors.Is(err, domain.ErrSchoolAccessDenied) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
				return
			}
			if errors.Is(err, domain.ErrInvalidSchoolRequest) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err != nil {
				logger.ErrorContext(r.Context(), "resolve active school membership", "school_id", schoolID, "error", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
				return
			}
			if membership == nil || membership.ID == "" || membership.SchoolID != schoolID ||
				membership.UserID != claims.UserID || membership.Status != "active" {
				logger.ErrorContext(r.Context(), "invalid active school membership", "school_id", schoolID, "user_id", claims.UserID)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
				return
			}

			ctx := context.WithValue(r.Context(), schoolContextKey{}, SchoolContext{
				SchoolID:       membership.SchoolID,
				MembershipID:   membership.ID,
				MembershipRole: membership.Role,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
