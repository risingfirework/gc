"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";
import { api, School, SchoolMember, tokenStore } from "@/services/api";

const roleLabels: Record<SchoolMember["role"], string> = {
  operator: "Operator",
  principal: "Kepala sekolah",
  teacher: "Guru",
  student: "Siswa",
};

export default function SchoolMembersPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [members, setMembers] = useState<SchoolMember[]>([]);
  const [search, setSearch] = useState("");
  const [role, setRole] = useState("all");
  const [status, setStatus] = useState("all");
  const [loadingSchools, setLoadingSchools] = useState(true);
  const [loadingMembers, setLoadingMembers] = useState(false);
  const [membersLoaded, setMembersLoaded] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    let active = true;
    api.schools().then((items) => {
      if (!active) return;
      const available = items.filter((item) => item.membership_roles?.some((value) => value === "operator" || value === "principal"));
      setSchools(available);
      const requested = new URLSearchParams(window.location.search).get("school_id");
      const selected = available.find((item) => item.id === requested)?.id ?? available[0]?.id ?? "";
      setLoadingMembers(Boolean(selected));
      setSchoolID(selected);
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingSchools(false);
    });
    return () => { active = false; };
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.schoolMembers(schoolID, true).then((items) => {
      if (active) {
        setMembers(items);
        setMembersLoaded(true);
      }
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Anggota gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingMembers(false);
    });
    return () => { active = false; };
  }, [schoolID, revision]);

  function chooseSchool(id: string) {
    setSchoolID(id);
    setMembers([]);
    setMembersLoaded(false);
    setLoadingMembers(Boolean(id));
    setError("");
    setMessage("");
  }

  async function changeStatus(member: SchoolMember) {
    if (busy) return;
    const next = member.status === "active" ? "suspended" : "active";
    const label = member.name || member.email || member.user_id;
    const question = next === "suspended"
      ? `Tangguhkan ${label} di sekolah ini? CBT yang sudah berjalan tetap dapat diselesaikan.`
      : `Aktifkan kembali ${label} di sekolah ini? Kapasitas sekolah akan diperiksa.`;
    if (!window.confirm(question)) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await api.setSchoolMemberStatus(schoolID, member.id, next);
      setMessage(next === "active" ? "Keanggotaan berhasil diaktifkan." : "Keanggotaan berhasil ditangguhkan.");
      setMembers([]);
      setMembersLoaded(false);
      setLoadingMembers(true);
      setRevision((value) => value + 1);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Status anggota gagal diubah.");
    } finally {
      setBusy(false);
    }
  }

  const school = schools.find((item) => item.id === schoolID);
  const canEdit = school?.membership_roles?.includes("operator") === true;
  const query = search.trim().toLocaleLowerCase("id-ID");
  const filtered = members.filter((member) =>
    (role === "all" || member.role === role) &&
    (status === "all" || member.status === status) &&
    (!query || `${member.name ?? ""} ${member.email ?? ""}`.toLocaleLowerCase("id-ID").includes(query)),
  );

  return <main><div className="container">
    <div className="page-heading">
      <div><p className="eyebrow">SEKOLAH</p><h1>Anggota sekolah</h1>
        <p className="muted">Cari dan filter anggota. Operator dapat mengatur status siswa dan guru pada sekolah yang dipilih.</p></div>
      <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
    </div>
    {error && <div className="card error-state" role="alert">{error}</div>}
    {message && <div className="card" role="status">{message}</div>}
    {loadingSchools ? <section className="card">Memuat sekolah...</section> : schools.length === 0 ?
      <section className="card">Tidak ada sekolah dengan akses operator atau kepala sekolah.</section> : <>
        <section className="card">
          <label htmlFor="school">Sekolah</label>
          <select id="school" value={schoolID} disabled={busy} onChange={(event) => chooseSchool(event.target.value)}>
            {schools.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>
          <label htmlFor="member-search">Cari nama atau email</label>
          <input id="member-search" value={search} onChange={(event) => setSearch(event.target.value)} />
          <label htmlFor="member-role">Peran</label>
          <select id="member-role" value={role} onChange={(event) => setRole(event.target.value)}>
            <option value="all">Semua peran</option>
            {Object.entries(roleLabels).map(([value, label]) => <option value={value} key={value}>{label}</option>)}
          </select>
          <label htmlFor="member-status">Status</label>
          <select id="member-status" value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="all">Semua status</option><option value="active">Aktif</option><option value="suspended">Ditangguhkan</option>
          </select>
        </section>
        <SchoolIdentity school={school} />
        <section className="card">
          <h2>Daftar anggota</h2>
          {loadingMembers ? <p>Memuat anggota...</p> : !membersLoaded ?
            <button type="button" className="button secondary" onClick={() => { setError(""); setLoadingMembers(true); setRevision((value) => value + 1); }}>Coba lagi</button> :
            filtered.length === 0 ? <p>Tidak ada anggota yang cocok.</p> :
            <div className="ranking-table-wrap"><table className="ranking-table">
              <thead><tr><th>Nama</th><th>Email</th><th>Peran</th><th>Status</th>{canEdit && <th>Aksi</th>}</tr></thead>
              <tbody>{filtered.map((member) => <tr key={member.id}>
                <td>{member.name || "—"}</td><td>{member.email || "—"}</td><td>{roleLabels[member.role]}</td>
                <td>{member.status === "active" ? "Aktif" : "Ditangguhkan"}</td>
                {canEdit && <td>{(member.role === "student" || member.role === "teacher") &&
                  <button type="button" className="table-action" disabled={busy || loadingMembers} onClick={() => changeStatus(member)}>
                    {member.status === "active" ? "Tangguhkan" : "Aktifkan"}
                  </button>}</td>}
              </tr>)}</tbody>
            </table></div>}
        </section>
      </>}
  </div></main>;
}
