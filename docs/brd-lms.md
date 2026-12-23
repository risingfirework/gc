# Business Requirements Document (BRD)
## Platform LMS, Bank Soal, dan CBT

| Informasi | Nilai |
|---|---|
| Nama produk | SIAP SIAP LMS |
| Versi dokumen | 1.0 |
| Tanggal | 6 Desember 2026 |
| Status | Draft untuk validasi bisnis |
| Model bisnis | B2C dan B2B2C |
| Pemilik produk | Platform TKA |

## 1. Ringkasan Eksekutif

SIAP SIAP LMS adalah platform pembelajaran digital yang menyediakan katalog paket soal,
bank soal, ujian Computer Based Test (CBT), pembayaran, penilaian, laporan, dan
manajemen pengguna.

Produk saat ini berfokus pada model B2C: siswa membeli atau mengakses paket soal,
sedangkan guru membuat, menerbitkan, dan menyelenggarakan ujian. Arah pengembangan
berikutnya adalah B2B2C melalui LMS untuk sekolah, yayasan, lembaga pendidikan, dan
instansi. Setiap instansi dapat menggunakan branding sendiri melalui fitur
white-label, tanpa membuat fork source code.

BRD ini menjadi acuan bisnis untuk:

- menyepakati sasaran produk;
- menentukan ruang lingkup pengembangan;
- menyusun prioritas roadmap;
- menentukan kebutuhan tenant dan white-label;
- menyusun kriteria penerimaan dan ukuran keberhasilan.

## 2. Latar Belakang dan Masalah Bisnis

Sekolah dan lembaga pendidikan membutuhkan satu platform untuk mengelola guru,
siswa, materi latihan, ujian, CBT, hasil, dan aktivitas pembelajaran. Dalam banyak
kasus, kebutuhan tersebut masih tersebar di beberapa aplikasi atau dilakukan
secara manual.

Masalah yang hendak diselesaikan:

1. Guru kesulitan membuat dan mengelola bank soal secara terstruktur.
2. Siswa membutuhkan akses latihan dan ujian yang mudah dari web maupun perangkat
   mobile.
3. Sekolah membutuhkan laporan hasil belajar per siswa, kelas, mata pelajaran, dan
   periode.
4. Pengelola membutuhkan kontrol akses, kapasitas, pembayaran, dan audit aktivitas.
5. Instansi ingin menggunakan nama, logo, domain, dan identitas visual sendiri.
6. Pemilik platform membutuhkan model bisnis yang dapat melayani pengguna individu
   sekaligus banyak instansi tanpa memelihara banyak fork aplikasi.

## 3. Visi Produk

Menjadi platform LMS dan CBT yang aman, mudah digunakan, dapat dikonfigurasi untuk
berbagai instansi, dan mampu melayani model B2C maupun B2B2C secara berkelanjutan.

## 4. Sasaran Bisnis

### 4.1 Sasaran utama

- Meningkatkan jumlah siswa dan guru yang aktif menggunakan platform.
- Menghasilkan pendapatan dari penjualan paket, akses CBT, langganan instansi, dan
  layanan enterprise.
- Memungkinkan satu instansi mengelola guru dan siswa secara mandiri.
- Mengurangi biaya implementasi white-label melalui konfigurasi tenant.
- Menjaga isolasi data antar instansi.

### 4.2 Sasaran tahap awal B2B

- Mendapatkan 1-2 instansi pilot.
- Menyediakan onboarding instansi tanpa perubahan source code khusus.
- Menyediakan branding dasar, subdomain, admin instansi, dan laporan.
- Memvalidasi kesediaan membayar sebelum membangun integrasi enterprise yang mahal.

## 5. Model Bisnis

### 5.1 B2C

| Pelaku | Nilai |
|---|---|
| Siswa | Membeli atau menggunakan paket soal dan mengikuti ujian |
| Guru | Membuat, menjual, atau menyelenggarakan paket ujian |
| Platform | Menyediakan katalog, pembayaran, lisensi, dan infrastruktur |

### 5.2 B2B2C

| Pelaku | Nilai |
|---|---|
| Instansi | Membeli atau berlangganan LMS untuk komunitasnya |
| Admin instansi | Mengelola guru, siswa, kelas, paket, dan laporan |
| Guru instansi | Membuat materi dan ujian untuk siswa instansi |
| Siswa instansi | Mengikuti pembelajaran dan CBT |
| Platform | Menyediakan software, support, keamanan, dan billing |

### 5.3 Paket komersial yang direncanakan

- Starter: jumlah siswa dan guru terbatas, branding dasar, subdomain platform.
- Professional: kapasitas lebih besar, custom domain, laporan lengkap, dan support
  prioritas.
- Enterprise: dedicated database atau deployment, SSO, integrasi, SLA, dan support
  khusus.
- Add-on: kapasitas siswa, penyimpanan media, custom domain, migrasi data, dan
  integrasi.

## 6. Pemangku Kepentingan

| Pemangku kepentingan | Tanggung jawab/kepentingan |
|---|---|
| Pemilik platform | Strategi, pendapatan, risiko, dan roadmap |
| Admin platform | Operasional global, billing, dukungan, dan moderasi |
| Admin instansi | Konfigurasi organisasi, pengguna, kelas, dan laporan |
| Guru | Materi, bank soal, ujian, dan pemantauan peserta |
| Siswa | Belajar, mengerjakan ujian, dan melihat hasil |
| Finance | Rekonsiliasi pembayaran, komisi, refund, dan pencairan |
| Support | Onboarding, bantuan pengguna, dan penanganan insiden |
| Instansi pilot | Validasi kebutuhan dan penerimaan produk |

## 7. Persona dan Role

### 7.1 Role platform

- **Platform owner**: mengelola seluruh platform dan tenant.
- **Platform admin/support**: mengelola konfigurasi, pengguna, tiket, dan moderasi.
- **Finance**: mengelola transaksi, refund, komisi, dan pencairan.

### 7.2 Role tenant

- **Organization owner**: pemilik akun instansi dan kontrak.
- **Organization admin**: mengelola pengguna, kelas, branding, kebijakan, dan
  laporan instansi.
- **Teacher**: membuat materi, bank soal, ujian, serta memantau hasil.
- **Student**: mengikuti pembelajaran, mengerjakan ujian, dan melihat hasil.

Satu pengguna dapat memiliki membership pada lebih dari satu instansi. Hak akses
ditentukan oleh membership dan tenant aktif, bukan hanya oleh role global.

## 8. Ruang Lingkup Produk

### 8.1 Ruang lingkup tahap berjalan

- Registrasi, login, profil, dan pengelolaan akses.
- Katalog paket soal.
- Pembuatan paket, ujian, dan bank soal oleh guru.
- CBT berbasis token dan jadwal.
- Timer server-side dan submit otomatis.
- Autosave jawaban dan pemulihan setelah koneksi terganggu.
- Penilaian otomatis dan hasil ujian.
- Pembayaran gateway dan riwayat pesanan.
- Akses CBT berbayar dengan batas masa berlaku dan kapasitas.
- Panel admin, guru, siswa, finance, dan affiliate.

### 8.2 Ruang lingkup pengembangan B2B

- Tenant atau organization.
- Membership pengguna pada tenant.
- Admin instansi.
- Kelas, rombel, tahun ajaran, dan mata pelajaran.
- Branding white-label.
- Subdomain dan custom domain.
- Laporan per instansi, kelas, guru, dan siswa.
- Paket langganan instansi dan pembatasan kapasitas.
- Audit log dan pengelolaan data tenant.
- Export dan import data institusi.
- Provisioning dan onboarding tenant.

### 8.3 Di luar ruang lingkup tahap awal

- Payroll guru.
- Akuntansi penuh instansi.
- Marketplace perangkat keras.
- Video conference native.
- Integrasi seluruh sistem pemerintah sebelum kebutuhan pilot tervalidasi.
- Dedicated deployment untuk seluruh tenant.
- Fork source code per instansi.

## 9. Kebutuhan Fungsional

### FR-01. Autentikasi dan akun

- Sistem harus menyediakan login email/password.
- Sistem dapat menyediakan login Google/OAuth sesuai konfigurasi.
- Sistem harus membedakan role platform dan role tenant.
- Sistem harus mendukung pemulihan password dan pengelolaan sesi.
- Sistem harus dapat membatasi perangkat aktif sesuai kebijakan platform.

### FR-02. Tenant dan membership

- Platform admin dapat membuat, mengaktifkan, menangguhkan, dan mengarsipkan tenant. Tenant nonaktif menolak seluruh akses area sekolah, penyertaan di daftar sekolah pengguna, dan branding portal; reaktivasi eksplisit mengembalikan akses. Perubahan status dicatat pada audit sekolah.
- Admin instansi dapat mengundang guru dan siswa.
- Pengguna dapat memiliki membership pada beberapa tenant.
- Pengguna dapat memilih tenant aktif jika memiliki lebih dari satu membership.
- Semua resource tenant harus memiliki tenant context yang tervalidasi di backend.
- Pengguna tidak boleh membaca atau mengubah resource tenant lain.

### FR-03. White-label

- Pada lingkup branding dasar, operator sekolah dapat mengatur nama sekolah, logo, dan
  warna utama. Logo menggunakan media yang diunggah ke platform.
- Admin instansi dapat mengatur nama platform, logo, favicon, warna, kontak, dan
  halaman bantuan.
- Sistem harus mendukung subdomain tenant.
- Sistem harus dapat dikembangkan untuk custom domain.
- Branding tenant harus tampil pada halaman login, dashboard, email, dan laporan
  sesuai paket. Ekspor Excel rekap e-Rapor dan CBT memakai kop nama sekolah
  dengan warna utama sebagai judul lembar.
- Platform owner dapat mengunci elemen branding yang bersifat wajib secara hukum.
  Saat terkunci, operator masih dapat mengubah nama dan slug, tetapi logo dan
  warna utama dipulihkan otomatis dan perubahan status kunci dicatat pada audit.

### FR-04. Manajemen pengguna dan kelas

- Admin instansi dapat membuat atau mengimpor siswa dan guru.
- Impor yang cocok dengan akun global hanya boleh menambahkan membership; profil global
  dan status membership yang sudah ada tidak boleh diubah otomatis.
- Jika email dan NISN pada satu baris impor cocok dengan akun yang berbeda, seluruh transaksi
  impor harus dibatalkan dan konflik identitas dilaporkan.
- Admin dapat membuat kelas/rombel dan tahun ajaran.
- Guru dapat ditugaskan ke kelas dan mata pelajaran.
- Siswa hanya dapat aktif pada satu kelas per tahun ajaran; penempatan ke kelas lain memindahkan status kelas sebelumnya dan mempertahankan riwayat.
- Guru dapat membaca e-Rapor kelas yang ditugaskan, termasuk nilai seluruh mata pelajaran, tetapi hanya dapat mengisi nilai untuk pasangan kelas dan mata pelajaran yang diampunya. Akses rapor lama mengikuti kelas yang tercatat pada rapor, termasuk setelah siswa berpindah.
- Operator membuat periode dan menjalankan pembuatan rapor per kelas secara manual untuk siswa dengan penempatan dan membership aktif. Rapor yang sudah ada pada periode yang sama tidak dibuat ulang, termasuk bila siswa berpindah kelas.
- Operator dan kepala sekolah mempertahankan akses sesuai perannya; siswa hanya dapat membaca rapornya sendiri. Keanggotaan sekolah harus aktif dan setiap peran aktif pengguna berlaku sesuai haknya.
- Sebelum migrasi `000082`, periksa data penempatan aktif ganda menggunakan query berikut dan selesaikan setiap konflik berdasarkan keputusan sekolah; migrasi menolak konflik, bukan mengubah riwayat secara otomatis:

  ```sql
  SELECT sc.school_id, sc.academic_year_id, cs.student_user_id, COUNT(*) AS active_classes
  FROM class_students cs JOIN school_classes sc ON sc.id = cs.class_id
  WHERE cs.status = 'active'
  GROUP BY sc.school_id, sc.academic_year_id, cs.student_user_id
  HAVING COUNT(*) > 1;
  ```
- Sistem harus menyediakan pencarian, filter, aktivasi, penangguhan, dan export.
- Operator dapat menangguhkan atau mengaktifkan kembali keanggotaan siswa dan guru
  pada sekolahnya; kepala sekolah dapat melihat daftar. Peran lain dan profil global
  tidak berubah. Pengaktifan kembali memeriksa kapasitas langganan secara atomik.
  Riwayat dan penempatan dipertahankan, dan CBT yang sudah berjalan tetap dapat
  dilanjutkan hingga selesai. Perubahan status dicatat dalam audit sekolah.

### FR-05. Materi dan bank soal

- Guru dapat membuat, mengubah, menghapus, dan menerbitkan paket.
- Paket dapat memiliki jenjang, mata pelajaran, kelas, harga, masa berlaku, dan
  status publikasi.
- Soal harus mendukung pilihan ganda, essay, kategori, media, pembahasan, dan
  metadata yang relevan.
- Admin instansi dapat menentukan apakah bank soal hanya terlihat di tenant atau
  dapat dipublikasikan ke katalog platform. Mode internal menandai paket baru
  milik guru sekolah tersebut sebagai `tenant`; paket semacam tidak tampil di
  katalog dan tidak dapat dibeli atau diklaim oleh pengguna di luar sekolah.

### FR-06. Ujian dan CBT

- Guru dapat membuat ujian dari bank soal.
- Ujian dapat memiliki jadwal, durasi, token, batas percobaan, dan kebijakan
  pembahasan.
- Siswa dapat memulai ujian setelah memenuhi aturan akses.
- Timer harus menggunakan waktu server.
- Sistem harus melakukan submit otomatis ketika waktu habis.
- Sistem harus mendukung kontrol anti-kecurangan yang dapat dikonfigurasi.
- Sistem harus mencatat peserta, status, waktu mulai, waktu selesai, dan hasil.

### FR-07. Jawaban dan ketahanan koneksi

- Jawaban harus disimpan secara otomatis selama ujian.
- Jawaban yang belum terkirim harus dipertahankan di perangkat.
- Sistem harus mencoba mengirim ulang jawaban setelah koneksi kembali.
- Backend harus memiliki jalur fallback jika cache sementara tidak tersedia.
- Sistem tidak boleh menghapus jawaban sementara sebelum proses submit berhasil atau
  sesi dinyatakan final.

### FR-08. Penilaian dan laporan

- Sistem harus menghitung nilai otomatis sesuai metode penilaian.
- Guru dapat melihat hasil peserta yang menjadi tanggung jawabnya.
- Admin instansi dapat melihat laporan per kelas, guru, mata pelajaran, dan periode.
- Rekap e-Rapor untuk operator dan kepala sekolah menampilkan jumlah serta rata-rata nilai yang sudah diisi, dikelompokkan berdasarkan periode, kelas, mata pelajaran, dan guru yang terakhir mengisi nilai. Rekap dapat difilter dan diekspor sebagai Excel.
- Laporan CBT institusi terpisah dari e-Rapor dan dapat difilter serta diekspor sebagai Excel. CBT mandiri tetap tersedia. Hasil hanya dibagikan ke sekolah yang dipilih siswa saat memulai ujian, setelah siswa bergabung; kelas dicatat saat mulai dan tidak berubah ketika siswa pindah. Hasil lama tanpa asal dan riwayat kelas yang pasti tidak dikelompokkan secara otomatis. Rekap menghitung attempt yang disubmit per bulan mulai UTC dan per ujian, kelas, mata pelajaran, serta pembuat paket. Pemilihan sekolah tersedia di web dan aplikasi mobile.
- Siswa dapat melihat hasil sesuai kebijakan publikasi.
- Laporan dapat diekspor dalam format yang disepakati.

### FR-09. Pembayaran dan billing

- Siswa dapat membeli paket melalui payment gateway yang dikonfigurasi.
- Sistem harus menerima status pembayaran melalui webhook yang idempoten.
- Transaksi pending yang melewati batas waktu harus tampil sebagai kedaluwarsa.
- Pembayaran yang masih aktif harus dapat dilanjutkan.
- Instansi dapat memiliki invoice atau langganan sesuai paket B2B.
- Platform dapat mengelola komisi, refund, dan pencairan.

### FR-10. Kapasitas CBT

- Paket CBT dapat menentukan masa berlaku.
- Paket CBT dapat menentukan jumlah siswa unik per hari.
- Paket CBT dapat menentukan total siswa unik selama masa aktif.
- Paket CBT dapat menentukan jumlah CBT aktif bersamaan.
- Paket CBT dapat menentukan batas pembuatan CBT per hari.
- Add-on dapat menambah kapasitas sesuai paket.
- Penggunaan kapasitas harus aman terhadap permintaan bersamaan.
- Pencatatan siswa unik dan pembuatan atau kelanjutan attempt CBT dilakukan dalam satu transaksi. Pilihan sekolah, perangkat, atau kapasitas yang ditolak tidak menambah penggunaan; attempt yang kedaluwarsa juga tidak menambah penggunaan.

### FR-10a. Langganan sekolah

- Admin platform mengatur nama paket, batas siswa aktif, batas guru aktif, dan waktu berakhir per sekolah secara manual; pembayaran B2B belum otomatis.
- Admin platform dapat menerbitkan satu invoice manual yang belum selesai untuk sekolah yang sudah memiliki paket. Invoice menyimpan snapshot paket, batas, masa berlaku, dan nominal. Invoice dapat ditandai lunas dengan referensi pembayaran atau dibatalkan dengan catatan; kedua status tersebut final dan dicatat pada audit sekolah.
- Sekolah tanpa paket tetap tanpa batas. Saat paket berakhir atau batas tercapai, data dan akses tetap tersedia, tetapi penambahan siswa atau guru yang menambah keanggotaan aktif ditolak.
- Batas diperiksa secara atomik pada penambahan anggota dan impor; impor yang melampaui batas dibatalkan seluruhnya. Perubahan paket dicatat pada audit sekolah.

### FR-11. Audit dan support

- Sistem harus mencatat perubahan penting pada pengguna, paket, ujian, pembayaran,
  dan permission.
- Platform admin dapat menelusuri tenant, aktor, waktu, resource, dan tindakan.
- Sistem harus menyediakan informasi error yang aman bagi pengguna dan detail teknis
  untuk log internal.

## 10. Kebutuhan Nonfungsional

### NFR-01. Keamanan

- Isolasi tenant harus diberlakukan di backend dan database query.
- Semua endpoint sensitif harus memvalidasi role, membership, dan ownership.
- Password, token, secret, dan bukti pembayaran tidak boleh masuk ke log biasa.
- Data sensitif harus ditransmisikan melalui HTTPS.
- Perubahan permission dan akses harus tercatat di audit log.
- Mutasi e-Rapor penting harus tercatat pada audit log tenant; nilai, absensi, catatan,
  komentar approval, dan token dokumen tidak disalin ke detail log.
- Sistem harus memiliki rate limiting untuk login, token CBT, pembayaran, dan endpoint
  yang rentan disalahgunakan.

### NFR-02. Kinerja dan kapasitas

- Target awal respons API kritis adalah p95 di bawah 150 ms pada kondisi stabil,
  tidak termasuk provider eksternal.
- Kapasitas resmi harus ditetapkan berdasarkan hasil load test, bukan perkiraan.
- Load test harus mencakup login, start ujian, autosave, timer, dan submit.
- Pengujian harus mengukur PostgreSQL, Redis, CPU, RAM, error rate, p95, dan p99.

### NFR-03. Ketersediaan dan pemulihan

- Sistem harus memiliki health check dan restart policy.
- Backup database dan media harus terjadwal.
- Restore drill harus dilakukan pada database recovery terpisah.
- Sistem harus memiliki prosedur rollback release.
- Target availability, RPO, dan RTO harus disepakati dalam paket enterprise.

### NFR-04. Skalabilitas

- API harus dapat dijalankan lebih dari satu instance jika kebutuhan meningkat.
- State ujian yang dibutuhkan lintas instance harus berada di storage bersama.
- File dan media harus menggunakan namespace tenant.
- Cache harus memiliki strategi invalidasi untuk konfigurasi branding dan konten.

### NFR-05. Maintainability

- Semua tenant harus menggunakan satu codebase utama.
- Kebutuhan khusus tenant harus menggunakan konfigurasi, feature flag, atau modul,
  bukan fork source code.
- Migrasi database harus dapat dijalankan secara repeatable.
- Perubahan kritis harus memiliki test otomatis dan observability.

### NFR-06. Usability

- Siswa dapat memulai dan menyelesaikan ujian melalui web mobile.
- Guru dapat membuat bank soal tanpa pengetahuan teknis.
- Admin instansi dapat melakukan onboarding tanpa bantuan teknis untuk tugas dasar.
- Status pembayaran, kapasitas, dan error harus ditampilkan dengan bahasa yang jelas.

## 11. Aturan Bisnis

1. Satu resource hanya dapat diakses oleh tenant yang memiliki resource tersebut,
   kecuali resource memang dipublikasikan secara global.
2. Admin platform dapat melihat tenant sesuai kebijakan operasional, tetapi akses
   tersebut tetap dicatat.
3. Pembayaran gateway yang melewati `expires_at` tidak boleh dianggap sebagai akses
   aktif.
4. Pesanan kedaluwarsa tetap masuk riwayat pesanan dan tidak hilang secara diam-diam.
5. Tombol melanjutkan pembayaran hanya ditampilkan jika pembayaran masih aktif.
6. Siswa yang sama tidak dihitung dua kali pada batas siswa unik di hari yang sama.
7. Siswa yang sama pada hari berbeda hanya dihitung satu kali pada batas total siswa
   unik selama masa aktif.
8. Batas kapasitas harus diperiksa secara atomik untuk mencegah penggunaan berlebih
   akibat request bersamaan.
9. Penghapusan tenant harus memiliki proses konfirmasi, masa retensi, dan backup.
10. Konfigurasi harga, kapasitas, dan fitur tenant harus memiliki histori perubahan.

## 12. Alur Utama Pengguna

### 12.1 Alur siswa B2C

1. Siswa membuat akun atau login.
2. Siswa memilih paket dari katalog.
3. Siswa melakukan pembayaran.
4. Webhook mengubah status transaksi.
5. Siswa mendapatkan akses paket.
6. Siswa mengerjakan ujian.
7. Jawaban tersimpan otomatis.
8. Sistem menilai dan menampilkan hasil sesuai kebijakan.

### 12.2 Alur instansi B2B

1. Sales/platform membuat tenant dan paket kontrak.
2. Admin instansi menerima undangan dan menyelesaikan setup branding.
3. Admin mengimpor atau membuat guru dan siswa.
4. Admin membuat kelas, tahun ajaran, dan penugasan.
5. Guru membuat materi dan ujian.
6. Siswa menerima akses melalui tenant.
7. Guru dan admin melihat laporan.
8. Platform memantau kapasitas, billing, support, dan status kontrak.

## 13. KPI dan Ukuran Keberhasilan

### KPI bisnis

- Jumlah tenant pilot yang aktif.
- Conversion rate dari trial ke berbayar.
- Monthly recurring revenue dan annual recurring revenue.
- Pendapatan rata-rata per tenant.
- Churn tenant dan churn siswa.
- Persentase pembayaran berhasil.

### KPI produk

- Waktu onboarding tenant sampai siap digunakan.
- Persentase guru yang berhasil membuat ujian pertama.
- Persentase siswa yang menyelesaikan ujian tanpa insiden.
- Waktu pembuatan bank soal dan ujian.
- Jumlah tiket support per tenant.
- Penggunaan kapasitas CBT per paket.

### KPI teknis

- Availability dan error rate.
- p95/p99 endpoint ujian.
- Persentase autosave berhasil.
- Persentase submit berhasil.
- Jumlah insiden isolasi tenant: target nol.
- Waktu pemulihan layanan.
- Keberhasilan backup dan restore drill.

## 14. Prioritas Roadmap

### Fase 0 - Validasi pasar

- Pilih 1-2 instansi pilot.
- Kumpulkan kebutuhan dan volume pengguna.
- Tentukan paket harga, SLA, dan kebutuhan branding minimum.
- Validasi kontrak, privasi, dan tanggung jawab data.

### Fase 1 - Fondasi multi-tenant

- Tenant dan membership.
- Tenant context pada autentikasi dan authorization.
- Isolasi query dan test cross-tenant.
- Admin instansi.
- Branding dasar dan subdomain.
- Audit log tenant.

### Fase 2 - Fitur LMS institusi

- Pengelolaan tahun ajaran, kelas/rombel, mata pelajaran dan penugasan siswa/guru per sekolah tersedia; kelas terikat ke tahun ajaran dan penugasan dikelola operator. Migrasi 000082 harus diterapkan setelah konflik penempatan aktif lama diselesaikan.
- Impor siswa dan guru; ekspor direktori anggota aktif ke Excel berisi nama, email, dan status (bukan cadangan lengkap data impor).
- Pencarian dan filter anggota sekolah, serta pengaktifan atau penangguhan keanggotaan siswa/guru oleh operator.
- Penugasan guru.
- Laporan institusi.
- Pengaturan manual langganan sekolah dan batas anggota aktif; pembayaran B2B otomatis termasuk fase berikutnya.

### Fase 3 - White-label lanjutan

- Domain kustom: operator menambahkan domain pada halaman identitas sekolah; sekolah juga memiliki slug untuk subdomain platform. Resolusi branding publik memakai prioritas domain kustom, slug, lalu ID sekolah. DNS dan sertifikat tetap dikelola di sisi infra.
- Email dan template branded: email transaksional dikirim sebagai multipart teks dan HTML dengan header nama platform/sekolah serta warna utama; fallback teks tetap tersedia.
- Portal login branded: halaman login membaca branding sekolah dari `?school=slug` atau subdomain platform (NEXT_PUBLIC_PLATFORM_DOMAIN), menampilkan nama, logo, dan warna sekolah sebelum autentikasi.
- Invoice dan billing B2B: tersedia manual dengan rekonsiliasi, satu invoice terbuka per sekolah, dan unduh PDF. Pembayaran otomatis lewat gateway belum.
- Support dan onboarding mandiri: halaman panduan sekolah menampilkan daftar periksa onboarding otomatis dan kontak support dari pengaturan situs.

### Fase 4 - Enterprise

- SSO.
- Dedicated database.
- Integrasi sistem eksternal.
- SLA dan observability khusus.
- Dedicated deployment untuk klien yang memenuhi nilai kontrak minimum.

## 15. Risiko dan Mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Kebocoran data antar tenant | Sangat tinggi | Tenant context wajib, query guard, integration test, audit |
| Kebutuhan setiap instansi berbeda | Tinggi | Konfigurasi, feature flag, modul; hindari fork |
| Beban CBT serempak | Tinggi | Load test bertahap, observability, cache konten, scaling API |
| Jawaban siswa hilang | Sangat tinggi | Autosave, local storage, Redis, PostgreSQL fallback, recovery test |
| Biaya dedicated deployment | Tinggi | Hanya untuk enterprise dengan biaya setup dan SLA |
| Migrasi data instansi | Sedang | Template import, validasi, dry-run, rollback |
| Ketergantungan payment provider | Sedang | Webhook idempoten dan rekonsiliasi manual |
| Perubahan regulasi data siswa | Tinggi | Review legal, minimisasi data, retention policy, audit |

## 16. Asumsi dan Ketergantungan

- Instansi menyediakan data guru dan siswa yang sah untuk diimpor.
- Instansi menyetujui kebijakan privasi dan pemrosesan data.
- Infrastruktur produksi memiliki kapasitas sesuai hasil load test.
- Payment provider menyediakan webhook yang dapat diverifikasi.
- Email, DNS, storage, dan monitoring tersedia untuk paket yang memerlukannya.
- Kebutuhan integrasi eksternal akan divalidasi per instansi, bukan diasumsikan
  tersedia sejak fase pertama.

## 17. Kriteria Penerimaan Bisnis

Produk B2B dianggap siap untuk pilot jika:

1. Admin platform dapat membuat tenant tanpa perubahan source code manual.
2. Admin instansi dapat mengundang dan mengelola guru serta siswa.
3. Pengguna dari tenant A tidak dapat membaca atau mengubah data tenant B.
4. Admin instansi dapat mengatur branding dasar.
5. Guru dapat membuat bank soal dan CBT dalam tenant.
6. Siswa dapat mengikuti CBT dan melihat hasil sesuai permission.
7. Pembayaran atau billing tenant dapat direkonsiliasi.
8. Riwayat aktivitas dan perubahan penting dapat diaudit.
9. Backup dan restore tenant atau database dapat diuji.
10. Load test dan security test pilot memenuhi ambang yang disepakati.

## 18. Keputusan yang Masih Membutuhkan Persetujuan

- Apakah instansi pilot menggunakan shared database atau dedicated database?
- Apakah siswa dapat berasal dari lebih dari satu tenant?
- Apakah paket B2B dihitung berdasarkan total siswa atau siswa aktif bulanan?
- Apakah tenant boleh menjual paket ke siswa di luar instansinya?
- Apakah custom domain termasuk paket standar atau add-on?
- Berapa SLA dan waktu support untuk setiap paket?
- Berapa lama data disimpan setelah kontrak berakhir?
- Integrasi eksternal apa yang wajib ada pada pilot pertama?

## 19. Dokumen Terkait

- [Product Requirement Document](./prd.md)
- [Pre-launch Validation](./pre-launch-validation.md)
- [Post-launch Operations](./post-launch-operations.md)
- [Deployment Guide](./deploy-vps.md)
