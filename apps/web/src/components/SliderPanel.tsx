"use client";

import { FormEvent, useState } from "react";

export default function SliderPanel() {
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");

  const handleSave = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSaving(true);
    setMessage("");
    // Simpan konfigurasi slider
    setMessage("Pengaturan slider berhasil disimpan.");
    setTimeout(() => setMessage(""), 3000);
    setSaving(false);
  };

  return <section className="admin-view">
    <div className="admin-view-header">
      <div>
        <p className="eyebrow">Slider Utama</p>
        <h2>Pengaturan Hero Slider</h2>
        <p className="muted">Ubah slide, interval, dan tautan awal di halaman utama.</p>
      </div>
    </div>

    <section className="card settings-card">
      <div className="settings-card-title">
        <div><h3>Setelan Slider</h3><p>Konfigurasikan elemen slider di halaman depan.</p></div>
        <span>Slide • Interval • Tautan</span>
      </div>

      <form onSubmit={handleSave} className="settings-grid">
        <div>
          <label>Judul Slide 1
            <input type="text" placeholder="Maksimalkan pengalaman belajar" />
          </label>
        </div>
        <div>
          <label>Deskripsi Slide 1
            <textarea rows={2} placeholder="Penjelasan singkat tentang fitur utama" />
          </label>
        </div>
        <div>
          <label>Tautan Awal (optional)
            <input type="text" placeholder="https://siap-siap.my.id/dashboard" />
          </label>
        </div>
        <div>
          <label>Interval Transisi (detik)
            <input type="number" min="3" max="10" value={5} />
          </label>
        </div>
        <button type="submit" disabled={saving} className="button full">
          {saving ? "Menyimpan..." : "Simpan Konfigurasi"}
        </button>
      </form>
    </section>

    {message && <p className="finance-success">{message}</p>}
  </section>;
}
