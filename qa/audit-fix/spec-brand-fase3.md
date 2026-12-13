# ESS Fase 3 — Spec Brand Guardian (lembar identitas + aturan warna)

Tanggal: 13 Des 2026 · Role: Brand Guardian (`design-brand-guardian`) · Basis: ESS v1.6.0
(`main.go:1258` meta `ess-version` 1.6.0). **Spec saja — dokumen ini tidak mengedit
`main.go`; integrator Fase 4 yang menerapkan.**

## 1. Tujuan & batas

Satu lembar identitas yang bisa dieksekusi integrator tanpa menebak: logo owner yang
sudah ada dipakai apa adanya (tidak digambar ulang, tidak di-recolor, tidak diganti
mark baru), palet Sari Roti biru–putih–kuning/emas–merah dengan **satu warna satu
makna**, dan pasangan warna status vs brand yang tidak ambigu di login, Beranda,
halaman dalam, dan splash, terang maupun gelap.

Di luar batas: mengubah logo, menambah warna brand baru, mengaktifkan CM/PM/WO
(HOLD), mengubah rumus/data. Referensi owner `~/workspace/user/files/209977_3_e246.png`
dipakai untuk **kepadatan kartu, hierarki, dan pola pill status berikon+label** saja;
palet teal, logo heksagon teal, badge notifikasi merah, foto pabrik di header, copy
Inggris, dan modul PM/WO pada gambar itu **ditolak** — bukan identitas ESS.

## 2. Bukti yang dibaca (bukan klaim)

- Aset logo existing di `assets/icons/`: `logo-login.png`, `logo-horizontal.png`,
  `logo-dark.png`, `icon-192.png`, `icon-512.png`, `icon-maskable-512.png`,
  `apple-touch-icon.png`, `favicon-32.png`, `favicon-16.png`; splash
  `assets/splash-light.mp4` + `splash-light-poster.jpg`, `assets/splash-dark.mp4` +
  `splash-dark-poster.jpg`; font `assets/fonts/` (Inter, Space Grotesk, JetBrains Mono).
- Isi logo (dilihat langsung): huruf ESS biru dengan E berbentuk gear, palang
  horizontal emas menembus huruf, kotak merah kecil di kanan atas S terakhir, teks
  "ENGINEERING SMART SYSTEM". Varian gelap: huruf putih, palang emas dan kotak merah
  tetap. Warna ter-sample dicatat spec sebelumnya (`qa/logo-pwa-design-spec.md` §1):
  biru `#00268B` (≈ token `#00268C`), emas logo `#F5B52F`, merah logo `#DF2935`.
- Token saat ini dibaca dari `main.go:1289–1346` (terang + gelap), pemakaian logo
  `main.go:1347–1359`, splash `main.go:1360–1365`, manifest
  `assets/manifest.webmanifest` (`theme_color #00268C`, `background_color #EFF3F9`).
- Screenshot **existing** yang dirujuk (tidak ada screenshot baru dibuat untuk spec
  ini): `qa/audit-fix/fase1-beranda-390.png`, `fase1-kalibrasi-390.png`,
  `fase2-stok-390.png`, `hana-g1-kalibrasi-terlambat-390.png`,
  `qa/logo-pwa/login-390.png`, `qa/logo-pwa/splash-390.png`,
  `qa/logo-pwa/beranda-390.png`. Bukti visual Fase 4 wajib dibuat ulang setelah
  implementasi (lihat poin 6), bukan memakai ulang file-file ini sebagai bukti baru.

Temuan ambigu yang harus ditutup Fase 4 (bukti baris `main.go` v1.6.0):

| # | Ambiguitas | Bukti |
|---|---|---|
| A1 | Emas aksen ≈ kuning peringatan: `--gold #E9B44C` vs `--warning #B7791F`; di gelap `--warning #E3B341`, `--warning-soft` = `--gold-soft #3A2F14`, `--warning-ink` = `--gold-ink #F2CE84` (identik) | `main.go:1292,1295,1325,1329` |
| A2 | Bar anggaran "mendekati batas" memakai `--gold` (makna peringatan, token aksen) | `main.go:1480` `.bar.near` |
| A3 | Tanda wajib `*` memakai `--gold-ink` (terbaca peringatan) | `main.go:1789` `.req` |
| A4 | Chip kategori menabrak status: listrik kuning, gas/tunggu oranye `#B44A22`, solar hijau = warna sukses | `main.go:1304–1314` |
| A5 | Tiga merah: logo `#DF2935`, tren `#E30613`, bahaya `#B3261E` | spec logo §1; `main.go:1292,1296` |
| A6 | Latar tidak selaras: `--bg #F2F5FA`, `--splash-bg #F5F5F4`, manifest `background_color #EFF3F9`; gelap `--bg #0B1220` vs `--splash-dark #101216` | `main.go:1290,1293,1323`; manifest |
| A7 | Logo sidebar berubah ukuran saat gelap (168px → 120px) | `main.go:1348,1358` |

## 3. Lembar identitas — logo

Sumber kebenaran tunggal: file di `assets/icons/` di atas. Tidak ada logo baru,
tidak ada redraw gear-E, tidak ada ekstraksi kotak merah/palang emas menjadi motif UI.

| Varian | File | Permukaan | Ukuran tampil |
|---|---|---|---|
| Login (bertumpuk + tagline) | `logo-login.png` | Terang: putih/`--bg` | `min(180px,56vw)`, sama di kedua tema |
| Login gelap | `logo-dark.png` | Gelap: `--bg` gelap / biru `#00268C` | Ukuran sama persis dengan varian terang |
| Header/sidebar | `logo-horizontal.png` (terang) / `logo-dark.png` (gelap) | Kartu putih / permukaan gelap | Lebar sama di kedua tema (tutup A7; pilih satu nilai, mis. 150px header, 168px sidebar) |
| Ikon aplikasi | `icon-192/512`, `icon-maskable-512`, `apple-touch-icon`, favicon 32/16 | Launcher/tab | Apa adanya; maskable tidak dipotong ulang |
| Splash | `splash-light/dark.mp4` + poster | Layar penuh | `object-fit:contain`, latar wadah menyamai tepi poster (poin 5) |

Aturan pakai (semua varian):

- Ruang bebas minimum = 25% tinggi logo di semua sisi; tidak ada teks/ikon/badge
  masuk ke ruang itu. Lebar minimum logo horizontal/bertumpuk 120px (di bawah itu
  tagline tidak terbaca → pakai ikon aplikasi saja, jangan perkecil logo bertagline).
- Dilarang: recolor (termasuk memutihkan/membirukan dengan filter CSS selain swap
  file varian resmi), stretch/aspek berubah, rotasi, drop-shadow/glow, outline,
  menaruh `logo-login`/`logo-horizontal` di atas biru/gelap (huruf biru hilang),
  menaruh `logo-dark` di atas putih/pastel, menaruh logo di atas emas/merah/foto ramai.
- Kotak merah dan palang emas **hanya hidup di dalam logo**. Keduanya bukan lisensi
  memakai merah/emas sebagai aksen dekoratif UI (lihat poin 4).
- `alt` tetap: "ESS — Engineering Smart System"; logo dekoratif di samping teks ESS
  yang sama memakai `alt=""` agar tidak dibaca dua kali.

## 4. Lembar identitas — palet & peran (satu warna satu makna)

Token dipertahankan dari v1.6.0 kecuali penegasan peran di kolom terakhir; nilai
baru hanya bila disebut eksplisit. Kontras dihitung dari nilai token (WCAG relative
luminance): putih di atas `#00268C` = 12,68:1; `#00268C` di atas `#E3E9FA` = 10,45:1;
`--gold #E9B44C` di atas putih = 1,89:1 (gagal teks), di atas `#00268C` = 6,70:1.

| Warna | Token terang / gelap | Satu makna | Boleh | Dilarang |
|---|---|---|---|---|
| Biru Sari Roti | `--primary #00268C` / `#2B4BC4`; `--primary-dark #001A63`/`#1D3796`; `--accent-soft #E3E9FA`/`#1D2C52` | **Identitas + aksi**: tombol utama, tautan, fokus, terpilih/aktif, info/menunggu | CTA, nav aktif, segmen terpilih, ring fokus, pill "Menunggu/Info", titik jumlah notifikasi, batang grafik utama | Menandai sukses/gagal; latar besar selain header/splash biru |
| Putih & permukaan | `--card #FFFFFF`/`#131C2E`; `--bg #F2F5FA`/`#0B1220`; `--ink #14213D`/`#E8EEF7`; `--muted #52657C`/`#A9B8CC` | **Permukaan & teks** | Kartu, latar halaman, teks utama/sekunder | Putih sebagai penanda status |
| Emas | `--gold #E9B44C` (kedua tema); `--gold-ink #7A5510`/`#F2CE84` | **Aksen brand saja** (gema palang logo), tanpa makna status | Garis/tick nav aktif (2px), ring avatar, border tipis mark, ikon di atas biru solid | Isi pill/chip/bar, latar kartu status, teks di atas putih, penanda "hampir batas", tanda wajib, grafik peringatan |
| Merah bahaya | `--danger #B3261E`/`#FF8A80`; `--danger-ink #8F1D16`/`#FFB4AB`; `--danger-soft #FBECEA`/`#3D1A17` | **Bahaya / terlambat / gagal / lewat batas** | Pill "Terlambat/Kritis/Gagal", pesan error, bar lewat batas, ikon segitiga bahaya | Badge jumlah notifikasi, dekorasi, CTA biasa, kategori (gas), tren turun yang membaik |
| Merah tren | `--trend-red #E30613`/`#FF7A72` | **Arah memburuk** pada angka tren saja | Panah ↑ + angka % pemakaian/biaya naik | Pill, latar, tombol, border kartu (itu wilayah `--danger`) |
| Kuning peringatan | `--warning #B7791F`/`#E3B341`; `--warning-ink #6B4A00`/`#F2CE84`; `--warning-soft #FBF3DC`/`#3A2F14` | **Peringatan / belum lengkap / mendekati batas** | Pill "Belum lengkap/Mendekati batas" **selalu dengan ikon ⚠ + label teks**, pesan warn, bar mendekati batas | Aksen dekoratif, kategori listrik, tanpa label (warna saja tidak cukup) |
| Hijau sukses | `--success #1E7A46`/`#4CC38A`; `--success-ink #14532F`/`#8FE3B8`; `--success-soft #E4F2E9`/`#123527` | **Selesai / normal / dalam batas** (status, bukan brand) | Pill "Selesai/Normal/Dalam anggaran", pesan ok, panah tren membaik | Kategori solar, dekorasi, CTA, identitas |
| Netral kategori | `--accent-soft` + `--accent-ink` (keluarga biru muda) | **Kategori modul/utility**, tanpa penilaian | Chip ikon Utility/Pemakaian/Stok/POC/Listrik/Air/Gas/Solar — dibedakan ikon+label, bukan hue | Hue kuning/oranye/hijau per kategori (tutup A4) |

Keputusan penutup ambiguitas (wajib Fase 4):

1. **Emas ≠ peringatan** (A1–A3): emas hanya garis/ring/ikon-di-atas-biru setipis
   aksen; tidak pernah menjadi bidang isi (fill) sebesar pill/bar/kartu. Peringatan
   selalu bidang `--warning-soft` + teks `--warning-ink` + ikon ⚠ + label kata.
   `.bar.near` pindah `--gold` → `--warning`; `.req` pindah `--gold-ink` → teks
   "(wajib)" `--muted` (atau `*` `--ink`), bukan warna status. `--gold-soft` tidak
   dipakai untuk permukaan status apa pun; bila tetap ada di token, hanya untuk
   latar mark/avatar kecil dan tidak berdampingan dengan pill peringatan.
2. **Merah bertiga dipisah peran** (A5): merah logo tidak pernah di-sample untuk UI;
   `--trend-red` hanya glyph panah+angka; semua status bahaya memakai keluarga
   `--danger`. Tidak ada merah keempat.
3. **Kategori netral** (A4): `--chip-listrik/gas/solar/tunggu/warn` diseragamkan ke
   keluarga `--accent-soft/--accent-ink` seperti chip util/stok/poc/air yang sudah
   benar; `--meter-gas #B44A22` dan `--meter-air #1D6FB8` sebagai warna seri grafik
   hanya boleh hidup di dalam grafik berlegenda label, tidak menjadi chip/pill.
4. **Status tidak pernah warna-saja**: setiap pill status = ikon + label kata +
   warna. Ini yang membuat kuning peringatan vs emas aksen, dan biru menunggu vs
   hijau selesai, tetap terbaca termasuk oleh pengguna buta warna merah–hijau.
5. **Jumlah notifikasi biru, bukan merah**: titik angka di lonceng/nav = `--primary`
   (ada yang menunggu perhatian ≠ bahaya). Merah hanya muncul di dalam daftar bila
   itemnya memang terlambat/kritis, dengan labelnya.

## 5. Konsistensi antarpermukaan (terang & gelap)

| Permukaan | Terang | Gelap | Yang harus sama |
|---|---|---|---|
| Splash | `splash-light.mp4`, wadah `--splash-bg` diselaraskan ke `--bg #F2F5FA` (tutup A6) | `splash-dark.mp4`, wadah `--splash-dark` diselaraskan ke tepi poster/`--bg` gelap `#0B1220` tanpa seam terlihat | Logo tidak melompat posisi/ukuran saat splash → login; tombol Lewati biru `--primary` teks putih; `prefers-reduced-motion` tetap tanpa splash |
| Login | `logo-login.png` di kartu putih, CTA `--primary` | `logo-dark.png`, CTA `--primary` gelap `#2B4BC4` teks putih (7,23:1) | Ukuran logo, posisi, dan hierarki identik; hanya file logo + token permukaan yang berganti |
| Beranda | Header logo horizontal/ikon + "ESS Plant Banjarmasin", kartu putih, pill status berlabel | Logo varian gelap, kartu `#131C2E`, pill keluarga soft gelap | Urutan makna warna sama; emas hanya tick nav aktif + ring avatar; tidak ada kartu berlatarkan emas/merah penuh |
| Halaman dalam (Utility, Stok, POC, Kalibrasi, Laporan, Pengaturan) | Judul `--ink`, aksen biru, status keluarga soft terang | Padanan gelap token yang sama | Satu keluarga pill di semua halaman (`.pill.ok/.warn/.wait/.bad`); tidak ada halaman dengan hue status sendiri |
| PWA/browser | `theme-color #00268C`, manifest `background_color` diselaraskan ke `#F2F5FA` | `theme-color` gelap `#0B1220` (sudah di `main.go:1281`) | Ikon launcher = aset existing; nama "ESS — Engineering Smart System" tidak berubah |

Tipografi pendamping identitas (existing, tidak diganti): Space Grotesk untuk
judul, Inter untuk isi, JetBrains Mono/tabular untuk angka — file di `assets/fonts/`.
Tidak ada font brand baru di Fase 3.

## 6. Contoh benar / salah + uji terima

Benar:

- Pill kuning muda berikon ⚠ bertuliskan "Belum lengkap" di Beranda; di sebelahnya
  ring avatar emas tipis — yang satu status, yang satu aksen, tidak tertukar karena
  bentuk + label.
- Bar anggaran 85% berwarna `--warning` berlabel "Mendekati batas"; 104% keluarga
  `--danger` berlabel "Lewat batas"; 60% `--primary` tanpa label status.
- Lonceng dengan titik biru "8"; membuka daftar, item kalibrasi terlambat berpill
  merah "Terlambat 12 hari".
- Chip Listrik/Air/Gas/Solar semuanya biru muda, dibedakan ikon petir/tetes/api/
  jeriken + label; panah tren naik merah `--trend-red`, turun hijau `--success`.
- Login gelap memakai `logo-dark.png` ukuran sama dengan login terang.

Salah (tolak di review):

- Badge notifikasi merah meniru referensi teal; tombol utama emas; kartu
  "peringatan" berlatarkan `--gold-soft` tanpa ikon/label.
- Chip Solar hijau dan chip Gas oranye berdampingan dengan pill status — terbaca
  sebagai penilaian, bukan kategori.
- Logo biru di atas latar biru, logo di-recolor putih dengan filter, kotak merah
  logo dijadikan bullet/dot UI, palang emas dijadikan divider dekoratif di semua kartu.
- Halaman dalam memakai merah `#E30613` sebagai latar pill atau hijau sebagai CTA.

Uji terima Fase 4 (bukti, bukan klaim):

1. Grep: tidak ada `--gold` pada `.pill`, `.bar`, `.msg`, `.alert`, `.req`;
   tidak ada `--trend-red` di luar panah tren; tidak ada hue kategori
   listrik/gas/solar/tunggu di luar keluarga aksen.
2. Screenshot **baru** 320/390/540/desktop × terang/gelap untuk splash, login,
   Beranda, dan minimal satu halaman dalam berstatus (Kalibrasi terlambat) —
   Luna melihat sendiri sebelum dinyatakan lolos; screenshot existing di poin 2
   tidak dihitung sebagai bukti Fase 4.
3. Cek berdampingan dengan referensi owner: kepadatan/hierarki setara, palet tetap
   biru–putih–emas–merah ESS (bukan teal), logo tetap aset owner.
4. Kontras teks status ≥ 4,5:1 di kedua tema (pasangan token poin 4 sudah
   memenuhi: danger-ink/soft 7,76:1, warning-ink/soft 7,28:1, success-ink/soft
   7,88:1 terang; padanan gelap 9,10 / 8,73 / 8,85:1).

## 7. Risiko, keputusan terbuka & pemetaan skill

Risiko: (a) menyelaraskan `--splash-bg`/manifest `background_color` mengubah warna
tepi splash — wajib cek seam poster terang/gelap di screenshot Fase 4; (b) chip
kategori seragam biru muda mengurangi pembeda cepat antar-utility — dimitigasi ikon
+ label, dan ini harga yang benar untuk menghilangkan tabrakan makna; (c) emas yang
dibatasi bisa terasa "kurang brand" — identitas tetap dibawa logo + biru `#00268C`,
emas tetap hadir sebagai aksen tipis yang konsisten.

Keputusan terbuka untuk owner (tidak menghalangi Fase 4): apakah `--gold-soft`
dihapus dari token sekalian; apakah lebar sidebar final 150px atau 168px (yang
penting sama di kedua tema).

Pemetaan skill → aturan → keputusan → bukti:

| Skill/role | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| `design-brand-guardian` (agency-agents) | Konsistensi identitas di semua touchpoint; audit kepatuhan brand + koreksi; sistem logo/warna terdokumentasi | Lembar identitas poin 3–5 + tabel ambiguitas A1–A7 sebagai audit koreksi | Dokumen ini; `main.go:1289–1365`; `assets/icons/` |
| `brandkit` | "Build on existing brand: reuse supplied logos/colors, do not invent replacements or reinterpret the logo"; disiplin warna satu palet dominan; anti-generik | Logo owner apa adanya, tanpa mark baru; palet terkunci biru–putih–emas–merah; referensi teal ditolak sebagai palet/logo | Poin 1, 3, 4; aset `assets/icons/logo-*.png` dilihat langsung |
| `brand-guidelines` | Token hex eksak + pemilihan warna sadar latar (smart color by background) + fallback terbaca | Metode token/peran per latar diadopsi; **palet Anthropic (`#d97757` dll.) dan font Poppins/Lora secara eksplisit tidak dipakai** karena bertabrakan dengan brand owner ESS | Poin 4–5; token existing `main.go:1290–1346`, font existing `assets/fonts/` |

Tidak ada screenshot baru dibuat dalam tugas spec ini; semua rujukan visual di atas
adalah file existing yang disebut namanya di poin 2.
