package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportApprovalHandler struct {
	service domain.ReportApprovalService
	logger  *slog.Logger
}

func NewEReportApprovalHandler(service domain.ReportApprovalService, logger *slog.Logger) *EReportApprovalHandler {
	return &EReportApprovalHandler{service: service, logger: logger}
}

func (h *EReportApprovalHandler) Approve(w http.ResponseWriter, r *http.Request) {
	var input domain.ApproveReportCardRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	item, err := h.service.Approve(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidApproval):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrApprovalAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "approve report card", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"approval": item})
	}
}

func (h *EReportApprovalHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.List(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrInvalidApproval) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrApprovalAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report approvals", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": items})
}
