package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

type SchoolAssignmentHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolAssignmentHandler(service domain.SchoolService, logger *slog.Logger) *SchoolAssignmentHandler {
	return &SchoolAssignmentHandler{service: service, logger: logger}
}

func (h *SchoolAssignmentHandler) respondError(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrInvalidAssignment):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrAssignmentExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		h.logger.ErrorContext(r.Context(), "school class assignment", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
	return true
}

func (h *SchoolAssignmentHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListClassAssignments(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "classID"))
	if h.respondError(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SchoolAssignmentHandler) Student(w http.ResponseWriter, r *http.Request) {
	var input domain.ClassStudentRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.service.AssignClassStudent(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "classID"), input.UserID)
	if h.respondError(w, r, err) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (h *SchoolAssignmentHandler) Teacher(w http.ResponseWriter, r *http.Request) {
	var input domain.ClassTeacherRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.service.AssignClassTeacher(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "classID"), input.UserID, input.SubjectID)
	if h.respondError(w, r, err) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}
