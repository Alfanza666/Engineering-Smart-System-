# Evidence — Integrasi Perbaikan 90% ESS v1.10.0 (13 Des 2026)

Basis spec: `spec-frontend.md`, `spec-diagram.md`, `observasi-ors-laporan.md` (folder ini).
Implementasi: `ess-go/main.go` (backup `main.go.bak-perbaikan90-pre`).

## Skill diagram-design — TIDAK diinstall

Install `cathrynlavery/diagram-design` terhalang pemeriksaan risiko script Python
(13 file Python di `skills/diagram-design/scripts/`). Sesuai instruksi integrator:
**tidak diinstall**, aturan desainnya dipakai dari teks spec-diagram.md (deletion,
densitas 4/10, focal 1–2 elemen, gap data diskontinu, label mask, fakta terlihat
tanpa hover). Keputusan install subset teks tetap di tangan owner.

## Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| better-layout | Align to shared edges; visual order = DOM order | Nav Beranda·Monitoring·Input·Lainnya·Profil; garis kuning `left:50%+translateX(-50%)` satu aturan | probe NAV-01, LINE-* (left 38,59px = 50% slot 77,19px, lebar 44px); shots/beranda-390-terang.png |
| better-layout | Short view links deeper; one primary action | Monitoring 4 tab menyaring, Ringkasan diagram+4 angka dulu, maks 5 baris, CTA detail | probe MON-01..04; shots/monitoring-*-390-terang.png |
| better-layout | Plan for growth & clipping, minmax(0,1fr) | Stok mobile grid kartu, nama lebar penuh break-word; brand wrap balance 320px | probe STOK-01, W320-*; shots/stok-390/320-terang.png |
| ui-ux-pro-max | Bottom nav ≤5, deep linking, back predictable | tab=ringkasan/utility/kalibrasi/sparepart di URL, tautan lama tab=utility tetap | probe MON-04 |
| ui-ux-pro-max | Touch ≥44px, aria-expanded, fokus kembali | Profil bottom-sheet dari navbar, Escape+klik luar menutup, fokus ke Profil | probe PROF-01/02; shots/profil-390-terang.png |
| better-ui | Exact values, satu detail satu cara | Satu gaya badge pill merah #D92D20 cap 99+ ring var(--card); hamburger/avatar atas/opPill dihapus (grep = 0) | probe TOP-01, BADGE-01 |
| better-typography | Tabular numbers, nowrap badge | Badge + angka stok/monitoring tabular | CSS v1.10.0 di main.go |
| impeccable | clarify + distill + Operate consistency | "Terlambat" → "Belum diisi"/"Lewat jadwal" semua permukaan (grep tampil = 0, identifier internal tetap); hero tanpa pill meter; kerangka identik 3 role | probe LBL-01, HERO-01, ROLE-* |
| diagram-design (teks spec) | Deletion, focal 1 elemen, gap ≠ 0, label mask, fakta tanpa hover | Hari kosong tanda — + underline putus; tren putus tanpa marker baseline; tick nice dari 0; mask label rata-rata/batas; batas solid vs rata-rata dash; sparkline total terlihat, cincin emas berongga bila 0 | shots/monitoring-ringkasan-390-terang.png (hari kosong Rab 9 = —), beranda sparkline |
| chart-designer/d3-viz | Sumbu 0, tick bulat, keyboard, role img+desc | niceCeil, 4 tick, roving tabindex ←/→ 1 tab stop/chart, render ulang tema/resize | kode barChart/trendChart; probe ERR-01 |
| bahasa-indonesia + observasi ORS | Basis periode sama, kelengkapan, pangsa, hari kosong ≠ 0 | Laporan: komposisi per meter urut biaya + pangsa %, kelengkapan tercatat per meter (Solar terlihat bolong), sparepart top 5 + pangsa | probe LAP-01..03; shots/laporan-390-terang.png |

## Hasil uji staging

- Binary staging lokal (seed QA: 45 hari readings dgn hari kosong, material nama
  panjang, kalibrasi lewat jadwal, 4 role) — probe Playwright `probe.mjs`:
  **29/29 PASS, 0 FAIL** (`results.json`), overflow 0 di 320/390 terang+gelap,
  tanpa error konsol.
- Screenshot 390 terang+gelap berdampingan: `shots/beranda-390-berdampingan.png`,
  `shots/monitoring-ringkasan-390-berdampingan.png` (+ per halaman & 3 role).
- Logika/rumus/hak role tidak diubah; CM/PM/WO tetap HOLD; data produksi tidak
  dikarang/diutak-atik (deploy hanya ganti binary, backup binary+data dulu).
