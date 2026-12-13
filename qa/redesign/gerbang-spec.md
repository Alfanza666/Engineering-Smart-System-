# Gerbang Spec Redesign ESS — UI Finish Gate Reviewer

Tanggal: 13 Des 2026 · Fase: spesifikasi sebelum kode · Penilai independen.
Dinilai: `spec-ia.md`, `spec-visual.md`, `spec-grafik-copy.md` terhadap mandat
`Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md` (8 kritik owner + lampiran
Cindy, rubrik 4/10) dan referensi `209977_3_e246.png` (Soft Industrial Premium:
satu fokus, kartu putih di latar pucat, ikon chip pastel khas, angka besar +
delta kecil, donut ringkas mengapit realisasi/sisa, tab pil, nav bawah aksi
tengah menonjol; metrik/teal/modul CM-PM-WO referensi tidak disalin).

## Lensa produk

ESS Plant Banjarmasin dipakai operator/shift leader/SPV/Admin Sparepart/
Management/Administrator di ponsel untuk: mengisi meter+POC hari ini, meminta
dan menyetujui pemakaian Gudang 4000, memantau stok/kalibrasi, membaca biaya.
Objek baca-pertama per role berbeda; yang berulang harian adalah input dan
antrean, yang jarang tapi berisiko adalah persetujuan dan koreksi. Layar yang
bisa milik SaaS mana pun (tile seragam, donut raksasa, tab bertumpuk) = gagal.

## Verdict

| Spec | Verdict | Alasan inti |
|---|---|---|
| `spec-ia.md` | **LULUS** (dengan rekonsiliasi §K) | Menutup kritik 1–7 secara struktural dan teruji: satu baris perhatian, tab antar-tugas dihapus, pantau≠input, stok sebaris, Laporan berhierarki, redaksi terkunci, donut dihapus dari Beranda; hero per role spesifik ESS, bukan dashboard generik; kunci logika eksplisit §0. |
| `spec-visual.md` | **LULUS** (dengan rekonsiliasi §K) | Menutup kritik 7–8 dan rubrik warna/kartu/ikon/dialog: token Sari Roti satu-arti dengan kontras **terukur**, anggaran aksen ≤5%, ritme spasi 8/24/32, kartu 5 tingkat, ikon unik, keadaan kosong anggun, login berkonteks plant. Bukan datar: bobot kartu dan peran warna diputuskan, bukan dekorasi. |
| `spec-grafik-copy.md` | **TIDAK LULUS** | Inti grafik+copy kuat (lihat Keep), tetapi §2.4 label modul mengikuti `MODULE_GROUPS` lama: "Monitoring" tunggal, "Input Stok — Barang masuk dan penyesuaian stok" (gabungan yang dikritik owner #2), "POC" dan "Laporan" tunggal, tanpa Penyesuaian/Riwayat POC/Riwayat Barang Masuk/Monitoring Sparepart/Laporan bagian. Diimplementasikan apa adanya, menu membangun ulang halaman merangkap. Ditambah tombol input dari Laporan/empty-state (§1.3.3, §2.3) yang melanggar pemisahan pantau≠input. Perbaiki §2.4 + affordance itu, lalu nilai ulang bagian itu saja. |

Tidak ada spec yang mengubah logika/angka/validasi/notifikasi per role;
yang bermasalah adalah tampilan bukti (badge) dan label/affordance, bukan
rumus. CM/PM/WO tetap HOLD di ketiganya; tidak ada metrik karangan (contoh
angka visual §8 "12 input menunggu · 3 kalibrasi" harus ditandai contoh
format, bukan data — lihat K2).

## Bukti per kritik owner + rubrik Cindy

1. **Perhatian mendominasi/duplikasi** — IA §4: satu baris + satu halaman
   `#peringatan`, popover dihapus. Visual §8/§9: ringkasan berkelompok,
   chevron struktural. Konflik bentuk di K5.
2. **Tab geser menggabungkan halaman** — IA P1/P2 + peta 28 rute + alias lama.
   Grafik §2.4 justru mempertahankan label gabungan → sebab TIDAK LULUS.
3. **Stok bertumpuk/chip berulang** — IA §6.1 ringkasan sebaris, chip hanya
   bila informatif; visual §8 dan kamus grafik sejalan (ruang lingkup chip
   di K13).
4. **Monitoring hanya memonitor** — IA P3 nol affordance input di pantau;
   grafik §1.3.3/§2.3 memberi tombol Input dari Laporan/empty → konflik K14.
5. **Laporan membingungkan** — IA §6.3 empat halaman berhierarki; grafik
   §1.1–1.4 angka utama, perbandingan berbasis, grafik ketuk per hari, tabel
   anggaran 304px tanpa geser. Konflik halaman/tabel/unduh di K3/K4/K9.
6. **"Sudah tercatat 4 Des"** — ketiganya mengganti redaksi; tiga versi
   berbeda → K7.
7. **Donut membengkak** — IA menghapus dari Beranda; visual merampingkan
   Ø88px ≤160px; grafik mengunci basis persen dan melarang 100%. Tiga
   jawaban berbeda → K1.
8. **Hanya biru-putih** — visual §2 kuning perhatian/hari-ini + merah bahaya,
   terukur, ≤5% permukaan. IA §11 dan grafik §1.2/1.3.1 sejalan soal arti.
Rubrik: hierarki (IA hero + visual tingkat kartu + grafik angka utama),
tipografi (visual §7 lantai 12px, tabular), warna/brand (visual §2), kartu-
ikon (visual §4/§6, belum lengkap K11), navigasi (IA §7, pengecualian
Management K10), dialog (visual §9, bentuk perhatian K5), form (IA §5,
visual §9), status/badge (K2), copy (grafik §2.1–2.3 kuat, §2.4 gagal),
motion (IA §9 + grafik 300ms/reduced-motion), identitas (visual §11 login
Plant Banjarmasin; logo wajib aset resmi terverifikasi, bukan logo teal
referensi).

## Keep (jangan ditulis ulang integrator)

- IA: hero per role + daftar "sengaja TIDAK tampil" §3; probe IA §10.2;
  alias rute §2.2; state filter di URL §2.3; alur ketukan §8.
- Visual: token semantik + tabel kontras terukur §2.2–2.3 (termasuk penolakan
  teks `#E9B44C` 1,89:1); ritme antar-kelompok ≥2× §3; larangan kartu
  selevel/gradien/glass §4; chevron `flex:none` §9.
- Grafik: slot ketuk selebar kolom + panel detail tetap §1.3.2; hari kosong
  ≠ hari nol §1.3.3; caption wajib §1.3.4; sumbu nol; kamus Disetujui vs
  asal-data impor §2.2; tiga jenis empty state §2.3 (isinya, bukan tombolnya).

## K. Konflik antar-spec — wajib direkonsiliasi integrator sebelum kode

Ruling yang direkomendasikan gerbang ini; integrator boleh memilih lain asal
satu keputusan tertulis dan ketiga spec diselaraskan, bukan implementer
menebak di kode.

- **K1 Donut di Beranda.** IA §3: kartu biaya+donut dihapus semua role, angka
  ringkas di sekunder, utuh di Laporan Sparepart. Visual §3/§5: kartu biaya
  ramping donut Ø88/96px tetap di Beranda. Grafik §1.6: donut 72–88px +
  sparkline bersyarat + basis tertulis. **Ruling: IA menang di Beranda**
  (persen bukan pemakaian anggaran tidak layak jadi elemen visual; kritik 7
  + Cindy hierarki terbalik). Donut visual/grafik hanya di Laporan
  Sparepart; degenerat 100%/0% memakai kalimat grafik §1.6.3, bukan bilah
  kemajuan visual §5 (bilah 100% sama sepelenya); sparkline dihapus dari
  kartu (visual), tren tinggal di grafik Laporan; persen selalu lebih kecil
  dari angka rupiah, basis satu baris wajib.
- **K2 Badge 1000.** IA §0.1: badge angka total persis, tidak `99+`, sebagai
  bukti keselarasan. Visual §8: badge boleh `99+` (mengikuti Cindy "badge
  1000 berhenti bermakna"). **Ruling: visual menang di lonceng (`99+`), IA
  menang di bukti** — total persis 1000/994 tetap di baris Beranda, judul
  `#peringatan`, dan probe API. Contoh isi baris visual §8 (982 stok dulu,
  tiga kelompok, angka contoh) kalah dari IA §4.1: total + dua kelompok
  teratas menurut prioritas antrean, agar stok habis tidak menenggelamkan
  input/kalibrasi.
- **K3 Laporan: halaman vs satu layar.** IA §6.3: `#laporan` +
  `-utility/-poc/-sparepart`, baris navigasi berketerangan, bukan tab.
  Grafik §1: satu urutan Ringkasan tanpa memetakan sub-halaman; §2.4 label
  Laporan tunggal. **Ruling: IA menang**; hierarki/grafik/tabel grafik
  berlaku per halaman laporan. Grafik §2.4 ditulis ulang mengikuti peta IA
  (ini syarat lulus ulang grafik-copy).
- **K4 Unduh.** IA §6.3: blok Unduh terbuka di bawah `#laporan` saja
  (Harian/Bulanan + Excel utama, CSV/PDF/Cetak sekunder). Grafik §1.5: satu
  baris tombol "Unduh laporan" membuka sheet; desktop tombol kecil sejajar.
  Visual §10: aksi sekunder berbingkai. **Ruling: grafik menang bentuknya**
  (satu baris + sheet, paling sekunder), IA menang tempatnya (hanya
  `#laporan`, tidak diduplikasi di halaman bagian); state periode/tanggal
  tetap di URL IA §2.3 dan sheet membacanya, bukan state tersembunyi.
- **K5 Perlu perhatian: halaman vs sheet.** IA P5/§4.2: lonceng dan baris
  Beranda → halaman `#peringatan`, popover/sheet daftar dihapus. Visual §9:
  Perlu perhatian sebagai sheet bawah. **Ruling: IA menang** (satu pintu,
  daftar 1000 item bukan sheet); aturan sheet visual §9 berlaku untuk Semua
  modul, Profil, Input cepat, dan sheet unduh K4. Aturan chevron visual
  berlaku di baris halaman perhatian.
- **K6 Urutan Beranda.** IA §3: sapaan → baris perhatian → hero → sekunder.
  Visual §3 contoh: kepala → kartu fokus → baris perhatian → utility →
  biaya. **Ruling: IA menang**; baris perhatian satu baris tipis di atas
  hero tidak mendominasi, dan kartu biaya Beranda gugur oleh K1 sehingga
  contoh visual §3 harus ditulis ulang.
- **K7 Redaksi pembacaan terkunci.** IA §5.1/visual §7: "Pembacaan terakhir
  4 Des: 463,09 kWh (terkunci, koreksi lewat Riwayat Utility)". Grafik §2.1:
  tiga kalimat per field + kamus melarang variasi "koreksi lewat…", frasa
  tunggal "Koreksi di Riwayat Utility". **Ruling: bentuk pendek IA per
  field** (lima field × tiga kalimat = form membengkak), kalimat panjang
  grafik hanya untuk banner multi-meter dan penolakan duplikat server;
  frasa koreksi tunggal mengikuti kamus grafik di semua tempat.
- **K8 Hari ini di grafik.** IA §6.3 "batang hari ini beraksen kuning" vs
  grafik §1.3.1 penanda kuning di bawah label + teks "Hari ini", batang
  tidak dicat emas. **Ruling: grafik menang** (aksen tipis, bukan seri lain).
- **K9 Periode grafik vs tabel.** IA: grafik 14 hari dan "angka grafik sama
  persis dengan tabel". Grafik: grafik 14 hari, tabel 7 hari §1.4.
  **Ruling: selaraskan per halaman** — Ringkasan grafik 14 hari + tabel
  meter; Laporan Utility grafik 14 hari + tabel 14 hari pola dua-baris;
  tabel 7 hari hanya untuk ringkasan 7 hari role non-manajemen. Tidak ada
  tabel yatim yang periodenya beda dari grafik di atasnya.
- **K10 Navigasi Management.** IA §7.1: Management lima slot rata tanpa
  tombol Input tengah (slot Stok). Visual §0/§6: tombol tengah Input cepat
  untuk semua. **Ruling: IA menang**; visual menambahkan pengecualian ini
  agar tidak ada sheet kosong "peran Anda tidak menginput".
- **K11 Label + ikon modul.** IA §7.2 pengelompokan Pantau/Input/Riwayat/
  Laporan/Sistem dan label rute menang atas grafik §2.4. Tabel ikon visual
  §6 belum mencakup Riwayat POC, Laporan Utility/POC/Sparepart, Pengguna,
  Buat Akun, Impor, Pengaturan, Catatan Perubahan, dan memakai nama
  "Monitoring Stok/Input Pemakaian" yang beda dari judul IA; contoh ikon IA
  (`gauge-history` dsb.) kalah dari nama Lucide konkret visual + aturan
  verifikasi versinya. Integrator melengkapi ikon unik untuk semua rute IA
  dengan label persis sama di menu, judul halaman, dan pencarian global.
  IA sendiri belum memberi slug Catatan Perubahan (rute tabel §2.1 tidak
  ada, §7.1 menyebut `audit`) — tetapkan satu slug.
- **K12 Tab filter: semantik + target.** Visual §10 satu komponen pil
  `role="tablist"` tinggi 40px, target ≥44px "lewat padding wadah". IA P2:
  filter dataset sama, state di URL. **Ruling: bentuk pil visual, semantik
  filter** (`aria-pressed`/radiogroup, bukan tablist tanpa tabpanel), target
  ketuk tiap pil ≥48px mengikuti IA §4.1/§7.2 — padding wadah tidak
  memperbesar target pil.
- **K13 Chip stok + kosong hero.** Chip per baris mengikuti IA §6.1 (hanya
  defisit/belum ditetapkan/menipis di filter Semua), lebih tepat dari
  visual §8/grafik kamus yang hanya menyebut kasus semua-habis. Hero tanpa
  data tetap L1 berisi keadaan kosong anggun visual §8 (bukan menyusut L4
  seperti sub-kartu sekunder), agar fokus role tetap terbaca; IA §3 hero
  SPV/Management multi-angka wajib dibuktikan screenshot satu angka dominan,
  bukan tile seragam berkostum hero.
- **K14 Affordance input di pantau/laporan.** IA P3 nol affordance input di
  Monitoring/Stok/Riwayat/Laporan/Kalibrasi, tetapi IA §9 empty-state
  memberi tombol Input terkait dan grafik §1.3.3/§2.3 memberi tombol Input
  Utility/Stok/Pemakaian dari Laporan/empty. **Ruling: P3 menang di
  pantau+laporan** (teks jalan keluar tanpa tombol; pintu input tetap Input
  cepat + hero Beranda + baris perhatian). Bila integrator mengecualikan
  empty-state riwayat, pengecualian itu ditulis eksplisit di probe IA §10.2,
  bukan diam-diam.
- **K15 Delta berwarna.** Visual §0 delta kecil berwarna (pola referensi)
  vs grafik §1.2 kata Naik/Turun + basis tanggal wajib, merah hanya bila
  melewati batas/anggaran. **Ruling: grafik menang**; warna tidak pernah
  satu-satunya pembawa arti, merah tetap bahaya sesuai token visual §2.1.

## Syarat sebelum kode

1. Integrator menulis keputusan K1–K15 (atau alternatifnya) ke ketiga spec
   sampai tidak ada dua jawaban untuk satu layar; grafik-copy §2.4 + K14
   dinilai ulang gerbang ini.
2. Bukti fase implementasi sesuai mandat: screenshot berdampingan
   sebelum/sesudah 360px + 540px terang/gelap tiap layar utama, probe IA
   §10.2, uji tabel/grafik/donut/grep copy grafik §3, dan bukti logika sama
   (angka kunci, validasi meter mundur + POC negatif menolak, notifikasi
   1000/994, kebasian tampil). Spec lulus bukan bukti layar lulus.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan gerbang ini | Bukti |
|---|---|---|---|
| UI Finish Gate Reviewer (role) | PASS hanya bila layar mengomunikasikan produk + alur utama tanpa filler generik; HOLD bila temuan kritis tersisa; bukti sebelum opini | Grafik-copy TIDAK LULUS karena §2.4 membangun ulang menu merangkap; IA/visual LULUS bersyarat rekonsiliasi tertulis | Verdict + K1–K15 di dokumen ini |
| design-review | Squint test hierarki; spasi ritme konsisten; ikon satu keluarga; radius berskala; status warna konsisten | Menilai hero/tile, ritme 8/24/32, ikon unik belum lengkap K11, tingkat kartu visual §4 | §Bukti, K11, K13 |
| web-quality-audit | Kontras WCAG AA terukur; target sentuh mobile; CLS; aria-live; jangan jadikan skor agregat bukti | Menerima tabel kontras visual sebagai bukti; menolak target pil 40px K12; skeleton IA §9 + panel detail tetap grafik §1.3.2 anti-CLS | K12, Keep |
| better-interface | Trigger HIGH: arti hanya warna, target/fokus, konten terpotong tanpa jalan ke nilai penuh, gerak tanpa reduced-motion; bukti file:baris | Delta wajib kata+basis K15; baris perhatian terpotong wajib aria-label penuh IA §4.1; semantik filter K12; reduced-motion IA/grafik dipertahankan | K12, K15, §Bukti |
