package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type SchoolHandler struct {
	service domain.SchoolService
	logger  *slog.Logger
}

func NewSchoolHandler(service domain.SchoolService, logger *slog.Logger) *SchoolHandler {
	return &SchoolHandler{service: service, logger: logger}
}

// Register menangani pendaftaran sekolah mandiri (self-service, publik).
// Akun kontak dibuat sebagai guru sekaligus operator sekolah berstatus
// "pending"; akses area sekolah baru terbuka setelah owner menyetujui.
func (h *SchoolHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input domain.SchoolRegistrationRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.service.RegisterSchool(r.Context(), input)
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolRequest), errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusUnprocessableEntity, "periksa kembali isian formulir")
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		writeError(w, http.StatusConflict, "email sudah terdaftar, gunakan email lain atau masuk lalu hubungi kami")
	case errors.Is(err, domain.ErrSchoolExists):
		writeError(w, http.StatusConflict, "NPSN sudah terdaftar")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "register school", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"registration": result})
	}
}

func (h *SchoolHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSchoolRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.Create(r.Context(), claims.UserID, input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "create school", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"school": result})
}

func (h *SchoolHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.List(r.Context(), claims.UserID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list schools", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"schools": result})
}

func (h *SchoolHandler) OnboardingStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.OnboardingStatus(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if err != nil {
		h.writeSchoolError(w, r, "school onboarding status", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"onboarding": result})
}

func (h *SchoolHandler) PublicBranding(w http.ResponseWriter, r *http.Request) {
	hostname := r.URL.Query().Get("host")
	if hostname == "" {
		hostname = r.Host
	}
	branding, err := h.service.Branding(r.Context(), hostname, r.URL.Query().Get("slug"), r.URL.Query().Get("school_id"))
	if err != nil {
		h.logger.ErrorContext(r.Context(), "resolve school branding", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if branding == nil {
		writeError(w, http.StatusNotFound, "sekolah tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"branding": branding})
}

func (h *SchoolHandler) ListDomains(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListDomains(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"))
	if err != nil {
		h.writeSchoolError(w, r, "list school domains", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"domains": result})
}

func (h *SchoolHandler) AddDomain(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input struct {
		Domain string `json:"domain"`
	}
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.service.AddDomain(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input.Domain)
	if err != nil {
		h.writeSchoolError(w, r, "add school domain", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"domain": result})
}

func (h *SchoolHandler) RemoveDomain(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.service.RemoveDomain(r.Context(), claims.UserID, chi.URLParam(r, "domainID"))
	if err != nil {
		h.writeSchoolError(w, r, "remove school domain", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *SchoolHandler) writeSchoolError(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolRequest):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrInvalidSchoolSlug):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrInvalidSchoolDomain):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrSchoolDomainPlanRequired):
		writeError(w, http.StatusPaymentRequired, err.Error())
	case errors.Is(err, domain.ErrSchoolDomainNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		h.logger.ErrorContext(r.Context(), action, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *SchoolHandler) UpdateBranding(w http.ResponseWriter, r *http.Request) {
	var input domain.UpdateSchoolBrandingRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.UpdateBranding(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "update school branding", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"school": result})
}

func (h *SchoolHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	var input domain.AddSchoolMemberRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.AddMember(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolMemberExists) || errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolExists) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "add school member", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"membership": result})
}

func (h *SchoolHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSubscriptions(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school subscriptions", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subscriptions": result})
}

func (h *SchoolHandler) ListRegistrations(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListRegistrations(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school registrations", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"registrations": result})
}

func (h *SchoolHandler) SetSubscription(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.SchoolSubscriptionInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	err := h.service.SetSubscription(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	if errors.Is(err, domain.ErrInvalidSchoolSubscription) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "set school subscription", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *SchoolHandler) SetSchoolStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	err := h.service.SetSchoolStatus(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input.Status)
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolStatus):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrSchoolNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "set school status", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *SchoolHandler) SetQuestionBankMode(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input struct {
		TenantOnly *bool `json:"tenant_only"`
	}
	if decodeJSON(w, r, &input) != nil || input.TenantOnly == nil {
		writeError(w, http.StatusBadRequest, "tenant_only wajib diisi")
		return
	}
	err := h.service.SetQuestionBankMode(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), *input.TenantOnly)
	if err != nil {
		h.writeSchoolError(w, r, "set school question bank mode", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *SchoolHandler) SetSchoolBrandingLock(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input struct {
		Locked *bool `json:"locked"`
	}
	if decodeJSON(w, r, &input) != nil || input.Locked == nil {
		writeError(w, http.StatusBadRequest, "locked wajib diisi")
		return
	}
	err := h.service.SetSchoolBrandingLock(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), *input.Locked)
	switch {
	case errors.Is(err, domain.ErrSchoolNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidSchoolRequest):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "set school branding lock", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *SchoolHandler) ListSubscriptionEvents(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSubscriptionEvents(r.Context(), chi.URLParam(r, "schoolID"))
	if err != nil {
		h.writeSchoolError(w, r, "list subscription events", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": result})
}

func (h *SchoolHandler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListInvoices(r.Context(), r.URL.Query().Get("school_id"))
	if errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school invoices", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invoices": result})
}

func (h *SchoolHandler) IssueInvoice(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.IssueSchoolInvoiceInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.service.IssueInvoice(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolInvoice), errors.Is(err, domain.ErrInvalidSchoolSubscription):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrSchoolNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrSchoolInvoiceConflict):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "issue school invoice", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"invoice": result})
	}
}

func (h *SchoolHandler) ReconcileInvoice(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.ReconcileSchoolInvoiceInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	result, err := h.service.ReconcileInvoice(r.Context(), claims.UserID, chi.URLParam(r, "invoiceID"), input)
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolInvoice):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrSchoolInvoiceNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrSchoolInvoiceConflict):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "reconcile school invoice", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"invoice": result})
	}
}

func (h *SchoolHandler) InvoicePDF(w http.ResponseWriter, r *http.Request) {
	pdf, invoiceNumber, err := h.service.InvoicePDF(r.Context(), chi.URLParam(r, "invoiceID"))
	if errors.Is(err, domain.ErrSchoolInvoiceNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "render school invoice pdf", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+invoiceNumber+".pdf\"")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pdf)
}

func (h *SchoolHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	includeSuspended := r.URL.Query().Get("include_suspended")
	if includeSuspended != "" && includeSuspended != "true" && includeSuspended != "false" {
		writeError(w, http.StatusBadRequest, "invalid include_suspended")
		return
	}
	result, err := h.service.ListMembers(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), includeSuspended == "true")
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school members", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": result})
}

func (h *SchoolHandler) SetMemberStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	err := h.service.SetMemberStatus(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), chi.URLParam(r, "membershipID"), input.Status)
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolRequest):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrSchoolMembershipNotFound), errors.Is(err, domain.ErrSchoolNotFound):
		writeError(w, http.StatusNotFound, "keanggotaan sekolah tidak ditemukan")
	case errors.Is(err, domain.ErrSchoolCapacityExceeded):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "set school member status", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *SchoolHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	result, err := h.service.ListAuditLogs(r.Context(), claims.UserID, chi.URLParam(r, "schoolID"), 100)
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInvalidSchoolRequest) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school audit logs", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": result})
}
