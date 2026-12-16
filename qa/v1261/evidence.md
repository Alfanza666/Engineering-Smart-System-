# Evidence staging v1.26.1 — pembanding utility (BELUM deploy)
Akar: live ada reading 16 Des, 15 Des kosong (End form kertas kosong, tidak diinput).
periodDates today mengunci prev=15 Des -> null -> "belum ada pembanding".
Akar kedua: usage Listrik impor Des sudah kWh (520) sedangkan input live delta meter (0,54);
usageDisp mengalikan 1000 lagi -> trend 99,9% salah.
Fix: fallback pembanding Hari ke tanggal tercatat terakhir (label vs 14 Des, Solar vs 4 Des),
guard multiply Listrik JS+Go bila usage>10 sudah kWh.
Hasil staging 390x844: Listrik Turun 2,4% vs 14 Des; Air Turun 1,1%; Gas Turun 25,3%;
Solar Turun 100% vs 4 Des. Overflow 0, pageerror 0. Screenshot beranda-utility-390.png.
Skill delegated_ui_evidence_gate -> evidence viewport 390x844 satu layar -> screenshot dibaca sendiri;
function vs visual terpisah. Menunggu persetujuan owner, live tetap v1.26.0.
