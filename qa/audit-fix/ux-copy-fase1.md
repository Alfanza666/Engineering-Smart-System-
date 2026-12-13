# ESS — UX + Copy Fase 1: Antrean "Perlu perhatian", Kamus Istilah, Peta Rute, Skenario Uji

Peran: UX Architect + Copy ESS. Tanggal: 13 Desember 2026.
Lingkup: spesifikasi siap implementasi untuk integrator. Dokumen ini tidak mengubah `main.go`.
Fakta acuan dibaca dari `main.go` saat ini (16 layar `data-screen`, `alertsData()` baris ±2142,
`berandaAlerts()` ±2161, peran di `canInput/canIssue/isAdmin` ±1705–1767, label Inggris di
baris 208, 678, 1508, 1531, 1580, 1635, 2147, 2189, 3005, 4285). Nomor baris = bukti lokasi
string lama yang harus diganti, bukan janji baris tetap setelah edit.

## Format laporan owner — 7 poin

### 1. Tujuan
Satu pintu urgensi di Beranda, satu kamus istilah Indonesia, satu peta rute + state, dan satu
skenario uji operator Senin yang bisa dihitung ketukannya. Menutup L1, H2 (label periode),
M4 (empty state pencarian), H3 (error meter mundur), dan notifikasi kalibrasi yang tidak sinkron.

### 2. Temuan / akar masalah
- Urgensi tersebar di 5 tempat dengan hitungan berbeda: kartu "Peringatan" Beranda (maks 2 baris,
  hanya lewat-batas/perlu-dicek/kalibrasi — `berandaAlerts`), KPI (Good Issue, Stok habis),
  lonceng (semua `alertsData`), badge sidebar, dan halaman `#peringatan`. Angka lonceng ≠ angka
  kartu ≠ yang terlihat. Operator tidak tahu mana yang harus dikerjakan duluan.
- Kalibrasi hanya dihitung bila `period === bulan berjalan` (±2154): jadwal November yang belum
  selesai hilang dari notifikasi begitu masuk Desember. Itu akar H2.
- Istilah Inggris bocor ke UI operator: Good Issue, This Month, Ringkasan Management,
  LPG Usage, Thermometer (nama alat/parameter dari data impor).
- Empty state pencarian hanya "Tidak ada hasil." (±3145) — tidak menyebut kata kunci, tidak ada
  jalan keluar. Itu M4.
- Error meter mundur ada di dua tempat dengan redaksi beda: inline "Angka lebih kecil dari
  pembacaan sebelumnya (…)" (±2591) dan server "angka meter lebih kecil dari angka sebelumnya"
  (baris 564), tanpa tanggal pembanding dan tanpa langkah perbaikan. Itu H3.

### 3. Keputusan
1. **Satu antrean, satu sumber hitung.** Fungsi tunggal `attentionQueue()` menggantikan
   `alertsData()+berandaAlerts()`. Beranda, lonceng, badge, dan halaman daftar membaca array
   yang sama persis. Tidak ada penyaringan ulang per permukaan.
2. **Empat kelompok saja** (§A): keterlambatan input, kalibrasi terlambat/jatuh tempo,
   persetujuan menunggu, stok kritis. Meter lewat batas dan pemakaian perlu dicek tetap tampil
   di Monitoring/Riwayat sebagai penanda data, **bukan** baris antrean dan bukan badge —
   supaya antrean berarti "ada tindakan manusia yang menunggu", bukan "ada angka aneh".
3. **Kamus mengikat** (§B): satu benda satu nama di semua permukaan (menu, judul, tombol,
   toast, ekspor, audit). Nama lama hanya hidup sebagai alias impor/pencarian, tidak tampil.
4. **POC masuk Input cepat.** Skenario Senin (§D) membuktikan POC sekarang 4 ketukan lewat
   Lainnya; target 3 ketukan sama seperti utility dan pemakaian.
5. Tidak ada tombol "abaikan/tunda" di fase 1. Baris hilang hanya karena datanya selesai.
   Antrean yang bisa disembunyikan akan kembali jadi urgensi tersebar.

### 4. Spesifikasi

#### A. Antrean "Perlu perhatian" di Beranda

**Posisi & bentuk**
- Satu kartu tepat di bawah sapaan, di atas KPI. Judul: **Perlu perhatian** + chip jumlah baris.
  Tautan kanan: "Lihat semua" → `#peringatan` (rute tetap, label halaman diganti
  "Perlu perhatian"; subjudul "Yang menunggu tindakan, urut paling mendesak.").
- Maksimal **4 baris** di Beranda, urut prioritas di bawah. Sisa diringkas satu baris
  "+N lainnya" yang juga menuju `#peringatan`. Halaman daftar menampilkan semua baris,
  dikelompokkan per kelompok dengan judul kelompok.
- Baris = tombol penuh (min-height 56px): ikon kategori, judul (jumlah + benda + keadaan),
  meta satu baris (rincian + umur/tanggal), chevron. Seluruh baris ketuk → halaman tindakan,
  bukan halaman baca. Tidak ada tombol aksi di dalam baris Beranda (Setujui/Tolak tetap di
  Riwayat Pemakaian agar konteks nilai dan peminta terlihat sebelum keputusan).
- KPI di bawahnya menjadi netral: angka tetap, tanpa warna merah/kuning dan tanpa kata
  "antrean". KPI menjawab "berapa", antrean menjawab "kerjakan apa dulu".
- Lonceng: badge = **jumlah baris antrean** (bukan jumlah item di dalam baris), dan panel
  lonceng menampilkan baris yang sama persis + "Lihat semua". Judul panel: "Perlu perhatian",
  bukan "Notifikasi" — isinya bukan riwayat pemberitahuan, melainkan pekerjaan menunggu.
  Badge sidebar `#peringatan` dan badge Riwayat Pemakaian memakai hitungan baris yang sama;
  badge Riwayat Pemakaian dihapus agar tidak ada hitungan kedua (persetujuan sudah satu baris
  di antrean).

**Empat kelompok — definisi, prioritas, redaksi, tujuan**

Prioritas urut (P0 paling atas; dalam kelompok sama, yang paling lama menunggu duluan):

| P | Kelompok | Syarat masuk | Judul baris (contoh) | Meta | Tujuan ketuk |
|---|---|---|---|---|---|
| P0 | Keterlambatan input | Tanggal < hari ini (lookback 7 hari) ada meter/POC belum terisi | "Input utility terlambat 2 hari" / "POC belum diisi sejak 11 Des" | "Terakhir lengkap 10 Des · LWBP, Air PDAM, POC" | `#utility-input` tanggal tertua terpilih |
| P0 | Kalibrasi terlambat | `period` < bulan berjalan dan status belum Selesai | "3 alat kalibrasi terlambat" | "Periode November 2026 · AUP-14001, …" | `#kalibrasi` filter Terlambat |
| P1 | Persetujuan menunggu | Permintaan pemakaian status Menunggu; yang >24 jam naik di atas yang baru | "5 pemakaian menunggu persetujuan" | "Rp… · tertua 2 hari · Gudang 4000" | `#sparepart-riwayat` filter Menunggu |
| P1 | Stok habis | Tersedia (stok − reservasi menunggu) ≤ 0 | "7 material stok habis" | "Perlu barang masuk dari Admin Sparepart" | `#sparepart` filter Habis |
| P2 | Input hari ini | Meter/POC hari ini belum terisi (belum terlambat) | "2 meter belum diisi hari ini" | "LWBP, Gas LPG · POC belum diisi" | `#utility-input` / `#poc` |
| P2 | Kalibrasi jatuh tempo | `period` = bulan berjalan, belum Selesai | "4 alat kalibrasi Desember 2026" | kode alat pertama + "+N lainnya" | `#kalibrasi` |
| P3 | Stok menipis | Tersedia 1–5 | "9 material stok menipis" | "Tersedia 5 atau kurang, Gudang 4000" | `#sparepart` filter Menipis |

Aturan turunan:
- Satu kelompok = satu baris. Jumlah item hidup di judul baris, bukan di badge.
- "Terlambat" hanya untuk yang sudah melewati batas (tanggal/periode lampau). Hari ini dan
  bulan ini memakai "belum diisi" / nama bulan — jangan semua disebut terlambat, nanti kata
  itu kehilangan arti.
- Umur persetujuan dihitung dari waktu permintaan dibuat; tampilkan yang tertua
  ("tertua 2 hari", "tertua 3 jam"). Tanpa umur, antrean tidak bisa diprioritaskan.
- Stok kritis memakai **tersedia** (stok dikurangi reservasi permintaan Menunggu), konsisten
  dengan `stockStats()` saat ini. Material yang stoknya 3 tapi sudah dipesan 3 adalah habis,
  bukan menipis.
- Peran menentukan baris yang tampil, bukan hitungan yang berbeda: baris hanya tampil bila
  peran itu bisa bertindak atau wajib tahu. Operator/Shift Leader/SPV: keterlambatan input,
  input hari ini, stok kritis (baca), persetujuan (baca, meta "Menunggu Admin Sparepart").
  Admin Sparepart: persetujuan (tindakan), stok kritis (tindakan barang masuk), kalibrasi.
  Management: semua baris baca-saja. Administrator: semua. Baris yang tidak bisa ditindak
  peran tersebut tidak dihitung di badge peran itu.
- Keadaan kosong: kartu menyusut jadi satu baris tenang, tanpa ikon peringatan:
  **"Semua tercatat. Tidak ada yang menunggu tindakan."** Kartu tidak hilang total — ketiadaan
  kartu terbaca sebagai halaman rusak; satu baris kosong terbaca sebagai kabar baik.
- Keadaan gagal muat: kartu menampilkan "Perlu perhatian tidak bisa dimuat." + tombol
  **Coba lagi**. Dilarang menampilkan keadaan kosong saat data gagal dimuat (kosong palsu =
  operator mengira semua beres).

#### B. Kamus istilah ESS (mengikat, menutup L1)

Prinsip: istilah yang sudah jadi bahasa kerja plant dipertahankan (Utility, Monitoring, POC,
SPV, LWBP/WBP, Gudang 4000); istilah Inggris yang punya padanan kerja yang jelas diganti;
satu benda satu nama; tombol diawali kata kerja; sentence case untuk judul kartu dan tombol.

| Lama (tampil) | Baru (tampil) | Catatan penerapan |
|---|---|---|
| Good Issue | **Pemakaian sparepart**; bendanya "permintaan pemakaian" | KPI "Pemakaian", judul "Riwayat Pemakaian", subjudul "Permintaan pemakaian dan persetujuannya.", toast "Permintaan … terkirim. Menunggu persetujuan Admin Sparepart.", audit "Permintaan pemakaian dibuat/disetujui/ditolak", opsi impor "Riwayat pemakaian sparepart", ekspor judul kolom sama. "Good Issue" hanya alias pencarian/impor, tidak tampil. Meta description halaman ikut diganti. |
| This Month | **nama bulan + tahun**: "Desember 2026"; pill relatif terpisah "Bulan ini" | Lihat label periode di bawah. Status mentah dari data tidak pernah tampil apa adanya. |
| Ringkasan Management | **Ringkasan manajemen** | Termasuk `aria-label`. Peran tampil "Manajemen / Dept Head" (Dept Head adalah jabatan, dipertahankan). |
| LPG Usage | **Pemakaian Gas LPG** (label meter); ringkas "Gas LPG" | Pemetaan tampilan per meter id 2; nama di basis data/ORS tidak diubah. Satuan tetap kg. |
| Thermometer | **Termometer** | Normalisasi tampilan nama alat & parameter dari data impor (Thermometer→Termometer, Temperature→Suhu bila berdiri sendiri sebagai parameter). Data asli tidak ditulis ulang; pencarian menerima kedua ejaan. |
| Import data | **Impor data** | Ejaan baku; tombol "Impor berkas", "Impor daftar NIK". |
| Notifikasi (panel lonceng) | **Perlu perhatian** | Isi panel = antrean yang sama. |
| Peringatan (halaman/badge) | **Perlu perhatian** | Rute `#peringatan` dipertahankan agar tautan lama tidak putus. |
| Stok kosong / Stok habis (campur) | **Stok habis** untuk tersedia ≤0; **Stok menipis** untuk 1–5 | Satu kata per keadaan di KPI, tile, pill, antrean. |
| Menunggu (pill) | **Menunggu persetujuan** di konteks pemakaian; pill ringkas "Menunggu" hanya bila judul baris sudah menyebut persetujuan | Hindari pill yatim tanpa benda. |
| Perlu dicek (SUSPECT) | tetap **Perlu dicek** | Sudah Indonesia dan jelas; hanya keluar dari antrean (keputusan 2). |
| Utility / Monitoring / POC | tetap | Bahasa kerja plant; menggantinya memaksa operator menerjemahkan balik. Judul tetap "Pemakaian Utility", "Input Utility". |

**Label periode kalibrasi (H2).** Periode selalu tampil sebagai nama bulan Indonesia + tahun
dari nilai `period` (format `YYYY-MM` → "Desember 2026"), tidak pernah "2026-12" mentah dan
tidak pernah "This Month". Keadaan relatif adalah pill terpisah yang dihitung terhadap bulan
berjalan: periode lampau + belum selesai → pill merah **Terlambat**; periode = bulan berjalan
→ pill kuning **Bulan ini**; periode mendatang → pill netral **Terjadwal**; sudah dikerjakan
→ pill hijau **Selesai**. Contoh baris: "AUP-14001, Timbangan Digital — Periode November 2026"
+ pill Terlambat, walau dibuka di Desember. Subjudul halaman: "Jadwal kalibrasi alat.
N terlambat, M jatuh tempo Desember 2026." (bagian yang nol tidak ditulis).
Prasyarat data: status Selesai harus bisa dibedakan dari status jadwal; bila backend belum
punya penanda selesai/realisasi, baris lampau tetap Terlambat sampai penanda itu ada —
jangan menebak selesai dari lewatnya bulan.

**Empty state pencarian (M4).** Pola satu untuk pencarian global, stok, riwayat, pengguna,
catatan perubahan, dan combo material:
- Belum cukup huruf: "Ketik minimal 2 huruf. Contoh: kode material atau nama modul."
- Tidak ada hasil: judul **"Tidak ada hasil untuk '{kata kunci}'"**, penjelasan satu kalimat
  sesuai konteks ("Periksa ejaan kode atau nama material." / "Coba nama modul, misalnya
  Kalibrasi."), dan satu tombol jalan keluar **Hapus pencarian** yang mengosongkan kata kunci
  dan mengembalikan daftar penuh. Kata kunci di-escape sebelum tampil.
- Daftar memang kosong (bukan karena pencarian) memakai redaksi berbeda per halaman (§C),
  tidak memakai pola pencarian. Membedakan "tidak ada data" dari "tidak ketemu" adalah inti M4.

**Error meter mundur (H3).** Satu redaksi untuk klien dan server, menempel di field yang salah:
> "Angka {Meter} {nilai} lebih kecil dari pembacaan {tanggal} ({nilai sebelumnya}).
> Periksa angka di meter. Bila meter diganti atau direset, jangan simpan — hubungi
> Administrator untuk menetapkan angka awal baru."
Perilaku: pesan muncul saat field ditinggalkan (blur) dan saat Simpan ditekan; field diberi
`aria-invalid` + pesan terhubung via `aria-describedby`; tombol Simpan tetap bisa ditekan
tetapi pengiriman diblokir dan fokus pindah ke field salah pertama; ringkasan di atas form
menyebut jumlahnya ("1 angka meter perlu diperbaiki sebelum disimpan."). Nilai yang diketik
tidak dihapus. Server menolak dengan pesan yang sama persis (termasuk nama meter dan nilai
pembanding) agar toast tidak mengganti bahasa di tengah jalan. Kasus sama-dengan-sebelumnya
bukan error (pemakaian nol sah) dan tidak diberi pesan peringatan.

**Notifikasi kalibrasi.** Tidak ada kanal terpisah: kalibrasi masuk antrean yang sama
(P0 terlambat, P2 bulan ini), badge lonceng menghitungnya, dan ketuk baris membuka
`#kalibrasi` dengan filter keadaan yang sesuai. Redaksi baris memakai nama bulan
("3 alat kalibrasi terlambat — Periode November 2026"), bukan "jadwal kalibrasi bulan ini"
yang menyembunyikan keterlambatan. Tidak ada pengingat pop-up/toast saat login; antrean di
Beranda adalah pengingatnya.

#### C. Peta rute final + state per halaman

Navigasi bawah (mobile): **Beranda · Monitoring · [Input] · Laporan · Lainnya**.
Input cepat (sheet): Input utility, Pemakaian sparepart, **POC** (baru, keputusan 4) —
masing-masing hanya tampil bila peran boleh; bila tidak ada satu pun, sheet menampilkan
"Peran Anda tidak menginput data. Pemantauan lewat Monitoring dan Laporan."
Lainnya = sheet Semua modul berkelompok: Ringkasan (Beranda, Monitoring, Perlu perhatian,
Laporan), Utility (Input Utility, Riwayat Utility), Sparepart (Stok Sparepart, Input Stok*,
Pemakaian Sparepart, Riwayat Pemakaian), Operasional (POC, Kalibrasi), Sistem (Pengguna†,
Impor data†, Pengaturan†, Catatan perubahan†), Akun (Keluar). \*Admin Sparepart saja.
†Administrator saja. Sidebar desktop = kelompok yang sama; tidak ada rute yang hanya ada di
salah satu permukaan. Rute tak dikenal → Beranda. Rute admin dibuka non-admin → Beranda +
pesan "Layar itu khusus Administrator." (perilaku sekarang dipertahankan, redaksi tetap).

Peran: Operator, Shift Leader, SPV (input utility/POC + minta pemakaian), Admin Sparepart
(minta + setujui pemakaian, barang masuk; tidak input utility/POC), Manajemen (baca semua,
tidak input, tidak menyetujui), Administrator (semua + sistem).

| Rute | Judul tampil | Akses | Kosong (tanpa data) | Error / gagal muat | Tanpa izin |
|---|---|---|---|---|---|
| `#beranda` | Sapaan + tanggal | semua | Antrean: "Semua tercatat. Tidak ada yang menunggu tindakan." KPI nol tampil apa adanya | Kartu antrean: "Perlu perhatian tidak bisa dimuat." + **Coba lagi** | — |
| `#monitoring` | Monitoring | semua | "Belum ada pembacaan hari ini. Input lewat tombol Input." + stok: "Tidak ada stok habis atau menipis." | "Data monitoring tidak bisa dimuat." + **Coba lagi** | — |
| `#utility-input` | Input Utility | Operator, Shift Leader, SPV, Admin | Meter belum ada: "Belum ada meter tercatat. Hubungi Administrator." | Error per field (§B H3); gagal simpan: pesan server apa adanya + isian dipertahankan | Admin Sparepart/Manajemen: kartu terkunci "Input utility khusus Operator, Shift Leader, dan SPV." |
| `#utility-riwayat` | Riwayat Utility | semua (koreksi: peran input + Admin) | "Belum ada pembacaan tercatat." Pencarian kosong → pola M4 | "Riwayat tidak bisa dimuat." + **Coba lagi** | Koreksi disembunyikan untuk peran baca, bukan tombol mati |
| `#poc` | POC | input: Operator, Shift Leader, SPV, Admin; riwayat semua | "POC hari ini belum diisi." / riwayat "Belum ada POC tercatat." | "Hasil produksi harus bilangan bulat lebih dari 0 pcs." menempel di field | Form disembunyikan untuk Admin Sparepart/Manajemen, riwayat tetap tampil |
| `#sparepart` | Stok Sparepart | semua | "Belum ada material tercatat." Pencarian kosong → pola M4 | "Stok tidak bisa dimuat." + **Coba lagi** | — |
| `#sparepart-input` | Input Stok | Admin Sparepart saja | Riwayat barang masuk: "Belum ada barang masuk tercatat." | Error per field; jumlah ≤0 ditolak di field | Kartu terkunci "Khusus Admin Sparepart" + penjelasan siapa yang bisa (pola sekarang dipertahankan) |
| `#sparepart-pakai` | Pemakaian Sparepart | semua kecuali Manajemen | Combo tanpa hasil → pola M4 | Jumlah melebihi tersedia: sebut angka tersedia, stok, dan yang sudah dipesan (redaksi sekarang dipertahankan) | Manajemen: kartu terkunci "Pemakaian sparepart diminta oleh Operator, Shift Leader, SPV, atau Admin Sparepart." |
| `#sparepart-riwayat` | Riwayat Pemakaian | semua; Setujui/Tolak: Admin Sparepart + Admin, bukan peminta sendiri | "Belum ada permintaan pemakaian." Filter Menunggu kosong: "Tidak ada pemakaian menunggu persetujuan." | Gagal memproses: pesan server + baris tetap Menunggu | Peminta sendiri melihat "Permintaan sendiri, menunggu Admin Sparepart lain" + **Batalkan** |
| `#peringatan` | Perlu perhatian | semua (baris terfilter peran) | "Semua tercatat. Tidak ada yang menunggu tindakan." | Sama seperti kartu Beranda + **Coba lagi** | — |
| `#laporan` | Laporan (tab Ringkasan/Utility/POC/Sparepart) | semua; Ringkasan manajemen: Manajemen, SPV, Admin | Per tab: "Belum ada data POC 14 hari terakhir." / "Belum ada pemakaian tercatat." dsb. | Gagal unduh: "Laporan tidak bisa dibuat. Coba lagi." periode terpilih dipertahankan | Tab Ringkasan tanpa kartu manajemen untuk peran lain, bukan kartu kosong |
| `#kalibrasi` | Kalibrasi | semua baca; impor Admin | Admin: "Belum ada data kalibrasi. Impor daftar alat dan jadwal dari menu Impor data." + tombol **Buka Impor data**. Lainnya: "Jadwal kalibrasi belum tersedia." | "Jadwal kalibrasi tidak bisa dimuat." + **Muat ulang** | — |
| `#pengguna` | Pengguna | Administrator | Pencarian kosong → pola M4 | "Daftar pengguna tidak bisa dimuat." + **Muat ulang** | Rute admin → Beranda + pesan (di atas) |
| `#import` | Impor data | Administrator | Pratinjau kosong sebelum berkas dipilih tidak menampilkan apa-apa | Baris gagal dirinci per baris (nomor + alasan), baris berhasil tetap masuk dan dihitung | Sama |
| `#pengaturan` | Pengaturan | Administrator | Angka awal belum ditetapkan disebut apa adanya per meter | Gagal simpan: pesan server + isian dipertahankan | Sama |
| `#audit` | Catatan perubahan | Administrator | "Belum ada catatan perubahan." Pencarian kosong → pola M4 | "Catatan perubahan tidak bisa dimuat." + **Muat ulang** | Sama |
| (login) | Masuk | — | — | "NIK atau kata sandi salah." tanpa menyebut mana yang salah; sandi awal wajib diganti sebelum masuk Beranda | — |

Aturan state umum: setiap daftar punya tiga keadaan yang berbeda redaksinya — memuat
("Memuat …"), kosong-beneran, dan gagal ("… tidak bisa dimuat." + tombol coba lagi).
Dilarang memakai keadaan kosong untuk kegagalan, dan dilarang spinner tanpa teks.
Tombol yang tidak boleh dipakai peran disembunyikan atau diganti kartu terkunci yang
menyebut peran yang bisa — tidak ada tombol abu-abu tanpa penjelasan.

#### D. Skenario uji operator Senin

Konteks: Senin pagi, operator masuk setelah akhir pekan. Utility Sabtu–Minggu sudah terisi
shift lain; yang menunggu: input utility hari ini, satu pemakaian sparepart untuk pekerjaan
pagi, POC hari ini. Ketukan = tap tombol/field; mengetik angka/huruf tidak dihitung, tetapi
setiap perpindahan field dihitung satu ketukan. Diuji di 390px, peran Operator, dari Beranda
setelah login.

**Alur 1 — Input utility (target ≤8 ketukan)**
1. Ketuk **Input** (tengah bawah). 2. Ketuk **Input utility**. Form terbuka tanggal hari ini,
   fokus di field meter pertama.
3–7. Ketuk + isi lima meter berurutan: LWBP, WBP, Air PDAM, Gas LPG, Solar. Pemakaian
   terhitung tampil di bawah tiap field saat mengetik.
8. Ketuk **Simpan pembacaan**. Lulus: toast "5 meter tanggal {tanggal} tersimpan. Total
   biaya Rp…", baris "belum diisi hari ini" hilang dari antrean tanpa muat ulang manual.
   Varian gagal yang wajib diuji: satu angka mundur → simpan terblokir, fokus ke field itu,
   pesan H3 tampil, empat isian lain tidak hilang; perbaiki angka → simpan berhasil
   (total 10 ketukan pada varian ini).

**Alur 2 — Pakai sparepart (target ≤8 ketukan)**
1. Ketuk **Input**. 2. Ketuk **Pemakaian sparepart**. 3. Ketuk field material, ketik ≥2 huruf
   kode/nama. 4. Ketuk material yang benar (stok tersedia tampil di hasil). 5. Ketuk + isi
   Jumlah. 6. Ketuk + isi Alasan pemakaian. 7. Ketuk + isi Referensi pekerjaan.
   8. Ketuk **Kirim permintaan**. Lulus: toast "Permintaan {material} sebanyak {jumlah}
   terkirim, nilai Rp…. Menunggu persetujuan Admin Sparepart."; stok tersedia material itu
   berkurang sebesar jumlah (reservasi) di `#sparepart`. Varian wajib: cari kata yang tidak
   ada → empty state M4 dengan kata kunci + **Hapus pencarian**; jumlah melebihi tersedia →
   ditolak di field dengan angka tersedia.

**Alur 3 — Input POC (target ≤3 ketukan setelah keputusan 4; sekarang 4)**
1. Ketuk **Input**. 2. Ketuk **POC**. 3. Ketuk + isi Hasil produksi, pcs.
   4. Ketuk **Simpan POC**. (Berat per pcs opsional: +1 ketukan bila diisi.)
   Lulus: toast "POC tanggal {tanggal} tersimpan: {pcs} pcs…", KPI POC Beranda terisi,
   baris POC hilang dari antrean. Varian wajib: pcs 0/negatif/desimal → ditolak di field
   "Hasil produksi harus bilangan bulat lebih dari 0 pcs.", isian tidak hilang.

**Kriteria lulus keseluruhan:** tiga alur selesai tanpa membuka Lainnya, tanpa tombol
kembali peramban, tanpa muat ulang; total ≤19 ketukan untuk ketiganya; antrean Beranda
sesudahnya tidak lagi memuat ketiga pekerjaan itu; badge lonceng = jumlah baris antrean
yang terlihat. Dicatat per alur: jumlah ketukan nyata, waktu, dan setiap keraguan operator
(field yang dicari-cari adalah temuan, walau akhirnya ketemu).

### 5. Bukti — pemetaan skill/role → aturan → keputusan → lokasi di dokumen ini
| Sumber | Aturan spesifik | Keputusan yang dihasilkan | Bukti |
|---|---|---|---|
| Role UX Architect | Navigasi utama 5–7 bagian; hierarki visual H1>H2>body; fondasi struktur sebelum polish | Nav bawah 5 slot dipertahankan; antrean satu kartu di atas KPI; satu sumber hitung untuk semua permukaan | §3.1, §A posisi & bentuk, §C nav |
| impeccable (mode Operate) | Permukaan Operate: keterpindaian, konsistensi, pola yang sudah dikenal mengalahkan ekspresi; selesaikan pekerjaan, verifikasi pada ukuran kirim | Antrean baris-tombol seragam, KPI netral, uji ketukan di 390px; tidak ada pola navigasi baru | §A, §D kriteria lulus |
| design-mobile-apps | Layar mobile dinilai dari render seukuran ponsel (user shot), bukan tampilan penuh; pola navigasi mobile standar | Target ketukan dihitung dari Beranda 390px; sheet Input cepat sebagai pintu tunggal input | §C, §D |
| bahasa-indonesia (core.md) | `repo-natural`: istilah dominan repo/plant dipertahankan, padanan Indonesia yang alami dipakai, jangan menerjemahkan kata demi kata; hindari nominalisasi berat | Utility/Monitoring/POC tetap; Good Issue→Pemakaian sparepart; Impor data; kalimat error lugas tanpa "dapat dilakukan dengan cara" | §B prinsip + tabel |
| better-writing | Satu suara satu kosakata; tombol diawali kata kerja; error menyebut cara memperbaiki di dekat field; empty state menunjuk langkah berikut dan menyebut kata kunci pada hasil saringan; tanpa "Oops"/tanda seru di error | Kamus mengikat satu nama; **Hapus pencarian**, **Coba lagi**, **Kirim permintaan**; pola M4; redaksi H3 di field | §B M4/H3, §C aturan state |

Catatan jujur soal skill: design-mobile-apps adalah skill Sleek (API desain layar) dan
impeccable adalah playbook desain umum; keduanya dipakai di sini sebatas prinsip Operate/
mobile di atas. Tidak ada panggilan API Sleek dan tidak ada mockup yang dibuat pada fase ini —
spesifikasi ini memang deliverable fase 0/1, mockup adalah fase 3.

### 6. Risiko & yang belum terverifikasi
- Penanda "Selesai" kalibrasi: bila data jadwal belum membedakan selesai vs belum, P0
  kalibrasi terlambat akan menumpuk baris lama yang sebenarnya sudah dikerjakan. Integrator
  wajib memastikan sumber status realisasi sebelum mengaktifkan P0; sampai itu ada, tampilkan
  P0 hanya untuk periode lampau yang statusnya eksplisit belum selesai.
- Lookback keterlambatan input 7 hari adalah usulan; bila plant libur produksi pada hari
  tertentu, hari libur akan terbaca terlambat. Perlu keputusan owner: hari apa saja yang
  wajib input. Sampai diputuskan, P0 hanya menghitung tanggal yang sebagian meternya terisi
  tetapi tidak lengkap, plus POC kosong pada tanggal yang utility-nya lengkap — pola itu
  membedakan "lupa" dari "libur" tanpa kalender libur.
- Umur persetujuan butuh waktu pembuatan permintaan; bila hanya tanggal yang tersimpan,
  meta memakai "tertua {tanggal}" dan ambang >24 jam diganti "sejak kemarin atau lebih".
- Mengganti label "Peringatan"→"Perlu perhatian" dan "Notifikasi"→"Perlu perhatian" adalah
  perubahan bahasa yang terlihat owner; rute tidak berubah. Bila owner menolak, kamus §B
  tetap berlaku untuk istilah lain dan antrean tetap satu sumber hitung.
- Dokumen ini belum diuji ke operator sungguhan; §D adalah protokol ujinya, bukan hasil uji.

### 7. Langkah berikut / gerbang
1. Integrator menerapkan §A–§C (satu fungsi antrean, kamus, label periode, M4, H3, POC di
   Input cepat) — urutan: kamus + label periode dulu (menutup L1/H2), lalu antrean, lalu M4/H3.
2. Gerbang terima fase ini: (a) badge lonceng = baris antrean Beranda = baris halaman daftar
   pada data yang sama, termasuk jadwal kalibrasi November yang dibuka di Desember;
   (b) grep UI tidak menemukan Good Issue/This Month/Ringkasan Management/LPG Usage/
   Thermometer di string tampil; (c) pencarian tanpa hasil menampilkan kata kunci + tombol
   Hapus pencarian di kelima permukaan; (d) meter mundur terblokir klien dan server dengan
   redaksi sama; (e) skenario Senin §D lulus ≤19 ketukan di 390px dengan bukti screenshot
   Beranda sebelum/sesudah.
3. Keputusan yang menunggu owner: hari wajib input (risiko §6) dan nama "Perlu perhatian".
