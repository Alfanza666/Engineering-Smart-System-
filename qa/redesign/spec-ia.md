# Spesifikasi IA Final ESS — Redesign Arsitektur Informasi (Fase Spesifikasi)

Status: **spesifikasi untuk dinilai sebelum kode** (mandat owner 13 Des 2026).
Basis: ESS live v1.7.2, kode `main.go` saat ini (16 rute hash, `main.go:3059`),
`Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md`, Audit Visual Mendetail
v1.7.2, Kritik Visual Screenshot Bertanda. Dokumen ini hanya IA: rute, isi
layar, alur, state. Token visual/warna/komponen adalah fase visual berikutnya,
kecuali yang disebut sebagai syarat IA (hierarki bobot, satu fokus).

## 0. Kunci yang tidak boleh berubah

1. Logika, rumus, angka, validasi, peringatan kebasian, dan saringan
   notifikasi per role **persis seperti v1.7.2**. Definisi antrean tetap
   `attentionQueue()` (`main.go:3510`) yang selaras `/api/notifications`;
   bukti wajib: total per role tetap **1000 / 994** pada data yang sama,
   badge lonceng tetap angka total persis (tidak dipotong `99+`, karena
   angka itu bukti keselarasan).
2. Validasi tetap menolak: angka meter mundur, POC negatif, input duplikat
   tanggal yang sama, pemakaian melebihi stok tanpa alasan persetujuan
   khusus. Redaksi boleh diperjelas, aturan tidak.
3. Izin per role tidak berubah: `canInput` = Operator/Shift Leader/SPV/
   Administrator; `canIssue` = kelimanya + Admin Sparepart; barang masuk &
   penyesuaian hanya Admin Sparepart; persetujuan pemakaian Admin
   Sparepart/Administrator; layar Sistem hanya Administrator; Management
   tidak menginput apa pun. IA hanya mengatur apa yang ditonjolkan, bukan
   siapa boleh apa.
4. CM/PM/WO tetap **HOLD**: tidak ada rute, menu, kartu, atau placeholder
   untuknya di IA ini.
5. Tidak mengarang stok, anggaran, atau metrik. Semua angka di spec ini
   adalah angka yang sudah dihitung v1.7.2 (antrean, KPI, overview,
   ringkasan stok, riwayat), hanya dipindah/diturunkan bobotnya.
6. Bahasa Indonesia, WITA, tema terang/gelap dipertahankan, target sentuh
   besar dipertahankan, kejujuran data basi dipertahankan.

## 1. Prinsip IA (keputusan, bukan opsi)

| # | Prinsip | Konsekuensi yang bisa diuji |
|---|---|---|
| P1 | **Satu halaman, satu tugas.** Pantau ≠ input ≠ riwayat ≠ laporan. | Tidak ada `<form>` input data di halaman pantau/riwayat/laporan (probe DOM). Koreksi & persetujuan adalah aksi alur kerja di riwayat/antrean, bukan form input data baru. |
| P2 | **Tab halaman dihapus; filter dipertahankan.** Tab yang mengganti tugas/domain (Utility/Sparepart, Monitoring/Input/Riwayat, Stok/Pemakaian/Riwayat, bagian Laporan) menjadi halaman sendiri. Segmented yang menyaring dataset yang sama (filter stok, status riwayat, filter kalibrasi, periode Beranda) tetap, dan state-nya di URL. | Tidak ada subnav tab antar-tugas; filter tercermin di query URL dan bisa di-deep-link. |
| P3 | **Input hanya lewat Input cepat + halaman Input khusus.** Halaman pantau tidak memuat tombol/tautan input sama sekali. | Monitoring, Stok, Riwayat, Laporan, Kalibrasi: nol affordance input. Jalan masuk input hanya tombol tengah Input, sheet Input cepat, Semua modul grup Input, dan baris Perlu perhatian yang memang menuntut input. |
| P4 | **Beranda satu fokus per role.** Satu blok hero menjawab "apa tugas/keadaan utama saya hari ini"; sisanya sekunder dan lebih kecil. Perlu perhatian di Beranda hanya **satu baris ringkasan** yang menaut ke halaman notifikasi. | Daftar antrean penuh hanya ada di satu tempat: `#peringatan`. Lonceng dan baris Beranda sama-sama menuju ke sana. |
| P5 | **Notifikasi satu pintu.** Ketuk lonceng = buka `#peringatan` (bukan popover daftar). Popover lonceng yang menduplikasi daftar dihapus, sekaligus menutup cacat chevron dialog. | Tiga salinan daftar (kartu Beranda, popover lonceng, halaman) menjadi satu halaman. |
| P6 | **Navigasi mencerminkan pemisahan.** Navigasi bawah 5 tujuan tetap; sorotan mengikuti induk rute yang jujur (halaman di luar 5 tujuan menyorot Lainnya, bukan Monitoring). Semua modul berkelompok menurut tugas (Pantau/Input/Riwayat/Laporan/Sistem), tiap baris ikon khas + keterangan singkat. | Di Stok yang tersorot Lainnya; di Input POC yang tersorot Input; dst. (tabel §7). |
| P7 | **Konteks form bukan monitoring.** Satu baris konteks di dalam form (pembacaan terakhir terkunci, POC hari ini sudah tercatat, stok tersedia material terpilih) boleh dan perlu; kartu ringkasan/riwayat di halaman form tidak. | Halaman Input ramping: konteks sebaris + field + bilah aksi. |

## 2. Peta rute final

Slug lama dipertahankan bila tugasnya sudah benar (deep-link notifikasi dan
bookmark tidak putus); halaman yang merangkap dipecah; alias lama diarahkan
dengan `replaceState` agar tombol Kembali tidak terjebak redirect.

### 2.1 Rute final

| Rute | Judul | Jenis | Isi (satu tugas) | Role melihat |
|---|---|---|---|---|
| `#beranda` | Beranda | Ringkasan | Sapaan, baris Perlu perhatian, hero fokus per role, sekunder per role (§3) | Semua |
| `#peringatan` | Perlu perhatian | Antrean | Daftar penuh berkelompok Bahaya/Pengingat (§4) | Semua (isi tersaring per role, tidak berubah) |
| `#monitoring-utility` | Monitoring Utility | Pantau (baca) | Meter hari ini, batas, kebasian, tren 7 hari per meter terpilih | Semua |
| `#monitoring-sparepart` | Monitoring Sparepart | Pantau (baca) | Ringkasan stok sebaris, stok habis/menipis teratas, tautan ke Stok terfilter | Semua |
| `#utility-input` | Input Utility | Input | Form 5 meter, 4 seksi (Listrik/Air/Gas/Solar) | Form: canInput; selainnya kartu terkunci + jalan keluar |
| `#poc` | Input POC | Input | Form POC saja + konteks sebaris (§5.2) | Form: canInput; selainnya kartu terkunci |
| `#sparepart-pakai` | Pemakaian Sparepart | Input | Form permintaan pemakaian saja | Form: canIssue; selainnya kartu terkunci |
| `#sparepart-input` | Barang Masuk | Input | Form barang masuk saja | Hanya Admin Sparepart; selainnya kartu terkunci |
| `#sparepart-penyesuaian` *(baru)* | Penyesuaian Stok | Input | Form penyesuaian/opname saja | Hanya Admin Sparepart; selainnya kartu terkunci |
| `#sparepart` | Stok Sparepart | Pantau (baca) | Daftar material bisa dipindai: ringkasan sebaris, filter, cari (§6.1) | Semua |
| `#utility-riwayat` | Riwayat Utility | Riwayat | Pembacaan tercatat, cari, koreksi | Semua (koreksi sesuai izin lama) |
| `#poc-riwayat` *(baru)* | Riwayat POC | Riwayat | POC tercatat, koreksi | Semua (koreksi sesuai izin lama) |
| `#sparepart-riwayat` | Riwayat Pemakaian | Riwayat + antrean persetujuan | Filter status, cari, setujui/tolak untuk yang berhak | Semua |
| `#riwayat-barang-masuk` *(baru)* | Riwayat Barang Masuk | Riwayat | Barang masuk tercatat | Admin Sparepart (sama seperti sekarang: riwayat ini hanya tampil untuknya) |
| `#kalibrasi` | Kalibrasi | Pantau (baca) | Jadwal terlambat/jatuh tempo dulu, lalu daftar alat; filter status | Semua |
| `#laporan` | Laporan | Laporan | Ringkasan hierarki + unduh sekunder (§6.3) | Semua (blok ringkasan manajemen tetap hanya SPV/Shift Leader/Management/Administrator seperti sekarang) |
| `#laporan-utility` *(baru)* | Laporan Utility | Laporan | Biaya per hari, grafik interaktif, tabel utuh, laporan per tanggal | Semua |
| `#laporan-poc` *(baru)* | Laporan POC | Laporan | POC 14 hari + rasio biaya, hierarki sama | Semua |
| `#laporan-sparepart` *(baru)* | Laporan Sparepart | Laporan | Disetujui/menunggu/stok ringkas, pemakaian terakhir | Semua |
| `#pengguna` | Pengguna | Sistem (baca) | Daftar pengguna + cari saja | Administrator |
| `#pengguna-baru` *(baru)* | Buat Akun | Sistem (input) | Form buat akun saja | Administrator |
| `#pengguna-impor` *(baru)* | Impor Daftar NIK | Sistem (input) | Template + unggah NIK saja | Administrator |
| `#import` | Impor Data | Sistem (input) | Satu form impor berjenis + pratinjau (tetap satu tugas) | Administrator |
| `#pengaturan` | Pengaturan | Sistem (indeks) | Daftar 3 pengaturan + keadaan ringkas tiap satu | Administrator |
| `#pengaturan-meter` *(baru)* | Angka Awal Meter | Sistem (input) | Form angka awal saja | Administrator |
| `#pengaturan-anggaran` *(baru)* | Anggaran Sparepart | Sistem (input) | Form anggaran saja | Administrator |
| `#pengaturan-tarif` *(baru)* | Tarif Meter | Sistem (input) | Form tarif saja | Administrator |
| `#tidak-ditemukan` | Halaman tidak ditemukan | — | Pesan + Kembali ke Beranda + Buka Semua modul | Semua |

Catatan pemecahan yang disengaja:

- `#poc` sekarang merangkap ringkasan + form + riwayat (`main.go:2300`);
  ringkasan pindah ke Beranda/Laporan POC, riwayat ke `#poc-riwayat`,
  `#poc` menjadi Input POC murni. Slug dipertahankan agar target notifikasi
  `poc` dan Input cepat tidak berubah.
- `#sparepart-input` sekarang menumpuk Barang masuk + Penyesuaian + Riwayat
  barang masuk (`main.go:2333`); ketiganya jadi tiga halaman. Input cepat
  Admin Sparepart menaut langsung ke halaman masing-masing, tanpa
  `scrollIntoView`+fokus ke form kedua.
- `#pengguna` (daftar+buat+impor NIK) dan `#pengaturan` (3 form) dipecah
  dengan prinsip yang sama (P1); ini halaman Administrator, risiko rendah,
  dan menutup pola "form ditumpuk" yang dikritik di Input Stok.
- Kalibrasi tetap satu halaman: jadwal dan daftar alat sama-sama baca,
  domain sama; yang diubah hanya urutan (yang terlambat/jatuh tempo di
  atas, daftar alat di bawah) dan filter tetap filter.

### 2.2 Alias rute lama (wajib, diuji)

| Alamat lama | Tujuan final | Catatan |
|---|---|---|
| `#monitoring` | `#monitoring-utility` | `replaceState` |
| `#monitoring?tab=sparepart` | `#monitoring-sparepart` | parameter tab diterjemahkan, lalu dibuang |
| `#monitoring?tab=utility` | `#monitoring-utility` | idem |
| `#utility` | `#monitoring-utility` | alias lama yang sudah ada (`main.go:3190`) dipertahankan |
| `#laporan?tab=utility/poc/sparepart` | `#laporan-utility` / `#laporan-poc` / `#laporan-sparepart` | `periode/tanggal/bulan` diteruskan ke `#laporan` bila tab ringkasan |
| `#sparepart-input` (tautan lama bermaksud penyesuaian) | tetap Barang Masuk | tidak ada penanda lama untuk penyesuaian selain scroll; tidak ditebak |
| Rute tak dikenal | `#tidak-ditemukan` | perilaku sekarang dipertahankan, alamat yang salah ditampilkan terpotong aman |

### 2.3 State di URL (filter, bukan tab)

- `#beranda?periode=hari|minggu|bulan` — periode blok utility sekunder
  (hanya role yang bloknya tampil).
- `#sparepart?filter=semua|habis|menipis&q=…` — filter + kata kunci;
  `q` tidak lagi dihapus diam-diam sesudah render (perilaku sekarang
  menghapusnya; deep-link pencarian harus bisa dibagikan/di-refresh).
- `#sparepart-riwayat?status=semua|menunggu|disetujui|ditolak`,
  `#kalibrasi?filter=semua|terlambat|jatuh-tempo`,
  `#utility-input?tanggal=…`, `#poc?tanggal=…`,
  `#laporan?periode=harian|bulanan&tanggal=…|bulan=…` — semua seperti
  sekarang, validasi parameter yang sama.
- `#laporan-utility?tanggal=…` — hari terpilih pada grafik/tabel;
  ketuk batang memperbarui URL (`pushState` hanya saat ketuk selesai,
  bukan tiap geser).
- Parameter tidak dikenal/nilai tidak sah dibuang seperti sekarang
  (`validParams`), tanpa mengosongkan halaman.

## 3. Beranda: satu fokus per role

Kerangka sama untuk semua role, isi fokus berbeda. Urutan vertikal mobile:

1. Sapaan + tanggal + pill keadaan (Operasional/Belum lengkap, definisi
   sama).
2. **Baris Perlu perhatian satu baris** (§4.1) — tipis, bukan kartu daftar.
3. **Hero fokus role** — blok terbesar di layar, satu angka/keadaan utama
   + satu aksi utama (bila role punya aksi).
4. Sekunder role — maksimal dua blok ringkas; tidak ada lagi baris 4 KPI
   seragam + 4 sub-kartu + donut yang semua berbobot sama.
5. Tidak ada hamburger di topbar (navigasi bawah + Lainnya sudah cukup);
   topbar: logo/ESS Plant Banjarmasin, cari, lonceng berbadge, avatar.

| Role | Hero fokus (satu hal) | Aksi utama hero | Sekunder (maks 2 blok) | Sengaja TIDAK tampil di Beranda role ini |
|---|---|---|---|---|
| **Operator** | Kelengkapan input hari ini: `n/5 meter` + keadaan POC (terisi/belum/terlambat), yang belum disebut namanya | Tombol ke input yang belum lengkap (Input Utility, atau Input POC bila utility lengkap) | (a) Utility hari ini ringkas 4 jenis, ketuk → Monitoring Utility; (b) POC hari ini sebaris bila sudah terisi | Biaya utility, biaya/donut sparepart, nilai stok. Operator tidak melihat biaya perusahaan di Beranda (akses Laporan tidak berubah). |
| **Shift Leader** | Kelengkapan input hari ini (meter + POC) sebagai penanggung shift, termasuk yang terlambat | Input yang belum lengkap; tautan sekunder Monitoring Utility | (a) Utility hari ini ringkas + POC pcs; (b) biaya utility hari ini satu angka ringkas → Laporan | Donut biaya sparepart besar; daftar antrean penuh |
| **SPV** | Keadaan plant hari ini: biaya utility hari ini angka besar + kelengkapan `n/5 meter`, POC; perbandingan periode sama bulan lalu (delta overview yang sudah ada) | Lihat Laporan (bukan input; input tetap lewat tombol tengah) | (a) Utility per jenis ringkas; (b) sparepart bulan ini ringkas: disetujui Rp… · menunggu n → Riwayat Pemakaian | Donut 100% + legenda + paragraf; 8 tile seragam |
| **Admin Sparepart** | Antrean persetujuan: `n pemakaian menunggu` + nilai + tertua, Gudang 4000. Bila antrean kosong, hero berganti keadaan stok: `n material stok habis` | Buka antrean (`#sparepart-riwayat?status=menunggu`); bila kosong: Barang Masuk | (a) Stok sebaris: habis/menipis/nilai → Stok; (b) barang masuk terakhir maks 3 baris → Riwayat Barang Masuk | Blok utility, KPI utility/biaya/POC. Admin Sparepart memang tidak menerima notifikasi input utility; Berandanya tidak lagi berpura-pura sebaliknya. |
| **Management** | Biaya per 1.000 pcs (angka utama) + biaya utility bulan ini dan delta periode sama; bila rasio belum bisa dihitung, hero adalah biaya utility bulan ini + sebab rasio kosong sebaris | Lihat Laporan | (a) POC bulan ini + hari ini; (b) sparepart disetujui vs anggaran ringkas (angka + satu baris konteks, tanpa donut raksasa) + nilai stok sebaris | Tombol Input (role ini tidak menginput; lihat §7.1), daftar antrean penuh |
| **Administrator** | Kesehatan data & akun: input terlambat n (dari antrean yang sama), akun aktif/total, perubahan terakhir dari Catatan perubahan | Buka Pengguna; tautan sekunder Pengaturan | (a) Keadaan plant ringkas seperti SPV (biaya utility hari ini, kelengkapan meter, POC); (b) sparepart menunggu sebaris | Donut besar; tile seragam |

Aturan hero semua role:

- Angka hero adalah angka yang sudah ada; bila data belum ada, hero
  menampilkan keadaan kosong yang anggun dan jujur (mis. `—` besar +
  "Belum ada pembacaan hari ini, terakhir 10 Des (3 hari lalu)") — bukan
  kartu setengah kosong berulang. Kebasian tetap terlihat persis seperti
  sekarang.
- Kartu Biaya sparepart lama (donut + legenda + paragraf + sparkline,
  `renderCost`) **dihapus dari Beranda semua role**. Isinya yang sah
  (disetujui bulan ini, menunggu, anggaran belum diatur/lewat anggaran)
  tampil sebagai angka ringkas di sekunder SPV/Management/Administrator
  dan utuh di Laporan Sparepart. Persen ring yang bukan pemakaian anggaran
  tidak lagi ditampilkan sebagai elemen terbesar layar.
- Blok utility sekunder: jenis yang datanya terlambat tampil sebagai baris
  ringkas "Gas LPG — Terlambat, terakhir 10 Des", bukan sub-kartu kosong
  sebesar yang terisi. Periode Hari/Minggu/Bulan tetap filter blok ini.
- Tidak ada KPI `—` yang memakan tempat: indikator tanpa data digabung ke
  hero/sekunder sebagai keterangan, bukan tile kosong.

## 4. Perlu perhatian: satu baris di Beranda, satu halaman penuh

### 4.1 Baris ringkasan Beranda (satu baris, menaut ke notifikasi)

- Bentuk: satu baris ketuk penuh (target ≥48px), ikon status, teks satu
  baris terpotong rapi, chevron ukuran tetap di kanan. Contoh isi dari
  kelompok antrean yang sama, urut prioritas yang sama:
  `1.000 item perlu perhatian · 6 input terlambat · 8 kalibrasi terlambat ›`
  Maksimal total + dua kelompok teratas; sisanya tidak disebut di Beranda.
  Kelompok stok habis yang sangat besar tidak lagi menenggelamkan baris ini
  karena hanya total + dua kelompok teratas yang tampil, dan urutan
  prioritas antrean tidak berubah.
- Ketuk baris **atau** lonceng → `#peringatan`. Keduanya pintu ke halaman
  yang sama; tidak ada popover daftar, tidak ada kartu daftar di Beranda.
- Keadaan kosong: baris tenang `Semua tercatat. Tidak ada yang menunggu
  tindakan.` tanpa chevron menonjol, badge lonceng hilang (total 0).
- Teks baris adalah satu `<button>`/tautan dengan `aria-label` lengkap
  (total + kelompok), bukan teks membungkus tiga baris sempit; chevron
  tidak boleh membesar (cacat layout lama ditutup di level IA: baris ini
  tidak memakai struktur baris antrean).

### 4.2 Halaman `#peringatan`

- Judul + total persis (`1.000 item menunggu tindakan`), lalu dua kelompok
  visual: **Perlu tindakan** (prioritas antrean p0–p1: input terlambat,
  kalibrasi terlambat, persetujuan menunggu, stok habis) dan **Pengingat**
  (p2–p3: belum diisi hari ini, kalibrasi jatuh tempo, stok menipis).
  Pengelompokan hanya visual; urutan dan isi kelompok tidak berubah.
- Tiap baris: ikon khas kelompok, judul, meta satu-dua baris, chip status
  semantik, chevron tetap. Ketuk baris → tujuan yang sama seperti sekarang
  (input terlambat → `#utility-input?tanggal=<terakhir lengkap>` atau
  `#poc`; kalibrasi → `#kalibrasi?filter=…`; persetujuan →
  `#sparepart-riwayat?status=menunggu`; stok → `#sparepart?filter=…`).
- Kode alat kalibrasi tidak lagi mendominasi baris: tampil maks 3 kode +
  `+N kode lain`, rincian lengkap di halaman Kalibrasi terfilter.
- Kosong: pesan semua tercatat + tombol Kembali ke Beranda (seperti
  sekarang).

## 5. Input: halaman kerja khusus per jenis

Pintu utama: tombol tengah **Input** → sheet Input cepat berisi hanya
tindakan yang boleh dilakukan role itu, urut tugas tersering, tiap baris
ikon khas + judul + keterangan singkat. Sheet tidak berisi tautan pantau
untuk role yang bisa input; untuk Management sheet ini tidak ada (§7.1).

| Role | Isi Input cepat (urut) |
|---|---|
| Operator / Shift Leader / SPV | Input Utility · Input POC · Pemakaian Sparepart |
| Admin Sparepart | Barang Masuk · Penyesuaian Stok · Pemakaian Sparepart · Pemakaian Menunggu Persetujuan (dengan jumlah menunggu; ini antrean kerja, bukan input data) |
| Administrator | Input Utility · Input POC · Pemakaian Sparepart (barang masuk/penyesuaian tetap khusus Admin Sparepart, tidak ditawarkan) |
| Management | — (tidak ada tombol Input) |

Aturan semua halaman Input:

- Satu form, satu tugas, tanpa subnav tab, tanpa kartu ringkasan/riwayat.
  Satu tautan konteks boleh ada di bawah form (mis. "Koreksi lewat Riwayat
  Utility" → `#utility-riwayat`).
- Bilah aksi simpan sticky tepat di atas navigasi bawah dengan
  `env(safe-area-inset-bottom)`; konten punya padding bawah sebesar
  nav + bilah aksi sehingga field terbawah tidak pernah tertutup tombol
  Input melayang maupun bilah simpan. Diuji di 360px dengan keyboard
  terbuka sebisa emulator.
- Label selalu terlihat, `inputmode` benar, placeholder contoh nyata dan
  tidak menyerupai nilai (`Contoh: 10`, bukan `0` yang terlihat seperti
  isi). Field terkunci (satuan) tetap berkomunikasi visual + `aria-label`.
- Error inline di field + ringkasan pesan `aria-live`, fokus pindah ke
  field salah pertama; tombol simpan tidak dinonaktifkan tanpa alasan
  tertulis (pola sekarang dipertahankan).
- Sukses: pesan hasil yang menyebut angka tersimpan + dua jalan keluar
  jelas (Kembali ke Beranda / Input lagi atau Lihat riwayat). Tidak
  otomatis berpindah halaman tanpa konfirmasi terlihat.
- Role tanpa izin yang membuka URL langsung: kartu terkunci yang menyebut
  role yang berhak + tombol jalan keluar ke halaman baca terkait (pola
  sekarang), form tidak dirender setengah.

### 5.1 Input Utility (`#utility-input`)

- Tanggal + waktu (WITA otomatis) di atas, lalu 4 seksi Listrik (WBP+LWBP),
  Air, Gas, Solar. Field, satuan, faktor ×1.000, dan hitungan pratinjau
  tidak berubah.
- Redaksi konteks diperbaiki dari sudut operator. Yang sudah tercatat pada
  tanggal terpilih: **"Pembacaan terakhir 4 Des: 463,09 kWh (terkunci,
  koreksi lewat Riwayat Utility)"** menggantikan "Sudah tercatat 4 Des
  2026: … — koreksi lewat riwayat" (`main.go:4164`). Pembacaan sebelumnya
  untuk tanggal baru: "Pembacaan sebelumnya 12 Des: …; angka tidak boleh
  lebih kecil."
- Chip keadaan seksi jujur: `Belum diisi` / `Sebagian` / `Lengkap tercatat`
  (semua meter seksi sudah terkunci tercatat) / `Siap disimpan` (semua
  terisi di form) / `Perlu dicek` (angka mundur/tidak terbaca). Chip
  "Lengkap" tidak boleh tampil saat field kosong dan yang tampil konsumsi
  lama.
- Duplikat tanggal: meter yang sudah tercatat field-nya terkunci dengan
  konteks di atas; bila semua terkunci, simpan nonaktif **dengan alasan
  tertulis** dan tautan Riwayat Utility.

### 5.2 Input POC (`#poc`)

- Form saja: tanggal, hasil produksi pcs, berat per pcs (boleh kosong),
  petunjuk hitungan ton yang sudah ada.
- Konteks sebaris bila tanggal terpilih sudah tercatat: "POC 13 Des sudah
  tercatat 12.500 pcs (terkunci, koreksi lewat Riwayat POC)" dan form
  terkunci untuk tanggal itu, mengikuti aturan duplikat yang berlaku.
- Riwayat + koreksi pindah ke `#poc-riwayat`; ringkasan hasil produksi
  pindah ke Beranda/Laporan POC.

### 5.3 Pemakaian Sparepart (`#sparepart-pakai`)

- Form permintaan saja; pencarian material, peringatan stok
  habis/menipis/defisit dan jalan keluar per role seperti sekarang.
- Field "Alasan persetujuan khusus" hanya muncul (progressive disclosure)
  bila jumlah melebihi stok tersedia; sebelum itu tidak memakan layar dan
  tidak membingungkan. Aturan wajib ≥10 karakter tidak berubah.

### 5.4 Barang Masuk & Penyesuaian Stok (dua halaman)

- `#sparepart-input` hanya Barang Masuk; `#sparepart-penyesuaian` hanya
  Penyesuaian. Judul halaman menyebut tugasnya, tidak ada form kedua di
  bawah lipatan.
- Riwayat barang masuk pindah ke `#riwayat-barang-masuk`.
- Placeholder jumlah contoh nyata; pratinjau "stok menjadi …" tetap.

## 6. Pantau, Stok, Laporan

### 6.1 Monitoring (hanya baca) dan Stok

**Monitoring Utility** (`#monitoring-utility`): meter hari ini (nilai,
batas harian, status terlambat/belum diisi/lewat batas, kebasian
"Data terakhir …"), ketuk meter memilih tren 7 hari meter itu. Tanpa tab,
tanpa subnav, tanpa form, tanpa tombol input. Chip status yang sama di
semua meter diringkas di kepala daftar ("5 meter terlambat, terakhir
lengkap 10 Des") dan chip per baris hanya tampil bila status baris itu
berbeda dari ringkasan kepala. Meter tanpa data hari ini tampil sebagai
baris ringkas jujur, bukan kartu setengah kosong. Satu tautan baca di
bawah: Riwayat Utility.

**Monitoring Sparepart** (`#monitoring-sparepart`): ringkasan stok satu
baris, daftar stok habis/menipis teratas (maks 12 seperti sekarang),
tautan "Lihat semua stok habis" → `#sparepart?filter=habis`. Tanpa
affordance input/pemakaian. Bila tidak ada yang habis/menipis: keadaan
kosong tenang satu baris.

**Stok Sparepart** (`#sparepart`): halaman daftar yang bisa dipindai.

- Ringkasan **satu baris**: `982 material · 982 stok habis · 0 menipis ·
  nilai stok Rp0` (+ keterangan harga belum ditetapkan hanya bila relevan,
  satu kali di ringkasan, bukan per baris). Kartu ringkasan 2×2 dihapus.
- Filter Semua/Stok habis/Stok menipis (filter dataset sama, di URL) +
  pencarian ternormalisasi yang sudah ada.
- Baris material ringkas: nama tampil, kode, `tersedia n satuan` di kanan
  dengan angka tabular. Chip status per baris **hanya** bila informatif:
  defisit, stok awal belum ditetapkan, atau menipis saat filter Semua.
  Pada filter Stok habis tidak ada chip "Stok habis" berulang; status
  sudah dinyatakan ringkasan + filter aktif. Harga satuan tampil kecil
  hanya bila valid; "Harga satuan belum ditetapkan" tidak diulang per
  baris.
- Daftar panjang: tampil 100 pertama + keterangan persempit pencarian
  seperti sekarang, dengan `content-visibility` per baris agar gulir
  tetap ringan; jumlah hasil selalu disebut.
- Tanpa tombol Pemakaian/Input Stok di halaman ini (P3). Pemakaian lewat
  Input cepat; barang masuk lewat Input cepat Admin Sparepart.

**Pemakaian & Riwayat halaman sendiri**: Pemakaian = form (§5.3);
Riwayat Pemakaian = daftar + filter status + cari + persetujuan bagi yang
berhak; Riwayat Utility/POC/Barang Masuk masing-masing halaman sendiri.
Tidak ada tab Stok/Pemakaian/Riwayat bertumpuk di halaman mana pun.

### 6.2 Kalibrasi

Tetap baca: filter Semua/Terlambat/Jatuh tempo, kelompok terlambat dan
jatuh tempo di atas dengan kode alat yang bisa dipindai (kode + nama +
lokasi per baris, bukan daftar kode mentah membungkus), daftar alat di
bawah. Tanpa form; kalibrasi eksternal tetap lewat PR/Purchasing di luar
ESS seperti keputusan owner.

### 6.3 Laporan berhierarki (4 halaman, bukan 4 tab)

Kerangka tiap halaman laporan: **angka utama besar → perbandingan →
grafik interaktif → tabel utuh → unduh sekunder**. Delapan kartu seragam
dihapus; tile hanya untuk angka sekunder dan bobotnya di bawah angka utama.

- **`#laporan` (Ringkasan)**: angka utama biaya utility bulan ini (atau
  hari ini untuk role tanpa ringkasan manajemen: ringkasan 7 hari yang
  sudah ada, dengan hierarki yang sama), delta periode sama, tiga angka
  sekunder (POC, biaya per 1.000 pcs, sparepart disetujui), grafik biaya
  utility 14 hari interaktif, tabel meter ringkas, lalu blok Unduh
  (Harian/Bulanan + Excel utama, CSV/PDF/Cetak sekunder) di paling bawah
  sebagai aksi sekunder. Tautan ke tiga laporan bagian di bawah angka
  utama sebagai baris navigasi berketerangan, bukan tab.
- **`#laporan-utility`**: angka utama biaya hari terpilih/bulan berjalan,
  grafik batang 14 hari yang bisa diketuk per hari (detail hari terpilih
  tampil di bawah grafik: tanggal, biaya, meter lengkap n/5, POC hari
  itu), tabel biaya per hari utuh tanpa geser horizontal di 360px (kolom
  diringkas, angka tabular, baris hari kosong bertuliskan "Belum diisi"),
  laporan per tanggal sebagai pemilih tanggal yang mengisi detail yang
  sama (bukan form kedua yang menumpuk).
- **`#laporan-poc`**: angka utama POC bulan ini, grafik/tabel 14 hari
  (POC, biaya utility, Rp/1.000 pcs) dengan sebab `—` dijelaskan satu
  baris seperti sekarang.
- **`#laporan-sparepart`**: angka utama disetujui bulan ini + keadaan
  anggaran satu baris, sekunder menunggu/stok habis/nilai stok, pemakaian
  terakhir, tautan Riwayat Pemakaian.
- Grafik: batang hari ini beraksen kuning tipis Sari Roti, hari kosong
  pola putus + label "Belum diisi" (bukan kotak putus kecil tanpa arti),
  label rata-rata tidak bertabrakan dengan batang, target ketuk batang
  diperluas, bisa digeser/diketuk dan dioperasikan keyboard (panah),
  `aria-label` grafik menyebut total, hari tertinggi, dan hari kosong.
  Angka grafik sama persis dengan tabel di bawahnya.
- Unduh hanya di `#laporan`; halaman bagian tidak menduplikasi empat
  tombol unduh. Nama berkas dan isi ekspor tidak berubah.

## 7. Navigasi

### 7.1 Navigasi bawah (mobile)

Lima slot tetap untuk role yang bisa input:
**Beranda · Monitoring · [Input] · Laporan · Lainnya**.
Tombol tengah Input membuka sheet Input cepat (§5); saat berada di halaman
Input, tombol tengah tersorot sebagai induk.

**Management** (tidak menginput): lima slot rata tanpa tombol tengah
melayang — **Beranda · Monitoring · Laporan · Stok · Lainnya** — agar tidak
ada tombol Input yang berujung sheet kosong "Peran Anda tidak menginput
data". Ini satu-satunya perbedaan struktur navigasi bawah antar-role;
urutan Beranda/Monitoring/Laporan/Lainnya dipertahankan sebisa mungkin.

Induk sorotan per rute (memperbaiki sorotan salah di Stok):

| Rute | Sorotan bawah |
|---|---|
| `beranda` | Beranda |
| `monitoring-utility`, `monitoring-sparepart` | Monitoring |
| `utility-input`, `poc`, `sparepart-pakai`, `sparepart-input`, `sparepart-penyesuaian` | Input (Management: tidak ada; rute ini terkunci untuknya) |
| `laporan`, `laporan-utility`, `laporan-poc`, `laporan-sparepart` | Laporan |
| `sparepart` | Lainnya (Management: Stok) |
| `peringatan`, `utility-riwayat`, `poc-riwayat`, `sparepart-riwayat`, `riwayat-barang-masuk`, `kalibrasi`, `pengguna*`, `import`, `pengaturan*`, `audit`, `tidak-ditemukan` | Lainnya |

`aria-current="page"` hanya pada induk tersorot; label tidak terpotong di
360px; safe-area bawah dihormati.

### 7.2 Semua modul (sheet Lainnya) dan sidebar desktop

Kelompok menurut tugas, sama di sheet mobile dan sidebar desktop
(sidebar bukan IA kedua). Tiap baris: ikon khas yang tidak berulang antar
modul, nama, keterangan singkat satu baris, chevron; baris aktif tersorot;
tinggi baris ramping (target tetap ≥48px) tanpa ruang kosong besar di
kanan. Sheet menutup layar dengan benar (tidak ada Beranda mengintip
terpotong di atas), bisa ditutup Esc/ketuk latar, fokus kembali ke pemicu.

| Kelompok | Baris (nama — keterangan singkat) | Tampil untuk |
|---|---|---|
| Ringkasan | Beranda — keadaan & tugas hari ini · Perlu perhatian — yang menunggu tindakan (badge total) | Semua |
| Pantau | Monitoring Utility — meter & tren hari ini · Monitoring Sparepart — stok habis/menipis · Stok Sparepart — daftar material Gudang 4000 · Kalibrasi — jadwal & daftar alat | Semua |
| Input | Input Utility — angka meter hari ini · Input POC — hasil produksi pcs · Pemakaian Sparepart — permintaan Gudang 4000 · Barang Masuk — tambah stok · Penyesuaian Stok — samakan hasil opname | Sesuai izin §0.3 (Barang Masuk/Penyesuaian hanya Admin Sparepart; grup Input tidak tampil untuk Management) |
| Riwayat | Riwayat Utility · Riwayat Pemakaian · Riwayat POC · Riwayat Barang Masuk (Admin Sparepart) | Semua kecuali yang disebut |
| Laporan | Laporan — ringkasan & unduh · Laporan Utility · Laporan POC · Laporan Sparepart | Semua |
| Sistem | Pengguna · Buat Akun · Impor Daftar NIK · Impor Data · Pengaturan · Catatan Perubahan | Administrator |
| Akun | Profil (nama/role/tema/versi, popover seperti sekarang) · Keluar (bobot visual dibedakan dari Ubah kata sandi) | Semua |

Ikon wajib unik per modul: Stok ≠ Pemakaian (kubus vs kubus terbuka sudah
beda, pertahankan), Riwayat Utility ≠ Riwayat Pemakaian ≠ Riwayat POC ≠
Riwayat Barang Masuk (sekarang dua Riwayat berikon jam sama — dibedakan,
mis. gauge-history, clipboard-history, factory-history, package-history
dari set ikon yang sama). Pencarian global tetap ada di topbar dan hasil
modulnya mengikuti peta rute baru.

Desktop: sidebar memuat kelompok yang sama + tombol Input cepat di atas
(untuk role yang bisa input); tidak ada menu desktop yang tidak ada di
mobile atau sebaliknya, selain kerangka sidebar itu sendiri.

## 8. Alur ketukan operator (bukti quick action tidak percuma)

Dihitung dari Beranda, mobile, tanpa pencarian:

| Tugas operator | Alur | Ketuk sampai form/daftar |
|---|---|---|
| Input utility hari ini | Beranda → Input (tengah) → Input Utility | **2** |
| Input POC | Beranda → Input → Input POC | **2** |
| Minta pemakaian sparepart | Beranda → Input → Pemakaian Sparepart | **2** |
| Tindak input terlambat | Baris Perlu perhatian → baris "input terlambat" → Input Utility tanggal terisi | **2** |
| Lihat keadaan meter | Beranda → Monitoring (atau blok utility sekunder) | **1** |
| Cek stok material | Lainnya → Stok Sparepart → cari; atau Cari global → material | **2** |
| Koreksi angka salah | Lainnya → Riwayat Utility → Koreksi pada baris | **2** |
| Admin Sparepart setujui pemakaian | Hero Beranda antrean → Setujui pada baris (konfirmasi tetap) | **2** |
| Admin Sparepart barang masuk | Input → Barang Masuk | **2** |
| Management lihat laporan | Beranda → Laporan | **1** |

Tidak ada alur yang melewati halaman pantau untuk mencapai form, dan tidak
ada form yang hanya bisa dicapai lewat tab di halaman pantau.

## 9. State kosong, error, dan terkunci (semua layar)

| State | Perilaku wajib |
|---|---|
| Memuat | Skeleton seukuran isi akhir (tanpa lompatan layout/CLS); shell tidak menampilkan angka lama sebagai angka baru. |
| Kosong data (belum pernah ada) | Pesan mengajar satu-dua baris + jalan keluar relevan (mis. Riwayat kosong → tombol Input terkait bila role berhak; Stok kosong → keterangan material belum tercatat). Bukan kartu kosong besar. |
| Kosong karena filter | Menyebut filter aktif + tombol "Lihat semua" yang mengembalikan daftar dan fokus (pola sekarang). |
| Kosong karena pencarian | Menyebut kata kunci, saran ejaan/tanda hubung, tombol "Hapus pencarian" mengembalikan daftar + fokus ke field cari (pola sekarang, dipertahankan di semua pencarian). |
| Data basi/terlambat | Kejujuran sekarang dipertahankan persis: `—`, "Terakhir 10 Des, 3 hari lalu", chip Terlambat/Belum diisi, anggaran belum diatur. Tidak ada angka pengganti. |
| Error muat data | Pesan sebab yang bisa ditindaklanjuti + tombol Muat ulang di halaman itu; data lama yang masih tampil diberi tanda waktu muat terakhir, tidak disajikan sebagai segar. |
| Error validasi form | Inline di field, `aria-invalid` + `aria-describedby`, fokus ke salah pertama, nilai isian tidak hilang. |
| Terkunci role | Kartu terkunci menyebut role yang berhak + tombol ke halaman baca terkait; URL langsung tidak menampilkan form setengah. Rute Sistem non-Administrator → Beranda + pesan (perilaku sekarang). |
| Duplikat/terkunci tercatat | Konteks sebaris "… (terkunci, koreksi lewat Riwayat …)" + tautan riwayat; simpan nonaktif hanya dengan alasan tertulis. |
| Sukses simpan/setujui | Konfirmasi menyebut hasil angka + jalan keluar; antrean/badge/baris Perlu perhatian diperbarui dari sumber yang sama. |
| Aksi merusak/berdampak stok | Konfirmasi menyebut material, jumlah, dan akibat stok (pola sekarang untuk setujui/tolak/penyesuaian); tidak ada aksi destruktif sekali ketuk tanpa konfirmasi. |
| Rute tidak ditemukan | Pesan + alamat salah + Kembali ke Beranda + Buka Semua modul. |
| Gerak | Transisi hanya `transform/opacity`, menghormati `prefers-reduced-motion`; splash singkat + Lewati dipertahankan. |

## 10. Gerbang bukti fase implementasi (ditulis sekarang, dijalankan nanti)

1. Screenshot berdampingan sebelum/sesudah tiap layar utama di **360px dan
   540px**, terang dan gelap, plus desktop; screenshot layar penuh
   (full-height) untuk menilai isi di bawah lipatan, bukan hanya viewport.
2. Probe IA otomatis: (a) tidak ada form input data di rute pantau/riwayat/
   laporan; (b) tidak ada subnav tab antar-tugas; (c) sorotan navigasi
   bawah benar untuk semua rute §7.1; (d) alias lama §2.2 mendarat benar;
   (e) Beranda tiap role memuat hero role itu dan tidak memuat blok yang
   dilarang tabel §3; (f) daftar antrean penuh hanya di `#peringatan`.
3. Bukti logika tidak berubah pada data yang sama: angka kunci Beranda/
   Laporan sama, notifikasi per role 1000/994, validasi meter mundur dan
   POC negatif menolak, duplikat ditolak, kebasian tampil.
4. UI Finish Gate Reviewer menilai terhadap referensi Soft Industrial
   Premium dan menolak layar datar/generik; Reality Checker verdict
   independen. Spec ini dinilai dulu sebelum kode produksi disentuh.

## 11. Di luar spec ini

- Token visual final (palet biru-putih + aksen kuning/merah tipis Sari
  Roti, skala tipografi, radius/bayangan bertingkat, ikon khas final):
  fase visual, dengan syarat IA di sini sebagai kerangkanya. Aksen kuning
  = penanda hari ini/brand tipis; merah = bahaya/terlambat; keduanya
  semantik, bukan dekorasi acak.
- Copy data master (typo nama material/alat, `approved_by`, `ORS`):
  normalisasi tampilan yang sudah ada dipertahankan; koreksi data induk
  menunggu konfirmasi owner, tidak ditebak di redesign.
- Login: konteks Plant Banjarmasin di badan halaman dicatat sebagai
  temuan visual fase berikutnya; IA login tidak berubah.
- CM/PM/WO, MQTT/IoT, modul baru apa pun: HOLD/tidak dimasukkan.

## Lampiran: pemetaan skill → aturan → keputusan di spec ini

| Skill/role | Aturan spesifik yang dipakai | Keputusan yang dihasilkan | Bukti di dokumen |
|---|---|---|---|
| Role UX Architect (`design-ux-architect.md`) | "Create information architecture and content hierarchy specifications"; "clear, implementable specifications"; eliminasi decision fatigue developer | Peta rute final + alias + state URL + induk sorotan ditulis sebagai kontrak implementasi, bukan saran umum | §2, §7.1 |
| impeccable (mode **Operate**) | App UI/dashboard: "Scanability, consistency, native expectations, and the real usage scene outrank expression"; brief menang atas selera; redesign mempertahankan product truth & fungsi | Satu fokus per role, pantau/input pisah, angka & izin dikunci; tidak ada ekspresi visual yang mengorbankan tugas operator | §0, §1, §3 |
| web-design-guidelines (`references/command.md`) | "URL reflects state — filters, tabs, pagination in query params"; "Handle empty states"; `tabular-nums` untuk kolom angka; daftar >50 `content-visibility`; error inline + fokus salah pertama; `aria-live` untuk update async; safe-area inset; destructive action perlu konfirmasi | Filter di URL (§2.3), tabel state (§9), baris stok ringkas + content-visibility (§6.1), bilah aksi safe-area (§5), konfirmasi persetujuan (§9) | §2.3, §5, §6.1, §9 |
| design-mobile-apps (`designing.md`) | Skill ini adalah perkakas Sleek API, bukan aturan IA; yang dipakai hanya prinsip buktinya: user shot (viewport) vs review shot (`fullHeight`) untuk menilai isi bawah lipatan, dan style direction eksplisit sebelum menghasilkan layar | Gerbang bukti mewajibkan screenshot full-height 360/540 terang/gelap; Sleek API tidak dipakai (tidak ada kunci, tugasnya spec, bukan generate layar) | §10.1 |

## Rekonsiliasi gerbang K1–K15 (mengikat, 13 Des 2026)

Ruling `gerbang-spec.md` K1–K15 menang atas konflik antar-spec. Badge lonceng `99+` (K2) menggantikan §0.1 "tidak 99+"; total persis tetap di baris Beranda, judul `#peringatan`, probe. Redaksi koreksi tunggal "Koreksi di Riwayat Utility" (K7) menggantikan "koreksi lewat Riwayat…" di §5. §9 empty-state riwayat: TANPA tombol Input (K14, tanpa pengecualian). Slug Catatan Perubahan = `audit` (K11). Periode grafik=tabel per halaman laporan (K9).
Keputusan lain K1–K15 mengikuti teks ruling apa adanya; tidak ada dua
jawaban untuk satu layar.
