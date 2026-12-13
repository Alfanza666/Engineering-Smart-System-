# Spesifikasi Grafik + Copy ESS — Fase Spesifikasi Redesign IA/Visual

> Role: Grafik + Copy. Mandat: `~/workspace/user/files/Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md`.
> Lingkup: spesifikasi saja. **Tidak ada kode produksi yang diubah.** Logika, angka, validasi,
> peringatan kebasian, dan saringan notifikasi per role terkunci — spesifikasi ini hanya
> mengatur hierarki, interaksi grafik, dan redaksi di atas data yang sama.
> Inventaris string lama diambil dari `main.go` saat ini (baris dirujuk apa adanya).

## 0. Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spesifikasi ini | Bukti yang bisa dicek |
|---|---|---|---|
| chart-designer | Pilih tipe dari pertanyaan data (decision tree); batang untuk perbandingan antarhari; donut hanya part-to-whole ≤5 kategori; sumbu batang mulai dari nol; warna bertujuan, ≤7 warna; tooltip untuk detail | Grafik harian tetap batang (bukan garis: hari kosong harus terlihat sebagai slot, bukan celah garis); donut dilarang saat 0%/100%/tanpa penyebut (§1.6); satu seri = tanpa legenda, label langsung maks + rata-rata (§1.3) | §1.3, §1.6 dokumen ini; implementasi: screenshot 360px + uji sumbu nol |
| d3-viz | Pattern B deklaratif (skala dihitung, render oleh framework); tooltip di luar SVG; transisi terarah; aksesibilitas: `role="img"` + aria-label + alternatif tabel | **Tidak menambah library D3** untuk satu grafik — SVG buatan tangan yang ada (`barChart`, main.go:3350) sudah setara Pattern B; yang ditambah hanya lapisan interaksi (kolom ketuk, panel detail, keyboard) dan transisi 300ms yang menghormati `prefers-reduced-motion` | §1.3–§1.4; implementasi: tidak ada dependensi baru di diff |
| bahasa-indonesia | Register profesional, lugas; hindari nominalisasi berat dan kalke; istilah teknis mengikuti repo (`repo-natural`); format angka/tanggal Indonesia | Copy operator memakai kalimat kerja pendek ("Tanggal ini sudah terisi"), bukan "Sudah tercatat"; singkatan resmi yang sudah hidup di repo (POC, Gudang 4000) dipertahankan, yang tidak dikenal operator (ORS, approved_by) diganti/dijelaskan (§2.2) | §2.1–§2.3; contoh redaksi siap pakai di tiap tabel |
| better-writing | Inventaris string dulu; satu suara satu kosakata; tombol kata-kerja di depan; empty state menunjuk langkah berikutnya; empty hasil saringan menyebut query + jalan keluar | Kamus istilah tunggal (§2.2) mengakhiri Disetujui vs Tercatat sebagai dua status; tiga jenis empty state dibedakan dengan aksi masing-masing (§2.3); label unduh tetap "Unduh Excel/CSV/PDF" (kata kerja + objek) | §2.2, §2.3, §1.5 |

---

## 1. Laporan

Kondisi sekarang (inventaris): tab Ringkasan/Utility/POC/Sparepart (main.go:2439–2444);
8 tile seragam berbobot sama (main.go:3799–3807); grafik batang 14 hari statis, tooltip
hanya `<title>` SVG bawaan browser (main.go:3369–3372) yang tidak muncul di sentuh;
tabel `.repwrap{overflow-x:auto}` + `td{white-space:nowrap}` (main.go:1635–1639, 1965–1966)
sehingga terpotong/geser horizontal; kartu "Unduh laporan" besar di tengah halaman
(main.go:2455–2471) bersaing dengan angka.

### 1.1 Hierarki: satu angka utama, sisanya turun pangkat

Urutan layar Ringkasan (atas → bawah), berlaku untuk role yang sekarang melihat
Ringkasan manajemen (management/SPV/shift leader/admin, main.go:3792) dan role lain
dengan angka utamanya sendiri — **gerbang role tidak berubah**, operator tidak melihat
biaya perusahaan di luar yang sudah boleh ia lihat sekarang:

1. **Kepala konteks satu baris**: "Laporan · [Bulan Tahun]" + keterangan kecil
   "[x] dari [y] hari terisi · data terakhir [tanggal]". Kejujuran kebasian tetap tampil
   di sini, bukan disembunyikan demi kerapian.
2. **Angka utama besar** (satu-satunya elemen sebesar ini di layar):
   - Role manajemen: **Biaya utility bulan ini** — 32–36px, tabular-nums, satuan Rp
     menyatu; di bawahnya satu baris perbandingan (§1.2) dan satu baris kelengkapan
     ("[x] dari [total] meter terisi hari ini").
   - Role lain: **Total biaya utility 7 hari** dari ringkasan 7 hari yang sudah ada
     (main.go:3915), dengan keterangan "([x] dari 7 hari terisi)".
3. **Baris sekunder** (maksimal 3, ukuran tile kecil 17–20px): POC bulan ini (pcs),
   Biaya per 1.000 pcs, Sparepart disetujui. Biaya per 1.000 pcs hanya tampil sebagai
   angka bila hari lengkap; bila belum, tampil "—" + alasan satu baris
   ("baru [x] dari [y] meter terisi") — pola yang sudah benar di main.go:3899, dipertahankan.
4. **Strip tersier satu baris** (teks 13px, dipisah titik tengah, bukan kartu):
   Nilai stok · [n] habis, [n] menipis · Kalibrasi bulan ini [n] alat · Status input
   [x]/[y] meter. Empat tile lama (Biaya hari ini, Nilai stok, Kalibrasi, Status input)
   turun ke sini; "Biaya utility hari ini" cukup muncul sebagai penanda hari ini di grafik.
5. **Grafik interaktif** (§1.3) dengan caption kejujuran (§1.3.4).
6. **Tabel** (§1.4).
7. **Unduh** sebagai aksi sekunder di paling bawah (§1.5).

Aturan bobot: tidak ada dua elemen seukuran angka utama; tile sekunder tidak memakai
bayangan/border lebih berat dari kartu grafik; strip tersier tanpa kartu sama sekali.
Delapan tile seragam dilarang kembali dalam bentuk apa pun (grid 2×4 sama besar = gagal gate).

### 1.2 Perbandingan: selalu menyebut basisnya

- Format tetap: **"Naik 12,4% dibanding 1–13 Des bulan lalu"** / "Turun …" — persen satu
  desimal format Indonesia (koma), basis tanggal eksplisit dari `compare_basis` yang sudah
  ada (main.go:3796, 3810), bukan "periode yang sama bulan lalu" yang kabur.
- Arah tidak hanya warna: kata Naik/Turun wajib ada; panah ▲▼ boleh mendampingi.
  Warna merah hanya bila naiknya biaya melewati batas/anggaran yang memang ada —
  naik biaya biasa bukan otomatis merah (merah = bahaya, aksen Sari Roti yang terkendali).
- Tanpa pembanding: **"Belum ada pembanding bulan lalu"** (satu baris, muted) — bukan
  "—", bukan 0%. Pembanding nol tidak pernah menghasilkan persen (logika `delta()` sekarang
  sudah benar, main.go:3797; redaksinya saja yang diperjelas).
- Perbandingan meter per meter (tabel lama main.go:3812) pindah jadi baris kedua tiap
  meter (§1.4), bukan kolom keempat.

### 1.3 Grafik interaktif: ketuk per hari

Data dan hitungan tidak berubah: batang biaya utility harian 14 hari (Ringkasan) dan
7 hari (per meter) dari fungsi yang ada. Yang dispesifikasikan adalah interaksinya.

#### 1.3.1 Anatomi

- Batang biru dasar; **hari ini** ditandai garis/penanda kuning tipis di bawah label
  tanggal + label "Hari ini", bukan seluruh batang dicat emas (aksen tipis khas brand;
  emas penuh membuat hari ini terlihat seperti seri lain). Hari terpilih: outline biru
  tua 2px + titik di puncak batang.
- Sumbu nilai mulai dari nol, selalu. Garis kisi maksimal 3 (0, tengah, maks) putus-putus
  tipis; label sumbu kiri boleh dihilangkan di 360px dan diganti label langsung:
  nilai tertinggi di atas batangnya, garis rata-rata putus-putus berlabel
  "Rata-rata hari terisi Rp…" (rata-rata hanya dari hari terisi — sudah benar sekarang,
  main.go:3352, dan labelnya wajib menyebut "hari terisi" agar tidak dikira rata-rata kalender).
- Label tanggal: 14 hari → tampilkan tiap 2–3 hari + hari ini; 7 hari → semua
  ("Sen 8" dst.). Font label minimal 12px.
- Satu seri = tanpa legenda. Caption di bawah grafik menggantikan legenda (§1.3.4).

#### 1.3.2 Interaksi ketuk (sentuh dulu, tetikus menyusul)

Di 360px lebar slot per hari hanya ±18–22px — jauh di bawah target sentuh. Karena itu:

- **Kolom ketuk tak terlihat selebar slot penuh, setinggi area grafik**, satu per hari.
  Ketukan memilih hari terdekat dari titik sentuh (snap ke slot), bukan menuntut ketepatan
  pada batang. Geser jari (scrub) memindahkan pilihan mengikuti slot; lepas jari pilihan tetap.
- Hasil ketuk tampil di **panel detail tetap di bawah grafik** (bukan tooltip melayang
  yang terpotong tepi layar): satu baris, tinggi tetap agar layout tidak melompat —
  **"Rab, 10 Des 2026 — Rp1.234.567"** dan bila relevan baris kedua kecil
  ("tertinggi 14 hari" / "di atas rata-rata hari terisi"). Tooltip gelembung di atas
  batang boleh ada sebagai penguat di layar ≥540px/tetikus, tetapi panel detail adalah
  sumber kebenaran dan satu-satunya yang wajib.
- Keadaan awal panel: hari ini terpilih (atau hari terisi terakhir bila hari ini kosong,
  dengan labelnya jujur). Tidak ada keadaan "belum memilih" yang kosong.
- Keyboard: grafik dapat difokus; ←/→ memindah hari, panel detail diperbarui dan
  diumumkan lewat `aria-live="polite"`. Aria-label grafik ringkas seperti sekarang
  (main.go:3358) dipertahankan; tabel §1.4 adalah alternatif datanya.
- Transisi antarperiode/antarmeter: batang berubah tinggi 300ms ease-out, tanpa pantulan;
  `prefers-reduced-motion` mematikan animasi dan count-up angka utama.

#### 1.3.3 Hari kosong jujur, hari nol berbeda

Tiga keadaan hari harus bisa dibedakan tanpa membaca caption:

| Keadaan | Bentuk | Panel detail saat diketuk |
|---|---|---|
| Terisi, biaya > 0 | Batang penuh biru | "[Hari, tanggal] — Rp…" |
| Terisi, biaya Rp0 | Tanda dasar padat pendek di garis nol | "[Hari, tanggal] — Rp0 (terisi, tanpa biaya)" |
| Belum diisi | Slot berongga garis putus-putus setinggi tetap (±14px, pola sekarang main.go:3370), tanpa isian | "[Hari, tanggal] — Belum diisi. Ini bukan Rp0." |

Hari belum diisi tidak ikut rata-rata, tidak menarik garis tren ke nol, dan tidak
diinterpolasi. Satu hari terisi saja: jangan gambar grafik satu batang — tampilkan
kalimat yang sudah ada polanya (main.go:3823): "Biaya utility: 1 hari terisi,
[tanggal] — Rp…, dari 14 hari ([rentang])." Nol hari: "Belum ada data biaya utility
14 hari ([rentang])." — teks jalan keluar tanpa tombol (ruling gerbang K14:
pantau/laporan nol affordance input; pintu input tetap Input cepat + hero
Beranda + baris Perlu perhatian).

#### 1.3.4 Caption wajib (satu–dua baris, 12–13px)

"Biaya utility harian, 14 hari ([rentang]). Terisi [x] dari 14 hari,
rata-rata hari terisi Rp…. Kotak putus-putus = belum diisi. Penanda kuning = hari ini."
Caption tidak boleh menjanjikan yang tidak digambar, dan sebaliknya.

### 1.4 Tabel utuh tanpa geser horizontal di 360px

Anggaran lebar: 360px − padding halaman 32px − padding kartu ±24px ≈ **304px** isi.
Aturan keras: `overflow-x` dilarang di tabel Laporan; `white-space:nowrap` dilarang;
tidak ada `min-width` tabel; kolom pertama tidak perlu sticky karena tidak ada geser.
Uji lolos: `scrollWidth ≤ clientWidth` pada 360px, tema terang dan gelap.

- **Tabel 7 hari** (Tanggal | Biaya | POC): tiga kolom cukup. Lebar acuan
  88px | 128px | 88px. Kepala kolom dipendekkan dan satuan pindah ke caption:
  "Tanggal", "Biaya utility", "POC (pcs)" — caption di atas tabel menyebut rentang.
  Angka rata kanan tabular-nums; "Belum diisi" muted, bukan merah, dan tidak
  disingkat jadi "—" (operator harus bisa membedakan belum diisi dari nol).
  Baris total: "Total 7 hari ([x] hari terisi)" boleh membungkus dua baris.
- **Tabel meter** (sekarang 4 kolom, main.go:3812): di 360px menjadi daftar dua baris
  per meter, bukan tabel 4 kolom yang dipaksa:
  baris 1: nama meter (kiri) — biaya bulan ini (kanan, tebal);
  baris 2 kecil muted: "[pemakaian] [satuan] · bulan lalu (1–[N]) Rp…".
  Di ≥540px boleh kembali jadi tabel 4 kolom utuh.
- **Tabel POC 14 hari dan tabel sparepart**: maksimal 3 kolom di 360px; kolom keempat
  dan seterusnya turun menjadi baris kedua kecil di sel pertama. Nama material panjang
  membungkus (`overflow-wrap:anywhere` untuk kode), tidak memotong tabel.
- Kepala kolom 12px semibold muted, bukan huruf kapital mono berletter-spacing lebar
  (main.go:1964) yang memakan lebar; baris minimal 40px; garis pemisah tipis saja.

### 1.5 Unduh sebagai aksi sekunder

- Kartu "Unduh laporan" besar di tengah halaman dihapus. Penggantinya: satu baris aksi
  di bawah tabel — tombol sekunder **"Unduh laporan"** (ikon unduh + teks) membuka
  lembar bawah (sheet) berisi pilihan yang sama seperti sekarang: Harian/Bulanan,
  Tanggal/Bulan, lalu **Unduh Excel** (primer di dalam sheet), **Unduh CSV**,
  **Unduh PDF**, **Cetak** (sekunder). Fungsi dan berkas hasil tidak berubah.
- Label tombol kata kerja + objek (sudah benar sekarang, dipertahankan). Umpan balik
  sesudah unduh menyebut nama berkas: "Laporan Excel terunduh: [nama berkas]."
  Gagal: sebut yang gagal + langkah berikutnya, tanpa "Oops".
- Di ≥1024px baris aksi yang sama boleh tampil sebagai tombol-tombol kecil sejajar;
  tetap sekunder, tidak pernah lebih menonjol dari angka utama.

### 1.6 Donut hanya seperlunya, basis selalu tertulis

Donut/ring biaya sparepart (sekarang main.go:3727–3746) adalah elemen yang paling
sering berbohong lewat ukuran. Aturan:

1. **Ukuran dikunci kecil**: diameter 72–88px, tidak pernah elemen terbesar di kartu.
   Angka rupiah yang disetujui lebih besar dari persen di tengah ring.
2. **Basis persen tertulis tepat di bawah ring, satu baris**, salah satu dari:
   - Ada anggaran: "**[x]% dari anggaran [bulan] Rp…**" (+ "Sisa Rp…" atau
     "Lewat anggaran Rp…" sebagai baris kedua; merah hanya pada keadaan lewat).
   - Tanpa anggaran: "**[x]% permintaan [bulan] sudah disetujui — bukan pemakaian
     anggaran**" (kejujuran yang sudah ada di main.go:3746, dipendekkan dari paragraf
     menjadi satu baris; paragraf penjelasan panjang dihapus).
3. **Donut dilarang tampil** bila: persen 100% (tulis kalimat: "Semua permintaan
   [bulan] sudah disetujui — Rp…"), persen 0% tanpa permintaan ("Belum ada permintaan
   [bulan]."), atau penyebut nol/tidak ada. Ring penuh 100% adalah informasi paling
   sepele dengan ukuran paling besar — persis kritik owner.
4. Legenda maksimal dua butir sebaris ("Disetujui" / "Sisa anggaran" atau "Menunggu");
   bila basis sudah tertulis di caption, legenda boleh dihapus sama sekali.
5. Sparkline 7 hari di kartu yang sama: pertahankan hanya bila ada ≥2 hari pengeluaran;
   labelnya satu baris ("Pengeluaran disetujui 7 hari, [rentang]"), keterangan titik
   berongga cukup di aria-label + satu frasa pendek. Dua baris label bertumpuk seperti
   sekarang (main.go:3691–3694) digabung satu. Hari tanpa pengeluaran tetap titik
   berongga + segmen putus-putus (sudah benar, jangan dihaluskan jadi garis turun).

---

## 2. Copy

### 2.1 "Sudah tercatat" → redaksi sudut operator

Masalahnya bukan kata "tercatat", melainkan operator tidak tahu: ini angka apa, milik
siapa, dan ia harus apa. String sekarang: `"Sudah tercatat " + tanggal + ": " + nilai
+ " — koreksi lewat riwayat"` pada field yang terkunci (main.go:4164), dan banner
duplikat main.go:4186. Ganti per keadaan, menyebut benda + tanggal + tindakan:

| Keadaan | Redaksi baru (siap pakai) |
|---|---|
| Meter angka (listrik/air), tanggal ini sudah terisi | **"Angka meter [tanggal] sudah terisi: [nilai] [satuan]. Kotak ini terkunci supaya tidak dobel — Anda tidak perlu mengisi lagi. Salah angka? Koreksi di Riwayat Utility."** |
| Meter pemakaian (gas kg / solar), tanggal ini sudah terisi | **"Pemakaian [tanggal] sudah terisi: [nilai] [satuan]. Kotak ini terkunci supaya tidak dobel — Anda tidak perlu mengisi lagi. Salah angka? Koreksi di Riwayat Utility."** |
| Belum terisi, ada pembacaan sebelumnya | **"Pembacaan sebelumnya [tanggal]: [nilai] [satuan]. Isi angka yang terbaca di meter hari ini."** (untuk pemakaian: "Pemakaian sebelumnya [tanggal]: … Isi pemakaian hari ini.") |
| Belum pernah ada pembacaan | **"Belum ada pembacaan sebelumnya. Isi angka yang terbaca di meter hari ini."** |
| Banner beberapa meter sudah terisi | **"[Tanggal] sudah terisi untuk [daftar meter]. Meter itu terkunci; isi meter yang masih kosong. Salah angka? Koreksi di Riwayat Utility."** |
| Penolakan duplikat dari server | **"[Meter] tanggal [tanggal] sudah terisi ([nilai] [satuan]), jadi isian ini ditolak supaya tidak dobel. Salah angka? Koreksi di Riwayat Utility."** |

Catatan: jangan menulis "Sudah Anda isi" — yang mengisi bisa orang lain; sudut operator
berarti menjawab "saya harus apa", bukan mengklaim siapa yang mengisi. Contoh mandat
"Pembacaan terakhir 4 Des: 463,09 kWh (terkunci, koreksi lewat Riwayat)" terpenuhi
strukturnya (benda + tanggal + nilai + terkunci + jalan koreksi) dengan kalimat yang
lebih lugas. Validasi meter mundur dan penolakan duplikat tidak berubah sedikit pun.

### 2.2 Kamus istilah konsisten (satu benda, satu nama)

Akar inkonsistensi Disetujui/Tercatat ada di main.go:3926: permintaan berstatus
APPROVED tetapi penyetujunya kosong/impor lama diberi label status "Tercatat",
sementara yang penyetujunya bernama diberi "Disetujui". Dua kata untuk satu status
membuat filter, hitungan, dan kepercayaan operator pecah. Penyelesaiannya **bukan**
menghapus kejujuran asal data, melainkan memisahkan status dari asal data:

| Istilah resmi | Arti | Yang dilarang / diganti |
|---|---|---|
| **Disetujui** | Satu-satunya label status untuk permintaan yang sudah disetujui, termasuk data impor lama. Filter, chip, hitungan, dan laporan memakai kata ini saja. | "Tercatat" sebagai label status (dihapus dari pill/filter) |
| **Menunggu persetujuan** | Status permintaan yang belum diputus. | "Pending", "Menunggu" saja di chip status (boleh di judul ringkas bila konteksnya jelas) |
| **Ditolak** | Status permintaan yang ditolak, selalu diikuti nama penolak bila ada. | — |
| **Disetujui oleh [nama]** | Baris aktor di riwayat. | `approved_by` tidak pernah tampil ke pengguna; itu nama kolom, bukan copy (sekarang bocor di main.go:2563) |
| **Impor data lama — penyetuju tidak tercatat** | Baris kedua kecil pada permintaan disetujui hasil impor, menggantikan status "Tercatat" + "persetujuan tidak tercatat" (main.go:3950). Jujur tanpa menciptakan status kedua. | "ORS", "ORS (impor)", "persetujuan tidak tercatat" sebagai label berdiri sendiri |
| **Sistem lama (ORS)** | Hanya bila asal data memang harus disebut (mis. halaman Impor data, pengaturan tarif): sebutan pertama "sistem lama (ORS)", sesudahnya "sistem lama". Di layar operator harian, ORS tidak muncul sama sekali. | "tarif bawaan ORS" → **"tarif bawaan sistem lama"**; "Riwayat pemakaian ORS" → **"Riwayat pemakaian dari sistem lama"** |
| **Terisi / Belum diisi** | Keadaan data harian (meter, POC, hari di grafik). "Tercatat" hanya boleh sebagai kata kerja umum ("data terakhir tercatat [tanggal]"), tidak pernah sebagai status atau judul keadaan. | "Sudah tercatat [tanggal]" (§2.1), "hari tercatat" di caption grafik → "hari terisi" |
| **Koreksi di Riwayat Utility** | Satu-satunya frasa jalan koreksi, sama di semua tempat. | "koreksi lewat riwayat" / "koreksi lewat Riwayat Utility" bergantian |
| **Stok habis / Stok menipis / Tersedia** | Keadaan stok; "tersedia" = stok tercatat dikurangi yang sudah dipesan, dan bila angka itu ditampilkan, rumusnya disebut sekali di keterangan. | Chip "Stok habis" berulang di tiap baris bila semua habis (cukup ringkasan + filter, sesuai mandat IA) |
| **Gudang 4000** | Nama lokasi stok, dipertahankan apa adanya (istilah repo yang dikenal operator). | — |
| **POC** | Dipertahankan sebagai nama modul; keterangan modulnya yang menjelaskan (§2.4), bukan mengganti singkatannya. | — |

Typo data induk yang disebut auditor ("Humadity", "Ouput", "ACRILIC") tidak ditemukan
di `main.go` — kemungkinan berasal dari nama material/alat di data. Spesifikasi:
nama tampil diperbaiki di lapisan tampilan (pola `namaTampil` yang sudah ada) dengan
daftar koreksi eksplisit, nama asli tetap terlihat admin sebagai "Nama di data induk:"
(pola main.go:4027 dipertahankan); data induknya sendiri tidak diubah diam-diam.
Status: **belum terverifikasi di data produksi** — perlu daftar nama persis dari owner/admin.

### 2.3 Empty state: pencarian ≠ saringan ≠ database kosong

Tiga keadaan yang sekarang sebagian sudah benar (pola `kosongCariHtml`, main.go:2717)
dispesifikasikan agar tidak pernah tertukar. Prinsip: sebut keadaannya, sebut sebabnya,
beri satu jalan keluar yang bisa diketuk.

| Jenis | Judul | Keterangan | Aksi |
|---|---|---|---|
| **Pencarian tanpa hasil** (ada kata kunci, data sebenarnya ada) | "Tidak ada hasil untuk '[kata kunci]'" | "Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING." | **Hapus pencarian** (mengosongkan kata kunci, fokus kembali ke kotak cari) |
| **Saringan tanpa hasil** (filter status/stok aktif, tanpa kata kunci) | "Tidak ada pemakaian menunggu persetujuan." / "Tidak ada material stok habis." | — (judul sudah cukup; jangan menambah paragraf) | **Lihat semua** (melepas saringan) |
| **Pencarian + saringan bersamaan** | "Tidak ada hasil untuk '[kata kunci]' pada saringan ini." | — | **Hapus pencarian** dan **Lihat semua** (dua aksi, urutan itu) |
| **Database memang kosong** (belum pernah ada data) | "Belum ada material." / "Belum ada permintaan pemakaian." / "Belum ada data [meter] 7 hari ([rentang])." | Satu kalimat apa yang mengisi tempat ini: "Material masuk lewat Barang Masuk oleh Admin Sparepart." / "Permintaan pertama dibuat lewat Pemakaian Sparepart." | **Tanpa tombol input** di pantau/laporan/riwayat (ruling gerbang K14, P3 menang); teks jalan keluar saja. Pintu input: Input cepat + hero Beranda + baris Perlu perhatian. |

Aturan tambahan: kata kunci di judul dipotong 40 karakter (sudah benar sekarang);
empty state tidak pernah berisi informasi menetap yang hilang begitu data datang;
"Belum ada material tercatat." (main.go:4033) diganti pola database kosong di atas
karena "tercatat" tidak memberi tahu operator siapa yang mengisi.

### 2.4 Label modul + keterangan singkat (Semua modul) — DIPERBAIKI sesuai ruling gerbang K3/K11/K14

Label mengikuti peta rute IA terpisah (`spec-ia.md` §2.1/§7.2), bukan
`MODULE_GROUPS` lama. Satu sumber daftar modul: judul halaman = label Semua
modul = hasil pencarian global, persis sama. Tidak ada label gabungan
("Monitoring" tunggal, "Input Stok — barang masuk dan penyesuaian", "POC"
tunggal, "Laporan" tunggal tanpa bagian). Slug Catatan Perubahan = `audit`
(ruling K11).

| Kelompok | Label (rute) | Keterangan singkat |
|---|---|---|
| Ringkasan | Beranda (`beranda`) | Keadaan dan tugas hari ini |
| Ringkasan | Perlu perhatian (`peringatan`) | Yang menunggu tindakan |
| Pantau | Monitoring Utility (`monitoring-utility`) | Meter dan tren hari ini, hanya dibaca |
| Pantau | Monitoring Sparepart (`monitoring-sparepart`) | Stok habis dan menipis, hanya dibaca |
| Pantau | Stok Sparepart (`sparepart`) | Daftar material Gudang 4000 |
| Pantau | Kalibrasi (`kalibrasi`) | Jadwal dan daftar alat |
| Input | Input Utility (`utility-input`) | Angka meter hari ini |
| Input | Input POC (`poc`) | Hasil produksi hari ini, pcs |
| Input | Pemakaian Sparepart (`sparepart-pakai`) | Permintaan Gudang 4000 |
| Input | Barang Masuk (`sparepart-input`) | Tambah stok Gudang 4000 |
| Input | Penyesuaian Stok (`sparepart-penyesuaian`) | Samakan stok dengan hasil opname |
| Riwayat | Riwayat Utility (`utility-riwayat`) | Pembacaan tercatat dan koreksi |
| Riwayat | Riwayat POC (`poc-riwayat`) | POC tercatat dan koreksi |
| Riwayat | Riwayat Pemakaian (`sparepart-riwayat`) | Permintaan dan persetujuannya |
| Riwayat | Riwayat Barang Masuk (`riwayat-barang-masuk`) | Barang masuk tercatat |
| Laporan | Laporan (`laporan`) | Ringkasan dan unduh |
| Laporan | Laporan Utility (`laporan-utility`) | Biaya utility per hari |
| Laporan | Laporan POC (`laporan-poc`) | Hasil produksi dan rasio biaya |
| Laporan | Laporan Sparepart (`laporan-sparepart`) | Disetujui, menunggu, dan stok |
| Sistem | Pengguna (`pengguna`) | Akun dan peran pengguna |
| Sistem | Buat Akun (`pengguna-baru`) | Akun baru masuk dengan NIK |
| Sistem | Impor Daftar NIK (`pengguna-impor`) | Unggah daftar NIK dari berkas |
| Sistem | Impor Data (`import`) | Unggah data dari berkas CSV/Excel |
| Sistem | Pengaturan (`pengaturan`) | Angka awal meter, anggaran, tarif |
| Sistem | Catatan Perubahan (`audit`) | Siapa mengubah apa, kapan |
| Akun | Keluar | — (tanpa keterangan; bobot visual lebih ringan) |

Keterangan Pantau menegaskan "hanya dibaca" agar pemisahan pantau vs input
terbaca dari menu. Grup Input tampil sesuai izin IA §0.3 (Barang
Masuk/Penyesuaian hanya Admin Sparepart; grup Input tidak tampil untuk
Management); Riwayat Barang Masuk hanya Admin Sparepart; Sistem hanya
Administrator. "Input cepat" tetap pintu utama pengisian.

---

## 3. Gerbang bukti implementasi (untuk fase kode, bukan fase ini)

1. Screenshot sebelum/sesudah Laporan + kartu biaya + Semua modul di 360px dan 540px,
   tema terang dan gelap; panel detail grafik dalam keadaan hari terisi, hari kosong,
   dan hari nol.
2. Uji tabel 360px: tidak ada geser horizontal (`scrollWidth ≤ clientWidth`) di tabel
   7 hari, meter, POC, sparepart.
3. Uji ketuk grafik: slot tepi kiri/kanan bisa dipilih, scrub mengikuti jari, keyboard
   ←/→ bekerja, hari kosong mengumumkan "Belum diisi. Ini bukan Rp0."
4. Uji donut: keadaan 100%, 0%, tanpa anggaran, lewat anggaran — ring hanya tampil
   pada keadaan yang diizinkan §1.6 dan basisnya tertulis.
5. Grep copy sesudah implementasi: tidak ada `approved_by`, `ORS` (di luar "sistem lama
   (ORS)" pertama di halaman Impor/Pengaturan), status "Tercatat", dan "Sudah tercatat"
   di string antarmuka.
6. Bukti logika tidak berubah sesuai mandat: angka kunci sama, validasi meter mundur
   dan POC negatif tetap menolak, notifikasi per role tetap, peringatan kebasian tetap.

## Rekonsiliasi gerbang K1–K15 (mengikat, 13 Des 2026)

Ruling `gerbang-spec.md` K1–K15 menang atas konflik di dokumen ini:
donut hanya Laporan Sparepart, degenerat 100%/0% = kalimat §1.6.3 (K1);
badge lonceng `99+`, total persis di baris Beranda/judul `#peringatan`/probe
(K2); Laporan 4 halaman IA, hierarki grafik per halaman (K3); unduh satu
baris + sheet hanya di `#laporan` (K4); Perlu perhatian halaman, bukan sheet
(K5); urutan Beranda IA (K6); redaksi pendek IA per field, kalimat panjang
grafik hanya banner multi-meter + penolakan duplikat, frasa tunggal
"Koreksi di Riwayat Utility" (K7); penanda kuning di bawah label grafik
(K8); periode grafik=tabel per halaman (K9); Management tanpa Input tengah
(K10); label+ikon rute IA (K11, §2.4 di atas); pil filter semantik
`aria-pressed`, target ≥48px (K12); chip stok IA §6.1, hero kosong tetap L1
(K13); nol tombol input dari pantau/laporan/empty-state (K14, §1.3.3/§2.3
diperbaiki); delta kata Naik/Turun + basis, merah hanya lewat batas (K15).
