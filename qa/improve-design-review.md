# ESS Go — Improve Design Review (dari spec Next.js, bukan dari v4 gelap)

- **Tanggal:** 12 Des 2026, 00:33–01:00 WITA
- **Status:** DESAIN SAJA — belum diimplementasikan. `main.go` TIDAK disentuh, tidak ada deploy.
- **Ruang lingkup:** input harian saja (Utility, POC, Sparepart/Good Issue, Laporan). PM/CM/WO TIDAK dirancang di sini.
- **Keputusan owner yang mengikat:** ambil contoh design spec lalu improve (12 Des 00:09 WITA); desain gelap v4 Luna ditolak — ESS Go pindah ke light theme mengikuti spec.
- **Preview spec (referensi, jangan dimatikan):** http://127.0.0.1:3304 — `~/workspace/ess-spec-preview`
- **Yang dibandingkan:** spec Next.js vs ESS Go v4 (`main.go`, `const htmlPage` mulai baris 157) + screenshot `qa/v4-beranda-390-pristine.png`.

## 1. Sumber yang dibaca (bukti)

| Sumber | Isi yang dipakai |
|---|---|
| `~/workspace/custom-skills/agency-agents/design/design-ui-designer.md` (penuh) | Design-system-first, token, WCAG AA, touch target 44px |
| `~/workspace/custom-skills/agency-agents/design/design-ux-architect.md` (penuh) | Fondasi CSS dulu, hierarki informasi, mobile-first, light/dark/system toggle |
| `~/workspace/custom-skills/hallmark/SKILL.md` | Floor: semua warna/font lewat token, tanpa metrik invent, tanpa label eyebrow/caps, tanpa gradien ungu-biru, tanpa kartu-dalam-kartu |
| `~/workspace/custom-skills/no-slop-ui/SKILL.md` v0.8.0 | Sidebar 240–260px solid, kartu radius 8–12px border 1px shadow max `0 2px 8px`, tanpa glassmorphism/gradien/pill, tanpa hero di dashboard internal, tanpa grid kartu metrik sebagai layout default |
| `~/workspace/custom-skills/impeccable/SKILL.md` v4.13.1 | Mode Operate: scanability + konsistensi di atas ekspresi; brief menang; verifikasi lewat hasil render |
| `~/workspace/custom-skills/bahasa-indonesia/SKILL.md` | Semua copy UI Bahasa Indonesia, format angka Indonesia |
| `ess-spec-preview/app/globals.css` | Token oklch "Soft Industrial Premium" (lihat §2) |
| `ess-spec-preview/components/shell/app-shell.tsx` | Sidebar 240px desktop, topbar, nav horizontal mobile, `max-w-7xl`, `main p-4/6/8` |
| `ess-spec-preview/components/shell/topbar.tsx`, `nav.ts` | Topbar: nama user, plant select, role select, notifikasi, theme toggle |
| `ess-spec-preview/components/dashboard/dashboard-view.tsx` | KPI grid 2 kolom mobile / 4 desktop, utility MTD tiles, SparePartCostMonitor, chart bar, Needs attention queue |
| `ess-spec-preview/components/dashboard/metric-tile.tsx`, `spare-cost-monitor.tsx` | Tile kecil, monitor biaya + progress bar budget |
| `ess-spec-preview/components/utility/utility-view.tsx` | Kartu meter: nama, badge Within limits, nilai besar + satuan, Max … batas, chart garis + ReferenceLine batas |
| `ess-spec-preview/components/shared/page-header.tsx`, `kpi-tile.tsx`, `status-badges.tsx`, `data-table.tsx` | Header halaman, tile KPI, badge status, tabel |
| `ess-spec-preview/components/ui/card.tsx`, `badge.tsx`, `button.tsx` | Card radius 12px, badge tone, button radius 8px |
| `ess-spec-preview/lib/format.ts` | `formatCurrency` USD (DITOLAK — diganti Rp, lihat §6) |
| `ess-spec-preview/qa/spec-*.png` + `ess-go/qa/v4-beranda-390-pristine.png` | Bukti visual perbandingan |

## 2. Token final (hex — hasil konversi oklch spec, dihitung, bukan ditebak)

Konversi oklch → sRGB dihitung dengan script Python (OKLCH → linear sRGB → sRGB). Nilai di bawah ini yang dipakai di CSS Go; perkiraan kasar di brief tugas (`#F7F8FA`, `#0F766E`, `#1F2937`) dekat tapi BUKAN nilai final.

```css
:root{
  --bg:#F6FAFB;        /* spec --background oklch(0.982 0.004 230) */
  --card:#FFFFFF;      /* spec --card oklch(1 0 0) */
  --ink:#172028;       /* spec --foreground oklch(0.24 0.02 245) */
  --muted:#59656E;     /* spec --muted-foreground oklch(0.5 0.02 240) */
  --line:#D9DFE3;      /* spec --border oklch(0.9 0.008 235) */
  --surface:#ECF1F3;   /* spec --muted oklch(0.955 0.006 230) */
  --primary:#007377;   /* spec --primary oklch(0.5 0.095 198) — teal, SATU-SATUNYA warna brand */
  --primary-ink:#FAFCFC;
  --accent-soft:#D7F3F4; /* spec --accent oklch(0.945 0.03 198) */
  --accent-ink:#00363A;
  --success:#258651;   /* spec --success oklch(0.55 0.12 155) */
  --warning:#EDB333;   /* spec --warning oklch(0.8 0.15 82) */
  --warning-ink:#452500;
  --danger:#C9302D;    /* spec --destructive oklch(0.55 0.19 27) */
  --sidebar:#141C23;   /* spec --sidebar oklch(0.22 0.018 245) */
  --sidebar-ink:#E3E9EC;
  --sidebar-muted:#88949D;
  --sidebar-active:#242F39;
  --sidebar-signal:#16BBBC; /* spec --sidebar-primary oklch(0.72 0.12 195) */
  --r:8px;             /* spec --radius 0.5rem */
}
```

### Aturan pemakaian warna (mengikat)

- **Teal `#007377` hanya untuk:** tombol utama, link aktif, aksen sinyal. Bukan untuk teks panjang, bukan untuk latar besar.
- **Emas `#C6A15B` (v4) DIHAPUS.** Tidak ada di spec; emas + oranye v4 adalah sumber kesan "gelap mewah" yang ditolak. Satu-satunya pengecualian: tidak ada — logo ESS tetap teks "ESS" dalam kotak teal/grafit, bukan emas.
- **Oranye `#F97316` (v4, dot Live + badge) DIHAPUS.** Status memakai hijau/amber/merah semantik spec; "Live" diganti teks tanggal + jam update data, tanpa dot berkedip (Hallmark: tanpa decorative status dots; no-slop-ui: tanpa status dot `::before`).
- **Amber hanya untuk peringatan, merah hanya untuk bahaya/lewat batas, hijau hanya untuk OK/selesai.** Jangan pakai ketiganya sebagai dekorasi.
- **Dark mode TIDAK dipakai.** Spec punya token `.dark`, tapi ESS Go v1 light-only: owner menolak v4 gelap; satu tema = satu sumber kebenaran, tanpa toggle tema (penyimpangan sadar dari UX Architect yang mewajibkan toggle — alasannya: scope trial input harian, konsistensi dengan keputusan owner 12 Des).
- **Kontras:** `--muted #59656E` di atas `#F6FAFB` ≈ 5,9:1; `--primary #007377` di atas putih ≈ 5,5:1; keduanya lolos WCAG AA 4,5:1 untuk teks normal (UI Designer).

## 3. Tipografi, spacing, densitas

- **Font:** system sans saja (`system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`) — spec pakai IBM Plex Sans/Mono; di Go single-file tanpa bundler, system stack adalah padanannya (no-slop-ui: system font; jangan tambah CDN font). Mono HANYA untuk angka reading (tabular-nums via `font-variant-numeric: tabular-nums`), bukan untuk label (Hallmark: label tidak mono kecuali mono adalah materialnya).
- **Skala:** judul halaman 20px/600, judul kartu 14px/600 (spec `CardTitle text-sm font-semibold`), label 12–13px muted, nilai besar 24px/700 (spec `text-2xl font-semibold tabular-nums`), body 14px, `line-height` 1,45.
- **Label TIDAK huruf kapital terlacak** (Hallmark floor 9; spec `data-table.tsx` memakai `uppercase` pada header tabel — DITOLAK untuk ESS Go, ganti sentence case 12px medium).
- **Spacing:** skala 4/8/12/16/24/32. Kartu `padding:16px` mobile, `20px` desktop. Gap antar kartu 12px mobile / 24px desktop (spec: `gap-3` mobile, `gap-6` desktop, `main p-4 sm:p-6 lg:p-8`).
- **Radius:** 8px kartu dan tombol (spec `--radius 0.5rem`; card spec `rounded-xl` 12px → DITURUNKAN ke 8px agar selaras no-slop-ui "8–12px max" dan satu radius per level nesting). Badge 6px. Bottom-nav v4 (radius 18px + blur) DITOLAK bentuknya — lihat §5.
- **Shadow:** kartu `0 1px 2px rgba(0,0,0,.05)` + border 1px; hover TIDAK naik/translate (no-slop-ui: tanpa transform hover; Hallmark: tanpa `transition: all` — transisi hanya `background-color`/`border-color` 150ms).
- **Touch target:** tombol/link minimal 44px tinggi di mobile (UI Designer); input 44px (sudah di v4, pertahankan).
- **Densitas 390px:** satu kolom; KPI grid 2 kolom (spec `grid-cols-2 lg:grid-cols-4`); kartu meter 1 kolom (spec `sm:grid-cols-2 xl:grid-cols-4` — di ESS Go yang datanya 5 meter, 1 kolom mobile lebih mudah dipindai daripada 2 kolom sempit); tabel jadi kartu-baris atau scroll-x dengan kolom pertama sticky — JANGAN tabel 5 kolom terjepit seperti spec inventory 390px (kolom "RE…" terpotong di screenshot `spec-inventory-390.png`).
- **Angka Indonesia:** titik ribuan, koma desimal (`Rp9,39 juta`; `21.027,33 m³`) — sudah benar di v4, pertahankan (juga ditegaskan Qwen, §8). Singkatan juta/ribu hanya untuk nilai besar di kartu ringkas; di tabel/laporan tulis penuh (`Rp9.390.000`).

## 4. Shell (diambil dari `app-shell.tsx`, disesuaikan ke Go)

- **Desktop ≥1024px:** sidebar kiri 240px, latar grafit `#141C23`, teks `#E3E9EC`, item aktif latar `#242F39` + teks putih, ikon 16px monokrom (spec: `w-60`, `bg-sidebar`, `min-h-10`, `rounded-lg`). Brand di atas sidebar: "ESS" tebal + "Engineering Smart System" 12px muted — tanpa kotak emas v4.
- **Mobile <1024px:** sidebar HILANG; navigasi jadi bottom-nav 5 tab (Beranda, Utility, POC, Sparepart, Laporan) — ini adaptasi dari nav horizontal spec (`md:hidden`, `overflow-x-auto`) ke pola yang sudah terbukti di v4 dan lebih mudah dijangkau jempol. PERBAIKAN dari v4: latar putih solid + border-top 1px (BUKAN kaca blur gelap radius 18px mengambang — no-slop-ui: tanpa floating glassmorphism), tab aktif = teks + ikon teal `#007377` dengan latar `--accent-soft #D7F3F4` (BUKAN blok emas penuh — blok penuh membuat 1 tab mendominasi seluruh bar), badge angka hanya bila ada data nyata (Sparepart menunggu persetujuan).
- **Topbar:** putih, border-bottom 1px, tinggi ~56px. Isi: "Operator" + "Plant Banjarmasin" (BUKAN nama orang — lihat §6), tanggal hari ini, tombol Keluar. TIDAK ada: plant selector, role switcher, theme toggle, lonceng notifikasi (semua itu milik spec multi-plant/multi-role; ESS Go satu plant, satu peran aktif).
- **Konten:** `max-width:1120px` (`max-w-7xl` spec), padding 16px mobile / 24px tablet / 32px desktop, gap antar seksi 24px. Footer satu baris: "ESS Plant Banjarmasin · Utility, POC, dan Sparepart harian." (sudah benar di v4).
- **Header halaman** (spec `page-header.tsx`): judul 20px + deskripsi 14px muted satu baris, aksi di kanan pada desktop / di bawah judul pada mobile. Tanpa eyebrow label, tanpa hero (no-slop-ui: tanpa hero di dashboard internal).

## 5. Beranda — hierarki DIPERBAIKI (perubahan terbesar dari v4)

Urutan v4 salah prioritas: kartu "Biaya utility hari ini" + grafik besar di ATAS, "Status hari ini" di bawahnya. Operator membuka aplikasi untuk SATU hal: **apa yang belum diinput hari ini**. Maka urutan baru:

1. **Kartu "Status hari ini" — PALING MENONJOL, posisi pertama, tanpa scroll.**
   - Judul + ringkasan "1 dari 3 input selesai" + progress bar keseluruhan (teal, tinggi 6px, `role=progressbar` — pola `spare-cost-monitor.tsx`).
   - Tiga baris: Utility / POC / Sparepart. Tiap baris: ikon status (bukan dot), nama tebal, sub-teks konkret ("4 dari 5 meter, Solar Usage belum diisi"), badge status di kanan, tombol aksi di kanan ("Isi" teal solid / "Lihat" outline).
   - Badge: Selesai = hijau `#258651` latar hijau muda; Belum lengkap = amber; Menunggu = amber (bukan oranye v4). Satu sistem badge dari `badge.tsx` spec: `rounded-md px-2 py-0.5 text-xs font-medium`, 6 tone (neutral/info/progress/attention/success/danger).
   - Kartu ini SATU-SATUNYA kartu dengan penekanan visual ekstra: border teal 1px di kiri? TIDAK — penekanan lewat posisi pertama + tombol aksi teal, bukan dekorasi (Hallmark: tanpa kartu-dalam-kartu — maka baris-baris di dalamnya dipisah garis `border-top` 1px, bukan sub-kartu).
2. **KPI ringkas (grid 2 kolom):** Biaya utility hari ini (Rp, +/− vs kemarin), POC hari ini (pcs, +/− vs kemarin), Biaya per 1.000 pcs, Meter tercatat (4 dari 5). Nilai 20–24px tabular-nums, label 12px muted, delta kecil hijau/merah. Ini ganti kartu hero grafik v4 — grafik TIDAK lagi di atas (no-slop-ui: tanpa grid kartu metrik sebagai layout default — di sini grid KPI dibenarkan karena keempat angka itu jawaban atas "bagaimana hari ini", dan posisinya di BAWAH status, bukan di atas).
3. **Grafik biaya 7 hari** — lihat §7.
4. **Kartu meter utility** — lihat §7 (ringkas: 5 baris meter, bukan 5 kartu besar).
5. **Good Issue menunggu** — daftar 3 teratas + link "Lihat semua". Harga per item + Store 4000, tanpa ikon dekoratif di kotak (v4 memakai ikon target/gunting/filter dalam kotak abu — DITOLAK, ganti teks polos: nama, jumlah, line, alasan).

Yang DIHAPUS dari Beranda v4: chip "Live" oranye, avatar emas "OP", gradien area emas pada grafik, kartu hero biaya besar (nilainya pindah ke KPI grid).

## 6. Identitas & bahasa (koreksi terhadap spec)

| Spec (seed) | ESS Go | Alasan |
|---|---|---|
| `Rizal Hidayat`, Head Engineering, SPV (`seed.ts:1155`) | "Operator" + "Plant Banjarmasin" | ESS Go: login `operator@ess.demo`, peran Operator (`main.go:825`); tidak ada nama orang di data |
| `PN · Plant North, Cikarang` (`seed.ts:1151`) | Plant Banjarmasin | Satu-satunya plant; Cikarang adalah data contoh spec |
| `formatCurrency` USD (`lib/format.ts`) | Rp, format Indonesia | Mata uang operasional; `$1,500.00` di screenshot spec dashboard adalah contoh yang SALAH untuk ESS Go |
| "Good shift, Rizal" (`dashboard-view.tsx`) | "Beranda" + tanggal Indonesia ("Jumat, 12 Des 2026, input harian Engineering") | Sapaan personal + nama adalah inventaris spec; judul halaman netral + tanggal adalah informasi kerja (sudah benar di v4, pertahankan) |
| Role switcher SPV/Shift leader/Admin/Operator (`topbar.tsx`, `ROLE_TITLE`) | Tidak ada | ESS Go satu peran per login; switcher peran adalah fitur demo spec |
| "Utility consumption, month to date" | "Pemakaian hari ini" + "tren 7 hari" | ESS Go input harian; MTD bukan angka kerja operator |

Copy UI seluruhnya Bahasa Indonesia (bahasa-indonesia skill): "Isi", "Lihat", "Selesai", "Belum lengkap", "Menunggu", "Belum diisi", "Lihat semua". Istilah teknis dipertahankan: meter, reading, Good Issue, Store 4000, WBP/LWBP, POC.

## 7. Kartu meter + batas harian (Utility)

### Pola kartu (dari `utility-view.tsx`, diperbaiki)

Spec: nama + badge "Within limits" + nilai besar + satuan + "Max …" + (di ESS Go) progress ke batas. Yang diambil: badge status, nilai besar tabular-nums, baris batas. Yang DITAMBAH (tidak ada di spec): progress bar pemakaian vs batas harian + persentase + sisa.

Struktur satu baris meter (Beranda, ringkas) dan satu kartu meter (layar Utility, lengkap):

```
PDAM Produksi                                    [Normal]
Reading 21.027,33 m³ · tarif Rp20.000/m³
Pemakaian hari ini  142 m³ dari batas 200 m³  ·  71%  ·  sisa 58 m³
[██████████████░░░░░░]  (teal; amber ≥80%; merah >100%)
Biaya hari ini Rp2,84 jt
```

- **Nilai yang ditampilkan adalah PEMAKAIAN hari ini** (`usage = reading − reading sebelumnya`, `main.go:132-155`), BUKAN reading mentah. Reading tetap ditampilkan sebagai baris meta kecil (operator membutuhkannya untuk verifikasi).
- **Badge:** Normal (hijau) / Mendekati batas (amber, ≥80%) / Lewat batas (merah, >100%) / Belum diisi (netral abu + tombol "Isi") / Mencurigakan (merah, bila `status == "SUSPECT"` dari `calc` — pemakaian >3× rata-rata 7 hari; labelnya "Perlu dicek", bukan "SUSPECT").
- **Progress bar:** tinggi 6px, `role=progressbar` + `aria-valuenow` + teks persen di samping (pola `spare-cost-monitor.tsx`). Warna batang mengikuti ambang (§7, tabel ambang). Batang TIDAK memakai emas (v4) — emas bukan warna status.
- **Layar Utility:** kartu per meter (1 kolom mobile) + satu grafik garis tren 7 hari untuk meter terpilih, dengan garis batas putus-putus merah berlabel "Batas" (pola `utility-view.tsx`: `ReferenceLine` maxLimit dashed + label). Klik kartu meter = pilih meter untuk grafik (pola `aria-pressed` + `border-primary` pada kartu terpilih di spec). Alert di atas bila ada meter lewat batas: satu baris merah muda berisi daftar nama meter (pola `role="alert"` spec).

### Batas harian pemakaian (angka awal — WAJIB konfirmasi)

Spec memakai batas INSTAN (kW, bar, m³/jam — `seed.ts:1007-1088`: Main incomer 1.400 kW, Water 400 m³, Gas 240 m³, WBP 6.000 kWh, LWBP 8.000 kWh). Itu TIDAK bisa dipakai langsung: ESS Go mencatat pemakaian HARIAN dari selisih reading. Maka batas di bawah adalah batas HARIAN, diturunkan dari data staging v4 (`qa/v4-beranda-390-pristine.png` + `main.go:86-91`):

| Meter | Pemakaian tipikal staging | Batas harian awal | Alasan |
|---|---|---|---|
| PDAM Produksi | 142 m³/hari | **200 m³/hari** | tipikal × ~1,4 |
| LPG Usage | 86 kg/hari | **130 kg/hari** | tipikal × ~1,5 |
| Solar Usage | belum ada data (belum diisi di staging) | **150 L/hari — TBD, verifikasi ORS** | tanpa data, angka ini tebakan; JANGAN dikunci sebelum 7 hari data ORS |
| Listrik WBP | 1.240 kWh/hari | **2.000 kWh/hari** | tipikal × ~1,6 |
| Listrik LWBP | 2.860 kWh/hari | **4.000 kWh/hari** | tipikal × ~1,4 |

- **Rumus kunci (bukan angka mati):** batas awal = P95 pemakaian 7 hari terakhir × 1,3; tinjau ulang tiap bulan. Angka tabel di atas hanya seed sampai data ORS 7 hari tersedia.
- **Ambang warna progress:** <80% hijau teal, 80–100% amber + badge "Mendekati batas", >100% merah + badge "Lewat batas" + baris meter naik ke urutan pertama daftar.
- **Catatan jujur:** batas spec (Water 400, Gas 240, WBP 6.000, LWBP 8.000) dicatat sebagai pembanding, bukan dipakai — satuannya konteksnya berbeda (batas meter instan vs pemakaian harian). Bila owner punya batas resmi dari ORS/plant, angka resmi itu menggantikan tabel ini.

## 8. Grafik biaya 7 hari (Beranda) — lebih informatif

Kelemahan v4: grafik area garis emas tanpa nilai, label hari saja, titik akhir oranye — pembaca tidak tahu nilai tiap hari. Kelemahan spec: chart PM compliance hanya planned vs completed, tanpa nilai di bar.

Keputusan:

- **Jenis:** grafik BATANG vertikal (bukan garis/area), 7 batang, warna teal `#007377`; batang hari ini lebih gelap/bold + label nilai di atasnya; 6 batang lain tanpa label nilai di grafik (nilai tampil saat bar disentuh/hover — tooltip; di Go single-file SVG, tooltip via `<title>` + teks nilai hari ini saja sudah cukup).
- **Label sumbu X:** hari singkat Indonesia (Sen, Sel, Rab, Kam, Jum, Sab, Min) — 7 label muat di 390px.
- **Nilai:** di atas batang hari ini tertulis nilai singkat (`Rp9,4 jt`); di bawah grafik satu baris caption: "Rata-rata 7 hari Rp10,2 jt · Tertinggi Rab Rp12,9 jt". Garis rata-rata putus-putus muted BOLEH ada, WAJIB berlabel di caption (bukan garis tanpa arti).
- **Tanpa garis target harian** — ESS Go tidak punya target biaya harian; mengarang target = metrik invent (Hallmark floor 8).
- **Aksesibilitas:** `role="img"` + `aria-label` ringkas ("Grafik batang biaya utility 7 hari terakhir, tertinggi Rabu Rp12,9 juta") + tabel data tersedia di layar Laporan (pola spec `dashboard-view.tsx`).
- **Tinggi:** ~120px mobile (v4 ~140px dengan area besar — terlalu dominan; grafik adalah konteks, bukan jawaban utama).

## 9. Per layar (ringkas)

- **Beranda:** §5. Satu-satunya layar dengan KPI grid + grafik + meter + Good Issue.
- **Utility:** header "Utility" + deskripsi "Reading harian per meter. Pratinjau dulu, baru simpan."; form input (meter select → info satuan + tarif; tanggal; reading; tombol "Pratinjau" lalu "Simpan" — alur v4 sudah benar, pertahankan); daftar 5 kartu meter (§7) + grafik tren meter terpilih; riwayat 7 hari terakhir sebagai tabel ringkas (tanggal, meter, pemakaian, biaya, status).
- **POC:** header + form input (tanggal, line, pcs — sesuai data v4 "96.420 pcs tercatat"); ringkasan hari ini (pcs + vs kemarin + biaya per 1.000 pcs); riwayat 7 hari (tabel/batang kecil). Tanpa grafik besar.
- **Sparepart:** header + daftar Good Issue menunggu (nama, jumlah, line, alasan, harga, Store 4000) + status Menunggu/Selesai; form Good Issue (material select → info stok + harga; jumlah; line; alasan) — alur v4 pertahankan; tabel stok material ringkas (kode, nama, stok, satuan) mengikuti `data-table.tsx` tapi header sentence case, angka kanan tabular-nums.
- **Laporan:** header + ringkasan 7 hari (total biaya utility, total POC, total Good Issue — ketiganya Rp); tabel biaya per hari (tanggal, biaya utility, POC, Good Issue, total) + tombol "Unduh CSV" (outline, bukan primary — aksi sekunder). Tanpa MTTR/PM compliance spec (di luar scope input harian).
- **Login:** kartu putih tengah, judul "Engineering Smart System" + "Plant Banjarmasin", field email + password, tombol teal "Masuk". Tanpa blur kaca gelap v4, tanpa emas. (Detail login bukan fokus review ini; satu-satunya keputusan: light + token §2.)

## 10. Yang TIDAK diadopsi dari spec (dengan alasan)

| Pola spec | Keputusan | Alasan |
|---|---|---|
| Dark theme (token `.dark` lengkap) | Tidak dipakai | Owner menolak v4 gelap; light-only |
| Greeting "Good shift, Rizal" | Tidak dipakai | Nama inventaris seed; judul netral + tanggal |
| PM compliance chart, CM by priority, Needs attention queue (dashboard) | Tidak dipakai | PM/CM/WO di luar scope input harian |
| Role switcher + plant selector di topbar | Tidak dipakai | Satu plant, satu peran per login |
| `formatCurrency` USD | Diganti Rp | §6 |
| Header tabel `uppercase` + tracking | Diganti sentence case | Hallmark floor 9 |
| Card `rounded-xl` 12px | Turun ke 8px | Satu radius, no-slop-ui |
| Button `transition-all` + `active:translate-y-px` (spec `button.tsx`) | Dihapus | Hallmark floor 2: tanpa `transition: all`, tanpa animasi transform |
| Nav horizontal scroll mobile (spec) | Diganti bottom-nav 5 tab | §4 — jangkauan jempol, sudah terbukti di v4 |
| Sidebar teal terang / aksen oranye | Tidak ada | Satu warna brand teal; oranye/emas v4 dihapus |
| Skeleton/loading mewah | Loading teks sederhana "Memuat…" | Scope trial; tanpa shimmer |

## 11. Kritik otak kedua (Qwen-4-Max) — 12 Des 2026

Prompt: ringkasan konsep (§5–§8) via `~/workspace/custom-connectors/custom.griphub/bin/second_brain.py --model qwen-4-max --max-tokens 800`. Jawaban lengkap tersimpan di bawah; ringkasan keputusan:

| # | Kritik Qwen | Keputusan |
|---|---|---|
| 1 | Overload visual 390px: 5-tab bottom nav + kartu status + grafik + 5 meter = scroll berlebihan → hapus bottom-nav, ganti tab horizontal 3 tab + "Lainnya" | **DITOLAK, beralasan.** Bottom-nav 5 tab sudah terbukti di v4 dan mencakup tepat 5 layar scope; tab horizontal spec justru memotong label ("Work ord…") di screenshot 390px. Yang DIADOPSI dari kekhawatiran ini: urutan Beranda diperketat (§5) agar status + aksi Isi terlihat tanpa scroll; grafik dikecilkan (§8); kartu meter Beranda jadi baris ringkas, bukan 5 kartu besar. |
| 2 | Progress bar tanpa konteks risiko/aksi → tambah level warna + tombol aksi mikro ("Cek Sensor", "Laporkan kebocoran") | **DITERIMA SEBAGIAN.** Ambang warna 80%/100% + badge + % + sisa diadopsi (§7). Tombol aksi "Cek Sensor"/"Laporkan kebocoran" DITOLAK: fitur itu tidak ada di ESS Go; mengarang alur baru = inventaris. Aksi yang benar: "Isi" (input reading) dan "Lihat" (ke layar Utility). |
| 3 | Grafik 7 hari: label bertumpuk, rata-rata tak relevan bila fluktuatif → batang vertikal, nilai on-tap, bandingkan vs target harian | **DITERIMA SEBAGIAN.** Grafik batang + label hari saja + nilai hari ini diadopsi (§8). "Target harian" DITOLAK: tidak ada datanya (Hallmark: tanpa metrik invent). Garis rata-rata dipertahankan DENGAN label eksplisit di caption sebagai satu-satunya baseline yang tersedia. |
| Bonus | Format angka Indonesia (koma desimal, titik ribuan) | **DITERIMA — sudah sesuai.** v4 sudah memakai format ini; ditegaskan sebagai aturan (§3). |

Kutipan jawaban Qwen (verbatim, diringkas hanya pada pemotongan baris):

> 1. Overload visual & kognitif di layar 390px → Hapus bottom-nav mobile; gunakan tab horizontal swipeable (max 3 tab utama) … 2. Progress bar meter tanpa konteks risiko & aksi → Ganti progress bar dengan status ringkas + indikator warna + ikon peringatan + tombol aksi mikro … 3. Grafik 7-hari tanpa skala dinamis & label ambigius → Gunakan grafik batang vertikal sederhana (tanpa garis rata-rata), label sumbu X hanya hari, nilai ditampilkan on-tap … Tambahkan bandingkan vs target harian (bukan rata-rata 7 hari) … Bonus: pastikan semua angka pakai koma sebagai desimal & titik sebagai ribuan sesuai standar BI.

## 12. Pemetaan pola spec → aturan skill/role → keputusan → bukti

| Pola spec (file:baris) | Aturan skill/role | Keputusan di ESS Go | Bukti |
|---|---|---|---|
| Token oklch light, `--radius 0.5rem` — `app/globals.css:14-48` | UI Designer: design-system-first, token sebelum layar; Hallmark floor 1: semua warna lewat token | Token hex §2 sebagai `:root` di `main.go`; radius 8px | §2 dokumen ini; konversi dihitung via script (bukan tebak) |
| Sidebar 240px grafit `w-60 bg-sidebar` — `app-shell.tsx:19-21` | no-slop-ui: sidebar 240–260px solid + border; UI Designer: konsistensi | Sidebar desktop 240px `#141C23`, item aktif `#242F39` | §4 |
| `max-w-7xl`, `main p-4 sm:p-6 lg:p-8` — `app-shell.tsx:57-59` | UX Architect: container + spacing sistematis; Hallmark floor 14: container capped | Konten max 1120px, padding 16/24/32 | §4 |
| KPI grid `grid-cols-2 lg:grid-cols-4` — `dashboard-view.tsx:24` | UX Architect: hierarki visual; impeccable Operate: scanability | KPI 2 kolom mobile / 4 desktop, TAPI di bawah kartu Status (§5) | §5 |
| `SparePartCostMonitor` progress + `role=progressbar` — `spare-cost-monitor.tsx:33-48` | UI Designer: aksesibilitas bawaan; UX Architect: pola interaksi jelas | Progress bar status hari ini + progress per meter, ambang 80/100% | §5, §7 |
| Kartu meter + badge + "Max …" — `utility-view.tsx:56-77` | UI Designer: hierarki tipografi (nilai 24px tabular-nums) | Kartu meter §7 + progress vs batas harian + sisa | §7 |
| `ReferenceLine` batas putus-putus — `utility-view.tsx:112-114` | impeccable Operate: konteks nyata di grafik | Garis batas merah berlabel di grafik tren Utility; garis rata-rata berlabel di grafik biaya | §7, §8 |
| `PageHeader` judul + deskripsi — `page-header.tsx:9-17` | no-slop-ui: tanpa eyebrow, tanpa hero di dashboard; Hallmark floor 9 | Header tiap layar: judul 20px + deskripsi 14px, tanpa eyebrow | §4 |
| `Badge` 6 tone — `ui/badge.tsx:10-18` | UI Designer: warna semantik + WCAG AA | Satu sistem badge; amber=peringatan, merah=bahaya, hijau=OK | §2, §5 |
| `Card` border 1px + `CardTitle text-sm` — `ui/card.tsx:4-16` | no-slop-ui: kartu radius 8–12px, shadow max `0 2px 8px`, tanpa glow | Kartu putih 8px, border `#D9DFE3`, shadow minimal, judul 14px/600 | §3 |
| `formatCurrency` USD — `lib/format.ts:18-20` | bahasa-indonesia: prosa + format lokal | Diganti Rp + format Indonesia | §6 |
| Seed Rizal/Cikarang — `lib/services/mock/seed.ts:1151-1155` | Hallmark floor 8: tanpa metrik/nama invent | "Operator" + "Plant Banjarmasin" | §6 |
| Dark token `.dark` — `app/globals.css:50-84` | impeccable: brief menang (owner tolak gelap) | Light-only, tanpa toggle tema | §2, §10 |
| Button `transition-all` — `ui/button.tsx:8` | Hallmark floor 2 | Transisi hanya warna/border 150ms | §3, §10 |

## 13. Catatan untuk implementasi (bukan bagian desain, untuk worker frontend)

- Satu-satunya file yang diubah nanti: `const htmlPage` di `ess-go/main.go` (mulai baris 157). Token §2 menggantikan blok token v4 (baris 169–172: `--bg:#070b14 … --gold:#c6a15b …`).
- Jangan tambah dependensi/CDN/font eksternal. Go single-file tetap self-contained.
- Bukti selesai yang diharapkan (oleh QA, bukan oleh dokumen ini): screenshot 390px Beranda/Utility/POC/Sparepart/Laporan + desktop, berdampingan dengan `qa/spec-*-390.png`, dan uji fungsi nyata (login + input reading + pratinjau + simpan).
- Hal yang masih butuh jawaban owner sebelum kunci batas (§7): batas resmi per meter dari ORS/plant (khususnya Solar — tanpa data staging sama sekali) dan apakah batas = P95×1,3 dapat diterima sebagai rumus.
