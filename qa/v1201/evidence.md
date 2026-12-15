# ESS v1.20.1 — aktivasi notifikasi push Chrome Android

Owner 15 Des 2026 12:48 WITA: pengguna Android/Chrome tekan Aktifkan
notifikasi tidak ada respon; izin sudah semua diberikan tetapi tampilan
ESS masih minta aktifkan. Owner sendiri bisa.

## Diagnosa (bukti server)
- Data live sebelum deploy: 13 users, push_subs = 1 (milik owner).
  Pengguna lain izinnya granted tetapi langganan tidak pernah terdaftar
  di server.
- Akar diam: `navigator.serviceWorker.ready` menggantung selamanya bila
  registrasi service worker gagal (error registrasi awal ditelan
  `.catch(function(){})`), tanpa timeout/busy state/pesan.
- Tombol Aktifkan disembunyikan saat izin denied/tidak didukung.
- `syncPushSubscription` lama hanya mengikat ulang langganan yang sudah
  ada; bila izin granted tetapi langganan tidak ada, tidak dibuatkan,
  UI terus meminta aktifkan. Kegagalan ditelan `catch(e){}`.
- Subscribe gagal (AbortError FCM/Play Services) tampil error mentah.

## Perbaikan
- Saat ESS dibuka + izin granted: buat langganan bila belum ada,
  daftarkan ulang ke server untuk akun login, UI tampil Aktif.
  Kegagalan ditampilkan alasannya di status notifikasi.
- Tombol selalu terlihat selama belum aktif; klik selalu merespons:
  busy "Memproses…", pesan tiap tahap, timeout izin 30 dtk / SW 10 dtk /
  subscribe 20 dtk / server 10 dtk.
- Pesan spesifik + langkah Chrome Android: izin situs diblokir (ikon
  gembok > Izin > Notifikasi Izinkan), Pengaturan Android > Aplikasi >
  Chrome > Notifikasi, prompt ditutup/tidak muncul, browser dalam
  aplikasi WhatsApp, iPhone belum Layar Utama, AbortError/Play Services,
  server belum siap, koneksi gagal.

## Bukti
- go test main.go main_test.go PASS.
- Probe staging Playwright qa/v1201/probe.mjs 18/18 PASS (denied,
  dismissed, prompt menggantung, SW gagal, subscribe AbortError,
  WA in-app, unsupported, sukses, granted-tanpa-sub auto-repair,
  auto-repair gagal beralasan). Log qa/v1201/probe.log,
  screenshot qa/v1201/profil-denied-390.png dilihat sendiri.
- Deploy: backup ess-go.bak-v1201-pre + ess-data.json.bak-v1201-pre di
  VPS 1; md5 data live sama sebelum/sesudah; push_subs tetap 1
  (langganan owner utuh); health eksternal v1.20.1, homepage 200,
  string perbaikan ada di halaman live.
- Belum teruji: HP pengguna yang bermasalah — setelah update, cukup
  buka ESS (login) di Chrome; pendaftaran otomatis jalan, atau ketuk
  Aktifkan dan baca pesan langkahnya.
