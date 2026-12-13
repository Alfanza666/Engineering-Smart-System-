# Cara kerja skill UI ESS — perubahan sejak audit slop 12 Des 2026 23:39 WITA

Owner: "Banyak saya temukan design AI SLOP!. coba kamu audit sendiri. jika tidak ketemu sama dengan apa yang saya temukan, sepertinya kamu harus pelajari dan rubah cara skillmu kerja"

## Akar kenapa slop lolos gate sebelumnya (bukti: audit-qa-hana.md §6, audit-ui-design.md)
1. Pemetaan skill berhenti di spec: tabel skill→aturan rapi, tapi skrip uji hanya cek fungsi+overflow+font minimum. Nol cek kontras, target sentuh, radius, pill, eyebrow, dead tap, kepadatan. Aturan skill tidak pernah jadi assertion.
2. PASS fungsional dijual sebagai PASS visual ("26/26 PASS" padahal scope-nya fungsi). Reality Checker direduksi jadi "screenshot dilihat integrator" — menilai kerja sendiri.
3. ±7 waiver menelan aturan (radius, grid KPI, pill, body 14px, tracked-caps, shadow) tanpa dijumlahkan dan tanpa persetujuan owner atas hasil akhir.
4. Spec bagus tidak di-diff ke render (tile 2×2, label 13px, chip 40px dilanggar implementasi; pola sama sudah dicatat sejak v0e-slop-audit).
5. Screenshot diambil, bukan dibaca: desktop hanya Beranda/Login yang dilihat; layar desktop lain rusak (tabrakan kelas .side) dan tidak ada yang tahu.
6. Tiap ronde menambah, tidak pernah menghapus: copy tutorial, banner peran, status karangan menumpuk.
7. Data uji kaya menutupi empty state nyata hari pertama operator.

## Perubahan cara kerja konkret (berlaku mulai audit ini)
1. **Gate visual terukur** `qa/slop-audit/slop-gate.mjs` wajib jalan sebelum deploy, exit non-zero = tidak deploy. Ambang: kontras AA, % teks 12px, pill per layar, eyebrow uppercase, overflow, dead tap, target sentuh <44px, radius di luar token.
2. **Matriks screenshot semua layar × role relevan, 390px + desktop**, dibaca dan ditandatangani agen non-integrator. Layar yang tidak ada screenshot-nya = belum diuji, tidak boleh diklaim.
3. **Verdict Reality Checker independen tertulis** sebelum deploy; integrator tidak menilai kerjanya sendiri.
4. **Anggaran waiver maks 3** per rilis, dicatat eksplisit di laporan dengan alasan owner; waiver bahasa desain ≠ waiver kepadatan/hierarki/kejujuran status.
5. **Assertion spec↔render**: angka di spec (grid, ukuran label, chip) dicek terukur di render, bukan dipercaya.
6. **Lint copy**: tidak ada Bahasa Inggris salinan referensi, copy tutorial/developer, istilah mentah (baseline, rumus, kode audit) di UI produksi.
7. **Satu fakta satu tempat** di Beranda; status tidak boleh mengarang ("Tercatat"/"Beres" untuk data kosong dilarang).
8. **Klaim PASS wajib menyebut scope**: PASS fungsi ≠ PASS visual; laporan menyebut keduanya terpisah.
9. Screenshot berdampingan referensi owner wajib untuk layar yang punya referensi.
10. Empty state diuji dengan data kurus seperti hari pertama operator, bukan data uji kaya.
