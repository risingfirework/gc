"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, SchoolAcademicYear, SchoolAcademicYearInput, tokenStore } from "@/services/api";

const emptyDraft: SchoolAcademicYearInput = {
  name: "",
  starts_on: "",
  ends_on: "",
  is_current: false,
};

export default function SchoolAcademicYearsPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [years, setYears] = useState<SchoolAcademicYear[]>([]);
  const [draft, setDraft] = useState<SchoolAcademicYearInput>(emptyDraft);
  const [loadingSchools, setLoadingSchools] = useState(true);
  const [loadingYears, setLoadingYears] = useState(false);
  const [saving, setSaving] = useState(false);
  const [busyYearID, setBusyYearID] = useState("");
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const selectSchool = useCallback((id: string) => {
    setSchoolID(id);
    setYears([]);
    setLoadingYears(Boolean(id));
    setError("");
    setMessage("");
  }, []);

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const requestedSchoolID = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((items) => {
      setSchools(items);
      const selected = items.find((item) => item.id === requestedSchoolID) ?? items[0];
      if (selected) selectSchool(selected.id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoadingSchools(false));
  }, [router, selectSchool]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.schoolAcademicYears(schoolID).then((items) => {
      if (active) setYears(items);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Tahun ajaran gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingYears(false);
    });
    return () => { active = false; };
  }, [schoolID]);

  async function createYear(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schoolID || saving) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const created = await api.createSchoolAcademicYear(schoolID, draft);
      setYears((current) => [created, ...current.map((year) => ({ ...year, is_current: created.is_current ? false : year.is_current }))].sort((a, b) => b.starts_on.localeCompare(a.starts_on)));
      setDraft(emptyDraft);
      setMessage("Tahun ajaran berhasil ditambahkan.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Tahun ajaran gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  async function setCurrent(year: SchoolAcademicYear) {
    if (!schoolID || busyYearID) return;
    setBusyYearID(year.id);
    setError("");
    setMessage("");
    try {
      await api.setCurrentSchoolAcademicYear(schoolID, year.id);
      setYears((current) => current.map((item) => ({ ...item, is_current: item.id === year.id })));
      setMessage(`${year.name} ditetapkan sebagai tahun ajaran aktif.`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Tahun ajaran aktif gagal diubah.");
    } finally {
      setBusyYearID("");
    }
  }

  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Tahun ajaran</h1>
            <p className="muted">Kelola tahun ajaran sekolah dan pilih satu tahun ajaran yang sedang aktif.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card" role="status">{message}</div>}
        {loadingSchools ? <section className="card">Memuat daftar sekolah...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi anggota sekolah.</p></section>
        ) : (
          <>
            <section className="card">
              <label htmlFor="school">Sekolah</label>
              <select id="school" value={schoolID} disabled={saving || Boolean(busyYearID)} onChange={(event) => selectSchool(event.target.value)}>
                {schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}
              </select>
              {selectedSchool && <p className="muted">{selectedSchool.name}</p>}
            </section>
            <form className="card" style={{ marginTop: 16 }} onSubmit={createYear}>
              <h2>Tambah tahun ajaran</h2>
              <p className="muted">Hanya operator sekolah yang dapat menambah atau mengaktifkan tahun ajaran.</p>
              <label htmlFor="year-name">Nama tahun ajaran</label>
              <input id="year-name" maxLength={32} placeholder="Contoh: 2026/2027" required value={draft.name} onChange={(event) => setDraft((current) => ({ ...current, name: event.target.value }))} />
              <div className="form-grid">
                <div>
                  <label htmlFor="year-start">Tanggal mulai</label>
                  <input id="year-start" type="date" required value={draft.starts_on} onChange={(event) => setDraft((current) => ({ ...current, starts_on: event.target.value }))} />
                </div>
                <div>
                  <label htmlFor="year-end">Tanggal berakhir</label>
                  <input id="year-end" type="date" min={draft.starts_on || undefined} required value={draft.ends_on} onChange={(event) => setDraft((current) => ({ ...current, ends_on: event.target.value }))} />
                </div>
              </div>
              <label style={{ display: "flex", alignItems: "center", gap: 8, margin: "16px 0" }}>
                <input type="checkbox" checked={draft.is_current} onChange={(event) => setDraft((current) => ({ ...current, is_current: event.target.checked }))} />
                Jadikan tahun ajaran aktif
              </label>
              <button className="button" type="submit" disabled={saving || loadingYears || !schoolID}>{saving ? "Menyimpan..." : "Tambah tahun ajaran"}</button>
            </form>
            <section className="card" style={{ marginTop: 16 }}>
              <h2>Daftar tahun ajaran</h2>
              {loadingYears ? <p className="muted">Memuat tahun ajaran...</p> : years.length === 0 ? (
                <p className="muted">Belum ada tahun ajaran untuk sekolah ini.</p>
              ) : (
                <div className="ranking-table-wrap">
                  <table className="ranking-table">
                    <thead><tr><th>Nama</th><th>Periode</th><th>Status</th><th>Aksi</th></tr></thead>
                    <tbody>
                      {years.map((year) => (
                        <tr key={year.id}>
                          <td>{year.name}</td>
                          <td>{new Date(`${year.starts_on}T00:00:00`).toLocaleDateString("id-ID")} - {new Date(`${year.ends_on}T00:00:00`).toLocaleDateString("id-ID")}</td>
                          <td>{year.is_current ? "Aktif" : "Tidak aktif"}</td>
                          <td>{year.is_current ? "—" : <button className="button secondary" type="button" disabled={Boolean(busyYearID)} onClick={() => setCurrent(year)}>{busyYearID === year.id ? "Menyimpan..." : "Jadikan aktif"}</button>}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          </>
        )}
      </div>
    </main>
  );
}
