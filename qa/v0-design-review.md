# ESS Beranda v0 — Design Review (Layout)

- **Tanggal:** Sabtu, 12 Desember 2026
- **Sumber acuan:** `workspace/user/files/208280_0_m9nh.webp` (screenshot v0.app ESS, terang)
- **Koreksi owner:** 12 Des 2026 08:38 WITA (4 KPI dipertahankan sebagai modul nanti; 4 kotak Utility = LWBP, WBP, Air PDAM, Gas LPG; Solar bukan di 4 kotak; Cost Sparepart Monitoring; warna Sari Roti #E30613)
- **Peran:** UI Designer + UX Architect (agency-agents/design) — dokumen ini layout & token saja, bukan implementasi
- **Status:** v0 layout untuk Frontend. JANGAN edit `main.go` atau file lain dari dokumen ini.

## Design Read (web-design-engineer, Step 2b)

```yaml
artifact: dashboard operasi internal (Beranda ESS), mobile-first 390px
audience: Alif + tim Teknik Plant Banjarmasin — buka tiap pagi, cek apa yang harus diinput & apa yang lewat batas
visual-language: utilitarian terang, Sari Roti — putih bersih, merah sebagai sinyal, tanpa dekorasi
mode: overhaul (v0.app hanya referensi layout, bukan sistem yang dipertahankan)
visual-variance: 3/10 — satu bahasa visual, tanpa eksperimen layout
motion-intensity: 2/10 — transisi 150ms opacity/warna saja
information-density: 7/10 — padat tapi satu kolom, satu tugas per kartu
asset-dependence: 2/10 — logo Sari Roti saja; tanpa itu pun layar tetap berfungsi
brand-fidelity: 9/10 — merah Sari Roti adalah identitas; selain itu netral
```

Empat pertanyaan posisi (web-design-engineer Step 3a): peran naratif = **data + aksi** (bukan hero/persuasi); jarak pandang = **ponsel 10 cm, satu tangan, di plant**; suhu visual = **tenang, otoritatif, kerja**; capacity check = **9 seksi satu kolom 390px — muat tanpa scroll horizontal, tiap kartu ≤ 3 baris info**.

## 1. Pemetaan skill → aturan → keputusan → bukti

Setiap baris di bawah adalah gerbang bukti (AGENTS.md): nama skill saja bukan bukti — aturan spesifiknya, keputusan yang dihasilkannya, dan bukti yang bisa dicek.

| # | Skill | Aturan spesifik (dari SKILL.md) | Keputusan desain di Beranda v0 | Bukti cek |
|---|-------|----------------------------------|--------------------------------|-----------|
| 1 | hallmark (Floor 1) | Semua warna & font lewat token di `:root`; tanpa warna literal di luar blok token | Semua warna di §2 hanya token `--ess-*`; implementasi dilarang menulis hex di komponen | §2 file ini |
| 2 | hallmark (Floor 8) | Jangan pernah metrik, testimoni, atau angka inventasi | 4 KPI PM/CM/WO tampil sebagai kartu "Modul nanti" tanpa angka palsu; Utility & Sparepart hanya tampil bila ada data nyata, kalau tidak tampilkan empty state "Belum ada data" | §3.2, §3.3, §3.4 |
| 3 | hallmark (Floor 9) | Jangan eyebrow; label = body face, satu tingkat lebih kecil, sentence case, tanpa tracked capitals | Label seksi ("Utility hari ini", "Biaya sparepart") pakai body 13px medium, sentence case — bukan `UTILITY MONITORING` kapital terlacak seperti v0 | §2.2, §3 |
| 4 | hallmark (Floor 11) | Tanpa gradient ungu-biru, tanpa card-dalam-card, tanpa emoji sebagai ikon, tanpa jendela browser/OS gambar tangan | Tanpa gradient apa pun; kartu rata satu level (sub-item Utility memakai baris, bukan kartu di dalam kartu); ikon garis Lucide-style, tanpa emoji | §2.1, §3.3 |
| 5 | hallmark (Floor 13) | ~80 kata per layar; hero = headline + satu kalimat + aksi | Beranda ini dashboard Operate, bukan landing — sapaan 1 baris + 1 sub-kalimat saja, tanpa hero section | §3.1 |
| 6 | no-slop-ui (Standard) | Kartu radius maks 8–12px, border 1px halus, shadow maks `0 2px 8px rgba(0,0,0,0.08)`; tanpa glow/float | Kartu 12px, border 1px `--ess-border`, shadow `--ess-shadow-sm` saja | §2.3, §2.4 |
| 7 | no-slop-ui (Hard Rules) | Tanpa glassmorphism mengambang; tanpa gradient dekoratif; tanpa sudut 20px+; tanpa tombol pill di mana-mana; tanpa bayangan dramatis 24px+ blur | Latar putih datar; tombol radius 8px, bukan pill; tanpa blur/frosted panel | §2.1, §2.3 |
| 8 | no-slop-ui (Hard Rules) | Tanpa grid kartu metrik sebagai layout default dashboard; tanpa chart palsu pengisi ruang | 4 KPI dipertahankan **hanya karena owner memerintahkan layout-nya**, isinya jujur "modul nanti" — bukan angka; grafik biaya utility hanya dirender dari data nyata, tanpa itu tampilkan empty state | §3.2, §3.6 |
| 9 | no-slop-ui (Hard Rules) | Tanpa nav badge kecuali membawa data nyata; tanpa status dot via `::before` | Badge bottom nav hanya bila ada jumlah nyata (mis. antrean Good Issue > 0); status memakai teks + ikon, bukan dot dekoratif | §3.9 |
| 10 | no-slop-ui (Colour Priority 1) | Pakai warna proyek yang ada dulu; jangan invent kombinasi acak | Merah Sari Roti #E30613 sebagai primary (perintah owner); sisanya netral turunannya, tanpa hue baru | §2.1 |
| 11 | impeccable (Modes) | Mode **Operate**: scanability, konsistensi, ekspektasi native di atas ekspresi; brand hidup di detail presisi | Satu kolom, hierarki sapaan → KPI → Utility → biaya → status → grafik → antrean → aksi; merah hanya di aksi primer & sinyal | §3 |
| 12 | impeccable (Brief wins) | Brief yang dipin menang atas selera, bahkan saat konflik dengan peringatan pola | Owner memerintahkan merah Sari Roti + terang — dipakai walau merah juga warna error; konflik diselesaikan di §2.1 (error memakai merah gelap + teks, bukan merah brand) | §2.1 |
| 13 | impeccable (craft-floor) | Verifikasi dengan melihat hasil render pada ukuran sebenarnya (390px) sebelum serah | Gate serah: screenshot 390px dilihat reviewer + uji fungsi nyata (input Utility tersimpan) — klaim tanpa itu ditolak | §4 |
| 14 | web-design-engineer (Step 0) | Verifikasi fakta brand/produk dari sumber otoritatif sebelum mendesain; jangan asumsikan | #E30613 dicek lewat grep di `goals/engineering-smart-system-build/` — TIDAK ditemukan nilai resmi di file mana pun; dipakai karena perintah eksplisit owner 12 Des 08:38, dicatat sebagai asumsi terverifikasi-perintah, bukan fakta brand | §2.1 catatan |
| 15 | web-design-engineer (Asset Protocol) | Logo non-negotiable; jangan ganti logo dengan kotak berwarna; jangan gambar ulang SVG | Header memakai logo Sari Roti asli dari aset owner; bila aset belum tersedia, tampilkan wordmark teks "ESS" + placeholder `[logo Sari Roti]` — bukan kotak merah bertuliskan SR | §3.1 |
| 16 | web-design-engineer (Placeholder Philosophy) | Placeholder > data palsu; data hilang = minta datanya, jangan fabrikasi | Semua kartu modul-nanti & empty state menulis apa yang belum ada dan apa yang dibutuhkan, tanpa angka contoh | §3.2, §3.4–§3.7 |
| 17 | web-design-engineer (5-dim critique) | Hierarki visual: rasio judul/body ≥ 2,5×; jumlah warna ≤ 4; famili font ≤ 2 | Sapaan 24px / body 14px (rasio 1,7× — lihat catatan deviasi §4); warna: merah + netral + 2 semantik; font: 1 famili | §2.1, §2.2, §4 |
| 18 | UI Designer (role) | Design system dulu; WCAG AA minimum; touch target ≥ 44px | Token lengkap sebelum komponen; kontras teks/body 4,5:1; semua tombol & baris ketuk ≥ 44px | §2, §3.8 |
| 19 | UX Architect (role) | Foundation dulu: variabel CSS, skala spacing, breakpoint mobile-first; IA & hierarki konten | Token §2 adalah fondasi; breakpoint 390px basis, ≥768px dua kolom Utility, ≥1024px konten maks 1024px | §2.5 |
| 20 | bahasa-indonesia (owner preference) | Copy UI Bahasa Indonesia; istilah teknis boleh Inggris | Semua label/kalimat Bahasa Indonesia; "Good Issue", "LWBP/WBP", "LPG", "PDAM" dipertahankan sebagai istilah kerja yang sudah dipakai tim | §3 |

## 2. Token desain

Satu sumber kebenaran. Implementasi wajib memakai token ini; hex literal di luar blok token = gagal review.

### 2.1 Warna

| Token | Nilai | Pakai untuk |
|---|---|---|
| `--ess-red` | `#E30613` | Aksi primer, sinyal aktif, angka sorot. **Sumber: perintah owner 12 Des 2026 08:38 WITA ("merah khas Sari Roti sebagai primary"). Tidak ditemukan nilai resmi lain di file — grep `goals/engineering-smart-system-build/` tidak menemukan hex merah Sari Roti; build ESS lama memakai teal `#2f6f6a` (mis. `ess/apps/web/app/utility/reports/page.tsx:119`) dan itu DIGANTI, bukan dipertahankan.** |
| `--ess-red-dark` | `#B3050F` | Hover/pressed aksi primer; teks merah di atas putih bila butuh kontras lebih |
| `--ess-red-soft` | `#FDECEC` | Latar lembut badge/penanda merah (mis. "Lewat batas") — merah hanya sebagai aksen, bukan blok besar |
| `--ess-bg` | `#FFFFFF` | Latar halaman — putih bersih |
| `--ess-surface` | `#FFFFFF` | Kartu, di atas `--ess-bg` dibedakan oleh border + shadow, bukan warna |
| `--ess-surface-muted` | `#F7F7F5` | Latar sekunder: baris zebra halus, area grafik, empty state |
| `--ess-text` | `#171717` | Teks utama |
| `--ess-text-muted` | `#5C5C5C` | Teks sekunder, label, metadata (kontras ≥ 4,5:1 di atas putih) |
| `--ess-border` | `#E8E6E1` | Border kartu, divider |
| `--ess-success` | `#15803D` | "Sesuai target", "Terkirim" — hijau daun, bukan teal |
| `--ess-warning` | `#B45309` | "Mendekati batas", "Perlu perhatian" — amber gelap |
| `--ess-error` | `#B3050F` | Status error/gagal. **Sengaja = `--ess-red-dark`, bukan `--ess-red`**, supaya error tidak tertukar dengan aksi primer; selalu disertai ikon + teks, tidak pernah warna saja (impeccable #12) |
| `--ess-focus` | `#E30613` | Focus ring (2px + offset 2px) |

Aturan pakai merah: merah hanya untuk (a) satu aksi primer per layar, (b) sinyal status, (c) angka yang memang perlu disorot. **Bukan** latar header, bukan latar kartu, bukan gradient. Latar tetap putih bersih. Teal (`#2f6f6a` dan turunannya dari build lama), navy, emas, dan mode gelap **dilarang** di Beranda v0 ini.

### 2.2 Tipografi

Satu famili saja (web-design-engineer: ≤ 2 famili; dipilih 1).

| Token | Nilai |
|---|---|
| `--ess-font` | `Inter, system-ui, -apple-system, "Segoe UI", sans-serif` — Inter dipilih sebagai muka UI operasional karena angka tabular yang rapi untuk meter/biaya; bukan sebagai display face. Fallback system-ui bila Inter belum termuat |
| `--ess-font-number` | `Inter, system-ui, sans-serif` + `font-variant-numeric: tabular-nums` — semua angka meter, biaya, dan tanggal rata kolom |
| Sapaan (H1) | 24px / 600 / line-height 1,25 — satu baris nama pengguna |
| Judul seksi | 16px / 600 / 1,4 — sentence case, tanpa huruf kapital terlacak |
| Label kartu | 13px / 500 / 1,4 — sentence case (hallmark Floor 9) |
| Angka besar (KPI, meter) | 22px / 700 / 1,2, tabular-nums |
| Body | 14px / 400 / 1,5 |
| Metadata (sub-teks) | 12px / 400 / 1,4, `--ess-text-muted` |
| Tombol | 14px / 600 |

### 2.3 Radius, border, shadow

| Token | Nilai |
|---|---|
| `--ess-radius-card` | `12px` (maks no-slop-ui) |
| `--ess-radius-button` | `8px` — bukan pill |
| `--ess-radius-chip` | `6px` — badge status kotak kecil, bukan pill |
| `--ess-border-width` | `1px solid var(--ess-border)` |
| `--ess-shadow-sm` | `0 2px 8px rgba(0,0,0,0.08)` — satu-satunya shadow; tanpa shadow besar/glow |
| `--ess-shadow-none` | `none` — untuk baris di dalam kartu |

### 2.4 Spacing (basis 4px)

`4 / 8 / 12 / 16 / 24 / 32`. Padding halaman 16px; gap antar-seksi 16px; padding dalam kartu 16px; gap antar-baris dalam kartu 12px; gap ikon-teks 8px. Container maks 1024px, tengah, gutter membesar di layar lebar (hallmark Floor 14).

### 2.5 Motion & responsif

- Transisi `150ms ease`, hanya `opacity` dan `color`/`background-color`; tanpa `transition: all`, tanpa animasi `width/height/top/left` (hallmark Floor 2).
- Press state instan: aksi primer menggelap ke `--ess-red-dark` saat ditekan; tanpa transform/naik-turun (no-slop-ui).
- `prefers-reduced-motion: reduce` → semua transisi mati; konten tetap terlihat tanpa JS (hallmark Floor 7).
- Breakpoint: 390px basis satu kolom → ≥768px Utility 4 kotak jadi 2×2, KPI tetap 2×2 → ≥1024px container 1024px; KPI 4 kolom hanya bila lebar cukup dan tetap satu baris per kartu.
- Touch target ≥ 44px (UI Designer role). `:focus-visible` instan di semua elemen interaktif (hallmark Floor 6).

## 3. Struktur layar Beranda — urutan & isi tiap seksi

Satu kolom, atas ke bawah. Bahasa: Indonesia. Semua angka di bawah adalah **contoh posisi/format, bukan data** — implementasi menampilkan data nyata atau empty state, tidak pernah angka contoh ini.

### 3.1 Header + sapaan

- Baris atas: logo Sari Roti asli (kiri, aset owner; bila belum ada → wordmark teks "ESS" + placeholder `[logo Sari Roti]`, bukan kotak merah), ikon cari + avatar inisial pengguna (kanan). Tanpa badge kecuali ada data nyata.
- Tanggal nyata perangkat: "Sabtu, 12 Desember 2026" — format `Hari, D Bulan YYYY`, bukan "Monday, 24 June 2024".
- Sapaan: "Selamat pagi, Alif" (nama dari akun login; sapaan mengikuti jam: pagi/siang/sore/malam).
- Sub-kalimat satu baris: "Ini ringkasan plant hari ini." — tanpa kalimat dekoratif.
- **Yang dipertahankan dari v0:** posisi header + sapaan di atas, latar terang. **Yang dibuang:** nama "Alex", tanggal 2024, copy Inggris.

### 3.2 Baris KPI — 4 kartu (layout dipertahankan, isi modul nanti)

Grid 2×2 di 390px (4 kolom di ≥1024px). Layout, ukuran kartu, dan posisi angka mengikuti v0 — **isinya jujur sebagai modul nanti**:

| Kartu | Isi v0 | Isi v0 ESS ini |
|---|---|---|
| Tugas saya | angka 5 | "Modul nanti" — label: **Tugas saya (PM/CM)**; isi: teks "Akan tampil saat modul Tugas aktif" + tautan "Lihat rencana modul" (tanpa angka) |
| Perlu perhatian | angka 3 | "Modul nanti" — label: **Perlu perhatian**; isi: teks "Akan tampil saat modul Peringatan aktif" (tanpa angka) |
| Mendatang | angka 12 | "Modul nanti" — label: **Jadwal mendatang**; isi: teks "Akan tampil saat modul Jadwal aktif" (tanpa angka) |
| Selesai hari ini | angka 8 | "Modul nanti" — label: **Selesai hari ini**; isi: teks "Akan tampil saat modul WO aktif" (tanpa angka) |

Keputusan (hallmark Floor 8 + owner 08:38): kartu tampil agar layout & ritme layar final, tapi **tanpa satu pun angka palsu**. Begitu modul PM/CM/WO hidup, kartu yang sama diisi angka nyata tanpa mengubah layout. Kartu modul-nanti memakai latar `--ess-surface-muted`, teks `--ess-text-muted`, tanpa warna merah — supaya mata langsung tahu ini belum hidup.

### 3.3 Utility monitoring — 4 kotak

Judul seksi: "Utility hari ini". Tautan "Lihat detail" → modul Utility.

| Kotak | Meter | Satuan & isi | Catatan |
|---|---|---|---|
| LWBP | Listrik Luar Waktu Beban Puncak | kWh hari ini + vs target harian | |
| WBP | Listrik Waktu Beban Puncak | kWh hari ini + vs target harian | LWBP/WBP adalah dua tarif listrik PLN, bukan dua meter generik |
| Air (PDAM) | Air PDAM | m³ hari ini + vs target harian | Label jelas "Air (PDAM)" |
| Gas (LPG) | Gas LPG | kg hari ini + vs target harian | **LPG, bukan "Gas" generik seperti v0** — satuan kg, bukan m³ |

- Tiap kotak: ikon garis (petir, petir, tetes air, tabung), label 13px, angka 22px tabular, sub-teks "dari target X" + indikator "Sesuai target" (hijau) / "Lewat batas" (merah lembut + teks, bukan warna saja).
- Di bawah 4 kotak: bilah target harian — satu bilah tipis (bukan kartu-dalam-kartu, hallmark Floor 11): "Target harian: 68% dari X kWh" dengan isi bilah merah `--ess-red`, sisa abu-abu.
- **Solar TIDAK di sini** — Solar ada di modul Utility, bukan di 4 kotak Beranda (perintah owner). Kotak keempat adalah Gas (LPG), bukan Solar seperti v0.
- Bila belum ada input hari ini: keempat kotak menampilkan "—" + teks "Belum ada input hari ini" dan tombol "Input sekarang" (menuju §3.8). Bukan nol palsu.

### 3.4 Cost Sparepart Monitoring — biaya bulan ini vs budget

Judul seksi: "Biaya sparepart bulan ini". Kartu tunggal, bukan grid:

- Baris 1: angka besar "Rp X" (realisasi bulan berjalan) + label "dari budget Rp Y".
- Bilah pemakaian budget: isi merah bila ≥ 80%, netral bila di bawah; label persen di ujung kanan.
- Baris 2 (teks, bukan angka hiasan): "Sisa budget Rp Z" + "N PR bulan ini" — keduanya dari data nyata.
- Tautan "Lihat rincian" → modul Sparepart.
- Bila budget belum di-set: empty state "Budget bulan ini belum diatur" + tombol "Atur budget" — bukan bilah 0% palsu.

### 3.5 Status input hari ini

Judul seksi: "Status input hari ini". Daftar per modul input (Utility, Sparepart, Good Issue) — satu baris per modul:

- Nama modul + status: "Sudah diinput 08:12" (hijau) / "Belum diinput" (amber) / "Lewat batas" (merah + teks).
- Baris yang belum diinput bisa diketuk → langsung ke form input modul itu (quick action kontekstual).
- Ini menggantikan "My active tasks" v0 sebagai pusat orientasi harian: yang penting bukan daftar tugas generik, tapi **apa yang sudah/belum dicatat hari ini**.

### 3.6 Grafik biaya utility

Judul seksi: "Biaya utility". Grafik batang 7 hari terakhir (biaya per hari, rupiah), satu warna merah `--ess-red` untuk batang, sumbu abu-abu; tanpa gridline berlebihan, tanpa 3D, tanpa gradasi (data-ink ratio, web-design-engineer).

- Toggle periode: "7 hari / 30 hari" — dua tombol kotak 8px, aktif = merah isi putih.
- Bila data < 2 hari: grafik tidak dirender; tampilkan empty state "Data biaya utility mulai terkumpul setelah 2 hari input" — tanpa chart palsu (no-slop-ui #8).
- Total periode tampil di atas grafik: "Total 7 hari: Rp X" (data nyata).

### 3.7 Antrean Good Issue

Judul seksi: "Antrean Good Issue". Daftar antrean yang menunggu proses (maks 3 baris di Beranda + "Lihat semua (N)"):

- Tiap baris: nama item + jumlah + peminta + waktu antre ("2 jam lalu"); status chip kotak 6px: "Menunggu" (amber) / "Diproses" (netral).
- Baris diketuk → detail Good Issue.
- Bila antrean kosong: empty state satu baris "Tidak ada antrean Good Issue" — bukan daftar palsu.
- Badge jumlah di bottom nav "Tugas" hanya tampil bila N > 0 dan N nyata (no-slop-ui #9).

### 3.8 Quick actions — input

Judul seksi: "Aksi cepat". Grid 2 kolom, 4 tombol kotak (radius 8px, border 1px, ikon garis + label, tinggi ≥ 44px):

1. **Input Utility** (primer — isi merah, teks putih) — form meter hari ini
2. **Input Sparepart** — form pemakaian/pembelian sparepart
3. **Good Issue** — form pengeluaran barang gudang
4. **Lapor masalah** — form laporan cepat (foto + catatan)

Aksi primer hanya satu (Input Utility) — yang lain sekunder putih. Ini menggantikan 4 quick action v0 ("Scan asset / Report issue / New work order / Request parts") yang merujuk ke modul yang belum ada; WO tetap "modul nanti" dan tidak dibuatkan tombol palsu.

### 3.9 Bottom nav — 5 item (dipertahankan dari v0)

| Posisi | Label | Ikon | Catatan |
|---|---|---|---|
| 1 | Beranda | rumah | aktif — teks + ikon merah |
| 2 | Tugas | daftar | badge angka hanya bila data nyata |
| 3 | (tengah, tombol +) | plus | tombol aksi cepat — membuka sheet 4 aksi §3.8; satu-satunya elemen merah penuh di nav |
| 4 | Peringatan | lonceng | badge angka hanya bila data nyata |
| 5 | Lainnya | menu | menu modul lain |

Label Indonesia, tanpa "My Tasks / Alerts / More". Nav menempel bawah, latar putih, border atas 1px, tinggi 56px + safe-area. Tanpa bayangan mengambang (no-slop-ui: tanpa floating shell).

## 4. Yang TIDAK boleh ditiru dari v0 (catatan jujur)

| Yang ada di v0 | Kenapa tidak ditiru |
|---|---|
| Bahasa Inggris semua ("Good morning, Alex", "My active tasks", "Critical alerts", "Utility monitoring", "Upcoming maintenance", "Quick actions", "Home / My Tasks / Alerts / More") | Produk internal Sari Roti Plant Banjarmasin; copy wajib Bahasa Indonesia (preferensi owner + skill bahasa-indonesia). Istilah kerja (Good Issue, LWBP/WBP, LPG, PDAM) boleh Inggris karena sudah dipakai tim |
| Nama "Alex" | Bukan pengguna. Sapaan memakai nama akun login ("Alif") |
| Tanggal "Monday, 24 June 2024" | Tanggal contoh usang; tanggal memakai tanggal perangkat yang nyata |
| "My active tasks" berisi tugas contoh ("Inspect cooling tower fan", "Pump bearing lubrication", "Replace conveyor belt guard") + status contoh (In progress / Overdue) | Data palsu. Tugas/PM/CM/WO adalah modul nanti → kartu KPI §3.2 tampil jujur tanpa angka sampai modul hidup |
| "Critical alerts" berisi alert contoh ("High vibration detected", "Temperature threshold") | Data palsu; tidak ada sensor/alert yang terhubung. Peringatan hidup hanya dari modul Peringatan; sampai saat itu tidak ada seksi alert contoh |
| "Upcoming maintenance" berisi jadwal contoh (25 Jun Gearbox oil analysis, 26 Jun Fire pump functional test) | Data palsu; jadwal adalah modul nanti, tercakup kartu KPI §3.2 |
| Utility 4 kotak = Listrik, Air, Gas, **Solar** | Solar dipindah ke modul Utility (perintah owner). Kotak keempat = **Gas (LPG)**, satuan kg. "Gas" generik tanpa keterangan sumber juga dilarang |
| "Daily energy target 68% of 3,500 kWh" | Angka contoh; target memakai target harian nyata yang di-set, atau tidak tampil |
| Eyebrow kapital terlacak ("YOUR WORKLOAD", "NEEDS ATTENTION", "LIVE CONSUMPTION", "NEXT 7 DAYS", "QUICK ACTIONS") | Melanggar hallmark Floor 9; label seksi 13px sentence case |
| Kartu-dalam-kartu (4 kotak meter di dalam kartu "Utility monitoring") | Melanggar hallmark Floor 11; kotak meter adalah kartu sejajar, bukan anak kartu |
| Quick action "New work order" & "Request parts" | Merujuk modul WO/purchasing yang belum ada; diganti aksi input yang memang bisa dilakukan hari ini (§3.8) |
| Palet v0: teal/hijau-biru sebagai aksen | Bukan warna Sari Roti. Diganti merah #E30613 + putih + teks gelap (§2.1). Build ESS lama yang masih teal (`#2f6f6a`) wajib diganti, bukan dipertahankan |

## 5. Deviasi yang dicatat (bukan disembunyikan)

1. **Rasio judul/body 1,7×, bukan ≥ 2,5×** (web-design-engineer critique). Sengaja: dashboard Operate dibaca 10 cm di plant — sapaan 24px sudah cukup menonjol di atas body 14px; rasio 2,5× (35px) akan memakan ruang 9 seksi. Diterima sebagai deviasi sadar.
2. **4 KPI dipertahankan walau no-slop-ui melarang grid kartu metrik sebagai default.** Perintah eksplisit owner 12 Des 08:38 mengalahkan aturan skill; komprominya adalah isi jujur "modul nanti" tanpa angka palsu (hallmark Floor 8 tetap dijaga).
3. **#E30613 belum terverifikasi dari sumber brand resmi.** Grep file tidak menemukan nilai resmi; dipakai atas perintah owner. Bila tim menemukan brand guideline Sari Roti resmi dengan nilai lain, token `--ess-red` diganti dan §2.1 diperbarui dengan sumbernya.
4. **Logo Sari Roti belum tersedia di workspace saat review ini ditulis.** Header memakai placeholder teks sampai aset logo asli diserahkan (web-design-engineer Asset Protocol — logo tidak boleh digambar ulang).

## 6. Gate serah ke Frontend

Beranda v0 dianggap selesai bila **semuanya** terpenuhi (impeccable #13 + standar owner):

- [ ] Screenshot 390px dilihat reviewer: 9 seksi urut §3.1–§3.9, tanpa scroll horizontal, tanpa teks terpotong
- [ ] Uji fungsi nyata: Input Utility tersimpan dan angka §3.3 berubah; Status input §3.5 berubah menjadi "Sudah diinput"
- [ ] Tidak ada angka contoh di layar (grep angka di mock/seed yang tampil di Beranda = 0)
- [ ] Token §2 dipakai di semua komponen; tidak ada hex literal di luar blok token
- [ ] Kontras teks ≥ 4,5:1; semua target ketuk ≥ 44px; `:focus-visible` terlihat
- [ ] Mode gelap tidak dibangun; teal/navy/emas tidak muncul di layar mana pun
