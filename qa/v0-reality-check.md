# ESS Beranda v0 — Reality Check

- **Tanggal:** Sabtu, 12 Desember 2026, 08:42–09:00 WITA
- **Peran:** Testing Reality Checker (agency-agents/testing) — default vonis NEEDS WORK sampai bukti lengkap
- **Yang diuji:** binary `ess-go-v0` di `workspace/goals/engineering-smart-system-build/ess-go/ess-go-v0`, berjalan di `http://127.0.0.1:3310` dengan `ESS_DATA=/tmp/ess-v0-test.json` (data staging terpisah)
- **Referensi:** `workspace/user/files/208280_0_m9nh.webp` (v0.app)
- **Design review:** `ess-go/qa/v0-design-review.md`
- **Implementasi:** `ess-go/qa/v0-htmlPage.html` (terintegrasi ke `main.go`)
- **Skrip uji:** `ess-go/qa/v0-test.mjs` (Playwright, chromium headless shell 1255)
- **Hasil uji otomatis (run bersih): 35/37 PASS** — `ess-go/qa/v0-test-results.json`

## Vonis: NEEDS WORK

Alasan singkat: semua alur fungsi utama lolos dan tidak ada data palsu, TAPI satu instruksi eksplisit owner dilanggar secara kasat mata — kata **"Solar Usage" muncul di Beranda** (baris "Status hari ini"), padahal perintahnya Solar hanya di modul Utility. Ditambah latar halaman bukan putih murni sesuai token desain. Dua temuan ini kecil dan cepat diperbaiki, tapi keduanya adalah pelanggaran aturan tertulis, jadi sesuai peran Reality Checker vonisnya NEEDS WORK, bukan READY. Perbaiki 2 temuan wajib di bawah, lalu re-gate (diperkirakan 1 putaran singkat).

## Pemetaan skill → aturan → keputusan → bukti

| # | Skill / peran | Aturan spesifik | Keputusan / vonis | Bukti |
|---|---|---|---|---|
| 1 | testing-reality-checker | Default NEEDS WORK; READY butuh bukti luar biasa; klaim tanpa screenshot ditolak | Vonis NEEDS WORK karena 2 FAIL terukur di run bersih | `v0-test-results.json` (35/37), screenshot di bawah |
| 2 | testing-reality-checker | Cross-check klaim vs implementasi nyata, bukan laporan sebelumnya | Semua klaim dicek ulang lewat Playwright + baca `v0-htmlPage.html`, bukan percaya review lama | `v0-test.mjs`, `v0-test-run3.log` |
| 3 | hallmark Floor 8 | Jangan pernah metrik/angka inventasi | KPI tampil "—" + "Segera hadir", tanpa angka palsu — LULUS | `v0-beranda-390.png`, `v0-htmlPage.html:602-605` |
| 4 | no-slop-ui Hard Rules | Tanpa chart palsu pengisi ruang; tanpa data palsu | Grafik 7 hari dari data nyata (Rp0 saat kosong, Rp2 jt setelah input) — LULUS dengan catatan minor T4 | `v0-beranda-desktop.png` |
| 5 | bahasa-indonesia | Copy UI Bahasa Indonesia | Sapaan, label seksi, nav semua Indonesia — LULUS | `v0-beranda-390.png` |
| 6 | web-design-engineer | Verifikasi render 390px sebelum serah | Screenshot 390px + desktop dilihat langsung oleh reviewer — LULUS | `v0-beranda-390.png`, `v0-beranda-desktop.png` |

## Yang LULUS (35/37, run bersih dari data staging kosong)

### 1. Login
- Login salah ditolak: pesan "Email atau kata sandi salah. Periksa lagi, lalu coba masuk." dan Beranda tidak tampil.
- Login `operator@ess.demo` / `Operator123!` berhasil, Beranda aktif, sapaan "Selamat pagi, Operator".
- Bukti: `v0-test-run3.log` baris 1–5, `v0-login-390.png`.

### 2. Urutan Beranda = v0
Sapaan → Perawatan & Work Order → Utility hari ini → Biaya Sparepart → Status hari ini → Biaya utility 7 hari → Good Issue menunggu → Aksi cepat → bottom nav 5 (Beranda, Utility, POC, Sparepart, Laporan). Urutan heading terverifikasi persis: `v0-test-results.json` (step "urutan seksi Beranda = v0").

### 3. KPI jujur
4 kartu PM Terjadwal / CM Terbuka / WO Aktif / WO Selesai, angka "—" semua, label "Segera hadir — PM/CM/WO". Tanpa satu pun angka palsu. `v0-htmlPage.html:602-605`.

### 4. Utility 4 kotak
Listrik LWBP, Listrik WBP, Air (PDAM), Gas (LPG) — bukan Solar. Sebelum input tampil "—" + "Belum ada reading hari ini". `v0-beranda-390.png`.

### 5. Alur fungsi (semua end-to-end, data nyata)
- **Utility PDAM:** preview "Reading sebelumnya 20.885,33 m³ → saat ini 20.985,33 m³, Pemakaian 100 m³, Perkiraan biaya Rp2.000.000, Status OK, Dalam batas · 50%" → simpan: "Reading PDAM Produksi tanggal 12 Des 2026 tersimpan. Pemakaian 100 m³, biaya Rp2.000.000." Kotak Air (PDAM) di Beranda berubah menjadi 100 m³ / Normal. `v0-utility-390.png`.
- **POC:** simpan 100.676 pcs → "POC tanggal 12 Des 2026 tersimpan: 100.676 pcs…".
- **Good Issue:** Bearing SLS × 2, Rp300.000 → "Menunggu persetujuan Admin Sparepart."
- **Approve sebagai `sparepart@ess.demo` / `Sparepart123!`:** tombol Setujui tampil, klik berhasil → "Permintaan Bearing SLS disetujui. Sisa stok sekarang 18." (stok 20 → 18). `v0-approve-390.png`.
- **Laporan harian:** tampil "Laporan 12 Des 2026 … Total biaya utility Rp2.000.000"; CSV terunduh sebagai `laporan-7-hari.csv`.

### 6. Larangan & kualitas
- Tanpa "tanpa shift", tanpa "trial", tanpa `<pre>` JSON mentah, tanpa "Alex"/"2024" — dicek di HTML tersaji DAN teks render.
- Overflow horizontal 0 di 390px dan di desktop 1280px.
- Console error 0 (mobile + desktop) pada run bersih.
- Warna primer tombol = `rgb(227, 6, 19)` = `#E30613` merah Sari Roti; sidebar desktop tampil; bottom nav 5 item.

## Temuan WAJIB diperbaiki (penghalang READY)

### T1 — "Solar Usage" bocor ke Beranda (FAIL, minor tapi melanggar perintah eksplisit)
- **Fakta:** baris "Status hari ini → Utility" menulis daftar meter yang belum diisi dari SEMUA 5 meter: *"0 dari 5 meter, PDAM Produksi, LPG Usage, **Solar Usage**, Listrik WBP, Listrik LWBP belum diisi"* (terlihat di `v0-beranda-390.png` dan `v0-beranda-desktop.png`).
- **Aturan dilanggar:** tugas QA + design review §3.3 — "Solar TIDAK di sini … Solar ada di modul Utility, bukan di 4 kotak Beranda (perintah owner)"; tugas ini menegaskan "Solar hanya di modul Utility bukan Beranda".
- **Akar:** `renderBeranda()` di `v0-htmlPage.html` membangun daftar `missing` dari `DATA.meters` (5 meter) tanpa mengecualikan Solar — bandingkan `HOME_METER_ORDER=[5,4,1,2]` yang sudah benar mengecualikan Solar untuk 4 kotak.
- **Perbaikan:** daftar meter belum diisi di Beranda hanya memakai 4 meter Beranda (atau sembunyikan nama Solar dari teks itu). Re-gate: grep "Solar" di teks Beranda = 0.
- **Bukti:** `v0-test-results.json` step "Solar TIDAK di Beranda" FAIL dengan konteks di atas; `v0-beranda-390.png` (seksi "Status hari ini").

### T2 — Latar halaman bukan putih murni (FAIL, kosmetik)
- **Fakta:** `getComputedStyle(document.body).backgroundColor` = `rgb(247, 247, 248)` (`#F7F7F8`), bukan `#FFFFFF`.
- **Aturan dilanggar:** design review §2.1 token `--ess-bg: #FFFFFF` ("Latar halaman — putih bersih"); kartu boleh dibedakan lewat border/shadow, bukan warna latar.
- **Perbaikan:** samakan latar body dengan token `--ess-bg`, atau perbarui token di design review bila abu-abu muda itu disengaja. Re-gate: computed body background = `rgb(255, 255, 255)`.
- **Bukti:** `v0-test-results.json` step "latar putih bersih" FAIL.

## Temuan MINOR (tidak menghalangi, sebaiknya diperbaiki bersamaan)

### T3 — Label peran header mobile hardcode "Operator"
- **Fakta:** di sesi login `sparepart@ess.demo`, header mobile tetap menulis "Operator · Plant Banjarmasin" (lihat `v0-approve-390.png`, baris atas). Sapaan Beranda benar memakai nama peran (`roleName()`, `v0-htmlPage.html:590`), tapi span header di `v0-htmlPage.html:259` hardcode "Operator" dan tidak ikut di-update JS (`:484` hanya meng-update elemen `.who`).
- **Perbaikan:** beri class `who` pada span itu / isi dari `roleName(ME.role)`.

### T4 — Grafik 7 hari merender batang Rp0 datar saat data < 2 hari
- **Fakta:** dengan 0 hari data biaya, grafik tetap dirender (batang datar + caption "Rata-rata 7 hari Rp0 · Tertinggi Min Rp0", `v0-beranda-390.png`).
- **Aturan:** design review §3.6 — "Bila data < 2 hari: grafik tidak dirender; tampilkan empty state 'Data biaya utility mulai terkumpul setelah 2 hari input'". Angka Rp0-nya jujur (data nyata = kosong), jadi ini deviasi dari review, bukan data palsu.

### T5 — "Status hari ini" menghitung Sparepart sebagai selesai saat antrean kosong
- **Fakta:** sebelum input apa pun, progress sudah "1 dari 3 input selesai" karena `doneSp = pend.length===0` (`v0-htmlPage.html`, `renderBeranda`, baris status). Baris Sparepart sendiri jujur ("Tidak ada antrean persetujuan" / "Beres"), tapi angka kemajuan 1/3 menyesatkan di pagi hari saat belum ada input.
- **Perbaikan yang disarankan:** hitung kemajuan hanya dari Utility + POC, atau label "2 dari 2 input + antrean bersih" — putuskan bersama owner.

### T6 — Tombol Setujui di Riwayat Good Issue mepet bottom nav
- **Fakta:** di `v0-approve-390.png` tombol Setujui di riwayat tampil terpotong di tepi bawah viewport, tepat di atas bottom nav yang fixed. Tombol tetap bisa diklik (approve berhasil dibuktikan), jadi ini masalah kerapian/ruang, bukan fungsi. Beri padding bawah ekstra pada daftar riwayat.

## Catatan proses (transparan, bukan temuan produk)
- **Run 1** (data staging sudah berisi sisa uji sebelumnya): semua alur fungsi lolos, tapi skrip QA crash di `scrollIntoViewIfNeeded` karena selector `[data-approve]` pertama menunjuk tombol di layar Beranda yang tersembunyi (bukan bug produk — bug skrip uji). Diperbaiki dengan scoping ke `[data-screen="sparepart"].active [data-approve]` di `v0-test.mjs`.
- **Run 2** (data sama, tanpa reset): preview/simpan Utility & POC ditolak server dengan "Duplikat tanggal+meter ditolak" + HTTP 400 → 3 FAIL + console error 400. Itu perilaku server yang BENAR (menolak duplikat), bukan bug — artefak pengujian ulang tanpa reset data.
- **Run 3 (run resmi, 35/37):** server di-restart sekali dengan perintah yang sama dari tugas (`PORT=3310 ESS_DATA=/tmp/ess-v0-test.json ./ess-go-v0`) setelah `/tmp/ess-v0-test.json` dikembalikan ke kondisi awal (3 material, readings/pocs/issues null). Server tetap jalan setelah pengujian (dicek HTTP 200). Data staging kini berisi hasil uji run 3: 1 reading PDAM, 1 POC, 1 Good Issue APPROVED (stok Bearing SLS 18).
- Tidak ada file produk yang diubah — hanya file QA milik worker ini (`v0-test.mjs`, `v0-test-run2.log`, `v0-test-run3.log`, `v0-test-results.json`, screenshot, laporan ini).

## Bukti (screenshot)
- `ess-go/qa/v0-beranda-390.png` — Beranda penuh 390px (780×4854)
- `ess-go/qa/v0-beranda-desktop.png` — Beranda desktop 1280px (sidebar + 4 kotak + grafik Rp2 jt)
- `ess-go/qa/v0-utility-390.png` — Form Utility + preview PDAM Rp2.000.000
- `ess-go/qa/v0-approve-390.png` — Sparepart + antrean "Menunggu" (sesi sparepart)
- `ess-go/qa/v0-login-390.png` — Layar login (tambahan)
- `ess-go/qa/v0-side-by-side-390.png` — Referensi v0 vs Implementasi, 390px, berlabel
- `ess-go/qa/v0-side-by-side-desktop.png` — Referensi v0 vs Implementasi, desktop, berlabel
- `ess-go/qa/v0-test-results.json` — 37 langkah, 35 PASS / 2 FAIL
- `ess-go/qa/v0-test.mjs` — skrip uji yang dapat diulang
- `ess-go/qa/v0-test-run3.log` — log run resmi

## Kualitas keseluruhan (jujur)
**B-**. Fungsionalitas inti bekerja end-to-end dengan data nyata dan tanpa data palsu; layout 390px rapi, merah Sari Roti dominan, tanpa error konsol. Yang kurang: satu kebocoran kata Solar di Beranda, latar abu-abu muda di luar token, dan beberapa detail kejujuran/kerapian kecil (T3–T6). Satu putaran perbaikan kecil + re-gate sudah cukup; tidak butuh revisi besar.

## Syarat re-gate (semua harus lolos)
1. Teks Beranda tidak mengandung "Solar" (grep = 0) — perbaikan T1.
2. `getComputedStyle(document.body).backgroundColor` = `rgb(255, 255, 255)` — perbaikan T2.
3. Ulang `node ess-go/qa/v0-test.mjs` dari data staging kosong → 37/37 PASS.
4. Screenshot 390px baru dilihat reviewer.

---
**Reality Checker:** worker QA ESS Beranda v0 · **Vonis: NEEDS WORK** · Re-assessment diperlukan setelah T1+T2 diperbaiki.
