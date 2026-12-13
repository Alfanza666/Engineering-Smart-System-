# ESS Go v4 — Design Review (peran UI/Design)

Tanggal: 11 Des 2026 23:30 WITA. Referensi: `qa/preview-v4.html` + `qa/preview-v4-390.png` + `qa/preview-v4-desktop.png`.
Konsep: dashboard gelap navy glassmorphism Code XR V55 — BUKAN tiruan gambar D, bahasa desain
diturunkan dari tujuan produk (mesin uang + keputusan harian operator): biaya hari ini besar di atas,
grafik tren, status input, meter, antrean persetujuan.

## Pemetaan contoh → pola → keputusan → bukti
| Contoh (preview v4) | Pola spesifik | Keputusan di main.go (htmlPage) | Bukti |
|---|---|---|---|
| `:root` preview baris token `--bg:#070b14 --gold:#c6a15b --orange:#f97316` | Semua warna lewat token, tanpa literal di luar blok token | Token disalin verbatim ke `:root` htmlPage baru; seluruh CSS memakai `var(--…)` | `qa/v4-htmlpage.html` blok `:root`; grep literal `#` di luar token = 0 (dicek QA) |
| Hero preview: label kecil + angka `Rp12,66 juta` + delta hijau + grafik area emas + titik oranye terakhir | Hero = satu angka biaya + tren 7 hari | Hero dipertahankan; angka + delta + grafik DIHITUNG dari `DATA.utility` (bukan hardcode); grafik area SVG gradien emas, titik akhir oranye | `renderBeranda()` + `areaChart()` di htmlPage; screenshot berdampingan |
| Checklist preview: Utility/POC/Sparepart + pill + progress 67% | Status input hari ini dalam 1 kartu | Kartu dipertahankan; isi dihitung live (meter tercatat, POC hari ini, antrean PENDING); progress = jumlah selesai / 3 | `renderBeranda()` checklist; uji Playwright v4 |
| Tiles preview: POC 96.420 / antrean 3 / Rp131 ribu / 4 dari 5 | 4 tile ringkas, 2 kolom mobile, 4 kolom desktop | Tile dipertahankan; semua nilai + delta dihitung dari data nyata | id `tiles` di htmlPage |
| Daftar 5 meter + sparkline + tarif/status | Satu baris per meter: nama+tag, sparkline, biaya+pakai | Dipertahankan; tag dihitung: tanpa reading hari ini = `Belum diisi`, pakai >115% rerata 6 hari = `Naik X%`, sisanya `Normal`; sparkline hijau/kuning/abu-abu putus-putus | `meterTag()` + `sparkline()` di htmlPage |
| Antrean Good Issue 3 item + badge `3` di nav Sparepart | Antrean = keputusan menunggu | Kartu antrean dirender dari `DATA.issues` PENDING (nama, qty, alasan/line, jumlah, Store 4000); badge nav = jumlah PENDING | `renderBeranda()` queue; `buildNav()` |
| Bottom nav 5 modul mobile / sidebar 248px desktop, aktif = emas | Navigasi ganda responsif | Dipertahankan persis: bottom nav fixed mobile, sidebar sticky desktop ≥900px, item aktif latar emas | CSS `.bottomnav` / `.side`; screenshot 390 + desktop |
| Oranye `#f97316` hanya di titik live / dot Live / aksen | Oranye = sinyal live saja | Oranye dipakai hanya: dot Live, titik akhir grafik, badge antrean; tombol utama tetap emas, bukan oranye | grep `var(--orange)` di htmlPage |

## Penyimpangan dari preview — disengaja, dengan alasan (bukan kesalahan)
1. **Hero Rp9,39 jt, bukan Rp12,66 jt.** Jumlah biaya 4 meter terisi hari ini dari preview
   sendiri: PDAM 142 m³ × Rp20.000 = Rp2,84 jt + LPG 86 kg × Rp19.279 = Rp1,66 jt +
   WBP 1.240 kWh × Rp1.553,67 = Rp1,93 jt + LWBP 2.860 kWh × Rp1.035,78 = Rp2,96 jt
   = **Rp9,39 jt**. Hero preview Rp12,66 jt selisih Rp3,27 jt — persis estimasi Solar
   (±211 liter × Rp15.500) yang di preview yang sama ditandai "Belum diisi". Jadi preview
   memasukkan Solar ke hero sambil menandainya belum diisi: kontradiksi internal.
   Keputusan: hero dihitung dari data nyata. Hardcode Rp12,66 jt = data palsu, dilarang
   gerbang bukti. Begitu Solar diisi (uji Playwright: Solar 210 liter), total jadi
   Rp12,64 jt — membuktikan hero preview sebenarnya total *setelah* Solar terisi.
   Delta hero ikut berubah: turun 27,1% dari kemarin Rp12,87 jt (bukan 4,2% dari Rp13,22 jt).
2. **Biaya per 1.000 pcs Rp97 ribu, bukan Rp131 ribu.** Turunan hero: 9.386.876 / 96,42 =
   Rp97.354. Konsisten dengan angka 1.
3. **Tile POC "Naik 2,4%" dipertahankan** (96.420 vs kemarin 94.160 = +2,40% — cocok).
4. **Tag LPG "Normal", bukan "Naik 18%".** Rerata 6 hari LPG = 85 kg; hari ini 86 kg (+1%).
   "Naik 18%" preview tidak bisa diturunkan dari datanya sendiri.
5. **Checklist "1 dari 3 input selesai" (33%), bukan "2 dari 3" (67%).** Preview menandai
   Utility belum lengkap + Sparepart menunggu, tapi menulis 2 dari 3 selesai — tidak
   konsisten. Hitungan jujur: hanya POC selesai.
6. **Tanggal tampil = tanggal nyata hari ini (Jumat, 11 Des 2026), bukan Kamis 10 Des.**
   Seed memakai tanggal relatif terhadap hari berjalan agar Beranda tidak kosong.
7. **Kartu "Input cepat" + "Aktivitas terakhir" v3 DIHAPUS.** Tidak ada di preview v4;
   navigasi sudah dicakup bottom nav/sidebar. Beranda = hero + checklist + tile + meter + antrean.

## Pemetaan skill → aturan → keputusan → bukti
| Skill | Aturan spesifik | Keputusan | Bukti |
|---|---|---|---|
| hallmark v2.0.0 | Floor 1: semua warna/font lewat token `:root` | Token preview disalin verbatim; tanpa literal warna/font di luar blok token | `qa/v4-htmlpage.html` `:root`; sloplint di QA |
| hallmark v2.0.0 | Floor 4: `overflow-x: clip` di html+body, bukan hidden/100vw | `html,body{overflow-x:clip}` dipertahankan dari preview | CSS htmlPage |
| hallmark v2.0.0 | Floor 6: `:focus-visible` di semua elemen interaktif | Outline oranye 2px, offset 2px | CSS htmlPage |
| hallmark v2.0.0 | Floor 7: `prefers-reduced-motion` + konten terlihat tanpa script | Animasi kartu dimatikan bila reduce; konten server-rendered? — TIDAK: login gating JS tetap; dicatat sebagai batasan | CSS + reality-check |
| hallmark v2.0.0 | Floor 9: tanpa eyebrow / label kapital terlacak | Label kartu kalimat biasa, ukuran 12px, tanpa tracking | CSS `.label`/`.card h2` |
| hallmark v2.0.0 | Floor 15: baris pertama CSS = stamp Hallmark, lalu critique, lalu waiver | Stamp + critique + waiver disalin dari preview | baris 1 CSS htmlPage |
| no-slop-ui v0.8.0 | Larang glassmorphism / panel melayang | DILANGGAR DENGAN WAIVER TERCATAT: brief owner + preview v4 secara eksplisit meminta arah glass Code XR; aturan no-slop lain (spacing 4/8/12/16, radius terkendali, tanpa hero marketing) tetap dipakai | Waiver di stamp CSS (disalin dari preview) + bagian ini |
| no-slop-ui v0.8.0 | Larang pill button di mana-mana; radius maks 6–10px | Tombol utama radius 8px (bukan pill); pill hanya untuk status/tag kecil 999px seperti preview | CSS `.btn` / `.pill` |
| no-slop-ui v0.8.0 | Larang gradien latar dekoratif | Gradien hanya di isi grafik area (data-viz, bukan dekorasi) + radial glow latar body dari preview | CSS `body::before`, `areaChart()` |
| web-design-engineer | Verifikasi fakta sebelum mendesain; satu piksel disengaja | Semua angka seed diverifikasi dari preview + tarif meter di main.go sebelum ditulis | `qa/seed-v4.py` + perhitungan di atas |
| bahasa-indonesia | Prosa Indonesia lugas, istilah teknis Inggris seperlunya | Semua label/copy Indonesia; "Good Issue", "POC", "Live" dipertahankan sebagai istilah produk | htmlPage |
| impeccable v4.13.1 | Mode Operate: scanability + konsistensi di atas ekspresi | Hierarki: hero angka → checklist → tile → meter → antrean; tanpa ornamen tambahan | Screenshot berdampingan |

## Kritik Qwen-4-Max (second_brain.py, 11 Des 23:29 WITA) — ditanggapi
- "Glassmorphism butuh layering, htmlPage hanya body kosong" — DITOLAK: htmlPage adalah
  dokumen HTML lengkap yang disajikan apa adanya, medium yang SAMA dengan preview-v4.html
  (file HTML statis); `body::before` radial glow preview ikut disalin. Bukan "body kosong".
- "Preview pakai clip-path polygon, htmlPage tidak punya" — HALUSINASI, DITOLAK: grep
  `clip-path` di preview-v4.html = 0.
- "Rp12,66 jt adalah forecast, menampilkan Rp9,39 jt menyatakan target gagal" — DITOLAK:
  tidak ada sumber (preview/tugas) yang menyebut forecast; memberi label forecast pada angka
  yang tidak ada di data = fabrikasi. Yang dilakukan: hero jujur + checklist menamai Solar
  belum diisi tepat di sebelah hero, sehingga penurunan 27,1% langsung terpahami.
- "Seed tanggal relatif tanpa sinkronisasi timezone; JSON tanpa validasi" — DITERIMA SEBAGIAN:
  tanggal seed dihitung dari tanggal WITA hari deploy/uji (Playwright pakai
  `timezoneId:'Asia/Makassar'`); grafik hanya memplot tanggal yang ada datanya (tanpa
  crash bila ada hari kosong); validasi JSON dilakukan saat seed dibuat (script mencetak
  total) + health check eksternal setelah deploy. Validasi skema di Go di luar scope
  (kontrak: hanya htmlPage boleh diubah).
- Kritik terpotong di 1500 token (finish_reason=length); poin 1–3 di atas sudah cukup
  untuk keputusan. Tidak ada panggilan ulang — keputusan inti (hero jujur) tidak berubah.
