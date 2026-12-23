"use client";

import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Image from "next/image";
import MediaField from "@/components/MediaField";
import { api, School, SchoolBrandingInput, SchoolDomain, tokenStore } from "@/services/api";

const defaultPrimaryColor = "#00a894";

function toBranding(school: School): SchoolBrandingInput {
  return { name: school.name, slug: school.slug ?? "", logo_url: school.logo_url, primary_color: school.primary_color || defaultPrimaryColor };
}

export default function SchoolBrandingPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [branding, setBranding] = useState<SchoolBrandingInput>({ name: "", slug: "", logo_url: "", primary_color: defaultPrimaryColor });
  const [domains, setDomains] = useState<SchoolDomain[]>([]);
  const [newDomain, setNewDomain] = useState("");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  function loadDomains(id: string) {
    if (!id) { setDomains([]); return; }
    api.schoolDomains(id).then(setDomains).catch(() => setDomains([]));
  }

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
        setBranding(toBranding(selected));
        loadDomains(selected.id);
      }
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  function selectSchool(id: string) {
    const selected = schools.find((item) => item.id === id);
    setSchoolID(id);
    setMessage("");
    setError("");
    setNewDomain("");
    if (selected) {
      setBranding(toBranding(selected));
    }
    loadDomains(id);
  }

  async function saveQuestionBankMode(tenantOnly: boolean) {
    if (!schoolID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await api.setSchoolQuestionBankMode(schoolID, tenantOnly);
      setSchools((current) => current.map((item) => item.id === schoolID ? { ...item, question_bank_tenant_only: tenantOnly } : item));
      setMessage(tenantOnly ? "Bank soal kini hanya tampil di internal sekolah." : "Bank soal kembali tampil di katalog platform.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Mode bank soal gagal disimpan.");
    } finally {
      setBusy(false);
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
      setBranding(toBranding(updated));
      setMessage("Identitas sekolah berhasil diperbarui.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Identitas sekolah gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  async function addDomain(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schoolID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const created = await api.addSchoolDomain(schoolID, newDomain.trim());
      setDomains((current) => [...current, created].sort((a, b) => a.domain.localeCompare(b.domain)));
      setNewDomain("");
      setMessage("Domain ditambahkan. Arahkan DNS domain tersebut ke server platform sebelum digunakan.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Domain gagal ditambahkan.");
    } finally {
      setBusy(false);
    }
  }

  async function removeDomainItem(domainID: string) {
    if (!schoolID || busy) return;
    if (!window.confirm("Hapus domain ini? Portal login dengan domain tersebut akan berhenti bekerja.")) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await api.removeSchoolDomain(schoolID, domainID);
      setDomains((current) => current.filter((item) => item.id !== domainID));
      setMessage("Domain dihapus.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Domain gagal dihapus.");
    } finally {
      setBusy(false);
    }
  }

  const selectedSchool = schools.find((school) => school.id === schoolID);
  const canEdit = selectedSchool?.membership_roles?.includes("operator") === true;
  const slugPreview = branding.slug || selectedSchool?.slug;

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Identitas sekolah</h1>
            <p className="muted">Atur nama, slug, logo, dan warna utama. Portal login dapat diakses melalui slug atau domain sendiri.</p>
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
              {slugPreview && <p className="muted">Portal login sekolah ini: /login?school={slugPreview}</p>}
            </section>
            <form className="card" style={{ marginTop: 16 }} onSubmit={saveBranding}>
              <label htmlFor="school-name">Nama sekolah</label>
              <input id="school-name" maxLength={200} required value={branding.name} disabled={!canEdit} onChange={(event) => setBranding((current) => ({ ...current, name: event.target.value }))} />
              <label htmlFor="school-slug">Slug portal (huruf kecil, 2-63 karakter, opsional)</label>
              <input id="school-slug" maxLength={63} pattern="[a-z0-9][a-z0-9-]*[a-z0-9]" placeholder="contoh: sd-nusantara" value={branding.slug} disabled={!canEdit} onChange={(event) => setBranding((current) => ({ ...current, slug: event.target.value }))} />
              <p className="muted">Slug dipakai untuk tautan portal login bermerek dan subdomain platform.</p>
              <MediaField
                label="Logo sekolah"
                kind="image"
                value={branding.logo_url}
                onChange={(logo_url) => setBranding((current) => ({ ...current, logo_url }))}
                compact
              />
              <label htmlFor="primary-color">Warna utama</label>
              <input id="primary-color" type="color" value={branding.primary_color} disabled={selectedSchool?.branding_locked} onChange={(event) => setBranding((current) => ({ ...current, primary_color: event.target.value }))} />
              {selectedSchool?.branding_locked ? <p className="muted">Logo dan warna utama dikunci oleh platform. Nama dan slug tetap dapat diubah.</p> : <p className="muted">Logo diunggah ke media aplikasi. Perubahan dapat dikelola oleh operator sekolah.</p>}
              <button className="button" type="submit" disabled={busy || !schoolID}>{busy ? "Menyimpan..." : "Simpan identitas"}</button>
            </form>
            {canEdit && <section className="card" style={{ marginTop: 16 }}>
              <h2>Visibilitas bank soal</h2>
              <p className="muted">Saat diaktifkan, bank soal guru sekolah ini hanya tampil untuk anggota sekolah dan tidak masuk katalog platform.</p>
              <label style={{ display: "flex", gap: 8, alignItems: "center" }}>
                <input type="checkbox" checked={selectedSchool?.question_bank_tenant_only ?? false} disabled={busy}
                  onChange={(event) => void saveQuestionBankMode(event.target.checked)} />
                Bank soal hanya untuk internal sekolah
              </label>
            </section>}
            {canEdit && <section className="card" style={{ marginTop: 16 }}>
              <h2>Domain sendiri</h2>
              <p className="muted">Tambahkan domain khusus (misalnya belajar.sekolahmu.sch.id), lalu arahkan DNS domain tersebut ke server platform. Satu domain hanya dapat dipakai satu sekolah.</p>
              <form onSubmit={addDomain} style={{ display: "flex", gap: 8, alignItems: "flex-end", flexWrap: "wrap" }}>
                <label style={{ flex: 1, minWidth: 220 }}>Domain baru
                  <input type="text" maxLength={253} placeholder="belajar.sekolahmu.sch.id" value={newDomain} disabled={busy} onChange={(event) => setNewDomain(event.target.value)} />
                </label>
                <button className="button secondary" type="submit" disabled={busy || !newDomain.trim()}>Tambah</button>
              </form>
              {domains.length > 0 ? <div className="ranking-table-wrap" style={{ marginTop: 12 }}><table className="ranking-table">
                <thead><tr><th>Domain</th><th>Ditambahkan</th><th>Aksi</th></tr></thead>
                <tbody>{domains.map((item) => <tr key={item.id}>
                  <td>{item.domain}</td>
                  <td>{new Date(item.created_at).toLocaleDateString("id-ID")}</td>
                  <td><button className="table-action" type="button" disabled={busy} onClick={() => void removeDomainItem(item.id)}>Hapus</button></td>
                </tr>)}</tbody>
              </table></div> : <p className="muted">Belum ada domain khusus.</p>}
            </section>}
          </>
        )}
      </div>
    </main>
  );
}
