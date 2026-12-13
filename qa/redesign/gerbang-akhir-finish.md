# Gerbang Akhir Finish Gate — Redesign ESS v1.8.0

Tanggal: 13 Des 2026 · Penilai: UI Finish Gate Reviewer independen (baca saja,
tidak mengubah kode/data live).
Dinilai: 60 screenshot `shots/sesudah-*.png` (15 layar × 360/540px ×
terang/gelap), `probe-results.json` (77/77), live
https://ess.alfanza.my.id (terverifikasi baca saja: HTTP 200,
`<meta name="ess-version" content="1.8.0">`, `lang="id"`), terhadap mandat
`Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md` (8 kritik owner + lampiran
Cindy, rubrik awal 4/10) dan referensi `209977_3_e246.png` (Soft Industrial
Premium: satu fokus, kartu putih di latar pucat, chip ikon pastel khas per
modul, angka besar + delta kecil, kedalaman lembut; metrik/teal/CM-PM-WO
referensi tidak disalin).

Catatan bukti: screenshot full-page membuat nav bawah fixed tampak melayang
di tengah halaman panjang — itu artefak metode shot, tidak dinilai sebagai
cacat live. Yang dinilai adalah isi, hierarki, dan keterbacaan di 360px
(lebar mandat) dan 540px.

## Lensa produk

ESS Plant Banjarmasin dipakai operator/shift leader/SPV/Admin Sparepart/
Management di ponsel untuk mengisi meter+POC hari ini, meminta/menyetujui
pemakaian Gudang 4000, memantau stok/kalibrasi, membaca biaya. Objek
baca-pertama per role berbeda; harian = input + antrean, jarang-berisiko =
persetujuan/koreksi. Layar yang bisa milik SaaS mana pun (tile seragam, chip
berulang, daftar datar) = gagal, walau probe fungsional hijau.

## Keputusan: HOLD — TIDAK LULUS keseluruhan

IA membaik nyata (pantau≠input, hero per role, perhatian sebaris, donut
keluar dari Beranda), tetapi finish visual belum menutup mandat: tabel
Laporan Utility patah di tengah angka pada 360px, label grafik bertabrakan,
dan pengulangan yang dikritik owner (chip/status/0 pcs per baris) hanya
berpindah bentuk, tidak hilang. Probe 77/77 membuktikan logika/IA, bukan
keterbacaan — `ovf=0` lolos sementara angka terpotong dua baris.

## Verdict per layar utama (360px terang sebagai acuan; gelap/540 dicek)

| Layar | Verdict | Bukti inti |
|---|---|---|
| Beranda (Operator) | **LULUS** (catatan) | Hero satu fokus `0/5 meter` + CTA Input Utility; perhatian satu baris kuning `1.000 item…`; badge `99+`; hamburger hilang; donut/biaya sparepart hilang dari Operator. Catatan: baris perhatian tetap 2 baris teks, chip `Belum lengkap` menduplikasi pesan yang sama, 4 sub-kartu utility berisi `—` + ikon kotak biru pucat seragam (kosongnya anggun karena ada `Terlambat · Terakhir 10 Des`, tapi belum khas referensi). |
| Login | **LULUS** | Konteks `PT Nippon Indosari Corpindo Tbk · Plant Banjarmasin` di badan halaman; aksen kuning/merah tipis dari logo + garis; satu tugas. Catatan: huruf E logo menyatu dengan gir sehingga terbaca mirip "CSS" pada ukuran ini; separuh bawah layar kosong. |
| Perlu perhatian (`#peringatan`) | **LULUS** (catatan) | Satu halaman berkelompok Perlu tindakan/Pengingat; chevron normal (cacat raksasa tertutup); kode kalibrasi diringkas `+5 kode lain`. Catatan: judul baris terjepit chip+chevron (`6 input terlambat / diisi`), washes merah muda besar, nav bawah menyorot `Lainnya` padahal pintu masuknya lonceng/baris Beranda — sorotan menyesatkan. |
| Monitoring Utility | **TIDAK LULUS** | Hanya-baca terbukti, tetapi isinya daftar datar lima `—` bertumpuk dalam satu kartu tanpa ikon/status per meter; label tren bertabrakan (`rata-rata hari tercatat 3.195 kWh` menimpa garis putus + label `3.450`). Ini layar pantau utama yang paling generik. |
| Monitoring Sparepart | **TIDAK LULUS** | Ringkasan membungkus 3 baris (bukan satu baris); tiap baris mengulang `tersedia 0 pcs` + `· stok habis` — chip berulang kritik #3 hanya diganti teks berulang. |
| Stok Sparepart | **TIDAK LULUS** | Chip memang hilang (probe `pills=0`), tetapi 100 baris dirender sekaligus, tiap baris mengulang `tersedia 0 pcs` tebal + `Gudang 4000`; ringkasan 2 baris; pencarian tertanam di dalam kartu daftar. Belum "daftar yang bisa dipindai". |
| Input Utility | **TIDAK LULUS** | Bilah aksi lengket `Kosongkan isian / Simpan pembacaan` menutupi helper + baris `Konsumsi` saat menggulir; redaksi di layar `Pembacaan sebelumnya 10 Des: …; angka tidak boleh lebih kecil` — bukan redaksi terkunci mandat (`Pembacaan terakhir … (terkunci, koreksi lewat Riwayat)`) dan probe hanya memeriksa frasa itu ada di suatu tempat di halaman; Gas/Solar berlabel `Pemakaian hari ini` tetapi helpernya bicara angka meter tidak boleh lebih kecil — semantik membingungkan yang sama dengan kritik #6. `Pratinjau hitungan` jadi pil yatim. |
| Input POC | **LULUS** | Satu tugas, ramping, jalan koreksi jelas. Catatan: ikon labu generik untuk hasil produksi; ruang kosong besar di bawah. |
| Pemakaian Sparepart | **TIDAK LULUS** | Tombol `Kirim permintaan` tampil biru penuh seperti aktif padahal teksnya `Pilih material dulu untuk mengirim permintaan` — keadaan nonaktif tidak diredam; `Nilai pemakaian —` di atas washes hijau (hijau = berhasil untuk nilai kosong); field `Satuan —` terkunci tanpa penjelasan. |
| Barang Masuk | **LULUS** (catatan) | Satu form (gabungan dua form tertutup), khusus Admin Sparepart jelas. Catatan: subjudul halaman dan judul kartu mengulang kalimat yang sama persis. |
| Riwayat Pemakaian | **TIDAK LULUS** | Pil filter terpotong `Ditol…` di 360px tanpa petunjuk geser yang jelas; `WO-2026-12` patah dua baris di tiap baris; `Diminta 1001, disetujui 1004` — kode orang, bukan nama. |
| Kalibrasi | **TIDAK LULUS** | `Jadwal` dan `Daftar alat` menampilkan 12 alat yang sama dua kali dalam satu halaman; chip `Terlambat 13 hari`/`Terjadwal` berulang di tiap baris — duplikasi + pengulangan yang dikritik mandat. |
| Laporan (ringkasan) | **TIDAK LULUS** | Hero `Rp125.276.421` + baris navigasi bagian sudah berhierarki, tetapi label grafik `Rata-rata Rp12,49 jt` bertabrakan dengan batang/garis; 3 tile mini sempit teksnya patah-patah; paragraf ringkasan padat; daftar meter mengulang `bulan lalu (tgl 1–13) Rp0` lima kali. |
| Laporan Utility | **TIDAK LULUS** (kritis) | Tabel 360px mematahkan angka di tengah: `Rp12.1 / 18.696`, POC `12.2 / 20`, `Belu / m diisi`, total `Rp137. / 395.11 / 7`. Mandat: "tabel yang utuh tanpa geser horizontal" — tidak geser, tetapi tidak utuh/terbaca. Di 540px tabel utuh; label grafik tetap bertabrakan di kedua lebar. |
| Laporan Sparepart | **TIDAK LULUS** | Donut sudah ramping (88px, basis `51% permintaan… bukan pemakaian anggaran` tertulis), tetapi angka utama patah `Rp1.484.0 / 00` di 360px; baris pemakaian mengulang pola WO patah + `Diminta 1001`. |
| Laporan POC, Semua modul, Profil, sheet Input cepat, Riwayat Utility/POC/Barang Masuk, Penyesuaian | **TIDAK DINILAI = belum lulus bukti** | Tidak ada screenshot sesudah untuk layar-layar ini (15 layar terpotret dari ±28 rute IA). Probe teks (`semua modul label IA`, rute admin) bukan bukti visual; gerbang tidak memberi PASS tanpa melihat layar. |

## Delapan kritik owner — status penutupan

1. Perhatian mendominasi/duplikasi lonceng — **tertutup** di Beranda
   (sebaris + `99+`), sisa chip `Belum lengkap` duplikatif.
2. Tab geser menggabungkan halaman — **tertutup** secara IA (probe alias +
   rute terpisah; tidak ada tab antar-tugas di shot). Pil yang tersisa
   adalah filter dataset sama — sah.
3. Stok bertumpuk/chip berulang — **setengah**: chip hilang, pengulangan
   `0 pcs/Gudang 4000/stok habis` per baris dan 100 baris sekaligus tetap.
4. Monitoring hanya memonitor — **tertutup** (probe forms=0/inputBtns=0 di
   pantau; shot tanpa form). Kualitas pantau-nya yang gagal, bukan IA-nya.
5. Laporan membingungkan — **belum**: hierarki hero ada, tetapi tabel patah
   360px + label grafik bertabrakan = belum premium/profesional.
6. Redaksi "Sudah tercatat" — **setengah**: frasa lama hilang, tetapi
   redaksi pengganti di field bukan bentuk terkunci mandat dan semantik
   Gas/Solar tetap membingungkan.
7. Donut membengkak — **tertutup** (keluar dari Beranda; 88px + basis di
   Laporan Sparepart), sisa angka di sampingnya patah di 360px.
8. Hanya biru-putih — **setengah**: kuning perhatian/hari-ini + merah
   terlambat/stok habis sudah berfungsi semantik dan tipis; tetapi identitas
   visual keseluruhan masih navy-putih generik — ikon semua modul kotak
   biru pucat yang sama, tanpa chip pastel khas per modul/kedalaman lembut
   referensi. Rubrik identitas Cindy (2/10) naik, belum selesai.

Yang sudah bagus dan wajib dipertahankan: kejujuran data basi
(`Terakhir 10 Des, 3 hari lalu`, hari kosong ≠ Rp0, kotak putus-putus),
hero per role, badge `99+` dengan total persis di baris perhatian, tema
gelap berfungsi penuh di semua shot, target sentuh besar, label Bahasa
Indonesia, notifikasi per role 1000/994 dan validasi menolak tetap
(probe-results.json).

## Slop yang ditemukan (ringkas, terurut dampak)

1. Angka uang patah di tengah pada 360px (tabel Laporan Utility, hero
   Laporan Sparepart) — cacat keterbacaan kritis, lolos probe overflow.
2. Label grafik bertabrakan dengan batang/garis rata-rata di Laporan,
   Laporan Utility, dan tren Monitoring Utility (360 + 540).
3. Pengulangan per baris sebagai pengganti chip: `tersedia 0 pcs`,
   `Gudang 4000`, `stok habis`, `Terlambat 13 hari`, `bulan lalu … Rp0`.
4. Duplikasi isi: Kalibrasi Jadwal = Daftar alat; chip `Belum lengkap` =
   baris perhatian; subjudul Barang Masuk diulang sebagai judul kartu.
5. Keadaan menyesatkan: tombol kirim tampak aktif saat belum bisa dikirim;
   nilai kosong di atas hijau; sorotan nav `Lainnya` di Perlu perhatian.
6. Generik/interchangeable: ikon garis di kotak biru pucat yang sama untuk
   semua modul, daftar meter datar berisi `—`, topbar `ESS` teks polos di
   360px (logo+Plant hanya muncul di 540px) — belum Soft Industrial Premium.
7. Bukti tidak lengkap: 13+ layar/rute tanpa screenshot sesudah.

## Syarat sebelum PASS (verifikasi spesifik)

1. Tabel/angka 360px tidak patah di tengah token angka/kata — buktikan
   screenshot Laporan Utility + Laporan Sparepart 360px terang/gelap;
   tambah probe yang menolak patahan token, bukan hanya overflow.
2. Label rata-rata + label nilai grafik tidak menimpa batang/garis di
   360/540 — screenshot tiga grafik.
3. Baris stok/kalibrasi/monitoring tanpa pengulangan status per baris bila
   seragam (status di ringkasan/filter saja, sesuai mandat) dan Stok tidak
   merender 100 baris sekaligus tanpa pemotongan yang dirancang.
4. Kalibrasi satu daftar (jadwal ATAU daftar alat, bukan keduanya);
   redaksi field Input Utility sesuai bentuk terkunci mandat termasuk
   semantik Gas/Solar; bilah aksi lengket tidak menutupi helper/konsumsi.
5. Keadaan nonaktif diredam, hijau hanya untuk nilai/keberhasilan nyata,
   sorotan nav Perlu perhatian benar, pil filter Riwayat utuh/berpetunjuk.
6. Screenshot sesudah untuk Laporan POC, Semua modul, Profil, Input cepat,
   riwayat-riwayat, Penyesuaian (360/540 × terang/gelap) lalu nilai ulang
   layar yang TIDAK LULUS + yang belum dinilai saja.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan gerbang ini | Bukti |
|---|---|---|---|
| UI Finish Gate Reviewer (role `design-ui-finish-gate-reviewer.md`) | PASS hanya bila layar mengomunikasikan produk + alur utama tanpa filler generik; HOLD bila temuan kritis tersisa; bukti sebelum opini; jangan lunakkan HOLD jadi nice-to-have | HOLD keseluruhan walau IA/probe hijau; verdict per layar, bukan skor agregat | Tabel verdict + syarat PASS di dokumen ini |
| design-review | Squint test hierarki; satu CTA dominan; ikon satu keluarga konsisten; truncation tidak memotong makna; cek terang+gelap | Beranda/Login/POC lulus squint; ikon kotak biru seragam + angka patah = temuan High; gelap dicek semua layar | Shot sesudah 360/540 terang/gelap |
| web-quality-audit | Kontras WCAG AA, target sentuh ≥48px, CLS, jangan jadikan skor agregat bukti; pisahkan temuan terukur dari hipotesis | Probe 77/77 tidak diterima sebagai bukti visual; `ovf=0` vs angka patah dicatat sebagai celah pengukuran | `probe-results.json` vs shot laporan-utility-360 |
| better-interface | Trigger HIGH: konten terpotong tanpa jalan ke nilai penuh, arti hanya warna, keadaan menyesatkan; peringkat dampak; bukti yang bisa dicek | Angka patah + pil `Ditol…` + tombol tampak-aktif + hijau-kosong = HIGH di atas temuan polish; layar tanpa shot = tidak dinilai, bukan Clear | §Slop 1/5, baris TIDAK DINILAI |
