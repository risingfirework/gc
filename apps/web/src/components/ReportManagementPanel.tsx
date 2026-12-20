"use client";

import { FormEvent, useEffect, useState } from "react";
import { api, ReportPeriod, SchoolAcademicYear, SchoolClass } from "@/services/api";

export default function ReportManagementPanel({ schoolID, onGenerated }: { schoolID: string; onGenerated: () => void }) {
  const [years, setYears] = useState<SchoolAcademicYear[]>([]);
  const [periods, setPeriods] = useState<ReportPeriod[]>([]);
  const [yearID, setYearID] = useState("");
  const [periodID, setPeriodID] = useState("");
  const [classID, setClassID] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [name, setName] = useState("");
  const [semester, setSemester] = useState<"ganjil" | "genap">("ganjil");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const selectedPeriod = periods.find((period) => period.id === periodID);

  useEffect(() => {
    let active = true;
    Promise.all([api.schoolAcademicYears(schoolID), api.reportPeriods(schoolID)]).then(([yearItems, periodItems]) => {
      if (!active) return;
      setYears(yearItems);
      setPeriods(periodItems);
      setYearID((yearItems.find((year) => year.is_current) ?? yearItems[0])?.id ?? "");
      setPeriodID(periodItems[0]?.id ?? "");
    }).catch((reason) => {
      if (active) setError(reason instanceof Error ? reason.message : "Data periode gagal dimuat.");
    });
    return () => { active = false; };
  }, [schoolID]);

  useEffect(() => {
    let active = true;
    if (selectedPeriod) {
      api.schoolClasses(schoolID, selectedPeriod.academic_year_id).then((items) => {
        if (active) {
          setClasses(items);
          setClassID(items[0]?.id ?? "");
        }
      }).catch((reason) => {
        if (active) setError(reason instanceof Error ? reason.message : "Kelas gagal dimuat.");
      });
    }
    return () => { active = false; };
  }, [schoolID, selectedPeriod]);

  async function createPeriod(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!yearID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const period = await api.createReportPeriod(schoolID, { academic_year_id: yearID, name, semester });
      setPeriods((current) => [period, ...current]);
      setClasses([]);
      setClassID("");
      setPeriodID(period.id);
      setName("");
      setMessage("Periode berhasil dibuat. Pilih kelas untuk membuat rapor siswa.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Periode gagal dibuat.");
    } finally {
      setBusy(false);
    }
  }

  async function generate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!periodID || !classID || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const result = await api.generateReportCards(schoolID, periodID, classID);
      setMessage(`${result.created} rapor dibuat; ${result.skipped} siswa dilewati karena sudah memiliki rapor pada periode ini.`);
      onGenerated();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Rapor siswa gagal dibuat.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="card">
      <h2>Kelola periode dan rapor</h2>
      <p className="muted">Pembuatan periode dan rapor hanya dapat dilakukan operator sekolah. Rapor yang sudah ada tidak dibuat ulang, termasuk setelah siswa pindah kelas.</p>
      {error && <div className="error-state" role="alert">{error}</div>}
      {message && <p role="status">{message}</p>}
      <form onSubmit={createPeriod}>
        <h3>Tambah periode</h3>
        <label htmlFor="report-year">Tahun ajaran</label>
        <select id="report-year" value={yearID} onChange={(event) => setYearID(event.target.value)} disabled={busy || years.length === 0} required>
          {years.length === 0 && <option value="">Belum ada tahun ajaran</option>}
          {years.map((year) => <option key={year.id} value={year.id}>{year.name}</option>)}
        </select>
        <label htmlFor="report-period-name">Nama periode</label>
        <input id="report-period-name" maxLength={80} required value={name} onChange={(event) => setName(event.target.value)} placeholder="Contoh: 2026/2027 Ganjil" />
        <label htmlFor="report-semester">Semester</label>
        <select id="report-semester" value={semester} onChange={(event) => setSemester(event.target.value as "ganjil" | "genap")}>
          <option value="ganjil">Ganjil</option><option value="genap">Genap</option>
        </select>
        <button className="button" type="submit" disabled={busy || !yearID}>Tambah periode</button>
      </form>
      <form onSubmit={generate}>
        <h3>Buat rapor siswa</h3>
        <label htmlFor="report-period">Periode</label>
        <select id="report-period" value={periodID} onChange={(event) => { setClasses([]); setClassID(""); setPeriodID(event.target.value); }} disabled={busy || periods.length === 0} required>
          {periods.length === 0 && <option value="">Belum ada periode</option>}
          {periods.map((period) => <option key={period.id} value={period.id}>{period.name}</option>)}
        </select>
        <label htmlFor="report-class">Kelas</label>
        <select id="report-class" value={classID} onChange={(event) => setClassID(event.target.value)} disabled={busy || classes.length === 0} required>
          {classes.length === 0 && <option value="">Belum ada kelas</option>}
          {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
        </select>
        <button className="button" type="submit" disabled={busy || !periodID || !classID}>{busy ? "Memproses..." : "Buat rapor siswa"}</button>
      </form>
    </section>
  );
}
