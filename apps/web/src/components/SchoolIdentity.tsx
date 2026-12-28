"use client";

import Image from "next/image";
import Link from "next/link";
import type { School } from "@/services/api";

export default function SchoolIdentity({ school }: { school?: School }) {
  if (!school) return null;

  return (
    <section className="card" style={{ display: "flex", alignItems: "center", gap: 16, borderLeft: `4px solid ${school.primary_color}` }}>
      {school.logo_url ? (
        <Image src={school.logo_url} alt={`Logo ${school.name}`} width={64} height={64} unoptimized style={{ objectFit: "contain" }} />
      ) : (
        <span aria-hidden="true" style={{ display: "grid", placeItems: "center", width: 64, height: 64, borderRadius: 12, background: school.primary_color, color: "#fff", fontSize: 24, fontWeight: 800 }}>
          {school.name.slice(0, 1).toUpperCase()}
        </span>
      )}
      <div style={{ flex: 1 }}>
        <p className="eyebrow" style={{ color: school.primary_color }}>IDENTITAS SEKOLAH</p>
        <h2 style={{ margin: 0 }}>{school.name}</h2>
      </div>
      <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
        <Link className="button secondary" href={`/sekolah/tahun-ajaran?school_id=${encodeURIComponent(school.id)}`}>Tahun ajaran</Link>
        <Link className="button secondary" href={`/sekolah/kelas?school_id=${encodeURIComponent(school.id)}`}>Kelas / rombel</Link>
        <Link className="button secondary" href={`/sekolah/anggota?school_id=${encodeURIComponent(school.id)}`}>Anggota sekolah</Link>
        <Link className="button secondary" href={`/sekolah/absensi?school_id=${encodeURIComponent(school.id)}`}>Absensi siswa</Link>
        <Link className="button secondary" href={`/sekolah/absensi-guru?school_id=${encodeURIComponent(school.id)}`}>Absensi guru</Link>
        <Link className="button secondary" href={`/sekolah/jurnal?school_id=${encodeURIComponent(school.id)}`}>Jurnal mengajar</Link>
        <Link className="button secondary" href={`/sekolah/jadwal?school_id=${encodeURIComponent(school.id)}`}>Jadwal KBM</Link>
        <Link className="button secondary" href={`/sekolah/panduan?school_id=${encodeURIComponent(school.id)}`}>Panduan mulai</Link>
        <Link className="button secondary" href={`/sekolah/mata-pelajaran?school_id=${encodeURIComponent(school.id)}`}>Mata pelajaran</Link>
        <Link className="button secondary" href={`/sekolah/branding?school_id=${encodeURIComponent(school.id)}`}>Kelola identitas</Link>
        <Link className="button secondary" href={`/sekolah/audit?school_id=${encodeURIComponent(school.id)}`}>Audit log</Link>
        <Link className="button secondary" href={`/sekolah/laporan?school_id=${encodeURIComponent(school.id)}`}>Laporan</Link>
        <Link className="button secondary" href={`/sekolah/langganan?school_id=${encodeURIComponent(school.id)}`}>Langganan</Link>
      </div>
    </section>
  );
}
