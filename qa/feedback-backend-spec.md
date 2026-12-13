# ESS Backend/RBAC — Spec Implementasi: Role SPV/Shift Leader/Management, Login NIK, Import Akun, Overview

Tanggal: 12 Des 2026. Worker: Backend/RBAC. File target integrator: `main.go` (4794 baris, backend mulai ~2456). Dokumen ini spec saja — `main.go` tidak diubah worker ini.
Semua nomor baris mengacu `main.go` saat spec ditulis. Kode di bawah siap tempel; sesuaikan hanya bila baris bergeser karena edit worker lain (cari anchor fungsi/endpoint-nya).

## 0. Pemetaan role/skill → aturan → keputusan

| Sumber | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| agency-agents `engineering/engineering-backend-architect.md` (Backend Architect) | Least privilege; idempotency untuk operasi eksternal/berulang; backward compatibility & migrasi expand-contract; kontrak API eksplisit | Grup role terpusat satu sumber kebenaran (§2); import akun idempoten (§5); field baru `omitempty` aditif, akun/data lama tetap jalan (§7); kontrak endpoint baru ditulis eksplisit (§5, §6) |
| agency-agents `security/security-architect.md` (Security Architect) | Default deny, whitelist akses; broken function-level authorization (BFLA) adalah kelas serangan API; secrets tidak boleh masuk log; fail securely | Setiap endpoint mutasi/baca-sensitif wajib `requireRole` whitelist di backend (§3) — termasuk yang sekarang hanya `auth` (laporan, export, buat Good Issue); password hasil generate tidak masuk audit log (§5); import ulang tidak menimpa akun (§5) |
| agency-agents `engineering/engineering-identity-access-engineer.md` (Identity & Access) | "The client is never the authority — every permission check runs server-side"; recovery/reset didesain seaman login; audit setiap event auth, alasan tidak diekspos ke user | UI menyembunyikan menu hanya UX, backend yang menegakkan (§3, §8); password awal hasil import wajib ganti lewat endpoint ganti password sendiri (§5.4); audit import hanya hitungan+username, tanpa password (§5) |
| Aturan owner yang sudah berlaku di kode | Stock-in HANYA Admin Sparepart, admin+operator 403 backend (`main.go:4570-4575`); antrean ORS backend saja, admin (`4290`, `4309`) | Tidak dilonggarkan untuk role baru mana pun: SPV/Shift Leader/Management juga 403 stock-in (GET+POST) dan ors-queue (§3) |

## 1. Keadaan saat ini (terverifikasi dari kode)

- Role internal: `admin`, `operator`, `sparepart`. `roleLabel` 2461-2471, `normalizeRole` 2472-2482, `requireRole` 2483-2491 (403 generik).
- Akun: `Account{Username,Name,Role,PassHash,Active,CreatedAt,CreatedBy}` 36-44. Login username+password PBKDF2, rate-limit 5 gagal/15 menit, sesi 12 jam (`4193-4254`). Respons login sudah membawa `name` + `role_label` (4246); `/api/me` juga (3632). Nama tampil saat login **sudah ada**, tidak perlu endpoint baru.
- `auth()` 373-405 membaca role segar dari store tiap request dan menolak akun nonaktif — perubahan role/disable langsung berlaku tanpa menunggu sesi kedaluwarsa. Pertahankan.
- Celah yang harus ditutup saat role baru masuk (sekarang hanya `auth`, semua role login bisa):
  - `GET /api/report/monthly` 3989, `GET /api/export/report` 4005, `GET /api/report/daily` 4745 — laporan/export terbuka untuk operator & sparepart.
  - `POST /api/sparepart/issue` 4496 — buat Good Issue tanpa cek role sama sekali (management read-only akan bisa membuat permintaan bila tidak ditambah).
- Approve/reject Good Issue 4658: `sparepart`+`admin`, pembuat tidak bisa memproses permintaannya sendiri kecuali membatalkan (reject milik sendiri) — pola SoD ini dipertahankan dan diperluas ke SPV.
- Import yang ada: `importHandler(kind)` 2916, admin saja, body mentah CSV/XLSX via `readImportRows` 2763 (delimiter `;`/`,` otomatis, BOM, XLSX), hasil per baris `importResult{row,status,detail}` 2895-2899, idempoten per kind, audit hitungan, satu `snapshot`+`persistOrRollback`. Import akun memakai pola yang sama (§5).
- Laporan: `buildReport(period,key)` 3357 mengembalikan summary JSON berisi total biaya utility, per-meter (usage/cost/prev/delta), `trend_daily`, POC total, `sparepart_approved_cost`. Overview management dibangun di atas ini (§6), bukan agregasi ulang.

## 2. Role baru + grup permission terpusat

Kode internal baru: `spv`, `shiftleader`, `management`. Label: `SPV`, `Shift Leader`, `Management`.

### 2.1 Titik ubah: komentar 2457-2459, `roleLabel` 2461, `normalizeRole` 2472

Ganti tiga fungsi/komentar itu dengan:

```go
// ===== Backend v1: akun nyata, konfigurasi, import/export, koreksi+audit =====
// Role kode internal: admin=Administrator, operator=Operator,
// sparepart=Admin Sparepart, spv=SPV, shiftleader=Shift Leader,
// management=Management/Dept Head (overview read-only eksekutif).
// API menerima label maupun kode. Backend menegakkan permission per
// endpoint (requireRole); menyembunyikan menu di UI bukan keamanan.

func roleLabel(r string) string {
	switch r {
	case "admin":
		return "Administrator"
	case "operator":
		return "Operator"
	case "sparepart":
		return "Admin Sparepart"
	case "spv":
		return "SPV"
	case "shiftleader":
		return "Shift Leader"
	case "management":
		return "Management"
	}
	return r
}
func normalizeRole(s string) string {
	// Samakan pemisah: "Shift-Leader", "shift_leader", "Shift  Leader" setara.
	s = strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToLower(strings.TrimSpace(s)))
	s = strings.Join(strings.Fields(s), " ")
	switch s {
	case "admin", "administrator":
		return "admin"
	case "operator":
		return "operator"
	case "sparepart", "admin sparepart":
		return "sparepart"
	case "spv", "supervisor":
		return "spv"
	case "shiftleader", "shift leader":
		return "shiftleader"
	case "management", "manajemen", "dept head", "department head", "kepala departemen":
		return "management"
	}
	return ""
}

// Grup permission: satu sumber kebenaran agar daftar role per endpoint
// tidak tersebar dan berbeda-beda. Jangan diubah saat runtime.
var (
	// Input data harian baru: pencatat lapangan. SPV/Management tidak
	// menginput (pengawas/pembaca, bukan pencatat — SoD).
	rolesInputHarian = []string{"admin", "operator", "shiftleader"}
	// Koreksi data (alasan wajib + audit + antrean ORS): pencatat +
	// atasan penanggung jawab data (Shift Leader, SPV).
	rolesKoreksi = []string{"admin", "operator", "shiftleader", "spv"}
	// Laporan & export (biaya utility/POC/sparepart): pengawas ke atas.
	// Operator & Admin Sparepart tidak (fokus input/gudang).
	rolesLaporan = []string{"admin", "shiftleader", "spv", "management"}
	// Overview eksekutif.
	rolesOverview = []string{"admin", "spv", "management"}
	// Buat Good Issue: semua kecuali Management (read-only).
	rolesBuatIssue = []string{"admin", "operator", "shiftleader", "spv", "sparepart"}
	// Approve/tolak Good Issue: kustodian gudang + pengawas.
	// Pembuat tetap tidak bisa memproses permintaannya sendiri.
	rolesApproveIssue = []string{"admin", "spv", "sparepart"}
)
```

Juga perbarui komentar `User` 29-31: `Role memakai kode admin/operator/sparepart/spv/shiftleader/management`.

### 2.2 Keputusan & justifikasi (yang diminta ditentukan)

- **Shift Leader = Operator + laporan, TANPA approve Good Issue.** Shift Leader adalah sisi peminta/pencatat shift (input utility/POC, buat Good Issue, koreksi data shift-nya). Memberinya approve berarti shift menyetujui permintaannya sendiri — konflik kepentingan, dan SoD yang sudah ada (pembuat ≠ penyetuju) jadi semu karena satu shift bisa bergantian membuat/menyetujui. Approve tetap di kustodian gudang (Admin Sparepart) + SPV.
- **SPV = lihat semua data operasional + laporan/export + overview + approve/tolak Good Issue + koreksi, TANPA input harian baru.** SPV pengawas: menyetujui pengeluaran sparepart dan mengoreksi data (alasan+audit) adalah fungsi pengawasan; menginput angka meter harian adalah fungsi pencatat. Memisahkan pencatat vs pemeriksa menjaga akuntabilitas angka. SPV boleh *membuat* Good Issue (kebutuhan pekerjaan bisa berasal dari SPV) tetapi tidak bisa menyetujui permintaannya sendiri (aturan existing).
- **Management = read-only murni.** Hanya GET: overview, laporan, export, data operasional, kalibrasi, config. Semua POST mutasi 403, termasuk buat Good Issue. Tidak ada akses pengguna/import/pengaturan/audit/backup/ors-queue/stock-in.
- **Admin Sparepart** tetap satu-satunya stock-in (GET+POST) dan approve; tidak input utility/POC; tidak laporan/export (keputusan least-privilege, lihat catatan regresi §7).
- **Administrator** tetap bisa semua kecuali stock-in (aturan owner existing, tidak diubah) — termasuk approve Good Issue seperti sekarang, agar alur existing tidak putus.

## 3. Permission matrix per endpoint + titik ubah persis

Legenda: ✅ boleh, ❌ 403, 👁 GET saja. "Semua login" = `auth` saja seperti sekarang.

| Endpoint (baris) | admin | operator | shiftleader | spv | sparepart | management | Perubahan |
|---|---|---|---|---|---|---|---|
| `POST /api/login` 4193, `POST /api/logout` 4255, `GET /api/me` 3624 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | tidak berubah (§4) |
| `GET /api/config` 3635, `GET /api/meters` 4268, `GET /api/materials` 4278 | 👁 | 👁 | 👁 | 👁 | 👁 | 👁 | tidak berubah |
| `GET /api/utility` 4379, `GET /api/poc` 4427, `GET /api/sparepart/issue` 4496, `GET /api/calibration` 3837 | 👁 | 👁 | 👁 | 👁 | 👁 | 👁 | tidak berubah (beranda semua role butuh; kalibrasi jadwal alat sensitivitas rendah) |
| `GET /api/utility/preview` 4356 | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | `requireRole(w,u,rolesKoreksi...)` (preview = hitung saja, dipakai sebelum koreksi SPV) |
| `POST /api/utility` 4393, `POST /api/poc` 4441 | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | `requireRole(w,u,rolesInputHarian...)` |
| `POST /api/utility/{id}/correct` 3863, `POST /api/poc/{id}/correct` 3932 | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | `requireRole(w,u,rolesKoreksi...)` |
| `POST /api/sparepart/issue` 4496 (buat) | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | **tambah** cek role (sekarang tidak ada) |
| `POST /api/sparepart/issue/{id}/approve\|reject` 4658 | ✅ | ❌* | ❌* | ✅ | ✅ | ❌ | tambah `spv`; *pembuat boleh reject/membatalkan miliknya sendiri (existing) |
| `GET+POST /api/sparepart/stock-in` 4563 | ❌ | ❌ | ❌ | ❌ | ✅ | ❌ | **tidak berubah** — aturan owner |
| `GET /api/report/daily` 4745, `GET /api/report/monthly` 3989, `GET /api/export/report` 4005 | 👁 | ❌ | 👁 | 👁 | ❌ | 👁 | **tambah** `requireRole(w,u,rolesLaporan...)` |
| `GET /api/overview` **baru** §6 | 👁 | ❌ | ❌ | 👁 | ❌ | 👁 | endpoint baru |
| `GET/POST /api/users` 3712, `POST /api/users/{u}/...` 3763 | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | tidak berubah + validasi NIK §4 |
| `POST /api/import/*` 3830-3836, `POST /api/import/users` **baru** §5 | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | tambah route users |
| `PUT /api/config/meters/{id}/initial` 3649 | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | tidak berubah |
| `GET /api/audit` 4058, `GET /api/backup` 4078, `POST /api/restore` 4097 | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | tidak berubah |
| `GET /api/ors-queue` 4290, `POST /api/ors-queue/{id}` 4309 | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | tidak berubah — SPV/Management **tidak** diberi (antrean backend saja, koreksi owner) |

Catatan urutan cek: di handler yang sekarang `auth` lalu `mu.Lock()` lalu cek GET/POST (utility 4384-4395, poc 4432-4443, issue 4501-4506), `requireRole` harus dipanggil **sebelum** mutasi dan idealnya sebelum `mu.Lock()` untuk POST agar 403 tidak menahan lock; pola existing di utility/poc memanggilnya di dalam lock — boleh dipertahankan demi diff minimal, kecuali buat-issue baru di bawah. `auth()` sendiri mengunci `mu` internal (386) dan melepasnya sebelum handler mengunci lagi — jangan memanggil `auth` saat `mu` sudah dipegang (deadlock, `sync.Mutex` tidak reentrant).

### 3.1 Diff persis per handler

1. **Preview 4361**: `requireRole(w, u, "admin", "operator")` → `requireRole(w, u, rolesKoreksi...)`.
2. **Utility correct 3863 & POC correct 3932**: sama → `rolesKoreksi...`.
3. **Utility POST 4393 & POC POST 4441**: → `rolesInputHarian...`.
4. **Buat Good Issue 4496**: setelah blok `if r.Method == "GET" {...}` (4503-4506) dan sebelum `decode`, sisipkan:
   ```go
   if !requireRole(w, u, rolesBuatIssue...) {
       return
   }
   ```
   (Di dalam `mu.Lock()` existing — konsisten dengan utility/poc; `requireRole` hanya menulis respons, aman.)
5. **Approve/reject 4692-4695** (kondisi di dalam `else`): ganti
   ```go
   if u.Role != "sparepart" && u.Role != "admin" {
   ```
   menjadi
   ```go
   if u.Role != "sparepart" && u.Role != "admin" && u.Role != "spv" {
   ```
   dan pesan 403-nya: `"hanya Admin Sparepart atau SPV yang bisa memproses permintaan ini"`. Aturan `own` (pembuat tidak bisa approve, boleh batalkan) tidak diubah. Alternatif memakai `rolesApproveIssue` butuh helper `hasRole(u, roles...) bool` tanpa menulis respons — bila integrator menambahkannya, pakai itu agar satu sumber; jangan dua daftar.
6. **Laporan/export**: tiga handler sekarang `if _, ok := auth(w, r); !ok`. Ganti menjadi pola:
   ```go
   u, ok := auth(w, r)
   if !ok || !requireRole(w, u, rolesLaporan...) {
       return
   }
   ```
   di `report/monthly` 3993-3995, `export/report` 4009-4011, `report/daily` 4749-4751.
7. Stock-in 4573, users, import, config-initial, audit, backup/restore, ors-queue: **tidak disentuh**.

## 4. Login NIK

Keputusan: `username` akun baru = NIK, string digit saja. **Jangan karang format NIK plant** (panjang persis tidak diketahui): terima 4–20 digit angka, nol di depan dipertahankan karena disimpan/dibandingkan sebagai string, bukan angka.

- Akun `administrator` existing (dibuat `migrateV1` 2697-2698) dan akun non-NIK lain yang sudah ada **tetap bisa login** — validasi NIK hanya saat *membuat* akun, tidak pernah saat login. Ini syarat anti-regresi mutlak.
- Login 4201-4205 tidak diubah selain (opsional) label UI "NIK". Pencocokan tetap exact string setelah `TrimSpace`+`ToLower` (digit tidak terpengaruh). Jangan strip nol di depan, jangan parse ke integer — `00123` dan `123` adalah akun berbeda.
- Nama tampil: sudah dari `Account.Name` di respons login/`/api/me`. Tambahan aditif opsional agar UI bisa melabeli NIK tanpa menebak: tambahkan `"nik": u.Email` di map login 4246 dan `/api/me` 3632, serta `"nik": a.Username` di `publicUser` 2615-2618. Field lama tidak dihapus (backward compatible).

Helper baru (taruh dekat `normalizeRole`, setelah grup role §2.1):

```go
// validNIK: username akun baru = NIK numerik. Panjang persis NIK plant
// tidak diasumsikan; 4-20 digit, nol di depan dipertahankan (string).
// Akun lama non-NIK (mis. administrator) tidak divalidasi ulang.
func validNIK(s string) bool {
	if len(s) < 4 || len(s) > 20 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
```

Titik ubah `POST /api/users` 3734-3741: ganti validasi username menjadi:

```go
username := strings.TrimSpace(in.Username)
role := normalizeRole(in.Role)
if !validNIK(username) || strings.TrimSpace(in.Name) == "" || role == "" {
	errJSON(w, 400, "NIK (4-20 digit angka), nama, dan role Administrator/Operator/Admin Sparepart/SPV/Shift Leader/Management wajib valid")
	return
}
```

(`ToLower` tidak perlu lagi untuk digit; pertahankan tidak masalah.) Konsekuensi yang harus disadari owner/integrator: admin kedua pun dibuat dengan NIK-nya; satu-satunya akun non-NIK adalah `administrator` existing sebagai break-glass. Bila owner ingin username bebas khusus admin, longgarkan hanya `role == "admin"` — keputusan owner, bukan diam-diam di kode.

## 5. Import akun massal `POST /api/import/users` (admin saja)

### 5.1 Kontrak

- Route baru di `registerBackend`, sejajar import lain (setelah 3836): `mux.HandleFunc("/api/import/users", importUsersHandler)`.
- Body mentah CSV/XLSX seperti import lain (`readImportRows` 2763; delimiter `;` atau `,`; bukan multipart). Header wajib baris pertama (dicari di 3 baris pertama): `nik;nama;role;password_awal` — alias diterima: `username` untuk nik, `name` untuk nama, `password` untuk password_awal. Kolom password boleh kosong/tidak ada.
- `role` menerima kode/label §2.1 (`SPV`, `Shift Leader`, `Management`, `Dept Head`, dst).
- `password_awal` terisi: minimal 10 karakter (sama dengan buat user 3742), dipakai apa adanya. Kosong: digenerate `genPassword()` existing 2548 (20 karakter acak kripto) dan **dikembalikan sekali** di respons per baris agar admin bisa membagikan. Respons `no-store` (sudah dari `writeJSON` 347). Password tidak pernah masuk audit log, tidak pernah disimpan plaintext (hanya `PassHash` PBKDF2).
- Idempoten: NIK yang sudah ada → `dilewati`, **tidak** menimpa nama/role/password/status aktif (re-import tidak boleh jadi jalan reset password atau eskalasi role). Duplikat di dalam file yang sama → baris kedua `dilewati`. Baris tidak valid → `gagal` dengan alasan, baris valid lain tetap tersimpan (semantik sama dengan import existing).
- Batas 200 baris data per import (hash PBKDF2 210 ribu iterasi per akun mahal; hashing dilakukan **di luar** `mu.Lock()` agar endpoint lain tidak terblokir selama import).
- Respons: `{kind:"users", sukses, dilewati, gagal, results:[{row, nik, status, detail, password_awal?}]}` — `password_awal` hanya pada baris `sukses` yang password-nya digenerate. Bila simpan gagal (`persistOrRollback`), respons 500 dan tidak ada password yang bocor; import ulang aman (idempoten) dan akan generate password baru.
- Audit: satu entri `import_users` berisi hitungan saja, pola sama dengan 3286-3287.
- Peringatan format: NIK di Excel harus diformat **Text**; sel numerik kehilangan nol di depan dan bisa berubah jadi notasi ilmiah — itu data sumber yang salah, backend tidak menebak/memperbaiki. CSV `;` adalah jalur yang disarankan.

### 5.2 Kode siap tempel (taruh setelah `importHandler`, sebelum `monthRange` 3300)

```go
// importUsersHandler: POST /api/import/users (Administrator saja).
// Header: nik;nama;role;password_awal (password boleh kosong -> generate,
// dikembalikan sekali di respons, tidak pernah masuk audit log).
// Idempoten: NIK yang sudah ada dilewati tanpa menimpa apa pun.
func importUsersHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "admin") {
		return
	}
	rows, err := readImportRows(r)
	if err != nil {
		errJSON(w, 400, err.Error())
		return
	}
	if len(rows) < 2 {
		errJSON(w, 400, "file kosong: perlu baris header dan minimal satu baris data")
		return
	}
	headRow := -1
	for i := 0; i < len(rows) && i < 3; i++ {
		hm := headerMap(rows[i])
		if _, ada := hm["nik"]; ada {
			headRow = i
			break
		}
		if _, ada := hm["username"]; ada {
			headRow = i
			break
		}
	}
	if headRow < 0 {
		errJSON(w, 400, "header wajib memuat kolom nik (format: nik;nama;role;password_awal)")
		return
	}
	h := headerMap(rows[headRow])
	dataRows := rows[headRow+1:]
	if len(dataRows) > 200 {
		errJSON(w, 400, "maksimal 200 baris akun per import, bagi file menjadi beberapa bagian")
		return
	}
	type hasil struct {
		Row          int    `json:"row"`
		NIK          string `json:"nik,omitempty"`
		Status       string `json:"status"` // sukses | dilewati | gagal
		Detail       string `json:"detail"`
		PasswordAwal string `json:"password_awal,omitempty"` // hanya baris sukses hasil generate
	}
	type calon struct {
		row      int
		nik      string
		nama     string
		role     string
		hash     string
		generate string // plaintext hanya bila digenerate; untuk respons sekali
	}
	results := []hasil{}
	var calons []calon
	seen := map[string]bool{}
	// Validasi + hash di luar mu.Lock(): PBKDF2 mahal, jangan blokir endpoint lain.
	for i, row := range dataRows {
		rn := headRow + 2 + i
		if strings.Join(row, "") == "" {
			continue
		}
		nik := cell(row, h, "nik", "username")
		nama := cell(row, h, "nama", "name")
		role := normalizeRole(cell(row, h, "role"))
		pw := cell(row, h, "password_awal", "password")
		switch {
		case !validNIK(nik):
			results = append(results, hasil{rn, nik, "gagal", "NIK harus 4-20 digit angka (format sel Excel harus Text agar nol di depan tidak hilang)", ""})
			continue
		case nama == "":
			results = append(results, hasil{rn, nik, "gagal", "nama wajib diisi", ""})
			continue
		case role == "":
			results = append(results, hasil{rn, nik, "gagal", "role tidak dikenal (Administrator/Operator/Admin Sparepart/SPV/Shift Leader/Management)", ""})
			continue
		case pw != "" && len(pw) < 10:
			results = append(results, hasil{rn, nik, "gagal", "password_awal minimal 10 karakter, atau kosongkan agar digenerate", ""})
			continue
		case seen[nik]:
			results = append(results, hasil{rn, nik, "dilewati", "NIK duplikat di file yang sama", ""})
			continue
		}
		seen[nik] = true
		generate := ""
		if pw == "" {
			pw, err = genPassword()
			if err != nil {
				errJSON(w, 500, "gagal membuat kata sandi awal")
				return
			}
			generate = pw
		}
		hash, herr := hashPassword(pw)
		if herr != nil {
			errJSON(w, 500, "gagal membuat akun")
			return
		}
		calons = append(calons, calon{rn, nik, nama, role, hash, generate})
	}
	mu.Lock()
	defer mu.Unlock()
	snap := snapshot()
	for _, c := range calons {
		if findAccount(c.nik) != nil {
			results = append(results, hasil{c.row, c.nik, "dilewati", "NIK sudah terdaftar, akun lama tidak diubah", ""})
			continue
		}
		a := Account{Username: c.nik, Name: c.nama, Role: c.role, PassHash: c.hash,
			Active: true, CreatedAt: nowWITA(), CreatedBy: u.Email, MustChangePassword: true}
		store.Users = append(store.Users, a)
		results = append(results, hasil{c.row, c.nik, "sukses", c.nama + " (" + roleLabel(c.role) + ")", c.generate})
	}
	sort.Slice(results, func(a, b int) bool { return results[a].Row < results[b].Row })
	sukses, dilewati, gagal := 0, 0, 0
	for _, x := range results {
		switch x.Status {
		case "sukses":
			sukses++
		case "dilewati":
			dilewati++
		default:
			gagal++
		}
	}
	// Audit hanya hitungan: password awal tidak pernah masuk log.
	audit(u.Email, "import_users", "import:users", "",
		nil, map[string]int{"sukses": sukses, "dilewati": dilewati, "gagal": gagal})
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"kind": "users", "sukses": sukses,
		"dilewati": dilewati, "gagal": gagal, "results": results})
}
```

Catatan: `cell()` 2908 mem-`TrimSpace` nilai — password awal dengan spasi di tepi akan terpotong; itu perilaku import existing dan dapat diterima karena password generate tidak mengandung spasi tepi. Nama/role dari file adalah data owner; worker tidak mengarang NIK/nama apa pun.

### 5.3 Field `MustChangePassword` (aditif, tanpa migrasi)

Tambah ke `Account` 36-44:

```go
MustChangePassword bool `json:"must_change_password,omitempty"`
```

Data lama tanpa field ini terbaca `false` — tidak ada migrasi, backup lama tetap bisa di-restore. Set `true` pada akun hasil import (§5.2) dan, disarankan, akun dari `POST /api/users` 3750-3751. Sertakan di `publicUser` dan respons login/`/api/me` sebagai `must_change_password` agar UI bisa memaksa ganti password setelah login pertama.

### 5.4 Endpoint ganti password sendiri `POST /api/me/password` (semua role login)

Tanpa endpoint ini flag §5.3 tidak ada gunanya dan password awal hasil generate beredar selamanya. Register di `registerBackend` setelah `/api/me` (3634):

```go
mux.HandleFunc("/api/me/password", func(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	var in struct {
		PasswordLama string `json:"password_lama"`
		PasswordBaru string `json:"password_baru"`
	}
	if !decode(w, r, &in) {
		return
	}
	if len(in.PasswordBaru) < 10 {
		errJSON(w, 400, "kata sandi baru minimal 10 karakter")
		return
	}
	// Verifikasi + hash di luar lock (PBKDF2 mahal).
	mu.Lock()
	a := findAccount(u.Email)
	var hashLama string
	if a != nil {
		hashLama = a.PassHash
	}
	mu.Unlock()
	if a == nil || !verifyPassword(in.PasswordLama, hashLama) {
		errJSON(w, 401, "kata sandi lama tidak cocok")
		return
	}
	h, err := hashPassword(in.PasswordBaru)
	if err != nil {
		errJSON(w, 500, "gagal mengganti kata sandi")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	snap := snapshot()
	a = findAccount(u.Email)
	if a == nil {
		errJSON(w, 404, "user tidak ditemukan")
		return
	}
	a.PassHash = h
	a.MustChangePassword = false
	audit(u.Email, "ganti_password_sendiri", "user:"+u.Email, "", nil, nil)
	if !persistOrRollback(w, snap) {
		return
	}
	// Cabut sesi lain milik user ini; sesi saat ini tetap hidup.
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	sessMu.Lock()
	for t, s := range sessions {
		if s.user.Email == u.Email && t != tok {
			delete(sessions, t)
		}
	}
	sessMu.Unlock()
	writeJSON(w, 200, map[string]string{"status": "ok"})
})
```

Reset oleh admin (`/api/users/{u}/reset-password` 3789-3801) sebaiknya juga menyetel `MustChangePassword = true` setelah `a.PassHash = h`.

## 6. Overview management `GET /api/overview?month=YYYY-MM`

Penilaian endpoint existing: `report/monthly` sudah memberi biaya utility per meter + delta bulan lalu + tren harian + POC + biaya Good Issue disetujui. Yang **belum** ada dalam satu panggilan: status kelengkapan input hari ini, status kalibrasi bulan berjalan, antrean Good Issue pending, stok kosong. Frontend management tanpa endpoint ini harus memanggil 5 endpoint dan mengagregasi sendiri (rawan beda definisi). Jadi endpoint baru tipis di atas `buildReport` — bukan agregasi biaya baru.

- Role: `rolesOverview` (admin, spv, management). Shift Leader cukup laporan; operator/sparepart 403.
- `month` opsional, default bulan berjalan WITA. Invalid → 400 dari `buildReport`.
- Isi: summary bulanan existing apa adanya di kunci `bulanan`, plus `input_hari_ini`, `good_issue`, `kalibrasi`, `stok`. Antrean ORS **tidak** diekspos (backend/admin saja).
- Definisi jujur dari data yang ada: stok kosong = material aktif dengan `stock <= 0` (tidak ada field stok minimum, jangan mengarang ambang). Status kalibrasi dihitung apa adanya per string `Status` jadwal bulan itu (semantik status milik data ORS, tidak ditafsirkan ulang). Biaya hanya dari `Cost` yang diketahui; `cost_known:false` per meter diteruskan dari summary existing agar UI tidak menampilkan total seolah pasti.

Register di `registerBackend` setelah `report/monthly` (4004):

```go
// Overview eksekutif (Administrator/SPV/Management, read-only):
// agregat bulanan existing + status input hari ini, Good Issue,
// kalibrasi bulan berjalan, dan stok kosong. Antrean ORS tidak
// diekspos di sini (Administrator saja).
mux.HandleFunc("/api/overview", func(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, rolesOverview...) {
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = todayWITA()[:7]
	}
	mu.Lock()
	defer mu.Unlock()
	_, _, summary, e := buildReport("monthly", month)
	if e != "" {
		errJSON(w, 400, e)
		return
	}
	// Status kelengkapan input hari ini (WITA).
	today := todayWITA()
	terisi := map[int]bool{}
	for _, rd := range store.Readings {
		if rd.Date == today {
			terisi[rd.MeterID] = true
		}
	}
	belum := []string{}
	for _, m := range meters {
		if !terisi[m.ID] {
			belum = append(belum, m.Name)
		}
	}
	pocHariIni := false
	for _, p := range store.POCs {
		if p.Date == today {
			pocHariIni = true
		}
	}
	// Good Issue: pending saat ini + ringkasan bulan berjalan.
	pending, pendingNilai := 0, 0.0
	disetujuiBulan, ditolakBulan := 0, 0
	for _, is := range store.Issues {
		switch {
		case is.Status == "PENDING":
			pending++
			pendingNilai += is.Amount
		case strings.HasPrefix(is.Date, month) && is.Status == "APPROVED":
			disetujuiBulan++
		case strings.HasPrefix(is.Date, month) && is.Status == "REJECTED":
			ditolakBulan++
		}
	}
	// Kalibrasi bulan berjalan, status apa adanya dari data.
	kalStatus := map[string]int{}
	kalTotal := 0
	for _, cs := range store.CalSched {
		if cs.Period == month {
			kalTotal++
			kalStatus[cs.Status]++
		}
	}
	toolsAktif, toolsNonaktif := 0, 0
	for _, t := range store.Tools {
		if t.Inactive {
			toolsNonaktif++
		} else {
			toolsAktif++
		}
	}
	// Stok: tidak ada field stok minimum, jadi hanya stok kosong yang jujur.
	matAktif, stokKosong := 0, 0
	for _, m := range store.Materials {
		if m.Inactive {
			continue
		}
		matAktif++
		if m.Stock <= 0 {
			stokKosong++
		}
	}
	writeJSON(w, 200, map[string]any{
		"month":   month,
		"bulanan": summary,
		"input_hari_ini": map[string]any{
			"date": today, "meter_belum_diisi": belum,
			"meter_terisi": len(terisi), "meter_total": len(meters),
			"poc_terisi": pocHariIni,
		},
		"good_issue": map[string]any{
			"pending": pending, "pending_nilai": round(pendingNilai),
			"disetujui_bulan_ini": disetujuiBulan, "ditolak_bulan_ini": ditolakBulan,
		},
		"kalibrasi": map[string]any{
			"jadwal_bulan_ini": kalTotal, "per_status": kalStatus,
			"tools_aktif": toolsAktif, "tools_nonaktif": toolsNonaktif,
		},
		"stok": map[string]any{
			"material_aktif": matAktif, "stok_kosong": stokKosong,
		},
	})
})
```

`buildReport` membaca `store` langsung, jadi wajib di dalam `mu.Lock()` seperti handler laporan existing (3996-4003). Semua helper yang dipakai (`todayWITA`, `round`, `meters`, `strings`) sudah ada; tidak ada import baru di seluruh spec ini.

## 7. Anti-regresi (wajib dibuktikan integrator)

1. **Akun administrator tetap login** dengan username non-NIK existing; akun operator/sparepart existing tetap login dan role-nya terbaca segar oleh `auth()`.
2. **Data ORS nyata utuh**: spec ini tidak menyentuh readings/POC/materials/issues/stock-ins/tools/calibration, tidak ada migrasi store, `Store.Version` tidak dinaikkan. Satu-satunya perubahan skema: `must_change_password,omitempty` aditif.
3. **Antrean ORS tetap**: `enqueueOrs` dan kedua handler ors-queue tidak diubah; input/koreksi/issue/stock-in tetap mengantre dalam transaksi snapshot yang sama.
4. **Stock-in tetap eksklusif sparepart** untuk GET+POST, termasuk admin/SPV/management 403.
5. **Perubahan perilaku yang disengaja** (satu-satunya penyempitan akses role lama): operator & sparepart kehilangan akses laporan/export (3989/4005/4745). UI harus menyembunyikan menu laporan untuk mereka agar tidak muncul error 403 membingungkan. Bila owner ternyata ingin sparepart tetap melihat laporan, tambahkan `"sparepart"` ke `rolesLaporan` — satu baris, keputusan owner.
6. Restore backup lama (tanpa role baru, tanpa field baru) tetap diterima; syarat admin aktif existing 4119-4128 tidak berubah.
7. Sesi lama yang sedang login saat deploy: token tetap valid, role dibaca segar; user yang role-nya diganti admin langsung mendapat permission baru tanpa login ulang.

## 8. Catatan untuk integrator UI (kontrak, bukan spec UI)

- Form buat pengguna: pilihan role tambah SPV/Shift Leader/Management; field username dilabeli NIK (input numerik, `inputmode="numeric"`, jangan parse ke number — nol di depan).
- Layar import akun (admin): upload CSV `nik;nama;role;password_awal`, tampilkan hasil per baris termasuk password generate sekali dengan peringatan simpan/bagikan aman; jangan simpan password generate ke localStorage.
- Login: label NIK; setelah login tampilkan `name` + `role_label` (sudah ada di respons). Bila `must_change_password`, paksa layar ganti password (`POST /api/me/password`) sebelum masuk.
- Menu per role mengikuti matrix §3 (management: overview+laporan+kalibrasi read-only, tanpa tombol input/approve; SPV: tanpa form input harian, dengan approve; shift leader: input+laporan tanpa approve). Backend tetap menegakkan walau UI salah.
- `canApprove()` UI (1553) tambah `spv`; `isAdmin()` 1335 tidak berubah.

## 9. Checklist uji backend (bukti yang diminta dari integrator)

Buat akun uji per role lewat import (NIK contoh uji, bukan NIK orang nyata) lalu buktikan dengan curl/script, simpan log di `qa/`:

1. Matrix §3: tiap role × endpoint kunci → status sesuai tabel, khususnya: management POST utility/poc/issue/stock-in 403; SPV POST utility 403 tapi approve issue orang lain 200; SPV approve issue sendiri 403; shift leader POST utility 201, laporan 200, approve 403; operator laporan/export 403; sparepart stock-in 201, admin/SPV/management stock-in GET+POST 403; ors-queue hanya admin 200.
2. Login NIK berawalan nol (mis. `0012345`) berhasil dengan NIK persis; login `12345` gagal. Login `administrator` existing tetap berhasil.
3. Import: file campuran (valid, NIK invalid, role invalid, password <10, duplikat di file, NIK sudah ada) → hitungan & status per baris benar; import file yang sama kedua kali → semua `dilewati`, password akun lama tetap bisa login (tidak tertimpa); password generate dari respons bisa login dan `must_change_password:true`; grep file data: password generate tidak muncul plaintext, audit `import_users` hanya hitungan.
4. Ganti password: password lama salah 401; benar 200; sesi lain user itu tercabut; flag bersih.
5. Overview: management/SPV/admin 200 dengan kunci §6; operator/shiftleader/sparepart 403; `month` invalid 400; angka `bulanan` sama dengan `GET /api/report/monthly?month=` yang sama.
6. Regresi: hitungan readings/POC/materials/issues/ors_queue sebelum-sesudah deploy sama; input utility baru tetap membuat antrean ORS pending; `go vet` bersih.

## 10. Addendum: implementasi konkuren terdeteksi saat spec ditulis

Saat spec ini selesai ditulis, `main.go` sudah berubah dari snapshot 4794 baris menjadi 5110 baris (worker/integrator lain aktif bersamaan). Nomor baris di spec mengacu snapshot awal; gunakan anchor nama fungsi/endpoint. Sebagian sudah terimplementasi dengan keputusan berbeda — integrator/owner perlu merekonsiliasi, bukan menempel spec ini membabi buta:

- Sudah ada: role `spv/shiftleader/management` di `roleLabel`/`normalizeRole` (label management "Management / Dept Head", alias tambahan `sl`, `manager`), `POST /api/import/users` idempoten dengan password generate dikembalikan, `GET /api/overview`, cek role buat Good Issue (semua kecuali management), stock-in tetap sparepart saja.
- Berbeda dari spec §2.2/§3: SPV diberi input utility/POC/koreksi (`admin,operator,spv,shiftleader`) dan overview dibuka untuk shiftleader. Itu model "SPV = operator senior + pengawas"; spec ini mengusulkan SoD pencatat vs pemeriksa. Salah satu harus dipilih sadar dan matrix UI/backend disamakan.
- Belum ada / masih celah menurut spec: approve Good Issue masih `sparepart`+`admin` saja (SPV belum bisa approve — bila model SPV-input dipertahankan, ini konsisten; bila SPV pengawas, tambahkan); laporan/export (`report/daily|monthly`, `export/report`) masih hanya `auth` sehingga operator/sparepart/management semua bisa — belum ada pembatasan `rolesLaporan`; validasi NIK masih "min 3 tanpa spasi", belum numerik (`validNIK` §4); belum ada `must_change_password` + `POST /api/me/password` (§5.3-5.4), jadi password awal hasil import belum dipaksa diganti.
