# Prosedur validasi sebelum publik

Dokumen ini menghasilkan bukti yang harus dilampirkan pada keputusan GO. Gunakan akun dan
environment **test/staging**; jangan menyalin secret ke tiket, chat, log, atau repository.

## 1. Xendit test mode

1. Isi Xendit test secret key dan webhook verification token pada secret staging.
2. Atur callback dashboard ke `https://STAGING_DOMAIN/api/v1/webhooks/payment`.
3. Buat transaksi baru dari akun siswa dan simpan ID transaksi internal, `reference_id`,
   `payment_session_id`, serta `payment_request_id`.
4. Jalankan skenario berhasil, gagal, kedaluwarsa, webhook yang dikirim ulang, dan refund.
5. Untuk setiap skenario, cocokkan status database, dashboard Xendit, lisensi paket, dan audit log.
6. Webhook duplikat wajib menghasilkan status akhir yang sama tanpa lisensi atau refund ganda.
7. Refund awal boleh berstatus `refund_pending`; status akhir hanya berubah dari webhook
   `refund.succeeded` atau `refund.failed`.

Bukti minimum: timestamp UTC, ID internal/provider, status HTTP callback, status sebelum/sesudah,
dan screenshot dashboard yang sudah menyamarkan data pribadi. Jangan mengaktifkan live key sebelum
seluruh skenario lulus.

## 2. Smoke test staging

Siapkan environment staging terpisah dari production. Gunakan
`.env.staging.example` sebagai template, secret pada `secrets/staging/`, dan
sertifikat untuk domain staging. Jangan menggunakan database, Redis, secret, atau
Xendit live key production.

```bash
ENV_FILE=.env.staging LIVE_CHECK=1 sh scripts/preflight-production.sh
```

Perintah memeriksa secret/TLS/Compose, halaman utama, privasi, syarat penggunaan, katalog API,
HSTS, dan CSP. Simpan output terminal sebagai artefak release.

## 3. Load test bertahap

Jalankan dari mesin terpisah dan mulai dari 100 VU. Hentikan eskalasi bila error rate mencapai
0,1%, p95 mencapai 150 ms, database/Redis mengalami saturation, atau autosave gagal.

```bash
k6 run -e BASE_URL=https://STAGING_DOMAIN/api/v1 -e MAX_VUS=100 scripts/load-test.js
k6 run -e BASE_URL=https://STAGING_DOMAIN/api/v1 -e MAX_VUS=1000 scripts/load-test.js
k6 run -e BASE_URL=https://STAGING_DOMAIN/api/v1 -e MAX_VUS=5000 scripts/load-test.js
k6 run -e BASE_URL=https://STAGING_DOMAIN/api/v1 -e MAX_VUS=20000 scripts/load-test.js
```

Simpan ringkasan K6, dashboard CPU/RAM, pool PostgreSQL, Redis latency/eviction, p95/p99, dan error
rate. Angka 20.000 hanya dinyatakan lulus bila staging mempunyai kapasitas setara produksi.

## 4. Backup dan restore drill

1. Jalankan `scripts/backup-db.sh` dan pastikan dump serta SHA-256 berada di object storage.
2. Buat database recovery baru dan kosong; jangan memakai URL production.
3. Jalankan `scripts/restore-db.sh` dengan guard `RESTORE_CONFIRM=restore-to-new-empty-database`.
4. Jalankan smoke test login, mulai ujian, autosave, submit, hasil, serta rekonsiliasi transaksi.
5. Catat waktu backup, ukuran, waktu restore, RPO aktual, RTO aktual, dan orang yang menyetujui.

## 5. Android signed release

Tambahkan empat secret pada GitHub Environment `production`:

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_STORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Jalankan workflow **Mobile signed release**, masukkan URL API produksi, version name, dan version
code. Workflow menolak secret kosong, menjalankan analyze/test, membuat AAB bertanda tangan, dan
menyimpan artefak selama 14 hari. Upload ke Play Console internal testing sebelum production.

## 6. UAT e-Rapor bersama sekolah

Gunakan staging terpisah, data uji yang disetujui sekolah, dan akun operator, guru,
kepala sekolah, serta siswa yang benar-benar masuk melalui aplikasi. Catat versi
aplikasi, tanggal, peran penguji, hasil setiap skenario, dan persetujuan sekolah.
Jangan menyimpan nilai atau identitas siswa asli pada bukti publik.

1. Operator membuat periode, memilih kelas, dan membuat rapor siswa aktif; ulangi
   pembuatan dan pastikan tidak ada rapor ganda.
2. Pindahkan siswa ke kelas lain, ulangi pembuatan, dan pastikan rapor periode yang
   sama tetap pada kelas lama.
3. Guru mengisi nilai mata pelajaran yang ditugaskan; pastikan akses lintas kelas
   atau mata pelajaran ditolak. Siswa hanya dapat membaca rapornya sendiri.
4. Kepala sekolah menyetujui rapor, operator atau kepala sekolah menerbitkan PDF,
   lalu periksa hasilnya.
5. Operator dan kepala sekolah memfilter rekap e-Rapor berdasarkan periode, kelas,
   mata pelajaran, dan guru; unduh Excel dan cocokkan jumlah serta rata-ratanya.
6. Catat kendala dan mintakan persetujuan peserta sekolah. Simulasi teknis dengan
   akun palsu atau autentikasi tiruan bukan pengganti UAT ini.

## 7. UAT CBT bersama sekolah

Gunakan staging dan peserta sekolah yang sama, serta sekolah kedua untuk memeriksa
isolasi data. Catat hasil tanpa menyertakan identitas atau nilai asli pada bukti publik.

1. Siswa mengikuti CBT melalui web sebagai mandiri dan memastikan hasilnya tidak
   masuk laporan sekolah. Ulangi dengan memilih sekolah yang memiliki keanggotaan
   siswa aktif dan pastikan hasil hanya muncul di sekolah yang dipilih.
2. Mulai CBT, pindahkan siswa ke kelas lain, lalu selesaikan ujian. Pastikan laporan
   tetap menampilkan kelas saat ujian dimulai; siswa tanpa kelas ditampilkan sebagai
   belum ditempatkan.
3. Uji melanjutkan ujian dan penolakan perubahan pilihan sekolah saat ujian masih
   berlangsung. Pastikan sekolah yang tidak memiliki keanggotaan siswa aktif tidak
   dapat dipilih.
4. Operator dan kepala sekolah memfilter laporan CBT dan mengunduh Excel. Cocokkan
   jumlah attempt yang disubmit dan rata-rata per ujian, kelas, mata pelajaran,
   pembuat paket, dan bulan mulai UTC. Pastikan laporan e-Rapor tetap terpisah.
5. Ulangi skenario pada aplikasi mobile dan pastikan token, pilihan mandiri/sekolah,
   serta resume attempt dikirim sesuai konteks yang dipilih.
6. Catat kendala dan persetujuan peserta sekolah. Simulasi teknis bukan UAT nyata.

## 8. Keputusan GO

GO hanya dapat diberikan bila preflight dan seluruh skenario di atas lulus, backup dapat dipulihkan,
alert test diterima petugas on-call, pemilik bisnis menyetujui dokumen legal, dan rollback image
lama masih tersedia.
