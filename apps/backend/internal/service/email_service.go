package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	netmail "net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/security"
)

const (
	defaultResendBaseURL = "https://api.resend.com"
	smtpSendTimeout      = 20 * time.Second
	emailSendTimeout     = 20 * time.Second
	maxEmailResponseBody = 4 << 10
)

// EmailEnvSettings adalah fallback dari environment ketika admin belum pernah
// menyimpan konfigurasi email melalui panel.
type EmailEnvSettings struct {
	Enabled      bool
	Provider     string
	FromEmail    string
	FromName     string
	ResendAPIKey string
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
}

// EmailService menyediakan pengaturan email untuk admin sekaligus menjadi
// pengirim email transaksional (verifikasi akun dan reset kata sandi).
type EmailService struct {
	store         domain.EmailSettingsStore
	cipher        *security.PaymentCipher
	env           EmailEnvSettings
	logger        *slog.Logger
	httpClient    *http.Client
	resendBaseURL string
	now           func() time.Time
	settings      siteSettingsProvider
}

// siteSettingsProvider memberi nama platform untuk template email bermerek.
type siteSettingsProvider interface {
	GetSiteSettings(ctx context.Context) (*domain.SiteSettings, error)
}

func (s *EmailService) ConfigureSiteSettings(provider siteSettingsProvider) {
	s.settings = provider
}

func NewEmailService(store domain.EmailSettingsStore, cipher *security.PaymentCipher, env EmailEnvSettings, logger ...*slog.Logger) *EmailService {
	service := &EmailService{
		store:         store,
		cipher:        cipher,
		env:           env,
		httpClient:    &http.Client{Timeout: emailSendTimeout},
		resendBaseURL: defaultResendBaseURL,
		now:           time.Now,
	}
	if len(logger) > 0 {
		service.logger = logger[0]
	}
	return service
}

type emailRuntimeConfig struct {
	enabled      bool
	provider     string
	fromEmail    string
	fromName     string
	resendAPIKey string
	smtpHost     string
	smtpPort     string
	smtpUsername string
	smtpPassword string
	updatedAt    time.Time
}

func normalizeEmailProvider(value string) string {
	provider := strings.ToLower(strings.TrimSpace(value))
	switch provider {
	case "smtp", "resend":
		return provider
	default:
		return "resend"
	}
}

func normalizeSMTPPort(value string) string {
	port := strings.TrimSpace(value)
	if port == "" {
		return "587"
	}
	return port
}

func (s *EmailService) effectiveConfig(ctx context.Context) (*emailRuntimeConfig, error) {
	if s.store == nil {
		return nil, domain.ErrEmailDisabled
	}
	stored, err := s.store.GetEmailSettings(ctx)
	switch {
	case err == nil:
		if emailStoredConfigured(stored) {
			return s.configFromStored(stored)
		}
	case errors.Is(err, domain.ErrEmailSettingsNotFound):
		// Instalasi lama belum punya baris; pakai environment.
	default:
		return nil, err
	}
	if !s.env.Enabled {
		return &emailRuntimeConfig{provider: normalizeEmailProvider(s.env.Provider), smtpPort: normalizeSMTPPort(s.env.SMTPPort)}, nil
	}
	return &emailRuntimeConfig{
		enabled:      true,
		provider:     normalizeEmailProvider(s.env.Provider),
		fromEmail:    strings.TrimSpace(s.env.FromEmail),
		fromName:     strings.TrimSpace(s.env.FromName),
		resendAPIKey: strings.TrimSpace(s.env.ResendAPIKey),
		smtpHost:     strings.TrimSpace(s.env.SMTPHost),
		smtpPort:     normalizeSMTPPort(s.env.SMTPPort),
		smtpUsername: strings.TrimSpace(s.env.SMTPUsername),
		smtpPassword: s.env.SMTPPassword,
	}, nil
}

func emailStoredConfigured(settings *domain.EncryptedEmailSettings) bool {
	return settings != nil && (strings.TrimSpace(settings.FromEmail) != "" ||
		strings.TrimSpace(settings.SMTPHost) != "" ||
		strings.TrimSpace(settings.SMTPUsername) != "" ||
		len(settings.ResendAPIKeyCiphertext) > 0 ||
		len(settings.SMTPPasswordCiphertext) > 0)
}

func (s *EmailService) configFromStored(settings *domain.EncryptedEmailSettings) (*emailRuntimeConfig, error) {
	resendKey, err := s.decrypt(settings.ResendAPIKeyCiphertext)
	if err != nil {
		return nil, fmt.Errorf("dekripsi API key Resend: %w", err)
	}
	smtpPassword, err := s.decrypt(settings.SMTPPasswordCiphertext)
	if err != nil {
		return nil, fmt.Errorf("dekripsi kata sandi SMTP: %w", err)
	}
	return &emailRuntimeConfig{
		enabled:      settings.Enabled,
		provider:     normalizeEmailProvider(settings.Provider),
		fromEmail:    strings.TrimSpace(settings.FromEmail),
		fromName:     strings.TrimSpace(settings.FromName),
		resendAPIKey: resendKey,
		smtpHost:     strings.TrimSpace(settings.SMTPHost),
		smtpPort:     normalizeSMTPPort(settings.SMTPPort),
		smtpUsername: strings.TrimSpace(settings.SMTPUsername),
		smtpPassword: smtpPassword,
		updatedAt:    settings.UpdatedAt,
	}, nil
}

func (s *EmailService) decrypt(ciphertext []byte) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}
	if s.cipher == nil {
		return "", errors.New("cipher email belum dikonfigurasi")
	}
	plain, err := s.cipher.Decrypt(ciphertext)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *EmailService) GetEmailSettings(ctx context.Context) (*domain.EmailSettings, error) {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.EmailSettings{
		Enabled:                cfg.enabled,
		Provider:               cfg.provider,
		FromEmail:              cfg.fromEmail,
		FromName:               cfg.fromName,
		ResendAPIKeyConfigured: cfg.resendAPIKey != "",
		ResendAPIKeyMasked:     maskedSecret(cfg.resendAPIKey),
		SMTPHost:               cfg.smtpHost,
		SMTPPort:               cfg.smtpPort,
		SMTPUsername:           cfg.smtpUsername,
		SMTPPasswordConfigured: cfg.smtpPassword != "",
		SMTPPasswordMasked:     maskedSecret(cfg.smtpPassword),
		UpdatedAt:              cfg.updatedAt,
	}, nil
}

func (s *EmailService) UpdateEmailSettings(ctx context.Context, input domain.EmailSettingsInput) (*domain.EmailSettings, error) {
	if s.store == nil || s.cipher == nil {
		return nil, domain.ErrEmailDisabled
	}
	stored := &domain.EncryptedEmailSettings{}
	current, err := s.store.GetEmailSettings(ctx)
	switch {
	case err == nil:
		stored = current
	case errors.Is(err, domain.ErrEmailSettingsNotFound):
		// Mulai dari kosong.
	default:
		return nil, err
	}

	provider := normalizeEmailProvider(firstNonEmpty(input.Provider, stored.Provider, s.env.Provider))
	sameProvider := normalizeEmailProvider(stored.Provider) == provider
	envMatches := normalizeEmailProvider(s.env.Provider) == provider

	fromEmail := strings.TrimSpace(input.FromEmail)
	if fromEmail == "" && sameProvider {
		fromEmail = strings.TrimSpace(stored.FromEmail)
	}
	if fromEmail == "" && envMatches {
		fromEmail = strings.TrimSpace(s.env.FromEmail)
	}
	fromName := strings.TrimSpace(input.FromName)
	if fromName == "" && sameProvider {
		fromName = strings.TrimSpace(stored.FromName)
	}
	if fromName == "" && envMatches {
		fromName = strings.TrimSpace(s.env.FromName)
	}

	resendKey := strings.TrimSpace(input.ResendAPIKey)
	if resendKey == "" {
		resendKey, err = s.decrypt(stored.ResendAPIKeyCiphertext)
		if err != nil {
			return nil, fmt.Errorf("dekripsi API key Resend: %w", err)
		}
	}
	if resendKey == "" && envMatches {
		resendKey = strings.TrimSpace(s.env.ResendAPIKey)
	}

	smtpHost := strings.TrimSpace(input.SMTPHost)
	if smtpHost == "" && sameProvider {
		smtpHost = strings.TrimSpace(stored.SMTPHost)
	}
	if smtpHost == "" && envMatches {
		smtpHost = strings.TrimSpace(s.env.SMTPHost)
	}
	smtpPort := normalizeSMTPPort(firstNonEmpty(input.SMTPPort, stored.SMTPPort, s.env.SMTPPort))
	smtpUsername := strings.TrimSpace(input.SMTPUsername)
	if smtpUsername == "" && sameProvider {
		smtpUsername = strings.TrimSpace(stored.SMTPUsername)
	}
	if smtpUsername == "" && envMatches {
		smtpUsername = strings.TrimSpace(s.env.SMTPUsername)
	}
	smtpPassword := input.SMTPPassword
	if smtpPassword == "" {
		smtpPassword, err = s.decrypt(stored.SMTPPasswordCiphertext)
		if err != nil {
			return nil, fmt.Errorf("dekripsi kata sandi SMTP: %w", err)
		}
	}
	if smtpPassword == "" && envMatches {
		smtpPassword = s.env.SMTPPassword
	}

	if len(fromEmail) > 320 || len(fromName) > 120 || len(resendKey) > 512 || len(smtpHost) > 255 || len(smtpUsername) > 320 || len(smtpPassword) > 512 {
		return nil, fmt.Errorf("%w: nilai konfigurasi email terlalu panjang", domain.ErrInvalidInput)
	}
	if fromEmail != "" {
		if err := validateEmailAddress(fromEmail); err != nil {
			return nil, fmt.Errorf("email pengirim tidak valid: %w", err)
		}
	}
	if port, err := strconv.Atoi(smtpPort); err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("port SMTP tidak valid")
	}
	if input.Enabled {
		if fromEmail == "" {
			return nil, fmt.Errorf("email pengirim wajib diisi sebelum mengaktifkan email")
		}
		switch provider {
		case "resend":
			if resendKey == "" {
				return nil, fmt.Errorf("API key Resend wajib diisi")
			}
		case "smtp":
			if smtpHost == "" {
				return nil, fmt.Errorf("host SMTP wajib diisi")
			}
		}
	}

	resendCiphertext, err := s.cipher.Encrypt([]byte(resendKey))
	if err != nil {
		return nil, fmt.Errorf("enkripsi API key Resend: %w", err)
	}
	smtpCiphertext, err := s.cipher.Encrypt([]byte(smtpPassword))
	if err != nil {
		return nil, fmt.Errorf("enkripsi kata sandi SMTP: %w", err)
	}
	persisted := &domain.EncryptedEmailSettings{
		Enabled:                input.Enabled,
		Provider:               provider,
		FromEmail:              fromEmail,
		FromName:               fromName,
		ResendAPIKeyCiphertext: resendCiphertext,
		SMTPHost:               smtpHost,
		SMTPPort:               smtpPort,
		SMTPUsername:           smtpUsername,
		SMTPPasswordCiphertext: smtpCiphertext,
	}
	if err := s.store.UpsertEmailSettings(ctx, persisted); err != nil {
		return nil, err
	}
	if s.logger != nil {
		s.logger.InfoContext(ctx, "email settings updated", "provider", provider, "enabled", input.Enabled, "from_email", fromEmail)
	}
	return s.GetEmailSettings(ctx)
}

func (s *EmailService) SendTestEmail(ctx context.Context, recipient string) error {
	recipient = strings.TrimSpace(recipient)
	if err := validateEmailAddress(recipient); err != nil {
		return fmt.Errorf("%w: alamat email tidak valid", domain.ErrInvalidInput)
	}
	return s.Send(ctx, domain.EmailMessage{
		To:      recipient,
		Subject: "Uji pengiriman email SIAP TKA",
		Text: strings.Join([]string{
			"Halo,",
			"",
			"Email ini dikirim untuk menguji konfigurasi pengiriman email platform SIAP TKA.",
			"Jika Anda menerima email ini, pengaturan email sudah berfungsi.",
			"",
			"Salam,",
			"Tim SIAP TKA",
		}, "\r\n") + "\r\n",
	})
}

func (s *EmailService) Available(ctx context.Context) error {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return err
	}
	return emailConfigAvailability(cfg)
}

func (s *EmailService) Send(ctx context.Context, message domain.EmailMessage) error {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return err
	}
	if err := emailConfigAvailability(cfg); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateEmailAddress(message.To); err != nil {
		return fmt.Errorf("%w: alamat penerima tidak valid", domain.ErrEmailDelivery)
	}
	if strings.TrimSpace(message.Subject) == "" {
		return fmt.Errorf("%w: subjek email kosong", domain.ErrEmailDelivery)
	}
	if message.HTML == "" {
		branding := s.branding(ctx)
		branding.SchoolName = message.SchoolName
		branding.AccentColor = message.AccentColor
		message.HTML = renderBrandedEmailHTML(branding, message.Subject, message.Text)
	}
	switch cfg.provider {
	case "smtp":
		return s.sendSMTP(ctx, cfg, message)
	default:
		return s.sendResend(ctx, cfg, message)
	}
}

// branding membaca identitas platform untuk header email bermerek. Kegagalan
// baca tidak memblokir pengiriman; template memakai nama default.
func (s *EmailService) branding(ctx context.Context) EmailBranding {
	if s.settings == nil {
		return EmailBranding{}
	}
	settings, err := s.settings.GetSiteSettings(ctx)
	if err != nil || settings == nil {
		return EmailBranding{}
	}
	return EmailBranding{PlatformName: settings.PlatformName}
}

func emailConfigAvailability(cfg *emailRuntimeConfig) error {
	if cfg == nil || !cfg.enabled || strings.TrimSpace(cfg.fromEmail) == "" {
		return domain.ErrEmailDisabled
	}
	switch normalizeEmailProvider(cfg.provider) {
	case "smtp":
		if strings.TrimSpace(cfg.smtpHost) == "" {
			return domain.ErrEmailDisabled
		}
	default:
		if strings.TrimSpace(cfg.resendAPIKey) == "" {
			return domain.ErrEmailDisabled
		}
	}
	return nil
}

func (s *EmailService) sendResend(ctx context.Context, cfg *emailRuntimeConfig, message domain.EmailMessage) error {
	payload := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
		HTML    string   `json:"html,omitempty"`
	}{
		From:    formatEmailFrom(cfg.fromName, cfg.fromEmail),
		To:      []string{strings.TrimSpace(message.To)},
		Subject: message.Subject,
		Text:    message.Text,
		HTML:    message.HTML,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("%w: susun payload Resend: %v", domain.ErrEmailDelivery, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.resendBaseURL, "/")+"/emails", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: buat permintaan Resend: %v", domain.ErrEmailDelivery, err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.resendAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: hubungi Resend: %v", domain.ErrEmailDelivery, err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxEmailResponseBody))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := strings.TrimSpace(string(responseBody))
		if detail == "" {
			detail = http.StatusText(resp.StatusCode)
		}
		return fmt.Errorf("%w: Resend menolak email (HTTP %d): %s", domain.ErrEmailDelivery, resp.StatusCode, detail)
	}
	return nil
}

func (s *EmailService) sendSMTP(ctx context.Context, cfg *emailRuntimeConfig, message domain.EmailMessage) error {
	host := strings.TrimSpace(cfg.smtpHost)
	from := strings.TrimSpace(cfg.fromEmail)
	if host == "" || from == "" {
		return fmt.Errorf("%w: konfigurasi SMTP belum lengkap", domain.ErrEmailDelivery)
	}
	port := normalizeSMTPPort(cfg.smtpPort)

	tlsConfig := &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	serverAddr := net.JoinHostPort(host, port)

	var conn net.Conn
	var err error
	if port == "465" {
		// Port 465 memakai TLS langsung (SMTPS).
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: tlsConfig}).DialContext(ctx, "tcp", serverAddr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", serverAddr)
	}
	if err != nil {
		return fmt.Errorf("%w: hubungi server SMTP: %v", domain.ErrEmailDelivery, err)
	}
	defer func() { _ = conn.Close() }()

	deadline := time.Now().Add(smtpSendTimeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("%w: buat sesi SMTP: %v", domain.ErrEmailDelivery, err)
	}
	defer func() { _ = client.Close() }()

	// Port selain 465 wajib memakai STARTTLS agar kredensial tidak terkirim
	// dalam bentuk plaintext.
	if _, alreadyTLS := conn.(*tls.Conn); !alreadyTLS {
		supportsSTARTTLS, _ := client.Extension("STARTTLS")
		if !supportsSTARTTLS {
			return fmt.Errorf("%w: server SMTP tidak mendukung STARTTLS", domain.ErrEmailDelivery)
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("%w: mulai TLS: %v", domain.ErrEmailDelivery, err)
		}
	}

	if cfg.smtpUsername != "" {
		auth := smtp.PlainAuth("", cfg.smtpUsername, cfg.smtpPassword, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("%w: autentikasi SMTP: %v", domain.ErrEmailDelivery, err)
		}
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("%w: alamat pengirim ditolak: %v", domain.ErrEmailDelivery, err)
	}
	if err := client.Rcpt(strings.TrimSpace(message.To)); err != nil {
		return fmt.Errorf("%w: alamat penerima ditolak: %v", domain.ErrEmailDelivery, err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("%w: buka koneksi data email: %v", domain.ErrEmailDelivery, err)
	}
	if _, err := writer.Write([]byte(emailMessage(cfg.fromName, from, message))); err != nil {
		_ = writer.Close()
		return fmt.Errorf("%w: tulis isi email: %v", domain.ErrEmailDelivery, err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("%w: tutup koneksi data email: %v", domain.ErrEmailDelivery, err)
	}
	// Email sudah diterima server pada tahap ini. Kegagalan QUIT tidak perlu
	// dianggap gagal kirim karena bisa memicu pengiriman ulang.
	_ = client.Quit()
	return nil
}

func formatEmailFrom(name, address string) string {
	name = strings.TrimSpace(strings.NewReplacer("\r", "", "\n", "").Replace(name))
	address = strings.TrimSpace(address)
	if name == "" {
		return address
	}
	return fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", name), address)
}

func emailMessage(name, from string, message domain.EmailMessage) string {
	to := strings.TrimSpace(message.To)
	header := []string{
		"From: " + formatEmailFrom(name, from),
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("utf-8", message.Subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
	}
	if strings.TrimSpace(message.HTML) == "" {
		header = append(header,
			"Content-Type: text/plain; charset=UTF-8",
			"Content-Transfer-Encoding: 8bit",
			"",
			message.Text,
		)
		return strings.Join(header, "\r\n") + "\r\n"
	}
	boundary := "tka-email-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	header = append(header, `Content-Type: multipart/alternative; boundary="`+boundary+`"`, "")
	var b strings.Builder
	b.WriteString(strings.Join(header, "\r\n"))
	b.WriteString("\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(message.Text + "\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(message.HTML + "\r\n")
	b.WriteString("--" + boundary + "--\r\n")
	return b.String()
}

func validateEmailAddress(value string) error {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "<>\r\n") {
		return errors.New("format alamat email tidak valid")
	}
	parsed, err := netmail.ParseAddress(value)
	if err != nil || !strings.EqualFold(parsed.Address, value) {
		return errors.New("format alamat email tidak valid")
	}
	return nil
}
