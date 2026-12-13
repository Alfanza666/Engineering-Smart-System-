# Gerbang 5 — Hana Reality Checker (independen) — ESS v1.7.0

Tanggal: 13 Des 2026 (WITA). Binary: `ess-go-fase4` (health `version: v1.7.0`),
staging lokal data QA `/tmp` terpisah per skenario. `main.go` TIDAK diedit.
Laporan tim tidak dipercaya: semua probe dijalankan ulang sendiri + probe
hitung-ulang baru dengan angka berbeda (`gerbang5-hana-probe.mjs`).

## Verdict: LOLOS (staging v1.7.0)

118/118 cek hijau dari 4 probe yang saya jalankan sendiri. Ini LOLOS untuk
binary staging; deploy + verifikasi eksternal https://ess.alfanza.my.id
adalah langkah terpisah dan TIDAK diklaim di sini.

## 7 poin penilaian

1. **Probe warisan hijau ulang, bukan kutipan laporan.**
   `hana-gerbang1.mjs` 21/21 exit 0 (`gerbang5-hana-g1.log`),
   `hana-gerbang2.mjs` 34/34 exit 0 (`gerbang5-hana-g2.log`),
   `fase4-probe.mjs` 49/49 exit 0 (`gerbang5-hana-fase4.log`).
2. **Kasus audit persis terkonfirmasi.** Login sandi awal: must_change,
   API 403 sebelum ganti, dialog tidak bisa Escape, sesudah ganti Beranda
   termuat (G1-5a..e). Meter mundur 466,3→100: server 400 di POST/batch/
   preview, klien 0 request + pesan jelas, tidak tersimpan (G1-1a..f).
   POC −5: server 400, import ditolak, klien 0 request (G1-2a..c).
   Kalibrasi Nov terlambat: lonceng=2=item, "Terlambat 13 hari" di
   Beranda/Peringatan/Kalibrasi (G1-3a..d). Laporan parsial basis setara:
   1–13 Des vs 1–13 Nov Rp620.000 vs Rp2.015.000 terlabel, hari kosong
   null/"Belum diisi" bukan Rp0 (M2-1..6). Stok 0: permintaan 409,
   approve 409 PERLU_PERSETUJUAN_KHUSUS, stok tetap 0 PENDING (H5-1/2).
   Import pratinjau dry-run tidak menyimpan, laporan per baris
   siap/duplikat/ditolak (M6-1..4). Pencarian O-RING: ORING/O-RING/
   "o ring"/GK230077 semua ketemu + chip Stok habis (fase4 M4-*).
3. **Hitung ulang independen (angka saya, bukan angka probe lama).**
   Tarif dibaca dari `/api/meters` tampil (WBP 1553,67; LWBP 1035,78;
   PDAM 20.000; Gas 19.279; Solar 15.500). Pemakaian WBP 2.500 kWh +
   LWBP 1.200 kWh + Air 12,4 m³ + Gas 37 kg + Solar 55 L =
   **Rp6.940.934** — sama persis batch `total_cost` dan laporan bulanan
   (G5-1/2/3). POC 1.111+2.222=**3.333** di laporan+overview (G5-4).
   Beranda tab Bulan menampilkan 3.700 kWh / 12,4 / 37 / 55 = laporan
   per meter (G5-5, screenshot `gerbang5-hana-beranda-390.png` saya lihat
   sendiri). Donut dari data tampil: disetujui Rp21.000, menunggu
   Rp9.000 → 21.000/30.000=**70%** basis permintaan terlabel, cocok
   (G5-6). Probe lama REG-1..5 juga cocok (Rp6.471.930; POC 3.000; 75%).
4. **Celah tambahan matriks yang dulu belum teruji, kini saya uji.**
   M5: Solar identik 10/10/10 → hari ke-3 SUSPECT/IDENTICAL_REPEAT;
   lonjakan Gas via import 100 → SUSPECT/SPIKE (G5-7/8). Restore POC −5
   dan reading usage/cost negatif → 400, data lama utuh (G5-9/10).
   H3 reset meter: operator 403; admin tanpa alasan 400; admin beralasan
   reset_initial 90→100 usage 10 status RESET (G5-11/12). H6 reset sandi
   tanpa alasan 400, beralasan 200 + audit `user_reset-password` tanpa
   sandi (G5-13). H2 alat nonaktif (aktif=tidak) keluar notifikasi,
   alat aktif terlambat tetap masuk, count=items=5 (G5-14).
   Catatan jujur: G5-14 sempat FAIL karena probe saya memakai
   `active=false` (format tidak dikenali; yang sah `tidak`/`no`) —
   kegagalan probe, bukan produk; diperbaiki lalu hijau. Server staging
   probe saya sempat tertinggal di port tetap; probe kini port acak +
   tunggu exit, port bersih sesudah jalan.
5. **Matriks H1–H6/M1–M7/L1–L3: tidak ada yang belum tertutup di staging**
   (tabel di bawah). Satu-satunya penahanan yang disengaja: koreksi merek
   L2 (Schneider/Dixell/dll) menunggu konfirmasi owner — itu keputusan
   Gerbang 3, bukan cacat; normalisasi tampilan + data induk utuh terbukti.
6. **Observasi visual minor (bukan penghalang):** di screenshot 390 saya,
   label tengah donut "dari permintaan bulan ini disetujui (Desember 2026)"
   membungkus jadi kolom sempit tinggi dan "Lihat detail" membungkus dua
   baris. Terbaca, tidak overflow (fase4 H1 overflow 0 di 320/390/540/1280
   terang+gelap), tapi layak dirapikan di poles berikutnya.
7. **Batas bukti:** semua di staging lokal binary v1.7.0 dengan data QA.
   Belum dibuktikan di sini: perilaku data live produksi, deploy/cutover,
   HTTPS eksternal, login jari owner. "API health OK" tidak saya pakai
   sebagai bukti selesai — bukti di atas adalah alur nyata UI+API.

## Matriks status menurut Hana (bukti = log probe saya)

| ID | Status | Bukti |
|---|---|---|
| H1 | Tertutup | fase4 H1 terang/gelap 320/390/540/1280 overflow 0, 16 rute+404 |
| H2 | Tertutup | G1-3a..d (lonceng=2=item, Terlambat) + G5-14 (nonaktif keluar, count=items) |
| H3 | Tertutup | G1-1a..f (466,3→100 ditolak server+klien) + G5-10/11/12 (restore negatif, reset 403/beralasan) |
| H4 | Tertutup | G1-4a/b (data berhenti 3 hari tampil, bell=5) |
| H5 | Tertutup | H5-1..6c gerbang2 (stok 0 409, harga beralasan, nilai stok 33.500 jujur) |
| H6 | Tertutup | G1-5a..e (Escape tidak bypass) + G5-13 (reset beralasan+audit) |
| M1 | Tertutup | G1-6 sapaan 10.45 WITA "Selamat pagi" |
| M2 | Tertutup | M2-1..6 (basis setara 2.015.000, hari kosong null) |
| M3 | Tertutup | G1-2a..c + G5-9 (restore POC −5 ditolak) |
| M4 | Tertutup | fase4 M4-* (ORING/O-RING/o ring/GK230077, stok 0, kosong, riwayat) |
| M5 | Tertutup | G5-7/8 (IDENTICAL_REPEAT + SPIKE via import) |
| M6 | Tertutup | M6-1..4 (pratinjau tidak menyimpan, per baris, audit) |
| M7 | Tertutup | M7-1..7 (anggaran+tarif 5 meter, donut anggaran 25%) |
| L1 | Tertutup | fase4 L1-1/L1-2 (0 istilah terlarang, ekspor tampil) |
| L2 | Tertutup* | fase4 L2-1/L2-2; *koreksi merek ditahan menunggu owner (keputusan, bukan cacat) |
| L3 | Tertutup | fase4 L3-* (label Input, login tanpa nav, splash ketuk, 404, URL Back/Forward) |

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan Hana | Bukti |
|---|---|---|---|
| testing-reality-checker (agency-agents) | Default NEEDS WORK; tolak klaim tanpa bukti; cross-check klaim vs implementasi; screenshot wajib ditinjau sendiri | Tidak percaya changelog/matriks/laporan fase4; jalankan ulang 3 probe + tulis probe hitung-ulang angka berbeda; lihat screenshot 390 sendiri; verdict LOLOS hanya untuk staging, deploy tidak diklaim | `gerbang5-hana-g1.log` 21/21, `-g2.log` 34/34, `-fase4.log` 49/49, `-probe.log` 14/14, `gerbang5-hana-beranda-390.png` |
| webapp-testing | Reconnaissance-then-action; tunggu render; selector dari DOM nyata; viewport perangkat nyata | UI diuji di 390×844 Asia/Makassar lewat selector nyata (#utilPeriod, #uboxList, #costBody .ring), teks tampil dibaca dari DOM lalu dihitung ulang | G5-5/G5-6 di `gerbang5-hana-probe.mjs` + screenshot |
| test-driven-development | Tes dulu, saksikan gagal karena alasan benar, baru percaya hijau | Probe G5 ditulis sebelum verdict; kegagalan G5-14 ditelusuri ke format probe (`false` vs `tidak`) sebelum dinyatakan hijau; angka harapan dihitung di probe, bukan disalin dari respons | `gerbang5-hana-probe.mjs` G5-1 (expected dari tarif tampil), riwayat FAIL→fix di poin 4 |

## Log

- `qa/audit-fix/gerbang5-hana-g1.log` — 21/21
- `qa/audit-fix/gerbang5-hana-g2.log` — 34/34
- `qa/audit-fix/gerbang5-hana-fase4.log` — 49/49
- `qa/audit-fix/gerbang5-hana-probe.log` + `gerbang5-hana-probe.mjs` +
  `gerbang5-hana-probe-results.json` — 14/14
- `qa/audit-fix/gerbang5-hana-beranda-390.png` — screenshot ditinjau Hana
