# Gerbang Akhir Hana — Redesign ESS v1.8.0

Tanggal: 13 Des 2026 · Penilai independen (Reality Checker) · Staging lokal
biner `/tmp/ess-redesign/ess-go-v1.8.0` + seed ulang
`qa/redesign/seed-staging.py` ke data `/tmp` (port 3391), bukan data live.
Kode/data live tidak diubah; probe dijalankan dari salinan di `/tmp`.

## Verdict: **NEEDS WORK** (1 cacat pemblokir)

Logika terbukti tidak berubah dan IA baru bekerja, tetapi tabel Laporan
Utility di 360px (dan 390px) membungkus **setiap angka di tengah**:
`Rp12.118.696` tampil `Rp12.1 / 18.696`, POC `12.220` tampil `12.2 / 20`,
kepala kolom `POC (PCS )` ikut pecah. Probe tim lolos karena hanya mengukur
`scrollWidth ≤ clientWidth` (spec-grafik-copy §1.4) — tanpa geser tercapai
dengan mengorbankan keterbacaan angka, persis yang dilarang semangat §1.4
(anggaran 304px, kolom acuan 88|128|88). Bukti:
`shots/sesudah-laporan-utility-360-light.png` (dilihat Hana) + ukur ulang
Range: 360px 24/24 sel angka 2 baris, 390px 24/24, 540px 0/24. Laporan POC
360px juga 22 sel multi-baris. Perbaiki lebar kolom/font tabel ≤390px
(angka utuh satu baris, tetap tanpa geser), tambah cek multi-baris sel angka
ke probe, lalu nilai ulang bagian ini saja.

## Keluaran uji (dijalankan ulang sendiri)

- `probe.mjs` salinan `/tmp`: **77/77 PASS** (keluaran penuh di sesi Hana).
- Uji tambahan Hana (`/tmp/ess-hana/extra.mjs`): **38/38 PASS**.
- Ukur tabel (`/tmp/ess-hana/table.mjs`): temuan pemblokir di atas.

## 7 poin

1. **Notifikasi per role sama** — administrator/1001/1005 = 1000,
   1002/1003 (Shift Leader/SPV) = 998, 1004 (Admin Sparepart) = 994;
   tambahan Hana: `count == items.length` di keenam akun.
2. **Validasi menolak** — meter mundur 400, POC negatif 400, duplikat
   tanggal utility 400; tambahan: POC duplikat 409, POC nol 400.
3. **Kebasian + angka kunci** — `/api/data-freshness` stale tampil; UI
   "Belum lengkap", "6 input terlambat", Monitoring "Data terakhir
   10 Des 2026 (3 hari lalu)" per meter. `utility_month=125276420.9`
   persis probe lama; hero Management Rp962.332/1.000 pcs konsisten.
   Diff `main.go` vs `main.go.bak-redesign-pre`: di luar HTML/CSS/JS hanya
   redaksi pesan duplikat + versi — logika Go tidak berubah.
4. **IA baru** — 11 layar pantau/laporan/riwayat nol form + nol tombol
   input (probe) dan nol tombol Input/Simpan/Tambah di Monitoring
   (tambahan); Beranda tepat 1 `#attnLine` (h=51) total persis 1.000,
   badge 99+, tanpa donut/biaya di operator; alias lama
   `#monitoring`, `#monitoring?tab=sparepart`, `#utility`,
   `#laporan?tab=poc/utility/sparepart` semua redirect benar; grafik
   ketuk klik ganti hari (10 Des → 30 Nov) + keyboard panah; stok
   ringkasan satu baris, chip tidak berulang; Management tanpa Input.
5. **Tabel 360** — tanpa geser horizontal (overflow 0 semua rute) **tetapi
   angka pecah tengah baris** di Laporan Utility/POC 360+390px =
   pemblokir verdict di atas.
6. **Paksaan ganti sandi tidak muncul** — login + `/api/me` keenam role
   200 `must_change_password=false`; UI tanpa dialog wajib ganti.
7. **CM/PM/WO HOLD** — tidak ada di menu Semua modul; rute
   `#cm/#pm/#wo/#maintenance` jatuh ke layar tidak-ditemukan. Tanpa error
   JS di seluruh uji.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| Reality Checker | Default NEEDS WORK; tolak klaim sempurna tanpa bukti visual; cross-check klaim vs screenshot | 77/77 tim tidak diterima apa adanya; screenshot tabel 360 membantah "tabel utuh" → NEEDS WORK | `shots/sesudah-laporan-utility-360-light.png`; ukur Range 24/24 sel 2 baris |
| webapp-testing | Reconnaissance-then-action: tunggu networkidle, inspeksi DOM terender, aksi dari selektor nyata | Probe + extra Playwright headless 360px, klik grafik sungguhan, bukan hanya API | probe 77/77, extra 38/38 (salinan `/tmp/ess-hana/`) |
| test-driven-development | Uji harus bisa gagal: verifikasi merah sebelum percaya hijau | Cek multi-baris sel angka ditulis sebagai uji yang **gagal** pada build sekarang (24/24), jadi perbaikan nanti terukur | `table.mjs` 360/390 gagal, 540 lolos |
