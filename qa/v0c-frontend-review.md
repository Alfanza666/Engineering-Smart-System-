# Review Frontend v0c — ESS Beranda: grid 4 kolom, tren vs kemarin, motion

- **Tanggal:** 12 Des 2026
- **Peran:** Frontend Developer (agency-agents)
- **Basis:** `qa/v0b-htmlPage.html` (921 baris) diinjeksi utuh sebagai `const htmlPage`
  baru di `main.go`, lalu delta v0c di atasnya. Kontrak API Go, struct, handler,
  dan `main()` **tidak diubah** — hanya isi `const htmlPage`.
- **File yang diubah (hanya 3):** `main.go`, `qa/v0c-htmlPage.html`,
  `qa/v0c-frontend-review.md` (file ini). Backup: `main.go.bak-v0c-pre`.
- **Hasil singkat:** binary lokal **OK** (build + curl 200 + API flow + 15 tes
  node lolos). **Belum diverifikasi:** screenshot 390px/desktop + uji fungsi
  nyata di browser (tugas QA), dan deploy ke VPS (tugas koordinator).

---

## 1. Pemetaan skill → aturan → keputusan → bukti

Nomor baris skill merujuk file `SKILL.md` di `~/workspace/custom-skills/`;
nomor baris bukti merujuk `qa/v0c-htmlPage.html` (1038 baris).

| # | Skill | Aturan spesifik (file:baris) | Keputusan di v0c | Bukti cek |
|---|---|---|---|---|
| 1 | hallmark | Semua warna & font lewat token `:root`, tanpa literal di luar blok token — `hallmark/SKILL.md:20` | Tren merah pakai `var(--primary)`, abu pakai `var(--muted)`, skeleton pakai `var(--surface)`; **tidak ada hex literal baru** di luar `:root` pada baris kode v0c | `v0c-htmlPage.html:114-116` (`.utrend`), `:227` (`.skel`); `diff v0b→v0c \| grep '^+' \| grep '#[0-9A-Fa-f]'` = 0 di luar komentar |
| 2 | hallmark | Jangan `transition: all`; jangan animasi `width/height/top/left` — `hallmark/SKILL.md:21` | Semua transisi/animasi v0c menyebut properti eksplisit (`transform`, `opacity`, `background-color`, `border-color`); keyframes hanya `transform` + `opacity` | `v0c-htmlPage.html:81` (`.btn`), `:105` (`.ubox`), `:160` (`.mcard`), `:216-219` (keyframes); `grep -c 'transition:all'` = 0 |
| 3 | hallmark | Setiap animasi punya fallback `prefers-reduced-motion: reduce`; konten terlihat tanpa scripting — `hallmark/SKILL.md:26` | Reduced-motion mematikan `transition` **dan** `animation`; `countUp` set nilai akhir langsung bila `REDUCED`; skeleton hanya ada di shell yang memang butuh JS (login), jadi tanpa JS tidak ada skeleton menggantung | `v0c-htmlPage.html:39`, `:650-652`; tes node kasus 13/13b (reduced-motion → nilai akhir langsung, 0 rAF) |
| 4 | hallmark | Jangan invent metrik / angka — `hallmark/SKILL.md:27` | Tren dihitung dari `DATA.utility` nyata (`dayTrend`); tanpa data = `—` tanpa panah (tanpa panah palsu); KPI tetap `—` + `Segera hadir` | `v0c-htmlPage.html:670-681` (`dayTrend`), `:702-705` (tile KPI); tes node 9 kasus tren lolos (lihat §5) |
| 5 | hallmark | Jangan label kapital ter-tracking — `hallmark/SKILL.md:28` | **WAIVER WARISAN v0b:** kicker kapital dipertahankan (mandat owner "ikuti v0 persis"); v0c tidak menambah label kapital baru; label tile/kotak 10px sentence case | `v0c-htmlPage.html:99,108` (label 10px); kicker tidak disentuh |
| 6 | hallmark | Jangan meta middle-dot, panah menempel link, dot status dekoratif — `hallmark/SKILL.md:29` | Panah tren **bukan** dekorasi dan **bukan** menempel link: panah adalah data arah + persen + teks `vs kemarin`, sehingga makna tidak bergantung pada glyph saja. Meta `·` warisan v0b tidak diubah (di luar delta v0c) | `v0c-htmlPage.html:670-681`, `:724` |
| 7 | hallmark | `transform` dan `opacity` saja; satu reveal, terlihat by default — `hallmark/SKILL.md:137` | Motion v0c hanya `transform`/`opacity`; satu keyframe masuk (`rise`) dipakai ulang; keadaan akhir animasi = keadaan normal (terlihat) | `v0c-htmlPage.html:216-226` |
| 8 | no-slop-ui | Kartu radius 8–12px, shadow maks `0 2px 8px`, tanpa glow — `no-slop-ui/SKILL.md:30` | Dipertahankan (radius 12px, shadow `0 1px 3px`); skeleton radius 10px, tanpa glow, tanpa gradien/kaca | `v0c-htmlPage.html:227` |
| 9 | no-slop-ui | Transisi 100–200ms, opacity/warna saja, tanpa transform — `no-slop-ui/SKILL.md:35` + tanpa transform saat hover — `no-slop-ui/SKILL.md:88` | **PENYIMPANGAN TERCATAT** atas perintah owner (motion 12 Des 09:00): press state `:active` scale `.98` (120ms, ease-out, bukan bounce); hover **hanya** warna/border (tanpa transform); durasi layar 240ms / stagger 320ms sedikit di atas 200ms — mitigasi: ease-out, tanpa bounce, tanpa scale saat hover | `v0c-htmlPage.html:229-233`; lihat §4 |
| 10 | no-slop-ui | Larang metric-card grid sebagai layout default — `no-slop-ui/SKILL.md:86` | **WAIVER WARISAN v0b** (koreksi owner: layout kompak dipertahankan) — v0c memperluas ke 4 kolom sejajar atas perintah owner eksplisit; mitigasi Qwen dicatat terbuka di §3 | `v0c-htmlPage.html:95,104` |
| 11 | no-slop-ui | Larang status dot via `::before`; larang nav badge tanpa data nyata — `no-slop-ui/SKILL.md:90-91` | Dipertahankan: tren memakai teks + panah (bukan dot); badge nav tetap hanya bila ada antrean nyata (`buildNav` warisan v0b, tidak disentuh) | `v0c-htmlPage.html:114-116`, `:724` |
| 12 | no-slop-ui | Larang eyebrow label — `no-slop-ui/SKILL.md:83` | Waiver warisan v0b (kicker = sistem v0, bukan eyebrow hero); v0c tidak menambah kicker | Tidak ada `.kicker` baru |
| 13 | impeccable | "The brief wins" — `impeccable/SKILL.md:28` | Perintah owner (4 kolom + panah merah dua arah + motion) menang atas kritik Qwen dan atas larangan pola skill; penolakan Qwen + mitigasi dicatat terbuka di §3, bukan disembunyikan | §3 di file ini |
| 14 | impeccable | Mode Operate: scanability di atas ekspresi — `impeccable/SKILL.md:38` | Motion v0c ringan (≤320ms, transform/opacity), tidak memperlambat input harian; grid rapat tapi angka tetap `tabular-nums` | `v0c-htmlPage.html:216-233`; `.num` warisan v0b |
| 15 | impeccable (craft-floor) | Motion: satu momen authored, ease-out dari default yang sudah terlihat — `impeccable/reference/craft-floor.md:9` | **CATATAN:** owner memerintahkan stagger + transisi layar + count-up (tiga momen). Mitigasi: satu keyframe masuk (`rise`) dipakai ulang, durasi pendek, konten berakhir di keadaan normal yang terlihat | `v0c-htmlPage.html:216-226` |
| 16 | impeccable (craft-floor) | States: hover, disabled, loading, error, empty — `impeccable/reference/craft-floor.md:11` | v0c menambah loading (skeleton `#tiles`/`#uboxList`) + hover + press; error/empty warisan v0b dipertahankan | `v0c-htmlPage.html:334,339` (skeleton), `:229-233` |
| 17 | impeccable (craft-floor) | Unicode glyph/emoji bukan sistem ikon — `impeccable/reference/craft-floor.md:35` | Ikon tetap SVG Lucide-style; panah tren adalah glyph **data** (arah + persen + teks), bukan pengganti sistem ikon | `v0c-htmlPage.html:670-681` |
| 18 | bahasa-indonesia | Prosa lugas, mulai dari hasil/diagnosis — `bahasa-indonesia/references/core.md:119`; bedakan `di` vs `di-` — `core.md:111`; tanpa `yang mana` — `core.md:81` | Teks tren `↑ 12,5% vs kemarin` (angka dulu, arah jelas); copy baru v0c hanya `vs kemarin`; tidak ada kalke | `grep 'yang mana'` = 0 di `v0c-htmlPage.html`; `v0c-htmlPage.html:670-681` |

---

## 2. Delta v0c — daftar baris yang diubah

Basis `v0b-htmlPage.html` (921 baris) → `v0c-htmlPage.html` (1038 baris).
Semua nomor baris di bawah merujuk `qa/v0c-htmlPage.html`.

### 2.1 Grid 4 kolom sejajar (semua lebar)

| Baris | Perubahan |
|---|---|
| `:95-96` | `.tiles` → `repeat(4,1fr)`, `gap:6px`; `.tiles .tile{padding:8px}` |
| `:97` | `.tile-ic` 28px → 24px (mobile) |
| `:99-101` | `.tile .label` 11px → **10px**; `.tile .value` 20px → **15px**; `.tile .note` 11px → **10px** (+ `overflow-wrap:break-word`) |
| `:104-105` | `.uboxes` → `repeat(4,1fr)`, `gap:6px`; `.ubox` padding 12px → **8px** + `transition` transform |
| `:106-107` | `.ubox-top` menumpuk vertikal di mobile (`flex-direction:column`, gap 4px); `.ubox-top .pill` boleh wrap (pill `Belum diisi`/`Mendekati batas` tidak muat 1 baris di ±65px) |
| `:108-112` | `.ubox-name` 13px → **10px**; `.ubox-big` 20px → **15px**; `small` 12px → **10px**; `.ubox-sub` 12px → **10px**; `.ubox-meta` 11px → **10px** |
| `:118` | `.kpis,.utilboxes{padding:10px}` (kartu lebih rapat di mobile) |
| `:256-272` | Desktop `≥1024px`: tetap 4 kolom, gap 8px, ukuran v0b kembali (label 11px, angka 20px, padding kartu 14px, `.ubox-top` baris lagi) |
| `:644` | `HOME_METER_LABEL` → `{5:'LWBP',4:'WBP',1:'Air',2:'Gas'}` (label super pendek; detail PDAM/LPG tetap di baris meta tiap kotak). `HOME_METER_ORDER=[5,4,1,2]` tidak berubah — Solar (id 3) tetap tidak di Beranda |

Lebar kolom terhitung di 390px: konten 362px − padding kartu 20px − gap 18px = **±81px/kolom**, isi ±65px setelah padding tile 8px. Label `PM Terjadwal` (10px) muat 1 baris; `Segera hadir — PM` wrap 2 baris (diterima — lihat §3).

### 2.2 Indikator tren merah vs kemarin

| Baris | Perubahan |
|---|---|
| `:114-116` | `.utrend` 10px/700; `.up/.down` merah via `var(--primary)` (= `#E30613`, token); `.flat/.none` abu via `var(--muted)` |
| `:650-681` | Helper baru: `REDUCED`, `countUp`, `runCountUps`, `dayTrend(mid,td,yd)` |
| `:711,724` | `renderBeranda`: `tr=dayTrend(m.id,td,yd)`; span tren disisipkan antara `.ubox-big` dan `.ubox-sub` |
| `:718,728` | Nilai usage ubox dibungkus `<span data-count>` untuk count-up; `runCountUps($('uboxList'))` |

Logika `dayTrend` (hitung di JS dari `DATA.utility`, **API Go tidak diubah** —
tiap reading sudah punya `meter_id`, `date`, `usage` dari `GET /api/utility`):

- Ada reading hari ini + ada reading **tanggal kalender kemarin** per meter:
  naik → `↑ 12,5% vs kemarin` (merah); turun → `↓ 12,5% vs kemarin` (merah);
  sama → `— 0% vs kemarin` (abu).
- Tanpa reading kemarin, atau tanpa reading hari ini, atau data kosong
  (staging) → `—` abu **tanpa panah** (tanpa panah palsu).
- Kasus tepi: usage kemarin `0` (bagi-nol) → panah tanpa persen (`↑ vs kemarin`);
  kemarin `0` + hari ini `0` → `— 0% vs kemarin`. Data 2 hari lalu **bukan**
  kemarin → `—` (hanya tanggal kalender sebelumnya yang dihitung).

### 2.3 Motion (perintah owner 12 Des 09:00 WITA)

Lihat §4 untuk tabel durasi/easing + bukti tidak memblokir input.

### 2.4 Yang dipertahankan (koreksi lama, tidak disentuh)

- KPI PM/CM/WO: `—` + `Segera hadir` (`:702-705`), tanpa data palsu.
- Utility Beranda 4 kotak LWBP/WBP/Air (PDAM)/Gas (LPG); Solar hanya di modul
  Utility (`HOME_METER_ORDER=[5,4,1,2]`, `:642`; kata `Solar` di HTML hanya di
  komentar/kode modul Utility — 6 hit, 0 tile Solar di Beranda).
- Cost Sparepart tepat di bawah Utility; merah `#E30613` hanya aksen;
  Bahasa Indonesia; token warna/font hanya di `:root` (`:13-23`, tidak diubah).
- Seluruh logika JS lain, semua id elemen, semua endpoint, dan seluruh CSS di
  luar baris di atas = warisan v0b tanpa perubahan.

### 2.5 Injeksi ke `main.go`

- `main.go` lama 1115 baris (htmlPage v0, `:157-997`) → baru 1313 baris.
- Bukti hanya `const htmlPage` yang berubah: `diff` head (baris 1–156) **SAMA**;
  tail (dari `func main() {` sampai akhir) **SAMA** (`func main` lama baris 999,
  baru baris 1197 — geser karena htmlPage lebih panjang). Backup:
  `main.go.bak-v0c-pre`.
- **Catatan gofmt (bukan defect v0c):** `gofmt -l main.go` menandai file, TAPI
  ketiga backup lama (`main.go.bak-v0-pre`, `main.go.bak-v0b-pre`,
  `main.go.bak-v0c-pre`) juga ditandai — selisihnya adalah perataan field
  struct di kode Go lama (format gofmt 1.27), bukan isi `const htmlPage`.
  Sengaja **tidak** dijalankan `gofmt -w` karena tugas melarang mengubah satu
  baris pun di luar `const htmlPage`.

---

## 3. Kritik Qwen-4-Max atas rencana v0c — dicatat terbuka, tidak disembunyikan

Kritik dijalankan koordinator via `second_brain.py` (775 token). Keputusan
koordinator: **perintah owner MENANG atas Qwen** untuk poin 1–2. Yang saya
lakukan adalah mitigasi di dalam implementasi, bukan menyembunyikan penolakan.

| # | Kritik Qwen | Keputusan | Mitigasi yang diterapkan di v0c |
|---|---|---|---|
| 1 | 4 kolom di 390px, font 10px/14px: **DITOLAK** — kolom ±75–80px, risiko tidak terbaca, WCAG | **Perintah owner menang** — 4 kolom sejajar tetap wajib | Label super pendek (`LWBP`/`WBP`/`Air`/`Gas`, `:644`); angka `tabular-nums` (`.num` warisan v0b); padding tile 8px + padding kartu 10px (`:96,:118`); pill status boleh wrap (`:107`); `.ubox-top` menumpuk di mobile (`:106`); angka 15px (bukan 14px) |
| 2 | Panah merah dua arah: **DITOLAK** — merah = peringatan, arah saja tanpa beda warna membingungkan | **Perintah owner menang** — panah merah dua arah tetap wajib | Panah **selalu** disertai persen + teks `vs kemarin` (`:670-681`), jadi arah terbaca dari angka + kata, bukan dari warna/panah saja; sama/tanpa data = `—` abu tanpa panah |
| 3 | Label kapital kecil: **DITOLAK** — v0 pakai kapital penuh/title case | Kicker kapital warisan v0b dipertahankan (waiver lama, §1 baris 5); v0c tidak menambah label kapital | Label tile/kotak v0c 10px sentence case (`:99,:108`) |
| 4 | Kartu putih + aksen `#E30613`: **DITERIMA** | Dipertahankan | Token `:13-23` tidak diubah |
| 5 | `—` tanpa panah bila tanpa data: **DITERIMA** | Diterapkan | `dayTrend` mengembalikan `{cls:'none',html:'—'}` untuk kosong/tanpa-kemarin (`:670-681`); tes node kasus 1, 2, 9 |

**Risiko yang tersisa dan saya akui:** di 390px, `.ubox-sub` (baris batas harian)
dan `.ubox-meta` (reading + biaya) tetap wrap 3–4 baris per kotak — kotak
Utility mobile jadi lebih tinggi dari v0b. Itu harga dari perintah 4 kolom;
alternatif (menyembunyikan meta di mobile) saya tolak karena meta memuat tarif
resmi ORS yang merupakan isi desain v0b §3.6. Bila owner menilai kotak terlalu
tinggi, opsi berikutnya adalah memendekkan `limitLine` khusus ubox — bukan
keputusan saya sendiri, perlu arahan owner/koordinator.

---

## 4. Implementasi motion — durasi/easing per animasi + bukti tidak memblokir input

Perintah owner 12 Des 09:00 WITA (rasa v0 yang smooth). Semua di
`v0c-htmlPage.html:212-233` (CSS) + `:650-668` (JS count-up).

| Animasi | Durasi / easing | Elemen | Bukti baris |
|---|---|---|---|
| Transisi antar layar/tab (fade + slide naik) | **240ms ease-out** | `.screen.active` | `:216-217` (`screenIn`: opacity 0→1, translateY 6px→0) |
| Stagger masuk kartu KPI + kotak Utility | **320ms ease-out**, delay 0/40/80/120ms | `.tiles .tile`, `.uboxes .ubox` | `:218,220-223` (`rise`: opacity 0→1, translateY 8px→0) |
| Stagger masuk daftar (status input, antrean) | **300ms ease-out**, delay 0/50/100ms | `.check li`, `.queue li` | `:224-226` |
| Count-up angka | **500ms**, ease-out kubik (`1-(1-p)^3`), via `requestAnimationFrame` | Nilai usage ubox (`data-count`, fmt `num`) + biaya sparepart (`data-count`, fmt `rp`) | `:651-668`, pemakaian `:718,728,737-738,742` |
| Press state instan | **120ms ease-out**, scale `.98` | `.btn`, `.ubox`, `.mcard`, `.quick button`, `.bottomnav button`, `.nav button` (`:active`) | `:229`; transisi ditambahkan di `:81,:105,:160` |
| Hover halus (desktop saja) | 150ms (warisan), warna/border saja — **tanpa transform** | `.ubox`, `.mcard`, `.quick button`, `.bottomnav button`, `.nav button` | `:230-233` (`@media(hover:hover)`) |
| Skeleton/loading | **1200ms ease-in-out infinite**, opacity 1↔.55 saja | `.skel` di `#tiles` (104px) dan `#uboxList` (150px) saat data belum dimuat | `:219,227`, HTML `:334,339` |

**Bukti animasi tidak memblokir klik/input:**

1. `grep -c 'pointer-events' v0c-htmlPage.html` = **0** — tidak ada satu pun
   deklarasi `pointer-events` di animasi (atau di mana pun). Animasi CSS
   `transform`/`opacity` secara spesifikasi tidak menahan event pointer;
   elemen tetap menerima klik selama animasi masuk berjalan, termasuk selama
   delay stagger (fill `both` hanya mengubah opacity, bukan hit-testing).
2. Tidak ada `transition: all`, tidak ada animasi `width`/`height`/`top`/`left`
   (hallmark §1 baris 2) — tidak ada layout thrash yang bisa menunda input.
3. Count-up hanya mengubah `textContent` via `requestAnimationFrame` 500ms,
   tanpa memblokir thread; nilai akhir selalu ditulis eksplisit di frame
   terakhir (`:651-663`).
4. `prefers-reduced-motion: reduce` mematikan **semua** transisi + animasi
   (`:39`), dan `countUp` menulis nilai akhir langsung tanpa rAF bila
   `REDUCED` (`:650-652`) — diverifikasi tes node kasus 13/13b (0 frame rAF).
5. **Batasan jujur:** tidak memblokir input adalah klaim yang saya buktikan
   secara statis (0 `pointer-events`, properti aman) + logika; uji klik
   sungguhan saat animasi berjalan (tap ubox di 100ms pertama) adalah tugas
   **QA di browser nyata** — belum saya lakukan karena subagent ini tidak
   punya live browser (lihat §6).

**Penyimpangan yang saya catat (bukan disembunyikan):** no-slop-ui membatasi
transisi 100–200ms opacity/warna saja + tanpa transform (§1 baris 9), dan
craft-floor menghendaki satu momen authored (§1 baris 15). Perintah owner
(12 Des 09:00) secara eksplisit meminta scale press, stagger, dan transisi
layar 200–300ms — perintah itu menang (impeccable "The brief wins", §1
baris 13; no-slop-ui sendiri: "preserve the user requirement and explain the
tradeoff"). Mitigasi: scale hanya `.98` di `:active` (bukan `:hover`),
ease-out tanpa bounce, hover tanpa transform, durasi ≤320ms.

---

## 5. Verifikasi lokal (dilakukan 12 Des 2026, ~01:03 WITA)

| Cek | Perintah / cara | Hasil |
|---|---|---|
| Go build | `~/workspace/tools/go/bin/go build -o /tmp/ess-go-v0c .` | **OK** — binary 10.027.604 byte |
| Health | `curl 127.0.0.1:3321/api/health` (binary lokal, `ESS_DATA=/tmp/ess-v0c-test.json`, port 3321) | **200** `{"app":"ess-go","status":"ok"}` |
| Homepage | `curl 127.0.0.1:3321/` | **200**, 80.001 byte; `diff` vs `qa/v0c-htmlPage.html` = **identik byte-per-byte** |
| Kata terlarang | `grep -c` di HTML yang diserve | `tanpa shift` = **0**, `trial` = **0** |
| Grid 4 kolom | `grep -c 'repeat(4,1fr)'` di HTML serve | **5** (`.tiles` + `.uboxes` base, `.kpis .tiles` + `.utilboxes .uboxes` desktop, `.quickcard .quick` warisan v0b) |
| Tren | `grep -c` di HTML serve | `vs kemarin` = 14, `utrend` = 5, `dayTrend` = 7 |
| Motion | `grep -c` di HTML serve | `screenIn` = 2, `skelPulse` = 2, `countUp` = 3 |
| JS syntax | `node --check` pada `<script>` yang diekstrak dari file v0c | **OK** (40.873 byte) |
| Logika tren + count-up | `node /tmp/v0c-trend-test.js` — ekstrak fungsi **asli** dari file v0c, 15 kasus | **15 lolos, 0 gagal** (lihat bawah) |
| API flow (data tren nyata) | Login demo → `POST /api/utility` meter 5 (LWBP) 11 Des usage 200, 12 Des usage 220; meter 4 (WBP) 11 Des 200, 12 Des 180 → `GET /api/utility` | **OK** — usage tersimpan sesuai `calc()`; pasangan angka ini persis kasus 3 (naik 10%) dan 4 (turun 10%) di tes node |
| Token hex | `diff v0b→v0c` baris `+` | **0** hex literal baru di luar komentar (tren/skeleton pakai `var(--*)`) |
| Backtick | `grep -c '`'` | **0** (aman untuk raw string Go) |

**Tes node `/tmp/v0c-trend-test.js` (15 kasus, semua lolos):**

1. staging kosong → `—` (tanpa panah) · 2. ada hari ini, tanpa kemarin → `—` ·
3. naik 220 vs 200 → `↑ 10% vs kemarin` · 4. turun 180 vs 200 → `↓ 10% vs kemarin` ·
5. sama 200 vs 200 → `— 0% vs kemarin` · 6. kemarin usage 0, hari ini 50 →
`↑ vs kemarin` (tanpa persen, anti bagi-nol) · 7. kemarin 0 + hari ini 0 →
`— 0% vs kemarin` · 8a/8b. isolasi per meter (5 naik, 4 turun) ·
9. data 2 hari lalu saja → `—` · 10. count-up `num` 0→`1.234,5` ·
11. count-up `rp` 0→`Rp250.000` · 12. count-up target null → `Rp0` ·
13/13b. reduced-motion → nilai akhir langsung, 0 frame rAF.

Server uji sudah dimatikan; data uji di `/tmp` sudah dihapus. Binary lokal
`/tmp/ess-go-v0c` **tidak** di-deploy ke mana pun.

---

## 6. Yang BELUM diverifikasi — untuk QA + koordinator

1. **Screenshot 390px + desktop berdampingan dengan referensi v0** (tugas QA):
   grid 4 kolom sejajar di 390px, keterbacaan label 10px/angka 15px, tinggi
   kotak Utility (sub + meta wrap), stagger + transisi layar terlihat halus.
   Subagent ini tidak punya live browser — tidak ada screenshot yang saya klaim.
2. **Uji fungsi nyata di browser** (tugas QA): login demo → Beranda tampil →
   klik ubox saat animasi masuk masih berjalan (bukti §4 poin 5) → isi reading
   Utility → tren `↑/↓ % vs kemarin` muncul setelah ada data 2 hari → count-up
   terlihat → skeleton terlihat saat login dengan jaringan lambat.
3. **Tren dengan data staging asli** (bukan data uji saya): butuh minimal
   2 hari reading per meter; staging kosong saat ini menampilkan `—` di semua
   kotak (benar sesuai spesifikasi, bukan defect).
4. **Deploy ke VPS** — **TIDAK dilakukan** (sesuai tugas); koordinator yang
   mengeksekusi setelah QA lolos.
5. **Kerapian visual 4 kolom di layar sangat kecil (<360px)** — tidak diuji;
   bila owner memakai layar <360px, kolom menyempit di bawah ±70px dan perlu
   tinjauan ulang.
