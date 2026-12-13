# Spec Desain Beranda ESS — Padat Satu Layar

Status: siap implementasi frontend. Acuan: referensi owner
`209977_3_e246.png`, kritik Astra, implementasi sekarang di `main.go`
(Beranda + CSS). Batasan tetap: biru `#00268C`/emas, Bahasa Indonesia,
data nyata, PM/CM/WO tidak tampil, tombol tengah = Input cepat,
tema Terang/Gelap/Otomatis.

## 1. Diagnosis singkat

Referensi terasa berkelas bukan karena kartunya besar, melainkan karena
kepadatan informasinya tinggi: header ramping, 4 KPI sejajar, kartu
sparepart satu blok horizontal, 4 kotak utility sejajar rapat, lalu
peringatan ringkas. Ikonnya kecil, halus, satu keluarga, di dalam chip
pastel lembut membulat dengan warna senada per kategori.

Implementasi sekarang kalah di lima hal:

1. Feed vertikal panjang: sapaan, KPI, Ringkasan Management, Biaya
   Sparepart, Utility, Perlu perhatian, grafik 7 hari, Kalibrasi,
   Pengelolaan, Good Issue menunggu. Informasi inti tidak selesai di
   layar pertama.
2. Pengulangan: "Perlu perhatian" dan "Good Issue menunggu" mengulang
   KPI atas; Ringkasan Management mengulang sparepart/utility.
3. Semua judul biru tebal (`h1,h2,h3` = `--heading`), biru di ikon,
   badge, link, nav, segmented. Emas belum jadi aksen sistematis.
4. Radius dan bayangan generik: `--r-card:16px`, kartu di dalam kartu,
   chip pastel + shadow ditumpuk di semua seksi.
5. Bottom nav tinggi (tombol 52px, tengah 56px naik −18px, padding
   bawah konten 104px) dan menutupi konten; badge "Isian belum
   lengkap" terlalu menonjol; kotak utility sempit berisiko terpotong
   (detail WBP/LWBP, tren, label "Gas LPG").

Keputusan pokok: Beranda hanya berisi urutan di §3. Seksi lain pindah
ke halaman asalnya, bukan ditumpuk di Beranda.

## 2. Token

Semua warna/font lewat token `:root` dan blok tema gelap. Tidak ada
warna literal di luar blok token (kecuali SVG ring/sparkline yang
membaca token lewat JS seperti sekarang).

### 2.1 Warna terang

| Token | Nilai | Pakai |
|---|---|---|
| `--bg` | `#EFF3F9` | latar halaman |
| `--card` | `#FFFFFF` | kartu |
| `--field` | `#F7FAFD` | kotak utility/KPI di dalam kartu |
| `--ink` | `#14213D` | teks utama, judul seksi, angka utama |
| `--muted` | `#52657C` | label, meta, satuan |
| `--line` | `#D9E2EE` | border 1px |
| `--primary` | `#00268C` | aksi utama, nav aktif, ring, segmented terpilih |
| `--primary-dark` | `#001A63` | tekan/hover aksi utama |
| `--gold` | `#E9B44C` | aksen: garis sapaan, sparkline, ring avatar, indikator nav |
| `--gold-soft` | `#FBF0D3` | chip/badge emas lembut |
| `--gold-ink` | `#7A5510` | teks kecil di atas emas lembut |
| `--ok` / `--ok-soft` / `--ok-ink` | `#1E7A46` / `#E4F2E9` / `#14532F` | normal, selesai, tren turun |
| `--warn` / `--warn-soft` / `--warn-ink` | `#B7791F` / `#FBF3DC` / `#6B4A00` | belum lengkap, menunggu, mendekati batas, tren naik |
| `--bad` / `--bad-soft` / `--bad-ink` | `#B3261E` / `#FBECEA` / `#8F1D16` | hanya kritis: lewat batas/anggaran, perlu dicek |
| `--neutral-soft` | `#E8EEF7` | badge abu, status belum ada data |

Hierarki warna (wajib):

- Biru `#00268C` hanya untuk: sapaan utama, tombol Input tengah,
  nav/segmented aktif, ring sparepart, fokus keyboard. Bukan untuk
  judul seksi, label, ikon umum, badge, atau link.
- Judul seksi dan angka utama memakai `--ink` (biru sangat gelap),
  bukan biru brand. Ini yang menghilangkan kesan "semua biru".
- Emas adalah aksen sistematis, maksimal 4 titik per layar: garis
  24×3px di bawah sapaan, sparkline sparepart, ring avatar, indikator
  nav aktif. Emas tidak dipakai sebagai warna teks kecil di putih
  (kontras kurang); teksnya memakai `--gold-ink`.
- Merah hanya kritis. Tren utility naik memakai `--warn-ink` dengan
  ikon panah naik; merah hanya bila lewat batas. Tren turun hijau,
  tetap/tidak ada pembanding abu.
- Status selalu ikon + teks, tidak pernah warna saja.

### 2.2 Warna gelap

`--bg:#0B1220; --card:#131C2E; --field:#0F1828; --ink:#E8EEF7;
--muted:#A9B8CC; --line:#26334A; --primary:#2B4BC4` (isian),
teks/heading aksen `#9DB8F5`, `--gold:#E9B44C`,
`--gold-soft:#3A2F14; --gold-ink:#F2CE84`,
`--ok:#4CC38A; --ok-soft:#123527; --ok-ink:#8FE3B8`,
`--warn:#E3B341; --warn-soft:#3A2F14; --warn-ink:#F2CE84`,
`--bad:#FF8A80; --bad-soft:#3D1A17; --bad-ink:#FFB4AB`,
`--neutral-soft:#1B2740`. Chip pastel gelap di §6.2.
Otomatis mengikuti `prefers-color-scheme`; pilihan manual menang.

### 2.3 Tipografi

Dua keluarga saja: Space Grotesk untuk sapaan dan judul seksi,
Inter untuk isi dan angka (`font-variant-numeric: tabular-nums`).
JetBrains Mono tidak dipakai di Beranda.

| Peran | Ukuran/tinggi baris | Bobot |
|---|---|---|
| Sapaan | 20/24px | 700 |
| Judul seksi/kartu | 15/20px | 650 |
| Angka sparepart | 18/22px | 750 |
| Angka KPI | 19/22px | 750 |
| Angka utility | 17/20px | 750 |
| Satuan di samping angka | 10,5/14px | 600, `--muted` |
| Isi | 13,5/19px | 400–600 |
| Label KPI/utility | 11,5/14px | 600, `--muted` untuk KPI, `--ink` untuk utility |
| Meta/detail/tren | 10,5–11/14px | 500–600 |
| Badge | 11/14px | 600 |
| Label nav | 10,5/13px | 600 |

Tidak ada label huruf kapital berjarak (eyebrow). Semua label
sentence case. Teks terkecil 10,5px; tidak ada teks 9px demi muat.

### 2.4 Spacing, radius, bayangan, gerak

- Skala 4px: `--s-1:4; --s-2:8; --s-3:12; --s-4:16; --s-6:24`.
  Padding halaman 12px kiri/kanan (lebar isi 366px di 390px).
  Jarak antar seksi 8px. Padding kartu 12px, kartu utility 10px.
- Radius: kartu 12px, kotak dalam 10px, chip ikon 9px (32px → 10px),
  tombol/field 10px, badge dan segmented pill penuh, sheet 16px atas.
  Tidak ada radius 16–20px di kartu Beranda.
- Bayangan: kartu `0 1px 2px rgba(16,24,40,.04)` + border 1px
  `--line`. Kotak dalam tanpa bayangan. Bayangan besar hanya
  popover/sheet (`0 8px 24px rgba(16,24,40,.14)`).
- Gerak: transisi warna latar 120ms; keadaan tekan
  `transform: scale(.99)` 120ms pada KPI/kotak utility/baris
  peringatan; count-up angka utama sekali ≤400ms. Tidak ada
  `transition: all`, tidak menganimasikan width/height/top/left.
  `prefers-reduced-motion: reduce` mematikan semuanya.
- Fokus: `:focus-visible` outline 2px `--primary`, offset 2px,
  muncul seketika. Target sentuh minimum 44px (area sentuh boleh
  lebih besar dari visual).

## 3. Anggaran tinggi layar pertama (390×844)

Target: seluruh informasi inti terlihat tanpa scroll di 390×844,
termasuk bottom nav. Tinggi adalah target terukur (DOM), toleransi
±4px per seksi.

| Seksi | Tinggi |
|---|---:|
| Padding atas main | 8 |
| Topbar (sticky) | 48 |
| Jarak | 8 |
| Sapaan ringkas | 56 |
| Jarak | 8 |
| 4 KPI sejajar | 112 |
| Jarak | 8 |
| Kartu Biaya Sparepart | 164 |
| Jarak | 8 |
| Kartu Pemakaian Utility | 188 |
| Jarak | 8 |
| Peringatan ringkas (maks. 2 baris) | 120 |
| **Total konten** | **736** |
| Bottom nav (tanpa safe-area) | 56 |
| **Total** | **792 dari 844** |

Sisa ±52px untuk safe-area dan variasi font. Bila tidak ada
peringatan yang lolos aturan dedupe (§3.6), seksi peringatan hilang
dan layar berakhir sesudah utility — bukan diisi seksi lain.

Yang dihapus dari Beranda: Ringkasan Management, grafik Biaya
utility 7 hari, kartu Kalibrasi, kartu Pengelolaan, antrean Good
Issue menunggu, dan "Perlu perhatian" versi lama. Semuanya sudah
punya halaman sendiri (Laporan, Monitoring, Kalibrasi, Lainnya,
Riwayat Pemakaian). Beranda tidak mengulang isi halaman lain.

### 3.1 Topbar — 48px

Satu baris: tombol menu, logo mark 32×32, "ESS" 15px/600 di atas
"Plant Banjarmasin" 11px `--muted`, lalu cari, lonceng, avatar.
Semua tombol area sentuh 44×44, ikon visual 20px (§6). Avatar visual
32px, inisial 12px/700 `--ink` di `--neutral-soft`, ring emas 1,5px.
Badge hitung lonceng: lingkaran min. 16px, teks 10px/700; biru
`--primary` untuk hitungan biasa, merah hanya bila ada yang kritis.
Topbar sticky dengan latar `--bg` pekat dan border bawah 1px saat
scroll; tidak ada efek kaca.

### 3.2 Sapaan ringkas — 56px

- Baris 1 (22px): tanggal kiri, mis. "Sabtu, 13 Des 2026", 11,5px
  `--muted`; badge status kanan, tinggi 22px, padding 0 8px,
  radius pill, ikon 12px + teks 11px/600. Lengkap: "Operasional"
  hijau lembut + ikon centang. Belum lengkap: "Belum lengkap"
  kuning sangat lembut + ikon segitiga kecil — teks pendek, tidak
  tebal, tidak mendominasi (menggantikan "Isian belum lengkap").
- Baris 2 (24px): sapaan 20px/700 `--primary`, satu baris,
  terpotong ellipsis bila nama panjang: "Selamat sore, Alif".
  Garis aksen emas 24×3px, radius 2px, 3px di bawah sapaan.
  Tinggi persis: 22 + jarak 4 + 24 + jarak 3 + garis 3 = 56px.
- Tidak ada subjudul penjelasan. Keadaan hari ini dibaca dari KPI.
  Bila semua meter lengkap, badge hijau sudah menyatakannya.

### 3.3 Empat KPI sejajar — 112px

Grid 4 kolom, gap 6px, tiap kotak lebar 87px
((366 − 18) / 4), padding 8px, radius 10px, latar `--card`,
border 1px `--line`, tanpa bayangan. Seluruh kotak adalah tombol.

Anatomi vertikal, rata kiri, baseline antar kotak sejajar:

1. Chip ikon 28×28 radius 9px, ikon 16px (§6).
2. Label 11,5px/14, maks. 2 baris, tinggi tetap 28px:
   "Utility", "Good Issue", "Stok kosong", "POC".
3. Angka 19px/22, 750, `--ink`, tabular: "2/5", "1", "2", "—".
4. Sub 10,5px/14, satu baris, `--muted`, maks. 2 kata:
   "3 belum", "menunggu", "dari 4", "belum diisi".
   Teks lengkap di `aria-label`, mis. "Stok kosong, 2 dari 4 material".
5. Chevron 14px `--muted` di kanan bawah, sejajar baris sub.

Tinggi persis: padding 8 + chip 28 + label 28 + angka 22 +
sub 14 + padding 8 = 112px, tanpa margin antar baris
(ruang napas dari line-height).

Warna chip per KPI di §6.2. Angka "0" tetap ditampilkan (data
nyata), sub menjadi "lengkap"/"tidak ada antrean" dipendekkan
"lengkap"/"kosong" sesuai konteks, warna sub hijau hanya untuk
keadaan selesai. KPI tidak memakai tren persen; tren hanya di
utility dan sparepart.

### 3.4 Kartu Biaya Sparepart — 164px

Kartu radius 12px, padding 10px 12px, lebar isi 342px.

- Kepala (32px): chip solid 32×32 radius 10px latar `--primary`,
  ikon grafik 18px warna emas — satu-satunya chip solid di layar,
  jadi penanda brand. Judul "Biaya Sparepart" 15px/650 `--ink`;
  di bawahnya bulan 11px `--muted`: "Desember 2026". Kanan: badge
  status anggaran (§3.4.1), tinggi 24px, ikon 12px + teks 11px.
- Badan (72px): grid 3 kolom `118px 64px 128px`, gap 8px.
  - Kiri: label "Pengeluaran" 11px `--muted`; angka 18px/750
    `Rp18.500.000`; sub 10,5px `--muted` "dari Rp25.000.000".
  - Tengah: ring 64×64, stroke 7px, trek `--neutral-soft`,
    isi `--primary`; persen 15px/750 `--ink` di tengah, label
    "terpakai" 10,5px `--muted` di bawah persen hanya bila
    muat di ring 64px, jika tidak persen saja + `aria-label`.
    Warna isi ring: biru <85%, emas 85–100%, merah >100%.
  - Kanan: label "Sisa anggaran" 11px `--muted`; angka 16px/750
    `Rp6.500.000`; sub tren 10,5px "naik 12% dari bulan lalu"
    hanya bila data bulan lalu ada.
- Kaki (30px visual, area sentuh tautan 44px): sparkline 7 hari
  lebar ±150px tinggi 24px di kiri, garis emas 2px, titik akhir 3px, area isi
  emas 12% opacity; label kecil "7 hari terakhir" 10,5px
  `--muted` di atas sparkline digabung satu baris dengan kaki.
  Kanan: tautan "Lihat detail" 12,5px/600 `--ink` + chevron 14px
  gap 4px (bukan panah menempel teks). Menunggu persetujuan tampil
  sebagai teks 10,5px `--warn-ink` di kaki kiri bila ada:
  "1 menunggu, Rp150.000" — bukan badge kedua.

Total persis: padding 10 + kepala 32 + jarak 6 + badan 72 +
jarak 4 + kaki 30 + padding 10 = 164px.

#### 3.4.1 Data anggaran (wajib, tidak boleh dikarang)

Sisa anggaran dan persen terpakai hanya sah bila ada anggaran
bulanan sparepart dari backend/pengaturan. Saat ini `main.go`
menghitung persen dari disetujui/(disetujui+menunggu) — itu bukan
anggaran dan tidak boleh dilabeli sisa anggaran.

- Bila anggaran tersedia: tampil persis anatomi di atas. Badge:
  "Dalam anggaran" hijau (<85%), "Mendekati batas" kuning
  (85–100%), "Lewat anggaran" merah (>100%).
- Bila anggaran belum diatur: tinggi kartu sama; kolom kanan
  menjadi label "Menunggu persetujuan" + angka menunggu; ring
  menampilkan persen disetujui dari total permintaan dengan label
  "disetujui"; badge abu "Anggaran belum diatur". Tidak ada angka
  sisa/persen anggaran karangan.
- Sparkline hanya dari Good Issue disetujui 7 hari nyata. Kurang
  dari 2 titik bernilai: sparkline diganti teks 10,5px `--muted`
  "Belum ada pengeluaran 7 hari terakhir", tinggi kaki tetap.

### 3.5 Kartu Pemakaian Utility — 188px

Kartu radius 12px, padding 10px, lebar isi 346px.

- Kepala (44px area sentuh): ikon batang 18px `--ink` + judul
  "Pemakaian Utility" 15px/650 di kiri. Kanan segmented periode:
  latar `--neutral-soft`, radius pill, padding 3px, tombol
  visual "Hari / Minggu / Bulan" 11,5px/600, tinggi visual
  30px, padding 0 10px; terpilih latar `--primary` teks putih.
  Label penuh "Hari ini / Minggu ini / Bulan ini" di
  `aria-label` tiap tombol. Satu baris wajib di 390px: judul
  ±159px, segmented ±160px, total di bawah lebar isi 346px.
  Subjudul "Listrik, air, gas, dan solar" dihapus (kotaknya sudah
  menyatakan itu).
- Empat kotak sejajar rapat: grid 4 kolom gap 6px, tiap kotak
  lebar 82px ((346 − 18) / 4), tinggi 118px, padding 8px 7px,
  radius 10px, latar `--field`, border 1px `--line`, tanpa
  bayangan. Seluruh kotak tombol ke Monitoring.
- Kaki: tidak ada baris "Lihat semua utility" terpisah. Chevron di
  tiap kotak + segmented sudah cukup; tautan semua utility ada di
  Monitoring. Ini menghemat ±36px dibanding sekarang.

Anatomi kotak utility (tinggi tetap 118px, baseline sejajar):

1. Chip ikon 28×28 radius 9px, ikon 16px berwarna senada (§6.2).
2. Label 12px/15, 600, `--ink`, satu baris: "Listrik", "Air PDAM",
   "Gas LPG", "Solar". Tidak terpotong di lebar isi 68px.
3. Angka 17px/20, 750, tabular, satuan 10,5px `--muted` baseline:
   `2.480 kWh`, `186 m³`, `412 kg`, `1.240 L`. Angka ≥6 karakter
   (mis. `12.480`) turun ke 15px lewat kelas `.padat`; satuan
   tidak pernah pindah baris.
4. Detail satu baris 10,5px/13 `--muted`, tinggi tetap 13px,
   `white-space: nowrap`:
   - Listrik: `W 1.520, L 960` (W = WBP, L = LWBP; bentuk penuh
     "WBP 1.520 kWh, LWBP 960 kWh" di `aria-label` dan di
     Monitoring). Bentuk penuh tidak muat satu baris di 68px pada
     10,5px, dan mengecilkan font di bawah 10,5px dilarang.
   - Gas LPG: `8,7 Mmbtu`. Air PDAM dan Solar: kosong (baris
     tetap diruang agar tren sejajar), kecuali belum diisi.
5. Tren satu baris 10,5px/13 di dasar kotak (`margin-top:auto`),
   ikon panah 11px + persen 600 + pembanding `--muted`:
   `↓ 2,5% kemarin`, `↑ 1,2% kemarin`, `— 0% kemarin`.
   Periode minggu/bulan: pembanding menjadi "minggu lalu"/
   "bulan lalu" hanya di `aria-label`; visual cukup persen agar
   tidak terpotong. Warna: turun hijau, naik `--warn-ink`,
   tetap/tanpa pembanding abu. Chevron 13px `--muted` di kanan
   baris tren.
6. Belum diisi: angka "—" `--muted`, detail "Belum diisi"
   `--warn-ink` 600, tren disembunyikan, latar kotak tetap
   `--field` (bukan kuning penuh seperti `.ubox.miss` sekarang).
   Lewat batas: detail "Lewat batas" merah + angka tetap `--ink`.

### 3.6 Peringatan ringkas — maks. 120px, anti-pengulangan

Judul "Peringatan" 15px/650 + hitungan kecil `--muted`, tautan
"Lihat semua" kanan, baris kepala 28px. Maks. 2 baris data,
tiap baris min. 44px, jarak kepala ke baris 4px
(28 + 4 + 44 + 44 = 120px):
chip 30×30, judul 13px/600 `--ink` satu baris ellipsis, meta
11px `--muted` satu baris, chevron 14px. Pemisah border atas 1px,
tanpa kartu di dalam kartu.

Aturan dedupe (inti perbaikan Astra): peringatan yang sudah
terwakili KPI/kartu atas tidak diulang. Meter belum diisi, Good
Issue menunggu, dan stok kosong cukup di KPI. Yang boleh tampil
di sini hanya yang belum terwakili: pemakaian perlu dicek
(SUSPECT), lewat batas harian, kalibrasi jatuh tempo ≤7 hari,
anggaran sparepart lewat. Urut kritis dulu. Tidak ada yang lolos:
seksi hilang seluruhnya. Hitungan lonceng tetap total semua
peringatan, bukan hanya yang tampil.

### 3.7 Bottom nav — 56px + safe-area

Grid 5 kolom: Beranda, Monitoring, Input, Peringatan, Lainnya.
Tinggi 56px + `env(safe-area-inset-bottom)`, latar `--card`,
border atas 1px `--line`, bayangan `0 -1px 8px rgba(16,24,40,.04)`.
Item biasa: ikon 20px, label 10,5px, gap 2px, area sentuh penuh
satu kolom. Aktif: ikon+label `--primary`, indikator emas 16×2px
radius 1px di atas label; tidak ada latar pill biru muda.
Tidak aktif: `--muted`. Badge Peringatan sama seperti lonceng.

Tombol Input tengah dikecilkan: lingkaran 48×48 (dari 56px),
naik −10px (dari −18px), latar `--primary`, ikon plus 22px putih
stroke 2,25, ring pemisah 3px warna `--card`, bayangan
`0 4px 10px rgba(0,38,140,.28)`, label "Input" 10,5px/600 di
bawah lingkaran sejajar label lain. Padding bawah konten
72px + safe-area agar tidak ada isi tertutup nav.

## 4. Keadaan data

- Memuat: skeleton abu `--neutral-soft` dengan tinggi persis tiap
  seksi §3, tanpa geser layout. Denyut opacity saja, mati di
  reduced-motion.
- Kosong: angka "—", label tetap, sub menyatakan keadaan
  ("belum diisi", "tidak ada data"). Tidak ada angka contoh.
- Galat muat: satu pesan di bawah sapaan, 13px, latar
  `--bad-soft` teks `--bad-ink`, tombol "Coba lagi". Seksi tidak
  dirender setengah jadi.
- Nama pengguna panjang, angka besar, label terpanjang wajib diuji
  (§8) — ellipsis hanya pada sapaan dan judul peringatan, tidak
  pernah pada angka/label utility.

## 5. Kamus istilah dan format angka

Istilah UI (satu bentuk untuk satu makna, di semua halaman):

| Pakai | Jangan |
|---|---|
| Beranda, Monitoring, Peringatan, Lainnya | Home, Dashboard, Alerts, More |
| Pemakaian Utility | Utility Consumption, Konsumsi Utility |
| Biaya Sparepart, Pengeluaran, Sisa anggaran | Sparepart Cost, Actual Spending |
| Dalam anggaran, Mendekati batas, Lewat anggaran | Within Budget |
| Menunggu persetujuan, Disetujui, Ditolak | Pending, Approved (di UI) |
| Stok kosong, Stok menipis | Low Stock |
| Belum diisi, Belum lengkap, Operasional | Isian belum lengkap |
| Perlu dicek, Lewat batas | Suspect, Over limit |
| Hari ini, Minggu ini, Bulan ini | Today, This Week |
| Lihat detail, Lihat semua, Input cepat | View Details, Quick Input |
| Good Issue, POC, WBP, LWBP, Mmbtu | dipertahankan (istilah repo/plant) |

Format:

- Angka `id-ID`: ribuan titik, desimal koma. `2.480`, `8,7`,
  `2,5%`. Persen maks. 1 desimal.
- Rupiah tanpa spasi dan tanpa desimal: `Rp18.500.000`. Bentuk
  ringkas hanya di label sempit/tooltip: `Rp18,5 jt`, `Rp300 rb`.
- Satuan kecil sesudah angka: `kWh`, `m³`, `kg`, `L` (aria:
  "Liter"), `pcs`. Gas selalu kg sebagai angka utama, Mmbtu
  sebagai detail.
- Tanggal: `Sabtu, 13 Des 2026`; bulan kartu `Desember 2026`.
- Tren: panah ikon + persen + pembanding, mis. `↓ 2,5% kemarin`.
  Tidak ada tanda `+`/`−` ganda dengan panah.

## 6. Sistem ikon sekelas referensi

Arahan owner 13 Des 08:32: ikon referensi terlihat berkelas,
implementasi sekarang tidak. Penyebabnya: ikon gambar tangan
stroke 2px tidak seragam, ukuran chip/ikon berubah-ubah, warna
chip acak (biru/emas/hijau/merah tanpa kategori). Sistem berikut
wajib untuk KPI, utility, sparepart, peringatan, nav, sheet
Lainnya, dan semua halaman.

### 6.1 Keluarga dan goresan

- Satu keluarga: Lucide (ISC), path inline SVG di satu registry
  ikon, tanpa CDN dan tanpa font ikon. Ganti path gambar tangan
  sekarang dengan path Lucide persis.
- `viewBox="0 0 24 24"`, `fill="none"`, `stroke="currentColor"`,
  `stroke-linecap="round"`, `stroke-linejoin="round"`.
- Stroke-width: 1,75 pada ikon 18–20px; 1,9 pada ikon 16px;
  2 pada chevron 13–14px; 2,25 khusus plus tombol Input.
  Tidak ada stroke di atas 2,25 di mana pun.
- Ukuran ditetapkan CSS per peran, bukan atribut per SVG:
  chip KPI/utility 28px → ikon 16px; chip sparepart/sheet 32px →
  ikon 18px; chip peringatan 30px → ikon 16px; judul seksi ikon
  18px tanpa chip; topbar/nav 20px tanpa chip; badge 12px;
  chevron 13–14px; panah tren 11px.
- Ikon selalu `aria-hidden="true"`; makna dibawa label teks atau
  `aria-label` tombolnya.

### 6.2 Chip pastel per kategori

Chip: radius 9px (28–30px) atau 10px (32px), tanpa border, tanpa
bayangan, tanpa gradien. Warna ikon senada, lebih gelap dari
latar chip. Kategori yang sama selalu warna yang sama di semua
halaman; warna tidak dipilih per layar.

| Kategori | Terang: latar / ikon | Gelap: latar / ikon |
|---|---|---|
| Listrik | `#FFF4D6` / `#B7791F` | `#3A2F14` / `#F2CE84` |
| Air PDAM | `#E1F0FB` / `#1D6FB8` | `#14304A` / `#6FB3E8` |
| Gas LPG | `#FDECE4` / `#B44A22` | `#3D2117` / `#F0A37E` |
| Solar | `#E4F2E9` / `#1E7A46` | `#123527` / `#4CC38A` |
| KPI Utility | `#E0F2EC` / `#0F766E` | `#10332E` / `#5EC8B8` |
| Good Issue/menunggu | `#FFF1DE` / `#B45309` | `#3A2A14` / `#F2B25C` |
| Stok | `#E3E9FA` / `#00268C` | `#1D2C52` / `#9DB8F5` |
| POC | `#EEE9FB` / `#6D4AC8` | `#2A2145` / `#B7A6F0` |
| Biaya Sparepart | solid `#00268C` / emas `#E9B44C` | solid `#1D3796` / emas `#E9B44C` |
| Peringatan kuning | `#FBF3DC` / `#B7791F` | `#3A2F14` / `#E3B341` |
| Kritis | `#FBECEA` / `#B3261E` | `#3D1A17` / `#FF8A80` |
| Selesai/normal | `#E4F2E9` / `#1E7A46` | `#123527` / `#4CC38A` |
| Kalibrasi | `#EEE9FB` / `#6D4AC8` | `#2A2145` / `#B7A6F0` |
| Netral/sistem | `#E8EEF7` / `#475569` | `#1B2740` / `#A9B8CC` |

Di luar chip (nav, topbar, judul seksi) ikon monokrom:
`--muted` tidak aktif, `--primary` aktif, `--ink` judul.

### 6.3 Daftar ikon per elemen (nama Lucide)

| Elemen | Ikon |
|---|---|
| Menu, cari, lonceng, avatar chevron | `menu`, `search`, `bell`, `chevron-down` |
| KPI Utility / Good Issue / Stok kosong / POC | `gauge`, `clipboard-check`, `package`, `factory` |
| Biaya Sparepart | `chart-column` |
| Listrik / Air PDAM / Gas LPG / Solar | `zap`, `droplets`, `flame`, `fuel` |
| Judul Pemakaian Utility | `chart-column` |
| Peringatan: perlu dicek / lewat batas / kalibrasi / selesai | `triangle-alert`, `octagon-alert`, `calendar-clock`, `circle-check` |
| Badge Operasional / Belum lengkap / anggaran | `circle-check`, `triangle-alert`, `circle-check`/`triangle-alert`/`octagon-alert` |
| Nav: Beranda / Monitoring / Input / Peringatan / Lainnya | `house`, `gauge`, `plus`, `bell`, `ellipsis` |
| Chevron, panah tren | `chevron-right`, `arrow-up`, `arrow-down`, `minus` |
| Sheet Lainnya: Beranda, Monitoring, Laporan, Peringatan | `house`, `gauge`, `file-chart-column`, `bell` |
| Sheet: Input Utility, Riwayat Utility | `clipboard-pen`, `history` |
| Sheet: Stok, Input Stok, Pemakaian, Riwayat Pemakaian | `package`, `package-plus`, `package-open`, `history` |
| Sheet: POC, Kalibrasi | `factory`, `calendar-check` |
| Sheet: Pengguna, Import data, Pengaturan, Catatan perubahan | `users`, `upload`, `sliders-horizontal`, `scroll-text` |
| Input cepat: utility, sparepart | `zap`, `package-open` |
| Halaman lain: kepala halaman, seksi form, kosong | ikon modul yang sama, chip 32px; kosong `inbox` netral |

Satu ikon satu makna: `history` hanya riwayat, `package` hanya
stok, `gauge` hanya monitoring/utility. Ikon modul di sheet,
kepala halaman, dan KPI harus sama persis.

### 6.4 Larangan ikon

- Emoji sebagai ikon; ikon isi (filled) kecuali titik badge;
  campuran keluarga ikon; path gambar tangan baru.
- Stroke kasar >2,25; ikon kartu >20px; chip >32px di Beranda.
- Chip bergradien, berbayang, berborder, atau warna acak di luar
  tabel §6.2; ikon berwarna tanpa chip di dalam kartu.
- Ikon dekoratif tanpa label; tombol ikon-saja tanpa `aria-label`;
  ikon yang maknanya berubah antar halaman.

## 7. Pemetaan skill → aturan → keputusan

| Sumber | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| Agency UI Designer | Token dulu, hierarki tipografi/warna, WCAG AA, target sentuh 44px, handoff terukur | §2 token lengkap; §3 anggaran tinggi px per seksi; kontras teks kecil memakai varian `-ink`; area sentuh 44px walau visual lebih kecil |
| Agency UX Architect | Fondasi CSS variabel, tema terang/gelap/sistem, hierarki informasi, mobile-first | Token tema §2.1–2.2; urutan Beranda §3 satu layar; dedupe peringatan §3.6; nav §3.7 |
| Hallmark | Semua warna/font lewat token; tanpa `transition: all`; fokus terlihat; reduced-motion; tanpa metrik karangan; label sentence case tanpa eyebrow; tanpa panah menempel tautan; `overflow-x: clip` | §2, §2.4, §3.4.1 (anggaran tidak dikarang), §5 kamus, "Lihat detail" + chevron terpisah |
| No Slop UI | Radius kartu 8–12px; bayangan maks. `0 2px 8px rgba(0,0,0,.08)`; spacing 4/8/12/16/24; ikon 16–20px; tanpa gradien/glass/pill di mana-mana; warna proyek yang ada dulu | Radius 12/10/9px §2.4; bayangan kartu nyaris nol; palet owner dipertahankan; pill hanya badge/segmented. Pengecualian sadar: chip pastel ikon karena arahan owner + referensi, dibatasi §6.2 tanpa bayangan/gradien |
| Bahasa Indonesia | Istilah repo-natural, hindari kalke, format angka/tanggal Indonesia, kalimat lugas | §5 kamus + format `id-ID`; Good Issue/POC/WBP/LWBP dipertahankan; label Inggris referensi diterjemahkan |
| Referensi owner | 4 KPI sejajar, sparepart horizontal ring+sparkline, 4 utility rapat ikon kecil + tren, peringatan ringkas, ikon berkelas chip pastel | §3.3–3.6, §6. Warna teal referensi diganti biru/emas owner; Maintenance/PM/WO referensi tidak ditampilkan |
| Kritik Astra | Satu layar pertama; hapus pengulangan; biru dibatasi; emas sistematis; merah hanya kritis; radius lebih kecil; nav lebih rendah; badge tidak menonjol; kotak utility anti-potong | §3 anggaran 792/844; §3.6 dedupe; §2.1 hierarki warna; §2.4 radius; §3.7 nav 56px + Input 48px; §3.2 badge pendek; §3.5 detail/tren satu baris terukur |

## 8. Kriteria terima (QA)

1. Screenshot 390×844 terang dan gelap berdampingan dengan
   referensi owner; Luna melihat sendiri sebelum dinyatakan selesai.
2. Ukur DOM: tiap seksi §3 dalam toleransi ±4px; total konten +
   nav ≤ 820px; tidak ada scroll horizontal; tidak ada isi
   tertutup bottom nav.
3. Uji data terpanjang: nama pengguna panjang, `Rp125.000.000`,
   listrik `12.480 kWh` dengan WBP/LWBP 4 digit, tren dua digit.
   Tidak ada angka/label utility terpotong atau pindah baris.
4. Uji keadaan: semua lengkap, sebagian belum diisi, anggaran
   belum diatur, anggaran lewat, tidak ada peringatan lolos
   dedupe, data kosong, galat muat. Tinggi seksi tidak meloncat.
5. PM/CM/WO, Ringkasan Management, antrean Good Issue, dan grafik
   7 hari tidak ada di Beranda. Peringatan tidak mengulang KPI.
6. Ikon: semua dari registry Lucide §6.3, stroke dan ukuran §6.1,
   warna chip §6.2, konsisten di Beranda, nav, sheet Lainnya,
   dan kepala halaman lain.
7. Tema Terang/Gelap/Otomatis benar; kontras teks ≥4,5:1
   (teks besar ≥3:1); fokus keyboard terlihat; reduced-motion
   mematikan count-up dan transisi.
8. Fungsi nyata: KPI, kotak utility, Lihat detail, segmented
   periode, Input tengah, lonceng, dan nav semua bekerja ke
   tujuan yang benar dengan data nyata.
