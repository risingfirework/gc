"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, SiteSettings } from "@/services/api";

export default function HelpPage() {
  const [settings, setSettings] = useState<SiteSettings | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    api.siteSettings().then((value) => { if (active) setSettings(value); })
      .catch(() => undefined)
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  const paragraphs = (settings?.help_content ?? "").split(/\r?\n/).map((line) => line.trim()).filter(Boolean);

  return <main className="legal-page"><article className="legal-card">
    <Link href="/">← Kembali ke beranda</Link>
    <h1>Pusat Bantuan</h1>
    {loading ? <p className="muted">Memuat...</p> : paragraphs.length === 0 ? (
      <p className="muted">Belum ada konten bantuan. Administrator platform dapat mengisinya melalui Pengaturan sistem &gt; Kontak &amp; tautan.</p>
    ) : paragraphs.map((line, index) => {
      if (line.startsWith("## ")) return <h2 key={index}>{line.slice(3)}</h2>;
      if (line.startsWith("# ")) return <h2 key={index}>{line.slice(2)}</h2>;
      return <p key={index}>{line}</p>;
    })}
    <h2>Hubungi kami</h2>
    {settings?.support_email && <p>Email: <a href={`mailto:${settings.support_email}`}>{settings.support_email}</a></p>}
    {settings?.support_phone && <p>Telepon: {settings.support_phone}</p>}
    {settings?.whatsapp && <p>WhatsApp: {settings.whatsapp}</p>}
    {settings?.business_address && <p>Alamat: {settings.business_address}</p>}
    {!settings?.support_email && !settings?.support_phone && !settings?.whatsapp && <p className="muted">Kontak dukungan belum dikonfigurasi.</p>}
  </article></main>;
}
