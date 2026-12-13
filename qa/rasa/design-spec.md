# ESS — Spec Rasa: menangkap ketenangan referensi owner

**Untuk:** implementasi UI ESS v1.4.1 (`main.go`, `const htmlPage`) — spec ini tidak mengubah kode.
**Referensi rasa:** `~/workspace/user/files/209977_3_e246.png` (dilihat penuh).
**Bukti keadaan sekarang:** `qa/detail/berdampingan-referensi.png` (dilihat) + CSS/JS di `main.go` (baris dikutip di bawah).
**Viewport acuan:** 390px. Semua angka px adalah CSS px pada 390px kecuali disebut lain.

## 0. Satu kalimat arah

**Tenang karena hierarki, bukan karena kecil.** Referensi terasa premium bukan karena
warnanya (teal-nya tidak kita ambil), melainkan karena: ruang putih mendominasi, angka
adalah satu-satunya suara keras, label berbisik dengan berat reguler, warna hanya hidup
di chip pastel kecil, dan setiap kartu punya napas internal yang lega. Implementasi
sekarang melakukan kebalikannya demi muat satu layar: semua diperkecil (12,5–17px),
semua ditebalkan (600–700), semua dirapatkan (gap 4–8px, padding 6–12px) — hasilnya
padat dan gelisah, bukan tenang. Spec ini membalik tiga keputusan itu: **angka naik,
label turun beratnya, ruang naik** — dan menerima konsekuensinya: Beranda boleh
sedikit lebih panjang dari satu layar. Scroll pendek yang tenang mengalahkan satu
layar yang sesak.

Yang **tidak** diambil dari referensi: palet teal, foto pabrik di hero, emoji tangan,
angka contohnya, dan skala absolutnya (sapaan ±28px di referensi justru yang owner
tolak). Yang diambil: proporsi dan ritmenya.

---

## 1. Analisis rasa referensi vs implementasi sekarang

### 1.1 Dari mana rasa tenang referensi datang (terukur dari gambar)

Referensi 941×1671px; dibaca sebagai layar ±430 CSS px (skala ±2,2×). Nilai di bawah
adalah hasil bagi skala itu, dibulatkan — cukup untuk proporsi, bukan untuk ditiru persis.

| Aspek | Referensi (proporsi) | Sekarang (main.go) | Akibat rasa sekarang |
|---|---|---|---|
| Latar halaman | Putih kehijauan sangat pucat, hampir putih; kartu putih dibedakan bayangan lembut, **tanpa garis tepi terlihat** | `--bg:#EFF3F9` biru-abu cukup jenuh (baris 708), kartu putih + `border:1px solid var(--line)` + shadow sekaligus (`.card`, 832) | Latar "berwarna" melawan kartu; definisi ganda (border+shadow) terasa keras/teknis |
| Gutter halaman | ±20px | 12px (`main{padding:8px 12px…}`, 824) | Isi menempel tepi layar |
| Jarak antarblok | ±20–24px, konsisten | 8px di Beranda (`.screen[data-screen="beranda"]{gap:8px}`, 827) | Blok-blok bertumpuk tanpa jeda napas |
| Padding kartu besar | ±20–24px semua sisi | 12px; kartu biaya & peringatan 10×12px (1076, 1100); utility 10px (872) | Teks mepet tepi — keluhan owner yang terlihat di berdampingan |
| Padding kotak dalam (KPI/utility) | ±16px, label 2 baris dibiarkan | KPI 7×6px (1047), utility 7px (858), label `nowrap`+ellipsis (1071, 859) | "W1.520 L960" dan "1 permintaan persetujuan" terjepit; teks dipotong, bukan diberi ruang |
| Radius kartu / kotak dalam | ±20–24px / ±16px, satu bahasa lengkung besar | 12px / 10px (`--r-card/--r-inner`, 717) | Terasa kotak administratif, bukan clay lembut |
| Bayangan | Difus, lebar, sangat tipis: setara `0 10px 30px rgba(…,.07)` | `0 1px 2px rgba(16,24,40,.04)` (832) — praktis tidak ada, diganti border | Kartu tidak "mengambang"; permukaan datar dan ramai garis |
| Chip ikon | ±40px, radius ±12px, pastel sangat muda, ikon ±22px berwarna kategori | 24px, radius 8px, ikon 16px (1050–1051) | Chip terlalu kecil untuk jadi jangkar warna; warna kategori jadi bintik |
| Sapaan | ±28px/600 tinta gelap, di bawahnya kalimat penjelas 15px muted — besar tapi **satu-satunya** teks besar di hero, angka KPI ±30px menandinginya | 17px/650 **biru** `#00268C` Space Grotesk (1042), sementara judul blok hanya 14px (833) dan angka KPI 16px (1072) | Sapaan jadi elemen paling keras di layar padahal isinya paling tidak penting — persis keluhan owner "masih terlalu besar" |
| Judul blok | ±19px/600 tinta | 14px/650 (833, 876, 1079, 1102) | Judul blok kalah dari sapaan; hierarki terbalik |
| Angka KPI / utility / biaya | ±30 / ±26 / ±24px, berat ±600, tinta | 16 / 15 / 15px, berat 700 (1072, 860, 1085) | Angka — alasan orang membuka Beranda — tidak punya kehadiran; ditebalkan untuk mengompensasi kecilnya |
| Label | 13–14px, berat **400–500**, muted | 12,5px, berat **600**, muted (1071, 859, 1084) | Semua label berteriak pelan; tidak ada yang berbisik, jadi tidak ada hierarki |
| Catatan/tren | 12,5–13px, panah + persen berwarna, "vs yesterday" muted reguler | 12,5px/600, **naik dan turun sama-sama merah** (`.utrend.up,.utrend.down{color:var(--trend-red)}`, 870) | Turun 3,1% yang kabar baik tampil semerah kenaikan; layar terasa penuh alarm |
| Chevron | Lingkaran abu sangat muda ±24px, chevron kecil muted di dalamnya | Chevron telanjang 14px di pojok (1075) | Isyarat "bisa diketuk" lemah dan tidak konsisten posisinya |
| Ritme vertikal dalam kartu | Label→angka ±10px, angka→catatan ±8px; tinggi baris longgar (lh ±1,35–1,45) | Baris dikunci `grid-template-rows:24px 14px 19px 14px;row-gap:2px` (1047) dan utility 5 baris terkunci (858) | Teks dijejali ke rel tetap; tidak ada ruang antarbaris untuk bernapas |
| Keseimbangan warna | ±75% putih/pucat, ±20% tinta+muted, ±5% warna kategori di chip & tren | Biru muncul di sapaan, seg terpilih, ring, ikon solid, badge, FAB, avatar ring emas, sparkline emas — banyak titik keras | Warna tidak lagi menandai apa-apa karena ada di mana-mana |

### 1.2 Diagnosis

Tiga akar, urut dampak:

1. **Kompresi demi satu layar.** Gap 8, padding 6–12, baris terkunci, `nowrap` di mana-mana.
   Referensi justru boros ruang secara terencana; ketenangannya *adalah* ruang itu.
2. **Hierarki terbalik.** Sapaan (17px biru display) > judul blok (14px) ≈ angka (15–16px).
   Di referensi urutannya: angka ≥ sapaan > judul blok > label. Owner merasakan ini
   sebagai "sapaan terlalu besar" — obatnya bukan hanya mengecilkan sapaan, tapi
   menaikkan angka dan judul blok melewatinya.
3. **Berat font dipakai sebagai pengganti ukuran.** Karena semua kecil, semua dibuat
   600–700. Referensi memakai kontras ukuran + berat reguler untuk label. Selama label
   600, layar tidak akan pernah tenang berapa pun ukurannya.

Keputusan yang dipertahankan dari sekarang (sudah benar, jangan diutak-atik):
token warna terpusat di `:root` + blok gelap (708–766), `overflow-x:clip` (786),
`:focus-visible` (800), `prefers-reduced-motion` (803), tabular-nums (787, 802),
target sentuh 44px, ikon garis satu keluarga di `ICON2` (1767–1804), dan kejujuran
data ring (komentarnya di `renderCost` — yang salah hanya bahasa visualnya, §5.2).

---

## 2. Skala tipografi baru — hierarki tenang premium

### 2.1 Aturan

- **Dua keluarga saja.** Inter untuk semua teks antarmuka termasuk sapaan dan judul blok.
  Space Grotesk **hanya** untuk angka besar (KPI, utility, biaya, ring) dan wordmark logo —
  di situlah karakter display-nya bekerja; di sapaan ia membuat sapaan terasa seperti judul
  poster. JetBrains Mono hanya untuk kode material/angka meter mentah di tabel & form,
  tidak di Beranda.
- **Sapaan turun kelas:** dari "judul" menjadi "label sambutan". 16px/600 tinta, Inter.
  Ia harus kalah dari setiap angka di layar dan setara judul blok.
- **Label tidak pernah 600 lagi.** Label 500, catatan 400–500. Berat 700 hanya untuk
  angka ring dan badge hitungan kecil. Tidak ada 800 di Beranda.
- **Tidak ada huruf kapital ber-tracking** (eyebrow) di mana pun; label sentence case.
- Angka selalu `tabular-nums`, `letter-spacing:-0.01em` pada ≥18px, 0 di bawahnya.
- Satuan (kWh, m³, kg, L, pcs) satu tingkat di bawah angkanya, 12px/500 muted,
  baseline sama — bukan superscript, bukan seukuran angka.

### 2.2 Tabel skala (390px)

| Peran | Ukuran/line-height | Berat | Warna | Font | Sekarang → perubahan |
|---|---|---|---|---|---|
| Tanggal di hero | 13/18px | 500 | muted | Inter | 12,5/15 500 → naik sedikit, lh lega |
| **Sapaan "Selamat pagi, Alif"** | **16/22px** | **600** | **ink** (bukan biru) | **Inter** (bukan Space Grotesk) | 17/21 650 biru display → **turun ukuran, turun berat, lepas biru, lepas display** |
| Kalimat pendamping hero (opsional, §2.3) | 14/20px | 400 | muted | Inter | belum ada |
| Judul blok ("Biaya Sparepart", "Pemakaian Utility", "Peringatan") | 16/22px | 600 | ink | Inter | 14/18 650 → naik melewati sapaan secara peran |
| Subjudul blok (bulan, keterangan) | 13/18px | 400 | muted | Inter | 12,5/14 → lh lega |
| Angka KPI | 22/26px | 600 | ink | Space Grotesk | 16/19 700 → **naik 6px, turun berat** |
| Label KPI | 12,5/16px, maks 2 baris | 500 | muted | Inter | 12,5/14 600 nowrap → turun berat, boleh membungkus |
| Catatan KPI ("lengkap", "antrean", "dari 4") | 12,5/16px | 500 | muted (merah hanya bila buruk, §4) | Inter | 12,5/14 600 |
| Angka biaya sparepart | 19/24px | 600 | ink | Space Grotesk | 15/18 700 |
| Label kolom biaya ("Disetujui", "Menunggu") | 12,5/16px | 500 | muted | Inter | 12,5/14 600 |
| Catatan kolom biaya | 12,5/17px, maks 2 baris | 400 | muted | Inter | 12,5/14 nowrap tersirat |
| Angka ring (persen) | 15/18px | 700 | ink | Space Grotesk | 13px/700 di SVG → naik seiring ring membesar (§5.2) |
| Keterangan ring | 12/15px, 2 baris tengah | 500 | muted | Inter | belum ada — ini kunci §5.2 |
| Angka utility | 18/22px | 600 | ink | Space Grotesk | 15/18 700 (14 bila padat) |
| Nama utility ("Listrik", "Air PDAM") | 13/17px | 600 | ink | Inter | 12,5/15 600 → naik, tetap satu-satunya label 600 karena ia nama, bukan keterangan |
| Detail utility (WBP/LWBP, Mmbtu) | 12,5/16px, maks 2 baris | 500 | muted | Inter | 12,5/14 600 nowrap "W1.520 L960" |
| Tren utility | 12,5/16px | 600 pada persen saja | semantik (§4) | Inter | 12,5/14 600 semua merah |
| Judul baris peringatan | 14/19px | 600 | ink | Inter | 13/16 600 |
| Meta peringatan | 13/18px | 400 | muted | Inter | 12,5/15 |
| Tautan "Lihat detail/semua" | 13/18px | 600 | biru `--primary` | Inter | 12,5px ink → biru karena ia aksi (§4) |
| Label navigasi bawah | 12/15px | 500; aktif 600 | muted; aktif ink | Inter | 12,5/15 600 semua |
| Tubuh teks umum / isi sheet / baris daftar | 14/21px | 400; judul baris 600 | ink | Inter | 14px lh 1,45 — pertahankan, lh eksplisit 21px |
| Label form | 13/18px | 600 | ink | Inter | 13px 600 — pertahankan |
| Bantuan/catatan form, kosong, keterangan grafik | 13/19px | 400 | muted | Inter | 13px — pertahankan |
| Isi input | 16/24px | 400 | ink | Inter | 16px — pertahankan (anti-zoom iOS) |
| Pill/badge status | 12,5/16px | 600 | ink kategori | Inter | 12,5px 600 — pertahankan |
| Judul halaman (Monitoring, Laporan, …) | 20/26px | 600 | ink | Inter | `--t-page:17px` → naik; halaman dalam boleh lebih tegas dari sapaan Beranda |
| Judul sheet | 16/22px | 600 | ink | Inter | 14px → naik setara judul blok |

Token baru menggantikan `--t-*` sekarang (716):

```css
--t-label:12.5px;  /* label & catatan kecil — lantai, tidak ada teks di bawah ini kecuali badge hitungan */
--t-note:13px;     /* catatan, meta, subjudul */
--t-body:14px;     /* tubuh — lantai isi */
--t-block:16px;    /* judul blok, sapaan, judul sheet */
--t-page:20px;     /* judul halaman dalam */
--t-num-util:18px; --t-num-cost:19px; --t-num-kpi:22px;
```

Badge hitungan (dot notifikasi) boleh 11px/700 karena ia angka di dalam lingkaran,
bukan teks yang dibaca sebagai kalimat. Selain itu **tidak ada teks <12px di produk**.

### 2.3 Hero Beranda — susunan baru

```
Minggu, 13 Des 2026                    [● Operasional]
Selamat pagi, Alif
```

- Tanggal 13/18 500 muted, pill Operasional sejajar tanggal (sekarang sudah begitu).
- Sapaan 16/22 600 ink, margin atas 2px. Tanpa emoji, tanpa kalimat pendamping —
  referensi punya "Here's what's happening…", tapi di ESS kalimat itu hanya menambah
  tinggi tanpa informasi; ketenangan didapat dari hierarki, bukan dari copy dekoratif.
- Jarak hero → baris KPI: 16px. Hero tidak dibungkus kartu, tidak ada foto/gradien.
- Sapaan boleh membungkus 2 baris untuk nama panjang; `nowrap`+ellipsis di 1042 dicabut.

### 2.4 Desktop (≥1024px)

Skala sama, hanya angka KPI 24/28, angka utility 20/24, judul halaman 22/28.
Sapaan **tetap 16px** — ia tidak ikut membesar bersama layar.

---

## 3. Sistem ikon — satu set, satu bahasa

### 3.1 Keputusan

**Lucide, garis saja, `stroke-width:1.75` di semua konteks, `stroke-linecap/join:round`,
`fill:none`, `currentColor`, viewBox 24.** Tidak ada ikon isi (filled), tidak ada emoji
sebagai ikon, tidak ada ikon dua warna. Warna datang dari chip pastel di belakangnya
atau dari warna teks di sampingnya — ikonnya sendiri selalu satu warna.

Keadaan sekarang sudah dekat (keluarga `ICON2` 1767–1804, stroke 1,6), tapi bocor di:
FAB tengah 1,8 (955), chevron quick 2 (1212), ikon info/kunci inline 2 (1368, 1432),
dan ukuran menyebar 12/13/14/16/18/20/22/24 tanpa aturan. Spec ini menutup kebocoran itu:
satu stroke, dan ukuran hanya dari tabel §3.2.

Alasan 1,75 (bukan 1,6 sekarang, bukan 2 bawaan Lucide): pada ukuran chip 20px,
1,6 terasa tipis dan "teknis" di samping angka 22px/600; 2 terasa berat dan
administratif. 1,75 adalah titik di mana ikon punya kehadiran setara label 13px/600
tanpa berteriak. Ini satu-satunya penyesuaian dari bawaan Lucide — dicatat sebagai
keputusan, bukan kebetulan.

### 3.2 Tabel ukuran per konteks

Chip = wadah pastel persegi radius 12px (36px) atau 10px (32px). Ikon di dalam chip
selalu 20px pada chip 36, 18px pada chip 32 — rasio ikon:chip tetap ±0,55.

| Konteks | Ikon | Chip | Warna ikon | Catatan |
|---|---|---|---|---|
| KPI Beranda (Utility, Good Issue, Stok habis, POC) | 20px | 36px pastel kategori | ink kategori | naik dari 24/16 (1050) |
| Utility: Listrik, Air PDAM, Gas LPG, Solar | 20px | 36px pastel kategori | ink kategori | sama persis dengan KPI — satu bahasa |
| Kepala blok (Biaya Sparepart, Pemakaian Utility, Peringatan) | 20px | 36px | lihat §3.3 | naik dari 28/18 `lg` dan 16 telanjang (876) |
| Baris peringatan | 20px | 36px pastel status | ink status | naik dari `md` 26/16 (1053) |
| Baris laporan / daftar / riwayat | 20px | 36px pastel kategori | ink kategori | — |
| Quick action di sheet Input | 20px | 36px pastel kategori | ink kategori | sekarang tanpa chip konsisten — samakan |
| Item sheet & menu Lainnya | 20px | 36px pastel netral/kategori | ink kategori | — |
| Navigasi bawah | 22px | tanpa chip | muted; aktif biru | naik dari 20 (950); aktif tidak diisi, cukup warna + indikator emas (§4) |
| Tombol tengah Input (FAB) | 24px (`plus`) | lingkaran biru 52px | putih | stroke tetap 1,75 (cabut 1,8 di 955) |
| Topbar: menu, cari, lonceng | 22px | tanpa chip, target 44px | ink | naik dari 20 (1115) |
| Sidebar desktop | 20px | tanpa chip | muted; aktif ink | pertahankan 20 (969) |
| Panah tren (naik/turun/datar) | 14px | — | semantik tren | naik dari 12 (867); sejajar baseline persen |
| Chevron "bisa diketuk" | 16px | lingkaran 24px `--surface` | muted | pola referensi; menggantikan chevron telanjang 14px |
| Ikon di dalam pill/badge | 14px | — | mengikuti teks pill | naik dari 12 (1044, 1082) |
| Ikon di dalam tombol | 18px | — | mengikuti teks tombol | gap ikon–teks 8px |
| Keadaan kosong (empty state) | 28px | 48px pastel netral, radius 14px | muted | naik dari 24 telanjang (931) |
| Mata kata sandi, tutup sheet, kembali | 20px | target 44px | muted | — |

Tidak ada ukuran ikon lain. Kalau konteks baru muncul, ia masuk ke salah satu baris
tabel ini — bukan membuat ukuran baru.

### 3.3 Peta ikon per makna (nama Lucide)

| Makna | Lucide | Chip |
|---|---|---|
| Utility (KPI) | `gauge` | util (toska pastel) |
| Good Issue / antrean persetujuan | `clipboard-check` | tunggu (oranye pastel) |
| Stok habis / material | `package` | stok (biru pastel) |
| POC / produksi | `factory` | poc (ungu pastel) |
| Listrik | `zap` | listrik (emas pastel) |
| Air PDAM | `droplets` | air (biru muda pastel) |
| Gas LPG | `flame` | gas (oranye-merah pastel) |
| Solar | `fuel` | solar (hijau pastel) |
| Biaya Sparepart (kepala blok) | `chart-column` | **biru solid, ikon emas** — satu-satunya chip solid di Beranda |
| Pemakaian Utility (kepala blok) | `chart-column` | util pastel — jangan sama persis dengan biaya; beda wadah, beda makna |
| Peringatan (kepala blok) | `bell` | kritis/warn pastel mengikuti status tertinggi |
| Kritis / lewat batas | `octagon-alert` | kritis (merah pastel) |
| Perlu dicek / belum diisi | `triangle-alert` | warn (kuning pastel) |
| Selesai / lengkap / dalam anggaran | `circle-check` | ok (hijau pastel) |
| Kalibrasi | `calendar-clock` | poc (ungu pastel) |
| Laporan | `file-chart-column` | netral/biru pastel |
| Beranda / Monitoring / Input / Lainnya | `house` / `gauge` / `plus` / `ellipsis` | — |
| Barang masuk / pakai / riwayat | `package-plus` / `package-open` / `history` | stok / tunggu / netral |
| Pengguna / unggah / atur / keluar | `users` / `upload` / `sliders-horizontal` / `log-out` | netral |

Aturan anti-bingung: satu ikon = satu makna di seluruh produk. `gauge` berarti
utility/monitoring di mana pun ia muncul; `package` selalu stok material. Ikon kepala
blok tidak boleh sama dengan ikon KPI di blok yang sama persis tampilannya — bedakan
lewat wadah (solid vs pastel) seperti Biaya Sparepart di atas.

### 3.4 Chip pastel per kategori (token)

Token sekarang (723–734 terang, 752–763 gelap) dipertahankan nilainya — pastelnya
sudah benar: cukup muda untuk jadi latar, ink-nya cukup gelap untuk ikon 20px.
Yang berubah hanya ukuran chip dan disiplin pakainya:

- Chip hanya untuk ikon kategori/status. **Tidak ada chip teks dekoratif**, tidak ada
  chip di belakang angka, tidak ada chip bersarang.
- Satu kategori = satu pasangan pastel di semua layar (listrik selalu emas pastel,
  termasuk di form input dan laporan).
- Ungu (`poc`) dibatasi untuk POC + kalibrasi saja — ia satu-satunya hue di luar
  sistem biru/emas/hijau/merah/oranye, jadi ia harus langka agar tetap berarti.
- Chip solid biru+emas hanya untuk kepala Biaya Sparepart (dan logo). Kalau semua
  kepala blok solid, tidak ada yang istimewa.

---

## 4. Palet sebagai sistem — biru #00268C, putih, emas, merah

### 4.1 Pembagian kerja warna (aturan tertulis)

Warna di ESS bukan hiasan; tiap warna punya pekerjaan, dan pekerjaan itu tidak boleh
diambil warna lain. Ini yang membuat emas terasa sistematis, bukan tempelan: ia muncul
di titik yang sama, untuk alasan yang sama, di setiap layar.

| Warna | Pekerjaannya (hanya ini) | Dilarang |
|---|---|---|
| **Putih / pucat** (`--card`, `--bg`) | Ruang tenang. ±75% permukaan layar. Latar halaman pucat, kartu putih. | Gradien dekoratif, latar berwarna jenuh, pola |
| **Tinta** (`--ink`) | Semua angka dan judul. Suara utama layar. | — |
| **Muted** (`--muted`) | Label, catatan, meta. Suara kedua. | Teks isi penting |
| **Biru #00268C** (`--primary`) | **Aksi & pilihan:** tombol utama, FAB Input, seg terpilih, tautan "Lihat detail", seri utama grafik, busur "disetujui" ring, ikon nav aktif, ring fokus. Biru selalu berarti "ini bisa diketuk / ini yang terpilih / ini data utama". | Sapaan, judul blok, angka KPI/utility, latar kartu, teks label. Biru tidak pernah jadi warna teks biasa. |
| **Emas** (`--gold:#E9B44C`) | **Penanda nilai & posisi, tepat 4 pekerjaan:** (1) indikator nav aktif (garis 16×2px) dan ring avatar 1,5px — "kamu di sini"; (2) garis pembanding data: sparkline sparepart, garis rata-rata/batas di grafik — "ini pembandingnya"; (3) busur "menunggu" ring sparepart — "ini bagian yang belum selesai" (§5.2); (4) chip listrik + ikon di atas biru solid — energi & identitas. Target: 2–3 titik emas kecil per layar, selalu di peran yang sama. | Teks emas di atas putih (kontras gagal), tombol berlatar emas, judul emas, latar kartu emas, emas sebagai warna tren. Emas tidak pernah membawa informasi sendirian — selalu ada label/angka di sampingnya. |
| **Merah** (`--trend-red:#E30613`, `--danger`) | **Kritis & tren buruk saja:** lewat batas, stok kosong yang butuh tindakan, tren naik pada pemakaian/biaya, galat. | Tren turun yang baik, badge hitungan biasa, dekorasi, angka KPI netral. Kalau tidak ada yang kritis, tidak ada merah di layar — ketiadaan merah adalah informasinya. |
| **Hijau** (`--success`) | Kabar baik yang terverifikasi: operasional, lengkap, tren turun pemakaian/biaya, dalam anggaran. | Tombol utama, latar besar |
| **Kuning/oranye status** (`--warning`, chip tunggu/gas) | Menunggu & perlu perhatian tapi belum kritis: antrean persetujuan, belum diisi, perlu dicek. | Menggantikan merah untuk kritis |

**Tren — koreksi semantik.** Sekarang naik dan turun sama-sama merah (870), sehingga
"Solar ↓3,1%" tampil sebagai alarm. Aturan baru, mengikuti referensi: panah + persen
berwarna menurut *baik/buruknya*, bukan arahnya — pemakaian/biaya turun = hijau,
naik = merah, datar/tidak ada data = muted dengan panah datar. Kata "vs kemarin"
(atau periode pembandingnya) selalu muted 400, tidak ikut berwarna. Ini penyimpangan
sadar dari kebiasaan "merah = tren" dan harus dinyatakan ke owner sebagai keputusan,
bukan diselundupkan.

**Badge hitungan** (lonceng, nav) berwarna biru, bukan merah — kecuali isinya memang
kritis (lewat batas), baru merah. Badge merah permanen melatih orang mengabaikan merah.

### 4.2 Token terang & gelap

Nilai sekarang dipertahankan kecuali `--bg` dan garis; yang ditambah adalah token
bayangan dan radius baru (§5.1). Semua warna tetap lewat token — tidak ada hex literal
di luar blok `:root`/`[data-theme="dark"]` (termasuk di SVG grafik: pakai variabel
yang dibaca JS seperti `C.primary` sekarang, jangan hex baru).

```css
:root{
  --bg:#F2F5FA;            /* dari #EFF3F9 — lebih pucat, kartu putih bernapas di atasnya */
  --card:#FFFFFF;
  --ink:#14213D;  --muted:#52657C;  --line:#E2E9F2;   /* garis lebih tipis rasanya */
  --surface:#EDF1F8;  --field:#F7FAFD;
  --primary:#00268C;  --primary-dark:#001A63;  --primary-ink:#FFFFFF;
  --gold:#E9B44C;  --gold-soft:#FBF0D3;  --gold-ink:#7A5510;
  --trend-red:#E30613;  --trend-green:#1E7A46;
  --success:#1E7A46; --success-ink:#14532F; --success-soft:#E4F2E9;
  --warning:#B7791F; --warning-ink:#6B4A00; --warning-soft:#FBF3DC;
  --danger:#B3261E;  --danger-ink:#8F1D16;  --danger-soft:#FBECEA;
  /* chip pastel kategori: pertahankan token --chip-* sekarang */
  --shadow-card:0 1px 2px rgba(0,38,140,.04), 0 10px 28px rgba(0,38,140,.06);
  --shadow-pop:0 8px 24px rgba(16,24,40,.14);
}
[data-theme="dark"]{
  --bg:#0B1220; --card:#131C2E; --ink:#E8EEF7; --muted:#A9B8CC; --line:#26334A;
  --surface:#1B2740; --field:#0F1828;
  --primary:#2B4BC4; --primary-dark:#1D3796; --primary-ink:#FFFFFF;
  --gold:#E9B44C; --gold-soft:#3A2F14; --gold-ink:#F2CE84;
  --trend-red:#FF7A72; --trend-green:#4CC38A;
  /* success/warning/danger/chip gelap: pertahankan token sekarang */
  --shadow-card:0 1px 2px rgba(0,0,0,.35), 0 10px 28px rgba(0,0,0,.30);
}
```

Catatan gelap: biru `#00268C` murni di atas latar gelap kehilangan kontras, jadi
`--primary` gelap tetap `#2B4BC4` seperti sekarang — identitas birunya sama, terangnya
menyesuaikan. Emas tidak berubah di gelap; ia justru titik hangat satu-satunya, jadi
disiplin 2–3 titik per layar berlaku lebih ketat. Kartu gelap dibedakan dari latar oleh
bayangan + garis `--line`, bukan oleh latar yang jauh lebih terang.

Kontras yang wajib diverifikasi saat implementasi (WCAG AA): muted di atas putih dan
di atas `--bg`, `--gold-ink` di atas `--gold-soft`, `--trend-red`/`--trend-green` pada
12,5px/600 di atas putih, putih di atas `--primary`, dan tiap ink chip di atas
pastelnya pada ikon 20px (grafis ≥3:1) — bila ada yang gagal, gelapkan ink-nya satu
langkah, jangan besarkan fontnya untuk mengompensasi.

---

## 5. Ruang aman teks, ritme, dan ring sparepart

### 5.1 Skala ruang, radius, bayangan

Skala jarak tunggal (kelipatan 4): **4 / 8 / 12 / 16 / 20 / 24 / 32**. Tidak ada nilai
di luar skala ini untuk margin/padding/gap (pengecualian: penyesuaian optik 2px pada
sapaan dan indikator). Nilai ganjil sekarang — gap 4–6, padding 7, margin −4/−9/−10
untuk mengakali target sentuh (873, 1094, 1104) — dicabut; target sentuh 44px dicapai
dengan padding sungguhan, bukan margin negatif.

| Elemen | Sekarang | Baru |
|---|---|---|
| Gutter halaman (390px) | 12px (824) | **16px** kiri/kanan |
| Jarak antarblok Beranda | 8px (827) | **16px** |
| Jarak hero → KPI | ikut gap 8 | **16px** |
| Gap antar kotak KPI / utility | 4px (1046) / 6px (857) | **8px** keduanya |
| Padding kartu besar | 12; biaya/peringatan 10×12; utility 10 | **18px** (utility & biaya 18, peringatan 18) |
| Padding kotak KPI | 7×6 (1047) | **12px atas/bawah, 10px kiri/kanan** |
| Padding kotak utility | 7 (858) | **12px atas/bawah, 10px kiri/kanan** |
| Padding baris peringatan/daftar | 6×2 (1106) | **12px atas/bawah, 0 kiri/kanan** (di dalam padding kartu) |
| Kepala blok → isi | 6–8px | **14px** |
| Chip → label di bawahnya | baris terkunci, gap 2 | **10px** |
| Label → angka | gap 2 | **4px** (label 2 baris: angka tetap sejajar antar kotak, §5.3) |
| Angka → detail/catatan | gap 2 | **4px** |
| Detail → tren | gap 2 | **6px** |
| Radius kartu besar | 12 | **20px** |
| Radius kotak dalam (KPI/utility/field) | 10 | **16px** kotak, **12px** field/tombol |
| Radius chip ikon | 8–9 | **12px** (chip 36), 10px (chip 32) |
| Radius sheet | 16 atas | **24px** atas |
| Bayangan kartu | `0 1px 2px …04` + border | `--shadow-card` difus; **border kartu besar dicabut** di terang (bayangan yang memisahkan), dipertahankan di gelap |
| Kotak dalam | border + latar `--field` (utility) | latar putih/`--field` sangat pucat + border 1px `--line`, **tanpa bayangan** — satu tingkat kedalaman saja |

Matematika 390px (wajib muat, bukan harapan): gutter 16×2 → isi 358px.
KPI: 4 kotak, gap 8×3 → tiap kotak 83,5px, padding 10×2 → teks 63,5px.
Utility: kartu padding 18×2 → 322px; 4 kotak gap 8×3 → tiap 74,5px, teks 54,5px.
Konsekuensinya diatur di §5.3 — bukan dengan mengecilkan padding lagi.

### 5.2 Ring sparepart tanpa kontradiksi anggaran

**Masalah sekarang.** Ring menampilkan 81% yang sebenarnya *persen disetujui dari
total permintaan bulan ini* (`pct=actual/(actual+pendAmt)`, `renderCost`), tetapi
bahasa visualnya — ring besar di tengah kartu "Biaya Sparepart" di samping pill
"Anggaran belum diatur" — dibaca semua orang sebagai *persen anggaran terpakai*,
persis seperti 74% di referensi yang memang persen anggaran. Angka benar, kalimat
visualnya berbohong. Pill peringatan kuning di kepala kartu memperparah: ia membuat
keadaan normal (anggaran memang belum diatur owner) terasa seperti masalah.

**Aturan: ring hanya boleh berarti satu hal, dan hal itu tertulis di bawahnya.**
Dua keadaan, tidak pernah dicampur:

**Keadaan A — anggaran belum diatur (keadaan sekarang, bawaan):**
- Kepala kartu: chip solid + "Biaya Sparepart" + bulan. **Pill "Anggaran belum diatur"
  dicabut dari kepala**; bila perlu dinyatakan, ia jadi catatan muted 13px di kaki
  kartu: "Anggaran bulanan belum diatur." — fakta tenang, bukan peringatan.
- Kolom kiri: label "Disetujui", angka `Rp650.000`, catatan "bulan ini".
  (Label "Pengeluaran … disetujui bulan ini" sekarang memecah makna ke dua tempat.)
- Kolom kanan: label "Menunggu", angka `Rp150.000`, catatan "1 permintaan".
- Ring di tengah, **dua busur**: biru = bagian disetujui, **emas = bagian menunggu**
  (pekerjaan emas nomor 3, §4.1), trek pucat hanya bila total nol. Pusat: "81%".
  Di bawah ring, keterangan 12/15 500 muted dua baris tengah: **"dari permintaan
  bulan ini disetujui"**. Tanpa keterangan ini ring tidak boleh tampil.
- `aria-label` ring menyebut kalimat yang sama persis dengan keterangan visualnya.

**Keadaan B — anggaran sudah diatur owner:**
- Ring berarti persen anggaran terpakai: busur biru = terpakai, trek pucat = sisa;
  emas hanya muncul bila terpakai ≥85% (busur berubah emas), merah bila >100%.
- Kiri: "Terpakai", angka, catatan "dari Rp… anggaran". Kanan: "Sisa anggaran",
  angka, catatan tren vs bulan lalu. Keterangan bawah ring: "dari anggaran bulan ini".
- Pill status boleh tampil di kepala: hijau "Dalam anggaran" / kuning "Mendekati
  anggaran" / merah "Melewati anggaran" — pill hanya ada bila ia membawa penilaian.

**Keadaan kosong** (belum ada permintaan bulan ini): ring trek penuh tanpa busur,
pusat "—", keterangan "belum ada permintaan bulan ini", kedua kolom `Rp0`.
Tidak ada persen karangan, tidak ada sparkline karangan.

Ukuran ring: **72×72px** (dari 56, 1089), ketebalan busur 7px, angka pusat 15/18 700.
Grid biaya: `1fr 72px 1fr`, gap 12, sejajar tengah. Sparkline kaki kartu dipertahankan
(emas, pekerjaan nomor 2) dengan label "7 hari terakhir" 12,5/16 500 muted dan tinggi
grafik 20px (dari 14) agar garisnya terbaca; tautan "Lihat detail" biru 13/18 600
dengan chevron 16, target sentuh 44px tanpa margin negatif.

### 5.3 Ruang aman teks — aturan yang tidak boleh dilanggar

1. **Tidak ada teks yang berjarak <10px dari tepi kotaknya** (kiri/kanan) dan <12px
   dari tepi atas/bawah kotak dalam; kartu besar minimum 18px. Ini lantai, bukan target.
2. **`nowrap` + ellipsis dilarang untuk detail dan catatan** (detail utility, catatan
   kolom biaya, meta peringatan). Teks membungkus maks 2 baris; ruang 2 baris itu
   **direservasi** (`min-height` dua baris) di semua kotak sebaris agar angka dan tren
   tetap sejajar antar kotak walau hanya satu yang membungkus. Baris terkunci
   `grid-template-rows` sekarang (1047, 858) diganti alur normal + reservasi ini.
3. **Detail utility ditulis penuh, dua baris bila perlu:** Listrik "WBP 1.520" /
   "LWBP 960" (bukan "W1.520 L960" yang harus diterjemahkan pembaca); Gas "8,7 Mmbtu"
   satu baris; kotak tanpa detail membiarkan ruangnya kosong, bukan diisi tanda hubung.
4. **Angka panjang menyusut bertahap, bukan terpotong:** angka utility 18px, bila
   ≥6 karakter angka (mis. 12.480) turun ke 16px; angka biaya 19px, bila >11 karakter
   (mis. Rp128.500.000) turun ke 17px lalu 15px. Satuan selalu ikut menyusut satu
   tingkat di bawahnya. Ellipsis pada angka dilarang mutlak.
5. **Zona chevron direservasi:** teks KPI/catatan tidak boleh masuk 28px terakhir
   kanan-bawah kotak (lingkaran chevron 24px + jarak 4). Chevron tidak pernah
   menimpa teks.
6. **Uji string terburuk wajib lolos di 390px** sebelum dianggap selesai:
   `Rp128.500.000`, `48.250 pcs`, `WBP 12.480 / LWBP 9.600`, `1.240 L`,
   nama sapaan panjang, "12 permintaan persetujuan", label "Good Issue" 2 baris.
   Bila satu saja terpotong atau mepet <10px, spec belum terpenuhi — perbaiki
   susunannya, jangan kecilkan font di bawah lantai §2.2.

### 5.4 Gerak

Transisi 120–180ms `ease-out`, hanya `background-color`, `color`, `opacity`,
`transform` skala tekan 0,99 pada kotak yang bisa diketuk. Tidak ada `transition:all`,
tidak ada animasi masuk berurutan (stagger) di Beranda operasional, tidak ada bounce.
Angka tidak dianimasikan count-up di layar kerja — angka harus benar sejak frame
pertama. Semua gerak mati di `prefers-reduced-motion` (sudah ada, 803 — pertahankan).
Fokus keyboard: outline 2px biru offset 2px, muncul seketika (sudah ada, 800).

---

## 6. Pemetaan skill → aturan spesifik → keputusan desain

### 6.1 Agency-Agents — UI Designer (`design/design-ui-designer.md`)

| Aturan role | Keputusan di spec ini |
|---|---|
| "Design System First": token & komponen sebelum layar; hierarki lewat tipografi/warna/layout | Spec ini ditulis sebagai token (§2.2, §4.2, §5.1) + tabel komponen (§3.2) sebelum menyentuh layar mana pun; Beranda adalah penerapan pertama, bukan pengecualian |
| Skala token: font 12/14/16/18/20/24…, spacing 4/8/12/16/24/32, shadow bertingkat | Diadopsi sebagai tulang skala §2.2/§5.1, lalu disesuaikan dua titik karena bukti owner: sapaan diturunkan ke 16 (di bawah "judul"), angka dinaikkan ke 18–22 — skala role tidak mengalahkan keluhan owner |
| WCAG AA minimum sejak fondasi; target sentuh 44px | §4.2 daftar verifikasi kontras; target 44px dipertahankan tanpa margin negatif (§5.1) |
| Dark mode sebagai sistem token, bukan inversi | §4.2: token gelap terpisah, biru diterangkan, emas tetap, disiplin titik emas diperketat |
| Handoff terukur + QA desain | Setiap keputusan berangka px/berat/warna; §7 gerbang buktinya screenshot berdampingan + uji string terburuk |

### 6.2 Agency-Agents — UX Architect (`design/design-ux-architect.md`)

| Aturan role | Keputusan di spec ini |
|---|---|
| Fondasi CSS dulu: variabel warna/tipografi/spacing, baru komponen | Urutan implementasi yang disarankan: token → chip/ikon → kartu → Beranda → layar lain memakai token yang sama |
| Hierarki visual H1>H2>body>CTA yang eksplisit | §2.2 adalah tabel hierarki itu; temuan utamanya justru hierarki sekarang terbalik (sapaan > angka) |
| Mobile-first, container & grid yang jelas | Matematika 390px dihitung eksplisit (§5.1); desktop hanya menaikkan angka, bukan sapaan (§2.4) |
| Tema terang/gelap/sistem selalu tersedia | Sudah ada di produk (skrip tema sebelum CSS); spec hanya mengatur tokennya, tidak mengubah mekanismenya |
| Kurangi keputusan arsitektur yang harus ditebak developer | Ukuran ikon tertutup (tabel §3.2: konteks baru masuk baris yang ada), warna tertutup (§4.1: tiap warna satu pekerjaan), jarak tertutup (skala §5.1) |

### 6.3 Hallmark (`hallmark/SKILL.md`)

Catatan lingkup: Hallmark pada dasarnya untuk halaman baru; di sini ia dipakai sebagai
lantai anti-slop atas perintah tugas, bukan sebagai tema — palet dan struktur ESS yang
terkunci owner tidak diganti tema katalog.

| Aturan Hallmark (lantai) | Keputusan di spec ini |
|---|---|
| #1 Semua warna & font lewat token `:root`; tidak ada literal sesudahnya | §4.2: token lengkap terang/gelap; hex literal di SVG grafik dilarang, pakai variabel terbaca JS |
| #2 Tidak ada `transition:all`; jangan animasikan width/height/top/left | §5.4: hanya warna/opacity/skala tekan 120–180ms |
| #4 `overflow-x:clip` di html+body, bukan `hidden`/`100vw` | Sudah terpenuhi (786), dipertahankan eksplisit |
| #6 `:focus-visible` di semua elemen interaktif, muncul seketika | Sudah ada (800), dipertahankan; warna fokus = biru (§4.1 pekerjaan biru) |
| #7 `prefers-reduced-motion` + isi terlihat tanpa skrip | Sudah ada (803); §5.4 melarang count-up angka agar nilai benar sejak frame pertama |
| #8 Tidak ada metrik/logo/testimoni karangan | §5.2: ring tidak boleh berarti anggaran yang belum ada; keadaan kosong menampilkan "—", bukan persen karangan |
| #9 Tidak ada eyebrow / label kapital ber-tracking | §2.1: label sentence case 500; tanggal hero bukan eyebrow |
| #10 Tidak ada meta titik-tengah, panah menempel tautan, titik status dekoratif | Tren ditulis "↓ 3,1% vs kemarin" sebagai kalimat; pill Operasional memakai ikon+teks, bukan titik telanjang |
| #11 Tidak ada gradien ungu-biru, kartu di dalam kartu, emoji sebagai ikon | Emoji tangan referensi dibuang (§2.3); **waiver tercatat:** kotak utility/KPI di dalam kartu adalah pola referensi owner + pengelompokan fungsional — dimitigasi: kotak dalam datar (border hairline, tanpa bayangan) sehingga hanya satu tingkat kedalaman (§5.1) |
| #13 ±80 kata per layar (halaman pemasaran) | **Tidak diterapkan apa adanya** — Beranda adalah layar kerja padat data; yang diambil prinsipnya: tidak ada copy dekoratif (§2.3 kalimat pendamping dibuang) |
| Satu ide per layar, tanda tangan yang diingat | Tanda tangan ESS: angka besar tinta + chip pastel + 2–3 titik emas sistematis. Itulah yang harus dikenali dari seberang ruangan, bukan sapaan biru besar |

### 6.4 No-Slop-UI (`no-slop-ui/SKILL.md` + `references/banned-patterns.md`)

| Aturan skill | Keputusan di spec ini |
|---|---|
| Warna proyek yang ada didahulukan; jangan mengarang kombinasi | Palet owner #00268C/emas/pastel dipertahankan nilainya; yang diatur ulang hanya pembagian kerjanya (§4.1) |
| Ikon 16–20px, satu warna, Lucide untuk ikon fungsional | §3: Lucide garis satu warna; 20px di chip, 22 nav/topbar karena target & jarak pandang operasional — penyimpangan kecil yang dinyatakan, bukan diam-diam |
| Spacing 4/8/12/16/24/32 konsisten; tipografi 14–16px tubuh, satu sans | Skala §5.1 persis itu; tubuh 14px; Inter satu keluarga teks (Space Grotesk dibatasi ke angka, §2.1) |
| Tanpa eyebrow, tanpa copy dekoratif, tanpa hero di dashboard internal | Hero Beranda adalah label sambutan 16px, bukan hero (§2.3); tidak ada kalimat pemasaran |
| Tanpa gradien dekoratif, glow, glassmorphism, bayangan dramatis | Latar solid pucat; bayangan difus tipis `--shadow-card`; tidak ada blur kaca |
| Radius kartu 8–12px, shadow maks `0 2px 8px rgba(0,0,0,.08)` | **Waiver tercatat:** referensi owner + arah claymorphism yang terkunci memakai radius 20/16 dan bayangan lebih lebar. Skill sendiri menyatakan ia tidak mengalahkan kebutuhan produk/sistem yang ada; yang dijaga dari aturan ini adalah semangatnya — bayangan tetap tipis (alpha .04–.06), tanpa glow, satu tingkat kedalaman |
| Transisi 100–200ms, tanpa bounce/transform hover | §5.4: 120–180ms, skala tekan 0,99 hanya sebagai umpan balik sentuh, tanpa animasi hover |
| Badge nav hanya bila membawa data nyata | §4.1: badge biru berisi hitungan nyata; merah hanya bila kritis |
| "Metric-card grid bukan bawaan dashboard" | **Waiver tercatat:** 4 kotak KPI + 4 kotak utility adalah struktur terkunci owner dari referensi; yang dicegah spec ini adalah kegagalan khasnya — kotak sesak, label terpotong, angka kecil (§5.3) |

### 6.5 Bahasa Indonesia (`bahasa-indonesia/SKILL.md` + `references/core.md`)

| Aturan skill | Keputusan di spec ini |
|---|---|
| Register profesional: langsung, hangat, tidak kaku; istilah teknis mengikuti repo (`repo-natural`) | Copy UI tetap memakai istilah yang sudah hidup: "Good Issue", "POC", "Utility", "WBP/LWBP" tidak diterjemahkan paksa; kalimat penghubungnya Indonesia |
| Hindari kalke & nominalisasi berat ("melakukan pengecekan" → "mengecek") | Label ring "dari permintaan bulan ini disetujui" dan catatan "Anggaran bulanan belum diatur." ditulis sebagai kalimat pendek yang bisa dipindai, bukan frasa benda bertumpuk |
| Format angka/tanggal/satuan Indonesia untuk prosa manusia | `Rp650.000`, `2.480 kWh`, `8,7 Mmbtu`, "Minggu, 13 Des 2026", persen koma desimal `3,1%` |
| Mulai dari hasil, pisahkan fakta dari dugaan, tanpa penutup generik | Struktur spec ini sendiri: diagnosis → angka → aturan; copy keadaan kosong menyatakan fakta ("belum ada permintaan bulan ini"), bukan basa-basi |
| Jangan menebak sapaan/keakraban | Sapaan memakai nama yang sudah dipakai produk ("Selamat pagi, Alif"); tidak ditambah partikel akrab atau emoji |

### 6.6 Contoh owner → pola → keputusan (gerbang bukti AGENTS.md)

| Contoh owner | Pola spesifik yang diambil | Keputusan | Bukti yang harus ada saat implementasi |
|---|---|---|---|
| Referensi `209977_3_e246.png` | Angka ≥ sapaan > judul blok > label reguler; padding kartu ±20; chip ±40 pastel; radius besar; bayangan difus tanpa border; chevron dalam lingkaran | §2.2, §3.2, §5.1 | Screenshot 390 berdampingan dengan referensi, Luna melihat sendiri |
| Berdampingan v1.4.1 | Sapaan biru mendominasi; teks mepet tepi; tren semua merah; ring 81% vs pill anggaran bertabrakan makna | §2.3, §5.3, §4.1 tren semantik, §5.2 | Screenshot berdampingan baru + uji string terburuk §5.3.6 |
| Keluhan owner: sapaan terlalu besar | Bukan sekadar kecilkan — balik hierarkinya | Sapaan 16/600 ink Inter; angka 18–22; judul blok 16 | Perbandingan visual: mata jatuh ke angka dulu, bukan sapaan |

---

## 7. Gerbang selesai untuk implementasi spec ini

Implementasi dianggap menangkap rasa hanya bila semua ini terbukti, bukan diklaim:

1. Screenshot Beranda 390px berdampingan dengan referensi owner, dilihat Luna sendiri;
   hierarki terbaca: angka dulu, sapaan belakangan.
2. Uji string terburuk §5.3.6 lolos tanpa potongan dan tanpa teks <10px dari tepi kotak.
3. Tidak ada teks <12px (selain badge hitungan), tidak ada label 600, tidak ada
   `nowrap`+ellipsis pada detail/catatan, tidak ada margin negatif pengakali sentuh.
4. Satu stroke ikon 1,75 di semua konteks; ukuran ikon hanya dari tabel §3.2
   (cek dengan grep `stroke-width` dan ukuran `svg` di CSS).
5. Emas hanya di 4 pekerjaan §4.1; merah hanya kritis/tren buruk; tren turun pemakaian
   tampil hijau. Hitung titik emas per layar: 2–3.
6. Ring keadaan A dan B dan kosong masing-masing benar kalimatnya (§5.2), termasuk
   `aria-label`; tidak ada pill "Anggaran belum diatur" di kepala kartu.
7. Tema gelap dicek visual terpisah (bukan asumsi dari token), kontras §4.2 terverifikasi.
8. Fungsi nyata tetap jalan: login, ketuk KPI/utility/peringatan, seg periode,
   sheet Input — spec rasa tidak boleh mengorbankan satu pun alur.

## 8. Yang sengaja tidak diputuskan spec ini

- Apakah tren semantik hijau/merah (§4.1) disetujui owner menggantikan "merah = tren" —
  dinyatakan sebagai keputusan yang butuh persetujuan, bukan diterapkan diam-diam.
- Nilai anggaran sparepart bulanan (keadaan B §5.2 siap, angkanya milik owner).
- Foto/tekstur hero — ditolak di spec ini; bila owner menginginkannya, itu keputusan
  baru dengan aset owner sendiri, bukan stok.
- Layar selain Beranda mengikuti token & tabel yang sama; penyesuaian per layar
  (Monitoring, Laporan, sheet) adalah pekerjaan implementasi, bukan spec baru.
