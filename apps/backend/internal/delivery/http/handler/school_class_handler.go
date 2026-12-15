package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolClassHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolClassHandler(service domain.SchoolService, logger *slog.Logger) *SchoolClassHandler {
	return &SchoolClassHandler{service: service, logger: logger}
}

func (h *SchoolClassHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListSchoolClasses(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), r.URL.Query().Get("academic_year_id"))
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInvalidSchoolClass) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school classes", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"classes": result})
}

func (h *SchoolClassHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSchoolClassRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.CreateSchoolClass(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolClass) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrAcademicYearNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolClassExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "create school class", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"class": result})
}
