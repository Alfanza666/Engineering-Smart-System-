# ESS — Spec Desain Perbaikan (Feedback Owner 12 Des 2026)

Status: spec untuk implementasi frontend. Bukan kode. `main.go` tidak disentuh oleh dokumen ini.
Bahasa UI: Bahasa Indonesia. Warna brand: biru Sari Roti `#0A2A8F`, emas `#E9B44C`. Merah HANYA untuk panah tren naik-konsumsi dan status kritis/error.

## 0. Referensi yang dibaca (bukti, bukan klaim)

| # | File | Yang diambil | Yang TIDAK ditiru |
|---|---|---|---|
| R1 | `~/workspace/user/files/209977_0_iyy1.png` (dashboard) | Hierarki: sapaan+tanggal, 4 KPI tile rapat, kartu Cost & Budget (ring %, sparkline, badge status), Utility 4 kotak sejajar + panah tren, segmen Hari Ini/Minggu Ini/Bulan Ini, bottom nav dengan tombol tengah lingkaran menonjol, badge angka merah kecil di ikon | Warna teal (diganti biru/emas Sari Roti), bahasa Inggris, foto pabrik generik, emoji tangan, label "Shift 1" di hero, Maintenance Workload & Operational Alerts sebagai seksi penuh (modulnya belum ada — lihat §2) |
| R2 | `~/workspace/user/files/209987_3_7v82.jpg` (sheet All modules, dark) | Sheet dari bawah menimpa dashboard yang diredupkan, judul "All modules" + "Close" kanan, grouping 4 kategori dengan label kategori kecil, ikon garis 18px + label, item aktif berwarna aksen | Tema gelap (ESS terang), bahasa Inggris, pemilih plant/role di atas (role dari akun login, bukan dropdown), sapaan "Good shift" |
| R3 | `~/workspace/user/files/209989_4_ni07.png` (Input Pembacaan Utility) | Breadcrumb, judul + subjudul, tombol "Riwayat Pembacaan" kanan atas, kartu konteks (Tanggal/Waktu), seksi bernomor 1–4 dengan ikon chip pastel + garis aksen kiri berwarna per utilitas, badge "Input Lengkap ✓", chevron collapse, panel Konsumsi hijau muda dengan angka besar, banner info biru muda, tombol Reset (outline) + Simpan Semua (solid) berdampingan | Field Shift (DIHAPUS — Utility tanpa dimensi shift), Gas dalam m³ meter (ORS: kg langsung), Solar dua field Pengisian+Pemakaian (ORS: Liter pemakaian saja), label Inggris dalam kurung "(Electricity)", asterisk merah |
| R4 | `~/workspace/user/files/209990_5_tz0z.png` (Detail Transaksi sparepart) | Kartu form satu kolom rapi, label di atas field, grid 2 kolom desktop, field pencarian kode dengan ikon kaca pembesar, nama terisi otomatis (readonly abu), baris Qty/Satuan/Harga/Total dengan Total ter-highlight hijau muda, Keterangan textarea, Lampiran opsional + tombol Pilih File | Jenis "Barang Masuk" sebagai default (alur utama ESS = pemakaian/Good Issue), Satuan berupa dropdown bebas (di ESS satuan TERKUNCI dari master material), Supplier + No. PO (bukan alur pemakaian), asterisk merah |
| R5 | `~/workspace/user/files/Screenshot_2026-12-12-21-41-50-455_org.mozilla.firefox_1_1n7j.jpg` (ESS sekarang, dinilai jelek) | — | Lihat diagnosis §0.1; semua pola di bawah ini dilarang terulang |

### 0.1 Diagnosis ESS sekarang (R5) — akar "jelek"

1. **Bottom nav rusak secara visual**: tombol tengah "POC" kotak membulat menonjol seperti tombol fisik, tab aktif "Sparepart" berupa pill abu raksasa yang tidak sejajar dengan tab lain, label tidak satu baseline. Nav terlihat seperti 3 komponen dari 3 aplikasi berbeda.
2. **Form polos tanpa hierarki**: satu kartu putih besar, label kecil, input radius sangat besar (≈20px) seragam, tidak ada seksi, tidak ada panel ringkasan, tidak ada umpan balik hitungan (stok 0 tapi tombol "Kirim permintaan" tetap aktif biru penuh tanpa peringatan).
3. **Meta string titik-tengah**: "Kode G1A60013 · stok 0 PCS · harga Rp483.000" dan "1 PCS · Riwayat Good Issue ORS · ORS / oleh ORS (impor) · diproses ORS (impor)" — informasi penting (stok 0!) tenggelam dalam string datar, dan teks impor mentah bocor ke UI.
4. **Tidak ada densitas terstruktur**: kartu riwayat longgar, angka harga rata kanan tanpa tabular-nums sejajar, badge "Disetujui" melayang tanpa konteks status alur.
5. **Brand hanya jadi warna tombol**: biru dipakai untuk tombol raksasa, emas hanya cincin avatar. Tidak ada sistem token yang terlihat: radius, bayangan, dan spasi tidak konsisten antar komponen.

Perbaikan di spec ini menyerang kelimanya secara eksplisit; QA menolak bila salah satu pola di atas muncul lagi.

---

## 1. Fondasi visual (token)

Semua warna dan font WAJIB lewat token `:root`. Tidak ada literal hex/`font-family` di luar blok token (Hallmark Floor 1).

```css
:root{
  /* Brand Sari Roti */
  --biru-900:#071C5E; --biru-800:#0A2A8F; /* primer */ --biru-700:#1238A8;
  --biru-100:#E3E9FA; --biru-50:#EFF3FD;
  --emas-600:#C9932B; --emas-500:#E9B44C; /* aksen */ --emas-100:#FBF0D7;
  /* Netral */
  --ink:#14213D;        /* teks utama */
  --ink-2:#4A5878;      /* teks sekunder */
  --ink-3:#8494B5;      /* placeholder/caption */
  --bg:#F4F6FB;         /* latar halaman */
  --surface:#FFFFFF;
  --line:#E2E8F4;       /* border 1px */
  --line-kuat:#C9D4EC;
  /* Semantik — merah hanya tren/kritis */
  --merah:#D92D20; --merah-bg:#FDECEA;
  --hijau:#12805C; --hijau-bg:#E4F4EC;   /* lengkap/hemat/disetujui */
  --kuning:#9A6B00; --kuning-bg:#FBF0D7; /* peringatan non-kritis */
  /* Chip ikon pastel per utilitas (dari R1/R3, disesuaikan brand) */
  --chip-listrik:#FFF3D6; --aksen-listrik:#E9B44C;
  --chip-air:#E1F0FE;     --aksen-air:#2E7CD6;
  --chip-gas:#FFE9E0;     --aksen-gas:#E86A33;
  --chip-solar:#E7ECF5;   --aksen-solar:#41577E;
  /* Tipografi */
  --font:"Inter",system-ui,-apple-system,"Segoe UI",sans-serif;
  --font-angka:"Inter",system-ui,sans-serif; /* + font-variant-numeric:tabular-nums */
  /* Radius: satu radius per level nesting (Hallmark F15) */
  --r-kartu:16px; --r-input:10px; --r-chip:999px; --r-sheet:20px;
  /* Bayangan: maks satu tingkat lembut, tanpa glow */
  --bayang:0 1px 2px rgb(10 42 143/.05),0 4px 16px rgb(10 42 143/.06);
  --bayang-nav:0 -1px 0 var(--line),0 -8px 24px rgb(10 42 143/.08);
  /* Spasi skala 4/8 */
  --s1:4px; --s2:8px; --s3:12px; --s4:16px; --s5:20px; --s6:24px; --s8:32px;
  /* Gerak */
  --gerak-cepat:140ms ease-out; --gerak:220ms cubic-bezier(.2,.8,.25,1);
}
html,body{overflow-x:clip} /* Hallmark Floor 4 — bukan hidden, bukan 100vw */
```

Aturan fondasi:

- **Tipografi**: satu keluarga (Inter). Skala: judul halaman 22/28 semibold, judul seksi 16/22 semibold, label field 13/18 medium `--ink-2`, isi input 16/24 (≥16px mencegah zoom otomatis iOS), angka KPI 26/30 bold tabular, caption 12/16 `--ink-3`. Label TIDAK PERNAH huruf kapital terlacak (tracked caps) kecuali label kategori di sheet All modules (§2) yang meniru R2 persis — itu satu-satunya pengecualian, dicatat sebagai waiver Hallmark Floor 9 dengan alasan: pola referensi owner.
- **Angka**: semua angka uang/konsumsi `font-variant-numeric:tabular-nums`, pemisah ribuan titik, desimal koma (format Indonesia: `12.580,00`), mata uang `Rp18.500.000` tanpa spasi sesudah Rp di dalam tile rapat, dengan spasi di teks kalimat.
- **Ikon**: SVG garis (stroke 1.8, ujung membulat), 20px di nav, 18px di daftar, 22px di chip. Bukan emoji (Hallmark Floor 11). Chip ikon = kotak membulat 40×40 radius 12 dengan latar pastel; ikon di dalamnya berwarna aksen utilitas.
- **Kartu**: putih, border 1px `--line`, radius `--r-kartu`, bayangan `--bayang`. Tidak ada kartu di dalam kartu (Hallmark Floor 11): panel Konsumsi di dalam seksi form adalah *panel* (latar `--hijau-bg`/`--biru-50`, tanpa border, tanpa bayangan), bukan kartu bersarang.
- **Keadaan interaktif (8 state)**: default, hover (desktop: border `--line-kuat`), focus-visible (outline 2px `--biru-700`, offset 2px, muncul seketika — Hallmark Floor 6), active/press (`transform:scale(.98)` 100ms — press state yang diminta owner), disabled (opacity .45 + `cursor:not-allowed`), loading (spinner 16px di dalam tombol + label tetap), error (border `--merah` + pesan di bawah field), sukses (badge hijau). Transisi hanya `transform`/`opacity`/`background-color`/`border-color`; dilarang `transition:all` dan menganimasikan width/height/top/left (Hallmark Floor 2).
- **Reduced motion**: `@media (prefers-reduced-motion:reduce)` mematikan count-up, stagger, dan geser sheet (sheet muncul fade saja). Konten terlihat walau JS mati untuk layar baca (Hallmark Floor 7).
- **Target sentuh**: minimum 44×44px untuk semua elemen interaktif (UI Designer WCAG AA).
- **Kontras**: teks utama di atas putih ≥7:1; `--ink-2` ≥4.5:1; teks putih di atas `--biru-800` ≥8:1; teks `--biru-900` di atas `--emas-500` ≥7:1 (tombol tengah). Emas TIDAK PERNAH jadi warna teks di atas putih (kontras gagal) — emas hanya latar/aksen garis/ikon besar.
- **Masuk layar**: kartu stagger fade+translateY(6px) 40ms antar kartu, maks 6 kartu; angka KPI count-up 600ms ease-out sekali saat pertama tampil. Tidak ada animasi berulang/loop.

---

## 2. Bottom nav premium + tombol tengah quick action

Meniru pola R1 (tombol tengah lingkaran menonjol), mengganti isi sesuai keputusan owner: **Beranda · Utility · [tengah] · Sparepart · More**. Tab "POC" dan "Laporan" dari R5 DIHAPUS dari nav (POC masuk sheet All modules; Laporan = Reports di sheet).

### 2.1 Geometri & gaya

- Bar: `position:fixed; bottom:0`, tinggi 64px + `env(safe-area-inset-bottom)`, latar putih solid (bukan glassmorphism), bayangan `--bayang-nav`, radius atas 20px kiri-kanan. Konten halaman diberi `padding-bottom: calc(88px + safe-area)` agar tidak tertutup.
- 5 slot sama lebar (`grid-template-columns:repeat(5,1fr)`), tiap tab: ikon 22px di atas label 11/14 medium, area sentuh penuh slot (≥56px tinggi).
- Tab tidak aktif: ikon+label `--ink-3`. Tab aktif: ikon+label `--biru-800`, ikon versi filled, dan indikator titik emas 4px di bawah label (satu-satunya penanda; BUKAN pill latar raksasa seperti R5). Perpindahan indikator: geser `transform:translateX` 220ms.
- Badge angka (mis. persetujuan menunggu di Sparepart, notifikasi di More): lingkaran `--merah` 16px, teks putih 10px bold, posisi kanan-atas ikon, maks "9+". Badge hanya bila ada data nyata (no-slop: no nav badges unless real data). Badge merah di sini = kritis/menunggu tindakan, sesuai aturan merah.
- **Tombol tengah**: lingkaran 56×56, terangkat −14px dari bar (`transform:translateY(-14px)`), latar `--biru-800`, cincin putih 4px (memisahkan dari bar), bayangan `0 8px 20px rgb(10 42 143/.35)`, ikon petir/scan emas 26px di tengah. Tanpa label teks di bawahnya (R1). `aria-label="Aksi cepat"`. Press: scale .94. Ini satu-satunya elemen dengan bayangan dramatis di seluruh UI — disengaja sebagai signature; dicatat waiver no-slop "no dramatic shadows" karena pola referensi owner R1.
- Desktop ≥1024px: bottom nav disembunyikan, diganti sidebar kiri 248px solid putih border-right 1px (no-slop), item sama + grouping §2.3, tombol Aksi Cepat jadi tombol solid biru di atas sidebar. Isi dan urutan identik dengan mobile (UX Architect: satu arsitektur informasi, dua presentasi).

### 2.2 Sheet quick action (tombol tengah)

Sekarang: membuka bottom sheet. Nanti: scan barcode (ikon tombol tengah berubah jadi ikon scan; sheet tetap jadi fallback bila kamera ditolak — keputusan dicatat agar tidak didesain ulang).

- Sheet: naik dari bawah, radius atas `--r-sheet`, grab handle 36×4 `--line-kuat`, latar belakang diredupkan `rgb(7 28 94/.45)` + klik di luar menutup, geser turun untuk menutup, `Esc` menutup, fokus terperangkap di dalam sheet selama terbuka.
- Isi: judul "Aksi Cepat" 16 semibold, lalu 2 baris aksi besar (tinggi 64px, chip ikon 44px, judul 15 semibold + keterangan 13 `--ink-2`, chevron kanan):
  1. **Input Utility** — chip listrik pastel — "Catat pembacaan meter hari ini".
  2. **Input Penggunaan Sparepart** — chip biru muda — "Catat pemakaian material dari gudang".
- Baris ketiga tampil diburamkan + gembok: **Scan Barcode** — "Segera hadir" (pola terkunci §2.3), agar owner melihat arah produk tanpa tombol mati yang membingungkan.
- Aksi yang tidak diizinkan role pengguna (§5) tidak ditampilkan sama sekali di sheet ini (bukan diburamkan — sheet aksi cepat hanya berisi yang bisa dilakukan sekarang).

### 2.3 Sheet "All modules" (tombol More) — pola R2

- Judul sheet: "Semua Modul" kiri, tombol "Tutup" teks `--biru-800` kanan (R2: "All modules / Close"). Tinggi maks 86dvh, daftar bisa digulir di dalam sheet.
- Grouping persis R2, diterjemahkan seperlunya (istilah modul yang sudah mapan di plant tetap Inggris):

| Grup (label kategori) | Item | Status |
|---|---|---|
| OVERVIEW | Beranda | aktif |
| ENGINEERING OPERATIONS | Preventive Maintenance | terkunci |
| | Corrective Maintenance | terkunci |
| | Work Orders | terkunci |
| | Assets | terkunci |
| | Sparepart | aktif |
| | Utility | aktif |
| | Handover | terkunci |
| ANALYTICS AND CONTROL | Laporan | aktif |
| | Notifikasi | aktif |
| SYSTEM | Pengguna | aktif (Administrator saja; role lain tidak melihat grup ini) |
| | Pengaturan | aktif (Administrator saja) |

- Item aktif: ikon garis 18px `--ink-2` + label 15 medium `--ink`, tinggi baris 48px, item halaman saat ini label+ikon `--biru-800` semibold (R2: Dashboard teal → di sini biru). Ketuk → navigasi + sheet menutup.
- **Item terkunci** (Preventive/Corrective/Work Orders/Assets/Handover): seluruh baris `filter:blur(1.2px)` + opacity .55, ikon gembok 14px `--ink-3` di ujung kanan, `aria-disabled="true"`, ketuk → toast netral "Modul ini belum tersedia." (bukan diam, bukan error merah). Blur tidak boleh membuat label tak terbaca total — pengguna harus tetap tahu modul apa yang akan datang; uji di 390px: label masih terbaca samar.
- POC: masuk grup ENGINEERING OPERATIONS sebagai item aktif "POC" di bawah Utility (keputusan: POC keluar dari bottom nav tapi tidak hilang). Bila backend POC belum siap di rilis ini, tampil terkunci seperti modul lain — jangan tampil aktif lalu error.
- Label kategori: 11px semibold, letter-spacing .08em, `--ink-3`, margin atas 20px bawah 8px. Ini pengecualian tracked-caps satu-satunya (waiver §1).

---

## 3. Form Input Utility — pola R3 disesuaikan ORS

Keputusan data (mengikat, dari ORS): **Gas = kg pemakaian langsung** (bukan meter m³), **Solar = Liter pemakaian** (satu field), **Listrik = pembacaan meter WBP & LWBP, konsumsi = selisih × 1000 kWh**, **Air = pembacaan meter m³**, **TANPA shift** di mana pun (tidak ada field, label, atau filter shift).

### 3.1 Struktur halaman

1. **Breadcrumb**: "Utility › Input Pembacaan" 13px `--ink-2`, item terakhir `--ink` medium. Di mobile tetap satu baris (R3).
2. **Kepala**: chip ikon gauge 44px latar `--biru-50` + judul "Input Pembacaan Utility" 22 semibold + subjudul "Pencatatan meter dan konsumsi utilitas operasional." 13 `--ink-2`. Kanan (desktop) / di bawah judul (mobile): tombol outline "Riwayat Pembacaan" dengan ikon jam-putar (R3).
3. **Kartu konteks** (satu baris 2 kolom mobile, bukan 3 — shift dihapus): Tanggal Pembacaan (date picker, default hari ini, ikon kalender) · Waktu (time, default sekarang, ikon jam). Di bawahnya baris kecil: "Dicatat oleh {nama} · {role}" — pengganti informasi shift yang jujur (siapa mencatat, bukan shift apa).
4. **Empat seksi bernomor** (§3.2), urutan: 1 Listrik, 2 Air, 3 Gas, 4 Solar.
5. **Banner info** biru muda `--biru-50`, ikon info `--biru-700`, teks 13: "Pastikan angka meter adalah angka kumulatif dan tidak lebih kecil dari pembacaan sebelumnya. Gas dan Solar dicatat sebagai pemakaian langsung." (R3 diperluas agar aturan ORS terbaca di tempat input.)
6. **Bar aksi lengket** di atas bottom nav: tombol "Reset" outline (ikon putar-ulang) lebar 1/3 + tombol "Simpan Semua Pembacaan" solid `--biru-800` lebar 2/3 dengan ikon simpan (R3). Di desktop bar ini jadi baris biasa di akhir form, rata kanan.

### 3.2 Anatomi seksi (sama untuk keempatnya)

- Kartu putih radius `--r-kartu`, garis aksen kiri 3px warna utilitas (`--aksen-*`), padding 16px.
- Kepala seksi: chip ikon pastel 40px + judul "1. Listrik" 16 semibold (TANPA "(Electricity)") + badge status kanan + chevron collapse. Seksi bisa dilipat; default semua terbuka. Melipat tidak menghapus isi.
- **Badge status seksi** (hidup, berubah saat mengetik):
  - kosong sebagian: badge kuning "Belum Lengkap" (`--kuning-bg`/`--kuning`);
  - semua field wajib valid: badge hijau "Input Lengkap ✓" (`--hijau-bg`/`--hijau`, R3);
  - ada nilai tidak masuk akal (meter mundur, konsumsi > 3× rata-rata 7 hari): badge merah muda "Perlu Dicek" + pesan spesifik di bawah field. Merah di sini = kritis, diizinkan.
- Field: label 13 medium di atas, tanda wajib berupa asterisk `--emas-600` (bukan merah), input tinggi 48px radius `--r-input` border `--line-kuat`, angka rata kiri tabular, satuan sebagai sufiks tetap di dalam kanan input (`kWh`/`m³`/`kg`/`Liter`) berwarna `--ink-3` — satuan tidak bisa diketik/diubah.
- Di bawah tiap field meter: teks bantu 12 `--ink-3` "Sebelumnya: 12.260,00 · 11 Des 2026" — konteks yang membuat operator berani mengoreksi salah ketik. Bila belum ada data sebelumnya: "Belum ada pembacaan sebelumnya."
- **Panel Konsumsi** (kanan di desktop, di bawah field di mobile): latar `--hijau-bg` saat lengkap, `--biru-50` saat belum; label "Konsumsi" 12 `--ink-2`, angka 24 bold tabular + satuan 14, dan rincian kecil bila ada. Panel memperbarui diri secara langsung saat mengetik (tanpa tombol hitung). Saat belum lengkap panel menampilkan "—" bukan 0 (0 adalah data, — adalah belum ada).

### 3.3 Isi per seksi

| Seksi | Field | Hitungan panel | Validasi |
|---|---|---|---|
| 1. Listrik | Pembacaan WBP *, Pembacaan LWBP * (2 kolom) | Total Konsumsi kWh besar + rincian "(WBP: 320 · LWBP: 220)" — format R3; konsumsi = (baru−sebelumnya)×1000 per tarif | meter mundur → error "Angka WBP lebih kecil dari pembacaan sebelumnya (12.260,00). Periksa kembali." |
| 2. Air | Pembacaan Meter * (m³) | Konsumsi m³ = selisih | sama |
| 3. Gas | Pemakaian Gas * (kg) — label eksplisit "Pemakaian", bukan "Meter Reading" | Panel menampilkan kg yang sama + "Rata-rata 7 hari: {x} kg" sebagai pembanding | ≤0 error; >3× rata-rata → peringatan kuning, tetap bisa simpan setelah konfirmasi |
| 4. Solar | Pemakaian Solar * (Liter) — satu field, TANPA Pengisian/Penerimaan | Panel Liter + rata-rata 7 hari | sama seperti Gas; bila ada batas harian Solar yang diatur admin, panel menampilkan sisa batas dan badge kuning saat melewati 90% |

- Format ketik: terima koma desimal dan titik ribuan; tampilkan terformat saat blur (`12580` → `12.580,00`), jangan memformat ulang saat masih mengetik (kursor melompat = bug klasik). Keyboard mobile: `inputmode="decimal"`.
- **Simpan Semua**: aktif hanya bila ≥1 seksi lengkap dan tidak ada error; seksi kosong total dilewati (tidak memaksa isi semua — operator mungkin hanya mencatat listrik). Saat simpan: tombol loading, lalu toast hijau "Pembacaan tersimpan." + form kembali ke keadaan awal dengan "Sebelumnya" terbarui. Gagal jaringan: toast merah kritis + isi form TIDAK hilang.
- **Reset**: mengosongkan field isian saja (tanggal/waktu tetap), minta konfirmasi inline ("Kosongkan isian? [Ya, kosongkan] [Batal]") bila ada isian — bukan dialog modal.
- Meninggalkan halaman dengan isian belum tersimpan: peringatan bawaan browser (`beforeunload`) — data lapangan tidak boleh hilang karena salah ketuk nav.

---

## 4. Form pemakaian sparepart — pola R4

Alur utama: **pemakaian (Good Issue)**, bukan barang masuk. Judul halaman "Input Penggunaan Sparepart", breadcrumb "Sparepart › Input Penggunaan". Kepala sama pola §3.1 (chip ikon + judul + subjudul + tombol "Riwayat Pemakaian").

### 4.1 Kartu "Detail Pemakaian" (R4: "Detail Transaksi")

Titik hijau dekoratif di judul R4 diganti chip ikon kecil (no-slop: status dots dilarang; hallmark: decorative status dots dilarang).

| Field | Perilaku |
|---|---|
| Tanggal Pemakaian | date, default hari ini (R4) |
| Jenis Transaksi | terkunci tampilan "Pemakaian (Good Issue)" dengan ikon kotak-keluar; bila role Admin Sparepart/Administrator, jadi dropdown berisi Pemakaian / Barang Masuk / Penyesuaian Stok. Operator/SPV/Shift Leader tidak melihat pilihan lain |
| Kode / Nama Material * | **searchable**: satu field pencarian "Cari kode atau nama material…" ikon kaca pembesar (R4). Ketik ≥2 huruf → daftar hasil di bawah field (maks 8): nama material bold, di bawahnya kode + stok + satuan sebagai tiga chip kecil terpisah (BUKAN string titik-tengah R5). Stok 0 → chip stok merah muda "Stok 0". Navigasi keyboard ↑↓ + Enter; ketuk untuk memilih |
| Nama Material (readonly) | terisi otomatis sesudah memilih, latar `--bg`, teks `--ink` (R4: "Bearing 6205"). Sebelum memilih: placeholder "Terisi otomatis setelah material dipilih" |
| Jumlah * | stepper −/+ di kanan (target 44px) + ketik langsung, `inputmode="decimal"` (material bisa pecahan: 0,8 M di R5) |
| Satuan | **TERKUNCI** dari master material: field readonly latar `--bg` + ikon gembok kecil, BUKAN dropdown (menyimpang dari R4 atas keputusan owner). Sebelum material dipilih: "—" |
| Harga Satuan (Rp) | readonly dari master, latar `--bg` (operator tidak mengubah harga) |
| Total (Rp) | panel hijau muda angka bold tabular (R4: 7.500.000), hitung langsung Jumlah×Harga; "—" bila belum lengkap |
| Stok tersedia | baris info di bawah material terpilih: "Stok gudang 4000: 12 PCS" + sesudah pemakaian "→ tersisa 10 PCS". Bila jumlah > stok: pesan merah kritis "Jumlah melebihi stok tersedia (12 PCS)." dan tombol simpan nonaktif. Ini memperbaiki cacat R5 (stok 0 tetap bisa kirim) |
| Alasan Pemakaian * | teks bebas, placeholder "Contoh: penggantian bearing slicer" |
| Referensi Pekerjaan | teks bebas opsional, placeholder "Contoh: WO-2026-001" |
| Lampiran (Opsional) | baris R4 persis: ikon klip, "Lampiran (Opsional)" + "Upload dokumen pendukung (Maks 5MB)", tombol outline "Pilih File"; sesudah dipilih tampil nama file + tombol hapus |

- Supplier & No. PO (R4) hanya muncul bila Jenis = Barang Masuk (role admin). Tidak tampil di alur pemakaian — field tak relevan adalah slop.
- Bar aksi lengket sama §3.1: "Reset" + "Kirim Permintaan" (bila alur persetujuan aktif) / "Simpan Pemakaian" (bila role berhak langsung). Label tombol mengikuti alur nyata role (§5), bukan satu label untuk semua.
- Sesudah kirim: toast sukses + kartu ringkasan status "Menunggu persetujuan Admin Sparepart" dengan chip status kuning — status alur terlihat, bukan menghilang.

### 4.2 Riwayat di bawah form

Kartu riwayat (R5) diperbaiki: pencarian di atas, tiap baris = nama material 14 semibold (potong 1 baris ellipsis), baris kedua chip kode + jumlah+satuan, kanan harga tabular + badge status (Disetujui hijau / Menunggu kuning / Ditolak merah muda). Teks asal impor ("Riwayat Good Issue ORS · oleh ORS (impor)") DILARANG tampil; sumber data cukup chip kecil "ORS" bila memang perlu. Baris ketuk → detail.

---

## 5. Tampilan per role

Role dari akun login; tidak ada pemilih role/plant di UI (R2 ditolak untuk bagian ini). Prinsip: **sembunyikan yang tidak berhak, buramkan yang belum ada** — dua hal berbeda tidak dicampur. Modul belum dibangun (§2.3) buram untuk semua role termasuk Administrator. Fitur yang ada tapi di luar hak role: tidak ditampilkan (bukan diburamkan — memburamkan hak akses membocorkan struktur dan mengundang coba-coba).

| Kemampuan | Operator | Shift Leader | SPV | Admin Sparepart | Management / Dept Head | Administrator |
|---|---|---|---|---|---|---|
| Beranda | KPI utility + tugas input hari ini | + ringkasan shift berjalan | semua KPI + cost & budget | KPI stok + antrean persetujuan | KPI penuh + cost & budget + tren | semua |
| Input Utility | ✓ | ✓ | ✓ (koreksi) | — (lihat saja) | lihat saja | ✓ |
| Koreksi pembacaan lama | — | — | ✓ dengan alasan | — | — | ✓ dengan alasan |
| Input Penggunaan Sparepart | ✓ (permintaan) | ✓ (permintaan) | ✓ (permintaan) | ✓ langsung | — | ✓ langsung |
| Setujui/tolak Good Issue | — | — | — | ✓ | — | ✓ |
| Barang Masuk / Penyesuaian Stok | — | — | — | ✓ | — | ✓ |
| Master material & harga | lihat | lihat | lihat | ✓ ubah | lihat | ✓ ubah |
| Anggaran sparepart (atur) | — | — | lihat | lihat | ✓ atur | ✓ atur |
| Laporan & ekspor | laporan utility | + sparepart shift | semua | semua sparepart | semua | semua |
| Pengguna & Pengaturan | — | — | — | — | — | ✓ |
| Quick action tengah | Input Utility, Input Penggunaan | sama | sama | Input Penggunaan, Barang Masuk | tidak tampil (tombol tengah jadi Notifikasi)* | semua aksi |

\* Management/Dept Head bersifat memantau: tombol tengah tidak membuka form input. Keputusan perlu konfirmasi owner — alternatifnya tombol tengah tetap ada tapi sheet berisi "Lihat Laporan" + "Lihat Antrean Persetujuan". Spec memilih alternatif kedua agar geometri nav tidak berubah antar role (konsistensi UX Architect); catat sebagai keputusan terbuka O-1 di §8.

Perbedaan tampilan yang wajib terlihat (bukan hanya izin backend):

- **Sapaan Beranda** menyebut nama + role: "Selamat pagi, Alif" + chip role kecil "Administrator". Tanpa emoji (R1 emoji tangan ditolak, Hallmark Floor 11).
- **Operator/Shift Leader**: Beranda memimpin dengan kartu "Input Hari Ini" — checklist 4 utilitas dengan status sudah/belum dicatat hari ini; KPI cost & budget tidak tampil (bukan urusan operator).
- **SPV**: Beranda R1 penuh (KPI + cost & budget + utility), badge persetujuan tidak tampil (bukan penentu sparepart).
- **Admin Sparepart**: kartu antrean "Menunggu Persetujuan (n)" paling atas Beranda, ketuk → daftar dengan tombol Setujui/Tolak per baris (konfirmasi inline untuk Tolak + alasan wajib).
- **Management/Dept Head**: Beranda analitik — cost & budget besar, tren utility 30 hari, tanpa tombol input di mana pun; semua form terbuka mode baca (field readonly, bar aksi tidak ada, banner "Mode pantau — Anda tidak dapat mengubah data.").
- **Administrator**: semua + grup SYSTEM di sheet + banner kecil di Pengaturan bila ada akun belum ganti kata sandi awal.

---

## 6. Chart & grafik sekelas referensi

Referensi R1 memuat: ring persen budget, sparkline tren, panah tren persen, segmen periode. Spec ini menaikkan kelasnya jadi sistem chart yang jujur (no-slop: no fake charts; Hallmark Floor 8: no invented metric — chart tanpa data nyata tidak dirender, diganti empty state).

### 6.1 Aturan umum semua chart

- Render SVG buatan sendiri (tanpa library chart berat; ESS satu file Go). Sumbu: garis sumbu `--line`, gridline horizontal putus-putus sangat muda (maks 4), label sumbu 11px `--ink-3` tabular.
- Sumbu Y mulai dari 0 untuk bar; untuk line tren konsumsi boleh mulai dari min−10% TAPI wajib label nilai min/max terlihat (tidak menyesatkan diam-diam).
- Setiap titik data bisa diketuk/diarahkan: **tooltip** kartu kecil putih bayangan `--bayang`, isi: tanggal lengkap + nilai + satuan + selisih vs periode pembanding. Di mobile tooltip muncul di atas titik dan hilang saat ketuk di luar.
- Warna seri: biru `--biru-800` seri utama, emas `--emas-500` seri pembanding, warna aksen utilitas untuk chart per utilitas. Merah hanya untuk garis batas kritis (mis. batas harian Solar) dan titik yang melewati batas.
- Animasi masuk: garis digambar `stroke-dashoffset` 600ms sekali; bar tumbuh `transform:scaleY` dari bawah 400ms stagger 30ms. Reduced-motion: tampil langsung.
- Empty state: ikon chart garis `--ink-3` + "Belum ada data untuk periode ini." + tombol aksi bila relevan ("Input Pembacaan"). Tidak ada garis datar palsu.
- Aksesibilitas: tiap chart punya `<title>`/aria-label ringkasan ("Konsumsi listrik 7 hari terakhir, tertinggi 2.480 kWh pada Senin") + tabel data tersembunyi untuk pembaca layar.

### 6.2 Komponen spesifik

1. **Ring budget** (kartu Cost & Budget, R1): cincin SVG 96px, tebal 10px, track `--biru-100`, arc `--biru-800` (≤85%), `--emas-600` (86–100%), `--merah` (>100% = kritis). Tengah: persen 22 bold + "terpakai" 11 `--ink-2`. Animasi arc 700ms. Di samping: "Pengeluaran Aktual Rp18.500.000 dari anggaran Rp25.000.000", "Sisa Anggaran Rp6.500.000", badge status "Dalam Anggaran" hijau / "Melebihi Anggaran" merah muda, sparkline kanan, tautan "Lihat Detail →".
2. **Sparkline** (tile KPI & budget): 96×36, garis 2px warna seri, area bawah gradasi sangat muda warna sama (satu-satunya gradasi diizinkan — area chart, bukan dekorasi latar), titik akhir 3.5px, tanpa sumbu, tooltip per titik tetap berlaku. Data 14 hari terakhir.
3. **Panah tren** (tile utility R1): ▲/▼ segitiga SVG 10px + persen 1 desimal + "vs kemarin". Warna semantik konsumsi: naik = merah (konsumsi membengkak), turun = hijau. Untuk KPI baik-naik (WO completion kelak): naik = hijau. Arah warna mengikuti makna, bukan arah panah — ditulis eksplisit agar tidak terbalik saat implementasi. Bila data kemarin tidak ada: teks "— vs kemarin" abu, bukan 0%.
4. **Chart tren utility** (halaman Utility): line+area per utilitas dengan segmen periode "Hari Ini · Minggu Ini · Bulan Ini" (R1, segmen aktif solid biru teks putih, radius 10 — bukan pill melayang). Sumbu X: jam (hari ini) / nama hari singkat (minggu) / tanggal (bulan), maks 7 label agar tidak bertumpuk di 390px. Garis rata-rata putus-putus emas + label "Rata-rata". Titik tertinggi diberi label nilai langsung di chart.
5. **Bar perbandingan WBP vs LWBP**: bar berpasangan per hari, WBP biru, LWBP emas, legenda chip di atas chart, nilai di atas bar hanya untuk hari terakhir (sisanya tooltip) agar tidak ramai.
6. **Tile KPI Beranda** (R1, 4 tile rapat 2×2 mobile / 4 sejajar desktop): chip ikon pastel, label 2 baris maks, angka 26 bold count-up, panah tren, chevron kanan-bawah. Tile hanya untuk metrik nyata yang ada datanya hari ini: selama modul maintenance belum ada, tile R1 "Active Maintenance/Overdue PM/WO Completion" DIGANTI metrik nyata: Konsumsi Listrik Hari Ini, Pemakaian Gas Hari Ini, Stok Menipis (n material di bawah minimum), Menunggu Persetujuan (n). Dilarang menampilkan angka maintenance karangan (Hallmark Floor 8).
7. **Utility 4 kotak sejajar** (R1): di 390px menjadi grid 2×2 rapat (bukan 4 kolom sempit tak terbaca, bukan tumpukan 1 kolom panjang) — tiap kotak: chip ikon, nama, angka+satuan, rincian kecil (Listrik: "WBP 1.520 · LWBP 960" — satu-satunya meta titik-tengah yang diizinkan karena pasangan tarif), panah tren, chevron. Urutan tetap Listrik, Air, Gas, Solar di semua layar.

---

## 7. Pemetaan skill → aturan spesifik → keputusan

| Skill / role | Aturan spesifik (sumber) | Keputusan di spec ini |
|---|---|---|
| Hallmark | Floor 1: semua warna/font lewat token `:root`, tanpa literal di luar blok token | §1 blok token tunggal; implementasi dilarang hex lepas |
| Hallmark | Floor 2: jangan `transition:all`, jangan animasikan width/height/top/left | §1 gerak hanya transform/opacity/warna; indikator nav & sheet pakai transform |
| Hallmark | Floor 4: `overflow-x:clip` html+body, bukan hidden/100vw | §1 baris terakhir token |
| Hallmark | Floor 6: `:focus-visible` seketika di semua elemen interaktif | §1 state focus-visible outline biru offset 2 |
| Hallmark | Floor 7: fallback `prefers-reduced-motion`, konten terlihat tanpa JS | §1 + §6.1 animasi chart mati saat reduced-motion |
| Hallmark | Floor 8: jangan metrik/logo/testimoni karangan | §6.2.6 tile maintenance R1 diganti metrik nyata; chart kosong = empty state |
| Hallmark | Floor 9: jangan label tracked-caps | Label field sentence-case; satu waiver tercatat: label kategori sheet §2.3 meniru R2 |
| Hallmark | Floor 10: jangan meta string titik-tengah, titik status dekoratif | §0.1.3 + §4.1 chip terpisah mengganti string R5; §4 titik hijau R4 diganti chip ikon |
| Hallmark | Floor 11: jangan gradien ungu-biru, kartu-dalam-kartu, emoji ikon | Panel Konsumsi bukan kartu (§1); sapaan tanpa emoji (§5); gradasi hanya area sparkline (§6.2.2) |
| Hallmark | F15: satu gaya tombol primer, satu radius per level nesting | Tombol primer solid biru di mana-mana; skala radius §1 |
| no-slop-ui | Kartu radius 8–12, bayangan maks `0 2px 8px rgba(0,0,0,.08)`, border 1px | Diadopsi sebagian: border 1px + bayangan lembut §1. Radius kartu 16 mengikuti referensi owner R1/R3 (brief menang — impeccable); dicatat sebagai penyimpangan sadar, bukan kelalaian |
| no-slop-ui | Tanpa glassmorphism, gradien dekoratif, pill di mana-mana, glow | Nav & sheet solid putih; segmen periode radius 10; badge satu-satunya pill |
| no-slop-ui | Label di atas field selalu; fokus ring sederhana | §3.2/§4.1 label atas; fokus outline §1 |
| no-slop-ui | Tanpa badge nav kecuali data nyata; tanpa chart palsu pengisi ruang | §2.1 badge hanya hitungan nyata; §6.1 empty state |
| no-slop-ui | Transisi 100–200ms ease, tanpa bounce/transform hover | §1 140/220ms; press scale hanya saat ditekan (permintaan owner), bukan hover |
| no-slop-ui | Warna proyek yang ada lebih dulu, jangan kombinasikan acak | Biru/emas Sari Roti jadi token; pastel chip diturunkan dari R1/R3 |
| impeccable | Mode Operate: keterbacaan pindai & konsistensi mengalahkan ekspresi; brand hidup di detail presisi | Seluruh spec: densitas rapat terstruktur, brand di token/indikator emas, bukan dekorasi |
| impeccable | Brief menang atas selera: palet/referensi yang dipatok dihormati walau bertabrakan pola umum | Radius 16 & tombol tengah menonjol dipertahankan dari R1 walau no-slop melarang; konflik dicatat, bukan disembunyikan |
| impeccable | Verifikasi dengan melihat hasil render pada ukuran kirim | §8 gate screenshot 390px berdampingan referensi |
| bahasa-indonesia | Prosa Indonesia jelas, tidak menerjemahkan struktur Inggris kata demi kata; istilah teknis mapan boleh tetap | "Semua Modul", "Input Lengkap", "Menunggu Persetujuan"; "Work Orders/Assets/Handover" tetap karena istilah modul plant; format angka/tanggal Indonesia §1 |
| bahasa-indonesia | Register profesional konsisten; jangan gaya santai di konteks berisiko | Pesan error/validasi lugas spesifik menyebut angka pembanding (§3.3), tanpa candaan |
| UI Designer (agency-agents) | Design system dulu: token, komponen, state sebelum layar; WCAG AA bawaan | §1 fondasi mendahului §2–§6; kontras & target 44px di §1 |
| UI Designer | Handoff presisi: ukuran, state, QA implementasi | Geometri px di §2.1/§3.2/§6.2; gate QA §8 |
| UX Architect (agency-agents) | Arsitektur informasi dulu: nav utama 5–7, hierarki visual, pola interaksi konsisten | 5 slot nav §2; grouping modul §2.3; satu IA untuk mobile sidebar desktop §2.1 |
| UX Architect | Fondasi CSS variabel + breakpoint mobile-first agar developer tanpa keputusan arsitektur tersisa | Token §1; breakpoint 1024 sidebar; keputusan terbuka dipisah eksplisit §8 |

---

## 8. Gate penerimaan & keputusan terbuka

Implementasi dinyatakan selesai hanya bila semua ini terbukti (bukan klaim):

1. Screenshot mobile 390px: Beranda, sheet quick action, sheet Semua Modul, form Utility terisi, form Sparepart terpilih material — dilihat berdampingan dengan R1–R4.
2. Uji fungsi nyata: login per role (minimal Operator, Admin Sparepart, Administrator), input utility tersimpan dan panel konsumsi benar (Listrik ×1000, Gas kg, Solar Liter, tanpa shift di mana pun), pemakaian sparepart stok 0 tertolak, modul terkunci menampilkan toast.
3. Tidak ada pola R5 yang tersisa: pill nav raksasa, string meta titik-tengah (selain pasangan WBP·LWBP), teks "(impor)" di UI, tombol kirim aktif saat stok 0.
4. Merah hanya muncul di: panah tren naik-konsumsi, badge hitungan, status kritis/error, arc budget >100%, garis batas kritis chart. Temuan merah di tempat lain = gagal.

Keputusan terbuka untuk owner:
- **O-1** (§5): isi sheet quick action untuk Management/Dept Head — spec memilih "Lihat Laporan + Lihat Antrean Persetujuan" agar geometri nav seragam.
- **O-2**: POC di sheet Semua Modul aktif atau terkunci pada rilis ini, tergantung kesiapan backend POC.
- **O-3**: batas harian Solar (nilai Liter) belum ditetapkan owner; panel §3.3 siap menampilkannya begitu nilai ada.
