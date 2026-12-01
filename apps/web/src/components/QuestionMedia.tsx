"use client";

import Image from "next/image";
import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import type { CSSProperties, PointerEvent as ReactPointerEvent } from "react";
import { createPortal } from "react-dom";

type Props = {
  image?: string;
  audio?: string;
  video?: string;
  alt: string;
};

const MIN_SCALE = 1;
const MAX_SCALE = 4;
const subscribeNoop = () => () => {};

// QuestionMedia menampilkan media soal yang tersimpan di server maupun tautan
// eksternal. Gambar memakai optimasi Next.js, sedangkan audio/video diputar
// langsung oleh browser. Klik gambar membuka viewer dengan zoom in/out.
export default function QuestionMedia({ image, audio, video, alt }: Props) {
  // Portal hanya boleh dibuat di klien; server snapshot selalu false.
  const mounted = useSyncExternalStore(subscribeNoop, () => true, () => false);
  const [open, setOpen] = useState(false);
  const [scale, setScale] = useState(MIN_SCALE);
  const [offset, setOffset] = useState({ x: 0, y: 0 });
  const drag = useRef<{ x: number; y: number; left: number; top: number } | null>(null);

  const changeScale = useCallback((next: number) => {
    setScale(Math.min(MAX_SCALE, Math.max(MIN_SCALE, Math.round(next * 10) / 10)));
  }, []);
  const resetView = useCallback(() => {
    setScale(MIN_SCALE);
    setOffset({ x: 0, y: 0 });
  }, []);
  const closeViewer = useCallback(() => setOpen(false), []);
  const openViewer = () => { resetView(); setOpen(true); };

  useEffect(() => {
    if (!open) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") closeViewer();
      else if (event.key === "+" || event.key === "=") changeScale(scale + 0.2);
      else if (event.key === "-" || event.key === "_") changeScale(scale - 0.2);
      else if (event.key === "0") resetView();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [open, scale, changeScale, closeViewer, resetView]);

  const onPointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (scale <= MIN_SCALE) return;
    drag.current = { x: event.clientX, y: event.clientY, left: offset.x, top: offset.y };
    event.currentTarget.setPointerCapture(event.pointerId);
  };
  const onPointerMove = (event: ReactPointerEvent<HTMLDivElement>) => {
    const start = drag.current;
    if (!start) return;
    setOffset({ x: start.left + event.clientX - start.x, y: start.top + event.clientY - start.y });
  };
  const onPointerUp = (event: ReactPointerEvent<HTMLDivElement>) => {
    drag.current = null;
    if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
  };

  return (
    <>
      {image ? <Image
        className="question-media"
        src={image}
        alt={alt}
        width={800}
        height={500}
        unoptimized
        loading="eager"
        title="Klik untuk memperbesar"
        role="button"
        tabIndex={0}
        aria-label={`Perbesar gambar: ${alt}`}
        style={{ cursor: "zoom-in" }}
        onClick={(event) => { event.stopPropagation(); openViewer(); }}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            event.stopPropagation();
            openViewer();
          }
        }}
      /> : null}
      {audio ? <audio className="question-media" controls preload="metadata" src={audio} aria-label={`Audio ${alt}`}/> : null}
      {video ? <video className="question-media" controls preload="metadata" src={video} aria-label={`Video ${alt}`}/> : null}
      {mounted && open && image ? createPortal(
        <div
          role="dialog"
          aria-modal="true"
          aria-label={`Gambar soal: ${alt}`}
          onClick={closeViewer}
          style={{ position: "fixed", inset: 0, zIndex: 300, background: "rgba(4,10,20,.92)", display: "grid", placeItems: "center", padding: 24, touchAction: "none" }}
        >
          <div
            onClick={(event) => event.stopPropagation()}
            onWheel={(event) => changeScale(scale + (event.deltaY < 0 ? 0.2 : -0.2))}
            onPointerDown={onPointerDown}
            onPointerMove={onPointerMove}
            onPointerUp={onPointerUp}
            onPointerCancel={onPointerUp}
            style={{ position: "relative", width: "min(100%, 1400px)", height: "min(100%, 900px)", cursor: scale > MIN_SCALE ? "grab" : "default", touchAction: "none" }}
          >
            <div style={{ position: "relative", width: "100%", height: "100%", transform: `translate(${offset.x}px, ${offset.y}px) scale(${scale})`, transformOrigin: "center center" }}>
              <Image src={image} alt={alt} fill unoptimized sizes="100vw" style={{ objectFit: "contain" }}/>
            </div>
          </div>
          <button
            type="button"
            aria-label="Tutup gambar"
            onClick={(event) => { event.stopPropagation(); closeViewer(); }}
            style={{ position: "absolute", top: 16, right: 20, zIndex: 1, padding: "8px 14px", borderRadius: 10, border: "1px solid rgba(255,255,255,.3)", background: "rgba(10,19,36,.9)", color: "#fff", cursor: "pointer" }}
          >✕ Tutup</button>
          <div
            onClick={(event) => event.stopPropagation()}
            style={{ position: "absolute", bottom: 20, left: "50%", transform: "translateX(-50%)", display: "flex", alignItems: "center", gap: 10, padding: "8px 12px", borderRadius: 999, background: "rgba(10,19,36,.95)", border: "1px solid rgba(255,255,255,.2)", color: "#fff" }}
          >
            <button type="button" aria-label="Perkecil" disabled={scale <= MIN_SCALE} onClick={() => changeScale(scale - 0.2)} style={controlButton}>−</button>
            <span style={{ minWidth: 52, textAlign: "center", fontSize: 12 }}>{Math.round(scale * 100)}%</span>
            <button type="button" aria-label="Perbesar" disabled={scale >= MAX_SCALE} onClick={() => changeScale(scale + 0.2)} style={controlButton}>+</button>
            <button type="button" onClick={resetView} style={{ ...controlButton, padding: "6px 12px" }}>Reset</button>
          </div>
        </div>,
        document.body,
      ) : null}
    </>
  );
}

const controlButton: CSSProperties = {
  width: 34,
  height: 34,
  display: "grid",
  placeItems: "center",
  borderRadius: 999,
  border: "1px solid rgba(255,255,255,.25)",
  background: "rgba(255,255,255,.08)",
  color: "#fff",
  fontSize: 16,
  cursor: "pointer",
};
