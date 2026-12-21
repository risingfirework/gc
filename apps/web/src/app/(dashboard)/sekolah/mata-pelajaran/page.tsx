"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, SchoolSubject, SchoolSubjectInput, tokenStore } from "@/services/api";

const emptyDraft: SchoolSubjectInput = { code: "", name: "" };

export default function SchoolSubjectsPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [subjects, setSubjects] = useState<SchoolSubject[]>([]);
  const [draft, setDraft] = useState<SchoolSubjectInput>(emptyDraft);
  const [loadingSchools, setLoadingSchools] = useState(true);
  const [loadingSubjects, setLoadingSubjects] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const selectSchool = useCallback((id: string) => {
    setSchoolID(id);
    setSubjects([]);
    setLoadingSubjects(Boolean(id));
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
    api.schoolSubjects(schoolID).then((items) => {
      if (active) setSubjects(items);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Mata pelajaran gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingSubjects(false);
    });
    return () => { active = false; };
  }, [schoolID]);

  async function createSubject(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schoolID || saving) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const created = await api.createSchoolSubject(schoolID, draft);
      setSubjects((current) => [...current, created].sort((a, b) => a.name.localeCompare(b.name) || a.code.localeCompare(b.code)));
      setDraft(emptyDraft);
      setMessage(`Mata pelajaran ${created.name} berhasil ditambahkan.`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Mata pelajaran gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Mata pelajaran</h1>
            <p className="muted">Kelola katalog mata pelajaran yang dapat digunakan sekolah pada e-Rapor.</p>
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
              <select id="school" value={schoolID} disabled={saving} onChange={(event) => selectSchool(event.target.value)}>
                {schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}
              </select>
              {selectedSchool && <p className="muted">{selectedSchool.name}</p>}
            </section>
            <form className="card" style={{ marginTop: 16 }} onSubmit={createSubject}>
              <h2>Tambah mata pelajaran</h2>
              <p className="muted">Hanya operator sekolah yang dapat menambahkan mata pelajaran.</p>
              <label htmlFor="subject-code">Kode</label>
              <input id="subject-code" maxLength={32} placeholder="Contoh: MAT" required value={draft.code} onChange={(event) => setDraft((current) => ({ ...current, code: event.target.value.toUpperCase() }))} />
              <label htmlFor="subject-name">Nama mata pelajaran</label>
              <input id="subject-name" maxLength={120} placeholder="Contoh: Matematika" required value={draft.name} onChange={(event) => setDraft((current) => ({ ...current, name: event.target.value }))} />
              <button className="button" type="submit" disabled={saving || loadingSubjects || !schoolID}>{saving ? "Menyimpan..." : "Tambah mata pelajaran"}</button>
            </form>
            <section className="card" style={{ marginTop: 16 }}>
              <h2>Katalog mata pelajaran</h2>
              {loadingSubjects ? <p className="muted">Memuat mata pelajaran...</p> : subjects.length === 0 ? (
                <p className="muted">Belum ada mata pelajaran untuk sekolah ini.</p>
              ) : (
                <div className="ranking-table-wrap">
                  <table className="ranking-table">
                    <thead><tr><th>Kode</th><th>Nama</th><th>Status</th></tr></thead>
                    <tbody>
                      {subjects.map((subject) => (
                        <tr key={subject.id}>
                          <td>{subject.code}</td>
                          <td>{subject.name}</td>
                          <td>{subject.is_active ? "Aktif" : "Nonaktif"}</td>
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
