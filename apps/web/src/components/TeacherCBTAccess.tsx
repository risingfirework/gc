"use client";

import { ChangeEvent, FormEvent, useEffect, useState } from "react";
import { api, CBTAccessPackage, CBTAccessStatus, TeacherCBTPayment } from "@/services/api";
import DataImage from "./DataImage";

const money = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });
const dateLabel = (value?: string) => (value ? new Date(value).toLocaleDateString("id-ID", { day: "2-digit", month: "long", year: "numeric" }) : "—");
const dateTimeLabel = (value?: string) => (value ? new Date(value).toLocaleString("id-ID", { day: "2-digit", month: "long", year: "numeric", hour: "2-digit", minute: "2-digit" }) : "—");
const paymentStatusLabel: Record<string, string> = { pending: "Menunggu verifikasi", approved: "Disetujui", rejected: "Ditolak", cancelled: "Dibatalkan" };
const isGatewayPayment = (item: TeacherCBTPayment) => Boolean(item.payment_url && item.expires_at);
const paymentLinkActive = (item: TeacherCBTPayment, now = Date.now()) => Boolean(item.payment_url && item.expires_at && new Date(item.expires_at).getTime() > now);
const paymentStatusText = (item: TeacherCBTPayment) => {
  if (item.status === "pending" && isGatewayPayment(item)) {
    return paymentLinkActive(item) ? "Menunggu pembayaran" : "Kedaluwarsa";
  }
  return paymentStatusLabel[item.status] ?? item.status;
};

export function TeacherCBTAccessBanner({ access, onOpen }: { access: CBTAccessStatus; onOpen: () => void }) {
  if (access.settings.access_mode === "free") return null;
  const trialRemaining = Math.max(0, access.settings.free_quota - access.entitlement.free_quota_used);
  const tone = access.can_create_cbt ? (access.reason === "trial_available" ? "trial" : "ok") : access.reason === "pending_review" ? "pending" : "locked";
  return <section className={`cbt-access-banner ${tone}`}>
    <div className="cbt-access-banner-icon" aria-hidden="true">{access.can_create_cbt ? "✓" : access.reason === "pending_review" ? "…" : "!"}</div>
    <div className="cbt-access-banner-body">
      <strong>{access.can_create_cbt ? (access.reason === "trial_available" ? `Jatah gratis CBT tersedia (${trialRemaining} paket)` : "Akses CBT aktif") : "Akses CBT perlu diaktifkan"}</strong>
      <small>{access.message}</small>
      {access.can_create_cbt && access.entitlement.active_until && <small>Berlaku sampai {dateLabel(access.entitlement.active_until)}.</small>}
      {access.can_create_cbt && access.entitlement.total_student_limit > 0 && <small>Kapasitas: {access.entitlement.daily_student_limit} siswa unik/hari · {access.entitlement.total_student_limit} siswa unik selama masa aktif.</small>}
    </div>
    {!access.can_create_cbt && <button className="button" type="button" onClick={onOpen}>{access.reason === "pending_review" ? "Lihat status" : "Aktifkan akses"}</button>}
    {access.can_create_cbt && access.reason === "trial_available" && <span className="cbt-access-pill">Paket ke-{access.entitlement.free_quota_used + 1} dari {access.settings.free_quota} gratis</span>}
  </section>;
}

export function TeacherCBTAccessModal({ access, open, onClose, onSubmitted }: { access: CBTAccessStatus; open: boolean; onClose: () => void; onSubmitted: () => void }) {
  const [proof, setProof] = useState("");
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [history, setHistory] = useState<TeacherCBTPayment[]>([]);
  const [packages, setPackages] = useState<CBTAccessPackage[]>([]);
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    if (!open) return;
    api.teacherCBTPayments().then(setHistory).catch(() => { /* riwayat bersifat informatif */ });
    api.teacherCBTAccessPackages().then(setPackages).catch(() => { /* backend lama */ });
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [open]);

  if (!open) return null;

  function close() {
    if (saving) return;
    setError(""); setProof(""); setNote("");
    onClose();
  }

  function pickProof(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file) return;
    setError("");
    if (!file.type.startsWith("image/")) { setError("Bukti pembayaran harus berupa gambar."); return; }
    if (file.size > 4 * 1024 * 1024) { setError("Ukuran gambar maksimal 4 MB."); return; }
    const reader = new FileReader();
    reader.onload = () => setProof(String(reader.result ?? ""));
    reader.onerror = () => setError("Gambar gagal dibaca, coba lagi.");
    reader.readAsDataURL(file);
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!proof || saving) return;
    setSaving(true); setError("");
    try {
      await api.submitTeacherCBTPayment({ proof_image: proof, note: note.trim() });
      const items = await api.teacherCBTPayments();
      setHistory(items);
      setProof(""); setNote("");
      onSubmitted();
    } catch (reason) { setError(reason instanceof Error ? reason.message : "Pembayaran gagal dikirim."); }
    finally { setSaving(false); }
  }

  async function checkout(packageId: string) {
    if (saving) return;
    setSaving(true); setError("");
    try { const result = await api.checkoutTeacherCBTAccess(packageId); window.location.assign(result.payment_url); }
    catch (reason) { setError(reason instanceof Error ? reason.message : "Checkout gagal dibuat."); setSaving(false); }
  }

  const visibleHistory = history.filter((item) => item.status !== "pending" || !isGatewayPayment(item) || paymentLinkActive(item, now));
  const fallbackPending = access.pending_payment && (!isGatewayPayment(access.pending_payment) || paymentLinkActive(access.pending_payment, now)) ? access.pending_payment : undefined;
  const pending = visibleHistory.find((item) => item.status === "pending" && (!isGatewayPayment(item) || paymentLinkActive(item, now))) ?? fallbackPending;
  const pendingGateway = pending && isGatewayPayment(pending);
  const requiresPayment = access.settings.access_mode !== "free";
  const gatewayPackages = requiresPayment && access.settings.payment_mode === "gateway" && packages.length > 0;

  return <div className="modal-backdrop" onMouseDown={(event) => { if (event.target === event.currentTarget) close(); }}>
    <div className="card checkout-modal cbt-access-modal" onMouseDown={(event) => event.stopPropagation()}>
      <button type="button" className="modal-close" disabled={saving} onClick={close}>×</button>
      <p className="eyebrow">Akses fitur CBT</p>
      <h2>{pending ? (pendingGateway ? "Lanjutkan pembayaran CBT" : "Menunggu verifikasi admin") : access.can_create_cbt ? "Akses CBT Anda" : "Aktifkan akses CBT"}</h2>
      <p className="muted">{access.message}</p>

      {requiresPayment && access.settings.payment_mode !== "gateway" && <div className="cbt-tariff-card">
        <div><small>Tarif akses</small><strong>{money.format(access.settings.price_amount)}</strong></div>
        <div><small>Masa berlaku</small><strong>{access.settings.validity_days > 0 ? `${access.settings.validity_days} hari` : "Tanpa batas"}</strong></div>
        {access.settings.free_quota > 0 && <div><small>Jatah gratis</small><strong>{Math.max(0, access.settings.free_quota - access.entitlement.free_quota_used)} paket tersisa</strong></div>}
      </div>}

      {access.settings.payment_instructions && <div className="cbt-instructions"><strong>Instruksi pembayaran</strong><p>{access.settings.payment_instructions}</p></div>}
      {access.settings.contact_info && <p className="muted">Konfirmasi ke admin: {access.settings.contact_info}</p>}

      {pending && <div className="cbt-pending-note"><span aria-hidden="true">⏳</span><p><strong>{pendingGateway ? "Pembayaran belum selesai" : "Pembayaran sedang diperiksa"}</strong><small>{pendingGateway ? `Selesaikan pembayaran sebelum ${dateTimeLabel(pending.expires_at)}.` : "Admin akan memverifikasi bukti transfer Anda. Status akan diperbarui otomatis."}</small>{pendingGateway && pending.payment_url && <button className="button full" type="button" disabled={saving || !paymentLinkActive(pending, now)} onClick={() => window.location.assign(pending.payment_url!)}>{paymentLinkActive(pending, now) ? "Lanjutkan bayar di Duitku" : "Batas pembayaran terlewati"}</button>}</p></div>}
      {gatewayPackages && <div className="cbt-payment-form"><strong>{pendingGateway ? "Atau buat pesanan baru" : "Pilih paket akses"}</strong>{packages.map((item) => <button type="button" className="button full" key={item.id} disabled={saving} onClick={() => checkout(item.id)}>{item.name} · {money.format(item.price_amount)} · {item.validity_days} hari · {item.daily_student_limit} siswa/hari · {item.total_student_limit} siswa total</button>)}{error && <p className="error">{error}</p>}</div>}
      {!pending && !gatewayPackages && requiresPayment && !access.can_create_cbt ? <form className="cbt-payment-form" onSubmit={submit}>
          <label className="gate-file-browser"><span>Upload bukti transfer</span><input type="file" accept="image/*" onChange={pickProof} required /><small>Lampirkan screenshot atau foto bukti pembayaran (maks. 4 MB).</small></label>
          {proof && <div className="gate-proof-preview"><DataImage src={proof} alt="Pratinjau bukti pembayaran" width={480} height={360} /></div>}
          <label><span>Catatan untuk admin <em>Opsional</em></span><textarea rows={2} value={note} maxLength={500} onChange={(event) => setNote(event.target.value)} placeholder="Contoh: transfer atas nama sekolah." /></label>
          {error && <p className="error">{error}</p>}
          <button className="button full" disabled={saving || !proof}>{saving ? "Mengirim..." : "Kirim bukti pembayaran"}</button>
        </form> : !pending && !gatewayPackages && <div className="cbt-access-active"><span aria-hidden="true">✓</span><p><strong>Akses CBT aktif</strong><small>Anda dapat membuat paket CBT baru sesuai kebijakan yang berlaku.</small></p></div>}

      {visibleHistory.length > 0 && <div className="cbt-payment-history">
        <strong>Riwayat pembayaran</strong>
        {visibleHistory.map((item) => <div className="cbt-payment-row" key={item.id}>
          <div><strong>{money.format(item.amount)}</strong><small>{dateLabel(item.created_at)}</small>{item.status === "pending" && isGatewayPayment(item) && <small>Batas bayar: {dateTimeLabel(item.expires_at)}</small>}</div>
          <span className={`request-status ${item.status}`}>{paymentStatusText(item)}</span>
          {item.status === "pending" && isGatewayPayment(item) && item.payment_url && <button className="table-action" type="button" disabled={!paymentLinkActive(item, now)} onClick={() => window.location.assign(item.payment_url!)}>{paymentLinkActive(item, now) ? "Lanjutkan bayar" : "Kedaluwarsa"}</button>}
          {item.rejection_reason && <small className="cbt-payment-reason">{item.rejection_reason}</small>}
        </div>)}
      </div>}
    </div>
  </div>;
}
