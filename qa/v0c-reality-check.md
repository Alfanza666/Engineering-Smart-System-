# Reality Check v0c — ESS Beranda (Hana / QA Reality Checker)

- **Tanggal:** 12 Des 2026, ~01:05–01:20 WITA
- **Vonis: NEEDS WORK** — jangan deploy ke VPS.
- **Peran:** Testing Reality Checker (agency-agents `testing/testing-reality-checker.md`: default NEEDS WORK, bukti di atas klaim).
- **Yang diuji:** `main.go` (const htmlPage v0c + perbaikan Hana, 1313+ baris) vs spesifikasi `qa/v0c-design-review.md` §9 + referensi v0 `workspace/user/files/208280_0_m9nh.webp`.
- **Hasil tes:** **57 PASS / 4 FAIL dari 61** (`qa/v0c-test-results.json`, run 7 — Playwright headless-shell, 390px + desktop 1280px, jam dibekukan 12 Des 2026 08:00 WITA).
- **Perjalanan vonis:** run awal (sebelum perbaikan Hana) **38 PASS / 18 FAIL**. 14 temuan kecil sudah saya perbaiki sendiri di `const htmlPage` (§4) dan lolos re-test. **4 gagal tersisa semuanya berakar di 2 kontradiksi internal spek** (F-01/F-02) yang TIDAK bisa diperbaiki di level implementasi tanpa melanggar aturan spek lain atau tanpa keputusan owner/desainer. Karena gate §9.1/§9.2 tidak terpenuhi, vonis tetap NEEDS WORK dan **TIDAK deploy**.

## 1. Ringkasan bukti

| Cek | Hasil |
|---|---|
| Integritas: `const htmlPage` di `main.go` == `qa/v0c-htmlPage.html` (byte-identik) | ✅ PASS — diverifikasi ulang tiap injeksi (terakhir 01:20 WITA) |
| Integritas: head/tail Go di luar `htmlPage` == `main.go.bak-v0c-pre` | ✅ PASS — tidak satu baris pun berubah di luar `htmlPage` |
| Kontrak API Go | ✅ Tidak berubah (hanya isi `const htmlPage`) |
| Build lokal Go + `/api/health` + homepage 200 | ✅ PASS (`go build` OK, health `{"app":"ess-go","status":"ok"}`, homepage 200, 83.242 B, identik dengan file qa) |
| Kata terlarang di HTML yang diserve | ✅ `"tanpa shift"` = 0, `"trial"` = 0 |
| Login demo + alur input harian penuh | ✅ PASS — Utility preview+simpan 4 meter, POC simpan, Good Issue kirim + approve (sparepart), Laporan + CSV terunduh |
| Tren merah (2 hari data nyata per meter) | ✅ PASS — `↑ +10%` / `↓ −10%` merah `#E30613`, `— 0%` sama, `—` tanpa kemarin; staging kosong `—` tanpa panah palsu |
| Klik ubox SELAMA animasi masuk | ✅ PASS — klik via `evaluate` saat opacity tile 0,44 → pindah ke Utility (animasi tidak memblokir input) |
| `prefers-reduced-motion` | ✅ PASS — angka langsung nilai akhir, animasi `none` |
| Tanpa error konsol/pageerror | ✅ PASS (setelah perbaikan F-12) |
| Screenshot berdampingan | ✅ `qa/v0c-side-by-side-390.png`, `qa/v0c-side-by-side-desktop.png`, `qa/v0c-beranda-390.png` |

## 2. Temuan — bernomor, dengan bukti

### F-01 — Tinggi tile KPI 90px vs target spek ±68px (§2.2) — KONTRADIKSI SPEK, tidak bisa diperbaiki di implementasi
- **Bukti:** `qa/v0c-test-results.json` — `tinggi tile KPI ±68px` FAIL, `[90,90,90,90]` (awal v0c: 121px; setelah perbaikan Hana: 90px). Breakdown terukur (`/tmp/v0c-measure2.mjs`): padding 6+6 + ikon 24 + margin 4 + label 12 + value 18 + margin 4+2 + badge ~15 = **~90px minimum** dengan elemen-elemen yang §2.2 sendiri wajibkan (ikon 24×24 + label + angka + badge "Segera hadir").
- **Kenapa ini kontradiksi, bukan malas implementasi:** jumlah minimal elemen §2.2 sendiri sudah ≈90px. Target ±68px hanya tercapai bila ikon ATAU badge dihapus — keduanya dilarang spek. Tidak ada susunan CSS yang memenuhi keduanya sekaligus.
- **Yang sudah dilakukan:** label dipendekkan ("PM"/"CM"), badge 1 baris, padding tile 6px 8px, margin ikon 8→4px, line-height eksplisit (12/18/12px). 121px → 90px.
- **Keputusan yang dibutuhkan dari owner/desainer (pilih satu):** (a) terima 90px sebagai tinggi tile KPI dan revisi target §2.2; (b) hapus ikon tile KPI; atau (c) hapus badge "Segera hadir" dari tile (pindah ke judul section). Hana tidak memilih sendiri — ini mengubah desain, bukan bug.

### F-02 — Baris tren pecah 2 baris bila ada data (§3.2: "semuanya dalam satu baris, white-space: nowrap") — KONTRADIKSI SPEK
- **Bukti:** `qa/v0c-test-results.json` — `tren 1 baris SETELAH ada data` FAIL, `baris tren=[2,2,2,1]`; screenshot `qa/v0c-beranda-tren-390.png` (terlihat: "↑ +10% vs / kemarin"). Pengukuran lebar teks (`/tmp/v0c-measure.mjs`, font sistem 390px): `"↑ 10% vs kemarin"` 10px/700 = **86px**; campuran 10px+9px = 74px; semua 9px = 77px. Lebar konten per kolom setelah perbaikan = **65px** (kolom 81px − padding tile 16px). Teks yang diperintahkan TIDAK MUAT 1 baris pada ukuran yang diperintahkan di kolom yang diperintahkan.
- **Kenapa tidak saya paksa `nowrap`:** `nowrap` akan meluber ~21px ke tile tetangga (overlap/clipping) — lebih buruk daripada wrap. Alternatif yang tersedia semuanya melanggar spek lain: font <10px (melanggar §3.2), memendekkan teks (melanggar copy yang diperintahkan owner), melebarkan kolom (melanggar grid 4 kolom §2.1).
- **Dampak turunan:** ubox 112px vs target ±96px (§2.2) — dengan tren 1 baris, hitungan komponennya pas 96px; baris tren kedua (+13px) adalah penyebab utama kelebihan. Jadi FAIL `tinggi tile utility` (112px, kosong maupun berisi data) adalah gejala F-02, bukan temuan terpisah.
- **Keputusan yang dibutuhkan dari owner/desainer (pilih satu):** (a) terima tren 2 baris + ubox ~112px dan revisi §3.2/§2.2; (b) izinkan singkatan tren (mis. "↑ +10%" saja, "vs kemarin" pindah ke `aria-label`/tooltip); atau (c) turunkan font tren di bawah 10px. Hana tidak memilih sendiri.

### F-03 — [DIPERBAIKI] Persen tren tanpa tanda +/− (§3.2: "Teks persen selalu bertanda")
- **Bukti awal:** run 1–3: `"↑ 10% vs kemarin"`, `"↓ 10% vs kemarin"` — tanpa `+`/`−`. Gate §9.2 gagal.
- **Perbaikan Hana:** `dayTrend` kini mengembalikan `"↑ +10% vs kemarin"` / `"↓ −10% vs kemarin"` (minus U+2212). Re-test run 7: PASS. Bukti: `qa/v0c-htmlPage.html` (± baris 670-an, fungsi `dayTrend`), screenshot `qa/v0c-beranda-tren-390.png`.

### F-04 — [DIPERBAIKI] Kemarin usage 0 → panah tanpa persen (melanggar §3.1)
- **Bukti awal:** `dayTrend` mengembalikan `"↑ vs kemarin"` bila `pct() == null` (kemarin 0, hari ini >0). Spek §3.1: K=0 & H>0 → `"—"` tanpa panah + sublabel "Data kemarin belum ada".
- **Perbaikan Hana:** `d==null` kini mengembalikan `{cls:'none', html:'—', aria:'…data kemarin belum ada'}`. Re-test: PASS (kasus LPG tanpa-kemarin + node-test pola yang sama).

### F-05 — [DIPERBAIKI] Tidak ada `aria-label` tren di tile (§3.2)
- **Bukti awal:** `aria-label` keempat ubox = `null`.
- **Perbaikan Hana:** tiap ubox kini punya `aria-label` dari `dayTrend`: `"Listrik LWBP naik 10 persen dibanding kemarin"` / `"…turun 10 persen…"` / `"PDAM Produksi, sama seperti kemarin"` / `"LPG Usage, data kemarin belum ada"` / `"…belum ada input hari ini"`. Re-test run 7: PASS.

### F-06 — [DIPERBAIKI] Grid `repeat(4,1fr)` tanpa `minmax(0,1fr)` (§5 baris 7, gate §9.1) — kolom tidak sama lebar
- **Bukti awal:** lebar ubox `[95,95,78,77]` di 390px — konten panjang (meta) mendorong kolom tetangga.
- **Perbaikan Hana:** `.tiles`, `.uboxes` (+ varian desktop) → `repeat(4,minmax(0,1fr))`. Re-test: `[81,81,81,81]` untuk KPI dan Utility. PASS.

### F-07 — [DIPERBAIKI] Label panjang pecah 2–3 baris (§2.3)
- **Bukti awal:** KPI `"PM Terjadwal"` (65,3px di konten 65px → wrap), `"CM Terbuka"`; note `"Segera hadir — PM"` (92,6px → wrap 2 baris); utility `"Air"`/`"Gas"` (bukan "Air PDAM"/"Gas LPG").
- **Perbaikan Hana:** label KPI `"PM"`/`"CM"` (note `"Segera hadir"` saja, badge merah 9px — lihat F-08); `HOME_METER_LABEL` → `{LWBP, WBP, Air PDAM, Gas LPG}`. Re-test: PASS, semua label 1 baris.

### F-08 — [DIPERBAIKI] Badge "Segera hadir" abu polos, bukan badge merah (§2.2)
- **Bukti awal:** `.tile .note b{color:var(--muted)}` — teks abu biasa.
- **Perbaikan Hana:** badge merah `#E30613` di atas `--accent-soft`, radius 5px, padding 2px 4px, `white-space:nowrap`, 9px/600. Terlihat di `qa/v0c-beranda-tren-390.png`. Re-test: PASS (visual).

### F-09 — [DIPERBAIKI] Pill status dipertahankan di tile utility (§2.4 poin 1: pill dihapus)
- **Bukti awal:** tiap ubox menampilkan pill "Normal" menumpuk di atas nama (+~20px tinggi).
- **Perbaikan Hana:** pill dihapus dari render Beranda (`.ubox-top` + CSS-nya dihapus sebagai dead code); status tetap terbaca via bar + tren. SUSPECT tetap tampil sebagai teks merah `"Perlu dicek"` menggantikan baris meta (§2.4). Modul Utility tidak disentuh (pill di sana tetap).

### F-10 — [DIPERBAIKI] Baris sub "dari batas …" + meta wrap 3–4 baris (§2.4: struktur tile = nama → nilai → tren → bar → meta 1 baris)
- **Bukti awal:** ubox 252–267px: sub wrap 4 baris ("dari batas 4.000 kWh · 6% · sisa 3.780 kWh"), meta wrap 4 baris.
- **Perbaikan Hana:** sub `limitLine` dihapus dari Beranda (tetap dipakai modul Utility); sub hanya tampil bila belum ada input ("Belum ada input hari ini"); `.ubox-sub`/`.ubox-meta` 1 baris + `ellipsis`; line-height eksplisit; `.ubox-name` `display:block`. Ubox 252px → 112px (sisa kelebihan hanya dari F-02).

### F-11 — [DIPERBAIKI] Penghematan vertikal §2.5 tidak diterapkan sama sekali
- **Bukti awal:** dateline `"ESS · PLANT BANJARMASIN · SABTU, 12 DES 2026"` masih tampil di atas sapaan; `.head` margin 14px; `.grid` gap 10px; `main` padding bawah 104px; `main` max-width 1120px.
- **Perbaikan Hana:** dateline dihapus (elemen + assignment JS; tanggal tetap ada di subtext sapaan + `dateChip`/`topDate`); head margin 10px; grid gap 8px; main padding bawah 96px; main max-width **480px**. Re-test: PASS semua.

### F-12 — [DIPERBAIKI, warisan v0b] 1 klik Setujui = 2 POST approve (200 + 409 "status bukan PENDING")
- **Bukti awal:** console error `HTTP 409 /api/sparepart/issue/9/approve` di tiap approve. Akar: `renderBeranda` (:773) dan `renderHistory` (:853) sama-sama `document.querySelectorAll('[data-approve]')` — tombol antrean mendapat 2 listener (pola yang sama ada di `v0b-htmlPage.html:684,764`, jadi ini warisan, bukan defect v0c).
- **Perbaikan Hana:** binding di-scope: `#queueList` di `renderBeranda`, `#sHistory` di `renderHistory` (mengikuti pola guard `_goBound` yang sudah ada untuk `[data-go]`). Re-test run 7: **0 error konsol**. Approve tetap berfungsi (operator tidak melihat tombol, sparepart menyetujui, antrean kosong).

### F-13 — [DIPERBAIKI] Stagger terulang setiap kembali ke Beranda (§6.3: "TIDAK stagger ulang")
- **Bukti awal:** opacity tile 0,245 pada 60ms setelah kembali dari layar lain. Mekanisme: `.screen{display:none}` → `block` me-restart animasi turunan.
- **Perbaikan Hana:** JS menambahkan class `.done` ke `#tiles/#uboxList/#checklist/#queueList` 600ms setelah muat awal; CSS `.done …{animation:none}`. Re-test: opacity 1 saat kembali. PASS. (Transisi layar §6.1 tetap berjalan tiap pindah — itu memang spek.)

### F-14 — [DIPERBAIKI] Quick actions masih ukuran v0b (§2.2: 44px/16px/12px, gap 6px)
- **Bukti awal:** tombol 48px, ikon 18px, label 13px, gap 8px.
- **Perbaikan Hana:** 44px / 16px / 12px / gap 6px. Re-test: PASS.

### F-15 — [DIPERBAIKI] Transisi layar translateY, bukan translateX 12px (§6.1); stagger 320ms bukan 280ms (§6.3)
- **Perbaikan Hana:** `screenIn` → `translateX(12px)`; stagger tile/ubox 320ms → 280ms. Re-test: PASS (240ms, bukan instan).

### F-16 — [DIPERBAIKI] Desktop: konten melebar + kartu meluber setelah max-width 480px
- **Bukti awal:** `main` 1120px (run 1–3). Setelah perbaikan F-11 (480px), kartu `span 5/7/8/4` di grid 12 kolom menjadi terlalu sempit: teks kv/check terpotong di tengah kata ("Rp0 permintaa…", "Rp300.0…", "Belu/ditetapka…") — ditemukan Hana di screenshot desktop run 6.
- **Perbaikan Hana:** di `@media(min-width:1024px)` semua kartu Beranda → `span 12` (1 kolom, seperti mobile). Re-test run 7: `cardOverflow` semua `sw == cw` (422/422), `docOverflow` 0; screenshot `qa/v0c-beranda-desktop.png` bersih. PASS.

### F-17 — [DICATAT, warisan, tidak diubah] Hex literal di luar blok token `:root`
- `.progress` `#E3E6E8`, `.alert` `#F0C4C2`, warna SVG grafik (`#E30613`, `#B3261E`, dll.) — semuanya warisan v0b, bukan tambahan v0c (`diff v0b→v0c` baris `+` tetap 0 hex baru). Tidak diubah karena menyentuh grafik/fungsi warisan; dicatat agar tidak diklaim lolos gate §9.4 secara mutlak.

## 3. Penilaian visual: apakah gayanya SAMA dengan v0?

**Bukti:** `qa/v0c-side-by-side-390.png` (webp referensi vs implementasi), `qa/v0c-side-by-side-desktop.png`, `qa/v0c-beranda-390.png`.

- **Sama:** kartu putih radius 12px + shadow tipis, aksen merah `#E30613` hanya di badge/tombol/tren, kicker kapital 11px abu, 4 kolom KPI + 4 kolom Utility sejajar 1 baris di 390px, Bahasa Indonesia, bottom nav 5 item + tombol tengah merah. Satu layar 390px kini memuat sapaan + KPI + Utility + awal Sparepart (awal v0c: hanya sapaan + KPI + sebagian Utility).
- **Belum sama:** v0 memuat SELURUH dashboard (KPI + workload + alerts + utility + next 7 days + quick actions) dalam satu layar; v0c masih butuh scroll melewati Sparepart/Status/grafik/antrean. Tile KPI v0 ~76px vs v0c 90px (F-01); tile utility v0 ~90px (nilai + delta 1 baris) vs v0c 112px (F-02). Meta utility v0c terpotong ellipsis ("Reading 20…") — harga dari 1-baris-per-baris; di v0 meta tidak ada (hanya nilai + delta + 1 bar target).
- **Keputusan Hana:** gaya sudah sekeluarga dan rapat, tapi kepadatan v0 belum tercapai — dan penyebabnya adalah F-01/F-02, bukan kemalasan implementasi.

## 4. Checklist gate §9 — status akhir

| § | Item | Status |
|---|---|---|
| 9.1 | KPI 4 kolom 1 baris 390px; kolom ≥75px (81px); gap 6px; padding kartu 10px | ✅ |
| 9.1 | Utility 4 kolom 1 baris 390px; kolom sama lebar (minmax) | ✅ |
| 9.1 | Label KPI 10px, angka 15px; label utility 10px, nilai 14px; tanpa angka 20px | ✅ |
| 9.1 | **Tinggi tile KPI ±68px** | ❌ **90px (F-01)** |
| 9.1 | **Tinggi tile utility ±96px** | ❌ **112px (F-02)** |
| 9.1 | `repeat(4,minmax(0,1fr))`; `min-width:0` | ✅ |
| 9.1 | 4 kolom ≥360px; desktop konten max 480px di tengah | ✅ |
| 9.1 | Label super pendek §2.3 ("PM","CM","LWBP","WBP","Air PDAM","Gas LPG") | ✅ |
| 9.2 | Baris tren di bawah nilai; naik `↑ +x%` merah; turun `↓ −x%` merah; tanpa hijau | ✅ |
| 9.2 | "vs kemarin" + persen bertanda | ✅ |
| 9.2 | Tanpa data kemarin: "—" tanpa panah (termasuk K=0) | ✅ |
| 9.2 | Persen dari usage, format Indonesia (koma) | ✅ |
| 9.2 | `aria-label` naik/turun/belum ada | ✅ |
| 9.2 | KPI tanpa tren; Solar tidak di Beranda; Cost Sparepart di bawah Utility | ✅ |
| 9.3 | Transisi layar 240ms (translateX 12px, bukan instan) | ✅ |
| 9.3 | Press state `scale(.98)` + `opacity .92` di `:active` | ✅ (CSS + klik-terbukti-tidak-terblokir) |
| 9.3 | Stagger 280ms/40ms, total <600ms; TIDAK ulang saat kembali | ✅ |
| 9.3 | Count-up 500ms hanya angka berdata; nilai akhir persis data | ✅ |
| 9.3 | Hover desktop hanya warna/border, tanpa transform | ✅ (CSS; `@media(hover:hover)`) |
| 9.3 | Skeleton denyut opacity; tanpa blank; error >2 dtk (warisan, tidak diuji paksa) | ✅ (sebagian — skeleton teruji tampil saat login) |
| 9.3 | `prefers-reduced-motion`: semua motion mati | ✅ |
| 9.3 | Tanpa `transition:all`, tanpa animasi layout | ✅ |
| 9.4 | KPI "—" + "Segera hadir"; Utility 4 tile tarif ORS; merah hanya aksen | ✅ |
| 9.4 | Bahasa Indonesia; "Operator · Plant Banjarmasin"; "vs kemarin" | ✅ |
| 9.4 | Kontras tren merah 4,51:1; target sentuh ≥44px; `:focus-visible` | ✅ |
| 9.4 | Hex literal di luar `:root` | ⚠️ warisan v0b, lihat F-17 |
| 9.4 | Quick actions 44px/16px/12px | ✅ |
| 9.4 | Dateline ganda dihapus | ✅ |

## 5. Perbaikan Hana — ringkas (detail di §2, bukti file:baris di `qa/v0c-htmlPage.html`)

Semua perbaikan hanya di `const htmlPage` (disinkronkan ke `main.go`, head/tail Go tidak berubah — diverifikasi tiap injeksi):

1. `dayTrend`: persen bertanda +/−, K=0 → "—", `aria-label` per tile.
2. Label KPI/utility §2.3 + badge "Segera hadir" merah 9px + nilai utility 14px.
3. Grid `minmax(0,1fr)`; pill dihapus; sub `limitLine` dihapus dari Beranda; meta/sub 1 baris ellipsis; line-height eksplisit; `.ubox-name` block.
4. Dateline dihapus; head 10px; gap 8px; main 480px + padding bawah 96px; quick action 44/16/12.
5. `screenIn` translateX(12px); stagger 280ms + `.done` anti-ulang; binding `[data-approve]` di-scope (hapus 409 ganda).
6. Desktop: semua kartu span 12 (anti-luber di 480px).
7. Catatan perbaikan ditambahkan di blok komentar akhir `v0c-htmlPage.html`.

## 6. Alur yang teruji nyata (bukan klaim)

Login `operator@ess.demo` → Beranda → klik ubox saat animasi (opacity 0,44) → Utility: preview + simpan LWBP 200.420 (usage 220), WBP 100.380 (180), PDAM 21.085,33 (100), LPG 1.050 (50) → Beranda: tren `↑ +10%` / `↓ −10%` / `— 0%` / `—` → POC 100.000 pcs tersimpan → Good Issue Bearing SLS 2 pcs terkirim → antrean tampil → operator tanpa tombol Setujui → login `sparepart@ess.demo` → Setujui → antrean kosong → Laporan + CSV terunduh (berisi 2026-12-12) + laporan per tanggal tampil. Server lokal port 3322, data `/tmp/ess-v0c-qa.json` (fresh tiap run; seed kemarin via API).

## 7. Vonis & tindak lanjut

**Vonis: NEEDS WORK — JANGAN DEPLOY ke VPS 1.**

- Alasan vonis: 4 tes gagal, semuanya berakar di F-01 + F-02 — dua target angka di spesifikasi desain yang saling bertentangan dengan elemen/ukuran yang spesifikasi yang sama perintahkan (tile KPI 68px vs komponen §2.2 yang berjumlah ~90px; tren 1 baris 86px vs kolom 65px). Ini BUKAN kegagalan implementasi yang bisa diperbaiki dengan mengutak-atik CSS lagi — empat putaran perbaikan sudah membuktikan batasnya (KPI 121→90px, ubox 267→112px).
- Yang dibutuhkan sebelum READY: keputusan owner/desainer atas F-01 dan F-02 (opsi tercantum di §2). Setelah keputusan itu ada, perbaikannya kecil (satu putaran) dan re-test Hana bisa langsung jalan.
- Yang TIDAK boleh dilakukan: memaksa `nowrap` pada tren (overlap), mengecilkan font di bawah spek (melanggar §3.2), atau menghapus ikon/badge diam-diam (melanggar §2.2) — ketiganya hanya memindahkan pelanggaran, bukan memperbaikinya.
- Deploy: **TIDAK dilakukan** (sesuai tugas: hanya bila READY). Binary lokal `/tmp/ess-go-v0c-qa` tidak dikirim ke VPS; Traefik/aplikasi lain tidak disentuh. Server lokal 3322 masih jalan untuk inspeksi koordinator (data uji `/tmp/ess-v0c-qa.json`).

## 8. File bukti

- `qa/v0c-reality-check.md` (file ini)
- `qa/v0c-test-results.json` — 57 PASS / 4 FAIL dari 61 (run 7)
- `qa/v0c-test.mjs` — skrip Playwright yang dapat diulang
- `qa/v0c-beranda-390.png` — Beranda 390px (staging kosong, tren "—")
- `qa/v0c-beranda-tren-390.png` — Beranda 390px dengan tren merah +/−
- `qa/v0c-beranda-390-full.png` — full page 390px
- `qa/v0c-beranda-desktop.png` — desktop 1280px (kolom 480px, 1 kolom kartu)
- `qa/v0c-side-by-side-390.png` — referensi v0 (webp) vs implementasi v0c
- `qa/v0c-side-by-side-desktop.png` — referensi v0 desktop vs implementasi v0c
- `qa/v0c-login-390.png`, `qa/v0c-utility-390.png`, `qa/v0c-poc-390.png`, `qa/v0c-sparepart-390.png`, `qa/v0c-laporan-390.png`, `qa/v0c-laporan.csv`
- `qa/v0c-htmlPage.html` — `const htmlPage` final (sinkron dengan `main.go`, byte-identik)
