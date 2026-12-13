# ESS v1.4.0 — Rencana QA Detail Beranda (kritik owner 13 Des 2026 09:10 WITA)

Penilai: Hana, Reality Checker (`~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md`).
**Verdict awal: NEEDS WORK.** Naik LOLOS hanya bila semua assertion §2 lulus dengan
JSON probe + screenshot 390px yang bisa dicek ulang. "Sudah lebih rapi" tanpa angka
= ditolak. Uji di staging lokal; live `https://ess.alfanza.my.id` hanya verifikasi
akhir baca-saja. Rencana ini tidak mengubah `main.go`.

Referensi owner: `~/workspace/user/files/209977_3_e246.png`.
Berdampingan terakhir: `qa/astra/berdampingan-referensi.png` (kanan = v1.4.0 staging).

## 1. Baseline terukur v1.4.0 (bukan opini)

Sumber: `qa/astra/probe-results.json` (47/47, operator 390×844) + CSS/JS `main.go`
(dibaca, tidak diedit).

| Fakta | Nilai sekarang | Kritik owner |
|---|---|---|
| Sapaan `#greetTitle` (`main.go:1042`) | 20px/24px, blok `.hero` 56px | font sapaan terlalu besar |
| Judul seksi `.costhead h2`/`.utilhead h2` (`main.go:1080,876`) | 15px | judul ramai |
| Angka `.kpi-num` 19px (`main.go:1073`), `.ubox-big` 17px (`:859`), `.cost-amt` 17px, `.cost-amt2` 16px (`:1086-1088`), teks ring 15px (`:2237`) | 5 tingkat angka besar sekaligus | angka terlalu besar/ramai |
| Ring `.ring` 64×64, `r=27`, stroke 7 (`main.go:1090,2235-2238`) | diameter dalam = 2×(27−3,5) = **47px**; label `disetujui` 11px di y=45 (jarak 13px dari pusat) → lebar tali busur di y itu hanya 2×√(23,5²−13²) ≈ **39px**, teksnya lebih lebar | teks ring mepet/menyentuh batas (terlihat di berdampingan: "81% / disetujui" menempel stroke) |
| Tab `#utilPeriod.seg3` (`main.go:1316-1320,1097-1099`) | label terlihat `Hari/Minggu/Bulan`, `aria-label` "Hari ini/Minggu ini/Bulan ini"; tombol 12,5px, padding 0 11px, `min-height:44px` | tab "Minggu ini" terpotong — label penuh tidak muat di samping judul (lihat hitungan §2C) |
| Kartu sparepart `.costcard` | **164px** (probe), 13 leaf teks | boros vertikal |
| Utility `.utilboxes` 190px, `.ubox` 116px ×4, KPI 107px ×4 (probe) | sekunder utility 4 baris/kotak (nama, angka, sub, tren) | kepadatan sekunder |
| Stroke ikon | registry 1,75, tapi override CSS: `.kpi-ic svg` 1,9 (`:1052`), chev/badge/op-pill/link 2 (`:1045,1076,1083,1096,1106,1112`), `.utrend svg` 2,25 (`:867`), nav tengah 2,25 (`:955`) | ikon kasar, stroke tak konsisten |
| Pintu peringatan | `#bellBtn` top bar (`main.go:1296`, badge `#bellDot`) **dan** bottom nav `Peringatan` (`:1910`, badge `.dot`) — probe: 2 badge angka tampil bersamaan | duplikasi lonceng + Peringatan |
| Tinggi Beranda | `scrollH` 844 (satu layar), tapi kartu terakhir berakhir di y=609, nav mulai y=788 → **celah kosong ±179px** | mengecilkan font/kartu saja memperbesar celah; harus redistribusi ruang, bukan sekadar shrink |

## 2. Assertion persis per kritik (gate, 390×844, terang + gelap, operator + management + admin sparepart)

Semua diukur dari DOM ter-render (computed style + bounding box), sesudah data
termuat dan animasi selesai (tunggu ≥700ms, pola `astra-probe.mjs`). Satu gagal =
NEEDS WORK.

### A. Font sapaan / judul / angka tidak lagi ramai

| ID | Selector | Sekarang | **Target lulus** |
|---|---|---|---|
| A1 | `#greetTitle` | 20/24px | `font-size ≤18px`, `line-height ≤22px`, 1 baris, tidak ellipsis (`scrollWidth ≤ clientWidth+1`); blok `.hero` ≤52px |
| A2 | `.costhead h2, .utilhead h2, .alerthead h2` | 15px | `≤14px`, `line-height ≤18px`, tidak terpotong |
| A3 | `.kpi-num` | 19px | `≤17px` |
| A3 | `.ubox-big` | 17px (padat 15px) | `≤15,5px` |
| A3 | `.cost-amt` / `.cost-amt2` | 17 / 16px | `≤15,5px` / `≤15px` |
| A3 | teks persen di `.ring` | 15px | `≤14px` (lihat juga B) |
| A4 | seluruh leaf teks Beranda | ≥6 ukuran, ≥5 bobot | font terbesar ≤18px; leaf ≥16px **≤5** (sapaan + 4 angka KPI); ukuran font berbeda **≤6**; bobot berbeda **≤4** |
| A5 | teks sekunder (`.kpi-label,.kpi-sub,.ubox-sub,.utrend,.cost-col .cl/.cs,.sub`) | 11–12,5px | tetap 11–12,5px (jangan "dirapikan" dengan mengecilkan sekunder di bawah 11px); gate lama teks ≤12px ≤25% tetap berlaku |

Hierarki yang dituntut: satu puncak (sapaan ≤18), satu tingkat angka utama
(KPI ≤17), sisanya ≤15,5. Desktop ≥1024px di luar scope kritik ini
(`.kpi-num` 20px di `main.go:1142` tidak boleh ikut turun/naik tanpa keputusan
terpisah; probe desktop lama tetap jalan).

### B. Teks ring tidak menyentuh tepi lingkaran

Ukur geometri, bukan kesan visual. Untuk `.ring` (SVG): pusat (cx,cy) dan radius
dalam `rIn = r − strokeWidth/2` dari lingkaran latar; untuk **setiap** `<text>`
di dalam ring ambil `getBBox()`, lalu:

- **B1** Keempat sudut bbox tiap teks berjarak `≤ rIn − 3px` dari pusat
  (kontainmen lingkaran, lebih ketat dari "bbox di dalam kotak"). Ini yang gagal
  sekarang untuk label `disetujui`.
- **B2** Lebar gabungan teks `≤ 2×rIn − 8px` (margin ≥4px kiri-kanan di garis tengah).
- **B3** Lulus juga pada kasus terburuk `100%` dan `0%`: probe menyuntik teks
  persen itu ke DOM ring lalu mengukur ulang B1–B2 (bukan cuma `81%` seed).
- **B4** Bila label `disetujui` tetap di dalam ring: `font-size ≤10,5px`.
  Alternatif sah: ring diperbesar (≥72px) atau label dipindah keluar ring —
  assertion B1–B3 yang menentukan, bukan cara mencapainya.
- **B5** `aria-label` ring tetap menyebut persen + makna (regresi aksesibilitas).

### C. Tab periode tidak overflow di 390px

Hitungan kenapa label penuh tidak muat: lebar dalam kartu utility = 366−20 = 346px;
judul "Pemakaian Utility" + ikon ≈154px; sisa ≈184px. Tiga tombol label penuh
("Hari ini/Minggu ini/Bulan ini", 12,5px + padding 22px) butuh >230px. Jadi hanya
dua bentuk sah: label pendek terlihat penuh, atau label penuh di baris sendiri.

- **C1** Setiap tombol `#utilPeriod button`: `scrollWidth ≤ clientWidth+1`
  (tidak terpotong, tidak ellipsis) — termasuk bila label diganti "Minggu ini".
- **C2** `#utilPeriod` utuh di dalam kartu: `seg.right ≤ card.right − 10px` dan
  `seg.left ≥ 10px` dari tepi kartu; `documentElement.scrollWidth − clientWidth = 0`.
- **C3** Judul dan tab tidak tumpang tindih: `title.right ≤ seg.left − 8px`
  (atau seg di baris bawah judul dengan jarak vertikal ≥6px).
- **C4** Tinggi visual pill aktif ≤34px (sekarang tombol 44px membuat kepala
  utility tinggi), **tetapi** area sentuh tetap ≥44px tinggi — dibuktikan klik
  Playwright pada titik 6px di atas/bawah pill visual berhasil mengganti periode,
  dan gate lama target ≥44px tidak dilanggar diam-diam.
- **C5** `aria-label` tetap lengkap ("Minggu ini"), `aria-pressed` berpindah benar,
  angka utility berubah Hari→Minggu→Bulan (regresi probe lama).
- **C6** Stress 360×740: C1–C3 tetap lulus (tab adalah yang pertama pecah di layar sempit).

### D. Kepadatan sekunder utility & sparepart

- **D1** `.ubox` tinggi **96–108px** (sekarang 116), 4 kotak sama tinggi (±1px),
  maks 4 baris teks/kotak, tiap baris 1 baris tanpa potong
  (`.ubox-name,.ubox-big,.ubox-sub,.utrend`: `scrollWidth ≤ clientWidth+1`),
  leaf teks/kotak ≤5.
- **D2** `.utilboxes` total **≤172px** (sekarang 190); kepala utility
  (`.utilhead`) ≤40px.
- **D3** Leaf teks terlihat di `.costcard` **≤11** (sekarang ±13: judul, bulan,
  badge, 2×label, 2×nominal, 2×sub, persen, label ring, label spark, link).
  Yang dihapus pengulangannya, bukan datanya; nominal + persen + menunggu tetap ada.
- **D4** Padding kartu ≥10px dan jarak antar-seksi Beranda 8–14px — kerapian dari
  ruang napas, bukan dari menjejalkan (cek computed padding/gap).
- **D5** Stress nominal: suntik `Rp99.999.999` ke `.cost-amt` dan angka utility
  6 digit ke `.ubox-big` → tidak overflow kartu, tidak menabrak ring/kotak sebelah
  (kelas `padat` atau mekanisme lain boleh, hasil ukur yang dinilai).

### E. Ikon: stroke seragam, tidak kasar

Scope: semua `svg` ikon terlihat di Beranda + top bar + bottom nav, **kecuali**
`.ring`, sparkline `.spark-wrap svg`, dan chart (itu grafik, bukan ikon).

- **E1** `getComputedStyle(svg).strokeWidth` untuk semua ikon = **satu nilai yang
  sama, ≤1,75** (sekarang himpunannya {1,75; 1,9; 2; 2,25}). Override per-komponen
  di CSS harus hilang, bukan ditambal.
- **E2** Stroke efektif ter-render `strokeWidth × (lebarRender/24)` berada di
  1,0–1,5px untuk semua ikon dan rentang maks−min **≤0,35px**
  (sekarang ±1,03–1,46px).
- **E3** Ukuran per tingkat seragam: ikon chip KPI/utility sama semua (±0px),
  ikon top bar = ikon bottom nav (±0px), chevron sama semua (±0px);
  kombinasi (ukuran, stroke) berbeda **≤4**.
- **E4** Bukti visual: crop 2× (`deviceScaleFactor: 2`) baris KPI + utility +
  nav, berdampingan dengan referensi — Luna melihat sendiri sebelum LOLOS.

### F. Blok sparepart tidak boros vertikal

- **F1** `.costcard` tinggi **≤144px** (sekarang 164; hemat ≥20px).
  Anggaran acuan: padding 20 + kepala ≤28 + grid ≤64–72 (ring boleh naik ke 72
  demi B) + kaki ≤26. Bila ring 72px, kaki sparkline/link harus menyusut/digabung,
  bukan kartu yang membengkak lagi.
- **F2** `.costgrid` tidak menabrak: kolom kiri/kanan tidak overlap ring
  (`leftCol.right ≤ ring.left − 6`, `ring.right ≤ rightCol.left − 6`).
- **F3** "Lihat detail" tetap bisa diklik (area sentuh ≥44px) dan menuju
  `#sparepart-riwayat` (regresi).

### G. Tinggi Beranda & keseimbangan layar

- **G1** `scrollH ≤844` dan `overflowX = 0` untuk operator, management,
  admin sparepart, terang dan gelap (sekarang 844 — tidak boleh regresi jadi scroll).
- **G2** Kartu terakhir terlihat berakhir `≤776px` (di atas nav 56px + margin 12).
- **G3** Celah kartu terakhir → atas nav: **≤120px** pada seed tanpa kartu
  peringatan (sekarang ±179px = GAGAL). Dicapai dengan redistribusi (jarak seksi,
  padding, tinggi KPI ≤96px dari 107, napas dalam kotak), bukan mengembalikan font
  besar. Bila tim memilih membiarkan celah >120, itu keputusan desain tertulis +
  screenshot yang disetujui Luna, bukan lulus diam-diam.
- **G4** Varian seed dengan kartu peringatan tampil (maks 2 baris): tetap
  `scrollH ≤844`, kartu peringatan utuh di atas nav (G2 berlaku untuknya).
- **G5** Top bar ≤52px, `.hero` ≤52px (A1), baris KPI ≤96px, nav ≤60px,
  lingkaran Input tengah tetap 48px (keputusan lama, jangan regresi).

### H. Hanya satu pintu peringatan

- **H1** XOR: tepat satu dari {`#bellBtn` terlihat, bottom nav
  `[data-nav="peringatan"]` terlihat} yang benar. Keduanya tampil = GAGAL
  (kondisi sekarang).
- **H2** Badge angka peringatan tampil di **tepat satu** tempat di viewport
  (sekarang 2: `#bellDot` + `.dot` nav), dan angkanya = jumlah peringatan nyata.
- **H3** Pintu yang dipertahankan berfungsi: klik → sampai ke daftar peringatan
  yang sama (`#peringatan` atau popover berisi daftar), 1 ketuk dari Beranda.
  Pintu yang dihapus tidak meninggalkan badge/area klik hantu.
- **H4** Link "Lihat semua" di kartu peringatan (bila kartu tampil) boleh ada
  sebagai jalan pintas konten, tapi tanpa badge angka kedua; total kontrol
  bernavigasi ke peringatan di Beranda ≤2 dan hanya 1 yang berbadge.
- **H5** Desktop: catat pintu peringatan di sidebar + top bar; duplikasi yang sama
  di desktop dilaporkan, tidak diam-diam dianggap beres oleh perbaikan mobile.

### I. Regresi yang tidak boleh kalah oleh perbaikan detail

- **I1** `qa/astra/astra-probe.mjs` tetap hijau penuh (47 assertion lama; ambang
  tinggi lama yang lebih longgar, mis. sparepart ≤200, digantikan F1 di probe detail).
- **I2** Gate slop lama `GATE LULUS` 63 layar, exit 0 (kontras AA, pill ≤6,
  eyebrow 0, overflow 0, target ≥44px, copy terlarang, console error 0).
- **I3** Kontras AA Beranda terang + gelap = 0 gagal (font mengecil tidak boleh
  mengorbankan kontras; teks besar ≥24px tidak ada lagi, jadi semua dinilai 4,5).
- **I4** Fungsi: login per role, segmented periode, quick action, sheet Lainnya,
  KPI tujuan, tema Terang/Gelap/Otomatis, duplikat utility 409, Good Issue,
  Barang Masuk 403/201 — semua dari probe lama, tidak ditulis ulang.

## 3. Probe terukur (yang harus dibuat & dijalankan tim)

Buat `qa/detail/detail-probe.mjs` meniru pola login `qa/astra/astra-probe.mjs`
(Playwright dari `~/workspace/alfanz-workforce-v1/node_modules/playwright-core`,
staging `http://127.0.0.1:3333` saja), lalu `page.evaluate(DETAIL)` berikut di
Beranda tiap role/tema. Output wajib: `qa/detail/detail-probe-results.json`
(angka mentah + PASS/FAIL per ID §2) dan screenshot §4. Probe mengembalikan
angka; assertion dibandingkan di skrip, bukan di kepala penilai.

```js
const DETAIL = () => {
  const px = v => parseFloat(v);
  const vis = el => { const b = el.getBoundingClientRect(), s = getComputedStyle(el);
    return b.width > 0 && b.height > 0 && s.display !== 'none' && s.visibility !== 'hidden'; };
  const font = s => { const e = document.querySelector(s); if (!e) return null;
    const c = getComputedStyle(e); return { size: px(c.fontSize), lh: px(c.lineHeight),
      weight: c.fontWeight, clip: e.scrollWidth > e.clientWidth + 1 }; };
  const box = s => { const e = document.querySelector(s); if (!e || e.hidden) return null;
    const b = e.getBoundingClientRect();
    return { top: b.top + scrollY, bottom: b.bottom + scrollY, h: b.height, w: b.width,
             left: b.left, right: b.right }; };
  const beranda = document.querySelector('[data-screen="beranda"]');
  const leaves = [...beranda.querySelectorAll('*')].filter(e => vis(e) && e.children.length === 0 && e.textContent.trim());
  const sizes = leaves.map(e => px(getComputedStyle(e).fontSize));
  // Ring: kontainmen lingkaran untuk tiap teks (B1-B3)
  const ring = document.querySelector('.ring');
  let ringM = null;
  if (ring) {
    const bg = ring.querySelector('circle');
    const cx = +bg.getAttribute('cx'), cy = +bg.getAttribute('cy');
    const rIn = +bg.getAttribute('r') - (+bg.getAttribute('stroke-width') || 0) / 2;
    const texts = [...ring.querySelectorAll('text')].map(t => {
      const b = t.getBBox();
      const corners = [[b.x, b.y], [b.x + b.width, b.y], [b.x, b.y + b.height], [b.x + b.width, b.y + b.height]];
      return { t: t.textContent, fs: +t.getAttribute('font-size'), w: +b.width.toFixed(1),
        maxDist: +Math.max(...corners.map(([x, y]) => Math.hypot(x - cx, y - cy))).toFixed(1) };
    });
    ringM = { rIn, limit: +(rIn - 3).toFixed(1), texts,
      unionW: texts.length ? +Math.max(...texts.map(t => t.w)).toFixed(1) : 0,
      ok: texts.every(t => t.maxDist <= rIn - 3) };
  }
  // Tab periode (C1-C3)
  const seg = document.getElementById('utilPeriod');
  const utilCard = document.querySelector('.utilboxes');
  const segM = seg ? { box: box('#utilPeriod'),
    card: box('.utilboxes'), title: box('.utilhead .ttl'),
    buttons: [...seg.querySelectorAll('button')].map(b => ({
      label: b.textContent.trim(), aria: b.getAttribute('aria-label'),
      clip: b.scrollWidth > b.clientWidth + 1,
      w: Math.round(b.getBoundingClientRect().width),
      h: Math.round(b.getBoundingClientRect().height) })) } : null;
  // Ikon (E1-E3): kecualikan ring/sparkline/chart
  const icons = [...document.querySelectorAll('.topbar svg, [data-screen="beranda"] svg, #bottomNav svg')]
    .filter(s => vis(s) && !s.closest('.ring,.spark-wrap,.chart'))
    .map(s => { const b = s.getBoundingClientRect();
      const sw = px(getComputedStyle(s).strokeWidth);
      return { w: Math.round(b.width), sw, eff: +(sw * b.width / 24).toFixed(2) }; });
  // Pintu peringatan (H1-H2)
  const doors = { bell: vis(document.getElementById('bellBtn')),
    nav: !!document.querySelector('#bottomNav [data-nav="peringatan"]'),
    badges: [...document.querySelectorAll('.dot')].filter(vis).map(e => e.textContent) };
  const lastCard = [...beranda.querySelectorAll('.card')].filter(vis).pop();
  const nav = document.getElementById('bottomNav').getBoundingClientRect();
  return {
    scrollH: document.documentElement.scrollHeight,
    overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    fonts: { greet: font('#greetTitle'), costTitle: font('.costhead h2'),
      utilTitle: font('.utilhead h2'), kpiNum: font('.kpi-num'),
      uboxBig: font('.ubox-big'), costAmt: font('.cost-amt'), costAmt2: font('.cost-amt2') },
    leafStats: { max: Math.max(...sizes), ge16: sizes.filter(s => s >= 16).length,
      distinctSizes: [...new Set(sizes)].sort((a, b) => a - b),
      distinctWeights: [...new Set(leaves.map(e => getComputedStyle(e).fontWeight))] },
    heights: { topbar: box('.topbar'), hero: box('.hero'), kpiRow: box('#kpiRow'),
      cost: box('.costcard'), util: box('.utilboxes'),
      uboxes: [...document.querySelectorAll('#uboxList .ubox')].map(e => Math.round(e.getBoundingClientRect().height)),
      costLeaves: [...document.querySelectorAll('.costcard *')]
        .filter(e => vis(e) && e.children.length === 0 && e.textContent.trim()).length },
    gapToNav: lastCard ? Math.round(nav.top - lastCard.getBoundingClientRect().bottom) : null,
    ring: ringM, seg: segM, icons, doors,
  };
};
```

Kasus stress yang wajib ditambah di skrip (sesudah screenshot normal, sebelum
regresi API): ganti teks persen ring jadi `100%` lalu ukur ulang `ring`;
suntik `Rp99.999.999` ke `.cost-amt` (D5); viewport 360×740 untuk C6;
klik offset ±6px dari pill tab aktif untuk C4; klik pintu peringatan untuk H3.

## 4. Bukti yang wajib diserahkan (tanpa ini = NEEDS WORK)

1. `qa/detail/detail-probe-results.json` — angka mentah + PASS/FAIL per ID A1–I4,
   3 role × terang/gelap. "Nol masalah" tanpa JSON = red flag, periksa ulang.
2. Screenshot 390×844: Beranda operator terang + gelap, management, admin
   sparepart; crop 2× ring+tab dan baris KPI/utility/nav (E4).
3. Berdampingan baru `qa/detail/berdampingan-referensi.png`: referensi owner kiri,
   hasil kanan, lebar sama, data staging yang sama seperti probe.
4. Log `astra-probe.mjs` hijau + `slop-gate.mjs` `GATE LULUS` exit 0 (I1–I2).
5. Pemetaan skill → aturan → keputusan → bukti (gerbang `~/AGENTS.md`).

## 5. Tooling QA yang ada & cara menjalankannya

Semua hanya staging lokal `127.0.0.1:3333`; jangan arahkan probe/gate ke live
(keduanya menolak/mutasi: probe regresi API menulis data sesudah screenshot).

```bash
cd ~/workspace/goals/engineering-smart-system-build/ess-go
# 1) Server staging fresh (binary hasil build tim; pola dari qa/astra/seed-staging.mjs)
mkdir -p /tmp/ess-detail-staging
ESS_DATA=/tmp/ess-detail-staging/data.json \
ESS_ADMIN_CREDENTIAL_FILE=/tmp/ess-detail-staging/cred.txt \
PORT=3333 ./ess-go-astra &          # ganti nama binary sesuai build yang diuji
# 2) Seed data QA (6 user role, material, utility, POC, Good Issue)
node qa/astra/seed-staging.mjs
# 3) Probe Astra lama: 47 assertion Beranda + regresi fungsi -> qa/astra/probe-results.json + screenshot
node qa/astra/astra-probe.mjs
# 4) Gate slop lama: 63 layar x 6 role + desktop -> qa/slop-audit/slop-gate-results.json
BASE=http://127.0.0.1:3333 node qa/slop-audit/slop-gate.mjs
# 5) Probe detail baru (dibuat tim dari §3) -> qa/detail/detail-probe-results.json
node qa/detail/detail-probe.mjs
```

- Playwright: kedua skrip mengimpor `playwright-core` dari
  `~/workspace/alfanz-workforce-v1/node_modules/` — tidak perlu install baru.
- Kredensial staging: NIK QA per role `900001` operator, `900002` SPV,
  `900003` shift leader, `900004` admin sparepart, `900005` management,
  `900006` administrator (dari `seed-staging.mjs`/`slop-gate.mjs`). Kata sandi
  staging tertanam di `qa/astra/astra-probe.mjs` dan `qa/astra/seed-staging.mjs`
  — ambil dari file itu saat menjalankan, **jangan salin ke laporan/chat**, dan
  jangan pakai untuk live. `qa/admin-credential.txt` ada (mode 600) tetapi bukan
  kredensial staging QA; jangan ditampilkan/dipakai untuk rencana ini.
- Urutan penting: seed → screenshot/probe visual → regresi API (probe lama sudah
  begitu). Untuk run bersih berikutnya, mulai server dengan `ESS_DATA` baru lalu
  seed lagi; jangan menilai tinggi Beranda dari data sisa mutasi run sebelumnya.
- Celah tooling saat ini: belum ada probe yang mengukur font-size per selector,
  geometri teks ring, stroke ikon, atau jumlah pintu peringatan — itulah §3.
  Gate lama hanya mengukur distribusi ukuran teks (≤12px ≤25%), kontras, pill,
  overflow, target sentuh. Klaim "gate lulus" v1.4.0 tidak menjawab kritik detail ini.

## 6. Kriteria LOLOS / NEEDS WORK

**LOLOS** hanya bila: semua A1–H5 lulus di 3 role × 2 tema dengan JSON §4.1,
I1–I4 hijau, screenshot + berdampingan §4.2–4.3 sudah dilihat Luna, dan tidak ada
keputusan lama yang dilanggar (brand `#00268C`/emas, merah hanya tren/kritis,
Bahasa Indonesia, PM/CM/WO = 0, Input tengah, tema, Barang Masuk hanya Admin
Sparepart, anggaran tidak dikarang).

**NEEDS WORK** (default; satu saja cukup): assertion §2 di luar ambang; teks ring
menyentuh stroke pada `81%`/`100%`; tab terpotong di 390 atau 360; dua pintu
peringatan/dua badge; stroke ikon lebih dari satu nilai; `.costcard` >144px;
Beranda jadi scroll atau celah ke nav >120px tanpa keputusan tertulis; bukti §4
hilang; regresi apa pun merah; laporan tanpa pemetaan skill→bukti.

## 7. Pemetaan skill/role → aturan → keputusan QA → bukti

| Skill/role | Aturan spesifik | Keputusan di rencana ini | Bukti |
|---|---|---|---|
| agency-agents Reality Checker (Hana) | Default NEEDS WORK; bukti visual+angka; "zero issues" = red flag; cross-check klaim vs file/screenshot | Verdict NEEDS WORK; LOLOS hanya via §6; JSON probe wajib | Role dibaca penuh: `testing/testing-reality-checker.md`; baseline §1 dari `probe-results.json` + `main.go:859-1142,2235-2238` |
| Referensi owner `209977_3_e246.png` | Jangkar visual persis, bukan tafsir bebas | Ambang font/tinggi diturunkan dari kritik owner atas berdampingan v1.4.0, bukan selera QA | Kedua gambar dilihat langsung; §1 tabel baseline vs kritik |
| Gate slop lama (Hana) | Teks ≤12px ≤25%, kontras ≥4,5, overflow 0, target ≥44px | Dipakai ulang utuh (I2), ditambah probe detail §3 untuk yang belum terukur | `qa/slop-audit/slop-gate.mjs` dibaca; §5 perintah jalan + celahnya dicatat |
| Probe Astra v1.4.0 | Assertion terukur Beranda + regresi fungsi di staging | Dipertahankan (I1/I4); ambang longgarnya diperketat di §2, bukan dihapus | `qa/astra/astra-probe.mjs` (314 baris) + `probe-results.json` 47/47 dibaca |
