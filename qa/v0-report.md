# ESS Beranda v0 — implementasi kode nyata, live

**Live:** https://ess.alfanza.my.id — verifikasi eksternal: health `{"app":"ess-go","status":"ok"}`, web **200**, `"tanpa shift"` 0, `"trial"` 0, `#E30613` ada. Binary live md5 `6fb24a55a13ccb56989878e73305d6d6` = binary yang diuji lokal. PID baru 3467416, backup binary lama `ess-go.bak-v0-pre`, data `ess-data.json.bak-v0`. Traefik/aplikasi lain tidak diubah. Hanya `const htmlPage` di `main.go` yang diubah; kontrak API Go tetap.

## Koreksi owner 12 Des 08:38 WITA — diterapkan
1. **4 KPI atas** layout dipertahankan, isi untuk PM/CM/WO **nanti**: angka "—", label "Segera hadir — PM/CM/WO", tanpa data palsu.
2. **4 kotak Utility Beranda:** Listrik LWBP (Rp1.035,78/kWh), Listrik WBP (Rp1.553,67/kWh), Air = PDAM Produksi (Rp20.000/m³), Gas = LPG Usage (Rp19.279/kg). Solar Usage hanya di modul Utility.
3. **Cost Sparepart Monitoring** di bawahnya (Good Issue bulan ini vs budget; budget "Belum ditetapkan" jujur karena API tidak mencatat tanggal Good Issue).
4. **Improve sendiri:** Status input hari ini, grafik biaya utility 7 hari, antrean Good Issue + Setujui dari Beranda, quick actions input.
5. **Warna Sari Roti:** merah `#E30613` primary, putih bersih, teks gelap. Bukan navy/emas, bukan teal, bukan gelap v4. Nilai hex resmi tidak ditemukan di file (grep tidak menemukan hex merah Sari Roti; build lama masih teal) — dipakai atas perintah owner, dicatat sebagai asumsi perintah.

## Cara kerja (gerbang bukti)
- **Koordinator Agents Orchestrator** — 3 worker paralel file terpisah, saya satu-satunya pengedit `main.go`; prefix/suffix di luar `htmlPage` terbukti identik.
- **UI/Design** (UI Designer + UX Architect + hallmark + no-slop-ui + impeccable + web-design-engineer): [v0-design-review.md](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-design-review.md) — 20 baris pemetaan skill→aturan→keputusan→bukti; token lengkap; 3 deviasi dicatat jujur (rasio judul 1,7×, grid KPI dipertahankan atas perintah owner walau no-slop-ui melarang, logo Sari Roti belum tersedia — placeholder teks).
- **Frontend** (Frontend Developer + bahasa-indonesia): [v0-htmlPage.html](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-htmlPage.html) — 828 baris, 9/9 endpoint dipakai, tanpa backtick, `node --check` lolos.
- **Qwen-4-Max** (second_brain.py, 413 token): kritik KPI "Segera hadir" tanpa placeholder → sudah dipenuhi (angka "—" + label); saran retry button tidak berlaku (modul belum ada, bukan gagal load); progress utility sudah punya batas + nilai konteks.
- **QA Reality Checker** ([v0-reality-check.md](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-reality-check.md)): vonis awal **NEEDS WORK** (35/37) → diperbaiki integrator → re-gate **37/37 PASS**.

## Temuan QA yang diperbaiki integrator (8 edit, main.go == qa/v0-htmlPage.html)
- **T1 KRITIS:** "Solar Usage" bocor ke baris Status hari ini di Beranda → Beranda kini hanya menghitung 4 meter Beranda (HOME_METER_ORDER=[5,4,1,2]), "0 dari 4 meter".
- **T2:** latar `#F7F7F8` → putih murni `#FFFFFF`.
- **T3:** header hardcode "Operator" → mengikuti role login.
- **T4:** grafik 7 hari batang Rp0 datar saat data <2 hari → empty state "Grafik muncul setelah ada biaya minimal 2 hari."
- **T5:** progress "1 dari 3" sebelum ada input (Sparepart dihitung selesai saat antrean kosong) → Sparepart dihitung selesai hanya bila ada Good Issue tercatat dan antrean kosong.
- T6 (tombol Setujui mepet bottom nav, tetap bisa diklik) — tidak diubah, dicatat.

## Bukti uji — 37/37 PASS, console error 0
Playwright 390px + desktop, data staging kosong: login salah ditolak, login operator, preview+simpan PDAM 100 m³ Rp2.000.000, POC 100.676 pcs, Good Issue Bearing SLS ×2 Rp300.000 → approve sparepart stok 18, laporan + CSV, sidebar desktop, overflow 0.
- [Beranda 390px](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-beranda-390.png)
- [Berdampingan referensi vs implementasi 390px](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-side-by-side-390.png)
- [Beranda desktop](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-beranda-desktop.png)
- [Hasil uji](sandbox://workspace/goals/engineering-smart-system-build/ess-go/qa/v0-test-results.json)

## Terbuka (butuh owner, bukan blocker)
- **Batas harian Solar** resmi dari ORS/plant (masih "belum ditetapkan", kandidat P95×1,3 ≈ 286 L hanya bahan konfirmasi) dan **budget sparepart bulanan** (masih "Belum ditetapkan") — masing-masing satu baris di `main.go` bila angkanya ada.
