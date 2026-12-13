# ESS v1 — Laporan Integrator + QA (Hana/Reality Checker)

12 Des 2026. Vonis: **LOLOS uji lokal + deploy live terverifikasi eksternal.**
Kredensial admin tidak ditampilkan di laporan ini.

## Penyelarasan kontrak FE → BE (di qa/v1-htmlPage.html, lalu dipasang ke const htmlPage main.go)

| Mismatch | Perbaikan |
|---|---|
| `/api/import/ors` multipart + template server | Jenis data Utility/POC/Material → `POST /api/import/utility\|poc\|materials` body mentah CSV/XLSX (maks 10 MB), pratinjau + validasi header per jenis, hasil sukses/dilewati/gagal per baris. Template unduh dari UI, isi sama persis `qa/template-import-*.csv` |
| `/api/report/export` + fallback CSV lokal | `GET /api/export/report?period=daily\|monthly&date\|month&format=csv\|xlsx\|pdf`; fallback lokal dihapus agar kegagalan server tidak tertutup |
| `/api/settings` (gas_factor, solar limit, budget) | `GET /api/config`; simpan faktor `PUT /api/config/gas-factor {factor_kg_per_m3, source}` (sumber selalu wajib); solar-limit/budget dihapus dari UI (backend tidak punya); ditambah form angka awal meter `PUT /api/config/meters/{id}/initial {initial, source}` |
| User pakai `id`, deactivate/activate, password ≥8 | Kunci `username`, `disable`/`enable`/`reset-password`, password ≥10 sesuai backend |
| Audit `created_at/detail` | Field backend `at/actor/action/entity/reason`, `GET /api/audit?limit=200` |
| Gas dihitung ulang dari faktor kini | kg/biaya dari `usage_kg`/`cost` server (faktor saat reading dibuat); `cost:null` = belum terhitung, bukan nol; faktor dibaca `gas_factor_kg_per_m3` |
| Status BASELINE belum dikenal | Pill "Baseline", kartu meter + pratinjau menjelaskan pemakaian 0, batas belum dinilai |
| Material kosong | Pesan jujur + Good Issue ditolak di UI dengan arahan import material |
| Login/role | Username (sudah), role `admin`→Administrator, Operator/Admin Sparepart teruji |

Bug ditemukan saat QA dan diperbaiki: listener tombol export sempat terhapus
saat patch — ketahuan karena unduh timeout, diperbaiki, uji ulang dari nol.

Backup sebelum pasang: `main.go.bak-v1-pre`, `qa/v1-htmlPage.html.bak-pre-integrasi`.
Build: Go 1.27.5 (`~/workspace/tools/go`), `go vet` bersih, binary statis
`ess-go-v1` sha256 `663564b7…d24a6b`. htmlPage tertanam == qa/v1-htmlPage.html.

## Uji lokal terisolasi (qa/v1-final-test.mjs, data segar /tmp, akun administrator nyata)

**61 PASS / 0 FAIL, console+page+HTTP error 0** — `qa/v1-final/test-results.json`,
log `qa/v1-final/test.log`, 21 screenshot `qa/v1-final/01..21-*.png` (390px + desktop).

Alur terbukti: demo ditolak 401; awal kosong jujur (utility/POC/material/issue
`[]`, hanya administrator, faktor belum ditetapkan, LPG M3/billing Kg/initial
null); Beranda kosong; atur faktor gas uji 2 kg/m³ + sumber; baseline gas 1000;
input gas 1005 → 5 m³ → 10 kg → Rp192.790; Air reading pertama BASELINE; POC
100.676 pcs/45,3 ton; sparepart kosong jujur; unduh template; import material
2 sukses, utility 2 sukses, POC 1 sukses, import ulang idempoten dilewati;
buat Operator + Admin Sparepart; Good Issue menunggu + permintaan sendiri tidak
bisa approve; export harian CSV (isi LPG Rp192.790), XLSX (terbuka openpyxl),
PDF (%PDF + judul), CSV bulanan — file di `qa/v1-final/export-*`; koreksi gas
1005→1006 (6 m³=12 kg=Rp231.348) + audit before/after; Admin Sparepart approve
(sisa stok 8); Operator tanpa layar admin + API users/faktor/import 403;
desktop sidenav 9 item; overflow 390/390 dan 1280/1280.

Catatan jujur: faktor 2 kg/m³ dan semua data QA hanya di server lokal uji,
tidak ikut ke live.

## Deploy VPS 1 (217.216.146.40:20251, /root/ess-go, port 3200)

- Backup live: `ess-go.bak-v1-pre` (binary v0e) + `ess-data.json.bak-v1-pre`
  (data lama 11.701 byte, semua demo: 35 reading operator@ess.demo).
- `qa/admin-credential.txt` disalin ke `/root/ess-go/admin-credential.txt`
  (chmod 600) dan `ESS_ADMIN_CREDENTIAL_FILE` diarahkan ke sana sebelum start
  pertama; log server: "akun Administrator dibuat; kredensial awal di
  /root/ess-go/admin-credential.txt (0600)".
- Proses lama dimatikan, binary diganti (sha256 sama dengan lokal), start
  nohup/setsid seperti pola sebelumnya (tidak ada unit systemd untuk ESS).
  Traefik/aplikasi lain tidak diubah.

## Verifikasi eksternal https://ess.alfanza.my.id

- `GET /api/health` → `{"app":"ess-go","status":"ok","version":"v1.0.0"}`
- Homepage 200, berisi ESS v1.0.0 + endpoint export baru, tanpa `ess.demo`.
- Login demo 401. **Login administrator dengan kredensial laporan BERHASIL**
  dari luar (role admin/Administrator) — password tidak ditampilkan.
- Data live sesudah migrasi kosong jujur: utility/POC/material/issue `[]`,
  users hanya `administrator`, faktor gas `null`/belum ditetapkan, baseline
  semua meter `null`, audit berisi migrasi + buat administrator awal.
- Login pertama sempat terputus sekali di tengah verifikasi (koneksi
  ditutup), percobaan berikutnya berhasil ±1,9 detik (PBKDF2 210k di VPS
  bersama). Pantau bila terulang.

## Yang masih wajib dilakukan owner/Administrator

1. Login, ganti kata sandi administrator (reset lewat Pengguna), lalu hapus
   file kredensial di server dan `qa/admin-credential.txt`.
2. Tetapkan faktor gas kg/m³ + sumbernya dan baseline tiap meter (atau import
   ORS dengan kolom `previous`) sebelum biaya gas tampil.
3. Buat akun per orang (Operator/Admin Sparepart) lewat Pengguna.
4. Import data ORS asli (utility/POC/material) — belum ada data nyata di live.
