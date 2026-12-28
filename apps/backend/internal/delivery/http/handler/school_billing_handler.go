package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

// SchoolBillingHandler mengelola endpoint billing sekolah: admin mengelola
// katalog paket, operator sekolah melihat status, memesan, dan checkout mandiri.
type SchoolBillingHandler struct {
	service domain.SchoolBillingService
	logger  *slog.Logger
}

func NewSchoolBillingHandler(service domain.SchoolBillingService, logger *slog.Logger) *SchoolBillingHandler {
	return &SchoolBillingHandler{service: service, logger: logger}
}

func (h *SchoolBillingHandler) AdminPackages(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListAdminPackages(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school packages", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"packages": items})
}

func (h *SchoolBillingHandler) AdminCreatePackage(w http.ResponseWriter, r *http.Request) {
	var input domain.SchoolPackageInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	item, err := h.service.CreatePackage(r.Context(), input)
	h.writePackage(w, r, err, item)
}

func (h *SchoolBillingHandler) AdminUpdatePackage(w http.ResponseWriter, r *http.Request) {
	var input domain.SchoolPackageInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	item, err := h.service.UpdatePackage(r.Context(), chi.URLParam(r, "id"), input)
	h.writePackage(w, r, err, item)
}

func (h *SchoolBillingHandler) writePackage(w http.ResponseWriter, r *http.Request, err error, item *domain.SchoolPackage) {
	switch {
	case errors.Is(err, domain.ErrInvalidSchoolPackage):
		writeError(w, http.StatusUnprocessableEntity, "periksa kembali data paket (nama, harga, masa berlaku, batas)")
	case errors.Is(err, domain.ErrSchoolPackageNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		h.logger.ErrorContext(r.Context(), "save school package", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"package": item})
	}
}

func (h *SchoolBillingHandler) SchoolPackages(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListPackages(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list active school packages", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"packages": items})
}

func (h *SchoolBillingHandler) requireActor(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return "", false
	}
	return claims.UserID, true
}

func (h *SchoolBillingHandler) Status(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	status, err := h.service.Status(r.Context(), userID, chi.URLParam(r, "schoolID"))
	switch {
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, "hanya operator sekolah yang dapat mengelola langganan")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "school billing status", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"status": status})
	}
}

func (h *SchoolBillingHandler) Orders(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	items, err := h.service.ListOrders(r.Context(), userID, chi.URLParam(r, "schoolID"))
	if errors.Is(err, domain.ErrSchoolAccessDenied) {
		writeError(w, http.StatusForbidden, "hanya operator sekolah yang dapat mengelola langganan")
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list school orders", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": items})
}

func (h *SchoolBillingHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	var input struct {
		PackageID string `json:"package_id"`
	}
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	order, err := h.service.Checkout(r.Context(), userID, chi.URLParam(r, "schoolID"), input.PackageID)
	switch {
	case errors.Is(err, domain.ErrSchoolAccessDenied):
		writeError(w, http.StatusForbidden, "hanya operator sekolah yang dapat mengelola langganan")
	case errors.Is(err, domain.ErrSchoolRegistrationPending):
		writeError(w, http.StatusForbidden, "sekolah masih menunggu persetujuan admin")
	case errors.Is(err, domain.ErrSchoolPackageNotFound), errors.Is(err, domain.ErrSchoolPackageInactive), errors.Is(err, domain.ErrInvalidSchoolPackage):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrInvalidPayment):
		writeError(w, http.StatusUnprocessableEntity, "pembayaran sedang tidak tersedia, hubungi administrator")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "school billing checkout", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"order": order})
	}
}
