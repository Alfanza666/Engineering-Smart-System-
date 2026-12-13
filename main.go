package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// User adalah identitas sesi. Email dipertahankan sebagai nama field
// identifier login (sekarang username, bukan email demo) agar handler lama
// tidak berubah; Role memakai kode admin/operator/sparepart.
type User struct {
	Email, Pass, Role, Name string
	MustChange              bool
}

// Account adalah akun nyata tersimpan. PassHash format
// pbkdf2-sha256$iterasi$salt_b64$hash_b64, tidak pernah dikirim ke klien.
type Account struct {
	Username   string `json:"username"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	PassHash   string `json:"pass_hash"`
	Active     bool   `json:"active"`
	CreatedAt  string `json:"created_at"`
	CreatedBy  string `json:"created_by,omitempty"`
	MustChange bool   `json:"must_change_password,omitempty"`
}
type TariffSetting struct {
	Tariff        float64 `json:"tariff"`
	EffectiveFrom string  `json:"effective_from"`
	Source        string  `json:"source"`
	SetBy         string  `json:"set_by"`
	SetAt         string  `json:"set_at"`
}
type TariffHistoryEntry struct {
	MeterID int `json:"meter_id"`
	TariffSetting
}
type BudgetSetting struct {
	Monthly        *float64 `json:"monthly"`
	EffectiveMonth string   `json:"effective_month"`
	Reason         string   `json:"reason"`
	SetBy          string   `json:"set_by"`
	SetAt          string   `json:"set_at"`
}
type Config struct {
	MeterInitial    map[string]float64 `json:"meter_initial,omitempty"`
	MeterInitialSrc map[string]string  `json:"meter_initial_source,omitempty"`
	// Fase 2 M7: riwayat append-only, berlaku prospektif menurut tanggal/bulan.
	TariffHistory []TariffHistoryEntry `json:"tariff_history,omitempty"`
	BudgetHistory []BudgetSetting      `json:"budget_history,omitempty"`
}
type AuditEntry struct {
	ID     int             `json:"id"`
	At     string          `json:"at"`
	Actor  string          `json:"actor"`
	Action string          `json:"action"`
	Entity string          `json:"entity"`
	Reason string          `json:"reason,omitempty"`
	Before json.RawMessage `json:"before,omitempty"`
	After  json.RawMessage `json:"after,omitempty"`
}
type Meter struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Unit   string  `json:"unit"`           // satuan input (LPG: Kg, tipe Usage persis ORS)
	Type   string  `json:"type,omitempty"` // Flow Meter / Usage (ORS)
	Tariff float64 `json:"tariff"`
	// Initial nil = baseline belum ditetapkan; reading pertama menjadi
	// baseline (pemakaian 0, status BASELINE), bukan ditebak dari mock.
	Initial      *float64 `json:"initial"`
	BillingUnit  string   `json:"billing_unit,omitempty"`  // satuan tarif (LPG: Kg)
	Multiply     float64  `json:"multiply,omitempty"`      // faktor meter ORS (WBP/LWBP: 1000)
	ReportUnit   string   `json:"report_unit,omitempty"`   // satuan laporan ORS (LPG: MMBtu)
	ReportFactor float64  `json:"report_factor,omitempty"` // Kg->Mmbtu ORS: 0,043506105
	// Fase 2 M7: terisi bila tarif berasal dari penetapan Administrator.
	TariffEffectiveFrom string `json:"tariff_effective_from,omitempty"`
	TariffSource        string `json:"tariff_source,omitempty"`
}
type Reading struct {
	ID       int     `json:"id"`
	MeterID  int     `json:"meter_id"`
	Meter    string  `json:"name,omitempty"`
	Unit     string  `json:"unit,omitempty"`
	Date     string  `json:"date"`
	Previous float64 `json:"previous"`
	Value    float64 `json:"value"`
	Usage    float64 `json:"usage"` // pemakaian satuan input (LPG: kg langsung, persis ORS)
	// Khusus gas: kg adalah sumber kebenaran; MMBtu = kg x 0,043506105 (ORS).
	UsageKg          *float64 `json:"usage_kg,omitempty"`
	UsageMmbtu       *float64 `json:"usage_mmbtu,omitempty"`
	CostStatus       string   `json:"cost_status,omitempty"`
	LegacyKg         bool     `json:"legacy_kg,omitempty"`
	UsageOnly        bool     `json:"usage_only,omitempty"` // riwayat usage ORS, bukan rantai meter
	Origin           string   `json:"origin,omitempty"`     // mis. ORS_IMPORT
	Cost             *float64 `json:"cost"`
	Status           string   `json:"status"`
	CreatedBy        string   `json:"created_by"`
	CorrectedBy      string   `json:"corrected_by,omitempty"`
	CorrectedAt      string   `json:"corrected_at,omitempty"`
	CorrectionReason string   `json:"correction_reason,omitempty"`
	Anomaly          string   `json:"anomaly,omitempty"` // SPIKE | IDENTICAL_REPEAT
	MeterReset       bool     `json:"meter_reset,omitempty"`
	ResetReason      string   `json:"reset_reason,omitempty"`
	ResetInitial     *float64 `json:"reset_initial,omitempty"`
}
type POC struct {
	ID               int      `json:"id"`
	Date             string   `json:"date"`
	PCS              int      `json:"pcs"`
	Weight           *float64 `json:"weight"`
	Ton              *float64 `json:"ton"`
	CreatedBy        string   `json:"created_by"`
	Warning          *string  `json:"warning,omitempty"`
	CorrectedBy      string   `json:"corrected_by,omitempty"`
	CorrectedAt      string   `json:"corrected_at,omitempty"`
	CorrectionReason string   `json:"correction_reason,omitempty"`
}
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
type Issue struct {
	ID          int      `json:"id"`
	Date        string   `json:"date,omitempty"`
	MaterialID  int      `json:"material_id"`
	Material    string   `json:"material,omitempty"`
	Qty         float64  `json:"qty"`
	Price       float64  `json:"price"`
	Amount      float64  `json:"amount"`
	Store       string   `json:"store"`
	Reason      string   `json:"reason"`
	JobRef      string   `json:"job_ref"`
	Note        string   `json:"note,omitempty"`
	Status      string   `json:"status"`
	RequestedBy string   `json:"requested_by"`
	ApprovedBy  string   `json:"approved_by,omitempty"`
	StockAfter  *float64 `json:"stock_after,omitempty"`
	Origin      string   `json:"origin,omitempty"`
	// Fase 2 H5: persetujuan khusus pengeluaran melebihi stok tersedia.
	StockOverride  bool   `json:"stock_override,omitempty"`
	OverrideReason string `json:"override_reason,omitempty"`
	OverrideBy     string `json:"override_by,omitempty"`
	OverrideAt     string `json:"override_at,omitempty"`
	AmountKnown    bool   `json:"amount_known,omitempty"`
}

// StockIn: Input Barang Masuk. Business rule owner: HANYA Admin Sparepart.
type StockIn struct {
	ID          int     `json:"id"`
	Date        string  `json:"date"`
	MaterialID  int     `json:"material_id"`
	Material    string  `json:"material,omitempty"`
	Qty         float64 `json:"qty"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
	Store       string  `json:"store"`
	Note        string  `json:"note,omitempty"`
	StockAfter  float64 `json:"stock_after"`
	CreatedBy   string  `json:"created_by"`
	AmountKnown bool    `json:"amount_known,omitempty"`
}
type Tool struct {
	ID         int    `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Location   string `json:"location,omitempty"`
	Parameter  string `json:"parameter,omitempty"`
	Brand      string `json:"brand,omitempty"`
	Range      string `json:"range,omitempty"`
	Resolution string `json:"resolution,omitempty"`
	Inactive   bool   `json:"inactive,omitempty"`
	Origin     string `json:"origin,omitempty"`
}
type CalSchedule struct {
	ID       int    `json:"id"`
	Period   string `json:"period"` // YYYY-MM
	Code     string `json:"code"`
	Name     string `json:"name"`
	Location string `json:"location,omitempty"`
	Status   string `json:"status"`
	Origin   string `json:"origin,omitempty"`
	DueDate  string `json:"due_date,omitempty"` // YYYY-MM-DD; kosong = akhir bulan Period
}
type Store struct {
	Version   int           `json:"version"`
	Users     []Account     `json:"users"`
	Config    Config        `json:"config"`
	Audit     []AuditEntry  `json:"audit"`
	Readings  []Reading     `json:"readings"`
	POCs      []POC         `json:"pocs"`
	Materials []Material    `json:"materials"`
	Issues    []Issue       `json:"issues"`
	StockIns  []StockIn     `json:"stock_ins,omitempty"`
	OrsQueue  []OrsSync     `json:"ors_queue,omitempty"`
	Tools     []Tool        `json:"tools,omitempty"`
	CalSched  []CalSchedule `json:"calibration_schedule,omitempty"`
	NextID    int           `json:"next_id"`
}
type session struct {
	user    User
	expires time.Time
}

var (
	mu       sync.Mutex
	store    Store
	dataPath string
	sessMu   sync.RWMutex
	sessions = map[string]session{}
	failMu   sync.Mutex
	failures = map[string][]time.Time{}
	// Master meter ORS (tarif saja). Baseline/initial TIDAK diisi dari mock:
	// Administrator menetapkan lewat /api/config/meters/{id}/initial, atau
	// reading pertama menjadi baseline. LPG tipe Usage: input kg langsung.
	meters = []Meter{
		{ID: 1, Name: "PDAM Produksi", Unit: "M3", Type: "Flow Meter", Tariff: 20000, BillingUnit: "M3", Multiply: 1},
		{ID: 2, Name: "LPG Usage", Unit: "Kg", Type: "Usage", Tariff: 19279, BillingUnit: "Kg", Multiply: 1, ReportUnit: "Mmbtu", ReportFactor: gasMmbtuFactor},
		{ID: 3, Name: "Solar Usage", Unit: "Liter", Type: "Usage", Tariff: 15500, BillingUnit: "Liter", Multiply: 1},
		{ID: 4, Name: "Listrik WBP", Unit: "Kwh", Type: "Flow Meter", Tariff: 1553.67, BillingUnit: "Kwh", Multiply: 1000},
		{ID: 5, Name: "Listrik LWBP", Unit: "Kwh", Type: "Flow Meter", Tariff: 1035.78, BillingUnit: "Kwh", Multiply: 1000},
	}
)

// gasMmbtuFactor: konversi laporan ORS Kg -> MMBtu (Meter Setting ORS).
const gasMmbtuFactor = 0.043506105

func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func round(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10000) / 10000
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// todayWITA: tanggal hari ini zona plant (WITA, UTC+8) agar validasi
// "tidak boleh masa depan" tidak bergantung zona server.
func todayWITA() string {
	return time.Now().UTC().Add(8 * time.Hour).Format("2006-01-02")
}
func validDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Format("2006-01-02") == s
}
func checkDate(s string) string {
	if !validDate(s) {
		return "tanggal tidak valid, gunakan format tanggal yang benar"
	}
	if s > todayWITA() {
		return "tanggal tidak boleh melebihi hari ini"
	}
	if s < "2020-01-01" {
		return "tanggal terlalu lama, periksa lagi tahunnya"
	}
	return ""
}

// ---- Fase 1: kalibrasi terhitung, freshness, notifikasi per item ----
// Helper di bawah mengasumsikan mu dipegang pemanggil.
func daysBetween(a, b string) int {
	ta, ea := time.Parse("2006-01-02", a)
	tb, eb := time.Parse("2006-01-02", b)
	if ea != nil || eb != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

const calDueSoonDays = 30

var calDoneStatus = map[string]bool{
	"selesai": true, "done": true, "completed": true, "complete": true,
	"terkalibrasi": true, "ok": true, "closed": true,
}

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
	ComputedStatus string `json:"computed_status"`
	DaysOverdue    int    `json:"days_overdue"`
	DaysUntilDue   int    `json:"days_until_due"`
	ToolInactive   bool   `json:"tool_inactive"`
}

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
		v := calView{CalSchedule: c, DueDate: due, ToolInactive: inactive[strings.ToLower(c.Code)]}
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

var meterLabelGo = map[int]string{1: "Air PDAM", 2: "Gas LPG", 3: "Solar", 4: "Listrik WBP", 5: "Listrik LWBP"}

type freshnessRow struct {
	MeterID      int    `json:"meter_id"`
	Name         string `json:"name"`
	LastDate     string `json:"last_date"`
	DaysSince    *int   `json:"days_since"`
	MissingToday bool   `json:"missing_today"`
	Stale        bool   `json:"stale"`
}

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
		name := meterLabelGo[m.ID]
		if name == "" {
			name = m.Name
		}
		row := freshnessRow{MeterID: m.ID, Name: name, LastDate: last[m.ID], MissingToday: last[m.ID] != td, Stale: true}
		if row.LastDate != "" {
			d := daysBetween(row.LastDate, td)
			row.DaysSince = &d
			row.Stale = d > 1
		}
		out = append(out, row)
	}
	lastPOC := ""
	for _, pc := range store.POCs {
		if pc.Date > lastPOC {
			lastPOC = pc.Date
		}
	}
	// POC yang belum pernah tercatat bukan data berhenti; baru dihitung
	// terlambat/belum diisi sesudah pernah ada POC tercatat.
	row := freshnessRow{MeterID: 0, Name: "POC", LastDate: lastPOC, MissingToday: lastPOC != td, Stale: false}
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

// namaTampilGo/satuanTampilGo/statusTampilGo: cermin helper klien (L2/L1).
// Normalisasi hanya tampilan; data induk tidak diubah dan merek yang belum
// pasti tidak ditebak (keputusan Gerbang 3, menunggu konfirmasi owner).
var (
	reTildeRange = regexp.MustCompile(`(\d)\s*~\s*(\d)`)
	reDegC       = regexp.MustCompile(`(\d)\s*oC\b`)
	reGrm        = regexp.MustCompile(`(?i)(\d)\s*grm\b`)
	reKg         = regexp.MustCompile(`(\d)\s*(?:Kg|KG)\b`)
	reRangeWord  = regexp.MustCompile(`(?i)\brange\b`)
	reLetterNum  = regexp.MustCompile(`([A-Za-z])(\d)($|[\s,/-])`)
)

func namaTampilGo(s string) string {
	out := s
	kata := [][2]string{
		{"Thermohygrometer", "Termohigrometer"}, {"Thermometer", "Termometer"},
		{"Watter Cooler", "Pendingin air"}, {"Water Cooler", "Pendingin air"},
		{"GURINDA", "GERINDA"}, {"CLEANNING", "CLEANING"},
		{"Mudulation", "Modulation"}, {"Automative", "Automotive"},
		{"Temperature", "Suhu"},
	}
	for _, p := range kata {
		re := regexp.MustCompile(`(?i)\b` + strings.ReplaceAll(p[0], " ", `\s+`) + `\b`)
		out = re.ReplaceAllStringFunc(out, func(m string) string {
			if m == strings.ToUpper(m) && len(m) > 3 {
				return strings.ToUpper(p[1])
			}
			return p[1]
		})
	}
	out = regexp.MustCompile(`(?i)\b(Hanna|Gea)\b`).ReplaceAllStringFunc(out, strings.ToUpper)
	out = reTildeRange.ReplaceAllString(out, "$1–$2")
	out = reDegC.ReplaceAllString(out, "$1 °C")
	out = reGrm.ReplaceAllString(out, "$1 g")
	out = reKg.ReplaceAllString(out, "$1 kg")
	out = reRangeWord.ReplaceAllString(out, "rentang")
	out = reLetterNum.ReplaceAllString(out, "$1 $2")
	return out
}

func satuanTampilGo(u string) string {
	k := strings.TrimSpace(u)
	switch strings.ToLower(k) {
	case "m3":
		return "m³"
	case "kg":
		return "kg"
	case "kwh":
		return "kWh"
	case "liter", "l", "ltr":
		return "Liter"
	case "pcs", "pc":
		return "pcs"
	case "g", "grm", "gram", "gr":
		return "g"
	case "mmbtu":
		return "MMBtu"
	case "%rh":
		return "%RH"
	case "oc", "degc":
		return "°C"
	}
	return k
}

func statusTampilGo(st string) string {
	switch st {
	case "OK":
		return "Normal"
	case "BASELINE":
		return "Angka awal"
	case "SUSPECT", "SPIKE", "IDENTICAL_REPEAT":
		return "Perlu dicek"
	case "PENDING":
		return "Menunggu persetujuan"
	case "APPROVED":
		return "Disetujui"
	case "REJECTED":
		return "Ditolak"
	case "BELUM_DIISI":
		return "Belum diisi"
	case "TERLAMBAT":
		return "Terlambat"
	case "JATUH_TEMPO":
		return "Jatuh tempo"
	case "RESET":
		return "Meter diganti"
	}
	return "Status: " + st
}

// notificationItems: definisi sama dengan antrean "Perlu perhatian" di UI
// (Fase 4) — satu item per entitas, count == len(items) == badge item.
// Lewat batas/perlu dicek bukan antrean. Filter peran sama dengan UI:
// Admin Sparepart tanpa input utility/POC; Operator/SL/SPV hanya
// permintaan sendiri; kalibrasi semua peran (Gerbang 1 H2).
func notificationItems(u User) []notifItem {
	out := []notifItem{}
	lihatInput := u.Role != "sparepart"
	for _, v := range calibrationViews() {
		if v.ToolInactive {
			continue
		}
		if v.ComputedStatus == "TERLAMBAT" {
			out = append(out, notifItem{"kalibrasi_terlambat", v.Code,
				v.Code + " kalibrasi terlambat " + strconv.Itoa(v.DaysOverdue) + " hari",
				namaTampilGo(v.Name) + ", jatuh tempo " + v.DueDate, "kalibrasi?filter=terlambat"})
		} else if v.ComputedStatus == "JATUH_TEMPO" {
			out = append(out, notifItem{"kalibrasi_jatuh_tempo", v.Code,
				v.Code + " kalibrasi jatuh tempo " + v.DueDate, namaTampilGo(v.Name), "kalibrasi?filter=jatuh-tempo"})
		}
	}
	if lihatInput {
		for _, f := range dataFreshness() {
			if f.MeterID == 0 && f.LastDate == "" {
				continue
			}
			tujuan := "utility-input"
			if f.MeterID == 0 {
				tujuan = "poc"
			}
			if f.Stale {
				meta := "belum ada data tercatat"
				if f.LastDate != "" {
					meta = "data terakhir " + f.LastDate
				}
				out = append(out, notifItem{"input_terlambat", strconv.Itoa(f.MeterID),
					f.Name + " input terlambat diisi", meta, tujuan})
			} else if f.MissingToday {
				out = append(out, notifItem{"input_hari_ini", strconv.Itoa(f.MeterID),
					f.Name + " belum diisi hari ini", "data terakhir " + f.LastDate, tujuan})
			}
		}
	}
	for _, is := range store.Issues {
		if is.Status != "PENDING" {
			continue
		}
		if (u.Role == "operator" || u.Role == "shiftleader" || u.Role == "spv") && is.RequestedBy != u.Email {
			continue
		}
		out = append(out, notifItem{"persetujuan", strconv.Itoa(is.ID),
			"Pemakaian sparepart menunggu persetujuan: " + namaTampilGo(is.Material),
			fmtNum(is.Qty) + ", " + fmtRp(is.Amount), "sparepart-riwayat?status=menunggu"})
	}
	reserved := map[int]float64{}
	for _, is := range store.Issues {
		if is.Status == "PENDING" {
			reserved[is.MaterialID] += is.Qty
		}
	}
	for _, m := range store.Materials {
		if m.Inactive || !m.StockSet {
			continue
		}
		avail := m.Stock - reserved[m.ID]
		if avail <= 0 {
			out = append(out, notifItem{"stok_habis", m.Code,
				"Stok habis: " + namaTampilGo(m.Name), m.Code, "sparepart?filter=habis"})
		} else if avail <= 5 {
			out = append(out, notifItem{"stok_menipis", m.Code,
				"Stok menipis: " + namaTampilGo(m.Name),
				"tersedia " + fmtNum(avail) + " " + satuanTampilGo(m.Unit), "sparepart?filter=menipis"})
		}
	}
	return out
}

// anomalyFor: SPIKE aturan existing (>3x rata-rata 7 sebelumnya);
// IDENTICAL_REPEAT pemakaian >0 identik 3 hari kalender berurutan.
// prior urut tanggal naik, hanya reading sebanding sebelum date.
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

func validateReadingInvariant(r Reading) string {
	if !finite(r.Value) || r.Value < 0 || !finite(r.Usage) || r.Usage < 0 {
		return "pemakaian tidak boleh negatif"
	}
	if r.Cost != nil && (!finite(*r.Cost) || *r.Cost < 0) {
		return "biaya tidak boleh negatif"
	}
	return ""
}

func validatePOC(pcs int, weight *float64) string {
	if pcs <= 0 || pcs > 10000000 {
		return "hasil produksi harus lebih dari 0 dan wajar"
	}
	if weight != nil && (!finite(*weight) || *weight <= 0 || *weight > 10) {
		return "berat per pcs harus lebih dari 0 dan wajar"
	}
	return ""
}

// save menulis atomik (tmp+fsync+rename) dengan backup .bak sebelum
// menimpa. Error marshal/tulis TIDAK ditelan: data lama tetap utuh dan
// pemanggil menerima error untuk rollback (B-08/B-12).
func save() error {
	b, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		log.Printf("ESS save: marshal gagal, data lama dipertahankan: %v", err)
		return err
	}
	tmp := dataPath + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if old, err := os.ReadFile(dataPath); err == nil && len(old) > 0 {
		if err := os.WriteFile(dataPath+".bak", old, 0600); err != nil {
			log.Printf("ESS save: backup .bak gagal: %v", err)
		}
	}
	return os.Rename(tmp, dataPath)
}
func snapshot() Store {
	b, _ := json.Marshal(store)
	var s Store
	json.Unmarshal(b, &s)
	return s
}
func persistOrRollback(w http.ResponseWriter, snap Store) bool {
	if err := save(); err != nil {
		store = snap
		log.Printf("ESS save gagal, perubahan dibatalkan: %v", err)
		errJSON(w, 500, "data gagal disimpan di server, perubahan dibatalkan")
		return false
	}
	return true
}
func load() {
	dataPath = os.Getenv("ESS_DATA")
	if dataPath == "" {
		exe, _ := os.Executable()
		dataPath = filepath.Join(filepath.Dir(exe), "ess-data.json")
	}
	b, err := os.ReadFile(dataPath)
	if err == nil && len(strings.TrimSpace(string(b))) > 0 {
		if jerr := json.Unmarshal(b, &store); jerr != nil {
			// B-12: file korup dikarantina, tidak ditimpa kosong diam-diam.
			q := dataPath + ".corrupt-" + time.Now().UTC().Format("20060102-150405")
			if rerr := os.Rename(dataPath, q); rerr != nil {
				log.Fatalf("ESS: file data korup (%v) dan karantina gagal (%v); server berhenti agar data tidak tertimpa", jerr, rerr)
			}
			log.Printf("ESS PERINGATAN: file data korup dikarantina ke %s (%v); mulai dari data kosong, periksa file karantina", q, jerr)
			store = Store{}
		}
	} else if err != nil && !os.IsNotExist(err) {
		log.Fatalf("ESS: file data tidak bisa dibaca: %v", err)
	}
	if store.Readings == nil {
		store.Readings = []Reading{}
	}
	if store.POCs == nil {
		store.POCs = []POC{}
	}
	if store.Issues == nil {
		store.Issues = []Issue{}
	}
	if store.Materials == nil {
		store.Materials = []Material{} // kosong jujur: stok diisi via import/admin, bukan mock
	}
	if store.Users == nil {
		store.Users = []Account{}
	}
	if store.Audit == nil {
		store.Audit = []AuditEntry{}
	}
	migrateV1()
	deriveMaterialFlags()
	if store.NextID == 0 {
		store.NextID = 1
	}
	if err := save(); err != nil {
		log.Fatalf("ESS: data awal gagal disimpan: %v", err)
	}
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		b = []byte(`{"error":"respons gagal dibuat"}`)
		code = 500
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(code)
	w.Write(b)
}
func errJSON(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// errJSONCode: bentuk lama dipertahankan, code/details aditif (Fase 2).
func errJSONCode(w http.ResponseWriter, code int, errCode, msg string, details any) {
	writeJSON(w, code, map[string]any{"error": msg, "code": errCode, "details": details})
}
func method(w http.ResponseWriter, r *http.Request, allowed ...string) bool {
	for _, a := range allowed {
		if r.Method == a {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	errJSON(w, 405, "metode tidak diizinkan")
	return false
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		errJSON(w, 400, "isi permintaan tidak valid")
		return false
	}
	return true
}
func auth(w http.ResponseWriter, r *http.Request) (User, bool) {
	t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	sessMu.RLock()
	s, ok := sessions[t]
	sessMu.RUnlock()
	if !ok || time.Now().After(s.expires) {
		if ok {
			sessMu.Lock()
			delete(sessions, t)
			sessMu.Unlock()
		}
		errJSON(w, 401, "login required")
		return User{}, false
	}
	// Akun yang dinonaktifkan/dihapus langsung kehilangan akses walau
	// token sesi belum kedaluwarsa; role selalu dibaca segar dari store.
	mu.Lock()
	defer mu.Unlock()
	for _, a := range store.Users {
		if a.Username == s.user.Email {
			if !a.Active {
				sessMu.Lock()
				delete(sessions, t)
				sessMu.Unlock()
				errJSON(w, 401, "akun dinonaktifkan, hubungi Administrator")
				return User{}, false
			}
			// Owner 13 Des 2026: paksaan ganti kata sandi awal dicabut untuk semua akun (audit owner). Menu ganti sukarela tetap ada.
			return User{Email: a.Username, Role: a.Role, Name: a.Name, MustChange: false}, true
		}
	}
	errJSON(w, 401, "login required")
	return User{}, false
}
func meterByID(id int) *Meter {
	for i := range meters {
		if meters[i].ID == id {
			m := meters[i]
			if t, set := tariffOn(id, todayWITA()); set != nil {
				m.Tariff = t
				m.TariffEffectiveFrom = set.EffectiveFrom
				m.TariffSource = set.Source
			}
			if v, ok := store.Config.MeterInitial[strconv.Itoa(id)]; ok {
				vv := v
				m.Initial = &vv
			}
			return &m
		}
	}
	return nil
}
func enrichedMeters() []Meter {
	out := []Meter{}
	for _, m := range meters {
		out = append(out, *meterByID(m.ID))
	}
	return out
}

// applyCost mengisi kg/Mmbtu/biaya satu reading. Gas persis ORS:
// usage diinput langsung kg, biaya = kg x Rp19.279, MMBtu = kg x faktor ORS.
func applyCost(r *Reading, m *Meter) {
	// Fase 2 M7: tarif menurut tanggal reading; histori tidak ditulis ulang.
	tariff, _ := tariffOn(m.ID, r.Date)
	mm := *m
	mm.Tariff = tariff
	m = &mm
	if m.ID == 2 {
		kg := r.Usage
		if r.UsageKg != nil {
			kg = *r.UsageKg
		}
		kg = round(kg)
		r.Usage = kg
		r.UsageKg = &kg
		mmbtu := round(kg * gasMmbtuFactor)
		r.UsageMmbtu = &mmbtu
		c := round(kg * m.Tariff)
		r.Cost = &c
		r.CostStatus = "ok"
		return
	}
	mult := m.Multiply
	if mult <= 0 {
		mult = 1
	}
	if r.LegacyKg || r.UsageOnly {
		mult = 1 // usage ORS sudah satuan tarif (Liter)
	}
	c := round(r.Usage * mult * m.Tariff)
	r.Cost = &c
	r.CostStatus = "ok"
}

func multOf(m Meter, r *Reading) float64 {
	if r != nil && (r.LegacyKg || r.UsageOnly) {
		return 1
	}
	if m.Multiply > 0 {
		return m.Multiply
	}
	return 1
}

type meterResetInput struct {
	Reason  string
	Initial *float64
}

// calc memvalidasi satu reading terhadap rantai tanggal meter itu.
// Sisip tanggal lampau (B-03) dihitung terhadap tetangga sebelum DAN
// sesudahnya; rantai sesudahnya dihitung ulang saat simpan (recalcMeter).
func calc(meterID int, date string, value float64) (Reading, string) {
	return calcEx(meterID, date, value, nil)
}

func calcEx(meterID int, date string, value float64, reset *meterResetInput) (Reading, string) {
	m := meterByID(meterID)
	if m == nil {
		return Reading{}, "meter tidak ditemukan"
	}
	if e := checkDate(date); e != "" {
		return Reading{}, e
	}
	if !finite(value) || value < 0 {
		return Reading{}, "angka meter tidak boleh negatif"
	}
	if value > 100000000 {
		return Reading{}, "angka meter terlalu besar, periksa lagi angkanya"
	}
	for _, r := range store.Readings {
		if r.MeterID == meterID && r.Date == date {
			return Reading{}, fmt.Sprintf("%s tanggal %s sudah terisi (%s %s), jadi isian ini ditolak supaya tidak dobel. Salah angka? Koreksi di Riwayat Utility.", m.Name, date, fmtNum(r.Value), m.Unit)
		}
	}
	if meterID == 2 || meterID == 3 {
		if reset != nil {
			return Reading{}, "meter tipe pemakaian langsung tidak memakai reset meter"
		}
		// Tipe Usage persis ORS: Gas value = pemakaian kg, Solar value =
		// pemakaian Liter, keduanya langsung (bukan angka meter kumulatif).
		if value > 10000 {
			return Reading{}, "pemakaian terlalu besar, periksa lagi angkanya"
		}
		var prior []Reading
		for _, r := range store.Readings {
			if r.MeterID == meterID && r.Date < date {
				prior = append(prior, r)
			}
		}
		sort.Slice(prior, func(i, j int) bool { return prior[i].Date < prior[j].Date })
		anomaly := anomalyFor(prior, date, round(value))
		status := "OK"
		if anomaly != "" {
			status = "SUSPECT"
		}
		r := Reading{MeterID: meterID, Meter: m.Name, Unit: m.Unit, Date: date, Previous: 0, Value: round(value), Usage: round(value), Status: status, UsageOnly: true, Anomaly: anomaly}
		applyCost(&r, m)
		if e := validateReadingInvariant(r); e != "" {
			return Reading{}, e
		}
		return r, ""
	}
	baseline := false
	prev := 0.0
	if m.Initial != nil {
		prev = *m.Initial
	}
	var prior []Reading
	for _, r := range store.Readings {
		if r.MeterID == meterID && r.Date < date && !r.LegacyKg && !r.UsageOnly {
			prior = append(prior, r)
		}
		if r.MeterID == meterID && r.Date > date && !r.LegacyKg && !r.UsageOnly && value > r.Value && !r.MeterReset {
			return Reading{}, "angka meter lebih besar dari data tanggal sesudahnya, periksa lagi tanggal dan angkanya"
		}
	}
	sort.Slice(prior, func(i, j int) bool { return prior[i].Date < prior[j].Date })
	if len(prior) > 0 {
		prev = prior[len(prior)-1].Value
	} else if m.Initial == nil {
		baseline = true
		prev = value
	}
	resetInitial := 0.0
	if reset != nil {
		if len(strings.TrimSpace(reset.Reason)) < 5 {
			return Reading{}, "alasan meter diganti/reset wajib diisi, minimal 5 karakter"
		}
		if reset.Initial != nil {
			resetInitial = *reset.Initial
		}
		if !finite(resetInitial) || resetInitial < 0 || value < resetInitial {
			return Reading{}, "angka meter baru tidak boleh lebih kecil dari angka awal meter baru"
		}
		prev = resetInitial
		baseline = false
	} else if value < prev {
		return Reading{}, "angka meter lebih kecil dari angka sebelumnya; bila meter diganti/reset, gunakan alur meter diganti dengan alasan"
	}
	usage := round(value - prev)
	maxUsage := 10000.0
	if m.ID == 4 || m.ID == 5 {
		maxUsage = 100000
	}
	if !finite(usage) || usage > maxUsage {
		return Reading{}, "pemakaian terlalu besar, periksa lagi angkanya"
	}
	anomaly := ""
	if !baseline {
		anomaly = anomalyFor(prior, date, usage)
	}
	status := "OK"
	if baseline {
		status = "BASELINE"
	} else if anomaly != "" {
		status = "SUSPECT"
	} else if reset != nil {
		status = "RESET"
	}
	r := Reading{MeterID: meterID, Meter: m.Name, Unit: m.Unit, Date: date, Previous: prev, Value: value, Usage: usage, Status: status, Anomaly: anomaly}
	if reset != nil {
		ri := resetInitial
		r.MeterReset = true
		r.ResetReason = strings.TrimSpace(reset.Reason)
		r.ResetInitial = &ri
	}
	applyCost(&r, m)
	if e := validateReadingInvariant(r); e != "" {
		return Reading{}, e
	}
	return r, ""
}

// recalcMeter menghitung ulang previous/usage/cost/status/anomaly seluruh
// rantai satu meter. false = invariant negatif dilanggar; pemanggil wajib
// rollback dari snapshot dan menolak perubahan.
func recalcMeter(meterID int) bool {
	m := meterByID(meterID)
	if m == nil {
		return true
	}
	var idx []int
	for i, r := range store.Readings {
		if r.MeterID == meterID {
			idx = append(idx, i)
		}
	}
	sort.Slice(idx, func(a, b int) bool { return store.Readings[idx[a]].Date < store.Readings[idx[b]].Date })
	prev := 0.0
	hasPrev := m.Initial != nil
	if hasPrev {
		prev = *m.Initial
	}
	var hist []Reading // sebanding, urut naik, untuk anomalyFor
	for _, i := range idx {
		r := &store.Readings[i]
		if r.LegacyKg || r.UsageOnly {
			r.Usage = round(r.Value)
			if r.MeterID == 2 {
				kg := r.Usage
				r.UsageKg = &kg
				r.Unit = "Kg"
			}
			applyCost(r, m)
			r.Anomaly = anomalyFor(hist, r.Date, r.Usage)
			if r.Anomaly != "" {
				r.Status = "SUSPECT"
			} else {
				r.Status = "OK"
			}
			if validateReadingInvariant(*r) != "" {
				return false
			}
			hist = append(hist, *r)
			continue
		}
		if r.MeterReset {
			ri := 0.0
			if r.ResetInitial != nil {
				ri = *r.ResetInitial
			}
			r.Previous = ri
			r.Usage = round(r.Value - ri)
			applyCost(r, m)
			r.Anomaly = anomalyFor(hist, r.Date, r.Usage)
			if r.Anomaly != "" {
				r.Status = "SUSPECT"
			} else {
				r.Status = "RESET"
			}
			if validateReadingInvariant(*r) != "" {
				return false
			}
			hist = append(hist, *r)
			prev = r.Value
			hasPrev = true
			continue
		}
		if !hasPrev {
			r.Previous = r.Value
			r.Usage = 0
			r.Status = "BASELINE"
			r.Anomaly = ""
			applyCost(r, m)
			if validateReadingInvariant(*r) != "" {
				return false
			}
			prev = r.Value
			hasPrev = true
			hist = append(hist, *r)
			continue
		}
		r.Previous = prev
		r.Usage = round(r.Value - prev)
		applyCost(r, m)
		r.Anomaly = anomalyFor(hist, r.Date, r.Usage)
		if r.Anomaly != "" {
			r.Status = "SUSPECT"
		} else {
			r.Status = "OK"
		}
		if validateReadingInvariant(*r) != "" {
			return false
		}
		hist = append(hist, *r)
		prev = r.Value
	}
	return true
}
func reserved(materialID int) float64 {
	sum := 0.0
	for _, is := range store.Issues {
		// Permintaan persetujuan khusus tidak memesan stok yang tidak ada.
		if is.MaterialID == materialID && is.Status == "PENDING" && !is.StockOverride {
			sum += is.Qty
		}
	}
	return sum
}

// ---- Fase 2: helper H5/M2/M6/M7 (asumsi mu dipegang pemanggil) ----

// priceValid: harga Rp0/Rp1 hasil import master bukan harga kredibel.
func priceValid(m Material) bool { return m.PriceSet && m.LastPrice > 1 && finite(m.LastPrice) }
func priceStatus(m Material) string {
	if priceValid(m) {
		return "valid"
	}
	return "belum_ditetapkan"
}

type materialView struct {
	Material
	PriceStatus string  `json:"price_status"`
	PriceValid  bool    `json:"price_valid"`
	Reserved    float64 `json:"reserved"`
	Available   float64 `json:"available"`
	CanIssue    bool    `json:"can_issue"`
}

func viewMaterial(m Material) materialView {
	res := reserved(m.ID)
	avail := round(m.Stock - res)
	return materialView{Material: m, PriceStatus: priceStatus(m), PriceValid: priceValid(m),
		Reserved: round(res), Available: avail, CanIssue: !m.Inactive && avail > 0}
}
func materialAuditState(m Material) map[string]any {
	return map[string]any{"material_id": m.ID, "code": m.Code, "name": m.Name,
		"unit": m.Unit, "stock": m.Stock, "last_price": m.LastPrice,
		"stock_set": m.StockSet, "price_set": m.PriceSet,
		"price_status": priceStatus(m), "inactive": m.Inactive}
}

// deriveMaterialFlags: turunkan flag dari nilai lama yang tidak ambigu;
// stok 0 / harga 0-Rp1 tetap belum ditetapkan sampai manusia menetapkannya.
func deriveMaterialFlags() {
	for i := range store.Materials {
		if store.Materials[i].Stock != 0 {
			store.Materials[i].StockSet = true
		}
		if store.Materials[i].LastPrice > 1 {
			store.Materials[i].PriceSet = true
		}
	}
	for i := range store.Issues {
		if store.Issues[i].Price > 1 {
			store.Issues[i].AmountKnown = true
		}
	}
	for i := range store.StockIns {
		if store.StockIns[i].Price > 1 {
			store.StockIns[i].AmountKnown = true
		}
	}
}

// tariffOn: tarif berlaku pada tanggal reading; tanpa penetapan efektif,
// tarif bawaan ORS yang berlaku.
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
func budgetForMonth(month string) *BudgetSetting {
	var best *BudgetSetting
	for i := range store.Config.BudgetHistory {
		b := &store.Config.BudgetHistory[i]
		if b.EffectiveMonth <= month && (best == nil || b.EffectiveMonth >= best.EffectiveMonth) {
			best = b
		}
	}
	return best
}
func budgetView(month string, approved, pending float64) map[string]any {
	b := budgetForMonth(month)
	if b == nil || b.Monthly == nil {
		return map[string]any{"month": month, "monthly_budget": nil, "budget": nil,
			"status": "belum_diatur", "label": "Anggaran bulanan belum diatur",
			"approved": round(approved), "pending": round(pending),
			"remaining": nil, "pct_used": nil}
	}
	rem := round(*b.Monthly - approved)
	pct := round(approved / *b.Monthly * 100)
	status := "aman"
	label := fmt.Sprintf("Sisa anggaran %s dari %s", fmtRp(rem), fmtRp(*b.Monthly))
	if approved > *b.Monthly {
		status = "melebihi"
		label = fmt.Sprintf("Melewati anggaran sebesar %s dari %s", fmtRp(-rem), fmtRp(*b.Monthly))
	}
	return map[string]any{"month": month, "monthly_budget": round(*b.Monthly),
		"budget": round(*b.Monthly), "effective_month": b.EffectiveMonth,
		"status": status, "label": label, "approved": round(approved),
		"pending": round(pending), "remaining": rem, "pct_used": pct,
		"reason": b.Reason, "set_by": b.SetBy, "set_at": b.SetAt}
}

type compareBasis struct {
	CurrentFrom  string `json:"current_from"`
	CurrentTo    string `json:"current_to"`
	PreviousFrom string `json:"previous_from"`
	PreviousTo   string `json:"previous_to"`
	Days         int    `json:"days"`
	Partial      bool   `json:"partial"`
	Label        string `json:"label"`
}

func lastDayOf(month string) int {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	return t.AddDate(0, 1, -1).Day()
}

// basisBulan: perbandingan rentang nomor tanggal yang sama. Bulan berjalan
// 1..hari ini (WITA) vs 1..tanggal sama bulan lalu; bulan lampau dipotong
// ke min(hari terakhir kedua bulan). Total bulan tidak dipotong.
func basisBulan(month string) compareBasis {
	start, _, prev := monthRange(month)
	endDay := lastDayOf(month)
	partial := false
	if month == todayWITA()[:7] {
		endDay, _ = strconv.Atoi(todayWITA()[8:10])
		partial = true
	}
	if pd := lastDayOf(prev); endDay > pd {
		endDay = pd
	}
	return compareBasis{
		CurrentFrom: start, CurrentTo: fmt.Sprintf("%s-%02d", month, endDay),
		PreviousFrom: prev + "-01", PreviousTo: fmt.Sprintf("%s-%02d", prev, endDay),
		Days: endDay, Partial: partial,
		Label: fmt.Sprintf("periode yang sama, tanggal 1–%d vs tanggal 1–%d bulan lalu", endDay, endDay),
	}
}
func deltaPct(cur, prev float64) *float64 {
	if prev <= 0 || !finite(cur) || !finite(prev) {
		return nil
	}
	d := round((cur - prev) / prev * 100)
	return &d
}

// ratioPer1000: biaya/1.000 pcs hanya dari hari lengkap (5 meter + POC).
func ratioPer1000(from, to string) (cost float64, pcs, days int, first, last string) {
	byDate := map[string]map[int]bool{}
	costByDate := map[string]float64{}
	for _, rd := range store.Readings {
		if rd.Date >= from && rd.Date <= to {
			if byDate[rd.Date] == nil {
				byDate[rd.Date] = map[int]bool{}
			}
			byDate[rd.Date][rd.MeterID] = true
			costByDate[rd.Date] += costVal(rd)
		}
	}
	for _, pc := range store.POCs {
		if pc.Date >= from && pc.Date <= to && pc.PCS > 0 && len(byDate[pc.Date]) >= len(meters) {
			cost += costByDate[pc.Date]
			pcs += pc.PCS
			days++
			if first == "" || pc.Date < first {
				first = pc.Date
			}
			if pc.Date > last {
				last = pc.Date
			}
		}
	}
	return round(cost), pcs, days, first, last
}

var meterAliases = map[string]int{
	"air pdam": 1, "pdam produksi": 1, "pdam": 1, "air": 1,
	"gas lpg": 2, "lpg usage": 2, "lpg": 2, "gas": 2, "pemakaian gas lpg": 2,
	"solar": 3, "solar usage": 3,
	"listrik wbp": 4, "wbp": 4,
	"listrik lwbp": 5, "lwbp": 5,
}

func normalizeMeterName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("_", " ", "-", " ", ".", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// resolveMeter: nama manusiawi dan/atau meter_id lama; konflik ditolak.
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
func meterLabelOf(id int) string {
	if l := meterLabelGo[id]; l != "" {
		return l
	}
	if m := meterByID(id); m != nil {
		return m.Name
	}
	return fmt.Sprintf("Meter %d", id)
}

const htmlPage = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>ESS — Plant Banjarmasin</title>
<meta name="ess-version" content="1.8.1">
<meta name="description" content="ESS Plant Banjarmasin: angka meter utility, POC, dan pemakaian sparepart harian.">
<link rel="manifest" href="/manifest.webmanifest">
<meta name="theme-color" content="#00268C">
<meta name="mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-status-bar-style" content="default">
<meta name="apple-mobile-web-app-title" content="ESS">
<link rel="icon" type="image/png" sizes="32x32" href="/assets/icons/favicon-32.png">
<link rel="icon" type="image/png" sizes="16x16" href="/assets/icons/favicon-16.png">
<link rel="apple-touch-icon" sizes="180x180" href="/assets/icons/apple-touch-icon.png">
<link rel="preload" href="/assets/fonts/inter-latin-var.woff2" as="font" type="font/woff2" crossorigin>
<script>
/* Tema: tersimpan per perangkat (ess-theme=light|dark|auto), dipasang
   sebelum CSS agar tidak ada kedip tema salah. */
(function(){var t='auto';try{t=localStorage.getItem('ess-theme')||'auto'}catch(e){}
  if(t!=='light'&&t!=='dark')t='auto';
  var dark=t==='dark'||(t==='auto'&&window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches);
  document.documentElement.dataset.theme=dark?'dark':'light';
  document.documentElement.dataset.themePref=t;
  /* CLS: sesi tersimpan diputuskan sebelum paint pertama — kerangka login
     tidak pernah digambar lalu diganti Beranda (shift 0,577 di v1.7.0). */
  try{var me=JSON.parse(localStorage.getItem('ess_me')||'null');
    if(localStorage.getItem('ess_t')&&me&&!me.must_change)
      document.documentElement.classList.add('has-session');}catch(e){}
  var m=document.querySelector('meta[name="theme-color"]');
  if(m)m.setAttribute('content',dark?'#0B1220':'#00268C');})();
</script>
<style>
/* ESS v1.4.2 — detail Beranda kritik owner 13 Des 09:10: tipografi tenang, ring aman,
   ikon satu stroke, sparepart hemat, satu pintu peringatan. v1.4.0 Beranda padat (Astra).
   Palet owner #00268C/emas; merah hanya tren naik/kritis. Splash video,
   4 kotak utility sejajar, logo, Space Grotesk+Inter+JetBrains Mono = owner. */
:root{
  --bg:#F2F5FA; --card:#FFFFFF; --ink:#14213D; --muted:#52657C; --line:#E2E9F2; --placeholder:#52657C;
  --surface:#E8EEF7; --field:#F7FAFD;
  --primary:#00268C; --primary-dark:#001A63; --primary-ink:#FFFFFF; --link:#00268C; --focus:#00268C;
  --gold:#E9B44C; --gold-soft:#FBF0D3; --gold-ink:#7A5510; --trend-red:#E30613;
  --accent-soft:#E3E9FA; --accent-ink:#00268C; --heading:#00268C; --chart-bar:#00268C; --meter-air:#1D6FB8; --meter-gas:#B44A22; --splash-bg:#F2F5FA; --splash-dark:#0B1220; --shadow-pop:0 8px 24px rgba(16,24,40,.14);
  --success:#1E7A46; --success-ink:#14532F; --success-soft:#E4F2E9;
  --warning:#B7791F; --warning-ink:#6B4A00; --warning-soft:#FBF3DC;
  --danger:#B3261E; --danger-ink:#8F1D16; --danger-soft:#FBECEA;
  --t-micro:.6875rem; --t-label:.75rem; --t-sm:.8125rem; --t-body:.875rem; --t-title:.9375rem; --t-num:1rem; --t-page:1.125rem;
  --t-xs:var(--t-label); --t-hero:var(--t-page); --t-num-kpi:var(--t-num); --t-num-util:var(--t-num); --t-num-cost:var(--t-num);
  --r-card:24px; --r-tile:12px; --r-inner:12px; --r-field:12px; --r-chip:10px; --r-pill:999px;
  --field-border:#7C8DA6; --icon-stroke:1.75; --shadow-card:0 1px 2px rgba(0,38,140,.04),0 10px 28px rgba(0,38,140,.06);
  --s-1:4px; --s-2:8px; --s-3:12px; --s-4:16px; --s-6:24px;
  --clay:0 1px 2px rgba(16,24,40,.06);
  --clay-sm:0 1px 2px rgba(16,24,40,.05);
  --clay-in:inset 0 0 0 1px var(--line);
  --clay-primary:none;
  --chip-listrik:#FEF3C7; --chip-listrik-ink:#92400E;
  --chip-air:#E0F2FE; --chip-air-ink:#075985;
  --chip-gas:#FFEDD5; --chip-gas-ink:#9A3412;
  --chip-solar:#E4F2E9; --chip-solar-ink:#0F6B3A;
  --chip-util:#E3E9FA; --chip-util-ink:#00268C;
  --chip-tunggu:#FBF0D3; --chip-tunggu-ink:#92400E;
  --chip-stok:#EDE9FE; --chip-stok-ink:#5B21B6;
  --chip-poc:#DCF2E3; --chip-poc-ink:#0F6B3A;
  --chip-warn:#FDEBC8; --chip-warn-ink:#92400E;
  --chip-kritis:#FBECEA; --chip-kritis-ink:#B42318;
  --chip-ok:#DDF0E4; --chip-ok-ink:#0F6B3A;
  --chip-netral:#EEF2F7; --chip-netral-ink:#43536B;
  color-scheme:light;
  --font-body:Inter,system-ui,-apple-system,Roboto,sans-serif;
  --font-display:"Space Grotesk",Inter,system-ui,sans-serif;
  --font-mono:"JetBrains Mono",ui-monospace,SFMono-Regular,Menlo,monospace;
}
html[data-theme="dark"]{
  --bg:#0B1220; --card:#131C2E; --ink:#E8EEF7; --muted:#A9B8CC; --line:#26334A; --placeholder:#8FA3BC;
  --surface:#1B2740; --field:#0F1828;
  --primary:#4468DC; --primary-dark:#3557BE; --primary-ink:#FFFFFF; --link:#8FA8F0; --focus:#8FA8F0;
  --gold:#E9B44C; --gold-soft:#3A2F14; --gold-ink:#F2CE84; --trend-red:#FF7A72;
  --accent-soft:#1D2C52; --accent-ink:#B9CBF7; --heading:#9DB8F5; --chart-bar:#7FA0EE;
  --meter-air:#6FB3E8; --meter-gas:#F0A37E; --shadow-pop:0 8px 24px rgba(0,0,0,.5);
  --success:#4CC38A; --success-ink:#8FE3B8; --success-soft:#123527;
  --warning:#E3B341; --warning-ink:#F2CE84; --warning-soft:#3A2F14;
  --danger:#FF8A80; --danger-ink:#FFB4AB; --danger-soft:#3D1A17;
  --clay:0 1px 2px rgba(0,0,0,.4);
  --clay-sm:0 1px 2px rgba(0,0,0,.35);
  --field-border:#5B6E8C;
  --chip-listrik:#3A2F14; --chip-listrik-ink:#F2CE84;
  --chip-air:#12314A; --chip-air-ink:#7DD3FC;
  --chip-gas:#3D2417; --chip-gas-ink:#FDBA74;
  --chip-solar:#123527; --chip-solar-ink:#8FE3B8;
  --chip-util:#1D2C52; --chip-util-ink:#B9CBF7;
  --chip-tunggu:#332A12; --chip-tunggu-ink:#F2CE84;
  --chip-stok:#2E2150; --chip-stok-ink:#C4B5FD;
  --chip-poc:#10301F; --chip-poc-ink:#86EFAC;
  --chip-warn:#3D3013; --chip-warn-ink:#F2CE84;
  --chip-kritis:#3D1A17; --chip-kritis-ink:#FFB4AB;
  --chip-ok:#0F2E20; --chip-ok-ink:#8FE3B8;
  --chip-netral:#22304A; --chip-netral-ink:#C3D2E6;
  color-scheme:dark;
}
html[data-theme="dark"] .login-logo{content:url(/assets/icons/logo-dark-360.png)}
html[data-theme="dark"] body.logged .side-logo{content:url(/assets/icons/logo-dark-336.png)}
@font-face{font-family:Inter;src:url(/assets/fonts/inter-latin-var.woff2) format("woff2");font-weight:100 900;font-style:normal;font-display:swap}
@font-face{font-family:"Space Grotesk";src:url(/assets/fonts/space-grotesk-latin-var.woff2) format("woff2");font-weight:300 700;font-style:normal;font-display:swap}
@font-face{font-family:"JetBrains Mono";src:url(/assets/fonts/jetbrains-mono-latin-var.woff2) format("woff2");font-weight:100 800;font-style:normal;font-display:swap}
h1,h2,h3,.head h1,.card h2,.login-card h2{font-family:var(--font-display);color:var(--ink)}
code,.mono{font-family:var(--font-mono);font-variant-numeric:tabular-nums}
.num,td,th,.kpi b,.ovgrid b{font-variant-numeric:tabular-nums}
.logo-img{display:block;height:auto}
.login-logo{width:min(180px,56vw);margin:0 auto var(--s-4)}
.brand-logo{width:150px;max-width:44vw}
.side-logo{width:168px;max-width:100%}
.mark-img{width:32px;height:32px;border-radius:9px;flex:none}
#splash{position:fixed;inset:0;z-index:200;display:grid;place-items:center;background:var(--splash-bg);opacity:1;transition:opacity 300ms ease}
#splash.dark{background:var(--splash-dark)}
#splash.gone{opacity:0;pointer-events:none}
#splash video{width:min(100%,1100px);max-height:100dvh;aspect-ratio:16/9;object-fit:contain;display:block}
#splash .skip{position:absolute;right:16px;bottom:calc(16px + env(safe-area-inset-bottom));min-height:44px;padding:0 18px;border-radius:var(--r-field);background:rgba(0,38,140,.92);color:var(--primary-ink);font-weight:700;font-size:var(--t-body)}
@media (prefers-reduced-motion:reduce){#splash{display:none}}
*{box-sizing:border-box}
html{overflow-x:clip;scroll-padding-top:56px;-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale}body{overflow-x:clip}
body{margin:0;background:var(--bg);color:var(--ink);font-family:var(--font-body);font-size:var(--t-body);line-height:1.45;-webkit-font-smoothing:antialiased}
::selection{background:var(--accent-soft);color:var(--accent-ink)}
::-webkit-scrollbar{width:10px}::-webkit-scrollbar-thumb{background:var(--surface);border-radius:var(--r-chip)}
a{color:inherit;text-decoration:none}
button,input,select,textarea{font-family:var(--font-body)}
button{font:inherit;color:inherit;background:none;border:0;cursor:pointer}
::placeholder{color:var(--placeholder);opacity:1}
input,select{width:100%;height:48px;border:1px solid var(--line);border-radius:var(--r-field);padding:10px 14px;background:var(--field);color:var(--ink);font-size:var(--t-num);box-shadow:var(--clay-in);caret-color:var(--heading)}
input:focus,select:focus{outline:2px solid var(--focus);outline-offset:0;border-color:var(--heading)}
select{appearance:none;-webkit-appearance:none;background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='%235B6570' stroke-width='1.75' stroke-linecap='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E");background-repeat:no-repeat;background-position:right 14px center;padding-right:40px}
input[type=date]::-webkit-calendar-picker-indicator{opacity:.55;cursor:pointer}
input[type=number]::-webkit-outer-spin-button,input[type=number]::-webkit-inner-spin-button{-webkit-appearance:none;margin:0}
input[type=number]{-moz-appearance:textfield;appearance:textfield}
:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
[hidden]{display:none!important}
.num{font-variant-numeric:tabular-nums}
@media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important}}
.login-screen{min-height:100dvh;display:flex;align-items:flex-start;justify-content:center;padding:10dvh var(--s-4) var(--s-4)}
.login-wrap{width:100%;max-width:400px}
.login-brand{display:flex;align-items:center;gap:10px;margin-bottom:var(--s-4)}
.mark{width:44px;height:44px;flex:none;border-radius:var(--r-field);display:grid;place-items:center;font-weight:700;font-size:var(--t-sm);color:var(--primary-ink);background:var(--primary);border:2px solid var(--gold);box-shadow:var(--clay-primary)}
.login-brand strong{font-size:var(--t-body);display:block;line-height:1.2}
.login-brand span{font-size:var(--t-sm);color:var(--muted)}
.login-card{background:var(--card);border-radius:var(--r-card);padding:var(--s-6);box-shadow:var(--clay)}
.login-card h2{font-size:var(--t-page);font-weight:600;margin:0 0 2px}
.login-card .sub{color:var(--muted);font-size:var(--t-sm);margin:0 0 var(--s-4)}
.passwrap{position:relative}
.passwrap input{padding-right:52px}
.eyebtn{position:absolute;right:2px;top:2px;width:44px;height:44px;display:grid;place-items:center;color:var(--muted);border-radius:var(--r-field)}
.eyebtn svg{width:20px;height:20px}
.shell{display:none}body.logged .shell{display:flex}body.logged .login-screen{display:none}
.sidebar{display:none}
.topbar{display:flex;align-items:center;gap:6px;height:48px;padding:2px 0;margin-bottom:8px;position:sticky;top:0;background:var(--bg);z-index:10}
.topbar .mark{width:36px;height:36px}
.topbar .brand{flex:1;min-width:0}
.topbar .brand b{display:block;font-size:var(--t-body);font-weight:600;line-height:1.45}
.topbar .brand span{display:block;color:var(--muted);font-size:var(--t-label);white-space:nowrap;line-height:1.35}
main{padding:8px 12px calc(72px + env(safe-area-inset-bottom));max-width:560px;margin:0 auto;width:100%}
.app{min-height:100dvh}
.screen{display:none}.screen.active{display:grid;gap:var(--s-3);align-content:start}
.screen[data-screen="beranda"].active{gap:16px}
.head{display:flex;align-items:flex-start;gap:var(--s-3);margin:2px 2px 0}.head>div:first-child{flex:1;min-width:0}.head .pill{margin-left:auto;flex:none;margin-top:16px}
.head h1{margin:0;font-size:var(--t-hero);font-weight:700;letter-spacing:0}
.head p{margin:3px 0 0;color:var(--muted);font-size:var(--t-sm)}
.grid{display:grid;gap:var(--s-3)}
.card{background:var(--card);border:0;border-radius:var(--r-card);padding:16px;box-shadow:var(--shadow-card);min-width:0}
html[data-theme="dark"] .card{border:1px solid var(--line)}
.card h2{margin:0;font-size:var(--t-title);line-height:1.3;font-weight:600}
.card .sub{color:var(--muted);font-size:var(--t-sm);margin-top:2px}
.cardhead{display:flex;align-items:flex-start;justify-content:space-between;gap:var(--s-3);margin-bottom:var(--s-2)}.cardhead>div{min-width:0}.cardhead .pill,.cardhead .link{flex:none}
.link{color:var(--ink);font-size:var(--t-sm);font-weight:600;white-space:nowrap;padding:0 4px;min-height:44px;display:inline-flex;align-items:center}
.field{margin:0 0 var(--s-3)}label{display:block;font-size:var(--t-sm);font-weight:600;margin:0 0 var(--s-1)}
.info-line{font-size:var(--t-sm);color:var(--muted);margin:var(--s-2) 0 0}
.chip{display:inline-flex;background:var(--accent-soft);color:var(--accent-ink);border-radius:var(--r-chip);padding:4px 10px;font-size:var(--t-sm);margin-top:var(--s-2)}
.grid2{display:grid;grid-template-columns:1fr;gap:0 var(--s-3)}
.btn{display:inline-flex;align-items:center;justify-content:center;gap:8px;min-height:46px;border-radius:var(--r-field);background:var(--primary);color:var(--primary-ink);font-weight:700;font-size:var(--t-body);padding:0 18px;cursor:pointer;box-shadow:var(--clay-primary);transition:background-color 120ms}
.btn:hover{background:var(--primary-dark)}
.btn:disabled{opacity:.55;cursor:not-allowed}
.btn.secondary{background:var(--field);color:var(--ink);box-shadow:var(--clay-sm)}
.btn.secondary:hover{background:var(--surface)}
.btn.danger{background:var(--danger-soft);color:var(--danger-ink);box-shadow:var(--clay-sm)}
.btn.small{min-height:44px;padding:0 14px;font-size:var(--t-sm)}
.btn.block{width:100%}
.actions{display:grid;grid-template-columns:1fr;gap:var(--s-2)}
.actions.two{grid-template-columns:1fr 1fr}
.msg{border-radius:var(--r-field);padding:11px 14px;margin:var(--s-3) 0 0;font-size:var(--t-sm);display:none;box-shadow:var(--clay-sm);overflow-wrap:anywhere}
.msg.show{display:flex;gap:var(--s-2);align-items:flex-start}
.msg.ok{background:var(--success-soft);color:var(--success-ink)}
.msg.err{background:var(--danger-soft);color:var(--danger-ink)}
.msg.warn{background:var(--warning-soft);color:var(--warning-ink)}
.note-danger{margin:10px 0 0;color:var(--danger-ink);font-size:var(--t-sm)}
.uboxes{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.ubox{display:grid;align-content:start;row-gap:4px;width:100%;text-align:left;background:var(--field);border:1px solid var(--line);border-radius:16px;padding:12px;cursor:pointer;color:var(--ink);transition:background-color 120ms,transform 120ms;min-height:150px}
.ubox-name{font-weight:500;letter-spacing:0;font-size:var(--t-label);line-height:1.35;display:block;margin-top:2px;white-space:nowrap}
.ubox-big{font-size:var(--t-num-util);font-weight:600;line-height:1.3;display:block;font-variant-numeric:tabular-nums;letter-spacing:0}
.ubox-big.padat{font-size:var(--t-num);line-height:1.3}
.ubox-big{min-height:44px;display:flex;flex-direction:column;align-items:flex-start}.ubox-big small{display:inline-block;font-size:var(--t-label);color:var(--muted);font-weight:500;line-height:1.35}
.ubox-big.miss{color:var(--muted)}
.ubox-sub{display:block;font-size:var(--t-label);color:var(--muted);font-weight:400;letter-spacing:0;line-height:1.35;min-height:32px;white-space:pre-line;font-variant-numeric:tabular-nums}
.ubox-sub.warn{color:var(--warning-ink)}
.ubox-sub.bad{color:var(--danger-ink)}
.utrend{display:flex;align-items:center;gap:2px;font-size:var(--t-label);font-weight:600;line-height:1.35;font-variant-numeric:tabular-nums}
.utrend svg{width:14px;height:14px;flex:none}
/* Keputusan owner: panah tren utility merah dua arah (naik dan turun). */
.utrend.up,.utrend.down{color:var(--trend-red)}
.utrend.flat,.utrend.none{color:var(--muted)}
.utilboxes{padding:16px}
.utilhead{display:flex;align-items:center;gap:10px;margin-bottom:14px}
.utilhead .ttl{display:flex;align-items:center;gap:6px;flex:1;min-width:0;color:var(--ink)}
.utilhead .ttl svg{width:20px;height:20px;flex:none}
.utilhead h2{font-size:var(--t-title);line-height:1.3;white-space:nowrap}
.ubox .progress{margin-top:var(--s-2)}
.check{list-style:none;margin:0;padding:0}
.check li{display:flex;align-items:center;gap:var(--s-3);padding:10px 2px;border-top:1px solid var(--line)}
.check li:first-child{border-top:0;padding-top:4px}
.state{width:26px;height:26px;border-radius:var(--r-chip);display:grid;place-items:center;flex:none;box-shadow:var(--clay-sm)}
.state svg{width:13px;height:13px}
.state.done{background:var(--success-soft);color:var(--success-ink)}
.state.todo{background:var(--warning-soft);color:var(--warning-ink)}
.state.wait{background:var(--accent-soft);color:var(--accent-ink)}
.check .grow{flex:1;min-width:0;overflow-wrap:anywhere}
.check b{display:block;font-size:var(--t-body);font-weight:600}
.check span{color:var(--muted);font-size:var(--t-sm)}
.rowact{display:grid;gap:6px;justify-items:end;flex:none}
.pill{font-size:var(--t-xs);font-weight:600;border-radius:var(--r-chip);padding:3px 8px;white-space:nowrap}
.pill.done,.pill.ok{background:var(--success-soft);color:var(--success-ink)}
.pill.todo,.pill.warn{background:var(--warning-soft);color:var(--warning-ink)}
.pill.wait{background:var(--accent-soft);color:var(--accent-ink)}
.pill.bad{background:var(--danger-soft);color:var(--danger-ink)}
.pill.neutral{background:var(--surface);color:var(--muted)}
.progress{display:block;height:6px;border-radius:3px;background:var(--surface);overflow:hidden;margin-top:10px;box-shadow:var(--clay-in)}
.progress i{display:block;height:100%;width:0;border-radius:3px}
.bar.normal{background:var(--primary)}.bar.near{background:var(--warning)}.bar.over{background:var(--danger)}
.chart{margin-top:var(--s-3)}
.chart svg{display:block;width:100%;height:auto}
.days{display:flex;justify-content:space-between;color:var(--muted);font-size:var(--t-xs);margin-top:6px;padding:0 2px;gap:2px}
.days b{color:var(--heading);font-weight:700}
.caption{color:var(--muted);font-size:var(--t-sm);margin:10px 0 0}
.mcards{display:grid;gap:0}
.mcard{display:block;width:100%;text-align:left;background:transparent;border:0;border-top:1px solid var(--line);border-radius:0;padding:var(--s-3) 2px;cursor:pointer;color:var(--ink);transition:background-color 120ms}
.mcard:first-child{border-top:0}
.mcard[aria-pressed="true"]{background:var(--field)}
.mcard-top{display:flex;align-items:center;justify-content:space-between;gap:var(--s-2)}
.mcard-big{font-size:var(--t-num);font-weight:700;display:block;margin-top:var(--s-2)}
.mcard-big small{font-size:var(--t-sm);color:var(--muted);font-weight:600}
.mcard-sub{font-size:var(--t-sm);color:var(--muted);display:block;margin-top:2px}
.mcard .progress{margin-top:var(--s-2)}
.mcard-meta{font-size:var(--t-xs);color:var(--muted);display:block;margin-top:var(--s-2)}
.alert{background:var(--danger-soft);color:var(--danger-ink);border-radius:var(--r-inner);padding:13px 15px;font-size:var(--t-sm);margin:0;box-shadow:var(--clay-sm);overflow-wrap:anywhere}
.queue{list-style:none;margin:0;padding:0}
.queue li{display:flex;gap:var(--s-3);padding:10px 2px;border-top:1px solid var(--line);align-items:center;flex-wrap:wrap}
.queue li:first-child{border-top:0;padding-top:4px}
.queue .grow{flex:1 1 140px;min-width:0;overflow-wrap:anywhere}
.queue b{display:block;font-size:var(--t-body);font-weight:600;overflow-wrap:anywhere}
.queue span{color:var(--muted);font-size:var(--t-sm);overflow-wrap:anywhere}
.qamt{text-align:right;font-weight:600;font-size:var(--t-body);white-space:nowrap}
.qamt span{display:block;color:var(--muted);font-weight:400;font-size:var(--t-xs)}
.hist{display:grid;gap:0}
.row{display:flex;gap:var(--s-3);justify-content:space-between;align-items:flex-start;background:transparent;border:0;border-top:1px solid var(--line);border-radius:0;padding:var(--s-3) 2px}
.hist>.row:first-child{border-top:0}
.row .main{min-width:0;overflow-wrap:anywhere}.row .main strong{display:block;font-size:var(--t-body);font-weight:600;overflow-wrap:anywhere}
.row .meta{color:var(--muted);font-size:var(--t-sm);margin-top:1px;overflow-wrap:anywhere}
.row .rowside{text-align:right;flex:none;display:grid;gap:4px;justify-items:end}.row .amt{font-weight:600;font-size:var(--t-body);font-variant-numeric:tabular-nums}
.rowact2{display:flex;gap:6px;flex-wrap:wrap;justify-content:flex-end}
.empty{padding:var(--s-3) 2px;color:var(--muted);font-size:var(--t-sm);margin:0}
.empty svg{width:24px;height:24px}
.preview{background:var(--field);border-radius:var(--r-inner);padding:var(--s-4);margin-top:var(--s-4);display:none}
.preview.show{display:block}.preview h2{margin:0 0 var(--s-2);font-size:var(--t-title);font-weight:600}
.kv{display:grid;grid-template-columns:1fr auto;gap:6px var(--s-4);font-size:var(--t-body);margin:0}
.kv dt{color:var(--muted)}.kv dd{margin:0;font-weight:600;text-align:right;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.total-row{display:flex;justify-content:space-between;gap:var(--s-3);background:var(--field);border-radius:var(--r-field);padding:var(--s-3);margin-top:var(--s-2);font-size:var(--t-body);font-weight:600}
.repwrap{overflow-x:auto}
table.rep{width:100%;border-collapse:collapse;font-size:var(--t-body)}
table.rep th{font-size:var(--t-sm);font-weight:600;color:var(--muted);text-align:left;padding:0 8px 8px}
table.rep td{padding:10px 8px;border-top:1px solid var(--line);font-variant-numeric:tabular-nums;white-space:nowrap}
table.rep td:first-child{white-space:nowrap}
table.rep td.n,table.rep th.n{text-align:right}
table.rep tr.total td{font-weight:700;background:var(--field);border-top:0}
table.rep tr.total td:first-child{border-radius:var(--r-field) 0 0 var(--r-field)}
table.rep tr.total td:last-child{border-radius:0 var(--r-field) var(--r-field) 0}
.search{margin-bottom:var(--s-3)}
.morebtn{margin-top:var(--s-3)}
.bottomnav{position:fixed;left:0;right:0;bottom:0;z-index:20;display:grid;grid-template-columns:repeat(5,1fr);background:var(--card);border-top:1px solid var(--line);box-shadow:0 -1px 8px rgba(16,24,40,.04);padding:0 4px env(safe-area-inset-bottom);height:calc(56px + env(safe-area-inset-bottom))}
.bottomnav button{display:grid;justify-items:center;align-content:center;gap:2px;color:var(--muted);font-size:var(--t-label);line-height:1.35;font-weight:500;padding:4px 2px;min-height:56px;position:relative;transition:color 120ms}
.bottomnav svg{width:22px;height:22px}
.bottomnav button.active{color:var(--heading)}
.bottomnav button.active::before{content:'';position:absolute;top:0;left:50%;transform:translateX(-50%);width:16px;height:2px;border-radius:1px;background:var(--gold)}
.bottomnav button.center{justify-self:center;align-content:start;gap:1px;padding:0;min-height:61px;margin-top:-10px;color:var(--muted)}
.bottomnav button.center .circ{width:48px;height:48px;border-radius:50%;background:var(--primary);color:var(--primary-ink);display:grid;place-items:center;box-shadow:0 4px 10px rgba(0,38,140,.28);border:3px solid var(--card)}
.bottomnav button.center svg{width:22px;height:22px}
.bottomnav .dot{position:absolute;top:5px;right:calc(50% - 20px);background:var(--primary);color:var(--primary-ink);font-size:var(--t-micro);font-weight:700;min-width:16px;height:16px;border-radius:999px;display:grid;place-items:center;padding:0 4px;border:2px solid var(--card)}
footer{display:none}
@keyframes skelPulse{0%,100%{opacity:1}50%{opacity:.55}}
.skel{border-radius:var(--r-inner);background:var(--surface);box-shadow:var(--clay-in);animation:skelPulse 1200ms ease-in-out infinite;min-height:96px}
@media(min-width:640px){.grid2{grid-template-columns:1fr 1fr}.grid2 .full{grid-column:1/-1}}
@media(min-width:1024px){
  .sidebar{display:flex;flex-direction:column;width:248px;flex:none;background:var(--card);border-right:1px solid var(--line);color:var(--ink);padding:var(--s-4) var(--s-3);position:sticky;top:0;height:100dvh;overflow:auto}
  .sidebar .brandrow{display:flex;gap:11px;align-items:center;padding:2px 6px 22px}
  .sidebar .mark{width:36px;height:36px}
  .sidebar .brand b{display:block;font-size:var(--t-body);font-weight:600;line-height:1.2}
  .sidebar .brand span{color:var(--muted);font-size:var(--t-sm)}
  .nav{display:grid;gap:4px}
  .nav button{display:flex;align-items:center;gap:11px;padding:0 14px;border-radius:var(--r-inner);color:var(--muted);font-weight:600;font-size:var(--t-body);text-align:left;width:100%;min-height:48px;transition:background-color 120ms}
  .nav svg{width:20px;height:20px}
  .nav button.active{background:var(--accent-soft);color:var(--ink);box-shadow:var(--clay-in)}
  .nav .badge{margin-left:auto;background:var(--primary);color:var(--primary-ink);font-size:var(--t-xs);font-weight:700;border-radius:var(--r-chip);padding:1px 8px}
  .sidefoot{margin-top:auto;padding-top:var(--s-4)}
  .sidefoot b{display:block;font-size:var(--t-body);font-weight:600}
  .sidefoot span{color:var(--muted);font-size:var(--t-sm);display:block;margin-bottom:var(--s-2)}
  main{max-width:960px;padding:var(--s-6) 28px 40px}
  .topbar{display:none}
  .bottomnav{display:none}
  .grid{grid-template-columns:repeat(12,minmax(0,1fr));gap:var(--s-4)}
  .utilboxes{grid-column:span 7;padding:14px}
  .utilboxes .uboxes{gap:var(--s-2)}
  .ubox{padding:10px}
  .ubox-big{font-size:var(--t-num);line-height:1.45}
  .costcard{grid-column:span 5}.grid>.alertcard{grid-column:span 12}
  .chartcard{grid-column:span 7}.queuecard{grid-column:span 5}.calcard{grid-column:span 5}.grid>.admincard{grid-column:span 12}
  .nav .btn{color:var(--primary-ink)}
  .mcards{grid-template-columns:1fr 1fr}
  footer{display:none}
}

/* v1: form matang, dialog, admin, cetak */
textarea{width:100%;min-height:76px;border:1px solid var(--line);border-radius:var(--r-field);padding:10px 14px;background:var(--field);color:var(--ink);font-size:var(--t-num);font-family:inherit;box-shadow:var(--clay-in);resize:vertical}
textarea:focus{outline:2px solid var(--focus);border-color:var(--heading)}
input[type=file]{height:auto;padding:12px 14px;font-size:var(--t-sm)}
.hint{font-size:var(--t-sm);color:var(--muted);margin:6px 0 0}
.hint.warn{color:var(--warning-ink);font-weight:600}
.field .err{display:none;font-size:var(--t-sm);color:var(--danger-ink);margin:6px 0 0;font-weight:600}
.field.invalid input,.field.invalid select,.field.invalid textarea{box-shadow:var(--clay-in),0 0 0 3px var(--danger-soft)}
.field.invalid .err{display:block}
.seg{display:flex;gap:var(--s-4);border-bottom:1px solid var(--line);margin-bottom:var(--s-3)}
.seg button{min-height:44px;padding:0 2px;border-bottom:2px solid transparent;font-weight:600;color:var(--muted);transition:color 120ms}
.seg button[aria-pressed="true"]{color:var(--heading);border-bottom-color:var(--heading)}
.btnrow{display:flex;gap:var(--s-2);flex-wrap:wrap}
.btnrow .btn{flex:1 1 auto}
dialog{border:0;border-radius:var(--r-card);background:var(--card);color:var(--ink);padding:var(--s-6);width:min(440px,calc(100% - 32px));box-shadow:var(--shadow-pop)}
dialog::backdrop{background:rgba(6,29,102,.45)}
dialog h2{margin:0 0 2px;font-size:var(--t-page);font-weight:600}
dialog .sub{color:var(--muted);font-size:var(--t-sm);margin:0 0 var(--s-4)}
.adminlinks{display:grid;grid-template-columns:1fr 1fr;gap:var(--s-2)}
.adminlinks button{text-align:left;background:var(--field);border:1px solid var(--line);border-radius:var(--r-inner);padding:var(--s-3);min-height:56px;transition:background-color 120ms}
.adminlinks b{display:block;font-size:var(--t-body);font-weight:600}
.adminlinks span{color:var(--muted);font-size:var(--t-sm)}
/* .ubox-sub didefinisikan di blok kotak utility Astra */
.budgetbar{margin-top:var(--s-2)}
table.rep td.wrap{white-space:normal;overflow-wrap:break-word}
.printhead{display:none}
.btn{white-space:nowrap}
.row.userrow{flex-wrap:wrap}
.row.userrow .main{flex:1 1 170px}
.row.userrow .rowside{flex:1 1 100%;justify-items:start}
.row.userrow .rowact2{justify-content:flex-start}
.version{color:var(--muted);font-size:var(--t-xs);text-align:center;margin:var(--s-4) 0 0}
@media print{
  @page{margin:14mm}
  body{background:var(--card)}
  .bottomnav,.sidebar,.topbar,footer,.btn,.actions,.seg,.search,.morebtn,.msg,.admincard,.login-screen{display:none!important}
  main{max-width:none;padding:0}
  .screen{display:none!important}
  .screen.active{display:block!important}
  .card{box-shadow:none;border:1px solid var(--muted);border-radius:6px;padding:12px;margin-bottom:12px;break-inside:avoid;animation:none!important}
  .row{background:var(--card);border-bottom:1px solid var(--line);border-radius:0}
  .printhead{display:block;margin-bottom:12px}
  .printhead h1{font-size:var(--t-page);margin:0}
  .printhead p{margin:2px 0 0;font-size:var(--t-sm);color:var(--ink)}
  table.rep th,table.rep td{border-bottom:1px solid var(--line)}
  .pill{border:1px solid var(--muted);background:var(--card)!important;color:var(--ink)!important}
}

@media(max-width:380px){main{padding-left:8px;padding-right:8px}.utilboxes,.costcard,.alertcard{padding:12px}.kpis,.uboxes{gap:4px}}
/* Ikon Lucide satu set: stroke efektif seragam +-1,42px di semua ukuran render */
/* ===== Transformasi referensi owner (Sari Roti biru/emas) ===== */
.hero{display:block;margin:0 2px}
.hero-top{display:flex;align-items:center;justify-content:space-between;gap:8px;height:22px}
.hero-top .crumb{font-size:var(--t-sm);line-height:1.45;font-weight:500}
.hero h1{margin:2px 0 0;font-size:var(--t-num);line-height:1.3;font-weight:600;color:var(--ink);font-family:var(--font-body)}
.op-pill{display:inline-flex;align-items:center;gap:5px;height:24px;background:var(--success-soft);color:var(--success-ink);font-size:var(--t-label);font-weight:600;border-radius:12px;padding:0 8px;white-space:nowrap}
.op-pill svg{width:14px;height:14px}
.op-pill.warn{background:var(--warning-soft);color:var(--warning-ink)}
.kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.kpi{display:grid;align-content:start;row-gap:4px;width:100%;text-align:left;background:var(--card);border:0;border-radius:16px;padding:12px;box-shadow:var(--shadow-card);color:var(--ink);cursor:pointer;transition:background-color 120ms,transform 120ms;position:relative;min-height:128px}
html[data-theme="dark"] .kpi{border:1px solid var(--line)}
.kpi:hover{background:var(--field)}
.kpi:active,.ubox:active,.alertrow:active{transform:scale(.99)}
.kpi-ic{width:36px;height:36px;border-radius:12px;display:grid;place-items:center;flex:none;margin-bottom:6px}
.kpi-ic svg{width:20px;height:20px}
.kpi-ic.lg{width:36px;height:36px;border-radius:12px}.kpi-ic.lg svg{width:20px;height:20px}
.kpi-ic.md{width:36px;height:36px}.kpi-ic.md svg{width:20px;height:20px}
.kpi-ic.cat-listrik{background:var(--chip-listrik);color:var(--chip-listrik-ink)}
.kpi-ic.cat-air{background:var(--chip-air);color:var(--chip-air-ink)}
.kpi-ic.cat-gas{background:var(--chip-gas);color:var(--chip-gas-ink)}
.kpi-ic.cat-solar{background:var(--chip-solar);color:var(--chip-solar-ink)}
.kpi-ic.cat-util{background:var(--chip-util);color:var(--chip-util-ink)}
.kpi-ic.cat-tunggu{background:var(--chip-tunggu);color:var(--chip-tunggu-ink)}
.kpi-ic.cat-stok{background:var(--chip-stok);color:var(--chip-stok-ink)}
.kpi-ic.cat-poc{background:var(--chip-poc);color:var(--chip-poc-ink)}
.kpi-ic.cat-warn{background:var(--chip-warn);color:var(--chip-warn-ink)}
.kpi-ic.cat-kritis{background:var(--chip-kritis);color:var(--chip-kritis-ink)}
.kpi-ic.cat-ok{background:var(--chip-ok);color:var(--chip-ok-ink)}
.kpi-ic.cat-netral{background:var(--chip-netral);color:var(--chip-netral-ink)}
.kpi-ic.cat-solid{background:var(--primary);color:var(--gold)}
.kpi-ic.blue{background:var(--chip-stok);color:var(--chip-stok-ink)}
.kpi-ic.gold{background:var(--chip-listrik);color:var(--chip-listrik-ink)}
.kpi-ic.green{background:var(--chip-ok);color:var(--chip-ok-ink)}
.kpi-ic.red{background:var(--chip-kritis);color:var(--chip-kritis-ink)}
.kpi-label{font-size:var(--t-label);color:var(--muted);font-weight:500;line-height:1.35;display:block;min-height:32px;letter-spacing:0}
.kpi-num{font-size:var(--t-num-kpi);font-weight:600;line-height:1.25;display:block;letter-spacing:0;font-variant-numeric:tabular-nums}
.kpi-sub{font-size:var(--t-label);font-weight:500;display:block;color:var(--muted);line-height:1.35}
.kpi-sub.up{color:var(--trend-red)}
.kpi .chev{display:none}
.costcard{padding:16px}
.costhead{display:flex;align-items:center;gap:10px;min-height:36px;margin-bottom:14px}
.costhead .grow{flex:1;min-width:0}
.costhead h2{font-size:var(--t-title);line-height:1.3;white-space:nowrap}
.costhead .sub{color:var(--muted);font-size:var(--t-label);line-height:1.45;margin:0;font-weight:400}
.cost-badge{display:inline-flex;align-items:center;gap:4px;height:22px;padding:0 7px;border-radius:999px;background:var(--surface);color:var(--muted);font-size:var(--t-label);font-weight:600;white-space:nowrap;flex:none}
.cost-badge svg{width:16px;height:16px}
.costgrid{display:grid;grid-template-columns:minmax(0,1fr) 72px minmax(0,1fr);gap:12px;align-items:center}
.ringwrap{display:grid;justify-items:center;gap:4px}.ringcap{font-size:var(--t-label);line-height:1.35;color:var(--muted);font-weight:500;text-align:center}.costnote{font-size:var(--t-sm);color:var(--muted);margin:10px 0 0}
.cost-col .cl{font-size:var(--t-label);color:var(--muted);font-weight:500;line-height:1.35}
.cost-amt{font-size:var(--t-num-cost);font-weight:600;letter-spacing:0;line-height:1.25;font-variant-numeric:tabular-nums;font-family:var(--font-display)}
.cost-amt.padat{font-size:var(--t-num)}
.cost-amt2{font-size:var(--t-num-cost);font-weight:600;letter-spacing:0;line-height:1.25;font-variant-numeric:tabular-nums;font-family:var(--font-display)}
.cost-col .cs{font-size:var(--t-label);color:var(--muted);line-height:1.45;font-weight:400}
.ring{width:72px;height:72px;flex:none;justify-self:center}
.costfoot{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-top:12px;min-height:24px}
.spark-wrap{min-width:0;display:flex;align-items:center;gap:8px}
.spark-label{font-size:var(--t-label);line-height:1.35;color:var(--muted);font-weight:500;white-space:nowrap}
.spark-wrap svg{display:block;width:120px;height:20px;flex:none}
.costfoot .link{min-height:44px;gap:4px;font-size:var(--t-sm);color:var(--link);white-space:nowrap;flex:none}
.costfoot .link svg{width:14px;height:14px;color:var(--muted)}
.seg3{display:flex;gap:2px;background:var(--surface);border-radius:12px;padding:2px;flex:none;height:36px;align-items:center}
.seg3 button{min-height:44px;margin:-6px 0;white-space:nowrap;padding:0 9px;border-radius:12px;font-weight:600;font-size:var(--t-label);color:var(--muted)}
.seg3 button[aria-pressed="true"]{color:var(--primary-ink);background:var(--primary);background-clip:padding-box;border-top:6px solid transparent;border-bottom:6px solid transparent}
.uicon{width:36px;height:36px;border-radius:12px}
.alertcard{padding:16px}
.alerthead{display:flex;align-items:center;gap:8px;min-height:26px}
.alerthead h2{font-size:var(--t-title);line-height:1.3}
.alerthead .cnt{color:var(--muted);font-size:var(--t-label);font-weight:600}
.alerthead .link{margin-left:auto;min-height:44px;margin-top:-9px;margin-bottom:-9px;gap:4px;font-size:var(--t-label)}
.alerthead .link svg{width:14px;height:14px;color:var(--muted)}
.alertrow{display:flex;gap:12px;align-items:center;min-height:44px;padding:12px 0;border-top:1px solid var(--line);width:100%;text-align:left;color:var(--ink);transition:background-color 120ms,transform 120ms}
.alertrow:first-of-type{border-top:0}
.alertrow .grow{flex:1;min-width:0}
.alertrow b{display:block;font-size:var(--t-body);line-height:1.45;font-weight:600}
.alertrow .meta{display:block;color:var(--muted);font-size:var(--t-sm);line-height:1.45;font-weight:400}
.alertrow .chev{color:var(--muted);display:grid;flex:none}.alertrow .chev svg{width:14px;height:14px}
.hdr-actions{display:flex;gap:0;align-items:center}
.topbar .iconbtn{border:0;background:transparent}
.iconbtn{width:44px;height:44px;border-radius:var(--r-field);display:grid;place-items:center;color:var(--ink);background:var(--card);border:1px solid var(--line);position:relative;transition:background-color 120ms}
.iconbtn svg{width:22px;height:22px}
.iconbtn .dot{position:absolute;top:3px;right:3px;background:var(--primary);color:var(--primary-ink);font-size:var(--t-micro);font-weight:700;min-width:16px;height:16px;border-radius:999px;display:grid;place-items:center;padding:0 4px;border:2px solid var(--bg)}
.avatar{width:44px;height:44px;display:grid;place-items:center;background:transparent}
.avatar span{width:32px;height:32px;border-radius:50%;background:var(--surface);color:var(--ink);font-size:var(--t-label);font-weight:700;display:grid;place-items:center;border:1.5px solid var(--gold)}
.pop{position:fixed;top:72px;left:12px;right:12px;z-index:30;background:var(--card);border:1px solid var(--line);border-radius:var(--r-card);box-shadow:var(--shadow-pop);padding:var(--s-4);max-height:70dvh;overflow:auto;animation:fadeIn 150ms ease-out}
.pop h2{margin:0 0 8px;font-size:var(--t-title)}
.searchbox{display:flex;gap:8px}.searchbox input{flex:1}
.navgroup{font-size:var(--t-sm);font-weight:700;color:var(--muted);padding:14px 14px 4px}
.sidebar.collapsed{width:76px}.sidebar.collapsed .brand,.sidebar.collapsed .nav span,.sidebar.collapsed .navgroup,.sidebar.collapsed .sidefoot .who,.sidebar.collapsed .sidefoot .role,.sidebar.collapsed .side-logo{display:none}
.sidebar.collapsed .nav button{justify-content:center;padding:0}
.crumb{font-size:var(--t-sm);color:var(--muted);margin:0}.crumb b{color:var(--ink)}
.ufield{border:1px solid var(--line);border-radius:var(--r-inner);padding:12px;background:var(--card)}
.ufield .uhead{display:flex;justify-content:space-between;gap:8px;align-items:center;margin-bottom:8px}
.ufield .prev{font-size:var(--t-sm);color:var(--muted)}
.ufield .calc{font-size:var(--t-sm);font-weight:600;margin-top:6px;min-height:18px}
.stockin-note{font-size:var(--t-sm);color:var(--muted)}



/* ===== DISIMPAN untuk PM/CM/WO nanti (owner 12 Des 21:23): komponen pola
   referensi disiapkan, TIDAK ditampilkan di UI live, tanpa data palsu.
   Aktifkan saat owner menyatakan ready: .workload, .tasklist, .upcoming-pm,
   KPI maintenance memakai .kpi yang sama. ===== */
.workload{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:6px}
.tasklist{list-style:none;margin:0;padding:0}
.upcoming-pm{border:1px solid var(--line);border-radius:var(--r-inner);padding:12px}
@media(min-width:1024px){.row.userrow{flex-wrap:nowrap}.row.userrow .rowside{flex:none}.row.userrow .rowact2{justify-content:flex-end}[data-screen="utility-input"].active{grid-template-columns:1fr}.usec{padding:var(--s-3)}#uFields{display:grid;grid-template-columns:1fr 1fr;gap:var(--s-3)}#uFields .usec{margin-bottom:0}#uFields .usec:first-child{grid-column:span 2}.kpis{gap:var(--s-3)}.kpi{padding:12px}.kpi-num{font-size:var(--t-num)}.pop{left:auto;right:28px;top:24px;width:380px}}

/* ===== Feedback owner 12 Des 21:56: nav, sheet, form, chart ===== */
.sheetwrap{position:fixed;inset:0;z-index:40;background:rgba(6,29,102,.45);display:flex;align-items:flex-end;justify-content:center;animation:fadeIn 180ms ease-out}
@keyframes fadeIn{from{opacity:0}to{opacity:1}}
.sheet{background:var(--card);width:100%;max-width:560px;max-height:86dvh;overflow:auto;border-radius:16px 16px 0 0;padding:var(--s-4) var(--s-4) calc(var(--s-4) + env(safe-area-inset-bottom));animation:fadeIn 150ms ease-out}
.sheethead{display:flex;align-items:center;justify-content:space-between;margin-bottom:6px}
.sheethead h2{margin:0;font-size:var(--t-title)}
.sheet .group{font-size:var(--t-sm);font-weight:700;color:var(--muted);margin:16px 0 4px}
.modrow{display:flex;align-items:center;gap:12px;width:100%;text-align:left;padding:8px 10px;border-radius:var(--r-inner);font-weight:600;color:var(--ink);min-height:52px;transition:background-color 150ms}
.modrow:hover{background:var(--field)}
.modrow .modname{flex:1;min-width:0}
.modrow .lock{margin-left:auto;color:var(--muted);display:inline-flex;align-items:center;gap:5px;font-size:var(--t-xs);font-weight:700}
.modrow.locked{color:var(--muted);cursor:not-allowed}
.modrow.active{background:var(--accent-soft);color:var(--ink)}
.quickgrid{display:grid;grid-template-columns:1fr;gap:0;margin-top:var(--s-2)}
.quickbtn{display:flex;align-items:center;gap:var(--s-3);background:transparent;border:0;border-top:1px solid var(--line);border-radius:0;padding:var(--s-3) 2px;text-align:left;min-height:56px;transition:background-color 120ms}
.quickbtn:first-child{border-top:0}.quickbtn .grow{flex:1;min-width:0}
.quickbtn b{font-size:var(--t-body)}
.quickbtn span{color:var(--muted);font-size:var(--t-sm)}
/* Form utility pola gambar 3 */
.crumb2{font-size:var(--t-sm);color:var(--muted);margin:0 0 8px}.crumb2 b{color:var(--ink)}
.pagehead{display:flex;gap:12px;align-items:flex-start;justify-content:space-between;flex-wrap:wrap;margin-bottom:var(--s-3)}
.pagehead-ttl{display:flex;align-items:center;gap:10px;min-width:0}
.pagehead h1,.pagehead h2{margin:0;font-size:var(--t-page);font-weight:700;letter-spacing:0}
.pagehead .sub{color:var(--muted);font-size:var(--t-sm);margin-top:2px}
.usec{border:1px solid var(--line);border-radius:var(--r-card);background:var(--card);padding:var(--s-4);margin-bottom:var(--s-3);box-shadow:var(--clay-sm)}

.usec-head{display:flex;align-items:center;gap:10px;margin-bottom:12px}
.usec-head h3{margin:0;font-size:var(--t-title);flex:1}
.badge-complete{display:inline-flex;align-items:center;gap:5px;background:var(--success-soft);color:var(--success-ink);font-size:var(--t-xs);font-weight:700;border-radius:var(--r-chip);padding:4px 8px;white-space:nowrap}
.badge-wait{background:var(--surface);color:var(--muted)}
.consumption{background:transparent;border-top:1px solid var(--line);padding:var(--s-2) 0 0;display:flex;align-items:baseline;gap:var(--s-2);flex-wrap:wrap}
.consumption .clabel{font-size:var(--t-sm);color:var(--muted);font-weight:600}
.consumption .cval{font-size:var(--t-num);font-weight:700;letter-spacing:0;line-height:1.15}
.consumption .cval small{font-size:var(--t-sm);color:var(--muted);font-weight:600}
.consumption .csub{font-size:var(--t-sm);color:var(--muted)}
.usec-grid{display:grid;gap:var(--s-3)}
@media(min-width:640px){.usec-grid{grid-template-columns:1fr 1fr}.usec-grid.two{grid-template-columns:1fr 1fr 1.1fr}.consumption{background:var(--accent-soft);border:0;border-radius:var(--r-inner);padding:var(--s-3);display:grid;align-content:center}}
.info-note{display:flex;gap:10px;background:var(--accent-soft);color:var(--accent-ink);border-radius:var(--r-inner);padding:12px 14px;font-size:var(--t-sm);margin:var(--s-3) 0}
.info-note svg{width:18px;height:18px;flex:none;margin-top:1px}
/* Searchable material */
.combo{position:relative}
.combo-list{position:absolute;left:0;right:0;top:calc(100% + 6px);z-index:35;background:var(--card);border:1px solid var(--line);border-radius:var(--r-inner);box-shadow:var(--shadow-pop);max-height:320px;overflow:auto;padding:6px}
.combo-item{display:block;width:100%;text-align:left;padding:10px;border-radius:var(--r-inner);min-height:48px}
.combo-item:hover,.combo-item.sel{background:var(--accent-soft)}
.combo-item b{display:block;font-size:var(--t-body)}
.combo-item span{color:var(--muted);font-size:var(--t-sm)}
.combo-empty{padding:14px;color:var(--muted);font-size:var(--t-sm);text-align:center}
input[readonly]{background:var(--surface);color:var(--muted)}
.totalbox{background:var(--success-soft);border-radius:var(--r-field);padding:10px 14px;font-size:var(--t-num);font-weight:700;color:var(--success-ink);min-height:48px;display:flex;align-items:center}
.ovgrid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s-3)}
@media(min-width:1024px){.ovgrid{grid-template-columns:repeat(4,1fr)}}
.ovtile{background:transparent;border:0;border-top:1px solid var(--line);border-radius:0;padding:var(--s-3) 2px}
.ovtile .l{font-size:var(--t-sm);color:var(--muted);font-weight:600}
.ovtile .v{font-size:var(--t-page);font-weight:700;margin-top:4px}
.ovtile .s{font-size:var(--t-sm);color:var(--muted)}
.chart .gridline{stroke:var(--line);stroke-width:1}
.mt8{margin-top:var(--s-2)}.mt12{margin-top:var(--s-3)}.mb12{margin-bottom:var(--s-3)}.subhead{font-size:var(--t-title);margin:var(--s-4) 0 var(--s-2)}.nomargin{margin:0}.flex1{flex:1;min-width:0}.mlauto{margin-left:auto}.goldborder{border:1px solid var(--gold)}
.chart text{font-family:inherit}

/* Feedback 21:56 lanjutan */
.req{color:var(--muted)}
/* Fase 1: validasi sebaris, legenda, dialog paksa layar penuh */
.calc{font-size:var(--t-sm);font-weight:600;margin-top:6px;min-height:18px}
.calc.bad{color:var(--danger-ink)}
.req-legend{font-size:var(--t-sm);color:var(--muted);margin:8px 0 0}
.btn{transition:background-color 120ms,transform 120ms}
.btn:not(:disabled):active{transform:scale(.97)}
.stale-note{color:var(--warning-ink);font-weight:600}
dialog.forcefull[open]{position:fixed;inset:0;width:100vw;max-width:100vw;height:100dvh;max-height:100dvh;border-radius:0;margin:0;padding:var(--s-6);display:flex;flex-direction:column;justify-content:center}
dialog.forcefull::backdrop{background:var(--bg)}
.combo-chips{display:flex;gap:6px;flex-wrap:wrap;margin-top:4px}
.combo-chips i{font-style:normal;font-size:var(--t-xs);font-weight:600;background:var(--surface);color:var(--ink);border-radius:var(--r-chip);padding:2px 8px}
.combo-chips i.bad{background:var(--danger-soft);color:var(--danger-ink)}
.lockwrap{position:relative}
.lockwrap svg{position:absolute;right:12px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--muted);pointer-events:none}
.ctxgrid{display:grid;grid-template-columns:1fr 1fr;gap:var(--s-3)}
.stickybar{position:sticky;bottom:calc(64px + env(safe-area-inset-bottom));z-index:5;background:var(--card);border:1px solid var(--line);border-radius:var(--r-inner);padding:var(--s-2);box-shadow:var(--shadow-pop)}
@media(min-width:1024px){.stickybar{bottom:16px}}
.quickbtn .chev{color:var(--muted);display:grid}.quickbtn .chev svg{width:16px;height:16px}
.charttip{font-size:var(--t-xs);color:var(--muted)}
input,select,textarea,button{scroll-margin-bottom:120px;scroll-margin-top:84px}
.card{scroll-margin-top:84px}
.chart-tip{position:fixed;z-index:60;background:var(--ink);color:var(--primary-ink);padding:8px 11px;border-radius:var(--r-inner);font-size:var(--t-sm);font-weight:600;box-shadow:var(--shadow-pop);pointer-events:none;max-width:240px}

/* ===== Struktur 13 Des: halaman terpisah + subnav ===== */
.subnav{display:flex;gap:6px;flex-wrap:wrap;margin:0 0 var(--s-3)}
.subnav button{min-height:44px;padding:0 12px;border:1px solid var(--line);border-radius:999px;background:var(--card);color:var(--muted);font-weight:600;font-size:var(--t-sm)}
.subnav button[aria-current="page"]{background:var(--primary);border-color:var(--primary);color:var(--primary-ink)}
.segnav{display:flex;gap:2px;background:var(--surface);border:1px solid var(--line);border-radius:999px;padding:3px;margin-bottom:var(--s-3)}
.segnav button{flex:1;min-height:44px;padding:0 8px;border-radius:999px;font-weight:600;font-size:var(--t-sm);color:var(--muted);white-space:nowrap}
.segnav button[aria-pressed="true"]{color:var(--primary-ink);background:var(--primary)}
.sumstrip{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s-2);margin-bottom:var(--s-3)}
@media(min-width:640px){.sumstrip{grid-template-columns:repeat(4,minmax(0,1fr))}}
.sumtile{background:var(--card);border:1px solid var(--line);border-radius:var(--r-card);padding:10px 12px;box-shadow:var(--clay-sm)}
.sumtile .l{font-size:var(--t-xs);color:var(--muted);font-weight:600}
.sumtile .v{font-size:var(--t-num);font-weight:700;margin-top:2px}
.sumtile .s{font-size:var(--t-xs);color:var(--muted)}
.lockedcard{text-align:left}
.ovtable{margin-top:var(--s-2)}

/* ===== Fase 4 (v1.7.0): kerangka bersama H1, antrean, tile 390, nav utuh ===== */
main{padding-bottom:calc(80px + env(safe-area-inset-bottom))}
.card{padding:var(--s-3);border:1px solid transparent}
.card h2{font-size:var(--t-title);line-height:1.3}
.pagehead{display:grid;grid-template-columns:minmax(0,1fr) auto;align-items:start;gap:var(--s-2) var(--s-3)}
.pagehead>div:first-child{min-width:0}
.pagehead h1,.pagehead h2{font-size:var(--t-page);line-height:1.2;overflow-wrap:break-word}
.pagehead .sub{overflow-wrap:break-word}
.pagehead .btn{white-space:normal;text-align:center}
@media(max-width:540px){.pagehead{grid-template-columns:minmax(0,1fr)}.pagehead .btn{justify-self:start}}
.cardhead{flex-wrap:wrap}.cardhead>div{min-width:0;flex:1 1 150px}
.cardhead h2{overflow-wrap:break-word}
.btn{white-space:normal}
.pill{border-radius:var(--r-pill);max-width:100%;white-space:normal;overflow-wrap:break-word;line-height:1.35}
.link{white-space:normal}
input,select,textarea{border-color:var(--field-border)}
input[type=file]{font-size:var(--t-num)}
label{font-size:var(--t-sm)}
.navgroup,.sheet .group{font-family:var(--font-mono);font-size:var(--t-label);font-weight:600;letter-spacing:.05em;text-transform:uppercase}
table.rep th{font-family:var(--font-mono);font-size:var(--t-label);font-weight:600;letter-spacing:.05em;text-transform:uppercase}
.repwrap{overflow-x:auto;max-width:100%}
table.rep td:first-child,table.rep th:first-child{position:sticky;left:0;background:var(--card)}
/* Beranda: antrean di bawah sapaan, KPI netral 2x2, tile utility 2x2 di <=700 */
.hero h1{font-family:var(--font-display);font-size:var(--t-page);line-height:1.2;font-weight:700;color:var(--heading)}
.kpis{grid-template-columns:repeat(2,minmax(0,1fr))}
@media(min-width:701px){.kpis{grid-template-columns:repeat(4,minmax(0,1fr))}}
.kpi{min-height:0;border-radius:var(--r-card);padding:var(--s-3);border:1px solid transparent}
html[data-theme="dark"] .kpi{border-color:var(--line)}
.kpi-label{min-height:0}
.uboxes{grid-template-columns:repeat(2,minmax(0,1fr))}
@media(min-width:701px){.uboxes{grid-template-columns:repeat(4,minmax(0,1fr))}}
.ubox{background:var(--card);border:1px solid var(--line);border-radius:var(--r-tile);box-shadow:var(--shadow-card);padding:10px;min-height:44px;min-width:0}
.ubox-name{white-space:normal;overflow-wrap:break-word}
.ubox-big{min-height:0;flex-direction:row;align-items:baseline;gap:4px;flex-wrap:wrap}
.ubox-sub{min-height:0;white-space:normal}
.utrend{flex-wrap:wrap;line-height:1.35}
.utrend .cmp{color:var(--muted);font-weight:400}
.alertcard .alerthead{flex-wrap:wrap}
.alerthead .cnt{background:var(--accent-soft);color:var(--accent-ink);border-radius:var(--r-pill);padding:3px 10px;font-size:var(--t-label);font-weight:600}
.alertrow{min-height:56px}
.alertrow b,.alertrow .meta{overflow-wrap:anywhere}
.costhead h2,.utilhead h2{white-space:normal}
.seg3{border-radius:var(--r-pill);height:auto;padding:4px}
.seg3 button{min-height:44px;margin:0;border-radius:var(--r-pill);font-size:var(--t-sm)}
.seg3 button[aria-pressed="true"]{border:0}
.segnav{overflow-x:auto}
.subnav button{white-space:normal;text-align:center}
.cost-amt,.cost-amt2{font-family:var(--font-body)}
.spark-wrap{flex-wrap:wrap;min-width:0}
.spark-label{white-space:normal}
.legenda{display:flex;flex-wrap:wrap;gap:4px 14px;font-size:var(--t-label);color:var(--muted);margin-top:var(--s-2)}
.legenda span{display:inline-flex;align-items:center;gap:6px}
.legenda .sw{width:10px;height:10px;border-radius:3px;flex:none}
.emptybox{padding:var(--s-3) 2px;color:var(--muted);font-size:var(--t-sm)}
.emptybox b{color:var(--ink);display:block;font-size:var(--t-body);margin-bottom:2px}
.emptybox .btn{margin-top:var(--s-2)}
.combo-empty{text-align:left}
.combo-chips i.bad{background:var(--danger-soft);color:var(--danger-ink)}
.combo-chips i.warn{background:var(--warning-soft);color:var(--warning-ink)}
.stockwarn{background:var(--danger-soft);color:var(--danger-ink);border-radius:var(--r-field);padding:11px 14px;font-size:var(--t-sm);margin:var(--s-2) 0}
.stockwarn b{display:block}
.stockwarn .btn{margin-top:var(--s-2)}
.lockedcard .btnrow{margin-top:var(--s-3)}
/* Bottom nav 64px + safe-area, label Input utuh di dalam nav */
.bottomnav{height:calc(64px + env(safe-area-inset-bottom));grid-template-columns:repeat(5,minmax(0,1fr));padding:0 2px env(safe-area-inset-bottom)}
.bottomnav button{min-height:56px;padding:4px 2px 7px;align-content:end;justify-items:center}
.bottomnav button span{white-space:nowrap}
.bottomnav button.center{margin-top:-12px;min-height:64px;align-content:end;gap:2px;padding-bottom:4px}
.bottomnav .dot{font-size:var(--t-micro)}
.iconbtn .dot{font-size:var(--t-micro)}
.stickybar{bottom:calc(72px + env(safe-area-inset-bottom))}
.sheet{border-radius:24px 24px 0 0;overscroll-behavior:contain}
dialog{overscroll-behavior:contain}
@media(max-width:430px){.topbar .brand span{display:none}}
@media(max-width:360px){.topbar .mark-img{display:none}}
@media(hover:hover) and (pointer:fine){.btn:hover{background:var(--primary-dark)}.btn.secondary:hover{background:var(--surface)}.kpi:hover{background:var(--field)}.modrow:hover{background:var(--field)}}
button{touch-action:manipulation;-webkit-tap-highlight-color:transparent}
.btn:not(:disabled):active,.kpi:active,.ubox:active,.alertrow:active{transform:scale(.97)}
@media(prefers-reduced-motion:reduce){.btn:active,.kpi:active,.ubox:active,.alertrow:active{transform:none}}
@media print{.sheetwrap,.pop{display:none!important}}

/* ===== Gerbang 5 (v1.7.2): desktop utuh, densitas, a11y, CWV ===== */
/* Sesi tersimpan: login tidak digambar; shell tampil sesudah data siap
   (body.ready) dalam satu paint — tidak ada lompatan layout. */
html.has-session .login-screen{display:none}
html.has-session .shell{display:flex;visibility:hidden}
body.logged .shell{visibility:hidden}
body.logged.ready .shell{visibility:visible}
body:not(.logged) .shell{display:none}
/* Anak layar satu kolom tidak boleh menciptakan kolom implisit. */
.screen.active>*{min-width:0;grid-column:1/-1}
.costhead{flex-wrap:wrap}
.costhead .grow{flex:1 1 140px}
html[data-theme="dark"] .kpi-ic.cat-solid{color:var(--primary-ink)}
/* Densitas Beranda 390: antrean rapat, KPI satu baris 4 (referensi rapat),
   tile utility masuk lipatan pertama. Target sentuh tetap >=44. */
.screen[data-screen="beranda"].active{gap:8px}
.hero-top{height:auto;min-height:22px;flex-wrap:wrap}
.op-pill{height:auto;min-height:24px;white-space:normal}
.alertcard{padding:10px 12px}
.alerthead{min-height:44px}
.alerthead .link{margin-top:0;margin-bottom:0}
.alertrow{min-height:52px;padding:7px 0;gap:10px}
.alertrow .pill{flex:none;white-space:nowrap}
.alertrow b,.alertrow .meta{overflow-wrap:anywhere}
@media(max-width:430px){.alertrow{flex-wrap:wrap}}
.alertrow .kpi-ic{width:32px;height:32px;border-radius:10px}
.alertrow b{font-size:var(--t-body);line-height:1.3}
.alertrow .meta{font-size:var(--t-label);line-height:1.35}
.kpis{grid-template-columns:repeat(4,minmax(0,1fr));gap:6px}
.kpi{padding:8px;row-gap:2px;border-radius:16px}
.kpi .kpi-ic{width:28px;height:28px;border-radius:9px;margin-bottom:2px}
.kpi .kpi-ic svg{width:16px;height:16px}
.kpi-label{font-size:var(--t-label);line-height:1.25}
.kpi-num{font-size:var(--t-num);line-height:1.2;white-space:nowrap}
.kpi-sub{font-size:var(--t-label);line-height:1.3;overflow-wrap:anywhere}
@media(max-width:359px){.kpis{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(min-width:1024px){.kpi{padding:12px}.kpi .kpi-ic{width:36px;height:36px}.kpi .kpi-ic svg{width:20px;height:20px}}
/* Donut: caption basis di bawah grid, maks 2 baris, bukan kolom sempit. */
.ringcap{display:none}
.costcap{font-size:var(--t-label);line-height:1.4;color:var(--muted);font-weight:500;text-align:center;margin:8px auto 0;max-width:34ch}
.costfoot{flex-wrap:wrap}
.spark-wrap{flex:1 1 180px}
.spark-wrap svg{max-width:100%}
/* Segmen periode: target >=44 dan tidak meluber pada teks 200%. */
.utilhead{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;margin-bottom:10px}
.utilhead .ttl{display:flex;align-items:center;gap:10px;min-width:0}
.seg3{max-width:100%;flex-wrap:wrap;height:auto}
.seg3 button{min-width:44px;padding:0 8px}
.utilhead h2{overflow-wrap:anywhere}
.cost-col .cl,.cost-col .cs{overflow-wrap:break-word}
@media(max-width:430px){.utilhead .ttl .kpi-ic{display:none}.seg3 button{font-size:var(--t-label)}}
/* Bilah aksi Input Utility tidak menimpa bantuan/field: ruang bawah form
   >= tinggi bilah + nav, dan bilah berhenti sebelum akhir form. */
#utilityForm{padding-bottom:calc(150px + env(safe-area-inset-bottom))}
.stickybar{bottom:calc(72px + env(safe-area-inset-bottom))}
.actions.two{grid-template-columns:minmax(0,1fr) minmax(0,1fr)}
.stickybar .btn{min-width:0;overflow-wrap:break-word;padding:0 8px}
/* Tanggal/jam Indonesia: field teks dd/mm/yyyy + HH.mm, picker native. */
.datewrap{position:relative}
.datewrap input{padding-right:52px}
.datewrap .pickbtn{position:absolute;right:2px;top:2px;width:44px;height:44px;display:grid;place-items:center;color:var(--muted);border-radius:var(--r-field)}
.datewrap .pickbtn svg{width:20px;height:20px}
.datewrap:has(input:disabled) .pickbtn{opacity:.45;pointer-events:none}
.nativepick{position:absolute;opacity:0;pointer-events:none;width:44px;height:44px;right:0;top:0}
/* Teks root 200%: nav bawah membungkus, tidak bertumpuk/terpotong. */
.bottomnav{height:auto;min-height:calc(64px + env(safe-area-inset-bottom))}
.bottomnav button{min-height:56px;min-width:0}
.bottomnav button span{line-height:1.15;text-align:center}
.bottomnav button.center .circ{flex:none}
.bottomnav button.active{color:var(--heading)}
.bottomnav button.center.active{color:var(--heading)}
.bottomnav button.center.active::before{content:'';position:absolute;top:0;left:50%;transform:translateX(-50%);width:16px;height:2px;border-radius:1px;background:var(--gold)}
.bottomnav button.center.active .circ{box-shadow:0 0 0 3px var(--gold),0 4px 10px rgba(0,38,140,.28)}
/* Pill bertumpuk: subnav jadi tautan teks ringkas satu baris gulir,
   segnav tetap segmented — dua pola berbeda, bukan dua baris pill sama. */
.subnav{gap:2px;margin-bottom:8px;flex-wrap:nowrap}
.subnav button{min-height:44px;padding:0 10px;border:0;border-radius:10px;background:transparent;font-size:var(--t-sm);white-space:nowrap}
.subnav button[aria-current="page"]{background:var(--accent-soft);color:var(--accent-ink);box-shadow:inset 0 -2px 0 var(--focus)}
.segnav{margin-bottom:10px}
.segnav button{white-space:nowrap}
.sumtile{padding:9px 11px}
.sumtile .v{font-size:var(--t-num)}
/* Laporan ringkasan: tile kartu ber hierarki, bukan grid teks polos. */
.ovgrid{gap:8px}
.ovtile{background:var(--field);border:1px solid var(--line);border-radius:var(--r-tile);padding:10px 12px}
.ovtile .l{font-size:var(--t-label);line-height:1.3}
.ovtile .v{font-size:14px;line-height:1.25;white-space:nowrap;letter-spacing:-.01em}
.ovtile .s{font-size:var(--t-label);line-height:1.35}
@media(max-width:430px){.ovgrid{grid-template-columns:repeat(2,minmax(0,1fr))}}
/* Kalibrasi: nama data induk sebaris kecil, bukan baris derau tiap alat. */
.meta .induk{color:var(--muted)}
input[aria-invalid="true"],select[aria-invalid="true"],textarea[aria-invalid="true"]{border-color:var(--danger);box-shadow:0 0 0 3px var(--danger-soft)}
@media(prefers-reduced-motion:reduce){.sheetwrap,.sheet,.pop{animation:none}}

/* Fase 4 perbaikan gerbang: nav login + overflow 320 */
body:not(.logged) .bottomnav{display:none!important}
main,.screen,.card,.field,.ctxgrid>*,.grid2>*,.kpis>*,.uboxes>*{min-width:0}
input,select,textarea{max-width:100%}
.repwrap{overflow-x:auto;max-width:100%}
.segnav,.subnav{overflow-x:auto;max-width:100%;scrollbar-width:none}
.segnav::-webkit-scrollbar,.subnav::-webkit-scrollbar{display:none}
table.rep{min-width:0}
.ovtile,.sumtile{min-width:0}
.segnav button{min-width:0;overflow:hidden;text-overflow:ellipsis}
.shell>*{min-width:0}
.screen.active{grid-template-columns:minmax(0,1fr)}
body{overflow-x:visible}
.topbar{position:sticky;top:0;z-index:20}

/* ===== Redesign IA+visual v1.8.0 (ruling gerbang K1-K15) =====
   Token Sari Roti: biru dasar/aksi, kuning perhatian+hari ini, merah bahaya.
   Kartu berbobot: L1 hero, L2 standar, L3 ringkas, L4 baris. Ritme 8/24/32. */
:root{--attention:#B45309;--attention-fill:#E9B44C;--attention-soft:#FBF0D3;
  --danger-brand:#E30613;--t-hero-num:2.125rem;--t-page2:1.375rem}
html[data-theme="dark"]{--attention:#F2CE84;--attention-soft:#3A2F14;--danger-brand:#FF8A80}
.screen.active{gap:24px}
main{padding-bottom:calc(104px + env(safe-area-inset-bottom))}
.utilboxes{background:transparent;border:0;box-shadow:none;padding:0}
.utilhead{flex-direction:column;align-items:stretch;gap:8px}
.utilhead .seg3{width:100%}
.utilhead .seg3 button{flex:1}
.screen[data-screen="beranda"].active{gap:16px}
.card{border-radius:16px}
.herocard{border-radius:20px;padding:20px;border-left:3px solid var(--primary);
  box-shadow:0 8px 24px rgba(0,38,140,.08)}
html[data-theme="dark"] .herocard{box-shadow:none}
.hero-label{font-size:var(--t-sm);color:var(--muted);font-weight:600;margin:0}
.hero-num{font-size:var(--t-hero-num);font-weight:700;line-height:1.1;letter-spacing:-.02em;
  font-variant-numeric:tabular-nums;margin:4px 0 2px;overflow-wrap:anywhere}
.hero-num small{font-size:var(--t-num);color:var(--muted);font-weight:600;letter-spacing:0}
.hero-sub{font-size:var(--t-sm);color:var(--muted);margin:0;line-height:1.5}
.hero-act{margin-top:16px;display:flex;gap:8px;flex-wrap:wrap}
.hero-act .btn{flex:1 1 auto}
.attnline{display:flex;align-items:center;gap:10px;width:100%;min-height:48px;text-align:left;
  background:var(--attention-soft);color:var(--ink);border-radius:12px;padding:8px 12px;
  font-size:var(--t-sm);font-weight:600;transition:transform 120ms}
.attnline:active{transform:scale(.99)}
.attnline .attn-ic{flex:none;display:grid;color:var(--attention)}
.attnline .attn-ic svg{width:20px;height:20px}
.attnline .attn-txt{flex:1;min-width:0;line-height:1.35}
.attnline .chev{flex:none;display:grid;color:var(--muted)}
.attnline .chev svg{width:20px;height:20px}
.attnline.calm{background:var(--success-soft)}
.attnline.calm .attn-ic{color:var(--success-ink)}
.sumline{font-size:var(--t-sm);color:var(--muted);margin:0;line-height:1.55;font-variant-numeric:tabular-nums}
.sumline b{color:var(--ink)}
.ctxlink{font-size:var(--t-sm);color:var(--muted);margin:12px 0 0}
.ctxlink .link{min-height:44px;padding:0 2px;color:var(--link)}
.modnav{display:grid;gap:0;background:var(--card);border-radius:16px;padding:4px 16px;
  box-shadow:var(--shadow-card)}
html[data-theme="dark"] .modnav{border:1px solid var(--line)}
.modnav .modrow{border-top:1px solid var(--line);border-radius:0;padding:10px 0;min-height:56px}
.modnav .modrow:first-child{border-top:0}
.modrow .moddesc{display:block;font-size:var(--t-sm);color:var(--muted);font-weight:400;line-height:1.4}
.modrow .chev{flex:none;display:grid;color:var(--muted)}
.modrow .chev svg{width:20px;height:20px}
.modrow .modbadge{flex:none;background:var(--danger-brand);color:#fff;font-size:var(--t-label);
  font-weight:700;border-radius:999px;padding:1px 8px}
.modrow.logout{color:var(--danger-ink)}
.sheet{max-height:88dvh;border-radius:20px 20px 0 0;overscroll-behavior:contain}
.sheet::before{content:'';display:block;width:36px;height:4px;border-radius:2px;
  background:var(--line);margin:0 auto 10px}
.sheetwrap{background:rgba(11,18,32,.48)}
.quickbtn .chev{flex:none;display:grid;color:var(--muted)}
.quickbtn .chev svg{width:20px;height:20px}
.alertrow .chev svg{width:20px;height:20px}
.alertrow.danger{background:var(--danger-soft);border-radius:12px;padding-left:10px;padding-right:10px}
.alertgroup{font-size:var(--t-title);font-weight:600;margin:0 0 4px}
.iconbtn .dot{background:var(--danger-brand);color:#fff}
.avatar span{background:var(--accent-soft);color:var(--accent-ink);border:1.5px solid var(--attention-fill)}
.avatar:focus-visible{outline:none}
.avatar:focus-visible span{outline:2px solid var(--focus);outline-offset:2px}
.login-band{height:6px;border-radius:3px;background:var(--primary);margin-bottom:16px;position:relative}
.login-band::after{content:'';position:absolute;left:0;right:0;bottom:-3px;height:3px;
  border-radius:2px;background:var(--attention-fill)}
.login-ctx{font-weight:600;color:var(--ink)}
/* filter pil: target ketuk tiap pil >=48px (K12), semantik aria-pressed */
.segnav{display:flex;gap:4px;background:var(--surface);border-radius:999px;padding:4px;overflow-x:auto;scrollbar-width:none}
.segnav::-webkit-scrollbar{display:none}
.segnav button{flex:1 0 auto;min-height:48px;padding:0 16px;border-radius:999px;font-weight:600;
  font-size:var(--t-body);color:var(--muted);white-space:nowrap;transition:background-color 150ms,color 150ms}
.segnav button[aria-pressed="true"]{background:var(--primary);color:var(--primary-ink)}
.seg3{height:auto;padding:4px;border-radius:999px}
.seg3 button{min-height:48px;margin:0;padding:0 14px;border-radius:999px;font-size:var(--t-sm)}
.seg3 button[aria-pressed="true"]{border:0}
/* tabel laporan >=431px; <=430px daftar-kartu (spec v1.8.1 §1.2) */
.meterrow{display:flex;justify-content:space-between;gap:12px;padding:10px 0;border-top:1px solid var(--line)}
.meterrow:first-child{border-top:0}
.meterrow .m2{font-size:var(--t-sm);color:var(--muted)}
.meterrow .mv{font-weight:700;font-variant-numeric:tabular-nums;text-align:right;flex:none}
.chartdetail{min-height:48px;display:grid;align-content:center;padding:8px 12px;margin-top:8px;
  background:var(--field);border-radius:12px;font-size:var(--t-body)}
.chartdetail b{font-variant-numeric:tabular-nums}
.chartdetail .cd-sub{font-size:var(--t-sm);color:var(--muted)}
.chart svg:focus-visible{outline:2px solid var(--focus);outline-offset:2px;border-radius:8px}
.chart .slot{cursor:pointer}
/* stok: baris ringkas L4 */
#stockTable .row{contain-intrinsic-size:auto 64px;padding:10px 2px}
#stockTable .amt{font-size:var(--t-num)}
.ovgrid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}
@media(max-width:420px){.ovgrid{grid-template-columns:1fr 1fr 1fr;gap:6px}}
/* donut ramping hanya Laporan Sparepart (K1) */
.costgrid{grid-template-columns:minmax(0,1fr) 88px minmax(0,1fr)}
.ring{width:88px;height:88px}
.cost-amt{font-size:1.25rem}
.ringcap{display:block;font-size:var(--t-sm);text-align:left;margin:10px 0 0}
.bottomnav button.flat{min-height:56px}
@media(min-width:1024px){
  .screen.active{max-width:880px}
  .herocard{padding:24px}
  .modnav{grid-template-columns:1fr 1fr;column-gap:24px}
  .modnav .modrow:nth-child(2){border-top:0}
}
@media print{.attnline,.modnav,#expOpen{display:none!important}}

/* ===== Perbaikan v1.8.1 (spec-perbaikan-v181): token/komponen dulu =====
   Angka = satu unit tak terpisah (nowrap+tabular); yang dikorbankan format
   ringkas/layout daftar-kartu, tidak pernah keutuhan token. Chip pastel =
   identitas modul, warna jenuh = status. Kartu 3 bobot: hero berbayang
   lembut, bagian berborder, baris daftar berpemisah. */
:root{--r-card:16px}
.card{border:1px solid var(--line);box-shadow:none;border-radius:16px}
html[data-theme="dark"] .card{border:1px solid var(--line)}
.herocard{border-left:3px solid var(--attention-fill);box-shadow:0 8px 24px rgba(0,38,140,.07)}
html[data-theme="dark"] .herocard{box-shadow:none}
.screen.active{gap:20px}
.hero-num{font-size:clamp(24px,7.5vw,32px);white-space:nowrap;overflow-wrap:normal;word-break:normal}
.kpi-num,.cost-amt,.cost-amt2,.ovtile .v,.sumtile .v,.row .amt,.mcard-big,.ubox-big,.meterrow .mv,.kv dd{white-space:nowrap;overflow-wrap:normal;word-break:normal;font-variant-numeric:tabular-nums}
.kpi,.ovtile,.sumtile{overflow-wrap:normal}
table.rep td,table.rep th{white-space:nowrap;overflow-wrap:normal;word-break:normal;padding:10px 8px}
table.rep th{text-transform:none;letter-spacing:0;font-family:var(--font-body);font-size:12.5px;font-weight:600}
table.rep td.wrap{white-space:normal;overflow-wrap:break-word}
.repwrap{overflow-x:auto}
.daylist{display:none}
.dayrow{display:grid;grid-template-columns:minmax(72px,auto) 1fr;gap:2px 12px;padding:10px 2px;border-top:1px solid var(--line);min-height:56px;align-content:center}
.dayrow:first-child{border-top:0}
.dayrow .d1{font-weight:600;font-size:14px;white-space:nowrap}
.dayrow .d2{color:var(--muted);font-size:12.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dayrow .v1{text-align:right;font-weight:700;font-size:15px;white-space:nowrap;font-variant-numeric:tabular-nums}
.dayrow .v2{text-align:right;color:var(--muted);font-size:13px;white-space:nowrap;font-variant-numeric:tabular-nums}
.dayrow.emptyrow{grid-template-columns:1fr;color:var(--muted);font-size:14px}
.dotwarn{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--attention-fill);margin-right:8px;flex:none}
.daytotal{display:flex;justify-content:space-between;align-items:center;gap:12px;background:var(--field);border-radius:12px;padding:12px;margin-top:8px;font-weight:600}
.daytotal .num{font-weight:700;font-size:15px;white-space:nowrap}
.daycap{font-size:12.5px;color:var(--muted);margin:0 0 4px}
.chartlegend{display:flex;flex-wrap:wrap;gap:4px 16px;font-size:13px;color:var(--muted);margin:0 0 8px;align-items:center}
.chartlegend .dash{display:inline-block;width:16px;border-top:2px dashed var(--muted);vertical-align:middle;margin-right:6px}
.chartlegend .goldsw{display:inline-block;width:10px;height:10px;border-radius:3px;background:var(--attention-fill);vertical-align:middle;margin-right:6px}
.chartlegend .reddash{display:inline-block;width:16px;border-top:2px dashed var(--danger);vertical-align:middle;margin-right:6px}
.stockhead{display:flex;justify-content:space-between;gap:12px;font-size:12.5px;font-weight:600;color:var(--muted);padding:8px 2px 4px}
.row .amt.zero{color:var(--muted);font-weight:400}
.row .amt .unit{font-size:12.5px;color:var(--muted);font-weight:500}
.lowdot{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--attention-fill);margin-left:6px;vertical-align:middle}
.morewrap{display:grid;gap:6px;justify-items:center;padding:12px 0 4px}
.morewrap .meta{color:var(--muted);font-size:12.5px}
.calgroup{font-size:13px;font-weight:600;margin:16px 0 4px;color:var(--ink)}
.calgroup:first-child{margin-top:4px}
.calgroup.late{color:var(--danger-ink)}
.calrow{display:grid;grid-template-columns:36px minmax(0,1fr) auto;gap:12px;align-items:center;padding:10px 2px;border-top:1px solid var(--line);min-height:60px}
.calrow.late{border-left:3px solid var(--danger-brand);padding-left:9px}
.calrow .kpi-ic{width:36px;height:36px;border-radius:12px;margin:0}
.calrow .kpi-ic svg{width:18px;height:18px}
.calrow strong{display:block;font-size:14.5px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.calrow .meta{color:var(--muted);font-size:12.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.calrow .due{text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap;font-weight:600;font-size:13.5px}
.calrow .rel{display:block;text-align:right;color:var(--muted);font-size:12.5px;font-weight:400;white-space:nowrap}
.calrow.late .rel{color:var(--danger-ink);font-weight:600}
.bottomnav button span{white-space:nowrap;overflow-wrap:normal;word-break:normal}
@media(max-width:430px){.bottomnav{grid-template-columns:.95fr 1.3fr .9fr .95fr .9fr;padding:0}
  .reptable{display:none}.daylist{display:block}
  .ovgrid{grid-template-columns:1fr 1fr}.ovtile:last-child{grid-column:span 2}
  .costgrid{grid-template-columns:1fr 1fr;grid-template-areas:"a b" "ring ring";gap:12px}
  .costgrid .cost-col:first-child{grid-area:a}.costgrid .cost-col:last-child{grid-area:b}
  .costgrid .ringwrap{grid-area:ring}
  .cost-amt,.cost-amt2{font-size:18px}}
.attnline .attn-txt{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.btn:disabled{background:var(--surface);color:var(--muted);box-shadow:none;opacity:1;cursor:not-allowed}
.btn{transition:background-color 150ms cubic-bezier(.23,1,.32,1),transform 150ms cubic-bezier(.23,1,.32,1)}
.btn:not(:disabled):active{transform:scale(.96)}
.totalbox{background:var(--field);color:var(--muted)}
.totalbox.has{background:var(--success-soft);color:var(--success-ink)}
.consumption{background:var(--field)}
.modrow{min-height:64px}
.modrow .kpi-ic,.quickbtn .kpi-ic,.pagehead-ttl .kpi-ic{width:40px;height:40px;border-radius:12px;margin:0}
.modrow .kpi-ic svg,.quickbtn .kpi-ic svg,.pagehead-ttl .kpi-ic svg{width:20px;height:20px}
.kpi-ic svg{stroke-width:1.8}
.ubox{min-height:0;padding:14px;border-radius:16px;background:var(--card);box-shadow:none}
.ubox .kpi-ic{width:40px;height:40px;border-radius:12px;margin:0}
.ubox .kpi-ic svg{width:20px;height:20px}
.ubox-name{font-size:13px;font-weight:600;white-space:normal}
.ubox-big{font-size:22px;font-weight:700;min-height:0}
.ubox-big.padat{font-size:18px}
.ubox-big.miss{color:var(--muted);font-size:18px}
.ubox-sub{min-height:0}
.mcard{display:grid;grid-template-columns:40px minmax(0,1fr);gap:12px;align-items:start;padding:12px 2px}
.mcard .kpi-ic{width:40px;height:40px;border-radius:12px;margin:0}
.mcard .kpi-ic svg{width:20px;height:20px}
.mcard-main{min-width:0;display:block}
.mcard-big{font-size:20px}
.mcard-big.miss{color:var(--muted);font-size:18px}
.meterrow .mv small{display:block;font-size:12.5px;color:var(--muted);font-weight:500}
.sumline b{white-space:nowrap}
.segnav{scrollbar-width:none}
@media(prefers-reduced-motion:reduce){.btn{transition:none}.btn:not(:disabled):active{transform:none}}

/* v1.8.1 lanjutan: baris tidak luber 320px, token kode tidak pecah */
.row{flex-wrap:wrap}.row .main{flex:1 1 140px}
.row .rowside{flex:0 1 auto;min-width:0;max-width:100%}
.rowside .meta{white-space:normal;overflow-wrap:break-word;text-align:right}
.row .main,.row .main strong,.row .meta,.alertrow b,.alertrow .meta,.queue .grow,.queue b,.queue span{overflow-wrap:break-word}
.pill{white-space:nowrap}
.kv dd{white-space:normal;overflow-wrap:break-word}
</style>
</head>
<body>
<div id="splash" aria-hidden="true" hidden>
  <video id="splashVideo" muted autoplay playsinline preload="none" poster="/assets/splash-light-poster.jpg"></video>
  <button class="skip" type="button">Lewati</button>
</div>
<script>
(function(){
  var sp=document.getElementById('splash'),v=document.getElementById('splashVideo');
  var reduce=window.matchMedia&&window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var seen=false;try{seen=sessionStorage.getItem('ess-splash')==='1'}catch(e){}
  if(reduce||seen){sp.remove();return}
  try{sessionStorage.setItem('ess-splash','1')}catch(e){}
  var dark=document.documentElement.dataset.theme==='dark';
  if(dark){sp.classList.add('dark');v.poster='/assets/splash-dark-poster.jpg'}
  sp.hidden=false;
  var done=false;
  function finish(){if(done)return;done=true;document.removeEventListener('keydown',onKey,true);
    sp.classList.add('gone');setTimeout(function(){sp.remove()},420)}
  function onKey(e){e.preventDefault();e.stopPropagation();finish()}
  sp.addEventListener('click',function(e){e.stopPropagation();finish()});
  document.addEventListener('keydown',onKey,true);
  v.addEventListener('ended',finish);
  v.addEventListener('error',finish);
  /* Video splash owner tetap, tetapi unduhannya ditunda sesudah paint
     pertama agar tidak berebut bandwidth dengan logo/form login (LCP). */
  function mulaiVideo(){if(done)return;v.src=dark?'/assets/splash-dark.mp4':'/assets/splash-light.mp4';
    var p=v.play();if(p&&p.catch)p.catch(finish)}
  if(document.readyState==='complete')setTimeout(mulaiVideo,350);
  else window.addEventListener('load',function(){setTimeout(mulaiVideo,350)});
  setTimeout(finish,5600);
})();
if('serviceWorker' in navigator){window.addEventListener('load',function(){navigator.serviceWorker.register('/sw.js').catch(function(){})})}
</script>
<div class="login-screen" id="loginScreen">
  <div class="login-wrap">
    <img class="logo-img login-logo" src="/assets/icons/logo-login-360.png" alt="ESS — Engineering Smart System" width="360" height="182" fetchpriority="high" decoding="async">
    <section class="login-card" aria-labelledby="loginTitle">
      <div class="login-band" aria-hidden="true"></div>
      <h2 id="loginTitle">Engineering Smart System</h2>
      <p class="sub login-ctx">PT Nippon Indosari Corpindo Tbk · Plant Banjarmasin</p>
      <p class="sub">Monitoring utility, sparepart, dan kalibrasi plant. Masuk dengan NIK.</p>
      <form id="loginForm" novalidate>
        <div class="field"><label for="username">NIK</label>
          <input id="username" type="text" inputmode="numeric" autocomplete="username" autocapitalize="none" spellcheck="false" placeholder="NIK"></div>
        <div class="field"><label for="pass">Kata sandi</label>
          <div class="passwrap"><input id="pass" type="password" autocomplete="current-password" placeholder="Kata sandi">
          <button class="eyebtn" type="button" id="eyeBtn" aria-label="Lihat kata sandi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg></button></div></div>
        <button class="btn block" id="loginBtn" type="submit">Masuk</button>
        <button class="link" type="button" id="forgotBtn" aria-expanded="false" aria-controls="forgotPanel">Lupa kata sandi?</button>
        <div id="forgotPanel" hidden>
          <p class="hint">Kata sandi direset oleh Administrator. Sampaikan NIK Anda kepada Administrator, lalu masuk dengan kata sandi baru dari beliau. Kata sandi baru wajib diganti lagi saat pertama masuk.</p>
        </div>
        <div class="msg" id="loginMsg" role="alert"></div>
      </form>
    </section>
  </div>
</div>
<div class="app shell" id="app">
  <aside class="sidebar" aria-label="Navigasi utama">
    <div class="brandrow"><img class="logo-img side-logo" data-src="/assets/icons/logo-horizontal-336.png" alt="ESS — Engineering Smart System" width="336" height="69"><button class="iconbtn mlauto" id="collapseBtn" type="button" aria-label="Ciutkan navigasi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 18-6-6 6-6"/></svg></button></div>
    <nav class="nav sidenav" id="sideNav" aria-label="Modul ESS"></nav>
    <div class="sidefoot"><div><b class="who"></b><span class="role"></span>
      <button class="btn secondary small" data-logout type="button">Keluar</button></div></div>
  </aside>
  <div class="flex1">
    <main>
      <div class="topbar">
        <img class="mark-img" data-src="/assets/icons/icon-192.png" alt="ESS" width="192" height="192">
        <div class="brand"><b>ESS</b><span>Plant Banjarmasin</span></div>
        <div class="hdr-actions">
          <button class="iconbtn" id="searchBtn" type="button" aria-label="Pencarian" aria-haspopup="dialog" aria-expanded="false" aria-controls="popPanel"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg></button>
          <button class="iconbtn" id="bellBtn" type="button" aria-label="Perlu perhatian"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10.268 21a2 2 0 0 0 3.464 0"/><path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .738-1.674C19.41 13.967 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.967-2.738 7.326"/></svg><span class="dot" id="bellDot" hidden>0</span></button>
          <button class="avatar" id="profileBtn" type="button" aria-label="Buka profil pengguna" aria-haspopup="dialog" aria-expanded="false" aria-controls="popPanel"><span id="avatarInit">ES</span></button>
        </div>
      </div>
      <div class="pop" id="popPanel" role="dialog" aria-label="Panel" hidden></div>
      <section class="screen" data-screen="beranda">
        <div class="hero">
          <div class="hero-top"><p class="crumb" id="crumbDate"></p><span class="op-pill" id="opPill" hidden></span></div>
          <h1 id="greetTitle">Selamat pagi</h1>
        </div>
        <div class="msg" id="homeMsg" role="status" aria-live="polite"></div>
                  <button type="button" class="attnline" id="attnLine" data-go="peringatan"></button>
        <section class="card herocard" id="heroCard" aria-label="Fokus hari ini"></section>
        <div id="homeExtra"></div>
        <div class="grid" id="homeGrid">
          <section class="card utilboxes" aria-label="Pemakaian utility">
            <div class="utilhead"><div class="ttl"><span id="utilHeadIcon"></span><h2>Pemakaian utility</h2></div>
            <div class="seg3" role="group" aria-label="Periode utility" id="utilPeriod">
              <button type="button" data-period="today" aria-pressed="true" aria-label="Hari ini">Hari</button>
              <button type="button" data-period="week" aria-pressed="false" aria-label="Minggu ini">Minggu</button>
              <button type="button" data-period="month" aria-pressed="false" aria-label="Bulan ini">Bulan</button>
            </div></div>
            <div class="uboxes" id="uboxList"><div class="skel"></div><div class="skel"></div><div class="skel"></div><div class="skel"></div></div>
          </section>
          </div>
      </section>
      <section class="screen" data-screen="monitoring-utility">
        <div class="pagehead"><div><h1>Monitoring Utility</h1><div class="sub">Meter dan tren hari ini. Halaman ini hanya dibaca.</div></div></div>
        <p class="sumline" id="monUtilSum" role="status"></p>
        <div class="alert" id="limitAlert" role="alert" hidden></div>
        <div class="card">
          <div class="cardhead"><div><h2>Meter hari ini</h2><div class="sub">Ketuk meter untuk melihat tren.</div></div></div>
          <div class="mcards" id="meterCards"></div>
        </div>
        <div class="card">
          <h2 id="trendTitle">Tren 7 hari</h2>
          <div class="chart" id="trendBox"></div>
        </div>
        <button class="btn secondary small" type="button" data-go="utility-riwayat">Lihat Riwayat Utility</button>
      </section>
      <section class="screen" data-screen="monitoring-sparepart">
        <div class="pagehead"><div><h1>Monitoring Sparepart</h1><div class="sub">Stok habis dan menipis, Gudang 4000. Halaman ini hanya dibaca.</div></div></div>
        <p class="sumline" id="monSpareSum" role="status"></p>
        <div class="card"><div class="cardhead"><div><h2>Stok perlu perhatian</h2><div class="sub">Stok dalam pcs, Gudang 4000</div></div>
        <button class="link" type="button" data-go="sparepart?filter=habis">Lihat semua stok habis</button></div>
        <div class="hist" id="monSpareList"></div></div>
      </section>
      <section class="screen" data-screen="utility-input">
        <div class="pagehead"><div><h1>Input Utility</h1><div class="sub">Angka meter dan pemakaian hari ini.</div></div></div>
        <div class="msg warn" id="uDupMsg" role="status" aria-live="polite"></div>
        <div class="card lockedcard" id="utilityLocked" hidden><h2>Khusus peran input</h2><p class="sub">Input utility khusus Operator, Shift Leader, SPV, dan Administrator.</p><div class="btnrow"><button class="btn secondary small" type="button" data-go="monitoring-utility">Lihat Monitoring Utility</button><button class="btn secondary small" type="button" data-go="utility-riwayat">Lihat Riwayat Utility</button></div></div>
        <form id="utilityForm" novalidate>
            <div class="card mb12">
              <div class="ctxgrid">
                <div class="field nomargin"><label for="udate">Tanggal <span class="req" aria-hidden="true">*</span></label><input id="udate" type="date" aria-required="true"></div>
                <div class="field nomargin"><label for="utime">Waktu <span class="req" aria-hidden="true">*</span></label><input id="utime" type="time" aria-required="true"></div>
              </div>
              <p class="hint mt8" id="uRecorder"></p>
              <p class="req-legend"><span class="req" aria-hidden="true">*</span> wajib diisi. Waktu terisi otomatis (WITA) saat form dibuka dan saat disimpan.</p>
            </div>
            <div id="uFields"></div>
            <div class="info-note"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8v.5"/></svg>
              <span>Listrik: pemakaian = selisih angka meter × 1.000 kWh. Air: selisih angka meter m³. Gas dicatat langsung dalam kg, Solar dalam Liter. Angka meter tidak boleh lebih kecil dari sebelumnya.</span></div>
            <div class="msg" id="uMsg" role="status" aria-live="polite"></div>
            <div class="preview" id="uPreview"></div>
            <div class="stickybar actions two mt12" id="uSticky">
              <button class="btn secondary" type="button" id="resetUBtn">Kosongkan isian</button>
              <button class="btn" type="submit" id="saveUBtn">Simpan pembacaan</button>
            </div>
            <button class="btn secondary small mt8" type="button" id="previewBtn">Pratinjau hitungan</button>
            <p class="ctxlink">Salah angka yang sudah terisi? <button class="link" type="button" data-go="utility-riwayat">Koreksi di Riwayat Utility</button></p>
          </form>
      </section>
      <section class="screen" data-screen="utility-riwayat">
        <div class="pagehead"><div><h1>Riwayat Utility</h1><div class="sub">Pembacaan tercatat. Koreksi dari sini bila angka salah.</div></div></div>
        <div class="card" id="uHistoryCard"><h2>Riwayat pembacaan</h2>
          <div class="field search"><label for="uSearch">Cari riwayat</label><input id="uSearch" type="search" placeholder="Nama meter atau tanggal"></div>
          <div class="hist" id="uHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="uMore" hidden>Tampilkan lebih banyak</button></div>
      
      </section>
      <section class="screen" data-screen="poc">
        <div class="pagehead"><div><h1>Input POC</h1><div class="sub">Hasil produksi hari ini, pcs.</div></div></div>
        <p class="sumline" id="pocContext" role="status" hidden></p>
        <div class="card lockedcard" id="pocRoleNote" hidden><h2>Khusus peran input</h2><p class="sub">Input POC khusus Operator, Shift Leader, SPV, dan Administrator.</p><div class="btnrow"><button class="btn secondary small" type="button" data-go="poc-riwayat">Lihat Riwayat POC</button><button class="btn secondary small" type="button" data-go="laporan-poc">Lihat Laporan POC</button></div></div>
        <div class="card">
          <form id="pocForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="pdate">Tanggal <span class="req" aria-hidden="true">*</span></label><input id="pdate" type="date" aria-required="true"></div>
              <div class="field"><label for="pcs">Hasil produksi, pcs <span class="req" aria-hidden="true">*</span></label>
                <input id="pcs" type="text" inputmode="numeric" autocomplete="off" placeholder="Contoh: 12.500" aria-required="true" aria-describedby="pcsHint"></div>
              <div class="field full"><label for="weight">Berat per pcs, kg (boleh dikosongkan)</label>
                <input id="weight" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 0,45" aria-describedby="pcsHint"></div>
            </div>
            <p class="req-legend"><span class="req" aria-hidden="true">*</span> wajib diisi.</p>
            <p class="info-line" id="pcsHint" aria-live="polite"></p>
            <div class="actions"><button class="btn block" type="submit" id="savePBtn">Simpan POC</button></div>
            <div class="msg" id="pMsg" role="status" aria-live="polite"></div>
          </form>
        </div>
        <p class="ctxlink">Salah angka yang sudah terisi? <button class="link" type="button" data-go="poc-riwayat">Koreksi di Riwayat POC</button></p>
      </section>
      <section class="screen" data-screen="poc-riwayat">
        <div class="pagehead"><div><h1>Riwayat POC</h1><div class="sub">Hasil produksi tercatat. Koreksi dari sini bila angka salah.</div></div></div>
        <div class="card"><h2>Riwayat hasil produksi</h2><div class="hist" id="pHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="pMore" hidden>Tampilkan lebih banyak</button></div>
      </section>
      <section class="screen" data-screen="sparepart">
        <div class="pagehead"><div><h1>Stok Sparepart</h1><div class="sub">Stok Gudang 4000.</div></div></div>
        <div class="segnav" role="group" aria-label="Saringan stok" id="stockFilterSeg"><button type="button" data-sf="semua" aria-pressed="true">Semua</button><button type="button" data-sf="habis" aria-pressed="false">Stok habis</button><button type="button" data-sf="menipis" aria-pressed="false">Stok menipis</button></div>
        <p class="sumline" id="stockSum" role="status"></p>
        <div class="card"><div class="cardhead"><div><h2>Stok material</h2><div class="sub" id="stockCount"></div></div></div>
          <div class="field search"><label for="stockSearch">Cari stok</label><input id="stockSearch" type="search" placeholder="Contoh: G5102326 atau gerinda"></div>
          <div class="hist" id="stockTable"></div></div>
      
      </section>
      <section class="screen" data-screen="sparepart-input">
        <div class="pagehead"><div><h1>Barang Masuk</h1><div class="sub">Tambah stok Gudang 4000. Khusus Admin Sparepart.</div></div></div>
        <div class="card lockedcard" id="stockInLocked" hidden><h2>Khusus Admin Sparepart</h2>
        <p class="sub">Barang masuk dicatat oleh Admin Sparepart. Stok dan riwayat pemakaian tetap bisa Anda lihat.</p>
        <div class="btnrow"><button class="btn secondary small" type="button" data-go="sparepart">Lihat Stok Sparepart</button><button class="btn secondary small" type="button" data-go="sparepart-riwayat">Lihat Riwayat Pemakaian</button></div></div>
        <div class="card" id="stockInCard" hidden>
          <div class="cardhead"><div><h2>Catat barang masuk</h2><div class="sub">Khusus Admin Sparepart.</div></div></div>
          <form id="stockInForm" novalidate>
            <div class="grid2">
              <div class="field full"><label for="siMatSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="siMatSearch" type="search" autocomplete="off" placeholder="Contoh: G5102326 atau gerinda">
                <div class="combo-list" id="siMatList" hidden></div></div>
                <p class="hint" id="siMatInfo">Ketik minimal 2 huruf, lalu pilih material.</p></div>
              <div class="field"><label for="siMatUnit">Satuan</label>
                <div class="lockwrap"><input id="siMatUnit" type="text" readonly value="—" aria-label="Satuan dari master material, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div></div>
              <div class="field"><label for="siQty">Jumlah masuk</label>
                <input id="siQty" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 10"></div>
              <div class="field"><label for="siPrice">Harga satuan, Rp</label>
                <input id="siPrice" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 75.000"><p class="hint">Kosongkan bila harga tidak berubah. Harga ini menjadi harga satuan material.</p></div>
              <div class="field"><label for="siDate">Tanggal masuk</label><input id="siDate" type="date"></div>
              <div class="field full"><label for="siNote">Catatan</label>
                <input id="siNote" type="text" maxlength="300" placeholder="Nomor PO atau surat jalan"></div>
            </div>
            <p class="stockin-note" id="siPreview"></p>
            <div class="actions"><button class="btn block" type="submit" id="stockInBtn">Simpan barang masuk</button></div>
            <div class="msg" id="siMsg" role="status" aria-live="polite"></div>
          </form>
          <p class="ctxlink"><button class="link" type="button" data-go="riwayat-barang-masuk">Lihat Riwayat Barang Masuk</button></p>
        </div>
        
      </section>
      <section class="screen" data-screen="sparepart-penyesuaian">
        <div class="pagehead"><div><h1>Penyesuaian Stok</h1><div class="sub">Samakan stok dengan hasil opname. Khusus Admin Sparepart.</div></div></div>
        <div class="card lockedcard" id="adjLocked" hidden><h2>Khusus Admin Sparepart</h2>
        <p class="sub">Penyesuaian stok dicatat oleh Admin Sparepart. Stok tetap bisa Anda lihat.</p>
        <div class="btnrow"><button class="btn secondary small" type="button" data-go="sparepart">Lihat Stok Sparepart</button></div></div>
        <div class="card" id="adjCard" hidden>
          <div class="cardhead"><div><h2>Penyesuaian stok</h2><div class="sub">Samakan stok dengan hasil hitung fisik (opname).</div></div></div>
          <form id="stockAdjForm" novalidate>
            <div class="grid2">
              <div class="field full"><label for="adjMatSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="adjMatSearch" type="search" autocomplete="off" placeholder="Ketik kode atau nama material">
                <div class="combo-list" id="adjMatList" hidden></div></div>
                <p class="hint" id="adjMatInfo">Ketik minimal 2 huruf, lalu pilih material.</p></div>
              <div class="field"><label for="adjStock">Stok hasil opname</label>
                <input id="adjStock" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 10"></div>
              <div class="field"><label for="adjUnit">Satuan</label>
                <div class="lockwrap"><input id="adjUnit" type="text" readonly value="—" aria-label="Satuan dari master material, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div></div>
              <div class="field full"><label for="adjReason">Alasan penyesuaian <span class="req">*</span></label>
                <input id="adjReason" type="text" maxlength="300" placeholder="Contoh: hasil opname gudang"></div>
            </div>
            <div class="actions"><button class="btn block" type="submit" id="stockAdjBtn">Simpan penyesuaian stok</button></div>
            <div class="msg" id="adjMsg" role="status" aria-live="polite"></div>
          </form>
          
        </div>
      </section>
      <section class="screen" data-screen="riwayat-barang-masuk">
        <div class="pagehead"><div><h1>Riwayat Barang Masuk</h1><div class="sub">Barang masuk tercatat, Gudang 4000.</div></div></div>
        <div class="card lockedcard" id="stockInHistLocked" hidden><h2>Khusus Admin Sparepart</h2><p class="sub">Riwayat barang masuk hanya tampil untuk Admin Sparepart.</p><div class="btnrow"><button class="btn secondary small" type="button" data-go="sparepart">Lihat Stok Sparepart</button></div></div>
        <div class="card" id="stockInHistCard"><h2>Barang masuk tercatat</h2><div class="hist" id="stockInHistory"><p class="empty">Memuat…</p></div></div>
      </section>
      <section class="screen" data-screen="sparepart-pakai">
        <div class="pagehead"><div><h1>Pemakaian Sparepart</h1><div class="sub">Permintaan pemakaian Gudang 4000.</div></div></div>
        <div class="card lockedcard" id="issueLocked" hidden><h2>Khusus peran peminta</h2><p class="sub">Pemakaian sparepart diminta oleh Operator, Shift Leader, SPV, atau Admin Sparepart.</p><div class="btnrow"><button class="btn secondary small" type="button" data-go="sparepart-riwayat">Lihat Riwayat Pemakaian</button><button class="btn secondary small" type="button" data-go="sparepart">Lihat Stok Sparepart</button></div></div>
        <div class="card" id="issueCard">
          <div class="cardhead"><div><h2>Pemakaian baru</h2></div></div>
          <form id="issueForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="issueDate">Tanggal</label><input id="issueDate" type="date"></div>
              <div class="field full"><label for="matSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="matSearch" type="search" autocomplete="off" placeholder="Kode atau nama material">
                <div class="combo-list" id="matList" hidden></div></div>
                <p class="hint" id="matInfo">Ketik minimal 2 huruf, lalu pilih material.</p><div class="stockwarn" id="matStockWarn" role="alert" hidden></div></div>
              <div class="field"><label for="qty">Jumlah <span class="req">*</span></label>
                <input id="qty" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 10"></div>
              <div class="field"><label for="matUnit">Satuan</label>
                <div class="lockwrap"><input id="matUnit" type="text" readonly value="—" aria-label="Satuan dari master material, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div>
                </div>
              <div class="field"><label>Nilai pemakaian</label><div class="totalbox num" id="matTotal">—</div></div>
              <div class="field"><label for="reason">Alasan pemakaian <span class="req">*</span></label>
                <input id="reason" type="text" maxlength="300" placeholder="Contoh: ganti seal mesin slicer"></div>
              <div class="field"><label for="job">Referensi pekerjaan (boleh dikosongkan)</label>
                <input id="job" type="text" maxlength="80" placeholder="Contoh: WO-2026-12"></div>
              <div class="field full"><label for="issueNote">Keterangan</label>
                <input id="issueNote" type="text" maxlength="300" placeholder="Boleh dikosongkan"></div>
              <div class="field full" id="overrideWrap" hidden><label for="issueOverride">Alasan persetujuan khusus (hanya bila stok kurang)</label>
                <input id="issueOverride" type="text" maxlength="300" placeholder="Wajib bila jumlah melebihi stok tersedia, minimal 10 karakter"></div>
            </div>
            <p class="ctxlink">Permintaan yang sudah terkirim ada di <button class="link" type="button" data-go="sparepart-riwayat">Riwayat Pemakaian</button>.</p>
            <p class="hint" id="issueBtnReason" aria-live="polite"></p><div class="actions"><button class="btn block" type="submit" id="issueBtn">Kirim permintaan</button></div>
            <div class="msg" id="sMsg" role="status" aria-live="polite"></div>
          </form>
        </div>
        
      </section>
      <section class="screen" data-screen="sparepart-riwayat">
        <div class="pagehead"><div><h1>Riwayat Pemakaian</h1><div class="sub">Permintaan pemakaian dan persetujuannya.</div></div></div>
        <div class="segnav" role="group" aria-label="Status pemakaian" id="issueStatusSeg"><button type="button" data-ist="semua" aria-pressed="true">Semua</button><button type="button" data-ist="menunggu" aria-pressed="false">Menunggu</button><button type="button" data-ist="disetujui" aria-pressed="false">Disetujui</button><button type="button" data-ist="ditolak" aria-pressed="false">Ditolak</button></div>
        <div class="card"><div class="cardhead"><div><h2>Riwayat pemakaian</h2><div class="sub" id="sCount"></div></div></div>
          <div class="field search"><label for="sSearch">Cari riwayat</label><input id="sSearch" type="search" placeholder="Material, alasan, atau referensi"></div>
          <div class="hist" id="sHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="sMore" hidden>Tampilkan lebih banyak</button></div>
        
      </section>
      <section class="screen" data-screen="peringatan">
        <div class="pagehead"><div><h1>Perlu perhatian</h1><div class="sub" id="alertPageSub">Yang menunggu tindakan, urut paling mendesak.</div></div></div>
        <div id="alertPageList"></div>
      </section>
      <section class="screen" data-screen="laporan">
        <div class="pagehead"><div><h1>Laporan</h1><div class="sub" id="repContext">Ringkasan dan unduh.</div></div></div>
        <div class="printhead"><h1>Laporan ESS — Plant Banjarmasin</h1><p id="printMeta"></p></div>
        <section class="card herocard" id="repHero" aria-label="Angka utama laporan"></section>
        <nav class="modnav" aria-label="Laporan per bagian" id="repNav"></nav>
        <section class="card" id="overviewCard" aria-label="Ringkasan manajemen" hidden>
          <div class="ovgrid" id="ovGrid"></div><p class="sumline" id="ovStrip"></p><div class="ovtable" id="ovMeters"></div>
          <h2 class="subhead">Biaya utility 14 hari</h2>
          <div class="chart" id="ovChart"></div><div class="chartdetail" id="ovDetail" aria-live="polite"></div>
          <p class="caption" id="ovCaption"></p>
        </section>
        <div class="card" id="report7Card"><div class="cardhead"><div><h2>Ringkasan 7 hari</h2><div class="sub">Tujuh hari terakhir.</div></div></div>
          <div id="reportSummary"></div></div>
        
        <button class="btn secondary block" type="button" id="expOpen">Unduh laporan</button>
        <div class="card" id="expCard" hidden><h2>Unduh laporan</h2>
          <div class="seg" role="group" aria-label="Periode laporan">
            <button type="button" id="perDaily" aria-pressed="true">Harian</button>
            <button type="button" id="perMonthly" aria-pressed="false">Bulanan</button>
          </div>
          <div class="grid2">
            <div class="field" id="expDateWrap"><label for="expDate">Tanggal</label><input id="expDate" type="date"></div>
            <div class="field" id="expMonthWrap" hidden><label for="expMonth">Bulan</label><input id="expMonth" type="month"></div>
          </div>
          <div class="btnrow">
            <button class="btn secondary small" type="button" id="expCsv">Unduh CSV</button>
            <button class="btn small" type="button" id="expXlsx">Unduh Excel</button>
            <button class="btn secondary small" type="button" id="expPdf">Unduh PDF</button>
            <button class="btn secondary small" type="button" id="printBtn">Cetak</button>
          </div>
          <div class="msg" id="expMsg" role="status" aria-live="polite"></div>
        </div>
      </section>
      <section class="screen" data-screen="laporan-utility">
        <div class="pagehead"><div><h1>Laporan Utility</h1><div class="sub">Biaya utility per hari. Ketuk batang untuk melihat hari itu.</div></div></div>
        <section class="card herocard" id="repUtilHero" aria-label="Angka utama laporan utility"></section>
        <div class="card">
          <div class="cardhead"><div><h2>Biaya utility 14 hari</h2></div></div>
          <div class="chart" id="repUtilChart"></div><div class="chartdetail" id="repUtilDetail" aria-live="polite"></div>
          <p class="caption" id="repUtilCaption"></p>
          <h2 class="subhead" id="repTitle">Biaya per hari</h2>
          <div id="reportTable"></div>
          </div>
        <div class="card">
          <form id="reportForm" novalidate>
            <h2>Laporan per tanggal</h2>
            <div class="grid2"><div class="field"><label for="rdate">Tanggal laporan</label><input id="rdate" type="date"></div></div>
            <div class="actions"><button class="btn block" type="submit" id="repBtn">Lihat laporan</button></div>
            <div class="msg" id="rMsg" role="status" aria-live="polite"></div>
            <div id="rOut"></div>
          </form>
        </div>
      </section>
      <section class="screen" data-screen="laporan-poc">
        <div class="pagehead"><div><h1>Laporan POC</h1><div class="sub">Hasil produksi dan rasio biaya utility.</div></div></div>
        <section class="card herocard" id="repPocHero" aria-label="Angka utama laporan POC"></section>
        <div class="card"><div class="cardhead"><div><h2>Hasil produksi hari ini</h2></div></div>
          <div id="pocSummary"></div></div>
        <div class="card"><div class="cardhead"><div><h2>Hasil produksi 14 hari</h2><div class="sub">POC tercatat dan rasio biaya utility</div></div></div>
          <div id="repPocTable"></div></div>
      </section>
      <section class="screen" data-screen="laporan-sparepart">
        <div class="pagehead"><div><h1>Laporan Sparepart</h1><div class="sub">Disetujui, menunggu, dan keadaan stok.</div></div></div>
        <section class="card costcard" aria-label="Biaya sparepart">
            <div class="costhead"><span class="kpi-ic lg cat-solid" id="costIcon"></span><div class="grow"><h2>Biaya sparepart</h2><div class="sub" id="costMonth"></div></div><span class="cost-badge" id="costPill" hidden></span></div>
            <div id="costBody"></div>
        </section>
        <p class="sumline" id="repSpareSum" role="status"></p>
        <div class="card"><div class="cardhead"><div><h2>Pemakaian terakhir</h2><div class="sub">Permintaan pemakaian tercatat</div></div>
        <button class="link" type="button" data-go="sparepart-riwayat">Riwayat Pemakaian</button></div>
        <div class="hist" id="repSpareList"></div></div>
      </section>
      <section class="screen" data-screen="kalibrasi">
        <div class="pagehead"><div><h1>Kalibrasi</h1><div class="sub">Alat urut jatuh tempo terdekat.</div></div></div>
        <div class="segnav" role="group" aria-label="Saringan kalibrasi" id="calFilter"><button type="button" data-calf="semua" aria-pressed="true">Semua</button><button type="button" data-calf="terlambat" aria-pressed="false">Lewat tempo</button><button type="button" data-calf="jatuh-tempo" aria-pressed="false">30 hari</button></div>
        <p class="sumline" id="calSub" role="status"></p>
        <div class="card"><div class="cardhead"><div><h2>Alat kalibrasi</h2></div>
          <button class="btn secondary small" type="button" id="calReload">Muat ulang</button></div>
          <div class="msg" id="calMsg" role="status" aria-live="polite"></div>
          <div class="hist" id="calSched"></div>
        </div>
      </section>
      <section class="screen" data-screen="pengguna">
        <div class="pagehead"><div><h1>Pengguna</h1><div class="sub">Akun masuk memakai NIK.</div></div></div>
        <div class="card"><div class="cardhead"><div><h2>Daftar pengguna</h2><div class="sub">Akun masuk memakai NIK.</div></div>
          <button class="btn secondary small" type="button" id="usersReload">Muat ulang</button></div>
          <div class="msg" id="usersMsg" role="status" aria-live="polite"></div>
          <div class="field search mt12"><label for="usersSearch">Cari pengguna</label><input id="usersSearch" type="search" placeholder="Nama, NIK, atau peran"></div><div class="hist" id="usersList"><p class="empty">Memuat daftar pengguna…</p></div></div>
        </section>
      <section class="screen" data-screen="pengguna-baru">
        <div class="pagehead"><div><h1>Buat Akun</h1><div class="sub">Akun baru masuk dengan NIK.</div></div></div>
        <div class="card" id="createUserCard"><h2>Buat akun</h2><p class="sub mb12">Pengguna masuk dengan NIK dan kata sandi awal.</p>
          <form id="userForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="nuName">Nama</label><input id="nuName" type="text" maxlength="80" placeholder="Nama lengkap"></div>
              <div class="field"><label for="nuUsername">NIK</label><input id="nuUsername" type="text" inputmode="numeric" autocapitalize="none" spellcheck="false" maxlength="40" placeholder="NIK karyawan">
                <p class="hint">NIK dipakai untuk masuk, tanpa spasi.</p></div>
              <div class="field"><label for="nuRole">Peran</label><select id="nuRole">
                <option value="operator">Operator</option>
                <option value="shiftleader">Shift Leader</option>
                <option value="spv">SPV</option>
                <option value="sparepart">Admin Sparepart</option>
                <option value="management">Manajemen / Dept Head</option>
                <option value="administrator">Administrator</option></select></div>
              <div class="field"><label for="nuPass">Kata sandi awal</label><input id="nuPass" type="password" autocomplete="new-password" placeholder="Kata sandi awal"><p class="hint">Minimal 10 karakter. Sampaikan ke pengguna; ia bisa menggantinya sendiri lewat Profil.</p></div>
              <div class="field"><label for="nuPass2">Ulangi kata sandi</label><input id="nuPass2" type="password" autocomplete="new-password" placeholder="Ketik ulang kata sandi"></div>
            </div>
            <div class="actions"><button class="btn block" type="submit" id="nuBtn">Buat akun</button></div>
            <div class="msg" id="nuMsg" role="status" aria-live="polite"></div>
          </form></div>
        </section>
      <section class="screen" data-screen="pengguna-impor">
        <div class="pagehead"><div><h1>Impor Daftar NIK</h1><div class="sub">Unggah daftar NIK dari berkas.</div></div></div>
        <div class="card"><h2>Impor daftar NIK</h2>
          <p class="sub mb12">Unduh template, isi daftarnya, lalu unggah. NIK yang sudah ada dilewati.</p>
          <form id="nikImportForm" novalidate>
            <div class="field"><label for="nikFile">Berkas daftar NIK</label>
              <input id="nikFile" type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"></div>
            <div class="btnrow"><button class="btn secondary small" type="button" id="nikTplBtn">Unduh template CSV</button></div>
            <div class="actions mt12"><button class="btn block" type="submit" id="nikImpBtn">Impor daftar NIK</button></div>
            <div class="msg" id="nikImpMsg" role="status" aria-live="polite"></div>
            <div id="nikImpResult" class="mt12"></div>
          </form></div>
      </section>
      <section class="screen" data-screen="import">
        <div class="pagehead"><div><h1>Impor Data</h1><div class="sub">Pratinjau dulu, data masuk sesudah konfirmasi.</div></div></div>
        <div class="card"><div class="cardhead"><div><h2>Impor berkas</h2><div class="sub">Unduh template, isi, lalu lihat pratinjau. Belum ada data masuk pada langkah pratinjau; baris duplikat dilewati.</div></div></div>
          <div class="field"><label for="impKind">Jenis data</label><select id="impKind">
            <option value="utility">Utility, angka meter</option>
            <option value="poc">POC, hasil produksi</option>
            <option value="materials">Material sparepart</option>
            <option value="utility-usage">Pemakaian Gas LPG dan Solar</option>
            <option value="issues">Riwayat pemakaian sparepart</option>
            <option value="tools">Daftar alat kalibrasi</option>
            <option value="calibration">Jadwal kalibrasi</option></select></div>
          <h2 class="subhead">Isi template</h2>
          <div class="repwrap"><table class="rep"><thead><tr><th>Jenis</th><th>Kolom</th></tr></thead><tbody>
            <tr><td>Utility</td><td class="wrap">Tanggal, nama meter, angka meter, angka sebelumnya. Nama meter: Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP.</td></tr>
            <tr><td>POC</td><td class="wrap">Tanggal, hasil produksi, berat per pcs.</td></tr>
            <tr><td>Material</td><td class="wrap">Kode, nama, satuan, stok awal, harga satuan, alasan stok awal. Material yang sudah ada tidak ditimpa; barisnya duplikat.</td></tr>
            <tr><td>Pemakaian Gas LPG dan Solar</td><td class="wrap">Tanggal, nama meter, pemakaian, satuan. Gas LPG dalam kg, Solar dalam Liter.</td></tr>
            <tr><td>Riwayat pemakaian</td><td class="wrap">Tanggal, kode, nama, jumlah, satuan, harga satuan, nilai, penyetuju (wajib; riwayat tanpa persetujuan tercatat ditolak).</td></tr>
            <tr><td>Alat kalibrasi</td><td class="wrap">Kode, nama, lokasi, parameter, merek, rentang, resolusi, status.</td></tr>
            <tr><td>Jadwal kalibrasi</td><td class="wrap">Periode, kode, nama, lokasi, status.</td></tr>
          </tbody></table></div>
          <p class="hint mt8">Nama kolom di berkas harus sama dengan template. Ganti baris contoh dengan data sebenarnya.</p>
          <div class="btnrow mt12"><button class="btn secondary small" type="button" id="tplBtn">Unduh template CSV</button></div>
          <form id="importForm" novalidate class="mt12">
            <div class="field"><label for="impFile">Berkas data</label>
              <input id="impFile" type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet">
              <p class="hint">Maksimal 10 MB. Judul kolom harus sama dengan template jenis data yang dipilih.</p></div>
            <div id="impPreview"></div>
            <div class="actions"><button class="btn block" type="submit" id="impBtn">Lihat pratinjau impor</button></div>
            <div class="msg" id="impMsg" role="status" aria-live="polite"></div>
            <div id="impResult" class="mt12"></div>
          </form></div>
      </section>
      <section class="screen" data-screen="pengaturan">
        <div class="pagehead"><div><h1>Pengaturan</h1><div class="sub">Angka awal meter, anggaran, dan tarif. Perubahan beralasan dan tercatat.</div></div></div>
        <nav class="modnav" aria-label="Pengaturan" id="setNav"></nav>
        <div class="msg" id="setMsg" role="status" aria-live="polite"></div>
        <button class="btn secondary small" type="button" id="setReload">Muat ulang pengaturan</button>
      </section>
      <section class="screen" data-screen="pengaturan-meter">
        <div class="pagehead"><div><h1>Angka Awal Meter</h1><div class="sub">Titik awal pembacaan meter aliran.</div></div></div>
        <div class="card"><div class="cardhead"><div><h2>Angka awal meter</h2></div></div>
        <p class="sub mb12">Tanpa angka awal, pembacaan pertama dihitung sebagai titik awal dengan pemakaian nol.</p>
          <form id="initialForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="setMeter">Meter</label><select id="setMeter"></select>
                <p class="hint" id="initialState"></p></div>
              <div class="field"><label for="setInitial">Angka awal meter</label>
                <input id="setInitial" type="text" inputmode="decimal" placeholder="0,00"></div>
              <div class="field full"><label for="setInitialSource">Sumber angka awal</label>
                <input id="setInitialSource" type="text" maxlength="200" placeholder="Dari mana angka ini diambil"></div>
            </div>
            <div class="actions mt12"><button class="btn block" type="submit" id="initialBtn">Simpan angka awal</button></div>
            <div class="msg" id="initialMsg" role="status" aria-live="polite"></div>
          </form>
          <p class="hint mt8">Angka awal hanya untuk meter aliran (Air PDAM, Listrik WBP, Listrik LWBP). Gas LPG dan Solar dicatat sebagai pemakaian langsung, tanpa angka awal.</p></div>
        </section>
      <section class="screen" data-screen="pengaturan-anggaran">
        <div class="pagehead"><div><h1>Anggaran Sparepart</h1><div class="sub">Anggaran bulanan pemakaian sparepart.</div></div></div>
        <div class="card"><h2>Anggaran bulanan sparepart</h2>
          <p class="sub mb12" id="budgetState">Anggaran bulanan belum diatur.</p>
          <form id="budgetForm" novalidate><div class="grid2">
            <div class="field"><label for="budgetAmount">Anggaran per bulan, Rp</label>
              <input id="budgetAmount" type="text" inputmode="numeric" placeholder="Kosongkan untuk belum diatur">
              <p class="hint">Berlaku mulai bulan berjalan. Kosongkan untuk menghapus anggaran.</p></div>
            <div class="field"><label for="budgetReason">Alasan penetapan <span class="req">*</span></label>
              <input id="budgetReason" type="text" maxlength="300" placeholder="Sumber/alasan anggaran"></div>
          </div>
          <div class="actions mt12"><button class="btn block" type="submit" id="budgetBtn">Simpan anggaran</button></div>
          <div class="msg" id="budgetMsg" role="status" aria-live="polite"></div></form></div>
        </section>
      <section class="screen" data-screen="pengaturan-tarif">
        <div class="pagehead"><div><h1>Tarif Meter</h1><div class="sub">Tarif kelima meter.</div></div></div>
        <div class="card"><h2>Tarif meter</h2>
          <p class="sub mb12">Tarif kelima meter, termasuk Gas LPG dan Solar. Tarif baru berlaku untuk pencatatan berikutnya; biaya lama tidak dihitung ulang.</p>
          <form id="tariffForm" novalidate><div class="grid2">
            <div class="field"><label for="tariffMeter">Meter</label><select id="tariffMeter"></select>
              <p class="hint" id="tariffState"></p></div>
            <div class="field"><label for="tariffValue">Tarif baru, Rp per satuan</label>
              <input id="tariffValue" type="text" inputmode="decimal" placeholder="0"></div>
            <div class="field full"><label for="tariffReason">Alasan/sumber tarif <span class="req">*</span></label>
              <input id="tariffReason" type="text" maxlength="300" placeholder="Sumber tarif baru"></div>
          </div>
          <div class="actions mt12"><button class="btn block" type="submit" id="tariffBtn">Simpan tarif</button></div>
          <div class="msg" id="tariffMsg" role="status" aria-live="polite"></div></form></div>
      </section>
      <section class="screen" data-screen="audit">
        <div class="pagehead"><div><h1>Catatan Perubahan</h1><div class="sub">Perubahan data dan pengelolaan akun.</div></div></div>
        <div class="card"><div class="cardhead"><div><h2>Catatan</h2><div class="sub">Perubahan data dan pengelolaan akun.</div></div>
          <button class="btn secondary small" type="button" id="auditReload">Muat ulang</button></div>
          <div class="field search"><label for="auditSearch">Cari catatan</label><input id="auditSearch" type="search" placeholder="Nama, tindakan, atau keterangan"></div>
          <div class="msg" id="auditMsg" role="status" aria-live="polite"></div>
          <div class="hist mt12" id="auditList"><p class="empty">Memuat catatan…</p></div></div>
      </section>
      <section class="screen" data-screen="tidak-ditemukan">
        <div class="card"><h2>Halaman tidak ditemukan</h2>
        <p class="sub" id="notFoundMsg">Alamat itu tidak ada di ESS.</p>
        <div class="btnrow mt12"><button class="btn small" type="button" data-go="beranda">Kembali ke Beranda</button><button class="btn secondary small" type="button" id="notFoundModules">Buka Semua modul</button></div></div>
      </section>
      <footer>ESS, Plant Banjarmasin</footer>
    </main>
  </div>
  <div id="sheetRoot"></div>
  <nav class="bottomnav" id="bottomNav" aria-label="Modul ESS"></nav>
</div>
      <dialog id="dlg" aria-labelledby="dlgTitle">
        <h2 id="dlgTitle"></h2><p class="sub" id="dlgSub"></p>
        <form id="dlgForm" novalidate>
          <div id="dlgFields"></div>
          <div class="actions two">
            <button class="btn secondary" type="button" id="dlgCancel">Batal</button>
            <button class="btn" type="submit" id="dlgOk">Simpan</button>
          </div>
          <div class="msg" id="dlgMsg" role="status" aria-live="polite"></div>
        </form>
      </dialog>
<script>
var T=localStorage.getItem('ess_t')||'',ME=null,DATA={meters:[],materials:[],utility:[],poc:[],issues:[],settings:null,users:null,audit:null};
var GAS_ID=2,GAS_PRICE=19279,GAS_MMBTU=0.043506105;
function isAdmin(){return !!(ME&&(ME.role==='administrator'||ME.role==='admin'))}
function myId(){return ME?(ME.username||ME.email||''):''}
/* Gas persis ORS: usage kg langsung; MMBtu = kg x 0,043506105. */
function gasKgOf(r){if(!r)return null;if(r.usage_kg!=null&&isFinite(r.usage_kg))return Number(r.usage_kg);return isFinite(r.usage)?Number(r.usage):null}
function gasMmbtuOf(r){if(r&&r.usage_mmbtu!=null&&isFinite(r.usage_mmbtu))return Number(r.usage_mmbtu);var kg=gasKgOf(r);return kg==null?null:kg*GAS_MMBTU}
function effCost(r){return r.cost==null?0:Number(r.cost)||0}
try{ME=JSON.parse(localStorage.getItem('ess_me')||'null')}catch(e){ME=null}
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function num(v){return v==null||!isFinite(v)?'—':Number(v).toLocaleString('id-ID',{maximumFractionDigits:2})}
function rp(v){return v==null||!isFinite(v)?'—':'Rp'+Number(v).toLocaleString('id-ID',{maximumFractionDigits:0})}
function rpShort(v){if(!isFinite(v))return'—';var a=Math.abs(v);if(a>=1e9)return'Rp'+(v/1e9).toLocaleString('id-ID',{minimumFractionDigits:2,maximumFractionDigits:2})+' M';if(a>=1e6)return'Rp'+(v/1e6).toLocaleString('id-ID',{minimumFractionDigits:2,maximumFractionDigits:2})+' jt';if(a>=1e3)return'Rp'+Math.round(v/1e3)+' rb';return rp(v)}
function rpTarif(v){return'Rp'+Number(v).toLocaleString('id-ID',{minimumFractionDigits:(v%1?2:0),maximumFractionDigits:2})}
function priceValidJs(m){return !!m&&(m.price_valid===true||(m.price_status==='valid'))}
function priceLabel(m){return priceValidJs(m)?rp(m.last_price):'Harga satuan belum ditetapkan'}
function amtLabel(x){return x&&x.amount_known?rp(x.amount):'—'}
function unitLabel(u){var k=String(u==null?'':u).trim();
  var map={m3:'m³',kg:'kg',kwh:'kWh',liter:'Liter',l:'Liter',ltr:'Liter',pcs:'pcs',pc:'pcs',g:'g',grm:'g',gram:'g',gr:'g',mmbtu:'MMBtu','%rh':'%RH',oc:'°C',degc:'°C'};
  return map[k.toLowerCase()]||k}
/* L2: normalisasi TAMPILAN nama master; data induk tidak diubah, merek
   tidak ditebak (Scheneid/Dixcell/Kirsbow/Exellent/And tampil apa adanya
   sampai owner konfirmasi — keputusan Gerbang 3). */
function namaTampil(s){
  var out=String(s==null?'':s);
  var kata=[['Thermohygrometer','Termohigrometer'],['Thermometer','Termometer'],
    ['Watter Cooler','Pendingin air'],['Water Cooler','Pendingin air'],
    ['GURINDA','GERINDA'],['CLEANNING','CLEANING'],['Mudulation','Modulation'],
    ['Automative','Automotive'],['Temperature','Suhu']];
  kata.forEach(function(p){out=out.replace(new RegExp('\\b'+p[0].replace(/ /g,'\\s+')+'\\b','gi'),
    function(m){return m===m.toUpperCase()&&m.length>3?p[1].toUpperCase():p[1]})});
  out=out.replace(/\b(Hanna|Gea)\b/gi,function(m){return m.toUpperCase()});
  out=out.replace(/(\d)\s*~\s*(\d)/g,'$1–$2');
  out=out.replace(/(\d)\s*oC\b/g,'$1 °C');
  out=out.replace(/(\d)\s*grm\b/gi,function(m,n){return num(+n)+' g'});
  out=out.replace(/(\d)\s*(Kg|KG)\b/g,'$1 kg');
  out=out.replace(/\brange\b/gi,'rentang');
  out=out.replace(/([A-Za-z])(\d)(?=$|[\s,/-])/g,'$1 $2');
  return out;
}
function matName(m){return m?namaTampil(m.name):''}
/* M4: pencarian ternormalisasi — ORING/O-RING/o ring menemukan yang sama. */
function normCari(s){return String(s==null?'':s).toLowerCase().normalize('NFD')
  .replace(/[\u0300-\u036f]/g,'').replace(/[^a-z0-9]/g,'')}
function cocokCari(hay,q){
  var h=normCari(hay),nq=normCari(q);if(!nq)return true;
  if(h.indexOf(nq)>-1)return true;
  return String(q).toLowerCase().split(/\s+/).filter(Boolean)
    .every(function(t){return h.indexOf(normCari(t))>-1});
}
function skorCari(code,name,q){
  var nq=normCari(q),nc=normCari(code),nn=normCari(name);
  if(nc===nq)return 0;if(nc.indexOf(nq)===0)return 1;
  if(nn.indexOf(nq)===0)return 2;return 3;
}
function rentangLabel(from,to){
  if(!from||!to)return'';
  var a=from.split('-'),b=to.split('-');
  if(a[0]===b[0]&&a[1]===b[1])return (+a[2])+'–'+(+b[2])+' '+BULAN[+b[1]-1]+' '+b[0];
  if(a[0]===b[0])return (+a[2])+' '+BULAN[+a[1]-1]+'–'+(+b[2])+' '+BULAN[+b[1]-1]+' '+b[0];
  return (+a[2])+' '+BULAN[+a[1]-1]+' '+a[0]+'–'+(+b[2])+' '+BULAN[+b[1]-1]+' '+b[0];
}
function kosongCariHtml(q,konteks){
  var k=String(q||'').trim().slice(0,40);
  return '<div class="emptybox" role="status"><b>Tidak ada hasil untuk \''+esc(k)+'\'</b>'
    +esc(konteks||'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.')
    +'<br><button class="btn secondary small" type="button" data-hapus-cari>Hapus pencarian</button></div>';
}
function bindHapusCari(root,inputId,ulang){
  if(!root)return;
  Array.prototype.forEach.call(root.querySelectorAll('[data-hapus-cari]'),function(b){
    b.addEventListener('click',function(){var i=$(inputId);if(i)i.value='';ulang();if(i)i.focus()})});
}
var METER_LABEL={1:'Air PDAM',2:'Gas LPG',3:'Solar',4:'Listrik WBP',5:'Listrik LWBP'};
function meterLabel(id,name){return METER_LABEL[id]||name||'Meter'}
var BULAN=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'];
var BULAN_PANJANG=['Januari','Februari','Maret','April','Mei','Juni','Juli','Agustus','September','Oktober','November','Desember'];
var HARI=['Minggu','Senin','Selasa','Rabu','Kamis','Jumat','Sabtu'];
var HARI3=['Min','Sen','Sel','Rab','Kam','Jum','Sab'];
function tgl(s){if(!s)return'—';var p=s.split('-');if(p.length!==3)return s;return(+p[2])+' '+BULAN[+p[1]-1]+' '+p[0]}
function tglShort(s){var p=s.split('-');return(+p[2])+' '+BULAN[+p[1]-1]}
function parseD(s){var p=s.split('-');return new Date(+p[0],+p[1]-1,+p[2])}
function fmtD(d){function p(n){return(n<10?'0':'')+n}return d.getFullYear()+'-'+p(d.getMonth()+1)+'-'+p(d.getDate())}
function witaParts(){
  try{
    var p=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Makassar',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(new Date());
    var o={};p.forEach(function(x){o[x.type]=x.value});
    return{date:o.year+'-'+o.month+'-'+o.day,time:o.hour+':'+o.minute,hour:+o.hour};
  }catch(e){var d=new Date();return{date:fmtD(d),time:('0'+d.getHours()).slice(-2)+':'+('0'+d.getMinutes()).slice(-2),hour:d.getHours()}}
}
function today(){return witaParts().date}
function stampUTime(){var t=$('utime');if(t&&!t.disabled)t.value=witaParts().time}
/* Tanggal/jam tampil format Indonesia (13/12/2026, 13.01) di semua field,
   bukan format locale browser (12/13/2026, 01:01 PM). Field yang terlihat
   adalah teks; .value tetap ISO (yyyy-mm-dd / HH:MM) untuk seluruh kode
   lama, dan picker native tetap jalan lewat tombol kalender/jam. */
function fmtTglID(iso){var p=String(iso||'').split('-');return p.length===3?p[2]+'/'+p[1]+'/'+p[0]:''}
function parseTglID(txt){
  var m=String(txt||'').trim().match(/^(\d{1,2})[\/.\-](\d{1,2})[\/.\-](\d{4})$/);
  if(!m)return '';
  var d=+m[1],mo=+m[2],y=+m[3],dt=new Date(y,mo-1,d);
  if(dt.getFullYear()!==y||dt.getMonth()!==mo-1||dt.getDate()!==d)return '';
  function p2(n){return(n<10?'0':'')+n}
  return y+'-'+p2(mo)+'-'+p2(d);
}
function enhanceDateTime(){
  var proto=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value');
  Array.prototype.forEach.call(document.querySelectorAll('input[type="date"],input[type="time"]'),function(inp){
    if(inp._idFmt)return;inp._idFmt=1;
    var isDate=inp.type==='date';
    var label=document.querySelector('label[for="'+inp.id+'"]');
    var labelTxt=label?label.textContent.replace(/\*/g,'').trim():(isDate?'Tanggal':'Waktu');
    inp.type='text';
    inp.inputMode='numeric';inp.autocomplete='off';inp.spellcheck=false;
    inp.placeholder=isDate?'13/12/2026':'13.01';
    inp.setAttribute('aria-label',labelTxt+(isDate?', format tanggal/bulan/tahun':' , format jam.menit, WITA'));
    var wrap=document.createElement('div');wrap.className='datewrap';
    inp.parentNode.insertBefore(wrap,inp);wrap.appendChild(inp);
    var pick=document.createElement('input');
    pick.type=isDate?'date':'time';pick.className='nativepick';
    pick.tabIndex=-1;pick.setAttribute('aria-hidden','true');
    wrap.appendChild(pick);
    var btn=document.createElement('button');
    btn.type='button';btn.className='pickbtn';
    btn.setAttribute('aria-label','Pilih '+(isDate?'tanggal':'waktu')+' dari kalender');
    btn.innerHTML=isDate
      ?'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>'
      :'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>';
    wrap.appendChild(btn);
    Object.defineProperty(inp,'value',{
      configurable:true,
      get:function(){
        var raw=proto.get.call(inp);
        if(isDate)return parseTglID(raw)||(/^\d{4}-\d{2}-\d{2}$/.test(raw)?raw:'');
        var m=String(raw||'').trim().match(/^(\d{1,2})[.:](\d{2})$/);
        if(!m)return '';
        var h=+m[1],mi=+m[2];if(h>23||mi>59)return '';
        return (h<10?'0':'')+h+':'+m[2];
      },
      set:function(v){
        v=String(v==null?'':v);
        if(isDate)proto.set.call(inp,/^\d{4}-\d{2}-\d{2}$/.test(v)?fmtTglID(v):v);
        else proto.set.call(inp,/^\d{1,2}:\d{2}$/.test(v)?v.replace(':','.'):v);
      }});
    btn.addEventListener('click',function(){
      if(inp.disabled)return;
      pick.value=inp.value||(isDate?today():witaParts().time);
      if(isDate)pick.max=today();
      try{if(pick.showPicker){pick.showPicker();return}}catch(e){}
      pick.focus();pick.click();
    });
    pick.addEventListener('change',function(){
      if(!pick.value)return;
      inp.value=pick.value;
      inp.dispatchEvent(new Event('input',{bubbles:true}));
      inp.dispatchEvent(new Event('change',{bubbles:true}));
      inp.focus();
    });
    inp.addEventListener('blur',function(){
      var iso=inp.value;if(iso)inp.value=iso;
    });
  });
}

function ageDays(dateStr){return Math.round((parseD(today())-parseD(dateStr))/86400000)}
function ageLabel(dateStr){var n=ageDays(dateStr);if(n<=0)return'hari ini';if(n===1)return'kemarin';return n+' hari lalu'}
function lastOfMeter(mid){return DATA.utility.filter(function(r){return r.meter_id===mid}).sort(function(a,b){return a.date<b.date?1:-1})[0]||null}
function isStaleMeter(mid){var td=today();if(DATA.utility.some(function(r){return r.meter_id===mid&&r.date===td}))return false;var l=lastOfMeter(mid);return !l||ageDays(l.date)>=2}
function periodeLabel(period){var p=String(period||'').split('-');if(p.length!==2)return String(period||'');return BULAN_PANJANG[+p[1]-1]+' '+p[0]}
function shiftDay(s,n){var d=parseD(s);d.setDate(d.getDate()+n);return fmtD(d)}
function last7Dates(){var out=[],t=today();for(var i=6;i>=0;i--)out.push(shiftDay(t,-i));return out}
function showMsg(id,text,kind){var el=$(id);if(!el)return;el.textContent=text;el.className='msg show '+(kind||'ok')}
function hideMsg(id){var el=$(id);if(el)el.className='msg'}
/* parseID: angka Indonesia. "20.985,33" dan "20985,33" = 20985.33;
   "20985.33" tetap 20985.33; "100.676" (ribuan) hanya untuk pcs utuh. */
function parseID(s,integer){
  s=String(s==null?'':s).trim().replace(/\s+/g,'');
  if(!s)return NaN;
  if(integer){s=s.replace(/\./g,'').replace(/,/g,'.');var v=Number(s);return isFinite(v)?v:NaN}
  if(s.indexOf(',')>-1){s=s.replace(/\./g,'').replace(',','.')}
  else if(/^-?\d{1,3}(\.\d{3})+$/.test(s)&&s.split('.').length>2){s=s.replace(/\./g,'')}
  var n=Number(s);return isFinite(n)?n:NaN;
}
function humanErr(e){var m=(e&&e.message)||String(e||'');
  if(m.indexOf('login required')>-1)return'Sesi berakhir. Masuk lagi untuk melanjutkan.';
  if(m==='not found')return'Data tidak ditemukan. Muat ulang halaman, lalu coba lagi.';
  if(m.indexOf('login gagal')>-1)return'NIK atau kata sandi salah. Periksa lagi, lalu coba masuk.';
  if(m.indexOf('terlalu banyak')>-1)return m;
  if(m.indexOf('Failed to fetch')>-1||m.indexOf('NetworkError')>-1)return'Koneksi gagal. Periksa jaringan, lalu coba lagi.';
  if(m&&m.indexOf('Permintaan gagal')!==0)return m.charAt(0).toUpperCase()+m.slice(1);
  return'Tidak bisa diproses. Periksa koneksi, lalu coba lagi.'}
async function api(path,method,body){
  var r=await fetch(path,{method:method||'GET',headers:{'Content-Type':'application/json','Authorization':'Bearer '+T},body:body!==undefined?JSON.stringify(body):undefined});
  var j=null;try{j=await r.json()}catch(e){}
  if(r.status===401&&path!=='/api/login'){sessionExpired()}
  if(!r.ok){var er=new Error((j&&j.error)||('Permintaan gagal ('+r.status+')'));er.status=r.status;er.code=j&&j.code;er.existing=j&&j.existing;er.results=j&&j.results;throw er}
  return j}
function sessionExpired(){T='';ME=null;localStorage.removeItem('ess_t');localStorage.removeItem('ess_me');setLoggedIn(false);showMsg('loginMsg','Sesi berakhir. Silakan masuk lagi.','warn')}
var submitting={};
async function busy(key,btn,label,fn){
  if(submitting[key])return;
  submitting[key]=1;var old=btn?btn.textContent:'';
  if(btn){btn.disabled=true;btn.textContent=label}
  try{return await fn()}finally{submitting[key]=0;if(btn){btn.disabled=false;btn.textContent=old}}}
function roleName(r){return{admin:'Administrator',administrator:'Administrator',operator:'Operator',sparepart:'Admin Sparepart',spv:'SPV',shiftleader:'Shift Leader',management:'Manajemen / Dept Head'}[r]||r}
function isManagement(){return !!(ME&&ME.role==='management')}
function canInput(){return !!(ME&&['admin','administrator','operator','spv','shiftleader'].indexOf(ME.role)>-1)}
function canIssue(){return !!(ME&&['admin','administrator','operator','spv','shiftleader','sparepart'].indexOf(ME.role)>-1)}
function statusPill(s){var cls=s==='OK'||s==='APPROVED'?'ok':(s==='SUSPECT'?'bad':(s==='PENDING'||s==='BASELINE'?'wait':(s==='REJECTED'?'bad':'neutral')));var label={OK:'Normal',BASELINE:'Angka awal',SUSPECT:'Perlu dicek',PENDING:'Menunggu persetujuan',APPROVED:'Disetujui',REJECTED:'Ditolak',RESET:'Meter diganti'}[s]||s;return'<span class="pill '+cls+'">'+esc(label)+'</span>'}
/* Sistem ikon Lucide (ISC) satu registry inline, tanpa CDN/font ikon (spec 6.1).
   Stroke 1,75 dasar; chip 16px = 1,9 via CSS; chevron 2; plus Input 2,25 via CSS. */
var ICON2={
 zap:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13 2.5 5 13.5h5.5L9 21.5 18.5 10H13z"/></svg>',
 droplets:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7 16.3c2.2 0 4-1.83 4-4.05 0-1.16-.57-2.26-1.71-3.19S7.29 6.75 7 5.3c-.29 1.45-1.14 2.84-2.29 3.76S3 11.1 3 12.25c0 2.22 1.8 4.05 4 4.05z"/><path d="M12.56 6.6A10.97 10.97 0 0 0 14 3.02c.5 2.5 2 4.9 4 6.5s3 3.5 3 5.5a6.98 6.98 0 0 1-11.91 4.97"/></svg>',
 flame:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"/></svg>',
 fuel:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 21V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v16"/><path d="M3 21h14"/><path d="M15 9h2a2 2 0 0 1 2 2v4a2 2 0 0 0 4 0V9.8a2 2 0 0 0-.6-1.4L20 6"/><path d="M8 7h4"/></svg>',
 gauge:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/></svg>',
 clipboardCheck:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="8" height="4" x="8" y="2" rx="1" ry="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><path d="m9 14 2 2 4-4"/></svg>',
 clipboardPen:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="8" height="4" x="8" y="2" rx="1" ry="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><path d="M12.6 19.4 14 16l4-4-2.5-2.5-4 4-1.4 3.4a1 1 0 0 0 1.2 1.2z"/></svg>',
 package:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="m7.5 4.27 9 5.15"/></svg>',
 packagePlus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M16 16h6"/><path d="M19 13v6"/><path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="m7.5 4.27 9 5.15"/></svg>',
 packageOpen:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22v-9"/><path d="M3.29 7.71 12 12l8.71-4.29"/><path d="m7.5 4.27 9 5.15"/><path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/></svg>',
 factory:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 20a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V8l-7 5V8l-7 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z"/><path d="M17 18h1"/><path d="M12 18h1"/><path d="M7 18h1"/></svg>',
 chart:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 3v16a2 2 0 0 0 2 2h16"/><path d="M18 17V9"/><path d="M13 17V5"/><path d="M8 17v-3"/></svg>',
 fileChart:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M8 18v-2"/><path d="M12 18v-4"/><path d="M16 18v-6"/></svg>',
 house:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .71-1.53l7-6a2 2 0 0 1 2.58 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>',
 bell:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10.268 21a2 2 0 0 0 3.464 0"/><path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .738-1.674C19.41 13.967 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.967-2.738 7.326"/></svg>',
 ellipsis:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>',
 plus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="M12 5v14"/></svg>',
 chevR:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 18 6-6-6-6"/></svg>',
 arrowUp:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>',
 arrowDown:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m19 12-7 7-7-7"/><path d="M12 5v14"/></svg>',
 minus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/></svg>',
 triangle:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>',
 octagon:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7.86 2h8.28L22 7.86v8.28L16.14 22H7.86L2 16.14V7.86z"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>',
 circleCheck:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>',
 calendarClock:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 7.5V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h3.5"/><path d="M16 2v4"/><path d="M8 2v4"/><path d="M3 10h5"/><path d="M17.5 17.5 16 16.3V14"/><circle cx="16" cy="16" r="6"/></svg>',
 calendarCheck:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/><path d="m9 16 2 2 4-4"/></svg>',
 history:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/></svg>',
 users:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>',
 upload:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/></svg>',
 sliders:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 4h-7"/><path d="M10 4H3"/><path d="M21 12h-9"/><path d="M8 12H3"/><path d="M21 20h-5"/><path d="M12 20H3"/><path d="M14 2v4"/><path d="M8 10v4"/><path d="M16 18v4"/></svg>',
 scrollText:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 21h12a2 2 0 0 0 2-2v-2H10v2a2 2 0 0 1-4 0V5a2 2 0 0 1 2-2h2"/><path d="M19 17V5a2 2 0 0 0-2-2H4"/><path d="M15 8h-5"/><path d="M15 12h-5"/></svg>',
 lock:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>',
 clock:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/></svg>',
 logout:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/></svg>',
 grid:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/></svg>',
 inbox:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>',
 scan:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 7V5a2 2 0 0 1 2-2h2"/><path d="M17 3h2a2 2 0 0 1 2 2v2"/><path d="M21 17v2a2 2 0 0 1-2 2h-2"/><path d="M7 21H5a2 2 0 0 1-2-2v-2"/><path d="M7 12h10"/></svg>',
 packageSearch:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 21l-4.34-4.34"/><path d="M3 7.5V5a2 2 0 0 1 2-2h2"/><path d="M17 3h2a2 2 0 0 1 2 2v2"/><path d="M21 17v2a2 2 0 0 1-2 2h-2"/><path d="M7 21H5a2 2 0 0 1-2-2v-2"/><circle cx="12" cy="12" r="3.5"/></svg>',
 packageMinus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M16 19h6"/><path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 8.7 5 8.7-5"/></svg>',
 packageCheck:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m16 16 2 2 4-4"/><path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 8.7 5 8.7-5"/></svg>',
 flask:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 2v6L4.5 18a2 2 0 0 0 1.8 3h11.4a2 2 0 0 0 1.8-3L14 8V2"/><path d="M8.5 2h7"/><path d="M7 15h10"/></svg>',
 scale:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m16 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z"/><path d="m2 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z"/><path d="M7 21h10"/><path d="M12 3v18"/><path d="M3 7h2c2 0 5-1 7-2 2 1 5 2 7 2h2"/></svg>',
 receipt:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z"/><path d="M14 8H8"/><path d="M16 12H8"/><path d="M13 16H8"/></svg>',
 crosshair:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M22 12h-4"/><path d="M6 12H2"/><path d="M12 6V2"/><path d="M12 22v-4"/></svg>',
 userPlus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 21a8 8 0 0 1 13.3-6"/><circle cx="10" cy="8" r="5"/><path d="M19 16v6"/><path d="M22 19h-6"/></svg>',
 fileUp:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M12 18v-6"/><path d="m9 15 3-3 3 3"/></svg>',
 wallet:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12V7H5a2 2 0 0 1 0-4h14v4"/><path d="M3 5v14a2 2 0 0 0 2 2h16v-5"/><path d="M18 12a2 2 0 0 0 0 4h4v-4Z"/></svg>',
 download:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/></svg>',
 gaugeHist:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/><path d="M12 19v-2"/></svg>',
 boxes:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.97 12.92A2 2 0 0 0 2 14.63v3.24a2 2 0 0 0 .97 1.71l3 1.8a2 2 0 0 0 2.06 0L12 19v-5.5l-5-3-4.03 2.42Z"/><path d="m7 16.5-4.74-2.85"/><path d="m7 16.5 5-3"/><path d="M7 16.5v5.17"/><path d="M12 13.5V19l3.97 2.38a2 2 0 0 0 2.06 0l3-1.8A2 2 0 0 0 22 17.87v-3.24a2 2 0 0 0-.97-1.71L17 10.5l-5 3Z"/><path d="m17 16.5-5-3"/><path d="m17 16.5 4.74-2.85"/><path d="M17 16.5v5.17"/><path d="M7.97 4.42A2 2 0 0 0 7 6.13v4.37l5 3 5-3V6.13a2 2 0 0 0-.97-1.71l-3-1.8a2 2 0 0 0-2.06 0l-3 1.8Z"/><path d="M12 8 7.26 5.15"/><path d="m12 8 4.74-2.85"/><path d="M12 13.5V8"/></svg>',
 clipboardList:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="8" height="4" x="8" y="2" rx="1" ry="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><path d="M12 11h4"/><path d="M12 16h4"/><path d="M8 11h.01"/><path d="M8 16h.01"/></svg>',
 ruler:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21.3 15.3a2.4 2.4 0 0 1 0 3.4l-2.6 2.6a2.4 2.4 0 0 1-3.4 0L2.7 8.7a2.41 2.41 0 0 1 0-3.4l2.6-2.6a2.41 2.41 0 0 1 3.4 0Z"/><path d="m14.5 12.5 2-2"/><path d="m11.5 9.5 2-2"/><path d="m8.5 6.5 2-2"/><path d="m17.5 15.5 2-2"/></svg>',
 tags:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 5H2v7l6.29 6.29a2.4 2.4 0 0 0 3.42 0l5.58-5.58a2.4 2.4 0 0 0 0-3.42Z"/><path d="M6 9h.01"/><path d="m15 5 6.3 6.3a2.4 2.4 0 0 1 0 3.4L17 19"/></svg>',
 coins:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="8" cy="8" r="6"/><path d="M18.09 10.37A6 6 0 1 1 10.34 18"/><path d="M7 6h1v4"/><path d="m16.71 13.88.7.71-2.82 2.82"/></svg>',
 barChart:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 3v18h18"/><path d="M7 15v3"/><path d="M12 10v8"/><path d="M17 6v12"/></svg>',
 wrench:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>'
};
ICON2.drop=ICON2.droplets;
ICON2.box=ICON2.package;
ICON2.alert=ICON2.triangle;
ICON2.check=ICON2.circleCheck;
ICON2.more=ICON2.ellipsis;
ICON2.swap=ICON2.logout;
ICON2.asset=ICON2.factory;
/* Ikon modul: satu ikon satu makna di nav, sheet, kepala halaman, KPI (spec 6.3). */
var MOD_ICON={beranda:'house',peringatan:'triangle','monitoring-utility':'gauge',
 'monitoring-sparepart':'packageSearch',sparepart:'boxes',kalibrasi:'crosshair',
 'utility-input':'clipboardPen',poc:'factory','sparepart-pakai':'packageMinus',
 'sparepart-input':'packagePlus','sparepart-penyesuaian':'scale',
 'utility-riwayat':'calendarClock','poc-riwayat':'clipboardList',
 'sparepart-riwayat':'receipt','riwayat-barang-masuk':'packageCheck',
 laporan:'fileChart','laporan-utility':'chart','laporan-poc':'barChart',
 'laporan-sparepart':'coins',pengguna:'users','pengguna-baru':'userPlus',
 'pengguna-impor':'fileUp',import:'upload',pengaturan:'sliders',
 'pengaturan-meter':'ruler','pengaturan-anggaran':'wallet','pengaturan-tarif':'tags',
 audit:'scrollText'};
/* Chip pastel khas per modul (spec 5.2): pantau langit/biru, input kuning/
   oranye/hijau, stok ungu, kalibrasi merah lembut, riwayat netral. */
var MOD_CAT={beranda:'cat-util',peringatan:'cat-warn','monitoring-utility':'cat-air',
 'monitoring-sparepart':'cat-air',sparepart:'cat-stok',kalibrasi:'cat-kritis',
 'utility-input':'cat-tunggu',poc:'cat-poc','sparepart-pakai':'cat-gas',
 'sparepart-input':'cat-ok','sparepart-penyesuaian':'cat-tunggu',
 'utility-riwayat':'cat-netral','poc-riwayat':'cat-netral',
 'sparepart-riwayat':'cat-netral','riwayat-barang-masuk':'cat-netral',
 laporan:'cat-util','laporan-utility':'cat-air','laporan-poc':'cat-poc',
 'laporan-sparepart':'cat-stok',pengguna:'cat-stok','pengguna-baru':'cat-ok',
 'pengguna-impor':'cat-netral',import:'cat-netral',pengaturan:'cat-netral',
 'pengaturan-meter':'cat-air','pengaturan-anggaran':'cat-ok','pengaturan-tarif':'cat-tunggu',
 audit:'cat-netral'};
var ICONS={};Object.keys(MOD_ICON).forEach(function(k){ICONS[k]=ICON2[MOD_ICON[k]]});
ICONS.utility=ICON2.gauge;ICONS.sparepart=ICON2.boxes;ICONS.poc=ICON2.factory;
ICONS.pengguna=ICON2.users;ICONS.import=ICON2.upload;ICONS.pengaturan=ICON2.sliders;
ICONS.audit=ICON2.scrollText;ICONS.kalibrasi=ICON2.crosshair;ICONS.laporan=ICON2.fileChart;
function chip(icon,cat,sz){return '<span class="kpi-ic '+(sz||'')+' '+(cat||'cat-netral')+'">'+(ICON2[icon]||ICON2.grid)+'</span>'}
function isSparepart(){return !!(ME&&ME.role==='sparepart')}
/* Satu sumber daftar modul: label di sini = judul halaman = pencarian global.
   vis: 1 semua, 2 Administrator, 3 Admin Sparepart, 4 canInput, 5 canIssue. */
var MODULE_GROUPS=[
 ['Ringkasan',[['beranda','Beranda','Keadaan dan tugas hari ini',1],
   ['peringatan','Perlu perhatian','Yang menunggu tindakan',1]]],
 ['Pantau',[['monitoring-utility','Monitoring Utility','Meter dan tren hari ini, hanya dibaca',1],
   ['monitoring-sparepart','Monitoring Sparepart','Stok habis dan menipis, hanya dibaca',1],
   ['sparepart','Stok Sparepart','Daftar material Gudang 4000',1],
   ['kalibrasi','Kalibrasi','Alat urut jatuh tempo',1]]],
 ['Input',[['utility-input','Input Utility','Angka meter hari ini',4],
   ['poc','Input POC','Hasil produksi hari ini, pcs',4],
   ['sparepart-pakai','Pemakaian Sparepart','Permintaan Gudang 4000',5],
   ['sparepart-input','Barang Masuk','Tambah stok Gudang 4000',3],
   ['sparepart-penyesuaian','Penyesuaian Stok','Samakan stok dengan hasil opname',3]]],
 ['Riwayat',[['utility-riwayat','Riwayat Utility','Pembacaan tercatat dan koreksi',1],
   ['poc-riwayat','Riwayat POC','POC tercatat dan koreksi',1],
   ['sparepart-riwayat','Riwayat Pemakaian','Permintaan dan persetujuannya',1],
   ['riwayat-barang-masuk','Riwayat Barang Masuk','Barang masuk tercatat',3]]],
 ['Laporan',[['laporan','Laporan','Ringkasan dan unduh',1],
   ['laporan-utility','Laporan Utility','Biaya utility per hari',1],
   ['laporan-poc','Laporan POC','Hasil produksi dan rasio biaya',1],
   ['laporan-sparepart','Laporan Sparepart','Disetujui, menunggu, dan stok',1]]],
 ['Sistem',[['pengguna','Pengguna','Akun dan peran pengguna',2],
   ['pengguna-baru','Buat Akun','Akun baru masuk dengan NIK',2],
   ['pengguna-impor','Impor Daftar NIK','Unggah daftar NIK dari berkas',2],
   ['import','Impor Data','Unggah data dari berkas CSV/Excel',2],
   ['pengaturan','Pengaturan','Angka awal meter, anggaran, tarif',2],
   ['audit','Catatan Perubahan','Siapa mengubah apa, kapan',2]]]];
var ADMIN_SCREENS={pengguna:1,'pengguna-baru':1,'pengguna-impor':1,import:1,pengaturan:1,'pengaturan-meter':1,'pengaturan-anggaran':1,'pengaturan-tarif':1,audit:1};
function modVisible(m){return m[3]===1||(m[3]===2&&isAdmin())||(m[3]===3&&isSparepart())
  ||(m[3]===4&&canInput())||(m[3]===5&&canIssue())}
function modRowHtml(m,cur,ac){
  var badge=(m[0]==='peringatan'&&ac?'<span class="modbadge">'+ac+'</span>':'');
  return '<button type="button" class="modrow'+(m[0]===cur?' active':'')+'" data-mod="'+m[0]+'"'
    +(m[0]===cur?' aria-current="page"':'')+'>'+chip(MOD_ICON[m[0]],MOD_CAT[m[0]],'lg')
    +'<span class="modname">'+esc(m[1])+'<span class="moddesc">'+esc(m[2])+'</span></span>'
    +badge+'<span class="chev">'+ICON2.chevR+'</span></button>'}
function modIcon(k){return ICONS[k]||ICON2[k]||ICON2.grid}
function openSheet(html,label){
  var trig=sheetTrigger;closeSheet();sheetTrigger=trig;
  var root=$('sheetRoot');
  root.innerHTML='<div class="sheetwrap" id="sheetWrap" role="dialog" aria-modal="true" aria-label="'+esc(label||'Menu')+'"><div class="sheet">'+html+'</div></div>';
  $('sheetWrap').addEventListener('click',function(e){if(e.target.id==='sheetWrap')closeSheet()});
  document.addEventListener('keydown',sheetEsc);
  if(sheetTrigger)sheetTrigger.setAttribute('aria-expanded','true');
  var first=$('sheetWrap').querySelector('.quickbtn,.modrow,#sheetClose,button');
  if(first)setTimeout(function(){first.focus()},30);
}
function sheetEsc(e){
  if(e.key==='Escape'){closeSheet();return}
  if(e.key!=='Tab')return;
  var wrap=$('sheetWrap');if(!wrap)return;
  var f=Array.prototype.filter.call(wrap.querySelectorAll('button,input,select,textarea,a[href]'),
    function(el){return !el.disabled&&el.offsetParent!==null});
  if(!f.length)return;
  var first=f[0],last=f[f.length-1];
  if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus()}
  else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus()}
}
var sheetTrigger=null;
function closeSheet(){var r=$('sheetRoot');var was=r&&r.innerHTML;
  if(r)r.innerHTML='';document.removeEventListener('keydown',sheetEsc);
  ['quickBtn','moreBtn','menuBtn','sideQuick'].forEach(function(id){var b=$(id);if(b)b.setAttribute('aria-expanded','false')});
  if(was&&sheetTrigger&&document.contains(sheetTrigger))sheetTrigger.focus();
  sheetTrigger=null}
function openQuick(){
  if(!sheetTrigger||!document.contains(sheetTrigger))sheetTrigger=$('quickBtn');
  var btns='';
  function qb(t,icon,title,sub){return '<button type="button" class="quickbtn" data-quick="'+t+'">'+chip(icon,MOD_CAT[t]||'cat-netral','lg')+'<span class="grow"><b>'+title+'</b><br><span>'+sub+'</span></span><span class="chev">'+ICON2.chevR+'</span></button>'}
  if(isSparepart()){
    var pcq=pendingList().length;
    btns+=qb('sparepart-input','packagePlus','Barang Masuk','Tambah stok Gudang 4000');
    btns+=qb('sparepart-penyesuaian','scale','Penyesuaian Stok','Samakan stok dengan hasil opname');
    btns+=qb('sparepart-pakai','packageMinus','Pemakaian Sparepart','Permintaan Gudang 4000');
    btns+=qb('sparepart-riwayat','clipboardCheck','Pemakaian Menunggu Persetujuan',(pcq?pcq+' permintaan menunggu':'Tidak ada yang menunggu'));
  }else{
    if(canInput())btns+=qb('utility-input','clipboardPen','Input Utility','Angka meter hari ini');
    if(canInput())btns+=qb('poc','factory','Input POC','Hasil produksi hari ini, pcs');
    if(canIssue())btns+=qb('sparepart-pakai','packageMinus','Pemakaian Sparepart','Permintaan Gudang 4000');
  }
  if(!btns)return;
  openSheet('<div class="sheethead"><h2>Input cepat</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>'
   +'<div class="quickgrid">'+btns+'</div>','Input cepat');
  $('sheetClose').addEventListener('click',closeSheet);
  Array.prototype.forEach.call(document.querySelectorAll('[data-quick]'),function(b){
    b.addEventListener('click',function(){var t=b.getAttribute('data-quick');closeSheet();
      if(t==='sparepart-riwayat'){go('sparepart-riwayat?status=menunggu');return}
      go(t);
      setTimeout(function(){var f=document.querySelector('.screen.active input:not([type=hidden]):not([readonly]):not([disabled])');if(f)f.focus()},150)})});
}
function openMore(ev){
  sheetTrigger=$('moreBtn');
  var cur=parseHash().route,ac=attentionQueue().total;
  var html='<div class="sheethead"><h2>Semua modul</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>';
  MODULE_GROUPS.forEach(function(g){
    var items=g[1].filter(modVisible);
    if(!items.length)return;
    html+='<div class="group">'+esc(g[0])+'</div>';
    items.forEach(function(m){html+=modRowHtml(m,cur,ac)});
  });
  html+='<div class="group">Akun</div><button type="button" class="modrow logout" id="sheetLogout">'+chip('logout','cat-netral','lg')+'<span class="modname">Keluar</span></button>';
  openSheet(html,'Semua modul');
  $('sheetClose').addEventListener('click',closeSheet);
  Array.prototype.forEach.call(document.querySelectorAll('[data-mod]'),function(b){
    b.addEventListener('click',function(){closeSheet();go(b.getAttribute('data-mod'))})});
  $('sheetLogout').addEventListener('click',async function(){closeSheet();
    try{await api('/api/logout','POST',{})}catch(e){}
    T='';ME=null;localStorage.removeItem('ess_t');localStorage.removeItem('ess_me');setLoggedIn(false);hideMsg('loginMsg')});
}
function pendingList(){return DATA.issues.filter(function(x){return x.status==='PENDING'}).sort(function(a,b){return a.id-b.id})}
function pageHeadChips(){
  Array.prototype.forEach.call(document.querySelectorAll('.screen'),function(sc){
    var name=sc.getAttribute('data-screen'),head=sc.querySelector('.pagehead');
    if(!head||head._chip||!MOD_ICON[name])return;head._chip=1;
    var h=head.querySelector('h1,h2');if(!h)return;
    var wrap=document.createElement('div');wrap.className='pagehead-ttl';
    wrap.innerHTML=chip(MOD_ICON[name],MOD_CAT[name],'lg');
    h.parentNode.insertBefore(wrap,h);wrap.appendChild(h);
  });
}
function buildNav(){pageHeadChips();
  var ac=attentionQueue().total,mgmt=isManagement();
  /* Nav bawah: Beranda, Monitoring, [Input], Laporan, Lainnya.
     Management tidak menginput: Beranda, Monitoring, Laporan, Stok, Lainnya. */
  $('bottomNav').innerHTML=
    '<button type="button" data-nav="beranda">'+ICONS.beranda+'<span>Beranda</span></button>'
    +'<button type="button" data-nav="monitoring-utility">'+ICONS.utility+'<span>Monitoring</span></button>'
    +(mgmt?'<button type="button" class="flat" data-nav="laporan">'+ICON2.fileChart+'<span>Laporan</span></button>'
          +'<button type="button" class="flat" data-nav="sparepart">'+ICON2.package+'<span>Stok</span></button>'
        :'<button type="button" class="center" id="quickBtn" aria-label="Input cepat" aria-haspopup="dialog" aria-expanded="false"><span class="circ">'+ICON2.plus+'</span><span>Input</span></button>'
          +'<button type="button" data-nav="laporan">'+ICON2.fileChart+'<span>Laporan</span></button>')
    +'<button type="button" id="moreBtn" aria-label="Semua modul" aria-haspopup="dialog" aria-expanded="false">'+ICON2.grid+'<span>Lainnya</span></button>';
  var qb=$('quickBtn');if(qb)qb.addEventListener('click',openQuick);
  $('moreBtn').addEventListener('click',openMore);
  var side=(canInput()||canIssue()?'<button type="button" id="sideQuick" class="btn block mb12">Input cepat</button>':'');
  MODULE_GROUPS.forEach(function(g){
    var items=g[1].filter(modVisible);
    if(!items.length)return;
    side+='<div class="navgroup">'+esc(g[0])+'</div>'+items.map(function(m){
      var badge=(m[0]==='peringatan'&&ac?'<span class="badge">'+ac+'</span>':'');
      return '<button type="button" data-nav="'+m[0]+'" title="'+esc(m[1])+'">'+(ICONS[m[0]]||ICON2.grid)+'<span>'+esc(m[1])+'</span>'+badge+'</button>'}).join('');
  });
  $('sideNav').innerHTML=side;
  var sq=$('sideQuick');if(sq){sq.setAttribute('aria-haspopup','dialog');sq.setAttribute('aria-expanded','false');sq.addEventListener('click',function(){sheetTrigger=sq;openQuick()})}
  Array.prototype.forEach.call(document.querySelectorAll('[data-nav]'),function(b){b.addEventListener('click',function(){go(b.getAttribute('data-nav'))})});
  /* Baris navigasi Laporan + Pengaturan dari daftar modul yang sama */
  var repNav=$('repNav');
  if(repNav){repNav.innerHTML=MODULE_GROUPS[4][1].slice(1).map(function(m){return modRowHtml(m,'',0)}).join('');
    Array.prototype.forEach.call(repNav.querySelectorAll('[data-mod]'),function(b){
      b.addEventListener('click',function(){go(b.getAttribute('data-mod'))})});}
  var setNav=$('setNav');
  if(setNav){var setItems=[['pengaturan-meter','Angka Awal Meter','Titik awal pembacaan meter aliran',2],
      ['pengaturan-anggaran','Anggaran Sparepart','Anggaran bulanan pemakaian sparepart',2],
      ['pengaturan-tarif','Tarif Meter','Tarif kelima meter',2]];
    setNav.innerHTML=setItems.map(function(m){return modRowHtml(m,'',0)}).join('');
    Array.prototype.forEach.call(setNav.querySelectorAll('[data-mod]'),function(b){
      b.addEventListener('click',function(){go(b.getAttribute('data-mod'))})});}
  var cur=document.querySelector('.screen.active');
  markNav(cur?cur.getAttribute('data-screen'):'beranda');
}
var ROUTES=['beranda','peringatan','monitoring-utility','monitoring-sparepart','utility-input','poc','sparepart-pakai','sparepart-input','sparepart-penyesuaian','sparepart','utility-riwayat','poc-riwayat','sparepart-riwayat','riwayat-barang-masuk','kalibrasi','laporan','laporan-utility','laporan-poc','laporan-sparepart','pengguna','pengguna-baru','pengguna-impor','import','pengaturan','pengaturan-meter','pengaturan-anggaran','pengaturan-tarif','audit'];
var ROUTE_TITLE={beranda:'Beranda',peringatan:'Perlu perhatian','monitoring-utility':'Monitoring Utility','monitoring-sparepart':'Monitoring Sparepart','utility-input':'Input Utility',poc:'Input POC','sparepart-pakai':'Pemakaian Sparepart','sparepart-input':'Barang Masuk','sparepart-penyesuaian':'Penyesuaian Stok',sparepart:'Stok Sparepart','utility-riwayat':'Riwayat Utility','poc-riwayat':'Riwayat POC','sparepart-riwayat':'Riwayat Pemakaian','riwayat-barang-masuk':'Riwayat Barang Masuk',kalibrasi:'Kalibrasi',laporan:'Laporan','laporan-utility':'Laporan Utility','laporan-poc':'Laporan POC','laporan-sparepart':'Laporan Sparepart',pengguna:'Pengguna','pengguna-baru':'Buat Akun','pengguna-impor':'Impor Daftar NIK',import:'Impor Data',pengaturan:'Pengaturan','pengaturan-meter':'Angka Awal Meter','pengaturan-anggaran':'Anggaran Sparepart','pengaturan-tarif':'Tarif Meter',audit:'Catatan Perubahan'};
var NAV_PARENT={beranda:'beranda','monitoring-utility':'monitoring-utility','monitoring-sparepart':'monitoring-utility',
 'utility-input':'input',poc:'input','sparepart-pakai':'input','sparepart-input':'input','sparepart-penyesuaian':'input',
 laporan:'laporan','laporan-utility':'laporan','laporan-poc':'laporan','laporan-sparepart':'laporan',
 sparepart:'lainnya',peringatan:'lainnya','utility-riwayat':'lainnya','poc-riwayat':'lainnya',
 'sparepart-riwayat':'lainnya','riwayat-barang-masuk':'lainnya',kalibrasi:'lainnya',
 pengguna:'lainnya','pengguna-baru':'lainnya','pengguna-impor':'lainnya',import:'lainnya',
 pengaturan:'lainnya','pengaturan-meter':'lainnya','pengaturan-anggaran':'lainnya','pengaturan-tarif':'lainnya',
 audit:'lainnya','tidak-ditemukan':'lainnya'};
var PARAM_SPEC={
  beranda:{periode:['hari','minggu','bulan']},
  laporan:{periode:['harian','bulanan'],tanggal:'date',bulan:'month'},
  'laporan-utility':{tanggal:'date'},
  sparepart:{filter:['semua','habis','menipis'],q:'text'},
  'sparepart-riwayat':{status:['semua','menunggu','disetujui','ditolak']},
  kalibrasi:{filter:['semua','terlambat','jatuh-tempo']},
  'utility-input':{tanggal:'date'},poc:{tanggal:'date'}};
var PARAM_DEFAULT={beranda:{periode:'hari'},
  laporan:{periode:'harian'},sparepart:{filter:'semua'},
  'sparepart-riwayat':{status:'semua'},kalibrasi:{filter:'semua'}};
var urlState={},scrollPos={};
function parseHash(){
  var h=(location.hash||'').replace(/^#/,'');
  var qi=h.indexOf('?'),route=qi>-1?h.slice(0,qi):h,qs=qi>-1?h.slice(qi+1):'';
  var params={};
  qs.split('&').forEach(function(kv){if(!kv)return;var i=kv.indexOf('=');
    params[decodeURIComponent(i>-1?kv.slice(0,i):kv)]=decodeURIComponent(i>-1?kv.slice(i+1):'')});
  return{route:route||'beranda',params:params,raw:h};
}
function validParams(route,params){
  var spec=PARAM_SPEC[route]||{},out={},changed=false;
  Object.keys(params).forEach(function(k){
    var rule=spec[k],v=params[k];
    if(!rule){changed=true;return}
    if(Array.isArray(rule)){if(rule.indexOf(v)>-1)out[k]=v;else changed=true}
    else if(rule==='date'){if(/^\d{4}-\d{2}-\d{2}$/.test(v)&&v<=today())out[k]=v;else changed=true}
    else if(rule==='month'){if(/^\d{4}-\d{2}$/.test(v)&&v<=today().slice(0,7))out[k]=v;else changed=true}
    else if(rule==='text'){if(v)out[k]=v.slice(0,60)}
  });
  return{params:out,changed:changed};
}
function hashOf(route,params){
  var def=PARAM_DEFAULT[route]||{},parts=[];
  Object.keys(params||{}).forEach(function(k){
    if(params[k]!=null&&params[k]!==''&&params[k]!==def[k])
      parts.push(encodeURIComponent(k)+'='+encodeURIComponent(params[k]))});
  return '#'+route+(parts.length?'?'+parts.join('&'):'');
}
function setUrlState(route,patch,push){
  var params=Object.assign({},urlState[route]||{},patch||{});
  Object.keys(params).forEach(function(k){if(params[k]==null||params[k]==='')delete params[k]});
  urlState[route]=params;
  var h=hashOf(route,params);
  if(location.hash!==h){if(push===false)history.replaceState(null,'',h);else history.pushState(null,'',h)}
  return params;
}
function markNav(name){
  var parent=NAV_PARENT[name]||null;
  if(name==='sparepart'&&isManagement())parent='sparepart';
  Array.prototype.forEach.call(document.querySelectorAll('#bottomNav [data-nav]'),function(b){
    var on=b.getAttribute('data-nav')===parent;
    b.classList.toggle('active',on);
    if(on)b.setAttribute('aria-current','page');else b.removeAttribute('aria-current')});
  var more=$('moreBtn');
  if(more){var onMore=parent==='lainnya';more.classList.toggle('active',onMore);
    if(onMore)more.setAttribute('aria-current','page');else more.removeAttribute('aria-current')}
  var quick=$('quickBtn');
  if(quick){var onInput=parent==='input';quick.classList.toggle('active',onInput);
    if(onInput)quick.setAttribute('aria-current','page');else quick.removeAttribute('aria-current')}
  Array.prototype.forEach.call(document.querySelectorAll('#sideNav [data-nav]'),function(b){
    var on=b.getAttribute('data-nav')===name;
    b.classList.toggle('active',on);
    if(on)b.setAttribute('aria-current','page');else b.removeAttribute('aria-current')});
}
function applyUrlState(route,params){
  if(route==='beranda'){
    utilPeriod={hari:'today',minggu:'week',bulan:'month'}[params.periode||'hari']||'today';
    Array.prototype.forEach.call(document.querySelectorAll('#utilPeriod button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-period')===utilPeriod))});
    if(DATA.meters.length)renderUtilBoxes();
  }
  if(route==='monitoring-sparepart')renderMonitoringSpare();
  if(route==='monitoring-utility')renderUtility();
  if(route==='laporan'){
    setPeriod(params.periode==='bulanan'?'monthly':'daily');
    if(params.tanggal)$('expDate').value=params.tanggal;
    if(params.bulan)$('expMonth').value=params.bulan;
    renderRoleHome();renderReport7();
  }
  if(route==='laporan-utility'){renderReport7();if(params.tanggal)selectChartDay('repUtil',params.tanggal,false)}
  if(route==='laporan-poc'){renderPocSummary();renderRepSections()}
  if(route==='laporan-sparepart'){renderCost(pendingList());renderRepSections()}
  if(route==='sparepart'){
    stockFilter=params.filter||'semua';
    Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-sf')===stockFilter))});
    if(params.q)$('stockSearch').value=params.q;
    renderHistory();
  }
  if(route==='sparepart-riwayat'){
    issueStatus=params.status||'semua';
    Array.prototype.forEach.call(document.querySelectorAll('#issueStatusSeg button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-ist')===issueStatus))});
    renderHistory();
  }
  if(route==='kalibrasi'){
    calFilter=params.filter||'semua';
    Array.prototype.forEach.call(document.querySelectorAll('#calFilter button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-calf')===calFilter))});
    if(DATA.cal)renderCalibration();
  }
  if(route==='utility-input'&&params.tanggal&&$('udate').value!==params.tanggal){
    $('udate').value=params.tanggal;renderUFields();
  }
  if(route==='poc'){if(params.tanggal)$('pdate').value=params.tanggal;renderPocContext()}
}
function go(target,push){
  if(typeof closePop==='function'&&!$('popPanel').hidden)closePop();closeSheet();
  var route=String(target||'beranda'),params={};
  var qi=route.indexOf('?');
  if(qi>-1){var tmp=route;route=tmp.slice(0,qi);
    tmp.slice(qi+1).split('&').forEach(function(kv){var i=kv.indexOf('=');
      if(i>-1)params[decodeURIComponent(kv.slice(0,i))]=decodeURIComponent(kv.slice(i+1))})}
  if(route==='utility'||route==='monitoring')route=params.tab==='sparepart'?'monitoring-sparepart':'monitoring-utility';
  if(route==='laporan'&&params.tab&&params.tab!=='ringkasan'){
    route='laporan-'+params.tab;params={};}
  delete params.tab;
  var cur=document.querySelector('.screen.active');
  if(cur)scrollPos[cur.getAttribute('data-screen')]=window.scrollY;
  if(ROUTES.indexOf(route)===-1){
    Array.prototype.forEach.call(document.querySelectorAll('.screen'),function(sc){
      sc.classList.toggle('active',sc.getAttribute('data-screen')==='tidak-ditemukan')});
    markNav('tidak-ditemukan');
    var shown=('#'+String(target||'')).slice(0,41);
    $('notFoundMsg').textContent="Alamat '"+shown+"' tidak ada di ESS. Periksa tautannya, atau kembali ke Beranda.";
    document.title='Halaman tidak ditemukan — ESS';
    window.scrollTo(0,0);return;
  }
  if(ADMIN_SCREENS[route]&&!isAdmin()){
    route='beranda';params={};
    setTimeout(function(){showMsg('homeMsg','Layar itu khusus Administrator.','warn')},0);
  }
  var vp=validParams(route,push===false?params:Object.assign({},urlState[route]||{},params));
  urlState[route]=vp.params;
  if(route==='kalibrasi')loadCalibration();
  if(route==='utility-input')stampUTime();
  if(route==='pengguna'||route==='pengguna-baru'||route==='pengguna-impor')loadUsers();
  if(route.indexOf('pengaturan')===0)loadSettings(true);
  if(route==='riwayat-barang-masuk')renderStockIn();
  if(route==='audit')loadAudit();
  Array.prototype.forEach.call(document.querySelectorAll('.screen'),function(sc){
    sc.classList.toggle('active',sc.getAttribute('data-screen')===route)});
  markNav(route);
  document.title=(ROUTE_TITLE[route]||'ESS')+' — ESS';
  var h=hashOf(route,vp.params);
  if(location.hash!==h){
    if(push===false||vp.changed&&push===false)history.replaceState(null,'',h);
    else if(push===false)history.replaceState(null,'',h);
    else history.pushState(null,'',h);
  }
  applyUrlState(route,vp.params);
  window.scrollTo(0,scrollPos[route]||0);
}
window.addEventListener('hashchange',function(){
  var p=parseHash();
  go(p.raw,false);
});
document.addEventListener('click',function(e){var b=e.target.closest?e.target.closest('[data-go]'):null;if(b&&!b._goBound2){/* data-go statis */go(b.getAttribute('data-go'))}});
function setLoggedIn(on){
  document.body.classList.toggle('logged',on);
  if(on){
    Array.prototype.forEach.call(document.querySelectorAll('img[data-src]'),function(img){
      img.src=img.getAttribute('data-src');img.removeAttribute('data-src')});
  }else{
    document.body.classList.remove('ready');
    document.documentElement.classList.remove('has-session');
  }
  if(on&&ME){var nm=ME.name||ME.username||ME.email||'';
    Array.prototype.forEach.call(document.querySelectorAll('.who'),function(e){e.textContent=nm});
    Array.prototype.forEach.call(document.querySelectorAll('.role'),function(e){e.textContent=roleName(ME.role)+', Plant Banjarmasin'});
    var pb=$('avatarInit');if(pb)pb.textContent=(nm||'ES').split(' ').map(function(w){return w[0]}).join('').slice(0,2).toUpperCase();
    var sic=$('stockInCard');if(sic)sic.hidden=!isSparepart();var sil=$('stockInLocked');if(sil)sil.hidden=isSparepart();
    var adjC=$('adjCard');if(adjC)adjC.hidden=!isSparepart();var adjL=$('adjLocked');if(adjL)adjL.hidden=isSparepart();
    var sihC=$('stockInHistCard');if(sihC)sihC.hidden=!isSparepart();var sihL=$('stockInHistLocked');if(sihL)sihL.hidden=isSparepart();
    var ic=$('issueCard');if(ic)ic.hidden=!canIssue();
    var il=$('issueLocked');if(il)il.hidden=canIssue();
    var uf=$('utilityForm');if(uf)uf.hidden=!canInput();
    var ul=$('utilityLocked');if(ul)ul.hidden=canInput();
    var pf=$('pocForm');if(pf&&pf.closest('.card'))pf.closest('.card').hidden=!canInput();
    var pn=$('pocRoleNote');if(pn)pn.hidden=canInput();
}
  if(!on){$('pass').value='';var un=$('username');if(un)setTimeout(function(){un.focus()},50)}
}
async function loadAll(){
  var res=await Promise.all([api('/api/meters'),api('/api/materials'),api('/api/utility'),api('/api/poc'),api('/api/sparepart/issue')]);
  DATA.meters=res[0]||[];DATA.materials=res[1]||[];DATA.utility=res[2]||[];DATA.poc=res[3]||[];DATA.issues=res[4]||[];DATA.stockIns=[];
  if(isSparepart()){try{DATA.stockIns=await api('/api/sparepart/stock-in')}catch(e){DATA.stockIns=[]}}
  try{DATA.settings=await api('/api/config');applySettings()}catch(e){DATA.settings=null}
  try{DATA.cal=await api('/api/calibration')}catch(e){DATA.cal=null}
  DATA.overview=null;
  if(ME&&['management','spv','shiftleader','admin','administrator'].indexOf(ME.role)>-1){
    try{DATA.overview=await api('/api/overview')}catch(e){DATA.overview=null}}
  if(selectedMatId&&!DATA.materials.some(function(m){return m.id===selectedMatId}))selectedMatId=null;
  if(selectedSiMatId&&!DATA.materials.some(function(m){return m.id===selectedSiMatId}))selectedSiMatId=null;
  matInfo();siMatInfo();buildNav();renderUFields();renderBeranda();renderUtility();renderHistory();renderMonitoringSpare();renderPocSummary();renderPocContext();renderReport7();renderCost(pendingList());renderStockIn();
  document.body.classList.add('ready');
}
var selectedMatId=null,selectedSiMatId=null;
function selectedMat(){return DATA.materials.filter(function(x){return x.id===selectedMatId})[0]||null}
function matInfo(){
  var m=selectedMat(),qty=parseID(($('qty')||{}).value||'');
  var warn=$('matStockWarn');
  if(!m){if($('matUnit'))$('matUnit').value='—';
    if($('matTotal')){$('matTotal').textContent='—';$('matTotal').classList.remove('has')}
    if(warn){warn.hidden=true;warn.innerHTML=''}
    if($('issueBtnReason'))$('issueBtnReason').textContent='Pilih material dulu untuk mengirim permintaan.';
    if($('matInfo'))$('matInfo').textContent=DATA.materials.length?'Ketik minimal 2 huruf, lalu pilih material.':'Belum ada material tercatat.';
    return}
  var res=DATA.issues.filter(function(x){return x.material_id===m.id&&x.status==='PENDING'}).reduce(function(a,x){return a+x.qty},0);
  var avail=m.stock-res,u=unitLabel(m.unit);
  $('matUnit').value=u;
  var totVal=isFinite(qty)&&qty>0&&priceValidJs(m)?rp(qty*m.last_price):null;
  $('matTotal').textContent=totVal||'—';
  $('matTotal').classList.toggle('has',!!totVal);
  var info=namaTampil(m.name)+', kode '+m.code+', '+(priceValidJs(m)?'harga satuan '+rp(m.last_price):'harga satuan belum ditetapkan, nilai pemakaian belum dihitung')
    +'. Stok tercatat '+num(m.stock)+' '+u+', sudah dipesan '+num(res)+' '+u+', tersedia '+num(avail)+' '+u+'.';
  if(m.stock_set===false)info+=' Stok awal belum ditetapkan.';
  if(isFinite(qty)&&qty>0)info+=qty>avail?' Jumlah melebihi stok tersedia. Isi alasan persetujuan khusus di bawah agar permintaan bisa diajukan; persetujuan tetap oleh Admin Sparepart.':' Sesudah pemakaian tersisa '+num(avail-qty)+' '+u+'.';
  $('matInfo').textContent=info;
  if(warn){
    if(m.stock_set!==false&&avail<=0){
      warn.hidden=false;
      warn.innerHTML='<b>'+(avail<0?'Stok defisit — tersedia '+num(avail)+' '+esc(u):'Stok habis — tersedia 0 '+esc(u))+'</b>'
        +'Permintaan tetap bisa diajukan dengan alasan persetujuan khusus, tetapi stok tidak ada sampai barang masuk dicatat.'
        +(isSparepart()
          ?'<br><button class="btn secondary small" type="button" data-warn-go="stockin">Catat barang masuk</button>'
          :'<br><button class="btn secondary small" type="button" data-warn-go="sparepart">Lihat stok material lain</button>');
      Array.prototype.forEach.call(warn.querySelectorAll('[data-warn-go]'),function(b){
        b.addEventListener('click',function(){
          if(b.getAttribute('data-warn-go')==='stockin'){go('sparepart-input');
            setTimeout(function(){var f=$('siMatSearch');if(f)f.focus()},150)}
          else go('sparepart')})});
    }else if(m.stock_set!==false&&avail<=5){
      warn.hidden=false;
      warn.innerHTML='<b>Stok menipis — tersedia '+num(avail)+' '+esc(u)+'</b>'
        +'Jumlah melebihi yang tersedia memerlukan alasan persetujuan khusus.';
    }else{warn.hidden=true;warn.innerHTML=''}
  }
  var ovr=($('issueOverride')||{}).value||'';
  var blocked=isFinite(qty)&&qty>avail&&ovr.trim().length<10;
  if($('issueBtn'))$('issueBtn').disabled=blocked;
  if($('issueBtnReason')){
    $('issueBtnReason').innerHTML=blocked
      ?'Kirim permintaan nonaktif: jumlah melebihi stok tersedia. <a href="#" id="isiAlasanLink">Isi alasan persetujuan khusus</a> (minimal 10 karakter) untuk mengaktifkan.'
      :'';
    var link=$('isiAlasanLink');
    if(link)link.addEventListener('click',function(ev){ev.preventDefault();
      var f=$('issueOverride');if(f){f.scrollIntoView({block:'center'});f.focus()}});
  }
}
function sortedDesc(a,key){return a.slice().sort(function(x,y){return y[key]<x[key]?-1:(y[key]>x[key]?1:0)})}
var LIMITS={1:{v:0,u:'m³'},2:{v:0,u:'kg'},3:{v:0,u:'Liter'},4:{v:0,u:'kWh'},5:{v:0,u:'kWh'}};/* batas harian belum ditetapkan owner; anomali ditandai SUSPECT backend */
function multOf(m){return m&&m.multiply>0?m.multiply:1}
function usageDisp(m,r){return r&&(r.legacy_kg||r.usage_only)?r.usage:r.usage*multOf(m)}
function applySettings(){var m=DATA.meters.filter(function(x){return x.id===GAS_ID})[0];
  if(m&&isFinite(m.tariff)&&m.tariff>0)GAS_PRICE=m.tariff}
function limitLine(st){return st.limit>0?('dari batas '+num(st.limit)+' '+st.limitUnit+', '+Math.round(st.pct)+'%, '+(st.remain>=0?('sisa '+num(st.remain)+' '+st.limitUnit):('lebih '+num(-st.remain)+' '+st.limitUnit))):''}
function meterStatus(m,td){
  var lim=LIMITS[m.id]||{v:0,u:unitLabel(m.unit)};
  var t=DATA.utility.filter(function(x){return x.meter_id===m.id&&x.date===td})[0];
  if(!t)return{state:'miss',label:'Belum diisi hari ini',pillCls:'neutral',barCls:'normal',pct:0,limit:lim.v,limitUnit:lim.u,usage:0,remain:lim.v,over:false,today:null};
  var usageForLimit=t.usage;
  if(m.id===GAS_ID){var kg0=gasKgOf(t);usageForLimit=kg0==null?0:kg0}
  var p=lim.v>0?usageForLimit/lim.v*100:0;
  var st={state:'ok',label:'Normal',pillCls:'ok',barCls:'normal',pct:p,limit:lim.v,limitUnit:lim.u,usage:t.usage,remain:lim.v-usageForLimit,over:lim.v>0&&p>100,today:t};
  if(t.status==='BASELINE'){st.state='baseline';st.label='Angka awal';st.pillCls='wait'}
  else if(t.status==='SUSPECT'){st.state='suspect';st.label='Perlu dicek';st.pillCls='bad';st.barCls='over'}
  else if(lim.v>0&&p>100){st.state='over';st.label='Lewat batas';st.pillCls='bad';st.barCls='over'}
  else if(lim.v>0&&p>=80){st.state='near';st.label='Mendekati batas';st.pillCls='warn';st.barCls='near'}
  return st;
}
/* Cermin token :root untuk SVG (S-10) */
var C={};
function refreshChartColors(){var cs=getComputedStyle(document.documentElement);
  C={primary:cs.getPropertyValue('--chart-bar').trim(),gold:cs.getPropertyValue('--gold').trim(),
  goldInk:cs.getPropertyValue('--gold-ink').trim(),ink:cs.getPropertyValue('--ink').trim(),
  muted:cs.getPropertyValue('--muted').trim(),line:cs.getPropertyValue('--line').trim(),
  accentSoft:cs.getPropertyValue('--accent-soft').trim(),card:cs.getPropertyValue('--card').trim()}}
refreshChartColors();
function chartWidth(el){var w=el&&el.clientWidth?el.clientWidth:Math.min(window.innerWidth-48,560);return Math.max(264,Math.min(w,720))}
var chartState={};
function barChart(days,totals,el,key){
  var withData=days.filter(function(k){return totals[k]!=null});
  var max=Math.max.apply(null,days.map(function(k){return totals[k]||0}))||1;
  var avg=withData.length?withData.reduce(function(a,k){return a+totals[k]},0)/withData.length:0;
  var maxDay=days[0],maxV=0;days.forEach(function(k){if(totals[k]>maxV){maxV=totals[k];maxDay=k}});
  var W=chartWidth(el),H=208,base=152,top=30,left=W<380?52:64,right=14,n=days.length,slot=(W-left-right)/n,bw=Math.min(36,slot*0.62);
  var scaleMax=Math.max(max,avg)*1.12;
  function Y(v){return base-(v/scaleMax)*(base-top)}
  var kosong=days.length-withData.length;
  var rentang=rentangLabel(days[0],days[n-1]);
  var aria='Grafik batang biaya utility '+n+' hari ('+rentang+'), terisi '+withData.length+' dari '+n+' hari, tertinggi '+tgl(maxDay)+' '+rpShort(maxV)+', rata-rata hari terisi '+rpShort(avg)+(kosong?', '+kosong+' hari belum diisi':'')+'. Penanda kuning adalah hari ini. Ketuk batang atau pakai tombol panah untuk memilih hari.';
  var sel=(chartState[key]&&days.indexOf(chartState[key].sel)>-1)?chartState[key].sel
    :(totals[days[n-1]]!=null?days[n-1]:(withData[withData.length-1]||days[n-1]));
  chartState[key]={days:days,totals:totals,sel:sel};
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" tabindex="0" data-chart="'+key+'" aria-label="'+esc(aria)+'"><title>'+esc(aria)+'</title>';
  [0,0.5,1].forEach(function(f){
    var v=max*f,y=Y(v);
    s+='<line class="gridline" x1="'+left+'" y1="'+y.toFixed(1)+'" x2="'+(W-right)+'" y2="'+y.toFixed(1)+'" stroke-dasharray="3 4"/>';
    s+='<text x="'+(left-8)+'" y="'+(y+4).toFixed(1)+'" text-anchor="end" font-size="12" fill="'+C.muted+'">'+rpShort(v).replace('Rp','')+'</text>';
  });
  if(avg>0){var avgY=Y(avg);
    s+='<line x1="'+left+'" y1="'+avgY.toFixed(1)+'" x2="'+(W-right)+'" y2="'+avgY.toFixed(1)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="6 4"/>';}
  days.forEach(function(k,i){
    var v=totals[k],isToday=k===today(),isSel=k===sel;
    var h=v==null?14:Math.max(3,(v/scaleMax)*(base-top)),x=(left+i*slot+(slot-bw)/2).toFixed(1),y=(base-h).toFixed(1);
    if(v==null)s+='<rect x="'+x+'" y="'+(base-14)+'" width="'+bw.toFixed(1)+'" height="14" rx="4" fill="none" stroke="'+C.muted+'" stroke-dasharray="3 3"/>';
    else if(v===0)s+='<rect x="'+x+'" y="'+(base-4)+'" width="'+bw.toFixed(1)+'" height="4" rx="2" fill="'+(isToday?C.gold:C.primary)+'"/>';
    else s+='<rect x="'+x+'" y="'+y+'" width="'+bw.toFixed(1)+'" height="'+h.toFixed(1)+'" rx="4" fill="'+(isToday?C.gold:C.primary)+'"/>';
    if(isSel)s+='<rect x="'+(left+i*slot+1).toFixed(1)+'" y="'+(top-8)+'" width="'+(slot-2).toFixed(1)+'" height="'+(base-top+12)+'" rx="6" fill="none" stroke="'+C.primary+'" stroke-width="2"/>'
      +'<circle cx="'+(left+i*slot+slot/2).toFixed(1)+'" cy="'+Math.max(top-12,base-h-8).toFixed(1)+'" r="3.5" fill="'+C.primary+'"/>';
    var d=parseD(k);
    var maxLbl=Math.max(3,Math.floor((W-left-right)/44));
    var labelIdx=[];for(var li=0;li<maxLbl;li++)labelIdx.push(Math.round(li*(n-1)/Math.max(1,maxLbl-1)));
    if(days.indexOf(today())>-1)labelIdx.push(days.indexOf(today()));
    if(isToday)s+='<line x1="'+(left+i*slot+3).toFixed(1)+'" y1="'+(base+26)+'" x2="'+(left+(i+1)*slot-3).toFixed(1)+'" y2="'+(base+26)+'" stroke="'+C.gold+'" stroke-width="3" stroke-linecap="round"/>'
      +'<text x="'+Math.min(Math.max(left+i*slot+slot/2,30),W-30).toFixed(1)+'" y="'+(base+42)+'" text-anchor="middle" font-size="12" font-weight="700" fill="'+C.ink+'">Hari ini</text>';
    if(labelIdx.indexOf(i)>-1)s+='<text x="'+Math.min(Math.max(left+i*slot+slot/2,26),W-26).toFixed(1)+'" y="'+(base+20)+'" text-anchor="middle" font-size="12" font-weight="'+(isToday?'700':'500')+'" fill="'+(isToday?C.primary:C.muted)+'">'+(n>7?tglShort(k):HARI3[d.getDay()]+' '+(+k.split('-')[2]))+'</text>';
    s+='<rect class="slot" data-day="'+k+'" x="'+(left+i*slot).toFixed(1)+'" y="0" width="'+slot.toFixed(1)+'" height="'+H+'" fill="transparent"><title>'+esc(tgl(k)+': '+(v==null?'Belum diisi':rp(v)))+'</title></rect>';
  });
  s+='<line x1="'+left+'" y1="'+base+'" x2="'+(W-right)+'" y2="'+base+'" stroke="'+C.line+'" stroke-width="1"/></svg>';
  var legend='<p class="chartlegend">'
    +(avg>0?'<span><span class="dash"></span>Rata-rata '+rpShort(avg)+'/hari</span>':'')
    +'<span><span class="goldsw"></span>Hari ini</span>'
    +(kosong?'<span>Kotak putus-putus: belum diisi</span>':'')+'</p>';
  return{svg:legend+s,caption:'Biaya utility harian, '+n+' hari ('+rentang+'). Terisi '+withData.length+' dari '+n+' hari, rata-rata hari terisi '+rpShort(avg)+(kosong?'. Kotak putus-putus adalah hari belum diisi':'')+'. Penanda kuning adalah hari ini.'};
}
function chartDetailHtml(key,day){
  var st=chartState[key];if(!st)return'';
  var v=st.totals[day],d=parseD(day);
  var head=HARI[d.getDay()]+', '+tgl(day)+(day===today()?' (hari ini)':'');
  if(v==null)return '<div><b>'+esc(head)+' — Belum diisi.</b><div class="cd-sub">Ini bukan Rp0; angka meter hari itu belum masuk.</div></div>';
  var rows=DATA.utility.filter(function(x){return x.date===day});
  var nMeter={};rows.forEach(function(x){nMeter[x.meter_id]=1});
  var poc=DATA.poc.filter(function(x){return x.date===day})[0];
  var vals=st.days.map(function(k){return st.totals[k]}).filter(function(x){return x!=null});
  var avg=vals.length?vals.reduce(function(a,b){return a+b},0)/vals.length:0;
  var sub=Object.keys(nMeter).length+' dari '+DATA.meters.length+' meter terisi'
    +(poc?', POC '+num(poc.pcs)+' pcs':', POC belum diisi')
    +(v===Math.max.apply(null,vals)&&vals.length>1?', tertinggi '+st.days.length+' hari'
      :(avg&&v>avg?', di atas rata-rata hari terisi':(avg&&v<avg?', di bawah rata-rata hari terisi':'')));
  return '<div><b>'+esc(head)+' — '+(v===0?'Rp0 (terisi, tanpa biaya)':rp(v))+'</b><div class="cd-sub">'+esc(sub)+'.</div></div>';
}
function selectChartDay(key,day,push){
  var st=chartState[key];if(!st||st.days.indexOf(day)===-1)return;
  st.sel=day;
  var box=$(key==='ov'?'ovChart':'repUtilChart'),det=$(key==='ov'?'ovDetail':'repUtilDetail');
  if(box){var ch=barChart(st.days,st.totals,box,key);box.innerHTML=ch.svg;bindChart(box,key)}
  if(det)det.innerHTML=chartDetailHtml(key,day);
  if(push&&key==='repUtil')setUrlState('laporan-utility',{tanggal:day===today()?null:day},true);
}
function bindChart(box,key){
  if(!box)return;
  var svg=box.querySelector('svg[data-chart]');if(!svg)return;
  function pick(ev){
    var r=svg.getBoundingClientRect(),st=chartState[key];if(!st)return;
    var vb=svg.viewBox.baseVal,left=vb.width<380?52:64,right=14;
    var x=(ev.clientX-r.left)/r.width*vb.width;
    var slot=(vb.width-left-right)/st.days.length;
    var i=Math.max(0,Math.min(st.days.length-1,Math.floor((x-left)/slot)));
    if(st.days[i]!==st.sel)selectChartDay(key,st.days[i],true);
  }
  svg.addEventListener('pointerdown',function(ev){pick(ev);
    function mv(e2){pick(e2)}
    function up(){document.removeEventListener('pointermove',mv);document.removeEventListener('pointerup',up)}
    document.addEventListener('pointermove',mv);document.addEventListener('pointerup',up)});
  svg.addEventListener('keydown',function(ev){
    var st=chartState[key];if(!st)return;
    var i=st.days.indexOf(st.sel);
    if(ev.key==='ArrowLeft'&&i>0){ev.preventDefault();selectChartDay(key,st.days[i-1],true);
      var s2=box.querySelector('svg[data-chart]');if(s2)s2.focus()}
    if(ev.key==='ArrowRight'&&i<st.days.length-1){ev.preventDefault();selectChartDay(key,st.days[i+1],true);
      var s3=box.querySelector('svg[data-chart]');if(s3)s3.focus()}
  });
}
function trendChart(mid){
  var m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(!m)return'';
  var lim=LIMITS[mid]||{v:0,u:unitLabel(m.unit)};
  var days=last7Dates(),rentang=rentangLabel(days[0],days[6]);
  var pts=days.map(function(dt){var r=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date===dt})[0];
    return r?{date:dt,usage:(mid===GAS_ID?gasKgOf(r):usageDisp(m,r))}:null});
  var rec=pts.filter(Boolean);
  if(rec.length===0)return'<p class="empty">Belum ada data '+esc(meterLabel(m.id,m.name))+' 7 hari ('+rentang+').</p>';
  if(rec.length===1)return'<p class="empty">'+esc(meterLabel(m.id,m.name))+': 1 hari tercatat '+tgl(rec[0].date)
    +' — '+num(rec[0].usage)+' '+esc(unitLabel(m.unit))+', dari 7 hari ('+rentang+').</p>';
  var vals=rec.map(function(p){return p.usage});
  var max=Math.max.apply(null,vals.concat([lim.v]))*1.12||1;
  var avg=vals.reduce(function(a,v){return a+v},0)/vals.length;
  var hi=rec.reduce(function(a,p){return p.usage>a.usage?p:a},rec[0]);
  var lastRec=rec[rec.length-1];
  var W=chartWidth($('trendBox')),H=196,base=152,top=30,left=W<380?44:56,right=14;
  function X(dt){return(left+days.indexOf(dt)*((W-left-right)/6))}
  function Y(v){return base-(v/max)*(base-top)}
  var aria='Grafik garis '+meterLabel(m.id,m.name)+', 7 hari ('+rentang+'), tercatat '+rec.length+' dari 7 hari'
    +' ('+rentangLabel(rec[0].date,lastRec.date)+'), rata-rata hari tercatat '+num(avg)+' '+unitLabel(m.unit)
    +', tertinggi '+num(hi.usage)+' '+unitLabel(m.unit)+' pada '+tgl(hi.date)
    +'. Garis putus pada hari belum diisi. Emas adalah hari tercatat terakhir.';
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(aria)+'"><title>'+esc(aria)+'</title>';
  [0,0.5,1].forEach(function(f){
    var v=max/1.12*f,y=Y(v);
    s+='<line class="gridline" x1="'+left+'" y1="'+y.toFixed(1)+'" x2="'+(W-right)+'" y2="'+y.toFixed(1)+'" stroke-dasharray="3 4"/>';
    s+='<text x="'+(left-8)+'" y="'+(y+4).toFixed(1)+'" text-anchor="end" font-size="12" fill="'+C.muted+'">'+num(v)+'</text>';
  });
  s+='<line x1="'+left+'" y1="'+Y(avg).toFixed(1)+'" x2="'+(W-right)+'" y2="'+Y(avg).toFixed(1)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="6 4"/>';
  if(lim.v>0){s+='<line x1="'+left+'" y1="'+Y(lim.v).toFixed(1)+'" x2="'+(W-right)+'" y2="'+Y(lim.v).toFixed(1)+'" stroke="var(--danger)" stroke-width="1.5" stroke-dasharray="5 4"/>'}
  var run=[];
  function flush(){
    if(run.length>1)s+='<path d="'+run.map(function(p,i){return(i===0?'M':'L')+X(p.date).toFixed(1)+' '+Y(p.usage).toFixed(1)}).join(' ')
      +'" fill="none" stroke="'+C.primary+'" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>';
    run=[];
  }
  pts.forEach(function(p,i){
    if(!p){flush();
      s+='<circle cx="'+X(days[i]).toFixed(1)+'" cy="'+base+'" r="3.5" fill="none" stroke="'+C.muted+'" stroke-dasharray="2 2"><title>'+tgl(days[i])+': Belum diisi</title></circle>';
      return}
    run.push(p);
  });
  flush();
  rec.forEach(function(p){
    var emas=p===lastRec;
    s+='<circle data-tip="'+esc(tgl(p.date)+': '+num(p.usage)+' '+unitLabel(m.unit))+'" cx="'+X(p.date).toFixed(1)+'" cy="'+Y(p.usage).toFixed(1)+'" r="'+(emas?5:4)+'" fill="'+(emas?C.gold:C.card)+'" stroke="'+(emas?C.goldInk:C.primary)+'" stroke-width="2"><title>'+tgl(p.date)+': '+num(p.usage)+' '+esc(unitLabel(m.unit))+'</title></circle>';

  });
  days.forEach(function(dt,di){
    if(di%2===1&&di!==days.length-1)return;
    s+='<text x="'+Math.min(Math.max(X(dt),26),W-26).toFixed(1)+'" y="'+(base+20)+'" text-anchor="middle" font-size="12" fill="'+C.muted+'">'+tglShort(dt)+'</text>';
  });
  s+='<line x1="'+left+'" y1="'+base+'" x2="'+(W-right)+'" y2="'+base+'" stroke="'+C.line+'" stroke-width="1"/></svg>';
  var legend='<p class="chartlegend"><span><span class="dash"></span>Rata-rata hari tercatat '+num(avg)+' '+esc(unitLabel(m.unit))+'</span>'
    +(lim.v>0?'<span><span class="reddash"></span>Batas '+num(lim.v)+' '+esc(lim.u)+'</span>':'')
    +'<span>Tertinggi '+num(hi.usage)+' '+esc(unitLabel(m.unit))+' ('+tglShort(hi.date)+')</span></p>';
  return legend+s+'<p class="caption">'+esc(meterLabel(m.id,m.name))+', 7 hari ('+rentang+'). Tercatat '+rec.length+' dari 7 hari ('
    +rentangLabel(rec[0].date,lastRec.date)+'), rata-rata hari tercatat '+num(avg)+' '+esc(unitLabel(m.unit))
    +'. Garis putus pada hari belum diisi; emas adalah hari tercatat terakhir.</p>';
}
var selMeter=5,HOME_METER_ORDER=[5,4,1,2],HOME_METER_LABEL={5:'LWBP',4:'WBP',1:'Air PDAM',2:'Gas LPG'};
function dayTrend(mid,td){
  var m=DATA.meters.filter(function(x){return x.id===mid})[0],nm=m?meterLabel(m.id,m.name):'Meter';
  var t=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date===td})[0];
  if(!t)return{cls:'none',html:'',aria:nm+', belum diisi hari ini'};
  var prior=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date<td}).sort(function(a,b){return a.date<b.date?1:-1})[0];
  if(!prior||!prior.usage)return{cls:'none',html:'—',aria:nm+', belum ada pembanding sebelumnya'};
  var label=prior.date===shiftDay(td,-1)?'vs kemarin ('+tglShort(prior.date)+')':'vs '+tglShort(prior.date);
  if(t.usage===prior.usage)return{cls:'flat',html:ICON2.minus+'Sama 0,0% <span class="cmp">'+label+'</span>',aria:nm+', sama dibanding '+label};
  var d=(t.usage-prior.usage)/prior.usage*100,up=t.usage>prior.usage;
  var p=Math.abs(d).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1});
  return{cls:up?'up':'down',html:(up?ICON2.arrowUp:ICON2.arrowDown)+(up?'Naik ':'Turun ')+p+'% <span class="cmp">'+label+'</span>',aria:nm+(up?' naik ':' turun ')+p+' persen dibanding '+label};
}
function canApprove(){return ME&&(ME.role==='sparepart'||isAdmin())}
function approveButtons(x){
  if(x.status!=='PENDING')return'';
  if(ME&&x.requested_by===myId())return'<div class="meta">Permintaan sendiri, menunggu Admin Sparepart lain</div><div class="rowact2"><button class="btn danger small" type="button" data-reject="'+x.id+'">Batalkan</button></div>';
  if(!canApprove())return'<div class="meta">Menunggu Admin Sparepart</div>';
  return'<div class="rowact2"><button class="btn small" type="button" data-approve="'+x.id+'">Setujui</button><button class="btn danger small" type="button" data-reject="'+x.id+'">Tolak</button></div>';
}
function bindIssueButtons(root){
  Array.prototype.forEach.call(root.querySelectorAll('[data-approve]'),function(b){b.addEventListener('click',function(){processIssue(b,'approve')})});
  Array.prototype.forEach.call(root.querySelectorAll('[data-reject]'),function(b){b.addEventListener('click',function(){processIssue(b,'reject')})});
}

var utilPeriod='today';var stockFilter='semua',issueStatus='semua',calFilter='semua';
function periodDates(kind){
  var td=today(),d=parseD(td);
  if(kind==='today')return{from:td,to:td,prevFrom:shiftDay(td,-1),prevTo:shiftDay(td,-1),label:'vs kemarin ('+tglShort(shiftDay(td,-1))+')'};
  if(kind==='week'){var from=shiftDay(td,-6);return{from:from,to:td,prevFrom:shiftDay(td,-13),prevTo:shiftDay(td,-7),label:'vs '+rentangLabel(shiftDay(td,-13),shiftDay(td,-7))}}
  var from=td.slice(0,8)+'01';var pm=new Date(d.getFullYear(),d.getMonth(),0);
  var endDay=Math.min(d.getDate(),pm.getDate());
  return{from:from,to:fmtD(new Date(d.getFullYear(),d.getMonth(),endDay)),
    prevFrom:fmtD(new Date(pm.getFullYear(),pm.getMonth(),1)),
    prevTo:fmtD(new Date(pm.getFullYear(),pm.getMonth(),endDay)),
    label:'vs '+rentangLabel(fmtD(new Date(pm.getFullYear(),pm.getMonth(),1)),fmtD(new Date(pm.getFullYear(),pm.getMonth(),endDay)))+' (tanggal yang sama)',toFull:td};
}
function usageInRange(ids,from,to){
  var sum=0,found=false;
  DATA.utility.forEach(function(r){if(ids.indexOf(r.meter_id)>-1&&r.date>=from&&r.date<=to){
    var m=DATA.meters.filter(function(x){return x.id===r.meter_id})[0];
    sum+=r.meter_id===GAS_ID?(gasKgOf(r)||0):usageDisp(m,r);found=true}});
  return found?sum:null;
}
function trendHtml(cur,prev,label,showLabel){
  var cmp=showLabel?'<span class="cmp">'+esc(label)+'</span>':'';
  if(cur==null)return'<span class="utrend none"></span>';
  if(prev==null||!prev)return'<span class="utrend none">'+ICON2.minus+'— belum ada pembanding '+cmp+'</span>';
  if(cur===prev)return'<span class="utrend flat">'+ICON2.minus+'Sama 0,0% '+cmp+'</span>';
  var d=(cur-prev)/prev*100,up=cur>prev;
  return'<span class="utrend '+(up?'up':'down')+'">'+(up?ICON2.arrowUp:ICON2.arrowDown)
    +(up?'Naik ':'Turun ')
    +Math.abs(d).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1})+'% '+cmp+'</span>';
}
function trendAria(cur,prev,label){
  if(cur==null)return'Belum diisi';
  if(prev==null||!prev)return'belum ada pembanding '+label;
  if(cur===prev)return'sama dibanding '+label;
  var d=Math.abs((cur-prev)/prev*100).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1});
  return (cur>prev?'naik ':'turun ')+d+' persen dibanding '+label;
}
/* Antrean tunggal "Perlu perhatian": satu kelompok = satu baris, badge =
   jumlah ITEM. Sumber yang sama untuk Beranda, panel lonceng, halaman
   Perlu perhatian, dan /api/notifications (definisi server diselaraskan).
   Lewat batas/perlu dicek bukan antrean (penanda data di Monitoring/
   Riwayat). Operator tetap melihat kalibrasi terlambat (Gerbang 1 H2). */
function availOf(m){
  var res=DATA.issues.filter(function(x){return x.material_id===m.id&&x.status==='PENDING'}).reduce(function(a,x){return a+x.qty},0);
  return m.stock-res;
}
function attentionQueue(){
  var td=today(),groups=[];
  var role=ME?ME.role:'';
  var lihatInput=role!=='sparepart';
  var stale=[],missing=[];
  DATA.meters.forEach(function(m){
    if(DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===td}))return;
    var l=lastOfMeter(m.id);
    var item={nama:meterLabel(m.id,m.name),last:l};
    if(!l||ageDays(l.date)>=2)stale.push(item);else missing.push(item);
  });
  var lastPoc=DATA.poc.slice().sort(function(a,b){return a.date<b.date?1:-1})[0]||null;
  if(lastPoc&&!DATA.poc.some(function(x){return x.date===td})){
    var pocItem={nama:'POC',last:lastPoc,poc:true};
    if(ageDays(lastPoc.date)>=2)stale.push(pocItem);else missing.push(pocItem);
  }
  function namaList(list){return list.map(function(x){return x.nama}).join(', ')}
  function terakhirLengkap(list){
    var ds=list.map(function(x){return x.last?x.last.date:null}).filter(Boolean).sort();
    return ds.length?ds[0]:null;
  }
  if(lihatInput&&stale.length){
    var onlyPoc=stale.every(function(x){return x.poc});
    var oldest=terakhirLengkap(stale);
    groups.push({kind:'input_terlambat',p:0,icon:'triangle',pill:'Terlambat',pillCls:'bad',
      count:stale.length,title:stale.length+' input terlambat diisi',
      meta:namaList(stale)+(oldest?' · terakhir lengkap '+tglShort(oldest):' · belum pernah ada data'),
      go:onlyPoc?'poc':('utility-input'+(oldest?'?tanggal='+oldest:''))});
  }
  var cal=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
  var calLate=cal.filter(function(x){return x.computed_status==='TERLAMBAT'});
  if(calLate.length){
    var per={};calLate.forEach(function(x){per[x.period]=1});
    var periods=Object.keys(per).sort();
    groups.push({kind:'kalibrasi_terlambat',p:0,icon:'crosshair',pill:'Terlambat',pillCls:'bad',
      count:calLate.length,title:calLate.length+' alat kalibrasi terlambat',
      meta:'Periode '+periodeLabel(periods[0]),
      codes:calLate.map(function(x){return x.code}),
      go:'kalibrasi?filter=terlambat'});
  }
  var pendAll=pendingList();
  var pend=pendAll;
  if(['operator','shiftleader','spv'].indexOf(role)>-1)
    pend=pendAll.filter(function(x){return x.requested_by===myId()});
  if(pend.length){
    var nilai=pend.reduce(function(a,x){return a+(x.amount||0)},0);
    var tertua=pend.slice().sort(function(a,b){return a.date<b.date?-1:1})[0];
    groups.push({kind:'persetujuan',p:1,icon:'clipboardCheck',pill:'Menunggu',pillCls:'wait',
      count:pend.length,
      title:(pend===pendAll?pend.length+' pemakaian menunggu persetujuan':pend.length+' permintaan Anda menunggu persetujuan'),
      meta:rp(nilai)+' · tertua '+tglShort(tertua.date)+' · Gudang 4000',
      go:'sparepart-riwayat?status=menunggu'});
  }
  var habis=DATA.materials.filter(function(m){return !m.inactive&&m.stock_set!==false&&availOf(m)<=0});
  if(habis.length){
    var defisit=habis.filter(function(m){return availOf(m)<0}).length;
    groups.push({kind:'stok_habis',p:1,icon:'boxes',pill:'Stok habis',pillCls:'bad',
      count:habis.length,title:habis.length+' material stok habis',
      meta:(defisit?defisit+' di antaranya defisit · ':'')+(isSparepart()?'Catat barang masuk':'Perlu barang masuk dari Admin Sparepart'),
      go:'sparepart?filter=habis'});
  }
  if(lihatInput&&missing.length){
    var onlyPocM=missing.every(function(x){return x.poc});
    groups.push({kind:'input_hari_ini',p:2,icon:'clock',pill:'Belum diisi',pillCls:'warn',
      count:missing.length,
      title:missing.length+(onlyPocM?' POC belum diisi hari ini':' meter belum diisi hari ini'),
      meta:namaList(missing),go:onlyPocM?'poc':'utility-input'});
  }
  var calDue=cal.filter(function(x){return x.computed_status==='JATUH_TEMPO'});
  if(calDue.length){
    groups.push({kind:'kalibrasi_jatuh',p:2,icon:'crosshair',pill:'Jatuh tempo',pillCls:'warn',
      count:calDue.length,title:calDue.length+' alat kalibrasi '+periodeLabel(calDue[0].period),
      meta:'Periode '+periodeLabel(calDue[0].period),
      codes:calDue.map(function(x){return x.code}),
      go:'kalibrasi?filter=jatuh-tempo'});
  }
  var menipis=DATA.materials.filter(function(m){return !m.inactive&&m.stock_set!==false&&availOf(m)>=1&&availOf(m)<=5});
  if(menipis.length){
    groups.push({kind:'stok_menipis',p:3,icon:'boxes',pill:'Stok menipis',pillCls:'warn',
      count:menipis.length,title:menipis.length+' material stok menipis',
      meta:'Tersedia 5 atau kurang, Gudang 4000',go:'sparepart?filter=menipis'});
  }
  groups.sort(function(a,b){return a.p-b.p});
  return{groups:groups,total:groups.reduce(function(a,g){return a+g.count},0)};
}
function alertRowHtml(g){
  var codes=g.codes&&g.codes.length?' · '+g.codes.slice(0,3).join(', ')
    +(g.codes.length>3?' +'+(g.codes.length-3)+' kode lain':''):'';
  return '<button type="button" class="alertrow'+(g.p===0?' danger':'')+'" data-go="'+g.go+'" aria-label="'+esc(g.title+'. '+g.meta+codes)+'">'
    +chip(g.icon,{input_terlambat:'cat-kritis',kalibrasi_terlambat:'cat-kritis',persetujuan:'cat-tunggu',stok_habis:'cat-stok',input_hari_ini:'cat-warn',kalibrasi_jatuh:'cat-warn',stok_menipis:'cat-stok'}[g.kind]||'cat-netral','md')
    +'<span class="grow"><b>'+esc(g.title)+'</b><span class="meta">'+esc(g.meta)+'</span></span>'
    +'<span class="pill '+g.pillCls+'">'+esc(g.pill)+'</span>'
    +'<span class="chev">'+ICON2.chevR+'</span></button>';
}
function renderAlerts(){
  var q=attentionQueue();
  var line=$('attnLine');
  if(line){
    if(q.total){
      var top=q.groups.slice(0,2).map(function(g){return g.title}).join(' · ');
      var txt=num(q.total)+' perlu perhatian';
      line.className='attnline';
      line.setAttribute('aria-label',num(q.total)+' item perlu perhatian: '+top+'. Ketuk untuk membuka Perlu perhatian.');
      line.innerHTML='<span class="attn-ic">'+ICON2.triangle+'</span>'
        +'<span class="attn-txt">'+esc(txt)+'</span>'
        +'<span class="chev">'+ICON2.chevR+'</span>';
    }else{
      line.className='attnline calm';
      line.setAttribute('aria-label','Semua tercatat. Tidak ada yang menunggu tindakan.');
      line.innerHTML='<span class="attn-ic">'+ICON2.circleCheck+'</span>'
        +'<span class="attn-txt">Semua tercatat, tidak ada tindakan.</span>';
    }
  }
  var dot=$('bellDot');
  if(dot){dot.hidden=!q.total;dot.textContent=q.total>99?'99+':String(q.total);
    $('bellBtn').setAttribute('aria-label','Perlu perhatian'+(q.total?', '+q.total+' item':''))}
  return q;
}
function renderCost(pend){
  var ci=$('costIcon');if(ci&&!ci.innerHTML){ci.className='kpi-ic lg cat-stok';ci.innerHTML=ICON2.coins}
  var body=$('costBody');if(!body)return;
  var td=today(),month=td.slice(0,7);
  var bulanNama=BULAN_PANJANG[+month.split('-')[1]-1]+' '+month.split('-')[0];
  var apprMonth=DATA.issues.filter(function(x){return x.status==='APPROVED'&&(x.date||'').slice(0,7)===month});
  var actual=apprMonth.reduce(function(a,x){return a+x.amount},0);
  var pendMonth=pend.filter(function(x){return (x.date||'').slice(0,7)===month});
  var pendAmt=pendMonth.reduce(function(a,x){return a+x.amount},0);
  $('costMonth').textContent=bulanNama;
  var budget=(DATA.settings&&DATA.settings.sparepart_budget)||null;
  var budgetAmt=budget&&(budget.monthly_budget!=null?budget.monthly_budget:budget.budget);
  var hasBudget=budgetAmt!=null&&budgetAmt>0;
  var total=actual+pendAmt;
  var pct=hasBudget?Math.round(actual/budgetAmt*100):(total>0?Math.round(actual/total*100):0);
  var lewat=hasBudget&&actual>budgetAmt;
  var pill=$('costPill');
  if(pill){
    pill.hidden=false;
    if(lewat){pill.className='cost-badge pill bad';pill.textContent='Melebihi anggaran'}
    else if(hasBudget){pill.className='cost-badge pill ok';pill.textContent='Dalam anggaran'}
    else{pill.className='cost-badge pill wait';pill.textContent='Anggaran belum diatur'}
  }
  var basis=hasBudget
    ?pct+'% dari anggaran '+bulanNama+' '+rp(budgetAmt)+(lewat?'. Lewat anggaran '+rp(actual-budgetAmt)+'.':'. Sisa '+rp(budgetAmt-actual)+'.')
    :(total>0?pct+'% permintaan '+bulanNama+' sudah disetujui — bukan pemakaian anggaran.'
      :'Belum ada permintaan '+bulanNama+'.');
  var degenerat=!hasBudget&&total>0&&pct>=100;
  var kosong=!hasBudget&&total===0;
  var ring='';
  if(!degenerat&&!kosong){
    var C2=2*Math.PI*39,off=C2*(1-Math.min(pct,100)/100);
    ring='<div class="ringwrap"><svg class="ring" viewBox="0 0 88 88" role="img" aria-label="'+esc(basis)+'">'
      +'<title>'+esc(basis)+'</title>'
      +'<circle cx="44" cy="44" r="39" fill="none" stroke="'+C.line+'" stroke-width="10"/>'
      +'<circle cx="44" cy="44" r="39" fill="none" stroke="'+(lewat?'var(--danger)':C.primary)
      +'" stroke-width="10" stroke-linecap="round" stroke-dasharray="'+C2.toFixed(1)
      +'" stroke-dashoffset="'+off.toFixed(1)+'" transform="rotate(-90 44 44)"/>'
      +'<text x="44" y="44" text-anchor="middle" dominant-baseline="central" font-size="16" font-weight="600" fill="'+C.ink+'">'+pct+'%</text></svg></div>';
  }
  var kalimat=degenerat?'<p class="hero-sub">Semua permintaan '+bulanNama+' sudah disetujui — '+rp(actual)+'.</p>'
    :(kosong?'<p class="hero-sub">Belum ada permintaan '+bulanNama+'.</p>':'');
  body.innerHTML='<div class="costgrid">'
    +'<div class="cost-col"><div class="cl">Disetujui</div>'
    +'<div class="cost-amt num">'+rp(actual)+'</div>'
    +'<div class="cs">'+apprMonth.length+' pemakaian, '+bulanNama+'</div></div>'
    +ring
    +'<div class="cost-col"><div class="cl">Menunggu</div>'
    +'<div class="cost-amt2 num">'+rp(pendAmt)+'</div>'
    +'<div class="cs">'+pendMonth.length+' permintaan</div></div></div>'
    +kalimat
    +'<p class="ringcap">'+esc(basis)+'</p>';
}
function renderUtilBoxes(){
  var uh=$('utilHeadIcon');if(uh&&!uh.innerHTML){uh.className='kpi-ic cat-util';uh.innerHTML=ICON2.chart}
  var pd=periodDates(utilPeriod),td=today();
  var groups=[
    {ids:[4,5],name:'Listrik',icon:'zap',cls:'cat-listrik',unit:'kWh',
     detail:function(cur){var w=usageInRange([4],pd.from,pd.to),l=usageInRange([5],pd.from,pd.to);
       return {text:'WBP '+(w==null?'—':num(w))+' · LWBP '+(l==null?'—':num(l)),
               aria:'Listrik WBP '+(w==null?'belum diisi hari ini':num(w)+' kWh')+', Listrik LWBP '+(l==null?'belum diisi hari ini':num(l)+' kWh')}}},
    {ids:[1],name:'Air PDAM',icon:'droplets',cls:'cat-air',unit:'m³'},
    {ids:[2],name:'Gas LPG',icon:'flame',cls:'cat-gas',unit:'kg',
     detail:function(cur){if(cur==null)return{text:'',aria:''};var mm=(cur*GAS_MMBTU).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1});return{text:mm+' MMBtu',aria:mm+' MMBtu'}}},
    {ids:[3],name:'Solar',icon:'fuel',cls:'cat-solar',unit:'Liter'}];
  $('uboxList').innerHTML=groups.map(function(g){
    var cur=usageInRange(g.ids,pd.from,pd.toFull||pd.to),prev=usageInRange(g.ids,pd.prevFrom,pd.prevTo);var curRange=usageInRange(g.ids,pd.from,pd.to);
    var det=g.detail?g.detail(cur):{text:'',aria:''};
    var over=utilPeriod==='today'&&g.ids.some(function(id){
      var m=DATA.meters.filter(function(x){return x.id===id})[0];return m&&meterStatus(m,td).over});
    var detailHtml,detailAria=det.aria;
    if(cur==null){
      var lasts=g.ids.map(lastOfMeter).filter(Boolean).sort(function(a,b){return a.date<b.date?1:-1});
      var lt=lasts[0]||null,terlambat=!lt||ageDays(lt.date)>=2;
      detailHtml='<span class="ubox-sub '+(terlambat?'bad':'warn')+'">'+(terlambat?'Terlambat':'Belum diisi hari ini')+'</span>'
        +'<span class="ubox-sub">'+(lt?('Terakhir '+tglShort(lt.date)+', '+ageLabel(lt.date)):'Belum pernah ada data')+'</span>';
      detailAria=(terlambat?'terlambat':'belum diisi hari ini')+', '+(lt?('data terakhir '+tgl(lt.date)+', '+ageLabel(lt.date)):'belum pernah ada data');
    }
    else if(over){detailHtml='<span class="ubox-sub bad">Lewat batas</span>';detailAria='lewat batas harian'}
    else detailHtml='<span class="ubox-sub">'+esc(det.text)+'</span>';
    var bigNum=cur==null?'—':num(cur);
    var big='<span class="ubox-big num'+(cur==null?' miss':'')+(bigNum.length>=6?' padat':'')+'">'
      +bigNum+(cur==null?'':'<small>'+g.unit+'</small>')+'</span>';
    var aria=g.name+', '+(cur==null?'belum diisi hari ini':bigNum+' '+g.unit)
      +(detailAria?', '+detailAria:'')+', '+trendAria(curRange,prev,pd.label);
    return '<button type="button" class="ubox" data-go="monitoring-utility" aria-label="'+esc(aria)+'">'
      +chip(g.icon,g.cls)+'<span class="ubox-name">'+g.name+'</span>'+big+detailHtml
      +trendHtml(curRange,prev,pd.label,true)+'</button>'}).join('');
  Array.prototype.forEach.call($('uboxList').querySelectorAll('[data-go]'),function(b){b.addEventListener('click',function(){go('monitoring-utility')})});
}

function renderRoleHome(){
  var card=$('overviewCard');
  var role=ME?ME.role:'';
  var showOv=['management','spv','shiftleader','admin','administrator'].indexOf(role)>-1&&DATA.overview;
  if(card)card.hidden=!showOv;
  var r7=$('report7Card');if(r7)r7.hidden=!!showOv;
  var hero=$('repHero');
  if(!showOv){if(hero&&!hero.innerHTML)hero.innerHTML='<p class="hero-label">Laporan</p><p class="hero-sub">Memuat angka laporan…</p>';return}
  var o=DATA.overview;
  var basisLabel=o.comparison_label||'periode yang sama bulan lalu';
  function delta(cur,prev){
    if(!prev)return'Belum ada pembanding bulan lalu';
    var d=(cur-prev)/prev*100;
    return (d>=0?'Naik ':'Turun ')+Math.abs(d).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1})
      +'% dibanding '+basisLabel}
  var bulanNama=BULAN_PANJANG[+today().slice(5,7)-1]+' '+today().slice(0,4);
  var ctx=$('repContext');
  if(ctx)ctx.textContent='Laporan · '+bulanNama+' · '+o.meters_today+' dari '+o.meters_total+' meter terisi hari ini';
  if(hero)hero.innerHTML='<p class="hero-label">Biaya utility bulan ini</p>'
    +'<p class="hero-num num">'+rp(o.utility_month)+'</p>'
    +'<p class="hero-sub">'+esc(delta(o.utility_current_range!=null?o.utility_current_range:o.utility_month,o.utility_prev_month))
    +'. Hari ini '+rp(o.utility_today)+'.</p>';
  var tiles=[
    ['POC bulan ini',num(o.poc_month)+' pcs','Hari ini '+(o.poc_today?num(o.poc_today)+' pcs':'belum diisi')],
    ['Biaya per 1.000 pcs',o.cost_per_1000pcs==null?'—':rpShort(o.cost_per_1000pcs),
      o.cost_per_1000pcs==null?('baru '+(o.ratio_days_used||0)+' hari lengkap'):((o.ratio_days_used||0)+' hari lengkap · '+rp(o.cost_per_1000pcs))],
    ['Sparepart disetujui',rpShort(o.sparepart_approved_month),
      delta(o.sparepart_current_range!=null?o.sparepart_current_range:o.sparepart_approved_month,o.sparepart_prev_month)]];
  $('ovGrid').innerHTML=tiles.map(function(t){
    return'<div class="ovtile"><div class="l">'+esc(t[0])+'</div><div class="v num">'+esc(t[1])+'</div><div class="s">'+esc(t[2])+'</div></div>'}).join('');
  var strip=$('ovStrip');
  if(strip)strip.innerHTML='Nilai stok <b>'+rp(o.stock_value||0)+'</b> · '+num(o.materials_empty_stock)
    +' habis, '+num(o.materials_low_stock||0)+' menipis · kalibrasi bulan ini '
    +num(o.calibration_month||0)+' alat · status input '+o.meters_today+'/'+o.meters_total+' meter'
    +(o.poc_today?', POC terisi':', POC belum diisi');
  var ms=o.meters||[];
  var bDays=(o.compare_basis&&o.compare_basis.days)||'';
  $('ovMeters').innerHTML=ms.length?'<h2 class="subhead">Biaya per meter bulan ini</h2>'
    +'<p class="daycap">Angka kecil di kanan: bulan lalu, tanggal 1–'+bDays+'.</p>'
    +ms.map(function(m){
      return '<div class="meterrow"><div><b>'+esc(m.id?meterLabel(m.id,m.name):namaTampil(m.name))+'</b>'
        +'<div class="m2">'+num(m.usage)+' '+esc(unitLabel(m.unit))+'</div></div>'
        +'<div class="mv num">'+rp(m.cost)+'<small>'+rp(m.prev_month_cost)+'</small></div></div>'}).join(''):'';
  var last14=(o.days30||[]).slice(-14);
  var days=last14.map(function(d){return d.date});
  var totals={};last14.forEach(function(d){totals[d.date]=d.utility_cost});
  var withData=days.filter(function(k){return totals[k]!=null});
  if(withData.length>=2){
    var ch=barChart(days,totals,$('ovChart'),'ov');
    $('ovChart').innerHTML=ch.svg;bindChart($('ovChart'),'ov');
    $('ovDetail').innerHTML=chartDetailHtml('ov',chartState.ov.sel);
    $('ovCaption').textContent=ch.caption;
  }else if(withData.length===1){var d1=withData[0];
    $('ovChart').innerHTML='<p class="empty">Biaya utility: 1 hari terisi, '+tgl(d1)+' — '+rp(totals[d1])+', dari '+days.length+' hari ('+rentangLabel(days[0],days[days.length-1])+').</p>';
    $('ovDetail').innerHTML='';$('ovCaption').textContent=''}
  else{$('ovChart').innerHTML='<p class="empty">Belum ada data biaya utility '+days.length+' hari ('+rentangLabel(days[0],days[days.length-1])+').</p>';
    $('ovDetail').innerHTML='';$('ovCaption').textContent=''}
}
function heroHtml(label,numHtml,sub,actHtml){
  return '<p class="hero-label">'+esc(label)+'</p>'
    +'<p class="hero-num num">'+numHtml+'</p>'
    +(sub?'<p class="hero-sub">'+sub+'</p>':'')
    +(actHtml?'<div class="hero-act">'+actHtml+'</div>':'');
}
function actBtn(goTarget,text,primary){
  return '<button class="btn'+(primary?'':' secondary')+'" type="button" data-go="'+goTarget+'">'+esc(text)+'</button>';
}
function renderBeranda(){
  var td=today(),h=witaParts().hour;
  var salam=h<11?'Selamat pagi':(h<15?'Selamat siang':(h<19?'Selamat sore':'Selamat malam'));
  var first=((ME&&(ME.name||ME.username))||'').split(' ')[0];
  $('greetTitle').textContent=salam+(first?', '+first:'');
  $('crumbDate').textContent=HARI[parseD(td).getDay()]+', '+tgl(td)+' · Plant Banjarmasin';
  var metersToday={};DATA.utility.filter(function(x){return x.date===td}).forEach(function(x){metersToday[x.meter_id]=1});
  var allIds=DATA.meters.map(function(m){return m.id});
  var nToday=allIds.filter(function(id){return metersToday[id]}).length;
  var belumMeter=DATA.meters.filter(function(m){return !metersToday[m.id]})
    .map(function(m){return meterLabel(m.id,m.name)});
  var pocToday=DATA.poc.filter(function(x){return x.date===td})[0];
  var lastPoc=DATA.poc.slice().sort(function(a,b){return a.date<b.date?1:-1})[0]||null;
  var pocTelat=!pocToday&&lastPoc&&ageDays(lastPoc.date)>=2;
  var pend=pendingList();
  var pill=$('opPill');
  if(pill){var ok=allIds.length>0&&nToday===allIds.length;
    pill.hidden=!ok;pill.className='op-pill';
    pill.innerHTML=ICON2.circleCheck+'Operasional'}
  var role=ME?ME.role:'',hero=$('heroCard'),extra=$('homeExtra'),grid=$('homeGrid');
  var month=td.slice(0,7);
  var apprMonth=DATA.issues.filter(function(x){return x.status==='APPROVED'&&(x.date||'').slice(0,7)===month});
  var apprAmt=apprMonth.reduce(function(a,x){return a+x.amount},0);
  var st=stockStats();
  var lengkapSub=(belumMeter.length?'Belum diisi: '+esc(belumMeter.join(', '))+'. ':'Semua meter terisi hari ini. ')
    +(pocToday?'POC terisi '+num(pocToday.pcs)+' pcs.':(pocTelat?'POC terlambat, terakhir '+tglShort(lastPoc.date)+' ('+ageLabel(lastPoc.date)+').':'POC belum diisi hari ini.'));
  extra.innerHTML='';grid.hidden=false;
  if(role==='operator'||role==='shiftleader'){
    var target=belumMeter.length?'utility-input':(!pocToday?'poc':'monitoring-utility');
    var targetTxt=belumMeter.length?'Input Utility':(!pocToday?'Input POC':'Lihat Monitoring Utility');
    hero.innerHTML=heroHtml('Kelengkapan input hari ini',
      nToday+'/'+allIds.length+' <small>meter</small>',lengkapSub,
      actBtn(target,targetTxt,true)
      +(role==='shiftleader'?actBtn('monitoring-utility','Monitoring Utility',false):''));
    if(role==='shiftleader'){
      var biayaHari=DATA.utility.filter(function(x){return x.date===td}).reduce(function(a,x){return a+effCost(x)},0);
      var adaBiaya=DATA.utility.some(function(x){return x.date===td});
      extra.innerHTML='<p class="sumline">Biaya utility hari ini <b>'+(adaBiaya?rp(biayaHari):'belum ada data')
        +'</b> · <button class="link" type="button" data-go="laporan" style="min-height:44px;padding:0 2px">Lihat Laporan</button></p>';
    }
  }else if(role==='spv'||role==='admin'||role==='administrator'){
    var o=DATA.overview;
    if(role==='administrator'){
      var q=attentionQueue();
      var inputTelat=q.groups.filter(function(g){return g.kind==='input_terlambat'})
        .reduce(function(a,g){return a+g.count},0);
      hero.innerHTML=heroHtml('Kesehatan data dan akun',
        num(inputTelat)+' <small>input terlambat</small>',
        esc(nToday+'/'+allIds.length+' meter terisi hari ini. '+(pocToday?'POC terisi.':'POC belum diisi.')
          +' Sparepart menunggu '+pend.length+' permintaan.'),
        actBtn('pengguna','Buka Pengguna',true)+actBtn('pengaturan','Pengaturan',false));
    }else if(o){
      hero.innerHTML=heroHtml('Biaya utility hari ini',rp(o.utility_today),
        esc(o.meters_today+' dari '+o.meters_total+' meter terisi. POC '
          +(o.poc_today?num(o.poc_today)+' pcs hari ini.':'belum diisi hari ini.')),
        actBtn('laporan','Lihat Laporan',true));
    }else{
      hero.innerHTML=heroHtml('Kelengkapan input hari ini',nToday+'/'+allIds.length+' <small>meter</small>',
        lengkapSub,actBtn('laporan','Lihat Laporan',true));
    }
    extra.innerHTML='<p class="sumline">Sparepart bulan ini: disetujui <b>'+rp(apprAmt)+'</b> · menunggu <b>'
      +pend.length+' permintaan</b> · <button class="link" type="button" data-go="sparepart-riwayat?status=menunggu" style="min-height:44px;padding:0 2px">Riwayat Pemakaian</button></p>';
  }else if(role==='sparepart'){
    grid.hidden=true;
    if(pend.length){
      var nilai=pend.reduce(function(a,x){return a+(x.amount||0)},0);
      var tertua=pend.slice().sort(function(a,b){return a.date<b.date?-1:1})[0];
      hero.innerHTML=heroHtml('Antrean persetujuan, Gudang 4000',
        num(pend.length)+' <small>pemakaian menunggu</small>',
        esc('Nilai '+rp(nilai)+', tertua '+tgl(tertua.date)+'.'),
        actBtn('sparepart-riwayat?status=menunggu','Buka antrean',true));
    }else{
      hero.innerHTML=heroHtml('Keadaan stok, Gudang 4000',
        num(st.empty)+' <small>material stok habis</small>',
        esc('Tidak ada pemakaian menunggu persetujuan. '+num(st.low)+' material menipis.'),
        actBtn('sparepart-input','Barang Masuk',true));
    }
    var lastIn=(DATA.stockIns||[]).slice().sort(function(a,b){return b.id-a.id}).slice(0,3);
    extra.innerHTML='<p class="sumline">Stok: <b>'+num(st.empty)+' habis</b> · '+num(st.low)
      +' menipis · nilai stok <b>'+rp(st.value)+'</b> · <button class="link" type="button" data-go="sparepart" style="min-height:44px;padding:0 2px">Stok Sparepart</button></p>'
      +(lastIn.length?'<div class="card"><h2>Barang masuk terakhir</h2><div class="hist">'
        +lastIn.map(function(x){return '<div class="row"><div class="main"><strong>'+esc(namaTampil(x.material))
          +'</strong><div class="meta">'+tgl(x.date)+'</div></div><div class="rowside"><div class="amt">+'
          +num(x.qty)+'</div></div></div>'}).join('')
        +'</div><button class="btn secondary small" type="button" data-go="riwayat-barang-masuk">Riwayat Barang Masuk</button></div>':'');
  }else if(role==='management'){
    var om=DATA.overview;
    if(om&&om.cost_per_1000pcs!=null){
      hero.innerHTML=heroHtml('Biaya per 1.000 pcs bulan ini',rp(om.cost_per_1000pcs),
        esc('Biaya utility bulan ini '+rp(om.utility_month)+' dari '+(om.ratio_days_used||0)+' hari lengkap.'),
        actBtn('laporan','Lihat Laporan',true));
    }else if(om){
      hero.innerHTML=heroHtml('Biaya utility bulan ini',rp(om.utility_month),
        esc('Biaya per 1.000 pcs belum bisa dihitung: baru '+(om.ratio_days_used||0)+' hari lengkap (POC dan kelima meter).'),
        actBtn('laporan','Lihat Laporan',true));
    }else{
      hero.innerHTML=heroHtml('Keadaan plant hari ini',nToday+'/'+allIds.length+' <small>meter terisi</small>',
        lengkapSub,actBtn('laporan','Lihat Laporan',true));
    }
    if(om)extra.innerHTML='<p class="sumline">POC bulan ini <b>'+num(om.poc_month)+' pcs</b> · sparepart disetujui <b>'
      +rp(om.sparepart_approved_month)+'</b> · nilai stok <b>'+rp(om.stock_value||0)+'</b></p>';
  }
  renderRoleHome();
  renderUtilBoxes();
  renderAlerts();
  Array.prototype.forEach.call(document.querySelectorAll('[data-screen="beranda"] [data-go]'),function(b){
    if(!b._goBound){b._goBound=1;b.addEventListener('click',function(){go(b.getAttribute('data-go'))})}});
}

function renderUtility(){
  var td=today(),over=[];
  var states=DATA.meters.map(function(m){return meterStatus(m,td)});
  var nTelat=DATA.meters.filter(function(m){return isStaleMeter(m.id)}).length;
  var nMiss=states.filter(function(st){return st.state==='miss'}).length;
  var lasts=DATA.meters.map(function(m){var l=lastOfMeter(m.id);return l?l.date:null}).filter(Boolean).sort();
  var sumEl=$('monUtilSum');
  if(sumEl)sumEl.innerHTML=nMiss
    ?'<b>'+nMiss+' dari '+DATA.meters.length+' meter belum diisi hari ini</b>'
      +(nTelat?', '+nTelat+' di antaranya terlambat':'')
      +(lasts.length?'. Data terakhir '+tgl(lasts[lasts.length-1])+' ('+ageLabel(lasts[lasts.length-1])+').':'.')
    :'<b>Semua meter terisi hari ini.</b>';
  var semuaSama=nMiss===DATA.meters.length&&DATA.meters.length>0;
  $('meterCards').innerHTML=DATA.meters.map(function(m){
    var st=meterStatus(m,td);
    if(st.over)over.push(meterLabel(m.id,m.name)+' ('+Math.round(st.pct)+'% dari batas '+num(st.limit)+' '+st.limitUnit+')');
    var big,sub,meta,pill='';
    var lastAny=lastOfMeter(m.id);
    var tglTerakhir=lastAny?('Data terakhir '+tgl(lastAny.date)+' ('+ageLabel(lastAny.date)+')'):'Belum pernah ada data';
    if(st.state==='miss'){
      big='—';sub=st.limit>0?'Batas harian '+num(st.limit)+' '+st.limitUnit:'';
      var terlambat=!lastAny||ageDays(lastAny.date)>=2;
      meta=tglTerakhir+(lastAny?(', '+(m.id===GAS_ID?num(gasKgOf(lastAny))+' kg':num(lastAny.value)+' '+unitLabel(m.unit))):'');
      pill='<span class="pill '+(terlambat?'bad':'wait')+'">'+(terlambat?'Terlambat':'Belum diisi hari ini')+'</span>';
    }else if(m.id===GAS_ID){
      var kg=gasKgOf(st.today);
      big=num(kg)+' <small>kg</small>';
      sub=limitLine(st);
      meta=tglTerakhir+', '+num(gasMmbtuOf(st.today))+' MMBtu, biaya '+rp(effCost(st.today));
    }else{
      big=num(usageDisp(m,st.today))+' <small>'+esc(unitLabel(m.unit))+'</small>';sub=st.state==='baseline'?'Pemakaian dihitung dari angka berikutnya':limitLine(st);
      meta=tglTerakhir+', '+(st.today.usage_only?'pemakaian tercatat '+num(st.usage)+' '+unitLabel(m.unit):'angka meter '+num(st.today.value)+' '+unitLabel(m.unit))+', biaya '+rp(st.today.cost);
    }
    var prog=st.limit>0?'<span class="progress" role="progressbar" aria-label="Pemakaian '+esc(meterLabel(m.id,m.name))+' terhadap batas harian" aria-valuemin="0" aria-valuemax="100" aria-valuenow="'+Math.round(Math.min(st.pct||0,100))+'"><i class="bar '+st.barCls+'" style="width:'+Math.min(st.pct||0,100)+'%"></i></span>':'';
    if(st.state!=='miss')pill='<span class="pill '+st.pillCls+'">'+esc(st.label)+'</span>';
    if(semuaSama)pill='';
    var mic={4:['zap','cat-listrik'],5:['zap','cat-listrik'],1:['droplets','cat-air'],2:['flame','cat-gas'],3:['fuel','cat-solar']}[m.id]||['gauge','cat-util'];
    return'<button type="button" class="mcard" data-meter="'+m.id+'" aria-pressed="'+(m.id===selMeter)+'" aria-label="'+esc(meterLabel(m.id,m.name)+', '+st.label+', '+tglTerakhir)+'">'
      +chip(mic[0],mic[1])
      +'<span class="mcard-main"><span class="mcard-top"><b>'+esc(meterLabel(m.id,m.name))+'</b>'+pill+'</span>'
      +'<span class="mcard-big num'+(st.state==='miss'?' miss':'')+'">'+big+'</span>'+(sub?'<span class="mcard-sub">'+esc(sub)+'</span>':'')
      +prog+(meta?'<span class="mcard-meta num">'+esc(meta)+'</span>':'')+'</span></button>';
  }).join('');
  Array.prototype.forEach.call($('meterCards').querySelectorAll('[data-meter]'),function(b){
    b.addEventListener('click',function(){selMeter=+b.getAttribute('data-meter');renderUtility()})});
  var m=DATA.meters.filter(function(x){return x.id===selMeter})[0];
  $('trendTitle').textContent='Tren 7 hari ('+rentangLabel(last7Dates()[0],last7Dates()[6])+'), '+(m?meterLabel(m.id,m.name):'');
  $('trendBox').innerHTML=trendChart(selMeter);
  var al=$('limitAlert');
  if(over.length){al.hidden=false;al.textContent='Lewat batas hari ini: '+over.join(', ')+'. Periksa pemakaian sebelum mengisi angka berikutnya.'}
  else al.hidden=true;
}
function renderPocSummary(){
  var td=today();
  var pT=DATA.poc.filter(function(x){return x.date===td})[0];
  var pY=DATA.poc.filter(function(x){return x.date<td}).sort(function(a,b){return a.date<b.date?1:-1})[0];
  var rowsT=DATA.utility.filter(function(x){return x.date===td});
  var costT=rowsT.reduce(function(a,x){return a+effCost(x)},0);
  var el=$('pocSummary');if(!el)return;
  if(!pT){el.innerHTML='<p class="empty">POC hari ini belum diisi.</p>';return}
  var lengkap=rowsT.length>=DATA.meters.length&&DATA.meters.length>0;
  var per=pT.pcs>0&&lengkap?costT/(pT.pcs/1000):null;
  var d=pY&&pY.pcs?((pT.pcs-pY.pcs)/pY.pcs*100):null;
  el.innerHTML='<dl class="kv"><dt>Hasil produksi hari ini</dt><dd>'+num(pT.pcs)+' pcs</dd>'
    +'<dt>'+(pY&&pY.date===shiftDay(td,-1)?'Dibanding kemarin':'Dibanding '+tglShort(pY?pY.date:td))+'</dt><dd>'+(d==null?'Belum ada pembanding':(d>=0?'Naik ':'Turun ')+Math.abs(d).toLocaleString('id-ID',{maximumFractionDigits:1})+'%')+'</dd>'
    +'<dt>Biaya per 1.000 pcs</dt><dd>'+(per==null?('— (baru '+rowsT.length+' dari '+DATA.meters.length+' meter tercatat hari ini)'):rp(per))+'</dd></dl>';
}
var REPORT7=[],histLimit={u:6,p:20,s:20},stockLimit=30;
/* Daftar-kartu laporan <=430px (spec 1.2): angka ringkas 2 desimal di daftar,
   nilai penuh di aria-label + tabel >=431px + panel detail grafik. */
function dayRowUtil(r){
  var d=parseD(r.date),hari=HARI[d.getDay()]+(r.date===today()?' · hari ini':'');
  if(r.cost==null)return '<div class="dayrow emptyrow"><span><span class="dotwarn" aria-hidden="true"></span>'
    +tglShort(r.date)+' · Belum diisi</span></div>';
  return '<div class="dayrow"><span class="d1">'+tglShort(r.date)+'</span>'
    +'<span class="v1" aria-label="'+esc(rp(r.cost))+'">'+rpShort(r.cost)+'</span>'
    +'<span class="d2">'+esc(hari)+'</span>'
    +'<span class="v2">'+(r.pcs==null?'POC belum diisi':num(r.pcs)+' pcs')+'</span></div>';
}
function renderReport7(){
  var days14=[];for(var i=13;i>=0;i--)days14.push(shiftDay(today(),-i));
  var rows14=days14.map(function(dt){
    var rows=DATA.utility.filter(function(x){return x.date===dt});
    var cost=rows.length?rows.reduce(function(a,x){return a+effCost(x)},0):null;
    var poc=DATA.poc.filter(function(x){return x.date===dt})[0];
    return{date:dt,cost:cost,pcs:poc?poc.pcs:null};
  });
  var days=last7Dates();
  REPORT7=rows14.slice(-7);
  var tercatat=REPORT7.filter(function(r){return r.cost!=null}).length;
  var totCost=REPORT7.reduce(function(a,r){return a+(r.cost||0)},0);
  var totPcs=REPORT7.reduce(function(a,r){return a+(r.pcs||0)},0);
  var totIssue=pendingList().reduce(function(a,x){return a+x.amount},0);
  var role=ME?ME.role:'';
  var showOv=['management','spv','shiftleader','admin','administrator'].indexOf(role)>-1&&DATA.overview;
  var hero=$('repHero');
  if(hero&&!showOv)hero.innerHTML='<p class="hero-label">Total biaya utility 7 hari</p>'
    +'<p class="hero-num num">'+rp(totCost)+'</p>'
    +'<p class="hero-sub">'+tercatat+' dari 7 hari terisi · POC '+num(totPcs)+' pcs.</p>';
  var ctx=$('repContext');
  if(ctx&&!showOv)ctx.textContent='Laporan · 7 hari terakhir ('+rentangLabel(days[0],days[6])+')';
  $('reportSummary').innerHTML='<dl class="kv"><dt>Total biaya utility 7 hari</dt><dd>'+rp(totCost)+' ('+tercatat+' dari 7 hari terisi)</dd>'
    +'<dt>Total POC 7 hari</dt><dd>'+num(totPcs)+' pcs</dd>'
    +'<dt>Pemakaian menunggu persetujuan</dt><dd>'+(totIssue?rp(totIssue):'Tidak ada')+'</dd></dl>';
  /* Laporan Utility: angka utama + grafik ketuk + tabel 14 hari utuh (K9) */
  var totals={};rows14.forEach(function(r){totals[r.date]=r.cost});
  var terisi14=rows14.filter(function(r){return r.cost!=null});
  var tot14=terisi14.reduce(function(a,r){return a+r.cost},0);
  var uhero=$('repUtilHero');
  if(uhero)uhero.innerHTML='<p class="hero-label">Biaya utility 14 hari</p>'
    +'<p class="hero-num num">'+rp(tot14)+'</p>'
    +'<p class="hero-sub">'+terisi14.length+' dari 14 hari terisi ('+rentangLabel(days14[0],days14[13])+'). Hari kosong berarti belum diisi, bukan Rp0.</p>';
  var chartBox=$('repUtilChart');
  if(chartBox){
    if(terisi14.length>=2){
      var ch=barChart(days14,totals,chartBox,'repUtil');
      chartBox.innerHTML=ch.svg;bindChart(chartBox,'repUtil');
      $('repUtilDetail').innerHTML=chartDetailHtml('repUtil',chartState.repUtil.sel);
      $('repUtilCaption').textContent=ch.caption;
    }else if(terisi14.length===1){
      chartBox.innerHTML='<p class="empty">Biaya utility: 1 hari terisi, '+tgl(terisi14[0].date)+' — '+rp(terisi14[0].cost)+', dari 14 hari ('+rentangLabel(days14[0],days14[13])+').</p>';
      $('repUtilDetail').innerHTML='';$('repUtilCaption').textContent='';
    }else{
      chartBox.innerHTML='<p class="empty">Belum ada data biaya utility 14 hari ('+rentangLabel(days14[0],days14[13])+').</p>';
      $('repUtilDetail').innerHTML='';$('repUtilCaption').textContent='';
    }
  }
  $('repTitle').textContent='Biaya per hari, 14 hari ('+rentangLabel(days14[0],days14[13])+')';
  var totPcs14=rows14.reduce(function(a,r){return a+(r.pcs||0)},0);
  $('reportTable').innerHTML='<p class="daycap">14 hari terakhir · biaya dalam rupiah, POC dalam pcs. Ketuk batang grafik untuk nilai penuh per hari.</p>'
    +'<div class="daylist">'+rows14.map(dayRowUtil).join('')
    +'<div class="daytotal"><span>Total 14 hari · '+terisi14.length+' terisi</span><span class="num" aria-label="'+esc(rp(tot14))+'">'
    +(tot14>=1e9?rpShort(tot14):rp(tot14))+'</span></div>'
    +'<p class="daycap" style="margin-top:8px">Total POC 14 hari: '+num(totPcs14)+' pcs.</p></div>'
    +'<div class="reptable"><table class="rep"><caption class="sr-only">Biaya utility per hari, 14 hari</caption><thead><tr><th>Tanggal</th><th class="n">Biaya utility</th><th class="n">POC</th></tr></thead><tbody>'
    +rows14.map(function(r){return'<tr><td>'+tglShort(r.date)+(r.date===today()?' (hari ini)':'')+'</td><td class="n">'+(r.cost==null?'Belum diisi':rp(r.cost))+'</td><td class="n">'+(r.pcs==null?'Belum diisi':num(r.pcs))+'</td></tr>'}).join('')
    +'<tr class="total"><td>Total 14 hari ('+terisi14.length+' hari terisi)</td><td class="n">'+rp(tot14)+'</td><td class="n">'+num(totPcs14)+'</td></tr>'
    +'</tbody></table></div>';
}
function issueStatusLabel(r){
  var label={PENDING:'Menunggu persetujuan',APPROVED:'Disetujui',REJECTED:'Ditolak'}[r.status];
  if(label)return label;
  return'Status: '+r.status;
}
function issueHay(r){
  var mat=DATA.materials.filter(function(m){return m.id===r.material_id})[0];
  return [r.material||'',mat?mat.code:'',mat?mat.name:'',namaTampil(r.material||''),
    r.date||'',tgl(r.date||''),r.requested_by||'',r.approved_by||'',
    r.reason||'',r.job_ref||'',issueStatusLabel(r)].join(' ');
}
function issueRowHtml(r){
  var mat=DATA.materials.filter(function(m){return m.id===r.material_id})[0];
  var u=mat?unitLabel(mat.unit):'';
  var nama=namaTampil(r.material||(mat?mat.name:''))||('Material '+r.material_id);
  var label=issueStatusLabel(r);
  var pillCls=label==='Disetujui'?'ok':(label==='Ditolak'?'bad':(label==='Menunggu persetujuan'?'wait':'neutral'));
  var alasan=String(r.reason||'');
  var ref=String(r.job_ref||'');
  if(/^ors$/i.test(alasan.trim()))alasan='';
  if(/^ors$/i.test(ref.trim()))ref='';
  var aktor='Diminta '+esc(r.requested_by||'—');
  if(r.status==='APPROVED'&&r.approved_by&&!/^ors/i.test(String(r.approved_by)))aktor+=', disetujui '+esc(r.approved_by);
  else if(r.status==='REJECTED'&&r.approved_by&&!/^ors/i.test(String(r.approved_by)))aktor+=', ditolak '+esc(r.approved_by);
  else if(r.status==='APPROVED')aktor+=', impor data lama — penyetuju tidak tercatat';
  var meta=[tgl(r.date),num(r.qty)+(u?' '+u:'')].join(' · ');
  if(alasan)meta+=', '+esc(alasan);
  if(ref)meta+=', '+esc(ref);
  if(r.stock_override)meta+=', persetujuan khusus: '+esc(r.override_reason||'');
  var harga=r.amount_known?'':', — harga satuan belum ditetapkan saat permintaan dibuat';
  return'<div class="row"><div class="main"><strong>'+esc(nama)+'</strong>'
    +'<div class="meta">'+meta+'</div>'
    +'<div class="meta">'+aktor+harga+'</div></div>'
    +'<div class="rowside"><div class="amt">'+amtLabel(r)+'</div>'
    +'<span class="pill '+pillCls+'">'+esc(label)+'</span>'+approveButtons(r)+'</div></div>';
}
function renderHistory(){renderStockSummary();renderAlertPage();renderRepSections();
  var q=($('uSearch').value||'').trim();
  var u=sortedDesc(DATA.utility,'date').filter(function(r){return!q||cocokCari(meterLabel(r.meter_id,r.name)+' '+tgl(r.date)+' '+r.date,q)});
  $('uHistory').innerHTML=u.length?u.slice(0,histLimit.u).map(function(r){
    var amt,meta2;
    var hm=DATA.meters.filter(function(x){return x.id===r.meter_id})[0];
    if(r.meter_id===GAS_ID){var kg=gasKgOf(r);
      amt=num(kg)+' kg';
      meta2=num(gasMmbtuOf(r))+' MMBtu, '+rp(effCost(r));
    }else{amt=num(usageDisp(hm,r))+' '+esc(unitLabel(r.unit));meta2=rp(r.cost)}
    return'<div class="row"><div class="main"><strong>'+esc(meterLabel(r.meter_id,r.name))+'</strong><div class="meta">'+tgl(r.date)+((r.legacy_kg||r.usage_only)?'':', angka meter '+num(r.value)+' '+esc(unitLabel(r.unit)))+'</div></div><div class="rowside"><div class="amt">'+amt+'</div><div class="meta">'+meta2+'</div>'+statusPill(r.status)
      +'<div class="rowact2"><button class="btn secondary small" type="button" data-correct-u="'+r.id+'">Koreksi</button></div></div></div>'}).join(''):(q?kosongCariHtml(q,'Periksa nama meter atau tanggal, contoh: LWBP atau 12 Des.'):'<p class="empty">Belum ada angka meter utility.</p>');
  if(q)bindHapusCari($('uHistory'),'uSearch',renderHistory);
  bindCorrect($('uHistory'));
  $('uMore').hidden=u.length<=histLimit.u;
  var p=sortedDesc(DATA.poc,'date');
  $('pHistory').innerHTML=p.length?p.slice(0,histLimit.p).map(function(r){return'<div class="row"><div class="main"><strong>'+num(r.pcs)+' pcs</strong><div class="meta">'+tgl(r.date)+(r.warning?', '+esc(r.warning):'')+'</div></div><div class="rowside"><div class="amt">'+(r.ton==null?'—':num(r.ton)+' ton')+'</div><div class="rowact2"><button class="btn secondary small" type="button" data-correct-p="'+r.id+'">Koreksi</button></div></div></div>'}).join(''):'<p class="empty">Belum ada data POC.</p>';
  bindCorrect($('pHistory'));
  $('pMore').hidden=p.length<=histLimit.p;
  var sq=($('sSearch').value||'').trim();
  var sAll=DATA.issues.slice().sort(function(a,b){
    return a.date===b.date?b.id-a.id:(a.date<b.date?1:-1)});
  var sFilter=sAll.filter(function(r){
    return issueStatus==='semua'
      ||(issueStatus==='menunggu'&&r.status==='PENDING')
      ||(issueStatus==='disetujui'&&r.status==='APPROVED')
      ||(issueStatus==='ditolak'&&r.status==='REJECTED')});
  var s=sFilter.filter(function(r){return!sq||cocokCari(issueHay(r),sq)});
  var sCount=$('sCount');
  if(sCount)sCount.textContent=sq?(s.length+' hasil untuk \''+sq.slice(0,40)+'\''):(s.length+' pemakaian');
  $('sHistory').innerHTML=s.length?s.slice(0,histLimit.s).map(issueRowHtml).join('')
    :(sq?kosongCariHtml(sq,'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.')
      :(issueStatus!=='semua'
        ?'<div class="emptybox" role="status"><b>Tidak ada pemakaian '+({menunggu:'menunggu persetujuan',disetujui:'disetujui',ditolak:'ditolak'}[issueStatus])+'.</b>'
          +'<br><button class="btn secondary small" type="button" data-lihat-semua>Lihat semua</button></div>'
        :'<p class="empty">Belum ada permintaan pemakaian.</p>'));
  if(sq)bindHapusCari($('sHistory'),'sSearch',renderHistory);
  Array.prototype.forEach.call($('sHistory').querySelectorAll('[data-lihat-semua]'),function(b){
    b.addEventListener('click',function(){issueStatus='semua';
      Array.prototype.forEach.call(document.querySelectorAll('#issueStatusSeg button'),function(x){
        x.setAttribute('aria-pressed',String(x.getAttribute('data-ist')==='semua'))});
      setUrlState('sparepart-riwayat',{status:'semua'},true);renderHistory()})});
  $('sMore').hidden=s.length<=histLimit.s;
  bindIssueButtons($('sHistory'));
  var stockQ=(($('stockSearch')||{}).value||'').trim();
  var stockAll=DATA.materials.filter(function(m){return!m.inactive});
  var stockFilterList=stockAll.filter(function(m){
    if(m.stock_set===false)return stockFilter==='semua';
    var av=availOf(m);
    return stockFilter==='semua'||(stockFilter==='habis'&&av<=0)||(stockFilter==='menipis'&&av>=1&&av<=5)});
  var stockList=stockFilterList.filter(function(m){
    return!stockQ||cocokCari(m.code+' '+m.name+' '+namaTampil(m.name),stockQ)});
  stockList.sort(function(a,b){return stockQ?skorCari(a.code,a.name,stockQ)-skorCari(b.code,b.name,stockQ)
    ||namaTampil(a.name).localeCompare(namaTampil(b.name))
    :namaTampil(a.name).localeCompare(namaTampil(b.name))});
  var stCount=$('stockCount');
  var stAll=stockStats();
  if(stCount)stCount.textContent=stockQ?(stockList.length+' hasil untuk \''+stockQ.slice(0,40)+'\'')
    :(num(stockList.length)+' material · nilai stok '+rp(stAll.value)+(stAll.belumHarga?' ('+num(stAll.belumHarga)+' belum ada harga satuan)':''));
  $('stockTable').innerHTML=stockList.length?'<div class="stockhead"><span>Material · stok dalam pcs, Gudang 4000</span><span>Tersedia</span></div>'
    +stockList.slice(0,stockLimit).map(function(m){
    var res=DATA.issues.filter(function(x){return x.material_id===m.id&&x.status==='PENDING'&&!x.stock_override}).reduce(function(a,x){return a+x.qty},0);
    var av=availOf(m),u=unitLabel(m.unit);
    var pill=m.stock_set===false?'<span class="pill wait">Stok awal belum ditetapkan</span>'
      :(av<0?'<span class="pill bad">Stok defisit</span>':'');
    var harga=priceValidJs(m)?rp(m.last_price)+' / '+u:'';
    var metaAsli=isAdmin()&&namaTampil(m.name)!==m.name?'<div class="meta">Nama di data induk: '+esc(m.name)+'</div>':'';
    return'<div class="row"><div class="main"><strong>'+esc(namaTampil(m.name))+'</strong><div class="meta">'+esc(m.code)+(res?' · sudah dipesan '+num(res)+' '+esc(u):'')+(m.stock!==av?' · stok tercatat '+num(m.stock)+' '+esc(u):'')+'</div>'+metaAsli+'</div><div class="rowside"><div class="amt'+(av===0?' zero':'')+'">'+num(av)+(u==='pcs'?'':' <span class="unit">'+esc(u)+'</span>')+(av>0&&av<=5?'<span class="lowdot" title="Stok menipis"></span>':'')+'</div>'+(harga?'<div class="meta">'+esc(harga)+'</div>':'')+pill+'</div></div>'}).join('')
    +(stockList.length>stockLimit?'<div class="morewrap"><span class="meta">Menampilkan '+Math.min(stockLimit,stockList.length)+' dari '+num(stockList.length)+' material</span><button class="btn secondary small" type="button" id="stockMore">Tampilkan 30 lagi</button></div>':'')
    :(stockQ?kosongCariHtml(stockQ,'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.')
      :(stockFilter!=='semua'
        ?'<div class="emptybox" role="status"><b>Tidak ada material '+(stockFilter==='habis'?'stok habis':'stok menipis')+'.</b>'
          +'<br><button class="btn secondary small" type="button" data-lihat-semua-stok>Lihat semua</button></div>'
        :'<p class="empty">Belum ada material. Material masuk lewat Barang Masuk oleh Admin Sparepart.</p>'));
  var sm=$('stockMore');if(sm)sm.addEventListener('click',function(){stockLimit+=30;renderHistory()});
  if(stockQ)bindHapusCari($('stockTable'),'stockSearch',renderHistory);
  Array.prototype.forEach.call($('stockTable').querySelectorAll('[data-lihat-semua-stok]'),function(b){
    b.addEventListener('click',function(){stockFilter='semua';
      Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(x){
        x.setAttribute('aria-pressed',String(x.getAttribute('data-sf')==='semua'))});
      setUrlState('sparepart',{filter:'semua'},true);renderHistory()})});
}
async function processIssue(btn,action){
  var id=btn.getAttribute('data-'+action);
  var iss=DATA.issues.filter(function(x){return x.id===+id})[0];
  var verb=action==='approve'?'Setujui':'Tolak';
  var overrideReason='';
  if(action==='approve'&&iss){
    var matA=DATA.materials.filter(function(m){return m.id===iss.material_id})[0];
    if(matA&&matA.stock<iss.qty){
      overrideReason=window.prompt('Stok tercatat '+num(matA.stock)+' '+matA.unit+', diminta '+num(iss.qty)+' '+matA.unit+'. Persetujuan khusus akan membuat stok defisit '+num(matA.stock-iss.qty)+' '+matA.unit+' dan tercatat. Tulis alasan persetujuan khusus (minimal 10 karakter), atau batalkan:','')||'';
      if(overrideReason.trim().length<10){showMsg(btn.closest('#queueList')?'homeMsg':'sMsg','Persetujuan khusus dibatalkan: alasan wajib minimal 10 karakter. Permintaan tetap Menunggu persetujuan.','warn');return}
    }
  }
  if(iss&&!window.confirm(verb+' permintaan '+iss.material+' sebanyak '+num(iss.qty)+'?'+(action==='approve'?' Stok akan berkurang.':'')))return;
  var onHome=!!btn.closest('#queueList');
  try{
    var r=await busy('issue'+id,btn,action==='approve'?'Menyetujui…':'Menolak…',function(){return api('/api/sparepart/issue/'+id+'/'+action,'POST',{override_reason:overrideReason})});
    var txt=action==='approve'?('Permintaan '+r.material+' disetujui. Sisa stok sekarang '+num(r.stock_after)+'.'):('Permintaan '+r.material+' ditolak.');
    await loadAll();
    showMsg(onHome?'homeMsg':'sMsg',txt,'ok');
  }catch(e){showMsg(onHome?'homeMsg':'sMsg',humanErr(e),'err')}
}
function renderPreview(x,saved){
  var lim=LIMITS[x.meter_id]||{v:0,u:unitLabel(x.unit)};
  var usageLim=x.meter_id===GAS_ID?(gasKgOf(x)||0):x.usage;
  var lp=lim.v>0?usageLim/lim.v*100:0;
  var limPill=x.status==='BASELINE'?'<span class="pill wait">Angka awal</span>'
    :lim.v<=0?'<span class="pill neutral">Batas belum ditetapkan</span>'
    :(lp>100?'<span class="pill bad">Lewat batas, '+Math.round(lp)+'%</span>'
    :(lp>=80?'<span class="pill warn">Mendekati batas, '+Math.round(lp)+'%</span>'
    :'<span class="pill ok">Dalam batas, '+Math.round(lp)+'%</span>'));
  var isGas=x.meter_id===GAS_ID,unit=unitLabel(x.unit);
  var rows;
  if(isGas){
    rows='<dt>Pemakaian</dt><dd>'+num(gasKgOf(x))+' kg</dd>'
      +'<dt>Pemakaian laporan</dt><dd>'+num(gasMmbtuOf(x))+' MMBtu</dd>'
      +'<dt>Tarif</dt><dd>'+rp(GAS_PRICE)+'/kg</dd>';
  }else{
    var mm=DATA.meters.filter(function(m){return m.id===x.meter_id})[0];
    rows='<dt>Angka sebelumnya</dt><dd>'+num(x.previous)+' '+esc(unit)+'</dd>'
      +'<dt>Angka saat ini</dt><dd>'+num(x.value)+' '+esc(unit)+'</dd>'
      +'<dt>Pemakaian</dt><dd>'+num(x.usage*(x.multiply>0?x.multiply:1))+' '+esc(unit)+'</dd>'
      +(mm?'<dt>Tarif</dt><dd>'+rpTarif(mm.tariff)+'/'+esc(unit)+'</dd>':'');
  }
  $('uPreview').innerHTML='<h2>'+(saved?'Tersimpan: ':'Pratinjau: ')+esc(meterLabel(x.meter_id,x.name))+', '+tgl(x.date)+'</h2><dl class="kv">'
    +rows
    +'<dt>'+(saved?'Biaya':'Perkiraan biaya')+'</dt><dd>'+rp(effCost(x))+'</dd>'
    +'<dt>Status</dt><dd>'+statusPill(x.status)+'</dd>'
    +'<dt>Batas harian</dt><dd>'+limPill+'</dd></dl>'
    +(x.status==='BASELINE'?'<p class="note-danger">Ini angka awal meter ini, jadi pemakaian hari ini 0. Pemakaian mulai dihitung dari angka meter berikutnya.</p>':'')
    +(x.status==='SUSPECT'?'<p class="note-danger">Pemakaian jauh di atas rata-rata. Periksa lagi angkanya sebelum menyimpan.</p>':'')
    +(lim.v>0&&lp>100?'<p class="note-danger">Pemakaian lewat batas harian. Periksa lagi angkanya sebelum menyimpan.</p>':'');
  $('uPreview').className='preview show';
}
function validDateInput(id,msgId){
  var v=$(id).value;
  function salah(text){
    showMsg(msgId,text,'warn');
    var el=$(id);el.setAttribute('aria-invalid','true');
    el.setAttribute('aria-describedby',msgId);el.focus();return null;
  }
  if(!v)return salah('Tanggal wajib diisi dengan format tanggal/bulan/tahun, contoh 13/12/2026.');
  if(v>today())return salah('Tanggal tidak boleh melebihi hari ini.');
  $(id).removeAttribute('aria-invalid');
  return v;
}
function saveDraft(){try{localStorage.setItem('ess_draft',JSON.stringify({pcs:$('pcs').value,weight:$('weight').value,qty:$('qty').value,reason:$('reason').value,job:$('job').value}))}catch(e){}}
function restoreDraft(){try{var d=JSON.parse(localStorage.getItem('ess_draft')||'{}');['pcs','weight','qty','reason','job'].forEach(function(id){if(d[id])$(id).value=d[id]})}catch(e){}}
['pcs','weight','qty','reason','job'].forEach(function(id){$(id).addEventListener('input',saveDraft)});
$('eyeBtn').addEventListener('click',function(){var p=$('pass');p.type=p.type==='password'?'text':'password';$('eyeBtn').setAttribute('aria-label',p.type==='password'?'Lihat kata sandi':'Sembunyikan kata sandi')});
if($('forgotBtn'))$('forgotBtn').addEventListener('click',function(){
  var p=$('forgotPanel'),buka=p.hidden;
  p.hidden=!buka;$('forgotBtn').setAttribute('aria-expanded',String(buka));});
function loginError(text,kind,focusId){
  showMsg('loginMsg',text,kind||'err');
  ['username','pass'].forEach(function(id){
    var el=$(id);el.setAttribute('aria-invalid','true');
    el.setAttribute('aria-describedby','loginMsg')});
  var f=$(focusId||(!$('username').value.trim()?'username':'pass'));
  if(f)f.focus();
}
['username','pass'].forEach(function(id){
  $(id).addEventListener('input',function(){
    $(id).removeAttribute('aria-invalid');$(id).removeAttribute('aria-describedby')})});
$('loginForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('loginMsg');
  var username=$('username').value.trim().toLowerCase();
  if(!username||!$('pass').value){loginError('NIK dan kata sandi wajib diisi.','warn');return}
  try{await busy('login',$('loginBtn'),'Memeriksa…',async function(){
    var j=await api('/api/login','POST',{username:username,password:$('pass').value});
    T=j.token;ME={username:j.username||username,name:j.name||'',role:j.role,must_change:!!j.must_change_password};localStorage.setItem('ess_t',T);localStorage.setItem('ess_me',JSON.stringify(ME));
    var oldPw=$('pass').value;$('pass').value='';
    ME.must_change=false;setLoggedIn(true);await loadAll();go('beranda');document.body.classList.add('ready')});
  }catch(e){loginError(humanErr(e),'err','pass')}});
Array.prototype.forEach.call(document.querySelectorAll('[data-logout]'),function(b){b.addEventListener('click',async function(){
  try{await api('/api/logout','POST',{})}catch(e){}
  T='';ME=null;localStorage.removeItem('ess_t');localStorage.removeItem('ess_me');setLoggedIn(false);hideMsg('loginMsg')})});
/* material dipilih lewat pencarian (combo), bukan dropdown scroll */

var UORDER=[5,4,1,2,3];
function lastReading(mid,before){
  var rows=DATA.utility.filter(function(r){return r.meter_id===mid&&(!before||r.date<before)})
    .sort(function(a,b){return a.date<b.date?1:-1});
  return rows[0]||null;
}
var USECTIONS=[
 {n:1,title:'Listrik',cls:'cat-listrik',icon:'zap',ids:[4,5]},
 {n:2,title:'Air',cls:'cat-air',icon:'droplets',ids:[1]},
 {n:3,title:'Gas',cls:'cat-gas',icon:'flame',ids:[2]},
 {n:4,title:'Solar',cls:'cat-solar',icon:'fuel',ids:[3]}];
function uFieldLabel(mid){return{4:'Pembacaan WBP',5:'Pembacaan LWBP',1:'Pembacaan Meter Air',2:'Pemakaian Gas',3:'Pemakaian Solar'}[mid]||meterLabel(mid)}
function uUnit(mid){var m=DATA.meters.filter(function(x){return x.id===mid})[0];return m?unitLabel(m.unit):''}
function renderUFields(){
  var wrap=$('uFields');if(!wrap)return;
  var date=($('udate').value||today());
  var keep={};
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-uinput]'),function(i){keep[i.getAttribute('data-uinput')]=i.value});
  var rec=$('uRecorder');
  if(rec)rec.textContent=canInput()?'':'Mode pantau. Peran Anda tidak menginput utility.';
  wrap.innerHTML=USECTIONS.map(function(sec){
    var fields=sec.ids.map(function(mid){
      var m=DATA.meters.filter(function(x){return x.id===mid})[0];if(!m)return'';
      var existing=DATA.utility.filter(function(r){return r.meter_id===mid&&r.date===date})[0];
      var last=lastReading(mid,date);
      var isUsage=(mid===GAS_ID||mid===3);
      var prev=existing?('Pembacaan terakhir '+tglShort(date)+': '+(mid===GAS_ID?num(gasKgOf(existing))+' kg':num(existing.value)+' '+unitLabel(m.unit))+' (terkunci, Koreksi di Riwayat Utility)')
        :(last?('Pembacaan sebelumnya '+tglShort(last.date)+': '+(mid===GAS_ID?num(gasKgOf(last))+' kg':num(last.value)+' '+unitLabel(m.unit))+'; angka tidak boleh lebih kecil.')
          :'Belum ada pembacaan sebelumnya. Isi angka yang terbaca di meter hari ini.');
      var ph=isUsage?('Pemakaian hari ini, '+unitLabel(m.unit)):'Angka yang terbaca di meter';
      var faktor=multOf(m)>1?(' <span class="hint">(selisih × '+num(multOf(m))+' '+unitLabel(m.unit)+')</span>'):'';
      return'<div class="field nomargin" id="ufield_'+mid+'"><label for="u_'+mid+'">'+uFieldLabel(mid)+', '+unitLabel(m.unit)+' <span class="req" aria-hidden="true">*</span>'+faktor+'</label>'
        +'<input id="u_'+mid+'" data-uinput="'+mid+'" type="text" inputmode="decimal" autocomplete="off" placeholder="'+ph+'" aria-required="true" aria-describedby="ucalc_'+mid+'" value="'+esc(keep[mid]||'')+'"'+(existing?' disabled':'')+'>'
        +'<p class="hint">'+esc(prev)+'</p><div class="calc" id="ucalc_'+mid+'"></div></div>';
    }).join('');
    return'<section class="usec '+sec.cls+'" aria-label="'+sec.title+'"><div class="usec-head">'
      +chip(sec.icon,sec.cls,'lg')
      +'<h3>'+sec.title+'</h3><span class="badge-complete badge-wait" id="ubadge_'+sec.n+'">Belum lengkap</span></div>'
      +'<div class="usec-grid'+(sec.ids.length>1?' two':'')+'">'+fields
      +'<div class="consumption" id="ucons_'+sec.n+'"><span class="clabel">Konsumsi</span><span class="cval">—</span></div>'
      +'</div></section>';
  }).join('');
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-uinput]'),function(i){
    i.addEventListener('input',function(){$('uPreview').className='preview';hideMsg('uMsg');uCalc(+i.getAttribute('data-uinput'))})});
  USECTIONS.forEach(function(sec){uCalc(sec.ids[0])});
  var dupNames=DATA.meters.filter(function(m){return DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===date})})
    .map(function(m){return meterLabel(m.id,m.name)});
  var dupMsg=$('uDupMsg');
  if(dupMsg){
    if(dupNames.length){dupMsg.textContent=tgl(date)+' sudah terisi untuk '+dupNames.join(', ')+'. Meter itu terkunci supaya tidak dobel; isi meter yang masih kosong. Salah angka? Koreksi di Riwayat Utility.';dupMsg.className='msg show warn'}
    else dupMsg.className='msg';
  }
  var saveBtn=$('saveUBtn');
  if(saveBtn&&canInput()){var dupLock=dupNames.length>=DATA.meters.length&&DATA.meters.length>0;
    if(dupLock)saveBtn.dataset.dupLock='1';else delete saveBtn.dataset.dupLock;
    saveBtn.disabled=dupLock}
  uValidate();
  if(!canInput()){Array.prototype.forEach.call(wrap.querySelectorAll('input'),function(i){i.disabled=true});
    if($('uSticky'))$('uSticky').hidden=true;if($('previewBtn'))$('previewBtn').hidden=true;
    if($('udate'))$('udate').disabled=true;if($('utime'))$('utime').disabled=true}
}
function uSectionState(sec){
  var date=($('udate').value||today()),parts=[],filled=0,bad=false,totalCost=0;
  sec.ids.forEach(function(mid){
    var m=DATA.meters.filter(function(x){return x.id===mid})[0];if(!m)return;
    var existing=DATA.utility.filter(function(r){return r.meter_id===mid&&r.date===date})[0];
    if(existing){filled++;var eu=mid===GAS_ID?gasKgOf(existing):usageDisp(m,existing);
      parts.push({mid:mid,usage:eu,cost:effCost(existing)});totalCost+=effCost(existing);return}
    var inp=$('u_'+mid);if(!inp||!inp.value.trim()){parts.push({mid:mid,usage:null});return}
    var v=parseID(inp.value);
    if(!isFinite(v)||v<0){bad=true;parts.push({mid:mid,usage:null});return}
    filled++;
    if(mid===GAS_ID){parts.push({mid:mid,usage:v,cost:v*GAS_PRICE});totalCost+=v*GAS_PRICE}
    else if(mid===3){parts.push({mid:mid,usage:v,cost:v*m.tariff});totalCost+=v*m.tariff}
    else{var last=lastReading(mid,date);
      if(last&&!last.usage_only){var raw=v-last.value,usage=raw*multOf(m);
        if(usage<0)bad=true;
        parts.push({mid:mid,usage:usage,cost:usage*m.tariff,prev:last.value,prevDate:last.date,raw:raw,mult:multOf(m),value:v});totalCost+=usage*m.tariff}
      else parts.push({mid:mid,usage:0,cost:0,baseline:true})}
  });
  return{parts:parts,filled:filled,bad:bad,totalCost:totalCost,complete:filled===sec.ids.length&&!bad};
}
function uValidate(){
  var badIds=[];
  UORDER.forEach(function(mid){
    var inp=$('u_'+mid);if(!inp||inp.disabled||!inp.value.trim())return;
    var v=parseID(inp.value),date=$('udate').value||today();
    var last=(mid===GAS_ID||mid===3)?null:lastReading(mid,date);
    var mundur=!!(last&&!last.usage_only&&isFinite(v)&&v<last.value);
    var salah=!isFinite(v)||v<0||mundur;
    var wrap=$('ufield_'+mid),calc=$('ucalc_'+mid);
    if(wrap)wrap.classList.toggle('invalid',salah);
    if(salah){inp.setAttribute('aria-invalid','true');badIds.push(mid)}else{inp.removeAttribute('aria-invalid');inp.setAttribute('aria-describedby','ucalc_'+mid)}
    if(calc)calc.classList.toggle('bad',salah);
    if(mundur&&calc)calc.textContent='Angka lebih kecil dari sebelumnya ('+num(last.value)+' '+uUnit(mid)+', '+tgl(last.date)+'). Periksa angka di meter. Bila meter diganti atau direset, hubungi Administrator — angka ini tidak bisa disimpan.';
    else if(salah&&calc)calc.textContent='Isi dengan angka tidak negatif, contoh 1.234,56.';
  });
  /* Simpan tetap bisa ditekan agar pesan + fokus ke field salah tampil
     (pengiriman diblokir di utilityInputs sebelum request apa pun);
     Pratinjau dinonaktifkan selama ada angka mundur/tidak terbaca. */
  var blokir=badIds.length>0;
  if(canInput()){
    var pb=$('previewBtn');if(pb)pb.disabled=blokir;
  }
  return badIds;
}
function uCalc(mid){
  var sec=USECTIONS.filter(function(x){return x.ids.indexOf(mid)>-1})[0];if(!sec)return;
  var st=uSectionState(sec),badge=$('ubadge_'+sec.n),cons=$('ucons_'+sec.n);
  sec.ids.forEach(function(id){
    var el=$('ucalc_'+id),inp=$('u_'+id);if(!el||!inp)return;
    var part=st.parts.filter(function(x){return x.mid===id})[0];
    if(!inp.value.trim()||inp.disabled){el.textContent='';return}
    if(!part||part.usage==null){el.textContent='Angka tidak terbaca, periksa lagi.';return}
    if(part.usage<0){var last=lastReading(id,$('udate').value||today());
      el.textContent='Angka lebih kecil dari pembacaan sebelumnya'+(last?' ('+num(last.value)+')':'')+'. Periksa kembali.';return}
    el.textContent=part.baseline?'Angka awal, pemakaian dihitung dari angka berikutnya.'
      :(part.mult>1
        ?('Pemakaian ('+num(part.value)+' − '+num(part.prev)+') × '+num(part.mult)+' = '+num(part.usage)+' '+uUnit(id)+', Biaya '+rp(part.cost))
        :('Pemakaian '+num(part.usage)+' '+uUnit(id)+', Biaya '+rp(part.cost)+(id===GAS_ID?', '+num(part.usage*GAS_MMBTU)+' MMBtu':'')));
  });
  if(badge){
    var date2=$('udate').value||today();
    var nTerkunci=sec.ids.filter(function(id){
      return DATA.utility.some(function(r){return r.meter_id===id&&r.date===date2})}).length;
    var nIsi=sec.ids.filter(function(id){var i2=$('u_'+id);return i2&&i2.value.trim()}).length;
    if(st.bad){badge.className='pill bad';badge.textContent='Perlu dicek'}
    else if(nTerkunci===sec.ids.length){badge.className='badge-complete';badge.textContent='Lengkap tercatat'}
    else if(st.complete){badge.className='badge-complete';badge.textContent='Siap disimpan'}
    else if(nTerkunci+nIsi>0){badge.className='badge-complete badge-wait';badge.textContent='Sebagian'}
    else{badge.className='badge-complete badge-wait';badge.textContent='Belum diisi'}
  }
  if(cons){
    var any=st.parts.some(function(x){return x.usage!=null});
    if(!any){cons.innerHTML='<span class="clabel">Konsumsi</span><span class="cval">—</span>';return}
    var tot=st.parts.reduce(function(a,x){return a+(x.usage||0)},0);
    var unit=sec.n===1?'kWh':uUnit(sec.ids[0]);
    var sub='Biaya '+rp(st.totalCost);
    if(sec.n===1)sub='WBP '+num((st.parts[0]||{}).usage)+', LWBP '+num((st.parts[1]||{}).usage)+' kWh, '+sub;
    if(sec.n===3)sub=num(tot*GAS_MMBTU)+' MMBtu, '+sub;
    cons.innerHTML='<span class="clabel">Konsumsi</span><span class="cval num">'+num(tot)+' <small>'+unit+'</small></span><span class="csub">'+esc(sub)+'</span>';
  }
  uValidate();
}
function utilityInputs(){
  var date=validDateInput('udate','uMsg');if(!date)return null;
  var out=[];
  for(var i=0;i<UORDER.length;i++){var mid=UORDER[i],inp=$('u_'+mid);
    if(!inp||inp.disabled||!inp.value.trim())continue;
    var v=parseID(inp.value);
    if(!isFinite(v)||v<0){showMsg('uMsg','Isian '+meterLabel(mid)+' wajib berupa angka tidak negatif.','warn');uValidate();inp.setAttribute('aria-invalid','true');inp.setAttribute('aria-describedby','ucalc_'+mid+' uMsg');inp.focus();return null}
    var lastU=(mid===GAS_ID||mid===3)?null:lastReading(mid,date);
    if(lastU&&!lastU.usage_only&&v<lastU.value){
      showMsg('uMsg',meterLabel(mid)+' lebih kecil dari sebelumnya ('+num(lastU.value)+' '+uUnit(mid)+', '+tgl(lastU.date)+'). Periksa angka di meter; bila meter diganti atau direset, hubungi Administrator.','warn');
      uValidate();inp.setAttribute('aria-invalid','true');inp.setAttribute('aria-describedby','ucalc_'+mid+' uMsg');inp.focus();return null}
    if(DATA.utility.some(function(r){return r.meter_id===mid&&r.date===date})){
      showMsg('uMsg',meterLabel(mid)+' tanggal '+tgl(date)+' sudah terisi, jadi isian ini ditolak supaya tidak dobel. Salah angka? Koreksi di Riwayat Utility.','warn');return null}
    out.push({meter_id:mid,date:date,value:v});}
  if(!out.length){
    showMsg('uMsg','Isi minimal satu meter dulu.','warn');
    var first=null;
    for(var j=0;j<UORDER.length;j++){var cand=$('u_'+UORDER[j]);if(cand&&!cand.disabled){first=cand;break}}
    if(first){first.setAttribute('aria-invalid','true');
      first.setAttribute('aria-describedby','ucalc_'+UORDER[j]+' uMsg');first.focus()}
    return null}
  return out;
}
$('previewBtn').addEventListener('click',async function(){hideMsg('uMsg');var inputs=utilityInputs();if(!inputs)return;
  try{await busy('preview',$('previewBtn'),'Menghitung…',async function(){
    var rows=[];
    for(var i=0;i<inputs.length;i++){var inp=inputs[i];
      rows.push(await api('/api/utility/preview?meter_id='+inp.meter_id+'&date='+inp.date+'&value='+inp.value))}
    renderPreviewList(rows,false)});
  }catch(e){$('uPreview').className='preview';showMsg('uMsg',humanErr(e),'err')}});
function renderPreviewList(rows,saved){
  var el=$('uPreview');el.className='preview show';
  var total=rows.reduce(function(a,x){return a+effCost(x)},0);
  el.innerHTML='<h2>'+(saved?'Tersimpan':'Pratinjau pemakaian')+'</h2><div class="hist">'
    +rows.map(function(x){
      var usage=x.meter_id===GAS_ID?num(gasKgOf(x))+' kg, '+num(gasMmbtuOf(x))+' MMBtu':num(x.usage*(x.multiply>0?x.multiply:1))+' '+unitLabel(x.unit);
      return'<div class="row"><div class="main"><strong>'+esc(meterLabel(x.meter_id,x.name))+'</strong><div class="meta">Pemakaian '+usage+'</div></div><div class="rowside"><div class="amt">'+rp(effCost(x))+'</div>'+statusPill(x.status)+'</div></div>'}).join('')
    +'</div><div class="total-row"><span>Total biaya</span><span>'+rp(total)+'</span></div>';
}
$('utilityForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('uMsg');stampUTime();var inputs=utilityInputs();if(!inputs)return;
  try{
    var previews=[];
    for(var i=0;i<inputs.length;i++){var inp=inputs[i];
      previews.push(await api('/api/utility/preview?meter_id='+inp.meter_id+'&date='+inp.date+'&value='+inp.value))}
    var suspect=previews.filter(function(x){return x.status==='SUSPECT'||effCost(x)>100000000});
    if(suspect.length&&!window.confirm(suspect.length+' pemakaian jauh di atas biasanya. Tetap simpan semua?')){renderPreviewList(previews,false);return}
    var saved=[];
    await busy('utility',$('saveUBtn'),'Menyimpan…',async function(){
      var res=await api('/api/utility/batch','POST',{date:inputs[0].date,time:$('utime').value,readings:inputs.map(function(x){return{meter_id:x.meter_id,value:x.value}})});
      saved=res.saved||[];
      renderPreviewList(saved,true);
      showMsg('uMsg',saved.length+' meter tanggal '+tgl(inputs[0].date)+' tersimpan. Total biaya '+rp(saved.reduce(function(a,x){return a+effCost(x)},0))+'.','ok')});
    await loadAll();
  }catch(e){
    if(e&&(e.code==='UTILITY_DUPLICATE'||e.status===409)){
      showMsg('uMsg',humanErr(e)+' Tidak ada data dobel yang tersimpan.','err');
      try{await loadAll()}catch(_){}
    }else showMsg('uMsg',humanErr(e),'err')}});
function pocValidate(){
  var raw=$('pcs').value.trim(),pcs=parseID(raw,true);
  var wRaw=$('weight').value.trim(),w=wRaw?parseID(wRaw):null;
  var hint=$('pcsHint'),salahPcs=false,salahW=false,msg='';
  if(raw&&(!isFinite(pcs)||pcs<=0||Math.floor(pcs)!==pcs)){
    salahPcs=true;msg='Hasil produksi harus bilangan bulat lebih dari 0 pcs. Periksa angka hasil produksi hari ini.'}
  if(wRaw&&(!isFinite(w)||w<=0)){
    salahW=true;if(!msg)msg='Berat per pcs harus lebih dari 0 kg, atau kosongkan.'}
  if(salahPcs)$('pcs').setAttribute('aria-invalid','true');else $('pcs').removeAttribute('aria-invalid');
  if(salahW)$('weight').setAttribute('aria-invalid','true');else $('weight').removeAttribute('aria-invalid');
  hint.textContent=msg||(isFinite(pcs)&&pcs>0?('Terbaca: '+num(pcs)+' pcs'):'');
  hint.className='info-line'+(msg?' stale-note':'');
  /* Simpan POC tetap bisa ditekan; submit diblokir + pesan bila tidak sah. */
  return !(salahPcs||salahW);
}
['pcs','weight'].forEach(function(id){$(id).addEventListener('input',pocValidate)});
function syncOverride(){
  var wrap=$('overrideWrap');if(!wrap)return;
  var mat=selectedMat(),qty=parseID($('qty').value);
  var res=mat?DATA.issues.filter(function(x){return x.material_id===mat.id&&x.status==='PENDING'&&!x.stock_override})
    .reduce(function(a,x){return a+x.qty},0):0;
  wrap.hidden=!(mat&&isFinite(qty)&&qty>mat.stock-res);
}
if($('qty'))$('qty').addEventListener('input',syncOverride);
$('pocForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('pMsg');
  if(!pocValidate()){showMsg('pMsg','Hasil produksi harus bilangan bulat lebih dari 0 pcs.','warn');return}
  var date=validDateInput('pdate','pMsg');if(!date)return;
  var pcs=parseID($('pcs').value,true);
  if(!isFinite(pcs)||pcs<=0||Math.floor(pcs)!==pcs){showMsg('pMsg','Hasil produksi harus bilangan bulat lebih dari 0 pcs.','warn');return}
  var w=$('weight').value.trim()?parseID($('weight').value):null;
  if(w!==null&&(!isFinite(w)||w<=0)){showMsg('pMsg','Berat per pcs harus lebih dari 0 kg, atau kosongkan.','warn');return}
  try{await busy('poc',$('savePBtn'),'Menyimpan…',async function(){
      var x=await api('/api/poc','POST',{date:date,pcs:pcs,weight:w});
      showMsg('pMsg','POC tanggal '+tgl(x.date)+' tersimpan: '+num(x.pcs)+' pcs'+(x.ton==null?', ton belum terhitung karena berat per pcs kosong.':', setara '+num(x.ton)+' ton.')+(x.warning?' Catatan: '+x.warning+'.':''),x.warning?'warn':'ok');
      $('pcs').value='';$('weight').value='';$('pcsHint').textContent='';saveDraft();pocValidate()});
    await loadAll();
  }catch(e){showMsg('pMsg',humanErr(e),'err')}});
$('issueForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('sMsg');
  var qty=parseID($('qty').value);
  var mat=selectedMat();
  if(!mat){showMsg('sMsg','Pilih material dulu dari hasil pencarian kode/nama.','warn');if($('matSearch'))$('matSearch').focus();return}
  if(!isFinite(qty)||qty<=0){showMsg('sMsg','Jumlah harus lebih dari 0.','warn');return}
  if(mat&&mat.unit==='Pcs'&&Math.floor(qty)!==qty){showMsg('sMsg','Jumlah untuk satuan Pcs harus bilangan bulat.','warn');return}
  var overrideReason=($('issueOverride')||{}).value?$('issueOverride').value.trim():'';
  if(mat){var res=DATA.issues.filter(function(x){return x.material_id===mat.id&&x.status==='PENDING'&&!x.stock_override}).reduce(function(a,x){return a+x.qty},0);
    if(qty>mat.stock-res&&overrideReason.length<10){showMsg('sMsg','Jumlah melebihi stok tersedia '+num(mat.stock-res)+' '+mat.unit+' (stok tercatat '+num(mat.stock)+', sudah dipesan '+num(res)+'). Isi alasan persetujuan khusus, atau kurangi jumlahnya.','warn');return}}
  if(!$('reason').value.trim()||!$('job').value.trim()){showMsg('sMsg','Alasan pengambilan dan referensi pekerjaan wajib diisi.','warn');return}
  try{await busy('issue',$('issueBtn'),'Mengirim…',async function(){
      var x=await api('/api/sparepart/issue','POST',{material_id:mat.id,qty:qty,reason:$('reason').value.trim(),job_ref:$('job').value.trim(),note:$('issueNote').value.trim(),date:$('issueDate').value||today(),override_reason:overrideReason});
      showMsg('sMsg','Permintaan '+x.material+' sebanyak '+num(x.qty)+' terkirim'+(x.amount_known?', nilai '+rp(x.amount):', nilai belum dihitung karena harga satuan belum ditetapkan')+'. Menunggu persetujuan Admin Sparepart.','ok');
      $('qty').value='';$('reason').value='';$('job').value='';$('issueNote').value='';if($('issueOverride'))$('issueOverride').value='';saveDraft()});
    await loadAll();
  }catch(e){showMsg('sMsg',humanErr(e),'err')}});
$('reportForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('rMsg');$('rOut').innerHTML='';
  var date=validDateInput('rdate','rMsg');if(!date)return;
  try{await busy('report',$('repBtn'),'Memuat…',async function(){
    var r=await api('/api/report/daily?date='+date);
    var total=r.utility.reduce(function(a,x){return a+effCost(x)},0);
    var html='<div class="preview show"><h2>Laporan '+tgl(r.date)+'</h2><dl class="kv">'
      +'<dt>Hasil produksi, POC</dt><dd>'+(r.poc?num(r.poc.pcs)+' pcs'+(r.poc.ton==null?'':', '+num(r.poc.ton)+' ton'):'Belum diisi')+'</dd>'
      +'<dt>Meter tercatat</dt><dd>'+r.utility.length+' dari '+DATA.meters.length+' meter</dd></dl></div>';
    html+=r.utility.length?'<div class="hist mt12">'+r.utility.map(function(x){
        var meta,amt;
        if(x.meter_id===GAS_ID){var kg=gasKgOf(x);
          meta='pemakaian '+num(kg)+' kg, '+num(gasMmbtuOf(x))+' MMBtu';
          amt=rp(effCost(x));
        }else{var rm=DATA.meters.filter(function(m){return m.id===x.meter_id})[0];meta='pemakaian '+num(usageDisp(rm,x))+' '+esc(unitLabel(x.unit));amt=rp(x.cost)}
        return'<div class="row"><div class="main"><strong>'+esc(meterLabel(x.meter_id,x.name))+'</strong><div class="meta">'+meta+'</div></div><div class="rowside"><div class="amt">'+amt+'</div>'+statusPill(x.status)+'</div></div>'}).join('')+'</div>'
      +'<div class="total-row"><span>Total biaya utility</span><span>'+rp(total)+'</span></div>'
      :'<p class="empty">Belum ada angka meter utility pada tanggal ini.</p>';
    $('rOut').innerHTML=html;
    if(r.warnings&&r.warnings.length)showMsg('rMsg',r.warnings.join('. ')+'.','warn')});
  }catch(e){showMsg('rMsg',humanErr(e),'err')}});
$('udate').addEventListener('input',function(){$('uPreview').className='preview';hideMsg('uMsg');setUrlState('utility-input',{tanggal:$('udate').value===today()?null:$('udate').value},true);renderUFields()});
if($('resetUBtn'))$('resetUBtn').addEventListener('click',function(){
  var filled=Array.prototype.some.call(document.querySelectorAll('[data-uinput]'),function(i){return i.value.trim()});
  if(filled&&!window.confirm('Kosongkan semua isian utility?'))return;
  Array.prototype.forEach.call(document.querySelectorAll('[data-uinput]'),function(i){i.value=''});
  $('uPreview').className='preview';hideMsg('uMsg');renderUFields()});
$('uSearch').addEventListener('input',function(){histLimit.u=6;renderHistory()});
$('sSearch').addEventListener('input',function(){histLimit.s=20;renderHistory()});
$('stockSearch').addEventListener('input',function(){stockLimit=30;renderHistory()});
$('uMore').addEventListener('click',function(){histLimit.u+=20;renderHistory()});
$('pMore').addEventListener('click',function(){histLimit.p+=20;renderHistory()});
$('sMore').addEventListener('click',function(){histLimit.s+=20;renderHistory()});

/* ===== v1: dialog, koreksi, pengguna, import, pengaturan, audit, export =====
   Kontrak backend v1: /api/config, /api/config/meters/{id}/initial,
   /api/users/{username}/disable|enable|reset-password,
   /api/import/utility|poc|materials (body mentah),
   /api/export/report, /api/audit, koreksi utility/POC.
   Tidak ada data contoh yang ditampilkan sebagai data asli. */
function featureMissing(e,fitur){
  if(e&&(e.status===404||e.status===405))return fitur+' belum tersedia di server. Data tidak diubah.';
  return humanErr(e);
}
var dlgSubmit=null,dlgForce=false;
function openDialog(o){
  $('dlgTitle').textContent=o.title;$('dlgSub').textContent=o.sub||'';
  $('dlgFields').innerHTML=o.fields;$('dlgOk').textContent=o.okLabel||'Simpan';
  hideMsg('dlgMsg');dlgSubmit=o.onSubmit;
  var d=$('dlg');
  if(d.showModal)d.showModal();else d.setAttribute('open','');
  var first=d.querySelector('input,textarea,select');if(first)first.focus();
}
function closeDialog(){var d=$('dlg');dlgForce=false;d.classList.remove('forcefull');$('dlgCancel').hidden=false;if(d.close)d.close();else d.removeAttribute('open');dlgSubmit=null}
$('dlgCancel').addEventListener('click',function(){if(!dlgForce)closeDialog()});
$('dlg').addEventListener('cancel',function(ev){if(dlgForce)ev.preventDefault()});
$('dlgForm').addEventListener('submit',async function(ev){ev.preventDefault();
  if(!dlgSubmit)return;
  try{await busy('dlg',$('dlgOk'),'Menyimpan…',async function(){await dlgSubmit()})}
  catch(e){showMsg('dlgMsg',humanErr(e),'err')}});
function bindCorrect(root){
  if(!root)return;
  Array.prototype.forEach.call(root.querySelectorAll('[data-correct-u]'),function(b){
    b.addEventListener('click',function(){correctUtility(+b.getAttribute('data-correct-u'))})});
  Array.prototype.forEach.call(root.querySelectorAll('[data-correct-p]'),function(b){
    b.addEventListener('click',function(){correctPoc(+b.getAttribute('data-correct-p'))})});
}
function correctUtility(id){
  var r=DATA.utility.filter(function(x){return x.id===id})[0];if(!r)return;
  var unit=unitLabel(r.unit);
  openDialog({title:(r.meter_id===GAS_ID?'Koreksi pemakaian gas':'Koreksi angka meter'),okLabel:'Simpan koreksi',
    sub:meterLabel(r.meter_id,r.name)+', '+tgl(r.date)+', '+(r.meter_id===GAS_ID?'pemakaian sekarang ':'angka sekarang ')+num(r.value)+' '+unit+'. Koreksi tercatat di catatan perubahan.',
    fields:'<div class="field"><label for="dlgVal">'+(r.meter_id===GAS_ID?'Pemakaian yang benar':'Angka meter yang benar')+' ('+esc(unit)+')</label>'
      +'<input id="dlgVal" type="text" inputmode="decimal" value="'+esc(String(r.value).replace('.',','))+'"></div>'
      +'<div class="field"><label for="dlgReason">Alasan koreksi (wajib)</label>'
      +'<textarea id="dlgReason" maxlength="300" placeholder="Alasan koreksi"></textarea></div>',
    onSubmit:async function(){
      var v=parseID($('dlgVal').value),reason=$('dlgReason').value.trim();
      if(!isFinite(v)||v<0)throw new Error('Angka yang benar wajib diisi dengan angka yang wajar.');
      if(reason.length<5)throw new Error('Alasan koreksi wajib diisi, minimal 5 karakter.');
      try{await api('/api/utility/'+id+'/correct','POST',{value:v,reason:reason})}
      catch(e){throw new Error(featureMissing(e,'Koreksi angka meter'))}
      closeDialog();await loadAll();
      showMsg('uMsg','Koreksi '+meterLabel(r.meter_id,r.name)+' tanggal '+tgl(r.date)+' tersimpan.','ok');
    }});
}
function correctPoc(id){
  var r=DATA.poc.filter(function(x){return x.id===id})[0];if(!r)return;
  openDialog({title:'Koreksi POC',okLabel:'Simpan koreksi',
    sub:'POC '+tgl(r.date)+', sekarang '+num(r.pcs)+' pcs. Koreksi tercatat di catatan perubahan.',
    fields:'<div class="field"><label for="dlgPcs">Hasil produksi yang benar (pcs)</label>'
      +'<input id="dlgPcs" type="text" inputmode="numeric" value="'+r.pcs+'"></div>'
      +'<div class="field"><label for="dlgWeight">Berat per pcs (kg, opsional)</label>'
      +'<input id="dlgWeight" type="text" inputmode="decimal" value="'+(r.weight==null?'':esc(String(r.weight).replace('.',',')))+'"></div>'
      +'<div class="field"><label for="dlgReason">Alasan koreksi (wajib)</label>'
      +'<textarea id="dlgReason" maxlength="300" placeholder="Alasan koreksi"></textarea></div>',
    onSubmit:async function(){
      var pcs=parseID($('dlgPcs').value,true),reason=$('dlgReason').value.trim();
      var w=$('dlgWeight').value.trim()?parseID($('dlgWeight').value):null;
      if(!isFinite(pcs)||pcs<=0||Math.floor(pcs)!==pcs)throw new Error('Hasil produksi harus bilangan bulat lebih dari 0 pcs.');
      if(w!==null&&(!isFinite(w)||w<=0))throw new Error('Berat per pcs harus lebih dari 0 kg, atau kosongkan.');
      if(reason.length<5)throw new Error('Alasan koreksi wajib diisi, minimal 5 karakter.');
      try{await api('/api/poc/'+id+'/correct','POST',{pcs:pcs,weight:w,reason:reason})}
      catch(e){throw new Error(featureMissing(e,'Koreksi POC'))}
      closeDialog();await loadAll();
      showMsg('pMsg','Koreksi POC tanggal '+tgl(r.date)+' tersimpan: '+num(pcs)+' pcs.','ok');
    }});
}


function changePasswordDialog(){
  openDialog({title:'Ubah kata sandi',okLabel:'Simpan kata sandi baru',
    sub:'Untuk akun '+(ME?(ME.name||ME.username):'')+'. Kata sandi baru minimal 10 karakter.',
    fields:'<div class="field"><label for="dlgOldPw">Kata sandi sekarang</label><input id="dlgOldPw" type="password" autocomplete="current-password"></div>'
      +'<div class="field"><label for="dlgNewPw">Kata sandi baru</label><input id="dlgNewPw" type="password" autocomplete="new-password" placeholder="Minimal 10 karakter"></div>'
      +'<div class="field"><label for="dlgNewPw2">Ulangi kata sandi baru</label><input id="dlgNewPw2" type="password" autocomplete="new-password" placeholder="Ketik ulang kata sandi baru"></div>',
    onSubmit:async function(){
      var np=$('dlgNewPw').value;
      if(np.length<10)throw new Error('Kata sandi baru minimal 10 karakter.');
      if(np!==$('dlgNewPw2').value)throw new Error('Ulangi kata sandi baru tidak sama.');
      await api('/api/change-password','POST',{old_password:$('dlgOldPw').value,new_password:np});
      closeDialog();
      showMsg('homeMsg','Kata sandi berhasil diubah.','ok');
    }});
}
/* --- Pengguna --- */
function userActive(u){if(u.active!=null)return !!u.active;if(u.is_active!=null)return !!u.is_active;return String(u.status||'active').toLowerCase()!=='inactive'}
async function loadUsers(){
  if(!isAdmin())return;
  try{var j=await api('/api/users');DATA.users=Array.isArray(j)?j:(j.users||[]);hideMsg('usersMsg');renderUsers()}
  catch(e){DATA.users=null;$('usersList').innerHTML='<p class="empty">Daftar pengguna tidak bisa dimuat.</p>';
    showMsg('usersMsg',featureMissing(e,'Manajemen pengguna'),'err')}
}
function renderUsers(){
  var q=(($('usersSearch')||{}).value||'').trim();
  var list=(DATA.users||[]).filter(function(u){return !q||cocokCari((u.name||'')+' '+(u.username||'')+' '+roleName(u.role),q)});
  $('usersList').innerHTML=list.length?list.map(function(u){
    var act=userActive(u),self=(u.username||'')===myId();
    return'<div class="row userrow"><div class="main"><strong>'+esc(u.name||u.username)+'</strong>'
      +'<div class="meta">NIK '+esc(u.username||'—')+', '+esc(roleName(u.role))+(self?', akun Anda':'')+(act?'':', nonaktif')+(u.must_change_password?', belum ganti kata sandi awal':'')+'</div></div>'
      +'<div class="rowside"><div class="rowact2"><button class="btn secondary small" type="button" data-reset="'+esc(u.username)+'">Reset kata sandi</button>'
      +(self?'':'<button class="btn secondary small" type="button" data-toggle-user="'+esc(u.username)+'">'+(act?'Nonaktifkan':'Aktifkan')+'</button>')
      +'</div></div></div>'}).join('')
    :(q?kosongCariHtml(q,'Periksa nama, NIK, atau peran pengguna.')
      :'<p class="empty">Belum ada pengguna tercatat.</p>');
  if(q)bindHapusCari($('usersList'),'usersSearch',renderUsers);
}
$('usersReload').addEventListener('click',loadUsers);
if($('usersSearch'))$('usersSearch').addEventListener('input',renderUsers);
$('usersList').addEventListener('click',async function(ev){
  var t=ev.target.closest('[data-toggle-user],[data-reset]');if(!t)return;
  var list=DATA.users||[];
  if(t.hasAttribute('data-reset')){
    var u=list.filter(function(x){return x.username===t.getAttribute('data-reset')})[0];if(!u)return;
    openDialog({title:'Reset kata sandi',okLabel:'Reset kata sandi',
      sub:'Pengguna '+(u.name||u.username)+' (username '+u.username+') akan masuk dengan kata sandi baru ini.',
      fields:'<div class="field"><label for="dlgPass">Kata sandi baru</label><input id="dlgPass" type="password" autocomplete="new-password" placeholder="Minimal 10 karakter"></div>'
        +'<div class="field"><label for="dlgPass2">Ulangi kata sandi baru</label><input id="dlgPass2" type="password" autocomplete="new-password" placeholder="Ketik ulang kata sandi"></div>'
        +'<div class="field"><label for="dlgResetReason">Alasan reset (wajib)</label><textarea id="dlgResetReason" maxlength="300" placeholder="Contoh: lupa kata sandi"></textarea></div>',
      onSubmit:async function(){
        var p=$('dlgPass').value,reason=$('dlgResetReason').value.trim();
        if(p.length<10)throw new Error('Kata sandi minimal 10 karakter.');
        if(p!==$('dlgPass2').value)throw new Error('Ulangi kata sandi tidak sama.');
        if(reason.length<5)throw new Error('Alasan reset kata sandi wajib diisi, minimal 5 karakter.');
        try{await api('/api/users/'+encodeURIComponent(u.username)+'/reset-password','POST',{password:p,reason:reason})}
        catch(e){throw new Error(featureMissing(e,'Reset kata sandi'))}
        closeDialog();showMsg('usersMsg','Kata sandi '+u.username+' sudah direset. Sampaikan kata sandi baru langsung ke pengguna.','ok');
      }});
    return;
  }
  var u2=list.filter(function(x){return x.username===t.getAttribute('data-toggle-user')})[0];if(!u2)return;
  var act=userActive(u2);
  if(!window.confirm((act?'Nonaktifkan':'Aktifkan')+' akun '+u2.username+'?'+(act?' Pengguna tidak bisa masuk sampai diaktifkan lagi.':'')))return;
  try{await busy('toggle'+u2.username,t,'Memproses…',function(){
      return api('/api/users/'+encodeURIComponent(u2.username)+(act?'/disable':'/enable'),'POST',{})});
    await loadUsers();
    showMsg('usersMsg','Akun '+u2.username+' sekarang '+(act?'nonaktif':'aktif')+'.','ok');
  }catch(e){showMsg('usersMsg',featureMissing(e,'Pengelolaan akun'),'err')}
});
$('userForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('nuMsg');
  var name=$('nuName').value.trim(),username=$('nuUsername').value.trim().toLowerCase(),
      role=$('nuRole').value,pass=$('nuPass').value;
  if(!name){showMsg('nuMsg','Nama wajib diisi.','warn');return}
  if(!/^[a-z0-9._-]{3,40}$/.test(username)){showMsg('nuMsg','NIK 3–40 karakter tanpa spasi.','warn');return}
  if(pass.length<10){showMsg('nuMsg','Kata sandi awal minimal 10 karakter. Pengguna wajib menggantinya saat pertama masuk.','warn');return}
  if(pass!==$('nuPass2').value){showMsg('nuMsg','Ulangi kata sandi tidak sama.','warn');return}
  if(role==='administrator'&&!window.confirm('Buat '+username+' sebagai Administrator? Administrator bisa mengelola pengguna, import, pengaturan, dan catatan perubahan.'))return;
  try{await busy('nu',$('nuBtn'),'Membuat…',async function(){
      await api('/api/users','POST',{username:username,name:name,role:role,password:pass});
      $('nuName').value='';$('nuUsername').value='';$('nuPass').value='';$('nuPass2').value='';$('nuRole').value='operator'});
    await loadUsers();
    showMsg('nuMsg','Akun '+name+' ('+roleName(role)+') dibuat. Login memakai NIK, sampaikan kata sandi awal langsung ke pengguna.','ok');
  }catch(e){showMsg('nuMsg',featureMissing(e,'Pembuatan pengguna'),'err')}});
async function loadCalibration(){
  try{var j=await api('/api/calibration');hideMsg('calMsg');DATA.cal=j;
    renderCalibration();renderAlerts();buildNav();
  }catch(e){showMsg('calMsg',humanErr(e),'err')}
}
function renderCalibration(){
  var j=DATA.cal;if(!j)return;
  var schedAll=(j.schedule||[]).filter(function(x){return !x.tool_inactive});
  var tools=j.tools||[],sum=j.summary||{};
  if(!schedAll.length&&!tools.length){
    $('calSub').textContent=isAdmin()?'Belum ada data kalibrasi. Impor daftar alat dan jadwal dari menu Impor data.':'Jadwal kalibrasi belum tersedia.';
    $('calSched').innerHTML='';
    return;
  }
  /* Satu daftar: jadwal + alat dilebur per kode, kelompok membawa status. */
  var byCode={};
  tools.forEach(function(t){byCode[String(t.code).toLowerCase()]={tool:t,sched:null}});
  schedAll.forEach(function(x){
    var k=String(x.code).toLowerCase();
    if(!byCode[k])byCode[k]={tool:null,sched:x};
    else if(!byCode[k].sched||(x.due_date||'9999')<(byCode[k].sched.due_date||'9999'))byCode[k].sched=x;
  });
  var items=Object.keys(byCode).map(function(k){return byCode[k]});
  items.sort(function(a,b){
    var da=a.sched?a.sched.due_date||'9999-12-31':'9999-12-31';
    var db=b.sched?b.sched.due_date||'9999-12-31':'9999-12-31';
    return da<db?-1:(da>db?1:0)});
  var late=items.filter(function(it){return it.sched&&it.sched.computed_status==='TERLAMBAT'});
  var soon=items.filter(function(it){return it.sched&&it.sched.computed_status==='JATUH_TEMPO'});
  var rest=items.filter(function(it){return late.indexOf(it)===-1&&soon.indexOf(it)===-1});
  var next=items.filter(function(it){return it.sched&&it.sched.computed_status!=='TERLAMBAT'})[0];
  $('calSub').innerHTML='<b>'+num(items.length)+' alat</b>'
    +(late.length?' · <b>'+num(late.length)+' lewat tempo</b>':' · tidak ada yang lewat tempo')
    +(next&&next.sched?' · berikut '+tglShort(next.sched.due_date):'');
  function calRow(it){
    var x=it.sched,t=it.tool;
    var name=namaTampil((t&&t.name)||(x&&x.name)||'');
    var code=(t&&t.code)||(x&&x.code)||'';
    var loc=namaTampil((t&&t.location)||(x&&x.location)||'');
    var meta=[code,loc].filter(Boolean).join(' · ');
    var asli=isAdmin()&&t&&namaTampil(t.name)!==t.name?' (data induk: '+esc(t.name)+')':'';
    var isLate=x&&x.computed_status==='TERLAMBAT';
    var due=x&&x.due_date?tglShort(x.due_date):'—';
    var rel=!x?'Belum ada jadwal'
      :isLate?((x.days_overdue||0)+' hari lewat')
      :x.computed_status==='SELESAI'?'Selesai'
      :(x.days_until_due!=null?('dalam '+x.days_until_due+' hari'):'Terjadwal');
    return '<div class="calrow'+(isLate?' late':'')+'">'+chip('crosshair','cat-kritis')
      +'<span class="main"><strong>'+esc(name)+'</strong><span class="meta">'+esc(meta)+asli+'</span></span>'
      +'<span class="due">'+esc(due)+'<span class="rel">'+esc(rel)+'</span></span></div>';
  }
  var groups=[];
  if(calFilter==='semua'||calFilter==='terlambat')groups.push(['Lewat tempo',late,'late']);
  if(calFilter==='semua'||calFilter==='jatuh-tempo')groups.push(['30 hari ke depan',soon,'']);
  if(calFilter==='semua')groups.push(['Berikutnya',rest,'']);
  var html=groups.filter(function(g){return g[1].length}).map(function(g){
    return '<h3 class="calgroup '+g[2]+'">'+g[0]+' · '+g[1].length+' alat</h3>'+g[1].map(calRow).join('');
  }).join('');
  $('calSched').innerHTML=html||'<div class="emptybox" role="status"><b>Tidak ada alat '
    +(calFilter==='terlambat'?'lewat tempo':'jatuh tempo 30 hari')+'.</b>'
    +'<br><button class="btn secondary small" type="button" data-cal-semua>Lihat semua</button></div>';
  Array.prototype.forEach.call($('calSched').querySelectorAll('[data-cal-semua]'),function(b){
    b.addEventListener('click',function(){calFilter='semua';
      Array.prototype.forEach.call(document.querySelectorAll('#calFilter button'),function(x){
        x.setAttribute('aria-pressed',String(x.getAttribute('data-calf')==='semua'))});
      setUrlState('kalibrasi',{filter:'semua'},true);renderCalibration()})});
}
$('calReload').addEventListener('click',loadCalibration);
/* --- Pengaturan: /api/config, /api/config/meters/{id}/initial.
   Gas persis ORS (Usage kg) tidak punya pengaturan faktor. --- */
function fmtInput(v){return v==null||v===''?'':String(v).replace('.',',')}
function initialStateText(){
  var mid=+$('setMeter').value;
  var m=(DATA.settings&&DATA.settings.meters?DATA.settings.meters:DATA.meters).filter(function(x){return x.id===mid})[0];
  if(!m){$('initialState').textContent='';return}
  $('initialState').textContent=m.initial==null
    ?'Angka awal '+meterLabel(m.id,m.name)+' belum ditetapkan.'
    :'Angka awal saat ini '+num(m.initial)+' '+unitLabel(m.unit)+'.';
  $('setInitial').value=fmtInput(m.initial);
}
async function loadSettings(fill){
  try{DATA.settings=await api('/api/config');applySettings();hideMsg('setMsg')}
  catch(e){if(fill)showMsg('setMsg',featureMissing(e,'Pengaturan'),'err');return}
  var allMeters=(DATA.settings&&DATA.settings.meters)||DATA.meters;
  var meters=allMeters.filter(function(m){return m.id===1||m.id===4||m.id===5});
  var keep=$('setMeter').value;
  $('setMeter').innerHTML=meters.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
  if(keep&&meters.some(function(m){return String(m.id)===keep}))$('setMeter').value=keep;
  initialStateText();
  var keepT=$('tariffMeter')?$('tariffMeter').value:'';
  if($('tariffMeter')){$('tariffMeter').innerHTML=allMeters.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
    if(keepT&&allMeters.some(function(m){return String(m.id)===keepT}))$('tariffMeter').value=keepT;
    tariffStateText()}
  var b=(DATA.settings&&DATA.settings.sparepart_budget)||null;
  var bAmt=b&&(b.monthly_budget!=null?b.monthly_budget:b.budget);
  if($('budgetState'))$('budgetState').textContent=bAmt!=null?('Anggaran bulan ini '+rp(bAmt)+'.'):'Anggaran bulanan belum diatur.';
  if($('budgetAmount')&&document.activeElement!==$('budgetAmount'))$('budgetAmount').value=bAmt!=null?String(Math.round(bAmt)):'';
}
function tariffStateText(){
  if(!$('tariffMeter'))return;
  var mid=+$('tariffMeter').value;
  var m=((DATA.settings&&DATA.settings.meters)||DATA.meters).filter(function(x){return x.id===mid})[0];
  if(!m){$('tariffState').textContent='';return}
  $('tariffState').textContent='Tarif '+meterLabel(m.id,m.name)+' saat ini '+rpTarif(m.tariff)+'/'+unitLabel(m.unit)
    +(m.tariff_effective_from?(', berlaku sejak '+tgl(m.tariff_effective_from)):' (tarif bawaan sistem lama)')+'.';
  if(document.activeElement!==$('tariffValue'))$('tariffValue').value=fmtInput(m.tariff);
}
if($('tariffMeter'))$('tariffMeter').addEventListener('change',tariffStateText);
if($('budgetForm'))$('budgetForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('budgetMsg');
  var raw=$('budgetAmount').value.trim(),reason=$('budgetReason').value.trim();
  var amt=raw?parseID(raw):null;
  if(raw&&(!isFinite(amt)||amt<=0)){showMsg('budgetMsg','Anggaran per bulan harus lebih dari Rp0, atau kosongkan untuk belum diatur.','warn');return}
  if(reason.length<5){showMsg('budgetMsg','Alasan penetapan anggaran wajib diisi, minimal 5 karakter.','warn');return}
  if(!window.confirm(amt==null?'Hapus anggaran bulanan? Kartu Biaya Sparepart kembali tanpa sisa dan persen anggaran.':'Simpan anggaran bulanan '+rp(amt)+' mulai bulan berjalan?\nAlasan: '+reason))return;
  try{await busy('budget',$('budgetBtn'),'Menyimpan…',async function(){
      await api('/api/config/budget','PUT',{amount:amt,reason:reason})});
    $('budgetReason').value='';await loadSettings(true);await loadAll();
    showMsg('budgetMsg','Anggaran bulanan tersimpan.','ok');
  }catch(e){showMsg('budgetMsg',humanErr(e),'err')}});
if($('tariffForm'))$('tariffForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('tariffMsg');
  var mid=+$('tariffMeter').value,v=parseID($('tariffValue').value),reason=$('tariffReason').value.trim();
  var m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(!isFinite(v)||v<=0){showMsg('tariffMsg','Tarif harus lebih dari Rp0 per satuan. Jangan isi 0.','warn');return}
  if(reason.length<5){showMsg('tariffMsg','Alasan/sumber tarif wajib diisi, minimal 5 karakter.','warn');return}
  if(!window.confirm('Simpan tarif '+(m?meterLabel(m.id,m.name):'meter')+' '+rpTarif(v)+' mulai pencatatan berikutnya? Biaya lama tidak dihitung ulang.\nAlasan: '+reason))return;
  try{await busy('tariff',$('tariffBtn'),'Menyimpan…',async function(){
      await api('/api/config/meters/'+mid+'/tariff','PUT',{tariff:v,reason:reason})});
    $('tariffReason').value='';await loadSettings(true);await loadAll();
    showMsg('tariffMsg','Tarif tersimpan, berlaku mulai pencatatan berikutnya.','ok');
  }catch(e){showMsg('tariffMsg',humanErr(e),'err')}});
$('setReload').addEventListener('click',function(){loadSettings(true)});
$('setMeter').addEventListener('change',initialStateText);
$('initialForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('initialMsg');
  var mid=+$('setMeter').value,raw=$('setInitial').value.trim(),src=$('setInitialSource').value.trim();
  var v=raw?parseID(raw):null;
  var m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(raw&&(!isFinite(v)||v<0)){showMsg('initialMsg','Angka awal meter harus angka yang wajar, atau kosongkan untuk menghapus penetapan.','warn');return}
  if(src.length<5){showMsg('initialMsg','Sumber angka awal wajib diisi, agar bisa ditelusuri.','warn');return}
  if(!window.confirm('Simpan angka awal '+(m?meterLabel(m.id,m.name):'meter')+': '+(v==null?'dihapus (belum ditetapkan)':num(v))+'\nSumber: '+src))return;
  try{await busy('initial',$('initialBtn'),'Menyimpan…',async function(){
      await api('/api/config/meters/'+mid+'/initial','PUT',{initial:v,source:src})});
    await loadSettings(true);await loadAll();
    showMsg('initialMsg','Angka awal meter tersimpan.','ok');
  }catch(e){showMsg('initialMsg',featureMissing(e,'Penyimpanan angka awal meter'),'err')}});
/* --- Catatan perubahan --- */
async function loadAudit(){
  if(!isAdmin())return;
  try{var j=await api('/api/audit?limit=200');DATA.audit=Array.isArray(j)?j:(j.items||j.audit||[]);hideMsg('auditMsg');renderAudit()}
  catch(e){DATA.audit=null;$('auditList').innerHTML='<p class="empty">Catatan perubahan tidak bisa dimuat.</p>';
    showMsg('auditMsg',featureMissing(e,'Catatan perubahan'),'err')}
}
function auditWhen(x){var t=String(x.created_at||x.at||x.time||x.timestamp||'');
  if(!t)return'—';var d=t.slice(0,10),h=t.slice(11,16);
  return (validDateStr(d)?tgl(d):d)+(h?', '+h.replace(':','.')+' WITA':'')}
function validDateStr(s){return /^\d{4}-\d{2}-\d{2}$/.test(s)}
function auditLabel(a){
  var map={ganti_kata_sandi:'Kata sandi diganti',buat_user:'Pengguna dibuat',buat_reading:'Pembacaan utility dicatat',
    koreksi_reading:'Pembacaan utility dikoreksi',buat_poc:'POC dicatat',koreksi_poc:'POC dikoreksi',
    buat_issue:'Permintaan pemakaian dibuat',setujui_good_issue:'Pemakaian disetujui',
    setujui_good_issue_khusus:'Pemakaian disetujui khusus (stok tidak cukup)',tolak_good_issue:'Pemakaian ditolak',
    stock_in:'Barang masuk dicatat',penyesuaian_stok:'Stok disesuaikan (opname)',
    penetapan_stok_awal:'Stok awal/harga satuan ditetapkan',
    import_utility:'Impor Utility',import_poc:'Impor POC',import_materials:'Impor Material',
    'import_utility-usage':'Impor Pemakaian Gas LPG dan Solar',import_issues:'Impor Riwayat Pemakaian',
    import_tools:'Impor Alat Kalibrasi',import_calibration:'Impor Jadwal Kalibrasi',
    set_initial_meter:'Angka awal meter diatur',atur_anggaran_sparepart:'Anggaran sparepart diatur',
    atur_tarif_meter:'Tarif meter diatur',restore_backup:'Data dipulihkan dari backup'};
  if(map[a])return map[a];
  return 'Perubahan tercatat';
}
function auditEntity(e){
  var m=String(e||'').match(/^(user|reading|poc|issue|material|meter|import):(.+)$/);
  if(e==='config:sparepart_budget')return 'Anggaran sparepart bulanan';
  if(!m)return e||'';
  if(m[1]==='import')return auditLabel('import_'+m[2]);
  if(m[1]==='meter'){var mm=DATA.meters.filter(function(x){return String(x.id)===m[2]})[0];return mm?meterLabel(mm.id,mm.name):'Meter '+m[2]}
  if(m[1]==='material'){var mat=DATA.materials.filter(function(x){return String(x.id)===m[2]||x.code===m[2]})[0];
    return mat?('Material '+mat.code+' — '+mat.name):'Material '+m[2]}
  var kind={user:'Pengguna',reading:'Pembacaan',poc:'POC',issue:'Permintaan pemakaian'}[m[1]];
  if(m[1]==='user'){var u=(DATA.users||[]).filter(function(x){return x.username===m[2]})[0];return kind+' '+(u?(u.name||m[2]):m[2])}
  return kind+' nomor '+m[2];
}
function auditDiff(x){
  function pick(o){
    if(!o||typeof o!=='object')return'';
    var src=o.material&&typeof o.material==='object'?o.material:o;
    var parts=[];
    if(src.stock!=null)parts.push('stok '+num(src.stock));
    if(src.last_price!=null)parts.push('harga satuan '+(src.last_price>1?rp(src.last_price):'belum ditetapkan'));
    if(src.tariff!=null)parts.push('tarif '+rpTarif(src.tariff));
    if(o.monthly!=null)parts.push('anggaran '+rp(o.monthly));
    if(o.monthly_budget!=null)parts.push('anggaran '+rp(o.monthly_budget));
    if(o.diterima!=null)parts.push(o.diterima+' diterima, '+(o.duplikat||0)+' duplikat, '+(o.ditolak||0)+' ditolak');
    return parts.join(', ');
  }
  var b=pick(x.before),a=pick(x.after);
  if(b&&a)return b+' → '+a;
  return a||b;
}
function renderAudit(){
  var q=($('auditSearch').value||'').trim();
  var list=(DATA.audit||[]).filter(function(x){
    var hay=(x.label||auditLabel(x.action))+' '+(x.entity_label||auditEntity(x.entity))+' '+(x.reason||'')+' '+(x.actor||'');
    return !q||cocokCari(hay,q)});
  $('auditList').innerHTML=list.length?list.slice(0,25).map(function(x){
    var reason=String(x.reason||'');
    if(/mock|demo|keadaan awal/i.test(reason))reason='';
    var actor=x.actor||'—';
    var au=(DATA.users||[]).filter(function(u){return u.username===actor})[0];
    if(au)actor=au.name||actor;
    var diff=auditDiff(x);
    return'<div class="row"><div class="main"><strong>'+esc(x.label||auditLabel(x.action))+'</strong>'
      +'<div class="meta">'+esc([x.entity_label||auditEntity(x.entity),reason].filter(Boolean).join(', '))+'</div>'
      +(diff?'<div class="meta">'+esc(diff)+'</div>':'')
      +'<div class="meta">Oleh '+esc(actor)+'</div></div>'
      +'<div class="rowside"><div class="meta">'+esc(auditWhen(x))+'</div></div></div>'}).join('')
    :(q?kosongCariHtml(q,'Periksa kata kunci catatan perubahan.')
      :'<p class="empty">Belum ada catatan perubahan.</p>');
  if(q)bindHapusCari($('auditList'),'auditSearch',renderAudit);
}
$('auditReload').addEventListener('click',loadAudit);
$('auditSearch').addEventListener('input',renderAudit);
/* --- Import ORS: POST /api/import/utility|poc|materials, body mentah
   CSV/XLSX (bukan multipart). Template sama persis qa/template-import-*.csv --- */
function downloadBlob(blob,name){
  var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;
  document.body.appendChild(a);a.click();setTimeout(function(){URL.revokeObjectURL(a.href);a.remove()},400);
}
var IMP_TEMPLATES={
  utility:'date;nama_meter;value;previous\r\n2026-12-01;Air PDAM;20885,33;20737,33\r\n2026-12-01;Gas LPG;258,69;\r\n',
  poc:'date;pcs;weight\r\n2026-12-01;100676;0,45\r\n',
  materials:'code;name;unit;stock;last_price;reason\r\nCONTOH-001;Nama material contoh (ganti/hapus baris ini);Pcs;0;0;Stok awal hasil opname gudang\r\n',
  'utility-usage':'date;nama_meter;usage;unit\r\n2026-12-01;Gas LPG;258,69;kg\r\n',
  issues:'date;code;name;qty;unit;price;amount;penyetuju\r\n2026-12-01;CONTOH-001;Contoh;1;PCS;1000;1000;Nama penyetuju\r\n',
  tools:'code;name;location;parameter;brand;range;resolution;active\r\nAUP-14001;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\n',
  calibration:'period;code;name;location;status\r\n2026-12;AUP-14049;Timer OHP WB;Produksi;Terjadwal\r\n'};
var IMP_HEADERS={utility:['date','value'],poc:['date','pcs'],materials:['code','name','unit'], 'utility-usage':['date','usage'],issues:['date','code','qty'],tools:['code','name'],calibration:['period','code','name']};
var IMP_LABEL={utility:'Utility',poc:'POC',materials:'Material','utility-usage':'Pemakaian Gas LPG dan Solar',issues:'Riwayat pemakaian',tools:'Alat kalibrasi',calibration:'Jadwal kalibrasi'};
$('tplBtn').addEventListener('click',function(){
  var kind=$('impKind').value;
  downloadBlob(new Blob(['\ufeff'+IMP_TEMPLATES[kind]],{type:'text/csv;charset=utf-8'}),'template-impor-'+kind+'.csv');
  showMsg('impMsg','Template '+IMP_LABEL[kind]+' terunduh. Ganti baris contoh dengan data sebenarnya.','ok');
});
var impRows=0,impKindReady='',impPreviewData=null,impFileKey='';
function impReset(){impRows=0;impKindReady='';impPreviewData=null;impFileKey='';
  $('impPreview').innerHTML='';$('impResult').innerHTML='';
  if($('impBtn'))$('impBtn').textContent='Lihat pratinjau impor'}
function impStatusLabel(st){return st==='sukses'?'Siap':(st==='dilewati'?'Duplikat':'Ditolak')}
function impRowsHtml(rows){
  var shown=rows.slice(0,200);
  return '<div class="hist">'+shown.map(function(x){
      var cls=x.status==='sukses'?'ok':(x.status==='dilewati'?'wait':'bad');
      return'<div class="row"><div class="main"><strong>Baris '+esc(x.row!=null?x.row:'—')+'</strong>'
        +'<div class="meta">'+esc(x.detail||'')+'</div></div>'
        +'<div class="rowside"><span class="pill '+cls+'">'+impStatusLabel(x.status)+'</span></div></div>'}).join('')+'</div>'
    +(rows.length>200?'<p class="hint mt8">Dan '+(rows.length-200)+' baris lainnya. Hitungan di atas mencakup semua baris.</p>':'');
}
async function impFetch(kind,f,preview,token){
  var isXlsx=/\.xlsx$/i.test(f.name);
  var headers={'Authorization':'Bearer '+T,
    'Content-Type':isXlsx?'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet':'text/csv'};
  if(token)headers['X-Preview-Token']=token;
  var r=await fetch('/api/import/'+kind+(preview?'?preview=1':''),{method:'POST',headers:headers,body:f});
  var j=null;try{j=await r.json()}catch(e){}
  if(r.status===401)sessionExpired();
  if(!r.ok){var er=new Error((j&&j.error)||('Impor gagal ('+r.status+')'));er.status=r.status;er.code=j&&j.code;throw er}
  return j;
}
async function impDoPreview(){
  var kind=$('impKind').value,f=$('impFile').files[0];
  if(!f)return;
  $('impPreview').innerHTML='<p class="hint">Membaca berkas '+esc(f.name)+'…</p>';
  try{
    var j=await impFetch(kind,f,true,'');
    impPreviewData=j;impKindReady=kind;impRows=(j.results||[]).length;
    impFileKey=kind+'|'+f.name+'|'+f.size+'|'+f.lastModified;
    var siap=j.diterima!=null?j.diterima:(j.sukses||0);
    var dup=j.duplikat!=null?j.duplikat:(j.dilewati||0);
    var tolak=j.ditolak!=null?j.ditolak:(j.gagal||0);
    $('impPreview').innerHTML='<h2 class="subhead">Pratinjau impor '+IMP_LABEL[kind]+'</h2>'
      +'<p class="hint mb12">'+esc(f.name)+' · '+impRows+' baris data · belum ada data yang masuk.</p>'
      +'<p class="hint mb12"><strong>'+siap+' baris siap</strong> · '+dup+' baris duplikat dilewati · '+tolak+' baris ditolak</p>'
      +((j.results||[]).length?impRowsHtml(j.results):'<p class="empty">Tidak ada baris data yang diproses.</p>');
    $('impBtn').textContent=siap>0?('Impor '+siap+' baris siap'):'Tidak ada baris siap diimpor';
    $('impBtn').disabled=siap===0;
  }catch(e){
    impPreviewData=null;$('impPreview').innerHTML='';
    showMsg('impMsg',humanErr(e),'err');
  }
}
$('impKind').addEventListener('change',function(){hideMsg('impMsg');impReset();$('impFile').value='';
  if($('impBtn'))$('impBtn').disabled=false});
$('impFile').addEventListener('change',function(){
  hideMsg('impMsg');impReset();
  var f=$('impFile').files[0];
  if($('impBtn'))$('impBtn').disabled=false;
  if(!f)return;
  if(!/\.(csv|xlsx)$/i.test(f.name)){showMsg('impMsg','Berkas harus CSV (.csv) atau Excel (.xlsx).','warn');return}
  if(f.size>10*1024*1024){showMsg('impMsg','Berkas lebih dari 10 MB. Pecah berkasnya, lalu impor bertahap.','warn');return}
  impDoPreview();
});
$('importForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('impMsg');
  var kind=$('impKind').value,f=$('impFile').files[0];
  if(!f){showMsg('impMsg','Pilih berkas CSV atau Excel dulu.','warn');return}
  var key=kind+'|'+f.name+'|'+f.size+'|'+f.lastModified;
  if(!impPreviewData||impFileKey!==key){await impDoPreview();return}
  var siap=impPreviewData.diterima!=null?impPreviewData.diterima:(impPreviewData.sukses||0);
  var dup=impPreviewData.duplikat!=null?impPreviewData.duplikat:(impPreviewData.dilewati||0);
  var tolak=impPreviewData.ditolak!=null?impPreviewData.ditolak:(impPreviewData.gagal||0);
  if(siap===0){showMsg('impMsg','Tidak ada baris yang bisa diimpor. Perbaiki berkasnya berdasarkan alasan per baris di pratinjau.','warn');return}
  if(!window.confirm('Impor '+siap+' baris '+IMP_LABEL[kind]+' dari '+f.name+'? '+dup+' baris duplikat dilewati, '+tolak+' baris ditolak dan tidak masuk. Data lama tidak ditimpa.'))return;
  try{await busy('import',$('impBtn'),'Mengimpor…',async function(){
    var j=await impFetch(kind,f,false,impPreviewData.preview_token||'');
    var rows=(j&&j.results)||[];
    var masuk=j.diterima!=null?j.diterima:(j.sukses||0);
    $('impResult').innerHTML='<h2 class="subhead">Hasil impor '+IMP_LABEL[kind]+': '
      +masuk+' baris masuk, '+(j.duplikat!=null?j.duplikat:(j.dilewati||0))+' duplikat dilewati, '
      +(j.ditolak!=null?j.ditolak:(j.gagal||0))+' ditolak</h2>'
      +(rows.length?impRowsHtml(rows):'<p class="empty">Tidak ada baris data yang diproses.</p>');
    showMsg('impMsg','Impor '+IMP_LABEL[kind]+' selesai: '+masuk+' baris masuk. Periksa rincian baris di bawah.','ok');
    impPreviewData=null;$('impBtn').textContent='Lihat pratinjau impor';
  });await loadAll();
  }catch(e){
    if(e&&e.code==='PRATINJAU_KEDALUWARSA'){impPreviewData=null;showMsg('impMsg',humanErr(e),'warn');impDoPreview();return}
    showMsg('impMsg',humanErr(e),'err')}});
/* --- Export laporan --- */
var expPeriod='daily';
function setPeriod(p){expPeriod=p;
  $('perDaily').setAttribute('aria-pressed',String(p==='daily'));
  $('perMonthly').setAttribute('aria-pressed',String(p==='monthly'));
  $('expDateWrap').hidden=p!=='daily';$('expMonthWrap').hidden=p!=='monthly';hideMsg('expMsg')}
$('perDaily').addEventListener('click',function(){setPeriod('daily');setUrlState('laporan',{periode:'harian'},true)});
$('perMonthly').addEventListener('click',function(){setPeriod('monthly');setUrlState('laporan',{periode:'bulanan'},true)});
async function exportReport(format,btn){
  hideMsg('expMsg');
  var date=$('expDate').value,month=$('expMonth').value;
  if(expPeriod==='daily'&&!date){showMsg('expMsg','Tanggal laporan wajib dipilih.','warn');return}
  if(expPeriod==='monthly'&&!month){showMsg('expMsg','Bulan laporan wajib dipilih.','warn');return}
  var label={csv:'CSV',xlsx:'Excel',pdf:'PDF'}[format];
  try{await busy('exp'+format,btn,'Menyiapkan…',async function(){
    var qs='period='+expPeriod+'&format='+format+(expPeriod==='daily'?'&date='+date:'&month='+month);
    var r=await fetch('/api/export/report?'+qs,{headers:{'Authorization':'Bearer '+T}});
    if(r.status===401)sessionExpired();
    if(!r.ok){var j=null;try{j=await r.json()}catch(e){}
      var er=new Error((j&&j.error)||('Laporan tidak bisa dibuat ('+r.status+')'));er.status=r.status;throw er}
    var name=(expPeriod==='daily'?'laporan-harian-'+date:'laporan-bulanan-'+month)+'.'+format;
    var cd=r.headers.get('content-disposition')||'',m=cd.match(/filename="?([^";]+)"?/);
    if(m)name=m[1];
    downloadBlob(await r.blob(),name);
    showMsg('expMsg','Laporan '+label+' terunduh: '+name+'.','ok');
  })}catch(e){showMsg('expMsg',featureMissing(e,'Unduh laporan '+label),'err')}
}
$('expCsv').addEventListener('click',function(){exportReport('csv',this)});
$('expXlsx').addEventListener('click',function(){exportReport('xlsx',this)});
$('expPdf').addEventListener('click',function(){exportReport('pdf',this)});
function setPrintMeta(){$('printMeta').textContent='Dicetak '+tgl(today())+', '+(ME?roleName(ME.role):'')}
$('printBtn').addEventListener('click',function(){setPrintMeta();window.print()});
window.addEventListener('beforeprint',setPrintMeta);

enhanceDateTime();
['udate','pdate','rdate','expDate','siDate','issueDate'].forEach(function(id){if($(id)){$(id).value=today();$(id).max=today()}});
stampUTime();
$('expMonth').value=today().slice(0,7);$('expMonth').max=today().slice(0,7);
restoreDraft();pocValidate();buildNav();
if(T&&ME){ME.must_change=false;
  {setLoggedIn(true);go((location.hash||'#beranda').slice(1),false);
    setTimeout(function(){document.body.classList.add('ready')},4000);
    loadAll().catch(function(e){document.body.classList.add('ready');if(T)showMsg('homeMsg',humanErr(e),'err')})}}
else setLoggedIn(false);

/* ===== Transformasi: header, periode utility, barang masuk ===== */
Array.prototype.forEach.call(document.querySelectorAll('#utilPeriod button'),function(b){
  b.addEventListener('click',function(){
    utilPeriod=b.getAttribute('data-period');
    Array.prototype.forEach.call(document.querySelectorAll('#utilPeriod button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    setUrlState('beranda',{periode:{today:'hari',week:'minggu',month:'bulan'}[utilPeriod]},true);
    renderUtilBoxes()})});
Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(b){
  b.addEventListener('click',function(){
    stockFilter=b.getAttribute('data-sf');stockLimit=30;
    Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    setUrlState('sparepart',{filter:stockFilter},true);renderHistory()})});
Array.prototype.forEach.call(document.querySelectorAll('#issueStatusSeg button'),function(b){
  b.addEventListener('click',function(){
    issueStatus=b.getAttribute('data-ist');
    Array.prototype.forEach.call(document.querySelectorAll('#issueStatusSeg button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    setUrlState('sparepart-riwayat',{status:issueStatus},true);renderHistory()})});
Array.prototype.forEach.call(document.querySelectorAll('#calFilter button'),function(b){
  b.addEventListener('click',function(){
    calFilter=b.getAttribute('data-calf');
    Array.prototype.forEach.call(document.querySelectorAll('#calFilter button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    setUrlState('kalibrasi',{filter:calFilter},true);renderCalibration()})});
if($('expDate'))$('expDate').addEventListener('change',function(){
  setUrlState('laporan',{tanggal:$('expDate').value||null},true)});
if($('expMonth'))$('expMonth').addEventListener('change',function(){
  setUrlState('laporan',{bulan:$('expMonth').value||null},true)});
if($('pdate'))$('pdate').addEventListener('change',function(){
  setUrlState('poc',{tanggal:$('pdate').value===today()?null:$('pdate').value},true);
  renderPocContext()});
var popKind='',popTrigger=null;
function syncPopExpanded(){
  [['bellBtn','bell'],['searchBtn','search'],['profileBtn','profile']].forEach(function(pair){
    var b=$(pair[0]);if(b)b.setAttribute('aria-expanded',String(popKind===pair[1]&&!$('popPanel').hidden))});
}
function closePop(refocus){
  $('popPanel').hidden=true;popKind='';syncPopExpanded();
  if(refocus&&popTrigger&&document.contains(popTrigger))popTrigger.focus();
  popTrigger=null;
}
function openPop(html,kind,trigger){
  var p=$('popPanel');
  if(!p.hidden&&popKind===kind){closePop(true);return false}
  popKind=kind;popTrigger=trigger||null;
  p.setAttribute('aria-label',kind==='bell'?'Perlu perhatian':kind==='search'?'Pencarian':'Profil pengguna');
  p.innerHTML=html;p.hidden=false;syncPopExpanded();
  if(kind!=='search'){
    var first=p.querySelector('button,input,select');
    if(first)setTimeout(function(){first.focus()},30);
  }
  return true;
}
document.addEventListener('click',function(ev){
  var p=$('popPanel');
  if(!p.hidden&&!p.contains(ev.target)&&!$('searchBtn').contains(ev.target)&&!$('bellBtn').contains(ev.target)&&!$('profileBtn').contains(ev.target)){closePop()}});
document.addEventListener('keydown',function(ev){if(ev.key==='Escape'&&!$('popPanel').hidden)closePop(true)});
$('bellBtn').addEventListener('click',function(){go('peringatan')});$('searchBtn').addEventListener('click',function(){
  if(!openPop('<h2>Pencarian</h2><div class="searchbox"><input id="globalSearch" type="search" placeholder="Material atau modul" aria-label="Pencarian"></div><div id="searchOut" class="mt8" aria-live="polite"><p class="empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</p></div>','search',$('searchBtn')))return;
  var inp=$('globalSearch');inp.focus();
  inp.addEventListener('input',function(){
    var q=inp.value.trim(),out=$('searchOut');
    if(normCari(q).length<2){out.innerHTML='<p class="empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</p>';return}
    var alias={'good issue':'Pemakaian','thermometer':'Termometer','import':'Impor data'};
    var qAlias=alias[q.toLowerCase()]||'';
    var mods=[];
    MODULE_GROUPS.forEach(function(g){g[1].forEach(function(m){
      if(!modVisible(m))return;
      if(cocokCari(m[1]+' '+m[2]+' '+g[0],q)||(qAlias&&m[1]===qAlias))mods.push(m)})});
    var matsAll=DATA.materials.filter(function(m){
      return cocokCari(m.code+' '+m.name+' '+namaTampil(m.name),q)});
    matsAll.sort(function(a,b){return skorCari(a.code,a.name,q)-skorCari(b.code,b.name,q)
      ||namaTampil(a.name).localeCompare(namaTampil(b.name))});
    var mats=matsAll.slice(0,8);
    var total=mods.length+matsAll.length;
    out.innerHTML=(total?'<p class="meta" role="status">'+total+' hasil untuk \''+esc(q.slice(0,40))+'\'</p>':'')
      +(mods.map(function(m){return'<button type="button" class="alertrow" data-popgo="'+m[0]+'">'+chip(MOD_ICON[m[0]],'cat-netral','md')+'<span class="grow"><b>'+esc(m[1])+'</b><span class="meta">'+esc(m[2])+'</span></span><span class="chev">'+ICON2.chevR+'</span></button>'}).join('')
      +mats.map(function(m){var av=availOf(m);
        return'<button type="button" class="alertrow" data-matcode="'+esc(m.code)+'">'+chip('package','cat-netral','md')
          +'<span class="grow"><b>'+esc(namaTampil(m.name))+'</b><span class="meta">'+esc(m.code)+' · tersedia '+num(av)+' '+esc(unitLabel(m.unit))+(av<=0?' · Stok habis':(av<=5?' · Stok menipis':''))+'</span></span><span class="chev">'+ICON2.chevR+'</span></button>'}).join('')
      +(matsAll.length>8?'<p class="empty">+'+(matsAll.length-8)+' hasil material lain, persempit kata kunci.</p>':''))
      ||('<div class="emptybox" role="status"><b>Tidak ada hasil untuk \''+esc(q.slice(0,40))+'\'</b>'
        +'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.'
        +'<br><button class="btn secondary small" type="button" data-hapus-cari>Hapus pencarian</button></div>');
    bindHapusCari(out,'globalSearch',function(){
      out.innerHTML='<p class="empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</p>'});
    Array.prototype.forEach.call(out.querySelectorAll('[data-popgo]'),function(b){
      b.addEventListener('click',function(){closePop();go(b.getAttribute('data-popgo'))})});
    Array.prototype.forEach.call(out.querySelectorAll('[data-matcode]'),function(b){
      b.addEventListener('click',function(){closePop();
        go('sparepart?q='+encodeURIComponent(b.getAttribute('data-matcode')))})});
  })});
function themePref(){return document.documentElement.dataset.themePref||'auto'}
function applyTheme(){
  var t=themePref();
  var dark=t==='dark'||(t==='auto'&&window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches);
  document.documentElement.dataset.theme=dark?'dark':'light';
  var m=document.querySelector('meta[name="theme-color"]');
  if(m)m.setAttribute('content',dark?'#0B1220':'#00268C');
  refreshChartColors();
  if(typeof renderBeranda==='function'&&ME)renderBeranda();
}
function setThemePref(t){
  if(t!=='light'&&t!=='dark')t='auto';
  document.documentElement.dataset.themePref=t;
  try{localStorage.setItem('ess-theme',t)}catch(e){}
  applyTheme();
}
function markThemeSeg(){
  Array.prototype.forEach.call(document.querySelectorAll('#themeSeg button'),function(b){
    b.setAttribute('aria-pressed',String(b.getAttribute('data-theme-pref')===themePref()))});
}
if(window.matchMedia){
  var mq=window.matchMedia('(prefers-color-scheme: dark)');
  if(mq.addEventListener)mq.addEventListener('change',function(){if(themePref()==='auto')applyTheme()});
}
$('profileBtn').addEventListener('click',function(){
  var nm=ME?(ME.name||ME.username||''):'';
  if(!openPop('<h2>'+esc(nm)+'</h2><p class="sub">'+esc(roleName(ME?ME.role:''))+', Plant Banjarmasin</p>'
    +'<div class="field mt12"><label>Tema tampilan</label><div class="seg3" role="group" aria-label="Tema tampilan" id="themeSeg">'
    +'<button type="button" data-theme-pref="light">Terang</button>'
    +'<button type="button" data-theme-pref="dark">Gelap</button>'
    +'<button type="button" data-theme-pref="auto">Otomatis</button></div>'
    +'<p class="hint">Otomatis mengikuti tema perangkat. Pilihan tersimpan di perangkat ini.</p></div>'
    +'<div class="actions mt12"><button class="btn secondary" type="button" id="popChangePw">Ubah kata sandi</button></div>'
    +'<div class="actions" style="margin-top:24px"><button class="btn danger" type="button" id="popLogout">Keluar</button></div>'
    +'<p class="sub mt8">ESS v1.8.1</p>','profile',$('profileBtn')))return;
  markThemeSeg();
  Array.prototype.forEach.call(document.querySelectorAll('#themeSeg button'),function(b){
    b.addEventListener('click',function(){setThemePref(b.getAttribute('data-theme-pref'));markThemeSeg()})});
  $('popChangePw').addEventListener('click',function(){closePop();changePasswordDialog()});
  $('popLogout').addEventListener('click',function(){
    closePop();var b=document.querySelector('[data-logout]');if(b)b.click()})});
var collapseBtn=$('collapseBtn');
if(collapseBtn)collapseBtn.addEventListener('click',function(){
  var side=document.querySelector('.sidebar');side.classList.toggle('collapsed');
  collapseBtn.setAttribute('aria-label',side.classList.contains('collapsed')?'Lebarkan navigasi':'Ciutkan navigasi')});
/* Input Barang Masuk — HANYA Admin Sparepart (UI + backend 403) */
function siMatInfo(){
  var m=DATA.materials.filter(function(x){return x.id===selectedSiMatId})[0]||null;
  if($('siMatUnit'))$('siMatUnit').value=m?m.unit:'—';
  if($('siMatInfo'))$('siMatInfo').textContent=m?(m.name+', kode '+m.code+', stok tercatat '+num(m.stock)+' '+m.unit+', '+(priceValidJs(m)?'harga satuan '+rp(m.last_price):'harga satuan belum ditetapkan')+'.'):'Ketik minimal 2 huruf, lalu pilih material.';
  siPreview();
}
function siPreview(){
  var el=$('siPreview');if(!el)return;
  var m=DATA.materials.filter(function(x){return x.id===selectedSiMatId})[0];
  var qty=parseID($('siQty').value);
  if(!m||!isFinite(qty)||qty<=0){el.textContent='';return}
  var rawP=$('siPrice').value.trim();
  var price=rawP?parseID(rawP):(priceValidJs(m)?m.last_price:null);
  el.textContent='Stok menjadi '+num(m.stock+qty)+' '+m.unit+(price!=null&&price>1?', nilai masuk '+rp(qty*price)+' (harga satuan '+rp(price)+'/'+m.unit+').':'. Nilai masuk belum dihitung, harga satuan belum ditetapkan.');
}
function renderStockIn(){
  var card=$('stockInCard');if(card)card.hidden=!isSparepart();var sil2=$('stockInLocked');if(sil2)sil2.hidden=isSparepart();
  var adjC=$('adjCard');if(adjC)adjC.hidden=!isSparepart();var adjL=$('adjLocked');if(adjL)adjL.hidden=isSparepart();
  var sihC=$('stockInHistCard');if(sihC)sihC.hidden=!isSparepart();var sihL=$('stockInHistLocked');if(sihL)sihL.hidden=isSparepart();
  var el=$('stockInHistory');if(!el||!isSparepart())return;
  var rows=(DATA.stockIns||[]).slice().sort(function(a,b){return b.id-a.id});
  el.innerHTML=rows.length?rows.slice(0,20).map(function(x){
    return'<div class="row"><div class="main"><strong>'+esc(x.material)+'</strong><div class="meta">'+tgl(x.date)+(x.note?', '+esc(x.note):'')+'</div></div>'
      +'<div class="rowside"><div class="amt">+'+num(x.qty)+'</div><div class="meta">'+rp(x.amount)+', stok '+num(x.stock_after)+'</div></div></div>'}).join('')
    :'<p class="empty">Belum ada barang masuk. Barang masuk dicatat lewat Barang Masuk oleh Admin Sparepart.</p>';
}
/* barang masuk: material lewat pencarian */
['siQty','siPrice'].forEach(function(id){if($(id))$(id).addEventListener('input',siPreview)});
if($('stockInForm'))$('stockInForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('siMsg');
  if(!isSparepart()){showMsg('siMsg','Input Barang Masuk hanya untuk Admin Sparepart.','err');return}
  var qty=parseID($('siQty').value);
  var m=DATA.materials.filter(function(x){return x.id===selectedSiMatId})[0];
  if(!m){showMsg('siMsg','Pilih material dulu dari hasil pencarian kode/nama.','warn');return}
  if(!isFinite(qty)||qty<=0){showMsg('siMsg','Jumlah masuk harus lebih dari 0.','warn');return}
  if(m.unit==='Pcs'&&Math.floor(qty)!==qty){showMsg('siMsg','Jumlah untuk satuan Pcs harus bilangan bulat.','warn');return}
  var price=$('siPrice').value.trim()?parseID($('siPrice').value):null;
  if(price!==null&&(!isFinite(price)||price<=1)){showMsg('siMsg','Harga satuan harus lebih dari Rp1. Bila harga belum diketahui, kosongkan field ini.','warn');return}
  if(price!==null&&(!priceValidJs(m)||price!==m.last_price)&&$('siNote').value.trim().length<5){
    showMsg('siMsg','Perubahan harga satuan wajib disertai alasan di catatan barang masuk, minimal 5 karakter.','warn');return}
  var date=$('siDate').value||today();
  if(!window.confirm('Simpan barang masuk '+m.name+' sebanyak '+num(qty)+' '+m.unit+'? Stok menjadi '+num(m.stock+qty)+' '+m.unit+'.'))return;
  try{await busy('stockin',$('stockInBtn'),'Menyimpan…',async function(){
      var x=await api('/api/sparepart/stock-in','POST',{material_id:m.id,qty:qty,price:price,note:$('siNote').value.trim(),date:date});
      showMsg('siMsg','Barang masuk '+namaTampil(x.material)+' tersimpan. Stok sekarang '+num(x.stock_after)+' '+unitLabel(m.unit)+'.','ok');
      $('siQty').value='';$('siPrice').value='';$('siNote').value='';siPreview()});
    await loadAll();
  }catch(e){showMsg('siMsg',humanErr(e),'err')}});
/* Import daftar NIK massal (Administrator) */
if($('nikTplBtn'))$('nikTplBtn').addEventListener('click',function(){
  downloadBlob(new Blob(['\ufeffnik;nama;role;password_awal\r\n'],{type:'text/csv;charset=utf-8'}),'template-daftar-nik.csv');
  showMsg('nikImpMsg','Template terunduh. Isi daftarnya, kata sandi awal boleh kosong.','ok')});
if($('nikImportForm'))$('nikImportForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('nikImpMsg');
  var f=$('nikFile').files[0];
  if(!f){showMsg('nikImpMsg','Pilih berkas daftar NIK dulu.','warn');return}
  if(!/\.(csv|xlsx)$/i.test(f.name)){showMsg('nikImpMsg','Berkas harus CSV atau Excel (.xlsx).','warn');return}
  if(!window.confirm('Impor daftar NIK dari '+f.name+'? NIK yang sudah ada dilewati.'))return;
  try{await busy('nikimp',$('nikImpBtn'),'Mengimpor…',async function(){
    var isXlsx=/\.xlsx$/i.test(f.name);
    var r=await fetch('/api/users/import',{method:'POST',
      headers:{'Authorization':'Bearer '+T,'Content-Type':isXlsx?'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet':'text/csv'},
      body:f});
    var j=null;try{j=await r.json()}catch(e){}
    if(r.status===401)sessionExpired();
    if(!r.ok){var er=new Error((j&&j.error)||('Impor gagal ('+r.status+')'));er.status=r.status;throw er}
    var rows=(j&&j.results)||[];
    var dibuat=rows.filter(function(x){return x.status==='dibuat'}).length;
    $('nikImpResult').innerHTML='<h2 class="subhead">Hasil impor, '+dibuat+' akun dibuat dari '+rows.length+' baris</h2>'
      +(rows.length?'<div class="hist">'+rows.map(function(x){
          var cls=x.status==='dibuat'?'ok':(x.status==='dilewati'?'wait':'bad');
          return'<div class="row"><div class="main"><strong>'+esc(x.name||x.nik)+'</strong>'
            +'<div class="meta">'+esc(roleName(x.role||''))+(x.password?', kata sandi awal: '+esc(x.password):'')+(x.error?', '+esc(x.error):'')+'</div></div>'
            +'<div class="rowside"><span class="pill '+cls+'">'+esc(x.status)+'</span></div></div>'}).join('')+'</div>'
        :'<p class="empty">Tidak ada baris diproses.</p>');
    showMsg('nikImpMsg','Impor selesai. Kata sandi awal yang dibuatkan acak hanya tampil di hasil ini, catat dan sampaikan ke pengguna.','ok');
  });await loadUsers();
  }catch(e){showMsg('nikImpMsg',featureMissing(e,'Impor daftar NIK'),'err')}});
/* ===== Pencarian material (seperti web PR PO): ketik kode/nama, hasil terfilter ===== */
function stockChipHtml(m){
  var av=availOf(m),u=esc(unitLabel(m.unit));
  if(m.stock_set===false)return '<i class="warn">Stok awal belum ditetapkan</i>';
  if(av<0)return '<i class="bad">Stok defisit — tersedia '+num(av)+' '+u+'</i>';
  if(av===0)return '<i class="bad">Stok habis — tersedia 0 '+u+'</i>';
  if(av<=5)return '<i class="warn">Stok menipis — tersedia '+num(av)+' '+u+'</i>';
  return '<i>Tersedia '+num(av)+' '+u+'</i>';
}
function makeCombo(inputId,listId,onPick){
  var inp=$(inputId),list=$(listId);if(!inp||!list)return;
  var selIdx=-1,current=[];
  inp.setAttribute('role','combobox');inp.setAttribute('aria-expanded','false');
  inp.setAttribute('aria-controls',listId);inp.setAttribute('aria-autocomplete','list');
  list.setAttribute('role','listbox');
  function close(){list.hidden=true;selIdx=-1;inp.setAttribute('aria-expanded','false');inp.removeAttribute('aria-activedescendant')}
  function render(){
    var q=inp.value.trim();
    if(normCari(q).length<2){
      if(q.length>=1){
        list.innerHTML='<div class="combo-empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</div>';
        list.hidden=false;inp.setAttribute('aria-expanded','true');
      }else close();
      return}
    var all=DATA.materials.filter(function(m){
      return cocokCari(m.code+' '+m.name+' '+namaTampil(m.name),q)});
    all.sort(function(a,b){return skorCari(a.code,a.name,q)-skorCari(b.code,b.name,q)
      ||namaTampil(a.name).localeCompare(namaTampil(b.name))});
    current=all.slice(0,8);
    if(!current.length){
      list.innerHTML='<div class="combo-empty"><b>Tidak ada hasil untuk \''+esc(q.slice(0,40))+'\'</b>'
        +'<br>Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.'
        +'<br><button class="btn secondary small" type="button" data-hapus-cari>Hapus pencarian</button></div>';
      list.hidden=false;inp.setAttribute('aria-expanded','true');
      bindHapusCari(list,inputId,function(){close()});
      return}
    list.innerHTML=current.map(function(m,i){
      return'<button type="button" id="'+listId+'-opt'+i+'" class="combo-item'+(i===selIdx?' sel':'')+'" data-combo="'+m.id+'" role="option" aria-selected="'+(i===selIdx)+'"><b>'+esc(namaTampil(m.name))+'</b>'
        +'<span class="combo-chips"><i>'+esc(m.code)+'</i>'+stockChipHtml(m)
        +'<i>'+esc(priceValidJs(m)?rp(m.last_price):'Harga satuan belum ditetapkan')+'</i></span></button>'}).join('')
      +(all.length>8?'<div class="combo-empty">+'+(all.length-8)+' hasil lain, persempit kata kunci.</div>':'');
    list.hidden=false;inp.setAttribute('aria-expanded','true');
    if(selIdx>=0)inp.setAttribute('aria-activedescendant',listId+'-opt'+selIdx);
    else inp.removeAttribute('aria-activedescendant');
    Array.prototype.forEach.call(list.querySelectorAll('[data-combo]'),function(b){
      b.addEventListener('click',function(){pick(+b.getAttribute('data-combo'))})});
  }
  function pick(id){
    var m=DATA.materials.filter(function(x){return x.id===id})[0];if(!m)return;
    inp.value=m.code+' — '+namaTampil(m.name);close();onPick(m);
  }
  inp.addEventListener('input',function(){selIdx=-1;render()});
  inp.addEventListener('focus',render);
  inp.addEventListener('keydown',function(e){
    if(list.hidden)return;
    if(e.key==='ArrowDown'){e.preventDefault();selIdx=Math.min(current.length-1,selIdx+1);render()}
    else if(e.key==='ArrowUp'){e.preventDefault();selIdx=Math.max(0,selIdx-1);render()}
    else if(e.key==='Enter'&&selIdx>=0&&current[selIdx]){e.preventDefault();pick(current[selIdx].id)}
    else if(e.key==='Escape')close();
  });
  document.addEventListener('click',function(e){if(!list.contains(e.target)&&e.target!==inp)close()});
}
makeCombo('matSearch','matList',function(m){selectedMatId=m.id;matInfo();if($('qty'))$('qty').focus()});
makeCombo('siMatSearch','siMatList',function(m){selectedSiMatId=m.id;siMatInfo();if($('siQty'))$('siQty').focus()});
if($('qty'))$('qty').addEventListener('input',matInfo);
if($('issueOverride'))$('issueOverride').addEventListener('input',matInfo);

/* Tooltip chart: ketuk/hover batang & titik (mobile + desktop) */
(function(){
  var tip=null;
  function show(el){
    hide();
    tip=document.createElement('div');
    tip.className='chart-tip';tip.setAttribute('role','tooltip');
    tip.textContent=el.getAttribute('data-tip');
    document.body.appendChild(tip);
    var r=el.getBoundingClientRect();
    tip.style.left=Math.max(8,Math.min(window.innerWidth-tip.offsetWidth-8,r.left+r.width/2-tip.offsetWidth/2))+'px';
    tip.style.top=Math.max(8,r.top-tip.offsetHeight-10)+'px';
  }
  function hide(){if(tip){tip.remove();tip=null}}
  document.addEventListener('click',function(e){
    var el=e.target.closest?e.target.closest('[data-tip]'):null;
    if(el)show(el);else hide();
  });
  document.addEventListener('mouseover',function(e){
    var el=e.target.closest?e.target.closest('[data-tip]'):null;
    if(el)show(el);
  });
  document.addEventListener('mouseout',function(e){
    var el=e.target.closest?e.target.closest('[data-tip]'):null;
    if(el&&!(e.relatedTarget&&el.contains(e.relatedTarget)))hide();
  });
})();

/* Penyesuaian stok/opname — HANYA Admin Sparepart (UI + backend 403), catatan perubahan */
var selectedAdjMatId=null;
function adjMatInfo(){
  var m=DATA.materials.filter(function(x){return x.id===selectedAdjMatId})[0]||null;
  if($('adjUnit'))$('adjUnit').value=m?m.unit:'—';
  if($('adjMatInfo'))$('adjMatInfo').textContent=m?(m.name+', kode '+m.code+', stok sekarang '+num(m.stock)+' '+m.unit+'.'):'Ketik minimal 2 huruf, lalu pilih material.';
}
makeCombo('adjMatSearch','adjMatList',function(m){selectedAdjMatId=m.id;adjMatInfo();if($('adjStock'))$('adjStock').focus()});
if($('stockAdjForm'))$('stockAdjForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('adjMsg');
  if(!isSparepart()){showMsg('adjMsg','Penyesuaian stok hanya untuk Admin Sparepart.','err');return}
  var m=DATA.materials.filter(function(x){return x.id===selectedAdjMatId})[0];
  if(!m){showMsg('adjMsg','Pilih material dulu dari hasil pencarian kode/nama.','warn');return}
  var ns=parseID($('adjStock').value);
  if(!isFinite(ns)||ns<0){showMsg('adjMsg','Stok hasil opname harus angka tidak negatif.','warn');return}
  if(m.unit==='Pcs'&&Math.floor(ns)!==ns){showMsg('adjMsg','Stok untuk satuan Pcs harus bilangan bulat.','warn');return}
  var reason=$('adjReason').value.trim();
  if(reason.length<5){showMsg('adjMsg','Alasan penyesuaian wajib diisi, minimal 5 karakter.','warn');return}
  if(!window.confirm('Ubah stok '+m.name+' dari '+num(m.stock)+' menjadi '+num(ns)+' '+m.unit+'?\nAlasan: '+reason))return;
  try{await busy('stockadj',$('stockAdjBtn'),'Menyimpan…',async function(){
      var x=await api('/api/sparepart/stock-adjust','POST',{material_id:m.id,new_stock:ns,reason:reason});
      showMsg('adjMsg','Stok '+x.material+' diubah dari '+num(x.stock_before)+' menjadi '+num(x.stock_after)+' '+m.unit+'.','ok');
      $('adjStock').value='';$('adjReason').value=''});
    await loadAll();adjMatInfo();
  }catch(e){showMsg('adjMsg',humanErr(e),'err')}});
/* ===== Struktur 13 Des: monitoring, stok ringkas, peringatan, laporan per bagian ===== */
function stockStats(){
  var empty=0,low=0,value=0,active=0,belumHarga=0,dinilai=0,defisit=0;
  DATA.materials.forEach(function(m){
    if(m.inactive)return;
    active++;
    var res=DATA.issues.filter(function(x){return x.material_id===m.id&&x.status==='PENDING'&&!x.stock_override}).reduce(function(a,x){return a+x.qty},0);
    if(m.stock<0)defisit++;
    if(m.stock<=0)empty++;else if(m.stock-res<=5)low++;
    if(!priceValidJs(m))belumHarga++;
    if(m.stock>0&&priceValidJs(m)){value+=m.stock*m.last_price;dinilai++}});
  return{empty:empty,low:low,value:value,total:active,pend:pendingList().length,
    belumHarga:belumHarga,dinilai:dinilai,defisit:defisit};
}
function stockValueSub(st){return st.belumHarga?('dari '+num(st.dinilai)+' dari '+num(st.total)+' material; '+num(st.belumHarga)+' belum ada harga satuan'):'harga satuan valid'}
function sumTiles(el,tiles){if(el)el.innerHTML=tiles.map(function(t){
  return'<div class="sumtile"><div class="l">'+esc(t[0])+'</div><div class="v num">'+esc(t[1])+'</div><div class="s">'+esc(t[2])+'</div></div>'}).join('')}
function stockLineHtml(st,extra){
  var tersedia=Math.max(0,st.total-st.empty);
  return '<b>'+num(st.empty)+' habis</b> · '+num(tersedia)+' tersedia · Gudang 4000'
    +(extra||'');
}
function renderStockSummary(){
  var st=stockStats(),el=$('stockSum');
  if(el)el.innerHTML=stockLineHtml(st);
  var seg=$('stockFilterSeg');
  if(seg)Array.prototype.forEach.call(seg.querySelectorAll('button'),function(b){
    var f=b.getAttribute('data-sf');
    b.textContent=f==='semua'?('Semua '+num(st.total)):f==='habis'?('Habis '+num(st.empty)):('Menipis '+num(st.low))});
}
function renderMonitoringSpare(){
  var st=stockStats();
  var el=$('monSpareSum');
  if(el)el.innerHTML=stockLineHtml(st,' · menunggu <b>'+num(st.pend)+'</b>');
  var rows=DATA.materials.filter(function(m){return !m.inactive&&m.stock_set!==false&&availOf(m)<=5})
    .sort(function(a,b){return availOf(a)-availOf(b)}).slice(0,12);
  var list=$('monSpareList');if(!list)return;
  list.innerHTML=rows.length?'<div class="stockhead"><span>Material</span><span>Tersedia</span></div>'
    +rows.map(function(m){
    var av=availOf(m),u=unitLabel(m.unit);
    return'<div class="row"><div class="main"><strong>'+esc(namaTampil(m.name))+'</strong><div class="meta">'
      +esc(m.code)+(av<0?' · defisit':'')+'</div></div>'
      +'<div class="rowside"><div class="amt'+(av===0?' zero':'')+'">'+num(av)
      +(u==='pcs'?'':' <span class="unit">'+esc(u)+'</span>')
      +(av>0&&av<=5?'<span class="lowdot" title="Stok menipis"></span>':'')+'</div></div></div>'}).join('')
    :'<p class="empty">Tidak ada stok habis atau menipis.</p>';
}
function renderAlertPage(){
  var el=$('alertPageList');if(!el)return;
  var q=attentionQueue();
  var sub=$('alertPageSub');
  if(sub)sub.textContent=q.total?num(q.total)+' item menunggu tindakan, urut paling mendesak.'
    :'Tidak ada yang menunggu tindakan.';
  if(!q.groups.length){
    el.innerHTML='<div class="card"><p class="empty">Semua tercatat. Tidak ada yang menunggu tindakan.</p>'
      +'<button class="btn secondary small" type="button" data-go="beranda">Kembali ke Beranda</button></div>';
  }else{
    var tindakan=q.groups.filter(function(g){return g.p<=1});
    var pengingat=q.groups.filter(function(g){return g.p>1});
    el.innerHTML=(tindakan.length?'<h2 class="alertgroup">Perlu tindakan</h2><div class="card">'
        +tindakan.map(alertRowHtml).join('')+'</div>':'')
      +(pengingat.length?'<h2 class="alertgroup">Pengingat</h2><div class="card">'
        +pengingat.map(alertRowHtml).join('')+'</div>':'');
  }
  Array.prototype.forEach.call(el.querySelectorAll('[data-go]'),function(b){
    b.addEventListener('click',function(){go(b.getAttribute('data-go'))})});
}
function renderRepSections(){
  var pocEl=$('repPocTable');
  var days=[];for(var i=13;i>=0;i--)days.push(shiftDay(today(),-i));
  var rows=days.map(function(dt){
    var poc=DATA.poc.filter(function(x){return x.date===dt})[0];
    var urows=DATA.utility.filter(function(x){return x.date===dt});
    var cost=urows.length?urows.reduce(function(a,x){return a+effCost(x)},0):null;
    var nMeter={};urows.forEach(function(x){nMeter[x.meter_id]=1});
    var ratio=poc&&poc.pcs>0&&Object.keys(nMeter).length>=5?cost/(poc.pcs/1000):null;
    return{date:dt,pcs:poc?poc.pcs:null,cost:cost,ratio:ratio};
  });
  var month=today().slice(0,7);
  var pocMonth=DATA.poc.filter(function(x){return (x.date||'').slice(0,7)===month})
    .reduce(function(a,x){return a+x.pcs},0);
  var phero=$('repPocHero');
  if(phero)phero.innerHTML='<p class="hero-label">POC bulan ini</p>'
    +'<p class="hero-num num">'+num(pocMonth)+' <small>pcs</small></p>'
    +'<p class="hero-sub">Rasio biaya hanya dihitung pada hari POC dan kelima meter lengkap.</p>';
  if(pocEl){
    var rentangPoc=rentangLabel(days[0],days[days.length-1]);
    var terisiPoc=rows.filter(function(r){return r.pcs!=null});
    var avgPcs=terisiPoc.length?terisiPoc.reduce(function(a,r){return a+r.pcs},0)/terisiPoc.length:0;
    pocEl.innerHTML='<p class="daycap">14 hari terakhir · POC dalam pcs, rasio dalam rupiah per 1.000 pcs.</p>'
      +'<div class="daylist">'+rows.map(function(r){
        var d=parseD(r.date);
        if(r.pcs==null)return '<div class="dayrow emptyrow"><span><span class="dotwarn" aria-hidden="true"></span>'
          +tglShort(r.date)+' · Belum diisi</span></div>';
        var delta=avgPcs?((r.pcs-avgPcs)/avgPcs*100):0;
        var deltaTxt=(delta>=0?'+':'−')+Math.abs(delta).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1})+'% dari rata-rata';
        return '<div class="dayrow"><span class="d1">'+tglShort(r.date)+'</span>'
          +'<span class="v1">'+num(r.pcs)+' pcs</span>'
          +'<span class="d2">'+esc(HARI[d.getDay()]+(r.date===today()?' · hari ini':''))+' · '+deltaTxt+'</span>'
          +'<span class="v2" aria-label="'+esc(r.ratio==null?'rasio belum bisa dihitung':rp(r.ratio)+' per 1.000 pcs')+'">'
          +(r.ratio==null?'—':rpShort(r.ratio)+'/1.000 pcs')+'</span></div>'}).join('')
      +'</div>'
      +'<div class="reptable"><table class="rep"><caption class="sr-only">POC 14 hari ('+rentangPoc+')</caption><thead><tr><th>Tanggal</th><th class="n">POC</th><th class="n">Rp/1.000 pcs</th></tr></thead><tbody>'
      +rows.map(function(r){return'<tr><td>'+tglShort(r.date)+(r.date===today()?' (hari ini)':'')
        +'<div class="m2" style="font-size:var(--t-sm);color:var(--muted)">Biaya utility '+(r.cost==null?'belum diisi':rp(r.cost))+'</div></td>'
        +'<td class="n">'+(r.pcs==null?'Belum diisi':num(r.pcs))+'</td>'
        +'<td class="n">'+(r.ratio==null?'—':rp(r.ratio))+'</td></tr>'}).join('')
      +'</tbody></table></div><p class="caption">Rasio hanya dihitung pada hari POC dan kelima meter lengkap, sebabnya itu sebagian baris bertanda —.</p>';
  }
  var appr=DATA.issues.filter(function(x){return x.status==='APPROVED'&&(x.date||'').slice(0,7)===month});
  var pend=pendingList(),st=stockStats();
  var sum=$('repSpareSum');
  if(sum)sum.innerHTML='Disetujui bulan ini <b>'+rp(appr.reduce(function(a,x){return a+x.amount},0))+'</b> ('+appr.length
    +' pemakaian) · menunggu <b>'+pend.length+'</b> · stok habis <b>'+num(st.empty)+'</b> dari '+num(st.total)
    +' material · nilai stok <b>'+rp(st.value)+'</b> ('+esc(stockValueSub(st))+')';
  var list=$('repSpareList');
  if(list){
    var recent=DATA.issues.slice().sort(function(a,b){
      return a.date===b.date?b.id-a.id:(a.date<b.date?1:-1)}).slice(0,10);
    list.innerHTML=recent.length?recent.map(issueRowHtml).join('')
      :'<p class="empty">Belum ada pemakaian tercatat.</p>';
    bindIssueButtons(list);
  }
}
function renderPocContext(){
  var el=$('pocContext');if(!el)return;
  var date=$('pdate').value||today();
  var ex=DATA.poc.filter(function(x){return x.date===date})[0];
  var form=$('pocForm');
  if(ex){
    el.hidden=false;
    el.innerHTML='POC '+tglShort(date)+' sudah terisi <b>'+num(ex.pcs)+' pcs</b> (terkunci supaya tidak dobel). Salah angka? Koreksi di Riwayat POC.';
    if(form)Array.prototype.forEach.call(form.querySelectorAll('input,button[type=submit]'),function(i){
      if(i.id!=='pdate')i.disabled=true});
  }else{
    el.hidden=true;el.innerHTML='';
    if(form&&canInput())Array.prototype.forEach.call(form.querySelectorAll('input,button[type=submit]'),function(i){i.disabled=false});
  }
}
/* Unduh sekunder: satu baris tombol membuka sheet (K4), hanya di #laporan */
function openDownload(){
  var card=$('expCard');if(!card)return;
  sheetTrigger=$('expOpen');
  openSheet('<div class="sheethead"><h2>Unduh laporan</h2><button class="link" type="button" id="sheetClose">Tutup</button></div><div id="expSlot"></div>','Unduh laporan');
  var slot=$('expSlot');card.hidden=false;slot.appendChild(card);
  $('sheetClose').addEventListener('click',function(){
    var host=document.querySelector('[data-screen="laporan"]');
    if(host&&card.parentNode!==host){card.hidden=true;host.appendChild(card)}
    closeSheet()});
}
if($('expOpen'))$('expOpen').addEventListener('click',openDownload);



/* ===== DISIMPAN untuk PM/CM/WO nanti (owner 12 Des 21:23) =====
   Komponen pola referensi disiapkan sebagai fungsi render dorman:
   KPI maintenance, Maintenance Workload, daftar tugas, Upcoming PM.
   TIDAK dipanggil di UI live dan tanpa data palsu. Saat owner menyatakan
   ready: sediakan API PM/CM/WO, panggil fungsi ini dengan data nyata,
   tambahkan nav My Tasks. CSS: .workload/.tasklist/.upcoming-pm/.kpi. */
function renderWorkloadDormant(){return ''}
function renderTaskListDormant(){return ''}
function renderUpcomingPmDormant(){return ''}
</script>
</body>
</html>`

// ===== Backend v1: akun nyata, konfigurasi, import/export, koreksi+audit =====
// Role kode internal: admin=Administrator, operator=Operator,
// sparepart=Admin Sparepart. API menerima label maupun kode.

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
		return "Manajemen / Dept Head"
	}
	return r
}
func normalizeRole(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "admin", "administrator":
		return "admin"
	case "operator":
		return "operator"
	case "sparepart", "admin sparepart":
		return "sparepart"
	case "spv", "supervisor":
		return "spv"
	case "shiftleader", "shift leader", "sl":
		return "shiftleader"
	case "management", "dept head", "depthead", "manager":
		return "management"
	}
	return ""
}
func requireRole(w http.ResponseWriter, u User, roles ...string) bool {
	for _, r := range roles {
		if u.Role == r {
			return true
		}
	}
	errJSON(w, 403, "peran Anda tidak berhak melakukan tindakan ini")
	return false
}
func nowWITA() string {
	return time.Now().UTC().Add(8 * time.Hour).Format("2006-01-02T15:04:05+08:00")
}

// PBKDF2-HMAC-SHA256 implementasi stdlib (crypto/hmac+sha256).
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hLen := 32
	blocks := (keyLen + hLen - 1) / hLen
	var dk []byte
	for block := 1; block <= blocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}
func hashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	const iter = 210000
	h := pbkdf2SHA256([]byte(pw), salt, iter, 32)
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iter,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(h)), nil
}
func verifyPassword(pw, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 10000 || iter > 2000000 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := pbkdf2SHA256([]byte(pw), salt, iter, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}
func genPassword() (string, error) {
	const alpha = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789!@#%*-_"
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = alpha[int(b[i])%len(alpha)]
	}
	return string(b), nil
}
func audit(actor, action, entity, reason string, before, after any) {
	e := AuditEntry{ID: store.NextID, At: nowWITA(), Actor: actor, Action: action, Entity: entity, Reason: reason}
	store.NextID++
	if before != nil {
		e.Before, _ = json.Marshal(before)
	}
	if after != nil {
		e.After, _ = json.Marshal(after)
	}
	store.Audit = append(store.Audit, e)
}

// OrsSync = antrean sinkronisasi ORS (backend saja, TIDAK ditampilkan di UI
// operator — koreksi owner 12 Des 21:31). Setiap input baru/koreksi membuat
// record pending berisi data persis untuk diinput Luna ke ORS; Administrator
// membaca & menandai lewat /api/ors-queue.
type OrsSync struct {
	ID        int             `json:"id"`
	Kind      string          `json:"kind"` // utility|utility_koreksi|poc|poc_koreksi|good_issue|barang_masuk
	RefID     int             `json:"ref_id"`
	Date      string          `json:"date"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"` // pending|done|failed
	CreatedBy string          `json:"created_by"`
	CreatedAt string          `json:"created_at"`
	DoneBy    string          `json:"done_by,omitempty"`
	DoneAt    string          `json:"done_at,omitempty"`
	Note      string          `json:"note,omitempty"`
}

// enqueueOrs dipanggil di dalam transaksi snapshot/persist yang sama dengan
// inputnya, jadi input tidak pernah tersimpan tanpa antrean (dan sebaliknya).
func enqueueOrs(kind string, refID int, date, by string, payload any) {
	b, _ := json.Marshal(payload)
	store.OrsQueue = append(store.OrsQueue, OrsSync{
		ID: store.NextID, Kind: kind, RefID: refID, Date: date, Payload: b,
		Status: "pending", CreatedBy: by, CreatedAt: nowWITA()})
	store.NextID++
}
func orsUtilityPayload(x Reading) map[string]any {
	m := meterByID(x.MeterID)
	name := x.Meter
	if m != nil {
		name = m.Name
	}
	return map[string]any{"meter_id": x.MeterID, "meter": name, "tanggal": x.Date,
		"nilai_input": x.Value, "satuan": x.Unit, "pemakaian": x.Usage,
		"usage_only": x.UsageOnly, "biaya": x.Cost}
}
func findAccount(username string) *Account {
	for i := range store.Users {
		if store.Users[i].Username == username {
			return &store.Users[i]
		}
	}
	return nil
}
func publicUser(a Account) map[string]any {
	return map[string]any{"username": a.Username, "name": a.Name, "role": a.Role,
		"role_label": roleLabel(a.Role), "active": a.Active, "must_change_password": a.MustChange, "created_at": a.CreatedAt, "created_by": a.CreatedBy}
}

// migrateV1: buang data demo/mock lama, tandai reading LPG lama (satuan kg),
// dan buat akun Administrator nyata bila belum ada akun sama sekali.
// Kata sandi awal acak kuat ditulis HANYA ke file kredensial (0600):
// env ESS_ADMIN_CREDENTIAL_FILE, default admin-credential.txt di samping
// file data. Tidak pernah hardcode di UI/kode.
func migrateV1() {
	if store.Version < 1 {
		demo := map[string]bool{"admin@ess.demo": true, "operator@ess.demo": true, "sparepart@ess.demo": true}
		keepR := store.Readings[:0]
		for _, r := range store.Readings {
			if demo[r.CreatedBy] {
				continue
			}
			if r.MeterID == 2 && strings.EqualFold(r.Unit, "Kg") && r.UsageKg == nil {
				r.LegacyKg = true
				kg := r.Usage
				r.UsageKg = &kg
				r.CostStatus = "legacy_kg"
			}
			keepR = append(keepR, r)
		}
		store.Readings = keepR
		keepP := store.POCs[:0]
		for _, p := range store.POCs {
			if !demo[p.CreatedBy] {
				keepP = append(keepP, p)
			}
		}
		store.POCs = keepP
		keepI := store.Issues[:0]
		for _, is := range store.Issues {
			if !demo[is.RequestedBy] {
				keepI = append(keepI, is)
			}
		}
		store.Issues = keepI
		seedCodes := map[string]bool{"BRG-001": true, "BLT-001": true, "FLT-001": true}
		usedMat := map[int]bool{}
		for _, is := range store.Issues {
			usedMat[is.MaterialID] = true
		}
		keepM := store.Materials[:0]
		for _, m := range store.Materials {
			if seedCodes[m.Code] && !usedMat[m.ID] {
				continue
			}
			keepM = append(keepM, m)
		}
		store.Materials = keepM
		store.Version = 1
		audit("system", "migrasi_v1_hapus_demo", "store", "akun demo dan data mock dihapus; keadaan awal kosong jujur kecuali master meter dan Administrator", nil, nil)
	}
	if len(store.Users) == 0 {
		credPath := os.Getenv("ESS_ADMIN_CREDENTIAL_FILE")
		if credPath == "" {
			credPath = filepath.Join(filepath.Dir(dataPath), "admin-credential.txt")
		}
		// Bila file kredensial sudah ada (mis. qa/admin-credential.txt yang
		// disalin integrator ke server + env diarahkan ke sana), pakai kata
		// sandi di file itu agar kredensial laporan koordinator berlaku.
		pw := ""
		if b, err := os.ReadFile(credPath); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "password:") {
					pw = strings.TrimSpace(strings.TrimPrefix(line, "password:"))
				}
			}
		}
		// Sandi acak hasil generate = sandi awal, wajib diganti login pertama.
		// Sandi yang ditulis sendiri operator di file kredensial sebelum
		// server pertama jalan adalah pilihan operator itu sendiri (alur
		// deploy/QA existing), tidak dipaksa ganti.
		generated := pw == ""
		var err error
		if generated {
			pw, err = genPassword()
		}
		if err != nil {
			log.Fatalf("ESS: gagal membuat kata sandi Administrator: %v", err)
		}
		h, err := hashPassword(pw)
		if err != nil {
			log.Fatalf("ESS: gagal hash kata sandi Administrator: %v", err)
		}
		content := "ESS Administrator awal\nusername: administrator\npassword: " + pw +
			"\nDibuat: " + nowWITA() + "\nSegera ganti lewat reset kata sandi dan hapus file ini.\n"
		if err := os.WriteFile(credPath, []byte(content), 0600); err != nil {
			log.Fatalf("ESS: file kredensial Administrator gagal ditulis (%s): %v", credPath, err)
		}
		os.Chmod(credPath, 0600)
		store.Users = append(store.Users, Account{Username: "administrator", Name: "Administrator",
			Role: "admin", PassHash: h, Active: true, CreatedAt: nowWITA(), CreatedBy: "system", MustChange: generated})
		audit("system", "buat_administrator_awal", "user:administrator", "kredensial awal ditulis ke file kredensial 0600", nil, map[string]string{"username": "administrator", "role": "admin"})
		log.Printf("ESS: akun Administrator dibuat; kredensial awal di %s (0600)", credPath)
	}
}

// --- Angka format Indonesia untuk import/laporan ---
func parseNumID(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
	s = strings.TrimPrefix(s, "Rp")
	if s == "" {
		return 0, fmt.Errorf("kosong")
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Count(s, ".") > 1 {
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !finite(v) {
		return 0, fmt.Errorf("angka tidak valid: %s", s)
	}
	return v, nil
}
func fmtNum(v float64) string {
	s := strconv.FormatFloat(round(v), 'f', -1, 64)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, frac := s, ""
	if i := strings.Index(s, "."); i >= 0 {
		intPart, frac = s[:i], s[i+1:]
	}
	var groups []string
	for len(intPart) > 3 {
		groups = append([]string{intPart[len(intPart)-3:]}, groups...)
		intPart = intPart[:len(intPart)-3]
	}
	groups = append([]string{intPart}, groups...)
	out := strings.Join(groups, ".")
	if frac != "" {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}
func fmtRp(v float64) string { return "Rp" + fmtNum(math.Round(v)) }
func costVal(r Reading) float64 {
	if r.Cost == nil {
		return 0
	}
	return *r.Cost
}

// --- Import CSV/XLSX ---
func readImportBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("berkas terlalu besar atau gagal dibaca (maks 10 MB)")
	}
	return body, nil
}
func readImportRows(r *http.Request) ([][]string, error) {
	body, err := readImportBody(r)
	if err != nil {
		return nil, err
	}
	return parseImportRows(body, r.Header.Get("Content-Type"))
}
func parseImportRows(body []byte, contentType string) ([][]string, error) {
	if len(body) >= 2 && body[0] == 'P' && body[1] == 'K' {
		return xlsxRows(body)
	}
	text := strings.TrimPrefix(string(body), "\ufeff")
	// Dukung multipart sederhana: ambil bagian CSV di antara header part.
	if strings.Contains(contentType, "multipart/") {
		return nil, fmt.Errorf("kirim berkas sebagai body mentah (text/csv atau xlsx), bukan multipart")
	}
	first := strings.SplitN(text, "\n", 2)[0]
	delim := ','
	if strings.Contains(first, ";") {
		delim = ';'
	}
	cr := csv.NewReader(strings.NewReader(text))
	cr.Comma = delim
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV tidak valid: %v", err)
	}
	return rows, nil
}
func colIndex(ref string) int {
	n := 0
	for _, c := range ref {
		if c >= 'A' && c <= 'Z' {
			n = n*26 + int(c-'A'+1)
		} else if c >= 'a' && c <= 'z' {
			n = n*26 + int(c-'a'+1)
		} else {
			break
		}
	}
	return n - 1
}
func xlsxRows(body []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("XLSX tidak valid")
	}
	files := map[string]*zip.File{}
	var sheet *zip.File
	for _, f := range zr.File {
		files[f.Name] = f
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") && sheet == nil {
			sheet = f
		}
	}
	if sheet == nil {
		return nil, fmt.Errorf("XLSX tidak punya sheet")
	}
	var shared []string
	if sf, ok := files["xl/sharedStrings.xml"]; ok {
		rc, _ := sf.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		var ss struct {
			SI []struct {
				T []string `xml:"t"`
				R []struct {
					T string `xml:"t"`
				} `xml:"r"`
			} `xml:"si"`
		}
		if xml.Unmarshal(data, &ss) == nil {
			for _, si := range ss.SI {
				txt := strings.Join(si.T, "")
				for _, r := range si.R {
					txt += r.T
				}
				shared = append(shared, txt)
			}
		}
	}
	rc, err := sheet.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	var ws struct {
		Rows []struct {
			Cells []struct {
				Ref string `xml:"r,attr"`
				T   string `xml:"t,attr"`
				V   string `xml:"v"`
				IS  struct {
					T string `xml:"t"`
				} `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xml.Unmarshal(data, &ws); err != nil {
		return nil, fmt.Errorf("sheet XLSX tidak valid: %v", err)
	}
	var out [][]string
	for _, row := range ws.Rows {
		maxc := 0
		vals := map[int]string{}
		for _, c := range row.Cells {
			idx := colIndex(c.Ref)
			if idx < 0 {
				idx = len(vals)
			}
			v := c.V
			if c.T == "s" {
				if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(shared) {
					v = shared[n]
				}
			} else if c.T == "inlineStr" {
				v = c.IS.T
			}
			vals[idx] = v
			if idx+1 > maxc {
				maxc = idx + 1
			}
		}
		line := make([]string, maxc)
		for i, v := range vals {
			line[i] = v
		}
		out = append(out, line)
	}
	return out, nil
}

type importResult struct {
	Row    int    `json:"row"`
	Status string `json:"status"` // sukses | dilewati | gagal (UI: siap | duplikat | ditolak)
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail"`
	Before any    `json:"before,omitempty"`
	After  any    `json:"after,omitempty"`
}

func importCounts() map[string]int {
	return map[string]int{"readings": len(store.Readings), "pocs": len(store.POCs),
		"materials": len(store.Materials), "issues": len(store.Issues),
		"tools": len(store.Tools), "calibration": len(store.CalSched)}
}
func importFingerprint(kind string, body []byte) string {
	var coll any
	switch kind {
	case "utility", "utility-usage":
		coll = store.Readings
	case "poc":
		coll = store.POCs
	case "materials":
		coll = store.Materials
	case "issues":
		coll = store.Issues
	case "tools":
		coll = store.Tools
	case "calibration":
		coll = store.CalSched
	}
	b, _ := json.Marshal(coll)
	return hash(kind + "|" + string(body) + "|" + string(b) + "|" + strconv.Itoa(store.NextID))
}

func headerMap(row []string) map[string]int {
	m := map[string]int{}
	for i, h := range row {
		m[strings.ToLower(strings.TrimSpace(h))] = i
	}
	return m
}
func cell(row []string, h map[string]int, names ...string) string {
	for _, n := range names {
		if i, ok := h[n]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
	}
	return ""
}
func importHandler(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		roles := []string{"admin"}
		if kind == "materials" {
			roles = []string{"admin", "sparepart"}
		}
		if !ok || !requireRole(w, u, roles...) {
			return
		}
		// Fase 2 M6: pratinjau dry-run satu mesin validasi yang sama.
		dryRun := r.URL.Query().Get("preview") == "1" || r.URL.Query().Get("dry_run") == "1" ||
			strings.HasSuffix(r.URL.Path, "/preview")
		importReason := strings.TrimSpace(r.Header.Get("X-Import-Reason"))
		if importReason == "" {
			importReason = strings.TrimSpace(r.URL.Query().Get("reason"))
		}
		body, err := readImportBody(r)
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
		headRow := 0
		known := map[string]bool{"date": true, "tanggal": true, "code": true, "kode": true, "material no": true, "period": true, "periode": true, "meter_id": true, "nama_meter": true, "meter": true}
		for i := 0; i < len(rows) && i < 3; i++ {
			hm := headerMap(rows[i])
			for k := range hm {
				if known[k] {
					headRow = i
					i = len(rows)
					break
				}
			}
		}
		h := headerMap(rows[headRow])
		dataRows := rows[headRow+1:]
		rowBase := headRow + 2
		mu.Lock()
		defer mu.Unlock()
		token := importFingerprint(kind, body)
		if !dryRun {
			if sent := strings.TrimSpace(r.Header.Get("X-Preview-Token")); sent != "" && sent != token {
				errJSONCode(w, 409, "PRATINJAU_KEDALUWARSA",
					"Data berubah sejak pratinjau. Pratinjau ulang berkasnya.", nil)
				return
			}
		}
		countsBefore := importCounts()
		snap := snapshot()
		results := []importResult{}
		add := func(row int, status, detail string) {
			code := map[string]string{"sukses": "OK", "dilewati": "DUPLIKAT", "gagal": "DITOLAK"}[status]
			results = append(results, importResult{Row: row, Status: status, Code: code, Detail: detail})
		}
		addFull := func(row int, status, code, detail string, before, after any) {
			results = append(results, importResult{Row: row, Status: status, Code: code, Detail: detail, Before: before, After: after})
		}
		_ = addFull
		switch kind {
		case "utility":
			type item struct {
				row, meterID int
				date         string
				value        float64
				prev         *float64
			}
			var items []item
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				date := cell(row, h, "date", "tanggal")
				mid, mcode := resolveMeter(cell(row, h, "meter_id"),
					cell(row, h, "meter", "meter_name", "nama_meter"))
				val, verr := parseNumID(cell(row, h, "value", "nilai", "angka_meter", "pemakaian"))
				if mcode != "" {
					addFull(rn, "gagal", mcode, "nama meter tidak dikenal atau tidak cocok; gunakan Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP (meter_id lama tetap diterima)", nil, nil)
					continue
				}
				if verr != nil {
					addFull(rn, "gagal", "ANGKA_TIDAK_VALID", meterLabelOf(mid)+" "+date+": angka meter tidak terbaca, perbaiki berkasnya", nil, nil)
					continue
				}
				it := item{row: rn, meterID: mid, date: date, value: val}
				if ps := cell(row, h, "previous", "previous_value", "angka_sebelumnya"); ps != "" {
					if pv, perr := parseNumID(ps); perr == nil {
						it.prev = &pv
					}
				}
				items = append(items, it)
			}
			sort.Slice(items, func(a, b int) bool {
				if items[a].meterID != items[b].meterID {
					return items[a].meterID < items[b].meterID
				}
				return items[a].date < items[b].date
			})
			touched := map[int]bool{}
			for _, it := range items {
				dup := false
				for _, rd := range store.Readings {
					if rd.MeterID == it.meterID && rd.Date == it.date {
						dup = true
					}
				}
				if dup {
					add(it.row, "dilewati", "duplikat: "+meterLabelOf(it.meterID)+" "+it.date+" sudah tercatat, baris dilewati dan data lama tidak ditimpa")
					continue
				}
				if it.prev != nil {
					if _, has := store.Config.MeterInitial[strconv.Itoa(it.meterID)]; !has {
						hasPrior := false
						for _, rd := range store.Readings {
							if rd.MeterID == it.meterID {
								hasPrior = true
							}
						}
						if !hasPrior {
							if store.Config.MeterInitial == nil {
								store.Config.MeterInitial = map[string]float64{}
							}
							store.Config.MeterInitial[strconv.Itoa(it.meterID)] = *it.prev
						}
					}
				}
				x, e := calc(it.meterID, it.date, it.value)
				if e != "" {
					add(it.row, "gagal", e)
					continue
				}
				x.ID = store.NextID
				store.NextID++
				x.CreatedBy = u.Email
				store.Readings = append(store.Readings, x)
				touched[it.meterID] = true
				add(it.row, "sukses", fmt.Sprintf("%s %s pemakaian %s", meterLabelOf(x.MeterID), x.Date, fmtNum(x.Usage)))
			}
			for mid := range touched {
				if !recalcMeter(mid) {
					store = snap
					if dryRun {
						for i := range results {
							if results[i].Status == "sukses" {
								results[i].Status = "gagal"
								results[i].Code = "HASIL_NEGATIF"
								results[i].Detail += " — ditolak: menghasilkan pemakaian negatif, periksa angka meternya"
							}
						}
						writeJSON(w, 200, importResponse(kind, true, token, results, countsBefore, importReason, u))
						return
					}
					errJSON(w, 400, "impor menghasilkan pemakaian negatif, ditolak; data lama utuh")
					return
				}
			}
		case "poc":
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				date := cell(row, h, "date", "tanggal")
				pcsF, perr := parseNumID(cell(row, h, "pcs"))
				if e := checkDate(date); e != "" || perr != nil || pcsF != math.Trunc(pcsF) || validatePOC(int(pcsF), nil) != "" {
					add(rn, "gagal", "tanggal atau pcs tidak valid")
					continue
				}
				dup := false
				for _, p := range store.POCs {
					if p.Date == date {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "POC tanggal itu sudah ada (idempoten)")
					continue
				}
				var weight, ton *float64
				if ws := cell(row, h, "weight", "berat_per_pcs"); ws != "" {
					wv, werr := parseNumID(ws)
					if werr != nil || wv <= 0 || wv > 10 {
						add(rn, "gagal", "berat per pcs tidak valid")
						continue
					}
					weight = &wv
					tv := round(pcsF * wv / 1000)
					ton = &tv
				}
				store.POCs = append(store.POCs, POC{ID: store.NextID, Date: date, PCS: int(pcsF), Weight: weight, Ton: ton, CreatedBy: u.Email})
				store.NextID++
				add(rn, "sukses", fmt.Sprintf("POC %s %s pcs", date, fmtNum(pcsF)))
			}
		case "materials":
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				code := cell(row, h, "code", "kode", "material no", "material_no")
				name := cell(row, h, "name", "nama", "description", "deskripsi")
				unit := cell(row, h, "unit", "satuan")
				stock := 0.0
				var serr error
				if ss := cell(row, h, "stock", "stok", "stok_awal"); ss != "" {
					stock, serr = parseNumID(ss)
				}
				price, prerr := parseNumID(cell(row, h, "last_price", "harga", "unit price", "unit_price"))
				if cell(row, h, "last_price", "harga", "unit price", "unit_price") == "" {
					price, prerr = 0, nil
				}
				if code == "" || name == "" || unit == "" || serr != nil || prerr != nil || stock < 0 || price < 0 {
					add(rn, "gagal", "kode/nama/satuan/stok awal/harga satuan tidak valid, perbaiki berkasnya")
					continue
				}
				dup := false
				for _, m := range store.Materials {
					if strings.EqualFold(m.Code, code) {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "duplikat: kode material "+code+" sudah ada, baris dilewati dan data lama tidak ditimpa")
					continue
				}
				// Fase 2 H5: stok awal/harga wajib beralasan tercatat.
				reason := cell(row, h, "reason", "alasan")
				if reason == "" {
					reason = importReason
				}
				if (stock > 0 || price > 1) && len(strings.TrimSpace(reason)) < 5 {
					addFull(rn, "gagal", "ALASAN_STOK_AWAL_WAJIB",
						code+" "+name+": stok awal/harga satuan wajib disertai alasan (kolom reason/alasan), baris ditolak", nil, nil)
					continue
				}
				stockCol := cell(row, h, "stock", "stok", "stok_awal")
				nm := Material{ID: store.NextID, Code: code, Name: name, Unit: unit, Stock: stock, LastPrice: price,
					Store:    cell(row, h, "store", "store location", "store_location"),
					Inactive: strings.EqualFold(cell(row, h, "active", "aktif"), "no") || strings.EqualFold(cell(row, h, "active", "aktif"), "tidak"),
					StockSet: stockCol != "", PriceSet: price > 1}
				store.Materials = append(store.Materials, nm)
				store.NextID++
				if stock > 0 || price > 1 {
					before := materialAuditState(Material{Code: code, Name: name, Unit: unit})
					audit(u.Email, "penetapan_stok_awal", "material:"+code, strings.TrimSpace(reason),
						before, materialAuditState(nm))
				}
				detail := code + " " + name + ", stok awal " + fmtNum(stock) + " " + unit
				if price > 1 {
					detail += ", harga satuan " + fmtRp(price)
				} else {
					detail += ", harga satuan belum ditetapkan"
				}
				add(rn, "sukses", detail)
			}
		case "utility-usage":
			touchedUsage := map[int]bool{}
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				date := cell(row, h, "date", "tanggal")
				mid, mcode := resolveMeter(cell(row, h, "meter_id"),
					cell(row, h, "meter", "meter_name", "nama_meter"))
				usage, uerr := parseNumID(cell(row, h, "usage", "pemakaian"))
				m := meterByID(mid)
				if mcode != "" || m == nil {
					addFull(rn, "gagal", "METER_TIDAK_DIKENAL", "nama meter tidak dikenal atau tidak cocok; gunakan Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP (meter_id lama tetap diterima)", nil, nil)
					continue
				}
				if uerr != nil || usage < 0 || usage > 10000 || checkDate(date) != "" {
					add(rn, "gagal", meterLabelOf(mid)+" "+date+": tanggal/pemakaian tidak valid, perbaiki berkasnya")
					continue
				}
				dup := false
				for _, rd := range store.Readings {
					if rd.MeterID == mid && rd.Date == date {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "duplikat: "+meterLabelOf(mid)+" "+date+" sudah tercatat, baris dilewati dan data lama tidak ditimpa")
					continue
				}
				unit := cell(row, h, "unit", "satuan")
				x := Reading{ID: store.NextID, MeterID: mid, Meter: m.Name, Date: date,
					Previous: 0, Value: usage, Usage: usage, Status: "OK",
					UsageOnly: true, Origin: "ORS_IMPORT", CreatedBy: u.Email}
				if mid == 2 {
					x.LegacyKg = true
					x.Unit = "Kg"
					kg := usage
					x.UsageKg = &kg
				} else {
					x.Unit = unit
					if x.Unit == "" {
						x.Unit = m.Unit
					}
				}
				applyCost(&x, m)
				store.NextID++
				store.Readings = append(store.Readings, x)
				touchedUsage[mid] = true
				add(rn, "sukses", fmt.Sprintf("%s %s pemakaian %s %s", meterLabelOf(x.MeterID), x.Date, fmtNum(x.Usage), x.Unit))
			}
			for mid := range touchedUsage {
				if !recalcMeter(mid) {
					store = snap
					if dryRun {
						for i := range results {
							if results[i].Status == "sukses" {
								results[i].Status = "gagal"
								results[i].Code = "HASIL_NEGATIF"
								results[i].Detail += " — ditolak: menghasilkan pemakaian negatif, periksa angka meternya"
							}
						}
						writeJSON(w, 200, importResponse(kind, true, token, results, countsBefore, importReason, u))
						return
					}
					errJSON(w, 400, "impor menghasilkan pemakaian negatif, ditolak; data lama utuh")
					return
				}
			}
		case "issues":
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				date := cell(row, h, "date", "tanggal")
				code := cell(row, h, "code", "kode", "material no")
				name := cell(row, h, "name", "nama", "description")
				unit := cell(row, h, "unit", "satuan")
				qty, qerr := parseNumID(cell(row, h, "qty", "jumlah"))
				price, perr := parseNumID(cell(row, h, "unit_price", "unit price", "price", "harga"))
				amount, aerr := parseNumID(cell(row, h, "amount", "nilai"))
				if aerr != nil || amount == 0 {
					amount = round(qty * price)
				}
				if code == "" || name == "" || qerr != nil || perr != nil || qty <= 0 || checkDate(date) != "" {
					add(rn, "gagal", "tanggal/kode/jumlah/harga satuan tidak valid, perbaiki berkasnya")
					continue
				}
				// Fase 2 H5: riwayat tanpa persetujuan tercatat tidak boleh
				// menjadi APPROVED palsu.
				approver := cell(row, h, "approved_by", "approver", "disetujui_oleh", "penyetuju")
				if approver == "" || strings.EqualFold(approver, "ORS (impor)") {
					addFull(rn, "gagal", "TANPA_PERSETUJUAN_TERCATAT",
						code+" "+name+" "+date+": riwayat pemakaian tanpa persetujuan tercatat ditolak; isi kolom penyetuju dengan penyetuju sebenarnya", nil, nil)
					continue
				}
				var mat *Material
				for j := range store.Materials {
					if strings.EqualFold(store.Materials[j].Code, code) {
						mat = &store.Materials[j]
					}
				}
				if mat == nil {
					store.Materials = append(store.Materials, Material{ID: store.NextID, Code: code, Name: name, Unit: unit, Stock: 0, LastPrice: price, Store: "4000", PriceSet: price > 1})
					store.NextID++
					mat = &store.Materials[len(store.Materials)-1]
				}
				dup := false
				for _, is := range store.Issues {
					if is.Date == date && is.MaterialID == mat.ID && is.Qty == qty && is.Amount == amount && is.Origin == "ORS_IMPORT" {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "duplikat: riwayat pemakaian "+code+" "+date+" sudah tercatat, baris dilewati")
					continue
				}
				requester := cell(row, h, "requested_by", "peminta")
				if requester == "" {
					requester = approver
				}
				store.Issues = append(store.Issues, Issue{ID: store.NextID, Date: date, MaterialID: mat.ID,
					Material: name, Qty: qty, Price: price, Amount: amount, Store: "4000",
					Reason: "Riwayat pemakaian ORS", JobRef: "ORS", Status: "APPROVED",
					RequestedBy: requester, ApprovedBy: approver, Origin: "ORS_IMPORT",
					AmountKnown: price > 1})
				store.NextID++
				add(rn, "sukses", code+" "+name+" "+date+" (riwayat, stok tidak diubah, disetujui "+approver+")")
			}
		case "tools":
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				code := cell(row, h, "code", "kode")
				name := cell(row, h, "name", "nama")
				if code == "" || name == "" {
					add(rn, "gagal", "kode/nama alat tidak valid")
					continue
				}
				dup := false
				for _, t := range store.Tools {
					if strings.EqualFold(t.Code, code) {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "kode alat sudah ada (idempoten)")
					continue
				}
				act := cell(row, h, "active", "aktif")
				store.Tools = append(store.Tools, Tool{ID: store.NextID, Code: code, Name: name,
					Location: cell(row, h, "location", "lokasi"), Parameter: cell(row, h, "parameter"),
					Brand: cell(row, h, "brand", "merk"), Range: cell(row, h, "range"),
					Resolution: cell(row, h, "resolution", "resolusi"),
					Inactive:   strings.Contains(strings.ToLower(act), "tidak") || strings.EqualFold(act, "no"),
					Origin:     "ORS_IMPORT"})
				store.NextID++
				add(rn, "sukses", code+" "+name)
			}
		case "calibration":
			for i, row := range dataRows {
				rn := i + rowBase
				if strings.Join(row, "") == "" {
					continue
				}
				period := cell(row, h, "period", "periode")
				code := cell(row, h, "code", "kode")
				name := cell(row, h, "name", "nama")
				if _, perr := time.Parse("2006-01", period); perr != nil || code == "" || name == "" {
					add(rn, "gagal", "periode/kode/nama jadwal tidak valid")
					continue
				}
				due := cell(row, h, "due_date", "tanggal_jatuh_tempo", "jatuh_tempo")
				if due != "" && !validDate(due) {
					add(rn, "gagal", "tanggal jatuh tempo tidak valid")
					continue
				}
				dup := false
				for _, cs := range store.CalSched {
					if cs.Period == period && strings.EqualFold(cs.Code, code) {
						dup = true
					}
				}
				if dup {
					add(rn, "dilewati", "jadwal kalibrasi itu sudah ada (idempoten)")
					continue
				}
				st := cell(row, h, "status")
				store.CalSched = append(store.CalSched, CalSchedule{ID: store.NextID, Period: period, Code: code,
					Name: name, Location: cell(row, h, "location", "lokasi"), Status: st, Origin: "ORS_IMPORT", DueDate: due})
				store.NextID++
				add(rn, "sukses", period+" "+code+" "+name)
			}
		}
		if dryRun {
			// Pratinjau tidak menyimpan apa pun, termasuk audit.
			store = snap
			writeJSON(w, 200, importResponse(kind, true, token, results, countsBefore, importReason, u))
			return
		}
		resp := importResponse(kind, false, token, results, countsBefore, importReason, u)
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, resp)
	}
}

// importResponse: bentuk respons sama untuk pratinjau dan konfirmasi.
// Mode simpan menulis audit ringkasan sebelum/sesudah; pratinjau tidak.
func importResponse(kind string, preview bool, token string,
	results []importResult, countsBefore map[string]int, importReason string, u User) map[string]any {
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
	resp := map[string]any{"kind": kind, "preview": preview, "dry_run": preview,
		"preview_token": token, "diterima": sukses, "duplikat": dilewati, "ditolak": gagal,
		"sukses": sukses, "dilewati": dilewati, "gagal": gagal, "results": results}
	if !preview {
		audit(u.Email, "import_"+kind, "import:"+kind, importReason,
			map[string]any{"jumlah_sebelum": countsBefore},
			map[string]any{"jumlah_sesudah": importCounts(), "diterima": sukses,
				"duplikat": dilewati, "ditolak": gagal, "kode_jenis": kind,
				"stok_awal_beralasan": kind == "materials"})
	}
	return resp
}

// --- Laporan & export ---
func monthRange(month string) (string, string, string) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return "", "", ""
	}
	start := t.Format("2006-01-02")
	end := t.AddDate(0, 1, -1).Format("2006-01-02")
	prev := t.AddDate(0, -1, 0).Format("2006-01")
	return start, end, prev
}

type meterAgg struct {
	Meter      Meter
	Usage      float64
	UsageKg    float64
	HasKg      bool
	UsageMmbtu float64
	Cost       float64
	CostKnown  bool
	Days       int
	PrevCost   float64
	PrevDays   int
}

func aggregate(start, end, prevStart, prevEnd string) []meterAgg {
	var out []meterAgg
	for _, m := range enrichedMeters() {
		a := meterAgg{Meter: m, CostKnown: true}
		for _, r := range store.Readings {
			if r.MeterID != m.ID {
				continue
			}
			if r.Date >= start && r.Date <= end {
				a.Usage += r.Usage
				a.Days++
				if r.UsageKg != nil {
					a.UsageKg += *r.UsageKg
					a.HasKg = true
				}
				if r.UsageMmbtu != nil {
					a.UsageMmbtu += *r.UsageMmbtu
				} else if r.MeterID == 2 {
					a.UsageMmbtu += r.Usage * gasMmbtuFactor
				}
				if r.Cost == nil {
					a.CostKnown = false
				} else {
					a.Cost += *r.Cost
				}
			}
			if prevStart != "" && r.Date >= prevStart && r.Date <= prevEnd {
				a.PrevDays++
				if r.Cost != nil {
					a.PrevCost += *r.Cost
				}
			}
		}
		out = append(out, a)
	}
	return out
}
func buildReport(period, key string) (title string, rows [][]string, summary map[string]any, errMsg string) {
	summary = map[string]any{"period": period, "key": key}
	if period == "daily" {
		if e := checkDate(key); e != "" {
			return "", nil, nil, e
		}
		title = "Laporan Harian ESS " + key
		rows = [][]string{{"Meter", "Satuan", "Pemakaian", "Pemakaian (kg)", "Pemakaian (MMBtu)", "Biaya", "Status"}}
		total := 0.0
		perMeter := []map[string]any{}
		for _, m := range enrichedMeters() {
			var found *Reading
			for i := range store.Readings {
				if store.Readings[i].MeterID == m.ID && store.Readings[i].Date == key {
					found = &store.Readings[i]
				}
			}
			if found == nil {
				rows = append(rows, []string{meterLabelOf(m.ID), satuanTampilGo(m.Unit), "Belum diisi", "", "", "", "Belum diisi"})
				perMeter = append(perMeter, map[string]any{"meter_id": m.ID, "name": meterLabelOf(m.ID), "status": "BELUM_DIISI"})
				continue
			}
			kg, mmbtu, cost := "", "", ""
			if found.UsageKg != nil {
				kg = fmtNum(*found.UsageKg)
			}
			if found.MeterID == 2 {
				mv := found.Usage * gasMmbtuFactor
				if found.UsageMmbtu != nil {
					mv = *found.UsageMmbtu
				}
				mmbtu = fmtNum(mv)
			}
			if found.Cost != nil {
				cost = fmtRp(*found.Cost)
				total += *found.Cost
			}
			rows = append(rows, []string{meterLabelOf(m.ID), satuanTampilGo(m.Unit), fmtNum(found.Usage * multOf(m, found)), kg, mmbtu, cost, statusTampilGo(found.Status)})
			var mmbtuVal *float64
			if found.MeterID == 2 {
				mv := round(found.Usage * gasMmbtuFactor)
				if found.UsageMmbtu != nil {
					mv = *found.UsageMmbtu
				}
				mmbtuVal = &mv
			}
			perMeter = append(perMeter, map[string]any{"meter_id": m.ID, "name": meterLabelOf(m.ID), "usage": round(found.Usage * multOf(m, found)),
				"usage_kg": found.UsageKg, "usage_mmbtu": mmbtuVal, "cost": found.Cost, "status": found.Status})
		}
		rows = append(rows, []string{"Total biaya utility", "", "", "", "", fmtRp(total), ""})
		var poc *POC
		for i := range store.POCs {
			if store.POCs[i].Date == key {
				poc = &store.POCs[i]
			}
		}
		if poc != nil {
			rows = append(rows, []string{"POC", "pcs", fmtNum(float64(poc.PCS)), "", "", "", "Normal"})
		} else {
			rows = append(rows, []string{"POC", "pcs", "Belum diisi", "", "", "", "Belum diisi"})
		}
		sp := 0.0
		for _, is := range store.Issues {
			if is.Date == key && is.Status == "APPROVED" {
				sp += is.Amount
			}
		}
		rows = append(rows, []string{"Pemakaian disetujui", "", "", "", "", fmtRp(sp), ""})
		summary["total_utility_cost"] = round(total)
		summary["meters"] = perMeter
		summary["poc"] = poc
		summary["sparepart_approved_cost"] = round(sp)
		return title, rows, summary, ""
	}
	// monthly, key YYYY-MM — Fase 2 M2 basis setara tanggal yang sama.
	start, end, prev := monthRange(key)
	if start == "" {
		return "", nil, nil, "bulan tidak valid, gunakan format YYYY-MM"
	}
	basis := basisBulan(key)
	ps, pe, _ := monthRange(prev)
	title = "Laporan Bulanan ESS " + key
	rows = [][]string{{"Meter", "Satuan", "Total pemakaian", "Total (kg)", "Total (MMBtu)", "Hari tercatat", "Biaya",
		fmt.Sprintf("Biaya bulan lalu (tgl 1–%d)", basis.Days), "Perubahan % (basis setara)"}}
	rows = append(rows, []string{"Basis perbandingan", basis.Label, "", "", "", "", "", "", ""})
	curRange := map[int]float64{}
	curRangeTotal := 0.0
	for _, a := range aggregate(basis.CurrentFrom, basis.CurrentTo, "", "") {
		curRange[a.Meter.ID] = a.Cost
		curRangeTotal += a.Cost
	}
	fullPrevTotal := 0.0
	for _, a := range aggregate(ps, pe, "", "") {
		fullPrevTotal += a.Cost
	}
	total, prevTotal, unknown := 0.0, 0.0, false
	perMeter := []map[string]any{}
	for _, a := range aggregate(start, end, basis.PreviousFrom, basis.PreviousTo) {
		kg, mmbtu := "", ""
		if a.HasKg {
			kg = fmtNum(a.UsageKg)
		}
		if a.Meter.ID == 2 {
			mmbtu = fmtNum(a.UsageMmbtu)
		}
		cost := fmtRp(a.Cost)
		if !a.CostKnown {
			cost = "belum bisa dihitung penuh"
			unknown = true
		}
		deltaVal := deltaPct(curRange[a.Meter.ID], a.PrevCost)
		delta := ""
		if deltaVal != nil {
			delta = fmtNum(*deltaVal) + "%"
		}
		rows = append(rows, []string{meterLabelOf(a.Meter.ID), satuanTampilGo(a.Meter.Unit), fmtNum(a.Usage * multOf(a.Meter, nil)), kg, mmbtu,
			strconv.Itoa(a.Days), cost, fmtRp(a.PrevCost), delta})
		total += a.Cost
		prevTotal += a.PrevCost
		perMeter = append(perMeter, map[string]any{"meter_id": a.Meter.ID, "name": meterLabelOf(a.Meter.ID),
			"usage": round(a.Usage * multOf(a.Meter, nil)), "usage_kg": round(a.UsageKg), "usage_mmbtu": round(a.UsageMmbtu), "days": a.Days,
			"cost": round(a.Cost), "cost_known": a.CostKnown, "prev_month_cost": round(a.PrevCost),
			"prev_month_same_period_cost": round(a.PrevCost), "prev_days": a.PrevDays, "delta_pct": deltaVal})
	}
	totalDelta := deltaPct(curRangeTotal, prevTotal)
	totalDeltaStr := ""
	if totalDelta != nil {
		totalDeltaStr = fmtNum(*totalDelta) + "%"
	}
	rows = append(rows, []string{"Total biaya utility", "", "", "", "", "", fmtRp(total), fmtRp(prevTotal), totalDeltaStr})
	// Tren harian: hari kosong belum diisi (null), bukan Rp0; berhenti hari ini.
	rows = append(rows, []string{"Tren biaya harian", "Tanggal", "Biaya utility", "", "", "", "", "", ""})
	trend := []map[string]any{}
	trendEnd := end
	if key == todayWITA()[:7] && todayWITA() < trendEnd {
		trendEnd = todayWITA()
	}
	for d := start; d <= trendEnd; {
		c, n := 0.0, 0
		seen := map[int]bool{}
		for _, r := range store.Readings {
			if r.Date == d {
				c += costVal(r)
				if !seen[r.MeterID] {
					seen[r.MeterID] = true
					n++
				}
			}
		}
		if n == 0 {
			rows = append(rows, []string{"", d, "Belum diisi", "", "", "", "", "", ""})
			trend = append(trend, map[string]any{"date": d, "cost": nil, "has_data": false,
				"meters_recorded": 0, "status": "belum_diisi"})
		} else {
			rows = append(rows, []string{"", d, fmtRp(c), "", "", "", "", "", ""})
			trend = append(trend, map[string]any{"date": d, "cost": round(c), "has_data": true,
				"meters_recorded": n, "status": "tercatat"})
		}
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
	sp := 0.0
	for _, is := range store.Issues {
		if is.Date >= start && is.Date <= end && is.Status == "APPROVED" {
			sp += is.Amount
		}
	}
	rows = append(rows, []string{"POC total", "pcs", fmtNum(float64(pocTotal)), "", "", strconv.Itoa(pocDays), "", "", ""})
	rows = append(rows, []string{"Pemakaian disetujui", "", "", "", "", "", fmtRp(sp), "", ""})
	// Biaya/1.000 pcs basis hari lengkap yang sama, pembanding setara.
	rCost, rPcs, rDays, rFirst, rLast := ratioPer1000(start, end)
	var ratioVal, ratioPrevVal any
	if rPcs > 0 {
		ratioVal = round(rCost / (float64(rPcs) / 1000))
	}
	pCost, pPcs, pDays, _, _ := ratioPer1000(basis.PreviousFrom, basis.PreviousTo)
	if pPcs > 0 {
		ratioPrevVal = round(pCost / (float64(pPcs) / 1000))
	}
	ratioLabel := fmt.Sprintf("%d hari lengkap (5 meter + POC)", rDays)
	if rDays == 1 {
		ratioLabel += " — belum mewakili bulan"
	} else if rDays > 1 {
		ratioLabel += fmt.Sprintf(", tanggal %s–%s", rFirst, rLast)
	}
	summary["total_utility_cost"] = round(total)
	summary["prev_month_total_utility_cost"] = round(prevTotal)
	summary["prev_month_same_period_total_utility_cost"] = round(prevTotal)
	summary["prev_month_full_total_utility_cost"] = round(fullPrevTotal)
	summary["current_range_total_utility_cost"] = round(curRangeTotal)
	summary["compare_basis"] = basis
	summary["comparison_label"] = basis.Label
	summary["delta_pct"] = totalDelta
	summary["cost_per_1000pcs"] = ratioVal
	summary["cost_per_1000pcs_prev_comparable"] = ratioPrevVal
	summary["ratio_basis"] = map[string]any{"complete_days_only": true, "days_used": rDays,
		"utility_cost": rCost, "poc_pcs": rPcs, "from": rFirst, "to": rLast, "label": ratioLabel,
		"prev_days_used": pDays}
	_ = unknown
	summary["meters"] = perMeter
	summary["trend_daily"] = trend
	summary["poc_total_pcs"] = pocTotal
	summary["sparepart_approved_cost"] = round(sp)
	return title, rows, summary, ""
}
func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
func xlsxBytes(title string, rows [][]string) []byte {
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	all := append([][]string{{title}}, rows...)
	for i, row := range all {
		fmt.Fprintf(&sheet, `<row r="%d">`, i+1)
		for j, v := range row {
			ref := ""
			n := j + 1
			for n > 0 {
				ref = string(rune('A'+(n-1)%26)) + ref
				n = (n - 1) / 26
			}
			fmt.Fprintf(&sheet, `<c r="%s%d" t="inlineStr"><is><t>%s</t></is></c>`, ref, i+1, xmlEsc(v))
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	files := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Laporan" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   sheet.String(),
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/worksheets/sheet1.xml"}
	for _, name := range names {
		fw, _ := zw.Create(name)
		fw.Write([]byte(files[name]))
	}
	zw.Close()
	return buf.Bytes()
}
func pdfBytes(title string, rows [][]string) []byte {
	var lines []string
	lines = append(lines, title, "Plant Banjarmasin - dicetak "+nowWITA(), "")
	for _, row := range rows {
		line := strings.Join(row, " | ")
		for len(line) > 118 {
			lines = append(lines, line[:118])
			line = "    " + line[118:]
		}
		lines = append(lines, line)
	}
	const perPage = 46
	pages := (len(lines) + perPage - 1) / perPage
	if pages == 0 {
		pages = 1
	}
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "\\", "\\\\")
		s = strings.ReplaceAll(s, "(", "\\(")
		s = strings.ReplaceAll(s, ")", "\\)")
		var b strings.Builder
		for _, c := range s {
			if c < 32 || c > 126 {
				b.WriteByte('?')
			} else {
				b.WriteRune(c)
			}
		}
		return b.String()
	}
	// Objek: 1 katalog, 2 pages, 3 font, lalu per halaman page+content.
	var buf bytes.Buffer
	offsets := []int{0}
	writeObj := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, body)
	}
	buf.WriteString("%PDF-1.4\n")
	kids := ""
	for i := 0; i < pages; i++ {
		kids += fmt.Sprintf("%d 0 R ", 4+i*2)
	}
	writeObj("<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, pages))
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for pg := 0; pg < pages; pg++ {
		contentID := 5 + pg*2
		writeObj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", contentID))
		var c strings.Builder
		c.WriteString("BT /F1 9 Tf 36 800 Td 13 TL\n")
		start := pg * perPage
		end := start + perPage
		if end > len(lines) {
			end = len(lines)
		}
		for _, ln := range lines[start:end] {
			fmt.Fprintf(&c, "(%s) Tj T*\n", esc(ln))
		}
		c.WriteString("ET")
		writeObj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", c.Len(), c.String()))
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return buf.Bytes()
}

// --- Registrasi endpoint backend v1 ---

// duplicateReading mencari reading meter+tanggal yang sudah tercatat.
func duplicateReading(meterID int, date string) *Reading {
	for i := range store.Readings {
		if store.Readings[i].MeterID == meterID && store.Readings[i].Date == date {
			return &store.Readings[i]
		}
	}
	return nil
}

// writeCalcError: duplikat = 409 terstruktur, validasi lain 400.
func writeCalcError(w http.ResponseWriter, e string, meterID int, date string, value float64) {
	if strings.HasPrefix(e, "DUPLIKAT: ") {
		msg := strings.TrimPrefix(e, "DUPLIKAT: ")
		resp := map[string]any{"error": msg, "code": "UTILITY_DUPLICATE"}
		if ex := duplicateReading(meterID, date); ex != nil {
			resp["existing"] = map[string]any{
				"id": ex.ID, "meter_id": ex.MeterID, "meter": ex.Meter, "date": ex.Date,
				"value": ex.Value, "usage": ex.Usage, "unit": ex.Unit, "created_by": ex.CreatedBy,
				"same_value": round(value) == round(ex.Value),
			}
			resp["correction"] = map[string]any{"method": "POST", "path": fmt.Sprintf("/api/utility/%d/correct", ex.ID)}
		}
		writeJSON(w, 409, resp)
		return
	}
	errJSON(w, 400, e)
}

func auditLabelGo(action string) string {
	labels := map[string]string{
		"import_utility": "Impor Utility", "import_poc": "Impor POC",
		"import_materials": "Impor Material", "import_utility-usage": "Impor Pemakaian Gas LPG dan Solar",
		"import_issues": "Impor Riwayat Pemakaian", "import_tools": "Impor Alat Kalibrasi",
		"import_calibration": "Impor Jadwal Kalibrasi", "import_user": "Impor Pengguna",
		"penetapan_stok_awal": "Stok awal/harga satuan ditetapkan",
		"penyesuaian_stok":    "Stok disesuaikan (opname)", "stock_in": "Barang masuk dicatat",
		"setujui_good_issue":        "Pemakaian disetujui",
		"setujui_good_issue_khusus": "Pemakaian disetujui khusus (stok tidak cukup)",
		"tolak_good_issue":          "Pemakaian ditolak", "buat_issue": "Permintaan pemakaian dibuat",
		"set_initial_meter": "Angka awal meter diatur", "atur_anggaran_sparepart": "Anggaran sparepart diatur",
		"atur_tarif_meter": "Tarif meter diatur", "restore_backup": "Data dipulihkan dari backup",
		"ganti_kata_sandi": "Kata sandi diganti", "buat_user": "Pengguna dibuat",
	}
	if l, ok := labels[action]; ok {
		return l
	}
	return "Perubahan tercatat"
}
func auditEntityGo(entity string) string {
	if strings.HasPrefix(entity, "import:") {
		return auditLabelGo("import_" + strings.TrimPrefix(entity, "import:"))
	}
	if strings.HasPrefix(entity, "material:") {
		key := strings.TrimPrefix(entity, "material:")
		for _, m := range store.Materials {
			if strconv.Itoa(m.ID) == key || strings.EqualFold(m.Code, key) {
				return "Material " + m.Code + " — " + namaTampilGo(m.Name)
			}
		}
		return "Material " + key
	}
	if strings.HasPrefix(entity, "meter:") {
		id, _ := strconv.Atoi(strings.TrimPrefix(entity, "meter:"))
		return meterLabelOf(id)
	}
	if entity == "config:sparepart_budget" {
		return "Anggaran sparepart bulanan"
	}
	if strings.HasPrefix(entity, "issue:") {
		return "Permintaan pemakaian nomor " + strings.TrimPrefix(entity, "issue:")
	}
	if strings.HasPrefix(entity, "user:") {
		return "Pengguna " + strings.TrimPrefix(entity, "user:")
	}
	return entity
}
func registerBackend(mux *http.ServeMux) {
	mux.HandleFunc("/api/me", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		writeJSON(w, 200, map[string]any{"username": u.Email, "name": u.Name, "role": u.Role, "role_label": roleLabel(u.Role), "must_change_password": false})
	})
	// Konfigurasi (baseline meter). Gas persis ORS: Usage kg, tanpa faktor m3.
	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		gasTariff, _ := tariffOn(2, todayWITA())
		writeJSON(w, 200, map[string]any{
			"gas_note":         fmt.Sprintf("LPG persis ORS: tipe Usage, pemakaian harian diinput langsung kg, tarif %s/kg, laporan MMBtu = kg x 0,043506105.", fmtRp(gasTariff)),
			"meters":           enrichedMeters(),
			"sparepart_budget": budgetView(todayWITA()[:7], 0, 0),
		})
	})
	// Fase 2 M7: anggaran sparepart bulanan, Administrator, beralasan,
	// prospektif (bulan berjalan atau sesudahnya).
	budgetHandler := func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "PUT", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		var in struct {
			Amount                 *float64 `json:"amount"`
			MonthlyBudget          *float64 `json:"monthly_budget"`
			SparepartBudgetMonthly *float64 `json:"sparepart_budget_monthly"`
			Budget                 *float64 `json:"budget"`
			EffectiveMonth         string   `json:"effective_month"`
			Reason                 string   `json:"reason"`
			Source                 string   `json:"source"`
		}
		if !decode(w, r, &in) {
			return
		}
		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			reason = strings.TrimSpace(in.Source)
		}
		if len(reason) < 5 || len(reason) > 300 {
			errJSON(w, 400, "alasan penetapan anggaran wajib diisi, minimal 5 karakter")
			return
		}
		amt := in.Amount
		if amt == nil {
			amt = in.MonthlyBudget
		}
		if amt == nil {
			amt = in.SparepartBudgetMonthly
		}
		if amt == nil {
			amt = in.Budget
		}
		eff := strings.TrimSpace(in.EffectiveMonth)
		if eff == "" {
			eff = todayWITA()[:7]
		}
		if _, err := time.Parse("2006-01", eff); err != nil || eff < todayWITA()[:7] {
			errJSON(w, 400, "bulan berlaku harus bulan berjalan atau sesudahnya; anggaran tidak berlaku surut")
			return
		}
		if amt != nil && (!finite(*amt) || *amt <= 0 || *amt > 1e12) {
			errJSON(w, 400, "anggaran bulanan harus lebih dari 0, atau kosongkan untuk belum diatur")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		snap := snapshot()
		var before any
		if b := budgetForMonth(eff); b != nil {
			before = *b
		} else {
			before = map[string]any{"monthly_budget": nil, "status": "belum_diatur"}
		}
		entry := BudgetSetting{Monthly: amt, EffectiveMonth: eff, Reason: reason,
			SetBy: u.Email, SetAt: nowWITA()}
		store.Config.BudgetHistory = append(store.Config.BudgetHistory, entry)
		audit(u.Email, "atur_anggaran_sparepart", "config:sparepart_budget", reason, before, entry)
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"sparepart_budget": budgetView(todayWITA()[:7], 0, 0),
			"monthly_budget": amt, "effective_month": eff})
	}
	mux.HandleFunc("/api/config/budget", budgetHandler)
	mux.HandleFunc("/api/config/sparepart-budget", budgetHandler)
	mux.HandleFunc("/api/config/meters/", func(w http.ResponseWriter, r *http.Request) {
		// PUT /api/config/meters/{id}/initial {initial, source}
		// PUT /api/config/meters/{id}/tariff {tariff, effective_from, reason}
		if !method(w, r, "PUT", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 5 || (parts[4] != "initial" && parts[4] != "tariff") {
			errJSON(w, 404, "not found")
			return
		}
		id, err := strconv.Atoi(parts[3])
		if err != nil || meterByID(id) == nil {
			errJSON(w, 404, "meter tidak ditemukan")
			return
		}
		if parts[4] == "tariff" {
			var in struct {
				Tariff        *float64 `json:"tariff"`
				EffectiveFrom string   `json:"effective_from"`
				Reason        string   `json:"reason"`
				Source        string   `json:"source"`
			}
			if !decode(w, r, &in) {
				return
			}
			reason := strings.TrimSpace(in.Reason)
			if reason == "" {
				reason = strings.TrimSpace(in.Source)
			}
			if len(reason) < 5 || len(reason) > 300 {
				errJSON(w, 400, "alasan penetapan tarif wajib diisi, minimal 5 karakter")
				return
			}
			if in.Tariff == nil || !finite(*in.Tariff) || *in.Tariff <= 0 || *in.Tariff > 10000000 {
				errJSON(w, 400, "tarif harus lebih dari 0")
				return
			}
			eff := strings.TrimSpace(in.EffectiveFrom)
			if eff == "" {
				eff = todayWITA()
			}
			if !validDate(eff) || eff < todayWITA() {
				errJSON(w, 400, "tarif berlaku prospektif mulai hari ini, tidak mengubah biaya histori")
				return
			}
			mu.Lock()
			defer mu.Unlock()
			snap := snapshot()
			oldTariff, oldSet := tariffOn(id, eff)
			before := map[string]any{"meter": meterLabelOf(id), "tariff": oldTariff,
				"effective_from": "", "source": "tarif bawaan ORS"}
			if oldSet != nil {
				before["effective_from"] = oldSet.EffectiveFrom
				before["source"] = oldSet.Source
			}
			entry := TariffHistoryEntry{MeterID: id, TariffSetting: TariffSetting{
				Tariff: round(*in.Tariff), EffectiveFrom: eff, Source: reason,
				SetBy: u.Email, SetAt: nowWITA()}}
			store.Config.TariffHistory = append(store.Config.TariffHistory, entry)
			audit(u.Email, "atur_tarif_meter", fmt.Sprintf("meter:%d", id), reason, before,
				map[string]any{"meter": meterLabelOf(id), "tariff": entry.Tariff,
					"effective_from": eff, "source": reason})
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, meterByID(id))
			return
		}
		if id == 2 || id == 3 {
			errJSON(w, 400, "meter tipe pemakaian langsung (LPG/Solar) tidak memakai angka awal meter")
			return
		}
		var in struct {
			Initial *float64 `json:"initial"`
			Source  string   `json:"source"`
		}
		if !decode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Source) == "" {
			errJSON(w, 400, "sumber angka awal wajib diisi")
			return
		}
		if in.Initial != nil && (!finite(*in.Initial) || *in.Initial < 0) {
			errJSON(w, 400, "angka awal tidak boleh negatif")
			return
		}
		mu.Lock()
		defer mu.Unlock()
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
		snap := snapshot()
		if store.Config.MeterInitial == nil {
			store.Config.MeterInitial = map[string]float64{}
		}
		if store.Config.MeterInitialSrc == nil {
			store.Config.MeterInitialSrc = map[string]string{}
		}
		key := strconv.Itoa(id)
		before := store.Config.MeterInitial[key]
		if in.Initial == nil {
			delete(store.Config.MeterInitial, key)
		} else {
			store.Config.MeterInitial[key] = *in.Initial
		}
		store.Config.MeterInitialSrc[key] = strings.TrimSpace(in.Source)
		if !recalcMeter(id) {
			store = snap
			errJSON(w, 400, "angka awal menghasilkan pemakaian/biaya negatif, ditolak")
			return
		}
		audit(u.Email, "set_initial_meter", fmt.Sprintf("meter:%d", id), in.Source, before, in.Initial)
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, meterByID(id))
	})
	// Manajemen user (Administrator)
	mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			out := []map[string]any{}
			for _, a := range store.Users {
				out = append(out, publicUser(a))
			}
			writeJSON(w, 200, out)
			return
		}
		var in struct{ Username, Name, Role, Password string }
		if !decode(w, r, &in) {
			return
		}
		username := strings.ToLower(strings.TrimSpace(in.Username))
		role := normalizeRole(in.Role)
		if len(username) < 3 || strings.ContainsAny(username, " \t") || strings.TrimSpace(in.Name) == "" || role == "" {
			errJSON(w, 400, "NIK/username (min 3, tanpa spasi), nama, dan peran wajib valid")
			return
		}
		if len(in.Password) < 10 {
			errJSON(w, 400, "kata sandi awal minimal 10 karakter")
			return
		}
		if findAccount(username) != nil {
			errJSON(w, 409, "username sudah dipakai")
			return
		}
		h, err := hashPassword(in.Password)
		if err != nil {
			errJSON(w, 500, "gagal membuat akun")
			return
		}
		snap := snapshot()
		a := Account{Username: username, Name: strings.TrimSpace(in.Name), Role: role, PassHash: h,
			Active: true, CreatedAt: nowWITA(), CreatedBy: u.Email, MustChange: true}
		store.Users = append(store.Users, a)
		audit(u.Email, "buat_user", "user:"+username, "", nil, publicUser(a))
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 201, publicUser(a))
	})
	mux.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		// POST /api/users/{username}/disable|enable|reset-password
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 {
			errJSON(w, 404, "not found")
			return
		}
		username, action := strings.ToLower(parts[2]), parts[3]
		mu.Lock()
		defer mu.Unlock()
		a := findAccount(username)
		if a == nil {
			errJSON(w, 404, "user tidak ditemukan")
			return
		}
		snap := snapshot()
		before := publicUser(*a)
		resetReason := ""
		switch action {
		case "disable":
			if username == u.Email {
				errJSON(w, 400, "tidak bisa menonaktifkan akun sendiri")
				return
			}
			a.Active = false
		case "enable":
			a.Active = true
		case "reset-password":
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
			resetReason = strings.TrimSpace(in.Reason)
			h, err := hashPassword(in.Password)
			if err != nil {
				errJSON(w, 500, "gagal reset kata sandi")
				return
			}
			a.PassHash = h
			a.MustChange = true
		default:
			errJSON(w, 404, "not found")
			return
		}
		audit(u.Email, "user_"+action, "user:"+username, resetReason, before, publicUser(*a))
		if !persistOrRollback(w, snap) {
			return
		}
		// Cabut sesi user terkait.
		sessMu.Lock()
		for t, s := range sessions {
			if s.user.Email == username && action != "enable" {
				delete(sessions, t)
			}
		}
		sessMu.Unlock()
		writeJSON(w, 200, publicUser(*a))
	})
	// Import akun massal dari daftar NIK owner (admin saja, idempoten).
	mux.HandleFunc("/api/users/import", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		rows, err := readImportRows(r)
		if err != nil {
			errJSON(w, 400, "berkas tidak terbaca: "+err.Error())
			return
		}
		if len(rows) < 2 {
			errJSON(w, 400, "berkas kosong; format: nik;nama;role;password_awal (password boleh kosong, dibuatkan acak)")
			return
		}
		h := headerMap(rows[0])
		mu.Lock()
		defer mu.Unlock()
		snap := snapshot()
		type res struct {
			NIK      string `json:"nik"`
			Name     string `json:"name"`
			Role     string `json:"role"`
			Status   string `json:"status"`
			Password string `json:"password,omitempty"`
			Error    string `json:"error,omitempty"`
		}
		out := []res{}
		for _, row := range rows[1:] {
			nik := strings.ToLower(strings.TrimSpace(cell(row, h, "nik", "username")))
			name := strings.TrimSpace(cell(row, h, "nama", "name"))
			role := normalizeRole(cell(row, h, "role", "peran"))
			pw := strings.TrimSpace(cell(row, h, "password_awal", "password", "kata_sandi"))
			if nik == "" && name == "" {
				continue
			}
			if len(nik) < 3 || strings.ContainsAny(nik, " \t") || name == "" || role == "" {
				out = append(out, res{NIK: nik, Name: name, Status: "gagal", Error: "nik, nama, dan role wajib valid"})
				continue
			}
			if findAccount(nik) != nil {
				out = append(out, res{NIK: nik, Name: name, Role: role, Status: "dilewati"})
				continue
			}
			gen := ""
			if pw == "" {
				g, gerr := genPassword()
				if gerr != nil {
					out = append(out, res{NIK: nik, Name: name, Status: "gagal", Error: "gagal membuat kata sandi"})
					continue
				}
				pw, gen = g, g
			}
			if len(pw) < 10 {
				out = append(out, res{NIK: nik, Name: name, Status: "gagal", Error: "kata sandi awal minimal 10 karakter"})
				continue
			}
			hash, herr := hashPassword(pw)
			if herr != nil {
				out = append(out, res{NIK: nik, Name: name, Status: "gagal", Error: "gagal membuat akun"})
				continue
			}
			a := Account{Username: nik, Name: name, Role: role, PassHash: hash, Active: true, CreatedAt: nowWITA(), CreatedBy: u.Email, MustChange: true}
			store.Users = append(store.Users, a)
			audit(u.Email, "import_user", "user:"+nik, "", nil, publicUser(a))
			out = append(out, res{NIK: nik, Name: name, Role: role, Status: "dibuat", Password: gen})
		}
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"results": out})
	})
	// Overview eksekutif Management/Dept Head (read-only, data nyata).
	mux.HandleFunc("/api/overview", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin", "management", "spv", "shiftleader") {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		td := todayWITA()
		month := td[:7]
		basis := basisBulan(month)
		prev := basis.PreviousFrom[:7]
		var utilToday, utilMonth, utilPrevSame, utilPrevFull, utilCurRange float64
		metersToday := map[int]bool{}
		for _, rd := range store.Readings {
			c := costVal(rd)
			if rd.Date == td {
				utilToday += c
				metersToday[rd.MeterID] = true
			}
			if strings.HasPrefix(rd.Date, month) {
				utilMonth += c
			}
			if rd.Date >= basis.CurrentFrom && rd.Date <= basis.CurrentTo {
				utilCurRange += c
			}
			if rd.Date >= basis.PreviousFrom && rd.Date <= basis.PreviousTo {
				utilPrevSame += c
			}
			if strings.HasPrefix(rd.Date, prev) {
				utilPrevFull += c
			}
		}
		var pocToday, pocMonth int
		for _, pc := range store.POCs {
			if pc.Date == td {
				pocToday = pc.PCS
			}
			if strings.HasPrefix(pc.Date, month) {
				pocMonth += pc.PCS
			}
		}
		var apprMonth, pendAmt, apprPrevSame, apprPrevFull, apprCurRange float64
		pend, unknownPend, unknownApprMonth := 0, 0, 0
		for _, is := range store.Issues {
			if is.Status == "APPROVED" && strings.HasPrefix(is.Date, month) {
				apprMonth += is.Amount
				if !is.AmountKnown {
					unknownApprMonth++
				}
			}
			if is.Status == "APPROVED" && is.Date >= basis.CurrentFrom && is.Date <= basis.CurrentTo {
				apprCurRange += is.Amount
			}
			if is.Status == "APPROVED" && is.Date >= basis.PreviousFrom && is.Date <= basis.PreviousTo {
				apprPrevSame += is.Amount
			}
			if is.Status == "APPROVED" && strings.HasPrefix(is.Date, prev) {
				apprPrevFull += is.Amount
			}
			if is.Status == "PENDING" {
				pend++
				pendAmt += is.Amount
				if !is.AmountKnown {
					unknownPend++
				}
			}
		}
		// Nilai stok jujur: aktif, stok positif, harga valid saja.
		active, habis, belumStok, belumHarga, negatif, lowStock, included := 0, 0, 0, 0, 0, 0, 0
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
				included++
			}
		}
		// days30: hari kosong null/belum diisi, bukan Rp0.
		days := []map[string]any{}
		base := time.Now().UTC().Add(8 * time.Hour)
		for i := 29; i >= 0; i-- {
			d := base.AddDate(0, 0, -i).Format("2006-01-02")
			var c float64
			seen := map[int]bool{}
			for _, rd := range store.Readings {
				if rd.Date == d {
					c += costVal(rd)
					seen[rd.MeterID] = true
				}
			}
			var pcs any
			pocHas := false
			for _, pc := range store.POCs {
				if pc.Date == d {
					pcs = pc.PCS
					pocHas = true
				}
			}
			var utilCost any
			status := "belum_diisi"
			if len(seen) > 0 {
				utilCost = round(c)
				status = "tercatat"
			}
			days = append(days, map[string]any{"date": d, "utility_cost": utilCost, "poc": pcs,
				"has_data": len(seen) > 0, "meters_recorded": len(seen),
				"poc_has_data": pocHas, "status": status})
		}
		monthStart := month + "-01"
		var meterRows []map[string]any
		for _, a := range aggregate(monthStart, td, basis.PreviousFrom, basis.PreviousTo) {
			usage := a.Usage
			if a.Meter.ID == 2 && a.HasKg {
				usage = a.UsageKg
			} else if a.Meter.Multiply > 0 {
				usage = a.Usage * a.Meter.Multiply
			}
			meterRows = append(meterRows, map[string]any{
				"meter_id": a.Meter.ID, "name": meterLabelOf(a.Meter.ID), "unit": a.Meter.Unit,
				"usage": round(usage), "cost": round(a.Cost), "prev_month_cost": round(a.PrevCost),
				"prev_comparable_cost": round(a.PrevCost), "prev_days": a.PrevDays,
				"days": a.Days,
			})
		}
		rCost, rPcs, rDays, rFirst, rLast := ratioPer1000(monthStart, td)
		var costPer1000, costPer1000Prev any
		if rPcs > 0 {
			costPer1000 = round(rCost / (float64(rPcs) / 1000))
		}
		pCost, pPcs, pDays, _, _ := ratioPer1000(basis.PreviousFrom, basis.PreviousTo)
		if pPcs > 0 {
			costPer1000Prev = round(pCost / (float64(pPcs) / 1000))
		}
		ratioLabel := fmt.Sprintf("%d hari lengkap (5 meter + POC)", rDays)
		if rDays == 1 {
			ratioLabel += " — belum mewakili bulan"
		} else if rDays > 1 {
			ratioLabel += fmt.Sprintf(", tanggal %s–%s", rFirst, rLast)
		}
		var ratioDelta *float64
		if costPer1000 != nil && costPer1000Prev != nil {
			ratioDelta = deltaPct(costPer1000.(float64), costPer1000Prev.(float64))
		}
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
		writeJSON(w, 200, map[string]any{
			"date": td, "utility_today": round(utilToday), "utility_month": round(utilMonth),
			"utility_current_range":          round(utilCurRange),
			"utility_prev_month":             round(utilPrevSame),
			"utility_prev_month_same_period": round(utilPrevSame),
			"utility_prev_month_full":        round(utilPrevFull),
			"utility_delta_pct":              deltaPct(utilCurRange, utilPrevSame),
			"compare_basis":                  basis, "comparison_label": basis.Label,
			"meters_today": len(metersToday), "meters_total": len(meters),
			"poc_today": pocToday, "poc_month": pocMonth,
			"sparepart_approved_month":         round(apprMonth),
			"sparepart_current_range":          round(apprCurRange),
			"sparepart_prev_month":             round(apprPrevSame),
			"sparepart_prev_month_same_period": round(apprPrevSame),
			"sparepart_prev_month_full":        round(apprPrevFull),
			"sparepart_delta_pct":              deltaPct(apprCurRange, apprPrevSame),
			"sparepart_budget":                 budgetView(month, apprMonth, pendAmt),
			"good_issue_pending":               pend, "good_issue_pending_amount": round(pendAmt),
			"sparepart_amount_unknown_pending":        unknownPend,
			"sparepart_amount_unknown_approved_month": unknownApprMonth,
			"materials_total":                         len(store.Materials), "materials_active": active,
			"materials_empty_stock": habis, "materials_low_stock": lowStock,
			"materials_stock_unset": belumStok, "materials_price_unset": belumHarga,
			"materials_negative_stock": negatif,
			"stock_value":              round(stockValue),
			"stock_value_basis": map[string]any{"included_materials": included,
				"excluded_price_unset": belumHarga,
				"label":                "hanya material aktif berstok positif dengan harga satuan valid"},
			"calibration_month": calMonth, "calibration_overdue": calOverdue,
			"calibration_due_soon": calDueSoon,
			"cost_per_1000pcs":     costPer1000, "ratio_days_used": rDays,
			"ratio_basis": map[string]any{"complete_days_only": true, "days_used": rDays,
				"utility_cost": rCost, "poc_pcs": rPcs, "from": rFirst, "to": rLast,
				"label": ratioLabel, "prev_days_used": pDays},
			"cost_per_1000pcs_prev_comparable": costPer1000Prev,
			"cost_per_1000pcs_delta_pct":       ratioDelta,
			"meters":                           meterRows, "days30": days})
	})

	// Import
	for _, kind := range []string{"utility", "poc", "materials", "utility-usage", "issues", "tools", "calibration"} {
		mux.HandleFunc("/api/import/"+kind, importHandler(kind))
		mux.HandleFunc("/api/import/"+kind+"/preview", importHandler(kind))
	}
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
			"date":            todayWITA(),
			"tools_total_ors": 154, "note": "Master tools lengkap 154 alat menunggu ekspor ORS owner; yang tampil adalah data terimport."})
	})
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
		u, ok := auth(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		items := notificationItems(u)
		writeJSON(w, 200, map[string]any{"date": todayWITA(), "count": len(items), "items": items})
	})
	mux.HandleFunc("/api/admin/recalc-anomaly", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		before := 0
		for _, rd := range store.Readings {
			if rd.Status == "SUSPECT" {
				before++
			}
		}
		snap := snapshot()
		for _, m := range meters {
			if !recalcMeter(m.ID) {
				store = snap
				errJSON(w, 400, "hitung ulang menghasilkan pemakaian/biaya negatif, ditolak; data lama utuh")
				return
			}
		}
		after := 0
		for _, rd := range store.Readings {
			if rd.Status == "SUSPECT" {
				after++
			}
		}
		audit(u.Email, "recalc_anomaly", "store", "hitung ulang anomali semua meter", map[string]int{"suspect": before}, map[string]int{"suspect": after})
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"suspect_before": before, "suspect_after": after})
	})
	// Koreksi reading/POC (alasan wajib, data lama di audit)
	mux.HandleFunc("/api/utility/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 || parts[3] != "correct" {
			errJSON(w, 404, "not found")
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			errJSON(w, 404, "reading tidak ditemukan")
			return
		}
		var in struct {
			Value  *float64 `json:"value"`
			Reason string   `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Value == nil || !finite(*in.Value) || *in.Value < 0 || strings.TrimSpace(in.Reason) == "" {
			errJSON(w, 400, "angka koreksi dan alasan wajib diisi")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range store.Readings {
			if store.Readings[i].ID != id {
				continue
			}
			rd := store.Readings[i]
			for _, o := range store.Readings {
				if rd.UsageOnly || rd.LegacyKg || o.UsageOnly || o.LegacyKg {
					continue // tipe Usage: value = pemakaian, bukan rantai meter
				}
				if o.MeterID == rd.MeterID && o.Date < rd.Date && *in.Value < o.Value {
					errJSON(w, 400, "angka koreksi lebih kecil dari reading sebelumnya")
					return
				}
				if o.MeterID == rd.MeterID && o.Date > rd.Date && *in.Value > o.Value {
					errJSON(w, 400, "angka koreksi lebih besar dari reading sesudahnya")
					return
				}
			}
			snap := snapshot()
			before := store.Readings[i]
			store.Readings[i].Value = *in.Value
			store.Readings[i].CorrectedBy = u.Email
			store.Readings[i].CorrectedAt = nowWITA()
			store.Readings[i].CorrectionReason = strings.TrimSpace(in.Reason)
			if !recalcMeter(rd.MeterID) {
				store = snap
				errJSON(w, 400, "koreksi menghasilkan pemakaian/biaya negatif, ditolak")
				return
			}
			audit(u.Email, "koreksi_reading", fmt.Sprintf("reading:%d", id), in.Reason, before, store.Readings[i])
			p := orsUtilityPayload(store.Readings[i])
			p["nilai_sebelumnya"] = before.Value
			p["alasan_koreksi"] = in.Reason
			enqueueOrs("utility_koreksi", id, store.Readings[i].Date, u.Email, p)
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, store.Readings[i])
			return
		}
		errJSON(w, 404, "reading tidak ditemukan")
	})
	mux.HandleFunc("/api/poc/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 || parts[3] != "correct" {
			errJSON(w, 404, "not found")
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			errJSON(w, 404, "POC tidak ditemukan")
			return
		}
		var in struct {
			PCS    *int     `json:"pcs"`
			Weight *float64 `json:"weight"`
			Reason string   `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.PCS == nil || strings.TrimSpace(in.Reason) == "" {
			errJSON(w, 400, "pcs koreksi dan alasan wajib diisi")
			return
		}
		if e := validatePOC(*in.PCS, in.Weight); e != "" {
			errJSON(w, 400, e)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range store.POCs {
			if store.POCs[i].ID != id {
				continue
			}
			snap := snapshot()
			before := store.POCs[i]
			store.POCs[i].PCS = *in.PCS
			if in.Weight != nil {
				store.POCs[i].Weight = in.Weight
				tv := round(float64(*in.PCS) * *in.Weight / 1000)
				store.POCs[i].Ton = &tv
			}
			store.POCs[i].CorrectedBy = u.Email
			store.POCs[i].CorrectedAt = nowWITA()
			store.POCs[i].CorrectionReason = strings.TrimSpace(in.Reason)
			audit(u.Email, "koreksi_poc", fmt.Sprintf("poc:%d", id), in.Reason, before, store.POCs[i])
			enqueueOrs("poc_koreksi", id, store.POCs[i].Date, u.Email, map[string]any{"tanggal": store.POCs[i].Date, "pcs": store.POCs[i].PCS, "pcs_sebelumnya": before.PCS, "berat_per_pcs": store.POCs[i].Weight, "ton": store.POCs[i].Ton, "alasan_koreksi": in.Reason})
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, store.POCs[i])
			return
		}
		errJSON(w, 404, "POC tidak ditemukan")
	})
	// Laporan bulanan JSON + export CSV/XLSX/PDF
	mux.HandleFunc("/api/report/monthly", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_, _, summary, e := buildReport("monthly", r.URL.Query().Get("month"))
		if e != "" {
			errJSON(w, 400, e)
			return
		}
		writeJSON(w, 200, summary)
	})
	mux.HandleFunc("/api/export/report", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		q := r.URL.Query()
		period := q.Get("period")
		key := q.Get("date")
		if period == "monthly" {
			key = q.Get("month")
		}
		if period != "daily" && period != "monthly" {
			errJSON(w, 400, "period harus daily atau monthly")
			return
		}
		format := strings.ToLower(q.Get("format"))
		if format == "" {
			format = "csv"
		}
		mu.Lock()
		title, rows, _, e := buildReport(period, key)
		mu.Unlock()
		if e != "" {
			errJSON(w, 400, e)
			return
		}
		fname := "laporan-" + period + "-" + key
		switch format {
		case "csv":
			var buf bytes.Buffer
			buf.WriteString("\ufeff" + title + "\n")
			cw := csv.NewWriter(&buf)
			cw.Comma = ';'
			cw.WriteAll(rows)
			cw.Flush()
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".csv")
			w.Write(buf.Bytes())
		case "xlsx":
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".xlsx")
			w.Write(xlsxBytes(title, rows))
		case "pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".pdf")
			w.Write(pdfBytes(title, rows))
		default:
			errJSON(w, 400, "format harus csv, xlsx, atau pdf")
		}
	})
	// Audit + backup/restore (Administrator)
	mux.HandleFunc("/api/audit", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 1000 {
			limit = 200
		}
		mu.Lock()
		defer mu.Unlock()
		type auditView struct {
			AuditEntry
			Label       string `json:"label"`
			EntityLabel string `json:"entity_label"`
		}
		out := []auditView{}
		for i := len(store.Audit) - 1; i >= 0 && len(out) < limit; i-- {
			e := store.Audit[i]
			out = append(out, auditView{e, auditLabelGo(e.Action), auditEntityGo(e.Entity)})
		}
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("/api/backup", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		mu.Lock()
		b, err := json.MarshalIndent(store, "", "  ")
		mu.Unlock()
		if err != nil {
			errJSON(w, 500, "backup gagal dibuat")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=ess-backup-"+todayWITA()+".json")
		w.Write(b)
	})
	mux.HandleFunc("/api/restore", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 20<<20))
		if err != nil {
			errJSON(w, 400, "file restore terlalu besar atau gagal dibaca")
			return
		}
		var restored Store
		if json.Unmarshal(body, &restored) != nil {
			errJSON(w, 400, "file restore bukan backup ESS yang valid")
			return
		}
		hasAdmin := false
		for _, a := range restored.Users {
			if a.Role == "admin" && a.Active && a.PassHash != "" {
				hasAdmin = true
			}
		}
		if !hasAdmin {
			errJSON(w, 400, "backup tidak punya Administrator aktif; restore ditolak agar tidak terkunci")
			return
		}
		seenReading := map[string]bool{}
		for _, rd := range restored.Readings {
			k := fmt.Sprintf("%d|%s", rd.MeterID, rd.Date)
			if seenReading[k] {
				errJSON(w, 400, "backup berisi data utility dobel untuk meter dan tanggal yang sama; restore ditolak, data lama utuh")
				return
			}
			seenReading[k] = true
		}
		for _, rd := range restored.Readings {
			if e := validateReadingInvariant(rd); e != "" || !validDate(rd.Date) {
				errJSON(w, 400, "backup berisi reading tidak valid ("+e+"); restore ditolak, data lama utuh")
				return
			}
		}
		for _, pc := range restored.POCs {
			if e := validatePOC(pc.PCS, pc.Weight); e != "" || !validDate(pc.Date) {
				errJSON(w, 400, "backup berisi POC tidak valid ("+e+"); restore ditolak, data lama utuh")
				return
			}
		}
		for _, m := range restored.Materials {
			if !finite(m.Stock) || !finite(m.LastPrice) || m.LastPrice < 0 || m.Code == "" {
				errJSON(w, 400, "backup berisi material tidak valid; restore ditolak, data lama utuh")
				return
			}
		}
		for _, e := range restored.Config.TariffHistory {
			if e.MeterID < 1 || e.MeterID > 5 || !finite(e.Tariff) || e.Tariff <= 0 || !validDate(e.EffectiveFrom) {
				errJSON(w, 400, "backup berisi riwayat tarif tidak valid; restore ditolak, data lama utuh")
				return
			}
		}
		for _, b := range restored.Config.BudgetHistory {
			if _, err := time.Parse("2006-01", b.EffectiveMonth); err != nil ||
				(b.Monthly != nil && (!finite(*b.Monthly) || *b.Monthly <= 0)) {
				errJSON(w, 400, "backup berisi riwayat anggaran tidak valid; restore ditolak, data lama utuh")
				return
			}
		}
		seenPoc := map[string]bool{}
		for _, pc := range restored.POCs {
			if seenPoc[pc.Date] {
				errJSON(w, 400, "backup berisi data POC dobel untuk tanggal yang sama; restore ditolak, data lama utuh")
				return
			}
			seenPoc[pc.Date] = true
		}
		mu.Lock()
		defer mu.Unlock()
		if old, err := os.ReadFile(dataPath); err == nil && len(old) > 0 {
			pre := dataPath + ".pre-restore-" + time.Now().UTC().Format("20060102-150405")
			if err := os.WriteFile(pre, old, 0600); err != nil {
				errJSON(w, 500, "backup pra-restore gagal, restore dibatalkan")
				return
			}
		}
		snap := snapshot()
		if restored.Readings == nil {
			restored.Readings = []Reading{}
		}
		if restored.POCs == nil {
			restored.POCs = []POC{}
		}
		if restored.Materials == nil {
			restored.Materials = []Material{}
		}
		if restored.Issues == nil {
			restored.Issues = []Issue{}
		}
		if restored.Audit == nil {
			restored.Audit = []AuditEntry{}
		}
		if restored.NextID == 0 {
			restored.NextID = 1
		}
		beforeCounts := importCounts()
		store = restored
		deriveMaterialFlags()
		audit(u.Email, "restore_backup", "store", "restore dari file backup; data sebelumnya disimpan sebagai .pre-restore",
			map[string]any{"jumlah_sebelum": beforeCounts},
			map[string]any{"jumlah_sesudah": importCounts()})
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
}

//go:embed assets
var assetsFS embed.FS

// htmlGzip: halaman satu berkas ~290KB; tanpa kompresi ia sendiri memakan
// ~1,5 detik Slow 4G sebelum logo login mulai. Dikompresi sekali.
var htmlGzip []byte
var htmlGzipOnce sync.Once

func htmlPageGzip() []byte {
	htmlGzipOnce.Do(func() {
		var buf bytes.Buffer
		gz, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		gz.Write([]byte(htmlPage))
		gz.Close()
		htmlGzip = buf.Bytes()
	})
	return htmlGzip
}

// Logo owner diperkecil di server sesuai ukuran tampil (login 180px,
// sidebar 168px, retina 2x). Berkas asli owner tidak diubah/diganti;
// varian kecil dibuat dari berkas yang sama dan di-cache.
var logoKecilCache = map[string][]byte{}
var logoKecilMu sync.Mutex

func logoKecil(name string, lebar int) ([]byte, bool) {
	key := fmt.Sprintf("%s-%d", name, lebar)
	logoKecilMu.Lock()
	defer logoKecilMu.Unlock()
	if b, ok := logoKecilCache[key]; ok {
		return b, true
	}
	raw, err := assetsFS.ReadFile("assets/icons/" + name + ".png")
	if err != nil {
		return nil, false
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, false
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= lebar {
		logoKecilCache[key] = raw
		return raw, true
	}
	th := sh * lebar / sw
	if th < 1 {
		th = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, lebar, th))
	// Bilinear dengan premultiply alpha agar tepi transparan tidak berhalo.
	for y := 0; y < th; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(th) - 0.5
		y0 := int(fy)
		if y0 < 0 {
			y0 = 0
		}
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		wy := fy - float64(int(fy))
		if fy < 0 {
			wy = 0
		}
		for x := 0; x < lebar; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(lebar) - 0.5
			x0 := int(fx)
			if x0 < 0 {
				x0 = 0
			}
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			wx := fx - float64(int(fx))
			if fx < 0 {
				wx = 0
			}
			var r, g, b, a float64
			for _, pt := range []struct {
				px, py int
				w      float64
			}{{x0, y0, (1 - wx) * (1 - wy)}, {x1, y0, wx * (1 - wy)}, {x0, y1, (1 - wx) * wy}, {x1, y1, wx * wy}} {
				c := color.NRGBAModel.Convert(src.At(sb.Min.X+pt.px, sb.Min.Y+pt.py)).(color.NRGBA)
				af := float64(c.A) / 255
				r += float64(c.R) * af * pt.w
				g += float64(c.G) * af * pt.w
				b += float64(c.B) * af * pt.w
				a += float64(c.A) * pt.w
			}
			var out color.NRGBA
			if a > 0.5 {
				af := a / 255
				out = color.NRGBA{
					R: uint8(min(255, r/af+0.5)),
					G: uint8(min(255, g/af+0.5)),
					B: uint8(min(255, b/af+0.5)),
					A: uint8(a + 0.5),
				}
			}
			dst.SetNRGBA(x, y, out)
		}
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, dst); err != nil {
		return nil, false
	}
	logoKecilCache[key] = buf.Bytes()
	return buf.Bytes(), true
}

var logoKecilRe = regexp.MustCompile(`^icons/(logo-login|logo-dark|logo-horizontal)-(\d+)\.png$`)

func registerPWA(mux *http.ServeMux) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	serve := func(w http.ResponseWriter, r *http.Request, name, ctype, cache string) {
		b, err := fs.ReadFile(sub, name)
		if err != nil {
			errJSON(w, 404, "not found")
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(b)
	}
	mux.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		serve(w, r, "manifest.webmanifest", "application/manifest+json; charset=utf-8", "public, max-age=3600")
	})
	mux.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Service-Worker-Allowed", "/")
		b, err := fs.ReadFile(sub, "sw.js")
		if err != nil {
			errJSON(w, 404, "not found")
			return
		}
		// Precache hanya logo ukuran tampil; logo asli 313KB+166KB tidak
		// lagi berebut bandwidth sesudah login pertama.
		txt := strings.Replace(string(b), "ess-shell-v1.5.0", "ess-shell-v1.8.1", 1)
		txt = strings.Replace(txt, "/assets/icons/logo-horizontal.png", "/assets/icons/logo-horizontal-336.png", 1)
		txt = strings.Replace(txt, "/assets/icons/logo-login.png", "/assets/icons/logo-login-360.png", 1)
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write([]byte(txt))
	})
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m := logoKecilRe.FindStringSubmatch(strings.TrimPrefix(r.URL.Path, "/")); m != nil {
			lebar, _ := strconv.Atoi(m[2])
			if lebar >= 64 && lebar <= 880 {
				if b, ok := logoKecil(m[1], lebar); ok {
					w.Header().Set("Content-Type", "image/png")
					w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
					w.Header().Set("X-Content-Type-Options", "nosniff")
					w.Header().Set("Content-Length", strconv.Itoa(len(b)))
					w.Write(b)
					return
				}
			}
		}
		if strings.HasSuffix(r.URL.Path, ".mp4") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fileServer.ServeHTTP(w, r)
	})))
}

func main() {
	load() // akun nyata dari store; Administrator awal dibuat migrateV1 bila kosong
	mux := http.NewServeMux()
	registerBackend(mux)
	registerPWA(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			b, err := assetsFS.ReadFile("assets/icons/favicon-32.png")
			if err != nil {
				errJSON(w, 404, "not found")
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			w.Write(b)
			return
		}
		if r.URL.Path != "/" {
			errJSON(w, 404, "not found")
			return
		}
		if !method(w, r, "GET") {
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			b := htmlPageGzip()
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.Itoa(len(b)))
			w.Write(b)
			return
		}
		w.Write([]byte(htmlPage))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ok", "app": "ess-go", "version": "v1.8.1"})
	})
	mux.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var in struct{ Email, Username, Password string }
		if !decode(w, r, &in) {
			return
		}
		email := strings.ToLower(strings.TrimSpace(in.Username))
		if email == "" {
			email = strings.ToLower(strings.TrimSpace(in.Email))
		}
		host := r.RemoteAddr
		if i := strings.LastIndex(host, ":"); i > 0 {
			host = host[:i]
		}
		key := email + "|" + host
		failMu.Lock()
		recent := failures[key][:0]
		for _, t := range failures[key] {
			if time.Since(t) < 15*time.Minute {
				recent = append(recent, t)
			}
		}
		failures[key] = recent
		locked := len(recent) >= 5
		failMu.Unlock()
		if locked {
			errJSON(w, 429, "terlalu banyak percobaan masuk, coba lagi 15 menit lagi")
			return
		}
		mu.Lock()
		var acct *Account
		if a := findAccount(email); a != nil && a.Active {
			cp := *a
			acct = &cp
		}
		mu.Unlock()
		if acct != nil && verifyPassword(in.Password, acct.PassHash) {
			u := User{Email: acct.Username, Role: acct.Role, Name: acct.Name}
			{
				failMu.Lock()
				delete(failures, key)
				failMu.Unlock()
				b := make([]byte, 32)
				if _, err := rand.Read(b); err != nil {
					errJSON(w, 500, "gagal membuat sesi")
					return
				}
				t := hex.EncodeToString(b)
				sessMu.Lock()
				sessions[t] = session{u, time.Now().Add(12 * time.Hour)}
				sessMu.Unlock()
				writeJSON(w, 200, map[string]any{"token": t, "username": u.Email, "email": u.Email, "name": u.Name, "role": u.Role, "role_label": roleLabel(u.Role), "must_change_password": false})
				return
			}
		}
		failMu.Lock()
		failures[key] = append(failures[key], time.Now())
		failMu.Unlock()
		errJSON(w, 401, "login gagal")
	})
	mux.HandleFunc("/api/change-password", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		var in struct {
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
		}
		if !decode(w, r, &in) {
			return
		}
		if len(in.NewPassword) < 10 {
			errJSON(w, 400, "kata sandi baru minimal 10 karakter")
			return
		}
		if in.NewPassword == in.OldPassword {
			errJSON(w, 400, "kata sandi baru harus berbeda dari kata sandi awal")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		a := findAccount(u.Email)
		if a == nil || !verifyPassword(in.OldPassword, a.PassHash) {
			errJSON(w, 400, "kata sandi awal salah")
			return
		}
		h, err := hashPassword(in.NewPassword)
		if err != nil {
			errJSON(w, 500, "gagal mengganti kata sandi")
			return
		}
		snap := snapshot()
		a.PassHash = h
		a.MustChange = false
		audit(u.Email, "ganti_kata_sandi", "user:"+u.Email, "", nil, nil)
		if !persistOrRollback(w, snap) {
			return
		}
		cur := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		sessMu.Lock()
		for t, sess := range sessions {
			if sess.user.Email == u.Email && t != cur {
				delete(sessions, t)
			}
		}
		sessMu.Unlock()
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/logout", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		sessMu.Lock()
		delete(sessions, t)
		sessMu.Unlock()
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/meters", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); ok {
			mu.Lock()
			defer mu.Unlock()
			writeJSON(w, 200, enrichedMeters())
		}
	})
	mux.HandleFunc("/api/materials", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		out := []materialView{}
		for _, m := range store.Materials {
			out = append(out, viewMaterial(m))
		}
		writeJSON(w, 200, out)
	})
	// Antrean sinkronisasi ORS — Administrator saja, tidak ada di UI operator.
	mux.HandleFunc("/api/ors-queue", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		st := r.URL.Query().Get("status")
		out := []OrsSync{}
		for _, q := range store.OrsQueue {
			if st == "" || q.Status == st {
				out = append(out, q)
			}
		}
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("/api/ors-queue/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/ors-queue/"))
		if err != nil {
			errJSON(w, 404, "antrean tidak ditemukan")
			return
		}
		var in struct {
			Status string `json:"status"`
			Note   string `json:"note"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Status != "pending" && in.Status != "done" && in.Status != "failed" {
			errJSON(w, 400, "status harus pending, done, atau failed")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range store.OrsQueue {
			if store.OrsQueue[i].ID != id {
				continue
			}
			snap := snapshot()
			store.OrsQueue[i].Status = in.Status
			store.OrsQueue[i].Note = strings.TrimSpace(in.Note)
			if in.Status == "pending" {
				store.OrsQueue[i].DoneBy, store.OrsQueue[i].DoneAt = "", ""
			} else {
				store.OrsQueue[i].DoneBy, store.OrsQueue[i].DoneAt = u.Email, nowWITA()
			}
			audit(u.Email, "ors_queue_"+in.Status, fmt.Sprintf("ors_queue:%d", id), in.Note, nil, store.OrsQueue[i])
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, store.OrsQueue[i])
			return
		}
		errJSON(w, 404, "antrean tidak ditemukan")
	})
	mux.HandleFunc("/api/utility/preview", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		mid, err1 := strconv.Atoi(r.URL.Query().Get("meter_id"))
		val, err2 := strconv.ParseFloat(r.URL.Query().Get("value"), 64)
		if err1 != nil || err2 != nil || !finite(val) {
			errJSON(w, 400, "angka meter tidak valid")
			return
		}
		var reset *meterResetInput
		if r.URL.Query().Get("meter_reset") == "1" {
			if u.Role != "admin" && u.Role != "spv" && u.Role != "shiftleader" {
				errJSON(w, 403, "meter diganti/reset hanya bisa dicatat SPV, Shift Leader, atau Administrator")
				return
			}
			reset = &meterResetInput{Reason: r.URL.Query().Get("reset_reason")}
			if rs := r.URL.Query().Get("reset_initial"); rs != "" {
				rv, rerr := strconv.ParseFloat(rs, 64)
				if rerr != nil || !finite(rv) {
					errJSON(w, 400, "angka awal meter baru tidak valid")
					return
				}
				reset.Initial = &rv
			}
		}
		mu.Lock()
		defer mu.Unlock()
		x, e := calcEx(mid, r.URL.Query().Get("date"), val, reset)
		if e != "" {
			writeCalcError(w, e, mid, r.URL.Query().Get("date"), val)
			return
		}
		writeJSON(w, 200, x)
	})
	mux.HandleFunc("/api/utility", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			writeJSON(w, 200, store.Readings)
			return
		}
		if !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		var in struct {
			MeterID      int      `json:"meter_id"`
			Date         string   `json:"date"`
			Value        float64  `json:"value"`
			MeterReset   bool     `json:"meter_reset"`
			ResetReason  string   `json:"reset_reason"`
			ResetInitial *float64 `json:"reset_initial"`
		}
		if !decode(w, r, &in) {
			return
		}
		var reset *meterResetInput
		if in.MeterReset {
			if u.Role != "admin" && u.Role != "spv" && u.Role != "shiftleader" {
				errJSON(w, 403, "meter diganti/reset hanya bisa dicatat SPV, Shift Leader, atau Administrator")
				return
			}
			reset = &meterResetInput{Reason: in.ResetReason, Initial: in.ResetInitial}
		}
		x, e := calcEx(in.MeterID, in.Date, in.Value, reset)
		if e != "" {
			writeCalcError(w, e, in.MeterID, in.Date, in.Value)
			return
		}
		snap := snapshot()
		x.ID = store.NextID
		store.NextID++
		x.CreatedBy = u.Email
		store.Readings = append(store.Readings, x)
		if !recalcMeter(in.MeterID) {
			store = snap
			errJSON(w, 400, "perubahan menghasilkan pemakaian/biaya negatif, ditolak")
			return
		}
		for _, rd := range store.Readings {
			if rd.ID == x.ID {
				x = rd
			}
		}
		audit(u.Email, "buat_reading", fmt.Sprintf("reading:%d", x.ID), x.ResetReason, nil, x)
		enqueueOrs("utility", x.ID, x.Date, u.Email, orsUtilityPayload(x))
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 201, x)
	})

	mux.HandleFunc("/api/utility/batch", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		var in struct {
			Date     string `json:"date"`
			Time     string `json:"time"`
			Readings []struct {
				MeterID      int      `json:"meter_id"`
				Value        float64  `json:"value"`
				MeterReset   bool     `json:"meter_reset"`
				ResetReason  string   `json:"reset_reason"`
				ResetInitial *float64 `json:"reset_initial"`
			} `json:"readings"`
		}
		if !decode(w, r, &in) {
			return
		}
		if e := checkDate(in.Date); e != "" {
			errJSON(w, 400, e)
			return
		}
		if len(in.Readings) == 0 || len(in.Readings) > 5 {
			errJSON(w, 400, "isi 1 sampai 5 meter")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		seen := map[int]bool{}
		type result struct {
			MeterID int    `json:"meter_id"`
			Status  string `json:"status"`
			Error   string `json:"error,omitempty"`
		}
		var results []result
		var pending []Reading
		hasDup := false
		for _, it := range in.Readings {
			if seen[it.MeterID] {
				results = append(results, result{it.MeterID, "duplikat", "meter yang sama dikirim dua kali dalam satu simpan"})
				hasDup = true
				continue
			}
			seen[it.MeterID] = true
			var reset *meterResetInput
			if it.MeterReset {
				if u.Role != "admin" && u.Role != "spv" && u.Role != "shiftleader" {
					errJSON(w, 403, "meter diganti/reset hanya bisa dicatat SPV, Shift Leader, atau Administrator")
					return
				}
				reset = &meterResetInput{Reason: it.ResetReason, Initial: it.ResetInitial}
			}
			x, e := calcEx(it.MeterID, in.Date, it.Value, reset)
			if e != "" {
				st := "tidak_valid"
				if strings.HasPrefix(e, "DUPLIKAT: ") {
					st = "duplikat"
					hasDup = true
					e = strings.TrimPrefix(e, "DUPLIKAT: ")
				}
				results = append(results, result{it.MeterID, st, e})
				continue
			}
			pending = append(pending, x)
		}
		if len(results) > 0 {
			code := 400
			if hasDup {
				code = 409
			}
			writeJSON(w, code, map[string]any{
				"error":   "Tidak ada yang disimpan: " + results[0].Error,
				"code":    "UTILITY_DUPLICATE",
				"results": results,
			})
			return
		}
		snap := snapshot()
		var saved []Reading
		for _, x := range pending {
			x.ID = store.NextID
			store.NextID++
			x.CreatedBy = u.Email
			store.Readings = append(store.Readings, x)
			saved = append(saved, x)
		}
		for _, x := range saved {
			if !recalcMeter(x.MeterID) {
				store = snap
				errJSON(w, 400, "Tidak ada yang disimpan: perubahan menghasilkan pemakaian/biaya negatif")
				return
			}
		}
		// ambil versi sesudah recalc untuk respons + audit + antrean ORS
		var final []Reading
		for _, x := range saved {
			for _, rd := range store.Readings {
				if rd.ID == x.ID {
					final = append(final, rd)
					audit(u.Email, "buat_reading", fmt.Sprintf("reading:%d", rd.ID), rd.ResetReason, nil, rd)
					enqueueOrs("utility", rd.ID, rd.Date, u.Email, orsUtilityPayload(rd))
				}
			}
		}
		if !persistOrRollback(w, snap) {
			return
		}
		total := 0.0
		for _, rd := range final {
			total += costVal(rd)
		}
		writeJSON(w, 201, map[string]any{"saved": final, "total_cost": round(total)})
	})
	mux.HandleFunc("/api/poc", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			writeJSON(w, 200, store.POCs)
			return
		}
		if !requireRole(w, u, "admin", "operator", "spv", "shiftleader") {
			return
		}
		var in struct {
			Date   string   `json:"date"`
			PCS    int      `json:"pcs"`
			Weight *float64 `json:"weight"`
		}
		if !decode(w, r, &in) {
			return
		}
		if e := checkDate(in.Date); e != "" {
			errJSON(w, 400, e)
			return
		}
		if e := validatePOC(in.PCS, in.Weight); e != "" {
			errJSON(w, 400, e)
			return
		}
		for _, p := range store.POCs {
			if p.Date == in.Date {
				errJSON(w, 409, "data POC tanggal itu sudah ada")
				return
			}
		}
		var ton *float64
		if in.Weight != nil {
			v := round(float64(in.PCS) * *in.Weight / 1000)
			ton = &v
		}
		p := POC{ID: store.NextID, Date: in.Date, PCS: in.PCS, Weight: in.Weight, Ton: ton, CreatedBy: u.Email}
		snap := snapshot()
		store.NextID++
		has := false
		for _, rd := range store.Readings {
			if rd.Date == in.Date {
				has = true
			}
		}
		if !has {
			s := "POC tanpa angka meter utility"
			p.Warning = &s
		}
		store.POCs = append(store.POCs, p)
		audit(u.Email, "buat_poc", fmt.Sprintf("poc:%d", p.ID), "", nil, p)
		enqueueOrs("poc", p.ID, p.Date, u.Email, map[string]any{"tanggal": p.Date, "pcs": p.PCS, "berat_per_pcs": p.Weight, "ton": p.Ton})
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 201, p)
	})
	// Fase 2 H5: penetapan stok awal/harga satuan per material, beralasan.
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
	mux.HandleFunc("/api/sparepart/issue", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			writeJSON(w, 200, store.Issues)
			return
		}
		if !requireRole(w, u, "admin", "operator", "spv", "shiftleader", "sparepart") {
			return
		}
		var in struct {
			MaterialID     int     `json:"material_id"`
			Qty            float64 `json:"qty"`
			Reason         string  `json:"reason"`
			JobRef         string  `json:"job_ref"`
			Note           string  `json:"note"`
			Date           string  `json:"date"`
			OverrideReason string  `json:"override_reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		in.Note = strings.TrimSpace(in.Note)
		if len(in.Note) > 300 {
			errJSON(w, 400, "keterangan terlalu panjang")
			return
		}
		issueDate := todayWITA()
		if in.Date != "" {
			if _, err := time.Parse("2006-01-02", in.Date); err != nil || in.Date > issueDate {
				errJSON(w, 400, "tanggal pemakaian tidak wajar")
				return
			}
			issueDate = in.Date
		}
		in.JobRef = strings.TrimSpace(in.JobRef)
		if in.Reason == "" || in.JobRef == "" {
			errJSON(w, 400, "alasan pengambilan dan referensi pekerjaan wajib diisi")
			return
		}
		if len(in.Reason) > 300 || len(in.JobRef) > 80 {
			errJSON(w, 400, "alasan atau referensi terlalu panjang")
			return
		}
		if !finite(in.Qty) || in.Qty <= 0 || in.Qty > 1000000 {
			errJSON(w, 400, "jumlah harus lebih dari 0")
			return
		}
		for _, m := range store.Materials {
			if m.ID == in.MaterialID {
				if strings.EqualFold(m.Unit, "Pcs") && in.Qty != math.Trunc(in.Qty) {
					errJSON(w, 400, "jumlah untuk satuan Pcs harus bilangan bulat")
					return
				}
				if m.Inactive {
					errJSON(w, 400, "material tidak aktif")
					return
				}
				avail := m.Stock - reserved(m.ID)
				override := in.Qty > avail
				if override && len(strings.TrimSpace(in.OverrideReason)) < 10 {
					errJSONCode(w, 409, "STOK_TIDAK_CUKUP",
						fmt.Sprintf("jumlah melebihi stok tersedia %v %s (stok %v, sudah dipesan %v). Tetapkan stok awal dulu, atau ajukan persetujuan khusus dengan alasan tertulis.", avail, m.Unit, m.Stock, reserved(m.ID)),
						map[string]any{"material_id": m.ID, "stock": m.Stock, "reserved": reserved(m.ID),
							"available": avail, "qty": in.Qty, "stock_set": m.StockSet})
					return
				}
				price, amount, known := 0.0, 0.0, false
				if priceValid(m) {
					price, amount, known = m.LastPrice, round(in.Qty*m.LastPrice), true
				}
				if !finite(amount) {
					errJSON(w, 400, "nilai permintaan tidak wajar")
					return
				}
				snap := snapshot()
				iss := Issue{ID: store.NextID, Date: issueDate, MaterialID: m.ID, Material: m.Name, Qty: in.Qty, Price: price, Amount: amount, Store: "4000", Reason: in.Reason, JobRef: in.JobRef, Note: in.Note, Status: "PENDING", RequestedBy: u.Email,
					StockOverride: override, OverrideReason: strings.TrimSpace(in.OverrideReason), AmountKnown: known}
				store.NextID++
				store.Issues = append(store.Issues, iss)
				enqueueOrs("good_issue", iss.ID, iss.Date, u.Email, map[string]any{"tanggal": iss.Date, "material_id": iss.MaterialID, "material": iss.Material, "qty": iss.Qty, "satuan": m.Unit, "store": iss.Store, "alasan": iss.Reason, "referensi": iss.JobRef, "keterangan": iss.Note, "status_ess": iss.Status})
				if !persistOrRollback(w, snap) {
					return
				}
				writeJSON(w, 201, iss)
				return
			}
		}
		errJSON(w, 404, "material tidak ditemukan")
	})
	mux.HandleFunc("/api/sparepart/stock-adjust", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		// Penyesuaian stok/opname HANYA Admin Sparepart (owner 12 Des 22:08).
		if !requireRole(w, u, "sparepart") {
			return
		}
		var in struct {
			MaterialID int     `json:"material_id"`
			NewStock   float64 `json:"new_stock"`
			Reason     string  `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		if len(in.Reason) < 5 || len(in.Reason) > 300 {
			errJSON(w, 400, "alasan penyesuaian wajib diisi, minimal 5 karakter")
			return
		}
		if !finite(in.NewStock) || in.NewStock < 0 || in.NewStock > 10000000 {
			errJSON(w, 400, "stok hasil opname tidak wajar")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range store.Materials {
			m := &store.Materials[i]
			if m.ID != in.MaterialID {
				continue
			}
			if strings.EqualFold(m.Unit, "Pcs") && in.NewStock != math.Trunc(in.NewStock) {
				errJSON(w, 400, "stok untuk satuan Pcs harus bilangan bulat")
				return
			}
			snap := snapshot()
			before := m.Stock
			beforeState := materialAuditState(*m)
			m.Stock = in.NewStock
			m.StockSet = true
			audit(u.Email, "penyesuaian_stok", fmt.Sprintf("material:%d", m.ID), in.Reason,
				beforeState, materialAuditState(*m))
			enqueueOrs("penyesuaian_stok", m.ID, todayWITA(), u.Email, map[string]any{
				"tanggal": todayWITA(), "material_id": m.ID, "material": m.Name, "code": m.Code,
				"stok_sebelum": before, "stok_sesudah": m.Stock, "satuan": m.Unit, "alasan": in.Reason})
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, map[string]any{"material_id": m.ID, "material": m.Name,
				"stock_before": before, "stock_after": m.Stock, "unit": m.Unit})
			return
		}
		errJSON(w, 404, "material tidak ditemukan")
	})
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
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			out := store.StockIns
			if out == nil {
				out = []StockIn{}
			}
			writeJSON(w, 200, out)
			return
		}
		var in struct {
			MaterialID int      `json:"material_id"`
			Qty        float64  `json:"qty"`
			Price      *float64 `json:"price"`
			Note       string   `json:"note"`
			Date       string   `json:"date"`
			Reason     string   `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		in.Note = strings.TrimSpace(in.Note)
		in.Reason = strings.TrimSpace(in.Reason)
		if len(in.Note) > 300 {
			errJSON(w, 400, "catatan terlalu panjang")
			return
		}
		if !finite(in.Qty) || in.Qty <= 0 || in.Qty > 1000000 {
			errJSON(w, 400, "jumlah barang masuk harus lebih dari 0")
			return
		}
		if in.Price != nil && (!finite(*in.Price) || *in.Price < 0) {
			errJSON(w, 400, "harga tidak wajar")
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
			// Fase 2 H5: perubahan harga wajib beralasan; harga 0/Rp1 tidak
			// menimpa harga valid dan tidak menyamar sebagai harga.
			reason := in.Reason
			if reason == "" {
				reason = in.Note
			}
			price, amount, known := 0.0, 0.0, false
			setPrice := false
			if in.Price != nil && *in.Price > 1 {
				if (!priceValid(*m) || *in.Price != m.LastPrice) && len(reason) < 5 {
					errJSON(w, 400, "perubahan harga satuan wajib disertai alasan tertulis (catatan barang masuk)")
					return
				}
				price, known, setPrice = *in.Price, true, true
			} else if in.Price == nil && priceValid(*m) {
				price, known = m.LastPrice, true
			}
			amount = round(in.Qty * price)
			if !finite(amount) {
				errJSON(w, 400, "nilai barang masuk tidak wajar")
				return
			}
			snap := snapshot()
			beforeState := materialAuditState(*m)
			m.Stock = round(m.Stock + in.Qty)
			m.StockSet = true
			if setPrice {
				m.LastPrice = price
				m.PriceSet = true
			}
			si := StockIn{ID: store.NextID, Date: date, MaterialID: m.ID, Material: m.Name, Qty: in.Qty, Price: price, Amount: amount, Store: "4000", Note: in.Note, StockAfter: m.Stock, CreatedBy: u.Email, AmountKnown: known}
			store.NextID++
			store.StockIns = append(store.StockIns, si)
			audit(u.Email, "stock_in", "material:"+m.Code, reason, beforeState,
				map[string]any{"material": materialAuditState(*m), "stock_in": si})
			enqueueOrs("barang_masuk", si.ID, si.Date, u.Email, map[string]any{"tanggal": si.Date, "material_id": si.MaterialID, "material": si.Material, "kode": m.Code, "qty": si.Qty, "satuan": m.Unit, "harga": si.Price, "store": si.Store, "catatan": si.Note})
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 201, si)
			return
		}
		errJSON(w, 404, "material tidak ditemukan")
	})
	mux.HandleFunc("/api/sparepart/issue/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 5 || (parts[4] != "approve" && parts[4] != "reject") {
			errJSON(w, 404, "not found")
			return
		}
		id, err := strconv.Atoi(parts[3])
		if err != nil {
			errJSON(w, 404, "permintaan tidak ditemukan")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range store.Issues {
			if store.Issues[i].ID != id {
				continue
			}
			if store.Issues[i].Status != "PENDING" {
				errJSON(w, 409, "permintaan ini sudah diproses")
				return
			}
			own := store.Issues[i].RequestedBy == u.Email
			if parts[4] == "reject" && own {
				// Pembuat boleh membatalkan permintaannya sendiri.
			} else {
				if u.Role != "sparepart" && u.Role != "admin" {
					errJSON(w, 403, "hanya Admin Sparepart yang bisa memproses permintaan ini")
					return
				}
				if own {
					errJSON(w, 403, "tidak bisa memproses permintaan sendiri, minta Admin Sparepart lain")
					return
				}
			}
			snap := snapshot()
			if parts[4] == "reject" {
				beforeIss := store.Issues[i]
				store.Issues[i].Status = "REJECTED"
				store.Issues[i].ApprovedBy = u.Email
				audit(u.Email, "tolak_good_issue", fmt.Sprintf("issue:%d", id), "", beforeIss, store.Issues[i])
				if !persistOrRollback(w, snap) {
					return
				}
				writeJSON(w, 200, store.Issues[i])
				return
			}
			if !finite(store.Issues[i].Qty) || store.Issues[i].Qty <= 0 {
				errJSON(w, 400, "jumlah permintaan tidak valid")
				return
			}
			var approveIn struct {
				OverrideReason string `json:"override_reason"`
			}
			_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&approveIn)
			approveIn.OverrideReason = strings.TrimSpace(approveIn.OverrideReason)
			for j := range store.Materials {
				if store.Materials[j].ID == store.Issues[i].MaterialID {
					mat := &store.Materials[j]
					beforeMat := materialAuditState(*mat)
					beforeIss := store.Issues[i]
					if mat.Stock < store.Issues[i].Qty {
						if len(approveIn.OverrideReason) < 10 {
							errJSONCode(w, 409, "PERLU_PERSETUJUAN_KHUSUS",
								fmt.Sprintf("Permintaan %s belum bisa disetujui: diminta %v %s, stok tercatat %v %s. Catat barang masuk dulu, atau setujui khusus dengan alasan tertulis. Permintaan tetap Menunggu persetujuan.",
									store.Issues[i].Material, store.Issues[i].Qty, mat.Unit, mat.Stock, mat.Unit),
								map[string]any{"stock": mat.Stock, "qty": store.Issues[i].Qty, "stock_set": mat.StockSet})
							return
						}
						store.Issues[i].StockOverride = true
						store.Issues[i].OverrideReason = approveIn.OverrideReason
						store.Issues[i].OverrideBy = u.Email
						store.Issues[i].OverrideAt = nowWITA()
					}
					// Defisit hanya lewat persetujuan khusus tercatat di atas.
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
					audit(u.Email, action, fmt.Sprintf("issue:%d", id), approveIn.OverrideReason,
						map[string]any{"issue": beforeIss, "material": beforeMat},
						map[string]any{"issue": store.Issues[i], "material": materialAuditState(*mat)})
					if !persistOrRollback(w, snap) {
						return
					}
					writeJSON(w, 200, store.Issues[i])
					return
				}
			}
			errJSON(w, 404, "material tidak ditemukan")
			return
		}
		errJSON(w, 404, "permintaan tidak ditemukan")
	})
	mux.HandleFunc("/api/report/daily", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		date := r.URL.Query().Get("date")
		if e := checkDate(date); e != "" {
			errJSON(w, 400, e)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		util := []Reading{}
		var poc *POC
		seen := map[int]bool{}
		for _, rd := range store.Readings {
			if rd.Date == date {
				util = append(util, rd)
				seen[rd.MeterID] = true
			}
		}
		for i := range store.POCs {
			if store.POCs[i].Date == date {
				poc = &store.POCs[i]
			}
		}
		warnings := []string{}
		var missing []string
		for _, m := range meters {
			if !seen[m.ID] {
				missing = append(missing, m.Name)
			}
		}
		if len(missing) > 0 {
			warnings = append(warnings, "meter belum lengkap: "+strings.Join(missing, ", "))
		}
		if poc == nil {
			warnings = append(warnings, "POC belum diisi")
		}
		writeJSON(w, 200, map[string]any{"date": date, "utility": util, "poc": poc, "warnings": warnings})
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "3200"
	}
	fmt.Println("ESS Go v1.8.1 listening on", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}
