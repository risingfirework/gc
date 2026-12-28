"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, AttendanceStatus, School, TeacherAttendanceEntry, TeacherAttendanceSummaryRow, tokenStore } from "@/services/api";
import SchoolIdentity from "@/components/SchoolIdentity";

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

// SchoolTeacherAttendancePage: operator/kepala sekolah mencatat & merekap
// kehadiran guru.
export default function SchoolTeacherAttendancePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [date, setDate] = useState(todayISO());
  const [rows, setRows] = useState<TeacherAttendanceEntry[]>([]);
  const [canRecord, setCanRecord] = useState(false);
  const [summary, setSummary] = useState<TeacherAttendanceSummaryRow[] | null>(null);
  const [tab, setTab] = useState<"daily" | "summary">("daily");
  const [start, setStart] = useState(`${todayISO().slice(0, 7)}-01`);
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
    api.schools().then((list) => {
      setSchools(list);
      const selected = list.find((item) => item.id === requested) ?? list[0];
      if (selected) setSchoolID(selected.id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.teacherAttendanceSheet(schoolID, date).then(({ sheet, canRecord: can }) => {
      if (!active) return;
      setCanRecord(can);
      setRows(sheet.entries);
      setError("");
    }).catch((reason) => {
      if (!active) return;
      setError(reason instanceof Error ? reason.message : "Absensi guru gagal dimuat.");
      setRows([]);
    });
    return () => { active = false; };
  }, [schoolID, date]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || rows.length === 0) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const saved = await api.saveTeacherAttendance(schoolID, {
        date,
        entries: rows.map((row) => ({ teacher_user_id: row.teacher_user_id, status: (row.status || "present") as AttendanceStatus, note: row.note })),
      });
      setMessage(`${saved} guru tersimpan untuk tanggal ${date}.`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Absensi guru gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  async function loadSummary() {
    if (!schoolID) return;
    setBusy(true);
    setError("");
    try {
      setSummary(await api.teacherAttendanceSummary(schoolID, start, end));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Rekap guru gagal dimuat.");
    } finally {
      setBusy(false);
    }
  }

  const activeSchool = schools.find((item) => item.id === schoolID);

  return (
    <main>
      <div className="container">
        <SchoolIdentity school={activeSchool} />
        <div className="page-heading" style={{ marginTop: 16 }}>
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Absensi guru</h1>
            <p className="muted">Catat kehadiran guru harian dan rekap per periode. Hanya operator dan kepala sekolah yang dapat mengubah.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card" role="status">{message}</div>}
        {loading ? <section className="card">Memuat...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi operator/kepala sekolah.</p></section>
        ) : (
          <>
            <section className="card">
              <label>Sekolah
                <select value={schoolID} onChange={(e) => setSchoolID(e.target.value)}>
                  {schools.map((school) => <option key={school.id} value={school.id}>{school.name}</option>)}
                </select>
              </label>
              <div className="content-subtabs" style={{ display: "flex", gap: 8, marginTop: 14 }}>
                <button type="button" className={tab === "daily" ? "active" : ""} onClick={() => setTab("daily")}>Harian</button>
                <button type="button" className={tab === "summary" ? "active" : ""} onClick={() => setTab("summary")}>Rekap periode</button>
              </div>
            </section>
            {tab === "daily" && <form className="card" style={{ marginTop: 16 }} onSubmit={save}>
              <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
                <label>Tanggal<input type="date" value={date} max={todayISO()} onChange={(e) => setDate(e.target.value)} /></label>
                <span className="muted">{rows.length} guru aktif</span>
              </div>
              {rows.length > 0 && <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
                <thead><tr><th>Guru</th><th>Status</th><th>Catatan</th></tr></thead>
                <tbody>{rows.map((row, index) => <tr key={row.teacher_user_id}>
                  <td>{row.name}</td>
                  <td>
                    <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                      {statusOptions.map((option) => <button type="button" key={option.value} disabled={!canRecord}
                        className={(row.status || "present") === option.value ? "button" : "button secondary"}
                        style={{ padding: "6px 10px", fontSize: 12 }}
                        onClick={() => setRows((cur) => cur.map((item, i) => i === index ? { ...item, status: option.value } : item))}>
                        {option.label}
                      </button>)}
                    </div>
                  </td>
                  <td><input aria-label={`Catatan ${row.name}`} maxLength={200} value={row.note} disabled={!canRecord}
                    onChange={(e) => setRows((cur) => cur.map((item, i) => i === index ? { ...item, note: e.target.value } : item))} /></td>
                </tr>)}</tbody>
              </table></div>}
              {rows.length === 0 && !busy && <p className="muted" style={{ marginTop: 12 }}>Belum ada guru aktif di sekolah ini.</p>}
              {canRecord && rows.length > 0 && <button className="button" type="submit" disabled={busy} style={{ marginTop: 12 }}>{busy ? "Menyimpan..." : "Simpan absensi guru"}</button>}
            </form>}
            {tab === "summary" && <section className="card" style={{ marginTop: 16 }}>
              <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
                <label>Dari<input type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
                <label>Sampai<input type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
                <button className="button" type="button" disabled={busy} onClick={() => void loadSummary()}>{busy ? "Memuat..." : "Hitung rekap"}</button>
              </div>
              {summary && (summary.length === 0 ? <p className="muted" style={{ marginTop: 12 }}>Tidak ada data.</p> : (
                <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
                  <thead><tr><th>Guru</th><th>Hadir</th><th>Sakit</th><th>Izin</th><th>Alpa</th><th>Total dicatat</th></tr></thead>
                  <tbody>{summary.map((row) => <tr key={row.teacher_user_id}>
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
