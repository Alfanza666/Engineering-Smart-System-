# ESS v1.3.0 — Struktur halaman terpisah + tipografi referensi + tema

Live: https://ess.alfanza.my.id (health v1.3.0, https 200, http 301→https, diverifikasi eksternal 13 Des 2026 ~01:10 WITA).
Backup VPS 1: `ess-go.bak-struktur-pre`, `ess-data.json.bak-struktur-pre`, `ess-go.bak-tema-pre`, `ess-data.json.bak-tema-pre` di `/root/ess-go/`.

## Yang berubah (feedback owner 13 Des 00:50 + koreksi 00:51 + jangkar referensi 00:53 + tema 01:05)
1. Tipografi rapat premium referensi: tubuh 14px, label 12,5–13px, judul halaman 18px, sapaan 20px, KPI 18–20px; elemen bersaing dikurangi (chart/kalibrasi/admin card keluar dari Beranda).
2. Beranda pola referensi: header ramping (menu, logo ESS, cari, lonceng badge, avatar), sapaan + pill status kanan, 4 KPI sejajar satu baris, kartu Biaya Sparepart (chip, badge, pengeluaran, ring, sparkline, Lihat detail), Pemakaian Utility tab pill + 4 kotak, daftar peringatan, nav Beranda/Monitoring/Input lingkaran tengah/Peringatan badge/Lainnya. Screenshot berdampingan: `berdampingan-referensi.png`.
3. Halaman terpisah: Monitoring (tab Utility/Sparepart), Input Utility, Riwayat Utility, Stok, Input Stok (Admin Sparepart saja, terkunci untuk lain), Pemakaian, Riwayat Pemakaian, Peringatan, Laporan per bagian Ringkasan/Utility/POC/Sparepart. Sidebar grouping Utama/Utility/Sparepart/Operasional/Administrator. Quick action tengah tetap, 2 item.
4. Overview Management lengkap: 8 tile + tabel biaya per meter + chart 14 hari (utility hari/bulan ini vs bulan lalu, POC, Rp/1.000 pcs dari hari lengkap, sparepart vs bulan lalu, nilai stok, stok kosong/menipis, kalibrasi bulan ini, status input).
5. Duplikat utility ditolak tegas: backend 409 `UTILITY_DUPLICATE` terstruktur (meter, tanggal, angka tercatat, arah koreksi), endpoint batch atomik (satu gagal = tidak ada tersimpan, nol audit/ORS), UI banner + field terkunci, restore backup berisi duplikat ditolak.
6. Chart: label sumbu maks 5 titik, sparkline skala benar, label rata-rata kanan — tidak bertabrakan di 390px.
7. Tema Terang/Gelap/Otomatis di profil, tersimpan per perangkat, anti-kedip (script head sebelum CSS), splash video + logo gelap owner mengikuti tema, kontras AA kedua tema.
8. Fungsi/data/role/NIK/permission/ORS queue/logo/PWA/splash 5 detik utuh. PM/CM/WO tetap disimpan, tidak tampil.

## Bukti
- Uji struktur Playwright `qa/struktur-test.mjs`: 16/16 PASS (nav, KPI sejajar, font, quick action, duplikat banner+terkunci, Input Stok terkunci operator/tampil Admin Sparepart, laporan per section, overview 8 tile+5 meter, sidebar, console error 0).
- Uji tema `qa/tema-test.mjs`: 7/7 PASS (default terang, gelap berlaku+tersimpan reload, AA gelap, otomatis terang/gelap perangkat).
- Gate slop diperluas ke layar baru `qa/slop-audit/slop-gate.mjs`: GATE LULUS 63 layar (`qa/struktur/slop-gate.log`).
- API duplikat: POST tunggal tanggal sama → 409 terstruktur; batch berisi duplikat → 409, 0 tersimpan.
- Screenshot 390px + desktop di `qa/struktur/` (beranda operator/management, monitoring, input, riwayat, stok, input stok, pemakaian, laporan per section, peringatan, gelap, profil tema, berdampingan referensi).

## Pemetaan skill → aturan → keputusan → bukti
| Skill/role | Aturan | Keputusan | Bukti |
|---|---|---|---|
| agency-agents UI/Design (spec worker) | Jangkar referensi persis, token type turun satu langkah, tubuh ≥14 | Token 14/13/12,5, KPI 4 sejajar, tab pill, nav referensi | `qa/struktur-design-spec.md`, `berdampingan-referensi.png` |
| agency-agents Backend/Security | Error terstruktur + idempotensi kunci natural, all-or-nothing, least privilege | 409 UTILITY_DUPLICATE, batch atomik, restore divalidasi, overview ter-gate | `qa/struktur-backend-spec.md`, uji API 409 |
| agency-agents Reality Checker/Hana | Default NEEDS WORK, gate terukur, matriks layar×role | Gate diperluas 63 layar lulus; verdict independen Hana atas hasil akhir BELUM diperoleh (rencana QA saja) | `qa/struktur-qa-plan.md`, `slop-gate.log` |
| hallmark/no-slop-ui/bahasa-indonesia | Satu fakta satu tempat, copy Indonesia, tanpa pill dekoratif berlebih | Chart duplikat Beranda dihapus, label pendek, pill gate lulus | screenshot Beranda, gate log |
| Qwen-4-Max (otak kedua) | Risiko font kecil lapangan, duplikat wajib constraint | Tubuh tetap 14px, batch atomik | kritik tercatat di sesi koordinator |

## Jujur / sisa
- Verdict Hana independen atas build final belum ada; yang ada rencana QA + gate terukur lulus + screenshot yang koordinator lihat sendiri.
- Perbandingan "bulan lalu" overview = bulan lalu penuh vs bulan berjalan parsial (disebut apa adanya di tile).
- Staging seed QA (NIK 900001–900006) hanya lokal, tidak di live. Data live tidak diubah selain backup.
- Owner finger test di HP tetap perlu: login NIK, ganti kata sandi, coba tema, input utility Senin.
