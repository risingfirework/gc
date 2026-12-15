package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolHandler(service domain.SchoolService, logger *slog.Logger) *SchoolHandler {
	return &SchoolHandler{service: service, logger: logger}
}

func (h *SchoolHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSchoolRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.Create(r.Context(), claims.UserID, input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "create school", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"school": result})
}

func (h *SchoolHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.List(r.Context(), claims.UserID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list schools", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"schools": result})
}

func (h *SchoolHandler) UpdateBranding(w http.ResponseWriter, r *http.Request) {
	var input domain.UpdateSchoolBrandingRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.UpdateBranding(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "update school branding", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"school": result})
}

func (h *SchoolHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	var input domain.AddSchoolMemberRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.AddMember(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolMemberExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "add school member", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"membership": result})
}

func (h *SchoolHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListMembers(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school members", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": result})
}

func (h *SchoolHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListAuditLogs(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), 100)
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school audit logs", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": result})
}
