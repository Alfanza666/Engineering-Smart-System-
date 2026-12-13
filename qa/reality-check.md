# Reality Check ESS Go — Hana (Testing Reality Checker)

Tanggal cek: 10 Des 2026 ~06:47 WITA. Metode: GET saja ke live (tanpa POST), baca kode `main.go` (651 baris), periksa 4 screenshot integrator di `qa/`. Tidak ada data live yang diubah.

## Vonis: NEEDS WORK

Bukan gagal total — item redesign yang ditugaskan terbukti ada. Tapi bukti belum "overwhelming": journey approve tidak terbukti visual, tabel 390px terpotong, dan tidak ada log tes/test-results.json yang bisa dicek ulang. Default Reality Checker = NEEDS WORK sampai bukti lengkap, jadi belum LOLOS.

## Bukti per item

| # | Item | Hasil | Bukti |
|---|------|-------|-------|
| 1 | Live sehat | ✅ | `curl http://ess.alfanza.my.id/api/health` → HTTP 200, 0,82 dtk, `{"app":"ess-go","status":"ok"}`. GET `/` → HTTP 200, 0,96 dtk, 23.653 byte. |
| 2 | Label "Utility" tanpa "(tanpa shift)" | ✅ | `main.go:274` tab `>Utility</a>`, `main.go:280` `<h2 id="utilityTitle">Utility</h2>`; grep `tanpa shift` dan `shift` di main.go = 0 hasil; grep live HTML `tanpa shift` = 0. Screenshot desktop + 390 juga hanya "Utility". |
| 3 | Tidak ada `<pre>` JSON mentah | ✅ | grep `<pre` main.go = 0; grep live HTML `<pre` = 0. Preview/laporan tampil sebagai kartu/tabel (dashboard-390: kartu "Pratinjau: PDAM Produksi", "Laporan 09/12/2026"). |
| 4 | Riwayat ada (utility/POC/Good Issue) | ✅ kode+visual | `main.go:405` 'Riwayat utility', `:412` 'Riwayat POC', `:420` 'Riwayat Good Issue', dimuat `loadHistory()` `main.go:401`. Desktop screenshot: 3 tabel riwayat terisi (PDAM 100 M3 Rp2.000.000 OK; POC 100.676 pcs; Bearing SLS Disetujui). Live HTML memuat ketiga label (grep masing-masing 1). |
| 5 | Approve ada | ⚠️ kode ya, visual tombol TIDAK | Kode: tombol `Setujui` hanya untuk role sparepart/admin + status PENDING (`main.go:419-423`), handler `approveIssue` POST `/api/sparepart/issue/<id>/approve` (`main.go:432-437`), backend role-check 403 + set APPROVED/ApprovedBy (`main.go:615-627`). Visual: desktop hanya menunjukkan hasil akhir "Disetujui oleh sparepart@ess.demo"; dashboard-390 (operator) menunjukkan status menunggu tanpa tombol. **Tidak ada screenshot role sparepart/admin yang menampilkan tombol Setujui**, dan saya dilarang POST ke live, jadi journey approve tidak terverifikasi independen. Klaim integrator "approve lolos lokal" tidak disertai log tes di `qa/` (tidak ada `test-results.json`, hanya 4 PNG). |
| 6 | Screenshot 390px + desktop | ⚠️ ada, tapi tabel 390 terpotong | `ess-go-login-390.png` 390×844, `ess-go-utility-390.png` 390×2805, `ess-go-dashboard-390.png` 390×3694, `ess-go-desktop.png` 1280×2113 (semua 9 Des 22:45). Login 390 bersih. Tapi di dashboard-390 kolom tabel riwayat terpotong di kanan ("Readi…", "Has…", "Pem…", "Pemaka…") — konsisten dengan `.table-wrap{overflow-x:auto}` (`main.go:224`): bisa digeser, tapi kolom Status/Biaya/Tindakan tidak terlihat awal dan tidak ada petunjuk geser. Desktop menampilkan semua kolom. Ini inkonsistensi antar-perangkat. |
| 7 | Nav sticky | ⚠️ perlu cek visual ulang | Di dashboard-390 full-page, bar tab (Utility/POC/Sparepart/Laporan harian) menimpa area tombol "Kirim permintaan". `main.go:212` `nav.tabs{position:sticky;top:0;z-index:5}` — bisa artefak screenshot full-page, belum terbukti aman/bermasalah di scroll nyata. |
| 8 | Kredensial demo tampil publik | ⚠️ risiko sebelum data asli | Login-390 menampilkan akun+password demo (admin/operator/sparepart) dan live HTML memuat "Akun demo trial" (grep 1). Untuk trial berlabel "data demo, jangan isi data asli" ini disengaja, tapi wajib dicabut sebelum dipakai data asli. |
| 9 | Format tanggal | ⚠️ membingungkan | Input tanggal tampil `12/09/2026` (locale browser) sedangkan riwayat/pratinjau `09/12/2026` untuk hari yang sama (desktop + 390). Risiko salah baca tanggal. |

## Pemetaan role → aturan → keputusan → bukti

| Role/skill | Aturan spesifik (testing-reality-checker.md) | Keputusan vonis | Bukti yang bisa dicek |
|---|---|---|---|
| testing-reality-checker | "Default status is NEEDS WORK until overwhelming proof says otherwise" | Vonis NEEDS WORK, bukan LOLOS, meski item 1–4 lolos | Item 5–9 di atas: bukti approve visual kosong, tabel 390 terpotong |
| testing-reality-checker | "Never certify without complete screenshot evidence"; "Can't provide comprehensive screenshot evidence" = automatic fail trigger | Approve tidak disertifikasi | 4 PNG di `qa/`; tidak satu pun menampilkan tombol Setujui; `qa/test-results.json` tidak ada |
| testing-reality-checker | "Cross-check every claim against actual files, screenshots… never take a report at face value" | Klaim integrator "login/utility/POC/issue/approve/report lolos lokal" hanya diterima sebagian | Login/utility preview+save/POC/issue/report terlihat di dashboard-390 (pesan tersimpan + pratinjau + laporan); approve hanya hasil akhir di desktop, tanpa log tes |
| testing-reality-checker | "Flag cross-device inconsistencies immediately" | Tabel 390 terpotong dicatat sebagai penghalang | dashboard-390 kolom terpotong vs desktop utuh; `main.go:224` overflow-x:auto |
| testing-reality-checker | "Reference evidence, be specific" | Setiap item diikat file:baris/screenshot/curl | Tabel bukti per item di atas |

## Syarat naik ke LOLOS

1. Screenshot role sparepart/admin di 390px yang menampilkan tombol "Setujui" pada permintaan PENDING + screenshot sesudah approve (status Disetujui + sisa stok), atau log tes lokal yang bisa dicek ulang (file di `qa/`).
2. Tabel riwayat 390px: kolom penting (Status/Tindakan) terlihat tanpa geser, atau ada petunjuk geser yang jelas — buktikan dengan screenshot 390 baru.
3. Konfirmasi nav sticky tidak menimpa konten saat scroll nyata di 390px (screenshot viewport, bukan full-page).
4. Sebelum data asli: cabut daftar kredensial demo dari halaman login live.

Catatan jujur: yang sudah terbukti kuat — health live 200 <1 dtk, label Utility bersih, nol `<pre>`, riwayat 3 modul tampil sebagai tabel, preview/save/POC/issue/report terlihat bekerja di screenshot. Yang menahan vonis murni kekurangan bukti approve + tampilan tabel mobile, bukan bukti kegagalan fungsi.
