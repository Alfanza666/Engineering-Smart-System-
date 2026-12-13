# Review Desain v0b — Rebuild Beranda ESS mengikuti v0 persis

- **Tanggal:** 12 Des 2026
- **Penulis peran:** UI Designer + UX Architect (agency-agents)
- **Referensi wajib:** `workspace/user/files/208280_0_m9nh.webp` — screenshot v0.app "Engineering Smart System UI/UX" (dilihat langsung sebelum menulis review ini)
- **Ruang lingkup:** Beranda saja. File ini review desain — TIDAK ada kode yang ditulis ke `main.go`.
- **Mode Impeccable:** Operate (dashboard kerja; scanability di atas ekspresi)
- **Pengguna:** Operator / teknisi Plant Banjarmasin, cek cepat di HP saat di lapangan
- **Bahasa UI:** Bahasa Indonesia. Peran di header: `Operator · Plant Banjarmasin`
- **Target render:** mobile 390px (utama), desktop max-width 480px konten beranda tetap di tengah (bukan layout desktop melebar)

---

## 1. Analisis visual v0 (observasi langsung dari screenshot)

| # | Yang terlihat di v0 | Ukuran / karakter terukur |
|---|---|---|
| 1 | Latar abu sangat muda, hampir putih | `#F5F6F8` |
| 2 | Kartu putih rounded, shadow sangat halus, nyaris tanpa border | radius ~12px, shadow `0 1px 3px rgba(0,0,0,0.05)` |
| 3 | Header bar: logo ESS kiri, ikon cari + avatar kanan, tinggi ramping | tinggi ~52px, ikon 20px |
| 4 | Sapaan "Good morning, Alex" + subtext abu kecil | judul ~20px/600, subtext 13px abu |
| 5 | 4 KPI tile kompak 1 baris (2x2 di mobile): ikon kecil berwarna di atas, label abu kecil, angka sedang, sublabel kecil | tile ~76px, ikon 16px, label 11px, angka 18px/700, sublabel 11px |
| 6 | Section label HURUF KAPITAL kecil abu + judul sedang di bawahnya | label 11px/500 kapital, judul 15px/600 |
| 7 | Daftar tugas kompak: garis aksen warna di kiri tiap baris, judul 13px, subtext 11px abu, badge status kecil kanan + chevron | baris ~56px, badge 10px/600, radius 6px |
| 8 | Utility: 4 tile kecil (ikon, label, nilai sedang, satuan kecil, delta kecil) + bar target tipis di bawah | nilai 16px/700, satuan 11px, bar tinggi 4px |
| 9 | Jadwal PM: baris tanggal besar tipis (angka 18px/300 + bulan 11px) + judul tugas + badge PM kecil hijau | baris ~52px |
| 10 | Quick actions: 4 tombol kecil 2 kolom, ikon kecil + label 12px | tombol ~44px, ikon 16px |
| 11 | Bottom nav: 5 item kecil + tombol tengah menonjol (kotak gelap) | nav ~60px, ikon 20px, label 10px |
| 12 | Kepadatan: satu layar 390px memuat sapaan + 4 KPI + 2–3 section awal; scroll pendek, tanpa whitespace besar | gap antar-section 16px, padding konten 16px |

**Kesimpulan analisis:** v0 adalah dashboard Operate yang tenang: satu font sans, satu ukuran kartu, satu ritme spacing, warna hanya sebagai sinyal status. Tidak ada hero, tidak ada gradien, tidak ada dekorasi. Inilah yang harus dipertahankan — kegagalan ESS v3 sebelumnya (form polos + JSON mentah) adalah kebalikan dari ini.

---

## 2. Token desain (lengkap — semua warna & font lewat token, tanpa literal di luar blok token)

### 2.1 Warna

| Token | Hex | Pakai untuk |
|---|---|---|
| `--bg-page` | `#F5F6F8` | Latar halaman |
| `--bg-card` | `#FFFFFF` | Kartu, tile, tombol quick action |
| `--bg-subtle` | `#EEF0F3` | Latar ikon netral, latar badge netral |
| `--text-primary` | `#111827` | Judul, angka, label utama |
| `--text-secondary` | `#6B7280` | Subtext, label KPI, satuan |
| `--text-tertiary` | `#9CA3AF` | Placeholder, tanggal non-aktif |
| `--border-subtle` | `#E5E7EB` | Garis pemisah antar-baris, border kartu (bila perlu) |
| `--accent-red` | `#E30613` | **Aksen Sari Roti — HANYA badge, ikon, tombol utama.** Bukan latar dominan, bukan header merah |
| `--accent-red-soft` | `rgba(227,6,19,0.08)` | Latar badge "Segera hadir" / status kritis (teks tetap `#E30613`) |
| `--status-green` | `#16A34A` | Selesai / stabil / PM (badge + ikon) |
| `--status-green-soft` | `#DCFCE7` | Latar badge hijau |
| `--status-amber` | `#D97706` | Peringatan / upcoming |
| `--status-amber-soft` | `#FEF3C7` | Latar badge amber |
| `--status-blue` | `#2563EB` | Info / upcoming (badge "Upcoming") |
| `--status-blue-soft` | `#DBEAFE` | Latar badge biru |
| `--status-red` | `#E30613` | Kritis / overdue (sama dengan aksen brand) |
| `--nav-active` | `#111827` | Ikon + label nav aktif |
| `--nav-inactive` | `#9CA3AF` | Ikon + label nav non-aktif |

**Kontras (WCAG AA):** `#6B7280` di atas `#FFFFFF` = 4,83:1 (lolos ≥4,5:1 untuk teks 11–13px). `#9CA3AF` hanya untuk teks non-esensial (label nav non-aktif, placeholder) — tidak untuk body. `#E30613` di atas putih = 4,51:1 (lolos untuk teks badge 10–11px semibold). Badge memakai teks berwarna di atas latar soft-nya (bukan teks abu di atas warna) — sesuai craft-floor: "never gray on colored surfaces".

### 2.2 Tipografi

Font: `Inter, system-ui, -apple-system, "Segoe UI", sans-serif` — satu keluarga saja, tanpa serif campuran. Angka memakai `font-variant-numeric: tabular-nums` supaya kolom nilai tidak bergeser.

| Elemen | Ukuran | Weight | Line-height | Warna |
|---|---|---|---|---|
| Sapaan ("Selamat pagi, Alif") | 20px | 600 | 26px | `--text-primary` |
| Subtext sapaan | 13px | 400 | 18px | `--text-secondary` |
| Label section kapital ("BEBAN KERJA SAYA") | 11px | 500 | 14px | `--text-secondary`, tanpa letter-spacing |
| Judul section ("Tugas aktif saya") | 15px | 600 | 20px | `--text-primary` |
| Angka KPI | 18px | 700 | 22px | `--text-primary` |
| Label KPI | 11px | 500 | 14px | `--text-secondary` |
| Sublabel KPI | 11px | 400 | 14px | `--text-secondary` |
| Judul baris tugas | 13px | 600 | 18px | `--text-primary` |
| Subtext baris tugas | 11px | 400 | 15px | `--text-secondary` |
| Badge status | 10px | 600 | 14px | warna status |
| Nilai utility | 16px | 700 | 20px | `--text-primary` |
| Satuan utility | 11px | 400 | 14px | `--text-secondary` |
| Delta utility | 11px | 500 | 14px | warna status (hijau/merah) |
| Angka tanggal PM | 18px | 300 | 22px | `--text-primary` |
| Bulan tanggal PM | 11px | 500 | 14px | `--text-secondary` |
| Label quick action | 12px | 500 | 16px | `--text-primary` |
| Label bottom nav | 10px | 500 | 12px | `--nav-active` / `--nav-inactive` |
| Link "Lihat semua →" | 12px | 500 | 16px | `--text-primary` (tanpa panah menempel pada teks link lain — panah hanya di sini, sebagai ikon terpisah 12px) |

**Larangan ukuran:** tidak ada judul 28px, tidak ada angka KPI 32px. Judul terbesar di Beranda adalah sapaan 20px.

### 2.3 Spacing (skala 4px, ritme dominan 8/16)

| Token | Nilai | Pakai untuk |
|---|---|---|
| `--space-1` | 4px | Jarak mikro dalam tile (ikon–label) |
| `--space-2` | 8px | Gap antar-tile KPI/utility, gap ikon–teks dalam baris |
| `--space-3` | 12px | Padding dalam kartu kecil, gap judul–subtext |
| `--space-4` | 16px | Padding konten halaman (kiri/kanan), padding dalam kartu, gap antar-section |
| `--space-6` | 24px | Jarak sebelum bottom nav / akhir halaman saja |

### 2.4 Radius & shadow

| Token | Nilai | Pakai untuk |
|---|---|---|
| `--radius-card` | 12px | Kartu section, kartu KPI |
| `--radius-tile` | 10px | Tile utility, tile KPI dalam kartu |
| `--radius-btn` | 8px | Tombol quick action, tombol utama |
| `--radius-badge` | 6px | Badge status |
| `--radius-nav-fab` | 10px | Tombol tengah bottom nav |
| `--shadow-card` | `0 1px 3px rgba(0,0,0,0.05)` | Semua kartu (satu shadow saja, tanpa layer kedua) |
| `--shadow-none` | `none` | Tile di dalam kartu (tile tidak punya shadow sendiri — kartu induk yang membawa shadow; larangan card-in-card) |

### 2.5 Motion & fokus

- Transisi: `150ms ease`, hanya `opacity` dan `background-color` / `border-color`. **Tidak ada `transition: all`, tidak ada animasi `width/height/top/left`, tidak ada scale/translate pada hover.**
- Press state: `opacity: 0.7` pada `:active` (instant, tanpa delay).
- `:focus-visible`: `outline: 2px solid #111827; outline-offset: 2px`, muncul instan.
- `prefers-reduced-motion: reduce`: semua transisi dimatikan.
- Skeleton loading untuk nilai utility: blok abu `#EEF0F3` berdenyut opacity saja (bukan shimmer gradient).

---

## 3. Spesifikasi layout Beranda per section (mobile 390px)

Container: `max-width: 480px`, margin auto, padding kiri/kanan 16px. Di desktop konten tetap 480px di tengah — Beranda TIDAK melebar ke 1024px (dashboard operator, bukan landing).

Urutan section = urutan v0 persis (keputusan ini dipertahankan meski Qwen mengusulkan reorder — lihat §6 poin 3).

### 3.1 Header (tinggi 52px, sticky)

| Elemen | Ukuran |
|---|---|
| Bar tinggi 52px, latar `--bg-page` (bukan kartu), tanpa shadow | — |
| Logo: ikon kotak 28×28px `--accent-red-soft` + glyph putih? **Tidak** — ikon ESS 28×28px latar `--accent-red`, glyph putih 16px, radius 8px; teks "ESS" 15px/700 di sampingnya | 28px |
| Kanan: ikon cari 20px, avatar bulat 28px (inisial "AL", latar `#111827`, teks putih 11px/600) | 20px / 28px |
| Target sentuh ikon: min 44×44px area ketuk (padding, bukan ikon membesar) | 44px |

### 3.2 Sapaan (padding atas 8px, bawah 16px)

- Baris 1: "Selamat pagi, Alif" — 20px/600. Sapaan mengikuti jam WITA (pagi/siang/sore/malam). Nama dari sesi login, bukan hardcode "Alex" v0.
- Baris 2: "Berikut ringkasan plant hari ini." — 13px abu. **Tanpa tanggal di baris ini** — tanggal tampil di section jadwal (§3.7), bukan dobel.
- Tinggi blok total ±52px.

### 3.3 KPI 4 tile — PM / CM / WO (NANTI) — kartu putih, padding 12px, gap 8px

**Koreksi owner (mengikat):** 4 KPI ini untuk PM/CM/WO yang BELUM ada. Layout kompak dipertahankan, isi `—` + badge "Segera hadir", **tanpa angka palsu**.

| Elemen | Ukuran |
|---|---|
| Kartu pembungkus: putih, radius 12px, shadow card, padding 12px | — |
| Grid 2 kolom × 2 baris (mobile), gap 8px; desktop (≥480px) tetap 2×2 — TIDAK jadi 4 kolom, supaya tinggi blok tetap kompak | — |
| Tiap tile: latar `--bg-subtle`? **Tidak** — tile polos di dalam kartu (tanpa border, tanpa shadow sendiri), padding 8px, tinggi total ±76px | 76px |
| Ikon 16px di atas (PM: kalender, CM: kunci pas, WO: clipboard, Inspeksi: centang-lingkaran), warna abu `#6B7280` (bukan warna status — modul belum aktif) | 16px |
| Label: "PM Terjadwal" / "Corrective Maintenance" / "Work Order Aktif" / "Inspeksi Hari Ini" — 11px/500 abu | 11px |
| Angka: "—" (em dash) 18px/700 | 18px |
| Sublabel: badge "Segera hadir" 10px/600, teks `#E30613` di atas `--accent-red-soft`, radius 6px, padding 2px 6px | — |

**Risiko yang dicatat (bukan disembunyikan):** blok ini memakai ±180px tinggi layar untuk konten nol-nilai. Ini harga dari koreksi owner yang eksplisit; mitigasi: tinggi tile dikunci 76px (tidak boleh membesar), dan saat PM/CM/WO aktif, tile terisi angka nyata tanpa perubahan layout. Alternatif Qwen (hapus section, ganti CTA) DITOLAK — lihat §6 poin 2.

### 3.4 Beban Kerja Saya (kartu putih, padding 16px)

- Label section: "BEBAN KERJA SAYA" 11px/500 abu, tanpa letter-spacing (waiver Hallmark — lihat §5 baris 2).
- Judul: "Tugas aktif saya" 15px/600 + hitungan `(3)` abu di samping judul.
- Kanan atas: link "Lihat semua" 12px/500.
- Baris tugas (3 baris tampil, sisanya lewat "Lihat semua"): tinggi 56px, pemisah 1px `--border-subtle` antar-baris (baris terakhir tanpa pemisah).
- Tiap baris: ikon status 16px di kiri (bukan garis aksen sisi — lihat §5 baris 5), judul 13px/600, subtext "WO-1042 · Cooling Tower" 11px abu; kanan: badge status 10px/600 + chevron 14px abu.
- Badge: "Selesai" hijau, "Berjalan" biru, "Terlambat" merah (`#E30613` di atas soft-red).
- Footer kartu: link tengah "Lihat semua 5 tugas" 12px/500.
- **Empty state:** bila tidak ada tugas: ikon clipboard abu 24px + teks "Tidak ada tugas hari ini" 13px/500 + link "Buka daftar semua tugas" 12px. (Adopsi kritik Qwen §6 poin 5.)

### 3.5 Butuh Perhatian (kartu putih, padding 16px)

- Label: "BUTUH PERHATIAN" 11px/500 abu. Judul: "Alert kritis" 15px/600 + badge hitung merah `(2)`.
- Baris alert: tinggi 52px, ikon peringatan 16px amber/merah di kiri, judul 13px/600, subtext "Compressor C-101 · 12 mnt lalu" 11px abu, chevron kanan.
- Footer: "Lihat semua alert" 12px/500.
- **Empty state:** ikon centang-lingkaran hijau 24px + "Semua sistem stabil" 13px/500. (Adopsi Qwen; ikon SVG, bukan emoji.)

### 3.6 Konsumsi Live — Utility (kartu putih, padding 16px)

- Label: "KONSUMSI LIVE" 11px/500 abu. Judul: "Utility monitoring" 15px/600. Kanan atas: link "Detail" 12px/500.
- Grid 4 tile 2×2 (mobile), gap 8px. Tiap tile: padding 12px, radius 10px, latar `--bg-subtle`? **Tidak** — tile polos tanpa latar sendiri; ikon 16px berwarna lembut di atas, label 11px abu, nilai 16px/700 + satuan 11px abu di samping nilai, delta 11px/500 di bawah.
- **Isi 4 tile (tarif resmi dari ORS, terverifikasi 9 Des 2026 — BUKAN angka konsumsi palsu):**

| Tile | Label | Nilai tampil | Satuan | Keterangan |
|---|---|---|---|---|
| Listrik LWBP | "Listrik LWBP" | Rp1.035,78 | /kWh | Tarif LWBP |
| Listrik WBP | "Listrik WBP" | Rp1.553,67 | /kWh | Tarif WBP |
| Air | "Air · PDAM" | Rp20.000 | /m³ | Tarif PDAM |
| Gas | "Gas · LPG" | Rp19.279 | /kg | Tarif LPG |

- **Solar TIDAK ada di Beranda** — hanya di modul Utility (koreksi owner). Jangan tambahkan tile ke-5.
- Nilai konsumsi harian (kWh/m³/kg) tampil HANYA bila ada data manual hari ini; bila belum ada input, nilai menunjukkan "—" + sublabel "Belum ada input hari ini" (bukan 0 — 0 adalah data palsu).
- Bar target tipis di bawah grid: label "Target energi harian" 11px abu kiri + "68% dari 25.000 kWh" 11px/500 kanan; bar tinggi 4px, radius 2px, latar `#E5E7EB`, isi warna `#111827` (bukan hijau/merah — ini progres, bukan status). Bila belum ada data: bar kosong + teks "Belum ada data hari ini".
- **Error state:** bila data gagal dimuat: teks "Data belum tersedia." 13px + tombol kecil "Muat ulang" (tombol outline 8px radius, 12px/500, tinggi 32px). (Adopsi Qwen.)

### 3.7 Cost Sparepart Monitoring (kartu putih, padding 16px — di bawah Utility)

- Label: "BIAYA SPAREPART" 11px/500 abu. Judul: "Cost sparepart monitoring" 15px/600.
- Isi: 3 baris ringkas — "Bulan ini" nilai Rp (data nyata dari modul Sparepart, bila ada; bila belum ada: "—" + "Belum ada data"), "Item terbanyak dipakai" (nama item + jumlah), "Stok menipis" (jumlah item + link). Tiap baris 44px, pemisah 1px.
- Prinsip sama: tanpa data = "—", bukan angka inventasi.

### 3.8 7 Hari ke Depan — Jadwal PM (kartu putih, padding 16px)

- Label: "7 HARI KE DEPAN" 11px/500 abu. Judul: "Jadwal maintenance" 15px/600.
- Baris: tanggal besar tipis di kiri — angka 18px/300 + bulan 11px/500 di bawahnya, lebar kolom 36px; tengah: judul tugas 13px/600 + subtext "GB-12 · Produksi Line 2" 11px abu; kanan: badge "PM" 10px/600 hijau-soft.
- 2 baris tampil + link "Lihat semua jadwal".
- Bila modul PM belum aktif: kartu tetap tampil dengan 1 baris contoh? **Tidak** — tampilkan empty state: "Jadwal PM akan muncul di sini setelah modul PM aktif." 13px abu. Tanpa jadwal palsu.

### 3.9 Aksi Cepat (tanpa kartu pembungkus — langsung di latar halaman)

- Label: "AKSI CEPAT" 11px/500 abu.
- Grid 2 kolom, gap 8px. 4 tombol putih (bukan kartu bersarang): tinggi 44px, radius 8px, shadow card, ikon 16px + label 12px/500, rata kiri, ikon abu `#6B7280` kecuali tombol utama.
- Tombol: "Scan aset", "Lapor masalah", "Buat work order", "Minta sparepart".
- "Lapor masalah" adalah tombol utama: latar `#E30613`, teks putih, ikon putih (satu-satunya tombol merah penuh di Beranda — aksen, bukan dominan).

### 3.10 Bottom nav (tinggi 60px + safe-area, latar putih, border atas 1px `#E5E7EB`)

- 5 item: Beranda, Tugas Saya, (tombol tengah), Alert, Lainnya.
- Ikon 20px + label 10px/500. Aktif: `#111827`; non-aktif: `#9CA3AF`.
- Tombol tengah menonjol: kotak 44×44px, radius 10px, latar `#111827`, ikon grid putih 20px — menonjol lewat warna gelap, bukan lewat merah (merah disimpan untuk aksi utama "Lapor masalah").
- Badge angka di nav (mis. Alert) HANYA bila ada data nyata; tanpa data = tanpa badge (larangan nav badge kosong).
- Target sentuh tiap item min 44×44px.

---

## 4. Aturan global yang mengikat implementasi

1. **Satu font, satu kartu, satu shadow.** Tidak ada gradien dekoratif, tidak ada glassmorphism, tidak ada glow, tidak ada card-in-card (tile di dalam kartu tidak punya shadow/border sendiri).
2. **Tidak ada data palsu.** Setiap angka yang belum ada sumbernya tampil "—" + penjelasan ("Segera hadir" / "Belum ada input hari ini" / "Belum ada data"). Ini memenuhi Hallmark aturan 8 dan koreksi owner sekaligus.
3. **Merah `#E30613` hanya aksen:** badge teks, ikon status kritis, tombol "Lapor masalah", badge "Segera hadir". Tidak ada header merah, latar merah, atau kartu merah.
4. **Ikon:** SVG garis (Lucide-style), stroke 1.5–2px, satu gaya konsisten, ukuran 14/16/20px. **Tanpa emoji sebagai ikon** (termasuk di empty/error state — Qwen mengusulkan ⚠️/✅, ditolak di §6).
5. **Semua warna & font lewat token `:root`.** Tidak ada hex literal di luar blok token.
6. **Aksesibilitas:** target sentuh ≥44px, fokus-visible jelas, kontras ≥4,5:1 untuk teks kecil, status tidak hanya mengandalkan warna (selalu ada teks badge).

---

## 5. Pemetaan skill → aturan spesifik → keputusan → bukti

| # | Skill | Aturan spesifik (file:baris) | Keputusan di desain ini | Bukti cek |
|---|---|---|---|---|
| 1 | hallmark | Semua warna & font lewat token `:root`, tanpa literal di luar blok token — `custom-skills/hallmark/SKILL.md:20` | §2: seluruh warna/font didefinisikan sebagai token `--bg-*`, `--text-*`, `--space-*`; implementasi dilarang menulis hex di luar blok token | Cek di file ini §2.1–2.5; verifikasi di kode: `grep -n "#[0-9A-Fa-f]\{6\}"` di luar blok `:root` harus 0 |
| 2 | hallmark | Larang label kapital ter-tracking / small caps; label = body face, selangkah lebih kecil, sentence/lower case, tanpa tracking — `custom-skills/hallmark/SKILL.md:28` | **WAIVER tercatat:** label section v0 ("BEBAN KERJA SAYA") dipertahankan kapital karena mandat owner "ikuti v0 persis" + brief menang (impeccable, baris 8 di bawah). Mitigasi: 11px, weight 500, **tanpa letter-spacing**, warna abu — bobot visual minimal | §3.4–3.8 label 11px/500 tanpa tracking; waiver ini dicatat di sini, bukan disembunyikan |
| 3 | hallmark | Jangan invent metrik / testimoni / angka — `custom-skills/hallmark/SKILL.md:27` | KPI PM/CM/WO berisi "—" + "Segera hadir"; utility tanpa data tampil "—"; tarif utility hanya 4 angka resmi ORS 9 Des 2026 | §3.3, §3.6, §3.7 |
| 4 | hallmark | Jangan `transition: all`; jangan animasi `width/height/top/left` — `custom-skills/hallmark/SKILL.md:21` | Transisi hanya `150ms ease` untuk `opacity` + `background-color`/`border-color`; press state `opacity: 0.7` | §2.5 |
| 5 | hallmark | Setiap elemen interaktif punya `:focus-visible` instan — `custom-skills/hallmark/SKILL.md:25` | `:focus-visible` outline 2px `#111827` offset 2px di semua tombol, link, item nav | §2.5, §4 poin 6 |
| 6 | hallmark | Setiap animasi punya fallback `prefers-reduced-motion: reduce`; konten terlihat tanpa scripting — `custom-skills/hallmark/SKILL.md:26` | Semua transisi dimatikan di `prefers-reduced-motion`; skeleton hanya opacity | §2.5 |
| 7 | no-slop-ui | Larang eyebrow label `<small>SECTION</small>` di atas heading — `custom-skills/no-slop-ui/SKILL.md:83` | Label section v0 dipertahankan sebagai **bagian dari sistem v0** (bukan eyebrow dekoratif di atas hero — ini dashboard Operate, label adalah penanda section). Sama dengan waiver baris 2: dicatat, dimitigasi (11px, tanpa tracking, abu) | §3.4–3.8 |
| 8 | no-slop-ui | Larang KPI grid sebagai layout default dashboard — `custom-skills/no-slop-ui/SKILL.md:86` + `references/banned-patterns.md:87` | **WAIVER tercatat:** grid KPI dipertahankan karena koreksi owner eksplisit ("layout kompak dipertahankan"). Mitigasi: isi "—" + "Segera hadir" (bukan metrik palsu), tinggi tile dikunci 76px, tidak membesar | §3.3 |
| 9 | no-slop-ui | Kartu: radius 8–12px, border 1px halus, shadow maks `0 2px 8px rgba(0,0,0,0.08)`, tanpa glow — `custom-skills/no-slop-ui/SKILL.md:30` | Radius kartu 12px, shadow `0 1px 3px rgba(0,0,0,0.05)` (lebih halus dari batas maks, sesuai v0) | §2.4 |
| 10 | no-slop-ui | Larang transform/animasi hover, tombol pill di mana-mana, bayangan dramatis — `custom-skills/no-slop-ui/SKILL.md:88` (+ banned-patterns: tanpa scale saat hover) | Tanpa transform hover; tombol radius 8px (bukan pill); tanpa bayangan besar | §2.4–2.5, §3.9 |
| 11 | no-slop-ui | Larang status dot via `::before`; pakai badge/inline icon — `custom-skills/no-slop-ui/references/banned-patterns.md:31` | Status selalu badge teks 10px/600 (+ ikon SVG), tanpa dot pseudo-element | §3.4, §3.5, §3.8 |
| 12 | no-slop-ui | Larang nav badge tanpa data nyata — `custom-skills/no-slop-ui/SKILL.md` ("No nav badges unless they carry real data") | Badge angka di bottom nav hanya bila ada data nyata | §3.10 |
| 13 | impeccable | Mode Operate: scanability, konsistensi, ekspektasi native di atas ekspresi — `custom-skills/impeccable/SKILL.md:38` | Beranda dirancang sebagai Operate: tanpa hero, tanpa dekorasi, hierarki tugas → alert → konsumsi | §1, §3 |
| 14 | impeccable | "The brief wins" — brief yang dipatok menang atas peringatan pola — `custom-skills/impeccable/SKILL.md:28` | Dipakai sebagai dasar waiver baris 2 & 8: mandat owner "ikuti v0 persis" mengalahkan larangan label kapital & KPI grid dari skill | §5 baris 2, 8; §6 |
| 15 | impeccable (craft-floor) | Kontras body ≥4,5:1, teks besar ≥3:1; jangan abu di atas permukaan berwarna — `custom-skills/impeccable/reference/craft-floor.md:9` | `#6B7280` di putih 4,83:1; `#E30613` di putih 4,51:1; badge pakai teks berwarna di atas latar soft se-warna | §2.1 |
| 16 | impeccable (craft-floor) | Larang garis di satu sisi kotak rounded (one-sided border / aksen kiri) — `custom-skills/impeccable/reference/craft-floor.md:35` | Garis aksen kiri v0 pada baris tugas **dihapus**, diganti ikon status 16px + badge penuh | §3.4 (perubahan sadar dari v0, dicatat di §7) |
| 17 | impeccable (craft-floor) | Larang emoji/glyph Unicode sebagai sistem ikon — `custom-skills/impeccable/reference/craft-floor.md:40` | Semua ikon SVG garis Lucide-style; usulan emoji Qwen (⚠️/✅) ditolak | §4 poin 4; §6 poin 5 |
| 18 | agency-agents / UI Designer | Aksesibilitas WCAG AA minimum sebagai syarat default — `custom-skills/agency-agents/design/design-ui-designer.md:26` | Kontras ≥4,5:1, fokus-visible, target sentuh 44px | §2.1, §2.5, §4 poin 6 |
| 19 | agency-agents / UI Designer | Target sentuh min 44px — `custom-skills/agency-agents/design/design-ui-designer.md:321` | Ikon header/nav/quick action memakai area ketuk 44px (padding, bukan ikon membesar) | §3.1, §3.9, §3.10 |
| 20 | agency-agents / UX Architect | Mobile-first, mobile full width padding 16px — `custom-skills/agency-agents/design/design-ux-architect.md:196` | Base 390px, padding 16px, container max 480px | §3 |
| 21 | bahasa-indonesia | Prosa: mulai dari hasil/diagnosis, tanpa basa-basi; bedakan `di` vs `di-`; hindari `yang mana` — `custom-skills/bahasa-indonesia/references/core.md:119,111,81` | Seluruh copy UI Bahasa Indonesia lugas: "Tugas aktif saya", "Butuh Perhatian", "Tidak ada tugas hari ini", "Data belum tersedia." — tanpa kalke, tanpa "yang mana" | §3.2–3.9 (copy tercantum per section) |

---

## 6. Pemetaan contoh v0 → pola → keputusan

| # | Contoh v0 (screenshot) | Pola yang diekstrak | Keputusan di v0b |
|---|---|---|---|
| 1 | Latar `#F5F6F8`, kartu putih, shadow nyaris tak terlihat | "Tenang di atas ramai": satu latar, satu kartu, satu shadow | Token §2.1/§2.4; satu shadow `0 1px 3px rgba(0,0,0,0.05)` untuk semua kartu |
| 2 | Sapaan 20px + subtext 13px abu | Hierarki 2 baris: nama besar, konteks kecil | §3.2 — sapaan 20px/600 + subtext 13px; nama dari sesi login |
| 3 | 4 KPI 1 baris, ikon kecil + label 11px + angka 18px + sublabel 11px | Tile kompak 3 tingkat informasi dalam 76px | §3.3 — dipertahankan persis, isi "—" + "Segera hadir" |
| 4 | Label kapital abu + judul 15px di tiap section | Penanda section 2 baris: kategori kecil, judul sedang | §3.4–3.8 — dipertahankan; kapital tanpa tracking (waiver §5 baris 2) |
| 5 | Baris tugas: garis aksen warna kiri + badge kanan | Sinyal status di tepi baris | Diubah: garis aksen kiri → ikon status 16px + badge (craft-floor larang garis satu sisi; §5 baris 16). Fungsi sinyal dipertahankan, bentuknya diperbaiki |
| 6 | Utility 4 tile + bar target tipis 4px | Nilai besar + satuan kecil + progres tipis | §3.6 — 4 tile tarif resmi ORS; bar target 4px warna netral `#111827` |
| 7 | Baris tanggal: angka 18px tipis + bulan kecil + badge PM | Tanggal sebagai kolom angka, bukan teks panjang | §3.8 — angka 18px/300, bulan 11px, badge PM hijau |
| 8 | Quick actions 4 tombol 2 kolom, ikon kecil | Aksi sebagai tombol kecil yang mudah dipindai, bukan menu | §3.9 — 4 tombol 44px, radius 8px; "Lapor masalah" merah sebagai satu-satunya tombol utama |
| 9 | Bottom nav 5 item + tombol tengah gelap menonjol | Navigasi 5 titik + satu aksi tengah | §3.10 — tombol tengah gelap `#111827` (bukan merah; merah disimpan untuk aksi utama) |
| 10 | Satu layar memuat sapaan + KPI + 2 section awal | Kepadatan tanpa sesak: gap 16px, padding 16px, tanpa whitespace besar | §3 — gap antar-section 16px; larangan judul 28px & kartu raksasa |

---

## 7. Kritik otak kedua (Qwen-4-Max) + tindak lanjut

Kritik dijalankan via `~/workspace/custom-connectors/custom.griphub/bin/second_brain.py --model qwen-4-max` (12 Des 2026, ~1500 token). Ringkasan 5 poin + keputusan:

| # | Kritik Qwen | Keputusan | Alasan / tindak lanjut |
|---|---|---|---|
| 1 | Konflik skill salah prioritas: label kapital + KPI grid memang melanggar Hallmark; sarankan title case ("Your Workload") dan label KPI "PM/CM/WO/Inspeksi" + badge "Belum aktif" | **DITOLAK sebagian** | (a) Klaim faktual Qwen salah: screenshot v0 yang saya lihat langsung memakai label **kapital** ("YOUR WORKLOAD", "NEEDS ATTENTION") — bukan title case. Mengganti ke title case justru menyimpang dari mandat "ikuti v0 persis". (b) "Segera hadir" adalah wording koreksi owner — tidak diganti. Yang **diadopsi**: mitigasi waiver — kapital tanpa letter-spacing, 11px/500 abu (§5 baris 2). |
| 2 | 4 KPI "Segera hadir" di posisi atas membuang ±20% layar untuk konten nol-nilai; sarankan hapus section, ganti CTA "Aktifkan PM/CM/WO →" | **DITOLAK** | Koreksi owner eksplisit: "layout kompak dipertahankan, isi '—' + 'Segera hadir'". Menghapus section = melanggar koreksi owner. Mitigasi: tinggi tile dikunci 76px; saat modul aktif, tile terisi angka nyata tanpa perubahan layout (§3.3). Risiko dicatat terbuka di §3.3, bukan disembunyikan. |
| 3 | Urutan section terlalu panjang; sarankan Butuh Perhatian paling atas, hapus Cost Sparepart & 7 Hari dari Beranda | **DITOLAK untuk v0b, dicatat untuk v1** | Mandat "ikuti v0 persis" mencakup urutan v0 (Beban Kerja → Butuh Perhatian → Utility → 7 Hari → Aksi Cepat). Usulan reorder dicatat sebagai kandidat v1 — bila owner setuju, alert kritis aktif bisa menaikkan section Butuh Perhatian ke atas secara kondisional. |
| 4 | Token: shadow `0 1px 2px + 0 2px 8px` terlalu dalam; spacing 4/8/12/16/24 terlalu granular; sapaan 20px terlalu besar, sarankan 18px | **DITERIMA sebagian** | Shadow **diadopsi**: satu layer `0 1px 3px rgba(0,0,0,0.05)` sesuai v0 (§2.4). Spacing: skala 4/8/12/16/24 dipertahankan, tapi ritme dominan ditetapkan 8/16; 4px hanya mikro-gap, 12px hanya padding kartu kecil (§2.3). Sapaan 20px **dipertahankan** — sesuai mandat tugas ("judul ~20px") dan observasi v0; 18px dicatat sebagai alternatif bila owner menilai sapaan terlalu besar. |
| 5 | Tidak ada empty state & error state (tugas kosong, konsumsi gagal, alert kosong) | **DITERIMA** | Ditambahkan spesifikasi empty/error state di §3.4 (tugas kosong), §3.5 (alert kosong: "Semua sistem stabil"), §3.6 (konsumsi gagal + tombol "Muat ulang"), §3.8 (jadwal PM belum aktif). **Ditolak bagiannya:** usulan emoji ⚠️/✅ — diganti ikon SVG sesuai craft-floor (§5 baris 17). |

---

## 8. Yang TIDAK diputuskan di review ini (untuk Frontend / Hana)

1. **Data nyata vs "—":** review ini tidak menentukan endpoint/API. Frontend memakai data yang tersedia; bila kosong, tampilkan "—" sesuai §3 — jangan isi angka contoh seolah data nyata.
2. **Perilaku klik tiap baris/tombol:** navigasi tujuan tiap aksi cepat & baris tugas ditentukan implementasi (modul tujuan), bukan desain ini.
3. **Dark mode:** v0 adalah light-only. Dark mode tidak masuk v0b; UX Architect mewajibkan theme toggle secara default, tapi mandat "ikuti v0 persis" menang — dark mode dicatat sebagai backlog, bukan v0b.
4. **Verifikasi visual:** Frontend wajib menyerahkan screenshot 390px berdampingan dengan referensi v0 (side-by-side) + uji fungsi nyata (login + alur utama) sebelum Hana me-re-gate. Preview gambar bukan bukti desain.

---

## 9. Checklist gate untuk Hana (Reality Checker)

- [ ] Screenshot 390px Beranda berdampingan dengan `208280_0_m9nh.webp` — bandingkan per section §3.1–§3.10
- [ ] Tidak ada judul >20px; tidak ada kartu raksasa; gap antar-section 16px
- [ ] 4 KPI berisi "—" + "Segera hadir" (bukan angka contoh)
- [ ] Utility hanya 4 tile dengan tarif ORS; **tidak ada tile Solar di Beranda**
- [ ] Cost Sparepart Monitoring ada di bawah Utility
- [ ] Merah `#E30613` hanya di badge/ikon/tombol utama — cek tidak ada latar/header merah
- [ ] Copy Bahasa Indonesia; header "Operator · Plant Banjarmasin"
- [ ] Tidak ada garis aksen satu sisi di baris tugas (diganti ikon + badge)
- [ ] Kontras teks kecil ≥4,5:1; target sentuh ≥44px; `:focus-visible` ada
- [ ] Empty state tugas/alert & error state konsumsi terimplementasi
- [ ] Tidak ada hex literal di luar blok token `:root`
