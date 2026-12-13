# ESS — Spec Desain Logo, PWA & Tipografi

Tanggal: 12 Des 2026 · UI/Design worker · Aset turunan: `qa/logo-pwa/icons/` ·
Generator reproduksibel: `qa/logo-pwa/make_icons.py` (crop rapat dari aset owner,
tidak menggambar ulang logo). Integrator yang memasang ke `main.go`/manifest.

## 1. Aset owner (sumber kebenaran, jangan diganti/digambar ulang)

| File owner | Ukuran | Isi | Dipakai untuk |
|---|---|---|---|
| `210499_14_50po.jpg` | 1024×1024 | Ikon gear-E putih/emas/merah di kotak biru | Semua ikon PWA/favicon |
| `210500_13_i0ya.jpg` | 1024×1024 | Logo horizontal + "ENGINEERING / SMART SYSTEM" | Header |
| `210497_12_tafa.jpg` | 2048×2048 | Logo biru/emas/merah di putih + tagline | Login (resolusi tertinggi) |
| `210498_11_ev3h.jpg` | 1024×1024 | Logo putih/emas/merah di biru + tagline | Sidebar/splash gelap |
| `210501_10_ikf3.jpg` | 1024×1024 | Logo biru mono di putih + tagline | Cadangan cetak/mono, tidak diturunkan |

Warna ter-sample dari file owner: biru `#00268B` (≈ token `#00268C`), emas logo
`#F5B52F`, merah logo `#DF2935`. Logo **tidak di-recolor**; emas UI memakai token
`#E9B44C` yang lebih redup agar tidak berteriak di permukaan besar — beda peran,
bukan beda brand.

## 2. File turunan (`qa/logo-pwa/icons/`)

| File | Dimensi | Mode | Sumber & proses |
|---|---|---|---|
| `icon-512.png` | 512×512 | RGB, biru penuh | Crop rapat kotak biru 210499 (bbox 263,263–761,761), sudut putih flood-fill → biru, bidang biru diratakan (fringe JPEG dihapus) |
| `icon-192.png` | 192×192 | RGB | Turunan ikon yang sama |
| `icon-maskable-512.png` | 512×512 | RGB, biru penuh | Ikon utuh 80% kanvas (409px, padding 51px/sisi = total ~20%); mark 0,66×0,65 → diagonal hasil 0,74 < lingkaran zona aman maskable 0,80 |
| `apple-touch-icon.png` | 180×180 | RGB (tanpa alpha, syarat iOS) | Idem |
| `favicon-32.png` / `favicon-16.png` | 32×32 / 16×16 | RGB | Gear-E tetap terbaca di 16px (mark besar, kontras tinggi) |
| `logo-horizontal.png` | 828×170 | RGBA transparan | Crop rapat 210500, putih → alpha (unmultiply) |
| `logo-login.png` | 1364×692 | RGBA transparan | Crop rapat 210497 (2048px), putih → alpha |
| `logo-dark.png` | 679×346 | RGBA transparan | Crop rapat 210498, biru latar → alpha; layak di biru `#00268C` maupun navy gelap (terverifikasi visual) |

Catatan jujur: crop ikon sumber 498×498px, jadi `icon-512` upscale tipis 3% —
tepi mark tetap tajam (terverifikasi visual), tapi bila owner punya PNG/SVG ikon
≥1024px, regenerasi tinggal jalankan ulang `make_icons.py` dengan sumber baru.
Logo transparan aman di permukaan putih/pastel; jangan taruh `logo-login`/
`logo-horizontal` di atas biru (huruf biru hilang) — pakai `logo-dark`.

Manifest (untuk integrator):

```json
{
  "name": "ESS — Engineering Smart System",
  "short_name": "ESS",
  "theme_color": "#00268C",
  "background_color": "#00268C",
  "display": "standalone",
  "icons": [
    {"src": "/icons/icon-192.png", "sizes": "192x192", "type": "image/png"},
    {"src": "/icons/icon-512.png", "sizes": "512x512", "type": "image/png"},
    {"src": "/icons/icon-maskable-512.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable"}
  ]
}
```

`<meta name="theme-color" content="#00268C">`, apple-touch-icon 180, favicon 32+16.

## 3. Token warna

Semua warna lewat token `:root`; tidak ada literal warna di luar blok token.

```css
:root{
  --ess-blue:#00268C;        /* Royal Cobalt Blue — utama: header, tombol primer, ikon, splash */
  --ess-blue-deep:#001B66;   /* hover/active primer, gradasi splash (searah, bukan ungu-biru) */
  --ess-blue-ink:#0A1B3D;    /* teks judul di permukaan terang */
  --ess-gold:#E9B44C;        /* aksen saja: garis aktif, badge penting, titik sinyal — maks ~5% layar */
  --ess-red:#DF2935;         /* HANYA tren naik/buruk & kritis (sesuai merah logo) */
  --ess-green:#1E9E6A;       /* tren turun/baik & status sehat */
  --ess-bg:#F2F5FA;          /* latar aplikasi terang */
  --ess-surface:#FFFFFF;     /* kartu */
  --ess-border:#DCE4F0;      /* border 1px kartu/input */
  --ess-text:#16233B;        /* teks tubuh */
  --ess-muted:#5B6B84;       /* teks sekunder (kontras ≥4,5:1 di putih) */
}
```

Aturan pakai: biru = identitas & aksi primer; emas = aksen sinyal, bukan latar
besar dan bukan teks kecil di putih (kontras kurang); merah **hanya** tren
naik/kritis — tidak untuk dekorasi, badge umum, atau tombol biasa. Pastel chip
ikon turunan biru/emas dengan alpha rendah, bukan warna baru.

## 4. Tipografi

| Peran | Font | Ukuran | Aturan |
|---|---|---|---|
| Judul layar / angka KPI besar | Space Grotesk 600–700 | 20–28px judul, 24–32px KPI | Satu bobot dominan per layar; `letter-spacing:-0.01em` |
| Tubuh / tabel / form | Inter 400–600 | **min 14px**, basis 15px, tabel padat 14px | Line-height 1,45–1,55; tidak ada teks fungsional <14px |
| Label-kode: kode material, no. PR, ID meter, satuan, label KPI kecil | JetBrains Mono 500 | 12–13px | `font-variant-numeric:tabular-nums` wajib untuk semua angka yang dibandingkan/diurutkan (KPI, tabel, tren) |
| Label kecil ALL CAPS | JetBrains Mono 600 | 11–12px | `letter-spacing:0.08em`, **hanya** label kecil (label KPI, grup menu, status) — bukan judul, bukan tombol, bukan eyebrow di atas heading |

Skala: 12 · 13 · 14 · 15 · 17 · 20 · 24 · 32. Maks 3 keluarga font di atas;
fallback `system-ui,sans-serif` / `ui-monospace,monospace`. Angka selalu
tabular agar kolom tidak bergeser saat nilai berubah (count-up, tren).

## 5. Penempatan logo

- **Header (mobile & desktop):** `logo-horizontal.png`, tinggi 32–36px, kiri,
  clear space ≥16px ke elemen lain. Di header biru pakai `logo-dark.png`
  (tagline ikut terbaca) atau ikon gear-E saja bila ruang sempit (<360px:
  ikon 32px + teks "ESS" Space Grotesk).
- **Login:** `logo-login.png` besar, lebar 220–260px di kartu putih, di atas
  form, clear space ≥24px. Ini satu-satunya tempat logo tampil besar.
- **Sidebar (desktop):** latar biru `--ess-blue`, `logo-dark.png` lebar
  160–180px di atas, atau ikon gear-E 40px saat sidebar ciut. Menu aktif:
  indikator emas 3px, bukan latar emas penuh.
- **Splash:** latar `--ess-blue` penuh, ikon gear-E (`icon-512`) 112px di
  tengah + tagline putih kecil di bawahnya.
- Clear space minimum semua varian = tinggi kotak merah logo (≈0,5× tinggi
  mark). Ukuran minimum: horizontal 120px lebar, login/dark 140px, ikon 16px.
  Jangan stretch, jangan tambah drop-shadow/glow, jangan taruh di atas foto.

## 6. Splash animasi (~1,2 detik)

Logo masuk sekali, lalu layar aplikasi mengambil alih — bukan loading palsu:
tampilkan hanya selama boot nyata, maks 1,2 dtk, dan lewati bila data sudah siap.

```css
.splash{background:var(--ess-blue);display:grid;place-items:center}
.splash img{width:112px;animation:ess-in .55s cubic-bezier(.22,1,.36,1) both}
.splash .tag{color:#fff;font:600 12px/1.4 'JetBrains Mono',monospace;
  letter-spacing:.14em;text-transform:uppercase;opacity:0;
  animation:ess-fade .4s ease .35s both}
@keyframes ess-in{from{opacity:0;transform:scale(.92) translateY(8px)}
  to{opacity:1;transform:none}}
@keyframes ess-fade{to{opacity:1}}
@media (prefers-reduced-motion:reduce){
  .splash img,.splash .tag{animation:none;opacity:1}}
```

Hanya `transform`/`opacity` yang dianimasikan; keluar splash = fade 200ms.
Total terasa ≈0,9–1,2 dtk. Tanpa putaran gear terus-menerus, tanpa bounce.

## 7. Pemetaan skill/role → aturan spesifik → keputusan → bukti

| Skill / role | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| agency-agents **Brand Guardian** (`design/design-brand-guardian.md:219-223`) | Logo system wajib: varian horizontal/stacked/icon + clear space + minimum sizes | 4 varian diturunkan (ikon, horizontal, login/stacked, dark) + clear space & ukuran minimum §5 | `icons/` 9 file; §2, §5 |
| Brand Guardian (`:28-31,186-188`) | Konsistensi brand di semua touchpoint; palet dengan pertimbangan aksesibilitas | Satu biru token untuk header/sidebar/splash/theme-color; logo tidak di-recolor, emas UI diturunkan perannya | §1, §3; manifest §2 |
| agency-agents **UI Designer** (`design/design-ui-designer.md:26,314-321`) | WCAG AA minimum: kontras 4,5:1 teks normal; touch target ≥44px | `--ess-muted` dipilih ≥4,5:1; emas dilarang jadi teks kecil di putih; target sentuh mengikuti spec layar | §3, §4 |
| UI Designer (`:77-88,272-276`) | Token tipografi Inter + JetBrains Mono, skala 12→36 | Inter tubuh + JetBrains Mono label-kode persis; Space Grotesk ditambah khusus judul/KPI (karakter teknis logo) | §4 |
| UI Designer (`:49`) | Optimasi aset gambar/ikon untuk performa web | Ikon diratakan bidang birunya: icon-512 turun 101KB→38KB; ukuran persis kebutuhan PWA, tanpa file raksasa | `make_icons.py`; ukuran file §2 |
| **hallmark** Floor 1 (`SKILL.md:21`) | Setiap warna/font lewat token `:root`, tanpa literal di luar blok token | Blok token §3 + §4; integrator dilarang literal baru | §3 |
| hallmark Floor 2 & 7 (`SKILL.md:22,27`) | Jangan `transition:all`/animasi layout; setiap animasi punya fallback `prefers-reduced-motion` | Splash hanya transform/opacity + blok reduced-motion | §6 |
| hallmark Floor 8 (`SKILL.md:28`) | Jangan logo/metrik karangan | Semua aset turunan file owner; tidak ada logo digambar ulang | §1, `make_icons.py` |
| hallmark Floor 9 (`SKILL.md:29`) vs instruksi tugas | Hallmark melarang label tracked-capitals; tugas menetapkan ALL CAPS letter-spacing hanya label kecil | **Waiver tercatat, scope sempit:** caps+tracking hanya label-kode/KPI 11–12px (konvensi label industri/meter), dilarang untuk heading/eyebrow/tombol | §4 |
| hallmark §6 Type (`SKILL.md:122`) | Body ≥16px; label jangan mono kecuali mono adalah materialnya | Basis 15px/min 14px untuk app operasional padat-data (no-slop-ui 14–16 mendukung); mono sah karena material ESS = kode material/no. PR/meter | §4 |
| **no-slop-ui** (`SKILL.md` The Standard) | Kartu radius 8–12px, border 1px, shadow maks `0 2px 8px rgba(0,0,0,.08)`; tombol solid tanpa gradasi/pill; transisi 100–200ms opacity/warna | Token border/shadow mengikuti; biru solid untuk primer & splash, tanpa gradasi ungu-biru, tanpa glow logo | §3, §5, §6 |
| no-slop-ui Hard Rules | Tanpa eyebrow label, tanpa status dot dekoratif, tanpa ikon emoji | Label caps dibatasi §4 (bukan eyebrow); titik merah/emas hanya sinyal tren nyata; ikon = aset owner | §3–§5 |
| no-slop-ui Colour Priority | Pakai warna proyek yang ada dulu, jangan invent kombinasi | Palet diturunkan dari sample logo owner, bukan palet katalog | §1, §3 |

## 8. Untuk integrator

1. Salin `qa/logo-pwa/icons/` ke aset yang diserve Go app; pasang manifest +
   meta theme-color §2; ganti favicon lama.
2. Header/login/sidebar/splash mengikuti §5–§6; token §3–§4 masuk blok
   `:root` yang sama (jangan literal baru).
3. Verifikasi: screenshot 390px login + beranda (logo tajam, tidak gepeng),
   install prompt PWA memakai icon-192/512, maskable tidak terpotong di
   launcher lingkaran/squircle.
