"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import SchoolIdentity from "@/components/SchoolIdentity";
import { api, School, SchoolOnboarding, SiteSettings, tokenStore } from "@/services/api";

const stepLinks: Record<string, { href: string; label: string } | null> = {
  academic_year: { href: "/sekolah/tahun-ajaran", label: "Buat tahun ajaran" },
  class: { href: "/sekolah/kelas", label: "Buat kelas/rombel" },
  subject: { href: "/sekolah/mata-pelajaran", label: "Tambah mata pelajaran" },
  teacher: { href: "/sekolah/impor", label: "Impor guru" },
  student: { href: "/sekolah/impor", label: "Impor siswa" },
  placement: { href: "/sekolah/kelas", label: "Tugaskan siswa ke kelas" },
};

export default function SchoolGuidePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [onboarding, setOnboarding] = useState<{ schoolID: string; data: SchoolOnboarding } | null>(null);
  const [settings, setSettings] = useState<SiteSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    api.siteSettings().then(setSettings).catch(() => undefined);
    let active = true;
    api.schools().then((items) => {
      if (!active) return;
      const available = items.filter((item) => item.membership_roles?.some((value) => value === "operator" || value === "principal"));
      setSchools(available);
      const requested = new URLSearchParams(window.location.search).get("school_id");
      const selected = available.find((item) => item.id === requested)?.id ?? available[0]?.id ?? "";
      setSchoolID(selected);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat.");
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.schoolOnboarding(schoolID).then((value) => {
      if (active) setOnboarding({ schoolID, data: value });
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Status onboarding gagal dimuat.");
    });
    return () => { active = false; };
  }, [schoolID]);

  const school = schools.find((item) => item.id === schoolID);
  const current = onboarding && onboarding.schoolID === schoolID ? onboarding.data : null;
  const progress = current && current.total > 0 ? Math.round((current.completed / current.total) * 100) : 0;

  return <main><div className="container">
    <div className="page-heading">
      <div><p className="eyebrow">SEKOLAH</p><h1>Panduan mulai</h1>
        <p className="muted">Langkah persiapan sekolah sebelum menyelenggarakan tryout. Progres dihitung otomatis dari data sekolah.</p></div>
      <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
    </div>
    {error && <div className="card error-state" role="alert">{error}</div>}
    {loading ? <section className="card">Memuat...</section> : schools.length === 0 ?
      <section className="card">Akun ini belum menjadi operator atau kepala sekolah.</section> : <>
      <section className="card">
        <label htmlFor="school">Sekolah</label>
        <select id="school" value={schoolID} onChange={(event) => setSchoolID(event.target.value)}>
          {schools.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
        </select>
      </section>
      <SchoolIdentity school={school} />
      <section className="card">
        <h2>Daftar periksa</h2>
        {!current ? <p>Memuat progres...</p> : <>
          <p className="muted">{current.completed} dari {current.total} langkah selesai ({progress}%).</p>
          <ul style={{ listStyle: "none", padding: 0, margin: "12px 0" }}>
            {current.steps.map((step) => {
              const link = stepLinks[step.key];
              return <li key={step.key} style={{ display: "flex", justifyContent: "space-between", gap: 12, padding: "10px 0", borderBottom: "1px solid var(--border, #e3e8ef)" }}>
                <span>{step.done ? "✅" : "⬜"} {step.label}{step.count > 0 ? ` (${step.count})` : ""}</span>
                {!step.done && link && <Link className="table-action" href={`${link.href}?school_id=${encodeURIComponent(schoolID)}`}>{link.label}</Link>}
              </li>;
            })}
          </ul>
        </>}
      </section>
      <section className="card">
        <h2>Bantuan</h2>
        <p className="muted">Hubungi tim platform bila butuh bantuan impor data atau pengaturan langganan.</p>
        {settings?.support_email && <p>Email: <a href={`mailto:${settings.support_email}`}>{settings.support_email}</a></p>}
        {settings?.support_phone && <p>Telepon: {settings.support_phone}</p>}
        {settings?.whatsapp && <p>WhatsApp: {settings.whatsapp}</p>}
      </section>
      </>}
  </div></main>;
}
