# ESS Go v4 — Reality Check (peran QA Reality Checker, default NEEDS WORK)

Tanggal: 11 Des 2026 23:37 WITA. Penilai membaca screenshot + test-results.json sendiri,
bukan sekadar menerima laporan frontend.

## Perintah reality-check yang dijalankan
- `ls qa/` — file v4 ada: `v4-htmlpage.html`, `v4-test.mjs`, `v4-test-results.json`,
  `v4-beranda-390.png`, `v4-beranda-desktop.png`, `v4-side-by-side-390.png`,
  `v4-side-by-side-desktop.png`, `v4-beranda-*-pristine.png`, `seed-v4.py`,
  `staging-data.json`, `v4-design-review.md`, `v4-frontend-review.md`.
- `grep -c "tanpa shift"` / `trial` / `<pre` di `main.go` = 0/0/0.
- Diff luar-`htmlPage` `main.go` vs backup v3 = identik (kontrak dipenuhi).
- Uji Playwright `qa/v4-test.mjs` (port lokal 3211, data seed salinan): **44/44 PASS**,
  `qa/v4-test-results.json` (44/44), console error 0.
- Screenshot dibaca langsung: `v4-beranda-390.png`, `v4-beranda-desktop-pristine.png`,
  `v4-side-by-side-390.png` — struktur identik dengan preview (hero, checklist, tile,
  meter, antrean, bottom nav/sidebar); bukan gambar preview baru.

## Alur yang terbukti (bukan klaim)
| Alur | Bukti |
|---|---|
| Login tampil + salah ditolak + operator masuk | langkah uji 1–2 PASS + `v4-login-390.png` |
| Hero Rp9,39 juta + delta Turun 27,1% + grafik area 7 hari | langkah uji PASS + screenshot 390/desktop |
| Checklist 1 dari 3, Solar belum diisi | langkah uji PASS + screenshot |
| Tile POC 96.420 naik 2,4%, Rp97 ribu, 4 dari 5, antrean 3 | langkah uji PASS + screenshot |
| Meter 5 baris, PDAM reading 21.027,33, Solar Belum diisi, LPG Normal | langkah uji PASS + screenshot |
| Antrean 3 item Rp300/250/300 rb, Store 4000 | langkah uji PASS + screenshot |
| Utility Solar preview 210 liter Rp3.255.000 → simpan → hero Rp12,64 jt | langkah uji PASS |
| POC besok 100.676 tersimpan (dengan warning tanpa reading) | langkah uji PASS |
| Good Issue baru → badge 4 → laporan total Rp12.641.876 | langkah uji PASS |
| Approve Bearing stok 18 (mobile) + Belt stok 9 (desktop) | langkah uji PASS + `v4-approve-*.png` |
| Sidebar desktop + badge 3, overflow 0, ruang bottom nav 23px | langkah uji PASS |

## Masalah yang ditemukan saat QA (dan nasibnya)
1. **Dua FAIL awal ternyata bug uji, bukan bug aplikasi** (assert substring
   `Solar belum diisi` vs teks nyata `Solar Usage belum diisi`; issue baru dibuat
   tanpa memilih material sehingga yang terbuat Bearing, bukan Belt). Diperbaiki di
   `v4-test.mjs`, rerun 44/44. Dicatat karena menunjukkan uji awal tidak buta.
2. **Kegagalan run uji tengah jalan (TimeoutError)** — penyebab: server lama masih
   mengikat port 3211 dengan data yang sudah termutasi run sebelumnya, sehingga
   binary baru gagal bind (Go membuang error `ListenAndServe`). Pelajaran: bunuh
   server lama by PID persis + salin seed segar sebelum setiap run. Bukan bug aplikasi.
3. **`pkill -f ess-go-v4` membunuh shell sendiri** — pola pkill cocok dengan command
   line exec. Jangan ulangi; pakai PID dari `ss -ltnp`.
4. **`Rp3 jt` / `Rp2,8 jt` (pembulatan 1 desimal)** — diperbaiki: `rpShort` kini 2
   desimal (`Rp2,96 jt`, `Rp2,84 jt`, sesuai preview). Rerun 44/44.
5. **Sloplint 7 FAIL → 1 FAIL** (sisa: placeholder `—`, diwaiver tercatat) +
   37 REFLEX (spacing verbatim preview, diwaiver) + 4 WARN glass (diwaiver, owner).
   Tidak ada FAIL yang disembunyikan.
6. **Grafik area terlihat datar** — data nyata 7 hari memang berkisar Rp11,8–13,3 jt
   lalu jatuh ke Rp9,39 jt (Solar kosong). Jujur, tapi kurang dramatis dari preview.
   Bukan cacat; jangan "mempercantik" dengan data palsu.

## Yang TIDAK terbukti / masih terbuka
- **Keputusan owner tertunda (satu-satunya): hero Rp9,39 jt vs Rp12,66 jt preview.**
  Implementasi memilih angka jujur dari data nyata (lihat v4-design-review.md §1:
  selisih persis estimasi Solar). Bila owner tetap mau hero Rp12,66 jt, satu-satunya
  cara jujur adalah mengisi Solar sebagai estimasi/expected — yang bertentangan
  dengan status "Belum diisi" di layar yang sama. Owner harus memilih; tim tidak
  boleh hardcode.
- **Konten terlihat tanpa script (Hallmark floor 7): TIDAK terpenuhi** — aplikasi
  adalah SPA login-gated; tanpa JS hanya tampil layar login statis. Batasan
  arsitektur yang sudah ada sejak v3, bukan regresi v4.
- **Uji jari owner (X-01) belum dilakukan** — verifikasi di sini memakai Playwright
  headless, bukan perangkat owner. Deploy + health eksternal tetap wajib dicek
  setelah deploy (langkah deploy di laporan akhir).

## Verdict
**READY, dengan satu keputusan owner tertunda di atas.** Bukan NEEDS WORK: semua alur
input harian terbukti end-to-end 44/44, screenshot berdampingan ada dan sudah dibaca,
kontrak "hanya htmlPage" terbukti, tidak ada Rp0 / "tanpa shift" / "trial" / JSON mentah.
Skor jujur: implementasi B (baik, sesuai konsep matang), bukan A+ — grafik datar dan
delta −27,1% adalah konsekuensi jujur dari data preview sendiri, dan satu keputusan
angka hero tetap di tangan owner.
