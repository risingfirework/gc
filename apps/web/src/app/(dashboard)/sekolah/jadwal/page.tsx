"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { api, LessonSlot, LessonSlotInput, School, SchoolAcademicYear, SchoolClass, SchoolMember, SchoolSubject, tokenStore } from "@/services/api";
import SchoolIdentity from "@/components/SchoolIdentity";

const dayNames = ["", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"];

type DraftSlot = { day_of_week: number; period_start: number; period_count: number; subject_id: string; teacher_user_id: string; room: string; note: string };

const emptySlot = (): DraftSlot => ({ day_of_week: 1, period_start: 1, period_count: 2, subject_id: "", teacher_user_id: "", room: "", note: "" });

// SchoolSchedulePage: operator/kepala sekolah menyusun jadwal KBM per kelas.
export default function SchoolSchedulePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [years, setYears] = useState<SchoolAcademicYear[]>([]);
  const [yearID, setYearID] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [classID, setClassID] = useState("");
  const [subjects, setSubjects] = useState<SchoolSubject[]>([]);
  const [teachers, setTeachers] = useState<SchoolMember[]>([]);
  const [slots, setSlots] = useState<DraftSlot[]>([]);
  const [saved, setSaved] = useState<LessonSlot[]>([]);
  const [totalPeriods, setTotalPeriods] = useState(8);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [view, setView] = useState<"edit" | "grid">("grid");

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
    api.schoolSubjects(schoolID).then(setSubjects).catch(() => undefined);
    api.schoolMembers(schoolID).then((items) => setTeachers(items.filter((item) => item.role === "teacher" && item.status === "active"))).catch(() => undefined);
    api.schoolAcademicYears(schoolID).then((items) => {
      setYears(items);
      const current = items.find((item) => item.is_current) ?? items[0];
      if (current) setYearID(current.id); else setYearID("");
    }).catch(() => undefined);
  }, [schoolID]);

  useEffect(() => {
    if (!schoolID || !yearID) return;
    api.schoolClasses(schoolID, yearID).then((items) => {
      setClasses(items);
      if (items.length) setClassID(items[0].id); else setClassID("");
    }).catch(() => undefined);
  }, [schoolID, yearID]);

  useEffect(() => {
    if (!schoolID || !classID) return;
    let active = true;
    api.classSchedule(schoolID, classID).then((items) => {
      if (!active) return;
      setSaved(items);
      setSlots(items.map((item) => ({
        day_of_week: item.day_of_week, period_start: item.period_start, period_count: item.period_count,
        subject_id: item.subject_id, teacher_user_id: item.teacher_user_id, room: item.room, note: item.note,
      })));
      const maxEnd = items.reduce((acc, item) => Math.max(acc, item.period_start + item.period_count - 1), 6);
      setTotalPeriods(maxEnd);
      setError("");
    }).catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Jadwal gagal dimuat."); });
    return () => { active = false; };
  }, [schoolID, classID]);

  const grid = useMemo(() => {
    const cells: (LessonSlot | undefined)[][] = Array.from({ length: totalPeriods }, () => Array(8).fill(undefined) as (LessonSlot | undefined)[]);
    for (const item of saved) {
      for (let p = item.period_start; p <= Math.min(item.period_start + item.period_count - 1, totalPeriods); p += 1) {
        cells[p - 1][item.day_of_week] = item;
      }
    }
    return cells;
  }, [saved, totalPeriods]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || !schoolID || !classID) return;
    const invalid = slots.some((slot) => !slot.subject_id || !slot.teacher_user_id);
    if (invalid) { setError("Setiap slot wajib memiliki mata pelajaran dan guru."); return; }
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const items = await api.saveClassSchedule(schoolID, classID, slots.map((slot) => ({ ...slot } as LessonSlotInput)));
      setSaved(items);
      setMessage(`Jadwal tersimpan (${items.length} slot).`);
      setView("grid");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Jadwal gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  const active = schools.find((item) => item.id === schoolID);

  return (
    <main>
      <div className="container">
        <SchoolIdentity school={active} />
        <div className="page-heading" style={{ marginTop: 16 }}>
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Jadwal KBM</h1>
            <p className="muted">Susun kegiatan belajar mengajar mingguan per kelas. Sistem menolak slot yang tumpang tindih atau guru yang mengajar dua kelas pada jam yang sama.</p>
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
                <button type="button" className={view === "grid" ? "active" : ""} onClick={() => setView("grid")}>Lihat mingguan</button>
                <button type="button" className={view === "edit" ? "active" : ""} onClick={() => setView("edit")}>Ubah slot</button>
              </div>
            </section>
            {view === "grid" && classID && <section className="card" style={{ marginTop: 16 }}>
              <h2>{classes.find((k) => k.id === classID)?.name}</h2>
              {saved.length === 0 ? <p className="muted">Belum ada jadwal untuk kelas ini. Buka tab &quot;Ubah slot&quot; untuk menambah.</p> : (
                <div className="ranking-table-wrap"><table className="ranking-table">
                  <thead><tr><th>Jam ke-</th>{[1, 2, 3, 4, 5, 6, 7].map((day) => <th key={day}>{day === 7 ? "Sab" : dayNames[day]}</th>)}</tr></thead>
                  <tbody>{Array.from({ length: totalPeriods }, (_, index) => <tr key={index}>
                    <td><b>{index + 1}</b></td>
                    {[1, 2, 3, 4, 5, 6, 7].map((day) => {
                      const cell = grid[index]?.[day];
                      const show = cell && (cell.period_start === index + 1 || !grid[index - 1]?.[day] || grid[index - 1]?.[day]?.id !== cell.id);
                      return <td key={day}>{show ? <><b>{cell.subject_name}</b><br /><span className="muted">{cell.teacher_name}{cell.room ? ` · ${cell.room}` : ""}</span></> : cell ? <span className="muted">↳</span> : <span className="muted">—</span>}</td>;
                    })}
                  </tr>)}</tbody>
                </table></div>
              )}
            </section>}
            {view === "edit" && classID && subjects.length > 0 && teachers.length > 0 && <form className="card" style={{ marginTop: 16 }} onSubmit={save}>
              <h2>Slot mingguan</h2>
              {slots.map((slot, index) => (
                <div key={index} style={{ display: "grid", gap: 8, gridTemplateColumns: "repeat(auto-fit, minmax(140px, 1fr))", alignItems: "end", padding: "10px 0", borderBottom: index < slots.length - 1 ? "1px solid var(--border)" : undefined }}>
                  <label>Hari
                    <select value={slot.day_of_week} onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, day_of_week: Number(e.target.value) } : item))}>
                      {[1, 2, 3, 4, 5, 6, 7].map((day) => <option key={day} value={day}>{dayNames[day]}</option>)}
                    </select>
                  </label>
                  <label>Jam ke-<input type="number" min={1} max={20} value={slot.period_start} onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, period_start: Number(e.target.value) } : item))} /></label>
                  <label>Blok JP<input type="number" min={1} max={12} value={slot.period_count} onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, period_count: Number(e.target.value) } : item))} /></label>
                  <label>Mapel
                    <select value={slot.subject_id} onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, subject_id: e.target.value } : item))}>
                      <option value="">Pilih mapel…</option>
                      {subjects.map((subject) => <option key={subject.id} value={subject.id}>{subject.name}</option>)}
                    </select>
                  </label>
                  <label>Guru
                    <select value={slot.teacher_user_id} onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, teacher_user_id: e.target.value } : item))}>
                      <option value="">Pilih guru…</option>
                      {teachers.map((teacher) => <option key={teacher.user_id} value={teacher.user_id}>{teacher.name || teacher.email}</option>)}
                    </select>
                  </label>
                  <label>Ruang<input maxLength={60} value={slot.room} placeholder="opsional" onChange={(e) => setSlots((cur) => cur.map((item, i) => i === index ? { ...item, room: e.target.value } : item))} /></label>
                  <button className="danger-action" type="button" onClick={() => setSlots((cur) => cur.filter((_, i) => i !== index))}>Hapus</button>
                </div>
              ))}
              <div style={{ display: "flex", gap: 8, marginTop: 12, flexWrap: "wrap" }}>
                <button className="button secondary" type="button" onClick={() => setSlots((cur) => [...cur, emptySlot()])}>+ Tambah slot</button>
                <button className="button" type="submit" disabled={busy}>{busy ? "Menyimpan..." : "Simpan jadwal"}</button>
              </div>
            </form>}
            {view === "edit" && classID && teachers.length === 0 && <div className="card" style={{ marginTop: 16 }}><p className="muted">Belum ada guru aktif di sekolah ini. Tambahkan/verifikasi guru lewat menu Anggota sekolah atau Impor.</p></div>}
          </>
        )}
      </div>
    </main>
  );
}
