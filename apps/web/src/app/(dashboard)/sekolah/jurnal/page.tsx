"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, School, TeachingJournal, tokenStore } from "@/services/api";
import SchoolIdentity from "@/components/SchoolIdentity";

const todayISO = () => {
  const now = new Date();
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 10);
};

// SchoolJournalsPage: operator/kepala sekolah merekap jurnal mengajar guru.
export default function SchoolJournalsPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [items, setItems] = useState<TeachingJournal[]>([]);
  const [start, setStart] = useState(`${todayISO().slice(0, 7)}-01`);
  const [end, setEnd] = useState(todayISO());
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    const requested = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((list) => {
      setSchools(list);
      const selected = list.find((item) => item.id === requested) ?? list[0];
      if (selected) setSchoolID(selected.id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Daftar sekolah gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  const load = async () => {
    if (!schoolID) return;
    setBusy(true);
    setError("");
    try {
      setItems(await api.schoolJournals(schoolID, { start, end }));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Rekap jurnal gagal dimuat.");
      setItems([]);
    } finally {
      setBusy(false);
    }
  };

  useEffect(() => {
    if (schoolID) void (async () => { await load(); })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [schoolID]);

  const active = schools.find((item) => item.id === schoolID);

  return (
    <main>
      <div className="container">
        <SchoolIdentity school={active} />
        <div className="page-heading" style={{ marginTop: 16 }}>
          <div>
            <p className="eyebrow">PENGELOLAAN SEKOLAH</p>
            <h1>Jurnal mengajar</h1>
            <p className="muted">Rekap catatan kegiatan belajar seluruh guru pada rentang tanggal terpilih.</p>
          </div>
          <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        {loading ? <section className="card">Memuat...</section> : schools.length === 0 ? (
          <section className="card empty-state"><h2>Belum ada sekolah</h2><p className="muted">Akun ini bukan operator/kepala sekolah.</p></section>
        ) : (
          <section className="card">
            <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
              <label>Sekolah
                <select value={schoolID} onChange={(e) => setSchoolID(e.target.value)}>
                  {schools.map((school) => <option key={school.id} value={school.id}>{school.name}</option>)}
                </select>
              </label>
              <label>Dari<input type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
              <label>Sampai<input type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
              <button className="button" type="button" disabled={busy} onClick={() => void load()}>{busy ? "Memuat..." : "Tampilkan"}</button>
            </div>
            {!busy && items.length === 0 && <p className="muted" style={{ marginTop: 14 }}>Belum ada jurnal pada rentang ini.</p>}
            {items.length > 0 && (
              <div className="ranking-table-wrap" style={{ marginTop: 14 }}><table className="ranking-table">
                <thead><tr><th>Tanggal</th><th>Guru</th><th>Kelas · Mapel</th><th>JP</th><th>Materi</th><th>Kegiatan</th><th>Absen siswa</th></tr></thead>
                <tbody>{items.map((item) => <tr key={item.id}>
                  <td>{new Date(`${item.lesson_date}T00:00:00`).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" })}</td>
                  <td>{item.teacher_name}</td>
                  <td>{item.class_name} · {item.subject_name}</td>
                  <td>{item.period_count}</td>
                  <td style={{ maxWidth: 200 }}>{item.material || "—"}</td>
                  <td style={{ maxWidth: 260 }}>{item.activity}</td>
                  <td>{item.absent_students > 0 ? `${item.absent_students} alpa` : "—"}</td>
                </tr>)}</tbody>
              </table></div>
            )}
          </section>
        )}
      </div>
    </main>
  );
}
