# Laporan Perbaikan Gerbang 5 — ESS v1.7.1

Integrator tunggal: Frontend Developer (`agency-agents/engineering/engineering-frontend-developer.md`).
Satu-satunya file kode yang diubah: `main.go` (8.836 → 9.235 baris).
Binary `ess-go-gerbang5` md5 `c1a0aaa00ff4ed1f8696ae2d046bcad4`, dibangun
Go 1.23.12 lokal. Input: `gerbang5-finish-gate.md` (HOLD),
`gerbang5-aksesibilitas.md` (TIDAK LULUS), `gerbang5-hana.md` (LOLOS —
tidak diregresi), `laporan-fase4.md`.

## 1. Tujuan

Menutup wajib-perbaiki terukur Finish Gate 1–4 + kegagalan a11y/CWV
Gerbang 5, membuktikan dengan probe clipping internal baru dan probe
CWV/a11y metode yang sama, tanpa regresi Gerbang 1/2/Fase 4, lalu
deploy v1.7.1 ke VPS 1 dengan backup dan verifikasi eksternal.

## 2. Temuan / akar masalah (sebelum → sesudah, terukur)

| # | Sebelum (v1.7.0, bukti gerbang) | Akar | Sesudah (v1.7.1, probe `gerbang5-fix-probe.mjs` 43/43) |
|---|---|---|---|
| 1 Desktop | Sapaan cw 0/sw 117, judul Biaya cw 66/sw 74 @1280; kartu terpotong kiri, KPI lebar 0 (reproduksi sendiri `gerbang5-fix-before-desktop1280.png`, 1024/1280/1440 sama) | `.alertcard{grid-column:span 12}` warisan grid 12 kolom menciptakan 12 kolom implisit di `.screen` 1 kolom sesudah antrean dipindah keluar `.grid` di Fase 4 | Nol clipping internal + overflow dokumen 0 di 16 rute+404 × 320/390/540/1024/1280/1440 × terang+gelap (12 kombinasi CLIP-*); sapaan cw=sw=900, Biaya cw=sw=295 @1280 |
| 2 Input Utility | `12/13/2026`, `01:01 PM`; bilah aksi menimpa bantuan; nav aktif Monitoring; duplikasi Lihat riwayat | Native input locale browser; sticky tanpa ruang bawah; NAV_PARENT utility-input=monitoring | Tampil `13/12/2026` + `13.35`, `.value` tetap ISO, picker native jalan; bilah tidak menimpa bantuan/pratinjau di akhir gulir; nav aktif tombol tengah Input (aria-current+ring emas); Lihat riwayat dihapus, tab tetap |
| 3 Ikon/caption/WBP | Gas = tetes sama Air; caption donut 6 baris kolom 60px; `W-1.000 L-1.000` | Ikon flame disederhanakan jadi tetes; caption di ringwrap; singkatan W/L | Flame Lucide asli vs droplets berbeda path (IKON-1); caption di bawah ring 2 baris (CAP-1); `WBP 1.000 · LWBP 1.000` (WBP-1) |
| 4 KPI/densitas | Tile Pemakaian mengulang antrean; KPI `2 terlambat` vs antrean `3 input terlambat`; tile utility di bawah lipatan (uboxTop ±1.234 pada seed antrean penuh sesudah perbaikan awal) | KPI = status antrean; definisi terlambat beda (meter saja vs meter+POC); urutan biaya sebelum utility | KPI angka hari/bulan ini (Utility/Biaya/POC/Sparepart, aria penuh); terlambat satu definisi 3=3 (KPI-2); uboxTop **727** < 780 (844−nav 64), kartu utility top 652 (DENS-1) |
| 5a Kontras gelap | Lihat detail 2,36 (<4,5); fokus/batas segmen 2,59 (<3) | Satu token `--primary:#2B4BC4` dipakai isi + teks + fokus | Token peran `--link/--focus:#8FA8F0` + isi gelap `#4468DC`: Lihat detail **7,32**, fokus **7,32** di kartu / **8,05** di latar, batas segmen **3,02**, teks putih di segmen **4,93**, target Hari 44px |
| 5b Teks 200% | Overflow Beranda 7px, Input Utility 15px, label nav bertumpuk | Nav tinggi tetap + label nowrap; grid aksi min-content; judul/angka nowrap | Overflow **0 di 16 rute**, label nav membungkus tidak bertumpuk (A11Y-teks200) |
| 5c Sheet/lonceng/error | aria-expanded sheet tetap false + fokus tidak masuk; lonceng tanpa expanded/haspopup; error login/utility tanpa aria-invalid/describedby/fokus | `closeSheet()` di dalam `openSheet()` membuang pemicu; popover tanpa sinkronisasi; pola POC belum diikuti | Sheet expanded true + fokus masuk + trap Tab, Escape kembali ke pemicu; lonceng/pencarian/profil expanded+haspopup+fokus; error login (kedua field), utility kosong, tanggal: aria-invalid+describedby+fokus field pertama |
| 6a CLS Beranda | **0,577** (login digambar lalu diganti Beranda) | Keadaan login diputuskan sesudah paint | **0** (3/3 run): sesi diputuskan di head sebelum paint, shell tampil sesudah data siap dalam satu paint |
| 6b LCP login | **4,65 dtk** (logo 306KB + horizontal 163KB + HTML 287KB tanpa gzip + 3 font preload) | Aset pra-login ukuran penuh berebut Slow 4G | **1,51 dtk** median (1512/1504/1508ms): HTML gzip 301→75KB, logo owner ukuran tampil 313→88KB (dibuat server dari berkas asli, berkas owner tidak diubah), logo shell ditunda sesudah login, preload font hanya Inter, video splash ditunda sesudah paint, precache SW logo kecil |
| 6c INP | Proxy lab event terlama 56–192ms, INP lapangan tidak terukur | Tidak ada CrUX/RUM | Proxy lab yang sama: event terlama **88ms**, longtask 99ms, CLS interaksi 0 — tetap dinyatakan **bukan INP lapangan** |
| Slop sisa | Dua baris pill bertumpuk; Laporan grid teks polos; Kalibrasi redundan + derau nama induk | Pola nav sama berlapis; ovtile tanpa kartu; judul berulang | Subnav tautan ringkas (garis bawah aktif) vs segnav segmented; Laporan tile kartu ber hierarki; Kalibrasi satu judul + ringkasan hitungan, nama data induk sebaris kecil `(data induk: …)` |

## 3. Keputusan

- Probe overflow dokumen dinyatakan tidak cukup: probe clipping
  internal (`CLIP_FN` di `gerbang5-fix-probe.mjs`) mengukur
  `scrollWidth ≤ clientWidth` per elemen teks/kotak terlihat +
  bounding box di luar viewport, semua rute × 6 lebar × 2 tema.
  Wadah gulir sah (`.repwrap/.segnav/.subnav`) dikecualikan eksplisit.
- Tanggal/jam: field teks format Indonesia dengan `.value` ISO
  dipertahankan untuk seluruh kode lama + tombol picker native
  (`showPicker`), diterapkan ke semua field tanggal/jam, bukan hanya
  Input Utility. Keyboard bisa mengetik `13/12/2026` / `13.35`.
- Logo owner tetap: varian kecil dibuat server-side dari berkas asli
  (`logoKecil`, bilinear premultiply alpha, cache), bukan logo baru.
  Splash video owner tetap ±5 detik, unduhannya ditunda sesudah paint.
- Urutan Beranda: Pemakaian utility sebelum Biaya sparepart (struktur
  owner v0), KPI satu baris 4 di 390 dengan angka ringkas
  (`Rp2,77 jt`), pill antrean sebaris kanan.
- Nav layar input (utility-input/poc/sparepart-input/sparepart-pakai)
  menandai tombol tengah Input; tepat satu aria-current per permukaan
  dipertahankan (Fase 4 L3-nav-aktif hijau).
- Ekspektasi versi di `fase4-probe.mjs` V-1 diperbarui v1.7.0→v1.7.1
  (satu-satunya perubahan probe lama; isi cek tidak dilonggarkan).

## 4. Spesifikasi / yang diubah di `main.go`

- Desktop: `.grid>.alertcard`/`.grid>.admincard` span 12 (baris 1684),
  anak layar `grid-column:1/-1`, costhead membungkus.
- Lapisan CSS Gerbang 5 (baris 2029–~2140): sesi/CLS, densitas
  antrean/KPI, caption donut `.costcap`, segmen ≥44, ruang bawah form
  utility, `.datewrap`, nav teks 200%, subnav ringkas, tile Laporan,
  aria-invalid.
- Token gelap `--primary:#4468DC; --link/--focus:#8FA8F0` (baris 1442);
  fokus/teks tautan memakai token peran.
- JS: `enhanceDateTime` (2762), sheet/popover aria+fokus+trap (2946),
  NAV_PARENT input (3064), `renderKpis` baru (3626), caption donut
  (3743), `loginError` (4116), validasi tanggal/utility ber-aria,
  `setLoggedIn` logo tunda + `body.ready`, ikon flame/droplets (2871).
- Server Go: gzip HTML sekali-kompresi (8023), `logoKecil` resize+cache
  (8040), SW precache logo kecil + cache `ess-shell-v1.7.1`, versi
  v1.7.1 di meta/health/profil/log. `gofmt` bersih, `go vet` bersih.

## 5. Bukti — pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| engineering-frontend-developer | Responsive+accessible default, CWV dari awal, satu integrator file bersama | Semua edit `main.go` oleh integrator; regresi G1/G2/Fase4 wajib hijau sebelum deploy | G1 21/21, G2 34/34, Fase4 49/49, Gerbang5-fix 43/43 pada md5 c1a0aaa0… |
| frontend-ui-engineering | Verifikasi dengan alat proyek; hierarki/komponen konsisten; target sentuh | Probe proyek diperluas (clipping internal), bukan alat baru; KPI/antrean/utility satu hierarki keputusan | `gerbang5-fix-probe.mjs` + `gerbang5-fix.log` + `gerbang5-fix-results.json` |
| accessibility | Kontras AA 4,5 teks/3 komponen; error aria-invalid+describedby+fokus; dialog fokus masuk+kembali; resize teks 200% | Token link/focus terpisah; pola error POC diterapkan login/utility; sheet/popover fokus+trap | A11Y-* di log: 7,32/8,05/3,02, teks200 0/16 rute, sheet/lonceng/error hijau |
| better-colors | Token semantik per peran, jangan pinjam token isi untuk teks; ukur pasangan ter-render, ubah lightness | `--link/--focus` peran sendiri; isi gelap dinaikkan lightness-nya; diukur dari computed style | main.go:1442; A11Y-kontras/fokus/segmen-gelap |
| better-motion | Motion hemat, reduced-motion mati, jangan animasi layout | Tidak ada animasi baru; sheet/pop fade 150–180ms lama dipertahankan, `prefers-reduced-motion` mematikan sheet/pop; press scale .97 lama | CSS Gerbang 5 baris terakhir; audit lama reduced-motion 0 detik tidak diubah |
| core-web-vitals | Ukur dulu kondisi dinyatakan; LCP ≤2,5/CLS ≤0,1; jangan klaim INP tanpa data lapangan | Metode lab sama persis gerbang5-probe (Slow 4G, CPU 4×, 3 run median, splash mati); INP dinyatakan proxy | CWV-* di log: LCP login 1,51 dtk, CLS Beranda 0, LCP Beranda 0,86 dtk, event terlama 88ms |

Screenshot viewport nyata yang dilihat integrator sendiri:
`gerbang5-fix-shots/desktop1280-beranda.png` (+gelap),
`390-beranda.png`, `390-beranda-bawah.png`, `390-beranda-gelap.png`,
`390-utility-input.png`, `390-utility-input-bawah.png`,
`390-login-error.png`; sebelum: `gerbang5-fix-before-desktop1280.png`.
Desktop utuh (sapaan, antrean pill kanan, KPI, utility kiri, biaya
kanan, caption 2 baris, WBP/LWBP utuh, Gas api ≠ Air tetes); 390 tile
utility masuk lipatan pertama; Input Utility `13/12/2026` + `13.35`.

## 6. Risiko & yang belum terverifikasi

- Finger test Alif di live (login + alur operator) tetap gerbang
  manusia, belum terjadi. Penilai Finish Gate + auditor a11y perlu
  menilai ulang layar berubah sebelum v1.7.1 dinyatakan selesai.
- CWV adalah lab staging lokal (TTFB lokal, splash dimatikan sesuai
  metode audit); INP lapangan, screen reader nyata, forced-colors
  tidak terverifikasi. LCP kunjungan pertama dengan splash owner
  tetap menampilkan poster splash lebih dulu (keputusan owner).
- Field tanggal teks: picker native bergantung `showPicker`
  (Chromium/Android modern); tanpa itu tombol jatuh ke fokus+klik
  input native tersembunyi, dan mengetik manual selalu jalan.
- Koreksi merek L2 masih menunggu konfirmasi owner (tidak diubah).
- `ess-go-gerbang5.gz` tertinggal di repo lokal + VPS 1 sebagai
  artefak staging, pola fase sebelumnya.

## 7. Langkah berikut / gerbang + deploy

Deploy selesai: backup VPS 1 `/root/ess-go/ess-go.bak-gerbang5-pre`
(md5 v1.7.0 `b8ae9f8f…`) + `ess-data.json.bak-gerbang5-pre`; binary
baru md5 `c1a0aaa0…` sama dengan staging teruji, cutover port 3200.
Verifikasi eksternal sesudah cutover:
`GET https://ess.alfanza.my.id/api/health` =
`{"app":"ess-go","status":"ok","version":"v1.7.1"}`, meta
ess-version 1.7.1, HTML `Content-Encoding: gzip` 76.840 byte,
`logo-login-360.png` 200 (90.096 byte), SW cache `ess-shell-v1.7.1`
dengan precache logo kecil.
Berikutnya: penilaian ulang Finish Gate + a11y/CWV independen atas
bukti ini, lalu finger test Alif. Rollback: salin
`ess-go.bak-gerbang5-pre` ke `ess-go` dan restart proses port 3200.
