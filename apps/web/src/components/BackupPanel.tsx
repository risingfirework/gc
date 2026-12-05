"use client";

import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { api, BackupArtifact, BackupJob, BackupStatus } from "@/services/api";

const RESTORE_CONFIRM = "RESTORE KE DATABASE BARU";

function formatBytes(bytes: number) {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const index = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  return `${(bytes / 1024 ** index).toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

function formatDate(value?: string) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "—" : date.toLocaleString("id-ID");
}

function contentsLabel(item: Pick<BackupArtifact, "include_media" | "include_config" | "include_secrets">) {
  const parts = ["Database"];
  if (item.include_media) parts.push("media");
  if (item.include_config) parts.push("konfigurasi");
  if (item.include_secrets) parts.push("rahasia");
  return parts.join(" + ");
}

export default function BackupPanel() {
  const [status, setStatus] = useState<BackupStatus>();
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [includeMedia, setIncludeMedia] = useState(true);
  const [includeConfig, setIncludeConfig] = useState(true);
  const [includeSecrets, setIncludeSecrets] = useState(false);
  const [busy, setBusy] = useState("");
  const [job, setJob] = useState<BackupJob>();
  const [restoreFile, setRestoreFile] = useState<File>();
  const [restoreConfirm, setRestoreConfirm] = useState("");
  const [uploadPercent, setUploadPercent] = useState(0);
  const [downloadProgress, setDownloadProgress] = useState<{ id: string; received: number; total: number } | null>(null);
  const pollRef = useRef<number>(0);

  const load = useCallback(() => api.backupStatus().then(setStatus).catch((reason) => {
    setError(reason instanceof Error ? reason.message : "Status backup gagal dimuat.");
  }), []);
  useEffect(() => { void load(); }, [load]);

  useEffect(() => () => window.clearInterval(pollRef.current), []);

  function watch(next: BackupJob) {
    setJob(next);
    window.clearInterval(pollRef.current);
    if (next.status !== "running") return;
    pollRef.current = window.setInterval(() => {
      void api.backupJob(next.id).then((current) => {
        setJob(current);
        if (current.status !== "running") {
          window.clearInterval(pollRef.current);
          setBusy("");
          if (current.status === "completed" && current.kind === "backup") {
            setMessage(`Backup ${current.backup?.id ?? current.id} selesai.`);
            void load();
          }
          if (current.status === "completed" && current.kind === "restore") {
            setMessage(`Restore selesai ke database ${current.restore?.recovery_database}. Database produksi tidak diubah.`);
          }
          if (current.status === "failed") setError(current.error || "Operasi backup gagal.");
        }
      }).catch((reason) => setError(reason instanceof Error ? reason.message : "Status pekerjaan gagal dimuat."));
    }, 3000);
  }

  async function createBackup(event: FormEvent) {
    event.preventDefault();
    setError(""); setMessage("");
    setBusy("create");
    try {
      const created = await api.createBackup({
        include_media: includeMedia,
        include_config: includeConfig,
        include_secrets: includeSecrets,
      });
      setMessage("Backup sedang dibuat di server. Halaman ini akan diperbarui otomatis.");
      watch(created);
    } catch (reason) {
      setBusy("");
      setError(reason instanceof Error ? reason.message : "Backup gagal dimulai.");
    }
  }

  async function remove(item: BackupArtifact) {
    if (!window.confirm(`Hapus backup ${item.id}? Berkas ini tidak dapat dikembalikan.`)) return;
    setError(""); setMessage("");
    setBusy(item.id);
    try {
      await api.deleteBackup(item.id);
      setMessage(`Backup ${item.id} dihapus.`);
      await load();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Backup gagal dihapus.");
    } finally { setBusy(""); }
  }

  async function download(item: BackupArtifact) {
    setError(""); setMessage("");
    setBusy(`download-${item.id}`);
    setDownloadProgress({ id: item.id, received: 0, total: item.size_bytes });
    try {
      const blob = await api.downloadBackup(item.id, (received, total) => {
        setDownloadProgress({ id: item.id, received, total: total || item.size_bytes });
      });
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = `${item.id}.zip`;
      document.body.appendChild(anchor);
      anchor.click();
      anchor.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1500);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Backup gagal diunduh.");
    } finally { setBusy(""); setDownloadProgress(null); }
  }

  async function restore(event: FormEvent) {
    event.preventDefault();
    if (!restoreFile) return;
    if (restoreConfirm.trim() !== RESTORE_CONFIRM) {
      setError(`Ketik persis "${RESTORE_CONFIRM}" untuk melanjutkan.`);
      return;
    }
    if (!window.confirm("Restore hanya membuat database recovery baru. Database produksi tidak akan ditimpa. Lanjutkan?")) return;
    setError(""); setMessage("");
    setUploadPercent(0);
    setBusy("restore");
    try {
      const created = await api.restoreBackup(restoreFile, setUploadPercent);
      setMessage("Berkas terunggah. Restore ke database recovery sedang berjalan.");
      watch(created);
    } catch (reason) {
      setBusy("");
      setError(reason instanceof Error ? reason.message : "Restore gagal dimulai.");
    }
  }

  if (!status && !error) return <section className="admin-view"><div className="card">Memuat backup...</div></section>;

  const available = status?.available ?? false;
  const running = job?.status === "running";

  return <div className="settings-view">
    <div className="settings-heading">
      <div>
        <p className="eyebrow">Pemulihan data</p>
        <h2>Backup &amp; Restore</h2>
        <p className="muted">Backup mencakup database, media unggahan, dan konfigurasi deployment. Restore selalu masuk ke database baru; database produksi tidak pernah ditimpa dari panel ini.</p>
      </div>
    </div>
    {message && <p className="finance-success">{message}</p>}
    {error && <p className="error">{error}</p>}

    {!available && <section className="card settings-card">
      <h3>Layanan backup belum tersedia</h3>
      <p className="muted">Service backup belum dikonfigurasi di server ini. Atur <code>BACKUP_SERVICE_URL</code> dan <code>BACKUP_TOKEN</code>, lalu jalankan container backup.</p>
    </section>}

    {available && status && <>
      <section className="card settings-card">
        <div className="payment-status-row">
          <span className="status-pill active">Retensi: {status.retention} backup</span>
          <span className="status-pill active">Terpakai: {formatBytes(status.backup_dir_size_bytes)}</span>
          <span className={`status-pill ${status.last_backup ? "active" : "inactive"}`}>Terakhir: {formatDate(status.last_backup?.created_at)}</span>
        </div>
      </section>

      <form className="card settings-card" onSubmit={createBackup}>
        <div className="settings-card-title"><div><h3>Buat backup</h3><p>Proses berjalan di latar belakang dan bisa memakan beberapa menit.</p></div><span>Owner</span></div>
        <div className="settings-grid">
          <label className="checkbox-label"><input type="checkbox" checked={includeMedia} onChange={(event) => setIncludeMedia(event.target.checked)} /> Sertakan media unggahan</label>
          <label className="checkbox-label"><input type="checkbox" checked={includeConfig} onChange={(event) => setIncludeConfig(event.target.checked)} /> Sertakan konfigurasi deployment</label>
          <label className="checkbox-label"><input type="checkbox" checked={includeSecrets} onChange={(event) => setIncludeSecrets(event.target.checked)} /> Sertakan rahasia (kata sandi &amp; kunci)</label>
        </div>
        {includeSecrets && <p className="error">Rahasia ikut masuk ke dalam ZIP. Simpan berkas hasil unduhan di tempat yang aman dan jangan kirim lewat kanal yang tidak terenkripsi.</p>}
        <small className="form-helper">Database selalu disertakan. Backup yang melebihi batas retensi akan dihapus otomatis, mulai dari yang paling lama.</small>
        <div className="profile-form-actions">
          <span className="muted">{running && job?.kind === "backup" ? "Backup sedang berjalan..." : "Siap membuat backup baru."}</span>
          <button className="button" type="submit" disabled={busy !== "" || running}>{busy === "create" || (running && job?.kind === "backup") ? "Memproses..." : "Buat backup sekarang"}</button>
        </div>
      </form>

      <section className="card settings-card">
        <div className="settings-card-title"><div><h3>Riwayat backup</h3><p>{status.backups.length} berkas tersimpan di server.</p></div><span>Unduh</span></div>
        <div className="ranking-table-wrap">
          <table className="ranking-table">
            <thead><tr><th>Waktu</th><th>ID</th><th>Ukuran</th><th>Isi</th><th>SHA-256</th><th>Aksi</th></tr></thead>
            <tbody>
              {status.backups.length ? status.backups.map((item) => <tr key={item.id}>
                <td>{formatDate(item.created_at)}</td>
                <td><code>{item.id}</code></td>
                <td>{formatBytes(item.size_bytes)}</td>
                <td>{contentsLabel(item)}</td>
                <td><code title={item.sha256}>{item.sha256.slice(0, 12)}…</code></td>
                <td>
                  <div className="user-row-actions">
                    <button type="button" className="table-action" disabled={busy !== ""} onClick={() => void download(item)}>{busy === `download-${item.id}` ? (downloadProgress?.id === item.id && downloadProgress.total > 0 ? `Mengunduh ${Math.min(100, Math.round((downloadProgress.received / downloadProgress.total) * 100))}%` : "Mengunduh...") : "Unduh"}</button>
                    <button type="button" className="danger-action" disabled={busy !== ""} onClick={() => void remove(item)}>Hapus</button>
                  </div>
                </td>
              </tr>) : <tr><td colSpan={6} className="empty-state">Belum ada backup. Buat backup pertama dari formulir di atas.</td></tr>}
            </tbody>
          </table>
        </div>
      </section>

      <form className="card settings-card" onSubmit={restore}>
        <div className="settings-card-title"><div><h3>Restore ke database baru</h3><p>Unggah ZIP backup. Hasilnya adalah database recovery kosong yang terisi, bukan pengganti database produksi.</p></div><span>Aman</span></div>
        <div className="settings-grid">
          <label>Berkas backup (.zip)<input type="file" accept=".zip,application/zip" onChange={(event) => setRestoreFile(event.target.files?.[0])} required /></label>
          <label>Konfirmasi<input type="text" value={restoreConfirm} onChange={(event) => setRestoreConfirm(event.target.value)} placeholder={RESTORE_CONFIRM} autoComplete="off" required /></label>
        </div>
        <small className="form-helper">Ketik persis <strong>{RESTORE_CONFIRM}</strong>. Media dan konfigurasi di dalam ZIP diverifikasi, tetapi tidak ditulis ulang ke server produksi.</small>
        {busy === "restore" && uploadPercent > 0 && uploadPercent < 100 && <p className="muted">Mengunggah berkas: {uploadPercent}%</p>}
        {job?.kind === "restore" && job.restore && <div className="finance-success">
          <p>Database recovery: <strong>{job.restore.recovery_database}</strong></p>
          <p>Selesai dalam {job.restore.duration_seconds.toFixed(1)} detik. Isi: {Object.entries(job.restore.tables).map(([name, count]) => `${name} ${count}`).join(", ") || "tidak ada tabel yang dihitung"}.</p>
        </div>}
        {job?.kind === "restore" && job.status === "failed" && <p className="error">{job.error}</p>}
        <div className="profile-form-actions">
          <span className="muted">{running && job?.kind === "restore" ? "Restore sedang berjalan..." : "Produksi tetap berjalan normal selama restore."}</span>
          <button className="button secondary" type="submit" disabled={busy !== "" || running || restoreConfirm.trim() !== RESTORE_CONFIRM}>{busy === "restore" || (running && job?.kind === "restore") ? "Memulihkan..." : "Pulihkan ke database baru"}</button>
        </div>
      </form>
    </>}
  </div>;
}
