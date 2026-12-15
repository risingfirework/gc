"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Image from "next/image";
import MediaField from "@/components/MediaField";
import { api, School, SchoolBrandingInput, tokenStore } from "@/services/api";

const defaultPrimaryColor = "#00a894";

export default function SchoolBrandingPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [branding, setBranding] = useState<SchoolBrandingInput>({
    name: "",
    logo_url: "",
    primary_color: defaultPrimaryColor,
  });
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const requestedSchoolID = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((items) => {
      setSchools(items);
      const selected = items.find((item) => item.id === requestedSchoolID) ?? items[0];
      if (selected) {
        setSchoolID(selected.id);
        setBranding({
          name: selected.name,
          logo_url: selected.logo_url,
          primary_color: selected.primary_color,
        });
      }
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  function selectSchool(id: string) {
    const selected = schools.find((item) => item.id === id);
    setSchoolID(id);
    setMessage("");
    setError("");
    if (selected) {
      setBranding({
        name: selected.name,
        logo_url: selected.logo_url,
        primary_color: selected.primary_color,
      });
    }
  }

  async function saveBranding(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schoolID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const updated = await api.updateSchoolBranding(schoolID, branding);
      setSchools((current) => current.map((school) => school.id === updated.id ? updated : school));
      setBranding({
        name: updated.name,
        logo_url: updated.logo_url,
        primary_color: updated.primary_color,
      });
      setMessage("Identitas sekolah berhasil diperbarui.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Identitas sekolah gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Identitas sekolah</h1>
            <p className="muted">Atur nama, logo, dan warna utama yang ditampilkan pada halaman sekolah.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card" role="status">{message}</div>}
        {loading ? <div className="card">Memuat sekolah...</div> : schools.length === 0 ? (
          <div className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi anggota sekolah.</p></div>
        ) : (
          <>
            <section className="card">
              <label htmlFor="school">Sekolah</label>
              <select id="school" value={schoolID} onChange={(event) => selectSchool(event.target.value)}>
                {schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}
              </select>
            </section>
            <section className="card" style={{ marginTop: 16, borderLeft: `4px solid ${branding.primary_color}` }}>
              <p className="eyebrow" style={{ color: branding.primary_color }}>PRATINJAU IDENTITAS</p>
              <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
                {branding.logo_url && <Image src={branding.logo_url} alt="" width={64} height={64} unoptimized style={{ objectFit: "contain" }} />}
                <h2 style={{ margin: 0, color: branding.primary_color }}>{branding.name || selectedSchool?.name}</h2>
              </div>
            </section>
            <form className="card" style={{ marginTop: 16 }} onSubmit={saveBranding}>
              <label htmlFor="school-name">Nama sekolah</label>
              <input id="school-name" maxLength={200} required value={branding.name} onChange={(event) => setBranding((current) => ({ ...current, name: event.target.value }))} />
              <MediaField
                label="Logo sekolah"
                kind="image"
                value={branding.logo_url}
                onChange={(logo_url) => setBranding((current) => ({ ...current, logo_url }))}
                compact
              />
              <label htmlFor="primary-color">Warna utama</label>
              <input id="primary-color" type="color" value={branding.primary_color} onChange={(event) => setBranding((current) => ({ ...current, primary_color: event.target.value }))} />
              <p className="muted">Logo diunggah ke media aplikasi. Perubahan dapat dikelola oleh operator sekolah.</p>
              <button className="button" type="submit" disabled={busy || !schoolID}>{busy ? "Menyimpan..." : "Simpan identitas"}</button>
            </form>
          </>
        )}
      </div>
    </main>
  );
}
