# Rencana Uji QA — Import Data ORS Nyata ke ESS Go

Status awal: **NEEDS WORK** (default Reality Checker). Status hanya naik
setelah bukti di bawah benar-benar ada: output `verify-api.py` exit 0 +
screenshot 390px yang dilihat QA + file export yang terbuka.

Sumber kebenaran: `qa/ors-data-2026-12-12.txt` (ORS read-only 12 Des 2026).
Target: `https://ess.alfanza.my.id` (atau `ESS_BASE` staging bila koordinator
menentukan). **Tidak ada uji ke live sebelum koordinator bilang import selesai.**

## Urutan

1. **API dulu** — `ESS_BASE=... python3 qa/ors-import/verify-api.py`
   - Exit 0 wajib. Satu FAIL = NEEDS WORK, laporkan baris FAIL apa adanya,
     jangan diutak-atik agar hijau.
   - Perhatian khusus pada baris WBP/LWBP: script menerima usage 0,51
     (satuan meter) atau 510 (kWh sesudah Multiply 1000) dan mencetak nilai
     aktual — koordinator/owner memutuskan mana yang tampil di UI, QA
     mencatat keputusan itu, bukan menebak.
   - `GET /api/calibration` 404 = modul Kalibrasi belum ter-deploy = FAIL.
2. **Playwright 390px** (pola script lama `qa/v4-test.mjs`: login admin dari
   `qa/admin-credential.txt`, viewport 390×844, tunggu network idle +
   gambar/font selesai sebelum screenshot):
   - `ors-import-beranda-390.png` — Beranda: kartu LWBP/WBP/LPG/PDAM/Gas
     menunjukkan angka nyata terakhir (10 Des 2026), bukan 0/kosong/mock.
     Cek teks: biaya LWBP Rp2.682.670 dan WBP Rp792.372 (pembulatan UI)
     atau padanannya; POC terakhir tampil. Panah tren tidak terbalik.
   - `ors-import-laporan-390.png` — Laporan bulanan Desember 2026:
     hari tercatat PDAM/WBP/LWBP/LPG 10, Solar 1; POC total 950.744 pcs;
     Good Issue disetujui Rp9.595.424. Ganti bulan ke November: 30 hari
     (Solar 13), POC 2.558.944. Screenshot keduanya.
   - `ors-import-kalibrasi-390.png` — modul Kalibrasi: jadwal Des 2026
     memuat AUP-14049/AUP-14046/AUP-14047/AUP-14045 (Timer), Nov memuat
     AUQ-14031 dkk. Bila menu tidak ada = FAIL, screenshot apa adanya.
   - `ors-import-sparepart-390.png` — riwayat Good Issue 15 baris APPROVED
     (terbaru G5000923 Contactor 8 Des), stok material semua 0 dan tidak
     ada stok minus.
   - Cek dead-tap: semua tombol/nav yang terlihat di Beranda+Laporan
     diklik sekali; tidak ada yang diam tanpa respons, tidak ada JSON
     mentah tampil di UI, tidak ada label teknis parenthetical.
3. **Export dari UI** — dari halaman Laporan unduh CSV + XLSX Desember 2026
   lewat tombol UI (bukan URL manual): file terunduh, CSV terbuka berisi
   "Laporan Bulanan ESS 2026-12" + baris PDAM/LPG/Solar/WBP/LWBP dengan
   biaya yang sama seperti layar; XLSX tidak korup (bisa dibuka/di-unzip,
   magic `PK`). Simpan file hasil unduhan di `qa/ors-import/` sebagai bukti.
4. **Regresi input** (staging saja, bukan live, kecuali koordinator setuju):
   input reading PDAM tanggal berikutnya diterima; tanggal duplikat ditolak
   dengan pesan jelas; input LPG kg dan Solar liter (usage-only) diterima
   tanpa diminta angka meter kumulatif; batas harian invented yang dihapus
   tidak lagi menolak pemakaian wajar ORS (mis. LPG 303 kg).
5. **Laporan QA** — verdict PASS/NEEDS WORK + pemetaan
   role/skill → aturan → keputusan → bukti (output script, nama file
   screenshot, file export). Klaim tanpa bukti ditolak.

## Kriteria gagal otomatis

- Angka contoh persis meleset (PDAM/WBP/LWBP/LPG/Solar/POC di verify-api.py).
- Jumlah record per meter ≠ 40/40/40/40/14 atau POC ≠ 41.
- Stok material ada yang ≠ 0 / minus sesudah import riwayat.
- Beranda/Laporan kosong, mock, atau JSON mentah di screenshot 390px.
- Export dari UI gagal terunduh atau isinya beda dari layar.
