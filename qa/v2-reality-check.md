# ESS Go v2 — Reality Check (QA)

Tanggal cek: 10 Desember 2026
Bukti yang diperiksa: `qa/ess-go-dashboard-390.png` (390×3913 px), `qa/test-results.json`

## Vonis v1: NEEDS WORK

Bukan READY. Fungsi dasar terbukti jalan sebagian, tetapi bukti visual menunjukkan UI belum layak diserahkan dan bukti tes belum cukup kuat untuk sertifikasi.

### Alasan berbasis bukti

1. **Semua modul ditumpuk dalam satu scroll panjang.** Screenshot dashboard 390 px adalah satu halaman setinggi 3913 px berisi Utility → POC → Sparepart Good Issue → Laporan harian berurutan. Tidak ada beranda ringkasan; halaman langsung membuka form Utility.
2. **Navigasi menimpa konten.** Bar `Utility | POC | Sparepart | Laporan harian` terlihat melayang di atas tombol "Kirim permintaan" dan pesan sukses Good Issue, sehingga tombol/teks tertutup sebagian.
3. **Dropdown terpotong di 390 px.** Opsi meter tampil `PDAM Produksi, m³, tarif Rp20.000/r…` (tarif tidak utuh) dan material tampil `Bearing SLS (BRG-001), stok 20 Pcs, I…` (harga/nilai terpotong). Pengguna tidak bisa membaca pilihan secara utuh sebelum memilih.
4. **Tanggal membingungkan dan tidak konsisten.** Input tanggal tampil `12/09/2026`, tetapi pesan tersimpan, riwayat, dan laporan menampilkan `09/12/2026`. Format input (bulan/tanggal) bertabrakan dengan format tampil (tanggal/bulan) — risiko salah baca tanggal sangat nyata.
5. **Bukti tes terlalu tipis.** `test-results.json` hanya berisi 8 field ringkas (`preview`, `utility`, `poc`, `issue`, `approve`, `report`, `jsonPre: 0`, `tanpaShift: false`) tanpa langkah uji, viewport, URL, waktu, jumlah assertion, atau status PASS/FAIL per langkah. Nilai-nilainya (preview 100 m³/Rp2.000.000, POC 100.676 pcs, issue PENDING Rp300.000, approve APPROVED stok 18, report Rp2.000.000) menunjukkan alur pernah jalan, tetapi tidak membuktikan alur itu bisa diulang dari login sampai laporan dalam satu sesi bersih.
6. **`tanpaShift: false` belum terjelaskan.** Field ini tidak disertai definisi; selama artinya belum jelas dan belum `true`/terverifikasi, klaim "Utility tanpa dimensi Shift" belum terbukti dari file ini.

Yang sudah terbukti dari bukti v1: tidak ada JSON mentah di UI (`jsonPre: 0` dan screenshot bersih), angka preview/simpan/laporan konsisten (100 m³, Rp2.000.000), dan status persetujuan tampil dalam Bahasa Indonesia ("Menunggu persetujuan").

## Kriteria lolos v2 (semua wajib, bisa dicek)

Satu kriteria gagal = vonis tetap NEEDS WORK. Tidak ada lolos sebagian.

### 1. Navigasi per modul, bukan scroll tumpuk
- [ ] Beranda, Utility, POC, Sparepart (Good Issue), Persetujuan, dan Laporan adalah tampilan terpisah; membuka satu modul hanya menampilkan modul itu, bukan modul lain di bawahnya.
- [ ] Screenshot tiap modul di 390 px menunjukkan satu modul per layar (tinggi halaman wajar untuk satu modul, bukan ribuan px berisi semua form).
- [ ] Navigasi terlihat jelas, menunjukkan modul aktif, dan tidak menimpa tombol/teks konten saat scroll (cek di posisi tengah halaman, bukan hanya di atas).
- [ ] Pindah modul tidak menghapus data yang sudah tersimpan; kembali ke modul sebelumnya menampilkan riwayat terakhir.

### 2. Dropdown tidak terpotong
- [ ] Di 390 px, label terpilih pada dropdown Meter dan Material terbaca utuh (nama, satuan/stok, tarif/harga) atau label dipendekkan dan detailnya tampil sebagai teks bantuan di bawah field — tidak ada teks berakhir terpotong di tepi field.
- [ ] Screenshot dropdown dalam keadaan terbuka (Meter dan Material) di 390 px: semua opsi terbaca utuh.
- [ ] Nilai yang dipilih sama dengan yang tampil di pratinjau/riwayat setelah simpan.

### 3. Tanggal Indonesia jelas dan konsisten
- [ ] Tanggal tampil dalam format Indonesia yang tidak ambigu, mis. `9 Desember 2026` (diutamakan) atau `09/12/2026` yang konsisten di semua tempat.
- [ ] Tanggal pada input, pesan tersimpan, riwayat, dan laporan untuk data yang sama harus sama persis — tidak ada lagi pasangan `12/09/2026` vs `09/12/2026`.
- [ ] Uji eksplisit dengan tanggal yang hari dan bulannya berbeda (mis. 9 Desember) dan buktikan tidak tertukar di seluruh alur.

### 4. Beranda ringkasan
- [ ] Setelah login pengguna mendarat di Beranda, bukan langsung form Utility.
- [ ] Beranda menampilkan ringkasan hari ini: pemakaian/biaya utility terakhir, hasil POC terakhir, jumlah Good Issue menunggu persetujuan, dan total laporan harian — atau status kosong yang jujur bila belum ada data.
- [ ] Ada jalan pintas yang jelas dari Beranda ke tiap modul.
- [ ] Angka ringkasan sama dengan angka di modul asal dan laporan (tidak ada angka karangan/placeholder).

### 5. Bukti screenshot wajib
Delapan screenshot, diambil dari aplikasi yang berjalan (bukan mockup), diberi nama jelas di folder `qa/`:
- [ ] Login 390 px dan desktop
- [ ] Beranda 390 px dan desktop
- [ ] Utility 390 px dan desktop (termasuk keadaan dropdown terbuka di 390 px)
- [ ] Persetujuan (approve) 390 px dan desktop
- [ ] Tidak ada tumpang-tindih navigasi, teks terpotong, JSON mentah, atau label teknis parenthetical di screenshot mana pun.
- [ ] Desktop memakai lebar layar penuh secara wajar (bukan kolom mobile di tengah layar kosong).

### 6. Alur ujung-ke-ujung terbukti dalam satu sesi
Satu run bersih, dicatat langkah demi langkah di `test-results.json` (atau file penerusnya) dengan status PASS/FAIL per langkah, viewport, dan nilai yang diamati:
- [ ] Login berhasil dan mendarat di Beranda; login salah ditolak dengan pesan yang jelas.
- [ ] Utility: pilih meter → isi reading → pratinjau menampilkan pemakaian dan biaya → simpan → riwayat dan Beranda berubah sesuai.
- [ ] POC: simpan hasil pcs (dengan dan tanpa berat per pcs) → riwayat menampilkan pcs dan ton dengan benar.
- [ ] Good Issue: kirim permintaan → status "Menunggu persetujuan" → stok belum berkurang sebelum disetujui.
- [ ] Approve: Admin Sparepart menyetujui → status berubah, stok berkurang tepat sejumlah permintaan, dan penolakan (bila ada) juga teruji.
- [ ] Laporan harian untuk tanggal yang sama menampilkan total utility dan POC yang sama dengan data yang baru diinput.
- [ ] Refresh halaman / login ulang tidak menghilangkan data tersimpan.
- [ ] `jsonPre: 0` tetap, dan field sejenis `tanpaShift` terdefinisi jelas serta bernilai lolos.

## Pemetaan role → aturan → keputusan QA

| Role | Aturan spesifik dari role | Keputusan QA pada ESS Go |
|---|---|---|
| Reality Checker (`testing-reality-checker.md`) | Default status "NEEDS WORK" sampai ada bukti yang sangat kuat; implementasi pertama dianggap belum selesai | Vonis v1 = NEEDS WORK meski alur fungsi dasar terbukti jalan |
| Reality Checker | Jangan sertifikasi "production ready" tanpa bukti screenshot lengkap; silang-cek klaim terhadap screenshot dan `test-results.json`, jangan percaya laporan | Menolak kelulusan hanya dari 8 field `test-results.json`; mewajibkan 8 screenshot v2 (login/beranda/utility/approve × 390 px + desktop) |
| Reality Checker | Pemicu gagal otomatis: perjalanan pengguna rusak, inkonsistensi antarperangkat, elemen interaktif tidak berfungsi | Navigasi menimpa tombol, dropdown terpotong, dan tanggal input-vs-tampil tidak konsisten diperlakukan sebagai pemicu gagal, bukan cacat kosmetik |
| Reality Checker | Uji perjalanan pengguna lengkap ujung-ke-ujung dengan bukti, bukan potongan fitur | Kriteria lolos v2 mewajibkan satu run bersih login → utility → POC → issue → approve → laporan dengan PASS/FAIL per langkah |
| Reality Checker | Nilai jujur; skor sempurna/"zero issues" adalah tanda bahaya, bukan lampu hijau | Mengakui yang sudah terbukti (angka konsisten, tanpa JSON mentah) tanpa menaikkan vonis; field `tanpaShift: false` yang tak terdefinisi dicatat sebagai belum terbukti |

## Risiko sisa

- **Salah tanggal operasional:** selama format input dan tampil berbeda, reading/POC bisa tercatat di tanggal yang salah tanpa disadari pengguna.
- **Salah pilih meter/material:** label dropdown terpotong menyembunyikan tarif/harga; risiko salah meter atau salah material saat pilihan mirip.
- **Persetujuan belum terbukti dari sisi pengguna:** bukti v1 menunjukkan approve berhasil di data tes, tetapi belum ada bukti visual alur approve yang bersih di v2; stok dan status harus dibuktikan berubah tepat sekali (tidak dobel saat klik berulang/refresh).
- **Data demo vs data asli:** screenshot v1 berlabel "Trial, data demo"; kelulusan v2 hanya membuktikan kesiapan trial, bukan kesiapan data produksi.
- **Regresi saat memecah modul:** memisahkan scroll tumpuk menjadi navigasi per modul berisiko menghilangkan riwayat/status yang sekarang tampil; kriteria 1 dan 6 sengaja mengunci perilaku itu.
- **Bukti basi:** screenshot dan `test-results.json` v1 berasal dari build lama; bukti v2 harus diambil ulang dari build yang dinilai, bukan dipakai ulang.
