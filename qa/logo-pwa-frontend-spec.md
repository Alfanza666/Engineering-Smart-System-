# ESS — Spec Frontend PWA + Splash + Font Self-Hosted (siap tempel)

- Tanggal: 12 Des 2026 · Penulis: Frontend/PWA worker · Status: **SPEC, belum diintegrasikan**
- Target: ESS live `https://ess.alfanza.my.id`, Go stdlib `net/http` port 3200 (VPS 1),
  UI satu file `const htmlPage` di `main.go`.
- Worker ini **tidak mengedit `main.go`**. Integrator yang menempel kode di spec ini.
- Aset font sudah disiapkan & terverifikasi di `qa/logo-pwa/fonts/` (lihat §4).
- Ikon 192/512/maskable diasumsikan dari worker logo; spec ini menetapkan path kontraknya (§5).
  Bila ikon belum ada, PWA belum installable — jangan klaim selesai sebelum ikon nyata terpasang.

> **Peringatan tempel (penting):** `htmlPage` adalah Go *raw string* berdeliminer backtick
> (`main.go:669`–`main.go:3022`). Semua CSS/JS yang ditempel ke dalamnya **tidak boleh
> mengandung karakter backtick** dan tidak boleh memakai template literal JS.
> Seluruh kode di spec ini sudah ditulis tanpa backtick (string biasa + konkatenasi).

> **Diskrepansi warna yang harus diputuskan integrator/owner:** brief menetapkan
> `theme #00268C`, sedangkan token live saat ini `--primary:#0A2A8F`
> (`main.go:685`, favicon `main.go:677`/`4908`). Spec ini mengikuti brief (`#00268C`)
> untuk manifest, `theme-color`, dan latar splash agar tidak ada *flash* warna saat
> aplikasi dibuka dari ikon. Rekomendasi: samakan token `--primary` ke `#00268C`
> dalam rilis yang sama, atau ubah ketiganya kembali ke `#0A2A8F` — yang tidak boleh
> adalah campuran keduanya.

---

## 1. Temuan inspeksi `main.go` (grep, 12 Des 2026)

`main.go` = 5.652 baris, `go.mod`: `module ess-go`, `go 1.23`. Import hanya stdlib
(`main.go:3`–`24`); **belum ada `embed`**.

| Hal | Temuan | Bukti file:baris |
|---|---|---|
| UI | Satu `const htmlPage` raw string: `<head>`+CSS inline, body, satu `<script>` inline | `main.go:669` (mulai), CSS `678`–`1095`, `</head>` `1096`, `<body>` `1097`, `<script>` `1506`–`3020`, `</html>` `3022` |
| Penyajian `/` | Handler `/` hanya melayani `/` persis + `/favicon.ico` (SVG inline); path lain → 404 JSON. Header: `text/html; charset=utf-8`, `Cache-Control: no-cache`, `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` | `main.go:4902`–`4924` (mux `4902`, handler `/` `4904`, favicon `4905`–`4911`, 404 `4912`–`4915`, header+`w.Write([]byte(htmlPage))` `4919`–`4923`) |
| Route API | Semua `/api/*`: backend di `registerBackend` + sisanya di `main()` | `registerBackend` `main.go:4203` (`/api/me` `4204`, `/api/config` `4215`, `/api/overview` `4486`, import `4568`–`4574`, dst.); di `main()`: `/api/health` `4925`, `/api/login` `4931`, `/api/logout` `5037`, `/api/utility` `5161`, `/api/poc` `5209`, sparepart `5278`/`5363`/`5421`, `/api/report/daily` `5603` |
| Listen | `PORT` env, default `3200`, `0.0.0.0` | `main.go:5646`–`5651` |
| Manifest / SW / PWA meta | **Tidak ada sama sekali.** Grep `manifest\|serviceWorker\|service-worker\|sw.js\|theme-color\|apple-touch\|mobile-web-app` = 0 match | — (grep negatif, 12 Des 2026) |
| Font | **Tidak ada `@font-face`, woff, atau Google Fonts.** Body memakai system stack | `main.go:702` `font-family:system-ui,-apple-system,Roboto,sans-serif` |
| Ikon saat ini | Favicon SVG data-URI inline (kotak `#0A2A8F`, ring emas `#E9B44C`, teks ESS) + route `/favicon.ico` SVG yang sama | `main.go:677`, `main.go:4908` |
| Head saat ini | charset, viewport (tanpa `viewport-fit=cover`), title `ESS — Plant Banjarmasin`, `ess-version 1.0.0`, description, favicon | `main.go:671`–`677` |
| Logo di UI | `.mark` kotak teks "ESS" (login, sidebar, topbar) — belum logo gambar | CSS `main.go:720`; markup login `1100`, sidebar `1120`, topbar `1127` |
| Reduced motion | Sudah ada aturan global mematikan transisi/animasi | `main.go:716` `@media (prefers-reduced-motion:reduce)` |
| Panggilan API dari JS | Satu helper `api(path,method,body)` → `fetch` + `Authorization: Bearer`; error jaringan dipetakan jujur: "Koneksi gagal. Periksa jaringan, lalu coba lagi." | `main.go:1554`–`1560`, pemetaan error `1551` |
| Deteksi online/offline | **Tidak ada** (`navigator.onLine`/`online`/`offline` = 0 match) | — (grep negatif) |
| Versi app | `1.0.0` konsisten (meta, footer, health, log) | `main.go:675`, `1115`, `4929`, `5650` |

Konsekuensi arsitektur:

1. Karena handler `/` mengembalikan 404 untuk semua path non-`/` (`main.go:4912`),
   route aset baru (`/manifest.webmanifest`, `/sw.js`, `/icons/…`, `/fonts/…`,
   `/splash/…`) **wajib didaftarkan sebagai pattern mux tersendiri**. Di `net/http`
   ServeMux, pattern yang lebih spesifik menang atas `/`, jadi urutan pendaftaran
   tidak masalah — tetapi tanpa pendaftaran, semuanya 404.
2. Shell HTML saat ini `Cache-Control: no-cache` (`main.go:4920`) — bagus untuk
   update, dan SW di §6 dirancang menghormatinya (navigasi network-first).
3. Data operasional (utility/POC/sparepart) semuanya lewat `/api/*` dengan token
   Bearer (`main.go:1555`). **API tidak boleh masuk cache SW** — data basi di plant
   lebih berbahaya daripada pesan offline yang jujur.

---

## 2. Pemetaan role/skill → aturan spesifik → keputusan

Role dibaca utuh: `~/workspace/custom-skills/agency-agents/engineering/engineering-frontend-developer.md`
(Frontend Developer) dan dicek silang `engineering-mobile-app-builder.md` (offline-first).
Tidak ada role khusus "PWA" di roster; Frontend Developer adalah pemilik PWA-nya
("Build Progressive Web Apps (PWAs) with offline capabilities", "Service worker
implementation for caching and offline support").

| Role/skill | Aturan spesifik (sumber) | Keputusan di spec ini | Bukti |
|---|---|---|---|
| Frontend Developer | "Performance-First: Core Web Vitals dari awal; caching, lazy loading, optimasi aset" (Critical Rules) | Font variable latin woff2 self-hosted total 135.612 byte (§4), `font-display:swap`, preload hanya 2 font kritis; shell+aset cache-first berversi, video splash tidak di-precache | §4, §6 |
| Frontend Developer | "Default requirement: accessibility compliance + mobile-first responsive" (Core Mission); WCAG 2.1 AA, ARIA, keyboard (Critical Rules) | Splash `role="status"` + `aria-label`, tap-to-skip juga bisa keyboard (Esc/Enter/Space), fokus tidak dicuri, `prefers-reduced-motion` mematikan animasi | §7 |
| Frontend Developer | "Inclusive design: motion preferences and contrast support" (Deliverable Template) | Splash hormati `prefers-reduced-motion` (langsung hilang, tanpa animasi); teks splash putih di `#00268C` (kontras tinggi) | §7 |
| Frontend Developer | "PWA with offline capabilities" + "graceful degradation" (Core Mission) | Offline fallback jujur: shell dari cache + pesan koneksi gagal yang sudah ada (`main.go:1551`), API tidak pernah disajikan dari cache seolah data segar | §6, §9 |
| Frontend Developer | "Caching Strategy: Service worker and CDN implementation" (Deliverable Template) | Strategi per jenis request ditulis eksplisit: navigasi network-first, aset statis cache-first berversi, `/api/` network-only | §6 |
| Frontend Developer | Target LCP < 2,5 dtk, CLS < 0,1 (Deliverable Template); load < 3 dtk di 3G (Success Metrics) | Splash maks 1,2 dtk dan tidak memblokir render di belakangnya; font swap agar teks tidak menunggu; slot video timeout anti-blokir 1,2 dtk | §7, §8 |
| Frontend Developer | "Zero console errors in production" (Success Metrics) | Registrasi SW dibungkus feature-check + `.catch` diam; splash JS defensif (semua elemen dicek null) | §6, §7 |
| Mobile App Builder | "Default requirement: offline functionality"; "offline-first architecture" (dicek silang) | Diterapkan sebagian secara sadar: shell offline-first, **data tidak** — ESS adalah sistem pencatatan operasional, data basi menyesatkan. Ini penyimpangan yang disengaja dan dicatat, bukan kelalaian | §6, §9 |
| Gerbang bukti skill (AGENTS.md owner) | Laporan wajib memetakan skill → aturan → keputusan → bukti yang bisa dicek | Tabel ini + bukti file:baris §1 + sha256 font §4 + checklist QA §10 | §1, §4, §10 |

---

## 3. Arsitektur aset & route Go (untuk integrator)

### 3.1 Penempatan file di repo

```
ess-go/
  main.go                  (integrator mengedit; worker ini tidak)
  assets/
    icons/icon-192.png
    icons/icon-512.png
    icons/icon-maskable-512.png
    icons/apple-touch-icon-180.png
    fonts/inter-latin-var.woff2            <- salin dari qa/logo-pwa/fonts/
    fonts/space-grotesk-latin-var.woff2    <- salin dari qa/logo-pwa/fonts/
    fonts/jetbrains-mono-latin-var.woff2   <- salin dari qa/logo-pwa/fonts/
    splash/splash.mp4                      (opsional, §8; boleh belum ada)
    splash/splash-poster.png               (opsional, §8)
```

Manifest dan service worker disarankan sebagai **const string di `main.go`**
(bukan file) agar bump versi cache (§6) terjadi dalam commit yang sama dengan
perubahan UI. Font/ikon/video biner lewat `//go:embed` (Go 1.23 mendukung penuh;
binary bertambah ±136 KB untuk font). Alternatif file di disk + `http.FileServer`
tidak disarankan: deployment saat ini satu binary, file lepas mudah tertinggal
saat deploy ke VPS 1.

### 3.2 Kode Go siap tempel

Tambahkan `"embed"` ke blok import (`main.go:3`–`24`), lalu tempel blok ini
mis. tepat sebelum `func main()` (`main.go:4900`) dan panggil
`registerPWA(mux)` di dalam `main()` setelah `registerBackend(mux)`
(`main.go:4903`).

```go
//go:embed assets/icons assets/fonts assets/splash
var pwaAssets embed.FS

// registerPWA melayani manifest, service worker, dan aset statis PWA.
// Pattern spesifik menang atas "/" di ServeMux, jadi handler "/" yang
// mengembalikan 404 untuk path lain tidak mengganggu route ini.
func registerPWA(mux *http.ServeMux) {
	serveText := func(path, contentType, cache string, body string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if !method(w, r, "GET") {
				return
			}
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Cache-Control", cache)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Write([]byte(body))
		})
	}
	// Manifest: cache pendek agar perubahan nama/ikon cepat menyebar.
	serveText("/manifest.webmanifest", "application/manifest+json; charset=utf-8",
		"public, max-age=3600", manifestJSON)
	// Service worker: TIDAK boleh di-cache HTTP, browser harus selalu
	// melihat versi terbaru untuk update. Header ini wajib.
	serveText("/sw.js", "text/javascript; charset=utf-8", "no-cache", serviceWorkerJS)

	serveAsset := func(urlPrefix, dir, cache string) {
		fileServer := http.FileServer(http.FS(pwaAssets))
		mux.Handle(urlPrefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Petakan /fonts/x.woff2 -> assets/fonts/x.woff2 di embed FS.
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/assets" + r.URL.Path
			w.Header().Set("Cache-Control", cache)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			fileServer.ServeHTTP(w, r2)
		}))
		_ = dir
	}
	// Font & ikon: nama file stabil, isi berubah hanya saat rebrand.
	// Cache 30 hari + SW cache-first berversi (§6) menangani invalidasi.
	serveAsset("/fonts/", "assets/fonts", "public, max-age=2592000")
	serveAsset("/icons/", "assets/icons", "public, max-age=2592000")
	// Video/poster splash: cache 7 hari, tidak di-precache SW.
	serveAsset("/splash/", "assets/splash", "public, max-age=604800")
}
```

Catatan integrator:

- `method(w, r, "GET")` adalah helper yang sudah ada (dipakai handler `/`,
  `main.go:4916`). Bila tanda tangannya berbeda, sesuaikan.
- `http.FileServer` di atas `embed.FS` otomatis menangani `Content-Type`
  (`.woff2` → `font/woff2`, `.png`, `.mp4` + range request untuk video).
  Bila Go di VPS 1 lebih tua dan `.woff2` jadi `application/octet-stream`,
  font tetap jalan di browser modern, tetapi lebih baik daftarkan
  `mime.AddExtensionType(".woff2", "font/woff2")` sekali di `main()`.
- Direktori `assets/splash` harus ada saat build (embed gagal bila kosong/
  tidak ada). Bila video belum siap, taruh `splash-poster.png` saja, atau
  hapus `assets/splash` dari directive embed sampai videonya ada.
- Jangan longgarkan header keamanan handler `/` (`main.go:4919`–`4922`);
  aset PWA tidak membutuhkannya dilonggarkan.

### 3.3 Tabel route & header (kontrak)

| Path | Isi | Content-Type | Cache-Control |
|---|---|---|---|
| `/` | `htmlPage` (tetap) | `text/html; charset=utf-8` | `no-cache` (tetap) |
| `/manifest.webmanifest` | §5 | `application/manifest+json` | `public, max-age=3600` |
| `/sw.js` | §6 | `text/javascript; charset=utf-8` | `no-cache` |
| `/fonts/*.woff2` | §4 | `font/woff2` | `public, max-age=2592000` |
| `/icons/*.png` | ikon logo worker | `image/png` | `public, max-age=2592000` |
| `/splash/*` | video/poster §8 | `video/mp4` / `image/png` | `public, max-age=604800` |
| `/api/*` | API (tetap) | JSON | tidak diubah; SW tidak meng-cache |

Syarat installable Chrome/Android: HTTPS (sudah, Traefik redirect per changelog
v1.0.0), manifest valid + ikon 192 & 512, SW dengan fetch handler, `start_url`
bisa dibuka. iOS Safari tidak memakai manifest untuk ikon: wajib
`apple-touch-icon` 180×180 + meta `apple-mobile-web-app-*` (§5).

---

## 4. Font self-hosted (sudah disiapkan & terverifikasi)

Sumber resmi: Google Fonts (CSS API `fonts.googleapis.com/css2`, file dari
`fonts.gstatic.com`), subset **latin**, **variable font** satu file per keluarga.
Lisensi OFL dari repo resmi `github.com/google/fonts` ikut disimpan.

Lokasi: `~/workspace/goals/engineering-smart-system-build/ess-go/qa/logo-pwa/fonts/`

| File | Keluarga / sumbu | Ukuran | Magic | sha256 |
|---|---|---|---|---|
| `inter-latin-var.woff2` | Inter, wght 100–900 (+opsz) | 72.920 B | `wOF2` ✓ | `2c295d99e26dcf357d4d01bcf270fd6924b600c9a13dd8c363ef114f4c6976fa` |
| `space-grotesk-latin-var.woff2` | Space Grotesk, wght 300–700 | 22.288 B | `wOF2` ✓ | `0640890476fc1198ab4de571fb658de443c4d85b66466ec09534a8737ab1ce9d` |
| `jetbrains-mono-latin-var.woff2` | JetBrains Mono, wght 100–800 | 40.404 B | `wOF2` ✓ | `18be452724bfdc236c074ca94a249a7f41a86752c7d04ab258ce9ed5651f6a7e` |
| `OFL-Inter.txt` / `OFL-JetBrainsMono.txt` / `OFL-SpaceGrotesk.txt` | Lisensi OFL 1.1 | ±4,4 KB | — | — |

Total font: **135.612 byte (±132 KiB)** untuk tiga keluarga variable penuh —
lebih ringan dari satu file TTF statis. Verifikasi: `file` melaporkan ketiganya
"Web Open Font Format (Version 2), TrueType". Unduhan **berhasil**, jadi rencana
fallback di bawah hanya untuk kegagalan runtime (file hilang/404), bukan karena
unduhan gagal.

Peran tipografi yang disarankan (keputusan desain, integrator boleh menyesuaikan
token, bukan file-nya):

- **Space Grotesk** — display/heading/angka hero (karakter teknis, cocok logo ESS).
- **Inter** — body/UI (menggantikan system stack `main.go:702`).
- **JetBrains Mono** — angka meter, kode material, NIK, tabel numerik
  (tabular, tidak bergeser saat count-up).

### 4.1 `@font-face` siap tempel (awal `<style>`, sebelum `:root` di `main.go:683`)

```css
@font-face{font-family:'Inter';font-style:normal;font-weight:100 900;font-display:swap;src:url('/fonts/inter-latin-var.woff2') format('woff2');unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
@font-face{font-family:'Space Grotesk';font-style:normal;font-weight:300 700;font-display:swap;src:url('/fonts/space-grotesk-latin-var.woff2') format('woff2');unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
@font-face{font-family:'JetBrains Mono';font-style:normal;font-weight:100 800;font-display:swap;src:url('/fonts/jetbrains-mono-latin-var.woff2') format('woff2');unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
:root{
  --font-body:'Inter',system-ui,-apple-system,'Segoe UI',Roboto,sans-serif;
  --font-display:'Space Grotesk','Inter',system-ui,sans-serif;
  --font-mono:'JetBrains Mono',ui-monospace,'SF Mono',Consolas,monospace;
}
body{font-family:var(--font-body)}
h1,h2,.head h1,.login-brand strong,.brand b{font-family:var(--font-display)}
.num,input[type=number],.mono{font-family:var(--font-mono);font-variant-numeric:tabular-nums}
```

Integrator: baris `body{…font-family:system-ui…}` lama di `main.go:702` cukup
diganti `font-family:var(--font-body)` agar tidak ada dua deklarasi bersaing.

### 4.2 Preload (di `<head>`, setelah meta viewport)

Hanya dua font yang tampil di layar pertama (login/splash). JetBrains Mono
tidak di-preload — dimuat saat pertama dipakai, hemat bandwidth 3G.

```html
<link rel="preload" href="/fonts/inter-latin-var.woff2" as="font" type="font/woff2" crossorigin>
<link rel="preload" href="/fonts/space-grotesk-latin-var.woff2" as="font" type="font/woff2" crossorigin>
```

### 4.3 Fallback bila font gagal dimuat (rencana cadangan)

`font-display:swap` + stack di §4.1 sudah merupakan fallback-nya: teks langsung
tampil dengan system-ui (persis tampilan sekarang, `main.go:702`), lalu bertukar
saat woff2 tiba; bila 404/gagal total, UI tetap utuh dengan system stack tanpa
error yang terlihat user. Tidak ada fallback ke Google Fonts CDN — ESS harus
tetap jalan di jaringan plant dan tidak bergantung pihak ketiga. QA wajib
memastikan tidak ada FOUT yang menggeser layout secara kasar (CLS) di 390px.


---

## 5. Manifest + tag `<head>`

### 5.1 `manifest.webmanifest` (const Go `manifestJSON`)

```go
const manifestJSON = `{
  "name": "ESS — Engineering Smart System",
  "short_name": "ESS",
  "description": "ESS Plant Banjarmasin: angka meter utility, POC, dan Good Issue sparepart harian.",
  "lang": "id",
  "id": "/",
  "start_url": "/",
  "scope": "/",
  "display": "standalone",
  "orientation": "portrait",
  "theme_color": "#00268C",
  "background_color": "#00268C",
  "categories": ["productivity", "utilities"],
  "icons": [
    { "src": "/icons/icon-192.png", "sizes": "192x192", "type": "image/png", "purpose": "any" },
    { "src": "/icons/icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any" },
    { "src": "/icons/icon-maskable-512.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable" }
  ]
}`
```

Keputusan & alasan:

- `name`/`short_name` sesuai brief. `description` disamakan dengan meta
  description live (`main.go:676`) agar konsisten.
- `theme_color` = `background_color` = `#00268C` (brief): status bar Android dan
  splash bawaan OS menyatu dengan splash in-app §7, tanpa kedip dua warna.
  Konsekuensi: splash OS berlatar biru gelap — ikon/logo di tengahnya harus
  versi terang/putih (sampaikan ke worker logo).
- `display: standalone` (brief) — tanpa chrome browser, terasa aplikasi.
  Jangan `fullscreen`: status bar (jam/baterai/sinyal) tetap dibutuhkan operator.
- `orientation: portrait` — UI mobile-first satu kolom (`main` max-width 560px,
  `main.go:737`); mengunci portrait mencegah layout tablet/landscape yang belum
  diuji. Hapus baris ini bila owner ingin landscape di tablet plant.
- `id: "/"` + `start_url: "/"` + `scope: "/"` — identitas stabil; semua route
  aset berada dalam scope SW.
- Ikon maskable **terpisah** dari ikon `any`: maskable wajib punya safe zone
  (logo di dalam lingkaran tengah ±80% diameter, latar penuh sampai tepi).
  Memakai file yang sama untuk keduanya membuat logo terpotong di launcher
  berbentuk lingkaran/squircle.
- Tidak ada `screenshots`/`shortcuts`: belum ada aset nyata; mengarangnya
  melanggar kejujuran aset. Tambahkan nanti bila screenshot 390px resmi dipilih.

### 5.2 Tag `<head>` siap tempel (mengganti/menambah `main.go:671`–`677`)

```html
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>ESS — Engineering Smart System</title>
<meta name="ess-version" content="1.0.0">
<meta name="description" content="ESS Plant Banjarmasin: angka meter utility, POC, dan Good Issue sparepart harian.">
<meta name="theme-color" content="#00268C">
<link rel="manifest" href="/manifest.webmanifest">
<link rel="icon" href="/icons/icon-192.png" sizes="192x192" type="image/png">
<link rel="apple-touch-icon" href="/icons/apple-touch-icon-180.png" sizes="180x180">
<meta name="mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">
<meta name="apple-mobile-web-app-title" content="ESS">
<link rel="preload" href="/fonts/inter-latin-var.woff2" as="font" type="font/woff2" crossorigin>
<link rel="preload" href="/fonts/space-grotesk-latin-var.woff2" as="font" type="font/woff2" crossorigin>
```

Catatan:

- Favicon data-URI lama (`main.go:677`) diganti ikon PNG nyata agar tab browser,
  ikon install, dan splash memakai logo yang sama. Route `/favicon.ico`
  (`main.go:4905`) boleh tetap sebagai cadangan browser lama; perbarui SVG-nya
  ke logo final bila logo berubah.
- `viewport-fit=cover` baru: UI memakai `100dvh` (`main.go:717`); dengan cover,
  splash §7 bisa memenuhi layar termasuk area notch. Integrator wajib cek
  bottom-nav tidak tertutup home indicator — tambahkan
  `padding-bottom:env(safe-area-inset-bottom)` pada bottom-nav bila belum ada.
- `black-translucent` membuat status bar iOS transparan di atas latar splash
  `#00268C`. Bila splash tidak dipakai di iOS, pertimbangkan `default`.
- Judul tab diubah dari "ESS — Plant Banjarmasin" menjadi nama produk penuh;
  bila owner ingin mempertahankan judul lama, itu keputusan copy, bukan teknis.

---

## 6. Service worker + registrasi

### 6.1 Strategi per jenis request (inti keputusan)

| Request | Strategi | Alasan |
|---|---|---|
| `/api/*` (semua method) | **Network-only, tidak pernah di-cache** | Data utility/POC/stok harus segar; respons ber-token Bearer tidak boleh tersimpan di cache bersama. Offline → fetch gagal → pesan jujur yang sudah ada (`main.go:1551`) |
| Navigasi (`mode: navigate`, `/`) | **Network-first**, fallback shell cache | Shell `no-cache` dari server (`main.go:4920`) selalu versi terbaru saat online; offline tetap bisa membuka aplikasi (login tampil, API gagal dengan pesan jujur) |
| Aset statis (`/fonts/`, `/icons/`, `/manifest.webmanifest`) | **Cache-first berversi** + isi cache saat install | Aset jarang berubah; buka aplikasi instan; versi cache di-bump tiap rilis UI |
| `/splash/*` (video/poster) | Cache-first saat pertama diminta (runtime), **tidak di-precache** | Video besar tidak boleh memperlambat install SW / membebani kuota |
| Method non-GET | Lewat langsung ke network | POST login/input tidak boleh diintersepsi |
| Origin lain | Lewat langsung | Tidak ada dependensi CDN; jangan cache pihak ketiga |

Versi cache: `ess-shell-v1.0.0` mengikuti `ess-version` (`main.go:675`).
**Aturan rilis: setiap deploy yang mengubah `htmlPage`/aset wajib menaikkan
string versi ini** (dan `ess-version`). Cache lama dihapus di `activate`.

### 6.2 Kode `sw.js` siap tempel (const Go `serviceWorkerJS`)

```go
const serviceWorkerJS = `// ESS service worker — shell offline, data TIDAK pernah dari cache.
// Naikkan CACHE_VERSION setiap rilis yang mengubah UI/aset.
var CACHE_VERSION = 'ess-shell-v1.0.0';
var PRECACHE = [
  '/',
  '/manifest.webmanifest',
  '/icons/icon-192.png',
  '/icons/icon-512.png',
  '/icons/icon-maskable-512.png',
  '/fonts/inter-latin-var.woff2',
  '/fonts/space-grotesk-latin-var.woff2',
  '/fonts/jetbrains-mono-latin-var.woff2'
];

self.addEventListener('install', function (event) {
  event.waitUntil(
    caches.open(CACHE_VERSION).then(function (cache) {
      // addAll gagal total bila satu aset 404; pakai allSettled agar
      // satu ikon yang belum siap tidak menggagalkan seluruh SW.
      return Promise.allSettled(PRECACHE.map(function (url) {
        return cache.add(url);
      }));
    }).then(function () { return self.skipWaiting(); })
  );
});

self.addEventListener('activate', function (event) {
  event.waitUntil(
    caches.keys().then(function (keys) {
      return Promise.all(keys.map(function (key) {
        if (key !== CACHE_VERSION) return caches.delete(key);
        return null;
      }));
    }).then(function () { return self.clients.claim(); })
  );
});

self.addEventListener('fetch', function (event) {
  var req = event.request;
  var url = new URL(req.url);

  // Non-GET dan origin lain: jangan intersepsi.
  if (req.method !== 'GET' || url.origin !== self.location.origin) return;

  // API: network-only. Data operasional tidak boleh basi, respons
  // ber-token tidak boleh masuk cache. Offline = error jujur di UI.
  if (url.pathname.indexOf('/api/') === 0) return;

  // Navigasi: network-first agar shell selalu versi server terbaru,
  // fallback ke shell cache saat offline.
  if (req.mode === 'navigate') {
    event.respondWith(
      fetch(req).then(function (res) {
        var copy = res.clone();
        caches.open(CACHE_VERSION).then(function (cache) {
          cache.put('/', copy);
        });
        return res;
      }).catch(function () {
        return caches.match('/', { ignoreSearch: true }).then(function (cached) {
          if (cached) return cached;
          return new Response(
            '<!doctype html><html lang="id"><meta charset="utf-8">' +
            '<meta name="viewport" content="width=device-width,initial-scale=1">' +
            '<title>ESS — Offline</title>' +
            '<body style="font-family:system-ui,sans-serif;background:#00268C;color:#fff;' +
            'display:grid;place-items:center;min-height:100dvh;margin:0;text-align:center;padding:24px">' +
            '<div><h1 style="font-size:20px;margin:0 0 8px">ESS sedang offline</h1>' +
            '<p style="margin:0;opacity:.85">Periksa koneksi jaringan, lalu buka lagi ESS. ' +
            'Data terakhir tidak ditampilkan agar tidak menyesatkan.</p></div></body></html>',
            { status: 503, headers: { 'Content-Type': 'text/html; charset=utf-8' } }
          );
        });
      })
    );
    return;
  }

  // Aset statis + splash: cache-first, isi runtime cache saat miss.
  event.respondWith(
    caches.match(req, { ignoreSearch: true }).then(function (cached) {
      if (cached) return cached;
      return fetch(req).then(function (res) {
        if (res && res.ok) {
          var copy = res.clone();
          caches.open(CACHE_VERSION).then(function (cache) {
            cache.put(req, copy);
          });
        }
        return res;
      });
    })
  );
});

// Halaman boleh meminta aktivasi segera setelah update terdeteksi.
self.addEventListener('message', function (event) {
  if (event.data && event.data.type === 'SKIP_WAITING') self.skipWaiting();
});`
```

Keputusan yang perlu diketahui integrator:

- `skipWaiting` + `clients.claim`: versi baru langsung aktif tanpa menunggu
  semua tab ditutup — penting untuk perbaikan cepat di plant. Konsekuensi:
  halaman yang sedang terbuka tetap menjalankan JS lama sampai reload;
  registrasi §6.3 menampilkan pemberitahuan update, bukan reload paksa
  (reload paksa di tengah input utility = data hilang).
- Precache `/` menyimpan shell **tanpa data** (shell yang sama untuk semua
  user; data datang dari API ber-token). Aman dibagikan antar-user di perangkat
  bersama. Token tidak pernah masuk cache karena `/api/*` network-only dan
  shell tidak mengandung token.
- `Promise.allSettled` pada precache: disengaja agar ikon yang belum final
  tidak memblokir SW. Konsekuensinya QA wajib memverifikasi manual bahwa semua
  precache benar-benar 200 (§10) — kegagalan tidak lagi bersuara.
- Range request video splash: `caches.match` untuk request `Range` bisa
  bermasalah di sebagian browser. Video splash pendek dan autoplay dari awal;
  bila QA menemukan video gagal diputar saat offline, kecualikan `/splash/`
  dari handler cache-first (network-only) — splash animasi §7 tetap jadi
  fallback-nya.

### 6.3 Registrasi di halaman (tempel di akhir `<script>`, sebelum `</script>` `main.go:3020`)

```js
// --- PWA: registrasi service worker + pemberitahuan update ---
(function () {
  if (!('serviceWorker' in navigator)) return;
  window.addEventListener('load', function () {
    navigator.serviceWorker.register('/sw.js', { scope: '/' }).then(function (reg) {
      reg.addEventListener('updatefound', function () {
        var worker = reg.installing;
        if (!worker) return;
        worker.addEventListener('statechange', function () {
          // Update siap dan halaman ini sudah dikendalikan SW lama:
          // beri tahu user, jangan reload paksa (input bisa hilang).
          if (worker.state === 'installed' && navigator.serviceWorker.controller) {
            if (typeof showMsg === 'function') {
              showMsg('loginMsg', 'Versi baru ESS tersedia. Muat ulang halaman untuk memakai versi terbaru.', 'warn');
            }
          }
        });
      });
    }).catch(function () {
      // SW gagal (mis. HTTP non-secure di jaringan lokal): aplikasi
      // tetap jalan penuh tanpa PWA. Diam, tanpa console error ke user.
    });
  });
})();
```

Catatan: `showMsg` adalah fungsi pesan yang sudah ada (dipakai
`sessionExpired`, `main.go:1561`); integrator sesuaikan target pesannya bila
user sudah login (mis. toast global bila ada). Registrasi ditunda ke `load`
agar tidak bersaing bandwidth dengan render pertama/login.

### 6.4 Prompt install (opsional, jangan mengganggu operator)

Chrome menampilkan prompt install sendiri bila kriteria terpenuhi. Bila owner
ingin tombol "Pasang aplikasi" di menu More, tangkap `beforeinstallprompt`,
simpan event-nya, tampilkan tombol hanya bila event itu ada, dan panggil
`prompt()` saat diklik. **Jangan** tampilkan banner install otomatis di
Beranda — operator membuka ESS untuk input angka, bukan untuk ditawari install.
iOS tidak punya event ini; petunjuknya manual "Bagikan → Tambah ke Layar Utama".


---

## 7. Splash animasi logo (CSS/JS, maks 1,2 detik)

### 7.1 Aturan perilaku (kontrak)

1. Muncul **hanya saat aplikasi dibuka** (navigasi pertama dokumen), bukan saat
   pindah menu, bukan setelah login/logout, bukan saat kembali dari background
   tanpa reload. Implementasi: elemen splash dirender server di HTML awal dan
   dihapus JS sekali jalan; SPA tidak pernah membuatnya lagi.
2. Durasi total **maks 1,2 detik** lalu hilang sendiri, apa pun yang terjadi
   (timer keras di JS, bukan hanya akhir animasi CSS).
3. **Tap/klik/Enter/Space/Esc = skip** seketika.
4. `prefers-reduced-motion: reduce` → **tanpa animasi**, splash langsung
   dihilangkan (aturan global yang sudah ada di `main.go:716` juga mematikan
   transisinya; JS mengecek media query dan tidak menampilkan sama sekali).
5. Tidak memblokir aplikasi: login/shell dirender di belakang splash sejak awal;
   splash hanya overlay. Bila JS utama lambat, splash tetap hilang oleh
   timer-nya sendiri (script splash terpisah, kecil, di awal body).
6. Latar `#00268C` = `background_color` manifest (§5) agar splash OS → splash
   in-app → login tidak berkedip ganti warna. Teks/logo putih.
7. Aksesibel: `role="status"`, `aria-label="ESS — Engineering Smart System"`,
   tidak mencuri fokus, tidak menjebak keyboard.

### 7.2 HTML (tempel tepat setelah `<body>` `main.go:1097`, sebelum login-screen)

Slot logo: ganti isi `.splash-logo` dengan SVG logo final dari worker logo
(inline SVG lebih baik daripada `<img>`: tampil seketika tanpa request).
Fallback di bawah memakai mark teks ESS yang sama dengan UI sekarang
(`.mark`, `main.go:720`) agar spec ini bisa diuji sebelum logo final ada.

```html
<div id="splash" role="status" aria-label="ESS — Engineering Smart System">
  <div class="splash-inner">
    <div class="splash-logo" aria-hidden="true"><!-- SLOT LOGO: inline SVG final di sini --><span class="splash-mark">ESS</span></div>
    <div class="splash-name">Engineering Smart System</div>
    <div class="splash-sub">Plant Banjarmasin</div>
  </div>
</div>
```

### 7.3 CSS (tempel di akhir `<style>`, sebelum `</style>` `main.go:1095`)

```css
/* Splash pembuka: maks 1,2 dtk, tap-to-skip, hormati reduced-motion. */
#splash{position:fixed;inset:0;z-index:999;background:#00268C;color:#fff;display:grid;place-items:center;padding:24px;cursor:pointer}
#splash.splash-hide{opacity:0;pointer-events:none;transition:opacity 180ms ease-out}
.splash-inner{text-align:center;animation:splash-in 520ms cubic-bezier(.2,.8,.25,1) both}
.splash-logo{display:grid;place-items:center;margin-bottom:16px}
.splash-logo svg,.splash-logo img{width:96px;height:96px}
.splash-mark{width:96px;height:96px;border-radius:24px;display:grid;place-items:center;font-family:var(--font-display);font-weight:700;font-size:28px;letter-spacing:.04em;color:#fff;border:2px solid #E9B44C;background:rgba(255,255,255,.06)}
.splash-name{font-family:var(--font-display);font-weight:600;font-size:20px;letter-spacing:.01em}
.splash-sub{font-size:13px;opacity:.78;margin-top:4px}
@keyframes splash-in{from{opacity:0;transform:translateY(10px) scale(.97)}to{opacity:1;transform:none}}
@media (prefers-reduced-motion:reduce){.splash-inner{animation:none}#splash.splash-hide{transition:none}}
@media print{#splash{display:none!important}}
```

Catatan: ring emas `#E9B44C` pada `.splash-mark` meneruskan identitas favicon/
mark sekarang (`main.go:677`, `720`). Bila logo final sudah berwarna penuh,
hapus `.splash-mark` dan pakai SVG-nya apa adanya. Animasi hanya
`opacity`+`transform` (murah, tanpa layout thrash, CLS nol karena overlay fixed).

### 7.4 JS (tempel tepat setelah HTML splash §7.2, script kecil tersendiri)

Ditaruh sebelum script utama (`main.go:1506`) agar timer anti-blokir berjalan
walau script utama gagal/lambat. Tanpa backtick (raw string Go).

```html
<script>
(function () {
  var el = document.getElementById('splash');
  if (!el) return;
  var done = false;
  function hide() {
    if (done) return;
    done = true;
    el.classList.add('splash-hide');
    setTimeout(function () { if (el.parentNode) el.parentNode.removeChild(el); }, 200);
    document.removeEventListener('keydown', onKey, true);
  }
  function onKey(e) {
    if (e.key === 'Escape' || e.key === 'Enter' || e.key === ' ') hide();
  }
  // Reduced motion: jangan tampilkan animasi sama sekali.
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    if (el.parentNode) el.parentNode.removeChild(el);
    return;
  }
  el.addEventListener('pointerdown', hide);
  document.addEventListener('keydown', onKey, true);
  // Timer keras: splash hilang maks 1,2 detik, apa pun yang terjadi.
  setTimeout(hide, 1200);
})();
</script>
```

Kenapa bukan `sessionStorage` "sudah pernah splash": brief meminta splash
**hanya saat buka aplikasi** — membuka aplikasi memang navigasi dokumen baru,
jadi render server sekali + hapus permanen sudah tepat. Menyembunyikannya pada
reload manual justru membuat perilaku tidak konsisten saat QA. Bila owner
kemudian ingin splash hanya pada cold-start dari ikon (bukan refresh browser),
gerbangnya: tampilkan hanya bila
`window.matchMedia('(display-mode: standalone)').matches` atau
`navigator.standalone === true` (iOS), selain itu hapus elemen seketika —
satu `if` tambahan di awal script di atas.

---

## 8. Slot video splash (opsional, menggantikan animasi §7 bila file ada)

Aturan: video **tidak pernah boleh memblokir** masuk aplikasi. Poster logo
tampil seketika, video jalan di atasnya bila berhasil, dan timer keras 1,2
detik + tap-to-skip dari §7 tetap berlaku persis sama. Bila video gagal/404/
autoplay ditolak, yang terlihat adalah animasi logo §7 — bukan layar kosong.

### 8.1 HTML (ganti isi `#splash` §7.2 dengan ini bila video dipakai)

```html
<div id="splash" role="status" aria-label="ESS — Engineering Smart System">
  <video id="splashVideo" muted autoplay playsinline preload="auto"
         poster="/splash/splash-poster.png" aria-hidden="true" tabindex="-1">
    <source src="/splash/splash.mp4" type="video/mp4">
  </video>
  <div class="splash-inner">
    <div class="splash-logo" aria-hidden="true"><!-- SLOT LOGO: inline SVG final di sini --><span class="splash-mark">ESS</span></div>
    <div class="splash-name">Engineering Smart System</div>
    <div class="splash-sub">Plant Banjarmasin</div>
  </div>
</div>
```

Syarat atribut (semua wajib): `muted` + `playsinline` agar autoplay diizinkan
iOS/Android; tanpa `controls`; `poster` = logo di latar `#00268C` agar frame
pertama menyatu dengan splash OS; `tabindex="-1"` + `aria-hidden` agar video
dekoratif tidak masuk urutan fokus/reader.

### 8.2 CSS tambahan

```css
#splashVideo{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;opacity:0;transition:opacity 160ms ease-out}
#splashVideo.splash-video-on{opacity:1}
#splash .splash-inner{position:relative;z-index:1}
```

Video mulai transparan; JS menampilkannya hanya setelah frame pertama benar-
benar jalan (`playing`). Di bawahnya animasi logo §7 tetap terlihat, jadi
kegagalan video tidak terlihat user sama sekali.

### 8.3 JS tambahan (di dalam IIFE §7.4, sebelum `setTimeout(hide, 1200)`)

```js
  var video = document.getElementById('splashVideo');
  if (video) {
    video.addEventListener('playing', function () {
      video.classList.add('splash-video-on');
    });
    video.addEventListener('error', function () {
      if (video.parentNode) video.parentNode.removeChild(video);
    }, true);
    var playPromise = video.play();
    if (playPromise && playPromise.catch) {
      playPromise.catch(function () {
        // Autoplay ditolak browser: buang video, animasi logo tetap jalan.
        if (video.parentNode) video.parentNode.removeChild(video);
      });
    }
  }
```

Dan di dalam `hide()` tambahkan penghentian video agar tidak terus memutar
di belakang overlay yang sudah hilang:

```js
    var v = document.getElementById('splashVideo');
    if (v) { try { v.pause(); } catch (e) {} }
```

Timeout anti-blokir adalah `setTimeout(hide, 1200)` yang sama dari §7.4 —
video yang buffering, poster yang lambat, atau file 404 semuanya kalah oleh
timer itu. Durasi file video yang disarankan ≤1,2 detik, resolusi maks
720×1280, target < 500 KB; lebih dari itu hanya akan terpotong timer.
Reduced-motion: cabang §7.4 menghapus seluruh splash termasuk video sebelum
video sempat diputar — perilaku yang benar.

---

## 9. Perilaku offline yang jujur (ringkasan untuk owner/QA)

- Online: selalu shell + data terbaru dari server (network-first, API network-only).
- Offline setelah pernah membuka ESS: aplikasi terbuka dari cache, layar login/
  shell tampil, tetapi data **tidak** ditampilkan dari cache. Setiap aksi yang
  butuh server gagal dengan pesan yang sudah ada: "Koneksi gagal. Periksa
  jaringan, lalu coba lagi." (`main.go:1551`).
- Offline dan belum pernah membuka ESS: halaman offline bawaan SW (§6.2)
  menjelaskan keadaan dan secara eksplisit menyatakan data terakhir tidak
  ditampilkan agar tidak menyesatkan.
- Yang **tidak** dijanjikan spec ini: input offline/antrean sinkronisasi.
  Itu fitur backend tersendiri (idempotensi, konflik, audit) dan tidak boleh
  disimulasikan diam-diam oleh service worker.
- Saran lanjutan kecil (di luar spec ini): indikator status koneksi memakai
  event `online`/`offline` + `navigator.onLine` (saat ini belum ada, §1),
  agar operator tahu sebelum menekan Simpan.

---

## 10. Checklist integrasi & QA (integrator + Reality Checker)

Integrasi, berurutan:

- [ ] Salin 3 woff2 dari `qa/logo-pwa/fonts/` ke `assets/fonts/`; simpan OFL di repo.
- [ ] Terima ikon final worker logo ke `assets/icons/` (192, 512, maskable-512,
      apple-touch-180); verifikasi maskable safe-zone di maskable.app / DevTools.
- [ ] Putuskan diskrepansi `#00268C` vs `#0A2A8F` (kepala spec) — satu warna di
      manifest, theme-color, splash, dan token `--primary`.
- [ ] Tempel: import `embed`, `registerPWA` + panggilannya (§3.2), const
      `manifestJSON` (§5.1), const `serviceWorkerJS` (§6.2), tag head (§5.2),
      `@font-face` + token font (§4.1), HTML/CSS/JS splash (§7), registrasi SW (§6.3).
- [ ] Naikkan `ess-version` + `CACHE_VERSION` bersamaan; catat di `changelog.txt`.
- [ ] `go vet` + build; pastikan tidak ada backtick liar di kode tempelan
      (build gagal = tanda pertama).

QA nyata (bukan hanya "health OK"), mobile 390px + desktop:

- [ ] `curl -I` ke `/manifest.webmanifest`, `/sw.js`, `/fonts/*.woff2`,
      `/icons/*.png`: 200 + Content-Type + Cache-Control sesuai tabel §3.3.
- [ ] Chrome DevTools → Application: manifest terdeteksi tanpa error, ikon
      192/512/maskable tampil, SW `activated`, precache terisi penuh
      (ingat `allSettled` §6.2 — cek satu per satu, jangan percaya diamnya).
- [ ] Lighthouse PWA/installable lolos; Performance & Accessibility ≥ 90
      (target role Frontend Developer, §2).
- [ ] Install dari Chrome Android (Add to Home screen): ikon benar, splash OS
      biru `#00268C`, membuka standalone tanpa chrome browser.
- [ ] iOS Safari: Add to Home Screen memakai apple-touch-icon 180, judul "ESS",
      status bar tidak menabrak konten, bottom-nav di atas home indicator.
- [ ] Splash: hilang ≤1,2 dtk; tap skip; Esc/Enter/Space skip; emulasi
      `prefers-reduced-motion` = tanpa animasi; pindah menu/login/logout tidak
      memunculkan splash lagi; screenshot 390px saat splash + sesudahnya.
- [ ] Font: Inter/Space Grotesk/JetBrains Mono benar-benar terpakai (DevTools
      Rendered Fonts), tidak ada request ke `fonts.googleapis.com/gstatic.com`,
      angka meter tabular tidak bergeser, FOUT tidak menggeser layout kasar.
- [ ] Offline (DevTools → Network → Offline, lalu reload): shell terbuka,
      data tidak tampil basi, pesan koneksi gagal jujur; kembali online →
      data segar tanpa perlu clear cache.
- [ ] Update: deploy versi uji dengan `CACHE_VERSION` baru → user lama melihat
      pemberitahuan update, reload mengambil shell baru, cache lama terhapus,
      input yang sedang diketik tidak hilang karena reload paksa (tidak ada).
- [ ] Video splash (bila dipakai): autoplay muted jalan di Android + iOS,
      poster menyatu, file dihapus/404 → animasi logo tetap tampil, timer
      1,2 dtk tetap memotong, tap tetap skip.
- [ ] Regresi: login, input utility, POC, Good Issue, laporan/cetak
      (`@media print` menyembunyikan splash) tetap normal; nol console error.

---

## 11. Yang belum ada / risiko terbuka

1. **Ikon final belum di tangan worker ini** — path kontrak sudah ditetapkan
   (§5), tetapi installability baru terbukti setelah ikon nyata terpasang & diuji.
2. **Logo final untuk slot splash** — spec memakai mark teks ESS sebagai
   fallback teruji; ganti dengan inline SVG final tanpa mengubah CSS/JS §7.
3. **Video splash belum ada** — slot siap (§8); tanpa file pun splash animasi
   §7 adalah pengalaman lengkap, bukan placeholder rusak.
4. **Diskrepansi warna** `#00268C` (brief) vs `#0A2A8F` (live) — keputusan
   owner/integrator sebelum rilis (kepala spec).
5. SW hanya jalan di secure context: HTTPS live memenuhi syarat; akses lewat
   IP/port HTTP lokal di plant tidak akan punya PWA (aplikasi tetap jalan,
   registrasi gagal diam §6.3). Sampaikan ini agar tidak dikira bug.
