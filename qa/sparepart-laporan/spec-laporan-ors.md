# Spec Laporan ESS gaya ORS — UX/Copy (fokus bacaan Dept Head)

Tanggal: 13 Des 2026 · Peran: UX/Copy Laporan ESS
Sumber: `qa/perbaikan90/observasi-ors-laporan.md` (selanjutnya: Observasi) dan
kode Laporan saat ini di `main.go` (11.719 baris, dibaca 13 Des 2026).
Dokumen ini spec, bukan bukti implementasi. `main.go` tidak diubah oleh peran ini.

Inti perubahan dalam satu kalimat: **Laporan berhenti meniru struktur modul
ORS (tab per modul, jendela waktu campur) dan berubah menjadi satu halaman
keputusan bulanan** — satu periode mengikat semua angka, dibuka dengan
kalimat bacaan Dept Head, lalu komposisi, kelengkapan, dan rincian.

---

## 1. Apa yang dipelajari dari reporting ORS

ORS mencatat per modul dan tidak menjawab pertanyaan manajerial (Observasi §1).
Pelajaran yang diambil ESS bukan bentuk tabelnya, melainkan lima kekosongan
yang harus diisi ESS:

| # | Kekosongan di ORS | Pelajaran untuk gaya Laporan ESS |
|---|---|---|
| 1 | 5 tabel meter terpisah, tanpa total gabungan | Total adalah angka pembuka, bukan hasil hitung sendiri pembaca. Komposisi per meter tampil sesudah total, urut biaya terbesar. |
| 2 | POC tidak pernah disilangkan dengan biaya | Biaya per 1.000 pcs adalah angka utama Dept Head; total rupiah tanpa penyebut produksi tidak berdiri sendiri. |
| 3 | Tidak ada perbandingan periode | Setiap angka utama wajib berpasangan dengan delta basis setara (tanggal 1–N vs 1–N), berlabel basisnya. |
| 4 | Good Issue berupa baris mentah, tanpa total/peringkat/anggaran | Sparepart disajikan sebagai total + peringkat 5 terbesar + pangsa + posisi terhadap anggaran. Satu baris bisa 52% total (WORMGEAR VF49, Des 2026) — peringkat bukan hiasan. |
| 5 | Data bolong tidak ditandai (Solar jarang terisi, Ton kosong, harga Rp1, kolom Report Mmbtu salah) | Kelengkapan adalah bagian dari angka, bukan catatan kaki. Hari kosong = "belum diisi", bukan 0; total selalu membawa penyebut hari tercatatnya. |

Aturan data ORS yang mengikat copy (Observasi §2, tidak dinegosiasikan ulang):
LPG diinput kg langsung, tanpa kolom faktor m³→kg; WBP/LWBP tampil kWh
sesudah Multiply ×1.000; tarif prospektif per tanggal reading; Mmbtu dihitung
kg × 0,043506105, bukan diimpor dari kolom Report ORS; angka format Indonesia
(desimal koma, ribuan titik).

## 2. Kondisi kode sekarang: yang sudah benar, yang masih gaya ORS

Backend sebagian sudah menjawab pelajaran di atas; yang tertinggal adalah
komposisi layar. Ini peta jujurnya (semua rujukan `main.go`):

**Sudah benar — pertahankan, jangan ditulis ulang:**

- Basis setara tanggal yang sama: `basisBulan` (`main.go:1263`) + label
  "periode yang sama, tanggal 1–N vs tanggal 1–N bulan lalu".
- Delta ditulis sebagai kata arah + basis, bukan warna saja:
  `renderRoleHome` (`main.go:4191`, fungsi `delta` di dalamnya).
- Komposisi meter sudah urut biaya terbesar + pangsa + caption kelengkapan
  per meter (`main.go:4216`).
- Grafik batang memperlakukan hari kosong sebagai "—"/belum diisi, bukan
  batang 0, dan aria menyebut hari kosong (`barChart`, `main.go:3699`).
- Sparepart 5 terbesar + pangsa sudah ada (`ovGrid2` di `renderRoleHome`).
- API sudah menyediakan yang belum ditampilkan UI: `sparepart_budget`
  (`budgetView`, `main.go:1219`), `stock_value_basis`,
  `sparepart_amount_unknown_*`, `cost_per_1000pcs_delta_pct`
  (payload `/api/overview`, `main.go:7933`).

**Masih gaya ORS — inilah yang diubah:**

| Gejala di layar sekarang | Bukti | Kenapa itu meniru ORS |
|---|---|---|
| Tab Ringkasan/Utility/POC/Sparepart membagi laporan per modul; subjudul "Per bagian: ringkasan, utility, POC, sparepart." | `main.go:2768–2777` | Persis silo modul ORS. Dept Head harus berpindah tab untuk menyilangkan biaya dan POC — pekerjaan yang seharusnya dilakukan laporan. |
| Tiga jendela waktu hidup berdampingan tanpa hubungan: bulan berjalan (overview), 7 hari terakhir (Ringkasan 7 hari), 14 hari (grafik + tab POC) | `main.go:2785`, `renderReport7` `main.go:4324`, `main.go:4238`, `renderRepSections` `main.go:5774` | Angka-angka tidak bisa dibandingkan satu sama lain; tidak ada satu periode yang menjadi "periode laporan". |
| 8 tile setara bobot: biaya hari ini, biaya bulan ini, POC, biaya/1.000 pcs, sparepart, nilai stok, kalibrasi, status input | `main.go:4200` | Tidak ada hierarki keputusan. Biaya per 1.000 pcs — angka utama — tenggelam sejajar "Kalibrasi bulan ini". |
| Delta hanya pada 2 dari 8 tile; POC dan biaya/1.000 pcs tanpa delta padahal API menyediakannya | `main.go:4200–4208` vs `cost_per_1000pcs_delta_pct` di payload overview | Perbandingan periode (pelajaran #3) berhenti di tengah jalan. |
| Tidak ada pemilih bulan di layar; overview selalu bulan berjalan. Bulan lampau hanya bisa diekspor buta lewat kartu Unduh | `/api/overview` mengunci `month := td[:7]` (`main.go:7944`); `/api/report/monthly` ada (`main.go:8393`) tetapi tidak pernah dipanggil UI | Dept Head tidak bisa membaca November di layar, hanya mengunduhnya. Layar dan ekspor tidak pernah menampilkan periode yang sama. |
| Kartu Unduh punya pemilih periodenya sendiri, terpisah dari angka di atasnya | `main.go:2788–2807` | Yang diunduh belum tentu yang sedang dibaca. Ekspor bukan cermin layar. |
| Anggaran sparepart tidak tampil di Laporan sama sekali; nilai stok tampil tanpa basis cakupannya | `sparepart_budget`/`stock_value_basis` ada di payload, tidak dirender di `renderRoleHome` | Pelajaran #4 dan #5 belum sampai ke layar: total tanpa anggaran dan tanpa cakupan harga valid. |
| "Ringkasan 7 hari" menjumlah biaya hari yang baru sebagian meter terisi seolah lengkap, dan total POC 7 hari tanpa irisan hari yang sama | `renderReport7`, `main.go:4324–4343` (`rows.length` cukup untuk menganggap hari tercatat penuh) | Melanggar aturan kelengkapan dan basis irisan yang sama (Observasi §4–§5.2). |
| Rasio biaya/1.000 pcs mensyaratkan kelima meter termasuk Solar | `ratioPer1000`, `main.go:1290` (`len(byDate[pc.Date]) >= len(meters)`); sama di tab POC `main.go:5782` | Solar hanya tercatat 1 dari 10 hari di Des 2026, jadi rasio hampir selalu runtuh ke 1 hari/"belum mewakili bulan" — padahal Observasi §5.2 memutuskan Solar tidak boleh menggugurkan hari rasio (lihat §7 dokumen ini). |
| Baris ekspor bulanan urut master meter, tanpa pangsa, tanpa peringkat sparepart, tanpa anggaran; hari kosong tertulis "Belum diisi" di CSV | `buildReport`, `main.go:7091` (bagian monthly mulai `main.go:7170`) | Ekspor masih berbentuk tabel modul ORS, dan bertentangan dengan Observasi §5.1.7/§6.4 (hari kosong di CSV = kosong). |

Kesimpulan diagnosis: **backend tidak perlu dibangun ulang; yang berubah
nyata adalah komposisi, pengikat periode, dan copy.** Integrator yang hanya
mengganti warna/tile tanpa mengubah empat hal di §3 belum mengerjakan spec ini.

## 3. Empat perubahan gaya yang wajib terlihat nyata

### 3.1 Komposisi: dari grid tile setara → hierarki keputusan

- Satu kalimat bacaan (narasi) membuka halaman, sebelum angka apa pun (§5.1).
- Tiga angka utama saja di layar pertama: **biaya per 1.000 pcs** (terbesar),
  **total biaya utility**, **POC** — masing-masing dengan delta basis setara.
- Tile kalibrasi, status input, dan nilai stok keluar dari kartu keputusan.
  Kalibrasi/status input milik Beranda dan Perlu perhatian; nilai stok pindah
  ke blok Sparepart dengan basis cakupannya (§4 langkah 6).
- Sparepart tampil satu kali (sekarang dobel: tile + blok 5 terbesar).

### 3.2 Basis periode: satu periode mengikat seluruh halaman

- Pemilih bulan di atas, default bulan berjalan WITA. Mengganti bulan
  mengganti **semua** blok: narasi, angka utama, komposisi, tren, sparepart,
  anggaran, dan ekspor. Tidak ada lagi blok 7 hari/14 hari yang diam-diam
  memakai jendela lain di halaman yang sama.
- Label basis selalu terlihat di bawah pemilih, bukan hanya di dalam teks
  delta: "Dibandingkan periode yang sama, tanggal 1–10 vs tanggal 1–10
  November 2026." Untuk bulan penuh lampau: "Dibandingkan November 2026
  (bulan penuh) vs Oktober 2026 (bulan penuh)" — basis `basisBulan` yang
  sudah ada, tinggal ditampilkan utuh.
- Tren harian = hari-hari dalam bulan terpilih (1 s.d. hari ini untuk bulan
  berjalan), bukan 14 hari terakhir yang melintasi bulan.
- Tab Utility/POC/Sparepart turun kelas menjadi **rincian** di bawah halaman
  utama (atau tautan "Lihat rincian harian"), dan isinya ikut bulan terpilih.
  Tab tidak lagi menjadi cara utama membaca laporan.

### 3.3 Kelengkapan: naik dari caption menjadi strip keputusan

- Strip kelengkapan tepat di bawah tiga angka utama, sebelum komposisi:
  "Utility tercatat 10 dari 10 hari · POC 11 dari 10 hari · Solar baru
  tercatat 1 dari 10 hari — total Solar adalah total tercatat, bukan
  pemakaian penuh." (Format persis di §5.3.)
- Setiap total yang basisnya sebagian berlabel "tercatat". Kata "total"
  polos hanya untuk basis penuh.
- Hari kosong di tren: kotak putus-putus bertanda "—" + label "belum diisi"
  pada ketuk/aria (pola `barChart` sekarang dipertahankan, diperluas ke
  rentang sebulan).
- Harga belum ditetapkan dan jumlah pemakaian tanpa nilai tampil sebagai
  angka tersendiri, tidak dilebur ke total sebagai Rp0/Rp1.

### 3.4 Bacaan Dept Head: laporan menyimpulkan, bukan menyerahkan hitungan

- Narasi pembuka menyebut: arah total, arah POC, arah biaya per 1.000 pcs,
  dan **penggerak terbesar** (meter dengan kenaikan rupiah terbesar, bukan
  persen terbesar). Contoh dari data nyata ada di §5.1.
- Klaim "naik/turun" selalu disertai basis dan kelengkapan; tidak ada kata
  "hemat"/"boros" tanpa keduanya (Observasi §5.3).
- Bila data belum cukup untuk menyimpulkan (pembanding kosong, hari lengkap
  < 3, Solar sangat jarang), narasi mengatakan itu terang-terangan dan
  berhenti — tidak mengarang kesimpulan dari basis tipis.

## 4. Struktur halaman baru (mobile 390px dulu)

Urutan vertikal satu kolom; desktop mengikuti urutan yang sama dengan
komposisi/komposisi-sparepart boleh dua kolom. Tidak ada tab di atas lipatan.

```
┌────────────────────────────────────────────┐
│ Laporan                                    │
│ [ Desember 2026        ▾ ]  [Unduh ▾]      │  1 pemilih periode + unduh
│ Dibandingkan periode yang sama,            │
│ tanggal 1–10 vs tanggal 1–10 Nov 2026.     │  label basis selalu terlihat
├────────────────────────────────────────────┤
│ Biaya per 1.000 pcs naik 7,5% menjadi      │  2 narasi bacaan (1–2 kalimat)
│ Rp100.533. Total utility naik 14,0%,       │
│ POC naik 6,0%; penggerak terbesar LPG      │
│ (+Rp9,65 jt).                              │
├────────────────────────────────────────────┤
│ BIAYA PER 1.000 PCS                        │  3 angka utama (hero)
│ Rp100.533        ▲ naik 7,5%               │
│ Rp100,53 per pcs · basis 10 hari lengkap   │
│ ┌────────────────┬────────────────┐        │
│ │ Total utility  │ POC            │        │
│ │ Rp88.408.909   │ 879.402 pcs    │        │
│ │ ▲ naik 14,0%   │ ▲ naik 6,0%    │        │
│ │ tercatat       │                │        │
│ └────────────────┴────────────────┘        │
│ Utility tercatat 10/10 hari · POC 11/10    │  4 strip kelengkapan
│ hari · Solar baru 1/10 hari (total         │
│ tercatat)                                  │
├────────────────────────────────────────────┤
│ Komposisi biaya per meter                  │  5 komposisi, urut terbesar
│ LPG        2.308,45 kg   Rp44.504.608 50,3%  │    bar pangsa + delta setara
│   100,43 Mmbtu · ▲ naik 27,7%              │
│ Listrik LWBP 26.000 kWh  Rp26.930.280 30,5%  │
│ Solar      489,51 Liter  Rp7.587.405  8,6%  │
│   tercatat 1 dari 10 hari                  │
│ Listrik WBP  4.800 kWh   Rp7.457.616  8,4%  │
│ PDAM Produksi 96,45 M3   Rp1.929.000   2,2%  │
├────────────────────────────────────────────┤
│ Biaya utility per hari — Desember 2026     │  6 tren sebulan
│ [grafik batang; hari kosong = — putus²]    │    ketuk hari → rincian
│ Tercatat 10 dari 10 hari. Rata-rata hari   │
│ tercatat Rp8.840.891.                      │
├────────────────────────────────────────────┤
│ Sparepart — pemakaian disetujui            │  7 sparepart + anggaran
│ Rp9.595.424 · 15 pemakaian                 │
│ Anggaran: belum diatur / terpakai 64%      │
│ dari anggaran Rp…                          │
│ 1. WORMGEAR VF49      Rp4.983.333 · 52%    │
│ 2. …                                       │
│ Nilai stok Rp… (dari X dari Y material     │
│ berharga valid) · N pemakaian belum        │
│ bernilai                                   │
├────────────────────────────────────────────┤
│ Rincian: [Harian] [POC] [Sparepart]        │  8 rincian ikut bulan terpilih
│ Unduh laporan Desember 2026:               │  9 ekspor = cermin layar
│ [CSV] [Excel] [PDF] [Cetak]                │
└────────────────────────────────────────────┘
```

Catatan struktur:

- Blok 2–4 harus muat di layar pertama 390px tanpa gulir berarti; itulah
  uji "satu layar keputusan" Observasi §5.1.2.
- Blok 5 bukan tabel 5 kolom yang digeser menyamping (pola `ovMeters`
  sekarang, `main.go:4216`). Di 390px bentuknya baris bertumpuk: nama +
  pemakaian di kiri, biaya + pangsa di kanan, bar pangsa tipis di bawah
  nama, delta sebagai baris kedua kecil. Tabel penuh hanya di ≥720px.
- Blok 8 menggantikan tab lama. Isinya: tabel harian bulan terpilih
  (tanggal, 5 meter, POC, biaya/1.000 pcs hari itu bila lengkap), bukan
  lagi 7/14 hari bergulir. Form "Laporan per tanggal" yang sekarang ada di
  tab Utility (`main.go:2812`) tetap, di dalam rincian harian.
- "Ringkasan 7 hari" dihapus dari Laporan. Kebutuhan 7 hari sudah dilayani
  Beranda/Monitoring; mempertahankannya merusak pengikat periode §3.2.

## 5. Copy persis (template + contoh data nyata)

Semua contoh angka dari Observasi §3 (hasil hitung ulang CSV impor).
Placeholder dalam kurung siku diganti nilai payload; jangan mengubah
struktur kalimat tanpa alasan.

### 5.1 Narasi pembuka

Template normal (basis setara tersedia, hari lengkap ≥ 3):

> Biaya per 1.000 pcs {naik|turun} {x,x}% menjadi {Rp…}. Total biaya
> utility {naik|turun} {x,x}% dan POC {naik|turun} {x,x}%; penggerak
> terbesar {meter} ({+|−}Rp…).

Contoh Desember 2026 tanggal 1–10 vs November 1–10:

> Biaya per 1.000 pcs naik 7,5% menjadi Rp100.533. Total biaya utility
> naik 14,0% dan POC naik 6,0%; penggerak terbesar LPG (+Rp9,65 jt).

Aturan narasi:

- Penggerak = selisih rupiah terbesar terhadap basis setara, disebut dengan
  tanda +/− dan singkatan jt bila ≥ Rp1 jt (satu desimal, koma).
- Bila arah biaya per 1.000 pcs berlawanan dengan arah total (total naik
  tapi per pcs turun karena POC naik lebih cepat), kalimat pertama tetap
  biaya per 1.000 pcs dan kalimat kedua wajib menyebut sebabnya:
  "Total naik 14,0%, tetapi POC naik 18,2% sehingga biaya per 1.000 pcs
  turun …". Dept Head membaca efisiensi dulu, besaran kemudian.
- Basis tipis (hari lengkap < 3 atau pembanding tidak ada): ganti narasi
  dengan pengakuan, contoh: "Data {bulan} baru tercatat {n} hari lengkap,
  belum cukup untuk dibandingkan dengan {bulan lalu}. Angka di bawah adalah
  total tercatat." Tidak ada delta yang ditampilkan seolah kokoh.
- Anomali pola (mis. LPG 1–2 Nov 2026 hanya 48,06 dan 39,74 kg vs ±240
  kg/hari sesudahnya, Observasi §4.2): tambahkan satu kalimat penanda,
  bukan koreksi diam-diam: "Catatan: pemakaian LPG 1–2 November tercatat
  jauh di bawah pola harian; perbandingan bulan ini ikut terpengaruh."
  Penanda ini hanya tampil bila anomali terdeteksi di basis pembanding.

### 5.2 Angka utama dan delta

- Label hero: "Biaya per 1.000 pcs". Nilai: `Rp100.533`. Sub: "Rp100,53
  per pcs · basis 10 hari lengkap, tanggal 1–10 Desember 2026".
- Delta selalu: panah + kata + persen satu desimal — "▲ naik 7,5%",
  "▼ turun 3,2%", "tetap (0,0%)". Warna mengikuti arah tetapi tidak pernah
  menjadi satu-satunya penanda; naik pada biaya bukan otomatis "buruk"
  (tanpa merah/hijau menghakimi — gunakan tinta netral + panah; warna
  peringatan hanya untuk lewat anggaran dan data belum diisi).
- Total utility berlabel "Total biaya utility tercatat" bila ada meter
  belum penuh; "Total biaya utility" hanya bila kelima meter penuh.
- POC menampilkan pcs basis yang sama dengan label basis di atas halaman.
  Bila POC tercatat melebihi hari utility (Des: POC s.d. tgl 11, utility
  s.d. tgl 10), angka POC di kartu keputusan adalah POC irisan basis
  (879.402 pcs), dan kelebihan harinya disebut di strip kelengkapan —
  bukan diam-diam memakai 950.744 (Observasi §5.2).

### 5.3 Strip kelengkapan

Template: "Utility tercatat {x} dari {n} hari · POC {y} dari {n} hari"
lalu, hanya untuk meter yang bolong: "· {Meter} baru tercatat {k} dari {n}
hari — totalnya total tercatat, bukan pemakaian penuh."

Contoh November 2026 (bulan penuh): "Utility tercatat 30 dari 30 hari ·
POC 30 dari 30 hari · Solar baru tercatat 13 dari 30 hari — total Solar
adalah total tercatat, bukan pemakaian penuh."

Bila semua penuh: strip menyusut jadi satu baris tenang "Data lengkap:
utility dan POC tercatat {n} dari {n} hari." Strip tidak pernah hilang —
ketiadaan strip harus berarti sesuatu yang pasti, bukan lupa dirender.

### 5.4 Komposisi per meter

Per baris: nama tampil (PDAM Produksi, LPG, Solar, Listrik WBP, Listrik
LWBP), pemakaian + satuan benar, biaya, pangsa satu desimal, delta setara
(persen + rupiah pada ketuk/rincian). Khusus:

- LPG baris kedua: "{kg} kg · {mmbtu} Mmbtu" (Nov: 6.536,25 kg · 284,37
  Mmbtu). Tidak ada kolom faktor konversi.
- WBP/LWBP pemakaian dalam kWh sesudah Multiply (Nov WBP 13.620 kWh, bukan
  13,62). Ini kesalahan satuan yang dilarang Observasi §2.
- Meter bolong: baris kedua "tercatat {k} dari {n} hari".
- Pangsa dihitung dari total tercatat dan jumlahnya boleh 99,9–100,1%
  karena pembulatan; jangan memalsukan satu baris agar pas 100%.
- Tarif berubah di tengah periode: catatan di bawah komposisi, "Tarif LPG
  berubah menjadi Rp…/kg mulai {tanggal}; hari sebelum tanggal itu memakai
  tarif sebelumnya." (Tarif prospektif `tariffOn`, `main.go:1189`.)

### 5.5 Sparepart dan anggaran

- Kepala blok: "Sparepart — pemakaian disetujui {bulan}". Nilai total +
  "{n} pemakaian". Contoh Des: "Rp9.595.424 · 15 pemakaian".
- Anggaran diatur: "Terpakai {x}% dari anggaran {bulan} Rp… — sisa Rp…."
  Lewat anggaran ditulis sebagai teks: "Melewati anggaran sebesar Rp…
  dari Rp…." (pola label `budgetView` yang sudah ada, tinggal ditampilkan).
- Anggaran belum diatur: "Anggaran bulanan belum diatur; angka di atas
  adalah total pemakaian disetujui." Jangan menampilkan donut/bar persen
  terhadap basis permintaan tanpa label eksplisit (Observasi §5.1.6).
- Peringkat 5 terbesar: nomor, nama material tampil, qty + satuan, amount,
  pangsa. Contoh baris pertama Des: "1. WORMGEAR VF49 — Rp4.983.333 · 52%
  dari total".
- Nilai stok selalu dengan cakupan: "Nilai stok Rp… dari {x} dari {y}
  material aktif berharga valid; {z} material harganya belum ditetapkan."
  Harga Rp1 hasil impor tidak pernah masuk nilai (Observasi §4.4).
- Pemakaian disetujui tanpa nilai: "{n} pemakaian belum bernilai dan tidak
  masuk total di atas." (Payload sudah membawa
  `sparepart_amount_unknown_approved_month`.)

### 5.6 Keadaan kosong dan parsial

- Bulan tanpa data sama sekali: narasi dan angka utama diganti satu kartu
  "Belum ada data tercatat pada {bulan}. Laporan terisi setelah input
  utility dan POC hari pertama." Pemilih bulan dan unduh tetap tampil;
  unduh bulan kosong menghasilkan berkas berlabel basis dengan baris kosong,
  bukan error.
- Ada utility, POC kosong: hero biaya per 1.000 pcs tampil "—" dengan sub
  "POC {bulan} belum diisi, biaya per 1.000 pcs belum bisa dihitung."
  Total utility tetap tampil. Tidak ada pembagian dengan nol yang
  disamarkan.
- Pembanding bulan lalu kosong: delta diganti teks "belum ada pembanding
  {basis}" (pola yang sudah ada di `renderRoleHome`), narasi memakai
  varian basis tipis §5.1.

## 6. Tren harian

- Rentang = tanggal 1 s.d. akhir bulan terpilih (bulan berjalan: s.d. hari
  ini WITA). Hari sesudah hari ini tidak digambar sama sekali.
- Hari belum diisi: tanda "—" + garis putus-putus di sumbu (pola
  `barChart` sekarang), aria dan ketuk menyebut "{tanggal}: belum diisi".
  Hari sebagian meter terisi: batang tampil dengan arsir/pola + ketuk
  menyebut meter yang belum diisi; nilainya tidak dicampur ke rata-rata
  tanpa label. Rata-rata selalu "rata-rata hari tercatat".
- Ketuk hari lengkap: rincian 5 meter + POC + biaya per 1.000 pcs hari itu.
- Caption di bawah grafik menyebut rentang, jumlah tercatat, dan arti
  tanda kosong — pola caption `barChart` dipertahankan, rentangnya diganti
  bulan terpilih.

## 7. Basis dan rumus: satu keputusan yang harus diambil integrator

Rumus resmi mengikuti Observasi §5.2 dan sebagian besar sudah hidup di kode
(`basisBulan`, `deltaPct`, `tariffOn`, `aggregate`). Satu titik bertentangan
dan tidak boleh dibiarkan ambigu:

**Hari lengkap untuk rasio.** Kode sekarang mensyaratkan kelima meter + POC
(`ratioPer1000`, `main.go:1290`). Observasi §5.2 memutuskan hari rasio =
POC + meter aliran (PDAM/WBP/LWBP) + LPG terisi; Solar yang jarang terisi
tidak menggugurkan hari, tetapi totalnya berlabel tercatat-sebagian dan
strip kelengkapan menyebut Solar belum tercatat pada berapa hari dalam
basis itu. Angka terima Observasi §6 (Des 1–10: Rp100.533/1.000 pcs) hanya
tercapai dengan aturan Observasi.

Rekomendasi spec ini: **ikuti Observasi** — ubah syarat hari lengkap di
`ratioPer1000` dan padanannya di rincian POC, tambahkan hitungan hari Solar
kosong dalam basis rasio ke payload (`ratio_basis`), dan tampilkan di sub
hero bila > 0: "Solar belum tercatat pada {k} dari {n} hari basis ini;
total adalah batas bawah." Bila integrator/owner memilih mempertahankan
syarat lima meter, konsekuensinya wajib dinyatakan di laporan hasil:
angka terima §9.1–9.2 berubah dan hero akan sering menampilkan basis
1 hari — itu keputusan produk, bukan detail implementasi yang boleh
terjadi diam-diam.

Kebutuhan payload (aditif, satu sumber untuk layar + ekspor): perluas
ringkasan laporan bulanan (`buildReport` monthly / `/api/report/monthly`)
dengan POC basis setara + delta POC, delta biaya per 1.000 pcs, penggerak
terbesar (meter + selisih rupiah), kelengkapan per meter dan POC, peringkat
sparepart 5 terbesar + jumlah tanpa nilai, posisi anggaran bulan terpilih,
cakupan nilai stok, dan catatan perubahan tarif dalam periode. Layar
membaca payload yang sama dengan yang diekspor; `/api/overview` boleh tetap
untuk Beranda, tetapi Laporan tidak lagi bergantung padanya.

## 8. Ekspor sebagai cermin layar

- Tombol unduh berada di kepala halaman dan di blok 9, keduanya mengunduh
  **bulan yang sedang ditampilkan**. Pemilih periode terpisah di kartu
  Unduh lama (`main.go:2788`) dihapus; pilihan harian pindah ke rincian
  harian (tanggal terpilih di sana).
- Isi berkas = urutan layar: judul + label basis, narasi, tiga angka utama
  + delta, kelengkapan, komposisi urut biaya terbesar + pangsa, tren
  harian, sparepart + peringkat + anggaran, catatan tarif. Baris ekspor
  `buildReport` disusun ulang mengikuti urutan ini, bukan urutan master.
- Hari kosong di CSV/XLSX = sel kosong (bukan teks "Belum diisi", bukan 0);
  di PDF/cetak tampil "belum diisi". Ini mengubah perilaku baris tren
  sekarang (`main.go:7246` dan sekitarnya) — disengaja, sesuai Observasi
  §6.4.
- Nama berkas tetap pola yang ada: `laporan-bulanan-YYYY-MM.{csv,xlsx,pdf}`.
- Kepala cetak yang sudah ada (`printhead`, `main.go:2770`) diisi label
  basis + kelengkapan, bukan hanya judul.

## 9. Kriteria terima (bisa dicek QA/integrator)

1. Desember 2026 (data impor): narasi dan angka utama persis §5.1–5.2 —
   total tercatat Rp88.408.909, POC basis 879.402 pcs, Rp100.533/1.000 pcs,
   delta +14,0% / +6,0% / +7,5%, penggerak LPG +Rp9,65 jt, label
   "tanggal 1–10 vs tanggal 1–10" terlihat tanpa membuka tab apa pun.
2. November 2026 dipilih dari pemilih bulan (bukan hanya diekspor): total
   Rp263.061.521, POC 2.558.944 pcs, Rp102.801/1.000 pcs, komposisi LPG
   47,9% · LWBP 27,6% · Solar 14,0% · WBP 8,0% · PDAM 2,4%, strip
   menyebut Solar tercatat 13 dari 30 hari, LPG 6.536,25 kg = 284,37 Mmbtu.
3. Sparepart Desember: Rp9.595.424, WORMGEAR VF49 teratas 52%; anggaran
   belum diatur tampil sebagai kalimat §5.5, bukan persen tanpa basis.
4. Mengganti bulan mengubah semua blok termasuk tren, rincian, dan nama
   berkas unduhan; tidak ada sisa angka 7 hari/14 hari di halaman.
5. Hari kosong tampil "belum diisi" di layar dan PDF, sel kosong di CSV;
   tidak ada Rp0 palsu; POC melebihi hari utility tidak mengecilkan
   biaya per 1.000 pcs (penyebut irisan, §5.2).
6. Screenshot 390px terang dan gelap dilihat pemeriksa: narasi + hero +
   strip kelengkapan terbaca di layar pertama, komposisi tidak digeser
   menyamping, tidak ada overflow. Desktop mengikuti urutan yang sama.
7. Peran: Manajemen/Dept Head melihat halaman penuh; SPV/Shift Leader sama
   tanpa pengaturan tarif/anggaran; Operator tidak melihat laporan biaya
   (tetap status input hari ini di Beranda). Aturan peran yang ada di
   `renderRoleHome` (`main.go:4194`) dipertahankan, hanya komposisinya
   yang berubah.

## 10. Peta sentuh untuk integrator (bukan izin mengubah diam-diam)

| Area | Rujukan sekarang | Perubahan menurut spec |
|---|---|---|
| Kerangka layar Laporan | `main.go:2768–2832` | Pemilih bulan + label basis + unduh di kepala; tab turun menjadi rincian blok 8; kartu Ringkasan 7 hari dan kartu Unduh terpisah dihapus |
| Render ringkasan | `renderRoleHome`, `main.go:4191` | 8 tile → narasi + hero + 2 angka + strip kelengkapan; komposisi baris bertumpuk; anggaran + cakupan stok + tanpa-nilai dirender dari payload yang sudah ada |
| Ringkasan 7 hari | `renderReport7`, `main.go:4324` | Dihapus dari Laporan |
| Rincian POC/Sparepart | `renderRepSections`, `main.go:5774` | Jendela 14 hari/bulan berjalan keras → bulan terpilih |
| Grafik | `barChart`, `main.go:3699` | Rentang bulan terpilih; hari sebagian meter berarsir + rincian ketuk |
| Rasio | `ratioPer1000`, `main.go:1290` | Keputusan §7: syarat hari lengkap tanpa Solar + hitungan hari Solar kosong di `ratio_basis` |
| Payload bulanan | `buildReport`, `main.go:7091`; `/api/report/monthly`, `main.go:8393` | Field aditif §7; baris ekspor mengikuti urutan layar §8 |
| Ekspor UI | `exportReport`, `main.go:5348` | Mengunduh bulan tampil; pemilih periode terpisah dihapus |

## 11. Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| bahasa-indonesia (`references/core.md`: istilah repo-natural, hindari kalke/nominalisasi berat, angka format Indonesia pada prosa) | Kalimat literal mudah dipindai; istilah yang sudah hidup di repo dipertahankan | Copy §5 memakai "tercatat", "belum diisi", "periode yang sama, tanggal 1–N", desimal koma/ribuan titik; tidak ada label parenthetical teknis | §5.1–5.6, contoh Rp100.533 / 879.402 pcs |
| no-slop-ui (aturan keras: tidak ada grid kartu metrik sebagai layout bawaan; hierarki tipografi jelas; warna dari token proyek yang ada) | Grid tile setara adalah pola bawaan yang dilarang; pakai sistem visual repo | 8 tile setara (§2) diganti hierarki narasi → hero → pendukung (§3.1, §4); delta netral tanpa merah/hijau menghakimi (§5.2) | §3.1, §4 wireframe, §9.6 |
| Observasi ORS §5 (spec Dept Head pendahulu) | Basis setara, kelengkapan eksplisit, ekspor = layar | Diterapkan ke komposisi nyata kode sekarang, termasuk konflik rasio Solar yang dinyatakan terbuka | §2 tabel diagnosis, §7, §8 |

Catatan penutup: spec ini mengubah gaya secara nyata hanya bila keempat
perubahan §3 terlihat di screenshot 390px. Mengganti label tab atau warna
tile tanpa pengikat periode, narasi, dan strip kelengkapan berarti Laporan
masih meniru ORS dengan kulit baru — tolak di gerbang mutu.
