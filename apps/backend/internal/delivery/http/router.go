// Package http merakit router HTTP dari service-service aplikasi.
package http

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"tka/apps/backend/internal/delivery/http/handler"
	"tka/apps/backend/internal/delivery/http/middleware"
	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/observability"
)

type RouterOptions struct {
	Metrics                  *observability.Metrics
	EnableSentry             bool
	RateLimiter              domain.RateLimiter
	LoginRateLimit           int
	LoginRateWindow          time.Duration
	ForgotPasswordRateLimit  int
	ForgotPasswordRateWindow time.Duration
	RegisterRateLimit        int
	RegisterRateWindow       time.Duration
	GoogleRateLimit          int
	GoogleRateWindow         time.Duration
	TrustProxy               bool
	ViewRateLimit            int
	ViewRateWindow           time.Duration
	Admin                    domain.AdminService
	Teacher                  domain.TeacherService
	DB                       *pgxpool.Pool
	Redis                    goredis.UniversalClient
	CBTAccess                domain.CBTAccessService
	Media                    domain.MediaService
	MediaMaxUploadBytes      int64
	Testimonial              domain.TestimonialService
	Notification             domain.NotificationService
	Affiliate                domain.AffiliateService
	Email                    domain.EmailSettingsService
	Backup                   domain.BackupService
	School                   domain.SchoolService
	SchoolImport             domain.SchoolImportService
	SchoolBilling            domain.SchoolBillingService
	Attendance               domain.AttendanceService
	TeachingJournal          domain.TeachingJournalService
	LessonSchedule           domain.LessonScheduleService
	EReport                  domain.ReportService
	EReportCard              domain.ReportCardService
	EReportGrade             domain.ReportGradeService
	EReportApproval          domain.ReportApprovalService
	EReportCommon            domain.ReportCommonService
	Document                 domain.DocumentService
	Readiness                func(context.Context) error
}

func NewRouter(auth domain.AuthService, cbt domain.CBTService, payment domain.PaymentService, analytics domain.ExamAnalyticsService, logger *slog.Logger, allowedOrigin string, options ...RouterOptions) http.Handler {
	var opts RouterOptions
	if len(options) > 0 {
		opts = options[0]
	}
	router := chi.NewRouter()
	router.Use(chimiddleware.RequestID)
	if opts.Metrics != nil {
		router.Use(opts.Metrics.Middleware)
	}
	router.Use(chimiddleware.Recoverer)
	if opts.EnableSentry {
		sentryMiddleware := sentryhttp.New(sentryhttp.Options{Repanic: true, WaitForDelivery: false})
		router.Use(sentryMiddleware.Handle)
	}
	router.Use(timeoutExcept(15*time.Second,
		timeoutOverride{prefix: "/api/v1/media", timeout: 10 * time.Minute},
		timeoutOverride{prefix: "/api/v1/admin/backups", timeout: 2 * time.Hour},
	))
	router.Use(securityHeaders)
	router.Use(cors(allowedOrigin))
	if opts.Metrics != nil {
		router.Handle("/metrics", opts.Metrics.Handler())
	}

	authHandler := handler.NewAuthHandler(auth, logger)
	cbtHandler := handler.NewCBTHandler(cbt, logger)
	var analyticsHandler *handler.AnalyticsHandler
	if analytics != nil {
		analyticsHandler = handler.NewAnalyticsHandler(analytics, logger)
	}
	var cbtAccessHandler *handler.CBTAccessHandler
	if opts.CBTAccess != nil {
		cbtAccessHandler = handler.NewCBTAccessHandler(opts.CBTAccess, logger)
	}
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if opts.Readiness != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := opts.Readiness(ctx); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"status":"unavailable"}`))
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	router.Route("/api/v1/auth", func(router chi.Router) {
		limiter := opts.RateLimiter != nil
		trustProxy := opts.TrustProxy
		if limiter {
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.RegisterRateLimit, defaultInt(opts.LoginRateLimit, 10)), positiveWindow(opts.RegisterRateWindow, positiveWindow(opts.LoginRateWindow, 15*time.Minute)), logger, trustProxy)).Post("/register", authHandler.Register)
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.LoginRateLimit, 10), positiveWindow(opts.LoginRateWindow, 15*time.Minute), logger, trustProxy)).Post("/login", authHandler.Login)
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.ForgotPasswordRateLimit, 5), positiveWindow(opts.ForgotPasswordRateWindow, 1*time.Hour), logger, trustProxy)).Post("/forgot-password", authHandler.ForgotPassword)
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.LoginRateLimit, 10), positiveWindow(opts.LoginRateWindow, 15*time.Minute), logger, trustProxy)).Post("/refresh", authHandler.Refresh)
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.GoogleRateLimit, defaultInt(opts.LoginRateLimit, 10)), positiveWindow(opts.GoogleRateWindow, positiveWindow(opts.LoginRateWindow, 15*time.Minute)), logger, trustProxy)).Post("/google", authHandler.GoogleLogin)
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.LoginRateLimit, 10), positiveWindow(opts.LoginRateWindow, 15*time.Minute), logger, trustProxy)).Post("/verify-2fa", authHandler.Verify2FA)
		} else {
			router.Post("/register", authHandler.Register)
			router.Post("/login", authHandler.Login)
			router.Post("/forgot-password", authHandler.ForgotPassword)
			router.Post("/refresh", authHandler.Refresh)
			router.Post("/google", authHandler.GoogleLogin)
			router.Post("/verify-2fa", authHandler.Verify2FA)
		}
		router.Post("/reset-password", authHandler.ResetPassword)
		router.Post("/verify-email", authHandler.VerifyEmail)
		router.With(middleware.RequireAuth(auth)).Post("/resend-verification", authHandler.ResendVerification)
		router.With(middleware.RequireAuth(auth)).Get("/me", authHandler.CurrentUser)
		router.With(middleware.RequireAuth(auth)).Patch("/me", authHandler.UpdateProfile)
		router.With(middleware.RequireAuth(auth)).Post("/logout", authHandler.Logout)
		router.Group(func(router chi.Router) {
			// Kelola autentikator dua langkah — hanya owner & finance.
			router.Use(middleware.RequireAuth(auth))
			twoFALimit := func(next http.Handler) http.Handler { return next }
			if opts.RateLimiter != nil {
				twoFALimit = middleware.RateLimit(opts.RateLimiter, defaultInt(opts.LoginRateLimit, 10), positiveWindow(opts.LoginRateWindow, 15*time.Minute), logger, trustProxy)
			}
			router.With(twoFALimit).Get("/2fa/setup", authHandler.TwoFactorSetup)
			router.With(twoFALimit).Post("/2fa/enable", authHandler.TwoFactorEnable)
			router.With(twoFALimit).Post("/2fa/disable", authHandler.TwoFactorDisable)
		})
	})
	if payment != nil {
		paymentHandler := handler.NewPaymentHandler(payment, logger)
		if cbtAccessHandler != nil {
			paymentHandler.ConfigureCBTAccess(opts.CBTAccess)
		}
		if opts.SchoolBilling != nil {
			paymentHandler.ConfigureSchoolBilling(opts.SchoolBilling)
		}
		router.With(middleware.OptionalAuth(auth)).Get("/api/v1/packages", paymentHandler.ListPackages)
		// Pembatasan per-IP mencegah penghitungan view katalog di-inflate
		// dengan membuat visitor_key baru terus-menerus.
		if opts.RateLimiter != nil {
			router.With(middleware.RateLimit(opts.RateLimiter, defaultInt(opts.ViewRateLimit, 60), positiveWindow(opts.ViewRateWindow, time.Minute), logger, opts.TrustProxy)).Post("/api/v1/packages/{id}/view", paymentHandler.TrackPackageView)
		} else {
			router.Post("/api/v1/packages/{id}/view", paymentHandler.TrackPackageView)
		}
		router.Post("/api/v1/webhooks/payment", paymentHandler.Webhook)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/packages/mine", paymentHandler.ListMyPackages)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/finance/me", paymentHandler.PricingPolicy)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/packages/{id}/exams", cbtHandler.ListPackageExams)
		router.With(middleware.RequireAuth(auth)).Post("/api/v1/packages/{id}/claim", paymentHandler.ClaimFreePackage)
		router.With(middleware.RequireAuth(auth)).Post("/api/v1/transactions/checkout", paymentHandler.Checkout)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/transactions/mine", paymentHandler.MyTransactions)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/transactions/pending", paymentHandler.PendingTransactions)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/transactions/{id}/invoice.pdf", paymentHandler.InvoicePDF)
		if cbtAccessHandler != nil {
			router.With(middleware.RequireAuth(auth)).Get("/api/v1/teacher/cbt-access/packages", cbtAccessHandler.TeacherPackages)
			router.With(middleware.RequireAuth(auth)).Post("/api/v1/teacher/cbt-access/checkout", cbtAccessHandler.TeacherCheckout)
		}
	}
	if opts.Admin != nil {
		adminHandler := handler.NewAdminHandler(opts.Admin, logger, opts.Metrics)
		adminHandler.ConfigureInfra(opts.DB, opts.Redis)
		router.Get("/api/v1/settings", adminHandler.SiteSettings)
		router.Route("/api/v1/admin", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Group(func(router chi.Router) {
				// Konten & operasional: owner + admin (operator konten).
				router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleAdmin))
				router.Get("/dashboard", adminHandler.Dashboard)
				router.Put("/settings", adminHandler.UpdateSiteSettings)
				router.Get("/packages", adminHandler.Packages)
				router.Post("/packages", adminHandler.CreatePackage)
				router.Post("/packages/bundle", adminHandler.CreatePackageBundle)
				router.Put("/packages/{id}", adminHandler.UpdatePackage)
				router.Delete("/packages/{id}", adminHandler.DeletePackage)
				router.Post("/exams", adminHandler.CreateExam)
				router.Get("/exams", adminHandler.Exams)
				router.Put("/exams/{id}", adminHandler.UpdateExam)
				router.Delete("/exams/{id}", adminHandler.DeleteExam)
				router.Get("/cbt-settings", adminHandler.CBTSettings)
				router.Patch("/cbt-settings/{id}", adminHandler.SetCBTPublish)
				router.Patch("/cbt-settings/{id}/shuffle", adminHandler.SetCBTShuffle)
				router.Patch("/cbt-settings/{id}/screen-lock", adminHandler.SetCBTScreenLock)
				router.Patch("/cbt-settings/{id}/score-release", adminHandler.SetCBTScoreRelease)
				router.Get("/cbt-settings/{id}/participants", adminHandler.CBTParticipants)
				router.Get("/monitoring", adminHandler.Monitoring)
				router.Post("/cbt-settings/{id}/participants/{userExamId}/unlock", adminHandler.ReleaseParticipantScreenLock)
				router.Post("/cbt-settings/{id}/participants/{userExamId}/reset", adminHandler.ResetParticipantScreenLock)
				router.Post("/cbt-settings/{id}/participants/{userExamId}/pause", adminHandler.PauseParticipantExam)
				router.Post("/cbt-settings/{id}/participants/{userExamId}/resume", adminHandler.ResumeParticipantExam)
				router.Post("/cbt-settings/{id}/participants/{userExamId}/reset-device", adminHandler.ResetParticipantDevice)
				router.Get("/cbt-settings/{id}/participants/{userExamId}/result", adminHandler.ParticipantExamResult)
				router.Post("/questions", adminHandler.CreateQuestion)
				router.Get("/questions", adminHandler.Questions)
				router.Put("/questions/{id}", adminHandler.UpdateQuestion)
				router.Delete("/questions/{id}", adminHandler.DeleteQuestion)
				router.Post("/questions/bulk-delete", adminHandler.BulkDeleteQuestions)
				router.Get("/master/{category}", adminHandler.ListMaster)
				router.Post("/master/{category}", adminHandler.CreateMaster)
				router.Put("/master/{category}/{id}", adminHandler.UpdateMaster)
				router.Delete("/master/{category}/{id}", adminHandler.DeleteMaster)
				router.Get("/teachers/verification", adminHandler.TeacherVerifications)
				router.Post("/teachers/{id}/verify", adminHandler.ApproveTeacher)
				router.Post("/teachers/{id}/reject", adminHandler.RejectTeacher)
				router.Post("/teachers/{id}/simpkb/check", adminHandler.CheckTeacherSIMPKB)
				if opts.School != nil {
					schoolAdminHandler := handler.NewSchoolHandler(opts.School, logger)
					router.Get("/school-subscriptions", schoolAdminHandler.ListSubscriptions)
					router.Get("/school-registrations", schoolAdminHandler.ListRegistrations)
					if opts.SchoolBilling != nil {
						schoolBillingAdminHandler := handler.NewSchoolBillingHandler(opts.SchoolBilling, logger)
						router.Get("/school-packages", schoolBillingAdminHandler.AdminPackages)
						router.Post("/school-packages", schoolBillingAdminHandler.AdminCreatePackage)
						router.Put("/school-packages/{id}", schoolBillingAdminHandler.AdminUpdatePackage)
					}
					router.Put("/school-subscriptions/{schoolID}", schoolAdminHandler.SetSubscription)
					router.Patch("/schools/{schoolID}/status", schoolAdminHandler.SetSchoolStatus)
					router.Patch("/schools/{schoolID}/branding-lock", schoolAdminHandler.SetSchoolBrandingLock)
					router.Get("/school-invoices", schoolAdminHandler.ListInvoices)
					router.Get("/school-subscriptions/{schoolID}/history", schoolAdminHandler.ListSubscriptionEvents)
					router.Post("/schools/{schoolID}/invoices", schoolAdminHandler.IssueInvoice)
					router.Post("/school-invoices/{invoiceID}/reconcile", schoolAdminHandler.ReconcileInvoice)
					router.Get("/school-invoices/{invoiceID}/invoice.pdf", schoolAdminHandler.InvoicePDF)
				}
				if cbtAccessHandler != nil {
					router.Get("/cbt-access-settings", cbtAccessHandler.AdminSettings)
					router.Put("/cbt-access-settings", cbtAccessHandler.AdminUpdateSettings)
					router.Get("/cbt-access-packages", cbtAccessHandler.AdminPackages)
					router.Post("/cbt-access-packages", cbtAccessHandler.AdminCreatePackage)
					router.Put("/cbt-access-packages/{id}", cbtAccessHandler.AdminUpdatePackage)
					router.Get("/teachers/cbt-access", cbtAccessHandler.AdminTeacherAccess)
					router.Post("/teachers/{id}/cbt-access/grant", cbtAccessHandler.AdminGrantAccess)
					router.Post("/teachers/{id}/cbt-access/revoke", cbtAccessHandler.AdminRevokeAccess)
				}
			})
			if cbtAccessHandler != nil {
				router.Group(func(router chi.Router) {
					// Verifikasi pembayaran akses CBT: owner, admin, dan finance.
					router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleAdmin, domain.RoleFinance))
					router.Get("/cbt-payments", cbtAccessHandler.AdminPayments)
					router.Post("/cbt-payments/{id}/approve", cbtAccessHandler.AdminApprovePayment)
					router.Post("/cbt-payments/{id}/reject", cbtAccessHandler.AdminRejectPayment)
				})
			}
			router.Group(func(router chi.Router) {
				// Daftar transaksi tanpa data internal lain: owner/admin/finance.
				// Refund hanya owner/finance yang diizinkan.
				router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleAdmin, domain.RoleFinance))
				router.Get("/transactions", adminHandler.Transactions)
			})
			router.Group(func(router chi.Router) {
				router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleFinance))
				router.Post("/transactions/{id}/refund", adminHandler.RefundTransaction)
			})
			router.Group(func(router chi.Router) {
				// Keuangan: owner + finance. Hanya owner yang boleh mengubah kebijakan komisi.
				router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleFinance))
				router.Get("/finance", adminHandler.FinanceDashboard)
				router.Get("/finance/export", adminHandler.FinanceExportCSV)
				router.Post("/finance/teachers/{id}/payout", adminHandler.PayTeacherCommissions)
				router.Patch("/finance/payout-requests/{id}", adminHandler.ReviewPayoutRequest)
			})
			router.Group(func(router chi.Router) {
				// Aksen terbatas milik owner: manajemen user, kebijakan keuangan, audit log.
				router.Use(middleware.RequireRoles(domain.RoleOwner))
				router.Put("/finance/settings", adminHandler.UpdateFinanceSettings)
				router.Put("/finance/users/{id}", adminHandler.UpdateUserFinance)
				router.Get("/users", adminHandler.Users)
				router.Post("/users", adminHandler.CreateUser)
				router.Patch("/users/{id}", adminHandler.UpdateUser)
				router.Delete("/users/{id}", adminHandler.DeleteUser)
				router.Post("/users/{id}/reset-password", adminHandler.ResetPassword)
				router.Get("/audit", adminHandler.AuditLogList)
				if payment != nil {
					// Integrasi pembayaran: hanya owner yang boleh melihat/mengubah
					// credential provider (tersimpan terenkripsi).
					settingsHandler := handler.NewPaymentHandler(payment, logger)
					router.Get("/payment-settings", settingsHandler.PaymentSettings)
					router.Put("/payment-settings", settingsHandler.UpdatePaymentSettings)
				}
				if opts.Email != nil {
					// Konfigurasi email transaksional memuat kredensial provider.
					emailHandler := handler.NewEmailSettingsHandler(opts.Email, logger)
					router.Get("/email-settings", emailHandler.Get)
					router.Put("/email-settings", emailHandler.Update)
					router.Post("/email-settings/test", emailHandler.SendTest)
				}
				if opts.Backup != nil {
					// Backup & restore hanya untuk owner; restore selalu ke
					// database recovery, bukan menimpa database produksi.
					backupHandler := handler.NewBackupHandler(opts.Backup, opts.Admin, logger)
					router.Get("/backups", backupHandler.Status)
					router.Post("/backups", backupHandler.Create)
					router.Post("/backups/restore", backupHandler.Restore)
					router.Get("/backups/{id}/download", backupHandler.Download)
					router.Delete("/backups/{id}", backupHandler.Delete)
					router.Get("/backup-jobs/{id}", backupHandler.Job)
				}
			})
		})
	}
	if opts.School != nil {
		schoolHandler := handler.NewSchoolHandler(opts.School, logger)
		router.Get("/api/v1/school-branding", schoolHandler.PublicBranding)
		// Pendaftaran sekolah mandiri (publik): dibatasi per IP memakai
		// jendela rate limit registrasi agar tidak dapat dibanjiri.
		registrationLimit := func(next http.Handler) http.Handler { return next }
		if opts.RateLimiter != nil {
			registrationLimit = middleware.RateLimit(opts.RateLimiter, defaultInt(opts.RegisterRateLimit, defaultInt(opts.LoginRateLimit, 10)), positiveWindow(opts.RegisterRateWindow, positiveWindow(opts.LoginRateWindow, 15*time.Minute)), logger, opts.TrustProxy)
		}
		router.With(registrationLimit).Post("/api/v1/school-registration", schoolHandler.Register)
		academicYearHandler := handler.NewSchoolAcademicYearHandler(opts.School, logger)
		schoolClassHandler := handler.NewSchoolClassHandler(opts.School, logger)
		schoolSubjectHandler := handler.NewSchoolSubjectHandler(opts.School, logger)
		schoolAssignmentHandler := handler.NewSchoolAssignmentHandler(opts.School, logger)
		schoolImportHandler := handler.NewSchoolImportHandler(opts.School, opts.SchoolImport, logger)
		router.Route("/api/v1/schools", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Get("/", schoolHandler.List)
			if opts.SchoolBilling != nil {
				schoolBillingCatalog := handler.NewSchoolBillingHandler(opts.SchoolBilling, logger)
				router.Get("/packages", schoolBillingCatalog.SchoolPackages)
			}
			router.Group(func(router chi.Router) {
				router.Use(middleware.RequireRoles(domain.RoleOwner, domain.RoleAdmin))
				router.Post("/", schoolHandler.Create)
			})
			router.Route("/{schoolID}", func(router chi.Router) {
				router.Use(middleware.RequireSchoolMembership(opts.School, logger))
				router.Put("/branding", schoolHandler.UpdateBranding)
				router.Put("/question-bank-mode", schoolHandler.SetQuestionBankMode)
				if opts.SchoolBilling != nil {
					schoolBillingHandler := handler.NewSchoolBillingHandler(opts.SchoolBilling, logger)
					router.Get("/billing", schoolBillingHandler.Status)
					router.Get("/billing/orders", schoolBillingHandler.Orders)
					router.Post("/billing/checkout", schoolBillingHandler.Checkout)
				}
				if opts.Attendance != nil {
					attendanceHandler := handler.NewAttendanceHandler(opts.Attendance, logger)
					router.Get("/attendance", attendanceHandler.Sheet)
					router.Put("/attendance", attendanceHandler.Upsert)
					router.Get("/attendance/summary", attendanceHandler.Summary)
					router.Get("/teacher-attendance", attendanceHandler.TeacherSheet)
					router.Put("/teacher-attendance", attendanceHandler.TeacherUpsert)
					router.Get("/teacher-attendance/summary", attendanceHandler.TeacherSummary)
				}
				if opts.TeachingJournal != nil {
					journalHandler := handler.NewTeachingJournalHandler(opts.TeachingJournal, logger)
					router.Get("/journals", journalHandler.SchoolList)
				}
				if opts.LessonSchedule != nil {
					scheduleHandler := handler.NewLessonScheduleHandler(opts.LessonSchedule, logger)
					router.Get("/schedule", scheduleHandler.ClassList)
					router.Get("/schedule/all", scheduleHandler.SchoolList)
					router.Put("/schedule", scheduleHandler.Replace)
				}
				router.Get("/domains", schoolHandler.ListDomains)
				router.Get("/onboarding", schoolHandler.OnboardingStatus)
				router.Post("/domains", schoolHandler.AddDomain)
				router.Delete("/domains/{domainID}", schoolHandler.RemoveDomain)
				router.Get("/academic-years", academicYearHandler.List)
				router.Post("/academic-years", academicYearHandler.Create)
				router.Put("/academic-years/{yearID}/current", academicYearHandler.SetCurrent)
				router.Get("/classes", schoolClassHandler.List)
				router.Post("/classes", schoolClassHandler.Create)
				router.Get("/classes/{classID}/assignments", schoolAssignmentHandler.List)
				router.Post("/classes/{classID}/students", schoolAssignmentHandler.Student)
				router.Post("/classes/{classID}/teachers", schoolAssignmentHandler.Teacher)
				router.Get("/subjects", schoolSubjectHandler.List)
				router.Post("/subjects", schoolSubjectHandler.Create)
				router.Get("/members", schoolHandler.ListMembers)
				router.Patch("/members/{membershipID}/status", schoolHandler.SetMemberStatus)
				router.Get("/audit", schoolHandler.ListAuditLogs)
				router.Post("/members", schoolHandler.AddMember)
				router.Post("/imports/teachers/validate", schoolImportHandler.ValidateTeachers)
				router.Post("/imports/students/validate", schoolImportHandler.ValidateStudents)
				router.Post("/imports/teachers/validate-xlsx", schoolImportHandler.ValidateTeacherWorkbook)
				router.Post("/imports/students/validate-xlsx", schoolImportHandler.ValidateStudentWorkbook)
				if opts.SchoolImport != nil {
					router.Post("/imports/teachers/commit", schoolImportHandler.CommitTeachers)
					router.Post("/imports/students/commit", schoolImportHandler.CommitStudents)
				}
			})
		})
	}
	if opts.EReport != nil {
		eReportHandler := handler.NewEReportHandler(opts.EReport, logger)
		router.Route("/api/v1/schools/{schoolID}/report-periods", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireSchoolMembership(opts.School, logger))
			router.Get("/", eReportHandler.ListPeriods)
			router.Post("/", eReportHandler.CreatePeriod)
		})
	}
	if opts.Document != nil {
		documentHandler := handler.NewEReportDocumentHandler(opts.Document, logger)
		router.Get("/api/v1/documents/verify/{token}", documentHandler.Verify)
		router.Get("/api/v1/documents/{token}.pdf", documentHandler.PDF)
	}
	if opts.EReportCard != nil || opts.EReportGrade != nil || opts.EReportApproval != nil || opts.EReportCommon != nil || opts.Document != nil {
		router.Route("/api/v1/schools/{schoolID}/report-cards", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireSchoolMembership(opts.School, logger))
			if opts.EReportCard != nil {
				cardHandler := handler.NewEReportCardHandler(opts.EReportCard, logger)
				router.Get("/", cardHandler.List)
				router.Post("/generate", cardHandler.Generate)
				router.Get("/summary", cardHandler.GradeSummary)
				router.Get("/cbt-summary", cardHandler.CBTSummary)
				router.Get("/{reportCardID}", cardHandler.Get)
			}
			if opts.EReportGrade != nil {
				gradeHandler := handler.NewEReportGradeHandler(opts.EReportGrade, logger)
				router.Get("/{reportCardID}/grades", gradeHandler.List)
				router.Get("/{reportCardID}/grades/", gradeHandler.List)
				router.Post("/{reportCardID}/grades", gradeHandler.Upsert)
				router.Post("/{reportCardID}/grades/", gradeHandler.Upsert)
			}
			if opts.EReportApproval != nil {
				approvalHandler := handler.NewEReportApprovalHandler(opts.EReportApproval, logger)
				router.Get("/{reportCardID}/approvals", approvalHandler.List)
				router.Get("/{reportCardID}/approvals/", approvalHandler.List)
				router.Post("/{reportCardID}/approvals", approvalHandler.Approve)
				router.Post("/{reportCardID}/approvals/", approvalHandler.Approve)
			}
			if opts.EReportCommon != nil {
				commonHandler := handler.NewEReportCommonHandler(opts.EReportCommon, logger)
				router.Get("/{reportCardID}/attendance", commonHandler.AttendanceList)
				router.Get("/{reportCardID}/extracurriculars", commonHandler.ExtracurricularList)
				router.Get("/{reportCardID}/notes", commonHandler.NoteList)
				router.Put("/{reportCardID}/attendance", commonHandler.Attendance)
				router.Put("/{reportCardID}/extracurriculars", commonHandler.Extracurricular)
				router.Put("/{reportCardID}/notes", commonHandler.Note)
			}
			if opts.Document != nil {
				documentHandler := handler.NewEReportDocumentHandler(opts.Document, logger)
				router.Post("/{reportCardID}/documents", documentHandler.Issue)
				router.Post("/{reportCardID}/documents/", documentHandler.Issue)
			}
		})
	}
	if opts.Media != nil {
		mediaHandler := handler.NewMediaHandler(opts.Media, logger, opts.MediaMaxUploadBytes)
		// Media dipublikasikan dengan ID UUID yang tidak dapat ditebak agar
		// elemen <img>/<video> dapat memuatnya tanpa header Authorization.
		router.Get("/api/v1/media/{id}", mediaHandler.Get)
		router.Group(func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireTeacher)
			router.Post("/api/v1/media", mediaHandler.Upload)
			router.Delete("/api/v1/media/{id}", mediaHandler.Delete)
		})
	}
	if opts.Affiliate != nil {
		affiliateHandler := handler.NewAffiliateHandler(opts.Affiliate, logger)
		router.Route("/api/v1/affiliate", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireAffiliate)
			router.Get("/dashboard", affiliateHandler.Dashboard)
			router.Put("/payout-account", affiliateHandler.UpdatePayoutAccount)
			router.Post("/payout-requests", affiliateHandler.CreatePayoutRequest)
			router.Patch("/payout-requests/{id}/cancel", affiliateHandler.CancelPayoutRequest)
		})
	}
	if opts.Teacher != nil {
		teacherHandler := handler.NewTeacherHandler(opts.Teacher, logger)
		router.Route("/api/v1/teacher", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireTeacher)
			if opts.TeachingJournal != nil {
				journalHandler := handler.NewTeachingJournalHandler(opts.TeachingJournal, logger)
				router.Get("/journal-assignments", journalHandler.Assignments)
				router.Get("/journals", journalHandler.MyList)
				router.Post("/journals", journalHandler.Create)
				router.Patch("/journals/{id}", journalHandler.Update)
				router.Delete("/journals/{id}", journalHandler.Delete)
			}
			if opts.LessonSchedule != nil {
				scheduleHandler := handler.NewLessonScheduleHandler(opts.LessonSchedule, logger)
				router.Get("/schedule", scheduleHandler.Mine)
			}
			router.Get("/dashboard", teacherHandler.Dashboard)
			router.Post("/appeal", teacherHandler.Appeal)
			router.Put("/payout-account", teacherHandler.UpdatePayoutAccount)
			router.Post("/payout-requests", teacherHandler.CreatePayoutRequest)
			router.Patch("/payout-requests/{id}/cancel", teacherHandler.CancelPayoutRequest)
			router.Post("/packages", teacherHandler.CreatePackage)
			router.Post("/packages/bundle", teacherHandler.CreatePackageBundle)
			router.Put("/packages/{id}", teacherHandler.UpdatePackage)
			router.Delete("/packages/{id}", teacherHandler.DeletePackage)
			router.Post("/exams", teacherHandler.CreateExam)
			router.Put("/exams/{id}", teacherHandler.UpdateExam)
			router.Delete("/exams/{id}", teacherHandler.DeleteExam)
			router.Get("/cbt-settings", teacherHandler.CBTSettings)
			router.Patch("/cbt-settings/{id}", teacherHandler.SetCBTPublish)
			router.Patch("/cbt-settings/{id}/shuffle", teacherHandler.SetCBTShuffle)
			router.Patch("/cbt-settings/{id}/screen-lock", teacherHandler.SetCBTScreenLock)
			router.Patch("/cbt-settings/{id}/score-release", teacherHandler.SetCBTScoreRelease)
			router.Get("/cbt-settings/{id}/participants", teacherHandler.CBTParticipants)
			router.Post("/cbt-settings/{id}/participants/{userExamId}/unlock", teacherHandler.ReleaseParticipantScreenLock)
			router.Post("/cbt-settings/{id}/participants/{userExamId}/reset", teacherHandler.ResetParticipantScreenLock)
			router.Post("/cbt-settings/{id}/participants/{userExamId}/pause", teacherHandler.PauseParticipantExam)
			router.Post("/cbt-settings/{id}/participants/{userExamId}/resume", teacherHandler.ResumeParticipantExam)
			router.Post("/cbt-settings/{id}/participants/{userExamId}/reset-device", teacherHandler.ResetParticipantDevice)
			router.Get("/cbt-settings/{id}/participants/{userExamId}/result", teacherHandler.ParticipantExamResult)
			router.Post("/questions", teacherHandler.CreateQuestion)
			router.Put("/questions/{id}", teacherHandler.UpdateQuestion)
			router.Delete("/questions/{id}", teacherHandler.DeleteQuestion)
			router.Post("/questions/bulk-delete", teacherHandler.BulkDeleteQuestions)
			if cbtAccessHandler != nil {
				router.Get("/cbt-access", cbtAccessHandler.TeacherStatus)
				router.Get("/cbt-payments", cbtAccessHandler.TeacherPayments)
				router.Post("/cbt-payments", cbtAccessHandler.TeacherSubmitPayment)
			}
		})
	}
	router.Group(func(router chi.Router) {
		router.Use(middleware.RequireAuth(auth))
		router.Get("/api/v1/cbt/lookup", cbtHandler.LookupCBT)
		router.Get("/api/v1/exams/{id}/start", cbtHandler.StartExam)
		router.Post("/api/v1/cbt/answers/sync", cbtHandler.SyncAnswer)
		router.Post("/api/v1/exams/{id}/submit", cbtHandler.SubmitExam)
		router.Post("/api/v1/cbt/violations", cbtHandler.ReportViolation)
		router.Get("/api/v1/exams/{id}/screen-lock", cbtHandler.GetScreenLock)
		router.Get("/api/v1/exams/{id}/timer", cbtHandler.GetTimer)
		if analyticsHandler != nil {
			router.Get("/api/v1/exams/{id}/result", analyticsHandler.Result)
			router.Get("/api/v1/rankings/global", analyticsHandler.GlobalRanking)
		}
	})
	if opts.Testimonial != nil {
		testimonialHandler := handler.NewTestimonialHandler(opts.Testimonial, logger)
		router.Get("/api/v1/testimonials", testimonialHandler.ListApproved)
		router.With(middleware.RequireAuth(auth)).Post("/api/v1/testimonials", testimonialHandler.Submit)
		router.With(middleware.RequireAuth(auth)).Get("/api/v1/testimonials/mine", testimonialHandler.GetMine)
		router.Route("/api/v1/admin/testimonials", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Use(middleware.RequireAdmin)
			router.Get("/", testimonialHandler.AdminList)
			router.Patch("/{id}", testimonialHandler.AdminUpdateStatus)
			router.Delete("/{id}", testimonialHandler.AdminDelete)
		})
	}
	if opts.Notification != nil {
		notificationHandler := handler.NewNotificationHandler(opts.Notification, logger)
		router.Route("/api/v1/notifications", func(router chi.Router) {
			router.Use(middleware.RequireAuth(auth))
			router.Get("/", notificationHandler.List)
			router.Get("/unread-count", notificationHandler.UnreadCount)
			router.Patch("/{id}/read", notificationHandler.MarkRead)
			router.Patch("/mark-all-read", notificationHandler.MarkAllRead)
		})
	}
	return router
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// timeoutExcept memakai batas waktu lebih panjang untuk unggah/unduh media dan
// backup tanpa melonggarkan batas seluruh endpoint lain.
type timeoutOverride struct {
	prefix  string
	timeout time.Duration
}

func timeoutExcept(defaultTimeout time.Duration, overrides ...timeoutOverride) func(http.Handler) http.Handler {
	defaultMiddleware := chimiddleware.Timeout(defaultTimeout)
	compiled := make([]struct {
		prefix  string
		handler func(http.Handler) http.Handler
	}, 0, len(overrides))
	for _, override := range overrides {
		compiled = append(compiled, struct {
			prefix  string
			handler func(http.Handler) http.Handler
		}{prefix: override.prefix, handler: chimiddleware.Timeout(override.timeout)})
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, item := range compiled {
				if strings.HasPrefix(r.URL.Path, item.prefix) {
					item.handler(next).ServeHTTP(w, r)
					return
				}
			}
			defaultMiddleware(next).ServeHTTP(w, r)
		})
	}
}

func defaultInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func positiveWindow(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}
	return value
}

func cors(allowedOrigins string) func(http.Handler) http.Handler {
	// Support comma-separated list of allowed origins
	allowed := map[string]bool{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			allowed[origin] = true
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Device-ID, X-CBT-Token")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Max-Age", "600")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
