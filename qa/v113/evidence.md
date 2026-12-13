# Evidence — ESS v1.13.0 (14 Des 2026)

## Temuan owner 03:46 WITA → perbaikan → bukti
| # | Temuan | Perbaikan | Bukti |
|---|---|---|---|
| 1 | Hero subtitle mengulang 4 KPI | Elemen heroSub + blok JS dihapus semua role | shots-sebelum hero "4 meter utility belum diisi hari ini. Mulai dari tombol Input." → shots-sesudah hero "(tidak ada heroSub)"; probe heroSub hilang 6 role |
| 2 | Buffer + kelas Fast/Slow/Critical manual | Tombol Atur di Stok (Admin Sparepart/Administrator): buffer via endpoint existing, override `movement_class_override` (main.go:158) + POST /api/materials/{id}/movement-class, alasan+audit, penanda manual, kembali Otomatis | probe: operator/management/spv 403, override menang dari otomatis, kembali otomatis, audit atur_kelas_material+atur_buffer_material |
| 3 | Pemakaian ikut AidaForm | Field Mesin/Line/Pemberi/Penerima/Waktu di form (main.go:2941), backend validasi+simpan machine/line/giver/receiver/time (main.go:187,11726), riwayat tampil | probe issue 201 field tersimpan, tanpa mesin 400, waktu tidak sah 400; shots pemakaian |
| 4 | Permintaan Sparepart Baru tanpa kode | Layar sparepart-baru (main.go:2985), POST/GET /api/sparepart/requests, status Menunggu/Diproses/Selesai/Ditolak khusus pengelola, audit | probe: buat Menunggu, operator hanya miliknya, management buat 403, operator status 403, Diproses→Selesai; shots permintaan-baru |
| 5 | Report Pengambilan & Pemakaian | Laporan Sparepart > Pengambilan & Pemakaian (main.go:4455,4612): transaksi bulan + ringkasan per material/mesin + grafik + ekspor termasuk ringkasan | probe laporan tampil (Slicer 1, QA Pemberi, ringkasan) + export xlsx; shots laporan-pengambilan |
| 6 | Data ORS terbaru | Impor idempoten qa/v113/import_ors.py, 10 baris utility 11–13 Des ditambah, jalan kedua 0 ditambah | verify-ors.log; POC 11 sudah ada, POC 12=0 tidak diimpor, Solar 12 kosong, Good Issue tidak diulang, kalibrasi Des 4 alat sudah ada |

## Observasi form
- AidaForm Penggunaan Sparepart (field terverifikasi dari sheet sumber via Luna): Tanggal, Mesin, Line, Nama Sparepart (kode material), Quantity, Satuan otomatis terkunci, Pemberi, Penerima, Waktu. Mesin/Pemberi/Penerima wajib; Line boleh kosong (tidak semua mesin ber-line).
- Form Google Permintaan Sparepart Baru owner TIDAK terbaca fetch — field belum terverifikasi. Dibuat field wajar: nama, spesifikasi/ukuran, jumlah, satuan, mesin, line, alasan/kebutuhan, peminta otomatis login, tanggal.

## Impor ORS 11–13 Des 2026 (Luna baca saja 03:46–03:52 WITA)
- 11 Des: PDAM 20.917,49 usage 11,85; LPG 229,38 kg; Solar 0; WBP 466,82 usage 0,52; LWBP 2.311,91 usage 2,64; POC 71.342 sudah ada di ESS.
- 12 Des: PDAM 20.922,96/5,47; LPG 207,38; Solar kosong (tidak diimpor); WBP 467,31/0,49; LWBP 2.314,41/2,50; POC 0 tidak diimpor karena ESS menolak POC ≤ 0 (validatePOC).
- 13 Des: Solar 22,05 L saja.
- Satuan pola lama: WBP/LWBP value angka meter, usage selisih, biaya usage×1000×tarif; LPG/Solar usage_only.
- Inkonsistensi: LWBP disebut turun 2.312,02 (10 Des) → 2.311,91 (11 Des), tetapi ESS 10 Des 2.309,27 + usage ORS 2,64 = 2.311,91 persis. Meter/usage ORS dipakai apa adanya; 2.312,02 dicatat, tidak dikoreksi/dipakai.
- Good Issue Des terakhir 8 Des 15 entri sama seperti terimpor — tidak diimpor ulang.
- Kalibrasi Des 2026 sudah ada: AUP-14049 Timer OHP WB, AUP-14046 Timer Mixer2, AUP-14047 Timer Mixer3, AUP-14045 Timer Mixer1 (realisasi kosong/Jatuh tempo). Jan 2027 10 alat rincian belum diambil — tidak dikarang.
- Verifikasi staging: verify-ors.log (utility 11–13 Des cocok, overview cost/1.000 pcs Rp101.616, 11 hari rasio).

| Peringatan utility menandai hari berjalan padahal input H+1 (owner 04:01 WITA) | KPI/antrean/lonceng/notifikasi hanya <= kemarin; kotak utility "Input besok (H+1)" | probe-h1.log: kemarin belum lengkap = 5 input_terlambat, input_hari_ini 0; sesudah kemarin dilengkapi (hari ini tetap kosong) input_* 0, KPI 0 "lengkap s.d. kemarin", screenshot beranda-operator-h1-lengkap-390-terang.png; sebelum lengkap KPI 3 "s.d. kemarin" semua role (shots-beranda-h1.log) |

## Pemetaan skill → aturan → keputusan → bukti
| Skill | Aturan | Keputusan | Bukti |
|---|---|---|---|
| agency-agents Frontend Developer | mobile-first, aksesibilitas, label/aria | Form berlabel, tombol Atur ber-aria-label, status select berlabel, overflow 0 390/desktop | shots + probe overflow |
| agency-agents Backend Architect | backward compatibility, audit, least privilege | Field aditif omitempty, endpoint baru terpisah, 403 backend, audit sebelum/sesudah | probe 403/audit; data lama terbaca |
| bahasa-indonesia (core.md) | prosa Indonesia jelas, istilah repo-natural | Copy UI Indonesia: Atur, Permintaan Sparepart Baru, Pengambilan & Pemakaian, Menunggu/Diproses/Selesai/Ditolak | shots sesudah |
| better-interface | Delete dulu; bukti bukan selera; state sempit diperiksa | Hero redundan dihapus (bukan diganti kalimat lain), cek 390 semua role + desktop + gelap | shots sebelum/sesudah, probe |
| diagram-design | deletion, densitas, satu aksen | Laporan pengambilan: tabel + 2 ringkasan + 2 grafik sederhana, tanpa dekorasi baru | shots laporan-pengambilan |
| security-and-hardening | validasi di boundary, otorisasi tiap request, jangan percaya klien | Validasi panjang/format/status server, peminta dari sesi bukan body, role 403 server | probe 400/403 |
| api-and-interface-design | kontrak konsisten, error semantik sama | POST resource + /status, 400/403/404 konsisten pola existing, null = kembali otomatis/hapus buffer eksplisit | probe API |

## Hasil uji staging
- Data staging = salinan data live 14 Des, pengguna diganti 6 akun QA, impor ORS diterapkan.
- Probe qa/v113/probe.mjs → 39/39 PASS (results.json, probe.log).
- Screenshot shots-sebelum/ + shots-sesudah/: Beranda 6 role 390 terang, Beranda gelap, Stok, Pemakaian, Permintaan Baru, Laporan Sparepart/Pengambilan, desktop. Overflow 0, console error 0.
