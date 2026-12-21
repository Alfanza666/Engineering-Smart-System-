# Evidence v1.27.0 STAGING — belum deploy, live tetap v1.26.1
Snapshot data live 21 Des 15:47 WITA, staging port 18127, akun QA sparepart.
## MEIJI live apa adanya
G1D20026 stok 4. Penyesuaian opname 0->2, 21 Des 14:45, Ahmad Pauzian Noor, "Hasil Opname Gudang". Barang masuk +2, dicatat 21 Des 15:08, tgl transaksi 7 Des, catatan 4200085939, pelaku sama, stok 2->4. Harusnya 2 (WA Pauzi).
## Probe API
- GET /api/materials/1242/stock-history 200: 2 entri, keduanya suspect_double=true.
- POST batalkan Barang masuk: stok 4->2, entri Pembatalan -2, asal pill Dibatalkan.
- POST batalkan ulang: 409 sudah dibatalkan.
## UI 390x844 (dilihat sendiri, overflow 0, pageerror 0)
- stok-meiji-390.png: tombol Riwayat/Atur/Nonaktifkan sebaris.
- riwayat-meiji-390.png: sheet riwayat, pill Dugaan double input, tombol Batalkan.
- batalkan-meiji-390.png, sesudah-batal-390.png: stok kini 2.
- Pencarian "additive j1188" saat saringan Slow: 1 hasil (sebelumnya tersaring kelas).
- pemakaian-mirip-390.png: 2 pill Mirip transaksi lain (Additive #1586/#1589 identik, dua-duanya tercatat PENDING; bukan duplicate guard — backend tidak menolak, tampilannya yang identik tanpa nomor).
## Pencarian beda hasil — akar
Fungsi cocokCari sama, tetapi pencarian stok melewati saringan kelas Fast/Slow/Critical/stok habis/menipis; pencarian input tidak. Perbaikan: saat kata kunci terisi, saringan kelas diabaikan.
