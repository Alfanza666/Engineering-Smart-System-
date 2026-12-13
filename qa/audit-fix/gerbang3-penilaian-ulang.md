# Gerbang 3 — Penilaian ulang UI Finish Gate ESS (mockup v2)

Role: UI Finish Gate Reviewer (`agency-agents/design/design-ui-finish-gate-reviewer.md`).
Tanggal: 13 Desember 2026 (WITA). Dinilai ulang: 3 wajib-perbaiki
`gerbang3-finish-gate.md` poin 4 terhadap `mockup-v2-laporan.md` +
`mockup/beranda-390-v2.html` + `mockup/grafik-states.html`, dengan melihat
sendiri `gerbang3-mockup-v2-berdampingan.png`, Beranda dan Grafik
320/390 terang/gelap (8 screenshot), berdampingan referensi owner
`~/workspace/user/files/209977_3_e246.png` (dilihat langsung).
`main.go` dan mockup tidak diedit.

**Lensa produk:** ESS = alat operasional plant Banjarmasin, jempol 390px.
Objek baca-pertama = "apa yang menunggu tindakan saya" (antrean), lalu angka
utility hari ini. Bukan dashboard SaaS generik, bukan etalase referensi.

## Format laporan owner — 7 poin

### 1. Tujuan
Memutuskan apakah 3 wajib-perbaiki mockup lama tertutup sehingga Fase 4 boleh
dibuka, dengan rasa referensi owner tanpa menyalin isi karangannya, dan syarat
teruji yang mengikat bila lulus bersyarat.

### 2. Temuan / akar masalah

**3 wajib-perbaiki lama — dinilai satu per satu dari screenshot, bukan laporan:**

| # | Wajib-perbaiki lama | Tertutup? | Bukti yang dilihat sendiri |
|---|---|---|---|
| 1 | Beranda 390 kode nyata urutan keputusan: sapaan → antrean ≤4 grup chip "{N} item" → 4 tile utility kartu putih → Biaya donut basis permintaan + sparkline → Pemakaian batang parsial 4 hari §4.9; ikon ICON2 asli chip netral, logo owner, tipografi spec, sentence case, "Lihat semua perhatian", pill makna benar, tren merah dua arah | **Ya, dengan 1 cacat tile (di bawah)** | Beranda 390 terang/gelap: sapaan → "Perlu perhatian / 17 item / Lihat semua perhatian" 4 grup (kalibrasi terlambat, pemakaian menunggu, stok habis, meter belum diisi) + "+2 kelompok lainnya", badge lonceng biru 17, chip biru muda netral berikon garis asli, logo ESS owner asli di topbar, pill Terlambat/Stok habis merah, Menunggu biru netral, Belum diisi kuning — semua berikon+label, tidak ada hijau untuk netral/peringatan. Donut 75% "dari total permintaan" + pill biru "Anggaran belum diatur" + caption pembilang/penyebut + "bukan pemakaian anggaran"; sparkline 7 hari titik berongga + segmen putus + titik emas hari ini. Batang 14 hari: 10 slot putus-putus di garis dasar, 4 batang di slot kalendernya, emas hari ini, garis rata-rata putus berlabel "Rata-rata Rp4,65 jt", caption cakupan. Tren utility merah dua arah berpanah + "vs kemarin (12 Des)". Judul sentence case "Biaya sparepart / Pemakaian utility" |
| 2 | Keadaan grafik sisanya: 1 hari, kosong di tengah, donut >100% "Lewat anggaran", 320+390 terang+gelap | **Ya** | Grafik 320/390 terang/gelap: 1 hari = tanda emas + "13 hari belum diisi, tidak digambar Rp0" + redaksi sparkline 1 hari; kosong di tengah = garis Gas LPG terputus pada 10 Des, area tidak menyeberang, penanda putus-putus "belum diisi" di garis dasar, rata-rata 372 kg dari 6 hari; donut 112% busur penuh berhenti 100% + pill "Lewat anggaran" + "Lewat anggaran Rp600.000 — bukan sisa negatif". Bonus yang juga benar: donut kosong "— belum ada permintaan" tanpa persen, pill Stok menipis kuning / Dalam anggaran hijau, lintas bulan berlabel basis setara |
| 3 | Screenshot berdampingan mockup vs referensi, penilai melihat sendiri | **Ya, dengan catatan bukti** | `gerbang3-mockup-v2-berdampingan.png` ada dan dilihat; sisi mockup hanya lipatan atas (antrean) dan nav bawah menimpa tile KPI di gambar komposit — perbandingan rasa terbaca, tetapi judul kartu Biaya tidak terbaca dari gambar berdampingan itu. Screenshot penuh 320/390 menutup kekurangan itu (judul terbaca di 320; di 390 tertimpa nav, lihat cacat bukti di bawah) |

**Rasa referensi tanpa salin terlarang — tercapai.** Yang terasa sama:
kartu putih radius lembut di atas latar biru-abu muda, chip ikon pastel,
angka besar vs label kecil, pill status berlabel, donut + sparkline dalam
kartu biaya, seg periode, bottom nav aksi tengah terangkat, sapaan bertanggal.
Yang tidak disalin: palet teal (diganti biru/emas owner), foto pabrik, label
Inggris, Active Maintenance/Overdue PM/WO 92%, budget Rp18,5 jt, alarm CP-02 —
grep penilai atas `mockup/*.html` untuk istilah/angka itu = **0 hit**.
Angka contoh mockup ditandai chip "Data contoh struktur — bukan data live"
di kedua halaman; itu penanda jujur, bukan metrik karangan yang menyamar.

**Slop — tidak ditemukan sebagai arah.** Tidak ada hero, gradasi dekoratif,
glass, badge hiasan, atau kartu metrik yang bisa milik produk apa pun: setiap
kartu terikat benda ESS nyata (LWBP/WBP, Gudang 4000, Admin Sparepart,
kalibrasi AUP-14001, POC, Gas LPG kg). Radius kartu 24 yang besar dan pill di
mana-mana adalah keputusan token yang sudah diputus gerbang lama
(konsentris 12+12), bukan default template yang lolos tanpa alasan.

**Cacat tersisa — nyata, tetapi kelasnya syarat Fase 4, bukan HOLD mockup:**

1. **Tile utility 390px terlalu sempit (cacat utama).** Di 390 terang/gelap,
   4 tile sebaris membuat satuan "kWh" dan "Liter" menyentuh/melewati tepi
   tile, sub Listrik membungkus 3 baris, tren membungkus 3–4 baris
   ("↑Naik / 2,5% / vs / kemarin / (12 Des)"). Ironisnya 320px justru benar:
   grid 2×2 (`beranda-390-v2.html:138`, breakpoint ≤359px) membuat semua
   satuan utuh dan tren 2 baris. Lebar utama owner (390) tidak boleh lebih
   buruk dari 320. Pola 4-sebaris ini tidak boleh disalin apa adanya ke Fase 4.
2. **Bukti screenshot full-page menipu mata.** Nav `position:fixed`
   (`beranda-390-v2.html:153`) tertangkap di tengah halaman pada semua
   screenshot Beranda dan menimpa tile KPI + judul "Biaya sparepart" di 390.
   Ini artefak tangkapan full-page, bukan bukti nav menutupi konten saat
   dipakai — tetapi juga bukan bukti sebaliknya. Gerbang 4 tidak boleh
   memakai tangkapan seperti ini sebagai bukti.
3. **Logo gelap lebih kecil dari logo terang.** `logo-dark.png` bertumpuk
   tampil jauh lebih kecil di topbar gelap 390; di 320 ikon aplikasi +
   "Plant Banjarmasin" justru rapi. Sudah diakui laporan pembuat poin 6;
   tetap jadi syarat, bukan temuan baru.
4. **Kepadatan antrean longgar + KPI mengulang antrean.** Baris antrean tinggi
   (judul + sub 2 baris + pill baris sendiri) sehingga lipatan pertama 390
   hanya sapaan + antrean; tile KPI di bawahnya mengulang dua hitungan yang
   sama (Menunggu persetujuan 5, Stok habis 7) yang baru saja dibaca.
   Referensi owner rapat; mockup ini longgar. Urutannya benar, densitasnya
   belum rasa referensi sepenuhnya.
5. **Detail grafik kecil:** teks "dari anggaran" menyentuh cincin donut 112%
   di 320/390; garis rata-rata putus-putus pada keadaan kosong-di-tengah
   melintasi celah hari kosong sehingga sekilas terbaca garis data yang
   menyeberang (label "Rata-rata 372 kg" menyelamatkannya); ikon Gas LPG
   (tetes berapi) mirip ikon Air PDAM (tetes) pada ukuran chip.
6. **Kontras gelap belum terukur di mockup.** Chip netral, pill, dan label
   mono caps "KEADAAN · …" terbaca di screenshot gelap, tetapi rasio pasangan
   yang dirender belum diukur — klaim laporan pembuat bersandar tabel spec,
   bukan pengukuran mockup.

### 3. Keputusan

**Verdict gerbang: LULUS BERSYARAT — Fase 4 DIBUKA.**

Alasan: ketiga wajib-perbaiki lama tertutup terbukti di screenshot yang
dilihat sendiri (poin 2), rasa referensi tercapai tanpa isi terlarang, dan
tidak ada slop arah. Cacat tersisa semuanya terukur dan bisa dikunci sebagai
syarat Fase 4 di bawah; menahan Fase 4 untuk mockup ketiga hanya mengulang
siklus gambar-preview yang dilarang owner — pembuktiannya sekarang harus
terjadi di kode nyata semua rute, dinilai Gerbang 4. Keputusan konflik
gerbang lama poin 3 tetap mengikat Fase 4 tanpa perubahan.

Syarat di poin 4 adalah bagian dari verdict: bila syarat tile utility 390
atau bukti screenshot dilanggar di implementasi, Gerbang 4 = TIDAK LULUS
tanpa perlu perdebatan ulang soal mockup ini.

### 4. Spesifikasi / verdict per area + syarat teruji Fase 4

| Area | Verdict |
|---|---|
| Wajib-perbaiki 1 (Beranda urutan keputusan) | **LULUS BERSYARAT** — syarat tile utility 390 |
| Wajib-perbaiki 2 (keadaan grafik 320/390 terang/gelap) | **LULUS** |
| Wajib-perbaiki 3 (berdampingan dilihat penilai) | **LULUS BERSYARAT** — syarat metode screenshot Gerbang 4 |
| Rasa referensi tanpa salin isi terlarang | **LULUS** (grep 0 hit + chip data contoh) |
| Slop template generik | **LULUS** |
| Warna makna / pill / tren / emas | **LULUS** (terang+gelap dilihat) |
| Tipografi spec di mockup | **LULUS** (h1 18, angka 16/600, input 16, sentence case — laporan ukur + screenshot) |

**Syarat teruji Fase 4 (mengikat; hijau semua baru Gerbang 4 lulus):**
- **Tile utility 360–430px:** satuan (kWh, m³, kg, Liter) utuh di dalam tile
  terukur (`scrollWidth ≤ clientWidth` per tile, nol teks melewati border),
  tren maks 2 baris termasuk basis. Cara bebas (2×2 seperti 320, atau satuan
  baris sendiri) — hasil ukurnya yang wajib, dibuktikan screenshot 390
  terang/gelap + probe DOM. Pola 4-sebaris mockup v2 dilarang disalin apa adanya.
- **Bukti screenshot Gerbang 4:** tangkapan viewport nyata (bukan full-page
  dengan nav fixed di tengah), 320/390/540/desktop × terang/gelap, termasuk
  posisi scroll bawah membuktikan nav tidak menutupi konten terakhir
  (padding bawah ≥ tinggi nav + safe-area, label Input utuh terukur).
- **Logo dua tema sama lebar tampil** di topbar 390 (ukur bounding box
  terang vs gelap, selisih ≤4px), aset owner asli tanpa recolor.
- **Kontras terukur pasangan yang dirender** terang+gelap: chip netral, pill
  tiap makna, label mono caps, teks muted di kartu — AA 4,5:1 teks normal,
  dilaporkan angka rasionya, bukan "terlihat terbaca".
- **Densitas Beranda 390×844:** antrean 4 grup + "+N kelompok lainnya"
  selesai di atas nav tanpa scroll, atau baris antrean dipadatkan sampai itu
  tercapai; tile KPI tidak mengulang hitungan antrean tanpa info baru
  (info barunya disebut di tile, seperti tertua/menipis sekarang, atau tile
  diganti). Dibuktikan screenshot viewport pertama.
- **Detail grafik:** teks tengah donut tidak menyentuh cincin di 320;
  garis rata-rata tidak terbaca menyeberangi hari kosong (putus di celah
  atau pola/label membedakannya tegas dari garis data); ikon Gas vs Air
  bisa dibedakan pada ukuran chip 390 (screenshot berdampingan dua tile).
- Seluruh syarat teruji Fase 4 gerbang lama poin 4 tetap berlaku utuh
  (probe overflow 16 rute, antrean/badge item, M4/L1/L2/L3/H1, grafik
  judul=aria=caption, grep tipografi/brand, regresi Gerbang 1–2), termasuk
  koordinator menyalin definisi H1/L2/L3 + M4 ke `matriks-temuan.md`
  sebelum Hana menutup ID.

### 5. Bukti — pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan penilai | Bukti yang bisa dicek |
|---|---|---|---|
| UI Finish Gate Reviewer (agency-agents) | Nilai layar/mockup nyata, bukan brief; HOLD jangan dilunakkan, PASS jangan ditahan tanpa temuan kritis; setiap temuan = perubahan teramati + syarat verifikasi; jangan salin referensi utuh, ekstrak polanya | LULUS BERSYARAT membuka Fase 4: 3 wajib-perbaiki tertutup di screenshot; cacat tersisa diubah jadi syarat terukur Gerbang 4, bukan mockup ketiga | Dokumen ini poin 2–4; 8 screenshot + berdampingan dilihat sendiri sesi ini |
| design-review | Squint test hierarki; konsistensi komponen/ikon satu keluarga; warna status konsisten; target sentuh ≥44; cek terang+gelap; screenshot temuan | Hierarki lulus (antrean objek pertama); ikon satu keluarga garis + chip netral konsisten; status warna konsisten dua tema; tile utility 390 gagal keterbacaan = syarat, bukan nitpick | Beranda/grafik 320/390 terang/gelap; `beranda-390-v2.html:137-138` grid 4 vs 2 kolom |
| web-quality-audit | Kontras AA 4,5:1; jangan warna-saja; pisahkan bukti runtime dari hipotesis sumber; target sentuh terukur | Pill/tren lulus karena ikon+label+panah+teks, bukan warna-saja; kontras gelap dinyatakan belum terukur (hipotesis spec ≠ bukti mockup) dan dijadikan syarat angka rasio | Screenshot pill/tren dua tema; laporan pembuat poin 6 pengakuan kontras; syarat poin 4 |
| better-interface | Eskalasi HIGH: konten terpotong/tak terjangkau di lebar sempit, makna warna-saja, warna semantik melawan makna; bukti file:line; peringkat dampak; review tanpa mutasi | Tidak ada makna warna-saja/semantik terbalik lagi (temuan HIGH lama tertutup); satuan tile melewati tepi di 390 = terpotong di lebar utama → syarat mengikat pertama; nav fixed di screenshot dipisahkan sebagai artefak bukti, bukan cacat UI | `beranda-390-v2.html:138,153`; screenshot Beranda 390 vs 320; grep istilah terlarang 0 hit |

Referensi vs mockup berdampingan (yang dilihat): referensi rapat, teal,
foto pabrik, KPI maintenance karangan di atas, alerts di bawah. Mockup
mengambil kerangka rasa (kartu putih, chip pastel, donut+sparkline, seg,
nav tengah) dalam biru/emas owner, membalik urutan urgensi jadi antrean
dulu, dan mengisi semua kartu dengan benda ESS nyata berlabel contoh.
Itu adaptasi pola, bukan salinan — sesuai aturan role.

### 6. Risiko & yang belum terverifikasi
- Mockup statis: perilaku (sheet Input, panel lonceng, seg periode, ketuk
  baris antrean, fokus keyboard) belum terbukti apa pun — seluruhnya beban
  Gerbang 4, bukan dianggap lulus dari gerbang ini.
- Desktop belum dinilai (mockup v2 mobile saja, sesuai verdict lama);
  hierarki desktop dinilai Gerbang 4 dari implementasi.
- Definisi H1/L2/L3 di matriks: status terakhir verdict lama masih
  BLOCKED-DEFINISI; penilaian ulang ini tidak memeriksa matriks — koordinator
  wajib memastikan salinannya sebelum integrator/Hana menutup ID.
- Angka contoh mockup (utility, donut, batang) mirip pola referensi karena
  memang contoh struktur; risiko terbesar Fase 4 adalah angka contoh ikut
  terbawa ke live — syarat gerbang lama (data nyata, hari kosong ≠ nol,
  grep istilah terlarang) adalah pagarnya.

### 7. Langkah berikut / gerbang
1. Fase 4 dibuka: integrator mengimplementasikan semua rute mengikuti
   keputusan gerbang lama poin 3 + mockup v2 sebagai acuan visual, dengan
   syarat poin 4 dokumen ini mengikat (terutama tile utility 390).
2. Koordinator menyalin definisi H1/L2/L3 + M4 ke matriks; Hana menulis uji
   penutup dari syarat teruji (RED dulu), termasuk probe satuan tile dan
   kontras terukur.
3. Gerbang 4 = screenshot viewport 320/390/540/desktop terang/gelap semua
   rute berubah + probe syarat + regresi Gerbang 1–2, dinilai Finish Gate +
   Accessibility + Hana sendiri-sendiri. Luna melihat screenshot 390 sendiri
   sebelum hasil diteruskan ke Alif.
