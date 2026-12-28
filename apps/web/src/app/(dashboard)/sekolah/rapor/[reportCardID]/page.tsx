"use client";

import { useEffect, useState } from "react";
import { api, ReportApproval, ReportAttendance, ReportCardSummary, ReportExtracurricular, ReportGrade, ReportNote, School, tokenStore, User } from "@/services/api";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";

export default function ReportCardDetailPage() {
  const router = useRouter();
  const params = useParams<{ reportCardID: string }>();
  const searchParams = useSearchParams();
  const [schools, setSchools] = useState<School[]>([]);
  const [card, setCard] = useState<ReportCardSummary | null>(null);
  const [grades, setGrades] = useState<ReportGrade[]>([]);
  const [attendance, setAttendance] = useState<ReportAttendance | null>(null);
  const [extracurriculars, setExtracurriculars] = useState<ReportExtracurricular[]>([]);
  const [notes, setNotes] = useState<ReportNote[]>([]);
  const [approvals, setApprovals] = useState<ReportApproval[]>([]);
  const [saving, setSaving] = useState(false);
  const [rejectionComment, setRejectionComment] = useState("");
  const [userSchoolLevel, setUserSchoolLevel] = useState<User["school_level"]>("SD");
  const [gradeDrafts, setGradeDrafts] = useState<Record<string, { score: string; predicate: string; description: string }>>({});
  const [attendanceForm, setAttendanceForm] = useState({ sick_days: 0, permission_days: 0, absent_days: 0, note: "" });
  const [activityForm, setActivityForm] = useState({ name: "", predicate: "", description: "" });
  const [noteForm, setNoteForm] = useState({ note_type: "homeroom", content: "" });
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID) {
      return;
    }
    api.currentUser().then((user) => setUserSchoolLevel(user.school_level)).catch(() => undefined);
    Promise.all([
      api.schools(),
      api.reportCard(schoolID, params.reportCardID),
      api.reportGrades(schoolID, params.reportCardID),
      api.reportApprovals(schoolID, params.reportCardID),
      api.reportAttendance(schoolID, params.reportCardID),
      api.reportExtracurriculars(schoolID, params.reportCardID),
      api.reportNotes(schoolID, params.reportCardID),
    ]).then(([schoolItems, summary, gradeItems, approvalItems, attendanceItem, extracurricularItems, noteItems]) => {
      setSchools(schoolItems);
      setCard(summary);
      setGrades(gradeItems);
      setGradeDrafts(Object.fromEntries(gradeItems.map((grade) => [grade.subject_id, { score: grade.score === undefined ? "" : String(grade.score), predicate: grade.predicate, description: grade.description }])));
      setApprovals(approvalItems);
      setAttendance(attendanceItem);
      if (attendanceItem) setAttendanceForm({ sick_days: attendanceItem.sick_days, permission_days: attendanceItem.permission_days, absent_days: attendanceItem.absent_days, note: attendanceItem.note });
      setExtracurriculars(extracurricularItems);
      setNotes(noteItems);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Detail raport gagal dimuat."));
  }, [params.reportCardID, router, searchParams]);

  const selectedSchool = schools.find((school) => school.id === searchParams.get("school_id"));

  async function saveAttendance() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID) return;
    setSaving(true);
    try {
      const item = await api.updateReportAttendance(schoolID, params.reportCardID, attendanceForm);
      setAttendance(item);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Kehadiran gagal disimpan.");
    } finally { setSaving(false); }
  }

  //fillFromDailyAttendance menarik rekap absensi harian siswa pada rentang
  //tanggal periode rapor ke form kehadiran (belum disimpan).
  async function fillFromDailyAttendance() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !card) return;
    setSaving(true);
    setError("");
    try {
      const periods = await api.reportPeriods(schoolID);
      const period = periods.find((item) => item.id === card.report_period_id);
      if (!period?.starts_on || !period?.ends_on) {
        setError("Periode rapor ini tidak memiliki rentang tanggal, jadi rekap harian tidak dapat diambil.");
        return;
      }
      const rows = await api.attendanceSummary(schoolID, card.class_id, period.starts_on, period.ends_on);
      const row = rows.find((item) => item.student_user_id === card.student_id);
      if (!row || row.recorded === 0) {
        setError("Belum ada absensi harian siswa ini pada rentang periode tersebut.");
        return;
      }
      setAttendanceForm((current) => ({ ...current, sick_days: row.sick, permission_days: row.permission, absent_days: row.absent }));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Rekap absensi harian gagal dimuat.");
    } finally { setSaving(false); }
  }

  async function saveGrade(subjectID: string) {
    const schoolID = searchParams.get("school_id");
    const draft = gradeDrafts[subjectID];
    if (!schoolID || !params.reportCardID || !draft || draft.score === "") return;
    setSaving(true);
    try {
      const item = await api.updateReportGrade(schoolID, params.reportCardID, { subject_id: subjectID, score: Number(draft.score), predicate: draft.predicate, description: draft.description });
      setGrades((current) => [...current.filter((entry) => entry.subject_id !== item.subject_id), item]);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Nilai gagal disimpan.");
    } finally { setSaving(false); }
  }

  async function approveAsTeacher() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID) return;
    setSaving(true);
    try {
      const item = await api.approveReportCard(schoolID, params.reportCardID, { role: "teacher", status: "approved" });
      setApprovals((current) => [...current.filter((entry) => entry.role !== item.role), item]);
      setCard((current) => current ? { ...current, status: "principal_review" } : current);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Approval guru gagal disimpan.");
    } finally { setSaving(false); }
  }

  async function approveAsPrincipal() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID) return;
    setSaving(true);
    try {
      const item = await api.approveReportCard(schoolID, params.reportCardID, { role: "principal", status: "approved" });
      setApprovals((current) => [...current.filter((entry) => entry.role !== item.role), item]);
      setCard((current) => current ? { ...current, status: "approved" } : current);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Approval kepala sekolah gagal disimpan.");
    } finally { setSaving(false); }
  }

  async function rejectApproval(role: "teacher" | "principal") {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID || !rejectionComment.trim()) return;
    setSaving(true);
    try {
      const item = await api.approveReportCard(schoolID, params.reportCardID, { role, status: "rejected", comment: rejectionComment.trim() });
      setApprovals((current) => [...current.filter((entry) => entry.role !== item.role), item]);
      setCard((current) => current ? { ...current, status: role === "principal" ? "teacher_review" : "draft" } : current);
      setRejectionComment("");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Penolakan raport gagal disimpan.");
    } finally { setSaving(false); }
  }

  async function issueDocument() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID || !card) return;
    setSaving(true);
    try {
      const document = await api.issueReportDocument(schoolID, params.reportCardID, { document_number: `RAPOR-${card.id.slice(0, 8).toUpperCase()}`, title: `Raport ${card.student_name}`, school_level: userSchoolLevel });
      const baseURL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";
      window.open(`${baseURL}/documents/${document.barcode_token}.pdf`, "_blank", "noopener,noreferrer");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Dokumen raport gagal diterbitkan.");
    } finally { setSaving(false); }
  }

  async function saveActivity() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID || !activityForm.name.trim()) return;
    setSaving(true);
    try {
      const item = await api.updateReportExtracurricular(schoolID, params.reportCardID, activityForm);
      setExtracurriculars((current) => [...current.filter((entry) => entry.id !== item.id && entry.name !== item.name), item]);
      setActivityForm({ name: "", predicate: "", description: "" });
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Ekstrakurikuler gagal disimpan.");
    } finally { setSaving(false); }
  }

  async function saveNote() {
    const schoolID = searchParams.get("school_id");
    if (!schoolID || !params.reportCardID || !noteForm.content.trim()) return;
    setSaving(true);
    try {
      const item = await api.updateReportNote(schoolID, params.reportCardID, noteForm);
      setNotes((current) => [...current.filter((entry) => entry.note_type !== item.note_type), item]);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Catatan gagal disimpan.");
    } finally { setSaving(false); }
  }

  return (
    <main>
      <div className="container">
        <button className="button secondary" onClick={() => router.back()}>Kembali</button>
        <SchoolIdentity school={selectedSchool} />
        {!searchParams.get("school_id") && <div className="card error-state" role="alert">Sekolah atau kartu raport tidak valid.</div>}
        {error && <div className="card error-state" role="alert">{error}</div>}
        {card && <section className="card">
          <p className="eyebrow">Detail e-Rapor</p>
          <h1>{card.student_name}</h1>
          <p className="muted">{card.class_name} · {card.period_name} · Semester {card.semester}</p>
          <dl className="package-meta">
            <div><dt>Status</dt><dd>{card.status}</dd></div>
            <div><dt>NISN</dt><dd>{card.nisn || "Belum tersedia"}</dd></div>
          </dl>
          <div className="grid">
            <section>
              <h2>Nilai</h2>
              {grades.length === 0 ? <p className="muted">Belum ada nilai.</p> : <ul>{grades.map((grade) => <li key={grade.id}>{grade.subject_name}: {grade.score ?? "Belum dinilai"} {grade.predicate && `· ${grade.predicate}`}</li>)}</ul>}
              {card.editable_subjects.map((subject) => <div key={subject.id} className="grid">
                <label>{subject.name} nilai<input type="number" min="0" max="100" value={gradeDrafts[subject.id]?.score ?? ""} onChange={(event) => setGradeDrafts((current) => ({ ...current, [subject.id]: { ...(current[subject.id] ?? { predicate: "", description: "" }), score: event.target.value } }))} /></label>
                <label>Predikat<input value={gradeDrafts[subject.id]?.predicate ?? ""} onChange={(event) => setGradeDrafts((current) => ({ ...current, [subject.id]: { ...(current[subject.id] ?? { score: "", description: "" }), predicate: event.target.value } }))} /></label>
                <button className="button" disabled={saving || !gradeDrafts[subject.id]?.score} onClick={() => saveGrade(subject.id)}>Simpan nilai</button>
              </div>)}
            </section>
            <section>
              <h2>Kehadiran</h2>
              {attendance ? <ul><li>Sakit: {attendance.sick_days}</li><li>Izin: {attendance.permission_days}</li><li>Alpa: {attendance.absent_days}</li></ul> : <p className="muted">Belum diisi.</p>}
              {card.can_edit_components && <><div className="grid">
                {(["sick_days", "permission_days", "absent_days"] as const).map((field) => <label key={field}>{field === "sick_days" ? "Sakit" : field === "permission_days" ? "Izin" : "Alpa"}<input type="number" min="0" value={attendanceForm[field]} onChange={(event) => setAttendanceForm((current) => ({ ...current, [field]: Number(event.target.value) }))} /></label>)}
              </div>
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                <button className="button" disabled={saving} onClick={saveAttendance}>Simpan kehadiran</button>
                <button className="button secondary" type="button" disabled={saving} onClick={() => void fillFromDailyAttendance()}>Isi dari absensi harian</button>
              </div></>}
            </section>
            <section>
              <h2>Ekstrakurikuler</h2>
              {extracurriculars.length === 0 ? <p className="muted">Belum ada kegiatan.</p> : <ul>{extracurriculars.map((item) => <li key={item.id}>{item.name} · {item.predicate}</li>)}</ul>}
              {card.can_edit_components && <><input placeholder="Nama kegiatan" value={activityForm.name} onChange={(event) => setActivityForm((current) => ({ ...current, name: event.target.value }))} />
              <input placeholder="Predikat" value={activityForm.predicate} onChange={(event) => setActivityForm((current) => ({ ...current, predicate: event.target.value }))} />
              <button className="button" disabled={saving || !activityForm.name.trim()} onClick={saveActivity}>Simpan kegiatan</button></>}
            </section>
            <section>
              <h2>Catatan</h2>
              {notes.length === 0 ? <p className="muted">Belum ada catatan.</p> : <ul>{notes.map((item) => <li key={item.id}>{item.note_type}: {item.content}</li>)}</ul>}
              {card.can_edit_components && <><label>Jenis catatan<select value={noteForm.note_type} onChange={(event) => setNoteForm((current) => ({ ...current, note_type: event.target.value }))}><option value="homeroom">Wali kelas</option><option value="attitude">Sikap</option><option value="promotion">Kenaikan kelas</option></select></label>
              <textarea placeholder="Isi catatan" value={noteForm.content} onChange={(event) => setNoteForm((current) => ({ ...current, content: event.target.value }))} />
              <button className="button" disabled={saving || !noteForm.content.trim()} onClick={saveNote}>Simpan catatan</button></>}
            </section>
            <section>
              <h2>Approval</h2>
              {approvals.length === 0 ? <p className="muted">Belum ada approval.</p> : <ul>{approvals.map((item) => <li key={item.id}>{item.role}: {item.status}{item.comment ? ` · ${item.comment}` : ""}</li>)}</ul>}
              {card.can_approve_teacher && <button className="button" disabled={saving || card.status !== "draft" && card.status !== "teacher_review"} onClick={approveAsTeacher}>Ajukan approval guru</button>}
              {(card.can_approve_teacher || card.can_approve_principal) && <textarea placeholder="Komentar penolakan wajib diisi" value={rejectionComment} onChange={(event) => setRejectionComment(event.target.value)} />}
              {card.can_approve_teacher && <button className="button secondary" disabled={saving || !rejectionComment.trim() || card.status !== "draft" && card.status !== "teacher_review"} onClick={() => rejectApproval("teacher")}>Tolak sebagai guru</button>}
              {card.can_approve_principal && <button className="button" disabled={saving || card.status !== "principal_review"} onClick={approveAsPrincipal}>Setujui sebagai kepala sekolah</button>}
              {card.can_approve_principal && <button className="button secondary" disabled={saving || !rejectionComment.trim() || card.status !== "principal_review"} onClick={() => rejectApproval("principal")}>Tolak sebagai kepala sekolah</button>}
              {card.can_issue_document && <button className="button" disabled={saving || card.status !== "approved"} onClick={issueDocument}>Terbitkan dan unduh PDF</button>}
            </section>
          </div>
        </section>}
      </div>
    </main>
  );
}
