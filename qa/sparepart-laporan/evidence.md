# Evidence — Kartu Biaya ramping + Laporan gaya ORS v1.11.0 (13 Des 2026)

Spec: `spec-kartu-chart.md`, `spec-laporan-ors.md` (folder ini).
Tambahan owner 22:47–22:49 WITA: semua role + desktop, hero per role,
audit AI slop semua halaman, tabel temuan→perbaikan→bukti di DOCX.

## Keputusan yang dicatat

1. **ratioPer1000 mengikuti Observasi ORS §5.2**: hari rasio = POC +
   meter aliran (PDAM/WBP/LWBP) + LPG; Solar tidak menggugurkan hari.
   Hari Solar kosong dalam basis dihitung (`ratio_basis.solar_missing_days`)
   dan disebut di sub hero sebagai batas bawah.
2. **Basis efektif bulan berjalan** = tanggal 1–hari lengkap terakhir
   tercatat vs tanggal sama bulan lalu (Des 2026: 1–10 vs 1–10 Nov,
   persis angka terima spec). Bulan lampau = bulan penuh vs bulan penuh.
3. **Semua role** (Operator, Shift Leader, SPV, Admin Sparepart,
   Management, Administrator) melihat kartu baru di Beranda dan komposisi
   Laporan baru. Hak data tidak diperluas: data utility/POC/sparepart dan
   `/api/report/monthly` sudah bisa diakses semua role sebelumnya; yang
   berubah komposisi, bukan izin. Ini menimpa catatan spec §9.7 sesuai
   perintah owner 22:47 ("dirasakan SEMUA akun/role").
4. Ekspor bulanan = cermin layar (satu payload `buildReport` monthly);
   hari kosong sel kosong di CSV/XLSX, "belum diisi" di PDF; nama berkas
   `laporan-bulanan-YYYY-MM.*`. Unduh harian pindah ke rincian harian.

## Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| diagram-design §1 | "The highest-quality move is usually deletion." Target density 4/10 | Hapus legenda sparkline, ringkasan tren 3 statistik, caption ring 3 baris, footer terpisah, 8 tile Laporan, Ringkasan 7 hari, tab silo | probe KARTU-04, LAP-07; shots sebelum/sesudah kartu+laporan |
| diagram-design §3 + type-bar | Bar chart untuk perbandingan kategori; garis untuk tren kontinu | Pengeluaran per hari = bar harian diskrit, skala dari nol, hari nol tanpa bar | probe KARTU-02 (jumlah bar = Rp9.595.424 persis) |
| diagram-design §4–§5 | Anti legenda melayang; aksen 1–2 elemen; tanpa bayangan elemen chart | Emas hanya bar hari ini + label langsung "hari ini"; hairline pemisah | shots kartu sesudah terang/gelap/desktop |
| diagram-design §0/§5 | Jangan kirim skin default ke proyek ber-brand; token semantik | Token ESS `--chart-bar/--gold/--line/--ink/--muted`, bukan coral/paper skill, bukan teal referensi | CSS v1.11.0 di main.go, tanpa hex baru di markup chart |
| diagram-design §12 | SVG aksesibel role=img + title | Ring & tren aria menyebut basis + nominal persis | renderCost aria-label; probe KARTU-03 |
| bahasa-indonesia | Kalimat literal mudah dipindai, angka format Indonesia | Narasi "naik 7,5% menjadi Rp100.533… penggerak terbesar Gas LPG (+Rp9,65 jt)"; hero per role berbasis data | probe LAP-01, HERO-01, ROLE-* |
| no-slop-ui | Bukan grid kartu metrik bawaan; hierarki tipografi jelas | 8 tile setara → narasi → hero biaya/1.000 pcs → 2 angka → strip kelengkapan | shots laporan sesudah 390/desktop |

## Tabel temuan AI slop → perbaikan → bukti

| # | Temuan (sebelum) | Perbaikan | Bukti sebelum/sesudah |
|---|---|---|---|
| S1 | Hero generik "Ini keadaan plant Banjarmasin hari ini." semua role | Kalimat per role dari data nyata: operator = meter belum diisi/POC/antrean; Admin Sparepart = antrean persetujuan/stok habis; Management = biaya/1.000 pcs + hari lengkap | shots beranda-*-390-terang sebelum/sesudah; probe HERO-01, ROLE-* |
| S2 | Kartu: ring 100% palsu + caption 3 baris + tren 7 hari Total Rp993.158 bersaing angka utama + legenda bertele-tele + pill turun baris | Kartu ramping ≤220px: bar bulan berjalan jumlah = angka utama, ring berlabel basis / kosong "—", tanpa legenda, pill kanan atas | shots kartu-*-390-terang/gelap/desktop; probe KARTU-01..05 |
| S3 | Laporan meniru silo ORS: tab per modul, 8 tile setara, jendela 7/14 hari campur, tanpa pemilih bulan, ekspor terpisah dari layar | Satu pemilih bulan mengikat semua blok; narasi + hero + strip kelengkapan; komposisi urut biaya; rincian di bawah; ekspor = bulan tampil | shots laporan-*-390/desktop; probe LAP-01..10, EXP-01/02 |
| S4 | Sub duplikat persis: POC "Hasil produksi hari ini." ×2; Pengguna "Akun masuk memakai NIK." ×2; Catatan perubahan ×2; Pengaturan mengulang pagehead | Sub duplikat dihapus/diganti info tugas (POC = penyebut biaya/1.000 pcs; audit = terbaru di atas; tarif prospektif) | shots halaman-poc/pengguna/audit/pengaturan sebelum/sesudah |
| S5 | Meta-copy UI: Monitoring "dalam satu pandangan", "Diagram dulu, detail di tab Utility." | Diganti info data/tugas: "Hanya dibaca. Input lewat tombol Input." + "Tujuh hari terakhir; hari kosong berarti belum diisi." | shots halaman-monitoring sebelum/sesudah |
| S6 | Label chart bertabrakan: nilai maks menimpa label rata-rata; sumbu 7 hari rapat ("10Jum 11Sab") | Label rata-rata pindah ujung kanan + mask label nilai; font sumbu 7 hari 10px; emas hanya hari ini sungguhan | shots halaman-monitoring sebelum/sesudah |
| S7 | CSS mati `.costfoot/.spark-*` + label tren dirender lalu disembunyikan `display:none` | Dihapus dari markup dan CSS | grep costfoot/spark-label = 0 di main.go |

## Hasil uji staging

- Data staging = salinan data live 13 Des 2026 (pengguna diganti 6 akun QA
  per role, hanya di staging lokal; data live tidak disentuh).
- Angka terima spec: Des total Rp88.408.909, POC irisan 879.402,
  Rp100.533/1.000 pcs, delta +14,0%/+6,0%/+7,5%, penggerak Gas LPG
  +Rp9,65 jt; Nov total Rp263.061.521, POC 2.558.944, Rp102.801,
  komposisi 47,9/27,6/14,0/8,0/2,4%, Solar 13/30, LPG 6.536,25 kg =
  284,37 Mmbtu; sparepart Des Rp9.595.424, WORMGEAR VF49 52%.
- Probe: `probe.mjs` → `results.json` (diisi sesudah run final).
- Screenshot: `shots-sebelum/` dan `shots-sesudah/` — per role
  (6 role × kartu/Beranda/Laporan 390 terang), gelap 390, desktop 1280
  terang/gelap, dan 16 halaman audit 390.
