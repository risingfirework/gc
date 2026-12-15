"use client";

import { ChangeEvent, useEffect, useState } from "react";
import { api, ImportValidation, School, StudentImportRecord, TeacherImportRecord, tokenStore, User } from "@/services/api";
import { useRouter } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";

type ImportKind = "teachers" | "students";

export default function ImportSchoolDataPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [schoolLevel, setSchoolLevel] = useState<User["school_level"]>("SD");
  const [kind, setKind] = useState<ImportKind>("teachers");
  const [records, setRecords] = useState<TeacherImportRecord[] | StudentImportRecord[]>([]);
  const [validation, setValidation] = useState<ImportValidation | null>(null);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const selectedSchool = schools.find((school) => school.id === schoolID);

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    api.schools().then((items) => {
      setSchools(items);
      if (items[0]) setSchoolID(items[0].id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat."));
  }, [router]);

  async function validateFile(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file) return;
    setBusy(true);
    setError("");
    setMessage("");
    setRecords([]);
    setValidation(null);
    try {
      const result = kind === "teachers" ? await api.validateTeacherWorkbook(schoolID, file) : await api.validateStudentWorkbook(schoolID, file);
      setRecords(result.records);
      setValidation(result.validation);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "File gagal divalidasi.");
    } finally {
      setBusy(false);
      event.target.value = "";
    }
  }

  async function commit() {
    if (!schoolID || !validation || validation.rejected > 0 || records.length === 0) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const result = kind === "teachers"
        ? await api.commitTeacherImport(schoolID, schoolLevel, records as TeacherImportRecord[], validation)
        : await api.commitStudentImport(schoolID, schoolLevel, records as StudentImportRecord[], validation);
      setMessage(`${result.imported} data berhasil disimpan ke database.`);
      setRecords([]);
      setValidation(null);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Impor gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div><p className="eyebrow">OPERATOR SEKOLAH</p><h1>Impor data sekolah</h1><p className="muted">Validasi file Excel terlebih dahulu. Data hanya disimpan setelah operator mengonfirmasi.</p></div>
          <button className="button secondary" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card">{message}</div>}
        <section className="card">
          <label htmlFor="school">Sekolah</label>
          <select id="school" value={schoolID} onChange={(event) => setSchoolID(event.target.value)}>{schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}</select>
          <label htmlFor="level">Jenjang</label>
          <select id="level" value={schoolLevel} onChange={(event) => setSchoolLevel(event.target.value as User["school_level"])}>
            {(["SD", "SMP", "SMA", "SMK"] as const).map((level) => <option value={level} key={level}>{level}</option>)}
          </select>
          <label htmlFor="kind">Jenis data</label>
          <select id="kind" value={kind} onChange={(event) => { setKind(event.target.value as ImportKind); setRecords([]); setValidation(null); }}>
            <option value="teachers">Guru</option>
            <option value="students">Siswa</option>
          </select>
          <label htmlFor="file">File Excel (.xlsx)</label>
          <input id="file" type="file" accept=".xlsx" onChange={validateFile} disabled={busy || !schoolID} />
        </section>
        <SchoolIdentity school={selectedSchool} />
        {validation && <section className="card">
          <h2>Hasil validasi</h2>
          <p>{validation.total} baris · {validation.valid} valid · {validation.warnings} warning · {validation.rejected} ditolak</p>
          {validation.issues.length > 0 && <ul>{validation.issues.slice(0, 20).map((issue, index) => <li key={`${issue.row}-${issue.field}-${index}`}>Baris {issue.row}, {issue.field}: {issue.message} ({issue.level})</li>)}</ul>}
          <button className="button" onClick={commit} disabled={busy || validation.rejected > 0 || records.length === 0}>{busy ? "Menyimpan..." : "Simpan data valid"}</button>
        </section>}
      </div>
    </main>
  );
}
