# ESS Go v3 — Reality Check (QA)

Tanggal cek: 10 Desember 2026
Role: Reality Checker (`~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md`)
Bukti yang diperiksa sendiri:

- `qa/v2-beranda-390.png` (780×1688 px, viewport 390×844 @2x)
- `qa/v2-login-390.png`, `qa/v2-utility-390.png`, `qa/v2-approve-390.png` (780×1688 px)
- `qa/v2-beranda-desktop.png`, `qa/v2-utility-desktop.png` (1280×900 px)
- `qa/v2-test.mjs` dan `qa/v2-test-results.json` (17/17 PASS)

## Vonis v2: NEEDS WORK

Bukan READY, bukan layak serah. Alur fungsi dasar terbukti jalan (17/17 di
`v2-test-results.json`: pratinjau 100 m³/Rp2.000.000, POC tersimpan, Good Issue
menunggu persetujuan, approve stok sisa 18, laporan Rp2.000.000), tetapi bukti
visual beranda 390 px menunjukkan UI yang berat, berisik, dan terpotong.
Fungsi jalan ≠ produk selesai. Satu pemicu gagal visual saja cukup menahan vonis;
di v2 ada beberapa sekaligus.

### Alasan visual konkret (dari `v2-beranda-390.png`)

1. **Kartu hitam dominan bertumpuk.** Topbar hitam penuh lebar langsung disambung
   kartu "Perlu perhatian" hitam yang memakan kira-kira sepertiga tinggi
   viewport pertama. Dua blok hitam besar berurutan membuat layar terasa gelap
   dan berat sebelum pengguna membaca satu pun data; isi kartu itu sendiri
   cuma dua kalimat status kosong.
2. **Tombol raksasa, teks membungkus dua baris.** "Isi reading utility" dan
   "Laporan hari ini" tampil sebagai dua blok besar setinggi ±2× tombol normal
   dengan teks bold besar yang patah dua baris di tengah ("Laporan hari /
   ini"). Tombol "Keluar" di topbar juga oversize untuk aksi sekunder.
   Ini pola form polos yang diperbesar, bukan hierarki aksi yang dirancang.
3. **Tipografi oversize dan hierarki terbalik.** "Halo, Operator", judul kartu
   "Reading utility hari ini belum diisi", dan nilai kanan "Rp0" / "Belum ada"
   / "Belum ada" / "0" semuanya besar dan sangat bold, sementara label
   penjelasnya kecil abu-abu. Yang paling menonjol di layar justru ketiadaan
   data. Nilai kosong diteriakkan; informasi nyata tidak ada yang menonjol.
4. **Empty state bertele-tele dan berulang.** Keadaan kosong yang sama
   diucapkan berkali-kali dalam satu layar: "belum diisi" ×2 di kartu hitam,
   lalu "belum ada reading hari ini", "belum ada data POC", "belum ada
   reading", "tidak ada antrean", ditambah "Belum ada" ×2 dan "Rp0".
   Empat baris ringkasan setinggi itu hanya untuk menyampaikan "belum ada
   data". "Rp0" juga menyesatkan: biaya nol terbaca seperti hasil hitungan,
   padahal artinya belum ada reading.
5. **Konten terpotong bottom nav.** Kartu "Input cepat" (Reading / Hasil)
   terpotong tepat di garis bottom nav — ikon dan badan kartu kepotong,
   target sentuh tidak utuh, dan tidak ada petunjuk visual bahwa halaman
   bisa di-scroll lebih jauh. Pola sama di `v2-utility-390.png`: pratinjau
   terpotong di "Pemakaian 100 m³", baris biaya/status di bawahnya tertutup
   nav. Konten terakhir tidak pernah terbukti bisa dicapai utuh.
6. **Redundansi tanpa nilai.** "Plant Banjarmasin" muncul di topbar dan lagi
   di baris tanggal. "Input cepat" mengulang tujuan yang sama dengan dua CTA
   di kartu hitam dan bottom nav 5 item — tiga jalan ke tempat yang sama
   dalam satu layar, sementara daftar meter/status per meter tidak tampil
   sama sekali di beranda maupun utility (utility hanya dropdown satu meter
   terpilih; meter lain tidak terlihat tanpa membuka dropdown).
7. **Bukti approve tidak menunjukkan approve.** `v2-approve-390.png` yang
   diklaim sebagai bukti persetujuan ternyata menampilkan form Sparepart
   (Material Bearing SLS, Jumlah 2, tombol "Kirim permintaan") — tombol
   "Setujui" tidak terlihat di viewport sama sekali. Screenshot desktop juga
   hanya ada beranda + utility; login dan approve desktop tidak ada.
   Klaim bukti lengkap tidak cocok dengan isi file.

### Kelemahan bukti tes v2 (`v2-test.mjs`)

- 17/17 PASS membuktikan alur data, tetapi nol assertion visual: tidak ada cek
  overflow horizontal, konten terpotong nav, ukuran tombol/tipografi, atau
  error console. UI bisa seburuk screenshot di atas dan tes tetap hijau.
- `step('beranda aktif setelah login', true)` adalah PASS hardcoded, bukan
  hasil pemeriksaan. Variabel `meterText` dibaca lalu tidak pernah di-assert.
- Tidak ada uji: login salah ditolak, refresh/login ulang mempertahankan
  data, angka beranda berubah setelah input, klik approve ganda tidak
  mengurangi stok dua kali, scroll sampai bawah di tiap layar.
- Screenshot diambil di posisi scroll atas saja, sehingga pemotongan oleh
  bottom nav tidak pernah tertangkap tes.

Yang sudah terbukti dan tidak boleh regresi di v3: tanpa JSON mentah/`<pre>`,
tanpa label "tanpa shift", label tanggal Indonesia ("Dipilih: 10 Des 2026"),
info tarif terpisah dari nama meter ("Satuan m³ · tarif Rp20.000/m³"),
bottom nav 5 item, sidebar desktop tampil, angka pratinjau/laporan/approve
konsisten (100 m³, Rp2.000.000, stok 20 → 18).

## Kriteria lolos v3 (semua wajib, terukur)

Satu kriteria gagal = vonis tetap NEEDS WORK. Tidak ada lolos sebagian, tidak
ada "sudah diperbaiki" tanpa screenshot + hasil tes dari build v3 yang sama.

### 1. Tipografi terkendali

- [ ] Skala teks terukur via computed style di Playwright (390 px): judul
      layar ≤ 24 px, judul kartu ≤ 18 px, teks isi 14–16 px, label/keterangan
      12–13 px, nilai metrik ≤ 22 px, teks tombol 14–15 px. Tidak ada teks
      isi/label di atas 18 px.
- [ ] Maksimal 2 bobot font dominan per layar (mis. 400/600); nilai kosong
      ("Belum ada", "0") tidak lebih besar/bold dari nilai data asli.
- [ ] Tidak ada teks tombol yang membungkus dua baris di 390 px; label tombol
      satu baris utuh di semua screenshot wajib.

### 2. Tidak ada kartu hitam dominan / tombol raksasa

- [ ] Tidak ada kartu permukaan gelap (near-black) selebar konten dengan
      tinggi > 120 px di beranda 390 px; total area gelap di viewport pertama
      (di luar topbar) ≤ 15% luas viewport, dibuktikan assertion bounding box
      di tes, bukan perkiraan mata.
- [ ] Tinggi semua tombol aksi 44–52 px di 390 px (bounding box terukur),
      termasuk "Keluar"; satu tombol primer menonjol per layar, aksi sekunder
      tampil sekunder.
- [ ] Topbar ringkas: tinggi ≤ 64 px di 390 px, tanpa pengulangan nama plant
      di baris berikutnya.

### 3. Empty state ringkas dan jujur

- [ ] Beranda keadaan kosong: status utility, POC, dan antrean persetujuan
      cukup satu baris ringkas per item (tinggi baris ≤ 56 px) atau satu blok
      kosong gabungan; kata "belum" muncul maksimal 3 kali di seluruh layar
      beranda kosong (dihitung dari teks layar di tes).
- [ ] Tidak ada "Rp0" untuk ketiadaan data; tampilkan status kosong yang
      jelas (mis. "—" atau "Belum diisi") dengan ukuran teks sama seperti
      label, bukan metrik raksasa.
- [ ] Beranda kosong muat wajar: seluruh ringkasan + aksi utama terlihat
      dalam ≤ 1,5× tinggi viewport 390×844 tanpa kartu terpotong di tengah.

### 4. Konten tidak terpotong bottom nav

- [ ] Setiap layar (beranda, utility, POC, sparepart, laporan) punya
      padding bawah ≥ tinggi bottom nav + 16 px (termasuk safe-area).
- [ ] Assertion Playwright per layar: setelah scroll ke paling bawah, tepi
      bawah elemen konten terakhir berada ≥ 12 px di atas tepi atas bottom
      nav; tidak ada elemen interaktif yang tertutup nav.
- [ ] Screenshot posisi scroll-bawah untuk beranda dan utility 390 px
      dilampirkan sebagai bukti; tidak ada kartu/ikon terpotong di garis nav.
- [ ] Overflow horizontal = 0 di 390 px dan desktop
      (`scrollWidth ≤ clientWidth`) di semua layar.

### 5. Daftar meter tampil

- [ ] Layar utility menampilkan daftar semua meter yang aktif (bukan hanya
      dropdown satu pilihan): tiap meter terlihat nama, satuan, tarif, dan
      status reading hari ini (sudah/belum + nilai terakhir bila ada).
- [ ] Jumlah meter di daftar sama persis dengan jumlah dari API/seed pada run
      yang sama (assertion hitung elemen vs respons API); memilih meter dari
      daftar mengisi form meter yang sama.
- [ ] Di 390 px daftar meter terbaca utuh tanpa teks terpotong di tepi kartu,
      dan terlihat di screenshot utility wajib (bukan di bawah lipatan yang
      tertutup nav).

### 6. Screenshot wajib: login / beranda / utility / approve × 390 + desktop

Delapan screenshot dari aplikasi v3 yang berjalan (bukan mockup, bukan file
v2 yang diganti nama), di folder `qa/`:

- [ ] `v3-login-390.png` dan `v3-login-desktop.png`
- [ ] `v3-beranda-390.png` dan `v3-beranda-desktop.png`
- [ ] `v3-utility-390.png` (daftar meter terlihat) dan
      `v3-utility-desktop.png`
- [ ] `v3-approve-390.png` dan `v3-approve-desktop.png` — keduanya wajib
      menampilkan item antrean beserta tombol Setujui (dan Tolak bila ada)
      utuh di dalam viewport, bukan form pengajuan seperti v2.
- [ ] Viewport persis 390×844 untuk mobile dan ≥1280×800 untuk desktop;
      gambar termuat penuh sebelum screenshot; tidak ada tumpang-tindih nav,
      teks terpotong, JSON mentah, atau label teknis parenthetical di
      screenshot mana pun.
- [ ] Desktop memakai lebar layar secara wajar (sidebar + konten), bukan
      kolom mobile di tengah layar kosong.

### 7. Alur Playwright lengkap dalam satu run bersih

Satu file tes v3 (penerus `v2-test.mjs`) yang keluar dengan exit code 0 dan
menulis `v3-test-results.json` berisi base URL, viewport, waktu run, dan
PASS/FAIL per langkah dengan nilai yang diamati. Tanpa PASS hardcoded.
Langkah minimum:

- [ ] Login salah ditolak dengan pesan jelas; login operator berhasil dan
      mendarat di beranda.
- [ ] Beranda kosong memenuhi kriteria 1–4 (assertion tipografi, tinggi
      tombol, area gelap, hitungan kata "belum", tidak ada "Rp0").
- [ ] Utility: daftar meter tampil dan jumlahnya cocok API → pilih meter →
      isi reading → pratinjau pemakaian + biaya benar → simpan → status meter
      di daftar dan angka beranda berubah sesuai.
- [ ] POC: simpan hasil pcs → riwayat dan beranda menampilkan angka yang sama.
- [ ] Good Issue: kirim permintaan → status "Menunggu persetujuan", badge
      antrean tampil, stok belum berkurang.
- [ ] Laporan tanggal yang sama: total utility + POC sama dengan data yang
      baru diinput.
- [ ] Logout → login Admin Sparepart → antrean approve terlihat → Setujui →
      stok berkurang tepat sejumlah permintaan; klik/refresh ulang tidak
      mengurangi stok dua kali.
- [ ] Refresh halaman dan login ulang: data tersimpan tetap ada.
- [ ] Cek scroll-bawah + overflow horizontal + error console = 0 di semua
      layar 390 px; sidebar dan alur dasar tercek di desktop.
- [ ] Tetap lolos cek warisan v2: tanpa `<pre>`/JSON mentah, tanpa teks
      "tanpa shift", label tanggal Indonesia, info tarif terpisah.
- [ ] Kedelapan screenshot wajib diambil oleh run yang sama, dari build yang
      sama dengan yang dites.

## Pemetaan role → aturan → keputusan QA

| Role | Aturan spesifik dari role | Keputusan QA pada ESS Go v2→v3 |
|---|---|---|
| Reality Checker (`testing-reality-checker.md`) | Default status "NEEDS WORK" sampai ada bukti yang sangat kuat; implementasi awal dianggap belum selesai dan butuh 2–3 siklus revisi | Vonis v2 = NEEDS WORK meski tes fungsi 17/17 PASS; v3 adalah siklus revisi berikutnya, bukan formalitas |
| Reality Checker | Jangan sertifikasi tanpa bukti screenshot lengkap; silang-cek klaim terhadap screenshot dan `test-results.json`, jangan percaya laporan | Membuka sendiri `v2-beranda-390.png` dan menemukan kartu hitam dominan, tombol raksasa, empty state berulang, konten terpotong nav; menemukan `v2-approve-390.png` tidak menampilkan tombol Setujui dan screenshot desktop login/approve tidak ada |
| Reality Checker | Pemicu gagal otomatis: perjalanan pengguna rusak, inkonsistensi antarperangkat, elemen interaktif tidak berfungsi/tertutup | Kartu "Input cepat" dan pratinjau utility terpotong bottom nav diperlakukan sebagai pemicu gagal, bukan cacat kosmetik; kriteria v3 mengunci padding bawah + assertion scroll-bawah |
| Reality Checker | Skor sempurna / "zero issues" adalah tanda bahaya, bukan lampu hijau | 17/17 PASS dicurigai dan diaudit: ditemukan PASS hardcoded, variabel tak ter-assert, dan nol assertion visual — tes hijau tidak membuktikan UI layak |
| Reality Checker | Uji perjalanan pengguna lengkap ujung-ke-ujung dengan bukti sebelum dan sesudah | Kriteria v3 mewajibkan satu run bersih login salah → beranda kosong → utility (daftar meter) → POC → issue → laporan → approve → refresh, dengan 8 screenshot dari run yang sama |
| Reality Checker | Nilai jujur dan spesifik; sebut bukti per masalah | Setiap alasan vonis menunjuk file dan isi visualnya; yang sudah terbukti (angka konsisten, tanpa JSON mentah, tanggal Indonesia) diakui dan dikunci sebagai anti-regresi tanpa menaikkan vonis |

## Risiko sisa

- **Regresi fungsi saat merapikan visual:** mengecilkan kartu/tombol dan
  menambah daftar meter menyentuh layar yang sama dengan alur simpan/approve;
  kriteria 7 sengaja menjalankan ulang seluruh alur, bukan hanya cek tampilan.
- **Daftar meter vs data asli:** jumlah dan tarif meter di trial adalah data
  demo; lolos v3 membuktikan kesiapan trial, bukan kesiapan data produksi.
- **Bukti basi:** screenshot dan hasil tes v2 berasal dari build lama; bukti v3
  wajib diambil ulang dari build yang dinilai dalam satu run yang sama.
- **Approve dobel:** stok hanya terbukti berkurang sekali pada satu klik
  bersih; klik ganda/refresh di tengah approve belum teruji sampai kriteria 7
  dijalankan.
