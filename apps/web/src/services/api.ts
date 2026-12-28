import axios, { AxiosError } from "axios";

const TOKEN_KEY = "tka_access_token";
const LEGACY_TOKEN_KEY = "tka_token";
const USER_KEY = "tka_current_user";
export const SESSION_INVALID_EVENT = "tka:session-invalid";

export type ScoreCategory = { id:string; nama:string; min_score:number; tone:string; is_passing:boolean; sort_order:number };
export type PassingMode = "manual" | "category";

// Dipakai hanya jika API belum mengirim daftar kategori (kompatibilitas mundur).
const FALLBACK_SCORE_CATEGORIES: ScoreCategory[] = [
  { id: "", nama: "Istimewa", min_score: 95, tone: "passed", is_passing: false, sort_order: 4 },
  { id: "", nama: "Baik", min_score: 76.67, tone: "passed", is_passing: true, sort_order: 3 },
  { id: "", nama: "Memadai", min_score: 50, tone: "warn", is_passing: false, sort_order: 2 },
  { id: "", nama: "Kurang", min_score: 0, tone: "failed", is_passing: false, sort_order: 1 },
];

export function scoreCategory(score: number, categories?: ScoreCategory[]): { label: string; tone: string } {
  const list = (categories?.length ? categories : FALLBACK_SCORE_CATEGORIES).slice().sort((a, b) => b.min_score - a.min_score);
  const match = list.find((item) => score >= item.min_score);
  if (match) return { label: match.nama, tone: match.tone };
  const lowest = list[list.length - 1];
  return { label: lowest?.nama ?? "Kurang", tone: lowest?.tone ?? "failed" };
}

export function passingScoreFromCategories(categories?: ScoreCategory[]): number {
  const list = categories?.length ? categories : FALLBACK_SCORE_CATEGORIES;
  return list.find((item) => item.is_passing)?.min_score ?? 0;
}
let accessToken: string | null = null;

declare module "axios" {
  export interface InternalAxiosRequestConfig {
    _retried?: boolean;
  }
}

let refreshPromise: Promise<boolean> | null = null;

// Koordinasi refresh lintas tab agar token sekali-pakai tidak dikonsumsi dua kali.
function broadcastRefreshed(token: string, user: User) {
  if (typeof window === "undefined" || typeof BroadcastChannel === "undefined") return;
  try { const bc = new BroadcastChannel("tka_auth_refresh"); bc.postMessage({ token, user }); bc.close(); } catch { /* ignore */ }
}
if (typeof window !== "undefined" && typeof BroadcastChannel !== "undefined") {
  try {
    const bc = new BroadcastChannel("tka_auth_refresh");
    bc.onmessage = (ev) => {
      const data = ev.data as { token?: string; user?: User } | null;
      if (data?.token) tokenStore.set(data.token, data.user);
    };
  } catch { /* ignore */ }
}

async function tryRefreshSession(): Promise<boolean> {
  const lockKey = "tka_refresh_lock";
  const beforeToken = accessToken;
  const lock = localStorage.getItem(lockKey);
  const now = Date.now();
  if (lock && Number(lock) > now) {
    // Tab lain sedang refresh: tunggu hingga lock habis atau token berubah.
    const deadline = Number(lock);
    while (Date.now() < deadline) {
      if (accessToken && accessToken !== beforeToken) return true;
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
    // Setelah menunggu, jika token diperbarui tab lain, sukses.
    if (accessToken && accessToken !== beforeToken) return true;
    // Jika tidak, lock mungkin kedaluwarsa; coba refresh sendiri di bawah.
  }
  // Acquire lock (best effort).
  const acquired = !localStorage.getItem(lockKey) || Number(localStorage.getItem(lockKey)) <= Date.now();
  if (acquired) {
    localStorage.setItem(lockKey, String(Date.now() + 5000));
  }
  try {
    for (let attempt = 0; attempt < 3; attempt++) {
      try {
        const response = (await axios.post<LoginResponse>(`${http.defaults.baseURL}/auth/refresh`, {}, { headers: { "Content-Type": "application/json", Accept: "application/json" }, timeout: 10_000, withCredentials: true })).data;
        if (!response.access_token) return false;
        tokenStore.set(response.access_token, response.user);
        broadcastRefreshed(response.access_token, response.user);
        return true;
      } catch (reason) {
        console.error("refresh attempt failed", reason);
        if (attempt < 2) await new Promise((resolve) => setTimeout(resolve, 400));
      }
    }
    await new Promise((resolve) => setTimeout(resolve, 300));
    if (accessToken && accessToken !== beforeToken) return true;
    return false;
  } finally {
    if (acquired) localStorage.removeItem(lockKey);
  }
}

function expireSession(message: string) {
  console.warn("expireSession", message);
  tokenStore.clear();
  window.dispatchEvent(new CustomEvent(SESSION_INVALID_EVENT, { detail: message }));
  const path = window.location.pathname;
  const isExamPage = path.includes("/cbt/") || path.includes("/exam/");
  if (!isExamPage && !path.endsWith("/login")) window.location.replace("/login?reason=session-expired");
}

export class APIError extends Error {
  constructor(message: string, public status?: number, public code?: string, public networkError = false, public payload?: unknown) {
    super(message);
    this.name = "APIError";
  }
}

export const http = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1",
  timeout: 10_000,
  withCredentials: true,
  headers: { "Content-Type": "application/json", Accept: "application/json" },
});

function getDeviceID(): string {
  if (typeof window === "undefined") return "";
  let id = localStorage.getItem("tka_device_id");
  if (!id) { id = (typeof crypto !== "undefined" && crypto.randomUUID) ? crypto.randomUUID() : Math.random().toString(36).slice(2); localStorage.setItem("tka_device_id", id); }
  return id;
}
http.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    const token = accessToken;
    if (token) config.headers.Authorization = `Bearer ${token}`;
    const deviceID = getDeviceID();
    if (deviceID) config.headers["X-Device-ID"] = deviceID;
  }
  return config;
});

http.interceptors.response.use(
  (response) => response,
  (reason: AxiosError<{ error?: string; message?: string; code?: string }>) => {
    const status = reason.response?.status;
    const body = reason.response?.data;
    const networkError = !reason.response;
    const message = body?.message ?? body?.error ?? (networkError ? "Tidak dapat terhubung ke server." : "Permintaan gagal.");
    const requestPath = reason.config?.url ?? "";
    const isPreAuthRequest = ["/auth/login", "/auth/register", "/auth/google", "/auth/verify-2fa"].some((path) => requestPath.endsWith(path));
    const isRefreshRequest = requestPath.endsWith("/auth/refresh");
    const originalRequest = reason.config;
    if (status === 401 && !isPreAuthRequest && !isRefreshRequest && originalRequest && typeof window !== "undefined") {
      if (!originalRequest._retried) {
        originalRequest._retried = true;
        refreshPromise ??= tryRefreshSession().finally(() => { refreshPromise = null; });
        return refreshPromise.then((ok) => {
          if (!ok) {
            expireSession(message);
            throw new APIError(message, status, body?.code, networkError);
          }
          return http.request(originalRequest);
        });
      }
      if (!refreshPromise) expireSession(message);
    }
    return Promise.reject(new APIError(message, status, body?.code, networkError, body));
  },
);

export type User = { id: string; email: string; name: string; birth_date: string; phone: string; role: "student" | "teacher" | "admin" | "owner" | "finance" | "affiliate"; referral_code?: string; school_level: "SD" | "SMP" | "SMA" | "SMK"; totp_enabled?: boolean; teacher_ktp?: string; teacher_verification_status?: "pending" | "approved" | "rejected"; teacher_rejection_reason?: string; teacher_appeal_image?: string; email_verified?: boolean; created_at: string; updated_at: string };
export type Status = "active" | "inactive";
export type LoginResponse = { access_token?: string; token_type?: "Bearer"; expires_in?: number; refresh_token?: string; refresh_expires_in?: number; user: User; requires_2fa?: boolean; mfa_token?: string };
export type QuestionOption = { key: string; content: string; image_url?: string };
export type QuestionMedia = { question_audio_url?: string; question_video_url?: string; explanation_video_url?: string };
export type MediaKind = "image" | "audio" | "video";
export type MediaAsset = { id: string; kind: MediaKind; mime_type: string; size_bytes: number; original_name?: string; url: string; created_at: string };
export type QuestionType = "single_choice" | "multiple_choice" | "category" | "essay";
export type PresentationType = "single" | "group";
export type TKAQuestionFields = { question_type: QuestionType; presentation_type: PresentationType; group_code: string; stimulus_text: string; question_image_url: string; stimulus_image_url: string; question_audio_url?: string; question_video_url?: string; explanation_video_url?: string; category_labels: string[] };
export type ExamQuestion = { id: string; subject_name: string; chapter_name?: string; content_text: string; options: QuestionOption[] } & TKAQuestionFields;
export type ExamResultQuestion = { id: string; question_type: string; presentation_type: string; question_image_url?: string; question_audio_url?: string; question_video_url?: string; stimulus_image_url?: string; correct_answer: string; score_weight: number };
export type ExamStartResponse = { user_exam_id: string; exam_id: string; title: string; status: "ongoing"; server_time: string; started_at: string; ends_at: string; remaining_seconds: number; duration_minutes: number; remaining_tokens?: number; exam_type?: string; screen_lock_enabled?: boolean; paused?: boolean; paused_at?: string; answers?: Record<string, string>; questions: ExamQuestion[] };
export type SyncAnswerResponse = { saved: boolean; synced_at: string; remaining_seconds: number };
export type ExamTimerStatus = { user_exam_id: string; remaining_seconds: number; paused: boolean; paused_at?: string; server_time: string; expires_at: string };
export type MonitoringData = Record<string, number | string>;
export type MonitoringResponse = { monitoring: MonitoringData };
export type ScreenLockResponse = { user_exam_id: string; locked: boolean; enforced: boolean; lock_seconds: number; unlock_until?: string; violation_count: number; last_violation_at?: string; server_time: string };
export type SubmitExamResponse = { user_exam_id: string; exam_id: string; status: "submitted"; finished_at: string; total_score: number; passing_score: number; passed: boolean };
export type Package = { id: string; title: string; kode: string; description: string; price: number; validity_days: number; status: Status; jenjang: string; exam_type: "sell" | "cbt"; publisher_email?: string; sales_count:number; view_count:number; exam_count:number; question_count:number; created_at: string };
export type HeroSlide = { id:string; image_data_url:string; title:string };
export type YouTubeVideo = { id:string; title:string; url:string };
export type SiteSettings = { platform_name:string; platform_tagline:string; logo_data_url:string; favicon_data_url:string; support_email:string; help_content:string; whatsapp:string; support_phone:string; business_address:string; instagram_url:string; youtube_url:string; youtube_videos:YouTubeVideo[]; hero_interval_ms:number; catalog_interval_ms:number; default_package_validity_days:number; default_exam_duration_minutes:number; default_exam_total_questions:number; default_passing_score:number; minimum_sell_package_price:number; hero_slides:HeroSlide[]; score_categories:ScoreCategory[]; updated_at?:string };
export type OwnedPackage = Package & { expired_at: string; paid_at: string };
export type PackageExam = {
  id: string;
  package_id: string;
  title: string;
  duration_minutes: number;
  total_questions: number;
  passing_score: number;
  passing_mode?: PassingMode;
  scoring_method: string;
  publish_pembahasan: boolean;
  score_release?: string;
  score_released?: boolean;
  review_available?: boolean;
  exam_type: "sell" | "cbt";
  user_exam_id?: string;
  total_score?: number;
  finished_at?: string;
};
export type Transaction = { id: string; user_id: string; package_id: string; invoice_number: string; amount: number; payment_status: "pending" | "paid" | "failed" | "expired" | "refund_pending" | "refunded"; payment_method?: string; payment_url?: string; expires_at?: string; paid_at?: string; created_at: string };
export type AppNotification = { id: string; user_id: string; title: string; body: string; link?: string; read_at?: string; created_at: string };
export type MyTransaction = { id: string; invoice_number: string; package_id: string; package_title: string; amount: number; status: string; payment_method?: string; payment_url?: string; expires_at?: string; paid_at?: string; created_at: string };
export type PendingTransaction = { id: string; invoice_number: string; package_title: string; amount: number; payment_method?: string; payment_url: string; expires_at?: string };
export type CheckoutResponse = { transaction: Transaction; payment_url: string; expires_at: string };
export type UserPricingPolicy = { discount_percent: number; account_active: boolean };
export type SubjectResult = { subject_name: string; correct_answers: number; wrong_answers: number; unanswered: number; total_questions: number; score: number };
export type ChapterResult = { chapter_name: string; correct_answers: number; wrong_answers: number; unanswered: number; total_questions: number; score: number };
export type AnswerReview = { question_id: string; subject_name: string; chapter_name?: string; content_text: string; question_type: "single_choice" | "multiple_choice" | "category" | "essay"; presentation_type: "single" | "group"; group_code?: string; stimulus_text?: string; question_image_url?: string; stimulus_image_url?: string; question_audio_url?: string; question_video_url?: string; category_labels?: string[]; options: QuestionOption[]; selected_option?: string; correct_answer: string; is_correct: boolean; score_weight: number; explanation_text: string; explanation_video_url?: string };
export type ExamResult = { user_exam_id: string; exam_id: string; title: string; status: "submitted"; scoring_method: "standard" | "irt_2pl"; started_at: string; finished_at: string; total_score: number; passing_score: number; passed: boolean; correct_answers: number; wrong_answers: number; unanswered: number; subjects: SubjectResult[]; chapters: ChapterResult[]; review_available: boolean; review: AnswerReview[] };
export type GlobalRanking = { rank: number; display_name: string; school_level: User["school_level"]; score: number; best_percentile: number; duration_seconds: number; finished_at: string; is_current_user: boolean; exams_done: number };
export type AdminOverview = { total_users: number; total_students: number; total_packages: number; total_exams: number; total_transactions: number; paid_transactions: number };
export type FinanceSettings = { platform_commission_percent:number; default_discount_percent:number; tax_percent:number; minimum_payout:number; payout_cycle:"weekly"|"monthly"|"manual"; auto_payout:boolean; teacher_upload_fee:number; teacher_sales_bonus_percent:number; affiliate_rate_percent:number; commission_hold_days:number; updated_at?:string };
export type UserFinanceProfile = { user_id:string; email:string; name:string; role:User["role"]; commission_percent?:number|null; discount_percent?:number|null; effective_commission_percent:number; effective_discount_percent:number; account_status:"active"|"hold"; notes:string; total_spend:number; gross_revenue:number; transaction_count:number; updated_at:string };
export type FinanceOverview = { gross_revenue:number; pending_revenue:number; platform_commission:number; estimated_payouts:number; paid_transactions:number };
export type TeacherCommission = { id:string; teacher_id:string; teacher_email:string; package_id:string; package_title:string; invoice_number?:string; kind:"upload_fee"|"sales_bonus"|"refund_reversal"|"referral_bonus"|"referral_reversal"; base_amount:number; rate_percent:number; amount:number; status:"pending"|"available"|"paid"|"cancelled"; available_at:string; paid_at?:string; payout_reference?:string; created_at:string };
export type TeacherPayout = { id:string; teacher_id:string; teacher_email:string; amount:number; reference:string; paid_at:string };
export type TeacherPayoutAccount = { teacher_id:string; method:"bank_transfer"|"e_wallet"|""; provider:string; account_number:string; account_holder_name:string; phone:string; updated_at?:string };
export type TeacherWithdrawalRequest = { id:string; teacher_id:string; teacher_email:string; amount:number; status:"submitted"|"approved"|"rejected"|"cancelled"|"paid"; payout_method:"bank_transfer"|"e_wallet"; provider:string; account_number:string; account_holder_name:string; phone:string; admin_note:string; transfer_reference:string; proof_url:string; submitted_at:string; reviewed_at?:string; paid_at?:string; updated_at:string };
export type TeacherCommissionSummary = { upload_fees:number; sales_bonus:number; held:number; available:number; paid:number };
export type FinanceDashboardData = { overview:FinanceOverview; settings:FinanceSettings; users:UserFinanceProfile[]; commissions:TeacherCommission[]; payouts:TeacherPayout[]; payout_accounts:TeacherPayoutAccount[]; payout_requests:TeacherWithdrawalRequest[]; commission_summary:TeacherCommissionSummary };
export type AdminExam = { id: string; package_id: string; title: string; package_title: string; mapel_id: string; tahun_ajaran_id: string; duration_minutes: number; total_questions: number; passing_score: number; passing_mode: PassingMode; status: Status; publish_pembahasan: boolean; shuffle_questions: boolean; shuffle_options: boolean; created_at: string };
export type AdminTransaction = { id: string; invoice_number: string; user_email: string; package_title: string; amount: number; status: string; created_at: string };
export type AdminPackage = { id: string; title: string; kode: string; description: string; price: number; validity_days: number; status: Status; jenjang: string; exam_type: "sell" | "cbt"; cbt_token?: string; start_date?: string; end_date?: string; kategori_id?: string; kategori_name?: string; kelas_id?: string; kelas_name?: string; publisher_email?: string; sales_count:number; view_count:number; created_at: string };
export type AdminQuestion = { id: string; exam_id: string; exam_title: string; subject_name: string; chapter_name: string; content_text: string; options: QuestionOption[]; correct_answer: string; score_weight: number; explanation_text: string; status: Status } & TKAQuestionFields;
export type Testimonial = { id: string; user_id: string; user_email: string; user_name: string; quote: string; status: "pending" | "approved" | "rejected"; created_at: string; updated_at: string };
export type MasterItem = { id: string; nama: string };
export type MasterCategory = "mapel" | "jenjang" | "tahun-ajaran" | "kategori" | "kelas" | "bab-pelajaran";
export type AuditLog = { id: string; actor_id: string; actor_email: string; action: string; entity_type: string; entity_id: string; detail: Record<string, unknown>; created_at: string };
export type SchoolAuditLog = Omit<AuditLog, "detail"> & { school_id: string; detail: unknown };
export type AdminPage<T> = { items: T[]; page: number; count: number; total: number };
export type TeacherVerification = { id: string; email: string; name: string; teacher_ktp: string; school_level: User["school_level"]; status: "pending" | "rejected"; rejection_reason: string; appeal_image: string; simpkb_status: "pending" | "checking" | "found" | "not_found" | "error"; simpkb_image: string; created_at: string; updated_at: string };
export type UserRoleSummary = { total: number; students: number; teachers: number; admins: number };
export type AdminUsersPage = AdminPage<User> & { summary: UserRoleSummary };
export type AdminPackagesPage = AdminPage<AdminPackage> & { counts: { active: number; inactive: number; active_teacher: number; inactive_teacher: number } };
export type CBTLookupExam = { exam_id: string; title: string; duration_minutes: number; total_questions: number; passing_score: number; submitted: boolean; publish_pembahasan: boolean; score_release?: string; score_released?: boolean; review_available?: boolean; user_exam_id?: string };
export type CBTLookupPackage = { id: string; title: string; kode: string; jenjang: string; price: number; exams: CBTLookupExam[] };
export type CBTPublishSetting = { exam_id: string; package_id: string; package_title: string; package_kode: string; jenjang: string; exam_title: string; duration_minutes: number; total_questions: number; passing_score: number; passing_mode: PassingMode; shuffle_questions: boolean; shuffle_options: boolean; publish_pembahasan: boolean; score_release: string; screen_lock_enabled: boolean; screen_lock_seconds: number; participated: number; publisher_email: string };
export type CBTParticipant = { user_exam_id: string; user_id: string; name: string; email: string; school_level: string; status: "ongoing" | "submitted"; started_at?: string; finished_at?: string; total_questions: number; current_question?: number; total_score: number; passing_score: number; passed: boolean; screen_locked?: boolean; lock_until?: string; lock_count?: number; last_lock_at?: string; paused_at?: string; paused_seconds?: number; paused?: boolean };
export type AdminDashboardData = { overview: AdminOverview; levels: string[]; jenjangs: MasterItem[]; mapels: MasterItem[]; academic_years: MasterItem[]; kategoris: MasterItem[]; kelas: MasterItem[]; users: User[]; packages: AdminPackage[]; exams: AdminExam[]; transactions: AdminTransaction[]; questions: AdminQuestion[] };
export type TeacherOverview = { total_packages: number; total_exams: number; total_questions: number; total_sales: number; total_revenue: number };
export type TeacherDashboardData = { overview: TeacherOverview; levels: string[]; mapels: MasterItem[]; academic_years: MasterItem[]; kategoris: MasterItem[]; kelas: MasterItem[]; packages: AdminPackage[]; exams: AdminExam[]; questions: AdminQuestion[]; transactions: AdminTransaction[]; finance_settings:FinanceSettings; commission_summary:TeacherCommissionSummary; commissions:TeacherCommission[]; payouts:TeacherPayout[]; payout_account:TeacherPayoutAccount; payout_requests:TeacherWithdrawalRequest[] };
export type AffiliateReferral = { user_id:string; email:string; name:string; referred_at:string; first_purchase_at?:string; commission_id?:string; commission_amount?:number };
export type AffiliateDashboardData = { referral_code:string; referral_link:string; payout_account:TeacherPayoutAccount; referrals:AffiliateReferral[]; commissions:TeacherCommission[]; commission_summary:TeacherCommissionSummary; payouts:TeacherPayout[]; payout_requests:TeacherWithdrawalRequest[]; finance_settings:FinanceSettings };
export type ExamEntry = { title: string; mapel_id: string; tahun_ajaran_id: string; duration_minutes: number; total_questions: number; passing_score: number; passing_mode: PassingMode; status: Status; shuffle_questions: boolean; shuffle_options: boolean };
export type QuestionEntry = { subject_name: string; chapter_name: string; content_text: string; options: QuestionOption[]; correct_answer: string; score_weight: number; explanation_text: string; status: Status } & TKAQuestionFields;
export type PackageEntry = { title: string; kode: string; description: string; price: number; validity_days: number; status: Status; jenjang: string; exam_type: "sell" | "cbt"; cbt_token?: string; start_date?: string; end_date?: string; kategori_id: string; kelas_id: string };
export type PackageBundleCreate = { package: PackageEntry; exam?: ExamEntry; questions?: QuestionEntry[] };
export type EmailSettingsInput = { enabled: boolean; provider: "resend" | "smtp"; from_email: string; from_name: string; resend_api_key?: string; smtp_host?: string; smtp_port?: string; smtp_username?: string; smtp_password?: string };
export type EmailSettings = { enabled: boolean; provider: "resend" | "smtp"; from_email: string; from_name: string; resend_api_key_configured: boolean; resend_api_key_masked?: string; smtp_host: string; smtp_port: string; smtp_username: string; smtp_password_configured: boolean; smtp_password_masked?: string; updated_at: string };

export type BackupArtifact = {
  id: string;
  created_at: string;
  size_bytes: number;
  sha256: string;
  include_media: boolean;
  include_config: boolean;
  include_secrets: boolean;
};
export type BackupRestoreResult = {
  recovery_database: string;
  tables: Record<string, number>;
  duration_seconds: number;
  uploaded_backup_id: string;
  backup_created_at: string;
  media_files: number;
  config_files: number;
};
export type BackupJob = {
  id: string;
  kind: string;
  status: string;
  error?: string;
  backup?: BackupArtifact;
  restore?: BackupRestoreResult;
  started_at: string;
  finished_at?: string;
};
export type BackupStatus = {
  available: boolean;
  reason?: string;
  retention: number;
  backup_dir_size_bytes: number;
  last_backup?: BackupArtifact;
  backups: BackupArtifact[];
};
export type BackupCreateInput = { include_media: boolean; include_config: boolean; include_secrets: boolean };
export type PaymentSettingsInput = { provider?: string; merchant_code?: string; secret_key?: string; webhook_token?: string; base_url?: string; callback_url?: string; success_redirect_url?: string; failure_redirect_url?: string; payment_environment?: string };
export type PaymentSettings = { provider: string; environment: string; payment_environment: string; merchant_code: string; secret_key_configured: boolean; secret_key_masked?: string; webhook_token_configured: boolean; webhook_token_masked?: string; base_url: string; callback_url: string; success_redirect_url: string; failure_redirect_url: string; updated_at: string };

export type CBTAccessMode = "free" | "trial_then_paid" | "paid";
export type CBTAccessSettings = { access_mode: CBTAccessMode; price_amount: number; currency: string; validity_days: number; free_quota: number; free_quota_reset: "never" | "yearly"; payment_mode: "manual" | "gateway"; payment_instructions: string; contact_info: string; lock_scope: "create_new_cbt" | "all_cbt_features"; allow_manage_existing: boolean; grace_days: number; require_verified_teacher: boolean; updated_at: string };
export type TeacherCBTEntitlement = { user_id: string; status: "trial_available" | "trial_used" | "active" | "expired" | "pending" | "blocked"; free_quota_used: number; daily_student_limit: number; total_student_limit: number; active_cbt_limit: number; daily_creation_limit: number; active_from?: string; active_until?: string; source?: "free" | "trial" | "payment" | "admin_grant"; created_at: string; updated_at: string };
export type TeacherCBTPayment = { id: string; user_id: string; user_email?: string; user_name?: string; amount: number; currency: string; proof_image?: string; note: string; status: "pending" | "approved" | "rejected" | "cancelled"; period_start?: string; period_end?: string; reviewed_by?: string; reviewed_at?: string; rejection_reason: string; created_at: string; updated_at: string; package_id?: string; package_name?: string; invoice_number?: string; payment_url?: string; expires_at?: string };
export type CBTAccessStatus = { settings: CBTAccessSettings; entitlement: TeacherCBTEntitlement; can_create_cbt: boolean; reason: string; message: string; pending_payment?: TeacherCBTPayment };
export type CBTAccessPackage = { id: string; name: string; description: string; package_kind: "base" | "addon"; price_amount: number; currency: string; validity_days: number; daily_student_limit: number; total_student_limit: number; active_cbt_limit: number; daily_creation_limit: number; sort_order: number; active: boolean };
export type CBTAccessPackageInput = Omit<CBTAccessPackage, "id">;
export type TeacherCBTAccessRow = { user_id: string; email: string; name: string; verification_status: string; entitlement: TeacherCBTEntitlement; can_create_cbt: boolean; reason: string; message: string; has_pending_payment: boolean };
export type CBTPaymentInput = { proof_image: string; note: string };
export type CBTPaymentReviewInput = { period_start?: string; period_end?: string; note?: string; reason?: string };
export type School = { id: string; name: string; slug?: string; status?: string; question_bank_tenant_only?: boolean; branding_locked?: boolean; npsn: string; address: string; phone: string; email: string; logo_url: string; primary_color: string; is_student?: boolean; membership_roles?: ("operator" | "principal" | "teacher" | "student")[]; created_at: string; updated_at: string };
export type SchoolBrandingInput = { name: string; slug: string; logo_url: string; primary_color: string };
export type SchoolDomain = { id: string; school_id: string; domain: string; created_at: string };
export type PublicSchoolBranding = { id: string; name: string; slug: string; logo_url: string; primary_color: string; matched_by: string };
export type SchoolOnboarding = { steps: { key: string; label: string; done: boolean; count: number }[]; completed: number; total: number };
export type SchoolAcademicYear = { id: string; school_id: string; name: string; starts_on: string; ends_on: string; is_current: boolean; created_at: string };
export type SchoolAcademicYearInput = Pick<SchoolAcademicYear, "name" | "starts_on" | "ends_on" | "is_current">;
export type SchoolClass = { id: string; school_id: string; academic_year_id: string; name: string; grade_level: string; created_at: string };
export type SchoolClassInput = Pick<SchoolClass, "academic_year_id" | "name" | "grade_level">;
export type SchoolSubject = { id: string; school_id: string; code: string; name: string; is_active: boolean; created_at: string };
export type SchoolSubjectInput = Pick<SchoolSubject, "code" | "name">;
export type SchoolMember = { id: string; user_id: string; role: "operator" | "principal" | "teacher" | "student"; status: string; name?: string; email?: string };
export type SchoolSubscription = { school_id: string; school_name: string; status: string; branding_locked?: boolean; configured: boolean; plan_name: string; student_limit: number; teacher_limit: number; expires_at: string | null; students: number; teachers: number };
export type SchoolRegistrationEntry = { school_id: string; school_name: string; npsn: string; slug: string; address: string; phone: string; school_email: string; school_level: string; status: string; created_at: string; operator_id: string; operator_name: string; operator_email: string; operator_phone: string; students: number; teachers: number; subscription_configured: boolean };
export type SchoolPackage = { id: string; name: string; description: string; price_amount: number; currency: string; validity_days: number; student_limit: number; teacher_limit: number; package_kind: "base" | "addon"; active: boolean; sort_order: number; created_at: string; updated_at: string };
export type SchoolPackageInput = { name: string; description: string; price_amount: number; currency: string; validity_days: number; student_limit: number; teacher_limit: number; package_kind?: string; active?: boolean; sort_order: number };
export type SchoolBillingStatus = { school_id: string; school_status: string; plan_name: string; student_limit: number; teacher_limit: number; expires_at: string | null; students: number; teachers: number; active: boolean };
export type SchoolOrder = { id: string; school_id: string; package_id?: string; package_name: string; package_kind: "base" | "addon"; invoice_number: string; amount: number; currency: string; validity_days: number; status: "pending" | "paid" | "cancelled" | "expired"; payment_url?: string; expires_at?: string | null; paid_at?: string | null; period_start?: string | null; period_end?: string | null; created_at: string };
export type AttendanceStatus = "present" | "sick" | "permission" | "absent";
export type AttendanceEntry = { student_user_id: string; name: string; email?: string; status: AttendanceStatus | ""; note: string };
export type AttendanceSheet = { class_id: string; date: string; entries: AttendanceEntry[] };
export type AttendanceSummaryRow = { student_user_id: string; name: string; present: number; sick: number; permission: number; absent: number; recorded: number };
export type ClassAssignmentOption = { class_id: string; class_name: string; school_id: string; school_name: string; subject_id: string; subject_name: string };
export type TeachingJournal = { id: string; class_id: string; class_name: string; subject_id: string; subject_name: string; teacher_user_id: string; teacher_name?: string; lesson_date: string; period_start: number; period_count: number; material: string; activity: string; note: string; absent_students: number; created_at: string };
export type TeachingJournalInput = { class_id: string; subject_id: string; lesson_date: string; period_start: number; period_count: number; material: string; activity: string; note: string };
export type LessonSlot = { id: string; class_id: string; class_name: string; subject_id: string; subject_name: string; teacher_user_id: string; teacher_name: string; day_of_week: number; period_start: number; period_count: number; room: string; note: string };
export type LessonSlotInput = { subject_id: string; teacher_user_id: string; day_of_week: number; period_start: number; period_count: number; room: string; note: string };
export type TeacherAttendanceEntry = { teacher_user_id: string; name: string; role: string; status: AttendanceStatus | ""; note: string };
export type TeacherAttendanceSummaryRow = { teacher_user_id: string; name: string; present: number; sick: number; permission: number; absent: number; recorded: number };
export type SchoolSubscriptionInput = { plan_name: string; student_limit: number; teacher_limit: number; expires_at: string };
export type SchoolSubscriptionEvent = { id: string; school_id: string; action: "configured" | "removed"; plan_name: string; student_limit: number | null; teacher_limit: number | null; expires_at: string | null; changed_at: string };
export type SchoolInvoice = { id: string; school_id: string; school_name: string; invoice_number: string; plan_name: string; student_limit: number; teacher_limit: number; amount_idr: number; period_end: string; status: "issued" | "paid" | "void"; payment_reference: string; note: string; issued_at: string; reconciled_at?: string | null };
export type ClassAssignments = {
  students: { id: string; user_id: string; name: string; email: string; status: string }[];
  teachers: { id: string; user_id: string; name: string; email: string; subject_id: string; subject_name: string }[];
};
export type ReportPeriod = { id: string; school_id: string; academic_year_id: string; name: string; semester: "ganjil" | "genap"; status: string; starts_on?: string; ends_on?: string };
export type ReportGradeSummary = { period_id: string; period_name: string; class_id: string; class_name: string; subject_id: string; subject_name: string; teacher_id: string; teacher_name: string; count: number; average_score: number };
export type SchoolCBTSummary = { period: string; exam_id: string; exam_name: string; class_id: string; class_name: string; subject_id: string; subject_name: string; teacher_id: string; teacher_name: string; count: number; average_score: number };
export type ReportCardSummary = { id: string; report_period_id: string; period_name: string; semester: string; student_id: string; student_name: string; nisn?: string; class_id: string; class_name: string; status: string; created_at: string; updated_at: string; editable_subjects: { id: string; name: string }[]; can_edit_components: boolean; can_approve_teacher: boolean; can_approve_principal: boolean; can_issue_document: boolean };
export type ReportGrade = { id: string; report_card_id: string; subject_id: string; subject_name: string; teacher_id: string; score?: number; predicate: string; description: string; updated_at: string };
export type ReportAttendance = { report_card_id: string; sick_days: number; permission_days: number; absent_days: number; note: string; updated_at: string };
export type ReportExtracurricular = { id: string; report_card_id: string; name: string; predicate: string; description: string; updated_at: string };
export type ReportNote = { id: string; report_card_id: string; note_type: string; content: string; author_id: string; updated_at: string };
export type ReportApproval = { id: string; report_card_id: string; approver_id: string; role: string; status: string; comment: string; approved_at?: string };
export type IssuedReportDocument = { id: string; report_card_id?: string; document_type: string; document_number: string; title: string; barcode_token: string; content_hash: string; school_level: string; issued_at: string };
export type TeacherImportRecord = { row: number; name: string; email: string; phone: string; nip: string; nuptk: string };
export type StudentImportRecord = { row: number; name: string; nisn: string; nipd: string; nik: string; birth_date: string; gender: string };
export type ImportIssue = { row: number; field: string; code: string; message: string; level: "error" | "warning" };
export type ImportValidation = { total: number; valid: number; warnings: number; rejected: number; issues: ImportIssue[] };

export const tokenStore = {
  set(token: string, user?: User) {
	accessToken = token;
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
    if (user) localStorage.setItem(USER_KEY, JSON.stringify(user));
  },
  getUser(): User | null {
    if (typeof window === "undefined") return null;
    try { return JSON.parse(localStorage.getItem(USER_KEY) ?? "null") as User | null; } catch { return null; }
  },
  setUser(user: User) { localStorage.setItem(USER_KEY, JSON.stringify(user)); },
  hasToken() {
	return typeof window !== "undefined" && Boolean(accessToken || localStorage.getItem(USER_KEY));
  },
  clear() {
	accessToken = null;
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  },
};

export const api = {
  async register(email: string, password: string, schoolLevel: User["school_level"], role: "student" | "teacher" = "student", referralCode?: string, teacherKtp?: string) {
    return (await http.post<{ user: User; verification_email_sent?: boolean }>("/auth/register", { email, password, school_level: schoolLevel, role, ...(role === "teacher" && teacherKtp ? { teacher_ktp: teacherKtp } : {}), ...(referralCode ? { referral_code: referralCode } : {}) })).data;
  },
  async verifyEmail(token: string) { return (await http.post<{ message: string }>("/auth/verify-email", { token })).data; },
  async resendVerification() { return (await http.post<{ message: string }>("/auth/resend-verification", {})).data; },
  async login(email: string, password: string, forceLogin = false) {
    const response = (await http.post<LoginResponse>("/auth/login", { email, password, device_id: getDeviceID(), force_login: forceLogin })).data;
    if (response.access_token) tokenStore.set(response.access_token, response.user);
    return response;
  },
  async verify2FA(mfaToken: string, code: string) {
    const response = (await http.post<LoginResponse>("/auth/verify-2fa", { mfa_token: mfaToken, code, device_id: getDeviceID() })).data;
    if (response.access_token) tokenStore.set(response.access_token, response.user);
    return response;
  },
  async twoFactorSetup() { return (await http.get<{ secret: string; otpauth_url: string; qr_data_url: string; enabled: boolean }>("/auth/2fa/setup")).data; },
  async twoFactorEnable(code: string, password: string) { return (await http.post<{ totp_enabled: boolean }>("/auth/2fa/enable", { code, password })).data; },
  async twoFactorDisable(code: string, password: string) { return (await http.post<{ totp_enabled: boolean }>("/auth/2fa/disable", { code, password })).data; },
  async forgotPassword(email:string) { return (await http.post<{message:string;reset_url?:string}>("/auth/forgot-password", {email})).data; },
  async registerSchool(input: { school_name: string; npsn: string; address: string; phone: string; school_email: string; contact_name: string; email: string; password: string; school_level: User["school_level"] }) {
    return (await http.post<{ registration: { school_id: string; status: string } }>("/school-registration", input)).data.registration;
  },
  async resetPassword(token:string,newPassword:string) { return (await http.post<{message:string}>("/auth/reset-password", {token,new_password:newPassword})).data; },
  async loginWithGoogle(idToken: string, schoolLevel?: User["school_level"]) {
    const response = (await http.post<LoginResponse>("/auth/google", { id_token: idToken, school_level: schoolLevel, device_id: getDeviceID() })).data;
    if (response.access_token) tokenStore.set(response.access_token, response.user);
    return response;
  },
  async logout() { try { await http.post("/auth/logout"); } finally { tokenStore.clear(); } },
  async currentUser() {
    const response = (await http.get<{ user: User }>("/auth/me")).data.user;
    tokenStore.setUser(response);
    return response;
  },
  async schools() { return (await http.get<{ schools: School[] }>("/schools")).data.schools; },
  async schoolAudit(schoolID: string) {
    return (await http.get<{ audit_logs: SchoolAuditLog[] }>(`/schools/${schoolID}/audit`)).data.audit_logs;
  },
  async schoolAcademicYears(schoolID: string) {
    return (await http.get<{ academic_years: SchoolAcademicYear[] }>(`/schools/${schoolID}/academic-years`)).data.academic_years;
  },
  async createSchoolAcademicYear(schoolID: string, input: SchoolAcademicYearInput) {
    return (await http.post<{ academic_year: SchoolAcademicYear }>(`/schools/${schoolID}/academic-years`, input)).data.academic_year;
  },
  async setCurrentSchoolAcademicYear(schoolID: string, yearID: string) {
    return (await http.put<{ status: string }>(`/schools/${schoolID}/academic-years/${yearID}/current`)).data;
  },
  async schoolClasses(schoolID: string, academicYearID: string) {
    return (await http.get<{ classes: SchoolClass[] }>(`/schools/${schoolID}/classes`, { params: { academic_year_id: academicYearID } })).data.classes;
  },
  async createSchoolClass(schoolID: string, input: SchoolClassInput) {
    return (await http.post<{ class: SchoolClass }>(`/schools/${schoolID}/classes`, input)).data.class;
  },
  async schoolSubjects(schoolID: string) {
    return (await http.get<{ subjects: SchoolSubject[] }>(`/schools/${schoolID}/subjects`)).data.subjects;
  },
  async schoolMembers(schoolID: string, includeSuspended = false) {
    return (await http.get<{ members: SchoolMember[] }>(`/schools/${schoolID}/members`, { params: includeSuspended ? { include_suspended: true } : undefined })).data.members;
  },
  async setSchoolMemberStatus(schoolID: string, memberID: string, status: "active" | "suspended") {
    await http.patch(`/schools/${schoolID}/members/${memberID}/status`, { status });
  },
  async adminSchoolSubscriptions() {
    return (await http.get<{ subscriptions: SchoolSubscription[] }>("/admin/school-subscriptions")).data.subscriptions;
  },
  async adminSchoolRegistrations() {
    return (await http.get<{ registrations: SchoolRegistrationEntry[] }>("/admin/school-registrations")).data.registrations ?? [];
  },
  async adminSchoolPackages() {
    return (await http.get<{ packages: SchoolPackage[] }>("/admin/school-packages")).data.packages ?? [];
  },
  async createAdminSchoolPackage(input: SchoolPackageInput) {
    return (await http.post<{ package: SchoolPackage }>("/admin/school-packages", input)).data.package;
  },
  async updateAdminSchoolPackage(id: string, input: SchoolPackageInput) {
    return (await http.put<{ package: SchoolPackage }>(`/admin/school-packages/${id}`, input)).data.package;
  },
  async schoolPackages() {
    return (await http.get<{ packages: SchoolPackage[] }>("/schools/packages")).data.packages ?? [];
  },
  async schoolBillingStatus(schoolID: string) {
    return (await http.get<{ status: SchoolBillingStatus }>(`/schools/${schoolID}/billing`)).data.status;
  },
  async schoolBillingOrders(schoolID: string) {
    return (await http.get<{ orders: SchoolOrder[] }>(`/schools/${schoolID}/billing/orders`)).data.orders ?? [];
  },
  async schoolBillingCheckout(schoolID: string, packageID: string) {
    return (await http.post<{ order: SchoolOrder }>(`/schools/${schoolID}/billing/checkout`, { package_id: packageID })).data.order;
  },
  async attendanceSheet(schoolID: string, classID: string, date: string) {
    const { data } = await http.get<{ sheet: AttendanceSheet; can_record: boolean }>(`/schools/${schoolID}/attendance`, { params: { class_id: classID, date } });
    return { sheet: data.sheet, canRecord: data.can_record };
  },
  async saveAttendance(schoolID: string, input: { class_id: string; date: string; entries: { student_user_id: string; status: AttendanceStatus; note: string }[] }) {
    return (await http.put<{ saved: number }>(`/schools/${schoolID}/attendance`, input)).data.saved;
  },
  async attendanceSummary(schoolID: string, classID: string, start: string, end: string) {
    const { data } = await http.get<{ summary: AttendanceSummaryRow[] }>(`/schools/${schoolID}/attendance/summary`, { params: { class_id: classID, start, end } });
    return data.summary ?? [];
  },
  async journalAssignments() {
    return (await http.get<{ assignments: ClassAssignmentOption[] }>("/teacher/journal-assignments")).data.assignments ?? [];
  },
  async myJournals(params: { class_id?: string; subject_id?: string; start?: string; end?: string } = {}) {
    return (await http.get<{ journals: TeachingJournal[] }>("/teacher/journals", { params })).data.journals ?? [];
  },
  async createJournal(input: TeachingJournalInput) {
    return (await http.post<{ journal: TeachingJournal }>("/teacher/journals", input)).data.journal;
  },
  async updateJournal(id: string, input: TeachingJournalInput) {
    return (await http.patch<{ journal: TeachingJournal }>(`/teacher/journals/${id}`, input)).data.journal;
  },
  async deleteJournal(id: string) {
    await http.delete(`/teacher/journals/${id}`);
  },
  async schoolJournals(schoolID: string, params: { class_id?: string; start?: string; end?: string } = {}) {
    return (await http.get<{ journals: TeachingJournal[] }>(`/schools/${schoolID}/journals`, { params })).data.journals ?? [];
  },
  async classSchedule(schoolID: string, classID: string) {
    return (await http.get<{ slots: LessonSlot[] }>(`/schools/${schoolID}/schedule`, { params: { class_id: classID } })).data.slots ?? [];
  },
  async schoolSchedule(schoolID: string) {
    return (await http.get<{ slots: LessonSlot[] }>(`/schools/${schoolID}/schedule/all`)).data.slots ?? [];
  },
  async saveClassSchedule(schoolID: string, classID: string, slots: LessonSlotInput[]) {
    return (await http.put<{ slots: LessonSlot[] }>(`/schools/${schoolID}/schedule`, { class_id: classID, slots })).data.slots ?? [];
  },
  async mySchedule() {
    return (await http.get<{ slots: LessonSlot[] }>("/teacher/schedule")).data.slots ?? [];
  },
  async teacherAttendanceSheet(schoolID: string, date: string) {
    const { data } = await http.get<{ sheet: { date: string; entries: TeacherAttendanceEntry[] }; can_record: boolean }>(`/schools/${schoolID}/teacher-attendance`, { params: { date } });
    return { sheet: data.sheet, canRecord: data.can_record };
  },
  async saveTeacherAttendance(schoolID: string, input: { date: string; entries: { teacher_user_id: string; status: AttendanceStatus; note: string }[] }) {
    return (await http.put<{ saved: number }>(`/schools/${schoolID}/teacher-attendance`, input)).data.saved;
  },
  async teacherAttendanceSummary(schoolID: string, start: string, end: string) {
    const { data } = await http.get<{ summary: TeacherAttendanceSummaryRow[] }>(`/schools/${schoolID}/teacher-attendance/summary`, { params: { start, end } });
    return data.summary ?? [];
  },
  async createSchool(input: { name: string; npsn: string; address: string; phone: string; email: string }) {
    return (await http.post<{ school: { id: string; name: string } }>("/schools", input)).data.school;
  },
  async setAdminSchoolSubscription(schoolID: string, input: SchoolSubscriptionInput) {
    await http.put(`/admin/school-subscriptions/${schoolID}`, input);
  },
  async setAdminSchoolStatus(schoolID: string, status: "active" | "suspended" | "archived") {
    await http.patch(`/admin/schools/${schoolID}/status`, { status });
  },
  async adminSchoolInvoices(schoolID: string) {
    return (await http.get<{ invoices: SchoolInvoice[] | null }>("/admin/school-invoices", { params: { school_id: schoolID } })).data.invoices ?? [];
  },
  async adminSchoolSubscriptionHistory(schoolID: string) {
    return (await http.get<{ events: SchoolSubscriptionEvent[] }>(`/admin/school-subscriptions/${schoolID}/history`)).data.events ?? [];
  },
  async issueSchoolInvoice(schoolID: string, amountIDR: number, note: string) {
    return (await http.post<{ invoice: SchoolInvoice }>(`/admin/schools/${schoolID}/invoices`, { amount_idr: amountIDR, note })).data.invoice;
  },
  async reconcileSchoolInvoice(invoiceID: string, status: "paid" | "void", paymentReference: string, note: string) {
    return (await http.post<{ invoice: SchoolInvoice }>(`/admin/school-invoices/${invoiceID}/reconcile`, { status, payment_reference: paymentReference, note })).data.invoice;
  },
  async downloadSchoolInvoice(invoiceID: string) { return (await http.get<Blob>(`/admin/school-invoices/${invoiceID}/invoice.pdf`, { responseType: "blob" })).data; },
  async classAssignments(schoolID: string, classID: string) {
    return (await http.get<ClassAssignments>(`/schools/${schoolID}/classes/${classID}/assignments`)).data;
  },
  async assignClassStudent(schoolID: string, classID: string, userID: string) {
    await http.post(`/schools/${schoolID}/classes/${classID}/students`, { user_id: userID });
  },
  async assignClassTeacher(schoolID: string, classID: string, userID: string, subjectID: string) {
    await http.post(`/schools/${schoolID}/classes/${classID}/teachers`, { user_id: userID, subject_id: subjectID });
  },
  async createSchoolSubject(schoolID: string, input: SchoolSubjectInput) {
    return (await http.post<{ subject: SchoolSubject }>(`/schools/${schoolID}/subjects`, input)).data.subject;
  },
  async updateSchoolBranding(schoolID: string, input: SchoolBrandingInput) {
    return (await http.put<{ school: School }>(`/schools/${schoolID}/branding`, input)).data.school;
  },
  async publicSchoolBranding(params: { host?: string; slug?: string }) {
    return (await http.get<{ branding: PublicSchoolBranding }>(`/school-branding`, { params })).data.branding;
  },
  async schoolOnboarding(schoolID: string) {
    return (await http.get<{ onboarding: { steps: { key: string; label: string; done: boolean; count: number }[]; completed: number; total: number } }>(`/schools/${schoolID}/onboarding`)).data.onboarding;
  },
  async schoolDomains(schoolID: string) {
    return (await http.get<{ domains: SchoolDomain[] }>(`/schools/${schoolID}/domains`)).data.domains;
  },
  async addSchoolDomain(schoolID: string, domain: string) {
    return (await http.post<{ domain: SchoolDomain }>(`/schools/${schoolID}/domains`, { domain })).data.domain;
  },
  async setSchoolQuestionBankMode(schoolID: string, tenantOnly: boolean) {
    await http.put(`/schools/${schoolID}/question-bank-mode`, { tenant_only: tenantOnly });
  },
  async setAdminSchoolBrandingLock(schoolID: string, locked: boolean) {
    await http.patch(`/admin/schools/${schoolID}/branding-lock`, { locked });
  },
  async removeSchoolDomain(schoolID: string, domainID: string) {
    await http.delete(`/schools/${schoolID}/domains/${domainID}`);
  },
  async reportPeriods(schoolID: string) {
    return (await http.get<{ periods: ReportPeriod[] }>(`/schools/${schoolID}/report-periods/`)).data.periods;
  },
  async createReportPeriod(schoolID: string, input: { academic_year_id: string; name: string; semester: "ganjil" | "genap" }) {
    return (await http.post<{ period: ReportPeriod }>(`/schools/${schoolID}/report-periods/`, input)).data.period;
  },
  async generateReportCards(schoolID: string, periodID: string, classID: string) {
    return (await http.post<{ created: number; skipped: number }>(`/schools/${schoolID}/report-cards/generate`, { period_id: periodID, class_id: classID })).data;
  },
  async reportGradeSummary(schoolID: string) {
    return (await http.get<{ summary: ReportGradeSummary[] }>(`/schools/${schoolID}/report-cards/summary`)).data.summary;
  },
  async schoolCBTSummary(schoolID: string) {
    return (await http.get<{ summary: SchoolCBTSummary[] }>(`/schools/${schoolID}/report-cards/cbt-summary`)).data.summary;
  },
  async reportCards(schoolID: string, periodID?: string) {
    return (await http.get<{ report_cards: ReportCardSummary[] }>(`/schools/${schoolID}/report-cards/`, { params: periodID ? { period_id: periodID } : undefined })).data.report_cards;
  },
  async reportCard(schoolID: string, cardID: string) {
    return (await http.get<{ report_card: ReportCardSummary }>(`/schools/${schoolID}/report-cards/${cardID}`)).data.report_card;
  },
  async reportGrades(schoolID: string, cardID: string) {
    return (await http.get<{ grades: ReportGrade[] }>(`/schools/${schoolID}/report-cards/${cardID}/grades`)).data.grades;
  },
  async reportApprovals(schoolID: string, cardID: string) {
    return (await http.get<{ approvals: ReportApproval[] }>(`/schools/${schoolID}/report-cards/${cardID}/approvals`)).data.approvals;
  },
  async reportAttendance(schoolID: string, cardID: string) {
    return (await http.get<{ attendance: ReportAttendance | null }>(`/schools/${schoolID}/report-cards/${cardID}/attendance`)).data.attendance;
  },
  async reportExtracurriculars(schoolID: string, cardID: string) {
    return (await http.get<{ extracurriculars: ReportExtracurricular[] }>(`/schools/${schoolID}/report-cards/${cardID}/extracurriculars`)).data.extracurriculars;
  },
  async reportNotes(schoolID: string, cardID: string) {
    return (await http.get<{ notes: ReportNote[] }>(`/schools/${schoolID}/report-cards/${cardID}/notes`)).data.notes;
  },
  async updateReportGrade(schoolID: string, cardID: string, input: { subject_id: string; score: number; predicate?: string; description?: string }) {
    return (await http.post<{ grade: ReportGrade }>(`/schools/${schoolID}/report-cards/${cardID}/grades`, input)).data.grade;
  },
  async approveReportCard(schoolID: string, cardID: string, input: { role: "teacher" | "principal"; status: "approved" | "rejected"; comment?: string }) {
    return (await http.post<{ approval: ReportApproval }>(`/schools/${schoolID}/report-cards/${cardID}/approvals`, input)).data.approval;
  },
  async issueReportDocument(schoolID: string, cardID: string, input: { document_number: string; title: string; school_level: User["school_level"] }) {
    return (await http.post<{ document: IssuedReportDocument }>(`/schools/${schoolID}/report-cards/${cardID}/documents`, { ...input, payload: { student_name: "", nisn: "", class_name: "", grades: [], attendance: "", notes: "" } })).data.document;
  },
  async updateReportAttendance(schoolID: string, cardID: string, input: Omit<ReportAttendance, "report_card_id" | "updated_at">) {
    return (await http.put<{ result: ReportAttendance }>(`/schools/${schoolID}/report-cards/${cardID}/attendance`, input)).data.result;
  },
  async updateReportExtracurricular(schoolID: string, cardID: string, input: { name: string; predicate: string; description?: string }) {
    return (await http.put<{ result: ReportExtracurricular }>(`/schools/${schoolID}/report-cards/${cardID}/extracurriculars`, input)).data.result;
  },
  async updateReportNote(schoolID: string, cardID: string, input: { note_type: string; content: string }) {
    return (await http.put<{ result: ReportNote }>(`/schools/${schoolID}/report-cards/${cardID}/notes`, input)).data.result;
  },
  async validateTeacherWorkbook(schoolID: string, file: File) {
    const form = new FormData();
    form.append("file", file);
    return (await http.post<{ records: TeacherImportRecord[]; validation: ImportValidation }>(`/schools/${schoolID}/imports/teachers/validate-xlsx`, form, { headers: { "Content-Type": "multipart/form-data" } })).data;
  },
  async validateStudentWorkbook(schoolID: string, file: File) {
    const form = new FormData();
    form.append("file", file);
    return (await http.post<{ records: StudentImportRecord[]; validation: ImportValidation }>(`/schools/${schoolID}/imports/students/validate-xlsx`, form, { headers: { "Content-Type": "multipart/form-data" } })).data;
  },
  async commitTeacherImport(schoolID: string, schoolLevel: User["school_level"], records: TeacherImportRecord[], validation: ImportValidation) {
    return (await http.post<{ imported: number; skipped: number }>(`/schools/${schoolID}/imports/teachers/commit`, { school_level: schoolLevel, records, validation })).data;
  },
  async commitStudentImport(schoolID: string, schoolLevel: User["school_level"], records: StudentImportRecord[], validation: ImportValidation) {
    return (await http.post<{ imported: number; skipped: number }>(`/schools/${schoolID}/imports/students/commit`, { school_level: schoolLevel, records, validation })).data;
  },
  async updateProfile(input: { name?: string; birth_date?: string; phone?: string; school_level?: User["school_level"]; current_password?: string; new_password?: string }) {
    const response = (await http.patch<{ user: User }>("/auth/me", input)).data.user;
    tokenStore.setUser(response);
    return response;
  },
  async packages() { return (await http.get<{ data: Package[] }>("/packages")).data; },
  async siteSettings() { return (await http.get<{settings:SiteSettings}>("/settings", { params: { t: Date.now() } })).data.settings; },
  async uploadMedia(file: File, kind: MediaKind, onProgress?: (percent: number) => void) {
    const form = new FormData();
    form.append("file", file);
    form.append("kind", kind);
    return (await http.post<{ asset: MediaAsset }>("/media", form, {
      headers: { "Content-Type": "multipart/form-data" },
      timeout: 10 * 60 * 1000,
      onUploadProgress: (event) => {
        if (onProgress && event.total) onProgress(Math.round((event.loaded / event.total) * 100));
      },
    })).data.asset;
  },
  async deleteMedia(id: string) { await http.delete(`/media/${id}`); },
  async trackPackageView(packageID:string) {
    let visitorKey = localStorage.getItem("tka_catalog_visitor");
    if (!visitorKey) { visitorKey = crypto.randomUUID(); localStorage.setItem("tka_catalog_visitor", visitorKey); }
    return (await http.post<{view_count:number}>(`/packages/${packageID}/view`, { visitor_key:visitorKey })).data.view_count;
  },
  async packagesMine() { return (await http.get<{ data: OwnedPackage[] }>("/packages/mine")).data.data; },
  async pricingPolicy() { return (await http.get<{ policy: UserPricingPolicy }>("/finance/me")).data.policy; },
  async packageExams(packageID: string) { return (await http.get<{ data: PackageExam[] }>(`/packages/${packageID}/exams`)).data.data; },
  async myTransactions() { return (await http.get<{ data: MyTransaction[] }>("/transactions/mine")).data.data; },
  async pendingTransactions() { return (await http.get<{ data: PendingTransaction[] }>("/transactions/pending")).data.data; },
  async downloadInvoice(transactionID: string) { return (await http.get<Blob>(`/transactions/${transactionID}/invoice.pdf`, { responseType: "blob" })).data; },
  async claimFreePackage(packageID: string) { return (await http.post<{ package: OwnedPackage }>(`/packages/${packageID}/claim`)).data.package; },
  async checkout(packageID: string, paymentMethod: "qris" | "virtual_account" | "e_wallet", idempotencyKey: string, referralCode?: string) {
    return (await http.post<CheckoutResponse>("/transactions/checkout", { package_id: packageID, payment_method: paymentMethod, ...(referralCode ? { referral_code: referralCode } : {}) }, { headers: { "Idempotency-Key": idempotencyKey } })).data;
  },
  async startExam(examID: string, cbtToken = "", schoolContext?: string) {
    return (await http.get<ExamStartResponse>(`/exams/${examID}/start`, {
      ...(cbtToken ? { headers: { "X-CBT-Token": cbtToken } } : {}),
      ...(schoolContext ? { params: { school_id: schoolContext } } : {}),
    })).data;
  },
  async cbtLookup(token: string) { return (await http.get<{ data: CBTLookupPackage[] }>("/cbt/lookup", { headers: { "X-CBT-Token": token } })).data.data; },
  async adminCBTSettings() { return (await http.get<{ items: CBTPublishSetting[] }>("/admin/cbt-settings")).data.items; },
  async adminSetCBTPublish(examID: string, publishPembahasan: boolean) { return (await http.patch<{ item: CBTPublishSetting }>(`/admin/cbt-settings/${examID}`, { publish_pembahasan: publishPembahasan })).data.item; },
  async adminSetCBTShuffle(examID: string, shuffleQuestions: boolean, shuffleOptions: boolean) { return (await http.patch<{ item: CBTPublishSetting }>(`/admin/cbt-settings/${examID}/shuffle`, { shuffle_questions: shuffleQuestions, shuffle_options: shuffleOptions })).data.item; },
  async adminSetCBTScreenLock(examID: string, screenLockEnabled: boolean, screenLockSeconds: number) { return (await http.patch<{ item: CBTPublishSetting }>(`/admin/cbt-settings/${examID}/screen-lock`, { screen_lock_enabled: screenLockEnabled, screen_lock_seconds: screenLockSeconds })).data.item; },
  async adminSetCBTScoreRelease(examID: string, scoreRelease: string) { return (await http.patch<{ item: CBTPublishSetting }>(`/admin/cbt-settings/${examID}/score-release`, { score_release: scoreRelease })).data.item; },
  async adminCBTParticipants(examID: string) { return (await http.get<{ items: CBTParticipant[] }>(`/admin/cbt-settings/${examID}/participants`)).data.items; },
  async adminUnlockCBTParticipant(examID: string, userExamID: string) { await http.post(`/admin/cbt-settings/${examID}/participants/${userExamID}/unlock`, {}); },
  async adminResetCBTParticipant(examID: string, userExamID: string) { await http.post(`/admin/cbt-settings/${examID}/participants/${userExamID}/reset`, {}); },
  async adminPauseCBTParticipant(examID: string, userExamID: string) { await http.post(`/admin/cbt-settings/${examID}/participants/${userExamID}/pause`, {}); },
  async adminResumeCBTParticipant(examID: string, userExamID: string) { await http.post(`/admin/cbt-settings/${examID}/participants/${userExamID}/resume`, {}); },
  async adminResetCBTParticipantDevice(examID: string, userExamID: string) { await http.post(`/admin/cbt-settings/${examID}/participants/${userExamID}/reset-device`, {}); },
  async adminParticipantExamResult(examID: string, userExamID: string) { return (await http.get<ExamResult>(`/admin/cbt-settings/${examID}/participants/${userExamID}/result`)).data; },
  async teacherCBTSettings() { return (await http.get<{ items: CBTPublishSetting[] }>("/teacher/cbt-settings")).data.items; },
  async teacherSetCBTPublish(examID: string, publishPembahasan: boolean) { return (await http.patch<{ item: CBTPublishSetting }>(`/teacher/cbt-settings/${examID}`, { publish_pembahasan: publishPembahasan })).data.item; },
  async teacherSetCBTShuffle(examID: string, shuffleQuestions: boolean, shuffleOptions: boolean) { return (await http.patch<{ item: CBTPublishSetting }>(`/teacher/cbt-settings/${examID}/shuffle`, { shuffle_questions: shuffleQuestions, shuffle_options: shuffleOptions })).data.item; },
  async teacherSetCBTScreenLock(examID: string, screenLockEnabled: boolean, screenLockSeconds: number) { return (await http.patch<{ item: CBTPublishSetting }>(`/teacher/cbt-settings/${examID}/screen-lock`, { screen_lock_enabled: screenLockEnabled, screen_lock_seconds: screenLockSeconds })).data.item; },
  async teacherSetCBTScoreRelease(examID: string, scoreRelease: string) { return (await http.patch<{ item: CBTPublishSetting }>(`/teacher/cbt-settings/${examID}/score-release`, { score_release: scoreRelease })).data.item; },
  async teacherCBTParticipants(examID: string) { return (await http.get<{ items: CBTParticipant[] }>(`/teacher/cbt-settings/${examID}/participants`)).data.items; },
  async teacherUnlockCBTParticipant(examID: string, userExamID: string) { await http.post(`/teacher/cbt-settings/${examID}/participants/${userExamID}/unlock`, {}); },
  async teacherResetCBTParticipant(examID: string, userExamID: string) { await http.post(`/teacher/cbt-settings/${examID}/participants/${userExamID}/reset`, {}); },
  async teacherPauseCBTParticipant(examID: string, userExamID: string) { await http.post(`/teacher/cbt-settings/${examID}/participants/${userExamID}/pause`, {}); },
  async teacherResumeCBTParticipant(examID: string, userExamID: string) { await http.post(`/teacher/cbt-settings/${examID}/participants/${userExamID}/resume`, {}); },
  async teacherResetCBTParticipantDevice(examID: string, userExamID: string) { await http.post(`/teacher/cbt-settings/${examID}/participants/${userExamID}/reset-device`, {}); },
  async teacherParticipantExamResult(examID: string, userExamID: string) { return (await http.get<ExamResult>(`/teacher/cbt-settings/${examID}/participants/${userExamID}/result`)).data; },
  async syncAnswer(examID: string, questionID: string, selectedOption: string) {
    return (await http.post<SyncAnswerResponse>("/cbt/answers/sync", { exam_id: examID, question_id: questionID, selected_option: selectedOption })).data;
  },
  async submitExam(userExamID: string) { return (await http.post<SubmitExamResponse>(`/exams/${userExamID}/submit`, {})).data; },
  async examResult(userExamID: string) { return (await http.get<ExamResult>(`/exams/${userExamID}/result`)).data; },
  async reportCBTViolation(userExamID: string, event: string) { return (await http.post<ScreenLockResponse>("/cbt/violations", { user_exam_id: userExamID, event })).data; },
  async examScreenLock(userExamID: string) { return (await http.get<ScreenLockResponse>(`/exams/${userExamID}/screen-lock`)).data; },
  async examTimer(userExamID: string) { return (await http.get<ExamTimerStatus>(`/exams/${userExamID}/timer`)).data; },
  async globalRanking(jenjang?: string, page: number = 1, perPage: number = 50, mode?: string) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (jenjang) params.set("jenjang", jenjang);
    if (mode) params.set("mode", mode);
    return (await http.get<AdminPage<GlobalRanking>>(`/rankings/global?${params.toString()}`)).data;
  },
  async adminDashboard() { return (await http.get<AdminDashboardData>("/admin/dashboard")).data; },
  async adminUsers(page: number = 1, perPage: number = 25, filters: { role?: string; level?: string; q?: string } = {}) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (filters.role) params.set("role", filters.role);
    if (filters.level) params.set("level", filters.level);
    if (filters.q) params.set("q", filters.q);
    return (await http.get<AdminUsersPage>(`/admin/users?${params.toString()}`)).data;
  },
  async adminResetPassword(userID: string, newPassword: string) { return (await http.post<{message:string}>(`/admin/users/${userID}/reset-password`, { new_password: newPassword })).data; },
  async adminPackages(page: number = 1, perPage: number = 25, filters: { status?: string; jenjang?: string; q?: string; examType?: string } = {}) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (filters.status) params.set("status", filters.status);
    if (filters.jenjang) params.set("jenjang", filters.jenjang);
    if (filters.q) params.set("q", filters.q);
    if (filters.examType) params.set("exam_type", filters.examType);
    return (await http.get<AdminPackagesPage>(`/admin/packages?${params.toString()}`)).data;
  },
  async adminExams(packageID: string | undefined, page: number = 1, perPage: number = 25) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (packageID) params.set("package_id", packageID);
    return (await http.get<AdminPage<AdminExam>>(`/admin/exams?${params.toString()}`)).data;
  },
  async adminQuestions(packageID: string | undefined, page: number = 1, perPage: number = 25) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (packageID) params.set("package_id", packageID);
    return (await http.get<AdminPage<AdminQuestion>>(`/admin/questions?${params.toString()}`)).data;
  },
  async adminTransactions(page: number = 1, perPage: number = 25, status?: string) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (status) params.set("status", status);
    const response = (await http.get<{ items: AdminTransaction[]; page: number; count: number; total: number }>(`/admin/transactions?${params.toString()}`)).data;
    return { ...response, transactions: response.items };
  },
  async adminRefundTransaction(id: string, reason: string) {
    return (await http.post<{ transaction: AdminTransaction }>(`/admin/transactions/${id}/refund`, { reason })).data.transaction;
  },
  async adminAudit() { return (await http.get<{items: AuditLog[]}>("/admin/audit")).data.items; },
  async adminMonitoring() { return (await http.get<MonitoringResponse>("/admin/monitoring")).data; },
  async updateSiteSettings(input:SiteSettings) { return (await http.put<{settings:SiteSettings}>("/admin/settings",input)).data.settings; },
  async adminFinance() { return (await http.get<FinanceDashboardData>("/admin/finance")).data; },
  async exportFinanceCSV() { return (await http.get<Blob>("/admin/finance/export", { responseType: "blob" })).data; },
  async updateFinanceSettings(input:FinanceSettings) { return (await http.put<{settings:FinanceSettings}>("/admin/finance/settings",input)).data.settings; },
  async payTeacherCommissions(id:string,reference:string) { return (await http.post<{payout:TeacherPayout}>(`/admin/finance/teachers/${id}/payout`,{reference})).data.payout; },
  async reviewPayoutRequest(id:string,input:{status:"approved"|"rejected"|"paid";note:string;reference:string;proof_url:string}) { return (await http.patch<{payout_request:TeacherWithdrawalRequest}>(`/admin/finance/payout-requests/${id}`,input)).data.payout_request; },
  async updateUserFinance(id:string,input:{commission_percent:number|null;discount_percent:number|null;account_status:"active"|"hold";notes:string}) { return (await http.put<{profile:UserFinanceProfile}>(`/admin/finance/users/${id}`,input)).data.profile; },
  async updateAdminUser(userID: string, role: User["role"], schoolLevel: User["school_level"]) {
    return (await http.patch<{ user: User }>(`/admin/users/${userID}`, { role, school_level: schoolLevel })).data.user;
  },
  async createAdminUser(input: { email: string; password: string; role: User["role"]; school_level: User["school_level"] }) { return (await http.post<{user:User}>("/admin/users",input)).data.user; },
  async deleteAdminUser(id:string) { await http.delete(`/admin/users/${id}`); },
  async createAdminPackage(input: PackageEntry) { return (await http.post<{package:AdminPackage}>("/admin/packages",input)).data.package; },
  async createAdminPackageBundle(input:PackageBundleCreate) { return (await http.post<{package:AdminPackage}>("/admin/packages/bundle",input)).data.package; },
  async updateAdminPackage(id:string,input:PackageEntry) { return (await http.put<{package:AdminPackage}>(`/admin/packages/${id}`,input)).data.package; },
  async deleteAdminPackage(id:string) { await http.delete(`/admin/packages/${id}`); },
  async createAdminExam(input:{package_id:string;title:string;duration_minutes:number;total_questions:number;passing_score:number;passing_mode:PassingMode;status:Status;shuffle_questions?:boolean;shuffle_options?:boolean}) { return (await http.post<{exam:AdminExam}>("/admin/exams",input)).data.exam; },
  async updateAdminExam(id:string,input:{package_id:string;title:string;mapel_id:string;tahun_ajaran_id:string;duration_minutes:number;total_questions:number;passing_score:number;passing_mode:PassingMode;status:Status;shuffle_questions:boolean;shuffle_options:boolean}) { return (await http.put<{exam:AdminExam}>(`/admin/exams/${id}`,input)).data.exam; },
  async deleteAdminExam(id:string) { await http.delete(`/admin/exams/${id}`); },
  async createAdminQuestion(input:QuestionEntry & {exam_id:string}) { return (await http.post<{question:AdminQuestion}>("/admin/questions",input)).data.question; },
  async updateAdminQuestion(id:string,input:QuestionEntry & {exam_id:string}) { return (await http.put<{question:AdminQuestion}>(`/admin/questions/${id}`,input)).data.question; },
  async deleteAdminQuestion(id:string) { await http.delete(`/admin/questions/${id}`); },
  async bulkDeleteAdminQuestions(ids:string[], packageId?:string) { return (await http.post<{deleted:number}>("/admin/questions/bulk-delete",{ids,package_id:packageId})).data.deleted; },
  async listMaster(category: MasterCategory) { return (await http.get<{items: MasterItem[]}>(`/admin/master/${category}`)).data.items; },
  async createMaster(category: MasterCategory, nama: string) { return (await http.post<{item: MasterItem}>(`/admin/master/${category}`, { nama })).data.item; },
  async updateMaster(category: MasterCategory, id: string, nama: string) { return (await http.put<{item: MasterItem}>(`/admin/master/${category}/${id}`, { nama })).data.item; },
  async deleteMaster(category: MasterCategory, id: string) { await http.delete(`/admin/master/${category}/${id}`); },
  async teacherDashboard() { return (await http.get<TeacherDashboardData>("/teacher/dashboard")).data; },
  async teacherAppeal(appealImageDataURL: string) { return (await http.post<{ status: "pending" }>("/teacher/appeal", { appeal_image_data_url: appealImageDataURL })).data; },
  async teacherVerifications(page: number = 1, perPage: number = 25, status?: string) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (status) params.set("status", status);
    return (await http.get<AdminPage<TeacherVerification>>(`/admin/teachers/verification?${params.toString()}`)).data;
  },
  async approveTeacher(id: string) { return (await http.post<{ status: "approved" }>(`/admin/teachers/${id}/verify`)).data; },
  async rejectTeacher(id: string, reason: string) { return (await http.post<{ status: "rejected" }>(`/admin/teachers/${id}/reject`, { reason })).data; },
  async checkTeacherSIMPKB(id: string) { return (await http.post<{ status: string; message: string }>(`/admin/teachers/${id}/simpkb/check`)).data; },
  async affiliateDashboard() { return (await http.get<AffiliateDashboardData>("/affiliate/dashboard")).data; },
  async updateAffiliatePayoutAccount(input:{method:"bank_transfer"|"e_wallet";provider:string;account_number:string;account_holder_name:string;phone:string}) { return (await http.put<{payout_account:TeacherPayoutAccount}>("/affiliate/payout-account",input)).data.payout_account; },
  async createAffiliatePayoutRequest(amount:number) { return (await http.post<{payout_request:TeacherWithdrawalRequest}>("/affiliate/payout-requests",{amount})).data.payout_request; },
  async cancelAffiliatePayoutRequest(id:string) { return (await http.patch<{payout_request:TeacherWithdrawalRequest}>(`/affiliate/payout-requests/${id}/cancel`)).data.payout_request; },
  async updateTeacherPayoutAccount(input:{method:"bank_transfer"|"e_wallet";provider:string;account_number:string;account_holder_name:string;phone:string}) { return (await http.put<{payout_account:TeacherPayoutAccount}>("/teacher/payout-account",input)).data.payout_account; },
  async createTeacherPayoutRequest(amount:number) { return (await http.post<{payout_request:TeacherWithdrawalRequest}>("/teacher/payout-requests",{amount})).data.payout_request; },
  async cancelTeacherPayoutRequest(id:string) { return (await http.patch<{payout_request:TeacherWithdrawalRequest}>(`/teacher/payout-requests/${id}/cancel`)).data.payout_request; },
  async createTeacherPackage(input:PackageEntry) { return (await http.post<{package:AdminPackage}>("/teacher/packages",input)).data.package; },
  async createTeacherPackageBundle(input:PackageBundleCreate) { return (await http.post<{package:AdminPackage}>("/teacher/packages/bundle",input)).data.package; },
  async updateTeacherPackage(id:string,input:PackageEntry) { return (await http.put<{package:AdminPackage}>(`/teacher/packages/${id}`,input)).data.package; },
  async deleteTeacherPackage(id:string) { await http.delete(`/teacher/packages/${id}`); },
  async createTeacherExam(input:{package_id:string;title:string;duration_minutes:number;total_questions:number;passing_score:number;passing_mode:PassingMode;status:Status;shuffle_questions?:boolean;shuffle_options?:boolean}) { return (await http.post<{exam:AdminExam}>("/teacher/exams",input)).data.exam; },
  async updateTeacherExam(id:string,input:{package_id:string;title:string;mapel_id:string;tahun_ajaran_id:string;duration_minutes:number;total_questions:number;passing_score:number;passing_mode:PassingMode;status:Status;shuffle_questions:boolean;shuffle_options:boolean}) { return (await http.put<{exam:AdminExam}>(`/teacher/exams/${id}`,input)).data.exam; },
  async deleteTeacherExam(id:string) { await http.delete(`/teacher/exams/${id}`); },
  async createTeacherQuestion(input:QuestionEntry & {exam_id:string}) { return (await http.post<{question:AdminQuestion}>("/teacher/questions",input)).data.question; },
  async updateTeacherQuestion(id:string,input:QuestionEntry & {exam_id:string}) { return (await http.put<{question:AdminQuestion}>(`/teacher/questions/${id}`,input)).data.question; },
  async deleteTeacherQuestion(id:string) { await http.delete(`/teacher/questions/${id}`); },
  async bulkDeleteTeacherQuestions(ids:string[], packageId?:string) { return (await http.post<{deleted:number}>("/teacher/questions/bulk-delete",{ids,package_id:packageId})).data.deleted; },
  async submitTestimonial(quote: string) { return (await http.post<{testimonial: Testimonial}>("/testimonials", { quote })).data.testimonial; },
  async notifications() { return (await http.get<{ notifications: AppNotification[] }>("/notifications", { params: { limit: 50 } })).data.notifications; },
  async notificationUnreadCount() { return (await http.get<{ unread_count: number }>("/notifications/unread-count")).data.unread_count; },
  async markNotificationRead(id: string) { await http.patch(`/notifications/${id}/read`); },
  async markAllNotificationsRead() { await http.patch("/notifications/mark-all-read"); },
  async getMyTestimonial() { return (await http.get<{testimonial: Testimonial | null}>("/testimonials/mine")).data.testimonial; },
  async getPublicTestimonials() { return (await http.get<{testimonials: Testimonial[]}>("/testimonials")).data.testimonials; },
  async adminListTestimonials(status?: string) { return (await http.get<{testimonials: Testimonial[]}>(`/admin/testimonials${status ? `?status=${encodeURIComponent(status)}` : ""}`)).data.testimonials; },
  async adminUpdateTestimonialStatus(id: string, status: "pending" | "approved" | "rejected") { return (await http.patch<{testimonial: Testimonial}>(`/admin/testimonials/${id}`, { status })).data.testimonial; },
  async adminDeleteTestimonial(id: string) { await http.delete(`/admin/testimonials/${id}`); },
  async paymentSettings() { return (await http.get<{ settings: PaymentSettings }>(`/admin/payment-settings`)).data.settings; },
  async updatePaymentSettings(input: PaymentSettingsInput) { return (await http.put<{ settings: PaymentSettings }>(`/admin/payment-settings`, input)).data.settings; },
  async emailSettings() { return (await http.get<{ settings: EmailSettings }>(`/admin/email-settings`)).data.settings; },
  async updateEmailSettings(input: EmailSettingsInput) { return (await http.put<{ settings: EmailSettings }>(`/admin/email-settings`, input)).data.settings; },
  async testEmailSettings(email: string) { return (await http.post<{ message: string }>(`/admin/email-settings/test`, { email })).data; },
  async backupStatus() { return (await http.get<{ status: BackupStatus }>("/admin/backups", { timeout: 30_000 })).data.status; },
  async createBackup(input: BackupCreateInput) { return (await http.post<{ job: BackupJob }>("/admin/backups", input)).data.job; },
  async deleteBackup(id: string) { await http.delete(`/admin/backups/${id}`); },
  async downloadBackup(id: string, onProgress?: (receivedBytes: number, totalBytes: number) => void) {
    // Streaming via fetch agar progres unduhan terlihat; blob axios biasa
    // hanya selesai di akhir dan tampak menggantung untuk ZIP besar.
    const baseURL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";
    const attempt = () => fetch(`${baseURL}/admin/backups/${id}/download`, {
      credentials: "include",
      headers: accessToken ? { Authorization: `Bearer ${accessToken}` } : {},
    });
    let response = await attempt();
    if (response.status === 401 && await tryRefreshSession()) response = await attempt();
    if (!response.ok) {
      const payload = await response.json().catch(() => null) as { message?: string; error?: string } | null;
      throw new APIError(payload?.message ?? payload?.error ?? "Backup gagal diunduh.", response.status);
    }
    if (!response.body) return response.blob();
    const total = Number(response.headers.get("Content-Length") ?? 0);
    const reader = response.body.getReader();
    const chunks: BlobPart[] = [];
    let received = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      chunks.push(value as Uint8Array<ArrayBuffer>);
      received += value.byteLength;
      onProgress?.(received, total);
    }
    return new Blob(chunks, { type: "application/zip" });
  },
  async restoreBackup(file: File, onProgress?: (percent: number) => void) {
    const form = new FormData();
    form.append("file", file);
    return (await http.post<{ job: BackupJob }>("/admin/backups/restore", form, {
      timeout: 0,
      onUploadProgress: (event) => {
        if (onProgress && event.total) onProgress(Math.round((event.loaded / event.total) * 100));
      },
    })).data.job;
  },
  async backupJob(id: string) { return (await http.get<{ job: BackupJob }>(`/admin/backup-jobs/${id}`, { timeout: 30_000 })).data.job; },
  async adminCBTAccessSettings() { return (await http.get<{ settings: CBTAccessSettings }>("/admin/cbt-access-settings")).data.settings; },
  async adminCBTAccessPackages() { return (await http.get<{ items: CBTAccessPackage[] }>("/admin/cbt-access-packages")).data.items; },
  async createAdminCBTAccessPackage(input: CBTAccessPackageInput) { return (await http.post<{ package: CBTAccessPackage }>("/admin/cbt-access-packages", input)).data.package; },
  async updateAdminCBTAccessPackage(id: string, input: CBTAccessPackageInput) { return (await http.put<{ package: CBTAccessPackage }>(`/admin/cbt-access-packages/${id}`, input)).data.package; },
  async updateAdminCBTAccessSettings(input: Omit<CBTAccessSettings, "updated_at">) { return (await http.put<{ settings: CBTAccessSettings }>("/admin/cbt-access-settings", input)).data.settings; },
  async adminCBTPayments(page: number = 1, perPage: number = 25, status?: string) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (status) params.set("status", status);
    return (await http.get<AdminPage<TeacherCBTPayment>>(`/admin/cbt-payments?${params.toString()}`)).data;
  },
  async adminApproveCBTPayment(id: string, input: CBTPaymentReviewInput) { return (await http.post<{ payment: TeacherCBTPayment }>(`/admin/cbt-payments/${id}/approve`, input)).data.payment; },
  async adminRejectCBTPayment(id: string, input: CBTPaymentReviewInput) { return (await http.post<{ payment: TeacherCBTPayment }>(`/admin/cbt-payments/${id}/reject`, input)).data.payment; },
  async adminTeacherCBTAccess(page: number = 1, perPage: number = 25, filters: { status?: string; q?: string } = {}) {
    const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
    if (filters.status) params.set("status", filters.status);
    if (filters.q) params.set("q", filters.q);
    return (await http.get<AdminPage<TeacherCBTAccessRow>>(`/admin/teachers/cbt-access?${params.toString()}`)).data;
  },
  async adminGrantCBTAccess(id: string, validityDays: number, reason: string) { await http.post(`/admin/teachers/${id}/cbt-access/grant`, { validity_days: validityDays, reason }); },
  async adminRevokeCBTAccess(id: string, reason: string) { await http.post(`/admin/teachers/${id}/cbt-access/revoke`, { reason }); },
  async teacherCBTAccess() { return (await http.get<{ access: CBTAccessStatus }>("/teacher/cbt-access")).data.access; },
  async teacherCBTPayments() { return (await http.get<{ items: TeacherCBTPayment[] }>("/teacher/cbt-payments")).data.items; },
  async teacherCBTAccessPackages() { return (await http.get<{ items: CBTAccessPackage[] }>("/teacher/cbt-access/packages")).data.items; },
  async checkoutTeacherCBTAccess(packageId: string) { return (await http.post<{ payment: TeacherCBTPayment; payment_url: string; expires_at: string }>("/teacher/cbt-access/checkout", { package_id: packageId, payment_method: "qris" })).data; },
  async submitTeacherCBTPayment(input: CBTPaymentInput) { return (await http.post<{ payment: TeacherCBTPayment }>("/teacher/cbt-payments", input)).data.payment; },
};
