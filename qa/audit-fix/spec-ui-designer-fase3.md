# Spesifikasi Visual ESS Fase 3 — UI Designer

Status: spesifikasi untuk Fase 4 (implementasi). Tanpa kode produksi; `main.go`
tidak diubah oleh dokumen ini. Basis: ESS v1.6.0 live (Fase 2 lulus), token dan
rute dibaca dari `main.go` (token `:root` baris 1289–1319, rute
`data-screen` baris 1899–2300, nav baris 2476–2493), referensi owner
`~/workspace/user/files/209977_3_e246.png` dilihat langsung, temuan H1/L3 dari
mandat Fase 3 (header tumpang tindih + overflow di Laporan/Peringatan/
Kalibrasi/Riwayat Pemakaian/Impor/Catatan perubahan, nav Input terpotong,
bottom nav di login, splash menahan, hash tak dikenal tanpa 404, state periode
reset saat Back).

Mockup statis pendamping (bukan produksi, data contoh struktur):
`qa/audit-fix/mockup/beranda-390.html` — buka di browser, lebar frame 390px
dan panel desktop berdampingan.

---

## 1. Keputusan arah visual

ESS adalah alat operasional padat, bukan halaman pemasaran. Arah Fase 3:
**pertahankan sistem yang sudah hidup** (palet owner biru `#00268C` + emas,
Space Grotesk/Inter/JetBrains Mono, kartu putih di latar biru-abu sangat
terang, chip pastel per kategori, bottom nav 5 dengan tombol Input tengah),
lalu perbaiki kerangka bersama supaya tidak ada lagi header bertumpuk,
overflow, atau nav terpotong di rute mana pun. Rasa referensi yang diambil:
kepadatan tenang, kartu besar beradius lembut dengan bayangan sangat tipis,
ikon dalam chip pastel membulat, angka KPI besar dan tegas, label kecil
redup di atas angka, tren berwarna semantik, daftar peringatan ringkas,
bottom nav dengan aksi tengah menonjol. Yang tidak diambil dinyatakan
tertulis di §5.

Prinsip pengikat semua rute:

1. Satu kerangka halaman bersama (§3); tidak ada rute yang mengarang
   header/nav sendiri. Rute yang sekarang tanpa `pagehead` (POC, Kalibrasi,
   Pengguna, Impor, Pengaturan, Catatan perubahan — judulnya di dalam kartu)
   wajib naik ke kerangka yang sama.
2. Satu aksi primer terisi warna per tampilan; sisanya sekunder netral atau
   tautan. Aksi sekunder >3 masuk menu "Lainnya" (sheet), bukan berjajar.
3. Tidak ada teks/aksi kritis terpotong di 320px; yang boleh menyusut hanya
   metadata, dan itu pun dengan jalan ke teks penuh.
4. Warna hanya lewat token peran (§2); tidak ada hex literal di komponen.
5. Angka hanya dari data nyata. Keadaan kosong ditulis jujur ("Belum
   diisi", "Anggaran belum diatur"), tidak diisi angka contoh.

## 2. Token

### 2.1 Warna — peran, bukan nama hue

Token existing dipertahankan namanya (menghindari regresi Fase 2), tetapi
perannya dikunci seperti tabel ini. Komponen hanya boleh memakai token sesuai
perannya: token garis tidak boleh jadi warna teks, token teks tidak boleh
jadi latar, dst. Bila peran belum ada tokennya, tambah token — jangan pinjam.

| Token | Peran tunggal | Terang | Gelap |
|---|---|---|---|
| `--bg` | latar halaman | `#F2F5FA` | `#0B1220` |
| `--card` | permukaan kartu/sheet/nav | `#FFFFFF` | `#131C2E` |
| `--surface` | permukaan tenggelam (seg, tile netral) | `#E8EEF7` | `#1B2740` |
| `--field` | latar isian form | `#F7FAFD` | `#0F1828` |
| `--ink` | teks utama | `#14213D` | `#E8EEF7` |
| `--muted` | teks sekunder/metadata | `#52657C` | `#A9B8CC` |
| `--placeholder` | placeholder isian | `#52657C` | `#8FA3BC` |
| `--heading` | judul halaman + nav aktif | `#00268C` | `#9DB8F5` |
| `--primary` / `--primary-dark` | isian aksi primer / hover-nya | `#00268C` / `#001A63` | `#2B4BC4` / `#1D3796` |
| `--primary-ink` | teks/ikon di atas `--primary` | `#FFFFFF` | `#FFFFFF` |
| `--accent-soft` / `--accent-ink` | chip aksen / teks di atasnya | `#E3E9FA` / `#00268C` | `#1D2C52` / `#B9CBF7` |
| `--gold` | aksen sinyal: indikator nav aktif, garis rata-rata grafik, hari ini di grafik | `#E9B44C` | `#E9B44C` |
| `--gold-soft` / `--gold-ink` | chip emas / teks di atasnya | `#FBF0D3` / `#7A5510` | `#3A2F14` / `#F2CE84` |
| `--line` | garis struktur: pemisah, tepi tabel, tepi kartu mode gelap | `#E2E9F2` | `#26334A` |
| `--field-border` **(baru)** | batas isian form (butuh ≥3:1 non-teks) | `#7C8DA6` | `#5B6E8C` |
| `--success(-ink/-soft)` | keadaan baik/tercatat | `#1E7A46/#14532F/#E4F2E9` | `#4CC38A/#8FE3B8/#123527` |
| `--warning(-ink/-soft)` | mendekati batas/menunggu | `#B7791F/#6B4A00/#FBF3DC` | `#E3B341/#F2CE84/#3A2F14` |
| `--danger(-ink/-soft)` | kritis/gagal/terlambat | `#B3261E/#8F1D16/#FBECEA` | `#FF8A80/#FFB4AB/#3D1A17` |
| `--trend-red` | **hanya** panah/angka tren naik yang buruk | `#E30613` | `#FF7A72` |
| `--chip-*` / `--chip-*-ink` | chip kategori meter/modul, berpasangan | sesuai existing | sesuai existing |

Aturan makna warna: satu warna satu makna di seluruh antarmuka. Merah hanya
kritis/tren naik buruk; emas hanya sinyal "hari ini/aktif", bukan dekorasi
dan bukan tombol; hijau hanya baik/turun yang baik; biru primer hanya aksi
primer + judul + nav aktif. Warna tidak pernah satu-satunya pembawa makna —
selalu berpasangan ikon panah/label teks ("Naik 2,5%", "Terlambat").

Kontras terhitung (WCAG, dihitung dari nilai token, bukan dikira-kira;
ambang teks normal 4,5:1, non-teks 3:1):

| Pasangan yang benar-benar dirender | Terang | Gelap | Hasil |
|---|---|---|---|
| `--ink` di `--card` | 15,97:1 | 14,60:1 | lolos |
| `--muted` di `--card` | 5,98:1 | 8,45:1 | lolos |
| `--muted` di `--bg` | 5,47:1 | 9,29:1 | lolos |
| `--heading` di `--card` | 12,68:1 | 8,60:1 | lolos |
| `--primary-ink` di `--primary` | 12,68:1 | 7,23:1 | lolos |
| `--gold-ink` di `--gold-soft` | 5,90:1 | 8,73:1 | lolos |
| `--success-ink` di `--success-soft` | 7,88:1 | 8,85:1 | lolos |
| `--warning-ink` di `--warning-soft` | 7,28:1 | 8,73:1 | lolos |
| `--danger-ink` di `--danger-soft` | 7,76:1 | 9,10:1 | lolos |
| chip listrik `#9A6206/#FFF4D6`, chip gas `#B44A22/#FDECE4`, chip netral `#475569/#E8EEF7` | 4,65 / 4,64 / 6,50:1 | chip gas 7,17:1 | lolos (tipis: jangan kecilkan chip listrik/gas di bawah 12px semibold) |
| `--trend-red` di `--card` | 4,88:1 | 6,71:1 | lolos |
| `--placeholder` di `--field` | 5,71:1 | 6,88:1 | lolos |
| `--field-border` di `--field` / di `--card` | 3,22 / 3,38:1 | 3,43 / 3,29:1 | lolos non-teks |
| `--line` di `--card` | 1,22:1 | — | **hanya** garis struktur dekoratif; dilarang untuk batas isian/fokus/ikon bermakna |
| `--gold` di `--card` | 1,89:1 | — | **hanya** indikator non-teks yang berpasangan label (nav aktif tetap ada teks + warna heading); dilarang jadi teks/ikon tunggal |

Catatan: hasil pencarian ui-ux-pro-max menyarankan palet `#1E40AF`/amber dan
Fira Sans/Fira Code. **Tidak dipakai**: palet dan font owner yang sudah hidup
menang atas saran generik (no-slop-ui: warna proyek dulu; hallmark: brand
nyata tidak ditema dari ingatan). Yang diambil dari ui-ux-pro-max adalah
pola app-shell padat + aturan navigasinya (§7).

### 2.2 Spacing, radius, elevasi

Spacing (existing, dikunci): `--s-1:4 --s-2:8 --s-3:12 --s-4:16 --s-6:24`.
Pengelompokan dengan ruang: jarak **antar** grup ≥2× jarak **di dalam** grup.
Penerapan baku: di dalam kartu 8px antar elemen segrup; antar kartu 16px
(Beranda) / 12px (rute padat — di sini grup di dalam kartu 6px? tidak:
pertahankan 8 di dalam, antar kartu naik ke 16 di semua rute agar rasio 2×
selalu terpenuhi; kepadatan dijaga lewat padding kartu 12, bukan gap).
Judul seksi ke isinya 8px; antar seksi 24px di desktop.

Radius konsentris (radius luar = radius dalam + padding, untuk permukaan
bersarang yang berbagi inset rata):

| Token | Nilai | Pasangan konsentrisnya |
|---|---|---|
| `--r-card` | **24px** (naik dari 20) | padding kartu 12 + `--r-tile` 12 |
| `--r-tile` **(baru, menggantikan peran `--r-inner` untuk tile)** | 12px | tile KPI/meter di dalam kartu |
| `--r-field` | 12px | tombol + isian (permukaan terpisah, bukan bersarang rata) |
| `--r-chip` | 10px | chip ikon 36–40px di dalam tile/kartu |
| `--r-sheet` | 24px 24px 0 0 | sheet bawah; dialog 24px semua sudut |
| `--r-pill` | 999px | **hanya** pill status + seg periode; dilarang untuk tombol biasa |

Koreksi atas existing: `--r-card:20` + padding 16 + `--r-inner:16` melanggar
konsentris (16+16=32≠20) dan itulah salah satu sumber rasa "tidak rapi" di
tile bersarang. Fase 4: padding kartu 12, `--r-card:24`, tile 12. Kartu
tanpa tile bersarang (form) boleh padding 16 dengan radius tetap 24 —
permukaan terpisah, bukan pasangan konsentris.

Elevasi: bayangan untuk ketinggian, border untuk struktur.
`--shadow-card: 0 1px 2px rgb(0 38 140/.04), 0 10px 28px rgb(0 38 140/.06)`
dipertahankan; setiap kartu juga `border:1px solid transparent` agar mode
forced-colors tetap menggambar tepi. Mode gelap: bayangan nyaris tak terlihat,
jadi tepi struktur `--line` 1px yang bekerja (sudah ada, pertahankan).
Sheet/dialog: `--shadow-pop`. Isian form: border `--field-border` 1px, tanpa
bayangan. Tidak ada glow, tidak ada bayangan blur >28px, tidak ada
`transform` saat hover pada kartu.

### 2.3 Tipografi dan ikon

Font existing dipertahankan: Space Grotesk (display/judul/angka KPI), Inter
(body), JetBrains Mono (kode material, NIK, angka tabel yang harus sejajar).
Skala existing dikunci: 12 / 13 / 14 / 16 / 20; angka KPI 17–20 semibold
tabular; tidak ada teks body <12px; label tidak pernah huruf kapital
ter-tracking (bukan eyebrow) — label seksi 13px semibold `--muted`,
sentence case.

Ikon: **satu library** — set garis existing `ICON2` (gaya Lucide, viewBox
24), `currentColor`, tanpa aset terpisah per state; aktif ditandai warna +
indikator, bukan ikon lain. Stroke mengikuti bobot teks di sebelahnya,
dinyatakan sebagai token dan diterapkan lewat CSS (`stroke-width:
var(--icon-stroke)`), bukan atribut per-SVG yang sekarang campur
(1 / 1,5 / 1,65 / 2 / 2,4):

| Konteks | Teks | Ukuran ikon | Stroke |
|---|---|---|---|
| Body/metadata 400–500 | 13–14px | 18px | 1,5 |
| Label semibold, nav, tombol 600–700 | 13–14px | 20px | 1,75 |
| Judul kartu / KPI 600–700 | 15–17px | 22px | 1,75 |
| Chip modul di pagehead/sheet | — | 24px di chip 40px | 1,75 |
| Tombol tengah Input | — | 24px di lingkaran 48px | 2 |

Satu ikon satu makna di nav, sheet, pagehead, KPI (peta `MOD_ICON` existing
dipertahankan). Emoji tidak pernah jadi ikon. Ikon dekoratif `aria-hidden`;
tombol ikon-saja wajib `aria-label` Bahasa Indonesia.

## 3. Kerangka halaman bersama — semua rute

Berlaku untuk 16 rute existing (`beranda, monitoring, utility-input,
utility-riwayat, poc, sparepart, sparepart-input, sparepart-pakai,
sparepart-riwayat, peringatan, laporan, kalibrasi, pengguna, import,
pengaturan, audit`) + login + 404 baru + sheet/dialog.

### 3.1 Shell

- **Mobile (<1024px):** topbar sticky 48px (menu Semua modul, logo, "ESS /
  Plant Banjarmasin", cari, lonceng, avatar) + bottom nav tetap 5 slot
  (Beranda, Monitoring, Input tengah, Laporan, Lainnya) + `main` maks 560px,
  padding inline 12px, padding bawah `72px + safe-area`.
  `scroll-padding-block-start: 56px` agar fokus/anchor tidak tertutup topbar.
- **Desktop (≥1024px):** sidebar 248px (bisa diciutkan 76px, ikon-saja +
  tooltip/`title` + `aria-label`), topbar dan bottom nav hilang, `main`
  maks 1120px, padding inline 24px. Kontainer dibatasi dan ditengahkan —
  di 1920px gutter yang membesar, bukan grid-nya.
- Topbar di 320px: sembunyikan gambar mark (teks ESS tetap) dan baris
  "Plant Banjarmasin" di ≤360px; tombol ikon tetap 44×44. Tidak ada elemen
  topbar yang boleh `nowrap` mendorong ikon keluar layar.
- Bottom nav **hanya** untuk pengguna masuk: dirender/di-`hidden` sampai
  `body.logged`, dan layar login tidak menyisakan padding bawah nav.
  Slot nav `grid-template-columns: repeat(5, minmax(0,1fr))`, label 12px
  satu baris tanpa potong ("Monitoring" muat di slot 64px pada 320px dengan
  padding inline 2px); tombol tengah lingkaran 48px terangkat −10px dengan
  label "Input" **di dalam** tinggi nav (nav 64px + safe-area), bukan
  menggantung terpotong. Badge hanya bila ada data nyata (jumlah peringatan/
  menunggu), bukan dekorasi.

### 3.2 Pagehead (perbaikan inti H1)

Setiap rute (kecuali Beranda yang memakai sapaan, dan login) membuka dengan
pagehead yang sama persis strukturnya:

```
[chip ikon 40] Judul rute (20px)            [aksi sekunder] [aksi primer]
               Subjudul 1 baris (13px muted)
```

- Grid: `grid-template-columns: minmax(0,1fr) auto`; blok judul
  `min-width:0`, judul boleh membungkus maks 2 baris, subjudul membungkus
  bebas. **Tidak ada** `position:absolute`, tidak ada `nowrap` pada judul,
  subjudul, atau label tombol di pagehead.
- ≤540px: aksi pindah ke baris kedua, rata kiri, lebar mengikuti isi
  (primer boleh `flex:1` bila hanya dua aksi). Ini yang membunuh tumpang
  tindih di Laporan/Peringatan/Kalibrasi/Riwayat Pemakaian/Impor/Catatan
  perubahan: judul panjang + tombol tidak lagi berebut satu baris.
- Aksi di pagehead maks 2 terlihat; selebihnya menu sheet. Satu primer
  terisi `--primary`; sekunder `--field` + border `--line`.
- `cardhead` di dalam kartu mengikuti aturan sama persis (judul
  `minmax(0,1fr)`, pill/tautan `flex:none` tapi membungkus ke baris berikut
  di ≤400px bila judul >1 baris). Pill status tidak `nowrap` tanpa batas:
  `max-width:100%`, teks membungkus, tidak ellipsis untuk status.

### 3.3 Komponen bersama

- **Kartu:** §2.2. Judul kartu 15px semibold + subjudul 13px muted;
  tautan "Lihat semua" rata kanan, target ≥44px, tanpa panah menempel teks
  (chevron ikon terpisah 16px, `aria-hidden`).
- **Tile KPI/meter:** chip ikon pastel 36px radius 10, label 12–13px muted,
  angka 17–20px semibold tabular + satuan 12px muted, baris tren
  (panah + teks + "vs kemarin/periode sama" terlabel basisnya). Seluruh
  tile yang bisa diketuk adalah satu tombol/tautan ≥44px dengan
  `aria-label` lengkap.
- **Seg periode** (Hari/Minggu/Bulan, Harian/Bulanan): pill dalam wadah
  `--surface` radius 999, tombol aktif terisi `--primary`, tinggi 44px,
  `aria-pressed` sinkron dengan state (§6.3). Bila tidak muat, wadah
  menggulir horizontal dengan item berikut mengintip 24px + tepi pudar
  fungsional sebagai petunjuk konten tersembunyi.
- **Tabel/daftar lebar:** wadah gulir horizontal dengan kolom pertama
  lengket, petunjuk intip 24px + bayangan tepi saat bisa digulir, dan
  teks petunjuk "Geser untuk kolom lain" hanya pada sentuh pertama per
  sesi. Tidak ada tabel yang memaksa halaman menggulir horizontal
  (`overflow-x: clip` di `html`+`body`, bukan `hidden`, tanpa `100vw`).
- **Form:** label di atas isian (tidak pernah placeholder-saja), isian
  48px, radius 12, border `--field-border`, fokus ring 2px `--primary`
  offset 2px muncul seketika (`:focus-visible`), galat sebaris di bawah
  isian + ringkasan bila >1, tombol simpan primer satu-satunya yang terisi.
  Tombol selebar wadah tetap di dalam margin 12px, tidak edge-to-edge.
- **Sheet (Input cepat, Semua modul, menu aksi):** radius atas 24,
  `overscroll-behavior: contain`, pegangan visual, judul + Tutup 44px,
  grup dengan jarak antar grup 24 / dalam grup 8 (rasio ≥2× terlihat),
  baris modul 56px chip 40 + nama + badge nyata. Escape dan ketuk luar
  menutup; fokus kembali ke pemicu.
- **Dialog:** radius 24, maks lebar 440px (mobile: margin 12), dua aksi
  maks di kaki (Batal sekunder, primer satu), `overscroll-behavior:
  contain`. Dialog wajib-ganti-sandi tetap layar penuh tanpa jalan keluar
  (keputusan Fase 1, tidak diubah visual).
- **Keadaan:** kosong = ikon garis + kalimat jujur + satu jalan keluar
  (tombol/tautan); kosong-karena-cari menyebut kata kunci + "Hapus
  pencarian"; memuat = skeleton seukuran isi (tanpa lompatan layout);
  galat = pesan + "Coba lagi". Tidak ada kartu kosong melompong.
- **Hover:** semua gaya hover di dalam `@media (hover:hover) and
  (pointer:fine)`; di sentuh, keadaan tekan `scale(.97)` 120ms +
  `-webkit-tap-highlight-color: transparent`. Transisi hanya
  `background-color, color, opacity, transform` 120–200ms; tidak pernah
  `transition: all`, tidak menganimasikan width/height/top/left;
  `prefers-reduced-motion` mematikan semuanya dan isi tetap terlihat.

### 3.4 Kepadatan dan proporsi rasa referensi

Referensi terasa padat-tenang karena: margin layar kecil (12–16), kartu
penuh lebar dengan padding ringkas, 4 tile sejajar, angka besar vs label
kecil kontras ukurannya, dan ruang antar seksi jelas lebih besar dari ruang
di dalam seksi. Diterjemahkan ke ESS tanpa menyalin isinya:

- Beranda: sapaan ringkas (tanggal + sapaan + status data), baris 4 tile
  utility (Listrik LWBP/WBP, Air, Gas, Solar) sejajar ≥360px, 2×2 di
  <360px; kartu Biaya Sparepart (donut **hanya** bila anggaran diatur —
  Fase 2; bila belum, keadaan jujur + tautan Pengaturan untuk admin);
  kartu Pemakaian Utility dengan seg periode; kartu Perlu perhatian
  (daftar maks 3 + Lihat semua). Tidak ada seksi CM/PM/WO/budget karangan.
- Rute daftar (stok, riwayat, kalibrasi, audit, pengguna): baris 56–64px,
  identitas di kiri, metadata + status di kanan, pemisah `--line` hanya
  bila ruang saja tidak cukup memisahkan.
- Desktop: grid 2 kolom untuk kartu sekelas, tile 4 sejajar, tabel penuh;
  kepadatan naik lewat kolom, bukan mengecilkan teks di bawah 13px.

## 4. Mockup deskripsi per rute utama (390px + desktop)

Mockup visual: `mockup/beranda-390.html` (Beranda 390 + shell desktop +
login + 404). Deskripsi mengikat untuk semua rute:

| Rute | 390px | Desktop | Aksi primer tunggal |
|---|---|---|---|
| Beranda | Topbar; sapaan + pill status data; 4 tile utility; Biaya Sparepart; Pemakaian Utility + seg; Perlu perhatian (3); bottom nav | Sidebar; sapaan; tile 4; dua kolom: Biaya+Utility kiri, Perlu perhatian kanan | — (navigasi; Input tengah adalah primer global) |
| Monitoring | Pagehead; kartu Meter hari ini (tile 2×2); Tren 7 hari; Stok perlu perhatian | Tile 4 sejajar; tren + stok berdampingan | — |
| Input Utility | Pagehead; kartu per kelompok meter; pratinjau; simpan lengket di atas bottom nav | Form 2 kolom, listrik span-2; simpan rata kanan | Simpan pembacaan |
| Riwayat Utility | Pagehead; cari/filter; daftar baris; koreksi per baris (menu) | Tabel penuh kolom lengket | — (Koreksi = sekunder per baris) |
| POC | Pagehead (baru, naik dari kartu); form pcs hari ini; riwayat | Form + riwayat berdampingan | Simpan POC |
| Stok Sparepart | Pagehead; cari; daftar stok + status; nilai jujur/belum ditetapkan | Tabel; filter status | — |
| Input Stok | Pagehead; Barang masuk; Penyesuaian; Riwayat masuk; terkunci non-Admin Sparepart = keadaan jujur | Dua kolom form/riwayat | Simpan barang masuk |
| Pemakaian Sparepart | Pagehead; form permintaan + info stok tersedia; alasan khusus bila defisit | Form kiri, info material kanan | Ajukan pemakaian |
| Riwayat Pemakaian | Pagehead; seg status; daftar + persetujuan; badge menunggu nyata | Tabel + panel detail | Setujui (di detail, satu per tampilan) |
| Peringatan (Perlu perhatian) | Pagehead; daftar urut mendesak, pill tingkat + label; kosong = keadaan baik jujur | Daftar lebar maks 760, tidak melebar penuh | Tindak per item (tautan ke rute asal) |
| Laporan | Pagehead + Unduh (sekunder) ; seg periode ekspor; ringkasan; grafik; tabel per tanggal | Grid ringkasan 3; grafik lebar; tabel penuh; cetak bersih tanpa chrome | Unduh laporan (satu; format di sheet) |
| Kalibrasi | Pagehead (baru); ringkasan terlambat/jatuh tempo; Jadwal; Daftar alat | Jadwal + daftar alat dua kolom | — (Tambah jadwal sekunder, admin) |
| Pengguna | Pagehead (baru); daftar akun; Buat akun; Impor NIK | Tabel akun + form kanan | Buat akun |
| Impor data | Pagehead (baru); langkah 1–3 bernomor; template; pratinjau diterima/ditolak/duplikat; konfirmasi | Langkah horizontal; pratinjau tabel lebar | Konfirmasi impor (setelah pratinjau) |
| Pengaturan | Pagehead (baru); Anggaran; Tarif meter; Angka awal; semua beralasan | Kartu bertumpuk maks 760 | Simpan (per kartu, satu terlihat aktif) |
| Catatan perubahan | Pagehead (baru) + Muat ulang sekunder; cari; daftar audit | Daftar maks 860 | — |
| Login | Tanpa topbar/bottom nav/sidebar; logo; kartu Masuk maks 400; NIK + sandi + mata 44; Lupa sandi | Sama, ditengahkan; latar `--bg` polos | Masuk |
| 404 (baru) | Tanpa bottom nav? **Dengan** shell bila sudah masuk; chip ikon; "Halaman tidak ditemukan"; hash yang dicari disebut; Ke Beranda primer, Semua modul sekunder | Sama dalam shell | Ke Beranda |

## 5. Bagian referensi yang sengaja TIDAK diikuti

Pernyataan tertulis — berikut ini ada di gambar referensi
`209977_3_e246.png` dan **sengaja tidak** diterapkan, agar Fase 4 tidak
menyalinnya:

1. **Isi CM/PM/WO karangan**: kartu Active Maintenance 12, Overdue PM 3,
   WO Completion 92%, Maintenance Workload, Upcoming PM Boiler B-01 —
   modul itu HOLD/tidak ada di ESS; menampilkan angkanya = data karangan.
2. **Budget karangan**: "Sparepart Cost & Budget Rp18.500.000 of
   Rp25.000.000, 74%, Within Budget" — donut ESS hanya tampil dari
   anggaran nyata yang diatur admin (Fase 2), bukan angka referensi.
3. **Alarm karangan**: High vibration Compressor CP-02, Temperature
   Boiler BL-01, badge 3/2 — peringatan ESS hanya dari data nyata.
4. **Palet teal/toska referensi** dan logo heksagonnya — ESS memakai biru
   owner `#00268C` + emas dan logo ESS existing.
5. **Foto pabrik sebagai latar hero** dan sapaan Inggris "Good morning,
   Alex" + emoji tangan — ESS berbahasa Indonesia, sapaan dari nama
   pengguna masuk + jam WITA, tanpa foto stok, tanpa emoji sebagai ikon.
6. **Label Inggris** (Today/This Week, View All, Operational, Shift
   07:00–15:00) — kamus Indonesia existing yang berlaku; status shift
   tidak ditampilkan karena bukan data ESS.
7. **Angka utility contoh referensi** (2.480 kWh, 186 m³, 412 m³,
   1.240 L) dan tren persennya — hanya angka tercatat nyata; belum diisi
   ditulis belum diisi, bukan 0 dan bukan contoh.
8. **Ikon petir di tombol tengah** — tombol tengah ESS adalah Input
   (tambah), sesuai fungsi nyata; petir menyiratkan utility saja.
9. **Radius dan bayangan persis gambar** — diambil rasanya (lembut,
   tipis), nilainya dari token §2.2 yang konsentris dan terukur.

## 6. Perbaikan H1/L3 — aturan perilaku visual

### 6.1 Overflow dan tumpang tindih

- Semua track grid berisi teks memakai `minmax(0,1fr)`; semua anak flex
  berisi teks `min-width:0`. Kotak teks tidak pernah `height` tetap —
  `min-height` + membungkus.
- Uji wajib 320 / 390 / 540 / 1024 / 1440, zoom 200%: tidak ada gulir
  horizontal halaman, tidak ada teks menimpa teks, tidak ada aksi
  terpotong. Kata panjang (kode material, nama alat) `overflow-wrap:
  anywhere` di metadata; nilai yang dipotong wajib punya jalan ke teks
  penuh (detail/tooltip yang bisa dijangkau keyboard).

### 6.2 Splash dan login

- Splash tidak menahan: maks tampil 1200ms, berhenti seketika saat
  ketuk/Escape/tombol Lewati (44px), tidak tampil pada
  `prefers-reduced-motion`, sekali per sesi, dan layar login di bawahnya
  sudah bisa difokus/diisi begitu splash pergi — splash tidak pernah
  menghalangi input lebih lama dari itu. Video gagal/lambat >300ms →
  poster lalu pergi; tidak menunggu `ended` (timeout existing 5600ms
  adalah akar "splash menahan").
- Login tanpa chrome aplikasi sama sekali (§3.1, §4).

### 6.3 Hash, 404, dan state periode saat Back

- Hash tak dikenal → rute 404 (§4), **bukan** diam-diam Beranda; hash
  asal tetap di URL dan disebut di pesan agar bisa dilaporkan. Rute
  admin untuk non-admin → keadaan "Khusus Administrator" di shell,
  bukan lempar ke Beranda tanpa penjelasan.
- State periode (seg Beranda Hari/Minggu/Bulan; ekspor Laporan
  harian/bulanan + tanggal/bulan terpilih; seg status Riwayat) ditulis
  ke hash, mis. `#beranda?periode=bulan`, `#laporan?ekspor=bulanan&bulan=2026-12`.
  Back/Forward memulihkan periode + posisi gulir rute itu; `aria-pressed`
  dan isi mengikuti hash, bukan variabel yang reset. Deep-link dengan
  periode sah langsung membuka keadaan itu; nilai tak sah jatuh ke
  bawaan dan hash dibetulkan sekali (replace, bukan push).

## 7. Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| UI Designer (agency-agents/design) | Sistem desain dulu, token + komponen sebelum layar; WCAG AA bawaan; handoff terukur | Token §2 + kerangka §3 mendahului deskripsi rute §4; semua ukuran px eksplisit | Dokumen ini §2–§4; mockup `mockup/beranda-390.html` |
| ui-ux-pro-max | Prioritas: kontras 4,5:1, target ≥44px, bottom nav ≤5, back dapat diramalkan, tanpa gulir horizontal; pencarian `--design-system --density 8` = app-shell data-dense, hindari ornate | App-shell padat dipertahankan; back memulihkan periode (§6.3); saran palet/font generik ditolak demi brand owner (§2.1) | Output pencarian 13 Des 2026 (App Shell + Data-Dense Dashboard); §3.1, §6.3 |
| design-taste-frontend | Tepi kiri-kanan sama; tidak ada angka karangan; satu sistem tombol/kartu/radius; 320px tanpa overflow/bertumpuk; target 44px. (Aturan hero/satu-seksi-per-layar/foto pemasaran **tidak** diterapkan — ini dashboard internal, bukan situs perusahaan) | Tepi `main` sama semua rute; §5 menolak angka referensi; satu radius per tingkat sarang | §3.1, §5, §6.1; mockup frame 390 |
| hallmark | Lantai: warna/font lewat token; tanpa `transition:all`; `overflow-x:clip` bukan `hidden`/`100vw`; track `minmax(0,1fr)`; `focus-visible` seketika; reduced-motion; tanpa metrik karangan/eyebrow/emoji-ikon/kartu-dalam-kartu dekoratif | Semua masuk §2–§3.3; tile di dalam kartu adalah data bersarang fungsional dengan radius konsentris, bukan kartu dekoratif | §2.1, §2.3, §3.3, §5 |
| no-slop-ui | Warna proyek dulu; kartu radius terbatas + border 1px halus + bayangan maks tipis; tombol solid tanpa pill/gradasi; spacing 4/8/12/16/24/32; transisi 100–200ms; ikon 16–20 monokrom; tanpa glassmorphism/hero dashboard/badge tanpa data | Palet owner dipertahankan; pill hanya status/seg; badge hanya data nyata; radius kartu 24 adalah pengecualian sadar mengikuti rasa referensi owner + konsentris §2.2, dicatat di sini | §2.1–§2.3, §3.1 |
| better-layout | Grup dengan ruang, antar grup ≥2× dalam grup; satu aksi primer per tampilan, >3 sekunder ke menu; petunjuk konten tersembunyi (intip 16–32px); tidak terpotong di 320; kontrol berbeda dari konten; `scroll-padding` untuk chrome lengket | Gap dalam 8 / antar kartu 16 / antar grup sheet 24; primer tunggal per rute §4; intip 24px seg+tabel; pagehead membungkus §3.2 | §2.2, §3.2, §3.3, §4, §6.1 |
| better-ui | Radius luar = dalam + padding; bayangan=elevasi, border=struktur (+border transparan forced-colors); stroke ikon mengikuti bobot teks, satu library, `currentColor`; hover hanya pointer hover; `overscroll-behavior:contain` overlay | 24=12+12; `--field-border` untuk struktur isian; tabel stroke §2.3; hover `(hover:hover) and (pointer:fine)` | §2.2, §2.3, §3.3 |
| better-colors | Token peran, primitif tidak dipakai komponen; satu warna satu makna; isian warna tepat satu aksi primer; ukur pasangan yang dirender, jangan kira-kira; token hanya dalam perannya | Tabel peran §2.1 + kontras terhitung 17 pasangan terang/gelap; `--line`/`--gold` dilarang peran teks karena terukur gagal | §2.1 (angka hasil hitung WCAG dari hex token) |

Gerbang bukti Fase 4 (bukan klaim spec ini): screenshot 320/390/540/desktop
semua rute ditinjau penilai independen, probe overflow
(`scrollWidth ≤ clientWidth` tiap rute), Back memulihkan periode, hash acak
menampilkan 404, login tanpa bottom nav, splash ≤1200ms dan bisa dilewati.
Spec ini sendiri **belum** membuktikan implementasi apa pun — itu pekerjaan
Fase 4, dan fungsi Fase 1–2 tidak boleh rusak olehnya.
