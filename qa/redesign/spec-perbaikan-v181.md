# Spesifikasi Perbaikan Visual ESS v1.8.1

Tanggal: 13 Des 2026 · Peran: UI Designer · Sifat: **spesifikasi saja, tanpa kode
produksi, tanpa deploy**. Menutup HOLD `gerbang-akhir-finish.md` dan NEEDS WORK
`gerbang-akhir-hana.md` terhadap mandat
`Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md` dan referensi
`209977_3_e246.png` (Soft Industrial Premium).

Kunci yang tidak berubah: logika, angka, validasi, notifikasi per role,
peringatan kebasian, IA pantau ≠ input, CM/PM/WO HOLD, tidak mengarang
stok/anggaran/metrik. Yang diubah hanya penyajian. Semua ukuran di bawah
adalah syarat terukur, bukan saran: implementasi yang melanggar satu angka
di §7 belum lulus.

Akar masalah yang diperbaiki dokumen ini, dinyatakan terang-terangan:
spesifikasi grafik sebelumnya **melarang `white-space:nowrap`** dan hanya
menguji `scrollWidth ≤ clientWidth`. Hasilnya tabel "tidak geser" tercapai
dengan mematahkan angka di tengah (`Rp12.1 / 18.696`, 24/24 sel di 360px dan
390px menurut ukur ulang Hana). Aturan itu **dicabut** oleh §1 dokumen ini.

---

## 1. Laporan Utility & POC di 360–390px: angka tidak pecah tengah

### 1.1 Aturan keras token angka

1. Setiap token angka (uang, POC, tanggal, kode WO) adalah **satu unit tak
   terpisah**: `white-space:nowrap`, `font-variant-numeric:tabular-nums`,
   `overflow-wrap:normal`, `word-break:normal`. Dilarang `break-all`/
   `anywhere` pada sel angka; `overflow-wrap:anywhere` hanya untuk nama/kode
   material panjang di kolom nama.
2. Bila token tidak muat, yang dikorbankan adalah **formatnya** (ringkas,
   §1.3) atau **layoutnya** (kartu, §1.2) — tidak pernah keutuhan token.
3. Angka tidak pernah diperkecil di bawah 13px demi muat. Di bawah 13px
   keterbacaan operator kalah; pindah layout, bukan pindah ukuran font.

### 1.2 Layout: daftar-kartu ≤430px, tabel ≥431px

Di 360px anggaran nyata: 360 − padding halaman 32 = 328px kartu;
− padding kartu 28 (14×2) = **300px isi**. Tabel 3 kolom dengan angka penuh
membutuhkan ±64 (tanggal) + 118 (biaya) + 76 (POC) + 16 (jarak) = 274px —
muat di atas kertas, tetapi rapuh terhadap angka yang lebih besar bulan
depan. Maka keputusan: **≤430px bukan tabel, melainkan daftar baris-kartu**;
≥431px tabel 3 kolom utuh. Keduanya dari data yang sama.

Baris-kartu per hari (tinggi 56px, pemisah 1px, tanpa kartu di dalam kartu):

```
┌────────────────────────────────────────────┐
│ 10 Des            Rp12,12 jt        ›      │  baris 1: tanggal 14px/600 kiri,
│ Rabu              12.220 pcs               │  biaya 15px/700 kanan nowrap
└────────────────────────────────────────────┘  baris 2: hari 12,5px muted kiri,
                                                POC 13px muted kanan nowrap
```

- Grid dua kolom: `minmax(72px,auto) 1fr`, kolom kanan rata kanan,
  `min-width:0` hanya di kolom kiri (nama/hari boleh memendek, angka tidak).
- Hari kosong: satu baris `10 Des · Belum diisi` membentang dua kolom,
  teks muted + titik kuning 8px (perhatian), **tanpa** `Rp0`, tanpa
  "Belu/m diisi". Keadaan kosong adalah informasi, bukan angka nol.
- Baris total terpisah di kaki kartu, latar `--bg-surface-2`, format penuh
  satu baris: `Total 7 hari · 5 terisi` kiri, `Rp137.395.117` kanan 15px/700
  nowrap (13 karakter tabular 15px ≈ 117px, muat di 300px isi). Bila total
  ≥ Rp1 miliar, total ikut format ringkas §1.3 dan nilai penuh pindah ke
  panel detail ketuk.
- Ketuk baris → panel detail hari itu (nilai penuh tiap meter, POC penuh).
  Ini jalan kembali ke nilai presisi, syarat wajib format ringkas.

Laporan POC memakai pola sama: baris 1 tanggal + `12.220 pcs` tebal kanan,
baris 2 hari + delta terhadap rata-rata (`+3,1% dari rata-rata`) muted.
22 sel multi-baris yang ditemukan Hana di Laporan POC 360px hilang karena
tidak ada lagi sel sempit.

Laporan Sparepart: angka utama hero `Rp1.484.000` tidak boleh patah.
Hero memakai `font-size:clamp(24px, 7.5vw, 32px)` + nowrap; di 360px =
27px, 11 karakter tabular ≈ 178px < 300px isi. Donut 88px tetap, tetapi
di ≤430px donut dan angka **bertumpuk vertikal** (angka di atas, donut +
legenda di bawah), tidak berdampingan memperebutkan lebar.

### 1.3 Format ringkas uang (hanya di daftar/tabel sempit)

| Nilai | Tampil di daftar | Nilai penuh di |
|---|---|---|
| < Rp1 jt | `Rp850.000` (penuh) | — |
| Rp1 jt – < Rp1 M | `Rp12,12 jt` (2 desimal, koma desimal Indonesia) | panel detail ketuk + `aria-label` |
| ≥ Rp1 M | `Rp1,25 M` | panel detail ketuk + `aria-label` |

- Dua desimal wajib: `Rp12,1 jt` membuang presisi yang masih muat
  (`Rp12,12 jt` = 10 karakter ≈ 78px pada 15px tabular).
- Format ringkas **dilarang** di hero, total (selama muat), panel detail,
  dan unduhan. Ringkas adalah alat layout daftar, bukan pengganti angka.
- Setiap nilai ringkas membawa `aria-label` nilai penuh agar pembaca layar
  tidak menerima angka yang lebih kasar dari yang dilihat mata.

### 1.4 Kepala kolom (≥431px) dan caption

Kepala: `Tanggal | Biaya utility | POC`, 12,5px/600 muted, sentence case,
tanpa huruf kapital berletter-spacing. Satuan pindah ke caption di atas
daftar: `7 hari terakhir · biaya dalam rupiah, POC dalam pcs`. Kepala
`POC (PCS )` yang ikut pecah tidak akan ada lagi karena satuan tidak lagi
di kepala kolom.

---

## 2. Label grafik tidak bertabrakan

Cacat: label `Rata-rata Rp12,49 jt` dan `rata-rata hari tercatat 3.195 kWh`
menimpa batang dan garis putus-putus di Laporan, Laporan Utility, dan tren
Monitoring Utility, di 360px maupun 540px.

### 2.1 Keputusan: label rata-rata keluar dari area plot

1. Teks rata-rata **tidak digambar di dalam plot sama sekali**. Ia pindah ke
   baris legenda di atas grafik, satu baris 13px:
   `— — Rata-rata Rp12,49 jt/hari` (contoh garis putus 16px + teks).
   Garis putus-putus tetap di plot; artinya dijelaskan legenda, bukan label
   melayang yang berebut tempat dengan batang tertinggi.
2. Nilai per batang **tidak dilabeli semua**. Hanya batang terpilih/hari ini
   yang menunjukkan nilai, dan itu pun di panel detail di bawah grafik
   (ketuk per hari yang sudah bekerja), bukan teks di atas batang.
3. Sumbu Y: maksimum **3 tick** (`0`, tengah, atas), format ringkas
   (`Rp6 jt`), 11,5px muted, lebar zona sumbu tetap 40px. Sumbu X: label
   tanggal ditipiskan menurut lebar — jumlah label maksimum
   `floor(lebarPlot / 44)`; di 360px (plot ±260px) = 5 label dari 7–14 hari,
   selalu menyertakan hari pertama, hari ini, dan hari terpilih. Label
   tidak pernah diputar miring; yang dikorbankan jumlahnya, bukan sudutnya.
4. Zona aman plot: padding atas 16px di atas batang tertinggi, agar garis
   rata-rata yang dekat puncak tidak menyentuh tepi kartu. Skala Y atas =
   `max(batang, rata-rata) × 1,12`, dibulatkan ke tick rapi.
5. Warna batang: biru `#00268C` seri utama; hari ini isian kuning
   `#E9B44C` dengan teks legenda "hari ini" (satu arti kuning: penanda hari
   ini); hari belum diisi = batang kosong bergaris putus-putus setinggi
   penanda 4px, **bukan** batang Rp0; hari terpilih = biru lebih gelap +
   penanda segitiga kecil di bawah sumbu. Warna tidak pernah satu-satunya
   pembeda: terpilih dan hari ini juga disebut teks di panel detail.

### 2.2 Uji tabrakan yang wajib ada di probe

Probe menghitung kotak pembatas (bounding box) setiap elemen teks di dalam
SVG grafik dan gagal bila ada dua kotak teks beririsan, atau kotak teks
beririsan dengan batang/garis rata-rata. Ini menggantikan penilaian mata
yang selama ini melewatkan tabrakan di dua lebar sekaligus.

---

## 3. Stok tanpa pengulangan per baris

Cacat: chip hilang, tetapi pengulangan berpindah bentuk — `tersedia 0 pcs`
tebal + `Gudang 4000` di 100 baris sekaligus; ringkasan membungkus 3 baris
di Monitoring Sparepart, 2 baris di Stok.

### 3.1 Prinsip: status seragam disebut sekali, baris hanya membawa beda

1. **Bilah ringkasan satu baris** di atas daftar, 13,5px, nowrap dengan
   pemendekan terkendali: `982 habis · 18 tersedia · Gudang 4000`.
   Gudang disebut di sini saja; baris hanya menyebut lokasi bila lokasinya
   **berbeda** dari gudang bawaan ringkasan.
2. **Kepala kolom daftar** (sekali, bukan per baris): `Material` kiri,
   `Tersedia` kanan, 12,5px muted. Satuan `pcs` pindah ke caption
   (`stok dalam pcs`). Baris kanan hanya **angka**: `0`, `12`, tabular,
   rata kanan, lebar kolom tetap 56px. Tidak ada kata `pcs`, tidak ada
   `stok habis`, tidak ada chip di baris mana pun.
3. Angka `0` tampil muted 400 (bukan tebal merah berulang 982 kali);
   angka > 0 tampil 600 tinta utama. Pengecualian yang benar-benar perlu
   mata: stok menipis di atas nol (≤ ambang yang sudah ada di logika)
   mendapat titik kuning 8px di samping angka — penanda hanya untuk yang
   berbeda dari keadaan dominan, sesuai mandat "status cukup di ringkasan
   dan filter".
4. Filter pil dengan hitungan: `Semua 1.000 · Habis 982 · Tersedia 18`.
   Pil tidak boleh terpotong seperti `Ditol…` di Riwayat Pemakaian: baris
   pil boleh geser horizontal **dengan petunjuk** (pil terakhir terpotong
   setengah + bayangan tepi), atau membungkus dua baris utuh. Terpotong
   tanpa petunjuk = gagal.
5. **Render bertahap**: 30 baris pertama, lalu tombol `Tampilkan 30 lagi`
   (atau muat saat gulir) + teks `Menampilkan 30 dari 982`. Merender 100
   baris sekaligus dilarang; pencarian menyaring dari seluruh data, bukan
   dari yang sudah terender.
6. Baris: tinggi 56px, nama material maks 2 baris (ellipsis baris kedua,
   nama penuh di detail ketuk), kode 12,5px muted satu baris di bawah nama,
   pemisah 1px antar baris, tanpa kartu per baris, tanpa chip ikon per
   baris. Pencarian adalah bilah tersendiri di atas kartu daftar, bukan
   tertanam di dalam kartu.
7. Monitoring Sparepart memakai baris yang sama persis (satu komponen
   daftar material), hanya tanpa aksi. Ringkasannya satu baris yang sama;
   membungkus 3 baris berarti teks ringkasan dipendekkan, bukan font
   dikecilkan.

---

## 4. Kalibrasi tanpa daftar ganda

Cacat: `Jadwal` dan `Daftar alat` menampilkan 12 alat yang sama dua kali;
chip `Terlambat 13 hari`/`Terjadwal` berulang tiap baris.

1. **Satu daftar**, diurutkan jatuh tempo terdekat. Dua tampilan lama
   dilebur; tidak ada tab Jadwal/Daftar alat.
2. **Pengelompokan membawa status, baris tidak**: kepala kelompok
   `Lewat tempo · 6 alat` (teks merah `#B42318` 13px/600),
   `30 hari ke depan · 4 alat`, `Berikutnya · 2 alat`. Di dalam kelompok
   lewat tempo, baris tidak lagi memakai chip `Terlambat …`; cukup tanggal
   jatuh tempo + `13 hari lewat` sebagai teks baris kedua (angka harinya
   memang berbeda per alat, jadi itu informasi, bukan pengulangan) dan
   garis aksen kiri 3px merah. Baris normal: tanggal saja, tanpa chip
   `Terjadwal` — terjadwal adalah keadaan bawaan, tidak perlu diumumkan
   12 kali.
3. Bilah ringkasan satu baris: `12 alat · 6 lewat tempo · berikut 26 Jan`.
   Filter pil `Semua · Lewat tempo · 30 hari` menyaring daftar yang sama.
4. Baris 60px: chip ikon `crosshair` 36px (§5), nama alat 14,5px/600 satu
   baris ellipsis, kode alat 12,5px muted, kanan tanggal jatuh tempo
   tabular nowrap + hari relatif muted di bawahnya. Ketuk → detail
   (riwayat, sertifikat, kode lengkap); kode panjang tidak dipajang penuh
   di daftar.
5. Kelompok kosong tidak dirender (tidak ada kepala `Lewat tempo · 0`).

Pola yang sama berlaku untuk duplikasi lain yang ditemukan gerbang: chip
`Belum lengkap` di Beranda dihapus (baris perhatian sudah mengatakannya),
subjudul Barang Masuk tidak diulang sebagai judul kartu, daftar meter di
Laporan tidak mengulang `bulan lalu (tgl 1–13) Rp0` lima kali — basis
perbandingan disebut sekali di caption kelompok, baris meter hanya angka.

---

## 5. Ikon khas per modul, chip pastel

Cacat: semua modul ikon garis generik di kotak biru pucat yang sama;
identitas rubrik Cindy 2/10 belum selesai. Referensi menunjukkan caranya:
chip pastel **berbeda hue per modul**, ikon khas terbaca sekilas
(petir kuning = listrik, tetes biru = air, api oranye = gas, pompa hijau =
solar; kubus biru = stok, centang hijau = selesai). ESS mengambil polanya,
bukan teal-nya: hue pastel diturunkan mengelilingi biru Sari Roti.

### 5.1 Aturan chip

- Chip 40×40px, radius 12px, ikon Lucide 20px, stroke 1,8, `currentColor`.
  Di baris daftar padat chip 36px/ikon 18px. Chip hanya di menu modul,
  kartu fokus, dan kepala kelompok — **bukan** di setiap baris daftar stok.
- Pastel = **identitas navigasi saja**. Warna jenuh (merah/kuning/hijau
  status) tetap satu arti untuk status; chip pastel tidak pernah berubah
  warna karena status, kecuali Kalibrasi lewat tempo memakai aksen garis
  kiri (§4), bukan mengganti chip. Ini pengecualian tertulis terhadap
  "satu warna satu arti": pastel desaturasi untuk pengenalan modul, jenuh
  untuk keadaan.
- Tema gelap: latar chip = hue yang sama pada alpha 16–20% di atas
  permukaan gelap, ikon diterangkan satu langkah; pasangan diukur ulang
  kontrasnya (§7), bukan dibalik membabi buta.
- Satu pustaka (Lucide), tanpa emoji sebagai ikon, ikon dekoratif
  `aria-hidden`, tombol ikon-saja berlabel aksesibel. Nama ikon diverifikasi
  terhadap versi Lucide terpasang; pengganti harus tetap unik per modul.

### 5.2 Peta modul → ikon → chip

| Modul / layar | Ikon Lucide | Chip latar / ikon | Alasan pembeda |
|---|---|---|---|
| Beranda | `house` | `#E3E9FA` / `#00268C` | rumah; aktif nav = terisi |
| Monitoring Utility | `gauge` | `#E0F2FE` / `#0369A1` | meteran, bukan grafik |
| Monitoring Sparepart | `package-search` | `#E0F2FE` / `#0369A1` | pantau + cari |
| Stok Sparepart | `boxes` | `#EDE9FE` / `#5B21B6` | tumpukan stok, beda dari pantau |
| Input Utility | `clipboard-pen-line` | `#FEF3C7` / `#B45309` | kerja menulis; kuning = perlu diisi |
| Pemakaian Sparepart | `package-minus` | `#FFEDD5` / `#9A3412` | barang keluar |
| Input POC | `factory` | `#E4F2E9` / `#0F6B3A` | hasil produksi, bukan labu lab generik |
| Barang Masuk | `package-plus` | `#E4F2E9` / `#0F6B3A` | barang masuk, pasangan minus |
| Penyesuaian Stok | `scale` | `#FEF3C7` / `#B45309` | timbang/koreksi |
| Kalibrasi | `crosshair` | `#FBECEA` / `#B42318` | ketepatan alat |
| Laporan | `file-chart-column` | `#E3E9FA` / `#00268C` | dokumen + grafik |
| Riwayat Utility | `calendar-clock` | `#EEF2F7` / `#52657C` | waktu pembacaan |
| Riwayat Pemakaian | `receipt-text` | `#EEF2F7` / `#52657C` | catatan keluar, beda dari riwayat utility |
| Riwayat Barang Masuk | `package-check` | `#EEF2F7` / `#52657C` | penerimaan terkonfirmasi |
| Riwayat POC | `clipboard-list` | `#EEF2F7` / `#52657C` | daftar hasil harian |
| Perlu perhatian | `triangle-alert` | `#FBF0D3` / `#B45309` | bukan lonceng kedua |
| Notifikasi | `bell` | — (topbar) | badge merah hanya bila ada isi nyata |
| Semua modul | `layout-grid` | — | menggantikan hamburger |
| Profil | `circle-user-round` | — | |
| Pengaturan | `sliders-horizontal` | `#EEF2F7` / `#52657C` | |
| Pengguna | `users` | `#EDE9FE` / `#5B21B6` | |
| Anggaran | `wallet` | `#E4F2E9` / `#0F6B3A` | |
| Tarif | `tags` | `#FEF3C7` / `#B45309` | |
| Pengaturan meter | `ruler` | `#E0F2FE` / `#0369A1` | beda dari `gauge` pantau |
| Impor | `file-up` | `#EEF2F7` / `#52657C` | |
| Input cepat (tengah nav) | `plus` | lingkaran `#00268C` 56px, ikon putih | satu aksi primer global |
| Listrik / Air / Gas / Solar | `zap` / `droplets` / `flame` / `fuel` | kuning / langit / oranye / hijau pastel seperti referensi | khas per komoditas |

Baris menu Semua modul: chip + nama 15px/600 + keterangan singkat satu baris
13px muted + chevron 18px muted; tinggi baris 64px. Ruang kosong besar di
kanan dan baris terlalu tinggi (kritik Cindy) tertutup oleh keterangan itu.

Monitoring Utility yang dinilai "paling generik" (lima `—` datar tanpa
ikon/status) memakai kartu per meter: chip komoditas §5.2, nama meter,
angka besar atau `—` dengan keterangan `Terlambat · terakhir 10 Des`,
delta kecil bila ada. Kosong tetap anggun dan jujur, tetapi khas.

---

## 6. Rasa referensi: hierarki, kepadatan, ketenangan, palet

Yang diambil dari `209977_3_e246.png` adalah **rasa dan hierarki**, bukan
metrik, bukan teal, bukan CM/PM/WO: satu fokus besar di atas, kartu putih
di latar pucat biru-abu, chip ikon pastel khas, angka besar + delta kecil,
kedalaman lembut, napas spasi antar kelompok, nav bawah dengan aksi tengah.

### 6.1 Hierarki dan bobot kartu

- Satu hero per layar (angka/fokus role) 32px/700 tabular; judul bagian
  17px/650; badan 14–15px; keterangan 12,5–13px muted. Tidak ada teks di
  bawah 12px; keterangan mandat 12–13px adalah lantai, bukan target.
- Tiga bobot kartu, tidak lebih: **hero** (putih, radius 16px, bayangan
  lembut `0 8px 24px rgba(0,38,140,.07)` + border 1px), **bagian** (putih,
  radius 16px, border saja), **baris daftar** (tanpa kartu, pemisah 1px di
  dalam satu kartu bagian). Kartu di dalam kartu dilarang; sub-kartu
  utility referensi diterjemahkan jadi sel grid berlatar `--bg-surface-2`
  radius 12px, bukan kartu berbayang di dalam kartu berbayang.
- Radius: kartu 16px, chip/sel 12px, tombol 10px, pil filter penuh.
  Radius dalam = radius luar − padding, agar sudut bersarang tetap rapi.
- Spasi skala 4/8/12/16/20/24: padding halaman 16px, padding kartu 16px
  (hero 20px), jarak antar kelompok 20–24px, dalam kelompok 8–12px —
  antar kelompok selalu ≥2× dalam kelompok, inilah "napas" referensi.
- Kepadatan: baris daftar 56–64px, target sentuh ≥44px, satu aksi primer
  terisi biru per layar. Ketenangan datang dari sedikitnya bobot yang
  bersaing, bukan dari mengosongkan layar: layar padat data (Stok) tetap
  tenang karena barisnya seragam dan statusnya disebut sekali.

### 6.2 Palet Sari Roti

| Token | Nilai | Peran tunggal |
|---|---|---|
| `--accent` | `#00268C` | dasar brand, aksi primer, seri grafik utama, nav aktif |
| `--bg-app` / `--bg-surface` | `#F2F5FA` / `#FFFFFF` | ruang pucat / kartu putih |
| `--text-primary` / `--text-secondary` | `#1D2C52` / `#52657C` | angka & judul / keterangan |
| Kuning isian / teks / lembut | `#E9B44C` / `#B45309` / `#FBF0D3` | perhatian, penanda hari ini, garis brand tipis 3px |
| Merah / lembut / teks di lembut | `#E30613` / `#FBECEA` / `#7A1F1A` | bahaya, lewat tempo, badge notifikasi |
| Hijau teks / lembut | `#0F6B3A` / `#E4F2E9` | berhasil, dalam batas, delta membaik |

- Anggaran aksen: kuning + merah bersama ≤±5% luas layar. Aksen tipis dan
  berulang dengan arti sama — garis 3px di login/hero, titik hari ini,
  baris perhatian — bukan dekorasi acak per kartu.
- Semua warna lewat token semantik di `:root`/blok tema; tidak ada hex
  literal di komponen. Gelap: latar `#0B1220`, permukaan `#131E33`, aksen
  diterangkan `#8FA8F0`, chip pastel alpha (§5.1); tiap pasangan teks/latar
  diukur ≥4,5:1 (teks kecil) sebelum lulus, termasuk chip pastel gelap.
- Keadaan tidak menyesatkan (temuan gerbang): tombol nonaktif diredam
  (latar `--bg-surface-2`, teks muted, tanpa bayangan) sampai syaratnya
  terpenuhi; hijau hanya untuk nilai/keberhasilan nyata, tidak pernah di
  bawah nilai kosong `—`; sorotan nav mengikuti pintu masuk sebenarnya
  (Perlu perhatian menyorot lonceng/Beranda, bukan `Lainnya`).

### 6.3 Tipografi

Satu keluarga sans antarmuka yang sudah dipakai ESS; skala semantik
`hero 32/36 · judul 17/22 · badan 14/20 · keterangan 12,5/17`, bobot
400/600/700 saja. Angka yang berubah dan kolom angka selalu tabular;
angka di prosa proporsional. Judul memakai `text-wrap:balance`, paragraf
`pretty`; label/pil/badge nowrap; pemotongan teks selalu punya jalan
kembali (detail ketuk). Kepala kolom dan label sentence case, tanpa
eyebrow huruf kapital berletter-spacing. Input 16px di mobile agar tidak
memicu zoom otomatis.

---

## 7. Gerbang bukti v1.8.1 (syarat PASS)

1. **Token angka utuh**: probe Range pada Laporan Utility, Laporan POC,
   Laporan Sparepart di 360px dan 390px — setiap token angka tepat 1 baris
   (0 sel multi-baris; pembanding cacat lama 24/24 dan 22 sel), dan
   `scrollWidth ≤ clientWidth` tetap. Screenshot 360/390/540 × terang/gelap.
2. **Grafik tanpa tabrakan**: uji irisan kotak teks §2.2 hijau di tiga
   grafik (Laporan, Laporan Utility, tren Monitoring Utility) 360 + 540px.
3. **Tanpa pengulangan**: probe teks — frasa `tersedia 0 pcs`, `Gudang 4000`
   di baris, chip status per baris stok/kalibrasi = 0 kemunculan di daftar;
   baris terender awal Stok ≤30; Kalibrasi tepat satu daftar alat.
4. **Ikon khas**: screenshot Semua modul + Beranda + Monitoring Utility
   360px; tidak ada dua modul berbagi ikon yang sama; tidak ada kotak biru
   seragam.
5. **Layar yang belum dinilai** wajib screenshot sesudah: Laporan POC,
   Semua modul, Profil, sheet Input cepat, Riwayat Utility/POC/Barang
   Masuk, Penyesuaian (360/540 × terang/gelap), lalu nilai ulang hanya
   layar TIDAK LULUS + belum dinilai.
6. **Logika tidak berubah**: probe lama tetap hijau (notifikasi per role,
   validasi menolak, kebasian, angka kunci) — perbaikan visual tidak
   menyentuh logika, dan itu dibuktikan, bukan diklaim.
7. Kontras pasangan baru (chip pastel terang/gelap, kuning di putih hanya
   isian) terukur dan tercatat; target sentuh ≥44px; fokus keyboard
   terlihat; `prefers-reduced-motion` dihormati.

---

## 8. Pemetaan skill → aturan → keputusan

| Skill / role | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| UI Designer (agency-agents `design-ui-designer.md`) | Design system dulu: token, komponen, hierarki sebelum layar; handoff terukur; WCAG AA bawaan | Token §6.2, bobot kartu §6.1, peta ikon §5.2, gerbang terukur §7 |
| ui-ux-pro-max | Prioritas: aksesibilitas & sentuh kritis; layout mobile-first tanpa geser horizontal; teks badan tidak <12px; grafik berlegenda, tidak mengandalkan warna saja | Lantai 12px §6.1, target ≥44px, legenda rata-rata §2.1, pembeda non-warna §2.1/§3 |
| hallmark | Semua warna/font lewat token; tanpa eyebrow kapital berletter-spacing; tanpa kartu di kartu; `overflow-x:clip`; fokus terlihat; metrik tidak dikarang | Token semantik §6.2, kepala kolom sentence case §1.4, sel grid bukan kartu bersarang §6.1 |
| no-slop-ui | Radius kartu 8–12px, bayangan tipis, spasi skala 4/8/12/16/24/32, ikon 16–20px satu keluarga, tanpa gradien/glassmorphism, warna proyek yang ada lebih dulu | Radius dibatasi 16/12/10 (§6.1, kompromi tertulis dengan referensi), palet Sari Roti yang sudah hidup, Lucide tunggal; chip pastel adalah pengecualian terukur terhadap "ikon tanpa latar dekoratif" karena mandat referensi owner memintanya |
| better-layout | Kelompokkan dengan spasi bukan garis; urut kepentingan; satu aksi primer per layar; petunjuk konten tersembunyi; rencanakan pemotongan | Antar kelompok ≥2× dalam kelompok §6.1, pil terpotong wajib berpetunjuk §3.1, render bertahap berlabel hitungan §3.1 |
| better-ui | Bayangan untuk elevasi, border untuk struktur; radius luar = dalam + padding; ketebalan stroke ikon mengikuti bobot teks | Hero berbayang, bagian berborder, baris berpemisah §6.1; stroke 1,8 di chip §5.1 |
| better-colors | Ramp dan token semantik bernama peran; satu warna satu arti; kontras diukur pada pasangan terender; token hanya dalam perannya | Peran tunggal §6.2 + pengecualian pastel tertulis §5.1; pengukuran wajib §7.7 |
| chart-designer | Rasio tinta-data tinggi; label langsung seperlunya; legenda jelas; hindari label yang mengotori plot | Label rata-rata ke legenda, nilai hanya terpilih, 3 tick Y §2.1 |
| d3-viz | Margin konvensional, skala band/linear, ukuran responsif dari lebar wadah, aksesibilitas grafik | Zona sumbu tetap, penipisan tick menurut lebar plot, skala Y berpadding §2.1 |
| better-typography | Angka tabular untuk nilai berubah/kolom; nowrap label & badge; bungkus disengaja (`balance`/`pretty`); lantai ukuran; potong dengan jalan kembali | Token angka nowrap+tabular §1.1, skala §6.3, nilai penuh via detail §1.2–1.3 |

Di luar spec ini: perubahan logika/IA, deploy, dan layar CM/PM/WO (HOLD).
Implementasi mengikuti dokumen ini; penyimpangan angka §1–§6 dicatat di
laporan fase dengan alasan, bukan dilakukan diam-diam.
