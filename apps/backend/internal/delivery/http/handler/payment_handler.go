package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

type PaymentHandler struct {
	service       domain.PaymentService
	logger        *slog.Logger
	cbtAccess     domain.CBTAccessService
	schoolBilling domain.SchoolBillingService
}

func (h *PaymentHandler) ConfigureCBTAccess(service domain.CBTAccessService) { h.cbtAccess = service }

func (h *PaymentHandler) ConfigureSchoolBilling(service domain.SchoolBillingService) {
	h.schoolBilling = service
}

func NewPaymentHandler(service domain.PaymentService, logger *slog.Logger) *PaymentHandler {
	return &PaymentHandler{service: service, logger: logger}
}

func (h *PaymentHandler) ListPackages(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	viewerID := ""
	if claims, ok := middleware.ClaimsFromContext(r.Context()); ok {
		viewerID = claims.UserID
	}
	items, err := h.service.ListPackages(r.Context(), viewerID, page, perPage)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list packages", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "page": max(page, 1), "per_page": normalizedPerPage(perPage)})
}

func (h *PaymentHandler) TrackPackageView(w http.ResponseWriter, r *http.Request) {
	var input domain.PackageViewRequest
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	count, err := h.service.TrackPackageView(r.Context(), chi.URLParam(r, "id"), input.VisitorKey)
	if err != nil {
		if errors.Is(err, domain.ErrPackageNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
		} else {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"view_count": count})
}

func (h *PaymentHandler) ListMyPackages(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	items, err := h.service.ListMyPackages(r.Context(), claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNoPurchasedPackage):
			writeJSON(w, http.StatusOK, map[string]any{"data": []domain.OwnedPackage{}})
		case errors.Is(err, domain.ErrInvalidPayment):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			h.logger.ErrorContext(r.Context(), "list my packages", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if items == nil {
		items = []domain.OwnedPackage{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *PaymentHandler) PricingPolicy(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	policy, err := h.service.GetPricingPolicy(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPayment) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		h.logger.ErrorContext(r.Context(), "get pricing policy", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policy": policy})
}

func (h *PaymentHandler) ClaimFreePackage(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	packageID, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || packageID == "" {
		writeError(w, http.StatusBadRequest, "invalid package id")
		return
	}
	item, err := h.service.ClaimFreePackage(r.Context(), claims.UserID, packageID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPackageNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrNotFreePackage):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrPackageAlreadyOwned):
			writeError(w, http.StatusConflict, "Paket ini sudah kamu miliki dan tidak dapat dipesan kembali.")
		case errors.Is(err, domain.ErrInvalidPayment):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			h.logger.ErrorContext(r.Context(), "claim free package", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"package": item})
}

func (h *PaymentHandler) MyTransactions(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	items, err := h.service.ListMyTransactions(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPayment) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		h.logger.ErrorContext(r.Context(), "list my transactions", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if items == nil {
		items = []domain.MyTransaction{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *PaymentHandler) PendingTransactions(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	items, err := h.service.ListPendingTransactions(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPayment) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		h.logger.ErrorContext(r.Context(), "list pending transactions", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if items == nil {
		items = []domain.PendingTransaction{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *PaymentHandler) InvoicePDF(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	pdf, invoiceNumber, err := h.service.GenerateInvoicePDF(r.Context(), chi.URLParam(r, "id"), claims.UserID, isStaffRole(claims.Role))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTransactionNotFound):
			writeError(w, http.StatusNotFound, "transaksi tidak ditemukan")
		default:
			h.logger.ErrorContext(r.Context(), "generate invoice pdf", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+invoiceNumber+".pdf\"")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdf)
}

func isStaffRole(role string) bool {
	return role == domain.RoleOwner || role == domain.RoleAdmin || role == domain.RoleFinance
}

func (h *PaymentHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	var input domain.CheckoutRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	response, err := h.service.Checkout(r.Context(), claims.UserID, r.Header.Get("Idempotency-Key"), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPackageNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrPackageAlreadyOwned):
			writeError(w, http.StatusConflict, "Paket ini sudah kamu miliki dan tidak dapat dipesan kembali.")
		case errors.Is(err, domain.ErrPendingPaymentExists), errors.Is(err, domain.ErrPaymentInitializing):
			writeError(w, http.StatusConflict, "Masih ada pembayaran yang belum selesai untuk paket ini. Lanjutkan pembayaran yang tertunda.")
		case errors.Is(err, domain.ErrNotFreePackage):
			writeError(w, http.StatusUnprocessableEntity, "Paket ini gratis, silakan gunakan tombol \"Ambil Gratis\".")
		case errors.Is(err, domain.ErrInvalidPayment):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrInvalidReferralCode):
			writeError(w, http.StatusUnprocessableEntity, "Kode rujukan tidak dikenal atau tidak berlaku.")
		default:
			h.logger.ErrorContext(r.Context(), "checkout package", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, response)
}

func (h *PaymentHandler) PaymentSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetPaymentSettings(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "get payment settings", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *PaymentHandler) UpdatePaymentSettings(w http.ResponseWriter, r *http.Request) {
	var input domain.PaymentSettingsInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	settings, err := h.service.UpdatePaymentSettings(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidPayment):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			// Pesan validasi (mis. URL tidak valid, webhook token terlalu
			// pendek) sudah berbahasa Indonesia; kesalahan tak terduga juga
			// ditampilkan agar admin bisa memperbaiki input.
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *PaymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	auth := domain.WebhookAuth{
		Token:     r.Header.Get("X-Callback-Token"),
		Timestamp: r.Header.Get("X-Payment-Timestamp"),
		Signature: r.Header.Get("X-Payment-Signature"),
	}
	// Pembayaran akses CBT menggunakan gateway yang sama tetapi tidak berada di
	// tabel transaksi paket siswa. Verifikasi callback tetap dilakukan oleh
	// PaymentService sebelum status entitlement diubah.
	// Pembayaran akses CBT & langganan sekolah memakai gateway yang sama tetapi
	// tidak berada di tabel transaksi paket siswa. Verifikasi callback tetap
	// dilakukan oleh PaymentService sebelum status entitlement diubah.
	if h.cbtAccess != nil || h.schoolBilling != nil {
		event, parseErr := h.service.ParseWebhook(r.Context(), rawBody, auth)
		if parseErr == nil && h.cbtAccess != nil && strings.HasPrefix(event.InvoiceNumber, "CBT-") {
			processed, err := h.cbtAccess.HandleGatewayPayment(r.Context(), *event)
			if err == nil {
				writeJSON(w, http.StatusOK, map[string]bool{"received": true, "processed": processed})
				return
			}
			if errors.Is(err, domain.ErrCBTPaymentNotFound) {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if parseErr == nil && h.schoolBilling != nil && strings.HasPrefix(event.InvoiceNumber, "SCH-") {
			processed, err := h.schoolBilling.HandleGatewayPayment(r.Context(), *event)
			if err == nil {
				writeJSON(w, http.StatusOK, map[string]bool{"received": true, "processed": processed})
				return
			}
			if errors.Is(err, domain.ErrSchoolOrderNotFound) {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if parseErr != nil {
			if errors.Is(parseErr, domain.ErrInvalidWebhookSignature) {
				writeError(w, http.StatusUnauthorized, parseErr.Error())
			} else {
				writeError(w, http.StatusBadRequest, parseErr.Error())
			}
			return
		}
	}
	processed, err := h.service.HandleWebhook(r.Context(), rawBody, auth)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidWebhookSignature):
			writeError(w, http.StatusUnauthorized, err.Error())
		case errors.Is(err, domain.ErrInvalidPayment), errors.Is(err, domain.ErrInvalidPaymentTransition), errors.Is(err, domain.ErrPaymentExpired):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrTransactionNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.ErrorContext(r.Context(), "payment webhook", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"received": true, "processed": processed})
}

func normalizedPerPage(value int) int {
	if value < 1 {
		return 20
	}
	if value > 100 {
		return 100
	}
	return value
}
