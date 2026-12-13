# ESS — Spec Struktur & Bahasa Desain (jangkar referensi owner)

Tanggal: 13 Des 2026 · Peran: UI/Design worker · Status: spec untuk implementasi, **main.go tidak diedit oleh worker ini**

Jangkar wajib:

- Referensi pola: `~/workspace/user/files/209977_3_e246.png` (= `209977_0_iyy1.png`, hash sama) — pola, tata letak, dan bahasa desainnya diikuti persis.
- Koreksi owner 13 Des 00:51 + 00:53 WITA menggantikan brief nav sebelumnya.
- Warna tetap Sari Roti `#00268C` / emas, data nyata saja, PM/CM/WO **disimpan** (tidak ditampilkan, tanpa angka palsu — sesuai komentar yang sudah ada di `main.go:1020-1025`).
- Screenshot owner yang didiagnosis: `Screenshot_2026-12-13-00-44-59-071_..._0_tg6f.jpg`, `...00-46-19-003_..._1_r2kd.jpg`, `...00-49-15-844_..._2_0nnh.jpg`.

## 0. Diagnosis dari screenshot owner (bukti inspeksi)

| Temuan | Bukti |
|---|---|
| Skala type sekarang terlalu besar/longgar dibanding referensi: token `--t-xs:13 --t-sm:14 --t-body:15 --t-title:16 --t-page:20 --t-hero:22` | `main.go:704` |
| KPI 2×2 tinggi (`.kpi{min-height:104px;padding:12px}`, `.kpi-num:22px`), bukan 4 sejajar rapat seperti referensi | `main.go:979,988`; screenshot 00:44 |
| Label chart 14 hari bertabrakan di kanan: "12 Des" + "13 Des" ditumpuk; label Y terpotong "p15,26 jt" (huruf R hilang); label rata-rata menimpa garis/bar | screenshot 00:44; penyebab di §5 |
| Sparkline sparepart raksasa: teks "7 Des / 13 Des" jauh lebih besar dari teks kartu | screenshot 00:46; penyebab di §5 |
| Kartu Biaya Sparepart belum berpola referensi (tidak ada zona sisa/menunggu + sparkline kanan + Lihat detail kanan bawah dalam satu komposisi) | screenshot 00:46 |
| Tab periode utility berupa underline, bukan tab pill referensi | screenshot 00:46; `.seg3` `main.go:995` |
| Laporan satu halaman panjang: ringkasan + tabel + unduh + laporan per tanggal bertumpuk, tanpa section | screenshot 00:49; `data-screen="laporan"` `main.go:1369` |
| Utility & Sparepart satu layar scroll panjang (form + monitoring + riwayat + stok campur) | `data-screen` `main.go:1225,1284` |
| Nav sekarang Beranda/Utility/Input/Sparepart/Lainnya (`.bottomnav button.center` kotak) | `main.go:887-893,1681-1687` |
| Overview manajemen baru 4 tile + chart; belum ada biaya per meter, rasio Rp/pcs, vs bulan lalu setara tanggal, status kalibrasi/input lengkap | `renderRoleHome` `main.go:1986-2010`; API `main.go:4490-4570` |
| "Bulan lalu Rp263.061.521" membandingkan bulan berjalan parsial vs bulan lalu penuh → menyesatkan | screenshot 00:44; `utility_prev_month` `main.go:4565` |

---

## 1. Skala tipografi baru (kecil-rapat premium, seperti referensi)

Prinsip: turun satu langkah dari sekarang di semua peran, **tubuh tidak di bawah 14px, label 12–13px**. Tidak ada teks UI di bawah 12px. Satu skala untuk mobile & desktop (desktop hanya layout yang melebar, bukan font membesar).

### 1.1 Token (menggantikan `main.go:704`)

```css
--t-xs:12px;    /* meta, pill, badge, label nav, tren KPI, caption chart */
--t-sm:13px;    /* label form, subjudul kartu, kepala tabel, tab, tautan */
--t-body:14px;  /* tubuh, judul baris daftar, tombol, item sidebar */
--t-title:15px; /* judul kartu */
--t-page:18px;  /* judul halaman, dialog, login */
--t-hero:20px;  /* sapaan Beranda saja */
--t-kpi:20px;   /* angka KPI & pengeluaran utama */
--t-num:16px;   /* angka sekunder: kotak utility, totalbox, nilai konsumsi */
--t-code:12px;  /* kode material / mono */
```

### 1.2 Peta peran: sekarang → baru

| Peran | Sekarang | Baru | Font / weight / line-height |
|---|---|---|---|
| Judul halaman (`.pagehead h1`, login, dialog) | 20px | **18px** | Space Grotesk 700, lh 1.2, ls −0.01em |
| Sapaan Beranda (`.head h1`) | 22px | **20px** | Space Grotesk 700, lh 1.15 |
| Judul kartu (`.card h2`, `.usec-head h3`, `.subhead`) | 16px | **15px** | Space Grotesk 600, lh 1.25, warna `--primary` |
| Angka KPI (`.kpi-num`, `.cost-amt`) | 22px/800 | **20px/700** | Inter, tabular-nums, lh 1.1, ls −0.01em |
| Angka overview (`.ovtile .v`) | 20px/800 | **18px/700** | Inter tabular |
| Angka kotak utility (`.ubox-big`) | 16px (20px desktop) | **16px** semua ukuran | Inter 700; satuan 12px muted 600 |
| Angka meter/konsumsi (`.mcard-big`, `.cval`, `.totalbox`) | 18px | **16px/700** | Inter tabular |
| Tubuh (body, `.row .main strong`, `.kv`, `table.rep td`, `.btn`, item sidebar) | 15px | **14px**, lh 1.4 (dari 1.45) | Inter 400; judul baris 600 |
| Label (label form, `.card .sub`, `.kpi-label`, `.kpi-sub`, `th`, tab, `.link`, `.caption`, `.hint`) | 14px | **13px**, lh 1.3 | label form 600; sub/caption 400 muted |
| Label kecil (`.kpi-label` di tile sejajar, `.ubox-name`, tren `.utrend`, `.pill`, badge, label bottom nav, `.navgroup`) | 13–14px | **12px**, lh 1.25 | 600; sentence case, **tanpa** uppercase/tracked |
| Kode (kode material, NIK, `code`, `.mono`) | ikut tubuh | **12px** | JetBrains Mono 500, lh 1.4, tabular |
| Input/select/textarea | 16px | **tetap 16px** (pengecualian anti-zoom iOS), tinggi 48→**44px** | Inter |
| Tanggal sapaan + subjudul sapaan | 14px | **13px** | muted |
| Brand header (ESS / Engineering Smart System) | 15/14px | **15px/600 + 12px muted** | lh 1.1 |
| Label chart (sumbu, nilai, rata-rata) | 13 unit viewBox (render ±7,6px, lihat §5) | **12px render nyata** (sumbu), 12–13px bold (nilai) | Inter |

Aturan angka panjang di tile sempit: angka KPI >6 karakter (mis. POC `100.676`) turun ke **16px** lewat class `.kpi-num.long`; >8 karakter pakai format ringkas (`100,7 rb`, `Rp88,4 jt`) dengan nilai penuh di `aria-label`. Tidak boleh wrap angka.

### 1.3 Kepadatan pendamping (agar rapat seperti referensi, bukan sekadar font kecil)

- `main` padding mobile `12px 12px 96px` (sekarang `12px 16px 104px`, `main.go:772`); gap antar kartu 10px (dari 12px).
- `.card` padding **14px** mobile / 16px desktop (dari 16px); radius kartu **16px** (`--r-card:16px`), radius dalam 12px, chip ikon 10px — radius besar referensi.
- Shadow lembut satu lapis: `0 4px 16px rgba(0,38,140,.06)` + border `1px var(--line)`; latar halaman biru sangat muda (token `--bg` sekarang dipertahankan/dihaluskan, bukan diganti tema baru).
- Tile KPI: padding 8px, `min-height:112px`, chip ikon 28px (ikon 16px), gap grid 6px.
- Baris daftar (`.row`, `.alertrow`, `.queue li`): padding vertikal 10px (dari 11–12px); `table.rep td` padding `8px`.
- Tombol: `min-height:44px`, font 14px; `.btn.small` 13px tetap min-height 44px. Target sentuh tidak ikut mengecil.
- Ikon UI 16–20px, chip pastel per kategori (biru/emas/hijau/merah muda dari token yang ada), ikon berwarna kategori di atas chip — persis pola referensi, warna Sari Roti.
- Transisi hanya `background-color`/`opacity` 120–150ms; `prefers-reduced-motion` tetap dihormati (sudah ada).

---

## 2. Struktur halaman terpisah + navigasi

### 2.1 Bottom nav mobile (terkunci koreksi owner)

**Beranda · Monitoring · Input (tengah, lingkaran menonjol) · Peringatan (badge) · Lainnya**

- 5 slot sama lebar; tombol tengah lingkaran **56px**, naik −18px dari bar, latar `--primary`, ikon `+` putih 24px, label "Input" 12px di bawah lingkaran, border 4px warna latar halaman, shadow lembut. Bar tinggi 64px + safe-area.
- Ikon 20px, label 12px/600; aktif = ikon+label `--primary` + indikator garis/pill pastel (pola referensi: garis bawah aktif). Input adalah **aksi**, bukan halaman: tidak pernah berstatus aktif, `aria-haspopup="dialog"`.
- Badge Peringatan = jumlah **kelompok** peringatan aktif (mis. 3: meter belum diisi, stok kosong, kalibrasi), bukan jumlah item (stok kosong 1.009 tidak boleh jadi badge). Maks tampil `9+`. Badge lonceng header = angka yang sama.
- Quick action sheet hanya **2 item** (koreksi 00:51): **Input Utility** (Listrik, air, gas, dan solar) dan **Input Penggunaan Sparepart** (Permintaan Gudang 4000). Item lain (barang masuk, laporan, antrean) dikeluarkan dari sheet. Peran tanpa izin input melihat item terkunci + alasan singkat, bukan sheet kosong.
- Laporan tidak lagi di bottom nav; diakses lewat Lainnya, sidebar, dan tautan "Lihat overview lengkap" di Ringkasan manajemen.

### 2.2 Header ramping (semua halaman mobile)

Kiri→kanan persis referensi: **ikon menu** (membuka sheet Lainnya) · **logo ESS owner + "ESS / Engineering Smart System"** · **cari** · **lonceng + badge** · **avatar inisial**. Tinggi ±52px, sticky, latar `--bg`. Logo memakai aset owner yang sudah ada; tidak mengarang logo/teks brand baru.

### 2.3 Beranda (pola referensi, urutan terkunci)

1. **Sapaan**: tanggal kecil 13px dengan ikon kalender, "Selamat pagi, {Nama}" 20px, subjudul 1 baris 13px (status nyata, mis. "5 meter belum diisi hari ini"), pill status kanan ("Operasional" hijau pastel bila lengkap / "Belum lengkap" emas pastel) + subline kecil nyata (jam input terakhir). Latar area sapaan biru sangat muda; foto/ilustrasi plant hanya bila aset owner tersedia — dilarang stock/karangan.
2. **4 KPI tile sejajar satu baris** (mobile pun 4, bukan 2×2): Utility hari ini `0/5` · Good Issue `0` · Stok kosong `1.009` · POC hari ini `—`. Anatomi tile: chip ikon pastel, label 12px maks 2 baris (min-height 2 baris agar sejajar), angka 20px, tren/status kecil 12px berwarna + panah bila delta nyata (copy pendek: "5 belum", "0 antrean", "dari 1.009", "belum diisi"), chevron kecil kanan bawah. Ketuk → halaman terkait (Utility→Monitoring, Good Issue/Stok→Monitoring Sparepart, POC→POC).
3. **Ringkasan manajemen** (peran management/spv/shiftleader/admin saja) — isi lengkap di §3.
4. **Kartu Biaya Sparepart** pola referensi: chip ikon + judul 15px + bulan 13px, badge kanan (status nyata: "x menunggu" / "Semua disetujui" / "Dalam anggaran" **hanya bila anggaran memang diatur**). Badan: pengeluaran disetujui besar 20px + keterangan, ring % di tengah, zona kanan = sisa anggaran bila ada anggaran, bila tidak ada = "Menunggu persetujuan Rp…" (data nyata, tidak mengarang sisa). Sparkline 7 hari + "Lihat detail →" kanan bawah. Mobile: baris 1 = pengeluaran | ring | menunggu/sisa, baris 2 = sparkline lebar penuh; desktop ≥1024px: empat zona satu baris seperti referensi.
5. **Kartu Pemakaian Utility**: judul + **tab pill** Hari ini/Minggu ini/Bulan ini (kontainer pastel, aktif pill `--primary` teks putih), **4 kotak sejajar** Listrik (WBP|LWBP), Air PDAM, Gas LPG, Solar — chip ikon, nama 12–13px, nilai 16px + satuan 12px, sub 12px, tren berwarna 12px, chevron. Tautan "Lihat semua utility →" kanan bawah → Monitoring.
6. **Peringatan** (pola Operational Alerts): ikon lonceng + judul + badge hitung kelompok + "Lihat semua →". Maks 3 baris pratinjau: chip ikon pastel, judul 14px/600, meta/waktu 12px kanan, badge status (Kritis/Peringatan/Info), chevron, divider antar baris. Sumber nyata: meter belum diisi, lewat batas, stok kosong/menipis, Good Issue menunggu, kalibrasi jatuh tempo. Ketuk baris → halaman terkait; "Lihat semua" → halaman Peringatan.
7. **Antrean Good Issue** hanya tampil bila ada yang menunggu (dengan tombol setujui/tolak); bila kosong tidak ada kartu kosong.
8. Dihapus dari Beranda: kartu chart "Biaya utility 7 hari" terpisah (duplikat chart overview + Monitoring), kartu Kalibrasi terpisah (masuk Peringatan + Lainnya), kartu Pengelolaan admin (masuk Lainnya/sidebar). Kartu Maintenance Workload **tidak ditampilkan** (PM/CM/WO disimpan).

### 2.4 Monitoring (halaman baru, tujuan nav kedua)

Tab pill atas: **Utility | Sparepart** (pola tab sama dengan kartu utility).

- **Monitoring Utility**: status input hari ini (x/5 + nama meter belum), 4 kotak utility sejajar, daftar per meter (pemakaian hari ini, biaya hari ini, progress batas harian, tren vs kemarin, status pill), chart tren 7 hari meter terpilih (ketuk meter mengganti chart), mini-tabel biaya per meter bulan ini. Aksi: tombol utama "Input Utility", tautan "Riwayat".
- **Monitoring Sparepart**: biaya bulan ini (ring + sparkline ringkas), antrean Good Issue menunggu (jumlah + nilai + aksi setujui/tolak bagi yang berhak), stok kosong & menipis (jumlah + 5 teratas), pemakaian terakhir. Aksi: "Input Penggunaan", tautan "Stok material" dan "Riwayat".

### 2.5 Halaman terpisah (lewat Lainnya / sidebar / tautan kontekstual)

| Halaman | Route usulan | Isi (satu tugas per halaman) |
|---|---|---|
| Input Utility | `#utility/input` | Form tanggal+waktu, field per meter (Listrik WBP/LWBP, Air, Gas, Solar), angka sebelumnya, hitungan pemakaian+biaya langsung, pratinjau, sticky bar Kosongkan/Simpan. Tanpa daftar monitoring/riwayat di bawahnya. |
| Riwayat Utility | `#utility/riwayat` | Cari + filter meter/tanggal, daftar pembacaan (pemakaian, biaya, status), koreksi, muat lebih banyak. |
| Stok Material | `#sparepart/stok` | Cari kode/nama, filter Semua/Habis/Menipis, daftar stok + harga terakhir + pill status; ketuk material → aksi kontekstual sesuai peran (Pakai / Barang masuk). |
| Input Stok | `#sparepart/input-stok` | Khusus Admin Sparepart: Barang masuk + Penyesuaian stok (dua section dalam satu halaman tugas), riwayat barang masuk ringkas di bawah form masing-masing. Peran lain: halaman terkunci dengan penjelasan, bukan form mati. |
| Input Penggunaan Sparepart | `#sparepart/pemakaian` | Form Good Issue (material searchable, qty, satuan terkunci, nilai pemakaian, alasan, job, catatan) + status permintaan saya terakhir. |
| Riwayat Sparepart | `#sparepart/riwayat` | Filter jenis (Pemakaian/Barang masuk), cari, daftar + status persetujuan. |
| POC | `#poc` | Ringkasan hari/bulan, form input, riwayat (tetap satu halaman, sudah ramping). |
| Peringatan | `#peringatan` | Daftar lengkap pola §2.3.6, filter pill Semua/Utility/Sparepart/Kalibrasi, kelompok Hari ini/Minggu ini, empty state jujur. |
| Kalibrasi | `#kalibrasi` | Jadwal + daftar alat (seperti sekarang). |
| Laporan | `#laporan/ringkasan` dll | Lihat §2.6. |
| Admin | `#pengguna #import #pengaturan #audit` | Seperti sekarang, khusus Administrator. |

Alias kompatibilitas: `#utility` → Monitoring Utility, `#sparepart` → Monitoring Sparepart; tautan lama tidak boleh 404/blank. Judul halaman + subjudul 1 baris di tiap halaman terpisah; tidak ada halaman yang menumpuk form+monitoring+riwayat sekaligus.

### 2.6 Laporan per section

Tab pill section: **Ringkasan | Utility | POC | Sparepart** (default Ringkasan). Satu kontrol periode bersama di atas tab (7 hari / Bulan ini / Bulan lalu / pilih tanggal-bulan) dan satu bar unduh per section (CSV · Unduh Excel · PDF · Cetak) — menggantikan tumpukan "Unduh laporan" + "Laporan per tanggal" yang sekarang dobel (screenshot 00:49).

- **Ringkasan**: total biaya utility + sparepart disetujui + total tercatat, POC, rasio Rp/pcs, vs bulan lalu setara tanggal, status kelengkapan input, tabel per hari (biaya utility, sparepart, POC, Rp/pcs) + total.
- **Utility**: per hari dan per meter (pemakaian + biaya), total, rata-rata harian, tertinggi, chart 14/30 hari, vs periode sebelumnya.
- **POC**: per hari pcs (+ton bila ada), total, rata-rata per hari tercatat, hari belum diisi, rasio utility Rp/pcs, chart.
- **Sparepart**: disetujui/menunggu per hari, total nilai, material terbesar biayanya, snapshot stok kosong/menipis.
- Ekspor mengikuti section + periode aktif; nama file menyebut section & periode. Tabel mobile: kolom angka rata kanan tabular 14px, kepala 13px, baris total ber latar pastel; tabel lebar boleh scroll-x di dalam kartu (bukan halaman).

### 2.7 Lainnya (sheet) & sidebar desktop

Sheet Lainnya mengelompokkan halaman terpisah (pola sheet yang sudah ada, `.modrow`):

- **Operasional**: Input Utility, Input Penggunaan Sparepart, POC, Kalibrasi
- **Utility**: Monitoring Utility, Riwayat Utility
- **Sparepart**: Monitoring Sparepart, Stok Material, Input Stok (terkunci bila bukan Admin Sparepart), Riwayat Sparepart
- **Laporan**: Ringkasan, Utility, POC, Sparepart
- **Sistem** (Administrator): Pengguna, Import data, Pengaturan, Catatan perubahan
- **Akun**: Keluar

Sidebar desktop (≥1024px): lebar **240px** solid, border-right 1px; tombol "Input" utama di atas (sheet 2 item yang sama); grup sentence-case 12px muted: **Ringkasan** (Beranda, Monitoring, Peringatan), **Operasional** (Input Utility, Input Penggunaan Sparepart, POC, Kalibrasi), **Data** (Stok Material, Input Stok, Riwayat Utility, Riwayat Sparepart), **Laporan** (Ringkasan, Utility, POC, Sparepart), **Administrator** (bila admin). Item 14px/600, min-height 44px, ikon 20px, aktif pill pastel `--primary`, badge hanya data nyata (antrean Good Issue, kelompok peringatan). Mode ciut ikon saja dipertahankan.

---

## 3. Overview Management lengkap (Ringkasan manajemen di Beranda + penuh di Laporan > Ringkasan)

Peran: management, spv, shiftleader, admin/administrator (gerbang sama seperti `/api/overview` sekarang). Operator/Admin Sparepart tidak melihat biaya overview. Bahasa visual sama dengan kartu referensi: chip ikon + judul "Ringkasan manajemen" + periode ("Desember 2026 · s.d. 13 Des") + badge kelengkapan kanan ("Lengkap" / "x meter belum diisi").

Urutan isi (Beranda = versi lengkap-rapat; Laporan Ringkasan = sama + tabel per hari + ekspor):

1. **Total biaya**: Biaya utility bulan ini · Biaya sparepart disetujui bulan ini · **Total biaya tercatat** (utility+sparepart) · masing-masing dengan delta vs **bulan lalu setara tanggal (MTD vs MTD)**: "↑ Rp… (+x%) dari 1–13 Nov". Perbandingan bulan parsial vs bulan penuh dilarang.
2. **Biaya per meter** (daftar/tabel rapat, bukan tile besar): Listrik WBP, Listrik LWBP (subtotal Listrik), Air PDAM, Gas LPG, Solar — kolom: pemakaian bulan ini, biaya bulan ini, % dari total utility, biaya hari ini, status terisi/belum, delta vs MTD lalu. Baris total utility.
3. **Tren**: chart batang biaya utility 14 hari (toggle 7/14/30 dari `days30`), garis rata-rata, label tertinggi + hari ini (hari berjalan ditandai "belum lengkap" bila meter belum penuh), caption ringkas. Aturan label §5.
4. **POC + rasio**: POC hari ini, POC bulan ini, rata-rata per hari tercatat, hari terisi/belum, **rasio biaya utility Rp/pcs** bulan ini dan hari ini — hanya dihitung bila biaya dan POC periode itu sama-sama ada; bila belum, tampil "—" + alasan ("POC hari ini belum diisi"), tidak mengarang rasio. Delta POC & Rp/pcs vs MTD lalu.
5. **Sparepart**: disetujui bulan ini, menunggu (jumlah + nilai), delta vs MTD lalu; stok kosong x dari y material, stok menipis, (estimasi nilai stok hanya bila dihitung dari stok×harga terakhir dan dilabeli "estimasi").
6. **Kalibrasi**: jatuh tempo bulan ini (jumlah + 3 terdekat: kode alat + tanggal), lewat jatuh tempo bila ada, tautan ke Kalibrasi.
7. **Status input**: utility x/5 hari ini + nama meter yang belum, POC hari ini terisi/belum, Good Issue menunggu, input terakhir (waktu + oleh siapa bila data ada).

Semantik delta: panah + teks selalu menyertai warna (tidak warna saja); biaya naik = merah tren, biaya turun = hijau; POC naik = hijau, turun = merah; Rp/pcs naik = merah. Angka kosong jujur: "—" + keterangan, bukan Rp0 palsu untuk data belum diisi (bedakan "belum diisi" vs "tercatat Rp0").

**Kesenjangan data API saat ini** (`/api/overview`, `main.go:4490-4570` baru memberi total utility hari/bulan/bulan-lalu-penuh, meter hari ini, POC hari/bulan, sparepart disetujui bulan ini, pending jumlah+nilai, material kosong/total, `days30` biaya+POC). Implementasi overview lengkap butuh tambahan field backend (di luar spec UI ini, wajib sebelum UI mengklaim lengkap): biaya+pemakaian per meter (hari ini, bulan ini, MTD lalu), POC MTD lalu + hari terisi, sparepart MTD lalu, stok menipis, ringkasan kalibrasi, waktu input terakhir. Selama field belum ada, section terkait tampil empty-state jujur, **bukan** angka karangan.

---

## 4. Pola komponen referensi yang dikunci

- Chip ikon pastel (28–34px, radius 10px) untuk KPI, judul kartu biaya/utility/peringatan, dan baris peringatan; ikon garis 16–20px berwarna kategori.
- Badge pill pastel sentence-case 12px/600 (status, menunggu, kritis) — bukan label uppercase tracked.
- Tab pill segmented untuk periode utility, Monitoring, Laporan, filter Peringatan.
- Chevron kecil kanan pada tile/baris yang bisa diketuk; tautan "Lihat semua/detail →" kanan bawah kartu (panah sebagai ikon terpisah berjarak, mengikuti referensi).
- Kartu putih radius 16px, shadow lembut, latar biru sangat muda, divider 1px antar baris daftar.
- Yang **tidak** ditiru dari referensi: warna teal, nama/angka contoh (Alex, 92%, Rp18.500.000, budget contoh), foto plant stock, kartu Maintenance Workload/PM/WO, label bahasa Inggris. Semua copy Bahasa Indonesia, data nyata ESS.

---

## 5. Aturan label chart anti-tabrakan di 390px

### 5.1 Akar masalah (terbukti di kode + screenshot)

- `barChart`/`trendChart` memakai `viewBox` 560 lebar (`main.go:1790,1825`) tetapi dirender di kartu selebar ±326px CSS (390 − padding main 32 − padding kartu 32) → skala 0,58; `font-size:13` di viewBox tampil hanya **±7,6px** nyata, dan geometri label dihitung seolah lebar 560.
- Langkah label `step=Math.ceil(n/7)` untuk 14 hari = 2, lalu hari ini dipaksa tampil (`i%step===0||isToday`, `main.go:1804`) → indeks 12 dan 13 bersebelahan → "12 Des/13 Des" bertabrakan (screenshot 00:44).
- Label Y `Rp15,26 jt` lebih lebar dari ruang kiri 64 unit → terpotong jadi "p15,26 jt".
- Sparkline `viewBox 176` dirender selebar ±326px → skala 1,85; `font-size:13` tampil **±24px** (screenshot 00:46).

### 5.2 Aturan wajib

1. **viewBox = lebar render nyata.** Chart digambar ulang mengikuti lebar kontainer (mobile ±340, desktop mengikuti kartu), atau font unit dihitung `fontUnit = pxDiinginkan × W / lebarKontainer`. Label sumbu tampil **12px nyata**, label nilai 12–13px bold, label rata-rata 12px. Tidak ada teks chart tampil <11px atau >14px.
2. **Maks label sumbu X di 390px: 5.** Lebar plot ±262px; label "13 Des" 12px ≈ 42px + jarak 8px → 5 label. Desktop ≥1024px maks 7.
3. **Skip, bukan rotasi**, untuk tanggal: 7 hari = label angka tanggal saja (7, 8, …) + bulan di caption, atau maks 5 label "7 Des"; 14 hari = tiap 3 hari; 30 hari = tiap 6–7 hari. Rotasi dilarang untuk tanggal; kategori berlabel panjang (nama material) memakai bar horizontal, bukan label miring.
4. **Hari terakhir menggantikan, bukan menambah**: kandidat label dari langkah tetap; bila indeks terakhir belum termasuk dan jaraknya ke kandidat terakhir < 1 langkah, kandidat terakhir **diganti** hari terakhir. Contoh 14 hari: indeks 0,3,6,9,13 — tidak pernah 12 dan 13 sekaligus. Hari ini boleh ditebalkan/diwarnai, tidak boleh memaksa label ekstra.
5. **Sumbu Y maks 3 tick** (0, tengah, maks) format ringkas `Rp15 jt` / `Rp7,5 jt` (bukan `Rp15,26 jt`); ruang kiri = lebar label terpanjang terukur + 8px (48–64px), `text-anchor:end`, tidak boleh terpotong tepi kartu. Alternatif yang diizinkan: label Y di atas garis grid di dalam plot.
6. **Label rata-rata/batas keluar dari plot**: jadi legenda/caption di atas chart ("Rata-rata Rp8,75 jt · Emas = hari ini"), bukan teks menimpa bar/garis. Bila tetap di dalam, wajib halo latar kartu + cek tabrakan dengan label nilai maks.
7. **Label nilai maks 2**: tertinggi dan hari ini; bila sama, satu label; bila bersebelahan, tampilkan tertinggi saja (nilai hari ini di caption/tooltip). Posisi X di-clamp di dalam plot (anchor start/end di tepi).
8. **Sparkline**: viewBox mengikuti kontainer (mis. 320×72), font label 12px nyata, hanya label tanggal pertama + terakhir, titik r=3, garis 2px.
9. **Target ketuk**: overlay transparan selebar slot bar setinggi plot untuk tooltip (slot 14 bar di 390px hanya ±18px); tooltip 13px, tidak menutupi label sumbu.
10. **Aksesibilitas**: `role="img"` + `aria-label` ringkasan (tertinggi, rata-rata, hari ini) dipertahankan; data tabelnya tersedia di Laporan. Warna bar hari ini emas, lain `--primary`; merah hanya tren naik/kritis.

---

## 6. Pemetaan skill → aturan → keputusan

| Sumber | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| Agency UI Designer (`design-ui-designer.md`) | Design system/token dulu; hierarki tipografi; WCAG AA; touch target ≥44px | Skala token §1.1 menggantikan `main.go:704`; tombol/tab/baris tetap ≥44px walau font mengecil; kontras muted di atas putih dipertahankan |
| Agency UX Architect (`design-ux-architect.md`) | Arsitektur informasi: navigasi utama 5–7 section; hierarki visual H1>H2>body; fondasi CSS token + breakpoint mobile-first | Bottom nav 5 slot §2.1; halaman satu tugas §2.5; sidebar grup §2.7; satu skala type semua breakpoint |
| Hallmark (`hallmark/SKILL.md` Floor) | (1) warna/font lewat token `:root`, tanpa literal lepas; (4) `overflow-x:clip`; (5) grid `minmax(0,1fr)`; (6) `:focus-visible` instan; (7) reduced-motion; (8) dilarang metrik karangan; (9) label sentence-case tanpa tracked capitals/eyebrow; (11) dilarang kartu-di-dalam-kartu & emoji ikon | Token §1.1; label 12–13px sentence-case; overview pakai daftar/tabel bukan kartu bersarang; budget/sisa/shift tidak dikarang (§2.3.4, §3); ikon SVG chip pastel. Tema tidak di-deal ulang: sistem owner terkunci (pre-flight Hallmark: design terkunci menang) |
| No-slop-ui (`no-slop-ui/SKILL.md`) | Warna proyek yang ada dulu; sidebar 240–260px solid border 1px; body 14–16px; spacing 4/8/12/16/24/32; ikon 16–20px; transisi 100–200ms warna/opacity; tanpa eyebrow, tanpa chart pengisi ruang, tanpa badge tanpa data | Sidebar 240px; body 14px; badge hanya hitungan nyata; chart duplikat Beranda dihapus; palet `#00268C`/emas dipertahankan. **Waiver tercatat**: radius kartu 16px + KPI tile grid melampaui batas no-slop (radius 8–12px, anti metric-grid) karena pola referensi owner mewajibkannya — skill ini sendiri menyatakan tidak boleh menimpa kebutuhan produk/owner |
| Referensi owner `209977_3_e246.png` | Header ramping; sapaan + pill kanan; 4 KPI sejajar chip pastel+tren+chevron; kartu biaya ring+sparkline; utility tab pill 4 kotak; peringatan badge+chevron+divider; nav lingkaran tengah; font kecil-rapat, kartu putih radius besar, latar biru sangat muda | §2.1–2.4, §4 persis polanya; warna diganti Sari Roti, copy Indonesia, data nyata, PM/CM/WO disimpan, slot nav disesuaikan koreksi owner (Monitoring/Peringatan) |

---

## 7. Gerbang bukti sebelum deploy (wajib)

1. Screenshot 390px: Beranda, Monitoring (Utility & Sparepart), Peringatan, Laporan Ringkasan, Input Utility, sheet quick action, sheet Lainnya — dengan data nyata yang sama seperti screenshot owner, bukan data contoh referensi.
2. Screenshot Beranda 390px **berdampingan** dengan `209977_3_e246.png` pada tinggi sama; cek satu-satu: header, sapaan+pill, 4 KPI sejajar, kartu biaya (ring+sparkline+detail), utility tab pill 4 kotak, peringatan, nav lingkaran tengah + badge. Luna melihat sendiri berdampingan sebelum menyatakan selesai/deploy.
3. Uji fungsi nyata: login, tiap slot nav, quick action 2 item sesuai peran, tab Monitoring/Laporan, ketuk KPI/peringatan sampai halaman tujuan, chart 14 hari tanpa label bertabrakan/terpotong di 390px, sparkline label 12px nyata.
4. Desktop ≥1024px: sidebar grup §2.7, kartu biaya empat zona, KPI 4 sejajar, tidak ada bottom nav.
5. Peran: operator tidak melihat overview biaya; Admin Sparepart satu-satunya yang bisa Input Stok; management read-only pada input.
