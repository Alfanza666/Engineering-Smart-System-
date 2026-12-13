# ESS — Spec Backend: Penolakan Duplikat Utility + Overview Management Lengkap

Tanggal: 13 Des 2026. Worker: Backend/Security. **Inspeksi saja — `main.go` TIDAK diedit**
(5701 baris, md5 `e34d1af528bfad1f9c3049040d752254` saat inspeksi). Semua rujukan `main.go:NNN`
adalah file itu. UI tertanam di file yang sama (`htmlPage` mulai `main.go:671`), jadi rujukan
baris UI juga `main.go:NNN`.

## Ringkasan temuan (baca ini dulu)

1. **Duplikat utility sebenarnya SUDAH ditolak di backend** di semua jalur tulis normal —
   kuncinya satu fungsi `calc()` `main.go:493-497`. Yang belum tegas: statusnya **400**
   (bukan 409), pesannya generik tanpa nama meter/tanggal/nilai lama/arah koreksi, dan
   jalur UI "simpan semua" **tidak atomik** (POST satu-satu; gagal di tengah = sebagian
   tersimpan, UI tidak refresh, retry menabrak duplikat buatannya sendiri).
2. **Satu-satunya lubang yang bisa memasukkan duplikat**: `POST /api/restore`
   `main.go:4840-4902` mengganti store utuh tanpa validasi unik `(meter_id,date)`.
   `load()` `main.go:299-344` juga tidak memeriksa duplikat data lama.
3. **Overview Management saat ini tipis** (`GET /api/overview` `main.go:4491-4570`: 4 tile +
   tren 30 hari total). Hampir semua bahan overview lengkap **sudah ada di store/endpoint
   lain** — yang kurang adalah agregasi rasio POC, nilai stok, kalibrasi terstruktur, dan
   satu respons gabungan berparameter bulan. Tidak perlu tabel/DB baru.

---

## 0. Struktur data & peta endpoint saat ini

### Data (`main.go:62-189`, master meter `main.go:206-212`)

| Tipe | Baris | Isi relevan |
|---|---|---|
| `Meter` | 62-75 | `id,name,unit,type,tariff,initial*,billing_unit,multiply,report_unit,report_factor`. Master hardcoded 5 meter: 1 PDAM Produksi M3 Rp20.000; 2 LPG Usage Kg Rp19.279 (Usage, Mmbtu ×0,043506105); 3 Solar Usage Liter Rp15.500 (Usage); 4 Listrik WBP Kwh Rp1.553,67 ×1000; 5 Listrik LWBP Kwh Rp1.035,78 ×1000 |
| `Reading` | 76-98 | `id,meter_id,name,unit,date,previous,value,usage,usage_kg*,usage_mmbtu*,cost_status,legacy_kg,usage_only,origin,cost*,status,created_by,corrected_by/at,correction_reason`. **Tidak ada field idempotency-key / version** |
| `POC` | 99-110 | `id,date,pcs,weight*,ton*,created_by,warning*,corrected_*` |
| `Material` | 111-120 | `id,code,name,unit,stock,last_price,store,inactive`. **Tidak ada `min_stock`** |
| `Issue` | 121-140 | `id,date,material_id,qty,price,amount,store,reason,job_ref,status(PENDING/APPROVED/REJECTED),requested_by,approved_by,stock_after*,origin`. **Tidak ada `approved_at`** |
| `StockIn` | 141-153 | barang masuk: `date,material_id,qty,price,amount,stock_after,created_by` |
| `Tool` / `CalSchedule` | 154-174 | alat + jadwal `period(YYYY-MM),code,name,location,status,origin`. **Tidak ada due-date/tanggal realisasi/hasil** |
| `Store` | 175-189 | satu JSON file: users, config, audit, readings, pocs, materials, issues, stock_ins, ors_queue, tools, calibration_schedule, next_id. Simpan atomik tmp+fsync+rename `main.go:255-283`; snapshot/rollback `main.go:284-298` |
| `Config` | 48-51 | hanya `meter_initial` + sumbernya. **Tidak ada batas harian/budget** (UI `LIMITS` semua 0, `main.go:1761`) |
| `OrsSync` | 3159-3171 | antrean ORS: `kind,ref_id,date,payload,status(pending/done/failed),created_by/at,done_by/at,note` |

Konkurrensi: satu mutex global `mu` `main.go:196`; semua handler tulis memegangnya selama
validasi+append+persist, jadi race dua request bersamaan **tidak** bisa membuat duplikat.

### Permission per role (backend, `requireRole` `main.go:3067-3075`, role `main.go:3033-3066`)

Role: `admin, operator, sparepart, spv, shiftleader, management`. Auth baca role segar dari
store + tolak akun nonaktif/wajib-ganti-password `main.go:378-414`.

| Endpoint | Baris | Siapa |
|---|---|---|
| `GET /api/utility` (semua reading) | 5210-5223 | semua login |
| `POST /api/utility` | 5210, gate 5224 | admin, operator, spv, shiftleader |
| `GET /api/utility/preview` | 5187, gate 5192 | admin, operator, spv, shiftleader |
| `POST /api/utility/{id}/correct` | 4601, gate 4606 | admin, operator, spv, shiftleader |
| `POST /api/poc`, `POST /api/poc/{id}/correct` | 5258/4670, gate 5272/4675 | admin, operator, spv, shiftleader |
| `GET /api/overview` | 4491, gate 4496 | **admin, management, spv, shiftleader** (operator & sparepart ditolak) |
| `GET /api/report/monthly`, `/api/export/report`, `/api/report/daily` | 4732, 4748, 5652 | ⚠️ **semua login, tanpa requireRole** — tidak konsisten dengan overview (lihat §3.4) |
| `GET /api/meters`, `/api/materials`, `/api/calibration`, `GET /api/sparepart/issue` | 5099, 5109, 4580, 5327 | semua login |
| `POST /api/sparepart/issue` | gate 5341 | admin, operator, spv, shiftleader, sparepart (**management tidak**) |
| `POST /api/sparepart/stock-adjust`, `GET/POST /api/sparepart/stock-in` | 5412/5470, gate 5421/5480 | **sparepart saja** (admin pun ditolak) |
| `POST /api/import/*` (utility, poc, materials, utility-usage, issues, tools, calibration) | 4573-4579, handler 3501, gate 3507 | **admin saja** |
| `GET/POST /api/ors-queue[/{id}]` | 5121/5140, gate 5126/5145 | **admin saja**, tidak tampil di UI operator |
| `/api/users*`, `/api/config/meters/{id}/initial`, `/api/audit`, `/api/backup`, `/api/restore` | 4297, 4234, 4801, 4821, 4840 | admin saja |

UI mencerminkan ini: `canInput()` `main.go:1584`, overview hanya dimuat untuk
management/spv/shiftleader/admin `main.go:1736-1737,1990`.

### Antrean ORS

`enqueueOrs()` `main.go:3175-3181` dipanggil **di transaksi snapshot/persist yang sama**
dengan inputnya — input tidak pernah tersimpan tanpa antrean dan sebaliknya. Payload utility
`orsUtilityPayload()` `main.go:3182-3191`. Kind yang ada: `utility` (POST 5252),
`utility_koreksi` (4661, +nilai_sebelumnya+alasan), `poc` (5321), `poc_koreksi` (4722),
`good_issue` (5402), `barang_masuk` (5556), `penyesuaian_stok` (5458).
**Import TIDAK enqueue** (tidak ada `enqueueOrs` di `importHandler` 3501-3882) — benar,
data historis ORS tidak boleh memantul balik ke ORS. Penolakan duplikat saat ini juga tidak
enqueue/audit karena `calc` gagal sebelum append/audit/enqueue (`main.go:5235-5252`) —
sifat ini wajib dipertahankan rancangan baru.

---

## 1. Kondisi duplikat utility saat ini — per jalur

Invariant yang berlaku de facto: **satu reading per `(meter_id, date)`**, tanpa kecuali
origin/usage_only/legacy. Penegaknya `calc()`:

```go
// main.go:493-497 (di dalam calc, 479-594)
for _, r := range store.Readings {
    if r.MeterID == meterID && r.Date == date {
        return Reading{}, "data tanggal itu sudah ada untuk meter ini"
    }
}
```

| Jalur | Ditolak? | Bukti | Catatan |
|---|---|---|---|
| **Input tunggal** `POST /api/utility` | ✅ Ya | handler 5210-5257 → `calc` 5235 → error jadi **400** di 5237 | Pesan generik: tanpa meter/tanggal/nilai tersimpan/ID/arah koreksi. Bandingkan POC yang sudah **409** `main.go:5295-5300` |
| **Preview** `GET /api/utility/preview` | ✅ Ya | 5187-5209 → `calc` 5203 → 400 di 5205 | Preview gagal total untuk meter itu; UI abort seluruh pratinjau |
| **Simpan semua (UI)** | ✅ per meter, ❌ tidak atomik | UI: preview loop `main.go:2338-2339`, lalu POST satu-satu `main.go:2344`; catch hanya `showMsg` `main.go:2348` | **Celah UX utama** (detail di bawah) |
| **UI pre-check** | ✅ sebagian | `renderUFields` cari existing `main.go:2234`, hint "Sudah tercatat … koreksi lewat riwayat" 2237, input `disabled` 2241; `utilityInputs()` lewati disabled 2312 | Hanya se-segar `DATA.utility` hasil `loadAll()` terakhir (1730). User lain input duluan / tab lama = pre-check lolos, backend tetap menolak |
| **Import utility** `POST /api/import/utility` | ✅ dilewati (idempoten) | pre-check 3590-3599 `dilewati: duplikat meter+tanggal sudah ada (idempoten)`, lalu `calc` lagi 3616 sebagai lapis kedua | Duplikat **di dalam file yang sama** juga tertangkap: baris pertama sudah di-append (3624) sebelum baris berikutnya dicek. Hasil per baris dilaporkan, file tidak gagal total |
| **Import utility-usage (ORS historis)** | ✅ dilewati (idempoten) | 3720-3729; jalur ini **tidak lewat calc**, buat Reading langsung 3731-3747 (`usage_only:true, origin:ORS_IMPORT`) | Nilai berbeda dari yang tersimpan **diam-diam kalah** — laporan hanya bilang duplikat, tidak bilang nilainya beda |
| **Koreksi** `POST /api/utility/{id}/correct` | n/a — tidak bisa membuat duplikat | 4601-4669: body hanya `{value, reason}` 4619-4622; `date`/`meter_id` tidak bisa diubah; update in-place 4652-4655 + `recalcMeter` 4656 + audit 4657 + ORS `utility_koreksi` 4661 | Validasi tetangga rantai 4637-4649 (Usage dikecualikan 4638). Kelemahan paritas: alasan cukup non-kosong di backend 4626 (UI wajib ≥5, 2456); tidak ada batas atas nilai (calc punya 490-492 & 501-503); koreksi nilai sama tetap audit+enqueue ORS |
| **Restore backup** | ❌ **TIDAK** | 4840-4902: hanya cek ada admin aktif 4858-4867, lalu `store = restored` 4896 | **Satu-satunya lubang**: backup berisi duplikat `(meter,date)` / ID dobel / `next_id` kecil diterima apa adanya |
| **Data lama saat load** | ❌ tidak diperiksa | `load()` 299-344, `migrateV1()` 3210-3295 | Duplikat warisan (kalau ada) tidak terdeteksi; dampaknya overview/aggregate menghitung dobel (4506-4518, `Days++` 3918), laporan harian diam-diam ambil yang terakhir (3954-3957), `/api/report/daily` mengembalikan keduanya (5669-5674) |

### Celah "simpan semua" (yang paling terasa operator)

`main.go:2335-2348`: submit → preview tiap meter berurutan → konfirmasi SUSPECT →
POST tiap meter berurutan. Jika meter ke-3 duplikat (mis. baru diinput orang lain setelah
`loadAll`):

- meter 1-2 **sudah tersimpan** (+audit+antrean ORS), meter 3 ditolak, meter 4-5 **tidak dicoba**;
- catch 2348 hanya menampilkan pesan generik, **tidak `loadAll()`**, daftar `saved` hilang;
- operator menekan simpan lagi → meter 1-2 sekarang duplikat → pesan sama, seolah tidak ada
  yang tersimpan. Ini sumber kesan "duplikat tidak tegas / data dobel?" padahal backend benar.

Double-click tab yang sama sudah dijaga `busy()` `main.go:1577-1581`; timeout jaringan
setelah server menyimpan = retry menabrak 400 generik yang sama (tidak bisa dibedakan dari
duplikat nilai-beda).

---

## 2. Rancangan penolakan duplikat tegas

Prinsip: invariant `(meter_id, date)` unik ditegakkan **di backend sebagai 409 terstruktur**
(defense in depth: UI pre-check hanya kenyamanan, bukan penjaga), koreksi sah dan import
historis tidak berubah perilaku, dan "simpan semua" menjadi atomik.

### 2.1 Backend: error terstruktur + 409

1. `calc()` mengembalikan error bertipe, bukan string polos. Contoh bentuk minimal
   (integrator bebas nama, kontraknya yang mengikat):

   ```go
   type calcError struct {
       Code     string   // "UTILITY_DUPLICATE" | "VALIDATION"
       Msg      string
       Existing *Reading // terisi hanya untuk duplikat
   }
   ```

   Pemeriksaan duplikat tetap di satu tempat (pengganti 493-497) dan mengembalikan reading
   lama. Semua pemanggil `calc`: preview 5203, POST 5235, import utility 3616.
2. Envelope error diperluas **backward-compatible** — `errJSON` sekarang hanya `{error}`
   `main.go:357-359`, dan `api()` UI membuang field lain `main.go:1571-1573`:

   ```json
   {
     "error": "Listrik WBP tanggal 12 Des 2026 sudah tercatat (angka 1.234,56 Kwh). Input baru ditolak agar tidak dobel. Bila angkanya salah, gunakan Koreksi di riwayat.",
     "code": "UTILITY_DUPLICATE",
     "existing": {"id": 123, "meter_id": 4, "meter": "Listrik WBP", "date": "2026-12-12",
                  "value": 1234.56, "usage": 12.3, "unit": "Kwh", "cost": 19131,
                  "created_by": "…", "origin": "", "same_value": false},
     "correction": {"method": "POST", "path": "/api/utility/123/correct"}
   }
   ```

   - Status **409 Conflict** untuk `POST /api/utility` dan preview (samakan POC 5297).
     Validasi lain tetap 400.
   - `same_value` (nilai kiriman == nilai tersimpan, toleransi `round()` 219-224):
     membedakan "retry/timeout, sebenarnya sudah tersimpan" dari "nilai beda, perlu koreksi".
   - Detail `existing` hanya untuk role yang memang boleh input (gate sudah ada 5192/5224);
     tidak ada data baru yang bocor — `GET /api/utility` 5221 sudah memberi semua reading ke
     semua login.
   - Penolakan **tidak** menulis audit/antrean ORS (pertahankan sifat 5235-5252).
3. UI `api()` meneruskan `code`+`existing` ke `Error` (tambah `er.code`, `er.existing`
   di samping `er.status` 1573); `humanErr` 1562-1568 tidak perlu berubah karena pesan
   server sudah manusiawi.

### 2.2 "Simpan semua" atomik: endpoint batch

Tambah `POST /api/utility/batch` (gate sama: admin/operator/spv/shiftleader), body
`{"date":"2026-12-12","readings":[{"meter_id":5,"value":…},…]}` (1-5 item, meter unik
dalam batch). `POST /api/utility` tunggal dipertahankan apa adanya (kompatibilitas).

Semantik **all-or-nothing, dua fase di bawah satu `mu.Lock`**:

- Fase 1 (validasi, tanpa mutasi): untuk tiap item jalankan `calc` + cek duplikat
  intra-batch. Kumpulkan semua error.
- Ada error → **tidak ada yang disimpan**, respons 409 bila ada duplikat (selain itu 400)
  dengan `results[]` per meter: `{meter_id, status:"duplikat"|"tidak_valid", error, existing?}`.
  Nol audit, nol antrean ORS.
- Semua lolos → append semua, `recalcMeter` per meter tersentuh, audit+`enqueueOrs` per
  reading, **satu** `persistOrRollback` (pola snapshot 5240-5255 diperluas ke batch).
  Sukses: 201 `{saved:[Reading…], total_cost}`.

UI submit (`main.go:2335-2348`) diganti: preview tetap (untuk konfirmasi SUSPECT), lalu
**satu** POST batch. Pada 409: `loadAll()` dulu, tandai meter duplikat di form, tampilkan
pesan per meter + tombol "Koreksi" yang membuka `correctUtility(existing.id)`
(`main.go:2444-2462`) — **jangan** auto-koreksi/auto-timpa dari jalur duplikat; koreksi
tetap wajib alasan.

Alternatif lebih kecil (tanpa endpoint baru): UI tangkap error per POST, lanjutkan meter
lain, laporkan per meter, `loadAll()` di catch. Ditolak sebagai solusi utama: tetap
parsial, tetap banyak transaksi/audit/ORS, dan retry tetap membingungkan. Boleh jadi
langkah sementara bila batch ditunda, tapi spec ini merekomendasikan batch.

### 2.3 UI pre-check (segarkan, jangan percaya DATA lama)

Yang sudah ada dipertahankan: existing → input disabled + hint koreksi (2234-2242),
`utilityInputs` melewati disabled (2312). Tambahan:

1. Saat tanggal berubah (`udate` listener 2397) dan **tepat sebelum submit**, refresh
   ringan data utility tanggal itu (cukup `GET /api/utility` lalu saring, atau tambah
   `?date=` di handler 5220-5222 — opsional, data plant kecil), lalu `renderUFields()`
   dengan nilai ketikan meter lain dipertahankan (mekanisme `keep` 2227-2228,2241 sudah ada).
2. Meter yang ternyata sudah tercatat: disabled + hint nilai lama + tombol Koreksi di
   samping hint (bukan hanya "lewat riwayat"). Bila semua meter tanggal itu sudah tercatat,
   tombol simpan nonaktif dengan penjelasan.
3. Pesan duplikat dari server (409) selalu memicu refresh + penandaan field, bukan toast
   generik saja.

### 2.4 Idempotensi

- Kunci natural `(meter_id, date)` **adalah** kunci idempotensi; tidak perlu kolom/tabel
  `Idempotency-Key` baru (Store tidak punya tempatnya, 175-189; menambahkannya = migrasi +
  retensi untuk masalah yang sudah tertutup kunci natural + mutex).
- Retry POST tunggal/batch dengan nilai sama → 409 `same_value:true`; UI memperlakukannya
  sebagai "sudah tersimpan sebelumnya" (refresh, tandai tercatat), bukan error merah.
- Retry dengan nilai beda → 409 `same_value:false` + arah koreksi. Tidak pernah 200
  diam-diam menimpa, tidak pernah membuat baris kedua.
- Import ulang file yang sama → semua `dilewati` (perilaku sekarang, dipertahankan).

### 2.5 Jangan rusak: koreksi sah & import ORS historis

- **Koreksi** `POST /api/utility/{id}/correct` tidak berubah kontraknya (value+reason,
  audit before/after, `utility_koreksi` ke ORS). Perketat paritas saja: alasan ≥5 karakter
  di backend (samakan UI 2456), batas atas nilai sama dengan calc (≤100.000.000; Usage
  ≤10.000), nilai sama persis → 400 "angka koreksi sama dengan yang tercatat" tanpa
  audit/ORS. Koreksi reading `origin:ORS_IMPORT` tetap boleh (jalur resmi membetulkan data
  historis), dialog UI menyebut origin-nya.
- **Import** tetap admin-only, per-baris `sukses|dilewati|gagal`, tidak gagal total, tidak
  enqueue ORS. Satu perbaikan laporan: duplikat **nilai beda** dibedakan detailnya, mis.
  `dilewati: duplikat meter+tanggal, nilai file 1.200 berbeda dari tersimpan 1.234 —
  betulkan lewat Koreksi bila file yang benar` (utility 3597 & utility-usage 3727).
  Ini penting untuk re-import ORS setelah ORS sendiri dikoreksi: sekarang perbedaan itu
  hilang diam-diam.
- **Restore**: validasi sebelum `store = restored` (4896) — unik `(meter_id,date)` reading,
  unik `date` POC, unik `id` semua entitas, `next_id` > id maksimum; langgar → 400 berisi
  daftar pelanggaran, store lama utuh. **Load**: hitung duplikat warisan dan `log.Printf`
  peringatan keras (jangan hapus otomatis — keputusan data milik owner/admin; sediakan
  daftarnya lewat audit/overview quality §3.3 agar bisa dikoreksi manual).

### 2.6 Uji terima (untuk QA/integrator)

1. POST tunggal duplikat nilai beda → 409, `code`, `existing.id` benar, jumlah reading &
   antrean ORS tidak berubah.
2. POST ulang nilai sama (simulasi retry) → 409 `same_value:true`.
3. Batch 5 meter, 1 duplikat → 409, **0 tersimpan**, `results` menyebut meter itu saja.
4. Batch bersih → 201, 5 reading, 5 audit, 5 antrean ORS `utility`, satu persist.
5. Dua POST bersamaan meter+tanggal sama → satu 201, satu 409, satu baris di store.
6. Import utility & utility-usage berisi duplikat sama + duplikat beda nilai + duplikat
   intra-file → `dilewati` dengan detail beda untuk yang nilainya beda; re-import file sama
   → semua dilewati, store tidak berubah.
7. Koreksi sah tetap 200 + audit + `utility_koreksi`; koreksi nilai sama / alasan <5 /
   nilai raksasa → 400.
8. Restore backup berisi duplikat → 400, data lama utuh.
9. UI 390px: tanggal yang sudah lengkap → semua field disabled + tombol koreksi; simpan
   semua saat data basi → pesan per meter, form ter-refresh, tidak ada kesan dobel.

---

## 3. Overview Management lengkap: yang sudah ada vs yang perlu agregasi baru

### 3.1 Sudah tersedia

`GET /api/overview` `main.go:4491-4570` (admin/management/spv/shiftleader) sekarang:
`utility_today, utility_month, utility_prev_month, meters_today, meters_total, poc_today,
poc_month, sparepart_approved_month, good_issue_pending(+amount), materials_total,
materials_empty_stock, days30[{date,utility_cost,poc}]`. UI: 4 tile + grafik 14 hari
`main.go:1994-2009`. Bulan selalu bulan berjalan; tidak ada parameter.

Bahan lengkap sudah terhitung/raw di tempat lain:

| Kebutuhan overview | Sudah ada | Bukti |
|---|---|---|
| Biaya & pemakaian **per meter** sebulan + bulan lalu + delta % + hari tercatat + kg/Mmbtu gas | `aggregate()` + summary monthly `meters[]` | `main.go:3908-3941`, `4050-4052`, endpoint `GET /api/report/monthly?month=` 4732-4747 |
| Per meter hari ini + status BELUM_DIISI + POC + sparepart disetujui hari itu | `buildReport("daily")` summary | `main.go:3952-4014`; raw-nya `GET /api/report/daily?date=` 5652-5694 |
| Tren biaya harian sebulan | `trend_daily` monthly | `main.go:4055-4069,4092` |
| POC pcs/ton per hari & total bulan | raw `GET /api/poc` 5268-5270; total di report 4070-4094 & overview 4519-4527 | ton hanya bila weight diisi (5301-5305) |
| Rasio biaya per 1.000 pcs **hari ini saja** | dihitung UI | `renderPocSummary` `main.go:2083-2090` — belum ada di backend, belum ada tren/bulan |
| Sparepart disetujui bulan ini, pending count+amount | overview 4528-4538; raw semua issue `GET /api/sparepart/issue` 5338 | termasuk origin ORS_IMPORT historis (3791-3794) |
| Stok per material (stock, last_price, store, inactive), reserved pending | `GET /api/materials` 5109-5119; `reserved()` 661-669; UI pill habis/menipis 2141 | overview baru menghitung total + kosong 4539-4544 (termasuk material inactive — perlu disaring) |
| Barang masuk (qty/nilai) | `StockIn` 141-153, endpoint 5470 | ⚠️ GET hanya role sparepart 5480 — management tidak bisa; agregatnya harus masuk overview, bukan melonggarkan endpoint |
| Kalibrasi bulan ini (daftar alat) | `GET /api/calibration` 4580-4599; UI `renderCalHome` 1871-1880, alert 1914-1915 | `tools_total_ors:154` hardcoded 4598; status string bebas |
| Kelengkapan & anomali | meters_today overview; status SUSPECT/BASELINE reading; alert UI 1904-1917 (meter kosong, pending, stok kosong, suspect 7 hari, kalibrasi) | semua bahan ada di DATA UI, belum jadi satu payload management |
| Antrean ORS pending | `GET /api/ors-queue?status=pending` 5121-5139 | admin saja — untuk overview cukup **jumlahnya** (keputusan owner, §3.4) |

### 3.2 Perlu agregasi/endpoint baru (semua dari data existing, tanpa skema baru)

Rekomendasi: **perluas `GET /api/overview?month=YYYY-MM`** (default bulan berjalan,
field lama dipertahankan persis agar UI sekarang tidak pecah), satu `mu.Lock`, pakai ulang
`aggregate()` 3908 + pola `buildReport` 3942. Bukan endpoint terpisah-pisah — Management
satu layar, satu request. Skala data plant (5 meter, ribuan baris) tidak butuh cache/index;
loop existing saja sudah O(30×N) di 4547-4562.

Seksi baru yang diusulkan:

```jsonc
{
  // …field lama tetap…
  "month": "2026-12",
  "meters": [   // dari aggregate(), per meter: usage(+kg/mmbtu), cost, prev_cost, delta_pct, days, missing_days
    {"meter_id":4,"name":"Listrik WBP","unit":"Kwh","usage":…,"cost":…,"prev_month_cost":…,"delta_pct":…,"days":12,"cost_known":true}
  ],
  "poc": {
    "pcs_month": …, "ton_month": … /* null bila weight kosong */, "days_filled": …, "days_missing": …,
    "utility_cost_per_1000pcs": …,        // hanya hari yang utility LENGKAP (5/5) dan POC ada
    "sparepart_cost_per_1000pcs": …,
    "total_cost_per_1000pcs": …,
    "cost_per_ton": … /* null bila ton tidak lengkap */,
    "ratio_days_used": …                  // penyebut jujur: berapa hari yang masuk hitungan
  },
  "sparepart": {
    "approved_month": …, "approved_prev_month": …, "pending_count": …, "pending_amount": …,
    "rejected_month": …, "stock_in_month_amount": …,   // dari StockIns, bukan endpoint sparepart-only
    "top_materials": [{"code":"…","name":"…","amount":…,"qty":…}]  // top 5 approved bulan ini
  },
  "stock": {
    "materials_active": …, "empty": …, "low": …,        // low = tersedia (stock-reserved) ≤ ambang; lihat catatan min_stock
    "stock_value": …,                                    // Σ stock×last_price material aktif
    "empty_top": [{"code":"…","name":"…","unit":"…"}]    // maks 10, untuk tindak lanjut
  },
  "calibration": {
    "tools_imported": …, "tools_total_ors": 154,
    "this_month": …, "next_month": …, "by_status": {"This Month": …}
    // TIDAK bisa: overdue / % selesai — CalSchedule tidak punya due-date & realisasi (166-174)
  },
  "quality": {
    "meters_today": …, "meters_total": 5, "suspect_7d": …, "corrections_month": …,
    "duplicate_readings": 0,          // hasil audit invariant §2.5; harus 0
    "ors_pending": …                  // jumlah saja, tanpa payload (admin tetap pemilik antrean)
  },
  "days30": [ /* tetap; opsional tambah poc & cost_per_1000pcs per hari */ ]
}
```

Aturan kejujuran angka (wajib, sejalan pola existing `cost_known` 3928-3932, `BELUM_DIISI`
3960): rasio memakai hanya hari lengkap dan menyebut `ratio_days_used`; penyebut 0/kosong →
`null`, bukan 0; ton kosong → `cost_per_ton:null`; biaya belum diketahui → tandai, jangan
dianggap Rp0.

### 3.3 Yang TIDAK bisa dari data sekarang (perlu keputusan/skema owner)

| Ingin ditampilkan | Penghalang | Bukti |
|---|---|---|
| % terhadap batas harian/budget utility & sparepart | batas belum ditetapkan owner; tidak ada field config | `LIMITS` semua 0 `main.go:1761`; `Config` 48-51 |
| Stok menipis yang benar (reorder point) | tidak ada `min_stock` per material; UI memakai ≤5 seragam 2141 | `Material` 111-120 |
| Kalibrasi overdue / % realisasi | tidak ada due-date, tanggal selesai, hasil; status bebas | `CalSchedule` 166-174 |
| Lead-time persetujuan Good Issue | tidak ada `approved_at` | `Issue` 121-140 |
| Biaya per pcs per meter yang adil saat meter belum lengkap | bukan penghalang skema — aturan rasio hari-lengkap §3.2 | — |

### 3.4 Catatan permission overview

- Overview gate admin/management/spv/shiftleader (4496) sudah benar untuk Management;
  operator/sparepart tidak perlu tile biaya. Pertahankan untuk payload diperluas —
  termasuk agregat barang masuk & jumlah ORS pending di dalamnya (agregat, bukan raw).
- ⚠️ Inkonsistensi existing: `/api/report/monthly` + `/api/export/report` (4732, 4748)
  bisa diakses **semua login** termasuk operator/sparepart, padahal isinya biaya per meter
  yang sama dengan overview. Juga `GET /api/utility|poc|materials|sparepart/issue|calibration`
  semua-login. Ini mungkin disengaja (transparansi operasional plant) — **keputusan owner**,
  bukan diubah diam-diam di spec ini. Rekomendasi Security: samakan monthly/export ke gate
  overview; raw operasional harian tetap semua-login bila owner mau.

---

## 4. Pemetaan skill/role → aturan → keputusan

Role dibaca penuh sebelum inspeksi: `engineering/engineering-backend-architect.md` dan
`security/security-appsec-engineer.md` + `security/security-architect.md` di
`~/workspace/custom-skills/agency-agents/` (sesuai `SKILL.md`: baca file role, adopsi
critical rules-nya).

| Skill/role | Aturan spesifik | Keputusan di spec ini | Bukti |
|---|---|---|---|
| Backend Architect — API Contract Governance | "Standardize error responses … idempotency keys"; kontrak error konsisten | Envelope `{error,code,existing,correction}`, 409 duplikat menyamai POC; kunci natural `(meter_id,date)` sebagai kunci idempotensi, tanpa skema baru | §2.1, §2.4; POC 409 `main.go:5297` vs utility 400 `main.go:5237` |
| Backend Architect — Reliability | "idempotency requirements for every external call", retry aman, failure isolation | Batch all-or-nothing dua fase; retry nilai sama → 409 `same_value:true` dikenali UI sebagai sudah tersimpan; penolakan nol audit/nol ORS | §2.2, §2.4; sifat existing `main.go:5235-5252` dipertahankan |
| Backend Architect — Data/Schema & Migration Safety | skema+index, migrasi aman, reconciliation checks | Invariant unik ditegakkan di satu fungsi `calc`; restore divalidasi; duplikat warisan diaudit-dilaporkan, tidak dihapus otomatis | §1 tabel jalur, §2.5; lubang restore `main.go:4896` |
| Backend Architect — Performance-Conscious | "simplest scaling model that satisfies current and near-term load" | Tetap monolit 1 file/1 JSON store/1 mutex; overview diperluas 1 endpoint pakai ulang `aggregate()`, tanpa cache/DB/index baru | §3.2; `aggregate` `main.go:3908`, mutex `main.go:196` |
| Backend Architect — Observability | error code stabil, audit | `code:UTILITY_DUPLICATE` stabil untuk UI/log; koreksi & batch tetap audit before/after | §2.1; audit `main.go:3143-3153,4657` |
| AppSec Engineer — Development Practices | "Input validation happens at every trust boundary, not just the frontend"; kontrol di shared library, bukan copy-paste per fitur | Penjaga duplikat tetap satu tempat (`calc`) untuk tunggal/preview/batch/import; UI pre-check hanya UX, backend 409 penentu | §1, §2.1, §2.3; `calc` `main.go:493-497` |
| AppSec — Code Review / logic bugs | tools melewatkan "logic bugs, authorization flaws, business-specific vulnerabilities"; verifikasi fix benar-benar menutup | Temuan utama justru logic/UX: simpan-semua parsial `main.go:2344-2348`, restore tanpa validasi 4896, import beda-nilai diam 3597/3727; uji terima §2.6 membuktikan penutupan | §1, §2.6 |
| Security Architect — Default deny, least privilege, defense in depth | whitelist akses; jangan andalkan satu lapis | Gate batch = gate input existing; detail `existing` hanya role input; agregat sensitif (barang masuk, ORS pending) masuk overview ter-gate, endpoint raw tidak dilonggarkan; inkonsistensi report monthly/export ditandai untuk keputusan owner | §2.1, §3.2, §3.4; gate `main.go:4496,4732,4748,5480` |
| Security Architect — Fail securely | error tidak membocorkan internal | Pesan 409 berisi data operasional yang memang boleh dilihat role itu (nilai tercatat), tanpa path/stack/internal; `existing` tanpa field sensitif | §2.1 |
| Security Architect — Business logic flaws | race condition/TOCTOU, workflow bypass | Dicek: mutex global menutup race duplikat; bypass yang tersisa = restore & data basi UI — keduanya ditutup rancangan (validasi restore, refresh pre-check + 409) | §0, §2.3, §2.5 |

---

## 5. Urutan implementasi yang disarankan (integrator)

1. Error bertipe di `calc` + 409 terstruktur (tunggal & preview) + UI `api()` meneruskan
   `code/existing`. Kecil, langsung terasa.
2. `POST /api/utility/batch` + UI simpan-semua satu request + penanganan 409 per meter
   (refresh + tombol koreksi).
3. Detail import beda-nilai; paritas validasi koreksi; validasi restore; laporan duplikat
   warisan saat load.
4. Perluas `GET /api/overview?month=` (§3.2) + UI Management; keputusan owner soal gate
   report monthly/export (§3.4) dan batas/budget/min_stock/kalibrasi (§3.3) menyusul.
