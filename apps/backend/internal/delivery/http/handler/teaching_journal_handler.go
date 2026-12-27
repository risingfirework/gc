package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

// TeachingJournalHandler melayani pencatatan jurnal oleh guru untuk
// kelas/mapel yang ditugaskan kepadanya; operator dan kepala sekolah
// membaca rekap seluruh sekolah.
type TeachingJournalHandler struct {
	service domain.TeachingJournalService
	logger  *slog.Logger
}

func NewTeachingJournalHandler(service domain.TeachingJournalService, logger *slog.Logger) *TeachingJournalHandler {
	return &TeachingJournalHandler{service: service, logger: logger}
}

func (h *TeachingJournalHandler) Assignments(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.TeacherAssignments(r.Context(), claims.UserID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list teacher assignments", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

func (h *TeachingJournalHandler) MyList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	query := r.URL.Query()
	items, err := h.service.ListForTeacher(r.Context(), claims.UserID,
		query.Get("class_id"), query.Get("subject_id"), query.Get("start"), query.Get("end"))
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list teacher journals", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"journals": items})
}

func (h *TeachingJournalHandler) SchoolList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	query := r.URL.Query()
	items, err := h.service.ListForSchool(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"),
		query.Get("class_id"), query.Get("start"), query.Get("end"))
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, "hanya operator atau kepala sekolah yang dapat melihat rekap jurnal")
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school journals", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"journals": items})
}

func (h *TeachingJournalHandler) decode(w http.ResponseWriter, r *http.Request) (domain.TeachingJournalInput, string, bool) {
	var input domain.TeachingJournalInput
	if decodeJSON(w, r, &input) != nil {
		return input, "", false
	}
	schoolID := chi.URLParam(r, "schoolID")
	return input, schoolID, true
}

func (h *TeachingJournalHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrJournalInvalid):
		writeError(w, http.StatusUnprocessableEntity, "periksa isian jurnal (tanggal tidak melebihi hari ini, jam ke-1..20, jumlah JP 1..12, teks tidak terlalu panjang)")
	case errors.Is(err, domain.ErrJournalAssignment):
		writeError(w, http.StatusForbidden, "Anda tidak ditugaskan mengajar pada kelas dan mata pelajaran ini")
	case errors.Is(err, domain.ErrJournalNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, "jurnal hanya dapat diubah oleh pemiliknya")
	default:
		h.logger.ErrorContext(r.Context(), "save teaching journal", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *TeachingJournalHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	input, schoolID, ok := h.decode(w, r)
	if !ok {
		return
	}
	item, err := h.service.Create(r.Context(), claims.UserID, schoolID, input)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"journal": item})
}

func (h *TeachingJournalHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	input, schoolID, ok := h.decode(w, r)
	if !ok {
		return
	}
	item, err := h.service.Update(r.Context(), claims.UserID, schoolID, chi.URLParam(r, "id"), input)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"journal": item})
}

func (h *TeachingJournalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.service.Delete(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "id")); err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
