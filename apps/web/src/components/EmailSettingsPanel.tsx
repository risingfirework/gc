"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { api, EmailSettings, EmailSettingsInput } from "@/services/api";

export default function EmailSettingsPanel() {
  const [settings, setSettings] = useState<EmailSettings>();
  const [enabled, setEnabled] = useState(false);
  const [provider, setProvider] = useState<"resend" | "smtp">("resend");
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testTarget, setTestTarget] = useState("");
  const [message, setMessage] = useState("");
  const [testMessage, setTestMessage] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(() => api.emailSettings().then((next) => {
    setSettings(next);
    setEnabled(next.enabled);
    setProvider(next.provider === "smtp" ? "smtp" : "resend");
  }).catch((reason) => setError(reason instanceof Error ? reason.message : "Pengaturan email gagal dimuat.")), []);
  useEffect(() => { void load(); }, [load]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true); setError(""); setMessage("");
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const input: EmailSettingsInput = {
      enabled,
      provider,
      from_email: String(form.get("from_email") ?? "").trim(),
      from_name: String(form.get("from_name") ?? "").trim(),
      smtp_host: String(form.get("smtp_host") ?? "").trim(),
      smtp_port: String(form.get("smtp_port") ?? "").trim(),
      smtp_username: String(form.get("smtp_username") ?? "").trim(),
    };
    const resendKey = String(form.get("resend_api_key") ?? "").trim();
    const smtpPassword = String(form.get("smtp_password") ?? "");
    if (resendKey) input.resend_api_key = resendKey;
    if (smtpPassword) input.smtp_password = smtpPassword;
    try {
      const saved = await api.updateEmailSettings(input);
      setSettings(saved);
      setEnabled(saved.enabled);
      setProvider(saved.provider === "smtp" ? "smtp" : "resend");
      formElement.reset();
      setMessage("Konfigurasi email tersimpan dan langsung berlaku tanpa restart server.");
    } catch (reason) { setError(reason instanceof Error ? reason.message : "Pengaturan email gagal disimpan."); }
    finally { setSaving(false); }
  }

  async function sendTest(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!testTarget.trim()) return;
    setTesting(true); setTestMessage(""); setError("");
    try {
      const result = await api.testEmailSettings(testTarget.trim());
      setTestMessage(result.message || "Email uji berhasil dikirim.");
    } catch (reason) { setError(reason instanceof Error ? reason.message : "Email uji gagal dikirim."); }
    finally { setTesting(false); }
  }

  if (!settings && !error) return <section className="admin-view"><div className="card">Memuat pengaturan email...</div></section>;
  if (!settings) return <section className="admin-view"><p className="error">{error}</p></section>;

  return <div className="settings-view">
    <form key={settings.updated_at} onSubmit={save}>
      <div className="email-settings-hero"><div className="email-settings-hero-copy"><span className="email-settings-icon" aria-hidden="true">✉</span><div><p className="eyebrow">Email transaksional</p><h2>Pengiriman email</h2><p className="muted">Atur pengirim untuk verifikasi akun, reset kata sandi, dan pesan penting lainnya.</p></div></div><button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan konfigurasi"}</button></div>
      {message && <p className="finance-success">{message}</p>}{error && <p className="error">{error}</p>}
      <div className="email-status-grid">
        <div className={`email-status-card ${settings.enabled ? "is-ready" : ""}`}><span className="email-status-dot" aria-hidden="true" /><div><small>Status layanan</small><strong>{settings.enabled ? "Aktif" : "Nonaktif"}</strong></div></div>
        <div className="email-status-card"><span className="email-status-symbol" aria-hidden="true">↗</span><div><small>Provider</small><strong>{settings.provider === "smtp" ? "SMTP" : "Resend"}</strong></div></div>
        <div className="email-status-card"><span className="email-status-symbol" aria-hidden="true">@</span><div><small>Alamat pengirim</small><strong>{settings.from_email || "Belum diatur"}</strong></div></div>
      </div>

      <section className="card settings-card email-settings-section"><div className="settings-card-title"><div><h3>Identitas pengirim</h3><p>Informasi yang akan terlihat oleh penerima email.</p></div><span>01</span></div>
        <div className="settings-grid two">
          <label className="email-enable-toggle"><input type="checkbox" checked={enabled} onChange={(event) => setEnabled(event.target.checked)} /><span><strong>Aktifkan pengiriman email</strong><small>Email akan dikirim otomatis setelah konfigurasi valid.</small></span></label>
          <label>Email pengirim<input type="email" name="from_email" defaultValue={settings.from_email} maxLength={320} placeholder="no-reply@siap-siap.my.id" required={enabled} /></label>
          <label>Nama pengirim<input type="text" name="from_name" defaultValue={settings.from_name} maxLength={120} placeholder="SIAP TKA" /></label>
          <label>Provider<select name="provider" value={provider} onChange={(event) => setProvider(event.target.value as "resend" | "smtp")}><option value="resend">Resend (HTTP API)</option><option value="smtp">SMTP</option></select></label>
        </div>
        <small className="form-helper">Alamat pengirim harus memakai domain yang sudah diverifikasi di penyedia email. Untuk Resend, verifikasi domain di dashboard Resend terlebih dahulu.</small>
      </section>

      {provider === "resend" ? <section className="card settings-card email-settings-section"><div className="settings-card-title"><div><h3>Koneksi Resend</h3><p>Kirim lewat HTTP API yang cepat dan aman di port 443.</p></div><span>02</span></div>
        <div className="settings-grid">
          <label>API key Resend<input type="password" name="resend_api_key" autoComplete="new-password" placeholder={settings.resend_api_key_configured ? "Tersimpan — isi hanya untuk mengganti" : "re_..."} /></label>
        </div>
        <small className="form-helper">Buat API key di dashboard Resend → API Keys. Kosongkan untuk mempertahankan key yang sudah tersimpan.</small>
      </section> : <section className="card settings-card email-settings-section"><div className="settings-card-title"><div><h3>Koneksi SMTP</h3><p>Gunakan port 465 (TLS langsung) atau 587 (STARTTLS).</p></div><span>02</span></div>
        <div className="settings-grid two">
          <label>Host SMTP<input type="text" name="smtp_host" defaultValue={settings.smtp_host} maxLength={255} placeholder="smtp.resend.com" /></label>
          <label>Port SMTP<input type="text" name="smtp_port" defaultValue={settings.smtp_port || "587"} maxLength={10} inputMode="numeric" placeholder="587" /></label>
          <label>Username SMTP<input type="text" name="smtp_username" defaultValue={settings.smtp_username} maxLength={320} autoComplete="username" placeholder="resend" /></label>
          <label>Kata sandi SMTP<input type="password" name="smtp_password" autoComplete="new-password" placeholder={settings.smtp_password_configured ? "Tersimpan — isi hanya untuk mengganti" : "Kata sandi atau API key"} /></label>
        </div>
        <small className="form-helper">Kosongkan kata sandi untuk mempertahankan nilai yang sudah tersimpan. Koneksi non-465 wajib mendukung STARTTLS.</small>
      </section>}
    </form>

    <form className="card settings-card email-test-card" onSubmit={sendTest}>
      <div className="settings-card-title"><div><h3>Uji pengiriman</h3><p>Kirim satu email percobaan untuk memastikan konfigurasi sudah benar.</p></div><span>03</span></div>
      {testMessage && <p className="finance-success">{testMessage}</p>}
      <div className="settings-grid two">
        <label>Email tujuan uji<input type="email" value={testTarget} onChange={(event) => setTestTarget(event.target.value)} placeholder="nama@email.com" required /></label>
        <label>&nbsp;<button className="button secondary" type="submit" disabled={testing || !settings.enabled}>{testing ? "Mengirim..." : "Kirim email uji"}</button></label>
      </div>
      {!settings.enabled && <small className="form-helper">Aktifkan dan simpan konfigurasi email sebelum mengirim email uji.</small>}
    </form>
  </div>;
}
