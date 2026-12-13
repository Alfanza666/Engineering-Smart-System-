# Gerbang 3 — UI Finish Gate ESS Fase 3 (penilai independen, bukan pembuat)

Role: UI Finish Gate Reviewer (`agency-agents/design/design-ui-finish-gate-reviewer.md`).
Tanggal: 13 Desember 2026 (WITA). Dinilai: 6 spec Fase 3 (ui-designer, ux, brand,
tipografi, grafik, copy), `mockup/beranda-390.html` dirender sendiri via
Playwright/Chromium lokal → `gerbang3-mockup-390.png` (frame 390×829, diukur,
bukan diklaim), berdampingan referensi owner `~/workspace/user/files/209977_3_e246.png`
(dilihat langsung). `main.go` dan spec pembuat tidak diedit.

**Lensa produk:** ESS = alat operasional plant Banjarmasin, satu tangan jempol
390px. Objek baca-pertama Beranda = "apa yang menunggu tindakan saya" (antrean),
lalu 4 angka utility hari ini. Bukan dashboard SaaS generik, bukan etalase.

## Format laporan owner — 7 poin

### 1. Tujuan
Memutuskan apakah spec Fase 3 + mockup cukup matang dan tidak saling bertabrakan
untuk diimplementasikan Fase 4 di semua rute, dengan rasa referensi owner tanpa
menyalin isi karangannya (CM/PM/WO/budget/alarm), dan H1/L3 + M4/L1/L2 tertutup
di tingkat spec dengan syarat uji Fase 4 yang bisa diuji.

### 2. Temuan / akar masalah

**Yang sudah benar dan dipertahankan (Keep):**
- Referensi tidak disalin isinya: spec-ui §5 menolak tertulis Active
  Maintenance/Overdue PM/WO 92%/budget Rp18,5jt/alarm CP-02/palet teal/foto
  pabrik/label Inggris/angka contoh; brand §1 dan copy/UX menegaskan CM/PM/WO
  HOLD. Yang diambil hanya rasa: kartu putih radius lembut, chip ikon pastel,
  angka besar vs label kecil, pill status berlabel, bottom nav aksi tengah.
  Mockup juga bersih dari isi karangan itu (angka "—", bukan angka contoh).
- Token peran + kontras terhitung (spec-ui §2.1, brand §4), kerangka pagehead
  anti-tumpang-tindih (§3.2), antrean berkelompok satu hitungan (UX §4B),
  pencarian ternormalisasi + 3 sebab kosong (UX §4E), kamus final + normalisasi
  tampilan L2 (copy §A/§C), grafik jujur hari kosong ≠ nol (grafik D1–D11),
  skala tipografi kecil bernama peran (tipografi §1). Ini bukan template
  generik: setiap keputusan terikat benda ESS nyata (LWBP/WBP, Gudang 4000,
  Admin Sparepart, kalibrasi terlambat, POC).

**Yang gagal — mockup tidak membuktikan spec-nya sendiri** (bukti
`gerbang3-mockup-390.png` + ukur DOM):
1. **Urutan Beranda salah menurut UX**: mockup = sapaan → tile → Biaya →
   Utility → Perlu perhatian paling bawah (mockup:55–68). UX §4B mengikat
   antrean tepat di bawah sapaan, di atas KPI (spec-ux:106,200), dan UX §6
   menyatakan antrean menang bila bertabrakan dengan kepadatan. Mockup
   mengikuti spec-ui §3.4 — konflik antar-spec yang belum diputus pembuat,
   dan objek baca-pertama produk tenggelam di bawah lipatan.
2. **Warna makna dilanggar mockup sendiri**: chip kategori kuning/oranye/hijau
   (mockup:56–59, `#FFF4D6/#FDECE4/#E4F2E9`) = tabrakan A4 yang brand §4.3
   perintahkan dinetralkan; pill "Anggaran belum diatur" hijau sukses
   (mockup:61) padahal keadaan netral; pill "Menipis" hijau (mockup:68)
   padahal peringatan; tren turun hijau/tren naik merah danger `#B3261E`,
   bukan keputusan owner tren merah dua arah + panah (grafik §4.7, UX §5).
3. **Tidak ada grafik sama sekali**: kartu Pemakaian Utility dan Biaya hanya
   berisi kalimat penjelas ("Grafik biaya per hari; hari kosong = …").
   Keadaan wajib grafik §1/§7 (penuh, parsial 4 hari, 1 hari, kosong di
   tengah, lintas bulan, donut >100%, donut tanpa anggaran, 320+390,
   terang+gelap) tidak satu pun termockup — spec-grafik:351 sendiri mengakui
   "Mockup belum dibuat". Donut/sparkline/batang tidak bisa dinilai dari teks.
4. **Ikon dan logo diganti glif placeholder**: chip berisi huruf L/A/G/S,
   topbar/nav berisi ☰ ⌕ ◉ ⌂ ◔ ▤, logo login teks "ESS" 800. Rasa referensi
   (ikon garis dalam chip pastel, logo owner) tidak terbukti; brand §3
   mewajibkan aset logo existing, spec-ui §2.3 satu library ICON2. Mockup
   seperti ini tidak bisa jadi acuan berdampingan untuk owner.
5. **Tipografi/copy mockup melawan spec-nya**: h1 terukur 20px Inter (spec
   tipografi: 18px Space Grotesk), angka 17px/700 (spec: 16px/600 Inter
   tabular), input 14px (spec: 16px anti-zoom), judul kartu Title Case
   "Biaya Sparepart/Pemakaian Utility" (copy:82,181 sentence case),
   "Lihat semua" (copy:182 "Lihat semua perhatian"), seg terukur 36px tanpa
   area sentuh 44px.
6. **Tile utility tenggelam**: permukaan `--field` tanpa border/bayangan di
   atas `--bg`, bukan kartu putih seperti referensi; tren "↓ — vs kemarin"
   membungkus 2 baris, sub Listrik membungkus, tinggi isi tile tidak rata.
   Spec-ui tidak mendefinisikan permukaan tile Beranda yang berdiri sendiri
   (di dalam kartu atau kartu sendiri) — celah spec, mockup mengisinya
   dengan pilihan terlemah.
7. Label "Input" mockup utuh di dalam nav 64px (terukur bottomGap 7px,
   lingkaran terangkat 10px) dan "Monitoring" muat — bagian ini lulus ukur.

**Konflik antar-spec yang ditemukan** (diputus di poin 3): badge item vs grup;
emas (rata-rata vs hari ini vs aksen brand); chip kategori (pastel per hue vs
netral); splash 1200ms vs ±5 detik owner; skala/font angka (spec-ui vs
tipografi); caps label; donut tanpa anggaran (sembunyi vs basis permintaan);
posisi/jumlah baris antrean; tren hijau-merah vs merah dua arah; 404 ber-shell
vs tanpa; rute admin non-admin; radius (hanya spec-ui yang mengatur).

### 3. Keputusan — konflik diputus (mengikat Fase 4, alasan tertulis)

| Konflik | Keputusan | Alasan |
|---|---|---|
| Badge antrean | **Jumlah item**, titik biru `--primary` (UX §3.1 + brand §4.5) | Gerbang 1 H2 sudah mengunci lonceng = item; mengubah ke grup memerahkan gerbang lulus. Biru karena "menunggu" ≠ bahaya. |
| Emas | Di dalam grafik: **hanya hari ini/titik terakhir**, berlabel caption (grafik D7). Di luar grafik: hanya tick nav aktif/ring avatar/ikon di atas biru (brand §4.1). **Emas = garis rata-rata (spec-ui:69) DITOLAK** | Satu warna satu makna per permukaan; rata-rata dibedakan pola putus + label (grafik §4.7), bukan hue kedua yang sama dengan hari ini. Batang hari ini emas adalah penanda data berlabel, bukan bidang status — pengecualian brand yang dicatat di sini. |
| Chip kategori | **Netral keluarga `--accent-soft/--accent-ink`**, dibedakan ikon+label (brand §4.3). Chip pastel per hue spec-ui §2.1 dan "warna meter untuk chip" grafik §4.7 DITOLAK untuk chip/pill | Kuning listrik/oranye gas/hijau solar terbaca sebagai penilaian status. Warna seri hanya hidup di dalam grafik berlegenda. |
| Splash | **±5 detik owner dipertahankan** (UX §4F3 + brand §5), syarat: data/login jalan paralel, ketukan/Tab pertama mengakhiri seketika, Lewati ≥44px satu-satunya fokus, reduced-motion tanpa splash, sekali per sesi. **Batas 1200ms spec-ui:367 DITOLAK** | Keputusan owner di changelog mengalahkan preferensi spec; yang dilarang adalah menahan, bukan durasi — dan itu teruji (poin 4). |
| Tipografi | **Spec tipografi menang** atas spec-ui §2.3: maks 18px, h1 18 Space Grotesk, angka 16/600 Inter tabular, label form 13/600 | Kritik owner font besar/ramai + audit 45 literal/800×5 adalah bukti; spec-ui mempertahankan skala lama yang dikritik. |
| Caps | Caps mono 12px **hanya** grup nav/sheet, `th` laporan, label seksi form (tipografi §6); dilarang di judul kartu/pill/tombol (spec-ui anti-eyebrow tetap berlaku di sana) | Dua aturan sebenarnya tidak bertabrakan bila wilayahnya dibatasi tertulis seperti ini. |
| Donut tanpa anggaran | **Tampil basis permintaan terlabel eksplisit** (grafik §4.3), bukan disembunyikan (spec-ui §3.4 DITOLAK) | Basis permintaan adalah data nyata Fase 2; menyembunyikannya menghilangkan fakta, menampilkannya tanpa label yang karangan — labelnya yang wajib. |
| Antrean Beranda | **Tepat di bawah sapaan, maks 4 baris grup** + "+N kelompok lainnya" (UX §4B); maks 3 di bawah spec-ui:289 DITOLAK | Objek baca-pertama produk; Beranda boleh scroll pendek. |
| Tren | **Merah dua arah + panah + teks arah/basis** (grafik §4.7, keputusan owner); hijau-turun spec-ui/brand contoh DITOLAK | Keputusan owner tercatat; arah dibaca panah/teks, bukan hue — konsisten buta warna. |
| Radius | `--r-card:24 = padding 12 + --r-tile:12`, field/tombol 12, chip 10, pill hanya status/seg (spec-ui §2.2) **DITERIMA** | Konsentris terukur dan rasa referensi lembut; pengecualian no-slop dicatat spec-ui sendiri. Syarat: tile Beranda berdiri sendiri = permukaan kartu putih + bayangan kartu (bukan `--field` tenggelam) agar setara referensi. |
| 404 | Di dalam shell bila sudah masuk, **nol** `aria-current`, hash dipertahankan + disebut, **Kembali ke Beranda** + **Buka Semua modul** (gabungan spec-ui §4 + UX §4F4; mockup tanpa shell DITOLAK) | Pengguna tidak kehilangan navigasi; tautan rusak tetap terlihat rusak. |
| Rute sistem non-admin | Beranda + pesan "Layar itu khusus Administrator." (UX §4A); kartu terkunci + tombol keluar hanya untuk fitur kerja (Input Stok, Pemakaian, Input Utility) | Rute sistem tidak perlu membocorkan strukturnya; fitur kerja yang ditolak wajib memberi jalan keluar. |
| Seg periode | Visual boleh 36px **hanya bila area sentuh terukur 44px** (UX §4G); mockup 36px polos gagal | Target sentuh adalah ukuran terukur, bukan kesan. |
| Koreksi merek L2 | Kata umum/satuan jalan; **semua koreksi merek (Schneider/Dixell/Krisbow/Excellent/A&D) DITAHAN sampai owner konfirmasi** — tampilan apa adanya + laporan owner. Usulan copy:77 menampilkan tebakan merek DITOLAK | Menampilkan nama merek tebakan = data karangan di layar operator; A&D sudah ditahan copy sendiri, perlakuannya diseragamkan. |

### 4. Spesifikasi / verdict per area

| Area | Verdict | Dasar |
|---|---|---|
| Rasa referensi tanpa salin isi | **LULUS** (spec) / **TIDAK LULUS** (mockup) | Penolakan tertulis lengkap; mockup tanpa ikon/logo/grafik tidak membuktikan rasa |
| Token & hierarki semua rute | **LULUS BERSYARAT** | Token peran + pagehead + shell konsisten 16 rute; syarat = keputusan poin 3 diterapkan, tile Beranda permukaan kartu |
| UX: navigasi, antrean, alur role, M4, L3 | **LULUS BERSYARAT** | Definisi M4 §4E/L3 §4F lengkap dan teruji; syarat = koordinator menyalin definisi ke matriks (matriks masih BLOCKED-DEFINISI untuk L3) sebelum Hana menutup ID |
| Brand & warna | **LULUS BERSYARAT** | A1–A7 tertutup keputusan; syarat = chip netral + emas terbatas benar-benar diterapkan, logo aset owner |
| Tipografi | **LULUS** | Skala/bobot/line-height/tabular/caps/input 16px semua grep-able; menang atas spec-ui §2.3 |
| Grafik | **LULUS** (spec) / **TIDAK LULUS** (mockup) | D1–D11 jujur dan lengkap; nol keadaan grafik termockup |
| Copy: kamus L1, normalisasi L2, empty/error, tombol | **LULUS BERSYARAT** | Kamus final semua permukaan termasuk ekspor/notifikasi server; syarat = koreksi merek ditahan (poin 3) |
| H1 (header tumpang tindih/overflow semua rute) | **LULUS BERSYARAT** (spec) | Pagehead membungkus §3.2 + aturan overflow §6.1 menutup akar; belum terbukti implementasi — itu Gerbang 4 |
| Slop template generik | **LULUS** | Tidak ada hero/gradasi/glass/badge dekoratif/metrik karangan; setiap pola terikat benda ESS. Mockup placeholder glif adalah kekurangan bukti, bukan slop arah |

**Verdict gerbang: TIDAK LULUS (HOLD) — khusus mockup sebagai bukti.**
Spec set lulus bersyarat dengan keputusan poin 3 mengikat. Fase 4 **tidak
dimulai** sebelum wajib-perbaiki mockup di bawah selesai dan dinilai ulang
cepat oleh penilai yang sama (bukan mengulang seluruh gerbang).

**Wajib perbaiki sebelum Fase 4 (mockup saja, bukan spec):**
1. Satu layar Beranda 390px sebagai kode nyata dengan data contoh struktur
   yang sama persis urutannya dengan keputusan: sapaan → antrean (≤4 grup,
   chip "{N} item") → 4 tile utility permukaan kartu putih → Biaya sparepart
   dengan donut basis permintaan terlabel + sparkline → Pemakaian utility
   dengan batang 14 hari parsial 4 hari (grafik §4.9 persis: 10 slot
   putus-putus, emas hari ini, caption cakupan). Ikon ICON2 asli dalam chip
   netral, logo owner asli, tipografi spec (18/15/16), sentence case,
   "Lihat semua perhatian", pill makna benar, tren merah dua arah berpanah.
2. Keadaan grafik sisanya dalam mockup yang sama: 1 hari, kosong di tengah
   (garis putus G4), donut >100% berlabel "Lewat anggaran", pada 320px dan
   390px, terang dan gelap.
3. Screenshot berdampingan mockup vs referensi owner dilampirkan; penilai
   melihat sendiri sebelum Fase 4 dibuka.

**Syarat teruji Fase 4 (lulus bersyarat di atas hanya sah bila ini hijau):**
- Probe overflow semua 16 rute + login + 404 pada 320/390/540/1024/1440 +
  zoom 200%: `scrollWidth ≤ clientWidth`, nol teks bertumpuk, label Input
  utuh terukur di dalam viewport di atas safe-area.
- Antrean: data campuran per role → baris grup, badge item biru, panel
  lonceng, `#peringatan`, `/api/notifications` count sama persis; kosong
  tenang ≠ gagal muat terbukti terpisah.
- M4: ORING/O-RING/o ring/GK230077 ketemu; 3 sebab kosong di 7 permukaan;
  **Hapus pencarian** mengembalikan daftar + fokus. L1: grep 0 hit istilah
  terlarang copy §7a di layar/aria/ekspor/audit/template. L2: nama tampil
  §C di semua permukaan, data induk tak berubah, merek tebakan tidak tampil.
- L3/H1: login + ganti sandi tanpa nav yang bisa difokus; splash tidak
  menunda request dan berakhir pada ketukan pertama (diukur, bukan durasi);
  hash acak = 404 berhash utuh nol aria-current; periode/tab/filter bertahan
  refresh + Back/Forward; nav aktif tepat satu per permukaan di 16 rute.
- Grafik: judul = aria = caption satu rentang; hari kosong berpenanda bukan
  nol; garis putus di hari kosong; donut menyebut basis+bulan+pembilang/
  penyebut; persen menyebut basis setara; label tidak bertumpuk di 320.
- Grep tipografi/brand: nol `font-size` literal di luar token, nol 800, nol
  `line-height:…px`, nol tracking negatif, nol `--gold` di pill/bar/msg/req,
  nol hue chip kategori di luar keluarga aksen, input terhitung 16px di 390.
- Screenshot baru 320/390/540/desktop × terang/gelap semua rute berubah,
  ditinjau Luna + penilai independen; regresi Gerbang 1–2 tetap hijau.

### 5. Bukti — pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan penilai | Bukti yang bisa dicek |
|---|---|---|---|
| UI Finish Gate Reviewer (agency-agents) | Nilai implementasi/mockup nyata, bukan brief; HOLD bila temuan kritis, jangan lunakkan jadi nice-to-have; setiap temuan = perubahan teramati + syarat verifikasi | HOLD khusus mockup; spec lulus bersyarat; wajib-perbaiki 3 butir + syarat Fase 4 terukur | Dokumen ini poin 2–4; `gerbang3-mockup-390.png` render sendiri |
| design-review | Konsistensi komponen (radius/warna/ikon satu sistem), hierarki squint test, status warna konsisten, target sentuh ≥44, screenshot temuan | Antrean tenggelam = hierarki gagal; chip/pill makna salah; seg 36px gagal; glif placeholder ≠ satu library ikon | Ukur DOM: seg 36px, h1 20px, angka 17/700, tile 86px×4, nav 64px, label Input bottomGap 7px |
| web-quality-audit | Kontras AA 4,5:1, jangan warna-saja, fokus terlihat, target ≥48/44, bukti runtime dipisah dari hipotesis sumber | Kontras token spec diterima karena terhitung; makna warna mockup ditolak karena warna-saja/berlawanan; klaim mockup dipisah dari klaim spec | spec-ui §2.1 tabel kontras; screenshot + ukur Playwright sesi ini |
| better-interface | Trigger eskalasi: makna warna-saja, konten terpotong tanpa jalan, kontras gagal = HIGH; bukti file:line; peringkat dampak; review tanpa mutasi | Pill hijau untuk netral/menipis dan chip hue kategori = makna warna-saja HIGH; tidak ada file pembuat diedit | mockup:56–68; spec-ux:106; spec-ui:69,367; copy:77,181–182 |

Referensi owner vs mockup berdampingan: referensi = topbar logo+ikon, sapaan,
4 KPI kartu putih chip pastel berikon, kartu budget donut, 4 tile utility,
workload, alerts, bottom nav FAB tengah. Mockup mempertahankan kerangka itu
dalam palet biru owner (benar), tetapi kehilangan ikon, donut, grafik, dan
urutan urgensi — jadi rasa belum terbukti, arah tidak salah.

### 6. Risiko & yang belum terverifikasi
- Definisi H1/L2/L3 di matriks masih BLOCKED-DEFINISI; spec Fase 3 memberi
  definisinya (H1 spec-ui §6, L2 copy §C, L3 UX §4F) tetapi koordinator wajib
  menyalinnya ke `matriks-temuan.md` — tanpa itu Hana tidak boleh menutup ID
  walau implementasi selesai.
- Mockup revisi belum ada; penilaian ulang wajib-perbaiki belum terjadi.
  Desktop mockup (frame 900px) hanya shell kasar, belum dinilai sebagai bukti
  hierarki desktop — dinilai di Gerbang 4 dari implementasi.
- Kontras chip netral dan label mono 12px di gelap belum terverifikasi visual
  (spec tipografi sendiri menandainya); wajib screenshot gelap Fase 4.
- Keputusan tren merah dua arah dan splash ±5 detik bersandar pada catatan
  changelog yang dikutip UX §5; bila owner mengubahnya, poin 3 berubah di dua
  baris itu saja.

### 7. Langkah berikut / gerbang
1. Pembuat mockup memperbaiki 3 wajib-perbaiki poin 4 (mockup saja; spec
   tidak ditulis ulang, keputusan poin 3 yang berlaku bila spec bertabrakan).
2. Penilai yang sama menilai ulang mockup revisi berdampingan referensi →
   LULUS membuka Fase 4, atau HOLD dengan temuan tersisa yang spesifik.
3. Koordinator menyalin definisi H1/L2/L3 + M4 ke matriks sebelum integrator
   mulai; Hana menulis uji penutup dari syarat Fase 4 poin 4 (RED dulu).
4. Fase 4 mengimplementasikan semua rute mengikuti keputusan poin 3;
   Gerbang 4 = screenshot 320/390/540/desktop + probe syarat poin 4 +
   regresi Gerbang 1–2, dinilai Finish Gate + Accessibility + Hana sendiri-sendiri.
