package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type EReportCommonHandler struct {
	service domain.ReportCommonService
	logger  *slog.Logger
}

func (h *EReportCommonHandler) AttendanceList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	item, err := h.service.GetAttendance(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrInvalidAttendance) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrCommonReportAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "get report attendance", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attendance": item})
}

func (h *EReportCommonHandler) ExtracurricularList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.ListExtracurriculars(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrInvalidExtracurricular) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrCommonReportAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report extracurriculars", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"extracurriculars": items})
}

func (h *EReportCommonHandler) NoteList(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.service.ListNotes(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID"))
	if errors.Is(err, domain.ErrInvalidReportNote) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrCommonReportAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list report notes", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": items})
}

func NewEReportCommonHandler(service domain.ReportCommonService, logger *slog.Logger) *EReportCommonHandler {
	return &EReportCommonHandler{service: service, logger: logger}
}

func (h *EReportCommonHandler) save(w http.ResponseWriter, r *http.Request, kind string) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	schoolID, cardID := chi.URLParam(r, "schoolID"), chi.URLParam(r, "reportCardID")
	var result any
	var err error
	switch kind {
	case "attendance":
		var input domain.UpsertAttendanceRequest
		if decodeJSON(w, r, &input) != nil {
			writeError(w, 400, "invalid JSON request")
			return
		}
		result, err = h.service.UpsertAttendance(r.Context(), claims.UserID, schoolID, cardID, input)
	case "extracurricular":
		var input domain.UpsertExtracurricularRequest
		if decodeJSON(w, r, &input) != nil {
			writeError(w, 400, "invalid JSON request")
			return
		}
		result, err = h.service.UpsertExtracurricular(r.Context(), claims.UserID, schoolID, cardID, input)
	case "note":
		var input domain.UpsertReportNoteRequest
		if decodeJSON(w, r, &input) != nil {
			writeError(w, 400, "invalid JSON request")
			return
		}
		result, err = h.service.UpsertNote(r.Context(), claims.UserID, schoolID, cardID, input)
	}
	if errors.Is(err, domain.ErrInvalidAttendance) || errors.Is(err, domain.ErrInvalidExtracurricular) || errors.Is(err, domain.ErrInvalidReportNote) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrCommonReportAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "save report component", "kind", kind, "error", err)
		writeError(w, 500, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

func (h *EReportCommonHandler) Attendance(w http.ResponseWriter, r *http.Request) {
	h.save(w, r, "attendance")
}
func (h *EReportCommonHandler) Extracurricular(w http.ResponseWriter, r *http.Request) {
	h.save(w, r, "extracurricular")
}
func (h *EReportCommonHandler) Note(w http.ResponseWriter, r *http.Request) { h.save(w, r, "note") }
