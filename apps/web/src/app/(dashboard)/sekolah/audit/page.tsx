"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, SchoolAuditLog, tokenStore } from "@/services/api";

const auditActionLabels: Record<string, string> = {
  school_created: "Sekolah dibuat",
  school_member_added: "Anggota ditambahkan",
  school_branding_updated: "Identitas sekolah diperbarui",
  school_academic_year_created: "Tahun ajaran dibuat",
  school_academic_year_set_current: "Tahun ajaran aktif diubah",
  school_class_created: "Kelas/rombel dibuat",
  school_subject_created: "Mata pelajaran dibuat",
  class_student_assigned: "Siswa ditempatkan ke kelas",
  class_teacher_assigned: "Guru ditugaskan ke kelas",
  school_teachers_imported: "Impor guru",
  school_students_imported: "Impor siswa",
  report_period_created: "Periode e-Rapor dibuat",
  report_cards_generated: "Rapor siswa dibuat",
  report_card_grade_upserted: "Nilai e-Rapor diperbarui",
  report_card_attendance_updated: "Kehadiran e-Rapor diperbarui",
  report_card_extracurricular_upserted: "Ekstrakurikuler e-Rapor diperbarui",
  report_card_note_upserted: "Catatan e-Rapor diperbarui",
  report_card_approval_updated: "Approval e-Rapor diperbarui",
  report_card_document_issued: "Dokumen e-Rapor diterbitkan",
};

function formatDetail(detail: unknown) {
  if (detail === null || detail === undefined || detail === "") return "—";
  if (typeof detail === "string") return detail;
  return JSON.stringify(detail) ?? "—";
}

export default function SchoolAuditPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [entries, setEntries] = useState<SchoolAuditLog[]>([]);
  const [loadingSchools, setLoadingSchools] = useState(true);
  const [loadingAudit, setLoadingAudit] = useState(false);
  const [error, setError] = useState("");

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
        setLoadingAudit(true);
        setSchoolID(selected.id);
      }
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoadingSchools(false));
  }, [router]);

  useEffect(() => {
    if (!schoolID) {
      return;
    }
    let active = true;
    api.schoolAudit(schoolID).then((items) => {
      if (active) setEntries(items);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Audit log sekolah gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingAudit(false);
    });
    return () => { active = false; };
  }, [schoolID]);

  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">JEJAK AUDIT TENANT</p>
            <h1>Audit log sekolah</h1>
            <p className="muted">Riwayat perubahan dan aktivitas penting pada sekolah terpilih.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {loadingSchools ? <section className="card">Memuat daftar sekolah...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini belum menjadi anggota sekolah.</p></section>
        ) : (
          <>
            <section className="card">
              <label htmlFor="school">Sekolah</label>
              <select id="school" value={schoolID} onChange={(event) => {
                setError("");
                setEntries([]);
                setLoadingAudit(true);
                setSchoolID(event.target.value);
              }}>
                {schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}
              </select>
              <p className="muted">Audit log hanya dapat dibuka oleh operator atau kepala sekolah yang aktif.</p>
            </section>
            {selectedSchool && <section className="card" style={{ marginTop: 16, borderLeft: `4px solid ${selectedSchool.primary_color}` }}>
              <strong>{selectedSchool.name}</strong>
            </section>}
            <section className="card ranking-card" style={{ marginTop: 16 }}>
              {loadingAudit ? <p className="muted" style={{ padding: 20 }}>Memuat aktivitas...</p> : (
                <div className="ranking-table-wrap">
                  <table className="ranking-table">
                    <thead><tr><th>Waktu</th><th>Aktivitas</th><th>Pelaku</th><th>Objek</th><th>Rincian</th></tr></thead>
                    <tbody>
                      {entries.length === 0 ? <tr><td colSpan={5} className="empty-state">Belum ada aktivitas tercatat.</td></tr> : entries.map((entry) => (
                        <tr key={entry.id}>
                          <td>{new Date(entry.created_at).toLocaleString("id-ID")}</td>
                          <td>{auditActionLabels[entry.action] ?? entry.action}</td>
                          <td>{entry.actor_email || entry.actor_id || "Sistem"}</td>
                          <td>{entry.entity_type}{entry.entity_id && <small>{entry.entity_id.slice(0, 8)}</small>}</td>
                          <td style={{ maxWidth: 420, overflowWrap: "anywhere" }}>{formatDetail(entry.detail)}</td>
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
