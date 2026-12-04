"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { api, PaymentSettings, PaymentSettingsInput } from "@/services/api";

export default function PaymentSettingsPanel() {
  const [settings, setSettings] = useState<PaymentSettings>();
  const [provider, setProvider] = useState("xendit");
  const [paymentEnvironment, setPaymentEnvironment] = useState("sandbox");
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const load = useCallback(() => api.paymentSettings().then((next) => { setSettings(next); setProvider(next.provider); setPaymentEnvironment(next.payment_environment || "sandbox"); }).catch((reason) => setError(reason instanceof Error ? reason.message : "Pengaturan pembayaran gagal dimuat.")), []);
  useEffect(() => { void load(); }, [load]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setSaving(true); setError(""); setMessage("");
    // currentTarget menjadi null setelah handler async selesai, jadi simpan
    // referensi elemen form lebih dulu.
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const input: PaymentSettingsInput = {};
    const baseUrl = String(form.get("base_url") ?? "").trim();
    const success = String(form.get("success_redirect_url") ?? "").trim();
    const failure = String(form.get("failure_redirect_url") ?? "").trim();
    const secret = String(form.get("secret_key") ?? "").trim();
    const token = String(form.get("webhook_token") ?? "").trim();
    const merchantCode = String(form.get("merchant_code") ?? "").trim();
    const callback = String(form.get("callback_url") ?? "").trim();
    const paymentEnvironment = String(form.get("payment_environment") ?? "").trim();
    input.provider = provider;
    input.payment_environment = paymentEnvironment;
    if (baseUrl) input.base_url = baseUrl;
    // Field berikut selalu dikirim agar string kosong berarti menghapus nilai,
    // bukan mempertahankan nilai yang sebelumnya tersimpan.
    input.callback_url = callback;
    input.success_redirect_url = success;
    input.failure_redirect_url = failure;
    if (secret) input.secret_key = secret;
    if (token) input.webhook_token = token;
    if (merchantCode) input.merchant_code = merchantCode;
    try {
      const saved = await api.updatePaymentSettings(input);
      setSettings(saved);
      setProvider(saved.provider);
      setPaymentEnvironment(saved.payment_environment || "sandbox");
      formElement.reset();
      setMessage("Konfigurasi tersimpan dan langsung berlaku tanpa restart server.");
    } catch (reason) { setError(reason instanceof Error ? reason.message : "Pengaturan gagal disimpan."); }
    finally { setSaving(false); }
  }

  if (!settings && !error) return <section className="admin-view"><div className="card">Memuat pengaturan pembayaran...</div></section>;
  if (!settings) return <section className="admin-view"><p className="error">{error}</p></section>;

  return <form key={settings.updated_at} className="settings-view" onSubmit={save}>
    <div className="settings-heading"><div><p className="eyebrow">Integrasi pembayaran</p><h2>Penyedia pembayaran</h2><p className="muted">Pilih Xendit atau Duitku, lalu isi kredensial dari dashboard masing-masing. Nilai rahasia disimpan terenkripsi dan hanya ditampilkan tersamar.</p></div><button className="button" disabled={saving}>{saving ? "Menyimpan..." : "Simpan konfigurasi"}</button></div>
    {message && <p className="finance-success">{message}</p>}{error && <p className="error">{error}</p>}
    <div className="payment-status-row">
      <span className={`status-pill ${settings.provider === "duitku" ? "active" : "inactive"}`}>Provider: {settings.provider}</span>
      <span className={`status-pill ${settings.secret_key_configured ? "active" : "inactive"}`}>Secret/API key{settings.secret_key_configured ? `: ${settings.secret_key_masked}` : ": belum diatur"}</span>
      <span className={`status-pill ${settings.webhook_token_configured ? "active" : "inactive"}`}>Webhook token{settings.webhook_token_configured ? ": " + settings.webhook_token_masked : ": belum diatur"}</span>
      <span className={`status-pill ${settings.environment === "production" ? "active" : "inactive"}`}>Lingkungan: {settings.environment}</span>
    </div>
    <section className="card settings-card"><div className="settings-card-title"><div><h3>Kredensial</h3><p>Kosongkan bila mempertahankan nilai yang sudah tersimpan.</p></div><span>Rahasia</span></div>
    <div className="settings-grid two">
      <label>Provider<select name="provider" value={provider} onChange={e=>setProvider(e.target.value)}><option value="xendit">Xendit</option><option value="duitku">Duitku</option></select></label>
      <label>Payment Environment<select name="payment_environment" value={paymentEnvironment} onChange={e=>setPaymentEnvironment(e.target.value)}><option value="sandbox">Sandbox</option><option value="production">Produksi</option></select></label>
      <label>Merchant code Duitku<input name="merchant_code" maxLength={40} placeholder="DXXXX" /></label>
      <label>Secret key Xendit / API key Duitku<input type="password" name="secret_key" autoComplete="new-password" placeholder="xnd_development_... atau API key Duitku" /></label>
      <label>Webhook callback token (Xendit)<input type="password" name="webhook_token" autoComplete="new-password" minLength={32} placeholder="Minimal 32 karakter" /></label>
    </div><small className="form-helper">Webhook token dipakai Xendit via header X-Callback-Token. Duitku memverifikasi callback dengan HMAC memakai merchant code dan API key.</small></section>
    <section className="card settings-card"><div className="settings-card-title"><div><h3>Endpoint</h3><p>URL di luar localhost wajib memakai https.</p></div><span>Networking</span></div><div className="settings-grid">
      <label>Base URL<input type="url" name="base_url" placeholder="https://api.xendit.co atau https://api-sandbox.duitku.com"/></label>
      <label>Callback URL Duitku<input type="url" name="callback_url" placeholder="https://siap-siap.my.id/api/v1/webhooks/payment"/></label>
      <label>Redirect sukses<input type="url" name="success_redirect_url" placeholder="https://siap-siap.my.id/checkout/sukses"/></label>
      <label>Redirect gagal<input type="url" name="failure_redirect_url" placeholder="https://siap-siap.my.id/checkout/gagal"/></label>
    </div><small className="form-helper">Redirect opsional; untuk pengembangan lokal diizinkan memakai http://localhost.</small></section>
    <section className="card settings-card"><div className="settings-card-title"><div><h3>Panduan</h3><p>Langkah penerapan di dashboard penyedia.</p></div><span>Alur</span></div><ul className="settings-tips">
      <li>Xendit: salin Secret Key dari menu Develop → API Keys (awalan <code>xnd_development_</code> untuk sandbox), lalu daftarkan webhook dengan callback token minimal 32 karakter.</li>
      <li>Duitku: salin Merchant Code dan API Key dari dashboard merchant. Untuk sandbox gunakan base URL <code>https://api-sandbox.duitku.com</code>.</li>
      <li>Daftarkan callback URL <code>&quot;https://&lt;domain&gt;/api/v1/webhooks/payment&quot;</code> di dashboard Duitku. Callback memakai POST x-www-form-urlencoded dan signature HMAC-SHA256.</li>
      <li>Harga, masa aktif, dan metode pembayaran diatur paket per paket lewat katalog.</li>
      <li>Perubahan di panel ini langsung dipakai tanpa me-restart server.</li>
    </ul></section>
  </form>;
}
