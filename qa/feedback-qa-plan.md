# Rencana QA Feedback Owner ESS — Reality Checker (Hana)

Tanggal: 12 Des 2026. Live: https://ess.alfanza.my.id. Kode: `ess-go/main.go`
(QA tidak mengedit `main.go`). Skrip: `qa/feedback-test.mjs`.
**Verdict awal: NEEDS WORK** — sampai seluruh cek FB di bawah PASS dengan bukti
screenshot + `qa/feedback/test-results.json` yang dilihat Luna sendiri.

## 0. Pemetaan role/skill → aturan → keputusan QA → bukti

| Role/skill | Aturan spesifik | Keputusan dalam rencana ini | Bukti |
|---|---|---|---|
| agency-agents Reality Checker (`~/workspace/custom-skills/agency-agents/testing/testing-reality-checker.md`) | Default "NEEDS WORK"; tidak ada sertifikasi tanpa bukti screenshot + hasil uji; klaim tanpa bukti = red flag | Verdict NEEDS WORK; setiap syarat owner jadi cek otomatis FB-xx + screenshot; FAIL satu saja = belum lolos | Baseline smoke-run §7: 39/66 PASS di binary pra-feedback, `qa/feedback/test-results.json` |
| AGENTS.md gerbang mutu UI | UI tidak diserahkan tanpa screenshot 390px yang dilihat + uji fungsi nyata (login + alur utama); form polos/JSON mentah = ditolak | Login 6 role di 390px+desktop, alur quick action→form→simpan diverifikasi ke API, side-by-side referensi | `qa/feedback/*.png` (§6) |
| Pola QA ESS yang ada (`qa/transform-test.mjs`) | playwright-core lokal, `check()`→JSON, staging lokal port 3325, akun uji, screenshot `qa/<nama>/` | Skrip feedback mengikuti pola yang sama persis, bukan framework baru | `qa/feedback-test.mjs` header + struktur |

## 1. Lingkup syarat owner yang diuji

1. Login tiap role: **Operator, SPV, Shift Leader, Admin Sparepart, Management,
   Administrator** — di staging lokal dengan akun uji, login memakai **NIK**,
   **nama tampil** setelah login.
2. Nav bar **tengah = quick action**: membuka pilihan **Input Utility** +
   **Input Penggunaan Sparepart**, masing-masing membuka formnya.
3. **More** membuka sheet **All modules**; menu yang belum ada
   **diburamkan/digembok** dan **tidak bisa dibuka** (ketuk tidak berpindah layar).
4. Form utility pola **gambar 3**: seksi **bernomor**, **badge lengkap**
   (kelengkapan isian), **panel konsumsi**, **simpan semua** (satu tombol,
   tersimpan terbukti di API).
5. Form pemakaian sparepart: material **searchable** (ketik kode terfilter,
   ketik nama terfilter), **satuan terkunci** mengikuti material, **total
   otomatis** (qty × harga tampil sebelum kirim, amount API sama).
6. **Input Barang Masuk tidak ada** di menu operator (dan Administrator);
   API menolak operator + Administrator **403**, hanya Admin Sparepart bisa (201).
7. **Buat akun dari Administrator mudah ditemukan** (≤3 ketuk dari Beranda
   mobile), field berlabel NIK, pilihan role lengkap 6, akun baru bisa login
   NIK + nama tampil, NIK duplikat ditolak 409.
8. **Chart tampil dengan label/tooltip**: label nilai terlihat (bukan hanya
   hari ini), tooltip muncul saat hover **dan tap** berisi tanggal + nilai.
9. Screenshot **390px + desktop tiap role** dan **berdampingan referensi**
   (beranda vs referensi owner; form utility vs gambar 3).

Di luar lingkup: deploy/live (uji tulis dilarang di live — skrip menolak host
`ess.alfanza.my.id`), perubahan kode, keputusan hak akses SPV/Shift
Leader/Management (lihat pertanyaan terbuka §8).

## 2. Temuan awal dari kode saat audit (bertentangan dengan feedback)

Audit baseline `main.go` 4.794 baris (sebelum perbaikan feedback masuk).
Catatan kejujuran: saat rencana ini ditulis integrator sudah mulai mengubah
`main.go` secara paralel (role `spv/shiftleader/management`, sheet quick/More,
`.usec` mulai muncul ±21:58 WITA) — nomor baris di bawah adalah baseline,
**wajib diverifikasi ulang** terhadap kode final; yang menentukan lolos/tidak
adalah hasil skrip, bukan tabel ini.

| # | Temuan baseline | Bukti kode | Severity |
|---|---|---|---|
| F1 | Hanya 3 role: Operator, Admin Sparepart, Administrator. SPV/Shift Leader/Management tidak ada; API buat akun menolak role lain 400 | `normalizeRole` main.go:2472-2482, `roleLabel` :2461-2470, opsi `#nuRole` :1247-1250 | Kritis |
| F2 | Tombol tengah bottom nav = **POC**, bukan quick action. Tidak ada More, tidak ada sheet All modules, tidak ada menu diburamkan/digembok di mana pun. Kalibrasi + layar Administrator tidak ada di nav mobile (hanya sidebar desktop / kartu Beranda) | `NAV`+`buildNav` :1416-1431 (tengah `i===2` = poc), `SIDE_EXTRA`/`ADMIN_NAV` :1417-1418 | Kritis |
| F3 | Form utility satu kartu datar: field meter tanpa seksi bernomor, tanpa badge kelengkapan (pill yang ada = tarif). Panel hitung per field + Pratinjau + "Simpan semua" **sudah ada**, tapi simpan = loop POST per meter berurutan (gagal di tengah = tersimpan sebagian, tidak atomik) | form :1098-1112, `renderUFields` :1900-1919, submit loop :1965 | Tinggi |
| F4 | Material pemakaian = `<select>` polos berisi nama saja, **tidak searchable**; kode hanya muncul di chip info setelah memilih. **Tidak ada field satuan** (satuan hanya teks di chip). **Tidak ada total otomatis** — nilai baru muncul di pesan setelah kirim | `#mat` :1149-1150, opsi :1470, `matInfo` :1472-1475, submit :1985-1999 | Kritis |
| F5 | Input Barang Masuk **sudah benar**: kartu tersembunyi kecuali Admin Sparepart, API `requireRole("sparepart")` menolak Administrator+Operator 403 sebelum decode. Jangan regresi. Tapi: POST Good Issue **tanpa batasan role** (semua role login bisa), POST utility/POC hanya admin+operator (role baru akan tertolak bila tidak ditambah), approve Good Issue boleh Administrator | UI :1167,1459; API :4563-4573; issue :4496-4505; utility :4387-4393; `canApprove` :1553 | Sedang (regresi/keputusan hak) |
| F6 | Buat akun: label **"Username"** placeholder "budi", hint huruf kecil — bukan NIK (NIK angka sebenarnya lolos validasi backend, tapi tidak dilabeli/divalidasi sebagai NIK). Nama pengguna **tidak tampil di mobile** (hanya inisial avatar; nama di sidebar desktop + pop profil). Jalur mobile hanya kartu Pengelolaan di Beranda (scroll), tidak ada di nav | login :1010-1014, form :1237-1255, `setLoggedIn` :1450-1460, validasi :3736-3737 | Tinggi |
| F7 | Chart: tooltip hanya `<title>` SVG native (hover desktop; **tidak muncul saat tap mobile**), label nilai hanya batang hari ini, tanpa label sumbu; sparkline biaya sparepart tanpa label/tooltip sama sekali | `barChart` :1506-1518, `trendChart` :1531-1540, sparkline :1650 | Tinggi |
| F8 | Saat audit ulang ±21:59 WITA kode baru mulai masuk, tapi masih terlihat: label login/form tetap "Username" (belum NIK), material masih `<select id="mat">`, belum ada tooltip chart eksplisit | grep `main.go` 21:59 WITA | Pantau |

Yang sudah sesuai dan tidak boleh regresi: stock-in 403/201 (F5), simpan
semua utility tersimpan (FB-07f PASS baseline), nama tampil di desktop,
console error 0, tanpa overflow 390px.

## 3. Lingkungan staging lokal (wajib, bukan live)

```bash
# 1. Build kode final integrator ke staging terpisah (contoh pola transform)
mkdir -p /tmp/ess-staging
#    (go build -o /tmp/ess-staging/ess-go .  — atau binary hasil integrator)
PORT=3325 ESS_DATA=/tmp/ess-staging/data.json \
  ESS_ADMIN_CREDENTIAL_FILE=/tmp/ess-staging/cred.txt \
  /tmp/ess-staging/ess-go &

# 2. Jalankan uji (akun uji dibuat/direset otomatis, data uji ditulis)
cd ~/workspace/goals/engineering-smart-system-build/ess-go
ESS_BASE=http://127.0.0.1:3325 \
ESS_ADMIN_CRED_FILE=/tmp/ess-staging/cred.txt \
ESS_REF_UTILITY=/path/gambar-3-owner.png \
node qa/feedback-test.mjs
echo "exit=$?"   # 0 = semua PASS, 1 = NEEDS WORK
```

Aturan staging:

- Data staging = salinan/disposable. Skrip menulis: 6 akun uji NIK
  `900001`–`900006` (+1 akun baru), seed 3 material `QA-BRG-*` hanya bila
  material <3, seed gas 3 hari hanya bila data chart <2 hari, 1 stock-in
  Admin Sparepart, 1 Good Issue operator, isian utility 1 tanggal kosong
  terdekat (≤14 hari ke belakang, dicatat di `evidence.utilityTestDate`).
- Kata sandi akun uji dari `ESS_TEST_PASS` (default `UjiFeedback123!`, khusus
  staging). Administrator staging dari `ESS_ADMIN_PASS` atau file kredensial.
- Skrip **menolak** host live dan base non-localhost tanpa `ESS_ALLOW_REMOTE=1`.
- Referensi: `ESS_REF` default `~/workspace/user/files/209977_0_iyy1.png`;
  `ESS_REF_UTILITY` (gambar 3) **wajib disediakan integrator** — tanpa itu
  FB-13b FAIL (bukti hilang), bukan dilewati diam-diam.

## 4. Matriks role × hak yang diuji

Ekspektasi tegas hanya yang disebut owner; sisanya dicatat skrip di
`evidence.apiMatrix` untuk diputuskan owner/integrator (QA tidak mengarang hak).

| Aksi | Operator | SPV | Shift Leader | Admin Sparepart | Management | Administrator |
|---|---|---|---|---|---|---|
| Login NIK + nama/role tampil | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Quick action + More sheet | ✓ | ✓* | ✓* | ✓* | ✓* | ✓* |
| Input Barang Masuk UI | ✗ tidak tampil | ✗ | ✗ | ✓ tampil | ✗ | ✗ tidak tampil |
| `POST /api/sparepart/stock-in` | 403 | 403 | 403 | 201 | 403 | 403 |
| `GET /api/users` | 403 | 403 | 403 | 403 | 403 | 200 |
| Buat akun | ✗ | ✗ | ✗ | ✗ | ✗ | ✓ mudah ditemukan |
| Input utility / pemakaian | dicatat | dicatat | dicatat | dicatat | dicatat | dicatat |

\* diuji penuh di operator; role lain screenshot Beranda 390+desktop dan
dilarang error — bila nav berbeda per role, integrator wajib beri tahu QA
agar cek diperluas per role.

## 5. Kasus uji (semua terotomasi di `qa/feedback-test.mjs`)

| ID | Kasus | Cara uji | Kriteria PASS |
|---|---|---|---|
| FB-00 | Login API Administrator staging | `POST /api/login` | 200 + token |
| FB-01/01b | Buat akun 6 role (NIK 900001–900006) + login NIK | `POST /api/users` kandidat role dicoba berurutan, yang diterima dicatat; login ulang | Akun tercipta, login NIK 200, `role_label` sesuai role |
| FB-02/03 | Seed material + data chart bila staging kosong | Import material / POST utility gas | Data uji cukup, tidak menimpa data ada |
| FB-04 | API stock-in per role | POST tiap token role | Admin Sparepart 201, lima role lain **403** |
| FB-04b | API daftar pengguna per role | `GET /api/users` | Administrator 200, lain 403; matriks utility-preview dicatat |
| FB-05..05e | Login UI tiap role 390px + desktop | Playwright isi NIK+sandi, screenshot Beranda | Masuk, **nama tampil tanpa buka profil** (390+desktop), label role tampil, tanpa overflow horizontal |
| FB-06..06c | Nav tengah quick action | Ketuk tombol tengah bottom nav operator | Sheet berisi **Input Utility** + **Input Penggunaan Sparepart**; ketuk Input Utility membuka form utility |
| FB-07..07f | Form utility gambar 3 | Periksa seksi/badge, isi semua field tanggal kosong, simpan | Seksi bernomor ≥3, badge kelengkapan tampil+berubah, panel konsumsi/biaya tampil, tombol **Simpan semua**, jumlah tersimpan di API = terisi |
| FB-08..08d | More → All modules terkunci | Ketuk More, periksa item terkunci (blur/redup/`aria-disabled`/gembok/"Segera"), ketuk item terkunci | Sheet **All modules** tampil, item belum ada diburamkan/digembok, ketuk **tidak berpindah layar** |
| FB-09..09h | Form pemakaian sparepart | Cek barang masuk tak tampil; ketik fragmen kode lalu nama; pilih; qty=2; kirim | Terfilter kode & nama, satuan tampil+terkunci = satuan material, total `2 × harga` tampil sebelum kirim, API amount sama |
| FB-10..10c | Chart label + tooltip | Beranda operator, hover+tap batang/titik | Chart tampil, ≥2 label nilai terlihat, tooltip eksplisit tampil berisi tanggal+nilai ( `<title>` native saja = FAIL) |
| FB-11 | Menu barang masuk per role kunci | Layar Sparepart Admin Sparepart vs Administrator (+operator FB-09) | Tampil hanya Admin Sparepart |
| FB-12..12f | Buat akun dari Administrator | Jalur ketuk nyata dari Beranda mobile → form → buat akun UI → login NIK baru → duplikat API | ≤3 ketuk, label **NIK**, opsi role 6 lengkap, login NIK bisa, nama tampil, duplikat 409 |
| FB-13/13b | Berdampingan referensi | HTML dua gambar → screenshot | Beranda vs `ESS_REF`, form utility terisi vs gambar 3 `ESS_REF_UTILITY` |
| FB-14 | Kebersihan runtime | Listener pageerror/console | 0 error di semua sesi |

Uji manual pendamping (Luna/integrator, tidak digantikan skrip): lihat
sendiri screenshot 390px tiap role + side-by-side (hierarki, densitas,
keterbacaan label chart, blur menu terkunci tidak menutupi teks penting),
ketuk fisik quick action/More di HP bila tersedia, dan pastikan copy Bahasa
Indonesia (label Inggris sheet seperti "All modules/Users" hanya bila memang
pola gambar referensi owner).

## 6. Bukti screenshot wajib (`qa/feedback/`)

- `beranda-<role>-390.png` + `beranda-<role>-desktop.png` × 6 role
- `quick-action-operator-390.png`, `more-all-modules-operator-390.png`
- `utility-operator-390.png`, `utility-terisi-operator-390.png`,
  `utility-tersimpan-operator-390.png`
- `sparepart-operator-390.png`, `sparepart-terisi-operator-390.png`,
  `sparepart-admin-sparepart-390.png`, `sparepart-administrator-390.png`
- `chart-operator-390.png`, `pengguna-administrator-390.png`,
  `akun-baru-390.png`
- `side-by-side-beranda-390.png`, `side-by-side-utility-390.png`
- `test-results.json` (results + errors + evidence: role diterima API,
  matriks API, label bottom nav, tanggal utility uji, daftar screenshot)

## 7. Baseline smoke-run skrip (bukti siap jalan, bukan bukti lolos)

Skrip dijalankan 12 Des 2026 melawan binary pra-feedback `ess-go-transform`
di staging lokal segar `127.0.0.1:3325` (data `/tmp`, sudah dimatikan):
**39/66 PASS, exit 1, verdict NEEDS WORK** — persis temuan F1–F7:
role SPV/Shift Leader/Management ditolak API, tengah nav "POC", tidak ada
More, utility tanpa seksi bernomor/badge, material tidak searchable, satuan
tidak terkunci, total tidak tampil, chart tanpa label/tooltip tap, nama tidak
tampil di mobile, label akun "Username", opsi role hanya 3. Yang PASS antara
lain stock-in 403 operator+Administrator / 201 Admin Sparepart dan simpan
semua utility. Screenshot + JSON baseline ada di `qa/feedback/` dan akan
**tertulis ulang** pada run kode final — simpan salinan bila perlu perbandingan.

## 8. Pertanyaan terbuka untuk owner/integrator (blokir keputusan, bukan blokir uji)

1. Hak SPV, Shift Leader, Management: siapa boleh input utility/pemakaian,
   siapa approve Good Issue, Management read-only atau tidak? Skrip mencatat
   matriks aktual; ekspektasi tegas menunggu keputusan ini.
2. Path file **gambar 3** (form utility) dan gambar sheet All modules untuk
   `ESS_REF_UTILITY` + side-by-side — belum diberikan ke QA.
3. NIK: format/panjang resmi dan apakah username lama tetap boleh login
   berdampingan dengan NIK?
4. Label sheet mengikuti gambar ("All modules", "Users", "Close") atau
   Bahasa Indonesia ("Semua modul", "Pengguna", "Tutup")?
5. Menu terkunci apa saja yang wajib tampil di All modules (daftar modul
   belum ada), dan apakah Administrator melihat menu terkunci yang sama?

## 9. Kriteria masuk / keluar

- **Masuk uji final**: integrator menyatakan kode feedback selesai + binary
  staging bisa dibangun dari `main.go` final + path gambar 3 tersedia.
- **Keluar (LOLOS)**: `node qa/feedback-test.mjs` exit 0 di staging lokal,
  seluruh screenshot §6 ada dan **dilihat Luna**, side-by-side dinilai setara
  pola referensi, matriks API sesuai keputusan §8.1. Satu FAIL = NEEDS WORK,
  perbaiki lalu run ulang penuh (bukan hanya cek yang gagal).
- **Regresi wajib tetap PASS**: FB-04 stock-in 403/201, FB-07f simpan semua,
  FB-14 console error 0, login role lama (operator/sparepart/administrator).
