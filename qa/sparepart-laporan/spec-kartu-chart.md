# Spesifikasi Kartu Biaya Sparepart — Ramping seperti Referensi

Status: spesifikasi tertulis untuk implementer. Dokumen ini tidak mengubah `main.go`.

Sumber yang dibaca:

- Skill: `~/workspace/custom-skills/diagram-design/SKILL.md` (+ `references/type-line.md`, `references/layout-budget.md`)
- Referensi owner: `workspace/user/files/209977_3_e246.png` — kartu "Sparepart Cost & Budget"
- Screenshot cacat: `workspace/user/files/Screenshot_2026-12-13-22-43-19-641_com.android.chrome_19_df2h.png`
- Kode: `workspace/goals/engineering-smart-system-build/ess-go/main.go` — HTML kartu baris 2505–2506, CSS `.costgrid` baris 2213–2219, render `renderCost` baris 4060–4148, token warna baris 1411–1412.

## 1. Diagnosis cacat saat ini

| # | Cacat | Bukti |
|---|---|---|
| 1 | Tren tidak konsisten dengan angka utama. Angka utama Rp9.595.424 (bulan berjalan), tren "Total Rp993.158" — dua total bersaing tanpa penjelasan periode. | Screenshot; kode: `actual` = APPROVED bulan berjalan (baris 4065–4066), tren = `last7Dates()` 7 hari terakhir (baris 4085). |
| 2 | Label periode tren justru disembunyikan CSS, jadi pembaca tidak tahu tren itu 7 hari. | `.cost-sparkcol .spark-label:first-child{display:none}` (baris 2349) menyembunyikan "Pengeluaran disetujui, 7 hari (…)" (baris 4111). |
| 3 | Ring 100% tidak bermakna saat anggaran belum diatur: persen = disetujui/(disetujui+menunggu), menunggu 0 → selalu 100%, terbaca seperti anggaran terpakai penuh padahal pill bilang "Anggaran belum diatur". | Baris 4073: `pct = hasBudget ? actual/budget : actual/total`. |
| 4 | Caption ring "disetujui dari total tercatat" terjepit kolom 60px dan membungkus 3 baris. | Screenshot; grid mobile `1fr 60px 1fr` (baris 2219), caption di dalam `.ringwrap` (baris 4138). |
| 5 | Encoding tren terlalu pintar sehingga butuh paragraf legenda: "Titik berongga = tanpa pengeluaran. Cincin emas = hari ini." | Baris 4116. |
| 6 | Sparkline lebar tetap 132px rata kiri; sisa lebar kartu kosong, tapi kartu tetap tinggi karena tren jadi baris penuh sendiri di mobile. | Baris 4113 (`width="132"`), `.cost-sparkcol{grid-column:1/-1}` (baris 2219). |
| 7 | Teks bertele-tele: ringkasan tren 3 statistik ("Total … · tertinggi … · 2 hari ada pengeluaran") + legenda 1 kalimat, untuk visual sekecil itu. | Baris 4112, 4116. |

Pola referensi owner yang diambil: satu kartu, angka utama besar + **satu** baris konteks di bawahnya ("of Rp 25.000.000 budget"), ring kecil dengan persen di tengah, angka kedua (sisa anggaran) + satu baris konteks, tren kecil tanpa legenda, pill status di kanan atas, "View Details" kecil. Referensi adalah gambar lebar 941px dengan 4 zona sejajar; di 390px empat zona sejajar membuat tiap zona <90px dan angka Rp membungkus, jadi zona ditumpuk dua kolom (lihat §2) — pola informasinya sama, geometrinya disesuaikan mobile. Warna teal referensi **tidak** ditiru; palet ESS terkunci navy `#00268C`/emas (baris 1411–1412).

## 2. Layout target (mobile 390px)

Tinggi kartu total **≤220px** pada 390px (screenshot cacat ≈299px bila diskalakan ke lebar 390). Padding kartu 16px, semua jarak kelipatan 4px.

```
┌─────────────────────────────────────────────────┐
│ [ikon] Biaya Sparepart        (Anggaran belum   │
│        Desember 2026           diatur)          │  header 36px, tetap seperti sekarang
│                                                 │
│ Pengeluaran disetujui     ◯ 56px                │
│ Rp9.595.424               —                     │  kolom kiri 1.35fr │ kolom kanan 1fr
│ bulan berjalan            anggaran              │  gap 16px
│                                                 │
│ Tren harian · 1–13 Des    Menunggu              │
│ ▂▅▁  ▇▃   ▂      (bar)    0 permintaan          │
│ 1 Des            hari ini tidak ada antrean     │
│                           Lihat detail ›        │
└─────────────────────────────────────────────────┘
```

- Body: `grid-template-columns: minmax(0,1.35fr) minmax(0,1fr); gap:16px; align-items:start`. Kolom tidak sama lebar (angka utama + tren butuh lebar lebih dari ring + angka kedua).
- Kolom kiri, urutan tetap: label (12px, `--muted`) → angka utama (20px, weight 750, tabular-nums, `--ink`) → **satu baris konteks** (12px, `--muted`, tidak membungkus; format pendek `rpShort` yang sudah ada baris 2999 bila menyebut nominal) → label tren (12px, weight 600) → bar tren tinggi 36px lebar penuh kolom → label sumbu-x (11px, `--muted`): tanggal awal rata kiri, "hari ini" rata kanan.
- Kolom kanan, urutan tetap: ring 56×56px rata kiri kolom + label satu kata di bawah ring (11px, `--muted`, rata tengah selebar ring) → garis hairline `1px var(--line)` dengan padding-top 8px → label angka kedua (12px, `--muted`) → angka kedua (16px, weight 700, tabular-nums) → satu baris konteks (12px, `--muted`) → tautan "Lihat detail ›" (12px, `--link`) rata kiri di bawahnya. Baris footer terpisah (`.costfoot`) dihapus; tautan naik ke kolom kanan.
- Header tidak berubah: ikon, "Biaya Sparepart", bulan, pill status kanan atas.
- Desktop (≥1024px): grid dua kolom yang sama, bar tren melebar mengikuti kolom; tidak ada layout empat zona terpisah. Lebar kartu di grid Beranda tidak berubah.

Anggaran tinggi: padding 16 + header 36 + gap 12 + body ±134 (kiri: label 16 + angka 25 + konteks 16 + gap 10 + label tren 16 + bar 36 + sumbu 14; kanan: ring 56 + label 14 + hairline/padding 9 + label 16 + angka 20 + konteks 16 + tautan 18) + padding 16 ≈ **214px**.

## 3. Isi per state (copy persis)

Variabel memakai definisi yang sudah ada, tidak diubah: `actual` = total APPROVED bulan berjalan, `pendMonth`/`pendAmt` = antrean bulan berjalan, `budgetAmt`, `total = actual + pendAmt`.

| State | Pill | Konteks kolom kiri (1 baris) | Ring tengah / label bawah | Angka kedua: label / nilai / konteks |
|---|---|---|---|---|
| A. Anggaran diatur, `actual ≤ budgetAmt` | `Dalam anggaran` | `dari anggaran {rpShort(budgetAmt)}` | `{pct}%` / `terpakai` | `Sisa anggaran` / `rp(budgetAmt−actual)` / antrean (lihat bawah) |
| B. Anggaran diatur, `actual > budgetAmt` | `Lewat anggaran` | `dari anggaran {rpShort(budgetAmt)}` | `{pct}%` (boleh >100) / `terpakai`, arc visual mentok 100%, warna `--danger` | `Kelebihan anggaran` / `rp(actual−budgetAmt)` / antrean. Jangan tampilkan sisa negatif. |
| C. Anggaran belum diatur, `pendAmt > 0` | `Anggaran belum diatur` | `dari total tercatat {rpShort(total)}` | `{pct}%` / `disetujui` | `Menunggu` / `{n} permintaan` / `rp(pendAmt)` |
| D. Anggaran belum diatur, antrean 0, `actual > 0` (state screenshot) | `Anggaran belum diatur` | `bulan berjalan` | `—` / `anggaran`, track kosong tanpa arc | `Menunggu` / `0 permintaan` / `tidak ada antrean` |
| E. `actual = 0`, antrean 0 | mengikuti A/D | `bulan berjalan` | A: `0%`/`terpakai`; D: `—`/`anggaran` | mengikuti A/D |

Aturan ring:

- Persen selalu punya basis yang terbaca dari label bawah ring + konteks kolom kiri: "74% terpakai, dari anggaran Rp25 jt" atau "82% disetujui, dari total tercatat Rp12,1 jt". Tidak ada persen tanpa basis.
- State D tidak menampilkan 100% trivial. Ring kosong `—` + label `anggaran` + pill "Anggaran belum diatur" adalah satu pernyataan jujur: basis anggaran tidak ada. Posisi ring tetap agar skeleton kartu tidak melompat antar-state.
- Arc: track `var(--line)`, arc `var(--chart-bar)` (navy), state B `var(--danger)`. Stroke 6px pada viewBox 72 yang sudah ada, ujung `round`, mulai dari atas (rotate −90°) seperti sekarang. Angka tengah 14px weight 700 `--ink`.
- Konteks antrean pada state A/B: `Menunggu {n} · {rpShort(pendAmt)}` bila ada antrean, `tidak ada antrean` bila kosong. Antrean tidak lagi jadi kolom sendiri bila anggaran diatur — sisa anggaran adalah angka kedua seperti referensi, antrean turun jadi konteksnya.

Contoh hasil untuk data screenshot (state D): angka utama `Rp9.595.424`, konteks `bulan berjalan`, ring `—`/`anggaran`, kanan `Menunggu`/`0 permintaan`/`tidak ada antrean`, tren `Tren harian · 1–13 Des` dengan bar yang jumlahnya Rp9.595.424.

## 4. Tren: konsisten dengan pengeluaran

- **Basis sama persis dengan angka utama**: pengeluaran APPROVED bulan berjalan, dipecah per hari. Bukan 7 hari terakhir.
- Rentang slot: tanggal 1 s.d. `endDay`, dengan `endDay = max(tanggal hari ini, tanggal terakhir pengeluaran disetujui bulan ini)`. Label tren: `Tren harian · 1–{endDay} {bulan singkat}` (mis. `Tren harian · 1–13 Des`). Label sumbu kanan: `hari ini` bila `endDay` = hari ini, selain itu tanggal akhir (`{endDay} Des`).
- **Invarian wajib: jumlah semua bar = `actual` (angka utama), persis sampai rupiah.** Tidak ada lagi total kedua yang bersaing. Karena itu teks "Total Rp…" pada tren dihapus — totalnya sudah jadi angka utama.
- Bentuk: bar vertikal per hari (pengeluaran harian adalah nilai diskrit per kategori hari, banyak hari nol; garis miring antar-hari mengarang nilai di antara dua hari dan memaksa legenda titik berongga/emas). Bar `var(--chart-bar)`, lebar slot fleksibel mengikuti lebar kolom, gap antar-bar ≥2px, radius atas 2px, baseline hairline `var(--line)`, skala-y mulai dari nol, tinggi maksimum = hari tertinggi dalam rentang.
- Hari tanpa pengeluaran = tidak ada bar (baseline saja). Tanpa legenda: ketiadaan bar terbaca sendiri.
- Bar hari ini = emas (`var(--gold)` isi + `var(--gold-ink)` stroke 1,5px, pola yang sama dengan chart utility baris 3729), dan dilabeli langsung oleh teks `hari ini` di sumbu kanan. Satu-satunya elemen aksen emas di kartu. Bila pengeluaran hari ini nol, tidak ada bar emas; label `hari ini` tetap menandai ujung rentang.
- Satu hari ada pengeluaran: tetap bar pada posisi tanggalnya (slot hari lain kosong), bukan teks khusus. Nol pengeluaran sebulan: bar + sumbu diganti satu baris `Belum ada pengeluaran bulan ini.` (12px, `--muted`), label tren tetap tampil.
- Tiap bar punya `<title>{tanggal}: {rp(nilai)}</title>`; SVG tren `role="img"` dengan `aria-label` yang menyebut rentang, total (= angka utama), dan nilai hari ini. Ring juga `role="img"` + `<title>` berisi kalimat basis lengkap dengan nominal persis (bukan `rpShort`), mis. "74 persen anggaran Desember 2026 terpakai, Rp18.500.000 dari Rp25.000.000" / "Anggaran Desember 2026 belum diatur" pada state D.

## 5. Teks yang dihapus (tidak boleh kembali)

1. `Total Rp… · tertinggi Rp… (…) · N hari ada pengeluaran` — statistik detail, tempatnya halaman detail.
2. `Titik berongga = tanpa pengeluaran. Cincin emas = hari ini.` — legenda; encoding-nya yang diganti, bukan dijelaskan.
3. Caption ring multi-baris `disetujui dari total tercatat` di kolom sempit — basis pindah ke konteks kolom kiri satu baris + label ring satu kata.
4. Label tersembunyi `Pengeluaran disetujui, 7 hari (…)` beserta CSS `display:none`-nya (baris 2349) — tidak ada label yang dirender lalu disembunyikan.
5. Baris footer `.costfoot` tersendiri — "Lihat detail" naik ke kolom kanan.
6. Label `Menunggu persetujuan` dua baris — menjadi `Menunggu` + nilai `N permintaan`.

Total inventaris teks kartu: header 2 + pill 1 + kiri 3 + label tren 1 + sumbu 2 + ring 2 + kanan 4 = 15 elemen teks pendek, masing-masing satu baris pada 390px.

## 6. Warna dan tipografi

- Skin = token ESS yang sudah ada (`--primary`/`--chart-bar` `#00268C`, `--gold` `#E9B44C`, `--ink`, `--muted`, `--line`, `--danger`), bukan teal referensi dan bukan palet default skill diagram-design. Merah hanya untuk state lewat anggaran.
- Font tetap ESS (Inter/Space Grotesk); angka tabular-nums. Tidak ada font baru, tidak ada mono untuk label.
- Kartu tetap shell ESS yang ada (radius, bayangan kartu Beranda tidak diubah oleh spec ini); elemen chart di dalam kartu tanpa bayangan, pemisah hanya hairline.

## 7. Pemetaan skill diagram-design → aturan → keputusan → bukti

| Skill | Aturan spesifik (kutipan) | Keputusan pada kartu ini | Bukti yang bisa dicek |
|---|---|---|---|
| diagram-design §1 | "The highest-quality move is usually deletion." "Target density: 4/10." "The schematic isn't done when everything is added. It's done when nothing can be removed." | Hapus ringkasan tren 3 statistik, legenda, caption ring 3 baris, footer terpisah, kolom antrean tersendiri saat anggaran diatur (§5). | Inventaris teks 15 elemen satu baris (§5); tinggi ≤220px (§8 butir 1). |
| diagram-design §2 | "Before drawing, ask: Would the reader learn more from this than from a well-written paragraph? If no, don't draw." + "One-shape diagrams → just write the sentence." | Tren kosong tidak digambar sebagai chart hampa; diganti satu kalimat "Belum ada pengeluaran bulan ini." Ring 100% trivial (state D) tidak digambar sebagai arc penuh. | §3 state D/E; §4 butir tren kosong. |
| diagram-design §3 (panduan tipe) | Bar chart untuk "Quantitative comparison across categories"; line chart untuk "Continuous trends over time"; "Always load the chosen type reference linked in the guide before drawing." (`type-line.md` dibaca.) | Pengeluaran per hari = kategori hari diskrit → bar harian, bukan garis sparkline yang menginterpolasi antar-hari. | §4; invarian jumlah bar = angka utama (§8 butir 2). |
| type-line.md | "Y-axis that doesn't include zero when the absolute magnitude matters" adalah anti-pattern; area fill "for the focal series only when the area meaning is important". | Skala bar mulai nol, tanpa area fill, tanpa gridline; baseline hairline saja. | §4 butir bentuk bar. |
| diagram-design §4 | Anti-pattern: "Legend floating inside the diagram area", aksen pada setiap node penting, "Shadow on any element". | Legenda dihapus total (label langsung `hari ini` di sumbu); emas hanya bar hari ini; elemen chart tanpa bayangan. | §4, §5 butir 2, §6. |
| diagram-design §5 | "Focal rule: `accent` goes on 1–2 elements max. Everything else is `ink` / `muted` / `soft`." | Satu aksen emas (bar hari ini); ring dan bar lain navy `--chart-bar`; teks label/konteks `--muted`, angka `--ink`. Merah hanya state lewat anggaran. | §3 aturan ring, §4, §6. |
| diagram-design §7 + layout-budget | Geometri struktural pada grid 4px; budget kompleksitas per diagram (maks 2 annotation callouts, maks 2 elemen aksen). | Padding/gap/tinggi kelipatan 4px; nol callout anotasi; satu elemen aksen. | §2 anggaran tinggi. |
| diagram-design §8 + layout-budget Summary Card | "Don't use 3 identical generic cards. Vary the treatment: column widths such as `1.1fr 1fr 0.9fr`", hairline border, "No `box-shadow`" pada elemen kartu ringkasan. | Dua kolom tak sama lebar `1.35fr / 1fr`; pemisah ring–angka kedua hairline; tanpa bayangan tambahan di dalam kartu. | §2 layout. |
| diagram-design §9 (taste gate) | Remove test: "Can I remove any label? (Does color or shape already signal it?)"; "Legend covers every type used — and nothing extra?" | Setiap label lolos uji hapus: label ring satu kata + konteks satu baris adalah basis persen (tidak bisa dihapus tanpa membuat persen ambigu); legenda nol karena encoding terbaca langsung. | §3 aturan ring, §5. |
| diagram-design §0 + §5 | Style-guide gate: jangan kirim skin default ke proyek ber-brand; design system skinnable lewat token semantik (`ink`, `muted`, `accent`, `rule`). | Token semantik dipetakan ke token ESS yang terkunci, bukan coral/paper default skill dan bukan teal referensi; font ESS dipertahankan. | §6. |
| diagram-design §12 | Accessible SVG: `role="img"`, `<title>` anak pertama, `<desc>`/label satu kalimat tentang isi, bukan geometri. | Ring dan tren `role="img"` + `<title>`/aria-label berisi basis, rentang, dan total persis. | §4 butir terakhir. |

## 8. Kriteria penerimaan (QA)

1. Screenshot 390px dan 360px, state D dengan data screenshot: tinggi kartu ≤220px (390px) / ≤236px (360px), tidak ada teks membungkus dua baris selain yang diizinkan, tidak ada overflow horizontal, pill tidak menimpa judul.
2. Invarian tren: jumlah nilai bar = angka utama persis, diuji pada data state D (Rp9.595.424, bukan Rp993.158) dan satu dataset dengan pengeluaran di hari ini.
3. Ring per state A–E sesuai tabel §3; khusus: tidak ada tampilan "100%" saat anggaran belum diatur dan antrean kosong; state B persen >100 tampil apa adanya dengan arc mentok.
4. Teks terlarang §5 tidak muncul di DOM (termasuk label tersembunyi `display:none`).
5. Konteks tiap angka tepat satu baris pada 390px, termasuk nominal besar (uji `Rp123.456.789` dan anggaran `Rp999.999.999` — angka boleh mengecil lewat kelas `padat` yang ada, tidak terpotong, konteks tetap satu baris dengan `rpShort`).
6. Tren: hari nol tanpa bar, bar hari ini emas + label `hari ini`, rentang label sesuai `endDay`, state kosong satu kalimat, `<title>` per bar benar.
7. Aksesibilitas: aria-label ring dan tren menyebut basis + nominal persis; kontras label `--muted` di atas `--card` tetap seperti token ESS saat ini; tautan "Lihat detail" tetap menuju `sparepart-riwayat` dan target sentuh ≥44px tingginya (padding vertikal pada tautan, tanpa menambah tinggi visual kartu di luar anggaran §2 — serap dari gap kolom kanan).
8. Dark mode: ring track, bar, baseline, dan hairline memakai token (`--line`, `--chart-bar`, `--gold`) sehingga ikut tema; tidak ada hex baru di markup chart.

Di luar scope spec ini: definisi data `actual`/`pendMonth`/anggaran, halaman detail/riwayat, pengaturan anggaran, dan shell kartu Beranda. Implementasi menyentuh `renderCost` + CSS `.cost*` di `main.go` saja.
