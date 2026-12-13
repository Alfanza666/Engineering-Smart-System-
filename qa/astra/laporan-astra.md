# ESS v1.4.0 — Beranda padat satu layar + sistem ikon Lucide (Astra)

Live: https://ess.alfanza.my.id — health `{"app":"ess-go","status":"ok","version":"v1.4.0"}`,
https 200, http 301 → https (verifikasi eksternal 13 Des 2026 ~00:50 WITA).
Backup VPS 1 `/root/ess-go/`: `ess-go.bak-astra-pre`, `ess-data.json.bak-astra-pre`
(binary baru `ess-go-astra.gz`, sha256 `472e4a0c…c0f51` cocok lokal↔VPS).
Traefik/aplikasi lain tidak diubah; pola deploy sama (nohup `./ess-go` port 3200).

## Keputusan relokasi (data tidak hilang)

- Ringkasan Management (8 tile + tabel biaya per meter + chart 14 hari) **pindah utuh**
  dari Beranda ke **Laporan > Ringkasan** (`main.go:1527`, render tetap `renderRoleHome`).
  Alasan: gate Hana scrollH management ≤1.450 + spec §3 Beranda hanya KPI/sparepart/
  utility/peringatan ringkas. Terbukti probe: overview 8 tile + 5 meter tampil di Laporan.
- Grafik Biaya utility 7 hari keluar dari Beranda (sudah ada Monitoring tren + Laporan);
  antrean Good Issue terpisah keluar (KPI Good Issue → Riwayat Pemakaian, persetujuan di sana);
  kartu Kalibrasi/Pengelolaan keluar (halaman Kalibrasi + sheet Lainnya/sidebar).
- Peringatan Beranda anti-pengulangan (`berandaAlerts`, main.go:2157): hanya lewat batas,
  perlu dicek, kalibrasi bulan ini, maks 2 baris. Meter belum diisi/Good Issue menunggu/
  stok kosong cukup di KPI. Catatan jujur: jadwal kalibrasi backend hanya per bulan
  (tanpa tanggal jatuh tempo), jadi "≤7 hari" spec belum bisa dibedakan — yang tampil
  jadwal bulan berjalan. Di seed QA tidak ada yang lolos dedupe, seksi hilang seluruhnya.

## Angka terukur (staging QA lokal, seed `qa/astra/seed-staging.mjs`, 390×844)

| Gate | Target | Hasil |
|---|---|---|
| scrollH operator / management / admin sparepart | ≤1.250 / ≤1.450 / ≤1.250 | **844 / 844 / 844** (satu layar, dari 1.653 / 2.510) |
| Topbar / sapaan | ≤56 / ≤92 | 48 / 56 |
| KPI 4 sejajar | 84–108 | 107 ×4 |
| Kartu Biaya Sparepart | ≤200 (spec 164) | **164** |
| Kotak utility | 92–120 | 116 ×4 |
| Kartu utility utuh layar pertama | bottom ≤ 844−nav | bottom 609, nav mulai 788 |
| Badge angka | ≤2, Ø ≤18 | 2 (lonceng+nav), Ø16 |
| Nav / lingkaran Input | ≤72 / 48 (spec) | 56 / 48 |
| Overflow horizontal | 0 | 0 (terang, gelap, desktop) |
| Pengulangan menunggu/stok kosong/nominal | maks 1× | 1 / 1 / 1 |
| Format Rp singkatan/spasi, tren tanda ganda | 0 | 0 / 0 / 0 |
| Teks KPI/utility terpotong | 0 | 0 (scrollWidth ≤ clientWidth) |
| Nav menutupi (elementFromPoint 3 posisi) | tidak | ok ×6 + kartu terakhir di atas nav |
| Kontras AA terang + gelap Beranda | gagal 0 | 0 / 0 |
| PM/CM/WO di Beranda | 0 | 0 |

Probe: `qa/astra/astra-probe.mjs` **47/47 PASS** (`qa/astra/probe.log`, `probe-results.json`).
Gate slop lama: `BASE=http://127.0.0.1:3333 node qa/slop-audit/slop-gate.mjs` →
**GATE LULUS, 63 layar, exit 0** (`qa/astra/slop-gate.log`).
Regresi staging lulus: login benar/salah 401, duplikat utility UI banner+field terkunci,
API 409 `UTILITY_DUPLICATE`, batch duplikat atomik 0 tersimpan, Good Issue buat→setujui
stok berkurang, Barang Masuk operator 403 / Admin Sparepart 201 + UI terkunci/tampil,
laporan 4 bagian, segmented periode, quick action 2 item, tema Terang/Gelap/Otomatis
tersimpan + reload, console error 0 semua role yang diuji.

Screenshot `qa/astra/`: beranda operator terang/gelap 390 + full, management, admin
sparepart, desktop, ikon-chip-dekat, sheet-lainnya, quick-action, profil-tema,
input-utility-duplikat, input-stok terkunci/admin, laporan per bagian, peringatan,
login-gelap, **berdampingan-referensi.png** (referensi owner kiri, hasil kanan lebar sama).
Integrator melihat sendiri berdampingan + terang/gelap/desktop/sheet sebelum deploy.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| agency-agents Frontend Developer | Pixel-perfect, mobile-first, WCAG AA, target sentuh, performa | Anatomi px spec diterapkan terukur; sentuh ≥44 walau visual rapat (segmented/link); kontras AA 2 tema | Probe 47/47; gate 63 layar; main.go CSS token/chip |
| Spec desain Astra §3 | Anggaran 792/844, dedupe peringatan, anggaran tidak dikarang | Beranda KPI+sparepart+utility(+peringatan dedupe); badge "Anggaran belum diatur", ring persen disetujui | scrollH 844; kartu 164; `renderCost` main.go:2201 |
| Spec §6 sistem ikon | Lucide satu keluarga, stroke 1,75/1,9/2/2,25, chip pastel kategori | Registry `ICON2` main.go:1768 + `MOD_ICON/MOD_CAT`; chip KPI/utility/sheet/quick/kepala halaman/form | `ikon-chip-dekat.png`, `sheet-lainnya-390.png` |
| QA Hana (Reality Checker) | Default NEEDS WORK, gate angka + JSON probe, gate lama dipakai lagi | Probe baru §3 + gate lama penuh; verdict independen Hana atas build final **belum** diperoleh | `probe-results.json`, `slop-gate.log` GATE LULUS |
| Hallmark / no-slop-ui | Token warna/font, satu fakta satu tempat, radius 12/10/9, tanpa pill dekoratif | Judul ink, biru dibatasi, emas 4 titik, badge ≤2, pengulangan 0 | Probe repeat/badge; CSS `--r-card:12px` |
| Bahasa Indonesia | Istilah + format angka id-ID | "Belum lengkap", "Lihat detail", Rp titik ribuan penuh, persen koma 1 desimal, Mmbtu 1 desimal | Probe format; screenshot Beranda |
| Keputusan owner (menang atas spec) | Tren utility merah dua arah; 4 kotak utility + sparepart sehemat referensi; PM/CM/WO tidak tampil | `.utrend.up,.utrend.down` merah; anatomi referensi tanpa Maintenance/Workload | Berdampingan referensi; PM/CM/WO=0 |
| Referensi owner 209977_3_e246.png | 4 KPI, sparepart ring+sparkline, 4 utility tren, ikon chip pastel berkelas | Pola sama, warna #00268C/emas, Bahasa Indonesia, data QA nyata | `berdampingan-referensi.png` dilihat integrator |

## Deviasi jujur dari spec/QA (dicatat, bukan disembunyikan)

1. KPI 107px (spec anatomi 112) — mengikuti gate QA 84–108. Kotak utility 116 (spec 118),
   kartu utility 190 (spec 188), dalam toleransi ±4 kecuali KPI yang disengaja ke gate.
2. Meta Beranda 12,5px (spec 10,5–11,5) agar gate lama teks ≤12px ≤25% lulus
   (awal 43,4% gagal → sesudah naik 17% Beranda, gate LULUS). Detail/tren utility tetap
   11/10,5px karena lebar kotak 82px; label KPI muat persis tanpa ellipsis.
3. Peringatan ringkas adalah seksi ke-4 bersyarat (spec §3.6) vs QA "seksi ≤3":
   3 seksi inti selalu, peringatan hanya bila ada yang lolos dedupe (di seed: tidak ada).
4. Segmented periode visual 44px (spec visual 30) demi target sentuh 44 gate lama.
5. Kalibrasi Beranda per bulan berjalan (backend tanpa tanggal jatuh tempo, lihat atas).

## Sisa / perlu owner

- Verdict Hana independen atas v1.4.0 final belum ada; bukti di atas dari integrator.
- Anggaran bulanan sparepart belum diatur → kartu jujur "Anggaran belum diatur";
  bila owner menetapkan anggaran, anatomi sisa/persen spec §3.4 tinggal diaktifkan.
- Finger test owner di HP Senin: login NIK, Beranda satu layar, Input utility, tema.
- Data live tidak diubah untuk pengujian (hanya backup + ganti binary).
