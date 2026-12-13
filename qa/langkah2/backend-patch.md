# Backend ESS Langkah 2 — patch siap tempel

Pemilik file bersama: integrator frontend (`work-main.go`/`main.go` TIDAK diedit
agen backend). Dokumen ini + `langkah2-backend.go.txt` (kode Go lengkap, sama
persis dengan blok kode di §7) + `langkah2_test.go.txt` (test) adalah hasil
backend. Cara pasang: kerjakan suntingan kecil A–K di §6, tempel blok §7 di
akhir file, jalankan `gofmt -w`, `go vet ./...`, lalu test §8.

Basis yang dibaca: `work-main.go` (Material:147, Issue, StockIn, import
`importHandler`/`importFingerprint`/`importResponse`, `requireRole`,
`snapshot`/`persistOrRollback`, `audit`, `viewMaterial`, `notificationItems`,
overview, handler issue/stock-in/approve, `registerBackend`, `main`).

## 1. Keputusan data (yang paling penting)

- **`buffer_stock`**: field baru `*float64 json:"buffer_stock"` di `Material`.
  `null` = belum ditetapkan. Server tidak pernah mengisi angka buffer tebakan;
  hanya manusia lewat impor stok, impor material (kolom `buffer`), atau
  `POST /api/materials/{id}/buffer`.
- **`active` default true TANPA field simpan baru.** Data lama sudah punya
  `Inactive bool` (default `false` = aktif, dipakai import master, issue,
  stock-in, overview, notifikasi). Menambah `Active bool` tersimpan akan
  membuat dua sumber kebenaran dan zero-value `false` berarti semua material
  lama tiba-tiba nonaktif. Jadi `active` adalah field API turunan
  `!Inactive` di `materialView`, selalu terkirim `true/false`. `inactive`
  lama tetap terkirim (kompatibel mundur).
- **Movement class dihitung server, tidak disimpan** (selalu segar dari
  riwayat). Aturan eksplisit, urutan menang dari atas:
  1. `critical` — `buffer_stock` ditetapkan **dan** stok sudah ditetapkan
     (`stock_set`) **dan** stok tersedia (`stock − dipesan PENDING`)
     `<= buffer_stock`. Buffer belum ditetapkan ⇒ tidak pernah `critical`
     dari tebakan; stok belum ditetapkan ⇒ tidak `critical` (lihat
     `buffer_status:"stok_belum_ditetapkan"`).
  2. `fast` — pemakaian **APPROVED** `>= 4` kali dalam 90 hari kalender
     terakhir inklusif `[hariIni−89, hariIni]` WITA (konstanta
     `movementFastMinCount90=4`, ambang klasifikasi — bukan angka buffer;
     owner boleh mengubahnya). PENDING/REJECTED tidak dihitung: belum/tidak
     pernah keluar gudang.
  3. `slow` — selain itu, termasuk 0 kali (bedakan lewat `usage_count_90`,
     `usage_qty_90`, `last_used_90` yang ikut terkirim).
- Field view baru (aditif): `active`, `movement_class`, `usage_count_90`,
  `usage_qty_90`, `last_used_90` (null bila tidak ada), `buffer_status`
  (`belum_ditetapkan|stok_belum_ditetapkan|di_bawah_buffer|aman`).
- Notifikasi stok menipis + hitungan `materials_low_stock` overview:
  memakai buffer bila ditetapkan; bila belum, ambang lama `<=5` dipertahankan
  agar tidak ada regresi perilaku (bukan buffer karangan — tidak disimpan,
  tidak ditampilkan sebagai buffer).

## 2. Kontrak endpoint

Semua endpoint: autentikasi Bearer existing, error bentuk existing
`{"error": "..."}` (+`code` aditif untuk konflik), mutasi
snapshot→audit→`persistOrRollback`.

### `POST /api/materials/{id}/active` — Admin Sparepart + Administrator
Body `{"active": false, "reason": "opsional, maks 300"}`. `active` wajib
(pointer: hilang ⇒ 400, bukan dianggap false). Idempoten: status sama ⇒
`200 {"material": {...view}, "changed": false, "pending_issues": n}` tanpa
audit baru. Berubah ⇒ audit `ubah_status_material` sebelum/sesudah.
Nonaktif dengan permintaan PENDING tetap boleh; respons membawa
`pending_issues` sebagai peringatan, dan persetujuan permintaan itu sesudahnya
ditolak `409 MATERIAL_NONAKTIF` (tolak/batal tetap boleh).
Material nonaktif: hilang dari `GET /api/materials` (daftar + autocomplete
yang membaca daftar itu), ditolak di pemakaian baru dan barang masuk
(`409 MATERIAL_NONAKTIF`, sebelumnya 400 tanpa code), riwayat
issues/stock-in/monitoring tetap tampil (`active:false`).

### `GET /api/materials` (suntingan D)
Default hanya aktif. `?include_inactive=1` hanya `sparepart`/`admin`
(peran lain 403) untuk layar kelola/aktifkan kembali.

### `POST /api/materials/{id}/buffer` — Admin Sparepart + Administrator
Setter tunggal (impor untuk massal): `{"buffer_stock": 10|null, "reason":
"wajib min 5"}`. Field hilang ⇒ 400 (ambigu); `null` eksplisit = hapus buffer.
Pcs harus bulat, rentang 0–10.000.000. Idempoten `changed:false`. Audit
`atur_buffer_material`.

### `POST /api/stock/import` (+ `/preview`, `?preview=1`) — Admin Sparepart + Administrator
Body CSV mentah (XLSX juga diterima parser existing), maks 10 MB / 20.000
baris. Judul kolom `kode,stok,buffer,harga` (+`alasan` opsional; alias Inggris
`code,stock,buffer_stock,last_price` diterima). Semantik sel:
- `stok` kosong = tidak diubah; terisi = **stok akhir absolut hasil opname**
  (bukan tambah) ⇒ impor ulang berkas sama idempoten.
- `buffer` kosong = tidak diubah; `-`/`null`/`kosong` = hapus buffer;
  angka = tetapkan.
- `harga` kosong = tidak diubah; `<= Rp1` ditolak (aturan `priceValid`
  existing), maks Rp1 miliar.
- Minimal satu dari stok/buffer/harga terisi; Pcs bulat; stok/buffer
  0–10.000.000; angka format Indonesia (`parseNumID` existing).
Laporan per baris bentuk existing persis (`results[]` + `diterima/duplikat/
ditolak`): `sukses`=Siap, `dilewati`=Duplikat (kode berulang di berkas —
baris pertama dipakai; atau nilai sudah sama persis), `gagal`=Ditolak (kode
tidak dikenal — impor stok **tidak** membuat material baru; material
nonaktif; angka tidak valid; alasan hilang), masing-masing dengan
`before`/`after` `{code,stock,stock_set,buffer_stock,last_price,price_set,
active}`. Alasan wajib untuk baris yang benar-benar berubah: header
`X-Import-Reason` / `?reason=` / kolom `alasan` (pola H5 existing).
Dry-run = mesin validasi yang sama, snapshot dipulihkan, tanpa audit.
Konfirmasi **wajib** `X-Preview-Token` dari pratinjau (lebih ketat dari
impor existing yang membolehkan kosong, karena stok ditimpa absolut):
tanpa token `409 PRATINJAU_WAJIB`, token basi `409 PRATINJAU_KEDALUWARSA`.
Token mengikat isi berkas + keadaan material (`importFingerprint("stock")`,
suntingan E). Audit per baris berubah `impor_stok` sebelum/sesudah + audit
ringkasan `import_stock` dari `importResponse` existing.

### `GET /api/monitoring?days=30|90|365&limit=1..100` — admin/sparepart/management/spv/shiftleader
Operator ditolak 403 (agregat pemakaian lintas orang; pola overview existing).
Respons: `{date,days,from,to,sparepart_top,calibration,utility_trend,
prev_from,prev_to}`.
- `sparepart_top`: material dengan pemakaian APPROVED dalam rentang,
  `{material_id,code,name,unit,active,stock,stock_set,buffer_stock,
  movement_class,count,qty,last_used}` urut count↓ qty↓ code↑, default
  limit 20. Tanpa nilai rupiah (harga tidak bocor ke pemantau).
  `movement_class` selalu basis 90 hari walau rentang peringkat 30/365.
- `calibration`: `{summary,sudah,belum}` dari `calibrationViews()` yang sama
  dengan `GET /api/calibration`; alat nonaktif dikeluarkan dari kedua daftar
  dan dihitung di `summary.alat_nonaktif`. Cakupan = seluruh jadwal tercatat,
  bukan jendela `days` (jadwal kalibrasi memang per periode).
- `utility_trend`: per meter `{meter_id,name,unit,days[{date,usage,cost,
  has_data}],usage_total,cost_total,days_recorded,prev_*,cost_delta_pct}`.
  Hari tanpa data `usage/cost:null, has_data:false` (bukan 0 palsu, pola
  days30 existing); `cost_total` null bila ada hari tercatat tanpa biaya;
  `cost_delta_pct` null bila pembanding kosong/nol. Gas memakai kg
  (`usage_kg`), listrik dikali faktor meter — sama seperti `aggregate()`
  existing. Pembanding = rentang sama panjang tepat sebelumnya.

**Kecukupan data existing (jujur):** kalibrasi sudah/belum sebenarnya sudah
cukup dari `GET /api/calibration` (`computed_status`+`summary`) — endpoint
baru hanya mengelompokkannya. Utility mentah cukup dari `GET /api/utility`,
tetapi tren per meter 30/90/365 + pembanding tidak ada (overview hanya total
biaya gabungan `days30`). Peringkat sparepart sering diganti tidak ada sama
sekali (issues mentah ada, agregasi klien akan beda-beda per layar dan
membocorkan harga). Jadi endpoint gabungan dibenarkan untuk dua agregasi itu;
kalibrasi dipakai ulang, bukan dihitung ulang dengan definisi baru.

## 3. Keamanan (cek per endpoint)

- Otorisasi server di setiap handler (`requireRole`), bukan sembunyi UI:
  active/buffer/import = `sparepart,admin`; monitoring tanpa operator;
  `include_inactive` tanpa peran kelola = 403.
- Validasi batas: id numerik positif, `active` pointer wajib, alasan maks 300,
  angka finite + rentang, Pcs bulat, `days`/`limit` allowlist, berkas
  10 MB/20.000 baris (batas existing), judul kolom wajib ada.
- Token pratinjau mengikat berkas+keadaan material; konfirmasi tanpa token
  ditolak. Tidak ada pembuatan material diam-diam dari impor stok.
- Audit sebelum/sesudah untuk setiap perubahan nyata; pratinjau dan
  pengulangan idempoten tidak menulis audit per baris.
- `auth()` mengunci `mu` sendiri — handler baru memanggil auth **sebelum**
  `mu.Lock()` (pola handler existing), helper berasumsi `mu` dipegang.

## 4. Catatan untuk frontend

- Daftar/autocomplete: cukup pakai `GET /api/materials` default; layar kelola
  material pakai `?include_inactive=1` (hanya tampilkan untuk
  sparepart/admin, server tetap menolak peran lain).
- Label movement: `critical` tampilkan bersama `buffer_status` +
  `available`/`buffer_stock` agar alasannya terbaca; `buffer_stock:null`
  tampilkan "buffer belum ditetapkan", jangan 0.
- Impor stok: alur wajib pratinjau → tampilkan Siap/Duplikat/Ditolak dari
  `results` → konfirmasi berkas yang sama + `X-Preview-Token` +
  `X-Import-Reason`. Tulis di UI bahwa `stok` adalah stok akhir opname.
- Template CSV: `kode,stok,buffer,harga` (harga boleh kosong).

## 5. Pemetaan skill/role → aturan → keputusan → bukti

| Sumber | Aturan spesifik | Keputusan di patch | Bukti |
|---|---|---|---|
| agency-agents Backend Architect (`engineering/engineering-backend-architect.md`) | Data evolution & migration safety: expand-and-contract, backward compatibility, reconciliation/audit | `active` turunan dari `Inactive` existing, bukan field simpan kedua; field baru aditif; audit sebelum/sesudah | §1; smoke: material lama `active:true,buffer_stock:null` |
| agency-agents Backend Architect | API contract governance: standardize error, idempotency semantics | Bentuk respons impor sama persis existing; active/buffer/import idempoten; token pratinjau | Test `TestActiveEndpoint`, `TestStockImport` |
| agency-agents AppSec (`security/security-appsec-engineer.md`) | A01 Broken Access Control: authorization check per resource, bukan hanya autentikasi | `requireRole` di semua handler baru + `include_inactive` 403 + monitoring tanpa operator | Test operator 403 di 3 endpoint |
| agency-agents AppSec | Threat modeling menghasilkan syarat yang bisa diuji | Abuse case jadi test: token hilang, kode tak dikenal, material nonaktif, tanpa alasan, duplikat | `langkah2_test.go.txt` |
| skill security-and-hardening | Validate all external input at boundary; authorization on every request; audit logging (STRIDE repudiation) | Allowlist `days/limit`, rentang angka, Pcs bulat, batas berkas existing, audit per perubahan | §3; handler di §7 |
| skill security-and-hardening | Never trust client-side validation | Sembunyi daftar nonaktif ditegakkan server (GET default + 409 pemakaian), bukan hanya UI | Smoke issue nonaktif 409 |
| skill api-and-interface-design | Prefer addition over modification; consistent error semantics | Field aditif, `inactive` lama dipertahankan, error `{"error"}`+`code` aditif, status 400/403/404/409 konsisten | §2; smoke JSON |
| skill api-and-interface-design | Idempotency: retry aman, payload sama hasil sama | Stok absolut + duplikat terdeteksi; active/buffer `changed:false` tanpa audit ganda | Test impor ulang `diterima:0,duplikat:3` |
| skill api-and-interface-design | Contract first, predictable naming | Kontrak §2 ditulis sebelum kode; nama snake_case mengikuti API existing | §2 vs §7 |

## 6. Suntingan kecil A–K di kode existing

Semua jangkar disebut nama fungsi/struktur agar tahan geseran baris frontend.
Isi persis yang diuji ada di salinan terakit (§8); di bawah bentuk akhirnya.

**A. `type Material`** — tambah sesudah `LastPrice`:
```go
	// Langkah 2: buffer stok minimum. nil = belum ditetapkan (JSON null),
	// tidak pernah diisi tebakan server. active tidak disimpan terpisah:
	// sumber kebenaran tetap Inactive existing (default false = aktif),
	// field API active diturunkan di materialView agar data lama utuh.
	BufferStock *float64 `json:"buffer_stock"`
```

**B. `type materialView` + `viewMaterial`** — ganti jadi:
```go
type materialView struct {
	Material
	PriceStatus   string  `json:"price_status"`
	PriceValid    bool    `json:"price_valid"`
	Reserved      float64 `json:"reserved"`
	Available     float64 `json:"available"`
	CanIssue      bool    `json:"can_issue"`
	Active        bool    `json:"active"` // turunan !Inactive, default true
	MovementClass string  `json:"movement_class"` // fast|slow|critical, dihitung server
	UsageCount90  int     `json:"usage_count_90"`
	UsageQty90    float64 `json:"usage_qty_90"`
	LastUsed90    *string `json:"last_used_90"`
	BufferStatus  string  `json:"buffer_status"`
}

func viewMaterial(m Material) materialView {
	return viewMaterialWith(m, reserved(m.ID), usageStatsByMaterial(90)[m.ID])
}
```

**C. `materialAuditState`** — tambah dua entri map:
```go
		"active": !m.Inactive, "buffer_stock": m.BufferStock}
```
(menggantikan penutup `... "inactive": m.Inactive}`.)

**D. Handler `GET /api/materials`** — ganti isi handler:
```go
	mux.HandleFunc("/api/materials", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		// Langkah 2: default hanya material aktif (daftar + autocomplete).
		// Material nonaktif hanya untuk Admin Sparepart/Administrator yang
		// mengelolanya (mengaktifkan kembali), lewat include_inactive=1.
		includeInactive := r.URL.Query().Get("include_inactive") == "1"
		if includeInactive && u.Role != "sparepart" && u.Role != "admin" {
			errJSON(w, 403, "daftar material nonaktif hanya untuk Admin Sparepart dan Administrator")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, 200, materialViews(includeInactive))
	})
```

**E. `importFingerprint`** — `case "materials":` menjadi
`case "materials", "stock":` (token impor stok mengikat keadaan material).

**F. `importHandler` kasus `materials`** — sebelum `nm := Material{...}`
tambah parse kolom buffer, dan ubah inisialisasi `nm`:
```go
				var bufPtr *float64
				if bs := cell(row, h, "buffer", "buffer_stock", "stok_buffer"); bs != "" {
					bv, berr := parseNumID(bs)
					if berr != nil || bv < 0 || bv > 10000000 {
						add(rn, "gagal", "buffer stok tidak valid, perbaiki berkasnya")
						continue
					}
					bv = round(bv)
					bufPtr = &bv
				}
				nm := Material{ID: store.NextID, Code: code, Name: name, Unit: unit, Stock: stock, LastPrice: price,
					BufferStock: bufPtr,
					Store:       cell(row, h, "store", "store location", "store_location"),
					Inactive:    !parseActiveCell(cell(row, h, "active", "aktif")),
					StockSet:    stockCol != "", PriceSet: price > 1}
```

**G. `notificationItems`** — cabang `stok_menipis`:
```go
		} else if (m.BufferStock != nil && avail <= *m.BufferStock) || (m.BufferStock == nil && avail <= 5) {
			meta := "tersedia " + fmtNum(avail) + " " + satuanTampilGo(m.Unit)
			if m.BufferStock != nil {
				meta += ", buffer " + fmtNum(*m.BufferStock) + " " + satuanTampilGo(m.Unit)
			}
			out = append(out, notifItem{"stok_menipis", m.Code,
				"Stok menipis: " + namaTampilGo(m.Name), meta, "sparepart?filter=menipis"})
		}
```

**H. Overview `lowStock`** — kondisi menjadi:
```go
			} else if (m.BufferStock != nil && m.StockSet && m.Stock-reserved(m.ID) <= *m.BufferStock) || (m.BufferStock == nil && m.Stock-reserved(m.ID) <= 5) {
```

**I. Penjaga material nonaktif** — tiga tempat:
1. `POST /api/sparepart/issue`: `errJSON(w, 400, "material tidak aktif")`
   → `errJSONCode(w, 409, "MATERIAL_NONAKTIF", "material tidak aktif, tidak bisa dipakai", nil)`
2. `POST /api/sparepart/stock-in`: sama →
   `"material tidak aktif, barang masuk tidak bisa dicatat"`.
3. Approve di `POST /api/sparepart/issue/{id}/approve`: sesudah
   `mat := &store.Materials[j]`, sebelum `beforeMat := ...`, tambah:
```go
					if mat.Inactive {
						errJSONCode(w, 409, "MATERIAL_NONAKTIF", "material sudah dinonaktifkan; permintaan tidak bisa disetujui, tolak/batalkan atau aktifkan kembali materialnya", nil)
						return
					}
```

**J. `auditLabelGo`** — tambah entri:
```go
		"ubah_status_material": "Status aktif material diubah",
		"atur_buffer_material": "Buffer stok material diatur",
		"impor_stok":           "Stok/buffer/harga diperbarui lewat impor", "import_stock": "Impor Stok",
```

**K. `main()`** — sesudah `registerBackend(mux)` tambah
`registerLangkah2(mux)`. Lalu tempel blok §7 di akhir file dan `gofmt -w`.

## 7. Kode Go lengkap (tempel di akhir work-main.go)

Identik dengan `langkah2-backend.go.txt`.

```go
// ===== Langkah 2 backend: buffer_stock, active, movement class,
// import stok, monitoring gabungan =====
// Tempel blok ini di akhir work-main.go (package main yang sama), lalu
// panggil registerLangkah2(mux) di main() tepat sesudah registerBackend(mux).
// Semua helper di bawah mengasumsikan mu dipegang pemanggil, kecuali
// handler yang mengunci sendiri sesudah auth() (auth mengunci mu sendiri,
// jadi auth TIDAK boleh dipanggil saat mu sudah dipegang).

// movementFastMinCount90: ambang klasifikasi gerak, BUKAN angka buffer.
// Material disebut fast bila dipakai (APPROVED) >= 4 kali dalam 90 hari
// kalender terakhir (rata-rata lebih dari sekali per bulan). Owner boleh
// mengubah konstanta ini; buffer_stock tidak pernah ditebak server.
const movementFastMinCount90 = 4

type usageStat struct {
	Count    int
	Qty      float64
	LastUsed string // YYYY-MM-DD, kosong bila belum pernah dalam rentang
}

// usageStatsByMaterial: hanya pemakaian APPROVED yang benar-benar keluar
// gudang. PENDING belum keluar, REJECTED tidak pernah keluar. Rentang
// inklusif [hariIni-(days-1), hariIni] zona WITA (todayWITA existing).
func usageStatsByMaterial(days int) map[int]usageStat {
	td := todayWITA()
	from := time.Now().UTC().Add(8 * time.Hour).AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	out := map[int]usageStat{}
	for _, is := range store.Issues {
		if is.Status != "APPROVED" || is.Date < from || is.Date > td {
			continue
		}
		s := out[is.MaterialID]
		s.Count++
		s.Qty = round(s.Qty + is.Qty)
		if is.Date > s.LastUsed {
			s.LastUsed = is.Date
		}
		out[is.MaterialID] = s
	}
	return out
}

func reservedByMaterial() map[int]float64 {
	out := map[int]float64{}
	for _, is := range store.Issues {
		if is.Status == "PENDING" && !is.StockOverride {
			out[is.MaterialID] += is.Qty
		}
	}
	return out
}

// movementClass aturan eksplisit (urutan menang dari atas):
//  1. critical: buffer_stock ditetapkan DAN stok sudah ditetapkan DAN
//     stok tersedia (stok - dipesan PENDING) <= buffer_stock.
//     Buffer belum ditetapkan => tidak pernah critical dari tebakan.
//  2. fast:     pemakaian APPROVED >= 4 kali dalam 90 hari.
//  3. slow:     selain itu (termasuk 0 kali; bedakan lewat usage_count_90).
func movementClass(m Material, available float64, s90 usageStat) string {
	if m.BufferStock != nil && m.StockSet && available <= *m.BufferStock {
		return "critical"
	}
	if s90.Count >= movementFastMinCount90 {
		return "fast"
	}
	return "slow"
}

func bufferStatus(m Material, available float64) string {
	if m.BufferStock == nil {
		return "belum_ditetapkan"
	}
	if !m.StockSet {
		return "stok_belum_ditetapkan"
	}
	if available <= *m.BufferStock {
		return "di_bawah_buffer"
	}
	return "aman"
}

func viewMaterialWith(m Material, res float64, s90 usageStat) materialView {
	avail := round(m.Stock - res)
	var last *string
	if s90.LastUsed != "" {
		v := s90.LastUsed
		last = &v
	}
	return materialView{Material: m, PriceStatus: priceStatus(m), PriceValid: priceValid(m),
		Reserved: round(res), Available: avail, CanIssue: !m.Inactive && avail > 0,
		Active: !m.Inactive, MovementClass: movementClass(m, avail, s90),
		UsageCount90: s90.Count, UsageQty90: s90.Qty, LastUsed90: last,
		BufferStatus: bufferStatus(m, avail)}
}

// materialViews: satu lintasan issues untuk reserved + statistik 90 hari,
// bukan O(material x issues) seperti viewMaterial per item di daftar besar.
func materialViews(includeInactive bool) []materialView {
	res := reservedByMaterial()
	stats := usageStatsByMaterial(90)
	out := []materialView{}
	for _, m := range store.Materials {
		if m.Inactive && !includeInactive {
			continue
		}
		out = append(out, viewMaterialWith(m, res[m.ID], stats[m.ID]))
	}
	return out
}

func findMaterialByID(id int) *Material {
	for i := range store.Materials {
		if store.Materials[i].ID == id {
			return &store.Materials[i]
		}
	}
	return nil
}

func pendingIssueCount(materialID int) int {
	n := 0
	for _, is := range store.Issues {
		if is.MaterialID == materialID && is.Status == "PENDING" {
			n++
		}
	}
	return n
}

// parseActiveCell: kolom active/aktif import master existing hanya
// mengenal no/tidak; perluas tanpa mengubah arti nilai lama. Nilai kosong
// atau tidak dikenal = aktif (default true), bukan menonaktifkan diam-diam.
func parseActiveCell(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "no", "tidak", "false", "0", "nonaktif", "inactive":
		return false
	}
	return true
}

func registerLangkah2(mux *http.ServeMux) {
	// POST /api/materials/{id}/active {active: bool, reason?: string}
	// Admin Sparepart + Administrator. Idempoten: status sama => 200
	// changed:false tanpa audit baru. Material nonaktif hilang dari
	// GET /api/materials (daftar + autocomplete) dan ditolak pemakaian,
	// tetapi riwayat issues/stock-in tetap utuh dan bisa diaktifkan lagi.
	mux.HandleFunc("/api/materials/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "sparepart", "admin") {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 || parts[0] != "api" || parts[1] != "materials" ||
			(parts[3] != "active" && parts[3] != "buffer") {
			errJSON(w, 404, "not found")
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			errJSON(w, 404, "material tidak ditemukan")
			return
		}
		if parts[3] == "buffer" {
			materialBufferHandler(w, r, u, id)
			return
		}
		var in struct {
			Active *bool  `json:"active"`
			Reason string `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		if in.Active == nil {
			errJSON(w, 400, "isi active true atau false")
			return
		}
		if len(in.Reason) > 300 {
			errJSON(w, 400, "alasan terlalu panjang")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		m := findMaterialByID(id)
		if m == nil {
			errJSON(w, 404, "material tidak ditemukan")
			return
		}
		pending := pendingIssueCount(m.ID)
		if !m.Inactive == *in.Active {
			writeJSON(w, 200, map[string]any{"material": viewMaterial(*m),
				"changed": false, "pending_issues": pending})
			return
		}
		snap := snapshot()
		before := materialAuditState(*m)
		m.Inactive = !*in.Active
		audit(u.Email, "ubah_status_material", fmt.Sprintf("material:%d", m.ID),
			in.Reason, before, materialAuditState(*m))
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"material": viewMaterial(*m),
			"changed": true, "pending_issues": pending})
	})

	// POST /api/stock/import dan /api/stock/import/preview (body CSV mentah,
	// XLSX juga diterima lewat parser existing). Lihat stockImportHandler.
	mux.HandleFunc("/api/stock/import", stockImportHandler)
	mux.HandleFunc("/api/stock/import/preview", stockImportHandler)

	// GET /api/monitoring?days=30|90|365&limit=20
	mux.HandleFunc("/api/monitoring", monitoringHandler)
}

// POST /api/materials/{id}/buffer {buffer_stock: number|null, reason}
// Setter tunggal buffer (import stok untuk massal). null = hapus buffer
// kembali ke belum ditetapkan; field hilang ditolak agar tidak ambigu.
// Alasan wajib min 5 karakter seperti penetapan stok/harga existing (H5).
func materialBufferHandler(w http.ResponseWriter, r *http.Request, u User, id int) {
	var raw map[string]json.RawMessage
	if !decode(w, r, &raw) {
		return
	}
	rawBuf, present := raw["buffer_stock"]
	if !present {
		errJSON(w, 400, "isi buffer_stock berupa angka, atau null untuk menghapus buffer")
		return
	}
	var reason string
	if rb, ok := raw["reason"]; ok {
		_ = json.Unmarshal(rb, &reason)
	}
	reason = strings.TrimSpace(reason)
	if len(reason) < 5 || len(reason) > 300 {
		errJSON(w, 400, "alasan penetapan buffer wajib diisi, minimal 5 karakter")
		return
	}
	var buf *float64
	if string(rawBuf) != "null" {
		var v float64
		if err := json.Unmarshal(rawBuf, &v); err != nil || !finite(v) || v < 0 || v > 10000000 {
			errJSON(w, 400, "buffer_stock tidak wajar")
			return
		}
		v = round(v)
		buf = &v
	}
	mu.Lock()
	defer mu.Unlock()
	m := findMaterialByID(id)
	if m == nil {
		errJSON(w, 404, "material tidak ditemukan")
		return
	}
	if buf != nil && strings.EqualFold(m.Unit, "Pcs") && *buf != math.Trunc(*buf) {
		errJSON(w, 400, "buffer untuk satuan Pcs harus bilangan bulat")
		return
	}
	same := (m.BufferStock == nil && buf == nil) ||
		(m.BufferStock != nil && buf != nil && *m.BufferStock == *buf)
	if same {
		writeJSON(w, 200, map[string]any{"material": viewMaterial(*m), "changed": false})
		return
	}
	snap := snapshot()
	before := materialAuditState(*m)
	m.BufferStock = buf
	audit(u.Email, "atur_buffer_material", fmt.Sprintf("material:%d", m.ID),
		reason, before, materialAuditState(*m))
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"material": viewMaterial(*m), "changed": true})
}

func stockState(m Material) map[string]any {
	return map[string]any{"code": m.Code, "stock": m.Stock, "stock_set": m.StockSet,
		"buffer_stock": m.BufferStock, "last_price": m.LastPrice,
		"price_set": m.PriceSet, "active": !m.Inactive}
}

// stockImportHandler: impor stok akhir (opname) + buffer + harga opsional.
// Kolom: kode,stok,buffer,harga[,alasan]. Alias Inggris diterima.
// Semantik per sel:
//   stok   kosong = tidak diubah; terisi = stok AKHIR absolut (bukan tambah),
//          sehingga impor ulang berkas yang sama idempoten.
//   buffer kosong = tidak diubah; "-" = hapus buffer (null); angka = tetapkan.
//   harga  kosong = tidak diubah; <= Rp1 ditolak (aturan priceValid existing).
// Baris: sukses (=Siap di pratinjau) / dilewati (=Duplikat: kode berulang di
// berkas, atau nilai sudah sama persis) / gagal (=Ditolak: kode tidak dikenal,
// material nonaktif, angka tidak valid, alasan hilang). Material baru TIDAK
// dibuat di sini; master lewat import materials existing.
// Alasan wajib (header X-Import-Reason / ?reason= / kolom alasan) untuk baris
// yang benar-benar mengubah stok/buffer/harga, sama seperti H5 existing.
// Konfirmasi WAJIB membawa X-Preview-Token dari pratinjau (lebih ketat dari
// import existing yang membolehkan token kosong) karena stok ditimpa absolut.
func stockImportHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "sparepart", "admin") {
		return
	}
	dryRun := r.URL.Query().Get("preview") == "1" || r.URL.Query().Get("dry_run") == "1" ||
		strings.HasSuffix(r.URL.Path, "/preview")
	importReason := strings.TrimSpace(r.Header.Get("X-Import-Reason"))
	if importReason == "" {
		importReason = strings.TrimSpace(r.URL.Query().Get("reason"))
	}
	if len(importReason) > 300 {
		errJSON(w, 400, "alasan impor terlalu panjang")
		return
	}
	body, err := readImportBody(r) // batas 10 MB existing
	if err != nil {
		errJSON(w, 400, err.Error())
		return
	}
	rows, err := parseImportRows(body, r.Header.Get("Content-Type"))
	if err != nil {
		errJSON(w, 400, err.Error())
		return
	}
	if len(rows) < 2 {
		errJSON(w, 400, "berkas kosong: perlu baris judul kolom dan minimal satu baris data")
		return
	}
	if len(rows) > 20001 {
		errJSON(w, 400, "berkas terlalu banyak baris (maks 20.000 baris data), pecah berkasnya")
		return
	}
	headRow := -1
	for i := 0; i < len(rows) && i < 3; i++ {
		hm := headerMap(rows[i])
		if _, ok := hm["kode"]; ok {
			headRow = i
			break
		}
		if _, ok := hm["code"]; ok {
			headRow = i
			break
		}
	}
	if headRow < 0 {
		errJSON(w, 400, "judul kolom tidak ditemukan; gunakan kode,stok,buffer,harga")
		return
	}
	h := headerMap(rows[headRow])
	dataRows := rows[headRow+1:]
	rowBase := headRow + 2

	mu.Lock()
	defer mu.Unlock()
	token := importFingerprint("stock", body)
	if !dryRun {
		sent := strings.TrimSpace(r.Header.Get("X-Preview-Token"))
		if sent == "" {
			errJSONCode(w, 409, "PRATINJAU_WAJIB",
				"Pratinjau dulu berkasnya, lalu konfirmasi dengan token pratinjau.", nil)
			return
		}
		if sent != token {
			errJSONCode(w, 409, "PRATINJAU_KEDALUWARSA",
				"Data berubah sejak pratinjau. Pratinjau ulang berkasnya.", nil)
			return
		}
	}
	countsBefore := importCounts()
	snap := snapshot()
	results := []importResult{}
	add := func(row int, status, code, detail string, before, after any) {
		results = append(results, importResult{Row: row, Status: status,
			Code: code, Detail: detail, Before: before, After: after})
	}
	seen := map[string]int{} // kode huruf kecil -> nomor baris pertama
	for i, row := range dataRows {
		rn := i + rowBase
		if strings.Join(row, "") == "" {
			continue
		}
		code := cell(row, h, "kode", "code", "material no", "material_no")
		if code == "" || len(code) > 64 {
			add(rn, "gagal", "DITOLAK", "kode material kosong atau terlalu panjang", nil, nil)
			continue
		}
		key := strings.ToLower(code)
		if first, dup := seen[key]; dup {
			add(rn, "dilewati", "DUPLIKAT",
				fmt.Sprintf("duplikat: kode %s sudah ada di baris %d berkas ini, baris pertama yang dipakai", code, first), nil, nil)
			continue
		}
		seen[key] = rn
		var m *Material
		for j := range store.Materials {
			if strings.EqualFold(store.Materials[j].Code, code) {
				m = &store.Materials[j]
				break
			}
		}
		if m == nil {
			add(rn, "gagal", "DITOLAK",
				"kode "+code+" tidak dikenal; impor stok tidak membuat material baru, daftarkan dulu lewat impor material", nil, nil)
			continue
		}
		if m.Inactive {
			add(rn, "gagal", "DITOLAK",
				"material "+code+" nonaktif; aktifkan dulu bila stoknya memang mau diubah", stockState(*m), nil)
			continue
		}
		stokS := cell(row, h, "stok", "stock", "stok_akhir", "stok_opname")
		bufS := cell(row, h, "buffer", "buffer_stock", "stok_buffer", "buffer_stok")
		hargaS := cell(row, h, "harga", "harga_satuan", "last_price", "unit_price", "unit price")
		if stokS == "" && bufS == "" && hargaS == "" {
			add(rn, "gagal", "DITOLAK", code+": isi minimal satu dari stok, buffer, atau harga", stockState(*m), nil)
			continue
		}
		var newStock, newPrice *float64
		var newBuffer *float64
		clearBuffer := false
		bad := ""
		if stokS != "" {
			v, verr := parseNumID(stokS)
			if verr != nil || v < 0 || v > 10000000 {
				bad = "stok tidak valid"
			} else if strings.EqualFold(m.Unit, "Pcs") && v != math.Trunc(v) {
				bad = "stok untuk satuan Pcs harus bilangan bulat"
			} else {
				v = round(v)
				newStock = &v
			}
		}
		if bad == "" && bufS != "" {
			if bufS == "-" || strings.EqualFold(bufS, "null") || strings.EqualFold(bufS, "kosong") {
				clearBuffer = true
			} else if v, verr := parseNumID(bufS); verr != nil || v < 0 || v > 10000000 {
				bad = "buffer tidak valid"
			} else if strings.EqualFold(m.Unit, "Pcs") && v != math.Trunc(v) {
				bad = "buffer untuk satuan Pcs harus bilangan bulat"
			} else {
				v = round(v)
				newBuffer = &v
			}
		}
		if bad == "" && hargaS != "" {
			v, verr := parseNumID(hargaS)
			if verr != nil || v <= 1 || v > 1000000000 {
				bad = "harga satuan harus lebih dari Rp1; harga Rp0/Rp1 dianggap belum ditetapkan"
			} else {
				v = round(v)
				newPrice = &v
			}
		}
		if bad != "" {
			add(rn, "gagal", "DITOLAK", code+": "+bad, stockState(*m), nil)
			continue
		}
		// Hitung keadaan sesudah tanpa mengubah store dulu, untuk
		// membedakan Duplikat (sudah sama) dari Siap (berubah).
		after := *m
		if newStock != nil {
			after.Stock = *newStock
			after.StockSet = true
		}
		if clearBuffer {
			after.BufferStock = nil
		} else if newBuffer != nil {
			after.BufferStock = newBuffer
		}
		if newPrice != nil {
			after.LastPrice = *newPrice
			after.PriceSet = true
		}
		changed := after.Stock != m.Stock || after.StockSet != m.StockSet ||
			after.LastPrice != m.LastPrice || after.PriceSet != m.PriceSet ||
			(after.BufferStock == nil) != (m.BufferStock == nil) ||
			(after.BufferStock != nil && m.BufferStock != nil && *after.BufferStock != *m.BufferStock)
		if !changed {
			add(rn, "dilewati", "DUPLIKAT",
				"duplikat: "+code+" sudah sama persis dengan data tercatat, tidak ada perubahan",
				stockState(*m), stockState(after))
			continue
		}
		reason := cell(row, h, "alasan", "reason")
		if reason == "" {
			reason = importReason
		}
		if len(strings.TrimSpace(reason)) < 5 || len(reason) > 300 {
			add(rn, "gagal", "DITOLAK",
				code+": perubahan stok/buffer/harga wajib disertai alasan (header X-Import-Reason atau kolom alasan), baris ditolak",
				stockState(*m), stockState(after))
			continue
		}
		beforeState := materialAuditState(*m)
		beforeView := stockState(*m)
		*m = after
		if !dryRun {
			audit(u.Email, "impor_stok", fmt.Sprintf("material:%d", m.ID),
				strings.TrimSpace(reason), beforeState, materialAuditState(*m))
		}
		add(rn, "sukses", "OK",
			fmt.Sprintf("%s %s: stok %s %s", code, m.Name, fmtNum(after.Stock), m.Unit),
			beforeView, stockState(after))
	}
	if dryRun {
		// Pratinjau tidak menyimpan apa pun, termasuk audit.
		store = snap
		writeJSON(w, 200, importResponse("stock", true, token, results, countsBefore, importReason, u))
		return
	}
	resp := importResponse("stock", false, token, results, countsBefore, importReason, u)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, resp)
}

// monitoringHandler: satu respons gabungan untuk layar Monitoring.
// Data existing yang dipakai ulang apa adanya: calibrationViews() (sama
// dengan GET /api/calibration), store.Readings (GET /api/utility mentah),
// store.Issues APPROVED. Yang baru hanya agregasinya di server: peringkat
// sparepart sering diganti + tren utility per meter (overview existing
// hanya total biaya gabungan days30, bukan per meter dan bukan 90/365).
// Tanpa nilai rupiah sparepart: count+qty+terakhir saja, harga tidak bocor
// ke peran pemantau. Hari tanpa data utility = null + has_data:false,
// bukan 0 palsu (pola days30 existing).
func monitoringHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "admin", "sparepart", "management", "spv", "shiftleader") {
		return
	}
	days := 90
	switch r.URL.Query().Get("days") {
	case "", "90":
	case "30":
		days = 30
	case "365":
		days = 365
	default:
		errJSON(w, 400, "days harus 30, 90, atau 365")
		return
	}
	limit := 20
	if s := r.URL.Query().Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			errJSON(w, 400, "limit harus 1 sampai 100")
			return
		}
		limit = n
	}
	mu.Lock()
	defer mu.Unlock()
	td := todayWITA()
	base := time.Now().UTC().Add(8 * time.Hour)
	from := base.AddDate(0, 0, -(days - 1)).Format("2006-01-02")

	// Sparepart sering diganti dalam rentang terpilih. Material nonaktif
	// tetap tampil di riwayat ini (active:false), hanya hilang dari daftar
	// aktif/autocomplete/pemakaian baru.
	stats := usageStatsByMaterial(days)
	stats90 := stats
	if days != 90 {
		stats90 = usageStatsByMaterial(90)
	}
	res := reservedByMaterial()
	type topRow struct {
		MaterialID    int      `json:"material_id"`
		Code          string   `json:"code"`
		Name          string   `json:"name"`
		Unit          string   `json:"unit"`
		Active        bool     `json:"active"`
		Stock         float64  `json:"stock"`
		StockSet      bool     `json:"stock_set"`
		BufferStock   *float64 `json:"buffer_stock"`
		MovementClass string   `json:"movement_class"`
		Count         int      `json:"count"`
		Qty           float64  `json:"qty"`
		LastUsed      string   `json:"last_used"`
	}
	top := []topRow{}
	for _, m := range store.Materials {
		s := stats[m.ID]
		if s.Count == 0 {
			continue
		}
		top = append(top, topRow{MaterialID: m.ID, Code: m.Code, Name: m.Name,
			Unit: m.Unit, Active: !m.Inactive, Stock: m.Stock, StockSet: m.StockSet,
			BufferStock: m.BufferStock,
			MovementClass: movementClass(m, round(m.Stock-res[m.ID]), stats90[m.ID]),
			Count:         s.Count, Qty: s.Qty, LastUsed: s.LastUsed})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		if top[i].Qty != top[j].Qty {
			return top[i].Qty > top[j].Qty
		}
		return top[i].Code < top[j].Code
	})
	if len(top) > limit {
		top = top[:limit]
	}

	// Kalibrasi sudah/belum: definisi sama persis GET /api/calibration.
	// Alat nonaktif dikeluarkan dari kedua daftar, dihitung terpisah.
	sudah := []calView{}
	belum := []calView{}
	calSummary := map[string]int{"terlambat": 0, "jatuh_tempo": 0,
		"terjadwal": 0, "selesai": 0, "alat_nonaktif": 0}
	for _, v := range calibrationViews() {
		if v.ToolInactive {
			calSummary["alat_nonaktif"]++
			continue
		}
		switch v.ComputedStatus {
		case "SELESAI":
			calSummary["selesai"]++
			sudah = append(sudah, v)
		case "TERLAMBAT":
			calSummary["terlambat"]++
			belum = append(belum, v)
		case "JATUH_TEMPO":
			calSummary["jatuh_tempo"]++
			belum = append(belum, v)
		default:
			calSummary["terjadwal"]++
			belum = append(belum, v)
		}
	}

	// Tren utility per meter + pembanding rentang sama panjang sebelumnya.
	prevTo := base.AddDate(0, 0, -days).Format("2006-01-02")
	prevFrom := base.AddDate(0, 0, -(2*days - 1)).Format("2006-01-02")
	type dayPoint struct {
		Date    string   `json:"date"`
		Usage   *float64 `json:"usage"`
		Cost    *float64 `json:"cost"`
		HasData bool     `json:"has_data"`
	}
	type meterTrend struct {
		MeterID        int        `json:"meter_id"`
		Name           string     `json:"name"`
		Unit           string     `json:"unit"`
		Days           []dayPoint `json:"days"`
		UsageTotal     float64    `json:"usage_total"`
		CostTotal      *float64   `json:"cost_total"` // null bila ada hari tercatat tanpa biaya
		DaysRecorded   int        `json:"days_recorded"`
		PrevUsageTotal float64    `json:"prev_usage_total"`
		PrevCostTotal  *float64   `json:"prev_cost_total"`
		PrevDays       int        `json:"prev_days_recorded"`
		CostDeltaPct   *float64   `json:"cost_delta_pct"` // null bila pembanding kosong/nol
	}
	usageOf := func(rd Reading, m Meter) float64 {
		if m.ID == 2 && rd.UsageKg != nil {
			return *rd.UsageKg
		}
		if m.Multiply > 0 {
			return rd.Usage * m.Multiply
		}
		return rd.Usage
	}
	trends := []meterTrend{}
	for _, m := range enrichedMeters() {
		byDate := map[string]Reading{}
		var prevUsage, prevCost float64
		prevDays := 0
		prevCostKnown := true
		for _, rd := range store.Readings {
			if rd.MeterID != m.ID {
				continue
			}
			if rd.Date >= from && rd.Date <= td {
				byDate[rd.Date] = rd
			}
			if rd.Date >= prevFrom && rd.Date <= prevTo {
				prevUsage += usageOf(rd, m)
				prevDays++
				if rd.Cost == nil {
					prevCostKnown = false
				} else {
					prevCost += *rd.Cost
				}
			}
		}
		mt := meterTrend{MeterID: m.ID, Name: meterLabelOf(m.ID), Unit: m.Unit,
			Days: []dayPoint{}, PrevUsageTotal: round(prevUsage), PrevDays: prevDays}
		var costSum float64
		costKnown := true
		for i := days - 1; i >= 0; i-- {
			d := base.AddDate(0, 0, -i).Format("2006-01-02")
			rd, has := byDate[d]
			if !has {
				mt.Days = append(mt.Days, dayPoint{Date: d, HasData: false})
				continue
			}
			usg := round(usageOf(rd, m))
			mt.UsageTotal = round(mt.UsageTotal + usg)
			mt.DaysRecorded++
			var c *float64
			if rd.Cost == nil {
				costKnown = false
			} else {
				cv := round(*rd.Cost)
				c = &cv
				costSum += cv
			}
			mt.Days = append(mt.Days, dayPoint{Date: d, Usage: &usg, Cost: c, HasData: true})
		}
		if mt.DaysRecorded > 0 && costKnown {
			cv := round(costSum)
			mt.CostTotal = &cv
		}
		if prevDays > 0 && prevCostKnown {
			cv := round(prevCost)
			mt.PrevCostTotal = &cv
		}
		if mt.CostTotal != nil && mt.PrevCostTotal != nil && *mt.PrevCostTotal != 0 {
			pct := round((*mt.CostTotal - *mt.PrevCostTotal) / *mt.PrevCostTotal * 100)
			mt.CostDeltaPct = &pct
		}
		trends = append(trends, mt)
	}

	writeJSON(w, 200, map[string]any{
		"date": td, "days": days, "from": from, "to": td,
		"sparepart_top": top,
		"calibration": map[string]any{"summary": calSummary,
			"sudah": sudah, "belum": belum},
		"utility_trend": trends,
		"prev_from":     prevFrom, "prev_to": prevTo,
	})
}
```

## 8. Bukti uji (salinan terakit di /tmp, file asli tidak disentuh)

Metode: salinan `work-main.go` + suntingan A–K (skrip penggantian eksak,
gagal bila jangkar tidak ketemu tepat sekali) + blok §7, di
`/tmp/ess-langkah2-test/`. Hasil:

- `go vet ./...` bersih, `go build` sukses. `gofmt -l` hanya menandai
  perataan kolom suntingan A/B/J (file asli gofmt-clean) — integrator
  menjalankan `gofmt -w` sesudah menempel.
- `go test` 5 test lolos (`langkah2_test.go.txt`, pasang sebagai
  `langkah2_test.go` untuk menjalankan): `TestMovementDanViews`
  (critical dari buffer, fast 4×/90 hari, buffer nil tidak critical, stok
  belum ditetapkan tidak critical, daftar aktif 2 vs semua 3),
  `TestActiveEndpoint` (operator 403, nonaktif + `pending_issues:1`,
  idempoten, 400/404, audit tepat 1), `TestStockImport` (pratinjau
  Siap 1/Duplikat 2/Ditolak 2, pratinjau tidak mengubah stok, konfirmasi
  tanpa token 409, operator 403, terapkan stok/buffer/harga, impor ulang
  diterima 0/duplikat 3, tanpa alasan ditolak, buffer `-` siap),
  `TestBufferEndpoint` (set/null/field hilang 400), `TestMonitoring`
  (days=7 400, operator 403, top B-2 count 4, kalibrasi sudah 1/belum 1,
  tren 5 meter × 90 hari, hari kosong null).
- Smoke binary terakit (data kosong, login administrator, port lokal):
  impor material kolom `buffer,active` diterima 2; `GET /api/materials`
  hanya A-1 dengan `buffer_stock:5, active:true, movement_class:"critical",
  buffer_status:"di_bawah_buffer"`; `include_inactive=1` menampilkan C-3
  `active:false, buffer_stock:null, slow`; pratinjau+konfirmasi impor stok
  A-1 stok 3→20 buffer 5→8 dengan before/after; `GET /api/monitoring?days=30`
  5 meter × 30 hari; issue material nonaktif `409 MATERIAL_NONAKTIF`;
  aktifkan kembali `changed:true`.

## 9. Risiko / belum terverifikasi

- Patch belum ditempel ke `work-main.go` live (milik frontend) — jangkar
  A–K diverifikasi terhadap salinan saat penulisan; bila frontend mengubah
  handler yang sama, skrip jangkar harus dicek ulang, bukan dipaksa.
- Ambang `fast >= 4×/90 hari` adalah definisi klasifikasi usulan backend,
  bukan keputusan owner; ubah satu konstanta bila owner mau lain. Angka
  buffer tidak diusulkan sama sekali.
- `GET /api/materials` default kini menyembunyikan nonaktif: layar lama yang
  mengandalkan daftar lengkap (mis. hitungan total material di UI) harus
  memakai `include_inactive=1` atau angka overview. Ini perubahan perilaku
  yang memang diminta tugas (disembunyikan dari daftar/autocomplete).
- Monitoring 365 hari mengembalikan 5×365 titik tren (±1.825) — cukup untuk
  JSON lokal; frontend sebaiknya menggambar agregat mingguan untuk 365.
