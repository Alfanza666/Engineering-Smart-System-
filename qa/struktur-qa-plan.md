# Rencana QA Struktur ESS — Reality Checker (Hana)

Tanggal: 13 Des 2026 · Status awal: **NEEDS WORK** (default, sampai bukti lengkap membuktikan sebaliknya)
Sifat dokumen: rencana uji + kriteria verdict. Bukan hasil uji, bukan klaim PASS.
Batasan: QA tidak mengedit `main.go`; temuan dikembalikan ke integrator.

## 0. Koreksi owner yang mengikat rencana ini (13 Des 2026 00:51 WITA)

- Tombol tengah **QUICK ACTION TETAP ADA**. Yang diganti adalah slot Utility/Sparepart di nav.
- Nav mobile final, urut persis: **Beranda · Monitoring · Input (tengah) · Laporan · Lainnya**.
- Konsekuensi QA: quick action diuji **ada dan berfungsi** (bukan dihapus). Label "Utility" dan
  "Sparepart" **tidak boleh** muncul sebagai item nav bawah; keduanya hidup di dalam
  Monitoring/Lainnya. Temuan lama yang menyarankan menghapus quick action = gugur.

## 1. Dasar aturan → keputusan QA → bukti yang dituntut

| Sumber | Aturan spesifik | Keputusan di rencana ini | Bukti yang bisa dicek |
|---|---|---|---|
| `agency-agents/testing/testing-reality-checker.md` | Default "NEEDS WORK"; jangan sertifikasi tanpa screenshot evidence lengkap; klaim "zero issues"/skor sempurna = red flag | Verdict awal NEEDS WORK; LOLOS hanya lewat §6 | Matriks §2 terisi penuh + file screenshot |
| Reality Checker | Cross-check klaim vs file/screenshot/`test-results.json`; jangan percaya laporan | Setiap klaim integrator dicocokkan ke screenshot + JSON hasil gate/uji | `slop-gate-results.json`, `test-results.json`, log API |
| Reality Checker | Automatic fail: journey rusak, inkonsistensi antar-device, load >3 dtk, elemen interaktif mati | Jadi pemicu NEEDS WORK otomatis di §6.2 | Probe dead-tap, timing, screenshot 390 vs desktop |
| `qa/slop-audit/CARA-KERJA-BARU.md` #1 | Gate visual terukur wajib jalan sebelum deploy; exit non-zero = tidak deploy | `slop-gate.mjs` lama diperluas ke layar struktur baru (§3.4), bukan diganti | Exit code + `slop-gate-results.json` |
| CARA-KERJA-BARU #2–3 | Matriks screenshot semua layar × role relevan, 390px + desktop, dibaca agen non-integrator; verdict independen tertulis | Matriks §2 ditandatangani Hana, bukan integrator | Checklist §2.3 terisi per baris |
| CARA-KERJA-BARU #4 | Anggaran waiver maks 3/rilis, eksplisit | §6.3; waiver tidak berlaku untuk fungsi/RBAC/integritas data | Daftar waiver di laporan verdict |
| CARA-KERJA-BARU #5 | Assertion spec↔render terukur | Ambang font/chart/nav di §3 diukur dari computed style & bounding box, bukan dilihat sekilas | Output probe per layar |
| CARA-KERJA-BARU #6–7 | Lint copy; satu fakta satu tempat; status tidak mengarang | §3.5 + §3.6 | Probe copy terlarang + audit duplikasi fakta |
| CARA-KERJA-BARU #8 | PASS fungsi ≠ PASS visual, disebut terpisah | Verdict §6 memisahkan dua scope | Laporan verdict dua baris scope |
| CARA-KERJA-BARU #9–10 | Screenshot berdampingan referensi owner; empty state data kurus | §2.2 state wajib (empty) + berdampingan untuk Beranda/Monitoring | File `side-by-side-*.png`, shot empty |
| `qa/slop-audit/slop-gate.mjs` (gate lama) | Ambang: teks ≤12px ≤25%, kontras AA ≥4.5 (teks besar ≥3), pill ≤6/layar, eyebrow=0, overflowX=0, target sentuh <44px = gagal, font input bukan Arial, copy terlarang, desktop `scrollHeight` ≤2700, console error = gagal, gate hanya staging lokal | Semua ambang lama **dipertahankan apa adanya** dan diterapkan ke layar baru; §3 menambah ambang font-maks/chart/nav yang belum ada di gate lama | Perluasan probe §3.4; hasil per layar di JSON |

Catatan kejujuran scope: gate lama memprobe layar lama (`utility/poc/sparepart/laporan/kalibrasi`,
`pengguna/import/pengaturan/audit`, `lainnya`, `input-cepat`) untuk 6 role staging
(operator, spv, shift-leader, admin-sparepart, management, administrator).
Struktur baru memecah layar jadi Monitoring/Input/Riwayat per section — gate lama **belum**
mencakup layar-layar itu. Mengklaim "gate lulus" dari cakupan lama untuk struktur baru = fantasy
approval, otomatis NEEDS WORK.

## 2. Matriks screenshot wajib

### 2.1 Aturan pengambilan

- Viewport: **390×844** (mobile) dan **1440×900** (desktop), `fullPage: true`.
  Tambahan crop viewport (above-the-fold) untuk Beranda, Utility Monitoring, Management overview.
- Data: data staging realistis (bukan kosong) untuk matriks utama; empty state terpisah di §2.2.
  Screenshot diambil setelah gambar/font/chart selesai render (tunggu network idle + animasi
  count-up selesai), bukan saat skeleton.
- Nama file: `<layar>-<role>-<390|desktop>.png`, mis. `input-utility-operator-390.png`,
  `laporan-stok-management-desktop.png`, `quick-action-operator-390.png`.
- Role di bawah adalah role relevan minimum. Jika spec RBAC final memberi akses ke role lain
  (mis. spv/shift-leader boleh Input Utility), role itu **otomatis wajib** masuk matriks ×2
  viewport — ketiadaannya = NEEDS WORK, bukan pengecualian.
- Layar yang tidak ada screenshot-nya = belum diuji, tidak boleh diklaim (CARA-KERJA-BARU #2).

### 2.2 Matriks utama (minimum 84 screenshot)

| # | Layar | Role wajib | 390 | Desktop | Jumlah | Yang harus terlihat/terbukti di shot |
|---|---|---|---|---|---|---|
| 1 | Beranda | operator, spv, shift-leader, admin-sparepart, management, administrator | ✓ | ✓ | 12 | KPI per role benar, nav bawah 5 item (mobile), tidak ada fakta dobel (§3.6), status jujur |
| 2 | Utility Monitoring | operator, spv, shift-leader, management, administrator | ✓ | ✓ | 10 | 4 kotak utility sejajar (LWBP, WBP, Air, Gas), panah tren, chart label tidak bertabrakan (§3.3) |
| 3 | Input Utility | operator, administrator | ✓ | ✓ | 4 | Form tanggal+meter+angka, target sentuh ≥44px, font input bukan Arial |
| 3b | Input Utility — akses ditolak | management (read-only) | ✓ | — | 1 | Tombol simpan tidak ada/nonaktif beralasan, atau layar penolakan yang jelas |
| 4 | Riwayat Utility | operator, spv, management, administrator | ✓ | ✓ | 8 | Tabel/list per tanggal, aksi koreksi terlihat untuk role berhak, tidak ada baris dobel tanggal+meter |
| 5 | Stok | admin-sparepart, operator, management, administrator | ✓ | ✓ | 8 | Saldo stok, indikator stok kritis, pencarian/filter bekerja (shot hasil filter 1× di 390) |
| 6 | Input Stok (Barang Masuk) | admin-sparepart, administrator | ✓ | ✓ | 4 | Form barang masuk lengkap; ini kontrol positif untuk uji penolakan operator |
| 6b | Input Stok — operator ditolak | operator | ✓ | ✓ | 2 | Menu/tombol Barang Masuk tidak tampil; akses langsung via route/hash = penolakan jelas, bukan form |
| 7 | Pemakaian | operator, admin-sparepart, administrator | ✓ | ✓ | 6 | Form pemakaian, pilihan barang+jumlah, validasi stok tidak cukup |
| 8 | Riwayat Pemakaian | operator, admin-sparepart, spv, management, administrator | ✓ | ✓ | 10 | Riwayat per tanggal/pemakai, total biaya konsisten dengan Laporan Pemakaian |
| 9a | Laporan — Utility | operator, management | ✓ | ✓ | 4 | Filter periode, total per utility, tombol export terlihat |
| 9b | Laporan — Stok | admin-sparepart, management | ✓ | ✓ | 4 | Mutasi masuk/keluar/saldo, filter periode, tombol export |
| 9c | Laporan — Pemakaian | operator, admin-sparepart, management | ✓ | ✓ | 6 | Total pemakaian + biaya per periode, tombol export |
| 9d | Laporan — section lain yang tampil di build (POC/Kalibrasi bila masih ada) | role pemilik section + management | ✓ | ✓ | ≥4 | Section yang ada di UI tidak boleh tanpa layar laporan teruji; bila section dihapus dari build, catat buktinya (shot Lainnya tanpa section itu) |
| 10 | Management overview | management, administrator | ✓ | ✓ | 4 | Ringkasan lintas section, angka sama dengan laporan per section (satu fakta satu tempat lintas layar) |
| 10b | Management overview — ditolak | operator | ✓ | — | 1 | Route langsung ditolak, menu tidak tampil |

Subtotal matriks utama: **84** (tanpa 9d; 9d menambah sesuai build).

### 2.3 State wajib tambahan (minimum 10 screenshot)

| State | Role × viewport | Jumlah | Bukti |
|---|---|---|---|
| Quick action terbuka (sheet Input) | operator, admin-sparepart, management × 390 | 3 | Item sheet terfilter role: operator melihat Input Utility/Pemakaian, **tidak** melihat Barang Masuk; admin-sparepart melihat Barang Masuk; management tidak melihat aksi tulis (atau sheet tidak membuka aksi tulis) |
| Empty state data kurus (hari pertama) | Beranda, Utility Monitoring, Stok, Riwayat Utility × 390 (operator/admin-sparepart) | 4 | Tidak ada status karangan ("Tercatat"/"Beres" untuk data kosong dilarang), ada ajakan input yang benar |
| Duplikat utility ditolak | operator × 390 | 1 | Pesan penolakan spesifik Bahasa Indonesia (§4.1) |
| Koreksi utility berhasil | operator × 390 | 1 | Nilai terkoreksi tampil di Riwayat, tanpa baris baru |
| Barang Masuk operator ditolak (hasil klik/route) | operator × 390 | 1 | Penolakan UI; pasangan uji API di §4.2 |

**Total minimum: 94 screenshot** (+9d). Berdampingan referensi owner wajib untuk Beranda dan
Utility Monitoring (390 + desktop) bila referensi owner untuk struktur baru tersedia.

### 2.4 Penandatanganan matriks

Setiap baris matriks dicatat: file, tanggal ambil, build/commit, dibaca oleh Hana (non-integrator),
hasil (lolos / temuan + tingkat). Screenshot yang hanya diambil tapi tidak dibaca = tidak dihitung
(akar kegagalan CARA-KERJA-BARU #5).

## 3. Checklist terukur anti-slop & font

Semua angka diukur dari render (computed style / bounding box via probe Playwright), bukan perkiraan
visual. Ambang gate lama dipertahankan; ambang baru ditandai **[baru]**.

### 3.1 Font — ukuran maksimum dan minimum **[baru, kecuali disebut gate lama]**

| Elemen | 390px | Desktop | Cara ukur |
|---|---|---|---|
| Judul halaman (H1) | 20–22px, maks **22** | 24–26px, maks **26** | computed `fontSize` elemen judul |
| Judul section/kartu | 16–18px, maks **18** | 16–18px, maks **18** | idem |
| Angka KPI | 24–28px, maks **28** | 28–32px, maks **32** | idem; >32 di layar mana pun = gagal |
| Label KPI | 12–13px | 12–13px | idem |
| Body/teks utama | 14–16px, min **14** | 14–16px, min **14** | distribusi ukuran teks daun |
| Tombol | 14–15px semibold | 14–15px | computed style tombol utama |
| Tabel/list | 13–14px, header 12–13px | 13–14px | idem |
| Caption/metadata | min **12px** | min **12px** | tidak ada teks <12px kecuali label sumbu chart (§3.3) |
| Proporsi teks ≤12px | ≤**25%** dari teks daun terlihat (gate lama) | sama | probe `pct12` |
| Keluarga font | Body Inter; judul Space Grotesk; mono (JetBrains Mono 12–13px) hanya angka/kode; font input bukan Arial (gate lama) | sama | computed `fontFamily` |
| Angka KPI/tabel | `tabular-nums` aktif | sama | computed `fontVariantNumeric` |
| Bobot font per layar | maks **3** bobot berbeda | sama | himpunan `fontWeight` teks daun |
| Line-height body | ≥1.35 | ≥1.35 | computed style |

Pelanggaran ukuran maks judul/KPI adalah slop terukur (hierarki berteriak), bukan selera:
satu layar melanggar = temuan mayor; pola di ≥3 layar = NEEDS WORK otomatis.

### 3.2 Anti-slop umum (gate lama, berlaku semua layar §2)

- [ ] Kontras teks ≥4.5:1 (teks besar ≥24px, atau ≥18.66px bold: ≥3:1); nol pelanggaran.
- [ ] Pill ≤6 per layar.
- [ ] Eyebrow (uppercase + letter-spacing >0.3px) = 0.
- [ ] Overflow horizontal = 0px di 390 dan desktop.
- [ ] Target sentuh interaktif: tinggi ≥44px, nol pengecualian untuk aksi utama.
- [ ] Copy terlarang = 0: `All modules`, `Overview`, `More`, `Close`, `baseline`, `ORS`,
      `Contoh:`, `Segera hadir`, `Disimpan sampai ready` (daftar gate lama) + copy tutorial/developer
      dan label parenthetical teknis. UI Bahasa Indonesia.
- [ ] Console error / pageerror = 0 selama seluruh matriks.
- [ ] Desktop: `scrollHeight` ≤2700px (3 viewport) per layar; layar tidak melar.
- [ ] Dead tap = 0: setiap tombol/menu/kartu yang terlihat bisa diklik menghasilkan navigasi,
      sheet, atau umpan balik; popover/sheet menutup saat navigasi, Escape, dan klik luar.
- [ ] Radius/shadow hanya dari token desain yang disepakati; nilai acak di luar token = temuan.
- [ ] Status jujur: tidak ada label sukses/status untuk data yang belum ada (cek di empty state §2.3).

### 3.3 Chart **[baru]**

- [ ] Label sumbu/legenda **tidak bertabrakan**: irisan bounding box antar-label = 0px²
      (diukur probe, bukan dikira-kira dari screenshot).
- [ ] Label sumbu-x maks **6** tick di 390px, maks **8** di desktop; selebihnya dijarangkan/diagregasi.
- [ ] Ukuran label chart 11–12px (satu-satunya pengecualian min 12px; tetap dihitung di `pct12`),
      kontras ≥4.5:1.
- [ ] Tidak ada label terpotong/clip di tepi kartu; tidak ada ellipsis pada label sumbu.
- [ ] Satuan tampil satu kali (judul sumbu/legenda), tidak diulang di tiap tick.
- [ ] Nilai yang sama tidak ditampilkan sebagai KPI **dan** label chart **dan** tabel di layar yang
      sama tanpa beda granularitas yang dilabeli (lihat §3.6).

### 3.4 Nav & quick action (koreksi owner 13 Des 00:51)

- [ ] Nav mobile tepat **5 item**, urut: Beranda · Monitoring · **Input** · Laporan · Lainnya.
      Label "Utility"/"Sparepart" tidak ada di nav bawah (boleh ada di dalam Monitoring/Lainnya).
- [ ] Tombol tengah Input: target sentuh ≥48×48px, diameter visual 52–64px (menonjol tapi tidak
      menelan layar), label "Input" terbaca ≥11px, tidak menutupi konten/aksi di belakangnya
      (konten bawah punya padding aman ≥ tinggi nav + tombol).
- [ ] Klik Input membuka sheet quick action ≤1 ketuk dari layar mana pun; sheet berisi aksi input
      terfilter role (§2.3), tiap item ≥44px, rute tujuan benar (Input Utility/Pemakaian/Barang
      Masuk sesuai role), sheet menutup via Escape/klik luar/pilih item.
- [ ] Quick action bukan dead tap dan bukan duplikat membingungkan: aksi yang sama tidak muncul
      sebagai tombol lain yang setara di layar yang sama tanpa alasan (satu fakta satu tempat
      berlaku juga untuk aksi utama).
- [ ] State aktif nav benar per layar: Beranda→Beranda; Utility Monitoring/Stok→Monitoring;
      Input Utility/Input Stok/Pemakaian→Input (atau tidak ada yang aktif bila sheet tertutup —
      pilih satu perilaku, konsisten); semua Laporan→Laporan; sisanya→Lainnya.
- [ ] Desktop: padanan nav (sidebar/topbar) memuat kelima tujuan yang sama + aksi Input sebagai
      tombol primer yang terlihat; tidak ada tombol tengah melayang yang menutupi konten.
- [ ] Role read-only (management): quick action tidak menawarkan aksi tulis; bila sheet tetap
      dibuka, isinya hanya aksi baca yang sah — tidak ada item yang berakhir penolakan.

### 3.5 Perluasan probe gate (untuk integrator, QA yang menilai hasilnya)

`slop-gate.mjs` diperluas — bukan ditulis ulang dari nol — agar memprobe layar §2 dan mengukur:
ukuran font maks per peran elemen (judul/KPI), irisan bounding box label chart, jumlah tick sumbu-x,
item + urutan nav bawah, keberadaan/ukuran tombol tengah, dan duplikasi fakta §3.6.
Gate tetap hanya staging lokal, exit non-zero = tidak deploy. QA menjalankan/menilai gate;
integrator tidak menilai gate-nya sendiri.

### 3.6 Satu fakta satu tempat

- [ ] Di Beranda, tiap fakta (pemakaian utility hari ini per jenis, status input hari ini,
      jumlah stok kritis, biaya pemakaian periode berjalan) muncul **satu kali** sebagai KPI/status.
      Pengulangan hanya boleh bila granularitas beda dan dilabeli jelas (mis. tren 7 hari vs hari ini).
- [ ] Angka yang sama di Beranda, Monitoring, Laporan, dan Management overview harus **identik**
      untuk periode yang sama — selisih angka antar-layar = temuan kritis (bukan slop, tapi data).
- [ ] Probe: pasangan (label ternormalisasi + nilai) yang muncul >1× di satu layar dilaporkan;
      Hana memutuskan sah (beda granularitas) atau duplikasi. Keputusan dicatat, bukan diabaikan.

## 4. Uji fungsi

Prinsip: tiap uji punya kontrol positif dan negatif, assert di UI **dan** di API/DB
(status HTTP, jumlah baris, saldo), serta screenshot/log sebagai bukti. "Berhasil di UI"
tanpa cek data = belum teruji. Uji destruktif hanya di staging lokal.

### 4.1 Duplikat utility tanggal sama

Kunci unik yang diasumsikan: **tanggal + jenis/meter utility**. Bila spec menetapkan kunci lain,
spec yang menang dan uji disesuaikan sebelum jalan — bukan sesudah gagal.

1. Operator input utility tanggal T, meter M, nilai V1 → **berhasil**; baris muncul di Riwayat.
2. Operator input lagi tanggal T, meter M yang sama (nilai sama maupun beda) → **ditolak di UI**
   dengan pesan spesifik Bahasa Indonesia yang menyebut tanggal/meter dan mengarahkan ke koreksi
   (bukan "Error", bukan diam, bukan sukses palsu). Ini penolakan "kedua kali" yang wajib terbukti.
3. Ulangi langkah 2 langsung via API (bypass UI) → ditolak **4xx** (ideal 409 Conflict),
   jumlah baris tanggal T meter M tetap **1**, nilai tetap V1.
4. Kontrol positif: tanggal T, meter **berbeda** → berhasil. Tanggal berbeda, meter M → berhasil.
   (Menolak yang sah = sama gagalnya dengan menerima duplikat.)
5. **Koreksi tetap bisa**: dari Riwayat, koreksi baris T/M ke nilai V2 → berhasil, baris yang sama
   berubah (tidak lahir baris kedua), Riwayat + Monitoring + Laporan menampilkan V2,
   audit mencatat pelaku + waktu + nilai lama→baru.
6. Koreksi oleh role tanpa hak (management) → ditolak UI + API 403, nilai tidak berubah.
7. Screenshot: penolakan langkah 2, hasil koreksi langkah 5.

### 4.2 Barang Masuk (Input Stok) — operator ditolak, admin-sparepart bisa

1. Operator: menu/tombol Barang Masuk **tidak tampil** di Stok, Lainnya, dan sheet quick action.
2. Operator akses langsung route/hash Input Stok → layar penolakan jelas, form tidak bisa disubmit.
3. Operator POST Barang Masuk langsung via API → **403**, saldo stok dan riwayat mutasi tidak berubah.
4. Kontrol positif: admin-sparepart input Barang Masuk yang sama via UI → berhasil,
   saldo Stok bertambah tepat sejumlah, mutasi tercatat di Laporan Stok, audit tercatat.
5. Administrator: sesuai spec RBAC (bila berhak, kontrol positif; bila tidak, penolakan seperti operator).
6. Screenshot: §2 baris 6/6b + sheet quick action operator (§2.3).

### 4.3 Login & role

Untuk keenam role staging (operator, spv, shift-leader, admin-sparepart, management, administrator):

- [ ] Login benar → mendarat di Beranda role tersebut; nama/role tampil benar; nav sesuai §3.4.
- [ ] Password salah → ditolak, pesan tidak membocorkan apakah username ada.
- [ ] Akses route terlarang per role (minimal: operator→Management overview & Input Stok;
      management→Input Utility & Input Stok; non-administrator→pengaturan/pengguna bila ada)
      → ditolak UI + API 403, bukan layar kosong/error mentah.
- [ ] Logout → sesi berakhir; tombol Back/route langsung tidak membuka layar terproteksi.
- [ ] Sesi kedaluwarsa/token tidak valid → diarahkan login, data tidak tampil sebagian.
- [ ] Management read-only menyeluruh: tidak ada aksi tulis yang bisa disubmit dari layar mana pun
      (termasuk quick action, §3.4).

### 4.4 Laporan & export (tiap section §2 baris 9)

Untuk Laporan Utility, Stok, Pemakaian (+ section lain di 9d):

- [ ] Filter periode (hari/bulan/rentang) mengubah data; total laporan = jumlah baris Riwayat
      periode yang sama (rekonsiliasi angka, bukan sekadar tampil).
- [ ] Export (CSV/XLSX sesuai build) terunduh: nama file menyebut section+periode, header benar,
      jumlah baris = baris laporan, angka terbaca sebagai angka (bukan teks), total export = total layar.
- [ ] Periode kosong → laporan empty state jujur + export kosong yang valid (header saja) atau
      penolakan jelas; tidak ada file rusak/500.
- [ ] Role tanpa hak section tersebut tidak bisa membuka laporan maupun export via API langsung (403).
- [ ] Angka laporan konsisten dengan Beranda/Management overview untuk periode sama (§3.6).

### 4.5 Journey utama (end-to-end, per role pemilik)

1. Operator: login → quick action Input → Input Utility hari ini → Monitoring berubah →
   Riwayat ada → Laporan Utility periode ini memuatnya. Tanpa dead tap di tengah jalan.
2. Admin-sparepart: login → quick action Input → Barang Masuk → Stok bertambah → Laporan Stok cocok.
3. Operator pemakaian: Pemakaian barang → stok berkurang → Riwayat Pemakaian + Laporan Pemakaian cocok;
   pemakaian melebihi stok ditolak dengan pesan jelas, stok tidak jadi negatif.
4. Management: login → Management overview → turun ke Laporan tiap section → export. Tanpa aksi tulis.
5. Waktu muat tiap layar utama ≤3 detik di staging (automatic-fail trigger Reality Checker);
   catat angka ukurnya, bukan kesan.

## 5. Paket bukti yang wajib diserahkan integrator

1. ≥94 screenshot §2 sesuai penamaan, diambil dari build yang sama yang dinilai.
2. `slop-gate-results.json` hasil gate yang sudah diperluas (§3.5) + exit code 0.
3. `test-results.json` uji fungsi §4: tiap kasus PASS/FAIL + assert API/DB, bukan hanya UI.
4. Log request API untuk penolakan (duplikat 4xx, operator Barang Masuk 403) — tanpa kredensial/token.
5. File export contoh tiap section laporan.
6. Daftar waiver (maks 3) bila ada, dengan alasan; tanpa daftar = dianggap nol waiver.
7. Klaim PASS menyebut scope terpisah: **PASS fungsi** dan **PASS visual** dinilai sendiri-sendiri.

Bukti dari build/commit berbeda-beda dicampur dalam satu paket = paket ditolak, verdict NEEDS WORK.

## 6. Kriteria verdict

### 6.1 LOLOS — semua syarat berikut terpenuhi sekaligus

- Matriks §2 lengkap (≥94 shot + 9d), dibaca dan ditandatangani Hana non-integrator.
- Gate visual terukur (§3.2 + perluasan §3.5) exit 0 di semua layar × role relevan × 2 viewport.
- Nol pelanggaran ambang font maks judul/KPI (§3.1), nol tabrakan label chart (§3.3),
  nav + quick action persis §3.4, nol duplikasi fakta tak terjelaskan (§3.6).
- Seluruh uji fungsi §4 PASS, termasuk penolakan duplikat kedua kali + koreksi berhasil,
  penolakan Barang Masuk operator di UI **dan** API, login 6 role, rekonsiliasi + export laporan.
- Paket bukti §5 lengkap, satu build, scope fungsi/visual dinyatakan terpisah.
- Waiver ≤3, tercatat, dan tidak menyentuh §6.2.

LOLOS berarti layak diajukan ke owner untuk uji jari/keputusan deploy — bukan deploy otomatis,
dan bukan klaim "sempurna/zero issues" (klaim seperti itu justru red flag menurut role ini).

### 6.2 NEEDS WORK — cukup satu pemicu

- Screenshot matriks kurang, tidak dibaca, atau dari build berbeda.
- Gate exit non-zero, atau gate belum diperluas ke layar struktur baru tapi diklaim lulus.
- Duplikat utility tanggal+meter sama diterima (UI atau API), atau koreksi yang sah ikut tertolak.
- Operator bisa Barang Masuk lewat jalur mana pun (UI, quick action, route langsung, API).
- Role bisa membuka/menulis di luar haknya; management bisa menulis.
- Angka antar-layar/laporan/export tidak rekonsiliasi; stok bisa negatif.
- Quick action hilang, mati (dead tap), tidak terfilter role, atau nav menyimpang dari
  Beranda · Monitoring · Input · Laporan · Lainnya.
- Overflow, dead tap, console error, target sentuh utama <44px, kontras gagal,
  label chart bertabrakan, judul/KPI melampaui maks §3.1 secara berpola (≥3 layar).
- Status karangan di empty state; copy terlarang/tutorial di UI produksi.
- Journey utama §4.5 putus atau muat >3 detik.
- Laporan integrator mengklaim PASS visual dari bukti fungsi saja (atau sebaliknya).

### 6.3 Waiver

Maks 3 per rilis, tertulis dengan alasan dan persetujuan owner atas hasil akhir.
Tidak ada waiver untuk: integritas data (duplikat, stok negatif, rekonsiliasi), RBAC/penolakan role,
quick action/nav sesuai koreksi owner, dead tap journey utama. Waiver bahasa desain tidak
menyelundupkan waiver kepadatan/hierarki/kejujuran status (CARA-KERJA-BARU #4).

### 6.4 Format laporan verdict Hana

```
Verdict: LOLOS / NEEDS WORK
Scope fungsi: PASS/FAIL — bukti: test-results.json (<n>/<n>), log API penolakan
Scope visual: PASS/FAIL — bukti: matriks <n> shot dibaca, slop-gate exit <code>
Temuan kritis: ... (layar, role, viewport, file bukti)
Temuan mayor/minor: ...
Waiver dipakai: <n>/3 — ...
Syarat re-gate: perbaikan apa + bukti apa yang harus diserahkan ulang
```

Re-gate setelah perbaikan mengulang matriks layar terdampak + gate penuh;
screenshot lama tidak dipakai ulang untuk build baru.
