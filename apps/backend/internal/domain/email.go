package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrEmailSettingsNotFound    = errors.New("email settings not found")
	ErrEmailDisabled            = errors.New("pengiriman email belum aktif")
	ErrEmailDelivery            = errors.New("email gagal dikirim")
	ErrEmailAlreadyVerified     = errors.New("email sudah terverifikasi")
	ErrInvalidVerificationToken = errors.New("tautan verifikasi tidak valid atau sudah kedaluwarsa")
)

// EmailMessage adalah isi email transaksional yang dikirim platform.
type EmailMessage struct {
	To      string
	Subject string
	Text    string
	HTML    string
	// SchoolName dan AccentColor opsional; bila diisi, header email memakai
	// identitas sekolah penerima alih-alih nama platform.
	SchoolName  string
	AccentColor string
}

// Mailer adalah pengirim email transaksional. Available dipakai untuk
// memastikan konfigurasi sudah lengkap sebelum token dibuat, sehingga
// pengguna tidak menerima tautan yang tidak pernah dikirim.
type Mailer interface {
	Available(ctx context.Context) error
	Send(ctx context.Context, message EmailMessage) error
}

// EmailSettingsInput adalah input admin untuk konfigurasi pengirim email.
// Nilai rahasia kosong berarti "pertahankan nilai tersimpan".
type EmailSettingsInput struct {
	Enabled      bool   `json:"enabled"`
	Provider     string `json:"provider"`
	FromEmail    string `json:"from_email"`
	FromName     string `json:"from_name"`
	ResendAPIKey string `json:"resend_api_key"`
	SMTPHost     string `json:"smtp_host"`
	SMTPPort     string `json:"smtp_port"`
	SMTPUsername string `json:"smtp_username"`
	SMTPPassword string `json:"smtp_password"`
}

// EmailSettings adalah tampilan aman konfigurasi email untuk admin; kredensial
// hanya dikembalikan sebagai flag dan nilai tersamar.
type EmailSettings struct {
	Enabled                bool      `json:"enabled"`
	Provider               string    `json:"provider"`
	FromEmail              string    `json:"from_email"`
	FromName               string    `json:"from_name"`
	ResendAPIKeyConfigured bool      `json:"resend_api_key_configured"`
	ResendAPIKeyMasked     string    `json:"resend_api_key_masked,omitempty"`
	SMTPHost               string    `json:"smtp_host"`
	SMTPPort               string    `json:"smtp_port"`
	SMTPUsername           string    `json:"smtp_username"`
	SMTPPasswordConfigured bool      `json:"smtp_password_configured"`
	SMTPPasswordMasked     string    `json:"smtp_password_masked,omitempty"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// EncryptedEmailSettings adalah bentuk penyimpanan (row DB) sebelum kredensial
// didekripsi oleh service.
type EncryptedEmailSettings struct {
	Enabled                bool
	Provider               string
	FromEmail              string
	FromName               string
	ResendAPIKeyCiphertext []byte
	SMTPHost               string
	SMTPPort               string
	SMTPUsername           string
	SMTPPasswordCiphertext []byte
	UpdatedAt              time.Time
}

type EmailSettingsStore interface {
	GetEmailSettings(ctx context.Context) (*EncryptedEmailSettings, error)
	UpsertEmailSettings(ctx context.Context, settings *EncryptedEmailSettings) error
}

type EmailSettingsService interface {
	GetEmailSettings(ctx context.Context) (*EmailSettings, error)
	UpdateEmailSettings(ctx context.Context, input EmailSettingsInput) (*EmailSettings, error)
	SendTestEmail(ctx context.Context, recipient string) error
}

// VerifyEmailRequest membawa token dari tautan verifikasi.
type VerifyEmailRequest struct {
	Token string `json:"token"`
}
