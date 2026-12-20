"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import { APIError, api, ExamStartResponse, School, ScreenLockResponse, SiteSettings, SubmitExamResponse, SESSION_INVALID_EVENT, tokenStore, scoreCategory } from "@/services/api";
import { consumeLegacyCBTToken, forgetCBTSchool, forgetCBTToken, readCBTSchool, readCBTToken, readLegacyCBTToken, rememberCBTSchool, rememberCBTToken } from "@/services/cbtToken";
import { AntiCheatEvent, useAntiCheat } from "@/hooks/useAntiCheat";
import { useCBTAutoSave } from "@/hooks/useCBTAutoSave";
import { useOnlineStatus } from "@/hooks/useOnlineStatus";
import BrandLogo from "./BrandLogo";
import RichText from "@/components/RichText";
import QuestionMedia from "@/components/QuestionMedia";

type StoredExamState = { answers: Record<string, string>; doubtful: string[] };

export default function ExamClient({ examID }: { examID: string }) {
  const [settings, setSettings] = useState<SiteSettings>();
  const [exam, setExam] = useState<ExamStartResponse>();
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [doubtful, setDoubtful] = useState<Set<string>>(new Set());
  const [index, setIndex] = useState(0);
  const [remainingSeconds, setRemainingSeconds] = useState(0);
  const [clockOffset, setClockOffset] = useState(0);
  const [result, setResult] = useState<SubmitExamResponse>();
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(true);
  const [tokenGate, setTokenGate] = useState(false);
  const [tokenInvalid, setTokenInvalid] = useState("");
  const [attemptedToken, setAttemptedToken] = useState(() => readLegacyCBTToken() || readCBTToken(examID));
  const [cbtToken, setCbtToken] = useState(attemptedToken);
  const [schoolContext, setSchoolContext] = useState<string | null>(() => readCBTSchool(examID));
  const [schoolChoice, setSchoolChoice] = useState(() => readCBTSchool(examID) ?? "personal");
  const [studentSchools, setStudentSchools] = useState<School[]>([]);
  const [schoolsLoaded, setSchoolsLoaded] = useState(false);
  const [schoolsError, setSchoolsError] = useState("");
  const [schoolMismatch, setSchoolMismatch] = useState(false);
  const [startAttempt, setStartAttempt] = useState(0);
  const [submitting, setSubmitting] = useState(false);
  const [confirmSubmit, setConfirmSubmit] = useState(false);
  const [violations, setViolations] = useState<AntiCheatEvent[]>([]);
  const [screenLocked, setScreenLocked] = useState(false);
  const [screenLockSeconds, setScreenLockSeconds] = useState(0);
  const [screenLockViolations, setScreenLockViolations] = useState(0);
  const [paused, setPaused] = useState(false);
  const [sessionExpired, setSessionExpired] = useState(false);
  const [watermarkTime, setWatermarkTime] = useState(new Date());
  const online = useOnlineStatus();
  const submissionStarted = useRef(false);
  const clockOffsetRef = useRef(0);
  // Jawaban yang hanya ada di perangkat (mis. dijawab saat offline lalu halaman
  // di-refresh) perlu dikirim ulang setelah sesi dimuat kembali.
  const localOnlyAnswersRef = useRef<Map<string, string>>(new Map());
  const { queueAnswer, flushAll, state: autoSaveState } = useCBTAutoSave(exam?.user_exam_id ?? null);
  const needsSchoolOptions = tokenGate || Boolean(attemptedToken && schoolContext === null);

  useEffect(() => { api.siteSettings().then(setSettings).catch(() => undefined); }, []);
  useEffect(() => {
    // Handoff dari dashboard memakai sessionStorage supaya token tidak muncul
    // di URL. Tautan lama ?token= tetap dibaca saat inisialisasi state, lalu
    // dibersihkan dari address bar di sini.
    const legacy = consumeLegacyCBTToken();
    if (legacy) rememberCBTToken(examID, legacy);
  }, [examID]);
  useEffect(() => {
    if (result) {
      forgetCBTToken(examID);
      forgetCBTSchool(examID);
    }
  }, [examID, result]);
  useEffect(() => {
    if (!needsSchoolOptions) return;
    let active = true;
    api.schools().then((items) => {
      if (active) setStudentSchools(items.filter((school) => school.is_student));
    }).catch((reason) => {
      if (active) setSchoolsError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat.");
    }).finally(() => {
      if (!active) return;
      setSchoolsLoaded(true);
      setTokenGate(true);
      setStarting(false);
    });
    return () => { active = false; };
  }, [needsSchoolOptions]);
  useEffect(() => {
    if (attemptedToken && schoolContext === null) return;
    let active = true;
    const start = api.startExam(examID, attemptedToken, attemptedToken ? schoolContext ?? undefined : undefined);
    start.then((payload) => {
      if (!active) return;
      const offset = Date.parse(payload.server_time) - Date.now();
      clockOffsetRef.current = offset;
      setClockOffset(offset);
      setTokenGate(false);
      setExam(payload);
      setRemainingSeconds(payload.remaining_seconds);
      setPaused(Boolean(payload.paused));
      // Merge jawaban server + localStorage (local menang jika ada).
      const serverAnswers = payload.answers ?? {};
      const merged: Record<string, string> = { ...serverAnswers };
      const localOnly = new Map<string, string>();
      let doubtfulSet = new Set<string>();
      try {
        const stored = localStorage.getItem(`tka:cbt:${payload.user_exam_id}`);
        if (stored) {
          const parsed = JSON.parse(stored) as StoredExamState;
          for (const [k, v] of Object.entries(parsed.answers ?? {})) {
            if (v) {
              merged[k] = v;
              if (serverAnswers[k] !== v) localOnly.set(k, v);
            }
          }
          doubtfulSet = new Set(parsed.doubtful ?? []);
        }
      } catch { localStorage.removeItem(`tka:cbt:${payload.user_exam_id}`); }
      localOnlyAnswersRef.current = localOnly;
      setAnswers(merged);
      setDoubtful(doubtfulSet);
      // Hydrasi status layar kunci dari server ditangani oleh effect terpisah.
    }).catch((reason: unknown) => {
      if (!active) return;
      const message = reason instanceof Error ? reason.message : "";
      if (message.includes("memerlukan kode rahasia")) {
        setTokenGate(true);
        setTokenInvalid("");
      } else if (message.includes("salah")) {
        setTokenGate(true);
        setTokenInvalid(message);
      } else if (message.includes("pilihan sekolah lain")) {
        setTokenGate(true);
        setSchoolMismatch(true);
        setTokenInvalid(message);
      } else if (message.includes("sekolah tidak tersedia")) {
        setTokenGate(true);
        setTokenInvalid(message);
      } else if (schoolContext === "resume" && message.includes("user exam not found")) {
        forgetCBTSchool(examID);
        setSchoolContext(null);
        setSchoolChoice("personal");
        setTokenGate(true);
        setTokenInvalid("Ujian sebelumnya sudah selesai atau tidak tersedia. Pilih kembali tujuan hasil.");
      } else {
        setTokenGate(false);
        setError(message || "Ujian tidak dapat dimuat.");
      }
    }).finally(() => { if (active) setStarting(false); });
    return () => { active = false; };
  }, [examID, attemptedToken, schoolContext, startAttempt]);

  useEffect(() => {
    if (!exam) return;
    localStorage.setItem(`tka:cbt:${exam.user_exam_id}`, JSON.stringify({ answers, doubtful: [...doubtful] } satisfies StoredExamState));
  }, [answers, doubtful, exam]);

  // Setelah sesi dimuat ulang, kirim kembali jawaban yang sebelumnya hanya
  // tersimpan di perangkat (mis. dijawab saat offline) agar tidak hilang.
  useEffect(() => {
    if (!exam || localOnlyAnswersRef.current.size === 0) return;
    const entries = [...localOnlyAnswersRef.current.entries()];
    localOnlyAnswersRef.current.clear();
    for (const [questionID, selectedOption] of entries) queueAnswer(questionID, selectedOption);
  }, [exam?.user_exam_id, exam, queueAnswer]);

  const submitAttempt = useCallback(async (automatic = false) => {
    if (!exam || submissionStarted.current) return;
    submissionStarted.current = true;
    setSubmitting(true);
    setError("");
    try {
      await flushAll();
      const submitted = await api.submitExam(exam.user_exam_id);
      localStorage.removeItem(`tka:cbt:${exam.user_exam_id}`);
      setResult(submitted);
    } catch (reason) {
      submissionStarted.current = false;
      const message = reason instanceof APIError && reason.networkError
        ? "Jawaban tersimpan di perangkat. Sambungkan internet lalu coba submit kembali."
        : reason instanceof Error ? reason.message : "Ujian gagal disubmit.";
      setError(automatic ? `Waktu habis. ${message}` : message);
    } finally { setSubmitting(false); }
  }, [exam, flushAll]);

  useEffect(() => {
    if (!exam || result) return;
    const update = () => {
      if (paused) return;
      const seconds = Math.max(0, Math.ceil((Date.parse(exam.ends_at) - (Date.now() + clockOffset)) / 1000));
      setRemainingSeconds(seconds);
      if (seconds === 0) void submitAttempt(true);
    };
    update();
    const timer = window.setInterval(update, 250);
    window.addEventListener("focus", update);
    document.addEventListener("visibilitychange", update);
    return () => { window.clearInterval(timer); window.removeEventListener("focus", update); document.removeEventListener("visibilitychange", update); };
  }, [clockOffset, exam, result, submitAttempt, paused]);

  const reportViolation = useCallback((event: AntiCheatEvent) => {
    setViolations((current) => [...current.slice(-49), event]);
  }, []);

  // Penguncian layar hanya berlaku untuk paket mode CBT. Mode sell dan mode
  // lain tidak pernah dikunci. Server tetap menjadi sumber kebenaran.
  const lockEligible = Boolean(exam && !result && exam.screen_lock_enabled && exam.exam_type === "cbt");

  const applyScreenLock = useCallback((payload: ScreenLockResponse) => {
    setScreenLockViolations(payload.violation_count);
    if (!payload.enforced || !payload.locked) {
      setScreenLocked(false);
      setScreenLockSeconds(0);
      return;
    }
    let seconds = payload.lock_seconds;
    if (payload.unlock_until) {
      const remaining = Date.parse(payload.unlock_until) - (Date.now() + clockOffsetRef.current);
      if (remaining <= 0) {
        setScreenLocked(false);
        setScreenLockSeconds(0);
        return;
      }
      seconds = Math.ceil(remaining / 1000);
    }
    if (seconds <= 0) {
      setScreenLocked(false);
      setScreenLockSeconds(0);
      return;
    }
    setScreenLocked(true);
    setScreenLockSeconds(seconds);
  }, []);

  useEffect(() => {
    if (!exam || !exam.screen_lock_enabled || exam.exam_type !== "cbt") return;
    api.examScreenLock(exam.user_exam_id).then(applyScreenLock).catch(() => undefined);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [exam?.user_exam_id, applyScreenLock]);

  const reportScreenLockViolation = useCallback(async (event: string) => {
    if (!exam || result || submissionStarted.current) return;
    if (exam.exam_type !== "cbt" || !exam.screen_lock_enabled) return;
    try {
      applyScreenLock(await api.reportCBTViolation(exam.user_exam_id, event));
    } catch {
      // Gagal menghubungi server: kunci lokal 5 detik tetap dipasang agar
      // siswa tidak melewati layar, lalu terbuka oleh hitung mundur.
      applyScreenLock({
        user_exam_id: exam.user_exam_id,
        locked: true,
        enforced: true,
        lock_seconds: 5,
        violation_count: screenLockViolations + 1,
        server_time: new Date().toISOString(),
      });
    }
  }, [applyScreenLock, exam, result, screenLockViolations]);

  const reportViolationRef = useRef(reportScreenLockViolation);
  useEffect(() => { reportViolationRef.current = reportScreenLockViolation; }, [reportScreenLockViolation]);
  const reportAntiCheatEvent = useCallback((event: AntiCheatEvent) => {
    reportViolation(event);
    if (event.type === "tab_hidden" || event.type === "window_blurred") {
      void reportViolationRef.current(event.type);
    }
  }, [reportViolation]);
  useAntiCheat(lockEligible, reportAntiCheatEvent);

  // Hitung mundur membuka layar otomatis setelah 5 detik.
  useEffect(() => {
    if (!screenLocked) return;
    const timer = window.setInterval(() => {
      setScreenLockSeconds((current) => {
        if (current <= 1) {
          setScreenLocked(false);
          return 0;
        }
        return current - 1;
      });
    }, 1000);
    return () => window.clearInterval(timer);
  }, [screenLocked]);

  // Guru atau admin dapat membuka blokir lebih awal, jadi status ditanyakan
  // ke server selama layar masih terkunci.
  useEffect(() => {
    if (!screenLocked || !exam) return;
    const poll = window.setInterval(() => {
      void api.examScreenLock(exam.user_exam_id).then(applyScreenLock).catch(() => undefined);
    }, 2000);
    return () => window.clearInterval(poll);
  }, [applyScreenLock, exam, screenLocked]);

  // Polling status timer untuk mendeteksi jeda/lanjut dari pengawas.
  const timerUserExamID = exam?.user_exam_id ?? null;
  useEffect(() => {
    if (!timerUserExamID || result) return;
    let active = true;
    const poll = async () => {
      try {
        const t = await api.examTimer(timerUserExamID);
        if (!active) return;
        const offset = Date.parse(t.server_time) - Date.now();
        clockOffsetRef.current = offset;
        setClockOffset(offset);
        setPaused(t.paused);
        setRemainingSeconds(t.remaining_seconds);
        setExam((prev) => {
          if (!prev) return prev;
          // Jangan buat objek baru bila nilainya sama: dependency effect ini
          // memakai id sesi, tetapi pembaruan objek tanpa guard pernah memicu
          // polling berulang tanpa jeda.
          if (prev.ends_at === t.expires_at && prev.remaining_seconds === t.remaining_seconds) return prev;
          return { ...prev, ends_at: t.expires_at, remaining_seconds: t.remaining_seconds };
        });
      } catch { /* ignore */ }
    };
    void poll();
    const id = window.setInterval(() => void poll(), 5000);
    return () => { active = false; window.clearInterval(id); };
  }, [timerUserExamID, result]);

  // Dengarkan sesi berakhir tanpa redirect paksa di halaman ujian.
  useEffect(() => {
    const handler = () => setSessionExpired(true);
    window.addEventListener(SESSION_INVALID_EVENT, handler);
    return () => window.removeEventListener(SESSION_INVALID_EVENT, handler);
  }, []);

  // Anti-cheat: blokir copy/paste/klik kanan/shortcut dan coba full-screen.
  useEffect(() => {
    if (result && document.fullscreenElement) {
      document.exitFullscreen?.().catch(() => undefined);
    }
    if (!exam || result) return;
    const block = (event: Event) => { event.preventDefault(); };
    const keyBlock = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.metaKey) {
        const key = event.key.toLowerCase();
        if (["c", "v", "x", "u", "s", "p", "a"].includes(key)) event.preventDefault();
      }
      if (event.key === "F12" || (event.ctrlKey && event.shiftKey && ["i", "j", "c"].includes(event.key.toLowerCase()))) {
        event.preventDefault();
      }
    };
    document.addEventListener("contextmenu", block);
    document.addEventListener("copy", block);
    document.addEventListener("cut", block);
    document.addEventListener("paste", block);
    document.addEventListener("keydown", keyBlock);
    const requestFullscreen = () => {
      if (!document.fullscreenElement) {
        document.documentElement.requestFullscreen?.().catch(() => undefined);
      }
    };
    requestFullscreen();
    const onFullscreenChange = () => {
      if (!document.fullscreenElement) requestFullscreen();
    };
    document.addEventListener("fullscreenchange", onFullscreenChange);
    return () => {
      document.removeEventListener("contextmenu", block);
      document.removeEventListener("copy", block);
      document.removeEventListener("cut", block);
      document.removeEventListener("paste", block);
      document.removeEventListener("keydown", keyBlock);
      document.removeEventListener("fullscreenchange", onFullscreenChange);
    };
  }, [exam, result]);

  useEffect(() => {
    const id = window.setInterval(() => setWatermarkTime(new Date()), 60000);
    return () => window.clearInterval(id);
  }, []);

  // Peringatan native browser agar tab tidak ditutup begitu saja saat terkunci.
  useEffect(() => {
    if (!screenLocked) return;
    const warn = (event: BeforeUnloadEvent) => { event.preventDefault(); event.returnValue = ""; };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [screenLocked]);

  const question = exam?.questions[index];
  const formattedTime = useMemo(() => {
    const hours = Math.floor(remainingSeconds / 3600);
    const minutes = Math.floor((remainingSeconds % 3600) / 60);
    const seconds = remainingSeconds % 60;
    return hours > 0 ? `${hours}:${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}` : `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
  }, [remainingSeconds]);

  function selectAnswer(questionID: string, selectedOption: string) {
    setAnswers((current) => ({ ...current, [questionID]: selectedOption }));
    queueAnswer(questionID, selectedOption);
  }

  function toggleMultipleAnswer(questionID: string, key: string) {
    const selected = new Set((answers[questionID] ?? "").split(",").filter(Boolean));
    if (selected.has(key)) selected.delete(key); else selected.add(key);
    if (selected.size > 0) selectAnswer(questionID, [...selected].sort().join(","));
  }

  function selectCategoryAnswer(questionID: string, statementKey: string, category: string) {
    const selected = Object.fromEntries((answers[questionID] ?? "").split(";").map((part) => part.split("=", 2)).filter((part) => part.length === 2));
    selected[statementKey] = category;
    selectAnswer(questionID, Object.keys(selected).sort().map((key) => `${key}=${selected[key]}`).join(";"));
  }

  function toggleDoubtful(questionID: string) {
    setDoubtful((current) => {
      const next = new Set(current);
      if (next.has(questionID)) next.delete(questionID); else next.add(questionID);
      return next;
    });
  }

  if (result) return <main className="auth"><section className="card result-card"><p className="eyebrow">Hasil ujian</p><div className="result-score">{result.total_score.toFixed(2)}</div><h2 className={result.passed ? "passed" : "failed"}>{scoreCategory(result.total_score, settings?.score_categories).label}</h2><p>Passing score: {result.passing_score}</p><div className="actions"><Link className="button" href={`/dashboard/results/${result.user_exam_id}`}>Lihat analitik</Link><Link className="button secondary" href="/dashboard">Dashboard</Link></div></section></main>;
  const schoolChoiceAvailable = schoolChoice === "personal" || studentSchools.some((school) => school.id === schoolChoice);
  if (tokenGate && !exam) return <main className="auth"><section className="card exam-token-card">
    <p className="eyebrow">Ujian CBT</p><h2>Mulai ujian</h2>
    <p className="auth-intro">Masukkan token dari pengawas dan pilih apakah hasil dibagikan ke sekolah.</p>
    {tokenInvalid && <p className="error" role="alert">{tokenInvalid}</p>}
    {schoolsError && <p className="error" role="alert">Daftar sekolah gagal dimuat: {schoolsError}. Anda tetap dapat memilih ujian mandiri.</p>}
    <form onSubmit={(event) => {
      event.preventDefault();
      const token = cbtToken.trim().toUpperCase();
      rememberCBTToken(examID, token);
      rememberCBTSchool(examID, schoolChoice);
      setTokenInvalid(""); setError(""); setSchoolMismatch(false); setStarting(true);
      setSchoolContext(schoolChoice); setAttemptedToken(token); setStartAttempt((attempt) => attempt + 1);
    }}>
      <label htmlFor="cbt-token">Token CBT</label>
      <input id="cbt-token" className="exam-token-input" autoFocus value={cbtToken} onChange={(event) => setCbtToken(event.target.value.toUpperCase().replace(/[^A-Z0-9]/g, ""))} maxLength={8} placeholder="cth: 9K4PT2" required />
      <label htmlFor="cbt-school">Bagikan hasil ke</label>
      <select id="cbt-school" value={schoolChoice} onChange={(event) => setSchoolChoice(event.target.value)} disabled={!schoolsLoaded || starting}>
        <option value="personal">Tidak dibagikan (mandiri)</option>
        {!schoolChoiceAvailable && <option value={schoolChoice} disabled>Sekolah sebelumnya tidak tersedia; pilih ulang</option>}
        {studentSchools.map((school) => <option key={school.id} value={school.id}>{school.name}</option>)}
      </select>
      <p className="muted">Pilihan berlaku untuk ujian ini dan tidak dapat diubah setelah mulai. Kelas aktif saat mulai dicatat sebagai riwayat.</p>
      <button className="button full" type="submit" disabled={starting || !schoolsLoaded || !schoolChoiceAvailable}>{starting ? "Memeriksa..." : "Mulai ujian"}</button>
    </form>
    {schoolMismatch && <button className="button secondary full" type="button" disabled={starting} onClick={() => {
      rememberCBTSchool(examID, "resume");
      setTokenInvalid(""); setStarting(true); setSchoolContext("resume"); setStartAttempt((attempt) => attempt + 1);
    }}>Lanjutkan dengan pilihan awal</button>}
    <Link className="button secondary exam-token-back" href="/dashboard">Kembali ke dashboard</Link>
  </section></main>;
  if (!exam && error) return <main className="auth"><section className="card"><p className="error">{error}</p><Link className="button secondary" href="/dashboard">Kembali</Link></section></main>;
  if (!exam) return <main className="auth"><div className="exam-loader"/><p>Menyiapkan ujian dan menyinkronkan waktu...</p></main>;
  if (!question) return <main className="auth"><p className="error">Soal tidak tersedia.</p></main>;

  const isAnswered = (item: typeof exam.questions[number]) => {
    const answer = answers[item.id] ?? "";
    if (item.question_type === "multiple_choice") return answer.split(",").filter(Boolean).length >= 2;
    if (item.question_type === "category") return answer.split(";").filter(Boolean).length === item.options.length;
    if (item.question_type === "essay") return answer.trim() !== "";
    return answer !== "";
  };
  const answeredCount = exam.questions.filter(isAnswered).length;
  const doubtfulCount = exam.questions.filter((item) => doubtful.has(item.id)).length;
  const unansweredCount = Math.max(0, exam.questions.length - answeredCount);
  const timerState = remainingSeconds <= 120 ? "critical" : remainingSeconds <= 600 ? "warn" : "";
  const watermarkName = tokenStore.getUser()?.name || tokenStore.getUser()?.email || "Peserta";
  const watermarkText = `${watermarkName} · ${watermarkTime.toLocaleString("id-ID")}`;
  return <main className="cbt-page">
    <div aria-hidden="true" style={{position:"fixed",inset:0,pointerEvents:"none",zIndex:5,overflow:"hidden",opacity:0.12}}>
      {Array.from({length:8}).map((_,i) => (
        <div key={i} style={{position:"absolute",top:`${i*14}%`,left:"-10%",transform:"rotate(-30deg)",whiteSpace:"nowrap",fontSize:28,fontWeight:700,color:"#fff",letterSpacing:3,lineHeight:2.2}}>{Array.from({length:4}).map((_,j) => <span key={j} style={{marginRight:80}}>{watermarkText}</span>)}</div>
      ))}
    </div>
    {!online && <div className="connection-banner offline">Offline — jawaban ditahan di perangkat dan dikirim otomatis saat tersambung.</div>}
    {paused && <div className="connection-banner saved">Ujian sedang dijeda oleh pengawas. Waktu berhenti sementara.</div>}
    {online && autoSaveState === "saved" && <div className="connection-banner saved">Jawaban tersimpan</div>}
    <div className="container">
      <header className="exam-header">
        <div><div className="brand"><BrandLogo logoDataURL={settings?.logo_data_url}/>{settings?.platform_name??""}</div><p>{exam.title}</p></div>
        <div className={`timer-box ${timerState}`} aria-live="polite"><small>{timerState === "critical" ? "Waktu hampir habis" : timerState === "warn" ? "Perhatikan sisa waktu" : "Sisa waktu server"}</small><strong>{formattedTime}</strong></div>
      </header>
      {error && <div className="error exam-error">{error}<button onClick={() => void submitAttempt(false)} disabled={!online || submitting}>Coba submit lagi</button></div>}
      <div className="exam-shell">
        <section className="card question-card">
          <div className="question-meta"><span>{question.subject_name}</span><span>Soal {index + 1} dari {exam.questions.length}</span></div>
          {question.presentation_type === "group" && <div className="group-stimulus"><small>Stimulus {question.group_code}</small><RichText content={question.stimulus_text}/><QuestionMedia image={question.stimulus_image_url} alt="Gambar stimulus soal"/></div>}
          <div className="question-content"><RichText content={question.content_text}/><QuestionMedia image={question.question_image_url} audio={question.question_audio_url} video={question.question_video_url} alt="Media pertanyaan"/></div>
          {question.question_type === "single_choice" && <div className="answer-list">{question.options.map((option) => <button type="button" className={`option ${answers[question.id] === option.key ? "selected" : ""}`} onClick={() => selectAnswer(question.id, option.key)} key={option.key}><span className="option-key">{option.key}</span><span><RichText content={option.content}/><QuestionMedia image={option.image_url} alt={`Gambar pilihan ${option.key}`}/></span></button>)}</div>}
          {question.question_type === "essay" && <><p className="answer-instruction">Tuliskan jawaban uraian Anda.</p><textarea className="essay-answer" value={answers[question.id] ?? ""} onChange={(event) => selectAnswer(question.id, event.target.value)} placeholder="Ketik jawaban esai Anda di sini..." rows={8}/></>}
          {question.question_type === "multiple_choice" && <><p className="answer-instruction">Pilih semua jawaban yang benar.</p><div className="answer-list">{question.options.map((option) => { const selected = (answers[question.id] ?? "").split(",").includes(option.key); return <button type="button" role="checkbox" aria-checked={selected} aria-label={`Pilih jawaban ${option.key}`} className={`option multi ${selected ? "selected" : ""}`} onClick={() => toggleMultipleAnswer(question.id, option.key)} key={option.key}><span className="option-key" aria-hidden="true">{selected ? "✓" : ""}</span><span><RichText content={option.content}/><QuestionMedia image={option.image_url} alt={`Gambar pilihan ${option.key}`}/></span></button>; })}</div></>}
          {question.question_type === "category" && <><p className="answer-instruction">Tentukan kategori untuk setiap pernyataan.</p><div className="category-answer-table">{question.options.map((option) => { const selected = Object.fromEntries((answers[question.id] ?? "").split(";").map((part) => part.split("=", 2)).filter((part) => part.length === 2))[option.key]; return <div className="category-answer-row" key={option.key}><div><b>{option.key}</b><span><RichText content={option.content}/><QuestionMedia image={option.image_url} alt={`Gambar pernyataan ${option.key}`}/></span></div><div>{question.category_labels.map((label) => <button type="button" className={selected === label ? "selected" : ""} onClick={() => selectCategoryAnswer(question.id, option.key, label)} key={label}>{label}</button>)}</div></div>; })}</div></>}
          <footer className="exam-actions">
            <button className="button secondary" disabled={index === 0} onClick={() => setIndex((value) => value - 1)}>Sebelumnya</button>
            <button type="button" className={`doubt-button ${doubtful.has(question.id) ? "active" : ""}`} aria-pressed={doubtful.has(question.id)} onClick={() => toggleDoubtful(question.id)}>⚑ {doubtful.has(question.id) ? "Batalkan Ragu-ragu" : "Ragu-ragu"}</button>
            {index < exam.questions.length - 1
              ? <button className="button" onClick={() => setIndex((value) => value + 1)}>Berikutnya</button>
              : <button className="button submit-button" disabled={submitting || confirmSubmit} onClick={() => setConfirmSubmit(true)}>{submitting ? "Mengirim..." : "Selesai Ujian"}</button>}
          </footer>
        </section>
        <aside className="card question-panel" aria-label="Navigasi soal">
          <div className="panel-summary-cat">
            <div className="panel-count done"><strong>{answeredCount}</strong><span>Terjawab</span></div>
            <div className="panel-count doubtful"><strong>{doubtfulCount}</strong><span>Ragu-ragu</span></div>
            <div className="panel-count empty"><strong>{unansweredCount}</strong><span>Belum</span></div>
          </div>
          <p className="panel-total">Total {exam.questions.length} soal</p>
          <div className="numbers" role="navigation" aria-label="Nomor soal">{exam.questions.map((item, itemIndex) => {
            const status = doubtful.has(item.id) ? "doubtful" : isAnswered(item) ? "done" : "empty";
            const statusText = status === "doubtful" ? "ragu-ragu" : status === "done" ? "terjawab" : "belum dijawab";
            return <button type="button" aria-label={`Soal ${itemIndex + 1}, ${statusText}${itemIndex === index ? ", sedang dibuka" : ""}`} aria-current={itemIndex === index ? "true" : undefined} className={`number ${status} ${itemIndex === index ? "current" : ""}`} onClick={() => setIndex(itemIndex)} key={item.id}>{itemIndex + 1}</button>;
          })}</div>
          <div className="legend" aria-label="Keterangan status soal"><span><i className="done" aria-hidden="true"/>Terjawab</span><span><i className="doubtful" aria-hidden="true"/>Ragu-ragu</span><span><i aria-hidden="true"/>Belum</span></div>
          <button type="button" className="button submit-button panel-finish" disabled={submitting || confirmSubmit} onClick={() => setConfirmSubmit(true)}>{submitting ? "Mengirim..." : "Selesai Ujian"}</button>
          <p className="security-note">Mode ujian aktif · {violations.length} aktivitas keluar halaman tercatat</p>
        </aside>
      </div>
    </div>
    {confirmSubmit && createPortal(<div className="verify-modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget && !submitting) setConfirmSubmit(false); }}><section className="verify-modal submit-summary-modal" role="dialog" aria-modal="true" aria-labelledby="submit-exam-title" onMouseDown={(event) => event.stopPropagation()}><button type="button" className="verify-modal-close" disabled={submitting} onClick={() => setConfirmSubmit(false)}>×</button><p className="eyebrow">Selesai Ujian</p><h2 id="submit-exam-title">Periksa status pengerjaan Anda</h2><p className="muted">Pastikan jawaban sudah sesuai sebelum dikumpulkan. Setelah dikumpulkan, jawaban tidak dapat diubah.</p><div className="submit-summary-grid" aria-label="Ringkasan status soal">
            <div className="submit-summary-item done"><strong>{answeredCount}</strong><span>Terjawab</span></div>
            <div className="submit-summary-item empty"><strong>{unansweredCount}</strong><span>Belum terjawab</span></div>
            <div className="submit-summary-item doubtful"><strong>{doubtfulCount}</strong><span>Ragu-ragu</span></div>
          </div>
          {unansweredCount > 0 && <p className="submit-summary-warning">Masih ada {unansweredCount} soal belum terjawab. Anda tetap dapat mengumpulkan ujian sekarang.</p>}
          <div className="verify-modal-actions"><button type="button" className="verify-cancel" disabled={submitting} onClick={() => setConfirmSubmit(false)}>Kembali ke ujian</button><button type="button" className="verify-confirm-approve" disabled={submitting} onClick={() => { setConfirmSubmit(false); void submitAttempt(false); }}>{submitting ? "Mengirim..." : "Ya, kumpulkan ujian"}</button></div></section></div>, document.body)}
    {screenLocked && createPortal(<div className="screen-lock-backdrop" role="alertdialog" aria-modal="true" aria-labelledby="screen-lock-title" onContextMenu={(event) => event.preventDefault()}><section className="screen-lock-card"><svg className="screen-lock-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M17 9V7a5 5 0 0 0-10 0v2H5v12h14V9h-2Zm-8-2a3 3 0 0 1 6 0v2H9V7Z"/></svg><h2 id="screen-lock-title">Layar terkunci</h2><p>Anda terdeteksi meninggalkan halaman ujian. Layar akan terbuka otomatis, atau hubungi pengawas untuk dibuka.</p><div className="screen-lock-countdown" aria-live="assertive">{screenLockSeconds}</div><small>Pelanggaran tercatat: {screenLockViolations}</small></section></div>, document.body)}
    {sessionExpired && createPortal(<div className="verify-modal-backdrop" role="presentation"><section className="verify-modal" role="dialog" aria-modal="true"><p className="eyebrow">Sesi berakhir</p><h2>Sesi Anda berakhir</h2><p className="muted">Silakan masuk kembali untuk melanjutkan ujian. Jawaban yang sudah tersimpan tetap aman.</p><div className="verify-modal-actions"><Link className="button" href="/login?reason=session-expired">Masuk kembali</Link></div></section></div>, document.body)}
  </main>;
}
