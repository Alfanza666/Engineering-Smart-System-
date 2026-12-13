# Laporan Transformasi UI/UX ESS + Kesiapan Operator Senin 14 Des 2026

Tanggal: 12 Des 2026. Live: https://ess.alfanza.my.id (VPS 1 port 3200, Go).
Referensi: `workspace/user/files/209977_0_iyy1.png`, dipoles warna Sari Roti
biru `#0A2A8F` + emas `#E9B44C`, merah hanya panah tren + kritis.

## Yang berubah

- **Beranda ala referensi**: sapaan + tanggal + pill status operasional,
  4 KPI tile nyata (Utility tercatat n/5, Good Issue menunggu, material stok
  kosong, POC hari ini), kartu Biaya Sparepart (ring % disetujui + sparkline
  7 hari + "Budget bulanan belum ditetapkan" jujur, bukan persen karangan),
  Pemakaian Utility 4 kotak (Listrik WBP+LWBP, Air PDAM, Gas LPG kg+Mmbtu,
  Solar) dengan ikon + tren merah vs periode lalu + tab Hari ini/Minggu
  ini/Bulan ini, kartu Peringatan operasional dari data nyata (meter belum
  diisi, Good Issue menunggu, stok kosong, SUSPECT, kalibrasi bulan ini).
- **Utility terpadu**: satu halaman, 5 field (LWBP, WBP, Air, Gas kg, Solar
  Liter), angka sebelumnya + hitung pemakaian/biaya langsung per field,
  pratinjau semua, satu tombol "Simpan semua", konfirmasi SUSPECT, cegah
  submit dobel. Bug lama diperbaiki: Solar tipe Usage kini pemakaian Liter
  langsung persis ORS (sebelumnya tersimpan baseline 0).
- **Input Barang Masuk**: kartu khusus hanya tampil untuk Admin Sparepart;
  backend `POST/GET /api/sparepart/stock-in` menolak Administrator+Operator
  403 sebelum decode. Validasi qty/Pcs bulat/harga/tanggal, stok bertambah,
  audit `stock_in`, riwayat barang masuk.
- **Header**: pencarian global (modul+material), pusat notifikasi dari
  peringatan nyata, profil+role+keluar. Sidebar desktop grouping
  Operasional/Monitoring/Administrator + collapsible. Bottom nav mobile
  tetap, safe-area.
- **Antrean sinkronisasi ORS (backend saja)**: setiap input utility/POC/
  Good Issue/barang masuk + koreksi utility/POC otomatis membuat record
  `pending` berisi data persis untuk ORS, dalam transaksi persist yang sama
  (input tidak bisa tersimpan tanpa antrean). API Administrator saja:
  `GET /api/ors-queue?status=pending`, `POST /api/ors-queue/{id}`
  `{status: done|failed|pending, note}`. **Tidak ada tulisan/status ORS di
  UI operator** (koreksi owner 21:31; grep UI = 0). Luna memantau antrean
  dan menginput ke ORS lewat browser perangkat owner.
- **PM/CM/WO disimpan** (owner 21:23): komponen workload/tasklist/upcoming-PM
  disiapkan sebagai CSS + fungsi render dorman tidak dipanggil + dokumentasi
  `qa/transform-design-spec.md` §8. Tidak tampil di UI live, tanpa data palsu.

## Bukti

- Playwright staging (data salinan ORS, akun uji 3 role): **26/26 PASS**,
  console/page error 0 — `qa/transform/test-results.json`,
  `qa/transform-test.mjs`. Screenshot semua halaman 390px + desktop +
  berdampingan referensi: `qa/transform/` (beranda, utility, poc, sparepart
  admin, sparepart barang masuk, laporan, kalibrasi, pengguna, import,
  pengaturan, audit, notifikasi, side-by-side-390.png).
- API staging: stock-in admin 403, operator 403, sparepart 201 stok naik;
  antrean ORS: input gas+POC operator → 2 record pending payload persis,
  operator GET antrean 403, admin tandai done → pending berkurang.
- Live sesudah deploy: health ok, homepage 200 eksternal, login admin 200,
  material 1.009 stok kosong semua, readings 174, PDAM 10 Des 20.905,64
  (pemakaian 10,06), LPG 10 Des 189,37 kg, POC 41, antrean ORS kosong,
  stock-in sebagai admin 403. Backup VPS: `ess-go.bak-transform-pre`,
  `ess-data.json.bak-transform-pre`.

## Pemetaan skill/role → aturan → keputusan → bukti

- agency-agents UI Designer + UX Architect + hallmark/no-slop-ui/impeccable/
  bahasa-indonesia (dibaca worker UI) → token/kartu/tombol/form konsisten,
  tanpa slop, copy Indonesia → spec `qa/transform-design-spec.md` (1.389
  baris) → diterapkan di `qa/transform_apply*.py` → screenshot `qa/transform/`.
- agency-agents Backend + Security Architect → default-deny, least privilege
  → stock-in + antrean ORS 403 di backend → audit 37 endpoint
  `qa/transform-backend-spec.md` → uji API staging+live di atas.
- agency-agents Reality Checker (Hana) → NEEDS WORK sampai bukti visual+uji
  → rencana 106 kasus `qa/transform-qa-plan.md` → Playwright 26/26 +
  screenshot yang dilihat integrator.
- Qwen-4-Max kritik rencana: risiko slop, kontras biru/emas, regresi file
  tunggal, data live tanpa staging, RBAC sebelum UI. Diterima: staging dulu,
  backend enforcement dulu, token kontras aman, rollback backup. Ditolak:
  refactor modular/feature-flag (owner: kode Go tetap, deadline Senin).

## Kesiapan Senin 14 Des 2026

- Operator: owner buat akun lewat Pengguna (role Operator), login HP mulus
  (teruji staging 390px), input Utility terpadu + POC satu alur.
- Admin Sparepart: akun role Admin Sparepart untuk Input Barang Masuk +
  approve Good Issue. Stok awal masih kosong — diisi tim sparepart.
- Luna memantau `GET /api/ors-queue?status=pending` (login Administrator)
  dan menginput tiap record ke ORS, lalu tandai done/failed.
- Terbuka: budget bulanan sparepart + batas harian meter belum ditetapkan
  owner; master kalibrasi 154 alat menunggu export ORS owner; password
  administrator awal agar diganti owner.
