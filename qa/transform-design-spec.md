# Spesifikasi Desain Transformasi ESS

Tanggal: 12 Desember 2026  
Peran: UI/Design worker  
Referensi visual: `~/workspace/user/files/209977_0_iyy1.png`  
Aplikasi yang diaudit: `~/workspace/goals/engineering-smart-system-build/ess-go/main.go`, `htmlPage` baris 645–2118  
Status dokumen: siap diimplementasikan integrator. Dokumen ini tidak mengubah `main.go`.

## 0. Keputusan yang dikunci

1. **Pola referensi dipakai, isinya tidak disalin.** Kepadatan, kartu putih membulat, ikon dalam bidang warna lembut, KPI empat kolom, ring budget, utility empat kotak dengan tab periode, daftar alert, dan bottom nav dengan tombol tengah dipertahankan.
2. **Warna brand owner menggantikan teal referensi.** Biru Sari Roti `#0A2A8F` menjadi warna utama. Emas `#E9B44C` menjadi aksen terbatas. Teal, hijau terang, dan gradasi teal–hijau dari referensi tidak dipakai sebagai identitas.
3. **Merah hanya untuk tren naik yang perlu diperhatikan, lewat batas, status kritis, dan tindakan merusak.** Merah tidak dipakai untuk badge jumlah biasa, tombol utama, ikon dekoratif, atau status menunggu.
4. **Tidak ada data palsu.** Angka KPI, badge, alert, ring, tren, dan status operasional harus berasal dari data ESS yang sudah dimuat atau konfigurasi nyata. Jika sumber data belum ada, tampilkan keadaan kosong yang jujur atau sembunyikan komponennya.
5. **PM, CM, dan WO belum ditampilkan.** Polanya disiapkan dan disimpan pada Bagian 8. Komponen tersebut tidak boleh muncul di UI live, tidak boleh diisi angka contoh, dan tidak boleh menjadi menu mati sebelum owner menyatakan siap.
6. **Utility Beranda tetap empat kotak owner:** LWBP, WBP, Air PDAM, Gas LPG. Solar tetap ada di layar Utility terpadu sebagai meter kelima, tetapi tidak memaksa Beranda menjadi lima kotak dan tidak menggantikan salah satu dari empat kotak tersebut.
7. **Mode desain adalah Operate.** ESS adalah alat kerja harian. Kejelasan pindai, konsistensi, target sentuh, dan kecepatan menyelesaikan isian lebih penting daripada dekorasi.

---

## 1. Ekstraksi sistem desain referensi

### 1.1 Karakter visual keseluruhan

Referensi adalah dashboard mobile padat dengan permukaan sangat terang:

- Latar halaman biru sangat pucat, hampir putih.
- Kartu utama putih, membulat besar, dengan bayangan lembut menyebar ke bawah.
- Jarak antar kartu rapat tetapi konsisten, sekitar 12–16px pada lebar 390px.
- Setiap seksi mempunyai judul semibold, ikon kecil, dan aksi teks di kanan.
- Angka menjadi elemen paling menonjol di kartu data.
- Warna semantik dipakai pada ikon, pill, dan tren, bukan memenuhi seluruh kartu.
- Hampir semua kartu data dapat ditekan dan mempunyai chevron kecil sebagai petunjuk.
- Kepadatan tinggi: dalam satu layar panjang terlihat header, sapaan, KPI, budget, utility, workload, alert, dan bottom nav. Ini cocok untuk dashboard operasional, asalkan hierarki dan jaraknya tidak berubah menjadi daftar kartu yang sama berat.

### 1.2 Header aplikasi

Struktur referensi:

- Kiri: ikon hamburger.
- Logo heksagon dan teks dua baris: `ESS` tebal, `Engineering Smart System` kecil.
- Kanan: pencarian, lonceng dengan badge merah berisi `3`, avatar lingkaran berisi inisial, dan chevron bawah.
- Header menempel pada latar terang, bukan kartu terpisah.
- Tinggi visual sekitar 56–64px.
- Ikon header sekitar 22–24px, target sentuhnya harus diperbesar menjadi minimal 44×44px saat diimplementasikan.

Makna polanya: identitas produk selalu terlihat, pencarian dan notifikasi dapat dijangkau satu tangan, profil mempunyai pintu masuk yang jelas. Badge hanya masuk akal bila jumlahnya nyata.

### 1.3 Area sapaan atau hero ringkas

Struktur referensi:

- Baris tanggal dengan ikon kalender.
- Sapaan besar dua kata sampai satu baris pendek, sekitar 26–28px, semibold.
- Kalimat pendukung 13–14px berwarna abu.
- Foto plant di kanan, memudar ke latar sehingga teks tetap terbaca.
- Pill status `Operational` dengan titik hijau di kanan atas.
- Di bawah pill ada keterangan shift dan jam.

Pola yang diambil:

- Sapaan personal dan tanggal memberi konteks waktu.
- Status ringkas berada di kanan, sejajar dengan tanggal atau sapaan.
- Area ini tidak menjadi hero pemasaran. Tingginya cukup sekitar 104–128px di mobile.
- Foto tidak boleh mengalahkan teks. Bila aset plant asli tidak tersedia, gunakan bidang geometris biru–emas yang tenang, bukan foto stok dan bukan ilustrasi plant palsu.

### 1.4 KPI empat kolom

Referensi menampilkan empat tile sejajar:

1. Active Maintenance: `12`
2. Overdue PM: `3`
3. Low Stock Sparepart: `5`
4. WO Completion: `92%`

Anatomi tiap tile:

- Kartu putih radius sekitar 18–22px.
- Padding sekitar 12px.
- Ikon 34–40px dalam lingkaran atau squircle berwarna sangat lembut di kiri atas.
- Label 11–12px, dua baris, berada di kanan ikon atau di bawahnya tergantung lebar.
- Angka 26–30px, semibold, tabular.
- Tren kecil di bawah angka, misalnya panah dan persen dibanding kemarin.
- Chevron dalam lingkaran pucat 22–26px di kanan bawah.
- Gap antar tile sekitar 8px.
- Pada 390px, empat tile hanya menyisakan sekitar 82–86px per tile setelah padding halaman. Label harus pendek dan angka tidak boleh dipaksa mengecil sampai tidak terbaca.

Pola ini kuat untuk ringkasan yang dapat ditekan, tetapi berbahaya bila label panjang. Untuk ESS, label KPI dibatasi maksimal dua baris dan angka utama maksimal sekitar enam karakter sebelum satuan dipisah ke baris meta.

### 1.5 Kartu Sparepart Cost & Budget dan ring

Struktur referensi:

- Header kartu: ikon grafik dalam squircle teal, judul `Sparepart Cost & Budget`, subjudul bulan, pill `Within Budget` di kanan.
- Badan kartu tiga kolom:
  - kiri: label `Actual Spending`, nominal besar, keterangan total budget;
  - tengah: ring progres sekitar 96–112px, ketebalan cincin 10–12px, persen besar di tengah;
  - kanan: label `Remaining Budget`, nominal sisa, tren dibanding bulan lalu, sparkline, dan tautan `View Details`.
- Ring memakai gradasi teal ke hijau dan trek abu sangat pucat.
- Sparkline mempunyai area isian transparan dan titik akhir.
- Radius kartu sekitar 22–24px, padding 16–20px.

Pola yang diambil:

- Ring adalah pusat visual kartu, bukan dekorasi tambahan.
- Nominal terpakai dan sisa harus terbaca tanpa membuka detail.
- Pill status budget menjawab apakah keadaan aman.
- Sparkline hanya ditampilkan bila ada deret harian nyata minimal dua titik.
- Di mobile sempit, susunan tiga kolom referensi sangat rapat. Implementasi ESS memakai grid `1fr auto 1fr` pada 390px dengan nominal 15–17px, atau ring di tengah dan dua nominal di bawahnya bila nominal melewati batas. Jangan mengecilkan nominal budget sampai di bawah 14px.

### 1.6 Utility Consumption, tab periode, dan empat kotak

Struktur referensi:

- Header seksi: ikon batang, judul `Utility Consumption`.
- Tab periode di kanan: `Today`, `This Week`, `This Month`. Tab aktif berupa pill teal dengan teks putih; tab lain teks abu tanpa bidang.
- Empat kotak sejajar: Electricity, Water, Gas, Solar / Diesel.
- Tiap kotak:
  - ikon berwarna khas di bidang lembut;
  - nama utility;
  - angka besar dengan satuan lebih kecil;
  - subdata, misalnya `WBP 1,520 | LWBP 960`;
  - tren dibanding kemarin;
  - chevron di kanan bawah.
- Tautan `View All Utilities` di kanan bawah kartu.

Pola yang diambil:

- Tab periode mengubah seluruh empat kotak, bukan hanya judul.
- Kotak utility adalah tombol menuju detail meter yang sama.
- Satuan selalu dekat angka, tetapi lebih kecil dan berwarna muted.
- Tren memakai arah panah dan teks pembanding. Warna saja tidak cukup.
- Empat kotak tetap sejajar di 390px sesuai keputusan owner. Karena itu isi kotak harus disiplin: ikon, nama pendek, angka, satuan, tren, dan progress tipis. Penjelasan panjang dipindah ke layar Utility.

### 1.7 Maintenance Workload

Struktur referensi:

- Kartu besar dengan judul dan tautan `View All`.
- Empat mini tile pastel: Active, Pending, Overdue, WO Open.
- Tiap mini tile berisi ikon lingkaran, label, dan angka.
- Panel kanan atau bawah: `Upcoming PM`, tanggal dan aset, pill `On Schedule`, progress bar.

Pola yang diambil untuk modul nyata:

- Empat keadaan ringkas dalam satu kartu.
- Satu panel “berikutnya” yang menunjukkan tindakan atau jadwal terdekat.
- Warna pastel hanya pada mini tile, bukan pada seluruh kartu.

Untuk ESS live, pola ini dipetakan menjadi **Status isian hari ini**, bukan workload maintenance. Versi maintenance disimpan pada Bagian 8.

### 1.8 Operational Alerts

Struktur referensi:

- Header: ikon lonceng, judul, badge jumlah merah, tautan `View All`.
- Baris alert dipisah garis sangat tipis.
- Ikon peringatan atau suhu dalam bidang lembut di kiri.
- Judul alert semibold.
- Waktu di kanan.
- Pill `Critical` merah lembut atau `Warning` oranye lembut.
- Chevron di ujung kanan.

Pola yang diambil:

- Alert adalah daftar tindakan, bukan sekadar pengumuman.
- Setiap baris harus menuju layar yang dapat menyelesaikan masalahnya.
- Tingkat keparahan ditulis sebagai teks pada pill, bukan hanya warna.
- Maksimal tiga alert ditampilkan di Beranda. Sisanya dibuka melalui sheet atau seksi lengkap.

### 1.9 Bottom navigation

Struktur referensi:

- Bar putih menempel di bawah, radius atas besar dan bayangan naik yang lembut.
- Lima posisi: Home, My Tasks, tombol tengah, Alerts, More.
- Ikon sekitar 22px, label 11px.
- Item aktif berwarna teal dan mempunyai garis bawah pendek.
- Badge merah kecil pada My Tasks dan Alerts.
- Tombol tengah lingkaran teal sekitar 56px, terangkat sekitar 16–20px dari bar, berisi ikon petir putih.
- Area aman bawah perangkat dihormati.

Pola yang diambil:

- Empat tujuan utama dan satu aksi cepat tengah.
- Badge hanya untuk jumlah nyata yang membutuhkan tindakan.
- Tombol tengah adalah aksi, bukan tujuan navigasi biasa. Label aksesibelnya harus menyebut aksi tersebut.

### 1.10 Kartu, radius, shadow, dan permukaan

Perkiraan token visual referensi pada skala mobile:

| Elemen | Referensi |
|---|---|
| Latar halaman | Biru sangat pucat, sekitar `#EEF4F8` sampai `#F4F8FA` |
| Kartu utama | Putih `#FFFFFF`, radius 20–24px |
| Tile KPI dan utility | Putih atau pastel sangat lembut, radius 16–20px |
| Mini tile | Pastel, radius 14–18px |
| Pill dan tab aktif | Radius penuh |
| Ikon tile | Lingkaran atau squircle 34–42px |
| Shadow kartu | Lembut, blur 18–28px, offset vertikal 6–12px, warna biru-abu transparan |
| Border | Hampir tidak terlihat; pemisah internal abu sangat pucat |
| Padding halaman | 16px |
| Gap antar kartu | 12–16px |
| Padding kartu | 16px, kartu budget 18–20px |
| Gap tile | 8px |

Kesan “clay” berasal dari radius besar, permukaan putih, bayangan menyebar, dan bidang ikon lembut. Shadow tidak perlu dibuat dramatis; referensi terlihat ringan karena latar dan kartu hanya berbeda tipis.

### 1.11 Tipografi

Referensi memakai sans-serif humanis atau sistem dengan hierarki berikut:

| Peran | Ukuran perkiraan | Bobot |
|---|---:|---:|
| Sapaan | 26–28px | 650–700 |
| Judul seksi | 16–18px | 650–700 |
| Angka KPI | 26–30px | 650–700 |
| Angka utility | 20–24px | 650–700 |
| Nominal budget | 18–22px | 650–700 |
| Label tile | 11–13px | 500–600 |
| Body | 13–14px | 400–500 |
| Meta dan tren | 10–12px | 500–600 |
| Label bottom nav | 11px | 500–650 |

Angka memakai tabular numbers. Judul tidak memakai huruf kapital semua. Label kecil tidak memakai tracking lebar.

### 1.12 Ikon

- Ikon garis atau duotone sederhana, sudut membulat.
- Ikon data berada dalam bidang warna lembut.
- Warna ikon membantu membedakan jenis data: listrik kuning, air biru, gas oranye, solar hijau, peringatan oranye atau merah.
- Chevron selalu kecil dan muted.
- Emoji tangan pada sapaan referensi tidak diambil. Ikon harus berupa SVG yang konsisten, bukan emoji.

Untuk ESS, ikon meter boleh mempunyai warna khas yang terkendali:

- LWBP dan WBP: emas tua pada bidang emas lembut, dibedakan oleh label dan ikon bulan atau matahari.
- Air PDAM: biru pada bidang biru lembut.
- Gas LPG: oranye tua pada bidang oranye lembut.
- Solar: cokelat atau emas tua pada bidang krem, hanya di Utility terpadu.

Warna khas ini tidak menggantikan biru brand pada tombol, tab aktif, navigasi aktif, dan ring utama.

### 1.13 Kepadatan dan ritme

- Referensi padat secara vertikal, tetapi tiap seksi mempunyai satu tugas.
- Header seksi selalu pola yang sama: ikon, judul, aksi kanan.
- Angka besar selalu diikuti meta kecil.
- Tautan “Lihat semua” berada di kanan header atau kanan bawah kartu, tidak dua-duanya.
- Kartu tidak ditumpuk di dalam kartu tanpa alasan. Tile di dalam kartu utility dan status adalah pengecualian karena merupakan unit data yang dapat ditekan.
- Ruang kosong dipakai untuk memisahkan seksi, bukan mengisi layar.

---

## 2. Penyesuaian owner dan pemetaan ke modul nyata

### 2.1 Palet brand

| Peran | Warna | Pemakaian |
|---|---|---|
| Utama | `#0A2A8F` | Tombol utama, tab aktif, nav aktif, ring normal, tautan penting, tombol tengah |
| Utama gelap | `#061D66` | Hover dan pressed tombol utama, teks pada bidang emas |
| Emas | `#E9B44C` | Aksen logo, garis aktif kecil, penanda batas, ikon listrik, sorotan terbatas |
| Emas lembut | `#FBF0D3` | Bidang ikon listrik atau peringatan ringan |
| Emas teks | `#7A5510` | Teks atau ikon di atas emas lembut |
| Merah tren/kritis | `#D92D20` atau token lama `#E30613` | Tren naik yang buruk, lewat batas, kritis, hapus atau tolak |
| Sukses | `#1E7A46` | Selesai, disetujui, dalam budget |
| Peringatan | `#B7791F` | Belum lengkap, mendekati batas, menunggu perhatian |
| Informasi | `#0A2A8F` | Menunggu persetujuan biasa, informasi netral |

Aturan warna:

- Emas tidak menjadi latar tombol utama dengan teks putih karena kontrasnya lemah. Bila emas menjadi bidang, teksnya biru gelap.
- Badge jumlah Good Issue memakai biru utama, bukan merah, kecuali antrean tersebut memang dinyatakan kritis oleh aturan bisnis.
- Tren turun pada pemakaian utility tidak otomatis hijau dan tren naik tidak selalu harus merah bila konteksnya netral. Untuk pemakaian dan biaya, naik dibanding pembanding memakai merah; turun memakai hijau; sama atau tidak ada pembanding memakai muted. Untuk POC, naik memakai hijau dan turun memakai merah karena hasil produksi yang turun adalah sinyal buruk.
- Pill status selalu mempunyai teks. Titik status tidak berdiri sendiri.

### 2.2 Hierarki Beranda ESS

Urutan Beranda mobile yang wajib:

1. Header aplikasi.
2. Sapaan, tanggal, nama pengguna, status isian hari ini.
3. KPI empat tile nyata.
4. Biaya sparepart dan budget.
5. Utility empat kotak dengan tab Hari ini, Minggu ini, Bulan ini.
6. Status isian hari ini, memakai pola workload yang dipetakan ulang.
7. Perlu perhatian, memakai pola alert referensi.
8. Good Issue menunggu, hanya bila ada antrean.
9. Kalibrasi bulan ini, ringkas.
10. Pengelolaan Administrator, hanya untuk Administrator.
11. Bottom nav.

Biaya utility tujuh hari yang sekarang ada tidak hilang. Tempatkan sebagai kartu grafik setelah Utility atau gabungkan sebagai sparkline dan tautan pada kartu Utility. Jangan menampilkan dua grafik biaya yang sama di Beranda. Pilihan yang dianjurkan:

- Kartu Utility berisi empat kotak dan tautan `Lihat semua utility`.
- Di bawahnya, kartu `Biaya utility 7 hari` hanya tampil bila minimal dua hari mempunyai biaya nyata.
- Sparkline budget sparepart memakai data Good Issue disetujui, bukan biaya utility.

### 2.3 KPI empat tile nyata

| Tile | Angka utama | Meta | Tujuan tekan |
|---|---|---|---|
| Utility terisi | `n/5` | Nama meter yang belum diisi, atau `Semua meter terisi` | Utility |
| POC hari ini | Jumlah pcs, atau `—` | Tren dibanding hari tercatat sebelumnya, atau `Belum diisi` | POC |
| Good Issue menunggu | Jumlah permintaan | Total nilai menunggu | Sparepart |
| Kalibrasi bulan ini | Jumlah alat terjadwal | Status terdekat atau `Tidak ada jadwal` | Kalibrasi |

Aturan:

- Bila POC belum diisi, angka utama jangan `0 pcs`, karena nol dapat berarti hasil produksi memang nol. Gunakan `—` dan meta `Belum diisi`.
- Bila tidak ada Good Issue menunggu, angka `0` sah dan meta `Tidak ada antrean`.
- Bila data kalibrasi belum terimport, tile menampilkan `—` dan meta `Data belum terimport`, bukan `0 alat` yang menyesatkan.
- Chevron hanya tampil karena seluruh tile benar-benar dapat ditekan.
- Ikon tile: meter, kotak produksi, kunci atau material, kalender kalibrasi.

### 2.4 Biaya sparepart dan ring budget

Sumber data yang sudah terlihat di UI saat ini adalah Good Issue menunggu dan disetujui. Budget bulanan belum terlihat sebagai konfigurasi nyata pada `htmlPage`; `budgetHtml` masih kosong. Karena itu ring tidak boleh diisi persen contoh.

Keadaan yang wajib didukung:

#### Budget belum ditetapkan

- Judul: `Biaya sparepart`
- Subjudul: bulan berjalan.
- Pill: `Budget belum ditetapkan`
- Nominal utama: total Good Issue disetujui bulan berjalan.
- Nominal pendamping: total menunggu persetujuan dan jumlah permintaan.
- Ring diganti bidang ring kosong dengan teks `—` dan keterangan `Belum ada budget`.
- Untuk Administrator, tampilkan tombol sekunder `Tetapkan budget` menuju Pengaturan.
- Untuk pengguna lain, tampilkan kalimat `Budget bulan ini belum ditetapkan Administrator.`
- Sparkline hanya bila ada Good Issue disetujui pada minimal dua hari.

#### Budget sudah ditetapkan

- Judul: `Biaya sparepart dan budget`
- Subjudul: bulan berjalan.
- Ring menunjukkan persentase komitmen terhadap budget.
- Definisi komitmen harus ditulis di kartu: `Disetujui dan menunggu persetujuan`.
- Nominal kiri: `Terpakai dan menunggu`, total komitmen, keterangan `dari budget Rp...`.
- Nominal kanan: `Sisa budget`.
- Pill:
  - `Dalam budget` bila komitmen di bawah 85%.
  - `Mendekati budget` bila 85% sampai 100%.
  - `Lewat budget` bila di atas 100%.
- Warna ring biru utama pada keadaan normal, emas tua atau peringatan saat mendekati batas, merah saat lewat.
- Persentase ring dibatasi secara visual pada 100%, tetapi teks persen tetap menunjukkan angka sebenarnya, misalnya `112%`.
- Tautan `Lihat rincian` menuju Sparepart.

Integrator harus memastikan konfigurasi budget benar-benar tersimpan dan terbaca sebelum menampilkan keadaan kedua. Kontrol budget di Pengaturan tidak boleh menjadi tombol mati.

### 2.5 Utility empat kotak dan tab periode

Kotak Beranda:

| Kotak | Ikon | Angka Hari ini | Meta |
|---|---|---|---|
| LWBP | Bulan dan petir | Pemakaian kWh | Tren dan progress batas harian |
| WBP | Matahari dan petir | Pemakaian kWh | Tren dan progress batas harian |
| Air PDAM | Tetes air | Pemakaian m³ | Tren dan progress batas harian |
| Gas LPG | Api | Pemakaian kg | Mmbtu, tren, dan progress batas harian |

Tab:

- `Hari ini`
- `Minggu ini`
- `Bulan ini`

Perilaku:

- Hari ini: pemakaian hari berjalan, tren dibanding hari tercatat sebelumnya, progress terhadap batas harian.
- Minggu ini: total tujuh hari terakhir atau minggu kalender berjalan. Integrator harus memilih satu definisi dan menulisnya pada subjudul, misalnya `7 hari terakhir`. Pilihan yang dianjurkan adalah 7 hari terakhir agar selaras dengan grafik yang sudah ada.
- Bulan ini: total bulan kalender berjalan.
- Tren minggu dan bulan dibanding periode sama sebelumnya hanya bila data pembanding cukup. Bila tidak cukup, meta berbunyi `Belum ada pembanding`.
- Progress batas hanya untuk Hari ini. Untuk periode lain, tampilkan `Rata-rata ... per hari`, bukan progress terhadap batas harian yang dikalikan diam-diam.
- Kotak yang belum diisi pada Hari ini menampilkan `Belum diisi`, bukan angka kemarin.
- Kotak yang datanya perlu dicek menampilkan pill atau teks `Perlu dicek`.
- Menekan kotak membuka Utility terpadu dengan meter tersebut terpilih.
- Solar tidak masuk empat kotak Beranda. Tautan `Lihat semua utility` membuka Utility terpadu yang memuat Solar.

### 2.6 Status isian hari ini

Pola workload dipetakan menjadi empat mini tile:

| Mini tile | Isi |
|---|---|
| Utility | `n/5 meter` |
| POC | `Selesai` atau `Belum diisi` |
| Sparepart | Jumlah Good Issue menunggu |
| Kalibrasi | Jumlah jadwal bulan ini |

Panel berikutnya:

- Bila ada isian belum lengkap, judul `Berikutnya`, isi tindakan pertama yang belum selesai, tombol `Isi sekarang`.
- Bila semua isian selesai tetapi ada Good Issue menunggu, isi `Good Issue menunggu persetujuan`, tombol `Proses`.
- Bila semua selesai dan tidak ada antrean, isi `Isian hari ini lengkap`, tanpa tombol palsu.
- Progress bar menunjukkan jumlah kelompok isian yang selesai dari tiga kelompok utama: Utility, POC, Sparepart. Kalibrasi tidak dihitung sebagai isian harian.

### 2.7 Perlu perhatian

Alert hanya berasal dari keadaan nyata:

| Keadaan | Tingkat | Tujuan |
|---|---|---|
| Pemakaian melewati batas harian | Kritis | Utility dengan meter terpilih |
| Data utility berstatus perlu dicek | Kritis atau Peringatan sesuai status data | Utility |
| Meter belum diisi hari ini | Peringatan | Utility |
| POC belum diisi hari ini | Peringatan | POC |
| Good Issue menunggu persetujuan | Peringatan untuk yang berhak menyetujui, Informasi untuk peminta | Sparepart |
| Jadwal kalibrasi bulan ini belum selesai | Peringatan | Kalibrasi |
| Budget sparepart mendekati atau melewati batas | Peringatan atau Kritis | Sparepart |

Aturan:

- Judul seksi `Perlu perhatian`, bukan `Operational Alerts`.
- Badge jumlah sama dengan jumlah alert nyata.
- Tampilkan maksimal tiga baris.
- Waktu hanya ditampilkan bila sumber data mempunyai waktu kejadian. Bila tidak ada, tampilkan tanggal atau periode, jangan mengarang jam.
- Bila tidak ada alert, tampilkan keadaan kosong ringkas: ikon centang, `Tidak ada yang perlu perhatian`, dan kalimat `Isian dan antrean hari ini sudah beres.` Jangan menyembunyikan seksi secara tiba-tiba bila hal itu membuat Beranda terasa berubah tanpa penjelasan; keadaan kosong cukup satu baris.
- Lonceng header memakai jumlah yang sama dan membuka daftar yang sama.

### 2.8 Pemetaan modul

| Modul | Pola referensi yang dipakai | Isi wajib |
|---|---|---|
| Beranda | Header, sapaan, KPI, ring, utility, status, alert, bottom nav | Ringkasan nyata dan jalan pintas ke tindakan |
| Utility terpadu | Utility empat kotak diperluas menjadi lima meter, tab atau pemilih meter, tren, alert batas | Form angka meter, pratinjau, kartu meter, tren 7 hari, riwayat |
| POC | KPI dan kartu status | Ringkasan hari ini, form hasil produksi, riwayat |
| Sparepart | KPI antrean, ring budget, daftar alert atau antrean | Form Good Issue, antrean persetujuan, riwayat, stok material |
| Laporan | Kartu ringkasan, grafik, tabel | Ringkasan 7 hari, biaya per hari, ekspor, laporan per tanggal |
| Kalibrasi | Panel jadwal berikutnya dan daftar status | Jadwal, master alat, status, keadaan kosong |
| Pengguna | Daftar baris dengan avatar inisial dan pill peran | Daftar pengguna, buat pengguna, ubah kata sandi, aktif atau nonaktif sesuai kemampuan nyata |
| Import ORS | Stepper dan tabel pratinjau | Jenis data, template, unggah, pratinjau, hasil per baris |
| Pengaturan | Form berkelompok dan kartu konfigurasi | Baseline meter, budget sparepart bila backend siap, batas yang memang dapat diubah |
| Audit | Daftar alert diubah menjadi linimasa audit | Pencarian, pelaku, tindakan, waktu, keterangan |

### 2.9 Navigasi modul

Mobile:

- Bottom nav: `Beranda`, `Utility`, tombol tengah `Isi cepat`, `Sparepart`, `Lainnya`.
- `Isi cepat` membuka bottom sheet berisi `Angka meter`, `POC`, dan `Good Issue`.
- `Lainnya` membuka bottom sheet berisi `Laporan`, `Kalibrasi`, dan untuk Administrator `Pengguna`, `Import ORS`, `Pengaturan`, `Audit log`.
- Badge Sparepart menunjukkan jumlah Good Issue menunggu.
- Bila layar aktif berasal dari Lainnya, item Lainnya terlihat aktif.
- Kalibrasi harus dapat dicapai dari mobile tanpa bergantung pada kartu Beranda.

Desktop:

- Sidebar memuat semua modul yang berhak diakses.
- Kelompok `Utama`: Beranda, Utility, POC, Sparepart, Laporan, Kalibrasi.
- Kelompok `Administrator`: Pengguna, Import ORS, Pengaturan, Audit log.
- Label kelompok memakai kalimat biasa, bukan huruf kapital dengan tracking.

---

## 3. Token CSS konkret

Token berikut siap menggantikan atau melengkapi blok `:root` yang ada. Nama lama dipertahankan agar perubahan integrator tidak merusak komponen yang belum disentuh.

```css
:root{
  /* Brand dan permukaan */
  --bg:#EAF0F7;
  --bg-soft:#F4F7FC;
  --card:#FFFFFF;
  --card-soft:#F8FAFD;
  --field:#F1F5FB;
  --surface:#E1E8F5;
  --ink:#172033;
  --muted:#5B6575;
  --faint:#8490A3;
  --line:#DCE5EF;
  --line-soft:#E8EEF6;

  --primary:#0A2A8F;
  --primary-dark:#061D66;
  --primary-ink:#FFFFFF;
  --accent-soft:#E3E9FA;
  --accent-ink:#0A2A8F;
  --gold:#E9B44C;
  --gold-soft:#FBF0D3;
  --gold-ink:#7A5510;

  --success:#1E7A46;
  --success-ink:#14532F;
  --success-soft:#E4F2E9;
  --warning:#B7791F;
  --warning-ink:#6B4A00;
  --warning-soft:#FBF3DC;
  --danger:#B3261E;
  --danger-ink:#8F1D16;
  --danger-soft:#FBECEA;
  --trend-red:#D92D20;
  --trend-green:#1E7A46;

  --water:#2477C8;
  --water-soft:#E3F0FC;
  --gas:#C85A17;
  --gas-soft:#FDEBDD;
  --solar:#8A6414;
  --solar-soft:#F7ECD2;

  /* Tipografi */
  --font:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;
  --t-xs:11px;
  --t-sm:12px;
  --t-body:14px;
  --t-title:16px;
  --t-section:17px;
  --t-page:20px;
  --t-hero:27px;
  --t-kpi:27px;
  --t-utility:20px;
  --t-money:18px;

  /* Radius */
  --r-card:22px;
  --r-inner:17px;
  --r-field:14px;
  --r-button:16px;
  --r-sheet:26px;
  --r-chip:999px;

  /* Spacing */
  --s-1:4px;
  --s-2:8px;
  --s-3:12px;
  --s-4:16px;
  --s-5:20px;
  --s-6:24px;
  --s-8:32px;
  --page-pad:16px;
  --card-pad:16px;
  --tile-gap:8px;
  --section-gap:14px;

  /* Bayangan clay yang ditahan */
  --shadow-card:0 10px 28px rgba(23,45,92,.10),0 2px 6px rgba(23,45,92,.06),inset 0 1px 0 rgba(255,255,255,.95);
  --shadow-tile:0 5px 16px rgba(23,45,92,.09),inset 0 1px 0 rgba(255,255,255,.95);
  --shadow-raised:0 12px 30px rgba(10,42,143,.24),inset 0 1px 0 rgba(255,255,255,.38);
  --shadow-inset:inset 2px 3px 7px rgba(23,45,92,.10),inset -2px -2px 6px rgba(255,255,255,.92);
  --shadow-nav:0 -8px 28px rgba(23,45,92,.12);
  --focus-ring:0 0 0 3px rgba(10,42,143,.20);

  /* Gerak dan lapisan */
  --motion-fast:120ms;
  --motion:180ms;
  --motion-slow:260ms;
  --z-header:30;
  --z-bottomnav:40;
  --z-sheet:60;
  --z-dialog:70;

  color-scheme:light;
}
```

Catatan token:

- Jangan menambahkan warna literal baru di luar blok token, kecuali warna pada SVG favicon dan data URI yang memang tidak dapat membaca variabel CSS.
- Warna grafik JavaScript harus membaca token dari `getComputedStyle(document.documentElement)` atau memakai satu objek yang nilainya sama persis dengan token. Jangan memelihara dua palet yang dapat berbeda.
- `--clay`, `--clay-sm`, `--clay-in`, dan `--clay-primary` lama boleh dipertahankan sementara sebagai alias, tetapi komponen baru memakai nama shadow di atas.
- Radius kartu 22px adalah keputusan owner berdasarkan referensi dan bahasa clay ESS. Ini pengecualian sadar dari aturan umum radius kecil pada skill no-slop-ui.
- Pill hanya untuk status, tab periode, dan badge. Tombol utama tidak berbentuk pill penuh.

### 3.1 Skala tipografi terapan

| Elemen | Ukuran | Bobot | Tinggi baris |
|---|---:|---:|---:|
| Sapaan Beranda | 27px mobile, 32px desktop | 700 | 1.15 |
| Judul layar modul | 22px mobile, 26px desktop | 700 | 1.2 |
| Judul kartu | 16–17px | 650–700 | 1.25 |
| Subjudul kartu | 12px | 400–500 | 1.4 |
| Body | 14px | 400–500 | 1.45 |
| Label form | 12–13px | 600 | 1.35 |
| Input | 16px | 400–500 | 1.4 |
| Angka KPI | 25–28px | 700 | 1.1 |
| Angka utility | 19–21px | 700 | 1.15 |
| Nominal budget | 16–18px | 700 | 1.2 |
| Meta | 11–12px | 500–600 | 1.35 |
| Tabel | 13–14px | 400–600 | 1.4 |

Semua angka data memakai `font-variant-numeric:tabular-nums`.

### 3.2 Ikon

- Ikon navigasi: 21px.
- Ikon header: 22px.
- Ikon judul seksi: 20px dalam bidang 34px.
- Ikon KPI: 20px dalam bidang 36px.
- Ikon utility: 20px dalam bidang 34px.
- Ikon alert: 20px dalam bidang 38px.
- Chevron: 16px.
- Ketebalan garis SVG: 2 sampai 2.2.
- Ikon dekoratif memakai `aria-hidden="true"`.
- Tombol ikon saja wajib mempunyai `aria-label` bahasa Indonesia.

---

## 4. Sistem komponen

### 4.1 Header, pencarian, notifikasi, dan profil

#### Mobile

- Header sticky setinggi 60px, latar `--bg` dengan blur ringan hanya bila tidak mengganggu kinerja.
- Kiri: tombol menu untuk membuka sheet modul, logo ESS 38px, teks `ESS` dan `Plant Banjarmasin`.
- Kanan: pencarian, lonceng, avatar inisial.
- Setiap tombol ikon minimal 44×44px.
- Avatar 38px, latar biru utama, teks putih, cincin emas 2px.
- Badge lonceng memakai biru utama untuk jumlah perhatian biasa. Merah hanya bila ada alert kritis.
- Badge tidak tampil bila jumlahnya nol.

#### Desktop

- Header berada di area konten, bukan menggandakan logo sidebar.
- Kiri: judul layar aktif dan tanggal atau konteks singkat.
- Kanan: kolom pencarian 260–320px, lonceng, avatar, nama, peran, chevron.
- Header sticky dengan latar halaman dan garis bawah sangat tipis.

#### Pencarian

Pencarian harus bekerja atau tidak ditampilkan.

Cakupan minimum:

- Nama modul yang berhak diakses.
- Nama meter.
- Nama dan kode material yang sudah dimuat.
- Nama pengguna hanya untuk Administrator bila data pengguna sudah dimuat.

Perilaku:

- Mobile membuka bottom sheet pencarian dengan input terfokus.
- Desktop membuka panel hasil di bawah kolom pencarian.
- Hasil dikelompokkan sebagai `Modul`, `Meter`, dan `Material`.
- Menekan hasil menavigasi ke layar tujuan dan, untuk meter atau material, memilih item tersebut bila memungkinkan.
- Keadaan kosong berbunyi `Tidak ada hasil untuk "..."`.
- Tombol tutup dan tombol Escape bekerja.

#### Notifikasi

- Lonceng membuka bottom sheet `Perlu perhatian`.
- Isi daftar sama dengan alert Beranda.
- Setiap baris menuju layar penyelesaian.
- Tidak ada tombol “tandai sudah dibaca” kecuali keadaan tersebut benar-benar disimpan.
- Bila tidak ada alert, sheet menampilkan keadaan kosong yang positif.

#### Profil

- Avatar membuka sheet atau menu profil.
- Isi: nama, username, peran, Plant Banjarmasin, versi ESS, tombol `Keluar`.
- Untuk Administrator, tautan pengelolaan boleh ditampilkan, tetapi tidak menggantikan sidebar atau sheet Lainnya.
- Keluar adalah tindakan sekunder, bukan tombol merah besar.

### 4.2 Tombol

| Jenis | Pemakaian | Gaya |
|---|---|---|
| Utama | Satu tindakan utama per form atau kartu | Biru utama, teks putih, radius 16px, tinggi 50px |
| Sekunder | Pratinjau, batal, muat ulang, ekspor | Bidang `--field`, teks ink, shadow tile |
| Emas | Aksi cepat tengah atau sorotan terbatas | Emas, teks biru gelap |
| Bahaya | Tolak, batalkan permintaan, nonaktifkan | Bidang merah lembut, teks merah gelap |
| Teks | Lihat semua, lihat rincian | Biru utama, semibold, target 44px |
| Ikon | Cari, lonceng, tutup, menu | Bidang transparan atau kartu, 44×44px |

Keadaan wajib:

- Default.
- Hover hanya pada perangkat dengan hover.
- Active atau pressed: `transform:scale(.98)` selama 120ms.
- Focus visible: outline biru 2px dan offset 2px, atau focus ring token.
- Disabled: opacity .55, kursor tidak diizinkan, alasan terlihat di dekat tombol bila penyebabnya bukan hal yang jelas.
- Loading: teks berubah menjadi tindakan yang sedang berjalan, misalnya `Menyimpan...`, tombol dinonaktifkan, lebar tombol tidak melompat.
- Sukses dan gagal disampaikan melalui pesan status, bukan hanya perubahan warna tombol.

Jangan memakai `transition:all`. Transisi hanya untuk `background-color`, `color`, `opacity`, `transform`, dan `box-shadow` yang memang berubah.

### 4.3 Form

- Label selalu di atas field, kalimat biasa, bukan placeholder sebagai pengganti label.
- Field tinggi 50px, radius 14px, latar `--field`, shadow inset ringan.
- Input angka memakai `inputmode` yang sesuai dan format Indonesia.
- Placeholder memberi contoh format, misalnya `Contoh: 20.985,33`.
- Petunjuk berada di bawah field dengan ukuran 12px.
- Kesalahan berada di bawah field, berwarna merah gelap, dan dihubungkan dengan `aria-describedby`.
- Field tidak valid memakai cincin merah lembut dan teks kesalahan. Warna saja tidak cukup.
- Select mempunyai chevron yang jelas dan target 50px.
- Field tanggal dan bulan tidak dipaksa menjadi teks bebas.
- Form dua kolom mulai 640px. Di mobile, field penting satu kolom.
- Tombol utama berada setelah field terakhir. Pada form panjang mobile, tombol utama boleh sticky di atas bottom nav, asalkan tidak menutup pesan kesalahan.
- Pratinjau utility tetap menjadi langkah sebelum simpan.
- Koreksi data tetap meminta alasan wajib.

### 4.4 Kartu dan tile

#### Kartu seksi

- Latar putih, radius 22px, padding 16px, shadow kartu.
- Header kartu: ikon bidang lembut, judul, subjudul, aksi kanan.
- Jarak header ke isi 12px.
- Kartu tidak mempunyai border tebal.

#### KPI tile

- Grid empat kolom, gap 8px.
- Padding 10px.
- Radius 17px.
- Ikon 34px, label 11px, angka 25px, meta 10–11px.
- Chevron berada di kanan bawah atau kanan tengah.
- Seluruh tile adalah satu tombol. Jangan menaruh tombol lain di dalamnya.
- Nama aksesibel menyebut label, angka, dan meta.

#### Utility box

- Grid empat kolom, gap 8px.
- Padding 10px 8px.
- Ikon 32px, nama 11px, angka 19px, satuan 11px, tren 10–11px.
- Progress bar tinggi 5px.
- Keadaan belum diisi memakai bidang peringatan lembut dan teks `Belum diisi`.
- Keadaan perlu dicek memakai bidang merah lembut dan teks `Perlu dicek`.
- Angka tidak boleh terpotong. Bila angka terlalu panjang, satuan turun ke baris meta, bukan font mengecil tanpa batas.

#### Mini tile status

- Grid empat kolom di mobile, gap 8px.
- Bidang pastel sesuai keadaan.
- Ikon 30px, label 11px, nilai 14–16px.
- Mini tile yang tidak dapat ditekan tidak mempunyai chevron.

### 4.5 Tabel dan daftar riwayat

Desktop:

- Header tabel 12px, semibold, muted, kalimat biasa.
- Baris tinggi minimal 48px.
- Angka rata kanan dan tabular.
- Pemisah baris `--line-soft`.
- Baris total memakai bidang `--field` dan radius pada ujungnya.
- Aksi baris berada di kanan dan tidak memenuhi sel data.

Mobile:

- Tabel lebar berubah menjadi daftar kartu baris bila kolom lebih dari tiga.
- Setiap baris menampilkan judul utama, meta, nilai di kanan, pill status, dan aksi di bawahnya.
- Tabel tiga kolom seperti laporan biaya per hari boleh tetap menjadi tabel.
- Area gulir horizontal hanya untuk tabel template Import ORS dan harus mempunyai petunjuk visual bahwa tabel dapat digeser.
- Pencarian riwayat berada di atas daftar, dengan ikon pencarian dan tombol hapus teks bila ada isi.

Keadaan daftar:

- Memuat: skeleton berbentuk baris, bukan spinner di tengah layar.
- Kosong: ikon, judul singkat, penjelasan, dan tindakan berikutnya bila ada.
- Galat: pesan yang menyebut apa yang gagal dan tombol `Coba lagi`.
- Lebih banyak: tombol sekunder `Tampilkan lebih banyak`, bukan gulir tak berujung.

### 4.6 Dialog dan bottom sheet

Mobile:

- Dialog tindakan pendek menjadi bottom sheet.
- Radius atas 26px, pegangan kecil di atas, padding 20px 16px, jarak aman bawah.
- Judul 18px, subjudul 13px.
- Tombol batal dan simpan sejajar bila labelnya pendek; bertumpuk bila label panjang.
- Sheet pencarian, notifikasi, profil, Isi cepat, dan Lainnya memakai pola yang sama.

Desktop:

- Dialog berada di tengah, lebar maksimal 480px untuk form pendek dan 640px untuk pratinjau import.
- Radius 22px.
- Latar belakang `rgba(6,29,102,.45)`.
- Fokus awal masuk ke field pertama atau judul dialog.
- Escape menutup, fokus kembali ke tombol pembuka.
- Dialog tidak boleh kehilangan isian hanya karena pengguna menekan area luar pada form koreksi yang belum disimpan. Untuk form penting, penutupan dari area luar dimatikan atau meminta konfirmasi.

### 4.7 Sidebar desktop collapsible

- Lebar terbuka: 248px.
- Lebar tertutup: 76px.
- Tombol ciutkan berada di header sidebar atau tepi sidebar, ikon chevron, label aksesibel `Ciutkan menu` atau `Bentangkan menu`.
- Keadaan disimpan di `localStorage` dengan kunci `ess_sidebar`.
- Item menu tinggi 48px, radius 16px, ikon 21px, label 14px.
- Item aktif: bidang `--accent-soft`, teks biru utama, indikator emas kecil di kiri atau bawah ikon.
- Badge antrean berada di kanan label. Saat sidebar tertutup, badge menjadi titik jumlah kecil di sudut ikon.
- Kelompok menu dipisah jarak 18px dan label kelompok 12px semibold muted.
- Footer sidebar: avatar, nama, peran, tombol keluar ikon.
- Saat tertutup, label disembunyikan secara visual tetapi tetap tersedia untuk pembaca layar dan tooltip.
- Transisi lebar 180ms. Konten tidak melompat karena grid memakai kolom sidebar yang tetap.
- Pada 1024px sampai 1279px, sidebar boleh mulai dalam keadaan tertutup bila ruang konten sempit, tetapi pilihan pengguna tetap dihormati setelah ia mengubahnya.

### 4.8 Bottom nav mobile

- Bar fixed dengan margin kiri kanan 12px, bawah `10px + safe-area`, radius 22px, shadow nav.
- Grid lima kolom.
- Item biasa tinggi minimal 56px, ikon 21px, label 11px.
- Item aktif biru utama, bidang biru lembut, garis emas pendek 18px di bawah label atau di atas item.
- Tombol tengah 58×58px, lingkaran biru utama, cincin emas 3px, terangkat 18px, ikon tambah atau petir putih 24px.
- Label visual kecil `Isi` boleh berada di bawah tombol tengah bila tidak membuat bar terlalu tinggi. Bila tidak ada label visual, `aria-label="Isi cepat"` wajib.
- Badge Sparepart biru utama dengan teks putih dan border putih 2px.
- Konten halaman mempunyai padding bawah minimal 112px agar tidak tertutup nav.

### 4.9 Pill, badge, progress, dan grafik

Pill status:

- Tinggi 24–28px, padding horizontal 9px, radius penuh, teks 11px semibold.
- Selesai atau disetujui: hijau lembut.
- Menunggu: biru lembut.
- Belum lengkap: kuning lembut.
- Perlu dicek atau ditolak: merah lembut.
- Netral: surface dengan teks muted.

Progress:

- Trek tinggi 6px, radius penuh, latar surface.
- Isian biru utama normal, emas saat mendekati batas, merah saat melewati batas.
- Nilai persen ditulis sebagai teks di dekat progress bila progress menjadi informasi penting.
- `role="progressbar"` dan nilai aria harus sesuai.

Grafik:

- Garis utama biru, batas emas putus-putus, titik data putih dengan cincin biru.
- Area isian biru transparan sangat tipis.
- Batang normal biru lembut, hari ini biru utama, lewat batas merah hanya untuk batang yang memang melewati batas.
- Label sumbu 11px muted.
- Keterangan grafik menyebut nilai tertinggi atau total, bukan mengulang judul.
- Grafik mempunyai ringkasan teks untuk pembaca layar.

### 4.10 Gerak

- Masuk layar: opacity dan translateY 8px, 240ms.
- Kartu Beranda muncul bertahap maksimal empat kartu pertama, jeda 40ms.
- Angka utility boleh count-up sekali setelah data dimuat, maksimal 500ms.
- Tab periode berubah tanpa animasi angka yang mengganggu pembacaan.
- Bottom sheet naik 260ms.
- Sidebar berubah lebar 180ms.
- Semua gerak dimatikan pada `prefers-reduced-motion:reduce`.
- Tidak ada animasi hover yang mengangkat kartu di mobile.
- Tidak ada animasi berulang selain skeleton memuat.

---

## 5. Spesifikasi layar per modul

### 5.1 Beranda

Desktop:

- Grid 12 kolom, gap 16px.
- Sapaan dan KPI selebar penuh.
- Budget 7 kolom, Status isian 5 kolom.
- Utility 12 kolom.
- Biaya utility 7 hari 7 kolom, Perlu perhatian 5 kolom.
- Good Issue menunggu dan Kalibrasi masing-masing 6 kolom bila keduanya tampil.
- Pengelolaan Administrator selebar penuh dengan empat tautan sejajar.

Mobile:

- Satu kolom, padding 16px, gap seksi 14px.
- KPI dan utility tetap empat kolom rapat.
- Kartu budget memakai susunan ring tengah.
- Alert maksimal tiga baris.

### 5.2 Utility terpadu

Urutan:

1. Judul `Utility` dan subjudul `Angka meter dan pemakaian harian`.
2. Alert lewat batas bila ada.
3. Kartu form `Isi angka meter`.
4. Kartu `Meter hari ini` berisi lima meter.
5. Kartu tren meter terpilih.
6. Kartu riwayat.

Kartu meter:

- Mobile dua kolom untuk lima meter, kartu terakhir boleh selebar dua kolom bila isinya panjang.
- Desktop tiga kolom.
- Setiap kartu menampilkan ikon, nama, pill status, angka pemakaian, batas, progress, tarif, dan biaya hari ini.
- Kartu terpilih mempunyai cincin biru 2px.
- Solar ditampilkan dengan satuan Liter dan keterangan batas belum ditetapkan bila memang belum ada.

Form:

- Meter, tanggal, angka meter atau pemakaian gas.
- Chip informasi meter diganti baris meta yang jelas, misalnya `Tarif Rp19.279 per kg`.
- Tombol `Pratinjau` sekunder dan `Simpan` utama.
- Hasil pratinjau memakai daftar definisi: pemakaian, biaya, batas, sisa atau kelebihan, status.

### 5.3 POC

- Kartu ringkasan berisi hasil hari ini, pembanding, dan biaya per 1.000 pcs.
- Bila belum diisi, ringkasan menjadi keadaan kosong dengan tombol `Isi POC hari ini` yang memindahkan fokus ke field pcs.
- Form berisi tanggal, hasil produksi, berat per pcs opsional.
- Riwayat memakai daftar baris dengan tanggal, pcs, berat, dan aksi koreksi.

### 5.4 Sparepart

- Bagian atas menampilkan tiga ringkasan kecil: menunggu, disetujui bulan ini, stok material tercatat.
- Form Good Issue: material, jumlah, alasan, referensi pekerjaan.
- Informasi material menampilkan kode, satuan, stok, harga terakhir, dan jumlah yang sedang menunggu.
- Antrean persetujuan tampil sebelum riwayat bila ada.
- Tombol `Setujui` utama kecil dan `Tolak` bahaya kecil.
- Permintaan sendiri tidak menampilkan tombol setujui untuk diri sendiri.
- Riwayat dan stok mempunyai pencarian yang jelas cakupannya. Bila satu kolom pencarian menyaring riwayat dan stok, labelnya `Cari riwayat dan stok`. Bila cakupannya berbeda, pisahkan kolomnya.

### 5.5 Laporan

- Ringkasan tiga tile: total biaya utility 7 hari, total POC 7 hari, Good Issue menunggu.
- Tabel biaya per hari dan POC.
- Kartu unduh laporan memakai tab segmen `Harian` dan `Bulanan`.
- Tombol format: CSV, Excel, PDF, Cetak.
- Laporan per tanggal memakai form tanggal dan hasil tabel yang sama gayanya dengan tabel 7 hari.
- Tampilan cetak menghilangkan navigasi, tombol, pencarian, dan shadow. Judul laporan, plant, periode, dan waktu cetak harus terlihat.

### 5.6 Kalibrasi

- Tab segmen `Jadwal` dan `Master alat`.
- Ringkasan bulan ini: jumlah terjadwal, selesai, belum selesai, total master alat.
- Baris jadwal: kode, nama alat, lokasi, periode, pill status.
- Baris master: kode, nama, lokasi, parameter, merek, rentang, resolusi, status aktif.
- Pencarian berdasarkan kode, nama, atau lokasi.
- Keadaan kosong menyebut data belum terimport dan, untuk Administrator, memberi jalan ke Import ORS.

### 5.7 Pengguna

- Daftar pengguna memakai avatar inisial, nama, username, pill peran, status akun, dan aksi.
- Form buat pengguna terpisah dari daftar.
- Kata sandi awal dan ulangi kata sandi mempunyai petunjuk minimal 10 karakter.
- Aksi ubah kata sandi dan nonaktifkan memakai dialog.
- Pengguna tidak dapat menonaktifkan akunnya sendiri bila aturan backend melarangnya; tombolnya disembunyikan atau dinonaktifkan dengan penjelasan.

### 5.8 Import ORS

Stepper empat langkah:

1. `Pilih jenis data`
2. `Unduh template`
3. `Unggah berkas`
4. `Periksa hasil`

Aturan:

- Jenis data memakai select atau daftar pilihan yang jelas.
- Format kolom ditampilkan dalam tabel atau daftar definisi, bukan paragraf panjang.
- Area unggah mempunyai border putus-putus tipis, ikon unggah, nama berkas, ukuran, dan tombol ganti berkas.
- Pratinjau menampilkan jumlah baris terbaca dan contoh baris pertama.
- Hasil import menampilkan jumlah berhasil, dilewati karena duplikat, dan gagal.
- Baris gagal dapat dilihat dengan alasan per baris.
- Tombol import dinonaktifkan sebelum berkas dipilih.

### 5.9 Pengaturan

Kelompok pengaturan:

- `Angka awal meter`
- `Budget sparepart` bila backend siap
- `Batas harian` hanya untuk batas yang benar-benar dapat diubah dan tersimpan

Setiap kelompok adalah kartu terpisah dengan penjelasan singkat, form, dan pesan hasil.

Budget sparepart:

- Field bulan, nominal budget, sumber atau keterangan penetapan.
- Menampilkan budget aktif bulan berjalan.
- Perubahan budget tercatat di audit log.
- Bila backend belum siap, kelompok ini tidak ditampilkan sebagai kontrol mati. Kartu Beranda tetap jujur bahwa budget belum ditetapkan.

### 5.10 Audit log

- Pencarian berdasarkan nama, tindakan, atau keterangan.
- Baris audit: ikon tindakan, nama pelaku, tindakan, waktu, keterangan.
- Pill hanya untuk jenis tindakan yang penting, misalnya koreksi, import, pengelolaan akun.
- Daftar dibatasi dan mempunyai tombol tampilkan lebih banyak.
- Waktu ditampilkan dalam zona WITA dan format Indonesia.

---

## 6. Pemetaan skill dan role ke keputusan

Pemetaan ini adalah syarat bukti. Menyebut nama skill saja tidak cukup; integrator harus menunjukkan keputusan yang dihasilkan dan bukti pemeriksaannya.

| Sumber | Aturan spesifik | Keputusan pada ESS | Bukti yang harus ada |
|---|---|---|---|
| Agency Agents UI Designer `design-ui-designer.md:21-26` | Sistem komponen, token, hierarki, responsif, dan WCAG AA menjadi misi utama | Token warna, radius, shadow, spacing, dan tipografi ditetapkan sebelum komponen; semua modul memakai kartu, tombol, form, pill, dan daftar yang sama | Blok `:root` pada `main.go`, screenshot Beranda dan satu modul form, hasil pemeriksaan kontras |
| Agency Agents UI Designer `design-ui-designer.md:42-46` | Fondasi komponen didahulukan, aksesibilitas dibangun sejak awal | Header, KPI, utility box, alert, sheet, dialog, sidebar, dan bottom nav dispesifikasikan sebagai komponen bersama | Daftar class komponen dan pemakaiannya di lebih dari satu layar |
| Agency Agents UI Designer `design-ui-designer.md:240-250` | Komponen mempunyai variasi dan state; hierarki, warna semantik, spacing, dan shadow mempunyai sistem | Tombol, form, pill, progress, dan tile mempunyai state default, hover, pressed, focus, disabled, loading, kosong, dan galat | Screenshot atau tes interaksi untuk focus, disabled, loading, kosong, dan galat |
| Agency Agents UI Designer `design-ui-designer.md:252-256` | Handoff berisi ukuran, dokumentasi komponen, dan QA | Dokumen ini memberi ukuran piksel, token, perilaku, dan daftar bukti | Checklist QA integrator dengan file dan baris perubahan |
| Agency Agents UI Designer `design-ui-designer.md:293-297` | State interaktif, loading, error, dan empty harus dirancang | Skeleton, keadaan kosong, pesan galat, dan tombol coba lagi menjadi bagian tiap daftar dan kartu data | Screenshot keadaan kosong dan galat, bukan hanya keadaan berisi |
| Agency Agents UI Designer `design-ui-designer.md:302-310` | Breakpoint mobile, tablet, desktop, dan desktop besar; grid dan perilaku komponen dijelaskan | Mobile satu kolom dengan tile empat kolom, tablet form dua kolom, desktop grid 12 kolom dan sidebar | Screenshot 390px, 768px, dan desktop minimal 1280px |
| Agency Agents UI Designer `design-ui-designer.md:315-324` | Kontras 4.5:1, keyboard, pembaca layar, fokus, target sentuh 44px, reduced motion, teks dapat diskalakan | Target ikon 44px, focus visible, label aksesibel, pill berteks, reduced motion, input 16px | Tes keyboard, pemeriksaan target sentuh, screenshot focus, dan pengujian reduced motion |
| Agency Agents UX Architect `design-ux-architect.md:288-307` | Navigasi utama terbatas, hierarki visual jelas, CTA dan pola interaksi konsisten | Bottom nav empat tujuan dan satu aksi cepat; modul lain masuk Lainnya; sidebar desktop berkelompok | Peta navigasi dan tes mencapai Kalibrasi serta modul Administrator dari mobile |
| Agency Agents UX Architect `design-ux-architect.md:323-332` | Variabel CSS, breakpoint, template komponen, arsitektur informasi, dan prioritas konten | Beranda disusun dari ringkasan ke tindakan; token menjadi fondasi semua layar | Blok token dan urutan DOM Beranda yang sama dengan hierarki visual |
| Agency Agents UX Architect `design-ux-architect.md:369-377` | Mobile-first, peningkatan tablet dan desktop, keyboard, pembaca layar, kontras AA | Desain dimulai dari 390px, desktop memperluas grid dan sidebar tanpa mengubah makna data | Screenshot berdampingan mobile dan desktop dengan data yang sama |
| Hallmark `SKILL.md:20` | Warna dan font melalui token `:root`; tidak ada warna literal setelah blok token | Semua warna baru masuk token; warna grafik membaca token yang sama | Pencarian kode menunjukkan hex hanya di token, favicon, dan data URI yang tidak dapat memakai variabel |
| Hallmark `SKILL.md:21` | Tidak memakai `transition:all`; tidak menganimasikan width, height, top, atau left | Transisi dibatasi pada warna, opacity, transform, dan shadow; sidebar memakai transform atau grid yang tidak menimbulkan lompatan kasar | Pencarian `transition:all` kosong dan daftar transisi komponen |
| Hallmark `SKILL.md:23-26` | `overflow-x:clip`, grid `minmax(0,1fr)`, focus visible, reduced motion | Tile empat kolom memakai `repeat(4,minmax(0,1fr))`; teks panjang dapat membungkus; fokus selalu terlihat | Screenshot 390px tanpa gulir horizontal dan screenshot focus |
| Hallmark `SKILL.md:27` | Tidak mengarang metrik, testimoni, logo, atau jumlah | KPI PM dan WO referensi tidak disalin; budget ring kosong bila budget belum ditetapkan; badge berasal dari alert nyata | Pemeriksaan data Beranda terhadap sumber data dan keadaan budget belum ditetapkan |
| Hallmark `SKILL.md:28-30` | Tidak memakai eyebrow, label kapital bertracking, meta bertitik tengah, panah menempel pada teks, titik status dekoratif, gradasi ungu-biru, kartu dalam kartu, atau emoji sebagai ikon | Kicker lama dihapus; meta dipisah baris atau koma; chevron menjadi ikon terpisah; status memakai pill berteks; emoji sapaan tidak dipakai | Pencarian class kicker kosong, screenshot header dan kartu, daftar ikon SVG |
| Hallmark `SKILL.md:136-137` | Satu gaya tombol utama, satu lebar kontainer, radius konsisten per tingkat, kontrol mempunyai state, gerak hanya transform dan opacity | Tombol utama tunggal berwarna biru; radius kartu, tile, field, dan sheet dibedakan menurut tingkat; gerak dibatasi | Inventaris class tombol dan radius pada CSS |
| Hallmark `SKILL.md:144-148` | Sweep visual, temuan diperbaiki, hasil tidak dikarang | Integrator menjalankan pemeriksaan visual dan melaporkan temuan yang belum lolos | Log pemeriksaan, screenshot sebelum dan sesudah, daftar temuan tersisa |
| No Slop UI `SKILL.md:22` | Skill visual tidak mengalahkan kebutuhan produk, aksesibilitas, lokalisasi, kebenaran data, atau sistem desain repo | Keputusan owner tentang clay, radius besar, empat kotak utility, dan palet Sari Roti menang atas larangan umum radius dan grid metrik | Catatan pengecualian owner pada CSS dan dokumen ini |
| No Slop UI `SKILL.md:29-37` | Sidebar, kartu, tombol, tipografi, spacing, border, transisi, input, dan ikon harus terkendali | Sidebar 248px, spacing skala 4px, transisi 120–180ms, label form di atas field, ikon 16–22px | Screenshot sidebar terbuka dan tertutup, pengukuran spacing |
| No Slop UI `SKILL.md:41-43` | Warna proyek yang ada dipakai lebih dulu; jangan mengarang kombinasi warna | Biru `#0A2A8F` dan emas `#E9B44C` dipertahankan; teal referensi tidak masuk | Token warna dan pencarian warna teal pada CSS |
| No Slop UI `SKILL.md:80-94` | Hindari glassmorphism, gradasi dekoratif, eyebrow, hero dashboard, copy dekoratif, grafik palsu, badge tanpa data, pill di mana-mana, shadow dramatis | Sapaan dibuat ringkas, grafik hanya dari data, badge hanya jumlah nyata, pill hanya status dan tab, shadow ditahan | Screenshot Beranda dan daftar badge beserta sumber jumlahnya |
| Impeccable `SKILL.md:15-16` | Ambisi disesuaikan mode; hasil render diperiksa pada ukuran kirim | ESS diperlakukan sebagai Operate; bukti wajib screenshot 390px dan desktop | Screenshot hasil render, bukan hanya pembacaan kode |
| Impeccable `SKILL.md:28-29` | Brief menang; redesign mempertahankan kebenaran produk dan fungsi | Palet owner, modul nyata, dan larangan PM live dipertahankan; tampilan lama boleh diganti tanpa mengubah fungsi | Tes fungsi utama tetap lolos setelah perubahan visual |
| Impeccable `SKILL.md:38` | Mode Operate mengutamakan keterpindaian, konsistensi, harapan native, dan konteks pemakaian nyata | KPI, utility, alert, dan form disusun untuk tindakan harian; dekorasi plant tidak mengalahkan data | Uji alur isi meter, POC, Good Issue, dan persetujuan |
| Bahasa Indonesia `SKILL.md:9` | Tulis seperti rekan developer Indonesia yang memahami konteks | Copy UI memakai bahasa kerja yang langsung, misalnya `Perlu perhatian`, `Belum diisi`, `Lihat semua utility` | Daftar copy UI hasil perubahan |
| Bahasa Indonesia `SKILL.md:20` | Preset profesional, repo-natural, dan lugas | Istilah repo seperti Good Issue, POC, Import ORS, dan baseline dipertahankan; kalimat penghubung bahasa Indonesia | Pemeriksaan copy tidak mencampur judul Inggris dari referensi |
| Bahasa Indonesia `references/core.md:7` | Bahasa jelas, ringkas, sesuai situasi; jangan menerjemahkan struktur Inggris kata demi kata | `Operational Alerts` menjadi `Perlu perhatian`; `View Details` menjadi `Lihat rincian`; `Remaining Budget` menjadi `Sisa budget` | Screenshot Beranda berbahasa Indonesia |
| Bahasa Indonesia `references/core.md:55-63` | Istilah teknis mengikuti repo dan tidak memaksa padanan yang membingungkan | Good Issue, POC, ORS, WBP, LWBP, dan Mmbtu tetap dipakai; kata umum memakai bahasa Indonesia | Glosarium singkat pada laporan integrator |
| Bahasa Indonesia `references/core.md:65-81` | Hindari nominalisasi berat dan struktur kaku | Pesan memakai kalimat langsung, misalnya `Budget bulan ini belum ditetapkan Administrator.` | Contoh pesan kosong, galat, dan sukses |
| Bahasa Indonesia `references/core.md:114` | Format angka, tanggal, dan satuan Indonesia untuk prosa manusia | Nominal memakai titik ribuan, desimal memakai koma, tanggal memakai nama bulan Indonesia | Screenshot angka utility, POC, dan budget |

### 6.1 Pengecualian yang disadari

| Aturan umum | Keputusan ESS | Alasan |
|---|---|---|
| No Slop UI melarang radius kartu di atas 12px | Radius kartu 22px, tile 17px | Referensi owner dan bahasa clay ESS yang sudah dikunci |
| No Slop UI melarang grid kartu metrik sebagai bawaan dashboard | KPI empat tile dipakai | Beranda memang membutuhkan ringkasan operasional yang dapat ditekan; datanya nyata dan labelnya spesifik |
| No Slop UI melarang pill di mana-mana | Pill hanya status, tab periode, dan badge | Pill tidak dipakai untuk tombol utama atau navigasi biasa |
| No Slop UI melarang transform pada hover | Pressed memakai scale .98; hover tidak mengangkat kartu | Umpan balik sentuh dibutuhkan, efek hover dramatis tidak |
| Hallmark mengarah pada body 16px | Body dashboard 14px, input 16px | Kepadatan Operate dan referensi; input tetap 16px agar nyaman dan tidak memicu zoom mobile |
| Referensi memakai foto plant | Bidang geometris atau aset asli owner | Tidak ada aset plant yang terverifikasi pada tugas ini; foto stok dapat menyesatkan |

---

## 7. Inkonsistensi UI saat ini terhadap referensi dan spec

Audit berdasarkan `htmlPage` baris 645–2118.

### 7.1 Header dan identitas

1. **Header mobile belum mempunyai pencarian, lonceng, dan avatar.** Topbar saat ini hanya logo, nama, peran, dan tombol Keluar. Referensi menempatkan pencarian, notifikasi, dan profil di header.
2. **Tombol Keluar terlalu menonjol di header mobile.** Tindakan keluar seharusnya berada di menu profil.
3. **Tidak ada tombol menu mobile.** Modul di luar bottom nav sulit dicapai, terutama Kalibrasi dan modul Administrator.
4. **Logo ESS berupa kotak teks.** Bentuknya konsisten dengan token lama, tetapi belum mempunyai bidang ikon dan hierarki dua baris sekuat referensi. Integrator tidak boleh mengarang logo baru; gunakan mark ESS yang ada dan rapikan proporsinya.
5. **Sapaan belum personal.** Judul hanya `Selamat pagi` dan tanggal pada subjudul. Referensi mempunyai nama pengguna dan status ringkas.
6. **Status operasional belum ada.** Status yang ditampilkan nanti harus berarti kelengkapan isian atau alert nyata, bukan klaim plant beroperasi.

### 7.2 Beranda dan hierarki

7. **Tidak ada KPI empat tile.** Beranda langsung masuk Utility, lalu Biaya sparepart dan Status hari ini. Referensi memberi ringkasan empat angka sebelum kartu besar.
8. **Urutan kartu desktop belum sama dengan prioritas mobile.** Utility selebar penuh, biaya dan status sejajar, grafik dan antrean sejajar. Kalibrasi dan Pengelolaan tidak mempunyai tempat grid yang sama jelasnya.
9. **Kartu Kalibrasi dan Pengelolaan dapat terasa seperti sisa daftar.** Keduanya belum memakai pola header ikon, ringkasan, dan aksi yang sama dengan kartu utama.
10. **Good Issue menunggu disembunyikan bila kosong.** Itu hemat ruang, tetapi status antrean sudah diwakili KPI dan Status isian. Perilaku ini boleh dipertahankan asalkan KPI tetap menunjukkan nol.
11. **Biaya utility tujuh hari dapat hilang bila data kurang dari dua hari.** Perilaku jujur ini dipertahankan, tetapi keadaan kosongnya perlu dijelaskan bila kartu tetap ditampilkan.
12. **Tidak ada seksi Perlu perhatian terpadu.** Alert lewat batas hanya ada di layar Utility, antrean ada di kartu terpisah, isian belum lengkap ada di checklist. Pengguna harus menyimpulkan sendiri masalah terpenting.

### 7.3 Utility empat kotak

13. **Empat kotak belum mempunyai ikon.** Referensi memakai ikon khas untuk tiap utility; kotak saat ini hanya nama, angka, tren, dan progress.
14. **Tidak ada tab periode.** Kotak selalu hari ini. Tab Hari ini, Minggu ini, dan Bulan ini belum ada.
15. **Kotak belum diisi kehilangan konteks batas dan tren.** Kotak hanya menampilkan nama dan `Belum diisi`; pengguna tidak tahu batas hariannya.
16. **Chevron tidak ada.** Kotak dapat ditekan, tetapi petunjuk visualnya lemah.
17. **Nama kotak tidak sepenuhnya konsisten.** Beranda memakai `LWBP`, `WBP`, `Air PDAM`, `Gas LPG`; layar Utility memakai label meter yang lebih panjang. Perbedaan ini boleh ada untuk kepadatan, tetapi harus disengaja dan konsisten.
18. **Solar tidak terlihat di Beranda.** Ini sesuai keputusan empat kotak, tetapi tautan `Lihat semua` harus menjelaskan bahwa Utility terpadu memuat meter lain termasuk Solar.
19. **Tren naik dan turun sama-sama merah.** Aturan sekarang membuat penurunan pemakaian terlihat buruk. Tren harus dinilai menurut konteks data.
20. **Progress bar tidak selalu disertai persen teks.** Pengguna harus membuka Utility untuk tahu sisa batas.

### 7.4 Budget sparepart

21. **Tidak ada ring budget.** Kartu biaya hanya daftar definisi menunggu dan disetujui.
22. **`budgetHtml` masih kosong.** Ini bukti budget belum menjadi data UI yang siap; ring tidak boleh diisi angka contoh.
23. **Nominal disetujui tidak dibatasi bulan berjalan pada tampilan Beranda.** Judul dan subjudul harus menyebut periode yang sebenarnya dihitung.
24. **Tidak ada pill status budget, sisa budget, sparkline, atau tautan rincian.** Pola referensi belum terpetakan.
25. **Tidak ada jalan menetapkan budget dari Beranda untuk Administrator.** Bila backend budget ditambahkan, jalan ini harus menuju Pengaturan.

### 7.5 Status, alert, dan antrean

26. **Status hari ini memakai checklist vertikal.** Pola ini jelas, tetapi belum memakai empat mini tile dan panel berikutnya seperti referensi.
27. **Pill checklist dan tombol tindakan dapat membuat baris ramai di 390px.** Baris Utility, POC, dan Sparepart perlu diuji dengan meta terpanjang.
28. **Alert belum mempunyai tingkat keparahan dan waktu yang konsisten.** Pill status ada di beberapa tempat, tetapi belum menjadi daftar alert terpadu.
29. **Badge bottom nav hanya untuk Sparepart.** Belum ada badge notifikasi untuk alert lain.
30. **Antrean Good Issue mencampur ringkasan dan tindakan persetujuan.** Ini berguna, tetapi tombol Setujui dan Tolak harus tetap mudah dibedakan dari nilai dan alasan.

### 7.6 Navigasi

31. **Bottom nav tengah adalah POC, bukan aksi cepat.** Ikon kotak POC yang terangkat dapat terbaca sebagai tombol utama, padahal POC hanya satu modul.
32. **Laporan masuk bottom nav, Kalibrasi tidak.** Kalibrasi hanya dapat dicapai dari kartu Beranda di mobile dan sidebar di desktop.
33. **Modul Administrator tidak masuk bottom nav.** Pengguna mobile harus melalui kartu Pengelolaan di Beranda.
34. **Bottom nav aktif memakai bidang inset, bukan indikator garis.** Ini tidak salah, tetapi belum mengikuti pola referensi dan dapat terasa berat.
35. **Sidebar desktop tidak dapat diciutkan.** Lebar tetap 248px.
36. **Sidebar tidak berkelompok.** Modul utama dan Administrator berada dalam satu daftar.
37. **Sidebar footer hanya nama, peran, dan Keluar.** Belum ada avatar dan menu profil.
38. **Badge sidebar hanya untuk Sparepart.** Alert lain belum terwakili.

### 7.7 Komponen dan gaya

39. **Kicker masih dipakai di delapan layar.** Contohnya `Isian harian`, `Gudang 4000`, `Ringkasan`, dan `Administrator`. Pola eyebrow ini bertentangan dengan Hallmark dan No Slop UI.
40. **Inline style masih tersebar.** Judul kecil, margin, dan pembungkus konten memakai `style="..."`, sehingga spacing dan ukuran tidak sepenuhnya berasal dari token.
41. **Ukuran font kecil ditulis langsung di beberapa tempat.** Contohnya judul Jadwal dan Master alat memakai `font-size:14px` inline.
42. **Radius dan shadow clay cukup konsisten, tetapi shadow masih berat.** Empat lapis shadow pada kartu dan tile membuat permukaan terasa tebal dibanding referensi yang ringan.
43. **Kartu di dalam kartu terjadi pada Utility dan meter.** Ini dapat diterima untuk tile data, tetapi kartu meter di layar Utility memakai shadow kartu penuh sehingga hierarkinya bersaing dengan kartu induk.
44. **Tombol utama, sekunder, dan bahaya sudah ada, tetapi belum ada tombol emas, tombol ikon standar, dan sheet.** Komponen baru harus masuk sistem yang sama.
45. **Dialog hanya satu pola tengah.** Di mobile, dialog koreksi belum menjadi bottom sheet.
46. **Pencarian riwayat belum mempunyai ikon dan tombol hapus.** Labelnya jelas, tetapi pola pencariannya belum sama dengan pencarian global yang direncanakan.
47. **Tabel riwayat sebagian menjadi daftar baris dan sebagian tabel.** Perbedaan ini perlu aturan responsif yang tertulis agar tidak terasa acak.
48. **Keadaan kosong belum seragam.** Ada teks kosong, skeleton utility, dan pesan memuat. Ikon, judul, penjelasan, dan tindakan berikutnya belum konsisten.
49. **Meta sering digabung dengan titik tengah.** Contohnya peran dan plant, Mmbtu dan biaya, lokasi dan periode. Meta penting sebaiknya dipisah baris atau diberi label.
50. **Chevron dan tautan belum konsisten.** Ada `Lihat semua`, `Lihat`, dan `Proses` tanpa ikon chevron yang sama.

### 7.8 Copy dan bahasa

51. **Sebagian copy sudah bahasa Indonesia yang baik.** Contohnya `Belum diisi`, `Menunggu persetujuan`, dan `Tampilkan lebih banyak` dipertahankan.
52. **Istilah `baseline` muncul tanpa penjelasan pada beberapa tempat.** Gunakan `angka awal (baseline)` pada kemunculan pertama di layar tersebut.
53. **Subjudul Pengaturan terlalu padat.** Tarif gas, rumus Mmbtu, dan baseline berada dalam satu kalimat panjang.
54. **Format template Import ORS sangat teknis dan panjang.** Informasi kolom perlu dipecah menjadi tabel yang dapat dipindai.
55. **Pesan status plant belum mempunyai bahasa yang aman.** Jangan memakai `Operasional` bila yang diketahui hanya kelengkapan isian.

### 7.9 Aksesibilitas dan interaksi

56. **Target sentuh sebagian sudah baik.** Tombol utama 48px, tombol kecil 44px, bottom nav 52px. Tombol ikon baru harus mengikuti minimum 44px.
57. **Focus visible sudah ada.** Pola ini dipertahankan dan diuji pada tile, tab, sheet, dan sidebar tertutup.
58. **Reduced motion sudah ada.** Animasi baru tidak boleh melewati aturan tersebut.
59. **Tile utility mempunyai label aksesibel.** KPI dan alert baru harus mengikuti pola yang sama.
60. **Progress bar mempunyai aria.** Persen teks tetap perlu ditampilkan untuk pengguna visual.
61. **Dialog perlu pengelolaan fokus yang lengkap.** Fokus awal, Escape, dan pengembalian fokus harus diuji.
62. **Sidebar tertutup belum ada.** Saat ditambahkan, label visual yang hilang tidak boleh menghilangkan nama aksesibel.

---

## 8. Disimpan untuk PM/CM/WO nanti

Bagian ini adalah penegasan owner: pola PM, CM, dan WO **disiapkan dan disimpan** sampai owner menyatakan siap. Bagian ini bukan izin untuk menampilkan komponen tersebut sekarang.

### 8.1 Aturan penyimpanan

- Komponen PM/CM/WO tidak ditampilkan di Beranda, bottom nav, sidebar, pencarian, notifikasi, atau sheet Lainnya pada UI live.
- Tidak ada KPI `Active Maintenance`, `Overdue PM`, `WO Completion`, `Maintenance Workload`, `My Tasks`, `Upcoming PM`, atau alert vibrasi dan suhu palsu.
- Tidak ada data contoh yang menyerupai data plant nyata.
- CSS dan struktur komponen boleh disiapkan sebagai pola terdokumentasi, tetapi tidak boleh menghasilkan menu mati atau kartu kosong di UI live.
- Pengaktifan nanti dilakukan dengan satu keputusan owner dan satu sumber data nyata, tanpa mengubah token, kartu, pill, alert, dan navigasi yang sudah dipakai modul lain.
- Nama class memakai awalan `maint-` agar tidak bertabrakan dengan komponen live.
- State komponen mengikuti pola yang sama: memuat, kosong, galat, normal, peringatan, kritis, selesai.

### 8.2 Arsitektur pengaktifan

Siapkan pemisahan berikut tanpa menampilkannya:

```text
Feature flag konseptual: maintenanceEnabled = false
Sumber data nanti: PM, CM, WO, tugas pengguna, jadwal berikutnya, alert peralatan
Komponen:
  maint-kpi-row
  maint-workload-card
  maint-alert-list
  maint-task-list
  maint-upcoming-card
  maint-status-pill
```

Aturan aktivasi:

1. Owner menyatakan PM/CM/WO siap.
2. Backend menyediakan data nyata dan hak akses per peran.
3. `maintenanceEnabled` diaktifkan.
4. KPI maintenance menggantikan atau menambah KPI Beranda berdasarkan keputusan owner saat itu, bukan otomatis menggeser KPI utility dan POC.
5. Bottom nav atau sidebar hanya berubah setelah arsitektur informasi disetujui owner.
6. Alert peralatan hanya muncul dari sensor atau catatan nyata, bukan contoh vibrasi dan suhu dari referensi.

### 8.3 KPI tile maintenance yang disimpan

Struktur siap pakai:

```html
<button class="kpi-tile maint-kpi-tile" type="button">
  <span class="kpi-icon maint-kpi-icon" aria-hidden="true">SVG</span>
  <span class="kpi-label">Maintenance aktif</span>
  <span class="kpi-value num">—</span>
  <span class="kpi-meta">Data belum diaktifkan</span>
  <span class="kpi-chevron" aria-hidden="true">SVG</span>
</button>
```

Varian nanti:

| Tile | Ikon | Warna bidang | Meta |
|---|---|---|---|
| Maintenance aktif | Kunci dan roda gigi | Biru lembut | Perubahan dibanding kemarin |
| PM lewat jadwal | Segitiga peringatan | Kuning lembut, merah hanya bila kritis | Jumlah yang paling lama lewat |
| Stok sparepart rendah | Kotak | Biru lembut | Jumlah di bawah stok minimum |
| WO selesai | Centang | Hijau lembut | Persentase periode berjalan |

State:

- Memuat: skeleton angka dan meta.
- Kosong: `0` hanya bila sumber data aktif dan memang tidak ada item.
- Belum aktif: komponen tidak dirender sama sekali di UI live.
- Galat: tile tidak menampilkan angka lama seolah baru; tampilkan `—` dan meta `Data gagal dimuat`.

### 8.4 Maintenance Workload yang disimpan

Struktur siap pakai:

```html
<section class="card maint-workload-card" aria-label="Beban maintenance">
  <div class="cardhead">
    <div>
      <h2>Beban maintenance</h2>
      <p class="sub">PM, CM, dan WO yang sedang berjalan</p>
    </div>
    <button class="link" type="button">Lihat semua</button>
  </div>
  <div class="status-tiles">
    <div class="status-tile maint-tile-active">...</div>
    <div class="status-tile maint-tile-pending">...</div>
    <div class="status-tile maint-tile-overdue">...</div>
    <div class="status-tile maint-tile-open">...</div>
  </div>
  <div class="next-panel maint-upcoming">...</div>
</section>
```

Mini tile nanti:

- Aktif
- Menunggu
- Lewat jadwal
- WO terbuka

Panel berikutnya:

- Judul `PM berikutnya`
- Tanggal, aset, lokasi
- Pill `Sesuai jadwal`, `Segera jatuh tempo`, atau `Lewat jadwal`
- Progress persiapan hanya bila langkah persiapannya nyata

### 8.5 Operational Alerts maintenance yang disimpan

Struktur baris:

```html
<button class="alert-row maint-alert-row" type="button">
  <span class="alert-icon" aria-hidden="true">SVG</span>
  <span class="alert-main">
    <b>Judul alert dari data nyata</b>
    <span>Aset dan lokasi</span>
  </span>
  <span class="alert-side">
    <time>Waktu kejadian</time>
    <span class="pill bad">Kritis</span>
  </span>
  <span class="alert-chevron" aria-hidden="true">SVG</span>
</button>
```

Aturan:

- Judul alert berasal dari kejadian nyata.
- Waktu kejadian wajib ada untuk alert peralatan.
- Pill `Kritis` merah lembut, `Peringatan` kuning lembut, `Informasi` biru lembut.
- Menekan alert membuka detail aset atau WO terkait.
- Alert yang sudah ditangani tidak tetap tampil sebagai alert aktif.

### 8.6 Daftar tugas atau My Tasks yang disimpan

Struktur siap pakai:

```html
<section class="card maint-task-card" aria-label="Tugas saya">
  <div class="cardhead">
    <div>
      <h2>Tugas saya</h2>
      <p class="sub">Tugas yang ditugaskan kepada Anda</p>
    </div>
    <span class="badge">0</span>
  </div>
  <ul class="task-list maint-task-list">
    <li class="task-row">
      <span class="task-state" aria-hidden="true">SVG</span>
      <span class="task-main">
        <b>Judul tugas</b>
        <span>Aset, lokasi, dan tenggat</span>
      </span>
      <span class="pill wait">Menunggu</span>
    </li>
  </ul>
</section>
```

State tugas:

- Belum mulai
- Berjalan
- Menunggu persetujuan
- Lewat tenggat
- Selesai

Badge My Tasks hanya muncul setelah modul aktif dan jumlah tugas nyata lebih dari nol.

### 8.7 Upcoming PM yang disimpan

Komponen panel:

```html
<div class="next-panel maint-upcoming-card">
  <div class="next-panel-head">
    <span class="next-panel-icon" aria-hidden="true">SVG kalender</span>
    <div>
      <b>PM berikutnya</b>
      <span>Tanggal dan aset</span>
    </div>
    <span class="pill ok">Sesuai jadwal</span>
  </div>
  <span class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100">
    <i class="bar normal"></i>
  </span>
</div>
```

Progress hanya dipakai untuk persiapan yang dapat dihitung, misalnya checklist persiapan selesai. Bila tidak ada data persiapan, progress diganti keterangan tenggat.

### 8.8 Token khusus maintenance nanti

Token ini boleh ditambahkan bersama token utama karena tidak menampilkan apa pun:

```css
:root{
  --maint-active-soft:#E3E9FA;
  --maint-pending-soft:#FBF3DC;
  --maint-overdue-soft:#FBECEA;
  --maint-open-soft:#EDE9FE;
  --maint-done-soft:#E4F2E9;
}
```

Warna ungu lembut hanya bidang mini tile WO terbuka bila owner menyetujuinya saat aktivasi. Warna utama tetap biru dan emas; ungu tidak menjadi identitas ESS.

---

## 9. Urutan implementasi untuk integrator

1. **Token dan fondasi**
   - Terapkan token Bagian 3.
   - Hapus kicker dan inline style yang dapat diganti class.
   - Samakan tombol, form, pill, kartu, tile, daftar, dialog, dan sheet.

2. **Header dan navigasi**
   - Header mobile dengan menu, pencarian, lonceng, avatar.
   - Bottom nav Beranda, Utility, Isi cepat, Sparepart, Lainnya.
   - Sidebar desktop berkelompok dan dapat diciutkan.
   - Pastikan Kalibrasi dan modul Administrator dapat dicapai dari mobile.

3. **Beranda**
   - Sapaan personal dan status isian.
   - KPI empat tile nyata.
   - Budget dengan keadaan belum ditetapkan.
   - Utility empat kotak dan tab periode.
   - Status isian, Perlu perhatian, antrean, kalibrasi, pengelolaan.

4. **Modul**
   - Utility terpadu, POC, Sparepart, Laporan, Kalibrasi.
   - Pengguna, Import ORS, Pengaturan, Audit.
   - Keadaan memuat, kosong, galat, dan sukses pada tiap modul.

5. **PM/CM/WO disimpan**
   - Dokumentasikan komponen Bagian 8.
   - Jangan render komponen tersebut di UI live.
   - Jangan menambahkan menu atau badge maintenance.

6. **Pemeriksaan**
   - Screenshot mobile 390px untuk Beranda, Utility, POC, Sparepart, Laporan, Kalibrasi, dan satu modul Administrator.
   - Screenshot desktop minimal 1280px untuk Beranda dan satu modul form.
   - Screenshot sidebar terbuka dan tertutup.
   - Screenshot sheet Isi cepat, Lainnya, pencarian, notifikasi, dan profil.
   - Uji fungsi nyata: masuk, isi meter dengan pratinjau, isi POC, kirim Good Issue, setujui atau tolak, ekspor laporan, buka kalibrasi, import berkas contoh yang sah, ubah baseline, cari audit.
   - Uji keyboard, focus visible, Escape pada sheet dan dialog, reduced motion, dan teks diperbesar.
   - Periksa tidak ada gulir horizontal pada 390px.
   - Periksa semua badge dan KPI terhadap data sumber.

## 10. Kriteria selesai

Transformasi dianggap selesai hanya bila:

- Beranda pada 390px terlihat seperti keturunan referensi: header lengkap, sapaan, KPI empat tile, ring atau keadaan budget jujur, utility empat kotak dengan tab, status isian, alert, dan bottom nav tombol tengah.
- Warna utama biru `#0A2A8F`, aksen emas `#E9B44C`, dan tidak ada teal sebagai identitas.
- Merah hanya muncul pada tren buruk, lewat batas, kritis, dan tindakan merusak.
- Tidak ada KPI PM, workload maintenance, My Tasks, Upcoming PM, atau alert peralatan palsu di UI live.
- Komponen PM/CM/WO terdokumentasi pada Bagian 8 dan siap diaktifkan tanpa rombak token atau pola kartu.
- Semua modul nyata dapat dicapai dari mobile dan desktop sesuai hak akses.
- Pencarian, lonceng, profil, Isi cepat, dan Lainnya benar-benar bekerja atau tidak ditampilkan.
- Budget ring tidak menampilkan persen sebelum budget nyata ditetapkan.
- Utility Beranda tetap LWBP, WBP, Air PDAM, Gas LPG; Solar tetap tersedia di Utility terpadu.
- Bukti screenshot dan uji fungsi tersedia untuk dinilai, bukan hanya klaim selesai.
