# Rencana QA Logo Owner + PWA + Tipografi ESS — Reality Checker (Hana)

Tanggal: 12 Des 2026. Live: https://ess.alfanza.my.id. Kode: `ess-go/main.go`
(QA tidak mengedit `main.go`). Skrip yang diusulkan: `qa/logo-pwa-test.mjs`,
bukti ke `qa/logo-pwa/`.
**Verdict awal: NEEDS WORK** — sampai seluruh cek LP di bawah PASS di staging
lokal dengan screenshot + `qa/logo-pwa/test-results.json` yang dilihat Luna
sendiri, lalu verifikasi baca-saja di live setelah deploy. Klaim integrator
("logo sudah diganti", "PWA bisa diinstal") tanpa bukti itu = belum lolos.

## 0. Pemetaan role/skill → aturan spesifik → keputusan QA → bukti

| Role/skill | Aturan spesifik | Keputusan dalam rencana ini | Bukti yang dituntut |
|---|---|---|---|
| agency-agents Reality Checker (`~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md`) | Default "NEEDS WORK"; "never certify production ready without complete screenshot evidence"; "cross-check every claim against actual files, screenshots, and test-results.json — never take a report at face value"; automatic-fail: broken journeys, cross-device inconsistency, >3 dtk load, elemen interaktif mati | Verdict NEEDS WORK; tiap syarat jadi cek LP-xx terukur (angka, bukan kesan); satu FAIL = belum lolos; screenshot 390px+desktop wajib; alur utama diuji ulang penuh, bukan diasumsikan selamat dari ganti logo/font/SW | `qa/logo-pwa/test-results.json` + screenshot §7, dilihat Luna |
| AGENTS.md gerbang bukti skill + gerbang mutu UI | Laporan wajib memetakan skill → aturan → keputusan → bukti yang bisa dicek; UI tidak diserahkan tanpa screenshot mobile 390px yang dilihat + uji fungsi nyata (login + alur utama); "API health OK" bukan bukti selesai | Tabel ini + kolom bukti tiap cek; login NIK + utility + sparepart + role diuji nyata di staging (LP-40-an), bukan hanya cek aset statis | Hasil run §8 + screenshot §7 |
| AGENTS.md contoh selera owner | Aset/logo owner yang sudah ada wajib dipakai, jangan mengarang; referensi diekstrak ke kode nyata dan dibuktikan berdampingan | Logo wajib terbukti turunan file sumber owner (path + hash dicatat integrator), bukan gambar ulang/teks "ESS"; side-by-side logo sumber vs header/login/ikon (LP-03) | Hash sumber di `evidence.logoSource`, `side-by-side-logo-390.png` |
| Pola QA ESS yang ada (`qa/feedback-test.mjs`, `qa/transform-test.mjs`) | playwright-core lokal, `check()`→`test-results.json`, staging lokal `127.0.0.1:3325`, tolak host live untuk uji tulis, akun uji per role, screenshot `qa/<nama>/`, exit 1 bila ada FAIL | Skrip baru mengikuti pola yang sama persis (lihat §2), bukan framework baru; regresi memakai ulang `feedback-test.mjs` apa adanya | Header + struktur `qa/logo-pwa-test.mjs` |

## 1. Lingkup perubahan yang diuji

1. **Logo owner** tampil di header (topbar mobile + sidebar desktop), layar
   login, dan favicon — menggantikan mark teks "ESS" buatan kode saat ini.
2. **Ikon PWA**: 192×192, 512×512, maskable, apple-touch-icon.
3. **Tipografi**: Space Grotesk (judul), Inter (tubuh), JetBrains Mono
   (kode/NIK/angka mono — penugasan persis dikonfirmasi integrator, §9);
   `tabular-nums` pada angka; tubuh ≥14px, label ≥12px; warna judul `#00268C`.
4. **Manifest** valid dan konsisten (nama, start_url, scope, display, ikon,
   theme/background).
5. **Service worker** terdaftar dan aktif; **API tidak pernah basi** (tidak
   ada respons `/api/*` dari cache); **offline shell jujur** (shell tampil
   dengan pesan offline yang jelas, bukan data lama menyamar sebagai data kini).
6. **Splash** ±1,2 dtk hanya saat aplikasi dibuka, bisa di-skip dengan ketuk,
   menghormati `prefers-reduced-motion`.
7. **Alur utama tetap lolos**: login NIK, input utility, sparepart searchable,
   hak per role — regresi penuh `qa/feedback-test.mjs`.
8. Screenshot **390px + desktop** untuk login, beranda, utility, sparepart,
   splash, dan keadaan offline.

Di luar lingkup: deploy itu sendiri (QA verifikasi baca-saja setelahnya),
desain ulang layar, antrean offline untuk kirim data (kecuali integrator
mengklaimnya — maka wajib diuji, §9), push notification.

## 2. Pola uji lama yang dipakai ulang (hasil inspeksi `qa/`)

Dari `qa/feedback-test.mjs` (504 baris, pola paling mutakhir) dan
`qa/transform-test.mjs` (107 baris, pola asal):

- Import `chromium` dari playwright-core lokal
  (`~/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs`),
  executable `~/.cache/ms-playwright/chromium_headless_shell-1255/...`.
- `check(name, ok, detail)` mengumpulkan `{name, ok, detail}` → dicetak
  PASS/FAIL per baris → ditulis ke `<qa>/<nama>/test-results.json` bersama
  `errors` dan `evidence`; `step(name, fn)` menangkap exception jadi FAIL
  bernama, bukan crash tanpa catatan. Exit 0 hanya bila semua PASS.
- **Penjaga staging**: `ESS_BASE` default `http://127.0.0.1:3325`; host
  `ess.alfanza.my.id` ditolak mutlak (exit 2), base non-localhost ditolak
  tanpa `ESS_ALLOW_REMOTE=1`. Kredensial Administrator staging dari
  `ESS_ADMIN_PASS` atau file `ESS_ADMIN_CRED_FILE`
  (default `/tmp/ess-staging/cred.txt`, baris `password: ...`).
- Provisioning akun uji per role lewat API (NIK `900001`–`900006`, kandidat
  nilai role dicoba berurutan, 409 → reset kata sandi, tangani
  `must_change_password`), seed material/utility hanya bila staging kosong.
- Helper `api()`/`apiLogin()` (fetch + Bearer), `loginUI()` (isi
  `#username`/`#pass`, klik `#loginBtn`, tunggu `[data-screen="beranda"].active`,
  listener `pageerror`/`console error`/`dialog`), `shot()` (tunggu 350ms lalu
  screenshot fullPage), `visibleText()`, `clickText()`, `overflow()`
  (`scrollWidth > clientWidth + 1`).
- Konteks mobile `{viewport 390×844, deviceScaleFactor 2, timezoneId
  'Asia/Makassar'}`, desktop `1440×900`.
- `sideBySide(ref, shot, out, label)`: HTML dua gambar berdampingan →
  screenshot; referensi hilang = FAIL bukti hilang, bukan dilewati.
- Verifikasi simpan dibuktikan ke API (bukan hanya pesan UI), matriks hak
  dicatat di `evidence.apiMatrix`.

Yang **baru** untuk rencana ini (belum ada di skrip lama, ditambah di
`logo-pwa-test.mjs` tanpa mengubah pola di atas): parse header PNG (IHDR)
untuk dimensi ikon tanpa dependensi baru; audit `getComputedStyle` massal
(font-family, font-size, color, font-variant-numeric); `document.fonts.check`;
inspeksi `navigator.serviceWorker` + `caches.keys()`/`cache.match`;
`context.setOffline(true)`; konteks `reducedMotion: 'reduce'`; pengukuran
waktu splash dengan `performance.now()` + MutationObserver; fetch manifest
dan tiap ikon lalu validasi status/content-type/ukuran byte.

## 3. Temuan baseline dari kode saat audit (sebelum perubahan masuk)

Audit `main.go` saat rencana ditulis. Nomor baris wajib diverifikasi ulang
terhadap kode final; yang menentukan lolos adalah hasil skrip, bukan tabel ini.

| # | Temuan baseline | Bukti kode | Severity |
|---|---|---|---|
| B1 | Belum ada manifest, service worker, ikon PWA, apple-touch-icon, splash sama sekali. Route `/` hanya melayani HTML + `/favicon.ico`; path lain 404 | `main.go:4904-4924`, tidak ada `manifest`/`serviceWorker` di seluruh file | Kritis (fitur belum ada) |
| B2 | Logo saat ini mark teks "ESS" buatan kode (`.mark`) di 3 tempat: login, sidebar, topbar. Favicon SVG data-URI teks "ESS" `#0A2A8F`/emas, dan `/favicon.ico` mengembalikan SVG yang sama | `main.go:677`, `:720`, `:1100`, `:1120`, `:1128`, `:4905-4910` | Kritis (bukan logo owner) |
| B3 | Font tubuh `system-ui,-apple-system,Roboto,sans-serif`; tidak ada `@font-face`/link font. Space Grotesk/Inter/JetBrains Mono belum ada | `main.go:702` | Tinggi |
| B4 | Token `--t-xs:11px` dipakai luas (kicker, pill, badge, bottom nav, footer, versi, label KPI, chart-tip 12px sebagian) → melanggar label minimum 12px. `--t-body:14px` sudah benar sebagai token, tapi teks 11/12px tersebar di luar label murni | `main.go:691` + pemakaian `--t-xs` di ±30 aturan | Tinggi |
| B5 | Warna judul mengikuti `--ink:#14213D`, bukan `#00268C`; `--primary:#0A2A8F` juga bukan `#00268C`. `.head h1` 24px tanpa warna eksplisit | `main.go:683-686`, `:741` | Sedang |
| B6 | `tabular-nums` hanya di `.num`, `.row .amt`, `.kv dd`, `table.rep td`. KPI utility, total sparepart, angka chart, input angka belum tentu tabular | `main.go:715`, `:831`, `:838`, `:843` | Sedang |
| B7 | `prefers-reduced-motion` sudah ada untuk transisi/animasi global — splash wajib ikut aturan ini, jangan membuat animasi yang lolos darinya | `main.go:716` | Pantau |
| B8 | HTML dilayani `Cache-Control: no-cache`; favicon `public, max-age=86400`. Strategi cache SW tidak boleh menimpa kesegaran HTML/API yang sudah benar ini | `main.go:4908`, `:4919` | Pantau (regresi) |

Yang sudah sesuai dan tidak boleh regresi: login NIK + nama/role tampil,
utility simpan-semua terbukti API, sparepart searchable + satuan terkunci +
total otomatis, stock-in hanya Admin Sparepart (403 role lain), console
error 0, tanpa overflow 390px — semuanya dijaga LP-40-an via
`feedback-test.mjs`.

## 4. Lingkungan staging lokal (wajib, bukan live)

```bash
# 1. Build kode final integrator ke staging terpisah
mkdir -p /tmp/ess-staging
#    (go build -o /tmp/ess-staging/ess-go .  — atau binary hasil integrator)
PORT=3325 ESS_DATA=/tmp/ess-staging/data.json \
  ESS_ADMIN_CREDENTIAL_FILE=/tmp/ess-staging/cred.txt \
  /tmp/ess-staging/ess-go &

# 2. Uji logo/PWA/tipografi/splash/offline + regresi alur utama
cd ~/workspace/goals/engineering-smart-system-build/ess-go
ESS_BASE=http://127.0.0.1:3325 \
ESS_ADMIN_CRED_FILE=/tmp/ess-staging/cred.txt \
ESS_LOGO_SRC=/path/logo-owner-sumber.png \
node qa/logo-pwa-test.mjs; echo "exit=$?"
node qa/feedback-test.mjs; echo "exit=$?"   # regresi, wajib exit 0 juga
```

Aturan staging:

- SW hanya jalan di secure context: `http://127.0.0.1` memenuhi syarat di
  Chromium; jangan menguji SW di IP LAN http biasa lalu menyimpulkan gagal.
- Tiap run memakai konteks browser baru (profil bersih) agar SW/cache run
  sebelumnya tidak menyembunyikan kegagalan registrasi. Satu cek khusus
  (LP-33) memakai konteks yang sama untuk membuktikan update SW.
- `ESS_LOGO_SRC` (file logo sumber owner) **wajib disediakan integrator** —
  tanpa itu LP-03 FAIL (bukti asal-usul hilang), mengikuti pola
  `ESS_REF_UTILITY` di feedback-test.
- Uji tulis hanya di staging. Setelah deploy, verifikasi live bersifat
  baca-saja: fetch `/`, manifest, ikon, SW; login akun nyata hanya bila Luna
  yang melakukannya; tidak ada data uji ditulis ke live.

## 5. Kasus uji

### 5.1 Logo owner (LP-01..06)

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-01 | Logo di login | Buka `/` konteks baru 390px; temukan `<img>`/`<svg>` logo di area brand login; screenshot sebelum login | Elemen logo terlihat (bounding box >0, `naturalWidth>0` bila `<img>`), bukan teks "ESS" di `.mark`; alt/aria-label menyebut ESS/Engineering Smart System |
| LP-02 | Logo di header | Login operator 390px (topbar) + desktop 1440px (sidebar); screenshot beranda keduanya | Logo terlihat di topbar mobile **dan** sidebar desktop; tidak terpotong/terdistorsi (rasio tampil vs rasio asli selisih ≤2%); tanpa overflow horizontal |
| LP-03 | Asal-usul = file owner | Integrator catat path sumber + sha256 di `evidence.logoSource`; side-by-side sumber vs login/header/ikon 512 | `ESS_LOGO_SRC` ada dan hash cocok catatan; berdampingan dinilai Luna logo yang sama (bukan gambar ulang mirip); tidak ada mark teks "ESS" tersisa di DOM |
| LP-04 | Favicon | Fetch URL dari `<link rel="icon">` + `/favicon.ico`; parse dimensi/format | Keduanya 200, content-type gambar yang benar (png/svg/ico sesuai isi, bukan SVG menyamar `.ico` tanpa disengaja), ukuran ≥32×32 (atau SVG vektor logo owner), bukan lagi SVG teks "ESS" lama |
| LP-05 | Logo tidak pecah di retina | Screenshot 390px deviceScaleFactor 2, periksa `currentSrc`/`naturalWidth` vs lebar tampil | `naturalWidth ≥ 2×` lebar tampil CSS (atau SVG); tidak buram yang terlihat di screenshot |
| LP-06 | Kegagalan muat logo | Blokir request aset logo (route abort), muat ulang login | Layout tidak runtuh: teks brand "Engineering Smart System" tetap terbaca, tombol Masuk tetap bisa diklik, tanpa overflow; alt text tampil, bukan ikon gambar rusak yang menggeser layout >8px |

### 5.2 Ikon PWA + manifest (LP-10..17)

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-10 | Manifest terhubung & valid | Ambil `<link rel="manifest">`, fetch, `JSON.parse` | Link ada di `<head>`; fetch 200; content-type `application/manifest+json` atau `application/json`; JSON valid tanpa trailing comma |
| LP-11 | Field wajib manifest | Periksa isi JSON | `name` dan `short_name` menyebut ESS; `start_url` ada dan fetch-nya 200; `scope` mencakup start_url; `display` = `standalone` (atau `minimal-ui` bila diputuskan, dicatat); `theme_color` + `background_color` hex valid dan sama dengan `<meta name="theme-color">` |
| LP-12 | Ikon 192 + 512 | Fetch tiap entri `icons`, parse IHDR PNG | Ada ikon `192x192` dan `512x512` purpose `any` (atau tanpa purpose); dimensi PNG **persis** sesuai deklarasi `sizes`; 200; content-type `image/png`; ukuran file >1KB (bukan placeholder kosong) |
| LP-13 | Ikon maskable | Entri purpose mengandung `maskable`; periksa padding aman: logo utuh di dalam lingkaran aman 80% (cek visual crop lingkaran + squircle di side-by-side) | Ada ikon maskable ≥512×512; pada crop lingkaran 80% tidak ada bagian logo penting terpotong; latar penuh sampai tepi (tidak transparan di sudut) |
| LP-14 | Apple touch icon | `<link rel="apple-touch-icon">`, fetch, parse IHDR | Ada, 180×180 PNG, 200; tidak transparan (latar solid, iOS menghitamkan transparansi); meta `apple-mobile-web-app-capable`/title bila dipakai integrator dicatat |
| LP-15 | Konsistensi ikon = logo owner | Side-by-side ikon 512 + maskable crop vs `ESS_LOGO_SRC` | Logo yang sama, tidak terdistorsi (rasio ≤2%), tidak ada teks tambahan yang tidak ada di sumber |
| LP-16 | Cache header aset PWA | Header respons manifest/ikon/SW | Ikon boleh cache panjang **hanya bila** nama file berversi/hash; manifest + SW `no-cache`/`max-age` pendek sehingga update ikon tidak tertahan berhari-hari; catat header aktual di evidence |
| LP-17 | Kriteria instalabilitas (Chromium) | Di staging: manifest+ikon+SW aktif (LP-30), dengarkan `beforeinstallprompt` (dicatat, tidak wajib muncul di headless) | Semua prasyarat teknis PASS (LP-10..14, LP-30); prompt nyata diverifikasi manual di Chrome Android oleh Luna (§6) — headless tidak memalsukan klaim "bisa diinstal" |

### 5.3 Tipografi (LP-20..27)

Penugasan yang diuji (konfirmasi integrator §9): judul/display = Space
Grotesk, tubuh/UI = Inter, kode/NIK/angka mono = JetBrains Mono.

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-20 | Font benar-benar termuat | `document.fonts.check('16px "Space Grotesk"')` dst. setelah `document.fonts.ready`; catat request font di network | Ketiganya `true`; tidak ada request font 404; `font-display: swap` (atau optional) sehingga teks tidak tak terlihat menunggu font |
| LP-21 | Judul memakai Space Grotesk | `getComputedStyle` pada h1 beranda, h2 kartu, judul login, judul sheet/dialog | `font-family` terhitung diawali `"Space Grotesk"` untuk semua sampel judul |
| LP-22 | Tubuh memakai Inter | Sampel paragraf, label form, tombol, item nav, isi tabel | `font-family` terhitung diawali `Inter` untuk semua sampel tubuh/UI |
| LP-23 | Mono memakai JetBrains Mono | Sampel kode material, NIK di daftar pengguna, angka mono yang ditandai integrator | `font-family` terhitung diawali `"JetBrains Mono"`; bila integrator memutuskan angka KPI juga mono, sampel KPI ikut wajib |
| LP-24 | Tabular-nums pada angka | Sampel: KPI utility (LWBP/WBP/Air/Gas), total sparepart, amount riwayat, sel tabel laporan, label nilai chart | `font-variant-numeric` mengandung `tabular-nums` pada semua sampel angka; lebar digit "111" vs "888" pada font/ukuran sama selisih ≤1px (uji ukur canvas/DOM) |
| LP-25 | Ukuran minimum | Audit massal semua elemen teks terlihat di login + beranda + utility + sparepart (390px dan desktop): kumpulkan computed font-size + teks | **0 elemen** teks terlihat <12px; teks tubuh/paragraf/isi ≥14px; label/badge/nav/footer ≥12px. Daftar pelanggar (selector+teks+ukuran) ditulis ke evidence bila ada — satu saja = FAIL |
| LP-26 | Warna judul `#00268C` | Computed color sampel LP-21 | Semua `rgb(0, 38, 140)` persis; judul di atas latar gelap (bila ada) dikecualikan eksplisit dan dicatat, bukan diam-diam lolos |
| LP-27 | Font tidak merusak layout | Screenshot 390+desktop semua layar utama; `overflow()`; periksa tombol/nav tidak terpotong, angka KPI tidak wrap aneh | Tanpa overflow horizontal; tidak ada teks terpotong ellipsis baru di label nav/tombol; screenshot dinilai Luna (densitas tetap rapat khas ESS, bukan membengkak karena font baru) |

### 5.4 Service worker, kesegaran API, offline (LP-30..37)

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-30 | SW terdaftar & mengendalikan | Konteks baru buka `/`, tunggu `navigator.serviceWorker.ready`, muat ulang | Registrasi ada, scope `/` (atau mencakup start_url), state `activated`; setelah reload `navigator.serviceWorker.controller` bukan null; 0 error konsol dari SW |
| LP-31 | Isi cache hanya shell | Enumerasi `caches.keys()` + isi tiap cache | Cache berisi shell/aset statis (HTML, ikon, font) dengan nama berversi (mengandung versi app); **0 URL `/api/*`** di semua cache; tidak ada token/kredensial di cache |
| LP-32 | API tidak basi (baca) | Login; catat nilai dari `GET /api/overview` (atau materials); ubah data lewat API (mis. stock-in Admin Sparepart / utility); fetch ulang dari halaman yang dikendalikan SW | Respons kedua mencerminkan data baru (nilai berubah sesuai mutasi); header/strategi membuktikan network-first/network-only untuk `/api/*`, bukan cache-first |
| LP-33 | Update SW tidak mengunci versi lama | Di konteks sama: sajikan SW versi berubah (integrator naikkan versi cache), muat ulang ≤2× | Versi baru aktif, cache lama terhapus (`caches.keys()` hanya versi kini), HTML yang tampil adalah versi baru (meta `ess-version` cocok), pengguna tidak terjebak shell lama |
| LP-34 | POST tidak di-cache/diputar ulang | Kirim POST utility/sparepart saat online; periksa cache; kirim POST saat offline | POST online tersimpan sekali di API (tidak dobel); POST offline **gagal jujur** (pesan error jelas, tidak ada klaim "tersimpan"), dan saat online lagi tidak terkirim diam-diam tanpa sepengetahuan pengguna (kecuali antrean eksplisit yang diumumkan UI — §9) |
| LP-35 | Offline shell jujur | Setelah online + SW aktif: `context.setOffline(true)`, reload; screenshot 390px | Shell/login tampil (bukan halaman error browser); ada pesan offline Bahasa Indonesia yang jelas; **tidak ada angka KPI/data lama ditampilkan seolah data kini** — data lama hanya boleh tampil bila diberi label basi + waktu terakhir; tombol/form yang butuh jaringan nonaktif atau memberi pesan, bukan gagal diam |
| LP-36 | Pulih saat online lagi | `setOffline(false)`, ketuk coba lagi / reload | Data segar termuat tanpa hapus cache manual; pesan offline hilang; login/alur utama jalan lagi |
| LP-37 | Logout tidak meninggalkan data | Login, logout, periksa cache + reload offline | Setelah logout tidak ada data pengguna (nama, KPI, daftar) yang bisa dilihat dari cache; layar kembali ke login |

### 5.5 Splash (LP-40..45)

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-40 | Splash tampil saat buka, ±1,2 dtk | Konteks baru, catat `performance.now()` saat splash terlihat dan saat hilang (MutationObserver), screenshot di tengah splash | Splash dengan logo owner terlihat; durasi tampil 1.000–1.400ms (target 1.200); setelah hilang login/beranda langsung bisa dipakai (input bisa diisi) |
| LP-41 | Ketuk untuk skip | Konteks baru, ketuk/klik splash pada ±300ms | Splash hilang ≤200ms setelah ketuk; tidak ada layar kosong/berkedip sesudahnya |
| LP-42 | Hanya saat buka | Dalam sesi sama: navigasi hash antar layar, submit login, buka/tutup sheet, reload halaman | Splash **tidak** muncul lagi pada navigasi internal dan submit login; perilaku reload sesuai keputusan §9 (usulan QA: hanya buka pertama per sesi tab — reload dalam sesi yang sama tanpa splash) dan konsisten dengan keputusan itu |
| LP-43 | Reduced motion | Konteks `reducedMotion: 'reduce'`, buka aplikasi | Tidak ada animasi splash (computed animation/transition none atau splash langsung statis); splash hilang ≤1.200ms dan tetap bisa di-skip; konten tidak tertahan animasi |
| LP-44 | Splash tidak memblokir kerja | Ukur waktu sampai input NIK bisa diisi pada buka pertama; bandingkan tanpa splash (skip langsung) | Input bisa dipakai segera setelah splash hilang/skip; splash tidak menunda fetch API/login di belakangnya (request jalan selama splash tampil, dibuktikan urutan network) |
| LP-45 | Splash di desktop + 390px | Screenshot splash kedua viewport | Logo tidak terpotong/terdistorsi, latar konsisten theme/background manifest, tanpa overflow |

### 5.6 Regresi alur utama (LP-50..54, memakai ulang pola feedback)

| ID | Kasus | Cara uji | Kriteria PASS (terukur) |
|---|---|---|---|
| LP-50 | Suite feedback penuh | `node qa/feedback-test.mjs` di staging yang sama | Exit 0 (seluruh FB PASS): 6 role login NIK + nama/role tampil, quick action, More terkunci, utility gambar-3 simpan terbukti API, sparepart searchable + satuan terkunci + total, stock-in 403/201, buat akun, chart tooltip, side-by-side, console error 0 |
| LP-51 | Login NIK di bawah SW aktif | Konteks yang sudah dikendalikan SW: logout → login NIK operator | Login berhasil, nama+role tampil, tidak ada splash kedua (LP-42), tidak ada data pengguna sebelumnya bocor |
| LP-52 | Utility + sparepart setelah ganti font | Isi utility dan pemakaian sparepart di 390px (di dalam LP-50, dicek visual di screenshot baru) | Field, badge, panel konsumsi, total otomatis terbaca penuh; angka tabular (LP-24); tidak ada label terpotong |
| LP-53 | Role tidak berubah | Matriks `evidence.apiMatrix` run baru vs baseline feedback | Stock-in hanya Admin Sparepart 201, lima role lain 403; `GET /api/users` hanya Administrator 200 |
| LP-54 | Performa buka pertama | Ukur load `/` konteks baru (staging lokal) sampai login interaktif, termasuk splash | Interaktif ≤3.000ms di staging lokal (automatic-fail Reality Checker >3 dtk); berat total aset baru (logo+ikon+font) dicatat di evidence, font subset/woff2, bukan TTF penuh tanpa alasan |

## 6. Uji manual pendamping (tidak digantikan skrip)

- Luna melihat sendiri screenshot 390px + desktop + side-by-side logo/ikon:
  logo benar-benar logo owner, tajam, proporsi benar, splash tidak norak,
  tipografi rapat dan terbaca, judul `#00268C` terasa sebagai warna brand.
- Chrome Android nyata (HP Alif): buka https://ess.alfanza.my.id setelah
  deploy → menu "Instal aplikasi/Tambahkan ke layar utama" muncul, ikon di
  home screen benar (maskable tidak terpotong), buka dari ikon → splash
  sekali, login NIK jalan, matikan data → pesan offline jujur.
- iOS Safari bila tersedia: Add to Home Screen → apple-touch-icon benar,
  tidak hitam/transparan aneh. Bila tidak ada perangkat, catat sebagai
  belum terverifikasi — jangan diklaim lolos.
- Ketuk fisik splash untuk skip dan rasakan durasi ±1,2 dtk tidak mengganggu.

## 7. Bukti screenshot wajib (`qa/logo-pwa/`)

- `splash-390.png`, `splash-desktop.png`, `login-logo-390.png`,
  `login-logo-desktop.png`
- `beranda-logo-390.png`, `beranda-logo-desktop.png` (header/sidebar)
- `utility-tipografi-390.png`, `sparepart-tipografi-390.png`,
  `laporan-tipografi-desktop.png`
- `offline-390.png` (shell + pesan offline), `online-pulih-390.png`
- `side-by-side-logo-390.png` (sumber owner vs login/header),
  `ikon-maskable-crop.png` (lingkaran aman 80% + squircle)
- `test-results.json` (results + errors + evidence: hash logo sumber, isi
  manifest, dimensi+ukuran tiap ikon, header cache, sampel computed style,
  daftar pelanggar ukuran font, isi cache SW, durasi splash terukur,
  matriks API, daftar screenshot)

## 8. Kriteria masuk / keluar dan automatic-fail

- **Masuk uji final**: integrator menyatakan selesai + binary staging bisa
  dibangun dari `main.go` final + `ESS_LOGO_SRC` tersedia + keputusan §9
  dijawab (atau QA memakai usulan §9 dan mencatatnya).
- **Keluar (LOLOS)**: `logo-pwa-test.mjs` exit 0 **dan** `feedback-test.mjs`
  exit 0 di staging lokal, seluruh screenshot §7 ada dan dilihat Luna,
  uji manual §6 Android lolos. Satu FAIL = NEEDS WORK, perbaiki lalu run
  ulang penuh kedua skrip (bukan hanya cek yang gagal).
- **Automatic-fail (langsung NEEDS WORK, tanpa negosiasi)**:
  - Logo/ikon bukan turunan file owner, atau mark teks "ESS" lama masih ada.
  - Ikon 192/512/maskable/apple-touch hilang, dimensi tidak persis, atau
    maskable terpotong di zona aman.
  - Manifest tidak valid / start_url 404 / theme tidak konsisten.
  - Ada URL `/api/*` di Cache Storage, API menampilkan data basi setelah
    mutasi, POST offline diklaim tersimpan, atau data lama tampil sebagai
    data kini saat offline.
  - Splash muncul di navigasi internal/submit login, tidak bisa di-skip,
    >1.400ms, atau menganimasi di reduced-motion.
  - Teks terlihat <12px, tubuh <14px, judul bukan `#00268C`, angka utama
    tidak tabular, font keluarga salah di sampel.
  - Regresi alur utama (LP-50 exit ≠ 0) atau console/page error >0.
  - Klaim "bisa diinstal" tanpa bukti §6 di perangkat nyata.

## 9. Pertanyaan terbuka untuk owner/integrator

1. **File logo sumber owner**: path + format (PNG/SVG) + varian terang/gelap
   bila ada. Tanpa ini LP-03 tidak bisa PASS.
2. **Penugasan font persis**: JetBrains Mono untuk apa saja — kode material +
   NIK saja, atau juga angka KPI/total? Space Grotesk untuk semua judul
   termasuk judul kartu kecil, atau hanya display/h1?
3. **Hosting font**: self-host (woff2 subset, ikut precache SW — usulan QA,
   agar offline tetap benar) atau Google Fonts (ketergantungan jaringan +
   privasi; offline shell akan jatuh ke fallback)?
4. **Semantik splash saat reload**: usulan QA hanya buka pertama per sesi
   tab; reload tanpa splash. Setuju, atau splash tiap reload?
5. **Theme/background color** manifest + splash: samakan `#00268C`, atau
   latar terang aplikasi (`#EFF3F9` baseline) dengan logo di tengah?
6. **Perilaku offline untuk input**: blokir jujur dengan pesan (usulan QA),
   atau antrean kirim saat online lagi (maka wajib cek antrean terlihat,
   bisa dibatalkan, tidak dobel)?

## 10. Checklist PASS/FAIL ringkas (diisi dari test-results.json)

- [ ] LP-01..06 Logo owner di login/header/favicon, asal-usul terbukti
- [ ] LP-10..17 Manifest valid, ikon 192/512/maskable/apple-touch persis
- [ ] LP-20..27 Space Grotesk/Inter/JetBrains Mono termuat & terpakai,
      tabular-nums, ≥14px tubuh / ≥12px label, judul `#00268C`
- [ ] LP-30..37 SW aktif, API tidak basi, offline jujur, pulih, logout bersih
- [ ] LP-40..45 Splash ±1,2 dtk, tap-skip, hanya saat buka, reduced-motion
- [ ] LP-50..54 Regresi feedback exit 0, role utuh, buka pertama ≤3 dtk
- [ ] §6 Manual Android instal + ikon home screen; Luna lihat screenshot
- [ ] Verdict akhir Hana: LOLOS / NEEDS WORK (default) + daftar FAIL tersisa
