# ESS v1.20.0 — bukti approval L1/L2 + paraf QR

Tanggal: 14 Des 2026 WITA. Owner 19:35 WITA: approval 1 Shift Leader,
approval 2 SPV (Pak Akbar); paraf berupa QR + kode unik berbeda,
tercatat, bukan tanda tangan gambar.

## Hasil

- Alur: Operator pembuat/pengambil (akun) → PENDING (Menunggu L1
  Shift Leader) → PENDING_L2 (Menunggu L2 SPV) → APPROVED.
  Peran tahap lain 403 server, tidak bisa lompat tahap, tidak bisa
  proses permintaan sendiri, penyetuju L1 tidak bisa jadi L2,
  batal pembuat hanya sebelum L1. Administrator cadangan tercatat.
  Mode SCM Admin Sparepart ikut alur sama.
- Stok terpotong hanya setelah L2 (persetujuan khusus stok kurang
  juga di L2). Menunggu L1/L2 stok dipesan (reserved). Tolak L1/L2
  tercatat `reject_stage` + audit, stok tidak berubah.
- Kode unik `EG001-YYYYMMDD-<id>-L1/L2-XXXXXX` acak kripto, unik
  lintas transaksi, + hash SHA-256 isi dokumen. Isi berubah sesudah
  approval → verifikasi tidak sah.
- Export EG-001 harian: Paraf Pemberi = L1 + kode, Dibuat Oleh =
  L1 Shift Leader, Diperiksa/Disetujui = L2 SPV, sheet
  `Verifikasi QR` berisi QR L1/L2 per transaksi. Encoder QR stdlib
  (byte mode, EC M, versi 1–6, go.mod nol dependensi).
- Halaman publik `/verifikasi/<kode>` + `/api/verifikasi/<kode>`:
  sah/tidak sah, tahap, penyetuju, waktu, material, pengambil;
  tanpa NIK/email. L1 sah tahap, sah penuh setelah L2.
- Push + lonceng hanya approver tahap berikutnya (+ Administrator
  cadangan) dan pengaju.

## Bukti

- Probe staging `qa/v120/probe.mjs` 32/32 PASS (urutan tahap, 403
  peran salah, lonceng per tahap, stok L1 utuh/L2 terpotong, kode
  unik beda, verifikasi sah/palsu, tolak L1/L2, SCM L1+L2, export).
- Push `qa/v120/probe-push.mjs` 8/8 PASS mock terdekripsi:
  buat→Shift+Admin, L1→SPV+Admin+Operator, L2→Operator.
- QR decode independen zxing-cpp 14/14 batas kapasitas
  (`qa/v120/qr_decode_test.log`); 4 QR di export contoh terbaca
  persis URL verifikasi kodenya.
- `go test main.go main_test.go` PASS (termasuk hash berubah =
  tidak sah). Screenshot 390 shift/SPV/operator/verifikasi
  `qa/v120/shots/` overflow 0 pageerror 0, dilihat sendiri.
  Render EG-001 + sheet QR `qa/v120/eg-render/` dilihat sendiri.
- Deploy VPS 1: backup `ess-go.bak-v120-pre` +
  `ess-data.json.bak-v120-pre`, health lokal + eksternal
  https://ess.alfanza.my.id/api/health v1.20.0, md5 data live
  tidak berubah saat deploy, halaman verifikasi kode palsu
  menjawab Tidak sah.
