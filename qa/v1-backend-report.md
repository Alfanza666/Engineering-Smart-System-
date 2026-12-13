# ESS Go v1 — Laporan Backend (pematangan)

Tanggal uji: 12 Des 2026. Pemilik: Backend. `const htmlPage` TIDAK diubah
(sha256 segmen htmlPage sebelum = sesudah:
`24ef4a37a40883f658f3272999555dd91a26ab223003fc321bc7a3a55f50e6a1`).
Tidak deploy ke VPS — integrator yang deploy.

## 1. Gas LPG — faktor TIDAK bisa diturunkan, jadi konfigurasi

Bukti pencarian data nyata:

- `qa/staging-data.json` + `qa/seed-v4.py`: LPG hanya pemakaian **kg mock**
  (82–90 kg/hari, initial 1000 kg) hasil rancangan seed, bukan pasangan
  reading m3 vs usage kg. Tidak ada kolom m3 sama sekali.
- `../GOAL.md` (eksplorasi ORS 9 Des 2026): hanya tarif LPG Rp19.279/kg.
- Grep `konversi|faktor|m3.*kg` di ess-go/qa + references: tidak ada faktor.
- ORS tidak bisa diakses cloud (hanya HP owner).

Kesimpulan jujur: faktor tidak ditebak. Implementasi:

- Meter 2 sekarang dibaca **M3**, tarif tetap Rp19.279/**Kg**
  (`billing_unit:"Kg"` di `/api/meters` + `/api/config`).
- Faktor = konfigurasi Administrator: `PUT /api/config/gas-factor`
  `{factor_kg_per_m3, source}` — `source` **wajib** (dokumen ORS/vendor,
  tanggal, penanggung jawab), default `null`/belum ditetapkan.
  `GET /api/config` menampilkan status + catatan jujur untuk UI.
- Reading menyimpan: `value` (m3), `usage`/`usage_m3`, `usage_kg`,
  `gas_factor_kg_per_m3` (faktor **saat itu**), `cost`.
  Faktor belum ditetapkan saat entry → `usage_kg:null, cost:null,
  cost_status:"faktor_belum_ditetapkan"`. Faktor baru tidak mengubah
  reading lama (recalc mempertahankan faktor per-reading).
- Reading LPG lama non-demo (satuan Kg) ditandai `legacy_kg`, kg/biaya lama
  dipertahankan.
- Baseline meter (`initial`) tidak lagi dari mock: `null` = belum
  ditetapkan; reading pertama jadi `BASELINE` (pemakaian 0), atau
  Administrator menetapkan via `PUT /api/config/meters/{id}/initial`
  `{initial, source}` (sumber wajib), atau kolom `previous` saat import.

**Yang wajib diisi owner/Administrator sebelum biaya gas tampil:** faktor
kg/m3 + sumbernya, dan baseline awal tiap meter (atau reading pertama
sebagai baseline).

## 2. Akun real

- Akun demo dihapus dari kode; migrasi `migrateV1` (main.go:1561) menghapus
  data buatan akun demo + material seed BRG-001/BLT-001/FLT-001 dari data
  live/staging. Keadaan awal kosong jujur kecuali master meter + admin
  (terbukti: server dari salinan `qa/staging-data.json` → utility `[]`,
  materials `[]`).
- Administrator nyata: username `administrator`, kata sandi awal acak kuat
  20 karakter, hash **PBKDF2-HMAC-SHA256** stdlib 210.000 iterasi + salt
  16 byte (main.go:1493). Kredensial awal HANYA di
  `qa/admin-credential.txt` (chmod 600) untuk koordinator.
- Deploy integrator: salin file kredensial itu ke server dan set
  `ESS_ADMIN_CREDENTIAL_FILE` ke path-nya **sebelum start pertama dengan DB
  tanpa user** — server memakai kata sandi di file itu. Tanpa itu server
  membuat kata sandi acak baru dan menulisnya ke
  `admin-credential.txt` di samping file data (0600); ambil dari sana.
  Setelah login pertama: reset kata sandi + hapus file kredensial.
- Manajemen user (Administrator): `GET/POST /api/users`,
  `POST /api/users/{username}/disable|enable|reset-password`.
  Role diterima sebagai label `Administrator/Operator/Admin Sparepart`
  (kode internal admin/operator/sparepart). Disable/reset mencabut sesi.
- Permission nyata: utility/POC tulis+koreksi = Administrator+Operator;
  approve/reject Good Issue = Admin Sparepart+Administrator (bukan punya
  sendiri); users/config/import/audit/backup/restore = Administrator;
  laporan/export = semua login. Auth membaca role+aktif segar dari store.
- Login menerima `{username,password}` (field `email` lama tetap diterima
  sebagai username). Respons: token, username, name, role, role_label.

## 3. Import ORS (CSV + XLSX stdlib)

`POST /api/import/utility|poc|materials` (Administrator, body mentah
CSV/XLSX, maks 10 MB; delimiter `;`/`,` terdeteksi, angka Indonesia
`20.985,33` diterima). Validasi per baris, laporan
`{sukses,dilewati,gagal,results:[{row,status,detail}]}`, idempoten
(duplikat meter+tanggal / tanggal POC / kode material dilewati).
Template: `qa/template-import-utility.csv`, `qa/template-import-poc.csv`,
`qa/template-import-materials.csv` (nilai contoh format saja, bukan data
ORS). Data ORS asli belum masuk — menunggu ekspor dari HP owner.

## 4. Export & laporan

- `GET /api/report/monthly?month=YYYY-MM` JSON: per meter pemakaian, kg,
  biaya, hari tercatat, biaya bulan lalu, delta %, tren harian, POC total,
  Good Issue disetujui, `gas_cost_unknown`.
- `GET /api/export/report?period=daily&date=YYYY-MM-DD|period=monthly&month=YYYY-MM&format=csv|xlsx|pdf`
  — CSV `;` ber-BOM (Excel Indonesia), XLSX asli (zip+xml stdlib,
  terverifikasi dibuka openpyxl), PDF stdlib multi-halaman siap cetak.
  Isi: ringkasan biaya per meter, total, tren harian (bulanan),
  perbandingan bulan lalu, POC, sparepart. Biaya gas belum diketahui
  ditulis eksplisit, tidak di-nol-kan diam-diam.

## 5. Koreksi + audit + backup/restore

- `POST /api/utility/{id}/correct {value,reason}`,
  `POST /api/poc/{id}/correct {pcs,weight?,reason}` — alasan wajib,
  validasi rantai tetangga, recalc rantai, data lama tersimpan di audit.
- Audit log: siapa, kapan (WITA), aksi, entitas, alasan, before/after JSON.
  `GET /api/audit?limit=` (Administrator). Tercatat: migrasi, buat user,
  disable/reset, set faktor/baseline, import, koreksi, buat reading/POC,
  approve/reject Good Issue, restore.
- `GET /api/backup` unduh JSON; `POST /api/restore` (Administrator,
  wajib ada Administrator aktif di backup, data lama disimpan
  `.pre-restore-<ts>` 0600, rollback bila simpan gagal). Teruji end-to-end.

## Endpoint baru

`GET /api/me` · `GET /api/config` · `PUT /api/config/gas-factor` ·
`PUT /api/config/meters/{id}/initial` · `GET/POST /api/users` ·
`POST /api/users/{username}/disable|enable|reset-password` ·
`POST /api/import/utility|poc|materials` ·
`POST /api/utility/{id}/correct` · `POST /api/poc/{id}/correct` ·
`GET /api/report/monthly` · `GET /api/export/report` ·
`GET /api/audit` · `GET /api/backup` · `POST /api/restore`

Kontrak berubah untuk Frontend: login username (bukan email demo);
meter LPG `unit:"M3", billing_unit:"Kg", initial:null,
gas_factor_set:false`; reading `cost` bisa `null` (+`usage_m3/usage_kg/
gas_factor_kg_per_m3/cost_status`), status baru `BASELINE`;
materials/readings awal kosong.

## Uji lokal

Toolchain Go 1.23.4 diunduh ke /tmp (VM tidak punya Go); `go.mod`
diturunkan 1.27→1.23 agar bisa dibangun (kompatibel ke depan).
`gofmt` + `go vet` bersih, build OK. Server uji port 13299, data segar
/tmp, 45 cek curl/urllib **45 PASS 0 FAIL**, termasuk: demo ditolak,
admin login, kosong jujur, gas cost null sebelum faktor, konversi uji
5 m3 × faktor-uji 2,0 = 10 kg = Rp192.790 (faktor uji lokal saja, bukan
faktor nyata), 403 role, import CSV+XLSX+idempoten+per-baris gagal,
koreksi+audit before/after, export CSV/XLSX/PDF harian+bulanan,
Good Issue approve, reset/disable cabut sesi, backup→ubah→restore
terbukti kembali, logout revoke. Migrasi dari staging-data teruji terpisah.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| agency-agents Backend Architect (`engineering/engineering-backend-architect.md`) | "idempotency requirements", "backup and disaster recovery", "audit logs", "least privilege" | import idempoten duplikat dilewati; backup/restore + pra-restore; audit before/after; permission per endpoint | main.go:1852 importHandler, 2359 registerBackend; uji import ulang 0 sukses, restore terbukti, 403 role PASS |
| security-and-hardening | "Hash passwords with bcrypt/scrypt/argon2 (never plaintext)", "Validate all external input", "generic errors" | PBKDF2-HMAC-SHA256 210k+salt stdlib; validasi import per baris + batas ukuran file; login gagal generik + lockout lama dipertahankan | main.go:1493 hashPassword; uji demo 401, faktor tanpa sumber 400 |
| api-and-interface-design | "Contract First", "Be intentional about what you expose", jangan bocorkan internal | kontrak endpoint + field jujur (`cost:null`, `gas_factor_set`) didokumentasikan di laporan ini; pass_hash tidak pernah keluar API | publicUser main.go:~1540; respons users tanpa hash pada uji |
| bahasa-indonesia (copy) | register lugas, sebab + tindakan | pesan error Indonesia sebab+tindakan, mis. sumber faktor wajib diisi | string error di registerBackend; uji 400 terbaca |

## File berubah

- `main.go` 1702 → 3373 baris, semua di luar `htmlPage`
  (types/config main.go:25-140, applyCost:391, calc:416, backend
  1450-2905, handler lama: login/permission/audit).
- `go.mod` go 1.27 → 1.23.
- Baru: `qa/admin-credential.txt` (600), `qa/template-import-*.csv`,
  `qa/v1-backend-report.md` (file ini).
