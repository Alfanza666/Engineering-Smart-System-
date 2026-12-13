# ESS v1.14.0 — Konversi gas berbasis meter (evidence)

Owner 14 Des 2026 04:27 WITA. Staging: salinan data live + 6 akun QA
(qaoperator/qashift/qaspv/qasparepart/qamanagement/qaadmin), sebelum
v1.13.0 port 18096, sesudah v1.14.0 port 18097.

## Rumus terverifikasi (Excel Daily_Report_Utility_2026_1_1ryy.xlsx)
- Sheet DES26: W3 "Gas", Y4 "Meteran gas (M3)", Y5 "Meteran Gas",
  Z5 "Pakai", AA5 "Kg", AB5 "Tabung". Baris 7 = 1 Des 2026.
- Z7 `=Y8-Y7`, AA7 `=Z7*1.8315*5.462`, AB7 `=AA7/50` (pola sama s.d. baris 18).
- Y7..Y19: 51343,26; 51369,12; 51388,31; 51412,44; 51436,30; 51459,67;
  51479,68; 51508,48; 51529,55; 51555,09; 51574,02; 51596,95; 51617,68.
- 1-12 Des kg rumus pembulatan 2 desimal = kg ORS ESS persis semua hari
  (258,69; 191,97; 241,39; 238,69; 233,79; 200,17; 288,11; 210,78;
  255,49; 189,37; 229,38; 207,38).
- Sheet NOV26 AA7 `=Z7*1.8315*1`, AA9 `*6`, AA13 `*4.6`, AA33 `*8.44`:
  Faktor 2 bervariasi harian. Excel tidak menamai faktor; ESS memakai
  istilah Faktor 1 (1,8315 tetap) / Faktor 2 (default 5,462, diatur admin).

## Implementasi
- Backend main.go: Reading meter_awal/meter_akhir/delta_m3/faktor1/
  faktor2/gas_kg_locked; calc gas meter-akhir server-side; recalcGas
  menjaga rantai tanpa menimpa kg terkunci; migrateGasBackfill 1-12 Des;
  PUT /api/config/gas-factor2 admin+alasan+audit+snapshot prospektif;
  koreksi meter akhir membuka kunci hari itu+berikutnya; impor Utility
  gas m3, impor kg gas sesudah rantai ditolak GAS_PAKAI_METER; laporan
  harian kolom meter gas, bulanan delta_m3.
- Frontend: label Pembacaan Meter Gas m3 + Faktor 1/2 transparan, meter
  awal tampil, hitungan selisih, validasi mundur, default tanggal
  kemarin (H+1), kartu Pengaturan Faktor 2 gas, riwayat/monitoring/
  laporan tampil meter+selisih+kg+MMBtu, koreksi meter akhir gas.

## Skill -> aturan -> keputusan -> bukti
- api-and-interface-design -> kontrak tidak mudah disalahgunakan ->
  input gas hanya meter akhir, tidak ada field kg pada kontrak; server
  menghitung -> probe "kg client diabaikan server hitung" PASS.
- security-and-hardening -> validasi di boundary + otorisasi -> meter
  mundur/duplikat/role 403 di server, Faktor 2 admin+alasan+audit ->
  probe 403/400/409 PASS.
- bahasa-indonesia -> copy lugas profesional -> "Meter akhir lebih
  kecil dari meter awal... meter tidak boleh mundur" -> screenshot
  sesudah + probe UI PASS.
- no-slop-ui -> pakai sistem desain existing, tanpa dekorasi baru ->
  hanya label/hint/kartu Pengaturan mengikuti pola kartu existing ->
  screenshot sebelum/sesudah overflow 0.

## Hasil uji
- qa/v114/probe.mjs: 40 PASS / 0 FAIL (results.json): backfill 1-12 Des,
  contoh 1 & 12 Des persis, meter mundur preview+batch+UI, simulasi
  13 Des meter akhir 51640 delta 22,32 kg 223,2815 MMBtu 9,7141 biaya
  Rp4.304.644,04, duplikat 409, role 403, Faktor 2 prospektif snapshot,
  koreksi rantai, impor, laporan, audit, UI 6 role default kemarin,
  desktop terang+gelap overflow 0.
- Screenshot: shots-sebelum/ + shots-sesudah/ (6 role 390, desktop,
  gelap, pengaturan, riwayat, laporan).
