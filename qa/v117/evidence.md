# ESS v1.17.0 — bukti

Tanggal: 14 Des 2026 WITA. Live sebelum deploy v1.16.0, sesudah deploy v1.17.0 (health eksternal https://ess.alfanza.my.id/api/health).

## Pemetaan skill → aturan → keputusan → bukti

- bahasa-indonesia → copy UI lugas, satu istilah konsisten, tanpa label teknis parenthetical → istilah tunggal "Pengambilan & Pemakaian Sparepart" di judul/subnav/label/error/riwayat/laporan; penjelasan iOS satu kalimat tindakan → screenshot qa/v117/shots/sesudah/form-pengambilan-pemakaian-390.png, profil-push-390.png; probe UI 56/56 PASS (qa/v117/probe.log).
- Gerbang mutu UI owner → screenshot mobile 390 dilihat sendiri + uji fungsi nyata sebelum serah → shots sebelum/sesudah 390 terang/gelap + desktop, probe Playwright form/dropdown/riwayat/permintaan/profil/pengaturan/laporan, overflow 0, tanpa pageerror.
- Zero Regression / data lama utuh → field Store aditif (PushSubs, PushSent), data lama free-text tidak diubah, tampilan saja yang menormalkan prefiks "Line " → probe line lama "Line WB" tampil "WB" di riwayat + EG-001; backup memuat push_subs tanpa kunci privat VAPID.

## Push

- main.go: masterMachines baris 731; encryptPushPayload (RFC 8291 aes128gcm) baris 1013; pushTickerLoop baris 1351; eg001Handler baris 10379; assets/sw.js handler push baris 55.
- Unit test: go test main.go main_test.go PASS — TestEncryptPushRFC8291 (known-answer vector RFC 8291), TestVapidJWTES256Raw, TestPushEndpointAllowlist, TestMasterLineMesin, TestEG001Workbook.
- Probe staging mock push mendekripsi payload seperti browser: subscribe/allowlist 400/p256dh invalid/auth pendek/dedup/uji terdekripsi/header VAPID+TTL/issue→Admin Sparepart+Administrator/approve+reject→pembuat/permintaan baru→admin/ticker utility+kalibrasi agregat+stok kritis dedup hari sama/prune 410/unsubscribe/VAPID file 0600/backup tanpa private key. TOTAL 56 PASS 0 FAIL.
- Live: /api/push/key mengembalikan public key; /sw.js cache ess-shell-v1.17.0 + handler push/notificationclick; file VAPID live /root/ess-go/ess-vapid.json mode 0600 (isi tidak dibaca/ditampilkan).
- Catatan: notifikasi hanya masuk ke perangkat yang mengaktifkan di Profil/Pengaturan; iPhone/iPad wajib Tambahkan ke Layar Utama lalu buka ESS dari ikon itu.

## Form + dropdown

- Line persis WB, SB, Utility, Building, No Line; Mesin searchable 69 daftar owner persis dari GET /api/master/line-mesin (401 tanpa login, terverifikasi live).
- Validasi server whitelist issue + permintaan baru; mesin bebas/line bebas 400; referensi pekerjaan wajib dengan label *.
- Input Stok + Permintaan Baru tetap terpisah (probe UI).

## Export EG-001

- Template owner FORM_EG-001_5_srrp.xlsx: satu sheet EG-001-1, kop PT. Nippon Indosari Corpindo,Tbk, Nomor EG-001, Revisi 01, Tanggal Berlaku 1 Maret 2022, judul Form Permintaan &  Penggunaan Spare Part, Tanggal/Plant Banjarmasin, blok Permintaan Spare Part + Penggunaan Spare Part + Keterangan, 13 baris data, note retur, Dibuat Oleh (Operator/SL Engineering), Diperiksa/Disetujui Oleh (Section Head/Head Engineering), landscape A4 skala 67, tanpa logo.
- Export ESS mereplikasi struktur itu bersih (tanpa external link/defined name #REF!/absPath template asal), mengisi transaksi disetujui bulan terpilih, >13 baris sheet EG-001-2 dst.
- Bukti: qa/v117/FORM_EG-001_2026-12-contoh.xlsx (17 baris approved contoh staging, 2 sheet), render LibreOffice qa/v117/eg001-render/page-1.png + page-2.png dibandingkan render template asli — layout sama.
- Endpoint tanpa login 401 terverifikasi live.

## Deploy

- Backup VPS 1: /root/ess-go/ess-go.bak-v117-pre + /root/ess-go/ess-data.json.bak-v117-pre.
- Restart cara sama (nohup ./ess-go, port 3200, cwd /root/ess-go), log "ESS Go v1.17.0 listening on 3200".
