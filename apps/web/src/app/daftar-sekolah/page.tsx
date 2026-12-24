"use client";

import Link from "next/link";
import { FormEvent, useState } from "react";
import { api, User } from "@/services/api";

const levels: User["school_level"][] = ["SD", "SMP", "SMA"];

export default function SchoolRegistrationPage() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true); setError("");
    const fields = new FormData(event.currentTarget);
    const password = String(fields.get("password") ?? "");
    const confirm = String(fields.get("confirm") ?? "");
    if (password !== confirm) {
      setError("Konfirmasi kata sandi tidak sama.");
      setLoading(false);
      return;
    }
    try {
      await api.registerSchool({
        school_name: String(fields.get("school_name") ?? ""),
        npsn: String(fields.get("npsn") ?? ""),
        address: String(fields.get("address") ?? ""),
        phone: String(fields.get("phone") ?? ""),
        school_email: String(fields.get("school_email") ?? ""),
        contact_name: String(fields.get("contact_name") ?? ""),
        email: String(fields.get("email") ?? ""),
        password,
        school_level: String(fields.get("school_level") ?? "SMA") as User["school_level"],
      });
      setDone(true);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Pendaftaran gagal diproses.");
    } finally {
      setLoading(false);
    }
  }

  return <main className="auth reset-auth"><form className="card reset-card" onSubmit={submit}>
    <Link className="reset-back" href="/login">← Kembali ke login</Link>
    <p className="eyebrow">Untuk sekolah</p>
    <h1>Daftar sekolah</h1>
    <p className="lead">Buat akun portal sekolah Anda. Setelah didaftarkan, tim kami akan meninjau dan menyetujui sekolah Anda sebelum semua fitur dapat digunakan.</p>
    {error && <p className="error" role="alert">{error}</p>}
    {done ? <div className="reset-success">
      <strong>Pendaftaran diterima</strong>
      <p>Akun pengelola sekolah Anda sudah dibuat dan sedang <strong>menunggu persetujuan</strong> kami. Anda dapat login sekarang, namun menu sekolah akan terbuka setelah sekolah diaktifkan. Ada pertanyaan? Hubungi kami lewat halaman bantuan.</p>
      <Link className="button full" href="/login">Ke halaman login</Link>
    </div> : <>
      <h2>Identitas sekolah</h2>
      <label htmlFor="reg-school">Nama sekolah *</label>
      <input id="reg-school" name="school_name" placeholder="SMAN 1 Bandung" maxLength={200} autoFocus required />
      <label htmlFor="reg-npsn">NPSN (opsional)</label>
      <input id="reg-npsn" name="npsn" placeholder="contoh: 20200001" inputMode="numeric" pattern="[0-9]{6,10}" title="6-10 digit angka" />
      <label htmlFor="reg-level">Jenjang *</label>
      <select id="reg-level" name="school_level" defaultValue="SMA" required>
        {levels.map((level) => <option key={level} value={level}>{level}</option>)}
      </select>
      <label htmlFor="reg-address">Alamat (opsional)</label>
      <textarea id="reg-address" name="address" rows={2} placeholder="Jl. ..." />
      <label htmlFor="reg-phone">Telepon sekolah (opsional)</label>
      <input id="reg-phone" name="phone" placeholder="022-..." maxLength={30} />
      <label htmlFor="reg-school-email">Email sekolah (opsional)</label>
      <input id="reg-school-email" name="school_email" type="email" placeholder="ptu@sekolah.sch.id" />

      <h2>Akun pengelola</h2>
      <p className="muted">Email ini menjadi akun operator (admin) portal sekolah Anda.</p>
      <label htmlFor="reg-contact">Nama pengelola *</label>
      <input id="reg-contact" name="contact_name" placeholder="Nama lengkap" maxLength={120} required />
      <label htmlFor="reg-email">Email pengelola *</label>
      <input id="reg-email" name="email" type="email" placeholder="nama@sekolah.sch.id" autoComplete="email" required />
      <label htmlFor="reg-password">Kata sandi * (min. 12 karakter)</label>
      <input id="reg-password" name="password" type="password" autoComplete="new-password" minLength={12} required />
      <label htmlFor="reg-confirm">Ulangi kata sandi *</label>
      <input id="reg-confirm" name="confirm" type="password" autoComplete="new-password" minLength={12} required />

      <button className="button full" disabled={loading}>{loading?"Mengirim...":"Daftarkan sekolah"}</button>
      <p className="reset-help">Dengan mendaftar Anda menyetujui Syarat Penggunaan dan Kebijakan Privasi. Peninjauan biasanya selesai dalam 1×24 jam kerja.</p>
    </>}
  </form></main>;
}
