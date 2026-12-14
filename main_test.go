package main

import (
	"archive/zip"
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"math/big"
	"strings"
	"testing"
	"time"
)

// Known-answer vector RFC 8291 section 5 / Appendix A.
func TestEncryptPushRFC8291(t *testing.T) {
	uaPub, err := b64urlDecode("BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4")
	if err != nil {
		t.Fatal(err)
	}
	auth, _ := b64urlDecode("BTBZMqHH6r4Tts7J_aSIgg")
	asPrivRaw, _ := b64urlDecode("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	salt, _ := b64urlDecode("DGv6ra1nlYgDCS1FRnbzlw")
	eph, err := ecdh.P256().NewPrivateKey(asPrivRaw)
	if err != nil {
		t.Fatal(err)
	}
	body, err := encryptPushPayload([]byte("When I grow up, I want to be a watermelon"),
		uaPub, auth, eph, salt)
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := b64url(body); got != want {
		t.Fatalf("RFC8291 body mismatch\n got %s\nwant %s", got, want)
	}
	if len(body) != 144 {
		t.Fatalf("body len %d, want 144", len(body))
	}
}

func TestVapidJWTES256Raw(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oldPriv, oldPub := vapidPriv, vapidPub
	defer func() { vapidPriv, vapidPub = oldPriv, oldPub }()
	vapidPriv = priv
	vapidPub = elliptic.Marshal(elliptic.P256(), priv.PublicKey.X, priv.PublicKey.Y)
	h, err := vapidAuthHeader("https://fcm.googleapis.com/fcm/send/abc", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "vapid t=") || !strings.Contains(h, ", k="+b64url(vapidPub)) {
		t.Fatalf("header bentuk salah: %s", h)
	}
	jwt := strings.TrimSuffix(strings.TrimPrefix(h, "vapid t="), ", k="+b64url(vapidPub))
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts %d", len(parts))
	}
	claimsRaw, _ := b64urlDecode(parts[1])
	var claims map[string]any
	if json.Unmarshal(claimsRaw, &claims) != nil || claims["aud"] != "https://fcm.googleapis.com" {
		t.Fatalf("claims salah: %s", claimsRaw)
	}
	sig, _ := b64urlDecode(parts[2])
	if len(sig) != 64 {
		t.Fatalf("sig raw r||s harus 64 byte, dapat %d", len(sig))
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	if !ecdsa.Verify(&priv.PublicKey, digest[:], r, s) {
		t.Fatal("verifikasi ES256 gagal")
	}
}

func TestPushEndpointAllowlist(t *testing.T) {
	ok := []string{
		"https://fcm.googleapis.com/fcm/send/abc",
		"https://web.push.apple.com/abc",
		"https://updates.push.services.mozilla.com/wpush/v2/abc",
		"https://wns2-bn3p.notify.windows.com/w/?token=abc",
	}
	for _, ep := range ok {
		if !validPushEndpoint(ep) {
			t.Errorf("harus diterima: %s", ep)
		}
	}
	bad := []string{
		"http://fcm.googleapis.com/fcm/send/abc",
		"https://evil.example.com/push",
		"https://fcm.googleapis.com.evil.example.com/push",
		"https://push.apple.com.evil.example.com/push",
		"https://127.0.0.1:3200/api/backup",
		"https://fcm.googleapis.com:8443/fcm/send/abc",
		"https://user:pass@fcm.googleapis.com/fcm/send/abc",
		"",
	}
	for _, ep := range bad {
		if validPushEndpoint(ep) {
			t.Errorf("harus ditolak: %s", ep)
		}
	}
}

func TestMasterLineMesin(t *testing.T) {
	if len(masterLines) != 5 || len(masterMachines) != 69 {
		t.Fatalf("master lines=%d machines=%d", len(masterLines), len(masterMachines))
	}
	if validateLineMachine("WB", "KOMPRESOR", true) != "" {
		t.Fatal("WB+KOMPRESOR harus sah")
	}
	if validateLineMachine("Line WB", "KOMPRESOR", true) == "" {
		t.Fatal("Line WB harus ditolak (bukan nilai master)")
	}
	if validateLineMachine("No Line", "Mesin Bebas", true) == "" {
		t.Fatal("mesin bebas harus ditolak")
	}
	if validateLineMachine("Utility", "", false) != "" {
		t.Fatal("permintaan baru: mesin kosong boleh")
	}
	if lineLabelGo("Line WB") != "WB" || lineLabelGo("WB") != "WB" ||
		lineLabelGo("Line 2") != "Line 2" {
		t.Fatal("lineLabelGo salah")
	}
}

func TestEG001Workbook(t *testing.T) {
	rows := []egRow{}
	for i := 0; i < 14; i++ {
		rows = append(rows, egRow{Machine: "KOMPRESOR", Line: "Utility",
			Material: "G5300382V-Belt A-61", Unit: "Pcs", Giver: "Pemberi\n\u2713 14-12-2026 09:00", Receiver: "Pengambil",
			Time: "18:57", User: "SCM", Note: "", Qty: 0.66})
	}
	b := eg001Workbook("14 Desember 2026", rows, "Pengekspor\n\u2713 14-12-2026 16:00", "Penyetuju\n\u2713 14-12-2026 09:00")
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		content, _ := io.ReadAll(rc)
		rc.Close()
		names[f.Name] = string(content)
		if strings.Contains(f.Name, "externalLink") {
			t.Fatalf("external link tidak boleh ada: %s", f.Name)
		}
	}
	if _, ok := names["xl/worksheets/sheet2.xml"]; !ok {
		t.Fatal("14 baris harus jadi 2 sheet EG-001")
	}
	wb := names["xl/workbook.xml"]
	if !strings.Contains(wb, `name="EG-001-1"`) || !strings.Contains(wb, `name="EG-001-2"`) || !strings.Contains(wb, `name="Verifikasi QR"`) {
		t.Fatal("nama sheet salah: " + wb)
	}
	if strings.Contains(wb, "absPath") || strings.Contains(wb, "externalReference") {
		t.Fatal("workbook membawa sisa template asal")
	}
	s1 := names["xl/worksheets/sheet1.xml"]
	for _, want := range []string{"PT. Nippon Indosari Corpindo,Tbk", "EG-001",
		"Form Permintaan &amp;  Penggunaan Spare Part", "Banjarmasin",
		"Permintaan Spare Part", "Penggunaan Spare Part", "Keterangan",
		"Paraf Pemberi (Spare Part)", "Paraf User (Produksi)",
		"WAJIB di retur", "Dibuat Oleh", "Diperiksa/Disetujui Oleh",
		"KOMPRESOR", "14 Desember 2026", "G5300382V-Belt A-61", "paraf QR", "Pengekspor", "Penyetuju", "SCM", `orientation="landscape"`, `scale="67"`} {
		if !strings.Contains(s1, want) {
			t.Errorf("sheet1 tidak memuat %q", want)
		}
	}
}

func TestEG001HarianHelper(t *testing.T) {
	if got := dateLabelID("2026-12-14"); got != "14 Desember 2026" {
		t.Errorf("dateLabelID = %q", got)
	}
	for in, want := range map[string]string{"PCS": "Pcs", "L": "Liter", "ROL": "Roll", "M": "Meter", "PAK": "Pack", "UN": "Unit", "KAN": "KAN"} {
		if got := satuanEG001(in); got != want {
			t.Errorf("satuanEG001(%q) = %q, mau %q", in, got, want)
		}
	}
	if got := parafElektronik("Nama", waktuParafID("2026-12-14T15:40:00+08:00")); got != "Nama\n\u2713 14-12-2026 15:40" {
		t.Errorf("parafElektronik = %q", got)
	}
}

func TestApprovalDuaTahapHelper(t *testing.T) {
	is := Issue{ID: 7, Date: "2026-12-14", Status: "PENDING"}
	if approvalStageOf(is) != 1 || stageRole(1) != "shiftleader" || stageRole(2) != "spv" {
		t.Fatal("tahap/peran salah")
	}
	is.Status = "PENDING_L2"
	if approvalStageOf(is) != 2 || !isPendingIssue(is.Status) {
		t.Fatal("PENDING_L2 harus menunggu L2")
	}
	is.L1By, is.L1At, is.L1Code = "sl", "2026-12-14T10:00:00+08:00", "EG001-20261214-7-L1-ABC234"
	is.L1Hash = issueDocHash(is, 1, is.L1Code, is.L1By, is.L1At)
	if !approvalValid(is, 1) {
		t.Fatal("L1 harus sah")
	}
	is.Qty = 99 // isi berubah sesudah approval
	if approvalValid(is, 1) {
		t.Fatal("isi berubah harus tidak sah")
	}
	if _, err := qrPNG(approvalVerifyURL(is.L1Code), 4); err != nil {
		t.Fatal(err)
	}
}
