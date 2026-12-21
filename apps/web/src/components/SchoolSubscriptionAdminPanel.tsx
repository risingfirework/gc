"use client";

import { FormEvent, useEffect, useState } from "react";
import { api, SchoolSubscription } from "@/services/api";

function localDateTime(value: string | null) {
  if (!value) return "";
  const date = new Date(value);
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 16);
}

export default function SchoolSubscriptionAdminPanel() {
  const [items, setItems] = useState<SchoolSubscription[]>([]);
  const [selected, setSelected] = useState<SchoolSubscription | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    let active = true;
    api.adminSchoolSubscriptions().then((rows) => { if (active) setItems(rows); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Langganan gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selected) return;
    const form = new FormData(event.currentTarget);
    const expires = new Date(String(form.get("expires_at")));
    const studentLimit = Number(form.get("student_limit"));
    const teacherLimit = Number(form.get("teacher_limit"));
    const planName = String(form.get("plan_name")).trim();
    if (!planName || !Number.isInteger(studentLimit) || studentLimit < 0 ||
      !Number.isInteger(teacherLimit) || teacherLimit < 0 || !Number.isFinite(expires.getTime())) {
      setError("Periksa nama paket, kapasitas, dan masa berlaku.");
      return;
    }
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.setAdminSchoolSubscription(selected.school_id, {
        plan_name: planName, student_limit: studentLimit, teacher_limit: teacherLimit, expires_at: expires.toISOString(),
      });
      setSelected(null);
      setMessage("Langganan sekolah disimpan.");
      try {
        setItems(await api.adminSchoolSubscriptions());
      } catch {
        setError("Langganan tersimpan, tetapi daftar gagal dimuat ulang. Muat ulang halaman untuk melihat perubahan.");
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Langganan gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  return <section className="admin-view">
    <div className="admin-view-header"><div><p className="eyebrow">Sekolah</p><h2>Langganan sekolah</h2>
      <p className="muted">Pengaturan manual. Sekolah tanpa paket tetap tanpa batas. Paket berakhir tidak menghapus data atau akses, tetapi penambahan siswa dan guru ditolak.</p></div></div>
    {error && <p className="error" role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
    <div className="card admin-table-card"><div className="ranking-table-wrap"><table className="ranking-table">
      <thead><tr><th>Sekolah</th><th>Paket</th><th>Siswa aktif</th><th>Guru aktif</th><th>Berakhir</th><th>Aksi</th></tr></thead>
      <tbody>{items.map((item) => <tr key={item.school_id}>
        <td>{item.school_name}</td><td>{item.configured ? item.plan_name : "Tanpa batas"}</td>
        <td>{item.students}{item.configured ? ` / ${item.student_limit}` : ""}</td>
        <td>{item.teachers}{item.configured ? ` / ${item.teacher_limit}` : ""}</td>
        <td>{item.expires_at ? new Date(item.expires_at).toLocaleString("id-ID") : "—"}</td>
        <td><button className="table-action" type="button" onClick={() => { setSelected(item); setError(""); setMessage(""); }}>Atur</button></td>
      </tr>)}</tbody>
    </table></div>{loading ? <p>Memuat...</p> : items.length === 0 && <p>Belum ada sekolah.</p>}</div>
    {selected && <form key={selected.school_id} className="card" onSubmit={save}>
      <h3>Atur paket: {selected.school_name}</h3>
      <label>Nama paket<input name="plan_name" defaultValue={selected.plan_name} maxLength={120} required /></label>
      <label>Batas siswa aktif<input name="student_limit" type="number" min="0" max="2147483647" step="1" defaultValue={selected.student_limit} required /></label>
      <label>Batas guru aktif<input name="teacher_limit" type="number" min="0" max="2147483647" step="1" defaultValue={selected.teacher_limit} required /></label>
      <label>Berakhir pada<input name="expires_at" type="datetime-local" defaultValue={localDateTime(selected.expires_at)} required /></label>
      <button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan"}</button>
      <button className="button secondary" type="button" disabled={saving} onClick={() => setSelected(null)}>Batal</button>
    </form>}
  </section>;
}
