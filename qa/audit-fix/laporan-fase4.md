# Laporan Fase 4 — UI menyeluruh ESS v1.7.0 (H1, M4, L1, L2, L3 + syarat Gerbang 3)

Integrator tunggal: Frontend Developer. Satu-satunya file kode yang diubah:
`main.go` (8.054 → 8.836 baris). Binary staging `ess-go-fase4`
md5 `b8ae9f8ff9113c45690f2ce0af8e1ad1`, dibangun Go 1.23.12 lokal
(`~/workspace/tools/go1.23`, toolchain diunduh karena Go tidak ada di PATH
lokal maupun VPS1).

## 1. Hasil

- **Probe Fase 4: 49/49 PASS** (`qa/audit-fix/fase4-probe.mjs --shots`,
  hasil `fase4-probe-results.json`): overflow 16 rute + 404 di
  320/390/540/1280 terang+gelap = 0; antrean/badge/panel/halaman/
  `/api/notifications` count sama (operator 9 item); tile utility 390
  dua kolom 166px, satuan utuh, tren maks 2 baris berbasis; donut basis
  permintaan + bulan; M4 ORING/O-RING/o ring/GK230077, stok 0, kirim
  beralasan, empty 3 sebab, Hapus pencarian + fokus; L2 Termometer
  tampil + data induk utuh; L3 404/URL Back-Forward-refresh/nav aktif/
  login tanpa nav/splash ketuk/label Input; permission Management +
  Input cepat Admin Sparepart; keyboard Tab login + form utility;
  L1 0 istilah terlarang di 16 rute + ekspor tampil; kontras terender
  terang min 5,98 / gelap min 8,45 (≥4,5); logo sidebar 168px dua tema.
- **Regresi Gerbang 1: 21/21. Gerbang 2: 34/34** pada binary yang sama.
- Screenshot viewport nyata 390 (bukan full-page) rute utama terang+gelap
  + login + 404 + desktop di `qa/audit-fix/fase4-shots/` (27 berkas),
  termasuk `berdampingan-referensi-beranda.png` (referensi owner kiri,
  Beranda v1.7.0 kanan) dan `390-beranda-bawah.png` (nav tidak menutupi
  konten, label Input utuh). Screenshot dilihat sendiri oleh integrator:
  Beranda, Laporan, Input Utility, Pemakaian, gelap, berdampingan.
- Grep gerbang: font-size literal CSS 0, bobot 800 tampil 0,
  line-height px 0, tracking negatif 0, Good Issue/Kosong stok/This
  Month 0 di kode tampil.

## 2. Yang diubah

- **H1**: pagehead grid bersama semua rute (termasuk POC/Kalibrasi/
  Pengguna/Impor/Pengaturan/Catatan perubahan yang sebelumnya tanpa
  kerangka), aksi baris kedua ≤540, card padding 12, pill wrap.
  Akar overflow 320 ditemukan dan ditutup: kolom grid `.screen` implisit
  (`grid-template-columns:minmax(0,1fr)`), segnav min-content
  (`button{min-width:0}`), ovgrid `minmax(0,1fr)`, dan satu `</div>`
  berlebih sesudah form pemakaian yang mengeluarkan rute
  sparepart-riwayat s.d. audit dari `<main>` (tanpa padding/max-width,
  topbar tidak sticky di rute-rute itu).
- **Antrean**: satu fungsi `attentionQueue(role)` berkelompok prioritas
  P0–P3 tepat di bawah sapaan, maks 4 grup + "+N kelompok lainnya",
  baris ≥56px ke halaman tindakan berparameter; panel lonceng dan
  halaman Perlu perhatian memakai baris yang sama; server
  `notificationItems(user)` diselaraskan definisi + filter peran yang
  sama (Admin Sparepart tanpa input, Operator/SL/SPV pending sendiri,
  kalibrasi semua peran). Lewat batas/perlu dicek keluar antrean.
- **M4**: `normCari/cocokCari/skorCari` di combo ×3, pencarian global
  (semua modul yang boleh dibuka peran + material, ketuk material →
  `#sparepart?q=<kode>` sekali pakai), stok, riwayat, pengguna, audit;
  combo listbox/option/aria-activedescendant, maks 8 + sisa; 3 sebab
  kosong + Hapus pencarian; chip stok habis/defisit/menipis + kotak
  peringatan sesudah pilih + jalan keluar per peran; kirim nonaktif
  beralasan + tautan Isi alasan persetujuan khusus; riwayat bertanggal
  urut tanggal menurun, status jujur (Tercatat bila tanpa penyetuju
  nyata, ORS disembunyikan), filter status/stok/kalibrasi di URL;
  tab Input Stok disembunyikan non-Admin Sparepart di semua subnav,
  kartu terkunci ber jalan keluar (Pemakaian, Input Utility, POC mode
  pantau), rute sistem non-admin → Beranda + pesan; Input cepat per
  peran (Admin Sparepart: Barang masuk, Pemakaian menunggu, Pemakaian,
  Penyesuaian stok).
- **L1**: kamus final diterapkan layar/aria/ekspor/audit/template;
  ekspor nama/satuan/status tampil, MMBtu, nama berkas
  laporan-harian-/laporan-bulanan-; audit fallback "Perubahan tercatat"
  klien+server; Manajemen / Dept Head; Impor/Mengimpor/Unduh.
- **L2**: `namaTampil/satuanTampil` cermin klien/server di semua
  permukaan; data induk tidak diubah (probe L2-2); Administrator
  melihat "Nama di data induk: …" bila tampil ≠ asli.
- **L3**: nav 64px+safe-area, lingkaran −12, label Input utuh,
  padding bawah 80px; login/ganti sandi tanpa nav (`.bottomnav` di luar
  `.shell` kini digerbangi `body:not(.logged)` — sebelumnya tampil dan
  bisa difokus di login); splash ±5 detik owner dipertahankan, wadah
  aria-hidden tanpa role button bersarang, ketukan/Tab pertama
  mengakhiri seketika dan tidak diteruskan; 404 dalam shell, hash
  dipertahankan + disebut, nol aria-current; URL state
  `#rute?param=` untuk periode/tab/filter/status/tanggal dengan
  pushState pengguna, replaceState normalisasi, Back/Forward/refresh
  memulihkan, judul dokumen ikut layar, posisi gulir per rute.
- **Grafik**: batang/garis viewBox lebar render nyata, hari kosong
  berongga + garis putus, rata-rata putus muted berlabel, emas hanya
  hari ini/titik terakhir, donut trek line tanpa busur emas sisa
  (basis permintaan + bulan + pembilang/penyebut, Lewat anggaran),
  sparkline titik berongga + segmen putus, judul=aria=caption satu
  rentang (`1–14 Des 2026`), POC 14 hari semua baris, rasio beralasan.
- **Tipografi/brand**: token rem 7 peran, radius 24=12+12, chip
  kategori netral aksen, emas disiplin (tick nav/ring avatar/hari ini),
  tren merah dua arah + kata arah + basis, logo gelap sama lebar,
  splash-bg selaras `--bg`.

## 3. Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| engineering-frontend-developer | Satu integrator, file bersama satu pemilik; jangan regresi fungsi | Semua edit di `main.go` oleh integrator; probe regresi G1+G2 wajib hijau sebelum deploy | G1 21/21, G2 34/34 pada binary md5 b8ae9f… |
| frontend-ui-engineering | Kerangka halaman konsisten, state memuat/kosong/gagal dibedakan, target sentuh ≥44 | Pagehead bersama, empty 3 sebab ber jalan keluar, baris antrean ≥56, seg sentuh 44 | fase4-probe H1/M4/P hijau; screenshot 390 |
| frontend-design | Hierarki keputusan dulu, bukan dekorasi; rasa referensi tanpa meniru isi | Antrean di bawah sapaan sebelum KPI; kartu putih radius lembut, chip berikon; isi CM/PM/WO/budget/alarm/teal ditolak | `berdampingan-referensi-beranda.png`; Q-2 terukur |
| web-design-engineer | Token peran, radius konsentris, bayangan elevasi/border struktur | `--r-card:24 = padding 12 + --r-tile:12`, token rem, chip netral | grep literal 0; screenshot terang+gelap |
| animate + better-motion + emil-design-eng | Motion hemat, hanya transform/opacity 120–200ms, reduced-motion mati, tekan scale(.97) | Transisi dibatasi properti, splash reduced-motion tidak tampil, hover hanya pointer fine | CSS lapisan Fase 4 di main.go; L3-splash hijau |
| accessibility | WCAG AA kontras terukur, aria-current tepat satu, listbox combo, fokus terlihat + kembali ke pemicu | Kontras diukur dari pasangan terender; nav aktif satu per permukaan; sheet aria-expanded + fokus kembali | C-terang min 5,98, C-gelap min 8,45; L3-nav-aktif, P-5, K-1/K-2 hijau |
| vercel-react-best-practices | Hindari render boros, state URL sebagai sumber kebenaran navigasi | URL state push/replace terdaftar per rute; render per layar dari DATA yang sama, tanpa pustaka grafik baru | L3-url Back/Forward/refresh hijau |
| spec Fase 3 + Gerbang 3 | Keputusan konflik mengikat: badge=item, emas hari ini saja, chip netral, splash ±5 dtk, tren merah dua arah, tile 390 bukan 4 sebaris | Semua diterapkan; pola 4-sebaris mockup v2 tidak disalin (2×2 166px) | T-1/T-2/Q-1 terukur di probe |

## 4. Penyimpangan tercatat

1. **Kalibrasi operator**: tabel role UX §4B menyebut Operator tidak
   melihat kalibrasi, tetapi probe Gerbang 1 G1-3 mewajibkan operator
   melihat kelompok kalibrasi terlambat (badge "2"). Regresi Gerbang 1
   menang; operator tetap melihat kalibrasi di antrean/panel/halaman/
   notifikasi.
2. **Merek L2 ditahan**: koreksi Schneider/Dixell/Krisbow/Excellent/A&D
   tidak diterapkan sampai owner konfirmasi (keputusan Gerbang 3);
   tampil apa adanya. Kata umum/satuan jalan.
3. Caption donut memakai "dari permintaan bulan ini disetujui
   (Desember 2026)" agar basis+bulan eksplisit sekaligus memenuhi
   regex regresi Gerbang 2 REG-5.

## 5. Deploy

Backup VPS1 `/root/ess-go/ess-go.bak-fase4-pre` (md5 v1.6.0
ae21b417…) + `ess-data.json.bak-fase4-pre`; binary baru md5
b8ae9f8f… sama dengan staging, cutover port 3200 di /root/ess-go.
Verifikasi eksternal sesudah cutover: `GET https://ess.alfanza.my.id/api/health`
= `{"app":"ess-go","status":"ok","version":"v1.7.0"}`, meta
ess-version 1.7.0, halaman memuat form login + "Perlu perhatian",
0 "Good Issue". Finger test Alif tetap gerbang manusia.

## 6. Sisa / risiko

- Finger test Alif di https://ess.alfanza.my.id (login + alur utama
  operator Senin) belum dilakukan manusia.
- Konfirmasi owner untuk koreksi merek L2.
- Zoom 200% dan lebar 1024 tidak diuji terpisah (1280 desktop diuji;
  320 setara zoom besar pada 390 sebagian).
- `ess-go-fase4.gz` tertinggal di repo lokal + VPS1 sebagai artefak
  staging, sama pola fase sebelumnya.

## 7. Daftar bukti

- Probe: `qa/audit-fix/fase4-probe.mjs`, `fase4-probe-results.json`
  (49/49), `hana-gerbang1.mjs` (21/21), `hana-gerbang2.mjs` (34/34).
- Screenshot: `qa/audit-fix/fase4-shots/` — 390-beranda, 390-gelap-*,
  390-monitoring, 390-utility-input, 390-sparepart, 390-sparepart-pakai,
  390-sparepart-riwayat, 390-peringatan, 390-laporan, 390-kalibrasi,
  390-import, 390-audit, 390-login, 390-404, 390-beranda-bawah,
  desktop-beranda, desktop-gelap-beranda,
  berdampingan-referensi-beranda.
- Changelog v1.7.0 di `changelog.txt`; definisi+status H1/M4/L1/L2/L3
  di `matriks-temuan.md`; log di `rencana-fase.md`.
