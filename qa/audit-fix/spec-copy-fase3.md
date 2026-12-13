# ESS — Spec Copy Fase 3: Kamus Final, Normalisasi Tampilan Master, Empty/Error, Tombol

Peran: Copy ESS Fase 3. Tanggal: 13 Desember 2026 (WITA).
Lingkup: **spesifikasi saja — dokumen ini tidak mengubah `main.go` maupun data induk.**
Acuan: ESS v1.6.0 (`changelog.txt` baris 2), kamus `ux-copy-fase1.md` §B + `ux-copy-fase2.md`
§A (keduanya tetap mengikat; dokumen ini adalah versi final gabungannya untuk Fase 3),
temuan L1 (bahasa campur) dan L2 (data master kotor tampil apa adanya), serta grep
`main.go` (8.054 baris) dan berkas impor ORS `qa/ors-import/` pada 13 Des 2026.
Nomor baris = lokasi string lama saat spec ditulis, bukan janji baris tetap.

Aturan tetap yang tidak dibuka lagi: CM/PM/WO **HOLD** (tidak ada copy/menu/placeholder);
data tidak diarang; tanggal-jam tampil WITA; rumus terverifikasi tidak disentuh copy.

## Format laporan owner — 7 poin

### 1. Tujuan
Satu kamus istilah final yang berlaku di **semua** permukaan — 16 layar, lonceng/notifikasi
server, toast, dialog, aria-label, ekspor CSV/XLSX/PDF/cetak, template impor, dan Catatan
perubahan — ditambah aturan normalisasi **tampilan** untuk nama/satuan master yang kotor
(L2) tanpa mengubah data induk diam-diam. Integrator tinggal menempel string dari dokumen
ini; tidak ada keputusan istilah yang tersisa untuk ditafsir di tengah implementasi.

### 2. Temuan / akar masalah (bukti grep `main.go` v1.6.0)
Fase 1–2 sudah menutup sebagian besar L1. Sisa yang terbukti hari ini:

| Istilah terlarang tampil | Sisa di `main.go` | Lokasi |
|---|---|---|
| Good Issue | 1 | 2178 subjudul kartu Laporan "Good Issue tercatat" |
| Management / Dept Head (peran tampil) | 3 | 2207 opsi peran, 2402 `roleName()`, 4376 label peran server |
| Import (bukan Impor) di teks tampil | 6 | 3665 konfirmasi Administrator, 4138 konfirmasi NIK, 4139 "Mengimport…", 4146 "Import gagal", 4149 "Hasil import", 4156 "Import selesai" |
| Export (bukan Unduh/Ekspor) | 2 tampil | 3974 "Export gagal", 3980 `featureMissing(e,'Export …')` (3955 komentar, tidak tampil) |
| Kosong (untuk stok habis) | 1 | 1948 subjudul Monitoring "Kosong dan menipis, Gudang 4000" |
| login (bukan masuk) | 4 tampil | 1872, 2209 placeholder, 3589 dialog sandi awal, 3663 pesan (4603 komentar) |
| Empty state pencarian tanpa kata kunci | 1 | 4034 pencarian global "Tidak ada hasil." (M4 belum tuntas di permukaan ini) |
| **Total baris-hit istilah terlarang tampil** | **18** | di atas, tanpa komentar kode |

Yang sudah bersih di `main.go` (0 hit): `This Month`, `Ringkasan Management`,
`Thermometer`, `Stok kosong`, dan seluruh ejaan kotor L2 (`Scheneid`, `Mudulation`,
`GURINDA`, `CLEANNING`, `Dixcell`, `Kirsbow`, `Exellent`, `Watter`, `oC`, `grm`).
Artinya L2 **bukan** string kode — ia hidup di data master hasil impor ORS dan tampil
karena UI mencetak nama/satuan mentah. Bukti di berkas sumber impor:
`qa/ors-import/tools.csv` baris 2–11 memuat `Dixcell`, `Kirsbow`, `Exellent`,
`Thermometer Tusuk`, `Watter Cooler1`, `0~10oC`, `3000grm`, `0~50Kg`, `Automative`;
`qa/ors-import/calibration-schedule.csv` baris 2–15 memuat status mentah `This Month`.
`ess-data.json` lokal tidak memuat ejaan kotor itu (0 hit) — data live di server yang
memuatnya; spec ini karena itu mengatur lapisan tampilan, bukan membersihkan berkas lokal.

Tiga akar struktural, bukan sekadar salah ketik:
1. **Nama/satuan mentah dicetak langsung di beberapa permukaan** sehingga perbaikan kamus
   di satu layar tidak menular: ekspor harian memakai `m.Name, m.Unit` mentah
   (5465, 5484 — "LPG Usage", "Kg", "M3", "Kwh" ikut ke berkas), ekspor bulanan memakai
   label meter tetapi satuan tetap mentah (5562), notifikasi server memakai `v.Name`
   mentah (440, 443 — nama alat kalibrasi apa adanya), status ekspor mentah
   `BELUM_DIISI`/`SUSPECT`/`OK` (5465, 5466, 5484, 5504, 5506), satuan laporan `Mmbtu`
   (36 hit, termasuk judul kolom ekspor 5454–5476).
2. **Seed master berbahasa Inggris** (249–253: "PDAM Produksi", "LPG Usage",
   "Solar Usage", satuan `M3/Kg/Kwh`, tipe `Flow Meter/Usage`). Label tampilan sudah ada
   (`METER_LABEL` 2344, `meterLabelGo` 371, `unitLabel()` 2343) tetapi tidak dipakai
   semua permukaan — lihat akar 1.
3. **Dua redaksi untuk benda yang sama masih hidup**: peran "Management" vs kartu
   "Ringkasan manajemen"; "Impor data" (2227) vs "Import daftar NIK" (4138);
   "Unduh Excel" (2149) vs tombol "CSV"/"PDF" tanpa kata kerja (2148, 2150);
   placeholder berupa instruksi ("Ketik kode atau nama material", "Boleh dikosongkan",
   "Kosongkan bila harga tidak berubah") alih-alih contoh.

### 3. Keputusan
1. **Kamus §A final dan mengikat.** Satu benda satu nama di layar, notifikasi, toast,
   dialog, aria, ekspor, template, audit. Nama lama hanya hidup sebagai alias
   pencarian/impor dan kunci data (`management`, `issues`, `PENDING`, …) — tidak tampil.
2. **Normalisasi L2 adalah lapisan tampilan satu pintu** (§C): fungsi tampil nama/satuan
   yang sama dipakai klien dan server (notifikasi/ekspor/audit). Data induk tidak
   ditulis ulang; ejaan asli tetap bisa dicari; daftar ejaan kotor dilaporkan ke owner
   untuk dibetulkan di sumbernya, bukan diubah diam-diam oleh aplikasi.
3. **Merek tidak ditebak diam-diam.** Peta ejaan §C membedakan koreksi pasti
   (kata umum/satuan) dari koreksi merek yang menunggu konfirmasi owner
   (`Dixcell→Dixell`, `Kirsbow→Krisbow`, `Exellent→Excellent`, `Scheneid→Schneider`,
   `And→A&D`). Sampai dikonfirmasi, tampilan memakai peta usulan ini dan barisnya masuk
   daftar laporan owner; bila owner menolak, satu baris peta dicabut, data tidak berubah.
4. **Sentence case** untuk judul kartu, tombol, pill, dan pesan; **nama modul** tetap
   seperti kamus (Stok Sparepart, Riwayat Pemakaian, Perlu perhatian). Tidak ada campuran
   "Biaya Sparepart" (kartu) di samping "Ringkasan manajemen" — kartu mengikuti sentence
   case: "Biaya sparepart", "Pemakaian utility".
5. **Tombol diawali kata kerja** (§E); tab periode (Hari/Minggu/Bulan) dan nav modul
   (Stok, Pemakaian) adalah pemilih, bukan tombol aksi, dan tetap kata benda.
6. **Empty ≠ error ≠ memuat** (§D): tiga redaksi berbeda di setiap daftar; pencarian
   kosong selalu menyebut kata kunci dan menawarkan jalan keluar (menutup sisa M4 di
   pencarian global 4034).

### 4. Spesifikasi

#### A. Kamus istilah ESS final (mengikat semua permukaan)

Prinsip: istilah bahasa kerja plant dipertahankan (Utility, Monitoring, POC, SPV, SPV/Shift
Leader, LWBP/WBP, Gudang 4000, opname, chiller); yang punya padanan kerja jelas diganti;
sentence case; tombol kata kerja.

**Benda & modul**

| Istilah final (tampil) | Arti persis | Dilarang tampil |
|---|---|---|
| Beranda · Monitoring · Laporan · Lainnya · Semua modul · Input cepat | Nav bawah + sheet | Dashboard, Home, Menu utama |
| Perlu perhatian | Antrean tindakan + panel lonceng + halaman `#peringatan` | Peringatan, Notifikasi (sebagai judul panel) |
| Pemakaian utility · Input Utility · Riwayat Utility | Meter air/listrik/gas/solar | Utility Usage, Meteran |
| Air PDAM · Gas LPG · Solar · Listrik WBP · Listrik LWBP | Nama meter tampil (id 1–5), ringkas Beranda: LWBP/WBP/Air PDAM/Gas LPG | PDAM Produksi, LPG Usage, Solar Usage |
| Pemakaian Gas LPG | Label penuh meter gas di form/laporan; ringkas "Gas LPG", satuan kg | LPG Usage |
| POC · Hasil produksi, pcs | Produksi harian | Output, Production |
| Stok Sparepart · Stok material | Daftar stok Gudang 4000 | Inventory, Stock list |
| Stok tercatat / Stok tersedia / Sudah dipesan | Tercatat = di sistem; tersedia = tercatat − permintaan Menunggu; sudah dipesan = bagian terikat permintaan itu | On hand, reservasi (tampil), menyebut tercatat sebagai tersedia |
| Stok habis (tersedia ≤0) · Stok menipis (1–5) · Stok kurang (diminta > tercatat) | Satu kata per keadaan di KPI, pill, antrean, notifikasi | Stok kosong, Kosong dan menipis, empty stock |
| Stok awal · Angka awal meter | Stok saat material pertama dicatat; titik awal pembacaan meter. Dua benda berbeda, tidak disingkat sama | Initial stock, saldo awal, baseline (tampil) |
| Input Stok · Barang masuk · Penyesuaian stok (opname) | Penambahan & penyamaan stok oleh Admin Sparepart | Stock in, adjustment, koreksi stok bergantian |
| Pemakaian Sparepart · Permintaan pemakaian · Riwayat Pemakaian | Benda yang diminta operator, diputuskan Admin Sparepart | Good Issue (semua permukaan; alias cari/impor saja) |
| Persetujuan pengeluaran | Keputusan Setujui yang mengurangi stok tercatat | Approve issue, posting |
| Harga satuan · Harga satuan belum ditetapkan · Nilai pemakaian · Nilai stok | Rp/{satuan}; belum ditetapkan tampil "—" + label, bukan Rp0 | Harga terakhir (label), unit price, Rp0 untuk belum ditetapkan |
| Anggaran bulanan (sparepart) · Anggaran bulanan belum diatur | Batas pengeluaran bulanan; belum diatur = keadaan netral | Budget, persen anggaran dari basis lain |
| Tarif · Tarif belum ditetapkan | Rp/kWh, Rp/m³, Rp/kg, Rp/Liter, selalu bersatuan | Rate, tarif tanpa satuan |
| Basis perbandingan | Rentang pembanding persis di label+aria: "dibanding 1–13 November 2026" | "dari bulan lalu" polos untuk bulan berjalan |
| Kalibrasi · Daftar alat · Jadwal kalibrasi · Periode {bulan tahun} | Periode selalu nama bulan Indonesia + tahun; relatif = pill terpisah Terlambat/Bulan ini/Terjadwal/Selesai | This Month, 2026-12 mentah, Thermometer |
| Termometer tusuk · Termohigrometer · Timbangan digital · Jam digital · Chiller · Pendingin air | Nama alat generik tampil (alias cari: Thermometer, Thermohygrometer, Water Cooler) | Thermometer, Thermohygrometer, Watter Cooler |
| Pengguna · Buat akun · Kata sandi awal | Akun NIK | User, password, login pertama |
| Impor data · Pratinjau impor · Baris siap/duplikat/ditolak · Impor daftar NIK | Dua langkah: pratinjau dulu, duplikat dilewati tidak menimpa | Import, preview, upload, baris valid/OK/error |
| Pengaturan · Catatan perubahan | Layar Administrator | Settings, audit log (tampil), history |
| Ringkasan manajemen | Kartu Laporan + aria-label | Ringkasan Management |
| Masuk · Keluar · Kata sandi · Lupa kata sandi? | Sesi pengguna | Login, logout, password |
| Unduh laporan · Unduh CSV/Excel/PDF · Cetak | Ekspor berkas | Export, download, tombol "CSV"/"PDF" polos |
| Peran: Operator · Shift Leader · SPV · Admin Sparepart · **Manajemen / Dept Head** · Administrator | Label peran tampil; kunci data `management` tidak berubah | Management / Dept Head |

**Keadaan & status (pill, notifikasi, ekspor — satu kata di mana pun)**

| Kunci data | Tampil | Dilarang |
|---|---|---|
| PENDING | Menunggu persetujuan (pill ringkas "Menunggu" hanya bila judul sudah menyebut persetujuan) | Pending |
| APPROVED / REJECTED | Disetujui / Ditolak | Approved, Rejected |
| OK (pembacaan) | Normal | OK |
| SUSPECT / SPIKE / IDENTICAL_REPEAT | Perlu dicek | SUSPECT, anomali (sebagai label) |
| BASELINE | Angka awal | Baseline |
| BELUM_DIISI / belum ada baris | Belum diisi | BELUM_DIISI, kosong, Rp0 |
| TERLAMBAT / JATUH_TEMPO (kalibrasi) | Terlambat / Jatuh tempo (+ pill Bulan ini bila periode = bulan berjalan) | This Month, overdue |
| aktif / tidak aktif (alat, akun, material) | Aktif / Tidak aktif | Inactive, disabled |
| dibuat / dilewati / ditolak (impor NIK) | Dibuat / Dilewati / Ditolak (sentence case pill) | status mentah huruf kecil apa adanya |

**Satuan tampil (satu bentuk di layar, notifikasi, ekspor, template)**

| Tampil | Diterima dari data/impor (alias) | Catatan |
|---|---|---|
| kg | Kg, KG, kilo | Gas LPG, material |
| g | grm, gram, gr, G | Kapasitas timbangan: `3000grm` → `3.000 g` |
| °C | oC, OC, degC, C (sesudah angka rentang suhu) | `0~10oC` → `0–10 °C`; `~` rentang menjadi `–` |
| m³ | M3, m3, kubik | Air PDAM |
| kWh | Kwh, KWH | Listrik WBP/LWBP |
| Liter | L, LTR, ltr | Solar; tarif Rp/Liter (bukan Rp/L) |
| pcs | PCS, Pcs, pc | POC dan material; huruf kecil semua permukaan |
| MMBtu | Mmbtu, MMBTU, mmbtu | Kolom laporan gas: "Pemakaian (MMBtu)" |
| %RH | %RH, RH% | Kelembapan termohigrometer |
| Rp1.234.567 · 1,5 kg · naik 4,2% | — | Rupiah penuh, desimal koma, persen 1 desimal |

#### B. String sebelum → sesudah per rute

Hanya string yang berubah; string yang tidak disebut dipertahankan apa adanya.
"—" pada kolom sebelum = string baru yang belum ada.

**Global (topbar, nav, sheet, dialog, toast)**
| Sebelum (lokasi) | Sesudah |
|---|---|
| Pencarian global kosong: "Tidak ada hasil." (4034) | Judul `Tidak ada hasil untuk '{kata kunci}'`, isi `Coba nama modul, misalnya Kalibrasi, atau kode material.`, tombol **Hapus pencarian** |
| "Ketik minimal 2 huruf." (4029) | `Ketik minimal 2 huruf. Contoh: kode material atau nama modul.` |
| Dialog umum tombol "Simpan" (2319, 3508) | Kata kerja + benda per dialog: **Simpan koreksi**, **Simpan harga satuan**, **Setujui permintaan**, **Tolak permintaan**; "Simpan" polos hanya bila judul dialog sudah menyebut bendanya |
| "Terjadi kesalahan. Coba lagi." (2388) | `Tidak bisa diproses. Periksa koneksi, lalu coba lagi.` (tetap tanpa "Oops", tanpa tanda seru) |
| `not found` (404 server, 9 hit) | `Data tidak ditemukan. Muat ulang halaman, lalu coba lagi.` — tidak pernah tampil mentah ke operator |
| Placeholder instruksi: "Ketik kode atau nama material", "Boleh dikosongkan", "Alasan penyesuaian" | Contoh isi: `Contoh: G5102326 atau gerinda`; opsional disebut di label: `Referensi pekerjaan (boleh dikosongkan)` + placeholder contoh; label tidak diulang jadi placeholder |

**Login**
| Sebelum | Sesudah |
|---|---|
| "…wajib diganti lagi saat login pertama." (1872); placeholder "Minimal 8 karakter, wajib diganti saat login pertama" (2209) | `…wajib diganti lagi saat pertama masuk.`; placeholder contoh tidak memuat aturan — aturan jadi teks bantuan: `Minimal 10 karakter. Wajib diganti saat pertama masuk.` (samakan 8→10 dengan aturan sandi awal v1.5.0) |
| Dialog sandi awal "Ini login pertama dengan kata sandi awal…" (3589); "…menggantinya saat login pertama." (3663) | `Ini pertama kali Anda masuk dengan kata sandi awal dari Administrator. Buat kata sandi baru Anda sendiri (minimal 10 karakter) untuk melanjutkan.` / `…menggantinya saat pertama masuk.` |

**`#beranda`**
| Sebelum | Sesudah |
|---|---|
| Kartu "Biaya Sparepart" / "Pemakaian Utility" (1908, 1912) | `Biaya sparepart` / `Pemakaian utility` (sentence case kartu; aria sama) |
| Tautan "Lihat semua" (1921); popover lonceng "Lihat semua peringatan" (4021) | `Lihat semua perhatian` (tujuan disebut; dua "Lihat semua" dalam satu layar dilarang) |

**`#monitoring`**
| Sebelum | Sesudah |
|---|---|
| Subjudul "Kosong dan menipis, Gudang 4000" (1948) | `Stok habis dan menipis, Gudang 4000` |
| "Ketuk meter untuk melihat tren" (1936) | `Ketuk meter untuk melihat tren.` (titik konsisten dengan subjudul lain) |

**`#utility-input` · `#utility-riwayat` · `#poc`**
| Sebelum | Sesudah |
|---|---|
| Tombol "Riwayat" (1955) | **Lihat riwayat** |
| Tombol "Kosongkan" (1973) + konfirmasi "Kosongkan semua isian utility?" (3484) | **Kosongkan isian**; judul konfirmasi `Kosongkan semua isian utility?`, isi `Angka yang sudah diketik dihapus. Data tersimpan tidak berubah.`, tombol **Kosongkan isian** / **Batal** |
| Konfirmasi lonjakan "…pemakaian jauh di atas biasanya. Tetap simpan semua?" (3403) | Judul `Pemakaian jauh di atas biasanya`, isi `{N} pemakaian jauh di atas biasanya. Periksa angka meternya. Tetap simpan semua?`, tombol **Tetap simpan** / **Periksa lagi** |
| Tombol baris "Koreksi" (3124) | **Koreksi angka** (utility) / **Koreksi POC**; dialog tetap "Koreksi angka meter" + **Simpan koreksi** |
| Empty riwayat "Belum ada angka meter utility." (3124, 3477) | `Belum ada pembacaan tercatat.` / per tanggal `Belum ada pembacaan pada tanggal ini.` + tombol **Input utility** bila peran boleh |
| Label "Hasil produksi, pcs" + placeholder "Jumlah pcs hari ini" | Label tetap; placeholder contoh `Contoh: 12.500` |

**`#sparepart` · `#sparepart-input` · `#sparepart-pakai` · `#sparepart-riwayat`**
| Sebelum | Sesudah |
|---|---|
| Nama/satuan material mentah di daftar, combo, info, konfirmasi (3145, 4122, 4244) | Lewat normalisasi §C di semua permukaan itu; konfirmasi barang masuk/penyesuaian memakai nama tampil + satuan tampil |
| Combo kosong: `Tidak ada material cocok dengan "{q}".` (4168) | `Tidak ada hasil untuk '{q}'. Periksa ejaan kode atau nama material.` + **Hapus pencarian** (pola M4 yang sama) |
| Konfirmasi setujui/tolak generik (3159) | Redaksi Fase 2 §B3 persis: judul `Setujui permintaan {nama}?`, isi menyebut jumlah, stok sebelum→sesudah, nilai; tombol **Setujui permintaan** / **Batal** (tolak: **Tolak permintaan**) |
| Placeholder harga "Kosongkan bila harga tidak berubah" (2037) | Bantuan di bawah field: `Kosongkan bila harga tidak berubah. Harga ini menjadi harga satuan material.` placeholder contoh `Contoh: 75.000` |

**`#peringatan` + lonceng + notifikasi server (`/api/notifications`)**
| Sebelum | Sesudah |
|---|---|
| Judul notifikasi kalibrasi memakai nama alat mentah (440, 443) | Nama alat lewat normalisasi §C: `{kode} kalibrasi terlambat {N} hari`, meta `{nama tampil}, periode {bulan tahun}, jatuh tempo {tanggal}` |
| Meta anomali satuan mentah `r.Unit` (465) | Satuan tampil §A: `Pemakaian {nilai} {satuan tampil}` |
| "Pemakaian sparepart menunggu persetujuan: {material mentah}" (472) | Material tampil §C; meta `{jumlah} {satuan}, {nilai \| nilai belum dihitung}, Gudang 4000` |
| "Stok habis: {nama mentah}" (479) | Nama tampil §C; meta `{kode} · perlu barang masuk dari Admin Sparepart` |

**`#laporan` + ekspor**
| Sebelum | Sesudah |
|---|---|
| Subjudul "Good Issue tercatat" (2178) | `Permintaan pemakaian tercatat` |
| Tautan "Riwayat" kartu pemakaian terakhir | **Lihat riwayat pemakaian** |
| Tombol "CSV" / "PDF" (2148, 2150) | **Unduh CSV** / **Unduh PDF** (sejajar **Unduh Excel**, **Cetak**) |
| "Export gagal ({status})" (3974), "Export {label} belum tersedia…" (3980) | `Laporan tidak bisa dibuat. Coba lagi.` / `Unduh {label} belum tersedia di server. Data tidak diubah.` |
| Ekspor harian: nama meter + satuan mentah, status `BELUM_DIISI/SUSPECT/OK` (5465–5506) | Nama meter tampil §A, satuan tampil, status tampil §A (`Belum diisi`, `Perlu dicek`, `Normal`, `Disetujui`); judul `Laporan Harian ESS {tanggal}` tetap |
| Ekspor bulanan: satuan mentah (5562), kolom `Pemakaian (Mmbtu)` | Satuan tampil; kolom `Pemakaian (MMBtu)`, `Total (MMBtu)` |
| Nama berkas `laporan-daily-…` / `laporan-monthly-…` (6794) | `laporan-harian-{tanggal}` / `laporan-bulanan-{bulan}` (nama berkas adalah permukaan tampil) |

**`#kalibrasi`**
| Sebelum | Sesudah |
|---|---|
| Nama alat, merek, rentang, resolusi mentah dari master | Semua lewat normalisasi §C; contoh baris: `AUP-14003 · Termometer tusuk — Produksi`, meta `Suhu · merek HANNA HI98501/30C291 · rentang −50–150 °C · resolusi 0,1 °C` |
| Status jadwal mentah dari impor (`This Month`) | Tidak pernah tampil; periode + pill §A (sudah berlaku v1.5.0, ditegaskan untuk template contoh) |

**`#pengguna`**
| Sebelum | Sesudah |
|---|---|
| Opsi peran "Management / Dept Head" (2207) | `Manajemen / Dept Head` |
| Konfirmasi Administrator "…mengelola pengguna, import, pengaturan…" (3665) | `Buat {NIK} sebagai Administrator? Administrator bisa mengelola pengguna, impor data, pengaturan, dan catatan perubahan.` tombol **Buat Administrator** / **Batal** |
| "Import daftar NIK dari {berkas}?" (4138), "Mengimport…" (4139), "Import gagal" (4146), "Hasil import, …" (4149), "Import selesai…" (4156) | `Impor daftar NIK dari {berkas}? NIK yang sudah ada dilewati.` tombol **Impor daftar NIK**; berjalan `Mengimpor…`; gagal `Impor gagal ({status}). Periksa berkasnya, lalu coba lagi.`; hasil `Hasil impor, {N} akun dibuat dari {total} baris`; selesai `Impor selesai. Kata sandi awal yang dibuatkan acak hanya tampil di hasil ini. Catat dan sampaikan ke pengguna.` |
| Pill hasil NIK huruf kecil mentah (4153) | `Dibuat` / `Dilewati` / `Ditolak` |
| Empty cari "Tidak ada pengguna yang cocok." (3624) | Pola M4: `Tidak ada hasil untuk '{q}'.` + **Hapus pencarian** |

**`#import` (Impor data) · `#pengaturan` · `#audit`**
| Sebelum | Sesudah |
|---|---|
| Contoh template kalibrasi/status mentah apa pun | Contoh memakai istilah kamus: periode `2026-11`, status tidak dicontohkan sebagai `This Month` |
| Pratinjau/hasil impor nama material/alat mentah | Nama tampil §C di baris siap/duplikat/ditolak; bila ejaan dibetulkan tampilannya, meta baris: `ditampilkan sebagai "{nama tampil}"` |
| Empty cari audit "Tidak ada catatan yang cocok." (3848) | Pola M4 + **Hapus pencarian** |
| Label audit fallback dari kunci mentah (3800, 5826: `setujui_good_issue` → "Setujui good issue" bila label hilang) | Fallback dilarang menampilkan kunci: label tak dikenal tampil `Perubahan tercatat` + kunci hanya di meta Administrator; peta label klien (3787) dan server (5800) wajib identik |
| Entitas audit material nama mentah (3809, 5833) | Nama tampil §C: `Material {kode} — {nama tampil}` |

#### C. Normalisasi tampilan master (L2) — aturan mengikat

**Mekanisme**
1. Satu fungsi tampil nama + satu fungsi tampil satuan, cermin persis di klien dan
   server. Dipakai di: daftar stok, combo, form, riwayat, antrean, lonceng, notifikasi
   server, laporan layar, ekspor CSV/XLSX/PDF/cetak, pratinjau/hasil impor, Catatan
   perubahan, aria-label. Tidak ada permukaan yang mencetak `name/unit/brand/range`
   mentah langsung (menutup akar 1 §2).
2. **Data induk tidak diubah**: tidak ada tulis-balik, tidak ada migrasi diam-diam,
   kode material/alat dan kunci data tetap. Pencarian menerima ejaan asli **dan**
   ejaan tampil (`thermometer` dan `termometer` sama-sama ketemu; `watter` dan
   `pendingin air` sama-sama ketemu).
3. Penggantian per **token utuh**, tidak peka huruf besar/kecil, mempertahankan pola
   kapitalisasi token asal (`GURINDA`→`GERINDA`, `Gerinda` tetap). Kode model, nomor
   seri, dan angka tidak disentuh. Nama ALL-CAPS material tidak di-title-case paksa.
4. Spasi/angka menempel dirapikan hanya pada pola alat yang dikenal:
   `Cooler1`→`Cooler 1`, `3000grm`→`3.000 g`, rentang `0~10oC`→`0–10 °C`,
   `0-50oC/10-90%RH`→`0–50 °C / 10–90 %RH`, `50Kg (range 5~50KG)`→`50 kg (rentang 5–50 kg)`.
   Kata Inggris `range` dalam rentang tampil menjadi `rentang`.
5. Administrator melihat ejaan asli sebagai meta kecil di detail alat/material:
   `Nama di data induk: {asli}` — untuk penelusuran dan pembetulan di sumber.
   Operator/peran lain tidak melihatnya.
6. **Laporan ke owner**: setiap impor yang memuat token peta §C menghasilkan daftar
   `kode · ejaan di data induk → tampil sebagai` di hasil impor (Administrator) untuk
   diteruskan ke owner/pemilik master ORS. Aplikasi tidak membetulkan sumbernya sendiri.

**Peta ejaan → tampil**

| Di data induk | Tampil | Jenis |
|---|---|---|
| Thermometer (Tusuk) | Termometer (tusuk) | pasti — kata umum |
| Thermohygrometer | Termohigrometer | pasti |
| Temperature (parameter berdiri sendiri) | Suhu | pasti |
| Watter Cooler / Water Cooler | Pendingin air (alias cari: water cooler, watter) | pasti |
| GURINDA | GERINDA | pasti |
| CLEANNING | CLEANING (glosarium cari: pembersih) | pasti |
| Mudulation | Modulation; bila berdiri sendiri sebagai keterangan: Modulasi | pasti ejaan, bentuk akhir ikut konteks |
| Automative | Automotive | pasti (terbukti `tools.csv` baris 11) |
| Scheneid | Schneider | **merek — konfirmasi owner** |
| Dixcell | Dixell | **merek — konfirmasi owner** |
| Kirsbow | Krisbow | **merek — konfirmasi owner** |
| Exellent | Excellent | **merek — konfirmasi owner** |
| And (merek timbangan, mis. `And GE-3000`) | A&D | **merek — jangan tampil sebelum owner konfirmasi**; sampai itu tampil apa adanya + masuk laporan owner |
| Hanna / Gea / Sorema / Makita / SMC / SKF | HANNA / GEA / Sorema / Makita / SMC / SKF (kapitalisasi merek dikenal) | pasti |
| oC · grm · Kg/KG · M3 · Kwh · PCS · Mmbtu | °C · g · kg · m³ · kWh · pcs · MMBtu | pasti — satuan §A |

Token baru yang ditemukan di impor berikutnya tidak ditebak aplikasi: tampil apa adanya,
masuk laporan owner, dan hanya masuk peta setelah owner/coordinator mengesahkan barisnya.

#### D. Empty / error / memuat — teks persis per permukaan

Pola umum (semua daftar): memuat `Memuat {benda}…`; kosong-beneran menyebut benda +
langkah berikut; gagal `{Benda} tidak bisa dimuat. Periksa koneksi, lalu coba lagi.` +
tombol **Coba lagi** (bukan **Muat ulang** untuk kegagalan; **Muat ulang** hanya tombol
sukarela di kepala kartu Kalibrasi/Pengguna/Pengaturan/Audit). Dilarang kosong palsu saat
gagal muat, spinner tanpa teks, dan "Tidak ada hasil." tanpa kata kunci.

| Permukaan | Kosong (bukan karena cari/filter) | Cari/filter kosong | Gagal |
|---|---|---|---|
| Beranda antrean | `Semua tercatat. Tidak ada yang menunggu tindakan.` | — | `Perlu perhatian tidak bisa dimuat.` + **Coba lagi** |
| Monitoring | `Belum ada pembacaan hari ini. Input lewat tombol Input.` · stok: `Tidak ada stok habis atau menipis.` | — | `Data monitoring tidak bisa dimuat. Periksa koneksi, lalu coba lagi.` + **Coba lagi** |
| Input Utility | `Belum ada meter tercatat. Hubungi Administrator.` | — | Per field (meter mundur, Fase 1 §B H3 persis); gagal simpan: pesan server + isian dipertahankan |
| Riwayat Utility | `Belum ada pembacaan tercatat.` + **Input utility** (peran input) | M4: `Tidak ada hasil untuk '{q}'. Periksa nama meter atau tanggalnya.` + **Hapus pencarian** | `Riwayat utility tidak bisa dimuat. …` + **Coba lagi** |
| POC | `POC hari ini belum diisi.` · riwayat `Belum ada POC tercatat.` | — | Di field: `Hasil produksi harus bilangan bulat lebih dari 0 pcs.` |
| Stok Sparepart | `Belum ada material tercatat.` + jalan keluar per peran (Fase 2 §G) | M4 kode/nama + **Hapus pencarian** | `Stok tidak bisa dimuat. …` + **Coba lagi** |
| Input Stok | `Belum ada barang masuk tercatat.` | Combo M4 | Per field Fase 2 §B2/§C; tanpa izin: kartu `Khusus Admin Sparepart` + **Lihat stok sparepart** |
| Pemakaian Sparepart | `Belum ada material tercatat. Hubungi Admin Sparepart.` | Combo M4 (mengganti 4168) | Stok habis/kurang Fase 2 §B2; Manajemen: kartu terkunci + **Lihat riwayat pemakaian** |
| Riwayat Pemakaian | `Belum ada permintaan pemakaian.` · filter Menunggu: `Tidak ada pemakaian menunggu persetujuan.` | M4 + **Hapus pencarian** | Stok kurang/sudah diproses Fase 2 §B3; gagal muat + **Coba lagi** |
| Perlu perhatian | `Semua tercatat. Tidak ada yang menunggu tindakan.` | — | Sama kartu Beranda + **Coba lagi** |
| Laporan | Per tab + periode: `Belum ada pemakaian disetujui Desember 2026.` / `Belum ada pembacaan utility Desember 2026.` / `Belum ada data POC 14 hari terakhir.` | — | `Laporan tidak bisa dimuat. …` + **Coba lagi**, periode dipertahankan; unduh gagal §B |
| Kalibrasi | Admin: `Belum ada data kalibrasi. Impor daftar alat dan jadwal dari menu Impor data.` + **Buka Impor data**; lain: `Jadwal kalibrasi belum tersedia.` | M4 bila pencarian ditambah | `Jadwal kalibrasi tidak bisa dimuat. …` + **Coba lagi** |
| Pengguna | `Belum ada pengguna tercatat.` | M4 (mengganti 3624) | `Daftar pengguna tidak bisa dimuat. …` + **Coba lagi** (mengganti empty polos 3611) |
| Impor data / NIK | Sebelum berkas dipilih: tidak ada pratinjau kosong; `Tidak ada baris data yang diproses.` hanya sesudah berkas terbaca kosong + cara perbaiki Fase 2 §D2 | — | Baris ditolak/duplikat Fase 2 §D2–D3 persis; berkas salah jenis/terlalu besar Fase 2 §D2 |
| Pengaturan | Belum ditetapkan disebut per benda: `Angka awal {meter} belum ditetapkan.` / `Tarif {meter} belum ditetapkan.` / `Anggaran bulanan belum diatur.` | — | Pesan server + isian dipertahankan; nilai ≤0 di field Fase 2 §E |
| Catatan perubahan | `Belum ada catatan perubahan.` | M4 (mengganti 3848) | `Catatan perubahan tidak bisa dimuat. …` + **Coba lagi** (mengganti empty polos 3780) |
| Pencarian global | `Ketik minimal 2 huruf. Contoh: kode material atau nama modul.` | M4 modul/material (mengganti 4034) | `Pencarian tidak bisa dimuat. Periksa koneksi, lalu coba lagi.` + **Coba lagi** |
| Login | — | — | `NIK atau kata sandi salah. Periksa lagi, lalu coba masuk.` (tidak menyebut mana yang salah); terkunci: `Terlalu banyak percobaan masuk. Coba lagi 15 menit lagi.` |

Error server yang tampil ke operator mengikuti pola yang sama: kalimat Indonesia utuh,
huruf pertama kapital, menyebut benda + cara memperbaiki, tanpa kunci teknis
(`login required`, `not found`, `reading`, `user`, `username`, `file restore`,
`backup`, `prospektif`, `histori` dilarang tampil; padanannya: sesi berakhir, data tidak
ditemukan, pembacaan, pengguna, NIK, berkas pemulihan, cadangan, berlaku mulai
pencatatan berikutnya, riwayat biaya).

#### E. Tombol kata kerja (daftar mengikat)

Sudah benar dan dipertahankan: **Masuk, Keluar, Simpan pembacaan, Pratinjau hitungan,
Simpan POC, Simpan barang masuk, Simpan penyesuaian stok, Kirim permintaan, Setujui,
Tolak, Lihat stok, Lihat laporan, Unduh Excel, Cetak, Unduh template CSV, Lihat pratinjau
impor, Impor {N} baris siap, Impor daftar NIK, Buat akun, Simpan angka awal, Simpan
anggaran, Simpan tarif, Muat ulang, Tutup, Batal, Hapus pencarian, Coba lagi, Catat
barang masuk, Tetapkan harga satuan, Buka Impor data**.

Berubah di Fase 3: **Unduh CSV** (dari "CSV"), **Unduh PDF** (dari "PDF"),
**Lihat riwayat** (dari "Riwayat"), **Lihat riwayat pemakaian**, **Lihat semua perhatian**
(dari "Lihat semua"), **Kosongkan isian** (dari "Kosongkan"), **Koreksi angka/Koreksi POC**
(dari "Koreksi"), **Tetap simpan / Periksa lagi** (konfirmasi lonjakan), **Buat
Administrator** (konfirmasi peran), dialog umum kata kerja+benda (§B Global).
Keadaan berjalan memakai bentuk -ing yang sama: `Menyimpan…`, `Mengimpor…`,
`Mengunduh…`, `Memuat…` — tidak ada "Mengimport…". Ikon-saja: aria-label kata kerja+benda
(`Lihat kata sandi`, `Perlu perhatian`, `Semua modul`, `Pencarian` dipertahankan;
`Profil pengguna` → `Buka profil pengguna`).

### 5. Bukti — pemetaan skill → aturan → keputusan → lokasi
| Sumber | Aturan spesifik | Keputusan yang dihasilkan | Bukti |
|---|---|---|---|
| bahasa-indonesia (`SKILL.md` + `references/core.md`) | `repo-natural`: istilah dominan plant dipertahankan, padanan Indonesia alami dipakai, jangan menerjemahkan kata demi kata; hindari kalke/nominalisasi berat; ejaan baku (impor, pratinjau) | Utility/Monitoring/POC/opname/chiller tetap; Good Issue→permintaan pemakaian, Import→Impor, Export→Unduh, login→masuk, Management→Manajemen; kalimat error lugas berlangkah | §A, §B, §D |
| better-writing (`SKILL.md`) | Inventaris string dulu; satu suara satu kosakata; tombol kata kerja; tautan menyebut tujuan; satu kebijakan kapitalisasi; error menyebut cara memperbaiki di dekat field, tanpa Oops/tanda seru; empty state menunjuk langkah berikut + menyebut kata kunci saringan; placeholder contoh, bukan instruksi; konfirmasi destruktif kata kerja+benda | Grep inventaris §2 (18 baris-hit); kamus satu nama §A; sentence case §3.4; **Unduh CSV/PDF, Lihat semua perhatian** §E; pola M4 semua permukaan §D; placeholder contoh §B; konfirmasi §B | §2, §A–§E |
| Kamus Fase 1 §B + Fase 2 §A | Satu benda satu nama; belum ditetapkan ≠ nol; basis perbandingan disebut | Diteruskan utuh ke kamus final, tidak dibuka lagi; Fase 3 hanya menutup sisa permukaan (ekspor mentah, notifikasi server, NIK, pencarian global) | §3.1, §A, §B Laporan/Pengguna |

Bukti grep (13 Des 2026, `main.go` 8.054 baris): istilah terlarang tampil tersisa
**18 baris-hit** (§2); `This Month`/`Ringkasan Management`/`Thermometer`/`Stok kosong`
**0**; ejaan kotor L2 **0 di kode**, terbukti di `qa/ors-import/tools.csv:2–11` dan
`calibration-schedule.csv:2–15`; permukaan mentah terbukti di 440, 443, 465, 5465, 5484,
5562. Dokumen ini tidak mengubah `main.go` (spec saja, sesuai tugas).

### 6. Risiko & yang belum terverifikasi
- **Ejaan merek usulan belum dikonfirmasi owner** (Schneider, Dixell, Krisbow, Excellent,
  A&D). Bila salah, yang salah adalah tampilan, bukan data — cabut baris petanya.
  `Scheneid/Mudulation/GURINDA/CLEANNING` tidak ditemukan di berkas lokal (kode, data
  lokal, impor ORS) — sumbernya data master live; integrator wajib memverifikasi token
  persisnya di data live sebelum menerapkan peta, dan melaporkan hitungannya per token.
- Normalisasi tampilan bisa menyembunyikan perbedaan dua material/alat yang ejaannya
  berbeda tetapi bendanya memang berbeda. Mitigasi: kode selalu tampil di samping nama,
  ejaan asli terlihat Administrator (§C.5), pencarian menerima kedua ejaan.
- Mengganti nama berkas ekspor dan label peran adalah perubahan terlihat owner/manajemen;
  kunci data dan rute tidak berubah. Bila owner menolak nama berkas baru, kamus lain tetap.
- Spec belum diuji ke operator; gerbang §7 adalah protokol buktinya, bukan hasil uji.

### 7. Langkah berikut / gerbang
1. Owner mengonfirmasi baris merek §C (Schneider/Dixell/Krisbow/Excellent/A&D) dan nama
   berkas ekspor; integrator memverifikasi token L2 di data live + hitungan per token.
2. Integrator menerapkan urutan: fungsi tampil nama/satuan satu pintu (klien+server) →
   sisa string §B per rute → empty/error §D → tombol §E. Tanpa mengubah data induk.
3. Gerbang terima (bukti, bukan klaim):
   (a) grep string tampil + aria + ekspor + audit + template: **0 hit** untuk
   `Good Issue`, `This Month`, `Ringkasan Management`, `Management / Dept Head`,
   `LPG Usage`, `Solar Usage`, `Thermometer`, `Import `, `Mengimport`, `Export`,
   `Kosong dan menipis`, `login pertama`, `BELUM_DIISI`, `Mmbtu` di permukaan tampil
   (kunci data/alias impor dikecualikan dan didaftar eksplisit);
   (b) alat `AURM-14001/14002/14003`, `AUP-14002/14003/14006` tampil persis §C di
   Kalibrasi, lonceng, notifikasi server, dan ekspor, sementara data induk tidak berubah
   (dibuktikan perbandingan sebelum/sesudah) dan pencarian ejaan asli tetap ketemu;
   (c) ekspor harian+bulanan tidak memuat nama/satuan/status mentah; nama berkas §B;
   (d) pencarian tanpa hasil di global, stok, combo, riwayat, pengguna, audit menampilkan
   kata kunci + **Hapus pencarian**;
   (e) screenshot 390px Beranda, Monitoring, Laporan, Kalibrasi, Pengguna sesudah
   perubahan, diperiksa Luna sebelum dinyatakan selesai.
