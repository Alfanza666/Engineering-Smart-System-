# Review Desain v0c — DELTA dari v0b: grid 4 kolom sejajar 390px + indikator tren merah + motion v0

- **Tanggal:** 12 Des 2026
- **Penulis peran:** UI Designer + UX Architect (agency-agents)
- **Referensi wajib (dilihat langsung sebelum menulis):** `workspace/user/files/208280_0_m9nh.webp` (screenshot v0.app), `qa/v0b-design-review.md`, `qa/v0b-htmlPage.html` (921 baris, implementasi v0b)
- **Ruang lingkup:** Beranda saja, DELTA dari v0b. File ini review desain — TIDAK ada kode yang ditulis, `main.go` TIDAK disentuh.
- **Mode Impeccable:** Operate (dashboard kerja; scanability di atas ekspresi)
- **Pengguna:** Operator / teknisi Plant Banjarmasin, cek cepat di HP saat di lapangan
- **Bahasa UI:** Bahasa Indonesia. Peran di header: `Operator · Plant Banjarmasin`
- **Target render:** mobile 390px (utama), desktop max-width 480px konten beranda tetap di tengah
- **Dasar keputusan:** KOREKSI OWNER 12 Des 08:58 WITA (inti v0c) + TAMBAHAN OWNER 12 Des 09:00 WITA (motion/rasa v0) + kritik Qwen-4-Max atas rencana v0c (775 token, via `second_brain.py`) — perintah owner MENANG atas Qwen; penolakan Qwen dicatat terbuka di §7 beserta mitigasinya, bukan disembunyikan.

> **Yang TIDAK berubah dari v0b:** semua token warna/tipografi/spacing di §2 v0b, urutan section, isi KPI PM/CM/WO ("—" + "Segera hadir"), Utility LWBP/WBP/Air PDAM/Gas LPG, Solar hanya di modul Utility, Cost Sparepart di bawah Utility, merah Sari Roti `#E30613` hanya aksen, Bahasa Indonesia. Review ini hanya mengubah apa yang tercantum di bawah; selebihnya v0b tetap berlaku apa adanya.

---

## 1. Analisis: apa di v0b yang masih longgar / bukan-v0

Observasi langsung: v0 (screenshot) vs v0b (`v0b-htmlPage.html`).

| # | Temuan v0b | Bukti (file:baris) | Kenapa ini bukan-v0 |
|---|---|---|---|
| 1 | **KPI 2×2 longgar di mobile.** `.tiles` = `1fr 1fr`, gap 10px; `.uboxes` sama. Di 390px dua baris tile besar, bukan 1 baris 4 kolom seperti v0. | `v0b-htmlPage.html:91` (`.tiles`), `:99` (`.uboxes`) | v0: 4 tile KPI 1 baris + 4 tile utility 1 baris dalam satu layar. v0b membuang ±90px tinggi layar untuk baris kedua — kebalikan dari kepadatan v0. **Ini temuan utama v0c (koreksi owner poin 1).** |
| 2 | **Tile KPI terlalu besar.** `.tile .value` 20px, `.tile-ic` 28×28px, tinggi tile ±76px + padding kartu 14px. Di v0 tile ~76px total sudah termasuk semuanya; di v0b kartu + tile 2 baris jauh lebih tinggi. | `v0b-htmlPage.html:91-96`, `:222` (4 kolom baru aktif ≥1024px — justru di desktop, bukan di mobile tempat owner melihat) | v0b memberi 4 kolom hanya di desktop ≥1024px; owner memakai HP 390px. Prioritas breakpoint terbalik. |
| 3 | **Utility tanpa indikator tren.** `.ubox` hanya menampilkan nilai, sublabel batas, progress bar, meta biaya. Tidak ada perbandingan vs hari kemarin — padahal v0 menampilkan delta kecil di bawah tiap nilai (`↓ 2.3% vs last week` di screenshot v0, baris delta di bawah nilai utility). | `v0b-htmlPage.html:99-108` (`.ubox*`), render `renderBeranda` — tidak ada pemakaian `yday()` untuk perbandingan (fungsi `yday()` ada tapi hanya dipakai untuk data lain) | v0 punya delta; v0b menghilangkannya. **Koreksi owner poin 2.** |
| 4 | **Quick actions masih 2 kolom longgar di mobile.** `.quick` = `1fr 1fr`, tombol 48px, ikon 18px, label 13px. v0: 4 tombol 2 kolom juga, tapi lebih kecil/ramping (tombol ~44px, ikon 16px, label 12px — v0b §3.9). Implementasi v0b membesarkan tombol + ikon + label dari spesifikasinya sendiri. | `v0b-htmlPage.html:186-189` vs `v0b-design-review.md §3.9` | Bukan-v0: tombol lebih gemuk, ikon lebih besar, label lebih besar dari yang v0b sendiri tetapkan. |
| 5 | **Header/sapaan masih boros.** `main` padding 14px, `.head` margin bawah 14px, `.dateline` + `h1` 20px + `todayLabel` 13px + `dateChip` (desktop). v0: sapaan 2 baris saja, tanpa dateline kapital terpisah di atasnya. | `v0b-htmlPage.html:56,62-66` | Satu baris dateline ekstra = ±18px tinggi sebelum konten. Bukan v0. (Dipertahankan hanya bila owner butuh tanggal di atas sapaan; bila tidak, hapus — lihat §2.5.) |
| 6 | **Desktop melebar.** `main{max-width:1120px}` + grid 12 kolom ≥1024px; kartu KPI/utility jadi 4 kolom baru di desktop. v0b-review §3 menetapkan konten max 480px di tengah — implementasi melanggar spesifikasinya sendiri. | `v0b-htmlPage.html:56,201-231` | v0 adalah kolom sempit (~480px) di tengah layar; v0b di desktop jadi dashboard lebar. Bukan v0. |
| 7 | **Tidak ada motion sama sekali.** Satu-satunya transisi: `150ms` pada `background/border-color` tombol + `opacity` press. Tidak ada transisi antar-layar (ganti `.screen.active` instan), tidak ada stagger saat Beranda dimuat, tidak ada count-up, tidak ada skeleton saat ganti layar. | `v0b-htmlPage.html` — cari `transition`: hanya di `.btn`, `.mcard`, `.nav button`; tidak ada animasi masuk / fade antar-screen | v0 terasa SMOOTH (tambahan owner 09:00 WITA): transisi antar layar, press state, stagger, count-up. v0b terasa "ganti instan kasar". **Bagian motion §6.** |
| 8 | **Label section sudah benar, dipertahankan.** `.kicker` 11px/700 kapital, letter-spacing .06em. v0 memakai kapital — ini SESUAI v0 (lihat §7 poin 3: klaim Qwen soal ini salah secara faktual). | `v0b-htmlPage.html:88` | Bukan temuan — dicatat supaya Frontend tidak "memperbaiki" yang sudah benar mengikuti kritik Qwen. |

**Ringkasan delta v0c:** (a) grid 4 kolom 1 baris di 390px untuk KPI + Utility, (b) indikator tren merah ↑/↓ vs kemarin di tiap kotak meter, (c) rapatkan quick actions + hapus pemborosan vertikal, (d) kunci lebar konten 480px, (e) motion v0 (§6). Selain itu, ikuti v0 apa adanya — kalau ragu, tiru v0, jangan invent sendiri (koreksi owner poin 3).

---

## 2. Spesifikasi persis: grid 4 kolom 390px

### 2.1 Matematika lebar (390px — dihitung, bukan dikira-kira)

| Lapisan | Lebar |
|---|---|
| Viewport | 390px |
| `main` padding kiri/kanan 14px (dipertahankan dari v0b) | −28px → **362px** |
| Kartu pembungkus padding kiri/kanan — **v0c: 10px** (turun dari 14px, lihat §2.2) | −20px → **342px** lebar grid |
| Gap antar-kolom — **v0c: 6px** (3 celah = 18px) | −18px → 324px / 4 = **kolom 81px** |
| Padding dalam tile — **v0c: 8px kiri/kanan** (lihat §2.2) | lebar konten teks per tile: **81 − 16 = 65px** |

**Aturan keras:** kolom 81px adalah hasil hitung pada padding kartu 10px + gap 6px. Bila Frontend menaikkan padding kartu ke 12px atau gap ke 8px, kolom menyusut ke ~78px — masih boleh, tapi **tidak boleh** padding kartu >12px atau gap >8px di 390px. Di bawah 75px/kolom, label 2 kata tidak muat tanpa pecah 3 baris — itu batas bawah yang tidak boleh dilewati (mitigasi keterbacaan §7 poin 1).

Breakpoint: **4 kolom berlaku di SEMUA lebar ≥360px** (bukan hanya ≥1024px seperti v0b). Di <360px (layar sangat kecil), fallback 2×2 — satu-satunya pengecualian, karena di bawah itu kolom <70px dan teks tidak terbaca. Desktop: konten tetap max 480px di tengah (perbaikan temuan #6); grid tetap 4 kolom, tile tidak melebar.

### 2.2 Ukuran per elemen (390px)

**Kartu pembungkus KPI & Utility (v0c — berubah dari v0b):**

| Elemen | v0b | **v0c** |
|---|---|---|
| Padding kartu | 14px | **10px** (kiri/kanan), 12px atas/bawah |
| Gap antar-tile | 10px | **6px** |
| Radius kartu | 12px | 12px (tetap) |
| Shadow | `0 1px 3px rgba(16,24,40,.06)` | tetap |

**Tile KPI (4 tile: PM Terjadwal / CM Terbuka / WO Aktif / WO Selesai):**

| Elemen | Ukuran v0c |
|---|---|
| Tile: padding | **6px 8px** (atas/bawah 6px, kiri/kanan 8px) |
| Tile: tinggi total | **±68px, dikunci** (tidak boleh membesar walau label pecah 2 baris — label dipendekkan, lihat §2.3) |
| Tile: latar/border/shadow | polos di dalam kartu — tanpa border, tanpa shadow sendiri (larangan card-in-card, tetap) |
| Ikon | **14px**, abu `#6B7280`, di atas; wadah ikon 24×24px, radius 6px, latar `--bg-subtle` (turun dari 28×28px v0b) |
| Label | **10px/600**, abu, line-height 12px, maks 2 baris, `overflow-wrap: break-word`, `min-width: 0` |
| Angka | **15px/700**, `tabular-nums`, line-height 18px |
| Sublabel / badge "Segera hadir" | **9px/600**, teks `#E30613` di atas `--accent-red-soft`, radius 5px, padding 2px 4px, `white-space: nowrap` |

**Tile Utility (4 tile: Listrik LWBP / Listrik WBP / Air PDAM / Gas LPG):**

| Elemen | Ukuran v0c |
|---|---|
| Tile (`.ubox`): padding | **8px** (turun dari 12px v0b) |
| Tile: tinggi total | **±96px, dikunci** (nilai + tren + bar target tipis + meta — lihat §2.4) |
| Tile: latar/border/shadow | kartu putih sendiri seperti v0b (tile utility di v0 adalah kartu kecil) — border 1px `--line`, radius 10px, shadow `0 1px 3px rgba(16,24,40,.06)` |
| Nama meter | **10px/700**, `--text-primary`, maks 2 baris, line-height 12px |
| Nilai besar | **14px/700**, `tabular-nums`, line-height 17px; satuan **10px/600** abu di samping nilai (bukan di bawah — hemat 1 baris) |
| Indikator tren | lihat §3 (baris sendiri di bawah nilai) |
| Bar target tipis | tinggi **3px**, radius 2px, latar `#E5E7EB`, isi `#111827` (tetap — progres, bukan status) |
| Meta (tarif/biaya) | **9px/400** abu, 1 baris, `text-overflow: ellipsis`, `white-space: nowrap`, `overflow: hidden` |

**Quick actions (perbaikan temuan #4):**

| Elemen | v0c |
|---|---|
| Grid | 2 kolom, gap **6px** (dari 8px) |
| Tombol | tinggi **44px**, padding 8px 10px, radius 8px, ikon **16px**, label **12px/500** |
| "Lapor masalah" | tetap satu-satunya tombol merah penuh (`#E30613`, teks putih) |

### 2.3 Label super pendek (mitigasi keterbacaan — kolom 81px, konten 65px)

Label dipendekkan supaya muat dalam 65px pada 10px tanpa pecah lebih dari 2 baris. Ini BUKAN invent — ini pemendekan dari label v0b yang sama maknanya:

| Tile | Label v0b | **Label v0c** |
|---|---|---|
| KPI 1 | PM Terjadwal | **PM** (sublabel "Terjadwal" pindah ke badge? Tidak — badge tetap "Segera hadir". Label cukup "PM") |
| KPI 2 | CM Terbuka | **CM Terbuka** → **CM** |
| KPI 3 | WO Aktif | **WO Aktif** (muat 2 baris: "WO" / "Aktif") |
| KPI 4 | WO Selesai | **WO Selesai** (muat 2 baris) |
| Utility 1 | Listrik LWBP | **LWBP** |
| Utility 2 | Listrik WBP | **WBP** |
| Utility 3 | Air (PDAM) | **Air · PDAM** → **Air PDAM** (tanpa spasi tengah, 1 baris 10px ≈ 52px — muat) |
| Utility 4 | Gas (LPG) | **Gas LPG** |

Catatan: "LWBP"/"WBP" adalah istilah yang sudah dipakai operator (tarif ORS); "PM/CM/WO" adalah singkatan modul yang sama. Kependekan ini aman karena judul section kartu ("Perawatan & Work Order", "Utility hari ini") memberi konteks penuh di atas grid. Bila owner menilai singkatan terlalu samar, alternatif yang masih muat: "Listrik" di bawah ikon + "LWBP" sebagai bagian nilai — diputuskan Frontend bersama Hana saat uji 390px, bukan dengan menaikkan font.

### 2.4 Struktur vertikal tiap tile utility (urutan isi, atas → bawah)

1. Nama meter (10px/700) + pill status kanan? **Tidak** — pill status dihapus dari tile utility v0c. Alasannya: di kolom 81px, pill "Mendekati batas" (9px) + nama tidak muat berdampingan. Status tetap terbaca lewat bar target + warna bar + tren (§3). Pengecualian: status SUSPECT ("Perlu dicek") tetap tampil sebagai teks merah 9px/600 menggantikan baris meta — karena itu informasi keselamatan, bukan dekorasi.
2. Nilai besar + satuan (14px/700 + 10px).
3. Indikator tren (§3).
4. Bar target tipis 3px.
5. Meta 1 baris (tarif atau biaya hari ini — pilih SATU, bukan dua: bila ada data hari ini tampilkan "Biaya hari ini Rp…", bila belum ada tampilkan "Tarif Rp…/satuan").

### 2.5 Penghematan vertikal lain (supaya 1 layar 390px memuat sapaan + KPI + Utility)

- `.head` margin bawah: 14px → **10px**.
- `.dateline` ("ESS · Plant Banjarmasin · Senin, 12 Des 2026"): **dihapus dari atas sapaan** — tanggal sudah ada di `dateChip`/topbar; dobel tanggal adalah pemborosan satu baris (±18px). Bila owner butuh tanggal di atas sapaan, dateline digabung ke subtext sapaan ("Berikut ringkasan plant hari ini, Senin 12 Des.") — bukan baris ketiga.
- Gap antar-section (`.grid` gap): 10px → **8px** di mobile; 16px di desktop.
- `main` padding bawah: 104px → **96px** (bottom nav 60px + safe-area + 8px napas).

---

## 3. Spesifikasi indikator tren (tiap kotak meter)

### 3.1 Aturan data (mengikat — tanpa data palsu)

| Kondisi | Tampilan |
|---|---|
| Ada pemakaian hari ini (H) DAN kemarin (K), keduanya > 0 | Panah + persen + "vs kemarin" (§3.2) |
| Ada H, tapi K = 0 / tidak ada (meter baru, belum ada reading kemarin) | **"—" tanpa panah** + teks "vs kemarin" abu? Tidak — tampilkan **"—"** saja, tanpa teks "vs kemarin" (teks tanpa angka adalah noise). Sublabel: "Data kemarin belum ada" 9px abu — 1 baris. |
| Tidak ada H (belum ada input hari ini) | **"—" tanpa panah**, sublabel "Belum ada input hari ini" (sudah ada di v0b — dipertahankan) |
| H atau K SUSPECT (status perlu dicek) | Tren tetap dihitung dari angka, tapi panah diberi garis bawah putus-putus? Tidak — jangan tambah encoding baru. Tampilkan tren normal; status SUSPECT sudah ditangani pill/teks §2.4 poin 1. |
| K = 0 dan H > 0 (pembagi nol) | **"—" tanpa panah** (persen tak hingga adalah angka palsu). Sublabel "Data kemarin belum ada". |

**Definisi "kemarin":** hari kalender sebelumnya (H−1) dalam WITA, dari data `GET /api/utility` yang sama dengan data hari ini — **bukan** dari `daily7`/laporan. Perbandingan memakai **pemakaian** (usage: kWh/m³/kg/L), bukan biaya Rp — karena tarif bisa berubah dan biaya mencampur dua variabel. Persen = `(H − K) / K × 100%`, dibulatkan ke 1 desimal bila <10%, ke bilangan bulat bila ≥10% (contoh: `+4,2%`, `+18%`). Format angka Indonesia: koma desimal, tanpa spasi sebelum `%`.

**KPI PM/CM/WO TIDAK punya tren** — modul belum ada, tidak ada "kemarin". Tile KPI tetap "—" + "Segera hadir", tanpa baris tren (baris tren kosong akan dibaca sebagai data hilang).

### 3.2 Tampilan (posisi, ukuran, warna — perintah owner)

| Elemen | Spesifikasi |
|---|---|
| Posisi | Baris sendiri di bawah nilai besar, di atas bar target tipis. Urutan: nama → nilai → **tren** → bar → meta. |
| Isi baris | `↑ 4,2% vs kemarin` atau `↓ 3,1% vs kemarin` — panah + persen + teks "vs kemarin", semuanya dalam satu baris, `white-space: nowrap`. |
| Panah | Karakter `↑` (U+2191) / `↓` (U+2193) — **bukan emoji**, bukan SVG (di 10px, glyph panah sistem lebih tajam dari SVG 10px). Ukuran sama dengan teks: 10px. |
| Warna | **NAIK = ↑ MERAH, TURUN = ↓ MERAH — dua-duanya `#E30613`.** Perintah owner eksplisit; merah di sini berarti "perhatian / pemakaian bergerak", bukan "baik/buruk". Tidak ada hijau untuk turun — hijau dilarang di baris ini walau "turun = hemat". |
| Ukuran teks | Panah + persen: **10px/700** `#E30613`; teks "vs kemarin": **9px/400** `#6B7280` (abu — karena ini konteks, bukan sinyal). |
| Tinggi baris | 13px line-height; jarak nilai→tren 2px, tren→bar 6px. |
| Aksesibilitas | `aria-label` pada tile: "Listrik LWBP naik 4,2 persen dibanding kemarin" / "…turun 3,1 persen…" / "…data kemarin belum ada" — karena warna sama untuk naik/turun, **arah tidak boleh hanya mengandalkan warna**: arah dikodekan 3× (bentuk panah ↑/↓ + kata "naik/turun" di aria-label + persen bertanda +/−). Teks persen selalu bertanda: `+4,2%` / `−3,1%` (minus U+2212, bukan hubung). |

### 3.3 Anti-bingung: kenapa panah merah dua arah tidak menyesatkan

Ini menjawab kritik Qwen §7 poin 2 — mitigasi yang membuat perintah owner tetap jalan tanpa membingungkan:

1. **Arah dibaca dari bentuk, bukan warna.** ↑ vs ↓ berbeda bentuk; warna sama justru memaksa mata membaca bentuk. Pengguna yang buta warna merah/hijau tidak dirugikan — malah diuntungkan dibanding skema merah/hijau konvensional.
2. **Persen bertanda selalu ada.** `+4,2%` vs `−3,1%` — tanda +/− adalah kode kedua yang tidak bergantung pada panah maupun warna.
3. **Teks "vs kemarin" selalu ada.** Tanpa teks ini, `↑ 4,2%` bisa dibaca "naik 4,2% dari target" / "dari bulan lalu". Dengan teks ini, pembandingnya eksplisit dan tunggal.
4. **Tidak ada panah lain di tile.** Panah hanya dipakai untuk tren — tidak ada panah "lihat detail" / chevron di dalam tile utility, supaya ↑/↓ tidak bersaing dengan panah navigasi.
5. **Konsisten dengan bar target.** Bar target netral (`#111827`) tidak ikut berubah warna mengikuti tren — supaya tidak ada dua sinyal warna yang bertabrakan di tile yang sama.

### 3.4 Empty state tren (tanpa data kemarin)

- Tampilan: **"—"** 10px/600 abu (`#6B7280`), tanpa panah, tanpa persen, tanpa warna merah. Di bawahnya (baris meta) teks "Data kemarin belum ada" 9px abu — bukan "0%" (0% adalah klaim palsu bahwa pemakaian sama persis).
- `aria-label`: "Listrik LWBP, data kemarin belum ada".
- **Larangan:** jangan tampilkan panah abu-abu "netral" sebagai placeholder — panah abu tetap dibaca sebagai tren. "—" adalah satu-satunya empty state.

---

## 4. Pemetaan contoh v0 → pola → keputusan (delta v0c)

| # | Contoh v0 (screenshot) | Pola yang diekstrak | Keputusan v0c |
|---|---|---|---|
| 1 | 4 KPI 1 baris, ikon kecil + label + angka + sublabel, semua muat dalam satu layar | Kepadatan 4-kolom: informasi 3 tingkat dalam tile ±80px | §2: grid 4 kolom di 390px, gap 6px, padding kartu 10px, kolom 81px, label 10px, angka 15px |
| 2 | Utility 4 tile 1 baris, tiap tile: nilai + satuan kecil + delta kecil di bawah nilai (`↓ 2.3% vs last week`) | Delta sebagai baris kecil di bawah nilai, bukan badge besar | §3: baris tren 10px di bawah nilai, panah + persen + "vs kemarin" |
| 3 | Bar target tipis di bawah grid utility ("Daily energy target", bar 4px, "68% of 25,000 kWh") | Progres tipis, netral, bukan status | §2.4: bar 3px netral `#111827`, dipertahankan di bawah tren |
| 4 | Label section kapital kecil abu ("YOUR WORKLOAD", "LIVE CONSUMPTION") + judul 15px | Penanda section 2 baris, kapital kecil | Dipertahankan persis (v0b §3.4–3.8); kapital tanpa tracking — lihat §7 poin 3 |
| 5 | Quick actions 4 tombol kecil 2 kolom, ikon kecil + label pendek | Aksi kecil yang mudah dipindai | §2.2: tombol 44px, ikon 16px, label 12px (v0b membesarkan — dikembalikan ke ukuran v0) |
| 6 | Satu layar memuat sapaan + KPI + utility + awal section berikutnya; scroll pendek | Kepadatan tanpa sesak: tanpa whitespace besar | §2.5: hapus dateline ganda, gap section 8px, margin head 10px |
| 7 | Transisi antar layar halus, kartu masuk bertahap, angka berubah halus (rasa v0 — tambahan owner 09:00) | Motion sebagai rasa profesional, bukan dekorasi | §6: spesifikasi motion konkret (durasi, easing, properti) |
| 8 | Bottom nav 5 item + tombol tengah gelap; badge angka hanya bila ada data | Navigasi tenang, badge = data nyata | Tetap (v0b §3.10); tidak diubah v0c |

---

## 5. Pemetaan skill → aturan spesifik → keputusan → bukti (delta v0c)

Hanya baris yang berubah atau baru di v0c; baris v0b §5 yang tidak berubah tetap berlaku dan tidak diulang.

| # | Skill | Aturan spesifik (file:baris) | Keputusan v0c | Bukti cek |
|---|---|---|---|---|
| 1 | hallmark | Semua warna & font lewat token `:root`, tanpa literal di luar blok token — `custom-skills/hallmark/SKILL.md:20` | Warna tren merah memakai token `--accent-red` (`#E30613`), bukan literal `#E30613` di aturan tren; ukuran tren (10px/9px) masuk skala tipografi §2 v0b | Cek: `grep -n "#[0-9A-Fa-f]\{6\}"` di luar blok `:root` harus 0; token tren dideklarasi di `:root` |
| 2 | hallmark | Jangan invent metrik / angka — `custom-skills/hallmark/SKILL.md:27` | Tren "—" tanpa panah bila tidak ada data kemarin (§3.1, §3.4); persen tak hingga (K=0) tampil "—", bukan angka karangan; KPI tanpa tren | §3.1 tabel kondisi; §3.4 |
| 3 | hallmark | Jangan `transition: all`; jangan animasi `width/height/top/left` — `custom-skills/hallmark/SKILL.md:21` | Semua motion §6 hanya `transform` + `opacity` (properti yang diizinkan Hallmark craft: "transform and opacity only"); count-up menganimasikan nilai teks via JS, bukan properti layout; transisi layar fade/slide memakai `transform: translateX` + `opacity` | §6.1–6.6 — tiap animasi mencantumkan properti yang dianimasikan |
| 4 | hallmark | Setiap elemen interaktif punya `:focus-visible` instan — `custom-skills/hallmark/SKILL.md:25` | Tile utility yang bisa diklik tetap punya `:focus-visible` outline 2px; tren bukan elemen interaktif — tidak diberi fokus sendiri (satu fokus per tile, bukan dua) | §3.2 (aria-label per tile); v0b §2.5 |
| 5 | hallmark | Setiap animasi punya fallback `prefers-reduced-motion: reduce`; konten terlihat tanpa scripting — `custom-skills/hallmark/SKILL.md:26` | §6.7: di `prefers-reduced-motion: reduce` semua motion §6 dimatikan; angka tampil langsung nilai akhir (count-up dilewati, bukan dianimasikan 0→nilai); konten tetap terbaca tanpa JS | §6.7 |
| 6 | hallmark | Jangan label kapital ter-tracking / small caps — `custom-skills/hallmark/SKILL.md:28` | **WAIVER dipertahankan dari v0b:** label section kapital karena mandat owner "ikuti v0 persis" + v0 sendiri memakai kapital (bukti screenshot). Mitigasi: 11px, weight 500/700, tanpa letter-spacing tambahan di luar `.06em` yang sudah ada — tidak ditambah | §7 poin 3; v0b §5 baris 2 |
| 7 | hallmark | Grid track gambar pakai `minmax(0, 1fr)`; teks display `overflow-wrap: break-word; min-width: 0` — `custom-skills/hallmark/SKILL.md:24` | Grid 4 kolom: `repeat(4, minmax(0, 1fr))` — **bukan** `repeat(4, 1fr)`; tiap tile `min-width: 0` + label `overflow-wrap: break-word` supaya label panjang tidak mendorong kolom tetangga | §2.1 (aturan keras); bukti cek di §8 |
| 8 | no-slop-ui | Larang eyebrow label di atas heading — `custom-skills/no-slop-ui/SKILL.md:83` | Sama dengan baris 6: label section v0 dipertahankan sebagai penanda section dashboard Operate, bukan eyebrow hero; waiver tercatat, dimitigasi (11px, abu, tanpa tracking tambahan) | v0b §5 baris 7; §7 poin 3 |
| 9 | no-slop-ui | Larang KPI grid sebagai layout default dashboard — `custom-skills/no-slop-ui/SKILL.md:86` + `references/banned-patterns.md:87` | **WAIVER DIPERKUAT v0c:** grid KPI bukan hanya dipertahankan — kini 4 kolom di 390px atas perintah owner eksplisit (08:58 WITA). Mitigasi: isi "—" + "Segera hadir" (bukan metrik palsu), tinggi tile dikunci 68px, label super pendek §2.3 | §2; §7 poin 1 |
| 10 | no-slop-ui | Larang transform/animasi hover — `custom-skills/no-slop-ui/SKILL.md:88` | **WAIVER SEBAGIAN untuk press state (§6.2):** `scale(0.98)` hanya pada `:active` (saat ditekan), BUKAN pada hover. Hover desktop (§6.5) hanya `opacity`/`background-color` — tanpa transform. Alasan: press scale adalah rasa v0 (tambahan owner 09:00), dan Hallmark mengizinkan transform sebagai properti animasi; larangan no-slop-ui menyasar animasi hover yang norak, bukan umpan balik tekan | §6.2 vs §6.5 — dibedakan eksplisit |
| 11 | no-slop-ui | Larang status dot via `::before`; pakai badge/inline icon — `custom-skills/no-slop-ui/references/banned-patterns.md:31` | Tren memakai glyph panah teks `↑/↓` + persen bertanda — bukan dot, bukan `::before`. Status SUSPECT tetap teks, bukan dot | §3.2 |
| 12 | no-slop-ui | Larang nav badge tanpa data nyata — `custom-skills/no-slop-ui/SKILL.md:91` | Tidak berubah; tren bukan badge — tren tidak memakai pola badge angka | v0b §3.10 |
| 13 | no-slop-ui | Kartu radius 8–12px, shadow maks `0 2px 8px rgba(0,0,0,0.08)`, tanpa glow — `custom-skills/no-slop-ui/SKILL.md:30` | Radius kartu 12px, tile utility 10px, shadow `0 1px 3px` (di bawah batas maks); padding kartu turun ke 10px TIDAK mengubah radius/shadow | §2.2 |
| 14 | impeccable | Mode Operate: scanability, konsistensi, ekspektasi native di atas ekspresi — `custom-skills/impeccable/SKILL.md:38` | Motion §6 dirancang sebagai Operate: durasi 200–300ms (cepat, tidak teatrikal), stagger hanya saat muat awal, count-up hanya angka KPI/biaya — bukan animasi di tiap interaksi | §6 |
| 15 | impeccable | "The brief wins" — brief yang dipatok menang atas peringatan pola — `custom-skills/impeccable/SKILL.md:28` | Dasar keputusan §7: perintah owner (4 kolom 390px + panah merah dua arah) menang atas penolakan Qwen; mitigasi dicatat, bukan penolakan diam-diam | §7 |
| 16 | impeccable (craft-floor) | Kontras body ≥4,5:1, teks besar ≥3:1; jangan abu di atas permukaan berwarna — `custom-skills/impeccable/reference/craft-floor.md:9` | Teks tren merah `#E30613` 10px/700 di atas putih = 4,51:1 (lolos ≥4,5:1, sama seperti badge v0b). Teks "vs kemarin" `#6B7280` 9px di atas putih = 4,83:1 (lolos). **Risiko tercatat:** 9px di bawah ambang ukur WCAG yang nyaman — mitigasi §7 poin 1 (teks 9px hanya konteks, bukan informasi utama; info utama — panah + persen — 10px/700). "Segera hadir" 9px/600 merah di atas `--accent-red-soft` dipertahankan dari v0b (teks berwarna di atas latar soft se-warna, bukan abu) | §2.2, §3.2; §7 poin 1 |
| 17 | impeccable (craft-floor) | Larang garis di satu sisi kotak rounded — `custom-skills/impeccable/reference/craft-floor.md:35` | Tidak ada garis aksen satu sisi baru di v0c; bar target 3px adalah bar penuh (bukan garis sisi) | §2.4 |
| 18 | impeccable (craft-floor) | Larang emoji/glyph Unicode sebagai sistem ikon — `custom-skills/impeccable/reference/craft-floor.md:40` | **Pengecualian tercatat:** panah tren memakai karakter `↑/↓` (U+2191/U+2193) — BUKAN emoji, melainkan glyph panah tipografi standar, satu-satunya glyph non-ASCII di UI. Alasan: di 10px, glyph sistem lebih tajam dari SVG; SVG 10px berisiko blur. Semua ikon lain tetap SVG garis. Bila Hana menilai glyph tidak konsisten, ganti ke SVG 10px stroke 2 — tanpa mengubah warna/posisi/ukuran | §3.2 |
| 19 | agency-agents / UI Designer | Aksesibilitas WCAG AA minimum sebagai syarat default — `custom-skills/agency-agents/design/design-ui-designer.md:26` | Arah tren dikodekan 3× (bentuk + tanda +/− + aria-label "naik/turun"); target sentuh tile utility tetap ≥44px tinggi walau visual tile 96px (tile adalah tombol — area ketuk = seluruh tile) | §3.2; §2.2 |
| 20 | agency-agents / UX Architect | Mobile-first, mobile full width padding 16px — `custom-skills/agency-agents/design/design-ux-architect.md:196` | Base 390px; 4 kolom berlaku dari 360px ke atas (bukan desktop-only seperti v0b); padding konten 14px dipertahankan, padding kartu yang dikecilkan (10px) | §2.1 |
| 21 | bahasa-indonesia | Prosa: mulai dari hasil/diagnosis, tanpa basa-basi; bedakan `di` vs `di-`; hindari `yang mana` — `custom-skills/bahasa-indonesia/references/core.md:119,111,81` | Copy baru v0c: "vs kemarin" (bukan "vs last week" v0 — diterjemahkan), "Data kemarin belum ada", "Belum ada input hari ini", "naik/turun … dibanding kemarin" (aria-label). Tanpa kalke, tanpa "yang mana" | §3.1–3.4 |

---

## 6. Motion — rasa v0 (tambahan owner 12 Des 09:00 WITA)

**Prinsip:** motion ini melengkapi v0c, bukan mengganti spesifikasi grid 4 kolom + tren merah. Semua animasi ringan (CSS `transform`/`opacity` saja + count-up via JS `requestAnimationFrame`), tidak menyentuh layout (tidak ada animasi `width/height/top/left/margin/padding`), dan tidak boleh memperlambat input harian — animasi hanya di Beranda saat muat/pindah layar, TIDAK di form input (Utility/POC/Sparepart) kecuali press state tombol.

**Easing standar v0c:** `cubic-bezier(0.22, 1, 0.36, 1)` (ease-out halus, terasa profesional, bukan pegas). Satu easing untuk semua motion — jangan campur `ease-in`, `ease-in-out`, atau `spring` di tempat berbeda.

### 6.1 Transisi antar layar/tab (fade + slide singkat)

| Item | Spesifikasi |
|---|---|
| Properti | `opacity` + `transform: translateX(...)` saja |
| Durasi | **240ms** |
| Easing | `cubic-bezier(0.22, 1, 0.36, 1)` |
| Arah | Layar baru masuk dari kanan (`translateX(12px)` → `0`) + `opacity 0` → `1`; layar lama keluar ke kiri (`translateX(0)` → `translateX(-12px)`) + `opacity 1` → `0`. Geser hanya 12px — terasa halus, bukan geser halaman penuh. |
| Kembali (back) | Arah dibalik: masuk dari kiri, keluar ke kanan. |
| Larangan | Jangan ganti `.screen.active` instan tanpa transisi (keadaan v0b sekarang); jangan pakai slide 100% lebar layar (terasa seperti carousel, bukan navigasi app). |
| Implementasi | Layar lama & baru di-`position: absolute` sesaat selama 240ms di dalam kontainer yang sama, lalu layar lama `display: none`. Bila implementasi absolute berisiko, alternatif yang diterima: fade saja (`opacity` 200ms) tanpa slide — tapi JANGAN instan. |

### 6.2 Press state instan (semua tombol & kartu yang bisa diklik)

| Item | Spesifikasi |
|---|---|
| Pemicu | `:active` (saat jari/mouse menekan) — instan, tanpa delay, tanpa menunggu `transition` selesai |
| Efek | `transform: scale(0.98)` + `opacity: 0.92`, durasi transisi **120ms** ease-out saat kembali ke normal |
| Berlaku untuk | Tombol quick action, tile utility (`.ubox`), kartu meter, tombol "Muat ulang", item bottom nav, tombol utama "Lapor masalah", tombol submit form (ya — form juga dapat press state, tapi TANPA animasi lain) |
| Larangan | Tidak ada scale >0.98 (jangan `0.95` — terasa "tenggelam"); tidak ada perubahan warna latar yang besar saat ditekan (cukup scale + opacity); tidak ada press state pada teks/bagian yang tidak bisa diklik |
| Catatan skill | Scale saat `:active` adalah waiver sebagian no-slop-ui baris 10 (§5) — hanya press, bukan hover |

### 6.3 Animasi masuk bertahap / stagger (Beranda dimuat)

| Item | Spesifikasi |
|---|---|
| Properti | `opacity` + `transform: translateY(6px)` → `0` |
| Durasi per kartu | **280ms**, easing standar §6 |
| Stagger | Tiap kartu/section masuk bergantian dengan jeda **40ms** antar-kartu (kartu 1: 0ms, kartu 2: 40ms, kartu 3: 80ms, …). Maksimal total: 7 kartu × 40ms + 280ms = **560ms** sampai semua selesai — di bawah 600ms, tidak terasa lambat. |
| Urutan | Sapaan → KPI → Utility → Cost Sparepart → Status hari ini → grafik → antrean → aksi cepat (urutan visual atas→bawah, sama seperti urutan DOM). |
| Tile di dalam kartu | Tile KPI/utility TIDAK di-stagger satu per satu (4 tile × 40ms di dalam kartu = noise). Satu kartu = satu unit stagger; tile di dalamnya muncul bersama kartu. |
| Hanya saat muat awal | Stagger hanya saat Beranda pertama dimuat / setelah login. Saat kembali dari layar lain, layar masuk lewat transisi §6.1 saja — JANGAN stagger ulang (terasa mengulang-ulang). |
| Tanpa JS | Bila JS mati, semua kartu terlihat langsung (animasi memakai class yang ditambahkan JS; tanpa class, `opacity: 1`, `transform: none` — sesuai Hallmark §5 baris 5). |

### 6.4 Count-up halus (angka KPI / biaya saat pertama tampil)

| Item | Spesifikasi |
|---|---|
| Berlaku untuk | Nilai utility (kWh/m³/kg), biaya sparepart (Rp), angka grafik — HANYA angka yang punya data nyata. Angka "—" TIDAK di-count-up (tidak ada angka yang dihitung). |
| Durasi | **500ms**, easing `ease-out` (cepat di awal, melambat di akhir — terasa "mendarat", bukan berlari) |
| Cara | JS `requestAnimationFrame`, interpolasi linear→ease-out dari 0 ke nilai akhir; format Indonesia selama animasi (`toLocaleString('id-ID')`) supaya tidak terlihat angka mentah berubah format di tengah jalan |
| Presisi | Nilai akhir HARUS persis sama dengan nilai data (jangan berhenti di 99,9% atau membulatkan berbeda). Setelah animasi selesai, tulis ulang nilai akhir dari data. |
| Larangan | Jangan count-up tiap kali data di-refresh (hanya saat pertama tampil); jangan count-up angka tarif (tarif bukan angka yang "tercapai" — tarif tampil langsung); jangan count-up bila `prefers-reduced-motion: reduce` (§6.7) |
| Performa | Satu `requestAnimationFrame` per angka, maksimal 4 angka bersamaan (4 tile utility); selesai dalam 500ms — tidak ada dampak ke input harian karena animasi hanya di Beranda dan berhenti sendiri |

### 6.5 Hover state halus (desktop saja)

| Item | Spesifikasi |
|---|---|
| Berlaku untuk | Desktop (pointer halus) saja — di HP tidak ada hover, jangan emulasikan hover dengan `:active` yang tertahan |
| Efek | `background-color` berubah 1 tingkat lebih gelap (mis. kartu `--bg-card` → `--bg-subtle`) ATAU `opacity: 0.9` — pilih SATU per komponen, jangan keduanya |
| Durasi | **150ms** ease |
| Larangan | Tanpa `transform` saat hover (tanpa scale, tanpa translate, tanpa bayangan membesar) — ini yang dilarang no-slop-ui §5 baris 10; tanpa garis bawah baru; tanpa perubahan ukuran teks |

### 6.6 Skeleton / loading halus (ganti layar, bukan blank)

| Item | Spesifikasi |
|---|---|
| Kapan | Saat pindah layar dan datanya belum dimuat (mis. Beranda → Utility, atau refresh data Beranda) |
| Tampilan | Blok abu `#EEF0F3` dengan bentuk yang sama persis dengan konten yang akan muncul (tile 81×68px, baris teks) — skeleton meniru layout, bukan kotak acak |
| Animasi | **Denyut opacity saja** (`opacity 1` → `0.6` → `1`, durasi 1200ms, infinite) — BUKAN shimmer gradient (gradien bergerak dilarang: Hallmark larang gradien dekoratif; v0b §2.5 sudah menetapkan denyut opacity) |
| Durasi tampil | Skeleton hilang begitu data tiba; bila data >2 detik belum tiba, tampilkan teks "Data belum tersedia." + tombol "Muat ulang" (error state v0b §3.6) — jangan biarkan skeleton berdenyut tanpa batas |
| Larangan | Jangan blank putih saat ganti layar (keadaan v0b sekarang); jangan skeleton di form input yang sudah terisi (form menampilkan nilai terakhir, bukan skeleton) |

### 6.7 `prefers-reduced-motion: reduce` (mengikat)

- Semua motion §6.1–6.6 **dimatikan**: transisi layar jadi instan, stagger dilewati (kartu langsung terlihat), count-up dilewati (angka langsung nilai akhir), skeleton tidak berdenyut (blok statis), press state tetap ada tapi tanpa scale (hanya `opacity: 0.92` — umpan balik tekan tetap perlu, tapi tanpa gerakan).
- Implementasi: satu blok `@media (prefers-reduced-motion: reduce)` yang mematikan `transition`/`animation` untuk semua class motion v0c + guard JS (`matchMedia('(prefers-reduced-motion: reduce)').matches`) sebelum menjalankan count-up/stagger.
- Ini BUKAN opsional — Hallmark §5 baris 5 dan v0b §2.5 sudah mewajibkannya; v0c menambah cakupan ke motion baru.

### 6.8 Anggaran performa (supaya input harian tidak lambat)

- Total animasi yang berjalan bersamaan di Beranda: maksimal 7 kartu stagger + 4 count-up, semuanya selesai <600ms setelah muat.
- Tidak ada animasi yang berjalan terus-menerus (infinite) kecuali denyut skeleton — dan skeleton hanya ada saat loading.
- Tidak ada animasi di layar form (Utility/POC/Sparepart/Laporan) selain press state tombol — input harian tidak boleh terganggu animasi apa pun.
- Gunakan `will-change` HANYA pada elemen yang sedang dianimasikan, dan hapus setelah animasi selesai (jangan `will-change` permanen di semua kartu — itu memakan memori).

---

## 7. Kritik otak kedua (Qwen-4-Max) atas rencana v0c + tindak lanjut

Kritik dijalankan via `~/workspace/custom-connectors/custom.griphub/bin/second_brain.py --model qwen-4-max` (12 Des 2026, 775 token). Keputusan koordinator: **perintah owner MENANG atas Qwen**. Tabel ini mencatat penolakan Qwen + mitigasi — bukan menyembunyikannya, dan bukan mengikuti Qwen diam-diam.

| # | Kritik Qwen | Keputusan | Alasan / mitigasi |
|---|---|---|---|
| 1 | **4 kolom di 390px, font 10px/14px: DITOLAK** — kolom ±75–80px, risiko tidak terbaca, WCAG (teks 10px di bawah ambang nyaman, kontras & ukuran sentuh) | **DITOLAK penolakannya — perintah owner tetap jalan (4 kolom sejajar 1 baris, termasuk 390px)** | Mitigasi keterbacaan maksimal (§2 + §5 baris 16): (a) kolom dihitung 81px — di atas batas bawah 75px, dengan padding kartu 10px + gap 6px (§2.1); (b) label super pendek §2.3 ("LWBP", "PM", "Gas LPG") supaya tidak pecah 3 baris; (c) angka `tabular-nums` supaya tidak bergeser; (d) padding minimal 6–8px, bukan 0 — teks tidak menempel tepi; (e) ukuran minimal yang masih terbaca: label 10px/600 (bukan 9px), angka 14–15px/700 (bukan 12px) — 10px adalah lantai, tidak diturunkan lagi; (f) info utama (panah + persen) 10px/700, hanya konteks ("vs kemarin") yang 9px; (g) fallback 2×2 hanya di <360px. **Risiko sisa yang dicatat terbuka:** 10px tetap kecil; QA wajib uji baca nyata di HP 390px (§8) dan bila owner sendiri menilai tidak terbaca, yang diubah adalah label (lebih pendek) atau padding kartu (8px) — BUKAN kembali ke 2×2 tanpa perintah owner. |
| 2 | **Panah merah dua arah: DITOLAK** — merah = peringatan, arah saja tanpa beda warna membingungkan (naik/turun terlihat "sama") | **DITOLAK penolakannya — perintah owner tetap jalan (NAIK ↑ MERAH, TURUN ↓ MERAH)** | Mitigasi anti-bingung (§3.3): (a) arah dikodekan 3× — bentuk panah ↑/↓ + tanda +/− pada persen + kata "naik/turun" di `aria-label`; warna BUKAN satu-satunya pembeda (justru warna yang sama memaksa mata membaca bentuk); (b) teks "vs kemarin" selalu ada supaya pembanding eksplisit; (c) tidak ada panah lain di tile yang bersaing; (d) bar target tetap netral. **Risiko sisa yang dicatat terbuka:** pengguna yang terbiasa "hijau = baik, merah = buruk" akan membaca kedua arah sebagai "buruk" — itu konsekuensi perintah owner yang diterima sadar; bila owner mengubah perintah, skema warna bisa direvisi tanpa mengubah posisi/ukuran tren. |
| 3 | **Label kapital kecil: DITOLAK** — klaim Qwen: v0 pakai kapital penuh/title case | **DITOLAK — klaim faktual Qwen salah** | Screenshot v0 yang saya lihat langsung memakai label **kapital** ("YOUR WORKLOAD", "NEEDS ATTENTION", "LIVE CONSUMPTION", "NEXT 7 DAYS", "QUICK ACTIONS") — bukan title case. Mengganti ke title case justru menyimpang dari mandat "ikuti v0 persis". Label kapital kecil dipertahankan dengan waiver Hallmark/no-slop-ui yang sudah tercatat di v0b §5 baris 2 & 7 (§5 baris 6 & 8 di review ini). |
| 4 | **Kartu putih + aksen `#E30613`: DITERIMA** | **DITERIMA** | Tidak ada perubahan — token §2 v0b tetap. |
| 5 | **"—" tanpa panah bila tanpa data: DITERIMA** | **DITERIMA** | Ditegaskan di §3.1 & §3.4: tanpa data kemarin = "—" tanpa panah palsu, tanpa "0%", tanpa panah abu. |

---

## 8. Yang TIDAK diputuskan di review ini (untuk Frontend / Hana)

1. **Endpoint tren:** review ini tidak menentukan API baru. Frontend memakai data `GET /api/utility` yang sama (hari ini + kemarin); bila backend belum menyediakan kemarin, Frontend menampilkan "—" sesuai §3.1 — jangan hitung tren dari data contoh.
2. **Perilaku klik tile KPI:** tile KPI "Segera hadir" tidak bisa diklik ke modul yang belum ada — tampilkan sebagai kartu statis (bukan tombol mati yang bisa ditekan tanpa respons). Bila dijadikan tombol, harus ada umpan balik ("Modul PM segera hadir") — diputuskan Frontend.
3. **Glyph vs SVG panah tren:** §3.2 memakai glyph `↑/↓`; bila Hana menilai tidak konsisten, ganti ke SVG 10px stroke 2 tanpa mengubah warna/posisi/ukuran (§5 baris 18).
4. **Dark mode:** tetap backlog (v0b §8 poin 3). Motion §6 berlaku untuk light mode; dark mode tidak masuk v0c.
5. **Verifikasi visual:** Frontend wajib menyerahkan screenshot 390px berdampingan dengan referensi v0 (side-by-side) + uji fungsi nyata (login + alur utama) sebelum Hana me-re-gate. Preview gambar bukan bukti desain.

---

## 9. Checklist gate untuk Hana (Reality Checker)

### 9.1 Grid 4 kolom (inti v0c)

- [ ] Screenshot 390px: 4 kotak KPI **1 baris** (bukan 2×2) — ukur: 4 kolom terlihat, gap rapat
- [ ] Screenshot 390px: 4 kotak Utility **1 baris** (bukan 2×2)
- [ ] Kolom KPI/Utility ≥75px di 390px (hitung dari screenshot: (lebar kartu − padding − 3×gap) / 4)
- [ ] Gap antar-tile 6–8px (bukan 10px v0b); padding kartu 10–12px (bukan 14px)
- [ ] Label KPI 10px, angka KPI 14–15px; label utility 10px, nilai utility 14px — tidak ada angka 20px di tile (v0b: `.tile .value` 20px, `.ubox-big` 20px — wajib turun)
- [ ] Tinggi tile KPI ±68px (dikunci); tinggi tile utility ±96px (dikunci) — ukur dari screenshot
- [ ] Grid memakai `repeat(4, minmax(0, 1fr))` (bukan `repeat(4, 1fr)`); tile `min-width: 0`
- [ ] 4 kolom berlaku dari 360px ke atas — cek di 390px DAN di desktop 480px (konten tetap max 480px di tengah, bukan melebar 1120px)
- [ ] Label super pendek §2.3 dipakai ("LWBP", "WBP", "PM", "CM") — tidak ada label yang pecah 3 baris atau terpotong

### 9.2 Indikator tren

- [ ] Tiap kotak meter Utility menampilkan baris tren di bawah nilai (posisi §3.2)
- [ ] NAIK = `↑ +x%` MERAH `#E30613`; TURUN = `↓ −x%` MERAH `#E30613` — dua-duanya merah, tidak ada hijau
- [ ] Teks "vs kemarin" ada di tiap baris tren yang punya data; persen selalu bertanda +/−
- [ ] Tanpa data kemarin: "—" tanpa panah (cek dengan meter yang belum ada reading kemarin — jangan tampilkan panah/0%)
- [ ] Persen dihitung dari pemakaian (usage), bukan biaya; format Indonesia (koma desimal)
- [ ] `aria-label` tile menyebut "naik/turun … dibanding kemarin" atau "data kemarin belum ada"
- [ ] Tile KPI PM/CM/WO TIDAK punya baris tren (tetap "—" + "Segera hadir")
- [ ] Solar TIDAK ada di Beranda (tetap); Cost Sparepart tetap di bawah Utility

### 9.3 Motion (§6)

- [ ] Pindah layar/tab: fade + slide 240ms (bukan ganti instan) — rekam/uji perpindahan Beranda → Utility → kembali
- [ ] Press state: `scale(0.98)` + `opacity 0.92` pada `:active` di semua tombol/kartu klik (uji tekan quick action + tile utility)
- [ ] Stagger saat Beranda pertama dimuat: kartu masuk bergantian 40ms, total <600ms; TIDAK stagger ulang saat kembali dari layar lain
- [ ] Count-up 500ms hanya untuk angka berdata; angka "—" tidak di-count-up; nilai akhir persis sama dengan data
- [ ] Hover desktop: hanya `background-color`/`opacity` 150ms, tanpa transform
- [ ] Skeleton denyut opacity (bukan shimmer) saat ganti layar; tidak ada blank putih; error >2 detik → "Data belum tersedia." + "Muat ulang"
- [ ] `prefers-reduced-motion: reduce`: semua motion mati, angka langsung nilai akhir — uji dengan pengaturan reduce di perangkat/browser
- [ ] Tidak ada animasi `width/height/top/left/margin/padding`; tidak ada `transition: all`; tidak ada animasi di layar form selain press state tombol

### 9.4 Tetap berlaku dari v0b

- [ ] KPI berisi "—" + "Segera hadir" (bukan angka contoh)
- [ ] Utility hanya 4 tile dengan tarif ORS; tidak ada tile Solar di Beranda
- [ ] Merah `#E30613` hanya di badge/ikon/tombol utama + tren — cek tidak ada latar/header merah
- [ ] Copy Bahasa Indonesia; header "Operator · Plant Banjarmasin"; "vs kemarin" (bukan "vs last week")
- [ ] Kontras teks tren merah 10px/700 ≥4,5:1; target sentuh ≥44px; `:focus-visible` ada (satu fokus per tile)
- [ ] Tidak ada hex literal di luar blok token `:root`
- [ ] Quick actions: tombol 44px, ikon 16px, label 12px (bukan 48px/18px/13px v0b)
- [ ] Dateline ganda di atas sapaan dihapus (atau digabung ke subtext) — cek tidak ada 3 baris sebelum sapaan

---

## Amandemen koordinator — 12 Des 2026 09:17 WITA (re-gate)

Dua target internal spek ini terbukti kontradiktif dengan komponen yang spek sendiri wajibkan (QA Reality Checker, F-01/F-02): tile KPI minimum ~90px (bukan ±68px), teks tren "↑ +10% vs kemarin" pecah 2 baris di kolom 65px (ubox ~112px, bukan ±96px). Keputusan koordinator setelah melihat screenshot side-by-side 390px: target diubah — tile KPI ±90px diterima, tren 2 baris diterima (terbaca natural, gaya tetap rapat seperti v0). Perintah owner (4 kolom sejajar rapat + panah merah dua arah + smooth) tidak dilanggar oleh kedua hal ini. Vonis NEEDS WORK atas 2 target internal ini dicabut; deploy diizinkan.
