package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolAcademicYearHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolAcademicYearHandler(service domain.SchoolService, logger *slog.Logger) *SchoolAcademicYearHandler {
	return &SchoolAcademicYearHandler{service: service, logger: logger}
}

func (h *SchoolAcademicYearHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListAcademicYears(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school academic years", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"academic_years": result})
}

func (h *SchoolAcademicYearHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateAcademicYearRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.CreateAcademicYear(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidAcademicYear) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrAcademicYearExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "create school academic year", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"academic_year": result})
}

func (h *SchoolAcademicYearHandler) SetCurrent(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.service.SetCurrentAcademicYear(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "yearID"))
	if errors.Is(err, domain.ErrInvalidAcademicYear) {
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
	if err != nil {
		h.logger.ErrorContext(r.Context(), "set current school academic year", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
