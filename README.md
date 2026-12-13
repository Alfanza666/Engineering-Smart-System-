# ESS — Engineering Smart System

Sistem input harian Departemen Production & Engineering, PT Nippon Indosari Corpindo Tbk (Sari Roti), Plant Banjarmasin.

Live: https://ess.alfanza.my.id

## Stack

- Go (satu binary statis, `main.go`), penyimpanan JSON atomik
- UI tertanam di binary, PWA, tema Terang/Gelap/Otomatis
- Modul live: Beranda, Utility, Sparepart, POC, Kalibrasi, Laporan, Sistem
- CM/PM/WO: HOLD atas keputusan owner

## Isi repo

- `main.go` — seluruh aplikasi
- `changelog.txt` — riwayat versi
- `qa/` — spesifikasi, laporan gerbang mutu, probe uji, audit-fix, redesign
- `SOP.md` — SOP kerja tim

Data operasional live (`ess-data.json`) dan kredensial TIDAK disimpan di repo ini.
