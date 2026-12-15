"use client";

import { useEffect, useMemo, useState } from "react";
import { api, ReportCardSummary, School, tokenStore } from "@/services/api";
import { useRouter } from "next/navigation";
import SchoolIdentity from "@/components/SchoolIdentity";

export default function ApprovalQueuePage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [cards, setCards] = useState<ReportCardSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    api.schools().then((items) => {
      setSchools(items);
      if (items[0]) setSchoolID(items[0].id);
    }).catch((reason) => setError(reason instanceof Error ? reason.message : "Data approval gagal dimuat."))
      .finally(() => setLoading(false));
  }, [router]);

  useEffect(() => {
    if (!schoolID) return;
    api.reportCards(schoolID).then(setCards)
      .catch((reason) => setError(reason instanceof Error ? reason.message : "Kartu raport gagal dimuat."))
      .finally(() => setLoading(false));
  }, [schoolID]);

  const queue = useMemo(() => cards.filter((card) => card.status === "principal_review"), [cards]);
  const selectedSchool = schools.find((school) => school.id === schoolID);

  return (
    <main>
      <div className="container">
        <div className="page-heading">
          <div><p className="eyebrow">SIAP SIAP LMS</p><h1>Antrean approval raport</h1><p className="muted">Tinjau raport yang sudah disetujui guru sebelum diterbitkan.</p></div>
          <button className="button secondary" onClick={() => router.push("/dashboard")}>Kembali</button>
        </div>
        {error && <div className="card error-state" role="alert">{error}</div>}
        <section className="card">
          <label htmlFor="school">Sekolah</label>
          <select id="school" value={schoolID} onChange={(event) => setSchoolID(event.target.value)}>{schools.map((school) => <option value={school.id} key={school.id}>{school.name}</option>)}</select>
        </section>
        <SchoolIdentity school={selectedSchool} />
        <section className="card">
          <div className="package-meta"><h2>Menunggu approval kepala sekolah</h2><strong>{queue.length} raport</strong></div>
          {loading ? <p>Memuat antrean...</p> : queue.length === 0 ? <p className="muted">Tidak ada raport yang menunggu approval.</p> : (
            <div className="grid">
              {queue.map((card) => <article className="card" key={card.id}>
                <p className="eyebrow">{card.period_name} · Semester {card.semester}</p>
                <h3>{card.student_name}</h3>
                <p className="muted">{card.class_name}{card.nisn ? ` · NISN ${card.nisn}` : ""}</p>
                <button className="button" onClick={() => router.push(`/sekolah/rapor/${card.id}?school_id=${schoolID}`)}>Tinjau raport</button>
              </article>)}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
