package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

// LessonScheduleHandler menyediakan jadwal KBM untuk portal sekolah:
// operator/kepala sekolah menyimpan jadwal per kelas, anggota sekolah
// membaca, dan guru melihat jadwal mengajarnya sendiri.
type LessonScheduleHandler struct {
	service domain.LessonScheduleService
	logger  *slog.Logger
}

func NewLessonScheduleHandler(service domain.LessonScheduleService, logger *slog.Logger) *LessonScheduleHandler {
	return &LessonScheduleHandler{service: service, logger: logger}
}

func (h *LessonScheduleHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrScheduleInvalid):
		writeError(w, http.StatusUnprocessableEntity, "periksa isian jadwal (hari 1-7, jam ke-1..20, blok JP, jumlah slot maksimum 60)")
	case errors.Is(err, domain.ErrScheduleConflict):
		writeError(w, http.StatusConflict, "jadwal bentrok: jam kelas tumpang tindih atau guru mengajar di kelas lain pada jam yang sama")
	case errors.Is(err, domain.ErrAttendanceClassUnknown):
		writeError(w, http.StatusNotFound, "kelas tidak ditemukan di sekolah ini")
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, "hanya operator/kepala sekolah yang dapat menyimpan jadwal")
	default:
		h.logger.ErrorContext(r.Context(), "lesson schedule", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *LessonScheduleHandler) ClassList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	classID := r.URL.Query().Get("class_id")
	if classID == "" {
		writeError(w, http.StatusBadRequest, "parameter class_id wajib diisi")
		return
	}
	items, err := h.service.ListForClass(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), classID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": items})
}

func (h *LessonScheduleHandler) SchoolList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.ListForSchool(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": items})
}

func (h *LessonScheduleHandler) Replace(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.ReplaceLessonScheduleRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	items, err := h.service.ReplaceForClass(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": items})
}

func (h *LessonScheduleHandler) Mine(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.TeacherSchedule(r.Context(), claims.UserID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "teacher schedule", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": items})
}
