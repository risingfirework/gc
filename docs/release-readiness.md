# Bukti kesiapan peluncuran

Tanggal pemeriksaan terakhir: 21 September 2026.

## Gerbang otomatis yang lulus

- Backend: `go test -count=1 ./...`.
- Migrasi dan repository PostgreSQL: `go test -count=1 -tags integration ./internal/repository/postgres/ -v`.
- Pengacakan soal: urutan soal, pilihan, snapshot peserta, serta fallback snapshot parsial teruji.
- Xendit: pembuatan Payment Session, refund, autentikasi webhook, dan parsing event teruji dengan fake server.
- Security Go: `govulncheck` memakai Go 1.26.10 menghasilkan **0 reachable vulnerabilities**.
- Web: `npm audit --omit=dev --audit-level=moderate`, lint, typecheck, dan production build lulus.
- SIMPKB: lockfile reproducible, `npm audit` 0 vulnerability, `node --check server.js`, serta build image lulus. Runtime Chromium sehat, berjalan sebagai user `node` non-root, dan menolak NIK/body/route invalid dengan HTTP 400/413/404.
- Mobile: `flutter pub get`, `flutter analyze`, dan `flutter test` lulus memakai Flutter 3.47.5/Dart 3.13.4 (versi yang dipin di CI). Menu guru aktif: kelola paket, ujian, bank soal pilihan ganda, pemantauan peserta CBT (lanjutkan/reset perangkat, publish pembahasan), serta akses CBT guru (status, paket, checkout QRIS, pengajuan pembayaran manual, riwayat verifikasi). Pusat notifikasi (badge belum dibaca, tandai dibaca/semua, tautan) tersedia untuk seluruh peran lewat lonceng di AppBar. Layar pesanan dapat mengunduh faktur PDF (dialog berbagi/simpan). Menu operator sekolah kini fungsional (bukan baca-saja): CRUD tahun ajaran + set aktif, kelas, mapel, keanggotaan kelas (siswa/guru), anggota sekolah (cari/filter/suspend-aktifkan), checklist onboarding, branding sekolah (nama/slug/warna, mode bank soal tenant, domain kustom), dan log audit. e-Rapor tersedia di Android (periode, generate kartu per kelas, isi nilai/predikat/deskripsi, persetujuan guru-kepsek, terbitkan dokumen) begitu pula impor massal siswa/guru lewat CSV dengan validasi server. Verifikasi guru (status + sanggahan gambar KTP/SIMPKB), unggah gambar soal (via media), dan rekap laporan sekolah (nilai rapor per periode + hasil CBT) juga aktif. Dashboard staf memakai bottom-nav konsisten (Sekolah/Guru/Admin/Akun) seperti web; peran owner/admin/finance mendapat tab **Admin Platform** (ringkasan pengguna/paket/transaksi, verifikasi pendaftaran guru, verifikasi pembayaran akses CBT, langganan & status sekolah tenant). Ekspor laporan Excel tetap lewat web.
- Pendaftaran sekolah mandiri (self-service): endpoint publik `POST /api/v1/school-registration` (rate-limited) membuat akun pengelola (role teacher, verifikasi guru otomatis pending) + sekolah berstatus `pending` dalam satu transaksi; sekolah pending belum bisa diakses sampai disetujui admin. Web punya halaman `/daftar-sekolah`, tautan di beranda marketing + form login, panel admin Setujui/Tolak, dan menu sidebar **Kelola Sekolah** terpisah (grup Sekolah) dengan antrean pending, detail pendaftar, serta tombol **+ Tambah Sekolah** untuk pelanggan jalur sales; **Langganan Sekolah** khusus paket/invoice. Migrasi `000090_school_status_pending` menambahkan status tersebut.
- Langganan self-service B2C penuh: admin mengelola **katalog paket sekolah** (`school_packages` via migrasi `000091`: nama, harga, masa berlaku, batas siswa/guru; tiga contoh nonaktif ikut ter-seed). Operator sekolah yang sudah disetujui membuka halaman **/sekolah/langganan** untuk melihat status (paket, jatuh tempo, pemakaian siswa/guru), membeli/memperpanjang paket — order `school_orders` berinvoice `SCH-` dibuat lalu dibayar via gateway aktif (**Xendit Payment Sessions** atau **Duitku POP**, mengikuti pengaturan admin) — dan riwayat pembelian. Callback `/webhooks/payment` merutekan prefix `SCH-` ke `SchoolBillingService`: saat lunas, langganan langsung di-upsert (perpanjangan dihitung dari sisa masa aktif), tercatat di `school_subscription_events` + audit `school_subscription_purchased`, idempoten via `school_order_events`. Diverifikasi end-to-end lokal terhadap Duitku tiruan (checkout → callback → aktif 365 hari).
- Modul sekolah harian (web): **Absensi siswa** `/sekolah/absensi` (migrasi `000092` student_attendance; harian hadir/sakit/izin/alpa + catatan, rekap rentang tanggal; boleh mencatat: operator, kepala sekolah, guru penugasan kelas), **Jurnal mengajar** (migrasi `000093` teaching_journals; guru mencatat materi/kegiatan/catatan per pertemuan untuk penugasan kelas-mapel-nya, rekap operator di `/sekolah/jurnal`, menu panel guru), **Jadwal KBM** (migrasi `000094` lesson_schedules; editor slot hari x jam ke- per kelas di `/sekolah/jadwal` dengan penolakan tumpang tindih intra-kelas dan bentrok jam guru lintas kelas (409), grid mingguan + menu "Jadwal Mengajar" guru), **Absensi guru** (migrasi `000095` teacher_attendance; pencatatan harian & rekap per periode oleh operator/kepala sekolah di `/sekolah/absensi-guru`). Semua aksi tercatat di audit log tenant. Paritas Android untuk modul ini belum dikerjakan (terjadwal).
- Android release: Gradle hanya menandatangani release bila `key.properties` tersedia; workflow manual memvalidasi input dan secret, lalu membangun AAB bertanda tangan tanpa menyimpan keystore di repository.
- Image backend dan web berhasil dibangun. Binary backend terbukti memakai Go 1.26.10.
- Runtime image web mengembalikan HTTP 200 dan CSP nonce, `strict-dynamic`, `frame-ancestors 'none'`, `DENY`, serta `nosniff`.
- `docker compose ... config --quiet` dan sintaks `scripts/preflight-production.sh` lulus.
- Workflow deployment produksi berjalan manual melalui GitHub Environment `production`; push ke `main` tidak melakukan deploy otomatis.
- Workflow deployment mengambil dan menjalankan commit SHA yang disetujui, bukan `main` terbaru setelah approval.
- Seluruh workflow YAML dapat diparse dan skrip preflight/backup/restore/bootstrap lulus ShellCheck.
- Preflight terbukti fail-closed: konfigurasi contoh ditolak karena domain placeholder.

## Gerbang wajib sebelum keputusan GO

Item berikut memerlukan infrastruktur/kredensial milik operator dan tidak dapat digantikan
oleh nilai palsu dalam repository:

- [ ] Isi identitas badan usaha/operator dan minta peninjauan legal atas Syarat Penggunaan serta Kebijakan Privasi.
- [ ] Pasang domain, DNS, sertifikat TLS nyata, seluruh secret production, SMTP, dan Sentry.
- [ ] Jalankan `sh scripts/preflight-production.sh` sampai seluruh pemeriksaan PASS.
- [ ] Jalankan satu pembayaran sukses, gagal/kedaluwarsa, webhook terlambat/duplikat, dan refund di Xendit test mode.
- [ ] Verifikasi token webhook yang dikonfigurasi di dashboard Xendit sama dengan secret deployment.
- [ ] Bangun dan tanda tangani Android App Bundle/APK dengan upload keystore production serta API URL nyata.
- [ ] Uji pemeriksaan SIMPKB end-to-end terhadap akun/situs yang sah; selector dan perilaku portal eksternal dapat berubah.
- [ ] Jalankan load test di staging setara produksi dan penuhi threshold p95/error pada README.
- [ ] Lakukan backup lalu restore drill ke database terpisah, dan catat waktu pemulihan.
- [ ] Jalankan `LIVE_CHECK=1 sh scripts/preflight-production.sh` setelah deploy staging.
- [ ] Uji perjalanan siswa dan guru: daftar, verifikasi, beli paket, mulai ujian, autosave, submit, hasil, dan pembahasan.

Status rilis saat dokumen ini dibuat: **CONDITIONAL NO-GO**. Kode dan gerbang otomatis
utama sudah lulus, tetapi peluncuran publik baru boleh berstatus GO setelah semua kotak di
atas ditandai selesai dengan bukti dari environment production/staging.
