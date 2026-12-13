# Gerbang 5 — Penilaian Ulang UI Finish Gate ESS v1.7.1 (layar berubah)

Role: UI Finish Gate Reviewer (penilai yang sama dengan
`gerbang5-finish-gate.md`, bukan pembuat perbaikan).
Tanggal: 13 Desember 2026 (WITA). Dinilai: wajib-perbaiki 1–4 gerbang
sebelumnya atas bukti `laporan-gerbang5-fix.md`,
`gerbang5-fix-probe.mjs`/`gerbang5-fix.log`/`gerbang5-fix-results.json`
(43/43), dan 8 screenshot `gerbang5-fix-shots/` yang dilihat sendiri
semua: desktop1280 terang+gelap, 390 Beranda, 390 Beranda bawah,
390 Beranda gelap (bawah), 390 Input Utility atas+bawah, 390 login error.
Verifikasi sendiri tambahan: `GET https://ess.alfanza.my.id/api/health`
= `{"app":"ess-go","status":"ok","version":"v1.7.1"}`. Render staging
sendiri tidak diulang: screenshot perbaikan + probe clipping konsisten
satu sama lain dan dengan angka DOM yang dilaporkan, dan live sudah
v1.7.1. `main.go` tidak diedit.

## Format laporan owner — 7 poin

### 1. Tujuan
Memutuskan apakah wajib-perbaiki terukur 1–4 pada HOLD v1.7.0 tertutup
di v1.7.1 sehingga klaim "selesai secara visual" boleh dinyatakan,
per layar berubah LULUS/TIDAK.

### 2. Temuan / akar masalah — wajib-perbaiki lama, status kini

1. **Desktop Beranda (dulu kritis) — TERTUTUP.** Screenshot desktop1280
   terang dan gelap yang saya lihat: tanggal "Minggu, 13 Des 2026" dan
   sapaan "Selamat siang, Administrator" utuh tidak bertumpuk; antrean
   4 grup pill kanan (Terlambat/Menunggu/Stok habis); KPI 4 kartu utuh;
   Pemakaian utility kiri, Biaya sparepart kanan utuh ("Biaya sparepart",
   Rp10.000/Rp20.000, donut 33%). Probe: sapaan cw=sw=900, judul Biaya
   cw=sw=295, `tumpang:false` (CLIP-sapaan), dan nol clipping internal +
   overflow dokumen 0 pada 16 rute+404 × 320/390/540/1024/1280/1440 ×
   terang+gelap (12 kombinasi CLIP-*). Probe lama yang hanya mengukur
   overflow dokumen sudah diperluas permanen ke clipping per elemen —
   persis syarat gerbang sebelumnya.
2. **Input Utility (dulu TIDAK LULUS finish) — TERTUTUP.** Screenshot
   390: tanggal tampil `13/12/2026`, waktu `13.37` (bukan 12/13/2026 /
   01:01 PM), picker tetap ada; nav bawah aktif tombol tengah Input
   ber-ring emas, bukan Monitoring; tidak ada "Lihat riwayat" duplikat,
   tab Monitoring/Input Utility/Riwayat Pemakaian tetap; teks bantuan
   "Sudah tercatat 13 Des 2026: 103 kWh — koreksi lewat riwayat" terbaca
   penuh di atas bilah aksi, dan di akhir gulir "Pratinjau hitungan"
   terlihat di bawah bilah tanpa tertimpa (UTIL-5: noteVsBar/prevVsBar/
   prevVsNav semua false).
3. **Ikon/caption/WBP — TERTUTUP.** Di 390 bawah dan desktop: Gas LPG
   berikon api, Air PDAM berikon tetes — bisa dibedakan pada ukuran chip
   berdampingan (IKON-1, path berbeda). Caption donut kini di bawah ring
   2 baris "dari permintaan bulan ini disetujui (Desember 2026)"
   (CAP-1), bukan 6 baris di kolom sempit. Sub Listrik utuh
   "WBP 1.000 · LWBP 1.000 — Sama 0,0% vs kemarin (12 Des)" (WBP-1).
4. **Densitas/KPI Beranda 390 — TERTUTUP.** Lipatan pertama 390 kini:
   sapaan → antrean → KPI satu baris 4 (Utility 3/5, Biaya Rp2,77 jt,
   POC —, Sparepart Rp10 rb) → kepala Pemakaian utility + ikon tile
   pertama terlihat di atas nav. Tile Pemakaian pengulang antrean hilang
   (KPI-1); angka terlambat konsisten antrean 3 = KPI 3 (KPI-2);
   uboxTop 727 < 780 (DENS-1). Urutan utility sebelum biaya sesuai
   struktur owner v0.

**Sisa non-penahan (dicatat, bukan HOLD):** kartu KPI desktop masih
beruang kosong vertikal di bawah angka dan tile utility desktop kosong
di separuh bawah — longgar, bukan rusak/generik menyesatkan. KPI 390
teksnya kecil membungkus ("utility hari ini", "disetujui, 1 bulan ini")
tetapi terbaca dan tidak terpotong. Perbaikan slop sisa poin 5 gerbang
lama (subnav ringkas, tile Laporan, Kalibrasi satu judul) diklaim di
laporan fix tetapi **tidak ada screenshotnya** di `gerbang5-fix-shots/`;
yang terverifikasi untuk rute itu hanya CLIP-* (tidak terpotong), bukan
finish visualnya. Sesuai gerbang lama poin 5, itu bukan penahan verdict.

### 3. Keputusan

**Verdict gerbang: LULUS — v1.7.1 boleh dinyatakan selesai secara
visual untuk layar yang dinilai. HOLD v1.7.0 dicabut.**

Alasan: keempat wajib-perbaiki terukur tertutup dengan bukti yang saya
lihat sendiri (screenshot desktop+390 terang/gelap) dan angka probe
yang mengukur hal yang benar kali ini (clipping internal per elemen,
bukan overflow dokumen saja). Tidak ada temuan kritis/HIGH baru pada
layar berubah. Lulus ini adalah verdict visual gerbang, bukan penerimaan
owner: finger test Alif di live tetap wajib dan belum terjadi.

### 4. Spesifikasi / verdict per layar berubah

| Layar | Verdict | Dasar singkat |
|---|---|---|
| Beranda desktop 1280 terang+gelap | **LULUS** | Sapaan/Biaya utuh cw=sw; antrean+KPI+utility+biaya utuh dua tema; CLIP 6 lebar × 2 tema |
| Beranda 390 terang (antrean+KPI+utility) | **LULUS** | KPI tidak mengulang antrean, 3=3, tile utility di lipatan pertama (727<780) |
| Beranda bawah 390 terang+gelap | **LULUS** | Gas api ≠ Air tetes, caption donut 2 baris di bawah ring, WBP/LWBP utuh, Lihat detail gelap terbaca |
| Input Utility 390 atas+bawah | **LULUS** | 13/12/2026 + 13.37, nav Input aktif, tanpa duplikasi riwayat, bilah tidak menimpa bantuan/pratinjau |
| Login error 390 | **LULUS** | Logo owner utuh, error berlabel teks + saran pemulihan, fokus terlihat |
| Laporan/Stok/Kalibrasi/Monitoring (slop sisa) | **LULUS BERSYARAT (tidak dinilai ulang visual)** | Hanya CLIP-* terverifikasi; screenshot finish tidak dilampirkan — bukan penahan per gerbang lama poin 5 |
| Rute desktop selain Beranda | **LULUS BERSYARAT (probe saja)** | CLIP-* 16 rute+404 nol clipping; screenshot desktop per rute tidak dilampirkan |

Tidak ada wajib-perbaiki baru. Syarat sebelum dinyatakan diterima owner
(bukan sebelum verdict visual): finger test Alif; Luna melihat sendiri
screenshot 390+desktop ini sebelum meneruskan.

### 5. Bukti — pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan penilai | Bukti yang bisa dicek |
|---|---|---|---|
| UI Finish Gate Reviewer (agency-agents) | Nilai implementasi nyata desktop+mobile; HOLD bila temuan kritis, jangan dilunakkan; penilaian ulang hanya layar berubah berdampingan bukti baru | HOLD dicabut karena temuan kritis desktop terbukti hilang di screenshot+DOM, bukan karena klaim laporan; layar tanpa screenshot baru tidak dinyatakan lulus visual | 8 berkas `gerbang5-fix-shots/` dilihat sendiri; health live v1.7.1 dicek sendiri; tabel poin 4 |
| design-review | Layout/spacing, hierarki visual, konsistensi komponen/ikon, responsive quality, cek terang+gelap | Hierarki antrean→KPI→utility lulus squint di 390 dan desktop; ikon Gas/Air kini konsisten makna; sisa ruang kosong KPI desktop = LOW, bukan penahan | `desktop1280-beranda.png` + `-gelap.png`, `390-beranda.png`, `390-beranda-bawah.png`, `390-beranda-gelap.png` |
| web-quality-audit | Pisahkan bukti runtime dari klaim; kontras AA; performa terukur dengan kondisi dinyatakan | Angka probe diterima karena metodenya mengukur clipping internal + kondisi CWV dinyatakan lab; klaim slop sisa tanpa screenshot ditandai belum terverifikasi visual, tidak ikut diluluskan | `gerbang5-fix.log` CLIP-*/DENS-1/KPI-1/KPI-2/IKON-1/CAP-1/WBP-1/UTIL-1..5, 43/43; `gerbang5-fix-results.json` |
| better-interface | Eskalasi HIGH: konten terpotong/tak terjangkau, makna warna-saja; bukti elemen; review tanpa mutasi | Trigger HIGH lama (desktop terpotong cw 0/sw 117) tidak ada lagi (cw=sw 900/295, CLIP nol di 320–1440); tidak ada makna warna-saja baru (pill+ikon+label); tidak ada file pembuat diedit | CLIP-sapaan + 12 CLIP-* di log; screenshot pill antrean dua tema; dokumen ini satu-satunya keluaran |

### 6. Risiko & yang belum terverifikasi
- Live tidak dirender penilai dengan kredensial owner; verdict bersandar
  screenshot/probe staging v1.7.1 + health live v1.7.1 yang saya cek
  sendiri. Binary live = staging adalah klaim laporan fix (md5
  `c1a0aaa0…`), tidak saya verifikasi md5-nya di VPS.
- Finish visual Laporan/Stok/Kalibrasi/Monitoring sesudah perubahan
  subnav/tile/judul belum dilihat (tanpa screenshot); hanya ketiadaan
  clipping yang terverifikasi. Desktop rute selain Beranda sama.
- Data screenshot data QA staging; nama material/antrean produksi lebih
  panjang bisa mengubah densitas — CLIP 320–1440 mengurangi risiko
  terpotong, bukan risiko longgar/rapat.
- Finger test Alif (login + alur operator di live) belum terjadi;
  koreksi merek L2 masih menunggu owner. Keduanya di luar verdict ini.

### 7. Langkah berikut / gerbang
1. Luna melihat sendiri screenshot desktop1280 + 390 dari
   `gerbang5-fix-shots/`, lalu teruskan ke Alif untuk finger test live.
2. Bila Alif menerima, ESS v1.7.1 dinyatakan diterima owner; bila ada
   temuan finger test, itu gerbang baru, bukan membuka lagi HOLD ini
   kecuali temuan kritis visual.
3. Perbaikan berikutnya (non-penahan): screenshot finish
   Laporan/Stok/Kalibrasi/Monitoring + desktop rute lain untuk arsip
   bukti, dan padatkan ruang kosong kartu KPI/tile desktop bila disentuh
   lagi.
