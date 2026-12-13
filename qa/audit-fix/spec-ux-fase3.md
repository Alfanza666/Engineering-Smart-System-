# ESS — Spec UX Fase 3: Navigasi Final, Antrean Tunggal, Alur per Role, M4 + L3

Peran: UX Architect ESS Fase 3. Tanggal: 13 Desember 2026 (WITA).
Lingkup: **spesifikasi saja** untuk integrator Fase 4. Dokumen ini tidak mengubah `main.go`.
Acuan: ESS v1.6.0 (`changelog.txt` baris 1–8), `qa/audit-fix/ux-copy-fase1.md` +
`ux-copy-fase2.md` (kamus istilah dan state Fase 1/2 tetap mengikat, tidak diulang di sini
kecuali yang diubah), dan `main.go` saat ini (8.054 baris; nomor baris = bukti lokasi
perilaku lama, bukan janji baris tetap sesudah edit).
Definisi M4 dan L3 di dokumen ini adalah definisi mandat koordinator Fase 3 (matriks
menandai L3 BLOCKED-DEFINISI dan M4 sebatas empty state pencarian; mandat ini
memperluasnya — koordinator wajib menyalin definisi §4E/§4F ke `matriks-temuan.md`
sebelum Hana menutup kedua ID itu).

Aturan tetap: CM/PM/WO **HOLD** (tidak ada menu, placeholder, atau copy untuknya);
data tidak diarang; rumus terverifikasi tidak disentuh; satu istilah satu benda;
tombol diawali kata kerja; tidak ada dead-end — setiap keadaan terblokir menawarkan
tindakan berikut yang bisa dilakukan peran itu, atau menyebut peran yang bisa.

## Format laporan owner — 7 poin

### 1. Tujuan
Satu peta navigasi final yang sama di semua permukaan, satu antrean "Perlu perhatian"
sebagai satu-satunya pintu urgensi di Beranda, alur input per role yang terhitung
ketukannya, dan state loading/kosong/error/permission tiap halaman tanpa dead-end.
Menutup M4 (pencarian kosong vs database kosong, autocomplete ternormalisasi
O-RING/ORING, peringatan stok 0, Riwayat Pemakaian bertanggal + status jujur tanpa
label ORS/impor, tab Input Stok non-Admin Sparepart tidak dead-end, nav aktif benar)
dan L3 (label Input utuh, tanpa bottom nav di login, splash tidak menahan, 404 hash,
state periode bertahan di URL saat Back/refresh). Semua dioperasikan satu tangan
jempol di 390px: target sentuh layak, nav tidak menutupi konten.

### 2. Temuan / akar masalah (dari `main.go` v1.6.0)
- **Antrean masih per-entitas dan tersaring dua kali.** `alertsData()` (baris 2793)
  membuat satu baris per alat/meter/permintaan/material; `berandaAlerts()` (2846)
  menyaringnya lagi ke 5 jenis dan memotong 4 baris. Kartu disembunyikan bila hasil
  saringan kosong (`card.hidden=!show.length`, 2858) walau masih ada permintaan
  menunggu/stok habis/belum diisi hari ini; chip kartu menampilkan total item
  (2860) yang tidak sama dengan baris yang terlihat. Posisi kartu di bawah KPI,
  Biaya Sparepart, dan Pemakaian Utility (1920, sesudah 1905–1919), bukan di bawah
  sapaan. Tidak ada penyaringan per role: Management dan Admin Sparepart melihat
  baris "belum diisi" yang tidak bisa mereka tindak. Stok menipis tidak masuk
  antrean; lewat-batas/perlu-dicek masuk (2812–2820) padahal Fase 1 §3.2
  mengeluarkannya. Ini akar "urgensi tersebar, hitungan beda-beda" yang belum tertutup.
- **Hitungan kedua masih hidup.** Badge sidebar Riwayat Pemakaian (2559) dan label
  "N menunggu" di sheet Semua modul (2523) menghitung persetujuan di luar antrean;
  KPI Pemakaian berlabel "antrean" (2878). Label sheet untuk `#peringatan` masih
  "Peringatan" (2481) sementara sidebar/lonceng "Perlu perhatian" (2473, 4020).
- **Pencarian kosong menyamar sebagai database kosong.** Riwayat Utility, Riwayat
  Pemakaian, dan Stok menampilkan pesan kosong-beneran yang sama walau penyebabnya
  kata kunci: "Belum ada angka meter utility." (3122), "Belum ada permintaan
  pemakaian." (3136), "Belum ada material tercatat." (3147) — tanpa kata kunci,
  tanpa tombol jalan keluar. Pencarian global hanya "Tidak ada hasil." (4034) dan
  hanya mencari modul `NAV+SIDE_EXTRA+ADMIN_NAV` (4031) — Input Utility, Stok,
  Pemakaian, Riwayat tidak ketemu; ketuk material membuka daftar stok tanpa
  saringan (4033). Pengguna (3624) dan audit (3848) sudah membedakan, tetapi tanpa
  kata kunci dan tanpa **Hapus pencarian**.
- **Autocomplete tidak ternormalisasi.** Combo material (4166) dan semua pencarian
  memakai `toLowerCase().indexOf(q)`: material "O-RING" tidak ketemu dengan ketikan
  "ORING", "o ring", atau "O.RING", dan sebaliknya. Chip stok combo berbunyi
  "Tersedia 0 Pcs" (4173) — angka nol tanpa kata peringatan; info sesudah pilih
  (2628) tidak menyebut stok habis sebelum operator mengisi jumlah.
- **Riwayat Pemakaian tanpa tanggal, label ORS bocor.** Baris riwayat (3133) tidak
  menampilkan `r.date` sama sekali; alasan impor "Riwayat pemakaian ORS" dan
  referensi "ORS" (5269) tampil apa adanya di meta. Urutan menurut `id` menurun
  (3132) membuat riwayat lama yang baru diimpor melompat ke atas. Pill status
  "Menunggu" yatim tanpa benda (2406). Pencarian riwayat tidak mencakup tanggal,
  kode material, peminta, atau status (3133).
- **Tab Input Stok dead-end untuk non-Admin Sparepart.** Subnav keempat layar
  sparepart + Monitoring tab Sparepart selalu menampilkan tombol Input Stok
  (2011, 2021, 2073, 2108, 1946) walau sidebar (2561) dan sheet (2484) sudah
  menyembunyikannya. Yang mengetuk mendarat di kartu terkunci tanpa satu pun tombol
  keluar (2022–2023). Administrator pun terkunci (`isSparepart()` saja, 2598) —
  benar menurut aturan owner (barang masuk hanya Admin Sparepart), tetapi tidak
  dijelaskan dan tanpa jalan keluar. Layar Pemakaian untuk Management lebih buruk:
  kartu form disembunyikan (2599) sehingga layar kosong hanya berisi subnav.
  Input Utility untuk Admin Sparepart/Management menampilkan form mati ter-disable
  (3283) — terbaca sebagai rusak, bukan sebagai batas peran.
- **Nav aktif tidak benar.** `markNav()` (2573) mengaktifkan induk DAN layar itu
  sendiri sekaligus di sidebar (dua `aria-current`), sementara POC, Kalibrasi,
  Perlu perhatian, Pengguna, Impor, Pengaturan, Catatan perubahan tidak mengaktifkan
  slot bottom nav mana pun — "Lainnya" tidak pernah aktif. Tombol Input/Lainnya
  tidak punya `aria-haspopup`/`aria-expanded`.
- **L3:** label "Input" di tombol tengah berisiko terpotong — lingkaran 48px +
  label ±15px = ±64px di dalam nav setinggi 56px dengan `margin-top:-10px`
  (1530–1536). Splash menahan login sampai 5,6 detik (1853) dengan `role="button"`
  yang membungkus tombol Lewati (1831, interaktif bersarang). Hash tak dikenal
  diam-diam diganti Beranda (2577) — tautan rusak terlihat seperti berhasil.
  State periode/tab/filter hidup hanya di variabel (`utilPeriod` 2758, `expPeriod`
  3956, tab Monitoring/Laporan 4329–4340): refresh mengembalikan Hari/Ringkasan,
  Back tidak mengembalikan periode, dan `go()` selalu `scrollTo(0,0)` (2587)
  sehingga Back dari detail kehilangan posisi daftar. Input cepat belum memuat
  Barang masuk untuk Admin Sparepart — handler `stockin` ada (2508) tetapi
  tombolnya tidak pernah dibuat (2499–2501), jadi pekerjaan utama Admin Sparepart
  justru paling jauh dari jempol.

### 3. Keputusan
1. **Satu fungsi antrean, berkelompok, satu hitungan.** `attentionQueue(role)`
   menggantikan `alertsData()+berandaAlerts()`. Satu kelompok = satu baris;
   jumlah item hidup di judul baris. **Badge lonceng, chip kartu, dan badge
   sidebar = jumlah item** (bukan jumlah baris), dilabeli "N item" di kartu —
   menyimpang sadar dari Fase 1 §A ("badge = baris") karena Gerbang 1 H2 sudah
   mengunci angka lonceng = jumlah item kalibrasi (`/api/notifications`
   count == items, changelog v1.5.0); mengubahnya memerahkan gerbang yang sudah
   lulus. Yang disatukan adalah sumbernya: Beranda, panel lonceng, halaman
   `#peringatan`, dan badge membaca array yang sama persis, terfilter role yang sama.
2. **Antrean selalu terlihat di Beranda**, tepat di bawah sapaan, di atas KPI.
   Kosong = satu baris tenang. Gagal muat ≠ kosong. Maksimal 4 baris kelompok +
   baris "+N kelompok lainnya". Lewat-batas/perlu-dicek keluar dari antrean
   (tetap di Monitoring/Riwayat sebagai penanda data, keputusan Fase 1 §3.2
   ditegakkan). KPI menjadi netral: angka tetap, tanpa kata "antrean", tanpa
   warna urgensi; badge hitungan kedua di sidebar/sheet dihapus.
3. **Peta navigasi final tidak menambah rute.** 16 layar existing + 1 layar 404
   (tidak masuk menu mana pun). Bottom nav 5 slot dipertahankan; setiap layar
   punya tepat satu slot induk aktif (§4A); sidebar tepat satu `aria-current`.
4. **Input cepat per role, bukan per kemampuan umum.** Admin Sparepart mendapat
   Barang masuk sebagai aksi pertama; Management mendapat penjelasan + jalan ke
   Monitoring/Laporan, bukan sheet kosong. Posisi tombol tengah tidak berpindah
   antar-role (memori otot jempol).
5. **Tab yang tidak boleh dipakai disembunyikan; deep-link tetap dijawab.**
   Input Stok hilang dari subnav non-Admin Sparepart; membuka `#sparepart-input`
   langsung menampilkan kartu terkunci **dengan tombol keluar**. Pola yang sama
   untuk Pemakaian (Management) dan Input Utility (Admin Sparepart/Management):
   kartu terkunci menyebut peran yang bisa + jalan keluar, bukan form mati/layar kosong.
6. **Pencarian dinormalisasi satu fungsi** untuk combo ×3, pencarian global, stok,
   kedua riwayat, pengguna, audit: huruf kecil, tanda hubung/titik/garis bawah/
   garis miring/spasi dibuang, token di-AND-kan. "ORING", "O-RING", "o ring"
   menemukan material yang sama. Empty state membedakan tiga sebab: database
   kosong, filter kosong, kata kunci tidak ketemu (§4E).
7. **URL adalah state.** Hash membawa rute + parameter terdaftar (§4F): periode,
   tab, filter, status, tanggal. Perubahan oleh pengguna = `pushState` (Back
   mengembalikan periode sebelumnya); refresh/deep-link membaca parameter;
   parameter tidak sah dinormalisasi dengan `replaceState`, bukan 404. Kata kunci
   pencarian bebas **tidak** masuk URL (tidak perlu dibagikan, menghindari kata
   kunci basi saat Back).
8. **404 jujur, splash tidak menahan, label Input utuh** (§4F): hash tak dikenal
   menampilkan layar "Halaman tidak ditemukan" dengan hash dipertahankan; splash
   owner dipertahankan sebagai pembuka sekali per sesi tetapi tidak memblokir
   pemuatan data maupun ketukan pertama; geometri nav tengah dihitung agar label
   tidak terpotong di 320px sekalipun.

### 4. Spesifikasi

#### A. Peta navigasi final

**Bottom nav (mobile <1024px), 5 slot tetap:** Beranda · Monitoring ·
[Input, lingkaran tengah] · Laporan · Lainnya.
**Topbar:** menu (Semua modul) · logo ESS · Pencarian · lonceng Perlu perhatian
(badge = jumlah item antrean role itu) · avatar/profil (tema, ubah kata sandi, keluar).
**Sheet Input cepat** per role (§4C). **Sheet Semua modul** berkelompok persis
sidebar: Ringkasan (Beranda, Monitoring, Perlu perhatian, Laporan) · Utility
(Input Utility, Riwayat Utility) · Sparepart (Stok Sparepart, Input Stok*,
Pemakaian Sparepart, Riwayat Pemakaian) · Operasional (POC, Kalibrasi) ·
Sistem (Pengguna†, Pengaturan†, Impor data†, Catatan perubahan†) · Akun (Keluar).
\*Admin Sparepart saja. †Administrator saja. Label sheet `#peringatan` dibetulkan
menjadi **Perlu perhatian** (menutup sisa 2481); label "N menunggu" di sheet dan
badge sidebar Riwayat Pemakaian dihapus (keputusan 2).
**Sidebar desktop (≥1024px):** kelompok yang sama + tombol Input cepat di atas
(semua role; isi sheet mengikuti role) + nama/peran/Keluar di kaki. Tidak ada rute
yang hanya ada di satu permukaan. Bottom nav dan topbar tidak tampil di desktop;
sidebar tidak tampil di mobile.
**Subnav dalam layar:** Utility = Monitoring · Input Utility · Riwayat Utility;
Sparepart = Stok · Input Stok* · Pemakaian · Riwayat Pemakaian (label dibetulkan
dari "Riwayat" polos). Tab Monitoring Utility/Sparepart dan tab Laporan
Ringkasan/Utility/POC/Sparepart adalah state URL (§4F), bukan rute.

**Induk aktif + akses per layar (mengikat):**

| Rute | Judul | Slot bottom aktif | Akses |
|---|---|---|---|
| `#beranda` | Sapaan + tanggal | Beranda | semua |
| `#monitoring` | Monitoring | Monitoring | semua |
| `#utility-input` | Input Utility | Monitoring | input: Operator, Shift Leader, SPV, Administrator; lain: kartu terkunci |
| `#utility-riwayat` | Riwayat Utility | Monitoring | semua baca; Koreksi: peran input + Administrator |
| `#poc` | POC | Lainnya | input: Operator, Shift Leader, SPV, Administrator; riwayat semua |
| `#sparepart` | Stok Sparepart | Monitoring | semua |
| `#sparepart-input` | Input Stok | Monitoring | Admin Sparepart saja; lain: kartu terkunci + keluar |
| `#sparepart-pakai` | Pemakaian Sparepart | Monitoring | semua kecuali Management (kartu terkunci + keluar) |
| `#sparepart-riwayat` | Riwayat Pemakaian | Monitoring | semua; Setujui/Tolak: Admin Sparepart + Administrator, bukan peminta sendiri |
| `#peringatan` | Perlu perhatian | Lainnya | semua (baris terfilter role) |
| `#laporan` | Laporan | Laporan | semua; kartu Ringkasan manajemen: Management, SPV, Shift Leader, Administrator |
| `#kalibrasi` | Kalibrasi | Lainnya | semua baca; impor Administrator |
| `#pengguna` `#import` `#pengaturan` `#audit` | Pengguna / Impor data / Pengaturan / Catatan perubahan | Lainnya | Administrator; non-Administrator → Beranda + pesan "Layar itu khusus Administrator." |
| (hash tak dikenal) | Halaman tidak ditemukan | tidak ada | semua (§4F) |
| (login) | Masuk | tidak ada nav | — (§4F) |

Aturan aktif: bottom nav tepat satu slot `.active` + `aria-current="page"`
(kecuali 404/login: nol); sidebar tepat satu tombol aktif (layar itu sendiri,
induk tidak ikut aktif); subnav tepat satu `aria-current`; baris sheet Semua modul
layar aktif ditandai + `aria-current`. Tombol Input dan Lainnya:
`aria-haspopup="dialog"`, `aria-expanded` mengikuti sheet terbuka/tertutup, tidak
pernah `aria-current`. Alias lama `#utility` → `#monitoring` dipertahankan
(dinormalisasi `replaceState`). Pencarian global mencari **semua** modul yang boleh
dibuka role itu + material (ternormalisasi §4E); ketuk material membuka
`#sparepart?q=<kode>` — parameter `q` khusus deep-link ini mengisi kotak cari stok
sekali saat tiba, lalu dibersihkan dari URL dengan `replaceState` (pengecualian
keputusan 7, karena tujuannya memang material itu).

#### B. Antrean tunggal "Perlu perhatian" di Beranda

**Posisi & bentuk.** Satu kartu tepat di bawah sapaan, di atas KPI. Judul
**Perlu perhatian** + chip "{N} item" + tautan **Lihat semua** → `#peringatan`.
Maksimal 4 baris kelompok urut prioritas; sisanya satu baris "+{N} kelompok
lainnya" → `#peringatan` (halaman daftar menampilkan semua kelompok dengan judul
kelompok). Baris = tombol penuh min-height 56px: ikon kategori, judul
(jumlah + benda + keadaan), meta satu baris (rincian + umur/tanggal), chevron.
Ketuk baris → halaman tindakan dengan parameter tujuan (§4F), bukan halaman baca.
Tidak ada tombol Setujui/Tolak di baris Beranda (konteks nilai + peminta harus
terlihat dulu di Riwayat Pemakaian). Panel lonceng menampilkan baris kelompok yang
sama persis + kepala "{N} item menunggu tindakan" + **Lihat semua**; judul panel
**Perlu perhatian**. Tidak ada tombol abaikan/tunda: baris hilang hanya karena
datanya selesai.

**Kelompok, prioritas, redaksi, tujuan, role:**

| P | Kelompok | Syarat masuk (item dihitung) | Judul baris (contoh) | Meta | Tujuan | Terlihat oleh |
|---|---|---|---|---|---|---|
| P0 | Input terlambat | Meter/POC belum terisi dan data terakhir ≥2 hari lalu (stale Fase 1) | "3 input terlambat diisi" | "LWBP, Air PDAM, POC · terakhir lengkap 10 Des" | `#utility-input?tanggal=<tertua>` / `#poc` bila hanya POC | Operator, Shift Leader, SPV, Administrator; Management baca |
| P0 | Kalibrasi terlambat | `computed_status=TERLAMBAT`, alat aktif | "3 alat kalibrasi terlambat" | "Periode November 2026 · AUP-14001, +2 lainnya" | `#kalibrasi?filter=terlambat` | Shift Leader, SPV, Admin Sparepart, Management, Administrator |
| P1 | Persetujuan menunggu | Permintaan `PENDING` | "5 pemakaian menunggu persetujuan" | "Rp… · tertua 11 Des · Gudang 4000" | `#sparepart-riwayat?status=menunggu` | Admin Sparepart + Administrator: semua; Operator/Shift Leader/SPV: hanya permintaan sendiri, judul "2 permintaan Anda menunggu persetujuan"; Management: semua, baca |
| P1 | Stok habis | Material aktif, stok awal sudah ditetapkan, tersedia (stok − dipesan) ≤ 0 | "7 material stok habis" | "Perlu barang masuk dari Admin Sparepart" | `#sparepart?filter=habis` | semua; meta tindakan hanya Admin Sparepart |
| P2 | Input hari ini | Meter/POC hari ini belum terisi, belum stale | "2 meter belum diisi hari ini" | "LWBP, Gas LPG · POC belum diisi" | `#utility-input` / `#poc` | sama seperti Input terlambat |
| P2 | Kalibrasi jatuh tempo | `computed_status=JATUH_TEMPO` bulan berjalan | "4 alat kalibrasi Desember 2026" | kode alat pertama + "+N lainnya" | `#kalibrasi?filter=jatuh-tempo` | sama seperti Kalibrasi terlambat |
| P3 | Stok menipis | Tersedia 1–5 | "9 material stok menipis" | "Tersedia 5 atau kurang, Gudang 4000" | `#sparepart?filter=menipis` | semua |

Aturan turunan:
- Badge/chip = Σ item kelompok yang terlihat role itu. Contoh gerbang: 2 jadwal
  November terlambat dibuka di Desember → 1 baris "2 alat kalibrasi terlambat",
  badge bertambah 2. `/api/notifications` count tetap = jumlah item yang sama.
- "Terlambat" hanya untuk yang melewati batas; hari ini/bulan ini memakai
  "belum diisi"/nama bulan. Umur persetujuan dari `date` permintaan (tidak ada
  jam pembuatan di data): meta "tertua {tanggal}", bukan karangan jam.
- Material `stock_set=false` tidak masuk Stok habis/menipis (stoknya belum
  ditetapkan, bukan habis); pill di daftar stok tetap menyebutnya. Defisit
  (tersedia <0 sesudah persetujuan khusus Fase 2) masuk Stok habis dengan meta
  "{N} di antaranya defisit".
- Admin Sparepart tidak melihat baris input utility/POC (tidak bisa menindak);
  Operator tidak melihat kalibrasi. Baris yang tidak terlihat tidak dihitung di
  badge role itu. Management melihat semua baris baca-saja; ketuk tetap membuka
  halaman terkait tanpa tombol tindakan.
- **Kosong:** kartu menyusut satu baris tenang tanpa ikon peringatan:
  "Semua tercatat. Tidak ada yang menunggu tindakan." Kartu tidak hilang.
- **Memuat:** kartu tampil dengan "Memuat yang perlu perhatian…" (skeleton
  berteks), badge lonceng disembunyikan sampai hitungan pasti — dilarang badge 0.
- **Gagal muat:** "Perlu perhatian tidak bisa dimuat. Periksa koneksi, lalu coba
  lagi." + **Coba lagi** di dalam kartu; dilarang menampilkan kosong palsu.
  Bila muat ulang gagal sesudah data pernah tampil: baris lama dipertahankan +
  catatan "Data terakhir dimuat {jam} WITA." + **Coba lagi**.
- KPI di bawahnya netral: sublabel Pemakaian menjadi "menunggu persetujuan"/
  "tidak ada menunggu", bukan "antrean"/"kosong"; tidak ada warna merah/kuning
  pada KPI. Satu fakta satu tempat: KPI menjawab "berapa", antrean "kerjakan apa dulu".

#### C. Alur input per role (langkah + jumlah ketukan)

Cara hitung (mengikat untuk uji): dari Beranda sesudah masuk, 390px, satu tangan.
Ketukan = tap tombol/field/baris; mengetik tidak dihitung; pindah field dihitung
1; memilih dari hasil combo dihitung 1; konfirmasi dihitung 1. Tanggal/waktu
terisi otomatis tidak dihitung. Target adalah batas lulus, bukan rata-rata.

**Isi sheet Input cepat per role (urutan = urutan jempol):**

| Role | Aksi di sheet (urut) |
|---|---|
| Operator, Shift Leader, SPV | Input utility · Input POC · Pemakaian sparepart |
| Admin Sparepart | Barang masuk · Pemakaian menunggu persetujuan (badge item) · Pemakaian sparepart · Penyesuaian stok |
| Administrator | Input utility · Input POC · Pemakaian sparepart |
| Management | (tidak ada aksi input) kartu "Peran Anda tidak menginput data." + **Buka Monitoring** + **Buka Laporan** |

**Operator / Shift Leader / SPV / Administrator — input utility (≤8):**
1 Input → 2 Input utility (tanggal hari ini, fokus meter pertama) → 3–7 ketuk+isi
LWBP, WBP, Air PDAM, Gas LPG, Solar (pemakaian terhitung tampil saat mengetik) →
8 **Simpan pembacaan**. Lulus: toast menyebut tanggal + total biaya; baris input
hari ini hilang dari antrean tanpa muat ulang manual. Varian wajib: satu angka
mundur → simpan terblokir, fokus ke field itu, pesan Fase 1 §B, isian lain utuh;
perbaiki → simpan (total 10). Shift Leader/SPV tambahan: koreksi dari Riwayat
Utility (Lainnya → Riwayat Utility → **Koreksi** → isi → **Simpan koreksi**, ≤6
dari Beranda); meter diganti/reset beralasan (Fase 1) dari form yang sama, bukan
menu baru. SPV tambahan: Ringkasan manajemen di Laporan (Laporan → Ringkasan, 2).

**Operator / Shift Leader / SPV / Administrator — POC (≤4):**
1 Input → 2 Input POC → 3 ketuk+isi Hasil produksi → 4 **Simpan POC**. Berat per
pcs opsional +1. Varian: 0/negatif/desimal ditolak di field, isian utuh.

**Operator / Shift Leader / SPV / Admin Sparepart / Administrator — pemakaian
sparepart (≤8):** 1 Input → 2 Pemakaian sparepart → 3 ketuk field material, ketik
≥2 huruf ternormalisasi → 4 ketuk material (chip stok/harga terlihat sebelum pilih)
→ 5 ketuk+isi Jumlah → 6 ketuk+isi Alasan pemakaian → 7 ketuk+isi Referensi
pekerjaan (boleh kosong, tetap 1 ketukan bila diisi) → 8 **Kirim permintaan**.
Lulus: toast Fase 1/2; stok tersedia berkurang sebesar reservasi. Varian wajib:
stok 0 (§4E, tahu dalam ≤4 ketukan, sebelum mengisi jumlah); kata kunci tak ada
(empty state §4E + **Hapus pencarian**); jumlah melebihi tersedia (error berangka
+ alasan persetujuan khusus Fase 2).

**Admin Sparepart — barang masuk (≤6):** 1 Input → 2 Barang masuk (fokus field
material) → 3 ketuk field, ketik → 4 ketuk material → 5 ketuk+isi Jumlah masuk →
6 **Simpan barang masuk**. Harga satuan opsional +1, catatan +1, tanggal default
hari ini. Dari baris antrean stok habis: 1 ketuk baris → daftar filter Habis →
ketuk **Catat barang masuk** di baris material (material terpilih) → isi jumlah →
simpan (≤5). Penyesuaian stok: 1 Input → 2 Penyesuaian stok (layar Input Stok,
bagian penyesuaian terjangkar + fokus material) → 3–4 pilih material → 5 isi stok
hasil opname → 6 isi alasan → 7 **Simpan penyesuaian stok**.

**Admin Sparepart / Administrator — persetujuan (≤3):** 1 ketuk baris antrean
persetujuan (atau Input → Pemakaian menunggu persetujuan) → Riwayat filter
Menunggu, baris tertua di atas → 2 **Setujui** → 3 **Setujui permintaan** di
konfirmasi berangka (Fase 2 §B3). Tolak sama (3). Stok kurang: pill + meta angka
terlihat tanpa ketuk; **Catat barang masuk** menggantikan Setujui; sesudah simpan
barang masuk kembali ke Riwayat filter Menunggu yang sama (state URL §4F), bukan
Beranda — total ≤7 dan permintaan yang sama tidak dicari ulang. Permintaan sendiri:
meta + **Batalkan permintaan** (2 ketuk + konfirmasi), tidak pernah Setujui sendiri.

**Management — tanpa input (baca ≤3):** Beranda antrean (baca) → 1 ketuk baris →
halaman terkait tanpa tombol tindakan; Laporan → Ringkasan (2) untuk ringkasan
manajemen; Input → penjelasan + **Buka Monitoring**/**Buka Laporan** (2). Tidak ada
alur Management yang berakhir di form mati atau layar kosong.

**Administrator — sistem:** Impor data ≤7 di luar memilih berkas (Lainnya → Impor
data → jenis → berkas → **Lihat pratinjau impor** → **Impor {N} baris siap** →
**Impor sekarang**, Fase 2 §D). Buat akun: Lainnya → Pengguna → isi nama/NIK/
peran/sandi awal (4 field) → **Buat akun** (≤8). Reset kata sandi: baris pengguna
→ **Reset kata sandi** → sandi baru + ulangi + alasan → **Reset kata sandi** (≤7).
Pengaturan tarif/anggaran/angka awal: Lainnya → Pengaturan → field → alasan →
**Simpan …** (≤6). Administrator **tidak** menginput barang masuk/penyesuaian
(aturan owner): jalannya adalah antrean stok habis → daftar stok, dan kartu
terkunci Input Stok menyebut Admin Sparepart.

Kriteria lulus keseluruhan: tidak ada alur yang membuka Lainnya untuk pekerjaan
harian role itu (kecuali sistem Administrator), tidak ada tombol Kembali peramban
yang dibutuhkan untuk menyelesaikan alur, dan antrean sesudah alur tidak lagi
memuat pekerjaan yang baru selesai.

#### D. State loading / kosong / error / permission tiap halaman

Aturan umum: memuat ≠ kosong ≠ gagal; loading selalu berteks berakhiran "…"
(skeleton boleh, spinner tanpa teks dilarang); error menempel di field
(`aria-invalid` + `aria-describedby`), fokus ke error pertama, isian tidak
dihapus; toast/pesan async `aria-live="polite"`; tombol utama tetap bisa ditekan
sampai permintaan berjalan, lalu teksnya menjadi bentuk "…ing"/"…kan" berjalan
("Menyimpan…", "Mengirim…", "Memuat…"); gagal muat mempertahankan filter/periode/
isian yang sudah dipilih; setiap state punya jalan keluar yang bisa diketuk peran itu.

| Halaman | Memuat | Kosong (database/filter, bukan pencarian) | Error / gagal | Tanpa izin |
|---|---|---|---|---|
| Login | Tombol "Memeriksa…" | — | "NIK atau kata sandi salah." (tidak menyebut mana); lupa kata sandi → panel reset Administrator | Sandi awal: layar ganti sandi penuh, tidak bisa Escape/dilewati (Fase 1) |
| Beranda | Sapaan + "Memuat yang perlu perhatian…", KPI skeleton berteks | Antrean tenang §4B; KPI nol apa adanya | Kartu antrean gagal + **Coba lagi**; data lama + jam muat bila pernah tampil | — |
| Monitoring | "Memuat monitoring…" per tab | "Belum ada pembacaan hari ini." + **Input utility** (peran input) / stok: "Tidak ada stok habis atau menipis." + **Lihat stok** | "Data monitoring tidak bisa dimuat." + **Coba lagi**, tab dipertahankan | Semua baca; tombol input hanya peran yang boleh |
| Input Utility | "Memuat meter…" | Meter belum ada: "Belum ada meter tercatat. Hubungi Administrator." + **Kembali ke Beranda** | Error per field Fase 1 §B; gagal simpan: pesan server + isian utuh | Admin Sparepart/Management: kartu terkunci "Input utility khusus Operator, Shift Leader, SPV, dan Administrator." + **Lihat Monitoring** + **Lihat Riwayat Utility** (bukan form mati) |
| Riwayat Utility | "Memuat riwayat…" | "Belum ada pembacaan tercatat." + **Input utility** (peran input) | "Riwayat tidak bisa dimuat." + **Coba lagi** | Koreksi disembunyikan untuk peran baca |
| POC | "Memuat POC…" | "POC hari ini belum diisi." / riwayat "Belum ada POC tercatat." | Error field pcs Fase 1; gagal simpan isian utuh | Form disembunyikan Admin Sparepart/Management, ringkasan + riwayat tetap tampil + catatan peran |
| Stok Sparepart | "Memuat stok…" | Database kosong: "Belum ada material tercatat." + **Buka Impor data** (Administrator) / "Material dicatat lewat Impor data oleh Administrator."; filter Habis kosong: "Tidak ada material stok habis." + **Lihat semua stok** | "Stok tidak bisa dimuat." + **Coba lagi**, filter dipertahankan | Semua baca; **Tetapkan harga satuan**/**Catat barang masuk** hanya peran yang boleh |
| Input Stok | Riwayat: "Memuat riwayat barang masuk…" | "Belum ada barang masuk tercatat." (form tetap bisa dipakai) | Error per field Fase 2; gagal simpan isian utuh | Selain Admin Sparepart (termasuk Administrator): kartu terkunci §4E + **Lihat Stok Sparepart** + **Lihat Riwayat Pemakaian** |
| Pemakaian Sparepart | Combo: "Mencari material…" | Database material kosong: §4E + jalan keluar per role | Stok 0/kurang §4E; gagal kirim pesan server + isian utuh | Management: kartu terkunci "Pemakaian sparepart diminta oleh Operator, Shift Leader, SPV, atau Admin Sparepart." + **Lihat Riwayat Pemakaian** + **Lihat Stok Sparepart** (bukan layar kosong) |
| Riwayat Pemakaian | "Memuat permintaan…" | "Belum ada permintaan pemakaian." + **Buat permintaan** (peran minta); filter Menunggu: "Tidak ada pemakaian menunggu persetujuan." + **Lihat semua** | Gagal proses Fase 2 §B3, baris tetap Menunggu; gagal muat + **Coba lagi** | Setujui/Tolak hanya yang berhak dan bukan peminta; lain melihat meta penunggu |
| Perlu perhatian | "Memuat yang perlu perhatian…" | "Semua tercatat. Tidak ada yang menunggu tindakan." + **Kembali ke Beranda** | Sama kartu Beranda + **Coba lagi** | Baris terfilter role §4B |
| Laporan | "Memuat laporan…" per tab | Per tab menyebut periode: "Belum ada pemakaian disetujui Desember 2026." dsb. | "Laporan tidak bisa dimuat." + **Coba lagi**; gagal unduh "Laporan tidak bisa dibuat. Coba lagi." periode dipertahankan | Kartu Ringkasan manajemen tidak tampil untuk Operator/Admin Sparepart (bukan kartu kosong) |
| Kalibrasi | "Memuat jadwal kalibrasi…" | Administrator: "Belum ada data kalibrasi." + **Buka Impor data**; lain: "Jadwal kalibrasi belum tersedia."; filter Terlambat kosong: "Tidak ada kalibrasi terlambat." + **Lihat semua jadwal** | "Jadwal kalibrasi tidak bisa dimuat." + **Muat ulang** | Semua baca |
| Pengguna | "Memuat daftar pengguna…" | "Belum ada pengguna tercatat." (form buat akun tetap tampil) | "Daftar pengguna tidak bisa dimuat." + **Muat ulang** | Non-Administrator → Beranda + pesan |
| Impor data | "Membaca berkas {nama}…" / "Mengimpor {N} baris…" | Sebelum berkas dipilih: bantuan template saja, tanpa pratinjau kosong | Fase 2 §D2 per baris/berkas; berhenti di tengah: hitungan masuk + jalan impor ulang | Non-Administrator → Beranda + pesan |
| Pengaturan | "Memuat pengaturan…" | Belum ditetapkan disebut per benda (angka awal/tarif/anggaran, Fase 2 §G) | Gagal simpan pesan server + isian utuh | Non-Administrator → Beranda + pesan |
| Catatan perubahan | "Memuat catatan…" | "Belum ada catatan perubahan." | "Catatan perubahan tidak bisa dimuat." + **Muat ulang** | Non-Administrator → Beranda + pesan |
| 404 | — | — | §4F: judul + hash + **Kembali ke Beranda** + **Buka Semua modul** | — |

Gagal muat awal menyeluruh (`loadAll`): layar aktif menampilkan kartu
"Data ESS tidak bisa dimuat. Periksa koneksi, lalu coba lagi." + **Coba lagi**;
dilarang Beranda kosong ber-KPI nol. Sesi kedaluwarsa di tengah: kembali ke login
dengan pesan "Sesi berakhir. Masuk lagi untuk melanjutkan." dan hash tujuan
dipertahankan agar sesudah masuk kembali ke layar semula.

#### E. M4 — pencarian, autocomplete, stok 0, riwayat, tab Input Stok, nav aktif

**E1. Tiga sebab kosong, tiga redaksi (semua permukaan pencarian).** Permukaan:
pencarian global, Stok, Riwayat Utility, Riwayat Pemakaian, Pengguna, Catatan
perubahan, combo material ×3 (pemakaian, barang masuk, penyesuaian).
- **Database kosong** (dataset memang 0, kata kunci apa pun): redaksi §4D per
  halaman + jalan keluar per role. Tidak menyebut kata kunci, tidak ada
  **Hapus pencarian** (menghapus tidak akan memunculkan data).
- **Filter kosong** (dataset ada, filter status/tab tidak ada yang cocok):
  "Tidak ada {benda} {filter}." + **Lihat semua** yang mengosongkan filter saja.
- **Kata kunci tidak ketemu** (dataset ada, hasil saringan 0): judul
  **"Tidak ada hasil untuk '{kata kunci}'"** (kata kunci di-escape, dipotong
  40 karakter), satu kalimat konteks ("Periksa ejaan kode atau nama material.
  Tanda hubung tidak perlu diketik, contoh: ORING." / "Coba nama modul, misalnya
  Kalibrasi."), tombol **Hapus pencarian** yang mengosongkan kata kunci,
  mengembalikan daftar penuh, dan mengembalikan fokus ke kotak cari.
- **Belum cukup huruf** (<2 huruf ternormalisasi): "Ketik minimal 2 huruf.
  Contoh: kode material atau nama modul." Daftar penuh tetap tampil di halaman
  daftar (tidak dikosongkan); combo belum membuka daftar.
- Hitungan hasil diumumkan `aria-live="polite"` ("{N} hasil untuk '{kata kunci}'")
  tanpa memindahkan fokus.

**E2. Normalisasi autocomplete.** Satu fungsi `normCari(s)`: huruf kecil →
buang diakritik → buang semua karakter selain huruf/angka → hasil tanpa spasi.
Cocok bila `normCari(kode+" "+nama)` mengandung `normCari(ketikan)`, **atau**
setiap token ketikan (pisah spasi) terkandung di `normCari(kode+" "+nama)`.
Contoh wajib lulus: material `O-RING`/`ORING 2-1/2` ketemu dengan `ORING`,
`o-ring`, `o ring`, `O.RING`, `ring`; kode `GK-230077` ketemu dengan `gk230077`
dan `230077`. Urutan hasil: kode persis ternormalisasi → awalan kode → awalan
nama → mengandung; di dalam tingkat yang sama urut nama. Maksimal 8 hasil combo,
dengan catatan "+{N} hasil lain, persempit kata kunci." bila terpotong. Nama/kode
tampil apa adanya dari master (normalisasi hanya untuk pencocokan, tidak menulis
ulang data). Alias kamus tetap dicari tetapi tidak ditampilkan: "good issue" →
Pemakaian, "thermometer" → Termometer, "import" → Impor data. Combo: panah
atas/bawah + Enter + Escape dipertahankan; `role="listbox/option"`,
`aria-expanded`, `aria-activedescendant` mengikuti pilihan; ketuk di luar menutup
tanpa menghapus ketikan; memilih material mengisi field "KODE — Nama" dan fokus
pindah ke field jumlah.

**E3. Stok 0 adalah peringatan, bukan angka diam.** Di hasil combo, material
tersedia ≤0 tetap tampil (hilang = dikira tidak ada) dengan chip merah
**"Stok habis — tersedia 0 {satuan}"** (defisit: "Stok defisit — tersedia
−{N} {satuan}"); tersedia 1–5 chip kuning "Stok menipis — tersedia {N} {satuan}".
Sesudah dipilih, sebelum jumlah diisi, kotak peringatan menempel di form:
judul "Stok {nama} habis." isi "Stok tercatat {S} {satuan}, sudah dipesan
{R} {satuan}, tersedia {A} {satuan}. Permintaan hanya bisa diajukan dengan alasan
persetujuan khusus dan tetap diputuskan Admin Sparepart." Jalan keluar per role:
Admin Sparepart → **Catat barang masuk** (material terpilih); peran lain →
**Lihat stok material lain**. Tombol **Kirim permintaan** tidak pernah abu-abu
tanpa penjelasan: bila jumlah > tersedia dan alasan khusus <10 karakter, tombol
nonaktif **dengan** teks sebab menempel di atasnya + tautan **Isi alasan
persetujuan khusus** yang memindahkan fokus ke field itu. Di daftar stok dan
Monitoring, pill Stok habis/Menipis/Defisit memakai kata yang sama persis.

**E4. Riwayat Pemakaian: tanggal + status jujur, tanpa label ORS/impor.**
Setiap baris menampilkan, urut: nama material; meta baris 1 **"{tanggal} ·
{jumlah} {satuan} · {alasan}"** (referensi pekerjaan bila ada dan bukan "ORS");
meta baris 2 "Diminta {peminta}" + ", disetujui {penyetuju}" / ", ditolak
{penyetuju}" bila ada; nilai atau "— harga satuan belum ditetapkan saat
permintaan dibuat"; pill status utuh: **Menunggu persetujuan** / **Disetujui** /
**Ditolak**. Pemetaan tampilan data lama: `origin=ORS_IMPORT`, alasan
"Riwayat pemakaian ORS", dan referensi "ORS" **tidak ditampilkan** (alasan
diganti kosong, bukan diganti karangan); status Disetujui hanya bila
`approved_by` berisi nama sebenarnya — baris lama tanpa penyetuju atau
penyetuju "ORS (impor)" tampil pill netral **Tercatat** + meta "Persetujuan
tidak tercatat." (bukan Disetujui palsu, meneruskan H5 Fase 2). Status tak
dikenal tampil apa adanya sebagai "Status: {nilai}" pill netral, tidak ditebak.
Urutan: tanggal menurun, lalu id menurun. Filter chip **Semua · Menunggu ·
Disetujui · Ditolak** (state URL `status=`), pencarian mencakup nama, kode,
tanggal tampil, peminta, penyetuju, alasan, referensi, dan label status
ternormalisasi. Laporan Sparepart memakai baris dan pemetaan yang sama persis.

**E5. Tab Input Stok non-Admin Sparepart tidak dead-end.** Tombol Input Stok
dihapus dari subnav Stok/Pemakaian/Riwayat/Monitoring-Sparepart untuk semua role
selain Admin Sparepart (sidebar dan sheet sudah benar). Deep-link
`#sparepart-input` oleh role lain menampilkan kartu terkunci: judul "Khusus
Admin Sparepart", isi "Barang masuk dan penyesuaian stok dicatat oleh Admin
Sparepart. Stok dan riwayat pemakaian tetap bisa Anda lihat." + tombol
**Lihat Stok Sparepart** + **Lihat Riwayat Pemakaian**. Administrator menerima
kartu yang sama (aturan owner tidak dilonggarkan diam-diam). Pola kartu terkunci
+ keluar yang sama berlaku untuk Pemakaian (Management) dan Input Utility
(Admin Sparepart/Management) sesuai §4D.

**E6. Nav aktif benar.** Tabel induk §4A adalah satu-satunya sumber pemetaan;
`markNav` membaca tabel itu untuk bottom nav, sidebar (tepat satu), subnav, dan
sheet. Uji: membuka tiap 16 rute + 404, hitung `aria-current="page"` di bottom
nav = 1 (0 di 404), di sidebar = 1, di subnav = 1 bila ada. Sheet Input/Lainnya
terbuka tidak mengubah nav aktif layar di belakangnya.

#### F. L3 — label Input, login, splash, 404, state URL

**F1. Label Input utuh.** Geometri bottom nav: tinggi `calc(64px +
env(safe-area-inset-bottom))`; tombol slot min-height 56px; tombol tengah
lingkaran 48px terangkat `margin-top:-12px`, label "Input" 12px/15px di bawah
lingkaran dengan padding-bottom 4px — seluruh label berada di dalam nav, tidak
terpotong tepi bawah layar maupun safe-area, di 320/390/540px. `main`
padding-bottom `calc(80px + env(safe-area-inset-bottom))`; stickybar form
`bottom:calc(72px + env(safe-area-inset-bottom))` agar tombol Simpan tidak
tertutup nav; sheet padding-bottom `calc(16px + env(safe-area-inset-bottom))`.
Uji terukur: kotak label Input (getBoundingClientRect) sepenuhnya di dalam
viewport dan di atas safe-area; tombol terakhir tiap layar bisa digulir sampai
terlihat penuh di atas nav.

**F2. Tanpa bottom nav di login.** Selama belum masuk: bottom nav, topbar, dan
sidebar tidak tampil **dan tidak bisa difokus** (shell `display:none` dipertahankan;
bottom nav tidak dibangun sebelum login). Layar ganti sandi awal sama: tanpa nav.
Sesudah keluar, nav hilang bersama shell dan fokus kembali ke field NIK.

**F3. Splash tidak menahan.** Video pembuka owner dipertahankan (sekali per sesi
tab, durasi owner ±5 detik, varian terang/gelap mengikuti tema), dengan syarat:
(1) login/sesi dan pemuatan data berjalan **paralel** di belakang splash — splash
tidak menunda request apa pun; (2) ketukan/klik/tombol apa pun (termasuk Tab
pertama) mengakhiri splash seketika dan ketukan itu tidak diteruskan ke elemen di
bawahnya; (3) tombol **Lewati** min-height 44px di zona jempol bawah, satu-satunya
elemen fokus di splash (wadah splash `aria-hidden`, tidak ada `role="button"`
membungkus tombol); (4) `prefers-reduced-motion` → splash tidak tampil;
(5) video gagal/terblokir autoplay → splash hilang, login tampil; (6) sesudah
masuk/keluar dalam sesi tab yang sama splash tidak tampil lagi; (7) deep-link
dengan sesi sah: splash boleh tampil, tetapi layar tujuan sudah termuat di
belakangnya dan tampil utuh saat splash berakhir — tidak ada lompatan ke Beranda.

**F4. 404 hash.** Hash yang bukan rute terdaftar (dan bukan alias `#utility`)
menampilkan layar **Halaman tidak ditemukan**: judul itu, isi "Alamat
'#{hash}' tidak ada di ESS. Periksa tautannya, atau kembali ke Beranda."
(hash di-escape, dipotong 40 karakter), tombol **Kembali ke Beranda** +
**Buka Semua modul**. Hash di URL **dipertahankan** (Back kembali ke layar
sebelumnya; tautan rusak terlihat rusak, bukan menyamar jadi Beranda). Nav aktif
nol, `document.title` = "Halaman tidak ditemukan — ESS". Rute terdaftar dengan
parameter tidak sah bukan 404 (F5). Rute Administrator dibuka non-Administrator
bukan 404: perilaku Beranda + pesan dipertahankan.

**F5. State periode bertahan di URL.** Grammar: `#<rute>?<param>=<nilai>&…`.
Parameter terdaftar (di luar daftar ini diabaikan dan dibersihkan):

| Rute | Parameter | Nilai sah | Default |
|---|---|---|---|
| `#beranda` | `periode` | `hari` `minggu` `bulan` | `hari` |
| `#monitoring` | `tab` | `utility` `sparepart` | `utility` |
| `#laporan` | `tab` | `ringkasan` `utility` `poc` `sparepart` | `ringkasan` |
| `#laporan` | `periode`, `tanggal`, `bulan` | `harian`/`bulanan`, `YYYY-MM-DD`, `YYYY-MM` | `harian`, hari ini, bulan ini |
| `#sparepart` | `filter` | `semua` `habis` `menipis` | `semua` |
| `#sparepart-riwayat` | `status` | `semua` `menunggu` `disetujui` `ditolak` | `semua` |
| `#kalibrasi` | `filter` | `semua` `terlambat` `jatuh-tempo` | `semua` |
| `#utility-input`, `#poc` | `tanggal` | `YYYY-MM-DD` ≤ hari ini | hari ini |

Perilaku: mengubah periode/tab/filter oleh pengguna menulis URL dengan
`pushState` — Back mengembalikan state sebelumnya (periode Bulan → Back → Hari,
layar sama), Forward mengembalikannya lagi. Refresh dan deep-link membaca
parameter dan menampilkan state itu persis (termasuk `aria-pressed` segmen).
Nilai tidak sah/tanggal masa depan → default + `replaceState` menormalisasi URL
tanpa menambah riwayat. Ketuk baris antrean/KPI menulis parameter tujuannya
(mis. `#sparepart?filter=habis`) sehingga Back dari sana kembali ke Beranda
dengan periode Beranda yang sama. Posisi gulir daftar dipertahankan per
rute+parameter saat Back; pindah rute baru mulai dari atas. Judul dokumen
mengikuti layar + state ("Laporan — ESS", "Stok Sparepart — ESS").

#### G. Satu tangan jempol, target sentuh, nav tidak menutupi konten
- Semua target sentuh ≥44×44px (tombol, baris antrean 56px, combo item 48px,
  subnav/segnav 44px, tautan min-height 44px, ikon topbar 44px); segmen visual
  boleh 36px hanya bila area sentuh terukur 44px (pola Fase 1 dipertahankan).
  Jarak antar-target destruktif (Setujui/Tolak, Batalkan) ≥8px, tidak berdampingan
  dengan target utama tanpa pemisah visual.
- Aksi utama form berada di zona jempol bawah: stickybar di atas bottom nav
  (F1) untuk Input Utility; tombol simpan/kirim layar lain sesudah field terakhir
  dan bisa digulir terlihat penuh di atas nav. Tidak ada aksi wajib di pojok atas
  selain lonceng/pencarian/profil. Sheet muncul dari bawah, tinggi maks 86dvh,
  bisa digulir di dalam (`overscroll-behavior:contain`), tombol Tutup 44px +
  ketuk latar + Escape; geser-turun boleh ada tetapi tidak pernah satu-satunya cara.
- Keyboard layar tidak menutupi field aktif maupun tombol simpan: field aktif
  digulir ke atas keyboard (`scroll-margin-bottom` ≥120px dipertahankan),
  daftar combo maks 320px dan membalik ke atas bila ruang bawah < daftar.
- `touch-action:manipulation` pada elemen interaktif; tidak ada gestur wajib
  tanpa alternatif ketuk; fokus terlihat (`:focus-visible`) di kedua tema;
  elemen terfokus tidak tertutup topbar sticky maupun bottom nav
  (`scroll-margin-top/bottom`).
- 320px: bottom nav 5 slot tetap terbaca (label 12px tidak terpotong), subnav
  membungkus tanpa gulir horizontal, tabel laporan bergulir di dalam kartunya
  saja — halaman tidak pernah bergulir menyamping.

### 5. Bukti — pemetaan skill/role → aturan → keputusan → lokasi di dokumen ini
| Sumber | Aturan spesifik | Keputusan yang dihasilkan | Bukti |
|---|---|---|---|
| Role UX Architect (`design-ux-architect.md`) | Fondasi struktur sebelum polish; navigasi utama 5–7 bagian; hierarki informasi dan pola interaksi konsisten; handoff tanpa keputusan arsitektur tersisa | Peta 16 rute + induk aktif tunggal; satu fungsi antrean; grammar URL terdaftar; integrator tidak menafsir ulang struktur | §3, §4A, §4B, §4F5 |
| impeccable (mode Operate) | Permukaan Operate: keterpindaian, konsistensi, dan pola yang sudah dikenal mengalahkan ekspresi; selesaikan pekerjaan; verifikasi pada ukuran kirim. Planning-only: `craft-floor.md` sengaja tidak dimuat sesuai aturan skill | Tidak ada pola navigasi baru; antrean berkelompok seragam; ketukan dihitung dan diuji di 390px; state kosong/error dirancang, bukan sisa | §4B, §4C, §4D |
| web-design-guidelines (`references/command.md`) | URL mencerminkan state (filter/tab di query); deep-link stateful UI; sticky tidak menutupi elemen terfokus; safe-area inset; loading berakhiran "…"; error inline + fokus error pertama + menyebut cara perbaiki; `aria-live` update async; empty state tidak merusak UI; `touch-action:manipulation`; overscroll sheet; reduced-motion. Deviasi sadar: guideline meminta Title Case, ESS memakai sentence case (Fase 1) | Grammar hash §4F5; geometri nav §4F1; aturan state §4D; splash §4F3; zona jempol §4G | §4D–§4G |
| design-mobile-apps | Layar mobile dinilai dari render seukuran ponsel (user shot) dan review shot full-height per komponen. Catatan jujur: skill ini adalah API Sleek; tidak ada panggilan API/mockup di fase ini — dipakai sebatas prinsip penilaian mobile, sama seperti Fase 1/2 | Target ketukan dari Beranda 390px; gerbang screenshot 320/390/540/desktop + full-height per layar berubah | §4C, §7 |

Acuan produk (bukan skill): kamus + antrean Fase 1, kejujuran data Fase 2, dan
keputusan owner di changelog (splash ±5 detik, barang masuk hanya Admin
Sparepart, tren merah dua arah) dipertahankan; satu-satunya penyimpangan dari
spec lama adalah badge antrean = item (§3.1) dengan alasan gerbang H2.

### 6. Risiko & yang belum terverifikasi
- **Definisi M4/L3 perlu disahkan ke matriks.** Mandat Fase 3 memperluas M4 dari
  empty state pencarian dan memberi definisi L3 yang sebelumnya BLOCKED. Sampai
  koordinator menyalin §4E/§4F ke `matriks-temuan.md`, kedua ID belum boleh
  dinyatakan tertutup walau implementasinya selesai.
- **Badge = item vs baris** adalah keputusan §3.1; bila owner/Hana memilih badge
  = baris, Gerbang 1 H2 dan `/api/notifications` harus diubah bersamaan — tidak
  boleh separuh. Dokumen ini memilih yang tidak memerahkan gerbang lulus.
- **Umur persetujuan** hanya punya `date`, bukan jam pembuatan; meta memakai
  tanggal tertua. Bila backend kelak menyimpan waktu pembuatan, meta boleh naik
  menjadi "tertua {N} jam/hari" tanpa mengubah struktur baris.
- **Baris lama tanpa penyetuju** (pill Tercatat §4E4) bergantung pada data
  existing benar-benar memuat baris seperti itu; integrator wajib memeriksa data
  staging/produksi teranonim sebelum mengklaim pemetaan ini teruji — bila tidak
  ada barisnya, uji memakai data QA buatan dan dicatat sebagai itu.
- **Antrean di atas KPI** menambah tinggi Beranda; Beranda boleh scroll pendek
  (keputusan v1.4.2), tetapi integrator wajib membuktikan KPI + kartu antrean
  tidak mendorong Pemakaian Utility keluar dari jangkauan wajar di 390×844 —
  bila bertabrakan dengan spec visual Fase 3 lain, yang menang adalah antrean
  terlihat tanpa gulir, bukan kepadatan satu layar.
- Dokumen ini belum diuji ke operator/Admin Sparepart sungguhan; §4C adalah
  protokol ujinya, bukan hasil uji.

### 7. Langkah berikut / gerbang
1. Koordinator menyalin definisi M4/L3 (§4E/§4F) ke matriks; Hana menulis uji
   penutup dari daftar di bawah sebelum integrator mulai (RED dulu).
2. Integrator menerapkan urutan: grammar URL + nav aktif + 404 (fondasi) →
   antrean tunggal → pencarian ternormalisasi + empty state → riwayat
   tanggal/status → tab terkunci + Input cepat per role → geometri nav/splash.
3. Gerbang terima Fase 4 untuk spec ini (bukti, bukan klaim):
   (a) antrean: data campuran (kalibrasi Nov terlambat dibuka Des, stale,
   pending milik sendiri + orang lain, stok habis/menipis/defisit/belum
   ditetapkan) → baris kelompok, badge item, panel lonceng, halaman daftar, dan
   `/api/notifications` count sama persis per role; kartu kosong tenang dan
   gagal-muat terbukti terpisah;
   (b) ketukan §4C lulus per role di 390px (utility ≤8, POC ≤4, pemakaian ≤8,
   barang masuk ≤6, persetujuan ≤3, Management tanpa dead-end) dengan screenshot
   Beranda sebelum/sesudah;
   (c) pencarian: ORING/O-RING/o ring/GK230077 ketemu; tiga sebab kosong
   terbukti di ketujuh permukaan; **Hapus pencarian** mengembalikan daftar +
   fokus;
   (d) stok 0: chip peringatan di combo, kotak peringatan sesudah pilih sebelum
   jumlah diisi, jalan keluar per role, tombol nonaktif selalu beralasan tertulis;
   (e) riwayat: tanggal tampil, pill utuh, tidak ada string "ORS"/"impor" di baris,
   baris tanpa penyetuju = Tercatat, urutan tanggal menurun, filter status di URL;
   (f) tab Input Stok tidak tampil untuk non-Admin Sparepart di subnav mana pun;
   deep-link menampilkan kartu terkunci + dua tombol keluar; Management membuka
   Pemakaian dan Admin Sparepart membuka Input Utility mendapat pola yang sama;
   (g) nav aktif: hitungan `aria-current` §4E6 lulus di 16 rute + 404, dua tema;
   (h) L3: label Input terukur utuh 320/390/540; login + ganti sandi tanpa nav
   yang bisa difokus; splash tidak menunda request dan berakhir pada ketukan
   pertama; hash tak dikenal = 404 berhash utuh; periode/tab/filter bertahan
   sesudah refresh dan Back/Forward, parameter tidak sah ternormalisasi;
   (i) screenshot 320/390/540/desktop tiap layar berubah + review full-height,
   ditinjau Luna sendiri sebelum diteruskan; target sentuh terukur ≥44px dan
   tombol terakhir tiap layar terlihat penuh di atas nav.
4. Keputusan yang menunggu owner/koordinator: pengesahan definisi M4/L3 ke
   matriks, dan konfirmasi badge antrean = item (§3.1).
