# Spec Tipografi ESS Fase 3 — kepadatan tenang

Pekerja: Tipografi Fase 3 (spec saja, `main.go` tidak diedit). Basis: ESS v1.6.0,
`main.go` 8.054 baris, CSS baris 1284–1835. Kritik owner: font terlalu besar/ramai.
Arah: skala lebih kecil, lebih sedikit ukuran/bobot, hierarki dari bobot+warna —
bukan dari ukuran yang berteriak. Implementasi Fase 4, dinilai di Gerbang 3/4
(screenshot 320/390/540/desktop).

Temuan audit saat ini (bukti, bukan kesan):

- Token sudah kecil (`main.go:1306`): `--t-xs:12 --t-sm:13 --t-body:14 --t-title:16
  --t-page:20 --t-hero:16 --t-num-*:17`, tapi bocor lewat literal: 45 deklarasi
  `font-size` literal (12px×13, 12.5px×6, 15px×4, 16px×9, 17px×2, 18px×2, 10px×2)
  di luar token. 12.5px adalah ukuran hantu — tidak ada di skala.
- Bobot: 600×47, 700×15, 500×9, **800×5**, 400×5. Lima 800 (`.mark`,
  `.consumption .cval`, `.totalbox`, `.ovtile .v`, `.sumtile .v`) + 600 di mana-mana
  = sumber rasa "ramai", bukan ukurannya saja.
- `line-height` px ×29 (14–26px), unitless hanya ×4. Tracking negatif menyebar:
  `-.08em` di `.kpi-label` (`main.go:1656`, huruf label saling menempel),
  `-.04em` di `.ubox-name`/`.kpi-num`, `-.02em`/`-.01em` di tempat lain.
- `tabular-nums` dipasang di `body` (`main.go:1368`) — semua teks jadi tabular,
  termasuk prosa. JetBrains Mono nyaris tidak dipakai (hanya `code,.mono`,
  `main.go:1353`; tidak ada `class="…mono"` di template), sementara angka biaya
  memakai Space Grotesk (`.cost-amt`, `main.go:1671`) — kebalik dari brief owner.
- Tidak ada satu pun `text-overflow:ellipsis`/`line-clamp`; teks panjang ditangani
  `nowrap` (`.ubox-name`, `.utilhead h2`, `.costhead h2`, `.qamt`, `.pill`) yang
  berisiko meluber di 320px, atau `overflow-wrap:anywhere` yang mematah kata.
- Input sudah 16px (`main.go:1375,1573`) kecuali `input[type=file]` 13px
  (`main.go:1575`) — satu-satunya pemicu zoom iOS yang tersisa.

## 1. Skala ukuran — kecil, bernama peran, tanpa literal

Satu skala, tujuh peran. Token dalam `rem` agar ukuran font browser pengguna tetap
berlaku; nilai px di kurung adalah padanan pada root 16px.

| Token | Ukuran | Peran |
|---|---|---|
| `--t-micro` | 0.6875rem (11px) | HANYA lencana hitung (dot nav/bell). Bukan teks baca. |
| `--t-label` | 0.75rem (12px) | Label caps mono, meta, caption, sub-nilai |
| `--t-sm` | 0.8125rem (13px) | Teks sekunder: sub-judul, hint, meta baris, isi tabel padat |
| `--t-body` | 0.875rem (14px) | Teks utama UI: isi baris, tombol, label form, nav |
| `--t-title` | 0.9375rem (15px) | Judul kartu/seksi (h2 kartu, h3 seksi) |
| `--t-num` | 1rem (16px) | Angka KPI/utility/biaya (turun dari 17px) |
| `--t-page` | 1.125rem (18px) | Judul halaman h1, judul dialog/login (turun dari 20px) |

Aturan keras:

- Tidak ada `font-size` literal di luar definisi token dan teks SVG grafik
  (grafik: 12 label sumbu, 13 label nilai — sama dengan `--t-label`/`--t-sm`).
  12.5px, 17px, 18px-literal, 10px dihapus; `.padat` turun ke `--t-sm` (13px),
  bukan 16px seperti sekarang.
- `--t-hero` dan tiga token `--t-num-*` dilebur: sapaan Beranda = `--t-page`,
  semua angka besar = `--t-num`. Maksimum seluruh aplikasi 18px; tidak ada
  display besar — ini alat kerja padat, bukan landing.
- 14px body dibenarkan sebagai pengecualian "dense professional tool"; teks
  narasi panjang (catatan laporan, bantuan) naik ke 16px/1.6 dengan lebar
  maksimum 65ch. Lantai teks baca 12px, tidak pernah di bawahnya.
- Judul menurun mengikuti level: h1 18 → h2 kartu 15 → h3 seksi 15 dibedakan
  bobot/warna, tidak pernah lebih kecil dari body kecuali label caps.

## 2. Keluarga huruf — sesuai brief owner, masing-masing satu tugas

- **Space Grotesk** (`--font-display`): heading saja — h1, h2, h3, judul dialog,
  judul login. Dilarang untuk angka KPI/biaya dan tombol.
- **Inter** (`--font-body`): semua teks UI, tombol, form, dan **semua angka**
  (tabular, lihat poin 5). Angka Inter sejajar rapi; Space Grotesk tidak.
- **JetBrains Mono** (`--font-mono`): label caps kecil (poin 6) + nilai teknis
  yang dibaca per karakter: kode material, nomor PR/PO, kode meter, ID aset,
  versi aplikasi. Ukuran `--t-label`, bobot 500–600.
- Tiga keluarga sudah dimuat sebagai variable woff2 (`main.go:1349-1351`) dengan
  rentang bobot mencakup 400–700 — tidak ada bobot tersintesis, tidak perlu
  `font-synthesis`. Fallback stack dipertahankan apa adanya.
- `-webkit-font-smoothing:antialiased` + `-moz-osx-font-smoothing:grayscale`
  sekali di root `html`, bukan di `body`/komponen.

## 3. Bobot — empat saja, 800 dihapus, lantai 400 di bawah 18px

- Hanya **400, 500, 600, 700**. Bobot 800 dihapus di kelima tempatnya →
  700 untuk total (`.totalbox`, baris total tabel), 600 untuk nilai
  (`.cval`, `.ovtile .v`, `.sumtile .v`, `.mark`).
- Semua teks <18px berbobot ≥400 (sudah terpenuhi; 100/300 hanya rentang
  `@font-face`, bukan pemakaian — jangan pernah dipakai).
- Pembagian tugas: 400 = isi/meta; 500 = meta yang perlu menonjol tipis
  (label KPI, nama utility, nav tidak aktif); 600 = heading, label form,
  angka, nama baris, tombol sekunder; 700 = HANYA judul halaman, tombol
  primer, total, lencana. Jika semua 600, tidak ada yang menonjol — target
  Fase 4: deklarasi 600 turun dari 47 menjadi ±25, sisanya 400/500.

## 4. Line-height per peran — unitless, tanpa px

| Peran | Line-height |
|---|---|
| Judul halaman/dialog (18px) | 1.2 |
| Judul kartu/seksi (15px), angka `--t-num` | 1.3 / 1.25 |
| Body 14px | 1.5 |
| Sekunder 13px, meta 12px yang membungkus | 1.45 |
| Label caps satu baris, badge, pill | 1.35 |
| Teks membungkus ≥3 baris (deskripsi kartu, catatan, alert) | ≥1.45, tidak pernah `leading-none/tight` |
| Narasi panjang 16px | 1.6 |

Semua `line-height:…px` (29 tempat) diganti unitless di atas; `min-height`
penyelaras kartu (`.kpi-label`, `.ubox-sub`) dihitung ulang dari line-height
baru, bukan dipertahankan dari angka lama. Tracking: body/angka/heading <24px
= `0` — semua tracking negatif dihapus termasuk `-.08em` `.kpi-label`;
satu-satunya tracking positif adalah label caps `+0.05em` (poin 6).
`text-wrap:balance` untuk heading, `pretty` untuk paragraf, rata kiri
(`text-align:start`) di seluruh UI, `overflow-wrap:break-word` untuk ID/kode
panjang (ganti `anywhere` yang mematah kata biasa).

## 5. Angka tabular — hanya nilai yang berubah/berderet

- `font-variant-numeric:tabular-nums` (properti, bukan `font-feature-settings`)
  pada: angka KPI/utility/biaya, tren ▲▼, kolom angka tabel laporan, `dd` kv,
  jumlah di baris antrean/stok, total, label nilai grafik, tanggal/jam di tabel.
- Dicabut dari `body`: angka di dalam kalimat prosa ("3 meter terlambat")
  proporsional seperti teks biasa.
- Kelas `.num` adalah satu-satunya jalan pintas; komponen angka baru wajib
  memakainya, bukan menulis ulang deklarasi.

## 6. ALL CAPS hanya label kecil; input mobile ≥16px

- Caps hanya untuk label `--t-label` (12px) JetBrains Mono 600 `+0.05em`:
  grup nav sidebar (`.navgroup`), grup sheet modul, kepala kolom tabel
  (`table.rep th`), label seksi form. Teks disimpan natural-case, caps via
  `text-transform:uppercase` — copy tidak ditulis caps di HTML/JS.
- Dilarang caps pada: judul, tombol, pill status, nama barang/orang, pesan
  error. Pill status tetap sentence-case 12px/600.
- Input/select/textarea **16px (1rem) di mobile** — sudah benar, dipertahankan;
  `input[type=file]` naik dari 13px ke 16px di <1024px (boleh 14px di desktop).
  Placeholder dan teks combo-search ikut 16px. Dilarang trik `transform:scale`
  dan dilarang `maximum-scale=1` sebagai pengganti. Label form tetap 13px/600
  Inter; hint/error 13px (error 600).

## 7. Teks terpotong selalu punya jalan ke nilai penuh

- Satu baris: `overflow:hidden;text-overflow:ellipsis;white-space:nowrap`
  (kelas `.potong`) hanya untuk nama barang/orang/lokasi di baris daftar dan
  judul kartu yang sempit. Wajib disertai `title="nilai penuh"` **dan** ketuk
  baris membuka detail/sheet berisi nilai penuh — `title` saja tidak terjangkau
  di sentuh. `aria-label` memuat nilai penuh.
- Beberapa baris: `line-clamp:2` untuk deskripsi/catatan kartu + tautan
  "Lihat selengkapnya" bila terpotong.
- Tidak pernah dipotong: angka, jumlah uang, status kritis, pesan error,
  label tombol. Nilai uang panjang turun ukuran via `.padat` (13px) atau
  membungkus — bukan ellipsis. `nowrap` yang sekarang ada di `.ubox-name`,
  `.utilhead h2`, `.costhead h2` diganti `.potong` + jalan balik di atas;
  pill/badge tetap `nowrap` karena isinya pendek dan terkendali.

## Daftar ukuran/bobot per komponen dan rute

| Komponen / rute | Ukuran | Bobot | Huruf |
|---|---|---|---|
| Judul halaman semua rute (`.pagehead h1`, sapaan Beranda) | 18 | 700 | Space Grotesk |
| Sub-judul halaman, crumb | 13 | 400 (crumb aktif 600) | Inter |
| Judul kartu/seksi (Beranda, Utility, Sparepart, POC, Kalibrasi) | 15 | 600 | Space Grotesk |
| Label caps: grup nav, grup sheet, `th` laporan | 12 caps | 600 | JetBrains Mono |
| Angka KPI/utility/biaya/ring % | 16 | 600 | Inter tabular |
| Label KPI, nama utility, sub-nilai, tren | 12 | 500 / 400 / 600 | Inter (tren tabular) |
| Isi baris daftar (stok, antrean, riwayat, pengguna, audit) | 14 | 600 nama, 400 meta 13 | Inter, jumlah tabular |
| Tabel laporan/monitoring: isi / kepala | 13 / 12 caps | 400, total 700 | Inter tabular / Mono |
| Form input utility/sparepart/POC/import/pengaturan: label/hint/error | 13 | 600/400/600 | Inter |
| Nilai input/select/textarea/file (mobile) | 16 | 400 | Inter |
| Tombol primer / sekunder-kecil | 14 / 13 | 700 / 600 | Inter |
| Pill status, chip, badge-complete | 12 | 600 | Inter |
| Lencana hitung nav/bell | 11 | 700 | Inter tabular |
| Bottom nav / sidebar nav | 12 / 14 | 500, aktif 600 | Inter |
| Dialog & sheet: judul/sub/isi | 18/13/14 | 600/400/400 | Grotesk/Inter |
| Alert & pesan (`.alert`, `.msg`, `.info-note`) | 13 | 400, judul 600 | Inter |
| Kode material, no. PR, kode meter, versi | 12 | 500 | JetBrains Mono |
| Login: judul/sub/label | 18/13/13 | 600/400/600 | Grotesk/Inter |
| Grafik: sumbu / label nilai / rata-rata | 12/13/12 | 400/600/600 | Inter tabular |
| Cetak laporan: judul/isi | 18/13 | 700/400 | Grotesk/Inter |

## Pemetaan skill → aturan → keputusan → bukti

Skill: `better-typography` (`~/workspace/custom-skills/better-typography/SKILL.md`;
referensi `spacing-and-sizing.md` yang ditaut skill tidak ada di folder — hanya
`SKILL.md` + `SOURCE.txt` — jadi skala diturunkan dari aturan SKILL.md sendiri).

| Aturan skill | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|
| Skala kecil bernama peran; tiap ukuran berpasangan line-height+bobot | 7 token peran 11–18px, literal dilarang (poin 1) | Audit: 45 literal + 12.5px hantu di CSS `main.go:1284-1835`; token lama `main.go:1306` |
| Di bawah 18px bobot ≥400; sedikit bobot agar hierarki tidak encer | 400/500/600/700 saja, 800 dihapus, 700 dibatasi (poin 3) | Hitungan bobot CSS: 600×47, 700×15, 800×5 (`.mark:1388`, `.cval:1761`, `.totalbox:1777`, `.ovtile .v:1782`, `.sumtile .v:1824`) |
| Line-height unitless per peran; display 1.1, heading 1.2–1.3, body 1.5–1.6; ≥3 baris ≥1.4 | Tabel line-height poin 4, body 1.5 | 29 `line-height:…px` vs 4 unitless di CSS saat ini |
| Tracking: heading ≥24px −0.01..−0.02em; caps ≤14px +0.05em; body 0 | Semua tracking negatif dihapus (maks 18px), caps +0.05em | `-.08em` `.kpi-label:1656`, `-.04em` `:1441,:1657` |
| `tabular-nums` pada nilai berubah/kolom angka; prosa proporsional | Tabular per komponen, dicabut dari `body` (poin 5) | `body{…tabular-nums}` `main.go:1368` |
| Input mobile 16px anti-zoom iOS | 16px dipertahankan, file-input diperbaiki (poin 6) | `main.go:1375,1573` sudah 16px; `input[type=file]` 13px `:1575` |
| Truncate wajib jalan balik ke teks penuh | `.potong`+`title`+ketuk-ke-detail; angka/status tidak dipotong (poin 7) | Nol ellipsis/line-clamp di CSS; `nowrap` berisiko di `:1441,:1458,:1664` |
| Natural case, caps via `text-transform`; lantai UI 12px, caption 13px | Caps hanya label mono 12px; lantai baca 12px, micro 11px khusus lencana | Belum ada `text-transform` sama sekali di CSS; lencana 10px di `:1538,:1702` |
| Maks ±3 keluarga; muat bobot yang dipakai, jangan sintesis | Grotesk heading / Inter body+angka / Mono label+kode (poin 2) | `@font-face` variable `main.go:1349-1351`; mono tak terpakai, `.cost-amt` Grotesk `:1671` |
| Ukuran dalam `rem`; smoothing sekali di root; measure 60–75ch | Token rem, smoothing di `html`, narasi 65ch | Token px `:1306`; smoothing di `body:1368` tanpa `-moz-` |

## Gerbang terima Fase 4 (grep-able, sebelum screenshot)

1. `grep -c 'font-size:[0-9]'` di blok CSS = 0 di luar token/grafik;
   tidak ada `12.5px`, `font-weight:800`, `line-height:[0-9.]*px`,
   `letter-spacing:-` di seluruh `main.go`.
2. `tabular-nums` tidak ada di `body`; ada di `.num`, KPI, utility, biaya,
   `td` angka, tren.
3. Semua `input/select/textarea` terhitung 16px pada viewport 390px
   (termasuk file dan combo-search).
4. Screenshot 320/390/540/desktop: tidak ada teks meluber, nama panjang
   terpotong dengan ellipsis dan terbuka penuh saat diketuk, 4 kotak utility
   tetap sejajar, angka KPI tidak bergeser saat nilai berubah.
5. Belum terverifikasi di spec ini (tanpa browser): kontras label 12px muted
   di mode gelap dan keterbacaan mono 12px — wajib dicek visual di Gerbang 4.
