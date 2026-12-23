"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, ReportGradeSummary, School, SchoolCBTSummary, tokenStore } from "@/services/api";
import SchoolIdentity from "@/components/SchoolIdentity";

type Dimension = "period" | "class" | "subject" | "teacher";
const dimensions: { key: Dimension; label: string }[] = [
  { key: "period", label: "Periode" },
  { key: "class", label: "Kelas" },
  { key: "subject", label: "Mata pelajaran" },
  { key: "teacher", label: "Guru" },
];

type ExportRow = { period: string; exam?: string; class: string; subject: string; teacher: string; count: number; average: number };

async function downloadExcel(filename: string, sheetName: string, rows: ExportRow[], includeExam: boolean, school?: School) {
  const { default: ExcelJS } = await import("exceljs");
  const workbook = new ExcelJS.Workbook();
  const sheet = workbook.addWorksheet(sheetName);
  const columns = [
    { header: "Periode", key: "period", width: 28 }, { header: "Kelas", key: "class", width: 20 },
    { header: "Mata pelajaran", key: "subject", width: 28 }, { header: "Guru / pembuat", key: "teacher", width: 28 },
    { header: "Jumlah nilai", key: "count", width: 16 }, { header: "Rata-rata", key: "average", width: 16 },
  ];
  if (includeExam) columns.splice(1, 0, { header: "Ujian", key: "exam", width: 28 });
  sheet.columns = columns;
  if (school) {
    // Kop bermerek: judul di atas tabel, diwarnai identitas sekolah.
    sheet.insertRow(1, [`${school.name} — ${sheetName}`]);
    sheet.mergeCells(1, 1, 1, columns.length);
    const title = sheet.getCell(1, 1);
    title.font = { bold: true, size: 14, color: { argb: `FF${(school.primary_color || "#00a894").replace("#", "").toUpperCase()}` } };
    sheet.getRow(2).height = 6;
    sheet.getRow(3).font = { bold: true };
    sheet.getRow(3).eachCell((cell) => { cell.fill = { type: "pattern", pattern: "solid", fgColor: { argb: "FFF2F5F8" } }; });
  }
  rows.forEach((row) => sheet.addRow(row));
  const buffer = await workbook.xlsx.writeBuffer();
  const url = URL.createObjectURL(new Blob([buffer], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" }));
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(url);
}

function GradeReport({ schoolID, school }: { schoolID: string; school?: School }) {
  const [items, setItems] = useState<ReportGradeSummary[]>([]);
  const [filters, setFilters] = useState<Record<Dimension, string>>({ period: "", class: "", subject: "", teacher: "" });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api.reportGradeSummary(schoolID).then((rows) => { if (active) setItems(rows); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Laporan gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [schoolID]);

  const rows = items.filter((item) => dimensions.every(({ key }) => !filters[key] || item[`${key}_id`] === filters[key]));

  async function exportExcel() {
    setError("");
    try {
      await downloadExcel("rekap-e-rapor.xlsx", "Rekap e-Rapor", rows.map((row) => ({
        period: row.period_name, class: row.class_name, subject: row.subject_name,
        teacher: row.teacher_name, count: row.count, average: row.average_score,
      })), false, school);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Ekspor Excel gagal.");
    }
  }

  return (
    <section className="card">
      <h2>Rekap nilai e-Rapor</h2>
      <p className="muted">Jumlah dan rata-rata nilai yang telah diisi, dikelompokkan menurut periode, kelas, mata pelajaran, dan guru pengisi terakhir. Akses hanya untuk operator dan kepala sekolah.</p>
      {error && <div className="error-state" role="alert">{error}</div>}
      {dimensions.map(({ key, label }) => {
        const options = new Map(items.map((item) => [item[`${key}_id`], item[`${key}_name`]]));
        return (
          <div key={key}>
            <label htmlFor={`filter-${key}`}>{label}</label>
            <select id={`filter-${key}`} value={filters[key]} onChange={(event) => setFilters((current) => ({ ...current, [key]: event.target.value }))}>
              <option value="">Semua</option>
              {Array.from(options, ([id, name]) => <option key={id} value={id}>{name}</option>)}
            </select>
          </div>
        );
      })}
      <button className="button secondary" type="button" disabled={loading || rows.length === 0} onClick={exportExcel}>Ekspor Excel</button>
      {loading ? <p>Memuat laporan...</p> : error ? null : rows.length === 0 ? <p className="muted">Tidak ada nilai untuk pilihan ini.</p> : (
        <div className="ranking-table-wrap">
          <table className="ranking-table">
            <thead><tr><th>Periode</th><th>Kelas</th><th>Mata pelajaran</th><th>Guru pengisi</th><th>Jumlah nilai</th><th>Rata-rata</th></tr></thead>
            <tbody>{rows.map((row) => (
              <tr key={`${row.period_id}-${row.class_id}-${row.subject_id}-${row.teacher_id}`}>
                <td>{row.period_name}</td><td>{row.class_name}</td><td>{row.subject_name}</td><td>{row.teacher_name}</td>
                <td>{row.count}</td><td>{row.average_score.toFixed(2)}</td>
              </tr>
            ))}</tbody>
          </table>
        </div>
      )}
    </section>
  );
}

  type CBTDimension = Dimension | "exam";
  const cbtDimensions: { key: CBTDimension; label: string }[] = [
    ...dimensions, { key: "exam", label: "Ujian" },
  ];

  function cbtValue(row: SchoolCBTSummary, key: CBTDimension) {
    return key === "period" ? row.period : row[`${key}_id`] || "__none__";
  }

  function cbtLabel(row: SchoolCBTSummary, key: CBTDimension) {
    return key === "period" ? row.period : row[`${key}_name`];
  }

  function CBTReport({ schoolID, school }: { schoolID: string; school?: School }) {
    const [items, setItems] = useState<SchoolCBTSummary[]>([]);
    const [filters, setFilters] = useState<Record<CBTDimension, string>>({ period: "", class: "", subject: "", teacher: "", exam: "" });
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");

    useEffect(() => {
      let active = true;
      api.schoolCBTSummary(schoolID).then((rows) => { if (active) setItems(rows); })
        .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Laporan CBT gagal dimuat."); })
        .finally(() => { if (active) setLoading(false); });
      return () => { active = false; };
    }, [schoolID]);

    const rows = items.filter((item) => cbtDimensions.every(({ key }) => !filters[key] || cbtValue(item, key) === filters[key]));

    async function exportExcel() {
      setError("");
      try {
        await downloadExcel("rekap-cbt.xlsx", "Rekap CBT", rows.map((row) => ({
          period: row.period, exam: row.exam_name, class: row.class_name, subject: row.subject_name,
          teacher: row.teacher_name, count: row.count, average: row.average_score,
        })), true, school);
      } catch (reason) {
        setError(reason instanceof Error ? reason.message : "Ekspor Excel gagal.");
      }
    }

    return <section className="card">
      <h2>Rekap hasil CBT</h2>
      <p className="muted">Hanya hasil yang dibagikan siswa ke sekolah ini saat memulai CBT. Periode adalah bulan mulai (UTC); kelas mengikuti penempatan saat mulai. Rata-rata dipisahkan per ujian karena skala nilai dapat berbeda. Guru adalah pembuat paket.</p>
      {error && <div className="error-state" role="alert">{error}</div>}
      {cbtDimensions.map(({ key, label }) => {
        const options = new Map(items.map((item) => [cbtValue(item, key), cbtLabel(item, key)]));
        return <div key={key}><label htmlFor={`cbt-filter-${key}`}>{label}</label>
          <select id={`cbt-filter-${key}`} value={filters[key]} onChange={(event) => setFilters((current) => ({ ...current, [key]: event.target.value }))}>
            <option value="">Semua</option>
            {Array.from(options, ([value, name]) => <option key={value} value={value}>{name}</option>)}
          </select>
        </div>;
      })}
      <button className="button secondary" type="button" disabled={loading || rows.length === 0} onClick={exportExcel}>Ekspor Excel CBT</button>
      {loading ? <p>Memuat laporan CBT...</p> : error ? null : rows.length === 0 ? <p className="muted">Belum ada hasil CBT yang dibagikan untuk pilihan ini.</p> : (
        <div className="ranking-table-wrap"><table className="ranking-table">
          <thead><tr><th>Periode</th><th>Ujian</th><th>Kelas</th><th>Mata pelajaran</th><th>Pembuat paket</th><th>Jumlah hasil</th><th>Rata-rata</th></tr></thead>
          <tbody>{rows.map((row) => <tr key={`${row.period}-${row.exam_id}-${row.class_id}-${row.subject_id}-${row.teacher_id}`}>
            <td>{row.period}</td><td>{row.exam_name}</td><td>{row.class_name}</td><td>{row.subject_name}</td><td>{row.teacher_name}</td>
            <td>{row.count}</td><td>{row.average_score.toFixed(2)}</td>
          </tr>)}</tbody>
        </table></div>
      )}
    </section>;
  }

export default function SchoolReportsPage() {
  const router = useRouter();
  const [schools, setSchools] = useState<School[]>([]);
  const [schoolID, setSchoolID] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenStore.hasToken()) {
      router.replace("/login");
      return;
    }
    let active = true;
    const requestedSchoolID = new URLSearchParams(window.location.search).get("school_id");
    api.schools().then((items) => {
      if (!active) return;
      setSchools(items);
      setSchoolID((items.find((item) => item.id === requestedSchoolID) ?? items[0])?.id ?? "");
    }).catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Sekolah gagal dimuat."); });
    return () => { active = false; };
  }, [router]);

  return (
    <main><div className="container">
      <div className="page-heading"><div><p className="eyebrow">SIAP SIAP LMS</p><h1>Laporan institusi</h1></div>
        <button className="button secondary" type="button" onClick={() => router.push("/dashboard")}>Kembali ke dashboard</button>
      </div>
      {error && <div className="card error-state" role="alert">{error}</div>}
      <section className="card"><label htmlFor="school">Sekolah</label>
        <select id="school" value={schoolID} onChange={(event) => setSchoolID(event.target.value)} disabled={schools.length === 0}>
          {schools.length === 0 && <option value="">Belum ada sekolah</option>}
          {schools.map((school) => <option key={school.id} value={school.id}>{school.name}</option>)}
        </select>
      </section>
      <SchoolIdentity school={schools.find((school) => school.id === schoolID)} />
      {schoolID && <><GradeReport key={`rapor-${schoolID}`} schoolID={schoolID} school={schools.find((school) => school.id === schoolID)} /><CBTReport key={`cbt-${schoolID}`} schoolID={schoolID} school={schools.find((school) => school.id === schoolID)} /></>}
    </div></main>
  );
}
