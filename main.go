package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/binary"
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
	"math/big"
	"net/http"
	"net/url"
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

// GasFactorSetting: Faktor 2 konversi gas (Excel Daily Report Utility,
// kolom AA = selisih m3 x 1,8315 x Faktor 2). Excel tidak menamai faktor
// ini tekanan/temperatur, jadi ESS menyebutnya Faktor 1 / Faktor 2 saja.
// Riwayat append-only; pembacaan menyimpan snapshot faktornya sehingga
// penetapan baru tidak menghitung ulang histori.
type GasFactorSetting struct {
	Factor2       float64 `json:"factor2"`
	EffectiveFrom string  `json:"effective_from"`
	Reason        string  `json:"reason"`
	SetBy         string  `json:"set_by"`
	SetAt         string  `json:"set_at"`
}
type Config struct {
	MeterInitial    map[string]float64 `json:"meter_initial,omitempty"`
	MeterInitialSrc map[string]string  `json:"meter_initial_source,omitempty"`
	// Fase 2 M7: riwayat append-only, berlaku prospektif menurut tanggal/bulan.
	TariffHistory     []TariffHistoryEntry `json:"tariff_history,omitempty"`
	BudgetHistory     []BudgetSetting      `json:"budget_history,omitempty"`
	GasFactor2History []GasFactorSetting   `json:"gas_factor2_history,omitempty"`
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
	UsageKg    *float64 `json:"usage_kg,omitempty"`
	UsageMmbtu *float64 `json:"usage_mmbtu,omitempty"`
	// v1.14.0 gas berbasis meter: Value = meter akhir m3, Previous =
	// meter awal m3, Usage = kg hasil konversi server.
	// kg = (meter_akhir-meter_awal) x Faktor 1 (1,8315) x Faktor 2.
	MeterStart *float64 `json:"meter_awal,omitempty"`
	MeterEnd   *float64 `json:"meter_akhir,omitempty"`
	DeltaM3    *float64 `json:"delta_m3,omitempty"`
	Factor1    *float64 `json:"faktor1,omitempty"`
	Factor2    *float64 `json:"faktor2,omitempty"`
	// GasKgLocked: kg lama (ORS) adalah sumber kebenaran untuk baris
	// backfill Excel; recalc tidak menimpanya dengan hasil rumus.
	GasKgLocked      bool     `json:"gas_kg_locked,omitempty"`
	GasSource        string   `json:"gas_source,omitempty"`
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
	// v1.21.0 form Gas kertas (REPORT PEMAKAIAN GAS): line aktif, jumlah
	// tabung, pressure, kondisi tabung/selang Line A/B 1-10
	// ("ok"=✓ ok/isi, "x"=bocor/rusak, "-"=kosong), paraf OP dari akun.
	GasLine        string   `json:"gas_line,omitempty"`
	GasTubes       *int     `json:"gas_tabung,omitempty"`
	GasPressure    *float64 `json:"gas_pressure_bar,omitempty"`
	GasCondA       []string `json:"gas_kondisi_a,omitempty"`
	GasCondB       []string `json:"gas_kondisi_b,omitempty"`
	GasOpName      string   `json:"gas_paraf_op,omitempty"`
	GasStartManual bool     `json:"gas_meter_awal_manual,omitempty"`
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
	ID          int      `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Unit        string   `json:"unit"`
	Stock       float64  `json:"stock"`
	LastPrice   float64  `json:"last_price"`
	BufferStock *float64 `json:"buffer_stock"`
	// v1.13.0: klasifikasi Fast/Slow/Critical manual (override) oleh
	// Admin Sparepart/Administrator. Kosong = otomatis dari hitungan
	// 90 hari + buffer. Override mengalahkan hitungan otomatis.
	MovementClassOverride   string `json:"movement_class_override,omitempty"`
	MovementClassOverrideBy string `json:"movement_class_override_by,omitempty"`
	MovementClassOverrideAt string `json:"movement_class_override_at,omitempty"`
	Store                   string `json:"store,omitempty"`
	Inactive                bool   `json:"inactive,omitempty"`
	// Fase 2 H5: membedakan "belum ditetapkan" dari nilai 0 yang sah.
	StockSet bool `json:"stock_set"`
	PriceSet bool `json:"price_set"`
}
type Issue struct {
	ID          int     `json:"id"`
	Date        string  `json:"date,omitempty"`
	MaterialID  int     `json:"material_id"`
	Material    string  `json:"material,omitempty"`
	Qty         float64 `json:"qty"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
	Store       string  `json:"store"`
	Reason      string  `json:"reason"`
	JobRef      string  `json:"job_ref"`
	Note        string  `json:"note,omitempty"`
	Status      string  `json:"status"`
	RequestedBy string  `json:"requested_by"`
	ApprovedBy  string  `json:"approved_by,omitempty"`
	// v1.19.0 paraf elektronik: siapa menyetujui/menolak dan kapan.
	// Data lama kosong = belum tercatat, tidak dikarang.
	ApprovedAt      string   `json:"approved_at,omitempty"`
	RequestedByName string   `json:"requested_by_name,omitempty"`
	ApprovedByName  string   `json:"approved_by_name,omitempty"`
	StockAfter      *float64 `json:"stock_after,omitempty"`
	Origin          string   `json:"origin,omitempty"`
	// Fase 2 H5: persetujuan khusus pengeluaran melebihi stok tersedia.
	// v1.13.0 field AidaForm Penggunaan Sparepart: Mesin, Line,
	// Pemberi, Penerima, Waktu. Data lama kosong = belum tercatat.
	Machine  string `json:"machine,omitempty"`
	Line     string `json:"line,omitempty"`
	Giver    string `json:"giver,omitempty"`
	Receiver string `json:"receiver,omitempty"`
	Time     string `json:"time,omitempty"`
	// v1.19.0: pihak pemakai. "" = pengambil sendiri, "SCM" = dicatat
	// Admin Sparepart atas nama SCM (Paraf User tercetak SCM; Penerima
	// tetap nama akun pencatat, Pemberi nama penyetuju). Data lama
	// tanpa penanda = mode biasa.
	UserParty      string `json:"user_party,omitempty"`
	StockOverride  bool   `json:"stock_override,omitempty"`
	OverrideReason string `json:"override_reason,omitempty"`
	OverrideBy     string `json:"override_by,omitempty"`
	OverrideAt     string `json:"override_at,omitempty"`
	AmountKnown    bool   `json:"amount_known,omitempty"`
	// v1.20.0 approval dua tahap EG-001: L1 Shift Leader lalu L2 SPV.
	// Status PENDING = menunggu L1, PENDING_L2 = menunggu L2,
	// APPROVED = L2 selesai (stok baru terpotong), REJECTED = ditolak
	// pada tahap RejectStage (1/2, 0 = batal pembuat/legacy).
	// Kode unik per approval + hash isi dokumen: QR verifikasi sah
	// hanya bila isi sekarang sama dengan isi saat disetujui.
	L1By        string `json:"l1_by,omitempty"`
	L1ByName    string `json:"l1_by_name,omitempty"`
	L1At        string `json:"l1_at,omitempty"`
	L1Code      string `json:"l1_code,omitempty"`
	L1Hash      string `json:"l1_hash,omitempty"`
	L2Code      string `json:"l2_code,omitempty"`
	L2Hash      string `json:"l2_hash,omitempty"`
	RejectStage int    `json:"reject_stage,omitempty"`
}

// ---- v1.20.0 approval dua tahap L1 Shift Leader -> L2 SPV ----
func isPendingIssue(st string) bool { return st == "PENDING" || st == "PENDING_L2" }

// approvalStageOf: tahap yang sedang menunggu (1/2), 0 bila selesai.
func approvalStageOf(is Issue) int {
	switch is.Status {
	case "PENDING":
		return 1
	case "PENDING_L2":
		return 2
	}
	return 0
}
func stageRole(stage int) string {
	if stage == 1 {
		return "shiftleader"
	}
	return "spv"
}
func stageLabel(stage int) string {
	if stage == 1 {
		return "L1 Shift Leader"
	}
	return "L2 SPV"
}

// issueDocHash: sidik isi dokumen yang disetujui. Berubah bila isi
// transaksi berubah sesudah approval, sehingga QR lama tidak sah.
func issueDocHash(is Issue, stage int, code, by, at string) string {
	canon := strings.Join([]string{
		"EG001", strconv.Itoa(is.ID), is.Date, is.Time,
		strconv.Itoa(is.MaterialID), is.Material,
		strconv.FormatFloat(is.Qty, 'f', -1, 64),
		strconv.FormatFloat(is.Price, 'f', -1, 64),
		is.Machine, is.Line, is.Reason, is.JobRef, is.Note,
		is.RequestedBy, is.UserParty,
		"L" + strconv.Itoa(stage), code, by, at,
	}, "|")
	h := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(h[:])
}

var approvalCodeAlphabet = []byte("ABCDEFGHJKMNPQRSTUVWXYZ23456789")

// newApprovalCode: EG001-YYYYMMDD-<id>-L1/L2-XXXXXX, unik di semua
// transaksi (cek L1+L2), acak kripto. Panggil dengan mu dipegang.
func newApprovalCode(is Issue, stage int) string {
	date := strings.ReplaceAll(is.Date, "-", "")
	if len(date) != 8 {
		date = strings.ReplaceAll(todayWITA(), "-", "")
	}
	for {
		b := make([]byte, 6)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		suffix := make([]byte, 6)
		for i, v := range b {
			suffix[i] = approvalCodeAlphabet[int(v)%len(approvalCodeAlphabet)]
		}
		code := fmt.Sprintf("EG001-%s-%d-L%d-%s", date, is.ID, stage, suffix)
		used := false
		for _, o := range store.Issues {
			if o.L1Code == code || o.L2Code == code {
				used = true
				break
			}
		}
		if !used {
			return code
		}
	}
}

func approvalVerifyURL(code string) string {
	return "https://ess.alfanza.my.id/verifikasi/" + code
}

// findApprovalByCode: cari kode L1/L2. mu dipegang pemanggil.
func findApprovalByCode(code string) (*Issue, int) {
	code = strings.ToUpper(strings.TrimSpace(code))
	for i := range store.Issues {
		if store.Issues[i].L1Code == code && code != "" {
			return &store.Issues[i], 1
		}
		if store.Issues[i].L2Code == code && code != "" {
			return &store.Issues[i], 2
		}
	}
	return nil, 0
}

// approvalValid: sah bila hash cocok dan status tidak dibatalkan.
// L1 tetap sah sebagai catatan tahap 1 walau L2 belum/ditolak, tetapi
// dokumen EG-001 hanya sah penuh setelah L2 (lihat handler).
func approvalValid(is Issue, stage int) bool {
	if stage == 1 {
		return is.L1Code != "" && is.L1Hash == issueDocHash(is, 1, is.L1Code, is.L1By, is.L1At)
	}
	return is.L2Code != "" && is.Status == "APPROVED" &&
		is.L2Hash == issueDocHash(is, 2, is.L2Code, is.ApprovedBy, is.ApprovedAt)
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
// StockCancel: pembatalan satu transaksi penambahan stok. Record asal
// tidak dihapus; stok dikembalikan sebesar delta transaksi itu.
type StockCancel struct {
	ID         int     `json:"id"`
	MaterialID int     `json:"material_id"`
	RefKey     string  `json:"ref_key"`
	Qty        float64 `json:"qty"`
	StockAfter float64 `json:"stock_after"`
	Reason     string  `json:"reason"`
	By         string  `json:"by"`
	At         string  `json:"at"`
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
	// v1.18.0 aditif (pola Master Tools ORS): identitas alat.
	Serial         string `json:"serial,omitempty"`
	Type           string `json:"type,omitempty"`
	Category       string `json:"category,omitempty"`
	Scope          string `json:"scope,omitempty"`
	Department     string `json:"department,omitempty"`
	Status         string `json:"status,omitempty"` // Active|Inactive|Rusak|Hilang|Mutasi|Not Calib|Baru
	IntervalMonths int    `json:"interval_months,omitempty"`
	PIC            string `json:"pic,omitempty"` // Internal|Eksternal|TERA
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
	// v1.18.0 aditif: realisasi satu sumber status (pola ORS, definisi ESS).
	PIC            string   `json:"pic,omitempty"` // Internal|Eksternal|TERA
	IntervalMonths int      `json:"interval_months,omitempty"`
	RealizedDate   string   `json:"realized_date,omitempty"`
	Result         string   `json:"result,omitempty"` // PASS|NOT PASS
	CertificateNo  string   `json:"certificate_no,omitempty"`
	ReportNo       string   `json:"report_no,omitempty"`
	Vendor         string   `json:"vendor,omitempty"`
	Cost           *float64 `json:"cost,omitempty"`
	Remarks        string   `json:"remarks,omitempty"`
	RealizedBy     string   `json:"realized_by,omitempty"`
	NextDueDate    string   `json:"next_due_date,omitempty"`
	MovedFrom      string   `json:"moved_from,omitempty"`
	MoveReason     string   `json:"move_reason,omitempty"`
}

// SparepartRequest: permintaan sparepart TANPA kode material (v1.13.0).
// Field mengikuti kebutuhan wajar; form Google owner belum terverifikasi
// fetch-nya, jadi field ini belum tentu sama persis dengan form asli.
// Status: MENUNGGU | DIPROSES | SELESAI | DITOLAK, dikelola Admin
// Sparepart/Administrator. Peminta selalu akun yang login.
type SparepartRequest struct {
	ID          int     `json:"id"`
	Date        string  `json:"date"`
	Name        string  `json:"name"`
	Spec        string  `json:"spec,omitempty"`
	Qty         float64 `json:"qty"`
	Unit        string  `json:"unit"`
	Machine     string  `json:"machine,omitempty"`
	Line        string  `json:"line,omitempty"`
	Reason      string  `json:"reason"`
	RequestedBy string  `json:"requested_by"`
	Status      string  `json:"status"`
	Note        string  `json:"note,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedBy   string  `json:"updated_by,omitempty"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
}
type Store struct {
	Version   int          `json:"version"`
	Users     []Account    `json:"users"`
	Config    Config       `json:"config"`
	Audit     []AuditEntry `json:"audit"`
	Readings  []Reading    `json:"readings"`
	POCs      []POC        `json:"pocs"`
	Materials []Material   `json:"materials"`
	Issues    []Issue      `json:"issues"`
	StockIns  []StockIn    `json:"stock_ins,omitempty"`
	// v1.13.0 aditif: data lama tanpa field ini tetap terbaca.
	SparepartRequests []SparepartRequest `json:"sparepart_requests,omitempty"`
	OrsQueue          []OrsSync          `json:"ors_queue,omitempty"`
	Tools             []Tool             `json:"tools,omitempty"`
	CalSched          []CalSchedule      `json:"calibration_schedule,omitempty"`
	// v1.17.0 aditif: langganan Web Push per akun/perangkat + log kirim
	// ticker (dedup kind+ref+tanggal). Kunci VAPID TIDAK di sini: file
	// terpisah 0600 (ESS_VAPID_FILE), tidak ikut backup Store.
	PushSubs []PushSub  `json:"push_subs,omitempty"`
	PushSent []PushSent `json:"push_sent,omitempty"`
	GasLineChanges []GasLineChange `json:"gas_line_changes,omitempty"`
	// v1.27.0 pembatalan transaksi penambahan stok (double input).
	StockCancels []StockCancel `json:"stock_cancels,omitempty"`
	UtilityPoints []UtilityPointRecord `json:"utility_points,omitempty"`
	NextID   int        `json:"next_id"`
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
		{ID: 2, Name: "LPG Usage", Unit: "Kg", Type: "Flow Meter", Tariff: 19279, BillingUnit: "Kg", Multiply: 1, ReportUnit: "Mmbtu", ReportFactor: gasMmbtuFactor},
		{ID: 3, Name: "Solar Usage", Unit: "Liter", Type: "Usage", Tariff: 15500, BillingUnit: "Liter", Multiply: 1},
		{ID: 4, Name: "Listrik WBP", Unit: "Kwh", Type: "Flow Meter", Tariff: 1553.67, BillingUnit: "Kwh", Multiply: 1000},
		{ID: 5, Name: "Listrik LWBP", Unit: "Kwh", Type: "Flow Meter", Tariff: 1035.78, BillingUnit: "Kwh", Multiply: 1000},
	}
)

// gasMmbtuFactor: konversi laporan ORS Kg -> MMBtu (Meter Setting ORS).
const gasMmbtuFactor = 0.043506105

// Konversi meter gas (owner 14 Des 2026, terverifikasi Luna dari Excel
// Daily_Report_Utility sheet DES26: Z=Y berikutnya-Y, AA=Z*1,8315*5,462,
// AB=AA/50 tabung; 1-12 Des cocok ORS pembulatan 2 desimal).
// Faktor 1 tetap 1,8315; Faktor 2 default 5,462 dan bisa diatur
// Administrator (sheet NOV26 faktor kedua bervariasi harian).
const gasFactor1 = 1.8315
const gasFactor2Default = 5.462

// gasFactor2On: Faktor 2 berlaku pada tanggal pembacaan.
func gasFactor2On(date string) (float64, *GasFactorSetting) {
	var best *GasFactorSetting
	for i := range store.Config.GasFactor2History {
		e := &store.Config.GasFactor2History[i]
		if e.EffectiveFrom <= date && (best == nil || e.EffectiveFrom >= best.EffectiveFrom) {
			best = e
		}
	}
	if best != nil {
		return best.Factor2, best
	}
	return gasFactor2Default, nil
}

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
// v1.27.0 lock edit utility (owner 16 Des 04:35 WITA): data utility
// berumur <=2 hari masih bisa diedit role berwenang; lebih dari 2 hari
// terkunci, hanya Administrator (Alif) yang bisa edit, dengan alasan+audit.
func isAdministratorRole(role string) bool { return role == "admin" || role == "administrator" }
func utilityAgeDays(date string) int {
	d, err1 := time.Parse("2006-01-02", date)
	t, err2 := time.Parse("2006-01-02", todayWITA())
	if err1 != nil || err2 != nil { return 9999 }
	return int(t.Sub(d).Hours() / 24)
}
func utilityLocked(date string) bool { return utilityAgeDays(date) > 2 }
func utilityEditDenied(u User, date string) string {
	if isAdministratorRole(u.Role) { return "" }
	if utilityLocked(date) {
		return "data utility tanggal " + date + " sudah terkunci (lebih dari 2 hari), hanya Administrator yang bisa mengedit"
	}
	return ""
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
		case validDate(c.RealizedDate):
			v.ComputedStatus = "SELESAI"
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
	// MissingYesterday: tanggal kemarin belum ada data. Utility dicatat
	// keesokan harinya (owner 14 Des 2026), jadi yang ditandai hanya
	// kemarin yang kosong; hari berjalan belum terlambat. Solar tidak
	// dipakai terus-menerus: tidak pernah stale/diperingatkan.
	MissingYesterday bool `json:"missing_yesterday"`
	Stale            bool `json:"stale"`
}

func dataFreshness() []freshnessRow {
	td := todayWITA()
	kemarin := time.Now().UTC().Add(8*time.Hour).AddDate(0, 0, -1).Format("2006-01-02")
	last := map[int]string{}
	adaKemarin := map[int]bool{}
	for _, r := range store.Readings {
		if r.Date > last[r.MeterID] {
			last[r.MeterID] = r.Date
		}
		if r.Date == kemarin {
			adaKemarin[r.MeterID] = true
		}
	}
	out := []freshnessRow{}
	for _, m := range meters {
		name := meterLabelGo[m.ID]
		if name == "" {
			name = m.Name
		}
		row := freshnessRow{MeterID: m.ID, Name: name, LastDate: last[m.ID], MissingToday: last[m.ID] != td,
			MissingYesterday: !adaKemarin[m.ID], Stale: true}
		if row.LastDate != "" {
			d := daysBetween(row.LastDate, td)
			row.DaysSince = &d
			// Stale hanya bila kemarin kosong, walau hari ini sudah
			// terisi lebih awal. Solar (id 3) selalu netral.
			row.Stale = row.MissingYesterday && m.ID != 3
		}
		if m.ID == 3 {
			row.Stale = false
		}
		out = append(out, row)
	}
	lastPOC := ""
	pocKemarin := false
	for _, pc := range store.POCs {
		if pc.Date > lastPOC {
			lastPOC = pc.Date
		}
		if pc.Date == kemarin {
			pocKemarin = true
		}
	}
	// POC yang belum pernah tercatat bukan data berhenti; baru dihitung
	// terlambat/belum diisi sesudah pernah ada POC tercatat.
	row := freshnessRow{MeterID: 0, Name: "POC", LastDate: lastPOC, MissingToday: lastPOC != td,
		MissingYesterday: !pocKemarin, Stale: false}
	if lastPOC != "" {
		d := daysBetween(lastPOC, td)
		row.DaysSince = &d
		row.Stale = row.MissingYesterday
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
		return "Menunggu L1 Shift Leader"
	case "PENDING_L2":
		return "Menunggu L2 SPV"
	case "APPROVED":
		return "Disetujui"
	case "REJECTED":
		return "Ditolak"
	case "BELUM_DIISI":
		return "Belum diisi"
	case "TERLAMBAT":
		return "Lewat jadwal"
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
				v.Code + " kalibrasi lewat jadwal " + strconv.Itoa(v.DaysOverdue) + " hari",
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
			// Hari berjalan tidak ditandai; hanya kemarin yang kosong.
			// Solar tidak diperingatkan (pemakaian tidak terus-menerus).
			if f.Stale && f.MeterID != 3 {
				meta := "belum ada data tercatat"
				if f.LastDate != "" {
					meta = "terakhir " + f.LastDate
				}
				out = append(out, notifItem{"input_terlambat", strconv.Itoa(f.MeterID),
					f.Name + " belum diisi", meta, tujuan})
			}
		}
	}
	for _, is := range store.Issues {
		if !isPendingIssue(is.Status) {
			continue
		}
		// Lonceng hanya approver tahap berjalan (+ Administrator
		// cadangan) dan pengaju sendiri.
		stage := approvalStageOf(is)
		if u.Role != stageRole(stage) && u.Role != "admin" && is.RequestedBy != u.Email {
			continue
		}
		out = append(out, notifItem{"persetujuan", strconv.Itoa(is.ID),
			"Menunggu " + stageLabel(stage) + ": " + namaTampilGo(is.Material),
			fmtNum(is.Qty) + ", " + fmtRp(is.Amount), "sparepart-riwayat?status=menunggu"})
	}
	reserved := map[int]float64{}
	for _, is := range store.Issues {
		if isPendingIssue(is.Status) {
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
		} else if (m.BufferStock != nil && avail <= *m.BufferStock) || (m.BufferStock == nil && avail <= 5) {
			meta := "tersedia " + fmtNum(avail) + " " + satuanTampilGo(m.Unit)
			if m.BufferStock != nil {
				meta += ", buffer " + fmtNum(*m.BufferStock) + " " + satuanTampilGo(m.Unit)
			}
			out = append(out, notifItem{"stok_menipis", m.Code,
				"Stok menipis: " + namaTampilGo(m.Name), meta, "sparepart?filter=menipis"})
		}
	}
	return out
}

// ---- v1.17.0 master Line & Mesin (satu sumber server) ----
// Daftar persis owner. Frontend mengambil lewat GET /api/master/line-mesin;
// validasi server whitelist untuk Pengambilan & Pemakaian dan Permintaan
// Sparepart Baru. Data lama free-text tidak diubah, tetap tampil apa adanya.
var masterLines = []string{"WB", "SB", "Utility", "Building", "No Line"}
var masterMachines = []string{
	"KOMPRESOR", "ROOTS BLOWER", "DOSING PUMP WTP", "AHU MAKE UP",
	"AHU PACKAGING", "DOSING PUMP WWTP", "SUPLY FAN",
	"MEDIUM RANGER WATER COOLER", "AC CASSETE", "AC SPLIT WALL",
	"GROUND WATER TANK", "POMPA", "TRAVO", "GENSET", "PANEL ROOM",
	"HYDRANT", "COOL ROOM", "CHILLER", "MOTOR BLOWER EXHAUST FAN",
	"AIR DRAYER", "UV VIQUA VP600", "UV VIQUA VP950", "AIR CURTAIN",
	"CELLING FAN", "WATER PURIFIER", "FLOUR SIFTER REGULAR LINE SB",
	"FLOUR SIFTER REGULAR LINE WB", "ROBOT COUPE CL 50 LINE SB",
	"ROBOT COUPE CL 50 LINE WB", "SCOTSMAN ICE MAKER LINE SB",
	"SCOTSMAN ICE MAKER LINE WB", "INDUSTRIAL SPIRAL MIXER LINE SB",
	"INDUSTRIAL SPIRAL MIXER LINE WB", "ELEVATOR 150T WB",
	"ELEVATOR 150T SB", "DIVEDER ROUNDER WB", "DIVEDER ROUNDER SB",
	"INTERMEDIATE PROOFER WB", "INTERMEDIATE PROOFER SB",
	"FIRST FERMENTASI", "FINAL FERMENTASI", "OVEN 1 LINE WB",
	"OVEN 2 LINE WB", "OVEN 3 LINE SB", "OVEN 4 LINE SB",
	"SANDWICH YIREN", "MESIN FUJI", "OMORI",
	"CHECK WEIGHER ISHIDA LINE SB", "CHECK WEIGHER ANRITSU LINE WB",
	"KWIK LOCK", "BREAD SLICER", "COUNTER MACHINE WB",
	"COUNTER MACHINE SB", "PU BELT CONVEYOR", "MAKEUP LINE WB",
	"KWIKLOK 2", "MARKEM IMAJE INK-JET PRINTER", "METAL DETECTOR LOCK",
	"MODULAR BELT CONVEYOR", "MAKEUP LINE SB", "CODING MACHINE",
	"CHAIN CONVEYOR WITH PUSHER", "MIXER CREAM", "ROBOT COUPE",
	"FLOUR SHIFTER TYPE WITH TROLLEY MESH", "PRESSING MOULDER LINE WB",
	"PRESSING MOULDER LINE SB", "UTILITIES GAS",
}

func validMasterLine(s string) bool {
	for _, v := range masterLines {
		if s == v {
			return true
		}
	}
	return false
}
func validMasterMachine(s string) bool {
	for _, v := range masterMachines {
		if s == v {
			return true
		}
	}
	return false
}

// validateLineMachine: Line wajib dipilih dari master (termasuk No Line).
// Mesin wajib untuk Pengambilan & Pemakaian; untuk Permintaan Baru boleh
// kosong, tetapi bila diisi wajib dari master.
func validateLineMachine(line, machine string, machineRequired bool) string {
	if !validMasterLine(line) {
		return "line wajib dipilih dari daftar: WB, SB, Utility, Building, atau No Line"
	}
	if machine == "" {
		if machineRequired {
			return "mesin wajib dipilih dari daftar mesin"
		}
		return ""
	}
	if !validMasterMachine(machine) {
		return "mesin wajib dipilih dari daftar mesin, tidak bisa diketik bebas"
	}
	return ""
}

// lineLabelGo: tampilan line tanpa prefiks "Line " ganda. Nilai master
// tampil apa adanya (WB, bukan Line WB); data lama "Line WB" dinormalkan
// tampilannya saja, data lama lain (mis. Line 2) tampil apa adanya.
func lineLabelGo(s string) string {
	t := strings.TrimSpace(s)
	for _, v := range masterLines {
		if strings.EqualFold(t, v) || strings.EqualFold(t, "Line "+v) {
			return v
		}
	}
	return t
}

// ---- v1.17.0 Web Push stdlib-only (RFC 8030/8291/8292) ----
// Tanpa dependensi: VAPID ES256 (JWT raw r||s), enkripsi aes128gcm
// (crypto/ecdh + HKDF manual HMAC-SHA256). Kunci privat VAPID di file
// terpisah 0600 di samping data (env ESS_VAPID_FILE), TIDAK di Store dan
// TIDAK ikut /api/backup. Langganan per akun/perangkat di Store (aditif).
type PushSub struct {
	Username  string `json:"username"`
	Endpoint  string `json:"endpoint"`
	P256dh    string `json:"p256dh"`
	Auth      string `json:"auth"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
type PushSent struct {
	Key string `json:"key"` // kind|ref|YYYY-MM-DD
	At  string `json:"at"`
}
type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
	Kind  string `json:"kind,omitempty"`
	Ref   string `json:"ref,omitempty"`
}

var (
	vapidPriv    *ecdsa.PrivateKey
	vapidPub     []byte // 65 byte titik tak terkompresi
	vapidSubject = "https://ess.alfanza.my.id"
	pushClient   = &http.Client{Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // jangan ikuti redirect keluar allowlist
		}}
)

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
func b64urlDecode(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.URLEncoding.DecodeString(s)
}

// initVapid: muat atau buat sekali kunci VAPID. Gagal = push nonaktif,
// aplikasi tetap jalan (reliability), penyebab tercatat di log tanpa kunci.
func initVapid() {
	if sub := strings.TrimSpace(os.Getenv("ESS_VAPID_SUBJECT")); sub != "" &&
		(strings.HasPrefix(sub, "mailto:") || strings.HasPrefix(sub, "https://")) {
		vapidSubject = sub
	}
	path := strings.TrimSpace(os.Getenv("ESS_VAPID_FILE"))
	if path == "" {
		path = filepath.Join(filepath.Dir(dataPath), "ess-vapid.json")
	}
	type vapidFile struct {
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
		CreatedAt  string `json:"created_at"`
	}
	if b, err := os.ReadFile(path); err == nil {
		var vf vapidFile
		raw, derr := func() ([]byte, error) {
			if json.Unmarshal(b, &vf) != nil {
				return nil, fmt.Errorf("json tidak valid")
			}
			return b64urlDecode(vf.PrivateKey)
		}()
		if derr != nil || len(raw) != 32 {
			log.Printf("ESS push: file VAPID %s tidak valid, push nonaktif (file tidak ditimpa)", path)
			return
		}
		d := new(big.Int).SetBytes(raw)
		if d.Sign() <= 0 || d.Cmp(elliptic.P256().Params().N) >= 0 {
			log.Printf("ESS push: kunci VAPID di luar rentang, push nonaktif")
			return
		}
		priv := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: elliptic.P256()}, D: d}
		priv.PublicKey.X, priv.PublicKey.Y = elliptic.P256().ScalarBaseMult(raw)
		vapidPriv = priv
		vapidPub = elliptic.Marshal(elliptic.P256(), priv.PublicKey.X, priv.PublicKey.Y)
		os.Chmod(path, 0600)
		return
	} else if !os.IsNotExist(err) {
		log.Printf("ESS push: file VAPID tidak bisa dibaca (%v), push nonaktif", err)
		return
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Printf("ESS push: gagal membuat kunci VAPID (%v), push nonaktif", err)
		return
	}
	raw := make([]byte, 32)
	priv.D.FillBytes(raw)
	pub := elliptic.Marshal(elliptic.P256(), priv.PublicKey.X, priv.PublicKey.Y)
	b, _ := json.MarshalIndent(vapidFile{b64url(raw), b64url(pub), nowWITA()}, "", "  ")
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Printf("ESS push: gagal menulis file VAPID (%v), push nonaktif", err)
		return
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		log.Printf("ESS push: gagal menulis file VAPID (%v), push nonaktif", err)
		return
	}
	if err := f.Sync(); err != nil {
		f.Close()
		log.Printf("ESS push: gagal sync file VAPID (%v), push nonaktif", err)
		return
	}
	f.Close()
	if err := os.Rename(tmp, path); err != nil {
		log.Printf("ESS push: gagal memasang file VAPID (%v), push nonaktif", err)
		return
	}
	os.Chmod(path, 0600)
	vapidPriv, vapidPub = priv, pub
	log.Printf("ESS push: kunci VAPID baru dibuat di %s (0600)", path)
}

// validPushEndpoint: hanya layanan push resmi (anti-SSRF). Pengecualian
// loopback hanya bila operator menyalakan ESS_PUSH_TEST_ENDPOINT=1
// (staging); produksi tidak menyalakannya.
func validPushEndpoint(ep string) bool {
	if len(ep) == 0 || len(ep) > 4096 {
		return false
	}
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if os.Getenv("ESS_PUSH_TEST_ENDPOINT") == "1" &&
		(host == "127.0.0.1" || host == "localhost") &&
		(u.Scheme == "http" || u.Scheme == "https") {
		return true
	}
	if u.Scheme != "https" {
		return false
	}
	if port := u.Port(); port != "" && port != "443" {
		return false
	}
	switch {
	case host == "fcm.googleapis.com":
		return true
	case host == "updates.push.services.mozilla.com":
		return true
	case strings.HasSuffix(host, ".push.apple.com"):
		return true
	case strings.HasSuffix(host, ".notify.windows.com"):
		return true
	}
	return false
}

func validP256dh(s string) ([]byte, bool) {
	b, err := b64urlDecode(s)
	if err != nil || len(b) != 65 || b[0] != 0x04 {
		return nil, false
	}
	x := new(big.Int).SetBytes(b[1:33])
	y := new(big.Int).SetBytes(b[33:65])
	if !elliptic.P256().IsOnCurve(x, y) {
		return nil, false
	}
	return b, true
}

func validatePushSub(sub PushSub) string {
	if !validPushEndpoint(sub.Endpoint) {
		return "endpoint notifikasi tidak dikenal, aktifkan ulang dari browser ini"
	}
	if _, ok := validP256dh(sub.P256dh); !ok {
		return "kunci perangkat tidak valid, aktifkan ulang notifikasi"
	}
	auth, err := b64urlDecode(sub.Auth)
	if err != nil || len(auth) != 16 {
		return "kunci autentikasi perangkat tidak valid, aktifkan ulang notifikasi"
	}
	return ""
}

func hkdfExtract(salt, ikm []byte) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write(ikm)
	return mac.Sum(nil)
}
func hkdfExpand(prk, info []byte, length int) []byte {
	var out, t []byte
	for i := byte(1); len(out) < length; i++ {
		mac := hmac.New(sha256.New, prk)
		mac.Write(t)
		mac.Write(info)
		mac.Write([]byte{i})
		t = mac.Sum(nil)
		out = append(out, t...)
	}
	return out[:length]
}

// encryptPushPayload: aes128gcm RFC 8291. Parameter ephemeral+salt
// eksplisit agar unit test known-answer vector RFC bisa deterministik.
func encryptPushPayload(plaintext, uaPub, authSecret []byte, ephPriv *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(plaintext) > 3993 {
		return nil, fmt.Errorf("payload push terlalu besar")
	}
	if len(salt) != 16 || len(authSecret) != 16 {
		return nil, fmt.Errorf("salt/auth push tidak valid")
	}
	uaKey, err := ecdh.P256().NewPublicKey(uaPub)
	if err != nil {
		return nil, err
	}
	shared, err := ephPriv.ECDH(uaKey)
	if err != nil {
		return nil, err
	}
	asPub := ephPriv.PublicKey().Bytes()
	prkKey := hkdfExtract(authSecret, shared)
	keyInfo := append([]byte("WebPush: info\x00"), uaPub...)
	keyInfo = append(keyInfo, asPub...)
	ikm := hkdfExpand(prkKey, keyInfo, 32)
	prk := hkdfExtract(salt, ikm)
	cek := hkdfExpand(prk, []byte("Content-Encoding: aes128gcm\x00"), 16)
	nonce := hkdfExpand(prk, []byte("Content-Encoding: nonce\x00"), 12)
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	record := append(append([]byte{}, plaintext...), 0x02) // delimiter akhir
	ct := gcm.Seal(nil, nonce, record, nil)
	body := make([]byte, 0, 86+len(ct))
	body = append(body, salt...)
	var rs [4]byte
	binary.BigEndian.PutUint32(rs[:], 4096)
	body = append(body, rs[:]...)
	body = append(body, byte(len(asPub)))
	body = append(body, asPub...)
	body = append(body, ct...)
	return body, nil
}

func encryptPushRandom(plaintext, uaPub, authSecret []byte) ([]byte, error) {
	eph, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return encryptPushPayload(plaintext, uaPub, authSecret, eph, salt)
}

// vapidAuthHeader: JWT ES256, tanda tangan raw r||s (bukan ASN.1).
func vapidAuthHeader(endpoint string, now time.Time) (string, error) {
	if vapidPriv == nil {
		return "", fmt.Errorf("VAPID belum siap")
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	aud := u.Scheme + "://" + u.Host
	header, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	claims, _ := json.Marshal(map[string]any{
		"aud": aud, "exp": now.Add(12 * time.Hour).Unix(), "sub": vapidSubject,
	})
	signing := b64url(header) + "." + b64url(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, vapidPriv, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return "vapid t=" + signing + "." + b64url(sig) + ", k=" + b64url(vapidPub), nil
}

type pushStats struct{ Attempted, Sent, Failed, Pruned int }

func sendOnePush(sub PushSub, payload pushPayload) int {
	if vapidPriv == nil || !validPushEndpoint(sub.Endpoint) {
		return 0
	}
	uaPub, ok := validP256dh(sub.P256dh)
	if !ok {
		return 404 // kunci rusak = langganan mati, prune
	}
	authSecret, err := b64urlDecode(sub.Auth)
	if err != nil || len(authSecret) != 16 {
		return 404
	}
	plain, _ := json.Marshal(payload)
	body, err := encryptPushRandom(plain, uaPub, authSecret)
	if err != nil {
		return 0
	}
	req, err := http.NewRequest(http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return 0
	}
	authz, err := vapidAuthHeader(sub.Endpoint, time.Now())
	if err != nil {
		return 0
	}
	topic := sha256.Sum256([]byte(payload.Kind + "|" + payload.Ref))
	req.Header.Set("Authorization", authz)
	req.Header.Set("TTL", "86400")
	req.Header.Set("Urgency", "high")
	req.Header.Set("Topic", hex.EncodeToString(topic[:16]))
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := pushClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode
}

// deliverPush mengirim TANPA memegang mu; prune 404/410 di bawah mu.
func deliverPush(subs []PushSub, payload pushPayload) pushStats {
	stats := pushStats{Attempted: len(subs)}
	if len(subs) == 0 {
		return stats
	}
	type result struct {
		endpoint string
		status   int
	}
	results := make(chan result, len(subs))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for _, sub := range subs {
		wg.Add(1)
		go func(sub PushSub) {
			defer wg.Done()
			sem <- struct{}{}
			st := sendOnePush(sub, payload)
			<-sem
			results <- result{sub.Endpoint, st}
		}(sub)
	}
	wg.Wait()
	close(results)
	dead := map[string]bool{}
	for r := range results {
		switch {
		case r.status >= 200 && r.status < 300:
			stats.Sent++
		case r.status == 404 || r.status == 410:
			stats.Pruned++
			dead[r.endpoint] = true
		default:
			stats.Failed++
		}
	}
	if len(dead) > 0 {
		mu.Lock()
		kept := store.PushSubs[:0]
		for _, sub := range store.PushSubs {
			if !dead[sub.Endpoint] {
				kept = append(kept, sub)
			}
		}
		store.PushSubs = kept
		if err := save(); err != nil {
			log.Printf("ESS push: simpan hasil prune gagal: %v", err)
		}
		mu.Unlock()
	}
	return stats
}

// collectPushSubsLocked: pemanggil memegang mu. Hanya akun aktif.
func collectPushSubsLocked(roles map[string]bool, usernames map[string]bool, exclude string) []PushSub {
	active := map[string]string{}
	for _, a := range store.Users {
		if a.Active {
			active[a.Username] = a.Role
		}
	}
	out := []PushSub{}
	for _, sub := range store.PushSubs {
		role, ok := active[sub.Username]
		if !ok || sub.Username == exclude {
			continue
		}
		if roles != nil && !roles[role] {
			continue
		}
		if usernames != nil && !usernames[sub.Username] {
			continue
		}
		out = append(out, sub)
	}
	return out
}

func roleSet(roles ...string) map[string]bool {
	out := map[string]bool{}
	for _, r := range roles {
		out[r] = true
	}
	return out
}

// queuePushLocked: pemanggil memegang mu; kirim di goroutine tanpa lock.
func queuePushLocked(subs []PushSub, payload pushPayload) {
	if len(subs) == 0 || vapidPriv == nil {
		return
	}
	cp := append([]PushSub{}, subs...)
	go deliverPush(cp, payload)
}

// pushTickerOnce: utility kemarin kosong, kalibrasi lewat jadwal, stok
// kritis. Dedup sent-log kind+ref+tanggal: satu kali per hari per item.
// Item tanpa langganan tujuan tidak ditandai terkirim, agar perangkat
// yang baru mengaktifkan hari yang sama tetap bisa menerima.
func pushTickerOnce() {
	type job struct {
		subs    []PushSub
		payload pushPayload
	}
	jobs := []job{}
	mu.Lock()
	today := todayWITA()
	sent := map[string]bool{}
	for _, e := range store.PushSent {
		sent[e.Key] = true
	}
	changed := false
	// Anti-spam: utility per meter (maks 5), kalibrasi lewat jadwal dan
	// stok kritis diagregat satu notifikasi per jenis per hari. Dedup
	// tetap kind+ref+tanggal (ref agregat = "ringkasan").
	type agg struct {
		kind, title, goURL string
		roles              map[string]bool
		refs               []string
	}
	aggs := map[string]*agg{}
	aggOrder := []string{}
	addAgg := func(kind, title, goURL string, roles map[string]bool, ref string) {
		a, ok := aggs[kind]
		if !ok {
			a = &agg{kind: kind, title: title, goURL: goURL, roles: roles}
			aggs[kind] = a
			aggOrder = append(aggOrder, kind)
		}
		a.refs = append(a.refs, ref)
	}
	for _, item := range notificationItems(User{Email: "__ticker__", Role: "admin"}) {
		switch item.Kind {
		case "input_terlambat":
			key := item.Kind + "|" + item.Ref + "|" + today
			if sent[key] {
				continue
			}
			subs := collectPushSubsLocked(roleSet("operator", "shiftleader", "spv", "admin"), nil, "")
			if len(subs) == 0 {
				continue
			}
			store.PushSent = append(store.PushSent, PushSent{Key: key, At: nowWITA()})
			sent[key] = true
			changed = true
			jobs = append(jobs, job{subs, pushPayload{
				Title: item.Title, Body: item.Meta, URL: "/#" + item.Go,
				Tag: "ess-" + item.Kind + "-" + item.Ref, Kind: item.Kind, Ref: item.Ref,
			}})
		case "kalibrasi_terlambat":
			addAgg("kalibrasi_terlambat", "Kalibrasi lewat jadwal", "kalibrasi?filter=terlambat",
				roleSet("operator", "shiftleader", "spv", "sparepart", "admin"), item.Ref)
		case "stok_habis", "stok_menipis":
			goURL := "sparepart?filter=menipis"
			if item.Kind == "stok_habis" {
				goURL = "sparepart?filter=habis"
			}
			if a, ok := aggs["stok_kritis"]; ok && item.Kind == "stok_habis" {
				a.goURL = goURL
			}
			addAgg("stok_kritis", "Stok kritis", goURL, roleSet("sparepart", "admin"), item.Ref)
		}
	}
	for _, kind := range aggOrder {
		a := aggs[kind]
		key := a.kind + "|ringkasan|" + today
		if sent[key] {
			continue
		}
		subs := collectPushSubsLocked(a.roles, nil, "")
		if len(subs) == 0 {
			continue
		}
		store.PushSent = append(store.PushSent, PushSent{Key: key, At: nowWITA()})
		sent[key] = true
		changed = true
		shown := a.refs
		more := ""
		if len(shown) > 4 {
			more = fmt.Sprintf(", +%d lainnya", len(shown)-4)
			shown = shown[:4]
		}
		jobs = append(jobs, job{subs, pushPayload{
			Title: fmt.Sprintf("%s: %d item", a.title, len(a.refs)),
			Body:  strings.Join(shown, ", ") + more,
			URL:   "/#" + a.goURL, Tag: "ess-" + a.kind, Kind: a.kind, Ref: "ringkasan",
		}})
	}
	if changed {
		// Pangkas log >45 hari / maks 5000 entri.
		cutoff := time.Now().UTC().Add(8*time.Hour).AddDate(0, 0, -45).Format("2006-01-02")
		kept := store.PushSent[:0]
		for _, e := range store.PushSent {
			parts := strings.Split(e.Key, "|")
			if len(parts) == 3 && parts[2] >= cutoff {
				kept = append(kept, e)
			}
		}
		store.PushSent = kept
		if len(store.PushSent) > 5000 {
			store.PushSent = store.PushSent[len(store.PushSent)-5000:]
		}
		if err := save(); err != nil {
			log.Printf("ESS push: simpan sent-log gagal: %v", err)
		}
	}
	mu.Unlock()
	for _, j := range jobs {
		deliverPush(j.subs, j.payload)
	}
}

func pushTickerLoop() {
	interval := 300 * time.Second
	if v := strings.TrimSpace(os.Getenv("ESS_PUSH_TICK_SECONDS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 2 && n <= 3600 {
			interval = time.Duration(n) * time.Second
		}
	}
	first := interval
	if first > 30*time.Second {
		first = 30 * time.Second
	}
	time.Sleep(first)
	for {
		pushTickerOnce()
		time.Sleep(interval)
	}
}

// registerPush: endpoint master + push + export EG-001.
func registerPush(mux *http.ServeMux) {
	mux.HandleFunc("/api/master/line-mesin", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		writeJSON(w, 200, map[string]any{"lines": masterLines, "machines": masterMachines})
	})
	mux.HandleFunc("/api/push/key", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		if vapidPriv == nil {
			errJSON(w, 503, "notifikasi push belum siap di server")
			return
		}
		writeJSON(w, 200, map[string]string{"public_key": b64url(vapidPub)})
	})
	mux.HandleFunc("/api/push/status", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		mu.Lock()
		n := 0
		for _, sub := range store.PushSubs {
			if sub.Username == u.Email {
				n++
			}
		}
		mu.Unlock()
		writeJSON(w, 200, map[string]any{"ready": vapidPriv != nil, "devices": n})
	})
	mux.HandleFunc("/api/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		if vapidPriv == nil {
			errJSON(w, 503, "notifikasi push belum siap di server")
			return
		}
		var in struct {
			Endpoint string `json:"endpoint"`
			P256dh   string `json:"p256dh"`
			Auth     string `json:"auth"`
			Keys     struct {
				P256dh string `json:"p256dh"`
				Auth   string `json:"auth"`
			} `json:"keys"`
		}
		if !decode(w, r, &in) {
			return
		}
		sub := PushSub{Username: u.Email, Endpoint: strings.TrimSpace(in.Endpoint),
			P256dh: in.Keys.P256dh, Auth: in.Keys.Auth}
		if sub.P256dh == "" {
			sub.P256dh = in.P256dh
		}
		if sub.Auth == "" {
			sub.Auth = in.Auth
		}
		if msg := validatePushSub(sub); msg != "" {
			errJSON(w, 400, msg)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		snap := snapshot()
		now := nowWITA()
		found := false
		kept := store.PushSubs[:0]
		for _, old := range store.PushSubs {
			if old.Endpoint == sub.Endpoint {
				if old.Username == u.Email {
					sub.CreatedAt = old.CreatedAt
					found = true
				}
				continue // endpoint sama: milik akun terakhir yang login
			}
			kept = append(kept, old)
		}
		store.PushSubs = kept
		if sub.CreatedAt == "" {
			sub.CreatedAt = now
		}
		sub.UpdatedAt = now
		store.PushSubs = append(store.PushSubs, sub)
		// Maks 10 perangkat per akun, buang yang paling lama.
		for {
			count, oldest := 0, -1
			for i, old := range store.PushSubs {
				if old.Username == u.Email {
					count++
					if oldest < 0 {
						oldest = i
					}
				}
			}
			if count <= 10 || oldest < 0 {
				break
			}
			store.PushSubs = append(store.PushSubs[:oldest], store.PushSubs[oldest+1:]...)
		}
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"status": "ok", "updated": found})
	})
	mux.HandleFunc("/api/push/unsubscribe", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		var in struct {
			Endpoint string `json:"endpoint"`
		}
		if !decode(w, r, &in) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		snap := snapshot()
		removed := 0
		kept := store.PushSubs[:0]
		for _, old := range store.PushSubs {
			if old.Username == u.Email && old.Endpoint == strings.TrimSpace(in.Endpoint) {
				removed++
				continue
			}
			kept = append(kept, old)
		}
		store.PushSubs = kept
		if removed > 0 && !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"status": "ok", "removed": removed})
	})
	mux.HandleFunc("/api/push/test", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		if vapidPriv == nil {
			errJSON(w, 503, "notifikasi push belum siap di server")
			return
		}
		mu.Lock()
		subs := collectPushSubsLocked(nil, map[string]bool{u.Email: true}, "")
		mu.Unlock()
		if len(subs) == 0 {
			errJSON(w, 409, "belum ada perangkat terdaftar untuk akun ini, aktifkan notifikasi dulu")
			return
		}
		stats := deliverPush(subs, pushPayload{
			Title: "Uji notifikasi ESS",
			Body:  "Notifikasi push aktif untuk akun " + u.Name + ".",
			URL:   "/#beranda", Tag: "ess-uji", Kind: "uji", Ref: u.Email,
		})
		writeJSON(w, 200, map[string]any{"attempted": stats.Attempted,
			"sent": stats.Sent, "failed": stats.Failed, "pruned": stats.Pruned})
	})
	mux.HandleFunc("/api/push/diag", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok {
			return
		}
		var in struct {
			Name    string `json:"name"`
			Message string `json:"message"`
		}
		if !decode(w, r, &in) {
			return
		}
		name := strings.TrimSpace(in.Name)
		if len(name) > 60 {
			name = name[:60]
		}
		msg := strings.TrimSpace(in.Message)
		if len(msg) > 300 {
			msg = msg[:300]
		}
		log.Printf("ESS push diag: akun=%s error=%s pesan=%q", u.Email, name, msg)
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/export/eg001", eg001Handler)
	mux.HandleFunc("/api/export/gas", gasReportHandler)
	mux.HandleFunc("/api/gas/line-change", gasLineChangeHandler)
	mux.HandleFunc("/api/utility/point", utilityPointHandler)
}



// ---- v1.23.0 titik utility tambahan (owner 16 Des 2026) ----
// Cuci Krat (submeter PDAM, biaya dihitung tapi TIDAK masuk total
// utility agar tidak dobel dengan PDAM global), KWH/KVAR gardu
// (monitoring, biaya tetap WBP+LWBP), WWTP. Record terpisah dari
// Reading agar rumus biaya lama tidak berubah.
type UtilityPointRecord struct {
	ID         int      `json:"id"`
	Date       string   `json:"date"`
	Point      string   `json:"point"` // cuci-krat|kwh|kvar|wwtp
	MeterStart *float64 `json:"meter_awal,omitempty"`
	MeterEnd   *float64 `json:"meter_akhir,omitempty"`
	Used       *float64 `json:"used,omitempty"`
	Cost       *float64 `json:"cost,omitempty"`
	FlowRate   *float64 `json:"flowrate_m3_day,omitempty"`
	Visual     *int     `json:"visual,omitempty"`
	PH         *float64 `json:"ph,omitempty"`
	SkimBags   *float64 `json:"skim_kantung,omitempty"`
	SludgeBags *float64 `json:"lumpur_kantung,omitempty"`
	Note       string   `json:"keterangan,omitempty"`
	OpName     string   `json:"operator"`
	CreatedBy  string   `json:"created_by"`
	CreatedAt  string   `json:"created_at"`
	CorrectedBy string  `json:"corrected_by,omitempty"`
	CorrectedAt string  `json:"corrected_at,omitempty"`
	CorrectionReason string `json:"correction_reason,omitempty"`
	Reason     string   `json:"reason,omitempty"` // alasan edit, tidak disimpan mentah
}

func utilityPointHandler(w http.ResponseWriter, r *http.Request) {
	u, ok := auth(w, r)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "GET" {
		writeJSON(w, 200, store.UtilityPoints)
		return
	}
	if r.Method != "POST" {
		errJSON(w, 405, "method tidak didukung")
		return
	}
	if !requireRole(w, u, "admin", "administrator", "operator", "spv", "shiftleader") {
		return
	}
	var in UtilityPointRecord
	if !decode(w, r, &in) {
		return
	}
	if msg := checkDate(in.Date); msg != "" {
		errJSON(w, 400, msg)
		return
	}
	if in.Point != "cuci-krat" && in.Point != "kwh" && in.Point != "kvar" && in.Point != "wwtp" {
		errJSON(w, 400, "titik utility tidak dikenal")
		return
	}
	if msg := utilityEditDenied(u, in.Date); msg != "" {
		errJSON(w, 403, msg)
		return
	}
	editIdx := -1
	for i, x := range store.UtilityPoints {
		if x.Date == in.Date && x.Point == in.Point {
			if in.ID > 0 && x.ID == in.ID {
				editIdx = i
				continue
			}
			errJSON(w, 409, "titik ini sudah tercatat pada tanggal itu, edit lewat tombol Edit")
			return
		}
	}
	if in.ID > 0 && editIdx < 0 {
		errJSON(w, 404, "data titik utility tidak ditemukan")
		return
	}
	if editIdx >= 0 && len(strings.TrimSpace(in.Reason)) < 5 {
		errJSON(w, 400, "alasan edit wajib diisi, minimal 5 karakter")
		return
	}
	if in.MeterStart == nil || in.MeterEnd == nil || !finite(*in.MeterStart) || !finite(*in.MeterEnd) || *in.MeterEnd < *in.MeterStart {
		errJSON(w, 400, "meter awal/akhir tidak valid, akhir tidak boleh lebih kecil dari awal")
		return
	}
	if in.Visual != nil && (*in.Visual < 1 || *in.Visual > 3) {
		errJSON(w, 400, "visual harus 1, 2, atau 3")
		return
	}
	if in.PH != nil && (!finite(*in.PH) || *in.PH < 0 || *in.PH > 14) {
		errJSON(w, 400, "pH tidak valid")
		return
	}
	used := round(*in.MeterEnd - *in.MeterStart)
	in.Used = &used
	if in.Point == "cuci-krat" {
		cost := round(used * 20000) // tarif PDAM Rp20.000/m3
		in.Cost = &cost
	}
	if in.Point == "wwtp" && in.FlowRate == nil {
		fr := used
		in.FlowRate = &fr
	}
	snap := snapshot()
	if editIdx >= 0 {
		before := store.UtilityPoints[editIdx]
		in.ID = before.ID
		in.OpName = before.OpName
		in.CreatedBy = before.CreatedBy
		in.CreatedAt = before.CreatedAt
		in.CorrectedBy = u.Email
		in.CorrectedAt = nowWITA()
		in.CorrectionReason = strings.TrimSpace(in.Reason)
		in.Reason = ""
		store.UtilityPoints[editIdx] = in
		audit(u.Email, "edit_titik_utility", fmt.Sprintf("utility_point:%d", in.ID), in.CorrectionReason, before, in)
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, in)
		return
	}
	in.ID = store.NextID
	store.NextID++
	in.OpName = u.Name
	in.CreatedBy = u.Email
	in.CreatedAt = time.Now().In(witaLoc).Format(time.RFC3339)
	in.Reason = ""
	store.UtilityPoints = append(store.UtilityPoints, in)
	audit(u.Email, "input_titik_utility", fmt.Sprintf("utility_point:%d", in.ID), in.Point, nil, in)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 201, in)
}

// ---- v1.22.0 Ganti Line Gas (owner 16 Des 2026) ----
// Catat meteran saat ganti line (waktu random, dari quick action).
// Segmen = ganti ke ganti berikutnya; diolah lawan POC Production
// Output. Fase belajar 3 bulan: kumpul data, status Terkumpul, belum
// vonis; baseline median terbentuk setelah cukup data.
var witaLoc = time.FixedZone("WITA", 8*3600)

type GasLineChange struct {
	ID           int      `json:"id"`
	At           string   `json:"at"`
	FromLine     string   `json:"from_line"`
	ToLine       string   `json:"to_line"`
	Meter        float64  `json:"meter_m3"`
	Pressure     *float64 `json:"pressure_bar,omitempty"`
	TubeChecks   []string `json:"tabung_cek,omitempty"` // 10: ok|x|-
	Note         string   `json:"note,omitempty"`
	Photo        string   `json:"photo,omitempty"` // data URL jpeg terkompresi client
	PhotoHash    string   `json:"photo_hash,omitempty"`
	OpName       string   `json:"op_name"`
	CreatedBy    string   `json:"created_by"`
	CreatedAt    string   `json:"created_at"`
	CorrectionOf int      `json:"correction_of,omitempty"`
	PrevHash     string   `json:"prev_hash,omitempty"`
	Hash         string   `json:"hash"`
}

func gasChangeHash(c GasLineChange) string {
	pres := ""
	if c.Pressure != nil {
		pres = fmt.Sprintf("%.4f", *c.Pressure)
	}
	raw := strings.Join([]string{c.PrevHash, c.At, c.FromLine, c.ToLine,
		fmt.Sprintf("%.4f", c.Meter), pres, strings.Join(c.TubeChecks, ","),
		c.Note, c.PhotoHash, c.OpName, c.CreatedBy, c.CreatedAt, strconv.Itoa(c.CorrectionOf)}, "|")
	sum := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", sum)
}

func pocProrata(from, to time.Time) float64 {
	total := 0.0
	for _, p := range store.POCs {
		day, err := time.ParseInLocation("2006-01-02", p.Date, witaLoc)
		if err != nil {
			continue
		}
		start := from
		if day.After(start) {
			start = day
		}
		end := to
		if day.AddDate(0, 0, 1).Before(end) {
			end = day.AddDate(0, 0, 1)
		}
		if end.After(start) {
			total += float64(p.PCS) * end.Sub(start).Hours() / 24
		}
	}
	return total
}

type gasSegment struct {
	Line          string   `json:"line"`
	FromAt        string   `json:"from_at"`
	ToAt          string   `json:"to_at,omitempty"`
	Open          bool     `json:"open"`
	DurationHours float64  `json:"duration_hours"`
	MeterStart    float64  `json:"meter_start"`
	MeterEnd      *float64 `json:"meter_end,omitempty"`
	DeltaM3       *float64 `json:"delta_m3,omitempty"`
	Kg            *float64 `json:"kg,omitempty"`
	PocEst        float64  `json:"poc_estimasi"`
	KgPer1000     *float64 `json:"kg_per_1000pcs,omitempty"`
	PressureStart *float64 `json:"pressure_awal,omitempty"`
	PressureEnd   *float64 `json:"pressure_akhir,omitempty"`
	Flag          string   `json:"flag"` // terkumpul | normal | indikasi boros | indikasi anomali
	FlagNote      string   `json:"flag_note,omitempty"`
}

func gasEffectiveRecords() []GasLineChange {
	byID := map[int]GasLineChange{}
	var order []int
	for _, c := range store.GasLineChanges {
		if c.CorrectionOf > 0 {
			byID[c.CorrectionOf] = c
		} else {
			byID[c.ID] = c
			order = append(order, c.ID)
		}
	}
	var recs []GasLineChange
	for _, id := range order {
		recs = append(recs, byID[id])
	}
	sort.Slice(recs, func(i, j int) bool { return recs[i].At < recs[j].At })
	return recs
}

// gasLearning: fase belajar 3 bulan sejak record pertama.
func gasLearning(recs []GasLineChange, closed int) map[string]any {
	if len(recs) == 0 {
		return map[string]any{"active": true, "months": 3, "segments": 0, "closed": 0}
	}
	first, _ := time.Parse(time.RFC3339, recs[0].At)
	until := first.AddDate(0, 3, 0)
	now := time.Now().In(witaLoc)
	month := 1
	for m := 1; m <= 3; m++ {
		if now.After(first.AddDate(0, m, 0)) {
			month = m + 1
		}
	}
	if month > 3 {
		month = 3
	}
	active := now.Before(until) || closed < 8
	return map[string]any{"active": active, "months": 3, "month": month,
		"start": recs[0].At, "until": until.Format(time.RFC3339),
		"segments": len(recs), "closed": closed}
}

func gasSegments() ([]gasSegment, map[string]any) {
	recs := gasEffectiveRecords()
	var segs []gasSegment
	var ratios []float64
	closed := 0
	for i, c := range recs {
		from, err := time.Parse(time.RFC3339, c.At)
		if err != nil {
			continue
		}
		seg := gasSegment{Line: c.ToLine, FromAt: c.At, MeterStart: c.Meter, PressureStart: c.Pressure, Flag: "terkumpul"}
		var to time.Time
		if i+1 < len(recs) {
			to, _ = time.Parse(time.RFC3339, recs[i+1].At)
			seg.ToAt = recs[i+1].At
			end := recs[i+1].Meter
			seg.MeterEnd = &end
			seg.PressureEnd = recs[i+1].Pressure
			closed++
		} else {
			to = time.Now().In(witaLoc)
			seg.Open = true
			var lastEnd *float64
			var lastDate string
			for _, r := range store.Readings {
				if r.MeterID == 2 && r.MeterEnd != nil && r.Date >= lastDate {
					v := *r.MeterEnd
					lastEnd, lastDate = &v, r.Date
				}
			}
			if lastEnd != nil && *lastEnd >= c.Meter {
				seg.MeterEnd = lastEnd
			}
		}
		seg.DurationHours = math.Round(to.Sub(from).Hours()*10) / 10
		seg.PocEst = round(pocProrata(from, to))
		if seg.MeterEnd != nil {
			delta := round(*seg.MeterEnd - c.Meter)
			seg.DeltaM3 = &delta
			f2, _ := gasFactor2On(c.At[:10])
			kg := round(delta * gasFactor1 * f2)
			seg.Kg = &kg
			if seg.PocEst > 0 && delta >= 0 {
				ratio := math.Round(kg/seg.PocEst*1000*100) / 100
				seg.KgPer1000 = &ratio
				if !seg.Open {
					ratios = append(ratios, ratio)
				}
			}
		}
		segs = append(segs, seg)
	}
	learn := gasLearning(recs, closed)
	if learn["active"].(bool) {
		return segs, learn
	}
	med := 0.0
	if len(ratios) > 0 {
		sorted := append([]float64{}, ratios...)
		sort.Float64s(sorted)
		med = sorted[len(sorted)/2]
	}
	for i := range segs {
		seg := &segs[i]
		if seg.KgPer1000 == nil || med <= 0 {
			continue
		}
		ratio := *seg.KgPer1000
		presDrop := 0.0
		if seg.PressureStart != nil && seg.PressureEnd != nil {
			presDrop = *seg.PressureStart - *seg.PressureEnd
		}
		switch {
		case ratio > med*1.5 || (ratio > med*1.3 && presDrop >= 1.5):
			seg.Flag = "indikasi anomali"
			seg.FlagNote = fmt.Sprintf("kg/1.000 pcs %.0f%% di atas baseline (%.2f). Perlu klarifikasi, bukan kesimpulan.", (ratio/med-1)*100, med)
		case ratio > med*1.3:
			seg.Flag = "indikasi boros"
			seg.FlagNote = fmt.Sprintf("kg/1.000 pcs %.0f%% di atas baseline (%.2f).", (ratio/med-1)*100, med)
		default:
			seg.Flag = "normal"
			seg.FlagNote = fmt.Sprintf("Baseline %.2f kg/1.000 pcs.", med)
		}
	}
	return segs, learn
}

func gasLineChangeHandler(w http.ResponseWriter, r *http.Request) {
	u, ok := auth(w, r)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "GET" {
		segs, learn := gasSegments()
		writeJSON(w, 200, map[string]any{"records": store.GasLineChanges, "segments": segs, "learning": learn})
		return
	}
	if r.Method != "POST" {
		errJSON(w, 405, "method tidak didukung")
		return
	}
	if !requireRole(w, u, "admin", "administrator", "operator", "spv", "shiftleader") {
		return
	}
	var in struct {
		At           string   `json:"at"`
		FromLine     string   `json:"from_line"`
		ToLine       string   `json:"to_line"`
		Meter        float64  `json:"meter_m3"`
		Pressure     *float64 `json:"pressure_bar"`
		TubeChecks   []string `json:"tabung_cek"`
		Note         string   `json:"note"`
		Photo        string   `json:"photo"`
		CorrectionOf int      `json:"correction_of"`
	}
	if !decode(w, r, &in) {
		return
	}
	if (in.FromLine != "A" && in.FromLine != "B") || (in.ToLine != "A" && in.ToLine != "B") || in.FromLine == in.ToLine {
		errJSON(w, 400, "line asal dan tujuan harus A ke B atau B ke A")
		return
	}
	if !finite(in.Meter) || in.Meter < 0 {
		errJSON(w, 400, "meter gas tidak valid")
		return
	}
	if in.Pressure != nil && (!finite(*in.Pressure) || *in.Pressure < 0 || *in.Pressure > 100) {
		errJSON(w, 400, "pressure tidak valid")
		return
	}
	if len(in.TubeChecks) != 0 && len(in.TubeChecks) != 10 {
		errJSON(w, 400, "centang tabung harus 10")
		return
	}
	for _, t := range in.TubeChecks {
		if t != "ok" && t != "x" && t != "-" {
			errJSON(w, 400, "kondisi tabung tidak valid")
			return
		}
	}
	at := strings.TrimSpace(in.At)
	if at == "" {
		at = time.Now().In(witaLoc).Format(time.RFC3339)
	} else if t, err := time.ParseInLocation("2006-01-02T15:04", at, witaLoc); err == nil {
		at = t.Format(time.RFC3339)
	} else if _, err := time.Parse(time.RFC3339, at); err != nil {
		errJSON(w, 400, "waktu pergantian tidak valid")
		return
	}
	if in.CorrectionOf > 0 {
		found := false
		for _, c := range store.GasLineChanges {
			if c.ID == in.CorrectionOf {
				found = true
			}
		}
		if !found {
			errJSON(w, 404, "record yang dikoreksi tidak ditemukan")
			return
		}
		if len(strings.TrimSpace(in.Note)) < 5 {
			errJSON(w, 400, "koreksi wajib alasan di catatan, minimal 5 karakter")
			return
		}
	}
	photo := strings.TrimSpace(in.Photo)
	photoHash := ""
	if photo != "" {
		if len(photo) > 3000000 || !(strings.HasPrefix(photo, "data:image/jpeg;base64,") || strings.HasPrefix(photo, "data:image/png;base64,")) {
			errJSON(w, 400, "foto tidak valid atau terlalu besar")
			return
		}
		sum := sha256.Sum256([]byte(photo))
		photoHash = fmt.Sprintf("%x", sum)
	}
	snap := snapshot()
	c := GasLineChange{ID: store.NextID, At: at, FromLine: in.FromLine, ToLine: in.ToLine, Photo: photo, PhotoHash: photoHash,
		Meter: round(in.Meter), Pressure: in.Pressure, TubeChecks: in.TubeChecks,
		Note: strings.TrimSpace(in.Note), OpName: u.Name, CreatedBy: u.Email,
		CreatedAt: time.Now().In(witaLoc).Format(time.RFC3339), CorrectionOf: in.CorrectionOf}
	store.NextID++
	if n := len(store.GasLineChanges); n > 0 {
		c.PrevHash = store.GasLineChanges[n-1].Hash
	}
	c.Hash = gasChangeHash(c)
	store.GasLineChanges = append(store.GasLineChanges, c)
	auditC := c
	auditC.Photo = ""
	audit(u.Email, "ganti_line_gas", fmt.Sprintf("gas_line_change:%d", c.ID), c.Note, nil, auditC)
	if !persistOrRollback(w, snap) {
		return
	}
	segs, learn := gasSegments()
	writeJSON(w, 201, map[string]any{"record": c, "segments": segs, "learning": learn})
}

// ---- v1.20.0 encoder QR stdlib (byte mode, EC M, versi 1-6) ----
// Tabel per versi (indeks 0 tidak dipakai) untuk EC level M.
// Sumber nilai: tabel kapasitas QR Code (ISO/IEC 18004); diverifikasi
// silang lewat kapasitas byte M yang dikenal: 14, 26, 42, 62, 84, 106.
var (
	qrTotalCodewords = []int{0, 26, 44, 70, 100, 134, 172}
	qrECPerBlockM    = []int{0, 10, 16, 26, 18, 24, 16}
	qrNumBlocksM     = []int{0, 1, 1, 1, 2, 2, 4}
	qrAlignCenters   = [][]int{
		nil,
		nil,
		{6, 18},
		{6, 22},
		{6, 26},
		{6, 30},
		{6, 34},
	}
)

const qrMaxVersion = 6

// qrDataCodewords mengembalikan jumlah codeword data pada versi tertentu.
func qrDataCodewords(version int) int {
	return qrTotalCodewords[version] - qrECPerBlockM[version]*qrNumBlocksM[version]
}

// qrMatrix mengodekan payload menjadi matriks modul QR Code.
// Hasil berukuran (4*versi+17) x (4*versi+17), true berarti modul gelap,
// tanpa quiet zone di sekelilingnya.
func qrMatrix(payload string) ([][]bool, error) {
	data := []byte(payload)

	// Pilih versi terkecil yang muat: mode 4 bit + panjang 8 bit
	// (byte mode versi 1-9) + data 8 bit per byte.
	version := 0
	for v := 1; v <= qrMaxVersion; v++ {
		if 4+8+8*len(data) <= qrDataCodewords(v)*8 {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, fmt.Errorf("payload %d byte melebihi kapasitas QR versi %d level M (maksimum %d byte)",
			len(data), qrMaxVersion, (qrDataCodewords(qrMaxVersion)*8-12)/8)
	}

	codewords := qrInterleavedCodewords(qrDataBytes(data, version), version)
	return qrDrawMatrix(codewords, version), nil
}

// qrPNG mengodekan payload menjadi berkas PNG hitam-putih.
// skala adalah jumlah piksel per modul; nilai <= 0 memakai 8.
// Quiet zone selebar 4 modul ditambahkan di semua sisi.
func qrPNG(payload string, skala int) ([]byte, error) {
	matrix, err := qrMatrix(payload)
	if err != nil {
		return nil, err
	}
	if skala <= 0 {
		skala = 8
	}
	const quiet = 4
	size := len(matrix)
	dim := (size + 2*quiet) * skala
	img := image.NewGray(image.Rect(0, 0, dim, dim))
	white := color.Gray{Y: 0xFF}
	black := color.Gray{Y: 0x00}
	for y := 0; y < dim; y++ {
		for x := 0; x < dim; x++ {
			img.SetGray(x, y, white)
		}
	}
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			if !matrix[row][col] {
				continue
			}
			x0 := (col + quiet) * skala
			y0 := (row + quiet) * skala
			for y := y0; y < y0+skala; y++ {
				for x := x0; x < x0+skala; x++ {
					img.SetGray(x, y, black)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode PNG: %w", err)
	}
	return buf.Bytes(), nil
}

// qrDataBytes membangun codeword data: mode byte (0100), panjang 8 bit,
// byte payload, terminator, padding ke batas byte, lalu byte pengisi
// bergantian 0xEC dan 0x11 sampai kapasitas data penuh.
func qrDataBytes(data []byte, version int) []byte {
	capacityBits := qrDataCodewords(version) * 8
	var bits []bool
	appendBits := func(value, length int) {
		for i := length - 1; i >= 0; i-- {
			bits = append(bits, (value>>uint(i))&1 == 1)
		}
	}
	appendBits(0b0100, 4) // indikator byte mode
	appendBits(len(data), 8)
	for _, b := range data {
		appendBits(int(b), 8)
	}
	// Terminator sampai 4 bit, lalu nol sampai batas byte.
	terminator := capacityBits - len(bits)
	if terminator > 4 {
		terminator = 4
	}
	appendBits(0, terminator)
	appendBits(0, (8-len(bits)%8)%8)
	// Byte pengisi.
	for pad := 0xEC; len(bits) < capacityBits; pad ^= 0xEC ^ 0x11 {
		appendBits(pad, 8)
	}
	out := make([]byte, len(bits)/8)
	for i, bit := range bits {
		if bit {
			out[i/8] |= 1 << uint(7-i%8)
		}
	}
	return out
}

// qrInterleavedCodewords membagi data ke blok-blok EC level M, menghitung
// Reed-Solomon per blok, lalu menginterleave codeword data dan EC.
func qrInterleavedCodewords(data []byte, version int) []byte {
	numBlocks := qrNumBlocksM[version]
	ecLen := qrECPerBlockM[version]
	total := qrTotalCodewords[version]
	shortBlockLen := total / numBlocks
	longBlocks := total % numBlocks
	shortDataLen := shortBlockLen - ecLen

	blocks := make([][]byte, numBlocks)
	dataLens := make([]int, numBlocks)
	divisor := qrRSDivisor(ecLen)
	offset := 0
	maxDataLen := 0
	for i := 0; i < numBlocks; i++ {
		dataLen := shortDataLen
		if i >= numBlocks-longBlocks {
			dataLen++
		}
		dataLens[i] = dataLen
		if dataLen > maxDataLen {
			maxDataLen = dataLen
		}
		block := make([]byte, dataLen, dataLen+ecLen)
		copy(block, data[offset:offset+dataLen])
		offset += dataLen
		blocks[i] = append(block, qrRSRemainder(block, divisor)...)
	}

	// Interleave dua fase: semua codeword data antarblok lebih dulu
	// (blok pendek berhenti satu posisi lebih awal), baru codeword EC.
	out := make([]byte, 0, total)
	for i := 0; i < maxDataLen; i++ {
		for j, block := range blocks {
			if i < dataLens[j] {
				out = append(out, block[i])
			}
		}
	}
	for i := 0; i < ecLen; i++ {
		for j, block := range blocks {
			out = append(out, block[dataLens[j]+i])
		}
	}
	return out
}

// --- Galois field GF(2^8) dengan polinomial primitif 0x11D ---

var qrGFExp [512]byte
var qrGFLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		qrGFExp[i] = byte(x)
		qrGFLog[byte(x)] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		qrGFExp[i] = qrGFExp[i-255]
	}
}

func qrGFMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return qrGFExp[int(qrGFLog[a])+int(qrGFLog[b])]
}

// qrRSDivisor membangun polinomial generator Reed-Solomon berderajat degree.
func qrRSDivisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < len(result); j++ {
			result[j] = qrGFMul(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = qrGFMul(root, 0x02)
	}
	return result
}

// qrRSRemainder menghitung sisa pembagian polinomial data oleh divisor.
func qrRSRemainder(data, divisor []byte) []byte {
	result := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i := range result {
			result[i] ^= qrGFMul(divisor[i], factor)
		}
	}
	return result
}

// --- Penggambaran matriks ---

type qrCanvas struct {
	size     int
	modules  [][]bool // [baris][kolom], true = gelap
	function [][]bool // modul fungsi (bukan data)
}

func (c *qrCanvas) set(col, row int, dark bool) {
	if col < 0 || col >= c.size || row < 0 || row >= c.size {
		return
	}
	c.modules[row][col] = dark
	c.function[row][col] = true
}

// qrDrawMatrix menggambar pola fungsi, menempatkan bit data, lalu memilih
// mask dengan skor penalti terendah menurut aturan evaluasi QR Code.
func qrDrawMatrix(codewords []byte, version int) [][]bool {
	size := version*4 + 17
	c := &qrCanvas{size: size}
	c.modules = make([][]bool, size)
	c.function = make([][]bool, size)
	for i := range c.modules {
		c.modules[i] = make([]bool, size)
		c.function[i] = make([]bool, size)
	}

	c.drawFunctionPatterns(version)
	c.placeData(codewords)

	bestMask := 0
	bestPenalty := -1
	var best [][]bool
	for mask := 0; mask < 8; mask++ {
		c.applyMask(mask)
		c.drawFormatBits(mask)
		penalty := c.penaltyScore()
		if bestPenalty < 0 || penalty < bestPenalty {
			bestPenalty = penalty
			bestMask = mask
			best = c.snapshot()
		}
		c.applyMask(mask) // mask bersifat XOR: terapkan lagi untuk membatalkan
	}
	_ = bestMask
	return best
}

func (c *qrCanvas) snapshot() [][]bool {
	out := make([][]bool, c.size)
	for i := range out {
		out[i] = append([]bool(nil), c.modules[i]...)
	}
	return out
}

func (c *qrCanvas) drawFunctionPatterns(version int) {
	// Pola timing.
	for i := 0; i < c.size; i++ {
		c.set(6, i, i%2 == 0)
		c.set(i, 6, i%2 == 0)
	}
	// Tiga finder pattern beserta separator.
	c.drawFinder(3, 3)
	c.drawFinder(c.size-4, 3)
	c.drawFinder(3, c.size-4)
	// Alignment pattern, kecuali yang tumpang tindih dengan finder.
	centers := qrAlignCenters[version]
	for _, cy := range centers {
		for _, cx := range centers {
			first, last := centers[0], centers[len(centers)-1]
			if (cx == first && cy == first) || (cx == first && cy == last) || (cx == last && cy == first) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					dist := max(qrAbs(dx), qrAbs(dy))
					c.set(cx+dx, cy+dy, dist != 1)
				}
			}
		}
	}
	// Cadangan area format information (diisi ulang per mask).
	c.drawFormatBits(0)
}

func (c *qrCanvas) drawFinder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			dist := max(qrAbs(dx), qrAbs(dy))
			c.set(cx+dx, cy+dy, dist != 2 && dist != 4)
		}
	}
}

// drawFormatBits menulis format information untuk EC level M (bit 00)
// dan mask tertentu, termasuk bit BCH dan mask 0x5412, di kedua salinan.
func (c *qrCanvas) drawFormatBits(mask int) {
	data := mask // EC level M = 0b00, jadi data = 0b00<<3 | mask
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := ((data << 10) | rem) ^ 0x5412
	bit := func(i int) bool { return (bits>>uint(i))&1 == 1 }

	// Salinan pertama, mengelilingi finder kiri atas.
	for i := 0; i <= 5; i++ {
		c.set(8, i, bit(i))
	}
	c.set(8, 7, bit(6))
	c.set(8, 8, bit(7))
	c.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		c.set(14-i, 8, bit(i))
	}
	// Salinan kedua, terbelah di kanan atas dan kiri bawah.
	for i := 0; i < 8; i++ {
		c.set(c.size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		c.set(8, c.size-15+i, bit(i))
	}
	c.set(8, c.size-8, true) // dark module
}

// placeData menempatkan bit codeword secara zigzag dari kanan bawah,
// melewati kolom timing vertikal (kolom 6). Modul sisa (remainder bits)
// tetap terang sebelum mask diterapkan.
func (c *qrCanvas) placeData(codewords []byte) {
	totalBits := len(codewords) * 8
	i := 0
	for right := c.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < c.size; vert++ {
			for j := 0; j < 2; j++ {
				col := right - j
				upward := ((right + 1) & 2) == 0
				row := vert
				if upward {
					row = c.size - 1 - vert
				}
				if !c.function[row][col] {
					if i < totalBits {
						c.modules[row][col] = (codewords[i/8]>>uint(7-i%8))&1 == 1
					}
					i++
				}
			}
		}
	}
}

func (c *qrCanvas) applyMask(mask int) {
	for row := 0; row < c.size; row++ {
		for col := 0; col < c.size; col++ {
			if c.function[row][col] {
				continue
			}
			var invert bool
			switch mask {
			case 0:
				invert = (row+col)%2 == 0
			case 1:
				invert = row%2 == 0
			case 2:
				invert = col%3 == 0
			case 3:
				invert = (row+col)%3 == 0
			case 4:
				invert = (row/2+col/3)%2 == 0
			case 5:
				invert = (row*col)%2+(row*col)%3 == 0
			case 6:
				invert = ((row*col)%2+(row*col)%3)%2 == 0
			case 7:
				invert = ((row+col)%2+(row*col)%3)%2 == 0
			}
			if invert {
				c.modules[row][col] = !c.modules[row][col]
			}
		}
	}
}

// penaltyScore menghitung empat aturan penalti evaluasi mask QR Code.
func (c *qrCanvas) penaltyScore() int {
	penalty := 0

	// Aturan 1: rentetan modul sewarna sepanjang >= 5 pada baris/kolom.
	for i := 0; i < c.size; i++ {
		penalty += runPenalty(c.modules[i])
		col := make([]bool, c.size)
		for row := 0; row < c.size; row++ {
			col[row] = c.modules[row][i]
		}
		penalty += runPenalty(col)
	}

	// Aturan 2: blok 2x2 sewarna.
	for row := 0; row+1 < c.size; row++ {
		for col := 0; col+1 < c.size; col++ {
			v := c.modules[row][col]
			if v == c.modules[row][col+1] && v == c.modules[row+1][col] && v == c.modules[row+1][col+1] {
				penalty += 3
			}
		}
	}

	// Aturan 3: pola mirip finder 1011101 dengan 4 modul terang
	// di salah satu sisi, pada baris maupun kolom.
	for i := 0; i < c.size; i++ {
		penalty += finderLikePenalty(c.modules[i])
		col := make([]bool, c.size)
		for row := 0; row < c.size; row++ {
			col[row] = c.modules[row][i]
		}
		penalty += finderLikePenalty(col)
	}

	// Aturan 4: penyimpangan proporsi modul gelap dari 50%.
	dark := 0
	for _, row := range c.modules {
		for _, v := range row {
			if v {
				dark++
			}
		}
	}
	total := c.size * c.size
	k := (qrAbs(dark*20-total*10)+total-1)/total - 1
	if k > 0 {
		penalty += k * 10
	}
	return penalty
}

func runPenalty(line []bool) int {
	penalty := 0
	run := 1
	for i := 1; i < len(line); i++ {
		if line[i] == line[i-1] {
			run++
		} else {
			if run >= 5 {
				penalty += 3 + (run - 5)
			}
			run = 1
		}
	}
	if run >= 5 {
		penalty += 3 + (run - 5)
	}
	return penalty
}

func finderLikePenalty(line []bool) int {
	penalty := 0
	patterns := [2][11]bool{
		{false, false, false, false, true, false, true, true, true, false, true},
		{true, false, true, true, true, false, true, false, false, false, false},
	}
	for i := 0; i+11 <= len(line); i++ {
		for _, p := range patterns {
			match := true
			for j := 0; j < 11; j++ {
				if line[i+j] != p[j] {
					match = false
					break
				}
			}
			if match {
				penalty += 40
			}
		}
	}
	return penalty
}

func qrAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// registerVerifikasi: halaman scan QR EG-001 (publik, data terbatas:
// tanpa NIK/email). Sah hanya bila hash isi cocok; dokumen penuh sah
// setelah L2. Kode tidak ditemukan = tidak sah.
func registerVerifikasi(mux *http.ServeMux) {
	lookup := func(code string) map[string]any {
		mu.Lock()
		defer mu.Unlock()
		is, stage := findApprovalByCode(code)
		if is == nil {
			return map[string]any{"sah": false, "kode": strings.ToUpper(strings.TrimSpace(code)),
				"pesan": "Kode tidak ditemukan. Dokumen tidak sah."}
		}
		valid := approvalValid(*is, stage)
		by, at, codeOut := is.L1ByName, is.L1At, is.L1Code
		if stage == 2 {
			by, at, codeOut = is.ApprovedByName, is.ApprovedAt, is.L2Code
		}
		matName := namaTampilGo(is.Material)
		unit := ""
		for _, m := range store.Materials {
			if m.ID == is.MaterialID {
				unit = satuanEG001(m.Unit)
				if m.Code != "" && !strings.HasPrefix(strings.ToUpper(matName), strings.ToUpper(m.Code)) {
					matName = m.Code + matName
				}
			}
		}
		pesan := "Sah. Isi dokumen sama dengan isi saat disetujui."
		if !valid {
			pesan = "Tidak sah. Isi dokumen berubah sesudah persetujuan atau persetujuan dibatalkan."
		} else if stage == 1 && is.Status != "APPROVED" {
			pesan = "Sah untuk tahap L1. Dokumen EG-001 sah penuh setelah L2 SPV menyetujui."
		}
		return map[string]any{
			"sah": valid, "sah_penuh": valid && is.Status == "APPROVED",
			"kode": codeOut, "tahap": stageLabel(stage),
			"dokumen": "Form EG-001 " + dateLabelID(is.Date),
			"tanggal": is.Date, "waktu": is.Time,
			"material": matName, "qty": is.Qty, "satuan": unit,
			"mesin": is.Machine, "line": lineLabelGo(is.Line),
			"pengambil": is.Receiver, "penyetuju": by, "disetujui_pada": at,
			"status": statusTampilGo(is.Status), "pesan": pesan,
			"l1_kode": is.L1Code, "l2_kode": is.L2Code,
		}
	}
	mux.HandleFunc("/api/verifikasi/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		code := strings.TrimPrefix(r.URL.Path, "/api/verifikasi/")
		writeJSON(w, 200, lookup(code))
	})
	mux.HandleFunc("/verifikasi/", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		code := strings.TrimPrefix(r.URL.Path, "/verifikasi/")
		v := lookup(code)
		sah, _ := v["sah"].(bool)
		judul, warna := "Tidak sah", "#b42318"
		if sah {
			judul, warna = "Sah", "#067647"
		}
		row := func(k, val string) string {
			if val == "" {
				return ""
			}
			return "<tr><td>" + xmlEsc(k) + "</td><td><b>" + xmlEsc(val) + "</b></td></tr>"
		}
		get := func(k string) string { x, _ := v[k].(string); return x }
		qty := ""
		if q, ok := v["qty"].(float64); ok {
			qty = fmtNum(q) + " " + get("satuan")
		}
		html := "<!DOCTYPE html><html lang=\"id\"><head><meta charset=\"utf-8\">" +
			"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
			"<title>Verifikasi EG-001 — ESS</title><style>" +
			"body{font-family:system-ui,sans-serif;background:#eef3fb;margin:0;padding:20px;color:#12233f}" +
			".card{max-width:520px;margin:24px auto;background:#fff;border-radius:16px;padding:24px;box-shadow:0 8px 30px rgba(0,38,140,.12)}" +
			"h1{color:#00268c;font-size:20px;margin:0 0 4px}.status{font-size:28px;font-weight:800;color:" + warna + "}" +
			"table{width:100%;border-collapse:collapse;margin-top:14px}td{padding:8px 4px;border-bottom:1px solid #e4eaf4;font-size:14px}" +
			"td:first-child{color:#5a6b84;width:42%}.kode{font-family:ui-monospace,monospace;word-break:break-all}" +
			"p{font-size:14px;line-height:1.5}</style></head><body><main class=\"card\">" +
			"<h1>Verifikasi Form EG-001</h1><div class=\"status\">" + judul + "</div>" +
			"<p>" + xmlEsc(get("pesan")) + "</p><table>" +
			row("Kode", get("kode")) + row("Tahap", get("tahap")) +
			row("Dokumen", get("dokumen")) + row("Material", get("material")) +
			row("Jumlah", qty) + row("Mesin / Line", strings.TrimSpace(get("mesin")+" / "+get("line"))) +
			row("Pengambil", get("pengambil")) + row("Penyetuju", get("penyetuju")) +
			row("Disetujui pada", waktuParafID(get("disetujui_pada"))) +
			row("Status dokumen", get("status")) +
			"</table><p>Engineering Smart System · Plant Banjarmasin</p></main></body></html>"
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write([]byte(html))
	})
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
	migrateGasBackfill()
	deriveMaterialFlags()
	// Langganan push tidak valid (endpoint di luar allowlist/kunci rusak)
	// dibuang saat muat agar tidak pernah jadi sasaran kirim.
	if len(store.PushSubs) > 0 {
		kept := store.PushSubs[:0]
		for _, sub := range store.PushSubs {
			if validatePushSub(sub) == "" && findAccount(sub.Username) != nil {
				kept = append(kept, sub)
			}
		}
		store.PushSubs = kept
	}
	initVapid()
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

// applyCost mengisi kg/Mmbtu/biaya satu reading. Gas v1.14.0: operator
// mengisi meter akhir m3; server menghitung kg = selisih m3 x Faktor 1
// (1,8315) x Faktor 2 (snapshot per pembacaan), biaya = kg x tarif,
// MMBtu = kg x 0,043506105. Baris lama kg langsung (tanpa meter) dan
// baris backfill terkunci mempertahankan kg/biaya lamanya apa adanya.
func applyCost(r *Reading, m *Meter) {
	// Fase 2 M7: tarif menurut tanggal reading; histori tidak ditulis ulang.
	tariff, _ := tariffOn(m.ID, r.Date)
	mm := *m
	mm.Tariff = tariff
	m = &mm
	if m.ID == 2 {
		if r.MeterEnd != nil && !r.GasKgLocked {
			start := r.Previous
			if r.MeterStart != nil {
				start = *r.MeterStart
			}
			f1 := gasFactor1
			if r.Factor1 != nil {
				f1 = *r.Factor1
			}
			f2 := gasFactor2Default
			if r.Factor2 != nil {
				f2 = *r.Factor2
			}
			delta := round(*r.MeterEnd - start)
			r.DeltaM3 = &delta
			r.Factor1 = &f1
			r.Factor2 = &f2
			kg := round(delta * f1 * f2)
			r.Usage = kg
			r.UsageKg = &kg
			mmbtu := round(kg * gasMmbtuFactor)
			r.UsageMmbtu = &mmbtu
			c := round(kg * m.Tariff)
			r.Cost = &c
			r.CostStatus = "ok"
			return
		}
		kg := r.Usage
		if r.UsageKg != nil {
			kg = *r.UsageKg
		}
		kg = round(kg)
		r.Usage = kg
		r.UsageKg = &kg
		mmbtu := round(kg * gasMmbtuFactor)
		r.UsageMmbtu = &mmbtu
		if r.GasKgLocked && r.Cost != nil {
			// Backfill: biaya lama tidak dihitung ulang diam-diam.
			r.CostStatus = "ok"
			return
		}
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
	// Impor form kertas/ORS Des: usage Listrik sudah kWh (490), bukan
	// delta meter (0,49). Jangan kali multiply 1000 lagi.
	if r != nil && m.Multiply >= 1000 && r.Usage > 10 {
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

type gasInput struct {
	Line     string
	Tubes    *int
	Pressure *float64
	CondA    []string
	CondB    []string
	OpName   string
	Start    *float64 // meter awal koreksi operator; nil = end kemarin
}

func calcEx(meterID int, date string, value float64, reset *meterResetInput) (Reading, string) {
	return calcExGas(meterID, date, value, reset, nil)
}

func normGasCond(in []string) ([]string, string) {
	if len(in) == 0 {
		return nil, ""
	}
	if len(in) > 10 {
		return nil, "kondisi tabung maksimal 10 per line"
	}
	out := make([]string, 10)
	for i := range out {
		out[i] = "-"
	}
	for i, v := range in {
		switch strings.TrimSpace(strings.ToLower(v)) {
		case "ok", "✓", "v", "isi":
			out[i] = "ok"
		case "x", "bocor", "rusak":
			out[i] = "x"
		case "-", "", "kosong":
			out[i] = "-"
		default:
			return nil, "kondisi tabung harus ok, x, atau kosong"
		}
	}
	return out, ""
}

func calcExGas(meterID int, date string, value float64, reset *meterResetInput, gas *gasInput) (Reading, string) {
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
			unit := r.Unit
			if unit == "" {
				unit = m.Unit
			}
			return Reading{}, fmt.Sprintf("DUPLIKAT: %s tanggal %s sudah tercatat (angka %s %s). Input ulang ditolak agar tidak dobel; bila angka salah, koreksi lewat Riwayat Utility.", meterLabelOf(meterID), date, fmtNum(r.Value), satuanTampilGo(unit))
		}
	}
	if meterID == 2 {
		// v1.14.0: value = meter akhir gas (m3), BUKAN kg. kg dihitung
		// server dari selisih terhadap meter akhir pembacaan sebelumnya
		// (baseline), dikali Faktor 1 x Faktor 2. kg kiriman klien tidak
		// pernah dipercaya: tidak ada field kg pada kontrak input.
		if reset != nil {
			return Reading{}, "meter gas tidak memakai reset meter; bila meter diganti, hubungi Administrator"
		}
		var prior []Reading
		var lastMeter *Reading
		var nextMeter *Reading
		for i := range store.Readings {
			r := store.Readings[i]
			if r.MeterID != 2 {
				continue
			}
			if r.Date < date {
				prior = append(prior, r)
				if r.MeterEnd != nil && (lastMeter == nil || r.Date > lastMeter.Date) {
					cp := r
					lastMeter = &cp
				}
			}
			if r.Date > date && r.MeterEnd != nil && (nextMeter == nil || r.Date < nextMeter.Date) {
				cp := r
				nextMeter = &cp
			}
		}
		sort.Slice(prior, func(i, j int) bool { return prior[i].Date < prior[j].Date })
		// Pembacaan kg-langsung sesudah rantai meter dimulai memutus
		// baseline: tolak agar meter awal tidak ditebak.
		if lastMeter != nil {
			for _, r := range prior {
				if r.Date > lastMeter.Date && r.MeterEnd == nil {
					return Reading{}, "ada pembacaan gas kg langsung tanggal " + r.Date + " sesudah rantai meter; meter awal tidak bisa ditentukan, hubungi Administrator"
				}
			}
		}
		var start float64
		haveStart := false
		if lastMeter != nil {
			start, haveStart = *lastMeter.MeterEnd, true
		} else if m.Initial != nil {
			start, haveStart = *m.Initial, true
		}
		startManual := false
		if gas != nil && gas.Start != nil {
			if !finite(*gas.Start) || *gas.Start < 0 {
				return Reading{}, "meter awal gas tidak valid"
			}
			start, haveStart, startManual = *gas.Start, true, true
		}
		var condA, condB []string
		if gas != nil {
			if gas.Line != "" && gas.Line != "A" && gas.Line != "B" {
				return Reading{}, "line gas harus A atau B"
			}
			if gas.Tubes != nil && (*gas.Tubes < 0 || *gas.Tubes > 100) {
				return Reading{}, "jumlah tabung tidak valid"
			}
			if gas.Pressure != nil && (!finite(*gas.Pressure) || *gas.Pressure < 0 || *gas.Pressure > 100) {
				return Reading{}, "pressure gas tidak valid"
			}
			var ce string
			if condA, ce = normGasCond(gas.CondA); ce != "" {
				return Reading{}, ce
			}
			if condB, ce = normGasCond(gas.CondB); ce != "" {
				return Reading{}, ce
			}
		}
		if !haveStart {
			return Reading{}, "angka awal meter gas belum ditetapkan; Administrator menetapkan angka awal meter gas (m3) di Pengaturan dulu"
		}
		if value < start {
			return Reading{}, fmt.Sprintf("meter akhir gas %s m3 lebih kecil dari meter awal %s m3; periksa angka di meter, meter tidak boleh mundur", fmtNum(value), fmtNum(start))
		}
		if nextMeter != nil && nextMeter.MeterStart != nil && value > *nextMeter.MeterStart {
			return Reading{}, "meter akhir gas lebih besar dari meter awal data tanggal sesudahnya, periksa lagi tanggal dan angkanya"
		}
		delta := round(value - start)
		if delta > 1000 {
			return Reading{}, "selisih meter gas terlalu besar, periksa lagi angkanya"
		}
		f2, _ := gasFactor2On(date)
		f1 := gasFactor1
		kg := round(delta * f1 * f2)
		if kg > 10000 {
			return Reading{}, "pemakaian gas terlalu besar, periksa lagi angkanya"
		}
		anomaly := anomalyFor(prior, date, kg)
		status := "OK"
		if anomaly != "" {
			status = "SUSPECT"
		}
		end := round(value)
		st := round(start)
		r := Reading{MeterID: 2, Meter: m.Name, Unit: "M3", Date: date, Previous: st, Value: end, Usage: kg, Status: status, Anomaly: anomaly,
			MeterStart: &st, MeterEnd: &end, DeltaM3: &delta, Factor1: &f1, Factor2: &f2, GasStartManual: startManual}
		if gas != nil {
			r.GasLine, r.GasTubes, r.GasPressure = gas.Line, gas.Tubes, gas.Pressure
			r.GasCondA, r.GasCondB, r.GasOpName = condA, condB, gas.OpName
		}
		applyCost(&r, m)
		if e := validateReadingInvariant(r); e != "" {
			return Reading{}, e
		}
		return r, ""
	}
	if meterID == 3 {
		if reset != nil {
			return Reading{}, "meter tipe pemakaian langsung tidak memakai reset meter"
		}
		// v1.27.0 form kertas Solar: meter awal/akhir, pemakaian =
		// selisih. Tanpa meter_awal, value = pemakaian Liter langsung
		// (kompatibel data/import lama).
		var solarStart, solarEnd *float64
		if gas != nil && gas.Start != nil {
			if !finite(*gas.Start) || *gas.Start < 0 || value < *gas.Start {
				return Reading{}, "meter akhir Solar tidak boleh lebih kecil dari meter awal"
			}
			st, en := round(*gas.Start), round(value)
			solarStart, solarEnd = &st, &en
			value = round(en - st)
		}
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
		r := Reading{MeterID: meterID, Meter: m.Name, Unit: m.Unit, Date: date, Previous: 0, Value: round(value), Usage: round(value), Status: status, UsageOnly: true, Anomaly: anomaly, MeterStart: solarStart, MeterEnd: solarEnd}
		if solarStart != nil { r.Previous = *solarStart }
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

// recalcGas menjaga rantai meter gas konsisten tanpa menimpa kg lama:
// baris kg-langsung lama dan backfill terkunci mempertahankan kg/biaya;
// baris meter hasil input dihitung ulang dari meter awal rantai dan
// snapshot faktornya sendiri. false = selisih negatif (rollback).
func recalcGas(m *Meter) bool {
	var idx []int
	for i, r := range store.Readings {
		if r.MeterID == 2 {
			idx = append(idx, i)
		}
	}
	sort.Slice(idx, func(a, b int) bool { return store.Readings[idx[a]].Date < store.Readings[idx[b]].Date })
	var prevEnd *float64
	if m.Initial != nil {
		v := *m.Initial
		prevEnd = &v
	}
	var hist []Reading
	for _, i := range idx {
		r := &store.Readings[i]
		if r.MeterEnd == nil {
			// Riwayat kg langsung lama: kg sumber kebenaran.
			r.Usage = round(r.Value)
			kg := r.Usage
			r.UsageKg = &kg
			if r.Unit == "" {
				r.Unit = "Kg"
			}
			applyCost(r, m)
		} else {
			if prevEnd != nil && !(r.GasStartManual && r.MeterStart != nil) {
				st := round(*prevEnd)
				r.MeterStart = &st
				r.Previous = st
			}
			if r.MeterStart == nil {
				return false
			}
			delta := round(*r.MeterEnd - *r.MeterStart)
			if delta < 0 {
				return false
			}
			r.DeltaM3 = &delta
			r.Value = round(*r.MeterEnd)
			r.Unit = "M3"
			applyCost(r, m)
			end := *r.MeterEnd
			prevEnd = &end
		}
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
	}
	return true
}

// recalcMeter menghitung ulang previous/usage/cost/status/anomaly seluruh
// rantai satu meter. false = invariant negatif dilanggar; pemanggil wajib
// rollback dari snapshot dan menolak perubahan.
func recalcMeter(meterID int) bool {
	m := meterByID(meterID)
	if m == nil {
		return true
	}
	if meterID == 2 {
		return recalcGas(m)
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
			if r.MeterID == 3 && r.MeterStart != nil && r.MeterEnd != nil {
				r.Usage = round(*r.MeterEnd - *r.MeterStart)
				r.Value = r.Usage
				r.Previous = *r.MeterStart
			} else {
				r.Usage = round(r.Value)
			}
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
		if is.MaterialID == materialID && isPendingIssue(is.Status) && !is.StockOverride {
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
	PriceStatus   string  `json:"price_status"`
	PriceValid    bool    `json:"price_valid"`
	Reserved      float64 `json:"reserved"`
	Available     float64 `json:"available"`
	CanIssue      bool    `json:"can_issue"`
	Active        bool    `json:"active"`
	MovementClass string  `json:"movement_class"`
	// Kelas hasil hitungan otomatis, agar UI bisa menunjukkan beda
	// override manual vs otomatis dan jalan kembali ke otomatis.
	MovementClassAuto string  `json:"movement_class_auto"`
	UsageCount90      int     `json:"usage_count_90"`
	UsageQty90        float64 `json:"usage_qty_90"`
	LastUsed90        *string `json:"last_used_90"`
	BufferStatus      string  `json:"buffer_status"`
}

func viewMaterial(m Material) materialView {
	return viewMaterialWith(m, reserved(m.ID), usageStatsByMaterial(90)[m.ID])
}
func materialAuditState(m Material) map[string]any {
	return map[string]any{"material_id": m.ID, "code": m.Code, "name": m.Name,
		"unit": m.Unit, "stock": m.Stock, "last_price": m.LastPrice,
		"stock_set": m.StockSet, "price_set": m.PriceSet,
		"price_status": priceStatus(m), "inactive": m.Inactive, "active": !m.Inactive, "buffer_stock": m.BufferStock,
		"movement_class_override": m.MovementClassOverride}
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

// ratioPer1000: biaya/1.000 pcs dari hari irisan POC + meter aliran
// (PDAM/WBP/LWBP) + LPG. Solar yang jarang terisi TIDAK menggugurkan hari
// rasio (keputusan Observasi ORS §5.2, dicatat di changelog v1.11.0);
// hari Solar kosong dalam basis dihitung terpisah agar total berlabel
// batas bawah, bukan diam-diam dianggap lengkap.
func ratioPer1000(from, to string) (cost float64, pcs, days int, first, last string) {
	cost, pcs, days, first, last, _ = ratioPer1000Basis(from, to)
	return
}
func ratioPer1000Basis(from, to string) (cost float64, pcs, days int, first, last string, solarMissing int) {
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
		if pc.Date < from || pc.Date > to || pc.PCS <= 0 {
			continue
		}
		m := byDate[pc.Date]
		if !(m[1] && m[2] && m[4] && m[5]) {
			continue
		}
		cost += costByDate[pc.Date]
		pcs += pc.PCS
		days++
		if !m[3] {
			solarMissing++
		}
		if first == "" || pc.Date < first {
			first = pc.Date
		}
		if pc.Date > last {
			last = pc.Date
		}
	}
	return round(cost), pcs, days, first, last, solarMissing
}

var bulanPanjangID = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func monthLabelID(month string) string {
	if len(month) != 7 {
		return month
	}
	m, err := strconv.Atoi(month[5:7])
	if err != nil || m < 1 || m > 12 {
		return month
	}
	return bulanPanjangID[m-1] + " " + month[:4]
}
func pct1ID(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Abs(v), 'f', 1, 64), ".", ",", 1) + "%"
}
func deltaKataID(d *float64) string {
	if d == nil {
		return ""
	}
	if *d > 0.049 {
		return "naik " + pct1ID(*d)
	}
	if *d < -0.049 {
		return "turun " + pct1ID(*d)
	}
	return "tetap (0,0%)"
}
func rpSingkatID(v float64) string {
	a := math.Abs(v)
	if a >= 1e6 {
		return "Rp" + strings.Replace(strconv.FormatFloat(a/1e6, 'f', 2, 64), ".", ",", 1) + " jt"
	}
	if a >= 1e3 {
		return "Rp" + fmtNum(math.Round(a/1e3)) + " rb"
	}
	return fmtRp(a)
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
<meta name="ess-version" content="1.28.1">
<meta name="description" content="ESS Plant Banjarmasin: angka meter utility, POC, dan pengambilan & pemakaian sparepart harian.">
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
  --chip-listrik:#E3E9FA; --chip-listrik-ink:#00268C;
  --chip-air:#E3E9FA; --chip-air-ink:#00268C;
  --chip-gas:#E3E9FA; --chip-gas-ink:#00268C;
  --chip-solar:#E3E9FA; --chip-solar-ink:#00268C;
  --chip-util:#E3E9FA; --chip-util-ink:#00268C;
  --chip-tunggu:#E3E9FA; --chip-tunggu-ink:#00268C;
  --chip-stok:#E3E9FA; --chip-stok-ink:#00268C;
  --chip-poc:#E3E9FA; --chip-poc-ink:#00268C;
  --chip-warn:#E3E9FA; --chip-warn-ink:#00268C;
  --chip-kritis:#E3E9FA; --chip-kritis-ink:#00268C;
  --chip-ok:#E3E9FA; --chip-ok-ink:#00268C;
  --chip-netral:#E3E9FA; --chip-netral-ink:#00268C;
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
  --chip-listrik:#1D2C52; --chip-listrik-ink:#B9CBF7;
  --chip-air:#1D2C52; --chip-air-ink:#B9CBF7;
  --chip-gas:#1D2C52; --chip-gas-ink:#B9CBF7;
  --chip-solar:#1D2C52; --chip-solar-ink:#B9CBF7;
  --chip-util:#1D2C52; --chip-util-ink:#B9CBF7;
  --chip-tunggu:#1D2C52; --chip-tunggu-ink:#B9CBF7;
  --chip-stok:#1D2C52; --chip-stok-ink:#B9CBF7;
  --chip-poc:#1D2C52; --chip-poc-ink:#B9CBF7;
  --chip-warn:#1D2C52; --chip-warn-ink:#B9CBF7;
  --chip-kritis:#1D2C52; --chip-kritis-ink:#B9CBF7;
  --chip-ok:#1D2C52; --chip-ok-ink:#B9CBF7;
  --chip-netral:#1D2C52; --chip-netral-ink:#B9CBF7;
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
.side-logo{height:38px;width:auto;max-width:172px;object-fit:contain;object-position:left center}
.mark-img{width:32px;height:32px;border-radius:9px;flex:none}
#splash{position:fixed;inset:0;z-index:200;display:grid;place-items:center;background:var(--splash-bg);opacity:1;transition:opacity 300ms ease}
#splash.dark{background:var(--splash-dark)}
#splash.gone{opacity:0;pointer-events:none}
#splash video{width:min(100%,1100px);max-height:100dvh;aspect-ratio:16/9;object-fit:contain;display:block}
#splash.vert video{width:100%;height:100dvh;aspect-ratio:auto;object-fit:cover}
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
table.rep td.wrap{white-space:normal;overflow-wrap:anywhere}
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
.costhead{display:flex;align-items:center;gap:10px;min-height:36px;margin-bottom:14px;flex-wrap:nowrap}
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
@media(min-width:1024px){.row.userrow{flex-wrap:nowrap}.row.userrow .rowside{flex:none}.row.userrow .rowact2{justify-content:flex-end}[data-screen="utility-input"].active{grid-template-columns:1fr}.usec{padding:var(--s-3)}#uFields{max-width:760px}.kpis{gap:var(--s-3)}.kpi{padding:12px}.kpi-num{font-size:var(--t-num)}.pop{left:auto;right:28px;top:24px;width:380px}}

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
.segline{display:flex;gap:8px}.segline button{flex:1;min-height:52px;border:1px solid var(--line);border-radius:var(--r-field);background:var(--card);font-weight:700;font-size:16px;color:var(--ink)}.segline button[aria-pressed="true"]{background:var(--primary);color:var(--primary-ink);border-color:var(--primary)}.tubegrid{display:grid;grid-template-columns:repeat(5,1fr);gap:8px}.tubebtn{min-height:56px;border:1px solid var(--line);border-radius:var(--r-field);background:var(--card);color:var(--ink);display:grid;place-items:center;padding:6px 2px}.tubebtn span{font-size:11px;color:var(--muted)}.tubebtn b{font-size:18px}.tubebtn.ok{border-color:var(--success-ink)}.tubebtn.x{border-color:var(--danger-ink);color:var(--danger-ink)}.tubebtn.-{opacity:.55}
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
.titiklist{display:grid;gap:8px;margin-bottom:var(--s-3)}
.titik{display:flex;align-items:center;gap:12px;width:100%;text-align:left;background:var(--card);border:1px solid var(--line);border-radius:var(--r-card);padding:12px 14px;min-height:64px;color:var(--ink)}
.titik .grow{flex:1;min-width:0}.titik b{display:block;font-size:var(--t-body)}
.titik .meta{display:block;color:var(--muted);font-size:var(--t-sm);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.titik[aria-expanded="true"]{border-color:var(--primary);box-shadow:0 0 0 1px var(--primary)}
.pill-ok{background:var(--success-soft);color:var(--success-ink);font-size:var(--t-xs);font-weight:700;border-radius:999px;padding:4px 9px;white-space:nowrap}
.pill-wait{background:var(--surface);color:var(--muted);font-size:var(--t-xs);font-weight:700;border-radius:999px;padding:4px 9px;white-space:nowrap}
.savepoint{min-height:56px;font-size:16px;width:100%}
.gasgrid{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.segline{display:flex;gap:8px}.segline button{flex:1;min-height:52px;border:1px solid var(--line);border-radius:var(--r-field);background:var(--card);font-weight:700;font-size:16px;color:var(--ink)}
.segline button[aria-pressed="true"]{background:var(--primary);color:var(--primary-ink);border-color:var(--primary)}
.simbox{border-top:1px solid var(--line);margin-top:14px;padding-top:12px}
.simgrid{display:grid;grid-template-columns:1fr 1fr;gap:10px;margin:10px 0}
.simstat{background:var(--surface);border-radius:var(--r-inner);padding:10px 12px}
.simstat .cl{display:block;color:var(--muted);font-size:var(--t-xs);font-weight:600}
.simstat .cv{display:block;font-size:var(--t-num);font-weight:700;font-variant-numeric:tabular-nums}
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
.checkrow{display:flex;align-items:center;gap:10px;min-height:44px;font-weight:600;cursor:pointer}
.checkrow input{width:20px;height:20px;flex:none;accent-color:var(--primary)}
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
.navgroup,.sheet .group{font-size:var(--t-sm);font-weight:700;color:var(--muted)}
table.rep th{font-family:var(--font-mono);font-size:var(--t-label);font-weight:600;letter-spacing:.02em;text-transform:none}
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
.kpi{padding:8px;row-gap:2px;border-radius:16px;overflow-wrap:anywhere}
.kpi .kpi-ic{width:28px;height:28px;border-radius:9px;margin-bottom:2px}
.kpi .kpi-ic svg{width:16px;height:16px}
.kpi-label{font-size:var(--t-label);line-height:1.25}
.kpi-num{font-size:var(--t-num);line-height:1.2;overflow-wrap:anywhere}
.kpi-sub{font-size:var(--t-label);line-height:1.3;overflow-wrap:anywhere}
@media(max-width:359px){.kpis{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(min-width:1024px){.kpi{padding:12px}.kpi .kpi-ic{width:36px;height:36px}.kpi .kpi-ic svg{width:20px;height:20px}}
/* Donut: caption basis di bawah grid, maks 2 baris, bukan kolom sempit. */
.ringcap{display:none}
.costcap{font-size:var(--t-label);line-height:1.4;color:var(--muted);font-weight:500;text-align:center;margin:8px auto 0;max-width:34ch}
/* Segmen periode: target >=44 dan tidak meluber pada teks 200%. */
.utilhead{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;margin-bottom:10px}
.utilhead .ttl{display:flex;align-items:center;gap:10px;min-width:0}
.seg3{max-width:100%;flex-wrap:wrap;height:auto}
.seg3 button{min-width:44px;padding:0 8px}
.utilhead h2{overflow-wrap:anywhere}
.cost-amt,.cost-amt2,.cost-col .cl,.cost-col .cs{overflow-wrap:anywhere}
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
.bottomnav button span{white-space:normal;overflow-wrap:anywhere;line-height:1.15;text-align:center}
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
.segnav button{white-space:normal;overflow-wrap:anywhere}
.sumtile{padding:9px 11px}
.sumtile .v{font-size:var(--t-num)}
/* Laporan ringkasan: tile kartu ber hierarki, bukan grid teks polos. */
.ovgrid{gap:8px}
.ovtile{background:var(--field);border:1px solid var(--line);border-radius:var(--r-tile);padding:10px 12px}
.ovtile .l{font-size:var(--t-label);line-height:1.3}
.ovtile .v{font-size:var(--t-num);line-height:1.25;overflow-wrap:anywhere}
.ovtile .s{font-size:var(--t-label);line-height:1.35;overflow-wrap:anywhere}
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
.ovtile,.sumtile{min-width:0;overflow-wrap:anywhere}
.segnav button{min-width:0;overflow:hidden;text-overflow:ellipsis}
.shell>*{min-width:0}
.screen.active{grid-template-columns:minmax(0,1fr)}
body{overflow-x:visible}
.topbar{position:sticky;top:0;z-index:20}
/* ===== v1.10.0 Langkah 2: mockup v4, ikon terisi berwarna, satu bahasa visual =====
   Token warna per peran (better-colors/hallmark: semua warna lewat token),
   aksen kuning-merah Sari Roti tipis, dasar biru-putih. */
:root{
  --brand:#0B4EA2;--brand-2:#1F7AC2;--link:#1D6FB8;--slate:#475569;
  --c-listrik:#B97E00;--c-listrik-bg:#FDF0D5;--c-air:#0F6CB8;--c-air-bg:#E1F0FB;
  --c-gas:#C0392B;--c-gas-bg:#FDECEA;--c-solar:#9C5A00;--c-solar-bg:#FBEEDC;
  --c-poc:#0B7A55;--c-poc-bg:#E0F2E9;--c-stok:#B42318;--c-stok-bg:#FDECEA;
  --c-ok:#0B5F42;--c-ok-bg:#E3F4EC;--c-warn:#8F3F06;--c-warn-bg:#FDF0DC;
  --c-cal:#1D6FB8;--c-cal-bg:#E1F0FB;--c-netral:#475569;--c-netral-bg:#E8EEF7;
  --chip-listrik:var(--c-listrik-bg);--chip-listrik-ink:var(--c-listrik);
  --chip-air:var(--c-air-bg);--chip-air-ink:var(--c-air);
  --chip-gas:var(--c-gas-bg);--chip-gas-ink:var(--c-gas);
  --chip-solar:var(--c-solar-bg);--chip-solar-ink:var(--c-solar);
  --chip-util:var(--c-cal-bg);--chip-util-ink:var(--c-cal);
  --chip-tunggu:var(--c-warn-bg);--chip-tunggu-ink:var(--c-warn);
  --chip-stok:var(--c-stok-bg);--chip-stok-ink:var(--c-stok);
  --chip-poc:var(--c-poc-bg);--chip-poc-ink:var(--c-poc);
  --chip-warn:var(--c-warn-bg);--chip-warn-ink:var(--c-warn);
  --chip-kritis:var(--c-stok-bg);--chip-kritis-ink:var(--c-stok);
  --chip-ok:var(--c-ok-bg);--chip-ok-ink:var(--c-ok);
  --chip-netral:var(--c-netral-bg);--chip-netral-ink:var(--c-netral);
  --r-card:18px;--shadow-card:0 1px 2px rgba(11,40,90,.05),0 8px 24px rgba(11,40,90,.06);
}
html[data-theme="dark"]{
  --brand:#7FA0EE;--brand-2:#5B8DEF;--link:#8FBCE8;--slate:#A9B8CC;
  --c-listrik:#F2CE84;--c-listrik-bg:#3A2F14;--c-air:#6FB3E8;--c-air-bg:#14304A;
  --c-gas:#FF9A8A;--c-gas-bg:#3D1A17;--c-solar:#F0B26B;--c-solar-bg:#38270F;
  --c-poc:#5FD3A5;--c-poc-bg:#123527;--c-stok:#FF9A8A;--c-stok-bg:#3D1A17;
  --c-ok:#8FE3B8;--c-ok-bg:#123527;--c-warn:#F2CE84;--c-warn-bg:#3A2F14;
  --c-cal:#6FB3E8;--c-cal-bg:#14304A;--c-netral:#A9B8CC;--c-netral-bg:#1B2740;
}
/* Ikon terisi berwarna: bentuk filled, bukan garis monokrom (mandat owner).
   Chevron/panah tetap garis agar arah terbaca. */
.kpi-ic svg,.bottomnav svg,.sidenav svg,.modrow svg,.ubox .kpi-ic svg{fill:currentColor;stroke:none}
.kpi-ic .chev svg,.alertrow .chev svg{fill:none;stroke:currentColor}
.bottomnav button.center .circ svg{fill:currentColor;stroke:none;color:#FFD23F}
.bottomnav button.center .circ{background:var(--brand-2)}
/* Header ramping */
.topbar{height:52px;background:var(--card);border-bottom:1px solid var(--line);margin:0 -12px 10px;padding:2px 12px}
.topbar .brand b{color:var(--brand);font-size:1rem}
.topbar .brand span{font-size:.6875rem}
.avatar{background:var(--c-cal-bg);color:var(--brand);font-weight:700}
#bellBtn .dot{background:var(--trend-red);color:#fff}
/* Hero sapaan kecil + foto plant latar halus */
.hero{position:relative;overflow:hidden;border-radius:18px;padding:14px 16px 16px;margin:0;box-shadow:var(--shadow-card);background:linear-gradient(90deg,var(--card) 36%,transparent 90%),url('/assets/plant-hero.jpg') right center/cover no-repeat,var(--card)}
html[data-theme="dark"] .hero{background:linear-gradient(90deg,var(--card) 42%,rgba(11,18,32,.62) 92%),url('/assets/plant-hero.jpg') right center/cover no-repeat,var(--card)}
.hero>*{position:relative;z-index:1}
.hero .crumb{color:var(--slate);font-size:.75rem;font-weight:550}
.hero h1{font-size:1.25rem;font-weight:700;letter-spacing:-.01em;margin-top:2px}
.hero-sub{color:var(--muted);font-size:.8125rem;margin:2px 0 0}
.op-pill{background:var(--card);color:var(--c-warn);border:1px solid var(--line);border-radius:999px;padding:3px 10px;font-size:.6875rem;font-weight:650;box-shadow:var(--shadow-card)}
.op-pill:not(.warn){color:var(--c-ok)}
.op-pill svg{width:12px;height:12px;vertical-align:-2px;fill:currentColor;stroke:none}
/* KPI rapat 4 sejajar seperti mockup */
.screen[data-screen="beranda"].active{gap:10px}
.kpis{gap:8px}
.kpi{min-height:104px;padding:10px;border-radius:16px;row-gap:2px}
.kpi .kpi-ic{width:30px;height:30px;border-radius:50%}
.kpi-label{font-size:.6875rem;color:var(--slate);font-weight:550;line-height:1.3}
.kpi-num{font-size:1.375rem;font-weight:750;letter-spacing:-.02em}
.kpi-sub{font-size:.6875rem;font-weight:600}
.kpi-sub.bad{color:var(--c-stok)}.kpi-sub.warn{color:var(--c-warn)}.kpi-sub.ok{color:var(--c-ok)}.kpi-sub.info{color:var(--link)}
.kpi .chev{position:absolute;right:6px;bottom:8px;color:var(--muted)}
.kpi .chev svg{width:14px;height:14px;fill:none;stroke:currentColor}
/* Kartu seksi: heading slate semibold kecil, link kecil (mockup v4 S1) */
.card{border-radius:18px;padding:14px 16px}
.card h2,.utilhead h2,.costhead h2{font-size:.8125rem;font-weight:650;color:var(--slate);letter-spacing:.01em}
.pagehead h1{font-size:1.0625rem;font-weight:700;color:var(--ink)}
.link{color:var(--link);font-size:.6875rem;font-weight:600}
.grid{gap:10px;grid-template-columns:minmax(0,1fr)}
/* Biaya sparepart ringkas */
.costgrid{grid-template-columns:minmax(0,1.2fr) 64px minmax(0,1fr) minmax(0,1.1fr);gap:10px}
.cost-amt{font-size:1.125rem;font-weight:750;letter-spacing:-.01em}
.cost-amt2{font-size:1rem;font-weight:700}
.ring{width:64px;height:64px}
.costnote,.legenda{display:none}
@media(max-width:560px){.costgrid{grid-template-columns:minmax(0,1fr) 60px minmax(0,1fr)}.cost-sparkcol{grid-column:1/-1}}
/* Utility 4 sejajar ikon terisi berwarna */
.uboxes{gap:8px}
.ubox{min-height:132px;padding:10px;border-radius:14px;background:var(--card)}
.ubox .kpi-ic{background:transparent;width:26px;height:26px;margin:0}
.ubox .kpi-ic svg{width:24px;height:24px}
.ubox-name{font-size:.8125rem;font-weight:650}
.ubox-big{font-size:1.0625rem;font-weight:750;letter-spacing:-.01em}
.ubox-big.miss{font-size:.875rem;color:var(--slate)}
.ubox-sub{font-size:.6875rem;color:var(--muted)}
.ubox-sub.bad{color:var(--c-stok);font-weight:650}.ubox-sub.warn{color:var(--c-warn);font-weight:650}
.utrend{font-size:.6875rem}
.seg3{background:var(--field);border:1px solid var(--line);border-radius:999px;padding:2px}
.seg3 button{border-radius:999px;font-size:.75rem;font-weight:600;color:var(--slate)}
.seg3 button[aria-pressed="true"]{background:#D9E9FA;color:var(--brand);box-shadow:inset 0 0 0 1px #B9D4F2}
html[data-theme="dark"] .seg3 button[aria-pressed="true"]{background:#1D2C52;color:#B9CBF7;box-shadow:inset 0 0 0 1px #2C4470}
/* Peringatan ringkas */
.alertcard{padding:12px 16px}
.alerthead{display:flex;align-items:center;gap:8px}
.alerthead h2{flex:0 1 auto}
.alerthead .cnt{background:var(--c-warn-bg);color:var(--c-warn);border-radius:999px;padding:1px 8px;font-size:.6875rem;font-weight:700}
.alerthead .link{margin-left:auto}
.alertrow{padding:8px 0;min-height:48px}
.alertrow .kpi-ic{border-radius:50%}
/* Nav bawah: Profil kiri, Lainnya, Input tengah, Beranda, Monitoring */
.bottomnav button.active{color:var(--brand);font-weight:700}
.bottomnav button.active::before{width:44px;height:3px;background:#F5B301;border-radius:0 0 3px 3px;left:6px;transform:none}
.bottomnav button{font-size:.6875rem;color:var(--slate)}
.bottomnav svg{width:23px;height:23px}
.bottomnav .nav-ava{width:24px;height:24px;border-radius:50%;background:var(--c-cal-bg);color:var(--brand);display:grid;place-items:center;font-size:.625rem;font-weight:750}
/* Konsistensi semua halaman */
.segnav{background:var(--field);border:1px solid var(--line);border-radius:999px;padding:2px;display:flex}
.segnav button{border-radius:999px;font-weight:600;color:var(--slate);flex:1}
.segnav button[aria-pressed="true"]{background:#D9E9FA;color:var(--brand);box-shadow:inset 0 0 0 1px #B9D4F2}
html[data-theme="dark"] .segnav button[aria-pressed="true"]{background:#1D2C52;color:#B9CBF7}
.subnav button[aria-current="page"]{background:#D9E9FA;color:var(--brand)}
html[data-theme="dark"] .subnav button[aria-current="page"]{background:#1D2C52;color:#B9CBF7}
.btn{background:var(--brand-2);border-radius:12px;font-weight:650}
.btn.secondary{background:var(--field);color:var(--brand);border:1px solid var(--line)}
input,select,textarea{border-radius:12px}
:focus-visible{outline:2px solid var(--brand-2);outline-offset:2px}
button{transition:transform 120ms ease-out,background-color 120ms ease-out,color 120ms ease-out}
button:active{transform:scale(.97)}
@media(prefers-reduced-motion:reduce){button{transition:none}button:active{transform:none}}
.pill{border-radius:999px;font-size:.6875rem;font-weight:650}
.pill.bad{background:var(--c-stok-bg);color:var(--c-stok)}
.pill.warn,.pill.wait{background:var(--c-warn-bg);color:var(--c-warn)}
.pill.ok{background:var(--c-ok-bg);color:var(--c-ok)}
.sumtile{border-radius:14px;background:var(--field);border:1px solid var(--line)}
.sumtile .v{font-weight:750}
.row{border-top:1px solid var(--line)}
/* Tabel ala Excel rapi: header jelas, zebra tipis, angka kanan tabular */
table.rep{font-size:.8125rem;border:1px solid var(--line);border-radius:12px;border-collapse:separate;border-spacing:0;overflow:hidden}
table.rep th{background:var(--field);color:var(--slate);font-size:.75rem;font-weight:700;text-transform:none;letter-spacing:.01em;padding:8px 10px;border-bottom:1px solid var(--line);white-space:nowrap}
table.rep td{padding:8px 10px;border-top:0;border-bottom:1px solid var(--line);font-variant-numeric:tabular-nums}
table.rep tbody tr:nth-child(even) td{background:color-mix(in srgb,var(--field) 55%,transparent)}
table.rep tbody tr:hover td{background:var(--c-cal-bg)}
table.rep tr.total td{background:var(--c-cal-bg);font-weight:750}
.kelas{border-radius:999px;padding:2px 9px;font-size:.6875rem;font-weight:700;white-space:nowrap}
.kelas.fast{background:var(--c-poc-bg);color:var(--c-poc)}
.kelas.slow{background:var(--c-netral-bg);color:var(--c-netral)}
.kelas.critical{background:var(--c-stok-bg);color:var(--c-stok)}
/* v1.13.0: penanda override manual + aksi stok + status permintaan baru */
.kelas-wrap{display:inline-flex;gap:4px;align-items:center;flex-wrap:wrap;justify-content:flex-end}
.manualtag{font-size:.625rem;color:var(--muted);border:1px solid var(--line);border-radius:999px;padding:1px 6px;white-space:nowrap;font-weight:600}
.stockact-row{display:flex;gap:6px;flex-wrap:wrap}
.reqact{display:flex;gap:6px;flex-wrap:wrap;align-items:center;margin-top:6px}
.reqact select{min-height:44px;max-width:100%}
.segnav button{white-space:nowrap;flex:1 0 auto}
table.stocktbl td.wrap{overflow-wrap:normal;word-break:normal}
.aksi-mobile{display:none}
@media(max-width:640px){
  table.stocktbl{table-layout:fixed;width:100%}
  table.stocktbl .col-satuan,table.stocktbl .col-harga,table.stocktbl .col-nilai,table.stocktbl .col-aksi{display:none}
  table.stocktbl td.n{white-space:normal}
  table.stocktbl th:nth-child(1),table.stocktbl td:nth-child(1){width:20%}
  table.stocktbl th:nth-child(2),table.stocktbl td:nth-child(2){width:23%}
  table.stocktbl th:nth-child(4),table.stocktbl td:nth-child(4){width:20%}
  table.stocktbl th:nth-child(5),table.stocktbl td:nth-child(5){width:18%}
  table.rep th,table.rep td{padding:8px 5px}
  table.rep th{white-space:normal}
  table.rep{font-size:.78rem;table-layout:fixed;width:100%}
  table.rep td,table.rep td.n{overflow-wrap:anywhere;white-space:normal;overflow:hidden}
  .aksi-mobile{display:block;margin-top:6px}
  table.stocktbl th,table.stocktbl td{padding:8px 6px}
  table.stocktbl td.col-kode{font-size:.75rem;white-space:nowrap}
  table.stocktbl .stockact{padding:6px 8px;font-size:.75rem;white-space:normal;line-height:1.25}
}
@media(max-width:380px){.topbar{margin:0 -8px 10px;padding:2px 8px}}
.stockact{font-size:.6875rem;padding:4px 8px;min-height:32px}
.inactivebox{margin-top:12px}
.inactivebox summary{cursor:pointer;font-weight:650;color:var(--slate);font-size:.8125rem;padding:8px 0}
.filebtn{display:inline-grid;place-items:center;cursor:pointer}
/* Sidebar desktop berwarna */
.sidenav button{border-radius:12px;font-weight:550;color:var(--slate)}
.sidenav button svg{width:20px;height:20px}
.sidenav button.active{background:#D9E9FA;color:var(--brand);font-weight:700;box-shadow:inset 3px 0 0 #F5B301}
html[data-theme="dark"] .sidenav button.active{background:#1D2C52;color:#B9CBF7}
.sidenav .badge{background:var(--c-warn-bg);color:var(--c-warn)}
/* Login: foto plant halus + kartu sama bahasa */
.login-screen{position:relative}
.login-screen::before{content:'';position:absolute;inset:0;background:url('/assets/plant-hero.jpg') center/cover no-repeat;opacity:.28}
html[data-theme="dark"] .login-screen::before{opacity:.16}
.login-wrap{position:relative;z-index:1}
.login-card{border-radius:20px;box-shadow:var(--shadow-card)}
/* Desktop terpisah: hero sebaris, KPI lebar, biaya+utility bertumpuk penuh */
@media(min-width:1024px){
  .topbar{margin:0 -28px 14px;padding:2px 28px}
  .hero{padding:18px 22px}
  .hero h1{font-size:1.5rem}
  .kpi{min-height:112px;padding:14px}
  .kpi-num{font-size:1.625rem}
  .ubox{min-height:140px;padding:14px}
  .card{padding:16px 20px}
  .bottomnav{display:none}
}
@media(max-width:1023px){.sidebar{display:none}}
/* Motion premium ringan (better-motion/emil/animate): ease-out pendek,
   transisi bisa diinterupsi, frekuensi tinggi <=150ms, reduced-motion mati. */
:root{--ease-out:cubic-bezier(.2,0,0,1)}
button:active{transform:scale(.96)}
.screen.active>*{animation:essUp 240ms var(--ease-out) both}
.screen.active>*:nth-child(2){animation-delay:35ms}.screen.active>*:nth-child(3){animation-delay:70ms}
.screen.active>*:nth-child(4){animation-delay:105ms}.screen.active>*:nth-child(5){animation-delay:140ms}
.screen.active>*:nth-child(6){animation-delay:175ms}
@keyframes essUp{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:none}}
.kpi,.ubox,.mcard{transition:transform 150ms var(--ease-out),box-shadow 150ms var(--ease-out)}
@media(hover:hover){.kpi:hover,.ubox:hover,.mcard:hover{transform:translateY(-2px);box-shadow:0 6px 18px rgba(11,40,90,.10)}}
.sheet{animation:essSheet 280ms var(--ease-out) both}
@keyframes essSheet{from{opacity:0;transform:translateY(24px) scale(.99)}to{opacity:1;transform:none}}
.pop{animation:essPop 180ms var(--ease-out) both;transform-origin:top right}
@keyframes essPop{from{opacity:0;transform:scale(.97) translateY(-4px)}to{opacity:1;transform:none}}
@media(prefers-reduced-motion:reduce){.screen.active>*,.sheet,.pop{animation:none}button:active{transform:none}.kpi,.ubox,.mcard{transition:none}}
.seg3{flex-wrap:nowrap;flex:none}.seg3 button{white-space:nowrap;padding:0 10px}
.cardhead{flex-wrap:wrap;gap:8px}
table.rep caption{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
/* Pemakaian Utility mobile: 4 sejajar rapat seperti mockup v4/referensi
   owner (bukan 2x2). Desktop tidak berubah. Semua teks membungkus
   (wrap), tidak ada ellipsis/terpotong; track minmax(0,1fr) +
   min-width:0 agar tidak ada overflow horizontal di 360/390. */
.ubox-date::before{content:'· '}
@media(max-width:700px){
  .utilboxes{padding:12px 10px}
  .uboxes{grid-template-columns:repeat(4,minmax(0,1fr));gap:5px}
  .ubox{min-height:118px;padding:8px 6px;border-radius:12px;row-gap:3px;min-width:0}
  .ubox .kpi-ic{width:24px;height:24px}
  .ubox .kpi-ic svg{width:22px;height:22px}
  .ubox-name{font-size:.75rem;line-height:1.25;overflow-wrap:break-word}
  .ubox-big{font-size:.875rem;line-height:1.25;column-gap:3px;overflow-wrap:break-word}
  .ubox-big.padat{font-size:.8125rem}
  .ubox-big small{font-size:.625rem;line-height:1.3}
  .ubox-big.miss{font-size:.75rem}
  .ubox-sub{font-size:.6875rem;line-height:1.3;overflow-wrap:break-word}
  .ubox-date{display:block}
  .ubox-date::before{content:''}
  .utrend{font-size:.625rem;line-height:1.3;overflow-wrap:break-word}
  .utrend svg{width:11px;height:11px}
}
@media(max-width:380px){
  .ubox-big{font-size:.8125rem}
  .ubox-big.padat{font-size:.75rem}
}

/* ===== v1.10.0 perbaikan 90: nav, topbar, badge, stok, profil, monitoring ===== */
.bottomnav button{position:relative}
.bottomnav button span{white-space:nowrap;overflow-wrap:normal}
.bottomnav button.active::before{content:'';position:absolute;top:0;left:50%;transform:translateX(-50%);width:44px;max-width:62%;height:3px;border-radius:0 0 3px 3px;background:#F5B301;z-index:2}
.bottomnav button.center.active .circ{box-shadow:0 0 0 3px #F5B301,0 4px 10px rgba(0,38,140,.28)}
.topbar{min-height:52px;display:flex;align-items:center;gap:10px}
.topbar .mark-img{width:32px;height:32px;border-radius:9px;flex:none}
.topbar .brand{display:flex;align-items:center;gap:10px;flex:1;min-width:0}
.topbar .brand b{font-family:var(--font-display,inherit);font-size:.9375rem;font-weight:650;letter-spacing:-.01em;line-height:1.15;color:var(--brand,#0B4EA2);white-space:nowrap}
@media(max-width:359px){.topbar .brand b{font-size:.875rem;white-space:normal;text-wrap:balance;max-width:11ch}}
#bellBtn{position:relative}
#bellBtn .dot{position:absolute;top:4px;right:4px;min-width:18px;height:18px;padding:0 5px;display:grid;place-items:center;background:#D92D20;color:#fff;font-size:.6875rem;font-weight:700;line-height:1;font-variant-numeric:tabular-nums;white-space:nowrap;border-radius:999px;border:2px solid var(--card);pointer-events:none;box-sizing:border-box}
#bellBtn .dot[hidden]{display:none}
.segnav.seg4{display:grid;grid-template-columns:repeat(4,minmax(0,1fr))}
.segnav.seg4 button{white-space:nowrap;padding-inline:4px}
button.sumtile{text-align:left;font:inherit;cursor:pointer;width:100%}
button.sumtile .l,button.sumtile .v,button.sumtile .s{display:block}
.sideprofile{background:none;border:0;padding:0;text-align:left;cursor:pointer;font:inherit;color:inherit;display:block}
.sideprofile .who,.sideprofile .role{display:block}
.row .main strong{overflow-wrap:break-word}
.chart svg text{font-variant-numeric:tabular-nums}
.chart .chart-pt:focus{outline:none;stroke:var(--ink);stroke-width:2.5}
@media(max-width:1023px){
  .pop.pop-profile{position:fixed;left:12px;right:12px;top:auto;bottom:calc(76px + env(safe-area-inset-bottom));width:auto;max-width:none;border-radius:18px;box-shadow:var(--shadow-pop,0 18px 44px rgba(2,20,60,.28));overscroll-behavior:contain;animation:essSheet .22s ease-out}
}
@media(max-width:640px){
  table.stocktbl,table.stocktbl tbody{display:block;width:100%}
  table.stocktbl thead{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
  table.stocktbl tr{display:grid;gap:2px 12px;padding:12px 2px;grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"nama kelas" "kode stok" "aksi buffer";border-bottom:1px solid var(--line)}
  table.stocktbl td{display:block;border:0;padding:0;overflow:visible;white-space:normal;overflow-wrap:break-word;width:auto!important;max-width:none}
  table.stocktbl .col-nama{grid-area:nama;font-size:.875rem;font-weight:650;line-height:1.35;overflow-wrap:break-word}
  table.stocktbl .col-kode{grid-area:kode;color:var(--slate,#475569);font-size:.75rem;font-variant-numeric:tabular-nums;overflow-wrap:break-word;white-space:normal}
  table.stocktbl .col-kelas{grid-area:kelas;justify-self:end;align-self:start}
  table.stocktbl .col-stok{grid-area:stok;justify-self:end;text-align:right;font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}
  table.stocktbl .col-buffer{grid-area:buffer;justify-self:end;text-align:right;color:var(--slate,#475569);font-size:.75rem;font-variant-numeric:tabular-nums;white-space:nowrap}
  table.stocktbl .col-buffer::before{content:'Buffer '}
  table.stocktbl .col-aksi{grid-area:aksi;justify-self:start}
  table.stocktbl .col-satuan,table.stocktbl .col-harga,table.stocktbl .col-nilai{display:none}
  table.stocktbl .stockact{min-height:44px}
  /* v1.13.0: kolom aksi (Atur/Nonaktifkan) wajib terlihat di mobile;
     aturan lama display:none mengalahkan grid aksi. */
  table.stocktbl .col-aksi{display:block}
}
@media(min-width:641px){
  /* v1.13.0: tabel stok muat desktop tanpa geser, aksi terlihat. */
  table.stocktbl{table-layout:fixed;width:100%}
  table.stocktbl td{white-space:normal;overflow-wrap:break-word}
  table.stocktbl th:nth-child(1),table.stocktbl td:nth-child(1){width:11%}
  table.stocktbl th:nth-child(2),table.stocktbl td:nth-child(2){width:23%}
  table.stocktbl th:nth-child(3),table.stocktbl td:nth-child(3){width:7%}
  table.stocktbl th:nth-child(4),table.stocktbl td:nth-child(4){width:11%}
  table.stocktbl th:nth-child(5),table.stocktbl td:nth-child(5){width:10%}
  table.stocktbl th:nth-child(6),table.stocktbl td:nth-child(6){width:11%}
  table.stocktbl th:nth-child(7),table.stocktbl td:nth-child(7){width:9%}
  table.stocktbl th:nth-child(8),table.stocktbl td:nth-child(8){width:8%}
  table.stocktbl th:nth-child(9),table.stocktbl td:nth-child(9){width:10%}
}
.hero{background:linear-gradient(90deg,var(--card) 58%,transparent 96%),url('/assets/plant-hero.jpg') right center/cover no-repeat,var(--card)}
html[data-theme="dark"] .hero{background:linear-gradient(90deg,var(--card) 60%,rgba(11,18,32,.62) 96%),url('/assets/plant-hero.jpg') right center/cover no-repeat,var(--card)}
/* ===== v1.11.0 Kartu Biaya ramping + Laporan gaya ORS =====
   diagram-design: deletion, densitas 4/10, satu aksen emas, bar kategori
   hari (bukan garis interpolasi), label langsung tanpa legenda, hairline
   bukan bayangan di dalam kartu, token ESS (bukan skin default skill). */
.costcard{padding:14px 16px}
.costhead{margin-bottom:10px;flex-wrap:nowrap}.costhead .kpi-ic{width:36px;height:36px;flex:none;margin:0}.costhead .grow{flex:1 1 auto;min-width:0}.cost-badge{font-size:.6875rem;padding:0 8px}
.costgrid{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(0,1fr);gap:16px;align-items:start}
.cost-col{min-width:0}
.cost-col .cl{font-size:.75rem;color:var(--muted);font-weight:500;line-height:1.35;white-space:nowrap}
.cost-amt{font-size:1.25rem;font-weight:750;line-height:1.25;font-variant-numeric:tabular-nums;white-space:nowrap}
.cost-amt.padat{font-size:1.0625rem}
.cost-amt2{font-size:1rem;font-weight:700;line-height:1.25;font-variant-numeric:tabular-nums;white-space:nowrap}
.cost-amt2.padat{font-size:.875rem}
.cost-col .cs{font-size:.75rem;color:var(--muted);line-height:1.35;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.cost-trend-label{font-size:.75rem;font-weight:600;color:var(--ink);line-height:1.35;margin-top:10px;white-space:nowrap}
.cost-bars{display:block;width:100%;height:36px;margin-top:2px}
.cost-axis{display:flex;justify-content:space-between;font-size:.6875rem;color:var(--muted);line-height:1.3}
.cost-empty{font-size:.75rem;color:var(--muted);line-height:1.4;margin-top:6px}
.ringwrap{display:grid;justify-items:start;gap:0}
.ring{width:48px;height:48px;flex:none}
.ring-label{width:48px;text-align:center;font-size:.625rem;color:var(--muted);line-height:1.25}
.cost-second{border-top:1px solid var(--line);margin-top:6px;padding-top:6px}
.cost-detail-link{display:inline-flex;align-items:center;gap:2px;min-height:44px;margin:-14px 0 -18px;padding:8px 0;color:var(--link);font-size:.75rem;font-weight:600;background:none;border:0;cursor:pointer}
.cost-detail-link svg{width:14px;height:14px;color:var(--muted)}
/* Laporan: satu periode, narasi -> hero -> strip -> komposisi -> tren */
.lap-controls{display:flex;flex-wrap:wrap;gap:10px;align-items:end;margin:0 0 6px}
.lap-controls .field{flex:1 1 180px;max-width:280px;margin:0}
.lap-basis{font-size:.8125rem;color:var(--muted);line-height:1.45;margin:0 0 12px}
.lap-narasi{font-size:1rem;line-height:1.55;font-weight:600;color:var(--ink);margin:0 0 14px;max-width:72ch}
.lap-hero{border-top:2px solid var(--gold);padding-top:12px;margin-bottom:12px}
.lap-hero .l{font-size:.75rem;font-weight:650;letter-spacing:.04em;text-transform:uppercase;color:var(--muted)}
.lap-hero .v{font-size:2rem;font-weight:780;line-height:1.15;font-variant-numeric:tabular-nums;color:var(--ink);white-space:nowrap}
.lap-hero .v.padat{font-size:1.625rem}
.lap-delta{font-size:.875rem;font-weight:650;color:var(--ink);white-space:nowrap}
.lap-hero .s{font-size:.8125rem;color:var(--muted);line-height:1.45;margin-top:2px}
.lap-duo{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(0,1fr);gap:12px;margin-bottom:12px}
.lap-angka{border-top:1px solid var(--line);padding-top:10px;min-width:0}
.lap-angka .l{font-size:.75rem;color:var(--muted);font-weight:550;line-height:1.35}
.lap-angka .v{font-size:1.125rem;font-weight:750;line-height:1.3;font-variant-numeric:tabular-nums;white-space:nowrap}
.lap-angka .v.padat{font-size:1rem}
.lap-angka .s{font-size:.75rem;color:var(--muted);line-height:1.4}
.lap-strip{font-size:.8125rem;line-height:1.5;color:var(--ink);background:var(--surface);border-radius:12px;padding:10px 12px;margin:0 0 4px}
.lap-strip b{font-weight:700}
.komp-row{padding:10px 0;border-top:1px solid var(--line)}
.komp-row:first-of-type{border-top:0}
.komp-top{display:flex;justify-content:space-between;gap:12px;align-items:baseline}
.komp-name{font-size:.875rem;font-weight:650;color:var(--ink);min-width:0}
.komp-usage{font-size:.8125rem;color:var(--muted);font-variant-numeric:tabular-nums;white-space:nowrap}
.komp-cost{text-align:right;flex:none}
.komp-cost .amt{font-size:.9375rem;font-weight:750;font-variant-numeric:tabular-nums;white-space:nowrap}
.komp-cost .share{font-size:.75rem;color:var(--muted);font-variant-numeric:tabular-nums}
.komp-bar{height:5px;border-radius:999px;background:var(--line);margin-top:6px;overflow:hidden}
.komp-bar i{display:block;height:100%;border-radius:999px;background:var(--chart-bar)}
.komp-sub{font-size:.75rem;color:var(--muted);line-height:1.45;margin-top:4px;font-variant-numeric:tabular-nums}
.lap-spare-head{display:flex;flex-wrap:wrap;gap:6px 14px;align-items:baseline;margin-bottom:4px}
.lap-spare-head .v{font-size:1.375rem;font-weight:780;font-variant-numeric:tabular-nums;white-space:nowrap}
.lap-note{font-size:.8125rem;color:var(--muted);line-height:1.5;margin:6px 0 0}
.lap-export{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
.lap-export .lap-export-label{font-size:.875rem;font-weight:650;color:var(--ink);margin-right:auto}
@media(min-width:1024px){
  .lap-duo{max-width:720px}
  .lap-hero .v{font-size:2.375rem}
  .komp-grid{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:0 32px}
  .lap-cols{display:grid;grid-template-columns:minmax(0,1.2fr) minmax(0,1fr);gap:16px;align-items:start}
}
/* ===== v1.12.0 Laporan pola ORS premium =====
   diagram-design: deletion, satu aksen, legenda strip bawah, hairline;
   better-typography: hanya 400/500/600, tabular-nums, tidak bold semua. */
.ors-kel{margin-bottom:8px}.ors-per{margin-bottom:12px}
.ors-filter{padding:14px 16px}
.ors-cardtitle{font-size:.9375rem;font-weight:600;margin:0 0 10px;color:var(--ink)}
.ors-fgrid{display:grid;grid-template-columns:1fr 1fr;gap:10px 14px}
.ors-fgrid .field{margin:0}.ors-fgrid label{font-size:.8125rem;font-weight:500}
.ors-fgrid input,.ors-fgrid select{font-size:1rem}
.ors-note{font-size:.75rem;font-weight:400;color:var(--muted);line-height:1.5;margin:10px 0 0}
.ors-main{padding:14px 16px}
.ors-exportbar{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-bottom:10px}
.ors-exportlabel{font-size:.9375rem;font-weight:600;color:var(--ink);margin-right:auto}
.ors-twrap{overflow-x:auto;-webkit-overflow-scrolling:touch;border:1px solid var(--line);border-radius:12px}
table.ors{border-collapse:collapse;width:100%;font-size:.8125rem;font-weight:400;color:var(--ink)}
table.ors th{background:#0E7C86;color:#fff;font-weight:600;font-size:.75rem;line-height:1.3;text-align:center;padding:8px 10px;white-space:nowrap;cursor:pointer;position:sticky;top:0}
html[data-theme="dark"] table.ors th{background:#0B5560}
table.ors td{padding:7px 8px;border-top:1px solid var(--line);white-space:nowrap;font-variant-numeric:tabular-nums;text-align:right}
table.ors td.l,table.ors th.l{text-align:left}
table.ors td.c{text-align:center}
table.ors tbody tr:nth-child(even){background:var(--field)}
table.ors tbody tr:hover{background:var(--accent-soft)}
table.ors tfoot td{font-weight:600;border-top:2px solid var(--line);background:var(--surface)}
table.ors td.dev-ok{color:#137333;font-weight:600}
table.ors td.dev-bad{color:#C5221F;font-weight:600}
html[data-theme="dark"] table.ors td.dev-ok{color:#7FD69A}
html[data-theme="dark"] table.ors td.dev-bad{color:#FF9D97}
table.ors td.future{color:var(--muted)}
table.ors td.rowhead{text-align:left;font-weight:500}
.ors-chartcard{padding:14px 16px}
.ors-charttitle{font-size:.9375rem;font-weight:600;text-align:left;margin:0 0 8px;color:var(--ink)}
.ors-chart{width:100%}.ors-chart svg{display:block;width:100%;height:auto}
.ors-legend{display:flex;flex-wrap:wrap;gap:6px 18px;justify-content:center;font-size:.75rem;color:var(--muted);margin-top:6px}
.ors-legend i{display:inline-block;width:12px;height:12px;border-radius:3px;margin-right:6px;vertical-align:-1px}
.ors-legend .ln{display:inline-block;width:18px;height:0;border-top:2px solid #C5221F;margin-right:6px;vertical-align:middle}
@media(min-width:1024px){
  .ors-fgrid{grid-template-columns:repeat(4,minmax(0,1fr))}
  table.ors{font-size:.78125rem}
  table.ors td,table.ors th{padding:6px 6px}
}
.ors-fgrid input,.ors-fgrid select{width:100%;min-width:0;box-sizing:border-box}
@media(max-width:640px){
  .ors-main,.ors-filter,.ors-chartcard{padding:12px}
  table.ors{font-size:.78125rem}
  table.ors td:first-child,table.ors th:first-child{position:sticky;left:0;background:var(--card);z-index:1}
  table.ors th:first-child{background:#0E7C86}
  html[data-theme="dark"] table.ors th:first-child{background:#0B5560}
  .ors-exportbar .btn{flex:1 1 auto}
}
@media print{
  .ors-kel,.ors-per,.ors-filter,.ors-exportbar{display:none!important}
  .ors-twrap{overflow:visible}
}
@media(max-width:380px){
  .costgrid{gap:12px}
  .cost-amt{font-size:1.125rem}
  .lap-hero .v{font-size:1.75rem}
  .lap-angka .v{font-size:1rem}
}
/* ===== v1.25.0 Layout mobile satu layar HP (owner 16 Des 04:15 WITA) =====
   Navbar fixed menempel dasar viewport; konten terakhir berhenti di atas
   navbar dengan jarak aman, tanpa ruang kosong berlebih di bawah form.
   Screenshot bukti/dokumentasi: viewport 390x844, bukan full-page. */
@media(max-width:1023px){
  main{padding-bottom:calc(80px + env(safe-area-inset-bottom))}
  #utilityForm{padding-bottom:8px}
  .bottomnav{height:calc(66px + env(safe-area-inset-bottom));min-height:calc(66px + env(safe-area-inset-bottom));box-sizing:border-box}
  .bottomnav button{min-height:58px;padding-bottom:6px}
  .bottomnav button.center{margin-top:-14px;min-height:66px;padding-bottom:5px}
  .stickybar{bottom:calc(74px + env(safe-area-inset-bottom))}
}
</style>

</head>
<body>
<div id="splash" aria-hidden="true" hidden>
  <video id="splashVideo" muted autoplay playsinline preload="none"></video>
  <button class="skip" type="button">Lewati</button>
</div>
<script>
/* Splash SETELAH LOGIN saja (owner 14 Des 2026): mobile video vertikal
   baru, desktop video horizontal lama dipercepat; semua tanpa suara
   (audio track di-strip + muted). Sekali per sesi login, bisa dilewati,
   reduced-motion dihormati, tidak menahan operator. */
window.__essSplash=function(){
  var sp=document.getElementById('splash'),v=document.getElementById('splashVideo');
  if(!sp||!v||sp.dataset.done)return;
  var reduce=window.matchMedia&&window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var seen=false;try{seen=sessionStorage.getItem('ess-splash-login')==='1'}catch(e){}
  if(reduce||seen){sp.remove();return}
  try{sessionStorage.setItem('ess-splash-login','1')}catch(e){}
  sp.dataset.done='1';
  var dark=document.documentElement.dataset.theme==='dark';
  var vert=window.matchMedia&&window.matchMedia('(max-width:820px)').matches;
  if(dark)sp.classList.add('dark');
  if(vert)sp.classList.add('vert');
  v.muted=true;v.volume=0;
  v.poster='/assets/splash-'+(vert?'v-':'')+(dark?'dark':'light')+'-poster.jpg';
  v.src='/assets/splash-'+(vert?'v-':'')+(dark?'dark':'light')+'.mp4';
  sp.hidden=false;
  var done=false;
  function finish(){if(done)return;done=true;document.removeEventListener('keydown',onKey,true);
    try{v.pause()}catch(e){}
    sp.classList.add('gone');setTimeout(function(){sp.remove()},420)}
  function onKey(e){if(e.key==='Escape'||e.key==='Enter'||e.key===' '){e.preventDefault();finish()}}
  sp.addEventListener('click',function(){finish()});
  document.addEventListener('keydown',onKey,true);
  v.addEventListener('ended',finish);
  v.addEventListener('error',finish);
  var p=v.play();if(p&&p.catch)p.catch(finish);
  setTimeout(finish,vert?5600:4200);
};
</script>
<script>
if('serviceWorker' in navigator){window.addEventListener('load',function(){navigator.serviceWorker.register('/sw.js').catch(function(){})})}
</script>
<div class="login-screen" id="loginScreen">
  <div class="login-wrap">
    <img class="logo-img login-logo" src="/assets/icons/logo-login-360.png" alt="ESS — Engineering Smart System" width="360" height="182" fetchpriority="high" decoding="async">
    <section class="login-card" aria-labelledby="loginTitle">
      <h2 id="loginTitle">Masuk</h2>
      <form id="loginForm" novalidate>
        <div class="field"><label for="username">NIK</label>
          <input id="username" type="text" inputmode="numeric" autocomplete="username" autocapitalize="none" spellcheck="false" placeholder="NIK"></div>
        <div class="field"><label for="pass">Kata sandi</label>
          <div class="passwrap"><input id="pass" type="password" autocomplete="current-password" placeholder="Kata sandi">
          <button class="eyebtn" type="button" id="eyeBtn" aria-label="Lihat kata sandi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg></button></div></div>
        <button class="btn block" id="loginBtn" type="submit">Masuk</button>
        <button class="link" type="button" id="forgotBtn" aria-expanded="false" aria-controls="forgotPanel">Lupa kata sandi?</button>
        <div id="forgotPanel" hidden>
          <p class="hint">Hubungi Administrator untuk kata sandi baru.</p>
        </div>
        <div class="msg" id="loginMsg" role="alert"></div>
      </form>
    </section>
  </div>
</div>
<div class="app shell" id="app">
  <aside class="sidebar" aria-label="Navigasi utama">
    <div class="brandrow"><img class="logo-img side-logo" data-src="/assets/icons/logo-horizontal-336.png" alt="ESS — Engineering Smart System" width="336" height="69"><button class="iconbtn mlauto" id="collapseBtn" type="button" aria-label="Ciutkan navigasi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 18-6-6 6-6"/></svg></button></div>
    <nav class="nav sidenav" id="sideNav" aria-label="Navigasi samping ESS"></nav>
    <div class="sidefoot"><div><button type="button" class="sideprofile" id="sideProfile" aria-haspopup="dialog" aria-expanded="false"><b class="who"></b><span class="role"></span></button>
      <button class="btn secondary small" data-logout type="button">Keluar</button></div></div>
  </aside>
  <div class="flex1">
    <main>
      <div class="topbar">
        <img class="mark-img" data-src="/assets/icons/icon-192.png" alt="" width="32" height="32">
        <div class="brand"><b>Engineering Smart System</b></div>
        <div class="hdr-actions">
          <button class="iconbtn" id="searchBtn" type="button" aria-label="Pencarian" aria-haspopup="dialog" aria-expanded="false" aria-controls="popPanel"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg></button>
          <button class="iconbtn" id="bellBtn" type="button" aria-label="Perlu perhatian" aria-haspopup="dialog" aria-expanded="false" aria-controls="popPanel"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10.268 21a2 2 0 0 0 3.464 0"/><path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .738-1.674C19.41 13.967 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.967-2.738 7.326"/></svg><span class="dot" id="bellDot" hidden aria-hidden="true">0</span></button>
        </div>
      </div>
      <div class="pop" id="popPanel" role="dialog" aria-label="Panel" hidden></div>
      <section class="screen" data-screen="beranda">
        <div class="hero">
          <div class="hero-top"><p class="crumb" id="crumbDate"></p></div>
          <h1 id="greetTitle">Selamat pagi</h1>
        </div>
        <div class="msg" id="homeMsg" role="status" aria-live="polite"></div>
        <div class="kpis" id="kpiRow" aria-label="Indikator utama"></div>
        <div class="grid">
          <section class="card costcard" aria-label="Biaya sparepart">
            <div class="costhead"><span class="kpi-ic lg cat-stok" id="costIcon"></span><div class="grow"><h2>Biaya Sparepart</h2><div class="sub" id="costMonth"></div></div><span class="cost-badge" id="costPill" hidden></span></div>
            <div id="costBody"></div>
          </section>
          <section class="card utilboxes" aria-label="Pemakaian utility">
            <div class="utilhead"><div class="ttl"><span class="kpi-ic lg cat-util" id="utilHeadIcon"></span><h2>Pemakaian Utility</h2></div>
            <div class="seg3" role="group" aria-label="Periode utility" id="utilPeriod">
              <button type="button" data-period="today" aria-pressed="true" aria-label="Hari ini">Hari</button>
              <button type="button" data-period="week" aria-pressed="false" aria-label="Minggu ini">Minggu</button>
              <button type="button" data-period="month" aria-pressed="false" aria-label="Bulan ini">Bulan</button>
            </div></div>
            <div class="uboxes" id="uboxList"><div class="skel"></div><div class="skel"></div><div class="skel"></div><div class="skel"></div></div>
          </section>
        </div>
        <section class="card alertcard" id="alertCard" aria-label="Peringatan operasional">
          <div class="alerthead"><span class="kpi-ic md cat-warn" id="alertIcon"></span><h2>Peringatan</h2><span class="cnt" id="alertCount" hidden></span><button class="link" type="button" id="attnLine" data-go="peringatan">Perlu perhatian<span id="alertChev"></span></button></div>
          <div id="alertList"></div>
        </section>
      </section>
      <section class="screen" data-screen="monitoring">
        <div class="pagehead"><div><h1>Monitoring</h1></div></div>
        <div class="segnav seg4" role="group" aria-label="Bagian monitoring" id="monTabs">
          <button type="button" data-mon="ringkasan" aria-pressed="true">Ringkasan</button>
          <button type="button" data-mon="utility" aria-pressed="false">Utility</button>
          <button type="button" data-mon="kalibrasi" aria-pressed="false">Kalibrasi</button>
          <button type="button" data-mon="sparepart" aria-pressed="false">Sparepart</button>
        </div>
        <div id="monRingkasan">
        <div class="sumstrip" id="monRingSum"></div>
        <div class="card"><div class="cardhead"><div><h2>Biaya utility 7 hari</h2></div>
        <button class="link" type="button" data-mon-go="utility">Detail utility</button></div>
        <div class="chart" id="monRingChart"></div><p class="caption" id="monRingCaption"></p></div>
        </div>
        <div id="monUtility" hidden>
        <div class="alert" id="limitAlert" role="alert" hidden></div>
        <div class="card">
          <div class="cardhead"><div><h2>Pemakaian utility</h2></div>
          <div class="seg3" role="group" aria-label="Rentang tren" id="trendRange">
            <button type="button" data-days="7" aria-pressed="true">7 hari</button>
            <button type="button" data-days="14" aria-pressed="false">14 hari</button>
            <button type="button" data-days="30" aria-pressed="false">30 hari</button>
          </div></div>
          <div class="mcards" id="meterCards"></div>
        <div class="btnrow mt12"><button class="btn secondary small" type="button" data-go="utility-riwayat">Riwayat pemakaian</button><button class="btn small" type="button" id="monInputUtil" data-go="utility-input">Input utility</button></div>
        </div>
        <div class="card">
          <h2 id="trendTitle">Tren 7 hari</h2>
          <div class="chart" id="trendBox"></div>
        </div>
        </div>
        <div id="monKalibrasi" hidden>
        <div class="card">
          <div class="cardhead"><div><h2>Kalibrasi</h2></div>
          <button class="link" type="button" data-go="kalibrasi">Lihat jadwal</button></div>
          <div class="sumstrip" id="monCalSum"></div>
          <div class="hist" id="monCalList"></div>
        </div>
        </div>
        <div id="monSparepart" hidden>
        <div class="sumstrip" id="monSpareSum"></div>
        <div class="card">
          <div class="cardhead"><div><h2>Pengambilan & Pemakaian sparepart</h2></div>
          <div class="seg3" role="group" aria-label="Rentang pengambilan & pemakaian" id="freqRange">
            <button type="button" data-days="30" aria-pressed="false">30 hari</button>
            <button type="button" data-days="90" aria-pressed="true">90 hari</button>
            <button type="button" data-days="0" aria-pressed="false">Semua</button>
          </div></div>
          <div class="hist" id="monFreqList"></div>
        </div>
        <div class="card"><div class="cardhead"><div><h2>Stok perlu perhatian</h2></div>
        <button class="link" type="button" data-go="sparepart">Lihat stok</button><button class="link" type="button" data-go="sparepart-riwayat">Riwayat pengambilan & pemakaian</button></div>
        <div class="hist" id="monSpareList"></div></div>
        </div>
      </section>
      <section class="screen" data-screen="utility-input">
        <div class="pagehead"><div><h1>Input Utility</h1></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="monitoring">Monitoring</button><button type="button" data-go="utility-input" aria-current="page">Input Utility</button><button type="button" data-go="utility-riwayat">Riwayat Pemakaian</button></nav>
        <div class="msg warn" id="uDupMsg" role="status" aria-live="polite"></div>
        <div class="card lockedcard" id="utilityLocked" hidden><p class="sub">Peran Anda tidak menginput utility.</p></div>
        <form id="utilityForm" novalidate>
            <div class="card mb12">
              <div class="ctxgrid">
                <div class="field nomargin"><label for="udate">Tanggal <span class="req" aria-hidden="true">*</span></label><input id="udate" type="date" aria-required="true"></div>
                <div class="field nomargin"><label for="utime">Waktu <span class="req" aria-hidden="true">*</span></label><input id="utime" type="time" aria-required="true"></div>
              </div>
              <p class="hint mt8" id="uRecorder"></p>
              <p class="req-legend"><span class="req" aria-hidden="true">*</span> wajib diisi.</p>
            </div>
            <div id="uFields"></div>
            <div class="msg" id="uMsg" role="status" aria-live="polite"></div>
            <div class="preview" id="uPreview"></div>
          </form>
      </section>
      <section class="screen" data-screen="utility-riwayat">
        <div class="pagehead"><div><h1>Riwayat Utility</h1></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="monitoring">Monitoring</button><button type="button" data-go="utility-input">Input Utility</button><button type="button" data-go="utility-riwayat" aria-current="page">Riwayat Pemakaian</button></nav>
        <div class="card" id="uHistoryCard"><h2>Riwayat pembacaan</h2>
          <div class="field search"><label for="uSearch">Cari riwayat</label><input id="uSearch" type="search" placeholder="Nama meter atau tanggal"></div>
          <div class="hist" id="uHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="uMore" hidden>Tampilkan lebih banyak</button></div>
      
      </section>
      <section class="screen" data-screen="poc">
        <div class="pagehead"><div><h1>POC</h1></div></div>
        <div class="card"><div class="cardhead"><div><h2>Hasil produksi</h2></div></div>
          <div id="pocSummary"></div></div>
        <div class="card lockedcard" id="pocRoleNote" hidden><p class="sub">Peran Anda tidak menginput POC.</p></div>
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
        <div class="card"><h2>Riwayat</h2><div class="hist" id="pHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="pMore" hidden>Tampilkan lebih banyak</button></div>
      </section>
      <section class="screen" data-screen="gas-line">
        <div class="pagehead"><div><h1>Ganti Line Gas</h1></div></div>
        <div class="card"><p class="info-line" id="glLearn" style="margin:0"></p></div>
        <div class="card">
          <form id="gasLineForm" novalidate>
            <p class="info-line">Pengecek: <b id="glName"></b></p>
            <p class="info-line" id="glLastCheck"></p>
            <div class="field"><label>Arah ganti</label>
              <div class="segline" role="group" aria-label="Arah ganti line">
                <button type="button" data-gldir="AB" aria-pressed="true">A → B</button>
                <button type="button" data-gldir="BA" aria-pressed="false">B → A</button>
              </div></div>
            <div class="grid2">
              <div class="field"><label for="glMeter">Meter sekarang, m³ *</label><input id="glMeter" type="text" inputmode="decimal" placeholder="Angka meter saat ganti"></div>
              <div class="field"><label for="glPressure">Pressure, BAR</label><input id="glPressure" type="text" inputmode="decimal" placeholder="Contoh: 3,8"></div>
              <div class="field"><label for="glAt">Waktu ganti</label><input id="glAt" type="datetime-local"></div>
              <div class="field"><label for="glNote">Catatan</label><input id="glNote" type="text" maxlength="300" placeholder="Bila ada"></div>
            </div>
            <div class="field"><label>Kondisi tabung 1–10</label>
              <div class="tubegrid" id="glTubes"></div></div>
            <div class="field"><label for="glPhoto">Foto (opsional)</label><input id="glPhoto" type="file" accept="image/*" capture="environment"><img id="glPhotoPrev" alt="Pratinjau foto ganti line" style="max-width:100%;border-radius:12px;margin-top:8px" hidden></div>
            <div class="actions"><button class="btn block" type="submit" id="glSaveBtn">Catat ganti line</button></div>
            <div class="actions" id="glShareWrap" hidden><button class="btn block secondary" type="button" id="glShareBtn">Share ke grup</button></div>
            <div class="msg" id="glMsg" role="status" aria-live="polite"></div>
          </form>
        </div>
        <div class="card"><h2>Data segmen</h2><div class="hist" id="glSegments"></div></div>
      </section>
      <section class="screen" data-screen="sparepart">
        <div class="pagehead"><div><h1>Stok Sparepart</h1><div class="sub">Stok Gudang 4000.</div></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="sparepart" aria-current="page">Stok</button><button type="button" data-go="sparepart-input">Input Stok</button><button type="button" data-go="sparepart-pakai">Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-riwayat">Riwayat Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-baru">Permintaan Baru</button></nav>
        <div class="segnav" role="group" aria-label="Saringan stok" id="stockFilterSeg"><button type="button" data-sf="semua" aria-pressed="true">Semua</button><button type="button" data-sf="fast" aria-pressed="false">Fast</button><button type="button" data-sf="slow" aria-pressed="false">Slow</button><button type="button" data-sf="critical" aria-pressed="false">Critical</button><button type="button" data-sf="habis" aria-pressed="false">Stok habis</button><button type="button" data-sf="menipis" aria-pressed="false">Stok menipis</button><button type="button" data-sf="nonaktif" aria-pressed="false">Nonaktif</button></div>
        <div class="sumstrip" id="stockSum"></div>
        <div class="card"><div class="cardhead"><div><h2>Stok material</h2><div class="sub" id="stockCount"></div></div></div>
          <div class="field search"><label for="stockSearch">Cari stok</label><input id="stockSearch" type="search" placeholder="Contoh: G5102326 atau gerinda"></div>
          <div class="repwrap" id="stockTable"></div>
          <div class="msg" id="stockMsg" role="status" aria-live="polite"></div>
          <details class="inactivebox" id="inactiveBox" hidden><summary id="inactiveSummary">Material nonaktif</summary>
          <div class="hist" id="inactiveList"></div></details></div>
        <div class="card" id="stockImportCard" hidden>
          <div class="cardhead"><div><h2>Impor stok tim sparepart</h2><div class="sub">Excel: Kode Material, Nama, Stok, Buffer, Harga. Stok = stok akhir hasil opname (bukan tambah).</div></div></div>
          <div class="btnrow">
            <button class="btn secondary small" type="button" id="stockTplBtn">Unduh template Excel</button>
            <label class="btn secondary small filebtn" for="stockCsvFile">Pilih berkas Excel</label>
            <input id="stockCsvFile" type="file" accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" hidden>
          </div>
          <div class="field mt12"><label for="stockImportReason">Alasan impor <span class="req">*</span></label><input id="stockImportReason" type="text" maxlength="300" placeholder="Contoh: hasil opname gudang 13 Des"></div><div id="stockImportPreview"></div>
          <div class="btnrow mt12"><button class="btn small" type="button" id="stockImportBtn" disabled>Kirim impor stok</button></div>
          <div class="msg" id="stockImportMsg" role="status" aria-live="polite"></div>
          <div id="stockImportResult"></div>
        </div>
      
      </section>
      <section class="screen" data-screen="sparepart-input">
        <div class="pagehead"><div><h1>Input Stok</h1></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="sparepart">Stok</button><button type="button" data-go="sparepart-input" aria-current="page">Input Stok</button><button type="button" data-go="sparepart-pakai">Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-riwayat">Riwayat Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-baru">Permintaan Baru</button></nav>
        <div class="card lockedcard" id="stockInLocked" hidden><p class="sub">Peran Anda tidak menginput stok.</p></div>
        <div class="card" id="stockInCard" hidden>
          <div class="cardhead"><div><h2>Barang masuk</h2></div></div>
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
                <input id="siQty" type="text" inputmode="decimal" autocomplete="off" placeholder="0"></div>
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
          <h2 class="subhead">Penyesuaian stok</h2>
          <p class="sub mb12">Samakan stok dengan hasil hitung fisik.</p>
          <form id="stockAdjForm" novalidate>
            <div class="grid2">
              <div class="field full"><label for="adjMatSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="adjMatSearch" type="search" autocomplete="off" placeholder="Ketik kode atau nama material">
                <div class="combo-list" id="adjMatList" hidden></div></div>
                <p class="hint" id="adjMatInfo">Ketik minimal 2 huruf, lalu pilih material.</p></div>
              <div class="field"><label for="adjStock">Stok hasil opname</label>
                <input id="adjStock" type="text" inputmode="decimal" autocomplete="off" placeholder="0"></div>
              <div class="field"><label for="adjUnit">Satuan</label>
                <div class="lockwrap"><input id="adjUnit" type="text" readonly value="—" aria-label="Satuan dari master material, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div></div>
              <div class="field full"><label for="adjReason">Alasan penyesuaian <span class="req">*</span></label>
                <input id="adjReason" type="text" maxlength="300" placeholder="Contoh: hasil opname gudang"></div>
            </div>
            <div class="actions"><button class="btn block" type="submit" id="stockAdjBtn">Simpan penyesuaian stok</button></div>
            <div class="msg" id="adjMsg" role="status" aria-live="polite"></div>
          </form>
          <h2 class="subhead">Riwayat barang masuk</h2>
          <div class="hist" id="stockInHistory"><p class="empty">Memuat…</p></div>
        </div>
        
      </section>
      <section class="screen" data-screen="sparepart-pakai">
        <div class="pagehead"><div><h1>Pengambilan & Pemakaian Sparepart</h1></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="sparepart">Stok</button><button type="button" data-go="sparepart-input">Input Stok</button><button type="button" data-go="sparepart-pakai" aria-current="page">Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-riwayat">Riwayat Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-baru">Permintaan Baru</button></nav>
        <div class="card lockedcard" id="issueLocked" hidden><p class="sub">Peran Anda tidak membuat pengambilan & pemakaian sparepart.</p></div>
        <div class="card" id="issueCard">
          <div class="cardhead"><div><h2>Pengambilan & pemakaian baru</h2></div></div>
          <form id="issueForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="issueDate">Tanggal</label><input id="issueDate" type="date"></div>
              <div class="field"><label for="issueTime">Waktu</label><input id="issueTime" type="time"></div>
              <div class="field"><label for="issueMachine">Mesin <span class="req">*</span></label>
                <div class="combo"><input id="issueMachine" type="search" autocomplete="off" placeholder="Ketik untuk mencari mesin">
                <div class="combo-list" id="issueMachineList" hidden></div></div>
                <p class="hint">Pilih dari daftar mesin.</p></div>
              <div class="field"><label for="issueLine">Line <span class="req">*</span></label>
                <select id="issueLine"><option value="">Pilih line</option></select></div>
              <div class="field full"><label for="matSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="matSearch" type="search" autocomplete="off" placeholder="Kode atau nama material">
                <div class="combo-list" id="matList" hidden></div></div>
                <p class="hint" id="matInfo">Ketik minimal 2 huruf, lalu pilih material.</p><div class="stockwarn" id="matStockWarn" role="alert" hidden></div></div>
              <div class="field"><label for="qty">Jumlah <span class="req">*</span></label>
                <input id="qty" type="text" inputmode="decimal" autocomplete="off" placeholder="0"></div>
              <div class="field"><label for="matUnit">Satuan</label>
                <div class="lockwrap"><input id="matUnit" type="text" readonly value="—" aria-label="Satuan dari master material, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div>
                </div>
              <div class="field"><label>Nilai pengambilan & pemakaian</label><div class="totalbox num" id="matTotal">—</div></div>
              <div class="field"><label for="issueReceiver">Pengambil</label>
                <div class="lockwrap"><input id="issueReceiver" type="text" readonly value="—" aria-label="Pengambil otomatis dari akun login, tidak bisa diubah">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg></div>
                </div>
              <div class="field" id="issueScmWrap" hidden><label class="checkrow" for="issueScm"><input id="issueScm" type="checkbox"> Catat untuk SCM</label>
                <p class="hint">Atas nama SCM.</p></div>
              <div class="field"><label for="reason">Alasan pengambilan & pemakaian <span class="req">*</span></label>
                <input id="reason" type="text" maxlength="300" placeholder="Contoh: ganti seal mesin slicer"></div>
              <div class="field"><label for="job">Referensi pekerjaan <span class="req">*</span></label>
                <input id="job" type="text" maxlength="80" placeholder="Contoh: WO-2026-12"></div>
              <div class="field full"><label for="issueNote">Keterangan</label>
                <input id="issueNote" type="text" maxlength="300" placeholder="Boleh dikosongkan"></div>
              <div class="field full"><label for="issueOverride">Alasan persetujuan khusus (hanya bila stok kurang)</label>
                <input id="issueOverride" type="text" maxlength="300" placeholder="Wajib bila jumlah melebihi stok tersedia, minimal 10 karakter"></div>
            </div>
            <p class="hint" id="issueBtnReason" aria-live="polite"></p><div class="actions"><button class="btn block" type="submit" id="issueBtn">Kirim permintaan</button></div>
            <div class="msg" id="sMsg" role="status" aria-live="polite"></div>
          </form>
        </div>
        
      </section>
      <section class="screen" data-screen="sparepart-riwayat">
        <div class="pagehead"><div><h1>Riwayat Pengambilan & Pemakaian</h1></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="sparepart">Stok</button><button type="button" data-go="sparepart-input">Input Stok</button><button type="button" data-go="sparepart-pakai">Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-riwayat" aria-current="page">Riwayat Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-baru">Permintaan Baru</button></nav>
        <div class="segnav" role="group" aria-label="Status pengambilan & pemakaian" id="issueStatusSeg"><button type="button" data-ist="semua" aria-pressed="true">Semua</button><button type="button" data-ist="menunggu" aria-pressed="false">Menunggu</button><button type="button" data-ist="disetujui" aria-pressed="false">Disetujui</button><button type="button" data-ist="ditolak" aria-pressed="false">Ditolak</button></div>
        <div class="card"><h2>Riwayat pengambilan & pemakaian</h2>
          <div class="field search"><label for="sSearch">Cari riwayat</label><input id="sSearch" type="search" placeholder="Material, alasan, atau referensi"></div>
          <div class="hist" id="sHistory"></div>
          <button class="btn secondary small morebtn" type="button" id="sMore" hidden>Tampilkan lebih banyak</button></div>
        
      </section>
      <section class="screen" data-screen="sparepart-baru">
        <div class="pagehead"><div><h1>Permintaan Sparepart Baru</h1><div class="sub">Khusus sparepart yang belum punya kode material.</div></div></div>
        <nav class="subnav" aria-label="Submenu"><button type="button" data-go="sparepart">Stok</button><button type="button" data-go="sparepart-input">Input Stok</button><button type="button" data-go="sparepart-pakai">Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-riwayat">Riwayat Pengambilan & Pemakaian</button><button type="button" data-go="sparepart-baru" aria-current="page">Permintaan Baru</button></nav>
        <div class="card lockedcard" id="reqLocked" hidden><p class="sub">Peran Anda tidak membuat permintaan sparepart baru.</p></div>
        <div class="card" id="reqCard">
          <div class="cardhead"><div><h2>Minta sparepart tanpa kode</h2></div></div>
          <form id="reqForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="reqDate">Tanggal</label><input id="reqDate" type="date"></div>
              <div class="field full"><label for="reqName">Nama sparepart <span class="req">*</span></label>
                <input id="reqName" type="text" maxlength="200" placeholder="Contoh: Bearing duduk UCP 205"></div>
              <div class="field full"><label for="reqSpec">Spesifikasi / ukuran</label>
                <input id="reqSpec" type="text" maxlength="500" placeholder="Contoh: diameter as 25 mm, merek bebas"></div>
              <div class="field"><label for="reqQty">Jumlah <span class="req">*</span></label>
                <input id="reqQty" type="text" inputmode="decimal" autocomplete="off" placeholder="0"></div>
              <div class="field"><label for="reqUnit">Satuan <span class="req">*</span></label>
                <input id="reqUnit" type="text" maxlength="30" placeholder="Contoh: Pcs, Set, Meter"></div>
              <div class="field"><label for="reqMachine">Mesin</label>
                <div class="combo"><input id="reqMachine" type="search" autocomplete="off" placeholder="Ketik untuk mencari mesin">
                <div class="combo-list" id="reqMachineList" hidden></div></div>
                <p class="hint">Boleh dikosongkan. Bila diisi, pilih dari daftar mesin.</p></div>
              <div class="field"><label for="reqLine">Line <span class="req">*</span></label>
                <select id="reqLine"><option value="">Pilih line</option></select></div>
              <div class="field full"><label for="reqReason">Alasan / kebutuhan <span class="req">*</span></label>
                <input id="reqReason" type="text" maxlength="500" placeholder="Contoh: bearing bunyi, untuk penggantian terjadwal"></div>
            </div>
            <div class="actions"><button class="btn block" type="submit" id="reqBtn">Kirim permintaan</button></div>
            <div class="msg" id="reqMsg" role="status" aria-live="polite"></div>
          </form>
        </div>
        <div class="card"><h2 id="reqListTitle">Permintaan</h2>
          <div class="hist" id="reqList"><p class="empty">Memuat…</p></div>
          <div class="msg" id="reqListMsg" role="status" aria-live="polite"></div></div>
      </section>
      <section class="screen" data-screen="peringatan">
        <div class="pagehead"><div><h1>Perlu perhatian</h1></div></div>
        <div class="card"><div id="alertPageList"></div></div>
      </section>
      <section class="screen" data-screen="laporan">
        <div class="pagehead"><div><h1>Laporan</h1></div></div>
        <div class="printhead"><h1>Laporan ESS — Plant Banjarmasin</h1><p id="printMeta"></p></div>
        <div class="segnav ors-kel" role="group" aria-label="Kelompok laporan" id="lapKel">
          <button type="button" data-kel="utility" aria-pressed="true">Utility</button>
          <button type="button" data-kel="sparepart" aria-pressed="false">Sparepart</button>
          <button type="button" data-kel="kalibrasi" aria-pressed="false">Kalibrasi</button>
        </div>
        <div class="segnav ors-per" role="group" aria-label="Periode laporan" id="lapPer"></div>
        <section class="card ors-filter" aria-label="Filter data">
          <h2 class="ors-cardtitle">Filter</h2>
          <div class="ors-fgrid" id="lapFilters"></div>
          <p class="ors-note" id="lapFilterNote"></p>
        </section>
        <section class="card ors-main" aria-label="Tabel laporan">
          <div class="ors-exportbar">
            <span class="ors-exportlabel" id="lapTableTitle">Laporan</span>
            <button class="btn secondary small" type="button" id="lapExpXlsx">Ekspor Excel</button>
            <button class="btn secondary small" type="button" id="lapExpPdf">Ekspor PDF</button>
            <button class="btn secondary small" type="button" id="lapPrint">Cetak</button>
            <button class="btn secondary small" type="button" id="lapExpEG001" hidden>Ekspor form EG-001 harian</button>
            <button class="btn secondary small" type="button" id="lapExpGas" hidden>Ekspor report gas bulanan</button>
          </div>
          <div class="msg" id="lapMsg" role="status" aria-live="polite"></div>
          <div id="lapTable"></div>
          <p class="ors-note" id="lapTableNote"></p>
        </section>
        <section class="card ors-chartcard" aria-label="Grafik biaya">
          <h2 class="ors-charttitle" id="lapChart1Title"></h2>
          <div class="ors-chart" id="lapChart1"></div>
          <div class="ors-legend" id="lapLegend1"></div>
        </section>
        <section class="card ors-chartcard" aria-label="Grafik ratio">
          <h2 class="ors-charttitle" id="lapChart2Title"></h2>
          <div class="ors-chart" id="lapChart2"></div>
          <div class="ors-legend" id="lapLegend2"></div>
        </section>
        <div id="lapExtra"></div>
      </section>
      <section class="screen" data-screen="kalibrasi">
        <div class="pagehead"><div><h1>Kalibrasi</h1><p class="sub">Jadwal alat ukur, realisasi, dan master alat. Selesai berarti tanggal realisasi dan hasil tercatat; lewat jadwal berarti jatuh tempo terlewati tanpa realisasi.</p></div></div>
        <div class="sumstrip" id="calSum"></div>
        <div class="segnav" role="group" aria-label="Saringan kalibrasi" id="calFilter"><button type="button" data-calf="semua" aria-pressed="true">Semua</button><button type="button" data-calf="terlambat" aria-pressed="false">Lewat jadwal</button><button type="button" data-calf="jatuh-tempo" aria-pressed="false">Jatuh tempo</button><button type="button" data-calf="selesai" aria-pressed="false">Selesai</button></div>
        <div class="card"><div class="cardhead"><div><h2>Jadwal dan realisasi</h2><div class="sub" id="calSub"></div></div>
          <div><button class="btn secondary small" type="button" id="calExport">Ekspor CSV</button> <button class="btn secondary small" type="button" id="calAddSched" hidden>Tambah jadwal</button> <button class="btn secondary small" type="button" id="calReload">Muat ulang</button></div></div>
          <div class="grid2"><div class="field search"><label for="calSearch">Cari alat</label><input id="calSearch" type="search" placeholder="Kode, nama, atau lokasi"></div>
          <div class="field"><label for="calPicFilter">PIC</label><select id="calPicFilter"><option value="">Semua PIC</option><option>Internal</option><option>Eksternal</option><option>TERA</option></select></div></div>
          <div class="msg" id="calMsg" role="status" aria-live="polite"></div>
          <div id="calForm"></div>
          <div class="hist" id="calSched"></div>
        </div>
        <div class="card"><div class="cardhead"><div><h2>Master alat</h2><div class="sub" id="calToolsSub"></div></div>
          <button class="btn secondary small" type="button" id="calAddTool" hidden>Tambah alat</button></div>
          <div class="hist" id="calTools"></div>
        </div>
      </section>
      <section class="screen" data-screen="pengguna">
        <div class="pagehead"><div><h1>Pengguna</h1></div></div>
        <div class="card"><div class="cardhead"><div><h2>Daftar pengguna</h2></div>
          <button class="btn secondary small" type="button" id="usersReload">Muat ulang</button></div>
          <div class="msg" id="usersMsg" role="status" aria-live="polite"></div>
          <div class="field search mt12"><label for="usersSearch">Cari pengguna</label><input id="usersSearch" type="search" placeholder="Nama, NIK, atau peran"></div><div class="hist" id="usersList"><p class="empty">Memuat daftar pengguna…</p></div></div>
        <div class="card" id="createUserCard"><h2>Buat akun</h2>
          <form id="userForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="nuName">Nama</label><input id="nuName" type="text" maxlength="80" placeholder="Nama lengkap"></div>
              <div class="field"><label for="nuUsername">NIK</label><input id="nuUsername" type="text" inputmode="numeric" autocapitalize="none" spellcheck="false" maxlength="40" placeholder="NIK karyawan">
                </div>
              <div class="field"><label for="nuRole">Peran</label><select id="nuRole">
                <option value="operator">Operator</option>
                <option value="shiftleader">Shift Leader</option>
                <option value="spv">SPV</option>
                <option value="sparepart">Admin Sparepart</option>
                <option value="management">Manajemen / Dept Head</option>
                <option value="administrator">Administrator</option></select></div>
              <div class="field"><label for="nuPass">Kata sandi awal</label><input id="nuPass" type="password" autocomplete="new-password" placeholder="Kata sandi awal"><p class="hint">Minimal 10 karakter. Wajib diganti saat pertama masuk.</p></div>
              <div class="field"><label for="nuPass2">Ulangi kata sandi</label><input id="nuPass2" type="password" autocomplete="new-password" placeholder="Ketik ulang kata sandi"></div>
            </div>
            <div class="actions"><button class="btn block" type="submit" id="nuBtn">Buat akun</button></div>
            <div class="msg" id="nuMsg" role="status" aria-live="polite"></div>
          </form></div>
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
        <div class="pagehead"><div><h1>Impor data</h1></div></div>
        <div class="card"><div class="cardhead"><div><h2>Impor berkas</h2></div></div>
          <div class="field"><label for="impKind">Jenis data</label><select id="impKind">
            <option value="utility">Utility, angka meter</option>
            <option value="poc">POC, hasil produksi</option>
            <option value="materials">Material sparepart</option>
            <option value="utility-usage">Pemakaian Solar dan riwayat gas lama (kg)</option>
            <option value="issues">Riwayat pengambilan & pemakaian sparepart</option>
            <option value="tools">Daftar alat kalibrasi</option>
            <option value="calibration">Jadwal kalibrasi</option></select></div>
          <h2 class="subhead">Isi template</h2>
          <div class="repwrap"><table class="rep"><thead><tr><th>Jenis</th><th>Kolom</th></tr></thead><tbody>
            <tr><td>Utility</td><td class="wrap">Tanggal, nama meter, angka meter, angka sebelumnya. Gas LPG: angka meter = meter akhir (m³), angka sebelumnya = meter awal (m³). Nama meter: Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP.</td></tr>
            <tr><td>POC</td><td class="wrap">Tanggal, hasil produksi, berat per pcs.</td></tr>
            <tr><td>Material</td><td class="wrap">Kode, nama, satuan, stok awal, harga satuan, alasan stok awal. Material yang sudah ada tidak ditimpa; barisnya duplikat.</td></tr>
            <tr><td>Pemakaian Solar dan riwayat gas lama</td><td class="wrap">Tanggal, nama meter, pemakaian, satuan. Solar dalam Liter. Gas LPG kg langsung hanya untuk riwayat lama sebelum rantai meter; gas baru wajib lewat Utility dengan meter akhir m³.</td></tr>
            <tr><td>Riwayat pengambilan & pemakaian</td><td class="wrap">Tanggal, kode, nama, jumlah, satuan, harga satuan, nilai, penyetuju wajib.</td></tr>
            <tr><td>Alat kalibrasi</td><td class="wrap">Kode, nama, lokasi, parameter, merek, rentang, resolusi, status.</td></tr>
            <tr><td>Jadwal kalibrasi</td><td class="wrap">Periode, kode, nama, lokasi, status.</td></tr>
          </tbody></table></div>
          
          <div class="btnrow mt12"><button class="btn secondary small" type="button" id="tplBtn">Unduh template CSV</button></div>
          <form id="importForm" novalidate class="mt12">
            <div class="field"><label for="impFile">Berkas data</label>
              <input id="impFile" type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet">
              <p class="hint">Maksimal 10 MB.</p></div>
            <div id="impPreview"></div>
            <div class="actions"><button class="btn block" type="submit" id="impBtn">Lihat pratinjau impor</button></div>
            <div class="msg" id="impMsg" role="status" aria-live="polite"></div>
            <div id="impResult" class="mt12"></div>
          </form></div>
      </section>
      <section class="screen" data-screen="pengaturan">
        <div class="pagehead"><div><h1>Pengaturan</h1><div class="sub">Perubahan beralasan, tercatat, dan berlaku untuk pencatatan berikutnya.</div></div></div>
        <div class="card"><div class="cardhead"><div><h2>Notifikasi push</h2></div></div>
          <p class="sub" id="pushStatusS">Memeriksa…</p>
          <div class="btnrow mt12">
            <button class="btn small" type="button" id="pushEnableS">Aktifkan notifikasi</button>
            <button class="btn small" type="button" id="pushRetryS" hidden>Coba lagi</button>
            <button class="btn secondary small" type="button" id="pushDisableS" hidden>Nonaktifkan</button>
            <button class="btn secondary small" type="button" id="pushTestS">Uji notifikasi</button>
          </div>
          <div class="msg" id="pushMsgS" role="status" aria-live="polite"></div></div>
        <div class="card"><div class="cardhead"><div><h2>Angka awal meter</h2></div>
          <button class="btn secondary small" type="button" id="setReload">Muat ulang</button></div>
          <div class="msg" id="setMsg" role="status" aria-live="polite"></div>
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
          <p class="hint mt8">Solar tanpa angka awal.</p></div>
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
        <div class="card"><h2>Faktor 2 gas</h2>
          <p class="sub mb12" id="gasFactorState">Faktor 1 tetap 1,8315. Faktor 2 bawaan 5,462.</p>
          <form id="gasFactorForm" novalidate><div class="grid2">
            <div class="field"><label for="gasFactor2">Faktor 2 baru</label>
              <input id="gasFactor2" type="text" inputmode="decimal" placeholder="5,462">
              <p class="hint">kg = selisih meter (m³) × Faktor 1 (1,8315) × Faktor 2.</p></div>
            <div class="field"><label for="gasFactorDate">Berlaku untuk tanggal pembacaan mulai</label>
              <input id="gasFactorDate" type="date"></div>
            <div class="field full"><label for="gasFactorReason">Alasan/sumber Faktor 2 <span class="req">*</span></label>
              <input id="gasFactorReason" type="text" maxlength="300" placeholder="Sumber Faktor 2 baru"></div>
          </div>
          <div class="actions mt12"><button class="btn block" type="submit" id="gasFactorBtn">Simpan Faktor 2 gas</button></div>
          <div class="msg" id="gasFactorMsg" role="status" aria-live="polite"></div></form></div>
        <div class="card"><h2>Tarif meter</h2>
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
        <div class="pagehead"><div><h1>Catatan perubahan</h1></div></div>
        <div class="card"><div class="cardhead"><div><h2>Catatan</h2></div>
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
      <footer>ESS v1.28.1 · Plant Banjarmasin</footer>
    </main>
  </div>
  <div id="sheetRoot"></div>
  <nav class="bottomnav" id="bottomNav" aria-label="Navigasi bawah ESS"></nav>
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
var T=localStorage.getItem('ess_t')||'',ME=null,DATA={meters:[],materials:[],utility:[],poc:[],issues:[],requests:[],settings:null,users:null,audit:null,master:{lines:[],machines:[]}};
var GAS_ID=2,GAS_PRICE=19279,GAS_MMBTU=0.043506105,GAS_F1=1.8315,GAS_F2=5.462;
function isAdmin(){return !!(ME&&(ME.role==='administrator'||ME.role==='admin'))}
function myId(){return ME?(ME.username||ME.email||''):''}
/* Gas v1.14.0: input meter akhir m3; kg = selisih x Faktor 1 (1,8315)
   x Faktor 2 (default 5,462, diatur Administrator); MMBtu = kg x
   0,043506105. Server yang menghitung; klien hanya pratinjau. */
function gasKgOf(r){if(!r)return null;if(r.usage_kg!=null&&isFinite(r.usage_kg))return Number(r.usage_kg);return isFinite(r.usage)?Number(r.usage):null}
function gasMmbtuOf(r){if(r&&r.usage_mmbtu!=null&&isFinite(r.usage_mmbtu))return Number(r.usage_mmbtu);var kg=gasKgOf(r);return kg==null?null:kg*GAS_MMBTU}
function numF(v){return v==null||!isFinite(v)?'—':Number(v).toLocaleString('id-ID',{maximumFractionDigits:4})}
function gasStartBefore(date){
  var rows=DATA.utility.filter(function(r){return r.meter_id===GAS_ID&&r.date<date&&r.meter_akhir!=null})
    .sort(function(a,b){return a.date<b.date?1:-1});
  if(rows[0])return{value:Number(rows[0].meter_akhir),date:rows[0].date};
  var m=(DATA.settings&&DATA.settings.meters?DATA.settings.meters:DATA.meters).filter(function(x){return x.id===GAS_ID})[0];
  if(m&&m.initial!=null)return{value:Number(m.initial),date:null};
  return null;
}
function gasMeterText(r){
  if(!r||r.meter_akhir==null)return'';
  return 'meter '+num(r.meter_awal)+' ke '+num(r.meter_akhir)+' m³, selisih '+num(r.delta_m3)+' m³';
}
function effCost(r){return r.cost==null?0:Number(r.cost)||0}
try{ME=JSON.parse(localStorage.getItem('ess_me')||'null')}catch(e){ME=null}
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function num(v){return v==null||!isFinite(v)?'—':Number(v).toLocaleString('id-ID',{maximumFractionDigits:2})}
function rp(v){return v==null||!isFinite(v)?'—':'Rp'+Number(v).toLocaleString('id-ID',{maximumFractionDigits:0})}
function rpShort(v){if(!isFinite(v))return'—';var a=Math.abs(v);if(a>=1e9)return'Rp'+(v/1e9).toLocaleString('id-ID',{minimumFractionDigits:2,maximumFractionDigits:2})+' M';if(a>=1e6)return'Rp'+(v/1e6).toLocaleString('id-ID',{maximumFractionDigits:2})+' jt';if(a>=1e3)return'Rp'+Math.round(v/1e3)+' rb';return rp(v)}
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
/* v1.19.0: pengambil dari akun login; mode SCM hanya Admin Sparepart. */
function refreshIssueReceiver(){
  var wrap=$('issueScmWrap'),scm=$('issueScm');
  var boleh=!!(ME&&ME.role==='sparepart');
  if(wrap)wrap.hidden=!boleh;
  if(scm&&!boleh)scm.checked=false;
  if($('issueReceiver'))$('issueReceiver').value=(ME&&(ME.name||ME.username))||'—';
}
function statusPill(s){if(s==='OK'||s==='APPROVED')return'';var cls=s==='OK'||s==='APPROVED'?'ok':(s==='SUSPECT'?'bad':(s==='PENDING'||s==='PENDING_L2'||s==='BASELINE'?'wait':(s==='REJECTED'?'bad':'neutral')));var label={OK:'Normal',BASELINE:'Angka awal',SUSPECT:'Perlu dicek',PENDING:'Menunggu L1 Shift Leader',PENDING_L2:'Menunggu L2 SPV',APPROVED:'Disetujui',REJECTED:'Ditolak',RESET:'Meter diganti'}[s]||s;return'<span class="pill '+cls+'">'+esc(label)+'</span>'}
/* Ikon SVG Repo Phosphor Filled (MIT, lisensi qa/langkah2/set-ikon.md) embed inline currentColor; gas = tabung LPG SVG Repo MIT. Tanpa CDN/font ikon.
   Stroke 1,75 dasar; chip 16px = 1,9 via CSS; chevron 2; plus Input 2,25 via CSS. */
var ICON2={
 zap:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M213.84863,125.45068l-112,120a8.00017,8.00017,0,0,1-13.69336-7.02734l14.666-73.3291L45.19092,143.48291a7.99995,7.99995,0,0,1-3.03955-12.94922l112-120A8.00018,8.00018,0,0,1,167.84473,17.561l-14.666,73.3291,57.63037,21.61132a7.99995,7.99995,0,0,1,3.03955,12.94922Z"/></svg>',
 droplets:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M174.03662,47.75049a254.574,254.574,0,0,0-41.44873-38.3042,7.99885,7.99885,0,0,0-9.17578,0,254.574,254.574,0,0,0-41.44873,38.3042C54.51074,79.3208,40,112.60352,40,144a88,88,0,0,0,176,0C216,112.60352,201.48926,79.3208,174.03662,47.75049Zm9.17578,105.646a55.85216,55.85216,0,0,1-45.76562,45.7085,8,8,0,1,1-2.6543-15.77832,39.8386,39.8386,0,0,0,32.64453-32.604,8.00019,8.00019,0,0,1,15.77539,2.67382Z"/></svg>',
 flame:'<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M16,9V14L16,20A2,2 0 0,1 14,22H10A2,2 0 0,1 8,20V14L8,9C8,7.14 9.27,5.57 11,5.13V4H9V2H15V4H13V5.13C14.73,5.57 16,7.14 16,9Z" /></svg>',
 fuel:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M240.9707,69.65625l-19.314-19.31348a8.00018,8.00018,0,1,0-11.31348,11.31446l19.313,19.3125A7.94757,7.94757,0,0,1,232,86.62695V168a8,8,0,0,1-16,0V128a24.0275,24.0275,0,0,0-24-24H176V56a24.0275,24.0275,0,0,0-24-24H72A24.0275,24.0275,0,0,0,48,56V208H32a8,8,0,0,0,0,16H192a8,8,0,0,0,0-16H176V120h16a8.00917,8.00917,0,0,1,8,8v40a24,24,0,0,0,48,0V86.62695A23.84506,23.84506,0,0,0,240.9707,69.65625ZM144,120H80a8,8,0,0,1,0-16h64a8,8,0,0,1,0,16Z"/></svg>',
 gauge:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M240,160v24a16.01833,16.01833,0,0,1-16,16H107.39062l70.78711-92.251a8.00009,8.00009,0,0,0-12.69384-9.74023L87.22314,200H32a16.01833,16.01833,0,0,1-16-16V161.12891a114.064,114.064,0,0,1,2.18945-22.27051l22.73828,6.09277a8.00019,8.00019,0,0,0,4.14161-15.45508L22.418,123.42676C36.98926,81.98828,74.85352,51.53418,120,48.29443V72a8,8,0,0,0,16,0V48.28271a112.20282,112.20282,0,0,1,97.88623,75.0625l-22.95557,6.15088a8.0002,8.0002,0,1,0,4.14161,15.45508l22.93115-6.14453A113.2326,113.2326,0,0,1,240,160Z"/></svg>',
 clipboardCheck:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M200,32H163.73877a47.91437,47.91437,0,0,0-71.47754,0H56A16.01833,16.01833,0,0,0,40,48V216a16.01833,16.01833,0,0,0,16,16H200a16.01833,16.01833,0,0,0,16-16V48A16.01833,16.01833,0,0,0,200,32Zm-72,0a32.03667,32.03667,0,0,1,32,32H96A32.03667,32.03667,0,0,1,128,32Zm32,128H96a8,8,0,0,1,0-16h64a8,8,0,0,1,0,16Zm0-32H96a8,8,0,0,1,0-16h64a8,8,0,0,1,0,16Z"/></svg>',
 clipboardPen:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M224,76.68652,179.314,32a15.99948,15.99948,0,0,0-22.62744,0L130.34473,58.3418l-.00147.00146-.00146.00147L36.687,151.99951A15.89429,15.89429,0,0,0,32,163.31348V208a16.01833,16.01833,0,0,0,16,16H92.68652A15.89438,15.89438,0,0,0,104,219.31348l120.00049-120A16.01823,16.01823,0,0,0,224,76.68652Zm-32,32L147.31372,64,168,43.31348,212.68652,88Z"/></svg>',
 package:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M229.927,70.82178c-.02612-.04883-.04639-.09864-.07373-.147-.01172-.0205-.02612-.03906-.03809-.05957a15.98449,15.98449,0,0,0-5.97168-5.88183l-87.999-49.5a16.09525,16.09525,0,0,0-15.68848,0L32.155,64.73389A15.99355,15.99355,0,0,0,26.168,70.646c-.01539.02685-.03394.05127-.04908.07861-.02441.04346-.042.08887-.06543.13281a15.9818,15.9818,0,0,0-2.05371,7.82129v98.64258A16.02109,16.02109,0,0,0,32.156,191.2666l88.001,49.50049a15.97809,15.97809,0,0,0,7.23486,2.02148c.18189.01416.363.03077.54834.03272h.07227c.25195,0,.50049-.01465.74658-.0376a15.95877,15.95877,0,0,0,7.08447-2.01709l88-49.5a16.01817,16.01817,0,0,0,8.15625-13.94531V78.67871A15.98036,15.98036,0,0,0,229.927,70.82178ZM127.99975,29.17871l79.74366,44.856-30.62061,17.396L96.43969,46.93115Zm.91016,89.64258L48.37866,73.96582,80.03833,56.15723l80.76513,44.54492Zm7.21167,103.43164.78686-89.57373,32.11377-18.24463v38.07617a8,8,0,0,0,16,0v-47.166l30.97754-17.59864v89.5752Z"/></svg>',
 packagePlus:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M229.927,70.82178c-.02612-.04883-.04639-.09864-.07373-.147-.01172-.0205-.02612-.03906-.03809-.05957a15.98449,15.98449,0,0,0-5.97168-5.88183l-87.999-49.5a16.09525,16.09525,0,0,0-15.68848,0L32.155,64.73389A15.99355,15.99355,0,0,0,26.168,70.646c-.01539.02685-.03394.05127-.04908.07861-.02441.04346-.042.08887-.06543.13281a15.9818,15.9818,0,0,0-2.05371,7.82129v98.64258A16.02109,16.02109,0,0,0,32.156,191.2666l88.001,49.50049a15.97809,15.97809,0,0,0,7.23486,2.02148c.18189.01416.363.03077.54834.03272h.07227c.25195,0,.50049-.01465.74658-.0376a15.95877,15.95877,0,0,0,7.08447-2.01709l88-49.5a16.01817,16.01817,0,0,0,8.15625-13.94531V78.67871A15.98036,15.98036,0,0,0,229.927,70.82178ZM127.99975,29.17871l79.74366,44.856-30.62061,17.396L96.43969,46.93115Zm.91016,89.64258L48.37866,73.96582,80.03833,56.15723l80.76513,44.54492Zm7.21167,103.43164.78686-89.57373,32.11377-18.24463v38.07617a8,8,0,0,0,16,0v-47.166l30.97754-17.59864v89.5752Z"/></svg>',
 packageOpen:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M229.92236,70.81226c-.0249-.04541-.04345-.09229-.06933-.13746-.01123-.01953-.02442-.03662-.03565-.0559a15.989,15.989,0,0,0-5.97314-5.8855l-88-49.5a16.09272,16.09272,0,0,0-15.68848,0l-88,49.5A15.99092,15.99092,0,0,0,26.168,70.64575c-.01563.0271-.03369.05127-.04883.07862-.02441.0437-.042.08886-.06543.13256A15.98294,15.98294,0,0,0,24,78.67871v98.64258a16.02048,16.02048,0,0,0,8.15576,13.94531l88.00049,49.5a15.97122,15.97122,0,0,0,7.24463,2.02222c.17871.01343.35693.03052.53906.032.02393.00049.04785.00049.07178.00049.25146,0,.499-.01465.74463-.03735a15.97135,15.97135,0,0,0,7.08789-2.01734l88-49.5A16.02048,16.02048,0,0,0,232,177.32129V78.67871A15.98584,15.98584,0,0,0,229.92236,70.81226ZM128.91016,118.821,48.37891,73.96558,128,29.17871l79.74365,44.856ZM216,177.32129l-79.87891,44.93188.78711-89.57421L216,87.74561Z"/></svg>',
 factory:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M240,207.9834H224V136c0-.04785-.00635-.09375-.00708-.14111-.00269-.14307-.01147-.28662-.02173-.43116-.00976-.13769-.021-.2749-.0376-.41064-.00634-.0498-.00659-.09863-.01367-.14844L208.90137,29.73633A16.08054,16.08054,0,0,0,193.06152,16h-18.123a16.08053,16.08053,0,0,0-15.83985,13.7373l-11.55908,80.91749L108.7998,81.6001A7.99978,7.99978,0,0,0,96,88v32L44.7998,81.6001A7.99978,7.99978,0,0,0,32,88V207.9834H16a8,8,0,0,0,0,16H39.6665c.11158.00439.221.0166.3335.0166s.22192-.01221.3335-.0166h175.333c.11158.00439.22095.0166.3335.0166s.22192-.01221.3335-.0166H240a8,8,0,0,0,0-16ZM100,184H72a8,8,0,0,1,0-16h28a8,8,0,0,1,0,16Zm84,0H156a8,8,0,0,1,0-16h28a8,8,0,0,1,0,16Zm-13.333-56-8.52832-6.39648L174.93848,32h18.123l13.71411,96Z"/></svg>',
 chart:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M228,200h-8V40a8.00008,8.00008,0,0,0-8-8H156a8.00008,8.00008,0,0,0-8,8V80H100a8.00008,8.00008,0,0,0-8,8v40H44a8.00008,8.00008,0,0,0-8,8v64H28a8,8,0,0,0,0,16H228a8,8,0,0,0,0-16ZM108,96h40V200H108ZM52,144H92v56H52Z"/></svg>',
 fileChart:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M228,200h-8V40a8.00008,8.00008,0,0,0-8-8H156a8.00008,8.00008,0,0,0-8,8V80H100a8.00008,8.00008,0,0,0-8,8v40H44a8.00008,8.00008,0,0,0-8,8v64H28a8,8,0,0,0,0,16H228a8,8,0,0,0,0-16ZM108,96h40V200H108ZM52,144H92v56H52Z"/></svg>',
 house:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M224,115.53906v92.46a16.08415,16.08415,0,0,1-8.44379,14.14416,15.40625,15.40625,0,0,1-7.53406,1.85584H159.96484a8,8,0,0,1-8-8V167.9917a8,8,0,0,0-8-8h-32a8,8,0,0,0-8,8V215.999a8,8,0,0,1-8,8H48.002a15.91729,15.91729,0,0,1-11.99132-5.40349A16.47275,16.47275,0,0,1,32,207.63379l0-92.09522a16.03108,16.03108,0,0,1,5.2373-11.83886l79.99317-72.73389a15.93657,15.93657,0,0,1,21.52637-.00146l80.00683,72.73584A16.03567,16.03567,0,0,1,224,115.53906Z"/></svg>',
 bell:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M220.81445,175.9397c-5.93457-10.21582-13.00976-29.60157-13.00976-63.93946v-7.09668c0-44.28515-35.52735-80.57715-79.19629-80.90136-.2041-.001-.40625-.002-.61035-.002a79.89891,79.89891,0,0,0-79.79493,80v8c0,34.33594-7.0791,53.72071-13.0166,63.93555A15.99885,15.99885,0,0,0,48.9834,200.00024H88a40,40,0,0,0,80,0h39.0166a15.99808,15.99808,0,0,0,13.79785-24.06054ZM128,224.00024a24.0275,24.0275,0,0,1-24-24h48A24.0275,24.0275,0,0,1,128,224.00024Z"/></svg>',
 ellipsis:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M76,128a12,12,0,1,1-12-12A12.01375,12.01375,0,0,1,76,128Zm52-12a12,12,0,1,0,12,12A12.01375,12.01375,0,0,0,128,116Zm64,0a12,12,0,1,0,12,12A12.01375,12.01375,0,0,0,192,116Z"/></svg>',
 plus:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M224,128a7.99977,7.99977,0,0,1-8,8H136v80a8,8,0,0,1-16,0V136H40a8,8,0,0,1,0-16h80V40a8,8,0,0,1,16,0v80h80A7.99977,7.99977,0,0,1,224,128Z"/></svg>',
 chevR:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 18 6-6-6-6"/></svg>',
 arrowUp:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>',
 arrowDown:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m19 12-7 7-7-7"/><path d="M12 5v14"/></svg>',
 minus:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/></svg>',
 triangle:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M236.74414,187.96585l-87.96875-152a24.012,24.012,0,0,0-41.54687,0v.00782L19.25977,187.96585a23.9982,23.9982,0,0,0,20.76562,36.02344H215.97852a23.9982,23.9982,0,0,0,20.76562-36.02344Zm-116.75-83.96875a8,8,0,1,1,16,0v40a8,8,0,1,1-16,0ZM128,192a12,12,0,1,1,12-12A12.00059,12.00059,0,0,1,128,192Z"/></svg>',
 octagon:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7.86 2h8.28L22 7.86v8.28L16.14 22H7.86L2 16.14V7.86z"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>',
 circleCheck:'<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" clip-rule="evenodd" d="M12 22C17.5228 22 22 17.5228 22 12C22 6.47715 17.5228 2 12 2C6.47715 2 2 6.47715 2 12C2 17.5228 6.47715 22 12 22ZM10.2426 14.4142L17.3137 7.34315L18.7279 8.75736L10.2426 17.2426L6 13L7.41421 11.5858L10.2426 14.4142Z" fill="#000000"/></svg>',
 calendarClock:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M207.99414,31.99707h-24v-8a8,8,0,0,0-16,0v8h-80v-8a8,8,0,1,0-16,0v8h-24a16.01583,16.01583,0,0,0-16,16v160a16.01583,16.01583,0,0,0,16,16h160a16.01582,16.01582,0,0,0,16-16v-160A16.01582,16.01582,0,0,0,207.99414,31.99707ZM169.48242,133.81543l-46.6665,44a7.99905,7.99905,0,0,1-10.98975-.0127l-25.33349-24a8,8,0,1,1,11.0039-11.61523l19.84424,18.7998,41.166-38.8125a7.99949,7.99949,0,1,1,10.97558,11.64063Zm38.51172-53.81836h-160v-32h24v8a8,8,0,0,0,16,0v-8h80v8a8,8,0,1,0,16,0v-8h24Z"/></svg>',
 calendarCheck:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M207.99414,31.99707h-24v-8a8,8,0,0,0-16,0v8h-80v-8a8,8,0,1,0-16,0v8h-24a16.01583,16.01583,0,0,0-16,16v160a16.01583,16.01583,0,0,0,16,16h160a16.01582,16.01582,0,0,0,16-16v-160A16.01582,16.01582,0,0,0,207.99414,31.99707ZM169.48242,133.81543l-46.6665,44a7.99905,7.99905,0,0,1-10.98975-.0127l-25.33349-24a8,8,0,1,1,11.0039-11.61523l19.84424,18.7998,41.166-38.8125a7.99949,7.99949,0,1,1,10.97558,11.64063Zm38.51172-53.81836h-160v-32h24v8a8,8,0,0,0,16,0v-8h80v8a8,8,0,1,0,16,0v-8h24Z"/></svg>',
 history:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M136,80v43.38116l37.56934,21.69062a8,8,0,1,1-8,13.85644l-41.56934-24c-.064-.03692-.12109-.0805-.18359-.11889-.13575-.08362-.271-.16779-.40088-.2591-.10352-.07232-.20215-.14892-.30127-.22534-.10205-.0788-.20362-.15765-.30127-.24115-.11182-.09479-.21778-.19342-.32276-.29333-.0791-.07532-.15771-.15064-.23388-.22913-.10694-.11017-.2085-.22351-.30811-.339-.06933-.08026-.13769-.16083-.2041-.24377-.0918-.1156-.1792-.23352-.26416-.35352-.06738-.09473-.1333-.19019-.19629-.2879-.07226-.11194-.14062-.22547-.207-.34058-.06592-.11438-.12988-.22986-.19043-.34778-.05322-.10418-.10352-.20941-.15185-.31561-.061-.13287-.11915-.26685-.17334-.4035-.03907-.09986-.0752-.20063-.11036-.30194-.0498-.14252-.09668-.28589-.13818-.432-.03027-.10687-.05664-.21454-.083-.32257-.0332-.13928-.06543-.27881-.09131-.42084-.02392-.12842-.0415-.25757-.05908-.38714-.0166-.12226-.0332-.244-.04394-.368-.01416-.16015-.01953-.3208-.02442-.48187C120.00879,128.14313,120,128.07269,120,128V80a8,8,0,0,1,16,0Zm59.88184-19.88232a96.10782,96.10782,0,0,0-135.76416,0L51.833,68.4021l-14.34278-14.343A7.99981,7.99981,0,0,0,23.8335,59.71582v40a7.99977,7.99977,0,0,0,8,8h40a7.99981,7.99981,0,0,0,5.65673-13.65674L63.147,79.71576l8.28467-8.28461a80.00025,80.00025,0,1,1,0,113.13721,8.00035,8.00035,0,0,0-11.314,11.31445A96.0001,96.0001,0,0,0,195.88184,60.11768Z"/></svg>',
 users:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M166.5415,192.78516a7.99991,7.99991,0,0,1-6.54052,12.606l-144.0044.00537a8.0002,8.0002,0,0,1-6.542-12.60546,96.21448,96.21448,0,0,1,45.34753-34.84351,60.00007,60.00007,0,1,1,66.39661,0A96.21491,96.21491,0,0,1,166.5415,192.78516Zm81.522,0a96.214,96.214,0,0,0-45.34327-34.83765A60.00088,60.00088,0,0,0,153.24707,50.23535a8,8,0,0,0-4.251,12.47852,75.83151,75.83151,0,0,1,3.84082,84.88623,8,8,0,0,0,2.04493,10.60107,113.20643,113.20643,0,0,1,8.74365,7.2146c.14429.15674.28979.31275.44873.46021a112.03418,112.03418,0,0,1,25.479,34.90527,7.99971,7.99971,0,0,0,7.24951,4.61523l44.72071-.00537a8.0001,8.0001,0,0,0,6.54-12.606Z"/></svg>',
 upload:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M78.60889,85.0498A7.99881,7.99881,0,0,1,80.34375,76.332l42-41.98926a8.00063,8.00063,0,0,1,11.3125,0l42,41.98926A8,8,0,0,1,170,89.98926H136V152a8,8,0,0,1-16,0V89.98926H86A7.999,7.999,0,0,1,78.60889,85.0498ZM216,144a8.00039,8.00039,0,0,0-8,8v56H48V152a8,8,0,0,0-16,0v56a16.01833,16.01833,0,0,0,16,16H208a16.01833,16.01833,0,0,0,16-16V152A8.00039,8.00039,0,0,0,216,144Z"/></svg>',
 sliders:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M223.99951,171.99353a8.00008,8.00008,0,0,1-8,8H194.8291a27.99567,27.99567,0,0,1-53.65918,0H39.99951a8,8,0,0,1,0-16H141.16992a27.99567,27.99567,0,0,1,53.65918,0h21.17041A8.00008,8.00008,0,0,1,223.99951,171.99353ZM39.999,91.99255l37.1709.001a27.99567,27.99567,0,0,0,53.65918,0l85.17041-.001a8,8,0,0,0,0-16l-85.17041.001a27.99567,27.99567,0,0,0-53.65918,0L40,75.99255h-.00049a8,8,0,0,0-.00049,16Z"/></svg>',
 scrollText:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M200,32H163.73877a47.91437,47.91437,0,0,0-71.47754,0H56A16.01833,16.01833,0,0,0,40,48V216a16.01833,16.01833,0,0,0,16,16H200a16.01833,16.01833,0,0,0,16-16V48A16.01833,16.01833,0,0,0,200,32Zm-72,0a32.03667,32.03667,0,0,1,32,32H96A32.03667,32.03667,0,0,1,128,32Zm32,128H96a8,8,0,0,1,0-16h64a8,8,0,0,1,0,16Zm0-32H96a8,8,0,0,1,0-16h64a8,8,0,0,1,0,16Z"/></svg>',
 lock:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>',
 clock:'<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M136,80v43.38116l37.56934,21.69062a8,8,0,1,1-8,13.85644l-41.56934-24c-.064-.03692-.12109-.0805-.18359-.11889-.13575-.08362-.271-.16779-.40088-.2591-.10352-.07232-.20215-.14892-.30127-.22534-.10205-.0788-.20362-.15765-.30127-.24115-.11182-.09479-.21778-.19342-.32276-.29333-.0791-.07532-.15771-.15064-.23388-.22913-.10694-.11017-.2085-.22351-.30811-.339-.06933-.08026-.13769-.16083-.2041-.24377-.0918-.1156-.1792-.23352-.26416-.35352-.06738-.09473-.1333-.19019-.19629-.2879-.07226-.11194-.14062-.22547-.207-.34058-.06592-.11438-.12988-.22986-.19043-.34778-.05322-.10418-.10352-.20941-.15185-.31561-.061-.13287-.11915-.26685-.17334-.4035-.03907-.09986-.0752-.20063-.11036-.30194-.0498-.14252-.09668-.28589-.13818-.432-.03027-.10687-.05664-.21454-.083-.32257-.0332-.13928-.06543-.27881-.09131-.42084-.02392-.12842-.0415-.25757-.05908-.38714-.0166-.12226-.0332-.244-.04394-.368-.01416-.16015-.01953-.3208-.02442-.48187C120.00879,128.14313,120,128.07269,120,128V80a8,8,0,0,1,16,0Zm59.88184-19.88232a96.10782,96.10782,0,0,0-135.76416,0L51.833,68.4021l-14.34278-14.343A7.99981,7.99981,0,0,0,23.8335,59.71582v40a7.99977,7.99977,0,0,0,8,8h40a7.99981,7.99981,0,0,0,5.65673-13.65674L63.147,79.71576l8.28467-8.28461a80.00025,80.00025,0,1,1,0,113.13721,8.00035,8.00035,0,0,0-11.314,11.31445A96.0001,96.0001,0,0,0,195.88184,60.11768Z"/></svg>',
 logout:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/></svg>',
 grid:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/></svg>',
 inbox:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>',
 scan:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 7V5a2 2 0 0 1 2-2h2"/><path d="M17 3h2a2 2 0 0 1 2 2v2"/><path d="M21 17v2a2 2 0 0 1-2 2h-2"/><path d="M7 21H5a2 2 0 0 1-2-2v-2"/><path d="M7 12h10"/></svg>',
 wrench:'<svg viewBox="0 0 256.00098 256.00098" fill="currentColor" aria-hidden="true"><path d="M234.80957,150.40576l-14.87793-19.835c.02246-1.75244.0044-3.62207-.02148-5.11377l14.89257-19.856a8.0008,8.0008,0,0,0,1.32422-6.88476,111.46438,111.46438,0,0,0-10.95068-26.46094,7.99971,7.99971,0,0,0-5.80615-3.93457l-24.48731-3.49707q-1.7981-1.90282-3.70312-3.70361l-3.4961-24.47657a8.00016,8.00016,0,0,0-3.93261-5.80419,111.45413,111.45413,0,0,0-26.45313-10.96729,8.00181,8.00181,0,0,0-6.88818,1.32275L130.62207,36.0376c-1.74414-.04834-3.49316-.04834-5.2373,0l-19.7793-14.83545a8.003,8.003,0,0,0-6.88526-1.32373A111.45813,111.45813,0,0,0,72.25928,30.82861a8.00164,8.00164,0,0,0-3.93506,5.80616L64.82764,61.12158q-1.90211,1.79809-3.70362,3.7041L36.64746,68.32129a7.99959,7.99959,0,0,0-5.8042,3.93213A111.45433,111.45433,0,0,0,19.876,98.70752a7.99838,7.99838,0,0,0,1.32324,6.88769l14.87793,19.835c-.02246,1.75244-.0044,3.62207.02148,5.11377l-14.89258,19.856a8.00086,8.00086,0,0,0-1.32421,6.88477,111.46455,111.46455,0,0,0,10.95068,26.46094,7.99971,7.99971,0,0,0,5.80615,3.93457L61.126,191.17725q1.7981,1.90283,3.70312,3.70361l3.4961,24.47656a8.00016,8.00016,0,0,0,3.93261,5.8042,111.45413,111.45413,0,0,0,26.45313,10.96729,7.9997,7.9997,0,0,0,6.88818-1.32276l19.7876-14.84277c1.74414.04932,3.49316.04932,5.2373,0l19.7793,14.83545a7.99882,7.99882,0,0,0,6.88525,1.32373,111.45806,111.45806,0,0,0,26.46094-10.9502,8.00161,8.00161,0,0,0,3.93506-5.80615l3.50488-24.54541c1.25489-1.22363,2.56348-2.5581,3.60059-3.63135l24.57129-3.50976a7.99959,7.99959,0,0,0,5.8042-3.93213,111.45433,111.45433,0,0,0,10.96728-26.4541A7.9984,7.9984,0,0,0,234.80957,150.40576ZM128.00391,172a44,44,0,1,1,44-44A44.04978,44.04978,0,0,1,128.00391,172Z"/></svg>',
};
ICON2.drop=ICON2.droplets;
ICON2.box=ICON2.package;
ICON2.alert=ICON2.triangle;
ICON2.check=ICON2.circleCheck;
ICON2.more=ICON2.ellipsis;
ICON2.swap=ICON2.logout;
ICON2.asset=ICON2.factory;
ICON2.user='<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M231.94238,219.98975a8.00114,8.00114,0,0,1-6.93017,4.00293l-194.02295-.002a7.99981,7.99981,0,0,1-6.92432-12.00635,120.48813,120.48813,0,0,1,67.11865-54.14062,71.99995,71.99995,0,1,1,73.63294,0,120.48718,120.48718,0,0,1,67.12,54.14258A8.001,8.001,0,0,1,231.94238,219.98975Z"/></svg>';
ICON2.thermo='<svg viewBox="0 0 256 256" fill="currentColor" aria-hidden="true"><path d="M212,52a28,28,0,1,0,28,28A28.03146,28.03146,0,0,0,212,52Zm0,40a12,12,0,1,1,12-12A12.01343,12.01343,0,0,1,212,92Zm-52,51.27441V48a40,40,0,0,0-80,0v95.27441a60,60,0,1,0,80,0ZM120,24a24.02718,24.02718,0,0,1,24,24V80H96V48A24.02718,24.02718,0,0,1,120,24Z"/></svg>';
/* Ikon modul: satu ikon satu makna di nav, sheet, kepala halaman, KPI (spec 6.3). */
var MOD_ICON={beranda:'house',monitoring:'gauge',laporan:'fileChart',peringatan:'bell',
 'utility-input':'clipboardPen','utility-riwayat':'history',sparepart:'package',
 'sparepart-input':'packagePlus','sparepart-pakai':'packageOpen','sparepart-riwayat':'history','sparepart-baru':'clipboardCheck',
 poc:'factory',kalibrasi:'calendarCheck',pengguna:'users',import:'upload',
 pengaturan:'sliders',audit:'scrollText'};
var MOD_CAT={beranda:'cat-util',monitoring:'cat-util',laporan:'cat-util',peringatan:'cat-warn',
 'utility-input':'cat-listrik','utility-riwayat':'cat-util',sparepart:'cat-stok',
 'sparepart-input':'cat-stok','sparepart-pakai':'cat-stok','sparepart-riwayat':'cat-stok','sparepart-baru':'cat-stok',
 poc:'cat-poc',kalibrasi:'cat-util',pengguna:'cat-util',import:'cat-poc',
 pengaturan:'cat-netral',audit:'cat-netral'};
var ICONS={};Object.keys(MOD_ICON).forEach(function(k){ICONS[k]=ICON2[MOD_ICON[k]]});
ICONS.utility=ICON2.gauge;ICONS.sparepart=ICON2.package;ICONS.poc=ICON2.factory;
ICONS.pengguna=ICON2.users;ICONS.import=ICON2.upload;ICONS.pengaturan=ICON2.sliders;
ICONS.audit=ICON2.scrollText;ICONS.kalibrasi=ICON2.calendarCheck;ICONS.laporan=ICON2.fileChart;
var CHIP_FILL={'cat-listrik':'#B97E00','cat-air':'#0F6CB8','cat-gas':'#C0392B','cat-solar':'#9C5A00','cat-poc':'#0B7A55','cat-stok':'#B42318','cat-ok':'#0B5F42','cat-warn':'#8F3F06','cat-util':'#1D6FB8','cat-cal':'#1D6FB8','cat-netral':'#475569'};
function chip(icon,cat,sz){var svg=(ICON2[icon]||ICON2.grid).replace('fill="currentColor"','fill="'+(CHIP_FILL[cat]||'#475569')+'"');return '<span class="kpi-ic '+(sz||'')+' '+(cat||'cat-netral')+'">'+svg+'</span>'}
function isSparepart(){return !!(ME&&ME.role==='sparepart')}
var NAV=[['beranda','Beranda'],['monitoring','Monitoring'],['laporan','Laporan']];
var UTILITY_NAV=[['utility-input','Input Utility'],['utility-riwayat','Riwayat Utility']];
var SPARE_NAV=[['sparepart','Stok Sparepart'],['sparepart-input','Input Stok'],['sparepart-pakai','Pengambilan & Pemakaian'],['sparepart-riwayat','Riwayat Pengambilan & Pemakaian'],['sparepart-baru','Permintaan Sparepart Baru']];
var SIDE_EXTRA=[['poc','POC'],['kalibrasi','Kalibrasi']];
var ADMIN_NAV=[['pengguna','Pengguna'],['import','Impor data'],['pengaturan','Pengaturan'],['audit','Catatan perubahan']];
var ADMIN_SCREENS={pengguna:1,import:1,pengaturan:1,audit:1};
/* Sheet Semua modul: hanya modul yang benar-benar ada. */
var MODULE_GROUPS=[
 ['Ringkasan',[['beranda','Beranda',1],['monitoring','Monitoring',1],['laporan','Laporan',1]]],
 ['Utility',[['utility-input','Input Utility',1],['utility-riwayat','Riwayat Utility',1]]],
 ['Sparepart',[['sparepart','Stok Sparepart',1],['sparepart-input','Input Stok',3],['sparepart-pakai','Pengambilan & Pemakaian Sparepart',1],['sparepart-riwayat','Riwayat Pengambilan & Pemakaian',1],['sparepart-baru','Permintaan Sparepart Baru',1]]],
 ['Operasional',[['poc','POC',1],['kalibrasi','Kalibrasi',1]]],
 ['Sistem',[['pengguna','Pengguna',2],['pengaturan','Pengaturan',2],['import','Impor data',2],['audit','Catatan perubahan',2]]]];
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
  ['quickBtn','moreBtn','sideQuickBtn'].forEach(function(id){var b=$(id);if(b)b.setAttribute('aria-expanded','false')});
  if(was&&sheetTrigger&&document.contains(sheetTrigger))sheetTrigger.focus();
  sheetTrigger=null}
function openQuick(){
  if(!sheetTrigger||!document.contains(sheetTrigger))sheetTrigger=$('quickBtn');
  var btns='';
  function qb(t,icon,cat,title,sub){return '<button type="button" class="quickbtn" data-quick="'+t+'">'+chip(icon,cat,'lg')+'<span class="grow"><b>'+title+'</b>'+(sub?'<br><span>'+sub+'</span>':'')+'</span><span class="chev">'+ICON2.chevR+'</span></button>'}
  if(isSparepart()){
    btns+=qb('stockin','packagePlus','cat-netral','Barang masuk','');
    var pcq=pendingList().length;
    btns+=qb('sparepart-riwayat','clipboardCheck','cat-netral','Pengambilan & pemakaian menunggu persetujuan',(pcq?pcq+' permintaan menunggu':''));
    btns+=qb('sparepart-pakai','packageOpen','cat-netral','Pengambilan & pemakaian sparepart','');
    btns+=qb('stockadj','package','cat-netral','Penyesuaian stok','');
    btns+=qb('sparepart-baru','clipboardCheck','cat-netral','Permintaan sparepart baru','');
  }else{
    if(canInput())btns+=qb('gas-line','flame','cat-gas','Ganti Line Gas','');
    if(canInput())btns+=qb('utility-input','zap','cat-netral','Input utility','');
    if(canInput())btns+=qb('poc','factory','cat-netral','Input POC','');
    if(canIssue())btns+=qb('sparepart-pakai','packageOpen','cat-netral','Pengambilan & pemakaian sparepart','');
    if(canIssue())btns+=qb('sparepart-baru','clipboardCheck','cat-netral','Permintaan sparepart baru','');
  }
  if(!btns)btns='<p class="empty">Peran Anda tidak menginput data.</p>'
    +'<div class="btnrow"><button class="btn secondary small" type="button" data-quick="monitoring">Buka Monitoring</button>'
    +'<button class="btn secondary small" type="button" data-quick="laporan">Buka Laporan</button></div>';
  openSheet('<div class="sheethead"><h2>Input cepat</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>'
   +'<div class="quickgrid">'+btns+'</div>','Input cepat');
  $('sheetClose').addEventListener('click',closeSheet);
  Array.prototype.forEach.call(document.querySelectorAll('[data-quick]'),function(b){
    b.addEventListener('click',function(){var t=b.getAttribute('data-quick');closeSheet();
      if(t==='stockin'||t==='stockadj'){go('sparepart-input');setTimeout(function(){var f=$(t==='stockin'?'siMatSearch':'adjMatSearch');if(f){f.scrollIntoView({block:'center'});f.focus()}},150);return}
      if(t==='sparepart-riwayat'){go('sparepart-riwayat?status=menunggu');return}
      if(t==='poc'){go('poc');setTimeout(function(){var f=$('pcs');if(f)f.focus()},150);return}
      go(t);
      setTimeout(function(){var f=document.querySelector('.screen.active input:not([type=hidden]):not([readonly])');if(f)f.focus()},150)})});
}
function openMore(ev){
  sheetTrigger=$('moreBtn');
  var cur=parseHash().route;
  var html='<div class="sheethead"><h2>Semua modul</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>';
  MODULE_GROUPS.forEach(function(g){
    var items=g[1].filter(function(m){return m[2]===1||(m[2]===2&&isAdmin())||(m[2]===3&&isSparepart())});
    if(!items.length)return;
    html+='<div class="group">'+esc(g[0])+'</div>';
    items.forEach(function(m){
      html+='<button type="button" class="modrow'+(m[0]===cur?' active':'')+'" data-mod="'+m[0]+'"'+(m[0]===cur?' aria-current="page"':'')+'>'+chip(MOD_ICON[m[0]],MOD_CAT[m[0]],'lg')+'<span class="modname">'+esc(m[1])+'</span></button>';
    });
  });
  html+='<div class="group">Akun</div><button type="button" class="modrow" id="sheetLogout">'+chip('logout','cat-netral','lg')+'<span class="modname">Keluar</span></button>';
  openSheet(html,'Semua modul');
  $('sheetClose').addEventListener('click',closeSheet);
  Array.prototype.forEach.call(document.querySelectorAll('[data-mod]'),function(b){
    b.addEventListener('click',function(){closeSheet();go(b.getAttribute('data-mod'))})});
  $('sheetLogout').addEventListener('click',async function(){closeSheet();
    try{await api('/api/logout','POST',{})}catch(e){}
    T='';ME=null;localStorage.removeItem('ess_t');localStorage.removeItem('ess_me');try{sessionStorage.removeItem('ess-splash-login')}catch(e){}setLoggedIn(false);hideMsg('loginMsg')});
}
function pendingList(){return DATA.issues.filter(function(x){return (x.status==='PENDING'||x.status==='PENDING_L2')}).sort(function(a,b){return a.id-b.id})}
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
  var ac=attentionQueue().total;
  /* Nav: Beranda, Monitoring, [Input quick action], Laporan, Lainnya.
     Peringatan satu pintu lewat lonceng topbar (kritik owner 13 Des 09:10). */
  /* Nav bawah owner: Profil ujung kiri, Lainnya sebelahnya, Input tengah,
     Beranda + Monitoring kanan. Tanpa notifikasi (lonceng panel atas saja). */
  var ini=((ME&&(ME.name||ME.username))||'ES').split(' ').map(function(w){return w[0]}).join('').slice(0,2).toUpperCase();
  $('bottomNav').innerHTML=
    '<button type="button" data-nav="beranda">'+ICONS.beranda+'<span>Beranda</span></button>'
    +'<button type="button" data-nav="monitoring">'+ICONS.utility+'<span>Monitoring</span></button>'
    +'<button type="button" class="center" id="quickBtn" aria-label="Input cepat" aria-haspopup="dialog" aria-expanded="false"><span class="circ">'+ICON2.zap+'</span><span>Input</span></button>'
    +'<button type="button" id="moreBtn" aria-label="Semua modul" aria-haspopup="dialog" aria-expanded="false">'+ICON2.more+'<span>Lainnya</span></button>'
    +'<button type="button" id="navProfile" aria-label="Profil pengguna" aria-haspopup="dialog" aria-expanded="false" aria-controls="popPanel"><span class="nav-ava">'+esc(ini)+'</span><span>Profil</span></button>';
  $('quickBtn').addEventListener('click',openQuick);
  $('moreBtn').addEventListener('click',openMore);
  $('navProfile').addEventListener('click',function(){openProfile($('navProfile'))});
  function sideBtn(n){var badge=(n[0]==='peringatan'&&ac?'<span class="badge">'+ac+'</span>':'');
    return'<button type="button" data-nav="'+n[0]+'" title="'+n[1]+'">'+(ICONS[n[0]]||ICON2.grid)+'<span>'+n[1]+'</span>'+badge+'</button>'}
  var spareNav=SPARE_NAV.filter(function(n){return n[0]!=='sparepart-input'||isSparepart()});
  $('sideNav').innerHTML=(canInput()||canIssue()||isManagement()?'<button type="button" id="sideQuickBtn" class="btn block mb12">Input cepat</button>':'')
    +'<div class="navgroup">Ringkasan</div>'+NAV.map(sideBtn).join('')
    +'<div class="navgroup">Utility</div>'+UTILITY_NAV.map(sideBtn).join('')
    +'<div class="navgroup">Sparepart</div>'+spareNav.map(sideBtn).join('')
    +'<div class="navgroup">Operasional</div>'+SIDE_EXTRA.map(sideBtn).join('')
    +(isAdmin()?'<div class="navgroup">Sistem</div>'+ADMIN_NAV.map(sideBtn).join(''):'');
  var sq=$('sideQuickBtn');if(sq){sq.setAttribute('aria-haspopup','dialog');sq.setAttribute('aria-expanded','false');sq.addEventListener('click',function(){sheetTrigger=sq;openQuick()})}
  Array.prototype.forEach.call(document.querySelectorAll('[data-nav]'),function(b){b.addEventListener('click',function(){go(b.getAttribute('data-nav'))})});
  Array.prototype.forEach.call(document.querySelectorAll('.subnav [data-go="sparepart-input"]'),function(b){b.hidden=!isSparepart()});
  var cur=document.querySelector('.screen.active');
  markNav(cur?cur.getAttribute('data-screen'):'beranda');
}
var ROUTES=['beranda','monitoring','utility-input','utility-riwayat','poc','gas-line','sparepart','sparepart-input','sparepart-pakai','sparepart-riwayat','sparepart-baru','peringatan','laporan','kalibrasi','pengguna','import','pengaturan','audit'];
var ROUTE_TITLE={beranda:'Beranda',monitoring:'Monitoring','utility-input':'Input Utility','utility-riwayat':'Riwayat Utility',poc:'POC','gas-line':'Ganti Line Gas',sparepart:'Stok Sparepart','sparepart-input':'Input Stok','sparepart-pakai':'Pengambilan & Pemakaian Sparepart','sparepart-riwayat':'Riwayat Pengambilan & Pemakaian','sparepart-baru':'Permintaan Sparepart Baru',peringatan:'Perlu perhatian',laporan:'Laporan',kalibrasi:'Kalibrasi',pengguna:'Pengguna',import:'Impor data',pengaturan:'Pengaturan',audit:'Catatan perubahan'};
var NAV_PARENT={beranda:'beranda',monitoring:'monitoring','utility-input':'input','utility-riwayat':'monitoring',poc:'input',sparepart:'lainnya','sparepart-input':'input','sparepart-pakai':'input','sparepart-riwayat':'lainnya','sparepart-baru':'lainnya',peringatan:'lainnya',laporan:'lainnya',kalibrasi:'lainnya',pengguna:'lainnya',import:'lainnya',pengaturan:'lainnya',audit:'lainnya'};
var PARAM_SPEC={
  beranda:{periode:['hari','minggu','bulan']},
  monitoring:{tab:['ringkasan','utility','kalibrasi','sparepart']},
  laporan:{tab:['ringkasan','utility','poc','sparepart'],rincian:['harian','poc','sparepart'],tanggal:'date',bulan:'month'},
  sparepart:{filter:['semua','fast','slow','critical','habis','menipis','nonaktif'],q:'text'},
  'sparepart-riwayat':{status:['semua','menunggu','disetujui','ditolak']},
  kalibrasi:{filter:['semua','terlambat','jatuh-tempo','selesai']},
  'utility-input':{tanggal:'date'},poc:{tanggal:'date'}};
var PARAM_DEFAULT={beranda:{periode:'hari'},monitoring:{tab:'ringkasan'},
  laporan:{},sparepart:{filter:'semua'},
  'sparepart-riwayat':{status:'semua'},kalibrasi:{filter:'semua'}};
var urlState={},scrollPos={};
var ROUTE_ALIAS={'laporan-utility':'laporan?tab=utility','monitoring-utility':'monitoring'};
function parseHash(){
  var h=(location.hash||'').replace(/^#/,'');
  if(ROUTE_ALIAS[h])h=ROUTE_ALIAS[h];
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
  var np=$('navProfile');if(np&&popKind!=='profile')np.classList.remove('active');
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
  var sideTarget=name;
  if(!document.querySelector('#sideNav [data-nav="'+name+'"]'))
    sideTarget={'sparepart-input':'sparepart','sparepart-pakai':'sparepart','sparepart-riwayat':'sparepart','sparepart-baru':'sparepart',
      'utility-input':'monitoring','utility-riwayat':'monitoring'}[name]||name;
  Array.prototype.forEach.call(document.querySelectorAll('#sideNav [data-nav]'),function(b){
    var on=b.getAttribute('data-nav')===sideTarget;
    b.classList.toggle('active',on);
    if(on)b.setAttribute('aria-current','page');else b.removeAttribute('aria-current')});
  Array.prototype.forEach.call(document.querySelectorAll('.subnav [data-go]'),function(b){
    if(b.getAttribute('data-go')===name)b.setAttribute('aria-current','page');
    else b.removeAttribute('aria-current')});
}
function applyUrlState(route,params){
  if(route==='beranda'){
    utilPeriod={hari:'today',minggu:'week',bulan:'month'}[params.periode||'hari']||'today';
    Array.prototype.forEach.call(document.querySelectorAll('#utilPeriod button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-period')===utilPeriod))});
    if(DATA.meters.length)renderUtilBoxes();
  }
  if(route==='monitoring'){setMonTab((params&&params.tab)||'ringkasan',false)}
  if(route==='laporan'){
    if(params.kel)LAP.kel=params.kel;
    if(params.per)LAP.per=params.per;
    if(params.grup)LAP.grup=params.grup;
    if(params.bulan)LAP.bulan=params.bulan;
    if(params.tahun)LAP.tahun=+params.tahun;
    if(ME)renderRoleHome();
  }
  if(route==='sparepart'){
    stockFilter=params.filter||'semua';
    Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(x){
      x.setAttribute('aria-pressed',String(x.getAttribute('data-sf')===stockFilter))});
    if(params.q){$('stockSearch').value=params.q;
      setTimeout(function(){setUrlState('sparepart',{q:null},false)},0)}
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
  if(route==='poc'&&params.tanggal)$('pdate').value=params.tanggal;
}
function go(target,push){
  if(typeof closePop==='function'&&!$('popPanel').hidden)closePop();closeSheet();
  var route=String(target||'beranda'),params={};
  var qi=route.indexOf('?');
  if(qi>-1){var tmp=route;route=tmp.slice(0,qi);
    tmp.slice(qi+1).split('&').forEach(function(kv){var i=kv.indexOf('=');
      if(i>-1)params[decodeURIComponent(kv.slice(0,i))]=decodeURIComponent(kv.slice(i+1))})}
  if(route==='utility')route='monitoring';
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
    setTimeout(function(){showMsg('homeMsg','Layar itu khusus Administrator.','warn');setTimeout(function(){hideMsg('homeMsg')},4000)},0);
  }
  var vp=validParams(route,push===false?params:Object.assign({},urlState[route]||{},params));
  urlState[route]=vp.params;
  if(route==='kalibrasi')loadCalibration();
  if(route==='utility-input')stampUTime();
  if(route==='pengguna')loadUsers();
  if(route==='pengaturan')loadSettings(true);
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
    Array.prototype.forEach.call(document.querySelectorAll('.role'),function(e){e.textContent=roleName(ME.role)+''});
    var pb=$('avatarInit');if(pb)pb.textContent=(nm||'ES').split(' ').map(function(w){return w[0]}).join('').slice(0,2).toUpperCase();
    var sic=$('stockInCard');if(sic)sic.hidden=!isSparepart();var sil=$('stockInLocked');if(sil)sil.hidden=isSparepart();
    var ic=$('issueCard');if(ic)ic.hidden=!canIssue();refreshIssueReceiver();
    var il=$('issueLocked');if(il)il.hidden=canIssue();
    var rc=$('reqCard');if(rc)rc.hidden=!canIssue();
    var rl=$('reqLocked');if(rl)rl.hidden=canIssue();
    var uf=$('utilityForm');if(uf)uf.hidden=!canInput();
    var ul=$('utilityLocked');if(ul)ul.hidden=canInput();
    var pf=$('pocForm');if(pf&&pf.closest('.card'))pf.closest('.card').hidden=!canInput();
    var pn=$('pocRoleNote');if(pn)pn.hidden=canInput();
}
  if(!on){$('pass').value='';var un=$('username');if(un)setTimeout(function(){un.focus()},50)}
}
async function loadAll(){
  var res=await Promise.all([api('/api/meters'),api('/api/materials'),api('/api/utility'),api('/api/poc'),api('/api/sparepart/issue')]);
  DATA.meters=res[0]||[];DATA.materials=res[1]||[];DATA.materialsManage=null;
  if(isSparepart()||isAdmin()){try{DATA.materialsManage=await api('/api/materials?include_inactive=1')}catch(e){DATA.materialsManage=null}}DATA.utility=res[2]||[];DATA.poc=res[3]||[];DATA.issues=res[4]||[];DATA.stockIns=[];DATA.gasLine={records:[],segments:[]};try{DATA.gasLine=await api('/api/gas/line-change')}catch(e){}DATA.points=[];try{DATA.points=await api('/api/utility/point')}catch(e){}
  if(isSparepart()){try{DATA.stockIns=await api('/api/sparepart/stock-in')}catch(e){DATA.stockIns=[]}}
  try{DATA.requests=await api('/api/sparepart/requests')}catch(e){DATA.requests=[]}
  try{DATA.master=await api('/api/master/line-mesin');populateLineSelects()}catch(e){DATA.master={lines:[],machines:[]}}
  try{DATA.settings=await api('/api/config');applySettings()}catch(e){DATA.settings=null}
  try{DATA.cal=await api('/api/calibration')}catch(e){DATA.cal=null}
  DATA.overview=null;
  if(ME&&['management','spv','shiftleader','admin','administrator'].indexOf(ME.role)>-1){
    try{DATA.overview=await api('/api/overview')}catch(e){DATA.overview=null}}
  if(selectedMatId&&!DATA.materials.some(function(m){return m.id===selectedMatId}))selectedMatId=null;
  if(selectedSiMatId&&!DATA.materials.some(function(m){return m.id===selectedSiMatId}))selectedSiMatId=null;
  syncPushSubscription();refreshPushUI();
  matInfo();siMatInfo();buildNav();renderUFields();renderGasLine();renderBeranda();renderUtility();renderHistory();renderMonitoringSpare();renderMonitoringAll();renderPocSummary();renderReport7();renderStockIn();renderRequests();
  document.body.classList.add('ready');
}
var selectedMatId=null,selectedSiMatId=null;
function selectedMat(){return DATA.materials.filter(function(x){return x.id===selectedMatId})[0]||null}
function matInfo(){
  var m=selectedMat(),qty=parseID(($('qty')||{}).value||'');
  var warn=$('matStockWarn');
  if(!m){if($('matUnit'))$('matUnit').value='—';
    if($('matTotal'))$('matTotal').textContent='—';
    if(warn){warn.hidden=true;warn.innerHTML=''}
    if($('issueBtnReason'))$('issueBtnReason').textContent='Pilih material dulu untuk mengirim permintaan.';
    if($('matInfo'))$('matInfo').textContent=DATA.materials.length?'Ketik minimal 2 huruf, lalu pilih material.':'Belum ada material tercatat.';
    return}
  var res=DATA.issues.filter(function(x){return x.material_id===m.id&&(x.status==='PENDING'||x.status==='PENDING_L2')}).reduce(function(a,x){return a+x.qty},0);
  var avail=m.stock-res,u=unitLabel(m.unit);
  $('matUnit').value=u;
  $('matTotal').textContent=isFinite(qty)&&qty>0?(priceValidJs(m)?rp(qty*m.last_price):'—'):'—';
  var info=namaTampil(m.name)+', kode '+m.code+', '+(priceValidJs(m)?'harga satuan '+rp(m.last_price):'harga satuan belum ditetapkan, nilai pengambilan & pemakaian belum dihitung')
    +'. Stok tercatat '+num(m.stock)+' '+u+', sudah dipesan '+num(res)+' '+u+', tersedia '+num(avail)+' '+u+'.';
  if(m.stock_set===false)info+=' Stok awal belum ditetapkan.';
  if(isFinite(qty)&&qty>0)info+=qty>avail?' Jumlah melebihi stok tersedia. Isi alasan persetujuan khusus di bawah agar permintaan bisa diajukan; persetujuan L1 Shift Leader lalu L2 SPV.':' Sesudah pengambilan & pemakaian tersisa '+num(avail-qty)+' '+u+'.';
  $('matInfo').textContent=info;
  if(warn){
    if(m.stock_set!==false&&avail<=0){
      warn.hidden=false;
      warn.innerHTML='<b>'+(avail<0?'Stok minus — tersedia '+num(avail)+' '+esc(u):'Stok habis — tersedia 0 '+esc(u))+'</b>'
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
function usageDisp(m,r){if(r&&(r.legacy_kg||r.usage_only))return r.usage;if(r&&m&&m.multiply>=1000&&r.usage>10)return r.usage;return r.usage*multOf(m)}
function applySettings(){var m=DATA.meters.filter(function(x){return x.id===GAS_ID})[0];
  if(m&&isFinite(m.tariff)&&m.tariff>0)GAS_PRICE=m.tariff;
  if(DATA.settings&&isFinite(DATA.settings.gas_factor2)&&DATA.settings.gas_factor2>0)GAS_F2=Number(DATA.settings.gas_factor2);
  if(DATA.settings&&isFinite(DATA.settings.gas_factor1)&&DATA.settings.gas_factor1>0)GAS_F1=Number(DATA.settings.gas_factor1)}
function limitLine(st){return st.limit>0?('dari batas '+num(st.limit)+' '+st.limitUnit+', '+Math.round(st.pct)+'%, '+(st.remain>=0?('sisa '+num(st.remain)+' '+st.limitUnit):('lebih '+num(-st.remain)+' '+st.limitUnit))):''}
function meterStatus(m,td){
  var lim=LIMITS[m.id]||{v:0,u:unitLabel(m.unit)};
  var t=DATA.utility.filter(function(x){return x.meter_id===m.id&&x.date===td})[0];
  if(!t)return{state:'miss',label:m.id===3?'Pemakaian terakhir':'Belum diisi',pillCls:'neutral',barCls:'normal',pct:0,limit:lim.v,limitUnit:lim.u,usage:0,remain:lim.v,over:false,today:null};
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
function niceCeil(v){if(!(v>0))return 1;var p=Math.pow(10,Math.floor(Math.log10(v))),f=v/p;
  var nf=f<=1?1:f<=1.5?1.5:f<=2?2:f<=2.5?2.5:f<=3?3:f<=4?4:f<=5?5:f<=6?6:f<=8?8:10;return nf*p}
function labelMask(x,y,w,anchor){var rx=anchor==='end'?x-w:anchor==='middle'?x-w/2:x;
  return '<rect x="'+rx.toFixed(1)+'" y="'+(y-11).toFixed(1)+'" width="'+w+'" height="15" rx="3" fill="'+C.card+'"/>'}
document.addEventListener('keydown',function(ev){
  var t=ev.target;if(!t||!t.classList||!t.classList.contains('chart-pt'))return;
  if(ev.key!=='ArrowLeft'&&ev.key!=='ArrowRight')return;
  ev.preventDefault();
  var pts=Array.prototype.slice.call(t.closest('svg').querySelectorAll('.chart-pt'));
  var i=pts.indexOf(t),n=ev.key==='ArrowRight'?Math.min(pts.length-1,i+1):Math.max(0,i-1);
  pts.forEach(function(x){x.setAttribute('tabindex','-1')});
  pts[n].setAttribute('tabindex','0');pts[n].focus();
});
function barChart(days,totals,el){
  var withData=days.filter(function(k){return totals[k]!=null});
  var rawMax=Math.max.apply(null,days.map(function(k){return totals[k]||0}))||1;
  var max=niceCeil(rawMax*1.1);
  var avg=withData.length?withData.reduce(function(a,k){return a+totals[k]},0)/withData.length:0;
  var maxDay=days[0],maxV=0;days.forEach(function(k){if(totals[k]>maxV){maxV=totals[k];maxDay=k}});
  var W=chartWidth(el),H=196,base=152,top=30,left=W<380?52:64,right=14,n=days.length,slot=(W-left-right)/n,bw=Math.min(36,slot*0.62);
  function Y(v){return base-(v/max)*(base-top)}
  var kosong=days.length-withData.length;
  var rentang=rentangLabel(days[0],days[n-1]);
  var aria='Grafik batang biaya utility '+n+' hari ('+rentang+'), tercatat '+withData.length+' dari '+n+' hari, tertinggi '+tgl(maxDay)+' '+rpShort(maxV)+', rata-rata hari tercatat '+rpShort(avg)+(kosong?', '+kosong+' hari belum diisi':'')+(days.indexOf(today())>-1?'. Emas adalah hari ini.':'.');
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(aria)+'"><title>'+esc(aria)+'</title><desc>'+esc(aria)+'</desc>';
  [0,1/3,2/3,1].forEach(function(f){
    var v=max*f,y=Y(v);
    s+='<line class="gridline" x1="'+left+'" y1="'+y.toFixed(1)+'" x2="'+(W-right)+'" y2="'+y.toFixed(1)+'" stroke-dasharray="3 4"/>';
    s+='<text x="'+(left-8)+'" y="'+(y+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+C.muted+'">'+rpShort(v)+'</text>';
  });
  if(avg>0){var avgY=Y(avg);
    s+='<line x1="'+left+'" y1="'+avgY.toFixed(1)+'" x2="'+(W-right)+'" y2="'+avgY.toFixed(1)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="6 4"/>';
    var avgTxt='rata-rata hari tercatat '+rpShort(avg);
    s+=labelMask(W-right-4,Math.max(12,avgY-6),avgTxt.length*6.2+6,'end');
    s+='<text x="'+(W-right-4)+'" y="'+Math.max(12,avgY-6).toFixed(1)+'" text-anchor="end" font-size="11" font-weight="600" fill="'+C.muted+'">'+avgTxt+'</text>';}
  days.forEach(function(k,i){
    var v=totals[k],h=v==null?0:Math.max(2,(v/max)*(base-top)),x=left+i*slot+(slot-bw)/2,isToday=k===today(),cx=left+i*slot+slot/2;
    var tab=(isToday||i===n-1)?'0':'-1';
    if(v==null){
      s+='<rect class="chart-pt" tabindex="'+tab+'" role="img" aria-label="'+esc(tgl(k)+', belum diisi')+'" data-tip="'+esc(tgl(k)+': belum diisi')+'" x="'+(left+i*slot).toFixed(1)+'" y="'+top+'" width="'+slot.toFixed(1)+'" height="'+(base-top)+'" fill="transparent"><title>'+tgl(k)+': belum diisi</title></rect>';
      s+='<text x="'+cx.toFixed(1)+'" y="'+(base-6)+'" text-anchor="middle" font-size="13" font-weight="700" fill="'+C.muted+'">—</text>';
    }else{
      var r=Math.min(4,bw/2,h),y=base-h;
      s+='<path class="chart-pt" tabindex="'+tab+'" role="img" aria-label="'+esc(tgl(k)+', '+rp(v)+(isToday?', hari ini':''))+'" data-tip="'+esc(tgl(k)+': '+rp(v))+'" d="M'+x.toFixed(1)+' '+base+' L'+x.toFixed(1)+' '+(y+r).toFixed(1)+' Q'+x.toFixed(1)+' '+y.toFixed(1)+' '+(x+r).toFixed(1)+' '+y.toFixed(1)+' L'+(x+bw-r).toFixed(1)+' '+y.toFixed(1)+' Q'+(x+bw).toFixed(1)+' '+y.toFixed(1)+' '+(x+bw).toFixed(1)+' '+(y+r).toFixed(1)+' L'+(x+bw).toFixed(1)+' '+base+' Z" fill="'+(isToday?C.gold:C.primary)+'"'+(isToday?' stroke="'+C.goldInk+'" stroke-width="1.5"':'')+'><title>'+tgl(k)+': '+rp(v)+'</title></path>';
    }
    if(v>0&&(isToday||k===maxDay)){var vx=Math.min(Math.max(cx,34),W-34),vy=Math.max(14,base-h-7);
      s+=labelMask(vx,vy,rpShort(v).length*7+8,'middle');
      s+='<text x="'+vx.toFixed(1)+'" y="'+vy.toFixed(1)+'" text-anchor="middle" font-size="12" font-weight="700" fill="'+C.ink+'">'+rpShort(v)+'</text>';}
    var d=parseD(k),showLabel=n<=7||(n<=16?i%2===0:(i%5===0||i===n-1))||isToday;
    if(showLabel){
      s+='<text x="'+cx.toFixed(1)+'" y="'+(base+20)+'" text-anchor="middle" font-size="'+(n<=7?10:11)+'" font-weight="'+(isToday?'700':'500')+'" fill="'+(isToday?C.ink:C.muted)+'">'+(n>7?(+k.split('-')[2]):HARI3[d.getDay()]+' '+(+k.split('-')[2]))+'</text>';
      if(v==null)s+='<line x1="'+(cx-9).toFixed(1)+'" y1="'+(base+25)+'" x2="'+(cx+9).toFixed(1)+'" y2="'+(base+25)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="3 3"/>';
    }
  });
  s+='<line x1="'+left+'" y1="'+base+'" x2="'+(W-right)+'" y2="'+base+'" stroke="'+C.line+'" stroke-width="1"/></svg>';
  return{svg:s,caption:''};
}
var trendDays=7,freqDays=90;
function trendChart(mid){
  var m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(!m)return'';
  var lim=LIMITS[mid]||{v:0,u:unitLabel(m.unit)};
  var days=[];for(var di=trendDays-1;di>=0;di--)days.push(shiftDay(today(),-di));var rentang=rentangLabel(days[0],days[days.length-1]);
  var pts=days.map(function(dt){var r=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date===dt})[0];
    return r?{date:dt,usage:(mid===GAS_ID?gasKgOf(r):usageDisp(m,r))}:null});
  var rec=pts.filter(Boolean);
  if(rec.length===0)return'<p class="empty">Belum ada data '+esc(meterLabel(m.id,m.name))+' '+trendDays+' hari ('+rentang+').</p>';
  if(rec.length===1)return'<p class="empty">'+esc(meterLabel(m.id,m.name))+': 1 hari tercatat '+tgl(rec[0].date)
    +' — '+num(rec[0].usage)+' '+esc(unitLabel(m.unit))+', dari '+trendDays+' hari ('+rentang+').</p>';
  var vals=rec.map(function(p){return p.usage});
  var max=niceCeil(Math.max.apply(null,vals.concat([lim.v]))*1.1)||1;
  var avg=vals.reduce(function(a,v){return a+v},0)/vals.length;
  var hi=rec.reduce(function(a,p){return p.usage>a.usage?p:a},rec[0]);
  var lastRec=rec[rec.length-1];
  var W=chartWidth($('trendBox')),H=196,base=152,top=30,left=W<380?44:56,right=14;
  function X(dt){return(left+days.indexOf(dt)*((W-left-right)/(days.length-1)))}
  function Y(v){return base-(v/max)*(base-top)}
  var aria='Grafik garis '+meterLabel(m.id,m.name)+', '+trendDays+' hari ('+rentang+'), tercatat '+rec.length+' dari '+trendDays+' hari'
    +' ('+rentangLabel(rec[0].date,lastRec.date)+'), rata-rata hari tercatat '+num(avg)+' '+unitLabel(m.unit)
    +', tertinggi '+num(hi.usage)+' '+unitLabel(m.unit)+' pada '+tgl(hi.date)
    +'. Garis putus pada hari tanpa catatan. Emas adalah hari tercatat terakhir.';
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(aria)+'"><title>'+esc(aria)+'</title>';
  [0,1/3,2/3,1].forEach(function(f){
    var v=max*f,y=Y(v);
    s+='<line class="gridline" x1="'+left+'" y1="'+y.toFixed(1)+'" x2="'+(W-right)+'" y2="'+y.toFixed(1)+'" stroke-dasharray="3 4"/>';
    s+='<text x="'+(left-8)+'" y="'+(y+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+C.muted+'">'+num(v)+'</text>';
  });
  s+='<line x1="'+left+'" y1="'+Y(avg).toFixed(1)+'" x2="'+(W-right)+'" y2="'+Y(avg).toFixed(1)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="6 4"/>';
  var avgY2=(lim.v>0&&Math.abs(Y(avg)-Y(lim.v))<14)?Y(avg)+16:Math.max(12,Y(avg)-6);
  var avgTxt2='rata-rata '+num(avg)+' '+unitLabel(m.unit);
  s+=labelMask(left+4,avgY2,avgTxt2.length*6.2+6,'start');
  s+='<text x="'+(left+4)+'" y="'+avgY2.toFixed(1)+'" text-anchor="start" font-size="11" font-weight="600" fill="'+C.muted+'">'+esc(avgTxt2)+'</text>';
  if(lim.v>0){s+='<line x1="'+left+'" y1="'+Y(lim.v).toFixed(1)+'" x2="'+(W-right)+'" y2="'+Y(lim.v).toFixed(1)+'" stroke="var(--danger)" stroke-width="1.25"/>';
    var limTxt='Batas '+num(lim.v)+' '+lim.u;
    s+=labelMask(W-right,Math.max(12,Y(lim.v)-5),limTxt.length*6.2+6,'end');
    s+='<text x="'+(W-right)+'" y="'+Math.max(12,Y(lim.v)-5).toFixed(1)+'" text-anchor="end" font-size="11" font-weight="600" fill="var(--danger)">'+esc(limTxt)+'</text>'}
  var run=[];
  function flush(){
    if(run.length>1){
      s+='<path d="'+run.map(function(p,i){return(i===0?'M':'L')+X(p.date).toFixed(1)+' '+Y(p.usage).toFixed(1)}).join(' ')
        +' L'+X(run[run.length-1].date).toFixed(1)+' '+base+' L'+X(run[0].date).toFixed(1)+' '+base+' Z" fill="'+C.primary+'" opacity="0.08"/>';
      s+='<path d="'+run.map(function(p,i){return(i===0?'M':'L')+X(p.date).toFixed(1)+' '+Y(p.usage).toFixed(1)}).join(' ')
        +'" fill="none" stroke="'+C.primary+'" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>';
    }
    run=[];
  }
  var kosongDates=[];
  pts.forEach(function(p,i){
    if(!p){flush();kosongDates.push(days[i]);return}
    run.push(p);
  });
  flush();
  rec.forEach(function(p){
    var emas=p===lastRec;
    if(trendDays>14&&!emas&&p!==hi)return;
    s+='<circle class="chart-pt" tabindex="'+(emas?'0':'-1')+'" role="img" aria-label="'+esc(tgl(p.date)+', '+num(p.usage)+' '+unitLabel(m.unit))+'" data-tip="'+esc(tgl(p.date)+': '+num(p.usage)+' '+unitLabel(m.unit))+'" cx="'+X(p.date).toFixed(1)+'" cy="'+Y(p.usage).toFixed(1)+'" r="'+(emas?5:3.5)+'" fill="'+(emas?C.gold:(p===hi?C.card:C.card))+'" stroke="'+(emas?C.goldInk:C.primary)+'" stroke-width="2"><title>'+tgl(p.date)+': '+num(p.usage)+' '+esc(unitLabel(m.unit))+'</title></circle>';
    if(emas)s+='<text x="'+Math.min(Math.max(X(p.date),34),W-34).toFixed(1)+'" y="'+Math.max(14,Y(p.usage)-12).toFixed(1)+'" text-anchor="middle" font-size="12" font-weight="700" fill="'+C.ink+'">'+num(p.usage)+' '+esc(unitLabel(m.unit))+'</text>';
    else if(p===hi)s+='<text x="'+Math.min(Math.max(X(p.date),30),W-30).toFixed(1)+'" y="'+Math.max(14,Y(p.usage)-12).toFixed(1)+'" text-anchor="middle" font-size="12" font-weight="700" fill="'+C.ink+'">'+num(p.usage)+'</text>';
  });
  var lastLabelX=-999;
  days.forEach(function(dt,di){
    var step=trendDays>14?5:(trendDays>7?2:1);
    var isLast=di===days.length-1;
    if(di%step!==0&&!isLast)return;
    if(!isLast&&X(dt)-lastLabelX<36)return;
    if(isLast&&X(dt)-lastLabelX<36&&lastLabelX>-900){/* label terakhir menang: hapus label sebelumnya tidak mungkin, geser anchor */}
    lastLabelX=X(dt);
    var kosong=kosongDates.indexOf(dt)>-1;
    s+='<text x="'+X(dt).toFixed(1)+'" y="'+(base+20)+'" text-anchor="'+(di===0?'start':(isLast?'end':'middle'))+'" font-size="11" fill="'+C.muted+'">'+(trendDays>7?tglShort(dt):HARI3[parseD(dt).getDay()]+' '+(+dt.split('-')[2]))+'</text>';
    if(kosong)s+='<line x1="'+(X(dt)-12).toFixed(1)+'" y1="'+(base+25)+'" x2="'+(X(dt)+12).toFixed(1)+'" y2="'+(base+25)+'" stroke="'+C.muted+'" stroke-width="1.5" stroke-dasharray="3 3"/>';
  });
  s+='<line x1="'+left+'" y1="'+base+'" x2="'+(W-right)+'" y2="'+base+'" stroke="'+C.line+'" stroke-width="1"/></svg>';
  return s;
}
var selMeter=5,HOME_METER_ORDER=[5,4,1,2],HOME_METER_LABEL={5:'LWBP',4:'WBP',1:'Air PDAM',2:'Gas LPG'};
function dayTrend(mid,td){
  var m=DATA.meters.filter(function(x){return x.id===mid})[0],nm=m?meterLabel(m.id,m.name):'Meter';
  var t=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date===td})[0];
  if(!t)return{cls:'none',html:'',aria:nm+', belum ada data hari ini'};
  var prior=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date<td}).sort(function(a,b){return a.date<b.date?1:-1})[0];
  if(!prior||!prior.usage)return{cls:'none',html:'—',aria:nm+', belum ada pembanding sebelumnya'};
  var label=prior.date===shiftDay(td,-1)?'vs kemarin ('+tglShort(prior.date)+')':'vs '+tglShort(prior.date);
  if(t.usage===prior.usage)return{cls:'flat',html:ICON2.minus+'Sama 0,0% <span class="cmp">'+label+'</span>',aria:nm+', sama dibanding '+label};
  var d=(t.usage-prior.usage)/prior.usage*100,up=t.usage>prior.usage;
  var p=Math.abs(d).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1});
  return{cls:up?'up':'down',html:(up?ICON2.arrowUp:ICON2.arrowDown)+(up?'Naik ':'Turun ')+p+'% <span class="cmp">'+label+'</span>',aria:nm+(up?' naik ':' turun ')+p+' persen dibanding '+label};
}
function issueStage(x){return x.status==='PENDING'?1:(x.status==='PENDING_L2'?2:0)}
function stageRoleJs(st){return st===1?'shiftleader':'spv'}
function stageLabelJs(st){return st===1?'L1 Shift Leader':'L2 SPV'}
function canApproveStage(x){var st=issueStage(x);return !!(ME&&st&&(ME.role===stageRoleJs(st)||isAdmin())&&x.requested_by!==myId()&&!(st===2&&x.l1_by===myId()))}
function approveButtons(x){
  var st=issueStage(x);if(!st)return'';
  if(ME&&x.requested_by===myId()){
    if(st===1)return'<div class="meta">Permintaan sendiri, menunggu L1 Shift Leader</div><div class="rowact2"><button class="btn danger small" type="button" data-reject="'+x.id+'">Batalkan</button></div>';
    return'<div class="meta">Disetujui L1, menunggu L2 SPV</div>';
  }
  if(!canApproveStage(x))return'<div class="meta">Menunggu '+stageLabelJs(st)+'</div>';
  return'<div class="rowact2"><button class="btn small" type="button" data-approve="'+x.id+'">Setujui '+stageLabelJs(st)+'</button><button class="btn danger small" type="button" data-reject="'+x.id+'">Tolak</button></div>';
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
function bufferGlobal(m){return m.buffer_stock!=null?m.buffer_stock:(m.buffer!=null?m.buffer:null)}
function isHabis(m){return !m.inactive&&m.active!==false&&m.stock_set!==false&&availOf(m)<=0}
function isMenipis(m){if(m.inactive||m.active===false||m.stock_set===false)return false;var av=availOf(m),buf=bufferGlobal(m);return av>0&&((buf!=null&&av<=buf)||(buf==null&&av<=5))}
function availOf(m){
  var res=DATA.issues.filter(function(x){return x.material_id===m.id&&(x.status==='PENDING'||x.status==='PENDING_L2')}).reduce(function(a,x){return a+x.qty},0);
  return m.stock-res;
}
function attentionQueue(){
  var td=today(),groups=[];
  var role=ME?ME.role:'';
  var lihatInput=role!=='sparepart';
  /* Utility dicatat keesokan harinya, pemakaian sparepart hari yang
     sama. Hari berjalan tidak ditandai; yang ditandai hanya kemarin
     yang kosong. Solar tidak dipakai terus-menerus: tidak ditandai. */
  var kemarin=shiftDay(td,-1),stale=[];
  DATA.meters.forEach(function(m){
    if(m.id===3)return;
    if(DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===kemarin}))return;
    stale.push({nama:meterLabel(m.id,m.name),last:lastOfMeter(m.id)});
  });
  var lastPoc=DATA.poc.slice().sort(function(a,b){return a.date<b.date?1:-1})[0]||null;
  if(lastPoc&&!DATA.poc.some(function(x){return x.date===kemarin}))
    stale.push({nama:'POC',last:lastPoc,poc:true});
  function namaList(list){return list.map(function(x){return x.nama}).join(', ')}
  function terakhirLengkap(list){
    var ds=list.map(function(x){return x.last?x.last.date:null}).filter(Boolean).sort();
    return ds.length?ds[0]:null;
  }
  if(lihatInput&&stale.length){
    var onlyPoc=stale.every(function(x){return x.poc});
    var oldest=terakhirLengkap(stale);
    groups.push({kind:'input_terlambat',p:0,icon:'triangle',cat:'cat-warn',pill:'Belum diisi',pillCls:'bad',
      count:stale.length,title:stale.length+' input belum diisi',
      meta:namaList(stale),
      go:onlyPoc?'poc':('utility-input'+(oldest?'?tanggal='+oldest:''))});
  }
  var cal=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
  var calLate=cal.filter(function(x){return x.computed_status==='TERLAMBAT'});
  if(calLate.length){
    var per={};calLate.forEach(function(x){per[x.period]=1});
    var periods=Object.keys(per).sort();
    groups.push({kind:'kalibrasi_terlambat',p:0,icon:'calendarClock',cat:'cat-util',pill:'Lewat jadwal',pillCls:'bad',
      count:calLate.length,title:calLate.length+' alat kalibrasi lewat jadwal',
      meta:(function(){var ds=calLate.map(function(x){return x.due_date}).filter(Boolean).sort();return ds.length?'jatuh tempo '+tgl(ds[0]):''})(),
      codes:calLate.map(function(x){return x.code}),
      go:'kalibrasi?filter=terlambat'});
  }
  var pendAll=pendingList();
  var pend=pendAll.filter(function(x){return isAdmin()||ME&&ME.role===stageRoleJs(issueStage(x))||x.requested_by===myId()});
  if(pend.length){
    var nilai=pend.reduce(function(a,x){return a+(x.amount||0)},0);
    var tertua=pend.slice().sort(function(a,b){return a.date<b.date?-1:1})[0];
    groups.push({kind:'persetujuan',p:1,icon:'clipboardCheck',cat:'cat-ok',pill:'Menunggu',pillCls:'wait',
      count:pend.length,
      title:(pend===pendAll?pend.length+' pengambilan & pemakaian menunggu persetujuan':pend.length+' permintaan Anda menunggu persetujuan'),
      meta:rp(nilai),
      go:'sparepart-riwayat?status=menunggu'});
  }
  var habis=DATA.materials.filter(isHabis);
  if(habis.length){
    var defisit=habis.filter(function(m){return availOf(m)<0}).length;
    groups.push({kind:'stok_habis',p:1,icon:'package',cat:'cat-stok',pill:'Stok habis',pillCls:'bad',
      count:habis.length,title:habis.length+' material stok habis',
      meta:isSparepart()?'Catat barang masuk':'Perlu barang masuk',
      go:'sparepart?filter=habis'});
  }
  var calDue=cal.filter(function(x){return x.computed_status==='JATUH_TEMPO'});
  if(calDue.length){
    groups.push({kind:'kalibrasi_jatuh',p:2,icon:'calendarCheck',cat:'cat-util',pill:'Jatuh tempo',pillCls:'warn',
      count:calDue.length,title:calDue.length+' alat kalibrasi '+periodeLabel(calDue[0].period),
      meta:calDue[0].due_date?'jatuh tempo '+tgl(calDue[0].due_date):'',
      codes:calDue.map(function(x){return x.code}),
      go:'kalibrasi?filter=jatuh-tempo'});
  }
  var menipis=DATA.materials.filter(isMenipis);
  if(menipis.length){
    groups.push({kind:'stok_menipis',p:3,icon:'package',cat:'cat-warn',pill:'Stok menipis',pillCls:'warn',
      count:menipis.length,title:menipis.length+' material stok menipis',
      meta:'Tersedia 5 atau kurang',go:'sparepart?filter=menipis'});
  }
  groups.sort(function(a,b){return a.p-b.p});
  return{groups:groups,total:groups.reduce(function(a,g){return a+g.count},0)};
}
function alertRowHtml(g){
  return '<button type="button" class="alertrow" data-go="'+g.go+'" aria-label="'+esc(g.title+'. '+g.meta)+'">'
    +chip(g.icon,g.cat||'cat-warn','md')
    +'<span class="grow"><b>'+esc(g.title)+'</b>'+(g.meta?'<span class="meta">'+esc(g.meta)+'</span>':'')+'</span>'
    +'<span class="chev">'+ICON2.chevR+'</span></button>';
}
function renderAlerts(){
  var q=attentionQueue(),card=$('alertCard');
  if(card){
    card.hidden=false;
    var cnt=$('alertCount');
    if(cnt){cnt.hidden=true;cnt.textContent=''}
    var attn=$('attnLine');
    if(attn)attn.innerHTML='Lihat semua<span id="alertChev"></span>';
    var ai=$('alertIcon');if(ai&&!ai.innerHTML)ai.innerHTML=ICON2.bell;
    var ch=$('alertChev');if(ch&&!ch.innerHTML)ch.innerHTML=ICON2.chevR;
    var show=q.groups.slice(0,2),sisa=q.groups.length-show.length;
    $('alertList').innerHTML=q.groups.length
      ?show.map(alertRowHtml).join('')
        +(sisa>0?'<button type="button" class="alertrow" data-go="peringatan"><span class="grow"><b>+'+sisa+' kelompok lainnya</b></span><span class="chev">'+ICON2.chevR+'</span></button>':'')
      :'<p class="empty">Semua tercatat. Tidak ada yang menunggu tindakan.</p>';
    Array.prototype.forEach.call($('alertList').querySelectorAll('[data-go]'),function(b){
      b.addEventListener('click',function(){go(b.getAttribute('data-go'))})});
  }
  var dot=$('bellDot');
  if(dot){dot.hidden=!q.total;dot.textContent=q.total>99?'99+':q.total;
    $('bellBtn').setAttribute('aria-label','Perlu perhatian'+(q.total?', '+q.total+' item':''))}
  return q;
}
var kpiPrev={};
function countUp(el,to){
  if(!el||!isFinite(to))return;
  var from=kpiPrev[el.dataset.kpi];
  kpiPrev[el.dataset.kpi]=to;
  if(from==null||from===to||window.matchMedia('(prefers-reduced-motion: reduce)').matches){el.textContent=num(to);return}
  var t0=performance.now(),dur=550;
  function step(t){var k=Math.min(1,(t-t0)/dur),e=1-Math.pow(1-k,3);
    el.textContent=num(Math.round(from+(to-from)*e));
    if(k<1&&el.isConnected)requestAnimationFrame(step)}
  requestAnimationFrame(step);
}
function renderKpis(nToday,allIds,pend){
  var td=today();
  var groups=[[4,5],[1],[2]];
  /* KPI menghitung grup yang kemarin kosong, bukan hari ini. Solar
     tidak dihitung: pemakaiannya tidak terus-menerus. */
  var kemarin=shiftDay(td,-1);
  var belumGrup=groups.filter(function(ids){return !ids.every(function(id){
    return DATA.utility.some(function(r){return r.meter_id===id&&r.date===kemarin})})}).length;
  var habis=DATA.materials.filter(isHabis).length;
  var cal=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
  var calNext=cal.filter(function(x){return x.computed_status==='JATUH_TEMPO'||x.computed_status==='TERLAMBAT'})
    .sort(function(a,b){return (a.due_date||a.period)<(b.due_date||b.period)?-1:1});
  var calLateN=calNext.filter(function(x){return x.computed_status==='TERLAMBAT'}).length;
  var calLabel='Kalibrasi',calNum=calLateN||calNext.length;
  var calSub=calLateN?'lewat jadwal':(calNext.length?'jatuh tempo':'');
  var calCls=calLateN?'bad':'warn';
  var kpis=[
    {key:'util',icon:'zap',cls:'cat-listrik',label:'Utility belum diisi',num:belumGrup,
     sub:belumGrup?'kemarin kosong':'',subCls:'warn',go:'monitoring',
     aria:'Utility belum diisi, '+belumGrup+' dari 3 grup utility'},
    {key:'stok',icon:'package',cls:'cat-stok',label:'Material stok habis',num:habis,
     sub:habis?'perlu barang masuk':'',subCls:'bad',go:'sparepart?filter=habis',
     aria:'Material stok habis, '+habis+' material'},
    {key:'pend',icon:'check',cls:'cat-ok',label:'Menunggu persetujuan',num:pend.length,
     sub:pend.length?'perlu ditinjau':'',subCls:'warn',go:'sparepart-riwayat?status=menunggu',
     aria:'Menunggu persetujuan, '+pend.length+' permintaan'},
    {key:'cal',icon:'calendarCheck',cls:'cat-util',label:calLabel,num:calNum,
     sub:calSub,subCls:calCls,go:'kalibrasi',
     aria:calLabel+', '+calNum+' alat'+(calSub?', '+calSub:'')}];
  $('kpiRow').innerHTML=kpis.map(function(k){
    return '<button type="button" class="kpi" data-go="'+k.go+'" aria-label="'+esc(k.aria)+'">'
      +chip(k.icon,k.cls)+'<span class="kpi-label">'+esc(k.label)+'</span>'
      +'<span class="kpi-num num" data-kpi="'+k.key+'">'+num(k.num)+'</span>'
      +(k.sub?'<span class="kpi-sub '+k.subCls+'">'+esc(k.sub)+'</span>':'<span class="kpi-sub"></span>')
      +'<span class="chev">'+ICON2.chevR+'</span></button>'}).join('');
  kpis.forEach(function(k){countUp($('kpiRow').querySelector('[data-kpi="'+k.key+'"]'),k.num)});
  Array.prototype.forEach.call($('kpiRow').querySelectorAll('[data-go]'),function(b){b.addEventListener('click',function(){go(b.getAttribute('data-go'))})});
}
function renderCost(pend){
  var ci=$('costIcon');if(ci&&!ci.innerHTML)ci.innerHTML=ICON2.chart;ci.className='kpi-ic lg cat-stok';
  var td=today(),month=td.slice(0,7),todayDay=+td.slice(8,10);
  var bulanNama=BULAN_PANJANG[+month.split('-')[1]-1]+' '+month.split('-')[0];
  var bulanSingkat=BULAN[+month.split('-')[1]-1];
  var apprMonth=DATA.issues.filter(function(x){return x.status==='APPROVED'&&(x.date||'').slice(0,7)===month});
  var actual=apprMonth.reduce(function(a,x){return a+x.amount},0);
  var pendMonth=pend.filter(function(x){return (x.date||'').slice(0,7)===month});
  var pendAmt=pendMonth.reduce(function(a,x){return a+x.amount},0);
  $('costMonth').textContent=bulanNama;
  var budget=(DATA.settings&&DATA.settings.sparepart_budget)||null;
  var budgetAmt=budget&&(budget.monthly_budget!=null?budget.monthly_budget:budget.budget);
  var hasBudget=budgetAmt!=null&&budgetAmt>0;
  var total=actual+pendAmt;
  var lewat=hasBudget&&actual>budgetAmt;
  var pill=$('costPill');
  if(pill){
    pill.hidden=false;
    if(lewat){pill.className='cost-badge pill bad';pill.textContent='Lewat anggaran'}
    else if(hasBudget){pill.className='cost-badge pill ok';pill.textContent='Dalam anggaran'}
    else{pill.className='cost-badge pill wait';pill.textContent='Anggaran belum diatur'}
  }
  /* State ring berlabel basis (spec kartu §3): persen tidak pernah tanpa
     penyebut; anggaran belum diatur + antrean kosong = ring kosong "—",
     bukan 100% palsu. */
  var pct=null,ringText='—',ringLabel='anggaran',konteksKiri='bulan berjalan';
  var secondLabel,secondValue,secondKonteks,ringAria;
  var antreanKonteks=pendMonth.length?('Menunggu '+pendMonth.length+' · '+rpShort(pendAmt)):'';
  if(hasBudget){
    pct=Math.round(actual/budgetAmt*100);
    ringText=pct+'%';ringLabel='terpakai';
    konteksKiri='dari anggaran '+rpShort(budgetAmt);
    if(lewat){secondLabel='Kelebihan anggaran';secondValue=rp(actual-budgetAmt)}
    else{secondLabel='Sisa anggaran';secondValue=rp(budgetAmt-actual)}
    secondKonteks=antreanKonteks;
    ringAria=pct+' persen anggaran '+bulanNama+' terpakai, '+rp(actual)+' dari '+rp(budgetAmt);
  }else if(pendAmt>0){
    konteksKiri='bulan berjalan';
    secondLabel='Menunggu';secondValue=pendMonth.length+' permintaan';secondKonteks=rp(pendAmt);
  }else{
    secondLabel='';secondValue='';secondKonteks='';
  }
  /* Tren bar harian bulan berjalan: basis sama persis angka utama,
     jumlah bar = actual sampai rupiah. Hari nol = tanpa bar, tanpa
     legenda; bar hari ini emas + label langsung di sumbu. */
  var perDay={};
  apprMonth.forEach(function(x){var d=+String(x.date).slice(8,10);perDay[d]=(perDay[d]||0)+x.amount});
  var lastApprDay=Object.keys(perDay).reduce(function(a,k){return Math.max(a,+k)},0);
  var endDay=Math.max(todayDay,lastApprDay);
  var vals=[];for(var d=1;d<=endDay;d++)vals.push(perDay[d]||0);
  var maxV=Math.max.apply(null,vals.concat([0]));
  var trendHtml;
  if(actual<=0||maxV<=0){
    trendHtml='<div class="cost-trend-label">Tren harian · 1–'+endDay+' '+bulanSingkat+'</div>'
      +'<div class="cost-empty">Belum ada pengeluaran bulan ini.</div>';
  }else{
    var W=200,H=36,base=34,slot=W/endDay,bw=Math.max(2,Math.min(14,slot-2));
    var bars='';
    vals.forEach(function(v,i){
      if(v<=0)return;
      var h=Math.max(2,(v/maxV)*30),x=i*slot+(slot-bw)/2,y=base-h;
      var isToday=(i+1)===todayDay;
      var r=Math.min(2,bw/2,h);
      bars+='<path d="M'+x.toFixed(1)+' '+base+' L'+x.toFixed(1)+' '+(y+r).toFixed(1)
        +' Q'+x.toFixed(1)+' '+y.toFixed(1)+' '+(x+r).toFixed(1)+' '+y.toFixed(1)
        +' L'+(x+bw-r).toFixed(1)+' '+y.toFixed(1)+' Q'+(x+bw).toFixed(1)+' '+y.toFixed(1)
        +' '+(x+bw).toFixed(1)+' '+(y+r).toFixed(1)+' L'+(x+bw).toFixed(1)+' '+base+' Z" fill="'
        +(isToday?'var(--gold)':'var(--chart-bar)')+'"'
        +(isToday?' stroke="var(--gold-ink)" stroke-width="1.5"':'')
        +'><title>'+(i+1)+' '+bulanSingkat+': '+rp(v)+'</title></path>';
    });
    var trendAria='Tren harian pengeluaran sparepart disetujui 1–'+endDay+' '+bulanNama
      +', total '+rp(actual)+', hari ini '+rp(perDay[todayDay]||0);
    trendHtml='<div class="cost-trend-label">Tren harian · 1–'+endDay+' '+bulanSingkat+'</div>'
      +'<svg class="cost-bars" viewBox="0 0 '+W+' '+H+'" preserveAspectRatio="none" role="img" aria-label="'+esc(trendAria)+'">'
      +'<title>'+esc(trendAria)+'</title>'
      +'<line x1="0" y1="'+base+'" x2="'+W+'" y2="'+base+'" stroke="var(--line)" stroke-width="1"/>'
      +bars+'</svg>'
      +'<div class="cost-axis"><span>1 '+bulanSingkat+'</span><span>'
      +(endDay===todayDay?'hari ini':endDay+' '+bulanSingkat)+'</span></div>';
  }
  var amt=rp(actual);
  var C2=2*Math.PI*31;
  var arcPct=pct==null?0:Math.min(pct,100);
  var off=C2*(1-arcPct/100);
  var ringHtml=hasBudget?('<div class="ringwrap">'
    +'<svg class="ring" viewBox="0 0 72 72" role="img" aria-label="'+esc(ringAria)+'">'
    +'<title>'+esc(ringAria)+'</title>'
    +'<circle cx="36" cy="36" r="31" fill="none" stroke="var(--line)" stroke-width="6"/>'
    +(pct!=null&&pct>0?'<circle cx="36" cy="36" r="31" fill="none" stroke="'+(lewat?'var(--danger)':'var(--chart-bar)')
      +'" stroke-width="6" stroke-linecap="round" stroke-dasharray="'+C2.toFixed(1)
      +'" stroke-dashoffset="'+off.toFixed(1)+'" transform="rotate(-90 36 36)"/>':'')
    +'<text x="36" y="36" text-anchor="middle" dominant-baseline="central" font-size="14" font-weight="700" fill="var(--ink)">'
    +ringText+'</text></svg>'
    +'<div class="ring-label">'+ringLabel+'</div></div>'):'';
  var secondHtml=secondLabel?('<div class="cost-second"><div class="cl">'+secondLabel+'</div>'
    +'<div class="cost-amt2 num'+(secondValue.length>11?' padat':'')+'">'+secondValue+'</div>'
    +(secondKonteks?'<div class="cs">'+esc(secondKonteks)+'</div>':'')
    +'<button class="cost-detail-link" type="button" data-go="sparepart-riwayat">Lihat detail'+ICON2.chevR+'</button>'
    +'</div>'):'';
  var rightCol=(ringHtml||secondHtml)?('<div class="cost-col">'+ringHtml+secondHtml+'</div>'):'';
  $('costBody').innerHTML='<div class="costgrid"'+(rightCol?'':' style="grid-template-columns:minmax(0,1fr)"')+'>'
    +'<div class="cost-col"><div class="cl">Pengeluaran disetujui</div>'
    +'<div class="cost-amt num'+(amt.length>11?' padat':'')+'">'+amt+'</div>'
    +'<div class="cs">'+esc(konteksKiri)+'</div>'
    +trendHtml+'</div>'+rightCol+'</div>';
  Array.prototype.forEach.call($('costBody').querySelectorAll('[data-go]'),function(b){b.addEventListener('click',function(){go(b.getAttribute('data-go'))})});
}
function renderUtilBoxes(){
  var uh=$('utilHeadIcon');if(uh&&!uh.innerHTML)uh.innerHTML=ICON2.chart;
  var pd=periodDates(utilPeriod),td=today();
  var groups=[
    {ids:[4,5],name:'Listrik',icon:'zap',cls:'cat-listrik',unit:'kWh',
     detail:function(cur){var w=usageInRange([4],pd.from,pd.to),l=usageInRange([5],pd.from,pd.to);
       return {text:'WBP '+(w==null?'—':num(w))+' · LWBP '+(l==null?'—':num(l)),
               aria:'Listrik WBP '+(w==null?'tidak ada data':num(w)+' kWh')+', Listrik LWBP '+(l==null?'tidak ada data':num(l)+' kWh')}}},
    {ids:[1],name:'Air',icon:'droplets',cls:'cat-air',unit:'m³'},
    {ids:[2],name:'Gas LPG',icon:'flame',cls:'cat-gas',unit:'kg',
     detail:function(cur){if(cur==null)return{text:'',aria:''};var mm=(cur*GAS_MMBTU).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1});return{text:mm+' MMBtu',aria:mm+' MMBtu'}}},
    {ids:[3],name:'Solar',icon:'fuel',cls:'cat-solar',unit:'Liter'}];
  $('uboxList').innerHTML=groups.map(function(g){
    var cur=usageInRange(g.ids,pd.from,pd.toFull||pd.to),prev=usageInRange(g.ids,pd.prevFrom,pd.prevTo),prevLabel=pd.label;var curRange=usageInRange(g.ids,pd.from,pd.to);
    if(utilPeriod==='today'&&(prev==null||!prev)){
      var prevDates=DATA.utility.filter(function(r){return g.ids.indexOf(r.meter_id)>-1&&r.date<td}).map(function(r){return r.date}).sort();
      var prevDate=prevDates[prevDates.length-1];
      if(prevDate){prev=usageInRange(g.ids,prevDate,prevDate);prevLabel='vs '+tglShort(prevDate)}
    }
    var det=g.detail?g.detail(cur):{text:'',aria:''};
    var over=utilPeriod==='today'&&g.ids.some(function(id){
      var m=DATA.meters.filter(function(x){return x.id===id})[0];return m&&meterStatus(m,td).over});
    var detailHtml,detailAria=det.aria;
    if(cur==null){
      var lasts=g.ids.map(lastOfMeter).filter(Boolean).sort(function(a,b){return a.date<b.date?1:-1});
      var lt=lasts[0]||null;
      /* Solar netral: cukup pemakaian terakhir. Meter lain: tanggal
         terakhir, ditambah tanda ringkas hanya bila kemarin kosong. */
      var kemarinKosong=g.ids[0]!==3&&utilPeriod==='today'&&!g.ids.every(function(id){
        return DATA.utility.some(function(r){return r.meter_id===id&&r.date===shiftDay(td,-1)})});
      var ltVal='';
      if(lt){var lm2=DATA.meters.filter(function(x){return x.id===lt.meter_id})[0];
        ltVal=num(lt.meter_id===GAS_ID?gasKgOf(lt):usageDisp(lm2,lt))+' '+g.unit}
      detailHtml='<span class="ubox-sub">'+(lt?('terakhir <span class="ubox-date">'+tglShort(lt.date)+'</span> · '+ltVal):'tidak ada catatan')+'</span>'
        +(kemarinKosong?'<span class="ubox-sub bad">Kemarin kosong</span>':'');
      detailAria=(lt?('terakhir '+tgl(lt.date)+', '+ltVal):'tidak ada catatan')
        +(kemarinKosong?', kemarin kosong':'');
    }
    else if(over){detailHtml='<span class="ubox-sub bad">Lewat batas</span>';detailAria='lewat batas harian'}
    else detailHtml='<span class="ubox-sub">'+esc(det.text)+'</span>';
    var bigNum=cur==null?'—':num(cur);
    var adaAngka=cur!=null;
    var big='<span class="ubox-big num'+(adaAngka?'':' miss')+(bigNum.length>=6?' padat':'')+'">'
      +bigNum+(adaAngka?'<small> '+g.unit+'</small>':'')+'</span>';
    var aria=g.name+', '+(cur==null?'tidak ada data periode ini':bigNum+' '+g.unit)
      +(detailAria?', '+detailAria:'')+', '+trendAria(curRange,prev,prevLabel);
    return '<button type="button" class="ubox" data-go="monitoring" aria-label="'+esc(aria)+'">'
      +chip(g.icon,g.cls)+'<span class="ubox-name">'+g.name+'</span>'+big+detailHtml
      +trendHtml(curRange,prev,prevLabel,true)+'</button>'}).join('');
  Array.prototype.forEach.call($('uboxList').querySelectorAll('[data-go]'),function(b){b.addEventListener('click',function(){go('monitoring')})});
}

/* Laporan pola ORS v1.12.0 — dipelajari dari website ORS langsung
   (Filter -> Export -> tabel sortable + total -> Biaya vs Budget ->
   Ratio vs Target). Data ESS yang ada; budget/target hanya bila owner
   menetapkan, tidak menyalin angka ORS. */
var lapMonthSel='',lapPayload=null,lapDirty=true,lapLoading='';
var LAP={kel:'utility',per:'harian',grup:'air',bulan:'',tahun:0,sortK:'',sortDir:1,egDate:''};
var LAP_GRUP={
 air:{label:'Air',ids:[1],unit:'M3',flow:true},
 gas:{label:'Gas (LPG)',ids:[2],unit:'Mmbtu',flow:true},
 solar:{label:'Solar',ids:[3],unit:'Liter',flow:false},
 listrik:{label:'Listrik',ids:[4,5],unit:'Kwh',flow:true}};
var LAP_PER={utility:[['harian','Harian'],['mingguan','Mingguan'],['bulanan','Bulanan']],
 sparepart:[['harian','Harian'],['mingguan','Mingguan'],['bulanan','Bulanan'],['pengambilan','Pengambilan & Pemakaian']],
 kalibrasi:[['realisasi','Realisasi']]};
function lapInit(){
  if(!LAP.egDate)LAP.egDate=today();
  if(!LAP.bulan)LAP.bulan=today().slice(0,7);
  if(!LAP.tahun)LAP.tahun=+today().slice(0,4);
}
function lapFmt(v,dec){return v==null||!isFinite(v)?'—':Number(v).toLocaleString('id-ID',{minimumFractionDigits:dec==null?2:dec,maximumFractionDigits:dec==null?2:dec})}
function lapPocMap(){var m={};DATA.poc.forEach(function(p){m[p.date]=p.pcs});return m}
function lapReadingUsage(r){
  if(r.meter_id===2)return gasMmbtuOf(r);
  var m=DATA.meters.filter(function(x){return x.id===r.meter_id})[0];
  return usageDisp(m,r);
}
function lapUtilDay(grup,date){
  var g=LAP_GRUP[grup],rows=DATA.utility.filter(function(r){return r.date===date&&g.ids.indexOf(r.meter_id)>-1});
  if(!rows.length)return null;
  var usage=0,cost=0,meter=null;
  var delta=null;
  rows.forEach(function(r){usage+=lapReadingUsage(r)||0;cost+=effCost(r);
    if(grup==='gas'){if(r.meter_akhir!=null)meter=Number(r.meter_akhir);if(r.delta_m3!=null)delta=(delta||0)+Number(r.delta_m3)}
    else if(g.flow)meter=(meter||0)+r.value*(r.meter_id>=4?1000:1)});
  return {usage:usage,cost:cost,meter:meter,delta:delta,kg:grup==='gas'?rows.reduce(function(a,r){return a+(gasKgOf(r)||0)},0):null};
}
function lapDatesInMonth(month){
  var y=+month.slice(0,4),mo=+month.slice(5,7),n=new Date(y,mo,0).getDate(),out=[];
  for(var d=1;d<=n;d++)out.push(month+'-'+('0'+d).slice(-2));
  return out;
}
function lapWeeks(year){
  // Senin-Minggu, minggu 1 mulai Senin sebelum/saat 1 Jan (pola ORS 54 entri)
  var jan1=new Date(year,0,1),dow=(jan1.getDay()+6)%7;
  var start=new Date(year,0,1-dow),out=[],w=1;
  while(true){
    var end=new Date(start);end.setDate(end.getDate()+6);
    if(start.getFullYear()>year&&w>1)break;
    if(end.getFullYear()<year){start.setDate(start.getDate()+7);continue}
    out.push({week:w,start:isoD(start),finish:isoD(end)});
    w++;start=new Date(end);start.setDate(start.getDate()+1);
    if(w>54)break;
    if(start.getFullYear()>year)break;
  }
  return out;
}
function isoD(d){return d.getFullYear()+'-'+('0'+(d.getMonth()+1)).slice(-2)+'-'+('0'+d.getDate()).slice(-2)}
function lapWeekOf(date){
  var y=+date.slice(0,4),ws=lapWeeks(y);
  for(var i=0;i<ws.length;i++)if(date>=ws[i].start&&date<=ws[i].finish)return ws[i].week;
  return '';
}
function lapSumRange(fn,from,to){
  var d=parseD(from),end=parseD(to),usage=0,cost=0,poc=0,has=false,hasPoc=false,meter=null;
  var pocMap=lapPocMap();
  while(d<=end){
    var ds=isoD(d),u=fn(ds);
    if(u){has=true;usage+=u.usage;cost+=u.cost;if(u.meter!=null)meter=u.meter}
    if(pocMap[ds]!=null){hasPoc=true;poc+=pocMap[ds]}
    d.setDate(d.getDate()+1);
  }
  return {usage:has?usage:null,cost:has?cost:null,poc:hasPoc?poc:null,meter:meter};
}
function lapSpareDay(date){
  var rows=DATA.issues.filter(function(x){return x.date===date&&x.status==='APPROVED'});
  if(!rows.length)return null;
  return {amount:rows.reduce(function(a,x){return a+(x.amount_known===false?0:x.amount)},0),
    unknown:rows.filter(function(x){return x.amount_known===false}).length,count:rows.length};
}
function lapBudgetSpare(month){
  var b=DATA.settings&&DATA.settings.sparepart_budget;
  if(b&&b.month===month&&b.monthly_budget!=null)return b.monthly_budget;
  return null;
}
function lapBuild(){
  lapInit();
  var pocMap=lapPocMap(),td=today();
  var cols=[],rows=[],total=null,chart1=null,chart2=null,note='',title='',extra='',extraRows=null;
  function devCells(budget,actual){
    if(budget==null||actual==null)return ['—','—'];
    var dev=budget-actual;
    return [{v:dev,cls:dev>=0?'dev-ok':'dev-bad',txt:(dev>=0?'+':'−')+lapFmt(Math.abs(dev))},
      {txt:dev>=0?'Hemat':'Lewat',cls:dev>=0?'dev-ok':'dev-bad'}];
  }
  if(LAP.kel==='utility'){
    var g=LAP_GRUP[LAP.grup];
    if(LAP.per==='harian'){
      title='Laporan Utility Harian — '+g.label+' '+periodeLabel(LAP.bulan);
      cols=['Week','Date','Day','Meter Value ('+g.unit+')','Usage ('+g.unit+')','Tariff/'+g.unit+' (Rp)','POC (pcs)','Total Tariff (Rp)','Ratio ('+g.unit+'/1.000 pcs)'];
      var tot={usage:0,cost:0,poc:0};
      lapDatesInMonth(LAP.bulan).forEach(function(date){
        var u=lapUtilDay(LAP.grup,date),poc=pocMap[date];
        var future=date>td;
        if(u){tot.usage+=u.usage;tot.cost+=u.cost}
        if(poc!=null)tot.poc+=poc;
        rows.push({future:future,cells:[lapWeekOf(date),tglShort(date),HARI[parseD(date).getDay()],
          u&&u.meter!=null?lapFmt(u.meter):'—',
          u?lapFmt(u.usage)+(LAP.grup==='gas'?' ('+lapFmt(u.kg)+' kg'+(u.delta!=null?', selisih '+lapFmt(u.delta)+' m³':'')+')':''):'—',
          u&&u.usage?lapFmt(u.cost/u.usage):'—',
          poc!=null?num(poc):'—',
          u?lapFmt(u.cost):'—',
          u&&poc?lapFmt(u.usage/poc*1000):'—']});
      });
      total=['','Total','','',lapFmt(tot.usage),'',num(tot.poc),lapFmt(tot.cost),tot.poc?lapFmt(tot.usage/tot.poc*1000):'—'];
      var days=lapDatesInMonth(LAP.bulan);
      chart1={title:'Biaya Pemakaian '+g.label+' (Rp) '+periodeLabel(LAP.bulan)+'',
        labels:days.map(function(d){return +d.slice(8)}),
        biaya:days.map(function(d){var u=lapUtilDay(LAP.grup,d);return u?u.cost:null}),budget:null};
      chart2={title:'Rasio Pemakaian '+g.label+' ('+g.unit+'/1.000 pcs) '+periodeLabel(LAP.bulan)+'',
        labels:days.map(function(d){return +d.slice(8)}),
        ratio:days.map(function(d){var u=lapUtilDay(LAP.grup,d);return u&&pocMap[d]?u.usage/pocMap[d]*1000:null}),target:null};
      note='Target belum ditetapkan. Rasio = pemakaian ÷ POC × 1.000.';
    }else if(LAP.per==='mingguan'){
      title='Laporan Utility Mingguan — '+g.label+' '+LAP.tahun;
      cols=['Week','Start Date','Finish Date','Meter Value ('+g.unit+')','Usage ('+g.unit+')','Tariff/'+g.unit+' (Rp)','POC (pcs)','Total Tariff (Rp)','Ratio ('+g.unit+'/1.000 pcs)'];
      var tot2={usage:0,cost:0,poc:0},ws=lapWeeks(LAP.tahun);var firstData=ws.findIndex(function(w){return lapSumRange(function(d){return lapUtilDay(LAP.grup,d)},w.start,w.finish).usage!=null});if(firstData>0)ws=ws.slice(firstData);
      ws.forEach(function(w){
        var s=lapSumRange(function(d){return lapUtilDay(LAP.grup,d)},w.start,w.finish);
        if(s.usage!=null){tot2.usage+=s.usage;tot2.cost+=s.cost}
        if(s.poc!=null)tot2.poc+=s.poc;
        rows.push({future:w.start>td,cells:[w.week,tglShort(w.start),tglShort(w.finish),
          s.meter!=null?lapFmt(s.meter):'—',s.usage!=null?lapFmt(s.usage):'—',
          s.usage?lapFmt(s.cost/s.usage):'—',s.poc!=null?num(s.poc):'—',
          s.cost!=null?lapFmt(s.cost):'—',s.usage!=null&&s.poc?lapFmt(s.usage/s.poc*1000):'—']});
      });
      total=['Total','','','',lapFmt(tot2.usage),'',num(tot2.poc),lapFmt(tot2.cost),tot2.poc?lapFmt(tot2.usage/tot2.poc*1000):'—'];
      chart1={title:'Biaya Pemakaian '+g.label+' (Rp) '+LAP.tahun+'',
        labels:ws.map(function(w){return 'M'+w.week}),
        biaya:ws.map(function(w){var s=lapSumRange(function(d){return lapUtilDay(LAP.grup,d)},w.start,w.finish);return s.cost}),budget:null};
      chart2={title:'Rasio Pemakaian '+g.label+' ('+g.unit+'/1.000 pcs) '+LAP.tahun+'',
        labels:ws.map(function(w){return 'M'+w.week}),
        ratio:ws.map(function(w){var s=lapSumRange(function(d){return lapUtilDay(LAP.grup,d)},w.start,w.finish);return s.usage!=null&&s.poc?s.usage/s.poc*1000:null}),target:null};
      note='Target belum ditetapkan.';
    }else{
      title='Laporan Utility Bulanan — '+g.label+' '+LAP.tahun;
      cols=['Month'].concat(BULAN_PANJANG.map(function(b){return b.slice(0,3)})).concat(['Total']);
      var perMonth=[];
      for(var mo=1;mo<=12;mo++){
        var mk=LAP.tahun+'-'+('0'+mo).slice(-2);
        var s2=lapSumRange(function(d){return lapUtilDay(LAP.grup,d)},mk+'-01',mk+'-'+('0'+new Date(LAP.tahun,mo,0).getDate()).slice(-2));
        perMonth.push(s2);
      }
      function prow(label,fn,dec){
        var cells=[{txt:label,cls:'rowhead l'}],sum=0,has=false;
        perMonth.forEach(function(s){var v=fn(s);if(v!=null){sum+=v;has=true}cells.push(v!=null?lapFmt(v,dec):'—')});
        cells.push(has?lapFmt(sum,dec):'—');return {cells:cells};
      }
      rows.push(prow('Usage ('+g.unit+')',function(s){return s.usage}));
      rows.push(prow('Biaya (Rp)',function(s){return s.cost}));
      rows.push({cells:[{txt:'Budget (Rp)',cls:'rowhead l'}].concat(perMonth.map(function(){return '—'})).concat(['—'])});
      rows.push({cells:[{txt:'Ratio ('+g.unit+'/1.000 pcs)',cls:'rowhead l'}].concat(perMonth.map(function(s){return s.usage!=null&&s.poc?lapFmt(s.usage/s.poc*1000):'—'})).concat(['—'])});
      rows.push({cells:[{txt:'Target Ratio',cls:'rowhead l'}].concat(perMonth.map(function(){return '—'})).concat(['—'])});
      chart1={title:'Biaya Pemakaian '+g.label+' (Rp) '+LAP.tahun+'',
        labels:BULAN_PANJANG.map(function(b){return b.slice(0,3)}),
        biaya:perMonth.map(function(s){return s.cost}),budget:null};
      chart2={title:'Rasio Pemakaian '+g.label+' ('+g.unit+'/1.000 pcs) '+LAP.tahun+'',
        labels:BULAN_PANJANG.map(function(b){return b.slice(0,3)}),
        ratio:perMonth.map(function(s){return s.usage!=null&&s.poc?s.usage/s.poc*1000:null}),target:null};
      note='Target belum ditetapkan.';
    }
  }else if(LAP.kel==='sparepart'){
    if(LAP.per==='pengambilan'){
      /* Report Pengambilan & Pemakaian (v1.13.0): per transaksi bulan
         terpilih + ringkasan per material dan per mesin. Semua status
         tampil; nilai total hanya yang disetujui dan harganya dikenal.
         Mesin/line/pemberi/penerima data lama kosong = belum tercatat. */
      title='Laporan Pengambilan & Pemakaian Sparepart — '+periodeLabel(LAP.bulan);
      cols=['Tanggal','Waktu','Material','Kode','Qty','Satuan','Mesin','Line','Pemberi','Penerima','Status','Nilai (Rp)'];
      var tx=DATA.issues.filter(function(x){return (x.date||'').slice(0,7)===LAP.bulan})
        .sort(function(a,b){return a.date===b.date?((a.time||'')<(b.time||'')?-1:((a.time||'')>(b.time||'')?1:a.id-b.id)):(a.date<b.date?-1:1)});
      var nilaiSetuju=0;
      tx.forEach(function(x){
        var m=DATA.materials.filter(function(mm){return mm.id===x.material_id})[0];
        if(x.status==='APPROVED'&&x.amount_known!==false)nilaiSetuju+=x.amount||0;
        rows.push({cells:[tglShort(x.date),x.time||'—',namaTampil(x.material||(m?m.name:''))||('Material '+x.material_id),
          m?m.code:'—',num(x.qty),m?unitLabel(m.unit):'—',x.machine||'—',lineLabel(x.line)||'—',
          x.giver||'—',x.receiver||'—',issueStatusLabel(x),
          x.amount_known===false?'—':lapFmt(x.amount)]});
      });
      total=['Total '+tx.length+' transaksi','','','','','','','','','','',lapFmt(nilaiSetuju)];
      var perMat={},perMesin={};
      tx.forEach(function(x){
        var m=DATA.materials.filter(function(mm){return mm.id===x.material_id})[0];
        var k=x.material_id+'|'+(m?m.unit:'');
        if(!perMat[k])perMat[k]={nama:namaTampil(x.material||(m?m.name:''))||('Material '+x.material_id),
          kode:m?m.code:'—',unit:m?unitLabel(m.unit):'',n:0,qty:0,nilai:0};
        perMat[k].n++;perMat[k].qty+=x.qty;
        if(x.status==='APPROVED'&&x.amount_known!==false)perMat[k].nilai+=x.amount||0;
        var mesin=x.machine||'Belum tercatat';
        if(!perMesin[mesin])perMesin[mesin]={mesin:mesin,n:0,nilai:0};
        perMesin[mesin].n++;
        if(x.status==='APPROVED'&&x.amount_known!==false)perMesin[mesin].nilai+=x.amount||0;
      });
      var matRows=Object.keys(perMat).map(function(k){return perMat[k]})
        .sort(function(a,b){return b.nilai-a.nilai||b.n-a.n});
      var mesinRows=Object.keys(perMesin).map(function(k){return perMesin[k]})
        .sort(function(a,b){return b.n-a.n||b.nilai-a.nilai});
      extra='<section class="card"><h2 class="ors-cardtitle">Ringkasan per material — '+periodeLabel(LAP.bulan)+'</h2>'
        +(matRows.length?'<div class="ors-twrap"><table class="ors"><thead><tr><th class="l">Material</th><th class="l">Kode</th><th>Transaksi</th><th>Qty</th><th>Nilai disetujui (Rp)</th></tr></thead><tbody>'
          +matRows.map(function(r){return '<tr><td class="l">'+esc(r.nama)+'</td><td class="l">'+esc(r.kode)+'</td><td>'+r.n+'</td><td>'+num(r.qty)+' '+esc(r.unit)+'</td><td>'+lapFmt(r.nilai)+'</td></tr>'}).join('')
          +'</tbody></table></div>':'<p class="ors-note">Belum ada transaksi pada bulan ini.</p>')+'</section>'
        +'<section class="card"><h2 class="ors-cardtitle">Ringkasan per mesin — '+periodeLabel(LAP.bulan)+'</h2>'
        +(mesinRows.length?'<div class="ors-twrap"><table class="ors"><thead><tr><th class="l">Mesin</th><th>Transaksi</th><th>Nilai disetujui (Rp)</th></tr></thead><tbody>'
          +mesinRows.map(function(r){return '<tr><td class="l">'+esc(r.mesin)+'</td><td>'+r.n+'</td><td>'+lapFmt(r.nilai)+'</td></tr>'}).join('')
          +'</tbody></table></div>':'<p class="ors-note">Belum ada transaksi pada bulan ini.</p>')+'</section>';
      extraRows=[[],['Ringkasan per material'],['Material','Kode','Transaksi','Qty','Satuan','Nilai disetujui (Rp)']]
        .concat(matRows.map(function(r){return [r.nama,r.kode,r.n,num(r.qty),r.unit,lapFmt(r.nilai)]}))
        .concat([[],['Ringkasan per mesin'],['Mesin','Transaksi','Nilai disetujui (Rp)']])
        .concat(mesinRows.map(function(r){return [r.mesin,r.n,lapFmt(r.nilai)]}));
      var daysP=lapDatesInMonth(LAP.bulan);
      chart1={title:'Jumlah Transaksi Pengambilan & Pemakaian '+periodeLabel(LAP.bulan)+'',
        labels:daysP.map(function(d){return +d.slice(8)}),
        biaya:daysP.map(function(d){var n=tx.filter(function(x){return x.date===d}).length;return n||null}),budget:null};
      chart2={title:'Nilai Disetujui per Hari (Rp) '+periodeLabel(LAP.bulan)+'',
        labels:daysP.map(function(d){return +d.slice(8)}),
        ratio:daysP.map(function(d){var v=tx.filter(function(x){return x.date===d&&x.status==='APPROVED'&&x.amount_known!==false})
          .reduce(function(a,x){return a+(x.amount||0)},0);return v||null}),target:null};
      note='Total nilai hanya pengambilan & pemakaian disetujui yang harga satuannya dikenal. Form EG-001 harian hanya memuat yang disetujui L2 pada tanggal terpilih, lengkap QR verifikasi L1/L2.';
    }else if(LAP.per==='bulanan'){
      title='Laporan Sparepart Bulanan — '+LAP.tahun;
      cols=['Month'].concat(BULAN_PANJANG.map(function(b){return b.slice(0,3)})).concat(['Total']);
      var pm=[];
      for(var mo2=1;mo2<=12;mo2++){
        var mk2=LAP.tahun+'-'+('0'+mo2).slice(-2);
        var amt=0,has=false,pocS=0,hasP=false;
        lapDatesInMonth(mk2).forEach(function(d){var s=lapSpareDay(d);if(s){has=true;amt+=s.amount}
          if(pocMap[d]!=null){hasP=true;pocS+=pocMap[d]}});
        pm.push({amt:has?amt:null,poc:hasP?pocS:null,budget:lapBudgetSpare(mk2)});
      }
      function srow(label,fn,redFn){
        var cells=[{txt:label,cls:'rowhead l'}],sum=0,has=false;
        pm.forEach(function(s){var v=fn(s);if(v!=null){sum+=v;has=true}
          cells.push(redFn&&redFn(s)?{txt:lapFmt(v),cls:'dev-bad'}:(v!=null?lapFmt(v):'—'))});
        cells.push(has?lapFmt(sum):'—');return {cells:cells};
      }
      rows.push(srow('Biaya',function(s){return s.amt},function(s){return s.budget!=null&&s.amt!=null&&s.amt>s.budget}));
      rows.push(srow('Budget',function(s){return s.budget}));
      rows.push(srow('Ratio (Rp/pcs)',function(s){return s.amt!=null&&s.poc?s.amt/s.poc:null}));
      rows.push({cells:[{txt:'Target Ratio',cls:'rowhead l'}].concat(pm.map(function(){return '—'})).concat(['—'])});
      chart1={title:'Biaya Pengambilan & Pemakaian Sparepart (Rp) '+LAP.tahun+'',
        labels:BULAN_PANJANG.map(function(b){return b.slice(0,3)}),
        biaya:pm.map(function(s){return s.amt}),budget:pm.map(function(s){return s.budget})};
      chart2={title:'Rasio Pengambilan & Pemakaian Sparepart (Rp/pcs) '+LAP.tahun+'',
        labels:BULAN_PANJANG.map(function(b){return b.slice(0,3)}),
        ratio:pm.map(function(s){return s.amt!=null&&s.poc?s.amt/s.poc:null}),target:null};
      note='Target belum ditetapkan.';
    }else{
      var weekly=LAP.per==='mingguan';
      title='Laporan Sparepart '+(weekly?'Mingguan':'Harian')+' — '+(weekly?LAP.tahun:periodeLabel(LAP.bulan));
      cols=weekly?['Week','Start Date','Finish Date','Good Issue (Rp)','POC (pcs)','Ratio (Rp/pcs)','Target Budget','Budget Deviation','Achieve']
        :['Week','Date','Day','Good Issue (Rp)','POC (pcs)','Ratio (Rp/pcs)','Target Budget','Budget Deviation','Achieve'];
      var periods=weekly?lapWeeks(LAP.tahun).map(function(w){return {a:w.start,b:w.finish,label:[w.week,tglShort(w.start),tglShort(w.finish)],future:w.start>td}})
        :lapDatesInMonth(LAP.bulan).map(function(d){return {a:d,b:d,label:[lapWeekOf(d),tglShort(d),HARI[parseD(d).getDay()]],future:d>td}});
      var totA=0,totP=0,unknown=0;
      var chartLabels=[],chartBiaya=[],chartRatio=[];
      periods.forEach(function(p){
        var amt=0,has=false,poc=0,hasP=false;
        var d=parseD(p.a),end=parseD(p.b);
        while(d<=end){var ds=isoD(d),s=lapSpareDay(ds);
          if(s){has=true;amt+=s.amount;unknown+=s.unknown}
          if(pocMap[ds]!=null){hasP=true;poc+=pocMap[ds]}
          d.setDate(d.getDate()+1)}
        if(has)totA+=amt;if(hasP)totP+=poc;
        var budget=weekly?null:lapBudgetSpare(LAP.bulan);
        // Budget bulanan tidak dibagi harian/mingguan tanpa keputusan owner.
        budget=null;
        var dev=devCells(budget,has?amt:null);
        rows.push({future:p.future,cells:p.label.concat([
          has?lapFmt(amt):'—',hasP?num(poc):'—',has&&poc?lapFmt(amt/poc):'—',
          '—',dev[0],dev[1]])});
        chartLabels.push(weekly?'M'+p.label[0]:+p.a.slice(8));
        chartBiaya.push(has?amt:null);chartRatio.push(has&&poc?amt/poc:null);
      });
      total=(weekly?['Total','','']:['','Total','']).concat([lapFmt(totA),num(totP),totP?lapFmt(totA/totP):'—','—','—','—']);
      chart1={title:'Biaya Pengambilan & Pemakaian Sparepart (Rp) '+(weekly?LAP.tahun:periodeLabel(LAP.bulan))+'',
        labels:chartLabels,biaya:chartBiaya,budget:null};
      chart2={title:'Rasio Pemakaian Sparepart (Rp/pcs) '+(weekly?LAP.tahun:periodeLabel(LAP.bulan))+'',
        labels:chartLabels,ratio:chartRatio,target:null};
      note='Target belum ditetapkan.';
        +(unknown?' '+unknown+' pengambilan & pemakaian tanpa harga tidak termasuk total.':'');
    }
  }else{
    title='Laporan Realisasi Kalibrasi — '+periodeLabel(LAP.bulan);
    var y=+LAP.bulan.slice(0,4),mEnd=+LAP.bulan.slice(5,7);
    cols=[''].concat(BULAN_PANJANG.slice(0,mEnd).map(function(b){return b.slice(0,3)})).concat(['Total (YTD)']);
    var sched=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
    var plan=[],real=[],unreal=[],pct=[];
    for(var mo3=1;mo3<=mEnd;mo3++){
      var mk3=y+'-'+('0'+mo3).slice(-2);
      var items=sched.filter(function(x){return x.period===mk3});
      var done=items.filter(function(x){return x.computed_status==='SELESAI'}).length;
      var over=items.filter(function(x){return x.computed_status==='TERLAMBAT'}).length;
      plan.push(items.length);real.push(done);unreal.push(over);
      pct.push(items.length?done/items.length*100:null);
    }
    function crow(label,arr,dec,redPos){
      var cells=[{txt:label,cls:'rowhead l'}];
      arr.forEach(function(v){cells.push(redPos&&v>0?{txt:lapFmt(v,dec),cls:'dev-bad'}:lapFmt(v,dec))});
      var sum=arr.reduce(function(a,v){return a+(v||0)},0);
      cells.push(label==='% Realisasi'?(plan.reduce(function(a,v){return a+v},0)?lapFmt(real.reduce(function(a,v){return a+v},0)/plan.reduce(function(a,v){return a+v},0)*100,1):'—'):lapFmt(sum,dec));
      return {cells:cells};
    }
    rows.push(crow('Planning / Target',plan,0));
    rows.push(crow('Realization',real,0));
    rows.push(crow('Unrealization',unreal,0,true));
    rows.push(crow('% Realisasi',pct,1));
    chart1={title:'Realisasi Kalibrasi Jan ~ '+BULAN_PANJANG[mEnd-1].slice(0,3)+'-'+y+' (YTD)',
      labels:BULAN_PANJANG.slice(0,mEnd).map(function(b){return b.slice(0,3)}),
      biaya:real,budget:plan,cal:true,unreal:unreal};
    chart2={title:'% Realisasi Kalibrasi Jan ~ '+BULAN_PANJANG[mEnd-1].slice(0,3)+'-'+y+' (YTD)',
      labels:BULAN_PANJANG.slice(0,mEnd).map(function(b){return b.slice(0,3)}),
      ratio:pct,target:100,targetLabel:'100%',calPct:true};
    var belum=sched.filter(function(x){return x.period===LAP.bulan&&x.computed_status!=='SELESAI'});
    extra='<section class="card"><h2 class="ors-cardtitle">Belum terealisasi — '+periodeLabel(LAP.bulan)+'</h2>'
      +(belum.length?'<div class="ors-twrap"><table class="ors"><thead><tr><th class="l">Kode</th><th class="l">Nama alat</th><th class="l">Lokasi</th><th>Jatuh tempo</th></tr></thead><tbody>'
        +belum.map(function(x){return '<tr><td class="l">'+esc(x.code)+'</td><td class="l">'+esc(namaTampil(x.name))+'</td><td class="l">'+esc(namaTampil(x.location||''))+'</td><td>'+(x.due_date?tglShort(x.due_date):'—')+'</td></tr>'}).join('')
        +'</tbody></table></div>':'<p class="ors-note">Semua jadwal bulan ini terealisasi atau belum ada jadwal.</p>')+'</section>';
    note='Target belum ditetapkan.';
  }
  return {cols:cols,rows:rows,total:total,chart1:chart1,chart2:chart2,note:note,title:title,extra:extra,extraRows:extraRows};
}
function lapCellHtml(c){
  if(c==null)return '<td>—</td>';
  if(typeof c==='object')return '<td class="'+(c.cls||'')+'">'+esc(c.txt!=null?c.txt:lapFmt(c.v))+'</td>';
  return '<td>'+esc(c)+'</td>';
}
function lapTableHtml(o){
  var head='<thead><tr>'+o.cols.map(function(c,i){
    var arrow=LAP.sortK===i?(LAP.sortDir>0?' ▲':' ▼'):'';
    return '<th data-sort="'+i+'" title="Urutkan">'+esc(c)+arrow+'</th>'}).join('')+'</tr></thead>';
  var rows=o.rows.slice();
  if(LAP.sortK!==''){
    rows.sort(function(a,b){
      function val(r){var c=r.cells[LAP.sortK];var t=typeof c==='object'?(c.txt!=null?c.txt:c.v):c;
        var n=parseFloat(String(t).replace(/\./g,'').replace(',','.'));return isNaN(n)?String(t):n}
      var va=val(a),vb=val(b);
      return (va<vb?-1:va>vb?1:0)*LAP.sortDir;
    });
  }
  var body='<tbody>'+rows.map(function(r){
    return '<tr>'+r.cells.map(function(c){if(r.future){var t=typeof c==='object'?(c.txt!=null?c.txt:lapFmt(c.v)):c;return '<td class="future">'+esc(t)+'</td>'}return lapCellHtml(c)}).join('')+'</tr>'}).join('')+'</tbody>';
  var foot=o.total?'<tfoot><tr>'+o.total.map(lapCellHtml).join('')+'</tr></tfoot>':'';
  return '<div class="ors-twrap"><table class="ors">'+head+body+foot+'</table></div>';
}
function lapNiceMax(v){
  if(!v||v<=0)return 1;
  var p=Math.pow(10,Math.floor(Math.log10(v))),n=v/p;
  return (n<=1?1:n<=1.5?1.5:n<=2?2:n<=3?3:n<=4?4:n<=5?5:n<=6?6:n<=8?8:10)*p;
}
function lapBarChart(ch){
  var vals=(ch.biaya||[]).concat(ch.budget||[]).filter(function(v){return v!=null});
  if(!vals.length)return '<p class="empty">Belum ada data pada periode ini.</p>';
  var W=720,H=300,L=64,R=16,T=14,B=34,pw=W-L-R,ph=H-T-B;
  var max=lapNiceMax(Math.max.apply(null,vals));
  var n=ch.labels.length,slot=pw/n,hasBudget=ch.budget&&ch.budget.some(function(v){return v!=null});
  var bw=Math.max(2,Math.min(26,slot*(hasBudget?0.34:0.55)));
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(ch.title)+'">';
  for(var i=0;i<=4;i++){
    var y=T+ph-ph*i/4,v=max*i/4;
    s+='<line x1="'+L+'" y1="'+y+'" x2="'+(W-R)+'" y2="'+y+'" stroke="var(--line)" stroke-width="1"/>'
      +'<text x="'+(L-8)+'" y="'+(y+4)+'" text-anchor="end" font-size="11" fill="var(--muted)">'
      +(ch.cal?num(v):(v>=1e6?lapFmt(v/1e6,1).replace(',0','')+' jt':num(Math.round(v))))+'</text>';
  }
  ch.labels.forEach(function(lb,i){
    var cx=L+slot*i+slot/2;
    var b=ch.biaya[i],bg=ch.budget?ch.budget[i]:null;
    if(bg!=null){
      var bh=ph*bg/max;
      s+='<rect x="'+(cx+(hasBudget?2:-bw/2))+'" y="'+(T+ph-bh)+'" width="'+bw+'" height="'+bh+'" rx="2" fill="none" stroke="var(--muted)" stroke-width="1.4" stroke-dasharray="'+(b==null?'4 3':'0')+'"><title>Budget '+esc(lb)+': '+rp(bg)+'</title></rect>';
    }
    if(b!=null){
      var h=ph*b/max,x=cx-(hasBudget?bw+2:bw/2);
      var fill=ch.cal?'#2E9E5B':'#0E7C86';
      s+='<rect x="'+x+'" y="'+(T+ph-h)+'" width="'+bw+'" height="'+h+'" rx="2" fill="'+fill+'"><title>'+esc(lb)+': '+(ch.cal?num(b):rp(b))+'</title></rect>';
      if(!ch.cal&&bg!=null&&b>bg){
        var oh=ph*(b-bg)/max;
        s+='<rect x="'+x+'" y="'+(T+ph-h)+'" width="'+bw+'" height="'+oh+'" rx="2" fill="#C5221F"><title>Lewat budget '+rp(b-bg)+'</title></rect>';
      }
      if(ch.cal&&ch.unreal&&ch.unreal[i]>0){
        var uh=ph*ch.unreal[i]/max;
        s+='<rect x="'+x+'" y="'+(T+ph-h-uh)+'" width="'+bw+'" height="'+uh+'" rx="2" fill="#C5221F"><title>Unrealization '+ch.unreal[i]+'</title></rect>';
      }
    }
    var step=n>20?4:(n>14?2:1);
    if(i%step===0)s+='<text x="'+cx+'" y="'+(H-12)+'" text-anchor="middle" font-size="11" fill="var(--muted)">'+esc(lb)+'</text>';
  });
  s+='<line x1="'+L+'" y1="'+(T+ph)+'" x2="'+(W-R)+'" y2="'+(T+ph)+'" stroke="var(--line)"/></svg>';
  return s;
}
function lapLineChart(ch){if(ch.calPct)return lapBarChart({title:ch.title,labels:ch.labels,biaya:ch.ratio,budget:ch.ratio.map(function(){return 100}),cal:true,unreal:ch.ratio.map(function(){return 0})});
  var vals=(ch.ratio||[]).filter(function(v){return v!=null});
  if(!vals.length)return '<p class="empty">Belum ada ratio pada periode ini (POC atau pemakaian belum tercatat).</p>';
  var W=720,H=280,L=64,R=56,T=16,B=34,pw=W-L-R,ph=H-T-B;
  var all=vals.concat(ch.target!=null?[ch.target]:[]);
  var lo=Math.min.apply(null,all),hi=Math.max.apply(null,all);
  var pad=(hi-lo)*0.15||hi*0.1||1;lo=Math.max(0,lo-pad);hi=hi+pad;
  function X(i){return L+pw*(ch.labels.length===1?0.5:i/(ch.labels.length-1))}
  function Y(v){return T+ph-(v-lo)/(hi-lo)*ph}
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(ch.title)+'">';
  for(var i=0;i<=4;i++){
    var v=lo+(hi-lo)*i/4,y=Y(v);
    s+='<line x1="'+L+'" y1="'+y+'" x2="'+(W-R)+'" y2="'+y+'" stroke="var(--line)"/>'
      +'<text x="'+(L-8)+'" y="'+(y+4)+'" text-anchor="end" font-size="11" fill="var(--muted)">'+(v>=100?num(Math.round(v)):v>=10?lapFmt(v,1).replace(',0',''):lapFmt(v,2))+'</text>';
  }
  if(ch.target!=null){
    s+='<line x1="'+L+'" y1="'+Y(ch.target)+'" x2="'+(W-R)+'" y2="'+Y(ch.target)+'" stroke="#C5221F" stroke-width="1.6"/>'
      +'<text x="'+(W-R+6)+'" y="'+(Y(ch.target)+4)+'" font-size="11" font-weight="600" fill="#C5221F">'+esc(ch.targetLabel||('Target '+lapFmt(ch.target)))+'</text>';
  }
  var seg='';
  ch.ratio.forEach(function(v,i){
    if(v==null){seg='';return}
    if(seg)s+='<line x1="'+seg[0]+'" y1="'+seg[1]+'" x2="'+X(i)+'" y2="'+Y(v)+'" stroke="#5B4CAD" stroke-width="2"/>';
    seg=[X(i),Y(v)];
  });
  ch.ratio.forEach(function(v,i){
    if(v==null)return;
    var over=ch.target!=null&&v>ch.target;
    s+='<circle cx="'+X(i)+'" cy="'+Y(v)+'" r="'+(over?4.5:3.5)+'" fill="'+(over?'#C5221F':'#5B4CAD')+'"><title>'+esc(ch.labels[i])+': '+lapFmt(v)+'</title></circle>';
  });
  var step=ch.labels.length>20?4:(ch.labels.length>14?2:1);
  ch.labels.forEach(function(lb,i){
    if(i%step===0)s+='<text x="'+X(i)+'" y="'+(H-12)+'" text-anchor="middle" font-size="11" fill="var(--muted)">'+esc(lb)+'</text>';
  });
  return s+'</svg>';
}
function lapFiltersHtml(){
  lapInit();
  var h='<div class="field"><label>Lokasi</label><input value="Banjarmasin" readonly aria-readonly="true"></div>';
  if(LAP.kel==='utility'){
    h+='<div class="field"><label for="lapGrup">Grup utility</label><select id="lapGrup">'
      +Object.keys(LAP_GRUP).map(function(k){return '<option value="'+k+'"'+(LAP.grup===k?' selected':'')+'>'+LAP_GRUP[k].label+'</option>'}).join('')+'</select></div>';
  }
  if(LAP.per==='harian'||LAP.per==='pengambilan'||LAP.kel==='kalibrasi'){
    h+='<div class="field"><label for="lapBulan">Bulan</label><input id="lapBulan" type="month" value="'+LAP.bulan+'"></div>';
    if(LAP.kel==='sparepart'&&LAP.per==='pengambilan'){
      h+='<div class="field"><label for="lapEgDate">Tanggal form EG-001</label><input id="lapEgDate" type="date" value="'+LAP.egDate+'" max="'+today()+'">'
        +'<p class="hint">Satu form untuk satu hari. Isinya pengambilan & pemakaian yang disetujui L2 pada tanggal itu, dengan QR + kode unik L1/L2 di sheet Verifikasi QR.</p></div>';
    }
  }else{
    var years=[];for(var y=+today().slice(0,4);y>=2024;y--)years.push(y);
    h+='<div class="field"><label for="lapTahun">Tahun</label><select id="lapTahun">'
      +years.map(function(y){return '<option value="'+y+'"'+(LAP.tahun===y?' selected':'')+'>'+y+'</option>'}).join('')+'</select></div>';
  }
  return h;
}
var LAP_LAST=null;
function renderRoleHome(){
  if(!ME||!$('lapTable'))return;
  lapInit();
  Array.prototype.forEach.call(document.querySelectorAll('#lapKel button'),function(b){
    b.setAttribute('aria-pressed',String(b.getAttribute('data-kel')===LAP.kel))});
  var pers=LAP_PER[LAP.kel];
  if(!pers.some(function(p){return p[0]===LAP.per}))LAP.per=pers[0][0];
  $('lapPer').innerHTML=pers.map(function(p){
    return '<button type="button" data-per="'+p[0]+'" aria-pressed="'+String(LAP.per===p[0])+'">'+p[1]+'</button>'}).join('');
  Array.prototype.forEach.call($('lapPer').querySelectorAll('button'),function(b){
    b.addEventListener('click',function(){LAP.per=b.getAttribute('data-per');LAP.sortK='';renderRoleHome()})});
  $('lapFilters').innerHTML=lapFiltersHtml();
  if($('lapGrup'))$('lapGrup').addEventListener('change',function(){LAP.grup=this.value;renderRoleHome()});
  if($('lapBulan'))$('lapBulan').addEventListener('change',function(){if(this.value)LAP.bulan=this.value;renderRoleHome()});
  if($('lapEgDate'))$('lapEgDate').addEventListener('change',function(){LAP.egDate=this.value});
  if($('lapTahun'))$('lapTahun').addEventListener('change',function(){LAP.tahun=+this.value;renderRoleHome()});
  if($('lapExpEG001'))$('lapExpEG001').hidden=!(LAP.kel==='sparepart'&&LAP.per==='pengambilan');
  if($('lapExpGas'))$('lapExpGas').hidden=!(LAP.kel==='utility'&&LAP.grup==='gas');
  var o=lapBuild();LAP_LAST=o;
  $('lapTableTitle').textContent=o.title;
  $('lapTable').innerHTML=lapTableHtml(o);
  Array.prototype.forEach.call($('lapTable').querySelectorAll('th[data-sort]'),function(th){
    th.addEventListener('click',function(){
      var k=+th.getAttribute('data-sort');
      if(LAP.sortK===k)LAP.sortDir*=-1;else{LAP.sortK=k;LAP.sortDir=1}
      renderRoleHome();
    })});
  $('lapTableNote').textContent=o.note||'';
  $('lapFilterNote').textContent='';
  $('lapChart1Title').textContent=o.chart1.title;
  $('lapChart1').innerHTML=lapBarChart(o.chart1);
  $('lapLegend1').innerHTML=LAP.per==='pengambilan'
    ?'<span><i style="background:#0E7C86"></i>Transaksi per hari</span>'
    :o.chart1.cal
    ?'<span><i style="background:#2E9E5B"></i>Realisasi</span><span><i style="background:#C5221F"></i>Belum terealisasi</span><span><i style="background:none;border:1.4px solid var(--muted)"></i>Rencana</span>'
    :'<span><i style="background:#0E7C86"></i>Biaya (Rp)</span>'+(o.chart1.budget&&o.chart1.budget.some(function(v){return v!=null})?'<span><i style="background:none;border:1.4px solid var(--muted)"></i>Anggaran</span><span><i style="background:#C5221F"></i>Lewat anggaran</span>':'');
  $('lapChart2Title').textContent=o.chart2.title;
  $('lapChart2').innerHTML=lapLineChart(o.chart2);
  $('lapLegend2').innerHTML=LAP.per==='pengambilan'
    ?'<span><span class="ln" style="border-top-color:#5B4CAD"></span>Nilai disetujui per hari (Rp)</span>'
    :'<span><span class="ln" style="border-top-color:#5B4CAD"></span>Rasio</span>'
    +(o.chart2.calPct?'<span><i style="background:#2E9E5B"></i>% Realization</span><span><i style="background:none;border:1.4px solid var(--muted)"></i>Rencana 100%</span>':(o.chart2.target!=null?'<span><span class="ln"></span>Target</span>':''));
  $('lapExtra').innerHTML=o.extra||'';
  setPrintMeta();
}
function lapExportRows(){
  var o=LAP_LAST||lapBuild();
  function txt(c){return c==null?'':(typeof c==='object'?(c.txt!=null?c.txt:lapFmt(c.v)):String(c))}
  var rows=[o.cols.slice()];
  o.rows.forEach(function(r){rows.push(r.cells.map(txt))});
  if(o.total)rows.push(o.total.map(txt));
  if(o.extraRows)o.extraRows.forEach(function(r){rows.push(r.map(txt))});
  return {title:o.title,rows:rows};
}
async function lapExport(format,btn){
  hideMsg('lapMsg');
  var ex=lapExportRows();
  try{await busy('lapexp'+format,btn,'Menyiapkan…',async function(){
    var r=await fetch('/api/export/laporan',{method:'POST',
      headers:{'Authorization':'Bearer '+T,'Content-Type':'application/json'},
      body:JSON.stringify({format:format,title:ex.title,rows:ex.rows})});
    if(r.status===401)sessionExpired();
    if(!r.ok){var j=null;try{j=await r.json()}catch(e){}
      throw new Error((j&&j.error)||('Ekspor gagal ('+r.status+')'))}
    var name='laporan.'+format;
    var cd=r.headers.get('content-disposition')||'',m=cd.match(/filename="?([^";]+)"?/);
    if(m)name=m[1];
    downloadBlob(await r.blob(),name);
    showMsg('lapMsg','Laporan terunduh: '+name+'.','ok');
  })}catch(e){showMsg('lapMsg',humanErr(e),'err')}
}
function setPrintMeta(){
  var el=$('printMeta');if(!el)return;
  el.textContent='Dicetak '+tgl(today())+', '+(ME?roleName(ME.role):'')+(LAP_LAST?' · '+LAP_LAST.title:'');
}
function renderBeranda(){
  var td=today(),h=witaParts().hour;
  var salam=h<11?'Selamat pagi':(h<15?'Selamat siang':(h<19?'Selamat sore':'Selamat malam'));
  var first=((ME&&(ME.name||ME.username))||'').split(' ')[0];
  $('greetTitle').textContent=salam+(first?', '+first:'');
  $('crumbDate').textContent=HARI[parseD(td).getDay()]+', '+tgl(td);
  var metersToday={};DATA.utility.filter(function(x){return x.date===td}).forEach(function(x){metersToday[x.meter_id]=1});
  var allIds=DATA.meters.map(function(m){return m.id});
  var nToday=allIds.filter(function(id){return metersToday[id]}).length;
  var pend=pendingList();
  renderKpis(nToday,allIds,pend);
  renderRoleHome();
  renderCost(pend);
  renderUtilBoxes();
  renderAlerts();
  Array.prototype.forEach.call(document.querySelectorAll('[data-screen="beranda"] [data-go]'),function(b){
    if(!b._goBound){b._goBound=1;b.addEventListener('click',function(){go(b.getAttribute('data-go'))})}});
}

function renderUtility(){
  var td=today(),over=[];
  $('meterCards').innerHTML=DATA.meters.map(function(m){
    var st=meterStatus(m,td);
    if(st.over)over.push(meterLabel(m.id,m.name)+' ('+Math.round(st.pct)+'% dari batas '+num(st.limit)+' '+st.limitUnit+')');
    var big,sub,meta,pill='';
    var lastAny=lastOfMeter(m.id);
    var tglTerakhir=lastAny?('Data terakhir '+tgl(lastAny.date)+' ('+ageLabel(lastAny.date)+')'):'Belum pernah ada data';
    if(st.state==='miss'){
      big=lastAny?(num(m.id===GAS_ID?gasKgOf(lastAny):usageDisp(m,lastAny))+' <small>'+esc(unitLabel(m.unit))+'</small>'):'Belum ada data';
      sub=lastAny?('terakhir '+tglShort(lastAny.date)):(st.limit>0?'Batas harian '+num(st.limit)+' '+st.limitUnit:'');
      /* Solar netral tanpa pill. Meter lain ditandai ringkas hanya
         bila kemarin kosong; hari berjalan tidak ditandai. */
      var kemarinKosong=m.id!==3&&!DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===shiftDay(td,-1)});
      meta=lastAny?'':'Belum pernah ada data';
      pill=kemarinKosong?'<span class="pill bad">Kemarin kosong</span>':'';
    }else if(m.id===GAS_ID){
      var kg=gasKgOf(st.today);
      big=num(kg)+' <small>kg</small>';
      sub=limitLine(st);
      meta=tglTerakhir+', '+(st.today.meter_akhir!=null?('meter akhir '+num(st.today.meter_akhir)+' m³, selisih '+num(st.today.delta_m3)+' m³, '):'')+num(gasMmbtuOf(st.today))+' MMBtu, biaya '+rp(effCost(st.today));
    }else{
      big=num(usageDisp(m,st.today))+' <small>'+esc(unitLabel(m.unit))+'</small>';sub=st.state==='baseline'?'Pemakaian dihitung dari angka berikutnya':limitLine(st);
      meta=tglTerakhir+', '+(st.today.usage_only?'pemakaian tercatat '+num(st.usage)+' '+unitLabel(m.unit):'angka meter '+num(st.today.value)+' '+unitLabel(m.unit))+', biaya '+rp(st.today.cost);
    }
    var prog=st.limit>0?'<span class="progress" role="progressbar" aria-label="Pemakaian '+esc(meterLabel(m.id,m.name))+' terhadap batas harian" aria-valuemin="0" aria-valuemax="100" aria-valuenow="'+Math.round(Math.min(st.pct||0,100))+'"><i class="bar '+st.barCls+'" style="width:'+Math.min(st.pct||0,100)+'%"></i></span>':'';
    if(st.state!=='miss')pill='<span class="pill '+st.pillCls+'">'+esc(st.label)+'</span>';
    return'<button type="button" class="mcard" data-meter="'+m.id+'" aria-pressed="'+(m.id===selMeter)+'" aria-label="'+esc(meterLabel(m.id,m.name)+', '+st.label+', '+tglTerakhir)+'"><span class="mcard-top"><b>'+esc(meterLabel(m.id,m.name))+'</b>'+pill+'</span>'
      +'<span class="mcard-big num">'+big+'</span>'+(sub?'<span class="mcard-sub">'+esc(sub)+'</span>':'')
      +prog+(meta?'<span class="mcard-meta num">'+esc(meta)+'</span>':'')+'</button>';
  }).join('');
  Array.prototype.forEach.call($('meterCards').querySelectorAll('[data-meter]'),function(b){
    b.addEventListener('click',function(){selMeter=+b.getAttribute('data-meter');renderUtility()})});
  var m=DATA.meters.filter(function(x){return x.id===selMeter})[0];
  $('trendTitle').textContent='Tren '+trendDays+' hari, '+(m?meterLabel(m.id,m.name)+' ('+unitLabel(m.unit)+')':'');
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
  if(!pT){el.innerHTML=pY?('<p class="empty">POC terakhir '+tgl(pY.date)+': '+num(pY.pcs)+' pcs.</p>'):'<p class="empty">Belum ada data POC.</p>';return}
  var lengkap=[1,2,4,5].every(function(id){return rowsT.some(function(x){return x.meter_id===id})});
  var per=pT.pcs>0&&lengkap?costT/(pT.pcs/1000):null;
  var d=pY&&pY.pcs?((pT.pcs-pY.pcs)/pY.pcs*100):null;
  el.innerHTML='<dl class="kv"><dt>Hasil produksi hari ini</dt><dd>'+num(pT.pcs)+' pcs</dd>'
    +'<dt>'+(pY&&pY.date===shiftDay(td,-1)?'Dibanding kemarin':'Dibanding '+tglShort(pY?pY.date:td))+'</dt><dd>'+(d==null?'Belum ada pembanding':(d>=0?'Naik ':'Turun ')+Math.abs(d).toLocaleString('id-ID',{maximumFractionDigits:1})+'%')+'</dd>'
    +'<dt>Biaya per 1.000 pcs</dt><dd>'+(per==null?('— (meter aliran + LPG belum lengkap hari ini; Solar tidak menggugurkan)'):rp(per))+'</dd></dl>';
}
var histLimit={u:6,p:20,s:20};
function renderReport7(){ renderRoleHome(); }
function issueStatusLabel(r){
  var label={PENDING:'Menunggu L1 Shift Leader',PENDING_L2:'Menunggu L2 SPV',APPROVED:'Disetujui',REJECTED:'Ditolak'}[r.status];
  if(label){
    if(r.status==='APPROVED'&&(!r.approved_by||/^ors/i.test(String(r.approved_by))))return'Tercatat';
    return label;
  }
  return'Status: '+r.status;
}
function issueHay(r){
  var mat=DATA.materials.filter(function(m){return m.id===r.material_id})[0];
  return [r.material||'',mat?mat.code:'',mat?mat.name:'',namaTampil(r.material||''),
    r.date||'',tgl(r.date||''),r.requested_by||'',r.approved_by||'',
    r.reason||'',r.job_ref||'',r.machine||'',r.line||'',r.giver||'',r.receiver||'',r.user_party||'',issueStatusLabel(r)].join(' ');
}
function issueRowHtml(r){
  var mat=DATA.materials.filter(function(m){return m.id===r.material_id})[0];
  var u=mat?unitLabel(mat.unit):'';
  var nama=namaTampil(r.material||(mat?mat.name:''))||('Material '+r.material_id);
  var label=issueStatusLabel(r);
  var pillCls=label==='Disetujui'?'ok':(label==='Ditolak'?'bad':((label==='Menunggu L1 Shift Leader'||label==='Menunggu L2 SPV')?'wait':'neutral'));
  var alasan=String(r.reason||'');
  var ref=String(r.job_ref||'');
  if(/^(ors|riwayat good issue ors)$/i.test(alasan.trim()))alasan='';
  if(/^ors$/i.test(ref.trim()))ref='';
  var namaPengambil=r.requested_by_name||r.requested_by||'—';
  var namaPenyetuju=r.approved_by_name||r.approved_by||'';
  var parafAt=r.approved_at?(' · paraf elektronik '+tgl(String(r.approved_at).slice(0,10))+' '+String(r.approved_at).slice(11,16)):'';
  var aktor=/^ors/i.test(String(r.requested_by||''))?'':(r.user_party==='SCM'?'Dicatat '+esc(namaPengambil)+' untuk SCM':'Diminta '+esc(namaPengambil));
  if(r.l1_by_name)aktor+=(aktor?', ':'')+'L1 '+esc(r.l1_by_name)+(r.l1_code?' · '+esc(r.l1_code):'');
  if(r.status==='APPROVED'&&r.approved_by&&!/^ors/i.test(String(r.approved_by)))aktor+=(aktor?', ':'')+'L2 '+esc(namaPenyetuju)+parafAt+(r.l2_code?' · '+esc(r.l2_code):'');
  else if(r.status==='REJECTED'&&r.approved_by&&!/^ors/i.test(String(r.approved_by)))aktor+=(aktor?', ':'')+'ditolak'+(r.reject_stage?' '+stageLabelJs(r.reject_stage):'')+' '+esc(namaPenyetuju)+parafAt;
  var meta=['#'+r.id,tgl(r.date)+(r.time?' '+esc(r.time):''),num(r.qty)+(u?' '+u:'')].join(' · ');
  var mirip=DATA.issues.filter(function(x){return x.id!==r.id&&x.material_id===r.material_id&&x.qty===r.qty&&x.date===r.date&&x.requested_by===r.requested_by&&x.reason===r.reason}).length>0;
  var lokasi=[r.machine,lineLabel(r.line)].filter(Boolean).join(', ');
  if(lokasi)meta+=', '+esc(lokasi);
  if(r.giver&&r.receiver)meta+=', '+esc(r.giver)+' → '+esc(r.receiver);else if(r.receiver)meta+=', pengambil '+esc(r.receiver);
  if(alasan)meta+=', '+esc(alasan);
  if(ref)meta+=', '+esc(ref);
  if(r.stock_override)meta+=', persetujuan khusus: '+esc(r.override_reason||'');
  var harga=r.amount_known?'':(aktor?', ':'')+'harga satuan belum ditetapkan';
  return'<div class="row"><div class="main"><strong>'+esc(nama)+'</strong>'
    +'<div class="meta">'+meta+'</div>'
    +(aktor||harga?'<div class="meta">'+aktor+harga+'</div>':'')+'</div>'
    +'<div class="rowside"><div class="amt">'+amtLabel(r)+'</div>'
    +(label==='Tercatat'||label==='Disetujui'?'':'<span class="pill '+pillCls+'">'+esc(label)+'</span>')
    +(mirip?'<span class="pill warn">Mirip transaksi lain</span>':'')+approveButtons(r)+'</div></div>';
}
function renderHistory(){renderStockSummary();renderAlertPage();renderRepSections();
  var q=($('uSearch').value||'').trim();
  var u=sortedDesc(DATA.utility,'date').filter(function(r){return!q||cocokCari(meterLabel(r.meter_id,r.name)+' '+tgl(r.date)+' '+r.date,q)});
  $('uHistory').innerHTML=u.length?u.slice(0,histLimit.u).map(function(r){
    var amt,meta2;
    var hm=DATA.meters.filter(function(x){return x.id===r.meter_id})[0];
    if(r.meter_id===GAS_ID){var kg=gasKgOf(r);
      amt=num(kg)+' kg';
      meta2=(r.meter_akhir!=null?('selisih '+num(r.delta_m3)+' m³, '):'')+num(gasMmbtuOf(r))+' MMBtu, '+rp(effCost(r));
    }else{amt=num(usageDisp(hm,r))+' '+esc(unitLabel(r.unit));meta2=rp(r.cost)}
    return'<div class="row"><div class="main"><strong>'+esc(meterLabel(r.meter_id,r.name))+'</strong><div class="meta">'+tgl(r.date)+((r.legacy_kg||r.usage_only)?'':', angka meter '+num(r.value)+' '+esc(unitLabel(r.unit)))+'</div></div><div class="rowside"><div class="amt">'+amt+'</div><div class="meta">'+meta2+'</div>'+statusPill(r.status)
      +'<div class="rowact2">'+uEditBtnHtml(r.date,'data-correct-u',r.id)+'</div></div></div>'}).join(''):(q?kosongCariHtml(q,'Periksa nama meter atau tanggal, contoh: LWBP atau 12 Des.'):'<p class="empty">Belum ada angka meter utility.</p>');
  if(q)bindHapusCari($('uHistory'),'uSearch',renderHistory);
  bindCorrect($('uHistory'));
  $('uMore').hidden=u.length<=histLimit.u;
  var p=sortedDesc(DATA.poc,'date');
  $('pHistory').innerHTML=p.length?p.slice(0,histLimit.p).map(function(r){return'<div class="row"><div class="main"><strong>'+num(r.pcs)+' pcs</strong><div class="meta">'+tgl(r.date)+(r.warning?', '+esc(r.warning):'')+'</div></div><div class="rowside">'+(r.ton==null?'':'<div class="amt">'+num(r.ton)+' ton</div>')+'<div class="rowact2"><button class="btn secondary small" type="button" data-correct-p="'+r.id+'">Koreksi</button></div></div></div>'}).join(''):'<p class="empty">Belum ada data POC.</p>';
  bindCorrect($('pHistory'));
  $('pMore').hidden=p.length<=histLimit.p;
  var sq=($('sSearch').value||'').trim();
  var sAll=DATA.issues.slice().sort(function(a,b){
    return a.date===b.date?b.id-a.id:(a.date<b.date?1:-1)});
  var sFilter=sAll.filter(function(r){
    return issueStatus==='semua'
      ||(issueStatus==='menunggu'&&(r.status==='PENDING'||r.status==='PENDING_L2'))
      ||(issueStatus==='disetujui'&&r.status==='APPROVED')
      ||(issueStatus==='ditolak'&&r.status==='REJECTED')});
  var s=sFilter.filter(function(r){return!sq||cocokCari(issueHay(r),sq)});
  var sCount=$('sCount');
  if(sCount)sCount.textContent=sq?(s.length+' hasil untuk \''+sq.slice(0,40)+'\''):(s.length+' pengambilan & pemakaian');
  $('sHistory').innerHTML=s.length?s.slice(0,histLimit.s).map(issueRowHtml).join('')
    :(sq?kosongCariHtml(sq,'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.')
      :(issueStatus!=='semua'
        ?'<div class="emptybox" role="status"><b>Tidak ada pengambilan & pemakaian '+({menunggu:'menunggu persetujuan',disetujui:'disetujui',ditolak:'ditolak'}[issueStatus])+'.</b>'
          +'<br><button class="btn secondary small" type="button" data-lihat-semua>Lihat semua</button></div>'
        :'<p class="empty">Belum ada permintaan pengambilan & pemakaian.</p>'));
  if(sq)bindHapusCari($('sHistory'),'sSearch',renderHistory);
  Array.prototype.forEach.call($('sHistory').querySelectorAll('[data-lihat-semua]'),function(b){
    b.addEventListener('click',function(){issueStatus='semua';
      Array.prototype.forEach.call(document.querySelectorAll('#issueStatusSeg button'),function(x){
        x.setAttribute('aria-pressed',String(x.getAttribute('data-ist')==='semua'))});
      setUrlState('sparepart-riwayat',{status:'semua'},true);renderHistory()})});
  $('sMore').hidden=s.length<=histLimit.s;
  bindIssueButtons($('sHistory'));
  var stockQ=(($('stockSearch')||{}).value||'').trim();
  var canManage=isSparepart()||isAdmin();
  var impCard=$('stockImportCard');if(impCard)impCard.hidden=!canManage;
  function bufferOf(m){return m.buffer_stock!=null?m.buffer_stock:(m.buffer!=null?m.buffer:null)}
  function kelasOf(m){
    if(m.movement_class)return m.movement_class;
    var buf=bufferOf(m),av=availOf(m);
    if(buf!=null&&m.stock_set!==false&&av<=buf)return 'critical';
    var from=shiftDay(today(),-89);
    var cnt=DATA.issues.filter(function(x){return x.material_id===m.id&&x.status==='APPROVED'&&(x.date||'')>=from}).length;
    return cnt>=4?'fast':'slow';
  }
  var stockAll=DATA.materials.filter(function(m){return !m.inactive&&m.active!==false});
  /* v1.27.0: saat mencari, saringan kelas diabaikan agar hasil sama
     dengan pencarian di input (sebelumnya barang Fast/Critical hilang
     dari pencarian stok bila saringan Slow aktif). */
  var stockFilterList=stockQ?stockAll:(stockFilter==='nonaktif'
    ?(DATA.materialsManage||[]).filter(function(m){return m.inactive||m.active===false})
    :stockAll.filter(function(m){
    if(stockFilter==='fast'||stockFilter==='slow'||stockFilter==='critical')return kelasOf(m)===stockFilter;
    if(stockFilter==='habis')return isHabis(m);
    if(stockFilter==='menipis')return isMenipis(m);
    return stockFilter==='semua'}));
  var stockList=stockFilterList.filter(function(m){
    return!stockQ||cocokCari(m.code+' '+m.name+' '+namaTampil(m.name),stockQ)});
  stockList.sort(function(a,b){return stockQ?skorCari(a.code,a.name,stockQ)-skorCari(b.code,b.name,stockQ)
    ||namaTampil(a.name).localeCompare(namaTampil(b.name))
    :namaTampil(a.name).localeCompare(namaTampil(b.name))});
  var stCount=$('stockCount');
  if(stCount)stCount.textContent=stockQ?(stockList.length+' hasil untuk \''+stockQ.slice(0,40)+'\''):(stockList.length+(stockFilter==='nonaktif'?' material nonaktif':' material aktif'));
  var kelasLabel={fast:'Fast',slow:'Slow',critical:'Critical'};
  $('stockTable').innerHTML=stockList.length
    ?'<table class="rep stocktbl"><caption class="sr-only">Stok material</caption><thead><tr>'
      +'<th>Kode</th><th>Nama</th><th class="col-satuan">Satuan</th><th class="n">Stok</th><th class="n">Buffer</th>'
      +'<th class="n col-harga">Harga</th><th class="n col-nilai">Nilai</th><th>Kelas</th><th class="col-aksi">Aksi</th></tr></thead><tbody>'
      +stockList.slice(0,100).map(function(m){
        var av=availOf(m),u=unitLabel(m.unit),buf=bufferOf(m),kelas=kelasOf(m);
        var harga=priceValidJs(m)?rp(m.last_price):'—';
        var nilai=(priceValidJs(m)&&m.stock>0)?rp(m.stock*m.last_price):'—';
        var stokTxt=m.stock_set===false?'—':num(m.stock)+' '+u+(av!==m.stock?' (tersedia '+num(av)+')':'');
        var nonaktif=m.inactive||m.active===false;
        var aksiBtn='<span class="stockact-row"><button class="btn secondary stockact" type="button" data-mat-riwayat="'+m.id+'" aria-label="Riwayat stok '+esc(namaTampil(m.name))+'">Riwayat</button>'+(canManage?'<button class="btn secondary stockact" type="button" data-mat-atur="'+m.id+'" aria-label="Atur buffer dan klasifikasi '+esc(namaTampil(m.name))+'">Atur</button><button class="btn secondary stockact" type="button" data-mat-active="'+m.id+'" data-to="'+(nonaktif?'1':'0')+'" aria-label="'+(nonaktif?'Aktifkan ':'Nonaktifkan ')+esc(namaTampil(m.name))+'">'+(nonaktif?'Aktifkan':'Nonaktifkan')+'</button>':'')+'</span>';
        return '<tr><td class="col-kode">'+esc(m.code)+'</td><td class="col-nama"><b>'+esc(namaTampil(m.name))+'</b></td>'
          +'<td class="col-satuan">'+esc(u)+'</td><td class="n col-stok">'+esc(stokTxt)+'</td>'
          +'<td class="n col-buffer">'+(buf==null?'—':num(buf))+'</td>'
          +'<td class="n col-harga">'+esc(harga)+'</td><td class="n col-nilai">'+esc(nilai)+'</td>'
          +'<td class="col-kelas"><span class="kelas-wrap"><span class="kelas '+kelas+'">'+kelasLabel[kelas]+'</span>'+(m.movement_class_override?'<span class="manualtag">manual</span>':'')+'</span></td>'
          +'<td class="col-aksi">'+aksiBtn+'</td>'
          +'</tr>'}).join('')
      +'</tbody></table>'
      +(stockList.length>100?'<p class="empty">Menampilkan 100 dari '+stockList.length+' material. Persempit kata kunci untuk melihat lainnya.</p>':'')
    :(stockQ?kosongCariHtml(stockQ,'Periksa ejaan kode atau nama material. Tanda hubung tidak perlu diketik, contoh: ORING.')
      :'<div class="emptybox" role="status"><b>Tidak ada material pada saringan ini.</b>'
        +'<br><button class="btn secondary small" type="button" data-lihat-semua-stok>Lihat semua</button></div>');
  if(stockQ)bindHapusCari($('stockTable'),'stockSearch',renderHistory);
  Array.prototype.forEach.call($('stockTable').querySelectorAll('[data-lihat-semua-stok]'),function(b){
    b.addEventListener('click',function(){stockFilter='semua';
      Array.prototype.forEach.call(document.querySelectorAll('#stockFilterSeg button'),function(x){
        x.setAttribute('aria-pressed',String(x.getAttribute('data-sf')==='semua'))});
      setUrlState('sparepart',{filter:'semua'},true);renderHistory()})});
  var manageList=DATA.materialsManage||DATA.materials;
  var inact=manageList.filter(function(m){return m.inactive||m.active===false});
  var ibox=$('inactiveBox');
  if(ibox){
    ibox.hidden=!canManage||!inact.length;
    if(canManage&&inact.length){
      $('inactiveSummary').textContent='Material nonaktif ('+inact.length+') — tidak tampil di stok dan pengambilan & pemakaian';
      $('inactiveList').innerHTML=inact.slice(0,100).map(function(m){
        return '<div class="row"><div class="main"><strong>'+esc(namaTampil(m.name))+'</strong>'
          +'<div class="meta">'+esc(m.code)+' · stok '+num(m.stock)+' '+esc(unitLabel(m.unit))+'</div></div>'
          +'<div class="rowside"><button class="btn secondary stockact" type="button" data-mat-riwayat="'+m.id+'">Riwayat</button> '+(canManage?'<button class="btn secondary stockact" type="button" data-mat-active="'+m.id+'" data-to="1">Aktifkan</button>':'')+'</div></div>'}).join('');
    }
  }
  Array.prototype.forEach.call(document.querySelectorAll('[data-mat-active]'),function(b){
    b.addEventListener('click',async function(){
      var to=b.getAttribute('data-to')==='1',id=b.getAttribute('data-mat-active');
      if(!window.confirm((to?'Aktifkan':'Nonaktifkan')+' material ini?'+(to?'':' Material nonaktif tidak tampil di stok dan tidak bisa dipakai.')))return;
      try{await busy('mat'+id,b,'Menyimpan…',function(){return api('/api/materials/'+id+'/active','POST',{active:to})});
        await loadAll();showMsg('stockMsg',to?'Material diaktifkan.':'Material dinonaktifkan.','ok');
      }catch(e){showMsg('stockMsg',humanErr(e),'err')}
    })});
  Array.prototype.forEach.call(document.querySelectorAll('[data-mat-riwayat]'),function(b){
    b.addEventListener('click',function(){sheetTrigger=b;openStockHistory(+b.getAttribute('data-mat-riwayat'))})});
  Array.prototype.forEach.call(document.querySelectorAll('[data-mat-atur]'),function(b){
    b.addEventListener('click',function(){
      var id=+b.getAttribute('data-mat-atur');
      var m=(DATA.materialsManage||DATA.materials).filter(function(x){return x.id===id})[0]
        ||DATA.materials.filter(function(x){return x.id===id})[0];
      if(!m)return;
      var buf=bufferOf(m),auto=m.movement_class_auto||kelasOf(m),ov=m.movement_class_override||'';
      var kelasLabel2={fast:'Fast',slow:'Slow',critical:'Critical'};
      openDialog({title:'Atur buffer & klasifikasi',sub:namaTampil(m.name)+' ('+m.code+')',okLabel:'Simpan',
        fields:'<div class="field"><label for="dlgBuffer">Buffer ('+esc(unitLabel(m.unit))+')</label>'
          +'<input id="dlgBuffer" type="text" inputmode="decimal" autocomplete="off" value="'+(buf==null?'':esc(String(buf)))+'" placeholder="Kosongkan untuk menghapus">'
          +'<p class="hint">Kosongkan lalu simpan untuk menghapus buffer.</p></div>'
          +'<div class="field"><label for="dlgKelas">Klasifikasi Fast/Slow/Critical</label>'
          +'<select id="dlgKelas"><option value=""'+(ov===''?' selected':'')+'>Otomatis (saat ini '+kelasLabel2[auto]+')</option>'
          +['fast','slow','critical'].map(function(k){return '<option value="'+k+'"'+(ov===k?' selected':'')+'>'+kelasLabel2[k]+' (manual)</option>'}).join('')
          +'</select><p class="hint">Otomatis: Critical di bawah buffer, Fast 4 kali atau lebih dalam 90 hari, Slow selebihnya.</p></div>'
          +'<div class="field"><label for="dlgAlasan">Alasan (opsional)</label>'
          +'<input id="dlgAlasan" type="text" maxlength="300" placeholder="Boleh dikosongkan"></div>',
        onSubmit:async function(){
          var alasan=$('dlgAlasan').value.trim();
          var bufRaw=$('dlgBuffer').value.trim();
          var bufBaru=bufRaw===''?null:parseID(bufRaw);
          if(bufBaru!==null&&(!isFinite(bufBaru)||bufBaru<0))throw new Error('Buffer harus angka tidak negatif, atau kosongkan.');
          if(bufBaru!==null&&String(m.unit).toLowerCase()==='pcs'&&Math.floor(bufBaru)!==bufBaru)throw new Error('Buffer untuk satuan Pcs harus bilangan bulat.');
          var kelasBaru=$('dlgKelas').value;
          var bufBerubah=(buf==null)!==(bufBaru==null)||(buf!=null&&bufBaru!=null&&buf!==bufBaru);
          var kelasBerubah=kelasBaru!==ov;
          if(!bufBerubah&&!kelasBerubah)throw new Error('Tidak ada perubahan buffer atau klasifikasi.');
          if(bufBerubah)await api('/api/materials/'+id+'/buffer','POST',{buffer_stock:bufBaru,reason:alasan});
          if(kelasBerubah)await api('/api/materials/'+id+'/movement-class','POST',{movement_class_override:kelasBaru||null,reason:alasan});
          closeDialog();await loadAll();
          showMsg('stockMsg','Buffer dan klasifikasi '+namaTampil(m.name)+' tersimpan.','ok');
        }});
    })});
}
/* Permintaan sparepart baru tanpa kode material (v1.13.0). */
function reqStatusLabel(st){return{MENUNGGU:'Menunggu',DIPROSES:'Diproses',SELESAI:'Selesai',DITOLAK:'Ditolak'}[st]||st}
function renderRequests(){
  var el=$('reqList');if(!el)return;
  var canManage=isSparepart()||isAdmin();
  var title=$('reqListTitle');
  if(title)title.textContent=(canManage||isManagement())?'Semua permintaan sparepart baru':'Permintaan saya';
  var rows=(DATA.requests||[]).slice().sort(function(a,b){
    return a.date===b.date?b.id-a.id:(a.date<b.date?1:-1)});
  if(!rows.length){el.innerHTML='<p class="empty">Belum ada permintaan sparepart baru.</p>';return}
  el.innerHTML=rows.map(function(q){
    var pillCls=q.status==='SELESAI'?'ok':(q.status==='DITOLAK'?'bad':(q.status==='DIPROSES'?'neutral':'wait'));
    var meta=[tgl(q.date),num(q.qty)+' '+esc(q.unit||'')].join(' · ');
    if(q.spec)meta+=', '+esc(q.spec);
    var lokasi=[q.machine,lineLabel(q.line)].filter(Boolean).join(', ');
    if(lokasi)meta+=', '+esc(lokasi);
    var act=canManage?'<div class="reqact"><label class="sr-only" for="reqStatus'+q.id+'">Status permintaan '+esc(q.name)+'</label>'
      +'<select id="reqStatus'+q.id+'">'
      +['MENUNGGU','DIPROSES','SELESAI','DITOLAK'].map(function(st){
          return '<option value="'+st+'"'+(q.status===st?' selected':'')+'>'+reqStatusLabel(st)+'</option>'}).join('')
      +'</select><input id="reqNote'+q.id+'" type="text" maxlength="500" placeholder="Catatan (boleh kosong)" aria-label="Catatan status">'
      +'<button class="btn secondary small" type="button" data-req-status="'+q.id+'">Simpan status</button></div>':'';
    return '<div class="row"><div class="main"><strong>'+esc(q.name)+'</strong>'
      +'<div class="meta">'+meta+'</div>'
      +'<div class="meta">'+esc(q.reason||'')+' · diminta '+esc(q.requested_by||'—')
      +(q.note?', catatan: '+esc(q.note):'')+'</div>'+act+'</div>'
      +'<div class="rowside"><span class="pill '+pillCls+'">'+esc(reqStatusLabel(q.status))+'</span></div></div>';
  }).join('');
  Array.prototype.forEach.call(el.querySelectorAll('[data-req-status]'),function(b){
    b.addEventListener('click',async function(){
      var id=b.getAttribute('data-req-status');
      var st=$('reqStatus'+id).value,note=$('reqNote'+id).value.trim();
      try{await busy('req'+id,b,'Menyimpan…',function(){
          return api('/api/sparepart/requests/'+id+'/status','POST',{status:st,note:note})});
        await loadAll();
        showMsg('reqListMsg','Status permintaan menjadi '+reqStatusLabel(st)+'.','ok');
      }catch(e){showMsg('reqListMsg',humanErr(e),'err')}
    })});
}
async function processIssue(btn,action){
  var id=btn.getAttribute('data-'+action);
  var iss=DATA.issues.filter(function(x){return x.id===+id})[0];
  var verb=action==='approve'?'Setujui':'Tolak';
  var overrideReason='';
  if(action==='approve'&&iss&&iss.status==='PENDING_L2'){
    var matA=DATA.materials.filter(function(m){return m.id===iss.material_id})[0];
    if(matA&&matA.stock<iss.qty){
      overrideReason=window.prompt('Stok tercatat '+num(matA.stock)+' '+matA.unit+', diminta '+num(iss.qty)+' '+matA.unit+'. Persetujuan khusus akan membuat stok minus '+num(matA.stock-iss.qty)+' '+matA.unit+' dan tercatat. Tulis alasan persetujuan khusus (minimal 10 karakter), atau batalkan:','')||'';
      if(overrideReason.trim().length<10){showMsg(btn.closest('#queueList')?'homeMsg':'sMsg','Persetujuan khusus dibatalkan: alasan wajib minimal 10 karakter. Permintaan tetap Menunggu L2 SPV.','warn');return}
    }
  }
  if(iss&&!window.confirm(verb+' '+(action==='approve'?stageLabelJs(issueStage(iss))+' ':'')+'permintaan '+iss.material+' sebanyak '+num(iss.qty)+'?'+(action==='approve'?(iss.status==='PENDING_L2'?' Stok akan berkurang setelah L2 ini.':' Stok belum berkurang; lanjut menunggu L2 SPV.'):'')))return;
  var onHome=!!btn.closest('#queueList');
  try{
    var r=await busy('issue'+id,btn,action==='approve'?'Menyetujui…':'Menolak…',function(){return api('/api/sparepart/issue/'+id+'/'+action,'POST',{override_reason:overrideReason})});
    var txt=action==='approve'?(r.status==='PENDING_L2'?('Disetujui L1. Kode '+r.l1_code+'. Menunggu L2 SPV; stok belum berkurang.'):('Disetujui L2. Kode '+r.l2_code+'. Sisa stok sekarang '+num(r.stock_after)+'.')):('Permintaan '+r.material+' ditolak.');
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
    rows=(x.meter_akhir!=null
      ?('<dt>Meter awal</dt><dd>'+num(x.meter_awal)+' m³</dd>'
        +'<dt>Meter akhir</dt><dd>'+num(x.meter_akhir)+' m³</dd>'
        +'<dt>Selisih</dt><dd>'+num(x.delta_m3)+' m³ × Faktor 1 '+numF(x.faktor1)+' × Faktor 2 '+numF(x.faktor2)+'</dd>')
      :'')
      +'<dt>Pemakaian</dt><dd>'+num(gasKgOf(x))+' kg</dd>'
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
    ME.must_change=false;setLoggedIn(true);if(window.__essSplash)window.__essSplash();await loadAll();go('beranda');document.body.classList.add('ready')});
  }catch(e){loginError(humanErr(e),'err','pass')}});
Array.prototype.forEach.call(document.querySelectorAll('[data-logout]'),function(b){b.addEventListener('click',async function(){
  try{await api('/api/logout','POST',{})}catch(e){}
  T='';ME=null;localStorage.removeItem('ess_t');localStorage.removeItem('ess_me');try{sessionStorage.removeItem('ess-splash-login')}catch(e){}setLoggedIn(false);hideMsg('loginMsg')})});
/* material dipilih lewat pencarian (combo), bukan dropdown scroll */

var UORDER=[5,4,1,2,3];
function lastReading(mid,before){
  var rows=DATA.utility.filter(function(r){return r.meter_id===mid&&(!before||r.date<before)})
    .sort(function(a,b){return a.date<b.date?1:-1});
  return rows[0]||null;
}
var USECTIONS=[
 {n:1,title:'Listrik',cls:'cat-netral',icon:'zap',ids:[4,5]},
 {n:2,title:'Air',cls:'cat-air',icon:'droplets',ids:[1]},
 {n:3,title:'Gas',cls:'cat-gas',icon:'flame',ids:[2]},
 {n:4,title:'Solar',cls:'cat-solar',icon:'fuel',ids:[3]}];
function uFieldLabel(mid){return{4:'Pembacaan WBP',5:'Pembacaan LWBP',1:'Pembacaan Meter Air',2:'Pembacaan Meter Gas',3:'Pemakaian Solar'}[mid]||meterLabel(mid)}
function uUnit(mid){var m=DATA.meters.filter(function(x){return x.id===mid})[0];return m?unitLabel(m.unit):''}
var UPOINTS=[
 {key:'gas',mid:2,title:'Gas',cls:'cat-gas',icon:'flame'},
 {key:'air',mid:1,kind:'air',title:'Air',cls:'cat-air',icon:'droplets'},
 {key:'listrik',mid:5,kind:'listrik',title:'Listrik',cls:'cat-listrik',icon:'zap'},
 {key:'solar',mid:3,title:'Solar',cls:'cat-solar',icon:'fuel'},
 {key:'wwtp',mid:0,kind:'point',title:'WWTP',cls:'cat-air',icon:'droplets'}];
var uOpen='gas',gasLine='A';
function uDate(){return ($('udate')&&$('udate').value)||shiftDay(today(),-1)}
function uExisting(mid,date){return DATA.utility.filter(function(r){return r.meter_id===mid&&r.date===date})[0]||null}
/* v1.27.0 lock edit utility: <=2 hari bisa diedit, >2 hari terkunci,
   hanya Administrator yang bisa edit data terkunci (server menegakkan). */
function uAgeDays(date){var a=new Date(today()+'T00:00:00'),b=new Date(date+'T00:00:00');return Math.round((a-b)/86400000)}
function uLocked(date){return uAgeDays(date)>2}
function uCanEdit(date){return isAdmin()||!uLocked(date)}
function uLockHtml(date){return uLocked(date)?'<p class="hint"><span class="pill bad">Terkunci</span></p>':''}
function uEditBtnHtml(date,attr,id){return uCanEdit(date)?'<button class="btn secondary small" type="button" '+attr+'="'+id+'">'+(uLocked(date)?'Edit (Administrator)':'Edit')+'</button>':'<span class="pill bad">Terkunci</span>'}
var gasCond={A:['ok','ok','ok','ok','ok','ok','ok','ok','ok','ok'],B:['ok','ok','ok','ok','ok','ok','ok','ok','ok','ok']};
function gasCondGridHtml(line){
  return '<div class="field"><label>Kondisi tabung/selang Line '+line+' 1–10</label><div class="tubegrid">'
  +gasCond[line].map(function(t,i){var sym=t==='ok'?'✓':(t==='x'?'✕':'–');
    return '<button type="button" class="tubebtn '+t+'" data-gascond="'+line+':'+i+'" aria-label="Tabung Line '+line+' '+(i+1)+'"><span>'+(i+1)+'</span><b>'+sym+'</b></button>'}).join('')
  +'</div><p class="hint">✓ ok/isi · ✕ bocor/rusak · – kosong</p></div>';}
function uDraftLoad(){try{var d=JSON.parse(localStorage.getItem('ess_u_draft')||'{}');return d.date===uDate()?d:{}}catch(e){return{}}}
function uDraftSave(){
  try{var d={date:uDate(),v:{},gasLine:gasLine};
    Array.prototype.forEach.call(document.querySelectorAll('[data-udraft]'),function(i){d.v[i.id]=i.value});
    var old=uDraftLoad();if(old.v)Object.keys(old.v).forEach(function(k){if(!(k in d.v))d.v[k]=old.v[k]});
    localStorage.setItem('ess_u_draft',JSON.stringify(d))}catch(e){}
}
function uPointStatus(pt,date){
  if(pt.kind==='air'){var pd=uExisting(1,date),ck=pointExisting('cuci-krat',date);
    if(!pd&&!ck)return{done:false,meta:'Belum diisi'};
    var mm=DATA.meters.filter(function(x){return x.id===1})[0];
    return{done:!!pd,meta:(pd?('PDAM '+num(usageDisp(mm,pd))+' m³, '+rp(effCost(pd))):'PDAM belum')+(ck?(' · Cuci Krat '+num(ck.used||0)+' m³, '+rp(ck.cost||0)):'')};}
  if(pt.kind==='listrik'){var lw=uExisting(5,date),wb=uExisting(4,date);
    if(!lw&&!wb)return{done:false,meta:'Belum diisi'};
    var lm=DATA.meters.filter(function(x){return x.id===5})[0],wm=DATA.meters.filter(function(x){return x.id===4})[0];
    return{done:!!(lw&&wb),meta:(lw?('LWBP '+num(usageDisp(lm,lw))+' kWh, '+rp(effCost(lw))):'LWBP belum')+' · '+(wb?('WBP '+num(usageDisp(wm,wb))+' kWh, '+rp(effCost(wb))):'WBP belum')};}
  if(pt.kind==='point'){var px=pointExisting(pt.key,date);
    return px?{done:true,meta:num(px.used||0)+' m³'+(px.cost!=null?', '+rp(px.cost):'')}:{done:false,meta:'Belum diisi'}}
  var ex=uExisting(pt.mid,date);
  if(!ex)return{done:false,meta:'Belum diisi'};
  var m=DATA.meters.filter(function(x){return x.id===pt.mid})[0];
  var meta=pt.key==='gas'?(num(gasKgOf(ex))+' kg'+(ex.gas_pressure_bar!=null?', '+num(ex.gas_pressure_bar)+' bar':''))
    :(num(usageDisp(m,ex))+' '+unitLabel(m.unit));
  return{done:true,meta:meta};
}
function gasCondArray(problemText){
  var bad={};String(problemText||'').split(/[^0-9]+/).forEach(function(x){var n=+x;if(n>=1&&n<=10)bad[n]=1});
  var out=[];for(var i=1;i<=10;i++)out.push(bad[i]?'x':'ok');return out;
}
var glDir='AB',glDirTouched=false,glTubes=['ok','ok','ok','ok','ok','ok','ok','ok','ok','ok'];
function glFmt(v){var m=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'];var d=String(v);return (+d.slice(8,10))+' '+m[+d.slice(5,7)-1]+' '+d.slice(0,4)+' '+d.slice(11,16)}
function glLast(){var r=(DATA.gasLine&&DATA.gasLine.records)||[];return r.length?r[r.length-1]:null}
function renderGasLine(){
  var d=DATA.gasLine||{records:[],segments:[],learning:{active:true,month:1,segments:0}};
  var last=glLast(),learn=d.learning||{};if(last&&!glDirTouched)glDir=last.to_line+(last.to_line==='A'?'B':'A');
  var lh=$('glLearn');
  if(lh)lh.innerHTML=learn.active
    ?'<b>Fase belajar 3 bulan</b> · Bulan '+(learn.month||1)+'/3 · '+(learn.segments||0)+' record'
    :'<b>Baseline terbentuk</b> · '+(learn.closed||0)+' segmen';
  var lp=$('glLastCheck');
  if(lp)lp.textContent=last?('Pengecekan terakhir: '+glFmt(last.at)+' · Line '+last.to_line+(last.pressure_bar!=null?' · total pressure terbaca '+num(last.pressure_bar)+' BAR':'')+' · '+esc(last.op_name||'')):'Belum ada pengecekan tercatat.';
  var nm=$('glName');if(nm)nm.textContent=(ME&&ME.name)||'';var sw2=$('glShareWrap');if(sw2)sw2.hidden=!(glLastSaved||last);
  Array.prototype.forEach.call(document.querySelectorAll('[data-gldir]'),function(b){
    b.setAttribute('aria-pressed',String(b.getAttribute('data-gldir')===glDir))});
  var tg=$('glTubes');
  if(tg)tg.innerHTML=glTubes.map(function(t,i){
    var sym=t==='ok'?'✓':(t==='x'?'✕':'–');
    return '<button type="button" class="tubebtn '+t+'" data-tube="'+i+'" aria-label="Tabung '+(i+1)+' '+t+'"><span>Tabung '+(i+1)+'</span><b>'+sym+'</b></button>'}).join('');
  if(tg)Array.prototype.forEach.call(tg.querySelectorAll('[data-tube]'),function(b){
    b.addEventListener('click',function(){var i=+b.getAttribute('data-tube');
      glTubes[i]=glTubes[i]==='ok'?'x':(glTubes[i]==='x'?'-':'ok');renderGasLine()})});
  var segs=(d.segments||[]).slice().reverse();
  var sh=$('glSegments');
  if(sh)sh.innerHTML=segs.length?segs.map(function(sg){
    var hari=num(Math.round(sg.duration_hours/24*10)/10);
    var flag=sg.flag==='terkumpul'?'<span class="pill wait">Terkumpul</span>'
      :sg.flag==='normal'?'<span class="pill ok">Normal</span>'
      :'<span class="pill bad">'+esc(sg.flag)+'</span>';
    return '<div class="row"><div class="grow"><b>Line '+esc(sg.line)+(sg.open?' · berjalan':'')+'</b>'
      +'<div class="meta">'+esc(glFmt(sg.from_at))+' · '+hari+' hari'
      +(sg.delta_m3!=null?' · Δ'+num(sg.delta_m3)+' m³':'')
      +(sg.kg!=null?' · '+num(sg.kg)+' kg':'')
      +(sg.poc_estimasi?' · '+num(sg.poc_estimasi)+' roti (est.)':'')
      +(sg.kg_per_1000pcs!=null?' · '+num(sg.kg_per_1000pcs)+' kg/1.000 roti':'')
      +(sg.pressure_awal!=null?' · pressure '+num(sg.pressure_awal)+(sg.pressure_akhir!=null?' → '+num(sg.pressure_akhir):'')+' BAR':'')
      +(sg.flag_note?'<br>'+esc(sg.flag_note):'')+'</div></div>'
      +'<div class="rowside">'+flag+'</div></div>'}).join('')
    :'<p class="empty">Belum ada segmen.</p>';
}

var glPhotoData='',glLastSaved=null;
function glCaption(r){
  var tubes=r.tabung_cek||[],ok=tubes.filter(function(t){return t==='ok'}).length,
    bad=tubes.map(function(t,i){return t==='x'?(i+1):null}).filter(Boolean),
    empty=tubes.map(function(t,i){return t==='-'?(i+1):null}).filter(Boolean);
  return 'Ganti Line Gas '+r.from_line+' → '+r.to_line+'\n'
    +'Waktu: '+glFmt(r.at)+' WITA\n'
    +'Meter: '+num(r.meter_m3)+' m³\n'
    +(r.pressure_bar!=null?'Pressure: '+num(r.pressure_bar)+' BAR\n':'')
    +'Pengecek: '+(r.op_name||'')+'\n'
    +'Tabung: '+ok+' ok'+(bad.length?', bermasalah '+bad.join(', '):'')+(empty.length?', kosong '+empty.join(', '):'')
    +(r.note?'\nCatatan: '+r.note:'');
}
async function glShare(){
  var r=glLastSaved||glLast();if(!r)return;
  var text=glCaption(r);
  try{
    if(r.photo&&navigator.canShare){
      var blob=await (await fetch(r.photo)).blob();
      var file=new File([blob],'ganti-line-gas.jpg',{type:blob.type||'image/jpeg'});
      if(navigator.canShare({files:[file]})){await navigator.share({files:[file],text:text,title:'Ganti Line Gas'});return}
    }
    if(navigator.share){await navigator.share({text:text,title:'Ganti Line Gas'});return}
    throw new Error('share tidak didukung');
  }catch(e){
    if(e&&e.name==='AbortError')return;
    try{await navigator.clipboard.writeText(text)}catch(_){}
    if(r.photo){var a=document.createElement('a');a.href=r.photo;a.download='ganti-line-gas.jpg';a.click()}
    showMsg('glMsg','Caption disalin'+(r.photo?' dan foto diunduh':'')+'. Tempel di grup.','ok');
  }
}
function glPhotoChanged(){
  var f=($('glPhoto').files||[])[0];glPhotoData='';
  var img=$('glPhotoPrev');if(img)img.hidden=true;
  if(!f)return;
  var url=URL.createObjectURL(f),im=new Image();
  im.onload=function(){
    var scale=Math.min(1,1280/Math.max(im.width,im.height));
    var cv=document.createElement('canvas');cv.width=Math.round(im.width*scale);cv.height=Math.round(im.height*scale);
    cv.getContext('2d').drawImage(im,0,0,cv.width,cv.height);
    glPhotoData=cv.toDataURL('image/jpeg',0.8);
    if(img){img.src=glPhotoData;img.hidden=false}
    URL.revokeObjectURL(url);
  };
  im.src=url;
}
async function saveGasLine(ev){
  ev.preventDefault();
  var meter=parseID($('glMeter').value),pres=parseID($('glPressure').value);
  if(!isFinite(meter)||meter<0){showMsg('glMsg','Isi meteran saat ganti line.','err');return}
  var body={from_line:glDir[0],to_line:glDir[1],meter_m3:meter,tabung_cek:glTubes,note:$('glNote').value.trim()};if(glPhotoData)body.photo=glPhotoData;
  if(isFinite(pres))body.pressure_bar=pres;
  if($('glAt').value)body.at=$('glAt').value;
  var btn=$('glSaveBtn');btn.disabled=true;
  try{
    var r=await api('/api/gas/line-change','POST',body);
    DATA.gasLine={records:((DATA.gasLine||{}).records||[]).concat([r.record]),segments:r.segments,learning:r.learning};
    showMsg('glMsg','Tercatat. Segmen Line '+r.record.from_line+' selesai, Line '+r.record.to_line+' mulai.','ok');
    $('glMeter').value='';$('glPressure').value='';$('glNote').value='';glLastSaved=r.record;var sw=$('glShareWrap');if(sw)sw.hidden=false;
    renderGasLine();
  }catch(e){showMsg('glMsg',e.message||'Gagal menyimpan.','err')}
  btn.disabled=false;
}
function pointExisting(key,date){return (DATA.points||[]).filter(function(r){return r.point===key&&r.date===date})[0]||null}
function pointLast(key,date){var rows=(DATA.points||[]).filter(function(r){return r.point===key&&r.date<date}).sort(function(a,b){return a.date<b.date?1:-1});return rows[0]||null}
function pointFieldsHtml(pt,date,dv){
  var ex=pointExisting(pt.key,date),last=pointLast(pt.key,date);
  if(ex)return '<p class="hint">Sudah tercatat: meter '+num(ex.meter_awal||0)+' → '+num(ex.meter_akhir||0)+', terpakai '+num(ex.used||0)+' m³'+(ex.flowrate_m3_day!=null?', flowrate '+num(ex.flowrate_m3_day)+' m³/day':'')+(ex.visual!=null?', visual '+ex.visual:'')+(ex.ph!=null?', pH '+num(ex.ph):'')+' — '+esc(ex.operator||'')+'</p>'+uLockHtml(date)+'<div class="rowact2">'+uEditBtnHtml(date,'data-edit-point',ex.id)+'</div>';
  var awal=dv['pt_awal']||(last&&last.meter_akhir!=null?String(last.meter_akhir).replace('.',','):'');
  var h='<p class="hint">Operator: '+esc((ME&&ME.name)||'')+'</p>'
    +'<div class="grid2">'
    +'<div class="field"><label for="pt_awal">Meter awal, m³</label><input id="pt_awal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(awal)+'"></div>'
    +'<div class="field"><label for="pt_akhir">Meter akhir, m³ *</label><input id="pt_akhir" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.pt_akhir||'')+'"></div>';
  if(pt.key==='wwtp'){
    h+='<div class="field"><label for="pt_flow">Flowrate A, m³/day</label><input id="pt_flow" data-udraft="1" type="text" inputmode="decimal" placeholder="Kosong = selisih meter" value="'+esc(dv.pt_flow||'')+'"></div>'
      +'<div class="field"><label>Visual (1–3)</label><div class="segline" role="group" aria-label="Visual WWTP">'
      +[1,2,3].map(function(v){return '<button type="button" data-visual="'+v+'" aria-pressed="'+(String(v)===(dv.pt_visual||'2'))+'">'+v+'</button>'}).join('')
      +'</div><input id="pt_visual" type="hidden" value="'+esc(dv.pt_visual||'2')+'"></div>'
      +'<div class="field"><label for="pt_ph">pH</label><input id="pt_ph" data-udraft="1" type="text" inputmode="decimal" placeholder="Contoh: 7" value="'+esc(dv.pt_ph||'')+'"></div>'
      +'<div class="field"><label for="pt_skim">Jumlah skim, kantung</label><input id="pt_skim" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.pt_skim||'')+'"></div>'
      +'<div class="field"><label for="pt_lumpur">Jumlah lumpur, kantung</label><input id="pt_lumpur" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.pt_lumpur||'')+'"></div>'
      +'<div class="field"><label for="pt_note">Keterangan</label><input id="pt_note" data-udraft="1" type="text" maxlength="300" value="'+esc(dv.pt_note||'')+'"></div>';
  }
  h+='</div><div class="calc" id="pt_calc"></div>'
    +'<button class="btn savepoint" type="button" id="savePointBtn">Simpan '+pt.title+'</button>';
  return h;
}
async function saveUtilityPoint(pt,date,btn){
  var awal=parseID(($('pt_awal')||{}).value||''),akhir=parseID(($('pt_akhir')||{}).value||'');
  if(!isFinite(awal)||!isFinite(akhir)||akhir<awal){showMsg('uMsg','Meter awal/akhir '+pt.title+' tidak valid.','warn');return false}
  var body={date:date,point:pt.key,meter_awal:awal,meter_akhir:akhir};
  if(pt.key==='wwtp'){
    var flow=parseID(($('pt_flow')||{}).value||'');if(isFinite(flow))body.flowrate_m3_day=flow;
    body.visual=parseInt(($('pt_visual')||{}).value||'2',10);
    var ph=parseID(($('pt_ph')||{}).value||'');if(isFinite(ph))body.ph=ph;
    var skim=parseID(($('pt_skim')||{}).value||'');if(isFinite(skim))body.skim_kantung=skim;
    var lumpur=parseID(($('pt_lumpur')||{}).value||'');if(isFinite(lumpur))body.lumpur_kantung=lumpur;
    body.keterangan=(($('pt_note')||{}).value||'').trim();
  }
  var saved=null;
  await busy('upoint',btn,'Menyimpan…',async function(){saved=await api('/api/utility/point','POST',body)});
  showMsg('uMsg',pt.title+' '+tgl(date)+' tersimpan: terpakai '+num(saved.used||0)+' m³'+(saved.cost!=null?', biaya '+rp(saved.cost):'')+'.','ok');
  return true;
}

function meterFieldHtml(mid,date,dv,label){
  var ex=uExisting(mid,date),last=lastReading(mid,date),m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(ex)return '<div class="field"><label>'+label+'</label><p class="hint">Start '+num(ex.previous||0)+' → End '+num(ex.value)+' '+unitLabel(m.unit)+' · pemakaian '+num(usageDisp(m,ex))+' '+unitLabel(m.unit)+', <b>'+rp(effCost(ex))+'</b></p>'+uLockHtml(date)+'<div class="rowact2">'+uEditBtnHtml(date,'data-correct-u',ex.id)+'</div></div>';
  return '<div class="field"><label for="u_start_'+mid+'">'+label+' Start, '+unitLabel(m.unit)+'</label>'
    +'<input id="u_start_'+mid+'" type="text" inputmode="decimal" readonly value="'+esc(last?String(last.value).replace('.',','):'')+'" placeholder="Dari pembacaan sebelumnya">'
    +'<label for="u_'+mid+'">'+label+' End, '+unitLabel(m.unit)+' *</label>'
    +'<input id="u_'+mid+'" data-udraft="1" data-uinput="'+mid+'" type="text" inputmode="decimal" autocomplete="off" placeholder="Angka yang terbaca" value="'+esc(dv['u_'+mid]||'')+'">'
    +'<div class="calc" id="ucalc_'+mid+'"></div></div>';
}
function subPointFieldHtml(key,date,dv,label){
  var ex=pointExisting(key,date),last=pointLast(key,date);
  if(ex)return '<div class="field"><label>'+label+'</label><p class="hint">Start '+num(ex.meter_awal||0)+' → End '+num(ex.meter_akhir||0)+', terpakai '+num(ex.used||0)+' m³'+(ex.cost!=null?', biaya <b>'+rp(ex.cost)+'</b>':'')+'</p>'+uLockHtml(date)+'<div class="rowact2">'+uEditBtnHtml(date,'data-edit-point',ex.id)+'</div></div>';
  var awal=dv[key+'_awal']||(last&&last.meter_akhir!=null?String(last.meter_akhir).replace('.',','):'');
  return '<div class="field"><label for="'+key+'_awal">'+label+' awal</label><input id="'+key+'_awal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(awal)+'"></div>'
    +'<div class="field"><label for="'+key+'_akhir">'+label+' akhir</label><input id="'+key+'_akhir" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv[key+'_akhir']||'')+'"></div>';
}
function groupFieldsHtml(pt,date,dv){
  var h='<p class="hint">Operator: '+esc((ME&&ME.name)||'')+'</p>';
  if(pt.kind==='air'){
    h+='<h4>Meteran PDAM</h4><div class="grid2">'+meterFieldHtml(1,date,dv,'PDAM')+'</div>'
      +'<h4>Meteran Cuci Krat</h4><div class="grid2">'+subPointFieldHtml('cuci-krat',date,dv,'Cuci Krat')+'</div>'
      +'';
  }else{
    h+='<div class="grid2">'+meterFieldHtml(5,date,dv,'LWBP')+meterFieldHtml(4,date,dv,'WBP')+'</div>'
      +'<div class="grid2">'+subPointFieldHtml('kwh',date,dv,'kWh gardu')+subPointFieldHtml('kvar',date,dv,'kVar')+'</div>';
  }
  return h+'<div class="calc" id="groupCalc"></div><button class="btn savepoint" type="button" id="savePointBtn">Simpan '+pt.title+'</button>';
}
async function saveGroupPoint(pt,date,btn){
  var readings=[],subs=[];
  var mids=pt.kind==='air'?[1]:[5,4];
  for(var i=0;i<mids.length;i++){var mid=mids[i];
    if(uExisting(mid,date))continue;
    var v=parseID(($('u_'+mid)||{}).value||'');
    if(!isFinite(v)||v<0){showMsg('uMsg','Isi semua meteran '+pt.title+' dulu.','warn');return false}
    readings.push({meter_id:mid,value:v});}
  var keys=pt.kind==='air'?['cuci-krat']:['kwh','kvar'];
  for(var j=0;j<keys.length;j++){var key=keys[j];
    if(pointExisting(key,date))continue;
    var a=parseID(($(''+key+'_awal')||{}).value||''),b=parseID(($(''+key+'_akhir')||{}).value||'');
    if(pt.kind==='air'&&!isFinite(a)&&!isFinite(b))continue;
    if(!isFinite(a)||!isFinite(b)||b<a){showMsg('uMsg','Meteran '+key+' tidak valid.','warn');return false}
    subs.push({date:date,point:key,meter_awal:a,meter_akhir:b});}
  if(!readings.length&&!subs.length){showMsg('uMsg',pt.title+' sudah tercatat semua.','warn');return false}
  await busy('upoint',btn,'Menyimpan…',async function(){
    if(readings.length)await api('/api/utility/batch','POST',{date:date,time:$('utime').value,readings:readings});
    for(var k=0;k<subs.length;k++)await api('/api/utility/point','POST',subs[k]);
  });
  showMsg('uMsg',pt.title+' '+tgl(date)+' tersimpan.','ok');
  return true;
}
function renderUFields(){
  var wrap=$('uFields');if(!wrap)return;
  var date=uDate(),draft=uDraftLoad(),dv=draft.v||{};
  if(draft.gasLine)gasLine=draft.gasLine;
  var rec=$('uRecorder');if(rec)rec.textContent='';
  var list='<div class="titiklist" role="list" aria-label="Titik utility">'+UPOINTS.map(function(pt){
    var st=uPointStatus(pt,date);
    return'<button type="button" class="titik" data-upoint="'+pt.key+'" aria-expanded="'+(uOpen===pt.key)+'">'
      +chip(pt.icon,pt.cls,'lg')
      +'<span class="grow"><b>'+pt.title+'</b><span class="meta">'+esc(st.meta)+'</span></span>'
      +'<span class="'+(st.done?'pill-ok':'pill-wait')+'">'+(st.done?'Sudah':'Belum')+'</span></button>';
  }).join('')+'</div>';
  var pt=UPOINTS.filter(function(x){return x.key===uOpen})[0]||UPOINTS[0];
  var body='';
  if(pt.kind==='air'||pt.kind==='listrik'){
    body='<section class="usec '+pt.cls+'"><div class="usec-head">'+chip(pt.icon,pt.cls,'lg')+'<h3>'+pt.title+'</h3></div>'
      +groupFieldsHtml(pt,date,dv)+'</section>';
  }else if(pt.kind==='point'){
    body='<section class="usec '+pt.cls+'"><div class="usec-head">'+chip(pt.icon,pt.cls,'lg')+'<h3>'+pt.title+'</h3></div>'
      +pointFieldsHtml(pt,date,dv)+'</section>';
  }else{
    var mid=pt.mid,m=DATA.meters.filter(function(x){return x.id===mid})[0];
    var existing=uExisting(mid,date),last=lastReading(mid,date);
    var prev='',extra='';
    if(pt.key==='gas'){
      var gs=gasStartBefore(date);
      prev=existing?('Sudah tercatat: '+num(gasKgOf(existing))+' kg')
        :(gs?('Meter awal kemarin: '+num(gs.value)+' m³'):'');
      extra='<div class="field"><label>Line aktif</label><div class="segline" role="group" aria-label="Line gas">'
        +['A','B'].map(function(L){return'<button type="button" data-gasline="'+L+'" aria-pressed="'+(gasLine===L)+'">Line '+L+'</button>'}).join('')+'</div></div>'
        +'<div class="gasgrid">'
        +'<div class="field"><label for="gasAwal">Meter awal, m³</label><input id="gasAwal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.gasAwal||(gs?String(gs.value).replace('.',','):''))+'"></div>'
        +'<div class="field"><label for="gasTabung">Jumlah tabung</label><input id="gasTabung" data-udraft="1" type="text" inputmode="numeric" value="'+esc(dv.gasTabung||'10')+'"></div>'
        +'<div class="field"><label for="gasPressure">Pressure, BAR</label><input id="gasPressure" data-udraft="1" type="text" inputmode="decimal" placeholder="Contoh: 4,0" value="'+esc(dv.gasPressure||'')+'"></div>'
        +'</div>'+gasCondGridHtml('A')+gasCondGridHtml('B')
        +'<p class="hint">Paraf OP: '+esc((ME&&ME.name)||'')+'</p>'
        ;
    }else if(pt.key==='wbp'){
      var kx=pointExisting('kwh',date),kv=pointExisting('kvar',date);
      extra='<div class="gasgrid">'
        +'<div class="field"><label for="kwhAwal">KWH gardu awal</label><input id="kwhAwal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.kwhAwal||'')+'"></div>'
        +'<div class="field"><label for="kwhAkhir">KWH gardu akhir</label><input id="kwhAkhir" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.kwhAkhir||'')+'"></div>'
        +'<div class="field"><label for="kvarAwal">KVAR awal</label><input id="kvarAwal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.kvarAwal||'')+'"></div>'
        +'<div class="field"><label for="kvarAkhir">KVAR akhir</label><input id="kvarAkhir" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.kvarAkhir||'')+'"></div></div>'
        +'<p class="hint">'+(kx?' KWH tercatat '+num(kx.used||0)+'.':'')+(kv?' KVAR tercatat '+num(kv.used||0)+'.':'')+'</p>';
    }else if(mid===3){
      prev=existing?('Sudah tercatat meter '+(existing.meter_awal!=null?num(existing.meter_awal)+' → '+num(existing.meter_akhir):num(existing.value))+' Liter, pemakaian '+num(existing.usage)+' Liter.')
        :'';
      extra='<div class="gasgrid">'
        +'<div class="field"><label for="solarAwal">Meteran awal</label><input id="solarAwal" data-udraft="1" type="text" inputmode="decimal" value="'+esc(dv.solarAwal||(last&&last.meter_akhir!=null?String(last.meter_akhir).replace('.',','):''))+'"></div>'
        +'</div>';
    }else{
      prev=existing?('Sudah tercatat '+num(existing.value)+' '+unitLabel(m.unit)+'')
        :(last?('Terakhir '+tgl(last.date)+': '+num(last.value)+' '+unitLabel(m.unit)+'.'):'');
    }
    var unitLbl=pt.key==='gas'?'m³':unitLabel(m.unit);
    var label=pt.key==='gas'?'Meter akhir':(mid===3?'Meteran akhir':'Angka meter');
    body='<section class="usec '+pt.cls+'"><div class="usec-head">'+chip(pt.icon,pt.cls,'lg')+'<h3>'+pt.title+'</h3></div>'
      +'<p class="hint">'+esc(prev)+'</p>'
      +(existing?uLockHtml(date)+'<div class="rowact2">'+uEditBtnHtml(date,'data-correct-u',existing.id)+'</div>'
        :'<div class="field"><label for="u_'+mid+'">'+label+', '+unitLbl+(mid===3?'':' *')+'</label>'
        +'<input id="u_'+mid+'" data-udraft="1" data-uinput="'+mid+'" type="text" inputmode="decimal" autocomplete="off" placeholder="Angka yang terbaca" value="'+esc(dv['u_'+mid]||'')+'">'
        +'<div class="calc" id="ucalc_'+mid+'"></div></div>'+extra
        +'<button class="btn savepoint" type="button" id="savePointBtn">Simpan '+pt.title+'</button>')
      +'</section>';
  }
  wrap.innerHTML=list+body;
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-upoint]'),function(b){
    b.addEventListener('click',function(){uDraftSave();uOpen=b.getAttribute('data-upoint');hideMsg('uMsg');renderUFields();
      var inp=wrap.querySelector('.usec input');if(inp)inp.focus()})});
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-gasline]'),function(b){
    b.addEventListener('click',function(){gasLine=b.getAttribute('data-gasline');uDraftSave();renderUFields()})});
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-gascond]'),function(b){
    b.addEventListener('click',function(){var p=b.getAttribute('data-gascond').split(':'),i=+p[1];
      gasCond[p[0]][i]=gasCond[p[0]][i]==='ok'?'x':(gasCond[p[0]][i]==='x'?'-':'ok');renderUFields()})});
  bindCorrect(wrap);bindEditPoint(wrap);
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-udraft]'),function(i){
    i.addEventListener('input',function(){uDraftSave();uCalc()})});
  var sb=$('savePointBtn');if(sb)sb.addEventListener('click',savePoint);
  Array.prototype.forEach.call(wrap.querySelectorAll('[data-visual]'),function(b){b.addEventListener('click',function(){$('pt_visual').value=b.getAttribute('data-visual');Array.prototype.forEach.call(wrap.querySelectorAll('[data-visual]'),function(x){x.setAttribute('aria-pressed',String(x===b))})})});
  var dupNames=UPOINTS.filter(function(x){return uPointStatus(x,date).done}).map(function(x){return x.title});
  var dupMsg=$('uDupMsg');
  if(dupMsg){dupMsg.className='msg';dupMsg.textContent=''}
  uCalc();
  if(!canInput()){Array.prototype.forEach.call(wrap.querySelectorAll('input,button.savepoint'),function(i){i.disabled=true});
    if($('udate'))$('udate').disabled=true;if($('utime'))$('utime').disabled=true}
}
function uCalc(){
  var pt=UPOINTS.filter(function(x){return x.key===uOpen})[0];if(!pt)return;
  if(pt.kind==='air'||pt.kind==='listrik'){
    var date=uDate(),parts=[];
    (pt.kind==='air'?[1]:[5,4]).forEach(function(mid){
      var inp=$('u_'+mid),m=DATA.meters.filter(function(x){return x.id===mid})[0],last=lastReading(mid,date);
      if(!inp||!inp.value.trim()||!last)return;
      var v=parseID(inp.value);if(!isFinite(v))return;
      var usage=(v-last.value)*multOf(m);
      parts.push((mid===1?'PDAM':mid===5?'LWBP':'WBP')+' '+num(usage)+' '+unitLabel(m.unit)+', '+rp(usage*m.tariff));
    });
    (pt.kind==='air'?['cuci-krat']:['kwh','kvar']).forEach(function(key){
      var a=parseID(($(''+key+'_awal')||{}).value||''),b=parseID(($(''+key+'_akhir')||{}).value||'');
      if(isFinite(a)&&isFinite(b)&&b>=a)parts.push((key==='cuci-krat'?'Cuci Krat':key==='kwh'?'kWh':'kVar')+' terpakai '+num(b-a)+(key==='cuci-krat'?' m³, '+rp((b-a)*20000):''));
    });
    var gc=$('groupCalc');if(gc)gc.textContent=parts.join(' · ');
    return;
  }
  var mid=pt.mid,inp=$('u_'+mid),el=$('ucalc_'+mid);if(!inp||!el)return;
  if(!inp.value.trim()){el.textContent='';return}
  var v=parseID(inp.value),date=uDate();
  if(!isFinite(v)||v<0){el.textContent='Angka tidak terbaca.';return}
  if(pt.key==='gas'){
    var awal=parseID(($('gasAwal')||{}).value||'');
    if(!isFinite(awal)){el.textContent='Isi meter awal.';return}
    var delta=v-awal;
    if(delta<0){el.textContent='Meter akhir lebih kecil dari meter awal. Periksa angka di meter.';return}
    var kg=delta*GAS_F1*GAS_F2;
    el.textContent='Selisih '+num(delta)+' m³ = '+num(kg)+' kg, '+num(kg*GAS_MMBTU)+' MMBtu, '+rp(kg*GAS_PRICE);
    return;
  }
  var m=DATA.meters.filter(function(x){return x.id===mid})[0];
  if(mid===3){var sa=parseID(($('solarAwal')||{}).value||'');
    if(!isFinite(sa)){el.textContent='Isi meteran awal.';return}
    if(v<sa){el.textContent='Meteran akhir lebih kecil dari awal.';return}
    el.textContent='Terpakai '+num(v-sa)+' Liter, '+rp((v-sa)*m.tariff);return}
  var last=lastReading(mid,date);
  if(!last||last.usage_only){el.textContent='Angka awal.';return}
  var usage=(v-last.value)*multOf(m);
  el.textContent=usage<0?'Angka lebih kecil dari sebelumnya ('+num(last.value)+'). Periksa kembali.'
    :('Pemakaian '+num(usage)+' '+unitLabel(m.unit)+', '+rp(usage*m.tariff));
}
async function savePoint(){
  hideMsg('uMsg');stampUTime();
  var pt=UPOINTS.filter(function(x){return x.key===uOpen})[0],date=validDateInput('udate','uMsg');
  if(!pt||!date)return;
  var btn=$('savePointBtn');
  try{
      if(pt.kind==='air'||pt.kind==='listrik'){
        if(!await saveGroupPoint(pt,date,btn))return;
        try{localStorage.removeItem('ess_u_draft')}catch(e){}
        await loadAll();
        var nx2=UPOINTS.filter(function(x){return !uPointStatus(x,date).done})[0];
        if(nx2)uOpen=nx2.key;
        renderUFields();return;
      }
      if(pt.kind==='point'){
        if(!await saveUtilityPoint(pt,date,btn))return;
        try{localStorage.removeItem('ess_u_draft')}catch(e){}
        await loadAll();
        var nx=UPOINTS.filter(function(x){return !uPointStatus(x,date).done})[0];
        if(nx)uOpen=nx.key;
        renderUFields();return;
      }
      var mid=pt.mid,inp=$('u_'+mid),v=parseID(inp?inp.value:'');
      if(!isFinite(v)||v<0){showMsg('uMsg','Isi angka '+pt.title+' dulu.','warn');if(inp)inp.focus();return}
      var reading={meter_id:mid,value:v};
      if(mid===3){var sa2=parseID(($('solarAwal')||{}).value||'');
        if(!isFinite(sa2)||v<sa2){showMsg('uMsg','Meteran awal/akhir Solar tidak valid.','warn');return}
        reading.meter_awal=sa2;}
      if(pt.key==='gas'){
        var awal=parseID(($('gasAwal')||{}).value||'');
        var gs=gasStartBefore(date);
        if(isFinite(awal)&&(!gs||Math.abs(awal-gs.value)>0.0001))reading.meter_awal=awal;
        var tubes=parseID(($('gasTabung')||{}).value||'',true);
        var pressure=parseID(($('gasPressure')||{}).value||'');
        reading.gas_line=gasLine;
        if(isFinite(tubes))reading.gas_tabung=tubes;
        if(isFinite(pressure))reading.gas_pressure_bar=pressure;
        reading.gas_kondisi_a=gasCond.A.slice();reading.gas_kondisi_b=gasCond.B.slice();
      }
      var saved=[];
      await busy('upoint',btn,'Menyimpan…',async function(){
        var res=await api('/api/utility/batch','POST',{date:date,time:$('utime').value,readings:[reading]});
        saved=res.saved||[]});
      if(pt.key==='wbp'){
        var pairs=[['kwh','kwhAwal','kwhAkhir'],['kvar','kvarAwal','kvarAkhir']];
        for(var pi=0;pi<pairs.length;pi++){
          var pa=parseID(($(''+pairs[pi][1])||{}).value||''),pb=parseID(($(''+pairs[pi][2])||{}).value||'');
          if(isFinite(pa)&&isFinite(pb)&&pb>=pa&&!pointExisting(pairs[pi][0],date)){
            try{await api('/api/utility/point','POST',{date:date,point:pairs[pi][0],meter_awal:pa,meter_akhir:pb})}catch(e){}
          }
        }
      }
      var x=saved[0];
      showMsg('uMsg',pt.title+' '+tgl(date)+' tersimpan'+(x?': '+(mid===GAS_ID?num(gasKgOf(x))+' kg':num(x.usage*(x.multiply>0?x.multiply:1))+' '+unitLabel(x.unit))+', '+rp(effCost(x)):'')+'. Lanjut titik berikutnya.','ok');
    try{localStorage.removeItem('ess_u_draft')}catch(e){}
    await loadAll();
    var next=UPOINTS.filter(function(x){return !uPointStatus(x,date).done})[0];
    if(next)uOpen=next.key;
    renderUFields();
  }catch(e){showMsg('uMsg',humanErr(e),'err')}
}
function renderPreviewList(rows,saved){
  var el=$('uPreview');if(!el)return;el.className='preview show';
  var total=rows.reduce(function(a,x){return a+effCost(x)},0);
  el.innerHTML='<h2>'+(saved?'Tersimpan':'Pratinjau pemakaian')+'</h2><div class="hist">'
    +rows.map(function(x){
      var usage=x.meter_id===GAS_ID?((x.meter_akhir!=null?gasMeterText(x)+', ':'')+num(gasKgOf(x))+' kg, '+num(gasMmbtuOf(x))+' MMBtu'):num(x.usage*(x.multiply>0?x.multiply:1))+' '+unitLabel(x.unit);
      return'<div class="row"><div class="main"><strong>'+esc(meterLabel(x.meter_id,x.name))+'</strong><div class="meta">Pemakaian '+usage+'</div></div><div class="rowside"><div class="amt">'+rp(effCost(x))+'</div>'+statusPill(x.status)+'</div></div>'}).join('')
    +'</div><div class="total-row"><span>Total biaya</span><span>'+rp(total)+'</span></div>';
}
$('utilityForm').addEventListener('submit',function(ev){ev.preventDefault();savePoint()});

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
$('gasLineForm').addEventListener('submit',saveGasLine);if($('glPhoto'))$('glPhoto').addEventListener('change',glPhotoChanged);if($('glShareBtn'))$('glShareBtn').addEventListener('click',glShare);
Array.prototype.forEach.call(document.querySelectorAll('[data-gldir]'),function(b){b.addEventListener('click',function(){glDir=b.getAttribute('data-gldir');glDirTouched=true;renderGasLine()})});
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
  if(mat){var res=DATA.issues.filter(function(x){return x.material_id===mat.id&&(x.status==='PENDING'||x.status==='PENDING_L2')&&!x.stock_override}).reduce(function(a,x){return a+x.qty},0);
    if(qty>mat.stock-res&&overrideReason.length<10){showMsg('sMsg','Jumlah melebihi stok tersedia '+num(mat.stock-res)+' '+mat.unit+' (stok tercatat '+num(mat.stock)+', sudah dipesan '+num(res)+'). Isi alasan persetujuan khusus, atau kurangi jumlahnya.','warn');return}}
  var lmErr=validLineMachineClient($('issueLine').value,$('issueMachine').value.trim(),true);
  if(lmErr){showMsg('sMsg',lmErr,'warn');return}
  if(!$('reason').value.trim()||!$('job').value.trim()){showMsg('sMsg','Alasan pengambilan & pemakaian dan referensi pekerjaan wajib diisi.','warn');return}
  try{await busy('issue',$('issueBtn'),'Mengirim…',async function(){
      var x=await api('/api/sparepart/issue','POST',{material_id:mat.id,qty:qty,reason:$('reason').value.trim(),job_ref:$('job').value.trim(),note:$('issueNote').value.trim(),date:$('issueDate').value||today(),time:$('issueTime').value,machine:$('issueMachine').value.trim(),line:$('issueLine').value.trim(),user_party:($('issueScm')&&$('issueScm').checked?'SCM':''),override_reason:overrideReason});
      showMsg('sMsg','Permintaan #'+x.id+' '+x.material+' sebanyak '+num(x.qty)+' terkirim'+(x.amount_known?', nilai '+rp(x.amount):', nilai belum dihitung karena harga satuan belum ditetapkan')+(x.user_party==='SCM'?'. Dicatat atas nama SCM, penerima tercatat nama Anda.':'')+'. Menunggu L1 Shift Leader, lalu L2 SPV. Stok terpotong setelah L2.','ok');
      $('qty').value='';$('reason').value='';$('job').value='';$('issueNote').value='';if($('issueOverride'))$('issueOverride').value='';if($('issueScm'))$('issueScm').checked=false;saveDraft()});
    await loadAll();
  }catch(e){showMsg('sMsg',humanErr(e),'err')}});
$('reqForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('reqMsg');
  var qty=parseID($('reqQty').value);
  if($('reqName').value.trim().length<3){showMsg('reqMsg','Nama sparepart wajib diisi, minimal 3 karakter.','warn');$('reqName').focus();return}
  if(!isFinite(qty)||qty<=0){showMsg('reqMsg','Jumlah harus lebih dari 0.','warn');return}
  if(!$('reqUnit').value.trim()){showMsg('reqMsg','Satuan wajib diisi, contoh Pcs, Set, Meter.','warn');return}
  if($('reqReason').value.trim().length<5){showMsg('reqMsg','Alasan atau kebutuhan wajib diisi, minimal 5 karakter.','warn');return}
  var lmErr2=validLineMachineClient($('reqLine').value,$('reqMachine').value.trim(),false);
  if(lmErr2){showMsg('reqMsg',lmErr2,'warn');return}
  try{await busy('reqnew',$('reqBtn'),'Mengirim…',async function(){
      var q=await api('/api/sparepart/requests','POST',{name:$('reqName').value.trim(),spec:$('reqSpec').value.trim(),qty:qty,unit:$('reqUnit').value.trim(),machine:$('reqMachine').value.trim(),line:$('reqLine').value.trim(),reason:$('reqReason').value.trim(),date:$('reqDate').value||today()});
      showMsg('reqMsg','Permintaan '+q.name+' terkirim. Status: Menunggu, dikelola Admin Sparepart.','ok');
      ['reqName','reqSpec','reqQty','reqUnit','reqMachine','reqLine','reqReason'].forEach(function(id){$(id).value=''});});
    await loadAll();
  }catch(e){showMsg('reqMsg',humanErr(e),'err')}});
$('udate').addEventListener('input',function(){$('uPreview').className='preview';hideMsg('uMsg');setUrlState('utility-input',{tanggal:$('udate').value===shiftDay(today(),-1)?null:$('udate').value},true);renderUFields()});
if($('resetUBtn'))$('resetUBtn').addEventListener('click',function(){
  var filled=Array.prototype.some.call(document.querySelectorAll('[data-uinput]'),function(i){return i.value.trim()});
  if(filled&&!window.confirm('Kosongkan semua isian utility?'))return;
  Array.prototype.forEach.call(document.querySelectorAll('[data-uinput]'),function(i){i.value=''});
  $('uPreview').className='preview';hideMsg('uMsg');renderUFields()});
$('uSearch').addEventListener('input',function(){histLimit.u=6;renderHistory()});
$('sSearch').addEventListener('input',function(){histLimit.s=20;renderHistory()});
$('stockSearch').addEventListener('input',renderHistory);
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
  var gasMeter=r.meter_id===GAS_ID&&r.meter_akhir!=null;
  var unit=gasMeter?'m³':unitLabel(r.unit);
  var curVal=gasMeter?r.meter_akhir:r.value;
  var solarMeter=r.meter_id===3&&r.meter_akhir!=null;
  if(solarMeter)curVal=r.meter_akhir;
  openDialog({title:(uLocked(r.date)?'Edit data terkunci (Administrator)':'Edit utility'),okLabel:'Simpan edit',
    sub:meterLabel(r.meter_id,r.name)+', '+tgl(r.date)+', '+(gasMeter?'meter akhir sekarang ':(r.meter_id===GAS_ID?'pemakaian sekarang ':'angka sekarang '))+num(curVal)+' '+unit+'. '+(gasMeter?'kg hari ini dan hari berikutnya dihitung ulang dari selisih meter. ':'')+'Koreksi tercatat di catatan perubahan.',
    fields:(solarMeter?'<div class="field"><label for="dlgAwal">Meteran awal</label><input id="dlgAwal" type="text" inputmode="decimal" value="'+esc(String(r.meter_awal||0).replace('.',','))+'"></div>':'')
      +(gasMeter?'<div class="field"><label for="dlgAwal">Meter awal, m³</label><input id="dlgAwal" type="text" inputmode="decimal" value="'+esc(String(r.meter_awal||0).replace('.',','))+'"></div>'
        +'<div class="grid2"><div class="field"><label for="dlgLine">Line</label><input id="dlgLine" type="text" maxlength="1" value="'+esc(r.gas_line||'A')+'"></div>'
        +'<div class="field"><label for="dlgTabung">Tabung</label><input id="dlgTabung" type="text" inputmode="numeric" value="'+esc(r.gas_tabung||10)+'"></div>'
        +'<div class="field"><label for="dlgPressure">Pressure, BAR</label><input id="dlgPressure" type="text" inputmode="decimal" value="'+esc(r.gas_pressure_bar==null?'':String(r.gas_pressure_bar).replace('.',','))+'"></div></div>':'')
      +'<div class="field"><label for="dlgVal">'+(gasMeter?'Meter akhir yang benar':(solarMeter?'Meteran akhir':(r.meter_id===GAS_ID?'Pemakaian yang benar':'Angka meter End yang benar')))+' ('+esc(unit)+')</label>'
      +'<input id="dlgVal" type="text" inputmode="decimal" value="'+esc(String(curVal).replace('.',','))+'"></div>'
      +'<div class="field"><label for="dlgReason">Alasan edit (wajib, tercatat audit)</label>'
      +'<textarea id="dlgReason" maxlength="300" placeholder="Alasan edit"></textarea></div>',
    onSubmit:async function(){
      var v=parseID($('dlgVal').value),reason=$('dlgReason').value.trim();
      if(!isFinite(v)||v<0)throw new Error('Angka yang benar wajib diisi dengan angka yang wajar.');
      if(reason.length<5)throw new Error('Alasan koreksi wajib diisi, minimal 5 karakter.');
      var payload={value:v,reason:reason};
      var awalEl=$('dlgAwal');if(awalEl)payload.meter_awal=parseID(awalEl.value);
      if(gasMeter){payload.gas_line=($('dlgLine').value||'A').toUpperCase();payload.gas_tabung=parseID($('dlgTabung').value,true);
        var pr=parseID($('dlgPressure').value);if(isFinite(pr))payload.gas_pressure_bar=pr;
        payload.gas_kondisi_a=r.gas_kondisi_a||gasCond.A;payload.gas_kondisi_b=r.gas_kondisi_b||gasCond.B;}
      try{await api('/api/utility/'+id+'/correct','POST',payload)}
      catch(e){throw new Error(featureMissing(e,'Koreksi angka meter'))}
      closeDialog();await loadAll();
      showMsg('uMsg','Koreksi '+meterLabel(r.meter_id,r.name)+' tanggal '+tgl(r.date)+' tersimpan.','ok');
    }});
}
function bindEditPoint(root){
  if(!root)return;
  Array.prototype.forEach.call(root.querySelectorAll('[data-edit-point]'),function(b){
    b.addEventListener('click',function(){editPoint(+b.getAttribute('data-edit-point'))})});
}
function editPoint(id){
  var r=(DATA.points||[]).filter(function(x){return x.id===id})[0];if(!r)return;
  var isW=r.point==='wwtp';
  openDialog({title:(uLocked(r.date)?'Edit data terkunci (Administrator)':'Edit '+(isW?'WWTP':r.point)),okLabel:'Simpan edit',
    sub:tgl(r.date)+', operator '+esc(r.operator||'')+'. Edit tercatat audit.',
    fields:'<div class="grid2"><div class="field"><label for="dlgAwal">Meter awal, m³</label><input id="dlgAwal" type="text" inputmode="decimal" value="'+esc(String(r.meter_awal||0).replace('.',','))+'"></div>'
      +'<div class="field"><label for="dlgAkhir">Meter akhir, m³</label><input id="dlgAkhir" type="text" inputmode="decimal" value="'+esc(String(r.meter_akhir||0).replace('.',','))+'"></div>'
      +(isW?'<div class="field"><label for="dlgFlow">Flowrate A, m³/day</label><input id="dlgFlow" type="text" inputmode="decimal" value="'+esc(r.flowrate_m3_day==null?'':String(r.flowrate_m3_day).replace('.',','))+'"></div>'
        +'<div class="field"><label for="dlgVisual">Visual (1–3)</label><input id="dlgVisual" type="text" inputmode="numeric" value="'+esc(r.visual||2)+'"></div>'
        +'<div class="field"><label for="dlgPh">pH</label><input id="dlgPh" type="text" inputmode="decimal" value="'+esc(r.ph==null?'':String(r.ph).replace('.',','))+'"></div>'
        +'<div class="field"><label for="dlgSkim">Skim, kantung</label><input id="dlgSkim" type="text" inputmode="decimal" value="'+esc(r.skim_kantung==null?'':String(r.skim_kantung).replace('.',','))+'"></div>'
        +'<div class="field"><label for="dlgLumpur">Lumpur, kantung</label><input id="dlgLumpur" type="text" inputmode="decimal" value="'+esc(r.lumpur_kantung==null?'':String(r.lumpur_kantung).replace('.',','))+'"></div>'
        +'<div class="field"><label for="dlgNote">Keterangan</label><input id="dlgNote" type="text" maxlength="300" value="'+esc(r.keterangan||'')+'"></div>':'')
      +'</div><div class="field"><label for="dlgReason">Alasan edit (wajib, tercatat audit)</label><textarea id="dlgReason" maxlength="300"></textarea></div>',
    onSubmit:async function(){
      var a=parseID($('dlgAwal').value),b=parseID($('dlgAkhir').value),reason=$('dlgReason').value.trim();
      if(!isFinite(a)||!isFinite(b)||b<a)throw new Error('Meter awal/akhir tidak valid.');
      if(reason.length<5)throw new Error('Alasan edit wajib diisi, minimal 5 karakter.');
      var body={id:r.id,date:r.date,point:r.point,meter_awal:a,meter_akhir:b,reason:reason};
      if(isW){var f=parseID($('dlgFlow').value);if(isFinite(f))body.flowrate_m3_day=f;
        body.visual=parseInt($('dlgVisual').value||'2',10);
        var ph=parseID($('dlgPh').value);if(isFinite(ph))body.ph=ph;
        var sk=parseID($('dlgSkim').value);if(isFinite(sk))body.skim_kantung=sk;
        var lu=parseID($('dlgLumpur').value);if(isFinite(lu))body.lumpur_kantung=lu;
        body.keterangan=$('dlgNote').value.trim();}
      await api('/api/utility/point','POST',body);
      closeDialog();await loadAll();renderUFields();
      showMsg('uMsg','Edit tersimpan dan tercatat audit.','ok');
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
function canCalManage(){return ME&&(isAdmin()||ME.role==='spv'||ME.role==='shiftleader')}
function renderCalibration(){
  var j=DATA.cal;if(!j)return;
  var schedAll=(j.schedule||[]).filter(function(x){return !x.tool_inactive});
  var tools=j.tools||[],sum=j.summary||{};
  var q=($('calSearch')?$('calSearch').value:'').toLowerCase();
  var picF=$('calPicFilter')?$('calPicFilter').value:'';
  sumTiles($('calSum'),[['Jadwal bulan ini',num(sum.bulan_ini||0),''],
    ['Lewat jadwal',num(sum.terlambat||0),sum.terlambat?'perlu realisasi':''],
    ['Selesai',num(sum.selesai||0),'dari '+num(schedAll.length)+' jadwal'],
    ['Realisasi',sum.realisasi_pct==null?'—':num(sum.realisasi_pct)+'%',sum.pass!=null?('PASS '+num(sum.pass)+' · NOT PASS '+num(sum.not_pass||0)):'']]);
  $('calAddSched').hidden=!canCalManage();$('calAddTool').hidden=!canCalManage();
  $('calSub').textContent=schedAll.length?('Master alat tampil '+tools.length+' dari 154 alat ORS; sisanya menunggu ekspor lengkap.'):'Belum ada jadwal. Tambah jadwal atau impor dari menu Impor data.';
  $('calToolsSub').textContent=tools.length+' alat tampil dari 154 alat ORS.';
  var sched=schedAll.filter(function(x){
    if(picF&&(x.pic||'')!==picF)return false;
    if(q&&((x.code+' '+x.name+' '+(x.location||'')).toLowerCase().indexOf(q)<0))return false;
    return calFilter==='semua'
      ||(calFilter==='terlambat'&&x.computed_status==='TERLAMBAT')
      ||(calFilter==='jatuh-tempo'&&x.computed_status==='JATUH_TEMPO')
      ||(calFilter==='selesai'&&x.computed_status==='SELESAI')});
  $('calSched').innerHTML=sched.length?sched.map(function(x){
    var pill=x.computed_status==='TERLAMBAT'?'<span class="pill bad">Lewat jadwal'+(x.days_overdue?' · '+x.days_overdue+' hari':'')+'</span>'
      :x.computed_status==='JATUH_TEMPO'?'<span class="pill warn">Jatuh tempo '+tgl(x.due_date)+'</span>'
      :x.computed_status==='SELESAI'?'<span class="pill ok">Selesai'+(x.result?' · '+esc(x.result):'')+'</span>'
      :'<span class="pill wait">Terjadwal</span>';
    var meta=['Periode '+periodeLabel(x.period),'jatuh tempo '+tgl(x.due_date)];
    if(x.location)meta.push(namaTampil(x.location));
    if(x.pic)meta.push('PIC '+x.pic);
    if(x.interval_months)meta.push('interval '+x.interval_months+' bulan');
    if(x.realized_date)meta.push('realisasi '+tgl(x.realized_date));
    if(x.certificate_no)meta.push('sertifikat '+x.certificate_no);
    if(x.next_due_date)meta.push('berikutnya '+tgl(x.next_due_date));
    if(x.remarks)meta.push(x.remarks);
    var act=(canCalManage()&&x.computed_status!=='SELESAI')
      ?'<button class="btn secondary small" type="button" data-cal-real="'+x.id+'">Realisasi</button> <button class="btn secondary small" type="button" data-cal-move="'+x.id+'">Geser</button>':'';
    return'<div class="row"><div class="main"><strong>'+esc(x.code)+', '+esc(namaTampil(x.name))+'</strong><div class="meta">'+esc(meta.join(' · '))+'</div></div><div class="rowside">'+pill+' '+act+'</div></div>'}).join('')
    :'<div class="emptybox" role="status"><b>Tidak ada jadwal pada saringan ini.</b><br><button class="btn secondary small" type="button" data-cal-semua>Lihat semua</button></div>';
  Array.prototype.forEach.call($('calSched').querySelectorAll('[data-cal-semua]'),function(b){
    b.addEventListener('click',function(){calFilter='semua';renderCalibration()})});
  Array.prototype.forEach.call($('calSched').querySelectorAll('[data-cal-real]'),function(b){
    b.addEventListener('click',function(){calRealForm(+b.getAttribute('data-cal-real'))})});
  Array.prototype.forEach.call($('calSched').querySelectorAll('[data-cal-move]'),function(b){
    b.addEventListener('click',function(){calMoveForm(+b.getAttribute('data-cal-move'))})});
  var tlist=tools.filter(function(x){return !q||((x.code+' '+x.name+' '+(x.location||'')).toLowerCase().indexOf(q)>=0)});
  $('calTools').innerHTML=tlist.length?tlist.map(function(x){
    var meta=[x.location,x.parameter,x.brand,x.serial,x.category,x.status,x.pic,x.interval_months?('interval '+x.interval_months+' bulan'):''].filter(Boolean)
      .map(function(v){return namaTampil(v)}).join(', ');
    return'<div class="row"><div class="main"><strong>'+esc(x.code)+', '+esc(namaTampil(x.name))+'</strong><div class="meta">'+esc(meta)+'</div></div><div class="rowside">'
      +(x.inactive?'<span class="pill bad">Tidak aktif</span>':'')
      +(canCalManage()?' <button class="btn secondary small" type="button" data-cal-tool="'+x.id+'">Ubah</button>':'')+'</div></div>'}).join('')
    :'<p class="empty">Tidak ada alat pada pencarian ini.</p>';
  Array.prototype.forEach.call($('calTools').querySelectorAll('[data-cal-tool]'),function(b){
    b.addEventListener('click',function(){calToolForm(+b.getAttribute('data-cal-tool'))})});
}
function calFind(id){return ((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return x.id===id})[0]}
function calField(id,label,inner){return'<div class="field"><label for="'+id+'">'+label+'</label>'+inner+'</div>'}
function calRealForm(id){
  var x=calFind(id);if(!x)return;
  $('calForm').innerHTML='<form id="calRealF" class="card" novalidate><h2>Realisasi '+esc(x.code)+'</h2><p class="sub">'+esc(namaTampil(x.name))+' · jatuh tempo '+tgl(x.due_date)+'</p><div class="grid2">'
    +calField('crDate','Tanggal realisasi','<input id="crDate" type="date" required value="'+today()+'">')
    +calField('crPic','PIC','<select id="crPic"><option>Internal</option><option>Eksternal</option><option>TERA</option></select>')
    +calField('crResult','Hasil','<select id="crResult"><option>PASS</option><option>NOT PASS</option></select>')
    +calField('crInterval','Interval berikutnya (bulan)','<input id="crInterval" type="number" min="0" max="120" value="'+(x.interval_months||'')+'" placeholder="Contoh: 12">')
    +calField('crCert','Nomor sertifikat','<input id="crCert" type="text" placeholder="Wajib untuk Eksternal/TERA">')
    +calField('crReport','Nomor laporan','<input id="crReport" type="text">')
    +calField('crVendor','Vendor','<input id="crVendor" type="text">')
    +calField('crCost','Biaya (Rp)','<input id="crCost" type="number" min="0" step="any">')
    +calField('crRemarks','Catatan','<input id="crRemarks" type="text">')
    +'</div><button class="btn" type="submit" id="crBtn">Simpan realisasi</button> <button class="btn secondary" type="button" id="crCancel">Batal</button></form>';
  if(x.pic)$('crPic').value=x.pic;
  $('crCancel').addEventListener('click',function(){$('calForm').innerHTML=''});
  $('calRealF').addEventListener('submit',async function(ev){ev.preventDefault();
    try{var j=await busy('calreal',$('crBtn'),'Menyimpan…',function(){return api('/api/calibration/'+id+'/realize','POST',{
      realized_date:$('crDate').value,pic:$('crPic').value,result:$('crResult').value,
      interval_months:+$('crInterval').value||0,certificate_no:$('crCert').value.trim(),
      report_no:$('crReport').value.trim(),vendor:$('crVendor').value.trim(),
      cost:$('crCost').value===''?null:+$('crCost').value,remarks:$('crRemarks').value.trim()})});
      $('calForm').innerHTML='';await loadCalibration();
      showMsg('calMsg','Realisasi '+x.code+' tersimpan.'+(j.next_due_date?' Jadwal berikutnya '+tgl(j.next_due_date)+'.':''),'ok');
    }catch(e){showMsg('calMsg',humanErr(e),'err')}});
  $('crDate').focus();
}
function calMoveForm(id){
  var x=calFind(id);if(!x)return;
  $('calForm').innerHTML='<form id="calMoveF" class="card" novalidate><h2>Geser jadwal '+esc(x.code)+'</h2><div class="grid2">'
    +calField('cmDue','Jatuh tempo baru','<input id="cmDue" type="date" required value="'+esc(x.due_date||'')+'">')
    +calField('cmReason','Alasan','<input id="cmReason" type="text" required placeholder="Alasan penggeseran">')
    +'</div><button class="btn" type="submit" id="cmBtn">Simpan geser</button> <button class="btn secondary" type="button" id="cmCancel">Batal</button></form>';
  $('cmCancel').addEventListener('click',function(){$('calForm').innerHTML=''});
  $('calMoveF').addEventListener('submit',async function(ev){ev.preventDefault();
    try{await busy('calmove',$('cmBtn'),'Menyimpan…',function(){return api('/api/calibration/'+id+'/move','POST',{due_date:$('cmDue').value,reason:$('cmReason').value.trim()})});
      $('calForm').innerHTML='';await loadCalibration();showMsg('calMsg','Jadwal '+x.code+' digeser.','ok');
    }catch(e){showMsg('calMsg',humanErr(e),'err')}});
}
function calSchedForm(){
  $('calForm').innerHTML='<form id="calSchedF" class="card" novalidate><h2>Tambah jadwal</h2><div class="grid2">'
    +calField('csCode','Kode alat','<input id="csCode" type="text" required>')+calField('csName','Nama alat','<input id="csName" type="text" required>')
    +calField('csDue','Jatuh tempo','<input id="csDue" type="date" required>')+calField('csLoc','Lokasi','<input id="csLoc" type="text">')
    +calField('csPic','PIC','<select id="csPic"><option>Internal</option><option>Eksternal</option><option>TERA</option></select>')
    +calField('csInterval','Interval (bulan)','<input id="csInterval" type="number" min="0" max="120" placeholder="Contoh: 12">')
    +'</div><button class="btn" type="submit" id="csBtn">Simpan jadwal</button> <button class="btn secondary" type="button" id="csCancel">Batal</button></form>';
  $('csCancel').addEventListener('click',function(){$('calForm').innerHTML=''});
  $('calSchedF').addEventListener('submit',async function(ev){ev.preventDefault();
    try{await busy('calsched',$('csBtn'),'Menyimpan…',function(){return api('/api/calibration/schedule','POST',{
      code:$('csCode').value.trim(),name:$('csName').value.trim(),due_date:$('csDue').value,location:$('csLoc').value.trim(),
      pic:$('csPic').value,interval_months:+$('csInterval').value||0})});
      $('calForm').innerHTML='';await loadCalibration();showMsg('calMsg','Jadwal tersimpan.','ok');
    }catch(e){showMsg('calMsg',humanErr(e),'err')}});
}
function calToolForm(id){
  var x=id?((DATA.cal&&DATA.cal.tools)||[]).filter(function(t){return t.id===id})[0]:null;
  x=x||{};
  $('calForm').innerHTML='<form id="calToolF" class="card" novalidate><h2>'+(id?'Ubah alat':'Tambah alat')+'</h2><div class="grid2">'
    +calField('ctCode','Kode','<input id="ctCode" type="text" required value="'+esc(x.code||'')+'">')
    +calField('ctName','Nama','<input id="ctName" type="text" required value="'+esc(x.name||'')+'">')
    +calField('ctLoc','Lokasi','<input id="ctLoc" type="text" value="'+esc(x.location||'')+'">')
    +calField('ctSerial','Nomor seri','<input id="ctSerial" type="text" value="'+esc(x.serial||'')+'">')
    +calField('ctBrand','Merek','<input id="ctBrand" type="text" value="'+esc(x.brand||'')+'">')
    +calField('ctStatus','Status','<select id="ctStatus"><option>Active</option><option>Inactive</option><option>Rusak</option><option>Hilang</option><option>Mutasi</option><option>Not Calib</option><option>Baru</option></select>')
    +calField('ctPic','PIC','<select id="ctPic"><option>Internal</option><option>Eksternal</option><option>TERA</option></select>')
    +calField('ctInterval','Interval (bulan)','<input id="ctInterval" type="number" min="0" max="120" value="'+(x.interval_months||'')+'">')
    +'</div><button class="btn" type="submit" id="ctBtn">Simpan alat</button> <button class="btn secondary" type="button" id="ctCancel">Batal</button></form>';
  if(x.status)$('ctStatus').value=x.status;if(x.pic)$('ctPic').value=x.pic;
  $('ctCancel').addEventListener('click',function(){$('calForm').innerHTML=''});
  $('calToolF').addEventListener('submit',async function(ev){ev.preventDefault();
    try{await busy('caltool',$('ctBtn'),'Menyimpan…',function(){return api('/api/calibration/tools','POST',{
      code:$('ctCode').value.trim(),name:$('ctName').value.trim(),location:$('ctLoc').value.trim(),serial:$('ctSerial').value.trim(),
      brand:$('ctBrand').value.trim(),status:$('ctStatus').value,pic:$('ctPic').value,interval_months:+$('ctInterval').value||0})});
      $('calForm').innerHTML='';await loadCalibration();showMsg('calMsg','Alat tersimpan.','ok');
    }catch(e){showMsg('calMsg',humanErr(e),'err')}});
}
$('calReload').addEventListener('click',loadCalibration);
if($('calSearch'))$('calSearch').addEventListener('input',renderCalibration);
if($('calPicFilter'))$('calPicFilter').addEventListener('change',renderCalibration);
if($('calAddSched'))$('calAddSched').addEventListener('click',calSchedForm);
if($('calAddTool'))$('calAddTool').addEventListener('click',function(){calToolForm(0)});
if($('calExport'))$('calExport').addEventListener('click',function(){window.location='/api/calibration/export.csv'});
/* --- Pengaturan: /api/config, angka awal, Faktor 2 gas, tarif. --- */
function fmtInput(v){return v==null||v===''?'':String(v).replace('.',',')}
function initialStateText(){
  var mid=+$('setMeter').value;
  var m=(DATA.settings&&DATA.settings.meters?DATA.settings.meters:DATA.meters).filter(function(x){return x.id===mid})[0];
  if(!m){$('initialState').textContent='';return}
  $('initialState').textContent=m.initial==null
    ?'Angka awal '+meterLabel(m.id,m.name)+' belum ditetapkan.'
    :'Angka awal saat ini '+num(m.initial)+' '+(m.id===GAS_ID?'m³':unitLabel(m.unit))+'.';
  $('setInitial').value=fmtInput(m.initial);
}
async function loadSettings(fill){
  try{DATA.settings=await api('/api/config');applySettings();hideMsg('setMsg')}
  catch(e){if(fill)showMsg('setMsg',featureMissing(e,'Pengaturan'),'err');return}
  var allMeters=(DATA.settings&&DATA.settings.meters)||DATA.meters;
  var meters=allMeters.filter(function(m){return m.id===1||m.id===2||m.id===4||m.id===5});
  var keep=$('setMeter').value;
  $('setMeter').innerHTML=meters.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
  if(keep&&meters.some(function(m){return String(m.id)===keep}))$('setMeter').value=keep;
  initialStateText();
  var keepT=$('tariffMeter')?$('tariffMeter').value:'';
  if($('tariffMeter')){$('tariffMeter').innerHTML=allMeters.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
    if(keepT&&allMeters.some(function(m){return String(m.id)===keepT}))$('tariffMeter').value=keepT;
    tariffStateText()}
  var gf=(DATA.settings&&DATA.settings.gas)||null;
  if($('gasFactorState'))$('gasFactorState').textContent='Faktor 1 tetap '+numF(gf?gf.factor1:GAS_F1)+'. Faktor 2 saat ini '+numF(gf?gf.factor2:GAS_F2)
    +(gf&&gf.factor2_effective_from?(', berlaku sejak '+tgl(gf.factor2_effective_from)):'')+'.';
  if($('gasFactor2')&&document.activeElement!==$('gasFactor2'))$('gasFactor2').value=fmtInput(gf?gf.factor2:GAS_F2);
  if($('gasFactorDate')&&!$('gasFactorDate').value)$('gasFactorDate').value=today();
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
    +(m.tariff_effective_from?(', berlaku sejak '+tgl(m.tariff_effective_from)):'')+'.';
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
if($('gasFactorForm'))$('gasFactorForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('gasFactorMsg');
  var v=parseID($('gasFactor2').value),reason=$('gasFactorReason').value.trim(),eff=$('gasFactorDate').value||today();
  if(!isFinite(v)||v<=0||v>20){showMsg('gasFactorMsg','Faktor 2 harus lebih dari 0 dan wajar (maks 20), contoh 5,462.','warn');return}
  if(reason.length<5){showMsg('gasFactorMsg','Alasan/sumber Faktor 2 wajib diisi, minimal 5 karakter.','warn');return}
  if(!window.confirm('Simpan Faktor 2 gas '+numF(v)+' berlaku untuk tanggal pembacaan mulai '+tgl(eff)+'? Pembacaan yang sudah tercatat tidak dihitung ulang.\nAlasan: '+reason))return;
  try{await busy('gasfactor',$('gasFactorBtn'),'Menyimpan…',async function(){
      await api('/api/config/gas-factor2','PUT',{factor2:v,effective_from:eff,reason:reason})});
    $('gasFactorReason').value='';await loadSettings(true);await loadAll();
    showMsg('gasFactorMsg','Faktor 2 gas tersimpan.','ok');
  }catch(e){showMsg('gasFactorMsg',humanErr(e),'err')}});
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
    buat_issue:'Pengambilan & pemakaian dibuat',setujui_good_issue:'Pengambilan & pemakaian disetujui',
    setujui_good_issue_khusus:'Pengambilan & pemakaian disetujui khusus (stok tidak cukup)',tolak_good_issue:'Pengambilan & pemakaian ditolak',
    stock_in:'Barang masuk dicatat',penyesuaian_stok:'Stok disesuaikan (opname)',
    penetapan_stok_awal:'Stok awal/harga satuan ditetapkan',
    import_utility:'Impor Utility',import_poc:'Impor POC',import_materials:'Impor Material',
    'import_utility-usage':'Impor Pemakaian Solar dan Riwayat Gas Lama',import_issues:'Impor Riwayat Pengambilan & Pemakaian',
    import_tools:'Impor Alat Kalibrasi',import_calibration:'Impor Jadwal Kalibrasi',
    set_initial_meter:'Angka awal meter diatur',atur_faktor2_gas:'Faktor 2 gas diatur',backfill_meter_gas:'Meter awal-akhir gas dilengkapi',atur_anggaran_sparepart:'Anggaran sparepart diatur',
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
  var kind={user:'Pengguna',reading:'Pembacaan',poc:'POC',issue:'Pengambilan & pemakaian'}[m[1]];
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
    if(src.factor2!=null)parts.push('Faktor 2 '+numF(src.factor2));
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
  utility:'date;nama_meter;value;previous\r\n2026-12-01;Air PDAM;20885,33;20737,33\r\n2026-12-12;Gas LPG;51617,68;51596,95\r\n',
  poc:'date;pcs;weight\r\n2026-12-01;100676;0,45\r\n',
  materials:'code;name;unit;stock;last_price;reason\r\nCONTOH-001;Nama material contoh (ganti/hapus baris ini);Pcs;0;0;Stok awal hasil opname gudang\r\n',
  'utility-usage':'date;nama_meter;usage;unit\r\n2026-12-13;Solar;22,05;Liter\r\n',
  issues:'date;code;name;qty;unit;price;amount;approved_by\r\n2026-12-01;CONTOH-001;Contoh;1;PCS;1000;1000;Nama penyetuju\r\n',
  tools:'code;name;location;parameter;brand;range;resolution;active\r\nAUP-14001;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\n',
  calibration:'period;code;name;location;status\r\n2026-12;AUP-14049;Timer OHP WB;Produksi;Terjadwal\r\n'};
var IMP_HEADERS={utility:['date','value'],poc:['date','pcs'],materials:['code','name','unit'], 'utility-usage':['date','usage'],issues:['date','code','qty'],tools:['code','name'],calibration:['period','code','name']};
var IMP_LABEL={utility:'Utility',poc:'POC',materials:'Material','utility-usage':'Pemakaian Solar dan Riwayat Gas Lama',issues:'Riwayat pengambilan & pemakaian',tools:'Alat kalibrasi',calibration:'Jadwal kalibrasi'};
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
/* Export Laporan pola ORS: tabel yang sedang tampil */
if($('lapExpXlsx'))$('lapExpXlsx').addEventListener('click',function(){lapExport('xlsx',this)});
if($('lapExpPdf'))$('lapExpPdf').addEventListener('click',function(){lapExport('pdf',this)});
if($('lapPrint'))$('lapPrint').addEventListener('click',function(){setPrintMeta();window.print()});
function egDateLabel(d){var p=String(d||'').split('-');if(p.length!==3)return d;return (+p[2])+' '+BULAN_PANJANG[+p[1]-1]+' '+p[0]}
if($('lapExpEG001'))$('lapExpEG001').addEventListener('click',async function(){
  var btn=this;hideMsg('lapMsg');
  var tglEg=($('lapEgDate')&&$('lapEgDate').value)||LAP.egDate||'';
  if(!tglEg){showMsg('lapMsg','Pilih tanggal form dulu.','warn');return}
  LAP.egDate=tglEg;
  try{await busy('lapeg001',btn,'Menyiapkan…',async function(){
    var r=await fetch('/api/export/eg001?date='+encodeURIComponent(tglEg),
      {headers:{'Authorization':'Bearer '+T}});
    if(r.status===401)sessionExpired();
    if(!r.ok){var j=null;try{j=await r.json()}catch(e){}
      throw new Error((j&&j.error)||'Form EG-001 belum bisa dibuat. Coba lagi; bila tetap gagal, catat jam kejadian dan laporkan.')}
    var n=parseInt(r.headers.get('X-Form-EG001-Transaksi')||'',10);
    if(!isFinite(n))n=DATA.issues.filter(function(x){return x.status==='APPROVED'&&x.date===tglEg}).length;
    var blob=await r.blob(),a=document.createElement('a');
    a.href=URL.createObjectURL(blob);a.download='FORM_EG-001_'+tglEg+'.xlsx';
    document.body.appendChild(a);a.click();a.remove();
    setTimeout(function(){URL.revokeObjectURL(a.href)},4000);
    if(n===0)showMsg('lapMsg','Belum ada pengambilan & pemakaian disetujui pada '+egDateLabel(tglEg)+'. Form tetap bisa diunduh kosong, atau pilih tanggal lain.','warn');
    else showMsg('lapMsg','Form EG-001 '+egDateLabel(tglEg)+' terunduh. Isinya '+n+' transaksi disetujui pada tanggal itu.','ok');
  })}catch(e){showMsg('lapMsg',humanErr(e),'err')}});
window.addEventListener('beforeprint',setPrintMeta);
Array.prototype.forEach.call(document.querySelectorAll('#lapKel button'),function(b){
  b.addEventListener('click',function(){LAP.kel=b.getAttribute('data-kel');LAP.per=LAP_PER[LAP.kel][0][0];LAP.sortK='';renderRoleHome()})});

enhanceDateTime();
['pdate','siDate','issueDate','reqDate'].forEach(function(id){if($(id)){$(id).value=today();$(id).max=today()}});
if($('udate')){$('udate').value=shiftDay(today(),-1);$('udate').max=today()}
if($('issueTime'))$('issueTime').value=witaParts().time;
stampUTime();
restoreDraft();pocValidate();buildNav();
if(T&&ME){ME.must_change=false;
  {setLoggedIn(true);if(window.__essSplash)window.__essSplash();go((location.hash||'#beranda').slice(1),false);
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
    stockFilter=b.getAttribute('data-sf');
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
if($('pdate'))$('pdate').addEventListener('change',function(){
  setUrlState('poc',{tanggal:$('pdate').value===today()?null:$('pdate').value},true)});
var popKind='',popTrigger=null;
function syncPopExpanded(){
  var np=$('navProfile');if(np)np.classList.toggle('active',popKind==='profile'&&!$('popPanel').hidden);
  [['bellBtn','bell'],['searchBtn','search'],['navProfile','profile'],['sideProfile','profile']].forEach(function(pair){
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
  p.className='pop'+(kind==='profile'?' pop-profile':'');p.innerHTML=html;p.hidden=false;syncPopExpanded();
  if(kind!=='search'){
    var first=p.querySelector('button,input,select');
    if(first)setTimeout(function(){first.focus()},30);
  }
  return true;
}
document.addEventListener('click',function(ev){
  var p=$('popPanel');
  if(!p.hidden&&!p.contains(ev.target)&&!$('searchBtn').contains(ev.target)&&!$('bellBtn').contains(ev.target)&&!($('navProfile')&&$('navProfile').contains(ev.target))&&!($('sideProfile')&&$('sideProfile').contains(ev.target))){closePop()}});
document.addEventListener('keydown',function(ev){if(ev.key==='Escape'&&!$('popPanel').hidden)closePop(true)});
$('bellBtn').addEventListener('click',function(){
  var q=attentionQueue();
  if(!openPop('<h2>Perlu perhatian</h2>'
    +(q.total?'<p class="sub">'+q.total+' item menunggu tindakan</p>':'')
    +(q.groups.length?q.groups.map(alertRowHtml).join('')
    :'<p class="empty">Semua tercatat. Tidak ada yang menunggu tindakan.</p>')
    +'<button type="button" class="link" data-popgo="peringatan">Lihat semua perhatian'+ICON2.chevR+'</button>','bell',$('bellBtn')))return;
  Array.prototype.forEach.call($('popPanel').querySelectorAll('[data-go],[data-popgo]'),function(b){
    b.addEventListener('click',function(){closePop();go(b.getAttribute('data-go')||b.getAttribute('data-popgo'))})});
});$('searchBtn').addEventListener('click',function(){
  if(!openPop('<h2>Pencarian</h2><div class="searchbox"><input id="globalSearch" type="search" placeholder="Material atau modul" aria-label="Pencarian"></div><div id="searchOut" class="mt8" aria-live="polite"><p class="empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</p></div>','search',$('searchBtn')))return;
  var inp=$('globalSearch');inp.focus();
  inp.addEventListener('input',function(){
    var q=inp.value.trim(),out=$('searchOut');
    if(normCari(q).length<2){out.innerHTML='<p class="empty">Ketik minimal 2 huruf. Contoh: kode material atau nama modul.</p>';return}
    var alias={'good issue':'Pengambilan & Pemakaian','thermometer':'Termometer','import':'Impor data'};
    var qAlias=alias[q.toLowerCase()]||'';
    var mods=[];
    MODULE_GROUPS.forEach(function(g){g[1].forEach(function(m){
      if(m[2]===2&&!isAdmin())return;
      if(m[2]===3&&!isSparepart())return;
      if(cocokCari(m[1]+' '+g[0],q)||(qAlias&&m[1]===qAlias))mods.push(m)})});
    var matsAll=DATA.materials.filter(function(m){
      return cocokCari(m.code+' '+m.name+' '+namaTampil(m.name),q)});
    matsAll.sort(function(a,b){return skorCari(a.code,a.name,q)-skorCari(b.code,b.name,q)
      ||namaTampil(a.name).localeCompare(namaTampil(b.name))});
    var mats=matsAll.slice(0,8);
    var total=mods.length+matsAll.length;
    out.innerHTML=(total?'<p class="meta" role="status">'+total+' hasil untuk \''+esc(q.slice(0,40))+'\'</p>':'')
      +(mods.map(function(m){return'<button type="button" class="alertrow" data-popgo="'+m[0]+'">'+chip(MOD_ICON[m[0]],'cat-netral','md')+'<span class="grow"><b>'+esc(m[1])+'</b><span class="meta">Modul</span></span><span class="chev">'+ICON2.chevR+'</span></button>'}).join('')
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
  if(typeof renderBeranda==='function'&&ME){renderBeranda();renderMonitoringAll();renderRoleHome()}
}
var _rzT=null;window.addEventListener('resize',function(){clearTimeout(_rzT);_rzT=setTimeout(function(){if(ME){renderMonitoringAll();renderRoleHome()}},200)});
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

/* Notifikasi Web Push per perangkat. Pesan pendek: satu kalimat +
   tombol Coba lagi (owner 15 Des 13:16 WITA). */
function pushSupported(){return 'serviceWorker' in navigator&&'PushManager' in window&&'Notification' in window}
function pushIOS(){return /iPad|iPhone|iPod/.test(navigator.userAgent)||
  (navigator.platform==='MacIntel'&&navigator.maxTouchPoints>1)}
function pushStandalone(){return (window.matchMedia&&window.matchMedia('(display-mode: standalone)').matches)||navigator.standalone===true}
function urlB64ToU8(s){
  var pad='='.repeat((4-s.length%4)%4),b64=(s+pad).replace(/-/g,'+').replace(/_/g,'/');
  var raw=atob(b64),out=new Uint8Array(raw.length);
  for(var i=0;i<raw.length;i++)out[i]=raw.charCodeAt(i);
  return out;
}
function pushInApp(){return /WhatsApp|FBAN|FBAV|Instagram|Line\/|MicroMessenger|; wv\)/i.test(navigator.userAgent||'')}
function pushTimeout(promise,ms,msg){
  return Promise.race([promise,new Promise(function(_,rej){
    setTimeout(function(){var e=new Error(msg);e.name='PushTimeout';rej(e)},ms)})]);
}
function pushSleep(ms){return new Promise(function(r){setTimeout(r,ms)})}
var _pushFailed=false,_pushSyncErr='',_pushSyncing=false,_pushEnsure=null;
function pushBlockReason(){
  if(location.protocol!=='https:'&&location.hostname!=='localhost'&&location.hostname!=='127.0.0.1')
    return 'Buka https://ess.alfanza.my.id lalu coba lagi.';
  if(pushInApp())return 'Buka ESS di Chrome, bukan browser dalam aplikasi.';
  if(pushIOS()&&!pushStandalone())return 'iPhone: buka ESS dari ikon Layar Utama.';
  if(!pushSupported())return 'Browser ini tidak mendukung notifikasi.';
  if(Notification.permission==='denied')
    return 'Izin diblokir: gembok di alamat > Izin > Notifikasi > Izinkan.';
  return '';
}
function pushErrText(e){
  var name=(e&&e.name)||'',m=(e&&e.message)||String(e||''),code=name?' ('+name+')':'';
  if(name==='PushTimeout')return m;
  if(name==='NotAllowedError')return 'Izin ditolak: gembok di alamat > Izin > Notifikasi > Izinkan.';
  if(name==='AbortError')return 'Layanan push gagal dihubungi, periksa internet dan Play Services.'+code;
  if(name==='InvalidStateError')return 'Langganan lama bermasalah, ketuk Coba lagi.'+code;
  if(m.indexOf('Failed to fetch')>-1||m.indexOf('NetworkError')>-1)return 'Koneksi ke server ESS gagal.';
  if(m.indexOf('belum siap di server')>-1)return 'Server notifikasi belum siap, coba lagi nanti.';
  return 'Notifikasi belum bisa diaktifkan.'+code;
}
function pushDiag(e){
  try{api('/api/push/diag','POST',{name:(e&&e.name)||'Error',
    message:String((e&&e.message)||e||'').slice(0,300)}).catch(function(){})}catch(_){}
}
async function pushRegistration(){
  if(!('serviceWorker' in navigator))return null;
  var reg=await pushTimeout(
    navigator.serviceWorker.register('/sw.js',{updateViaCache:'none'}),10000,
    'Komponen notifikasi tidak merespons, coba lagi.');
  await pushTimeout(navigator.serviceWorker.ready,10000,
    'Komponen notifikasi belum siap, coba lagi.');
  if(reg.update)reg.update().catch(function(){});
  return reg;
}
async function pushSubscription(){
  if(!('serviceWorker' in navigator))return null;
  var reg=await pushTimeout(navigator.serviceWorker.getRegistration(),5000,
    'Komponen notifikasi tidak merespons, coba lagi.');
  if(!reg||!reg.pushManager)return null;
  return await pushTimeout(reg.pushManager.getSubscription(),5000,
    'Status notifikasi tidak merespons, coba lagi.');
}
function pushKeySame(sub,keyBytes){
  try{
    var cur=sub&&sub.options&&sub.options.applicationServerKey;
    if(!cur)return true; /* browser lama tidak mengekspos: jangan bongkar */
    var a=new Uint8Array(cur);
    if(a.length!==keyBytes.length)return false;
    for(var i=0;i<a.length;i++)if(a[i]!==keyBytes[i])return false;
    return true;
  }catch(_){return true}
}
async function pushSubscribeOnce(reg,keyBytes){
  return await pushTimeout(reg.pushManager.subscribe(
    {userVisibleOnly:true,applicationServerKey:keyBytes}),20000,
    'Pendaftaran notifikasi tidak selesai, coba lagi.');
}
/* Satu jalur subscribe untuk tombol + sinkron otomatis (anti-race):
   langganan lama berkunci beda dibongkar, InvalidStateError dibongkar
   lalu ulang, AbortError diulang terbatas sesudah update SW. */
function ensurePushSubscription(){
  if(_pushEnsure)return _pushEnsure;
  _pushEnsure=(async function(){
    var reg=await pushRegistration();
    if(!reg||!reg.pushManager)throw new Error('Komponen notifikasi belum siap, coba lagi.');
    var key=await pushTimeout(api('/api/push/key'),10000,
      'Server ESS tidak merespons, coba lagi.');
    var keyBytes=urlB64ToU8(key.public_key);
    var sub=await pushTimeout(reg.pushManager.getSubscription(),10000,
      'Status notifikasi tidak merespons, coba lagi.');
    if(sub&&!pushKeySame(sub,keyBytes)){
      await pushTimeout(sub.unsubscribe(),10000,'Langganan lama tidak bisa dibongkar, coba lagi.');
      sub=null;
    }
    var lastErr=null;
    for(var attempt=0;attempt<3&&!sub;attempt++){
      try{sub=await pushSubscribeOnce(reg,keyBytes)}
      catch(e){
        lastErr=e;
        if(e&&e.name==='InvalidStateError'){
          var old=await reg.pushManager.getSubscription().catch(function(){return null});
          if(old)await old.unsubscribe().catch(function(){});
          continue;
        }
        if(e&&e.name==='AbortError'&&attempt<2){
          if(reg.update)await reg.update().catch(function(){});
          await pushSleep(1200*(attempt+1));
          continue;
        }
        throw e;
      }
    }
    if(!sub)throw lastErr||new Error('Pendaftaran notifikasi gagal, coba lagi.');
    await pushTimeout(api('/api/push/subscribe','POST',sub.toJSON()),10000,
      'Server ESS tidak merespons, coba lagi.');
    return sub;
  })();
  _pushEnsure.then(function(){_pushEnsure=null},function(){_pushEnsure=null});
  return _pushEnsure;
}
async function refreshPushUI(){
  var perm=('Notification' in window)?Notification.permission:'unsupported';
  var sub=null,subErr='';
  if(pushSupported()){try{sub=await pushSubscription()}catch(e){subErr=pushErrText(e)}}
  var active=!!(sub&&perm==='granted'),blocked=pushBlockReason(),txt;
  if(active)txt='Aktif di perangkat ini.';
  else if(blocked)txt=blocked;
  else if(subErr)txt=subErr;
  else if(_pushSyncing)txt='Mendaftarkan perangkat…';
  else if(_pushSyncErr)txt=_pushSyncErr;
  else txt='Belum aktif di perangkat ini.';
  ['P','S'].forEach(function(sfx){
    var st=$('pushStatus'+sfx);if(st)st.textContent=txt;
    var en=$('pushEnable'+sfx),re=$('pushRetry'+sfx),
        dis=$('pushDisable'+sfx),te=$('pushTest'+sfx);
    if(en)en.hidden=active||_pushFailed;
    if(re)re.hidden=active||!_pushFailed;
    if(dis)dis.hidden=!sub;
    if(te)te.disabled=!sub;
  });
}
function pushBusy(msgId){
  var sfx=msgId.slice(-1),btn=$('pushEnable'+sfx),re=$('pushRetry'+sfx);
  showMsg(msgId,'Memproses…','warn');
  [btn,re].forEach(function(b){if(b){b.disabled=true;b.textContent='Memproses…'}});
  return function(){
    if(btn){btn.disabled=false;btn.textContent='Aktifkan notifikasi'}
    if(re){re.disabled=false;re.textContent='Coba lagi'}};
}
async function enablePush(msgId){
  var blocked=pushBlockReason();
  if(blocked){_pushFailed=true;showMsg(msgId,blocked,'warn');refreshPushUI();return}
  var done=pushBusy(msgId);
  try{
    var perm=await pushTimeout(Notification.requestPermission(),30000,
      'Izin tidak muncul: gembok di alamat > Izin > Notifikasi > Izinkan.');
    if(perm!=='granted'){
      _pushFailed=true;
      showMsg(msgId,perm==='denied'?pushBlockReason():
        'Izin belum dipilih, ketuk Coba lagi lalu pilih Izinkan.','warn');
      return;
    }
    await ensurePushSubscription();
    _pushFailed=false;_pushSyncErr='';
    showMsg(msgId,'Notifikasi aktif di perangkat ini.','ok');
  }catch(e){_pushFailed=true;_pushSyncErr=pushErrText(e);pushDiag(e);showMsg(msgId,_pushSyncErr,'err')}
  finally{done();refreshPushUI()}
}
async function disablePush(msgId){
  showMsg(msgId,'Memproses…','warn');
  try{
    var sub=await pushSubscription();
    if(sub){
      try{await api('/api/push/unsubscribe','POST',{endpoint:sub.endpoint})}catch(e){}
      await pushTimeout(sub.unsubscribe(),10000,'Penonaktifan tidak merespons, coba lagi.');
    }
    _pushFailed=false;
    showMsg(msgId,'Notifikasi nonaktif di perangkat ini.','ok');
  }catch(e){showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
async function testPush(msgId){
  showMsg(msgId,'Mengirim uji…','warn');
  try{
    var r=await pushTimeout(api('/api/push/test','POST',{}),15000,
      'Server ESS tidak merespons, coba lagi.');
    if(r.sent>0)showMsg(msgId,'Notifikasi uji terkirim.','ok');
    else{_pushFailed=true;showMsg(msgId,'Uji belum terkirim, ketuk Coba lagi.','warn')}
  }catch(e){_pushFailed=true;showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
function bindPushUI(sfx){
  var en=$('pushEnable'+sfx),re=$('pushRetry'+sfx),
      dis=$('pushDisable'+sfx),te=$('pushTest'+sfx);
  if(en&&!en._pushBound){en._pushBound=1;en.addEventListener('click',function(){enablePush('pushMsg'+sfx)})}
  if(re&&!re._pushBound){re._pushBound=1;re.addEventListener('click',function(){enablePush('pushMsg'+sfx)})}
  if(dis&&!dis._pushBound){dis._pushBound=1;dis.addEventListener('click',function(){disablePush('pushMsg'+sfx)})}
  if(te&&!te._pushBound){te._pushBound=1;te.addEventListener('click',function(){testPush('pushMsg'+sfx)})}
}
bindPushUI('S');
/* Izin sudah granted: daftarkan perangkat otomatis saat ESS dibuka.
   Gagal = pesan pendek + tombol Coba lagi, tidak diam. */
async function syncPushSubscription(){
  if(_pushSyncing||!pushSupported()||Notification.permission!=='granted')return;
  _pushSyncing=true;_pushSyncErr='';
  try{await ensurePushSubscription();_pushFailed=false}
  catch(e){_pushFailed=true;_pushSyncErr=pushErrText(e);pushDiag(e)}
  finally{_pushSyncing=false;refreshPushUI()}
}
function openProfile(trigger){
  var nm=ME?(ME.name||ME.username||''):'';
  if(!openPop('<h2>'+esc(nm)+'</h2><p class="sub">'+esc(roleName(ME?ME.role:''))+', Plant Banjarmasin</p>'
    +'<div class="field mt12"><label>Tema tampilan</label><div class="seg3" role="group" aria-label="Tema tampilan" id="themeSeg">'
    +'<button type="button" data-theme-pref="light">Terang</button>'
    +'<button type="button" data-theme-pref="dark">Gelap</button>'
    +'<button type="button" data-theme-pref="auto">Otomatis</button></div>'
    +'</div>'
    +'<div class="field mt12"><label>Notifikasi push</label>'
    +'<p class="hint" id="pushStatusP">Memeriksa…</p>'
    +(pushIOS()?'<p class="hint">iPhone: buka ESS dari ikon Layar Utama.</p>':'')
    +'<div class="btnrow mt12"><button class="btn small" type="button" id="pushEnableP">Aktifkan notifikasi</button>'
    +'<button class="btn small" type="button" id="pushRetryP" hidden>Coba lagi</button>'
    +'<button class="btn secondary small" type="button" id="pushDisableP" hidden>Nonaktifkan</button>'
    +'<button class="btn secondary small" type="button" id="pushTestP">Uji notifikasi</button></div>'
    +'<div class="msg" id="pushMsgP" role="status" aria-live="polite"></div></div>'
    +'<div class="actions two mt12"><button class="btn secondary" type="button" id="popChangePw">Ubah kata sandi</button>'
    +'<button class="btn secondary" type="button" id="popLogout">Keluar</button></div>'
    ,'profile',trigger||$('navProfile')))return;
  markThemeSeg();
  Array.prototype.forEach.call(document.querySelectorAll('#themeSeg button'),function(b){
    b.addEventListener('click',function(){setThemePref(b.getAttribute('data-theme-pref'));markThemeSeg()})});
  bindPushUI('P');refreshPushUI();
  $('popChangePw').addEventListener('click',function(){closePop();changePasswordDialog()});
  $('popLogout').addEventListener('click',function(){
    closePop();var b=document.querySelector('[data-logout]');if(b)b.click()})}
if($('sideProfile'))$('sideProfile').addEventListener('click',function(){openProfile($('sideProfile'))});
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

/* v1.27.0 Riwayat stok per material + batalkan penambahan. */
async function openStockHistory(id){
  openSheet('<div class="sheethead"><h2>Riwayat stok</h2><button class="link" type="button" id="sheetClose">Tutup</button></div><p class="empty">Memuat…</p>','Riwayat stok');
  $('sheetClose').addEventListener('click',closeSheet);
  try{
    var j=await api('/api/materials/'+id+'/stock-history');
    renderStockHistory(id,j);
  }catch(e){
    openSheet('<div class="sheethead"><h2>Riwayat stok</h2><button class="link" type="button" id="sheetClose">Tutup</button></div><p class="empty">'+esc(humanErr(e))+'</p>','Riwayat stok');
    $('sheetClose').addEventListener('click',closeSheet);
  }
}
function renderStockHistory(id,j){
  var m=j.material||{},entries=j.entries||[];
  var canCancel=isSparepart()||isAdmin();
  var rows=entries.length?entries.map(function(e){
    var pill=e.cancelled?'<span class="pill bad">Dibatalkan</span>'
      :(e.suspect_double?'<span class="pill warn">Dugaan double input</span>':'');
    var when=String(e.at||'').slice(0,10)?tgl(String(e.at).slice(0,10))+(String(e.at).length>10?' '+esc(String(e.at).slice(11,16)):''):'';
    var meta=[when,e.actor_name||e.actor||'',e.reason||''].filter(Boolean).join(' · ');
    if(e.date&&e.date!==String(e.at||'').slice(0,10))meta+=' · tgl transaksi '+tgl(e.date);
    if(e.cancelled)meta+=' · dibatalkan '+(e.cancelled_by||'')+': '+(e.cancel_reason||'');
    var btn=(canCancel&&e.qty_delta>0&&!e.cancelled)
      ?'<button class="btn secondary small" type="button" data-cancel-stock="'+esc(e.key)+'">Batalkan</button>':'';
    return '<div class="row"><div class="main"><strong>'+esc(e.label)+' '+(e.qty_delta>0?'+':'')+num(e.qty_delta)+' '+esc(unitLabel(m.unit))+'</strong> '+pill
      +'<div class="meta">'+esc(meta)+'</div></div>'
      +'<div class="rowside"><div class="amt">Stok '+num(e.stock_before)+' → '+num(e.stock_after)+'</div>'+btn+'</div></div>';
  }).join(''):'<p class="empty">Belum ada riwayat stok.</p>';
  openSheet('<div class="sheethead"><h2>Riwayat stok</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>'
    +'<p class="meta">'+esc(namaTampil(m.name))+' ('+esc(m.code)+') · Stok kini '+num(m.stock)+' '+esc(unitLabel(m.unit))+'</p>'
    +'<div class="hist mt12">'+rows+'</div>','Riwayat stok');
  $('sheetClose').addEventListener('click',closeSheet);
  Array.prototype.forEach.call(document.querySelectorAll('[data-cancel-stock]'),function(b){
    b.addEventListener('click',function(){
      var key=b.getAttribute('data-cancel-stock');
      var e=entries.filter(function(x){return x.key===key})[0];if(!e)return;
      openSheet('<div class="sheethead"><h2>Batalkan transaksi</h2><button class="link" type="button" id="sheetClose">Tutup</button></div>'
        +'<p class="meta">'+esc(e.label)+' +'+num(e.qty_delta)+' '+esc(unitLabel(m.unit))+' · stok '+num(m.stock)+' → '+num(m.stock-e.qty_delta)+'</p>'
        +'<div class="field mt12"><label for="cancelReason">Alasan</label><input id="cancelReason" type="text" maxlength="300" placeholder="Contoh: double input"></div>'
        +'<div class="msg" id="cancelMsg" role="status"></div>'
        +'<button class="btn primary block mt12" type="button" id="cancelOk">Batalkan transaksi</button>','Batalkan transaksi');
      $('sheetClose').addEventListener('click',closeSheet);
      $('cancelOk').addEventListener('click',async function(){
        var reason=$('cancelReason').value.trim();
        if(reason.length<5){showMsg('cancelMsg','Alasan wajib diisi, minimal 5 karakter.','warn');return}
        try{
          var j2=await busy('cancelstock',this,'Membatalkan…',function(){
            return api('/api/materials/'+id+'/stock-history','POST',{key:key,reason:reason})});
          await loadAll();renderHistory();
          renderStockHistory(id,j2);
          showMsg('stockMsg','Transaksi dibatalkan. Stok kini '+num(j2.material.stock)+' '+unitLabel(j2.material.unit)+'.','ok');
        }catch(err){showMsg('cancelMsg',humanErr(err),'err')}
      });
    })});
}
function renderStockIn(){
  var card=$('stockInCard');if(card)card.hidden=!isSparepart();var sil2=$('stockInLocked');if(sil2)sil2.hidden=isSparepart();
  var el=$('stockInHistory');if(!el||!isSparepart())return;
  var rows=(DATA.stockIns||[]).slice().sort(function(a,b){return b.id-a.id});
  el.innerHTML=rows.length?rows.slice(0,20).map(function(x){
    return'<div class="row"><div class="main"><strong>'+esc(x.material)+'</strong><div class="meta">'+tgl(x.date)+(x.note?', '+esc(x.note):'')+'</div></div>'
      +'<div class="rowside"><div class="amt">+'+num(x.qty)+'</div><div class="meta">'+rp(x.amount)+', stok '+num(x.stock_after)+'</div></div></div>'}).join('')
    :'<p class="empty">Belum ada barang masuk tercatat.</p>';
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
  if(av<0)return '<i class="bad">Stok minus — tersedia '+num(av)+' '+u+'</i>';
  if(av===0)return '<i class="bad">Stok habis — tersedia 0 '+u+'</i>';
  if(av<=5)return '<i class="warn">Stok menipis — tersedia '+num(av)+' '+u+'</i>';
  return '<i>Tersedia '+num(av)+' '+u+'</i>';
}

/* Master Line & Mesin dari server (satu sumber): line select persis
   WB/SB/Utility/Building/No Line, mesin searchable dropdown. */
function lineLabel(v){
  var t=String(v||'').trim(),lines=(DATA.master&&DATA.master.lines)||[];
  for(var i=0;i<lines.length;i++){
    if(t.toLowerCase()===lines[i].toLowerCase()||t.toLowerCase()===('line '+lines[i]).toLowerCase())return lines[i];
  }
  return t;
}
function populateLineSelects(){
  ['issueLine','reqLine'].forEach(function(id){
    var sel=$(id);if(!sel)return;
    var cur=sel.value;
    sel.innerHTML='<option value="">Pilih line</option>'+((DATA.master&&DATA.master.lines)||[])
      .map(function(l){return '<option value="'+esc(l)+'">'+esc(l)+'</option>'}).join('');
    if(cur)sel.value=cur;
  });
}
function makeMachineCombo(inputId,listId){
  var inp=$(inputId),list=$(listId);if(!inp||!list)return;
  var selIdx=-1,current=[];
  inp.setAttribute('role','combobox');inp.setAttribute('aria-expanded','false');
  inp.setAttribute('aria-controls',listId);inp.setAttribute('aria-autocomplete','list');
  list.setAttribute('role','listbox');
  function close(){list.hidden=true;selIdx=-1;inp.setAttribute('aria-expanded','false');inp.removeAttribute('aria-activedescendant')}
  function render(){
    var machines=(DATA.master&&DATA.master.machines)||[];
    if(!machines.length){
      list.innerHTML='<div class="combo-empty">Daftar mesin belum termuat. Periksa koneksi, lalu muat ulang.</div>';
      list.hidden=false;inp.setAttribute('aria-expanded','true');return;
    }
    var q=inp.value.trim();
    var all=q?machines.filter(function(m){return cocokCari(m,q)}):machines.slice();
    current=all.slice(0,12);
    if(!current.length){
      list.innerHTML='<div class="combo-empty"><b>Tidak ada mesin untuk \''+esc(q.slice(0,40))+'\'</b>'
        +'<br>Mesin wajib dipilih dari daftar, tidak bisa diketik bebas.</div>';
      list.hidden=false;inp.setAttribute('aria-expanded','true');return;
    }
    list.innerHTML=current.map(function(m,i){
      return '<button type="button" id="'+listId+'-opt'+i+'" class="combo-item'+(i===selIdx?' sel':'')+'" data-machine="'+esc(m)+'" role="option" aria-selected="'+(i===selIdx)+'"><b>'+esc(m)+'</b></button>'}).join('')
      +(all.length>12?'<div class="combo-empty">+'+(all.length-12)+' mesin lain, persempit kata kunci.</div>':'');
    list.hidden=false;inp.setAttribute('aria-expanded','true');
    if(selIdx>=0)inp.setAttribute('aria-activedescendant',listId+'-opt'+selIdx);
    else inp.removeAttribute('aria-activedescendant');
    Array.prototype.forEach.call(list.querySelectorAll('[data-machine]'),function(b){
      b.addEventListener('click',function(){inp.value=b.getAttribute('data-machine');close();inp.focus()})});
  }
  inp.addEventListener('input',function(){selIdx=-1;render()});
  inp.addEventListener('focus',render);
  inp.addEventListener('keydown',function(e){
    if(list.hidden)return;
    if(e.key==='ArrowDown'){e.preventDefault();selIdx=Math.min(current.length-1,selIdx+1);render()}
    else if(e.key==='ArrowUp'){e.preventDefault();selIdx=Math.max(0,selIdx-1);render()}
    else if(e.key==='Enter'&&selIdx>=0&&current[selIdx]){e.preventDefault();inp.value=current[selIdx];close()}
    else if(e.key==='Escape')close();
  });
  document.addEventListener('click',function(e){if(!list.contains(e.target)&&e.target!==inp)close()});
}
makeMachineCombo('issueMachine','issueMachineList');
makeMachineCombo('reqMachine','reqMachineList');
function validLineMachineClient(line,machine,machineRequired){
  var lines=(DATA.master&&DATA.master.lines)||[],machines=(DATA.master&&DATA.master.machines)||[];
  if(lines.indexOf(line)<0)return 'Line wajib dipilih dari daftar: WB, SB, Utility, Building, atau No Line.';
  if(!machine)return machineRequired?'Mesin wajib dipilih dari daftar mesin.':'';
  if(machines.indexOf(machine)<0)return 'Mesin wajib dipilih dari daftar mesin, tidak bisa diketik bebas.';
  return '';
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
    var res=DATA.issues.filter(function(x){return x.material_id===m.id&&(x.status==='PENDING'||x.status==='PENDING_L2')&&!x.stock_override}).reduce(function(a,x){return a+x.qty},0);
    if(m.stock<0)defisit++;
    if(isHabis(m))empty++;else if(isMenipis(m))low++;
    if(!priceValidJs(m))belumHarga++;
    if(m.stock>0&&priceValidJs(m)){value+=m.stock*m.last_price;dinilai++}});
  return{empty:empty,low:low,value:value,total:active,pend:pendingList().length,
    belumHarga:belumHarga,dinilai:dinilai,defisit:defisit};
}
function stockValueSub(st){return st.belumHarga?(num(st.belumHarga)+' material tanpa harga'):''}
function sumTiles(el,tiles){if(el)el.innerHTML=tiles.map(function(t){
  return'<div class="sumtile"><div class="l">'+esc(t[0])+'</div><div class="v num">'+esc(t[1])+'</div><div class="s">'+esc(t[2])+'</div></div>'}).join('')}
function renderStockSummary(){
  var st=stockStats();
  sumTiles($('stockSum'),[['Material',num(st.total),''],['Stok habis',num(st.empty),st.empty?'perlu barang masuk':''],
    ['Stok menipis',num(st.low),st.low?'di bawah buffer':''],['Nilai stok',rp(st.value),stockValueSub(st)]]);
}
function renderMonitoringSpare(){
  var st=stockStats();
  var mss=$('monSpareSum');if(mss){mss.innerHTML='';mss.hidden=true}
  var rows=DATA.materials.filter(function(m){return isHabis(m)||isMenipis(m)}).slice(0,5);
  var el=$('monSpareList');if(!el)return;
  el.innerHTML=rows.length?rows.map(function(m){
    var av=availOf(m);
    return'<div class="row"><div class="main"><strong>'+esc(namaTampil(m.name))+'</strong><div class="meta">'+esc(m.code)+' · tersedia '+num(av)+' '+esc(unitLabel(m.unit))+'</div></div>'
      +'<div class="rowside"><div class="amt">'+num(m.stock)+' '+esc(unitLabel(m.unit))+'</div>'
      +(av<=0?'<span class="pill bad">Stok habis</span>':'<span class="pill warn">Stok menipis</span>')+'</div></div>'}).join('')
    :'<p class="empty">Tidak ada stok habis atau menipis.</p>';
}
function renderAlertPage(){
  var el=$('alertPageList');if(!el)return;
  var q=attentionQueue();
  el.innerHTML=q.groups.length?q.groups.map(alertRowHtml).join('')
    :'<p class="empty">Semua tercatat. Tidak ada yang menunggu tindakan.</p>'
      +'<button class="btn secondary small" type="button" data-go="beranda">Kembali ke Beranda</button>';
  Array.prototype.forEach.call(el.querySelectorAll('[data-go]'),function(b){
    b.addEventListener('click',function(){go(b.getAttribute('data-go'))})});
}
function renderRepSections(){ renderRoleHome(); }

/* Impor stok tim sparepart: pratinjau server -> Siap/Duplikat/Ditolak -> konfirmasi token */
var stockFileBytes=null,stockPreviewToken='';
function stockImportRowsHtml(j){
  var rows=(j&&j.results)||[];
  var siap=j.diterima!=null?j.diterima:rows.filter(function(r){return r.status==='sukses'}).length;
  var dup=j.duplikat!=null?j.duplikat:rows.filter(function(r){return r.status==='dilewati'}).length;
  var tolak=j.ditolak!=null?j.ditolak:rows.filter(function(r){return r.status==='gagal'}).length;
  var label={sukses:'Siap',dilewati:'Duplikat',gagal:'Ditolak'};
  return '<p class="hint" role="status"><b>'+siap+' Siap</b> · '+dup+' Duplikat · '+tolak+' Ditolak</p>'
    +(rows.length?'<div class="repwrap"><table class="rep"><thead><tr><th>Baris</th><th>Hasil</th><th>Keterangan</th></tr></thead><tbody>'
      +rows.slice(0,50).map(function(r){return '<tr><td>'+esc(r.row)+'</td><td>'+esc(label[r.status]||r.status)+'</td><td class="wrap">'+esc(r.detail||r.message||'')+'</td></tr>'}).join('')
      +'</tbody></table></div>':'');
}
async function stockImportPost(path,token){
  var reason=($('stockImportReason').value||'').trim();
  var headers={'Content-Type':'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','Authorization':'Bearer '+T,'X-Import-Reason':reason};
  if(token)headers['X-Preview-Token']=token;
  var r=await fetch(path,{method:'POST',headers:headers,body:stockFileBytes});
  var j=null;try{j=await r.json()}catch(e){}
  if(!r.ok)throw new Error((j&&j.error)||('Permintaan gagal ('+r.status+')'));
  return j;
}
if($('stockTplBtn'))$('stockTplBtn').addEventListener('click',async function(){
  try{var r=await fetch('/api/stock/import/template.xlsx',{headers:{'Authorization':'Bearer '+T}});
  if(!r.ok)throw new Error('Template gagal diunduh ('+r.status+')');
  var blob=await r.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);
  a.download='template-impor-stok.xlsx';a.click();
  setTimeout(function(){URL.revokeObjectURL(a.href)},2000);
  }catch(e){showMsg('stockImportMsg',humanErr(e),'err')}});
if($('stockCsvFile'))$('stockCsvFile').addEventListener('change',async function(ev){
  var f=ev.target.files[0];if(!f)return;
  stockFileBytes=await f.arrayBuffer();stockPreviewToken='';
  $('stockImportPreview').innerHTML='<p class="hint">Berkas '+esc(f.name)+' siap. Isi alasan, lalu Pratinjau impor.</p>';
  $('stockImportBtn').disabled=false;$('stockImportBtn').textContent='Pratinjau impor';
  hideMsg('stockImportMsg');$('stockImportResult').innerHTML='';
});
if($('stockImportBtn'))$('stockImportBtn').addEventListener('click',async function(){
  var btn=$('stockImportBtn');
  if(!stockFileBytes){showMsg('stockImportMsg','Pilih berkas Excel dulu.','warn');return}
  if(($('stockImportReason').value||'').trim().length<5){showMsg('stockImportMsg','Alasan impor wajib diisi, minimal 5 karakter.','warn');return}
  try{
    if(!stockPreviewToken){
      var j=await busy('stockimp',btn,'Mempratinjau…',function(){return stockImportPost('/api/stock/import/preview')});
      stockPreviewToken=j.preview_token||'';
      $('stockImportResult').innerHTML=stockImportRowsHtml(j);
      btn.textContent='Konfirmasi impor stok';
      showMsg('stockImportMsg','Pratinjau selesai. Periksa hasil Siap/Duplikat/Ditolak, lalu konfirmasi berkas yang sama.','ok');
    }else{
      var j2=await busy('stockimp',btn,'Mengimpor…',function(){return stockImportPost('/api/stock/import',stockPreviewToken)});
      stockPreviewToken='';btn.textContent='Pratinjau impor';
      $('stockImportResult').innerHTML=stockImportRowsHtml(j2);
      showMsg('stockImportMsg','Impor stok selesai.','ok');
      await loadAll();
    }
  }catch(e){showMsg('stockImportMsg',humanErr(e),'err')}
});

/* Monitoring gabungan hanya baca: utility + kalibrasi + sparepart */
function renderMonitoringAll(){
  if(monTab==='ringkasan')renderMonRingkasan();
  var cal=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
  var sudah=cal.filter(function(x){return x.computed_status==='SELESAI'});
  var terlambat=cal.filter(function(x){return x.computed_status==='TERLAMBAT'});
  var jatuh=cal.filter(function(x){return x.computed_status==='JATUH_TEMPO'});
  var belum=cal.filter(function(x){return x.computed_status!=='SELESAI'&&x.computed_status!=='TERLAMBAT'});
  sumTiles($('monCalSum'),[['Sudah kalibrasi',num(sudah.length),''],
    ['Belum kalibrasi',num(belum.length),''],
    ['Lewat jadwal',num(terlambat.length),terlambat.length?'perlu ditindaklanjuti':''],
    ['Jatuh tempo',num(jatuh.length),jatuh.length?periodeLabel(jatuh[0].period):'']]);
  var daftar=terlambat.concat(jatuh).slice(0,5);
  var el=$('monCalList');
  if(el)el.innerHTML=daftar.length?daftar.map(function(x){
    return '<div class="row"><div class="main"><strong>'+esc(x.code)+', '+esc(namaTampil(x.name))+'</strong>'
      +'<div class="meta">Periode '+esc(periodeLabel(x.period))+(x.due_date?' · jatuh tempo '+tgl(x.due_date):'')+'</div></div>'
      +'<div class="rowside"><span class="pill '+(x.computed_status==='TERLAMBAT'?'bad':'warn')+'">'
      +(x.computed_status==='TERLAMBAT'?'Lewat jadwal'+(x.days_overdue?' · '+x.days_overdue+' hari':''):'Jatuh tempo')+'</span></div></div>'}).join('')
    :'<p class="empty">Tidak ada kalibrasi yang lewat jadwal atau jatuh tempo.</p>';
  if(monTab==='sparepart')renderFreq();
  if(monTab==='utility')renderUtility();
}
async function renderFreq(){
  var el=$('monFreqList');if(!el)return;
  var rows=null;
  if(freqDays===30||freqDays===90){
    try{var j=await api('/api/monitoring?days='+freqDays+'&limit=5');
      if(j&&j.sparepart_top)rows=j.sparepart_top.map(function(x){
        return{code:x.code,name:x.name,unit:x.unit,count:x.count,qty:x.qty,last:x.last_used}})}catch(e){rows=null}
  }
  if(!rows){
    var from=freqDays?shiftDay(today(),-(freqDays-1)):'0000-01-01',agg={};
    DATA.issues.filter(function(x){return x.status==='APPROVED'&&(x.date||'')>=from}).forEach(function(x){
      var a=agg[x.material_id]||(agg[x.material_id]={code:'',name:x.material||'',unit:'',count:0,qty:0,last:''});
      a.count++;a.qty+=x.qty||0;if((x.date||'')>a.last)a.last=x.date;
      var m=DATA.materials.filter(function(y){return y.id===x.material_id})[0];
      if(m){a.code=m.code;a.name=m.name;a.unit=m.unit}});
    rows=Object.keys(agg).map(function(k){return agg[k]})
      .sort(function(a,b){return b.count-a.count||b.qty-a.qty}).slice(0,5);
  }
  var rentang=freqDays?freqDays+' hari terakhir':'semua catatan';
  el.innerHTML=rows.length?rows.map(function(x,i){
    return '<div class="row"><div class="main"><strong>'+(i+1)+'. '+esc(namaTampil(x.name))+'</strong>'
      +'<div class="meta">'+esc(x.code||'')+' · '+x.count+' kali'
      +(x.last?' · terakhir '+tgl(x.last):'')+'</div></div>'
      +'<div class="rowside"><div class="amt">'+num(x.qty)+' '+esc(unitLabel(x.unit||''))+'</div></div></div>'}).join('')
    :'<p class="empty">Belum ada pengambilan & pemakaian disetujui '+rentang+'.</p>';
}
var monTab='ringkasan';
function setMonTab(tab,push){
  if(['ringkasan','utility','kalibrasi','sparepart'].indexOf(tab)<0)tab='ringkasan';
  monTab=tab;
  Array.prototype.forEach.call(document.querySelectorAll('#monTabs button'),function(x){
    x.setAttribute('aria-pressed',String(x.getAttribute('data-mon')===tab))});
  ['ringkasan','utility','kalibrasi','sparepart'].forEach(function(k){
    var el=$('mon'+k.charAt(0).toUpperCase()+k.slice(1));if(el)el.hidden=k!==tab});
  if(push!==false)setUrlState('monitoring',{tab:tab},true);
  renderMonitoringAll();
}
function renderMonRingkasan(){
  var td=today(),kemarin=shiftDay(td,-1);
  var rows=DATA.utility.filter(function(x){return x.date===kemarin&&x.meter_id!==3});
  var meterIds={};rows.forEach(function(x){meterIds[x.meter_id]=1});
  var cal=((DATA.cal&&DATA.cal.schedule)||[]).filter(function(x){return !x.tool_inactive});
  var lewat=cal.filter(function(x){return x.computed_status==='TERLAMBAT'}).length;
  var habis=DATA.materials.filter(isHabis).length;
  var biaya=rows.reduce(function(a,x){return a+effCost(x)},0);
  var el=$('monRingSum');
  if(el)el.innerHTML=[['Biaya utility kemarin',rows.length?rp(biaya):'—',tglShort(kemarin),'utility'],
    ['Meter terisi kemarin',Object.keys(meterIds).length+'/4','','utility'],
    ['Kalibrasi lewat jadwal',num(lewat),lewat?'perlu ditindaklanjuti':'','kalibrasi'],
    ['Material stok habis',num(habis),habis?'perlu barang masuk':'','sparepart']]
    .map(function(t){return'<button type="button" class="sumtile" data-mon-go="'+t[3]+'"><span class="l">'+esc(t[0])+'</span><span class="v num">'+esc(t[1])+'</span><span class="s">'+esc(t[2])+'</span></button>'}).join('');
  var days=[],totals={};
  for(var i=6;i>=0;i--){var d=shiftDay(td,-i);days.push(d);
    var r=DATA.utility.filter(function(x){return x.date===d});
    totals[d]=r.length?r.reduce(function(a,x){return a+effCost(x)},0):null}
  var withData=days.filter(function(k){return totals[k]!=null});
  var chEl=$('monRingChart');
  if(chEl){
    if(withData.length>=2){var ch=barChart(days,totals,chEl);chEl.innerHTML=ch.svg;$('monRingCaption').textContent=ch.caption}
    else if(withData.length===1){chEl.innerHTML='<p class="empty">Biaya utility: 1 hari tercatat '+tgl(withData[0])+' — '+rp(totals[withData[0]])+', dari 7 hari ('+rentangLabel(days[0],days[6])+').</p>';$('monRingCaption').textContent=''}
    else{chEl.innerHTML='<p class="empty">Belum ada data biaya utility 7 hari ('+rentangLabel(days[0],days[6])+').</p>';$('monRingCaption').textContent=''}
  }
  Array.prototype.forEach.call(document.querySelectorAll('[data-mon-go]'),function(b){
    if(!b._monBound){b._monBound=1;b.addEventListener('click',function(){setMonTab(b.getAttribute('data-mon-go'),true)})}});
  var iu=$('monInputUtil');if(iu)iu.hidden=!canInput();
}
Array.prototype.forEach.call(document.querySelectorAll('#monTabs button'),function(b){
  b.addEventListener('click',function(){setMonTab(b.getAttribute('data-mon'),true);
    var t=$('monTabs');if(t)t.scrollIntoView({block:'start'})})});
Array.prototype.forEach.call(document.querySelectorAll('#trendRange button'),function(b){
  b.addEventListener('click',function(){trendDays=+b.getAttribute('data-days');
    Array.prototype.forEach.call(document.querySelectorAll('#trendRange button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    renderUtility()})});
Array.prototype.forEach.call(document.querySelectorAll('#freqRange button'),function(b){
  b.addEventListener('click',function(){freqDays=+b.getAttribute('data-days');
    Array.prototype.forEach.call(document.querySelectorAll('#freqRange button'),function(x){x.setAttribute('aria-pressed',String(x===b))});
    renderFreq()})});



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
	p := map[string]any{"meter_id": x.MeterID, "meter": name, "tanggal": x.Date,
		"nilai_input": x.Value, "satuan": x.Unit, "pemakaian": x.Usage,
		"usage_only": x.UsageOnly, "biaya": x.Cost}
	if x.MeterID == 2 {
		p["pemakaian_kg"] = x.UsageKg
		p["pemakaian_mmbtu"] = x.UsageMmbtu
		p["meter_awal_m3"] = x.MeterStart
		p["meter_akhir_m3"] = x.MeterEnd
		p["selisih_m3"] = x.DeltaM3
		p["faktor1"] = x.Factor1
		p["faktor2"] = x.Factor2
	}
	return p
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

// migrateGasBackfill (v1.14.0): seed meter awal-akhir gas 1-12 Des 2026
// dari Excel Daily_Report_Utility sheet DES26 kolom Y (Y7..Y19), TANPA
// mengubah kg/biaya lama (kg ORS terkunci sebagai sumber kebenaran).
// Hanya baris yang kg-nya cocok hasil rumus pembulatan 2 desimal yang
// di-backfill; baris lain dibiarkan dan dicatat di log. Idempoten.
func migrateGasBackfill() {
	type seed struct{ start, end, kg float64 }
	seeds := map[string]seed{
		"2026-12-01": {51343.26, 51369.12, 258.69},
		"2026-12-02": {51369.12, 51388.31, 191.97},
		"2026-12-03": {51388.31, 51412.44, 241.39},
		"2026-12-04": {51412.44, 51436.30, 238.69},
		"2026-12-05": {51436.30, 51459.67, 233.79},
		"2026-12-06": {51459.67, 51479.68, 200.17},
		"2026-12-07": {51479.68, 51508.48, 288.11},
		"2026-12-08": {51508.48, 51529.55, 210.78},
		"2026-12-09": {51529.55, 51555.09, 255.49},
		"2026-12-10": {51555.09, 51574.02, 189.37},
		"2026-12-11": {51574.02, 51596.95, 229.38},
		"2026-12-12": {51596.95, 51617.68, 207.38},
	}
	changed := 0
	for i := range store.Readings {
		r := &store.Readings[i]
		if r.MeterID != 2 || r.MeterEnd != nil {
			continue
		}
		sd, ok := seeds[r.Date]
		if !ok {
			continue
		}
		if math.Abs(round(r.Usage)-sd.kg) > 0.005 {
			log.Printf("ESS backfill gas %s dilewati: kg tercatat %v tidak cocok kg Excel/ORS %v", r.Date, r.Usage, sd.kg)
			continue
		}
		start, end := sd.start, sd.end
		delta := round(end - start)
		f1, f2 := gasFactor1, gasFactor2Default
		r.MeterStart, r.MeterEnd, r.DeltaM3 = &start, &end, &delta
		r.Factor1, r.Factor2 = &f1, &f2
		r.Previous, r.Value, r.Unit = start, end, "M3"
		r.GasKgLocked = true
		r.GasSource = "Excel DES26 kolom Y; kg ORS lama dipertahankan"
		r.LegacyKg, r.UsageOnly = false, false
		kg := sd.kg
		r.Usage, r.UsageKg = kg, &kg
		mmbtu := round(kg * gasMmbtuFactor)
		r.UsageMmbtu = &mmbtu
		changed++
	}
	if changed > 0 {
		if store.Config.MeterInitial == nil {
			store.Config.MeterInitial = map[string]float64{}
		}
		if _, has := store.Config.MeterInitial["2"]; !has {
			store.Config.MeterInitial["2"] = 51343.26
			if store.Config.MeterInitialSrc == nil {
				store.Config.MeterInitialSrc = map[string]string{}
			}
			store.Config.MeterInitialSrc["2"] = "Excel DES26 Y7 meter gas 1 Des 2026"
		}
		audit("system", "backfill_meter_gas", "meter:2",
			"meter awal-akhir gas 1-12 Des 2026 dari Excel DES26 kolom Y; kg dan biaya lama tidak diubah",
			nil, map[string]any{"baris": changed, "meter_awal_1des": 51343.26, "meter_akhir_12des": 51617.68})
		log.Printf("ESS backfill meter gas: %d baris 1-12 Des 2026 dilengkapi meter awal-akhir, kg/biaya lama utuh", changed)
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

// xlsxSheetFile memilih sheet dari xl/workbook.xml + rels, bukan urutan
// entri zip: Excel yang menyimpan ulang template bisa mengurutkan
// xl/worksheets/sheet2.xml (Petunjuk) sebelum sheet1.xml (Impor Stok).
// Utamakan "Impor Stok" (case-insensitive), selain itu sheet pertama urutan
// workbook, abaikan "Petunjuk" bila ada sheet lain. Bila workbook.xml/rels
// tidak ada atau tidak terbaca, fallback sheet worksheet pertama di zip.
func xlsxSheetFile(files map[string]*zip.File, fallback *zip.File) *zip.File {
	readXML := func(name string) []byte {
		f, ok := files[name]
		if !ok {
			return nil
		}
		rc, err := f.Open()
		if err != nil {
			return nil
		}
		defer rc.Close()
		data, _ := io.ReadAll(rc)
		return data
	}
	wbData := readXML("xl/workbook.xml")
	relsData := readXML("xl/_rels/workbook.xml.rels")
	if wbData == nil || relsData == nil {
		return fallback
	}
	type wbSheet struct{ name, rid string }
	var sheets []wbSheet
	dec := xml.NewDecoder(bytes.NewReader(wbData))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "sheet" {
			continue
		}
		var sh wbSheet
		for _, a := range se.Attr {
			switch a.Name.Local {
			case "name":
				sh.name = a.Value
			case "id":
				sh.rid = a.Value
			}
		}
		if sh.rid != "" {
			sheets = append(sheets, sh)
		}
	}
	rels := map[string]string{}
	dec = xml.NewDecoder(bytes.NewReader(relsData))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "Relationship" {
			continue
		}
		var id, target string
		for _, a := range se.Attr {
			switch a.Name.Local {
			case "Id":
				id = a.Value
			case "Target":
				target = a.Value
			}
		}
		if id != "" && target != "" {
			rels[id] = target
		}
	}
	type cand struct {
		name string
		file *zip.File
	}
	var cands []cand
	for _, sh := range sheets {
		target, ok := rels[sh.rid]
		if !ok {
			continue
		}
		target = strings.TrimPrefix(strings.ReplaceAll(target, "\\", "/"), "/")
		if !strings.HasPrefix(target, "xl/") {
			target = "xl/" + target
		}
		// Normalisasi ../ dan ./ tanpa keluar dari paket.
		parts := []string{}
		for _, seg := range strings.Split(target, "/") {
			switch seg {
			case "", ".":
			case "..":
				if len(parts) > 0 {
					parts = parts[:len(parts)-1]
				}
			default:
				parts = append(parts, seg)
			}
		}
		if f, ok := files[strings.Join(parts, "/")]; ok {
			cands = append(cands, cand{strings.TrimSpace(sh.name), f})
		}
	}
	if len(cands) == 0 {
		return fallback
	}
	for _, c := range cands {
		if strings.EqualFold(c.name, "Impor Stok") {
			return c.file
		}
	}
	for _, c := range cands {
		if !strings.EqualFold(c.name, "Petunjuk") {
			return c.file
		}
	}
	return cands[0].file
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
	sheet = xlsxSheetFile(files, sheet)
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
	case "materials", "stock":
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
							// Gas: rantai meter yang dihitung, riwayat kg lama
							// tidak menghalangi angka awal dari kolom previous.
							if rd.MeterID == it.meterID && (it.meterID != 2 || rd.MeterEnd != nil) {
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
				if x.MeterID == 2 && x.MeterEnd != nil {
					add(it.row, "sukses", fmt.Sprintf("Gas LPG %s meter %s ke %s m3, selisih %s m3, pemakaian %s kg", x.Date, fmtNum(*x.MeterStart), fmtNum(*x.MeterEnd), fmtNum(*x.DeltaM3), fmtNum(x.Usage)))
				} else {
					add(it.row, "sukses", fmt.Sprintf("%s %s pemakaian %s", meterLabelOf(x.MeterID), x.Date, fmtNum(x.Usage)))
				}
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
				if mid == 2 {
					// Gas kg langsung hanya untuk riwayat lama. Sesudah
					// rantai meter dimulai, gas wajib lewat impor Utility
					// (meter akhir m3) agar baseline tidak putus.
					chainStarted := false
					for _, rd := range store.Readings {
						if rd.MeterID == 2 && rd.MeterEnd != nil && rd.Date < date {
							chainStarted = true
						}
					}
					if chainStarted {
						addFull(rn, "gagal", "GAS_PAKAI_METER", "Gas LPG "+date+": sesudah rantai meter dimulai, impor gas lewat Utility dengan meter akhir m3, bukan kg langsung", nil, nil)
						continue
					}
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
						code+" "+name+" "+date+": riwayat pengambilan & pemakaian tanpa persetujuan tercatat ditolak; isi kolom approved_by dengan penyetuju sebenarnya", nil, nil)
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
					add(rn, "dilewati", "duplikat: riwayat pengambilan & pemakaian "+code+" "+date+" sudah tercatat, baris dilewati")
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
	DeltaM3    float64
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
				if r.DeltaM3 != nil {
					a.DeltaM3 += *r.DeltaM3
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
		rows = [][]string{{"Meter", "Satuan", "Pemakaian", "Pemakaian (kg)", "Pemakaian (MMBtu)", "Biaya", "Status", "Meter awal gas (m3)", "Meter akhir gas (m3)", "Selisih gas (m3)", "Faktor 1", "Faktor 2"}}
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
				rows = append(rows, []string{meterLabelOf(m.ID), satuanTampilGo(m.Unit), "Belum diisi", "", "", "", "Belum diisi", "", "", "", "", ""})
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
			gasCols := []string{"", "", "", "", ""}
			if found.MeterID == 2 && found.MeterEnd != nil {
				gasCols = []string{fmtNum(*found.MeterStart), fmtNum(*found.MeterEnd), fmtNum(*found.DeltaM3), fmtNum(*found.Factor1), fmtNum(*found.Factor2)}
			}
			rows = append(rows, append([]string{meterLabelOf(m.ID), satuanTampilGo(m.Unit), fmtNum(found.Usage * multOf(m, found)), kg, mmbtu, cost, statusTampilGo(found.Status)}, gasCols...))
			var mmbtuVal *float64
			if found.MeterID == 2 {
				mv := round(found.Usage * gasMmbtuFactor)
				if found.UsageMmbtu != nil {
					mv = *found.UsageMmbtu
				}
				mmbtuVal = &mv
			}
			perMeter = append(perMeter, map[string]any{"meter_id": m.ID, "name": meterLabelOf(m.ID), "usage": round(found.Usage * multOf(m, found)),
				"usage_kg": found.UsageKg, "usage_mmbtu": mmbtuVal, "cost": found.Cost, "status": found.Status,
				"meter_awal": found.MeterStart, "meter_akhir": found.MeterEnd, "delta_m3": found.DeltaM3,
				"faktor1": found.Factor1, "faktor2": found.Factor2})
		}
		rows = append(rows, []string{"Total biaya utility", "", "", "", "", fmtRp(total), "", "", "", "", "", ""})
		var poc *POC
		for i := range store.POCs {
			if store.POCs[i].Date == key {
				poc = &store.POCs[i]
			}
		}
		if poc != nil {
			rows = append(rows, []string{"POC", "pcs", fmtNum(float64(poc.PCS)), "", "", "", "Normal", "", "", "", "", ""})
		} else {
			rows = append(rows, []string{"POC", "pcs", "Belum diisi", "", "", "", "Belum diisi", "", "", "", "", ""})
		}
		sp := 0.0
		for _, is := range store.Issues {
			if is.Date == key && is.Status == "APPROVED" {
				sp += is.Amount
			}
		}
		rows = append(rows, []string{"Pengambilan & pemakaian disetujui", "", "", "", "", fmtRp(sp), "", "", "", "", "", ""})
		summary["total_utility_cost"] = round(total)
		summary["meters"] = perMeter
		summary["poc"] = poc
		summary["sparepart_approved_cost"] = round(sp)
		return title, rows, summary, ""
	}
	// monthly, key YYYY-MM — Laporan gaya ORS v1.12.0: satu periode mengikat
	// narasi, angka utama, komposisi, kelengkapan, tren, sparepart, ekspor.
	// Bulan berjalan: basis efektif 1..hari lengkap terakhir tercatat
	// (meter aliran + LPG) vs tanggal sama bulan lalu. Bulan lampau: bulan
	// penuh vs bulan penuh sebelumnya. Solar tidak menggugurkan hari rasio.
	start, end, prev := monthRange(key)
	if start == "" {
		return "", nil, nil, "bulan tidak valid, gunakan format YYYY-MM"
	}
	today := todayWITA()
	isCurrent := key == today[:7]
	isPast := key < today[:7]
	displayEnd := end
	if isCurrent && today < end {
		displayEnd = today
	}
	if key > today[:7] {
		displayEnd = start
	}
	dayMeters := map[string]map[int]bool{}
	dayCost := map[string]float64{}
	for _, r := range store.Readings {
		if dayMeters[r.Date] == nil {
			dayMeters[r.Date] = map[int]bool{}
		}
		dayMeters[r.Date][r.MeterID] = true
		dayCost[r.Date] += costVal(r)
	}
	completeDay := func(d string) bool {
		m := dayMeters[d]
		return m[1] && m[2] && m[4] && m[5]
	}
	effDay := 0
	if isPast {
		effDay = lastDayOf(key)
	} else {
		for d := start; d <= displayEnd; {
			if completeDay(d) {
				effDay, _ = strconv.Atoi(d[8:10])
			}
			t, _ := time.Parse("2006-01-02", d)
			d = t.AddDate(0, 0, 1).Format("2006-01-02")
		}
	}
	curTo := displayEnd
	if effDay > 0 {
		curTo = fmt.Sprintf("%s-%02d", key, effDay)
	}
	prevStart, prevEndFull, _ := monthRange(prev)
	prevTo := prevEndFull
	if !isPast {
		pd := effDay
		if pd == 0 {
			pd, _ = strconv.Atoi(displayEnd[8:10])
		}
		if pd > lastDayOf(prev) {
			pd = lastDayOf(prev)
		}
		prevTo = fmt.Sprintf("%s-%02d", prev, pd)
	}
	nBasis := effDay
	if nBasis == 0 {
		nBasis, _ = strconv.Atoi(displayEnd[8:10])
	}
	basisLabel := ""
	if isPast {
		basisLabel = fmt.Sprintf("Dibandingkan %s (bulan penuh) vs %s (bulan penuh).",
			monthLabelID(key), monthLabelID(prev))
	} else {
		basisLabel = fmt.Sprintf("Dibandingkan periode yang sama, tanggal 1–%d vs tanggal 1–%d %s.",
			nBasis, nBasis, monthLabelID(prev))
	}
	basis := compareBasis{CurrentFrom: start, CurrentTo: curTo,
		PreviousFrom: prevStart, PreviousTo: prevTo, Days: nBasis,
		Partial: isCurrent, Label: basisLabel}
	title = "Laporan Bulanan ESS " + monthLabelID(key)

	aggs := aggregate(start, curTo, prevStart, prevTo)
	total, prevTotal := 0.0, 0.0
	for _, a := range aggs {
		total += a.Cost
		prevTotal += a.PrevCost
	}
	// Kelengkapan dalam basis 1..nBasis; POC dihitung s.d. displayEnd agar
	// kelebihan hari POC terlihat di strip (mis. POC 11 dari 10 hari).
	utilDays, pocDays, solarDays := 0, 0, 0
	for d := start; d <= curTo; {
		if completeDay(d) {
			utilDays++
		}
		if dayMeters[d][3] {
			solarDays++
		}
		t, _ := time.Parse("2006-01-02", d)
		d = t.AddDate(0, 0, 1).Format("2006-01-02")
	}
	pocMonthTotal := 0
	for _, p := range store.POCs {
		if p.Date >= start && p.Date <= displayEnd {
			pocDays++
			pocMonthTotal += p.PCS
		}
	}
	meterDays := map[int]int{}
	for _, a := range aggs {
		meterDays[a.Meter.ID] = a.Days
	}
	// Rasio + POC irisan hari lengkap yang sama.
	rCost, rPcs, rDays, rFirst, rLast, solarMissing := ratioPer1000Basis(start, curTo)
	pCost, pPcs, pDays, _, _, _ := ratioPer1000Basis(prevStart, prevTo)
	var ratioVal, ratioPrevVal any
	if rPcs > 0 {
		ratioVal = round(rCost / (float64(rPcs) / 1000))
	}
	if pPcs > 0 {
		ratioPrevVal = round(pCost / (float64(pPcs) / 1000))
	}
	totalDelta := deltaPct(total, prevTotal)
	pocDelta := deltaPct(float64(rPcs), float64(pPcs))
	var ratioDelta *float64
	if ratioVal != nil && ratioPrevVal != nil {
		ratioDelta = deltaPct(ratioVal.(float64), ratioPrevVal.(float64))
	}
	// Penggerak terbesar = selisih rupiah absolut terbesar vs basis setara.
	type penggerak struct {
		ID    int
		Name  string
		Delta float64
	}
	var driver *penggerak
	for _, a := range aggs {
		d := a.Cost - a.PrevCost
		if driver == nil || math.Abs(d) > math.Abs(driver.Delta) {
			driver = &penggerak{a.Meter.ID, meterLabelOf(a.Meter.ID), round(d)}
		}
	}
	// Anomali LPG basis pembanding: 2 hari pertama jauh di bawah pola.
	anomalyNote := ""
	{
		var first2, rest []float64
		for _, r := range store.Readings {
			if r.MeterID != 2 || r.Date < prevStart || r.Date > prevTo {
				continue
			}
			kg := r.Usage
			if r.UsageKg != nil {
				kg = *r.UsageKg
			}
			if r.Date <= prev+"-02" {
				first2 = append(first2, kg)
			} else {
				rest = append(rest, kg)
			}
		}
		if len(first2) == 2 && len(rest) >= 5 {
			avg := func(xs []float64) float64 {
				s := 0.0
				for _, x := range xs {
					s += x
				}
				return s / float64(len(xs))
			}
			if avg(rest) > 0 && avg(first2) < 0.35*avg(rest) {
				anomalyNote = fmt.Sprintf("Catatan: pemakaian LPG 1–2 %s tercatat jauh di bawah pola harian; perbandingan bulan ini ikut terpengaruh.", monthLabelID(prev))
			}
		}
	}
	// Narasi bacaan Dept Head: simpulan dulu, penggerak disebut.
	narrative := ""
	hasData := total > 0 || rPcs > 0 || pocMonthTotal > 0
	switch {
	case !hasData:
		narrative = fmt.Sprintf("Belum ada data tercatat pada %s. Laporan terisi setelah input utility dan POC hari pertama.", monthLabelID(key))
	case ratioVal != nil && ratioDelta == nil && rDays >= 3:
		narrative = fmt.Sprintf("Belum ada pembanding %s, jadi perubahan %s belum bisa dihitung. Angka di bawah adalah total tercatat %d hari lengkap.",
			monthLabelID(prev), monthLabelID(key), rDays)
	case rDays < 3 || ratioVal == nil || ratioDelta == nil:
		narrative = fmt.Sprintf("Data %s baru tercatat %d hari lengkap, belum cukup untuk dibandingkan dengan %s. Angka di bawah adalah total tercatat.",
			monthLabelID(key), rDays, monthLabelID(prev))
	default:
		sign := "+"
		if driver.Delta < 0 {
			sign = "−"
		}
		drv := fmt.Sprintf("penggerak terbesar %s (%s%s)", driver.Name, sign, rpSingkatID(driver.Delta))
		if totalDelta != nil && pocDelta != nil && *totalDelta > 0 && *ratioDelta < 0 {
			narrative = fmt.Sprintf("Biaya per 1.000 pcs %s menjadi %s. Total biaya utility %s, tetapi POC %s sehingga biaya per pcs turun; %s.",
				deltaKataID(ratioDelta), fmtRp(ratioVal.(float64)), deltaKataID(totalDelta), deltaKataID(pocDelta), drv)
		} else {
			narrative = fmt.Sprintf("Biaya per 1.000 pcs %s menjadi %s. Total biaya utility %s dan POC %s; %s.",
				deltaKataID(ratioDelta), fmtRp(ratioVal.(float64)), deltaKataID(totalDelta), deltaKataID(pocDelta), drv)
		}
	}
	if anomalyNote != "" && hasData {
		narrative += " " + anomalyNote
	}
	// Strip kelengkapan.
	strip := ""
	if utilDays >= nBasis && pocDays >= nBasis && solarDays >= nBasis {
		strip = fmt.Sprintf("Data lengkap: utility dan POC tercatat %d dari %d hari.", nBasis, nBasis)
	} else {
		strip = fmt.Sprintf("Utility tercatat %d dari %d hari · POC %d dari %d hari", utilDays, nBasis, pocDays, nBasis)
		for _, a := range aggs {
			if a.Days < nBasis {
				strip += fmt.Sprintf(" · %s baru tercatat %d dari %d hari — totalnya total tercatat, bukan pemakaian penuh",
					meterLabelOf(a.Meter.ID), a.Days, nBasis)
			}
		}
		strip += "."
	}
	// Komposisi urut biaya terbesar + pangsa + delta setara.
	sortedAggs := append([]meterAgg{}, aggs...)
	sort.Slice(sortedAggs, func(i, j int) bool { return sortedAggs[i].Cost > sortedAggs[j].Cost })
	perMeter := []map[string]any{}
	for _, a := range sortedAggs {
		usage := a.Usage
		if a.Meter.ID == 2 && a.HasKg {
			usage = a.UsageKg
		} else if a.Meter.ID != 2 {
			usage = a.Usage * multOf(a.Meter, nil)
		}
		share := 0.0
		if total > 0 {
			share = round(a.Cost / total * 100)
		}
		perMeter = append(perMeter, map[string]any{
			"meter_id": a.Meter.ID, "name": meterLabelOf(a.Meter.ID),
			"unit": satuanTampilGo(a.Meter.Unit), "usage": round(usage),
			"usage_kg": round(a.UsageKg), "usage_mmbtu": round(a.UsageMmbtu), "delta_m3": round(a.DeltaM3),
			"days": a.Days, "cost": round(a.Cost), "cost_known": a.CostKnown,
			"share_pct": share, "prev_month_cost": round(a.PrevCost),
			"prev_month_same_period_cost": round(a.PrevCost),
			"prev_days":                   a.PrevDays, "delta_pct": deltaPct(a.Cost, a.PrevCost),
			"delta_rp": round(a.Cost - a.PrevCost)})
	}
	// Tren + rincian harian bulan terpilih (1..displayEnd).
	trend := []map[string]any{}
	daily := []map[string]any{}
	recordedDays := 0
	recordedSum := 0.0
	for d := start; d <= displayEnd; {
		n := len(dayMeters[d])
		var costAny any
		status := "belum_diisi"
		if n > 0 {
			costAny = round(dayCost[d])
			status = "tercatat"
			recordedDays++
			recordedSum += dayCost[d]
		}
		var pcsAny any
		pcs := 0
		for _, p := range store.POCs {
			if p.Date == d {
				pcs = p.PCS
				pcsAny = p.PCS
			}
		}
		var ratioDay any
		if pcs > 0 && completeDay(d) {
			ratioDay = round(dayCost[d] / (float64(pcs) / 1000))
		}
		metersDay := map[string]any{}
		for _, m := range enrichedMeters() {
			var found *Reading
			for i := range store.Readings {
				if store.Readings[i].MeterID == m.ID && store.Readings[i].Date == d {
					found = &store.Readings[i]
				}
			}
			if found == nil {
				metersDay[strconv.Itoa(m.ID)] = nil
				continue
			}
			usage := found.Usage
			if m.ID == 2 && found.UsageKg != nil {
				usage = *found.UsageKg
			} else if m.ID != 2 {
				usage = found.Usage * multOf(m, found)
			}
			metersDay[strconv.Itoa(m.ID)] = map[string]any{
				"usage": round(usage), "unit": satuanTampilGo(m.Unit),
				"cost": round(costVal(*found))}
		}
		trend = append(trend, map[string]any{"date": d, "cost": costAny,
			"has_data": n > 0, "meters_recorded": n, "status": status,
			"complete": completeDay(d), "poc": pcsAny, "cost_per_1000pcs": ratioDay})
		daily = append(daily, map[string]any{"date": d, "cost": costAny,
			"meters_recorded": n, "complete": completeDay(d),
			"poc": pcsAny, "cost_per_1000pcs": ratioDay, "meters": metersDay})
		t, _ := time.Parse("2006-01-02", d)
		d = t.AddDate(0, 0, 1).Format("2006-01-02")
	}
	// Sparepart bulan terpilih + anggaran + peringkat + stok.
	sp, spCount, spUnknown, pendAmtMonth, pendCountMonth := 0.0, 0, 0, 0.0, 0
	type spAgg struct {
		Name string
		Qty  float64
		Unit string
		Amt  float64
	}
	spBy := map[string]*spAgg{}
	for _, is := range store.Issues {
		if is.Date < start || is.Date > end {
			continue
		}
		if is.Status == "APPROVED" {
			sp += is.Amount
			spCount++
			if !is.AmountKnown {
				spUnknown++
			}
			name := is.Material
			unit := ""
			for _, m := range store.Materials {
				if m.ID == is.MaterialID {
					if name == "" {
						name = m.Name
					}
					unit = satuanTampilGo(m.Unit)
				}
			}
			if name == "" {
				name = fmt.Sprintf("Material %d", is.MaterialID)
			}
			a := spBy[name]
			if a == nil {
				a = &spAgg{Name: name, Unit: unit}
				spBy[name] = a
			}
			a.Qty += is.Qty
			a.Amt += is.Amount
		}
		if isPendingIssue(is.Status) {
			pendAmtMonth += is.Amount
			pendCountMonth++
		}
	}
	topSp := []map[string]any{}
	{
		var list []*spAgg
		for _, a := range spBy {
			list = append(list, a)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Amt > list[j].Amt })
		for i, a := range list {
			if i >= 5 {
				break
			}
			share := 0.0
			if sp > 0 {
				share = round(a.Amt / sp * 100)
			}
			topSp = append(topSp, map[string]any{"rank": i + 1, "name": namaTampilGo(a.Name),
				"qty": round(a.Qty), "unit": a.Unit, "amount": round(a.Amt), "share_pct": share})
		}
	}
	active, belumHarga, included := 0, 0, 0
	stockValue := 0.0
	for _, m := range store.Materials {
		if m.Inactive {
			continue
		}
		active++
		if !priceValid(m) {
			belumHarga++
		}
		if m.Stock > 0 && priceValid(m) {
			stockValue += m.Stock * m.LastPrice
			included++
		}
	}
	// Catatan tarif berubah dalam periode.
	tariffNotes := []string{}
	for _, e := range store.Config.TariffHistory {
		if e.EffectiveFrom >= start && e.EffectiveFrom <= displayEnd {
			tariffNotes = append(tariffNotes, fmt.Sprintf("Tarif %s berubah menjadi %s mulai %s; hari sebelum tanggal itu memakai tarif sebelumnya.",
				meterLabelOf(e.MeterID), fmtRp(e.Tariff), e.EffectiveFrom))
		}
	}
	ratioLabel := fmt.Sprintf("%d hari lengkap (meter aliran + LPG + POC; Solar tidak menggugurkan)", rDays)
	if rDays == 1 {
		ratioLabel += " — belum mewakili bulan"
	} else if rDays > 1 {
		ratioLabel += fmt.Sprintf(", tanggal %s–%s", rFirst, rLast)
	}
	// Baris ekspor = urutan layar. Hari kosong = sel kosong (CSV/XLSX);
	// PDF mengubahnya menjadi "belum diisi" di handler ekspor.
	rows = [][]string{
		{"Basis perbandingan", basisLabel},
		{"Bacaan", narrative},
		{"Kelengkapan", strip},
		{"Biaya per 1.000 pcs", func() string {
			if ratioVal == nil {
				return "belum bisa dihitung"
			}
			return fmtRp(ratioVal.(float64))
		}(), deltaKataID(ratioDelta), ratioLabel},
		{"Total biaya utility tercatat", fmtRp(total), deltaKataID(totalDelta)},
		{"POC basis irisan (pcs)", fmtNum(float64(rPcs)), deltaKataID(pocDelta)},
		{},
		{"Komposisi biaya per meter", "Pemakaian", "Satuan", "Biaya", "Pangsa", "Hari tercatat", "Biaya pembanding", "Perubahan (basis setara)"},
	}
	for _, m := range perMeter {
		usageTxt := fmtNum(m["usage"].(float64))
		if m["meter_id"].(int) == 2 {
			usageTxt += fmt.Sprintf(" kg · %s Mmbtu", fmtNum(m["usage_mmbtu"].(float64)))
		}
		dTxt := ""
		if d, ok := m["delta_pct"].(*float64); ok && d != nil {
			dTxt = deltaKataID(d)
		}
		rows = append(rows, []string{m["name"].(string), usageTxt, m["unit"].(string),
			fmtRp(m["cost"].(float64)), pct1ID(m["share_pct"].(float64)),
			fmt.Sprintf("%d dari %d hari", m["days"].(int), nBasis),
			fmtRp(m["prev_month_cost"].(float64)), dTxt})
	}
	for _, note := range tariffNotes {
		rows = append(rows, []string{"Catatan tarif", note})
	}
	rows = append(rows, []string{}, []string{"Biaya utility per hari", "Tanggal", "Biaya utility", "POC (pcs)", "Rp/1.000 pcs"})
	for _, t := range trend {
		costTxt, pocTxt, ratioTxt := "", "", ""
		if t["cost"] != nil {
			costTxt = fmtRp(t["cost"].(float64))
		}
		if t["poc"] != nil {
			pocTxt = fmtNum(float64(t["poc"].(int)))
		}
		if t["cost_per_1000pcs"] != nil {
			ratioTxt = fmtRp(t["cost_per_1000pcs"].(float64))
		}
		rows = append(rows, []string{"", t["date"].(string), costTxt, pocTxt, ratioTxt})
	}
	budget := budgetView(key, sp, pendAmtMonth)
	budgetTxt := "Anggaran bulanan belum diatur; angka di atas adalah total pengambilan & pemakaian disetujui."
	if budget["monthly_budget"] != nil {
		if budget["status"] == "melebihi" {
			budgetTxt = fmt.Sprintf("Melewati anggaran sebesar %s dari %s.",
				fmtRp(sp-budget["monthly_budget"].(float64)), fmtRp(budget["monthly_budget"].(float64)))
		} else {
			budgetTxt = fmt.Sprintf("Terpakai %s dari anggaran %s %s — sisa %s.",
				pct1ID(budget["pct_used"].(float64)), monthLabelID(key),
				fmtRp(budget["monthly_budget"].(float64)), fmtRp(budget["remaining"].(float64)))
		}
	}
	rows = append(rows, []string{},
		[]string{"Sparepart — pengambilan & pemakaian disetujui " + monthLabelID(key), fmtRp(sp), fmt.Sprintf("%d transaksi", spCount)},
		[]string{"Anggaran", budgetTxt})
	for _, t := range topSp {
		rows = append(rows, []string{fmt.Sprintf("%d. %s", t["rank"].(int), t["name"].(string)),
			fmt.Sprintf("%s %s", fmtNum(t["qty"].(float64)), t["unit"].(string)),
			fmtRp(t["amount"].(float64)), fmtNum(math.Round(t["share_pct"].(float64))) + "% dari total"})
	}
	rows = append(rows,
		[]string{"Nilai stok", fmtRp(stockValue),
			fmt.Sprintf("dari %d dari %d material aktif berharga valid; %d material harganya belum ditetapkan", included, active, belumHarga)},
		[]string{"Pengambilan & pemakaian belum bernilai", fmt.Sprintf("%d transaksi belum bernilai dan tidak masuk total di atas", spUnknown)})

	summary["month"] = key
	summary["month_label"] = monthLabelID(key)
	summary["is_current_month"] = isCurrent
	summary["display_from"] = start
	summary["display_to"] = displayEnd
	summary["basis_label"] = basisLabel
	summary["narrative"] = narrative
	summary["anomaly_note"] = anomalyNote
	summary["completeness"] = map[string]any{
		"basis_days": nBasis, "utility_days": utilDays, "poc_days": pocDays,
		"solar_days": solarDays, "meter_days": meterDays, "strip": strip}
	summary["total_utility_cost"] = round(total)
	summary["total_utility_label"] = "Total biaya utility tercatat"
	if utilDays >= nBasis && solarDays >= nBasis {
		summary["total_utility_label"] = "Total biaya utility"
	}
	summary["prev_month_total_utility_cost"] = round(prevTotal)
	summary["prev_month_same_period_total_utility_cost"] = round(prevTotal)
	summary["current_range_total_utility_cost"] = round(total)
	summary["compare_basis"] = basis
	summary["comparison_label"] = basisLabel
	summary["delta_pct"] = totalDelta
	summary["poc_basis_pcs"] = rPcs
	summary["poc_prev_basis_pcs"] = pPcs
	summary["poc_delta_pct"] = pocDelta
	summary["poc_total_pcs"] = pocMonthTotal
	summary["cost_per_1000pcs"] = ratioVal
	summary["cost_per_1000pcs_prev_comparable"] = ratioPrevVal
	summary["cost_per_1000pcs_delta_pct"] = ratioDelta
	summary["ratio_basis"] = map[string]any{"complete_days_only": true,
		"solar_not_required": true, "days_used": rDays,
		"solar_missing_days": solarMissing,
		"utility_cost":       rCost, "poc_pcs": rPcs, "from": rFirst, "to": rLast,
		"label": ratioLabel, "prev_days_used": pDays}
	if driver != nil {
		summary["driver"] = map[string]any{"meter_id": driver.ID,
			"name": driver.Name, "delta_rp": driver.Delta}
	}
	summary["meters"] = perMeter
	summary["trend_daily"] = trend
	summary["daily_detail"] = daily
	summary["trend_recorded_days"] = recordedDays
	summary["trend_recorded_sum"] = round(recordedSum)
	summary["sparepart_approved_cost"] = round(sp)
	summary["sparepart_approved_count"] = spCount
	summary["sparepart_amount_unknown_approved_month"] = spUnknown
	summary["sparepart_pending_month_count"] = pendCountMonth
	summary["sparepart_pending_month_amount"] = round(pendAmtMonth)
	summary["sparepart_top"] = topSp
	summary["sparepart_budget"] = budget
	summary["sparepart_budget_text"] = budgetTxt
	summary["stock_value"] = round(stockValue)
	summary["stock_value_basis"] = map[string]any{"included_materials": included,
		"active_materials": active, "excluded_price_unset": belumHarga,
		"label": "hanya material aktif berstok positif dengan harga satuan valid"}
	summary["tariff_notes"] = tariffNotes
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

// ---- v1.17.0 Export Form EG-001 (ISO) ----
// Struktur persis template owner FORM_EG-001_5_srrp.xlsx: satu sheet
// EG-001-1, kop PT + Nomor EG-001/Revisi 01/Tanggal Berlaku 1 Maret 2022,
// judul Form Permintaan & Penggunaan Spare Part, Tanggal + Plant
// Banjarmasin, blok Permintaan (C-I) dan Penggunaan (J-P) berdampingan,
// Keterangan (Q), 13 baris data (11-23), note retur, tanda tangan
// Dibuat Oleh / Diperiksa-Disetujui Oleh, landscape A4 skala 67%.
// Dihasilkan ulang stdlib (zip+xml) TANPA external link/defined name
// rusak/absPath dari berkas asal. v1.19.0: satu form satu hari,
// transaksi APPROVED tanggal terpilih; >13 baris = sheet EG-001-2 dst
// dengan kop tanggal sama (spec qa/eg001-daily/spec.md).
type egCell struct {
	val   string
	num   *float64
	font  int    // 1=10, 2=10 bold, 3=14 bold, 4=10 italic
	align int    // 0 kiri, 1 tengah wrap, 2 kiri wrap, 3 kanan
	edges [4]int // kiri,kanan,atas,bawah: 0 none,1 thin,2 medium
}

func eg001SheetXML(cells map[string]egCell, styleIdx map[string]int, styles *[]string) string {
	colLetter := func(n int) string {
		s := ""
		for n > 0 {
			n--
			s = string(rune('A'+n%26)) + s
			n /= 26
		}
		return s
	}
	styleFor := func(c egCell) int {
		key := fmt.Sprintf("%d|%d|%v", c.font, c.align, c.edges)
		if idx, ok := styleIdx[key]; ok {
			return idx
		}
		borderStyle := func(v int) string {
			switch v {
			case 1:
				return `<left style="thin"><color auto="1"/></left>`
			case 2:
				return `<left style="medium"><color auto="1"/></left>`
			}
			return `<left/>`
		}
		_ = borderStyle
		idx := len(*styles) + 1 // indeks 0 = gaya Normal bawaan
		styleIdx[key] = idx
		*styles = append(*styles, key)
		return idx
	}
	widths := []float64{4.3046875, 3.765625, 15.73828125, 11.296875, 36.72265625,
		4.3046875, 4.16796875, 13.85546875, 14.390625, 15.73828125, 4.83984375,
		36.72265625, 4.3046875, 4.16796875, 7.53125, 10.89453125, 15.73828125, 3.765625}
	heights := map[int]float64{1: 15, 6: 18.75, 8: 15, 10: 26.25, 27: 15, 28: 15, 29: 15, 31: 15}
	for row := 11; row <= 23; row++ {
		heights[row] = 45 // nama + kode unik L1 tidak terpotong
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>` +
		`<dimension ref="B1:R31"/>` +
		`<sheetViews><sheetView showGridLines="0" workbookViewId="0"/></sheetViews>` +
		`<sheetFormatPr defaultColWidth="23.13671875" defaultRowHeight="14.25"/><cols>`)
	for i, wd := range widths {
		fmt.Fprintf(&b, `<col min="%d" max="%d" width="%v" customWidth="1"/>`, i+1, i+1, wd)
	}
	b.WriteString(`</cols><sheetData>`)
	// Kumpulkan sel per baris agar urutan XML sah.
	byRow := map[int][]string{}
	for ref := range cells {
		row := 0
		for _, ch := range ref {
			if ch >= '0' && ch <= '9' {
				row = row*10 + int(ch-'0')
			}
		}
		byRow[row] = append(byRow[row], ref)
	}
	for row := 1; row <= 31; row++ {
		ht := ""
		if h, ok := heights[row]; ok {
			ht = fmt.Sprintf(` ht="%v" customHeight="1"`, h)
		}
		fmt.Fprintf(&b, `<row r="%d"%s>`, row, ht)
		refs := byRow[row]
		sort.Slice(refs, func(i, j int) bool {
			ci, cj := 0, 0
			for _, ch := range refs[i] {
				if ch >= 'A' && ch <= 'Z' {
					ci = ci*26 + int(ch-'A'+1)
				}
			}
			for _, ch := range refs[j] {
				if ch >= 'A' && ch <= 'Z' {
					cj = cj*26 + int(ch-'A'+1)
				}
			}
			return ci < cj
		})
		for _, ref := range refs {
			c := cells[ref]
			si := styleFor(c)
			if c.num != nil {
				fmt.Fprintf(&b, `<c r="%s" s="%d"><v>%v</v></c>`, ref, si, *c.num)
			} else if c.val != "" {
				fmt.Fprintf(&b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`,
					ref, si, xmlEsc(c.val))
			} else {
				fmt.Fprintf(&b, `<c r="%s" s="%d"/>`, ref, si)
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>` +
		`<mergeCells count="14">` +
		`<mergeCell ref="O3:P3"/><mergeCell ref="O4:P4"/><mergeCell ref="O5:P5"/>` +
		`<mergeCell ref="C6:Q6"/><mergeCell ref="C9:I9"/><mergeCell ref="J9:P9"/>` +
		`<mergeCell ref="Q9:Q10"/><mergeCell ref="C26:D26"/><mergeCell ref="H26:J26"/>` +
		`<mergeCell ref="M26:P26"/><mergeCell ref="H30:J30"/><mergeCell ref="M30:P30"/>` +
		`<mergeCell ref="C27:D29"/><mergeCell ref="M27:P29"/>` +
		`</mergeCells>` +
		`<pageMargins left="0.25" right="0.25" top="0.75" bottom="0.75" header="0.3" footer="0.3"/>` +
		`<pageSetup paperSize="9" orientation="landscape" scale="67"/>` +
		`</worksheet>`)
	_ = colLetter
	return b.String()
}

func eg001Cells(periodLabel string, rows []egRow, dibuat, diperiksa string) map[string]egCell {
	cells := map[string]egCell{}
	set := func(ref, val string, font, align int, edges [4]int) {
		cells[ref] = egCell{val: val, font: font, align: align, edges: edges}
	}
	none := [4]int{}
	// Bingkai luar medium B1:R31.
	for col := 2; col <= 18; col++ {
		letter := string(rune('A' + col - 1))
		e := none
		e[2] = 2
		if col == 2 {
			e[0] = 2
		}
		if col == 18 {
			e[1] = 2
		}
		cells[letter+"1"] = egCell{font: 1, edges: e}
		e2 := none
		e2[3] = 2
		if col == 2 {
			e2[0] = 2
		}
		if col == 18 {
			e2[1] = 2
		}
		cells[letter+"31"] = egCell{font: 1, edges: e2}
	}
	for row := 2; row <= 30; row++ {
		cells[fmt.Sprintf("B%d", row)] = egCell{font: 1, edges: [4]int{2, 0, 0, 0}}
		cells[fmt.Sprintf("R%d", row)] = egCell{font: 1, edges: [4]int{0, 2, 0, 0}}
	}
	set("C2", "PT. Nippon Indosari Corpindo,Tbk", 2, 0, none)
	set("O3", "Nomor", 1, 0, none)
	set("Q3", ": EG-001", 1, 0, none)
	set("O4", "Revisi", 1, 0, none)
	set("Q4", ": 01", 1, 0, none)
	set("O5", "Tanggal Berlaku", 1, 0, none)
	set("Q5", ": 1 Maret 2022", 1, 0, none)
	set("C6", "Form Permintaan &  Penggunaan Spare Part", 3, 1, none)
	set("C7", "Tanggal               :", 1, 0, none)
	set("D7", periodLabel, 1, 0, none)
	set("C8", "Plant                     :", 1, 0, none)
	set("D8", "Banjarmasin", 1, 0, none)
	// Blok tabel C9:Q23, grid thin, tepi luar medium.
	tableCell := func(col, row int, val string, font, align int, num *float64) {
		letter := string(rune('A' + col - 1))
		e := [4]int{1, 1, 1, 1}
		if col == 3 {
			e[0] = 2
		}
		if col == 17 {
			e[1] = 2
		}
		if row == 9 {
			e[2] = 2
		}
		if row == 23 {
			e[3] = 2
		}
		cells[fmt.Sprintf("%s%d", letter, row)] = egCell{val: val, num: num, font: font, align: align, edges: e}
	}
	for col := 3; col <= 17; col++ {
		tableCell(col, 9, "", 2, 1, nil)
		tableCell(col, 10, "", 2, 1, nil)
		for row := 11; row <= 23; row++ {
			tableCell(col, row, "", 1, 2, nil)
		}
	}
	setTable := func(ref, val string) {
		c := cells[ref]
		c.val = val
		cells[ref] = c
	}
	setTable("C9", "Permintaan Spare Part")
	setTable("J9", "Penggunaan Spare Part")
	setTable("Q9", "Keterangan")
	headers := map[string]string{
		"C10": "Mesin", "D10": "Line", "E10": "Nama Spare Part", "F10": "Qty",
		"G10": "Sat", "H10": "Paraf Pemberi (Spare Part)",
		"I10": "Paraf Penerima (Engineering)", "J10": "Mesin", "K10": "Line",
		"L10": "Nama Spare Part", "M10": "Qty", "N10": "Sat",
		"O10": "Waktu (Jam)", "P10": "Paraf User (Produksi)",
	}
	for ref, val := range headers {
		setTable(ref, val)
	}
	for i, r := range rows {
		if i >= 13 {
			break
		}
		row := 11 + i
		qty := r.Qty
		put := func(col int, val string, align int, num *float64) {
			letter := string(rune('A' + col - 1))
			ref := fmt.Sprintf("%s%d", letter, row)
			c := cells[ref]
			c.val, c.align, c.num = val, align, num
			if col == 8 || col == 9 || col == 16 {
				c.font = 5 // paraf elektronik 8pt agar nama+waktu muat
			}
			cells[ref] = c
		}
		put(3, r.Machine, 2, nil)
		put(4, lineLabelGo(r.Line), 1, nil)
		put(5, r.Material, 2, nil)
		put(6, "", 1, &qty)
		put(7, r.Unit, 1, nil)
		put(8, r.Giver, 2, nil)
		put(9, r.Receiver, 2, nil)
		put(10, r.Machine, 2, nil)
		put(11, lineLabelGo(r.Line), 1, nil)
		put(12, r.Material, 2, nil)
		put(13, "", 1, &qty)
		put(14, r.Unit, 1, nil)
		put(15, r.Time, 1, nil)
		put(16, r.User, 2, nil)
		put(17, r.Note, 2, nil)
	}
	set("C24", "Note : Apabila ada sisa/selisih lebih jumlah spare part, maka WAJIB di retur/kembalikan ke gudang Spare part", 4, 0, none)
	set("C25", "\u2713 = paraf QR tercatat di ESS. Pindai QR di sheet Verifikasi QR untuk memeriksa keaslian.", 4, 0, none)
	set("C26", "Dibuat Oleh", 1, 1, none)
	set("M26", "Diperiksa/Disetujui Oleh", 1, 1, none)
	// v1.19.0 paraf elektronik: nama + tanggal/waktu tercatat sistem.
	if dibuat != "" {
		set("C27", dibuat, 5, 1, none)
	}
	if diperiksa != "" {
		set("M27", diperiksa, 5, 1, none)
	}
	set("C30", "(L1 Shift Leader)", 1, 0, none)
	set("M30", "(L2 SPV / Section Head)", 1, 0, none)
	return cells
}

type egRow struct {
	Machine, Line, Material, Unit, Giver, Receiver, Time, User, Note string
	Qty                                                              float64
	// v1.20.0 kode unik L1/L2 untuk sheet Verifikasi QR.
	L1Name, L1Code, L1At, L2Name, L2Code, L2At string
}

// egVerifikasiSheet: sheet QR per transaksi. QR L1/L2 membuka halaman
// verifikasi kode unik itu; teks kode tetap tercetak bila QR gagal.
func egVerifikasiSheet(periodLabel string, rows []egRow) (string, [][]byte, string) {
	images := [][]byte{}
	type anchor struct{ col, row, img int }
	anchors := []anchor{}
	cell := func(ref, val string) string {
		return `<c r="` + ref + `" t="inlineStr"><is><t xml:space="preserve">` + xmlEsc(val) + `</t></is></c>`
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>` +
		`<sheetViews><sheetView showGridLines="0" workbookViewId="0"/></sheetViews>` +
		`<cols><col min="1" max="1" width="38" customWidth="1"/>` +
		`<col min="2" max="2" width="32" customWidth="1"/>` +
		`<col min="3" max="3" width="24" customWidth="1"/>` +
		`<col min="4" max="4" width="32" customWidth="1"/>` +
		`<col min="5" max="5" width="24" customWidth="1"/></cols><sheetData>`)
	b.WriteString(`<row r="1" ht="22" customHeight="1">` +
		cell("A1", "Verifikasi QR Form EG-001 — "+periodLabel) + `</row>`)
	b.WriteString(`<row r="2" ht="30" customHeight="1">` +
		cell("A2", "Pindai QR L1 Shift Leader / L2 SPV untuk memeriksa keaslian. Kode unik berbeda tiap approval dan tercatat di ESS.") + `</row>`)
	b.WriteString(`<row r="3">` + cell("A3", "Material") + cell("B3", "L1 Shift Leader") +
		cell("C3", "QR L1") + cell("D3", "L2 SPV") + cell("E3", "QR L2") + `</row>`)
	if len(rows) == 0 {
		b.WriteString(`<row r="4">` + cell("A4", "Belum ada transaksi disetujui L2 pada tanggal ini.") + `</row>`)
	}
	for i, r := range rows {
		row := 4 + i
		l1 := "Belum tercatat (data lama)"
		if r.L1Code != "" {
			l1 = r.L1Name + "\n" + r.L1Code + "\n" + waktuParafID(r.L1At)
		}
		l2 := "Belum tercatat (data lama)"
		if r.L2Code != "" {
			l2 = r.L2Name + "\n" + r.L2Code + "\n" + waktuParafID(r.L2At)
		}
		fmt.Fprintf(&b, `<row r="%d" ht="112" customHeight="1">`, row)
		b.WriteString(cell(fmt.Sprintf("A%d", row), r.Material+"\n"+fmtNum(r.Qty)+" "+r.Unit+"\n"+r.Machine+", "+lineLabelGo(r.Line)))
		b.WriteString(cell(fmt.Sprintf("B%d", row), l1))
		b.WriteString(cell(fmt.Sprintf("D%d", row), l2))
		b.WriteString(`</row>`)
		for _, q := range []struct {
			code string
			col  int
		}{{r.L1Code, 2}, {r.L2Code, 4}} {
			if q.code == "" {
				continue
			}
			png, err := qrPNG(approvalVerifyURL(q.code), 6)
			if err != nil {
				continue
			}
			images = append(images, png)
			anchors = append(anchors, anchor{q.col, row - 1, len(images)})
		}
	}
	b.WriteString(`</sheetData>`)
	if len(images) > 0 {
		b.WriteString(`<drawing r:id="rId1"/>`)
	}
	b.WriteString(`<pageSetup paperSize="9" orientation="landscape" fitToWidth="1" fitToHeight="0"/></worksheet>`)
	var d strings.Builder
	d.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" ` +
		`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	for _, a := range anchors {
		fmt.Fprintf(&d, `<xdr:oneCellAnchor><xdr:from><xdr:col>%d</xdr:col><xdr:colOff>95250</xdr:colOff>`+
			`<xdr:row>%d</xdr:row><xdr:rowOff>47625</xdr:rowOff></xdr:from>`+
			`<xdr:ext cx="1333500" cy="1333500"/><xdr:pic><xdr:nvPicPr>`+
			`<xdr:cNvPr id="%d" name="QR %d"/><xdr:cNvPicPr/></xdr:nvPicPr>`+
			`<xdr:blipFill><a:blip r:embed="rId%d"/><a:stretch><a:fillRect/></a:stretch></xdr:blipFill>`+
			`<xdr:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="1333500" cy="1333500"/></a:xfrm>`+
			`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`,
			a.col, a.row, a.img+1, a.img, a.img)
	}
	d.WriteString(`</xdr:wsDr>`)
	return b.String(), images, d.String()
}

func eg001Workbook(periodLabel string, rows []egRow, dibuat, diperiksa string) []byte {
	pages := (len(rows) + 12) / 13
	if pages == 0 {
		pages = 1
	}
	styleIdx := map[string]int{}
	styleKeys := []string{}
	sheets := []string{}
	for pg := 0; pg < pages; pg++ {
		start, end := pg*13, pg*13+13
		if end > len(rows) {
			end = len(rows)
		}
		sheets = append(sheets, eg001SheetXML(eg001Cells(periodLabel, rows[start:end], dibuat, diperiksa), styleIdx, &styleKeys))
	}
	// styles.xml dari kunci gaya yang benar-benar dipakai.
	edgeXML := func(tag string, v int) string {
		switch v {
		case 1:
			return `<` + tag + ` style="thin"><color auto="1"/></` + tag + `>`
		case 2:
			return `<` + tag + ` style="medium"><color auto="1"/></` + tag + `>`
		}
		return `<` + tag + `/>`
	}
	var borders, xfs strings.Builder
	xfs.WriteString(`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`)
	borders.WriteString(`<border><left/><right/><top/><bottom/><diagonal/></border>`)
	// styleIdx nilai 0 = xf bawaan; geser semua +1 saat menulis sel tidak
	// mungkin (sudah tertulis), jadi kunci pertama memakai indeks 0 dan
	// xf pertama adalah gaya itu, bukan bawaan. Bangun ulang urutan:
	borders.Reset()
	xfs.Reset()
	borders.WriteString(`<border><left/><right/><top/><bottom/><diagonal/></border>`)
	xfs.WriteString(`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`)
	for _, key := range styleKeys {
		var font, align int
		var e [4]int
		fmt.Sscanf(key, "%d|%d|[%d %d %d %d]", &font, &align, &e[0], &e[1], &e[2], &e[3])
		borders.WriteString(`<border>` + edgeXML("left", e[0]) + edgeXML("right", e[1]) +
			edgeXML("top", e[2]) + edgeXML("bottom", e[3]) + `<diagonal/></border>`)
		borderID := 0
		for i, k := range styleKeys {
			if k == key {
				borderID = i + 1
				break
			}
		}
		alignXML := ""
		switch align {
		case 1:
			alignXML = `<alignment horizontal="center" vertical="center" wrapText="1"/>`
		case 2:
			alignXML = `<alignment vertical="center" wrapText="1"/>`
		case 3:
			alignXML = `<alignment horizontal="right" vertical="center"/>`
		default:
			alignXML = `<alignment vertical="center"/>`
		}
		fmt.Fprintf(&xfs, `<xf numFmtId="0" fontId="%d" fillId="0" borderId="%d" xfId="0" applyFont="1" applyBorder="1" applyAlignment="1">%s</xf>`,
			font, borderID, alignXML)
	}
	if len(styleKeys) == 0 {
		borders.WriteString(`<border><left/><right/><top/><bottom/><diagonal/></border>`)
		xfs.WriteString(`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`)
	}
	stylesXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<fonts count="6">` +
		`<font><sz val="11"/><name val="Calibri"/></font>` +
		`<font><sz val="10"/><name val="Calibri"/></font>` +
		`<font><b/><sz val="10"/><name val="Calibri"/></font>` +
		`<font><b/><sz val="14"/><name val="Calibri"/></font>` +
		`<font><i/><sz val="10"/><name val="Calibri"/></font>` +
		`<font><sz val="8"/><name val="Calibri"/></font></fonts>` +
		`<fills count="2"><fill><patternFill patternType="none"/></fill>` +
		`<fill><patternFill patternType="gray125"/></fill></fills>` +
		fmt.Sprintf(`<borders count="%d">%s</borders>`, len(styleKeys)+1, borders.String()) +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		fmt.Sprintf(`<cellXfs count="%d">%s</cellXfs>`, len(styleKeys)+1, xfs.String()) +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
	verSheet, verImages, verDrawing := egVerifikasiSheet(periodLabel, rows)
	sheets = append(sheets, verSheet)
	var workbook, rels, contentTypes, defined strings.Builder
	workbook.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	rels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	contentTypes.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Default Extension="png" ContentType="image/png"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for i := range sheets {
		name := fmt.Sprintf("EG-001-%d", i+1)
		if i == len(sheets)-1 {
			name = "Verifikasi QR"
		}
		fmt.Fprintf(&workbook, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, name, i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
		fmt.Fprintf(&contentTypes, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
		if i < len(sheets)-1 {
			fmt.Fprintf(&defined, `<definedName name="_xlnm.Print_Area" localSheetId="%d">'EG-001-%d'!$B$1:$R$31</definedName>`, i, i+1)
		}
	}
	if len(verImages) > 0 {
		contentTypes.WriteString(`<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>`)
	}
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(sheets)+1)
	rels.WriteString(`</Relationships>`)
	contentTypes.WriteString(`</Types>`)
	workbook.WriteString(`</sheets><definedNames>` + defined.String() + `</definedNames></workbook>`)
	files := map[string][]byte{
		"[Content_Types].xml":        []byte(contentTypes.String()),
		"_rels/.rels":                []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`),
		"xl/workbook.xml":            []byte(workbook.String()),
		"xl/_rels/workbook.xml.rels": []byte(rels.String()),
		"xl/styles.xml":              []byte(stylesXML),
	}
	names := []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml"}
	for i, sh := range sheets {
		name := fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)
		files[name] = []byte(sh)
		names = append(names, name)
	}
	if len(verImages) > 0 {
		verIdx := len(sheets)
		relName := fmt.Sprintf("xl/worksheets/_rels/sheet%d.xml.rels", verIdx)
		files[relName] = []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/></Relationships>`)
		names = append(names, relName)
		files["xl/drawings/drawing1.xml"] = []byte(verDrawing)
		names = append(names, "xl/drawings/drawing1.xml")
		var drels strings.Builder
		drels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
		for i, img := range verImages {
			fmt.Fprintf(&drels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="../media/image%d.png"/>`, i+1, i+1)
			name := fmt.Sprintf("xl/media/image%d.png", i+1)
			files[name] = img
			names = append(names, name)
		}
		drels.WriteString(`</Relationships>`)
		files["xl/drawings/_rels/drawing1.xml.rels"] = []byte(drels.String())
		names = append(names, "xl/drawings/_rels/drawing1.xml.rels")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		fw, _ := zw.Create(name)
		fw.Write(files[name])
	}
	zw.Close()
	return buf.Bytes()
}

// dateLabelID: "2026-12-14" -> "14 Desember 2026" (kop form EG-001).
func dateLabelID(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d %s %d", t.Day(), bulanPanjangID[int(t.Month())-1], t.Year())
}

// satuanEG001: satuan form resmi seperti contoh owner (Pcs/Liter/Roll),
// bukan normalisasi layar (pcs). Kode master dipetakan, sisanya apa adanya.
func satuanEG001(u string) string {
	switch strings.ToLower(strings.TrimSpace(u)) {
	case "pcs", "pc":
		return "Pcs"
	case "l", "liter", "ltr":
		return "Liter"
	case "rol", "roll":
		return "Roll"
	case "m", "meter":
		return "Meter"
	case "pak", "pack":
		return "Pack"
	case "un", "unit":
		return "Unit"
	case "set":
		return "Set"
	case "kg":
		return "Kg"
	}
	return strings.TrimSpace(u)
}

// parafElektronik: nama + penanda paraf elektronik beserta waktunya.
func parafElektronik(nama, waktu string) string {
	if nama == "" {
		return ""
	}
	if waktu == "" {
		return nama
	}
	return nama + "\n\u2713 " + waktu
}

// waktuParafID: approved_at ISO -> "14-12-2026 15:40".
func waktuParafID(iso string) string {
	if len(iso) < 16 {
		return ""
	}
	t, err := time.Parse("2006-01-02", iso[:10])
	if err != nil {
		return ""
	}
	return t.Format("02-01-2006") + " " + iso[11:16]
}


// gasReportHandler: export bulanan meniru REPORT PEMAKAIAN GAS kertas
// owner: Tanggal, Line, Tabung, Meteran Start/End, Pressure, kondisi
// tabung/selang Line A 1-10 + Line B 1-10, Paraf OP.
func gasReportHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	if _, ok := auth(w, r); !ok {
		return
	}
	month := r.URL.Query().Get("month")
	t0, err := time.Parse("2006-01", month)
	if err != nil {
		errJSON(w, 400, "Bulan harus format YYYY-MM, contoh 2026-12.")
		return
	}
	mu.Lock()
	byDate := map[string]Reading{}
	names := map[string]string{}
	for _, a := range store.Users {
		names[a.Username] = a.Name
	}
	for _, rd := range store.Readings {
		if rd.MeterID == 2 && strings.HasPrefix(rd.Date, month) {
			byDate[rd.Date] = rd
		}
	}
	mu.Unlock()
	bulanID := []string{"JAN", "FEB", "MAR", "APR", "MEI", "JUN", "JUL", "AGU", "SEP", "OKT", "NOV", "DES"}
	rows := [][]string{
		{"REPORT PEMAKAIAN GAS"},
		{"PRIOD " + bulanID[int(t0.Month())-1] + " " + t0.Format("2006")},
		{"PT. NIPPON INDOSARI CORPINDO"},
		{},
	}
	hdr := []string{"Tanggal", "Line", "Tabung", "Meteran gas (M3) Start", "Meteran gas (M3) End", "Pressure (BAR)"}
	for i := 1; i <= 10; i++ {
		hdr = append(hdr, fmt.Sprintf("Line A %d", i))
	}
	for i := 1; i <= 10; i++ {
		hdr = append(hdr, fmt.Sprintf("Line B %d", i))
	}
	hdr = append(hdr, "Paraf OP", "Pemakaian (kg)")
	rows = append(rows, hdr)
	sym := func(c []string, i int) string {
		if i >= len(c) {
			return ""
		}
		switch c[i] {
		case "ok":
			return "✓"
		case "x":
			return "x"
		case "-":
			return "-"
		}
		return ""
	}
	days := t0.AddDate(0, 1, -1).Day()
	for d := 1; d <= days; d++ {
		date := fmt.Sprintf("%s-%02d", month, d)
		row := []string{fmt.Sprintf("%d-%s", d, strings.Title(strings.ToLower(bulanID[int(t0.Month())-1])))}
		rd, ada := byDate[date]
		if !ada {
			rows = append(rows, row)
			continue
		}
		row = append(row, rd.GasLine)
		if rd.GasTubes != nil {
			row = append(row, strconv.Itoa(*rd.GasTubes))
		} else {
			row = append(row, "")
		}
		if rd.MeterStart != nil {
			row = append(row, fmtNum(*rd.MeterStart))
		} else {
			row = append(row, "")
		}
		if rd.MeterEnd != nil {
			row = append(row, fmtNum(*rd.MeterEnd))
		} else {
			row = append(row, "")
		}
		if rd.GasPressure != nil {
			row = append(row, fmtNum(*rd.GasPressure))
		} else {
			row = append(row, "")
		}
		for i := 0; i < 10; i++ {
			row = append(row, sym(rd.GasCondA, i))
		}
		for i := 0; i < 10; i++ {
			row = append(row, sym(rd.GasCondB, i))
		}
		op := rd.GasOpName
		if op == "" {
			op = names[rd.CreatedBy]
		}
		kg := ""
		if rd.UsageKg != nil {
			kg = fmtNum(*rd.UsageKg)
		} else if rd.Usage != 0 {
			kg = fmtNum(rd.Usage)
		}
		row = append(row, op, kg)
		rows = append(rows, row)
	}
	rows = append(rows, []string{}, []string{"✓", "Kondisi ok / isi"}, []string{"x", "Kondisi bocor / rusak"}, []string{"-", "Kosong"})
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=REPORT-PEMAKAIAN-GAS_"+month+".xlsx")
	w.Write(xlsxBytes("Report Pemakaian Gas "+month, rows))
}

func eg001Handler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	// Satu form = satu hari (spec EG-001 harian §6). Parameter bulan
	// lama tidak lagi mengekspor sebulan; jawab galat yang jelas.
	date := r.URL.Query().Get("date")
	if _, err := time.Parse("2006-01-02", date); err != nil {
		errJSON(w, 400, "Tanggal harus format YYYY-MM-DD, contoh 2026-12-14.")
		return
	}
	mu.Lock()
	materials := map[int]Material{}
	for _, m := range store.Materials {
		materials[m.ID] = m
	}
	namaAkun := map[string]string{}
	for _, a := range store.Users {
		n := strings.TrimSpace(a.Name)
		if n == "" {
			n = a.Username
		}
		namaAkun[a.Username] = n
	}
	issues := []Issue{}
	for _, is := range store.Issues {
		if is.Status == "APPROVED" && is.Date == date {
			issues = append(issues, is)
		}
	}
	mu.Unlock()
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Time != issues[j].Time {
			return issues[i].Time < issues[j].Time
		}
		return issues[i].ID < issues[j].ID
	})
	rows := []egRow{}
	penyetuju := []string{}
	seenPenyetuju := map[string]bool{}
	penyetujuL1 := []string{}
	seenL1 := map[string]bool{}
	parafTerakhir := ""
	parafL1Terakhir := ""
	for _, is := range issues {
		m := materials[is.MaterialID]
		// Nama: kode langsung menempel nama, tanpa pemisah (contoh owner).
		namaMat := namaTampilGo(is.Material)
		if namaMat == "" {
			namaMat = namaTampilGo(m.Name)
		}
		if m.Code != "" && !strings.HasPrefix(strings.ToUpper(namaMat), strings.ToUpper(m.Code)) {
			namaMat = m.Code + namaMat
		}
		// Penerima = pengambil dari akun login; data lama bukan akun
		// dicetak apa adanya bila itu satu-satunya catatan (§4.3).
		penerima, penerimaAkun := namaAkun[is.RequestedBy]
		if !penerimaAkun {
			penerima = is.Receiver
		}
		parafPenerima := penerima
		if penerimaAkun && penerima != "" {
			waktu := waktuParafID(is.Date + "T" + is.Time)
			if is.Time == "" {
				waktu = waktuParafID(is.Date + "T00:00")[:10]
			}
			parafPenerima = parafElektronik(penerima, waktu)
		}
		// v1.20.0 kolom Paraf Pemberi = L1 Shift Leader + kode unik;
		// L2 SPV di footer Diperiksa + sheet Verifikasi QR. Data lama
		// tanpa L1: kolom dikosongkan jujur, tidak dikarang.
		pemberi := is.L1ByName
		if pemberi == "" {
			pemberi = namaAkun[is.L1By]
		}
		parafPemberi := pemberi
		if is.L1Code != "" {
			parafPemberi += "\n\u2713 " + is.L1Code
		} else if pemberi != "" {
			parafPemberi = parafElektronik(pemberi, waktuParafID(is.L1At))
		}
		l2Nama := is.ApprovedByName
		if l2Nama == "" {
			l2Nama = namaAkun[is.ApprovedBy]
		}
		if pemberi != "" && !seenL1[pemberi] {
			seenL1[pemberi] = true
			penyetujuL1 = append(penyetujuL1, pemberi)
		}
		if is.L1At > parafL1Terakhir {
			parafL1Terakhir = is.L1At
		}
		if l2Nama != "" && !seenPenyetuju[l2Nama] {
			seenPenyetuju[l2Nama] = true
			penyetuju = append(penyetuju, l2Nama)
		}
		if is.ApprovedAt > parafTerakhir {
			parafTerakhir = is.ApprovedAt
		}
		// Paraf User: mode SCM tercetak SCM, selain itu pengambil.
		user := parafPenerima
		if is.UserParty == "SCM" {
			user = "SCM"
		}
		machine := is.Machine
		if machine == "" {
			machine = "Belum tercatat"
		}
		rows = append(rows, egRow{
			Machine: machine, Line: is.Line,
			Material: namaMat, Unit: satuanEG001(m.Unit),
			Giver: parafPemberi, Receiver: parafPenerima, Time: is.Time,
			User: user,
			// Keterangan hanya Note; alasan/ref tidak masuk form.
			Note: is.Note, Qty: is.Qty,
			L1Name: pemberi, L1Code: is.L1Code, L1At: is.L1At,
			L2Name: l2Nama, L2Code: is.L2Code, L2At: is.ApprovedAt,
		})
	}
	_ = u
	// Dibuat Oleh = L1 Shift Leader; Diperiksa/Disetujui = L2 SPV.
	dibuat := ""
	if len(penyetujuL1) > 0 {
		dibuat = parafElektronik(strings.Join(penyetujuL1, ", "), waktuParafID(parafL1Terakhir))
	}
	diperiksa := ""
	if len(penyetuju) > 0 {
		diperiksa = parafElektronik(strings.Join(penyetuju, ", "), waktuParafID(parafTerakhir))
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=FORM_EG-001_"+date+".xlsx")
	w.Header().Set("X-Form-EG001-Transaksi", strconv.Itoa(len(rows)))
	w.Write(eg001Workbook(dateLabelID(date), rows, dibuat, diperiksa))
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
		"import_issues": "Impor Riwayat Pengambilan & Pemakaian", "import_tools": "Impor Alat Kalibrasi",
		"import_calibration": "Impor Jadwal Kalibrasi", "realisasi_kalibrasi": "Realisasi Kalibrasi", "geser_jadwal_kalibrasi": "Geser Jadwal Kalibrasi", "tambah_jadwal_kalibrasi": "Tambah Jadwal Kalibrasi", "tambah_alat_kalibrasi": "Tambah Alat Kalibrasi", "ubah_alat_kalibrasi": "Ubah Alat Kalibrasi", "import_user": "Impor Pengguna",
		"penetapan_stok_awal": "Stok awal/harga satuan ditetapkan",
		"penyesuaian_stok":    "Stok disesuaikan (opname)", "stock_in": "Barang masuk dicatat",
		"setujui_good_issue":        "Pengambilan & pemakaian disetujui",
		"setujui_good_issue_khusus": "Pengambilan & pemakaian disetujui khusus (stok tidak cukup)",
		"tolak_good_issue":          "Pengambilan & pemakaian ditolak", "buat_issue": "Pengambilan & pemakaian dibuat",
		"set_initial_meter": "Angka awal meter diatur", "atur_anggaran_sparepart": "Anggaran sparepart diatur",
		"atur_tarif_meter": "Tarif meter diatur", "atur_faktor2_gas": "Faktor 2 gas diatur",
		"backfill_meter_gas": "Meter awal-akhir gas dilengkapi", "restore_backup": "Data dipulihkan dari backup",
		"ganti_kata_sandi": "Kata sandi diganti", "buat_user": "Pengguna dibuat",
		"ubah_status_material": "Status aktif material diubah", "atur_buffer_material": "Buffer stok material diatur",
		"atur_kelas_material":                   "Klasifikasi Fast/Slow/Critical material diatur",
		"buat_permintaan_sparepart_baru":        "Permintaan sparepart baru dibuat",
		"ubah_status_permintaan_sparepart_baru": "Status permintaan sparepart baru diubah",
		"impor_stok":                            "Stok/buffer/harga diperbarui lewat impor", "import_stock": "Impor Stok",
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
	if strings.HasPrefix(entity, "sparepart_request:") {
		return "Permintaan sparepart baru nomor " + strings.TrimPrefix(entity, "sparepart_request:")
	}
	if strings.HasPrefix(entity, "issue:") {
		return "Pengambilan & pemakaian nomor " + strings.TrimPrefix(entity, "issue:")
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
	// Konfigurasi: baseline meter + Faktor 1/Faktor 2 gas (transparan).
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
		f2, f2set := gasFactor2On(todayWITA())
		f2info := map[string]any{"factor1": gasFactor1, "factor2": f2,
			"factor2_effective_from": "", "factor2_source": "bawaan Excel DES26"}
		if f2set != nil {
			f2info["factor2_effective_from"] = f2set.EffectiveFrom
			f2info["factor2_source"] = f2set.Reason
			f2info["factor2_set_by"] = f2set.SetBy
			f2info["factor2_set_at"] = f2set.SetAt
		}
		writeJSON(w, 200, map[string]any{
			"gas_note": fmt.Sprintf("Gas diinput sebagai meter akhir (m3). kg = selisih meter x Faktor 1 (1,8315) x Faktor 2 (%s); tarif %s/kg; MMBtu = kg x 0,043506105.", fmtNum(f2), fmtRp(gasTariff)),
			"gas":      f2info, "gas_factor1": gasFactor1, "gas_factor2": f2,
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
	// Faktor 2 gas: Administrator saja (pola Pengaturan existing),
	// beralasan, teraudit, prospektif: hanya pembacaan yang dibuat
	// sesudah penetapan memakai faktor baru; snapshot histori utuh.
	mux.HandleFunc("/api/config/gas-factor2", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "PUT", "POST") {
			return
		}
		u, ok := auth(w, r)
		if !ok || !requireRole(w, u, "admin") {
			return
		}
		var in struct {
			Factor2       *float64 `json:"factor2"`
			EffectiveFrom string   `json:"effective_from"`
			Reason        string   `json:"reason"`
		}
		if !decode(w, r, &in) {
			return
		}
		reason := strings.TrimSpace(in.Reason)
		if len(reason) < 5 || len(reason) > 300 {
			errJSON(w, 400, "alasan penetapan Faktor 2 gas wajib diisi, minimal 5 karakter")
			return
		}
		if in.Factor2 == nil || !finite(*in.Factor2) || *in.Factor2 <= 0 || *in.Factor2 > 20 {
			errJSON(w, 400, "Faktor 2 gas harus lebih dari 0 dan wajar (maks 20)")
			return
		}
		eff := strings.TrimSpace(in.EffectiveFrom)
		if eff == "" {
			eff = todayWITA()
		}
		if !validDate(eff) || eff < "2020-01-01" {
			errJSON(w, 400, "tanggal berlaku Faktor 2 tidak valid")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		snap := snapshot()
		oldF2, oldSet := gasFactor2On(eff)
		before := map[string]any{"factor1": gasFactor1, "factor2": oldF2, "effective_from": eff, "source": "bawaan Excel DES26"}
		if oldSet != nil {
			before["source"] = oldSet.Reason
		}
		entry := GasFactorSetting{Factor2: round(*in.Factor2), EffectiveFrom: eff,
			Reason: reason, SetBy: u.Email, SetAt: nowWITA()}
		store.Config.GasFactor2History = append(store.Config.GasFactor2History, entry)
		audit(u.Email, "atur_faktor2_gas", "meter:2", reason, before,
			map[string]any{"factor1": gasFactor1, "factor2": entry.Factor2, "effective_from": eff, "source": reason})
		if !persistOrRollback(w, snap) {
			return
		}
		cur, _ := gasFactor2On(todayWITA())
		writeJSON(w, 200, map[string]any{"gas_factor1": gasFactor1, "gas_factor2": cur,
			"factor2": entry.Factor2, "effective_from": eff})
	})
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
		if id == 3 {
			errJSON(w, 400, "Solar dicatat sebagai pemakaian langsung, tidak memakai angka awal meter")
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
			if isPendingIssue(is.Status) {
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
			if m.StockSet && m.Stock-reserved(m.ID) <= 0 {
				habis++
			} else if m.StockSet && ((m.BufferStock != nil && m.Stock-reserved(m.ID) <= *m.BufferStock) || (m.BufferStock == nil && m.Stock-reserved(m.ID) <= 5)) {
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
		ratioLabel := fmt.Sprintf("%d hari lengkap (meter aliran + LPG + POC; Solar tidak menggugurkan)", rDays)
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
	mux.HandleFunc("/api/calibration/export.csv", calExportHandler)
	mux.HandleFunc("/api/calibration/schedule", calScheduleCreateHandler)
	mux.HandleFunc("/api/calibration/tools", calToolUpsertHandler)
	mux.HandleFunc("/api/calibration/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/realize") {
			calRealizeHandler(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/move") {
			calMoveHandler(w, r)
			return
		}
		errJSON(w, 404, "not found")
	})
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
		summary := map[string]int{"terlambat": 0, "jatuh_tempo": 0, "terjadwal": 0, "selesai": 0, "alat_nonaktif": 0,
			"bulan_ini": 0, "pass": 0, "not_pass": 0, "total": 0}
		bulanIni := todayWITA()[:7]
		for _, v := range sched {
			if v.ToolInactive {
				summary["alat_nonaktif"]++
				continue
			}
			summary["total"]++
			if v.Period == bulanIni {
				summary["bulan_ini"]++
			}
			if v.Result == "PASS" {
				summary["pass"]++
			} else if v.Result == "NOT PASS" {
				summary["not_pass"]++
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
		var realisasiPct *float64
		if summary["total"] > 0 {
			pct := round(float64(summary["selesai"]) / float64(summary["total"]) * 100)
			realisasiPct = &pct
		}
		summaryOut := map[string]any{}
		for k, v := range summary {
			summaryOut[k] = v
		}
		summaryOut["realisasi_pct"] = realisasiPct
		writeJSON(w, 200, map[string]any{"tools": tools, "schedule": sched, "summary": summaryOut,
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
		if !ok || !requireRole(w, u, "admin", "administrator", "operator", "spv", "shiftleader") {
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
			Value       *float64 `json:"value"`
			Reason      string   `json:"reason"`
			MeterAwal   *float64 `json:"meter_awal"`
			GasLine     string   `json:"gas_line"`
			GasTubes    *int     `json:"gas_tabung"`
			GasPressure *float64 `json:"gas_pressure_bar"`
			GasCondA    []string `json:"gas_kondisi_a"`
			GasCondB    []string `json:"gas_kondisi_b"`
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
			if msg := utilityEditDenied(u, rd.Date); msg != "" {
				errJSON(w, 403, msg)
				return
			}
			gasMeter := rd.MeterID == 2 && rd.MeterEnd != nil
			for _, o := range store.Readings {
				if gasMeter {
					if o.MeterID != 2 || o.MeterEnd == nil {
						continue
					}
					if o.Date < rd.Date && *in.Value < *o.MeterEnd {
						errJSON(w, 400, "meter akhir koreksi lebih kecil dari meter akhir sebelumnya; meter tidak boleh mundur")
						return
					}
					if o.Date > rd.Date && *in.Value > *o.MeterEnd {
						errJSON(w, 400, "meter akhir koreksi lebih besar dari meter akhir sesudahnya")
						return
					}
					continue
				}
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
			if gasMeter {
				end := round(*in.Value)
				store.Readings[i].MeterEnd = &end
				store.Readings[i].GasKgLocked = false
				// Hari berikutnya: meter awalnya berubah, kg-nya ikut
				// dihitung ulang agar rantai konsisten.
				nextDate := ""
				for j := range store.Readings {
					o := &store.Readings[j]
					if o.MeterID == 2 && o.MeterEnd != nil && o.Date > rd.Date &&
						(nextDate == "" || o.Date < nextDate) {
						nextDate = o.Date
					}
				}
				for j := range store.Readings {
					o := &store.Readings[j]
					if o.MeterID == 2 && o.Date == nextDate && nextDate != "" {
						o.GasKgLocked = false
					}
				}
			}
			if rd.MeterID == 2 {
				if in.GasLine == "A" || in.GasLine == "B" { store.Readings[i].GasLine = in.GasLine }
				if in.GasTubes != nil { store.Readings[i].GasTubes = in.GasTubes }
				if in.GasPressure != nil { store.Readings[i].GasPressure = in.GasPressure }
				if len(in.GasCondA) > 0 { if c, ce := normGasCond(in.GasCondA); ce == "" { store.Readings[i].GasCondA = c } }
				if len(in.GasCondB) > 0 { if c, ce := normGasCond(in.GasCondB); ce == "" { store.Readings[i].GasCondB = c } }
				if in.MeterAwal != nil && gasMeter {
					st := round(*in.MeterAwal)
					store.Readings[i].MeterStart = &st
					store.Readings[i].GasStartManual = true
					store.Readings[i].GasKgLocked = false
				}
			}
			if rd.MeterID == 3 && in.MeterAwal != nil {
				st, en := round(*in.MeterAwal), round(*in.Value)
				if en < st {
					store = snap
					errJSON(w, 400, "meter akhir Solar tidak boleh lebih kecil dari meter awal")
					return
				}
				store.Readings[i].MeterStart = &st
				store.Readings[i].MeterEnd = &en
				store.Readings[i].Value = round(en - st)
			}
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
		fname := "laporan-bulanan-" + key
		if period == "daily" {
			fname = "laporan-harian-" + key
		}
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
			if period == "monthly" {
				for i := range rows {
					if len(rows[i]) >= 3 && rows[i][0] == "" && len(rows[i][1]) == 10 && rows[i][2] == "" {
						rows[i][2] = "belum diisi"
					}
				}
			}
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".pdf")
			w.Write(pdfBytes(title, rows))
		default:
			errJSON(w, 400, "format harus csv, xlsx, atau pdf")
		}
	})

	// Export Laporan pola ORS: tabel yang sedang tampil (xlsx/pdf/csv)
	mux.HandleFunc("/api/export/laporan", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		if _, ok := auth(w, r); !ok {
			return
		}
		var in struct {
			Format string     `json:"format"`
			Title  string     `json:"title"`
			Rows   [][]string `json:"rows"`
		}
		if !decode(w, r, &in) {
			return
		}
		if len(in.Rows) == 0 || len(in.Rows) > 500 {
			errJSON(w, 400, "baris laporan tidak valid")
			return
		}
		title := in.Title
		if title == "" {
			title = "Laporan ESS"
		}
		fname := "laporan-ess-" + todayWITA()
		switch strings.ToLower(in.Format) {
		case "xlsx":
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".xlsx")
			w.Write(xlsxBytes(title, in.Rows))
		case "pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".pdf")
			w.Write(pdfBytes(title, in.Rows))
		case "csv":
			var buf bytes.Buffer
			buf.WriteString("\ufeff" + title + "\n")
			cw := csv.NewWriter(&buf)
			cw.Comma = ';'
			cw.WriteAll(in.Rows)
			cw.Flush()
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename="+fname+".csv")
			w.Write(buf.Bytes())
		default:
			errJSON(w, 400, "format harus xlsx, pdf, atau csv")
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
			if m.MovementClassOverride != "" && m.MovementClassOverride != "fast" &&
				m.MovementClassOverride != "slow" && m.MovementClassOverride != "critical" {
				errJSON(w, 400, "backup berisi klasifikasi material tidak valid; restore ditolak, data lama utuh")
				return
			}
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
		for _, q := range restored.SparepartRequests {
			if q.Name == "" || !finite(q.Qty) || q.Qty <= 0 ||
				(q.Status != "MENUNGGU" && q.Status != "DIPROSES" &&
					q.Status != "SELESAI" && q.Status != "DITOLAK") {
				errJSON(w, 400, "backup berisi permintaan sparepart baru tidak valid; restore ditolak, data lama utuh")
				return
			}
		}
		for _, sub := range restored.PushSubs {
			if validatePushSub(sub) != "" || sub.Username == "" {
				errJSON(w, 400, "backup berisi langganan notifikasi tidak valid; restore ditolak, data lama utuh")
				return
			}
		}
		for _, e := range restored.PushSent {
			if len(e.Key) == 0 || len(e.Key) > 200 {
				errJSON(w, 400, "backup berisi log notifikasi tidak valid; restore ditolak, data lama utuh")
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
		if restored.SparepartRequests == nil {
			restored.SparepartRequests = []SparepartRequest{}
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
		txt := strings.Replace(string(b), "ess-shell-v1.5.0", "ess-shell-v1.28.1", 1)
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

// Foto plant Sari Roti dari owner (hero Beranda + login), embed di berkas
// ini agar work-main.go mandiri; disajikan seperti asset existing.
const plantHeroB64 = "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" +
	"MgLJ8Q+qZIyWungTkN8XZLIb+qANc2T4t/NGIhgm1Ri109Kw3cUQBqqx5C4kI7g/zSij1+xOg3UTluKeAZjVOH1jLc8mMp0+0JvG" +
	"9n3b29Fi4mtIC1nJ8Vto28wf+Sisv8UgjfyQa+g5WsVwutmo62EZ42kdmfvW62Z5TMBxs2ppMtPO+nX71582h0x2pb/nP/NRBkeN" +
	"3OMiY2fizrB9DSdb9jVNTURrHqbaGuoMKw86+pkFowa9/FeceUPaebafEGqH0gie0LeSbx7ajFcUoqegqqgnhiDRr8VRjbm/+ZLT" +
	"aNaPM9y62papx8FXOBOZrX8jD22uye/TSN/8HWZlYc5rR8kZ7vbek8wkb/4OrrR7ZM0bmDMYzE8eK1Y+Ej/zUEmV5tVGMe0deHhM" +
	"f81UStZJY4gpm5GCYs6O107bVGLaJ4k5DdtX+Su+T4yi2roT/wCZZU5dslZbJFu9oKA/+c380mjgMh7lFj3e2eKi3653/i6oYGJ2" +
	"ZanlSHJtrX/GzH/NZqm7AJJ2gphQsWqWDddvknBDR0Yjqy2sRkIia6XE17pUQWTsAWuiwrjAsgnyCzpvKnYLgtdksh0ZOC1kZ6M2" +
	"idibjAdpLjj4pQjqn4246JrAXGN2WiMRtZSRbVuqkkFjZPAL8jYDr9qM4rEaUTW9VIy3v2eCjAq5CnCxgvS3J5Swz7H0Ru2uRecK" +
	"5mZgf4l6O5J52PY6lv4Ll1MWGXJ0ETPwRDRwKfKzE2jqJuj7iWKkMRZKIAdNlh99QU4m95AJRZ1d5IKSqA6d+vmUfnCtdoJgeDhq" +
	"s6RiuuimccnJqKuE8E0Zmul7/wA1XFLZNlMV9Fv08HP1cwWu9LtOSSMl30JRxkzxeajDI7Pq9lMUIHOqksxzZ2F1Lam04qoGryNb" +
	"ij59L4o2JH1MQXUsQFrwRDCDtYkkHN+qmqmuhoTbf5tV5qpM8QevLxAZ04B1gRXZg10TkdRDOF4iuyz+PYo0V4oy19pl0UqDVJsY" +
	"1a8JFy6iqo3fLnH5XXKOUPbvaHB9o5qCkcNy1nD5K/6SJpROIus/HrLle3NSdVtJMZcbWW1bRbdpkjT6ncmxNl5Q9q5Os1RZMnt7" +
	"th3V5t8iWeve6F9VC0UO3It5dsNrZbueKS+qjHtFtJI/XxSb1UG6RxdXtQLIkni2On28Tm9U0VbisnaxGV/tSUXtp7ShkAjrH41k" +
	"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"

func registerPlantHero(mux *http.ServeMux) {
	mux.HandleFunc("/assets/plant-hero.jpg", func(w http.ResponseWriter, r *http.Request) {
		b, err := base64.StdEncoding.DecodeString(plantHeroB64)
		if err != nil {
			errJSON(w, 500, "foto plant tidak tersedia")
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Write(b)
	})
}

func main() {
	load() // akun nyata dari store; Administrator awal dibuat migrateV1 bila kosong
	mux := http.NewServeMux()
	registerBackend(mux)
	registerLangkah2(mux)
	registerPush(mux)
	registerVerifikasi(mux)
	registerPWA(mux)
	registerPlantHero(mux)
	go pushTickerLoop()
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
		writeJSON(w, 200, map[string]string{"status": "ok", "app": "ess-go", "version": "v1.28.1"})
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
		u, ok := auth(w, r)
		if !ok {
			return
		}
		includeInactive := r.URL.Query().Get("include_inactive") == "1"
		if includeInactive && u.Role != "sparepart" && u.Role != "admin" {
			errJSON(w, 403, "daftar material nonaktif hanya untuk Admin Sparepart dan Administrator")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, 200, materialViews(includeInactive))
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
			MeterAwal    *float64 `json:"meter_awal"`
			GasLine      string   `json:"gas_line"`
			GasTubes     *int     `json:"gas_tabung"`
			GasPressure  *float64 `json:"gas_pressure_bar"`
			GasCondA     []string `json:"gas_kondisi_a"`
			GasCondB     []string `json:"gas_kondisi_b"`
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
		var gasIn *gasInput
		if in.MeterID == 2 {
			gasIn = &gasInput{Line: in.GasLine, Tubes: in.GasTubes, Pressure: in.GasPressure, CondA: in.GasCondA, CondB: in.GasCondB, OpName: u.Name, Start: in.MeterAwal}
		}
		x, e := calcExGas(in.MeterID, in.Date, in.Value, reset, gasIn)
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
		if !ok || !requireRole(w, u, "admin", "administrator", "operator", "spv", "shiftleader") {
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
				MeterAwal    *float64 `json:"meter_awal"`
				GasLine      string   `json:"gas_line"`
				GasTubes     *int     `json:"gas_tabung"`
				GasPressure  *float64 `json:"gas_pressure_bar"`
				GasCondA     []string `json:"gas_kondisi_a"`
				GasCondB     []string `json:"gas_kondisi_b"`
			} `json:"readings"`
		}
		if !decode(w, r, &in) {
			return
		}
		if e := checkDate(in.Date); e != "" {
			errJSON(w, 400, e)
			return
		}
		if msg := utilityEditDenied(u, in.Date); msg != "" {
			errJSON(w, 403, msg)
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
			var gasIn *gasInput
			if it.MeterID == 2 {
				gasIn = &gasInput{Line: it.GasLine, Tubes: it.GasTubes, Pressure: it.GasPressure, CondA: it.GasCondA, CondB: it.GasCondB, OpName: u.Name, Start: it.MeterAwal}
			}
			if it.MeterID == 3 && it.MeterAwal != nil {
				gasIn = &gasInput{Start: it.MeterAwal, OpName: u.Name}
			}
			x, e := calcExGas(it.MeterID, in.Date, it.Value, reset, gasIn)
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
			out := make([]Issue, len(store.Issues))
			copy(out, store.Issues)
			namaAkun := map[string]string{}
			for _, a := range store.Users {
				n := strings.TrimSpace(a.Name)
				if n == "" {
					n = a.Username
				}
				namaAkun[a.Username] = n
			}
			for i := range out {
				if out[i].RequestedByName == "" {
					out[i].RequestedByName = namaAkun[out[i].RequestedBy]
				}
				if out[i].ApprovedByName == "" {
					out[i].ApprovedByName = namaAkun[out[i].ApprovedBy]
				}
			}
			writeJSON(w, 200, out)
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
			// v1.13.0 AidaForm Penggunaan Sparepart.
			Machine string `json:"machine"`
			Line    string `json:"line"`
			// v1.19.0: giver/receiver klien diabaikan (pengambil dari
			// sesi, Pemberi dari penyetuju). Field tetap diterima agar
			// klien lama tidak rusak, nilainya tidak pernah dipakai.
			Giver    string `json:"giver"`
			Receiver string `json:"receiver"`
			Time     string `json:"time"`
			// v1.19.0 mode SCM: "SCM" hanya Admin Sparepart.
			// on_behalf_scm diterima sebagai alias lama.
			UserParty   string `json:"user_party"`
			OnBehalfSCM bool   `json:"on_behalf_scm"`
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
				errJSON(w, 400, "tanggal pengambilan & pemakaian tidak wajar")
				return
			}
			issueDate = in.Date
		}
		in.JobRef = strings.TrimSpace(in.JobRef)
		in.Machine = strings.TrimSpace(in.Machine)
		in.Line = strings.TrimSpace(in.Line)
		in.Time = strings.TrimSpace(in.Time)
		in.UserParty = strings.TrimSpace(in.UserParty)
		if in.OnBehalfSCM && in.UserParty == "" {
			in.UserParty = "SCM"
		}
		if in.UserParty != "" && in.UserParty != "SCM" {
			errJSON(w, 400, "pihak pemakai tidak dikenal")
			return
		}
		// Mode SCM hanya Admin Sparepart (spec EG-001 harian §4.2);
		// peran lain ditolak server walau sakelar disembunyikan di UI.
		if in.UserParty == "SCM" && u.Role != "sparepart" {
			errJSON(w, 403, "mode SCM hanya untuk Admin Sparepart")
			return
		}
		// Pengambil dari akun login; Pemberi dari penyetuju nanti.
		pengambil := strings.TrimSpace(u.Name)
		if pengambil == "" {
			pengambil = u.Email
		}
		if msg := validateLineMachine(in.Line, in.Machine, true); msg != "" {
			errJSON(w, 400, msg)
			return
		}
		if in.Time == "" {
			in.Time = time.Now().UTC().Add(8 * time.Hour).Format("15:04")
		} else if _, err := time.Parse("15:04", in.Time); err != nil {
			errJSON(w, 400, "waktu harus format jam:menit, contoh 08:30")
			return
		}
		if in.Reason == "" || in.JobRef == "" {
			errJSON(w, 400, "alasan pengambilan & pemakaian dan referensi pekerjaan wajib diisi")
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
					errJSONCode(w, 409, "MATERIAL_NONAKTIF", "material tidak aktif, tidak bisa dipakai", nil)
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
				iss := Issue{ID: store.NextID, Date: issueDate, MaterialID: m.ID, Material: m.Name, Qty: in.Qty, Price: price, Amount: amount, Store: "4000", Reason: in.Reason, JobRef: in.JobRef, Note: in.Note, Status: "PENDING", RequestedBy: u.Email, RequestedByName: pengambil,
					Machine: in.Machine, Line: in.Line, Receiver: pengambil, Time: in.Time, UserParty: in.UserParty,
					StockOverride: override, OverrideReason: strings.TrimSpace(in.OverrideReason), AmountKnown: known}
				store.NextID++
				store.Issues = append(store.Issues, iss)
				if iss.UserParty == "SCM" {
					audit(u.Email, "pengambilan_untuk_scm", fmt.Sprintf("issue:%d", iss.ID), iss.Reason, nil,
						map[string]any{"user_party": "SCM", "pencatat": u.Email, "penerima": iss.Receiver, "material": iss.Material, "qty": iss.Qty, "tanggal": iss.Date})
				}
				enqueueOrs("good_issue", iss.ID, iss.Date, u.Email, map[string]any{"tanggal": iss.Date, "waktu": iss.Time, "mesin": iss.Machine, "line": iss.Line, "pemberi": iss.Giver, "penerima": iss.Receiver, "user_party": iss.UserParty, "pencatat": u.Email, "material_id": iss.MaterialID, "material": iss.Material, "qty": iss.Qty, "satuan": m.Unit, "store": iss.Store, "alasan": iss.Reason, "referensi": iss.JobRef, "keterangan": iss.Note, "status_ess": iss.Status})
				if !persistOrRollback(w, snap) {
					return
				}
				queuePushLocked(collectPushSubsLocked(roleSet("shiftleader", "admin"), nil, u.Email),
					pushPayload{Title: "Menunggu L1 Shift Leader: pengambilan & pemakaian sparepart",
						Body: namaTampilGo(iss.Material) + ", " + fmtNum(iss.Qty) + " " + satuanTampilGo(m.Unit) +
							", " + iss.Machine + ", " + lineLabelGo(iss.Line) + ", pengambil " + iss.Receiver +
							map[bool]string{true: " untuk SCM", false: ""}[iss.UserParty == "SCM"],
						URL: "/#sparepart-riwayat?status=menunggu",
						Tag: fmt.Sprintf("ess-issue-%d", iss.ID), Kind: "persetujuan",
						Ref: strconv.Itoa(iss.ID)})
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
				errJSONCode(w, 409, "MATERIAL_NONAKTIF", "material tidak aktif, barang masuk tidak bisa dicatat", nil)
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
			iss := &store.Issues[i]
			if !isPendingIssue(iss.Status) {
				errJSON(w, 409, "permintaan ini sudah diproses")
				return
			}
			stage := approvalStageOf(*iss)
			own := iss.RequestedBy == u.Email
			// Pembuat hanya boleh membatalkan sebelum L1. Sesudah L1,
			// penolakan hanya oleh approver tahap berjalan.
			cancelOwn := parts[4] == "reject" && own && stage == 1
			if !cancelOwn {
				if u.Role != stageRole(stage) && u.Role != "admin" {
					errJSON(w, 403, "tahap ini menunggu "+stageLabel(stage))
					return
				}
				if own {
					errJSON(w, 403, "tidak bisa memproses permintaan sendiri, minta "+stageLabel(stage)+" lain")
					return
				}
				if stage == 2 && iss.L1By == u.Email {
					errJSON(w, 403, "penyetuju L1 tidak bisa menjadi penyetuju L2 yang sama")
					return
				}
			}
			nama := strings.TrimSpace(u.Name)
			if nama == "" {
				nama = u.Email
			}
			snap := snapshot()
			if parts[4] == "reject" {
				beforeIss := *iss
				iss.Status = "REJECTED"
				iss.RejectStage = stage
				if cancelOwn {
					iss.RejectStage = 0
				}
				iss.ApprovedBy = u.Email
				iss.ApprovedAt = nowWITA()
				iss.ApprovedByName = nama
				audit(u.Email, "tolak_good_issue", fmt.Sprintf("issue:%d", id),
					stageLabel(stage), beforeIss, *iss)
				if !persistOrRollback(w, snap) {
					return
				}
				if !cancelOwn {
					queuePushLocked(collectPushSubsLocked(nil,
						map[string]bool{iss.RequestedBy: true}, u.Email),
						pushPayload{Title: "Pengambilan & pemakaian ditolak " + stageLabel(stage),
							Body: namaTampilGo(iss.Material) + ", " + fmtNum(iss.Qty),
							URL:  "/#sparepart-riwayat?status=ditolak",
							Tag:  fmt.Sprintf("ess-issue-%d", id), Kind: "persetujuan_ditolak",
							Ref: strconv.Itoa(id)})
				}
				writeJSON(w, 200, *iss)
				return
			}
			if !finite(iss.Qty) || iss.Qty <= 0 {
				errJSON(w, 400, "jumlah permintaan tidak valid")
				return
			}
			var approveIn struct {
				OverrideReason string `json:"override_reason"`
			}
			_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&approveIn)
			approveIn.OverrideReason = strings.TrimSpace(approveIn.OverrideReason)
			for j := range store.Materials {
				if store.Materials[j].ID != iss.MaterialID {
					continue
				}
				mat := &store.Materials[j]
				if mat.Inactive {
					errJSONCode(w, 409, "MATERIAL_NONAKTIF", "material sudah dinonaktifkan; permintaan tidak bisa disetujui, tolak/batalkan atau aktifkan kembali materialnya", nil)
					return
				}
				beforeMat := materialAuditState(*mat)
				beforeIss := *iss
				now := nowWITA()
				if stage == 1 {
					// L1: catat kode unik + hash, stok BELUM terpotong.
					iss.L1By, iss.L1ByName, iss.L1At = u.Email, nama, now
					iss.L1Code = newApprovalCode(*iss, 1)
					iss.L1Hash = issueDocHash(*iss, 1, iss.L1Code, iss.L1By, iss.L1At)
					iss.Status = "PENDING_L2"
					audit(u.Email, "setujui_l1_good_issue", fmt.Sprintf("issue:%d", id),
						iss.L1Code, beforeIss, *iss)
					if !persistOrRollback(w, snap) {
						return
					}
					queuePushLocked(collectPushSubsLocked(roleSet("spv", "admin"), nil, u.Email),
						pushPayload{Title: "Menunggu L2 SPV: pengambilan & pemakaian sparepart",
							Body: namaTampilGo(iss.Material) + ", " + fmtNum(iss.Qty) + " " + satuanTampilGo(mat.Unit) +
								", disetujui L1 " + nama + ", kode " + iss.L1Code,
							URL: "/#sparepart-riwayat?status=menunggu",
							Tag: fmt.Sprintf("ess-issue-%d", id), Kind: "persetujuan_l2",
							Ref: strconv.Itoa(id)})
					queuePushLocked(collectPushSubsLocked(nil,
						map[string]bool{iss.RequestedBy: true}, u.Email),
						pushPayload{Title: "Disetujui L1 Shift Leader, menunggu L2 SPV",
							Body: namaTampilGo(iss.Material) + ", " + fmtNum(iss.Qty) + ", kode " + iss.L1Code,
							URL:  "/#sparepart-riwayat?status=menunggu",
							Tag:  fmt.Sprintf("ess-issue-%d", id), Kind: "persetujuan_l1",
							Ref: strconv.Itoa(id)})
					writeJSON(w, 200, *iss)
					return
				}
				// L2 SPV: persetujuan akhir, stok terpotong di sini.
				if mat.Stock < iss.Qty {
					if len(approveIn.OverrideReason) < 10 {
						errJSONCode(w, 409, "PERLU_PERSETUJUAN_KHUSUS",
							fmt.Sprintf("Permintaan %s belum bisa disetujui L2: diminta %v %s, stok tercatat %v %s. Catat barang masuk dulu, atau setujui khusus dengan alasan tertulis. Permintaan tetap Menunggu L2 SPV.", iss.Material, iss.Qty, mat.Unit, mat.Stock, mat.Unit),
							map[string]any{"stock": mat.Stock, "qty": iss.Qty, "stock_set": mat.StockSet})
						return
					}
					iss.StockOverride = true
					iss.OverrideReason = approveIn.OverrideReason
					iss.OverrideBy = u.Email
					iss.OverrideAt = now
				}
				mat.Stock = round(mat.Stock - iss.Qty)
				mat.StockSet = true
				iss.Status = "APPROVED"
				iss.ApprovedBy = u.Email
				iss.ApprovedAt = now
				iss.ApprovedByName = nama
				iss.L2Code = newApprovalCode(*iss, 2)
				iss.L2Hash = issueDocHash(*iss, 2, iss.L2Code, iss.ApprovedBy, iss.ApprovedAt)
				st := mat.Stock
				iss.StockAfter = &st
				action := "setujui_l2_good_issue"
				if iss.StockOverride {
					action = "setujui_l2_good_issue_khusus"
				}
				audit(u.Email, action, fmt.Sprintf("issue:%d", id), approveIn.OverrideReason,
					map[string]any{"issue": beforeIss, "material": beforeMat},
					map[string]any{"issue": *iss, "material": materialAuditState(*mat)})
				if !persistOrRollback(w, snap) {
					return
				}
				queuePushLocked(collectPushSubsLocked(nil,
					map[string]bool{iss.RequestedBy: true}, u.Email),
					pushPayload{Title: "Pengambilan & pemakaian disetujui L2 SPV",
						Body: namaTampilGo(iss.Material) + ", " + fmtNum(iss.Qty) +
							", sisa stok " + fmtNum(mat.Stock) + " " + satuanTampilGo(mat.Unit) +
							", kode " + iss.L2Code,
						URL: "/#sparepart-riwayat?status=disetujui",
						Tag: fmt.Sprintf("ess-issue-%d", id), Kind: "persetujuan_disetujui",
						Ref: strconv.Itoa(id)})
				writeJSON(w, 200, *iss)
				return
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
			if m.ID == 3 {
				continue // Solar tidak dipakai terus-menerus
			}
			if !seen[m.ID] {
				missing = append(missing, meterLabelGo[m.ID])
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
	fmt.Println("ESS Go v1.28.1 listening on", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}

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
	from := time.Now().UTC().Add(8*time.Hour).AddDate(0, 0, -(days - 1)).Format("2006-01-02")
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
		if isPendingIssue(is.Status) && !is.StockOverride {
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
	// Override manual (v1.13.0) mengalahkan hitungan otomatis.
	switch m.MovementClassOverride {
	case "fast", "slow", "critical":
		return m.MovementClassOverride
	}
	return movementClassAuto(m, available, s90)
}
func movementClassAuto(m Material, available float64, s90 usageStat) string {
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
		MovementClassAuto: movementClassAuto(m, avail, s90),
		UsageCount90:      s90.Count, UsageQty90: s90.Qty, LastUsed90: last,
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
		if is.MaterialID == materialID && isPendingIssue(is.Status) {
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
		u, ok := auth(w, r)
		if !ok {
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		// v1.27.0 riwayat stok: GET semua peran login, POST batalkan
		// hanya Admin Sparepart/Administrator (dicek di handler).
		if len(parts) == 4 && parts[3] == "stock-history" {
			if !method(w, r, "GET", "POST") {
				return
			}
			id, err := strconv.Atoi(parts[2])
			if err != nil || id <= 0 {
				errJSON(w, 404, "material tidak ditemukan")
				return
			}
			if r.Method == "GET" {
				materialStockHistoryHandler(w, r, u, id)
			} else {
				materialStockCancelHandler(w, r, u, id)
			}
			return
		}
		if !method(w, r, "POST") {
			return
		}
		if !requireRole(w, u, "sparepart", "admin") {
			return
		}
		if len(parts) != 4 || parts[0] != "api" || parts[1] != "materials" ||
			(parts[3] != "active" && parts[3] != "buffer" && parts[3] != "movement-class") {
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
		if parts[3] == "movement-class" {
			materialMovementClassHandler(w, r, u, id)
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
	mux.HandleFunc("/api/stock/import/template.xlsx", stockTemplateHandler)

	// Permintaan sparepart baru tanpa kode material (v1.13.0).
	mux.HandleFunc("/api/sparepart/requests", sparepartRequestsHandler)
	mux.HandleFunc("/api/sparepart/requests/", sparepartRequestStatusHandler)

	// GET /api/monitoring?days=30|90|365&limit=20
	mux.HandleFunc("/api/monitoring", monitoringHandler)
}


// ---- v1.27.0 Riwayat stok per material + batalkan penambahan ----
// Owner 21 Des 2026: double input (opname + barang masuk) membuat stok
// MEIJI 4 harusnya 2; riwayat harus bisa dicek dan transaksi penambahan
// bisa dibatalkan Admin Sparepart/Administrator dengan alasan + audit.
type stockHistEntry struct {
	Key           string  `json:"key"`
	At            string  `json:"at"`
	Date          string  `json:"date,omitempty"`
	Kind          string  `json:"kind"`
	Label         string  `json:"label"`
	QtyDelta      float64 `json:"qty_delta"`
	StockBefore   float64 `json:"stock_before"`
	StockAfter    float64 `json:"stock_after"`
	Actor         string  `json:"actor"`
	ActorName     string  `json:"actor_name"`
	Reason        string  `json:"reason,omitempty"`
	SuspectDouble bool    `json:"suspect_double,omitempty"`
	Cancelled     bool    `json:"cancelled,omitempty"`
	CancelReason  string  `json:"cancel_reason,omitempty"`
	CancelledBy   string  `json:"cancelled_by,omitempty"`
	sortID        int
}

func actorNameOf(username string) string {
	for _, a := range store.Users {
		if a.Username == username && strings.TrimSpace(a.Name) != "" {
			return a.Name
		}
	}
	return username
}

func stockHistoryOf(m Material) []stockHistEntry {
	out := []stockHistEntry{}
	cancelled := map[string]StockCancel{}
	for _, c := range store.StockCancels {
		if c.MaterialID == m.ID {
			cancelled[c.RefKey] = c
		}
	}
	labels := map[string]string{
		"stock_in": "Barang masuk", "penyesuaian_stok": "Penyesuaian stok",
		"impor_stok": "Impor stok", "penetapan_stok_awal": "Stok awal",
	}
	type auditState struct {
		Stock   *float64 `json:"stock"`
		Material *struct {
			Stock *float64 `json:"stock"`
		} `json:"material"`
		StockIn *StockIn `json:"stock_in"`
	}
	stockOf := func(raw json.RawMessage) (float64, bool, *StockIn) {
		if len(raw) == 0 {
			return 0, false, nil
		}
		var st auditState
		if json.Unmarshal(raw, &st) != nil {
			return 0, false, nil
		}
		if st.Material != nil && st.Material.Stock != nil {
			return *st.Material.Stock, true, st.StockIn
		}
		if st.Stock != nil {
			return *st.Stock, true, st.StockIn
		}
		return 0, false, st.StockIn
	}
	auditedStockIn := map[int]bool{}
	for _, a := range store.Audit {
		label, ok := labels[a.Action]
		if !ok {
			continue
		}
		if a.Entity != fmt.Sprintf("material:%d", m.ID) && a.Entity != "material:"+m.Code {
			continue
		}
		before, okB, _ := stockOf(a.Before)
		after, okA, si := stockOf(a.After)
		if !okA {
			continue
		}
		if !okB {
			before = after
		}
		delta := round(after - before)
		if delta == 0 {
			continue
		}
		e := stockHistEntry{Key: fmt.Sprintf("audit:%d", a.ID), At: a.At,
			Kind: a.Action, Label: label, QtyDelta: delta,
			StockBefore: before, StockAfter: after, Actor: a.Actor,
			ActorName: actorNameOf(a.Actor), Reason: a.Reason, sortID: a.ID}
		if si != nil {
			auditedStockIn[si.ID] = true
			e.Date = si.Date
			if e.Reason == "" {
				e.Reason = si.Note
			}
		}
		out = append(out, e)
	}
	for _, si := range store.StockIns {
		if si.MaterialID != m.ID || auditedStockIn[si.ID] {
			continue
		}
		out = append(out, stockHistEntry{Key: fmt.Sprintf("stockin:%d", si.ID),
			At: si.Date, Date: si.Date, Kind: "stock_in", Label: "Barang masuk",
			QtyDelta: si.Qty, StockBefore: round(si.StockAfter - si.Qty),
			StockAfter: si.StockAfter, Actor: si.CreatedBy,
			ActorName: actorNameOf(si.CreatedBy), Reason: si.Note, sortID: si.ID})
	}
	for _, is := range store.Issues {
		if is.MaterialID != m.ID || is.Status != "APPROVED" {
			continue
		}
		after := 0.0
		if is.StockAfter != nil {
			after = *is.StockAfter
		}
		at := is.ApprovedAt
		if at == "" {
			at = is.Date
		}
		actor := is.ApprovedBy
		if actor == "" {
			actor = is.RequestedBy
		}
		out = append(out, stockHistEntry{Key: fmt.Sprintf("issue:%d", is.ID),
			At: at, Date: is.Date, Kind: "pemakaian", Label: "Pemakaian",
			QtyDelta: -is.Qty, StockBefore: round(after + is.Qty), StockAfter: after,
			Actor: actor, ActorName: actorNameOf(actor),
			Reason: strings.TrimSpace(is.Reason + " " + is.JobRef), sortID: is.ID})
	}
	for i := range out {
		if c, ok := cancelled[out[i].Key]; ok {
			out[i].Cancelled = true
			out[i].CancelReason = c.Reason
			out[i].CancelledBy = actorNameOf(c.By)
		}
	}
	for _, c := range store.StockCancels {
		if c.MaterialID != m.ID {
			continue
		}
		out = append(out, stockHistEntry{Key: fmt.Sprintf("cancel:%d", c.ID),
			At: c.At, Kind: "pembatalan", Label: "Pembatalan",
			QtyDelta: -c.Qty, StockBefore: round(c.StockAfter + c.Qty),
			StockAfter: c.StockAfter, Actor: c.By, ActorName: actorNameOf(c.By),
			Reason: c.Reason, sortID: c.ID})
	}
	// Dugaan double: dua penambahan jumlah sama, pelaku sama, <=24 jam.
	parseAt := func(v string) (time.Time, bool) {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t, true
		}
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t, true
		}
		return time.Time{}, false
	}
	for i := range out {
		if out[i].QtyDelta <= 0 || out[i].Cancelled {
			continue
		}
		ti, okI := parseAt(out[i].At)
		for j := range out {
			if i == j || out[j].QtyDelta != out[i].QtyDelta || out[j].Cancelled ||
				out[j].Actor != out[i].Actor || out[j].Kind == "pembatalan" {
				continue
			}
			tj, okJ := parseAt(out[j].At)
			if okI && okJ {
				d := ti.Sub(tj)
				if d < 0 {
					d = -d
				}
				if d <= 24*time.Hour {
					out[i].SuspectDouble = true
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].At != out[j].At {
			return out[i].At > out[j].At
		}
		return out[i].sortID > out[j].sortID
	})
	return out
}

func materialStockHistoryHandler(w http.ResponseWriter, r *http.Request, u User, id int) {
	mu.Lock()
	defer mu.Unlock()
	m := findMaterialByID(id)
	if m == nil {
		errJSON(w, 404, "material tidak ditemukan")
		return
	}
	writeJSON(w, 200, map[string]any{
		"material": viewMaterial(*m), "entries": stockHistoryOf(*m)})
}

func materialStockCancelHandler(w http.ResponseWriter, r *http.Request, u User, id int) {
	if !requireRole(w, u, "sparepart", "admin", "administrator") {
		return
	}
	var in struct {
		Key    string `json:"key"`
		Reason string `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if len(in.Reason) < 5 || len(in.Reason) > 300 {
		errJSON(w, 400, "alasan pembatalan wajib diisi, minimal 5 karakter")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	m := findMaterialByID(id)
	if m == nil {
		errJSON(w, 404, "material tidak ditemukan")
		return
	}
	var target *stockHistEntry
	entries := stockHistoryOf(*m)
	for i := range entries {
		if entries[i].Key == in.Key {
			target = &entries[i]
			break
		}
	}
	if target == nil {
		errJSON(w, 404, "transaksi tidak ditemukan")
		return
	}
	if target.Cancelled {
		errJSON(w, 409, "transaksi ini sudah dibatalkan")
		return
	}
	if target.QtyDelta <= 0 || target.Kind == "pemakaian" || target.Kind == "pembatalan" {
		errJSON(w, 400, "hanya transaksi penambahan stok yang bisa dibatalkan")
		return
	}
	if m.Stock < target.QtyDelta {
		errJSON(w, 409, "stok sekarang lebih kecil dari jumlah transaksi, tidak bisa dibatalkan")
		return
	}
	snap := snapshot()
	beforeState := materialAuditState(*m)
	m.Stock = round(m.Stock - target.QtyDelta)
	c := StockCancel{ID: store.NextID, MaterialID: m.ID, RefKey: target.Key,
		Qty: target.QtyDelta, StockAfter: m.Stock, Reason: in.Reason,
		By: u.Email, At: nowWITA()}
	store.NextID++
	store.StockCancels = append(store.StockCancels, c)
	audit(u.Email, "batalkan_transaksi_stok", fmt.Sprintf("material:%d", m.ID),
		in.Reason, beforeState, materialAuditState(*m))
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"material": viewMaterial(*m),
		"cancelled": c, "entries": stockHistoryOf(*m)})
}

// POST /api/materials/{id}/buffer {buffer_stock: number|null, reason}
// Setter tunggal buffer (import stok untuk massal). null = hapus buffer
// kembali ke belum ditetapkan; field hilang ditolak agar tidak ambigu.
// Alasan opsional (owner 14 Des 15:41 WITA); audit tetap mencatat
// siapa/kapan/nilai lama-baru.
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
	if len(reason) > 300 {
		errJSON(w, 400, "alasan penetapan buffer maksimal 300 karakter")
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

// POST /api/materials/{id}/movement-class
// {movement_class_override: "fast"|"slow"|"critical"|null, reason}
// Override manual mengalahkan hitungan otomatis; null/kosong =
// kembali otomatis. Hanya Admin Sparepart/Administrator (gerbang di
// registerLangkah2), alasan opsional (owner 14 Des 15:41 WITA),
// audit tetap mencatat siapa/kapan/nilai lama-baru.
func materialMovementClassHandler(w http.ResponseWriter, r *http.Request, u User, id int) {
	var raw map[string]json.RawMessage
	if !decode(w, r, &raw) {
		return
	}
	rawCls, present := raw["movement_class_override"]
	if !present {
		errJSON(w, 400, "isi movement_class_override fast, slow, critical, atau null untuk kembali otomatis")
		return
	}
	var reason string
	if rb, ok := raw["reason"]; ok {
		_ = json.Unmarshal(rb, &reason)
	}
	reason = strings.TrimSpace(reason)
	if len(reason) > 300 {
		errJSON(w, 400, "alasan penetapan klasifikasi maksimal 300 karakter")
		return
	}
	cls := ""
	if string(rawCls) != "null" {
		if err := json.Unmarshal(rawCls, &cls); err != nil {
			errJSON(w, 400, "movement_class_override tidak valid")
			return
		}
		cls = strings.ToLower(strings.TrimSpace(cls))
		if cls != "" && cls != "fast" && cls != "slow" && cls != "critical" {
			errJSON(w, 400, "klasifikasi harus Fast, Slow, Critical, atau kosong untuk otomatis")
			return
		}
	}
	mu.Lock()
	defer mu.Unlock()
	m := findMaterialByID(id)
	if m == nil {
		errJSON(w, 404, "material tidak ditemukan")
		return
	}
	if m.MovementClassOverride == cls {
		writeJSON(w, 200, map[string]any{"material": viewMaterial(*m), "changed": false})
		return
	}
	snap := snapshot()
	before := materialAuditState(*m)
	m.MovementClassOverride = cls
	if cls == "" {
		m.MovementClassOverrideBy = ""
		m.MovementClassOverrideAt = ""
	} else {
		m.MovementClassOverrideBy = u.Email
		m.MovementClassOverrideAt = nowWITA()
	}
	audit(u.Email, "atur_kelas_material", fmt.Sprintf("material:%d", m.ID),
		reason, before, materialAuditState(*m))
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"material": viewMaterial(*m), "changed": true})
}

func sparepartRequestStatusLabel(s string) string {
	switch s {
	case "MENUNGGU":
		return "Menunggu"
	case "DIPROSES":
		return "Diproses"
	case "SELESAI":
		return "Selesai"
	case "DITOLAK":
		return "Ditolak"
	}
	return s
}

// ---- Kalibrasi v1.18.0: realisasi/geser/jadwal/alat/ekspor ----
// Definisi ESS (satu sumber status calibrationViews): SELESAI hanya bila
// tanggal realisasi + hasil tercatat; % realisasi = selesai/total jadwal
// aktif; PASS/NOT PASS dihitung terpisah. Sertifikat wajib Eksternal/TERA.
func calPICValid(p string) bool {
	return p == "Internal" || p == "Eksternal" || p == "TERA"
}
func calManage(u User) bool {
	return u.Role == "admin" || u.Role == "spv" || u.Role == "shiftleader"
}
func calFindIdx(id int) int {
	for i := range store.CalSched {
		if store.CalSched[i].ID == id {
			return i
		}
	}
	return -1
}
func addMonthsDate(date string, months int) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	return t.AddDate(0, months, 0).Format("2006-01-02")
}

func calRealizeHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	if !calManage(u) {
		errJSON(w, 403, "peran Anda tidak berhak mencatat realisasi kalibrasi")
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[3] != "realize" {
		errJSON(w, 404, "not found")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		errJSON(w, 404, "jadwal tidak ditemukan")
		return
	}
	var in struct {
		RealizedDate   string   `json:"realized_date"`
		PIC            string   `json:"pic"`
		Result         string   `json:"result"`
		IntervalMonths int      `json:"interval_months"`
		CertificateNo  string   `json:"certificate_no"`
		ReportNo       string   `json:"report_no"`
		Vendor         string   `json:"vendor"`
		Cost           *float64 `json:"cost"`
		Remarks        string   `json:"remarks"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.PIC = strings.TrimSpace(in.PIC)
	in.Result = strings.ToUpper(strings.TrimSpace(in.Result))
	in.CertificateNo = strings.TrimSpace(in.CertificateNo)
	if msg := checkDate(in.RealizedDate); msg != "" {
		errJSON(w, 400, "tanggal realisasi: "+msg)
		return
	}
	if !calPICValid(in.PIC) {
		errJSON(w, 400, "PIC harus Internal, Eksternal, atau TERA")
		return
	}
	if in.Result != "PASS" && in.Result != "NOT PASS" {
		errJSON(w, 400, "hasil harus PASS atau NOT PASS")
		return
	}
	if (in.PIC == "Eksternal" || in.PIC == "TERA") && in.CertificateNo == "" {
		errJSON(w, 400, "nomor sertifikat wajib untuk PIC Eksternal/TERA")
		return
	}
	if in.IntervalMonths < 0 || in.IntervalMonths > 120 {
		errJSON(w, 400, "interval harus 0 sampai 120 bulan")
		return
	}
	if in.Cost != nil && (!finite(*in.Cost) || *in.Cost < 0) {
		errJSON(w, 400, "biaya tidak boleh negatif")
		return
	}
	if len(in.CertificateNo) > 120 || len(in.ReportNo) > 120 || len(in.Vendor) > 160 || len(in.Remarks) > 500 {
		errJSON(w, 400, "isian realisasi terlalu panjang")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	idx := calFindIdx(id)
	if idx < 0 {
		errJSON(w, 404, "jadwal tidak ditemukan")
		return
	}
	if validDate(store.CalSched[idx].RealizedDate) {
		errJSON(w, 409, "jadwal ini sudah terealisasi")
		return
	}
	snap := snapshot()
	before := store.CalSched[idx]
	c := &store.CalSched[idx]
	c.RealizedDate = in.RealizedDate
	c.PIC = in.PIC
	c.Result = in.Result
	c.CertificateNo = in.CertificateNo
	c.ReportNo = strings.TrimSpace(in.ReportNo)
	c.Vendor = strings.TrimSpace(in.Vendor)
	c.Cost = in.Cost
	c.Remarks = strings.TrimSpace(in.Remarks)
	c.RealizedBy = u.Email
	if in.IntervalMonths > 0 {
		c.IntervalMonths = in.IntervalMonths
	}
	nextDue := ""
	if c.IntervalMonths > 0 {
		nextDue = addMonthsDate(in.RealizedDate, c.IntervalMonths)
		c.NextDueDate = nextDue
		period := nextDue[:7]
		exists := false
		for _, x := range store.CalSched {
			if strings.EqualFold(x.Code, c.Code) && x.Period == period && !validDate(x.RealizedDate) {
				exists = true
			}
		}
		if !exists {
			store.CalSched = append(store.CalSched, CalSchedule{
				ID: store.NextID, Period: period, Code: c.Code, Name: c.Name,
				Location: c.Location, Status: "Terjadwal", Origin: "otomatis-realisasi",
				DueDate: nextDue, PIC: c.PIC, IntervalMonths: c.IntervalMonths})
			store.NextID++
		}
	}
	after := *c
	audit(u.Email, "realisasi_kalibrasi", fmt.Sprintf("calibration:%d", id),
		in.Result+" "+in.PIC, before, after)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "schedule": after, "next_due_date": nextDue})
}

func calMoveHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	if !calManage(u) {
		errJSON(w, 403, "peran Anda tidak berhak menggeser jadwal kalibrasi")
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[3] != "move" {
		errJSON(w, 404, "not found")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		errJSON(w, 404, "jadwal tidak ditemukan")
		return
	}
	var in struct {
		DueDate string `json:"due_date"`
		Reason  string `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if !validDate(in.DueDate) || in.DueDate < "2020-01-01" || in.DueDate > "2035-12-31" {
		errJSON(w, 400, "tanggal jatuh tempo baru tidak valid")
		return
	}
	if len(in.Reason) < 5 || len(in.Reason) > 500 {
		errJSON(w, 400, "alasan penggeseran wajib diisi, minimal 5 karakter")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	idx := calFindIdx(id)
	if idx < 0 {
		errJSON(w, 404, "jadwal tidak ditemukan")
		return
	}
	if validDate(store.CalSched[idx].RealizedDate) {
		errJSON(w, 409, "jadwal yang sudah terealisasi tidak bisa digeser")
		return
	}
	snap := snapshot()
	before := store.CalSched[idx]
	store.CalSched[idx].MovedFrom = calDueDate(before)
	store.CalSched[idx].DueDate = in.DueDate
	store.CalSched[idx].Period = in.DueDate[:7]
	store.CalSched[idx].MoveReason = in.Reason
	after := store.CalSched[idx]
	audit(u.Email, "geser_jadwal_kalibrasi", fmt.Sprintf("calibration:%d", id), in.Reason, before, after)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "schedule": after})
}

func calScheduleCreateHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	if !calManage(u) {
		errJSON(w, 403, "peran Anda tidak berhak menambah jadwal kalibrasi")
		return
	}
	var in struct {
		Code           string `json:"code"`
		Name           string `json:"name"`
		DueDate        string `json:"due_date"`
		Location       string `json:"location"`
		PIC            string `json:"pic"`
		IntervalMonths int    `json:"interval_months"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	in.Location = strings.TrimSpace(in.Location)
	in.PIC = strings.TrimSpace(in.PIC)
	if in.Code == "" || len(in.Code) > 60 || len(in.Name) < 3 || len(in.Name) > 200 {
		errJSON(w, 400, "kode dan nama alat wajib diisi")
		return
	}
	if !validDate(in.DueDate) || in.DueDate < "2020-01-01" || in.DueDate > "2035-12-31" {
		errJSON(w, 400, "tanggal jatuh tempo tidak valid")
		return
	}
	if in.PIC != "" && !calPICValid(in.PIC) {
		errJSON(w, 400, "PIC harus Internal, Eksternal, atau TERA")
		return
	}
	if in.IntervalMonths < 0 || in.IntervalMonths > 120 {
		errJSON(w, 400, "interval harus 0 sampai 120 bulan")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, x := range store.CalSched {
		if strings.EqualFold(x.Code, in.Code) && x.Period == in.DueDate[:7] && !validDate(x.RealizedDate) {
			errJSON(w, 409, "jadwal alat ini pada periode tersebut sudah ada")
			return
		}
	}
	snap := snapshot()
	c := CalSchedule{ID: store.NextID, Period: in.DueDate[:7], Code: in.Code, Name: in.Name,
		Location: in.Location, Status: "Terjadwal", Origin: "manual", DueDate: in.DueDate,
		PIC: in.PIC, IntervalMonths: in.IntervalMonths}
	store.NextID++
	store.CalSched = append(store.CalSched, c)
	audit(u.Email, "tambah_jadwal_kalibrasi", fmt.Sprintf("calibration:%d", c.ID), "", nil, c)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 201, c)
}

func calToolUpsertHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok {
		return
	}
	if !calManage(u) {
		errJSON(w, 403, "peran Anda tidak berhak mengelola master alat")
		return
	}
	var in Tool
	if !decode(w, r, &in) {
		return
	}
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	in.Status = strings.TrimSpace(in.Status)
	in.PIC = strings.TrimSpace(in.PIC)
	if in.Code == "" || len(in.Code) > 60 || len(in.Name) < 3 || len(in.Name) > 200 {
		errJSON(w, 400, "kode dan nama alat wajib diisi")
		return
	}
	validStatus := map[string]bool{"": true, "Active": true, "Inactive": true, "Rusak": true,
		"Hilang": true, "Mutasi": true, "Not Calib": true, "Baru": true}
	if !validStatus[in.Status] {
		errJSON(w, 400, "status alat tidak dikenal")
		return
	}
	if in.PIC != "" && !calPICValid(in.PIC) {
		errJSON(w, 400, "PIC harus Internal, Eksternal, atau TERA")
		return
	}
	if in.IntervalMonths < 0 || in.IntervalMonths > 120 {
		errJSON(w, 400, "interval harus 0 sampai 120 bulan")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	snap := snapshot()
	in.Inactive = in.Status != "" && in.Status != "Active" && in.Status != "Baru"
	for i := range store.Tools {
		if strings.EqualFold(store.Tools[i].Code, in.Code) {
			before := store.Tools[i]
			in.ID = before.ID
			in.Origin = before.Origin
			// Field lama yang tidak dikirim form dipertahankan.
			if in.Parameter == "" {
				in.Parameter = before.Parameter
			}
			if in.Range == "" {
				in.Range = before.Range
			}
			if in.Resolution == "" {
				in.Resolution = before.Resolution
			}
			store.Tools[i] = in
			audit(u.Email, "ubah_alat_kalibrasi", "tool:"+in.Code, "", before, in)
			if !persistOrRollback(w, snap) {
				return
			}
			writeJSON(w, 200, in)
			return
		}
	}
	in.ID = store.NextID
	store.NextID++
	in.Origin = "manual"
	store.Tools = append(store.Tools, in)
	audit(u.Email, "tambah_alat_kalibrasi", "tool:"+in.Code, "", nil, in)
	if !persistOrRollback(w, snap) {
		return
	}
	writeJSON(w, 201, in)
}

func calExportHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	if _, ok := auth(w, r); !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	var b strings.Builder
	b.WriteString("periode;kode;nama;lokasi;jatuh_tempo;status;pic;interval_bulan;tanggal_realisasi;hasil;sertifikat;berikutnya\r\n")
	for _, v := range calibrationViews() {
		row := []string{v.Period, v.Code, v.Name, v.Location, v.DueDate, v.ComputedStatus,
			v.PIC, strconv.Itoa(v.IntervalMonths), v.RealizedDate, v.Result, v.CertificateNo, v.NextDueDate}
		for i, c := range row {
			row[i] = strings.ReplaceAll(strings.ReplaceAll(c, ";", ","), "\n", " ")
		}
		b.WriteString(strings.Join(row, ";") + "\r\n")
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=kalibrasi.csv")
	w.Write([]byte(b.String()))
}

// GET/POST /api/sparepart/requests — permintaan tanpa kode material.
// Buat: peran peminta (Operator/Shift Leader/SPV/Admin Sparepart/
// Administrator). Lihat: pengelola + Manajemen semua, peminta hanya
// miliknya. Peminta selalu akun login, tidak bisa diisi orang lain.
func sparepartRequestsHandler(w http.ResponseWriter, r *http.Request) {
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
		out := []SparepartRequest{}
		seeAll := u.Role == "sparepart" || u.Role == "admin" || u.Role == "management"
		for _, q := range store.SparepartRequests {
			if seeAll || q.RequestedBy == u.Email {
				out = append(out, q)
			}
		}
		writeJSON(w, 200, out)
		return
	}
	if !requireRole(w, u, "admin", "operator", "spv", "shiftleader", "sparepart") {
		return
	}
	var in struct {
		Name    string  `json:"name"`
		Spec    string  `json:"spec"`
		Qty     float64 `json:"qty"`
		Unit    string  `json:"unit"`
		Machine string  `json:"machine"`
		Line    string  `json:"line"`
		Reason  string  `json:"reason"`
		Date    string  `json:"date"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Spec = strings.TrimSpace(in.Spec)
	in.Unit = strings.TrimSpace(in.Unit)
	in.Machine = strings.TrimSpace(in.Machine)
	in.Line = strings.TrimSpace(in.Line)
	in.Reason = strings.TrimSpace(in.Reason)
	if len(in.Name) < 3 || len(in.Name) > 200 {
		errJSON(w, 400, "nama sparepart wajib diisi, minimal 3 karakter")
		return
	}
	if !finite(in.Qty) || in.Qty <= 0 || in.Qty > 1000000 {
		errJSON(w, 400, "jumlah harus lebih dari 0")
		return
	}
	if in.Unit == "" || len(in.Unit) > 30 {
		errJSON(w, 400, "satuan wajib diisi, contoh Pcs, Set, Meter")
		return
	}
	if len(in.Reason) < 5 || len(in.Reason) > 500 {
		errJSON(w, 400, "alasan atau kebutuhan wajib diisi, minimal 5 karakter")
		return
	}
	if len(in.Spec) > 500 {
		errJSON(w, 400, "spesifikasi terlalu panjang")
		return
	}
	if msg := validateLineMachine(in.Line, in.Machine, false); msg != "" {
		errJSON(w, 400, msg)
		return
	}
	date := todayWITA()
	if strings.TrimSpace(in.Date) != "" {
		if _, err := time.Parse("2006-01-02", in.Date); err != nil || in.Date > date {
			errJSON(w, 400, "tanggal permintaan tidak wajar")
			return
		}
		date = in.Date
	}
	snap := snapshot()
	q := SparepartRequest{ID: store.NextID, Date: date, Name: in.Name, Spec: in.Spec,
		Qty: in.Qty, Unit: in.Unit, Machine: in.Machine, Line: in.Line,
		Reason: in.Reason, RequestedBy: u.Email, Status: "MENUNGGU",
		CreatedAt: nowWITA()}
	store.NextID++
	store.SparepartRequests = append(store.SparepartRequests, q)
	audit(u.Email, "buat_permintaan_sparepart_baru",
		fmt.Sprintf("sparepart_request:%d", q.ID), in.Reason, nil, q)
	if !persistOrRollback(w, snap) {
		return
	}
	queuePushLocked(collectPushSubsLocked(roleSet("sparepart", "admin"), nil, u.Email),
		pushPayload{Title: "Permintaan sparepart baru",
			Body: q.Name + ", " + fmtNum(q.Qty) + " " + q.Unit,
			URL:  "/#sparepart-baru", Tag: fmt.Sprintf("ess-request-%d", q.ID),
			Kind: "permintaan_baru", Ref: strconv.Itoa(q.ID)})
	writeJSON(w, 201, q)
}

// POST /api/sparepart/requests/{id}/status {status, note}
// Hanya Admin Sparepart/Administrator. Status sah: MENUNGGU, DIPROSES,
// SELESAI, DITOLAK. Setiap perubahan tercatat audit.
func sparepartRequestStatusHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "sparepart", "admin") {
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 5 || parts[4] != "status" {
		errJSON(w, 404, "not found")
		return
	}
	id, err := strconv.Atoi(parts[3])
	if err != nil || id <= 0 {
		errJSON(w, 404, "permintaan tidak ditemukan")
		return
	}
	var in struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	in.Note = strings.TrimSpace(in.Note)
	if in.Status != "MENUNGGU" && in.Status != "DIPROSES" &&
		in.Status != "SELESAI" && in.Status != "DITOLAK" {
		errJSON(w, 400, "status harus Menunggu, Diproses, Selesai, atau Ditolak")
		return
	}
	if len(in.Note) > 500 {
		errJSON(w, 400, "catatan terlalu panjang")
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i := range store.SparepartRequests {
		if store.SparepartRequests[i].ID != id {
			continue
		}
		if store.SparepartRequests[i].Status == in.Status && in.Note == "" {
			writeJSON(w, 200, map[string]any{"request": store.SparepartRequests[i], "changed": false})
			return
		}
		snap := snapshot()
		before := store.SparepartRequests[i]
		store.SparepartRequests[i].Status = in.Status
		if in.Note != "" {
			store.SparepartRequests[i].Note = in.Note
		}
		store.SparepartRequests[i].UpdatedBy = u.Email
		store.SparepartRequests[i].UpdatedAt = nowWITA()
		audit(u.Email, "ubah_status_permintaan_sparepart_baru",
			fmt.Sprintf("sparepart_request:%d", id),
			sparepartRequestStatusLabel(before.Status)+" menjadi "+
				sparepartRequestStatusLabel(in.Status)+
				func() string {
					if in.Note != "" {
						return ": " + in.Note
					}
					return ""
				}(),
			before, store.SparepartRequests[i])
		if !persistOrRollback(w, snap) {
			return
		}
		writeJSON(w, 200, map[string]any{"request": store.SparepartRequests[i], "changed": true})
		return
	}
	errJSON(w, 404, "permintaan tidak ditemukan")
}

func stockState(m Material) map[string]any {
	return map[string]any{"code": m.Code, "stock": m.Stock, "stock_set": m.StockSet,
		"buffer_stock": m.BufferStock, "last_price": m.LastPrice,
		"price_set": m.PriceSet, "active": !m.Inactive}
}

// v1.28.0 template impor stok Excel (owner 21 Des: jangan CSV, bingung).
// Sheet "Impor Stok": baris 1 petunjuk, baris 2 judul kolom, baris 3 contoh
// (hapus sebelum kirim). Sheet "Petunjuk": cara isi singkat.
func stockTemplateHandler(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	u, ok := auth(w, r)
	if !ok || !requireRole(w, u, "sparepart", "admin") {
		return
	}
	sheets := []struct {
		Name   string
		Widths []int
		Rows   [][]string
	}{
		{"Impor Stok", []int{18, 42, 12, 12, 16}, [][]string{
			{"Isi stok akhir hasil opname. Hapus baris contoh sebelum kirim. Kosong = tidak diubah."},
			{"Kode Material", "Nama", "Stok", "Buffer", "Harga"},
			{"G1D20026", "SPRAY GUN MEIJI F110 (contoh, hapus baris ini)", "2", "1", "75000"},
		}},
		{"Petunjuk", []int{28, 80}, [][]string{
			{"Cara isi template impor stok"},
			{"Kode Material", "Wajib. Kode yang sudah terdaftar di ESS."},
			{"Nama", "Boleh dikosongkan, hanya untuk membantu membaca."},
			{"Stok", "Stok akhir hasil opname (bukan tambahan). Kosong = tidak diubah."},
			{"Buffer", "Stok minimum. Kosong = tidak diubah. Isi - untuk menghapus buffer."},
			{"Harga", "Harga satuan rupiah, tanpa titik/koma. Kosong = tidak diubah."},
			{"Kirim", "Di ESS: Pilih berkas Excel, isi alasan, Pratinjau impor, periksa baris Ditolak, lalu Konfirmasi."},
		}},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) { fw, _ := zw.Create(name); fw.Write([]byte(content)) }
	ct := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`
	for i := range sheets {
		ct += fmt.Sprintf(`<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
	}
	write("[Content_Types].xml", ct+"</Types>")
	write("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`)
	wb := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`
	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	for i, sh := range sheets {
		wb += fmt.Sprintf(`<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEsc(sh.Name), i+1, i+1)
		rels += fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}
	write("xl/workbook.xml", wb+"</sheets></workbook>")
	write("xl/_rels/workbook.xml.rels", rels+"</Relationships>")
	write("xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><color rgb="FFFFFFFF"/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FF00268C"/></patternFill></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/></cellXfs></styleSheet>`)
	for i, sh := range sheets {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols>`)
		for j, wd := range sh.Widths {
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, j+1, j+1, wd)
		}
		b.WriteString(`</cols><sheetData>`)
		for ri, row := range sh.Rows {
			fmt.Fprintf(&b, `<row r="%d">`, ri+1)
			for j, v := range row {
				style := ""
				if (i == 0 && ri == 1) || (i == 1 && ri == 0) {
					style = ` s="1"`
				}
				fmt.Fprintf(&b, `<c r="%c%d" t="inlineStr"%s><is><t>%s</t></is></c>`, 'A'+j, ri+1, style, xmlEsc(v))
			}
			b.WriteString(`</row>`)
		}
		b.WriteString(`</sheetData></worksheet>`)
		write(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), b.String())
	}
	zw.Close()
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=template-impor-stok.xlsx")
	w.Write(buf.Bytes())
}

// stockImportHandler: impor stok akhir (opname) + buffer + harga opsional.
// Kolom: kode,stok,buffer,harga[,alasan]. Alias Inggris diterima.
// Semantik per sel:
//
//	stok   kosong = tidak diubah; terisi = stok AKHIR absolut (bukan tambah),
//	       sehingga impor ulang berkas yang sama idempoten.
//	buffer kosong = tidak diubah; "-" = hapus buffer (null); angka = tetapkan.
//	harga  kosong = tidak diubah; <= Rp1 ditolak (aturan priceValid existing).
//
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
		if _, ok := hm["kode material"]; ok {
			headRow = i
			break
		}
	}
	if headRow < 0 {
		errJSON(w, 400, "judul kolom tidak ditemukan; gunakan template Excel: Kode Material, Nama, Stok, Buffer, Harga")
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
		code := cell(row, h, "kode material", "kode", "code", "material no", "material_no")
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
		MaterialID            int      `json:"material_id"`
		Code                  string   `json:"code"`
		Name                  string   `json:"name"`
		Unit                  string   `json:"unit"`
		Active                bool     `json:"active"`
		Stock                 float64  `json:"stock"`
		StockSet              bool     `json:"stock_set"`
		BufferStock           *float64 `json:"buffer_stock"`
		MovementClass         string   `json:"movement_class"`
		MovementClassAuto     string   `json:"movement_class_auto"`
		MovementClassOverride string   `json:"movement_class_override,omitempty"`
		Count                 int      `json:"count"`
		Qty                   float64  `json:"qty"`
		LastUsed              string   `json:"last_used"`
	}
	top := []topRow{}
	for _, m := range store.Materials {
		s := stats[m.ID]
		if s.Count == 0 {
			continue
		}
		top = append(top, topRow{MaterialID: m.ID, Code: m.Code, Name: m.Name,
			Unit: m.Unit, Active: !m.Inactive, Stock: m.Stock, StockSet: m.StockSet,
			BufferStock:   m.BufferStock,
			MovementClass: movementClass(m, round(m.Stock-res[m.ID]), stats90[m.ID]), MovementClassAuto: movementClassAuto(m, round(m.Stock-res[m.ID]), stats90[m.ID]), MovementClassOverride: m.MovementClassOverride,
			Count: s.Count, Qty: s.Qty, LastUsed: s.LastUsed})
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
