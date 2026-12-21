# Evidence v1.28.0 Impor Stok Excel (staging, belum deploy)
Owner 21 Des 15:58 WITA: upload template stock jangan csv, bingung orang makainya.
- UI kartu: "Unduh template Excel" + "Pilih berkas Excel", teks Excel: Kode Material, Nama, Stok, Buffer, Harga. Cek otomatis: kata CSV di kartu = false.
- GET /api/stock/import/template.xlsx (sparepart/admin): 200, filename template-impor-stok.xlsx. Dibuka openpyxl: sheet [Impor Stok, Petunjuk]; baris1 petunjuk, baris2 Kode Material|Nama|Stok|Buffer|Harga, baris3 contoh G1D20026 (hapus sebelum kirim); Petunjuk cara isi per kolom.
- Probe uji-impor.xlsx (openpyxl): preview baris3 Siap stok 4->2 buffer 1 harga 75000, baris4 Ditolak kode tidak dikenal, baris5 Duplikat kode berulang; konfirmasi impor 200 hasil sama. Error per baris jelas.
- CSV belakang layar: preview text/csv tetap 200 Siap (tidak ditampilkan di UI).
- Screenshot 390x844 dilihat sendiri: impor-excel-390.png, pratinjau-excel-390.png; overflow 0, pageerror 0; unduhan UI = template-impor-stok.xlsx.
- Skill delegated_ui_evidence_gate: "Capture evidence at a real phone viewport of 390 by 844 in one screen" -> screenshot di atas; "Reject long explanatory paragraphs" -> kartu hanya label pendek; "Show the evidence before deploying" -> staging saja.
