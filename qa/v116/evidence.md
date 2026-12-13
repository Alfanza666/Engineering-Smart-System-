# Bukti v1.16.0 — label utility ringkas, Solar netral, audit slop S1–S28

Tanggal: 14 Des 2026 (WITA). Status: lokal/staging, BELUM deploy.
Live https://ess.alfanza.my.id tidak disentuh.

## Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan/perubahan | Bukti |
|---|---|---|---|
| frontend-ui-engineering | Verifikasi dengan tooling proyek; state jujur; aria tidak mengulang label visual | Status lahir dari tanggal data terakhir; aria kotak utility menyebut tanggal+nilai terakhir; probe Playwright proyek dijalankan | `qa/v116/probe.mjs` 50/50, `qa/v116/probe-slop.mjs` 57/57 |
| no-slop-ui | No decorative copy, no eyebrow uppercase, no pill di mana-mana, hapus pengulangan | Pill antrean/riwayat normal dihapus, eyebrow sentence-case, sub dekoratif dihapus, ring kosong disembunyikan | `probe-slop.mjs` S6/S7/S12/S13/S19 PASS; screenshot `shots/sesudah/` |
| bahasa-indonesia (core.md) | Hindari kalke/nominalisasi berat, istilah repo-natural, jangan campur Inggris tanpa perlu | Filter/judul/legenda Laporan Indonesia; "Target belum ditetapkan"; istilah internal (owner/data induk/approved_by) keluar dari tampilan | `probe-slop.mjs` crawl 17 rute × admin/operator istilah terlarang nol |
| better-typography | Angka tabular, hierarki tidak diulang label kecil | Angka besar kotak utility jujur (`—` bila periode kosong, nilai terakhir di sub dengan tanggalnya); tidak ada perubahan skala huruf | Screenshot `shots/sesudah/beranda-390-terang-qaoperator.png` |

## Temuan audit slop → perbaikan (untuk DOCX)

| ID | Sev | Perbaikan |
|---|---|---|
| S1 | HIGH | Label status kotak Solar dihapus; cukup `terakhir 13 Des · 22,05 Liter`. Label sejenis di grup lain juga dihapus. |
| S2 | HIGH | Solar (meter 3) dikeluarkan dari kelengkapan harian: KPI (3 grup), antrean/badge, `dataFreshness` (stale selalu false), `notificationItems`, peringatan `/api/report/daily`. |
| S3 | HIGH | Kartu Solar Monitoring tanpa pill; pill `Kemarin kosong` hanya meter aliran yang kemarin kosong. |
| S4 | HIGH | Angka besar kotak utility `—` bila periode kosong; sub `terakhir <tgl> · <nilai> <satuan>`; tidak ada label status kedua selain `Kemarin kosong`. |
| S5 | MEDIUM | Input Solar opsional: tanpa `*`/`aria-required`, placeholder "Isi bila ada pemakaian", badge Lengkap/Belum lengkap disembunyikan untuk Solar, banner "Solar 13 Des 2026 sudah tercatat — koreksi lewat Riwayat Utility." |
| S6 | MEDIUM | Pill baris antrean dihapus; judul kartu "Peringatan" + tautan "Lihat semua" tanpa hitungan pengulang badge. |
| S7 | MEDIUM | Kartu Biaya: pill "Anggaran belum diatur" sekali; ring hanya tampil bila anggaran ada; blok Menunggu hanya bila antrean > 0. |
| S8 | MEDIUM | Monitoring Ringkasan: tile "Biaya utility kemarin" + "Meter terisi kemarin x/4" (Solar di luar); kartu "Perlu dilihat" (pengulangan antrean Beranda) dihapus. |
| S9 | MEDIUM | Caption visual grafik batang/tren dihapus; keterangan panjang tetap di `aria-label`. |
| S10 | MEDIUM | "Gudang 4000" sekali (sub judul Stok); sel stok/buffer/harga kosong tampil `—`; sub tile 0 kosong. |
| S11 | MEDIUM | "(data induk: …)" dihapus dari jadwal + daftar alat Kalibrasi; sub hitungan pengulang pill dihapus. |
| S12 | LOW | Label grup sheet/sidebar sentence-case, bukan tracked-capitals (CSS `.group` tanpa uppercase/mono). |
| S13 | MEDIUM | Sub judul dekoratif dihapus di Monitoring, Riwayat Utility, POC, Input Stok, Pemakaian, Riwayat Pemakaian, Perlu perhatian, Kalibrasi, Pengguna, Catatan perubahan; penjelasan NIK tinggal label field. |
| S14 | MEDIUM | Sub Laporan (asal-usul desain) dihapus; judul laporan Indonesia: "Laporan Utility Harian — Air Desember 2026" dst. |
| S15 | MEDIUM | Catatan laporan satu kalimat "Target belum ditetapkan."; legenda Budget/Target belum diatur dan hint filter dihapus; kata "owner" keluar dari tampilan. |
| S16 | MEDIUM | Paragraf manual kelas stok dihapus dari halaman; aturan kelas pindah ke hint dialog Atur. |
| S17 | LOW | Impor: dua sub + hint duplikat dihapus, tinggal tabel isi template + "Maksimal 10 MB."; "(approved_by wajib)" → "penyetuju wajib". |
| S18 | MEDIUM | Pengaturan: satu kalimat bersama di sub halaman; sub/paragraf per kartu yang mengulang dihapus; "(bawaan Excel DES26)"/"(tarif bawaan ORS)"/"prospektif" keluar dari tampilan (tetap di data/audit). |
| S19 | MEDIUM | Pill hanya status menyimpang: riwayat pemakaian tanpa pill Tercatat/Disetujui, meta ORS (termasuk alasan "Riwayat Good Issue ORS") dihapus; riwayat utility tanpa pill Normal. |
| S20 | LOW | Sub KPI hanya bila ada tindakan (tanpa ✓ aman/kosong/▲); KPI Kalibrasi memisahkan lewat jadwal (8) dari jatuh tempo. |
| S21 | LOW | "Sparepart sering diganti" → "Pemakaian sparepart"; meta per baris cukup kode · N kali · terakhir; tile ringkasan pengulangan halaman Stok disembunyikan. |
| S22 | LOW | POC hari berjalan tidak didesak (ringkasan POC terakhir); kolom ton kosong disembunyikan (tanpa `—` berulang). |
| S23 | LOW | Kartu terkunci satu kalimat tanpa daftar peran/tombol; banner khusus Administrator hilang sendiri sesudah 4 detik. |
| S24 | MEDIUM | Label Laporan Indonesia: Filter, Lokasi, Grup utility, Bulan, Tahun, Ekspor Excel/PDF, Cetak, legenda Rasio/Anggaran/Realisasi/Rencana. Kolom tabel tetap format ORS (Week/Date/Usage/…) sesuai keputusan format laporan owner v1.12.0 — dicatat sebagai keputusan, bukan kelalaian. |
| S25 | LOW | Kode alat dihapus dari baris antrean; meta antrean satu fakta (mis. "jatuh tempo 30 Nov 2026", nilai rupiah saja). |
| S26 | LOW | Istilah internal keluar: owner, data induk, bawaan Excel/ORS, approved_by, Good Issue ORS, prospektif; "defisit" → "stok minus"; "buffer" satu istilah konsisten (dialog "Buffer", bukan "Buffer stock"). |
| S27 | LOW | Sub login dihapus; lupa kata sandi satu kalimat; hint tema satu frasa; versi hanya di footer (profil tanpa versi). |
| S28 | LOW | Input cepat tanpa sub pengulang; sub hanya hitungan nyata ("N permintaan menunggu"). |

## Bukti uji

- Build: Go 1.23.4 lokal (`go build main.go`), health staging `v1.16.0`.
- `qa/v116/probe.mjs`: **50 PASS / 0 FAIL** — login 6 role, Beranda semua
  role, Solar tanpa peringatan (skenario normal + Solar kosong kemarin
  terakhir 4 Des dengan meter lain lengkap 13 Des: nol notifikasi input,
  KPI 0, antrean bersih), Monitoring, Input Utility, Peringatan, desktop
  terang+gelap, overflow 0.
- `qa/v116/probe-slop.mjs`: **57 PASS / 0 FAIL** — crawl 17 rute ×
  Administrator+Operator (istilah terlarang nol, overflow 0, tanpa
  pageerror) + asersi spesifik S4–S28.
- Screenshot: `qa/v116/shots/sebelum/` (16, v1.15.0) dan
  `qa/v116/shots/sesudah/` (27: Beranda 6 role 390 terang, operator 390
  gelap, desktop terang+gelap, Monitoring, tren Solar, Input Utility,
  Peringatan, + rute slop admin 390 terang/gelap + Laporan desktop
  terang/gelap).
- Grep kode: label lama (`Input besok`, `s.d. kemarin`, `data induk`,
  `belum diatur owner`, `approved_by wajib`, `Buffer stock`,
  `pola laporan ORS`) nol di `main.go`; "Gudang 4000" tampil sekali.
  Sisa substring `H+1` hanya di dalam base64 aset gambar.
- Backup: `main.go.bak-v116-pre` (sebelum v1.16.0),
  `qa/v116/main-sebelum-slop.go` (sebelum sapuan slop).
- Binary staging: `qa/v116/ess-v1160-linux`.
