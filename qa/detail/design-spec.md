# ESS Beranda — Spesifikasi Desain Detail (respons kritik owner 13 Des 2026 09:10 WITA)

Peran: UI/Design worker. Acuan: referensi owner `~/workspace/user/files/209977_3_e246.png`,
berdampingan terakhir `qa/astra/berdampingan-referensi.png`, CSS live v1.4.0 di `main.go`
(nomor baris di bawah = baris `main.go` saat inspeksi). Dokumen ini spesifikasi saja —
`main.go` tidak diubah oleh worker ini.

Batasan yang dipertahankan: palet `#00268C`/emas (`--primary`/`--gold`, main.go:712-713),
Bahasa Indonesia, PM/CM/WO tidak tampil, tombol tengah quick action, tema terang/gelap
(semua token warna yang disebut sudah punya pasangan dark di main.go:741-764; tidak ada
warna baru dalam spesifikasi ini).

Prinsip skala baru: **angka utama turun, catatan sekunder naik ke batas bawah 12px.**
Sekarang hierarkinya terbalik-ramai: angka 17–20px berdesakan dengan catatan 10,5–11px
(main.go:863-868) yang dipaksa sempit (`letter-spacing:-.03em`). Ketenangan referensi
datang dari rasio angka:catatan yang sempit (±15:12), bukan dari teks kecil-kecil.

---

## 1. Token tipografi — nilai sekarang → nilai baru (persis px)

Token global (main.go:715):

| Token | Sekarang | Baru | Catatan |
|---|---|---|---|
| `--t-xs` | 12.5px | **12px** | batas bawah label/catatan |
| `--t-sm` | 13px | **13px** (tetap) | |
| `--t-body` | 14px | **14px** (tetap, arahan owner) | |
| `--t-title` | 15px | **14px** | judul blok = tubuh + bobot, bukan ukuran |
| `--t-page` | 18px | **17px** | judul halaman non-Beranda ikut tenang |
| `--t-hero` | 20px | **17px** | sapaan |

Per elemen Beranda:

| Elemen (selektor, baris) | Sekarang | Baru |
|---|---|---|
| Sapaan `.hero h1` (1042) | 20px/24, w700 | **17px/21, w650**, `letter-spacing:-.01em` tetap |
| Tanggal `.hero-top .crumb` (1041) | 12.5px/16 | **12px/15**, w500, `--muted` |
| Pill operasional `.op-pill` (1044) | 12.5px, h22, padding 0 9 | **12px, h20, padding 0 8**; ikon 13→**12px** |
| Garis emas `.hero .goldline` (1043) | 24×3 + margin-top 3 | **dihapus** (referensi tidak punya; hemat 6px, satu ornamen ramai hilang; emas tetap hidup di ring/sparkline/avatar) |
| Judul blok `.card h2`, `.costhead h2`, `.utilhead h2`, `.alerthead h2` (832, 1080, 876, 1103) | 15px/19–20, w650 | **14px/18, w650** |
| Sub judul blok `.costhead .sub` (1081) | 12.5px/15 | **12px/14** |
| Angka KPI `.kpi-num` (1073) | 19px/22, w750 | **16px/19, w700** |
| Label KPI `.kpi-label` (1072) | 12.5px/15, ls −.03em | **12px/14, ls 0** |
| Catatan KPI `.kpi-sub` (1074) | 12.5px/15, ls −.03em | **12px/14, ls 0** |
| Nama utility `.ubox-name` (858) | 13px/16, w600 | **12.5px/15, w600** |
| Angka utility `.ubox-big` (859) | 17px/20, w750 | **15px/18, w700** |
| Angka utility padat `.ubox-big.padat` (860) | 15px | **14px/17** (ambang ≥6 digit tetap) |
| Satuan `.ubox-big small` (861) | 12.5px | **12px**, w600, `--muted` |
| Detail utility `.ubox-sub` (863) | 11px/13 | **12px/14** (naik ke batas bawah) |
| Tren `.utrend` (866) + `.cmp` (868) | 11px/13 ls −.03em; cmp 10.5px | **12px/14 ls 0**; kata pembanding **dihapus dari tampilan** (lihat §3) |
| Label biaya `.cost-col .cl` (1085) | 12.5px/15 ls −.02em | **12px/14 ls 0** |
| Angka biaya kiri `.cost-amt` (1086) / padat (1087) | 17px/21 / 15px, w750 | **15px/18 / 14px, w700** |
| Angka biaya kanan `.cost-amt2` (1088) | 16px/20, w750 | **15px/18, w700** (setara kiri; beda makna dari label, bukan ukuran) |
| Catatan biaya `.cost-col .cs` (1089) | 12.5px/15 | **12px/14** |
| Badge biaya `.cost-badge` (1082) | 12.5px, h24 | **12px, h22**, padding 0 7 |
| Label sparkline `.spark-label` (1093) | 12.5px/13 | **12px/14** |
| Link "Lihat detail/semua" `.costfoot .link`, `.alerthead .link` (1095, 1105) | 12.5px | **12.5px tetap**, w600 (aksi, bukan catatan) |
| Tab periode `.seg3 button` (1098) | 12.5px, padding 0 11 | **12px, padding 0 9** (lihat §4) |
| Bottom nav label (949) | 12.5px/15 | **12px/14** |
| Brand topbar (821-822) | 15px/18 + 12.5px/15 | **14px/17 + 12px/14** |

Desktop ≥1024px ikut turun proporsional: `.kpi-num` 20px (1142) → **17px**;
`.ubox-big` 19px/22 (982) → **16px/19**. Jangan biarkan desktop mempertahankan skala lama.

Konsekuensi tinggi blok (390px, perkiraan dari grid/padding di CSS):

| Blok | Sekarang | Target baru |
|---|---|---|
| Hero (tanggal+sapaan) | ±56px | **±43px** |
| Baris KPI (`.kpi` rows 28/15/22/15 gap3 pad 8/6, 1048) | ±105px | **91px** (rows **24/14/19/14**, gap **2**, padding **7px 6px**) |
| Biaya Sparepart | ±159px | **≤136px** (§6) |
| Pemakaian Utility | ±186px | **±169px** (head visual 36 §4, `.ubox` rows **24/15/18/14/14** gap2 padding **7px**, `.utilboxes` padding 10 tetap, margin head 8→**6**) |

Total Beranda hemat ±57px vertikal tanpa memotong satu pun data.

---

## 2. Ring "81% disetujui" — akar masalah + ukuran aman

Akar masalah (terukur, bukan selera): ring sekarang 64×64, `r=27`, `stroke-width=7`
(main.go:1090, 2235-2236) → diameter dalam = 2×(27−3,5) = **47px**. Teks "disetujui"
11px (2238) lebarnya ±48px > 47px, jadi pasti menyentuh batas ring. Menaikkan font
ke batas 12px membuatnya makin mustahil di dalam ring sekecil ini.

Keputusan: **label keluar dari ring** (persis referensi: ring hanya "74%"). Makna
"disetujui" sudah tertulis di kolom kiri ("disetujui bulan ini", 2233) dan di
`aria-label` ring (2234) — tidak ada informasi hilang.

Spesifikasi baru:

- `.ring`: **56×56px** (dari 64), `viewBox="0 0 56 56"`, `cx=cy=28`, **`r=24`**,
  **`stroke-width=6`**, `stroke-linecap=round` tetap, warna `--primary` di atas
  track `--line` tetap.
- Diameter dalam = 2×(24−3) = **42px**.
- Teks persen: **14px, w700**, `x=28`, `y=28` + `dominant-baseline="central"`
  (ganti y=32/45 dua baris). "100%" pada 14px tabular ≈ 34px lebar → ruang napas
  ≥4px tiap sisi di dalam 42px. Aman untuk 0–100%.
- Tidak ada teks kedua di dalam ring. `aria-label` dipertahankan persis.

---

## 3. Kepadatan sekunder utility + sparepart

Aturan: satu baris catatan = satu fakta pendek; yang bisa dihilangkan tanpa hilang
makna, hilangkan dari tampilan (tetap di `aria-label`).

Utility (`.ubox`, lebar dalam kotak di 390px: konten 366 − gap 3×6 → kotak 87px,
padding 7 → **73px** ruang teks):

- Tren: tampilkan hanya panah + persen, mis. `↓ 2,4%` (±40px pada 12px). Kata
  "kemarin/minggu lalu/bulan lalu" (`trendHtml` cmp, 2122-2123) **tidak ditampilkan**
  — periode sudah dinyatakan tab Hari/Minggu/Bulan yang aktif. `trendAria` tetap
  menyebut pembandingnya. Ini menghapus sumber "digabung sempit" terbesar:
  sekarang `↓2,4%kemarin` dipaksa masuk 73px pada 10,5–11px.
- Detail Listrik: `W 1.520, L 960` pada 12px ≈ 78px > 73px → format tampil
  **`W1.520 · L960`** (±68px). Aria tetap "WBP … kWh, LWBP … kWh" (2257).
- Detail Gas `8,7 Mmbtu` dan status `Belum diisi`/`Lewat batas` muat pada 12px.
- Baris detail kosong (Air/Solar) tetap dirender kosong demi kesejajaran 4 kotak —
  tinggi baris tetap 14px, tidak ada lompatan layout antar-periode.
- `letter-spacing:-.03em` di `.kpi-label/.kpi-sub/.utrend` dan `-.02em` di
  `.cost-col .cl` **dihapus (0)** — penghematan semu yang membuat teks terasa mepet.

Sparepart: label kanan "Menunggu persetujuan" pada 12px ≈ 118px; kolom grid baru
(§6) 131px → napas 13px. "disetujui bulan ini" ≈ 104px. Keduanya satu baris,
`white-space:nowrap` boleh dipertahankan karena sudah terukur muat.

---

## 4. Tab periode utility — tidak terpotong di 390px (dan 360px)

Kondisi sekarang: judul 15px + ikon 18px + tab padding 0 11 pada 12.5px
(873-876, 1097-1098) menghabiskan seluruh lebar dalam kartu (346px di viewport 390;
316px di 360) tanpa sisa — di 360px tab terakhir terpotong, di 390px mepet tepi.

Spesifikasi baru (label tampil tetap **Hari / Minggu / Bulan**; `aria-label`
"Hari ini/Minggu ini/Bulan ini" di 1317-1319 dipertahankan — jangan tampilkan
"Minggu ini" penuh):

- `.utilhead`: gap **6px**, margin-bottom **6px**, margin-top **−4px** (mengimbangi
  area sentuh tab, lihat bawah).
- Ikon judul: 18→**16px**; judul 14px/18 (§1) → grup judul ≈ 16+6+112 = **134px**.
- `.seg3`: padding **2px**, gap **2px**, radius 999, latar `--surface` sebagai
  pseudo-element inset 4px vertikal (visual pill **36px**), tombol
  `min-height:44px` (area sentuh tetap 44), padding **0 9px**, font **12px** w600.
  Tombol aktif: latar `--primary` juga via pseudo-element inset 4px 0, teks
  `--primary-ink`.
- Anggaran lebar: teks Hari/Minggu/Bulan pada 12px ≈ 26+44+36 = 106px + padding
  6×9=54 + gap 4 + padding wadah 4 = **168px**. Total head = 134+6+168 = **308px**
  ≤ 316px (viewport 360) dengan sisa 8px; di 390px sisa 38px. Tidak terpotong,
  tidak mepet.

Pola pseudo-element yang sama dipakai bila `.seg3` tema (3168) ingin visual seragam;
di luar Beranda boleh tetap 44px penuh.

---

## 5. Ikon — satu sistem stroke, glif disederhanakan, chip pastel

Diagnosis sekarang: registry `ICON2` (1769-1806) memakai `stroke-width=1.75`, tetapi
CSS menimpanya tidak seragam — chip 16px→1.9 (1052), chip lg 18px→1.75 (1053),
chevron 14px→2 (1076, 1096, 1105, 1112), panah tren 11px→2.25 (867), pill/badge
13px→2 (1045, 1083), tombol tengah 22px→2.25 (955). Ditambah glif ramai pada ukuran
kecil: `droplets` (tetes ganda, 1770) dan `fuel` berdetail (1772) terbaca kasar di 16px.

Spesifikasi:

- **Satu stroke: `stroke-width=1.6`** di semua ikon line (registry + hapus semua
  override CSS di atas; `stroke-linecap/linejoin=round`, `fill=none` tetap).
  Pengecualian tunggal: ikon plus tombol tengah quick action **1.8** (aksi utama,
  lingkaran 48px) — disengaja, bukan inkonsistensi.
- Ukuran baku: chip kecil **24×24 radius 8, ikon 16px** (dari 28/9); chip lg
  **28×28 radius 9, ikon 18px** (dari 32/10 — dipakai kepala Biaya Sparepart &
  sheet); chip md **26×26, ikon 16px**; nav bawah **20px**; topbar **20px**;
  chevron **14px**; panah tren **12px**; pill/badge **12px**.
- Glif utility disederhanakan ke satu bentuk terbaca (path usulan, viewBox 24 —
  integrator wajib verifikasi visual berdampingan sebelum rilis):
  - Listrik `zap`: petir satu poligon —
    `M13 2.5 5 13.5h5.5L9 21.5 18.5 10H13z` (tutup ke titik awal).
  - Air: **satu tetes** menggantikan `droplets` —
    `M12 3.5c2.8 3.6 5.5 7 5.5 10a5.5 5.5 0 1 1-11 0c0-3 2.7-6.4 5.5-10z`.
    Alias `ICON2.drop` (1808) diarahkan ke glif baru ini.
  - Gas `flame`: hanya kontur luar, buang lidah api dalam —
    `M12 3c.6 3 1.8 4.7 3.2 6.2C16.7 10.8 18 12.4 18 14.5a6 6 0 1 1-12 0c0-1.6.7-3 1.6-4.2.5 1 1.2 1.7 2.1 2.1C9.4 9.4 10.2 5.8 12 3z`.
  - Solar `fuel`: badan + nosel + satu garis jendela, buang garis alas —
    `M5 21V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v16` · `M3 21h14` ·
    `M15 9h2a2 2 0 0 1 2 2v4a2 2 0 0 0 4 0V9.8a2 2 0 0 0-.6-1.4L20 6` · `M8 7h4`.
- Chip pastel: token yang ada dipertahankan persis (terang/gelap, 727-738/753-764):

  | Utility | Chip terang | Ikon terang | Chip gelap | Ikon gelap |
  |---|---|---|---|---|
  | Listrik | `#FFF4D6` | `#9A6206` | `#3A2F14` | `#F2CE84` |
  | Air PDAM | `#E1F0FB` | `#1D6FB8` | `#14304A` | `#6FB3E8` |
  | Gas LPG | `#FDECE4` | `#B44A22` | `#3D2117` | `#F0A37E` |
  | Solar | `#E4F2E9` | `#1E7A46` | `#123527` | `#4CC38A` |

  Kepala Biaya Sparepart tetap `cat-solid` (`--primary` + ikon emas, 1067) — satu-
  satunya chip solid, penanda blok uang. Ikon KPI (gauge/clipboardCheck/package/
  factory) mengikuti sistem stroke/ukuran yang sama, warna chip kategori tetap.

---

## 6. Blok Biaya Sparepart — susunan hemat vertikal (target ≤136px)

Sekarang ±159px: padding 10+10, kepala 32 (chip lg), grid margin 6 + min-height 68,
kaki margin 2 + min-height 31 dengan link 44px yang hanya diimbangi margin −6 (1095).

Susunan baru (struktur DOM sama: `.costhead` + `.costgrid` + `.costfoot`, 1311, 2231-2243):

```
┌ padding 10px 12px ──────────────────────────────┐
│ [chip28] Biaya Sparepart 14/18   [badge h22]    │  kepala 28px
│          Desember 2026 12/14                    │
│ Pengeluaran        ╭────╮  Menunggu persetujuan │  grid 56px,
│ Rp660.000 15/18    │ 81%│  Rp150.000 15/18      │  margin-top 4,
│ disetujui bulan ini╰────╯  1 permintaan         │  kolom 1fr 56px 1fr
│ 7 hari terakhir ▁▂▅▃▆  (spark 120×14)  Lihat detail › │ kaki 24px, margin-top 2
└─────────────────────────────────────────────────┘
Total: 10 + 28 + 4 + 56 + 2 + 24 + 10 = 134px
```

- `.costcard` padding **10px 12px** tetap. `.costhead` min-height 32→**28px**,
  gap 10→**8px**, chip lg 28px (§5); judul+sub 18+14=32px teks di samping chip —
  kepala efektif **32px** bila sub tampil; target total menjadi **≤138px**.
  (Bila ingin 134 persis: sub bulan sebaris judul — "Biaya Sparepart · Desember
  2026" satu baris 14px, badge tetap kanan; di 390px lebar teks ≈ 210px + chip 28
  + badge ±150 = mepet. **Tidak direkomendasikan**; terima 138px.)
- `.costgrid`: kolom `minmax(0,1fr) 56px minmax(0,1fr)`, gap **10px**,
  margin-top **4px**, min-height 68→**56px** (= ring §2). Kolom teks
  (366−24−56−20)/2 = **133px** tiap sisi.
- Kolom teks: label 14 + angka 18 + catatan 14 = 46px, rata tengah vertikal
  terhadap ring 56px (`align-items:center` tetap).
- `.costfoot`: min-height **24px**, margin-top **2px**, `align-items:center`.
  Sparkline: label "7 hari terakhir" 12px **sebaris kiri** sparkline
  **120×14px** (dari 150×18 bertumpuk label, 1094, 2222-2224; sesuaikan titik
  `viewBox="0 0 120 16"`, langkah x 19,4). Bila data <2 titik, teks
  "Belum ada pengeluaran 7 hari terakhir" 12px satu baris (potong tampilan jadi
  "Belum ada pengeluaran 7 hari" bila perlu, aria penuh).
- "Lihat detail": font 12.5px, `min-height:44px` dengan margin vertikal **−10px**
  (visual 24px, sentuh 44px), chevron 14px stroke 1.6.

Hasil: **±138px** (dari ±159px), ring tidak lagi mendominasi, hierarki
angka 15 : label/catatan 12 tenang seperti referensi.

---

## 7. Duplikasi notifikasi — keputusan

Fakta: lonceng topbar (1296) membuka popover "Notifikasi" berisi daftar
`alertsData()` (3121-3127); slot Peringatan bottom bar (1910) membuka layar
Peringatan dari data yang sama, badge jumlah yang sama (`bellDot` 2174 vs dot
bottom bar). Dua pintu, satu isi.

**Keputusan: pertahankan lonceng topbar; slot bottom bar Peringatan diganti Laporan.**

- Bottom bar baru: **Beranda · Monitoring · [Input quick action] · Laporan · Lainnya**
  (`data-nav="laporan"`, ikon `fileChart` 20px stroke 1.6, label "Laporan" 12px).
  `markNav` (1929) sudah menangani `laporan` sebagai nama layar; tidak perlu parent baru.
- Alasan:
  1. Lonceng + popover = cek peringatan tanpa meninggalkan layar yang sedang
     dikerjakan; badge tetap terlihat di semua layar. Layar Peringatan penuh tetap
     terjangkau: tambahkan tautan kaki popover **"Lihat semua peringatan"**
     (`data-go="peringatan"`, 12.5px, min-height 44) dan kartu Peringatan di
     Beranda ("Lihat semua", 1324) tetap ada sebagai pratinjau isi, bukan pintu nav.
  2. Slot bottom bar adalah ruang navigasi termahal (selalu terlihat, jempol);
     Laporan adalah destinasi utama nyata (NAV, 1832) yang sekarang tersembunyi di
     sheet Lainnya — padahal ringkasan management/biaya adalah alasan ESS dibuka
     SPV/management. Peringatan bersifat insidental; Laporan bersifat tujuan.
  3. Topbar mempertahankan trio konvensional cari–lonceng–avatar seperti referensi;
     yang dihapus adalah duplikatnya, bukan polanya.
- Konsekuensi yang diterima: peringatan tidak lagi satu ketukan jempol dari bottom
  bar; mitigasi = badge lonceng + kartu Peringatan Beranda + tautan kaki popover.
  Bila owner menilai operator (bukan management) pengguna dominan bottom bar,
  keputusan ini layak dibalik — tetapi jangan pertahankan keduanya.
- Sidebar desktop tidak berubah (Peringatan + Laporan keduanya ada, 1832); di
  desktop lonceng tetap satu-satunya pintu popover, konsisten dengan mobile.

---

## 8. Pemetaan skill → aturan → keputusan

| Skill/role | Aturan spesifik | Keputusan di spesifikasi ini |
|---|---|---|
| agency-agents UI Designer (`design/design-ui-designer.md`) | Design token system: skala font & spacing dinyatakan sebagai token, bukan angka lepas per komponen | §1 mengubah token `--t-*` dulu, lalu elemen mengikut; tidak ada ukuran baru di luar token |
| agency-agents UI Designer | Spacing base 4px, skala 4/8/12/16/24 | Semua gap/padding baru kelipatan 2 dari skala itu (gap 2/6/10 hanya di dalam kartu padat, dinyatakan eksplisit) |
| agency-agents UI Designer | WCAG AA + touch target 44px minimum | Label/catatan tidak di bawah 12px; tab & link visual 36/24px tetapi area sentuh dipertahankan 44px via pseudo-element/margin negatif (§4, §6) |
| agency-agents UI Designer | Developer handoff: spesifikasi terukur yang bisa diverifikasi | Setiap nilai px + anggaran lebar 390/360px + target tinggi blok; QA tinggal mengukur screenshot |
| hallmark (SKILL.md, Floor 1) | Setiap warna/font lewat token di `:root`; tidak ada literal lepas | Tidak ada warna/font baru; chip memakai token `--chip-*` yang ada, terang+gelap |
| hallmark (Floor 5, 9) | Grid `minmax(0,1fr)`; label sentence-case tanpa tracking | Kolom biaya `minmax(0,1fr) 56px minmax(0,1fr)`; `letter-spacing` negatif pada label dihapus (§3) |
| hallmark (Floor 8) | Tidak mengarang metrik | Ring tetap persen disetujui nyata; label anggaran tidak dikarang — badge "Anggaran belum diatur" dipertahankan |
| no-slop-ui (SKILL.md) | Body 14–16px, hierarki jelas, satu sans | Body 14px (arahan owner), judul blok turun ke 14px+bobot, bukan ukuran |
| no-slop-ui | Ikon 16–20px, warna halus, Lucide untuk ikon fungsional | Ikon 16/18/20px satu stroke 1.6, glif Lucide disederhanakan (§5) |
| no-slop-ui | Warna proyek yang ada didahulukan; radius kartu 8–12px; shadow tipis | Palet `#00268C`/emas + chip pastel existing dipertahankan; radius/shadow tidak diubah |
| no-slop-ui vs owner | "No pill buttons everywhere / no decorative icon backgrounds" | **Owner menang**: tab pill + chip pastel adalah arahan eksplisit owner & pola referensi; dicatat sebagai pengecualian sadar, dibatasi hanya pada tab periode + chip kategori |
| hallmark vs owner | "body 16px or more" (craft) | **Owner menang**: dashboard operasional padat, body 14px arahan owner; kompensasi = batas bawah 12px ditegakkan (sekarang dilanggar 10,5–11px) |

## 9. Daftar periksa implementasi (untuk integrator)

1. Token `--t-*` diubah sekali; cek layar non-Beranda tidak ada yang pecah
   (judul halaman 17px, judul blok 14px berlaku global).
2. Screenshot 390px **dan** 360px, terang + gelap: sapaan, KPI, ring 100%/0%,
   tab Minggu, utility Listrik `W1.520 · L960`, tren tanpa kata pembanding.
3. Ukur tinggi blok Biaya Sparepart ≤138px; Beranda total hemat ±55px dari v1.4.0.
4. Ikon baru berdampingan dengan referensi; stroke seragam terlihat pada
   chip/nav/chevron/panah tren.
5. Bottom bar Laporan aktif-state benar; popover lonceng punya tautan
   "Lihat semua peringatan"; badge hanya di lonceng.
6. Aria tidak berubah maknanya: persen ring, periode tab, pembanding tren,
   detail WBP/LWBP tetap terbaca pembaca layar.
