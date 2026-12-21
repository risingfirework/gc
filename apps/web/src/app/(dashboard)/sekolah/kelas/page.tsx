"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, SchoolAcademicYear, SchoolClass, SchoolClassInput, tokenStore } from "@/services/api";
import ClassAssignmentsPanel from "@/components/ClassAssignmentsPanel";

const emptyDraft = { name: "", grade_level: "" };

export default function SchoolClassesPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [years, setYears] = useState<SchoolAcademicYear[]>([]);
  const [yearID, setYearID] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [classID, setClassID] = useState("");
  const [draft, setDraft] = useState(emptyDraft);
  const [loadingSchools, setLoadingSchools] = useState(true);
  const [loadingYears, setLoadingYears] = useState(false);
  const [loadingClasses, setLoadingClasses] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const selectSchool = useCallback((id: string) => {
    setSchoolID(id);
    setYears([]);
    setYearID("");
    setClasses([]);
    setClassID("");
    setLoadingYears(Boolean(id));
    setLoadingClasses(false);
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
      if (!active) return;
      setYears(items);
      const selected = items.find((item) => item.is_current) ?? items[0];
      if (selected) {
        setYearID(selected.id);
        setLoadingClasses(true);
      }
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Tahun ajaran gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingYears(false);
    });
    return () => { active = false; };
  }, [schoolID]);

  useEffect(() => {
    if (!schoolID || !yearID) return;
    let active = true;
    api.schoolClasses(schoolID, yearID).then((items) => {
      if (active) setClasses(items);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Kelas/rombel gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingClasses(false);
    });
    return () => { active = false; };
  }, [schoolID, yearID]);

  async function createClass(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!schoolID || !yearID || saving) return;
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const input: SchoolClassInput = { ...draft, academic_year_id: yearID };
      const created = await api.createSchoolClass(schoolID, input);
      setClasses((current) => [...current, created].sort((a, b) => a.grade_level.localeCompare(b.grade_level) || a.name.localeCompare(b.name)));
      setDraft(emptyDraft);
      setMessage(`Kelas/rombel ${created.name} berhasil ditambahkan.`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Kelas/rombel gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  const selectedSchool = schools.find((school) => school.id === schoolID);
  const selectedYear = years.find((year) => year.id === yearID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Kelas dan rombel</h1>
            <p className="muted">Buat rombongan belajar untuk tahun ajaran sekolah yang dipilih.</p>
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
              <label htmlFor="academic-year">Tahun ajaran</label>
              <select id="academic-year" value={yearID} disabled={loadingYears || years.length === 0 || saving} onChange={(event) => { setClassID(""); setYearID(event.target.value); setClasses([]); setLoadingClasses(Boolean(event.target.value)); setError(""); setMessage(""); }}>
                {years.map((year) => <option value={year.id} key={year.id}>{year.name}{year.is_current ? " (Aktif)" : ""}</option>)}
              </select>
              {loadingYears ? <p className="muted">Memuat tahun ajaran...</p> : years.length === 0 ? (
                <p className="muted">Tambahkan tahun ajaran terlebih dahulu sebelum membuat kelas.</p>
              ) : selectedYear && <p className="muted">Kelas yang dibuat akan terikat ke tahun ajaran {selectedYear.name}.</p>}
            </section>
            <form className="card" style={{ marginTop: 16 }} onSubmit={createClass}>
              <h2>Tambah kelas/rombel</h2>
              <p className="muted">Hanya operator sekolah yang dapat membuat kelas/rombel.</p>
              <label htmlFor="class-name">Nama kelas/rombel</label>
              <input id="class-name" maxLength={80} placeholder="Contoh: X-A" required value={draft.name} onChange={(event) => setDraft((current) => ({ ...current, name: event.target.value }))} />
              <label htmlFor="class-grade">Jenjang / tingkat</label>
              <input id="class-grade" maxLength={16} placeholder="Contoh: SMA atau Kelas X" required value={draft.grade_level} onChange={(event) => setDraft((current) => ({ ...current, grade_level: event.target.value }))} />
              <button className="button" type="submit" disabled={saving || loadingYears || loadingClasses || !schoolID || !yearID}>{saving ? "Menyimpan..." : "Tambah kelas/rombel"}</button>
            </form>
            <section className="card" style={{ marginTop: 16 }}>
              <h2>Daftar kelas/rombel</h2>
              {loadingClasses ? <p className="muted">Memuat kelas/rombel...</p> : classes.length === 0 ? (
                <p className="muted">Belum ada kelas/rombel untuk tahun ajaran ini.</p>
              ) : (
                <div className="ranking-table-wrap">
                  <table className="ranking-table">
                    <thead><tr><th>Nama</th><th>Jenjang / tingkat</th><th>Tahun ajaran</th><th>Penugasan</th></tr></thead>
                    <tbody>
                      {classes.map((item) => (
                        <tr key={item.id}>
                          <td>{item.name}</td>
                          <td>{item.grade_level}</td>
                          <td>{selectedYear?.name ?? item.academic_year_id}</td>
                          <td><button className="button secondary" type="button" onClick={() => setClassID(item.id)}>Kelola anggota</button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
            {classID && <ClassAssignmentsPanel key={`${schoolID}-${classID}`} schoolID={schoolID} classID={classID} className={classes.find((item) => item.id === classID)?.name ?? ""} />}
          </>
        )}
      </div>
    </main>
  );
}
