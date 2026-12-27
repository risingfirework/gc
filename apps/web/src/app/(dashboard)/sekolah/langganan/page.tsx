"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, SchoolBillingStatus, SchoolOrder, SchoolPackage, tokenStore } from "@/services/api";

const rupiah = (value: number) => new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(value);
const dateOnly = (value: string | null | undefined) => (value ? new Date(value).toLocaleDateString("id-ID", { day: "2-digit", month: "long", year: "numeric" }) : "—");

const orderStatusLabel = (status: string) =>
  status === "paid" ? "Lunas" : status === "pending" ? "Menunggu pembayaran" : status === "expired" ? "Kedaluwarsa" : "Dibatalkan";

export default function SchoolSubscriptionPurchasePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [status, setStatus] = useState<SchoolBillingStatus | null>(null);
  const [packages, setPackages] = useState<SchoolPackage[]>([]);
  const [orders, setOrders] = useState<SchoolOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const selectSchool = useCallback((id: string) => {
    setSchoolID(id);
    setStatus(null);
    setOrders([]);
    setError("");
  }, []);

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const requested = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((items) => {
      setSchools(items);
      const selected = items.find((item) => item.id === requested) ?? items[0];
      if (selected) selectSchool(selected.id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router, selectSchool]);

  useEffect(() => {
    api.schoolPackages().then(setPackages).catch(() => undefined);
  }, []);

  const reload = useCallback(async () => {
    if (!schoolID) return;
    try {
      const [st, list] = await Promise.all([api.schoolBillingStatus(schoolID), api.schoolBillingOrders(schoolID)]);
      setStatus(st);
      setOrders(list);
      setError("");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Status langganan gagal dimuat.");
    }
  }, [schoolID]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    Promise.all([api.schoolBillingStatus(schoolID), api.schoolBillingOrders(schoolID)])
      .then(([st, list]) => { if (active) { setStatus(st); setOrders(list); setError(""); } })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Status langganan gagal dimuat."); });
    return () => { active = false; };
  }, [schoolID]);

  const selectedSchool = schools.find((item) => item.id === schoolID);
  const pending = orders.find((item) => item.status === "pending" && item.payment_url && (!item.expires_at || new Date(item.expires_at) > new Date()));

  async function checkout(pkg: SchoolPackage) {
    if (busy || !schoolID) return;
    if (!window.confirm(`Beli paket ${pkg.name} (${rupiah(pkg.price_amount)} untuk ${pkg.validity_days} hari)?`)) return;
    setBusy(pkg.id);
    setError("");
    setMessage("");
    try {
      const order = await api.schoolBillingCheckout(schoolID, pkg.id);
      if (order.payment_url) {
        window.location.assign(order.payment_url);
        return;
      }
      setMessage(`Pesanan ${order.invoice_number} dibuat. Muat ulang untuk melihat tautan pembayaran.`);
      await reload();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Checkout langganan gagal.");
    } finally {
      setBusy("");
    }
  }

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Langganan sekolah</h1>
            <p className="muted">Aktifkan atau perpanjang paket portal {selectedSchool?.name ?? "sekolah Anda"} — batas siswa, guru, dan masa berlaku mengikuti paket yang dipilih.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card" role="status">{message}</div>}
        {loading ? <section className="card">Memuat...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi operator sekolah.</p></section>
        ) : (
          <>
            <section className="card">
              <label htmlFor="school">Sekolah</label>
              <select id="school" value={schoolID} onChange={(event) => selectSchool(event.target.value)}>
                {schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}
              </select>
              {status && <div className="admin-stats" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(150px, 1fr))", marginTop: 16 }}>
                <div className="admin-stat"><span>Paket</span><strong style={{ fontSize: 20 }}>{status.plan_name || "Belum berlangganan"}</strong></div>
                <div className="admin-stat"><span>Status</span><strong style={{ fontSize: 20, color: status.active ? "var(--primary)" : undefined }}>{status.active ? "Aktif" : status.plan_name ? "Kedaluwarsa" : "Tidak aktif"}</strong></div>
                <div className="admin-stat"><span>Berlaku sampai</span><strong style={{ fontSize: 20 }}>{dateOnly(status.expires_at)}</strong></div>
                <div className="admin-stat"><span>Siswa aktif</span><strong style={{ fontSize: 20 }}>{status.students}{status.student_limit ? ` / ${status.student_limit}` : ""}</strong></div>
                <div className="admin-stat"><span>Guru aktif</span><strong style={{ fontSize: 20 }}>{status.teachers}{status.teacher_limit ? ` / ${status.teacher_limit}` : ""}</strong></div>
              </div>}
              {pending && (
                <p style={{ marginTop: 16 }}>
                  Pembayaran menunggu untuk invoice <b>{pending.invoice_number}</b> (kadaluarsa {dateOnly(pending.expires_at)}).{" "}
                  <button className="table-action" type="button" onClick={() => { if (pending.payment_url) window.location.assign(pending.payment_url); }}>Lanjutkan pembayaran</button>
                </p>
              )}
            </section>
            <section className="card" style={{ marginTop: 16 }}>
              <h2>Paket tersedia</h2>
              {packages.length === 0 ? <p className="muted">Belum ada paket yang dipublikasikan administrator. Silakan hubungi tim platform.</p> : (
                <div className="ranking-table-wrap"><table className="ranking-table">
                  <thead><tr><th>Paket</th><th>Batas anggota</th><th>Masa aktif</th><th>Harga</th><th></th></tr></thead>
                  <tbody>{packages.map((pkg) => <tr key={pkg.id}>
                    <td><b>{pkg.name}</b>{pkg.description && <><br /><span className="muted">{pkg.description}</span></>}</td>
                    <td>{pkg.student_limit} siswa<br />{pkg.teacher_limit} guru</td>
                    <td>{pkg.validity_days} hari</td>
                    <td>{rupiah(pkg.price_amount)}</td>
                    <td><button className="button" type="button" disabled={busy === pkg.id} onClick={() => void checkout(pkg)}>{busy === pkg.id ? "Memproses..." : status?.active ? "Perpanjang" : "Beli"}</button></td>
                  </tr>)}</tbody>
                </table></div>
              )}
              <p className="muted" style={{ marginTop: 12 }}>Pembayaran QRIS / virtual account / e-wallet diproses gateway pembayaran. Langganan aktif otomatis begitu pembayaran terkonfirmasi.</p>
            </section>
            <section className="card" style={{ marginTop: 16 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
                <h2>Riwayat pembelian</h2>
                <button className="button secondary" type="button" onClick={() => void reload()}>Muat ulang status</button>
              </div>
              {orders.length === 0 ? <p className="muted">Belum ada transaksi langganan.</p> : (
                <div className="ranking-table-wrap"><table className="ranking-table">
                  <thead><tr><th>Invoice</th><th>Paket</th><th>Nominal</th><th>Status</th><th>Tanggal</th><th>Periode aktif</th></tr></thead>
                  <tbody>{orders.map((item) => <tr key={item.id}>
                    <td>{item.invoice_number}</td>
                    <td>{item.package_name}</td>
                    <td>{rupiah(item.amount)}</td>
                    <td>{orderStatusLabel(item.status)}</td>
                    <td>{new Date(item.created_at).toLocaleString("id-ID")}</td>
                    <td>{item.period_start ? `${dateOnly(item.period_start)} — ${dateOnly(item.period_end)}` : "—"}</td>
                  </tr>)}</tbody>
                </table></div>
              )}
            </section>
          </>
        )}
      </div>
    </main>
  );
}
