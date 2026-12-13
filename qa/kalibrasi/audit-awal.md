# Audit awal Kalibrasi ESS v1.16.0 (14 Des 2026)
Menunggu temuan website ORS dari Luna sebelum finalisasi. Kalibrasi = monitoring internal Schedule + Realisasi, bukan vendor.

## Data live (dibaca read-only VPS 1)
- Master alat: 10 dari 154 alat ORS (contoh awal), 3 tidak aktif.
- Jadwal: 14 baris — Nov 2026: 10 alat, Des 2026: 4 alat Timer (AUP-14049/14046/14047/14045). Semua status mentah "This Month", realisasi kosong.
- Jan 2027: 10 alat di ORS, rincian belum diambil (temuan Luna sebelumnya).

## Fungsi yang kabur (akar owner: tidak jelas fungsinya)
1. Halaman Kalibrasi hanya daftar jadwal + daftar alat. Tidak ada aksi: tidak bisa menandai realisasi, tidak ada tanggal realisasi, hasil, sertifikat, PIC, interval, jadwal berikutnya.
2. Status SELESAI hanya dari teks status impor (selesai/done/ok) — tidak ada jalur UI/backend untuk mencapainya, jadi Monitoring "Sudah kalibrasi" selamanya 0 dan Laporan Realisasi % selamanya 0.
3. Jatuh tempo ditebak akhir bulan periode; tidak ada due date/interval per alat.
4. Master alat dan jadwal tidak terhubung (kode jadwal Nov tidak ada di master 10 alat; alat tidak aktif AUP-14003/14004 justru terjadwal Nov).
5. Tidak ada pencarian/filter lokasi/PIC/periode, tidak ada ringkasan bulan ini, tidak ada ekspor dari halaman Kalibrasi.
6. Impor tools/calibration satu-satunya pintu data; tidak ada tambah/edit alat/jadwal manual.
7. Notifikasi lewat jadwal ada, tapi tidak ada tindak lanjut dari notifikasi selain daftar.

## Rencana perbaikan (final setelah temuan ORS Luna)
- Struktur jelas: Ringkasan (bulan ini, lewat jadwal, realisasi %) -> Jadwal per periode -> Realisasi (tandai selesai: tanggal, PIC Internal/Eksternal/TERA, hasil, catatan/sertifikat) -> Master alat (cari, lokasi, interval, aktif/nonaktif) -> Laporan realisasi konsisten.
- Backend: field realisasi aditif, endpoint tandai realisasi berizin + audit, status terhitung satu sumber untuk Beranda/Monitoring/Laporan/notifikasi.
- Data tidak dikarang: realisasi lama tetap kosong, master 154 menunggu ekspor ORS owner.
