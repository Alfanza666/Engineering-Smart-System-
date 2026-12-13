# Evidence Kalibrasi ESS v1.18.0 (14 Des 2026)
Owner 05:23 WITA: kalibrasi tidak jelas fungsinya, pelajari dari ORS.
Koordinasi versi: tim push/form memakai v1.17.0; kalibrasi v1.18.0 deploy berurutan sesudahnya, patch diterapkan ulang ke kode terbaru bila v1.17 sudah live.

## Temuan ORS (website langsung, baca saja 05:23-05:34 WITA)
Master Tools identitas alat (kode/nama/serial/brand/type/category/scope/department/status, tanpa interval/PIC). Schedule due date + PIC Internal/Eksternal/TERA. Realisasi tanggal/Last/Frequency/Next/Certificate/Report/PDF/Result PASS-NOT PASS/Cost/Vendor/Remarks. Move + alasan, CAPA, target % plant/tahun, laporan Scheduled/On-Schedule/Realized/Result/Cost/Trend.
Inkonsistensi ORS tidak ditiru: definisi Unrealized ganda, Result kosong tidak dihitung, sertifikat kosong tetap PASS.

## Definisi ESS (tertulis di UI, satu sumber calibrationViews)
- Selesai = tanggal realisasi + hasil tercatat. % realisasi = selesai/total jadwal alat aktif. PASS/NOT PASS terpisah.
- Lewat jadwal = jatuh tempo terlewati tanpa realisasi. Jatuh tempo = <=30 hari.
- Sertifikat wajib PIC Eksternal/TERA. Interval bulan fleksibel; jadwal berikutnya otomatis dari tanggal realisasi + interval.

## Perubahan
Ringkasan (bulan ini/lewat jadwal/selesai/realisasi%) -> Jadwal+realisasi (cari, filter status/PIC, tombol Realisasi/Geser untuk Administrator/SPV/Shift Leader, tambah jadwal, ekspor CSV) -> Master alat (tambah/ubah, status ORS, PIC, interval) -> Monitoring/Laporan memakai status yang sama.
Backend: POST /api/calibration/{id}/realize, /move, /schedule, /tools, GET /export.csv; validasi server, audit, snapshot rollback. Field aditif, data lama utuh: master 10/154, jadwal Nov 10 + Des 4 Timer, realisasi lama kosong tidak dikarang.

## Uji staging (seed QA 6 role, data salinan)
Probe API: GET summary bulan_ini 4 terlambat 8 total aktif 12; Operator realize 403; Eksternal tanpa sertifikat 400; tanggal masa depan 400; realisasi PASS interval 12 -> berikutnya 2027-12-14 otomatis; duplikat 409; geser tanpa alasan 400, dengan alasan 200; tambah jadwal 201 duplikat 409; tambah alat 201; Manajemen ubah alat 403; ekspor CSV 17 baris; Monitoring summary konsisten.
Playwright: kalibrasi 390px 6 role + gelap + desktop + form realisasi, overflow 0, pageerror 0, ALL OK. Screenshot dilihat sendiri.
