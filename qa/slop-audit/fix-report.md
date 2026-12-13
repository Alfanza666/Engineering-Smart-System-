# Laporan Perbaikan AI Slop ESS v1.1.0

- Tanggal: 12 Des 2026 malam WITA. Peran: Frontend, satu-satunya pengedit `main.go`.
- **Tidak deploy.** Integrator yang deploy. Logika bisnis/API/permission/data tidak diubah:
  diff di luar blok `htmlPage` = nol (backend dikembalikan persis dari backup).
- Backup sebelum edit: `main.go.bak-slop-pre` (295K, sama dengan live v1.1.0).
- Build: `~/workspace/tools/go/bin/go build` OK, `go vet` OK.
- Staging lokal salinan data seed QA (6 role NIK 900001–900006, 3 material, gas 4 hari,
  meter lain angka awal), port 3333. Data staging lama hilang saat VM restart di tengah
  pekerjaan; seed dibuat ulang via API yang sama seperti `qa/feedback-test.mjs`.
- Keputusan owner yang menang atas audit dipertahankan: splash video ±5 detik (ketuk
  untuk lewati), 4 kotak utility sejajar satu baris, logo owner, Space Grotesk+Inter+
  JetBrains Mono, PWA v1.1.0, `#00268C`/emas, merah hanya tren naik/kritis, PM/CM/WO
  tersimpan tidak tampil, gas kg, Barang Masuk hanya Admin Sparepart.

## Angka sebelum → sesudah (terukur)

| Ukuran | Sebelum (audit) | Sesudah (gate) |
|---|---|---|
| Teks ≤12px | 69% dari 3.212 elemen (K-04) | **0%** di 39 layar terprobe |
| Kontras <4.5:1 | muted/bg 4,27; konsumsi 3,92; tombol desktop 2,66 (K-09) | **0 gagal** semua layar |
| Pill per layar | 18–25 (K-10) | **≤1** mobile, 0 desktop |
| Eyebrow tracked-caps | 7+ layar (F-02/K-08) | **0** |
| Font input | Arial 16px ×58 (F-52) | Inter, 0 Arial |
| KPI mobile | 4 kolom 85×194px, label 3 baris (K-05) | 2×2, label 1 baris |
| Desktop Pengguna | scrollHeight 8.840px (K-01) | 1.878px |
| Desktop Audit | 24.569px (K-01) | 2.331px |
| Desktop Utility | 9.685px (K-01) | 2.679px (≤3 viewport) |
| Beranda operator 390 | 2.349px, fakta diulang 5× (K-06) | 1.438px, satu seksi Perlu perhatian |
| Inline `style=""` di main.go | 54 (F-24/G-09) | 2 (lebar progress + svg sparkline dinamis) |
| Definisi `.bottomnav` | 3 lapis saling timpa (F-24) | 1 definisi |
| Overflow horizontal | 0 | 0 |
| Target sentuh <44px tinggi | header 42px, tab 36px (G-04) | 0 di gate |
| Dead tap pencarian | ya (K-02) | tidak, hasil tampil; popover menutup saat navigasi (K-03) |

Gate: `qa/slop-audit/slop-gate.mjs` (exit 1 bila gagal; ambang Hana §7: teks ≤12px
≤25%, kontras ≥4,5, pill ≤6, eyebrow 0, overflow 0, target ≥44px, copy terlarang,
dead tap, popover, scroll desktop ≤3 viewport). Hasil: **GATE LULUS**, 39 layar,
`qa/slop-audit/slop-gate-results.json`. Screenshot sesudah 44 file di
`qa/slop-audit/after/` (6 role Beranda, semua layar operator/admin/management/
admin-sparepart 390px, desktop, login, pencarian, Lainnya, Input cepat, viewport).
Side-by-side: `side-by-side-beranda-390.png`, `-utility-390.png`,
`-sparepart-390.png`, `-lainnya-390.png`, `-pengguna-desktop.png`,
`-audit-desktop.png` — semua dilihat sendiri.

Uji fungsi: `qa/slop-audit/fix-test.mjs` **23/23 PASS** (`fix-test-results.json`):
login 6 role nama utuh, utility simpan 4 meter, POC simpan, pencarian material,
Good Issue kirim + total Rp300.000, Barang Masuk tersembunyi operator + API 403,
Admin Sparepart setujui + Barang Masuk tersimpan, laporan + unduh Excel,
management mode pantau, console error 0.

## Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| hallmark Floor 1 | warna/font lewat token `:root` | token tunggal `--muted #475569`, `--r-card 12/--r-inner 10/--r-chip 6`, meter-air/gas, splash, shadow-pop; input font var | `main.go:692-704`, gate inputFonts |
| hallmark Floor 9 | jangan eyebrow tracked-capitals | semua `.kicker`/uppercase/tracking label dihapus, sentence case | grep uppercase=0, gate eyebrow 0 |
| hallmark Floor 10 | jangan meta titik-tengah/dot dekoratif | meta koma, dot op-pill/nav dihapus, badge bell biru = jumlah notifikasi nyata | grep `·`=0 di UI |
| hallmark Floor 11 | jangan kartu dalam kartu | riwayat/pengguna/stok/meter/overview jadi daftar divider | `.row/.mcard/.ovtile` border-top, screenshot Pengguna |
| no-slop-ui | kartu radius 8–12, shadow maks ringan, tombol tanpa pill, sidebar solid 248px | radius 12/10/6, shadow `0 1px 2px .06`, sidebar full-height border-right | `main.go:899`, side-by-side desktop |
| no-slop-ui | tanpa hero dashboard, chart palsu, copy dekoratif | sapaan 1 baris nama utuh, ring/sparkline/chart kosong disembunyikan, banner tutorial dihapus | Beranda 1.438px, Biaya Rp0 tanpa ring |
| impeccable Operate | keterpindaian, kontras ≥4,5, state jujur | teks 13/14/15px, muted AA, status hanya bila perlu dibedakan, empty 1 baris | gate kontras 0 gagal, teks 12px 0% |
| bahasa-indonesia | copy UI Indonesia | Lainnya/Semua modul/Ringkasan/Catatan perubahan/Import data, audit kalimat manusia | gate copy terlarang, `auditLabel()` |
| referensi owner 209977 | KPI rapat label pendek, utility 4 kotak, badge | KPI 2×2 label 1 baris, utility 4 sejajar dipertahankan, chip meter per entitas | side-by-side Beranda |
| referensi 209989/209990 | konsumsi sejajar input, form transaksi rapat + total | konsumsi 1 baris mobile / kotak tint ≥640px, field readonly sparepart dihapus, total nilai tetap | side-by-side Utility/Sparepart |
| referensi 209987 | sheet modul rapat + item aktif | sheet putih rapat Bahasa Indonesia, item aktif biru muda, tanpa blur/Inggris (gelap tidak ditiru: aplikasi terang) | `after/lainnya-operator-390.png` |

## Temuan → perbaikan (kelompok)

### Blocking (K-01, K-02, K-03, F-24, F-41)
- Tabrakan `.side`: sidebar jadi `.sidebar`, kolom baris jadi `.rowside`
  (`main.go:867,899`). Desktop Pengguna 8.840→1.878px, Audit 24.569→2.331px.
- Pencarian header: popover ditambatkan di bawah header (top 72px), toggle,
  petunjuk "Ketik minimal 2 huruf", hasil modul+material. Gate membuktikan bukan dead tap.
- Popover profil/notifikasi/pencarian menutup di `go()` + Escape + klik luar.
- CSS satu lapis: definisi ganda `.bottomnav`/`.req`/seg dihapus, animasi
  stagger/scale/sheetUp dihapus, `100vw` dihapus, inline style 54→2, kelas
  namespace. `.stickybar` benar-benar sticky di atas bottomnav.

### Keterbacaan (K-04, K-09, F-19, F-52, F-53, G-04)
- Skala 13/14/15/16/20/22, bobot 400/600/700 dominan; `--muted #475569`
  (≥5:1 di bg), placeholder `#52657C`, input/select/textarea/button Inter,
  fokus outline 2px primary, target header/tab 44px, segmen underline.

### Kepadatan/hierarki (K-05, K-06, F-05, F-07–F-14, F-29, F-33, F-38, F-39)
- KPI 2×2 mobile / 4 desktop, label pendek, chip KPI monokrom biru (merah hanya
  stok kosong >0), chip meter tetap per entitas (Listrik emas, Air biru, Gas
  oranye, Solar hijau).
- Satu fakta satu tempat: banner peran, kartu Status hari ini, pill "Isian belum
  lengkap", subjudul "Masuk sebagai…", role di topbar dihapus. Identitas: topbar
  ESS saja, sapaan nama utuh, role+plant+versi hanya di popover profil.
- "Belum diisi" tinggal di KPI utility + Perlu perhatian (daftar meter) + POC;
  kotak utility em-dash tanpa label berulang.
- Status jujur: Biaya Sparepart Rp0 tanpa pill "Tercatat"/ring 0%/sparkline/
  budget; pill hanya antrean menunggu. Kalibrasi kosong tidak tampil di Beranda.
  Overview 5 tile → 4, chart 30 hari → 14 hari terakhir, caption 1 baris,
  padding kanan chart, label tidak terpotong.
- Kartu bersarang → daftar divider (riwayat, pengguna, stok, meter, overview,
  quick action, combo chip dikurangi). Pill/radius/shadow token tunggal,
  eyebrow dihapus, border-left utility dihapus, nomor seksi dihapus.

### Copy Bahasa Indonesia (K-07, F-21, F-23, F-36, F-47–F-50, G-15, G-16)
- More→Lainnya, All modules→Semua modul, Overview→Ringkasan, Audit log→Catatan
  perubahan, Import ORS→Import data; modul belum ada (PM/CM/WO/Handover/Assets/
  Notifications) tidak ditampilkan sama sekali, bukan diburamkan.
- Copy tutorial/developer dihapus: banner peran, scan barcode terkunci, "di
  samping", rumus Mmbtu, skema import mentah, ORS/baseline di UI, label
  parenthetical teknis jadi koma, placeholder "Contoh:" jadi format/kosong.
- Audit log kalimat manusia (`auditLabel/auditEntity`): "Kata sandi diganti",
  "Pengguna dibuat", aktor nama bila dikenal, catatan migrasi demo disembunyikan.
- Pengguna: cari pengguna, baris divider, aksi sekunder (Nonaktifkan tidak merah
  permanen). Import: isi template bahasa manusia + tombol template. Pengaturan:
  kartu bersarang diratakan. Kalibrasi kosong: 1 baris jujur, admin diarahkan import.
- Laporan: hari kosong disembunyikan, Unduh Excel tombol utama, header "POC, pcs".
- Sparepart: field readonly Jenis Transaksi/Nama Material/Harga dihapus, info
  material satu kalimat (nama, kode, harga, stok tersedia), total nilai tetap.
- Management utility mode pantau: input mati + tombol simpan/pratinjau disembunyikan.
- Login: logo 180px, subjudul 1 baris, footer versi dihapus (versi di profil).

### Chart/ring kosong (F-13, F-43, F-44, F-45)
- Ring+sparkline hanya bila ada nilai; chart Beranda hanya bila ≥2 hari berbiaya;
  tren meter <2 titik = 1 baris; progress meter hanya bila batas ditetapkan;
  tabel laporan hanya hari berdata.

## Yang tidak diperbaiki / bukan slop (dengan alasan)

1. **Splash video ±5 detik (F-01/K-11)** — keputusan owner 23:37 "5 detik biar
   mewah", menang atas audit. Tetap bisa diketuk/Lewati, sekali per sesi,
   reduced-motion tidak tampil. Tidak diubah.
2. **4 kotak utility sejajar (F-29 sebagian)** — instruksi owner; yang diubah
   KPI jadi 2×2, kotak utility tetap 4 sejajar dengan teks lebih pendek.
3. **KPI grid + chip pastel meter (F-12/F-14)** — pola referensi owner 209977;
   dipertahankan dalam bentuk rapat 2×2 + warna terikat entitas, bukan acak.
4. **Good Issue / POC** — istilah plant yang dipakai operator; dipertahankan
   sadar, bukan kebocoran bahasa. Semua label lain Indonesia.
5. **Dark mode aplikasi (D-05)** — aplikasi terang saja; splash gelap mengikuti
   sistem (aset owner). Dark mode penuh bukan scope perbaikan slop dan berisiko
   regresi Senin operator-ready. Dicatat untuk keputusan owner.
6. **Format tanggal/jam native (F-37)** — `lang="id"` sudah ada; tampilan picker
   mengikuti locale perangkat. Di headless QA locale Inggris tampil 12/12/2026
   dan PM; di HP Indonesia tampil format Indonesia. Tidak diganti text input
   karena risiko salah isi operator.
7. **Logo terbaca "CSS" (S-01)** — aset owner, tidak boleh digambar ulang;
   diperkecil di login agar tidak mendominasi.
8. **Utility mobile masih 3.782px** (form + meter + tren + riwayat koreksi).
   Form tugas utama selesai di ±2 viewport pertama dengan tombol simpan sticky;
   riwayat dibatasi 6 baris awal. Menyembunyikan meter/tren/riwayat di balik
   lipatan berisiko untuk koreksi operator Senin, jadi dipertahankan terlihat.
   Desktop Utility 2.679px ≤3 viewport.
9. **Wajib ganti kata sandi (S-05)** — tidak diuji visual ulang ronde ini;
   alur fungsi tidak diubah. Perlu cek screenshot integrator sebelum deploy.
10. **Sheet gelap referensi (F-32)** — tidak ditiru gelapnya karena aplikasi
    terang; yang diambil kepadatan + status aktifnya.

## Berkas

- `main.go` (diubah), `main.go.bak-slop-pre` (backup), `changelog.txt` (entri baru).
- `qa/slop-audit/slop-gate.mjs` + `slop-gate-results.json` (gate permanen).
- `qa/slop-audit/fix-test.mjs` + `fix-test-results.json` (uji fungsi 23/23).
- `qa/slop-audit/after/` 44 screenshot, `qa/slop-audit/side-by-side-*.png` 6 pasang.
- Belum deploy; binary staging hanya di /tmp. Integrator: build dari main.go ini,
  deploy, lalu verifikasi eksternal + uji jari owner.
