package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

const cbtTokenHeader = "X-CBT-Token"

// cbtTokenFromRequest membaca header lebih dulu agar token tidak muncul di
// query string/access log. Query lama tetap diterima untuk kompatibilitas
// dengan tab yang masih memakai bundle web versi sebelumnya.
func cbtTokenFromRequest(r *http.Request, queryKey string) string {
	if token := strings.TrimSpace(r.Header.Get(cbtTokenHeader)); token != "" {
		return token
	}
	return r.URL.Query().Get(queryKey)
}

type CBTHandler struct {
	cbt    domain.CBTService
	logger *slog.Logger
}

func NewCBTHandler(cbt domain.CBTService, logger *slog.Logger) *CBTHandler {
	return &CBTHandler{cbt: cbt, logger: logger}
}

func (h *CBTHandler) LookupCBT(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	packages, err := h.cbt.LookupCBT(r.Context(), claims.UserID, cbtTokenFromRequest(r, "token"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": packages})
}

func (h *CBTHandler) StartExam(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	var schoolContext []string
	if r.URL.Query().Has("school_id") {
		schoolContext = []string{r.URL.Query().Get("school_id")}
	}
	response, err := h.cbt.StartExam(r.Context(), claims.UserID, chi.URLParam(r, "id"), cbtTokenFromRequest(r, "cbt_token"), r.Header.Get("X-Device-ID"), schoolContext...)
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) ListPackageExams(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	exams, err := h.cbt.ListPackageExams(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": exams})
}

func (h *CBTHandler) SyncAnswer(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	var input domain.SyncAnswerRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	response, err := h.cbt.SyncAnswer(r.Context(), claims.UserID, input)
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) SubmitExam(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	if r.ContentLength != 0 {
		var input domain.SubmitExamRequest
		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON request")
			return
		}
	}
	response, err := h.cbt.SubmitExam(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) ReportViolation(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	var input domain.ReportViolationRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	response, err := h.cbt.ReportViolation(r.Context(), claims.UserID, input.UserExamID, input.Event)
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) GetScreenLock(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	response, err := h.cbt.GetScreenLock(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) GetTimer(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	response, err := h.cbt.GetTimerStatus(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		h.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *CBTHandler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrExamNotFound), errors.Is(err, domain.ErrUserExamNotFound), errors.Is(err, domain.ErrQuestionNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrExamForbidden), errors.Is(err, domain.ErrExamNotOpen), errors.Is(err, domain.ErrExamClosed), errors.Is(err, domain.ErrCBTTokenRequired), errors.Is(err, domain.ErrCBTTokenInvalid):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrInvalidAnswer), errors.Is(err, domain.ErrCBTSchoolInvalid):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrExamExpired), errors.Is(err, domain.ErrExamAlreadySubmitted), errors.Is(err, domain.ErrExamSubmissionInProgress), errors.Is(err, domain.ErrExamStillRunning), errors.Is(err, domain.ErrExamPaused), errors.Is(err, domain.ErrExamDeviceMismatch), errors.Is(err, domain.ErrCBTSchoolMismatch):
		writeError(w, http.StatusConflict, err.Error())
	default:
		h.logger.ErrorContext(r.Context(), "CBT request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
