package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

// AttendanceHandler menyediakan absensi siswa harian untuk portal sekolah.
type AttendanceHandler struct {
	service domain.AttendanceService
	logger  *slog.Logger
}

func NewAttendanceHandler(service domain.AttendanceService, logger *slog.Logger) *AttendanceHandler {
	return &AttendanceHandler{service: service, logger: logger}
}

// writeAttendanceError memetakan error domain absensi ke respons HTTP.
func writeAttendanceError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, domain.ErrAttendanceInvalid):
		writeError(w, http.StatusUnprocessableEntity, "periksa tanggal (YYYY-MM-DD, tidak melebihi hari ini) dan status absensi")
		return true
	case errors.Is(err, domain.ErrAttendanceClassUnknown):
		writeError(w, http.StatusNotFound, err.Error())
		return true
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, "hanya operator, kepala sekolah, atau guru kelas terkait yang dapat mengelola absensi")
		return true
	default:
		return false
	}
}

func (h *AttendanceHandler) Sheet(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	schoolID := chi.URLParam(r, "schoolID")
	classID := r.URL.Query().Get("class_id")
	date := r.URL.Query().Get("date")
	if classID == "" || date == "" {
		writeError(w, http.StatusBadRequest, "parameter class_id dan date wajib diisi")
		return
	}
	sheet, can, err := h.service.Sheet(r.Context(), claims.UserID, schoolID, classID, date)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "attendance sheet", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sheet": sheet, "can_record": can})
}

func (h *AttendanceHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.AttendanceUpsertRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if input.ClassID == "" {
		writeError(w, http.StatusBadRequest, "class_id wajib diisi")
		return
	}
	count, err := h.service.Upsert(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "attendance upsert", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": count})
}

func (h *AttendanceHandler) Summary(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	schoolID := chi.URLParam(r, "schoolID")
	classID := r.URL.Query().Get("class_id")
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if classID == "" || start == "" || end == "" {
		writeError(w, http.StatusBadRequest, "parameter class_id, start, dan end wajib diisi")
		return
	}
	items, err := h.service.Summary(r.Context(), claims.UserID, schoolID, classID, start, end)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "attendance summary", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": items})
}

// TeacherSheet merender daftar guru + status absensi hari itu.
func (h *AttendanceHandler) TeacherSheet(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		writeError(w, http.StatusBadRequest, "parameter date wajib diisi")
		return
	}
	sheet, can, err := h.service.TeacherSheet(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), date)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "teacher attendance sheet", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sheet": sheet, "can_record": can})
}

func (h *AttendanceHandler) TeacherUpsert(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.TeacherAttendanceUpsertRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	count, err := h.service.TeacherUpsert(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "teacher attendance upsert", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": count})
}

func (h *AttendanceHandler) TeacherSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		writeError(w, http.StatusBadRequest, "parameter start dan end wajib diisi")
		return
	}
	items, err := h.service.TeacherSummary(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), start, end)
	if err != nil {
		if writeAttendanceError(w, err) {
			return
		}
		h.logger.ErrorContext(r.Context(), "teacher attendance summary", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": items})
}
