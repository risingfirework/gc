package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportDocumentHandler struct {
	service domain.DocumentService
	logger  *slog.Logger
}

func NewEReportDocumentHandler(service domain.DocumentService, logger *slog.Logger) *EReportDocumentHandler {
	return &EReportDocumentHandler{service: service, logger: logger}
}

func (h *EReportDocumentHandler) Issue(w http.ResponseWriter, r *http.Request) {
	var input domain.IssueReportDocumentRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, 400, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, 401, "authentication required")
		return
	}
	item, err := h.service.IssueReportCard(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"), input)
	if errors.Is(err, domain.ErrDocumentAccessDenied) {
		writeError(w, 403, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "issue report document", "error", err)
		writeError(w, 500, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"document": item})
}

func (h *EReportDocumentHandler) Verify(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.Verify(r.Context(), chi.URLParam(r, "token"))
	if errors.Is(err, domain.ErrDocumentNotFound) {
		writeError(w, 404, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "verify report document", "error", err)
		writeError(w, 500, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"valid": true, "document": item})
}

func (h *EReportDocumentHandler) PDF(w http.ResponseWriter, r *http.Request) {
	pdf, number, err := h.service.PDF(r.Context(), chi.URLParam(r, "token"))
	if errors.Is(err, domain.ErrDocumentNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "render report document", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="raport-`+number+`.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdf)
}
