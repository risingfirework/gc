"use client";

import { FormEvent, useState } from "react";

export default function IdentitasPanel() {
  const [namaPlatform, setNamaPlatform] = useState("");
  const [tagline, setTagline] = useState("");
  const [logoPreview, setLogoPreview] = useState<string | null>(null);

  const handleChange = (e: FormEvent) => {
    const target = e.target as HTMLInputElement;
    if (target.name === "nama") setNamaPlatform(target.value);
    if (target.name === "tagline") setTagline(target.value);
    if (target.name === "logo") {
      const file = target.files?.[0];
      if (file) {
        const reader = new FileReader();
        reader.onload = (e) => setLogoPreview(e.target as string | null);
        reader.readAsDataURL(file);
      }
    }
  };

  return <section className="admin-view">
    <div className="admin-view-header">
      <div>
        <p className="eyebrow">Identitas Platform</p>
        <h2>Pengaturan Identitas SIAP TKA</h2>
        <p className="muted">Ubah nama platform, tagline, dan logo di seluruh aplikasi.</p>
      </div>
    </div>

    <section className="card settings-card">
      <div className="settings-card-title">
        <div>
          <h3>Data Identitas</h3>
        </div>
        <span>Platform</span>
      </div>
      <div className="settings-grid two">
        <label>Nama Platform
          <input type="text" name="nama" defaultValue={namaPlatform} onChange={handleChange} placeholder="SIAP TKA" required />
        </label>
        <label>Tagline
          <input type="text" name="tagline" defaultValue={tagline} onChange={handleChange} placeholder="Belajar terarah, hasil maksimal" />
        </label>
      </div>
      <small className="form-helper">Nama dan tagline akan muncul di login, dashboard, dan seluruh halaman publik.</small>
    </section>

    {logoPreview && <section className="card settings-card">
      <div className="settings-card-title">
        <div><h3>Logo</h3><p>Unggah file gambar (PNG, max 2MB)</p></div>
        <span>Gambar</span>
      </div>
      <div className="settings-grid">
        <label>
          <input type="file" name="logo" onChange={handleChange} accept="image/*" />
        </label>
        <div className="preview-area">
          {logoPreview && <img src={logoPreview} alt="Preview logo" className="preview-img" />}
        </div>
      </div>
    </section>}
  </section>;
}
