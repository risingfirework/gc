"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, AttendanceStatus, AttendanceSummaryRow, School, SchoolAcademicYear, SchoolClass, tokenStore } from "@/services/api";

const statusOptions: { value: AttendanceStatus; label: string }[] = [
  { value: "present", label: "Hadir" },
  { value: "sick", label: "Sakit" },
  { value: "permission", label: "Izin" },
  { value: "absent", label: "Alpa" },
];

const todayISO = () => {
  const now = new Date();
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 10);
};

const monthStart = () => `${todayISO().slice(0, 7)}-01`;

type SheetRow = { studentUserID: string; name: string; status: AttendanceStatus; note: string };

export default function StudentAttendancePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [years, setYears] = useState<SchoolAcademicYear[]>([]);
  const [yearID, setYearID] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [classID, setClassID] = useState("");
  const [date, setDate] = useState(todayISO());
  const [rows, setRows] = useState<SheetRow[]>([]);
  const [canRecord, setCanRecord] = useState(false);
  const [summary, setSummary] = useState<AttendanceSummaryRow[] | null>(null);
  const [tab, setTab] = useState<"daily" | "summary">("daily");
  const [start, setStart] = useState(monthStart());
  const [end, setEnd] = useState(todayISO());
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const requested = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((items) => {
      setSchools(items);
      const selected = items.find((item) => item.id === requested) ?? items[0];
      if (selected) setSchoolID(selected.id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.schoolAcademicYears(schoolID).then((items) => {
      if (!active) return;
      setYears(items);
      setClasses([]);
      setClassID("");
      const current = items.find((item) => item.is_current) ?? items[0];
      if (current) setYearID(current.id); else setYearID("");
    }).catch(() => undefined);
    return () => { active = false; };
  }, [schoolID]);

  useEffect(() => {
    if (!schoolID || !yearID) return;
    let active = true;
    api.schoolClasses(schoolID, yearID).then((items) => {
      if (!active) return;
      setClasses(items);
      setClassID(items.length ? items[0].id : "");
    }).catch(() => undefined);
    return () => { active = false; };
  }, [schoolID, yearID]);

  useEffect(() => {
    if (!schoolID || !classID || !date) return;
    let active = true;
    api.attendanceSheet(schoolID, classID, date).then(({ sheet, canRecord: can }) => {
      if (!active) return;
      setCanRecord(can);
      setRows(sheet.entries.map((entry) => ({
        studentUserID: entry.student_user_id, name: entry.name,
        status: (entry.status || "present") as AttendanceStatus, note: entry.note,
      })));
      setError("");
    }).catch((reason) => {
      if (!active) return;
      setError(reason instanceof Error ? reason.message : "Daftar absensi gagal dimuat.");
      setRows([]);
    });
    return () => { active = false; };
  }, [classID, date, schoolID]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || !classID || rows.length === 0) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const saved = await api.saveAttendance(schoolID, {
        class_id: classID, date,
        entries: rows.map((row) => ({ student_user_id: row.studentUserID, status: row.status, note: row.note })),
      });
      setMessage(`${saved} siswa tersimpan untuk tanggal ${date}.`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Absensi gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  async function loadSummary() {
    if (!classID || !start || !end) return;
    setBusy(true);
    setError("");
    try {
      setSummary(await api.attendanceSummary(schoolID, classID, start, end));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Rekap absensi gagal dimuat.");
    } finally {
      setBusy(false);
    }
  }

  const selectedSchool = schools.find((item) => item.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Absensi siswa</h1>
            <p className="muted">Catat kehadiran harian per kelas: hadir, sakit, izin, atau alpa. Guru yang ditugaskan di kelas, operator, dan kepala sekolah dapat mencatat.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card" role="status">{message}</div>}
        {loading ? <section className="card">Memuat...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi anggota sekolah.</p></section>
        ) : (
          <>
            <section className="card">
              <div style={{ display: "grid", gap: 12, gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))" }}>
                <label>Sekolah
                  <select value={schoolID} onChange={(e) => setSchoolID(e.target.value)}>
                    {schools.map((school) => <option key={school.id} value={school.id}>{school.name}</option>)}
                  </select>
                </label>
                <label>Tahun ajaran
                  <select value={yearID} onChange={(e) => setYearID(e.target.value)}>
                    {years.map((year) => <option key={year.id} value={year.id}>{year.name}</option>)}
                  </select>
                </label>
                <label>Kelas
                  <select value={classID} onChange={(e) => setClassID(e.target.value)}>
                    {classes.map((klass) => <option key={klass.id} value={klass.id}>{klass.name}</option>)}
                  </select>
                </label>
              </div>
              <div className="content-subtabs" style={{ display: "flex", gap: 8, marginTop: 14 }}>
                <button type="button" className={tab === "daily" ? "active" : ""} onClick={() => setTab("daily")}>Harian</button>
                <button type="button" className={tab === "summary" ? "active" : ""} onClick={() => setTab("summary")}>Rekap periode</button>
              </div>
            </section>
            {tab === "daily" && classID && <form className="card" style={{ marginTop: 16 }} onSubmit={save}>
              <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
                <label>Tanggal<input type="date" value={date} max={todayISO()} onChange={(e) => setDate(e.target.value)} /></label>
                <span className="muted">{selectedSchool?.name} · {classes.find((k) => k.id === classID)?.name} · {rows.length} siswa</span>
              </div>
              {busy && <p>Memuat/menyimpan...</p>}
              {rows.length > 0 && <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
                <thead><tr><th>Siswa</th><th>Status</th><th>Catatan</th></tr></thead>
                <tbody>{rows.map((row, index) => <tr key={row.studentUserID}>
                  <td>{row.name}</td>
                  <td>
                    <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                      {statusOptions.map((option) => <button type="button" key={option.value} disabled={!canRecord}
                        className={row.status === option.value ? "button" : "button secondary"}
                        style={{ padding: "6px 10px", fontSize: 12 }}
                        onClick={() => setRows((current) => current.map((item, i) => i === index ? { ...item, status: option.value } : item))}>
                        {option.label}
                      </button>)}
                    </div>
                  </td>
                  <td><input aria-label={`Catatan ${row.name}`} maxLength={200} value={row.note} disabled={!canRecord}
                    onChange={(e) => setRows((current) => current.map((item, i) => i === index ? { ...item, note: e.target.value } : item))} /></td>
                </tr>)}</tbody>
              </table></div>}
              {rows.length === 0 && !busy && <p className="muted" style={{ marginTop: 12 }}>Belum ada siswa aktif di kelas ini. Tambahkan lewat menu Kelas/rombel atau Impor CSV.</p>}
              {canRecord && rows.length > 0 && <button className="button" type="submit" disabled={busy} style={{ marginTop: 12 }}>{busy ? "Menyimpan..." : "Simpan absensi"}</button>}
              {!canRecord && <p className="muted">Anda dapat melihat absensi kelas ini, tetapi tidak dapat mengubahnya (hanya guru penugasan, operator, atau kepala sekolah).</p>}
            </form>}
            {tab === "summary" && classID && <section className="card" style={{ marginTop: 16 }}>
              <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
                <label>Dari<input type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
                <label>Sampai<input type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
                <button className="button" type="button" disabled={busy || !classID} onClick={() => void loadSummary()}>{busy ? "Memuat..." : "Hitung rekap"}</button>
              </div>
              {summary && (summary.length === 0 ? <p className="muted" style={{ marginTop: 12 }}>Belum ada siswa di kelas ini.</p> : (
                <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
                  <thead><tr><th>Siswa</th><th>Hadir</th><th>Sakit</th><th>Izin</th><th>Alpa</th><th>Total diabsen</th></tr></thead>
                  <tbody>{summary.map((row) => <tr key={row.student_user_id}>
                    <td>{row.name}</td><td>{row.present}</td><td>{row.sick}</td><td>{row.permission}</td><td>{row.absent}</td><td>{row.recorded}</td>
                  </tr>)}</tbody>
                </table></div>
              ))}
            </section>}
          </>
        )}
      </div>
    </main>
  );
}
