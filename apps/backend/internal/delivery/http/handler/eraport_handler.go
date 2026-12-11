package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportHandler struct {
	service domain.ReportService
	logger  *slog.Logger
}

func NewEReportHandler(service domain.ReportService, logger *slog.Logger) *EReportHandler {
	return &EReportHandler{service: service, logger: logger}
}

func (h *EReportHandler) CreatePeriod(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateReportPeriodRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	period, err := h.service.CreatePeriod(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidReportPeriod):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrReportPeriodAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrReportPeriodExists):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "create report period", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"period": period})
	}
}

func (h *EReportHandler) ListPeriods(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	periods, err := h.service.ListPeriods(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if errors.Is(err, domain.ErrInvalidReportPeriod) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report periods", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"periods": periods})
}
