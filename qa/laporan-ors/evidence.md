# Evidence — Laporan pola ORS v1.12.0 (13 Des 2026)

## Temuan website ORS langsung (baca saja, 23:26–23:35 WITA, via Luna)
- Pola umum: Filter Data → Export Excel/PDF/Print → tabel sortable + baris
  total → grafik Biaya vs Budget (kolom berkelompok) + Ratio vs Target
  (garis + garis target), legenda switch, menu grafik.
- Daily Utility: filter Plant readonly/Utility Group Air-Gas-Solar-Listrik/
  Month; Week|Date|Day|Meter|Usage|Tariff|POC|Total Tariff|Ratio|
  Target Budget|Target Ratio; Ratio=Usage/POC×1000; satuan Air M3,
  Gas Mmbtu, Solar Liter, Listrik Kwh.
- Weekly Utility: + Budget Deviation/Achieve Save-Over, Ratio Deviation/
  Achieve; Deviation=Target−Aktual.
- Monthly Utility pivot Jan–Des+Total: Biaya|Budget|Usage|Ratio|Target
  Ratio; 3 grafik.
- Daily Sparepart: Good Issue|POC|Amount|Ratio Rp/pcs=Amount/POC|
  Target Budget|Target Ratio 26. Weekly + deviation/achieve; Monthly
  pivot Biaya|Budget|Ratio|Target.
- Realized Calibration: Plant semua/PIC/Month; YTD Planning|Realization|
  Unrealization|%Realization; Monthly pivot Jan–Des|YTD|%YTD, %Target 98.
- Inkonsistensi ORS diperbaiki di ESS: skala tarif Listrik ×1000, judul
  grafik tertinggal saat ganti group, kolom Amount duplikat, total ikut
  pagination.
- Target Budget/Ratio ESS hanya bila owner menetapkan; angka ORS tidak
  disalin sebagai target ESS. Mekanisme target disiapkan (budget bulanan
  sparepart yang sudah ada tampil di pivot Bulanan).

## Temuan owner 23:25 → perbaikan → bukti
| # | Temuan | Perbaikan | Bukti |
|---|---|---|---|
| L1 | Tidak ada perbedaan signifikan, menu Laporan berantakan | Struktur ORS: Utility/Sparepart/Kalibrasi × Harian/Mingguan/Bulanan, Filter→Export→tabel→2 grafik | shots sebelum/sesudah semua role+desktop; probe U-*/S-*/K-* |
| L2 | Visualisasi ORS belum diterapkan | Bar Biaya vs Budget + garis Ratio vs Target tiap layar, legenda bawah | shots sesudah; probe chart tampil |
| L3 | Font bold semua, tidak rapi/elegan/premium | Hanya 400/500/600, isi tabel 400 tabular rata kanan, header teal 600 | probe ROLE td bold 0/288 |
| L4 | Target/budget karangan dilarang | Kolom deviasi hanya bila budget diatur; catatan "belum diatur" jujur | probe U-TARGET |
| L5 | Ekspor tidak cermin layar | Export Excel/PDF/Print tabel yang sedang tampil | probe EXP 200 xlsx/pdf/csv |

## Pemetaan skill → aturan → keputusan → bukti
| Skill | Aturan | Keputusan | Bukti |
|---|---|---|---|
| diagram-design | deletion, aksen 1–2, legenda strip bawah | Narasi/hero/tile dihapus dari Laporan; merah hanya lewat-budget/target | shots sesudah |
| chart-designer | grouped bar sumbu-0, line tren, data-ink | Bar Biaya vs Budget, garis Ratio vs Target, gridline horizontal saja | shots grafik |
| better-typography | sedikit bobot, tabular-nums, input mobile 16px | 400/500/600, tabel 400 | probe bold 0/288 |

## Hasil uji staging
- Data staging = salinan data live 13 Des 2026, pengguna diganti 6 akun QA.
- Probe `probe.mjs` → 26/26 PASS (semua tab, ekspor, 6 role, gelap, overflow 0).
- Screenshot `shots-sebelum/` + `shots-sesudah/` per role, desktop, gelap,
  tab Utility Mingguan/Sparepart Mingguan+Bulanan/Kalibrasi.
- Gerbang independen: `gerbang-independen.md`.
