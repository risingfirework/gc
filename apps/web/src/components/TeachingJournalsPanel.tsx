"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import { api, ClassAssignmentOption, TeachingJournal } from "@/services/api";

const todayISO = () => {
  const now = new Date();
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 10);
};

const monthStart = () => `${todayISO().slice(0, 7)}-01`;

const emptyDraft = { class_id: "", subject_id: "", lesson_date: todayISO(), period_start: "1", period_count: "2", material: "", activity: "", note: "" };

// TeachingJournalsPanel: guru mencatat kegiatan belajar untuk kelas+mapel
// yang ditugaskan kepadanya, serta melihat riwayat jurnal sendiri.
export default function TeachingJournalsPanel() {
  const [assignments, setAssignments] = useState<ClassAssignmentOption[]>([]);
  const [items, setItems] = useState<TeachingJournal[]>([]);
  const [draft, setDraft] = useState(emptyDraft);
  const [editingID, setEditingID] = useState("");
  const [start, setStart] = useState(monthStart());
  const [end, setEnd] = useState(todayISO());
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    let active = true;
    Promise.all([api.journalAssignments(), api.myJournals({ start, end })])
      .then(([opts, journals]) => {
        if (!active) return;
        setAssignments(opts);
        setItems(journals);
        if (opts.length) {
          setDraft((current) => current.class_id ? current : { ...current, class_id: opts[0].class_id, subject_id: opts[0].subject_id });
        }
      })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Jurnal gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const loadList = async () => {
    try {
      setItems(await api.myJournals({ start, end }));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Jurnal gagal dimuat.");
    }
  };

  const subjects = useMemo(() => assignments.filter((item) => item.class_id === draft.class_id), [assignments, draft.class_id]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving || !draft.class_id || !draft.subject_id) return;
    setSaving(true);
    setError("");
    setMessage("");
    const input = {
      class_id: draft.class_id, subject_id: draft.subject_id, lesson_date: draft.lesson_date,
      period_start: Number(draft.period_start) || 1, period_count: Number(draft.period_count) || 1,
      material: draft.material, activity: draft.activity, note: draft.note,
    };
    try {
      if (editingID) {
        await api.updateJournal(editingID, input);
        setMessage("Jurnal diperbarui.");
      } else {
        await api.createJournal(input);
        setMessage("Jurnal tersimpan.");
      }
      setEditingID("");
      setDraft((current) => ({ ...current, material: "", activity: "", note: "" }));
      await loadList();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Jurnal gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  function edit(item: TeachingJournal) {
    setEditingID(item.id);
    setDraft({
      class_id: item.class_id, subject_id: item.subject_id, lesson_date: item.lesson_date,
      period_start: String(item.period_start), period_count: String(item.period_count),
      material: item.material, activity: item.activity, note: item.note,
    });
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  async function remove(item: TeachingJournal) {
    if (saving || !window.confirm(`Hapus jurnal ${item.class_name} · ${item.subject_name} (${item.lesson_date})?`)) return;
    setSaving(true);
    setError("");
    try {
      await api.deleteJournal(item.id);
      await loadList();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Jurnal gagal dihapus.");
    } finally {
      setSaving(false);
    }
  }

  if (loading) return <div className="admin-view"><div className="card">Memuat data jurnal...</div></div>;

  return <div className="admin-view">
    <div className="admin-view-header"><div><p className="eyebrow">Jurnal mengajar</p><h2>Catat kegiatan belajar setiap pertemuan</h2>
      <p className="muted">Isi materi, kegiatan, dan catatan untuk kelas &amp; mapel yang kamu ampu. Rekap ini membantu kepala sekolah memantau pembelajaran.</p></div></div>
    {error && <p className="error" role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
    {assignments.length === 0 ? (
      <div className="card empty-state"><h2>Belum ada penugasan</h2><p className="muted">Kamu belum ditugaskan mengajar di kelas mana pun. Minta operator sekolah menugaskan guru-kelas-mapel lewat menu Kelas/rombel.</p></div>
    ) : (
      <form className="card" onSubmit={submit}>
        <h3>{editingID ? "Edit jurnal" : "Entri baru"}</h3>
        <div style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))" }}>
          <label>Kelas
            <select value={draft.class_id} onChange={(e) => {
              const first = assignments.find((item) => item.class_id === e.target.value);
              setDraft({ ...draft, class_id: e.target.value, subject_id: first?.subject_id ?? "" });
            }}>
              {Array.from(new Map(assignments.map((item) => [item.class_id, `${item.school_name} · ${item.class_name}`])).entries()).map(([id, label]) => <option key={id} value={id}>{label}</option>)}
            </select>
          </label>
          <label>Mata pelajaran
            <select value={draft.subject_id} onChange={(e) => setDraft({ ...draft, subject_id: e.target.value })}>
              {subjects.map((item) => <option key={item.subject_id} value={item.subject_id}>{item.subject_name}</option>)}
            </select>
          </label>
          <label>Tanggal<input type="date" max={todayISO()} value={draft.lesson_date} onChange={(e) => setDraft({ ...draft, lesson_date: e.target.value })} required /></label>
          <label>Jam ke-<input type="number" min={1} max={20} value={draft.period_start} onChange={(e) => setDraft({ ...draft, period_start: e.target.value })} required /></label>
          <label>Jumlah JP<input type="number" min={1} max={12} value={draft.period_count} onChange={(e) => setDraft({ ...draft, period_count: e.target.value })} required /></label>
        </div>
        <label style={{ display: "block", marginTop: 10 }}>Materi pokok<textarea rows={2} maxLength={2000} value={draft.material} onChange={(e) => setDraft({ ...draft, material: e.target.value })} placeholder="Contoh: Persamaan kuadrat — diskriminan" /></label>
        <label style={{ display: "block", marginTop: 10 }}>Kegiatan pembelajaran<textarea rows={3} maxLength={4000} value={draft.activity} onChange={(e) => setDraft({ ...draft, activity: e.target.value })} placeholder="Contoh: ceramah, diskusi kelompok, kuis 10 soal" required /></label>
        <label style={{ display: "block", marginTop: 10 }}>Catatan / kendala<textarea rows={2} maxLength={2000} value={draft.note} onChange={(e) => setDraft({ ...draft, note: e.target.value })} placeholder="Opsional" /></label>
        <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
          <button className="button" disabled={saving}>{saving ? "Menyimpan..." : editingID ? "Simpan perubahan" : "Simpan jurnal"}</button>
          {editingID && <button className="button secondary" type="button" onClick={() => { setEditingID(""); setDraft({ ...emptyDraft, class_id: assignments[0].class_id, subject_id: assignments[0].subject_id }); }}>Batal</button>}
        </div>
      </form>
    )}
    {assignments.length > 0 && <section className="card" style={{ marginTop: 16 }}>
      <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
        <h2 style={{ flex: 1 }}>Riwayat jurnal</h2>
        <label>Dari<input type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
        <label>Sampai<input type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
        <button className="button secondary" type="button" onClick={() => void loadList()}>Terapkan</button>
      </div>
      {items.length === 0 ? <p className="muted" style={{ marginTop: 12 }}>Belum ada jurnal pada rentang ini.</p> : (
        <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
          <thead><tr><th>Tanggal</th><th>Kelas · Mapel</th><th>JP</th><th>Materi</th><th>Kegiatan</th><th>Absen</th><th></th></tr></thead>
          <tbody>{items.map((item) => <tr key={item.id}>
            <td>{new Date(`${item.lesson_date}T00:00:00`).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" })}</td>
            <td>{item.class_name} · {item.subject_name}</td>
            <td>{item.period_start}–{item.period_start + item.period_count - 1} ({item.period_count} JP)</td>
            <td style={{ maxWidth: 220 }}>{item.material || "—"}</td>
            <td style={{ maxWidth: 260 }}>{item.activity}</td>
            <td>{item.absent_students > 0 ? `${item.absent_students} alpa` : "—"}</td>
            <td><button className="table-action" type="button" onClick={() => edit(item)}>Edit</button> <button className="danger-action" type="button" onClick={() => void remove(item)}>Hapus</button></td>
          </tr>)}</tbody>
        </table></div>
      )}
    </section>}
  </div>;
}
