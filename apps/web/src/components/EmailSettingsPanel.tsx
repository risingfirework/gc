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
      <div className="settings-heading"><div><p className="eyebrow">Email transaksional</p><h2>Pengiriman email</h2><p className="muted">Dipakai untuk verifikasi akun, reset kata sandi, dan pesan penting. Kredensial disimpan terenkripsi dan hanya ditampilkan tersamar.</p></div><button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan konfigurasi"}</button></div>
      {message && <p className="finance-success">{message}</p>}{error && <p className="error">{error}</p>}
      <div className="payment-status-row">
        <span className={`status-pill ${settings.enabled ? "active" : "inactive"}`}>Status: {settings.enabled ? "Aktif" : "Nonaktif"}</span>
        <span className={`status-pill ${settings.provider === "resend" ? "active" : "inactive"}`}>Provider: {settings.provider}</span>
        <span className={`status-pill ${settings.from_email ? "active" : "inactive"}`}>{settings.from_email ? `Pengirim: ${settings.from_email}` : "Pengirim: belum diatur"}</span>
        <span className={`status-pill ${settings.resend_api_key_configured ? "active" : "inactive"}`}>API key Resend{settings.resend_api_key_configured ? `: ${settings.resend_api_key_masked}` : ": belum diatur"}</span>
      </div>

      <section className="card settings-card"><div className="settings-card-title"><div><h3>Status & pengirim</h3><p>Email tidak akan dikirim sebelum status aktif dan alamat pengirim diisi.</p></div><span>Wajib</span></div>
        <div className="settings-grid two">
          <label className="email-enable-toggle"><input type="checkbox" checked={enabled} onChange={(event) => setEnabled(event.target.checked)} /> Aktifkan pengiriman email</label>
          <label>Provider<select name="provider" value={provider} onChange={(event) => setProvider(event.target.value as "resend" | "smtp")}><option value="resend">Resend (HTTP API)</option><option value="smtp">SMTP</option></select></label>
          <label>Email pengirim<input type="email" name="from_email" defaultValue={settings.from_email} maxLength={320} placeholder="no-reply@siap-siap.my.id" required={enabled} /></label>
          <label>Nama pengirim<input type="text" name="from_name" defaultValue={settings.from_name} maxLength={120} placeholder="SIAP TKA" /></label>
        </div>
        <small className="form-helper">Alamat pengirim harus memakai domain yang sudah diverifikasi di penyedia email. Untuk Resend, verifikasi domain di dashboard Resend terlebih dahulu.</small>
      </section>

      {provider === "resend" ? <section className="card settings-card"><div className="settings-card-title"><div><h3>Resend</h3><p>Kirim lewat HTTP API di port 443 agar tidak terhalang firewall.</p></div><span>Rahasia</span></div>
        <div className="settings-grid">
          <label>API key Resend<input type="password" name="resend_api_key" autoComplete="new-password" placeholder={settings.resend_api_key_configured ? "Tersimpan — isi hanya untuk mengganti" : "re_..."} /></label>
        </div>
        <small className="form-helper">Buat API key di dashboard Resend → API Keys. Kosongkan untuk mempertahankan key yang sudah tersimpan.</small>
      </section> : <section className="card settings-card"><div className="settings-card-title"><div><h3>SMTP</h3><p>Gunakan port 465 (TLS langsung) atau 587 (STARTTLS).</p></div><span>Rahasia</span></div>
        <div className="settings-grid two">
          <label>Host SMTP<input type="text" name="smtp_host" defaultValue={settings.smtp_host} maxLength={255} placeholder="smtp.resend.com" /></label>
          <label>Port SMTP<input type="text" name="smtp_port" defaultValue={settings.smtp_port || "587"} maxLength={10} inputMode="numeric" placeholder="587" /></label>
          <label>Username SMTP<input type="text" name="smtp_username" defaultValue={settings.smtp_username} maxLength={320} autoComplete="username" placeholder="resend" /></label>
          <label>Kata sandi SMTP<input type="password" name="smtp_password" autoComplete="new-password" placeholder={settings.smtp_password_configured ? "Tersimpan — isi hanya untuk mengganti" : "Kata sandi atau API key"} /></label>
        </div>
        <small className="form-helper">Kosongkan kata sandi untuk mempertahankan nilai yang sudah tersimpan. Koneksi non-465 wajib mendukung STARTTLS.</small>
      </section>}
    </form>

    <form className="card settings-card" onSubmit={sendTest}>
      <div className="settings-card-title"><div><h3>Uji pengiriman</h3><p>Simpan konfigurasi terlebih dahulu, lalu kirim email uji ke alamat Anda.</p></div><span>Uji</span></div>
      {testMessage && <p className="finance-success">{testMessage}</p>}
      <div className="settings-grid two">
        <label>Email tujuan uji<input type="email" value={testTarget} onChange={(event) => setTestTarget(event.target.value)} placeholder="nama@email.com" required /></label>
        <label>&nbsp;<button className="button secondary" type="submit" disabled={testing || !settings.enabled}>{testing ? "Mengirim..." : "Kirim email uji"}</button></label>
      </div>
      {!settings.enabled && <small className="form-helper">Aktifkan dan simpan konfigurasi email sebelum mengirim email uji.</small>}
    </form>
  </div>;
}
