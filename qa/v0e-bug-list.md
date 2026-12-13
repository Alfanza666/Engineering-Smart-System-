# ESS Go v0d — Daftar Bug v0e (QA Reality Checker)

**Status: NEEDS WORK.** Owner benar: bug-nya banyak, dan beberapa merusak data.

- Tanggal uji: 12 Des 2026. Server lokal terisolasi `127.0.0.1:3327/3328/3329`
  (salinan `main.go` di `/tmp/ess-v0e`, data file sendiri). Data live
  `ess.alfanza.my.id` **tidak disentuh**, tidak ada deploy, `main.go` tidak diedit.
- Cara uji: Playwright 390×844 + desktop 1280×800, jam dibekukan
  12 Des 2026 08:00 WITA, 3 akun demo, plus probe API langsung.
  Skrip: `qa/v0e-test.mjs`, `qa/v0e-probes.mjs`; log: `qa/v0e-test.log`,
  `qa/v0e-probes.log`, `qa/v0e-results.json`; screenshot: `qa/v0e-shots/`.
- Pemetaan skill: agency-agents **Reality Checker**
  (`testing/testing-reality-checker.md`) → aturan "default NEEDS WORK,
  bukti screenshot/log wajib, uji perjalanan pengguna nyata" → keputusan:
  tidak ada klaim lolos tanpa reproduksi → bukti: log + screenshot di atas.

**Ringkasan: 35 bug — 13 kritis, 15 sedang, 7 ringan.**

5 terparah:

1. **B-08** Reading sangat besar (1e308) membuat file data **0 byte** —
   seluruh data hilang saat server restart.
2. **B-01** Koma desimal Indonesia `20985,33` berubah jadi `2098533`.
3. **B-02** Salah input tidak bisa diperbaiki/dihapus/ditolak — permanen.
4. **B-05** Qty Good Issue 0/negatif/pecahan/melebihi stok diterima;
   approve qty −5 **menambah** stok 20 → 25.
5. **B-06** Tekan Enter berulang membuat Good Issue duplikat
   (11 permintaan dari 5 form).

---

## Kritis

### B-01 — Koma desimal berubah jadi angka 100× lipat
- Layar: Utility. Langkah: klik Reading, ketik manual `20985,33`.
- Aktual: nilai field menjadi `2098533` (koma dibuang diam-diam, valid).
  Seharusnya: `20985,33` diterima sebagai 20985.33 atau ditolak jelas.
- Bukti: `v0e-test.log` "utility ketik koma". Placeholder memakai titik
  (`20985.33`) padahal format Indonesia memakai koma — jebakan nyata.

### B-02 — Tidak ada edit/hapus/tolak: salah input permanen
- Layar: semua. Langkah: simpan reading/POC salah, atau buat Good Issue
  salah; cari cara memperbaiki.
- Aktual: tidak ada tombol edit/hapus di UI; API `DELETE
  /api/sparepart/issue/1` dan `POST .../reject` → 404. Duplikat
  tanggal+meter/POC ditolak, jadi data salah mengunci tanggal itu
  selamanya. Issue yang tidak bisa di-approve (qty 999) pending selamanya.
- Seharusnya: koreksi/hapus reading & POC, tolak/batalkan Good Issue.

### B-03 — Sisip reading tanggal lampau merusak pemakaian (hitung ganda)
- Layar: Utility/API. Langkah (instance bersih): LPG 12 Des = 1130
  (usage 130), lalu sisip 11 Des = 1200.
- Aktual: diterima 201; kedua reading `previous=1000`, usage 130 + 200 =
  330, padahal pemakaian nyata 130 dan reading "kemarin" (1200) lebih
  besar dari hari ini (1130). Reading berikutnya tidak dihitung ulang.
- Seharusnya: ditolak, atau rantai previous/usage dihitung ulang.
- Bukti: `v0e-probes.log` baris 1–3.

### B-04 — Tanggal masa depan / tidak valid / kosong diterima
- Layar: Utility, POC, Laporan. Langkah: Utility LPG tanggal 20 Des 2026
  (masa depan) → tersimpan, tampil paling atas riwayat. API:
  `date:"bukan-tanggal"`, `""`, `"2026-13-40"` → semua 201. POC
  1 Jun 2027, pcs 999.999.999 → 201. Laporan 1 Jan 2027 / `date=xyz` →
  200 tanpa peringatan.
- Seharusnya: tanggal valid dan tidak melebihi hari ini (atau peringatan
  eksplisit untuk backdate).
- Bukti: `v0e-test.log` "TANGGAL MASA DEPAN", "API utility tanggal …",
  "API POC masa depan"; `v0e-shots/utility-390.png` (20 Des di riwayat).

### B-05 — Qty Good Issue tidak divalidasi; approve negatif menambah stok
- Layar: Sparepart. Langkah UI: qty `0` → terkirim Rp0 masuk antrean;
  qty `999` (stok 20) → terkirim Rp149.850.000; qty `1,5` pcs bearing →
  terkirim. API: qty `-5` → 201 amount −Rp750.000; qty `1e9` → 201.
  Approve qty −5 oleh sparepart → stok Bearing **20 → 25**.
- Seharusnya: qty > 0, bilangan bulat untuk satuan Pcs, dan ≤ stok
  (atau peringatan keras) sejak permintaan dibuat.
- Bukti: `v0e-test.log` "issue UI qty=…", "approve qty -5: stok".

### B-06 — Submit berulang (Enter) membuat duplikat
- Layar: Sparepart (form lain berisiko sama). Langkah: isi form, tekan
  Enter 5× cepat di field Referensi; ulangi 5 form berbeda.
- Aktual: **11 Good Issue** tercipta (`spam0`×3, `spam1`×2, …). Tombol
  dinonaktifkan tidak cukup; submit lewat Enter lolos.
- Seharusnya: satu submit = satu permintaan (kunci form/idempotensi).
- Bukti: `v0e-probes.log` "Enter spam 5 form x5".

### B-07 — POC 0/negatif/berat negatif diterima; ringkasan "RpInfinity ribu"
- Layar: POC. Langkah UI: pcs `0` hari ini → tersimpan, status Beranda
  "Selesai", Ringkasan menampilkan **Biaya per 1.000 pcs: RpInfinity
  ribu**. API: pcs `-500` → 201; weight `-2` → ton `-2`; pcs desimal
  `1.5` → tersimpan sebagai pcs `0` (error decode diabaikan).
- Seharusnya: pcs > 0 (atau 0 = libur yang ditangani eksplisit), berat ≥ 0.
- Bukti: `v0e-shots/poc-390.png`; `v0e-test.log` "POC 0", "API POC …".

### B-08 — Reading sangat besar menghancurkan file data (0 byte)
- Layar: Utility/API. Langkah: Solar 999999 (usage 994.799, biaya
  Rp15,4 miliar, status "Perlu dicek") → tetap tersimpan tanpa konfirmasi,
  dan kartu meter menampilkan pill **"Normal"** (status SUSPECT
  disembunyikan untuk meter tanpa batas). API value `1e308` → 201 dengan
  body kosong; sesudah itu file data menjadi **0 byte** (marshal Inf
  gagal, error diabaikan, file ditimpa kosong) — semua data hilang saat
  restart, dan setiap simpan berikutnya tetap menulis file kosong.
- Seharusnya: batas kewajaran + konfirmasi untuk SUSPECT; kegagalan
  simpan tidak boleh menimpa data lama.
- Bukti: `v0e-test.log` "Solar 999999", "kartu Solar pill",
  "API utility value 1e308"; `ls -la /tmp/ess-v0e/data.json` = 0 byte.

### B-09 — Alasan panjang tanpa spasi mendorong tombol Setujui keluar layar
- Layar: Beranda (antrean) + Sparepart, 390px dan desktop. Langkah: buat
  Good Issue dengan alasan 150 huruf tanpa spasi.
- Aktual: baris melebar (`body scrollWidth` 1181 di viewport 390),
  tombol Setujui pertama berada di **x=1262** — tidak bisa diklik sama
  sekali di 390px (Playwright timeout "outside of the viewport"); di
  desktop teks menimpa nominal/tombol. Satu permintaan seperti ini
  melumpuhkan antrean persetujuan di HP.
- Seharusnya: teks dipotong/wrap (`overflow-wrap:anywhere`, `min-width:0`).
- Bukti: `v0e-shots/beranda-antrean-390.png`, `beranda-desktop.png`;
  log "tombol Setujui antrean posisi".

### B-10 — Keamanan sesi: password terisi otomatis, logout tidak mencabut token
- Layar: Login. Aktual: email + kata sandi operator **terisi otomatis**
  di HTML, hint menampilkan ketiga akun demo. Setelah Keluar, token lama
  tetap valid di API (200); tidak ada endpoint logout, tidak ada masa
  kedaluwarsa sesi, 10× login salah lalu login benar tetap langsung
  diterima (tanpa rate-limit/lockout).
- Seharusnya: form kosong, token dicabut saat logout + kedaluwarsa,
  pembatasan percobaan login.
- Bukti: `v0e-test.log` "login prefilled", "token lama setelah logout",
  "login benar setelah 10x salah".

### B-11 — Data race map sesi (bisa crash saat login bersamaan)
- API/server. Langkah: build `-race`, 90 login+akses paralel.
- Aktual: 2× `WARNING: DATA RACE` — `sessions` map ditulis di login
  (`main.go:1112`) dan dibaca di `auth()` (`main.go:128`) tanpa lock.
  Di Go, concurrent map write bisa fatal-error dan mematikan server.
- Bukti: `/tmp/ess-v0e/race.log` saat uji (ringkasan di laporan ini).

### B-12 — File data korup ditimpa kosong diam-diam; error simpan diabaikan
- Server. Langkah: isi file data `{korup!!!`, jalankan server.
- Aktual: server sehat, file langsung ditimpa store kosong (material
  seed ulang) — data lama hilang tanpa log/peringatan/backup. `save()`
  juga mengabaikan semua error tulis.
- Seharusnya: gagal start / karantina file korup + peringatan keras.

### B-13 — Method HTTP dan JSON rusak tidak divalidasi
- API. Aktual: `DELETE /api/utility` **membuat** reading (201);
  `GET /api/sparepart/issue/16/approve` **menyetujui** (200, stok
  berkurang — berbahaya bila URL ter-prefetch/terklik); `PATCH /api/poc`
  membuat POC tanggal kosong pcs 0; JSON rusak `{rusak` diproses sebagai
  struct nol (409 duplikat, bukan 400).
- Seharusnya: method salah → 405, JSON rusak → 400.
- Bukti: `v0e-test.log` "API DELETE…", "GET approve…"; `v0e-probes.log`.

---

## Sedang

### B-14 — Approve dari Beranda tanpa feedback terlihat + halaman lompat ke atas
- Layar: Beranda. Langkah: sparepart klik Setujui di antrean Beranda.
- Aktual: pesan sukses ditulis ke `#sMsg` di layar Sparepart (tidak
  terlihat; `visibleMsgs=[]`), dan `loadAll()` memanggil `go()` →
  scroll lompat ke 0. Pengguna tidak tahu berhasil/gagal (termasuk gagal
  stok tidak cukup). Hal yang sama: simpan Utility dari posisi scroll
  1150 → scroll 0.
- Bukti: log "approve dari Beranda", "utility simpan + lompat scroll".

### B-15 — Status hari ini menyesatkan
- Layar: Beranda. Aktual: (a) belum ada Good Issue sama sekali →
  Sparepart "Tidak ada antrean persetujuan" tapi pill **Menunggu**,
  progres tidak pernah 3/3; (b) Utility "Selesai 4 dari 4 meter"
  padahal ada meter ke-5 (Solar) di modul Utility; (c) POC 0 pcs =
  "Selesai". Seharusnya status mencerminkan keadaan sebenarnya.
- Bukti: `v0e-shots/beranda-kosong-390.png`, `beranda-390.png`.

### B-16 — Teks kotak Utility Beranda selalu terpotong
- Layar: Beranda 390px **dan** desktop. Aktual: meta "Reading 200.500
  kWh · Biaya hari ini Rp310.734" tampil "Reading 20…" di semua kotak
  (scrollWidth 209–231 vs clientWidth 62); keadaan kosong "Belum ada …"
  dan "Tarif Rp1.0…" juga terpotong. Informasi itu praktis tidak terbaca.
- Bukti: `v0e-shots/beranda-390.png`, `beranda-kosong-390.png`; log
  "ubox meta terpotong".

### B-17 — Label biaya/laporan tidak sesuai isi; CSV lemah
- Layar: Beranda/Laporan. Aktual: subjudul "Good Issue **bulan ini** vs
  budget" padahal angka all-time (catatan kecil mengakuinya). Kolom
  "Total" laporan = biaya utility saja. POC 0 tampil "—" sama seperti
  belum diisi. CSV: tanpa BOM (Excel Indonesia berisiko salah baca),
  pemisah koma, tanggal ISO, kolom Total duplikat persis Biaya utility,
  nama file generik `laporan-7-hari.csv` tanpa tanggal.
- Bukti: `v0e-shots/laporan-390.png`, `v0e-shots/laporan-7-hari.csv`.

### B-18 — Format rupiah miliar salah: "Rp15.425,36 jt"
- Layar: Beranda grafik. Aktual: Rp15,4 miliar ditampilkan
  "Rp15.425,36 jt" (label batang + caption rata-rata/tertinggi).
  Seharusnya "Rp15,43 M". Bukti: `v0e-shots/beranda-390.png`.

### B-19 — Form tidak dibersihkan; draft hilang; tombol Back keluar aplikasi
- Layar: POC/Sparepart/navigasi. Aktual: setelah simpan POC/issue, isi
  form tetap ada → klik Simpan lagi menghasilkan error duplikat yang
  membingungkan (POC) atau permintaan duplikat (issue). Refresh di
  tengah mengisi form → draft hilang (layar tetap, isi kosong). Tombol
  Back browser keluar dari aplikasi (hash memakai `replaceState`);
  mengubah hash manual `#laporan` tidak mengganti layar.
- Bukti: log "POC simpan lagi", "refresh tengah isi form", "tombol Back",
  `v0e-probes.log` "hash manual".

### B-20 — Pesan validasi bahasa Inggris dan menyesatkan
- Layar: Login/POC/Utility. Aktual: field kosong/negatif memunculkan
  pesan bawaan browser Inggris ("Please fill out this field.", "Value
  must be greater than or equal to 0."). Email huruf besar
  `OPERATOR@ess.demo` ditolak "Email atau kata sandi salah". Preview
  reading `-5` dijawab "Reading lebih kecil dari reading sebelumnya"
  (bukan "tidak boleh negatif"); API `value=abc` dijawab "reading turun
  ditolak: 0 < sebelumnya…".
- Bukti: log "login kosong", "POC -100", "utility preview -5".

### B-21 — Tombol Setujui tampil untuk permintaan sendiri; approve tanpa konfirmasi
- Layar: Sparepart/Beranda. Aktual: sparepart yang membuat permintaan
  sendiri tetap melihat tombol Setujui, klik → error self-approval.
  Approve langsung mengurangi stok tanpa dialog konfirmasi dan tidak
  bisa dibatalkan (lihat B-02).
- Bukti: log "tombol setujui untuk issue sendiri", "self-approval klik".

### B-22 — Desktop hanya kolom 480px
- Layar: semua, 1280px. Aktual: `main` max-width 480px, semua kartu
  span 12 → tampilan HP di tengah layar desktop, ruang kosong besar,
  chip tanggal wrap 2 baris, meta kotak tetap terpotong (B-16).
- Bukti: `v0e-shots/beranda-desktop.png` (+ utility/poc/sparepart/
  laporan-desktop); log "desktop main width" 480/1280.

### B-23 — Count-up menampilkan angka salah sesaat
- Layar: Beranda. Aktual: sesaat setelah login kotak Gas LPG menampilkan
  **16,42 kg** (nilai akhir 130) selama animasi 500ms, dan animasi
  berulang setiap `loadAll()` (setiap simpan/approve). Angka yang
  terbaca/ter-screenshot bisa salah.
- Bukti: `v0e-probes.log` "count-up sesaat setelah login".

### B-24 — Tren/grafik mudah disalahartikan
- Layar: Beranda/Utility. Aktual: tren "vs kemarin" menampilkan "—"
  bila kemarin kosong walau ada data 2 hari lalu; "Tren 7 hari" meter
  adalah 7 *reading* terakhir (bisa rentang berbulan-bulan) dengan label
  nama hari saja; rata-rata grafik 7 hari memasukkan hari kosong
  sebagai Rp0 sehingga rata-rata jatuh.
- Bukti: log "BERANDA tren ubox" (LPG "—"), kode `trendChart`/`barChart`.

### B-25 — Laporan tidak memperingatkan data belum lengkap
- Layar: Laporan. Aktual: peringatan hanya untuk "POC ada tapi utility
  kosong"; tidak ada peringatan meter belum lengkap, POC belum diisi,
  atau tanggal masa depan (B-04). Laporan harian menampilkan "5 meter"
  tanpa menyebut meter mana yang belum ada.
- Bukti: log "laporan harian 12Des/masa depan".

### B-26 — Token basi: kembali ke login tanpa penjelasan
- Layar: Login. Langkah: sesi server hilang (restart) / token tidak
  valid, refresh. Aktual: langsung layar login, pesan kosong, token basi
  tetap tersimpan di localStorage; setelah logout pun email+kata sandi
  tetap terisi di form.
- Bukti: `v0e-probes.log` "token basi"; log "logout UI".

### B-27 — Stok tidak direservasi; tidak ada peringatan stok rendah
- Layar: Sparepart. Aktual: banyak permintaan pending bisa masing-masing
  ≤ stok tetapi totalnya melebihi stok; yang belakangan gagal approve
  dan pending selamanya (B-02/B-05). Tabel stok tidak menandai stok
  menipis/habis.
- Bukti: log antrean qty 999 + 1,5 + 1 + 1 terhadap stok 20.

### B-28 — Riwayat tanpa batas, tanpa cari/filter; semua data dimuat ulang tiap aksi
- Layar: Utility/POC/Sparepart. Aktual: seluruh riwayat dirender
  sekaligus (akan sangat panjang setelah berbulan-bulan), tidak ada
  pencarian/filter/pagination. Setiap simpan/approve memuat ulang
  5 endpoint + 7 laporan harian (12 request) dan me-render semua layar.
- Bukti: kode `loadAll()`/`renderHistory()`; screenshot utility-390
  (riwayat panjang satu halaman).

---

## Ringan

### B-29 — Target sentuh kecil & label hilang
- "Lihat semua"/"Proses" tinggi 32px (<44px); teks kotak Utility 10px;
  tombol tengah POC di bottom nav tanpa label teks (hanya ikon).
  Bukti: log "target sentuh <44px"; screenshot 390px.

### B-30 — Favicon 404; tanpa header keamanan/cache
- `GET /favicon.ico` → 404 JSON; respons halaman tanpa
  `Cache-Control`/header keamanan apa pun (risiko UI lama ter-cache
  setelah deploy). Bukti: log "header halaman".

### B-31 — Teks internal/Inggris tampil ke pengguna
- "Batas harian belum ditetapkan — **verifikasi ORS**" (catatan internal)
  tampil di kartu Solar; istilah Inggris: Utility, Reading, Store,
  Good Issue, Budget, Progress; sapaan memakai peran ("Selamat pagi,
  Operator/Admin Sparepart"), bukan nama orang.
  Bukti: `v0e-shots/utility-390.png`, `beranda-390.png`.

### B-32 — Tabel laporan sempit di 390px
- Kolom Tanggal wrap 2 baris ("12 Des / 2026"), baris Total padat
  ("0 pcs" bertumpuk). Bukti: `v0e-shots/laporan-390.png`.

### B-33 — Keadaan kosong Beranda tetap menampilkan kartu biaya/progres
- Data kosong sama sekali: kartu Biaya Sparepart Rp0 + progress kosong +
  status Menunggu tetap tampil penuh; grafik hanya teks. Beranda kosong
  terasa seperti sudah ada aktivitas. Bukti: `beranda-kosong-390.png`.

### B-34 — Duplikat pesan error bertele-tele
- "Duplikat POC tanggal ditolak. Data tanggal itu sudah ada." dan versi
  utility yang sama — dua kalimat untuk satu hal. Bukti: `poc-390.png`.

### B-35 — Antrean Beranda menampilkan qty selalu "pcs"
- Satuan di-hardcode `pcs` di antrean Beranda, tidak mengikuti satuan
  material. Bukti: kode `renderBeranda` queue; log "beranda antrean".

---

## Yang sudah benar / lolos uji

- Login benar 3 akun; login salah ditolak dengan pesan Indonesia jelas.
- Preview Utility menghitung usage/biaya benar (PDAM 100 m³ = Rp2.000.000;
  50% batas); duplikat tanggal+meter ditolak; reading turun ditolak.
- Tren panah merah benar arah+persen (LWBP ↑+50%, WBP ↓−50%, PDAM ↑+50%);
  tanpa data kemarin tampil "—" tanpa panah palsu.
- Approve normal mengurangi stok benar; approve dua kali → 409;
  operator tidak melihat tombol Setujui dan API approve operator → 403;
  self-approval diblokir backend.
- Alasan spasi-saja via UI ditolak; material tidak ditemukan → 404.
- CSV terunduh dan angkanya sama dengan tabel laporan 7 hari.
- Ganti tab cepat dan klik saat animasi masuk (30ms) tetap berpindah;
  refresh mempertahankan layar aktif (hash).
- Tidak ada overflow horizontal dokumen di 390px/desktop pada data
  normal; tidak ada `pageerror` (console error hanya HTTP 4xx dari
  validasi yang memang ditolak).
- Keadaan kosong tiap layar punya teks penjelas (kecuali B-15/B-33).

## Perlu keputusan owner (bukan dihitung bug)

- Pemisahan peran: operator/sparepart/admin semua bisa input Utility,
  POC, dan Good Issue; bedanya hanya approve. Apakah memang begitu?
- Solar tidak tampil di Beranda (keputusan desain sebelumnya) tetapi
  status Utility menghitung 4 meter — lihat B-15.
- Batas harian Solar belum ditetapkan; pill "Normal" untuk SUSPECT
  (B-08) harus diperbaiki apa pun keputusan batasnya.
