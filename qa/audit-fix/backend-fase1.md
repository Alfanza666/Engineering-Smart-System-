# ESS Backend/Security — Spec Patch Fase 1 (H2, H3, H4, H6, M3, M5)

Tanggal audit: 13 Des 2026. Kode yang diaudit: `ess-go/main.go` (6.350 baris, JSON storage).
Dokumen ini **spec untuk integrator** — penulis tidak mengedit `main.go`.
Semua nomor baris = `main.go` saat audit. Rumus terverifikasi (tarif, faktor gas
`0,043506105`, multiply WBP/LWBP 1000, biaya = pemakaian × multiply × tarif di
`applyCost` baris 438) **tidak diubah** oleh patch mana pun di bawah.

## 1. Role + skill

- **Role**: Backend Architect (`~/workspace/custom-skills/agency-agents/engineering/engineering-backend-architect.md`)
  — security-first architecture, API contract governance, observability/audit.
- **Skill 1**: `security-and-hardening` (`~/workspace/custom-skills/security-and-hardening/SKILL.md`)
- **Skill 2**: `api-and-interface-design` (`~/workspace/custom-skills/api-and-interface-design/SKILL.md`)

Pemetaan skill → aturan → keputusan → bukti ada di §9. Bukti grep di §2 dan §10.

## 2. Temuan (hasil grep/baca kode, bukan asumsi)

### H2 — Kalibrasi: status tidak dihitung dari tanggal; alat nonaktif ikut; hitungan notifikasi ≠ jumlah item
- `CalSchedule` (baris 171–179) hanya punya `Period` (`YYYY-MM`) + `Status` teks bebas
  hasil import (`importHandler` case `"calibration"` baris 4260; status kosong → `"This Month"`).
  **Tidak ada tanggal jatuh tempo**, tidak ada status terlambat/jatuh tempo yang dihitung server.
- `GET /api/calibration` (baris 5110) mengembalikan `store.Tools` + `store.CalSched` mentah.
- `Tool.Inactive` ada (baris 163, diisi import tools baris 4255) tapi **tidak pernah dipakai**
  untuk menyaring jadwal: jadwal alat nonaktif tetap tampil dan terhitung.
  `/api/overview` (baris 5083–5097) menghitung `calibration_month` = semua jadwal
  `Period == bulan ini`, termasuk alat nonaktif dan yang sudah selesai.
- Frontend `alertsData()` (baris 2142–2156): kalibrasi hanya yang `period === bulan ini`
  (jadwal bulan lalu yang terlambat **hilang** dari notifikasi), digabung jadi 1 baris grup.
  Lonceng `bellDot` (baris 2177) dan badge sidebar `ac` (baris 1907) = `alertsData().length`
  = jumlah **grup**, bukan jumlah item (mis. 5 alat terlambat + 3 stok kosong tampil sebagai "2").
  Kartu Beranda `alertCount` (baris 2173) = `berandaAlerts(list).length`, terpotong maks 2.
- `loadCalibration()` (baris 2893) menampilkan `x.status` mentah dengan pill `wait` untuk semua.

### H3 — Meter mundur: sebagian sudah ditolak, tapi tidak ada alur reset; jalur lain bisa menghasilkan negatif
- Sudah benar: `calc()` (baris 479) menolak `value < 0` (baris 489), menolak flow meter
  `value < prev` ("angka meter lebih kecil dari angka sebelumnya", baris 564) dan
  `value >` reading sesudahnya. Jadi 466,3 → 100 lewat `POST /api/utility`,
  `/api/utility/batch`, `/api/utility/preview`, import `utility` **sudah ditolak 400**.
- **Tidak ada alur meter diganti/reset**: meter fisik diganti (angka mulai dari kecil)
  tidak bisa dicatat sama sekali kecuali koreksi manual yang juga ditolak
  (`/api/utility/{id}/correct` baris 5131 menolak koreksi < reading sebelumnya).
- Jalur yang masih bisa menghasilkan pemakaian/biaya negatif:
  1. `PUT /api/config/meters/{id}/initial` (baris 4694): initial boleh lebih besar dari
     reading pertama → `recalcMeter` (baris 598) menghitung `Usage = Value - prev` negatif,
     `applyCost` menghasilkan biaya negatif. Initial juga hanya diblokir untuk LPG (id 2),
     padahal Solar (id 3) juga tipe Usage.
  2. Koreksi reading pertama: hanya dicek terhadap reading tetangga, **bukan terhadap
     `Meter.Initial`** → koreksi di bawah initial = usage negatif.
  3. `POST /api/restore` (baris 5370): hanya cek admin aktif + duplikat; reading dengan
     `usage`/`cost`/`value` negatif dan POC negatif diterima apa adanya.
  4. `applyCost`/`recalcMeter` tidak punya invariant `usage >= 0 && cost >= 0`.
- Meter tipe Usage (LPG id 2, Solar id 3): `value` = pemakaian langsung, konsep
  "mundur" tidak berlaku; negatif sudah ditolak `calc`. Patch tidak mengubah ini.

### H4 — Keterlambatan data > 1 hari: tidak ada endpoint/status
- Tidak ada endpoint freshness/staleness. `alertsData()` hanya tahu "meter belum diisi
  **hari ini**"; data terakhir 5 hari lalu tampil sama seperti kemarin.
  `/api/overview` hanya `meters_today`/`poc_today`. `/api/report/daily` (baris 6301)
  memberi warning per tanggal yang diminta, bukan status keterlambatan berjalan.

### H6 — Paksa ganti sandi awal: SUDAH ADA, dengan 3 lubang
Sudah ada (grep `mustChange`): field `Account.MustChange` (baris 46); `auth()` (baris 405)
menolak 403 semua path kecuali `/api/change-password` + `/api/logout` bila `MustChange`;
dibuat `true` saat buat user (baris 4800), import user (baris 4940), reset admin
(baris 4856, sesi user dicabut, audit `user_reset-password`); `POST /api/change-password`
(baris 5589) verifikasi sandi lama, min 10, harus beda, lalu `MustChange=false` + audit.
Lubang:
1. **Administrator awal dari `migrateV1()` (±baris 3719) dibuat TANPA `MustChange: true`**
   → sandi awal dari file kredensial berlaku selamanya sampai diganti manual.
2. `GET /api/me` (baris 4677) meng-hardcode `"must_change_password": false`
   (kontrak bohong; saat ini tak terjangkau karena `auth` memblokir, tetap harus jujur).
3. Reset admin tidak mewajibkan/mencatat **alasan** (audit `reason=""`), dan sandi awal
   buat/import min 8 sedangkan reset/ganti min 10 (tidak konsisten).
   `change-password` juga tidak mencabut sesi lain user yang sama.

### M3 — POC negatif/nol: jalur normal SUDAH menolak; restore lolos
- `POST /api/poc` (baris 5907): `PCS <= 0` ditolak 400. Koreksi `/api/poc/{id}/correct`
  (baris 5200): `*PCS <= 0` ditolak. Import `poc` (baris 4062): `pcsF <= 0` gagal per baris.
- Lubang: `POST /api/restore` menerima POC `pcs <= 0`; tidak ada satu fungsi validasi
  bersama sehingga aturan bisa drift antar jalur.

### M5 — Anomali: aturan lonjakan ada tapi bisa dilewati; nilai identik berulang tidak ditandai
- Sudah ada: `calc` menandai `SUSPECT` bila pemakaian > 3× rata-rata 7 pemakaian
  sebelumnya (Usage baris 517–526; flow ±baris 580–588). Solar 22 → 626 lewat
  `POST /api/utility` **seharusnya** SUSPECT (626 > 3×±22). Label UI: `OK`→"Normal",
  `SUSPECT`→"Perlu dicek" (`statusPill` baris 1768).
- Kenapa bisa tampil Normal:
  1. Import `utility-usage` (baris 4143) **bypass `calc`**: status dipaksa `"OK"`.
  2. `recalcMeter` cabang `UsageOnly/LegacyKg` (baris 620–631) **mempertahankan status lama**
     (hanya mengisi bila kosong/BASELINE) → status OK hasil import tidak pernah dievaluasi ulang.
  3. Koreksi nilai Usage (`/api/utility/{id}/correct`) tidak mengevaluasi anomali ulang.
  4. Reading pertama / histori kosong → selalu `OK` (tidak ada pembanding; ini jujur,
     tapi harus dinyatakan, bukan dianggap "Normal terverifikasi").
- Nilai identik berulang (mis. Solar 22, 22, 22 atau angka meter flow diam) tidak
  ditandai sama sekali: usage identik = `OK`/Normal.

## 3. Sebelum → sesudah (ringkas)

| ID | Sebelum | Sesudah |
|---|---|---|
| H2 | Status kalibrasi teks import; terlambat bulan lalu hilang; alat nonaktif terhitung; badge = jumlah grup | Server hitung `computed_status` TERLAMBAT/JATUH_TEMPO/TERJADWAL/SELESAI dari `due_date` (atau akhir periode) vs hari ini WITA; alat nonaktif keluar dari jadwal aktif+notifikasi+overview; `GET /api/notifications` item per entitas, `count == len(items)` |
| H3 | Mundur ditolak tanpa jalan keluar; initial/koreksi/restore bisa negatif | Mundur tetap ditolak kecuali `meter_reset=true` + alasan (role admin/spv/shiftleader) tercatat audit; invariant usage/biaya ≥ 0 di semua jalur |
| H4 | Tidak ada status keterlambatan | `GET /api/data-freshness`: per meter+POC `last_date`, `days_since`, `stale` (>1 hari); masuk notifikasi per item |
| H6 | MustChange ada; admin awal lolos; reset tanpa alasan | Admin awal `MustChange:true`; `/api/me` jujur; reset wajib alasan + audit; min sandi awal 10 seragam; ganti sandi cabut sesi lain |
| M3 | POC ≤0 ditolak di 3 jalur, lolos di restore | Satu `validatePOC` dipakai create/koreksi/import/restore |
| M5 | Lonjakan via import/koreksi = Normal; identik berulang = Normal | Satu `anomalyFor` dipakai calc/recalc/import/koreksi; identik ≥3 hari berurutan → SUSPECT + `anomaly:"IDENTICAL_REPEAT"`; lonjakan → `anomaly:"SPIKE"` |

Keputusan yang perlu konfirmasi owner/integrator (ditandai `// KEPUTUSAN:` di kode):
(a) `due_date` kosong → jatuh tempo = **akhir bulan periode**; (b) JATUH_TEMPO =
0–30 hari ke depan (`calDueSoonDays=30`); (c) kosakata status selesai ORS
(`selesai/done/completed/terkalibrasi/ok/closed`) — status tak dikenal dianggap belum selesai;
(d) reset meter hanya admin/spv/shiftleader; (e) identik ditandai mulai hari ke-3
berurutan dan hanya pemakaian > 0.

## 4. Patch bersama (tempel dulu, dipakai H2/H3/H4/M5)

### 4.1 Field aditif pada struct existing (kompatibel JSON lama)

```go
// Reading (baris 83): tambah 4 field di akhir struct, sebelum kurung tutup.
	Anomaly     string   `json:"anomaly,omitempty"`      // SPIKE | IDENTICAL_REPEAT
	MeterReset  bool     `json:"meter_reset,omitempty"`  // meter diganti/reset beralasan
	ResetReason string   `json:"reset_reason,omitempty"`
	ResetInitial *float64 `json:"reset_initial,omitempty"` // angka awal meter baru (default 0)

// CalSchedule (baris 171): tambah 1 field.
	DueDate string `json:"due_date,omitempty"` // YYYY-MM-DD; kosong = akhir bulan Period
```

### 4.2 Helper tanggal + kalibrasi + freshness + notifikasi

Tempel sesudah `checkDate` (baris 239–252). Semua helper di bawah mengasumsikan
`mu` sudah dipegang pemanggil (pola existing: handler `mu.Lock()` lalu baca store).

```go
// daysBetween: selisih hari b - a untuk tanggal YYYY-MM-DD valid.
func daysBetween(a, b string) int {
	ta, ea := time.Parse("2006-01-02", a)
	tb, eb := time.Parse("2006-01-02", b)
	if ea != nil || eb != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

// KEPUTUSAN: jendela "jatuh tempo" 30 hari; satu konstanta agar mudah diubah owner.
const calDueSoonDays = 30

var calDoneStatus = map[string]bool{
	"selesai": true, "done": true, "completed": true, "complete": true,
	"terkalibrasi": true, "ok": true, "closed": true,
}

// calDueDate: DueDate eksplisit bila valid; selain itu akhir bulan Period.
// KEPUTUSAN: jadwal ORS hanya per bulan, jadi batasnya akhir bulan periode.
func calDueDate(c CalSchedule) string {
	if validDate(c.DueDate) {
		return c.DueDate
	}
	t, err := time.Parse("2006-01", c.Period)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 1, -1).Format("2006-01-02")
}

type calView struct {
	CalSchedule
	DueDate        string `json:"due_date"`
	ComputedStatus string `json:"computed_status"` // TERLAMBAT|JATUH_TEMPO|TERJADWAL|SELESAI
	DaysOverdue    int    `json:"days_overdue"`
	DaysUntilDue   int    `json:"days_until_due"`
	ToolInactive   bool   `json:"tool_inactive"`
}

// calibrationViews: status dihitung server dari tanggal vs hari ini WITA.
// Status import asli (c.Status) TIDAK ditimpa; hasil hitung di computed_status.
func calibrationViews() []calView {
	inactive := map[string]bool{}
	for _, t := range store.Tools {
		if t.Inactive {
			inactive[strings.ToLower(t.Code)] = true
		}
	}
	td := todayWITA()
	out := []calView{}
	for _, c := range store.CalSched {
		due := calDueDate(c)
		v := calView{CalSchedule: c, DueDate: due,
			ToolInactive: inactive[strings.ToLower(c.Code)]}
		if due != "" {
			v.DaysUntilDue = daysBetween(td, due)
			if v.DaysUntilDue < 0 {
				v.DaysOverdue = -v.DaysUntilDue
			}
		}
		switch {
		case calDoneStatus[strings.ToLower(strings.TrimSpace(c.Status))]:
			v.ComputedStatus = "SELESAI"
		case due != "" && due < td:
			v.ComputedStatus = "TERLAMBAT"
		case due != "" && v.DaysUntilDue <= calDueSoonDays:
			v.ComputedStatus = "JATUH_TEMPO"
		default:
			v.ComputedStatus = "TERJADWAL"
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DueDate != out[j].DueDate {
			return out[i].DueDate < out[j].DueDate
		}
		return out[i].Code < out[j].Code
	})
	return out
}
```

### 4.3 Freshness (H4) + notifikasi per item (H2)

```go
type freshnessRow struct {
	MeterID     int    `json:"meter_id"` // 0 = POC
	Name        string `json:"name"`
	LastDate    string `json:"last_date"` // "" bila belum pernah ada data
	DaysSince   *int   `json:"days_since"`
	MissingToday bool  `json:"missing_today"`
	Stale       bool   `json:"stale"` // data terakhir > 1 hari lalu (atau belum ada)
}

// dataFreshness: keterlambatan dihitung dari tanggal data terakhir vs hari
// ini WITA. Stale = belum ada data kemarin maupun hari ini (days_since > 1).
func dataFreshness() []freshnessRow {
	td := todayWITA()
	last := map[int]string{}
	for _, r := range store.Readings {
		if r.Date > last[r.MeterID] {
			last[r.MeterID] = r.Date
		}
	}
	out := []freshnessRow{}
	for _, m := range meters {
		row := freshnessRow{MeterID: m.ID, Name: m.Name, LastDate: last[m.ID],
			MissingToday: last[m.ID] != td, Stale: true}
		if row.LastDate != "" {
			d := daysBetween(row.LastDate, td)
			row.DaysSince = &d
			row.Stale = d > 1
		}
		out = append(out, row)
	}
	lastPOC := ""
	for _, p := range store.POCs {
		if p.Date > lastPOC {
			lastPOC = p.Date
		}
	}
	row := freshnessRow{MeterID: 0, Name: "POC", LastDate: lastPOC,
		MissingToday: lastPOC != td, Stale: true}
	if lastPOC != "" {
		d := daysBetween(lastPOC, td)
		row.DaysSince = &d
		row.Stale = d > 1
	}
	return append(out, row)
}

type notifItem struct {
	Kind  string `json:"kind"`
	Ref   string `json:"ref"`
	Title string `json:"title"`
	Meta  string `json:"meta"`
	Go    string `json:"go"`
}

// notificationItems: SATU item per entitas (1 alat terlambat = 1 item, dst).
// Invariant: count respons == len(items); tidak ada penggabungan grup.
func notificationItems() []notifItem {
	td := todayWITA()
	out := []notifItem{}
	for _, v := range calibrationViews() {
		if v.ToolInactive {
			continue // alat nonaktif keluar dari notifikasi
		}
		if v.ComputedStatus == "TERLAMBAT" {
			out = append(out, notifItem{"kalibrasi_terlambat", v.Code,
				v.Code + " kalibrasi terlambat " + strconv.Itoa(v.DaysOverdue) + " hari",
				v.Name + ", jatuh tempo " + v.DueDate, "kalibrasi"})
		} else if v.ComputedStatus == "JATUH_TEMPO" {
			out = append(out, notifItem{"kalibrasi_jatuh_tempo", v.Code,
				v.Code + " kalibrasi jatuh tempo " + v.DueDate,
				v.Name, "kalibrasi"})
		}
	}
	for _, f := range dataFreshness() {
		if f.Stale {
			meta := "belum ada data tercatat"
			if f.LastDate != "" {
				meta = "data terakhir " + f.LastDate
			}
			out = append(out, notifItem{"data_terlambat", strconv.Itoa(f.MeterID),
				f.Name + " data terlambat lebih dari 1 hari", meta, "monitoring"})
		} else if f.MissingToday {
			out = append(out, notifItem{"belum_diisi", strconv.Itoa(f.MeterID),
				f.Name + " belum diisi hari ini", "data terakhir " + f.LastDate, "utility-input"})
		}
	}
	for _, r := range store.Readings {
		if r.Status == "SUSPECT" && r.Date >= td[:8]+"01" {
			out = append(out, notifItem{"anomali", strconv.Itoa(r.ID),
				r.Meter + " pemakaian perlu dicek " + r.Date,
				"pemakaian " + fmtNum(r.Usage) + " " + r.Unit, "utility-riwayat"})
		}
	}
	for _, is := range store.Issues {
		if is.Status == "PENDING" {
			out = append(out, notifItem{"good_issue_pending", strconv.Itoa(is.ID),
				"Good Issue menunggu: " + is.Material,
				fmtNum(is.Qty) + ", " + fmtRp(is.Amount), "sparepart-riwayat"})
		}
	}
	for _, m := range store.Materials {
		if !m.Inactive && m.Stock <= 0 {
			out = append(out, notifItem{"stok_kosong", m.Code,
				"Stok kosong: " + m.Name, m.Code, "sparepart"})
		}
	}
	return out
}
```

Catatan: jendela anomali di notifikasi = bulan berjalan (sebelumnya frontend 7 hari,
baris 2152). Samakan salah satu; yang penting per item. `r.Meter` bisa kosong pada
data lama — integrator isi dari `meterByID(r.MeterID).Name` bila kosong.

### 4.4 Endpoint baru (tempel di `registerBackend`, sesudah `/api/calibration`)

```go
	mux.HandleFunc("/api/data-freshness", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		rows := dataFreshness()
		stale := 0
		for _, x := range rows {
			if x.Stale {
				stale++
			}
		}
		writeJSON(w, 200, map[string]any{"date": todayWITA(), "stale_count": stale, "items": rows})
	})
	mux.HandleFunc("/api/notifications", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		items := notificationItems()
		writeJSON(w, 200, map[string]any{"date": todayWITA(), "count": len(items), "items": items})
	})
```

Kontrak frontend (pemilik UI): badge lonceng + sidebar + judul Peringatan memakai
`count` dari `/api/notifications`; daftar lonceng/halaman Peringatan merender `items`
apa adanya. Kartu Beranda boleh menampilkan maks 2 baris, tapi angka hitungannya
tetap `count` total, bukan jumlah baris yang tampil. `alertsData()` grup lama dihapus
atau hanya jadi fallback offline dengan label berbeda — tidak boleh dua sumber hitungan.

## 5. H2 — Patch kalibrasi

Ganti handler `GET /api/calibration` (baris 5110–5130) dengan versi terhitung.
Field lama `tools`, `schedule`, `tools_total_ors`, `note` dipertahankan (aditif);
`schedule` kini berisi `calView` (field lama + `due_date`, `computed_status`,
`days_overdue`, `days_until_due`, `tool_inactive`). Jadwal alat nonaktif tetap
dikirim dengan `tool_inactive:true` agar bisa ditampilkan terpisah/diredupkan,
tetapi **tidak** masuk `summary`, notifikasi, dan overview.

```go
	mux.HandleFunc("/api/calibration", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		tools := store.Tools
		if tools == nil {
			tools = []Tool{}
		}
		sched := calibrationViews()
		summary := map[string]int{"terlambat": 0, "jatuh_tempo": 0, "terjadwal": 0, "selesai": 0, "alat_nonaktif": 0}
		for _, v := range sched {
			if v.ToolInactive {
				summary["alat_nonaktif"]++
				continue
			}
			switch v.ComputedStatus {
			case "TERLAMBAT":
				summary["terlambat"]++
			case "JATUH_TEMPO":
				summary["jatuh_tempo"]++
			case "SELESAI":
				summary["selesai"]++
			default:
				summary["terjadwal"]++
			}
		}
		writeJSON(w, 200, map[string]any{"tools": tools, "schedule": sched, "summary": summary,
			"date": todayWITA(),
			"tools_total_ors": 154, "note": "Master tools lengkap 154 alat menunggu ekspor ORS owner; yang tampil adalah data terimport."})
	})
```

Overview (baris 5083–5097): ganti hitungan `calMonth` agar alat nonaktif/selesai keluar
dan terlambat terlihat. Tambah field aditif `calibration_overdue`, `calibration_due_soon`.

```go
		calMonth, calOverdue, calDueSoon := 0, 0, 0
		for _, v := range calibrationViews() {
			if v.ToolInactive || v.ComputedStatus == "SELESAI" {
				continue
			}
			if v.Period == month {
				calMonth++
			}
			if v.ComputedStatus == "TERLAMBAT" {
				calOverdue++
			}
			if v.ComputedStatus == "JATUH_TEMPO" {
				calDueSoon++
			}
		}
		// di map respons tambahkan:
		// "calibration_overdue": calOverdue, "calibration_due_soon": calDueSoon,
```

Import kalibrasi (case `"calibration"`, baris 4260): terima kolom opsional
`due_date`/`tanggal_jatuh_tempo`, validasi format; periode wajib `YYYY-MM` valid
(sekarang hanya cek panjang 7 — `2026-13` lolos).

```go
				if _, perr := time.Parse("2006-01", period); perr != nil || code == "" || name == "" {
					add(rn, "gagal", "periode/kode/nama jadwal tidak valid")
					continue
				}
				due := cell(row, h, "due_date", "tanggal_jatuh_tempo", "jatuh_tempo")
				if due != "" && !validDate(due) {
					add(rn, "gagal", "tanggal jatuh tempo tidak valid")
					continue
				}
				// ... pada append CalSchedule tambahkan: DueDate: due,
```

Frontend `loadCalibration` (baris 2905): pill dari `computed_status`
(TERLAMBAT→`bad` "Terlambat N hari", JATUH_TEMPO→`warn` "Jatuh tempo <due_date>",
SELESAI→`ok`, TERJADWAL→`wait`), baris `tool_inactive` disembunyikan dari daftar
jadwal aktif (atau seksi terpisah "Alat tidak aktif"). `calSub` memakai `summary`.

## 6. H3 + M5 — Anomali bersama, reset meter, invariant negatif

### 6.1 Satu fungsi anomali (aturan lonjakan existing dipertahankan)

Tempel sebelum `calc` (baris 479). `prior` = reading meter sama sebelum tanggal ini,
urut tanggal naik, hanya yang sebanding (Usage: semua; flow: bukan UsageOnly/LegacyKg).

```go
// anomalyFor: SPIKE = aturan existing (>3x rata-rata 7 pemakaian sebelumnya,
// tidak diubah). IDENTICAL_REPEAT = pemakaian >0 identik 3 hari kalender
// berurutan (hari ini + 2 hari sebelumnya). Histori kosong = tidak ada
// pembanding, status pemanggil yang menentukan (OK/BASELINE), bukan anomali.
func anomalyFor(prior []Reading, date string, usage float64) string {
	if len(prior) > 0 {
		from := len(prior) - 7
		if from < 0 {
			from = 0
		}
		sum, n := 0.0, 0
		for _, r := range prior[from:] {
			sum += r.Usage
			n++
		}
		if avg := sum / float64(n); avg > 0 && usage > 3*avg {
			return "SPIKE"
		}
	}
	if usage > 0 && len(prior) >= 2 {
		p1, p2 := prior[len(prior)-1], prior[len(prior)-2]
		if round(p1.Usage) == round(usage) && round(p2.Usage) == round(usage) &&
			daysBetween(p1.Date, date) == 1 && daysBetween(p2.Date, date) == 2 {
			return "IDENTICAL_REPEAT"
		}
	}
	return ""
}

// validateReadingInvariant: pagar terakhir semua jalur simpan.
func validateReadingInvariant(r Reading) string {
	if !finite(r.Value) || r.Value < 0 || !finite(r.Usage) || r.Usage < 0 {
		return "pemakaian tidak boleh negatif"
	}
	if r.Cost != nil && (!finite(*r.Cost) || *r.Cost < 0) {
		return "biaya tidak boleh negatif"
	}
	return ""
}
```

### 6.2 `calc` → `calcEx` dengan reset; `calc` lama jadi pembungkus

Tanda tangan baru + perubahan di badan `calc` (baris 479–595). Pemanggil lama
(preview, utility, batch, import utility) tetap memakai `calc(...)` kecuali yang
meneruskan reset. Di cabang Usage (id 2/3) reset ditolak (bukan meter kumulatif).
Di cabang flow: bila `reset != nil`, lewati cek `value < prev`, pemakaian dihitung
dari `resetInitial`; cek terhadap reading sesudahnya tetap berlaku.

```go
type meterResetInput struct {
	Reason  string
	Initial *float64 // angka awal meter baru; nil = 0
}

func calc(meterID int, date string, value float64) (Reading, string) {
	return calcEx(meterID, date, value, nil)
}

func calcEx(meterID int, date string, value float64, reset *meterResetInput) (Reading, string) {
	// ... badan calc existing, dengan 4 perubahan:
	// (1) cabang Usage (meterID 2/3), di awal:
	//     if reset != nil { return Reading{}, "meter tipe pemakaian langsung tidak memakai reset meter" }
	//     status/anomaly dari anomalyFor(priorNaik, date, value):
	//     priorNaik = prior yang sudah dikumpulkan, urut tanggal NAIK
	//     (existing mengurut turun untuk hist; ubah ke naik, ambil 7 terakhir di anomalyFor).
	// (2) cabang flow, ganti blok `if value < prev { return ... }` menjadi:
	//     resetInitial := 0.0
	//     if reset != nil {
	//         if len(strings.TrimSpace(reset.Reason)) < 5 {
	//             return Reading{}, "alasan meter diganti/reset wajib diisi, minimal 5 karakter"
	//         }
	//         if reset.Initial != nil {
	//             resetInitial = *reset.Initial
	//         }
	//         if !finite(resetInitial) || resetInitial < 0 || value < resetInitial {
	//             return Reading{}, "angka meter baru tidak boleh lebih kecil dari angka awal meter baru"
	//         }
	//         prev = resetInitial
	//         baseline = false
	//     } else if value < prev {
	//         return Reading{}, "angka meter lebih kecil dari angka sebelumnya; bila meter diganti/reset, gunakan alur meter diganti dengan alasan"
	//     }
	// (3) status flow: baseline→BASELINE; reset→RESET; anomaly!=""→SUSPECT
	//     (anomaly tetap dicatat di r.Anomaly walau status RESET/BASELINE).
	//     Reading diisi: MeterReset: reset != nil, ResetReason, ResetInitial.
	// (4) sebelum return di kedua cabang:
	//     if e := validateReadingInvariant(r); e != "" { return Reading{}, e }
}
```

Contoh 466,3 → 100: tanpa reset ditolak 400 (perilaku existing, pesan kini menyebut
alur reset). Dengan `meter_reset:true, reset_reason:"meter diganti …", reset_initial:0`
→ usage = 100, status `RESET` (atau `SUSPECT` bila juga SPIKE), tercatat audit.

### 6.3 Input API menerima reset (utility, batch, preview)

`POST /api/utility` (baris 5757) dan item `POST /api/utility/batch` (baris 5806):
tambah field `meter_reset bool`, `reset_reason string`, `reset_initial *float64`.
KEPUTUSAN role: reset hanya `admin/spv/shiftleader`; operator yang mengirim
`meter_reset:true` ditolak 403. Audit `buat_reading` sudah menyimpan reading utuh
(termasuk field reset) — tambahkan reason audit = `reset_reason` bila reset.

```go
		var in struct {
			MeterID      int      `json:"meter_id"`
			Date         string   `json:"date"`
			Value        float64  `json:"value"`
			MeterReset   bool     `json:"meter_reset"`
			ResetReason  string   `json:"reset_reason"`
			ResetInitial *float64 `json:"reset_initial"`
		}
		// sesudah decode, sebelum calc:
		var reset *meterResetInput
		if in.MeterReset {
			if u.Role != "admin" && u.Role != "spv" && u.Role != "shiftleader" {
				errJSON(w, 403, "meter diganti/reset hanya bisa dicatat SPV, Shift Leader, atau Administrator")
				return
			}
			reset = &meterResetInput{Reason: in.ResetReason, Initial: in.ResetInitial}
		}
		x, e := calcEx(in.MeterID, in.Date, in.Value, reset)
```

Pola sama per item batch (field di struct item; satu item reset tanpa hak → seluruh
batch ditolak, konsisten atomik existing). Preview (baris 5734): terima query
`meter_reset=1&reset_reason=…&reset_initial=…` agar pratinjau sama dengan simpan.

### 6.4 `recalcMeter` mengevaluasi ulang anomali + menolak negatif

Ubah tanda tangan `func recalcMeter(meterID int) bool` (false = invariant dilanggar,
pemanggil wajib rollback dari snapshot dan balas 400). Pemanggil existing:
import utility (4059), config initial (4749), koreksi (5186), utility (5792), batch (5885).

Perubahan badan (baris 598–660):
- Cabang `UsageOnly/LegacyKg`: **hapus** pelestarian status lama; hitung
  `r.Anomaly = anomalyFor(histReadings, r.Date, r.Usage)`, status `SUSPECT` bila
  anomaly, selain itu `OK`. `histReadings` = reading sebanding sebelumnya (naik).
- Cabang flow: bila `r.MeterReset`, `prev` untuk baris ini = `*r.ResetInitial` (atau 0),
  status dasar `RESET`; sesudahnya `prev = r.Value` seperti biasa. Baseline tetap.
  Anomaly dievaluasi untuk semua baris non-baseline.
- Setiap baris sesudah `applyCost`: `if validateReadingInvariant(*r) != "" { return false }`.
- `applyCost` sendiri tidak diubah rumusnya.

Pola pemanggil (contoh koreksi; pola sama di 5 pemanggil, sesuaikan pesan):

```go
			snap := snapshot()
			// ... ubah data ...
			if !recalcMeter(rd.MeterID) {
				store = snap
				errJSON(w, 400, "perubahan menghasilkan pemakaian/biaya negatif, ditolak")
				return
			}
```

Import utility: `recalcMeter` false → baris-baris meter itu ditandai gagal dan
transaksi import di-rollback (jangan simpan sebagian meter yang negatif).

### 6.5 Tutup jalur negatif lain

Config initial (baris 4694): blokir id 2 **dan 3** (tipe Usage); tolak initial yang
melebihi reading flow pertama meter itu.

```go
		if id == 2 || id == 3 {
			errJSON(w, 400, "meter tipe pemakaian langsung (LPG/Solar) tidak memakai angka awal meter")
			return
		}
		// di dalam mu.Lock, sebelum menulis config:
		if in.Initial != nil {
			first := ""
			var firstVal float64
			for _, rd := range store.Readings {
				if rd.MeterID == id && !rd.UsageOnly && !rd.LegacyKg && !rd.MeterReset &&
					(first == "" || rd.Date < first) {
					first, firstVal = rd.Date, rd.Value
				}
			}
			if first != "" && *in.Initial > firstVal {
				errJSON(w, 400, "angka awal lebih besar dari angka meter pertama tercatat, pemakaian akan negatif")
				return
			}
		}
```

Koreksi reading (baris 5131): tambah cek terhadap initial untuk reading flow pertama,
dan sesudah `recalcMeter` invariant seperti §6.4 (anomali otomatis terevaluasi).
Koreksi nilai Usage kini ikut terevaluasi karena recalc cabang Usage diperbaiki.

Import `utility-usage` (baris 4143): jangan paksa `Status:"OK"`. Sesudah append semua
baris, panggil `recalcMeter(mid)` untuk tiap meter tersentuh (seperti import utility)
sehingga SPIKE/IDENTICAL_REPEAT terpasang; tolak `usage > 10000` menyamai `calc`
cabang Usage; `usage == 0` tetap diterima (hari tanpa pemakaian sah) tapi identik
0 tidak ditandai (keputusan §3e).

Restore (baris 5370): validasi isi sebelum mengganti store (lihat juga M3 §7).

```go
		for _, rd := range restored.Readings {
			if e := validateReadingInvariant(rd); e != "" || !validDate(rd.Date) {
				errJSON(w, 400, "backup berisi reading tidak valid ("+e+"); restore ditolak, data lama utuh")
				return
			}
		}
```

Data lama yang sudah terlanjur Normal padahal lonjakan: tambah endpoint sekali jalan
`POST /api/admin/recalc-anomaly` (admin saja, audit `recalc_anomaly`, snapshot/rollback)
yang menjalankan `recalcMeter` untuk meter 1–5 lalu persist. Jalankan sekali sesudah
deploy dengan backup dulu; hasil dilaporkan jumlah SUSPECT sebelum/sesudah.

## 7. H6 + M3 — Sandi awal, reset ber-audit, POC satu validasi

### 7.1 H6 patch (yang sudah ada tidak ditulis ulang)

1. `migrateV1` admin awal: `MustChange: true` pada literal `Account{...}`.
   Konsekuensi: instalasi baru wajib ganti sandi sebelum endpoint lain bisa dipakai
   (sudah ditegakkan `auth` baris 405). Instalasi existing tidak terpengaruh
   (blok hanya jalan bila `len(store.Users)==0`).
2. `/api/me` jujur: tambah field `MustChange` ke `User` (baris 31), isi di `auth()`
   (`User{..., MustChange: a.MustChange}`) dan login; `/api/me` memakai `u.MustChange`.
3. Reset admin wajib alasan + audit memuat alasan; sandi awal seragam min 10
   (buat user baris 4789 dan import user: ubah `< 8` → `< 10` + pesan).
4. `change-password`: cabut sesi lain user yang sama (sesi saat ini dipertahankan).

```go
		// /api/users/{username}/reset-password (baris 4847): struct + validasi
			var in struct {
				Password string `json:"password"`
				Reason   string `json:"reason"`
			}
			if !decode(w, r, &in) {
				return
			}
			if len(in.Password) < 10 {
				errJSON(w, 400, "kata sandi minimal 10 karakter")
				return
			}
			if len(strings.TrimSpace(in.Reason)) < 5 {
				errJSON(w, 400, "alasan reset kata sandi wajib diisi, minimal 5 karakter")
				return
			}
		// audit existing diganti reason-nya (baris ±4867):
		//   reason := ""
		//   if action == "reset-password" { reason = strings.TrimSpace(in.Reason) }
		//   audit(u.Email, "user_"+action, "user:"+username, reason, before, publicUser(*a))
		// Catatan: `in` hanya ada di case reset-password; deklarasikan
		// `resetReason := ""` sebelum switch dan isi di dalam case.
```

```go
		// akhir /api/change-password, sesudah persistOrRollback sukses:
		cur := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		sessMu.Lock()
		for t, s := range sessions {
			if s.user.Email == u.Email && t != cur {
				delete(sessions, t)
			}
		}
		sessMu.Unlock()
```

Tidak diubah: hash PBKDF2 existing, rate-limit login 5/15 menit, pencabutan sesi
saat reset/disable, `publicUser` tanpa `pass_hash`.

### 7.2 M3 satu validasi POC

```go
// validatePOC: satu aturan untuk create/koreksi/import/restore.
func validatePOC(pcs int, weight *float64) string {
	if pcs <= 0 || pcs > 10000000 {
		return "hasil produksi harus lebih dari 0 dan wajar"
	}
	if weight != nil && (!finite(*weight) || *weight <= 0 || *weight > 10) {
		return "berat per pcs harus lebih dari 0 dan wajar"
	}
	return ""
}
```

Pakai di: `POST /api/poc` (ganti dua cek existing), koreksi POC (pesan boleh tetap
"pcs koreksi dan alasan wajib diisi" bila `in.PCS==nil`/alasan kosong; nilai dicek
`validatePOC`), import `poc` (`pcsF` harus bilangan bulat lalu `validatePOC(int(pcsF), nil)`),
dan restore:

```go
		for _, pc := range restored.POCs {
			if e := validatePOC(pc.PCS, pc.Weight); e != "" || !validDate(pc.Date) {
				errJSON(w, 400, "backup berisi POC tidak valid ("+e+"); restore ditolak, data lama utuh")
				return
			}
		}
```

## 8. Uji API (curl) per kasus

Prasyarat: server uji dengan data uji (bukan produksi), token admin `$TA`,
operator `$TO`, spv `$TS`. Tanggal dinamis WITA agar tidak basi.

```bash
ESS=http://localhost:3200
TODAY=$(TZ=Asia/Makassar date +%F)
YEST=$(TZ=Asia/Makassar date -d yesterday +%F)
D3=$(TZ=Asia/Makassar date -d '3 days ago' +%F)
auth() { echo "Authorization: Bearer $1"; }
```

### H2 kalibrasi + notifikasi
```bash
# Siapkan lewat import (admin): alat aktif jatuh tempo kemarin, alat nonaktif
# jatuh tempo kemarin, alat aktif jatuh tempo besok.
# tools: code;name;active  ->  AUP-1;Timer;ya / AUP-2;Timer Lama;tidak / AUP-3;Timbangan;ya
# calibration: period;code;name;status;due_date
#   <bulan lalu>;AUP-1;Timer;This Month;<kemarin>
#   <bulan lalu>;AUP-2;Timer Lama;This Month;<kemarin>
#   <bulan ini>;AUP-3;Timbangan;This Month;<besok>
curl -s -H "$(auth $TA)" $ESS/api/calibration | jq '.summary, [.schedule[]|{code,computed_status,days_overdue,tool_inactive}]'
# Harap: summary.terlambat=1 (AUP-1), jatuh_tempo=1 (AUP-3), alat_nonaktif=1;
# AUP-2 computed TERLAMBAT tapi tool_inactive=true dan tidak masuk summary/notifikasi.
curl -s -H "$(auth $TA)" $ESS/api/notifications | jq '{count, n:(.items|length), cal:[.items[]|select(.kind|startswith("kalibrasi"))]}'
# Harap: count == n; item kalibrasi tepat 2 (AUP-1 terlambat, AUP-3 jatuh tempo), AUP-2 absen.
```

### H3 meter mundur + reset + negatif
```bash
# Prasyarat data uji: PDAM (id 1) kemarin = 466.3
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TO)" -H 'Content-Type: application/json' \
  -d "{\"meter_id\":1,\"date\":\"$TODAY\",\"value\":100}" $ESS/api/utility
# Harap: 400 (mundur tanpa reset)
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TO)" -H 'Content-Type: application/json' \
  -d "{\"meter_id\":1,\"date\":\"$TODAY\",\"value\":100,\"meter_reset\":true,\"reset_reason\":\"meter diganti baru\"}" $ESS/api/utility
# Harap: 403 (operator tidak boleh reset)
curl -s -H "$(auth $TS)" -H 'Content-Type: application/json' \
  -d "{\"meter_id\":1,\"date\":\"$TODAY\",\"value\":100,\"meter_reset\":true,\"reset_reason\":\"meter diganti baru\",\"reset_initial\":0}" \
  $ESS/api/utility | jq '{usage,cost,status,meter_reset}'
# Harap: 201, usage=100, cost>=0, status RESET (atau SUSPECT bila SPIKE), meter_reset=true
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TO)" -H 'Content-Type: application/json' \
  -d "{\"meter_id\":3,\"date\":\"$TODAY\",\"value\":-5}" $ESS/api/utility
# Harap: 400 (pemakaian negatif)
curl -s -o /dev/null -w '%{http_code}\n' -X PUT -H "$(auth $TA)" -H 'Content-Type: application/json' \
  -d '{"initial":99999,"source":"uji"}' $ESS/api/config/meters/1/initial
# Harap: 400 (initial di atas reading pertama -> negatif dicegah)
```

### H4 freshness
```bash
curl -s -H "$(auth $TA)" $ESS/api/data-freshness | jq '.date,.stale_count,[.items[]|{name,last_date,days_since,stale}]'
# Harap: meter/POC yang data terakhirnya <= 2 hari lalu stale=true;
# kemarin saja (belum hari ini) stale=false, missing_today=true.
# Item data_terlambat di /api/notifications tepat sejumlah stale_count.
```

### H6 sandi awal + reset ber-audit
```bash
# Buat user uji, login dengan sandi awal -> token $TU, must_change_password=true
curl -s -H "$(auth $TA)" -H 'Content-Type: application/json' \
  -d '{"username":"uji01","name":"Uji","role":"operator","password":"awal-uji-123"}' $ESS/api/users
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TU)" $ESS/api/meters   # Harap: 403
curl -s -H "$(auth $TU)" -H 'Content-Type: application/json' \
  -d '{"old_password":"awal-uji-123","new_password":"baru-uji-456"}' $ESS/api/change-password
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TU)" $ESS/api/meters   # Harap: 200
# Reset tanpa alasan -> 400; dengan alasan -> 200, sesi lama mati, audit beralasan
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TA)" -H 'Content-Type: application/json' \
  -d '{"password":"reset-uji-789"}' $ESS/api/users/uji01/reset-password
curl -s -H "$(auth $TA)" -H 'Content-Type: application/json' \
  -d '{"password":"reset-uji-789","reason":"lupa kata sandi"}' $ESS/api/users/uji01/reset-password
curl -s -o /dev/null -w '%{http_code}\n' -H "$(auth $TU)" $ESS/api/meters   # Harap: 401
curl -s -H "$(auth $TA)" "$ESS/api/audit?limit=5" | jq '[.[]|select(.action=="user_reset-password")|{actor,entity,reason}]'
# Harap: reason="lupa kata sandi", tanpa hash/sandi di audit.
```

### M3 POC
```bash
for pcs in 0 -100; do
curl -s -o /dev/null -w "$pcs %{http_code}\n" -H "$(auth $TO)" -H 'Content-Type: application/json' \
  -d "{\"date\":\"$TODAY\",\"pcs\":$pcs}" $ESS/api/poc
done
# Harap: 400 dan 400. Koreksi ke 0 dan import pcs 0/-1 juga ditolak/gagal per baris.
```

### M5 anomali
```bash
# Prasyarat: Solar (id 3) 3 hari sebelumnya 22, 21, 22 (rata-rata ±21,7)
curl -s -H "$(auth $TO)" -H 'Content-Type: application/json' \
  -d "{\"meter_id\":3,\"date\":\"$TODAY\",\"value\":626}" $ESS/api/utility | jq '{usage,status,anomaly}'
# Harap: 201, status SUSPECT, anomaly SPIKE (bukan Normal)
# Jalur import utility-usage dengan nilai lonjakan yang sama pada tanggal lain
# -> baris sukses tapi reading hasil import status SUSPECT (cek GET /api/utility).
# Identik: Solar 22 pada D3, kemarin-lusa, kemarin berurutan -> hari ke-3:
curl -s -H "$(auth $TA)" $ESS/api/utility | jq '[.[]|select(.meter_id==3 and .anomaly=="IDENTICAL_REPEAT")]|length'
# Harap: >=1 sesudah 3 hari identik berurutan; 2 hari identik saja belum ditandai.
```

## 9. Aturan skill → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spec | Bukti |
|---|---|---|---|
| security-and-hardening | "Validate all external input at the system boundary"; "Never trust client-side validation" | Semua penolakan (mundur, negatif, POC ≤0, reset beralasan) di server `calcEx`/`validatePOC`/`validateReadingInvariant`, bukan UI | §6.1–6.5, §7.2; curl H3/M3 |
| security-and-hardening | STRIDE Repudiation → "Audit logging of security events"; "Never log sensitive data" | Reset sandi wajib alasan masuk audit tanpa sandi/hash; reset meter beralasan tercatat di reading+audit | §7.1; curl H6 cek `/api/audit` |
| security-and-hardening | "Check authorization on every request" (A01) | Reset meter dibatasi role server-side (403 operator); endpoint baru tetap `auth()` | §6.3, §4.4; curl H3 403 |
| security-and-hardening | "Write abuse cases next to use cases" | Kasus uji = penyalahgunaan: mundur 466,3→100, POC −100, lonjakan via import, restore berisi negatif | §8 |
| api-and-interface-design | "Prefer Addition Over Modification"; Hyrum's Law | Field/endpoint baru aditif; `status` import tidak ditimpa (`computed_status` terpisah); `calc` lama tetap ada sebagai pembungkus | §4.1, §5, §6.2 |
| api-and-interface-design | "Consistent Error Semantics" (400 validasi, 403 otorisasi, 409 duplikat existing) | Kode status mengikuti peta existing; tidak ada bentuk error baru | §6.3, §8 harapan kode |
| api-and-interface-design | "Validate at Boundaries", internal code trusts types | Satu `anomalyFor`/`validatePOC` di batas masuk + recalc; handler tidak menduplikasi aturan | §6.1, §7.2 |
| Backend Architect (role) | "API Contract Governance… standardize error responses"; "Observability by Design" | Kontrak `count == len(items)` eksplisit; summary kalibrasi + freshness terstruktur per item | §4.3–4.4, §5 |
| Backend Architect (role) | "Security-First Architecture… least privilege" | Lubang admin-awal MustChange ditutup; sesi dicabut saat reset/ganti sandi | §7.1 |

## 10. Bukti audit

- Grep `mustChange`: field baris 46, gate `auth` baris 405, set-true baris 4800/4856/4940,
  clear baris 5626; **tidak ada** pada literal admin `migrateV1` (±3719).
- Grep fungsi: `calc` 479, `recalcMeter` 598, `applyCost` 438, `todayWITA` 229,
  `audit` 3573, `importHandler` 3931, `registerBackend` 4668.
- Endpoint existing hasil grep `HandleFunc`: `/api/calibration` 5110, `/api/utility`
  5757, `/api/utility/batch` 5806, `/api/utility/preview` 5734, `/api/utility/` (correct)
  5131, `/api/poc` 5907, `/api/poc/` (correct) 5200, `/api/users` 4757, `/api/users/`
  4808, `/api/change-password` 5589, `/api/config/meters/` 4694, `/api/restore` 5370,
  `/api/overview` 4951. Belum ada `/api/notifications` dan `/api/data-freshness`.
- Frontend terkait: `alertsData` 2142, `renderAlerts` 2170, `loadCalibration` 2893,
  `statusPill` 1768 (OK→Normal, SUSPECT→Perlu dicek).
- File ini satu-satunya keluaran; `main.go` tidak diubah (integrator yang mengedit).

## 11. Tidak dikerjakan

- Tidak mengedit `main.go`, tidak deploy, tidak menjalankan server/curl ke produksi
  (curl di §8 untuk integrator di server uji).
- Frontend hanya dispesifikasikan kontraknya (badge/item/pill); implementasi UI milik
  agen UI. Tanpa perubahan UI, badge lama masih menghitung grup.
- Tidak mengubah rumus tarif/multiply/faktor gas, skema penyimpanan JSON, atau
  memigrasi data existing (selain endpoint recalc-anomaly sekali jalan §6.5).
- Di luar fase ini: batas harian meter (LIMITS masih 0), master tools 154 alat,
  status kalibrasi "selesai" dari ORS (belum ada alur realisasi di ESS).

## 12. Risiko

- **Definisi jatuh tempo**: jadwal hanya per bulan; akhir-bulan bisa terlambat
  menandai alat yang sebenarnya jatuh tempo awal bulan. Mitigasi: kolom `due_date`
  import; owner konfirmasi keputusan §3a–c sebelum deploy.
- **Kosakata status ORS** belum terverifikasi: status selesai di luar daftar §4.2 akan
  tampil TERLAMBAT. Perlu contoh status nyata dari ekspor ORS owner.
- **Notifikasi per item bisa besar** (stok kosong per material). Itu disengaja agar
  `count == len(items)` jujur; UI boleh mengelompokkan tampilan asal angka = count.
- **`recalcMeter` berubah tanda tangan**: 5 pemanggil wajib diperbarui; yang terlewat
  = gagal kompilasi (bagus, tertangkap `go build`), tapi rollback harus benar agar
  tidak ada simpan sebagian.
- **Reset meter** membuka jalan memalsukan pemakaian rendah; dibatasi role + alasan +
  audit + status RESET terlihat. SPV yang menyalahgunakan tetap mungkin — audit yang
  menahan, bukan pencegahan penuh.
- **Identik 3 hari** bisa false-positive saat produksi stabil; statusnya "Perlu dicek"
  (bukan penolakan), jadi dampaknya hanya peninjauan.
- **Admin awal MustChange**: bila integrator mengandalkan login admin awal tanpa ganti
  sandi untuk QA, alur QA harus ganti sandi dulu; file kredensial tetap 0600.
- Anomali bulan berjalan di notifikasi vs 7 hari di UI lama: samakan jendela agar
  angka tidak berubah-ubah antar layar.
