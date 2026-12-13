# Gerbang 5 — UI Finish Gate ESS v1.7.0 (penilai independen, bukan pembuat)

Role: UI Finish Gate Reviewer (`agency-agents/design/design-ui-finish-gate-reviewer.md`).
Tanggal: 13 Desember 2026 (WITA). Dinilai: v1.7.0 staging/live dari
`fase4-shots/` (28 berkas) — dilihat sendiri: referensi owner
`~/workspace/user/files/209977_3_e246.png`, `berdampingan-referensi-beranda.png`,
Beranda 390 terang/gelap + bawah terang/gelap, Laporan terang/gelap,
Input Utility terang/gelap, Stok Sparepart terang/gelap, Kalibrasi,
Monitoring, Login, desktop Beranda terang/gelap. Spec Fase 3 (6 berkas),
syarat Gerbang 3 (`gerbang3-finish-gate.md` + `gerbang3-penilaian-ulang.md`
poin 4), `laporan-fase4.md`, `fase4-probe-results.json` (49/49).
Render staging sendiri: binary `ess-go-fase4` lokal port 3377, data QA
terpisah, login UI, screenshot + ukur DOM 1280×900 dan 390×844 →
`gerbang5-desktop1280-render-sendiri.png`. `main.go` tidak diedit.

**Lensa produk:** ESS = alat operasional plant Banjarmasin, jempol 390px,
desktop untuk admin/SPV. Objek baca-pertama = "apa yang menunggu tindakan
saya" (antrean), lalu angka utility hari ini. Bukan dashboard SaaS generik,
bukan etalase referensi.

## Format laporan owner — 7 poin

### 1. Tujuan
Memutuskan apakah v1.7.0 yang sudah live layak dinyatakan selesai secara
visual (finish gate), per layar LULUS/TIDAK, terhadap spec Fase 3, syarat
teruji Gerbang 3, dan rasa referensi owner tanpa menyalin isi karangannya.

### 2. Temuan / akar masalah

**Temuan kritis — Beranda desktop rusak, probe hijau menutupinya.**
`desktop-beranda.png` dan `desktop-gelap-beranda.png` sama-sama rusak, dan
render staging sendiri mereproduksinya persis
(`gerbang5-desktop1280-render-sendiri.png`): tanggal "Minggu, 13 Des 2026"
bertumpuk dengan "Selamat siang, Administrator" di kolom sempit; kartu
Biaya sparepart terpotong kiri ("…iaya …parepart", "…0.000", teks kolom
sempit bertumpuk, garis kartu berlapis di tepi kiri). Ukur DOM render
sendiri 1280: judul sapaan `clientWidth 0 / scrollWidth 117`, judul
"Biaya sparepart" `clientWidth 66 / scrollWidth 74` — konten terpotong di
dalam kartu, bukan overflow dokumen (`scrollWidth == clientWidth 1280`).
Itulah sebabnya probe H1-terang/gelap-1280 PASS: probe hanya mengukur
overflow horizontal dokumen, bukan clipping/overlap internal. Klaim
laporan Fase 4 "overflow 16 rute … 1280 terang+gelap = 0" benar secara
harfiah dan menyesatkan sebagai bukti selesai — screenshot desktop yang
dilampirkan pembuat sendiri sudah memperlihatkan kerusakan ini, artinya
screenshot itu tidak benar-benar dilihat sebelum deploy. Ini kelas
kegagalan yang sama dengan akar ESS Go 10 Des: bukti ada, tidak dilihat.

**Yang sudah benar dan dipertahankan (Keep) — mobile 390:**
- Urutan keputusan benar: sapaan → antrean 4 grup + "+2 kelompok lainnya"
  → KPI → Biaya → Pemakaian utility. Badge lonceng 9 = chip "9 item"
  (probe Q-1). Pill makna benar dua tema (Terlambat/Stok habis merah,
  Menunggu biru netral, Belum lengkap kuning), ikon+label, bukan warna-saja.
- Tile utility 390 dua kolom: satuan utuh (2.000 kWh, 9 m³), tren maks
  2 baris berbasis "vs kemarin (12 Des)", tren merah dua arah berpanah +
  kata arah. Syarat tile Gerbang 3 tertutup (probe T-1/T-2 + screenshot).
- Donut basis permintaan terlabel + "bukan pemakaian anggaran", hari
  kosong "— / Terlambat / Terakhir 11 Des" bukan Rp0. Isi karangan
  referensi (Active Maintenance, Overdue PM, WO 92%, budget Rp18,5 jt,
  alarm CP-02, teal, foto pabrik) tidak ada — berdampingan membuktikan
  adaptasi pola (kartu putih radius lembut, chip ikon netral, donut,
  seg periode, nav tengah terangkat) dalam biru/emas owner.
- Gelap konsisten: tidak ada teks hilang, chip/pill terbaca, kontras
  terender terukur probe C-terang min 5,98 / C-gelap min 8,45 (≥4,5).
- Login bersih, logo owner asli, tanpa nav. Kalibrasi dan Monitoring
  terbaca, status berlabel teks ("Terlambat 13 hari", "Jatuh tempo
  31 Des 2026", "Perlu dicek").

**Slop / cacat tersisa — bukti per elemen:**
1. **Densitas Beranda 390 longgar, KPI mengulang antrean** (syarat
   Gerbang 3 dilanggar sebagian): lipatan pertama hanya sapaan + antrean
   + 2 tile KPI besar beruang kosong di bawahnya; tile "Pemakaian 1
   menunggu persetujuan" mengulang persis baris antrean di atasnya tanpa
   info baru; tile "Utility 3/5, 2 terlambat" membingungkan di samping
   antrean "3 input terlambat" (2 vs 3 tanpa penjelasan POC). Referensi
   owner rapat — satu layar memuat KPI + biaya + utility + workload +
   alerts; v1.7.0 butuh scroll untuk mencapai utility. Urutan benar,
   rasa rapat referensi belum tercapai.
2. **Ikon Gas LPG = tetes, sama dengan Air PDAM** (`390-beranda-bawah.png`
   terang+gelap): syarat Gerbang 3 "ikon Gas vs Air bisa dibedakan pada
   ukuran chip" tidak tertutup — dua tile berdampingan berikon tetes
   nyaris identik, dibedakan hanya label teks.
3. **Caption donut terjepit kolom sempit** (Beranda bawah terang/gelap,
   juga desktop): "dari permintaan bulan ini disetujui (Desember 2026)"
   membungkus 6 baris di tengah donut, "Lihat detail" membungkus 2 baris.
   Jujur secara data, jelek secara finish — teks basis seharusnya caption
   di bawah ring, bukan di dalam kolom 60px.
4. **Sub Listrik kriptik**: "W-1.000 L-1.000 — Sama 0,0% vs kemarin"
   (Beranda bawah + desktop). W/L singkatan WBP/LWBP tanpa label; operator
   harus menebak. Referensi menulis "WBP 1,520 | LWBP 960" utuh.
5. **Input Utility format tanggal/jam AS**: "12/13/2026" dan "01:01 PM"
   (terang+gelap) di produk Bahasa Indonesia yang di tempat lain menulis
   "13 Des 2026" dan "(WITA)". Native input locale browser, tetapi yang
   dilihat operator adalah format asing yang bisa salah baca (12/13).
   Bilah aksi lengket "Kosongkan isian / Simpan pembacaan" menimpa teks
   bantuan "Sudah tercatat 13 Des 2026: 13 kWh — koreksi lewat…" dan field
   berikutnya di kedua tema. Nav bawah aktif "Monitoring" padahal layar
   Input Utility; tombol "Lihat riwayat" menduplikasi tab "Riwayat
   Pemakaian" tepat di bawahnya.
6. **Dua baris pill bertumpuk** di Stok Sparepart (Stok/Pemakaian/Riwayat
   + Semua/Stok habis/Stok menipis) dan Monitoring (Utility/Sparepart +
   Monitoring/Input Utility/Riwayat): pola nav generik berlapis, memakan
   ~110px sebelum konten. Kartu KPI stok (Material 5, Stok habis 1, …)
   beruang kosong besar — kartu metrik yang bisa milik produk apa pun,
   hanya labelnya yang ESS.
7. **Laporan ringkasan = grid teks polos**: 8 angka besar tanpa kartu,
   grafik, atau hierarki antar-angka; subteks basis panjang berulang
   ("Belum ada pembanding periode yang sama, tanggal 1–13 vs tanggal
   1–13 bulan lalu" ×2); "Status input 3/5 meter" terpotong nav di
   lipatan pertama. Fungsional dan spesifik, tetapi ini layar paling
   generik di v1.7.0 — tidak ada rasa referensi di sini.
8. **Kalibrasi redundan**: judul "Jadwal kalibrasi" + kalimat "Jadwal
   kalibrasi alat. 2 terlambat, 1 jatuh tempo. 3 jadwal, 3 alat
   tercatat." + subjudul "Jadwal"; "Nama di data induk: Thermometer
   Tusuk" tampil ke semua peran sebagai derau (keputusan L2 untuk
   Administrator, tetapi di screenshot admin ia mengulang tiap baris).

### 3. Keputusan

**Verdict gerbang: TIDAK LULUS (HOLD) — khusus Beranda desktop + syarat
di bawah. Mobile 390 lulus bersyarat dan boleh tetap dipakai operator;
v1.7.0 tidak boleh dinyatakan "selesai" ke owner sebelum desktop diperbaiki
dan dibuktikan ulang.**

Alasan: finish gate menilai implementasi nyata di desktop DAN mobile
(role: "Review the final implementation at desktop and mobile sizes";
HOLD bila temuan kritis, jangan dilunakkan). Beranda desktop terpotong/
bertumpuk di kedua tema dan terkonfirmasi render independen — itu temuan
kritis, bukan nitpick. Sebaliknya menahan seluruh produk juga salah:
alur mobile operator (objek utama) terbukti bekerja dan jujur. Maka HOLD
dibatasi pada klaim selesai + layar desktop, dengan wajib-perbaiki
terukur poin 4. Probe overflow harus diperluas ke clipping internal
agar kelas kerusakan ini tidak lolos lagi dengan lampu hijau.

### 4. Spesifikasi / verdict per layar + wajib-perbaiki

| Layar (390 terang/gelap kecuali disebut) | Verdict | Dasar singkat |
|---|---|---|
| Beranda desktop 1280 terang+gelap | **TIDAK LULUS** | Sapaan bertumpuk (cw 0/sw 117), kartu Biaya terpotong kiri; render sendiri + 2 screenshot pembuat |
| Beranda 390 terang+gelap (antrean+KPI) | **LULUS BERSYARAT** | Urutan/badge/pill benar; densitas longgar + KPI mengulang antrean (cacat 1) |
| Beranda bawah 390 (Biaya+Pemakaian utility) | **LULUS BERSYARAT** | Tile 2 kolom + donut jujur; ikon Gas=Air, caption donut terjepit, sub W/L kriptik (cacat 2–4) |
| Laporan terang+gelap | **LULUS BERSYARAT** | Angka spesifik + basis jujur; grid teks generik, subteks berulang (cacat 7) |
| Input Utility terang+gelap | **TIDAK LULUS** (finish) | Format 12/13/2026 + 01:01 PM, bilah aksi menimpa teks bantuan, nav aktif salah layar (cacat 5) |
| Stok Sparepart terang+gelap | **LULUS BERSYARAT** | Pencarian + pill stok benar; dua baris pill + kartu KPI kosong (cacat 6) |
| Kalibrasi | **LULUS BERSYARAT** | Status berlabel jelas; redundansi judul + derau data induk (cacat 8) |
| Monitoring | **LULUS BERSYARAT** | Meter + status terbaca; dua baris pill (cacat 6) |
| Login 390 | **LULUS** | Logo owner, tanpa nav, satu aksi jelas |
| Rasa referensi tanpa salin isi | **LULUS** | Berdampingan: pola diambil, isi karangan/teal/foto ditolak |
| Warna makna / kontras / gelap | **LULUS** | Pill+ikon+label dua tema; kontras terukur ≥5,98 terang / ≥8,45 gelap |
| Slop template generik | **LULUS BERSYARAT** | Tidak ada hero/gradasi/glass/metrik karangan; sisa generik = Laporan grid teks + kartu KPI stok kosong + pill berlapis |

**Wajib-perbaiki sebelum verdict berubah (terukur, bukan selera):**
1. **Desktop Beranda 1024/1280/1440 terang+gelap**: nol teks terpotong/
   bertumpuk — probe baru mengukur per elemen judul/kartu
   `scrollWidth ≤ clientWidth` + bounding box sapaan tidak menimpa
   tanggal, dibuktikan screenshot desktop yang penilai lihat sendiri.
   Probe overflow dokumen saja dinyatakan tidak cukup dan harus
   diperluas permanen (semua rute, 320/390/540/1280).
2. **Input Utility**: tanggal/jam tampil format Indonesia (13/12/2026,
   13.01) atau field teks terformat dengan picker tetap jalan; bilah
   aksi tidak menimpa teks bantuan/field (padding bawah ≥ tinggi bilah,
   screenshot posisi itu); nav aktif sesuai layar; hapus duplikasi
   "Lihat riwayat" vs tab.
3. **Ikon Gas LPG dibedakan dari Air PDAM** pada chip 390 (api/tabug,
   screenshot dua tile berdampingan); caption basis donut keluar dari
   kolom sempit (maks 2 baris); sub Listrik "WBP … · LWBP …" utuh.
4. **Densitas/KPI Beranda 390**: tile Pemakaian tidak mengulang antrean
   tanpa info baru (tambah tertua/nilai atau ganti tile), angka
   terlambat Utility vs antrean konsisten/berlabel; atau antrean
   dipadatkan sampai tile utility terlihat di lipatan pertama 390×844.
   Dibuktikan screenshot viewport pertama.
5. Laporan/Stok/Kalibrasi/Monitoring (cacat 6–8) = perbaikan finish
   berikutnya, bukan penahan verdict, kecuali owner menilai lain saat
   finger test.

### 5. Bukti — pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan penilai | Bukti yang bisa dicek |
|---|---|---|---|
| UI Finish Gate Reviewer (agency-agents) | Nilai implementasi nyata desktop+mobile, bukan brief; HOLD bila temuan kritis jangan dilunakkan; setiap temuan = perubahan teramati + syarat verifikasi; ekstrak pola referensi, jangan salin utuh | HOLD terbatas: desktop Beranda + Input Utility TIDAK LULUS, mobile lulus bersyarat; rasa referensi lulus karena pola tanpa isi karangan | Dokumen ini poin 2–4; `desktop-beranda.png`, `desktop-gelap-beranda.png`, `gerbang5-desktop1280-render-sendiri.png`, `berdampingan-referensi-beranda.png` |
| design-review | Squint test hierarki; konsistensi komponen/ikon satu keluarga; status warna konsisten; target sentuh ≥44; cek terang+gelap; screenshot temuan | Hierarki mobile lulus (antrean objek pertama); ikon Gas=Air gagal konsistensi makna; pill berlapis + kartu KPI kosong = komponen generik; desktop gagal hierarki karena sapaan/kartu rusak | Screenshot 390 terang/gelap Beranda, bawah, Laporan, Sparepart, Input Utility, Kalibrasi, Monitoring, Login (dilihat sendiri) |
| web-quality-audit | Kontras AA 4,5:1; jangan warna-saja; pisahkan bukti runtime dari hipotesis; bukti terukur bukan klaim | Kontras/pill lulus dari angka probe terender (5,98/8,45) + ikon/label; klaim "overflow 0" dipisahkan dari bukti visual — runtime screenshot membantah kesimpulan "selesai" | `fase4-probe-results.json` C-terang/C-gelap/Q-1/T-1; ukur DOM render sendiri cw/sw sapaan+judul Biaya |
| better-interface | Eskalasi HIGH: konten terpotong/tak terjangkau, makna warna-saja, semantik warna terbalik; bukti elemen; peringkat dampak; review tanpa mutasi | Konten desktop terpotong = HIGH trigger → HOLD; tidak ada makna warna-saja/semantik terbalik tersisa; format tanggal AS + bilah menimpa teks = MEDIUM-HIGH di layar input harian; tidak ada file pembuat diedit | Ukur DOM 1280 (sapaan cw 0/sw 117, Biaya cw 66/sw 74); `390-utility-input.png` + gelap; `390-beranda-bawah.png` ikon Gas/Air |

Referensi vs v1.7.0 berdampingan (yang dilihat): referensi rapat, teal,
foto pabrik, KPI maintenance karangan di atas, alerts di bawah. v1.7.0
mengambil kerangka rasa (kartu putih, chip ikon, donut, seg, nav tengah)
dalam biru/emas owner, membalik urgensi jadi antrean dulu, mengisi kartu
dengan benda ESS nyata (Gudang 4000, QA-CAL-001, Gas LPG/Solar/POC).
Adaptasi pola benar; yang belum tercapai adalah kepadatan referensi di
mobile dan keutuhan layout di desktop.

### 6. Risiko & yang belum terverifikasi
- Live https://ess.alfanza.my.id tidak dirender penilai (tanpa kredensial
  owner); verdict bersandar binary staging `ess-go-fase4` yang laporan
  Fase 4 nyatakan md5-nya sama dengan live + health v1.7.0. Bila binary
  live berbeda, verdict desktop wajib dicek ulang di live.
- Rute yang tidak dilihat screenshotnya sesi ini (Impor, Audit, POC,
  Pengguna, Pengaturan, Pemakaian/Riwayat, Peringatan, 404) tidak
  dinyatakan lulus visual oleh gerbang ini — probe 49/49 menutup
  perilakunya, bukan finish-nya. Desktop rute selain Beranda belum
  dinilai; kerusakan grid Beranda menimbulkan dugaan rute desktop lain
  ikut terpotong — wajib screenshot desktop semua rute pada perbaikan.
- Zoom 200% dan lebar 1024 belum diuji (laporan Fase 4 mengakui);
  finger test Alif (login + alur operator) tetap gerbang manusia dan
  belum terjadi. Koreksi merek L2 masih menunggu owner.
- Data screenshot adalah data QA staging (QA-CAL, Bearing QA, Rp20.000);
  densitas dengan data produksi nyata (nama material panjang, antrean
  lebih banyak) bisa lebih buruk dari yang dinilai di sini.

### 7. Langkah berikut / gerbang
1. Integrator memperbaiki wajib-perbaiki 1–4 poin 4 (desktop dulu),
   memperluas probe ke clipping internal semua rute × 320/390/540/1280
   terang+gelap, screenshot desktop semua rute + 390 layar berubah.
2. Penilai yang sama menilai ulang hanya layar berubah berdampingan
   bukti baru → LULUS menyatakan v1.7.x selesai, atau HOLD spesifik.
   Luna melihat screenshot 390 + desktop sendiri sebelum diteruskan
   ke Alif — screenshot pembuat tidak lagi diterima tanpa dilihat.
3. Finger test Alif di live tetap wajib sebelum ESS dinyatakan diterima
   owner, terpisah dari verdict visual gerbang ini.
