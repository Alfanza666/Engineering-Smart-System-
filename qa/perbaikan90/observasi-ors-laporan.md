# Observasi ORS + Spec Penyajian Laporan ESS (fokus Dept Head)

Tanggal: 13 Des 2026 · Peran: Laporan/ORS ESS
Sumber (tanpa akses ORS via cloud browser — dilarang & memang tidak terjangkau):
`qa/ors-data-2026-12-12.txt` (data ORS nyata read-only 12 Des 2026),
`qa/ors-import/*.csv` (hasil impor), `qa/ors-import/qa-plan.md`,
`qa/gas-ors-ui-spec.md`, `qa/audit-fix/laporan-fase2.md` (M2/M7),
`qa/audit-fix/matriks-temuan.md`, `qa/langkah2/backend-patch.md`.
Semua angka contoh di bawah dihitung ulang dari CSV impor, bukan dikarang.

## 1. Cara ORS menyajikan data (observasi)

ORS adalah sistem pencatat per modul, bukan laporan manajerial:

| Modul ORS | Yang disajikan | Kelemahan untuk Dept Head |
|---|---|---|
| Utility per meter | Tabel harian: reading, usage, biaya IDR per meter terpisah | 5 tabel terpisah; tidak ada total gabungan, tidak ada biaya/pcs, tidak ada perbandingan periode |
| POC | pcs harian (kolom Ton selalu kosong) | Tidak pernah disilangkan dengan biaya utility |
| Good Issue (Store 4000) | Baris tanggal/kode/nama/qty/harga satuan/amount | Tidak ada total periode, peringkat, atau kaitan ke anggaran |
| Master sparepart | 1.015 entri kode/nama/satuan/harga | Harga placeholder Rp1 ada (mis. G3A30050); stok tidak ikut terimpor (semua 0 di ESS) |
| Kalibrasi | Jadwal per bulan, Realization kosong, status "This Month" | Tidak ada penanda terlambat/realisasi |

Kesimpulan: nilai ESS bukan meniru tabel ORS, tapi menjawab pertanyaan
Dept Head yang ORS tidak jawab: **berapa total biaya bulan ini, naik/turun
berapa vs periode setara, berapa biaya per pcs, meter mana penggeraknya,
dan seberapa lengkap datanya.**

## 2. Master meter & rumus (terverifikasi dari data ORS)

| # | Meter | Tipe | Satuan | Multiply | Tarif | Rumus biaya |
|---|---|---|---|---|---|---|
| 1 | PDAM Produksi | Flow Meter | M3 | 1 | Rp20.000/M3 | (reading − reading kemarin) × 20.000 |
| 2 | LPG | Usage | Kg | 1 | Rp19.279/Kg | kg × 19.279; setara energi = kg × 0,043506105 Mmbtu |
| 3 | Solar | Usage | Liter | 1 | Rp15.500/Liter | liter × 15.500 |
| 4 | Listrik WBP | Flow Meter | kWh | 1.000 | Rp1.553,67/kWh | Δreading × 1.000 × 1.553,67 |
| 5 | Listrik LWBP | Flow Meter | kWh | 1.000 | Rp1.035,78/kWh | Δreading × 1.000 × 1.035,78 |

Aturan turunan yang wajib dipertahankan:

- **Tidak ada faktor m³→kg untuk LPG.** Input LPG = kg langsung ala ORS
  (`gas-ors-ui-spec.md` §1). Jangan pernah menampilkan kolom faktor konversi.
- **WBP/LWBP: usage tampil dalam kWh sesudah Multiply** (0,51 di meter =
  510 kWh). Menampilkan 0,51 sebagai "kWh" adalah kesalahan satuan —
  `ors-import/qa-plan.md` menandai ini sebagai keputusan yang harus eksplisit.
- **Tarif prospektif per tanggal reading** (`tariffOn`, laporan-fase2 M7):
  perubahan tarif tidak menghitung ulang histori. Laporan wajib menyebut
  tarif yang berlaku bila berubah di tengah periode.
- **Kolom "Report Mmbtu" ORS tidak bisa dipercaya** untuk awal Nov 2026:
  1 Nov 48,06 kg dilaporkan 11,92 Mmbtu, padahal 48,06 × 0,043506105 = 2,09.
  ESS menghitung Mmbtu dari kg × faktor, tidak mengimpor kolom Report.
- Format angka Indonesia: desimal koma, ribuan titik (258,69 kg; Rp19.279).

## 3. Angka acuan hasil hitung ulang (bukti rumus)

| Periode | PDAM | LPG | Solar | WBP | LWBP | **Total utility** | POC (pcs) | **Biaya/1.000 pcs** |
|---|---|---|---|---|---|---|---|---|
| Nov 2026 (30 hari) | 319,02 M3 · Rp6.380.400 | 6.536,25 kg · Rp126.012.364 | 2.372,60 L · Rp36.775.300 | 13.620 kWh · Rp21.160.985 | 70.220 kWh · Rp72.732.472 | **Rp263.061.521** | 2.558.944 | **Rp102.801** (Rp102,80/pcs) |
| Des 2026 tgl 1–10 | 96,45 M3 · Rp1.929.000 | 2.308,45 kg · Rp44.504.608 | 489,51 L · Rp7.587.405 | 4.800 kWh · Rp7.457.616 | 26.000 kWh · Rp26.930.280 | **Rp88.408.909** | 879.402 | **Rp100.533** (Rp100,53/pcs) |
| Nov 2026 tgl 1–10 (setara) | 117,53 M3 · Rp2.350.600 | 1.807,76 kg · Rp34.851.805 | 586,54 L · Rp9.091.370 | 4.450 kWh · Rp6.913.831 | 23.500 kWh · Rp24.340.830 | **Rp77.548.437** | 829.341 | **Rp93.506** (Rp93,51/pcs) |

Bacaan Dept Head dari tabel ini (contoh narasi yang harus bisa dihasilkan UI):
total Des 1–10 naik **+14,0%** vs Nov 1–10, POC naik +6,0%, sehingga
biaya/1.000 pcs naik **+7,5%** — penggerak terbesar LPG (+Rp9,65 jt).
Komposisi Nov: LPG 47,9%, LWBP 27,6%, Solar 14,0%, WBP 8,0%, PDAM 2,4%.

Sparepart (Good Issue Des 2026, 15 baris): total **Rp9.595.424**;
terbesar WORMGEAR VF49 Rp4.983.333 (52% total) — satu baris mendominasi,
jadi peringkat + pangsa wajib tampil, bukan hanya total.
POC Des s.d. tgl 11 = 950.744 pcs (qa-plan), tetapi utility hanya s.d.
tgl 10 → biaya/pcs **harus** memakai irisan hari yang sama (lihat §5).

## 4. Anomali data nyata yang laporan wajib tangani (bukan disembunyikan)

1. **Solar jarang terisi**: Nov hanya 13/30 hari, Des 1/10 hari. Hari tanpa
   entri ≠ pemakaian 0. Total Solar adalah total *tercatat*, labelnya
   "tercatat 13 dari 30 hari". Aturan M2 (laporan-fase2): hari kosong =
   `null`/"belum diisi", bukan Rp0, di tren, ekspor, dan `days30`.
2. **LPG 1–2 Nov sangat kecil** (48,06 & 39,74 kg vs ±240 kg/hari sesudahnya)
   — kemungkinan data parsial. Laporan tidak mengoreksi diam-diam; tandai
   hari di luar pola sebagai "periksa" bila ditampilkan per hari, dan
   perbandingan setara 1–10 harus sadar basis Nov tertekan oleh 2 hari ini.
3. **POC Ton selalu kosong** di ORS → jangan tampilkan kolom Ton kosong;
   pcs adalah satu-satunya penyebut.
4. **Harga sparepart Rp1 / stok 0 hasil impor** → nilai stok & biaya hanya
   dari harga valid (harga > Rp1, material aktif), cakupan disebut
   eksplisit ("dari X dari Y material"), sesuai H5 laporan-fase2.
5. **Kelengkapan per meter beda-beda** (PDAM/LPG/WBP/LWBP 40 hari,
   Solar 14 hari, POC 41 hari) → setiap total wajib membawa penyebut hari
   tercatatnya; total gabungan tanpa kelengkapan = menyesatkan.

## 5. Spec penyajian Laporan ESS — Dept Head

### 5.1 Urutan layar (mobile 390px dulu, desktop mengikuti)

1. **Pemilih periode** — bulan (default bulan berjalan WITA) + label basis
   perbandingan yang selalu terlihat: "dibandingkan periode yang sama,
   tanggal 1–N" (M2 `basisBulan`). Tidak ada perbandingan bulan-penuh vs
   bulan-berjalan tanpa label.
2. **Kartu keputusan (paling atas, satu layar pertama)**:
   - Total biaya utility periode berjalan + delta % vs periode setara
     (panah + kata "naik/turun" + basis, bukan warna saja).
   - Biaya per 1.000 pcs + delta % setara. Ini angka utama Dept Head;
     total rupiah tanpa penyebut produksi tidak cukup.
   - POC periode + delta % setara.
   - Kelengkapan data: "Utility tercatat X/30 hari · POC Y/30 hari"
     (per meter bila ada yang bolong, terutama Solar).
3. **Komposisi biaya per meter** — 5 baris meter: pemakaian + satuan benar
   (M3/kg/Liter/kWh sesudah Multiply), biaya, pangsa %, delta setara.
   LPG ditambah setara Mmbtu. Urut biaya terbesar (LPG → LWBP → Solar →
   WBP → PDAM pada data nyata), bukan urutan master.
4. **Tren harian** — grafik biaya harian gabungan + penanda hari belum
   diisi (kotak putus-putus/"belum diisi", bukan titik 0). Sumbu & aria
   menyebut hari kosong (M2-6). Tooltip/ketuk hari: rincian 5 meter + POC
   + biaya/1.000 pcs hari itu bila hari lengkap.
5. **Sparepart periode** — total Good Issue disetujui, jumlah baris,
   5 terbesar (nama, qty, amount, pangsa), tautan ke riwayat. Bila ada
   harga belum ditetapkan, sebut jumlahnya; jangan masukkan ke total
   seolah Rp0/Rp1.
6. **Anggaran (bila diatur)** — donut basis anggaran dengan caption
   "dari anggaran Rp…" + pembilang/penyebut; bila belum diatur, basis
   permintaan terlabel eksplisit (keputusan M7, laporan-fase2 §2.1).
   Lewat anggaran = teks, bukan hanya warna merah.
7. **Ekspor** — CSV/XLSX/PDF dari tombol UI; isi = persis layar termasuk
   label basis, hari kosong sebagai kosong (bukan 0), dan tarif berlaku.
   Nama berkas `laporan-bulanan-YYYY-MM` (pola laporan-fase4).

### 5.2 Rumus resmi

```
usage_flow   = (reading_hari_ini − reading_hari_sebelumnya) × multiply
biaya_meter  = usage × tarif_berlaku_pada_tanggal_reading
total        = Σ biaya 5 meter (hari tercatat saja; hari kosong = null)
biaya/1000   = total_hari_lengkap ÷ POC_hari_yang_sama × 1.000
delta_setara = (periode 1–N − bulan lalu 1–N) ÷ bulan lalu 1–N
```

- **Biaya/1.000 pcs basis hari lengkap yang sama** (`ratioPer1000`, M2):
  pembilang dan penyebut dari irisan tanggal yang identik. Contoh nyata:
  POC Des ada s.d. tgl 11, utility s.d. tgl 10 → penyebut 879.402 pcs
  (1–10), bukan 950.744. Melanggar ini mengecilkan biaya/pcs ±7,5% diam-diam.
- Hari "lengkap" untuk rasio = POC terisi DAN meter aliran (PDAM/WBP/LWBP)
  + LPG terisi. Solar yang jarang terisi tidak boleh menggugurkan hari
  dari rasio, tetapi totalnya tetap berlabel tercatat-sebagian; bila Solar
  kosong pada hari rasio, tampilkan catatan "Solar belum tercatat pada
  X hari dalam basis ini" agar Dept Head tahu totalnya lantai bawah.
- Perbandingan selalu tanggal sama (1–N vs 1–N); nilai bulan penuh lalu
  hanya sebagai konteks berlabel `*_full`, bukan pembanding utama.
- Pembulatan: biaya tampil rupiah bulat; biaya/1.000 pcs tampil bulat
  dengan 2 desimal di rincian (Rp100.533 / Rp100,53 per pcs). Delta 1 desimal.

### 5.3 Yang tidak boleh tampil

- JSON mentah, label parenthetical teknis ("Utility (tanpa shift)"),
  kolom Ton kosong, faktor m³→kg, usage WBP/LWBP pra-Multiply sebagai kWh.
- Angka 0 untuk hari belum diisi; tren merah/hijau tanpa kata arah+basis.
- Total stok/biaya sparepart yang memasukkan harga Rp1 sebagai nilai nyata.
- Klaim "hemat/boros" tanpa basis setara dan kelengkapan data.

### 5.4 Peran lain (ringkas, Dept Head tetap utama)

- **Management**: sama dengan Dept Head (laporan-fase4: "Manajemen / Dept Head").
- **SPV/Shift Leader**: kartu keputusan + tren + kelengkapan; tanpa pengaturan tarif/anggaran.
- **Operator**: tidak perlu laporan biaya penuh; cukup status input hari ini.
  Tarif/anggaran/material-initial = 403 untuk operator (laporan-fase2 §5).

## 6. Kriteria terima (bisa dicek integrator/QA)

1. Laporan Des 2026 (data impor): total 1–10 Rp88.408.909, POC basis
   879.402, biaya/1.000 pcs Rp100.533, delta vs Nov 1–10 +14,0% total /
   +7,5% per 1.000 pcs, label "tanggal 1–10 vs 1–10" terlihat.
2. Laporan Nov 2026: total Rp263.061.521, POC 2.558.944, Rp102.801/1.000 pcs,
   Solar berlabel tercatat 13/30 hari, LPG 6.536,25 kg = 284,37 Mmbtu.
3. Good Issue Des: Rp9.595.424, WORMGEAR VF49 teratas 52%.
4. Hari kosong tampil "belum diisi" di layar + kosong di CSV; tidak ada Rp0 palsu.
5. Ekspor dari tombol UI berisi angka yang sama dengan layar + label basis.
6. Screenshot 390px terang/gelap dilihat pemeriksa; tidak overflow.

## 7. Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| bahasa-indonesia | Istilah repo-natural, angka format Indonesia, hindari kalke | "periode yang sama, tanggal 1–N", "belum diisi", desimal koma/ribuan titik | §2, §5.1–5.2; contoh 258,69 kg, Rp19.279 |
| frontend-ui-engineering (via laporan-fase2 §5) | Jangan tampilkan data palsu sebagai fakta; state kosong eksplisit | Hari kosong `null`/"belum diisi", harga Rp1 dikeluarkan dari total + cakupan disebut | §4.1, §4.4, §5.3 |
| accessibility (via laporan-fase2 §5) | Label basis pada teks + aria, bukan warna saja | Delta = panah + kata arah + basis; aria grafik menyebut hari kosong | §5.1.2, §5.1.4 |
| api-and-interface-design (via laporan-fase2 §5) | Field aditif, basis eksplisit di API | `compare_basis`/`*_full` dipertahankan; rasio basis hari lengkap sama | §5.2 |

Catatan: spec ini bukan bukti implementasi. Integrator wajib melampirkan
file:baris + screenshot 390px + hasil probe terhadap §6 pada laporan hasil.
