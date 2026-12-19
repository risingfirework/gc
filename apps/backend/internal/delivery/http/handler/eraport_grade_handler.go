package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportGradeHandler struct {
	service domain.ReportGradeService
	logger  *slog.Logger
}

func NewEReportGradeHandler(service domain.ReportGradeService, logger *slog.Logger) *EReportGradeHandler {
	return &EReportGradeHandler{service: service, logger: logger}
}

func (h *EReportGradeHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertReportCardGradeRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	grade, err := h.service.Upsert(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidGrade):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrGradeAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "upsert report grade", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"grade": grade})
	}
}

func (h *EReportGradeHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	grades, err := h.service.List(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrInvalidGrade) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrGradeAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report grades", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"grades": grades})
}
