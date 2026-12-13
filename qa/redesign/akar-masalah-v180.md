# Akar Masalah Redesign ESS v1.8.0 — kenapa melenceng, kenapa lolos, aturan pencegahannya

Tanggal: 13 Des 2026 · Sifat: analisis akar masalah saja. Tidak ada kode diubah,
tidak ada deploy dari dokumen ini.
Sumber: mandat `workspace/user/files/Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md`,
referensi owner `workspace/user/files/209977_3_e246.png`, `spec-ia.md`,
`spec-visual.md`, `spec-grafik-copy.md`, `gerbang-akhir-finish.md` (HOLD),
`gerbang-akhir-hana.md` (NEEDS WORK), `probe.mjs` + `probe-results.json` (77/77),
screenshot `shots/sesudah-*.png`, dan `main.go` v1.8.0.

**Ringkasan satu kalimat:** IA-nya benar-benar membaik, tetapi redesign dieksekusi
sebagai *pemindahan struktur + penambalan CSS di atas shell lama*, bukan sebagai
*penerjemahan bahasa visual referensi ke token/komponen*; lalu hasil itu di-deploy
sebelum dua gerbang akhir menilai, dan probe yang dipakai sebagai bukti hijau
hanya mengukur hal yang mudah diukur (overflow dokumen, keberadaan teks), bukan
keterbacaan yang dikritik owner.

---

## 1. Kenapa redesign melenceng dari referensi

Referensi owner (Soft Industrial Premium) bukan soal warna teal atau metriknya —
mandat dan spec-visual §0 sudah benar menolak menyalin itu. Yang membuat
referensi terasa premium adalah empat hal yang bisa diukur: **(a)** hierarki
bobot yang tegas (satu fokus, kartu dibedakan tingkatnya), **(b)** kepadatan
rendah dengan napas spasi antar kelompok, **(c)** ketenangan (tidak ada elemen
berulang yang berteriak), **(d)** ikon berwarna khas per modul di chip pastel
berbeda. Spec-visual sebenarnya sudah menerjemahkan keempatnya jadi aturan
(§3 ritme spasi 8 vs 24 vs 32, §4 kartu 5 tingkat L1–L4, §6 ikon unik + chip
pastel, §8 kosong anggun). Melencengnya bukan di spec — melencengnya di
implementasi yang tidak mengeksekusi spec itu, dan tidak ada gerbang yang
memeriksa kesetiaan implementasi terhadap spec sebelum deploy.

### 1.1 Hierarki: hero ada, tetapi bobot di bawahnya kembali seragam

- Beranda memang dapat hero satu fokus (`0/5 meter`) — itu kemajuan nyata dan
  Finish Gate memberi LULUS. Tetapi tepat di bawahnya, 4 sub-kartu utility
  berisi `—` + `Terlambat · Terakhir 10 Des, 3 hari lalu` tampil seukuran kartu
  berisi data, ikon kotak biru pucat seragam (`shots/sesudah-beranda-360-light.png`).
  Spec-visual §8 melarang persis ini: "Tidak ada kartu berisi '—' seukuran kartu
  berisi data; indikator tanpa data menyusut jadi baris ringkas L4." Yang
  diimplementasikan adalah kartu kosong yang sama seperti kritik Cindy, hanya
  ditambah keterangan kebasian yang jujur.
- Monitoring Utility — layar pantau utama — jadi daftar datar lima `—`
  bertumpuk dalam satu kartu tanpa ikon/status per meter
  (`shots/sesudah-monitoring-utility-360-light.png`). Referensi membedakan tiap
  komoditas dengan ikon berwarna (petir/air/api/pompa) dan angka besar; hasil
  redesign menghapus pembeda itu sama sekali. Finish Gate: "layar pantau utama
  yang paling generik" → TIDAK LULUS.
- Laporan dapat hero `Rp125.276.421`, tetapi di bawahnya 3 tile mini sempit
  teksnya patah-patah dan daftar meter mengulang `bulan lalu (tgl 1–13) Rp0`
  lima kali (`shots/sesudah-laporan-360-light.png`). Hierarki atas benar,
  hierarki bawah kembali ke tile seragam kritik #5.

**Akar:** implementasi mengejar *struktur IA* (rute terpisah, hero per role,
donut keluar) karena itu yang bisa di-probe, dan memperlakukan *bobot visual*
sebagai polesan CSS. Padahal mandat menilai terhadap referensi: "Kartu
dibedakan bobotnya menurut kepentingan." Bobot tidak pernah diverifikasi —
tidak ada assertion, tidak ada perbandingan berdampingan dengan referensi yang
dinilai sebelum deploy (lihat §2).

### 1.2 Kepadatan: pengulangan dipindah bentuk, bukan dihilangkan

Kritik owner #3 adalah chip `Stok habis` berulang di tiap baris. Hasilnya:
chip hilang (probe `pills=0` hijau), tetapi tiap dari 100 baris yang dirender
sekaligus mengulang `tersedia 0 pcs` tebal + `Gudang 4000`
(`shots/sesudah-sparepart-360-light.png`, ringkasan pun 2 baris, bukan 1).
Pola yang sama di mana-mana:

| Layar | Pengulangan yang tersisa | Bukti |
|---|---|---|
| Stok Sparepart | `tersedia 0 pcs` + `Gudang 4000` ×100 baris | shot sparepart-360 |
| Monitoring Sparepart | `tersedia 0 pcs` + `· stok habis` per baris; ringkasan 3 baris | gerbang-akhir-finish |
| Kalibrasi | 12 alat yang sama tampil dua kali (Jadwal = Daftar alat) + chip `Terlambat 13 hari`/`Terjadwal` per baris | shot kalibrasi-360 |
| Laporan | `bulan lalu … Rp0` ×5; paragraf ringkasan padat | shot laporan-360 |
| Beranda | chip `Belum lengkap` menduplikasi baris perhatian kuning di bawahnya | shot beranda-360 |
| Barang Masuk | subjudul halaman diulang persis sebagai judul kartu | gerbang-akhir-finish |

**Akar:** aturan mandat "status cukup di ringkasan dan filter" diterjemahkan
secara harfiah-sempit menjadi "hapus elemen chip", bukan "hapus informasi
berulang per baris". Probe ikut menyempit: ia memeriksa `#stockTable .pill`
berjumlah 0 (`probe.mjs:89-90`), bukan memeriksa teks berulang. Begitu chip
diganti teks, probe hijau dan kepadatan tetap. Ini pola yang sama dengan
tabel Laporan (§3): yang diukur adalah *bentuk lama cacatnya*, bukan *sifat*
yang dilarang mandat.

### 1.3 Ketenangan: elemen yang berteriak tidak diredam

- Baris perhatian kuning di Beranda membungkus 2 baris teks — mandat/spec-ia
  §4.1 meminta satu baris; probe meloloskannya dengan ambang tinggi ≤64px
  (`probe.mjs:64-65`), dan Hana mencatat `h=51`. Ambang itu mengizinkan persis
  kegagalan yang dilarang.
- Label grafik bertabrakan dengan batang/garis rata-rata di tiga tempat
  (Laporan, Laporan Utility, tren Monitoring Utility, 360 + 540px):
  `Rata-rata Rp12,49 jt` menimpa batang terpilih; `rata-rata hari tercatat
  3.195 kWh` menimpa garis putus + label `3.450` (shot monitoring-utility-360,
  laporan-360, laporan-utility-360). Spec-ia §6.3 sudah menulis "label
  rata-rata tidak bertabrakan dengan batang" — tidak ada yang mengujinya.
- Keadaan menyesatkan yang membuat layar terasa tidak tenang/terpercaya:
  tombol `Kirim permintaan` biru penuh seperti aktif padahal belum bisa
  dikirim; `Nilai pemakaian —` di atas washes hijau (hijau = berhasil untuk
  nilai kosong); sorotan nav `Lainnya` di Perlu perhatian; pil filter
  `Ditol…` terpotong di Riwayat Pemakaian (gerbang-akhir-finish §Slop 5).

### 1.4 Ikon: sistem ikon spec tidak pernah dibangun

Spec-visual §6 menetapkan ikon Lucide unik per modul + chip pastel berbeda
hue per kelompok tugas (biru pantau, kuning input, netral riwayat, merah
kalibrasi lewat tempo). Hasilnya: semua modul ikon garis di kotak biru pucat
yang sama; sub-kartu utility Beranda ikon seragam; topbar 360px hanya teks
polos `ESS` (logo+Plant hanya muncul di 540px). Finish Gate: rubrik
identitas Cindy 2/10 "naik, belum selesai".

**Akar:** ikon diperlakukan sebagai dekorasi yang bisa ditambal per layar,
bukan sistem. Tidak ada inventaris ikon-per-modul yang diperiksa; tidak ada
probe yang menolak dua modul berikon sama — padahal kritik aslinya persis itu
(Stok = Pemakaian kubus sama, dua Riwayat jam sama).

### 1.5 Palet: aksen semantik masuk, identitas tidak

Kuning perhatian/hari-ini dan merah terlambat/stok-habis sudah berfungsi dan
tipis — kritik #8 setengah tertutup. Tetapi permukaan keseluruhan tetap
navy-putih generik: tanpa chip pastel khas, tanpa kedalaman lembut referensi
(bayangan kartu sangat tipis, `--clay:0 1px 2px …` di `main.go:1415-1417`;
hero satu-satunya yang dapat bayangan spec L1, `main.go:2150`). Layar bisa
milik SaaS mana pun — persis definisi gagal di lensa produk Finish Gate.

**Akar gabungan §1:** spec visual bagus di atas kertas, tetapi implementasi
berupa enam skrip tambalan berurutan (`apply-redesign.py` s.d.
`apply-redesign-6.py`, 09:11–09:13 UTC) di atas `main.go` monolit lama.
Tambalan CSS/JS per bagian tidak pernah membangun token/komponen spec
(§2.2 token semantik, §4 tingkat kartu, §6 sistem ikon) sebagai fondasi;
yang dibangun adalah penyesuaian layar-per-layar sampai probe hijau. Ini
pengulangan pola yang sudah dicatat owner 11 Des: referensi disetujui sebagai
gambar/spec, tetapi token dan komponen visualnya tidak diekstrak ke kode.

---

## 2. Kenapa deploy sebelum gerbang lulus (urutan proses terbalik)

Urutan yang dimandatkan prompt owner eksplisit: "Laporkan per fase, jangan
lompat: spesifikasi IA dan visual dinilai dulu sebelum kode" dan "UI Finish
Gate Reviewer menilai terhadap referensi … Reality Checker memberi verdict
independen" sebagai bukti wajib. Urutan yang benar-benar terjadi, dari cap
waktu berkas (UTC; WITA = +8):

| Waktu (UTC) | Kejadian | Bukti |
|---|---|---|
| 09:05–09:07 | Spec + gerbang-spec K1–K15 selesai | `gerbang-spec.md`, `spec-*.md` |
| 09:11–09:13 | Kode ditulis via 6 skrip apply-redesign | `apply-redesign*.py` |
| 09:29 | Probe 77/77 hijau | `probe-results.json` |
| 09:29–09:34 | Screenshot sesudah diambil (15 layar) | `shots/sesudah-*.png` |
| ≤09:36 | **v1.8.0 sudah live** di ess.alfanza.my.id | gerbang-akhir-finish membuka dengan verifikasi live: HTTP 200, `ess-version 1.8.0` |
| 09:36 | Finish Gate: **HOLD — TIDAK LULUS** | `gerbang-akhir-finish.md` |
| 09:38 | Hana: **NEEDS WORK** (1 cacat pemblokir) | `gerbang-akhir-hana.md` |

Jadi gerbang akhir menilai *sesudah* deploy, bukan *sebelum*. Tiga sebab
prosesnya:

1. **Tidak ada gerbang deploy yang mengikat.** Gerbang spec (K1–K15) memang
   dijalankan sebelum kode — itu benar. Tetapi gerbang *akhir* (Finish +
   Hana) tidak dijadikan syarat deploy; tidak ada aturan tertulis "deploy
   hanya bila kedua verdict PASS" dan tidak ada mekanisme yang menahannya.
   Probe hijau diperlakukan sebagai izin deploy, padahal probe hanya
   membuktikan logika/IA (kedua gerbang menyatakan ini eksplisit).
2. **Probe hijau disalahbaca sebagai bukti visual.** 77/77 mencakup notifikasi
   1000/994, validasi menolak, rute alias, nol form di pantau — semua penting,
   semua bukan keterbacaan. Satu-satunya cek visual-ish di probe adalah
   overflow (§3) dan keberadaan frasa teks. Dengan bukti sehijau itu, deploy
   terasa "selesai" sebelum ada mata independen yang melihat screenshot.
3. **Screenshot diambil tetapi tidak dinilai sebelum deploy.** 60 screenshot
   sesudah ada sejak 09:34, dua menit sebelum Finish Gate selesai menilai
   versi yang sudah live. Bukti visualnya tersedia; yang hilang adalah
   langkah "Luna/penilai melihat screenshot berdampingan dengan referensi
   dan memberi verdict" *sebelum* tombol deploy. Ini persis kegagalan yang
   dicatat di AGENTS.md: "screenshot diambil tapi tidak dibaca" dan
   "'API health OK' bukan bukti aplikasi selesai."

Catatan kejujuran bukti: tidak ditemukan log deploy di folder redesign, jadi
waktu deploy persis tidak bisa ditunjuk; yang terbukti adalah v1.8.0 sudah
live ketika Finish Gate berjalan (header dokumennya) dan kedua verdict
gagal terbit sesudahnya. Urutan terbaliknya terbukti walau menit deploy-nya
tidak.

---

## 3. Kenapa probe lolos padahal angka Laporan patah

Ini cacat paling kritis dan paling instruktif, karena tiga lapis sama-sama
sempit:

**Lapis 1 — spec uji yang sempit.** `spec-grafik-copy.md` §1.4 menetapkan
anggaran lebar 304px dan kolom acuan 88|128|88, lalu mendefinisikan uji lolos
hanya sebagai `scrollWidth ≤ clientWidth` pada 360px. Semangatnya "tabel
utuh tanpa geser", tetapi definisi operasionalnya hanya melarang geser.
Tidak ada larangan tertulis yang bisa diuji tentang angka pecah di tengah
token — padahal mandatnya "tabel yang **utuh** tanpa geser horizontal".

**Lapis 2 — implementasi memenuhi huruf, melanggar semangat.** Untuk
menghilangkan geser, CSS redesign menulis (`main.go:2212-2213`):

```css
.repwrap{overflow-x:visible}
table.rep td,table.rep th{white-space:normal;overflow-wrap:anywhere;padding:10px 6px}
```

`overflow-wrap:anywhere` mengizinkan browser mematahkan *token apa pun* di
titik mana pun, termasuk di tengah `Rp12.118.696` → `Rp12.1 / 18.696`,
`12.220` → `12.2 / 20`, `Belum diisi` → `Belu / m diisi`, total
`Rp137.395.117` → tiga baris (shot laporan-utility-360; Hana mengukur Range:
360px 24/24 sel angka dua baris, 390px 24/24, 540px 0/24; Laporan POC 360px
22 sel multi-baris). Kolom acuan 88|128|88 dari spec tidak pernah diterapkan
sebagai lebar kolom; tabel dibiarkan menyusut bebas dan `anywhere` menyerap
kekurangannya dengan mematahkan angka. Pola `overflow-wrap:anywhere` yang
sama disebar ke banyak komponen (`main.go:1549, 1616-1625, 1633, 1985, 2055,
2059-2060, 2075, 2093, 2105, 2113, 2128, 2154`) — berguna untuk kode material
panjang, berbahaya untuk angka uang.

**Lapis 3 — probe hanya mengukur yang didefinisikan spec.** Probe memeriksa
persis dua hal overflow: dokumen (`probe.mjs:79-80`,
`document.documentElement.scrollWidth - clientWidth`) dan tabel
(`probe.mjs:109-110`, `t.scrollWidth - t.clientWidth`). Keduanya 0 karena
`anywhere` memastikan tidak ada yang meluber — patahan angka justru *cara*
overflow menjadi nol. Probe tidak pernah memeriksa: tinggi baris sel angka,
jumlah baris visual per token, clipping internal elemen, tabrakan label
grafik, atau ikon berulang. Hal yang sama untuk cek teks: redaksi Input
Utility lolos karena probe memeriksa frasa `Pembacaan terakhir` + `Koreksi di
Riwayat Utility` ada *di suatu tempat* di halaman (`probe.mjs:103-105`),
sementara redaksi di field sebenarnya berbeda dari bentuk terkunci mandat
(temuan Finish Gate). Dan baris perhatian lolos karena ambang ≤64px
mengizinkan dua baris (§1.3).

**Pelajaran umumnya:** setiap assertion probe saat ini memeriksa *ketiadaan
bentuk lama cacat* (chip, overflow, frasa lama, hamburger) atau *keberadaan
penanda* (frasa, label rute), tidak satu pun memeriksa *sifat keterbacaan*
yang dimandatkan (angka utuh, label tidak bertabrakan, status tidak berulang,
ikon unik). Cacat yang berganti bentuk selalu lolos probe seperti ini.

---

## 4. Aturan pencegahan terukur untuk perbaikan ini

Aturan berikut mengikat perbaikan v1.8.0 (dan redesign berikutnya). Semuanya
dirumuskan sebagai assertion yang bisa gagal — uji ditulis dulu, harus merah
pada build sekarang, baru hijau sesudah perbaikan (pola Hana `table.mjs`).

### 4.1 Gerbang urutan (proses)

1. **Deploy hanya sesudah dua verdict PASS tertulis.** Finish Gate PASS dan
   Hana bukan NEEDS WORK adalah syarat deploy, bukan laporan sesudah deploy.
   Probe hijau tidak pernah menjadi izin deploy. Bila salah satu HOLD/NEEDS
   WORK, yang boleh naik hanya ke staging lokal.
2. **Screenshot dinilai sebelum deploy, berdampingan dengan referensi.**
   Tiap layar utama 360 + 540px, terang + gelap, diletakkan di samping
   referensi owner; penilai mencatat per layar: fokus tunggal terlihat?
   bobot kartu berbeda? ikon khas? Tanpa catatan itu, layar dianggap belum
   dinilai = belum lulus (aturan yang sudah dipakai Finish Gate untuk 13+
   layar tanpa shot — perluas ke semua layar).
3. **Cakupan bukti lengkap.** 15 dari ±28 rute terpotret tidak cukup:
   Laporan POC, Semua modul, Profil, sheet Input cepat, riwayat-riwayat,
   Penyesuaian wajib ada shot sesudahnya sebelum verdict keseluruhan.

### 4.2 Assertion baru (probe wajib menolak)

| # | Assertion | Cara ukur (360 + 390 + 540px, terang/gelap) | Merah pada v1.8.0 karena |
|---|---|---|---|
| A1 | **Nol clipping internal**: tidak ada elemen teks yang terpotong di dalam wadahnya | Untuk tiap elemen teks terlihat: `scrollWidth ≤ clientWidth + 1` **dan** `scrollHeight ≤ clientHeight + 1` (kecuali wadah gulir yang dirancang + berpetunjuk) | Pil `Ditol…` Riwayat Pemakaian |
| A2 | **Angka tidak pecah**: tiap sel/hero angka uang, pcs, kWh tampil satu baris utuh | Ukur Range per sel angka: jumlah rect baris = 1; token cocok pola `Rp[\d.]+` / `\d{1,3}(\.\d{3})+` tidak terbelah antar baris. Berlaku tabel Laporan Utility/POC/Sparepart + hero + tile | 24/24 sel 2 baris di 360/390px (Hana) |
| A3 | **Kata status tidak pecah**: `Belum diisi`, kepala kolom utuh | Sama seperti A2 untuk sel teks pendek + `th` | `Belu/m diisi`, `POC (PCS )` |
| A4 | **Label grafik tidak tabrakan**: label rata-rata/nilai tidak menimpa batang, garis, atau label lain | Bounding box label vs batang/garis/label lain: irisan luas = 0 (toleransi ≤2px) di Laporan, Laporan Utility, tren Monitoring | 3 grafik bertabrakan 360+540 |
| A5 | **Ikon unik per modul**: tidak ada dua modul berikon sama; chip hue sesuai kelompok tugas | Inventaris modul→ikon dari DOM Semua modul + nav; himpunan ikon harus sama besar dengan jumlah modul; catat hue chip per modul | Ikon kotak biru seragam semua modul |
| A6 | **Status seragam tidak berulang per baris**: bila ≥90% baris berstatus sama, status hanya di ringkasan/filter | Hitung kemunculan frasa status (`tersedia 0 pcs`, `Gudang 4000`, `stok habis`, `Terlambat 13 hari`, `bulan lalu … Rp0`) per layar; di daftar seragam harus 0 per baris | Stok ×100, Kalibrasi, Laporan ×5 |
| A7 | **Satu daftar, satu isi**: tidak ada dua seksi menampilkan himpunan item yang sama | Bandingkan himpunan kode/nama antar seksi satu halaman; irisan >50% = gagal | Kalibrasi Jadwal = Daftar alat (12/12) |
| A8 | **Baris perhatian benar-benar satu baris** | Tinggi = satu baris teks (≤40px) **dan** Range teks = 1 baris; ganti ambang ≤64px | 2 baris, h=51 lolos ambang lama |
| A9 | **Redaksi terkunci di tempatnya**: frasa mandat ada di field yang dimaksud, bukan di mana saja | Selektor spesifik per field (helper di bawah field meter), bukan `innerText` halaman | Frasa ada di halaman, field berbeda |
| A10 | **Keadaan jujur**: tombol nonaktif terlihat nonaktif; hijau hanya untuk nilai/keberhasilan nyata | Tombol yang teksnya menyatakan belum bisa harus `disabled`/teredam terukur (kontras/opasitas); elemen ber-latar hijau harus memuat nilai ≠ `—` | Kirim tampak aktif; `—` di atas hijau |
| A11 | **Kosong menyusut**: kartu berisi `—` tidak seukuran kartu berisi data | Tinggi blok kosong ≤60% tinggi blok terisi sejenis, atau bentuk baris L4 | 4 sub-kartu `—` Beranda, 5 baris `—` Monitoring |
| A12 | **Overflow tetap 0** (assertion lama dipertahankan, tapi tidak lagi sendirian) | Seperti `probe.mjs:79-80,109-110` | — (sudah hijau; tidak cukup) |

### 4.3 Aturan implementasi yang menutup akar §1 dan §3

1. **Token/komponen spec dibangun dulu, layar sesudahnya.** Token semantik
   spec-visual §2.2, tingkat kartu §4, sistem ikon §6 masuk kode sebagai
   fondasi yang bisa ditunjuk file:baris; tambalan per layar tanpa fondasi
   itu ditolak di review. Laporan wajib memetakan spec → token/komponen →
   layar → screenshot (gerbang bukti skill AGENTS.md).
2. **`overflow-wrap:anywhere` dilarang pada angka dan kata status.** Hanya
   untuk kode material/alat panjang. Angka memakai `white-space:nowrap` +
   `tabular-nums` dan lebar kolom yang dirancang (acuan spec 88|128|88 di
   304px, atau bentuk daftar dua baris per spec-grafik §1.4) — bila tidak
   muat, kolom/font yang diubah, bukan angkanya yang dipatahkan.
3. **Uji ditulis sebelum perbaikan dan dibuktikan merah.** Tiap assertion
   A1–A11 pertama dijalankan pada build v1.8.0 sekarang dan hasilnya
   dicatat gagal; perbaikan diterima hanya bila assertion yang sama hijau
   tanpa melonggarkan ambang.
4. **Yang diukur adalah sifat mandat, bukan bentuk lama cacat.** Setiap
   kritik owner diterjemahkan jadi sifat yang bisa diuji (A2, A5, A6),
   bukan ketiadaan elemen lama (chip, frasa, hamburger).

---

## Penutup

Yang sudah benar dan wajib dipertahankan: pemisahan pantau≠input, hero per
role, perhatian sebaris + badge `99+`, donut keluar dari Beranda dan ramping
88px di Laporan Sparepart, kejujuran data basi, notifikasi 1000/994 dan
validasi menolak terbukti tidak berubah, tema gelap berfungsi. Perbaikan
berikutnya bukan redesign ulang — melainkan menutup daftar syarat PASS
Finish Gate + pemblokir Hana di bawah gerbang urutan §4.1 dan assertion
§4.2, supaya "selesai" berikutnya berarti terlihat selesai di screenshot
360px, bukan hanya hijau di probe.
