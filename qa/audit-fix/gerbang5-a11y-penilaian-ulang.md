# Gerbang 5 — Penilaian Ulang Aksesibilitas + CWV ESS v1.7.1 (independen)

**Verdict: LULUS.**

Lima kegagalan v1.7.0 tertutup terukur di staging saya sendiri:
kontras gelap terendah **4,93:1** (dulu 2,36; syarat ≥4,5), outline
fokus gelap nyata saat Tab **6,40–8,05:1** (dulu 2,59; syarat ≥3),
teks 200% overflow **0px di 16/16 rute** dan label nav bertumpuk
**0** (dulu 7px/15px + bertumpuk), LCP login median **1,50 detik**
(dulu 4,65; syarat ≤2,5), CLS Beranda **0 di 3/3 run** (dulu 0,577;
syarat ≤0,1). Moderate lama juga tertutup: sheet/lonceng
`aria-expanded` jujur + fokus masuk + trap + Escape kembali, error
login/utility ber-`aria-invalid` + `aria-describedby` + fokus.
Tidak ada regresi pada yang dulu lolos (terang 54/54 pasangan,
320px overflow 0 di 34 kombinasi, target <44px kini **0**).

Auditor: role `testing-accessibility-auditor` (agency-agents).
Tidak mengedit `main.go`; tidak menyentuh live.

## 1. Metode dan lingkup

- Staging lokal sendiri: binary `ess-go-gerbang5`
  (md5 `c1a0aaa00ff4ed1f8696ae2d046bcad4`, sama dengan laporan
  fix; health `{"app":"ess-go","status":"ok","version":"v1.7.1"}`)
  di `127.0.0.1:3373`, data QA terpisah di tmp, seed sama seperti
  audit v1.7.0 (administrator/operator/sparepart/manajemen,
  utility 4 hari, stok 0/menipis/normal, kalibrasi terlambat,
  pemakaian menunggu + disetujui).
- Alat dan metode **sama** dengan audit asal: Playwright-core
  1.65.2 + Chromium headless, probe turunan
  `qa/audit-fix/gerbang5-a11y-ulang-probe.mjs`, hasil mentah
  `qa/audit-fix/gerbang5-a11y-ulang-results.json`, log
  `gerbang5-a11y-ulang.log`. Kontras dari warna ter-render
  (computed style + latar efektif komposit alpha + opasitas
  rantai), bukan token. Perluasan dari metode asal, dinyatakan:
  teks 200% diuji 16 rute (asal 8) + cek tumpang-tindih label nav
  dari bounding box; Tab 30 perhentian di Beranda **gelap** dengan
  rasio outline terhadap latar luar terukur per perhentian; trap
  Tab 12× di dalam sheet; inventaris `aria-expanded/haspopup`
  semua pemicu popover. Satu koreksi probe (bukan produk):
  selector dialog diarahkan ke `#sheetWrap` karena
  `[role=dialog]` pertama kini `#popPanel` tersembunyi.
- Lingkup: login + 16 rute, terang + gelap, 390px utama, 320px
  reflow, teks root 200%, zoom browser 200%, viewport 195px
  informasional; keyboard Tab/Enter/Escape/ArrowDown nyata;
  error dipicu nyata (login salah, utility kosong, POC −5);
  CWV 3 run per skenario, kondisi identik audit asal.
- Tetap **tidak terverifikasi** (sama seperti asal, tidak
  diklaim): screen reader nyata (NVDA/VoiceOver), forced-colors,
  axe-core/pa11y/Lighthouse (tidak terpasang, tidak diunduh),
  INP lapangan/CrUX p75, live/finger test Alif.

## 2. Kontras pasangan ter-render (WCAG 1.4.3 / 1.4.11)

763 simpul teks terlihat per tema, 54 pasangan unik per tema
(asal 50 — permukaan baru KPI/subnav), 0 tak tentu gradien,
0 teks besar sehingga semua dinilai ≥4,5.

| Tema | Pasangan | Gagal <4,5 | Terendah | Placeholder terendah |
|---|---|---|---|---|
| Terang | 54 | **0** | 4,88 | 5,71 |
| Gelap | 54 | **0** (asal 1) | **4,93** (asal 2,36) | 6,88 |
| Login terang | 4 | 0 | 5,98 | — |

- Gelap terendah sekarang teks putih di isi `#4468DC` = **4,93**
  (badge "9", segmen "Hari", tombol "Simpan pembacaan"/"Setujui").
  Pasangan yang dulu gagal, "Lihat detail" `#8FA8F0` di kartu
  `#131C2E` = **7,32** (asal `#2B4BC4` = 2,36). Berikutnya tren
  naik `#FF7A72` = 6,71; meta `#A9B8CC` di `#1B2740` = 7,38.
  Angka laporan fix (7,32) tereproduksi persis dari render.
- 1.4.11: outline fokus gelap terukur **saat Tab nyata** di 29
  perhentian Beranda — semua `solid 2px #8FA8F0`, rasio terhadap
  latar luar terendah **6,40** (segmen di wadah `#1B2740`), di
  kartu 7,32, di latar halaman `#0B1220` 8,05 (asal 2,59).
  Batas/isi segmen aktif `#4468DC` terhadap wadahnya `#1B2740`
  = **3,02 ≥ 3** (terhadap latar halaman 3,80); teks putihnya
  4,93 ≥ 4,5. Margin segmen tipis (3,02) tapi lolos dan stabil
  karena pasangan warna tetap, bukan bergantung data.
- Terang tidak regresi: terendah tetap tren naik `#E30613` di
  putih = 4,88; login tombol Masuk 12,68, judul 15,97.
- Batas kartu dekoratif terendah 1,22 (terang) / 1,34 (gelap)
  bukan kegagalan 1.4.11: kartu teridentifikasi teks judul +
  chip berteks, bukan batasnya saja (sama seperti penilaian asal).

## 3. Target sentuh, nama aksesibel, label form (2.5.8, 4.1.2, 3.3.2)

298 target interaktif terlihat per tema (asal 294), 16 rute:

- Di bawah 24×24px: **0**. Di bawah 44px salah satu sisi:
  **0** (asal 1 — segmen "Hari ini" 43×44 kini **44×44**).
  Terkecil sekarang tepat 44×44 (ikon topbar, segmen periode).
- Nama aksesibel: **0** tanpa nama/placeholder-saja dari 298.
  Ikon topbar tetap bernama ("Semua modul", "Pencarian",
  "Perlu perhatian, 9 item", "Buka profil pengguna").
- Label form: **40/40 field** berlabel, 0 tanpa label.
- Status bukan warna saja (1.4.1) tetap lolos: chip berteks
  "Terlambat"/"Menunggu"/"Stok habis", tren kata arah + basis,
  peringatan stok 0 kotak teks berjudul + jalan keluar.

## 4. Keyboard, aria sheet/popover, dan error (2.1.1, 2.4.3, 2.4.7, 3.3.1, 4.1.2)

- Beranda terang dan gelap: 29 perhentian Tab tercatat, semua
  outline `solid 2px` terlihat (gelap §2), tanpa jebakan,
  tanpa fokus tertutup nav lengket. Login: urutan
  NIK → kata sandi → Lihat kata sandi → Masuk → Lupa kata sandi.
- **Sheet Input cepat (dulu Moderate, kini lolos):** Enter →
  `aria-expanded=true`, `aria-haspopup=dialog`, fokus **masuk**
  ke `#sheetClose`; 12× Tab berikutnya **12/12 tetap di dalam
  dialog** (trap bekerja, siklus 4 kontrol); Escape →
  `aria-expanded=false`, fokus kembali ke `#quickBtn`.
- **Lonceng (dulu Moderate, kini lolos):** Enter →
  `aria-expanded=true`, `aria-haspopup=dialog`, fokus masuk
  panel; Escape → `expanded=false`, panel tertutup, fokus
  kembali ke `#bellBtn`. Inventaris pemicu: menu/pencarian/
  lonceng/profil/Input cepat/Lainnya **6/6** ber-
  `aria-expanded` + `aria-haspopup=dialog`.
- Combo material tetap pola APG: combobox, `aria-expanded=true`,
  `aria-controls=matList`, ArrowDown →
  `aria-activedescendant=matList-opt0`, Enter memilih
  "GK230077 — O-RING VITON" + peringatan stok berteks.
- **Error dipicu nyata (dulu Moderate login/utility, kini pola
  POC diikuti):**

  | Skenario | Pesan/live | aria-invalid | aria-describedby | Fokus |
  |---|---|---|---|---|
  | Login salah | "NIK atau kata sandi salah…" `role=alert` | kedua field `true` | keduanya `loginMsg` | `#pass` |
  | Utility kosong | "Isi minimal satu meter dulu." `role=status` | `u_2` `true` | `ucalc_2 uMsg` | `u_2` (field pertama) |
  | POC −5 | "Hasil produksi harus…" `role=status` | `pcs` `true` | `pcsHint` | `#weight` (catatan §7) |

- `prefers-reduced-motion: reduce`: transisi dan animasi
  maksimum **0 detik** di Beranda. Tetap lolos.

## 5. Reflow 320px dan zoom 200% (1.4.10, 1.4.4)

- **320px: lolos penuh, tanpa regresi.** Overflow horizontal
  **0px** di 16 rute + 404 × terang/gelap (34 kombinasi).
- **Teks root 200% @390px (dulu gagal 2/8 rute): overflow 0px
  di 16/16 rute**, termasuk Beranda (asal 7px) dan Input
  Utility (asal 15px); label nav bawah **bertumpuk 0** di semua
  rute (bounding box 5 tombol nav tidak beririsan; label
  membungkus dua baris, mis. "Beran/da", "Monit/oring" —
  terbaca, tidak saling menimpa; screenshot
  `gerbang5-a11y-ulang-390-zoom-teks200-utility-input-terang.png`
  dilihat auditor). Catatan kosmetik, bukan kegagalan 1.4.4:
  nilai field tanggal terpotong visual di dalam input
  (`13/12/2…`, bisa digeser) dan pembungkus label nav janggal.
- **Zoom browser 200%** (CDP `setPageScaleFactor=2`):
  `visualViewport.scale=2`, overflow dokumen 0.
- Viewport 195px (di luar syarat AA, informasional): Beranda/
  Pemakaian/Laporan overflow 0 (asal Beranda 28px), Input
  Utility 25px (asal 60px) — membaik, tetap dicatat apa adanya.
- Viewport meta tetap bersih tanpa `maximum-scale`/
  `user-scalable=no`.

## 6. Core Web Vitals mobile terukur (lab, metode sama)

Kondisi identik audit asal: Chromium headless, 390×844
`isMobile`+sentuh, CPU throttling 4×, Slow 4G emulasi CDP
(latency 150ms, unduh 1,6 Mbps, unggah 750 Kbps), splash
dimatikan (`ess-splash=1`), server staging lokal (TTFB lokal,
bukan internet). 3 run per skenario, median dilaporkan.
Ambang baik: LCP ≤2,5 dtk, INP ≤200ms, CLS ≤0,1.

| Skenario | LCP (3 run) | CLS | FCP | Putusan |
|---|---|---|---|---|
| Login | 1504/1504/1504 ms → median **1,50 dtk** (asal 4,65) | **0** | 0,42–0,43 dtk | **Baik** |
| Beranda reload sesi tersimpan | 844/884/860 ms → median **0,86 dtk** | **0** 3/3 (asal 0,577) | 0,84–0,88 dtk | **Baik** |

- LCP login tetap elemen logo, kini `logo-login-360.png`
  **88KB** (asal 306KB + horizontal 163KB ikut terunduh);
  sumber daya pra-login hanya 4 (Inter 72KB, logo 88KB,
  Space Grotesk 22KB, poster splash 16KB), HTML transfer
  **75KB** gzip (asal ±287KB). Angka laporan fix (1,51 dtk)
  tereproduksi (1,50 dtk).
- CLS Beranda 0 tanpa satu pun layout shift tercatat di 3 run —
  kerangka login tidak lagi digambar sebelum sesi dipulihkan.
  Catatan jujur sama seperti asal: run Beranda sebagian
  terlayani cache (TTFB 3–6ms), LCP 0,86 dtk adalah kunjungan
  berulang; CLS 0 berlaku di kondisi yang dulu menghasilkan
  0,577.
- **INP tetap tidak terukur sebagai INP lapangan** (butuh
  CrUX/RUM p75). Proxy lab skenario sama (ketuk periode →
  lonceng → Escape → Monitoring, CPU 4×): event terlama
  **88ms**, longtask 117ms, CLS interaksi 0. Sinyal ringan,
  bukan bukti INP ≤200ms di lapangan.

## 7. Verdict, sisa catatan, dan yang jangan regresi

**LULUS Gerbang 5 (aksesibilitas + CWV) untuk v1.7.1** pada
lingkup terukur: kelima perbaikan minimum audit asal tertutup
dengan angka di §2/§5/§6, ketiga Moderate (sheet, lonceng,
error login/utility) tertutup di §4, target "Hari ini" 44px,
dan tidak ada regresi pada terang/320px/label/nama/combo/
reduced-motion/status berteks.

Sisa catatan (bukan penghalang gerbang, urut dampak):

1. Error POC −5: `aria-invalid`+`describedby` benar, tetapi
   fokus mendarat di `#weight`, bukan field salah pertama
   `#pcs`. Minor (pesan terumumkan `role=status`); samakan
   dengan pola login/utility bila menyentuh form itu lagi.
2. Margin kontras segmen aktif gelap 3,02 (syarat ≥3) dan teks
   putih di `#4468DC` 4,93 (≥4,5) — lolos, tapi jangan gelapkan
   lagi token isi gelap tanpa mengukur ulang dua rasio ini.
3. Teks 200%: label nav membungkus di tengah kata dan nilai
   tanggal terpotong di dalam input (§5) — kosmetik.
4. Belum terverifikasi tetap: screen reader nyata,
   forced-colors, INP lapangan, LCP kunjungan pertama dengan
   splash owner (metode audit mematikannya), finger test Alif
   di live. Verdict ini verdict staging lab, bukan klaim
   konformansi WCAG menyeluruh.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan penilaian ulang | Bukti |
|---|---|---|---|
| agency-agents `testing-accessibility-auditor` | Default menemukan penghalang; kriteria WCAG per nomor + severity; verdict jujur, bukan teater kepatuhan; bedakan terukur vs tidak terverifikasi | Ukur ulang sendiri di staging, bukan menerima angka laporan fix; sisa catatan POC/margin/kosmetik tetap dilaporkan meski verdict LULUS; SR/forced-colors/INP lapangan dinyatakan belum terverifikasi | Laporan ini §1–§7; `gerbang5-a11y-ulang-results.json` + `.log` |
| `accessibility-engineering` | WCAG 2.2 AA; kontras 4,5 teks / 3 komponen; zoom 200%; target 2.5.8 ≥24 (44 = AAA); audit keyboard manual wajib, otomatis saja tidak cukup | Kontras pasangan ter-render 54/54 dua tema; outline fokus diukur saat Tab nyata gelap (bukan token); teks 200% diperluas 16 rute + cek tumpuk label; 44×44 dicatat sebagai capaian, bukan syarat AA | §2 tabel rasio + 29 perhentian gelap, §3 target, §5 zoom; screenshot `gerbang5-a11y-ulang-390-beranda-gelap.png`, `…-zoom-teks200-utility-input-terang.png` (dilihat auditor) |
| `better-accessibility` | Dialog: fokus masuk + trap + kembali ke pemicu, `aria-expanded/haspopup` jujur; error: `aria-invalid` + `aria-describedby` + fokus field pertama; status isyarat kedua (1.4.1); reflow 320 (1.4.10), resize teks 200% (1.4.4); fokus ring ≥3:1 semua latar bersebelahan (1.4.11) | Sheet diuji trap 12 Tab, lonceng + 6 pemicu popover diinventaris; error login/utility/POC dipicu nyata dan dinilai per field — POC dicatat menyimpang di fokus; chip/tren dinilai ulang berteks | §4 tabel error + sheet/lonceng/combo, §5; screenshot `gerbang5-a11y-ulang-390-login-error.png` (dilihat auditor), `…-390-beranda-gelap-fokus-keyboard.png` |
| `core-web-vitals` | Ukur dulu kondisi dinyatakan; ambang LCP ≤2,5 / INP ≤200 / CLS ≤0,1 pada p75; jangan klaim metrik tanpa bukti runtime; lab ≠ lapangan | Metode lab identik audit asal agar sebanding (Slow 4G, CPU 4×, 3 run median, splash mati dinyatakan); INP dinyatakan tidak terukur, hanya proxy Event Timing 88ms; penyebab perbaikan diverifikasi dari resource terdaftar (logo 88KB, HTML 75KB) | §6 tabel 3 run + median; `cwv` di JSON hasil |

## Daftar bukti

- Probe: `qa/audit-fix/gerbang5-a11y-ulang-probe.mjs`; hasil
  mentah: `qa/audit-fix/gerbang5-a11y-ulang-results.json`;
  log: `qa/audit-fix/gerbang5-a11y-ulang.log` (exit 0).
- Screenshot `qa/audit-fix/gerbang5-a11y-ulang-*.png` (21
  berkas): 390-beranda-terang/gelap, 390-login-fokus-keyboard,
  390-login-error, 390-beranda-fokus-keyboard,
  390-beranda-gelap-fokus-keyboard, 390-sparepart-pakai-stok0,
  390-utility-error, 390-poc-error, 390-utility-input,
  320-beranda/utility-input/sparepart-pakai × terang/gelap,
  390-zoom-teks200-beranda/utility-input-terang,
  390-zoom-browser200-beranda-terang,
  195-setara-zoom200-beranda-terang/gelap. Dilihat auditor:
  beranda gelap, zoom teks 200% utility, login error.
- Binary teruji md5 `c1a0aaa00ff4ed1f8696ae2d046bcad4`
  (v1.7.1), sama dengan yang dilaporkan ter-deploy di
  `laporan-gerbang5-fix.md`; live sendiri tidak disentuh.
