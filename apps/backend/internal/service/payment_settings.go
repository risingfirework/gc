package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"tka/apps/backend/internal/domain"
)

const defaultXenditBaseURL = "https://api.xendit.co"

func normalizePaymentProvider(value string) string {
	provider := strings.ToLower(strings.TrimSpace(value))
	if provider == "" {
		return "xendit"
	}
	return provider
}

func defaultPaymentBaseURL(provider string) string {
	if provider == "duitku" {
		return defaultDuitkuBaseURL
	}
	return defaultXenditBaseURL
}

// normalizePaymentEnvironment memastikan nilai yang dipakai hanya "sandbox"
// atau "production". Nilai kosong/tak dikenal dianggap sandbox agar tidak
// memaksa aturan endpoint produksi secara tidak sengaja.
func normalizePaymentEnvironment(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "production") {
		return "production"
	}
	return "sandbox"
}

// GetPaymentSettings mengembalikan tampilan ter-mask dari konfigurasi
// pembayaran. Nilai rahasia (secret key & webhook token) tidak pernah
// dikembalikan secara utuh.
func (s *PaymentService) GetPaymentSettings(ctx context.Context) (*domain.PaymentSettings, error) {
	if s.settingsStore == nil || s.cipher == nil {
		return nil, domain.ErrInvalidPayment
	}
	current := &domain.EncryptedPaymentSettings{}
	stored, err := s.settingsStore.GetPaymentSettings(ctx)
	switch {
	case err == nil:
		current = stored
	case errors.Is(err, domain.ErrPaymentSettingsNotFound):
		// Belum tersimpan: tampilkan nilai environment.
	default:
		return nil, err
	}
	provider := normalizePaymentProvider(firstNonEmpty(current.Provider, s.envDefaults.Provider))
	envMatches := provider == normalizePaymentProvider(s.envDefaults.Provider)
	secret, err := s.effectiveSecret(current.SecretKeyCiphertext, "", envValue(envMatches, s.envDefaults.SecretKey))
	if err != nil {
		return nil, err
	}
	token, err := s.effectiveSecret(current.WebhookTokenCiphertext, "", envValue(envMatches, s.envDefaults.WebhookToken))
	if err != nil {
		return nil, err
	}
	merchantCode := firstNonEmpty(current.MerchantCode, envValue(envMatches, s.envDefaults.MerchantCode))
	storedConfigured := hasStoredPaymentConfig(current)
	merged := &domain.EncryptedPaymentSettings{
		Provider:           provider,
		MerchantCode:       merchantCode,
		PaymentEnvironment: normalizePaymentEnvironment(firstNonEmpty(current.PaymentEnvironment, s.environment)),
		BaseURL:            firstNonEmpty(current.BaseURL, envValue(envMatches, s.envDefaults.BaseURL), defaultPaymentBaseURL(provider)),
		CallbackURL:        effectiveOptionalURL(nil, current.CallbackURL, envValue(envMatches, s.envDefaults.CallbackURL), storedConfigured),
		SuccessRedirectURL: effectiveOptionalURL(nil, current.SuccessRedirectURL, s.envDefaults.SuccessRedirectURL, storedConfigured),
		FailureRedirectURL: effectiveOptionalURL(nil, current.FailureRedirectURL, s.envDefaults.FailureRedirectURL, storedConfigured),
		UpdatedAt:          current.UpdatedAt,
	}
	result := s.maskSettings(merged)
	result.SecretKeyConfigured = secret != ""
	result.SecretKeyMasked = maskedSecret(secret)
	result.WebhookTokenConfigured = token != ""
	result.WebhookTokenMasked = maskedSecret(token)
	return result, nil
}

// LoadPaymentSettings mengaktifkan konfigurasi efektif dari database saat
// proses aplikasi dimulai. Nilai environment tetap menjadi fallback untuk
// field yang belum pernah disimpan oleh owner.
func (s *PaymentService) LoadPaymentSettings(ctx context.Context) error {
	if s.settingsStore == nil || s.cipher == nil {
		return domain.ErrInvalidPayment
	}
	current := &domain.EncryptedPaymentSettings{}
	stored, err := s.settingsStore.GetPaymentSettings(ctx)
	switch {
	case err == nil:
		current = stored
	case errors.Is(err, domain.ErrPaymentSettingsNotFound):
		// Instalasi baru memakai nilai environment sampai owner menyimpan
		// konfigurasi pertamanya.
	default:
		return err
	}
	provider := normalizePaymentProvider(firstNonEmpty(current.Provider, s.envDefaults.Provider))
	envMatches := provider == normalizePaymentProvider(s.envDefaults.Provider)
	secret, err := s.effectiveSecret(current.SecretKeyCiphertext, "", envValue(envMatches, s.envDefaults.SecretKey))
	if err != nil {
		return err
	}
	token, err := s.effectiveSecret(current.WebhookTokenCiphertext, "", envValue(envMatches, s.envDefaults.WebhookToken))
	if err != nil {
		return err
	}
	merchantCode := firstNonEmpty(current.MerchantCode, envValue(envMatches, s.envDefaults.MerchantCode))
	storedConfigured := hasStoredPaymentConfig(current)
	// Gunakan PaymentEnvironment dari database jika sudah diset, lain gunakan environment global
	effectiveEnv := normalizePaymentEnvironment(firstNonEmpty(current.PaymentEnvironment, s.environment))
	baseURL := firstNonEmpty(current.BaseURL, envValue(envMatches, s.envDefaults.BaseURL), defaultPaymentBaseURL(provider))
	callbackURL := effectiveOptionalURL(nil, current.CallbackURL, envValue(envMatches, s.envDefaults.CallbackURL), storedConfigured)
	if err := validatePaymentBaseURLForProvider(baseURL, effectiveEnv, provider); err != nil {
		return err
	}
	successURL := effectiveOptionalURL(nil, current.SuccessRedirectURL, s.envDefaults.SuccessRedirectURL, storedConfigured)
	failureURL := effectiveOptionalURL(nil, current.FailureRedirectURL, s.envDefaults.FailureRedirectURL, storedConfigured)
	s.gateway.Set(buildPaymentGateway(provider, merchantCode, secret, token, baseURL, callbackURL, successURL, failureURL))
	return nil
}

// UpdatePaymentSettings menyimpan konfigurasi terenkripsi lalu
// mengganti gateway aktif secara atomik (hot-reload tanpa restart).
func (s *PaymentService) UpdatePaymentSettings(ctx context.Context, input domain.PaymentSettingsInput) (*domain.PaymentSettings, error) {
	if s.settingsStore == nil || s.cipher == nil {
		return nil, domain.ErrInvalidPayment
	}
	current := &domain.EncryptedPaymentSettings{}
	stored, err := s.settingsStore.GetPaymentSettings(ctx)
	switch {
	case err == nil:
		current = stored
	case errors.Is(err, domain.ErrPaymentSettingsNotFound):
		// Belum pernah disimpan: mulai dari kosong.
	default:
		return nil, err
	}
	provider := normalizePaymentProvider(firstNonEmpty(input.Provider, current.Provider))
	if provider != "xendit" && provider != "duitku" {
		return nil, fmt.Errorf("provider pembayaran %q tidak didukung", provider)
	}
	sameProvider := normalizePaymentProvider(current.Provider) == provider
	envMatches := provider == normalizePaymentProvider(s.envDefaults.Provider)
	envBaseURL := envValue(envMatches, s.envDefaults.BaseURL)
	envCallbackURL := envValue(envMatches, s.envDefaults.CallbackURL)

	storedConfigured := hasStoredPaymentConfig(current) && sameProvider
	baseURL := effectiveBaseURLForProvider(provider, input.BaseURL, current.BaseURL, envBaseURL, sameProvider)
	successURL := effectiveOptionalURL(input.SuccessRedirectURL, current.SuccessRedirectURL, s.envDefaults.SuccessRedirectURL, storedConfigured)
	failureURL := effectiveOptionalURL(input.FailureRedirectURL, current.FailureRedirectURL, s.envDefaults.FailureRedirectURL, storedConfigured)
	callbackURL := effectiveOptionalURL(input.CallbackURL, current.CallbackURL, envCallbackURL, storedConfigured)
	for label, value := range map[string]string{"base url": baseURL, "callback url": callbackURL, "redirect sukses": successURL, "redirect gagal": failureURL} {
		if err := validatePaymentEndpointURL(value); err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
	}
	// Gunakan environment dari input terbaru, lalu nilai tersimpan, lalu env global.
	effectiveEnv := normalizePaymentEnvironment(firstNonEmpty(input.PaymentEnvironment, current.PaymentEnvironment, s.environment))
	if err := validatePaymentBaseURLForProvider(baseURL, effectiveEnv, provider); err != nil {
		return nil, fmt.Errorf("base url: %w", err)
	}

	merchantCode := strings.TrimSpace(input.MerchantCode)
	if merchantCode == "" && sameProvider {
		merchantCode = strings.TrimSpace(current.MerchantCode)
	}
	if merchantCode == "" {
		merchantCode = envValue(envMatches, s.envDefaults.MerchantCode)
	}
	if len(merchantCode) > 40 {
		return nil, fmt.Errorf("merchant code maksimal 40 karakter")
	}

	secret, err := s.effectiveProviderSecret(current, sameProvider, input.SecretKey, envValue(envMatches, s.envDefaults.SecretKey))
	if err != nil {
		return nil, err
	}
	token, err := s.effectiveProviderSecret(current, sameProvider, input.WebhookToken, envValue(envMatches, s.envDefaults.WebhookToken))
	if err != nil {
		return nil, err
	}
	switch provider {
	case "xendit":
		if token == "" {
			return nil, domain.ErrInvalidPayment
		}
		if len(token) < 32 {
			return nil, fmt.Errorf("webhook token minimal 32 karakter")
		}
	case "duitku":
		if merchantCode == "" {
			return nil, fmt.Errorf("merchant code Duitku wajib diisi")
		}
		if secret == "" {
			return nil, fmt.Errorf("API key Duitku wajib diisi")
		}
	}
	secretCiphertext, err := s.cipher.Encrypt([]byte(secret))
	if err != nil {
		return nil, fmt.Errorf("enkripsi secret key: %w", err)
	}
	tokenCiphertext, err := s.cipher.Encrypt([]byte(token))
	if err != nil {
		return nil, fmt.Errorf("enkripsi webhook token: %w", err)
	}

	persisted := &domain.EncryptedPaymentSettings{
		Provider:               provider,
		MerchantCode:           merchantCode,
		SecretKeyCiphertext:    secretCiphertext,
		WebhookTokenCiphertext: tokenCiphertext,
		PaymentEnvironment:     effectiveEnv,
		BaseURL:                baseURL,
		CallbackURL:            callbackURL,
		SuccessRedirectURL:     successURL,
		FailureRedirectURL:     failureURL,
	}
	if err := s.settingsStore.UpsertPaymentSettings(ctx, persisted); err != nil {
		return nil, err
	}
	s.gateway.Set(buildPaymentGateway(provider, merchantCode, secret, token, baseURL, callbackURL, successURL, failureURL))
	result := s.maskSettings(persisted)
	result.SecretKeyConfigured = secret != ""
	result.SecretKeyMasked = maskedSecret(secret)
	result.WebhookTokenConfigured = token != ""
	result.WebhookTokenMasked = maskedSecret(token)
	return result, nil
}

func buildPaymentGateway(provider, merchantCode, secret, token, baseURL, callbackURL, successURL, failureURL string) domain.PaymentGateway {
	if provider == "duitku" {
		return NewDuitkuGateway(merchantCode, secret, baseURL, callbackURL, successURL, failureURL)
	}
	return NewXenditGateway(secret, token, baseURL, successURL, failureURL)
}

func (s *PaymentService) effectiveProviderSecret(current *domain.EncryptedPaymentSettings, sameProvider bool, input, envFallback string) (string, error) {
	if sameProvider {
		return s.effectiveSecret(current.SecretKeyCiphertext, input, envFallback)
	}
	return firstNonEmpty(input, envFallback), nil
}

func (s *PaymentService) maskSettings(settings *domain.EncryptedPaymentSettings) *domain.PaymentSettings {
	return &domain.PaymentSettings{
		Provider:           normalizePaymentProvider(settings.Provider),
		Environment:        s.environment,
		PaymentEnvironment: settings.PaymentEnvironment,
		MerchantCode:       settings.MerchantCode,
		BaseURL:            settings.BaseURL,
		CallbackURL:        settings.CallbackURL,
		SuccessRedirectURL: settings.SuccessRedirectURL,
		FailureRedirectURL: settings.FailureRedirectURL,
		UpdatedAt:          settings.UpdatedAt,
	}
}

func (s *PaymentService) effectiveSecret(ciphertext []byte, input, envFallback string) (string, error) {
	if value := strings.TrimSpace(input); value != "" {
		return value, nil
	}
	if len(ciphertext) > 0 {
		plain, err := s.cipher.Decrypt(ciphertext)
		if err != nil {
			return "", fmt.Errorf("dekripsi credential pembayaran: %w", err)
		}
		return string(plain), nil
	}
	return envFallback, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func envValue(matches bool, value string) string {
	if !matches {
		return ""
	}
	return value
}

func effectiveBaseURLForProvider(provider string, input *string, stored, envFallback string, sameProvider bool) string {
	if input != nil {
		return firstNonEmpty(*input, envFallback, defaultPaymentBaseURL(provider))
	}
	if sameProvider {
		return firstNonEmpty(stored, envFallback, defaultPaymentBaseURL(provider))
	}
	return firstNonEmpty(envFallback, defaultPaymentBaseURL(provider))
}

// effectiveOptionalURL membedakan field yang tidak dikirim (pertahankan
// nilai lama) dari string kosong yang sengaja dikirim (hapus redirect).
func effectiveOptionalURL(input *string, stored, envFallback string, storedConfigured bool) string {
	if input != nil {
		return strings.TrimSpace(*input)
	}
	if storedConfigured {
		return strings.TrimSpace(stored)
	}
	return firstNonEmpty(stored, envFallback)
}

func hasStoredPaymentConfig(settings *domain.EncryptedPaymentSettings) bool {
	// Row bootstrap migrasi punya ciphertext kosong dan merchant code kosong.
	// Duitku tidak memakai webhook token, jadi keberadaan secret key atau
	// merchant code juga menandakan konfigurasi pernah disimpan owner.
	return len(settings.WebhookTokenCiphertext) > 0 || len(settings.SecretKeyCiphertext) > 0 || strings.TrimSpace(settings.MerchantCode) != ""
}

func maskedSecret(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 6 {
		return "••••••"
	}
	return value[:3] + "••••••" + value[len(value)-4:]
}

// validatePaymentEndpointURL menerima URL https di luar localhost, atau http
// untuk localhost/127.0.0.1 (pengembangan).
func validatePaymentEndpointURL(value string) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" {
		return fmt.Errorf("URL tidak valid")
	}
	host := parsed.Hostname()
	localHTTP := parsed.Scheme == "http" && (host == "localhost" || host == "127.0.0.1")
	if parsed.Scheme != "https" && !localHTTP {
		return fmt.Errorf("URL harus memakai https di luar localhost")
	}
	return nil
}

func validatePaymentBaseURLForProvider(value, environment, provider string) error {
	if err := validatePaymentEndpointURL(value); err != nil {
		return err
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("URL tidak valid")
	}
	if strings.EqualFold(strings.TrimSpace(environment), "production") {
		expectedHost := "api.xendit.co"
		if provider == "duitku" {
			expectedHost = "api-prod.duitku.com"
		}
		if parsed.Scheme != "https" || !strings.EqualFold(parsed.Hostname(), expectedHost) || parsed.Port() != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
			return fmt.Errorf("production hanya mengizinkan https://%s", expectedHost)
		}
	}
	return nil
}

// validatePaymentBaseURL dipertahankan untuk kompatibilitas pengujian
// konfigurasi Xendit yang sudah ada.
func validatePaymentBaseURL(value, environment string) error {
	return validatePaymentBaseURLForProvider(value, environment, "xendit")
}
