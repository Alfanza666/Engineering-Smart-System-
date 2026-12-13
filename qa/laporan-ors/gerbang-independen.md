# Gerbang Independen — Laporan ESS v1.12.0 (staging)

Tanggal: 13 Des 2026 · Penilai independen: menilai, tidak memperbaiki, tidak deploy, tidak mengubah kode.
Bukti yang dinilai: `shots-sesudah/` (15 PNG) vs `shots-sebelum/` (10 PNG), `results.json` + `probe.mjs`, `spec-laporan-ors.md`. Staging `http://127.0.0.1:18094` hidup dan HTML-nya memuat `v1.12.0` (cek curl); `changelog.txt` teratas masih v1.11.0 — entri v1.12.0 belum ada.

## Verdict

**HOLD — jangan deploy.** Probe sendiri 25/26 PASS dengan 1 FAIL (`U-LISTRIK`), dan beberapa PASS ternyata tidak membuktikan yang diklaim namanya (lihat audit probe). Secara visual arahnya benar dan jauh lebih bersih dari sebelum, tetapi ada tabel desktop terpotong, grafik salah jenis/legenda, dan bukti mobile per sub-tab yang disyaratkan spec §7 tidak ada.

| Layar | Mobile 390 | Desktop 1280 |
|---|---|---|
| Utility | **HOLD** | **HOLD** |
| Sparepart | **HOLD** | **HOLD** |
| Kalibrasi | **HOLD** (tanpa bukti) | **HOLD** (paling dekat lulus) |

## Yang benar-benar membaik (sebelum → sesudah)

- **Bold-all sembuh.** Sebelum: narasi simpulan, hero `Rp100.533`, komposisi, peringkat, dan rincian hampir semua tebal. Sesudah: isi tabel reguler 400, angka rata kanan tabular, header teal 600, zebra tipis, total 600. Probe: `td` berbobot ≥700 = `0/288` di keenam role. Sisa semibold hanya di tempat wajar: judul, tab segmented, tombol ekspor, kolom Week, label baris transpos, baris Total.
- **Pola ORS terbaca**: tab kelompok + periode, kartu Filter Data (Plant terkunci Banjarmasin), tabel header teal, ekspor di atas tabel, dua grafik berpasangan Biaya lalu Ratio, legenda di bawah grafik.
- **Target jujur di Utility**: kolom deviasi disembunyikan, catatan "belum diatur", tidak ada target ORS 0,18 yang disalin. Masa depan tampil `—`, bukan 0.
- **Angka konsisten dengan layar sebelum**: Air total `1.929.000,00`, Sparepart total `9.595.424` — sama dengan komposisi/rincian versi sebelum.
- **Gelap terbaca** di desktop dan mobile (header teal tetap, zebra halus, tidak ada teks tenggelam).
- Kalibrasi: tabel YTD ringkas, Unrealization Nov `8` merah, daftar alat belum terealisasi dengan kode/nama/lokasi/jatuh tempo — tambahan premium spec §3.6 benar-benar ada.

## Temuan per layar

### Utility desktop — HOLD
1. `U-LISTRIK` **FAIL** di `results.json`: usage gabungan Listrik `3.100,00` tidak ditemukan. Ini satu-satunya FAIL probe dan sendirian cukup untuk HOLD; akar (data staging vs rumus ×1.000 vs gabungan WBP+LWBP) tidak dijelaskan di bukti.
2. Mingguan Listrik: kolom **Ratio terpotong di tepi kanan** (`Ratio (Kwh/1.0…`, nilai tidak terlihat) — melanggar spec §7 "tabel penuh tanpa gulir horizontal" di desktop. Probe `OVF-D` hanya mengukur overflow dokumen, jadi lolos palsu.
3. Mingguan **53 baris, bukan 54**; Week 1 = 29 Des–4 Jan, padahal spec §1: minggu 1 = 01–04 Jan, 54 entri. Definisi minggu implementasi ≠ spec, belum ada keputusan tertulis mana yang menang.
4. Tanpa paginasi desktop (spec: 10/25/50): 43 baris `—` Jan–Okt harus digulir sebelum data Nov–Des terlihat. Halaman mingguan 3.449px, mayoritas kosong. Ini slop struktural terbesar di layar ini.
5. Harian Air: 18 baris masa depan tidak tampil redup (spec §3.1) — bobot/warna sama dengan baris nyata (mingguan justru sudah redup, tidak konsisten). Grafik Biaya sumbu-Y sampai 500.000 padahal bar tertinggi 263.600: separuh plot kosong, label bukan ringkas "Rp jt" (spec §5.1). Judul grafik rata tengah, spec §7 minta rata kiri 15px/600.
6. Bulanan Utility: **tidak ada screenshot** desktop/mobile; hanya cek teks probe. Tidak bisa dinilai visual.

### Utility mobile — HOLD
1. Input Month terpotong: `December 202` + ikon kalender menimpa teks (terang dan gelap). Cacat visual paling kasatmata di 390px.
2. Tiga tombol ekspor berjajar, spec §7 mobile: satu tombol "Ekspor" membuka menu.
3. Tabel hanya Week/Date/Day/Meter Value terlihat, header `Usag…` terpotong; tidak ada bukti kolom Week/Date lengket + bayangan tepi (spec §7) — screenshot posisi awal tidak membuktikannya.
4. Label sumbu grafik sangat kecil; judul grafik membungkus dua baris rata tengah.
5. Hanya sub-tab Harian yang difoto; Mingguan/Bulanan mobile tidak ada bukti (spec §7: screenshot 390 tiap sub-tab).

### Sparepart desktop — HOLD
1. Bulanan: tabel **terpotong di kolom Agu** — Sep–Des dan Total (termasuk angka 9.595.424 yang diklaim PASS) tidak terlihat tanpa geser horizontal di desktop. Melanggar spec §7; `S-BULAN` PASS karena `innerText` membaca teks tersembunyi.
2. Mingguan melanggar spec §3.4/§4.2 tiga kali: kolom `Amount` hilang, `Target Ratio` hilang, muncul `Achieve` (Inggris, tak terdefinisi; spec §8 mengganti istilah Inggris), dan `Belum diatur` diulang **53 kali** di kolom Target Budget padahal spec: kolom disembunyikan, catatan satu kali. Pengulangan ini slop paling mencolok sesudah.
3. Bulanan mengulang `Belum diatur` di setiap kolom Target Ratio; baris Budget semua `—` dan legenda "Budget belum diatur" — di staging tidak ada budget bulanan yang tampil, jadi jalur Biaya vs Budget (inti pola ORS) belum pernah terbukti visual di layar mana pun.
4. Tab Harian Sparepart ada dan di-probe (`S-HARIAN`), padahal spec §1 Sparepart hanya Mingguan/Bulanan. Spec atau implementasi yang basi — harus diputuskan tertulis, bukan dibiarkan.
5. Grafik Ratio bulanan: satu titik Des, sumbu-Y `9,08 / 9,59 / 10 / 11 / 11` — label `11` ganda, tick pecahan tak bermakna. Grafik Ratio mingguan sumbu `0,34 / 4,39 / 8,44 / 12 / 17`. Keduanya gagal keterbacaan sumbu yang justru jadi alasan spec §5.
6. 48 baris mingguan kosong sebelum data; total Ratio `2,73` memakai penyebut POC termasuk minggu 44–48 tanpa pemakaian — basis total tidak dinyatakan di catatan kaki.

### Sparepart mobile — HOLD
Hanya satu bukti: bulanan gelap 390. Tabel hanya Month/Jan/Feb terlihat, `Belum diatur` terpotong, catatan kaki tertutup nav bawah pada screenshot full-page, grafik Ratio satu titik mungil. Mingguan/Harian mobile dan bulanan terang: tidak ada bukti.

### Kalibrasi desktop — HOLD (terdekat)
Tabelnya bersih dan lengkap. Yang menahan:
1. Grafik % **bukan batang hijau** (spec §5.3) melainkan garis ungu, dan legendanya salah salin dari Utility: `Ratio / Target`. Garis acuan 100% berlabel benar, tetapi jenis grafik + legenda salah = belum selesai.
2. Grafik realisasi: batang Unrealization merah dan outline Planning berdampingan, bukan segmen merah menumpuk di atas hijau dengan penanda oranye Planning (spec §5.3); tanpa label nilai Planning/Unrealization.
3. Bulan berjalan (Des) tidak ditandai "berjalan" di tabel maupun grafik (spec §3.6/§5.3); `% Realization` Des `0,0` tampil sama seperti Nov yang memang gagal. Daftar "Belum terealisasi — Desember" berisi 4 alat jatuh tempo 31 Des sementara Unrealization Des = 0 — benar secara definisi, membingungkan tanpa label "belum jatuh tempo".

### Kalibrasi mobile — HOLD
Tidak ada screenshot 390 sama sekali. Tanpa bukti, tidak bisa LULUS.

## Slop / tipografi / chart (lintas layar)

- **Tipografi: lulus arah.** Tiga bobot terasa disiplin; tidak ada lagi bold menyeluruh. Catatan kecil: label `Filter Data` menempel di atas label `Plant` tanpa jarak hierarki; subjudul "pola laporan ORS, data ESS…" dan kalimat "Filter langsung memuat ulang…" adalah meta-copy yang menjelaskan UI ke dirinya sendiri; `December 2026` Inggris di tengah UI Indonesia.
- **Chart: belum premium.** Tick sumbu-Y hasil auto-scale mentah (6,3/12,5/18,8/25 jt; 0,06/0,10/0,13/0,16/0,20; label ganda `11`), plot separuh kosong karena data hanya di ujung tahun, judul rata tengah ber-letter-spacing, legenda "belum diatur" tanpa swatch. Pasangan grafiknya benar; eksekusi sumbunya belum.
- **Kekosongan mendominasi**: tabel mingguan 53 baris dan grafik setahun dengan data 2–7 minggu membuat layar terasa seperti template kosong. Spec mengantisipasi ini lewat paginasi desktop — yang belum diterapkan.
- Screenshot full-page mobile: nav bawah fixed menimpa baris tabel/catatan kaki di tengah gambar (sebelum dan sesudah). Itu cacat bukti, bukan vonis produk — tetapi bukti seperti ini tidak layak jadi dasar LULUS; perlu shot viewport.

## Audit probe (`results.json` 25/26, `probe.mjs`)

PASS yang tidak membuktikan klaimnya:
- `U-MINGGU` "54 minggu" (`probe.mjs:34`): hanya cek judul + `Start Date`; jumlah baris tidak dihitung — kenyataannya 53.
- `ROLE-*` "td bold<10%" (`probe.mjs:66`): kondisi PASS tidak memuat rasio bold sama sekali; `0/288` hanya detail. Kebetulan angkanya bagus, asersinya bolong.
- `OVF-D`/`GELAP` overflow (`probe.mjs:23,58`): overflow dokumen saja; tabel terpotong di dalam kartu tidak tertangkap — terbukti dua tabel desktop terpotong tapi PASS.
- `S-BULAN` (`probe.mjs:44`): `innerText` menemukan total yang secara visual tersembunyi di balik geser horizontal.
- `EXP` (`probe.mjs:50-57`): mengirim baris karangan `[A,B]/[1,2]` ke endpoint, bukan ekspor filter yang sedang tampil; nama berkas `laporan-ess-2026-12-13.*` ≠ pola spec §6 `Laporan-{Kelompok}-{Grup}-{Periode}`; CSV ikut diuji padahal spec Excel/PDF/Print; isi berkas dan Print tidak diverifikasi.
- Tidak diuji: Solar, tooltip grafik, URL filter/Back, sticky kolom mobile, paginasi, ganti tahun/bulan, kalibrasi mobile, utility bulanan visual.
- Screenshot role: keenam role hanya Utility Harian; `shiftleader` dan `spv` sesudah identik byte-per-byte. Screenshot sebelum semuanya layar narasi yang sama — tidak ada baseline Sparepart/Kalibrasi, jadi "sebelum vs sesudah" per layar selain Utility tidak bisa dibuktikan dari folder ini.

## Pemetaan skill → aturan → temuan → bukti

| Skill (via spec §10) | Aturan | Keputusan penilaian | Bukti |
|---|---|---|---|
| better-typography | Sedikit bobot; isi tabel 400, header/deviasi 600 | Bold dinyatakan sembuh | `0/288` td ≥700; shots sesudah vs sebelum desktop/390 |
| chart-designer | Sumbu berlabel jelas, skala konsisten, data-ink | Chart HOLD: tick pecahan/ganda, plot separuh kosong | Ratio bulanan `11/11`, mingguan `0,34…17`, Biaya Air maks 500.000 |
| diagram-design | Deletion; aksen maks 1–2; legenda strip bawah | Legenda bawah lulus; pengulangan `Belum diatur` 53× dan 43 baris kosong = gagal deletion | Sparepart/Utility mingguan desktop |
| spec §7 (gerbang mutu UI) | Screenshot 390 tiap sub-tab + uji fungsi nyata | Bukti belum cukup untuk LULUS mobile | Inventaris shots: tanpa Kalibrasi/Utility-Mingguan-Bulanan/Sparepart-Mingguan mobile |

## Syarat naik gerbang ulang

1. `U-LISTRIK` hijau dengan penjelasan akar; definisi minggu (53 vs 54) diputuskan dan spec/probe diselaraskan.
2. Tabel desktop Utility Mingguan + Sparepart Bulanan utuh tanpa geser; probe overflow mengukur kontainer tabel, bukan hanya dokumen.
3. `Belum diatur` tidak diulang per baris/kolom; kolom Sparepart Mingguan sesuai spec (atau spec diubah tertulis, termasuk nasib tab Harian + `Achieve`).
4. Grafik Kalibrasi % jadi batang + legenda benar; tick sumbu-Y semua grafik dibulatkan bermakna; label "berjalan" muncul.
5. Mobile: Month tidak terpotong, ekspor satu tombol, bukti sticky kolom, screenshot viewport 390 tiap sub-tab (Utility 3, Sparepart sesuai keputusan, Kalibrasi 1) terang; gelap minimal satu per kelompok.
6. Probe diperketat: hitung baris minggu, asersi bold masuk kondisi, ekspor dari filter tampil + nama berkas spec + isi terverifikasi, Print teruji.
7. Entri `changelog.txt` v1.12.0 ditulis sebelum deploy.

Sampai tujuh butir itu terbukti, verdict tetap **HOLD** untuk keenam layar.
