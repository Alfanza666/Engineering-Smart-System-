# Matriks Temuan Audit ESS — Hana (Reality Checker)

Sumber: `rencana-fase.md` (pembagian fase/gerbang), `backend-fase1.md`,
`frontend-fase1.md`, `ux-copy-fase1.md` (definisi temuan Fase 1), probe
`hana-gerbang1.mjs` + `hana-gerbang1-v142.log` (bukti RED di v1.4.2:
12/21 PASS, 9 FAIL, exit 1).

**Peringatan Hana:** definisi tertulis H1, H5, M2, M6, M7, L2, L3 TIDAK ada di
repo per 13 Des 2026 (dicari di GOAL.md, briefs/, agent_notes/, qa/audit-fix/).
Baris H5/M2/M6/M7 didefinisikan mandat koordinator 13 Des 2026 dan lulus Gerbang 2 v1.6.0 (34/34); baris lain ditandai **BLOCKED-DEFINISI**: role/gerbang mengikuti
`rencana-fase.md`, tetapi temuan TIDAK boleh dinyatakan tertutup sebelum
koordinator menuliskan definisi persisnya dan Hana menulis uji penutupnya.
Mengarang definisi = laporan fantasi, ditolak.

Aturan tutup semua baris: uji penutup hijau di staging lokal (data QA
terpisah) + bukti yang bisa dicek (log probe/screenshot 390px) + Hana
meninjau sendiri. Klaim "sudah diperbaiki" tanpa uji = NEEDS WORK.

## Tinggi (H)

| ID | Temuan | Role penanggung jawab | Gerbang | Uji penutup (wajib hijau) | Status v1.4.2 |
|---|---|---|---|---|---|
| H1 | Kerangka halaman bersama semua rute terang/gelap, header tidak tumpang tindih, overflow horizontal 0 (definisi Fase 3 spec ui-designer/ux + syarat Gerbang 3) | UI Designer + Frontend Developer (integrator main.go) | Gerbang 4 | Probe overflow 16 rute + login + 404 di 320/390/540/1280 terang+gelap + screenshot viewport 390 | **LULUS v1.7.0**: fase4-probe H1 8/8, screenshot fase4-shots/ |
| H2 | Kalibrasi: status teks import ("This Month"), jadwal bulan lalu hilang dari notifikasi, alat nonaktif ikut terhitung, angka lonceng = jumlah grup ≠ jumlah item | Backend/Security (computed_status, `/api/notifications` count==len(items)) + Frontend (label Terlambat/periode) + UX/Copy (label bulan Indonesia) | **Gerbang 1** | `hana-gerbang1.mjs` G1-3a..d: 2 jadwal Nov → lonceng=2, Beranda/Peringatan/Kalibrasi "Terlambat", kedua kode tampil. Tambahan sebelum tutup: alat nonaktif jatuh tempo TIDAK masuk notifikasi (backend-fase1 §8 H2) | **FAIL terbukti**: lonceng 0 tersembunyi, Peringatan "Tidak ada peringatan", status tetap "This Month" |
| H3 | Meter mundur: server menolak, klien hanya memperingatkan lalu tetap mengirim; tidak ada alur reset meter sah; jalur initial/koreksi/restore bisa menghasilkan negatif | Frontend (blokir sebaris, Simpan/Pratinjau nonaktif) + Backend (reset beralasan role admin/spv/shiftleader, invariant usage/biaya ≥0 semua jalur) | **Gerbang 1** | `hana-gerbang1.mjs` G1-1a..f: 466,3→100 ditolak server (POST/batch/preview 400, tidak tersimpan) DAN klien 0 request + pesan jelas. Tambahan: reset oleh operator 403, reset sah 201 usage≥0 tercatat audit, restore reading negatif ditolak (backend-fase1 §8 H3) | **FAIL sebagian**: server PASS (400), klien FAIL (request preview tetap terkirim) |
| H4 | Data berhenti >1 hari: tidak ada status keterlambatan; Beranda menyaring keluar "belum diisi" sehingga diam | Backend (`/api/data-freshness`, stale>1 hari per meter+POC) + Frontend (peringatan Beranda, tanggal+umur data terakhir) | **Gerbang 1** | `hana-gerbang1.mjs` G1-4a/b: data terakhir H-3 → kartu Peringatan Beranda tampil menyebut belum/terakhir diisi. Tambahan: kemarin saja = missing_today bukan stale (backend-fase1 §8 H4) | **FAIL terbukti**: alertCard tersembunyi walau data berhenti 3 hari (lonceng=1 saja) |
| H5 | Stok awal/harga beralasan audit; harga belum ditetapkan bukan Rp0/Rp1; nilai stok jujur; pengeluaran stok 0/kurang hanya persetujuan khusus tercatat beralasan (defisit tercatat); impor riwayat tanpa approver tidak APPROVED palsu (definisi mandat koordinator 13 Des 2026) | Backend/Security + Frontend (integrator) | Gerbang 2 | `hana-gerbang2.mjs` H5-1..6 hijau + uji ekstra override/defisit | **LULUS v1.6.0**: H5 11/11 dalam 34/34 |
| H6 | Paksa ganti sandi awal sudah ada tapi berlubang: dialog bisa ditutup Escape, Administrator awal lolos MustChange, reset tanpa alasan/audit | Frontend (layar penuh, tidak bisa Esc) + Backend (admin awal MustChange, reset beralasan+audit, cabut sesi lain) | **Gerbang 1** | `hana-gerbang1.mjs` G1-5a..e: must_change=true, API 403 sebelum ganti, dialog tampil, Escape/pindah layar TIDAK melewati, sesudah ganti Beranda termuat. Tambahan: reset tanpa alasan 400, audit beralasan tanpa sandi/hash (backend-fase1 §8 H6) | **FAIL sebagian**: API+dialog PASS, Escape menutup dialog (bypass UI terbukti) |

## Menengah (M)

| ID | Temuan | Role penanggung jawab | Gerbang | Uji penutup (wajib hijau) | Status v1.4.2 |
|---|---|---|---|---|---|
| M1 | Sapaan salah batas (pagi <10, harusnya <11) + jam perangkat, bukan WITA | Frontend | **Gerbang 1** | `hana-gerbang1.mjs` G1-6: jam dibekukan 10.45 Asia/Makassar → "Selamat pagi" | **FAIL terbukti**: tampil "Selamat siang" |
| M2 | Basis perbandingan setara tanggal sama terlabel; hari kosong null/belum diisi bukan Rp0; biaya/1.000 pcs basis hari lengkap sama; header tabel = sel (definisi mandat koordinator) | Backend + Frontend | Gerbang 2 | `hana-gerbang2.mjs` M2-1..6 hijau | **LULUS v1.6.0**: M2 6/6 dalam 34/34 |
| M3 | POC ≤0: jalur normal sudah menolak (klien/server/import), restore lolos; validasi tidak satu fungsi; blokir hanya saat submit | Backend (satu `validatePOC` create/koreksi/import/restore) + Frontend (blokir sebaris, POC di Input cepat) | **Gerbang 1** | `hana-gerbang1.mjs` G1-2a..c: POC -5 ditolak server 400, import baris gagal tidak tersimpan, klien 0 request + pesan. Tambahan wajib: restore berisi POC -5/0 ditolak (backend-fase1 §8 M3) — belum di probe Gerbang 1 | PASS di jalur normal (terbukti), restore BELUM teruji |
| M4 | Pencarian/autocomplete ternormalisasi (ORING), stok 0 peringatan, riwayat tanggal/status jujur, tab permission tanpa dead-end, nav aktif benar (spec UX Fase 3 §4) | UX Architect + Copy + Frontend | Gerbang 4 | Probe: ORING/O-RING/o ring/GK230077, 3 sebab kosong, Hapus pencarian+fokus, stok 0, riwayat, permission, nav aria-current | **LULUS v1.7.0**: fase4-probe M4/P/L3-nav hijau |
| M5 | Anomali: lonjakan via import/koreksi lolos Normal; nilai identik berulang tidak ditandai | Backend (satu `anomalyFor` calc/recalc/import/koreksi, SPIKE + IDENTICAL_REPEAT ≥3 hari) | **Gerbang 1** (rencana-fase) | Probe tambahan WAJIB sebelum Gerbang 1 ditutup (belum ada di hana-gerbang1.mjs): lonjakan Solar → SUSPECT/SPIKE di input DAN import; 3 hari identik berurutan → SUSPECT, 2 hari belum (backend-fase1 §8 M5) | Belum teruji — celah probe |
| M6 | Impor pratinjau dry-run tidak menyimpan + laporan diterima/ditolak/duplikat + konfirmasi token; nama meter manusiawi kompatibel kode lama; audit sebelum/sesudah label manusia (definisi mandat koordinator) | Backend + Frontend | Gerbang 2 | `hana-gerbang2.mjs` M6-1..4 hijau | **LULUS v1.6.0**: M6 5/5 dalam 34/34 |
| M7 | Pengaturan anggaran + tarif 5 meter termasuk Gas LPG, prospektif beralasan audit; angka awal hanya meter aliran; donut basis anggaran bila diatur (definisi mandat koordinator) | Backend + Frontend | Gerbang 2 | `hana-gerbang2.mjs` M7-1..7 hijau | **LULUS v1.6.0**: M7 7/7 dalam 34/34 |

## Rendah (L)

| ID | Temuan | Role penanggung jawab | Gerbang | Uji penutup (wajib hijau) | Status v1.4.2 |
|---|---|---|---|---|---|
| L1 | Kamus final spec copy Fase 3: 0 istilah terlarang tampil di layar/aria/ekspor/audit/template | UX/Copy + Frontend | Gerbang 4 | Probe teks 16 rute + ekspor CSV | **LULUS v1.7.0**: fase4-probe L1-1/L1-2 hijau |
| L2 | Normalisasi tampilan master satu fungsi cermin klien/server, data induk tidak diubah, merek tidak pasti tidak ditebak (spec copy §C + keputusan Gerbang 3) | UI Designer/Frontend | Gerbang 4 | Probe: Thermometer tampil Termometer + data induk utuh | **LULUS v1.7.0** (merek ditahan menunggu owner): fase4-probe L2-1/L2-2 hijau |
| L3 | Label Input utuh, tanpa bottom nav login, splash ±5 dtk tidak menahan input/ketuk lewati, 404 hash, state periode URL Back/refresh (spec UX §4F) | UI Designer/Frontend | Gerbang 4 | Probe: nav login, splash ketuk, 404, URL Back/Forward/refresh, label Input | **LULUS v1.7.0**: fase4-probe L3/K hijau |

## Gerbang 1 — syarat lolos (Hana, tidak bisa ditawar)

1. `ESS_BIN=<binary baru> node qa/audit-fix/hana-gerbang1.mjs` exit 0 (21/21),
   log + `hana-gerbang1-results.json` dilampirkan, screenshot 390px ditinjau Hana.
2. Probe tambahan M5 + restore (H3/M3) + alat nonaktif (H2) + reset beralasan
   (H6) hijau — kasus-kasus itu ada di spec backend §8 tetapi di luar 6 kasus
   probe Gerbang 1; Gerbang 1 tidak ditutup hanya dengan 21 cek ini.
3. Regresi: probe lama yang relevan (astra/detail/rasa) tidak merah baru;
   duplikat utility 409 atomik dan Good Issue tetap lulus.
4. Deploy hanya sesudah 1–3, dengan backup, lalu verifikasi eksternal
   https://ess.alfanza.my.id (health + login + Beranda) — "API health OK"
   saja bukan bukti selesai.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan Hana | Bukti |
|---|---|---|---|
| Reality Checker (agency-agents/testing) | Default NEEDS WORK; tolak klaim tanpa bukti; cross-check klaim vs implementasi nyata | Verdict NEEDS WORK; setiap temuan diuji di staging, bukan dipercaya dari spec | `hana-gerbang1-v142.log`: 9 FAIL nyata di v1.4.2 |
| test-driven-development | RED dulu: tulis tes, saksikan gagal karena alasan yang benar, baru kode | Probe ditulis sebelum patch integrator dan dibuktikan RED (exit 1) di v1.4.2; hijau sesudah patch = GREEN | Log + `hana-gerbang1-results.json` (version v1.4.2) |
| webapp-testing | Reconnaissance-then-action; tunggu render; selector dari DOM nyata | Selector diambil dari main.go/DOM existing (#u_1, #bellDot, #alertCard, #greetTitle, #dlg), viewport 390, jam dibekukan untuk sapaan | `hana-gerbang1.mjs` + screenshot `hana-g1-*-390.png` |
