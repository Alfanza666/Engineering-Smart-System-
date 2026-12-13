# Spesifikasi Grafik ESS Fase 3 — Mockup Gate (spec saja)

Role: Pekerja Grafik Fase 3. Status: spesifikasi untuk mockup Gerbang 3 dan
implementasi Fase 4. Dokumen ini **tidak mengubah `main.go`** dan tidak
mengubah rumus apa pun.

## 1. Tujuan

Menetapkan bahasa visual dan label yang jujur untuk lima permukaan grafik ESS
v1.6.0 (Fase 2 M2 basis setara sudah live, Gerbang 2 34/34):

| ID | Permukaan | Lokasi existing |
|---|---|---|
| G1 | Biaya utility tren 14 hari (batang) | Laporan › Ringkasan, `barChart` `main.go:2665`, judul statis `main.go:2131` |
| G2 | Sparkline pengeluaran sparepart 7 hari | Beranda › Biaya Sparepart, `renderCost` `main.go:2892` |
| G3 | Ring/donut anggaran vs permintaan | Beranda › Biaya Sparepart, `renderCost` `main.go:2929` |
| G4 | Tren meter 7 hari (garis) | Monitoring, `trendChart` `main.go:2694`, judul `main.go:3070` |
| G5 | Laporan 7 hari + POC 14 hari (tabel = alternatif data grafik) | `renderReport7` `main.go:3092`, `renderRepSections` `main.go:4295` |

Ditambah satu aturan label pendukung: persen perbandingan setara pada kotak
utility dan tile ringkasan (`periodDates`/`trendHtml` `main.go:2765`,
`basisBulan` `main.go:1146`).

Keberhasilan Fase 3 dinilai dari mockup, bukan kode: mockup wajib memperlihatkan
keadaan penuh, parsial 4 hari, 1 hari, kosong di tengah, lintas bulan, donut
>100%, dan donut tanpa anggaran, pada lebar 320 dan 390, terang dan gelap.

## 2. Temuan / akar masalah (keadaan v1.6.0)

Fase 2 sudah memperbaiki basis setara dan hari kosong `null` pada batang
(kotak putus-putus, `main.go:2685`) serta caption rata-rata hari tercatat
(`main.go:2692`). Sisa celah visual/label yang menjadi lingkup Fase 3:

1. **Judul ≠ alt ≠ rentang.** Judul G1 statis "Biaya utility 14 hari" tanpa
   tanggal; aria hanya "14 hari" (`main.go:2675`). Judul G4 "Tren 7 hari,
   {meter}" tanpa rentang; aria G4 tanpa rentang dan tanpa jumlah hari kosong
   (`main.go:2710`). Judul G5 menyebut bulan hari terakhir saja
   (`main.go:3104`), salah bila 7 hari lintas bulan.
2. **Garis G4 menyambung melewati hari kosong.** Titik kosong dibuang dengan
   `.filter(Boolean)` lalu garis dan area menyambung titik sebelum–sesudahnya
   (`main.go:2699`, `main.go:2707`), seolah pemakaian hari kosong diketahui.
3. **Sparkline G2 menyembunyikan 1 hari positif dan menggambar hari tanpa
   pengeluaran sebagai garis turun ke nol tanpa penanda.** Syarat tampil
   ≥2 hari bernilai >0 (`main.go:2913`); satu hari pengeluaran nyata
   dilaporkan "Belum ada pengeluaran 7 hari" — tidak benar. Aria G2 tidak
   menyebut rentang, total, maupun hari tanpa pengeluaran (`main.go:2917`).
4. **Donut G3 menyebut basis, tetapi belum menyebut bulan dan pembilang/
   penyebutnya.** Caption "dari anggaran Rp…" (`main.go:2935`) tidak memuat
   bulan; busur emas sisa tidak berlabel makna; lewat anggaran hanya terlihat
   dari persen >100 dan sisa negatif di catatan (`main.go:2938`).
5. **Warna emas bermakna ganda dalam satu grafik.** Di G1 emas = batang hari
   ini sekaligus garis rata-rata (`main.go:2681`, `main.go:2686`); di G4 emas
   = rata-rata, batas, dan titik tertinggi sekaligus (`main.go:2716`,
   `main.go:2718`, `main.go:2723`).
6. **Teks SVG menyusut di ponsel.** `viewBox` 560 dirender selebar kartu
   (~288px pada viewport 320), sehingga font 12 satuan viewBox tampil ±6px —
   tidak terbaca dan label mudah bertumpuk. Ini akar risiko label 320px.
7. **Tabel POC 14 hari membuang hari yang kosong total**
   (`.filter(...)` `main.go:4307`), sehingga rentang 14 hari tampil lebih
   pendek tanpa penjelasan. Rasio "—" tidak menyebut sebabnya per baris.
8. **Basis setara terlabel, cakupan data belum.** Persen bulan sudah memakai
   tanggal yang sama, tetapi bila hari tercatat di dua jendela berbeda
   jumlahnya, pembaca tidak diberi tahu.

## 3. Keputusan (mengikat mockup dan Fase 4)

- **D1 — Satu objek rentang, dipakai di semua label.** Setiap grafik menghitung
  sekali `{from, to, n, present, missing, firstRecorded, lastRecorded}` dan
  string rentang yang sama dipakai persis pada judul kartu, `aria-label`,
  `<title>`/`<desc>` SVG, caption, dan kepala tabel alternatif. Tidak ada
  label rentang yang ditulis ulang manual di tempat lain.
  Format rentang: sebulan `1–14 Des 2026`; lintas bulan
  `28 Nov–11 Des 2026`; lintas tahun `28 Des 2026–10 Jan 2027`.
- **D2 — Sumbu periode = jendela kalender yang diminta, posisi titik jujur.**
  Slot hari kosong tetap ada di posisi kalendernya; titik/batang tidak
  dipadatkan atau digeser mendekat. Yang menyesuaikan data adalah label
  cakupan: judul menyebut jendela, caption menyebut `tercatat X dari N hari`
  dan rentang tercatat pertama–terakhir. Memperkecil sumbu ke hari tercatat
  saja dilarang karena membuat data parsial terlihat penuh.
- **D3 — Hari kosong ditandai, bukan nol; nol tercatat dibedakan dari kosong.**
  Kosong (`null`, belum diisi): slot putus-putus/titik berongga/garis putus +
  tooltip "belum diisi". Nol tercatat (nilai 0 yang benar-benar tercatat):
  tanda padat di garis dasar + tooltip "Rp0 (tercatat)". Keduanya tidak pernah
  memakai bentuk yang sama.
- **D4 — Ambang tampil.** Grafik tren/batang/sparkline tampil bila ≥2 hari
  tercatat; 1 hari tercatat tampil sebagai satu tanda + teks nilai (bukan
  garis, bukan "belum ada"); 0 hari = keadaan kosong berteks rentang.
  Rata-rata selalu rata-rata **hari tercatat** dan dinyatakan begitu.
- **D5 — Perbandingan setara selalu menyebut basis dan cakupan.** Setiap persen
  tren memuat rentang pembanding persis (lihat §4.6). Pembanding kosong/nol
  → "—" + "belum ada pembanding {rentang}", tanpa persen karangan.
- **D6 — Donut selalu menyebut basis, bulan, pembilang, penyebut** dalam
  caption dan aria, pada kedua keadaan (anggaran diatur / belum diatur).
- **D7 — Satu warna, satu makna per grafik** (tabel peran §4.7). Emas hanya
  untuk penanda hari ini/titik terakhir. Rata-rata dan batas dibedakan oleh
  pola garis + label teks, bukan emas bersama.
- **D8 — Label dirancang pada lebar render nyata.** Mockup dan implementasi
  memakai lebar viewBox mengikuti wadah (bukan 560 tetap) sehingga font label
  tampil 11–12px nyata pada 320px. Aturan jumlah label §4.8 mengikat.
- **D9 — Tanpa pustaka grafik baru.** ESS satu berkas dengan SVG manual;
  prinsip d3-viz (skala terdefinisi, garis putus pada data hilang, alternatif
  tabel, responsif ke wadah) diterapkan tanpa menambah dependensi D3.
  Palet generik chart-designer tidak dipakai; token brand ESS yang berlaku.
- **D10 — Rumus tetap.** Semua nilai berasal dari hitungan existing:
  `utility_cost` harian `days30` (kosong = `null`), `effCost`, jumlah
  `amount` pemakaian `APPROVED`, persen donut existing, `usageDisp`/
  `gasKgOf`, rasio `biaya/(pcs/1000)` hanya hari 5 meter lengkap,
  `basisBulan`/`periodDates`. Fase 3 hanya mengubah penyajian dan label.
- **D11 — Tanpa animasi angka/garis.** Nilai akhir tampil langsung; tidak ada
  count-up atau garis menggambar yang menyembunyikan nilai sebenarnya.
  Keadaan gagal muat tidak pernah digambar sebagai Rp0/kosong.

## 4. Spesifikasi / implementasi (untuk mockup Fase 3, kode Fase 4)

### 4.0 Kontrak bersama semua grafik

- **Judul** = `{nama} {N} hari ({rentang})`, mis.
  "Biaya utility 14 hari (30 Nov–13 Des 2026)".
- **Aria-label** diawali judul yang sama persis, lalu nilai kunci:
  tertinggi + tanggal, rata-rata hari tercatat, cakupan `X dari N hari`,
  dan hari kosong bila ada. SVG `role="img"` dengan `<title>` = judul dan
  `<desc>` = kalimat aria yang sama.
- **Caption** di bawah grafik memuat: makna penanda warna/pola, cakupan,
  dan basis rata-rata. Caption tidak mengulang seluruh aria.
- **Tooltip** (`data-tip` + `<title>` per tanda): `{tanggal}: {nilai}` atau
  `{tanggal}: belum diisi`. Tooltip bukan satu-satunya jalan ke data —
  tabel G5 adalah alternatif data yang sama.
- **Sumbu Y** mulai 0 untuk batang dan garis pemakaian; 3 garis kisi
  (0, ½, maks) dengan label satuan ringkas (`rpShort` untuk rupiah,
  satuan meter untuk G4). Batas atas dibulatkan ke angka rapi
  (1/2/2,5/5 × 10ⁿ) agar label kisi tidak berupa angka ganjil; nilai batang/
  titik tidak berubah. Satuan disebut di judul/caption ("Rp per hari",
  "kWh per hari", Gas LPG "kg per hari"; Mmbtu hanya di tooltip G4).
- **Sumbu X** adalah kalender jendela; label tanggal pada tick terpilih
  selalu memuat bulan (`13 Des`), termasuk tick pertama setelah pergantian
  bulan. Hari ini ditebalkan dan disebut "hari ini" di caption/tooltip.
- **Keadaan**: memuat = teks "Memuat grafik…" di dalam kartu (kartu tidak
  hilang); gagal = teks gagal + tombol Coba lagi, tanpa grafik nol;
  kosong/1 hari sesuai D4.

### 4.1 G1 — Biaya utility tren 14 hari (batang)

- **Jenis/data**: batang vertikal 14 slot, nilai = total biaya utility per
  hari (`utility_cost`, `null` = belum diisi). Garis rata-rata hari tercatat.
- **Label**: judul D1; label nilai hanya pada batang tertinggi dan hari ini
  (satu label bila keduanya sama); label rata-rata di ujung garis bila tidak
  bertabrakan, selain itu pindah ke caption (lihat §4.8).
- **Hari kosong**: slot kotak putus-putus setinggi penanda di garis dasar,
  tooltip "belum diisi"; tidak ikut rata-rata dan tidak digambar Rp0.
- **Keadaan kosong**: <2 hari tercatat → teks
  "Data biaya belum cukup untuk grafik 14 hari (30 Nov–13 Des 2026): baru
  X hari tercatat."; 1 hari tercatat tetap menyebut tanggal dan nilainya.
- **Caption contoh**: "Emas adalah hari ini. Rata-rata Rp4,65 jt dari 4 hari
  tercatat (10–13 Des 2026); 10 hari belum diisi (kotak putus-putus)."

### 4.2 G2 — Sparkline pengeluaran sparepart 7 hari

- **Jenis/data**: sparkline garis+titik 7 slot, nilai = jumlah pemakaian
  sparepart `APPROVED` per hari. Hari tanpa pemakaian disetujui adalah
  **fakta nol pengeluaran disetujui**, bukan "belum diisi" (tidak ada
  kewajiban input harian sparepart) — labelnya wajib membedakan ini.
- **Penanda**: hari bernilai >0 = titik padat; hari tanpa pengeluaran
  disetujui = titik berongga di garis dasar dan segmen garis putus menuju
  titik itu, tooltip "Tidak ada pengeluaran disetujui". Garis tidak
  menyambung lurus melewati hari tersebut seolah nilainya di antara.
- **Label**: label samping "Pengeluaran disetujui, 7 hari ({rentang})";
  aria: "Tren pengeluaran sparepart disetujui 7 hari ({rentang}), total
  Rp… dari X hari ada pengeluaran, Y hari tanpa pengeluaran disetujui,
  tertinggi {tanggal} Rp…".
- **Keadaan**: tepat 1 hari >0 → satu titik padat + teks
  "1 hari ada pengeluaran: {tanggal} Rp…"; 0 hari >0 → teks
  "Belum ada pengeluaran disetujui 7 hari ({rentang})" tanpa garis datar.
- **320px**: label dan sparkline menumpuk vertikal (label di atas, sparkline
  selebar wadah maks 160px); tombol "Lihat detail" tidak berebut baris yang
  sama. Label tidak `nowrap` memaksa overflow.

### 4.3 G3 — Ring/donut biaya sparepart

- **Jenis/data**: ring satu nilai terhadap basisnya; persen existing tidak
  berubah. Busur terisi = bagian disetujui; sisa = trek `--line` saja.
  Busur emas sisa existing dihapus (tanpa makna berlabel).
- **Basis anggaran diatur** — caption dan aria wajib memuat bulan,
  pembilang, penyebut:
  - Caption: "dari anggaran Desember 2026 Rp5.000.000"
  - Aria: "{pct} persen, Rp{disetujui} dari anggaran Desember 2026
    Rp5.000.000 terpakai"
  - Catatan: "Sisa anggaran Rp…." atau bila lewat: "Lewat anggaran
    Rp…." (bukan sisa negatif). Persen tengah tetap persen sebenarnya
    (boleh >100); busur visual berhenti di 100% dan keadaan lewat ditandai
    warna status kritis **plus teks** "Lewat anggaran" — bukan warna saja.
- **Basis anggaran belum diatur** — basis permintaan terlabel eksplisit:
  - Caption: "dari total permintaan Desember 2026 disetujui"
  - Aria: "{pct} persen, Rp{disetujui} dari total permintaan Desember 2026
    Rp{disetujui+menunggu} disetujui. Anggaran bulanan belum diatur;
    persen ini bukan pemakaian anggaran."
  - Catatan existing dipertahankan maknanya.
- **Keadaan kosong**: belum ada permintaan dan anggaran belum diatur →
  tengah "—", caption "belum ada permintaan Desember 2026", tanpa busur.
  Anggaran diatur tetapi belum ada pemakaian → 0% sah, caption basis
  anggaran tetap tampil (0% tercatat ≠ belum ada basis).
- **Legenda**: swatch + teks kecil di bawah ring: "Disetujui" dan
  "Sisa anggaran"/"Menunggu" sesuai basis; warna tidak berdiri sendiri.

### 4.4 G4 — Tren meter 7 hari (garis)

- **Jenis/data**: garis pemakaian per hari meter terpilih (Gas LPG dalam kg),
  titik per hari tercatat, garis rata-rata hari tercatat, garis batas harian
  hanya bila batas ditetapkan owner (saat ini `LIMITS` semua 0 = tidak ada
  garis batas yang dikarang).
- **Hari kosong**: garis **putus** pada hari kosong (segmen terpisah),
  area isian tidak menyeberangi celah, titik hari kosong tidak digambar;
  tick tanggal hari kosong tetap tampil dengan penanda kecil putus-putus di
  garis dasar. Aria dan caption menyebut jumlahnya:
  "1 hari belum diisi, garis terputus pada {tanggal}."
- **Label**: judul "Tren pemakaian {meter} 7 hari ({rentang})"; aria memuat
  judul sama + tertinggi, rata-rata hari tercatat + satuan, cakupan.
  Label nilai hanya titik tertinggi; rata-rata/batas berlabel teks di ujung
  garis masing-masing dengan pola berbeda (§4.7).
- **Keadaan**: 1 hari tercatat → satu titik + teks nilai dan tanggal,
  tanpa garis; 0 hari → "Belum ada data {meter} 7 hari ({rentang})."
  Teks generik "Data belum cukup untuk tren." dilarang.
- **Skala**: Y mulai 0, ruang atas ±12% existing dipertahankan; bila batas
  jauh di atas nilai, caption menyebut "Skala mengikuti batas harian"
  agar garis yang tampak datar tidak disalahartikan.

### 4.5 G5 — Laporan 7 hari dan POC 14 hari (tabel alternatif grafik)

- **Laporan 7 hari**: judul "Biaya per hari, 7 hari ({rentang})" (bukan bulan
  hari terakhir). Semua 7 baris tampil; sel kosong "belum diisi" untuk biaya
  dan POC secara terpisah. Ringkasan menyebut cakupan keduanya:
  "Total biaya utility Rp… (X dari 7 hari tercatat)" dan
  "Total POC … pcs (Y dari 7 hari tercatat)" — total POC tidak lagi
  menjumlah hari kosong diam-diam tanpa cakupan. Baris total berlabel
  "Total 7 hari (X hari tercatat)".
- **POC 14 hari**: judul "Hasil produksi 14 hari ({rentang})"; **semua 14
  baris tampil**, hari kosong total tetap satu baris "belum diisi" (filter
  pembuang baris existing dihapus pada Fase 4). Kolom rasio: nilai hanya
  hari POC tercatat dan 5 meter lengkap; selain itu "—" dengan sebab di
  caption per keadaan yang muncul, mis. "Rasio hanya dari hari dengan POC
  tercatat dan 5 meter lengkap; hari lain ditandai —."
- **Konsistensi**: angka tabel harus sama dengan grafik pada rentang yang
  sama; tabel adalah alternatif aksesibel G1/G4, bukan hitungan kedua.
- **320px**: tanggal ringkas `13 Des`, angka tabular rata kanan,
  "belum diisi" boleh membungkus dua baris, tidak terpotong; tidak ada
  gulir horizontal untuk tabel 3–4 kolom ini.

### 4.6 Perbandingan setara terlabel basis (kotak utility + tile)

- Bulan berjalan: "Naik 4,2% · 1–13 Des 2026 vs 1–13 Nov 2026 (tanggal yang
  sama)". Minggu: rentang 7 hari vs 7 hari sebelumnya dengan tanggal persis.
  Hari ini: "vs kemarin ({tanggal})"; pembanding bukan kemarin karena data
  terakhir lebih lama → sebut tanggal data pembandingnya, bukan "kemarin".
- Cakupan berbeda: tambahkan "tercatat 11/13 hari vs 13/13 hari" pada
  caption/aria (persen tidak diubah rumusnya, tetapi pembaca tahu
  cakupannya tidak sama). Pada kotak sempit, cakupan cukup di aria +
  caption kartu, persen dan basis tetap terlihat.
- Pembanding kosong/nol: "— belum ada pembanding {rentang pembanding}".
- Tabel meter ringkasan: kepala kolom menyebut kedua rentang, mis.
  "Bulan ini (1–13 Des)" dan "Bulan lalu (1–13 Nov)", bukan hanya kolom
  pembanding yang berlabel.

### 4.7 Warna: peran brand dan status (token existing, terang/gelap)

| Peran | Token | Pemakaian | Bukan untuk |
|---|---|---|---|
| Seri utama | `--chart-bar` (#00268C / gelap #7FA0EE) | batang biasa, garis tren, busur donut, titik biasa | status |
| Penanda hari ini / titik terakhir | `--gold` (#E9B44C), teks `--gold-ink` | batang hari ini, titik terakhir sparkline, titik tertinggi G4 bila hari ini | rata-rata, batas, sisa donut |
| Rata-rata | `--muted`/`--ink`, garis putus-putus panjang + label "Rata-rata …" | garis referensi G1/G4 | seri data |
| Batas harian | `--warning`/`--warning-ink`, garis putus-putus pendek + label "Batas …" | hanya bila batas ditetapkan | rata-rata |
| Hari kosong | `--muted`, pola putus-putus/berongga + teks | slot/titik kosong semua grafik | nilai nol tercatat |
| Lewat anggaran / kritis | `--danger` + teks sebab | donut >100%, pill kritis existing | tren naik biasa |
| Tren utility naik/turun | `--trend-red` + panah arah + teks basis | persen perbandingan (keputusan owner: merah = tren, arah dibaca dari panah/teks) | menyatakan baik/buruk sendirian |
| Kisi/sumbu/trek | `--line`, label `--muted` | kisi 3 garis, garis dasar, trek donut | data |

Aturan: maks 3 warna data per grafik; setiap warna bermakna ditemani label
teks/pola (tidak mengandalkan warna saja); teks di atas emas memakai
`--ink`/`--gold-ink`, bukan putih; varian gelap memakai token gelap yang
sudah ada, bukan warna baru. Warna meter (`--meter-air`, `--meter-gas`)
tetap untuk chip identitas meter, tidak menjadi warna seri grafik.

### 4.8 Label tidak tumpang tindih pada 320px

Anggaran ruang: viewport 320 → isi kartu ±288px; sumbu Y ±52px, plot ±228px.

- Font label tampil nyata 11–12px (viewBox mengikuti wadah, D8); label nilai
  12–13px tebal. Tidak ada teks grafik di bawah 11px nyata.
- G1 14 slot: lebar slot ±16px, batang 9–10px. Label X maks **4**
  (slot 1, 5, 9, 14) berjarak ≥56px; format `30 Nov`. Label nilai maks 2
  dan hanya bila jarak horizontalnya ≥64px; bila tertinggi dan hari ini
  berdekatan, tampilkan label hari ini saja (nilai tertinggi tetap di aria/
  caption/tooltip).
- G4 7 titik: label X maks 4 (hari 1, 3, 5, 7). Label rata-rata dan batas
  tidak boleh berada pada pita Y yang sama di ujung kanan; bila jarak
  vertikalnya <16px, label rata-rata pindah ke caption dan garisnya tetap
  berlegenda di caption.
- Label rata-rata G1 tidak menabrak label nilai batang tertinggi: bila
  bertabrakan, label rata-rata pindah ke caption (garis tetap tampil).
- Judul kartu boleh membungkus 2 baris; rentang tidak terpotong dan tidak
  mengecil di bawah ukuran judul. Caption membungkus normal.
- Tidak ada label miring/vertikal, tidak ada singkatan tanggal ambigu
  (`13/12`), tidak ada label yang keluar dari kartu pada 320 maupun 390.

### 4.9 Contoh data parsial 4 hari tetap jujur (wajib ada di mockup)

Contoh ilustrasi mockup (bukan data live): jendela 30 Nov–13 Des 2026,
biaya utility tercatat hanya 4 hari terakhir.

| Tanggal | Keadaan | Nilai |
|---|---|---|
| 30 Nov–9 Des 2026 (10 hari) | belum diisi | — (slot putus-putus) |
| 10 Des 2026 | tercatat | Rp4.200.000 |
| 11 Des 2026 | tercatat | Rp4.800.000 |
| 12 Des 2026 | tercatat | Rp4.500.000 |
| 13 Des 2026 (hari ini) | tercatat, emas | Rp5.100.000 |

- Judul: "Biaya utility 14 hari (30 Nov–13 Des 2026)"
- Aria: "Biaya utility 14 hari (30 Nov–13 Des 2026), tertinggi 13 Des 2026
  Rp5,1 jt, rata-rata hari tercatat Rp4,65 jt, tercatat 4 dari 14 hari
  (10–13 Des 2026), 10 hari belum diisi"
- Caption: "Emas adalah hari ini. Rata-rata Rp4,65 jt dari 4 hari tercatat
  (10–13 Des 2026); 10 hari belum diisi (kotak putus-putus)."
- Rata-rata = 18.600.000 / 4 hari tercatat, **bukan** /14. Batang berada di
  4 slot kanan pada posisi kalendernya; 10 slot kiri putus-putus; sumbu X
  tetap 30 Nov–13 Des; tidak ada persen tren yang diklaim dari data ini.
- Varian yang sama untuk G4: 7 hari dengan 4 titik tercatat dan 1 hari
  kosong di tengah → garis putus di hari kosong, caption cakupan 4 dari 7.
  Untuk G2: 4 hari ada pengeluaran, 3 hari titik berongga. Untuk G3 data
  parsial berarti bulan berjalan: caption menyebut bulan dan tanggal
  berjalan, mis. "dari anggaran Desember 2026 Rp5.000.000 (per 13 Des)".

## 5. Bukti (pemetaan skill → aturan → keputusan → bukti)

| Skill | Aturan spesifik | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| chart-designer | Pemilihan jenis: batang untuk perbandingan antarhari, garis untuk tren waktu, sparkline untuk tren ringkas, donut untuk proporsi dengan total di tengah | G1 batang 14 hari, G4 garis 7 hari, G2 sparkline, G3 ring berpersen tengah; tidak ada jenis baru | §4.1–§4.4; jenis existing dipertahankan (`barChart` `main.go:2665`, `trendChart` `main.go:2694`) |
| chart-designer | Judul deskriptif, sumbu berlabel satuan, batang mulai 0, skala konsisten | Judul memuat rentang, satuan di judul/caption, Y mulai 0, batas atas rapi | D1, §4.0 |
| chart-designer | Warna bertujuan, maks ±7 warna, pertimbangkan buta warna | Maks 3 warna data/grafik, satu warna satu makna, makna ditemani pola+teks; palet generik skill ditolak demi token brand | D7, D9, §4.7 (token `main.go:1293`) |
| chart-designer | Label jelas untuk pembaca tanpa konteks; alt text | Aria diawali judul+rentang yang sama, nilai kunci dan cakupan disebut | D1, §4.0, contoh §4.9 |
| d3-viz | Validasi data sebelum visualisasi; pisahkan nilai hilang dari nilai sah | Model hari `null` vs 0 tercatat vs tanpa pengeluaran dibedakan sebelum menggambar | D3, §4.1–§4.4 |
| d3-viz | Garis hanya menyambung data yang terdefinisi (konsep `defined()`) | G4/G2 garis putus pada hari kosong, area tidak menyeberangi celah | §4.2, §4.4; celah existing `main.go:2699` |
| d3-viz | SVG aksesibel: `role="img"`, `<title>`, `<desc>`, alternatif tabel data | Ketiganya wajib; tabel G5 adalah alternatif data grafik | §4.0, §4.5 |
| d3-viz | Responsif mengikuti ukuran wadah (ResizeObserver/viewBox wadah) | viewBox mengikuti lebar kartu, font nyata 11–12px, aturan label 320 | D8, §4.8; akar masalah §2.6 |
| d3-viz | Skala dan sumbu terdefinisi eksplisit (domain, tick, format) | Domain kalender jendela, tick X maks 4, kisi Y 3 garis, format `rpShort`/satuan | D2, §4.0, §4.8 |

Bukti konteks: Fase 2 M2 live v1.6.0 dan basis setara existing
(`laporan-fase2.md` §4, `basisBulan` `main.go:1146`); dokumen ini spec saja,
`main.go` tidak diedit.

## 6. Risiko / belum terverifikasi

- Mockup belum dibuat; spec ini belum membuktikan label 320px benar-benar
  muat. Gerbang 3 menilai mockup pada keadaan §1 sebelum Fase 4.
- Batas harian meter belum ditetapkan owner (`LIMITS` semua 0); garis batas
  G4 hanya dispesifikasikan, tidak boleh tampil sebelum ada batas nyata.
- Anggaran sparepart live mungkin belum diatur; kedua basis donut wajib
  dimockup, bukan hanya basis anggaran.
- Mengubah viewBox mengikuti wadah menyentuh semua grafik sekaligus pada
  Fase 4; regresi label pada lebar desktop harus ikut diuji (label boleh
  bertambah di desktop, tidak boleh berkurang maknanya).
- Cakupan tercatat pada persen perbandingan menambah panjang label; bila
  mockup 320 membuktikan tidak muat, cakupan pindah ke caption/aria sesuai
  §4.6 — basis rentang tidak boleh yang dikorbankan.

## 7. Langkah berikut / gerbang

1. Mockup Fase 3 (UI/Brand/Tipografi/Grafik/UX/Copy) memakai spec ini:
   keadaan penuh, parsial 4 hari (§4.9 persis), 1 hari, kosong di tengah,
   lintas bulan, donut >100% dan tanpa anggaran; lebar 320 dan 390;
   terang dan gelap.
2. Gerbang 3 (Finish Gate) memeriksa: judul=aria=caption satu rentang;
   hari kosong berpenanda bukan nol; garis putus di hari kosong; donut
   menyebut basis+bulan+pembilang/penyebut; persen menyebut basis setara;
   tidak ada label tumpang tindih/terpotong pada 320; warna sesuai peran
   §4.7.
3. Lulus Gerbang 3 → Fase 4 mengimplementasikan ke `main.go` tanpa mengubah
   rumus (D10), lalu screenshot 320/390/540/desktop dan probe regresi
   Gerbang 1–2 sebelum deploy.
