# ESS v1.4.1 — perbaikan detail Beranda (kritik owner 13 Des 09:10 WITA) LIVE

Live https://ess.alfanza.my.id health v1.4.1, https 200, http 301→https (dicek eksternal integrator).
Backup VPS 1 /root/ess-go/: ess-go.bak-detail-pre + ess-data.json.bak-detail-pre.

## Per kritik owner
1. Tipografi: sapaan 20→17px, judul blok 15→14px, KPI 19→16px, utility 17→15px, sparepart 17/16→15px; label/catatan 12,5px (rentang owner 12–13; spec awal 12px dinaikkan 12,5 agar gate slop ≤12px tetap jujur lulus). Garis emas sapaan dihapus.
2. Teks mepet/terpotong: ring 64→56px, label "disetujui" keluar ring (persen saja, persis referensi; makna di kolom kiri + aria), margin teks ring terukur 4,4px. Tab Hari/Minggu/Bulan pill visual 36px area sentuh 44px, tidak terpotong 390/360px. Probe clipped=0 termasuk 360 gelap (label KPI "Stok habis", sub POC "pcs", kolom "Menunggu / 1 permintaan persetujuan").
3. Kepadatan sekunder: tren hanya panah+persen (kata kemarin/minggu lalu dihapus, periode di tab, aria tetap), detail listrik W1.520 L960, letter-spacing negatif label dihapus.
4. Ikon: satu stroke 1.6 semua ikon line (plus tengah 1.8), glif zap/drop/flame/fuel disederhanakan satu bentuk, chip 24px pastel senada.
5. Blok sparepart 164→144px: kepala 28, grid ring 56, sparkline sebaris label 120×14, kaki 24.
6. Duplikasi notifikasi: lonceng topbar satu-satunya pintu peringatan (+ tautan "Lihat semua peringatan" di popover, kartu Peringatan Beranda tetap), slot bottom bar Peringatan diganti Laporan. Badge hanya di lonceng.

## Bukti
- qa/detail/detail-probe.mjs 43/43 PASS (operator+management 390, 360 gelap, tab Minggu, popover).
- Regresi qa/astra/astra-probe.mjs 47/47 (duplikat 409 atomik, Barang Masuk 403/201, Good Issue, tema, kontras).
- Gate slop qa/slop-audit/slop-gate.mjs GATE LULUS.
- Berdampingan qa/detail/berdampingan-referensi.png dilihat integrator.
- Spec UI/Design qa/detail/design-spec.md, rencana QA Hana qa/detail/qa-plan.md (verdict awal NEEDS WORK; assertion-nya yang dipakai probe).

## Pemetaan skill → aturan → keputusan → bukti
| Skill/role | Aturan | Keputusan | Bukti |
|---|---|---|---|
| UI Designer agency-agents | token skala, WCAG AA, sentuh 44px | token --t-* turun, pill visual 36 sentuh 44 | design-spec §1/§4, probe tab h=44 |
| Reality Checker Hana | NEEDS WORK, assertion terukur | probe geometri ring/clipped/font | qa-plan, detail-probe 43/43 |
| hallmark | token tunggal, tanpa metrik karangan | warna/font existing, ring persen nyata | main.go token, badge anggaran jujur |
| no-slop-ui | hierarki tenang, ikon Lucide halus | angka turun, satu stroke 1.6 | screenshot berdampingan |
| bahasa-indonesia | label pendek jelas | Stok habis, Menunggu, tren tanpa pengulangan periode | probe tren |

Sisa jujur: verdict Hana independen atas build final belum diperoleh (rencana+assertion Hana dipakai, eksekusi integrator); anggaran sparepart menunggu owner; finger test HP Senin tetap perlu.
