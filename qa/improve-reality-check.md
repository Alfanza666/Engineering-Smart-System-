# ESS Go Improve — Reality Check (verifikasi independen)

- **Tanggal:** 12 Des 2026, ~01:00 WITA
- **Role:** `~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md` — dibaca penuh sebelum verifikasi. Default vonis NEEDS WORK; sertifikasi hanya dengan bukti yang dicek sendiri.
- **Yang diverifikasi:** deploy live http://ess.alfanza.my.id, `qa/improve-design-review.md`, `qa/improve-report.md`, `qa/improve-test-results.json`, `qa/improve-test.mjs`, dan SEMUA screenshot improve + spec asli. `main.go` TIDAK diedit, tidak ada deploy ulang, data live TIDAK disentuh.

## Pemetaan skill → aturan → keputusan → bukti (gerbang bukti, AGENTS.md)

| Skill/role | Aturan spesifik | Keputusan dalam reality check ini | Bukti yang bisa dicek |
|---|---|---|---|
| testing-reality-checker, "Default to Skepticism" | Default NEEDS WORK sampai bukti luar biasa; klaim "zero issues / 69/69 PASS" = red flag, bukan green light | Vonis akhir NEEDS WORK meski 69/69 ter-reproduksi — karena ada 1 cacat data + 1 inkonsistensi fungsi yang terbukti sendiri (F1, F2 di bawah) | §Temuan, F1–F2 |
| testing-reality-checker, "Cross-check every claim" | Jangan percaya laporan; cocokkan klaim dengan file, screenshot, dan test-results.json | Semua klaim angka improve-report.md dicek ulang ke `staging-data.json`, `main.go`, dan rerun test | §Verifikasi klaim |
| testing-reality-checker, "Mandatory Process Step 1" | Verifikasi apa yang benar-benar dibangun + jalankan ulang bukti | Binary lokal dijalankan ulang dengan ESS_DATA terpisah; test suite dijalankan ulang penuh | §Rerun independen |
| testing-reality-checker, "Visual System Evidence" | Lihat sendiri semua screenshot, jangan percaya klaim teks | 7 screenshot improve + 1 spec + 1 v4 pristine dibaca sebagai gambar; 1 screenshot pasca-simpan diambil sendiri | §Bukti visual |

## Vonis akhir: NEEDS WORK

Bukan karena desainnya jelek — desain dan implementasinya terbukti bagus (lihat §Yang terbukti benar). Vonis NEEDS WORK karena **satu cacat yang pasti dilihat owner pada pemakaian normal pertama** (batas Solar salah vs data aplikasi sendiri) **ditambah satu inkonsistensi fungsi** (pratinjau bilang OK, setelah simpan bilang Lewat batas). Keduanya kecil untuk diperbaiki, tapi keduanya harus diperbaiki SEBELUM owner menilai — kalau owner pertama kali isi Solar lalu langsung dapat alert merah palsu, kesannya aplikasi yang rusak, bukan datanya.

**Rating kualitas jujur: B** (implementasi desain bagus, alur terbukti) — bukan B+ ke atas karena F1+F2. **Kesiapan produksi: NEEDS WORK.**

---

## Yang terbukti benar (dicek sendiri, bukan percaya laporan)

### 1. Rerun independen test suite: 69/69 PASS, exit 0
- Server lokal: binary `ess-go-improve` yang sama (md5 `f10c7eaa7a84c65974622051a9ebe9fc` — cocok persis dengan klaim improve-report.md), `PORT=3211`, `ESS_DATA=/tmp/ess-rc-data.json` (salinan segar `qa/staging-data.json`, data live tidak disentuh). Log: `ESS Go listening on 3211`.
- `node /tmp/improve-test-rc.mjs` (salinan test, output ke /tmp agar screenshot worker tidak tertimpa): **69/69 PASS, exit 0**. Hasil tersimpan di `qa/rc-improve-test-results.json` (69 pass, 0 fail).
- 4 dari 5 screenshot hasil rerun **byte-identik (md5 sama)** dengan screenshot worker: `improve-beranda-390.png`, `improve-beranda-390-full.png`, `improve-beranda-desktop.png`, `improve-login-390.png`. Ini bukti kuat screenshot worker adalah tangkapan asli dari binary ini, bukan hasil edit. (`improve-utility-390.png` berbeda md5 tapi identik secara visual — sama-sama tangkapan mid-scroll, lihat temuan minor M1.)

### 2. Verifikasi eksternal live (curl, 12 Des ~01:00 WITA)
- `http://ess.alfanza.my.id/api/health` → `{"app":"ess-go","status":"ok"}`
- `http://ess.alfanza.my.id/` → HTTP 200, 58.808 byte (cocok dengan klaim 58.808 di improve-report.md)
- Hitung di HTML live: `tanpa shift` = 0, `trial` = 0, `c6a15b` = 0, `Rp0` = 0; token baru ada (`F6FAFB` 1×, `007377` 4×, `Status hari ini` 3×).
- **Tidak terverifikasi oleh saya:** PID 2713833 / md5 binary di VPS / file backup `ess-go.bak-v4-ui` — SSH ke `vps1` gagal (`kex_exchange_identification: read: Connection reset by peer`, proxy 198.19.0.1:3128). Health + ukuran byte + token di HTML live menguatkan klaim deploy, tapi proses di server belum saya konfirmasi langsung. Batasan ini dicatat, bukan diasumsikan.

### 3. Bukti visual — Beranda light spec memang lebih baik dari v4 gelap
Dibandingkan langsung `qa/improve-beranda-390.png` + `improve-beranda-390-full.png` vs `qa/v4-beranda-390-pristine.png` dan `ess-spec-preview/qa/spec-dashboard-390.png`:
- **Hierarki benar dan paling menonjol:** kartu "Status hari ini" posisi pertama tanpa scroll — "1 dari 3 input selesai", baris Utility ("4 dari 5 meter, Solar Usage belum diisi", badge "Belum lengkap", tombol teal "Isi"), POC "Selesai", Sparepart "Menunggu". Di v4, kartu hero biaya + grafik emas ada di ATAS status. Perbaikan ini nyata dan terlihat.
- **KPI 2 kolom terbaca penuh di 390px:** Rp9,39 juta / Turun 27,1%; 96.420 pcs / Naik 2,4%; Rp97 ribu; 4 dari 5. Tidak ada teks bertabrakan.
- **Grafik batang 7 hari terbaca:** 7 batang teal, label hari Sen–Jum, nilai hari ini "Rp9,39 jt" di atas batang Jum, caption "Rata-rata 7 hari Rp12,14 jt · Tertinggi Sel Rp13,25 jt", garis rata-rata putus-putus. Jauh lebih informatif dari grafik area emas v4 yang tanpa nilai.
- **Kartu meter terbaca di 390px:** PDAM 142 m³ dari batas 200 m³ · 71% · sisa 58 m³; LPG 86 kg/130 kg · 66%; WBP 1.240 kWh/2.000 kWh · 62%; LWBP 2.860 kWh/4.000 kWh · 72%; Solar "Belum diisi · batas 150 L". Progress bar + persen + sisa semua tampil, tidak ada overflow (uji juga menegaskan `overflow horizontal 0`).
- **Antrean Good Issue terbaca:** Bearing SLS Rp300 rb, Belt Gear Rp250 rb, Filter 5 micron Rp300 rb, Store 4000 — tanpa ikon dekoratif, sesuai desain.
- **Login 390px bersih:** kartu putih, "Masuk", field email/kata sandi, tombol teal. Tanpa blur kaca gelap v4, tanpa emas.
- **Desktop 1440px bersih:** sidebar grafit 240px, item aktif, badge 3 di Sparepart, identitas Operator + Plant Banjarmasin, datechip "Jumat, 11 Des 2026", KPI 4 kolom, grafik. Tidak ada yang terpotong.
- **Vs spec:** `improve-vs-spec-390.png` / `improve-vs-spec-desktop.png` menunjukkan ESS benar-benar lebih cocok dari spec mentah — spec 390px memotong nav ("Work ord…"), memakai USD ($970.00 / $1,500.00), nama inventaris "Rizal Hidayat / Plant North, Cikarang", dan sapaan "Good shift, Rizal". ESS: Rp, Bahasa Indonesia, Plant Banjarmasin, status dulu. Keputusan desain review untuk TIDAK meniru mentah spec terbukti tepat.
- **Tanpa "tanpa shift"/"trial"/emas/oranye di kode:** grep `main.go` = `tanpa shift` 0, `trial` 0, `Rp0` 0, `c6a15b`/`C6A15B` 0, `F97316` 0, `backdrop-filter` 0, `gradient` 0.

### 4. Klaim improve-report.md yang terkonfirmasi ke data
- Solar "hanya kosong pada 11 Des" — BENAR: `qa/staging-data.json` punya reading Solar 5–10 Des, tidak ada 11 Des.
- Total 7 hari Rp88.220.804, POC 190.580 pcs, Good Issue menunggu Rp1.100.000 — BENAR (ter-reproduksi di rerun).
- Penyimpangan #1 di improve-report.md jujur dan akurat — tapi kejujuran laporan tidak membuat cacatnya hilang (lihat F1).

---

## Temuan

### F1 — KRITIS: batas Solar 150 L bertabrakan dengan SEMUA hari normal (cacat data, terlihat owner)
- **Bukti data** (`qa/staging-data.json`, meter_id 3, dihitung sendiri): pemakaian Solar 5–10 Des = **205, 215, 198, 220, 208, 210 L/hari** (rata-rata ~209 L). Batas 150 L di `main.go:617` (`LIMITS={...3:{v:150,u:'L'}}`) berada **di bawah setiap hari normal: 132–147% dari batas**. Tidak ada satu pun hari staging yang lolos batas ini.
- **Bukti visual (diambil sendiri, bukan dari worker):** setelah simpan Solar 210 L, Beranda menampilkan Solar di urutan pertama dengan badge merah **"Lewat batas"**, bar merah penuh, teks **"Pemakaian hari ini 210 Liter dari batas 150 L · 140% · lebih 60 L"** — lihat `qa/rc-beranda-postsave-solar-lewat-batas-390-full.png` (screenshot pasca-simpan yang saya ambil sendiri dari server lokal). Teks meter yang sama juga saya baca langsung dari DOM saat rerun.
- **Mengapa ini cacat, bukan catatan:** desain review §7 sendiri menandai Solar **"150 L/hari — TBD, verifikasi ORS"** dan menulis "belum ada data (belum diisi di staging)" — pernyataan itu SALAH terhadap data staging yang sebenarnya (Solar terisi 5–10 Des). Tebakan 150 L lolos ke implementasi dan sekarang menghukum pemakaian normal dengan alert merah + `#limitAlert role="alert"`. Pemakaian normal pertama yang diinput owner/operator akan langsung menampilkan "Lewat batas" — kesan pertama = aplikasi rusak / operator boros, padahal angkanya normal.
- **Batas lain TIDAK bermasalah** (dicek ke data yang sama): PDAM tipikal 132–150 vs 200 (maks 75%), LPG 79–90 vs 130 (maks 69%), WBP 1.150–1.300 vs 2.000 (maks 65%), LWBP 2.700–2.980 vs 4.000 (maks 74,5%). Hanya Solar yang pecah.
- **Yang harus dilakukan (oleh Luna + owner, BUKAN ditebak worker):** dapatkan angka resmi batas harian Solar dari ORS/plant, lalu ubah `LIMITS` di `main.go:617`. Alternatif bila angka resmi belum ada sebelum penilaian owner: tandai Solar sebagai **"batas belum ditetapkan"** — tampilkan pemakaian tanpa badge merah/alert sampai angka resmi ada. **Jangan** ubah batas sendiri berdasarkan tebakan baru. Sebagai bahan konfirmasi owner (bukan keputusan): rumus desain review sendiri (P95 7 hari × 1,3) menghasilkan ≈ 220 × 1,3 ≈ **286 L** untuk Solar — angka ini hanya kandidat untuk dikonfirmasi owner, bukan perbaikan yang saya lakukan.
- **Penanggung jawab:** Luna (minta angka resmi ke owner) → worker frontend (ubah satu angka `LIMITS` + uji ulang).

### F2 — FUNGSI: pratinjau bilang "OK", setelah simpan bilang "Lewat batas 140%" (inkonsistensi)
- **Bukti kode** (dibaca di `main.go`): `calc()` baris 148–155 hanya mengenal status `OK` / `SUSPECT` (>3× rata-rata 7 hari) — **LIMITS tidak pernah dicek di pratinjau**. `renderPreview()` baris 852–860 menampilkan `statusPill(x.status)` apa adanya. Sedangkan `meterStatus()` baris 619–626 menerapkan ambang batas (p>100 → "Lewat batas").
- **Bukti visual:** `qa/improve-utility-390.png` (worker DAN rerun saya, identik) — pratinjau Solar 210 L menampilkan **"Status OK"** hijau. Screenshot pasca-simpan saya (`qa/rc-beranda-postsave-solar-lewat-batas-390-full.png`) — reading yang SAMA menampilkan **"Lewat batas · 140% · lebih 60 L"** merah.
- **Mengapa ini cacat:** seluruh alur Utility dirancang "Pratinjau dulu, baru simpan" (desain review §9, sub-judul layar Utility). Pratinjau adalah satu-satunya kesempatan operator memeriksa sebelum menyimpan — dan justru di momen itu aplikasi memberi lampu hijau untuk angka yang sedetik kemudian dinyatakan lewat batas. Setelah F1 diperbaiki, F2 tetap harus diperbaiki: pratinjau harus memakai logika batas yang sama dengan kartu meter (tampilkan "Lewat batas"/"Mendekati batas" + peringatan di pratinjau bila pemakaian > batas).
- **Penanggung jawab:** worker frontend — satukan logika status pratinjau dengan `meterStatus` (tanpa mengubah kontrak API/`calc` di luar `htmlPage` bila memungkinkan; bila perlu, `calc` mengembalikan info batas — itu keputusan implementasi worker, bukan saya).

### M1 — MINOR (bukti, bukan cacat layout): screenshot Utility diambil mid-scroll
- `qa/improve-utility-390.png`: tombol "Pratinjau" / "Simpan reading" terpotong setengah di tepi atas gambar, dan topbar tidak terlihat. Ini artefak posisi scroll saat tangkapan (rerun saya menghasilkan gambar yang sama persis secara visual) — tombol-tombol itu ada dan ter-render, bukan cacat layout. Tapi sebagai bukti, area form di atas pratinjau tidak pernah terlihat dalam satu viewport bersih. **Perbaiki pada re-test:** ambil ulang screenshot Utility dari posisi scroll atas.

### M2 — MINOR (artefak tangkapan): bottom nav menutupi teks di screenshot full-page
- `qa/improve-beranda-390-full.png`: nav bawah sticky menutupi sebagian teks delta KPI ("Turun 28,8% dari…" tertutup sebagian) — artefak khas tangkapan fullPage dengan elemen fixed, bukan cacat nyata (di screenshot viewport 390px, kartu KPI tampil utuh). Dicatat saja, tidak perlu perbaikan kode.

### M3 — MINOR (celah bukti): layar POC / Sparepart / Laporan 390px tidak ada screenshot-nya
- Bukti visual yang diserahkan hanya Beranda, Utility, Login, Desktop. Alur POC/Sparepart/Laporan hanya terbukti lewat teks 69 langkah uji (yang saya reproduksi 69/69). Untuk gate "semua layar dibuktikan screenshot" (AGENTS.md), tiga layar itu masih tanpa bukti visual. **Perbaiki pada re-test:** sertakan screenshot 390px POC, Sparepart, dan Laporan.

### Yang saya periksa dan TIDAK jadi temuan
- Penyimpangan #2–#7 improve-report.md (tanggal topbar disembunyikan <640px; count-up dihapus; tabel Laporan tanpa kolom Good Issue per hari; periode 7 hari dari hari ini; form laporan per tanggal dipertahankan; `gofmt -l` sejak v4) — semuanya beralasan, terdokumentasi jujur, dan tidak merusak fungsi. Bukan temuan.
- Tidak ada overflow horizontal, teks bertabrakan, atau kartu terpotong di Beranda/Login/Desktop pada 390px maupun 1440px (dilihat sendiri).

---

## Yang harus diperbaiki sebelum owner menilai (checklist)

1. **[F1, kritis] Batas Solar** — Luna minta angka resmi ORS/plant ke Alif; worker frontend ubah `LIMITS` di `main.go:617` (atau tandai "batas belum ditetapkan" bila angka resmi belum ada). Bukti selesai: screenshot Beranda pasca-simpan Solar 210 L menunjukkan Solar **Normal** (atau tanpa badge batas), BUKAN "Lewat batas 140%".
2. **[F2, fungsi] Pratinjau harus kenal batas** — worker frontend: pratinjau Solar 210 L (dengan batas lama) harus sudah menampilkan peringatan "Lewat batas" SEBELUM simpan; setelah F1, pratinjau dan kartu meter harus selalu sepakat. Bukti selesai: screenshot Utility pratinjau + Beranda pasca-simpan untuk reading yang sama, statusnya konsisten.
3. **[M1+M3, bukti] Screenshot ulang** — Utility dari scroll atas (tombol Pratinjau/Simpan utuh), plus POC / Sparepart / Laporan 390px. Rerun `qa/improve-test.mjs` penuh setelah perbaikan.
4. **Reality check ulang** setelah 1–3 selesai, sebelum diteruskan ke Alif sebagai "selesai".

**Estimasi:** perbaikan 1–2 kecil (satu angka + satu logika pratinjau); satu siklus revisi sudah cukup bila angka resmi Solar sudah di tangan. Tanpa angka resmi, opsi "batas belum ditetapkan" tetap butuh keputusan owner — jangan ditebak.

---

## Perintah reality-check yang dijalankan (role, Step 1, disesuaikan ke stack Go)

```bash
# Verifikasi apa yang dibangun + klaim vs kode
grep -ci "tanpa shift|trial|Rp0|c6a15b|F97316|backdrop-filter|gradient" ess-go/main.go  # semua 0
grep -n "LIMITS" ess-go/main.go            # baris 617: Solar 150 L
sed -n '133,157p' ess-go/main.go           # calc(): status hanya OK/SUSPECT
sed -n '852,860p' ess-go/main.go           # renderPreview(): statusPill(x.status)
# Data staging vs batas (Python, qa/staging-data.json)
# Solar 5-10 Des: 205, 215, 198, 220, 208, 210 L -> semua > 150 L
# Verifikasi eksternal live
curl http://ess.alfanza.my.id/api/health   # {"app":"ess-go","status":"ok"}
curl -o /tmp/ess-live.html http://ess.alfanza.my.id/  # HTTP 200, 58808 byte
# Rerun independen (ESS_DATA terpisah, data live tidak disentuh)
md5sum ess-go-improve                      # f10c7eaa7a84c65974622051a9ebe9fc (cocok klaim)
PORT=3211 ESS_DATA=/tmp/ess-rc-data.json ./ess-go-improve
node /tmp/improve-test-rc.mjs              # 69/69 PASS, exit 0
# Screenshot pasca-simpan sendiri (Playwright, jam dibekukan 11 Des 2026 08:00 WITA)
node /tmp/rc-shot.mjs                      # -> qa/rc-beranda-postsave-solar-lewat-batas-390-full.png
fuser -k 3211/tcp                          # server lokal dimatikan
```

**Batasan verifikasi saya:** SSH ke VPS 1 gagal (proxy reset) sehingga PID 2713833 / md5 binary live / backup `ess-go.bak-v4-ui` belum terkonfirmasi langsung; layar POC/Sparepart/Laporan 390px belum dilihat sebagai gambar; saya tidak mengedit `main.go` dan tidak menyentuh data live (semua mutasi uji terjadi di `/tmp/ess-rc-data.json`).

---
**Reality Checker:** TestingRealityChecker (subagent QA)
**Penilaian:** 12 Des 2026 ~01:00 WITA
**Bukti:** `qa/improve-reality-check.md` (file ini), `qa/rc-beranda-postsave-solar-lewat-batas-390-full.png`, `qa/rc-improve-test-results.json`
**Re-assessment Required:** Ya — setelah F1 + F2 diperbaiki.
