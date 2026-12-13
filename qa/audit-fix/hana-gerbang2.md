# Hana — Gerbang 2 Fase 2 (data/laporan jujur): RED di v1.5.0

## 1. Verdict dan angka RED

**NEEDS WORK (RED).** Probe `qa/audit-fix/hana-gerbang2.mjs` dijalankan
terhadap binary existing v1.5.0 (`ess-go-fase1`, health `version=v1.5.0`)
pada 13 Des 2026: **11/34 PASS, 23 FAIL, exit 1**. Bukti mentah:
`qa/audit-fix/hana-gerbang2-v150.log` dan
`qa/audit-fix/hana-gerbang2-results.json`.

| Kelompok | PASS | FAIL | ID gagal |
|---|---:|---:|---|
| H5 stok/persetujuan/harga | 5/11 | 6 | H5-3, H5-4a, H5-4c, H5-5a, H5-6b, H5-6c |
| M2 basis setara/hari kosong | 0/6 | 6 | M2-1 s.d. M2-6 |
| M6 import pratinjau/audit | 1/5 | 4 | M6-1a, M6-1b, M6-3, M6-4 |
| M7 anggaran/tarif | 0/7 | 7 | M7-1 s.d. M7-7 |
| Regresi | 5/5 | 0 | — |

Yang sudah benar di v1.5.0 dan tidak boleh regresi: permintaan dari stok 0
ditolak 400 (H5-1), approve saat stok 0 ditolak 400 dan permintaan tetap
PENDING (H5-2), nilai stok secara numerik sudah mengecualikan harga 0
(H5-6a), laporan baris import sudah menyebut duplikat/gagal (M6-2), dan
seluruh regresi rumus (poin 4).

## 2. Ruang lingkup dan isolasi staging

- Probe mengikuti pola `hana-gerbang1.mjs`: men-spawn binary sendiri di
  port 3351–3354, `ESS_DATA` + berkas kredensial admin di direktori
  `/tmp/ess-hana-g2-*` terpisah per skenario (A: H5+M6, B: M2, C: M7,
  D: regresi), lalu mematikannya. **Produksi/data live tidak disentuh,
  `main.go` tidak diedit, tidak ada deploy.**
- `ESS_BIN` menunjuk binary yang diuji; tanpa `ESS_BIN`, probe membangun
  `main.go` dengan `go build` bila Go tersedia di PATH, selain itu memakai
  binary existing `ess-go-fase1`. Di mesin ini Go tidak ada di PATH,
  sehingga bukti RED memakai `ess-go-fase1` (v1.5.0) secara eksplisit.
- Endpoint yang belum ada menghasilkan FAIL terbaca (status + jalur yang
  dicoba), bukan crash: mis. anggaran `PUT /api/config/budget->404`,
  tarif `PUT /api/config/meters/2/tariff->404` untuk Administrator.
- Definisi kasus mengikuti tugas koordinator Fase 2. Catatan jujur:
  `matriks-temuan.md` lama masih menandai H5/M2/M6/M7
  **BLOCKED-DEFINISI**; definisi tertulis di tugas + kontrak probe di
  poin 5 adalah definisi yang dipakai gerbang ini. Koordinator perlu
  memperbarui matriks agar tidak ada dua definisi berjalan.

## 3. Hasil per temuan (bukti dari log v1.5.0)

### H5 — stok, persetujuan, harga
- **FAIL H5-3** pengeluaran tanpa persetujuan tercatat: import Good Issue
  tanpa approver langsung menjadi `APPROVED` dengan
  `approved_by="ORS (impor)"`, stok tidak berkurang (tetap 3). Ini jalur
  pengeluaran yang melewati persetujuan manusia tercatat.
- **FAIL H5-4a/4c** stok awal import tanpa alasan diterima diam-diam
  (stok 7, harga 2.000 tercipta); audit import hanya hitungan
  `{sukses,dilewati,gagal}` tanpa alasan dan tanpa sebelum/sesudah per
  material. Import beralasan diterima (H5-4b PASS) tetapi alasannya tidak
  tercatat di audit.
- **FAIL H5-5a** harga berubah tanpa alasan: barang masuk harga 9.999
  dengan catatan kosong diterima 201 dan menimpa harga 1.000. Harga
  beralasan + audit sebelum/sesudah sudah bekerja (H5-5b PASS).
- **FAIL H5-6b/6c** harga belum valid tidak terflag (material stok 5
  harga 0 tampil apa adanya, tidak ada field penanda di material/overview)
  dan barang masuk harga 0 menimpa harga valid 1.500 menjadi 0.

### M2 — basis setara dan hari kosong
- **FAIL M2-1/M2-2/M2-6** perbandingan parsial-vs-penuh tanpa label:
  bulan ini (1–13 Des) Rp620.000 dibandingkan `utility_prev_month`
  Rp28.365.000 (November penuh), padahal basis setara 1–13 Nov =
  Rp2.015.000. Tidak ada field basis setara dan tidak ada label
  "periode yang sama" di API maupun UI.
- **FAIL M2-3/M2-4/M2-5** hari kosong menjadi nol: tren laporan bulanan
  2026-12-02 `cost=0`, ekspor CSV `;2026-12-02;Rp0;...`, days30
  `utility_cost=0, poc=0`. Hari belum diisi tidak bisa dibedakan dari
  pemakaian nol sungguhan.

### M6 — import pratinjau dan audit
- **FAIL M6-1a/1b** tidak ada mode pratinjau: `POST
  /api/import/materials?preview=1` tetap menyimpan (material
  `QA-M6-NEW` tercipta, audit bertambah 14→15) dan respons tidak memuat
  flag pratinjau.
- **FAIL M6-3** audit import tidak memuat sebelum/sesudah yang bisa
  ditelusuri (hanya hitungan baris).
- **FAIL M6-4** UI import hanya menampilkan 3 baris mentah pertama tanpa
  status duplikat/gagal per baris sebelum import dijalankan
  (screenshot `hana-g2-import-pratinjau-390.png`).

### M7 — anggaran dan tarif
- **FAIL M7-1 s.d. M7-4** tidak ada endpoint anggaran/tarif:
  anggaran 404/405 untuk semua kandidat, tarif Gas LPG 404 untuk
  Administrator (operator kebetulan 403 karena gerbang admin lama di
  `/api/config/meters/`, bukan karena fitur tarif ada). Tidak ada audit
  perubahan anggaran/tarif.
- **FAIL M7-5** konsekuensinya histori tidak bisa dibuktikan berubah
  tarif: biaya gas hari ini tetap Rp192.790 (tarif lama), bukan
  Rp200.000. Biaya lama sendiri utuh Rp192.790/hari.
- **FAIL M7-6** layar Pengaturan hanya angka awal meter; pilihan meter
  Air PDAM/Solar/Listrik WBP/Listrik LWBP — **Gas LPG tidak ada**, tidak
  ada pengaturan anggaran/tarif (screenshot
  `hana-g2-pengaturan-tarif-390.png`, ditinjau Hana).
- **FAIL M7-7** donut Beranda tetap basis permintaan 50% +
  "Anggaran bulanan belum diatur" karena anggaran tidak bisa diatur
  (screenshot `hana-g2-donut-anggaran-390.png`).

## 4. Regresi (wajib tetap hijau)

Semua PASS di v1.5.0, menjadi pagar Fase 2:
- **REG-1/REG-2** total utility 5 meter persis Rp6.471.930
  (WBP 1×1.000×1.553,67 + LWBP 1×1.000×1.035,78 + PDAM 8,7×20.000 +
  Gas 120 kg×19.279 + Solar 90×15.500), sama di batch dan laporan
  bulanan.
- **REG-3** POC bulanan 3.000 pcs sama di laporan dan overview.
- **REG-4** Beranda tab Bulan = laporan bulanan per meter (Listrik
  2.000 kWh, Air 8,7 m³, Gas 120 kg, Solar 90 Liter).
- **REG-5** donut jujur saat anggaran belum diatur: 75% "dari permintaan
  bulan ini disetujui" (disetujui Rp30.000, menunggu Rp10.000).

## 5. Kontrak implementasi yang probe harapkan

Integrator bebas memilih di antara kandidat berikut; probe menerima
semuanya, tetapi tidak menerima diam-diam menyimpan/mengarang:

- **Pratinjau import:** `POST /api/import/{kind}?preview=1` (atau
  `dry_run=1`) → 200 `{preview:true, results:[{row,status,detail}]}`
  tanpa menyimpan dan tanpa entri audit baru. UI menampilkan status
  per baris (siap/duplikat/gagal) sebelum tombol import dijalankan.
- **Alasan stok awal:** kolom CSV `reason`/`alasan` atau query
  `?reason=`; baris stok>0/harga>0 tanpa alasan ditolak/dilewati dan
  dilaporkan. Audit per material memuat alasan + sebelum/sesudah
  stok & harga.
- **Pengeluaran import:** tanpa approver tercatat, baris Good Issue
  tidak boleh menjadi `APPROVED` (ditolak/dilewati atau PENDING).
  Bila riwayat ORS sah harus masuk, approver nyata wajib jadi kolom
  wajib — bukan string `"ORS (impor)"`.
- **Harga:** perubahan harga tanpa alasan ditolak; harga 0/kosong tidak
  menimpa harga valid dan materialnya terflag (mis. `price_valid:false`
  atau hitungan harga-belum-valid di overview) serta tidak masuk nilai
  stok.
- **Basis setara:** field pembanding tanggal-yang-sama (mis.
  `utility_prev_month_same_period`/`comparison`) + label teks
  "periode yang sama"/rentang tanggal di API dan UI; hari kosong
  `cost:null`/status belum diisi di tren, ekspor, dan days30
  (termasuk POC null, bukan 0).
- **Anggaran:** `PUT|POST /api/config/budget {amount, reason}` atau
  `PUT /api/config` berfield anggaran; hanya role berhak
  (Administrator di probe), operator 403, alasan wajib, audit
  sebelum/sesudah, terbaca di `GET /api/config`, donut Beranda
  beralih basis ke anggaran dengan label eksplisit.
- **Tarif:** `PUT|POST /api/config/meters/{id}/tariff {tariff, reason}`
  atau `/api/config/tariffs/{id}`, termasuk meter 2 Gas LPG yang juga
  muncul di pilihan tarif UI Pengaturan; biaya lama tidak dihitung
  ulang, biaya baru memakai tarif baru.

## 6. Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan Hana | Bukti yang bisa dicek |
|---|---|---|---|
| Reality Checker (`agency-agents/testing/testing-reality-checker.md`) | Default NEEDS WORK; tolak klaim tanpa bukti; cross-check klaim vs implementasi nyata | Verdict NEEDS WORK; setiap kasus Fase 2 diuji di staging terisolasi, screenshot 390px ditinjau sendiri (Pengaturan tanpa Gas LPG, donut basis permintaan) | `hana-gerbang2-v150.log` 23 FAIL nyata; `hana-g2-*-390.png` |
| test-driven-development | RED dulu: tulis tes, saksikan gagal karena alasan yang benar (fitur belum ada), baru kode; satu perilaku per cek, nama jelas | Probe ditulis sebelum patch Fase 2 dan dibuktikan RED exit 1 di v1.5.0; kegagalan adalah perilaku hilang (404 endpoint, APPROVED tanpa approver, Rp0 hari kosong), bukan typo/setup — regresi 5/5 membuktikan harness sehat | Log + `hana-gerbang2-results.json` (`version=v1.5.0`, 11/34) |
| webapp-testing | Reconnaissance-then-action; tunggu render; selector dari DOM nyata; viewport perangkat nyata | Selector dari DOM existing (`#utilPeriod`, `#uboxList`, `#costBody`, `#impKind/#impFile/#impPreview`, layar `pengaturan`), viewport 390×844 Asia/Makassar, request import UI dicatat | `hana-gerbang2.mjs` fungsi `loginUi`/`attempt`; screenshot `hana-g2-*-390.png` |

## 7. Syarat lolos Gerbang 2 dan catatan risiko

1. `ESS_BIN=<binary Fase 2> node qa/audit-fix/hana-gerbang2.mjs` exit 0
   (34/34), log + results JSON dilampirkan, screenshot 390px ditinjau
   Hana. Probe Gerbang 1 juga wajib tetap hijau (21/21) dan regresi
   lama tidak merah baru.
2. Deploy hanya sesudah itu, dengan backup, lalu verifikasi eksternal
   https://ess.alfanza.my.id (health + login + Beranda + Pengaturan);
   "API health OK" saja bukan bukti selesai.
3. Risiko keputusan yang koordinator/owner perlu sadari sebelum
   implementasi: (a) mewajibkan alasan pada import stok awal mengubah
   alur import master ORS yang sekarang bebas alasan — template dan
   copy UI harus ikut berubah; (b) menolak import Good Issue tanpa
   approver mengubah alur riwayat ORS — pilih kolom approver wajib
   atau status PENDING, jangan diam-diam APPROVED; (c) hari kosong
   menjadi null mengubah kontrak JSON tren/days30 — konsumen UI/grafik
   harus menangani null sebagai celah, bukan nol.
4. Di luar gerbang ini tetapi terlihat di screenshot staging:
   judul kartu layar Pengaturan/Import tertutup header saat dibuka
   lewat hash langsung. Dicatat sebagai observasi UI, bukan cek
   Gerbang 2; verifikasi di Fase 4.
