package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"tka/apps/backend/internal/domain"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 72
)

// commonPasswords adalah daftar pendek kata sandi yang paling sering dipakai.
// Pemeriksaan penuh sebaiknya memakai layanan breached-password; daftar ini
// menutup kasus paling umum tanpa menambah dependensi jaringan.
var commonPasswords = map[string]bool{
	"123456789012":  true,
	"1234567890":    true,
	"123456789":     true,
	"12345678":      true,
	"qwertyuiop":    true,
	"qwerty123":     true,
	"password":      true,
	"password123":   true,
	"password1234":  true,
	"admin123":      true,
	"administrator": true,
	"letmein123":    true,
	"welcome123":    true,
	"iloveyou123":   true,
	"abc123456789":  true,
	"passw0rd":      true,
	"p@ssw0rd":      true,
	"bismillah":     true,
	"rahasia123":    true,
	"indonesia123":  true,
}

type AuthService struct {
	users        domain.AuthRepository
	sessions     domain.SessionRepository
	exams        domain.ExamRepository
	secret       []byte
	issuer       string
	tokenTTL     time.Duration
	now          func() time.Time
	google       domain.GoogleIDTokenVerifier
	resetBaseURL string
	environment  string
	mailer       domain.Mailer
	schools      schoolBrandingResolver
	refreshes    domain.RefreshTokenRepository
	refreshTTL   time.Duration
}

// schoolBrandingResolver memberi identitas sekolah aktif pengguna agar email
// transaksional bermerek. Opsional; tanpa resolver email memakai platform.
type schoolBrandingResolver interface {
	UserSchoolBranding(ctx context.Context, userID string) (*domain.SchoolBranding, error)
}

type accessTokenClaims struct {
	Email    string `json:"email"`
	Role     string `json:"role"`
	TokenUse string `json:"token_use"`
	jwt.RegisteredClaims
}

// mfaTokenClaims membawa Subject=user.ID untuk langkah kedua login 2FA.
type mfaTokenClaims struct {
	TokenUse string `json:"token_use"`
	DeviceID string `json:"device_id,omitempty"`
	jwt.RegisteredClaims
}

const (
	mfaTokenTTL       = 5 * time.Minute
	totpIssuerApp     = "TKA"
	defaultRefreshTTL = 30 * 24 * time.Hour
	tokenUseAccess    = "access"
	tokenUseMFA       = "mfa"
)

func NewAuthService(users domain.AuthRepository, sessions domain.SessionRepository, jwtSecret, issuer string, tokenTTL time.Duration, google domain.GoogleIDTokenVerifier) *AuthService {
	return &AuthService{users: users, sessions: sessions, secret: []byte(jwtSecret), issuer: issuer, tokenTTL: tokenTTL, now: time.Now, google: google, refreshTTL: defaultRefreshTTL}
}

// ConfigureRefreshTokens mengaktifkan token penyegar. Tanpa repository ini,
// login tetap berfungsi tetapi tidak menerbitkan refresh token.
func (s *AuthService) ConfigureRefreshTokens(refreshes domain.RefreshTokenRepository, ttl time.Duration) {
	s.refreshes = refreshes
	if ttl > 0 {
		s.refreshTTL = ttl
	}
}
func (s *AuthService) ConfigureExams(exams domain.ExamRepository) {
	s.exams = exams
}

// ConfigureSchools memasang resolver branding sekolah untuk email bermerek.
func (s *AuthService) ConfigureSchools(resolver schoolBrandingResolver) {
	s.schools = resolver
}

// userSchoolByEmail mencari branding sekolah dari email; kegagalan diabaikan
// agar pengiriman email tidak pernah diblokir oleh masalah branding.
func (s *AuthService) userSchoolByEmail(ctx context.Context, email string) *domain.SchoolBranding {
	if s.schools == nil {
		return nil
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil || user == nil {
		return nil
	}
	return s.userSchoolByID(ctx, user.ID)
}

func (s *AuthService) userSchoolByID(ctx context.Context, userID string) *domain.SchoolBranding {
	if s.schools == nil {
		return nil
	}
	branding, err := s.schools.UserSchoolBranding(ctx, userID)
	if err != nil {
		return nil
	}
	return branding
}

func brandingName(branding *domain.SchoolBranding) string {
	if branding == nil {
		return ""
	}
	return branding.Name
}

func brandingColor(branding *domain.SchoolBranding) string {
	if branding == nil {
		return ""
	}
	return branding.PrimaryColor
}

func verificationSubject(branding *domain.SchoolBranding) string {
	if name := brandingName(branding); name != "" {
		return "Verifikasi email akun " + name
	}
	return "Verifikasi email akun SIAP SIAP LMS"
}

func passwordResetSubject(branding *domain.SchoolBranding) string {
	if name := brandingName(branding); name != "" {
		return "Reset kata sandi " + name
	}
	return "Reset kata sandi SIAP SIAP LMS"
}

func (s *AuthService) ConfigureEmail(baseURL, environment string, mailer domain.Mailer) {
	s.resetBaseURL = strings.TrimRight(baseURL, "/")
	s.environment = strings.ToLower(strings.TrimSpace(environment))
	s.mailer = mailer
}

func (s *AuthService) ForgotPassword(ctx context.Context, input domain.ForgotPasswordRequest) (*domain.ForgotPasswordResponse, error) {
	const genericMessage = "Jika email terdaftar, tautan reset kata sandi telah dikirim."
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid email", domain.ErrInvalidInput)
	}
	development := s.environment == "development" || s.environment == "local"
	// Di production, jangan berpura-pura mengirim email ketika pengiriman belum
	// dikonfigurasi. Pesan yang jelas lebih baik daripada pengguna menunggu
	// tautan yang tidak akan pernah datang.
	if !development {
		if s.mailer == nil || s.resetBaseURL == "" {
			return nil, domain.ErrPasswordResetDisabled
		}
		if err := s.mailer.Available(ctx); err != nil {
			return nil, domain.ErrPasswordResetDisabled
		}
	}
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return nil, fmt.Errorf("generate reset token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	hash := sha256.Sum256([]byte(token))
	created, err := s.users.CreatePasswordResetToken(ctx, email, hash[:], s.now().UTC().Add(15*time.Minute))
	if err != nil {
		return nil, fmt.Errorf("create password reset: %w", err)
	}
	response := &domain.ForgotPasswordResponse{Message: genericMessage}
	if !created {
		return response, nil
	}
	resetURL := s.resetBaseURL + "/reset-password?token=" + url.QueryEscape(token)
	branding := s.userSchoolByEmail(ctx, email)
	if s.mailer != nil {
		if err := s.mailer.Send(ctx, domain.EmailMessage{
			To:          email,
			Subject:     passwordResetSubject(branding),
			Text:        passwordResetText(resetURL),
			SchoolName:  brandingName(branding),
			AccentColor: brandingColor(branding),
		}); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrPasswordResetDelivery, err)
		}
	}
	if development {
		response.ResetURL = resetURL
	}
	return response, nil
}

const verificationTokenTTL = 24 * time.Hour

// VerifyEmail menandai email pengguna terverifikasi berdasarkan token dari
// tautan yang dikirim saat pendaftaran.
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 128 {
		return domain.ErrInvalidVerificationToken
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return domain.ErrInvalidVerificationToken
	}
	hash := sha256.Sum256([]byte(token))
	_, err = s.users.VerifyEmail(ctx, hash[:], s.now().UTC())
	return err
}

// ResendVerification membuat token baru dan mengirim ulang tautan verifikasi.
func (s *AuthService) ResendVerification(ctx context.Context, claims domain.AuthClaims) error {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if user.EmailVerifiedAt != nil {
		return domain.ErrEmailAlreadyVerified
	}
	if s.mailer == nil || s.resetBaseURL == "" {
		return domain.ErrEmailDisabled
	}
	if err := s.mailer.Available(ctx); err != nil {
		return domain.ErrEmailDisabled
	}
	if err := s.sendVerificationEmail(ctx, *user); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrEmailVerification, err)
	}
	return nil
}

func (s *AuthService) sendVerificationEmail(ctx context.Context, user domain.User) error {
	if s.mailer == nil || s.resetBaseURL == "" {
		return domain.ErrEmailDisabled
	}
	if err := s.mailer.Available(ctx); err != nil {
		return err
	}
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return fmt.Errorf("generate verification token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	hash := sha256.Sum256([]byte(token))
	if err := s.users.CreateEmailVerificationToken(ctx, user.ID, hash[:], s.now().UTC().Add(verificationTokenTTL)); err != nil {
		return fmt.Errorf("create verification token: %w", err)
	}
	verifyURL := s.resetBaseURL + "/verify-email?token=" + url.QueryEscape(token)
	branding := s.userSchoolByID(ctx, user.ID)
	if err := s.mailer.Send(ctx, domain.EmailMessage{
		To:          user.Email,
		Subject:     verificationSubject(branding),
		Text:        verificationEmailText(user.Name, verifyURL),
		SchoolName:  brandingName(branding),
		AccentColor: brandingColor(branding),
	}); err != nil {
		return err
	}
	return nil
}

func verificationEmailText(name, verifyURL string) string {
	greeting := "Halo,"
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		greeting = "Halo, " + trimmed + "."
	}
	return strings.Join([]string{
		greeting,
		"",
		"Terima kasih telah mendaftar di SIAP TKA.",
		"Buka tautan berikut untuk memverifikasi alamat email Anda. Tautan berlaku selama 24 jam:",
		"",
		verifyURL,
		"",
		"Jika Anda tidak merasa mendaftar, abaikan email ini.",
		"",
		"Salam,",
		"Tim SIAP TKA",
	}, "\r\n") + "\r\n"
}

func passwordResetText(resetURL string) string {
	return strings.Join([]string{
		"Halo,",
		"",
		"Kami menerima permintaan untuk mengatur ulang kata sandi akun Anda.",
		"Buka tautan berikut dalam 15 menit:",
		"",
		resetURL,
		"",
		"Jika Anda tidak meminta reset kata sandi, abaikan email ini.",
		"Kata sandi Anda tidak akan berubah sampai tautan tersebut dibuka.",
		"",
		"Salam,",
		"Tim SIAP TKA",
	}, "\r\n") + "\r\n"
}

func (s *AuthService) ResetPassword(ctx context.Context, input domain.ResetPasswordRequest) error {
	input.Token = strings.TrimSpace(input.Token)
	if input.Token == "" || len(input.Token) > 128 {
		return domain.ErrInvalidResetToken
	}
	decoded, err := base64.RawURLEncoding.DecodeString(input.Token)
	if err != nil || len(decoded) != 32 {
		return domain.ErrInvalidResetToken
	}
	if err := validatePassword(input.NewPassword); err != nil {
		return err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash reset password: %w", err)
	}
	tokenHash := sha256.Sum256([]byte(input.Token))
	userID, err := s.users.ResetPassword(ctx, tokenHash[:], string(passwordHash), s.now().UTC())
	if err != nil {
		return err
	}
	if err := s.sessions.DeleteSession(ctx, userID); err != nil {
		return fmt.Errorf("revoke reset sessions: %w", err)
	}
	if s.refreshes != nil {
		if err := s.refreshes.RevokeAllForUser(ctx, userID); err != nil {
			return fmt.Errorf("revoke reset refresh tokens: %w", err)
		}
	}
	return nil
}

func (s *AuthService) Register(ctx context.Context, input domain.RegisterRequest) (*domain.RegisterResponse, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid email", domain.ErrInvalidInput)
	}
	if err := validatePasswordForEmail(input.Password, email); err != nil {
		return nil, err
	}
	level, err := normalizeSchoolLevel(input.SchoolLevel)
	if err != nil {
		return nil, err
	}
	role, err := normalizeRole(input.Role)
	if err != nil {
		return nil, err
	}
	ktp := ""
	if role == domain.RoleTeacher {
		ktp, err = normalizeTeacherKTP(input.TeacherKTP)
		if err != nil {
			return nil, err
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := domain.User{Email: email, PasswordHash: string(hash), Role: role, SchoolLevel: level, TeacherKTP: ktp, TeacherVerificationStatus: domain.TeacherVerificationPending}
	if err := s.users.Create(ctx, &user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	if code := strings.TrimSpace(input.ReferralCode); code != "" {
		if role != domain.RoleStudent {
			return nil, fmt.Errorf("%w: referral_code hanya berlaku untuk akun siswa", domain.ErrInvalidInput)
		}
		affiliateID, err := s.users.FindReferralAffiliate(ctx, code)
		if err != nil {
			if errors.Is(err, domain.ErrReferralNotFound) {
				return nil, domain.ErrInvalidReferralCode
			}
			return nil, fmt.Errorf("find referral affiliate: %w", err)
		}
		// Pengguna tetap terdaftar walau rujukan sudah terpakai (unique constraint).
		_ = s.users.InsertReferral(ctx, affiliateID, user.ID)
	}
	response := &domain.RegisterResponse{User: publicUser(user)}
	// Email verifikasi bersifat pengingat dan tidak boleh menggagalkan
	// pendaftaran. Pengguna dapat meminta kirim ulang dari dashboard.
	if err := s.sendVerificationEmail(ctx, user); err == nil {
		response.VerificationEmailSent = true
	}
	return response, nil
}

func (s *AuthService) Login(ctx context.Context, input domain.LoginRequest) (*domain.LoginResponse, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil || input.Password == "" {
		return nil, domain.ErrInvalidCredentials
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		return nil, domain.ErrInvalidCredentials
	}
	deviceID := strings.TrimSpace(input.DeviceID)
	// Tolak login dari perangkat lain kecuali pengguna memaksa masuk.
	if !input.ForceLogin {
		activeDevice, _ := s.sessions.GetSessionDevice(ctx, user.ID)
		if activeDevice != "" && deviceID != "" && activeDevice != deviceID {
			if s.exams != nil {
				if ongoing, _ := s.exams.HasOngoingExam(ctx, user.ID); ongoing {
					return nil, domain.ErrAccountInExam
				}
			}
			return nil, domain.ErrDeviceConflict
		}
	}
	if user.TOTPEnabled {
		mfaToken, err := s.issueMFAToken(user.ID, deviceID)
		if err != nil {
			return nil, err
		}
		return &domain.LoginResponse{Requires2FA: true, MFAToken: mfaToken, User: publicUser(*user)}, nil
	}
	return s.issueSession(ctx, *user, deviceID)
}

// Verify2FA melengkapi login dua langkah: mfa_token dari langkah pertama
// dipetakan ke akun, lalu kode TOTP diverifikasi sebelum sesi penuh diterbitkan.
func (s *AuthService) Verify2FA(ctx context.Context, mfaToken, code string, deviceID string) (*domain.LoginResponse, error) {
	userID, claimedDevice, err := s.parseMFAToken(mfaToken)
	if err != nil {
		return nil, domain.ErrSessionInvalid
	}
	if claimedDevice != "" && deviceID == "" {
		deviceID = claimedDevice
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if !user.TOTPEnabled || user.TOTPSecretBase32 == "" {
		return nil, domain.Err2FANotEnabled
	}
	now := s.now().UTC()
	step, valid := matchTOTPStep(user.TOTPSecretBase32, code, now)
	if !valid {
		return nil, domain.ErrInvalid2FACode
	}
	// Cegah pemakaian ulang kode TOTP yang sama (mis. dari tangkapan layar
	// atau replay). Guard opsional agar implementasi non-Redis tetap jalan.
	if guard, ok := s.sessions.(domain.TOTPReplayGuard); ok {
		fresh, err := guard.MarkTOTPUsed(ctx, user.ID, step, 2*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("record totp usage: %w", err)
		}
		if !fresh {
			return nil, domain.ErrInvalid2FACode
		}
	}
	activeDevice, _ := s.sessions.GetSessionDevice(ctx, user.ID)
	if activeDevice != "" && deviceID != "" && activeDevice != deviceID {
		if s.exams != nil {
			if ongoing, _ := s.exams.HasOngoingExam(ctx, user.ID); ongoing {
				return nil, domain.ErrAccountInExam
			}
		}
		return nil, domain.ErrDeviceConflict
	}
	return s.issueSession(ctx, *user, deviceID)
}

// Setup2FA menyiapkan seed TOTP baru (dipertahankan bila belum diaktifkan)
// sekaligus mengembalikan QR/URI untuk didaftarkan di aplikasi autentikator.
func (s *AuthService) Setup2FA(ctx context.Context, claims domain.AuthClaims) (*domain.TwoFactorSetupResponse, error) {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if err := ensure2FARole(user.Role); err != nil {
		return nil, err
	}
	// Seed yang sudah aktif tidak boleh dibaca ulang: jika 2FA aktif, pemilik
	// akun harus menonaktifkannya dengan kode TOTP, bukan mengambil seed.
	if user.TOTPEnabled {
		return nil, domain.Err2FAAlreadyEnabled
	}
	// Selalu rotasi seed saat setup diminta. Dengan begitu seed lama yang
	// mungkin sempat ditulis pihak lain tidak bisa dipakai untuk mengambil
	// alih akun saat pengguna memindai QR.
	secret, err := generateTOTPSecret()
	if err != nil {
		return nil, err
	}
	if err := s.users.SetTOTPSecret(ctx, user.ID, secret); err != nil {
		return nil, fmt.Errorf("store totp secret: %w", err)
	}
	uri := totpURI(s.totpIssuer(), user.Email, secret)
	qr, err := qrDataURL(uri)
	if err != nil {
		return nil, err
	}
	return &domain.TwoFactorSetupResponse{Secret: secret, OTPAuthURL: uri, QRDataURL: qr, Enabled: user.TOTPEnabled}, nil
}

// Enable2FA mengaktifkan 2FA setelah pengguna membuktikan pemindaian QR
// dengan kode saat ini.
func (s *AuthService) Enable2FA(ctx context.Context, claims domain.AuthClaims, code, password string) error {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if err := ensure2FARole(user.Role); err != nil {
		return err
	}
	if !verifyPassword(user.PasswordHash, password) {
		return domain.ErrInvalidCredentials
	}
	if user.TOTPEnabled {
		return domain.Err2FAAlreadyEnabled
	}
	if user.TOTPSecretBase32 == "" {
		return domain.Err2FANotEnabled
	}
	if !validTOTP(user.TOTPSecretBase32, code, s.now()) {
		return domain.ErrInvalid2FACode
	}
	return s.users.ConfirmTOTPSecret(ctx, user.ID)
}

// Disable2FA menonaktifkan 2FA; kode TOTP saat ini wajib diverifikasi.
func (s *AuthService) Disable2FA(ctx context.Context, claims domain.AuthClaims, code, password string) error {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if err := ensure2FARole(user.Role); err != nil {
		return err
	}
	if !verifyPassword(user.PasswordHash, password) {
		return domain.ErrInvalidCredentials
	}
	if !user.TOTPEnabled {
		return domain.Err2FANotEnabled
	}
	if user.TOTPSecretBase32 != "" && !validTOTP(user.TOTPSecretBase32, code, s.now()) {
		return domain.ErrInvalid2FACode
	}
	return s.users.ClearTOTP(ctx, user.ID)
}

// LoginWithGoogle verifies a Google ID token and signs in the matching user, provisioning
// a new student account on first sign-in (school_level is required in that case).
func (s *AuthService) LoginWithGoogle(ctx context.Context, input domain.GoogleAuthRequest) (*domain.LoginResponse, error) {
	if s.google == nil {
		return nil, domain.ErrGoogleAuthUnavailable
	}
	identity, err := s.google.Verify(ctx, input.IDToken)
	if err != nil || !identity.EmailVerified {
		return nil, domain.ErrInvalidCredentials
	}
	email, err := normalizeEmail(identity.Email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, domain.ErrUserNotFound) {
			return nil, fmt.Errorf("find user: %w", err)
		}
		level, levelErr := normalizeSchoolLevel(input.SchoolLevel)
		if levelErr != nil {
			return nil, fmt.Errorf("%w: school_level required", domain.ErrInvalidInput)
		}
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(uuid.NewString()+uuid.NewString()), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, fmt.Errorf("hash google user password: %w", hashErr)
		}
		newUser := domain.User{Email: email, PasswordHash: string(hash), Role: domain.RoleStudent, SchoolLevel: level}
		if err := s.users.Create(ctx, &newUser); err != nil {
			return nil, fmt.Errorf("create google user: %w", err)
		}
		user = &newUser
	}
	// Google sudah memverifikasi kepemilikan alamat email.
	if user.EmailVerifiedAt == nil {
		now := s.now().UTC()
		if err := s.users.MarkEmailVerified(ctx, user.ID, now); err != nil {
			return nil, fmt.Errorf("mark google email verified: %w", err)
		}
		user.EmailVerifiedAt = &now
	}
	return s.issueSession(ctx, *user, input.DeviceID)
}

func (s *AuthService) issueSession(ctx context.Context, user domain.User, deviceID string) (*domain.LoginResponse, error) {
	now := s.now().UTC()
	expiresAt := now.Add(s.tokenTTL)
	jti := uuid.NewString()
	claims := accessTokenClaims{
		Email: user.Email, Role: user.Role, TokenUse: tokenUseAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: s.issuer, Subject: user.ID, ID: jti,
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}
	// A successful login atomically replaces this user's previous JTI.
	if err := s.sessions.SetSession(ctx, user.ID, jti, deviceID, s.tokenTTL); err != nil {
		return nil, fmt.Errorf("store session: %w", err)
	}
	response := &domain.LoginResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: int64(s.tokenTTL.Seconds()), User: publicUser(user)}
	if s.refreshes != nil {
		refreshToken, err := s.issueRefreshToken(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		response.RefreshToken = refreshToken
		response.RefreshExpiresIn = int64(s.refreshTTL.Seconds())
	}
	return response, nil
}

// issueRefreshToken generates a single-use refresh token, stores only its
// hash in PostgreSQL, and returns the raw token to the client.
func (s *AuthService) issueRefreshToken(ctx context.Context, userID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	row := &domain.RefreshToken{UserID: userID, TokenHash: hash[:], ExpiresAt: s.now().UTC().Add(s.refreshTTL)}
	if err := s.refreshes.Create(ctx, row); err != nil {
		return "", fmt.Errorf("store refresh token: %w", err)
	}
	return token, nil
}

// Refresh rotates the provided single-use refresh token: the old one is
// revoked and a brand-new session (access + refresh) is issued. A revoked,
// expired, or unknown token yields ErrSessionInvalid.
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (*domain.LoginResponse, error) {
	if s.refreshes == nil {
		return nil, domain.ErrSessionInvalid
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || len(rawToken) > 512 {
		return nil, domain.ErrSessionInvalid
	}
	decoded, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return nil, domain.ErrSessionInvalid
	}
	hash := sha256.Sum256([]byte(rawToken))
	row, err := s.refreshes.FindByHash(ctx, hash[:])
	if err != nil {
		return nil, err
	}
	if row.RevokedAt != nil || !s.now().UTC().Before(row.ExpiresAt) {
		return nil, domain.ErrSessionInvalid
	}
	user, err := s.users.FindByID(ctx, row.UserID)
	if err != nil {
		return nil, fmt.Errorf("find refresh owner: %w", err)
	}
	deviceID, _ := s.sessions.GetSessionDevice(ctx, row.UserID)
	if err := s.refreshes.Revoke(ctx, hash[:]); err != nil {
		return nil, fmt.Errorf("revoke refresh token: %w", err)
	}
	return s.issueSession(ctx, *user, deviceID)
}

func (s *AuthService) ValidateAccessToken(ctx context.Context, rawToken string) (*domain.AuthClaims, error) {
	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(rawToken, claims,
		func(token *jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid || claims.Subject == "" || claims.ID == "" || claims.ExpiresAt == nil || claims.TokenUse != tokenUseAccess {
		return nil, domain.ErrSessionInvalid
	}
	activeJTI, err := s.sessions.GetSession(ctx, claims.Subject)
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			return nil, domain.ErrSessionInvalid
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(activeJTI), []byte(claims.ID)) != 1 {
		return nil, domain.ErrSessionInvalid
	}
	return &domain.AuthClaims{UserID: claims.Subject, Email: claims.Email, Role: claims.Role, JTI: claims.ID, ExpiresAt: claims.ExpiresAt.Time}, nil
}

func (s *AuthService) Logout(ctx context.Context, claims domain.AuthClaims) error {
	activeJTI, err := s.sessions.GetSession(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			return domain.ErrSessionInvalid
		}
		return fmt.Errorf("get session: %w", err)
	}
	// A replaced token cannot delete the newer device's session.
	if subtle.ConstantTimeCompare([]byte(activeJTI), []byte(claims.JTI)) != 1 {
		return domain.ErrSessionInvalid
	}
	if err := s.sessions.DeleteSession(ctx, claims.UserID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if s.refreshes != nil {
		if err := s.refreshes.RevokeAllForUser(ctx, claims.UserID); err != nil {
			return fmt.Errorf("revoke refresh tokens: %w", err)
		}
	}
	return nil
}

func (s *AuthService) CurrentUser(ctx context.Context, claims domain.AuthClaims) (*domain.UserResponse, error) {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("find current user: %w", err)
	}
	response := publicUser(*user)
	return &response, nil
}

func normalizeEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 320 {
		return "", domain.ErrInvalidInput
	}
	return email, nil
}

func validatePassword(password string) error {
	length := len([]byte(password))
	if length < minPasswordLength || length > maxPasswordLength {
		return fmt.Errorf("%w: password must contain %d-%d bytes", domain.ErrInvalidInput, minPasswordLength, maxPasswordLength)
	}
	if commonPasswords[strings.ToLower(strings.TrimSpace(password))] {
		return fmt.Errorf("%w: password terlalu umum", domain.ErrInvalidInput)
	}
	return nil
}

// validatePasswordForEmail menolak kata sandi yang sama dengan bagian lokal
// email agar akun tidak mudah ditebak.
func validatePasswordForEmail(password, email string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	local := email
	if at := strings.Index(local, "@"); at > 0 {
		local = local[:at]
	}
	if strings.EqualFold(strings.TrimSpace(password), strings.TrimSpace(local)) {
		return fmt.Errorf("%w: password tidak boleh sama dengan email", domain.ErrInvalidInput)
	}
	return nil
}

func verifyPassword(hash, password string) bool {
	if strings.TrimSpace(password) == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func normalizeSchoolLevel(value string) (string, error) {
	level := strings.ToUpper(strings.TrimSpace(value))
	switch level {
	case "SD", "SMP", "SMA":
		return level, nil
	default:
		return "", fmt.Errorf("%w: school_level must be SD, SMP, or SMA", domain.ErrInvalidInput)
	}
}

func normalizeRole(value string) (string, error) {
	role := strings.ToLower(strings.TrimSpace(value))
	switch role {
	case "", domain.RoleStudent:
		return domain.RoleStudent, nil
	case domain.RoleTeacher:
		return domain.RoleTeacher, nil
	default:
		return "", fmt.Errorf("%w: role must be student or teacher", domain.ErrInvalidInput)
	}
}

// normalizeTeacherKTP memvalidasi No. KTP (NIK) guru — wajib 16 digit angka.
func normalizeTeacherKTP(value string) (string, error) {
	ktp := strings.TrimSpace(value)
	if len(ktp) != 16 {
		return "", fmt.Errorf("%w: no. KTP (NIK) harus 16 digit angka", domain.ErrInvalidInput)
	}
	for _, ch := range ktp {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("%w: no. KTP (NIK) harus 16 digit angka", domain.ErrInvalidInput)
		}
	}
	return ktp, nil
}

func (s *AuthService) issueMFAToken(userID, deviceID string) (string, error) {
	now := s.now().UTC()
	claims := mfaTokenClaims{
		TokenUse: tokenUseMFA,
		DeviceID: deviceID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: s.issuer, Subject: userID,
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(mfaTokenTTL)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign mfa token: %w", err)
	}
	return token, nil
}

func (s *AuthService) parseMFAToken(raw string) (string, string, error) {
	claims := &mfaTokenClaims{}
	token, err := jwt.ParseWithClaims(raw, claims,
		func(token *jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid || claims.Subject == "" || claims.TokenUse != tokenUseMFA {
		return "", "", domain.ErrSessionInvalid
	}
	return claims.Subject, claims.DeviceID, nil
}

func (s *AuthService) totpIssuer() string {
	if strings.TrimSpace(s.issuer) != "" {
		return strings.TrimSpace(s.issuer)
	}
	return totpIssuerApp
}

func ensure2FARole(role string) error {
	if role != domain.RoleOwner && role != domain.RoleFinance {
		return domain.Err2FAUnsupportedRole
	}
	return nil
}

func publicUser(user domain.User) domain.UserResponse {
	return domain.UserResponse{
		ID: user.ID, Email: user.Email, Name: user.Name, BirthDate: user.BirthDate, Phone: user.Phone,
		Role: user.Role, SchoolLevel: user.SchoolLevel, TOTPEnabled: user.TOTPEnabled,
		TeacherKTP: user.TeacherKTP, TeacherVerificationStatus: user.TeacherVerificationStatus,
		TeacherRejectionReason: user.TeacherRejectionReason, TeacherAppealImage: user.TeacherAppealImage,
		EmailVerified: user.EmailVerifiedAt != nil,
		CreatedAt:     user.CreatedAt, UpdatedAt: user.UpdatedAt,
	}
}

func (s *AuthService) UpdateProfile(ctx context.Context, claims domain.AuthClaims, input domain.UpdateProfileRequest) (*domain.UserResponse, error) {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	name := strings.TrimSpace(input.Name)
	phone := strings.TrimSpace(input.Phone)
	schoolLevel := user.SchoolLevel
	if strings.TrimSpace(input.SchoolLevel) != "" {
		schoolLevel, err = normalizeSchoolLevel(input.SchoolLevel)
		if err != nil {
			return nil, err
		}
	}
	if len([]byte(name)) > 120 {
		return nil, fmt.Errorf("%w: name too long", domain.ErrInvalidInput)
	}
	if len(phone) > 20 {
		return nil, fmt.Errorf("%w: phone too long", domain.ErrInvalidInput)
	}
	if phone != "" {
		for _, ch := range phone {
			if (ch < '0' || ch > '9') && ch != '+' && ch != '-' && ch != ' ' {
				return nil, fmt.Errorf("%w: phone invalid", domain.ErrInvalidInput)
			}
		}
	}
	var birthDate *string
	if strings.TrimSpace(input.BirthDate) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(input.BirthDate)); err != nil {
			return nil, fmt.Errorf("%w: birth_date must be YYYY-MM-DD", domain.ErrInvalidInput)
		}
		birth := strings.TrimSpace(input.BirthDate)
		birthDate = &birth
	}
	var passwordHash *string
	if input.NewPassword != "" {
		if input.CurrentPassword == "" {
			return nil, fmt.Errorf("%w: current_password required", domain.ErrInvalidInput)
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.CurrentPassword)) != nil {
			return nil, fmt.Errorf("%w: password lama salah", domain.ErrInvalidCredentials)
		}
		if err := validatePassword(input.NewPassword); err != nil {
			return nil, err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		h := string(hash)
		passwordHash = &h
	}
	update := domain.ProfileUpdate{
		Name: name, BirthDate: birthDate, Phone: phone, SchoolLevel: schoolLevel, PasswordHash: passwordHash,
	}
	if err := s.users.UpdateProfile(ctx, claims.UserID, update); err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	// Ganti kata sandi = semua refresh token lama batal; sesi akses singkat
	// berjalan tetap (15 menit) sampai diganti lewat flow refresh.
	if passwordHash != nil && s.refreshes != nil {
		if err := s.refreshes.RevokeAllForUser(ctx, claims.UserID); err != nil {
			return nil, fmt.Errorf("revoke refresh tokens: %w", err)
		}
	}
	updated, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("re-fetch user: %w", err)
	}
	response := publicUser(*updated)
	return &response, nil
}

var _ domain.AuthService = (*AuthService)(nil)
