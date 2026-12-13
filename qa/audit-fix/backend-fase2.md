# Backend/Security ESS Fase 2 — Spec Patch Presisi (H5, M2, M6, M7)

Status: **SPEC SAJA, siap tempel integrator.** File ini tidak mengubah
`main.go`, tidak deploy. Semua nomor baris = `main.go` v1.5.0 saat spec
ditulis (6.994 baris). Bahasa Indonesia, waktu WITA (`todayWITA()` /
`nowWITA()` yang sudah ada, jangan buat jam baru).

Sumber definisi (menutup status BLOCKED-DEFINISI di `matriks-temuan.md`
untuk H5/M2/M6/M7): audit owner `Audit_ESS_v1.4.2__1__4_rfmk.docx`
(H5 stok tidak kredibel, M2 perbandingan menyesatkan, M6 import/audit
mentah, M7 pengaturan anggaran/tarif tidak ada) + tugas koordinator
Fase 2. Gerbang 0+1 dinyatakan lolos oleh koordinator; spec ini tidak
mengulang Fase 1.

## 0. Pagar yang tidak boleh dilanggar integrator

1. **Rumus terverifikasi TIDAK diubah:** total biaya utility = jumlah
   5 meter; POC bulanan = jumlah POC harian; total Bulan Beranda =
   total Laporan bulan yang sama; donut/ring sparepart = proporsi
   **disetujui vs menunggu** (bukan vs anggaran). Fase 2 hanya mengubah
   *basis pembanding*, *label basis*, dan *kejujuran nilai kosong*.
2. **CM/PM/WO HOLD.** Tidak ada endpoint/tabel/menu baru untuk itu.
3. **Angka tidak dikarang.** Stok awal, harga, anggaran, tarif baru
   hanya masuk lewat flow di spec ini dengan alasan + audit. Default
   kosong = "belum ditetapkan/diatur", bukan 0 yang menyamar.
4. **Aditif dulu (Hyrum's Law):** field JSON lama tidak dihapus/diganti
   tipe. Field baru opsional. Satu-satunya perubahan semantik yang
   disengaja dan harus dicatat di changelog: nilai pembanding
   `*_prev_month*` menjadi basis setara (§2) dan nilai stok hanya
   menghitung harga valid (§1) — keduanya adalah perbaikan bug audit,
   nilai lama versi penuh tetap disediakan sebagai field `*_full`.
5. Setiap mutasi baru: auth → role → validasi batas → `mu.Lock()` →
   `snapshot()` → mutasi → `audit(...)` sebelum/sesudah →
   `persistOrRollback`. Pola ini sudah dipakai di seluruh handler
   (mis. stock-adjust baris 6705, config initial baris 5153); ikuti
   persis, jangan buat jalur simpan kedua.
6. Error: pertahankan bentuk `{error: "..."}` (`errJSON` baris 608).
   Untuk kasus yang klien harus bedakan (stok tidak cukup, pratinjau
   kedaluwarsa), tambah helper aditif:

```go
// errJSONCode: bentuk lama dipertahankan, code/details aditif.
func errJSONCode(w http.ResponseWriter, code int, errCode, msg string, details any) {
	writeJSON(w, code, map[string]any{"error": msg, "code": errCode, "details": details})
}
```

## 1. H5 — Mekanisme stok awal & harga yang kredibel

### 1.1 Keadaan sekarang (bukti grep)

- `Material` baris 118–127: `Stock float64`, `LastPrice float64`, tanpa
  penanda "sudah ditetapkan". Stok 0 hasil import master tidak bisa
  dibedakan dari stok 0 hasil opname; harga Rp0/Rp1 tampil apa adanya
  (frontend baris 2310, 2805, 3636, 3720).
- Penyesuaian stok sudah ada: `POST /api/sparepart/stock-adjust`
  baris 6705, **hanya Admin Sparepart**, alasan ≥5 karakter, audit
  sebelum/sesudah stok (baris 6748). Tetapi tidak bisa menetapkan
  harga, dan Administrator tidak bisa menetapkan stok awal.
- Pengeluaran sudah diblokir bila `qty > stok - reserved`
  (baris 6685–6689) dan approve diblokir bila `Stock < Qty`
  (baris 6916–6919) — **tetapi tidak ada jalan persetujuan khusus
  tercatat** seperti dituntut audit ("material stok 0 tidak bisa
  dikeluarkan tanpa persetujuan khusus yang tercatat"). Akibatnya
  pengeluaran sah saat stok sistem belum ditetapkan tidak punya jalur
  resmi, dan riwayat import Good Issue ORS tetap berjalan di atas
  stok 0 (baris 4637–4678, tidak mengurangi stok — itu historis,
  dipertahankan, lihat §1.6).
- Nilai stok dihitung dari semua material `Stock > 0` × `LastPrice`
  apa pun harganya: overview baris 5568–5577, frontend
  `stockStats()` baris 3803. Harga Rp1 ikut masuk nilai stok.
- Hitungan "stok habis" memasukkan material nonaktif: overview
  baris 5490–5495 (`habis` tanpa cek `Inactive`), KPI frontend
  baris 2541. Denominator basis tidak jujur.

### 1.2 Keputusan

| Hal | Keputusan |
|---|---|
| Harga valid | `LastPrice > 1` **dan** pernah ditetapkan (`price_set`). Harga 0 atau Rp1 = **belum ditetapkan**, tidak pernah ditampilkan sebagai harga, tidak masuk nilai stok/nilai permintaan. Ambang persis dari audit (Rp0/Rp1 tidak kredibel); tidak mengarang ambang lain. |
| Stok ditetapkan | Flag `stock_set`. Stok 0 yang ditetapkan lewat opname/penetapan awal = sah dan berbeda dari "belum ditetapkan". |
| Siapa menetapkan | **Admin Sparepart (`sparepart`) atau Administrator (`admin`)** lewat endpoint baru §1.4. Stock-adjust opname tetap hanya Admin Sparepart (aturan owner lama tidak dilonggarkan diam-diam). |
| Alasan | Wajib, 5–300 karakter (samakan stock-adjust), masuk audit. |
| Audit | Sebelum/sesudah lengkap: stok, harga, kedua flag, status harga. |
| Pengeluaran melebihi stok | Diblokir, **kecuali** persetujuan khusus eksplisit beralasan pada saat approve (§1.5), tercatat di Issue + audit. Stok boleh negatif **hanya** lewat jalur itu, sebagai defisit jujur yang terlihat, bukan disembunyikan di 0. |
| Nilai stok | Hanya material aktif, `Stock > 0`, harga valid. Basisnya dikirim API (§1.7). |

Alasan stok negatif khusus-override dipilih daripada lantai 0:
lantai 0 menghapus defisit (keluar 5 dari stok 0 dan keluar 1 dari
stok 0 terlihat sama), persis penyakit H5. Defisit negatif terlihat
di daftar, dihitung di overview (`materials_negative_stock`), dan
tertutup saat stok awal/opname ditetapkan (stock-adjust menerima
`new_stock >= 0` sebagai nilai absolut hasil hitung fisik).

### 1.3 Struct (tempel menggantikan `Material` baris 118–127, aditif)

```go
type Material struct {
	ID        int     `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	Stock     float64 `json:"stock"`
	LastPrice float64 `json:"last_price"`
	Store     string  `json:"store,omitempty"`
	Inactive  bool    `json:"inactive,omitempty"`
	// Fase 2 H5: membedakan "belum ditetapkan" dari nilai 0 yang sah.
	StockSet bool `json:"stock_set,omitempty"`
	PriceSet bool `json:"price_set,omitempty"`
}

// priceValid: harga 0/Rp1 hasil import master bukan harga kredibel.
func priceValid(m Material) bool { return m.PriceSet && m.LastPrice > 1 && finite(m.LastPrice) }

func priceStatus(m Material) string {
	if priceValid(m) {
		return "valid"
	}
	return "belum_ditetapkan"
}

// materialView: bentuk kirim API. Field lama utuh, field baru aditif.
type materialView struct {
	Material
	PriceStatus string  `json:"price_status"` // valid | belum_ditetapkan
	Reserved    float64 `json:"reserved"`
	Available   float64 `json:"available"` // stock - reserved (boleh negatif defisit)
	CanIssue    bool    `json:"can_issue"` // aktif && available > 0
}

func viewMaterial(m Material) materialView {
	res := reserved(m.ID)
	avail := round(m.Stock - res)
	return materialView{Material: m, PriceStatus: priceStatus(m),
		Reserved: round(res), Available: avail, CanIssue: !m.Inactive && avail > 0}
}

func materialAuditState(m Material) map[string]any {
	return map[string]any{"material_id": m.ID, "code": m.Code, "name": m.Name,
		"unit": m.Unit, "stock": m.Stock, "last_price": m.LastPrice,
		"stock_set": m.StockSet, "price_set": m.PriceSet,
		"price_status": priceStatus(m), "inactive": m.Inactive}
}
```

Migrasi data lama (di `load()` sesudah `migrateV1()`, dan di restore
§1.8): turunkan flag dari nilai yang sudah tidak ambigu, jangan
mengarang sisanya.

```go
// deriveMaterialFlags: stok>0 pasti pernah ditetapkan; harga>1 pasti
// pernah ditetapkan. Stok 0 / harga 0-Rp1 tetap "belum ditetapkan"
// sampai manusia menetapkannya lewat flow Fase 2.
func deriveMaterialFlags() {
	for i := range store.Materials {
		if store.Materials[i].Stock != 0 {
			store.Materials[i].StockSet = true
		}
		if store.Materials[i].LastPrice > 1 {
			store.Materials[i].PriceSet = true
		}
	}
}
```

Catatan: stok negatif lama (bila ada) ikut `StockSet=true` karena
`!= 0` — benar, defisit adalah keadaan tercatat, bukan belum diisi.

`Issue` (baris 128–145) tambah field aditif:

```go
	// Fase 2 H5: persetujuan khusus pengeluaran melebihi stok tersedia.
	StockOverride     bool   `json:"stock_override,omitempty"`
	OverrideReason    string `json:"override_reason,omitempty"`
	OverrideBy        string `json:"override_by,omitempty"`
	OverrideAt        string `json:"override_at,omitempty"`
	AmountKnown       bool   `json:"amount_known,omitempty"` // false bila harga belum ditetapkan
```

`StockIn` (baris 148–161) tambah `AmountKnown bool` yang sama.
Data lama: `amount_known` kosong = false; frontend lama mengabaikan.
Untuk Issue/StockIn lama dengan `Price > 1`, integrator boleh
menurunkan `AmountKnown=true` di migrasi yang sama — jujur karena
harganya memang tercatat. Jangan menurunkan untuk harga ≤1.

`reserved()` baris 953: permintaan override yang masih PENDING tidak
memesan stok yang memang tidak ada; permintaan normal tetap memesan.

```go
func reserved(materialID int) float64 {
	sum := 0.0
	for _, is := range store.Issues {
		if is.MaterialID == materialID && is.Status == "PENDING" && !is.StockOverride {
			sum += is.Qty
		}
	}
	return sum
}
```

### 1.4 Endpoint penetapan awal/harga (baru)

`POST /api/sparepart/material-initial` — role `sparepart` atau
`admin`. Body: `{material_id, stock?, price?, reason}`. Minimal satu
dari `stock`/`price` harus ada. Ini satu-satunya jalur menetapkan
harga satuan di luar barang masuk; tidak ada edit harga diam-diam.

```go
mux.HandleFunc("/api/sparepart/material-initial", func(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "sparepart", "admin") {
		return
	}
	var in struct {
		MaterialID int      `json:"material_id"`
		Stock      *float64 `json:"stock"`
		Price      *float64 `json:"price"`
		Reason     string   `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if len(in.Reason) < 5 || len(in.Reason) > 300 {
		errJSON(w, 400, "alasan penetapan wajib diisi, minimal 5 karakter")
		return
	}
	if in.Stock == nil && in.Price == nil {
		errJSON(w, 400, "isi stok awal dan/atau harga satuan yang ditetapkan")
		return
	}
	if in.Stock != nil && (!finite(*in.Stock) || *in.Stock < 0 || *in.Stock > 10000000) {
		errJSON(w, 400, "stok awal tidak wajar")
		return
	}
	if in.Price != nil && (!finite(*in.Price) || *in.Price <= 1 || *in.Price > 1000000000) {
		errJSON(w, 400, "harga satuan harus lebih dari Rp1; harga Rp0/Rp1 dianggap belum ditetapkan")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i := range store.Materials {
		m := &store.Materials[i]
		if m.ID != in.MaterialID {
			continue
		}
		if in.Stock != nil && strings.EqualFold(m.Unit, "Pcs") && *in.Stock != math.Trunc(*in.Stock) {
			errJSON(w, 400, "stok untuk satuan Pcs harus bilangan bulat")
			return
		}
		snap := snapshot()
		before := materialAuditState(*m)
		if in.Stock != nil {
			m.Stock = round(*in.Stock)
			m.StockSet = true
		}
		if in.Price != nil {
			m.LastPrice = round(*in.Price)
			m.PriceSet = true
		}
		audit(u.Email, "penetapan_stok_awal", fmt.Sprintf("material:%d", m.ID), in.Reason,
			before, materialAuditState(*m))
		enqueueOrs("penetapan_stok_awal", m.ID, todayWITA(), u.Email, map[string]any{
			"tanggal": todayWITA(), "material_id": m.ID, "code": m.Code,
			"sebelum": before, "sesudah": materialAuditState(*m), "alasan": in.Reason})
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, viewMaterial(*m))
		return
	}
	errJSON(w, 404, "material tidak ditemukan")
})
```

Bulk stok awal/harga untuk ±1.009 material **bukan** endpoint baru:
lewat import `materials` dengan pratinjau+konfirmasi (§3.4), karena di
sana baris per material terlihat sebelum disimpan. Endpoint satuan
di atas untuk koreksi/penetapan per material dari UI.

Penyesuaian jalur lama (wajib, agar flag tidak bohong):

- `stock-adjust` (baris 6705): sesudah `m.Stock = in.NewStock`
  tambah `m.StockSet = true`; audit sebelum/sesudah ganti ke
  `materialAuditState` (tetap memuat stok, aditif). Role tidak diubah.
- `stock-in` (baris 6763): harga yang dikirim `<= 1` ditolak 400
  dengan pesan yang sama seperti di atas (sekarang baris 6823 hanya
  menolak `< 0`). Bila harga tidak dikirim dan harga material belum
  valid: barang masuk **tetap diterima** (fisiknya nyata), tetapi
  `si.Price = 0`, `si.Amount = 0`, `si.AmountKnown = false`, dan
  harga material tidak berubah. Bila harga dikirim >1:
  `m.LastPrice = price; m.PriceSet = true; si.AmountKnown = true`.
  Selalu `m.StockSet = true` sesudah stok bertambah. Audit
  `stock_in` sebelum = `materialAuditState(before)`, sesudah =
  gabungan state material + stock-in (jangan hanya `si` seperti
  baris 6848 sekarang, karena perubahan harga/stok materialnya hilang
  dari jejak).
- Import `materials` baris baru: `StockSet = kolom stock terisi`,
  `PriceSet = harga > 1`. Harga 0/Rp1 dari file disimpan apa adanya
  di `LastPrice` (jejak sumber) tetapi `PriceSet=false` sehingga
  tampil "belum ditetapkan". Stok negatif/harga negatif tetap ditolak
  per baris seperti sekarang (baris 4565).

### 1.5 Pengeluaran & approve: blokir, kecuali persetujuan khusus tercatat

Buat permintaan (`POST /api/sparepart/issue`, baris 6620). Body tambah
opsional `override_reason`. Aturan persis:

1. Material nonaktif → 400 "material tidak aktif" (sekarang jalur ini
   belum mengecek `Inactive` sama sekali; stock-in sudah, baris 6810).
2. `qty <= available` → jalur normal sekarang, `StockOverride=false`.
3. `qty > available` (termasuk stok 0) **tanpa** `override_reason`
   ≥10 karakter → **409** `STOK_TIDAK_CUKUP`, tidak ada Issue dibuat:

```go
if in.Qty > avail {
	if len(strings.TrimSpace(in.OverrideReason)) < 10 {
		errJSONCode(w, 409, "STOK_TIDAK_CUKUP",
			fmt.Sprintf("jumlah melebihi stok tersedia %v %s (stok %v, sudah dipesan %v). Tetapkan stok awal dulu, atau ajukan persetujuan khusus dengan alasan.", avail, m.Unit, m.Stock, reserved(m.ID)),
			map[string]any{"material_id": m.ID, "stock": m.Stock, "reserved": reserved(m.ID), "available": avail, "qty": in.Qty, "stock_set": m.StockSet})
		return
	}
	// lanjut buat Issue PENDING dengan StockOverride=true,
	// OverrideReason terisi; stok TIDAK berubah saat permintaan dibuat.
}
```

   Perubahan status 400→409 untuk kasus ini disengaja (konflik keadaan,
   bukan sintaks) dan harus masuk changelog; pesan tetap memuat angka
   stok tersedia seperti sekarang agar UI lama tetap terbaca manusia.
4. Nilai permintaan: `Price`/`Amount` hanya bila `priceValid(m)`,
   kalau tidak `Price=0, Amount=0, AmountKnown=false`. Donut tetap
   proporsi disetujui vs menunggu dari nilai yang diketahui; overview
   melaporkan jumlah permintaan bernilai belum diketahui (§1.7) agar
   donut tidak menyamar lengkap.

Approve (`POST /api/sparepart/issue/{id}/approve`, baris 6858). Body
sekarang `{}`; terima opsional `{override_reason}`. Aturan persis:

1. Cek role/pemilik sendiri persis seperti sekarang (baris 6887–6900)
   — persetujuan khusus tidak melonggarkan larangan memproses
   permintaan sendiri.
2. Bila `Stock >= Qty` → approve normal sekarang.
3. Bila `Stock < Qty`:
   - tanpa `override_reason` ≥10 karakter di body approve → **409**
     `PERLU_PERSETUJUAN_KHUSUS`, Issue tetap `PENDING`, stok tidak
     berubah, tidak ada audit approve (audit hanya untuk yang terjadi);
   - dengan alasan → approve eksplisit: stok dikurangi sampai boleh
     negatif, Issue diisi `StockOverride=true`,
     `OverrideReason` = alasan approve (bukan alasan permintaan —
     yang menyetujui yang bertanggung jawab), `OverrideBy`,
     `OverrideAt=nowWITA()`, `StockAfter` = stok sesudah (negatif
     bila defisit). Audit `setujui_good_issue_khusus` dengan
     sebelum/sesudah = `{issue, material: materialAuditState}` dan
     reason = alasan override. Audit approve normal sekarang
     (baris 6930) reason-nya kosong dan tanpa state material —
     sekalian perbaiki ke bentuk yang sama dengan action lama
     `setujui_good_issue` agar jejak stok selalu terbaca.

```go
// di dalam cabang approve, menggantikan cek baris 6916-6925:
var in struct {
	OverrideReason string `json:"override_reason"`
}
_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) // body boleh kosong
in.OverrideReason = strings.TrimSpace(in.OverrideReason)
// ... cari material mat (pointer ke store.Materials[j]) ...
beforeMat := materialAuditState(*mat)
beforeIss := store.Issues[i]
if mat.Stock < store.Issues[i].Qty {
	if len(in.OverrideReason) < 10 {
		errJSONCode(w, 409, "PERLU_PERSETUJUAN_KHUSUS",
			"stok tidak cukup untuk permintaan ini. Persetujuan khusus wajib disertai alasan tertulis.",
			map[string]any{"stock": mat.Stock, "qty": store.Issues[i].Qty, "stock_set": mat.StockSet})
		return
	}
	store.Issues[i].StockOverride = true
	store.Issues[i].OverrideReason = in.OverrideReason
	store.Issues[i].OverrideBy = u.Email
	store.Issues[i].OverrideAt = nowWITA()
}
mat.Stock = round(mat.Stock - store.Issues[i].Qty)
mat.StockSet = true
store.Issues[i].Status = "APPROVED"
store.Issues[i].ApprovedBy = u.Email
s := mat.Stock
store.Issues[i].StockAfter = &s
action := "setujui_good_issue"
if store.Issues[i].StockOverride {
	action = "setujui_good_issue_khusus"
}
audit(u.Email, action, fmt.Sprintf("issue:%d", id), in.OverrideReason,
	map[string]any{"issue": beforeIss, "material": beforeMat},
	map[string]any{"issue": store.Issues[i], "material": materialAuditState(*mat)})
```

Hapus cek lama `if store.Materials[j].Stock < 0 { rollback }`
(baris 6921–6925) — negatif sekarang hanya mungkin lewat cabang
override di atas, dan itu memang dicatat. Invariant pengganti yang
wajib dijaga integrator: **tidak ada jalur lain** yang membuat stok
negatif (stock-adjust ≥0, stock-in menambah, import ≥0, restore
§1.8 menolak stok negatif yang tidak punya jejak override — lihat
catatan restore).

### 1.6 Riwayat import Good Issue ORS

`importHandler` case `issues` (baris 4637) membuat Issue `APPROVED`
historis tanpa mengurangi stok dan membuat material baru stok 0 bila
belum ada. **Pertahankan** (mengurangi stok historis akan dobel
hitung terhadap stok awal yang ditetapkan dari opname). Yang diubah:
material baru dari jalur ini `StockSet=false`, `PriceSet = price > 1`;
Issue historis `AmountKnown = price > 1`. Di pratinjau import (§3)
baris ini dilabeli "riwayat, stok tidak diubah" agar tidak dikira
pengeluaran baru yang lolos blokir.

### 1.7 API baca: basis jujur

- `GET /api/materials` (baris 6257): kirim `[]materialView`, bukan
  `store.Materials` mentah. Semua field lama tetap ada.
- `GET /api/overview` (baris 5437): ganti hitungan baris 5490–5495 dan
  5568–5577 menjadi basis aktif + harga valid, tambah field:

```go
active, habis, belumStok, belumHarga, negatif, lowStock := 0, 0, 0, 0, 0, 0
stockValue := 0.0
for _, m := range store.Materials {
	if m.Inactive {
		continue
	}
	active++
	if !m.StockSet {
		belumStok++
	}
	if !priceValid(m) {
		belumHarga++
	}
	if m.Stock < 0 {
		negatif++
	}
	if m.Stock <= 0 {
		habis++
	} else if m.Stock-reserved(m.ID) <= 5 {
		lowStock++
	}
	if m.Stock > 0 && priceValid(m) {
		stockValue += m.Stock * m.LastPrice
	}
}
```

  Field respons: `materials_total` (tetap semua, kompatibilitas),
  `materials_active`, `materials_empty_stock` (sekarang dari aktif),
  `materials_low_stock`, `materials_stock_unset`,
  `materials_price_unset`, `materials_negative_stock`,
  `stock_value` (harga valid saja),
  `stock_value_basis: {included_materials, excluded_price_unset,
  label: "hanya material aktif berstok positif dengan harga valid"}`,
  `sparepart_amount_unknown_pending`, `sparepart_amount_unknown_approved_month`
  (jumlah Issue `!AmountKnown` pada masing-masing kelompok).
- Frontend (integrator, sejalan spec frontend Fase 2): KPI "Stok
  habis" denominator = material aktif; harga tampil
  `price_status==='valid' ? rp(last_price) : 'Harga belum ditetapkan'`
  di semua titik baris 2310/2805/3636/3720; `stockStats()` baris 3803
  memakai aturan nilai yang sama persis dengan overview agar Beranda
  dan Laporan tidak beda angka; material `stock_set=false` diberi
  penanda "Stok awal belum ditetapkan", bukan "Habis" polos.

### 1.8 Restore

`POST /api/restore` (baris 5951) sekarang memvalidasi reading/POC
tetapi **tidak memvalidasi material sama sekali**. Tambah sebelum
`mu.Lock()` baris 6027, pola sama dengan validasi POC baris 6007:

```go
for _, m := range restored.Materials {
	if !finite(m.Stock) || !finite(m.LastPrice) || m.LastPrice < 0 || m.Code == "" {
		errJSON(w, 400, "backup berisi material tidak valid; restore ditolak, data lama utuh")
		return
	}
}
```

Stok negatif di restore **diterima** hanya sebagai defisit tercatat
(hasil override sah memang negatif dan harus bisa di-backup/restore);
yang ditolak adalah nilai tidak finite/harga negatif/kode kosong.
Sesudah `store = restored` panggil `deriveMaterialFlags()` agar
backup lama tanpa flag tetap jujur. Audit restore sebelum/sesudah
ringkasan jumlah koleksi (§3.5), bukan `nil, nil` seperti baris 6037.


## 2. M2 — Basis perbandingan setara (sisi API)

### 2.1 Keadaan sekarang (bukti grep)

- Overview baris 5454–5467: `utilMonth` = bulan berjalan sampai hari
  ini, `utilPrevMonth` = **seluruh** bulan lalu. Delta frontend
  baris 2656–2662 membandingkan keduanya: persis temuan audit
  "Turun 66,4% dari bulan lalu" (Desember parsial vs November penuh).
- `aggregate(monthStart, td, prevStart, prevEnd)` baris 5518 dengan
  `prevEnd = prev + "-31"` baris 5516: per meter juga parsial vs penuh.
- `buildReport` monthly baris 4918: `aggregate(start, end, ps, pe)`
  bulan penuh vs bulan penuh untuk bulan berjalan yang belum selesai;
  header tabel baris 4915 "Biaya bulan lalu" tanpa basis tanggal.
- Tren harian laporan baris 4953–4965: hari tanpa data ditulis
  `Rp0`, termasuk hari masa depan bulan berjalan. Hari kosong
  dihitung nol — dilarang audit.
- `days30` overview baris 5496–5511: hari kosong `utility_cost: 0`,
  `poc: 0`, tidak bisa dibedakan dari nol sungguhan.
- Biaya/1.000 pcs overview baris 5530–5558 sudah benar basisnya
  (hanya hari 5 meter lengkap + POC) tetapi API tidak mengirim basis
  tanggal/jumlah pcs, dan tidak ada pembanding setara; label frontend
  baris 2661 hanya "N hari lengkap".
- Tabel overview frontend baris 2669: **3 header, 4 sel per baris**
  (kolom bulan lalu tanpa header) — persis temuan audit.

Yang sudah setara dan jangan diutak-atik: `periodDates` hari
(kemarin) dan minggu (7 vs 7 hari) baris 2437–2438; total utility
5 meter; POC bulanan; donut disetujui vs menunggu.

### 2.2 Keputusan basis

Satu fungsi basis dipakai overview, laporan bulanan, sparepart, dan
rasio. Perbandingan selalu **rentang nomor tanggal yang sama**:

```go
type compareBasis struct {
	CurrentFrom  string `json:"current_from"`
	CurrentTo    string `json:"current_to"`
	PreviousFrom string `json:"previous_from"`
	PreviousTo   string `json:"previous_to"`
	Days         int    `json:"days"` // panjang rentang pembanding
	Partial      bool   `json:"partial"`
	Label        string `json:"label"`
}

func lastDayOf(month string) int { // "2006-01" -> 28..31
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	return t.AddDate(0, 1, -1).Day()
}

// basisBulan: untuk bulan berjalan, rentang = 1..hari ini (WITA);
// bulan lalu dipotong ke nomor tanggal yang sama. Untuk bulan lampau
// yang sudah selesai, rentang = 1..min(hari terakhir kedua bulan)
// agar Februari vs Januari tidak dibandingkan 28 vs 31 hari.
// Total bulan (utility_month, laporan) TIDAK dipotong; yang setara
// hanya pembandingnya.
func basisBulan(month string) compareBasis {
	start, end, prev := monthRange(month)
	endDay := lastDayOf(month)
	partial := false
	if month == todayWITA()[:7] {
		endDay = atoi(todayWITA()[8:10])
		partial = true
	}
	if pd := lastDayOf(prev); endDay > pd {
		endDay = pd
	}
	curTo := fmt.Sprintf("%s-%02d", month, endDay)
	prevTo := fmt.Sprintf("%s-%02d", prev, endDay)
	_ = end
	return compareBasis{
		CurrentFrom: start, CurrentTo: curTo,
		PreviousFrom: prev + "-01", PreviousTo: prevTo,
		Days: endDay, Partial: partial,
		Label: fmt.Sprintf("tanggal 1–%d vs tanggal 1–%d bulan lalu", endDay, endDay),
	}
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// deltaPct: nil bila pembanding kosong/nol — bukan 0% karangan.
func deltaPct(cur, prev float64) *float64 {
	if prev <= 0 || !finite(cur) || !finite(prev) {
		return nil
	}
	d := round((cur - prev) / prev * 100)
	return &d
}
```

Contoh yang wajib benar: 13 Des 2026 → basis 1–13 Des vs 1–13 Nov,
label persis itu. 31 Mar → 1–28 Mar vs 1–28 Feb (total Maret tetap
sampai 31, pembanding dipotong dan labelnya mengaku). Laporan bulan
lampau Feb 2026 → 1–28 Feb vs 1–28 Jan.

### 2.3 Overview (`GET /api/overview`, baris 5437)

- `utility_month`, `sparepart_approved_month`, `poc_month` **tidak
  berubah** (total bulan berjalan; Beranda Bulan = Laporan).
- Tambah nilai rentang basis: `utility_current_range` (1..basis.CurrentTo),
  `utility_prev_month` **menjadi** nilai basis bulan lalu
  (`PreviousFrom..PreviousTo`), `utility_prev_month_full` = nilai
  penuh lama, `utility_delta_pct` = `deltaPct(utility_current_range,
  utility_prev_month)`, `compare_basis` = objek §2.2.
  Delta dihitung dari rentang basis vs rentang basis, **bukan** total
  bulan vs basis — kalau tidak, 31 Mar vs 28 Feb tetap bohong.
- Sparepart sama: `sparepart_current_range`,
  `sparepart_prev_month` (basis), `sparepart_prev_month_full`,
  `sparepart_delta_pct`. Donut tidak disentuh.
- Per meter: panggil `aggregate(monthStart, td, basis.PreviousFrom,
  basis.PreviousTo)` menggantikan baris 5516–5518; baris meter tambah
  `prev_comparable_cost` (= `prev_month_cost` baru),
  `delta_pct`, `prev_days` (hari tercatat di rentang pembanding;
  `aggregate` perlu menghitungnya — tambah field `PrevDays` di
  `meterAgg` baris 4786, diisi di cabang prev baris 4822).
- `days30`: tiap hari tambah `has_data` (ada reading hari itu),
  `meters_recorded`, `poc_has_data`. Nilai `utility_cost` hari kosong
  menjadi `null` (bukan 0): ubah tipe map value menjadi `any` dan isi
  `nil` bila tidak ada reading. `poc` hari kosong `null` juga.
  Frontend grafik: hari `null` = celah/belum diisi, rata-rata hanya
  dari hari berdata (barChart baris 2346 sudah merata-rata hari >0;
  sesuaikan ke `has_data` agar hari biaya sah Rp0 tidak hilang).
- Biaya/1.000 pcs: rumus tidak berubah. Tambah basis dan pembanding
  setara:

```json
"cost_per_1000pcs": 163455,
"ratio_days_used": 1,
"ratio_basis": {
  "complete_days_only": true,
  "days_used": 1, "utility_cost": 163455, "poc_pcs": 1000,
  "from": "2026-12-04", "to": "2026-12-04",
  "label": "1 hari lengkap (5 meter + POC) — belum mewakili bulan"
},
"cost_per_1000pcs_prev_comparable": null,
"cost_per_1000pcs_delta_pct": null
```

  Pembanding dihitung dengan aturan hari-lengkap yang sama persis
  pada rentang `PreviousFrom..PreviousTo`; delta `null` bila salah
  satu sisi 0 hari lengkap. Label `days_used==1` wajib memuat
  "belum mewakili bulan"; `days_used>1` label
  `"N hari lengkap (5 meter + POC), tanggal X–Y"`. Implementasi:
  ekstrak blok baris 5530–5558 menjadi
  `ratioPer1000(from, to string) (cost float64, pcs, days int, first, last string)`
  lalu panggil dua kali. Jangan duplikasi logika hari lengkap.

### 2.4 Laporan bulanan (`buildReport` baris 4907–4985)

- `basis := basisBulan(key)`; `aggregate(start, end,
  basis.PreviousFrom, basis.PreviousTo)` menggantikan baris 4918.
  Total bulan `total` tetap bulan penuh/berjalan; `prevTotal` menjadi
  basis setara. Summary tambah `compare_basis`,
  `current_range_total_utility_cost` (jumlah biaya rentang basis
  bulan ini — hitung dari aggregate kedua `aggregate(basis.CurrentFrom,
  basis.CurrentTo, "", "")` atau akumulasi terpisah; jangan turunkan
  dari total bulan), `prev_month_full_total_utility_cost`,
  `delta_pct` dari rentang-vs-rentang (ganti baris 4976–4978).
- Header baris 4915: `"Biaya bulan lalu"` →
  `fmt.Sprintf("Biaya bulan lalu (tgl 1–%d)", basis.Days)` dan
  `"Perubahan %"` → `"Perubahan % (basis setara)"`. Jumlah header =
  jumlah sel tiap baris (9) — uji §6 memeriksa ini untuk daily (7)
  dan monthly (9), termasuk baris total/tren/POC.
- Tren harian baris 4953–4965: berhenti di `min(end, todayWITA())`
  untuk bulan berjalan; hari tanpa reading: sel biaya
  `"belum diisi"`, dan `trend_daily` entri
  `{"date": d, "cost": null, "has_data": false, "meters_recorded": 0}`.
  Hari berdata sebagian: `cost` = jumlah meter tercatat +
  `meters_recorded` apa adanya (jangan diskalakan/dikarang penuh).
- Per meter summary baris 4940–4941: tambah `prev_days`, `delta_pct`
  sudah ada — pastikan dari basis baru (otomatis lewat aggregate).
- Export CSV/XLSX/PDF memakai `rows` yang sama (baris 5859), jadi
  basis ikut tereksport; judul laporan tambah baris basis di
  `summary` dan sebagai baris kedua rows monthly:
  `{"Basis perbandingan", basis.Label, "", ...}` 9 sel. Tanpa ini
  file export kembali menyesatkan walau API benar.

### 2.5 Frontend pendamping (integrator, bukan spec visual)

- `periodDates('month')` baris 2439–2440: `prevTo` = nomor tanggal
  hari ini di bulan lalu (clamp akhir bulan), label
  `'tanggal 1–' + hari + ' bulan lalu'`. Sekarang `prevTo` akhir
  bulan lalu penuh — itu bug M2 di Beranda.
- `delta()` baris 2656: terima basis; tampil
  `"Turun 12,3% (tgl 1–13 vs 1–13 bulan lalu)"`; `delta_pct==null` →
  "Belum ada pembanding setara", bukan persen karangan.
- Tabel `ovMeters` baris 2669: tambah `<th class="n">Bulan lalu
  (tgl 1–N)</th>` sehingga 4 header = 4 sel.
- Judul/alt grafik 7 vs 14 hari (baris 1840, 2351): satu angka dari
  data yang sama — overview mengirim `days30`, frontend memotong 14;
  judul "Biaya utility 14 hari" dan aria-label grafik harus menyebut
  14 juga. Backend tidak bisa memperbaiki teks ini; dicatat agar
  integrator tidak mengklaim M2 tutup dari API saja.
- Ringkasan 7 hari laporan frontend baris 2767–2773: total hanya dari
  hari berdata + label "N dari 7 hari tercatat"; hari kosong tampil
  "belum diisi", bukan Rp0, dan tidak masuk rata-rata.

## 3. M6 — Import pratinjau, laporan baris, audit terbaca

### 3.1 Keadaan sekarang (bukti grep)

- `importHandler` baris 4375 langsung menyimpan: tidak ada dry-run.
  Hasil per baris sebenarnya sudah ada (`importResult` baris 4354,
  status sukses/dilewati/gagal) tetapi hanya **sesudah** tersimpan.
- Kode meter: utility menerima `meter_id` atau nama persis
  `EqualFold(m.Name)` baris 4427–4436 — nama tampilan "Gas LPG",
  "Air PDAM", "Solar" **tidak** cocok dengan `m.Name`
  ("LPG Usage", "PDAM Produksi", "Solar Usage" baris 215–219),
  jadi di praktiknya hanya kode ajaib 1–5 yang bekerja.
  `utility-usage` baris 4595 hanya menerima `meter_id`.
  Template frontend baris 3437–3444 mengajarkan `meter_id;1`.
- Audit import baris 4764: action `import_<kind>`, entity
  `import:<kind>`, reason kosong, before `nil`, after hanya hitungan.
  Frontend `auditLabel` baris 3400–3407 tidak punya label untuk
  `import_utility` dst. sehingga tampil mentah hasil
  `replace(/_/g,' ')`; `renderAudit` baris 3416–3429 tidak pernah
  menampilkan before/after sama sekali.
- Import ganda menit yang sama (temuan audit): duplikat memang
  dilewati per baris, tetapi tanpa pratinjau pengguna tidak tahu
  sebelum menekan simpan lagi.

### 3.2 Keputusan kontrak

Dua langkah, satu mesin validasi yang sama persis:

```
POST /api/import/{kind}/preview   -> dry-run, TIDAK menyimpan apa pun
POST /api/import/{kind}           -> konfirmasi simpan (jalur lama)
```

`kind` = utility, poc, materials, utility-usage, issues, tools,
calibration (rute baris 5599–5605, tambah pasangan `/preview`).
Body mentah CSV/XLSX sama seperti sekarang (bukan multipart,
`readImportRows` baris 4222). Role: admin untuk semua; khusus
`materials` juga `sparepart` (penetapan stok awal bulk §1.4).
Preview oleh role yang tidak berhak simpan tetap 403 — pratinjau
membocorkan isi master (duplikat/tidak) jadi bukan jalur intip.

Refactor minimal: `importHandler(kind string, dryRun bool)`.
Di dalam, sesudah `snap := snapshot()` baris 4413 seluruh logika
berjalan apa adanya di atas `store`; di akhir:

```go
if dryRun {
	store = snap // rollback total: data, NextID, audit tidak berubah
	writeJSON(w, 200, importResponse(kind, true, results, token))
	return
}
```

`snapshot()` baris 535 adalah deep-copy JSON, jadi rollback ini
sungguhan, termasuk `MeterInitial` yang disentuh import utility
baris 4472–4486 dan material baru dari import issues. **Dilarang**
membuat jalur validasi pratinjau terpisah yang bisa berbeda dari
jalur simpan — satu mesin, dua mode. Cabang gagal-total
(recalc negatif baris 4503–4509, 4628–4634): di mode preview jangan
400; kembalikan 200 dengan `diterima: 0` dan semua baris
`ditolak` berkode `HASIL_NEGATIF`, karena pratinjau memang untuk
melihat penolakan itu sebelum simpan. Di mode simpan tetap 400
seperti sekarang.

Token kesegaran pratinjau: preview mengembalikan
`preview_token = sha256(kind + "|" + bodyMentah + "|" + sidikKeadaan)`,
sidik keadaan = hash JSON koleksi yang relevan dengan kind
(readings untuk utility/utility-usage, pocs, materials, issues,
tools, calSched). Konfirmasi dari UI wajib mengirim header
`X-Preview-Token`; server menghitung ulang dari body + keadaan
sebelum simpan: tidak cocok → **409** `PRATINJAU_KEDALUWARSA`
"Data berubah sejak pratinjau. Pratinjau ulang berkasnya." Konfirmasi
tanpa token (skrip lama) tetap diterima demi kompatibilitas tetapi
respons memuat `"warning": "disimpan tanpa pratinjau"` — UI tidak
boleh memakai jalur itu. Untuk membaca body mentah dua kali
(hash + parse), ubah `readImportRows(r)` menjadi
`readImportBody(r) ([]byte, error)` + `parseImportRows(body, contentType)`;
batas 10 MB baris 4223 dipertahankan, tambah batas 20.000 baris data
→ 400 di kedua mode (DoS/berkas salah).

### 3.3 Bentuk respons (kedua mode sama)

```json
{
  "kind": "utility", "preview": true,
  "preview_token": "…",
  "diterima": 2, "ditolak": 1, "duplikat": 1, "diperbarui": 0,
  "sukses": 2, "dilewati": 1, "gagal": 1,
  "results": [
    {"row": 2, "status": "diterima", "code": "OK",
     "detail": "Gas LPG 2026-12-01 pemakaian 258,69 kg",
     "before": null, "after": {"meter": "Gas LPG", "date": "2026-12-01", "usage": 258.69}},
    {"row": 3, "status": "duplikat", "code": "DUPLIKAT",
     "detail": "Air PDAM 2026-12-01 sudah tercatat; baris dilewati, data lama tidak ditimpa"},
    {"row": 4, "status": "ditolak", "code": "METER_TIDAK_DIKENAL",
     "detail": "nama meter \"Gas\" tidak dikenal; gunakan: Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP (atau meter_id 1-5)"}
  ]
}
```

- `status` baru: `diterima | ditolak | duplikat | diperbarui`.
  `sukses/dilewati/gagal` lama tetap dikirim (diterima+diperbarui,
  duplikat, ditolak) agar klien lama tidak pecah.
- `importResult` baris 4354 tambah `Code string`, `Before any`,
  `After any` (omitempty). Setiap `add(...)` yang ada diberi kode
  stabil: `OK`, `DUPLIKAT`, `METER_TIDAK_DIKENAL`,
  `METER_TIDAK_COCOK`, `ANGKA_TIDAK_VALID`, `TANGGAL_TIDAK_VALID`,
  `POC_TIDAK_VALID`, `MATERIAL_TIDAK_VALID`, `HARGA_BELUM_DITETAPKAN`
  (peringatan pada baris diterima), `HASIL_NEGATIF`.
- Detail menyebut nama manusia (label meter §3.4, kode+nama material,
  tanggal), bukan hanya "tidak valid". Pesan gagal generik sekarang
  (mis. baris 4441 "meter atau angka meter tidak valid") dipecah
  menurut sebab sebenarnya.
- Urutan results menurut nomor baris berkas (sudah, baris 4749).

### 3.4 Nama meter, bukan kode ajaib

Satu resolver dipakai utility + utility-usage:

```go
var meterAliases = map[string]int{
	"air pdam": 1, "pdam produksi": 1, "pdam": 1, "air": 1,
	"gas lpg": 2, "lpg usage": 2, "lpg": 2, "gas": 2,
	"solar": 3, "solar usage": 3,
	"listrik wbp": 4, "wbp": 4,
	"listrik lwbp": 5, "lwbp": 5,
}

func normalizeMeterName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("_", " ", "-", " ", ".", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// resolveMeter: nama dan/atau meter_id. Keduanya terisi tapi beda
// meter -> ditolak, bukan diam-diam memilih salah satu.
func resolveMeter(idStr, name string) (int, string) {
	byName, byID := 0, 0
	if strings.TrimSpace(name) != "" {
		byName = meterAliases[normalizeMeterName(name)]
		if byName == 0 {
			return 0, "METER_TIDAK_DIKENAL"
		}
	}
	if strings.TrimSpace(idStr) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil || meterByID(n) == nil {
			return 0, "METER_TIDAK_DIKENAL"
		}
		byID = n
	}
	if byName != 0 && byID != 0 && byName != byID {
		return 0, "METER_TIDAK_COCOK"
	}
	if byName != 0 {
		return byName, ""
	}
	if byID != 0 {
		return byID, ""
	}
	return 0, "METER_TIDAK_DIKENAL"
}
```

Kolom nama diterima: `nama_meter`, `meter`, `meter_name` (sudah ada
baris 4423; tambah ke utility-usage). `meter_id` 1–5 tetap kompatibel
penuh — berkas lama tidak pecah. Template frontend baris 3437/3440
diganti mengajarkan nama: `date;nama_meter;value;previous` dengan
contoh `2026-12-01;Air PDAM;…` dan `2026-12-01;Gas LPG;…`;
`IMP_HEADERS` baris 3445 menerima `meter_id` **atau** `nama_meter`.
Detail hasil memakai label manusia `meterLabelGo` baris 337
("Gas LPG"), bukan `m.Name` mentah ("LPG Usage").

### 3.5 Import materials = penetapan awal bulk (sambungan H5)

Case `materials` baris 4547 sekarang: kode sudah ada → dilewati.
Untuk stok awal bulk itu tidak cukup. Aturan baru, hanya berlaku
bila berkas memuat kolom `stock` dan/atau `last_price` (berkas master
tanpa kolom itu berperilaku persis seperti sekarang):

- Kode belum ada → `diterima`, material baru, flag §1.4.
- Kode ada dan nilai berkas **sama** dengan tersimpan (stok sama,
  harga sama) → `duplikat`, tidak diubah. Import ulang berkas yang
  sama = semua duplikat, idempoten, bukan dobel.
- Kode ada dan nilai **berbeda** → `diperbarui`: stok/harga diganti
  nilai berkas, flag ditetapkan, `before`/`after` =
  `materialAuditState`, audit per material
  `penetapan_stok_awal` dengan reason import (di bawah). Harga
  berkas 0/Rp1 tidak menimpa harga valid yang sudah ada (baris
  `ditolak` kode `HARGA_BELUM_DITETAPKAN` bila hanya harga yang
  berubah ke ≤1; bila stok juga berubah, stok diperbarui dan harga
  lama dipertahankan, detail mengakuinya). Stok berkas kosong tidak
  menimpa stok tersimpan.
- Konfirmasi import materials yang memuat baris `diperbarui` wajib
  alasan: query `?reason=` atau header `X-Import-Reason`, 5–300
  karakter, kalau tidak **400** sebelum simpan apa pun. Preview
  tanpa alasan tetap boleh (melihat dulu), respons preview memuat
  `"perlu_alasan": true` bila ada baris diperbarui.

Audit import (menggantikan baris 4764): reason dari
`X-Import-Reason`/`?reason=` (boleh kosong untuk kind selain
materials-diperbarui), before/after ringkasan yang terbaca:

```go
audit(u.Email, "import_"+kind, "import:"+kind, importReason,
	map[string]any{"jumlah_sebelum": countsBefore},
	map[string]any{"jumlah_sesudah": countsAfter,
		"diterima": diterima, "diperbarui": diperbarui,
		"duplikat": duplikat, "ditolak": ditolak})
```

`countsBefore/After` = jumlah entitas koleksi kind itu sebelum/sesudah.
Baris `diperbarui` materials juga menulis audit per material di atas;
baris diterima kind lain cukup ringkasan + results respons (audit per
baris reading akan membanjiri; before/after per baris sudah ada di
respons pratinjau/konfirmasi untuk diperiksa manusia saat itu juga).

### 3.6 Audit terbaca manusia (API + label)

`AuditEntry` baris 52–61 tidak diubah bentuk simpannya. `GET
/api/audit` baris 5912 mengembalikan view aditif:

```go
type auditView struct {
	AuditEntry
	Label       string `json:"label"`        // "Import Utility", "Stok awal/harga ditetapkan"
	EntityLabel string `json:"entity_label"` // "Material KODE — Nama", "Import Utility"
}
```

Peta label di backend (satu sumber, frontend berhenti menebak):
`import_utility→Import Utility`, `import_poc→Import POC`,
`import_materials→Import Material`, `import_utility-usage→Import
Utility Pemakaian`, `import_issues→Import Riwayat Pemakaian`,
`import_tools→Import Alat Kalibrasi`,
`import_calibration→Import Jadwal Kalibrasi`,
`penetapan_stok_awal→Stok awal/harga ditetapkan`,
`penyesuaian_stok→Stok disesuaikan (opname)`,
`stock_in→Barang masuk dicatat`,
`setujui_good_issue→Pemakaian disetujui`,
`setujui_good_issue_khusus→Pemakaian disetujui khusus (stok tidak cukup)`,
`tolak_good_issue→Pemakaian ditolak`,
`set_initial_meter→Angka awal meter diatur`,
`atur_anggaran_sparepart→Anggaran sparepart diatur`,
`atur_tarif_meter→Tarif meter diatur`,
`restore_backup→Data dipulihkan dari backup`, sisanya label lama
frontend baris 3401–3406 dipindah ke peta ini. Entity label:
`import:<kind>` → label import di atas; `material:<id>` → cari
material, `"Material <code> — <name>"` (tidak ketemu: `"Material
nomor <id>"`); `meter:<id>` → label meter manusia; pola lain
seperti `auditEntity` frontend sekarang. Label mentah
`import:tools` tidak boleh lagi sampai ke UI operator.

Frontend `renderAudit` baris 3416: tampilkan `label`,
`entity_label`, alasan, aktor, waktu WITA, dan ringkasan
sebelum→sesudah dari `before`/`after` bila ada (stok/harga/anggaran/
tarif/jumlah), di-escape `esc()` seperti sekarang. Isi audit tidak
pernah memuat sandi/hash (sudah dijaga Fase 1, jangan dilanggar
oleh before/after baru — `materialAuditState` dan state anggaran/
tarif bersih dari rahasia).

### 3.7 Frontend import (integrator)

Alur: pilih berkas → tombol **Pratinjau** memanggil
`/preview` → tampil ringkasan diterima/diperbarui/duplikat/ditolak +
tabel per baris (maks 200 baris dirender, sisanya "dan N baris
lainnya", hitungan tetap penuh) → tombol **Simpan hasil pratinjau**
aktif hanya sesudah pratinjau sukses untuk berkas+kind yang sama,
mengirim berkas yang sama + `X-Preview-Token` (+ alasan bila
`perlu_alasan`). Ganti berkas/kind = pratinjau hangus (pola
`impReset` baris 3450 diperluas). Pratinjau klien lama baris
3458–3482 (5 baris pertama CSV) boleh tetap sebagai pratinjau berkas,
tetapi bukan pengganti pratinjau server; untuk XLSX sekarang tidak
ada rincian sama sekali (baris 3460–3464) — pratinjau server
menutupnya. Konfirmasi `window.confirm` baris 3486 diganti ringkasan
pratinjau itu sendiri, bukan dialog generik.

## 4. M7 — Pengaturan anggaran bulanan & tarif meter

### 4.1 Keadaan sekarang (bukti grep)

- `Config` baris 48–51 hanya angka awal meter. Tidak ada anggaran,
  tidak ada tarif tersimpan: tarif keras di `meters` baris 215–219,
  `gas_note` baris 5149 mengeras Rp19.279, frontend `GAS_PRICE`
  baris 2011.
- Laporan/Beranda mengaku "Anggaran bulanan belum diatur"
  (frontend baris 2572, 2606) tanpa pintu mengaturnya — temuan M7.
- Dropdown pengaturan frontend baris 3364 menyaring hanya `GAS_ID`,
  jadi Gas LPG hilang **dan** Solar (tipe Usage, bukan meter angka
  awal; backend menolaknya baris 5178) ikut tampil. Dua kebutuhan
  dicampur satu dropdown.
- `applyCost` baris 689 memakai `m.Tariff` saat ini untuk semua
  reading; `recalcMeter` baris 860 menghitung ulang rantai. Tanpa
  tarif bertanggal, mengubah tarif akan menulis ulang biaya histori.

### 4.2 Keputusan

| Hal | Keputusan |
|---|---|
| Siapa mengatur | **Administrator saja** (`admin`) untuk anggaran & tarif. Baca: semua terautentikasi lewat `GET /api/config` seperti sekarang. Admin Sparepart tidak mengatur anggaran/tarif (bukan wilayahnya); Management membaca hasil di overview. |
| Alasan/sumber | Wajib 5–300 karakter, audit sebelum/sesudah. |
| Berlaku | **Prospektif saja.** Tarif `effective_from` tidak boleh sebelum hari ini WITA; anggaran `effective_month` tidak boleh sebelum bulan berjalan. Histori biaya tidak pernah dihitung ulang dengan tarif baru. |
| Angka awal | Tidak ada. Kosong = belum diatur; flow ini satu-satunya pintu. Tarif bawaan ORS baris 215–219 tetap berlaku sampai diganti lewat flow. |
| Dropdown | Dua dropdown terpisah: angka awal = meter Flow saja (Air PDAM, Listrik WBP, Listrik LWBP); tarif = **kelima meter termasuk Gas LPG dan Solar**. |

### 4.3 Struct config (aditif)

```go
type TariffSetting struct {
	Tariff        float64 `json:"tariff"`
	EffectiveFrom string  `json:"effective_from"` // YYYY-MM-DD, prospektif
	Source        string  `json:"source"`
	SetBy         string  `json:"set_by"`
	SetAt         string  `json:"set_at"` // nowWITA
}
type BudgetSetting struct {
	Monthly        *float64 `json:"monthly"` // nil = belum diatur
	EffectiveMonth string   `json:"effective_month"` // YYYY-MM
	Reason         string   `json:"reason"`
	SetBy          string   `json:"set_by"`
	SetAt          string  `json:"set_at"`
}
type Config struct {
	MeterInitial    map[string]float64 `json:"meter_initial,omitempty"`
	MeterInitialSrc map[string]string  `json:"meter_initial_source,omitempty"`
	// Fase 2 M7. Riwayat append-only; yang berlaku dipilih menurut
	// tanggal/bulan, bukan ditimpa, agar histori tetap bisa diaudit.
	TariffHistory []TariffHistoryEntry `json:"tariff_history,omitempty"`
	BudgetHistory []BudgetSetting      `json:"budget_history,omitempty"`
}
type TariffHistoryEntry struct {
	MeterID int `json:"meter_id"`
	TariffSetting
}

// tariffOn: tarif berlaku pada tanggal reading. Tanpa penetapan yang
// sudah efektif pada tanggal itu, tarif bawaan ORS yang berlaku.
func tariffOn(meterID int, date string) (float64, *TariffSetting) {
	var best *TariffSetting
	for i := range store.Config.TariffHistory {
		e := &store.Config.TariffHistory[i]
		if e.MeterID == meterID && e.EffectiveFrom <= date {
			if best == nil || e.EffectiveFrom >= best.EffectiveFrom {
				best = &e.TariffSetting
			}
		}
	}
	if best != nil {
		return best.Tariff, best
	}
	for _, m := range meters {
		if m.ID == meterID {
			return m.Tariff, nil
		}
	}
	return 0, nil
}

// budgetForMonth: penetapan terakhir yang effective_month <= month.
func budgetForMonth(month string) *BudgetSetting {
	var best *BudgetSetting
	for i := range store.Config.BudgetHistory {
		b := &store.Config.BudgetHistory[i]
		if b.EffectiveMonth <= month &&
			(best == nil || b.EffectiveMonth >= best.EffectiveMonth) {
			best = b
		}
	}
	return best
}
```

`meterByID` baris 666: isi `m.Tariff` dari `tariffOn(id, todayWITA())`
agar semua tampilan tarif saat ini benar. Jalur hitung biaya wajib
memakai tarif tanggal reading, bukan tarif hari ini:

- `calcEx`/`recalcMeter`: sebelum `applyCost(&r, m)` ganti
  `m` dengan salinan bertarif `tariffOn(m.ID, r.Date)`. Titik panggil
  `applyCost` dicari integrator dengan `grep -n applyCost main.go`
  dan semuanya diperlakukan sama, termasuk import utility-usage
  baris 4621 (tanggal baris import menentukan tarifnya).
- Koreksi reading tanggal lama: tarif tanggal itu juga — koreksi
  angka meter tidak mengubah tarif histori.
- Rumus biaya sendiri tidak berubah: `usage × multiply × tariff`,
  gas `kg × tariff`, faktor Mmbtu tetap.

`Meter` tambah field kirim aditif `TariffEffectiveFrom string`,
`TariffSource string` (omitempty), diisi `meterByID` dari
`tariffOn` hari ini; kosong = tarif bawaan ORS.

### 4.4 Endpoint

```go
// PUT /api/config/sparepart-budget {monthly_budget, effective_month, reason}
// monthly_budget null = cabut penetapan (kembali belum diatur) mulai
// effective_month; riwayat lama tetap ada.
mux.HandleFunc("/api/config/sparepart-budget", func(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "PUT", "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "admin") {
		return
	}
	var in struct {
		MonthlyBudget  *float64 `json:"monthly_budget"`
		EffectiveMonth string   `json:"effective_month"`
		Reason         string   `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if len(in.Reason) < 5 || len(in.Reason) > 300 {
		errJSON(w, 400, "alasan penetapan anggaran wajib diisi, minimal 5 karakter")
		return
	}
	if _, err := time.Parse("2006-01", in.EffectiveMonth); err != nil ||
		in.EffectiveMonth < todayWITA()[:7] {
		errJSON(w, 400, "bulan berlaku harus bulan berjalan atau sesudahnya; anggaran tidak berlaku surut")
		return
	}
	if in.MonthlyBudget != nil &&
		(!finite(*in.MonthlyBudget) || *in.MonthlyBudget <= 0 || *in.MonthlyBudget > 1e12) {
		errJSON(w, 400, "anggaran bulanan harus lebih dari 0, atau kosongkan untuk belum diatur")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	snap := snapshot()
	before := budgetForMonth(in.EffectiveMonth)
	entry := BudgetSetting{Monthly: in.MonthlyBudget,
		EffectiveMonth: in.EffectiveMonth, Reason: in.Reason,
		SetBy: u.Email, SetAt: nowWITA()}
	store.Config.BudgetHistory = append(store.Config.BudgetHistory, entry)
	audit(u.Email, "atur_anggaran_sparepart", "config:sparepart_budget", in.Reason, before, entry)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, entry)
})

// PUT /api/config/meters/{id}/tariff {tariff, effective_from, source}
// Berlaku untuk kelima meter, termasuk Gas LPG (2) dan Solar (3):
// keduanya bertarif per satuan pemakaian walau bukan meter angka awal.
```

Handler tarif mengikuti pola handler initial baris 5153 persis
(parse path, role admin), dengan validasi: meter ada; `tariff`
finite, `> 0`, `<= 10000000`; `effective_from` tanggal valid dan
`>= todayWITA()` kalau tidak 400 "tarif berlaku prospektif, tidak
mengubah biaya histori"; `source` 5–300. Audit
`atur_tarif_meter`, entity `meter:<id>`, before =
`{tariff, effective_from, source}` yang berlaku pada
`effective_from` sebelum perubahan (dari `tariffOn`), after = entry
baru. Respons meter ter-enrich.

Route `/api/config/meters/` yang ada baris 5153 hanya menerima
suffix `initial`; perluas cabang suffix menjadi `initial|tariff`
di handler yang sama atau daftarkan handler tarif terpisah dengan
pola path yang sama — integrator memilih satu, perilaku API di atas
yang mengikat. Perhatian: cabang `id == 2 || id == 3` penolakan
angka awal baris 5178 **hanya** untuk `initial`, bukan tarif.

### 4.5 Baca: config & overview

`GET /api/config` baris 5139 tambah:

```json
{
  "gas_note": "LPG persis ORS: tipe Usage, pemakaian harian diinput langsung kg, tarif Rp19.279/kg, laporan Mmbtu = kg x 0,043506105.",
  "meters": [ "…kelima meter, tariff = berlaku hari ini, tariff_effective_from/source bila penetapan…" ],
  "sparepart_budget": {
    "month": "2026-12", "monthly_budget": null,
    "effective_month": null, "status": "belum_diatur",
    "label": "Anggaran bulanan belum diatur"
  }
}
```

`gas_note` dibangun dari `tariffOn(2, todayWITA())`, bukan string
keras baris 5149. `sparepart_budget` = `budgetForMonth(bulan ini)`;
penetapan bulan depan tidak membuat bulan ini seolah beranggaran.

Overview tambah (donut tidak berubah denominatornya):

```json
"sparepart_budget": {
  "month": "2026-12", "budget": null, "status": "belum_diatur",
  "approved": 9595424, "pending": 0,
  "remaining": null, "pct_used": null,
  "label": "Anggaran bulanan belum diatur"
}
```

Bila anggaran ada: `remaining = budget - approved`,
`pct_used = round(approved / budget * 100)`,
`status = aman | melebihi` (`approved > budget`), label menyebut
sisa/kelebihan. Anggaran membandingkan **disetujui bulan berjalan**
saja; menunggu dilaporkan terpisah, tidak dicampur ke persen
anggaran dan tidak mengubah ring disetujui-vs-menunggu.
Frontend `renderCost` baris 2606: catatan keras diganti label API
ini; bila anggaran ada tampilkan bar anggaran terpisah di bawah
ring, bukan mengganti ring.

Restore: validasi `TariffHistory` (tarif >0 finite, tanggal valid,
meter 1–5) dan `BudgetHistory` (bulan valid, monthly nil atau >0);
tidak valid → 400 data lama utuh, pola §1.8.


## 5. Urutan tempel integrator (satu file main.go, tanpa regresi)

1. Struct/flag H5 + `deriveMaterialFlags` + `reserved` baru.
2. `material-initial`, penyesuaian stock-adjust/stock-in/issue/approve,
   `GET /api/materials` view, overview basis stok.
3. `basisBulan` + overview/laporan M2 + `ratioPer1000`.
4. Refactor import dua mode + resolver nama meter + audit view.
5. Config anggaran/tarif + `tariffOn` di semua titik `applyCost`.
6. Restore validation material/config + audit ringkasan.
7. Frontend pendamping yang disebut di §1.7, §2.5, §3.7, §4.5
   (dropdown tarif vs angka awal §4.2 termasuk di sini).
8. `gofmt`, `go vet`, build staging data QA terpisah, probe §6 hijau,
   screenshot 390px ditinjau Hana, baru deploy dengan backup.
   Versi naik minor (fitur) dan changelog menyebut perubahan semantik
   §0.4. CM/PM/WO tidak disentuh.

## 6. Uji API persis untuk Hana (staging, data QA terpisah)

Prasyarat: binary hasil patch jalan di staging dengan `ESS_DATA`
file QA kosong/terpisah; akun uji: `admin` (Administrator),
`sparepart` (Admin Sparepart), `operator` (Operator), kata sandi awal
sudah diganti. Token: `TOK_ADMIN`, `TOK_SPARE`, `TOK_OP` dari
`POST /api/login`. Semua uji tulis hanya di staging. Tanggal contoh
mengikuti hari uji WITA; untuk uji basis bulan, data disiapkan lewat
import pratinjau+konfirmasi (sekaligus menguji M6).

### H5

```bash
B=http://localhost:3200
# Siapkan 3 material: harga Rp1, harga valid stok 0, harga valid stok 10
printf 'code;name;unit;stock;last_price\nQA-001;Material harga satu;Pcs;5;1\nQA-002;Material stok nol;Pcs;0;50000\nQA-003;Material normal;Pcs;10;20000\n' > /tmp/mat.csv
curl -s -X POST $B/api/import/materials/preview -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: text/csv' --data-binary @/tmp/mat.csv
# harap: preview:true, diterima=3; GET /api/materials sesudahnya TETAP kosong (tidak tersimpan)
curl -s $B/api/materials -H "Authorization: Bearer $TOK_ADMIN"   # harap: []
# Konfirmasi dengan token dari respons pratinjau:
curl -s -X POST $B/api/import/materials -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: text/csv' -H "X-Preview-Token: $TOKEN" --data-binary @/tmp/mat.csv
curl -s $B/api/materials -H "Authorization: Bearer $TOK_ADMIN"
# harap: QA-001 price_status=belum_ditetapkan; QA-002 stock_set=true
#   (kolom stock terisi 0 = stok 0 yang ditetapkan, sah — bukan belum ditetapkan);
#   nilai stok overview = 10*20000=200000 saja (QA-001 Rp1 tidak masuk, QA-002 stok 0)
curl -s $B/api/overview -H "Authorization: Bearer $TOK_ADMIN"
# harap: stock_value=200000, materials_price_unset=1, materials_active=3, materials_empty_stock=1

# Penetapan harga: operator ditolak, harga Rp1 ditolak, tanpa alasan ditolak
curl -s -o /dev/null -w '%{http_code}\n' -X POST $B/api/sparepart/material-initial \
  -H "Authorization: Bearer $TOK_OP" -H 'Content-Type: application/json' \
  -d '{"material_id":1,"price":75000,"reason":"harga dari PO terakhir"}'        # harap 403
curl -s -o /dev/null -w '%{http_code}\n' -X POST $B/api/sparepart/material-initial \
  -H "Authorization: Bearer $TOK_SPARE" -H 'Content-Type: application/json' \
  -d '{"material_id":1,"price":1,"reason":"harga dari PO terakhir"}'            # harap 400
curl -s -X POST $B/api/sparepart/material-initial \
  -H "Authorization: Bearer $TOK_SPARE" -H 'Content-Type: application/json' \
  -d '{"material_id":1,"price":75000,"reason":"harga dari PO terakhir"}'
# harap 200 price_status=valid; overview stock_value=200000+5*75000=575000
# Audit: entri penetapan_stok_awal before price_status belum_ditetapkan -> after valid, reason terisi
curl -s "$B/api/audit?limit=5" -H "Authorization: Bearer $TOK_ADMIN"

# Pengeluaran stok 0 tanpa alasan khusus: 409, tidak ada Issue baru
curl -s -w '\n%{http_code}\n' -X POST $B/api/sparepart/issue \
  -H "Authorization: Bearer $TOK_OP" -H 'Content-Type: application/json' \
  -d '{"material_id":2,"qty":1,"reason":"ganti bearing line 1","job_ref":"WO-QA-1"}'
# harap 409 code=STOK_TIDAK_CUKUP
# Dengan alasan khusus: PENDING override; approve tanpa alasan: 409 tetap PENDING;
# approve beralasan oleh sparepart (bukan peminta): APPROVED, stok -1, audit khusus
curl -s -X POST $B/api/sparepart/issue -H "Authorization: Bearer $TOK_OP" \
  -H 'Content-Type: application/json' \
  -d '{"material_id":2,"qty":1,"reason":"ganti bearing line 1","job_ref":"WO-QA-1","override_reason":"stok fisik ada di gudang, stok awal sistem belum ditetapkan"}'
curl -s -w '\n%{http_code}\n' -X POST $B/api/sparepart/issue/$ISSUE_ID/approve \
  -H "Authorization: Bearer $TOK_SPARE" -H 'Content-Type: application/json' -d '{}'
# harap 409 code=PERLU_PERSETUJUAN_KHUSUS, stok QA-002 tetap 0
curl -s -X POST $B/api/sparepart/issue/$ISSUE_ID/approve \
  -H "Authorization: Bearer $TOK_SPARE" -H 'Content-Type: application/json' \
  -d '{"override_reason":"sudah cek fisik gudang 4000, barang ada, opname menyusul"}'
# harap APPROVED stock_override=true stock_after=-1; overview materials_negative_stock=1
# qty melebihi tersedia pada material normal juga 409:
curl -s -o /dev/null -w '%{http_code}\n' -X POST $B/api/sparepart/issue \
  -H "Authorization: Bearer $TOK_OP" -H 'Content-Type: application/json' \
  -d '{"material_id":3,"qty":11,"reason":"kebutuhan line","job_ref":"WO-QA-2"}'  # harap 409
```

Catatan ID material/issue di atas mengikuti urutan data QA kosong;
Hana menyesuaikan dari respons, bukan mengasumsikan ID produksi.

### M2

Siapkan lewat import: utility bulan lalu tanggal 1–28 dan bulan ini
1–hari ini dengan biaya diketahui (mis. Solar 10 Liter/hari =
Rp155.000/hari), POC hari lengkap 1 hari bulan ini. Lalu:

```bash
curl -s $B/api/overview -H "Authorization: Bearer $TOK_ADMIN"
# harap: compare_basis.label "tanggal 1–N vs tanggal 1–N bulan lalu" (N=hari ini WITA,
#   clamp akhir bulan lalu); utility_prev_month = N hari bulan lalu, BUKAN sebulan penuh;
#   utility_prev_month_full = bulan lalu penuh; utility_delta_pct dari rentang vs rentang;
#   days30 hari tanpa data utility_cost=null has_data=false (bukan 0);
#   ratio_basis.label memuat jumlah hari lengkap; 1 hari -> "belum mewakili bulan"
curl -s "$B/api/report/monthly?month=$(date +%Y-%m)" -H "Authorization: Bearer $TOK_ADMIN"
# harap: compare_basis sama dengan overview; prev_month_total_utility_cost = basis setara;
#   trend_daily berhenti hari ini, hari kosong cost=null has_data=false
curl -s "$B/api/export/report?period=monthly&month=$(date +%Y-%m)&format=csv" \
  -H "Authorization: Bearer $TOK_ADMIN" > /tmp/laporan.csv
# harap: baris basis perbandingan ada; header "Biaya bulan lalu (tgl 1–N)";
#   setiap baris jumlah sel = jumlah header (9); hari kosong "belum diisi", bukan Rp0
# Regresi rumus: utility_month overview == total_utility_cost laporan bulan sama;
#   poc_month == jumlah POC harian bulan ini; donut tetap disetujui vs menunggu.
```

### M6

```bash
printf 'date;nama_meter;value;previous\n2026-12-01;Gas LPG;258,69;\n2026-12-01;Air PDAM;20885,33;20737,33\n2026-12-01;Gas;10;\n' > /tmp/util.csv
curl -s -X POST $B/api/import/utility/preview -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: text/csv' --data-binary @/tmp/util.csv
# harap: diterima=2 ditolak=1; baris Gas LPG diterima (nama, bukan kode);
#   baris "Gas" ditolak METER_TIDAK_DIKENAL dengan daftar nama valid;
#   GET /api/utility sesudah pratinjau: tidak ada reading baru; audit tidak bertambah
# meter_id lama tetap jalan + konflik nama/id ditolak:
printf 'date;meter_id;nama_meter;value\n2026-12-02;2;Gas LPG;100\n2026-12-02;2;Solar;100\n' > /tmp/util2.csv
curl -s -X POST $B/api/import/utility/preview -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: text/csv' --data-binary @/tmp/util2.csv
# harap: baris 1 diterima, baris 2 ditolak METER_TIDAK_COCOK
# Konfirmasi util.csv dengan token -> tersimpan; konfirmasi ulang berkas sama ->
#   semua duplikat, tidak dobel; token basi sesudah data berubah -> 409 PRATINJAU_KEDALUWARSA
# Import materials diperbarui tanpa alasan -> 400; dengan X-Import-Reason -> diperbarui
#   + audit penetapan_stok_awal per material before/after
curl -s "$B/api/audit?limit=10" -H "Authorization: Bearer $TOK_ADMIN"
# harap: label "Import Utility"/"Import Material", entity_label terbaca,
#   tidak ada label mentah "import:utility" di field label/entity_label;
#   before/after ringkasan jumlah + diterima/duplikat/ditolak terisi
# Role: preview oleh operator -> 403; preview materials oleh sparepart -> 200;
#   preview utility oleh sparepart -> 403
```

### M7

```bash
curl -s $B/api/config -H "Authorization: Bearer $TOK_OP"
# harap: sparepart_budget.status=belum_diatur monthly_budget=null;
#   meters 5 termasuk Gas LPG & Solar dengan tariff berlaku
# Anggaran: operator/sparepart 403; bulan lalu 400; tanpa alasan 400; sah 200
curl -s -o /dev/null -w '%{http_code}\n' -X PUT $B/api/config/sparepart-budget \
  -H "Authorization: Bearer $TOK_SPARE" -H 'Content-Type: application/json' \
  -d '{"monthly_budget":50000000,"effective_month":"2026-12","reason":"anggaran Desember dari Dept Head"}' # 403
curl -s -X PUT $B/api/config/sparepart-budget -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: application/json' \
  -d '{"monthly_budget":50000000,"effective_month":"2026-12","reason":"anggaran Desember dari Dept Head"}'
curl -s $B/api/overview -H "Authorization: Bearer $TOK_ADMIN"
# harap: sparepart_budget.budget=50000000 remaining=budget-approved pct_used benar;
#   ring/donut tetap disetujui vs menunggu (cek UI 390px)
# Tarif Gas LPG prospektif: effective_from kemarin -> 400; hari ini -> 200;
#   reading kemarin biayanya TIDAK berubah sesudah tarif baru (bandingkan GET /api/utility
#   sebelum/sesudah); reading hari ini memakai tarif baru; gas_note menyebut tarif baru
curl -s -o /dev/null -w '%{http_code}\n' -X PUT $B/api/config/meters/2/tariff \
  -H "Authorization: Bearer $TOK_ADMIN" -H 'Content-Type: application/json' \
  -d '{"tariff":20000,"effective_from":"2026-12-12","reason":"penyesuaian harga LPG"}'  # 400 bila hari uji 13 Des
curl -s -X PUT $B/api/config/meters/2/tariff -H "Authorization: Bearer $TOK_ADMIN" \
  -H 'Content-Type: application/json' \
  -d '{"tariff":20000,"effective_from":"2026-12-13","reason":"penyesuaian harga LPG"}'  # 200 pada 13 Des
# Angka awal Gas/Solar tetap ditolak; tarif Solar diterima:
curl -s -o /dev/null -w '%{http_code}\n' -X PUT $B/api/config/meters/3/initial \
  -H "Authorization: Bearer $TOK_ADMIN" -H 'Content-Type: application/json' \
  -d '{"initial":100,"source":"cek meter"}'                                            # harap 400
# Audit atur_anggaran_sparepart + atur_tarif_meter before/after + reason terisi.
```

Tanggal contoh M7 mengikuti 13 Des 2026 WITA; Hana mengganti dengan
hari uji sebenarnya (kemarin/hari ini/bulan ini) — yang diuji
relasinya, bukan tanggalnya.

### Regresi wajib sebelum Gerbang 2 dinyatakan lolos

Probe Gerbang 1 tetap hijau; duplikat utility 409 atomik; Good Issue
normal (stok cukup, approve bukan peminta) tetap jalan; total utility
5 meter, POC bulanan, Beranda Bulan = Laporan, donut disetujui vs
menunggu tidak berubah; restore backup lama (tanpa field Fase 2)
berhasil dan flag turunan jujur; restore berisi harga negatif ditolak
data lama utuh.

## 7. Laporan 7 poin

1. **Yang dikerjakan:** spec patch backend/security Fase 2 lengkap
   H5+M2+M6+M7 di file ini — endpoint, struct, snippet Go siap tempel,
   aturan role/alasan/audit, basis API, dan uji persis untuk Hana.
   `main.go` tidak diedit, tidak ada deploy.
2. **Keputusan kunci:** harga ≤Rp1 = belum ditetapkan (flag
   `price_set`/`stock_set` membedakan belum diisi dari 0 sah);
   penetapan awal oleh Admin Sparepart/Administrator beralasan+audit;
   pengeluaran melebihi stok hanya lewat persetujuan khusus approve
   beralasan, defisit negatif tercatat; nilai stok hanya harga valid;
   pembanding selalu rentang nomor tanggal sama dengan label basis,
   hari kosong `null` bukan 0; import satu mesin dua mode
   pratinjau/konfirmasi bertoken kesegaran, nama meter diterima
   `meter_id` tetap kompatibel; anggaran/tarif Administrator saja,
   prospektif bertanggal/berbulan, histori tidak ditulis ulang.
3. **Bukti keadaan sekarang:** grep/baris dikutip di tiap §x.1
   (Material 118, issue 6685, approve 6916, overview 5454/5490/5516/
   5568, buildReport 4915/4953, importHandler 4375, audit import 4764,
   Config 48, dropdown 3364, tabel 3-header-4-sel 2669).
4. **Yang sengaja tidak diubah:** rumus terverifikasi (total 5 meter,
   POC bulanan, Beranda Bulan = Laporan, donut disetujui vs menunggu),
   riwayat import Good Issue ORS tidak mengurangi stok, stock-adjust
   tetap hanya Admin Sparepart, CM/PM/WO HOLD, tidak ada angka awal
   dikarang untuk stok/harga/anggaran/tarif.
5. **Risiko/catatan integrator:** perubahan semantik `*_prev_month*`
   dan `stock_value` wajib changelog; status issue stok-kurang
   400→409; semua titik `applyCost` harus tarif-tanggal-reading;
   rollback pratinjau mengandalkan deep-copy `snapshot()` baris 535 —
   jangan ganti jadi salinan dangkal.
6. **Belum terverifikasi:** spec belum diterapkan; belum ada probe
   hijau, screenshot, atau uji live. Klaim selesai hanya sesudah
   integrator menerapkan + probe §6 hijau di staging + Hana meninjau.
   Stok awal/harga/anggaran nyata menunggu owner lewat flow ini.
7. **Langkah berikut:** integrator tempel urutan §5 → staging →
   Hana jalankan §6 + regresi Gerbang 1 → screenshot 390px →
   deploy backup → verifikasi eksternal ess.alfanza.my.id.

## 8. Pemetaan skill → aturan spesifik → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| Backend Architect (agency-agents/engineering) | "API Contract Governance: standardize error responses, idempotency"; "Data Evolution: backfills, rollback, reconciliation, audit logs"; "least privilege" | Error `{error}` dipertahankan + `code` aditif; import idempoten duplikat + token kesegaran; migrasi flag turunan tanpa mengarang; role per endpoint paling sempit | §0.5–0.6, §1.3, §3.2, §4.2; pola existing snapshot/audit baris 535/4012 |
| security-and-hardening | "Validate all external input at the system boundary"; "Check authorization on every request"; STRIDE Repudiation → audit logging; "Write abuse cases next to use cases" | Validasi batas tiap endpoint baru (alasan, rentang, tanggal prospektif); 403 role diuji; audit sebelum/sesudah semua mutasi uang/stok/tarif; uji §6 berisi kasus penyalahgunaan (operator menetapkan harga, approve tanpa alasan, tarif surut, token basi) | §1.4–1.5, §3.2, §4.4, §6 |
| security-and-hardening | "Never trust client-side validation"; file upload: cap size, allowlist | Blokir stok di server walau UI menonaktifkan tombol (frontend baris 2314); import batas 10 MB dipertahankan + 20.000 baris, CSV/XLSX saja | §1.5, §3.2; existing baris 4223 |
| api-and-interface-design | "Prefer Addition Over Modification"; Hyrum's Law; "Consistent Error Semantics" 409 conflict | Field lama utuh, field baru aditif; `*_full` menyimpan nilai lama; stok tidak cukup/pratinjau basi = 409 berkode stabil; `meter_id` lama tetap diterima | §0.4, §0.6, §2.3, §3.3–3.4 |
| api-and-interface-design | "Contract First"; input/output separation | Kontrak endpoint/respons ditulis sebelum kode, termasuk bentuk `compare_basis`, `ratio_basis`, respons import dua mode | §2.2–2.3, §3.3, §4.5 |
