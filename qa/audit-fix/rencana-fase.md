# Rencana Fase — Perbaikan Menyeluruh ESS (Orchestrator: Luna, Koordinator pelaksana)
Skill koordinator: agency-agents, agent-task-coordinator.
Aturan: laporan tanpa bukti ditolak; fase tidak dilompati; data tidak diarang; CM/PM/WO HOLD; rumus terverifikasi tetap.

## Fase 0 — Rencana + matriks (GERBANG 0)
- Matriks H1-H6/M1-M7/L1-L3 → role → gerbang → uji: Hana (matriks-temuan.md)
- Spec Backend Fase 1, spec Frontend Fase 1, UX+Copy antrean Perlu perhatian + kamus istilah
GERBANG 0 lolos bila matriks lengkap + spec presisi siap tempel diterima koordinator.

## Fase 1 — P0 data tidak sah (H2,H3,H4,H6,M1,M3,M5)
Integrator menerapkan spec ke main.go → staging → probe Hana → deploy backup → verifikasi eksternal.
GERBANG 1: meter mundur tertolak klien+server; POC -5 tertolak; Nov Terlambat di Des, notifikasi=jumlah; data >1 hari peringatan; sandi awal dipaksa ganti; sapaan benar.

## Fase 2 — Data/laporan jujur (H5, M2, M6, M7) — LULUS v1.6.0
Definisi mandat koordinator 13 Des 2026 mengesahkan pemetaan H5/M2/M6/M7 (matriks diperbarui). Gerbang 2 Hana 34/34 + regresi Gerbang 1 21/21 di staging; laporan qa/audit-fix/laporan-fase2.md.
## Fase 3 — Spesifikasi visual paralel (UI Designer, Brand, Tipografi, Grafik, UX, Copy) — GERBANG 3 Finish Gate nilai mockup
## Fase 4 — Implementasi UI semua rute (H1,M4,L1,L2,L3) — LULUS v1.7.0
Probe Fase 4 49/49 (overflow 16 rute+404 320/390/540/1280 terang+gelap, antrean/badge/notifications sama, M4, L1/L2/L3, kontras, logo, keyboard) + regresi Gerbang 1 21/21 + Gerbang 2 34/34; screenshot viewport fase4-shots/ + berdampingan referensi; laporan qa/audit-fix/laporan-fase4.md. Penyimpangan tercatat: Operator tetap melihat kalibrasi (Gerbang 1 H2 menang atas tabel role UX), koreksi merek L2 ditahan menunggu konfirmasi owner (Gerbang 3).
## Fase 5 — Gerbang akhir independen: Finish Gate + Accessibility + Hana, masing-masing lulus sendiri

## Log gerbang
- Langkah 0 install skill: LOLOS (Luna, 13 Des 2026, 4 skill terverifikasi tanpa script)
- Gerbang 0: menunggu matriks+spec
- Gerbang 2: LULUS v1.6.0 (Hana 34/34, Gerbang 1 regresi 21/21, 13 Des 2026)
- Gerbang 3: LULUS BERSYARAT, Fase 4 dibuka (keputusan konflik + syarat mengikat di gerbang3-finish-gate.md)
- Gerbang 4: LULUS v1.7.0 (probe Fase 4 49/49 + Gerbang 1 21/21 + Gerbang 2 34/34, 13 Des 2026)
