# ESS Go v0e — Laporan Perbaikan Bug + Slop + Deploy

- Tanggal: 12 Des 2026. Peran: Frontend Developer (agency-agents
  `engineering/engineering-frontend-developer.md`).
- Hasil uji ulang: **70/70 PASS** (`qa/v0e-after-test.mjs`,
  `qa/v0e-after-test.log`, `qa/v0e-after-results.json`), console/page
  error **0**, screenshot sesudah di `qa/v0e-after/` (390px semua layar +
  desktop Beranda/Utility). Server uji lokal terisolasi 127.0.0.1:3341,
  jam dibekukan 12 Des 2026 08:00 WITA.
- Deploy: **live** https://ess.alfanza.my.id — `/api/health` 200
  `{"app":"ess-go","status":"ok","version":"v0e"}`, homepage 200,
  HTML byte-identik dengan yang diuji (sha256
  `aaf8de21d957d2cd0c5bff69a7854cf19ff74e954b8032dcadc062949427ebe6`).
  Backup di VPS 1: `/root/ess-go/ess-go.bak-v0e-pre` +
  `ess-data.json.bak-v0e-pre`; hash data live tidak berubah saat deploy
  (`4a863d8b…`). Proses lama `./ess-go` (cwd /root/ess-go, tanpa systemd)
  diganti proses baru PID 3573140 port 3200; Traefik/aplikasi lain tidak
  disentuh.
- Kontrak API lama tidak berubah; endpoint baru aditif:
  `POST /api/logout`, `POST /api/sparepart/issue/{id}/reject`.

## Tabel bug B-01..B-35

| ID | Perbaikan (file:baris) | Bukti uji ulang |
|---|---|---|
| B-01 | Input teks + `parseID` koma desimal Indonesia (`main.go:812`) | PASS B-01: `20.985,33` → pemakaian 100 m³ |
| B-02 | Endpoint + tombol **Tolak** (approver) dan **Batalkan** (pembuat) (`main.go:963`, handler issue) | PASS B-02 tolak, B-21b; edit/hapus reading/POC **ditunda** (keputusan owner, lihat bawah) |
| B-03 | Sisip lampau divalidasi ke tetangga sesudahnya + `recalcMeter` hitung ulang rantai (`main.go:279,349`) | PASS B-03: kemarin 100, hari ini 30 (bukan 330) |
| B-04 | `checkDate` valid + tidak masa depan (WITA) di utility/POC/laporan (`main.go:125`) + `max` di UI | PASS B-04a..f (400 semua) |
| B-05 | Qty >0, bulat untuk Pcs, ≤ stok tersedia; approve guard qty/stok | PASS B-05 UI 0/1,5/999/−5 + API −5/1e9/pecahan 400 |
| B-06 | Kunci submit per form `submitting` (`main.go:836`) | PASS B-06: 5× Enter = 1 issue |
| B-07 | POC pcs bulat >0 ≤10jt, berat 0<w≤10; ringkasan guard pcs>0, `rp()` penuh | PASS B-07a/b (100.676 pcs, 45,3 ton, tanpa Infinity), API −500/−2/1.5 = 400 |
| B-08 | Batas nilai/pemakaian per meter + NaN/Inf ditolak (`main.go:322`); konfirmasi UI SUSPECT/lewat batas/biaya >Rp100jt; pill Perlu dicek tampil juga tanpa batas | PASS B-08: 1e308 & Solar 999999 = 400 |
| B-09 | `overflow-wrap:anywhere`, `min-width:0`, antrean flex-wrap | PASS B-09 overflow=0, alasan 150 huruf tanpa spasi |
| B-10 | Login kosong tanpa hint; logout mencabut token; sesi kedaluwarsa 12 jam; lockout 5 gagal/15 mnt per email+IP | PASS B-10/S-13, B-10b (401 sesudah logout), B-10c (429) |
| B-11 | `sessMu sync.RWMutex` untuk map sesi | Build `-race`, 90 login+akses paralel: 0 DATA RACE |
| B-12 | File korup dikarantina `.corrupt-<ts>` + log keras; `save()` atomik tmp+fsync+rename + backup `.bak`, error → rollback (`main.go:141,176,185`) | Uji korup: file terkarantina utuh, server sehat; data.json + .bak ada sesudah uji |
| B-13 | Cek method 405 semua endpoint; JSON rusak 400; preview parse ketat | PASS B-13a..d |
| B-14 | Pesan approve di layar aktif (`#homeMsg`/`#sMsg`); `loadAll` tidak reset scroll/layar | PASS B-14: pesan terlihat di Beranda |
| B-15 | Sparepart tanpa antrean = Beres; Utility hitung 5 meter; POC 0 ditolak | PASS B-15a/b (5 dari 5 meter) |
| B-16 | Kotak utility 4 baris tanpa sub/meta/ellipsis (S-01) | PASS B-16 overflow=0, screenshot beranda-390 |
| B-17 | Subjudul "Semua permintaan tercatat"; kolom Total dihapus; CSV BOM + `;` + tanggal dd/mm/yyyy + nama file bertanggal | PASS B-17, B-17csv, B-17b |
| B-18 | `rpShort` miliar → `Rp15,43 M` (`main.go:795`) | PASS B-18 |
| B-19 | Form dibersihkan sesudah simpan; draft localStorage; `pushState`+`hashchange` (Back jalan) | PASS B-19a..e |
| B-20 | `novalidate` + pesan Indonesia; email case-insensitive; pesan negatif spesifik | PASS B-20a/b/c + preview abc 400 |
| B-21 | Tombol Setujui disembunyikan untuk permintaan sendiri; konfirmasi sebelum approve/tolak | PASS B-21a/b |
| B-22 | Desktop main 960px, grid 7/5, sidebar clay | PASS B-22 main=960, screenshot desktop |
| B-23 | Count-up dihapus, nilai langsung benar | PASS B-23: LWBP 3.000 langsung |
| B-24 | Tren banding hari berdata terakhir berlabel; tren meter = 7 hari kalender berlabel tanggal; rata-rata grafik hanya hari berdata | PASS B-24a + caption grafik |
| B-25 | Laporan memperingatkan meter belum lengkap (nama meter) + POC belum diisi | PASS B-25 |
| B-26 | 401 → token dibersihkan + pesan "Sesi berakhir" (`main.go:835`); password dikosongkan sesudah logout | PASS B-26, B-26a |
| B-27 | Reservasi pending: qty ≤ stok − dipesan; stok menipis/habis ditandai; info "dipesan" | PASS B-27 (tersedia 14 dari stok 15) |
| B-28 | Riwayat maks 20 + tombol lebih banyak + kotak cari; `loadAll` paralel 5 endpoint, laporan 7 hari dihitung lokal | PASS B-28 |
| B-29 | Target sentuh ≥44px, label POC di nav, font ≥11px | PASS B-29/S-11 |
| B-30 | Favicon SVG; `Cache-Control: no-cache`, nosniff, frame deny, referrer | PASS B-30 |
| B-31 | Copy Indonesia: Angka meter, Gudang 4000, Gas LPG/Solar, tanpa "verifikasi ORS", sapaan tanpa peran | PASS B-31 |
| B-32 | Tabel laporan 3 kolom, tanggal `12 Des` nowrap | Screenshot laporan-390 |
| B-33 | Kartu grafik/antrean kosong disembunyikan; biaya ringkas 2 baris | PASS B-33/S-04 |
| B-34 | Pesan duplikat satu kalimat | PASS B-34 |
| B-35 | Satuan antrean dari material | PASS B-35 (2 Pcs) |

Alur normal tetap jalan (dalam uji yang sama): login 3 akun, utility
simpan+tren, POC simpan+ringkasan, Good Issue+approve (stok 20→18),
tolak, laporan+CSV.

## Tabel slop S-01..S-22

| ID | Bukti |
|---|---|
| S-01 | Kotak 4 baris, Belum diisi kuning, tanpa ellipsis — beranda-390/kosong |
| S-02 | `.screen.active{display:grid;gap:16px}` semua layar |
| S-03 | Desktop 960px grid 7/5, sidebar clay, brand "ESS", datechip dihapus — beranda-desktop |
| S-04 | Kartu kosong disembunyikan, Aksi Cepat dihapus, biaya 2 angka |
| S-05 | Tabel 3 kolom, tanggal ringkas, stok jadi daftar `.row` |
| S-06 | Kepala kartu seragam, tombol penuh/dua sama lebar 48px, chip info |
| S-07 | Token tipe 6 ukuran/3 berat (16px input & 17px ubox-big sesuai audit) |
| S-08 | 4 token radius, ubox pastel `--field` tanpa border putih |
| S-09 | Kicker kalimat biasa, tanpa pengulangan judul, page-head dihapus |
| S-10 | `.bar.normal/near/over`, garis batas emas, konstanta token JS `C`, `.note-danger` |
| S-11 | Nav POC berlabel, ikon gauge utuh, badge berborder, padding bawah 104px |
| S-12 | Topbar tanpa kartu, Keluar tombol secondary |
| S-13 | Login kosong, tanpa hint, tombol mata, judul 20px — login-390 |
| S-14 | Angka meter/Gudang/anggaran/isi­an, kalimat minta-maaf & "Dipilih:" dihapus, label meter dipetakan |
| S-15 | Satu format `rp()`; nol = "Belum ada permintaan"/"—"; hint pcs terformat |
| S-16 | Pratinjau nampan pastel; riwayat chip tanpa garis; msg flex |
| S-17 | Chevron select SVG, spinner angka hilang, kalender redup, fokus ring lembut |
| S-18 | Pola kosong terpusat + tombol tindakan POC |
| S-19 | Pill semantik (menunggu=biru), ikon lingkaran kosong, link 44px |
| S-20 | Batang rx8 maks 34, label Rata-rata, caption batang emas, titik tren putih |
| S-21 | Stagger semua layar sekali, press state merata, hover naik shadow |
| S-22 | Footer desktop saja, title "ESS — Plant Banjarmasin", caret/scrollbar token |

Grep gerbang: tidak ada `font-size` literal selain 16px input/17px
ubox-big (keduanya persis audit), tidak ada hex di luar `:root` kecuali
cermin token JS `C` + favicon, radius hanya token.

## Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| agency-agents Frontend Developer | Mobile-first, WCAG AA, komponen reusable, uji nyata | Satu sistem kartu/kepala/tombol semua layar; target ≥44px; aria-label tren | Screenshot 390+desktop; PASS B-29 |
| bahasa-indonesia | Kalimat lugas repo-natural, istilah plant dipertahankan | Reading→Angka meter, budget→anggaran, Good Issue/Utility dipertahankan | PASS B-31; copy di main.go |
| no-slop-ui | Tanpa kartu kosong/metric-grid, spacing 4px, tanpa dead space | Kartu kosong sembunyi, Aksi Cepat hapus, token spacing | PASS B-33/S-04 |
| hallmark | Floor #1 token warna/font, #9 label bukan tracked-caps, #11 satu radius per nesting | Blok token v0e persis audit; kicker kalimat biasa; 4 radius | Grep gerbang di atas |
| impeccable (Operate) | Brief menang (clay owner), scanability, states dirancang | Clay biru/emas dipertahankan; kosong/error/loading/sukses semua berdesain | Screenshot semua layar; console 0 |

Waiver audit tetap berlaku: clay/radius besar/pill adalah perintah
owner, mengalahkan larangan hallmark/no-slop-ui terkait.

## Ditunda + alasan (keputusan owner)

- **Edit/hapus angka meter & POC (sisa B-02): tidak dibangun.** Instruksi
  tugas: jangan dibangun sekarang, catat sebagai keputusan owner.
  Yang dikerjakan: Tolak/Batalkan Good Issue (endpoint aditif, kontrak
  lama utuh) karena antrean macet bisa dibersihkan tanpa mengubah data
  historis. Edit/hapus reading/POC mengubah rantai pemakaian dan
  laporan yang sudah terbit — perlu keputusan owner soal jejak audit
  (siapa mengubah, nilai lama disimpan atau tidak) sebelum dibangun.
- Batas harian Solar tetap belum ditetapkan (tampil "Batas belum
  ditetapkan", tanpa pill Normal palsu untuk SUSPECT) — menunggu angka
  owner.
- Pemisahan peran input (semua peran bisa input) tidak diubah — bukan
  bug, menunggu keputusan owner.
