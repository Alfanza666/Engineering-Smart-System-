# Spec Diagram/Chart ESS — Perbaikan 90

Role: GRAFIK ESS (Data Visualization Engineer). Tanggal: 13 Des 2026.
Scope: tren utility Monitoring, sparkline Biaya Sparepart (Beranda), grafik
Biaya Utility 14 hari di Laporan. Spec saja — `main.go` tidak diedit di tugas ini.

## 0. Status skill diagram-design (terhalang install)

- Repo `cathrynlavery/diagram-design` berhasil di-clone untuk inspeksi ke
  `/tmp/diagram-design-inspect` dan dibaca sebagai teks biasa.
  - Nama: `diagram-design`, versi metadata `2.6`, lisensi MIT
    (Copyright (c) 2025 Cathryn Lavery).
  - Deskripsi (ringkas): membuat diagram branded 54 tipe visual
    (architecture, flowchart, bar, line, heatmap, Sankey, dll.) sebagai
    HTML/SVG/PNG, termasuk import .drawio/Mermaid/.excalidraw/PlantUML.
  - Aturan khas: **"The highest-quality move is usually deletion"** —
    densitas target 4/10, aksen/focal hanya 1–2 elemen per diagram;
    aksen di 5 elemen menghapus sinyalnya (SKILL.md §1, §5 focal rule).
  - Isi skill bukan markdown saja: `skills/diagram-design/scripts/` berisi
    13 file Python (antara lain `self_check.py`, `verify_geometry.py`,
    `export_png.py`, `mcp_server.py`, `report_issue.py`), dan root repo
    berisi jauh lebih banyak script build/verify/test.
- **Install TIDAK dilakukan.** Hasil clone gagal pemeriksaan risiko eksekusi
  sistem: kontennya dapat menjalankan kode pada pemrosesan biasa, jadi
  menyalin/memindahkannya ke `~/workspace/custom-skills/diagram-design`
  dilarang tanpa persetujuan eksplisit owner untuk melanjutkan meski begitu.
  Karena itu tidak ada `SOURCE.txt`, dan skill ini **belum termuat** di katalog
  custom-skills. Aturan diagram-design di spec ini dikutip dari teks yang
  dibaca saat inspeksi, bukan dari skill terinstall, dan tidak ada script
  repo yang dijalankan.
- Keputusan yang dibutuhkan owner: setujui install apa adanya (termasuk
  script Python-nya), atau install subset teks saja (SKILL.md + references,
  tanpa scripts/assets), atau lewati. Rekomendasi role ini: subset teks saja —
  ESS tidak butuh exporter/MCP diagram, dan aturan desainnya ada di markdown.

Sumber lain yang benar-benar dibaca:

- Role agency-agents: `engineering/engineering-data-visualization-engineer.md`
  (Data Visualization Engineer).
- Skill `chart-designer` (`~/workspace/custom-skills/chart-designer/SKILL.md`).
- Skill `d3-viz` (`~/workspace/custom-skills/d3-viz/SKILL.md` +
  `references/colour-schemes.md`).
- Kode chart ESS saat ini di `ess-go/main.go`: token `:root` baris 1408–1445,
  `barChart` 3634, `trendChart` 3666, sparkline Biaya Sparepart ±3995–4022,
  pemanggilan Laporan `ovChart` ±4125, tooltip `[data-tip]` ±5566–5588,
  `applyTheme` ±5378.

## 1. Aturan terkunci untuk semua chart ESS

| Skill/role → aturan spesifik | Keputusan chart ESS | Bukti yang harus terlihat |
|---|---|---|
| Data Viz Engineer #1: pertanyaan memilih chart, bukan estetika; tren waktu → line, perbandingan kategori/waktu diskret → bar | Tren meter tetap **line** (arah + laju), biaya harian Laporan tetap **bar** (besar per hari dibandingkan), sparkline tetap **line mini** (bentuk 7 hari). Tidak ada donut/pie/radar baru. | Screenshot 390px: tiga chart mempertahankan tipe di atas; tidak ada chart dekoratif baru. |
| diagram-design §1/§5: deletion, densitas 4/10, focal/accent maks 1–2 elemen | Emas `--gold` hanya untuk **satu** titik/bar focal (hari ini / tercatat terakhir). Merah `--danger` hanya garis batas. Sisanya navy `--chart-bar`, muted, hairline. Label nilai hanya titik terakhir + tertinggi. | Di tiap chart hanya 1 elemen emas; hitung di screenshot. Label nilai ≤2 per chart. |
| Data Viz Engineer #3 + chart-designer "start y-axis at zero for bar" + diagram-design type-bar/type-line anti-pattern truncated axis | Semua skala nilai mulai **0**. Headroom hanya di atas (domain dibulatkan ke atas), tidak pernah memotong bawah. | Label sumbu terbawah `0`; bar menyentuh baseline; garis tren tidak "melayang" di atas sumbu tanpa konteks nol. |
| diagram-design type-line: "Connecting discontinuous data segments without a visual gap" = anti-pattern; "polyline is honest", jangan spline untuk data sampled | Segmen lurus antar titik (tanpa smoothing/bezier). Hari belum diisi = **putus garis**, tidak diinterpolasi, tidak digambar sebagai nilai 0. | Fixture ada hari kosong di tengah: garis benar-benar terputus di hari itu; tidak ada kurva melengkung melewati titik. |
| Data Viz Engineer #5: warna tidak boleh jadi satu-satunya pembawa makna; harus selamat colorblind + grayscale | Hari ini = emas **+** outline `--gold-ink` lebih tebal **+** label teks ("hari ini"/tanggal tebal). Batas = merah **+** label "Batas …". Rata-rata = putus-putus **+** label. Belum diisi = bentuk/label, bukan sekadar warna pudar. | Screenshot grayscale/print: hari ini, batas, rata-rata, hari kosong tetap bisa dibedakan tanpa warna. |
| diagram-design §4: "Hidden-by-default disclosure" = anti-pattern; frame tanpa interaksi harus memuat semua fakta | Fakta utama (total, tertinggi, rata-rata, jumlah hari tercatat/kosong, rentang) wajib ada sebagai teks terlihat (judul/caption/label), bukan hanya tooltip/hover/`aria-label`. Tooltip hanya detail per titik. | Screenshot tanpa hover sudah menjawab: berapa, kapan tertinggi, berapa hari kosong. |
| chart-designer: data-ink ratio, hapus gridline tak perlu, ≤7 warna, label sumbu + satuan, presisi secukupnya | Gridline horizontal maks 4, hairline `--line`, tanpa grid vertikal, tanpa legend terpisah bila caption sudah menjelaskan (legend = caption 1 baris). Satuan ditulis di judul/caption dan label titik terakhir. | Maks 4 gridline; tidak ada kotak legend melayang di area plot (diagram-design §4). |
| d3-viz: SVG untuk mark sedikit, `role="img"` + `<title>`/`<desc>`, responsive via container/ResizeObserver; pola B = hitung skala sendiri, render deklaratif | Tetap SVG inline buatan sendiri (≤30 mark/chart). **Tidak** menambah D3/ECharts/Chart.js/CDN ke ESS single-file. Skala linear manual seperti sekarang, tapi tick "nice". | Tidak ada dependensi baru di `main.go`; chart tetap render offline; DOM SVG berisi `<title>`+`<desc>`. |
| ESS terkunci (owner): palet `#00268C`/emas, merah hanya tren naik/kritis, data tidak dikarang, Utility tanpa dimensi Shift | Token chart hanya dari `:root` ESS (`--chart-bar`, `--gold`, `--gold-ink`, `--muted`, `--line`, `--danger`). Palet kategori chart-designer/d3 (Category10 dll.) **tidak** dipakai — chart ESS satu seri, tidak butuh palet kategori. | Grep diff: tidak ada hex warna chart baru di luar token; tidak ada data contoh masuk produksi. |

## 2. Audit singkat kondisi sekarang (yang diperbaiki spec ini)

Sudah benar dan **dipertahankan**: baseline nol di `barChart`/`trendChart`;
garis tren putus saat hari kosong (`flush()` di `trendChart`); emas satu titik;
caption + `aria-label` kaya (rentang, tercatat x dari y hari, rata-rata,
tertinggi); empty state 0/1 hari berupa kalimat, bukan chart kosong;
`chartWidth()` membuat ukuran teks SVG nyata di mobile.

Cacat yang harus diperbaiki:

1. **Hari kosong tren digambar sebagai lingkaran putus-putus di baseline**
   (`cy=base`) — terbaca sebagai pemakaian 0, padahal belum diisi.
   Caption bilang "garis putus", padahal yang ada celah + lingkaran di nol.
2. **Hari kosong Laporan digambar kotak putus-putus setinggi 14px** —
   terbaca sebagai bar kecil bernilai, bukan ketiadaan data.
3. **Sparkline: hari ini selalu emas solid**, termasuk bila pengeluaran hari
   ini 0 — bertabrakan dengan encoding "titik berongga = tanpa pengeluaran".
   Segmen putus-putus ke hari bernilai 0 menyiratkan data hilang, padahal
   0 pengeluaran disetujui adalah nilai yang diketahui. Total 7 hari dan
   nilai tertinggi hanya ada di `aria-label`/tooltip, tidak terlihat.
   Label rentang diulang dua kali (judul + kalimat bawah).
4. **Label rata-rata/batas tanpa mask** menimpa garis/bar di belakangnya
   (diagram-design: label wajib mask opaque + gap dari stroke).
   Rata-rata (dash `6 4` muted) vs batas (dash `5 4` merah) nyaris hanya
   dibedakan warna.
5. **Tick sumbu tidak "nice"**: grid di 0 / ½max / max dari domain
   `max×1,12`, sehingga label atas bukan angka bulat dan tidak ada satuan
   di sumbu tren.
6. **Akses keyboard tidak konsisten**: bar Laporan 14× `tabindex="0"`
   (14 tab stop), titik tren dan sparkline tidak bisa difokus sama sekali;
   tooltip hanya hover/klik.
7. **Tema gelap & resize tidak me-render ulang chart Monitoring/Laporan**:
   `applyTheme()` hanya `renderBeranda()`, jadi SVG tren/`ovChart` yang
   sudah tergambar mempertahankan hex tema lama. Tidak ada handler resize —
   rotasi/resize membuat teks SVG ikut terskala dari `viewBox` lama.
8. **Bar `rx="7"` di semua sudut**: sudut bawah membulat, kontak bar dengan
   baseline ambigu dan panjang bar (encoding utama) terlihat terpotong.

## 3. Spec A — Tren utility Monitoring (`trendChart`, 7/14/30 hari)

Pertanyaan yang dijawab: "Pemakaian meter ini naik/turun, seberapa jauh dari
rata-rata dan batas, dan hari apa saja yang belum diisi?"

| Aturan skill spesifik | Keputusan | Bukti terlihat |
|---|---|---|
| type-line: titik 4–12 ideal, lebih dari itu agregasi; ESS butuh 30 hari harian | 7/14 hari: titik di semua hari tercatat. 30 hari: garis tetap harian, titik hanya di terakhir + tertinggi (mengurangi mush, data tidak diagregasi diam-diam). | Screenshot 30 hari: garis utuh, hanya 2 titik menonjol; caption tetap menyebut tercatat x dari 30 hari. |
| type-line anti-pattern: gap untuk data diskontinu; Data Viz #3 baseline jujur | Hari kosong: garis putus, **tanpa marker di dalam plot**. Penanda pindah ke label tanggal: teks muted + garis bawah putus-putus di bawah label, dan caption menyebut tanggal kosong bila ≤3 hari ("Belum diisi: 9, 11 Des") atau jumlahnya bila lebih. | Fixture kosong di tengah: tidak ada lingkaran di baseline; label tanggal hari kosong bergaris bawah putus; caption menyebutnya. |
| Focal rule diagram-design (1 aksen) + type-line vertex dots focal | Titik tercatat terakhir emas `r=5` outline `--gold-ink` 2px + label nilai+satuan. Tertinggi (bila bukan terakhir) titik navy berongga + label nilai. Titik lain `r=3,5` isi `--card` outline navy 2px (7/14 hari saja). | Satu titik emas; maks 2 label nilai; label tidak bertabrakan (bila terakhir = tertinggi, satu label). |
| chart-designer: label sumbu + satuan, presisi cukup; type-line gridline 4–6 faint | Domain `0..niceCeil(max(nilai,batas)×1,1)`, 4 tick bulat (mis. 0/500/1.000/1.500), label 11px muted tabular, satuan di judul kartu ("Tren 7 hari, Listrik LWBP (kWh)") dan di label titik terakhir. | Label sumbu angka bulat; satuan terbaca tanpa membuka caption. |
| diagram-design label mask + gap; Data Viz #5 bukan warna saja | Rata-rata: garis putus `6 4` muted 1,5px, label di kiri **di atas** garis dengan mask `--card`. Batas: garis **solid** 1,25px `--danger`, label "Batas …" di kanan di atas garis dengan mask. Bila keduanya berimpit (<14px), label rata-rata digeser ke bawah garisnya. | Label rata-rata/batas terbaca di atas bar/garis apa pun; dalam grayscale keduanya beda pola (putus vs solid) + teks. |
| type-line area fill opsional 0,08 hanya focal, area harus bermakna | Isi area di bawah garis per segmen kontinu, navy opacity 0,08, putus mengikuti celah hari kosong. Tanpa gradien. (P1 — boleh dilepas bila terlihat kotor di 390px.) | Area tidak menyeberangi hari kosong; tidak ada gradien/glow. |
| d3-viz accessibility: keyboard + ringkasan screen reader | Satu tab stop per chart (roving tabindex di titik), ←/→ pindah titik, tooltip + focus ring (outline ink 2px) mengikuti; `aria-label` ringkasan dipertahankan, tambah `<desc>`. | Tab sekali masuk chart, panah memindahkan fokus titik demi titik, tooltip terbaca; tidak ada 7–30 tab stop. |
| d3-viz responsive (ResizeObserver) | Render ulang tren saat lebar kontainer berubah >24px (debounce) dan saat tema berubah, mempertahankan meter + rentang terpilih. | Rotasi/resize 390→768 dan toggle gelap: teks chart tetap 11–12px nyata, warna mengikuti tema, meter/rentang tidak reset. |

Geometri dipertahankan: `H=196, base=152, top=30`, kiri 44 (<380px) / 56,
kanan 14, stroke garis 2,5px round join. Label tanggal: 7 hari semua hari
(`Sen 8`), 14 hari tiap 2 hari, 30 hari tiap 5 hari + hari terakhir, dengan
aturan jarak minimum 36px — label terakhir menang, label sebelumnya yang
terlalu dekat dibuang (memperbaiki langkah label tak rata sekarang).

Empty state dipertahankan apa adanya (0 hari / 1 hari = kalimat berisi
tanggal, nilai, satuan, rentang) — sesuai diagram-design §2: satu titik
bukan chart, tulis kalimatnya.

## 4. Spec B — Sparkline Biaya Sparepart (Beranda, 7 hari)

Pertanyaan yang dijawab: "Pengeluaran disetujui minggu ini bentuknya bagaimana,
totalnya berapa, puncaknya kapan?" Sparkline adalah ringkasan, bukan alat baca
nilai presisi — nilai presisi wajib jadi teks di sampingnya.

| Aturan skill spesifik | Keputusan | Bukti terlihat |
|---|---|---|
| chart-designer: sparkline = tren ringkas; diagram-design §4 fakta tidak boleh hover-only | Teks terlihat wajib: judul "Pengeluaran disetujui, 7 hari (rentang)", lalu satu baris ringkas "Total Rp… · tertinggi Rp… (tgl) · x hari ada pengeluaran". Kalimat penjelasan titik berongga dipersingkat, rentang tidak diulang. | Tanpa hover/aria, total + puncak + jumlah hari terbaca di kartu. |
| Data Viz #5 encoding tidak bertabrakan; focal 1 elemen | Hari bernilai >0: titik navy solid. Hari 0: titik berongga (isi `--card`, outline navy). Hari ini: cincin emas lebih besar (`r=4`) outline `--gold-ink` — **tetap berongga bila nilainya 0**, solid emas bila >0. Dua encoding (hari ini vs nol) tidak saling menimpa. | Fixture hari ini = 0: titik terakhir cincin emas berongga di baseline, bukan bola emas solid. |
| type-line: dashed = opsional/hilang, bukan nilai nol yang diketahui | Segmen antar hari **solid** semua (0 pengeluaran disetujui adalah nilai diketahui, garis turun ke baseline adalah kebenaran). Putus-putus di sparkline dihapus. | Garis menyentuh baseline di hari 0 dengan segmen solid; tidak ada dash. |
| Data Viz #3 baseline; chart-designer data-ink | Tambah hairline baseline `--line` 1px di y nilai 0; skala `0..max` dengan headroom atas 2px. Ukuran naik dari 120×20 ke **132×28** agar bentuk terbaca di 390px tanpa mendominasi kartu. | Baseline terlihat; titik 0 duduk di baseline; sparkline tidak lagi gepeng 20px. |
| d3-viz accessibility | Sparkline tidak interaktif (bukan tab stop); `role="img"` + `aria-label` ringkasan dipertahankan dan kini sama isinya dengan teks terlihat. Detail per hari lewat tautan "Lihat detail" yang sudah ada. | Tab melewati sparkline; screen reader mendapat total/puncak/hari kosong yang sama dengan yang terlihat. |

Empty state 0 hari / 1 hari dipertahankan sebagai kalimat (tanggal + nilai),
tanpa garis datar palsu.

## 5. Spec C — Grafik Laporan: Biaya utility 14 hari (`ovChart`/`barChart`)

Pertanyaan yang dijawab: "Biaya utility per hari dua minggu ini bagaimana,
hari ini dibanding rata-rata dan hari termahal, dan hari apa yang belum diisi?"
Tabel per meter di atasnya (`ovMeters`) tetap jadi tempat angka presisi;
chart tidak menduplikasi tabel.

| Aturan skill spesifik | Keputusan | Bukti terlihat |
|---|---|---|
| type-bar: bar ≥50% pitch, maks 1 bar focal, tanpa truncated axis, tanpa 3D/shadow | 14 bar dipertahankan (hari adalah kategori waktu yang memang dibandingkan; pengelompokan mingguan akan menyembunyikan hari kosong). Lebar bar 62% pitch (sekarang), navy `--chart-bar`, hari ini emas outline `--gold-ink` 1,5px + label tanggal tebal + kata "hari ini" di caption. | Satu bar emas; gap antar bar lebih sempit dari bar; semua bar mulai di baseline yang sama. |
| Data Viz #2/#3: panjang adalah encoding; sudut bawah membulat merusaknya | Radius hanya sudut atas 4px (path), sudut bawah siku menyentuh baseline. Bar bernilai sangat kecil tetap min. tinggi 2px **dan** label/tooltip menyebut nilai aslinya. | Zoom screenshot: dasar bar rata di baseline; tidak ada bar "melayang" karena radius. |
| Kejujuran ketiadaan data (type-line gap rule diterapkan ke bar) | Hari belum diisi: **tanpa bar**. Penanda = tanda "—" muted di atas baseline + label tanggal muted bergaris bawah putus-putus (sama seperti tren). Kotak putus-putus 14px dihapus. Area ketuk/fokus tetap selebar slot (rect transparan). | Hari kosong terlihat kosong, bukan bar kecil; tooltip/fokus tetap bisa menjangkaunya dan berkata "belum diisi". |
| chart-designer: tick bulat, label secukupnya; diagram-design mask label | 4 tick rupiah bulat (`Rp0/Rp500rb/Rp1jt/…` via `rpShort` di atas domain nice), label nilai hanya hari ini + tertinggi, label rata-rata dengan mask `--card` di ujung kanan di atas garis putus muted. | Label sumbu bulat; label rata-rata tidak tertimpa bar; maks 2 label nilai. |
| chart-designer: label logis, tidak miring >45° (type-bar anti-pattern) | Label x = angka tanggal tiap 2 hari (mis. `1 3 5 … 13`) + hari ini tebal; bulan+rentang lengkap di caption. Tidak ada label miring/vertikal. | Di 390px label tanggal tidak bertabrakan dan tidak miring; rentang penuh terbaca di caption. |
| d3-viz keyboard/a11y; diagram-design print/static frame | Roving tabindex seperti tren (1 tab stop, ←/→ antar hari). Cetak: paksa token terang, caption ikut tercetak, hari ini dikenali dari outline tebal + label, bukan emas saja. | Tab sekali; panah berpindah bar; hasil cetak/grayscale tetap membedakan hari ini, rata-rata, hari kosong. |
| diagram-design §1 deletion + §2 "tabel yang sama baiknya → tabel" | **Tidak menambah chart baru di Laporan** (mis. dumbbell biaya per meter bulan ini vs bulan lalu) selama tabel `ovMeters` ada — itu duplikasi. Dumbbell hanya bila owner meminta perbandingan visual, dan saat itu ia **menggantikan** tabel, dengan aturan type-bar dumbbell: satu skala bersama mulai 0, kedua ujung berlabel nilai, titik hollow vs solid (bukan hue saja), urutan baris dinyatakan. | Laporan tidak bertambah chart; keputusan ini tercatat, bukan kelupaan. |

## 6. Token & tipografi chart (semua chart)

- Warna hanya token ESS: seri `--chart-bar`, focal `--gold` + outline
  `--gold-ink`, teks `--ink`, label sumbu/caption `--muted`, grid/baseline
  `--line`, batas `--danger`, mask label `--card`. Tema gelap memakai token
  gelap yang sama (chart di-render ulang saat tema berubah, §3).
- Teks SVG: label sumbu 11px, label nilai 12px/700, label garis
  (rata-rata/batas) 11px/600, semua `font-variant-numeric: tabular-nums`,
  font body ESS (Inter). Mono tidak dipakai sebagai gaya "teknis" umum
  (diagram-design §4); angka cukup tabular.
- Stroke: garis tren 2,5px, sparkline 2px, gridline 1px dashed `3 4`,
  baseline 1px solid `--line`, rata-rata 1,5px dashed `6 4`, batas 1,25px solid.
- Tanpa shadow, gradien, glow, 3D, legend melayang, label miring/vertikal
  (diagram-design §4 anti-patterns).

## 7. Bukti penerimaan (wajib sebelum disebut selesai)

Screenshot 390px (mobile) + satu desktop, masing-masing untuk fixture:
(a) data normal 7/14/30 hari, (b) hari kosong di tengah tren dan Laporan,
(c) sparkline hari ini = 0, (d) tren melewati batas + rata-rata berimpit batas,
(e) 0 hari dan 1 hari tercatat, (f) tema gelap, (g) grayscale/cetak Laporan.

Checklist lulus:

- [ ] Satu elemen emas per chart; merah hanya garis batas.
- [ ] Sumbu mulai 0 dengan tick bulat + satuan terbaca.
- [ ] Hari kosong tidak terbaca sebagai nilai 0/kecil di ketiga chart.
- [ ] Total, tertinggi, rata-rata, jumlah hari kosong terbaca tanpa hover.
- [ ] Label rata-rata/batas bermask, tidak tertimpa, beda pola bukan cuma warna.
- [ ] Satu tab stop per chart interaktif; ←/→ + tooltip + focus ring bekerja.
- [ ] Toggle tema gelap dan resize/rotasi me-render ulang chart aktif.
- [ ] Tidak ada dependensi chart baru, hex warna baru, atau data karangan.
- [ ] Caption tiap chart menyebut rentang, tercatat x dari y hari, dan arti
      emas/penanda kosong dalam Bahasa Indonesia sederhana.
