"use client";

import { useEffect, useState } from "react";
import { api, ReportCardSummary, School, tokenStore } from "@/services/api";
import { useRouter } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";
import ReportManagementPanel from "@/components/ReportManagementPanel";

const statusLabels: Record<string, string> = {
  draft: "Draft",
  teacher_review: "Review guru",
  principal_review: "Review kepala sekolah",
  approved: "Disetujui",
  published: "Terbit",
};

export default function ReportCardsPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [cards, setCards] = useState<ReportCardSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    api.schools().then((items) => {
      setSchools(items);
      if (items[0]) setSchoolID(items[0].id);
      else setLoading(false);
    }).catch((reason) => {
      setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat.");
      setLoading(false);
    });
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    let active = true;
    api.reportCards(schoolID).then((items) => { if (active) setCards(items); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Kartu raport gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [schoolID, refresh]);

  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div>
            <p className="eyebrow">SIAP SIAP LMS</p>
            <h1>Kartu e-Rapor</h1>
            <p className="muted">Pantau identitas siswa, kelas, periode, dan status proses raport.</p>
          </div>
          <button className="button secondary" onClick={() => router.push("/dashboard")}>Kembali ke dashboard</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        <section className="card">
          <label htmlFor="school">Sekolah</label>
          <select id="school" value={schoolID} onChange={(event) => { setLoading(true); setCards([]); setError(""); setSchoolID(event.target.value); }} disabled={schools.length === 0}>
            {schools.length === 0 ? <option value="">Belum ada sekolah</option> : schools.map((school) => <option value={school.id} key={school.id}>{school.name}{school.npsn ? ` · ${school.npsn}` : ""}</option>)}
          </select>
        </section>
        <SchoolIdentity school={selectedSchool} />
        {schoolID && <ReportManagementPanel key={schoolID} schoolID={schoolID} onGenerated={() => { setLoading(true); setRefresh((current) => current + 1); }} />}
        {loading ? <div className="card"><p>Memuat kartu raport...</p></div> : cards.length === 0 ? (
          <div className="card empty-state"><h2>Belum ada kartu raport</h2><p className="muted">Operator dapat membuat rapor setelah periode dan penempatan siswa tersedia.</p></div>
        ) : (
          <section className="grid">
            {cards.map((card) => (
              <article className="card" key={card.id}>
                <div className="package-meta"><span>{card.period_name} · Semester {card.semester}</span><span>{statusLabels[card.status] ?? card.status}</span></div>
                <h2>{card.student_name}</h2>
                <p className="muted">{card.class_name}{card.nisn ? ` · NISN ${card.nisn}` : ""}</p>
                <button className="button" onClick={() => router.push(`/sekolah/rapor/${card.id}?school_id=${schoolID}`)}>Lihat detail</button>
              </article>
            ))}
          </section>
        )}
      </div>
    </main>
  );
}
