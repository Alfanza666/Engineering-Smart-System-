# Mockup Gerbang 3 v2 — laporan perbaikan HOLD

Role: UI Designer + Grafik ESS (`agency-agents/design/design-ui-designer.md`).
Tanggal: 13 Desember 2026 (WITA). Menjawab verdict
`gerbang3-finish-gate.md` poin 4 (3 wajib-perbaiki mockup). Keputusan konflik
poin 3 gerbang dipakai sebagai aturan mengikat bila spec bertabrakan.
`main.go` **tidak diedit** (Fase 4 belum dibuka); mockup adalah kode nyata
statis terpisah dengan data contoh struktur berlabel.

## 1. Tujuan
Membuktikan dengan kode nyata + screenshot berdampingan referensi owner
(`~/workspace/user/files/209977_3_e246.png`, dilihat langsung) bahwa Beranda
390 mengikuti urutan keputusan ESS dan keadaan grafik wajib spec-grafik
§1/§7 benar-benar muat pada 320/390, terang dan gelap — tanpa menyalin isi
karangan referensi (CM/PM/WO, budget Rp18,5 jt, alarm, palet teal, label
Inggris, angka utility contoh).

## 2. Temuan / akar masalah (dari verdict, yang diperbaiki)
1. Urutan Beranda mockup lama salah: antrean tenggelam paling bawah.
2. Warna makna dilanggar: chip kategori kuning/oranye/hijau, pill netral dan
   menipis hijau, tren hijau-turun/merah-naik.
3. Nol grafik: donut, sparkline, batang hanya kalimat penjelas.
4. Ikon huruf L/A/G/S + glif placeholder, logo teks "ESS".
5. Tipografi melawan spec: h1 20px, angka 17/700, input 14px, Title Case,
   "Lihat semua", seg 36px tanpa area sentuh 44px.
6. Tile utility tenggelam (`--field` tanpa border), tren membungkus tak rata.
7. Label "Input" mockup lama lulus ukur — geometri itu dipertahankan.

## 3. Keputusan
- **Urutan Beranda mengikat**: header → sapaan → antrean Perlu perhatian
  (maks 4 baris grup + "+2 kelompok lainnya", chip "17 item", tautan
  "Lihat semua perhatian") tepat di bawah sapaan → KPI netral 3 tile →
  Biaya sparepart → Pemakaian utility (4 kotak + batang) → bottom nav
  label Input utuh. Terukur dari posisi DOM (poin 5).
- **Chip kategori netral** keluarga `--accent-soft/--accent-ink` (biru muda),
  dibedakan ikon ICON2 asli + label; warna seri hanya di dalam grafik.
- **Pill makna benar, selalu ikon + label**: Terlambat/Stok habis = danger,
  Belum diisi/Stok menipis = warning, Menunggu/Anggaran belum diatur =
  biru aksen netral, Dalam anggaran = hijau. Tidak ada pill hijau untuk
  keadaan netral/peringatan.
- **Tren merah dua arah** (`--trend-red`) + panah + teks arah + basis
  "vs kemarin (12 Des)"; arah dibaca panah/teks, bukan hue.
- **Donut tanpa anggaran tampil basis permintaan terlabel eksplisit**
  (75% dari total permintaan Desember 2026, pembilang/penyebut disebut,
  catatan "bukan pemakaian anggaran"), bukan disembunyikan.
- **Emas hanya hari ini/titik terakhir** di grafik + tick nav aktif/ring
  avatar; rata-rata = garis putus panjang `--muted` berlabel, bukan emas.
- **Tipografi spec menang**: h1 18px Space Grotesk 700, judul kartu 15/600
  sentence case ("Biaya sparepart", "Pemakaian utility"), angka 16/600
  Inter tabular, input 16px, label caps mono 12px hanya label keadaan
  (halaman grafik), maks 18px, tanpa bobot 800.
- **Logo aset owner asli**: `assets/icons/logo-horizontal.png` (terang),
  `logo-dark.png` (gelap), dan `icon-192.png` pada ≤360px (brand: logo
  bertagline minimum 120px, di bawah itu ikon aplikasi). Font existing
  `assets/fonts/` (Space Grotesk/Inter/JetBrains Mono).
- **Angka contoh ditandai** chip "Data contoh struktur — bukan data live"
  di kedua halaman; tidak ada angka budget/CM/PM/WO karangan. Batang
  memakai contoh §4.9 persis (itu memang contoh ilustrasi spec).

## 4. Spesifikasi / hasil
- `mockup/beranda-390-v2.html` — Beranda urutan keputusan di atas. Antrean
  4 grup (kalibrasi terlambat 3, pemakaian menunggu 5, stok habis 7, meter
  belum diisi 2; badge lonceng biru 17 = jumlah item). Biaya sparepart:
  donut basis permintaan 75% (Rp3.750.000 dari Rp5.000.000) + legenda
  Disetujui/Menunggu + sparkline 7 hari (7–13 Des 2026, titik berongga +
  segmen putus untuk hari tanpa pengeluaran disetujui, titik emas hari
  ini). Pemakaian utility: seg Hari/Minggu/Bulan (sentuh 44px), 4 kotak
  permukaan kartu putih berborder dengan ikon ICON2 asli (zap Listrik
  LWBP/WBP, droplets Air PDAM, flame Gas LPG kg, fuel Solar Liter), lalu
  batang biaya parsial 4 hari persis §4.9: jendela 30 Nov–13 Des 2026,
  10 slot kotak putus-putus, 4,2/4,8/4,5/5,1 jt di slot kalendernya, emas
  hari ini, garis rata-rata putus berlabel "Rata-rata Rp4,65 jt", caption
  cakupan persis spec, label X maks 4 (30 Nov, 4 Des, 8 Des, 13 Des).
  Tema terang + gelap (`?tema=gelap` untuk render gelap).
- `mockup/grafik-states.html` — keadaan: 1 hari tercatat (satu tanda emas
  + teks nilai/tanggal, redaksi sparkline 1 hari), kosong di tengah
  (garis Gas LPG 7 hari putus pada 10 Des, area tidak menyeberang,
  penanda putus-putus "belum diisi" di garis dasar, rata-rata 372 kg dari
  6 hari tercatat), donut >100% (112%, busur berhenti 100%, pill + teks
  "Lewat anggaran Rp600.000"), donut tanpa anggaran (basis permintaan
  sama seperti Beranda), donut kosong ("—", tanpa busur/persen) + pill
  Stok menipis/Dalam anggaran, lintas bulan (28 Nov–4 Des 2026, basis
  setara terlabel). Input pencarian contoh 16px di halaman ini.
- Grafik SVG manual, viewBox mengikuti lebar wadah (D8) sehingga font
  label 11–12px nyata pada 320px; judul = aria-label = caption satu
  rentang (D1); hari kosong berpenanda bukan nol (D3); tanpa animasi
  angka (D11).

## 5. Bukti — ukur DOM + screenshot yang dilihat sendiri
Render Playwright/Chromium lokal (deviceScaleFactor 2, full page), file
`gerbang3-mockup-v2-*.png` di folder ini; semua screenshot dibuka dan
dilihat pembuat sebelum laporan ini ditulis, termasuk berdampingan
referensi. Hasil ukur (390 dan 320, terang dan gelap, kedua halaman):

| Ukuran | Hasil |
|---|---|
| Overflow horizontal | **0** di 8 kombinasi (scrollWidth = innerWidth 390/320) |
| h1 | 18px / 700 / Space Grotesk |
| Angka KPI/utility/biaya | 16px / 600 / Inter |
| Input pencarian (grafik-states) | 16px / 400 / Inter |
| Judul kartu | 15px / 600 / Space Grotesk, sentence case |
| Label Input bottom nav | utuh di viewport, bottomGap 7px, tinggi label 15px |
| Seg periode area sentuh | 44px |
| Chip kategori | `rgb(227,233,250)` = `--accent-soft` terang; `rgb(29,44,82)` gelap |
| Tren | `rgb(227,6,19)` = `--trend-red` terang; `rgb(255,122,114)` gelap, dua arah sama |
| Urutan seksi 390 (top px) | sapaan 72 → antrean 183 → KPI 735 → Biaya 862 → Pemakaian 1345 |
| Logo | `logo-horizontal.png` termuat lebar 146px (390 terang), `logo-dark.png` 67px (gelap), `icon-192.png` 36px (320) |

Screenshot: `gerbang3-mockup-v2-berdampingan.png` (referensi owner vs
mockup v2 390 terang), `-beranda-390-terang/gelap.png`,
`-beranda-320-terang/gelap.png`, `-grafik-390-terang/gelap.png`,
`-grafik-320-terang/gelap.png`.

Pemetaan skill → aturan spesifik → keputusan → bukti:

| Skill/role | Aturan spesifik | Keputusan di mockup v2 | Bukti yang bisa dicek |
|---|---|---|---|
| UI Designer (agency-agents) | Sistem desain dulu: token + komponen sebelum layar; WCAG AA bawaan; handoff terukur | Token peran + komponen (kartu/chip/pill/seg/nav) didefinisikan sekali, dipakai semua seksi; ukuran dibuktikan ukur DOM, bukan klaim | `beranda-390-v2.html:14-29` token; tabel ukur poin 5 |
| ui-ux-pro-max | Kontras 4,5:1, target ≥44px, bottom nav ≤5, tanpa gulir horizontal; palet/font generik kalah dari brand owner | Target sentuh 44 (seg, ikon topbar, baris antrean 56), nav 5 slot, overflow 0; palet biru owner + font existing dipertahankan | Ukur: seg 44px, overflow 0 (8 kombinasi); screenshot 320/390 |
| hallmark | Warna/font lewat token; tanpa `transition:all`; `overflow-x:clip`; track `minmax(0,1fr)`; focus-visible seketika; reduced-motion; tanpa metrik karangan/emoji-ikon | Semua dipatuhi; chip data contoh berlabel; ikon SVG garis, bukan emoji/glif | CSS `:root` token; `@media(prefers-reduced-motion)`; chip "Data contoh struktur" di screenshot |
| no-slop-ui | Warna proyek dulu; kartu radius terbatas + border halus + bayangan tipis; pill hanya status/seg; badge hanya data nyata; tanpa glass/hero | Radius kartu 24 konsentris (12+12) pengecualian sadar rasa referensi; badge 17 = item antrean; tanpa hero foto | `--r-card:24px;--r-tile:12px`; berdampingan referensi |
| better-layout | Antar grup ≥2× dalam grup; satu aksi primer; tidak terpotong di 320; chrome lengket tidak menutupi | Gap antar kartu 16 / dalam kartu 8; judul+chip+tautan membungkus (tidak terjepit) di 320; padding bawah main di atas nav | Screenshot 320 terang/gelap; overflow 0; label Input bottomGap 7px |
| better-ui | Radius luar = dalam + padding; bayangan=elevasi, border=struktur; stroke ikon mengikuti bobot teks, satu library `currentColor`; hover hanya pointer hover | 24=12+12; tile utility kartu putih berborder `--line`; ikon ICON2 asli stroke token 1,75; tekan `scale(.97)` | Ikon zap/droplets/flame/fuel dari `main.go` ICON2 (path sama); screenshot 4 kotak utility |
| better-colors | Token peran, satu warna satu makna; ukur pasangan yang dirender; emas/garis dilarang peran teks | Chip netral biru muda; pill makna benar berikon+label; emas hanya hari ini/tick/ring; tren merah dua arah | Ukur chip `rgb(227,233,250)`, tren `rgb(227,6,19)`; pill di screenshot antrean + grafik-states |
| chart-designer | Batang perbandingan antarhari, garis tren waktu, sparkline ringkas, donut proporsi berpersen tengah; judul deskriptif + satuan; batang mulai 0; warna bertujuan maks ±3/grafik; alt text | Jenis existing dipertahankan; judul memuat rentang + "Rp per hari"/"kg per hari"; Y mulai 0 kisi 3 garis; aria = judul + nilai kunci + cakupan | `beranda-390-v2.html:288-289` judul+aria batang §4.9; donut/sparkline/garis di screenshot |
| better-typography | Skala kecil bernama peran; <18px bobot ≥400, sedikit bobot; line-height unitless; tracking negatif dilarang, caps +0,05em; tabular hanya angka; input mobile 16px; truncate wajib jalan balik | Token rem 11–18px; 400/500/600/700 saja; tabular di `.num`/grafik; input 16px; caps mono hanya label keadaan | Ukur h1 18/700, angka 16/600, input 16; `--t-*` baris 29 |

## 6. Risiko & yang belum terverifikasi
- Ini mockup statis: angka contoh struktur, bukan data live; perilaku
  (sheet Input, panel lonceng, seg mengganti periode, ketuk baris antrean)
  belum terbukti — itu Fase 4 dengan syarat teruji gerbang poin 4.
- Desktop tidak dimockup ulang di v2 (verdict: dinilai Gerbang 4 dari
  implementasi); mockup ini mengikat hierarki mobile 320/390 saja.
- Logo gelap (`logo-dark.png`, rasio bertumpuk) tampil lebih kecil dari
  logo horizontal terang di topbar; Fase 4 wajib menyamakan lebar tampil
  kedua tema (brand A7) — di mockup keduanya aset asli tanpa recolor.
- Kontras chip netral/label mono gelap terlihat terbaca di screenshot
  gelap, tetapi belum diukur rasio per pasangan di mockup ini; tokennya
  sama dengan tabel kontras spec-ui §2.1 yang sudah terhitung.

## 7. Langkah berikut / gerbang
1. Penilai yang sama (UI Finish Gate Reviewer) menilai ulang mockup v2
   berdampingan referensi → LULUS membuka Fase 4, atau HOLD dengan temuan
   tersisa yang spesifik. Fase 4 tidak dimulai sebelum itu.
2. Koordinator menyalin definisi H1/L2/L3 + M4 ke `matriks-temuan.md`
   (risiko verdict poin 6, di luar mockup ini).
3. Fase 4 mengimplementasikan keputusan gerbang poin 3 ke semua rute
   mengikuti mockup ini sebagai acuan visual; Gerbang 4 = screenshot
   320/390/540/desktop terang/gelap + probe syarat teruji + regresi
   Gerbang 1–2.
