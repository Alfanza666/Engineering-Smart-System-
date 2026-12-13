# Laporan Integrator ESS Fase 2 — v1.6.0 (13 Des 2026)

## 1. Tujuan
Menutup H5/M2/M6/M7 sesuai definisi mandat koordinator 13 Des 2026 di satu file
`ess-go/main.go` (8.054 baris), membuktikan dengan probe Hana Gerbang 2 +
regresi Gerbang 1, screenshot 390 ditinjau sendiri, lalu deploy VPS 1 berbackup.
Rumus terverifikasi tetap, CM/PM/WO HOLD, data tidak diarang, WITA.

## 2. Temuan / akar masalah (bukti awal)
Probe `hana-gerbang2.mjs` terhadap v1.5.0: **11/34 PASS, 23 FAIL** (log
`hana-gerbang2-v150.log`). Akar: harga Rp0/Rp1 diperlakukan harga asli dan
masuk nilai stok; stok awal impor tanpa alasan; riwayat pemakaian tanpa
approver menjadi APPROVED; pembanding bulan = bulan lalu penuh vs bulan
berjalan sebagian; hari kosong tampil Rp0; impor langsung menyimpan tanpa
pratinjau; tidak ada Pengaturan anggaran/tarif (Gas LPG tidak terjangkau).

## 3. Keputusan (termasuk rekonsiliasi spec)
Prioritas: mandat owner > kontrak probe Hana > backend spec > frontend/UX.
1. Donut: probe M7-7 menang atas backend spec — donut beralih basis ke
   anggaran bila diatur (25% dari anggaran, tanpa teks "dari permintaan");
   belum diatur = basis permintaan terlabel eksplisit.
2. Impor riwayat: mandat+probe menang — baris tanpa `approved_by`/`approver`/
   `disetujui_oleh`/`penyetuju` ditolak per baris; approver nyata = APPROVED
   historis, stok tidak diubah, detail menyebut riwayat + penyetuju.
3. Impor material duplikat: probe menang — kode existing dilewati, data lama
   tidak ditimpa (bukan "diperbarui" backend spec). Penetapan per material
   lewat `POST /api/sparepart/material-initial`.
4. Alasan stok awal: mandat+probe menang — material baru stok>0/harga>1 wajib
   kolom `reason`/`alasan` (atau query/header), tanpa itu ditolak.
5. Pemetaan ID: mandat menang atas usulan ux-copy (H5 stok/harga/persetujuan,
   M2 basis/hari kosong, M6 impor, M7 anggaran/tarif). Matriks + rencana
   diperbarui.
6. Status impor lama `sukses|dilewati|gagal` dipertahankan (kompatibilitas),
   ditambah hitungan `diterima|duplikat|ditolak` dan label UI Siap/Duplikat/
   Ditolak.
7. Semantik baru disengaja: permintaan > stok tanpa alasan khusus =
   409 `STOK_TIDAK_CUKUP`; approve stok kurang tanpa alasan =
   409 `PERLU_PERSETUJUAN_KHUSUS`; defisit negatif tercatat, bukan ditutup 0.
8. Flag `stock_set`/`price_set` diturunkan saat load dari data lama
   (stok≠0, harga>Rp1) — migrasi aditif, angka live tidak diubah.

## 4. Spesifikasi / implementasi
- **H5**: `priceValid` main.go:1017, `deriveMaterialFlags` :1049; penetapan
  stok awal/harga beralasan (impor + material-initial + perubahan harga
  barang masuk); nilai stok hanya material aktif stok>0 harga valid +
  cakupan disebut; override request/approve beralasan ≥10 tercatat
  (`stock_override`, `override_by/at`, audit `setujui_good_issue_khusus`
  :7968); UI harga "— Harga satuan belum ditetapkan", pill Defisit/Stok awal
  belum ditetapkan.
- **M2**: `basisBulan` :1146 (tanggal sama, label "periode yang sama,
  tanggal 1–N"), `ratioPer1000` :1173 basis hari lengkap; hari kosong
  `null`/"belum diisi" di tren laporan, ekspor CSV, `days30` (termasuk POC);
  header tabel = sel (9=9 laporan bulanan, 4=4 tabel meter); `*_prev_month*`
  kini basis setara, nilai penuh di `*_full`.
- **M6**: pratinjau dry-run satu mesin validasi + rollback total, token
  kesegaran (`PRATINJAU_KEDALUWARSA` 409 :4932), UI otomatis pratinjau saat
  berkas dipilih + konfirmasi menyebut jumlah baris siap; nama meter
  manusiawi + `meter_id` lama + konflik ditolak; audit sebelum/sesudah
  label manusia (`label`/`entity_label` API, `auditDiff` whitelist UI).
- **M7**: `PUT /api/config/budget` + `PUT /api/config/meters/{id}/tariff`
  (Administrator, alasan wajib, prospektif — bulan/tanggal lalu ditolak,
  audit sebelum/sesudah); `tariffOn` :1072 tarif menurut tanggal reading
  sehingga histori tidak dihitung ulang; kartu Pengaturan Anggaran + Tarif
  kelima meter termasuk Gas LPG/Solar; angka awal hanya meter aliran
  (Air PDAM, Listrik WBP/LWBP).
- Kamus permukaan tersentuh: Impor, Pemakaian, Stok habis, harga satuan.
  Versi v1.6.0 (meta, profil, health, log) + `changelog.txt`.

## 5. Bukti (pemetaan skill → aturan → keputusan → bukti)
- **frontend-ui-engineering** → "jangan tampilkan data palsu sebagai fakta;
  state kosong/error eksplisit" → harga belum ditetapkan "—", hari kosong
  kotak putus-putus "belum diisi", pratinjau sebelum simpan → screenshot
  `fase2-stok-390.png`, `fase2-import-pratinjau-390.png` (dilihat sendiri,
  scrollWidth 390 = innerWidth, tidak overflow).
- **accessibility** → label basis pada teks + aria, bukan warna saja →
  caption donut "dari anggaran Rp…", aria grafik menyebut hari belum diisi,
  pill teks Siap/Duplikat/Ditolak → probe M2-6/M6-4/M7-7 PASS di
  `hana-gerbang2-v160.log`.
- **better-motion** → tidak menambah animasi baru pada permukaan data;
  transisi existing dipertahankan agar alur operator Senin tidak berubah →
  regresi Gerbang 1 21/21 (`hana-gerbang1-v160.log`).
- **security-and-hardening** → validasi server-side, role check, jangan
  percaya klien → operator 403 anggaran/tarif/material-initial, alasan
  wajib di server, token pratinjau basi 409, batas impor 10 MB/20.000 baris
  → probe M7-5 + uji ekstra 9/9 (override/defisit −2, token basi, konflik
  meter, prospektif ditolak).
- **api-and-interface-design** → perubahan aditif + kode error stabil →
  field lama dipertahankan, `compare_basis`/`*_full`/`diterima` aditif,
  409 berkode → probe REG-1..5 PASS (rumus: utility 5 meter Rp6.471.930,
  Beranda Bulan = Laporan, donut 75% basis permintaan saat belum diatur).
- **Probe final**: Gerbang 2 **34/34 exit 0**, Gerbang 1 **21/21 exit 0**
  (binary staging `ess-go-fase2`, md5 ae21b417e60cccc2664d2a51b443a69f).
- **Screenshot 390** (dilihat sendiri): `fase2-stok-390.png` (nilai stok
  Rp2.040.000 "dari 1 dari 3 material; 1 belum ada harga satuan"),
  `fase2-laporan-basis-390.png` (label tanggal 1–13 vs 1–13),
  `fase2-import-pratinjau-390.png` (1 siap/1 duplikat/1 ditolak),
  `fase2-pengaturan-390.png` (anggaran Rp5.000.000 + kartu Tarif meter).

## 6. Risiko / belum terverifikasi
- Login finger test Alif di live belum dilakukan (di luar wewenang integrator;
  verifikasi eksternal health+HTTPS+login page 200 sudah).
- Header halaman terpotong topbar saat lompat hash langsung (temuan lama,
  di luar scope Fase 2) — terlihat di screenshot laporan/pengaturan.
- Data live lama: material harga ≤Rp1 kini jujur "belum ditetapkan" dan
  keluar dari nilai stok — nilai stok live akan turun tampilannya sampai
  Admin Sparepart menetapkan harga beralasan. Ini disengaja (jujur), bukan
  kehilangan data; jumlah record live tidak berubah saat deploy
  (materials 1009, readings 174, issues 15, users 13, audit 39).
- SSH alias vps1 via proxy reset; deploy memakai SSH langsung dengan
  known_hosts_vps1 (fingerprint ED25519 cocok SHA256:lGoXsHDB…).

## 7. Langkah berikut / gerbang
- Deploy **selesai**: VPS 1 `/root/ess-go`, backup `ess-go.bak-fase2-pre` +
  `ess-data.json.bak-fase2-pre`, binary live md5 sama staging,
  `https://ess.alfanza.my.id/api/health` = v1.6.0, meta 1.6.0, login 200.
  App lain tidak disentuh, `default_redirect_503` tidak diedit.
- Gerbang 2 dinyatakan LULUS di matriks + rencana; tinjauan screenshot Hana
  dan finger test Alif tetap gerbang manusia berikutnya sebelum Fase 3.
- Sisa: penetapan harga material live oleh Admin Sparepart; perbaikan
  header/hash (Fase 4); Fase 3 sesuai rencana.
