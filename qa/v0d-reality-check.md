# Reality Check v0d — ESS Beranda (Hana)

**Vonis: NEEDS WORK** (default Reality Checker; 2 FAIL terukur dari 53 cek — kecil, tapi nyata dan terlihat di screenshot. Bukan READY.)
**Tanggal uji:** 12 Des 2026 (jam browser dibekukan 08:00 WITA) · **Server:** `ess-go-v0d`, `ESS_DATA=/tmp/ess-v0d-qa.json` (fresh), port 3323 · **Hasil:** **51 PASS / 2 FAIL** (`qa/v0d-test-results.json`, skrip `qa/v0d-test.mjs`)
**Seed kemarin (11 Des) via API:** LWBP 200.200 (usage 200), WBP 100.200 (usage 200), PDAM 20.985,33 (usage 100); LPG tanpa kemarin.
**Screenshot yang saya lihat sendiri:** `v0d-beranda-390.png`, `v0d-beranda-tren-390.png` (+full), `v0d-beranda-desktop.png`, `v0d-side-by-side-390.png`, `v0d-side-by-side-desktop.png`.

## Pemetaan temuan → bukti

### Lolos — perubahan (1) Perawatan & Work Order dihapus
| Klaim | Bukti terukur |
|---|---|
| Tanpa teks Perawatan / Segera hadir / Work Order / tile PM-CM-WO | innerText Beranda 390px + desktop: regex semua negatif; `#tiles` tidak ada di DOM |
| Urutan: sapaan → Utility → Biaya Sparepart → status → grafik → antrean → aksi cepat | DOM order persis `sapaan, utilboxes, costcard, statuscard, chartcard, queuecard, quickcard`; y visual 94 < 155 < 378 < 642 < 1058 < 1221 < 1373 |
| 4 kotak Utility sejajar 1 baris, gap rapat | 390px: x+w = 27+80, 113+80, 198+80, 284+80, gap 6px; desktop 1280px: 4×92px, gap 8px, 1 baris |
| Tanpa Solar di Beranda | innerText negatif |

### Lolos — perubahan (2) claymorphism
| Klaim | Bukti terukur |
|---|---|
| Radius kartu ≥20px | computed `.card` = **24px**, keenam kartu Beranda 24px (390 + desktop) |
| Box-shadow inset | computed `.card`: `…8px 10px 22px, -6px -6px 16px, 2px 2px 4px inset, -3px -4px 7px inset` — keenam kartu `inset=true`; ubox, topbar (r=20px), aksi cepat, bottomnav (r=24px) juga inset |
| Terlihat empuk | Screenshot 390/desktop/side-by-side: kartu putih radius besar di latar pastel `#E8EEF0`, shadow luar lembut berlapis + highlight inset di tepi atas; kesan clay terbaca, sekeluarga dengan referensi v0. Merah hanya aksen (logo, tren, tombol) |

### Lolos — alur penuh
Login salah ditolak ("Email atau kata sandi salah", tetap di login) → login operator → Utility preview+simpan 4 meter (220/180/100/50, preview cocok) → tren LWBP `↑ +10% vs kemarin` merah `rgb(227,6,19)`, WBP `↓ −10% vs kemarin` merah (bukan hijau), PDAM `— 0% vs kemarin`, LPG `—`; count-up berakhir persis data; aria-label tren lengkap → POC tersimpan → Good Issue Bearing SLS terkirim, antrean tampil, operator tanpa tombol Setujui → login `sparepart@ess.demo` → Setujui → antrean kosong → Laporan + CSV terunduh (berisi 2026-12-12) + laporan per tanggal tampil. Overflow horizontal 0 (390 + desktop, sebelum & sesudah data). Console/pageerror 0 (401 `/api/login` saat login-salah disengaja dikecualikan dan dicatat di skrip).

## FAIL — wajib perbaiki sebelum READY

### F-01 · Radius kotak kecil 18px (< 20px)
Computed `.ubox` border-radius = **18px** (390 + desktop); tombol aksi cepat juga 18px. Kartu besar lolos 24px, tapi kotak Utility adalah elemen clay paling menonjol di Beranda dan di bawah ambang ≥20px yang diminta.
- Lokasi: `main.go:182` (`--r-sm:18px`), dipakai `.ubox` di `main.go:256`, `.quick button` di `main.go:349`, `.btn` di `main.go:242`.
- Saran koordinator: naikkan `--r-sm` ke 20px (satu token; cek tombol tidak jadi terlalu bulat), atau beri `.ubox` radius sendiri 20px.

### F-02 · Teks tren wrap 2 baris di 390px (warisan F-02 v0c, belum diperbaiki)
Setelah data masuk: `↑ +10% vs / kemarin` — tren 3 dari 4 kotak = 2 baris (tinggi tren 26px, tile 114px), terlihat jelas di `v0d-beranda-tren-390.png` dan juga di desktop. Penyebab: `.utrend` (`main.go:264`) tanpa nowrap; teks ±86px > ruang isi kotak ±64px (kotak 80px − padding 16px). `white-space:nowrap` saja akan overflow — labelnya yang harus dipendekkan (mis. `↑ +10% vs kmrn` atau panah+persen saja dengan "vs kemarin" di aria-label yang sudah ada).

## Observasi minor (tidak memblokir, catat saja)
- Desktop: chip tanggal wrap 2 baris ("Sabtu, 12 Des / 2026") dan satuan `kWh` turun ke baris sendiri di bawah angka 220/180 (di 390px sebaris). Terlihat di `v0d-beranda-desktop.png`.
- Meta kotak Utility terpotong ellipsis ("Reading 20…", "Tarif Rp1.0…") — perilaku lama sejak v0c, konsisten, bukan regresi v0d.
- Full-page screenshot menunjukkan bottomnav fixed menimpa tengah halaman — artefak capture fullPage, bukan cacat nyata.

## Kesimpulan
Dua perubahan v0d pada dasarnya **terbukti bekerja**: Perawatan benar-benar hilang dengan urutan section persis spek, dan claymorphism terukur (24px + inset) serta terlihat empuk berdampingan referensi v0. Alur bisnis penuh lolos tanpa error. Vonis tetap **NEEDS WORK** karena F-01 dan F-02 adalah FAIL terukur terhadap kriteria uji — perbaikannya kecil (satu token radius + label tren lebih pendek), lalu re-gate cukup jalankan ulang `qa/v0d-test.mjs` (data fresh + seed kemarin) sampai 53/53.

## Re-gate koordinator (setelah perbaikan F-01/F-02 + koreksi warna owner)
- F-01 diperbaiki: `--r-sm` 18px -> 20px. F-02 diperbaiki: label tren dipendekkan jadi `↑ +10%` / `↓ −10%` / `— 0%` (aria-label tetap lengkap "naik/turun ... persen dibanding kemarin").
- Koreksi warna owner 09:27 WITA: logo Sari Roti biru/emas/putih — primary `#0A2A8F`, emas `#E9B44C`, merah `#E30613` hanya `--trend-red` panah tren. Grafik biru/emas, mark ESS biru berbingkai emas.
- Rerun `qa/v0d-test.mjs` (data fresh + seed kemarin): **53 PASS / 0 FAIL**. Screenshot side-by-side diregenerasi dan dilihat koordinator: biru/emas, clay, tanpa Perawatan, merah hanya panah tren.
- Deploy VPS 1: binary md5 `75c0448b6bb10a3f83862d5b06e47f51`, backup `ess-go.bak-v0d-pre`, PID 3534307. Eksternal https://ess.alfanza.my.id health ok, 200, HTML byte-identik qa/v0d-htmlPage.html, Perawatan/Segera hadir/tanpa shift/trial = 0.
- **Vonis re-gate: READY.**
