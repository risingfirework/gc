package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
)

const maxRequestBody = 1 << 20
const maxQuestionRequestBody = 16 << 20
const refreshCookieName = "tka_refresh"

type AuthHandler struct {
	auth   domain.AuthService
	logger *slog.Logger
}

func NewAuthHandler(auth domain.AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, logger: logger}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input domain.RegisterRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	response, err := h.auth.Register(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrInvalidReferralCode):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			writeError(w, http.StatusConflict, "email already registered")
		default:
			h.logger.ErrorContext(r.Context(), "register user", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	h.logger.InfoContext(r.Context(), "auth register succeeded", "user_id", response.User.ID, "role", response.User.Role, "remote_addr", r.RemoteAddr)
	writeJSON(w, http.StatusCreated, response)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input domain.LoginRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	response, err := h.auth.Login(r.Context(), input)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			h.logger.WarnContext(r.Context(), "auth login failed", "email", strings.ToLower(strings.TrimSpace(input.Email)), "remote_addr", r.RemoteAddr, "user_agent", r.UserAgent())
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		if errors.Is(err, domain.ErrAccountInExam) {
			writeError(w, http.StatusConflict, "Akun Anda sedang digunakan di perangkat lain dan sedang mengerjakan ujian. Hubungi admin untuk reset perangkat.")
			return
		}
		if errors.Is(err, domain.ErrDeviceConflict) {
			writeError(w, http.StatusConflict, "akun sedang digunakan di perangkat lain. Paksa masuk?")
			return
		}
		h.logger.ErrorContext(r.Context(), "login user", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	h.logger.InfoContext(r.Context(), "auth login succeeded", "user_id", response.User.ID, "role", response.User.Role, "requires_2fa", response.Requires2FA, "remote_addr", r.RemoteAddr)
	writeLoginResponse(w, r, http.StatusOK, response)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input domain.RefreshRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if strings.TrimSpace(input.RefreshToken) == "" {
		if cookie, cookieErr := r.Cookie(refreshCookieName); cookieErr == nil {
			input.RefreshToken = cookie.Value
		}
	}
	response, err := h.auth.Refresh(r.Context(), input.RefreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrSessionInvalid) {
			writeError(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk kembali.")
			return
		}
		h.logger.ErrorContext(r.Context(), "refresh session", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeLoginResponse(w, r, http.StatusOK, response)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var input domain.ForgotPasswordRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	response, err := h.auth.ForgotPassword(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, "alamat email tidak valid")
		case errors.Is(err, domain.ErrPasswordResetDisabled):
			writeError(w, http.StatusServiceUnavailable, "Fitur reset kata sandi lewat email belum aktif. Hubungi pengelola platform.")
		case errors.Is(err, domain.ErrPasswordResetDelivery):
			h.logger.ErrorContext(r.Context(), "forgot password email delivery failed", "error", err)
			writeError(w, http.StatusBadGateway, "Email reset gagal dikirim. Coba lagi beberapa saat lagi atau hubungi pengelola platform.")
		default:
			h.logger.ErrorContext(r.Context(), "forgot password", "error", err)
			writeError(w, http.StatusInternalServerError, "permintaan reset gagal diproses")
		}
		return
	}
	writeJSON(w, http.StatusAccepted, response)
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input domain.ResetPasswordRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := h.auth.ResetPassword(r.Context(), input); err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidResetToken):
			writeError(w, http.StatusUnprocessableEntity, domain.ErrInvalidResetToken.Error())
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, "kata sandi harus terdiri dari 12-72 karakter dan tidak umum")
		default:
			h.logger.ErrorContext(r.Context(), "reset password", "error", err)
			writeError(w, http.StatusInternalServerError, "reset kata sandi gagal diproses")
		}
		return
	}
	h.logger.InfoContext(r.Context(), "auth password reset succeeded", "remote_addr", r.RemoteAddr)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Kata sandi berhasil diperbarui. Silakan masuk kembali."})
}

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var input domain.VerifyEmailRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := h.auth.VerifyEmail(r.Context(), input.Token); err != nil {
		if errors.Is(err, domain.ErrInvalidVerificationToken) {
			writeError(w, http.StatusUnprocessableEntity, domain.ErrInvalidVerificationToken.Error())
			return
		}
		h.logger.ErrorContext(r.Context(), "verify email", "error", err)
		writeError(w, http.StatusInternalServerError, "verifikasi email gagal diproses")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Email berhasil diverifikasi."})
}

func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.auth.ResendVerification(r.Context(), claims); err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyVerified):
			writeError(w, http.StatusConflict, "Email sudah terverifikasi.")
		case errors.Is(err, domain.ErrEmailDisabled):
			writeError(w, http.StatusServiceUnavailable, "Pengiriman email belum aktif. Hubungi pengelola platform.")
		case errors.Is(err, domain.ErrEmailVerification):
			h.logger.ErrorContext(r.Context(), "resend verification email failed", "error", err)
			writeError(w, http.StatusBadGateway, "Email verifikasi gagal dikirim. Coba lagi beberapa saat lagi.")
		default:
			h.logger.ErrorContext(r.Context(), "resend verification email", "error", err)
			writeError(w, http.StatusInternalServerError, "permintaan verifikasi gagal diproses")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Tautan verifikasi telah dikirim ke email Anda."})
}

func (h *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	var input domain.GoogleAuthRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	response, err := h.auth.LoginWithGoogle(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrGoogleAuthUnavailable):
			writeError(w, http.StatusServiceUnavailable, err.Error())
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusUnauthorized, "invalid google credential")
		default:
			h.logger.ErrorContext(r.Context(), "google login", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeLoginResponse(w, r, http.StatusOK, response)
}

func (h *AuthHandler) Verify2FA(w http.ResponseWriter, r *http.Request) {
	var input domain.Verify2FARequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	response, err := h.auth.Verify2FA(r.Context(), input.MFAToken, input.Code, r.Header.Get("X-Device-ID"))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrSessionInvalid):
			writeError(w, http.StatusUnauthorized, "Sesi dua langkah sudah kedaluwarsa. Silakan masuk kembali.")
		case errors.Is(err, domain.Err2FANotEnabled):
			writeError(w, http.StatusConflict, domain.Err2FANotEnabled.Error())
		case errors.Is(err, domain.ErrInvalid2FACode):
			h.logger.WarnContext(r.Context(), "auth 2fa failed", "reason", "invalid_code", "remote_addr", r.RemoteAddr, "user_agent", r.UserAgent())
			writeError(w, http.StatusUnprocessableEntity, domain.ErrInvalid2FACode.Error())
		default:
			h.logger.ErrorContext(r.Context(), "verify 2fa", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	h.logger.InfoContext(r.Context(), "auth 2fa succeeded", "user_id", response.User.ID, "role", response.User.Role, "remote_addr", r.RemoteAddr)
	writeLoginResponse(w, r, http.StatusOK, response)
}

func (h *AuthHandler) TwoFactorSetup(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	response, err := h.auth.Setup2FA(r.Context(), claims)
	if err != nil {
		switch {
		case errors.Is(err, domain.Err2FAUnsupportedRole):
			writeError(w, http.StatusForbidden, domain.Err2FAUnsupportedRole.Error())
		case errors.Is(err, domain.Err2FAAlreadyEnabled):
			writeError(w, http.StatusConflict, domain.Err2FAAlreadyEnabled.Error())
		default:
			h.logger.ErrorContext(r.Context(), "setup 2fa", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	h.logger.InfoContext(r.Context(), "auth 2fa setup started", "user_id", claims.UserID, "role", claims.Role, "remote_addr", r.RemoteAddr)
	writeJSON(w, http.StatusOK, response)
}

func (h *AuthHandler) TwoFactorEnable(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.TwoFactorCodeRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := h.auth.Enable2FA(r.Context(), claims, input.Code, input.Password); err != nil {
		switch {
		case errors.Is(err, domain.Err2FAUnsupportedRole):
			writeError(w, http.StatusForbidden, domain.Err2FAUnsupportedRole.Error())
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusForbidden, "kata sandi akun tidak sesuai")
		case errors.Is(err, domain.Err2FAAlreadyEnabled):
			writeError(w, http.StatusConflict, domain.Err2FAAlreadyEnabled.Error())
		case errors.Is(err, domain.Err2FANotEnabled):
			writeError(w, http.StatusUnprocessableEntity, "Lakukan pemindaian QR terlebih dahulu.")
		case errors.Is(err, domain.ErrInvalid2FACode):
			writeError(w, http.StatusUnprocessableEntity, domain.ErrInvalid2FACode.Error())
		default:
			h.logger.ErrorContext(r.Context(), "enable 2fa", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	h.logger.InfoContext(r.Context(), "auth 2fa enabled", "user_id", claims.UserID, "role", claims.Role, "remote_addr", r.RemoteAddr)
	writeJSON(w, http.StatusOK, map[string]any{"totp_enabled": true})
}

func (h *AuthHandler) TwoFactorDisable(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.TwoFactorCodeRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := h.auth.Disable2FA(r.Context(), claims, input.Code, input.Password); err != nil {
		switch {
		case errors.Is(err, domain.Err2FAUnsupportedRole):
			writeError(w, http.StatusForbidden, domain.Err2FAUnsupportedRole.Error())
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusForbidden, "kata sandi akun tidak sesuai")
		case errors.Is(err, domain.Err2FANotEnabled):
			writeError(w, http.StatusConflict, domain.Err2FANotEnabled.Error())
		case errors.Is(err, domain.ErrInvalid2FACode):
			writeError(w, http.StatusUnprocessableEntity, domain.ErrInvalid2FACode.Error())
		default:
			h.logger.ErrorContext(r.Context(), "disable 2fa", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	h.logger.WarnContext(r.Context(), "auth 2fa disabled", "user_id", claims.UserID, "role", claims.Role, "remote_addr", r.RemoteAddr)
	writeJSON(w, http.StatusOK, map[string]any{"totp_enabled": false})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	if err := h.auth.Logout(r.Context(), claims); err != nil {
		if errors.Is(err, domain.ErrSessionInvalid) {
			writeError(w, http.StatusUnauthorized, "session invalid")
			return
		}
		h.logger.ErrorContext(r.Context(), "logout user", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	clearRefreshCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func writeLoginResponse(w http.ResponseWriter, r *http.Request, status int, response *domain.LoginResponse) {
	if response != nil && response.RefreshToken != "" {
		http.SetCookie(w, &http.Cookie{
			Name: refreshCookieName, Value: response.RefreshToken, Path: "/api/v1/auth",
			MaxAge: int(response.RefreshExpiresIn), HttpOnly: true, Secure: requestIsHTTPS(r),
			SameSite: http.SameSiteStrictMode,
		})
		response.RefreshToken = ""
	}
	writeJSON(w, status, response)
}

func clearRefreshCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: refreshCookieName, Value: "", Path: "/api/v1/auth", MaxAge: -1,
		HttpOnly: true, Secure: requestIsHTTPS(r), SameSite: http.SameSiteStrictMode,
	})
}

func requestIsHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func (h *AuthHandler) CurrentUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "session invalid")
		return
	}
	user, err := h.auth.CurrentUser(r.Context(), claims)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "get current user", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var input domain.UpdateProfileRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	user, err := h.auth.UpdateProfile(r.Context(), claims, input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusBadRequest, "password lama salah")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	limit := int64(maxRequestBody)
	if strings.Contains(r.URL.Path, "/questions") || strings.HasSuffix(r.URL.Path, "/packages/bundle") || strings.HasSuffix(r.URL.Path, "/appeal") || strings.HasSuffix(r.URL.Path, "/cbt-payments") {
		limit = maxQuestionRequestBody
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON object")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"code":    http.StatusText(status),
		"message": message,
		"error":   message,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
