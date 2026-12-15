# ESS v1.26.0 — Utility form kertas + lock edit 2 hari (STAGING, BELUM DEPLOY)

Owner 16 Des 2026 04:35–04:40 WITA. Deploy DIHENTIKAN atas perintah owner:
evidence dulu, tunggu persetujuan. Live tetap v1.25.0 (health eksternal
terverifikasi sesudah pembatalan deploy, homepage 200).

## Perubahan (staging)
- Gas: line aktif A/B, jumlah tabung, meter awal/akhir m³, pressure BAR,
  centang kondisi tabung/selang Line A 1–10 dan Line B 1–10
  (✓ ok/isi, ✕ bocor/rusak, – kosong, ketuk untuk ganti), paraf OP otomatis akun.
- Listrik satu titik: LWBP Start/End, WBP Start/End, kWh gardu, kVar;
  sorotan biaya LWBP+WBP.
- Air satu titik: PDAM Start/End + Cuci Krat awal/akhir; biaya Cuci Krat terpisah.
- Solar: meteran awal/akhir, pemakaian = selisih (form kertas), hanya bila ada pemakaian.
- WWTP: meter awal/akhir, flowrate A m³/day, Visual 1–3, pH, skim/lumpur kantung, keterangan.
- Kartu simulasi gas DIHAPUS dari UI (owner 04:36), fungsi gasSimHtml dibuang.
- Lock edit: umur data ≤2 hari bisa diedit role berwenang; >2 hari terkunci
  server (403) + UI (pill Terkunci, tanpa tombol Edit). Hanya Administrator
  (Alif, role administrator/admin) bisa edit data terkunci, alasan wajib, audit.
  Berlaku reading utility, titik Cuci Krat/kWh/kVar/WWTP, input tanggal lama.
- Role administrator diterima endpoint batch/koreksi (sebelumnya hanya admin).

## Uji staging (probe qa/v126/probe.py) 11/11 PASS
- Gas 15 Des centang A/B tersimpan; edit ≤2 hari operator 200.
- Solar awal 7584 akhir 7609 → pemakaian 25 Liter.
- Edit data 10 Des operator 403 terkunci; administrator 200.
- Input tanggal lama operator 403.
- Cuci Krat edit ≤2 hari 200; WWTP lama operator 403, administrator 201,
  edit WWTP terkunci operator 403.
- go test PASS, build OK.
- Screenshot viewport HP 390×844 (bukan full-page): simulasi tampil? false,
  centang Line A/B tampil true, Terkunci tampil true, overflow 0, pageerror 0.

## Screenshot qa/v126/shots/
gas-centang-390.png, listrik-390.png, air-390.png, solar-390.png,
wwtp-390.png, riwayat-terkunci-390.png — semua 390×844, dilihat sendiri.

## Menunggu
Persetujuan owner atas evidence ini baru deploy v1.26.0 (backup + health + GitHub).

## Update 04:46-04:55 WITA — slop + data kertas (STAGING, BELUM DEPLOY)
- Teks slop dihapus: "Sorotan biaya: LWBP + WBP. kWh dan kVar hanya monitoring.",
  "(otomatis dari akun)", biaya PDAM global/tidak dobel, pilih titik keliling,
  waktu terisi otomatis, fase belajar panjang, dll. Cukup label pendek.
  Verifikasi UI: sorotan=false, otomatis dari akun=false, kompresor=false.
- Kompresor EG-030 SKIP (owner 04:48): form/data kompresor tidak ditambah,
  tambahan sempat dibuat lalu dicabut bersih.
- Data kertas Des 2026 diinput ke staging (qa/v126/import-form-kertas.py,
  idempotent, jalan 2x hasil sama): 68 record baru. Reading 11-14 Des
  PDAM/Gas/LWBP/WBP, titik Cuci Krat+WWTP 1-14, kWh/kVar 1-12, detail Gas
  1-14 (line/pressure/centang/paraf). Transkrip: qa/v126/transkrip-form-kertas.md.
- TIDAK diinput (ambigu/kosong): KWH/KVAR 13-14 Des, semua End 15 Des.
  Gas Start 1 Des kertas 51348,26 vs ESS 51343,26 tidak ditimpa (kg terkunci).
  LWBP 5 Des dikoreksi ikut kertas 2295,60 (ESS lama 2295,68).
  Solar 7584 tetap, tidak ada pemakaian, tidak dibuat record.
- Screenshot viewport 390x844 qa/v126/shots/: titik, gas, air, listrik,
  solar, wwtp, riwayat. Overflow 0, pageerror 0. Dilihat sendiri.
- Live tetap v1.25.0 (health eksternal dicek). Menunggu persetujuan owner.
