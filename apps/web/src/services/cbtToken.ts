// Token CBT adalah kode rahasia bersama. Simpan hanya untuk tab yang sedang
// dipakai agar tidak ikut tercatat di URL, riwayat browser, atau Referer.
const TOKEN_KEY_PREFIX = "tka:cbt:token:";
const SCHOOL_KEY_PREFIX = "tka:cbt:school:";

function normalizeToken(token: string) {
  return token.trim().toUpperCase();
}

export function rememberCBTToken(examID: string, token: string) {
  if (typeof window === "undefined") return;
  const normalized = normalizeToken(token);
  try {
    if (normalized) window.sessionStorage.setItem(TOKEN_KEY_PREFIX + examID, normalized);
    else window.sessionStorage.removeItem(TOKEN_KEY_PREFIX + examID);
  } catch {
    // sessionStorage bisa diblokir; pengguna tetap bisa memasukkan token manual.
  }
}

export function readCBTToken(examID: string) {
  if (typeof window === "undefined") return "";
  try {
    return normalizeToken(window.sessionStorage.getItem(TOKEN_KEY_PREFIX + examID) ?? "");
  } catch {
    return "";
  }
}

export function forgetCBTToken(examID: string) {
  if (typeof window === "undefined") return;
  try {
    window.sessionStorage.removeItem(TOKEN_KEY_PREFIX + examID);
  } catch {
    // abaikan
  }
}

export function readCBTSchool(examID: string): string | null {
  if (typeof window === "undefined") return null;
  try { return window.sessionStorage.getItem(SCHOOL_KEY_PREFIX + examID); } catch { return null; }
}

export function rememberCBTSchool(examID: string, choice: string) {
  if (typeof window === "undefined") return;
  try { window.sessionStorage.setItem(SCHOOL_KEY_PREFIX + examID, choice); } catch { /* selection is retained in component state */ }
}

export function forgetCBTSchool(examID: string) {
  if (typeof window === "undefined") return;
  try { window.sessionStorage.removeItem(SCHOOL_KEY_PREFIX + examID); } catch { /* nothing to clear */ }
}

// Tautan lama sempat memakai /cbt/{id}?token=... . Baca tanpa mengubah URL
// agar bisa dipakai saat inisialisasi state, lalu bersihkan di effect.
export function readLegacyCBTToken() {
  if (typeof window === "undefined") return "";
  try {
    return normalizeToken(new URL(window.location.href).searchParams.get("token") ?? "");
  } catch {
    return "";
  }
}

export function consumeLegacyCBTToken() {
  if (typeof window === "undefined") return "";
  try {
    const url = new URL(window.location.href);
    if (!url.searchParams.has("token")) return "";
    const token = normalizeToken(url.searchParams.get("token") ?? "");
    url.searchParams.delete("token");
    window.history.replaceState(window.history.state, "", `${url.pathname}${url.search}${url.hash}`);
    return token;
  } catch {
    return "";
  }
}
