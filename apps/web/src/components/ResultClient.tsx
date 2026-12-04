"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import BrandLogo from "./BrandLogo";
import StudentMenu from "./StudentMenu";
import NotificationBell from "./NotificationBell";
import Breadcrumb from "./Breadcrumb";
import StudentBottomNav from "./StudentBottomNav";
import { useEffect, useState } from "react";
import RichText from "@/components/RichText";
import QuestionMedia from "@/components/QuestionMedia";
import { AnswerReview, api, ExamResult, SiteSettings, scoreCategory } from "@/services/api";

export default function ResultClient({ attemptID }: { attemptID: string }) {
  const router = useRouter();
  const [settings, setSettings] = useState<SiteSettings>();
  const [result, setResult] = useState<ExamResult>();
  const [error, setError] = useState("");
  const [reviewIndex, setReviewIndex] = useState(0);
  const [loggingOut, setLoggingOut] = useState(false);
  useEffect(() => { api.siteSettings().then(setSettings).catch(() => undefined); }, []);
  useEffect(() => { api.examResult(attemptID).then(setResult).catch((reason) => setError(reason instanceof Error ? reason.message : "Hasil tidak dapat dimuat.")); }, [attemptID]);
  async function logout() {
    if (loggingOut) return;
    setLoggingOut(true);
    try { await api.logout(); } finally { router.replace("/"); }
  }
  if (error) return <main className="auth"><section className="card"><p className="error">{error}</p><Link className="button secondary" href="/dashboard">Kembali</Link></section></main>;
  if (!result) return <main className="auth"><div className="exam-loader"/><p>Menyiapkan hasil dan pembahasan...</p></main>;
  const reviewAvailable = result.review_available !== false;
  return <main className="student-shell"><div className="container result-page"><nav className="dashboard-nav"><Link className="brand" href="/dashboard"><BrandLogo logoDataURL={settings?.logo_data_url}/>{settings?.platform_name??""}</Link><span className="nav-actions"><NotificationBell/><StudentMenu active="belajar" loggingOut={loggingOut} onLogout={() => void logout()} /></span></nav>
    <Breadcrumb items={[{ label: "Belajar saya", href: "/dashboard?view=belajar" }, { label: "Hasil ujian" }]}/>
    {result.review_available !== false && <section className="card review-section"><div className="review-heading"><div><p className="eyebrow">Analisis per bab</p><h2>Kekuatan dan area belajar</h2><p className="muted">Skor dihitung dari jawaban benar pada setiap bab pelajaran.</p></div></div>{result.chapters.length ? <div className="analytics-grid">{result.chapters.map((chapter)=><div className="subject-score" key={chapter.chapter_name}><b>{chapter.chapter_name}</b><span>{chapter.score.toFixed(2)}%</span><progress value={chapter.score} max="100"/><small>{chapter.correct_answers} benar · {chapter.wrong_answers} salah · {chapter.unanswered} kosong dari {chapter.total_questions} soal</small></div>)}</div> : <p className="muted">Belum ada bab pelajaran pada soal ujian ini.</p>}</section>}
    <header className="card result-hero"><div><p className="eyebrow">Hasil ujian · {result.scoring_method === "irt_2pl" ? "IRT 2PL" : "Skor berbobot"}</p><h2>{result.title}</h2><div className="result-summary"><span className="correct"><b>{result.correct_answers}</b> Benar</span><span className="wrong"><b>{result.wrong_answers}</b> Salah</span><span className="empty"><b>{result.unanswered}</b> Kosong</span><span><b>{result.passing_score}</b> Nilai minimum</span></div></div><div className={`score-ring ${result.passed ? "passed" : "failed"}`}><strong>{result.total_score.toFixed(2)}</strong><span>{scoreCategory(result.total_score, settings?.score_categories).label}</span></div>{reviewAvailable && <button className="button secondary" type="button" onClick={() => window.print()}>Cetak hasil</button>}</header>
    {result.review_available === false ? <section className="card review-section"><div className="review-heading"><div><p className="eyebrow">Analisis dan pembahasan</p><h2>Pembahasan belum tersedia</h2><p className="muted">Nilai kamu sudah dirilis. Analitik, pembahasan soal, dan cetak hasil lengkap akan tersedia setelah penyelenggara mempublikasikannya.</p></div></div></section> : <section className="review-section"><div className="review-heading"><div><p className="eyebrow">Analisis dan pembahasan</p><h2>Review setiap soal</h2><p className="muted">Pilih nomor untuk melihat soal, jawaban, dan pembahasannya.</p></div><span>{result.review.length} soal</span></div>{result.review.length ? <div className="review-browser"><div className="review-browser-main"><QuestionReviewCard item={result.review[reviewIndex]} index={reviewIndex} total={result.review.length}/><div className="review-navigation-actions"><button className="button secondary" disabled={reviewIndex===0} onClick={()=>setReviewIndex((current)=>Math.max(0,current-1))}>← Sebelumnya</button><span>Soal <b>{reviewIndex+1}</b> dari {result.review.length}</span><button className="button" disabled={reviewIndex===result.review.length-1} onClick={()=>setReviewIndex((current)=>Math.min(result.review.length-1,current+1))}>Selanjutnya →</button></div></div><aside className="card review-number-panel"><div><p className="review-analysis-title">Navigasi soal</p><span className="muted">Pilih nomor soal</span></div><div className="review-number-grid">{result.review.map((item,index)=>{const status=!item.selected_option?"empty":item.is_correct?"correct":"wrong";return <button type="button" className={`${status} ${reviewIndex===index?"current":""}`} aria-label={`Soal ${index+1}, ${status==="correct"?"benar":status==="wrong"?"salah":"tidak dijawab"}`} aria-current={reviewIndex===index?"true":undefined} onClick={()=>setReviewIndex(index)} key={item.question_id}>{index+1}</button>})}</div><div className="review-number-legend"><span><i className="correct"/>Benar</span><span><i className="wrong"/>Salah</span><span><i className="empty"/>Kosong</span></div></aside></div> : <div className="card empty-state">Belum ada soal yang dapat direview.</div>}</section>}
  </div><div className="question-bank-print"><div className="print-watermark">HASIL UJIAN · {result.title} · {new Date().toLocaleString("id-ID")}</div><header><p>HASIL UJIAN</p><h1>{result.title}</h1><div><span>Skor: {result.total_score.toFixed(2)}</span><span>Lulus: {result.passing_score}</span><span>{scoreCategory(result.total_score, settings?.score_categories).label}</span></div></header><div className="print-student"><span>{result.correct_answers} benar · {result.wrong_answers} salah · {result.unanswered} kosong</span></div>{reviewAvailable ? result.review.map((q,idx) => <div key={q.question_id} className="print-question"><span className="print-question-number">{idx+1}</span><div><p><RichText content={q.content_text}/></p><small>Jawaban siswa: <span className={q.is_correct ? "answer-correct" : "answer-wrong"}>{q.selected_option || "-"}</span> | Kunci: <span className="answer-correct">{q.correct_answer}</span> | <span className={q.is_correct ? "answer-correct" : "answer-wrong"}>{q.is_correct ? "Benar" : "Salah"}</span></small>{q.explanation_text && <p><small>Pembahasan: <RichText content={q.explanation_text}/></small></p>}</div></div>) : <p className="print-student">Pembahasan belum dipublikasikan. Cetakan ini hanya menampilkan ringkasan nilai.</p>}<footer style={{marginTop:25,paddingTop:8,borderTop:"1px solid #aaa",color:"#555",fontSize:"8pt",textAlign:"center"}}>Dicetak: {new Date().toLocaleString("id-ID")}</footer></div><StudentBottomNav active="belajar"/></main>;
}

function QuestionReviewCard({ item, index, total }: { item: AnswerReview; index: number; total: number }) {
  const unanswered = !item.selected_option;
  const isEssay = item.question_type === "essay";
  const selectedKeys = new Set((item.selected_option ?? "").split(",").filter(Boolean));
  const correctKeys = new Set(item.correct_answer.split(",").filter(Boolean));
  const selectedCategories = parseCategoryAnswer(item.selected_option);
  const correctCategories = parseCategoryAnswer(item.correct_answer);
  const status = unanswered ? "empty" : item.is_correct ? "correct" : "wrong";
  const statusIcon = isEssay && !unanswered ? "…" : status === "correct" ? "✓" : status === "wrong" ? "×" : "–";
  const statusLabel = isEssay && !unanswered ? "Belum dinilai" : status === "correct" ? "Benar" : status === "wrong" ? "Salah" : "Tidak dijawab";
  return <article className={`card review-question-card ${status}`}>
    <header className="review-question-header"><div className="question-meta"><span>{item.subject_name}{item.chapter_name ? ` · ${item.chapter_name}` : ""}</span><span>Soal {index + 1} dari {total}</span></div><span className={`review-status ${status}`}><i aria-hidden="true">{statusIcon}</i>{statusLabel}</span></header>
    <div className="review-question-main">
      {item.presentation_type === "group" && <div className="group-stimulus"><small>Stimulus {item.group_code}</small><RichText content={item.stimulus_text ?? ""}/><QuestionMedia image={item.stimulus_image_url} alt="Gambar stimulus soal"/></div>}
      <div className="question-content"><RichText content={item.content_text}/><QuestionMedia image={item.question_image_url} audio={item.question_audio_url} video={item.question_video_url} alt="Media pertanyaan"/></div>
      {item.question_type === "multiple_choice" && <p className="answer-instruction">Soal pilihan ganda kompleks · dapat memiliki lebih dari satu jawaban benar.</p>}
      {item.question_type === "essay" && <p className="answer-instruction">Soal esai · dinilai manual oleh guru.</p>}
      {item.question_type === "essay" ? <div className="review-essay"><div className="essay-block student"><small>Jawaban Anda</small><p>{item.selected_option || "—"}</p></div><div className="essay-block reference"><small>Referensi jawaban</small><p>{item.correct_answer}</p></div></div> : item.question_type !== "category" ? <div className="review-answer-list">{item.options.map((option) => {
        const selected = selectedKeys.has(option.key);
        const correct = correctKeys.has(option.key);
        return <div className={`review-option ${item.question_type === "multiple_choice" ? "multi " : ""}${selected?"selected":""} ${correct?"correct-key":""} ${selected&&!correct?"wrong-choice":""}`} key={option.key}><span className="option-key" aria-hidden={item.question_type === "multiple_choice" || undefined}>{item.question_type === "multiple_choice" ? (selected ? "✓" : "") : option.key}</span><span className="review-option-content"><RichText content={option.content}/><QuestionMedia image={option.image_url} alt={`Gambar pilihan ${option.key}`}/></span><span className="review-option-markers">{selected&&<small className="your-answer">Jawaban Anda</small>}{correct&&<small className="key-answer">Kunci</small>}</span></div>;
      })}</div> : <div className="review-category-list">{item.options.map((option) => <div className="review-category-row" key={option.key}><div><b>{option.key}</b><span><RichText content={option.content}/><QuestionMedia image={option.image_url} alt={`Gambar pernyataan ${option.key}`}/></span></div><div>{(item.category_labels ?? []).map((label) => { const selected = selectedCategories[option.key] === label; const correct = correctCategories[option.key] === label; return <span className={`review-category-choice ${selected?"selected":""} ${correct?"correct-key":""} ${selected&&!correct?"wrong-choice":""}`} key={label}>{label}{selected&&<small>Jawaban Anda</small>}{correct&&<small>Kunci</small>}</span>; })}</div></div>)}</div>}
    </div>
    <div className="review-analysis">
      <div className="review-analysis-facts"><p className="review-analysis-title">Hasil jawaban</p><dl><div><dt>Hasil</dt><dd className={status}>{status === "correct" ? "Jawaban benar" : isEssay && !unanswered ? "Menunggu penilaian manual" : status === "wrong" ? "Jawaban belum tepat" : "Belum dijawab"}</dd></div><div><dt>Jawaban Anda</dt><dd>{formatAnswer(item.selected_option, isEssay)}</dd></div><div><dt>Kunci jawaban</dt><dd>{formatAnswer(item.correct_answer, isEssay)}</dd></div><div><dt>Bobot soal</dt><dd>{item.score_weight}</dd></div></dl></div>
      <div className="review-explanation"><p className="review-analysis-title">Pembahasan</p><RichText content={item.explanation_text || "Pembahasan belum tersedia."}/>{item.explanation_video_url&&<a className="button secondary" href={item.explanation_video_url} target="_blank" rel="noreferrer">Tonton video pembahasan</a>}</div>
    </div>
  </article>;
}

function parseCategoryAnswer(value?: string) {
  return Object.fromEntries((value ?? "").split(";").map((part) => part.split("=", 2)).filter((part) => part.length === 2));
}

function formatAnswer(value?: string, raw = false) {
  if (!value) return "—";
  if (raw) return value;
  if (value.includes("=")) return value.split(";").map((part) => part.replace("=", ": ")).join(" · ");
  return value.split(",").join(", ");
}
