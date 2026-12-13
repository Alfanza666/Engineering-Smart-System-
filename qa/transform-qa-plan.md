# Rencana Uji Playwright — Transformasi ESS (QA Reality Checker / Hana)

| | |
|---|---|
| Aplikasi | `~/workspace/goals/engineering-smart-system-build/ess-go/main.go` (Go, satu berkas, UI tertanam) |
| Live | https://ess.alfanza.my.id — **hanya cek baca** (health + login tampil), tidak ada tulis/akun uji di live |
| Staging | Salinan data live, proses terpisah, semua uji tulis di sini |
| Referensi visual | `~/workspace/user/files/209977_0_iyy1.png` |
| Status awal | **NEEDS WORK** (default Reality Checker) sampai bukti di §12 lengkap dan lolos |
| Dokumen ini | Rencana uji saja. Bukan hasil uji, bukan sertifikasi. Tidak ada klaim PASS di sini. |

## 0. Pemetaan skill → aturan → keputusan → bukti

| Skill / role | Aturan spesifik | Keputusan dalam rencana ini | Bukti yang bisa dicek |
|---|---|---|---|
| agency-agents `testing/testing-reality-checker.md` | Default **NEEDS WORK**; "production ready" butuh bukti visual menyeluruh; klaim "zero issues"/skor sempurna = red flag; automatic-fail: journey rusak, inkonsistensi antar-perangkat, load >3 dtk, elemen interaktif mati | Gate §12: satu automatic-fail = NEEDS WORK; laporan wajib screenshot + `test-results.json`, bukan narasi | Berkas ini §12; artefak uji §11 |
| agency-agents Reality Checker | Cross-check klaim terhadap berkas/screenshot/`test-results.json` aktual, jangan percaya laporan | Setiap kasus uji punya ID + asersi terukur + artefak; angka ORS diverifikasi dari API staging, bukan dari teks UI saja | §4 invariant data; §11 skema hasil |
| AGENTS.md gerbang mutu UI | UI tidak diserahkan tanpa screenshot mobile 390px yang dilihat + uji fungsi nyata (login + alur utama); form polos/JSON mentah di UI = ditolak | Screenshot semua halaman 390px + desktop (§10), side-by-side referensi (§10.3), dead-button crawl (§9) | Daftar screenshot §10.1 |
| Keputusan owner (memori ESS) | Beranda: 4 kotak Utility rapat (LWBP, WBP, Air, Gas) + Cost Sparepart; **tanpa** seksi Perawatan & Work Order; tanpa data mockup; data ORS nyata; Gas = kg langsung | Referensi gambar dipakai untuk pola visual/hierarki, **bukan** meniru angka PM/WO/Alex/Inggris di gambar (§10.3) | Kriteria §5.1, §10.3 |

## 1. Fakta awal dari kode (titik berangkat, bukan asumsi)

Dibaca dari `main.go` saat rencana ini ditulis. Transformasi dinilai terhadap target di brief;
selisih di bawah adalah hal yang **wajib dibuktikan berubah**, bukan dianggap sudah berubah.

- 10 layar (`data-screen`): `beranda, utility, poc, sparepart, laporan, kalibrasi, pengguna, import, pengaturan, audit` (main.go:965–1202). **Belum ada** layar/endpoint Input Barang Masuk.
- Utility saat ini: satu dropdown meter + satu nilai + Pratinjau + Simpan per meter (main.go:1006–1040); API `POST /api/utility` menerima satu `{meter_id, date, value}`. Target transformasi: **terpadu** WBP+LWBP+Air+Gas+Solar dalam satu alur simpan.
- Meter (main.go:185–191): 1 PDAM Produksi (m³, Flow, tarif 20.000), 2 LPG Usage (kg langsung, tarif Rp19.279/kg, laporan Mmbtu = kg × 0,043506105), 3 Solar Usage (Liter langsung, tarif 15.500), 4 Listrik WBP (kWh, tarif 1.553,67, multiply 1000), 5 Listrik LWBP (kWh, tarif 1.035,78, multiply 1000).
- Navigasi saat ini: bottom nav mobile 5 item (`beranda, utility, poc, sparepart, laporan`, main.go:1298) + sidebar desktop berisi 5 + Kalibrasi + (admin: Pengguna, Import ORS, Pengaturan, Audit log). Sidebar **belum** collapsible. Di mobile, Kalibrasi + 4 halaman admin hanya terjangkau lewat kartu di Beranda — transformasi wajib membuktikan semua halaman terjangkau di 390px tanpa jalan buntu.
- Role kode internal: `admin` (Administrator), `operator`, `sparepart` (Admin Sparepart) (main.go:2116–2141). `requireRole` mengembalikan 403. Utility/POC tulis: admin+operator. Approve Good Issue: sparepart+admin, **tidak boleh** memproses permintaan sendiri (main.go:4141–4146). Pengguna/Import/Pengaturan/Audit/Backup/Restore: admin saja.
- Export: `GET /api/export/report?period=daily|monthly&date=|month=&format=csv|xlsx|pdf` (main.go:3621). CSV: BOM UTF-8 + pemisah `;`. XLSX/PDF dibuat manual di Go (zip XML / PDF mentah) — wajib divalidasi isinya, bukan cuma status 200.
- Import: `POST /api/import/{utility,poc,materials,utility-usage,issues,tools,calibration}`, admin saja, duplikat dilewati (idempoten), hasil per baris.
- Konfigurasi proses: `PORT` (default 3200), `ESS_DATA` (path berkas data JSON), `ESS_ADMIN_CREDENTIAL_FILE` (main.go:279, 2294, 4240). Ini tuas staging yang dipakai §2.
- Pola harness lama yang terbukti jalan: `qa/v0-test.mjs` (playwright-core + chromium headless shell, viewport 390×844, `timezoneId: 'Asia/Makassar'`, listener console/pageerror, `step()` → hasil). Harness transformasi mengikuti pola ini, bukan menulis ulang dari nol.

## 2. Lingkungan staging (wajib, sebelum kasus apa pun)

### 2.1 Aturan keras

1. **Live tidak dicemari.** Tidak ada akun uji, reading, POC, Good Issue, barang masuk, import, atau perubahan pengaturan di https://ess.alfanza.my.id. Di live hanya: `GET /api/health`, buka halaman login, screenshot login. Login live hanya bila owner menyerahkan akunnya sendiri untuk cek baca — bukan bagian gate ini.
2. Semua uji tulis berjalan di staging: salinan berkas data live + biner hasil transformasi, port dan berkas data terpisah.
3. Salinan data dibuat sekali per putaran uji penuh; setiap putaran mulai dari salinan segar yang sama agar hasil bisa diulang (deterministik). Hash berkas salinan dicatat di `test-results.json`.
4. Akun uji dibuat **di staging** lewat UI Pengguna (sekalian menguji alur itu) oleh akun administrator staging. Kata sandi uji hanya hidup di berkas kredensial staging (0600) + env harness, tidak ditulis di laporan/screenshot.

### 2.2 Langkah penyiapan (dicatat sebagai bukti, bukan dari ingatan)

```bash
# 1) Salin data live ke staging (cara ambil salinan: backup admin / berkas data server,
#    sesuai akses yang owner setujui; catat waktu + sha256 salinan)
sha256sum qa/staging-transform/ess-data.json

# 2) Jalankan biner transformasi terisolasi
ESS_DATA=$PWD/qa/staging-transform/ess-data.json \
ESS_ADMIN_CREDENTIAL_FILE=$PWD/qa/staging-transform/admin-credential.txt \
PORT=3311 ./ess-go-transform   # nama biner sesuai build transformasi

# 3) Health sebelum uji
curl -s http://127.0.0.1:3311/api/health
```

PASS penyiapan: health 200; berkas data staging ≠ berkas live (path + hash tercatat); proses staging mati tidak memengaruhi live. FAIL: staging menunjuk data live, atau hash tidak tercatat → **seluruh putaran batal**, bukan dilanjutkan.

### 2.3 Akun uji staging (dibuat lewat UI Pengguna, §7.7)

| Akun uji | Role | Dipakai untuk |
|---|---|---|
| `qa-admin` | Administrator (`admin`) | Pengguna, Import, Pengaturan, Audit, export, penolakan Barang Masuk |
| `qa-operator` | Operator | Utility terpadu, POC, buat Good Issue, penolakan Barang Masuk |
| `qa-sparepart` | Admin Sparepart (`sparepart`) | Approve/reject Good Issue, Input Barang Masuk (satu-satunya yang boleh) |
| `qa-sparepart2` | Admin Sparepart | Membuktikan larangan approve permintaan sendiri butuh orang kedua |
| `qa-nonaktif` | Operator, lalu dinonaktifkan | Login ditolak + token lama langsung mati |

Nama tampilan akun uji diawali `QA` agar baris audit/riwayat hasil uji mudah dibedakan dari data ORS asli di salinan.

### 2.4 Tanggal uji

- Tanggal "hari ini" mengikuti jam staging zona `Asia/Makassar` (WITA). Harness Playwright memakai `timezoneId: 'Asia/Makassar'` dan tidak memalsukan jam sistem.
- Isian uji memakai tanggal yang **belum ada datanya** di salinan (periksa dulu lewat API) agar tidak menimpa/menolak karena duplikat ORS; tanggal + nilai uji dicatat di hasil. Koreksi/backdate diuji terpisah di §13 dengan tanggal uji sendiri.

## 3. Harness Playwright (spesifikasi)

- **Runner**: Node + playwright-core + Chromium headless shell (pola `qa/v0-test.mjs`), satu berkas `qa/transform-test.mjs`, keluar dengan kode ≠ 0 bila ada FAIL.
- **Konteks**: (a) mobile 390×844, `deviceScaleFactor: 2`, `isMobile: true, hasTouch: true`; (b) desktop 1440×900. Keduanya `timezoneId: 'Asia/Makassar'`, locale `id-ID`.
- **Listener wajib di setiap halaman**: `console` (type error), `pageerror`, `requestfailed`, respons ≥400 (catat URL+status; 401 sebelum login dan 403 yang memang diuji dicatat sebagai *expected*, bukan disembunyikan diam-diam).
- **Menunggu jujur**: `networkidle` + semua `<img>` `complete && naturalWidth>0` + `document.fonts.ready` + animasi masuk selesai (tunggu elemen target stabil / timeout animasi) sebelum screenshot. Screenshot saat skeleton/animasi setengah = bukti tidak sah, ulangi.
- **Setiap kasus**: ID (§5–§10), langkah, asersi, screenshot bila visual, dan baris di `qa/transform-test-results.json` (§11). Tidak ada kasus "dilihat sekilas".
- **Dialog native** (`confirm`): harness mendaftarkan handler `page.on('dialog')` yang mencatat teks lalu accept/dismiss sesuai kasus; dialog yang muncul tak terduga = FAIL kasus itu.
- **Unduhan**: `page.waitForEvent('download')`, simpan ke `qa/transform-downloads/`, validasi isi (§7.5), bukan hanya nama berkas.
- **API langsung** (untuk 403 dan invariant): `request` context Playwright dengan token dari login UI masing-masing role — membuktikan penolakan server, bukan sekadar tombol disembunyikan.

## 4. Invariant data ORS (dicek sebelum & sesudah seluruh putaran)

Nilai acuan dari brief owner. Diverifikasi lewat API staging **dan** tampilan, sebelum uji tulis dan
sesudah semua uji tulis selesai. Berubah satu pun (selain baris uji bertanda QA) = **automatic FAIL**.

| ID | Invariant | Cara cek terukur | PASS |
|---|---|---|---|
| D-01 | PDAM 10 Des 2026 = **20.905,64** | `GET /api/utility` → reading meter_id 1, date 2026-12-10; nilai tampil di Riwayat Utility format id-ID `20.905,64` | Nilai API = 20905.64 persis; UI menampilkan `20.905,64` |
| D-02 | POC 9 Des 2026 = **100.676 pcs** | `GET /api/poc` date 2026-12-09; Riwayat POC | `pcs = 100676`; UI `100.676 pcs` |
| D-03 | LPG 10 Des 2026 = **189,37 kg** | `GET /api/utility` meter_id 2, date 2026-12-10; laporan harian tanggal itu | Pemakaian 189.37 kg; biaya = 189,37 × 19.279 (bulat rupiah, toleransi ±1); Mmbtu laporan = 189,37 × 0,043506105 (toleransi ±0,01) |
| D-04 | Material **1.009** baris, stok kosong | `GET /api/materials` → panjang array; hitung `stock` 0/kosong | Tepat 1.009 material; stok kosong sesuai salinan awal (tidak terisi oleh transformasi/uji selain barang masuk QA §7.4 yang dicatat) |
| D-05 | Jumlah baris awal = akhir | Hitung readings, POC, issues, materials, audit sebelum; sesudah = awal + baris uji QA yang terdaftar di hasil | Selisih hanya baris QA terdaftar; nol baris ORS hilang/berubah nilai |
| D-06 | Tidak ada data mockup | Teks semua halaman: tidak ada nama/angka contoh gambar referensi (`Alex`, `18.500.000`, `92%`, `2.480 kWh`, dsb.) dan tidak ada akun demo `*@ess.demo` bisa login di staging salinan live | Nol temuan |

Catatan format: angka Indonesia memakai titik ribuan + koma desimal (`20.905,64`). Uji parsing input
memakai format ini (§7.2), dan uji tampilan tidak boleh menerima `20905.64` mentah di UI.

## 5. Beranda

### 5.1 Struktur & isi (390px dan desktop)

| ID | Kasus | PASS terukur |
|---|---|---|
| B-01 | Urutan seksi | Sapaan + tanggal hari ini (Bahasa Indonesia) → 4 kotak Utility (LWBP, WBP, Air PDAM, Gas LPG — urutan rapat sesuai keputusan owner) → Biaya/Cost Sparepart → status isian hari ini → grafik biaya utility 7 hari → Kalibrasi ringkas → antrean Good Issue → (admin saja) kartu Pengelolaan. **Tidak ada** seksi Perawatan & Work Order, PM/CM/WO |
| B-02 | 4 kotak Utility | Tepat 4 kotak; tiap kotak: nama, pemakaian hari ini + satuan benar (kWh/m³/kg), arah tren vs kemarin (panah naik/turun) atau status jujur "belum diisi" — bukan angka karangan; Solar **tidak** jadi kotak kelima di Beranda |
| B-03 | Kotak bisa diketuk | Ketuk tiap kotak → layar Utility terbuka dengan meter itu terpilih/terfokus; bukan dead tap (§9) |
| B-04 | Biaya sparepart | Angka = jumlah Good Issue tercatat dari API (hitung ulang di harness); label periode jelas; bila belum ada budget ditetapkan, tampil jujur tanpa persen karangan |
| B-05 | Status hari ini | Checklist Utility (n dari 5 meter, menyebut meter yang belum diisi), POC, Sparepart antrean; setelah isian uji §7.2/§7.3, status berubah tanpa reload manual |
| B-06 | Grafik 7 hari | 7 titik/bar hari; nilai hari ini = total biaya utility API hari ini; ada label sumbu/aria-label berisi angka (bukan gambar bisu) |
| B-07 | Antrean Good Issue | Jumlah + lencana nav = jumlah `PENDING` dari API; ketuk "Proses" → Sparepart |
| B-08 | Peran | Kartu Pengelolaan hanya untuk admin; operator/sparepart tidak melihatnya **dan** halaman admin tetap 403 lewat API (§6) |
| B-09 | Keadaan kosong jujur | Pada tanggal tanpa isian (staging salinan: hari berjalan), kotak menampilkan belum-diisi, bukan 0 yang menyamar sebagai pemakaian, bukan data kemarin yang disulap jadi hari ini |

## 6. Login & matriks hak akses

### 6.1 Login

| ID | Kasus | PASS terukur |
|---|---|---|
| A-01 | Login benar 3 role | Masing-masing `qa-admin/operator/sparepart` masuk, Beranda aktif, nama + label peran tampil benar (Administrator/Operator/Admin Sparepart) |
| A-02 | Kata sandi salah | Ditolak, pesan Bahasa Indonesia jelas, tetap di layar login, tidak ada token tersimpan |
| A-03 | Username tidak ada / kosong / kata sandi kosong | Ditolak dengan pesan yang sama-sama tidak membocorkan mana yang salah (tidak membedakan "username tidak ditemukan" vs "sandi salah") |
| A-04 | Akun nonaktif | `qa-nonaktif` setelah dinonaktifkan: login ditolak; token yang diterbitkan sebelum penonaktifan langsung 401 pada panggilan API berikutnya |
| A-05 | Sesi persisten & keluar | Reload tetap masuk; Keluar → kembali ke login, token terhapus, tombol Back tidak menghidupkan sesi; API tanpa token = 401 |
| A-06 | Role dibaca segar | Role akun uji diubah admin saat akun itu sedang login → hak baru berlaku pada aksi berikutnya tanpa login ulang (atau dipaksa login ulang dengan pesan jelas — salah satu, dibuktikan, bukan diam-diam memakai role lama) |

### 6.2 Matriks akses (UI **dan** API; menyembunyikan tombol saja tidak cukup)

Setiap sel diuji dua lapis: (1) UI — menu/tombol tampil atau tidak, halaman bisa dibuka atau tidak;
(2) API langsung dengan token role itu — status HTTP persis.

| Kemampuan | admin | operator | sparepart | Endpoint acuan |
|---|---|---|---|---|
| Lihat Beranda/Utility/POC/Sparepart/Laporan/Kalibrasi | ✓ | ✓ | ✓ | GET terkait |
| Simpan Utility terpadu, simpan POC, koreksi Utility/POC | ✓ | ✓ | **403** | `POST /api/utility`, `POST /api/poc`, koreksi `…/utility/`, `…/poc/` |
| Buat Good Issue | ✓ | ✓ | ✓ | `POST /api/sparepart/issue` |
| Approve/reject Good Issue orang lain | ✓ | **403** | ✓ | `POST /api/sparepart/issue/{id}/approve|reject` |
| Approve permintaan sendiri | **403** | **403** | **403** | idem |
| **Input Barang Masuk** | **403** | **403** | ✓ | endpoint transformasi (nama dicatat dari implementasi) |
| Pengguna (buat/ubah/reset/nonaktifkan) | ✓ | **403** | **403** | `/api/users` |
| Import ORS (7 jenis) | ✓ | **403** | **403** | `/api/import/*` |
| Pengaturan (config, baseline meter) | ✓ | **403** | **403** | `/api/config`, `/api/config/meters/` |
| Audit log | ✓ | **403** | **403** | `/api/audit` |
| Backup/restore | ✓ | **403** | **403** | `/api/backup`, `/api/restore` (restore tidak dieksekusi di putaran ini; cukup 403 untuk non-admin + tombol admin ada) |
| Export laporan | ✓ | ✓ | ✓ | `GET /api/export/report` |

PASS matriks: 100% sel sesuai tabel di kedua lapis. Satu sel bocor (mis. operator bisa POST barang
masuk walau tombol disembunyikan) = **automatic FAIL** keamanan.

## 7. Halaman & alur fungsi

### 7.1 Navigasi — desktop sidebar collapsible + mobile bottom nav

| ID | Kasus | PASS terukur |
|---|---|---|
| N-01 | Desktop 1440px: sidebar tampil | Semua tujuan terlihat: Beranda, Utility, POC, Sparepart, Laporan, Kalibrasi + (admin) Pengguna, Import ORS, Pengaturan, Audit log; item aktif ditandai visual + `aria-current="page"` |
| N-02 | Sidebar collapsible | Tombol ciutkan: sidebar menyempit jadi ikon saja, label hilang, konten melebar, tidak ada teks terpotong/overflow; tombol yang sama (atau jelas) mengembalikannya; `aria-expanded` berubah benar; keadaan ciut bertahan setelah pindah halaman (dan setelah reload bila memang dirancang persisten — buktikan mana yang terjadi, catat) |
| N-03 | Sidebar ciut tetap bisa dipakai | Setiap ikon punya tooltip/label aksesibel (`aria-label`/title) berisi nama halaman; klik ikon berpindah halaman benar; lencana antrean Sparepart tetap terbaca |
| N-04 | Keyboard desktop | Tab mencapai tombol ciut + semua item nav; Enter/Space mengaktifkan; fokus terlihat (outline) di screenshot keadaan fokus |
| N-05 | Mobile 390px: bottom nav | Bottom nav tampil, sidebar tidak; semua tujuan utama terjangkau; halaman admin + Kalibrasi + Input Barang Masuk terjangkau dari mobile (menu Lainnya/kartu Beranda) maksimal 2 ketukan dari Beranda untuk admin/sparepart — tidak ada halaman yatim |
| N-06 | Mobile tanpa overflow | Di **setiap** halaman 390px: `scrollWidth - clientWidth ≤ 0`; tidak ada scroll horizontal; tabel lebar membungkus/menggeser di dalam wadahnya sendiri, bukan menggeser halaman |
| N-07 | Bottom nav tidak menelan konten | Elemen terakhir tiap halaman (tombol simpan, baris riwayat terakhir) bisa digulir sampai terlihat penuh di atas bottom nav (padding bawah cukup), termasuk safe-area; tombol tengah/aksi utama tidak tertutup |
| N-08 | Target sentuh | Semua tombol nav + aksi utama ≥ 44×44px di 390px (ukur bounding box) |
| N-09 | Pindah halaman bersih | Berpindah antar semua halaman berurutan: tepat satu layar aktif, judul berubah, tidak ada sisa dialog/toast halaman sebelumnya, posisi gulir masuk akal (atas halaman baru) |
| N-10 | Transisi antar-lebar | Resize 1440→390→1440 saat di halaman yang sama: nav berganti bentuk, halaman aktif sama, isian form yang belum disimpan tidak hilang diam-diam (atau ada peringatan) |

### 7.2 Utility terpadu (satu alur simpan: WBP + LWBP + Air + Gas + Solar)

Inti transformasi. Satu tanggal, lima isian, satu kali simpan.

| ID | Kasus | PASS terukur |
|---|---|---|
| U-01 | Satu layar, lima isian | Satu form memuat kelimanya dengan label + satuan benar: Listrik WBP (angka meter kWh), Listrik LWBP (kWh), Air PDAM (angka meter m³), Gas LPG (**pemakaian kg langsung**, label menegaskan bukan angka meter), Solar (**pemakaian Liter langsung**); satu tombol simpan utama |
| U-02 | Simpan kelimanya sekaligus | Isi 5 nilai uji format Indonesia (mis. koma desimal) untuk tanggal uji kosong → satu ketuk simpan → pesan sukses menyebut kelimanya; `GET /api/utility` tanggal itu memuat tepat 5 reading baru, nilai persis seperti diinput |
| U-03 | Hitungan benar per meter | Pratinjau sebelum simpan **dan** hasil simpan sama: WBP/LWBP pemakaian = (nilai − nilai sebelumnya) × 1000 kWh, biaya = pemakaian × tarif masing-masing (1.553,67 / 1.035,78); PDAM pemakaian = selisih m³ × Rp20.000; LPG biaya = kg × 19.279; Solar biaya = Liter × 15.500. Toleransi pembulatan ±Rp1, dihitung ulang harness dari API, bukan percaya teks UI |
| U-04 | Atomik: satu salah, semua batal | Satu nilai tidak valid (mis. WBP lebih kecil dari angka sebelumnya, atau teks) + 4 valid → simpan ditolak, pesan menunjuk field yang salah, dan **nol** reading baru tersimpan (cek API), isian lain tidak hilang dari form |
| U-05 | Isian sebagian | Hanya sebagian meter diisi (mis. Air + Gas): perilaku harus jelas dan konsisten — tersimpan sebagian dengan pesan menyebut yang tersimpan + yang dilewati, **atau** ditolak meminta kelengkapan. Yang FAIL: tersimpan sebagian diam-diam, atau nilai kosong tersimpan sebagai 0 |
| U-06 | Duplikat tanggal | Simpan lagi tanggal yang sudah lengkap → ditolak/di-arahkan ke koreksi dengan pesan jelas; tidak ada reading ganda untuk meter+tanggal yang sama (cek API) |
| U-07 | Parsing angka Indonesia | `20.905,64`, `189,37`, `100676`, `0,45` terparse benar; `20,905.64` (format AS), huruf, negatif, kosong-pada-field-wajib ditolak dengan pesan per field; tidak ada `NaN`/`undefined` tampil |
| U-08 | Angka meter mundur | Nilai flow (WBP/LWBP/PDAM) lebih kecil dari sebelumnya → ditolak atau peringatan keras yang butuh konfirmasi eksplisit; tidak tersimpan sebagai pemakaian negatif |
| U-09 | Lonjakan tidak wajar | Pemakaian jauh di atas batas harian → peringatan batas tampil (alert + warna) tetapi alur simpan tetap jelas; batas Solar yang belum ditetapkan owner tidak mengarang angka batas |
| U-10 | Riwayat & tren | Riwayat memuat 5 reading uji dengan tanggal/nilai/pemakaian/biaya benar; pencarian riwayat menyaring; tren 7 hari meter terpilih berubah sesuai data; "tampilkan lebih banyak" benar-benar menambah baris |
| U-11 | Koreksi | Koreksi satu reading dengan alasan wajib → nilai baru berlaku, rantai pemakaian hari sesudahnya terhitung ulang, audit mencatat nilai lama→baru + alasan + pelaku; koreksi tanpa alasan ditolak |
| U-12 | Role | Sparepart tidak bisa simpan/koreksi (UI tidak menawarkan, API 403 — §6.2); operator + admin bisa |
| U-13 | Beranda ikut berubah | Setelah U-02, 4 kotak Beranda hari itu terisi dari data uji (bila tanggal uji = hari ini) atau status checklist berubah; tidak perlu reload paksa |

### 7.3 POC

| ID | Kasus | PASS terukur |
|---|---|---|
| P-01 | Simpan POC | Tanggal uji kosong + pcs format `100.676`-style + berat per pcs opsional → tersimpan; ton = pcs × berat / 1000 benar bila berat diisi; pesan sukses menyebut pcs (+ ton bila ada) |
| P-02 | Tanpa berat | Tersimpan, ton tampil "—"/belum terhitung jujur, bukan 0 ton |
| P-03 | Duplikat tanggal | Tanggal yang sudah ada (termasuk 9 Des 2026 acuan D-02) → 409/pesan jelas, data lama tidak tertimpa |
| P-04 | Validasi | pcs 0/negatif/teks/sangat besar ditolak per field; tanggal masa depan ditangani jelas (ditolak atau peringatan — buktikan) |
| P-05 | Peringatan tanpa utility | POC tanggal tanpa reading utility → peringatan "POC tanpa angka meter utility" tampil, tetap tersimpan (perilaku saat ini) atau perilaku baru yang terdokumentasi di hasil |
| P-06 | Koreksi + riwayat | Koreksi dengan alasan, audit tercatat; riwayat + ringkasan 7 hari (total pcs, rata-rata) cocok hitungan API |
| P-07 | Role | Sparepart 403 simpan/koreksi; operator/admin bisa |

### 7.4 Sparepart — Good Issue, approve, Input Barang Masuk

Prasyarat: karena stok 1.009 material kosong (D-04), alur stok diuji memakai material uji yang
stoknya diisi lewat Input Barang Masuk QA (S-08) — bukan mengarang stok lewat import menimpa data ORS.

| ID | Kasus | PASS terukur |
|---|---|---|
| S-01 | Buat Good Issue | Operator memilih material, qty, alasan, referensi pekerjaan → permintaan `PENDING`, nilai = qty × harga terakhir, tampil di riwayat + antrean Beranda + lencana nav bertambah 1 |
| S-02 | Validasi Good Issue | Qty 0/negatif/teks, alasan kosong, material belum dipilih → ditolak per field, tidak ada permintaan tercipta |
| S-03 | Qty melebihi stok | Perilaku jelas: ditolak sejak buat, atau boleh pending tetapi approve ditolak saat stok kurang — buktikan salah satu; yang FAIL: stok jadi negatif setelah approve |
| S-04 | Approve oleh sparepart | `qa-sparepart` approve permintaan operator → status disetujui, stok berkurang tepat qty, biaya sparepart Beranda/Laporan bertambah nilai itu, audit mencatat pemroses |
| S-05 | Reject | Reject dengan/tanpa alasan sesuai rancangan → status ditolak, stok **tidak** berubah, peminta melihat statusnya |
| S-06 | Larangan proses sendiri | `qa-sparepart` membuat permintaan sendiri → tombol approve/reject untuknya tidak ada/dinonaktifkan dengan penjelasan, API langsung 403; `qa-sparepart2` bisa memprosesnya |
| S-07 | Operator tidak bisa approve | UI tidak menawarkan tombol; API approve/reject token operator = 403 (§6.2) |
| S-08 | **Input Barang Masuk: sparepart bisa** | `qa-sparepart` membuka Input Barang Masuk, memilih material (pencarian dari 1.009 material bekerja), qty masuk (+ harga/keterangan bila ada) → simpan sukses; stok material bertambah tepat qty (cek UI stok + API); tercatat di riwayat barang masuk + audit (pelaku, material, qty, waktu) |
| S-09 | **Input Barang Masuk: admin ditolak** | `qa-admin`: menu/tombol tidak ditawarkan **dan** halaman tidak bisa dibuka lewat navigasi paksa **dan** POST API langsung = **403**; stok tidak berubah |
| S-10 | **Input Barang Masuk: operator ditolak** | Sama persis S-09 untuk `qa-operator` (UI + API 403) |
| S-11 | Validasi barang masuk | Qty 0/negatif/teks, material kosong → ditolak per field; qty desimal sesuai satuan material ditangani konsisten (diterima untuk satuan yang memang desimal, pesan jelas bila tidak) |
| S-12 | Pencarian & stok | Cari material berdasarkan kode/nama menyaring 1.009 baris dengan benar dan cepat (<1 dtk hasil pertama); daftar stok menampilkan qty + satuan + harga; material stok kosong tampil kosong jujur, bukan disembunyikan |
| S-13 | Rantai penuh | Barang masuk QA (S-08) → Good Issue (S-01) → approve (S-04): stok akhir = stok awal + masuk − keluar, persis; tiga-tiganya ada di audit berurutan |

### 7.5 Laporan & export CSV/XLSX/PDF

| ID | Kasus | PASS terukur |
|---|---|---|
| L-01 | Laporan harian | Pilih 10 Des 2026 → tampil PDAM, LPG 189,37 kg (+Mmbtu), WBP/LWBP, Solar, POC (atau "belum diisi" jujur), Good Issue disetujui, total biaya; tiap angka cocok API/hitungan harness |
| L-02 | Laporan bulanan/7 hari | Ringkasan + tabel per hari cocok penjumlahan API; ganti periode Harian↔Bulanan mengganti isian tanggal/bulan dengan benar |
| L-03 | Export CSV harian + bulanan | Unduhan terjadi; nama berkas `laporan-daily-YYYY-MM-DD.csv` / `laporan-monthly-YYYY-MM.csv`; isi: BOM UTF-8, pemisah `;`, judul + baris memuat angka acuan (LPG 189,37 untuk 10 Des); dibuka tanpa karakter rusak |
| L-04 | Export XLSX | Berkas adalah zip valid (`PK`), `xl/worksheets/sheet1.xml` memuat judul + angka acuan; bisa dibuka parser spreadsheet di harness tanpa error |
| L-05 | Export PDF | Berkas diawali `%PDF`, teks judul + angka acuan terbaca (ekstraksi teks harness), tidak kosong/korup |
| L-06 | Konsistensi tiga format | Angka total yang sama di CSV = XLSX = PDF = UI untuk periode yang sama |
| L-07 | Tanggal tanpa data | Export tanggal kosong → berkas tetap valid berisi status belum-diisi, bukan error 500/bekas kosong |
| L-08 | Cetak | Tombol Cetak membuka pratinjau cetak: nav/tombol hilang, judul + meta cetak tampil (cek CSS print via emulasi media print + screenshot) |
| L-09 | Role | Ketiga role bisa export; tanpa token 401 |

### 7.6 Kalibrasi

| ID | Kasus | PASS terukur |
|---|---|---|
| K-01 | Jadwal + master alat tampil | Daftar jadwal (periode, alat, lokasi, status) dan master alat tampil dari data salinan; jumlah baris cocok API `/api/calibration` |
| K-02 | Status jujur | Alat jatuh tempo/terlambat ditandai jelas; ringkasan Kalibrasi di Beranda cocok halaman Kalibrasi |
| K-03 | Muat ulang | Tombol Muat ulang benar-benar memuat ulang (request baru terlihat), bukan dead button |
| K-04 | Keadaan kosong/error | Bila data kosong: pesan kosong jujur; bila API gagal (simulasi abort request): pesan error Bahasa Indonesia + cara coba lagi, bukan layar putih/JSON mentah |
| K-05 | Role | Ketiga role bisa melihat; tidak ada aksi tulis kalibrasi yang bocor ke non-admin (import tools/calibration admin saja, §6.2) |

### 7.7 Pengguna (admin)

| ID | Kasus | PASS terukur |
|---|---|---|
| G-01 | Buat pengguna 3 role | Akun uji §2.3 dibuat lewat UI ini; username min 3 tanpa spasi, nama + role + kata sandi (konfirmasi cocok) divalidasi; membuat Administrator meminta konfirmasi eksplisit |
| G-02 | Pengguna baru bisa login | Segera setelah dibuat, login dengan kata sandi awal berhasil, peran benar |
| G-03 | Duplikat username | Ditolak jelas, akun lama tidak tertimpa |
| G-04 | Reset kata sandi | Admin reset → kata sandi lama ditolak, baru diterima; audit tercatat |
| G-05 | Nonaktifkan/aktifkan | Nonaktif: login + token lama mati (A-04); aktifkan lagi: bisa login kembali; admin tidak bisa menonaktifkan dirinya sendiri sampai terkunci (atau ada pengaman yang dibuktikan) |
| G-06 | Daftar pengguna | Menampilkan nama, username, peran, status aktif; akun sendiri ditandai |
| G-07 | Role | Operator/sparepart: halaman tidak terjangkau + `/api/users` 403 semua metode |

### 7.8 Import ORS (admin)

Memakai berkas uji kecil buatan harness (bukan berkas ORS asli owner) di staging.

| ID | Kasus | PASS terukur |
|---|---|---|
| I-01 | 7 jenis import tampil | Utility, POC, Material, Utility pemakaian, Good Issue, Alat kalibrasi, Jadwal kalibrasi; format template tiap jenis dijelaskan di halaman |
| I-02 | Import utility + POC uji | Berkas CSV `;` baris uji tanggal kosong → pratinjau jumlah baris sebelum import, konfirmasi, hasil per baris (sukses/dilewati/gagal + alasan), data masuk cocok API |
| I-03 | Idempoten | Import berkas yang sama kedua kali → semua baris dilewati sebagai duplikat, jumlah data tidak bertambah, data lama tidak tertimpa (termasuk mencoba menimpa POC 9 Des 100.676 → dilewati, D-02 utuh) |
| I-04 | Baris rusak | Campuran baris valid + rusak (tanggal salah, angka teks, meter_id tidak dikenal) → valid masuk, rusak dilaporkan per baris, tidak ada kegagalan total diam-diam |
| I-05 | XLSX material | Berkas .xlsx format export ORS (Material No, Description, Unit, Unit Price, Store Location, Active) diterima; stok kosong tetap kosong |
| I-06 | Berkas salah jenis/kosong | Ditolak dengan pesan jelas, tidak ada data berubah |
| I-07 | Role | Non-admin 403 di semua `/api/import/*` (§6.2) |

### 7.9 Pengaturan (admin)

| ID | Kasus | PASS terukur |
|---|---|---|
| T-01 | Baseline meter tampil | Angka awal tiap meter flow tampil; penjelasan Gas LPG (kg langsung, tarif 19.279, Mmbtu × 0,043506105) tampil dan cocok hitungan L-01 |
| T-02 | Ubah baseline | Ubah baseline meter uji → pemakaian hari pertama terhitung ulang benar; audit mencatat; kembalikan ke nilai semula di akhir kasus dan buktikan invariant §4 pulih |
| T-03 | Tarif/batas (bila bisa diubah) | Perubahan tarif/batas harian berlaku pada pratinjau + laporan berikutnya, tercatat audit; nilai tidak valid (negatif/teks) ditolak |
| T-04 | Role | Non-admin: halaman tak terjangkau + `/api/config*` 403 |

### 7.10 Audit log (admin)

| ID | Kasus | PASS terukur |
|---|---|---|
| AU-01 | Semua aksi uji tercatat | Login penting, buat pengguna, simpan utility terpadu, POC, barang masuk, Good Issue buat/approve/reject, koreksi, import, ubah pengaturan: masing-masing ≥1 entri dengan waktu (WITA), pelaku, aksi, entitas |
| AU-02 | Koreksi memuat lama→baru | Entri koreksi U-11/P-06 memuat nilai sebelum, sesudah, alasan |
| AU-03 | Pencarian audit | Kotak cari menyaring berdasarkan pelaku/aksi/entitas; Muat ulang memuat entri terbaru |
| AU-04 | Urutan & batas | Terbaru di atas; batas muat (200) tidak menyembunyikan entri uji terbaru |
| AU-05 | Role | Non-admin 403 `/api/audit`, halaman tak terjangkau |

## 8. Konsol, jaringan, kinerja

| ID | Kasus | PASS terukur |
|---|---|---|
| C-01 | Console error 0 | Di seluruh putaran (semua halaman × 2 viewport × 3 role): **0** `console.error`, **0** `pageerror`. Pengecualian hanya yang terdaftar eksplisit di hasil dengan alasan (mis. log 401 sebelum login) — dan tetap dihitung, bukan dibuang diam-diam |
| C-02 | Request gagal 0 tak terduga | 0 `requestfailed`; respons ≥400 hanya yang memang diuji (401/403/409 kasus negatif) dan tercatat per kasus |
| C-03 | Tanpa JSON mentah di UI | Tidak ada halaman yang menampilkan `{"error":...}`, `undefined`, `NaN`, `[object Object]`, atau label teknis parenthetical |
| C-04 | Kinerja | Login→Beranda interaktif < 3 dtk di staging lokal; pindah halaman < 1 dtk sampai konten tampil; pencarian material 1.009 baris < 1 dtk. >3 dtk = automatic-fail Reality Checker |
| C-05 | Aset termuat | Semua gambar/ikon tampil (`naturalWidth>0`), tidak ada ikon pecah; favicon tidak 404 berulang |

## 9. Dead-button check (semua halaman, 2 viewport, 3 role)

Metode mekanis, bukan klik acak:

1. Di tiap halaman, kumpulkan semua elemen interaktif terlihat: `button, a[href], [data-go], [data-nav], input[type=submit], [role=button], select` beserta label teks/`aria-label` dan bounding box.
2. Untuk tiap elemen: klik/ketuk satu per satu dalam keadaan halaman segar (reload antar elemen yang mengubah keadaan), lalu catat efek teramati minimal satu dari: layar aktif berubah, dialog/modal terbuka, request jaringan terkirim, pesan/toast muncul, unduhan mulai, keadaan elemen berubah (`aria-expanded/pressed`, kelas aktif), fokus berpindah ke field yang dijanjikan labelnya.
3. Elemen nonaktif (`disabled`) harus punya alasan terlihat (teks penjelas di dekatnya) — disabled tanpa penjelasan = temuan.
4. Hasil: tabel inventaris di `test-results.json` — halaman, label, efek, PASS/FAIL.

PASS: **0 dead button**. Satu tombol tanpa efek apa pun (termasuk tombol ciut sidebar, "Lihat semua",
"Lihat", "Proses", "Muat ulang", "Tampilkan lebih banyak", ikon lonceng/pencarian/avatar bila ditampilkan
meniru referensi) = FAIL area itu. Elemen dekoratif tidak boleh berbentuk tombol.

## 10. Screenshot & side-by-side referensi

### 10.1 Matriks screenshot wajib

Setiap halaman × {390px, desktop 1440px}, keadaan terisi data salinan (bukan kosong), setelah
gambar/font/animasi selesai (§3). Nama: `transform-{halaman}-{390|desktop}.png` di `qa/`.

Halaman: login, beranda, utility, poc, sparepart, barang-masuk (sebagai sparepart), laporan,
kalibrasi, pengguna, import, pengaturan, audit. Tambahan keadaan: sidebar ciut desktop, bottom nav
mobile dengan lencana antrean, dialog koreksi, pesan error validasi utility, hasil import per baris,
pratinjau cetak laporan. Total minimum 24 + 6 keadaan = **30 screenshot**.

PASS: semua berkas ada, tidak blank/skeleton, tidak ada overflow/teks terpotong/tombol tertutup
bottom nav pada 390px, dan Luna/Hana **melihat** screenshot 390px-nya (bukan hanya berkas tercipta).

### 10.2 Yang dinilai dari screenshot

Hierarki terbaca dalam 3 detik (angka utama terbesar, label pendukung kecil), kartu clay/lembut
konsisten, palet brand ESS (biru tua Sari Roti + aksen emas; merah hanya panah tren naik/peringatan),
Bahasa Indonesia penuh, angka format id-ID, tidak ada label parenthetical teknis, tidak ada form polos
tanpa hierarki.

### 10.3 Side-by-side vs referensi `209977_0_iyy1.png`

Buat `transform-side-by-side-390.png`: referensi di kiri, Beranda hasil transformasi 390px di kanan,
skala lebar sama. Penilaian pola-per-pola (bukan kemiripan piksel):

| Pola di referensi | Wajib ada padanannya | **Tidak** boleh ditiru |
|---|---|---|
| Header brand + sapaan + tanggal + status operasional | Sapaan Bahasa Indonesia + tanggal + status isian hari ini | "Good morning, Alex", tanggal 2025, foto pabrik stok, lonceng lencana 3 karangan |
| 4 kartu KPI ringkas di atas | 4 kotak Utility rapat LWBP/WBP/Air/Gas dengan tren vs kemarin | Active Maintenance 12, Overdue PM 3, WO Completion 92% (PM/WO tidak ditampilkan, keputusan owner) |
| Kartu biaya besar + cincin persen + sparkline | Cost Sparepart dengan angka nyata dari API | Rp18.500.000/74%/budget Rp25.000.000 karangan; persen hanya bila budget benar ditetapkan owner |
| Utility Consumption 4 ubin + tab Today/Week/Month | Ubin utility + tren 7 hari; tab periode hanya bila benar berfungsi (§9) | Electricity 2.480 kWh, Gas 412 m³ (gas ESS = kg, bukan m³), Solar jadi ubin Beranda |
| Bottom nav 5 dengan tombol tengah menonjol | Bottom nav berfungsi penuh, semua tujuan terjangkau (N-05) | Ikon Alerts/My Tasks menuju halaman yang tidak ada (dead button) |
| Kartu putih lembut, radius besar, bayangan halus, ikon berwarna per modul | Bahasa visual clay konsisten di semua halaman, bukan hanya Beranda | Menyalin persis susunan/angka gambar; halaman lain tertinggal polos |

PASS side-by-side: pola hierarki + kelembutan visual setara referensi, isi 100% data ESS nyata dan
Bahasa Indonesia, nol elemen karangan. FAIL: Beranda mirip gambar tetapi angka palsu, atau Beranda
benar datanya tetapi kembali form polos.

## 11. Bukti & format hasil

Putaran uji menghasilkan, di `qa/`:

- `transform-test.mjs` — harness yang benar-benar dijalankan.
- `transform-test-results.json` — `{ started_at, staging: {base, data_sha256, binary}, invariants_before, invariants_after, cases: [{id, area, viewport, role, ok, detail, screenshot?}], console_errors: [], dead_buttons: [], summary: {pass, fail, blocked} }`.
- 30+ screenshot §10.1 + `transform-side-by-side-390.png`.
- `transform-downloads/` — CSV/XLSX/PDF hasil export yang divalidasi.
- Laporan Hana: tabel per area PASS/FAIL/Blocked dengan ID kasus gagal + screenshot penunjuk, daftar automatic-fail bila ada, dan vonis akhir **NEEDS WORK / READY**. Klaim "zero issues" tanpa berkas di atas = ditolak.

Kasus yang tidak bisa dijalankan (mis. endpoint barang masuk belum ada) dicatat **Blocked/FAIL**
dengan alasannya — tidak dihapus dari daftar, tidak dihitung PASS.

## 12. Kriteria PASS/FAIL per area & gate akhir

| Area | PASS bila | FAIL bila (contoh pemicu) |
|---|---|---|
| Data ORS (§4) | D-01…D-06 utuh sebelum–sesudah | Satu angka acuan berubah/hilang; material ≠1.009 tanpa sebab QA tercatat |
| Login & akses (§6) | A-01…A-06 + matriks 100% dua lapis | Role bocor satu sel; token nonaktif masih hidup |
| Beranda (§5) | B-01…B-09 | Kotak karangan, PM/WO muncul, dead tap kotak |
| Navigasi (§7.1) | N-01…N-10, overflow 0 di semua halaman 390px | Sidebar tak bisa diciutkan/dikembalikan; halaman yatim di mobile; konten tertutup bottom nav |
| Utility terpadu (§7.2) | U-01…U-13, atomik terbukti | Masih simpan per meter; simpan sebagian diam-diam; hitungan multiply/tarif/Mmbtu meleset |
| POC (§7.3) | P-01…P-07 | Duplikat menimpa; ton 0 karangan |
| Sparepart (§7.4) | S-01…S-13 | Stok negatif; approve sendiri bisa; **barang masuk bisa oleh admin/operator di UI atau API** |
| Laporan/export (§7.5) | L-01…L-09, 3 format konsisten | Berkas korup/kosong; angka antar-format beda |
| Kalibrasi/Pengguna/Import/Pengaturan/Audit (§7.6–7.10) | Semua kasus area | Import menimpa duplikat; audit kehilangan aksi; pengguna nonaktif masih bisa masuk |
| Konsol/kinerja (§8) | C-01…C-05, console error 0 | Satu pageerror; load >3 dtk; JSON mentah di UI |
| Dead button (§9) | 0 dari inventaris penuh | ≥1 tombol tanpa efek |
| Visual (§10) | 30 screenshot + side-by-side lolos §10.2–10.3 | Overflow 390px; mirip referensi tapi angka palsu; halaman selain Beranda polos |

**Gate akhir (Reality Checker):**

- **READY** hanya bila: semua area PASS, automatic-fail nol, invariant utuh, bukti §11 lengkap, dan screenshot 390px sudah dilihat penilai.
- **NEEDS WORK** bila: satu saja area FAIL/Blocked, bukti kurang, atau klaim tim tidak cocok dengan screenshot/`test-results.json`. Ini status default; beban pembuktian ada di implementasi, bukan di penilai.
- Automatic-fail (langsung NEEDS WORK walau sisanya hijau): journey utama rusak (login/utility/POC/Good Issue/barang masuk), kebocoran role, data ORS berubah, overflow mobile, dead button di alur utama, console error, load >3 dtk, angka mockup tampil sebagai data nyata.
- Putaran perbaikan diuji ulang **penuh** dari salinan segar (§2.1.3), bukan hanya kasus yang gagal — regresi sering pindah tempat.

## 13. Jebakan regresi yang wajib dicek

1. **Rantai angka meter**: simpan/koreksi/backdate reading flow mengubah pemakaian hari itu **dan** hari sesudahnya; uji sisip tanggal di tengah rantai, pastikan tidak ada pemakaian negatif/berlipat.
2. **Multiply WBP/LWBP ×1000** hilang saat form terpadu ditulis ulang → pemakaian listrik menyusut 1000×; U-03 menghitung ulang dari tarif, bukan dari UI.
3. **Gas LPG kembali jadi angka meter/m³** meniru referensi; label, satuan, tarif kg, dan Mmbtu laporan harus tetap ORS (D-03).
4. **Solar** ikut terpadu di Utility tetapi tidak bocor jadi kotak Beranda/batas karangan; satuan Liter langsung.
5. **Parsing locale**: `20.905,64` terbaca 20.90564 atau 2090564; koma desimal di semua field terpadu, termasuk qty barang masuk.
6. **Atomik semu**: form terpadu yang diam-diam menembak 5 POST berurutan — gagal di meter ke-3 meninggalkan 2 tersimpan. U-04 + matikan jaringan di tengah simpan (abort request) membuktikannya.
7. **Dobel ketuk simpan** (double-tap/klik cepat, jaringan lambat): tombol nonaktif saat proses + server menolak duplikat; tidak ada reading/permintaan/barang masuk ganda.
8. **Approve sendiri lewat API** walau tombol disembunyikan; juga admin meng-approve permintaannya sendiri.
9. **Stok**: approve mengurangi sekali saja (dobel approve tidak mengurangi dua kali), reject tidak mengurangi, barang masuk menambah sekali; stok tidak pernah negatif.
10. **Import menimpa**: duplikat utility/POC/material/import ulang berkas sama; POC 9 Des dan PDAM/LPG 10 Des adalah korban uji yang diawasi (D-01…D-03).
11. **Role basi**: token lama setelah role diubah/dinonaktifkan; halaman admin yang sudah terbuka lalu role diturunkan.
12. **Bottom nav menutup tombol simpan** di halaman form panjang 390px (Utility terpadu 5 field rawan); sidebar ciut menutup konten desktop.
13. **Overflow tabel** laporan/audit/stok 1.009 material di 390px; nama material panjang tanpa spasi.
14. **Zona waktu**: tanggal "hari ini" bergeser karena UTC vs WITA (uji dekat tengah malam secara logika: bandingkan tanggal UI dengan `Asia/Makassar`); audit timestamp WITA.
15. **Export**: CSV kehilangan BOM/pemisah `;` sehingga Excel Indonesia rusak; XLSX/PDF manual korup setelah perubahan laporan; angka format AS di berkas.
16. **Koreksi tanpa audit/alasan**, dan koreksi yang tidak menghitung ulang rantai (butir 1).
17. **Pencarian** riwayat/material/audit yang hanya menyaring halaman pertama data, bukan seluruh data.
18. **Keadaan kosong vs error**: API mati menampilkan pesan jujur + coba lagi di semua halaman, bukan skeleton selamanya/layar putih (simulasi abort per halaman, K-04 pola).
19. **Screenshot basi**: bukti visual dari build lama dipakai untuk build baru — nama berkas + hash biner + waktu di hasil mengikat screenshot ke build yang diuji.
20. **Live tercemar**: sebelum/sesudah putaran, pastikan tidak ada akun `qa-*`/baris QA di live (cek baca health + konfirmasi owner bila perlu); staging yang salah menunjuk data live membatalkan putaran (§2.2).

---

*Disusun Hana (QA Reality Checker, default NEEDS WORK) sebagai rencana uji transformasi ESS.
Belum ada hasil uji di dokumen ini; vonis hanya keluar setelah putaran Playwright §2–§11 dijalankan
dan buktinya diperiksa.*
