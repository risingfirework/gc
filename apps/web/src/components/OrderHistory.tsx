"use client";

import { useCallback, useEffect, useState } from "react";
import { APIError, api, MyTransaction } from "@/services/api";
import EmptyState from "./EmptyState";
import Toast, { ToastState } from "./Toast";

const rupiah = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });

const statusLabels: Record<string, string> = {
  pending: "Menunggu pembayaran",
  paid: "Lunas",
  failed: "Gagal",
  expired: "Kedaluwarsa",
  refund_pending: "Refund diproses",
  refunded: "Direfund",
};

function statusLabel(status: string) {
  return statusLabels[status] ?? status;
}

function canBePaid(item: MyTransaction, now: number) {
  if (item.status !== "pending" || !item.payment_url) return false;
  return !item.expires_at || new Date(item.expires_at).getTime() > now;
}

// effectiveStatus menyesuaikan status pending yang sudah melewati batas waktu
// gateway secara langsung, tanpa menunggu scheduler backend.
function effectiveStatus(item: MyTransaction, now: number) {
  if (item.status === "pending" && item.expires_at && new Date(item.expires_at).getTime() <= now) {
    return "expired";
  }
  return item.status;
}

function remainingTime(item: MyTransaction, now: number) {
  if (!item.expires_at) return "";
  const diff = new Date(item.expires_at).getTime() - now;
  if (diff <= 0) return "";
  const totalSeconds = Math.floor(diff / 1000);
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;
  return `${minutes}:${String(seconds).padStart(2, "0")}`;
}

export default function OrderHistory({ refreshKey = 0 }: { refreshKey?: number }) {
  const [items, setItems] = useState<MyTransaction[] | null>(null);
  const [error, setError] = useState("");
  const [downloading, setDownloading] = useState("");
  const [toast, setToast] = useState<ToastState>(null);
  const [now, setNow] = useState(() => Date.now());
  const closeToast = useCallback(() => setToast(null), []);

  const load = useCallback(() => {
    api.myTransactions()
      .then((data) => {
        setError("");
        setItems(data);
      })
      .catch((reason) => {
        setItems([]);
        setError(reason instanceof Error ? reason.message : "Riwayat pesanan gagal dimuat.");
      });
  }, []);

  useEffect(() => { load(); }, [load, refreshKey]);

  // Detak waktu agar tombol bayar hilang tepat saat batas waktu gateway lewat,
  // meski halaman tidak di-refresh.
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);

  // Segarkan status setelah pengguna kembali dari jendela pembayaran.
  useEffect(() => {
    const onFocus = () => {
      setNow(Date.now());
      load();
    };
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, [load]);

  function resumePayment(item: MyTransaction) {
    const url = item.payment_url;
    if (!url) return;
    const paymentWindow = window.open(url, "tka-payment", "popup,width=520,height=760");
    if (!paymentWindow) window.location.assign(url);
  }

  async function downloadInvoice(item: MyTransaction) {
    if (downloading) return;
    setDownloading(item.id);
    try {
      const blob = await api.downloadInvoice(item.id);
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = `${item.invoice_number}.pdf`;
      document.body.appendChild(anchor);
      anchor.click();
      anchor.remove();
      URL.revokeObjectURL(url);
      setToast({ message: "Invoice berhasil diunduh.", tone: "success" });
    } catch (reason) {
      setToast({ message: reason instanceof APIError ? reason.message : "Invoice gagal diunduh.", tone: "error" });
    } finally {
      setDownloading("");
    }
  }

  if (error) return <p className="error">{error}</p>;
  if (items === null) return <div className="card empty-state">Memuat riwayat pesanan...</div>;
  if (items.length === 0) {
    return <EmptyState
      icon="cart"
      title="Belum ada pesanan"
      description="Pesanan paket dan status pembayarannya akan muncul di sini, termasuk yang masih menunggu pembayaran."
    />;
  }

  return <>
    <div className="card transactions-table-card">
      <div className="transactions-table-wrap">
        <table className="transactions-table">
          <thead><tr><th>Invoice</th><th>Paket</th><th>Total</th><th>Status</th><th>Aksi</th></tr></thead>
          <tbody>
            {items.map((item) => {
              const status = effectiveStatus(item, now);
              const payable = canBePaid(item, now);
              const downloadable = status === "paid" || status === "refunded";
              const remaining = remainingTime(item, now);
              return <tr key={item.id}>
                <td>
                  <strong>{item.invoice_number}</strong>
                  <small className="order-date">{new Date(item.created_at).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" })}</small>
                </td>
                <td>{item.package_title || "Paket tidak tersedia"}</td>
                <td>{rupiah.format(item.amount)}</td>
                <td>
                  <span className={`status-pill ${status}`}>{statusLabel(status)}</span>
                  {status === "pending" && remaining && <small className="order-date">Bayar dalam {remaining}</small>}
                  {status === "pending" && item.expires_at && <small className="order-date">Sebelum {new Date(item.expires_at).toLocaleString("id-ID", { day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" })}</small>}
                  {item.paid_at && <small className="order-date">Dibayar {new Date(item.paid_at).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" })}</small>}
                </td>
                <td>
                  {payable && <button type="button" className="button small-btn" onClick={() => resumePayment(item)}>Lanjutkan bayar</button>}
                  {downloadable && <button type="button" className="button secondary small-btn" disabled={downloading === item.id} onClick={() => void downloadInvoice(item)}>{downloading === item.id ? "Mengunduh..." : "Unduh invoice"}</button>}
                  {!payable && !downloadable && <span className="muted">—</span>}
                </td>
              </tr>;
            })}
          </tbody>
        </table>
      </div>
    </div>
    <Toast toast={toast} onClose={closeToast}/>
  </>;
}
