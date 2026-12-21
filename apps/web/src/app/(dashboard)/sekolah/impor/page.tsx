"use client";

import { ChangeEvent, useEffect, useState } from "react";
import { api, ImportValidation, School, StudentImportRecord, TeacherImportRecord, tokenStore, User } from "@/services/api";
import { useRouter } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";
import { buildSchoolMemberExport } from "@/services/school-member-export";

type ImportKind = "teachers" | "students";

type ValidatedImport = {
  schoolID: string;
  schoolLevel: User["school_level"];
  validation: ImportValidation;
} & (
  | { kind: "teachers"; records: TeacherImportRecord[] }
  | { kind: "students"; records: StudentImportRecord[] }
);

export default function ImportSchoolDataPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [schoolLevel, setSchoolLevel] = useState<User["school_level"]>("SD");
  const [kind, setKind] = useState<ImportKind>("teachers");
  const [validated, setValidated] = useState<ValidatedImport | null>(null);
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
    setValidated(null);
    try {
      if (kind === "teachers") {
        const result = await api.validateTeacherWorkbook(schoolID, file);
        setValidated({ schoolID, schoolLevel, kind, records: result.records, validation: result.validation });
      } else {
        const result = await api.validateStudentWorkbook(schoolID, file);
        setValidated({ schoolID, schoolLevel, kind, records: result.records, validation: result.validation });
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "File gagal divalidasi.");
    } finally {
      setBusy(false);
      event.target.value = "";
    }
  }

  async function commit() {
    if (!validated || validated.schoolID !== schoolID || validated.schoolLevel !== schoolLevel ||
      validated.kind !== kind || validated.validation.rejected > 0 || validated.records.length === 0) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const result = validated.kind === "teachers"
        ? await api.commitTeacherImport(schoolID, schoolLevel, validated.records, validated.validation)
        : await api.commitStudentImport(schoolID, schoolLevel, validated.records, validated.validation);
      setMessage(`${result.imported} data berhasil disimpan ke database.`);
      setValidated(null);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Impor gagal disimpan.");
    } finally {
      setBusy(false);
    }
  }

  async function exportMembers() {
    if (!schoolID) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const buffer = await buildSchoolMemberExport(await api.schoolMembers(schoolID), kind);
      if (!buffer) {
        setMessage("Tidak ada anggota aktif untuk diekspor.");
        return;
      }
      const url = URL.createObjectURL(new Blob([buffer], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" }));
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = kind === "teachers" ? "guru-aktif.xlsx" : "siswa-aktif.xlsx";
      anchor.click();
      URL.revokeObjectURL(url);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Ekspor gagal.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div><p className="eyebrow">OPERATOR SEKOLAH</p><h1>Impor dan ekspor data sekolah</h1><p className="muted">Validasi file Excel terlebih dahulu. Data hanya disimpan setelah operator mengonfirmasi.</p></div>
          <button className="button secondary" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {message && <div className="card">{message}</div>}
        <section className="card">
          <label htmlFor="school">Sekolah</label>
          <select id="school" value={schoolID} disabled={busy} onChange={(event) => { setSchoolID(event.target.value); setValidated(null); setMessage(""); setError(""); }}>{schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}</select>
          <label htmlFor="level">Jenjang</label>
          <select id="level" value={schoolLevel} disabled={busy} onChange={(event) => { setSchoolLevel(event.target.value as User["school_level"]); setValidated(null); setMessage(""); setError(""); }}>
            {(["SD", "SMP", "SMA", "SMK"] as const).map((level) => <option value={level} key={level}>{level}</option>)}
          </select>
          <label htmlFor="kind">Jenis data</label>
          <select id="kind" value={kind} disabled={busy} onChange={(event) => { setKind(event.target.value as ImportKind); setValidated(null); setMessage(""); setError(""); }}>
            <option value="teachers">Guru</option>
            <option value="students">Siswa</option>
          </select>
          <label htmlFor="file">File Excel (.xlsx)</label>
          <input id="file" type="file" accept=".xlsx" onChange={validateFile} disabled={busy || !schoolID} />
          <p className="muted">Ekspor hanya memuat nama, email, dan status anggota aktif sekolah yang dipilih; bukan cadangan lengkap data impor.</p>
          <button className="button secondary" type="button" onClick={exportMembers} disabled={busy || !schoolID}>Ekspor daftar aktif ke Excel</button>
        </section>
        <SchoolIdentity school={selectedSchool} />
        {validated && <section className="card">
          <h2>Hasil validasi</h2>
          <p>Tujuan: {selectedSchool?.name} · {validated.schoolLevel} · {validated.kind === "teachers" ? "Guru" : "Siswa"}</p>
          <p>{validated.validation.total} baris · {validated.validation.valid} valid · {validated.validation.warnings} warning · {validated.validation.rejected} ditolak</p>
          {validated.validation.issues.length > 0 && <ul>{validated.validation.issues.slice(0, 20).map((issue, index) => <li key={`${issue.row}-${issue.field}-${index}`}>Baris {issue.row}, {issue.field}: {issue.message} ({issue.level})</li>)}</ul>}
          <button className="button" onClick={commit} disabled={busy || validated.validation.rejected > 0 || validated.records.length === 0}>{busy ? "Menyimpan..." : "Simpan data valid"}</button>
        </section>}
      </div>
    </main>
  );
}
