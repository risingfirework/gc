package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportCardHandler struct {
	service domain.ReportCardService
	logger  *slog.Logger
}

func NewEReportCardHandler(service domain.ReportCardService, logger *slog.Logger) *EReportCardHandler {
	return &EReportCardHandler{service: service, logger: logger}
}

func (h *EReportCardHandler) Generate(w http.ResponseWriter, r *http.Request) {
	var input domain.GenerateReportCardsRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.GenerateCards(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidReportCardGeneration):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrReportCardAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "generate report cards", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, result)
	}
}

func (h *EReportCardHandler) GradeSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.GradeSummary(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), r.URL.Query().Get("period_id"))
	switch {
	case errors.Is(err, domain.ErrInvalidReportCardGeneration):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrReportCardAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "summarize report card grades", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"summary": items})
	}
}

func (h *EReportCardHandler) CBTSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.CBTSummary(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	switch {
	case errors.Is(err, domain.ErrReportCardAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "summarize school CBT results", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"summary": items})
	}
}

func (h *EReportCardHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.ListCards(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), r.URL.Query().Get("period_id"))
	if errors.Is(err, domain.ErrReportCardAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report cards", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report_cards": items})
}

func (h *EReportCardHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	item, err := h.service.GetCard(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrReportCardAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "get report card", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report_card": item})
}
