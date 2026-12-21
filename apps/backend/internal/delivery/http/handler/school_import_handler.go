package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type SchoolImportHandler struct {
	schools domain.SchoolService
	imports domain.SchoolImportService
	logger  *slog.Logger
}

func NewSchoolImportHandler(schools domain.SchoolService, imports domain.SchoolImportService, logger *slog.Logger) *SchoolImportHandler {
	return &SchoolImportHandler{schools: schools, imports: imports, logger: logger}
}

type teacherImportRequest struct {
	Records []domain.TeacherImportRecord `json:"records"`
}

type studentImportRequest struct {
	Records []domain.StudentImportRecord `json:"records"`
}

type teacherImportCommitRequest struct {
	SchoolLevel string                        `json:"school_level"`
	Records     []domain.TeacherImportRecord  `json:"records"`
	Validation  domain.ImportValidationResult `json:"validation"`
}

type studentImportCommitRequest struct {
	SchoolLevel string                        `json:"school_level"`
	Records     []domain.StudentImportRecord  `json:"records"`
	Validation  domain.ImportValidationResult `json:"validation"`
}

func (h *SchoolImportHandler) CommitTeachers(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	var input teacherImportCommitRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.imports.CommitTeachers(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input.SchoolLevel, input.Records, input.Validation)
	if errors.Is(err, service.ErrImportRejected) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrImportIdentityConflict) || errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "commit teacher import", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *SchoolImportHandler) CommitStudents(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	var input studentImportCommitRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.imports.CommitStudents(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input.SchoolLevel, input.Records, input.Validation)
	if errors.Is(err, service.ErrImportRejected) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrImportIdentityConflict) || errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "commit student import", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *SchoolImportHandler) ValidateTeachers(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	var input teacherImportRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"validation": service.ValidateTeacherImport(input.Records)})
}

func (h *SchoolImportHandler) ValidateStudents(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	var input studentImportRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"validation": service.ValidateStudentImport(input.Records)})
}

func (h *SchoolImportHandler) ValidateTeacherWorkbook(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	file, err := importFile(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer func() { _ = file.Close() }()
	records, err := service.ParseTeacherWorkbook(file)
	if errors.Is(err, domain.ErrImportFormat) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "parse teacher workbook", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records, "validation": service.ValidateTeacherImport(records)})
}

func (h *SchoolImportHandler) ValidateStudentWorkbook(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !h.requireSchoolManager(w, r, claims.UserID, chi.URLParam(r, "schoolID")) {
		return
	}
	file, err := importFile(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer func() { _ = file.Close() }()
	records, err := service.ParseStudentWorkbook(file)
	if errors.Is(err, domain.ErrImportFormat) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "parse student workbook", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records, "validation": service.ValidateStudentImport(records)})
}

func (h *SchoolImportHandler) requireSchoolManager(w http.ResponseWriter, r *http.Request, actorID, schoolID string) bool {
	canManage, err := h.schools.CanManage(r.Context(), actorID, schoolID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "authorize school import", "school_id", schoolID, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return false
	}
	if !canManage {
		writeError(w, http.StatusForbidden, domain.ErrSchoolAccessDenied.Error())
		return false
	}
	return true
}

func importFile(w http.ResponseWriter, r *http.Request) (io.ReadCloser, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		return nil, errors.New("file Excel tidak valid atau melebihi 20 MB")
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, errors.New("field file wajib diisi")
	}
	return file, nil
}
