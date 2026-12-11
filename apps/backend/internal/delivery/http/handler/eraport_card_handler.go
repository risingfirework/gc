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
