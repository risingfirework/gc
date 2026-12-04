"use client";

import { FormEvent, useState } from "react";

export default function KontakPanel() {
  const [kontak, setKontak] = useState<{ email?: string; phone?: string; wa?: string }>({});
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");

  const handleChange = (e: FormEvent) => {
    const target = e.target as HTMLInputElement;
    if (target.name === "email") setKontak((prev) => ({ ...prev, email: target.value }));
    if (target.name === "phone") setKontak((prev) => ({ ...prev, phone: target.value }));
    if (target.name === "wa") setKontak((prev) => ({ ...prev, wa: target.value }));
  };

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSaving(true);
    setMessage("");
    try {
      // Kirim ke API atau simpan local
      setMessage("Konfigurasi kontak tersimpan.");
      setTimeout(() => setMessage(""), 3000);
    } catch (err) {
      setMessage("Gagal menyimpan konfigurasi.");
    } finally {
      setSaving(false);
    }
  };

  return <section className="admin-view">
    <div className="admin-view-header">
      <div>
        <p className="eyebrow">Kontak Support</p>
        <h2>Pengaturan Kontak</h2>
        <p className="muted">Informasi kontak dukungan pelanggan yang akan tampil di footer dan halaman kontak.</p>
      </div>
    </div>

    <section className="card settings-card">
      <div className="settings-card-title">
        <div><h3>Detail Kontak</h3><p>Isi salah satu atau semua kolom di bawah ini.</p></div>
        <span>Email • Phone • WhatsApp</span>
      </div>
      <div className="settings-grid three">
        <label>Email
          <input type="email" name="email" defaultValue={kontak.email || ""} onChange={handleChange} placeholder="contact@siap-siap.my.id" />
        </label>
        <label>No. Telepon
          <input type="text" name="phone" defaultValue={kontak.phone || ""} onChange={handleChange} placeholder="021-4374640" inputMode="tel" />
        </label>
        <label>WhatsApp
          <input type="text" name="wa" defaultValue={kontak.wa || ""} onChange={handleChange} placeholder="6285865236361" inputMode="tel" />
        </label>
      </div>
      <small className="form-helper">Data ini akan tampil di footer halaman dan halaman kontak.</small>
    </section>

    {message && <p className="finance-success">{message}</p>}
  </section>;
}
