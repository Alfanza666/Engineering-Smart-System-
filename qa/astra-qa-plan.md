# ESS — Rencana QA + Gate Perbaikan Beranda (kritik Astra)

Penilai: Hana, Reality Checker (`agency-agents/testing/testing-reality-checker.md`).
**Verdict awal: NEEDS WORK.** Naik jadi LOLOS hanya bila semua gate §3–§6 lulus dengan
bukti screenshot + log probe yang bisa dicek ulang. Klaim "sudah padat/rapi" tanpa
angka = ditolak. Live: https://ess.alfanza.my.id — uji di staging lokal dulu, live
hanya verifikasi akhir baca-saja.

## 1. Bukti kondisi sekarang (bukan opini)

Referensi owner: `~/workspace/user/files/209977_3_e246.png` — satu layar memuat
header, sapaan, 4 KPI, kartu sparepart, 4 kotak utility, workload, alert, nav.
Berdampingan sekarang: `qa/struktur/berdampingan-referensi.png` +
`qa/struktur/slop-gate.log` (gate lama lulus 63 layar, tapi belum mengukur kepadatan):

| Fakta terukur sekarang | Nilai | Masalah |
|---|---|---|
| `scrollH` Beranda operator 390×844 | 1.653px (≈2 layar) | Referensi ≈1 layar; kartu terlalu tinggi |
| `scrollH` Beranda SPV/management | 2.510px (≈3 layar) | Overview menumpuk di Beranda |
| Fakta "1 Good Issue menunggu" | tampil 3× (KPI, badge kartu sparepart, Perlu perhatian) + seksi "Good Issue menunggu" terpisah | Pengulangan |
| Fakta "3 meter belum diisi" / "2 stok kosong" | pill status + KPI + Perlu perhatian | Pengulangan |
| Tab Pemakaian Utility (Hari/Minggu/Bulan ini) | tertutup bottom nav pada posisi scroll itu | Nav menutupi konten |
| Kotak utility | teks membungkus 4–5 baris ("200 kg / 8,7 / Mmbtu / ↑+4,7% / kemarin") | Tinggi boros, angka sulit dipindai |
| Sapaan | membungkus 2 baris + subjudul 2 baris | Blok sapaan ±2× referensi |
| Format angka | `Rp300.000`, `Rp150.000`, `Rp300 rb`, `67% disetujui` campur gaya | Tidak konsisten |
| Judul semua biru tebal (`Biaya Sparepart`, `Pemakaian Utility`, `Perlu perhatian`…) | hierarki warna datar, badge `1 menunggu`/`3` menonjol | Semua berteriak, tak ada yang utama |

Gate lama `qa/slop-audit/slop-gate.mjs` **dipakai lagi, tidak diganti**: teks ≤12px
≤25%, kontras ≥4,5 (teks besar ≥3), pill ≤6/layar, eyebrow = 0, overflowX = 0,
target sentuh ≥44px, font input bukan Arial, copy terlarang, console error = 0,
63 layar × 6 role, staging lokal saja. Kekurangannya untuk kritik Astra: belum
mengukur tinggi Beranda/kartu, pengulangan fakta, nav menutupi konten, ukuran/jumlah
badge, format angka, dan tema gelap. Itu yang ditambah §3 (probe baru, bukan gate baru).

## 2. Batasan yang tidak boleh dilanggar perbaikan

- Warna brand `#00268C` + emas aksen; merah hanya panah tren naik/biaya + badge kritis.
- Bahasa Indonesia semua copy; data nyata (tanpa mock); PM/CM/WO tidak tampil di UI mana pun.
- Nav: Beranda · Monitoring · **Input (quick action lingkaran tengah)** · Peringatan · Lainnya.
- Tema Terang/Gelap/Otomatis tetap; splash/logo mengikuti tema; anti-kedip tetap.
- Role/NIK/permission/ORS queue utuh. Barang Masuk/Input Stok hanya Admin Sparepart.
- Satu fakta satu tempat (hallmark/no-slop-ui): yang dihapus adalah pengulangan
  tampilannya, bukan datanya — detail tetap bisa dijangkau 1 ketuk dari KPI/kartu.

## 3. Checklist terukur Beranda 390×844 (semua wajib, probe Playwright)

Ukur dengan `getBoundingClientRect()` + `scrollHeight` setelah data termuat dan
animasi count-up selesai (tunggu ≥600ms); catat angka mentah di JSON hasil.

### 3.1 Kepadatan satu layar pertama
- [ ] Header ≤56px; blok sapaan (tanggal + sapaan 1 baris + status) ≤92px.
- [ ] Layar pertama (0–844px, sebelum scroll) memuat utuh: header, sapaan, 4 KPI,
      kartu Biaya Sparepart, **dan** judul + tab + minimal baris atas 4 kotak utility.
      Probe: `utilityCard.top < 844 - navHeight` dan `kpiRow.bottom ≤ 320`.
- [ ] `scrollH` Beranda: operator & Admin Sparepart **≤1.250px** (≤1,5 layar, dari
      1.653/1.600); SPV/Shift Leader/Management **≤1.450px** (dari 2.510 — overview
      8 tile tidak lagi menumpuk penuh di Beranda; ringkas 1 kartu atau pindah ke
      Monitoring/Laporan, keputusan integrator dicatat, datanya tidak hilang).
- [ ] Jumlah seksi konten Beranda **≤3**: (1) baris 4 KPI, (2) Biaya Sparepart,
      (3) Pemakaian Utility. Seksi "Perlu perhatian" = **0**, seksi "Good Issue
      menunggu" terpisah = **0**. Peringatan kritis bila ada: maks 1 baris ringkas
      di dalam kartu terkait, bukan seksi baru.
- [ ] Jarak antar-seksi 10–14px; padding kartu 12–16px; tidak ada ruang kosong
      vertikal >24px di dalam kartu (probe: selisih tinggi kartu vs isi).

### 3.2 Tinggi kartu (sehemat referensi)
- [ ] 4 KPI sejajar 1 baris, `top` sama (±1px), tinggi tiap KPI **84–108px**,
      label maks 2 baris, angka 18–20px, keterangan maks 1 baris (ellipsis, bukan wrap 3 baris).
- [ ] Kartu Biaya Sparepart **≤200px**: judul+periode, pengeluaran, ring, sparkline
      (tinggi ≤48px), "Lihat detail" — semua dalam satu kartu tanpa baris yatim.
- [ ] Kotak utility (LWBP/WBP/Air/Gas — 4 kotak sejajar): tinggi **92–120px**,
      sama rata (±1px), isi maks 4 baris: label, angka+satuan, sub (WBP/LWBP atau
      Mmbtu), tren 1 baris. Tab Hari ini/Minggu ini/Bulan ini tetap berfungsi.
- [ ] Font: tubuh ≥14px, label 12,5–13px, judul seksi 15–16px, sapaan ≤20px;
      teks ≤12px ≤25% (gate lama) dan **0** teks isi <11px.

### 3.3 Pengulangan = 0
- [ ] Probe hitung kemunculan fakta di teks terlihat Beranda (normalisasi spasi/kasus):
      "belum diisi", "Good Issue menunggu/menunggu persetujuan", "stok kosong",
      nominal menunggu yang sama → masing-masing **maks 1×** sebagai judul fakta.
      (Pill status sapaan ATAU KPI, bukan keduanya; badge kartu sparepart "1 menunggu" = 0.)
- [ ] Tidak ada dua elemen yang menaut ke tujuan sama dengan label berbeda di Beranda
      (mis. KPI Good Issue + "Proses" + baris Perlu perhatian → cukup KPI).
- [ ] Angka yang sama tidak ditulis ulang dalam kalimat di kartu yang sama
      (mis. pengeluaran di judul + "tertinggi Rp300 rb" tanpa nilai baru).

### 3.4 Hierarki warna + badge tidak menonjol
- [ ] `#00268C` hanya: nav aktif, quick action, angka/judul utama maks 1 per kartu.
      Judul seksi warna teks utama (bukan semua biru tebal); emas hanya aksen
      (ring/badge status/garis aktif), bukan latar kartu.
- [ ] Maks **2 badge angka** terlihat di Beranda (lonceng + Peringatan), diameter
      ≤18px, font 10–11px, tidak menutupi ikon/teks. Badge/pill di dalam kartu = 0
      kecuali status anggaran ("Dalam anggaran"-setara) maks 1.
- [ ] Pill total ≤6/layar (gate lama), termasuk tab utility + pill status.
- [ ] Tren: naik = merah + ↑, turun = hijau + ↓, nol/belum ada data = abu "— 0%";
      warna tren tidak dipakai untuk hal lain.

### 3.5 Format angka konsisten (probe regex atas teks terlihat)
- [ ] Rupiah satu gaya: `Rp` + titik ribuan, tanpa desimal, tanpa singkatan campur
      (`Rp300.000`; **0** kemunculan `Rp300 rb`, `Rp 300.000` bergantian, `300K`).
- [ ] Persen 1 desimal koma (`+4,7%`, `67%` bulat hanya untuk ring); pemisah ribuan
      titik, desimal koma di semua angka (`2.480 kWh`, `12 m³`, `200 kg`, `8,7 Mmbtu`).
- [ ] Satuan tetap: kWh, m³, kg (gas langsung kg seperti ORS), L; kapitalisasi
      `Mmbtu` satu gaya. Nilai kosong = `—` (bukan `0` menyesatkan, bukan kosong).
- [ ] Angka KPI/kartu `font-variant-numeric: tabular-nums` (probe computed style).

### 3.6 Overflow, nav, sentuh
- [ ] Overflow horizontal 390px = **0** (`scrollWidth - clientWidth`), semua role × tema.
- [ ] Bottom nav: tinggi ≤72px + safe-area; konten punya `padding-bottom ≥ navHeight + 16`;
      elemen terakhir Beranda bisa di-scroll sampai utuh di atas nav (probe:
      `lastCard.bottom ≤ scrollH - navHeight` setelah scroll mentok).
- [ ] Nav tidak menutupi tab/kartu pada posisi scroll mana pun yang berhenti wajar:
      uji `elementFromPoint` di tengah tab utility + tombol "Lihat detail" +
      "Lihat semua utility" pada 3 posisi scroll (atas, tengah, mentok) → elemen
      yang kena harus elemen itu sendiri, bukan nav.
- [ ] Quick action tengah: lingkaran 52–60px, membuka 2 item (Input utility,
      Pemakaian sparepart), tidak menutupi label Monitoring/Peringatan.
- [ ] Target sentuh utama ≥44px (gate lama); KPI/kotak utility bisa diketuk ke
      halaman detailnya (bukan dead tap).

### 3.7 Kontras + tema
- [ ] Kontras AA terang **dan** gelap: teks normal ≥4,5:1, teks besar ≥3:1,
      kegagalan = **0** di kedua tema (gate lama diperluas: set tema gelap sebelum probe).
- [ ] Otomatis mengikuti `prefers-color-scheme` perangkat (emulasi terang+gelap),
      pilihan tersimpan per perangkat dan bertahan setelah reload, tanpa kedip tema salah.
- [ ] Di gelap: kartu tetap terbedakan dari latar, ring/sparkline terbaca, emas
      tidak jadi teks kecil di atas gelap bila kontras <4,5.

## 4. Matriks screenshot (bukti, bukan preview)

Ambil setelah gambar/logo termuat penuh; simpan di `qa/astra/` + JSON probe
berdampingan. Luna wajib melihat sendiri yang bertanda ★ sebelum diteruskan.

| # | Layar | Role | Tema | Ukuran | Catatan |
|---|---|---|---|---|---|
| 1 ★ | Beranda | Operator | Terang | 390×844 viewport + full-page | berdampingan referensi owner, skala sama |
| 2 ★ | Beranda | Operator | Gelap | 390×844 + full-page | |
| 3 | Beranda | Admin Sparepart | Terang+Gelap | 390×844 | tanpa seksi Good Issue terpisah |
| 4 | Beranda | Management/SPV | Terang | 390×844 + full-page | overview ringkas/pindah terbukti |
| 5 | Beranda | Operator | Terang | 1440×900 | tidak melar, `scrollH` ≤3 viewport |
| 6 | Beranda scroll mentok | Operator | Terang | 390×844 | kartu terakhir utuh di atas nav |
| 7 | Quick action terbuka | Operator | Terang | 390×844 | 2 item, nav tak menutupi |
| 8 | Login | — | Terang+Gelap | 390×844 | NIK, logo tema benar |
| 9 | Input Utility duplikat | Operator | Terang | 390×844 | banner + field terkunci |
| 10 | Input Stok terkunci / tampil | Operator / Admin Sparepart | Terang | 390×844 | gate role |
| 11 | Laporan Ringkasan/Utility/POC/Sparepart | Management | Terang | 390×844 + desktop | per bagian tetap ada |
| 12 | Profil tema | Operator | Otomatis (emulasi gelap) | 390×844 | pilihan tersimpan |

Screenshot berdampingan (#1) wajib memuat referensi
`~/workspace/user/files/209977_3_e246.png` di kiri dan hasil nyata di kanan pada
lebar sama — pola yang sama dengan `qa/struktur/berdampingan-referensi.png`,
tetapi data contoh/nyata ESS dan tanpa PM/CM/WO.

## 5. Uji regresi fungsi (staging, seed QA lokal saja)

- [ ] Login NIK benar → Beranda; NIK/sandi salah → pesan Indonesia, tidak bocor info;
      sesi bertahan reload; keluar berfungsi.
- [ ] Input utility: simpan normal berhasil; tanggal+meter sama lagi → ditolak
      409 `UTILITY_DUPLICATE` terstruktur + banner UI + field terkunci; batch berisi
      1 duplikat → 0 tersimpan (atomik, nol audit/ORS queue).
- [ ] Good Issue: buat permintaan → muncul 1× di KPI Admin Sparepart; setujui →
      stok berkurang, KPI/badge turun, riwayat pemakaian tercatat.
- [ ] Barang Masuk/Input Stok: hanya Admin Sparepart yang bisa membuka+menyimpan;
      Operator/SPV/Management terkunci (UI **dan** API menolak, bukan cuma tombol hilang).
- [ ] Laporan per bagian (Ringkasan/Utility/POC/Sparepart) terbuka, angka cocok
      dengan data staging, ekspor tetap jalan.
- [ ] Monitoring tab Utility/Sparepart, Riwayat Utility/Pemakaian, Stok, Peringatan,
      Kalibrasi (internal) — semua terbuka dari nav/sidebar, console error = 0.
- [ ] Tema Terang/Gelap/Otomatis: ganti → berlaku seketika, tersimpan, reload konsisten.
- [ ] Pencarian global bukan dead tap; popover profil menutup saat navigasi;
      "Lainnya" dan quick action membuka/menutup benar (interaksi gate lama).
- [ ] PM/CM/WO: grep teks terlihat semua layar gate = **0** kemunculan
      ("Maintenance", "Work Order", "Overdue PM", "WO" sebagai label UI).
- [ ] Gate slop lama penuh: `BASE=http://127.0.0.1:<staging> node qa/slop-audit/slop-gate.mjs`
      → `GATE LULUS`, 63 layar, exit 0. Probe baru §3 ditambahkan ke skrip yang sama
      atau `qa/astra-probe.mjs` terpisah — hasil JSON disimpan, bukan cuma ringkasan chat.
- [ ] Live setelah deploy (baca-saja): `https://ess.alfanza.my.id` 200, versi naik
      (SemVer di UI + changelog), Beranda 390px sesuai screenshot staging; data live
      tidak diubah untuk pengujian.

## 6. Kriteria LOLOS / NEEDS WORK

**LOLOS** hanya bila SEMUA terpenuhi:
1. Seluruh checklist §3 tercentang dengan angka probe (bukan perkiraan visual),
   termasuk `scrollH`, tinggi kartu, pengulangan = 0, kontras AA 2 tema, overflow = 0,
   nav tidak menutupi (3 posisi scroll).
2. Matriks §4 lengkap; screenshot ★ sudah dilihat Luna; berdampingan referensi ada.
3. Regresi §5 hijau semua + gate slop lama `GATE LULUS` exit 0; console error = 0.
4. Tidak ada batasan §2 yang dilanggar (brand, Indonesia, data nyata, PM/CM/WO = 0,
   quick action tengah, tema, role Barang Masuk).

**NEEDS WORK** (default, satu saja cukup): ada angka §3 di luar ambang; fakta tampil
>1×; seksi Perlu perhatian/Good Issue terpisah masih ada; nav menutupi elemen pada
posisi scroll mana pun; badge >2 atau pill kartu "menunggu" masih ada; format angka
campur; kontras gagal di salah satu tema; screenshot/probe hilang atau hanya klaim
tim; regresi fungsi apa pun merah; "nol masalah" dilaporkan tanpa JSON probe
(red flag Reality Checker — periksa ulang, jangan diteruskan).

Laporan akhir tim wajib memetakan: skill/role → aturan spesifik → keputusan →
bukti (file:baris / log gate / screenshot). Tanpa pemetaan itu laporan ditolak
sesuai gerbang bukti di `~/AGENTS.md`.

## 7. Pemetaan skill → aturan → keputusan QA ini → bukti

| Skill/role | Aturan spesifik | Keputusan di rencana ini | Bukti |
|---|---|---|---|
| agency-agents Reality Checker (Hana) | Default NEEDS WORK; bukti visual+angka, bukan klaim; "zero issues" = red flag | Verdict awal NEEDS WORK; LOLOS hanya via §6; JSON probe wajib | Role dibaca: `testing/testing-reality-checker.md`; §1 angka dari `slop-gate.log` |
| agency-agents UI/Design + referensi owner | Jangkar referensi persis, token rapat | Ambang tinggi kartu/seksi diturunkan dari referensi 1 layar | `209977_3_e246.png` vs `berdampingan-referensi.png` (§1, §3.1–3.2) |
| hallmark / no-slop-ui | Satu fakta satu tempat, tanpa pill/badge dekoratif | Pengulangan = 0, badge ≤2, pill kartu menunggu = 0 | §3.3–3.4; gate lama pill ≤6 dipertahankan |
| bahasa-indonesia | Copy Indonesia, format angka Indonesia | Rupiah titik ribuan, desimal koma, satuan tetap | §3.5 probe regex |
| Gate slop lama (Hana §7 audit) | Teks ≤12px ≤25%, kontras ≥4,5, overflow 0, target ≥44px | Dipakai ulang + diperluas tema gelap & kepadatan, tidak diganti | `qa/slop-audit/slop-gate.mjs` dibaca; §5 perintah jalannya |
