"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { api } from "@/services/api";

export default function VerifyEmailPage() {
  return <Suspense fallback={<main className="auth"><div className="card reset-card">Memuat...</div></main>}><VerifyEmailContent /></Suspense>;
}

type State = "loading" | "success" | "error" | "missing";

function VerifyEmailContent() {
  const token = useSearchParams().get("token") ?? "";
  const [state, setState] = useState<State>(token ? "loading" : "missing");
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!token) return;
    let active = true;
    api.verifyEmail(token)
      .then((result) => { if (active) { setMessage(result.message); setState("success"); } })
      .catch((reason) => {
        if (!active) return;
        setMessage(reason instanceof Error ? reason.message : "Verifikasi email gagal diproses.");
        setState("error");
      });
    return () => { active = false; };
  }, [token]);

  return <main className="auth reset-auth"><div className="card reset-card">
    <Link className="reset-back" href="/login">← Kembali ke login</Link>
    <div className="reset-icon" aria-hidden="true">{state === "success" ? "✓" : state === "loading" ? "…" : "!"}</div>
    <p className="eyebrow">Keamanan akun</p>
    <h1>Verifikasi email</h1>
    {state === "loading" && <p className="lead">Sedang memverifikasi alamat email Anda. Mohon tunggu sebentar.</p>}
    {state === "missing" && <><p className="lead">Tautan verifikasi tidak lengkap.</p><p className="error">Buka tautan verifikasi dari email yang kami kirim, atau minta kirim ulang dari dashboard setelah masuk.</p></>}
    {state === "success" && <div className="reset-success"><strong>Email terverifikasi</strong><p>{message || "Alamat email Anda berhasil diverifikasi."}</p><Link className="button full" href="/dashboard">Lanjut ke dashboard</Link></div>}
    {state === "error" && <><p className="error">{message}</p><p className="reset-help">Tautan mungkin sudah kedaluwarsa atau pernah dipakai. Masuk ke akun Anda lalu gunakan tombol kirim ulang verifikasi pada banner dashboard.</p><Link className="button full" href="/login">Masuk ke akun</Link></>}
  </div></main>;
}
