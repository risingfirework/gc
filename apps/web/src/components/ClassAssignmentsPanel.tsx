"use client";

import { FormEvent, useEffect, useState } from "react";
import { api, ClassAssignments, SchoolMember, SchoolSubject } from "@/services/api";

export default function ClassAssignmentsPanel({ schoolID, classID, className }: { schoolID: string; classID: string; className: string }) {
  const [members, setMembers] = useState<SchoolMember[]>([]);
  const [subjects, setSubjects] = useState<SchoolSubject[]>([]);
  const [assignments, setAssignments] = useState<ClassAssignments | null>(null);
  const [studentID, setStudentID] = useState("");
  const [teacherID, setTeacherID] = useState("");
  const [subjectID, setSubjectID] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    let active = true;
    Promise.all([api.schoolMembers(schoolID), api.schoolSubjects(schoolID), api.classAssignments(schoolID, classID)])
      .then(([membersResult, subjectsResult, assignmentResult]) => {
        if (!active) return;
        setMembers(membersResult);
        setSubjects(subjectsResult.filter((subject) => subject.is_active));
        setAssignments(assignmentResult);
      }).catch((reason) => {
        if (active) setError(reason instanceof Error ? reason.message : "Penugasan gagal dimuat.");
      }).finally(() => {
        if (active) setLoading(false);
      });
    return () => { active = false; };
  }, [schoolID, classID]);

  async function addStudent(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!studentID || busy) return;
    if (!window.confirm("Jika siswa sudah aktif di kelas lain pada tahun ajaran ini, siswa akan dipindahkan ke kelas ini. Lanjutkan?")) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await api.assignClassStudent(schoolID, classID, studentID);
      setStudentID("");
      setMessage("Siswa berhasil ditempatkan.");
      try {
        setAssignments(await api.classAssignments(schoolID, classID));
      } catch {
        setError("Siswa sudah ditempatkan, tetapi daftar gagal dimuat ulang. Muat ulang halaman untuk memperbarui daftar.");
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Penempatan siswa gagal.");
    } finally {
      setBusy(false);
    }
  }

  async function addTeacher(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!teacherID || !subjectID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await api.assignClassTeacher(schoolID, classID, teacherID, subjectID);
      setTeacherID("");
      setSubjectID("");
      setMessage("Guru berhasil ditugaskan.");
      try {
        setAssignments(await api.classAssignments(schoolID, classID));
      } catch {
        setError("Guru sudah ditugaskan, tetapi daftar gagal dimuat ulang. Muat ulang halaman untuk memperbarui daftar.");
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Penugasan guru gagal.");
    } finally {
      setBusy(false);
    }
  }

  const students = members.filter((member) => member.role === "student");
  const teachers = members.filter((member) => member.role === "teacher");
  const label = (member: SchoolMember) => `${member.name || member.email || member.user_id}${member.name && member.email ? ` (${member.email})` : ""}`;

  return (
    <section className="card" style={{ marginTop: 16 }}>
      <h2>Anggota kelas {className}</h2>
      <p className="muted">Penugasan dikelola operator; kepala sekolah dapat melihat daftar. Siswa hanya dapat aktif di satu kelas per tahun ajaran.</p>
      {error && <p className="error" role="alert">{error}</p>}
      {message && <p role="status">{message}</p>}
      {loading ? <p>Memuat penugasan...</p> : assignments && <>
        <form onSubmit={addStudent}>
          <label htmlFor="class-student">Siswa aktif sekolah</label>
          <select id="class-student" value={studentID} onChange={(event) => setStudentID(event.target.value)} required disabled={busy}>
            <option value="">Pilih siswa</option>
            {students.map((student) => <option key={student.id} value={student.user_id}>{label(student)}</option>)}
          </select>
          {students.length === 0 && <p className="muted">Belum ada siswa aktif di sekolah ini.</p>}
          <button type="submit" className="button" disabled={busy || !studentID}>Tempatkan siswa</button>
        </form>
        <h3>Siswa dan riwayat</h3>
        {assignments.students.length === 0 ? <p className="muted">Belum ada siswa.</p> : <ul>
          {assignments.students.map((student) => <li key={student.id}>{student.name || student.email} ({student.status === "active" ? "Aktif" : student.status === "transferred" ? "Pindah" : "Lulus"})</li>)}
        </ul>}
        <form onSubmit={addTeacher}>
          <label htmlFor="class-teacher">Guru aktif sekolah</label>
          <select id="class-teacher" value={teacherID} onChange={(event) => setTeacherID(event.target.value)} required disabled={busy}>
            <option value="">Pilih guru</option>
            {teachers.map((teacher) => <option key={teacher.id} value={teacher.user_id}>{label(teacher)}</option>)}
          </select>
          <label htmlFor="class-subject">Mata pelajaran aktif</label>
          <select id="class-subject" value={subjectID} onChange={(event) => setSubjectID(event.target.value)} required disabled={busy}>
            <option value="">Pilih mata pelajaran</option>
            {subjects.map((subject) => <option key={subject.id} value={subject.id}>{subject.name} ({subject.code})</option>)}
          </select>
          {(teachers.length === 0 || subjects.length === 0) && <p className="muted">Guru dan mata pelajaran aktif diperlukan sebelum membuat penugasan.</p>}
          <button type="submit" className="button" disabled={busy || !teacherID || !subjectID}>Tugaskan guru</button>
        </form>
        <h3>Guru pengampu</h3>
        {assignments.teachers.length === 0 ? <p className="muted">Belum ada guru pengampu.</p> : <ul>
          {assignments.teachers.map((teacher) => <li key={teacher.id}>{teacher.name || teacher.email} - {teacher.subject_name}</li>)}
        </ul>}
      </>}
    </section>
  );
}
