# ESS Go v4 — Frontend Review (peran Frontend)

Tanggal: 11 Des 2026 23:37 WITA. Implementasi: `main.go` (hanya `const htmlPage`),
sumber HTML: `qa/v4-htmlpage.html`. Binary: `ess-go-v4`.

## Yang dibangun
- Token preview v4 disalin verbatim ke `:root` htmlPage (navy `#070b14`, emas `#c6a15b`,
  oranye `#f97316` hanya aksen live, hijau/amber/merah status, radius 16/12, font Inter +
  JetBrains Mono, `color-scheme: dark`).
- Beranda disusun ulang ke grid 12 kolom preview: hero biaya + grafik area 7 hari (SVG,
  gradien emas, titik akhir oranye), checklist Status hari ini + progress, 4 tile,
  daftar 5 meter + sparkline + tarif/status, antrean Good Issue. Bottom nav 5 modul
  (mobile) + sidebar 248px (desktop ≥900px), item aktif latar emas.
- Semua fungsi v3 dipertahankan tanpa perubahan kontrak API: login, pratinjau + simpan
  utility (validasi duplikat/turun/SUSPECT di server), POC (+ton +warning), Good Issue +
  approve (self-approval diblokir server), laporan harian, count-up angka, stagger kartu,
  `prefers-reduced-motion`, `overflow-x: clip`, `:focus-visible` oranye.
- Kartu "Input cepat" + "Aktivitas terakhir" v3 dihapus (tidak ada di preview v4).

## Kontrak — bukti kepatuhan
- Hanya `const htmlPage` diubah: diff luar-htmlPage `main.go` vs backup v3 identik
  (dicek via Python, `outside-htmlPage identical: True`).
- `go build` OK, `go vet` tanpa temuan baru; `gofmt -l` menandai `main.go` — SUDAH ada di v3
  (backup v3 juga ditandai), bukan regresi.
- HTML mentah: `tanpa shift` = 0, `trial` (case-insensitive) = 0, `<pre` = 0, `Rp0` = 0
  (dicek di uji Playwright, langkah `tanpa shift 0` / `trial 0` / `tanpa JSON pre`).
- Tanpa backtick di JS (template literal dilarang raw string Go) — semua string concat.
- Tanpa dependensi eksternal/CDN: tanpa font web (system stack), tanpa pustaka JS.

## Perhitungan dari data nyata (bukan hardcode)
- Hero = jumlah `cost` reading hari ini; delta vs kemarin; grafik area = total biaya
  per tanggal 7 hari terakhir (hanya tanggal yang ada datanya — hari kosong tidak
  membuat grafik crash). Tile POC/antrean/biaya-per-1000-pcs/meter dihitung live.
- Tag meter: tanpa reading hari ini = `Belum diisi`; pakai >115% rerata 6 hari =
  `Naik X%`; sisanya `Normal`. Sparkline hijau/kuning/abu-abu putus-putus.

## Sloplint (hallmark scripts/sloplint.mjs, tanpa render — puppeteer tidak tersedia)
- Awal: 7 FAIL, 36 REFLEX, 7 WARN. Setelah perbaikan: **1 FAIL, 37 REFLEX, 4 WARN**.
- Diperbaiki: literal warna di luar token → token `--field`, `--red-deep`, `--on-red`
  (`qa/v4-htmlpage.html` `:root`); `.btn:disabled` tiga kanal (opacity + fill + cursor);
  middle-dot di hint login → koma; `letter-spacing` di `.mark` dihapus; dot badge
  dikontraskan (merah `#be123c`, kontras ~5,9:1, sebelumnya 2,69:1); shadow login-card
  dan bottomnav dihapus (F24); `text-wrap: balance` di heading login/kartu.
- Sisa 1 FAIL: `—` (em dash) sebagai placeholder angka kosong di JS (`num()` dan
  hero) — DIIZINKAN TERCATAT: bukan prosa copy, melainkan glif placeholder numerik;
  menggantinya merusak tampilan angka.
- Sisa 37 REFLEX (spacing di luar skala 4px: padding 10/11/13px, gap 11px, dst):
  DIIZINKAN TERCATAT — nilai disalin verbatim dari preview v4 yang disetujui owner;
  mengubahnya = menyimpang dari referensi.
- Sisa 4 WARN: panel glass (`backdrop-filter`) — DIIZINKAN TERCATAT, waiver di stamp
  CSS: brief owner + contoh Code XR V55 secara eksplisit meminta arah glass.

## Data staging
- `qa/seed-v4.py` → `qa/staging-data.json` (tanggal relatif hari berjalan, default
  WITA hari ini): 34 reading (7 hari × 5 meter, Solar tanpa hari ini), POC kemarin
  94.160 + hari ini 96.420, 3 Good Issue PENDING, `next_id` 40. Total terverifikasi:
  hari ini Rp9.386.876, kemarin Rp12.869.196. Seed TIDAK mengubah kode Go.

## Penyimpangan visual dari preview (disengaja — lihat v4-design-review.md)
1. Hero Rp9,39 jt (bukan Rp12,66 jt) + delta −27,1% — aritmetika preview inkonsisten.
2. Biaya/1.000 pcs Rp97 ribu (bukan Rp131 ribu) — turunan hero.
3. Tag LPG `Normal` (bukan `Naik 18%`) — rerata 6 hari 85 kg vs hari ini 86 kg.
4. Checklist `1 dari 3` (bukan `2 dari 3`) — hitungan jujur.
5. Tombol `Isi/Lihat` di baris checklist + `Keluar` di topbar mobile — tidak ada di
   preview, dipertahankan dari v3 demi fungsi (tanpanya mobile tidak bisa logout
   dan checklist tidak bisa dilompati).
6. Tanggal tampil = hari nyata (Jumat, 11 Des 2026), bukan Kamis 10 Des.
