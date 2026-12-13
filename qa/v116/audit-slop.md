# Audit AI Slop ESS v1.15.0 — HOLD

Tanggal: 14 Des 2026 (WITA). Auditor: UI Finish Gate Reviewer (agency-agents
`design/design-ui-finish-gate-reviewer.md`). Baca saja; `main.go` tidak diubah
oleh audit ini.

> Catatan versi: audit dijalankan pada binary staging v1.15.0
> (`qa/v115/ess-v1150-linux`, health `version:v1.15.0`) + data salinan live
> dengan 6 akun QA staging (`qa/v116/staging-data.json`, seed dari
> `qa/v114/seed.py`). Selama audit, `main.go` di workspace sudah bergerak ke
> v1.16.0 oleh tim perbaikan paralel, jadi nomor baris di bawah adalah baris
> v1.15.0 saat audit dimulai; nama fungsi adalah acuan yang stabil.
> Live https://ess.alfanza.my.id tidak disentuh.

## Cakupan yang benar-benar diperiksa

- 17 rute (`ROUTES`): beranda, monitoring (+tab utility/kalibrasi/sparepart),
  utility-input, utility-riwayat, poc, sparepart, sparepart-input,
  sparepart-pakai, sparepart-riwayat, sparepart-baru, peringatan, laporan,
  kalibrasi, pengguna, import, pengaturan, audit — teks tampil + screenshot
  390px terang untuk Administrator dan Operator (`qa/v116/crawl.json`,
  `qa/v116/crawl.mjs`).
- 6 role (Operator, Shift Leader, SPV, Admin Sparepart, Management,
  Administrator): Beranda 390 terang + 390 gelap + desktop 1280, Monitoring,
  Laporan desktop. Sheet Input cepat / Lainnya / Profil (Admin+Operator).
- Login 390. Overflow horizontal: 0 di semua rute yang di-crawl.
- Total 77 screenshot di `qa/v116/shots/`.
- Tidak diperiksa: dialog konfirmasi destruktif satu per satu, hasil ekspor
  PDF/Excel, splash (sudah diaudit v1.15), keadaan data kosong total
  (staging berisi data live).

## Pemetaan skill → aturan → temuan

| Skill | Aturan spesifik | Temuan |
|---|---|---|
| agency-agents UI Finish Gate Reviewer | Bukti sebelum opini; HOLD bila pola generik/mengada-ada mengaburkan pekerjaan nyata; status harus lahir dari objek domain | S1–S5 (Solar diperlakukan harian), S18 |
| no-slop-ui (`SKILL.md` + `references/banned-patterns.md`) | No decorative copy; no eyebrow/uppercase label; no pill everywhere; no metric-card grid default; no nav badge tanpa data nyata | S6, S7, S12, S19, S24 |
| hallmark (Floor 9, 10, 13) | Label bukan tracked-capitals; tidak ada meta-string titik-tengah/dekoratif; ±80 kata per layar, kata tidak menggantikan data | S12, S15, S20, S25 |
| better-interface + better-writing | Delete dulu sebelum menambah; satu istilah satu nama; hapus kata yang tidak bekerja; empty state menunjuk langkah berikut | S8–S11, S13, S16, S21–S23 |
| bahasa-indonesia (`references/core.md`) | Hindari kalke/nominalisasi berat; istilah repo-natural; jangan campur Inggris tanpa perlu | S14, S17, S26, S27 |

Keputusan gerbang: **HOLD** — temuan S1–S5 membuat status Solar salah secara
domain (bukan selera). Sisanya perbaikan hapus/pendekkan, bukan redesign.

---

## Temuan bernomor

### Kelompok A — Solar bukan pemakaian harian (akar keluhan owner)

**S1. HIGH — Label "Input besok (H+1)" di kotak Solar Beranda, semua role.**
Kotak Solar menampilkan `22,05 Liter · terakhir 13 Des · Input besok (H+1)`.
Solar tidak dipakai terus-menerus; label itu menjanjikan kewajiban input besok
yang tidak ada. Akar: `renderUtilBoxes` menerapkan logika yang sama ke 4 grup
tanpa membedakan Solar (`flow:false` di `LAP_GRUP` tidak dipakai di sini);
`terlambat = ageDays(last)>=2`, selain itu label H+1.
Lokasi v1.15: `main.go:4711` (grup Solar), `main.go:4721-4723` (label+aria).
Bukti: `shots/qaoperator-beranda-390.png`,
`shots/qaoperator-beranda-390-gelap.png`, sama di 6 role (crawl.json
`*-beranda`). Perbaikan: Solar tanpa label status; cukup `terakhir 13 Des`.
Label H+1 juga tidak perlu di grup lain — "terakhir 12 Des" sudah cukup
(lihat S4).

**S2. HIGH — Solar dihitung sebagai input harian yang "belum diisi" di KPI,
antrean perhatian, lonceng, dan notifikasi backend.**
Begitu Solar tidak terisi kemarin, ia masuk `stale` bersama meter aliran:
KPI "Utility belum diisi" menghitung grup `[3]`, antrean menulis
"5 input belum diisi s.d. kemarin", badge lonceng ikut naik, dan
`notificationItems`/`dataFreshness` backend menandai Solar `Stale`.
Pada staging hari ini Solar kebetulan terisi 13 Des sehingga tidak muncul di
antrean — tetapi mekanismenya ada dan akan berbohong pada hari tanpa Solar.
Lokasi: `attentionQueue` `main.go:4439-4453`, `renderKpis`
`main.go:4552-4570` (grup `[[4,5],[1],[2],[3]]`), backend
`dataFreshness` `main.go:481-510`, `notificationItems` `main.go:660-670`.
Bukti: `shots/qaoperator-beranda-390.png` (KPI 3, antrean 5 input),
`shots/qaadmin-peringatan-390.png`. Perbaikan: keluarkan Solar (meter 3) dari
definisi kelengkapan harian di keempat tempat; kelengkapan = Air, Gas,
Listrik, POC.

**S3. HIGH — Monitoring Utility: kartu Solar ber-pill "Belum diisi".**
Kelima meter ber-pill sama; Solar `22,05 Liter · terakhir 13 Des · Data
terakhir 13 Des 2026 (kemarin), 22,05 Liter` + pill merah/wait "Belum diisi"
padahal tidak ada yang wajib diisi hari ini (H+1) dan Solar sporadis.
Lokasi: `renderUtility` `main.go:5294-5300` (`pill='Belum diisi'` untuk
`st.state==='miss'`, semua meter). Bukti:
`shots/qaadmin-monitoring_tab_utility-390.png`. Perbaikan: pill hanya untuk
meter aliran yang kemarin kosong; Solar tanpa pill.

**S4. HIGH — Angka besar kotak utility Beranda adalah data hari terakhir,
bukan hari ini, dan statusnya mengulang tanggal yang sama tiga kali.**
Di bawah judul "Pemakaian Utility · Hari", angka besar Listrik `2.500 kWh`
adalah pemakaian 12 Des; penanda hanya sub kecil `terakhir 12 Des` +
`Belum diisi s.d. kemarin`. Fakta yang sama (belum ada data baru) dinyatakan
oleh angka lama + tanggal + label merah. Pembaca cepat membaca 2.500 sebagai
hari ini. Lokasi: `renderUtilBoxes` `main.go:4728-4736` (bigNum diganti nilai
terakhir). Bukti: `shots/qaoperator-beranda-390.png`. Perbaikan: bila hari
ini kosong tampilkan `—` sebagai angka besar dan satu sub `terakhir 12 Des ·
2.500 kWh`; atau judul periode mengikuti tanggal data. Hapus label status
kedua.

**S5. MEDIUM — Input Utility memperlakukan Solar sebagai wajib harian:
tanda `*`, pill "Belum lengkap/Lengkap", banner dobel.**
Form 13 Des: banner kuning "Tanggal 13 Des 2026 sudah terisi untuk Solar.
Input ulang ditolak agar tidak dobel; bila angka salah, koreksi lewat Riwayat
Utility." + seksi Solar pill "Lengkap" + field `Pemakaian Solar, Liter *`
aria-required. Hari tanpa Solar akan tampil "Belum lengkap" selamanya dan
tanda wajib menekan operator mengisi 0. Lokasi: `renderUFields`
(label `*` untuk semua meter, banner `uDupMsg`), `uSectionState`/badge
`main.go:5836-5837` v1.15. Bukti: `shots/qaadmin-utility-input-390.png`.
Perbaikan: Solar opsional (tanpa `*`, tanpa pill lengkap, placeholder
"Isi bila ada pemakaian"); banner cukup "Solar 13 Des sudah tercatat —
koreksi lewat Riwayat Utility."

### Kelompok B — Fakta diulang di satu layar

**S6. MEDIUM — Beranda menyatakan antrean yang sama 4 kali.**
Badge lonceng `17`, KPI (Utility 3 + Kalibrasi 12 + Menunggu 0), kartu
"Peringatan Operasional · 17 perlu perhatian" dengan 2 baris + "+1 kelompok
lainnya", dan pill per baris yang mengulang judulnya ("5 input belum diisi
s.d. kemarin" + pill "Belum diisi"; "8 alat kalibrasi lewat jadwal" + pill
"Lewat jadwal"). Lokasi: `renderAlerts`/`alertRowHtml` `main.go:4509-4528`,
`renderKpis`. Bukti: `shots/qaoperator-beranda-390.png`. Perbaikan: hapus
pill pada baris antrean (judul sudah statusnya); judul kartu cukup
"Peringatan" tanpa hitungan yang sama dengan badge.

**S7. MEDIUM — Kartu Biaya Sparepart: "belum diatur" dan "menunggu kosong"
masing-masing 3 kali, ditambah KPI yang sama di atasnya.**
Pill `Anggaran belum diatur` + ring `— / anggaran` + `Menunggu 0 permintaan ·
tidak ada antrean`, sementara KPI di atasnya sudah `Menunggu persetujuan 0 ·
✓ kosong` dan `Material stok habis 0 · ✓ aman`. Ring kosong adalah dekorasi
yang mengulang pill. Lokasi: `renderCost` `main.go:4615-4635,4680-4695`.
Bukti: `shots/qaoperator-beranda-390.png` (terang+gelap sama). Perbaikan:
anggaran belum diatur cukup satu pill; ring disembunyikan sampai anggaran
ada; blok Menunggu dihapus bila 0 (KPI sudah menyatakannya).

**S8. MEDIUM — Monitoring Ringkasan mengulang Beranda hampir utuh.**
Tile `Biaya utility hari ini: Belum diisi`, `Meter terisi 0/5 hari ini`
(bertentangan dengan aturan H+1 — hari berjalan memang belum diinput),
`Kalibrasi lewat jadwal 8`, `Material stok habis 0 aman`, lalu grafik 7 hari
dengan caption yang mengulang isi grafik, lalu "Perlu dilihat" berisi antrean
yang sama dengan Beranda. Lokasi: `renderMonRingkasan` `main.go:6981-7007`.
Bukti: `shots/qaadmin-monitoring-390.png`. Perbaikan: tile "Meter terisi"
dihapus atau diganti "terisi s.d. kemarin"; caption grafik dipangkas jadi
satu kalimat; "Perlu dilihat" tidak mengulang antrean Beranda.

**S9. MEDIUM — Caption grafik menyatakan ulang grafiknya (pola di semua chart).**
Contoh tampil: "Biaya utility harian, 7 hari (8–14 Des 2026). Tercatat 6 dari
7 hari, rata-rata hari tercatat Rp6,69 jt. Tanda — adalah hari belum diisi.
Emas adalah hari ini." — judul kartu, sumbu, dan label rata-rata sudah
menyatakan semuanya; kalimat legenda "Emas adalah hari ini / Garis putus pada
hari belum diisi" berulang di tiap tren meter. Lokasi: `barChart`
`main.go:4274`, `trendChart` `main.go:4299,4353-4354`. Bukti:
`shots/qaadmin-monitoring-390.png`,
`shots/qaadmin-monitoring_tab_utility-390.png`. Perbaikan: caption visual
dihapus; teks panjang tetap di `aria-label` saja (sudah ada).

**S10. MEDIUM — Stok: "Gudang 4000" 4 kali dan "belum diatur" per sel.**
Sub judul `Stok Gudang 4000.` + tile `Material 982 · Gudang 4000` + sub kartu
`982 material aktif · Gudang 4000` + caption tabel `Stok material Gudang
4000`; tiap baris `belum diatur | belum diatur | Slow` (stok dan buffer
sama-sama "belum diatur"). Tile `Stok habis 0 · perlu barang masuk` dan
`Stok menipis 0 · di bawah buffer` adalah status mengada-ada untuk angka 0.
Lokasi: HTML stok `main.go:3129-3141`, `renderStockSummary`
`main.go:6849-6855`, baris stok `main.go:5468-5479`. Bukti:
`shots/qaadmin-sparepart-390.png`. Perbaikan: Gudang 4000 sekali di sub
judul; sel kosong tampil `—`; sub tile 0 tampil `—` atau tile disembunyikan.

**S11. MEDIUM — Kalibrasi: "(data induk: …)" bocor ke setiap baris.**
`Periode November 2026, Produksi (data induk: Thermometer Tusuk)` berulang di
hampir semua baris jadwal dan daftar alat; itu catatan normalisasi internal,
bukan informasi operator. Sub ringkasan juga mengulang hitungan pill:
`8 lewat jadwal, 4 jatuh tempo · 12 jadwal, 10 alat tercatat` + pill per baris
`Lewat jadwal · 14 hari`. Lokasi: `renderCalibration` `main.go:6169-6181`.
Bukti: `shots/qaadmin-kalibrasi-390.png`,
`shots/qaadmin-monitoring_tab_kalibrasi-390.png`. Perbaikan: hapus
"(data induk: …)" dari tampilan (tetap di data/audit bila perlu).

**S12. LOW — Eyebrow kapital di sheet Lainnya dan label grup sidebar.**
`RINGKASAN / UTILITY / SPAREPART / OPERASIONAL / AKUN` tracked-capitals di
atas daftar yang namanya sudah jelas. Lokasi: `openMore`/`MODULE_GROUPS`
`main.go:3802-3810`, CSS `.group`. Bukti:
`shots/qaadmin-sheet-lainnya-390.png`. Perbaikan: label grup sentence-case
kecil atau dihapus; daftar modul cukup urut.

### Kelompok C — Penjelasan bertele-tele / sub judul dekoratif

**S13. MEDIUM — Hampir setiap halaman punya sub judul yang mengulang judul
atau menjelaskan hal yang sudah terlihat.**
Contoh tampil: Monitoring "Hanya dibaca. Input lewat tombol Input.";
Kalibrasi "Jadwal dan daftar alat kalibrasi."; Stok "Stok Gudang 4000.";
Input Stok "Barang masuk dan penyesuaian stok."; Riwayat Pemakaian
"Permintaan pemakaian dan persetujuannya."; Pengguna "Akun per peran; masuk
memakai NIK." + kartu "Pengguna masuk dengan NIK dan kata sandi awal." +
hint "NIK dipakai untuk masuk, tanpa spasi." (NIK dijelaskan 3 kali);
Catatan perubahan "Perubahan data dan pengelolaan akun." + "Terbaru di atas."
Lokasi: HTML `main.go:3013,3129,3155,3252,3335,3345-3363,3470`. Bukti:
screenshot per rute di `shots/qaadmin-*-390.png`. Perbaikan: hapus sub yang
tidak menambah keputusan; sisakan yang berisi batasan nyata (mis. POC
"penyebut biaya per 1.000 pcs" boleh tinggal sekali).

**S14. MEDIUM — Laporan: sub judul menyebut asal-usul desain, bukan isi.**
"Utility, sparepart, dan kalibrasi — pola laporan ORS, data ESS Plant
Banjarmasin." Kata "pola laporan ORS" adalah catatan proses pembangunan yang
bocor ke pengguna; judul tabel Inggris "Daily Utility Report — Air Desember
2026" dicampur tanggal Indonesia. Lokasi: `main.go:3298`, pembangun judul
laporan. Bukti: `shots/qaadmin-laporan-390.png`. Perbaikan: sub dihapus;
judul satu bahasa (pilih format ORS penuh atau Indonesia penuh, konsisten
dengan keputusan ekspor).

**S15. MEDIUM — Catatan kaki Laporan mengulang "belum diatur owner" di
setiap tab dan legenda.**
Tampil bersamaan: catatan "Target Budget dan Target Ratio utility belum
diatur owner, kolom deviasi tidak ditampilkan. Ratio = Usage ÷ POC × 1.000."
+ legenda "Budget belum diatur" + legenda "Target belum diatur" + hint
"Filter langsung memuat ulang tabel, grafik, dan ekspor di bawah." Kata
"owner" adalah istilah internal tim, bukan jabatan di plant. Lokasi:
`main.go:4864,4885,4920,4998,5031,5047,5079` (note per kombinasi),
`renderRoleHome` legenda + `lapFilterNote` `main.go:5229`. Bukti:
`shots/qaadmin-laporan-390.png`. Perbaikan: satu catatan pendek
"Target belum ditetapkan." sekali; hint filter dihapus (perilaku terlihat
sendiri); "owner" diganti "belum ditetapkan".

**S16. MEDIUM — Paragraf kelas stok adalah manual yang ditempel permanen.**
"Kelas otomatis dari pemakaian disetujui 90 hari terakhir dan stok terhadap
buffer: Critical di bawah buffer, Fast diganti 4 kali atau lebih, Slow
selebihnya. Admin Sparepart/Administrator bisa mengatur buffer dan
menetapkan kelas manual lewat tombol Atur; kelas manual ditandai manual dan
bisa dikembalikan ke otomatis. Buffer kosong berarti belum diatur." — 5 baris
di atas tabel, setiap kunjungan. Lokasi: `main.go:3135`. Bukti:
`shots/qaadmin-sparepart-390.png`. Perbaikan: pindah ke dialog Atur / tooltip
filter; di halaman cukup chip filter Fast/Slow/Critical yang sudah ada.

**S17. LOW — Impor: instruksi yang sama diulang 4 lapis.**
Sub halaman "Pratinjau dulu, data masuk sesudah konfirmasi." + sub kartu
"Unduh template, isi, lalu lihat pratinjau. Belum ada data masuk pada langkah
pratinjau; baris duplikat dilewati." + tabel "Isi template" 7 baris + hint
"Nama kolom di berkas harus sama dengan template. Ganti baris contoh dengan
data sebenarnya." + hint "Maksimal 10 MB. Judul kolom harus sama dengan
template jenis data yang dipilih." Lokasi: `main.go:3381-3414`. Bukti:
`shots/qaadmin-import-390.png`. Perbaikan: sisakan tabel isi template +
"Maksimal 10 MB"; hapus dua sub dan satu hint duplikat. Istilah teknis bocor
di tabel: "(approved_by wajib, …)" `main.go:3397` — ganti "penyetuju wajib".

**S18. MEDIUM — Pengaturan: penjelasan prospektif diulang di tiap kartu dan
salah tempat.**
Kartu Angka awal ber-sub "Perubahan beralasan dan tercatat; tarif berlaku
prospektif." (tarif bukan isi kartu itu) + paragraf "Tanpa angka awal,
pembacaan pertama dihitung sebagai titik awal dengan pemakaian nol." + hint
"Angka awal untuk meter aliran (…4 nama…). Solar dicatat sebagai pemakaian
langsung, tanpa angka awal." Kartu Faktor 2 dan Tarif mengulang pola yang
sama ("histori tidak dihitung ulang" / "biaya lama tidak dihitung ulang"),
ditambah "(bawaan Excel DES26)" dan "(tarif bawaan ORS)" — asal-usul internal.
Lokasi: `main.go:3414-3457`. Bukti: `shots/qaadmin-pengaturan-390.png`.
Perbaikan: satu kalimat bersama di sub halaman; hapus asal-usul Excel/ORS
dari label tampil (tetap di audit).

### Kelompok D — Chip/pill dan status mengada-ada

**S19. MEDIUM — Pill status di baris riwayat yang semuanya sama.**
Riwayat Pemakaian: setiap baris ber-pill `Tercatat` + meta `Riwayat Good
Issue ORS` + `Diminta ORS (impor), persetujuan tidak tercatat` — tiga label
untuk satu fakta, diulang 15+ baris. Riwayat Utility: pill `Normal` di
setiap baris. Lokasi: `issueStatusLabel` `main.go:5342-5346`, baris riwayat
`main.go:5393`. Bukti: `shots/qaadmin-sparepart-riwayat-390.png`,
`shots/qaadmin-utility-riwayat-390.png`. Perbaikan: pill hanya untuk status
yang menyimpang (Menunggu/Ditolak/Perlu dicek); meta ORS cukup sekali sebagai
keterangan sumber di kepala daftar atau dihapus.

**S20. LOW — KPI sub-status dekoratif: "✓ aman", "✓ kosong", "● s.d.
kemarin", "▲ ditinjau".**
Angka 0 sudah menyatakan aman/kosong; simbol + kata adalah hiasan status.
"Kalibrasi November 2026 · 12 · 8 lewat jadwal" mencampur dua periode
(November lewat + Desember jatuh tempo) dalam satu angka 12. Lokasi:
`renderKpis` `main.go:4568-4585`. Bukti: `shots/qaoperator-beranda-390.png`.
Perbaikan: sub KPI hanya bila ada tindakan; angka kalibrasi pisahkan yang
lewat jadwal saja.

**S21. LOW — Monitoring Sparepart: "sering diganti" yang isinya 1 kali.**
Judul "Sparepart sering diganti · Dari pemakaian disetujui tercatat." lalu
daftar "1 kali diganti, 90 hari terakhir · terakhir 2 Des 2026" diulang per
baris, dan tile ringkasan yang sama dengan halaman Stok (Material 982, Stok
habis 0 perlu barang masuk, Stok menipis 0 di bawah buffer, Pemakaian
menunggu 0 persetujuan). Lokasi: `renderMonitoringSpare`/`renderFreq`
`main.go:6840-6855,6944-6968`. Bukti:
`shots/qaadmin-monitoring_tab_sparepart-390.png`. Perbaikan: judul jujur
"Pemakaian terakhir" atau sembunyikan bila maks 1 kali; meta per baris cukup
tanggal.

**S22. LOW — POC: riwayat 20 baris dengan "—" dan tombol Koreksi berulang,
sub yang menjelaskan rumus.**
"Pcs produksi per hari, penyebut biaya per 1.000 pcs." + "POC hari ini belum
diisi." (padahal POC juga H+1 — hari berjalan belum wajib) + tiap baris
`71.342 pcs · 11 Des 2026 · — · Koreksi`. Lokasi: `main.go:3106`,
`renderPocSummary` `main.go:5331`. Bukti: `shots/qaadmin-poc-390.png`.
Perbaikan: kosong hari ini tidak ditandai (konsisten H+1); kolom ton kosong
disembunyikan; Koreksi cukup ikon/menu per baris.

**S23. LOW — Keadaan terkunci role bertele-tele dan tidak konsisten.**
Operator membuka rute admin diarahkan ke Beranda dengan banner "Layar itu
khusus Administrator." yang tetap tampil di Beranda; halaman terkunci lain
berjudul "Khusus peran input / Khusus peran peminta / Mode pantau" + paragraf
daftar peran + dua tombol "Lihat …". Lokasi: `go()` `main.go:4066-4067`,
kartu locked `main.go:3074,3109,3158,3210,3264`. Bukti:
`shots/qaoperator-pengguna-390.png`, `shots/qaoperator-sparepart-input-390.png`.
Perbaikan: satu pola — banner sekali lalu hilang; kartu terkunci cukup satu
kalimat tanpa daftar peran.

### Kelompok E — Bahasa dan istilah bocor

**S24. MEDIUM — Campur Inggris–Indonesia tanpa pola di Laporan dan filter.**
`Filter Data / Plant / Utility Group / Month / December 2026 / Export to
Excel / Export to PDF / Print / Week Date Day Meter Value Usage Tariff POC
Total Tariff Ratio` berdampingan dengan tab Indonesia "Harian/Mingguan/
Bulanan" dan catatan Indonesia. Bila format ORS memang disengaja untuk
ekspor, layar tetap harus satu bahasa. Lokasi: HTML laporan
`main.go:3305-3330`, `lapFiltersHtml` (label Month/Year). Bukti:
`shots/qaadmin-laporan-390.png`, `shots/qaadmin-beranda-desktop.png`
(desktop sama). Perbaikan: label filter Indonesia (Bulan/Tahun/Grup utility);
istilah tabel mengikuti keputusan format laporan, konsisten.

**S25. LOW — Meta-string titik-tengah di mana-mana.**
`Tren harian · 1–14 Des` + sumbu `1 Des … hari ini`; `982 material aktif ·
Gudang 4000`; `Periode November 2026 · jatuh tempo 30 Nov 2026 · AUP-…(8
kode)`; `17 perlu perhatian`. Daftar 8 kode alat di baris antrean adalah
kebisingan — halaman Kalibrasi sudah memuatnya. Lokasi: `renderCost`,
`alertRowHtml` (`g.codes`). Bukti: `shots/qaoperator-beranda-390.png`.
Perbaikan: kode alat dihapus dari baris antrean; meta maksimal satu fakta.

**S26. LOW — Istilah internal tampil ke pengguna.**
"owner" (S15), "data induk" (S11), "bawaan Excel DES26 / tarif bawaan ORS"
(S18), "approved_by" (S17), "Good Issue ORS / Diminta ORS (impor)" (S19),
"buffer" tanpa padanan di tile ("di bawah buffer") sementara dialog memakai
"Buffer stock", "prospektif" (S18), "defisit" di antrean stok. Lokasi:
tersebar, lihat rujukan tiap temuan. Perbaikan: glosarium satu istilah —
buffer → "stok minimum" atau tetap "buffer" konsisten; sisanya dihapus dari
tampilan.

**S27. LOW — Login dan profil: kalimat yang tidak membantu keputusan.**
Login "Masuk dengan NIK karyawan." mengulang label NIK; tautan "Lupa kata
sandi?" membuka paragraf 3 kalimat. Profil: "Otomatis mengikuti tema
perangkat. Pilihan tersimpan di perangkat ini." + "ESS v1.15.0" — versi
juga ada di footer. Lokasi: `main.go:2950,2960`, profil `main.go:6606-6609`.
Bukti: `shots/login-390.png`, `shots/qaadmin-sheet-profil-390.png`.
Perbaikan: hapus sub login; hint tema satu frasa; versi satu tempat.

**S28. LOW — Input cepat: sub tombol mengulang judulnya.**
"Input utility — Listrik, air, gas, dan solar"; "Input POC — Hasil produksi
hari ini, pcs" (juga salah H+1: POC kemarin); "Pemakaian sparepart —
Permintaan Gudang 4000"; "Permintaan sparepart baru — Tanpa kode material"
(mengulang sub halaman tujuannya). Lokasi: `openQuick` `main.go:3840-3852`.
Bukti: `shots/qaadmin-sheet-input-390.png`. Perbaikan: sub hanya bila ada
hitungan nyata (mis. "3 menunggu"); sisanya judul saja.

---

## Yang sudah bersih (jangan diutak-atik)

- Overflow 0 di semua rute/role/tema yang di-crawl; gelap konsisten dengan
  terang (tidak ada label tambahan yang muncul di gelap).
- Empty state antrean "Semua tercatat. Tidak ada yang menunggu tindakan."
  dan pencarian "Tidak ada hasil untuk '…'" sudah menunjuk langkah berikut.
- Angka biaya sparepart Beranda jujur soal basis (tidak ada 100% palsu);
  yang berlebih hanya pengulangan labelnya (S7).
- Istilah peran konsisten di nav, sheet, dan profil untuk 6 role.

## Urutan perbaikan yang disarankan

1. S1–S3 + S5 (Solar keluar dari kelengkapan harian) — satu definisi
   bersama dipakai Beranda, Monitoring, KPI, antrean, notifikasi.
2. S4 (angka besar = data terakhir) — kejujuran angka.
3. S6–S11, S13, S15–S16 (hapus pengulangan) — murni penghapusan teks.
4. Sisanya LOW dalam satu sapuan copy.

Bukti mentah: `qa/v116/crawl.json` (teks tampil per rute/role),
`qa/v116/crawl.mjs` (skrip), `qa/v116/shots/` (77 screenshot).
