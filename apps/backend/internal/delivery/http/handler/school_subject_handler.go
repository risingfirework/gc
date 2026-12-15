package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolSubjectHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolSubjectHandler(service domain.SchoolService, logger *slog.Logger) *SchoolSubjectHandler {
	return &SchoolSubjectHandler{service: service, logger: logger}
}

func (h *SchoolSubjectHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListSchoolSubjects(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInvalidSchoolSubject) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school subjects", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subjects": result})
}

func (h *SchoolSubjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSchoolSubjectRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.CreateSchoolSubject(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolSubject) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolSubjectExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "create school subject", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"subject": result})
}
