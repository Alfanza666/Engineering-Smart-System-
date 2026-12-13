# Rencana Uji QA — Gas LPG disamakan dengan ORS (Usage kg)

- **Peran:** QA Reality Checker (agency-agents, Hana)
- **Tanggal rencana:** 12 Des 2026 (WITA)
- **Status awal: NEEDS WORK** — belum ada bukti implementasi yang diuji. Status hanya
  naik bila seluruh bukti wajib di §7 ada dan bisa dicek ulang. Klaim "sudah sama
  ORS", "health OK", atau screenshot saja **bukan** bukti lulus.
- **Lingkup dokumen ini:** rencana uji + daftar risiko/regresi saja.
  Dokumen ini tidak mengubah `main.go` dan tidak menyatakan perbaikan sudah jadi.
- **Kode yang dirujuk:** `~/workspace/goals/engineering-smart-system-build/ess-go/main.go`
  (4.275 baris saat rencana ditulis; nomor baris di bawah adalah kondisi *sebelum*
  perbaikan, untuk menunjukkan titik yang harus berubah/dibuktikan).
- **Oracle (sumber kebenaran):** `qa/ors-data-2026-12-12.txt` (data ORS nyata,
  read-only, 12 Des 2026) dan `qa/ors-import/utility-usage.csv` (riwayat import kg).

---

## 1. Spesifikasi target (persis ORS, dari owner)

| Aspek | Target |
|---|---|
| Master LPG | Tipe **Usage**, satuan **Kg**, Multiply 1,00 |
| Input harian | **Usage kg langsung** per tanggal — bukan angka meter kumulatif, bukan selisih reading |
| Tarif | **Rp19.279/kg** → biaya hari = kg × 19.279 |
| Laporan | Konversi **Kg → Mmbtu × 0,043506105** |
| Yang dihapus | Jalur meter **m³ + faktor kg/m³** dari UI dan input (termasuk Pengaturan faktor gas) |
| Riwayat | Import kg ORS yang sudah ada tetap **utuh** (tidak berubah nilai/biaya) |

Di luar lingkup (tidak boleh ikut berubah): PDAM Produksi (Flow Meter M3,
Rp20.000/M3), Solar (Usage Liter, Rp15.500/Liter), Listrik WBP/LWBP (Flow Meter
Kwh, Multiply 1.000). PDAM tetap m³ — jadi "grep m3 = nol" **bukan** kriteria;
yang harus nol adalah m³/faktor **untuk gas**.

### 1.1 Kondisi sekarang (bukti sebelum perbaikan)

- Seed meter 2: `{ID: 2, Name: "LPG Usage", Unit: "M3", Tariff: 19279, BillingUnit: "Kg"}`
  (`main.go:198`) — satuan baca m³, tarif per kg.
- `applyCost` (`main.go:424-441`): gas non-`LegacyKg` → `UsageM3 = Usage`;
  faktor nil → `UsageKg = nil`, `Cost = nil`, status `faktor_belum_ditetapkan`;
  faktor ada → kg = m³ × faktor, biaya = kg × tarif.
- `calc` (`main.go:543-545`): reading gas baru ditempeli faktor konfigurasi saat itu;
  rantai previous/usage/baseline/SUSPECT berbasis selisih angka meter.
- UI: label "Angka meter gas saat ini (m³)" + `gasHint` faktor (`main.go:1342-1349`),
  form Pengaturan "Faktor konversi gas (kg per m³)" (`main.go:1160-1172`),
  endpoint `PUT /api/config/gas-factor` (`main.go:3268-3305`).
- Laporan: kolom "Pemakaian (kg)" + teks "belum bisa dihitung (faktor gas belum
  ditetapkan)" dan flag `gas_cost_unknown` (`main.go:3008-3042`, `3061-3119`);
  **belum ada Mmbtu sama sekali** di kode.
- Riwayat import sudah benar bentuknya: `utility-usage` untuk meter 2 mengisi
  `LegacyKg=true, UsageOnly=true, Unit="Kg", UsageKg=usage` (`main.go:2782-2793`),
  sehingga `applyCost` melewati cabang gas dan biaya = kg × 19.279.

### 1.2 Oracle angka (dihitung dari data ORS, bukan ditebak)

| Kasus | kg | Biaya = kg × 19.279 | Mmbtu = kg × 0,043506105 |
|---|---:|---:|---:|
| 1 Des 2026 (ORS) | 258,69 | Rp4.987.284,51 | 11,2546 → tampil 11,25 |
| 10 Des 2026 (ORS) | 189,37 | Rp3.650.864,23 | 8,2388 → tampil 8,24 |
| 3 Nov 2026 (ORS) | 303,19 | Rp5.845.200,01 | 13,1906 (lihat peringatan §1.3) |
| Uji sintetis | 100,00 | Rp1.927.900,00 | 4,3506105 |
| Uji sintetis | 1,00 | Rp19.279,00 | 0,043506105 |
| Uji sintetis | 0,00 | Rp0,00 | 0 |

Total riwayat import yang wajib utuh sesudah perbaikan
(dari `qa/ors-import/utility-usage.csv`, meter 2):

| Periode | Hari | Total kg | Total biaya | Total Mmbtu (dari total kg) |
|---|---:|---:|---:|---:|
| Nov 2026 | 30 | 6.536,25 | Rp126.012.363,75 | 284,3668 |
| 1–10 Des 2026 | 10 | 2.308,45 | Rp44.504.607,55 | 100,4317 |

Pembanding regresi meter lain dari file yang sama: Solar Nov 2026 = 13 hari,
2.372,60 Liter; Solar Des 2026 = 1 hari (4 Des), 489,51 Liter.

### 1.3 Peringatan oracle — Mmbtu ORS Nov tidak selalu = kg × faktor

Di `qa/ors-data-2026-12-12.txt`, Mmbtu laporan ORS untuk Des 2026 cocok dengan
kg × 0,043506105 (258,69 → 11,25), tetapi beberapa hari Nov **tidak** cocok,
mis. 1 Nov: 48,06 kg → ORS 11,92 (formula: 2,09); 3 Nov: 303,19 kg → ORS 12,01
(formula: 13,19). Biaya Nov tetap cocok kg × 19.279.

Konsekuensi uji:

- Jangan jadikan Mmbtu Nov ORS sebagai expected value per hari tanpa penjelasan.
- Kriteria yang diuji: Mmbtu ESS = kg ESS × 0,043506105 (formula owner), dengan
  aturan pembulatan yang dinyatakan eksplisit oleh integrator (lihat G-30).
- Integrator/owner wajib mencatat: apakah selisih Nov itu artefak laporan ORS
  (mis. periode/akumulasi lain) — dicatat sebagai temuan, bukan ditiru diam-diam.

### 1.4 Keputusan yang harus dinyatakan integrator sebelum uji (bukan ditebak QA)

1. **Pembulatan:** biaya disimpan berapa desimal (ORS tampil 2 desimal; `round()`
   sekarang 4 desimal, `main.go:211-216`); Mmbtu tampil berapa desimal di UI,
   laporan harian, bulanan, CSV/XLSX/PDF; total bulanan Mmbtu = total kg × faktor
   atau jumlah Mmbtu harian yang sudah dibulatkan (selisihnya nyata, harus dipilih).
2. **Nol kg:** boleh disimpan (hari tanpa pemakaian) atau ditolak? Beda dengan
   "belum diisi" — laporan harus membedakan keduanya.
3. **Batas wajar (SUSPECT/batas atas):** ambang kg/hari dan perilaku konfirmasi.
   Riwayat nyata 39,74–303,19 kg/hari; batas rantai lama 10.000 (`main.go:520-526`)
   tidak otomatis tepat untuk usage kg.
4. **Data gas m³ lama di live** (bila ada reading meter 2 non-`LegacyKg`/non-
   `UsageOnly`, `MeterInitial[2]`, atau `gas_factor_*` di store): dimigrasi,
   dipertahankan sebagai arsip, atau dihapus dengan persetujuan owner? Dilarang
   menafsir ulang angka m³ sebagai kg.
5. **Nama label:** ORS "LPG", seed "LPG Usage", UI "Gas LPG" (`METER_LABEL`,
   `main.go:1234`). Satu label konsisten; import per nama meter tidak boleh putus.
6. **Endpoint lama** `PUT /api/config/gas-factor` dan field `gas_factor_*` di
   `/api/config`: dihapus (404/410) atau dipertahankan read-only? Frontend lama
   yang ter-cache tidak boleh error diam-diam.

---

## 2. Pemetaan skill → aturan → keputusan → bukti yang harus ada

Sesuai gerbang bukti skill di `~/AGENTS.md`: menyebut nama skill bukan bukti.
Setiap baris di bawah wajib dibuktikan integrator/QA dengan artefak yang bisa
dicek; laporan tanpa pemetaan ini ditolak.

| Skill / role (file yang dibaca) | Aturan spesifik | Keputusan untuk perbaikan gas ini | Bukti yang harus ada |
|---|---|---|---|
| agency-agents — Reality Checker (`~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md`) | "Default to NEEDS WORK"; "Never certify production ready without complete screenshot evidence"; cross-check klaim terhadap file, screenshot, dan `test-results.json`; klaim "zero issues" = red flag | Status perbaikan = **NEEDS WORK** sampai paket bukti §7 lengkap; uji perjalanan nyata login → input gas kg → beranda → laporan → export, bukan hanya API/health | Screenshot 390px + desktop tiap layar terdampak, `test-results.json` hasil run nyata (bukan ditulis tangan), transkrip API, daftar PASS/FAIL per ID uji §3 |
| agency-agents — Reality Checker (file sama) | "Specification vs. Implementation": kutip spec, bandingkan dengan bukti, nyatakan gap | Spec §1 dibandingkan baris-per-baris dengan perilaku live; selisih Mmbtu Nov (§1.3) dicatat sebagai gap oracle, bukan disembunyikan | Tabel spec vs hasil di laporan akhir + catatan keputusan §1.4 yang sudah dijawab |
| agency-agents — Reality Checker (file sama) | Automatic-fail: broken user journey, inkonsistensi antar-device, elemen interaktif tidak berfungsi | Satu saja dari: input gas masih minta m³, biaya gas nil/"belum terhitung", riwayat kg berubah, laporan tanpa Mmbtu → **FAIL**, tidak bisa ditawar skor total | Bukti negatif juga dilampirkan (grep jalur m³ gas, respons API gas tanpa field faktor) |
| agency-agents SKILL (`~/workspace/custom-skills/agency-agents/SKILL.md`) | Baca file role penuh sebelum bertindak; critical rules role adalah non-negotiable | QA memakai aturan Reality Checker di atas apa adanya, termasuk default NEEDS WORK | Dokumen ini menyebut file role yang dibaca; laporan akhir mengutip aturan yang dipakai |
| bahasa-indonesia (`~/workspace/custom-skills/bahasa-indonesia/SKILL.md`) | Bahasa Indonesia jelas/alami untuk keluaran pengguna; jangan ubah fakta/format teknis demi gaya; istilah teknis tetap akurat | Copy UI gas: "Pemakaian gas hari ini (kg)", tarif "Rp19.279/kg", tanpa label teknis parenthetical dan tanpa istilah "faktor konversi" tersisa; angka format Indonesia (koma desimal, titik ribuan) konsisten | Screenshot copy UI 390px + grep teks UI lama ("faktor konversi", "kg per m³", "Angka meter gas") = tidak ada untuk gas |
| no-slop-ui (`~/workspace/custom-skills/no-slop-ui/SKILL.md`) | Hanya untuk deliverable UI; tidak boleh mengalahkan kebutuhan produk/kebenaran data; pakai warna/sistem yang ada | Perubahan UI gas sebatas label/satuan/field dalam sistem visual ESS yang ada — bukan redesain, bukan kartu/form baru yang mencolok; kebenaran kg/biaya/Mmbtu di atas tampilan | Screenshot sebelum/sesudah layar Utility + Beranda 390px; tidak ada elemen dekoratif baru yang menggeser hierarki 4 kotak Utility |
| Gerbang mutu UI/website owner (`~/AGENTS.md`, aturan owner — bukan skill) | UI tidak diserahkan tanpa screenshot mobile 390px yang dilihat + uji fungsi nyata (login + alur utama); JSON mentah/form polos = ditolak | Gate lulus mensyaratkan screenshot 390px **dan** alur input gas nyata sampai tersimpan & tampil di laporan | Screenshot 390px (gambar termuat penuh sebelum capture) + bukti alur simpan→tampil; nama file screenshot dicantumkan di laporan |

---

## 3. Rencana uji

Konvensi: setiap uji dicatat PASS/FAIL/BLOCKED dengan bukti (respons API,
screenshot, file export, atau output grep). Uji destruktif/input uji dilakukan di
staging atau tanggal uji yang disepakati — **jangan** mengotori data live tanpa
rencana pembersihan/koreksi yang diaudit. Toleransi angka: biaya ±Rp0,01,
kg persis seperti input, Mmbtu sesuai aturan pembulatan §1.4.1.

### 3.1 Master meter & API

| ID | Uji | Expected |
|---|---|---|
| G-01 | `GET /api/meters` | Meter 2: satuan Kg, tarif 19279, Multiply 1; tidak ada field faktor gas yang dipakai UI. Meter 1/3/4/5 tidak berubah (PDAM M3/20000, Solar Liter/15500, WBP 1553,67×1000, LWBP 1035,78×1000) |
| G-02 | `GET /api/config` | Tidak lagi menjanjikan/mewajibkan faktor gas; tidak ada `gas_note` berbunyi "Meter LPG dibaca m3…" (`main.go:3264`) |
| G-03 | `PUT /api/config/gas-factor` (admin) | Sesuai keputusan §1.4.6 (404/410/ditolak jelas); tidak bisa lagi mengubah biaya gas apa pun |
| G-04 | Grep kode gas | Tidak ada jalur aktif m³+faktor untuk meter 2: `GasFactorKgPerM3`, `usage_m3`, `faktor_belum_ditetapkan`, `setGasFactor`, `gasHint` faktor — kecuali sisa kompatibilitas historis yang dinyatakan eksplisit + terbukti tidak terpakai. PDAM m³ tetap ada dan tidak ikut terhapus |

### 3.2 Input harian kg (alur utama)

| ID | Uji | Expected |
|---|---|---|
| G-05 | Buka Utility → pilih Gas LPG (390px + desktop) | Label field = pemakaian kg hari itu; tidak ada "angka meter (m³)", tidak ada hint faktor; tarif tampil Rp19.279/kg |
| G-06 | Pratinjau input 258,69 kg tanggal kosong | Pemakaian 258,69 kg, biaya Rp4.987.284,51, Mmbtu 11,25 (sesuai pembulatan); tidak ada baris m³/faktor; status bukan BASELINE |
| G-07 | Simpan input G-06, muat ulang halaman | Tersimpan sebagai usage kg tanggal itu; tampil sama sesudah reload dan sesudah restart service (persistensi store) |
| G-08 | Input pertama sesudah perbaikan (belum ada data gas hari itu / meter dianggap baru) | **Tidak** menjadi BASELINE pemakaian 0 — usage kg langsung dihitung penuh. Ini regresi paling berbahaya dari logika rantai lama (`calc` baseline, `main.go:506-512`) |
| G-09 | Input tanggal lampau di antara dua hari gas yang sudah ada | Hanya hari itu yang terisi; usage/biaya hari sebelum & sesudah **tidak berubah** (tidak ada recalc rantai selisih). Bandingkan snapshot sebelum/sesudah |
| G-10 | Input duplikat meter+tanggal yang sama | Ditolak jelas (atau diarahkan ke koreksi); tidak ada baris ganda, total tidak dobel |
| G-11 | Format angka Indonesia: `258,69`, `1.000,5` (bila diizinkan), `258.69` | Perilaku konsisten & dinyatakan; tidak ada yang terbaca 25869 atau 258 (salah tafsir koma/titik = biaya meleset 100×) |
| G-12 | Nilai tepi: 0, negatif, kosong, teks, sangat besar (mis. 100.000 kg), NaN/Inf via API | Sesuai keputusan §1.4.2–3; negatif/kosong/teks ditolak dengan pesan Indonesia yang jelas; nilai raksasa ditolak/dikonfirmasi, tidak tersimpan diam-diam |
| G-13 | Nilai jauh di atas kebiasaan (mis. 3× rata-rata 7 hari terakhir, pola SUSPECT lama) | Perilaku sesuai keputusan §1.4.3 dan konsisten antara pratinjau, simpan, dan pesan konfirmasi (satuan kg, bukan m³) |
| G-14 | Role: operator bisa input; viewer/tanpa login tidak bisa input/pratinjau | Sama seperti sebelum perbaikan; perbaikan gas tidak membuka endpoint baru tanpa auth |

### 3.3 Koreksi & audit

| ID | Uji | Expected |
|---|---|---|
| G-15 | Koreksi usage gas satu hari (mis. 258,69 → 250,00) dengan alasan | Usage, biaya (Rp4.819.750,00), Mmbtu (10,8765) ikut berubah; hari tetangga tidak berubah; audit mencatat sebelum/sesudah + alasan + pelaku |
| G-16 | Koreksi ke nilai lebih besar dari hari sesudahnya dan lebih kecil dari hari sebelumnya | **Diizinkan** untuk usage kg (usage harian bebas naik-turun). Handler lama menolak pola ini karena menganggap Value kumulatif (`main.go:3543-3554`) — harus terbukti sudah tidak berlaku untuk gas (dan Solar) |
| G-17 | Koreksi tanpa alasan / nilai negatif | Ditolak; data tidak berubah |
| G-18 | Koreksi riwayat import ORS (LegacyKg/UsageOnly) | Berhasil dan konsisten seperti G-15, atau ditolak dengan alasan produk yang dinyatakan — tidak boleh "sukses" tetapi usage/biaya diam-diam tetap lama. Jebakan lama: handler mengubah `Value`, tetapi cabang `UsageOnly` di `recalcMeter` (`main.go:574-583`) tidak menyinkronkan `Usage` dari `Value` |

### 3.4 Beranda, tren, riwayat

| ID | Uji | Expected |
|---|---|---|
| G-19 | Kotak Gas LPG di Beranda (390px) hari dengan data | Angka besar kg hari itu, biaya hari itu; tidak ada "m³", "kg belum terhitung", "faktor belum ditetapkan" |
| G-20 | Kotak Gas LPG hari tanpa data | Keadaan "belum diisi" jujur; tidak menampilkan kg/biaya hari lain seolah hari ini; panah naik/turun vs pembanding benar satuan kg |
| G-21 | Grafik tren gas | Sumbu/tooltip satuan kg; titik riwayat import dan input manual baru satu skala yang sama (tidak ada titik m³ lama yang mengecilkan skala) |
| G-22 | Daftar riwayat utility | Baris gas: tanggal, kg, biaya; tidak ada "angka meter … m³" untuk gas; baris PDAM/WBP/LWBP tetap angka meter, Solar tetap Liter |

### 3.5 Laporan & Mmbtu

| ID | Uji | Expected |
|---|---|---|
| G-23 | Laporan harian tanggal berdata gas (mis. 1 Des 2026 dari riwayat) | Gas: 258,69 kg, Rp4.987.284,51, Mmbtu 11,25; total biaya utility **termasuk** gas; tidak ada flag/teks "tanpa biaya gas" |
| G-24 | Laporan harian tanggal tanpa gas | Gas "belum diisi" (bukan 0 kg/Rp0 yang menyesatkan, kecuali keputusan §1.4.2 menyatakan lain); total tidak mengarang biaya gas |
| G-25 | Laporan bulanan Nov 2026 & Des 2026 | Gas Nov: 30 hari, 6.536,25 kg, Rp126.012.363,75, Mmbtu 284,37 (pembulatan §1.4.1); Des 1–10: 10 hari, 2.308,45 kg, Rp44.504.607,55, Mmbtu 100,43. Kolom tidak dobel "Pemakaian" + "Pemakaian (kg)" yang sama untuk gas |
| G-26 | Export CSV/XLSX/PDF harian & bulanan | Angka sama persis dengan laporan layar (kg, biaya, Mmbtu); Mmbtu hanya untuk gas — meter lain kosong, bukan 0 yang terbaca sebagai data; header satuan jelas |
| G-27 | Tren biaya harian di laporan bulanan | Biaya gas termasuk setiap hari berdata; tidak ada hari yang biayanya hilang karena status faktor |
| G-28 | Perbandingan bulan lalu (delta %) | Dihitung dari biaya gas yang sekarang selalu diketahui; tidak ada delta palsu akibat bulan pembanding yang dulu "unknown" |

### 3.6 Import & riwayat utuh

| ID | Uji | Expected |
|---|---|---|
| G-29 | Snapshot sebelum perbaikan vs sesudah: seluruh reading meter 2 (jumlah baris, per tanggal kg, biaya) + total §1.2 | **Identik.** 40 hari riwayat (30 Nov + 10 Des) tidak berubah satu pun; tidak ada baris hilang/dobel/berubah satuan |
| G-30 | Aturan pembulatan Mmbtu diterapkan konsisten | Nilai Mmbtu di UI, laporan, dan ketiga export sama untuk tanggal yang sama; total bulanan mengikuti aturan §1.4.1 yang dinyatakan |
| G-31 | Import ulang `utility-usage.csv` yang sama (idempoten) | Semua baris gas (dan Solar) "dilewati/duplikat"; total tidak berubah |
| G-32 | Import `utility-usage` baris gas baru satuan kg | Masuk sebagai usage kg, biaya & Mmbtu benar; tampil sama seperti input manual |
| G-33 | Import `utility-usage` baris gas satuan salah (`m3`/`Liter`/kosong) | Ditolak/diperingatkan jelas — satuan tidak boleh diabaikan diam-diam. Kode lama mengabaikan kolom unit untuk meter 2 (`main.go:2784-2793`) |
| G-34 | Import `utility` (reading kumulatif) dengan `meter_id=2` | Ditolak dengan pesan arahkan ke pemakaian kg, atau perilaku lain yang dinyatakan — tidak boleh masuk sebagai angka meter m³ lalu ditafsir kg. Template/petunjuk import di UI diperbarui (`main.go:1139` masih menulis "2 Gas LPG (m³)") |
| G-35 | Template unduhan import | Contoh baris gas memakai kg; tidak ada contoh/petunjuk m³ untuk gas |

### 3.7 Pengaturan & sisa jalur lama

| ID | Uji | Expected |
|---|---|---|
| G-36 | Layar Pengaturan (admin, 390px) | Form faktor gas hilang; baseline meter flow (PDAM/WBP/LWBP) tetap bisa diatur; tidak ada field kosong/rusak, tidak ada tombol mati |
| G-37 | Baseline/initial meter 2 lama (bila ada di store) | Tidak memengaruhi usage kg sesudah perbaikan (keputusan §1.4.4); dibuktikan dengan input G-06 sesudahnya |
| G-38 | Data gas m³ lama (bila ada di live) | Sesuai keputusan §1.4.4; tidak tampil sebagai kg, tidak masuk total kg/Mmbtu secara diam-diam, audit/arsip jelas |
| G-39 | Cache frontend lama memanggil API baru | Tidak error putih/JSON mentah; pesan muat ulang yang jelas bila kontrak berubah |

### 3.8 Regresi meter lain & sistem

| ID | Uji | Expected |
|---|---|---|
| G-40 | PDAM: input angka meter, pratinjau, simpan, koreksi | Selisih m³ × Rp20.000 benar; rantai previous/baseline/SUSPECT tetap bekerja |
| G-41 | Solar: input usage Liter + riwayat import | Biaya Liter × Rp15.500; total Nov/Des §1.2 utuh; koreksi Solar tidak kena aturan monoton kumulatif |
| G-42 | WBP/LWBP: input angka meter | Usage tampil × Multiply 1.000 dalam biaya (tarif 1.553,67 / 1.035,78); tidak tertukar satu sama lain |
| G-43 | POC, Sparepart/Good Issue, Kalibrasi, login/logout, pengguna | Alur utama tetap jalan; tidak ada regresi dari penghapusan kode gas bersama (fungsi bersama `applyCost`/`calc`/`recalcMeter`/`aggregate` disentuh perbaikan ini) |
| G-44 | Build & jalan dari luar seperti owner mengakses | `go vet`/build bersih; versi di UI naik (Semantic Versioning) + changelog; health + login + alur gas nyata dari URL live/staging yang dinyatakan |
| G-45 | Rollback | Backup store + binary sebelum deploy tersedia; prosedur kembali dinyatakan dan, bila memungkinkan, diuji di staging — riwayat kg tidak hilang saat rollback |

---

## 4. Daftar risiko & regresi

| ID | Risiko | Dampak | Cara deteksi (uji) |
|---|---|---|---|
| R-01 | Input manual baru dimodelkan `UsageOnly` tanpa `LegacyKg` → jatuh ke cabang gas `applyCost` lama → biaya nil "faktor belum ditetapkan" | Gas manual tidak pernah terbiaya; laporan total kurang | G-06, G-23; periksa respons API `cost` tidak null |
| R-02 | Logika baseline rantai lama tertinggal → input gas pertama jadi pemakaian 0 | Hari pertama hilang dari biaya/Mmbtu | G-08 |
| R-03 | `recalcMeter` rantai selisih diterapkan ke usage kg → sisip/koreksi satu hari mengubah hari tetangga | Riwayat ORS berubah diam-diam | G-09, G-15, G-29 snapshot |
| R-04 | Koreksi mengubah `Value` tetapi `Usage`/`UsageKg`/biaya tidak sinkron (jebakan `UsageOnly` lama) | Koreksi tampak sukses, angka tetap lama | G-15, G-18 |
| R-05 | Aturan monoton kumulatif pada koreksi menolak usage naik-turun wajar | Operator tidak bisa membetulkan data gas/Solar | G-16 |
| R-06 | Angka m³ lama / `MeterInitial[2]` / faktor tersimpan ditafsir ulang sebagai kg | Total kg, biaya, Mmbtu melonjak palsu | G-29, G-37, G-38; inventaris store sebelum deploy |
| R-07 | Penghapusan field `gas_factor_*` memutus JS lama (`gasFactor()`, `applySettings`) → layar error/kosong | Utility/Beranda rusak total, bukan hanya gas | G-04, G-39; console error = FAIL |
| R-08 | Tarif dobel sumber: seed backend vs `GAS_PRICE=19279` hardcode frontend (`main.go:1214`) tidak sinkron | UI dan laporan beda biaya | G-01, G-06, G-23 bandingkan tiga tempat |
| R-09 | Salah tafsir desimal Indonesia (koma/titik) di input, pratinjau (query `value`), atau import | Biaya meleset 100×/1000× | G-11, G-32 |
| R-10 | Pembulatan Mmbtu tidak dinyatakan: harian vs bulanan vs export beda; total jumlah-bulat ≠ total-kg×faktor | Laporan tidak bisa direkonsiliasi ke ORS | G-25, G-26, G-30 |
| R-11 | Mmbtu Nov ORS dijadikan expected padahal tidak cocok formula (§1.3) | QA "gagal" palsu atau integrator meniru artefak ORS | §1.3; keputusan tertulis sebelum uji |
| R-12 | Import reading kumulatif meter 2 masih diterima | Jalur m³ hidup lagi lewat pintu belakang import | G-34, G-35 |
| R-13 | Satuan import gas salah tetap diterima karena kolom unit diabaikan | Data Liter/m³ masuk sebagai kg | G-33 |
| R-14 | Kolom laporan dobel/ambigu ("Pemakaian" dan "Pemakaian (kg)" sama, Mmbtu menempel ke meter lain) | Laporan salah baca, export salah tafsir | G-25, G-26 |
| R-15 | Fungsi bersama disentuh: `applyCost`, `calc`, `recalcMeter`, `aggregate`, `multOf` dipakai semua meter | PDAM/Solar/WBP/LWBP ikut rusak (Multiply, baseline, biaya) | G-40 s.d. G-43 wajib, bukan opsional |
| R-16 | Nama meter berubah memutus import per nama / label UI tidak konsisten ("LPG" vs "Gas LPG") | Import gagal atau operator salah pilih meter | G-01, G-05, G-32 |
| R-17 | Deploy tanpa backup store/binary; migrasi store tidak bisa dibalik | Riwayat kg hilang permanen | G-45; bukti backup sebelum deploy |
| R-18 | Uji input di live mengotori data produksi | Laporan owner tercemar angka uji | §3 konvensi; tanggal uji + pembersihan teraudit |
| R-19 | Sisa copy lama di UI/template/pesan error ("faktor konversi", "m³" untuk gas) | Operator tetap mengira input m³; spec owner tidak terpenuhi | G-05, G-35, G-36; grep teks |
| R-20 | `gas_cost_unknown`/teks "belum termasuk gas" tertinggal di laporan | Total diragukan padahal gas sudah terhitung | G-23, G-25 |

---

## 5. Urutan pelaksanaan yang disarankan

1. **Sebelum kode disentuh:** snapshot store live (inventaris reading meter 2:
   jumlah, `LegacyKg`/`UsageOnly`/m³, `MeterInitial[2]`, `gas_factor_*`) +
   total oracle §1.2; jawab keputusan §1.4.
2. **Sesudah implementasi di staging:** G-01 s.d. G-04 (kontrak/grep), lalu alur
   utama G-05 s.d. G-14, koreksi G-15 s.d. G-18, tampilan G-19 s.d. G-22,
   laporan G-23 s.d. G-28, import/riwayat G-29 s.d. G-35, pengaturan
   G-36 s.d. G-39, regresi G-40 s.d. G-45.
3. **Deploy:** backup dulu (R-17), lalu ulangi minimal G-05, G-06/G-07 (tanggal
   aman), G-19, G-23, G-29, G-40 di live dan lampirkan buktinya.
4. **Penilaian ulang Reality Checker** hanya dari paket bukti §7; satu
   automatic-fail (§2) = tetap NEEDS WORK berapa pun jumlah PASS lain.

## 6. Kriteria lulus (semua wajib)

- [ ] Input gas = usage kg langsung; tidak ada jalur m³+faktor di UI, input,
      import, Pengaturan, maupun API aktif.
- [ ] Biaya gas selalu kg × Rp19.279 (tidak pernah nil/"belum terhitung" untuk
      hari berdata); Mmbtu = kg × 0,043506105 dengan pembulatan yang dinyatakan.
- [ ] Riwayat import 40 hari identik sebelum/sesudah (G-29) dan import idempoten.
- [ ] Koreksi gas bekerja dua arah naik/turun, teraudit, tetangga tidak berubah.
- [ ] Laporan harian/bulanan + CSV/XLSX/PDF konsisten satu sama lain dan dengan UI.
- [ ] Regresi PDAM, Solar, WBP, LWBP, POC/Sparepart/Kalibrasi/login lulus.
- [ ] Screenshot 390px + desktop dan `test-results.json` nyata terlampir (§7).

## 7. Paket bukti wajib untuk penilaian ulang

1. `test-results.json` hasil run otomatis (per ID G-01…G-45: PASS/FAIL/BLOCKED
   + bukti), bukan ringkasan tulis tangan.
2. Screenshot 390px (gambar termuat penuh): Utility input gas, Beranda kotak gas,
   Laporan (dengan Mmbtu), Pengaturan tanpa faktor gas, riwayat gas.
   Screenshot desktop untuk layar yang sama minimal Utility + Laporan.
3. Transkrip API: `GET /api/meters`, pratinjau + simpan gas, koreksi gas,
   laporan harian/bulanan JSON, respons penolakan G-03/G-34.
4. File export CSV/XLSX/PDF contoh harian + bulanan yang diuji di G-26.
5. Snapshot sebelum/sesudah riwayat meter 2 (G-29) + total oracle §1.2.
6. Output grep jalur m³/faktor gas (G-04) dan grep copy lama (R-19).
7. Bukti build/deploy: perintah + hasil `go vet`/build, versi UI, changelog,
   URL yang diuji, bukti backup + prosedur rollback (G-44, G-45).
8. Jawaban tertulis keputusan §1.4 (pembulatan, nol kg, batas wajar, data m³
   lama, label, endpoint lama) dan catatan selisih Mmbtu Nov §1.3.

Tanpa paket ini: **NEEDS WORK**. Dengan paket ini pun, penilaian ulang tetap
memeriksa isi bukti — bukan menerima klaim ringkasannya.
