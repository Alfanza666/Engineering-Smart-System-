# ESS v1.19.0 — bukti

Tanggal: 14 Des 2026 WITA. Spec: `qa/eg001-daily/spec.md` + tambahan owner
15:40 WITA (paraf elektronik, push/lonceng approver). Live sebelum deploy
v1.18.0; deploy v1.19.0 sekali, lalu agen paralel menumpuk v1.19.1
(alasan buffer opsional) di atasnya — health eksternal akhir v1.19.1 dan
fitur v1.19.0 terverifikasi ada di halaman live (Catat untuk SCM, Tanggal
form EG-001, tanpa issueGiver).

## Pemetaan skill → aturan → keputusan → bukti

- frontend-ui-engineering → label terhubung input, kontrol keyboard-accessible,
  keadaan kosong/galat jelas, mobile-first → Pengambil readonly berlabel +
  bantuan, sakelar checkbox asli 44px, pemilih tanggal berlabel, pesan hari
  kosong/galat persis spec §5 → screenshot qa/v119/shots/ 390 overflow 0,
  probe UI tanpa pageerror.
- bahasa-indonesia → istilah repo-natural, kalimat langsung, istilah form ISO
  dipertahankan → string UI persis spec §5 (Pengambil, Catat untuk SCM,
  Ekspor form EG-001 harian), kop form persis template → probe UI + render
  qa/v119/eg001-render/page-1.png.
- api-and-interface-design → validasi di batas, error konsisten, field aditif
  → `date=` wajib format YYYY-MM-DD (month lama 400 pesan jelas),
  `user_party` aditif + alias on_behalf_scm, giver/receiver klien diabaikan
  bukan mematahkan klien lama, header X-Form-EG001-Transaksi → probe API.
- security-and-hardening → jangan percaya klien, otorisasi server, audit
  → mode SCM hanya Admin Sparepart di server (403 peran lain termasuk
  Administrator), nama pengambil/pemberi dari sesi/penyetuju, audit
  pengambilan_untuk_scm, push hanya approver, lonceng pending hanya
  approver + pengaju sendiri → probe push terdekripsi + lonceng per peran.

## Hasil

- EG-001 harian: GET /api/export/eg001?date=YYYY-MM-DD, berkas
  FORM_EG-001_YYYY-MM-DD.xlsx, kop tanggal Indonesia, hanya APPROVED tanggal
  itu, >13 baris sheet lanjutan kop sama, hari kosong satu sheet kosong.
  Nama = kode menempel nama, Sat Pcs/Liter/Roll/Meter/Pack/Unit, Keterangan
  hanya Note, Waktu jam, blok Permintaan = Penggunaan.
- Pengambil otomatis akun login (readonly), isian bebas Pemberi/Penerima
  dihapus; Pemberi = penyetuju. Mode SCM: user_party=SCM, Paraf User SCM,
  Penerima nama pencatat, Pemberi nama penyetuju, audit + riwayat.
- Paraf elektronik: approved_at/approved_by_name/requested_by_name aditif;
  riwayat menampilkan disetujui Nama · paraf elektronik tanggal jam; export
  kolom Paraf Pemberi/Penerima/User berisi nama + ✓ tanggal/waktu + legenda;
  Dibuat Oleh = pengekspor + paraf elektronik ekspor, Diperiksa/Disetujui
  Oleh = penyetuju hari itu + paraf elektronik terakhir.
- Push approver terverifikasi mock terdekripsi: Admin Sparepart +
  Administrator menerima, pengaju tidak; isi menyebut pengambil/mode SCM.
  Lonceng: sparepart/admin memuat persetujuan, Manajemen/SL tidak (diperbaiki),
  pengaju melihat miliknya; badge UI approver tampil.
- Probe qa/v119/probe.mjs 58/58 PASS (qa/v119/probe.log, results.json),
  go test main.go main_test.go PASS, contoh
  qa/v119/FORM_EG-001_2026-12-14-contoh.xlsx + render page-1.png dilihat.
- Deploy VPS 1: backup /root/ess-go/ess-go.bak-v119-pre +
  ess-data.json.bak-v119-pre, restart sekali, health lokal v1.19.0 lalu
  eksternal https://ess.alfanza.my.id/api/health v1.19.1 (tumpukan paralel),
  export tanpa login 401. Screenshot form/laporan 390 dari staging
  (login live tidak dipakai; Playwright eksternal gagal tunnel).
