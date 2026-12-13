# ESS — Spec Transformasi Backend (audit otorisasi, Input Barang Masuk, API UI baru)

> Worker: Backend. Tanggal: 12 Des 2026 (WITA). Sumber kebenaran: `main.go`
> snapshot 4.354 baris, md5 `5d2e819b20b6c5c607d2a3868441c408` saat spec ini
> ditulis. **Catatan penting:** selama audit berjalan, worker/integrator paralel
> sudah menambahkan implementasi awal `POST/GET /api/sparepart/stock-in`
> (`main.go:4124`) + tipe `StockIn` (`main.go:136`) + `Store.StockIns`
> (`main.go:179`). Spec ini karena itu berisi audit keadaan **terbaru**,
> review implementasi paralel itu terhadap business rule owner, dan potongan
> kode koreksi siap tempel — bukan desain dari nol yang mengabaikan kode yang
> sudah ada. Nomor baris akan bergeser bila integrator mengedit lagi; cari
> berdasarkan nama handler/fungsi. (Terbukti: saat spec ini selesai,
> `main.go` sudah 4.679 baris karena transformasi UI paralel dan handler
> stock-in bergeser ke `main.go:4449` dengan `requireRole(...,"sparepart")`
> di `main.go:4459` — business rule-nya tetap sama, koreksi §2.3 belum
> diterapkan.)
>
> Prinsip: **kontrak API existing tidak diubah.** Semua usulan bersifat aditif
> (endpoint baru, field JSON baru `omitempty`) atau pengetatan validasi pada
> endpoint baru saja. Tidak ada endpoint lama yang diganti nama, dihapus,
> atau diubah bentuk responsnya.

Role internal (`roleLabel` `main.go:2134`, `normalizeRole` `main.go:2145`):

| Kode | Label UI |
|---|---|
| `admin` | Administrator |
| `operator` | Operator |
| `sparepart` | Admin Sparepart |

## Pemetaan skill → aturan → keputusan → bukti

| Skill / role agency-agents | Aturan spesifik | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| Backend Architect (`engineering/engineering-backend-architect.md`) | "Maintain backwards compatibility"; "Standardize error responses… idempotency keys"; "Validate schema compliance and maintain backwards compatibility" | Semua endpoint baru aditif; error tetap `{"error": "..."}` via `errJSON`; stock-in mendukung `client_request_id` opsional sebagai idempotency key; field baru `omitempty` agar data/backup lama tetap terbaca | `errJSON` `main.go:351`; pola respons entitas datar di issue `main.go:4058`; §2.3, §2.4 |
| Backend Architect | "Define timeout budgets, retry policies… and idempotency requirements for every external call"; reliability: rollback saat persist gagal | Mutasi stok memakai `snapshot()` + `persistOrRollback()` persis pola existing; retry UI aman dengan idempotency key yang sama | `snapshot` `main.go:278`, `persistOrRollback` `main.go:284`; §2.4 |
| Security Architect (`security/security-architect.md`) | "Default deny — whitelist over blacklist in access control"; "Least privilege everywhere"; "All user input is hostile — validate at every trust boundary" | Stock-in: `requireRole(w, u, "sparepart")` di backend **sebelum** decode body; admin & operator 403. Validasi qty/harga/tanggal/panjang teks di server, bukan hanya UI | `requireRole` `main.go:2156`; implementasi paralel `main.go:4134`; §1, §2 |
| Security Architect | "Broken access control" & BFLA (Broken Function Level Authorization) adalah temuan inti API; "Always pair vulnerability reports with concrete remediation code" | Audit tabel endpoint × role lengkap (§1) + temuan ber-severity + kode remediasi siap tempel (§2.4, §3) | §1.2, §1.3 |
| Security Architect | "Fail securely — errors must not leak stack traces, internal paths…" | Pesan error Bahasa Indonesia generik via `errJSON`, tanpa detail internal; pencarian global tidak mengembalikan `pass_hash`/isi audit `before`/`after` | `errJSON` `main.go:351`; §3.2 |
| Security Architect | STRIDE: Repudiation → "Immutable audit logging" | Setiap barang masuk menulis `audit(...)` dengan aktor, before (material), after (record stock-in) dalam transaksi persist yang sama | `audit` `main.go:2232`; §2.4 |

---

## 1. Audit otorisasi semua endpoint

### 1.1 Mekanisme existing (yang dipertahankan)

- `auth()` (`main.go:372`): Bearer token sesi; role **dibaca segar dari
  store** setiap request, akun nonaktif langsung 401 walau token belum
  kedaluwarsa. Ini benar dan penting: perubahan role/disable berlaku seketika.
- `requireRole()` (`main.go:2156`): whitelist role, selain itu
  `403 {"error":"peran Anda tidak berhak melakukan tindakan ini"}`.
- `method()` (`main.go:354`): 405 + header `Allow`.
- `decode()` (`main.go:364`): JSON, body maks 1 MB. Field tak dikenal
  **tidak** ditolak (tanpa `DisallowUnknownFields`) — risiko mass-assignment
  rendah karena semua handler memakai struct eksplisit, tapi typo field dari
  UI akan diam-diam diabaikan (mis. `quantty` → qty 0 → error qty, masih
  aman). Tidak diubah di transformasi ini.
- Login (`main.go:3824`): PBKDF2-HMAC-SHA256 210.000 iterasi, token sesi
  32 byte acak, kedaluwarsa 12 jam, lockout 5 gagal/15 menit per
  username+IP. Token disimpan UI di `localStorage` — konsekuensinya XSS di
  `htmlPage` = pencurian token; UI wajib terus memakai `esc()` untuk semua
  data server. Bearer header (bukan cookie) membuat CSRF praktis tidak
  relevan. Tidak ada CORS (same-origin) — benar, jangan ditambah.

### 1.2 Tabel endpoint × role

Legenda: ✅ diizinkan · ⛔ 403 · 🔓 publik · 🔑 login saja (semua role).
"Login saja" berarti handler hanya memanggil `auth()` tanpa `requireRole`.

| Endpoint | admin | operator | sparepart | Bukti `main.go` |
|---|:---:|:---:|:---:|---|
| `GET /` (htmlPage) | 🔓 | 🔓 | 🔓 | 3797 |
| `GET /api/health` | 🔓 | 🔓 | 🔓 | 3818 |
| `POST /api/login` | 🔓 | 🔓 | 🔓 | 3824 |
| `POST /api/logout` | 🔑 | 🔑 | 🔑 | 3886 |
| `GET /api/me` | 🔑 | 🔑 | 🔑 | 3260 |
| `GET /api/config` | 🔑 | 🔑 | 🔑 | 3271 |
| `PUT\|POST /api/config/meters/{id}/initial` | ✅ | ⛔ | ⛔ | 3285, require 3291 |
| `GET /api/users` | ✅ | ⛔ | ⛔ | 3348, require 3353 |
| `POST /api/users` | ✅ | ⛔ | ⛔ | 3348, require 3353 |
| `POST /api/users/{username}/disable\|enable\|reset-password` | ✅ | ⛔ | ⛔ | 3399, require 3405 |
| `POST /api/import/utility` | ✅ | ⛔ | ⛔ | 3466 → `importHandler` 2552, require 2558 |
| `POST /api/import/poc` | ✅ | ⛔ | ⛔ | 3467 → 2558 |
| `POST /api/import/materials` | ✅ | ⛔ | ⛔ | 3468 → 2558 |
| `POST /api/import/utility-usage` | ✅ | ⛔ | ⛔ | 3469 → 2558 |
| `POST /api/import/issues` | ✅ | ⛔ | ⛔ | 3470 → 2558 |
| `POST /api/import/tools` | ✅ | ⛔ | ⛔ | 3471 → 2558 |
| `POST /api/import/calibration` | ✅ | ⛔ | ⛔ | 3472 → 2558 |
| `GET /api/calibration` | 🔑 | 🔑 | 🔑 | 3473 |
| `POST /api/utility/{id}/correct` | ✅ | ✅ | ⛔ | 3494, require 3499 |
| `POST /api/poc/{id}/correct` | ✅ | ✅ | ⛔ | 3559, require 3564 |
| `GET /api/report/monthly?month=` | 🔑 | 🔑 | 🔑 | 3620 |
| `GET /api/export/report?period=&format=` | 🔑 | 🔑 | 🔑 | 3636 |
| `GET /api/audit?limit=` | ✅ | ⛔ | ⛔ | 3689, require 3694 |
| `GET /api/backup` | ✅ | ⛔ | ⛔ | 3709, require 3714 |
| `POST /api/restore` | ✅ | ⛔ | ⛔ | 3728, require 3733 |
| `GET /api/meters` | 🔑 | 🔑 | 🔑 | 3899 |
| `GET /api/materials` | 🔑 | 🔑 | 🔑 | 3909 |
| `GET /api/utility/preview` | ✅ | ✅ | ⛔ | 3920, require 3925 |
| `GET /api/utility` | 🔑 | 🔑 | 🔑 | 3943 (GET sebelum require 3957) |
| `POST /api/utility` | ✅ | ✅ | ⛔ | 3943, require 3957 |
| `GET /api/poc` | 🔑 | 🔑 | 🔑 | 3990 (GET sebelum require 4004) |
| `POST /api/poc` | ✅ | ✅ | ⛔ | 3990, require 4004 |
| `GET /api/sparepart/issue` | 🔑 | 🔑 | 🔑 | 4058 |
| `POST /api/sparepart/issue` (buat Good Issue) | 🔑 | 🔑 | 🔑 | 4058 — **tanpa requireRole** |
| `POST /api/sparepart/stock-in` (BARU, paralel) | ⛔ | ⛔ | ✅ | 4124, require 4134 |
| `GET /api/sparepart/stock-in` (BARU, paralel) | ⛔ | ⛔ | ✅ | 4124, require 4134 |
| `POST /api/sparepart/issue/{id}/approve` | ✅* | ⛔ | ✅* | 4218, cek manual 4250 |
| `POST /api/sparepart/issue/{id}/reject` | ✅* | ✅† | ✅* | 4218, cek manual 4246–4256 |
| `GET /api/report/daily?date=` | 🔑 | 🔑 | 🔑 | 4305 |

\* approve/reject bukan permintaan sendiri; memproses permintaan sendiri
ditolak 403 (`main.go:4253`-an) untuk semua role.
† operator (dan role apa pun) boleh `reject` permintaannya **sendiri**
(= membatalkan), `main.go:4247`.

Ringkasan pola existing yang konsisten dan harus diikuti endpoint baru:
baca = login saja; tulis operasional utility/POC = admin+operator;
administrasi (user, import, audit, backup/restore, initial meter) =
admin saja; proses Good Issue = sparepart+admin, bukan milik sendiri.

### 1.3 Temuan (severity, bukti, rekomendasi — tanpa mengubah kontrak diam-diam)

1. **[Medium] Baca lintas-role sangat longgar (excessive data exposure).**
   Semua role bisa membaca seluruh materials, issues (termasuk nominal &
   peminta), utility, POC, kalibrasi, laporan, dan **export** laporan.
   Bukti: baris 🔑 di tabel §1.2. Ini internal plant dan UI Beranda memang
   bergantung padanya: `loadAll()` (`main.go:1352`) mengambil
   meters+materials+utility+poc+issues untuk **semua** role. **Mengetatkan
   GET ini akan mematahkan Beranda role lain** — jangan dilakukan sebagai
   bagian transformasi UI. Bila owner kelak ingin pembatasan baca, itu
   proyek terpisah dengan redesign payload per role.
2. **[Medium] Pemisahan tugas stock-in tidak absolut selama import &
   restore ada.** Admin memang 403 di stock-in, tetapi admin bisa (a)
   import material baru **dengan stok awal** (`importHandler` case
   `materials`), dan (b) restore seluruh store (`main.go:3728`). Jadi
   aturan "hanya Admin Sparepart yang menambah stok" berlaku untuk alur
   operasional harian, bukan terhadap Administrator sebagai pengelola
   sistem. Ini wajar, tapi harus disadari owner — jangan mengklaim ke
   auditor bahwa admin sama sekali tidak bisa mengubah stok.
3. **[Low] Pesan error approve/reject tidak sesuai kode.** Kode mengizinkan
   `sparepart` **dan** `admin` (`main.go:4250`), UI sama
   (`canApprove` `main.go:1461`), tetapi pesan 403 berbunyi "hanya Admin
   Sparepart yang bisa memproses permintaan ini" (`main.go:4251`).
   Rekomendasi teks: "hanya Admin Sparepart atau Administrator yang bisa
   memproses permintaan ini". Perubahan teks saja, bukan kontrak.
4. **[Low] Good Issue tidak memeriksa material nonaktif.** Stock-in
   paralel menolak `m.Inactive` (`main.go:4185`-an), tetapi
   `POST /api/sparepart/issue` (`main.go:4058`) dan approve-nya tidak.
   Material nonaktif masih bisa diminta & disetujui sampai stok habis.
   Rekomendasi aditif-pengetatan (perlu persetujuan owner karena mengubah
   perilaku existing): tolak issue baru untuk material `inactive` dengan
   pesan yang sama seperti stock-in.
5. **[Low] Tidak ada idempotency pada POST issue/stock-in.** Utility/POC
   punya penjaga alami (duplikat meter+tanggal / tanggal POC → 409/400),
   tetapi double-tap / retry jaringan pada issue & stock-in membuat record
   ganda dan (stock-in) stok bertambah dua kali. UI `busy()` mengurangi,
   tidak menghilangkan. Remediasi stock-in di §2.4 (`client_request_id`);
   issue menyusul dengan pola sama bila owner setuju.
6. **[Low] Audit hanya bisa dibaca admin** (`main.go:3689`), jadi Admin
   Sparepart tidak bisa melihat audit tindakannya sendiri. Riwayat
   `GET /api/sparepart/stock-in` menutup celah itu untuk barang masuk.
7. **[Info] `GET /api/backup` memuat `pass_hash` semua user** (admin saja,
   `main.go:3709`). File backup = file kredensial; perlakukan seperti
   `admin-credential.txt` (0600, jangan diunggah sembarangan).
8. **[Info] `GET /api/meters` (`main.go:3899`)** memakai pola
   `if _, ok := auth(...); ok { ... }` — berfungsi karena `auth()` sudah
   menulis 401, tetapi rapuh dibaca. Samakan gayanya bila menyentuh file
   itu; bukan bug.
9. **[Info] `tools_total_ors: 154` hardcoded** di respons kalibrasi
   (`main.go:3491`). Jujur sebagai catatan master ORS, tapi angka ini tidak
   berasal dari data; UI jangan menampilkannya sebagai hitungan live.


---

## 2. Input Barang Masuk — `POST /api/sparepart/stock-in`

### 2.1 Business rule (mutlak)

> **Hanya role `sparepart` (Admin Sparepart) yang boleh Input Barang Masuk.
> `admin` (Administrator) → 403. `operator` → 403. Tanpa login → 401.**
> Penegakan di backend (`requireRole`), bukan hanya menyembunyikan form di UI.
> UI tetap wajib menyembunyikan/menonaktifkan form untuk role lain agar tidak
> ada tombol yang pasti gagal, tetapi itu kosmetik — backend yang menentukan.

Konsekuensi yang harus disadari owner: bila Admin Sparepart berhalangan,
Administrator **tidak** bisa menggantikan input barang masuk lewat alur ini
(lihat temuan §1.3.2 untuk jalur import/restore). Itu keputusan owner yang
eksplisit; integrator **dilarang** melonggarkannya diam-diam menjadi
`requireRole(w, u, "sparepart", "admin")` meniru pola approve Good Issue.

### 2.2 Kontrak endpoint

```
POST /api/sparepart/stock-in
Authorization: Bearer <token role sparepart>
Content-Type: application/json

{
  "material_id": 123,              // wajib, material harus sudah ada di master
  "qty": 10,                       // wajib, > 0, maks 1.000.000; satuan Pcs harus bulat
  "price": 150000,                 // opsional; bila diisi > 0 dan menjadi harga terakhir baru
  "date": "2026-12-12",            // opsional, default hari ini WITA, tidak boleh masa depan
  "reference": "PO-2026-001",      // opsional, maks 80 char (no PO / surat jalan)
  "note": "dari vendor X",         // opsional, maks 300 char
  "client_request_id": "uuid-..."  // opsional, maks 80 char, idempotency key dari UI
}
```

Respons `201` — entitas datar, konsisten dengan POST utility/POC/issue:

```json
{
  "id": 456, "date": "2026-12-12", "material_id": 123,
  "material": "Bearing 6205", "code": "BRG-6205", "unit": "Pcs",
  "qty": 10, "price": 150000, "amount": 1500000,
  "price_source": "input",
  "store": "4000", "reference": "PO-2026-001", "note": "dari vendor X",
  "stock_before": 3, "stock_after": 13,
  "created_by": "sparepart1", "created_at": "2026-12-12T21:30:00+08:00"
}
```

Semantik harga (keputusan desain, perlu dibaca integrator):

- `price` **tidak diisi** → `Material.LastPrice` tidak berubah;
  record memakai harga terakhir yang ada, `price_source:"harga_terakhir"`.
  Bila harga terakhir masih 0 (belum pernah diisi), `amount` = 0 dan itu
  jujur — UI menampilkan "harga belum diketahui", bukan mengarang nilai.
- `price` **diisi** → harus `> 0`; menjadi `LastPrice` baru,
  `price_source:"input"`. `price: 0` ditolak 400 (lihat review §2.3) agar
  harga terakhir tidak terhapus tidak sengaja oleh form kosong yang terkirim
  sebagai 0. Barang gratis/hibah dicatat lewat `note` tanpa mengisi price.
- `amount = round(qty × price)`, diperiksa `finite`.

Semantik lain:

- Material tidak ditemukan → `404 {"error":"material tidak ditemukan"}`.
  **Tidak ada pembuatan material baru di endpoint ini.** Material baru tetap
  lewat import Administrator. Celah alur yang nyata: Admin Sparepart tidak
  bisa menambah master material sendiri — bila barang yang datang belum ada
  di master, alur berhenti dan harus minta Administrator import dulu.
  Endpoint `POST /api/materials` untuk sparepart adalah keputusan owner
  terpisah (§5), jangan diselundupkan.
- Material `inactive` → `400 "material tidak aktif"`. Catatan: tidak ada
  endpoint reaktivasi; material nonaktif yang ternyata dipakai lagi harus
  ditangani Administrator (saat ini import material yang sama akan
  "dilewati" sebagai duplikat). Tandai sebagai keputusan terbuka §5.
- `date` lampau diizinkan (input terlambat itu nyata), tetapi
  `stock_before/stock_after` adalah stok **saat input dilakukan**, bukan
  rekonstruksi historis. `created_at` membedakan keduanya di audit/riwayat.
- Stok tersedia untuk Good Issue naik seketika: `reserved()` (`main.go:650`)
  menghitung PENDING dari `Stock` yang sama, jadi barang masuk langsung
  menutup kekurangan permintaan menunggu. Tidak ada perubahan di sisi issue.
- `GET /api/sparepart/stock-in?limit=&material_id=` — riwayat, terbaru dulu,
  default limit 100 maks 500. Role: **sparepart saja** mengikuti tafsir
  terketat business rule + implementasi paralel. Bila owner mengizinkan
  Administrator membaca riwayat (pengawasan tanpa bisa mengubah), ubah satu
  baris require khusus GET menjadi `requireRole(w, u, "sparepart", "admin")`
  — POST tidak boleh ikut berubah. UI yang menampilkan riwayat ke admin
  sebelum keputusan itu akan menerima 403; sembunyikan layarnya untuk admin.
- Idempotency: UI membuat satu `client_request_id` (UUID) saat form dibuka
  dan memakainya ulang pada retry/double-tap. Server: ID sama + material &
  qty sama dari user yang sama → kembalikan record lama `200` tanpa menambah
  stok lagi; ID sama tetapi isi berbeda → `409`. Tanpa field ini perilaku
  sama seperti existing (tidak ada dedupe) — UI baru **wajib** mengirimnya.

Error: `400` validasi (pesan Bahasa Indonesia siap tampil), `401` belum
login/sesi habis/akun nonaktif, `403` role salah, `404` material tidak ada,
`405` metode salah, `409` idempotency konflik, `500` gagal simpan
(perubahan dibatalkan via rollback).

### 2.3 Review implementasi paralel (`main.go:4124–4217`) terhadap rule

Sudah benar — pertahankan:

- ✅ `requireRole(w, u, "sparepart")` sebelum decode (`main.go:4134`):
  admin & operator 403, persis business rule.
- ✅ Validasi qty `>0` & maks 1.000.000, Pcs bulat, material harus ada
  (404), material nonaktif ditolak, tanggal via `checkDate`, note maks 300.
- ✅ `snapshot()` sebelum mutasi, `audit(...)`, `persistOrRollback(...)`,
  respons 201 entitas datar, record riwayat `Store.StockIns` aditif
  `omitempty` (backup/data lama tetap terbaca, restore lama tidak pecah).
- ✅ Harga opsional via `*float64`; tidak diisi = harga terakhir dipertahankan.

Perlu dikoreksi (kode pengganti §2.4):

1. **`price: 0` diterima dan menghapus `LastPrice` menjadi 0**
   (`*in.Price < 0` saja yang ditolak). Form UI yang mengirim 0 untuk
   "tidak diisi" akan merusak harga terakhir dan semua nominal Good Issue
   berikutnya. → tolak `price <= 0` bila field diisi.
2. **Tidak ada idempotency** — double-tap/retry menambah stok dua kali
   (temuan §1.3.5). → `client_request_id`.
3. **`store` hardcoded `"4000"`**, mengabaikan `Material.Store`. → pakai
   `m.Store` bila terisi, fallback `"4000"` (pola issue existing memang
   hardcoded; stock-in jangan menambah ketidakkonsistenan baru).
4. **Respons tidak memuat `code`, `unit`, `stock_before`** — UI harus
   memuat ulang materials untuk menampilkan "stok 3 → 13 Pcs". → field
   aditif di record (juga berguna di riwayat & audit).
5. **`qty`/`price` tidak di-`round`** — stok di-round tetapi record bisa
   menyimpan qty pecahan panjang. → round keduanya seperti `amount`.
6. **`material_id` kosong/0 jatuh ke 404** "material tidak ditemukan" —
   menyesatkan untuk bug UI. → 400 eksplisit "material wajib dipilih".
7. **GET riwayat tak terbatas & terlama dulu** — tumbuh tanpa batas.
   → `limit` + terbaru dulu + filter `material_id` opsional.
8. **Decode di dalam `mu.Lock()`** — membaca body sambil memegang kunci
   global memblokir semua handler lain. Pola existing memang campuran
   (utility POST juga begitu), tetapi handler baru jangan meniru yang
   buruk: decode + validasi stateless dulu, kunci hanya untuk
   baca-ubah-simpan. (`auth()` sendiri mengambil `mu` sebentar; urutan
   auth → requireRole → decode → lock aman, tidak ada deadlock karena
   `auth` melepas kuncinya sebelum kembali.)

### 2.4 Kode siap tempel (pengganti handler paralel + perluasan tipe)

Langkah tempel untuk integrator (satu-satunya pemilik `main.go`):

1. Ganti tipe `StockIn` (`main.go:136`) dengan versi di bawah — semua field
   baru `omitempty`, data lama tetap terbaca.
2. Ganti seluruh handler `mux.HandleFunc("/api/sparepart/stock-in", ...)`
   (`main.go:4124–4217`) dengan versi di bawah. Jangan mendaftarkan dua
   handler untuk pola yang sama (panic saat start).
3. Tidak perlu import baru: `fmt`, `math`, `net/http`, `strconv`, `strings`
   sudah terimpor. `Store.StockIns` (`main.go:179`) tidak berubah.
4. `load()` tidak wajib diubah: `StockIns` nil aman untuk `append` dan GET
   menangani nil. Backup lama tanpa `stock_ins` tetap bisa di-restore.

```go
// StockIn: Input Barang Masuk. Business rule owner: HANYA Admin Sparepart.
// Administrator dan Operator ditolak backend (403), bukan hanya UI.
type StockIn struct {
	ID              int     `json:"id"`
	Date            string  `json:"date"`
	MaterialID      int     `json:"material_id"`
	Material        string  `json:"material,omitempty"`
	Code            string  `json:"code,omitempty"`
	Unit            string  `json:"unit,omitempty"`
	Qty             float64 `json:"qty"`
	Price           float64 `json:"price"`
	Amount          float64 `json:"amount"`
	PriceSource     string  `json:"price_source,omitempty"` // input | harga_terakhir
	Store           string  `json:"store"`
	Reference       string  `json:"reference,omitempty"`
	Note            string  `json:"note,omitempty"`
	StockBefore     float64 `json:"stock_before"`
	StockAfter      float64 `json:"stock_after"`
	ClientRequestID string  `json:"client_request_id,omitempty"`
	CreatedBy       string  `json:"created_by"`
	CreatedAt       string  `json:"created_at,omitempty"`
}
```

```go
	mux.HandleFunc("/api/sparepart/stock-in", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		// Business rule owner: Input Barang Masuk HANYA Admin Sparepart.
		// Administrator dan Operator ditolak backend (403), bukan hanya UI.
		if !requireRole(w, u, "sparepart") {
			return
		}
		if r.Method == "GET" {
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			if limit <= 0 || limit > 500 {
				limit = 100
			}
			matID, _ := strconv.Atoi(r.URL.Query().Get("material_id"))
			mu.Lock()
			defer mu.Unlock()
			out := []StockIn{}
			for i := len(store.StockIns) - 1; i >= 0 && len(out) < limit; i-- {
				if matID > 0 && store.StockIns[i].MaterialID != matID {
					continue
				}
				out = append(out, store.StockIns[i])
			}
			writeJSON(w, 200, out)
			return
		}
		var in struct {
			MaterialID      int      `json:"material_id"`
			Qty             float64  `json:"qty"`
			Price           *float64 `json:"price"`
			Date            string   `json:"date"`
			Reference       string   `json:"reference"`
			Note            string   `json:"note"`
			ClientRequestID string   `json:"client_request_id"`
		}
		if !decode(w, r, &in) {
			return
		}
		in.Reference = strings.TrimSpace(in.Reference)
		in.Note = strings.TrimSpace(in.Note)
		in.ClientRequestID = strings.TrimSpace(in.ClientRequestID)
		if in.MaterialID <= 0 {
			errJSON(w, 400, "material wajib dipilih")
			return
		}
		if !finite(in.Qty) || in.Qty <= 0 || in.Qty > 1000000 {
			errJSON(w, 400, "jumlah barang masuk harus lebih dari 0")
			return
		}
		if in.Price != nil && (!finite(*in.Price) || *in.Price <= 0) {
			errJSON(w, 400, "harga harus lebih dari 0, atau kosongkan bila belum diketahui")
			return
		}
		if len(in.Note) > 300 || len(in.Reference) > 80 || len(in.ClientRequestID) > 80 {
			errJSON(w, 400, "catatan atau referensi terlalu panjang")
			return
		}
		date := todayWITA()
		if strings.TrimSpace(in.Date) != "" {
			if msg := checkDate(in.Date); msg != "" {
				errJSON(w, 400, msg)
				return
			}
			date = in.Date
		}
		in.Qty = round(in.Qty)
		mu.Lock()
		defer mu.Unlock()
		// Idempotency: retry/double-tap dengan client_request_id yang sama
		// tidak menambah stok dua kali.
		if in.ClientRequestID != "" {
			for _, prev := range store.StockIns {
				if prev.ClientRequestID == in.ClientRequestID && prev.CreatedBy == u.Email {
					if prev.MaterialID == in.MaterialID && prev.Qty == in.Qty {
						writeJSON(w, 200, prev)
					} else {
						errJSON(w, 409, "permintaan yang sama sudah tercatat dengan isi berbeda, muat ulang halaman")
					}
					return
				}
			}
		}
		for i := range store.Materials {
			m := &store.Materials[i]
			if m.ID != in.MaterialID {
				continue
			}
			if m.Inactive {
				errJSON(w, 400, "material tidak aktif")
				return
			}
			if strings.EqualFold(m.Unit, "Pcs") && in.Qty != math.Trunc(in.Qty) {
				errJSON(w, 400, "jumlah untuk satuan Pcs harus bilangan bulat")
				return
			}
			price, priceSource := m.LastPrice, "harga_terakhir"
			if in.Price != nil {
				price, priceSource = round(*in.Price), "input"
			}
			amount := round(in.Qty * price)
			stockAfter := round(m.Stock + in.Qty)
			if !finite(amount) || !finite(stockAfter) {
				errJSON(w, 400, "nilai barang masuk tidak wajar")
				return
			}
			storeLoc := m.Store
			if storeLoc == "" {
				storeLoc = "4000"
			}
			snap := snapshot()
			before := *m
			m.Stock = stockAfter
			if in.Price != nil {
				m.LastPrice = price
			}
			si := StockIn{ID: store.NextID, Date: date, MaterialID: m.ID,
				Material: m.Name, Code: m.Code, Unit: m.Unit, Qty: in.Qty,
				Price: price, Amount: amount, PriceSource: priceSource,
				Store: storeLoc, Reference: in.Reference, Note: in.Note,
				StockBefore: before.Stock, StockAfter: m.Stock,
				ClientRequestID: in.ClientRequestID,
				CreatedBy: u.Email, CreatedAt: nowWITA()}
			store.NextID++
			store.StockIns = append(store.StockIns, si)
			audit(u.Email, "stock_in", "material:"+m.Code, in.Note, before, si)
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 201, si)
			return
		}
		errJSON(w, 404, "material tidak ditemukan")
	})
```

Catatan audit: `before` = Material sebelum (stok & harga lama), `after` =
record StockIn lengkap (qty, harga, stok sebelum/sesudah, referensi, aktor
di field `actor`). Cukup untuk merekonstruksi siapa menambah apa, kapan
(`at` audit + `created_at`), dan berapa stok berubah — tanpa endpoint audit
baru. Aksi tetap `"stock_in"` seperti implementasi paralel agar catatan yang
sudah terlanjur ada konsisten.


---

## 3. Kebutuhan API UI baru

Prinsip pemilahan: UI existing sudah mengunduh hampir semua data operasional
di `loadAll()` (`main.go:1352`: meters, materials, utility, poc, issues;
lalu config & calibration). Karena itu **sebagian besar kebutuhan UI baru
sudah bisa dipenuhi client-side tanpa endpoint baru** — itu jalur risiko
terkecil untuk transformasi. Endpoint aditif di bawah direkomendasikan hanya
untuk konsistensi hitungan (satu sumber kebenaran di server, tanggal WITA
server, role-aware) dan agar badge/notifikasi tidak bergantung pada unduhan
seluruh riwayat yang tumbuh tanpa batas. Semua endpoint §3 bersifat
**opsional-aditif dan bisa ditempel satu per satu** di dalam
`registerBackend` (`main.go:3259`) sebelum kurung tutup terakhirnya;
tidak satu pun mengubah kontrak existing. Urutan pola `ServeMux` Go 1.23
(`go.mod`): pola persis seperti `/api/utility/summary` menang atas subtree
`/api/utility/` (koreksi), dan `/api/sparepart/summary` tidak bertabrakan
dengan `/api/sparepart/issue` maupun `/api/sparepart/issue/`.

| Kebutuhan UI | Sudah bisa dari API existing? | Endpoint aditif |
|---|---|---|
| Notifikasi/alert nyata | ✅ client-side dari data `loadAll()` | `GET /api/alerts` (§3.1) — direkomendasikan |
| Pencarian global | ✅ client-side dari data `loadAll()` (kecuali user/audit admin) | `GET /api/search?q=` (§3.2) — bila riwayat membesar |
| Ringkasan budget sparepart | ✅ client-side dari materials+issues; **budget memang belum ada** | `GET /api/sparepart/summary` (§3.3) — direkomendasikan |
| Utility hari/minggu/bulan | Hari ✅ `report/daily`, bulan ✅ `report/monthly`, minggu ❌ (client-side bisa) | `GET /api/utility/summary` (§3.4) — untuk minggu + konsistensi |

### 3.1 Notifikasi / alert nyata dari data

Sumber data nyata yang tersedia hari ini (tidak ada yang dikarang):

| Alert | Aturan dari data existing | Catatan jujur |
|---|---|---|
| Stok habis | `materials.stock <= 0`, material aktif | — |
| Stok menipis | `stock - reserved(PENDING) <= 5` dan stok > 0 | Ambang `5` adalah konvensi UI existing (`main.go:1644`), **bukan** `min_stock` per material — field itu tidak ada di `Material` (`main.go:108`). 5 Pcs ≠ 5 Liter ≠ 5 kg. Label UI harus jujur, mis. "sisa tersedia ≤ 5", sampai owner menetapkan `min_stock` (§5). Material nonaktif dikecualikan dari alert (daftar stok existing tidak mengecualikan — perbedaan disengaja agar alert tidak berisik). |
| Good Issue menunggu | `issues.status == "PENDING"` | Role-aware: sparepart/admin melihat yang bisa mereka proses (bukan milik sendiri); semua role melihat milik sendiri yang menunggu. API existing memberi semua issue ke semua role (§1.3.1), jadi pemfilteran tampilan adalah tanggung jawab UI/endpoint ini, bukan batas keamanan baca. |
| Meter belum diisi hari ini | 5 meter master tanpa `readings` bertanggal hari ini | "Hari ini" harus WITA server (`todayWITA` `main.go:223`); `today()` client (`main.go:1266`-an) mengikuti zona perangkat — perangkat di luar WITA akan berbeda pendapat dengan validasi server. Ini alasan terkuat memakai endpoint server. |
| POC belum diisi hari ini | tidak ada `pocs` bertanggal hari ini | Bonus, data sudah ada. |
| Reading SUSPECT | `readings.status == "SUSPECT"` 7 hari terakhir | Anomali >3× rata-rata, ditandai backend `calc()`. Batas harian meter belum ditetapkan owner (`LIMITS` semua 0, `main.go:1385`) — **jangan** membuat alert "lewat batas" dari angka karangan. |
| Kalibrasi bulan ini | `calibration_schedule.period == YYYY-MM` bulan berjalan | Jadwal hanya punya periode bulan + status teks bebas (default impor `"This Month"`); tidak ada tanggal jatuh tempo harian dan tidak ada status "selesai" yang semantiknya terjamin. Tampilkan status apa adanya; jangan mengklaim "terlambat". Master alat terimport belum tentu lengkap (`tools_total_ors` hardcoded, §1.3.9). |

Jalur client-side (tanpa endpoint baru): hitung dari `DATA.*` sesudah
`loadAll()`, persis seperti Beranda existing menghitung meter belum diisi,
antrean pending, dan kalibrasi bulan ini. Kelemahan: ambang & logika
`reserved` terduplikasi di JS, tanggal mengikuti perangkat, dan payload
riwayat penuh.

Jalur server (direkomendasikan): `GET /api/alerts`, login saja (semua role,
isi disesuaikan role), respons:

```json
{
  "date": "2026-12-12", "month": "2026-12", "role": "sparepart",
  "counts": {"stock_out": 2, "stock_low": 5, "pending_actionable": 3,
             "pending_own": 1, "meter_missing": 2, "poc_missing": 1,
             "suspect": 0, "calibration_this_month": 4,
             "total_actionable": 12},
  "alerts": [
    {"type":"stock_out","severity":"bad","title":"Stok habis: Bearing 6205",
     "detail":"BRG-6205 · sisa 0 Pcs, dipesan 2 Pcs","route":"sparepart",
     "ref_id":123,"actionable":true}
  ]
}
```

`route` adalah nama layar UI existing (`beranda/utility/poc/sparepart/
kalibrasi`) agar UI bisa navigasi saat alert diketuk. Daftar `alerts`
dibatasi per jenis (stok 50, pending 20, kalibrasi 50) tetapi `counts`
selalu angka sebenarnya.

```go
	// Alert nyata dari data: stok habis/menipis, Good Issue menunggu,
	// meter/POC belum diisi hari ini (WITA server), SUSPECT, kalibrasi
	// bulan ini. Ambang menipis 5 = konvensi UI existing; belum ada
	// min_stock per material.
	mux.HandleFunc("/api/alerts", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		const lowStockThreshold = 5.0
		today := todayWITA()
		month := today[:7]
		mu.Lock()
		defer mu.Unlock()
		counts := map[string]int{"stock_out": 0, "stock_low": 0,
			"pending_actionable": 0, "pending_own": 0, "meter_missing": 0,
			"poc_missing": 0, "suspect": 0, "calibration_this_month": 0}
		alerts := []map[string]any{}
		add := func(typ, sev, title, detail, route string, refID int, actionable bool) {
			alerts = append(alerts, map[string]any{"type": typ, "severity": sev,
				"title": title, "detail": detail, "route": route,
				"ref_id": refID, "actionable": actionable})
		}
		shownOut, shownLow := 0, 0
		for _, m := range store.Materials {
			if m.Inactive {
				continue
			}
			res := reserved(m.ID)
			avail := round(m.Stock - res)
			switch {
			case m.Stock <= 0:
				counts["stock_out"]++
				if shownOut < 50 {
					shownOut++
					add("stock_out", "bad", "Stok habis: "+m.Name,
						fmt.Sprintf("%s · sisa %s %s, dipesan %s %s", m.Code,
							fmtNum(m.Stock), m.Unit, fmtNum(res), m.Unit),
						"sparepart", m.ID, u.Role == "sparepart")
				}
			case avail <= lowStockThreshold:
				counts["stock_low"]++
				if shownLow < 50 {
					shownLow++
					add("stock_low", "warn", "Stok menipis: "+m.Name,
						fmt.Sprintf("%s · tersedia %s %s (stok %s, dipesan %s)",
							m.Code, fmtNum(avail), m.Unit, fmtNum(m.Stock), fmtNum(res)),
						"sparepart", m.ID, u.Role == "sparepart")
				}
			}
		}
		shownPending := 0
		for _, is := range store.Issues {
			if is.Status != "PENDING" {
				continue
			}
			own := is.RequestedBy == u.Email
			canProcess := (u.Role == "sparepart" || u.Role == "admin") && !own
			if own {
				counts["pending_own"]++
			}
			if canProcess {
				counts["pending_actionable"]++
			}
			if (canProcess || own) && shownPending < 20 {
				shownPending++
				title := "Good Issue menunggu persetujuan: " + is.Material
				if own {
					title = "Permintaan Anda menunggu persetujuan: " + is.Material
				}
				add("pending_issue", "wait", title,
					fmt.Sprintf("%s · %s · oleh %s", fmtNum(is.Qty), fmtRp(is.Amount), is.RequestedBy),
					"sparepart", is.ID, canProcess)
			}
		}
		seenMeter := map[int]bool{}
		suspectFrom := ""
		if t, err := time.Parse("2006-01-02", today); err == nil {
			suspectFrom = t.AddDate(0, 0, -6).Format("2006-01-02")
		}
		for _, rd := range store.Readings {
			if rd.Date == today {
				seenMeter[rd.MeterID] = true
			}
			if rd.Status == "SUSPECT" && suspectFrom != "" && rd.Date >= suspectFrom {
				counts["suspect"]++
				add("suspect", "warn", "Pemakaian perlu dicek: "+rd.Meter,
					fmt.Sprintf("%s · pemakaian %s %s, jauh di atas rata-rata",
						rd.Date, fmtNum(rd.Usage), rd.Unit),
					"utility", rd.ID, u.Role == "admin" || u.Role == "operator")
			}
		}
		for _, m := range meters {
			if !seenMeter[m.ID] {
				counts["meter_missing"]++
				add("meter_missing", "warn", "Meter belum diisi hari ini: "+m.Name,
					"Belum ada isian "+today, "utility", m.ID,
					u.Role == "admin" || u.Role == "operator")
			}
		}
		pocToday := false
		for _, p := range store.POCs {
			if p.Date == today {
				pocToday = true
			}
		}
		if !pocToday {
			counts["poc_missing"] = 1
			add("poc_missing", "warn", "POC belum diisi hari ini",
				"Hasil produksi "+today+" belum tercatat", "poc", 0,
				u.Role == "admin" || u.Role == "operator")
		}
		shownCal := 0
		for _, cs := range store.CalSched {
			if cs.Period != month {
				continue
			}
			counts["calibration_this_month"]++
			if shownCal < 50 {
				shownCal++
				add("calibration", "wait", "Kalibrasi bulan ini: "+cs.Name,
					fmt.Sprintf("%s · %s · %s", cs.Code, cs.Location, cs.Status),
					"kalibrasi", cs.ID, false)
			}
		}
		counts["total_actionable"] = counts["pending_actionable"] +
			counts["meter_missing"] + counts["poc_missing"]
		if u.Role == "sparepart" {
			counts["total_actionable"] += counts["stock_out"] + counts["stock_low"]
		}
		writeJSON(w, 200, map[string]any{"date": today, "month": month,
			"role": u.Role, "counts": counts, "alerts": alerts})
	})
```

Catatan: `total_actionable` sengaja hanya menghitung yang bisa ditindak
role itu hari ini (badge tidak boleh berisik untuk hal yang bukan tugasnya);
kalibrasi & stok untuk non-sparepart bersifat informasi.

### 3.2 Pencarian global

Sudah bisa client-side: materials (kode/nama), issues
(material/alasan/job_ref), utility (meter/tanggal), POC (tanggal),
tools & jadwal kalibrasi — semuanya sudah ada di `DATA.*` sesudah
`loadAll()`, pencarian instan tanpa request. Pencarian per layar existing
(`uSearch`, `sSearch`, `auditSearch`) membuktikan polanya. Yang **tidak**
ada di client untuk non-admin: users & audit (memang admin saja — pencarian
global tidak boleh membocorkannya).

Endpoint server hanya perlu bila riwayat tumbuh besar (unduhan penuh
`GET /api/utility` + `/api/sparepart/issue` tanpa pagination adalah utang
yang sama) atau UI ingin mencari sebelum `loadAll()` selesai.
`GET /api/search?q=...&limit=30`: login saja; `q` minimal 2 karakter;
hasil terkelompok datar dengan `route` untuk navigasi; users/audit hanya
bila role admin, tanpa `pass_hash` dan tanpa isi `before/after` audit;
pencocokan substring case-insensitive biasa (tanpa regex dari user).

```go
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		if len(q) < 2 {
			errJSON(w, 400, "kata pencarian minimal 2 karakter")
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 50 {
			limit = 30
		}
		match := func(fields ...string) bool {
			for _, f := range fields {
				if strings.Contains(strings.ToLower(f), q) {
					return true
				}
			}
			return false
		}
		mu.Lock()
		defer mu.Unlock()
		results := []map[string]any{}
		add := func(typ string, id int, title, subtitle, route string) {
			if len(results) < limit {
				results = append(results, map[string]any{"type": typ, "id": id,
					"title": title, "subtitle": subtitle, "route": route})
			}
		}
		for _, m := range store.Materials {
			if match(m.Code, m.Name) {
				add("material", m.ID, m.Name,
					fmt.Sprintf("%s · stok %s %s · %s", m.Code,
						fmtNum(m.Stock), m.Unit, fmtRp(m.LastPrice)), "sparepart")
			}
		}
		for _, is := range store.Issues {
			if match(is.Material, is.Reason, is.JobRef, is.RequestedBy) {
				add("issue", is.ID, is.Material,
					fmt.Sprintf("%s · %s · %s · %s", is.Date, is.Status,
						fmtRp(is.Amount), is.JobRef), "sparepart")
			}
		}
		for _, si := range store.StockIns {
			if match(si.Material, si.Code, si.Reference, si.Note, si.CreatedBy) {
				add("stock_in", si.ID, "Barang masuk: "+si.Material,
					fmt.Sprintf("%s · %s %s · %s", si.Date, fmtNum(si.Qty),
						si.Unit, fmtRp(si.Amount)), "sparepart")
			}
		}
		for _, t := range store.Tools {
			if match(t.Code, t.Name, t.Location) {
				add("tool", t.ID, t.Name, t.Code+" · "+t.Location, "kalibrasi")
			}
		}
		for _, cs := range store.CalSched {
			if match(cs.Code, cs.Name, cs.Period) {
				add("calibration", cs.ID, cs.Name,
					cs.Code+" · "+cs.Period+" · "+cs.Status, "kalibrasi")
			}
		}
		for _, rd := range store.Readings {
			if match(rd.Meter, rd.Date, rd.Status) {
				add("reading", rd.ID, rd.Meter,
					fmt.Sprintf("%s · pemakaian %s %s · %s", rd.Date,
						fmtNum(rd.Usage), rd.Unit, rd.Status), "utility")
			}
		}
		if u.Role == "admin" {
			for _, a := range store.Users {
				if match(a.Username, a.Name, a.Role) {
					add("user", 0, a.Name,
						a.Username+" · "+roleLabel(a.Role), "pengguna")
				}
			}
			for i := len(store.Audit) - 1; i >= 0; i-- {
				e := store.Audit[i]
				if match(e.Action, e.Entity, e.Actor) {
					add("audit", e.ID, e.Action,
						e.At+" · "+e.Entity+" · oleh "+e.Actor, "audit")
				}
			}
		}
		writeJSON(w, 200, map[string]any{"query": q, "results": results})
	})
```

### 3.3 Ringkasan budget sparepart — jujur: budget belum ditetapkan

Fakta existing, bukan asumsi:

- Tidak ada field budget di mana pun: `Config` (`main.go:45`) hanya
  `meter_initial`; `Material` tidak punya budget; UI Beranda punya
  `var budgetHtml=''` yang selalu kosong (`main.go:1511`).
- Karena itu UI **tidak boleh** menampilkan persen budget terpakai, sisa
  budget, atau progress bar budget. Tampilkan persis: **"Budget sparepart
  belum ditetapkan"** + angka nyata di bawah ini. Mengarang budget dari
  total disetujui adalah kebohongan data.
- Angka nyata yang bisa dihitung hari ini dari materials+issues (+stock-in
  baru): nominal & jumlah Good Issue menunggu; nominal Good Issue
  `APPROVED` bertanggal bulan berjalan; nilai stok
  `Σ stock × last_price` (dengan catatan material berharga 0 membuat nilai
  ini **di bawah** nilai sebenarnya — tampilkan jumlah material tanpa
  harga); jumlah material habis/menipis; nilai barang masuk bulan berjalan.
- Label bulan harus jujur: `Issue` tidak menyimpan tanggal persetujuan
  terpisah (hanya `date` permintaan/impor + `approved_by` tanpa waktu),
  jadi "disetujui bulan ini" sebenarnya "Good Issue **bertanggal** bulan
  ini yang statusnya APPROVED", termasuk riwayat impor ORS. Pakai label
  itu, atau tambahkan `approved_at` aditif di masa depan (§5).

`GET /api/sparepart/summary?month=YYYY-MM` (default bulan berjalan WITA),
login saja — konsisten dengan kartu biaya Beranda existing yang tampil
untuk semua role dan dengan `GET /api/sparepart/issue` yang memang
login saja (§1.3.1; mengetatkan hanya endpoint ini tidak menambah keamanan
karena data mentahnya tetap bisa dibaca role mana pun):

```go
	mux.HandleFunc("/api/sparepart/summary", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		month := strings.TrimSpace(r.URL.Query().Get("month"))
		if month == "" {
			month = todayWITA()[:7]
		}
		if start, _, _ := monthRange(month); start == "" {
			errJSON(w, 400, "bulan tidak valid, gunakan format YYYY-MM")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		var pendingCount, approvedMonthCount, stockInMonthCount int
		var pendingAmount, approvedMonthAmount, approvedAllAmount float64
		var stockInMonthAmount, stockValue float64
		for _, is := range store.Issues {
			switch {
			case is.Status == "PENDING":
				pendingCount++
				pendingAmount += is.Amount
			case is.Status == "APPROVED":
				approvedAllAmount += is.Amount
				if strings.HasPrefix(is.Date, month) {
					approvedMonthCount++
					approvedMonthAmount += is.Amount
				}
			}
		}
		for _, si := range store.StockIns {
			if strings.HasPrefix(si.Date, month) {
				stockInMonthCount++
				stockInMonthAmount += si.Amount
			}
		}
		active, inactive, out, low, noPrice := 0, 0, 0, 0, 0
		for _, m := range store.Materials {
			if m.Inactive {
				inactive++
				continue
			}
			active++
			stockValue += m.Stock * m.LastPrice
			if m.LastPrice <= 0 {
				noPrice++
			}
			if m.Stock <= 0 {
				out++
			} else if round(m.Stock-reserved(m.ID)) <= 5 {
				low++
			}
		}
		writeJSON(w, 200, map[string]any{
			"month": month,
			// Budget memang belum ditetapkan owner; null, bukan 0,
			// agar UI tidak menampilkan persen/sisa karangan.
			"budget": nil, "budget_status": "belum_ditetapkan",
			"pending_count": pendingCount, "pending_amount": round(pendingAmount),
			"approved_month_count": approvedMonthCount,
			"approved_month_amount": round(approvedMonthAmount),
			"approved_all_amount":   round(approvedAllAmount),
			"stock_in_month_count":  stockInMonthCount,
			"stock_in_month_amount": round(stockInMonthAmount),
			"stock_value":           round(stockValue),
			"materials_active": active, "materials_inactive": inactive,
			"stock_out_count": out, "stock_low_count": low,
			"materials_without_price": noPrice,
		})
	})
```

Bila owner kelak menetapkan budget: tambahkan aditif
`Config.SparepartBudgetMonthly *float64 json:"sparepart_budget_monthly,omitempty"`
+ endpoint admin `PUT /api/config/sparepart-budget` dengan audit, lalu
`budget` di respons ini terisi angka dan UI boleh menampilkan persen.
Sampai itu terjadi, `null` adalah jawaban yang benar (§5).

### 3.4 Utility per periode hari / minggu / bulan

Existing: hari = `GET /api/report/daily?date=` (`main.go:4305`) +
`buildReport("daily")`; bulan = `GET /api/report/monthly?month=`
(`main.go:3620`) dengan `aggregate()` (`main.go:2959`) + tren harian;
export hanya daily/monthly (`main.go:3636`). **Minggu tidak ada** di
backend; client-side bisa dihitung dari `GET /api/utility` (tren 7 hari
existing adalah contohnya), tetapi definisi "minggu" harus dipilih dan
ditulis eksplisit agar UI, laporan, dan owner membicarakan hal yang sama:

> **Definisi usulan: minggu kalender Senin–Minggu** yang memuat tanggal
> acuan. Alternatif "7 hari terakhir" adalah metrik berbeda; jangan
> mencampur labelnya. Keputusan akhir owner (§5).

`GET /api/utility/summary?period=day|week|month&date=YYYY-MM-DD`
(`month=YYYY-MM` untuk period=month; `date` default hari ini WITA),
login saja mengikuti pola report existing. Memakai ulang `aggregate()`
dan semantik tampilan laporan bulanan persis: `usage` adalah pemakaian
satuan tampil (`usage × multiply`, WBP/LWBP ×1000 kWh), gas tetap kg +
`usage_mmbtu`, `cost_known=false` bila ada reading tanpa biaya,
`delta_pct` terhadap periode sebelumnya yang setara (hari kemarin /
minggu lalu / bulan lalu). `series` per hari untuk grafik. Cross-check
wajib saat uji: total `period=month` harus sama dengan
`GET /api/report/monthly` bulan yang sama (§4).

```go
	mux.HandleFunc("/api/utility/summary", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		q := r.URL.Query()
		period := strings.ToLower(strings.TrimSpace(q.Get("period")))
		if period == "" {
			period = "day"
		}
		date := strings.TrimSpace(q.Get("date"))
		if date == "" {
			date = todayWITA()
		}
		var start, end, prevStart, prevEnd string
		switch period {
		case "day":
			if e := checkDate(date); e != "" {
				errJSON(w, 400, e)
				return
			}
			t, _ := time.Parse("2006-01-02", date)
			start, end = date, date
			prevStart = t.AddDate(0, 0, -1).Format("2006-01-02")
			prevEnd = prevStart
		case "week": // minggu kalender Senin-Minggu yang memuat date
			if e := checkDate(date); e != "" {
				errJSON(w, 400, e)
				return
			}
			t, _ := time.Parse("2006-01-02", date)
			monday := t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7))
			start = monday.Format("2006-01-02")
			end = monday.AddDate(0, 0, 6).Format("2006-01-02")
			prevStart = monday.AddDate(0, 0, -7).Format("2006-01-02")
			prevEnd = monday.AddDate(0, 0, -1).Format("2006-01-02")
		case "month":
			month := strings.TrimSpace(q.Get("month"))
			if month == "" {
				month = date[:7]
			}
			var prev string
			start, end, prev = monthRange(month)
			if start == "" {
				errJSON(w, 400, "bulan tidak valid, gunakan format YYYY-MM")
				return
			}
			prevStart, prevEnd, _ = monthRange(prev)
		default:
			errJSON(w, 400, "period harus day, week, atau month")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		perMeter := []map[string]any{}
		total, prevTotal := 0.0, 0.0
		for _, a := range aggregate(start, end, prevStart, prevEnd) {
			var delta *float64
			if a.PrevCost > 0 {
				d := round((a.Cost - a.PrevCost) / a.PrevCost * 100)
				delta = &d
			}
			perMeter = append(perMeter, map[string]any{
				"meter_id": a.Meter.ID, "name": a.Meter.Name, "unit": a.Meter.Unit,
				"usage": round(a.Usage * multOf(a.Meter, nil)),
				"usage_kg": round(a.UsageKg), "usage_mmbtu": round(a.UsageMmbtu),
				"days": a.Days, "cost": round(a.Cost), "cost_known": a.CostKnown,
				"prev_cost": round(a.PrevCost), "delta_pct": delta})
			total += a.Cost
			prevTotal += a.PrevCost
		}
		series := []map[string]any{}
		for d := start; d <= end; {
			cost := 0.0
			usageByMeter := map[string]float64{}
			for _, rd := range store.Readings {
				if rd.Date != d {
					continue
				}
				cost += costVal(rd)
				if m := meterByID(rd.MeterID); m != nil {
					usageByMeter[strconv.Itoa(rd.MeterID)] =
						round(usageByMeter[strconv.Itoa(rd.MeterID)] + rd.Usage*multOf(*m, &rd))
				}
			}
			series = append(series, map[string]any{"date": d,
				"cost": round(cost), "usage_by_meter": usageByMeter})
			t, _ := time.Parse("2006-01-02", d)
			d = t.AddDate(0, 0, 1).Format("2006-01-02")
		}
		pocTotal, pocDays := 0, 0
		for _, p := range store.POCs {
			if p.Date >= start && p.Date <= end {
				pocTotal += p.PCS
				pocDays++
			}
		}
		spApproved := 0.0
		for _, is := range store.Issues {
			if is.Date >= start && is.Date <= end && is.Status == "APPROVED" {
				spApproved += is.Amount
			}
		}
		resp := map[string]any{"period": period, "start": start, "end": end,
			"prev_start": prevStart, "prev_end": prevEnd, "meters": perMeter,
			"series": series, "total_utility_cost": round(total),
			"prev_total_utility_cost": round(prevTotal),
			"poc_total_pcs": pocTotal, "poc_days": pocDays,
			"sparepart_approved_cost": round(spApproved)}
		if prevTotal > 0 {
			resp["delta_pct"] = round((total - prevTotal) / prevTotal * 100)
		}
		writeJSON(w, 200, resp)
	})
```

Catatan minggu berjalan: `end` bisa tanggal masa depan (Minggu ini belum
tiba) — `series` hari masa depan bernilai 0 dan `days` per meter
menunjukkan hari tercatat sebenarnya; UI wajib membedakan "belum terjadi /
belum diisi" dari "pemakaian 0" memakai `days` + tanggal hari ini, bukan
menampilkan nol sebagai fakta.


---

## 4. Risiko regresi + cara uji

### 4.1 Risiko regresi (urut dari yang paling mungkin menggigit)

| # | Risiko | Mekanisme | Mitigasi |
|---|---|---|---|
| R1 | Handler stock-in terdaftar dua kali → panic saat start, aplikasi mati total | Integrator menempel §2.4 tanpa menghapus handler paralel `main.go:4124` | Tempel = **ganti**, bukan tambah. Uji start sebelum deploy (§4.2 langkah 1). |
| R2 | UI menampilkan form Barang Masuk ke admin/operator lalu 403 membingungkan, atau sebaliknya menyembunyikan dari sparepart | UI menebak role dari label, bukan kode role | UI memakai `role` kode dari `/api/me`/login (`sparepart`), bukan `role_label`. Uji matriks role di UI + API. |
| R3 | Harga terakhir terhapus / nominal Good Issue berikutnya salah | `price:0` dari form kosong (implementasi paralel) | Koreksi §2.3.1 sudah di kode §2.4; UI tidak mengirim `price` bila kosong (bukan 0). |
| R4 | Stok dobel karena double-tap/retry | Tidak ada idempotency existing | `client_request_id` §2.4; UI membuat UUID sekali per form dan menonaktifkan tombol saat kirim (`busy()` existing). |
| R5 | Data/backup lama tidak terbaca setelah field baru | Field baru tanpa `omitempty`, atau restore backup pra-stock-in | Semua field baru `omitempty`; `StockIns` sendiri `omitempty`. Uji restore backup lama (§4.2). |
| R6 | Beranda role lain pecah karena GET existing diketatkan "demi keamanan" | `loadAll()` semua role bergantung pada GET login-saja (§1.3.1) | Transformasi ini **tidak** mengetatkan GET existing. Tolak perubahan itu di review. |
| R7 | Alert/pencarian/summary membocorkan data admin | Search mengembalikan users/audit ke non-admin; summary dianggap rahasia padahal issue GET terbuka | Search: users/audit hanya admin, tanpa `pass_hash`/`before`/`after`. Summary konsisten dengan keterbukaan existing dan dicatat apa adanya. |
| R8 | Angka minggu/bulan tidak cocok dengan laporan existing → owner kehilangan percaya | Definisi minggu atau semantik `usage×multiply` berbeda dari `buildReport` | `aggregate()` + `multOf` yang sama; cross-check total bulan vs `report/monthly` wajib (§4.2). Label minggu = Senin–Minggu eksplisit. |
| R9 | Budget karangan tampil di UI | UI menghitung persen dari angka apa pun yang tersedia | API mengembalikan `budget:null, budget_status:"belum_ditetapkan"`; UI menampilkan teks itu, tanpa progress bar. |
| R10 | Rollback gagal / stok berubah tapi record tidak tersimpan (atau sebaliknya) | Mutasi tanpa snapshot, atau memakai pointer material sesudah rollback | Pola `snapshot()` → mutasi → `audit()` → `persistOrRollback()` dalam satu kunci `mu`; sesudah persist gagal handler langsung return. Uji simulasi gagal simpan (§4.2). |
| R11 | Deadlock kunci global | Handler baru memanggil `auth()` (mengambil `mu`) sambil memegang `mu`, atau decode di dalam kunci | Urutan tetap: `method → auth → requireRole → decode → mu.Lock`. `reserved()`/`aggregate()`/`meterByID()` tidak mengambil kunci — aman dipanggil di dalam kunci, jangan dibalik. |
| R12 | Payload riwayat/pencarian tumbuh tanpa batas | GET stock-in/search/alerts tanpa cap | Cap di kode §2.4/§3 (limit, per-jenis, counts tetap eksak). Utang lama GET utility/issue penuh tidak diperparah di sini. |

### 4.2 Cara uji (staging, data salinan — jangan di data produksi)

Persiapan: jalankan binary hasil build dengan `ESS_DATA` menunjuk file
salinan/staging terpisah dan port lain. Buat tiga user uji lewat
Administrator: satu `admin`, satu `operator`, satu `sparepart`, plus satu
material aktif satuan Pcs, satu material aktif satuan non-Pcs (mis. Liter),
satu material `inactive`. Semua uji di bawah memakai token masing-masing.

1. **Build & start:** `go vet ./...` dan `go build` bersih; server start
   tanpa panic (menangkap R1); `GET /api/health` 200.
2. **Matriks otorisasi stock-in:** POST tanpa token → 401; token admin →
   403; token operator → 403; token sparepart → 201 dan stok bertambah
   tepat sebesar qty. GET riwayat: sparepart 200, admin/operator 403
   (kecuali owner memutuskan lain, §2.2). Ulangi matriks yang sama untuk
   endpoint §3 yang ditempel (login saja: ketiga role 200, tanpa token 401)
   dan pastikan endpoint lama tidak berubah: operator POST utility 201,
   sparepart POST utility 403, operator buat issue 201, sparepart approve
   issue orang lain 200, approve milik sendiri 403, admin import 200,
   operator import 403.
3. **Validasi stock-in:** qty 0/negatif/>1.000.000 → 400; qty pecahan untuk
   Pcs → 400, untuk Liter → 201; `material_id` tidak ada → 400, tidak
   ditemukan → 404; material inactive → 400; `price` negatif/0 → 400 dan
   `last_price` **tidak berubah**; tanpa `price` → `last_price` tetap,
   `price_source:"harga_terakhir"`; dengan `price` → `last_price` berubah,
   `price_source:"input"`, `amount=qty×price`; tanggal masa depan → 400;
   note >300 char → 400. Setiap penolakan: stok & riwayat tidak berubah.
4. **Idempotency:** kirim POST yang sama dua kali dengan
   `client_request_id` sama → respons kedua 200, id record sama, stok hanya
   bertambah sekali. ID sama qty berbeda → 409, stok tidak berubah.
5. **Audit & persist:** sesudah stock-in sukses, `GET /api/audit` (admin)
   memuat aksi `stock_in` dengan aktor sparepart, before stok lama, after
   record lengkap. Restart server → stok & riwayat tetap. Simulasi gagal
   simpan (arahkan `ESS_DATA` ke direktori read-only pada salinan staging,
   atau buat file data tidak bisa ditulis) → POST stock-in 500 dan stok di
   `GET /api/materials` tidak berubah (rollback R10).
6. **Kompatibilitas data lama:** restore backup yang dibuat **sebelum**
   stock-in ada → 200, aplikasi jalan, `GET /api/sparepart/stock-in` 200
   `[]`. Backup sesudah stock-in memuat `stock_ins` dan restore
   mengembalikannya.
7. **Alerts:** siapkan fixture — 1 material stok 0, 1 material tersedia
   ≤5 sesudah dikurangi PENDING, 1 issue PENDING milik operator, meter
   hari ini belum lengkap, jadwal kalibrasi periode bulan berjalan.
   `GET /api/alerts` sebagai sparepart: counts cocok hitungan manual,
   issue operator terhitung `pending_actionable`; sebagai operator:
   issue itu `pending_own`, bukan actionable; sebagai admin: meter belum
   diisi actionable, stok bukan. Tanggal respons = hari ini WITA walau
   zona perangkat uji diubah.
8. **Search:** `q` 1 karakter → 400; cari kode material, job_ref issue,
   nama alat → hasil + `route` benar; sebagai operator cari username admin
   → tidak ada hasil user/audit; sebagai admin → ada, tanpa `pass_hash`.
9. **Summary sparepart:** `budget` null & `budget_status`
   `"belum_ditetapkan"`; pending/approved bulan/stock-in bulan cocok
   hitungan manual dari fixture; material `last_price` 0 terhitung di
   `materials_without_price`; `month` tidak valid → 400.
10. **Utility summary:** `period=month` bulan berjalan → 
    `total_utility_cost` dan per-meter `cost` **sama persis** dengan
    `GET /api/report/monthly` bulan sama; `period=day` hari ini cocok
    `report/daily`; `period=week` dengan tanggal acuan Minggu dan Senin
    berikutnya menghasilkan rentang Senin–Minggu yang benar dan tidak
    tumpang tindih; `period` ngawur → 400; gas tampil kg + Mmbtu,
    WBP/LWBP tampil kWh (×1000), bukan angka rantai mentah.
11. **Smoke UI 390px** (gate owner): login tiap role; form Barang Masuk
    hanya muncul untuk sparepart; submit menampilkan stok sebelum→sesudah;
    badge alert cocok counts API; layar budget menampilkan "belum
    ditetapkan" tanpa persen; pencarian global menavigasi ke layar benar.
    Screenshot dilihat integrator/Luna sendiri sebelum dinyatakan selesai.

Tidak ada uji di atas yang boleh dijalankan terhadap data produksi atau
dengan akun Administrator asli owner; user uji di staging saja.

---

## 5. Keputusan terbuka untuk owner (jangan diputuskan diam-diam oleh tim)

1. **GET riwayat barang masuk untuk Administrator?** Spec mengikuti tafsir
   terketat (sparepart saja). Mengizinkan admin *membaca* tidak melanggar
   rule POST, tetapi mengubah siapa melihat riwayat. (§2.2)
2. **Master material baru oleh Admin Sparepart?** Saat ini hanya
   Administrator via import; barang datang yang belum ada di master
   menghentikan alur sparepart. Perlu endpoint baru + aturan siapa boleh
   membuat/mengubah master bila owner menginginkan. (§2.2)
3. **Reaktivasi material nonaktif** — belum ada jalurnya sama sekali.
   (§2.2)
4. **`min_stock` per material** menggantikan ambang menipis seragam `5`,
   termasuk siapa yang menetapkan (sparepart/admin) dan nilai awalnya.
   Sampai ditetapkan, label alert harus menyebut ambang apa adanya. (§3.1)
5. **Budget sparepart**: nominal, periode (bulanan?), dan siapa menetapkan.
   Sampai ada, API mengembalikan `null` dan UI berkata belum ditetapkan.
   (§3.3)
6. **Definisi minggu** utility: Senin–Minggu (usulan spec) vs 7 hari
   terakhir. (§3.4)
7. **`approved_at` pada Good Issue** agar "disetujui bulan ini" berarti
   tanggal persetujuan sungguhan, bukan tanggal permintaan/impor. (§3.3)
8. **Pengetatan baca lintas-role** (§1.3.1) dan **penolakan issue material
   nonaktif** (§1.3.4): keduanya mengubah perilaku existing, perlu
   persetujuan eksplisit dan redesign UI terkait — bukan bagian transformasi
   ini.

## 6. Ringkasan untuk integrator

- Wajib: ganti handler+tipe stock-in dengan §2.4 (rule sparepart-only
  dipertahankan, 8 koreksi §2.3 masuk), uji §4.2 langkah 1–6 + 11.
- Direkomendasikan aditif: `/api/alerts` (§3.1), `/api/sparepart/summary`
  (§3.3), `/api/utility/summary` (§3.4). Opsional: `/api/search` (§3.2)
  bila UI tidak cukup dengan pencarian client-side.
- Dilarang tanpa keputusan owner §5: melonggarkan stock-in ke admin,
  mengetatkan GET existing, menampilkan budget/persen karangan, alert
  "lewat batas" dari `LIMITS` yang belum ditetapkan.
- Kontrak existing tidak berubah: tidak ada endpoint/field lama yang
  dihapus, diganti nama, atau diubah maknanya.
