"use client";

import { forwardRef, useImperativeHandle, useState } from "react";
import { ExamEntry, MasterItem, PassingMode, ScoreCategory, Status, passingScoreFromCategories } from "@/services/api";

type PackageExamFieldsProps = {
  defaultExam?: Partial<ExamEntry>;
  mapels: MasterItem[];
  academicYears: MasterItem[];
  showHint?: boolean;
  defaults?: { duration_minutes: number; total_questions: number; passing_score: number };
  categories?: ScoreCategory[];
};

export const PackageExamFields = forwardRef<{ getValues: () => ExamEntry }, PackageExamFieldsProps>(
  function PackageExamFields({ defaultExam, mapels, academicYears, showHint = true, defaults, categories = [] }, ref) {
    const sortedCategories = [...categories].sort((a, b) => b.min_score - a.min_score);
    const passingCategory = sortedCategories.find((item) => item.is_passing);
    const categoryThreshold = passingScoreFromCategories(categories);
    const initialMode: PassingMode = defaultExam?.passing_mode ?? "manual";
    const initialManualScore = defaultExam?.passing_score ?? defaults?.passing_score ?? 50;
    const [manualScore, setManualScore] = useState(initialManualScore);
    const [exam, setExam] = useState<ExamEntry>({
      title: defaultExam?.title ?? "",
      mapel_id: defaultExam?.mapel_id && mapels.some((item) => item.id === defaultExam.mapel_id) ? defaultExam.mapel_id : mapels[0]?.id ?? "",
      tahun_ajaran_id: defaultExam?.tahun_ajaran_id && academicYears.some((item) => item.id === defaultExam.tahun_ajaran_id) ? defaultExam.tahun_ajaran_id : academicYears[0]?.id ?? "",
      duration_minutes: defaultExam?.duration_minutes ?? 60,
      total_questions: defaultExam?.total_questions ?? defaults?.total_questions ?? 20,
      passing_score: initialMode === "category" ? categoryThreshold : initialManualScore,
      passing_mode: initialMode,
      status: defaultExam?.status ?? "active",
      shuffle_questions: defaultExam?.shuffle_questions ?? false,
      shuffle_options: defaultExam?.shuffle_options ?? false,
    });
    useImperativeHandle(ref, () => ({ getValues: () => exam }), [exam]);
    function update(field: keyof ExamEntry, value: string | number | boolean) {
      setExam((current) => ({ ...current, [field]: value }));
    }
    function changeMode(mode: PassingMode) {
      setExam((current) => ({ ...current, passing_mode: mode, passing_score: mode === "category" ? categoryThreshold : manualScore }));
    }
    const formatScore = (score: number) => score.toLocaleString("id-ID", { maximumFractionDigits: 2 });
    const categorySummary = sortedCategories.map((item) => `${item.nama} ≥ ${formatScore(item.min_score)}`).join(" · ");
    return <div className="bundle-section">
      <h3>Detail Ujian</h3>
      <label>Mapel</label>
      <select value={exam.mapel_id} onChange={(event) => update("mapel_id", event.target.value)} required>
        {mapels.map((item) => <option key={item.id} value={item.id}>{item.nama}</option>)}
      </select>
      <label>Tahun Ajaran</label>
      <select value={exam.tahun_ajaran_id} onChange={(event) => update("tahun_ajaran_id", event.target.value)} required>
        {academicYears.map((item) => <option key={item.id} value={item.id}>{item.nama}</option>)}
      </select>
      <div className="form-grid">
        <div><label>Durasi (menit)</label><input type="number" min="1" value={exam.duration_minutes} onChange={(event) => update("duration_minutes", Number(event.target.value))} required /></div>
        <div><label>Jumlah soal</label><input type="number" min="1" value={exam.total_questions} onChange={(event) => update("total_questions", Number(event.target.value))} required /><small className="muted">Jumlah soal yang diambil dari bank soal (maks. jumlah soal tersedia).</small></div>
        <div><label>Mode nilai lulus</label><select value={exam.passing_mode} onChange={(event) => changeMode(event.target.value as PassingMode)}><option value="manual">Passing Grade Skor Sendiri</option><option value="category">Kategori Ambang Nilai</option></select><small className="muted">{exam.passing_mode === "category" ? `Lulus jika skor ≥ ${formatScore(categoryThreshold)} (${passingCategory?.nama ?? "kategori lulus"}).${categorySummary ? ` Ambang: ${categorySummary}.` : ""}` : "Atur nilai lulus manual."}</small></div>
        {exam.passing_mode === "manual" && <div><label>Nilai lulus</label><input type="number" min="0" max="100" step="0.01" value={manualScore} onChange={(event) => { const score = Number(event.target.value); setManualScore(score); update("passing_score", score); }} required /></div>}
        <div><label>Status ujian</label><select value={exam.status} onChange={(event) => update("status", event.target.value as Status)}><option value="active">Aktif</option><option value="inactive">Nonaktif</option></select></div>
      </div>
      <div className="form-grid">
        <label className="checkbox-label"><input type="checkbox" checked={exam.shuffle_questions} onChange={(event) => update("shuffle_questions", event.target.checked)} /> Acak urutan soal per peserta</label>
        <label className="checkbox-label"><input type="checkbox" checked={exam.shuffle_options} onChange={(event) => update("shuffle_options", event.target.checked)} /> Acak urutan opsi per peserta</label>
      </div>
      <p className="form-helper">Setiap peserta menerima urutan soal dan opsi yang berbeda agar jawaban antar-peserta sulit ditiru.</p>
      {showHint && <p className="muted">Isi soal nanti di dalam paket, setelah paket dibuat.</p>}
    </div>;
  },
);
