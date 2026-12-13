# ESS Go Improve — Laporan Implementasi Frontend

- **Tanggal:** 12 Des 2026, 00:36–01:05 WITA
- **Desain:** `qa/improve-design-review.md` (dibaca penuh sebelum implementasi)
- **Role:** `~/workspace/custom-skills/agency-agents/engineering/engineering-frontend-developer.md` (penuh)
- **Skill:** `bahasa-indonesia` (`SKILL.md` + `references/core.md`) — copy UI Bahasa Indonesia lugas, istilah teknis dipertahankan (meter, reading, Good Issue, Store 4000, WBP/LWBP, POC)
- **Satu-satunya file diubah:** `const htmlPage` di `ess-go/main.go` (mulai baris 157). Prefix/suffix di luar `htmlPage` terbukti identik dengan backup v4 (perbandingan Python, `prefix identical: True | suffix identical: True`). Kontrak API Go, endpoint, struktur data, dan logika `calc`/`approve` TIDAK diubah. PM/CM/WO tidak dibangun.
- **Binary:** `ess-go/ess-go-improve` (md5 `f10c7eaa7a84c65974622051a9ebe9fc`, identik dengan binary yang diuji lokal)

## Pemetaan desain → implementasi (file:baris)

| Desain review | Implementasi (`ess-go/main.go`) |
|---|---|
| Token hex §2 (light-only, tanpa toggle) | `:root` baris 166–175: `--bg:#F6FAFB`, `--ink:#172028`, `--primary:#007377`, `--sidebar:#141C23`, `--success:#258651`, `--warning:#EDB333`, `--danger:#C9302D`, `--line:#D9DFE3`, `--r:8px`; `color-scheme:light`; emas `#C6A15B`/oranye `#F97316` v4 = 0 kemunculan |
| Radius 8px, kartu border 1px + shadow `0 1px 2px`, tanpa glass/blur/gradien | `.card` baris ~225; tanpa `backdrop-filter`/`gradient` di seluruh file |
| Sidebar 240px grafit desktop | `@media(min-width:1024px)` baris 331–332: `.side{width:240px;background:var(--sidebar)}`; item aktif `#242F39` baris ~338; badge teal `#16BBBC` |
| Bottom-nav 5 tab putih solid mobile, tab aktif teal + latar `#D7F3F4` | `.bottomnav` baris 324: `background:var(--card);border-top:1px solid var(--line)`; `.active{color:var(--primary);background:var(--accent-soft)}` baris ~328; badge merah hanya bila ada antrean |
| Topbar putih: Operator + Plant Banjarmasin + tanggal + Keluar | `.topbar` baris ~200; HTML baris 392–396; identitas `.who`=peran, `.role`="Plant Banjarmasin" di `setLoggedIn` |
| Beranda hierarki §5: Status → KPI → grafik → meter → antrean | HTML baris 404 (statuscard), 410 (tiles), 412 (chartcard), 418 (meterscard), 423 (queuecard); grid desktop baris 350–354; urutan dibuktikan langkah uji |
| Kartu Status hari ini: ringkasan + progress + 3 baris + tombol Isi/Lihat | HTML baris 404–408; `checkRow` + `checkProgress` baris 407, 695; tombol Isi teal solid / Lihat outline |
| KPI grid 2 kolom (Rp, pcs, Rp/1.000 pcs, meter) | `#tiles` baris 410; render baris ~710–728 |
| Grafik batang 7 hari teal + label nilai hari ini + caption rata-rata/tertinggi + garis rata-rata putus-putus | `barChart` baris 629–648; render baris 729–731; `role="img"` + `aria-label` |
| Kartu meter §7: pemakaian hari ini vs batas + % + sisa + progress ambang | `LIMITS` baris 617 (PDAM 200 m³, LPG 130 kg, Solar 150 L, WBP 2000 kWh, LWBP 4000 kWh); `meterStatus` baris 618–628 (ambang <80% teal / 80–100% amber / >100% merah); render Beranda baris 733–758 (lewat batas naik ke urutan pertama); badge Normal/Mendekati batas/Lewat batas/Belum diisi/Perlu dicek (SUSPECT) |
| Layar Utility: 5 kartu meter + tren meter terpilih + garis batas merah berlabel + alert lewat batas | `#meterCards` baris 454; `renderUtility` baris 764–795; `trendChart` baris 650–668 (garis batas merah putus-putus + label "Batas"); `#limitAlert role="alert"` baris ~449 |
| POC: ringkasan hari ini | `#pocSummary` + `renderPocSummary` baris ~800–810 |
| Sparepart: tanpa ikon dekoratif + tabel stok | antrean baris 425 (teks polos); `#stockTable` di `renderHistory` |
| Laporan: ringkasan 7 hari + tabel per hari + Unduh CSV | `#reportSummary`/`#reportTable` baris 511–514; `renderReport7` baris 811–830; `csvBtn` baris 895–901; form per tanggal v4 dipertahankan di bawahnya |
| Format angka Indonesia, Rp | `num`/`rp`/`rpJuta`/`rpRibu` (format `id-ID`), dipertahankan dari v4 |
| Tanpa "tanpa shift"/"trial"/"Rp0"/JSON mentah | grep `main.go` = 0/0/0/0; langkah uji HTML mentah PASS |

## Hasil uji — `qa/improve-test.mjs` → `qa/improve-test-results.json`

**69/69 PASS** (exit 0), Playwright headless, server lokal port 3211, salinan segar `qa/staging-data.json` via `ESS_DATA` terpisah (data live tidak disentuh saat uji). Jam browser dibekukan ke 11 Des 2026 08:00 WITA (`page.clock`) agar "hari ini" = hari terakhir data staging — sama seperti kondisi uji v4.

Alur yang terbukti: login tampil + salah ditolak + operator masuk; urutan Beranda; status 1 dari 3 + Solar belum diisi; KPI Rp9,39 juta/Turun 27,1%, POC 96.420/Naik 2,4%, Rp97 ribu, 4 dari 5, antrean 3; grafik 7 batang + caption "Rata-rata 7 hari Rp12,14 jt · Tertinggi Sel Rp13,25 jt"; meter PDAM 142 m³/200 m³·71%·sisa 58 m³, LPG 86 kg/130 kg·66%·sisa 44 kg, WBP 1.240 kWh/2.000 kWh·62%, LWBP 2.860 kWh/4.000 kWh·72%, Solar Belum diisi/batas 150 L; pratinjau Solar 210 L Rp3.255.000 → simpan → KPI Rp12,64 juta, status 2 dari 3, Solar naik ke urutan pertama "Lewat batas 140% · lebih 60 L" + alert; POC 12 Des 100.676 tersimpan; Good Issue Belt baru → badge 4; laporan 7 hari total Rp88.220.804 + POC 190.580 pcs + Good Issue menunggu Rp1.100.000 + tabel 11 Des Rp12.641.876 + Unduh CSV `laporan-7-hari.csv` + laporan per tanggal Rp12.641.876; approve Bearing stok 18 (mobile) + Belt stok 9 (desktop); sidebar desktop + badge 3; overflow 0; console error 0.

Catatan koreksi selama uji: (1) ekspektasi total 7 hari saya Rp88.220.805 salah — nilai benar aplikasi Rp88.220.804 karena biaya harian mengandung pecahan rupiah (mis. 12.911.153,8) yang dibulatkan `rp()`; (2) selector uji `h2` Utility ambigu — diperbaiki ke `.page-head h2`; (3) dua cacat visual ditemukan dari screenshot dan diperbaiki: bottom-nav/sidebar sempat tampil di layar login (bug warisan v4: `.app{display:flex}` mengalahkan `.shell{display:none}` — diperbaiki jadi `.app{min-height:100dvh}`), dan topbar mobile melipat karena tanggal — tanggal topbar disembunyikan <640px (tanggal tetap tampil di kepala halaman + datechip desktop).

## Screenshot

- `qa/improve-login-390.png` — login light, kartu putih, tombol teal
- `qa/improve-beranda-390.png` — Beranda 390px (viewport, pristine)
- `qa/improve-beranda-390-full.png` — Beranda 390px full page (grafik + meter + antrean)
- `qa/improve-utility-390.png` — Utility + pratinjau Solar
- `qa/improve-beranda-desktop.png` — Beranda desktop 1440×900 (diambil setelah mutasi alur mobile, jadi nilainya Rp12,64 juta — sama seperti pola v4)
- `qa/improve-vs-spec-390.png` — berdampingan SPEC (kiri) vs ESS (kanan), 390px
- `qa/improve-vs-spec-desktop.png` — berdampingan SPEC vs ESS, desktop

## Deploy VPS 1 (12 Des 2026 ~16:50 WITA)

- SSH lewat alias `vps1` (config `~/.ssh/config` + `/tmp/ssh-proxy.sh` dibuat ulang karena file lama hilang saat restart VM; kunci host `~/.ssh/known_hosts_vps1`, identitas `/home/hatch/.ssh/id_ed25519`)
- Binary lama dibackup dulu: `/root/ess-go/ess-go.bak-v4-ui` (9.999.012 byte, binary v4)
- Binary baru: `/root/ess-go/ess-go-improve-new` → `ess-go` (md5 `f10c7eaa7a84c65974622051a9ebe9fc`, sama dengan yang diuji); proses lama PID 2599642 dimatikan, proses baru PID 2713833, `ess-go.log` = "ESS Go listening on 3200"
- Data live TIDAK diubah (`/root/ess-go/ess-data.json` tetap 11 Des 15:38 — 34 reading, POC 96.420 pcs, 3 Good Issue PENDING, persis staging)
- Traefik/aplikasi lain TIDAK diubah

## Verifikasi eksternal (dari luar VPS)

- `http://ess.alfanza.my.id/api/health` → `{"app":"ess-go","status":"ok"}`
- `http://ess.alfanza.my.id/` → HTTP 200, 58.808 byte
- HTML live: "tanpa shift" 0, "trial" 0, `c6a15b` 0; token baru ada (`F6FAFB`, `007377`, "Status hari ini")

## Penyimpangan dari desain review (jujur)

1. **Batas Solar 150 L bertabrakan dengan data staging.** Pemakaian tipikal Solar di staging 5–10 Des adalah 198–220 L/hari (bukan "belum ada data" seperti tertulis di review §7 — Solar hanya kosong pada 11 Des). Dengan batas 150 L, Solar yang baru diisi (210 L) langsung tampil "Lewat batas 140% · lebih 60 L" + alert merah. Ini implementasi persis angka tugas/desain, tapi batasnya hampir pasti salah — perlu angka resmi ORS/plant sebelum dikunci (review §7 sendiri menandai Solar TBD).
2. **Tanggal topbar disembunyikan di layar <640px** (tetap tampil ≥640px dan di kepala halaman/datechip). Alasan: di 390px tanggal + brand + Keluar tidak muat satu baris tanpa melipat.
3. **Animasi count-up v4 dihapus.** Review tidak mewajibkannya; nilai KPI dirender final langsung (lebih sederhana, tanpa `requestAnimationFrame`).
4. **Tabel Laporan tanpa kolom Good Issue per hari.** `Issue` tidak punya field tanggal dan kontrak backend tidak boleh diubah, jadi kolom Total = biaya utility; dijelaskan lewat catatan di bawah tabel + ringkasan "Good Issue menunggu" dihitung dari semua permintaan Menunggu.
5. **Periode 7 hari Laporan dihitung dari tanggal hari ini mundur** (bukan dari tanggal terakhir berdata). Pada data staging keduanya sama (5–11 Des).
6. **Form laporan per tanggal v4 dipertahankan** di bawah ringkasan 7 hari (review §9 tidak menyebutnya, tapi alur itu sudah teruji dan berguna; endpoint `/api/report/daily` tetap dipakai).
7. **gofmt -l masih menandai `main.go`** — sudah begitu sejak v4 (penyelarasan struct `Issue`); tidak diperbaiki karena `gofmt -w` akan menyentuh kode Go di luar `htmlPage`.

## Perbaikan F1+F2 pasca Reality Check (12 Des 2026, koordinator)
- F1: LIMITS Solar 150 L dihapus -> v:0 ("Batas harian belum ditetapkan — verifikasi ORS"). Alasan: data staging Solar 198-220 L/hari, semua hari normal akan tampil merah palsu. Angka baru TIDAK ditebak; menunggu angka resmi ORS/plant dari owner.
- F2: renderPreview() kini memakai logika batas yang sama dengan kartu meter (pill Dalam batas/Mendekati/Lewat batas + peringatan sebelum simpan); trendChart tidak lagi menggambar garis "Batas 0 L" untuk meter tanpa batas.
- Uji ulang qa/improve-test.mjs: 69/69 PASS (sebelumnya 65/69, 4 gagal hanya karena pemisah "·" ganda di baris meter Beranda — diperbaiki).
- Deploy ulang VPS 1: binary md5 f90ae3473d3ad57fbf29330519d0921b, PID lama 2713833 -> baru 2724854, backup ess-go.bak-improve-pre-fix, verifikasi eksternal health ok + web 200 + "tanpa shift" 0 + "trial" 0.
