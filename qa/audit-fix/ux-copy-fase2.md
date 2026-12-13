# ESS — UX + Copy Fase 2: Data/Laporan Jujur (H5, M2, M6, M7)

Peran: Copy + UX Architect ESS Fase 2. Tanggal: 13 Desember 2026 (WITA).
Lingkup: spesifikasi teks siap tempel untuk integrator. Dokumen ini **tidak mengubah
`main.go`**. Acuan: ESS v1.5.0 (`changelog.txt` baris 2), kamus Fase 1
(`qa/audit-fix/ux-copy-fase1.md` §B, tetap mengikat), dan string tampil saat ini di
`main.go` (nomor baris = lokasi string lama, bukan janji baris tetap).

**Peringatan definisi (wajib dibaca integrator & Hana):** `matriks-temuan.md` menandai
H5, M2, M6, M7 sebagai **BLOCKED-DEFINISI** — definisi tertulisnya tidak ada di repo.
Dokumen ini memakai tema yang diberikan koordinator untuk Fase 2 (stok awal, harga satuan
belum ditetapkan, persetujuan pengeluaran stok kosong, pratinjau impor, baris
ditolak/duplikat, anggaran bulanan, tarif, basis perbandingan) dan mengelompokkannya ke
ID sebagai **usulan pemetaan** (§3). Teksnya lengkap dan siap diterapkan, tetapi tidak ada
ID yang boleh dinyatakan tertutup sebelum koordinator mengesahkan pemetaan ini dan Hana
menulis uji penutupnya. Mengarang definisi = laporan fantasi.

Aturan tetap: CM/PM/WO **HOLD** (tidak ada copy, menu, atau placeholder untuknya di Fase 2);
data tidak diarang (angka yang belum ditetapkan tidak pernah tampil sebagai Rp0/0%);
semua tanggal-jam tampil WITA; satu istilah satu benda; tombol diawali kata kerja;
error menyebut cara memperbaikinya.

## Format laporan owner — 7 poin

### 1. Tujuan
Empat kejujuran data yang terlihat operator: (a) stok dan persetujuan tidak bisa
menghasilkan stok negatif atau pengeluaran dari stok kosong tanpa jalan keluar yang jelas;
(b) harga/tarif/anggaran yang belum ditetapkan tampil sebagai "belum ditetapkan", bukan
nol yang terlihat seperti fakta; (c) impor memperlihatkan pratinjau dan nasib tiap baris
(siap/duplikat/ditolak) **sebelum** data masuk; (d) setiap angka perbandingan menyebut
basisnya (periode pembanding persis), sehingga bulan berjalan yang belum selesai tidak
dibandingkan diam-diam dengan bulan lalu yang utuh.

### 2. Temuan / akar masalah (dari `main.go` v1.5.0)
- **Harga nol menyamar sebagai harga.** Material impor tanpa harga disimpan `LastPrice: 0`
  (±4561–4578) lalu tampil `Rp0` di daftar stok (±2805), combo pemakaian (±3720), dan ikut
  mengecilkan nilai stok (±3803, tile "harga terakhir" ±3811) tanpa penanda. Operator
  membaca "gratis", manajemen membaca nilai stok yang kurang tanpa tahu sebabnya.
- **Persetujuan stok kurang hanya berkata "stok tidak cukup"** (server ±6918/6925, redaksi
  persis `"stok tidak cukup"`), tanpa angka stok, jumlah diminta, dan langkah berikut.
  Di UI tombol Setujui tetap tampil normal (±2427) walau stok sudah habis karena
  penyesuaian/opname setelah permintaan dibuat — Admin Sparepart baru tahu setelah ketuk.
- **Pratinjau impor belum pratinjau.** CSV hanya menampilkan 5 baris pertama mentah
  (±3474–3477); XLSX hanya "Rincian per baris tampil setelah import." (±3462). Nasib baris
  (duplikat dilewati/ditolak) baru diketahui **sesudah** impor jalan. Konfirmasi impor
  (±3484) tidak menyebut jumlah baris yang akan masuk.
- **Anggaran jujur setengah.** Catatan "Anggaran bulanan belum diatur." (±2606) sudah benar,
  tetapi ring persen di sebelahnya berbasis "dari permintaan bulan ini disetujui" (±2602) —
  dua basis berbeda dalam satu kartu tanpa label basis yang eksplisit di angka persennya.
- **Basis perbandingan tidak disebut.** Tren utility membandingkan bulan berjalan
  (1 s.d. hari ini) dengan bulan lalu **utuh** (`periodDates` ±2440: `prevTo` = akhir bulan
  lalu), labelnya hanya "bulan lalu". Tile ringkasan sama (±2656–2663). Bulan yang baru
  berjalan 13 hari akan hampir selalu terlihat "turun" — itu artefak kalender, bukan kinerja.
  Pembanding nol/kosong tampil "—" tanpa alasan (±2452).
- **Tarif tidak pernah terlihat.** Biaya utility tampil tanpa tarif per satuan yang
  dipakai, kecuali pratinjau gas (±2834). Bila tarif berubah/salah, tidak ada permukaan
  untuk memeriksanya; tarif nol akan menghasilkan biaya Rp0 yang terlihat sah.
- **Istilah Inggris masih bocor di permukaan Fase 2:** "Good Issue tercatat" (±1887),
  "Riwayat Good Issue" (±1942), "Good Issue menunggu" (±2769, ±3816), "Belum ada permintaan
  Good Issue." (±2798), audit "Permintaan Good Issue dibuat" (±3398), ekspor "Good Issue
  disetujui" (±4898, ±4973), "Import data/Import berkas/Import daftar NIK" (±1924–1962),
  "Stok kosong" campur "Stok habis" (±3810, ±3825, ±3856), nama meter "LPG Usage" (±216),
  contoh template kalibrasi "This Month" (±3443). Kamus Fase 1 sudah melarangnya; Fase 2
  menutupnya di permukaan yang disentuh fase ini, termasuk aria-label, ekspor, dan audit.

### 3. Keputusan
1. **Usulan pemetaan tema → ID** (menunggu pengesahan koordinator, lihat peringatan di atas):
   **H5** = mekanisme stok: stok awal + persetujuan pengeluaran saat stok kosong/kurang.
   **M2** = harga satuan belum ditetapkan. **M6** = pratinjau impor + baris ditolak/duplikat.
   **M7** = laporan jujur: anggaran bulanan, tarif, basis perbandingan.
2. **Belum ditetapkan ≠ nol.** Harga satuan, tarif, dan anggaran yang belum ditetapkan
   tampil "—" + label "belum ditetapkan/belum diatur". Nilai yang bergantung padanya
   (nilai pemakaian, nilai stok, biaya utility, sisa anggaran) tidak dihitung untuk bagian
   itu dan totalnya diberi catatan cakupan. Rp0 hanya untuk nilai yang memang nol dari
   data (mis. pemakaian 0 kg × tarif yang ada).
3. **Tidak ada dead-end.** Setiap keadaan terblokir (stok kurang, baris ditolak, tanpa izin,
   gagal muat) menawarkan satu tindakan berikut yang bisa dilakukan peran itu, atau menyebut
   peran yang bisa. Tombol abu-abu tanpa penjelasan dilarang (aturan Fase 1 §C diteruskan).
4. **Impor dua langkah.** Pilih berkas → pratinjau (hitungan siap/duplikat/ditolak +
   rincian baris) → tombol impor menyebut jumlah baris siap. Tidak ada impor tanpa
   pratinjau; mengganti jenis data/berkas membatalkan pratinjau lama.
5. **Basis perbandingan = tanggal yang sama.** Bulan berjalan dibandingkan dengan rentang
   tanggal yang sama bulan lalu (1–13 Des vs 1–13 Nov), dan labelnya menulis rentang itu.
   Hari ini vs kemarin, 7 hari vs 7 hari sebelumnya — pola yang sama. Bila backend belum
   bisa menyediakan basis tanggal-sama, label wajib jujur: "dibanding bulan lalu (utuh);
   bulan ini belum selesai" — dilarang label polos "dari bulan lalu" untuk basis yang timpang.
6. Kamus Fase 1 tetap berlaku penuh; §A di bawah hanya menambah/menegaskan istilah Fase 2.

### 4. Spesifikasi

#### A. Kamus istilah Fase 2 (mengikat, melengkapi Fase 1 §B)

Prinsip Fase 1 diteruskan: istilah kerja plant dipertahankan (Utility, Monitoring, POC,
Gudang 4000, opname), sentence case untuk judul kartu/tombol, tombol kata kerja.

| Istilah mengikat | Arti persis | Dilarang / diganti |
|---|---|---|
| **Stok awal** | Jumlah stok material saat pertama kali dicatat (impor material atau penetapan awal), sebelum ada barang masuk/pemakaian. Sesudah tercatat, yang tampil adalah "Stok tercatat" — "stok awal" hanya hidup di kolom impor, pratinjau, dan riwayat penetapan. | "Initial stock", "saldo awal" (itu istilah akuntansi), memakai "stok awal" untuk stok saat ini |
| **Angka awal meter** | Titik awal pembacaan meter (sudah ada, Pengaturan). Benda berbeda dari stok awal; tidak pernah disingkat jadi "angka awal" saja di permukaan yang juga memuat stok. | "Baseline" tampil ke operator |
| **Stok tercatat** | Jumlah stok di sistem saat ini, Gudang 4000. | "Stok sistem", "on hand" |
| **Stok tersedia** | Stok tercatat dikurangi jumlah permintaan Menunggu persetujuan (reservasi). Satu-satunya angka untuk memutuskan bisa/tidak meminta. | Menyebut stok tercatat sebagai "tersedia" |
| **Sudah dipesan** | Bagian stok tersedia yang terikat permintaan Menunggu persetujuan. | "Reservasi" tampil ke operator (boleh di kode/audit teknis) |
| **Stok habis** | Stok tersedia ≤ 0. **Stok menipis** = tersedia 1–5. (Fase 1; menutup "Stok kosong" ±3810/±3825/±3856.) | "Stok kosong", "empty stock" |
| **Harga satuan** | Harga per 1 satuan material, Rp/{satuan}. Sumbernya barang masuk terakhir atau penetapan Admin Sparepart/Administrator. | "Harga terakhir" sebagai label (sumber boleh disebut di meta: "dari barang masuk {tanggal}"), "unit price", "last price" |
| **Harga satuan belum ditetapkan** | Keadaan harga satuan yang belum pernah diisi. Tampil "—" + pill/label ini. Bukan Rp0. | "Harga Rp0", "harga kosong", membiarkan sel kosong tanpa label |
| **Nilai pemakaian** | Jumlah × harga satuan saat permintaan dibuat. Bila harga belum ditetapkan: "—" + "belum dihitung". | "Amount", "total harga" untuk benda yang sama |
| **Nilai stok** | Σ stok tercatat × harga satuan, hanya material yang harganya ada; cakupannya disebut bila ada yang belum berharga. | Menampilkan total seolah mencakup semua material |
| **Permintaan pemakaian** | Benda yang diminta operator dan diputuskan Admin Sparepart. (Fase 1: mengganti Good Issue di semua permukaan Fase 2, termasuk ekspor/audit/template.) | "Good Issue" tampil; hanya alias impor/pencarian |
| **Persetujuan pengeluaran** | Keputusan Setujui yang mengurangi stok tercatat. Frasa lengkap dipakai di konfirmasi/error; tombol ringkas tetap **Setujui**/**Tolak**. | "Approve issue", "posting" |
| **Barang masuk** | Penambahan stok oleh Admin Sparepart (sudah ada). Jalan keluar resmi saat stok kurang. | "Stock in", "penerimaan" untuk benda yang sama |
| **Penyesuaian stok** | Menyamakan stok tercatat dengan hasil opname, wajib alasan (sudah ada). | "Adjustment", "koreksi stok" bergantian |
| **Impor data** | Memasukkan data dari berkas CSV/XLSX. Tombol: **Pilih berkas**, **Lihat pratinjau**, **Impor {N} baris**. | "Import data/berkas" (±1936, ±1962), "upload" |
| **Pratinjau impor** | Langkah sebelum impor: hitungan + rincian nasib tiap baris. Belum ada data yang masuk pada langkah ini, dan teksnya mengatakan itu. | "Preview" tampil |
| **Baris siap** | Baris pratinjau yang akan masuk bila impor dijalankan. | "Baris valid/OK" |
| **Baris duplikat** | Baris yang datanya sudah tercatat (kunci sama); dilewati, data lama tidak ditimpa. Selalu "dilewati", bukan "gagal". | "Baris dobel", menggabungkan duplikat ke hitungan ditolak |
| **Baris ditolak** | Baris yang tidak bisa masuk karena isinya salah/kurang; alasannya disebut per baris + cara memperbaikinya. | "Baris error/gagal" tanpa alasan |
| **Anggaran bulanan** | Batas pengeluaran sparepart per bulan yang ditetapkan owner/Administrator. Belum ada = **Anggaran bulanan belum diatur**, tanpa sisa/persen anggaran. | "Budget", persen anggaran dari basis lain |
| **Tarif** | Harga per satuan utility: Rp/kWh, Rp/m³, Rp/kg, Rp/Liter. Selalu tampil dengan satuannya. | "Rate", tarif tanpa satuan, "harga listrik" untuk semua meter |
| **Basis perbandingan** | Rentang pembanding persis di belakang setiap persen tren, ditulis di label/aria: "dibanding 1–13 November 2026". | "dari bulan lalu" polos untuk bulan berjalan, "vs LY", persen tanpa pembanding |
| **Periode** | Nama bulan Indonesia + tahun ("Desember 2026"); relatif adalah pill terpisah (Bulan ini/Terlambat). (Fase 1, menutup "This Month" termasuk contoh template ±3443.) | "This Month", "2026-12" mentah |
| **Pemakaian Gas LPG** | Label meter gas; ringkas "Gas LPG", satuan kg. Nama data lama tidak tampil. (Fase 1, menutup "LPG Usage" ±216.) | "LPG Usage" |
| **Ringkasan manajemen** | Judul + aria-label kartu ringkasan Laporan. (Fase 1.) | "Ringkasan Management" |
| **WITA** | Semua tanggal-jam: "13 Des 2026, 12.11 WITA". Tanggal saja tanpa jam tidak perlu label zona. | Jam perangkat tanpa label, "WIB" |

Format angka: Rupiah penuh satu gaya "Rp1.234.567" (keputusan owner, Fase 1 diteruskan);
desimal koma ("1,5 kg"); persen 1 desimal koma ("naik 4,2%"); rentang tanggal "1–13 Des 2026".

#### B. H5 — Stok awal & persetujuan pengeluaran saat stok kosong/kurang

**B1. Stok awal (impor material & penetapan pertama)**
- Kolom template material: label tampil di tabel Isi template menjadi
  "Kode, nama, satuan, **stok awal**, harga satuan." (mengganti "stok, harga terakhir" ±1950).
  Nama kolom berkas tidak berubah (kompatibilitas template lama), yang berubah label tampil.
- Bantuan di bawah pilihan jenis Material: "Stok awal adalah jumlah di Gudang 4000 saat
  material pertama dicatat. Material yang sudah ada tidak ditimpa; barisnya menjadi duplikat."
- Pratinjau baris material siap: "{kode} · {nama} · stok awal {jumlah} {satuan} · harga
  satuan {Rp…/satuan | belum ditetapkan}".
- Stok awal negatif di berkas → baris ditolak, alasan persis: "Stok awal tidak boleh
  negatif. Periksa hasil hitung fisik, lalu perbaiki berkasnya."
- Stok awal kosong di berkas → baris ditolak: "Stok awal belum diisi. Isi 0 bila material
  memang belum ada stoknya." (0 yang disengaja sah dan tampil "stok awal 0 {satuan} —
  stok habis"; kosong tidak ditebak jadi 0.)
- Sesudah impor, toast/hasil: "{N} material tercatat dengan stok awalnya. {M} baris
  duplikat dilewati, {K} baris ditolak." (bagian nol tidak ditulis).
- Di daftar stok, material yang belum pernah bergerak tidak diberi label khusus "stok awal";
  meta baris: "{kode} · Gudang 4000" dan pill Stok habis/Menipis seperti biasa. Riwayat
  penetapan (bila ditampilkan di Catatan perubahan): "Stok awal {nama} ditetapkan
  {jumlah} {satuan} oleh {pengguna}, {tanggal-jam WITA}."

**B2. Meminta pemakaian saat stok habis (operator)**
- Combo material: chip stok memakai tersedia: "Tersedia {N} {satuan}"; bila ≤0 chip merah
  "Stok habis". Material stok habis tetap bisa dipilih agar operator melihat alasannya,
  bukan hilang dari hasil cari (hilang = dikira tidak ada materialnya).
- Sesudah dipilih, info di bawah field (mengganti pola ±2310): "{nama}, kode {kode}.
  Stok tercatat {S} {satuan}, sudah dipesan {R} {satuan}, tersedia {A} {satuan}."
- Bila tersedia ≤0, peringatan menempel di form, tombol kirim diganti jalan keluar:
  judul "Stok {nama} habis." isi "Permintaan belum bisa dikirim. Barang masuk dicatat oleh
  Admin Sparepart; sesudah stok tersedia, kirim permintaan dari sini." tombol sekunder
  **Lihat stok material lain** (ke `#sparepart`) dan **Kembali ke Beranda**.
  Dilarang: tombol **Kirim permintaan** abu-abu tanpa penjelasan.
- Jumlah melebihi tersedia (error di field Jumlah, pola lama dipertahankan + cara perbaiki):
  "Jumlah melebihi stok tersedia {A} {satuan} (stok tercatat {S}, sudah dipesan {R}).
  Kurangi jumlahnya, atau tunggu barang masuk dari Admin Sparepart."
- Jumlah ≤0: "Jumlah harus lebih dari 0 {satuan}." Satuan Pcs desimal:
  "Jumlah untuk satuan Pcs harus bilangan bulat. Contoh: 2 Pcs."

**B3. Menyetujui saat stok kosong/kurang (Admin Sparepart)**
Keadaan ini nyata: permintaan dibuat saat stok cukup, lalu stok berkurang (penyesuaian
opname/persetujuan lain) sebelum diputuskan.
- Baris Riwayat Pemakaian filter Menunggu, bila stok tercatat < jumlah diminta, menampilkan
  peringatan di dalam baris **sebelum** ketuk: pill merah "Stok kurang" + meta
  "Diminta {Q} {satuan}, stok tercatat {S} {satuan}. Persetujuan pengeluaran belum bisa
  dilakukan." Tombol **Setujui** diganti **Catat barang masuk** (ke `#sparepart-input`,
  material terpilih); **Tolak** tetap ada. Tidak ada tombol mati.
- Bila stok berubah di antara render dan ketuk (balapan), server menolak dan klien
  menampilkan pesan server apa adanya (satu redaksi klien=server):
  > "Permintaan {nama} belum bisa disetujui: diminta {Q} {satuan}, stok tercatat {S}
  > {satuan}. Catat barang masuk dulu, lalu setujui lagi. Permintaan tetap Menunggu
  > persetujuan."
  (Mengganti `"stok tidak cukup"` ±6918/±6925.) Baris tetap Menunggu, tidak hilang.
- Konfirmasi setujui normal (stok cukup): judul "Setujui permintaan {nama}?" isi
  "{Q} {satuan} untuk {alasan} ({referensi}). Stok tercatat berkurang dari {S} menjadi
  {S−Q} {satuan}. Nilai pemakaian {Rp… | belum dihitung, harga satuan belum ditetapkan}."
  tombol **Setujui permintaan** / **Batal**. (Mengganti konfirmasi generik ±2811.)
- Konfirmasi tolak: judul "Tolak permintaan {nama}?" isi "Permintaan {Q} {satuan} dari
  {peminta} ditolak dan stok tidak berubah. Peminta melihat status Ditolak di Riwayat
  Pemakaian." tombol **Tolak permintaan** / **Batal**. Alasan tolak: bila backend belum
  mendukung, jangan tampilkan field alasan yang tidak tersimpan.
- Sukses setujui (toast): "Permintaan {nama} disetujui. Sisa stok tercatat {S−Q} {satuan}."
  Sukses tolak: "Permintaan {nama} ditolak. Stok tidak berubah."
- Sudah diproses orang lain (409): "Permintaan ini sudah diproses. Muat ulang daftar untuk
  melihat status terakhir." + tombol **Muat ulang**. (Mengganti "permintaan ini sudah
  diproses" polos.)
- Permintaan sendiri: meta "Permintaan sendiri. Persetujuan oleh Admin Sparepart lain."
  + tombol **Batalkan permintaan**; konfirmasi batal: judul "Batalkan permintaan {nama}?"
  isi "Permintaan {Q} {satuan} dibatalkan dan jumlah yang sudah dipesan dilepas kembali ke
  stok tersedia." tombol **Batalkan permintaan** / **Kembali**.
  (Bila mekanisme batal belum ada di backend, tombol tidak ditampilkan — jangan tampilkan
  tombol yang tidak bekerja; meta saja + "Hubungi Admin Sparepart untuk membatalkannya.")

#### C. M2 — Harga satuan belum ditetapkan

- **Daftar stok** (`#sparepart`, Monitoring): baris material tanpa harga menampilkan
  "—" di posisi harga + pill netral "Harga belum ditetapkan". Aria baris:
  "{nama}, kode {kode}, stok tercatat {S} {satuan}, harga satuan belum ditetapkan."
  Dilarang "Rp0" untuk keadaan ini di permukaan mana pun (termasuk ekspor: sel "—" +
  kolom keterangan "Harga satuan belum ditetapkan").
- **Tile Nilai stok**: nilai hanya dari material berharga. Bila ada yang belum berharga,
  sublabel: "dari {X} dari {Y} material; {Z} belum ada harga satuan" (mengganti sublabel
  "harga terakhir" ±3811/±3857). Bila semua belum berharga: nilai "—", sublabel
  "Harga satuan belum ditetapkan untuk semua material."
- **Form pemakaian**: info material "… harga satuan belum ditetapkan, nilai pemakaian
  belum dihitung." Kotak Nilai pemakaian: "—" + keterangan kecil "Harga satuan belum
  ditetapkan". Permintaan tetap boleh dikirim (stok yang memutuskan, bukan harga);
  toast kirim: "Permintaan {nama} sebanyak {Q} {satuan} terkirim. Nilai belum dihitung
  karena harga satuan belum ditetapkan. Menunggu persetujuan Admin Sparepart."
- **Barang masuk** (Admin Sparepart): label "Harga satuan, Rp" dipertahankan; bantuan baru
  di bawah field: "Kosongkan bila harga tidak berubah. Harga ini menjadi harga satuan
  material." Bila material belum berharga dan field dikosongkan, peringatan sebelum simpan:
  "Harga satuan {nama} belum ditetapkan. Isi harga satuan sekarang, atau simpan tanpa
  harga dan nilai stok material ini tetap belum dihitung." tombol **Isi harga satuan**
  (fokus ke field) / **Simpan tanpa harga**. Harga 0 yang diketik ditolak di field:
  "Harga satuan harus lebih dari Rp0. Bila harga belum diketahui, kosongkan field ini."
  (0 tidak boleh menjadi jalan pintas "belum ditetapkan".)
- **Pratinjau barang masuk** (±3645): tanpa harga → "Stok menjadi {S+Q} {satuan}. Nilai
  masuk belum dihitung, harga satuan belum ditetapkan." Dengan harga → "Stok menjadi
  {S+Q} {satuan}, nilai masuk {Rp…} (harga satuan {Rp…}/{satuan})."
- **Riwayat Pemakaian & Laporan Sparepart**: nilai permintaan tanpa harga tampil "—" +
  meta "Harga satuan belum ditetapkan saat permintaan dibuat." Total Disetujui bulan ini
  diberi catatan cakupan bila ada yang tak ternilai: "Belum termasuk {N} pemakaian tanpa
  harga satuan." Catatan ini juga wajib di kartu Biaya Sparepart Beranda dan ekspor.
- **Menetapkan harga** (jalan keluar): dari baris stok, Admin Sparepart/Administrator
  melihat tautan **Tetapkan harga satuan** → form barang masuk material itu terpilih,
  atau dialog: judul "Tetapkan harga satuan {nama}" label "Harga satuan, Rp/{satuan}"
  bantuan "Harga berlaku untuk nilai stok dan permintaan berikutnya. Permintaan lama tidak
  dihitung ulang." tombol **Simpan harga satuan** / **Batal**. Sukses: "Harga satuan
  {nama} tersimpan: {Rp…}/{satuan}." Peran lain melihat pill saja, tanpa tautan mati.
  (Bila endpoint penetapan harga di luar barang masuk belum ada, tautan menuju barang
  masuk; jangan buat dialog yang tidak tersimpan.)

#### D. M6 — Pratinjau impor, baris ditolak/duplikat

**D1. Alur & label (Administrator, `#import`; pola sama untuk Impor daftar NIK)**
1. Judul "Impor data", subjudul "Unduh template, isi, lalu unggah. Baris duplikat
   dilewati dan tidak menimpa data lama." (mengganti "Import data…" ±1936.)
2. Label "Jenis data"; opsi: "Utility, angka meter", "POC, hasil produksi",
   "Material sparepart", "Pemakaian Gas LPG dan Solar", "Riwayat pemakaian sparepart"
   (mengganti "Riwayat Good Issue" ±1942), "Daftar alat kalibrasi", "Jadwal kalibrasi".
3. Tabel Isi template: baris "Pemakaian sparepart" (mengganti "Good Issue" ±1951):
   "Tanggal, kode, nama, jumlah, satuan, harga satuan, nilai." Baris Material memakai
   "stok awal, harga satuan" (§B1). Bantuan: "Nama kolom di berkas harus sama dengan
   template. Ganti baris contoh dengan data sebenarnya."
4. Tombol **Unduh template CSV**. Label berkas "Berkas data", bantuan "CSV atau Excel,
   maksimal 10 MB. Judul kolom harus sama dengan template jenis data yang dipilih."
5. Sesudah berkas dipilih: tombol utama **Lihat pratinjau impor**. Belum ada data masuk.
6. Pratinjau (§D2) → tombol utama **Impor {N} baris siap**; tombol sekunder
   **Pilih berkas lain** (mengosongkan pratinjau). Mengganti Jenis data sesudah pratinjau
   membatalkan pratinjau + pesan "Jenis data berubah. Lihat pratinjau lagi sebelum impor."
7. Konfirmasi impor: judul "Impor {N} baris {jenis data}?" isi "Dari berkas {nama berkas}.
   {D} baris duplikat dilewati, {K} baris ditolak dan tidak masuk. Data lama tidak
   ditimpa." tombol **Impor sekarang** / **Batal**. (Mengganti konfirmasi ±3484 yang tidak
   menyebut jumlah.)
8. Hasil (§D3) + tombol **Impor berkas lain** dan **Lihat data** (ke halaman jenis data itu).

**D2. Pratinjau impor — teks persis**
- Judul: "Pratinjau impor {jenis data}" subjudul: "{nama berkas} · {total} baris data ·
  belum ada data yang masuk."
- Ringkasan tiga angka (chip/tile): "**{N} baris siap**", "**{D} baris duplikat**
  dilewati", "**{K} baris ditolak**". Chip adalah filter daftar di bawahnya:
  **Semua** / **Siap** / **Duplikat** / **Ditolak**.
- Baris siap: "Baris {no} · {ringkasan benda}" mis. "Baris 4 · LWBP, 12 Des 2026, angka
  1.234,5 kWh" / "Baris 7 · {kode} {nama}, stok awal {Q} {satuan}".
- Baris duplikat: "Baris {no} · {benda} — duplikat, sudah tercatat. Baris ini dilewati,
  data lama tidak berubah." Alasan kunci disebut: "meter dan tanggal yang sama" /
  "kode material yang sama" / "tanggal POC yang sama" / "NIK yang sama".
- Baris ditolak: "Baris {no} · {benda bila terbaca} — ditolak: {alasan}. {cara perbaiki}"
  Alasan persis per kasus (satu redaksi klien=server, mengganti detail mentah backend):
  - Kolom wajib kosong: "Kolom {nama kolom} kosong. Isi kolom itu, lalu unggah lagi."
  - Angka tidak terbaca: "{Nama kolom} '{isi}' bukan angka yang terbaca. Tulis angka
    seperti 1.234,5 tanpa satuan di dalam sel."
  - Tanggal tidak terbaca: "Tanggal '{isi}' tidak terbaca. Tulis tanggal seperti
    2026-12-13 atau 13/12/2026."
  - Meter/kode tidak dikenal: "{Kode} tidak ada di daftar {meter/material}. Periksa
    kodenya, atau catat materialnya lebih dulu."
  - Nilai negatif: "{Nama kolom} tidak boleh negatif. Periksa angka sumbernya."
  - Stok awal kosong/negatif: redaksi §B1.
  - Harga kosong pada material: **bukan ditolak** — baris siap dengan meta "harga satuan
    belum ditetapkan" (§C). Harga negatif: ditolak, "Harga satuan tidak boleh negatif.
    Kosongkan bila harga belum diketahui."
  - Pemakaian/biaya hasil hitung negatif: "Baris ini menghasilkan pemakaian negatif
    ({nilai}). Periksa angka meter dan angka sebelumnya; data lama tidak berubah."
    (Mengganti "import menghasilkan pemakaian/biaya negatif, ditolak; data lama utuh"
    ±4505/±4633 — kata "impor", bukan "import", dan menyebut nilai + cara perbaiki.)
  - Judul kolom tidak cocok (seluruh berkas): "Judul kolom berkas tidak sama dengan
    template {jenis data}. Kolom yang dicari: {daftar}. Unduh template, salin datanya ke
    sana, lalu unggah lagi." Pratinjau tidak ditampilkan; tombol impor tidak ada.
- Semua baris ditolak/duplikat (N=0): judul "Tidak ada baris yang bisa diimpor."
  isi "{D} baris duplikat dilewati dan {K} baris ditolak. Perbaiki berkasnya berdasarkan
  alasan per baris di bawah, lalu pilih berkas lagi." tombol **Pilih berkas lain**.
  Dilarang tombol **Impor 0 baris**.
- Berkas kosong/hanya judul: "Berkas ini tidak punya baris data. Isi datanya di bawah
  judul kolom template, lalu unggah lagi."
- Berkas >10 MB: "Berkas lebih dari 10 MB. Pecah berkasnya, lalu impor bertahap."
  (pola lama ±3459, kata "impor" dibetulkan). Jenis berkas salah: "Berkas harus CSV atau
  Excel (.xlsx). Simpan ulang berkasnya dalam salah satu format itu, lalu unggah lagi."
- Membaca berkas (loading): "Membaca berkas {nama berkas}…" tombol nonaktif dengan teks
  itu; gagal membaca: "Berkas tidak bisa dibaca. Periksa berkasnya tidak rusak, lalu
  pilih lagi." + **Pilih berkas lain**. Isian jenis data dipertahankan.
- XLSX mendapat pratinjau yang sama persis dengan CSV. Redaksi lama "Rincian per baris
  tampil setelah import." (±3462) dihapus — itu dead-end informasi.

**D3. Hasil impor — teks persis**
- Judul: "Hasil impor {jenis data}" subjudul "{nama berkas} · {tanggal-jam WITA}".
- Ringkasan: "**{N} baris masuk**, {D} baris duplikat dilewati, {K} baris ditolak."
  (bagian nol tidak ditulis, kecuali N=0: "Tidak ada baris yang masuk.")
- Rincian per baris sama formatnya dengan pratinjau, status akhir: "masuk" /
  "dilewati, duplikat" / "ditolak: {alasan}".
- Toast: "Impor {jenis data} selesai: {N} baris masuk. Periksa rincian baris di bawah."
- Impor daftar NIK mengikuti pola yang sama; hasil sukses mempertahankan peringatan
  kata sandi awal sekali-tampil yang sudah ada, dengan kata "Impor" dibetulkan:
  judul "Impor daftar NIK", tombol **Impor daftar NIK**, duplikat = "NIK yang sama,
  akun yang ada tidak berubah".

#### E. M7 — Anggaran bulanan, tarif, basis perbandingan

**E1. Anggaran bulanan (kartu Biaya Sparepart Beranda, Laporan Sparepart/Ringkasan)**
- Belum diatur (keadaan sekarang): catatan persis "Anggaran bulanan belum diatur.
  Persen di ring adalah bagian permintaan {bulan tahun} yang sudah disetujui, bukan
  pemakaian anggaran." Ring tetap berlabel basisnya: caption "dari permintaan bulan ini
  disetujui" dipertahankan, aria ring: "{pct} persen dari nilai permintaan {bulan tahun}
  sudah disetujui. Anggaran bulanan belum diatur."
  Dilarang: sisa anggaran, persen anggaran, bar anggaran, badge "Anggaran belum diatur"
  yang terlihat seperti peringatan kritis (ini keadaan netral, bukan kesalahan operator).
- Sudah diatur (bila owner menetapkannya): label "Anggaran {bulan tahun}", nilai
  "{terpakai} dari {anggaran}", sisa "Sisa {Rp…}", persen "{pct}% anggaran terpakai",
  basis disebut: "Terpakai = pemakaian disetujui {bulan tahun}." Melewati anggaran:
  pill "Melewati anggaran" + "Sudah melewati anggaran sebesar {Rp…}. Persetujuan
  berikutnya tetap bisa dilakukan Admin Sparepart." (anggaran adalah penanda, bukan
  pengunci persetujuan, kecuali owner memutuskan lain — keputusan itu mengubah copy ini).
- Menetapkan anggaran (Administrator, Pengaturan; bila UI-nya belum ada, copy ini menunggu
  mekanismenya, jangan tampilkan form mati): judul "Anggaran bulanan sparepart", label
  "Anggaran per bulan, Rp", bantuan "Berlaku mulai bulan berjalan. Kosongkan untuk
  menghapus anggaran; kartu Biaya Sparepart kembali tanpa sisa dan persen anggaran."
  tombol **Simpan anggaran**. Konfirmasi hapus: judul "Hapus anggaran bulanan?" isi
  "Kartu Biaya Sparepart tidak lagi menampilkan sisa dan persen anggaran. Data pemakaian
  tidak berubah." tombol **Hapus anggaran** / **Batal**.
  Peran lain tidak melihat form; catatan "belum diatur" tidak menyuruh operator mengatur.

**E2. Tarif (Monitoring, Riwayat Utility, Laporan Utility, pratinjau hitungan)**
- Setiap biaya utility bisa ditelusuri tarifnya: meta per meter "Tarif {Rp…}/{satuan}"
  (Listrik WBP/LWBP Rp/kWh, Air PDAM Rp/m³, Gas LPG Rp/kg, Solar Rp/Liter). Di pratinjau
  hitungan, baris Tarif untuk **semua** meter, bukan hanya gas (menutup ±2834 yang khusus
  gas): "Tarif · {Rp…}/{satuan}", "Pemakaian · {nilai} {satuan}", "Biaya · {Rp…}".
- Tarif belum ditetapkan (0/kosong di data): biaya tampil "—", meta "Tarif belum
  ditetapkan, biaya belum dihitung." Pemakaian tetap tampil apa adanya. Total biaya
  utility diberi catatan cakupan: "Belum termasuk {nama meter}, tarifnya belum ditetapkan."
  Dilarang biaya Rp0 dari tarif yang belum ada.
- Mengubah tarif (Administrator, Pengaturan; sama seperti anggaran — copy menunggu
  mekanisme, form mati dilarang): label "Tarif {nama meter}, Rp/{satuan}", bantuan
  "Tarif baru berlaku untuk pembacaan berikutnya. Biaya pembacaan lama tidak dihitung
  ulang." tombol **Simpan tarif**. Sukses: "Tarif {nama meter} tersimpan: {Rp…}/{satuan},
  berlaku mulai pembacaan berikutnya." Tarif ≤0 ditolak di field: "Tarif harus lebih
  dari Rp0/{satuan}. Bila tarif belum diketahui, hubungi Administrator; jangan isi 0."
- Ekspor laporan utility: kolom "Tarif (Rp/{satuan})" di samping Biaya, agar angka biaya
  bisa diaudit di luar aplikasi. Meter tanpa tarif: sel tarif "—", sel biaya "—",
  keterangan "Tarif belum ditetapkan".

**E3. Basis perbandingan (tren Beranda, tile Ringkasan manajemen, Laporan)**
- Basis mengikat = tanggal yang sama (§3.5). Label persis per tab:
  - Hari: "dibanding kemarin, {tanggal kemarin}".
  - Minggu: "dibanding 7 hari sebelumnya, {rentang tanggal}".
  - Bulan: "dibanding {1–tanggal hari ini} {bulan lalu} {tahun}" mis. "dibanding
    1–13 November 2026". Subjudul kartu menyebut bulan berjalan: "Desember 2026,
    s.d. 13 Des".
  - Tile ringkasan: sublabel "Naik 4,2% dibanding 1–13 November 2026" /
    "Turun 4,2% dibanding 1–13 November 2026" / "Sama dibanding 1–13 November 2026".
    (Mengganti "…dari bulan lalu" ±2656.)
  - Aria tren mengikuti label yang sama persis: "{meter} naik 4,2 persen dibanding
    1 sampai 13 November 2026."
- Pembanding belum ada (periode pembanding kosong): tren tampil "—" + label
  "Belum ada pembanding {periode}". Pembanding nol tetapi ada data: persen tidak
  dihitung (bukan ∞/100%): "Pembanding {periode} nol, persen tidak dihitung."
  Nilai berjalan belum diisi: "Belum diisi" (pola Fase 1), tanpa persen.
- Bila basis tanggal-sama belum tersedia di backend (keputusan §3.5 cadangan): label
  wajib "dibanding {bulan lalu} (bulan utuh); {bulan ini} belum selesai" di tile dan
  aria. Integrator memilih salah satu; mencampur basis antar-kartu dalam satu layar
  dilarang.
- Biaya per 1.000 pcs: basisnya disebut seperti sekarang dan dipertahankan:
  "{N} hari lengkap" + bantuan/aria "Dihitung dari hari yang utility dan POC-nya
  lengkap." Hari lengkap nol: nilai "—", sublabel "Belum ada hari lengkap bulan ini."

#### F. Alur ketukan per peran (390px, dari Beranda sesudah masuk; ketukan = tap tombol/field,
mengetik tidak dihitung, pindah field dihitung)

**Operator — meminta material yang stoknya habis (target: tahu dalam ≤4 ketukan, tanpa dead-end)**
1. Ketuk **Input**. 2. Ketuk **Pemakaian sparepart**. 3. Ketuk field material, ketik ≥2 huruf
   (chip "Stok habis" sudah terlihat di hasil). 4. Ketuk material → peringatan "Stok {nama}
   habis." + jalan keluar tampil; tidak ada isian yang terbuang. Lulus: operator tidak
   mengisi jumlah/alasan dulu baru ditolak.

**Operator — meminta material tanpa harga (target ≤8 ketukan, sama seperti Fase 1 alur 2)**
Alur Fase 1 §D alur 2, dengan info "harga satuan belum ditetapkan, nilai belum dihitung"
terlihat pada ketukan ke-4 (pilih material), sebelum mengisi jumlah. Toast akhir memakai
redaksi §C. Lulus: permintaan terkirim, operator tidak mengira nilainya Rp0.

**Admin Sparepart — menyetujui permintaan yang stoknya kurang (target ≤5 ketukan sampai barang masuk)**
1. Ketuk baris antrean "… pemakaian menunggu persetujuan" di Beranda (atau lonceng).
2. Di Riwayat Pemakaian filter Menunggu, baris berpill "Stok kurang" + meta angka terlihat
   tanpa ketuk tambahan. 3. Ketuk **Catat barang masuk** → form barang masuk, material
   terpilih, fokus di Jumlah masuk. 4. Ketuk + isi Jumlah masuk. 5. Ketuk **Simpan barang
   masuk** → toast "Barang masuk {nama} tersimpan. Stok tercatat sekarang {S} {satuan}."
   lalu kembali ke Riwayat Pemakaian filter Menunggu (bukan Beranda) agar persetujuan
   dilanjutkan: 6. Ketuk **Setujui** → konfirmasi §B3 → 7. Ketuk **Setujui permintaan**.
   Lulus: total ≤7 ketukan, permintaan yang sama tidak dicari ulang.

**Admin Sparepart — menetapkan harga satuan material lama (target ≤5 ketukan)**
1. Ketuk **Lainnya** → 2. **Stok Sparepart** (atau KPI Stok habis/menipis). 3. Ketuk tautan
   **Tetapkan harga satuan** di baris berpill "Harga belum ditetapkan". 4. Ketuk + isi harga.
   5. Ketuk **Simpan harga satuan** → pill hilang, nilai stok tile terhitung ulang dengan
   cakupan baru. Lulus: tanpa membuka form barang masuk dan tanpa mengubah stok.

**Administrator — impor material dengan baris campuran (target ≤6 ketukan di luar memilih berkas)**
1. **Lainnya** → 2. **Impor data**. 3. Ketuk Jenis data, pilih "Material sparepart".
   4. Ketuk **Pilih berkas**/field berkas, pilih berkas. 5. Ketuk **Lihat pratinjau impor** →
   ringkasan siap/duplikat/ditolak + rincian; chip **Ditolak** untuk memeriksa alasan.
   6. Ketuk **Impor {N} baris siap** → konfirmasi menyebut N/D/K → 7. **Impor sekarang** →
   hasil per baris + **Lihat data**. Lulus: tidak ada baris masuk sebelum langkah 7;
   mengganti berkas di tengah membatalkan pratinjau lama.

**Administrator — memeriksa tarif/anggaran (target ≤4 ketukan, baca saja)**
1. **Lainnya** → 2. **Pengaturan** → tarif per meter + anggaran bulanan terbaca dengan
   satuan dan keadaan belum ditetapkan apa adanya; atau dari Laporan: 1. **Laporan** →
   2. tab **Utility** → meta tarif per meter terlihat tanpa membuka ekspor.

Kriteria lulus keseluruhan: tidak ada alur yang berakhir di tombol mati/pesan tanpa jalan
keluar; setiap penolakan menyebut angka pembanding dan tindakan berikut; badge/antrean
Fase 1 tidak berubah hitungannya oleh Fase 2.

#### G. State loading / kosong / error / permission per permukaan Fase 2

Aturan umum Fase 1 diteruskan: memuat ≠ kosong ≠ gagal; spinner selalu berteks
("Memuat…", "Menyimpan…", "Mengimpor…"); error menempel di field (`aria-invalid` +
`aria-describedby`), fokus ke error pertama, isian tidak dihapus; toast/pesan async
`aria-live="polite"`; target sentuh ≥44px; tombol utama tetap bisa ditekan sampai
permintaan benar-benar berjalan, lalu teksnya berubah menjadi bentuk "…ing" di atas.

| Permukaan | Memuat | Kosong (bukan karena cari/filter) | Error / gagal | Tanpa izin |
|---|---|---|---|---|
| Stok Sparepart | "Memuat stok…" | "Belum ada material tercatat. Material dicatat lewat Impor data oleh Administrator, atau barang masuk oleh Admin Sparepart." (tombol **Buka Impor data** hanya Administrator; **Catat barang masuk** hanya Admin Sparepart) | "Stok tidak bisa dimuat. Periksa koneksi, lalu coba lagi." + **Coba lagi** | Semua peran boleh membaca; tautan Tetapkan harga hanya Admin Sparepart/Administrator, peran lain tidak melihatnya |
| Pemakaian Sparepart | Combo: "Mencari material…" | Pencarian tanpa hasil: pola M4 Fase 1 ("Tidak ada hasil untuk '{kata kunci}'" + **Hapus pencarian**) | Stok habis/kurang: §B2; gagal kirim: pesan server apa adanya + isian dipertahankan + **Kirim permintaan** bisa ditekan lagi | Manajemen: kartu terkunci "Pemakaian sparepart diminta oleh Operator, Shift Leader, SPV, atau Admin Sparepart." + **Lihat Riwayat Pemakaian** |
| Riwayat Pemakaian | "Memuat permintaan…" | "Belum ada permintaan pemakaian." Filter Menunggu: "Tidak ada pemakaian menunggu persetujuan." | Gagal proses: §B3 (stok kurang/sudah diproses); gagal muat: "Riwayat pemakaian tidak bisa dimuat." + **Coba lagi** | Setujui/Tolak hanya Admin Sparepart/Administrator dan bukan peminta; peran lain melihat meta "Menunggu Admin Sparepart", bukan tombol mati |
| Input Stok (barang masuk + penyesuaian) | Riwayat: "Memuat riwayat barang masuk…" | "Belum ada barang masuk tercatat." | Error per field §B2/§C; penyesuaian tanpa alasan: "Alasan penyesuaian wajib diisi, minimal 5 karakter. Contoh: hasil opname 13 Des 2026." | Selain Admin Sparepart: kartu terkunci "Khusus Admin Sparepart" + "Barang masuk dan penyesuaian stok dicatat oleh Admin Sparepart." + **Lihat Stok Sparepart** |
| Impor data | "Membaca berkas {nama}…" / "Mengimpor {N} baris…" | Sebelum berkas dipilih: tidak ada pratinjau kosong; bantuan template saja | §D2 (kolom, berkas, baris); gagal server di tengah impor: "Impor berhenti di tengah. {N} baris sudah masuk, sisanya belum. Lihat rincian, lalu impor ulang berkas yang sama — baris yang sudah masuk menjadi duplikat dan dilewati." | Non-Administrator membuka rute: kembali Beranda + "Layar itu khusus Administrator." (Fase 1) |
| Laporan (Ringkasan/Utility/Sparepart) | "Memuat laporan…" | Per tab menyebut periode: "Belum ada pemakaian disetujui Desember 2026." / "Belum ada pembacaan utility Desember 2026." | "Laporan tidak bisa dimuat. Periksa koneksi, lalu coba lagi." + **Coba lagi**, periode terpilih dipertahankan; gagal unduh: "Laporan tidak bisa dibuat. Coba lagi." | Ringkasan manajemen hanya Manajemen/SPV/Shift Leader/Administrator; peran lain tidak melihat kartu kosong |
| Pengaturan (angka awal, tarif, anggaran) | "Memuat pengaturan…" | Keadaan belum ditetapkan disebut per benda: "Angka awal {meter} belum ditetapkan." / "Tarif {meter} belum ditetapkan." / "Anggaran bulanan belum diatur." | Gagal simpan: pesan server + isian dipertahankan; nilai ≤0: redaksi field §E1/§E2 | Non-Administrator: rute admin → Beranda + pesan Fase 1 |
| Beranda (kartu Biaya Sparepart) | "Memuat biaya sparepart…" di dalam kartu, kartu tidak hilang | "Belum ada permintaan {bulan tahun}." ring "—", catatan anggaran §E1 tetap tampil | "Biaya sparepart tidak bisa dimuat." + **Coba lagi** di dalam kartu; dilarang menampilkan Rp0 saat gagal muat | Semua peran; angka sama untuk semua, tindakan (setujui/barang masuk) mengikuti peran |

### 5. Bukti — pemetaan skill/role → aturan → keputusan → lokasi di dokumen ini
| Sumber | Aturan spesifik | Keputusan yang dihasilkan | Bukti |
|---|---|---|---|
| Role UX Architect (`design-ux-architect.md`) | Fondasi struktur sebelum polish; hierarki informasi; pola interaksi konsisten; handoff siap implementasi tanpa keputusan arsitektur tersisa | Satu kamus mengikat + state matrix per permukaan; integrator tinggal menempel teks, tidak menafsir istilah | §A, §G, §B–§E teks persis |
| bahasa-indonesia (`references/core.md`) | `repo-natural`: istilah dominan plant dipertahankan, padanan Indonesia alami, hindari nominalisasi/kalke ("dapat dilakukan dengan cara") | Utility/Monitoring/POC/opname tetap; Impor (bukan Import), pratinjau, baris ditolak/duplikat; kalimat error lugas | §A, §D |
| better-writing | Satu suara satu kosakata; tombol kata kerja; error menyebut cara memperbaiki di dekat field; empty state menunjuk langkah berikut + menyebut kata kunci saringan; konfirmasi destruktif menyebut akibat, tombol kata kerja+benda, bukan Ya/Tidak; tanpa "Oops"/tanda seru | **Impor {N} baris siap**, **Catat barang masuk**, **Tetapkan harga satuan**; error stok/harga/impor berangka + cara perbaiki; konfirmasi §B3/§D1 | §B–§E, §G |
| impeccable (mode Operate) | Permukaan Operate: keterpindaian, konsistensi, pola yang dikenal mengalahkan ekspresi; selesaikan pekerjaan, verifikasi pada ukuran kirim | Tidak ada pola navigasi baru; peringatan stok kurang di dalam baris sebelum ketuk; uji ketukan 390px per peran | §B3, §F |
| web-design-guidelines (`references/command.md`) | Error inline di field + fokus error pertama; loading berteks "…"; label form nyata; `aria-live` untuk update async; konfirmasi untuk tindakan tak-terbalikkan; empty state tidak merusak UI. Deviasi sadar: guideline meminta Title Case, ESS memakai sentence case (Fase 1) — konsistensi produk menang | Aturan state §G; konfirmasi persetujuan/impor/hapus anggaran; aria basis perbandingan §E3 | §E3, §G |
| design-mobile-apps | Layar mobile dinilai dari render seukuran ponsel (user shot 390px), pola mobile standar. Catatan jujur: skill ini adalah API Sleek; tidak ada panggilan API/mockup di fase ini — dipakai sebatas prinsip penilaian mobile, sama seperti Fase 1 | Alur ketukan dihitung dari Beranda 390px; chip filter pratinjau sebagai pola mobile standar | §D2, §F |

### 6. Risiko & yang belum terverifikasi
- **Pemetaan ID belum disahkan** (peringatan di kepala dokumen). Bila koordinator memetakan
  tema ke ID berbeda, teks §B–§E tetap berlaku; yang berubah hanya label ID-nya. Penutupan
  H5/M2/M6/M7 tetap menunggu definisi tertulis + uji Hana (matriks).
- **Mekanisme yang mungkin belum ada di backend** dan copy-nya menunggu, bukan mengarang:
  pratinjau impor sisi server untuk XLSX (nasib baris sebelum impor), penetapan harga satuan
  di luar barang masuk, form tarif/anggaran di Pengaturan, batal permintaan oleh peminta,
  basis perbandingan tanggal-sama. Integrator wajib menandai mana yang sudah ada; UI tidak
  menampilkan tombol/form untuk mekanisme yang belum ada.
- **Harga satuan lama = 0 di data existing** tidak bisa dibedakan dari "memang gratis"
  (yang tidak ada di plant ini). Perlakuan §C menganggap 0 = belum ditetapkan; bila ada
  material yang sah berharga Rp0 (mis. sisa produksi), owner harus menyebutnya — copy
  pengecualiannya belum ditulis karena datanya belum ada.
- **Anggaran sebagai pengunci vs penanda** adalah keputusan owner (§E1). Copy sekarang
  memilih penanda; bila owner memilih pengunci, konfirmasi persetujuan dan error-nya
  harus ditulis ulang sebelum diterapkan.
- Dokumen ini belum diuji ke operator/Admin Sparepart sungguhan; §F adalah protokol ujinya.

### 7. Langkah berikut / gerbang
1. Koordinator mengesahkan pemetaan tema → H5/M2/M6/M7 (atau mengoreksinya) dan menuliskan
   definisi persisnya ke matriks; Hana menulis uji penutup per ID dari §B–§E.
2. Integrator menerapkan urutan: kamus §A + penghapusan istilah terlarang di permukaan
   Fase 2 → M2 (harga belum ditetapkan) → H5 (stok kurang berangka + jalan keluar) →
   M6 (pratinjau dua langkah) → M7 (basis perbandingan + label anggaran/tarif).
3. Gerbang terima fase ini (bukti, bukan klaim):
   (a) grep string tampil + aria-label + ekspor + audit + template contoh tidak menemukan
   `Good Issue`, `This Month`, `Ringkasan Management`, `LPG Usage`, `Import data`,
   `Import berkas`, `Stok kosong` di permukaan Fase 2;
   (b) material tanpa harga tampil "—" + "Harga belum ditetapkan" di stok, combo, riwayat,
   laporan, ekspor — tidak ada Rp0 untuk keadaan itu, dan total menyebut cakupannya;
   (c) persetujuan stok kurang tertolak klien (pill + tombol Catat barang masuk) dan server
   dengan redaksi §B3 yang sama, permintaan tetap Menunggu, stok tidak negatif;
   (d) impor CSV **dan** XLSX menampilkan pratinjau siap/duplikat/ditolak sebelum data
   masuk, tombol menyebut jumlah baris siap, hasil akhir hitungannya sama dengan pratinjau;
   (e) setiap persen tren menyebut basis rentang tanggalnya di label dan aria, pembanding
   kosong/nol tidak menghasilkan persen;
   (f) alur ketukan §F lulus di 390px untuk Operator, Admin Sparepart, Administrator
   dengan screenshot sebelum/sesudah;
   (g) state §G terbukti per permukaan (memuat/kosong/gagal/tanpa izin berbeda redaksi,
   tidak ada kosong palsu saat gagal muat).
4. Keputusan yang menunggu owner/koordinator: pengesahan pemetaan ID, anggaran penanda vs
   pengunci, dan apakah ada material sah berharga Rp0.
