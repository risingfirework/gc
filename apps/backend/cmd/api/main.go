package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"tka/apps/backend/internal/config"
	httpdelivery "tka/apps/backend/internal/delivery/http"
	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/observability"
	postgresrepo "tka/apps/backend/internal/repository/postgres"
	redisrepo "tka/apps/backend/internal/repository/redis"
	"tka/apps/backend/internal/scheduler"
	"tka/apps/backend/internal/security"
	"tka/apps/backend/internal/service"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		runHealthcheck()
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "create-owner" {
		if err := runCreateOwner(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "create-owner:", err)
			os.Exit(1)
		}
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}
	sentryEnabled := cfg.SentryDSN != ""
	if sentryEnabled {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn: cfg.SentryDSN, Environment: cfg.Environment, Release: cfg.Release,
			EnableTracing: cfg.SentryTracesRate > 0, TracesSampleRate: cfg.SentryTracesRate,
			AttachStacktrace: true, SendDefaultPII: false,
		}); err != nil {
			logger.Error("initialize Sentry", "error", err)
			sentryEnabled = false
		}
		if sentryEnabled {
			defer sentry.Flush(2 * time.Second)
		}
	}
	metrics := observability.NewMetrics()

	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := newDatabasePool(startupCtx, cfg)
	if err != nil {
		logger.Error("create postgres pool", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(startupCtx); err != nil {
		logger.Error("connect postgres", "error", err)
		os.Exit(1)
	}

	redisAddrs := cfg.RedisClusterAddrs
	if len(redisAddrs) == 0 {
		redisAddrs = []string{cfg.RedisAddr}
	}
	redisClient := goredis.NewUniversalClient(&goredis.UniversalOptions{
		Addrs: redisAddrs, Password: cfg.RedisPassword, DB: cfg.RedisDB,
		DialTimeout: 5 * time.Second, ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second,
	})
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Warn("close Redis client", "error", err)
		}
	}()
	if err := redisClient.Ping(startupCtx).Err(); err != nil {
		logger.Warn("Redis unavailable at startup; CBT answer writes will use PostgreSQL fallback", "error", err)
	}

	userRepository := postgresrepo.NewUserRepository(db)
	sessionRepository := redisrepo.NewSessionRepository(redisClient)
	var googleVerifier domain.GoogleIDTokenVerifier
	if cfg.GoogleClientID != "" {
		googleVerifier = service.NewGoogleVerifier(cfg.GoogleClientID)
	}
	authService := service.NewAuthService(userRepository, sessionRepository, cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, googleVerifier)
	refreshRepository := postgresrepo.NewRefreshTokenRepository(db)
	authService.ConfigureRefreshTokens(refreshRepository, cfg.RefreshTokenTTL)
	emailCipher, err := security.NewPaymentCipher(cfg.JWTSecret)
	if err != nil {
		logger.Error("memuat email cipher", "error", err)
		os.Exit(1)
	}
	emailService := service.NewEmailService(
		postgresrepo.NewEmailSettingsRepository(db),
		emailCipher,
		service.EmailEnvSettings{
			Enabled:      cfg.SMTPHost != "" && cfg.SMTPFrom != "",
			Provider:     "smtp",
			FromEmail:    cfg.SMTPFrom,
			FromName:     "SIAP TKA",
			SMTPHost:     cfg.SMTPHost,
			SMTPPort:     cfg.SMTPPort,
			SMTPUsername: cfg.SMTPUsername,
			SMTPPassword: cfg.SMTPPassword,
		},
		logger,
	)
	if cfg.SMTPHost != "" && cfg.SMTPFrom != "" {
		logger.Info("pengiriman email memakai konfigurasi environment", "smtp_host", cfg.SMTPHost, "smtp_port", cfg.SMTPPort)
	} else if cfg.Environment == "production" {
		logger.Warn("konfigurasi email belum diisi; atur lewat Admin > Pengaturan Email",
			"hint", "buka panel admin lalu simpan penyedia Resend/SMTP dan alamat pengirim")
	}
	authService.ConfigureEmail(cfg.PublicWebURL, cfg.Environment, emailService)
	examRepository := postgresrepo.NewExamRepository(db)
	cbtAccessRepository := postgresrepo.NewCBTAccessRepository(db)
	authService.ConfigureExams(examRepository)
	cbtRepository := redisrepo.NewCBTRepository(redisClient)
	cbtService := service.NewCBTService(examRepository, cbtRepository, logger, examRepository).
		WithScreenLockRepository(postgresrepo.NewExamScreenLockRepository(db))
	paymentRepository := postgresrepo.NewPaymentRepository(db)
	paymentEnv := service.PaymentSettingsEnv{
		Provider:           cfg.PaymentProvider,
		SecretKey:          cfg.XenditSecretKey,
		WebhookToken:       cfg.PaymentWebhookSecret,
		BaseURL:            cfg.XenditBaseURL,
		SuccessRedirectURL: cfg.XenditSuccessRedirectURL,
		FailureRedirectURL: cfg.XenditFailureRedirectURL,
	}
	var paymentService *service.PaymentService
	if cfg.PaymentProvider == "duitku" {
		paymentEnv = service.PaymentSettingsEnv{
			Provider:           cfg.PaymentProvider,
			MerchantCode:       cfg.DuitkuMerchantCode,
			SecretKey:          cfg.DuitkuAPIKey,
			BaseURL:            cfg.DuitkuBaseURL,
			CallbackURL:        cfg.DuitkuCallbackURL,
			SuccessRedirectURL: cfg.DuitkuSuccessRedirectURL,
			FailureRedirectURL: cfg.DuitkuFailureRedirectURL,
		}
		paymentService = service.NewPaymentService(paymentRepository, service.NewDuitkuGateway(
			cfg.DuitkuMerchantCode, cfg.DuitkuAPIKey, cfg.DuitkuBaseURL, cfg.DuitkuCallbackURL,
			cfg.DuitkuSuccessRedirectURL, cfg.DuitkuFailureRedirectURL))
	} else {
		paymentService = service.NewPaymentService(paymentRepository, service.NewXenditGateway(
			cfg.XenditSecretKey, cfg.PaymentWebhookSecret, cfg.XenditBaseURL,
			cfg.XenditSuccessRedirectURL, cfg.XenditFailureRedirectURL))
	}
	paymentCipher, err := security.NewPaymentCipher(cfg.JWTSecret)
	if err != nil {
		logger.Error("memuat payment cipher", "error", err)
		os.Exit(1)
	}
	paymentService.ConfigurePaymentSettings(
		postgresrepo.NewPaymentSettingsRepository(db),
		paymentCipher,
		paymentEnv,
		cfg.Environment,
	)
	if err := paymentService.LoadPaymentSettings(context.Background()); err != nil {
		logger.Error("memuat konfigurasi pembayaran", "error", err)
		os.Exit(1)
	}
	analyticsRepository := postgresrepo.NewAnalyticsRepository(db)
	examService := service.NewExamService(analyticsRepository)
	adminService := service.NewAdminService(postgresrepo.NewAdminRepository(db), service.NewSIMPKBClient(cfg.SIMPKBCheckURL))
	adminService.ConfigurePaymentRefunds(paymentService)
	adminService.ConfigureAnalytics(examService)
	adminService.ConfigureCBT(cbtService)
	emailService.ConfigureSiteSettings(adminService)
	teacherService := service.NewTeacherService(postgresrepo.NewTeacherRepository(db))
	schoolRepository := postgresrepo.NewSchoolRepository(db)
	schoolService := service.NewSchoolService(schoolRepository)
	schoolService.ConfigurePlatformSettings(adminService)
	authService.ConfigureSchools(schoolService)
	schoolImportService := service.NewSchoolImportService(schoolRepository)
	schoolBillingRepository := postgresrepo.NewSchoolBillingRepository(db)
	schoolBillingService := service.NewSchoolBillingService(schoolBillingRepository, schoolRepository)
	schoolBillingService.ConfigurePaymentGateway(paymentService)
	attendanceService := service.NewAttendanceService(postgresrepo.NewAttendanceRepository(db))
	teachingJournalService := service.NewTeachingJournalService(postgresrepo.NewTeachingJournalRepository(db))
	lessonScheduleService := service.NewLessonScheduleService(postgresrepo.NewLessonScheduleRepository(db))
	eReportService := service.NewEReportService(postgresrepo.NewEReportRepository(db))
	eReportCardService := service.NewEReportCardService(postgresrepo.NewEReportCardRepository(db))
	eReportGradeService := service.NewEReportGradeService(postgresrepo.NewEReportGradeRepository(db))
	eReportApprovalService := service.NewEReportApprovalService(postgresrepo.NewEReportApprovalRepository(db))
	eReportCommonService := service.NewEReportCommonService(postgresrepo.NewEReportCommonRepository(db))
	documentService := service.NewEReportDocumentService(postgresrepo.NewEReportDocumentRepository(db))
	cbtAccessService := service.NewCBTAccessService(cbtAccessRepository)
	cbtAccessService.ConfigurePaymentGateway(paymentService)
	teacherService.ConfigureCBTAccess(cbtAccessService)
	teacherService.ConfigureAnalytics(examService)
	teacherService.ConfigureCBT(cbtService)
	affiliateService := service.NewAffiliateService(postgresrepo.NewAffiliateRepository(db), postgresrepo.NewTeacherRepository(db), cfg.PublicWebURL)
	testimonialService := service.NewTestimonialService(postgresrepo.NewTestimonialRepository(db))
	notificationService := domain.NewNotificationService(postgresrepo.NewNotificationRepository(db))
	mediaService := service.NewMediaService(
		postgresrepo.NewMediaRepository(db),
		cfg.MediaDir,
		cfg.MediaMaxImageBytes,
		cfg.MediaMaxAudioBytes,
		cfg.MediaMaxVideoBytes,
	)
	var backupService domain.BackupService
	if cfg.BackupServiceURL != "" {
		backupService = service.NewBackupClient(cfg.BackupServiceURL, cfg.BackupToken)
	}
	mediaMaxUploadBytes := cfg.MediaMaxVideoBytes
	if cfg.MediaMaxImageBytes > mediaMaxUploadBytes {
		mediaMaxUploadBytes = cfg.MediaMaxImageBytes
	}
	if cfg.MediaMaxAudioBytes > mediaMaxUploadBytes {
		mediaMaxUploadBytes = cfg.MediaMaxAudioBytes
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go scheduler.Start(signalCtx, logger,
		scheduler.New("auto-submit", cfg.AutoSubmitInterval, 30*time.Second, func(ctx context.Context) error {
			return cbtService.AutoSubmitTask(ctx)
		}),
		scheduler.New("auto-payout", cfg.AutoPayoutInterval, 30*time.Second, func(ctx context.Context) error {
			dashboard, err := adminService.GetFinanceDashboard(ctx)
			if err != nil {
				return err
			}
			if !dashboard.Settings.AutoPayout || dashboard.Settings.PayoutCycle == "manual" {
				return nil
			}
			payments, err := adminService.AutoPayTeachers(ctx)
			if err == nil && len(payments) > 0 {
				logger.Info("auto-payout processed", "count", len(payments))
			}
			return err
		}),
		scheduler.New("simpkb-teacher-check", cfg.SIMPKBCheckInterval, 30*time.Minute, func(ctx context.Context) error {
			return adminService.SIMPKBWorkerTick(ctx)
		}),
		scheduler.New("expire-pending", cfg.PaymentExpiryInterval, 30*time.Second, func(ctx context.Context) error {
			count, err := paymentService.ExpirePendingTransactions(ctx)
			if err == nil && count > 0 {
				logger.Info("expired pending transactions", "count", count)
			}
			return err
		}),
	)
	// Cek SIMPKB langsung saat aplikasi baru mulai agar screenshot guru pending
	// sudah tersedia begitu panel verifikasi pertama kali dibuka.
	go func() {
		workerCtx, cancel := context.WithTimeout(signalCtx, 20*time.Minute)
		defer cancel()
		if err := adminService.SIMPKBWorkerTick(workerCtx); err != nil {
			logger.Warn("initial simpkb check stopped", "error", err)
		}
	}()

	server := &http.Server{
		Addr: cfg.HTTPAddress(),
		Handler: httpdelivery.NewRouter(authService, cbtService, paymentService, examService, logger, cfg.AllowedOrigin,
			httpdelivery.RouterOptions{
				Metrics: metrics, EnableSentry: sentryEnabled, DB: db, Redis: redisClient,
				RateLimiter:              redisrepo.NewRateLimiter(redisClient),
				LoginRateLimit:           cfg.LoginRateLimit,
				LoginRateWindow:          cfg.LoginRateWindow,
				ForgotPasswordRateLimit:  cfg.ForgotPasswordRateLimit,
				ForgotPasswordRateWindow: cfg.ForgotPasswordRateWindow,
				RegisterRateLimit:        cfg.RegisterRateLimit,
				RegisterRateWindow:       cfg.RegisterRateWindow,
				GoogleRateLimit:          cfg.GoogleRateLimit,
				GoogleRateWindow:         cfg.GoogleRateWindow,
				TrustProxy:               cfg.TrustProxy,
				ViewRateLimit:            cfg.PaymentViewRateLimit,
				ViewRateWindow:           cfg.PaymentViewRateWindow,
				Admin:                    adminService, Teacher: teacherService, School: schoolService, SchoolImport: schoolImportService, SchoolBilling: schoolBillingService, Attendance: attendanceService, TeachingJournal: teachingJournalService, LessonSchedule: lessonScheduleService, EReport: eReportService, EReportCard: eReportCardService, EReportGrade: eReportGradeService, EReportApproval: eReportApprovalService, EReportCommon: eReportCommonService, Document: documentService, Testimonial: testimonialService, Notification: notificationService, Affiliate: affiliateService, CBTAccess: cbtAccessService, Media: mediaService, MediaMaxUploadBytes: mediaMaxUploadBytes,
				Email:  emailService,
				Backup: backupService,
				Readiness: func(ctx context.Context) error {
					if err := db.Ping(ctx); err != nil {
						return fmt.Errorf("postgres: %w", err)
					}
					if err := redisClient.Ping(ctx).Err(); err != nil {
						return fmt.Errorf("redis: %w", err)
					}
					return nil
				},
			}),
		ReadHeaderTimeout: 5 * time.Second,
		// Unggah media dapat berukuran besar; batas baca diperpanjang dan
		// batas tulis dibuat tanpa timeout agar streaming video tidak terputus.
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 0,
		IdleTimeout:  60 * time.Second,
		ErrorLog:     log.New(os.Stderr, "http: ", log.LstdFlags),
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("TKA API listening", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped", "error", err)
			os.Exit(1)
		}
	case <-signalCtx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown", "error", err)
		os.Exit(1)
	}
}

func runHealthcheck() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Get("http://127.0.0.1:" + port + "/readyz")
	if err != nil {
		os.Exit(1)
	}
	statusCode := response.StatusCode
	if err := response.Body.Close(); err != nil {
		os.Exit(1)
	}
	if statusCode != http.StatusOK {
		os.Exit(1)
	}
}

// newDatabasePool membuat pool dengan batas koneksi eksplisit agar lonjakan
// peserta ujian tidak menghabiskan koneksi PostgreSQL.
func newDatabasePool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = cfg.DBMinConns
	poolCfg.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	return pgxpool.NewWithConfig(ctx, poolCfg)
}

// runCreateOwner membuat akun owner pertama kali untuk lingkungan produksi.
// Pemakaian: create-owner --email admin@example.com --password sekretkuat.
func runCreateOwner(args []string) error {
	email, password := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--email":
			if i+1 < len(args) {
				i++
				email = args[i]
			}
		case "--password":
			if i+1 < len(args) {
				i++
				password = args[i]
			}
		}
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") || len(email) > 320 {
		return errors.New("--email wajib diisi dengan alamat email valid")
	}
	password = strings.TrimSpace(password)
	if len([]byte(password)) < 8 || len([]byte(password)) > 72 {
		return errors.New("--password wajib diisi dengan 8-72 karakter")
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := newDatabasePool(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	var userID string
	err = pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role, school_level, name)
		VALUES ($1, $2, 'owner', 'SMA', '')
		ON CONFLICT ((LOWER(email))) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = 'owner', updated_at = now()
		RETURNING id`, email, string(hash)).Scan(&userID)
	if err != nil {
		return fmt.Errorf("insert owner: %w", err)
	}
	fmt.Printf("Owner berhasil dibuat/di-update: %s (%s)\n", email, userID)
	return nil
}
