# Review Frontend ESS v1.0.0 — pematangan htmlPage

- Hasil: `qa/v1-htmlPage.html` (1.442 baris), dibangun dari htmlPage live v0e di `main.go`
  (claymorphism, biru `#0A2A8F`/emas `#E9B44C`, merah hanya panah tren + sinyal lewat batas).
  `main.go` TIDAK diubah; integrator yang memasang. Tidak deploy.
- Layar: Login (username), Beranda, Utility, POC, Sparepart, Laporan, plus khusus
  Administrator: Pengguna, Import ORS, Pengaturan, Audit log. PM/CM/WO tidak ditampilkan.
- Role yang dibaca: agency-agents `design/design-ui-designer.md`,
  `design/design-ux-architect.md`, `engineering/engineering-frontend-developer.md`.
  Skill yang dibaca: `hallmark`, `no-slop-ui`, `impeccable`, `bahasa-indonesia`
  (+ `references/core.md`) di `~/workspace/custom-skills/`.

## Pemetaan skill → aturan → keputusan → bukti

| Sumber | Aturan spesifik | Keputusan di v1 | Bukti |
|---|---|---|---|
| UI Designer (agency-agents) | Design system first; token, hierarki, aksesibilitas WCAG AA | Token v0e diteruskan utuh; komponen baru (dialog, segmen periode, kartu admin, baris pengguna) memakai token/radius/shadow yang sama, target sentuh ≥44px, label + `aria-pressed`/`role=status` | `v1-htmlPage.html:269` (print), CSS tambahan sebelum `</style>`; screenshot `qa/v1-shots/beranda-390.png`, `pengguna-390.png` |
| UX Architect (agency-agents) | Fondasi dulu; arsitektur informasi dan pola interaksi yang jelas untuk developer | Bottom nav mobile tetap 5 modul harian; 4 layar admin masuk sidebar desktop + kartu "Pengelolaan" di Beranda (mobile), dijaga `go()` untuk non-admin; kontrak endpoint ditulis eksplisit di bawah | `v1-htmlPage.html:343` (adminCard), `:642`; log uji desktop sidenav 9 item |
| Frontend Developer (agency-agents) | Mobile-first, aksesibel, error handling dan umpan balik jelas, graceful degradation | Semua endpoint baru defensif: 404/405 → pesan jujur "belum tersedia di server", fitur inti tetap jalan; tidak ada data mockup; validasi JS diekstrak dan dicek | `featureMissing` `v1-htmlPage.html:1104`; `node --check` OK; uji stub API 0 pageerror |
| hallmark Floor #1/#2/#4/#6/#7/#8 | Warna/font lewat token `:root`; tidak ada `transition: all`; `overflow-x: clip`; `:focus-visible`; `prefers-reduced-motion`; tidak ada metrik karangan | Dipertahankan dari v0e; count-up baru menghormati reduced-motion dan mengembalikan teks akhir persis; keadaan kosong jujur, budget/faktor hanya tampil bila server memberi nilai | grep `transition:all` = 0; `countUpUboxes` `v1-htmlPage.html:1108`; log uji "gas box tanpa faktor" |
| hallmark Floor #9/#11 + no-slop-ui (radius/pill/shadow) | Larangan eyebrow tracked-capitals, radius besar, pill, shadow dramatis | **Waiver owner tercatat** (sudah ada sejak audit v0e): claymorphism v0 + radius besar + pill adalah bahasa desain yang dikunci owner, jadi tidak dihapus. Yang dipakai: konsistensi token, satu radius per tingkat nesting, copy fungsional, tanpa literal warna baru di luar token | Komentar waiver di kepala `<style>`; audit `qa/v0e-slop-audit.md` |
| no-slop-ui | Fungsional, jujur, bersih; pakai warna proyek yang ada; label di atas field; transisi 100–200ms | Palet Sari Roti dipertahankan; semua form baru label-di-atas + hint + validasi + konfirmasi; transisi hanya transform/warna 120–150ms | Form Pengguna/Import/Pengaturan `v1-htmlPage.html:473,495,516`; screenshot 390px |
| impeccable (mode Operate) | "The brief wins. Honor pinned aesthetics"; di permukaan Operate, ketepatan + konsistensi di atas ekspresi; selesaikan pekerjaan, verifikasi dengan melihat hasil render | Hierarki Beranda v0e tidak dirombak; verifikasi visual 390px + desktop dengan stub API sebelum lapor; temuan baris Pengguna sempit diperbaiki lalu di-screenshot ulang | `qa/v1-shots/*.png` (9 berkas); perbaikan `.row.userrow` |
| bahasa-indonesia (core.md) | Bahasa Indonesia baik dan benar, lugas, istilah teknis seperlunya, kalimat literal pada error/konfirmasi | Semua copy baru Bahasa Indonesia; error menyebut sebab + tindakan berikutnya; konfirmasi menyebut akibat ("Pengguna tidak bisa masuk sampai diaktifkan lagi") | Copy login `v1-htmlPage.html:296`; pesan export/import/koreksi di modul v1 (`:1104` ke bawah) |

## Yang berubah per layar

- **Login**: username + kata sandi (bukan email demo), peran Administrator/Operator/
  Admin Sparepart ditampilkan dari respons server; nama pengguna tampil di sidebar.
- **Beranda**: 4 kotak Utility sejajar rapat (LWBP/WBP/Air PDAM/Gas LPG) dipertahankan;
  kotak Gas menampilkan kg besar + m³ kecil, atau m³ + "kg belum terhitung" bila faktor
  belum ditetapkan. Cost Sparepart menampilkan budget + bar kemajuan bila server memberi
  budget. Kartu Pengelolaan khusus Administrator. Count-up angka kotak sekali saat muat.
- **Utility**: meter Gas berlabel m³, hint konversi (faktor + harga Rp19.279/kg atau
  peringatan jujur), pratinjau memuat pemakaian m³ → kg → biaya; batas kg tidak diklaim
  "dalam batas" bila kg belum terhitung. Riwayat punya tombol Koreksi (alasan wajib).
- **POC**: riwayat punya tombol Koreksi (pcs/berat + alasan wajib).
- **Sparepart**: tidak berubah perilakunya; kepemilikan permintaan memakai username.
- **Laporan**: unduh harian/bulanan CSV/Excel/PDF + Cetak (print CSS: tanpa nav/tombol,
  kepala laporan, tabel bergaris). CSV dibuat lokal dari data tampil bila endpoint export
  belum ada (diberi tahu jujur); Excel/PDF tanpa endpoint → pesan jujur + arahan Cetak→PDF.
  Total harian menandai "(tanpa biaya gas)" bila biaya gas belum terhitung.
- **Pengguna** (Administrator): daftar + status aktif/nonaktif, buat user (validasi
  username, kata sandi ≥8 + ulangi, konfirmasi ekstra untuk Administrator), nonaktifkan/
  aktifkan dengan konfirmasi (akun sendiri tidak bisa dinonaktifkan), reset kata sandi dialog.
- **Import ORS** (Administrator): tabel format template, unduh template (server, fallback
  contoh lokal diberi tahu), pratinjau berkas (jumlah baris + 5 baris pertama, validasi
  judul kolom/ukuran 2 MB), konfirmasi, hasil per baris berhasil/gagal.
- **Pengaturan** (Administrator): faktor konversi m³→kg + sumber wajib bila faktor diisi,
  batas harian Solar (langsung memengaruhi kartu Solar), budget sparepart; ringkasan
  konfirmasi sebelum simpan; keadaan "belum ditetapkan" ditampilkan jujur.
- **Audit log** (Administrator): daftar waktu (WITA)/aktor/tindakan/keterangan + pencarian;
  kosong/gagal dimuat ditampilkan jujur.

## Kontrak endpoint yang diasumsikan (untuk integrator/backend)

Semua dengan header `Authorization: Bearer <token>` kecuali login. UI toleran terhadap
alias field yang disebut; di luar itu pesan jujur, bukan tebakan.

- `POST /api/login` `{username,password}` → `{token,username,name,role}`
  dengan role `administrator|operator|sparepart` (`admin` juga diterima UI).
- `GET /api/settings` → `{gas_factor (kg/m³, null bila belum), gas_factor_source,
  gas_price_per_kg (19279), solar_daily_limit, sparepart_budget}`.
  Simpan: `PUT /api/settings` (fallback `POST` bila 405) dengan field yang sama;
  nilai `null` = belum ditetapkan.
- Gas: reading meter 2 dalam m³ (`usage` = m³). Bila server mengirim `usage_kg`,
  UI memakainya; bila tidak, UI menghitung `usage × gas_factor`. Biaya =
  kg × Rp19.279. Tanpa faktor dan tanpa `usage_kg`: kg/biaya tidak ditampilkan
  sebagai angka, total utility mengecualikan biaya gas dan menandainya.
- `GET /api/users` → array/`{users}` berisi `{id,username,name,role,active}`;
  `POST /api/users` `{username,name,role,password}`;
  `POST /api/users/{id}/deactivate|activate|reset-password` (`{password}` untuk reset).
- `POST /api/import/ors` multipart field `file` → `{results:[{row,status,message}]}`;
  `GET /api/import/ors/template` → berkas CSV. Kolom template UI:
  `tanggal;meter;angka_meter;poc_pcs;berat_per_pcs` (meter: LWBP/WBP/Air PDAM/Gas LPG/Solar).
- `GET /api/report/export?period=daily|monthly&date=YYYY-MM-DD|month=YYYY-MM&format=csv|xlsx|pdf`
  → berkas unduhan (nama dari `Content-Disposition` bila ada).
- `POST /api/utility/{id}/correct` `{value,reason}`;
  `POST /api/poc/{id}/correct` `{pcs,weight,reason}`. Alasan wajib (UI ≥5 karakter).
- `GET /api/audit` → array/`{items}` berisi `{created_at,actor,action,detail}`.

## Bukti uji (stub API lokal, bukan server live)

- Ekstrak `<script>` → `node --check` lolos.
- Playwright (chromium headless) 390px + desktop 1280px, API di-stub sesuai kontrak di atas:
  login username → Beranda; kotak Gas "64,8 kg / 120 m³" (120×0,54); tanpa faktor →
  "120 m³, kg belum terhitung"; pratinjau gas 120 m³ → 64,8 kg → Rp1.249.279;
  dialog koreksi tersimpan; export CSV fallback terunduh + pesan jujur, PDF tanpa
  endpoint → pesan jujur; daftar pengguna + status; import pratinjau 2 baris dan hasil
  per baris 1 berhasil/1 gagal; pengaturan terisi dari server; audit tampil;
  sidebar desktop 9 item untuk Administrator; overflow 390/390; 0 pageerror
  (2 console error = 404 export yang memang diuji jalurnya).
- Screenshot: `qa/v1-shots/` (login, beranda, beranda tanpa faktor, utility gas,
  laporan, pengguna, import, pengaturan — 390px; beranda desktop).
- Belum teruji: backend v1 asli (sedang dibangun paralel), cetak fisik/PDF dari dialog
  cetak, dan perilaku non-Administrator di server asli (penjagaan UI ada, otorisasi
  tetap wajib di backend).
