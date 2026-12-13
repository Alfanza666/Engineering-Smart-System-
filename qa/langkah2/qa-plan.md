# QA/HANA + Finish Gate — Persiapan ESS Langkah 2

> Status saat dokumen ini ditulis: **NEEDS WORK / HOLD** (default Reality
> Checker). Belum ada staging Langkah 2 yang diuji; dokumen ini adalah
> gerbang + probe siap jalan, bukan vonis lolos. Tidak ada deploy dari QA.
> Titik awal terkunci: ESS v1.7.2 rollback owner; v1.8.0 (1/10) tidak dipakai.
> Mandat: `~/workspace/user/files/Prompt-Koreksi-Keras-Redesign-ESS__1__9_tgon.md`;
> penanda: `qa/redesign-spec/ekstrak-penanda.md` (30 penanda 1.1–9.3).

## Pemetaan skill/role → aturan → keputusan gerbang → bukti

| Skill / role | Aturan spesifik | Keputusan dalam gerbang ini | Bukti yang dituntut |
|---|---|---|---|
| `agency-agents/testing/testing-reality-checker.md` (Hana) | Default "NEEDS WORK"; klaim tanpa screenshot + `test-results.json` = red flag; cross-check klaim vs file/screenshot nyata; automatic fail: journey rusak, inkonsistensi antar-perangkat, elemen interaktif mati | Vonis awal HOLD; PASS hanya dari `probe.mjs` exit 0 + `results.json` + shot yang **dilihat** Hana berdampingan referensi; laporan tim tanpa bukti ditolak, tidak diteruskan | `qa/langkah2/results.json`, `qa/langkah2/shots/*.png`, log perintah persis |
| `agency-agents/design/design-ui-finish-gate-reviewer.md` | PASS/HOLD tertulis per elemen; layar datar/generik/kaku/kosong-tanpa-keputusan ditolak; first-read object + primary action harus terbaca di viewport pertama; states (kosong/loading/error/fokus/sempit) bagian dari produk selesai | Beranda dinilai skor struktur 20 butir (gate ≥18/20 = ≥90%); tiap HOLD menyebut elemen + kondisi verifikasi ulang; "clean/premium" tanpa bukti visual = bukan temuan maupun pujian | Skor `BERANDA-90` di results.json + shot 390 & 1280 terang/gelap berdampingan referensi |
| `webapp-testing` | Recon-then-action: tunggu `networkidle` sebelum inspeksi DOM; selector deskriptif (role/text/id); screenshot bukti; server dikelola terpisah dari script uji | Probe login → networkidle → tunggu hero termuat 900ms → baru ukur/screenshot (aturan owner: gambar termuat penuh sebelum shot); staging dijalankan integrator, probe hanya menembak `BASE_URL` | `probe.mjs` (login `#username/#pass/#loginBtn`, `waitForSelector [data-screen="beranda"].active`) |
| `better-interface` | Escalation trigger = HIGH, tidak dirata-rata: kontrol tanpa nama aksesibel, fokus tak terlihat, terpotong di 320px/200% zoom, kontras gagal, makna hanya warna, error tanpa jalan pulih | Trigger itu jadi FAIL keras di probe (bukan WARN): overflow 320, kontras, aria-label, zoom meta; WARN hanya untuk hal yang memang butuh mata manusia (fokus ring, reduced-motion, aim target 44px) | ID `OVF-320-*`, `A11Y-KONTRAS-*`, `A11Y-NAMA-*`, `A11Y-ZOOM-*` |
| `better-accessibility` | WCAG 2.2: kontras teks 4.5:1, teks besar 3:1 (1.4.3), komponen UI 3:1 (1.4.11), target ≥24×24 AA / aim 44 (2.5.8), status tidak warna saja (1.4.1), reflow 320px (1.4.10), resize 200% (1.4.4), `prefers-reduced-motion`, label & error mengumumkan cara pulih | Probe mengukur pasangan warna **ter-render** (bukan token di kertas) terang+gelap, target nav, nama aksesibel tombol ikon, meta zoom; status semantik dicek berlabel teks (chip), bukan warna saja | ID `A11Y-*` + shot gelap/terang layar sama (penanda 9.2/9.3) |

## Keputusan Langkah 2 yang mengalahkan bacaan lama (catat, jangan diam-diam)

Brief Langkah 2 dari owner mengubah sebagian rencana `ekstrak-penanda.md`.
Gerbang mengikuti brief terbaru; konfliknya dinyatakan di sini agar tidak
diuji dua arah:

1. **Nav: Profil paling kiri + Lainnya; notifikasi TIDAK jadi item nav**
   (bawah maupun sidebar). Perlu perhatian tetap satu baris ringkas di
   Beranda (penanda 1.1) — tujuannya halaman perhatian, bukan item nav.
2. **Monitoring gabungan satu halaman, 3 seksi** — mengalahkan rencana
   "Utility/Sparepart halaman terpisah" (penanda 4.1/9.1 versi lama).
   Yang tetap wajib dari 4.1/4.2/9.1: tanpa tab geser bertumpuk, Monitoring
   hanya baca, input lewat quick action/halaman Input, struktur sama di
   tema gelap. Nama 3 seksi default probe: `Utility,Sparepart,POC` —
   **integrator wajib konfirmasi nama seksi final**; bila beda, set
   `EXPECT_SECTIONS='Utility,Sparepart,Kalibrasi'` saat menjalankan, dan
   catat di laporan. Probe FAIL bila <3 seksi berlabel ditemukan.
3. **Stok = tabel** dengan kolom **Kelas** dan **Buffer** (stok minimum),
   status/filter **Nonaktif**, dan **Import** material berhak role —
   di atas penanda 2.x/3.x (ringkasan satu baris, chip tidak berulang,
   cari satu lapis kontrol tetap berlaku).

## Cara menjalankan (staging nanti, oleh integrator/Hana)

```bash
cd ~/workspace/goals/engineering-smart-system-build/ess-go
BASE_URL=http://127.0.0.1:PORT \
QA_USER=1001 QA_PASS='<kata sandi akun QA staging>' QA_MUTATE=1 \
QA_ROLE_USERS='operator:1001,spv:1002,adminsp:1003,management:1005,administrator:administrator' \
EXPECT_NOTIF='1001:1000,1002:998,1003:998,1004:994,1005:1000,administrator:1000' \
node qa/langkah2/probe.mjs
```

- `EXPECT_NOTIF` di atas = angka kunci seed staging sebelumnya
  (`qa/redesign/probe.mjs`); **sesuaikan dengan seed Langkah 2** sebelum
  jalan — angka persis adalah kunci regresi, bukan tebakan QA.
- `QA_MUTATE=1` hanya di staging ber-seed QA: menguji penolakan meter
  mundur, POC negatif, duplikat tanggal. Ketiganya wajib ditolak server;
  bila diterima = FAIL regresi logika (dan data staging berubah — temuan).
- Probe menolak `BASE_URL` produksi (`ess.alfanza.my.id`) dan menolak jalan
  tanpa akun QA. Exit 1 bila ada FAIL; WARN/MANUAL wajib ditutup mata Hana.
- Keluaran: `qa/langkah2/results.json` + `qa/langkah2/shots/` (Beranda,
  Monitoring, Stok, Laporan 390 terang; Beranda 390/1280 terang+gelap).
  Shot sebelum/sesudah + berdampingan referensi ukuran sama tetap wajib
  dilampirkan tim per layar (mandat Langkah 2) — probe tidak menggantikannya.

## Gerbang terukur per area

### Beranda ≥90% struktur referensi (`BERANDA-90`, skor /20, PASS ≥18)
20 butir biner: hero ada · foto plant termuat (`naturalWidth>0`/bg url) ·
gradasi keterbacaan · urutan hero→metrik · grid metrik ≥3 · panel ≥2 ·
perhatian ringkas ada · perhatian ≤72px satu baris · badge bukan 1000 ·
pencarian · quick action · ikon terisi berwarna ≥3 · angka Rp0 bukan
elemen ≥28px · tanpa donut 100% · kartu biaya ≤5 baris · tanpa baris yatim
"disetujui Rp… · menunggu … · Riwayat" · fokus plant/role terbaca · font
≥11px · tanpa tombol generik "Lihat Laporan" · tanpa daftar perhatian
panjang (chip status ≤6 kemunculan). Plus `BERANDA-ATTN-SAMA`: hitungan
perhatian Beranda = count `/api/notifications` user sama (satu sumber).
Skor <18 = HOLD Finish Gate walau semua fungsi jalan; butir yang kurang
disebut namanya di detail, bukan "kurang mirip" generik.

### Navigasi (`NAV-*`)
Item pertama nav bawah = **Profil** (paling kiri); **Lainnya** ada; tidak
ada label Notifikasi/Peringatan/Perlu perhatian di nav bawah **dan**
sidebar; item aktif `aria-current="page"`; di route Stok sorotan =
Stok/Lainnya, bukan Monitoring (penanda 2.4). Desktop 1280: sidebar tetap
terlihat di shot, bottom nav tidak (cek visual Hana dari
`beranda-1280-*.png`).

### Monitoring gabungan 3 seksi (`MON-*`)
Satu route `#monitoring` (fallback `#monitoring-utility` hanya untuk
mendeteksi build lama — bila fallback yang aktif, seksi tetap wajib 3);
3 heading seksi berlabel; **hanya baca**: 0 `<form>`, 0 tombol
`data-go` ke halaman input di dalam Monitoring; tab segmen ≤3 (ideal 0,
tanpa tumpukan); "Terlambat" ≤2 kemunculan (status bersama diangkat
sekali, penanda 4.3); keadaan kosong jujur: 0 baris isi "—" dan teks
"Belum ada pembacaan/Pembacaan terakhir" ada (4.4).

### Stok tabel + kelas + buffer + nonaktif + import (`STOK-*`)
Ada `<table>` berbaris; header memuat **Kelas** dan **Buffer** (atau
"Minimum"); status/filter **Nonaktif** tersedia; angka `tabular-nums`;
ringkasan "N material" satu baris dan "Stok habis" ≤3 kemunculan (bukan
chip per baris); pencarian ada, kontrol segmen ≤4 (satu lapis); Import
terlihat untuk Administrator dan **tidak** ditawarkan ke Operator
(dua arah, butuh `QA_ROLE_USERS`). Baris terakhir tidak tertutup tombol
melayang: cek visual shot Stok + `INP-SIMPAN` pola yang sama di form.

### Logika tidak berubah (`LOG-*`) — automatic FAIL bila berubah
Notifikasi per role = angka kunci `EXPECT_NOTIF` persis; kebasian tampil
(`/api/data-freshness` menyebut stale/umur); overview angka kunci numerik
masuk akal; meter mundur ditolak (≥400); POC negatif ditolak; duplikat
tanggal ditolak; nol error console/pageerror selama probe. CM/PM/WO tetap
HOLD: tidak ada metrik/menu karangan di shot Beranda/Lainnya (cek Hana).

### Overflow, kontras, a11y (`OVF-*`, `A11Y-*`)
Matriks penuh: lebar **320/390/540/1280** × tema **terang/gelap** × route
beranda/monitoring/sparepart/laporan-utility/utility-input = 40 cek
`scrollWidth-clientWidth ≤ 0`. Kontras pasangan ter-render Beranda
terang+gelap ≥4.5:1 (teks besar ≥3:1); tombol ikon ber-`aria-label`;
target nav ≥24px (aim 44px dinilai dari shot); meta viewport tidak
melarang zoom; fokus keyboard terlihat; `prefers-reduced-motion`
memangkas transisi. Desktop dan mobile shot terpisah — mobile bukan
desktop dikecilkan (bandingkan `beranda-390-*` vs `beranda-1280-*`).

## Tabel 30 penanda → cara verifikasi

`P:` = ID probe otomatis · `M:` = mata Hana pada shot berdampingan
(referensi ukuran sama) · keduanya wajib; probe hijau tanpa M bukan PASS.

| No | Verifikasi |
|---|---|
| 1.1 | P:`BERANDA-90` (perhatian satu baris, tanpa daftar panjang) + `BERANDA-ATTN-SAMA` + `NAV-TANPA-NOTIF`; M: shot Beranda 390 vs referensi, fokus = keadaan plant |
| 1.2 | M: tangga urgensi merah/amber/netral + ikon+label (bukan warna saja) di halaman perhatian; P: chip status ≤6 di Beranda |
| 1.3 | P:`BERANDA-90` badge bukan 1000; M: hitungan per jenis terpisah, kode alat maks 3 + "+N lainnya" |
| 2.1 | P:`STOK-CARI` satu lapis kontrol, `NAV-LAINNYA`; M: Stok/Pemakaian/Riwayat rumah navigasi terpisah di sheet Lainnya/sidebar |
| 2.2 | P:`STOK-RINGKAS`; M: strip satu baris, bukan 4 kartu pengulang |
| 2.3 | P:`STOK-RINGKAS` "Stok habis" ≤3; M: chip hanya pengecualian |
| 2.4 | P:`NAV-SOROT-STOK` + `NAV-ARIA-CURRENT`; M: sorotan tiap route utama termasuk balik dari detail |
| 3.1 | P:`STOK-TABEL`+`STOK-TABULAR`; M: satu baris = nama + satu angka+satuan rata kanan |
| 3.2 | M: nama sentence/title case, kode master utuh, daftar typo dilaporkan ke Admin Sparepart (bukan diperbaiki diam-diam); cari nama asli tetap ketemu (uji manual kata kunci) |
| 3.3 | P:`OVF-*-sparepart`; M: header kelompok menempel, baris terakhir terbaca & terketuk penuh di atas nav/FAB |
| 4.1 | Diubah brief Langkah 2 → P:`MON-3SEKSI`+`MON-TANPA-TABTUMPUK`; M: 3 seksi jelas terpisah dalam satu halaman, bukan tab geser |
| 4.2 | P:`MON-BACA`; M: quick action = jalan tercepat input (dialog dari nav), toast umpan balik |
| 4.3 | P:`MON-CHIP` "Terlambat" ≤2; M: banner status bersama sekali di atas daftar |
| 4.4 | P:`MON-KOSONG`; M: ikon utility berwarna per meter, umur data selalu terlihat |
| 5.1 | M: satu angka utama memimpin Laporan, maks 3 pendukung; P:`LAP-TABEL` |
| 5.2 | P:`LAP-TABEL` header sentence case + `STOK-TABULAR` pola angka; M: total tebal garis atas, zebra tipis, header menempel |
| 5.3 | P:`LAP-GRAFIK` target per hari ≥7; M: label rata-rata tidak menimpa batang, alternatif teks ada |
| 6.1 | P:`LAP-GRAFIK`; M: hari kosong berlabel "Tidak ada data/Belum diisi" (bukan Rp0/kotak putus), hari ini aksen kuning tipis |
| 6.2 | M: ringkasan 7 hari panel utama, unduh aksi sekunder di header panel |
| 6.3 | P:`LAP-UNDUH` "Unduh Excel" verb-first; M: format lain di menu/ghost, status "Menyiapkan…" + toast selesai, file benar-benar terunduh |
| 7.1 | P:`INP-REDAKSI`; M: pola kalimat sama semua meter, angka/tanggal data nyata |
| 7.2 | P:`INP-STATUS`; M: "Belum lengkap · n dari m terisi" selama field kosong, data lama berlabel tanggal |
| 7.3 | P:`INP-SIMPAN` (elementFromPoint field terbawah); M: keyboard mobile terbuka tidak menimpa field aktif |
| 7.4 | M: layar form maks 2 lapis (nav + bilah aksi), tombol Input melayang hilang di halaman Input; P:`OVF-*-utility-input` |
| 8.1 | P:`BERANDA-90` tanpa donut 100% + Rp0 bukan pahlawan; M: kartu biaya dipimpin angka + satu baris konteks |
| 8.2 | M: satu chip "Anggaran belum diatur", tanpa legenda/paragraf pengulang |
| 8.3 | P:`BERANDA-90` kartu biaya ≤5 baris; M: sparkline hanya bila terbaca+berlabel |
| 9.1 | P:`MON-3SEKSI` di tema gelap via matriks `OVF-*-dark-monitoring` + shot gelap; struktur tidak berubah oleh tema |
| 9.2 | M: pasangan shot terang vs gelap layar sama — bentuk kontrol identik, beda token warna saja |
| 9.3 | P:`A11Y-KONTRAS-dark`; M: aksen kuning-merah tipis + ikon utility berwarna hadir di gelap, kontras tidak turun |

## Vonis & aturan tutup gerbang

- **PASS** hanya bila: probe exit 0 (FAIL=0), semua WARN/MANUAL ditutup
  tertulis, 30 penanda terverifikasi P+M tanpa bolong, shot
  sebelum/sesudah desktop+mobile terang+gelap berdampingan referensi
  dilihat Hana, dan Finish Gate tidak menemukan layar datar/generik.
  Sesudah itu pun rilis produksi menunggu persetujuan owner atas shot.
- **HOLD/NEEDS WORK** bila satu saja: skor Beranda <18/20, notifikasi di
  nav, Monitoring <3 seksi atau bisa input, Stok tanpa
  tabel/kelas/buffer/nonaktif/import-berhak, satu angka kunci berubah,
  meter mundur/POC negatif diterima, overflow di lebar mana pun,
  kontras gagal, atau bukti shot/results.json tidak ada.
- Tim pembuat tidak menilai karyanya sendiri; penolakan yang pernah
  terjadi dicatat dan dilampirkan (bukti akhir mandat poin 6).
