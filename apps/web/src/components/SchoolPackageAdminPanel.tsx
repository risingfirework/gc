"use client";

import { FormEvent, useEffect, useState } from "react";
import { api, SchoolPackage, SchoolPackageInput } from "@/services/api";

const emptyDraft = { name: "", description: "", price_amount: "", validity_days: "182", student_limit: "999999", teacher_limit: "12", sort_order: "10", package_kind: "base" };

const rupiah = (value: number) => new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(value);

function toInput(row: SchoolPackage): typeof emptyDraft {
  return {
    name: row.name, description: row.description, price_amount: String(row.price_amount),
    validity_days: String(row.validity_days), student_limit: String(row.student_limit),
    teacher_limit: String(row.teacher_limit), sort_order: String(row.sort_order), package_kind: row.package_kind,
  };
}

// Katalog paket langganan yang dapat dibeli sendiri oleh operator sekolah.
export default function SchoolPackageAdminPanel() {
  const [items, setItems] = useState<SchoolPackage[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [editing, setEditing] = useState<SchoolPackage | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [draft, setDraft] = useState(emptyDraft);

  const load = async () => {
    try {
      setItems(await api.adminSchoolPackages());
      return true;
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Katalog paket gagal dimuat.");
      return false;
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    let active = true;
    api.adminSchoolPackages().then((rows) => { if (active) setItems(rows); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Katalog paket gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  function buildInput(fields: FormData): SchoolPackageInput | null {
    const name = String(fields.get("name") ?? "").trim();
    const price = Number(fields.get("price_amount"));
    const validity = Number(fields.get("validity_days"));
    const students = Number(fields.get("student_limit"));
    const teachers = Number(fields.get("teacher_limit"));
    const order = Number(fields.get("sort_order") ?? "0");
    if (!name || !Number.isInteger(price) || price <= 0 || !Number.isInteger(validity) || validity < 1 ||
      !Number.isInteger(students) || students < 0 || !Number.isInteger(teachers) || teachers < 0) {
      setError("Nama paket wajib diisi; harga & masa berlaku bilangan bulat positif; batas tidak negatif.");
      return null;
    }
    return {
      name, description: String(fields.get("description") ?? "").trim(), price_amount: price,
      currency: "IDR", validity_days: validity, student_limit: students, teacher_limit: teachers,
      package_kind: String(fields.get("package_kind") ?? "base"),
      sort_order: Number.isInteger(order) ? order : 0,
    };
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    const fields = new FormData(event.currentTarget);
    const input = buildInput(fields);
    if (!input) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      if (editing) {
        await api.updateAdminSchoolPackage(editing.id, input);
        setMessage("Paket diperbarui.");
      } else {
        await api.createAdminSchoolPackage(input);
        setMessage("Paket ditambahkan (aktif).");
      }
      setEditing(null);
      setShowCreate(false);
      setDraft(emptyDraft);
      await load();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Paket gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  async function toggleActive(item: SchoolPackage) {
    if (saving) return;
    setSaving(true);
    setError("");
    try {
      await api.updateAdminSchoolPackage(item.id, {
        name: item.name, description: item.description, price_amount: item.price_amount, currency: item.currency,
        validity_days: item.validity_days, student_limit: item.student_limit, teacher_limit: item.teacher_limit,
        package_kind: item.package_kind, sort_order: item.sort_order, active: !item.active,
      });
      await load();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Status paket gagal diubah.");
    } finally {
      setSaving(false);
    }
  }

  const formFields = (initial: typeof emptyDraft) => (
    <>
      <label>Nama paket<input name="name" maxLength={120} defaultValue={initial.name} required /></label>
      <label>Deskripsi<textarea name="description" rows={2} maxLength={2000} defaultValue={initial.description} /></label>
      <label>Harga (IDR)<input name="price_amount" type="number" min="1" step="1" defaultValue={initial.price_amount} required /></label>
      <label>Jenis<select name="package_kind" defaultValue={initial.package_kind}>
        <option value="base">Paket dasar</option>
        <option value="addon">Add-on (tambah kuota guru; butuh paket dasar aktif)</option>
      </select></label>
      <label>Masa berlaku (hari)<input name="validity_days" type="number" min="1" max="3650" step="1" defaultValue={initial.validity_days} required /></label>
      <label>Batas siswa<input name="student_limit" type="number" min="0" step="1" defaultValue={initial.student_limit} required /><span className="muted">999999 = tidak dibatasi</span></label>
      <label>Batas guru (&quot;akun&quot;)<input name="teacher_limit" type="number" min="0" step="1" defaultValue={initial.teacher_limit} required /></label>
      <label>Urutan<input name="sort_order" type="number" min="0" step="1" defaultValue={initial.sort_order} /></label>
    </>
  );

  return <section className="card" style={{ marginBottom: 24 }}>
    <div className="admin-view-header"><div><p className="eyebrow">Sekolah</p><h2>Katalog paket langganan</h2>
      <p className="muted">Paket yang aktif dapat dibeli &amp; diperpanjang sendiri oleh operator sekolah lewat menu Langganan di portal sekolah (QRIS/VA via gateway pembayaran yang dipilih admin).</p></div>
      <button className="button" type="button" onClick={() => { setShowCreate((v) => !v); setEditing(null); setError(""); }}>{showCreate ? "Tutup form" : "+ Tambah Paket"}</button>
    </div>
    {error && <p className="error" role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
    {showCreate && <form onSubmit={submit} style={{ display: "grid", gap: 8, margin: "12px 0" }}>
      {formFields(emptyDraft)}
      <div><button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan paket"}</button></div>
    </form>}
    {loading ? <p>Memuat...</p> : items.length === 0 ? <p>Belum ada paket. Tambahkan agar sekolah bisa berlangganan mandiri.</p> :
      <div className="ranking-table-wrap"><table className="ranking-table">
        <thead><tr><th>Paket</th><th>Jenis</th><th>Harga</th><th>Masa aktif</th><th>Akun guru</th><th>Status</th><th>Aksi</th></tr></thead>
        <tbody>{items.map((item) => <tr key={item.id}>
          <td><b>{item.name}</b>{item.description && <><br /><span className="muted">{item.description.slice(0, 80)}</span></>}</td>
          <td>{item.package_kind === "addon" ? "Add-on" : "Dasar"}</td>
          <td>{rupiah(item.price_amount)}</td>
          <td>{item.validity_days} hari</td>
          <td>{item.teacher_limit}{item.package_kind === "addon" ? " (+)" : ""}</td>
          <td>{item.active ? <span className="status-pill paid">Aktif</span> : <span className="status-pill">Nonaktif</span>}</td>
          <td>
            <button className="table-action" type="button" onClick={() => { setEditing(item); setShowCreate(false); setDraft(toInput(item)); setError(""); }}>Edit</button>{" "}
            <button className="table-action" type="button" disabled={saving} onClick={() => void toggleActive(item)}>{item.active ? "Nonaktifkan" : "Aktifkan"}</button>
          </td>
        </tr>)}</tbody>
      </table></div>}
    {editing && <form key={editing.id} onSubmit={submit} style={{ display: "grid", gap: 8, margin: "12px 0" }}>
      <h3>Edit paket: {editing.name}</h3>
      {formFields(draft)}
      <div style={{ display: "flex", gap: 8 }}>
        <button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan perubahan"}</button>
        <button className="button secondary" type="button" onClick={() => setEditing(null)}>Batal</button>
      </div>
    </form>}
  </section>;
}
