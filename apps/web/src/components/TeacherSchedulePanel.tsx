"use client";

import { useEffect, useState } from "react";
import { api, LessonSlot } from "@/services/api";

const dayNames = ["", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"];

// TeacherSchedulePanel merender jadwal mengajar mingguan guru yang login.
export default function TeacherSchedulePanel() {
  const [slots, setSlots] = useState<LessonSlot[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api.mySchedule().then((items) => { if (active) setSlots(items); })
      .catch((reason) => { if (active) setError(reason instanceof Error ? reason.message : "Jadwal gagal dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  if (loading) return <div className="card">Memuat jadwal...</div>;
  if (error) return <div className="card error-state" role="alert">{error}</div>;

  const byDay = new Map<number, LessonSlot[]>();
  for (const slot of slots) {
    const list = byDay.get(slot.day_of_week) ?? [];
    list.push(slot);
    byDay.set(slot.day_of_week, list);
  }

  return <div className="admin-view">
    <div className="admin-view-header"><div><p className="eyebrow">Jadwal KBM</p><h2>Jadwal mengajarku</h2>
      <p className="muted">Slot yang dijadwalkan operator untukmu. Hubungi operator bila ada yang kurang tepat.</p></div></div>
    {slots.length === 0 ? <div className="card empty-state"><h2>Belum ada jadwal</h2><p className="muted">Operator sekolah belum menyusun jadwal yang memuat namamu.</p></div> : (
      <div style={{ display: "grid", gap: 12, gridTemplateColumns: "repeat(auto-fill, minmax(260px, 1fr))" }}>
        {[...byDay.entries()].sort((a, b) => a[0] - b[0]).map(([day, items]) => (
          <section className="card" key={day} style={{ marginTop: 0 }}>
            <h3 style={{ marginTop: 0 }}>{dayNames[day]}</h3>
            {items.map((item) => <p key={item.id} style={{ margin: "8px 0" }}>
              <b>Jam {item.period_start}{item.period_count > 1 ? `–${item.period_start + item.period_count - 1}` : ""}</b> · {item.subject_name}<br />
              <span className="muted">{item.class_name}{item.room ? ` · Ruang ${item.room}` : ""}{item.note ? ` · ${item.note}` : ""}</span>
            </p>)}
          </section>
        ))}
      </div>
    )}
  </div>;
}
