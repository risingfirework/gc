"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import { api, SchoolRegistrationEntry } from "@/services/api";

const statusLabel = (status: string) =>
  status === "pending" ? "Menunggu persetujuan" :
  status === "active" ? "Aktif" :
  status === "suspended" ? "Ditangguhkan" :
  status === "archived" ? "Diarsipkan / ditolak" : status;

type Filter = "pending" | "all" | "active" | "archived";

export default function SchoolRegistrationAdminPanel({ onViewSubscriptions }: { onViewSubscriptions?: () => void }) {
  const [items, setItems] = useState<SchoolRegistrationEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [filter, setFilter] = useState<Filter>("pending");
  const [selected, setSelected] = useState<SchoolRegistrationEntry | null>(null);
  const [showCreate, setShowCreate] = useState(false);

  async function createSchool(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    const fields = new FormData(event.currentTarget);
    const name = String(fields.get("name") ?? "").trim();
    const npsn = String(fields.get("npsn") ?? "").trim();
    if (!name) { setError("Nama sekolah wajib diisi."); return; }
    if (npsn && !/^[0-9]{6,10}$/.test(npsn)) { setError("NPSN harus 6-10 digit angka."); return; }
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.createSchool({
        name, npsn,
        address: String(fields.get("address") ?? "").trim(),
        phone: String(fields.get("phone") ?? "").trim(),
        email: String(fields.get("email") ?? "").trim(),
      });
      setMessage(`Sekolah ${name} ditambahkan. Anda menjadi operatornya — atur paket di Langganan Sekolah, lalu sekolah bisa mengundang guru & siswa.`);
      setShowCreate(false);
      (event.currentTarget as HTMLFormElement).reset();
      await reload();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Sekolah gagal ditambahkan.");
    } finally {
      setSaving(false);
    }
  }

  const reload = async () => {
    try {
      setItems(await api.adminSchoolRegistrations());
      return true;
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Data pendaftaran gagal dimuat.");
      return false;
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    let active = true;
    api.adminSchoolRegistrations()
      .then((rows) => { if (active) setItems(rows); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Data pendaftaran gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  const filtered = useMemo(() => items.filter((item) => {
    if (filter === "all") return true;
    if (filter === "pending") return item.status === "pending";
    if (filter === "active") return item.status === "active" || item.status === "suspended";
    return item.status === "archived";
  }), [items, filter]);

  const pendingCount = useMemo(() => items.filter((item) => item.status === "pending").length, [items]);

  async function decide(item: SchoolRegistrationEntry, status: "active" | "suspended" | "archived") {
    if (saving) return;
    const reject = status === "archived";
    const ok = status === "active"
      ? window.confirm(`Setujui pendaftaran ${item.school_name}? Portal sekolah dan akun pengelola akan aktif.`)
      : window.prompt(reject
        ? `Tolak/arsipkan ${item.school_name}?\nSekolah diarsipkan dan akun pengelola tetap tidak punya akses.`
        : `Tangguhkan ${item.school_name}?\nSemua akses anggota sekolah ditutup sementara.`,
        reject ? "Pendaftaran ditolak setelah peninjauan admin" : "Ditangguhkan sementara");
    if (!ok) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.setAdminSchoolStatus(item.school_id, status);
      setMessage(status === "active" ? `${item.school_name} disetujui. Hubungi pengelola untuk mengatur paket langganan.` : status === "archived" ? `Pendaftaran ${item.school_name} ditolak/diarsipkan.` : `${item.school_name} ditangguhkan.`);
      setSelected(null);
      await reload();
    } catch (reason2) {
      setError(reason2 instanceof Error ? reason2.message : "Keputusan pendaftaran gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  return <section className="admin-view">
    <div className="admin-view-header"><div><p className="eyebrow">Sekolah</p><h2>Kelola Sekolah</h2>
      <p className="muted">Antrean pendaftaran sekolah mandiri lewat halaman /daftar-sekolah. Setujui untuk membuka portal sekolah, atau tolak bila data (NPSN, identitas) tidak valid. Paket &amp; invoice diatur di menu Langganan Sekolah. {pendingCount > 0 ? <b>{pendingCount} menunggu persetujuan.</b> : "Tidak ada antrean pending."}</p></div>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        <button className="button" type="button" onClick={() => { setShowCreate((v) => !v); setError(""); }}>+ Tambah Sekolah</button>
        <button className="button secondary" type="button" onClick={() => void reload()}>Muat ulang</button>
        {onViewSubscriptions && <button className="button secondary" type="button" onClick={onViewSubscriptions}>Langganan &amp; Invoice</button>}
      </div></div>
    {error && <p className="error" role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
    {showCreate && <form className="card" onSubmit={createSchool}>
      <h3>Tambah sekolah manual</h3>
      <p className="muted">Untuk sekolah yang mendaftar lewat sales/kerja sama B2B (belum memakai formulir online). Administrator yang membuat akan menjadi operator sekolah, dan sekolah langsung berstatus aktif.</p>
      <label>Nama sekolah<input name="name" maxLength={200} placeholder="Contoh: SMA Negeri 1 Bandung" required /></label>
      <label>NPSN <span className="auth-optional">(opsional)</span><input name="npsn" inputMode="numeric" maxLength={10} placeholder="6-10 digit" /></label>
      <label>Email sekolah <span className="auth-optional">(opsional)</span><input name="email" type="email" maxLength={320} /></label>
      <label>Telepon <span className="auth-optional">(opsional)</span><input name="phone" maxLength={32} /></label>
      <label>Alamat <span className="auth-optional">(opsional)</span><textarea name="address" rows={2} maxLength={500} /></label>
      <div style={{ display: "flex", gap: 8, marginTop: 8 }}>
        <button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan"}</button>
        <button className="button secondary" type="button" disabled={saving} onClick={() => setShowCreate(false)}>Batal</button>
      </div>
    </form>}
    <div className="full-auth-tabs">
      <button type="button" className={filter === "pending" ? "active" : ""} onClick={() => setFilter("pending")}>Menunggu ({pendingCount})</button>
      <button type="button" className={filter === "active" ? "active" : ""} onClick={() => setFilter("active")}>Diterima</button>
      <button type="button" className={filter === "archived" ? "active" : ""} onClick={() => setFilter("archived")}>Ditolak/Diarsipkan</button>
      <button type="button" className={filter === "all" ? "active" : ""} onClick={() => setFilter("all")}>Semua</button>
    </div>
    <div className="card admin-table-card"><div className="ranking-table-wrap"><table className="ranking-table">
      <thead><tr><th>Sekolah</th><th>NPSN</th><th>Jenjang</th><th>Pengelola</th><th>Status</th><th>Daftar sejak</th><th>Aksi</th></tr></thead>
      <tbody>{filtered.map((item) => <tr key={item.school_id}>
        <td>{item.school_name}</td>
        <td>{item.npsn || "—"}</td>
        <td>{item.school_level || "—"}</td>
        <td>{item.operator_name || "—"}<br /><span className="muted">{item.operator_email}</span></td>
        <td>{statusLabel(item.status)}</td>
        <td>{new Date(item.created_at).toLocaleString("id-ID")}</td>
        <td>
          <button className="table-action" type="button" onClick={() => { setSelected(item); setError(""); setMessage(""); }}>Detail</button>
          {item.status === "pending" && <button className="table-action" type="button" disabled={saving} onClick={() => void decide(item, "active")}>Setujui</button>}
          {item.status === "pending" && <button className="danger-action" type="button" disabled={saving} onClick={() => void decide(item, "archived")}>Tolak</button>}
        </td>
      </tr>)}</tbody>
    </table></div>{loading ? <p>Memuat...</p> : filtered.length === 0 && <p>{filter === "pending" ? "Tidak ada pendaftaran yang menunggu persetujuan." : "Belum ada data untuk filter ini."}</p>}</div>
    {selected && <section className="card">
      <h3>Detail: {selected.school_name}</h3>
      <div className="ranking-table-wrap"><table className="ranking-table">
        <tbody>
          <tr><th>Status</th><td>{statusLabel(selected.status)}{selected.status === "pending" && " — portal sekolah terkunci sampai disetujui"}</td></tr>
          <tr><th>Nama / slug</th><td>{selected.school_name}{selected.slug ? ` (${selected.slug})` : ""}</td></tr>
          <tr><th>NPSN</th><td>{selected.npsn || "—"}</td></tr>
          <tr><th>Jenjang</th><td>{selected.school_level || "—"}</td></tr>
          <tr><th>Alamat</th><td>{selected.address || "—"}</td></tr>
          <tr><th>Telepon sekolah</th><td>{selected.phone || "—"}</td></tr>
          <tr><th>Email sekolah</th><td>{selected.school_email || "—"}</td></tr>
          <tr><th>Pengelola</th><td>{selected.operator_name || "—"} · {selected.operator_email}{selected.operator_phone ? ` · ${selected.operator_phone}` : ""}</td></tr>
          <tr><th>Isi saat ini</th><td>{selected.students} siswa aktif · {selected.teachers} guru aktif · langganan: {selected.subscription_configured ? "ada paket" : "belum diatur"}</td></tr>
          <tr><th>Daftar sejak</th><td>{new Date(selected.created_at).toLocaleString("id-ID")}</td></tr>
        </tbody>
      </table></div>
      {selected.status === "pending" && <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
        <button className="button" type="button" disabled={saving} onClick={() => void decide(selected, "active")}>Setujui &amp; aktifkan</button>
        <button className="button secondary danger-action" type="button" disabled={saving} onClick={() => void decide(selected, "archived")}>Tolak</button>
      </div>}
      {selected.status !== "pending" && selected.status !== "archived" && <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
        {selected.status === "active"
          ? <button className="table-action" type="button" disabled={saving} onClick={() => void decide(selected, "suspended")}>Tangguhkan</button>
          : <button className="table-action" type="button" disabled={saving} onClick={() => void decide(selected, "active")}>Aktifkan kembali</button>}
        <button className="danger-action" type="button" disabled={saving} onClick={() => void decide(selected, "archived")}>Arsipkan</button>
      </div>}
      <button className="button secondary" type="button" onClick={() => setSelected(null)} style={{ marginTop: 12 }}>Tutup</button>
    </section>}
  </section>;
}
