package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"tka/apps/backend/internal/domain"
)

type EmailSettingsHandler struct {
	service domain.EmailSettingsService
	logger  *slog.Logger
}

func NewEmailSettingsHandler(service domain.EmailSettingsService, logger *slog.Logger) *EmailSettingsHandler {
	return &EmailSettingsHandler{service: service, logger: logger}
}

func (h *EmailSettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetEmailSettings(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "get email settings", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *EmailSettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	var input domain.EmailSettingsInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	settings, err := h.service.UpdateEmailSettings(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrEmailDisabled):
			writeError(w, http.StatusServiceUnavailable, "Konfigurasi email belum lengkap.")
		default:
			h.logger.ErrorContext(r.Context(), "update email settings", "error", err)
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *EmailSettingsHandler) SendTest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := h.service.SendTestEmail(r.Context(), input.Email); err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrEmailDisabled):
			writeError(w, http.StatusServiceUnavailable, "Pengiriman email belum aktif atau konfigurasi belum lengkap.")
		case errors.Is(err, domain.ErrEmailDelivery):
			h.logger.ErrorContext(r.Context(), "send test email failed", "error", err)
			writeError(w, http.StatusBadGateway, "Email uji gagal dikirim. Periksa kembali kredensial dan alamat pengirim.")
		default:
			h.logger.ErrorContext(r.Context(), "send test email", "error", err)
			writeError(w, http.StatusInternalServerError, "email uji gagal dikirim")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Email uji berhasil dikirim."})
}
