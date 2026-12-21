# Evidence v1.28.1 pilihan sheet impor stok (staging, belum deploy)
Bug: xlsxRows memilih xl/worksheets/*.xml pertama urutan zip; template disimpan ulang Excel (sheet2/Petunjuk dulu) terbaca sheet Petunjuk.
Fix main.go:10601 xlsxSheetFile (workbook.xml+rels; Impor Stok > workbook pertama non-Petunjuk > fallback zip), dipanggil main.go:10729. Versi 1.28.1 main.go:3975,5803,14616,15818,16997.
Build: go vet main.go OK; go build -o qa/v1281/ess-staging main.go OK (go build . gagal lama: work-main.go duplikat deklarasi, bukan perubahan ini).
Staging port 18129, data salinan qa/v128/data.json, login qasparepart. Health 200 v1.28.1. Probe qa/v1281/probe.log:
- template-asli 200: 1 baris row3 DUPLIKAT G1D20026 stok2 buffer1 harga75000 (sudah sama)
- template-zip-dibalik (sheet2 dulu) 200: hasil identik persis di atas, 0 baris Petunjuk ditolak
- isi-nyata (openpyxl dari template) 200: row3 OK G1A60013 stok4->5 buffer null->2, row4 OK G1260014 stok2->6
- isi-nyata-zip-dibalik 200: identik isi-nyata
- template-kosong (contoh dihapus) 200: results []
- petunjuk-dulu-tanpa-impor (sheet Data, Petunjuk urutan workbook 1) 200: 2 OK sama isi-nyata
- tanpa-workbook-fallback 200: DUPLIKAT G1D20026 sama template-asli
UI qa/v1281/shots.log + impor-stok-390.png (390x844, dilihat sendiri): upload isi-nyata-zip-dibalik -> 2 Siap 0 Duplikat 0 Ditolak, overflow 0, pageerror 0, meta version 1.28.1.
Skill delegated_ui_evidence_gate: "Test the main flow for real with the primary action and the login path" -> login+preview API+upload UI di atas; "Capture evidence at a real phone viewport of 390 by 844 in one screen" -> impor-stok-390.png; "Keep function checks and visual checks as separate verdicts" -> probe.log vs screenshot; "Show the evidence before deploying" -> staging saja, TIDAK deploy.
