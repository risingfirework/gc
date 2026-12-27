"use client";

import { FormEvent, useEffect, useState } from "react";
import { api, SchoolInvoice, SchoolSubscription, SchoolSubscriptionEvent } from "@/services/api";
import SchoolPackageAdminPanel from "./SchoolPackageAdminPanel";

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
  const [invoiceSchool, setInvoiceSchool] = useState<SchoolSubscription | null>(null);
  const [invoices, setInvoices] = useState<SchoolInvoice[]>([]);
  const [loadingInvoices, setLoadingInvoices] = useState(false);
  const [historySchool, setHistorySchool] = useState<SchoolSubscription | null>(null);
  const [history, setHistory] = useState<SchoolSubscriptionEvent[]>([]);

  useEffect(() => {
    let active = true;
    api.adminSchoolSubscriptions().then((rows) => { if (active) setItems(rows); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Langganan gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  async function openHistory(item: SchoolSubscription) {
    setHistorySchool(item);
    setHistory([]);
    setError("");
    try {
      setHistory(await api.adminSchoolSubscriptionHistory(item.school_id));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Riwayat langganan gagal dimuat.");
    }
  }

  async function openInvoices(item: SchoolSubscription) {
    setInvoiceSchool(item);
    setInvoices([]);
    setLoadingInvoices(true);
    setError("");
    setMessage("");
    try {
      setInvoices(await api.adminSchoolInvoices(item.school_id));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Invoice gagal dimuat.");
    } finally {
      setLoadingInvoices(false);
    }
  }

  async function issueInvoice(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!invoiceSchool || saving) return;
    const form = event.currentTarget;
    const fields = new FormData(form);
    const amount = Number(fields.get("amount_idr"));
    const note = String(fields.get("note") ?? "").trim();
    if (!Number.isInteger(amount) || amount < 0) {
      setError("Nominal invoice harus bilangan bulat dan tidak negatif.");
      return;
    }
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.issueSchoolInvoice(invoiceSchool.school_id, amount, note);
      setMessage("Invoice diterbitkan.");
      setInvoices(await api.adminSchoolInvoices(invoiceSchool.school_id));
      form.reset();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Invoice gagal diterbitkan.");
    } finally {
      setSaving(false);
    }
  }

  async function reconcile(invoice: SchoolInvoice, status: "paid" | "void") {
    if (!invoiceSchool || saving) return;
    const reference = status === "paid" ? window.prompt("Referensi pembayaran")?.trim() ?? "" : "";
    const note = status === "void" ? window.prompt("Alasan pembatalan")?.trim() ?? "" : "";
    if (status === "paid" && !reference) return;
    if (status === "void" && !note) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.reconcileSchoolInvoice(invoice.id, status, reference, note);
      setMessage(status === "paid" ? "Invoice ditandai lunas." : "Invoice dibatalkan.");
      setInvoices(await api.adminSchoolInvoices(invoiceSchool.school_id));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Invoice gagal direkonsiliasi.");
    } finally {
      setSaving(false);
    }
  }

  async function downloadInvoice(invoice: SchoolInvoice) {
    setError("");
    try {
      const blob = await api.downloadSchoolInvoice(invoice.id);
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = `${invoice.invoice_number}.pdf`;
      document.body.appendChild(anchor);
      anchor.click();
      document.body.removeChild(anchor);
      URL.revokeObjectURL(url);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "PDF invoice gagal diunduh.");
    }
  }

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

  async function toggleBrandingLock(item: SchoolSubscription) {
    if (saving) return;
    const next = !item.branding_locked;
    if (!window.confirm(next ? `Kunci branding ${item.school_name}? Operator tidak akan bisa mengubah logo dan warna.` : `Buka kunci branding ${item.school_name}?`)) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.setAdminSchoolBrandingLock(item.school_id, next);
      setMessage(next ? "Branding sekolah dikunci." : "Branding sekolah dibuka.");
      setItems(await api.adminSchoolSubscriptions());
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Kunci branding gagal diubah.");
    } finally {
      setSaving(false);
    }
  }

  async function setSchoolStatus(item: SchoolSubscription, status: "active" | "suspended" | "archived") {
    if (saving) return;
    const label = status === "archived" ? "Arsipkan" : status === "suspended" ? "Tangguhkan" : "Aktifkan";
    if (!window.confirm(`${label} ${item.school_name}? ${status === "active" ? "Semua akses sekolah kembali terbuka." : "Anggota sekolah tidak dapat masuk ke area sekolah hingga diaktifkan kembali."}`)) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await api.setAdminSchoolStatus(item.school_id, status);
      setMessage(`Status sekolah diubah menjadi ${status}.`);
      setItems(await api.adminSchoolSubscriptions());
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Status sekolah gagal diubah.");
    } finally {
      setSaving(false);
    }
  }

  return <section className="admin-view">
    <SchoolPackageAdminPanel />
    <div className="admin-view-header"><div><p className="eyebrow">Sekolah</p><h2>Langganan sekolah</h2>
      <p className="muted">Pengaturan manual. Sekolah tanpa paket tetap tanpa batas. Paket berakhir tidak menghapus data atau akses, tetapi penambahan siswa dan guru ditolak.</p></div></div>
    {error && <p className="error" role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
    <div className="card admin-table-card"><div className="ranking-table-wrap"><table className="ranking-table">
      <thead><tr><th>Sekolah</th><th>Status</th><th>Paket</th><th>Siswa aktif</th><th>Guru aktif</th><th>Berakhir</th><th>Aksi</th></tr></thead>
      <tbody>{items.map((item) => <tr key={item.school_id}>
        <td>{item.school_name}</td>
        <td>{item.status === "active" ? "Aktif" : item.status === "pending" ? "Menunggu persetujuan" : item.status === "suspended" ? "Ditangguhkan" : "Diarsipkan"}</td>
        <td>{item.configured ? item.plan_name : "Tanpa batas"}</td>
        <td>{item.students}{item.configured ? ` / ${item.student_limit}` : ""}</td>
        <td>{item.teachers}{item.configured ? ` / ${item.teacher_limit}` : ""}</td>
        <td>{item.expires_at ? new Date(item.expires_at).toLocaleString("id-ID") : "—"}</td>
        <td><button className="table-action" type="button" onClick={() => { setSelected(item); setError(""); setMessage(""); }}>Atur</button> <button className="table-action" type="button" onClick={() => openInvoices(item)}>Invoice</button> <button className="table-action" type="button" onClick={() => void openHistory(item)}>Riwayat</button>
          {item.status === "pending" && <button className="table-action" type="button" disabled={saving} onClick={() => void setSchoolStatus(item, "active")}>Setujui</button>}
          {item.status === "pending" && <button className="danger-action" type="button" disabled={saving} onClick={() => void setSchoolStatus(item, "archived")}>Tolak</button>}
          {item.status !== "active" && item.status !== "pending" && <button className="table-action" type="button" disabled={saving} onClick={() => void setSchoolStatus(item, "active")}>Aktifkan</button>}
          {item.status === "active" && <button className="table-action" type="button" disabled={saving} onClick={() => void setSchoolStatus(item, "suspended")}>Tangguhkan</button>}
          {item.status !== "archived" && item.status !== "pending" && <button className="danger-action" type="button" disabled={saving} onClick={() => void setSchoolStatus(item, "archived")}>Arsipkan</button>}
          <button className="table-action" type="button" disabled={saving} onClick={() => void toggleBrandingLock(item)}>{item.branding_locked ? "Buka kunci branding" : "Kunci branding"}</button>
        </td>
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
    {invoiceSchool && <section className="card">
      <h3>Invoice: {invoiceSchool.school_name}</h3>
      <p className="muted">Hanya satu invoice yang belum selesai. Payment gateway belum digunakan; rekonsiliasi dicatat manual.</p>
      {invoiceSchool.configured ? <form onSubmit={issueInvoice}>
        <label>Nominal (IDR)<input name="amount_idr" type="number" min="0" step="1" required /></label>
        <label>Catatan<input name="note" maxLength={500} /></label>
        <button className="button" disabled={saving || loadingInvoices}>{saving ? "Menyimpan..." : "Terbitkan invoice"}</button>
      </form> : <p>Atur paket terlebih dahulu sebelum menerbitkan invoice.</p>}
      {loadingInvoices ? <p>Memuat invoice...</p> : invoices.length === 0 ? <p>Belum ada invoice.</p> :
        <div className="ranking-table-wrap"><table className="ranking-table">
          <thead><tr><th>Nomor</th><th>Nominal</th><th>Status</th><th>Referensi</th><th>Aksi</th></tr></thead>
          <tbody>{invoices.map((invoice) => <tr key={invoice.id}>
            <td>{invoice.invoice_number}</td>
            <td>{new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(invoice.amount_idr)}</td>
            <td>{invoice.status === "paid" ? "Lunas" : invoice.status === "void" ? "Batal" : "Terbit"}</td>
            <td>{invoice.payment_reference || invoice.note || "—"}</td>
            <td>{invoice.status === "issued" && <>
              <button className="table-action" type="button" disabled={saving} onClick={() => reconcile(invoice, "paid")}>Tandai lunas</button>
              <button className="table-action" type="button" disabled={saving} onClick={() => reconcile(invoice, "void")}>Batalkan</button>
            </>} <button className="table-action" type="button" onClick={() => void downloadInvoice(invoice)}>PDF</button></td>
          </tr>)}</tbody>
        </table></div>}
      <button className="button secondary" type="button" onClick={() => setInvoiceSchool(null)}>Tutup</button>
    </section>}
    {historySchool && <section className="card" style={{ marginTop: 16 }}>
      <h3>Riwayat langganan: {historySchool.school_name}</h3>
      {history.length === 0 ? <p className="muted">Belum ada perubahan paket yang tercatat.</p> :
        <div className="ranking-table-wrap"><table className="ranking-table">
          <thead><tr><th>Waktu</th><th>Aksi</th><th>Paket</th><th>Siswa</th><th>Guru</th><th>Berlaku sampai</th></tr></thead>
          <tbody>{history.map((event) => <tr key={event.id}>
            <td>{new Date(event.changed_at).toLocaleString("id-ID")}</td>
            <td>{event.action === "removed" ? "Dihapus/diarsipkan" : "Diatur"}</td>
            <td>{event.plan_name || "—"}</td>
            <td>{event.student_limit ?? "—"}</td>
            <td>{event.teacher_limit ?? "—"}</td>
            <td>{event.expires_at ? new Date(event.expires_at).toLocaleString("id-ID") : "—"}</td>
          </tr>)}</tbody>
        </table></div>}
      <button className="button secondary" type="button" onClick={() => setHistorySchool(null)}>Tutup</button>
    </section>}
  </section>;
}
