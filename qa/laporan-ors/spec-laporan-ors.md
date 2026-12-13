# Spec Laporan ESS gaya ORS premium

Tanggal: 13 Des 2026 · Status: spesifikasi, bukan bukti implementasi

Sumber pola (screenshot owner, dibaca langsung):

| File | Layar ORS | Pola yang diambil |
|---|---|---|
| `212332_26_yw9n.jpg` | Daily Utility Report (`RptUtilDaily`) | Filter Plant + Utility Group + Month; tabel harian; bar Biaya vs Budget; garis Ratio vs Target |
| `212333_25_vcn0.jpg` | Weekly Utility Report (`RptUtilWeekly`) | Filter Plant + Utility Group + Year; tabel mingguan 54 baris; bar Biaya vs Budget |
| `212334_24_qec4.jpg` | Monthly Sparepart Report (`RptSpMonthly`) | Tabel transpos: kolom Jan–Des, baris Biaya/Budget/Ratio/Target; bar + garis |
| `212335_22_b1u0.jpg` | Weekly Sparepart Report (`RptSpWeekly`) | Tabel mingguan; deviasi hijau/merah; bar Biaya vs Budget |
| `212336_23_0ef0.jpg` | (Engineering) Realized Calib. Report (`RptTcRealized`) | Tabel Planning/Realization/Unrealization/% Realization; bar realisasi + penanda target; bar % |

Prinsip: **struktur, kolom, dan pasangan grafik ORS dipertahankan persis** supaya
Dept Head membaca tanpa belajar ulang; yang dinaikkan kelasnya adalah
tipografi, warna semantik, keterbacaan sumbu, dan perilaku mobile. Kelemahan
ORS yang terlihat di screenshot tidak disalin: label sumbu-x miring tak terbaca,
batang budget masa depan memenuhi grafik harian, budget selalu merah seolah
buruk, dan tabel terpotong tanpa petunjuk geser di mobile.

---

## 1. Struktur Laporan

Navigasi Laporan berisi tiga kelompok, masing-masing dengan sub-tab periode.
Satu filter periode mengikat tabel, kedua grafik, dan ekspor pada layar yang
sama — yang diekspor selalu yang sedang dibaca.

```
Laporan
├─ Utility
│  ├─ Harian    (filter: Utility Group + Bulan)
│  ├─ Mingguan  (filter: Utility Group + Tahun)
│  └─ Bulanan   (filter: Utility Group + Tahun)
├─ Sparepart
│  ├─ Mingguan  (filter: Tahun)
│  └─ Bulanan   (filter: Tahun)
└─ Kalibrasi
   └─ Realisasi (filter: Bulan acuan; tabel + grafik YTD Jan–bulan acuan)
```

Urutan blok di setiap layar (persis ORS): judul → kartu Filter Data → kartu
tabel (tombol ekspor di atas tabel) → kartu grafik Biaya → kartu grafik Ratio.
Kalibrasi: filter → tabel YTD → grafik realisasi → grafik % realisasi.

Definisi minggu: Senin–Minggu (pola ORS: minggu 1 = 01–04 Jan 2026,
minggu 2 = 05–11 Jan 2026; 54 entri setahun). Minggu parsial di awal/akhir
tahun tetap tampil dengan Start/Finish Date apa adanya, tidak digabung ke
tahun sebelah.

## 2. Filter

| Filter | Harian Utility | Mingguan/Bulanan Utility | Sparepart | Kalibrasi |
|---|---|---|---|---|
| Plant | Banjarmasin (tetap, nonaktif) | sama | sama | sama |
| Utility Group | Air · Gas (LPG) · Solar · Listrik | sama | — | — |
| Month | pemilih bulan-tahun, default bulan berjalan WITA | — | — | bulan acuan YTD, default bulan berjalan |
| Year | — | pemilih tahun, default tahun berjalan | sama | — (tahun dari bulan acuan) |
| Calibration PIC | — | — | — | **tidak ditampilkan** (lihat §8) |

- Plant ditampilkan untuk kesamaan pola ORS tetapi terkunci "Banjarmasin":
  ESS satu plant, tidak ada pilihan lain yang jujur untuk ditawarkan.
- Utility Group memetakan meter ESS yang ada: Air = PDAM Produksi;
  Gas = LPG Usage; Solar = Solar Usage; Listrik = Listrik WBP + LWBP
  digabung (usage kWh dijumlah, biaya dijumlah, tarif tampil = tarif
  campuran Total ÷ Usage).
- Perubahan filter langsung memuat ulang tabel + grafik (tanpa tombol
  "Search Data" terpisah yang bisa membuat layar basi); status filter
  tersimpan di URL agar tautan bisa dibagikan dan tombol Back bekerja.
- Selama memuat: skeleton pada kartu tabel/grafik, filter tetap bisa diubah;
  gagal muat: pesan + tombol "Coba lagi" di kartu yang gagal, bukan halaman kosong.

## 3. Kolom tabel — persis pola ORS

Header teal, teks putih, rata tengah; angka rata kanan; kolom periode rata
kiri/tengah. Semua angka format Indonesia (ribuan titik, desimal koma),
2 desimal untuk Rp dan usage, 2 desimal ratio.

### 3.1 Utility Harian (satu baris per tanggal dalam bulan terpilih)

`Week · Date · Day · Meter Value (satuan) · Usage (satuan) · Tariff/satuan (Rp) · POC (pcs) · Total Tariff (Rp) · Ratio (satuan/1.000 pcs) · Target Budget · Target Ratio · Budget Deviation · Status`

- Satuan mengikuti grup: Air M3, Gas Kg (dengan MMBtu sebagai kolom pendamping
  kecil di bawah Usage, dihitung kg × 0,043506105 — bukan dari kolom Report ORS),
  Solar Liter, Listrik kWh (sesudah Multiply ×1.000).
- Meter Value hanya untuk meter Flow (Air, Listrik); grup Usage (Gas, Solar)
  menampilkan "—", bukan angka karangan.
- Day dalam Bahasa Indonesia (Senin–Minggu), menggantikan Tuesday dst. di ORS.
- Tanggal masa depan dalam bulan berjalan: baris tampil redup dengan "—" pada
  Usage/Total/Ratio (belum terjadi ≠ nol), tetap ikut ekspor sebagai kosong.

### 3.2 Utility Mingguan (satu baris per minggu dalam tahun terpilih)

`Week · Start Date · Finish Date · Meter Value (satuan) · Usage (satuan) · Tariff/satuan (Rp) · POC (pcs) · Total Tariff (Rp) · Ratio (satuan/1.000 pcs) · Target Budget · Target Ratio · Budget Deviation · Status`

Meter Value = nilai meter pada Finish Date; Usage/Total/POC = jumlah dalam
minggu; Tariff = Total ÷ Usage (tarif campuran bila tarif berubah di tengah
minggu). Paginasi 10 baris seperti ORS hanya di desktop; mobile gulir
berkelanjutan dengan header lengket (lihat §7).

### 3.3 Utility Bulanan (transpos, mengikuti pola Monthly ORS)

Kolom: `Month · Jan · Feb · … · Des · Total`. Baris: `Usage · Biaya ·
Budget · Ratio · Target`. Bulan yang belum terjadi: kolom "—". Baris Total =
jumlah Jan–bulan berjalan (bukan proyeksi setahun).

### 3.4 Sparepart Mingguan (satu baris per minggu)

`Week · Start Date · Finish Date · Good Issue (Rp) · POC (pcs) · Amount (Rp) · Ratio (Rp/pcs) · Target Budget · Target Ratio · Budget Deviation`

- Good Issue = nilai pemakaian sparepart yang disetujui dalam minggu itu
  (issue berstatus approved; yang harganya belum ditetapkan tidak masuk
  sebagai Rp0 — dihitung terpisah sebagai catatan di bawah tabel:
  "n pemakaian tanpa harga, tidak termasuk Amount").
- Di screenshot ORS Amount selalu sama dengan Good Issue. ESS mempertahankan
  kedua kolom demi pola baca, dengan Amount = Good Issue, sampai ada komponen
  biaya lain yang nyata. Jangan mengisi selisih karangan.
- Ratio sparepart = Amount ÷ POC (Rp/pcs), bukan per 1.000 pcs — persis ORS
  (target ORS 26,00). Label satuan wajib tertulis di header agar tidak
  tertukar dengan ratio utility.

### 3.5 Sparepart Bulanan (transpos persis ORS)

Kolom: `Month · Jan · … · Des · Total`. Baris: `Biaya · Budget · Ratio ·
Target`. Sel Biaya merah bila Biaya > Budget bulan itu; sel Ratio merah bila
Ratio > Target (pola ORS: Jun/Jul merah pada Biaya, Apr 26,30 merah pada
Ratio). Warna merah pada sel transpos memakai bobot 600; sel normal 400.

### 3.6 Kalibrasi Realisasi (YTD)

ORS membandingkan antar-plant; ESS satu plant, jadi sumbu perbandingan
diganti bulan: kolom `Jan · Feb · … · bulan acuan · Total (YTD)`, baris
persis ORS:

`Planning/Target · Realization · Unrealization · % Realization`

- Planning = jumlah jadwal kalibrasi jatuh tempo pada bulan itu;
  Realization = yang berstatus selesai/terealisasi; Unrealization = yang
  lewat jatuh tempo dan belum terealisasi (angka > 0 merah, pola ORS);
  % Realization = Realization ÷ Planning × 100, 1 desimal.
- Bulan berjalan ditandai "berjalan" — % rendah di bulan berjalan bukan
  kegagalan, dan tidak diwarnai merah.
- Di bawah tabel: daftar alat belum terealisasi bulan acuan (kode, nama,
  lokasi, jatuh tempo) agar angka Unrealization bisa ditindaklanjuti —
  ORS berhenti di angka; ini tambahan premium yang datanya sudah ada di ESS.

## 4. Budget, target, deviasi — tanpa karangan

Fakta data ESS saat ini: anggaran sparepart **bulanan** sudah ada sebagai
pengaturan Administrator (`BudgetHistory`, berlaku per bulan efektif, dengan
alasan penetapan). **Belum ada**: budget utility per grup, target ratio
utility, target ratio sparepart, dan aturan pembagian budget bulanan ke
mingguan/harian. Angka ORS di screenshot (target ratio Air 0,18; sparepart
26,00; budget harian Air Rp236.254,96) adalah milik ORS — **tidak disalin**
menjadi nilai ESS.

Keputusan spec:

1. Tambah pengaturan Administrator "Target & Budget Laporan" mengikuti pola
   yang sudah ada (riwayat append-only, berlaku prospektif, alasan wajib):
   per Utility Group dan Sparepart — target ratio + satuan, dan budget
   bulanan utility per grup. Tanpa penetapan ini, laporan tidak menampilkan
   angka budget/target apa pun.
2. Keadaan belum diatur adalah keadaan sah, bukan error: kolom Target
   Budget/Target Ratio/Budget Deviation menampilkan "Belum diatur" (satu kali
   sebagai catatan di atas tabel, kolomnya disembunyikan), grafik hanya
   seri Biaya/Ratio, tidak ada warna hijau/merah. Dilarang mengisi 0 atau
   menyalin target ORS sebagai placeholder.
3. Rumus setelah diatur, dinyatakan eksplisit di catatan kaki tabel:
   - `Budget Deviation = Target Budget − Biaya aktual`. Positif = hemat
     (hijau), negatif = lewat (merah) — persis tanda ORS.
   - Target Budget periode diturunkan dari satu sumber yang dipilih owner
     saat penetapan: (a) budget bulanan dibagi rata per hari kalender lalu
     dijumlah per periode, atau (b) target ratio × POC periode
     (× tarif untuk utility). Pilihan ini **keputusan owner yang masih
     terbuka** — screenshot ORS tidak memperlihatkan rumusnya, jadi ESS
     tidak menebaknya. Sampai dipilih, kolom mingguan/harian budget
     sparepart tidak ditampilkan; bulanan memakai budget bulanan yang ada.
   - Status: "Hemat" bila deviasi ≥ 0, "Lewat" bila < 0. Kata selalu tampil
     bersama warna (tidak mengandalkan warna saja).
4. POC kosong pada suatu periode → Ratio "—" dan, bila budget diturunkan dari
   POC, Target Budget/Deviasi ikut "—". Biaya tetap tampil apa adanya.
5. Deviasi hijau/merah hanya pada kolom Budget Deviation dan Status; kolom
   lain tidak diwarnai per sel kecuali aturan transpos bulanan §3.5 dan
   Total Tariff harian yang melewati Target Budget hari itu (pola ORS:
   03-Des merah) — itu pun hanya bila budget harian memang diatur.

## 5. Grafik

Dua grafik berpasangan di setiap layar Utility/Sparepart, judul persis pola
ORS: "Biaya Pemakaian {Grup/Sparepart} (Rp) {Periode}, Plant Banjarmasin"
dan "Ratio Pemakaian {Grup} ({satuan}/1.000 pcs) {Periode}, Plant
Banjarmasin" (sparepart: Rp/pcs).

### 5.1 Bar Biaya vs Budget (grouped bar)

- Dua batang per periode: Biaya (teal ESS) dan Budget (abu netral dengan
  tepi lebih gelap). ORS mewarnai budget merah penuh — itu membuat budget
  terlihat seperti pelanggaran; versi premium mempertahankan pasangan
  batang yang sama tetapi merah hanya untuk bagian Biaya yang melewati
  Budget (segmen atas batang Biaya diwarnai merah bila Biaya > Budget).
- Sumbu-Y mulai dari 0, label ringkas "Rp jt" (mis. 2,5 jt), gridline
  horizontal tipis saja, tanpa gridline vertikal.
- Periode masa depan/belum ada data: tidak ada batang Biaya, batang Budget
  tampil sebagai outline putus-putus redup — memperbaiki grafik harian ORS
  yang dipenuhi batang budget merah untuk tanggal yang belum terjadi.
- Mingguan setahun = 54 kelompok batang: batang tipis tanpa label nilai;
  label sumbu-x hanya tiap 4 minggu (M1, M5, M9, …), tidak dimiringkan.
  Harian sebulan: label tanggal tiap 2–3 hari. Bulanan: Jan–Des.
- Ketuk/hover satu kelompok: tooltip berisi periode, Biaya, Budget, deviasi
  (+kata Hemat/Lewat). Legenda di bawah grafik: Biaya · Budget · Lewat budget.

### 5.2 Garis Ratio vs Target

- Garis Ratio teal-ungu ESS dengan titik per periode; garis Target lurus
  merah tipis membentang penuh, berlabel "Target {nilai}" di ujung kanan —
  persis pola ORS, label ditambah agar nilai target terbaca tanpa tooltip.
- Titik ratio yang melewati target diwarnai merah dan sedikit lebih besar;
  segmen garis di atas target ikut merah. Periode tanpa POC: garis putus
  (celah), bukan turun ke nol.
- Sumbu-Y tidak dipaksa mulai 0 untuk ratio (beda dengan bar), tetapi batas
  bawah/atas diberi ruang napas dan target selalu di dalam rentang tampil.
- Tanpa target terdaftar: hanya garis Ratio, judul tetap sama, catatan
  "Target belum diatur" di bawah judul grafik.

### 5.3 Grafik Kalibrasi

- Grafik 1 "Realisasi Kalibrasi Jan ~ {Bulan}-{Tahun} (YTD)": batang hijau
  Realization per bulan, segmen merah Unrealization menumpuk di atasnya,
  penanda garis oranye pendek Planning/Target di puncak batang (pola ORS),
  label nilai hanya pada Planning dan Unrealization > 0.
- Grafik 2 "% Realisasi Kalibrasi … (YTD)": batang hijau % per bulan dengan
  label % di atas batang, garis acuan 100% (Planning penuh) berlabel "100%".
  Garis target % lain hanya bila owner menetapkannya; nilai garis oranye di
  screenshot ORS tidak terbaca dan tidak ditebak.
- Bulan berjalan: batang berarsir/beroutline dengan label "berjalan".

## 6. Ekspor

Tombol di atas tabel persis ORS: **Export to Excel · Export to PDF · Print**
(label boleh dwibahasa konsisten dengan UI ESS; fungsi sama).

- Ekspor selalu mencerminkan filter yang sedang tampil; nama berkas:
  `Laporan-{Utility|Sparepart|Kalibrasi}-{Grup}-{Periode}.xlsx/.pdf`.
- Excel: sel angka sebagai angka (bukan teks), header teal, freeze pane di
  bawah header dan kolom periode, lebar kolom cukup, baris judul + ringkasan
  filter + sumber budget/target (atau "belum diatur") + waktu unduh WITA di
  atas tabel. Hari/periode kosong = sel kosong, bukan "Belum diisi" dan
  bukan 0.
- PDF/Print: A4 landscape untuk tabel mingguan/harian, header tabel berulang
  di tiap halaman, kedua grafik ikut tercetak sesudah tabel dengan judul dan
  legenda, footer nomor halaman + filter + waktu cetak. Warna deviasi tetap
  terbaca di cetak hitam-putih karena tanda +/− dan kata Hemat/Lewat ikut.
- Ekspor tidak pernah memuat budget/target yang belum diatur sebagai angka.

## 7. Tipografi & tata letak — tidak bold semua

Satu keluarga sans yang sudah dipakai ESS; hierarki dari ukuran + bobot
terbatas, bukan menebalkan segalanya. Hanya tiga bobot: 400, 500, 600.

| Peran | Ukuran | Bobot | Catatan |
|---|---|---|---|
| Judul layar | 20px | 600 | rata kiri, letter-spacing −0,01em |
| Judul kartu/grafik | 15px | 600 | rata kiri (ORS tengah; kiri lebih cepat dipindai) |
| Label filter | 13px | 500 | di atas/ samping kontrol |
| Header tabel | 12px | 600 | putih di atas teal, rata tengah, boleh 2 baris |
| Isi tabel | 13px desktop / 12,5px mobile | 400 | angka `tabular-nums`, rata kanan |
| Deviasi & Status | sama isi | 600 | satu-satunya sel berbobot 600; hijau/merah + kata |
| Catatan kaki/sumber | 12px | 400 | warna muted |
| Sumbu & legenda grafik | 11px | 400 | muted; label target 11px 600 merah |
| Tooltip grafik | 12px | 400, nilai 600 | |

- Baris tabel bergaris bawah hairline, zebra sangat tipis tiap baris genap
  (pola ORS), tinggi baris ≥ 40px agar mudah diketuk.
- Input filter di mobile 16px (mencegah zoom otomatis iOS); kontrol lain
  mengikuti skala UI ESS.
- Warna semantik tetap: teal = aktual/utama, abu = budget/pembanding,
  hijau = hemat/terealisasi, merah = lewat/belum terealisasi, oranye =
  penanda planning kalibrasi. Merah tidak dipakai sebagai warna seri biasa.

### Desktop (≥1024px)

- Filter satu baris (Plant · Grup · Periode), tabel penuh tanpa gulir
  horizontal, dua grafik bertumpuk selebar kartu (masing-masing ±320px
  tinggi) agar sumbu-x mingguan tetap terbaca; paginasi tabel 10/25/50.
- Kolom pertama (Week/Month) dan header lengket saat tabel digulir vertikal.

### Mobile (390px, acuan QA)

- Filter menumpuk 2 kolom ringkas dan bisa dilipat; sub-tab periode berupa
  segmented control yang bisa digeser.
- Tabel: gulir horizontal di dalam kartu saja (halaman tidak ikut bergeser),
  kolom Week/Date lengket di kiri dengan bayangan tepi sebagai petunjuk
  geser, header lengket di atas. Tidak ada kolom yang disembunyikan diam-diam.
- Grafik tinggi ±240px, label sumbu-x ditipiskan lebih agresif, tooltip
  muncul saat ketuk dan hilang saat ketuk di luar; legenda tetap di bawah.
- Tombol ekspor menjadi satu tombol "Ekspor" yang membuka menu
  Excel/PDF/Print agar tidak memakan lebar tabel.
- Bukti selesai: screenshot 390px tiap sub-tab + uji fungsi nyata (ganti
  grup/bulan/tahun, ekspor terbuka) — bukan hanya "API health OK".

## 8. Yang sengaja tidak disalin dari ORS

- Perbandingan antar-plant kalibrasi dan filter Calibration PIC: ESS satu
  plant dan jadwal kalibrasi ESS tidak punya field PIC. Filter PIC hanya
  ditambah bila field PIC benar-benar ditambahkan ke data kalibrasi —
  bukan filter hiasan.
- Nilai target/budget ORS (0,18; 26,00; budget harian) sebagai nilai awal.
- Batang budget merah penuh, label sumbu miring, batang masa depan penuh,
  dan paginasi yang menyembunyikan konteks di mobile.
- Istilah Inggris pada isi (Tuesday, Saving/Over): diganti Bahasa Indonesia;
  nama kolom dipertahankan karena itu pola baca yang sudah dikenal Dept Head.

## 9. Keputusan terbuka untuk owner

1. Sumber Target Budget mingguan/harian: bagi rata budget bulanan per hari
   kalender, atau target ratio × POC? (§4.3)
2. Nilai target ratio tiap Utility Group dan Sparepart, serta budget bulanan
   utility per grup — ditetapkan Administrator lewat pengaturan baru (§4.1).
3. Apakah garis acuan % realisasi kalibrasi cukup 100%, atau ada target %
   resmi lain? (§5.3)

Sampai ketiganya diputuskan, implementasi berjalan dengan keadaan
"belum diatur" yang jujur — laporan tetap lengkap untuk Biaya, Ratio,
deviasi bulanan sparepart (budget bulanan sudah ada), dan realisasi kalibrasi.

## 10. Pemetaan skill → aturan → keputusan

| Skill | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| diagram-design | "Highest-quality move is usually deletion"; aksen/fokal maks 1–2 elemen; target density 4/10; legenda di strip bawah, bukan melayang di area grafik | Merah dicabut dari seri Budget (bukan sinyal), hanya muncul sebagai segmen lewat-budget + garis target; legenda selalu di bawah grafik (§5.1); tidak ada kartu ringkasan tambahan di luar pola ORS |
| diagram-design | Bila tabel menyampaikan hal yang sama, pilih tabel; grafik untuk pola, tabel untuk angka persis | Tabel ORS dipertahankan utuh sebagai sumber angka persis; grafik hanya pasangan Biaya/Budget dan Ratio/Target, tanpa grafik dekoratif lain (§1, §5) |
| diagram-design | Frame statis tanpa interaksi harus membawa semua fakta (ekspor/print menangkap frame itu) | Nilai target tertulis sebagai label di ujung garis dan di catatan kaki, bukan hanya tooltip; PDF/Print memuat tabel + kedua grafik + ringkasan filter (§5.2, §6) |
| chart-designer | Grouped bar untuk perbandingan multi-seri; line untuk tren waktu; sumbu bar mulai dari nol; skala konsisten | Biaya vs Budget = grouped bar sumbu-0; Ratio vs Target = line; % kalibrasi = bar dengan garis acuan (§5) |
| chart-designer | Data-ink ratio: hapus gridline tak perlu; judul deskriptif; sumbu berlabel satuan; warna bertujuan, ≤7 warna, ramah buta warna | Gridline vertikal dihapus, label "Rp jt", satuan di judul/header, palet semantik 5 warna tetap, deviasi selalu disertai tanda + kata Hemat/Lewat (§4.3, §5, §7) |
| chart-designer | Tooltip untuk detail; label jelas tanpa konteks tambahan | Tooltip per periode berisi Biaya/Budget/deviasi; label sumbu ditipiskan, bukan dimiringkan (§5.1) |
| better-typography | Sedikit bobot/ukuran; di bawah 18px bobot ≥400; hierarki dari skala peran | Hanya 400/500/600; tabel 400, header & deviasi 600, tidak ada bold menyeluruh (§7) |
| better-typography | `tabular-nums` pada kolom angka; line-height unitless; letter-spacing em | Semua kolom angka tabular rata kanan; judul −0,01em (§7) |
| better-typography | Input mobile 16px; lantai ukuran UI 12–14px; teks tetap bisa dipilih | Input filter mobile 16px, sumbu grafik 11px hanya untuk label grafik, isi tabel ≥12,5px (§7) |
