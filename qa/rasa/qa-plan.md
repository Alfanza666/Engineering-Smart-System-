# QA Reality Checker (Hana) — "rasa" Beranda ESS v1.4.1

Tanggal: 13 Des 2026. Live https://ess.alfanza.my.id v1.4.1 (tidak diuji ulang di sini;
staging lokal 127.0.0.1:3333 mati saat QA ini ditulis, jadi probe baru belum dijalankan —
integrator yang menjalankan terhadap staging, lihat §5).
Bukti yang dilihat sendiri: referensi owner `~/workspace/user/files/209977_3_e246.png`,
berdampingan `qa/detail/berdampingan-referensi.png`, `qa/detail/probe-results.json`
(43/43 PASS), `qa/detail/laporan-detail.md`, dan `main.go` (baris dikutip di bawah).

## 1. Verdict: NEEDS WORK

Bukan karena fungsi rusak — probe lama 43/43 dan tidak ada teks terpotong. NEEDS WORK
karena kritik owner 13 Des 10:20 WITA **terbukti di bukti yang sama yang dipakai untuk
menyatakan selesai**, dan probe lama tidak mengukur satu pun dari kritik itu:

| Kritik owner | Terbukti? | Bukti |
|---|---|---|
| Rasa kaku, clone mentah | Ya | Berdampingan: susunan blok disalin dari referensi (sapaan → 4 KPI → biaya+ring → 4 utility → nav tengah), tetapi ruang napas referensi dibuang. Referensi adalah halaman panjang yang lega; v1.4.1 dipadatkan ke tepat 844px (`scrollH=844`, gate probe lama "Beranda ≤844"). Semua kartu sama berat: border 1px sama, radius 10–12 sama, padding 7–10px di luar skala (`main.go:858` ubox padding 7px, `:1047` kpi 7px/6px, `:1076` costcard 10px/12px). Hasilnya grid formulir, bukan dashboard. |
| Sapaan mendominasi | Ya | Sapaan 17px/650 berwarna `--heading` navy jenuh (`main.go:1042`), judul blok 14px, angka utama hanya 15–16px, label 12,5px (probe-results.json). Sapaan adalah teks terbesar DAN satu-satunya yang berwarna aksen; data yang dicari operator justru lebih kecil. Di referensi sapaan memang besar, tetapi angka KPI/utility sama besarnya — hierarkinya seimbang. Perbaikan kemarin (sapaan 20→17) mengecilkan sapaan tanpa menaikkan angka, jadi dominasinya tetap. |
| Ikon asal tempel, stroke tidak konsisten | Ya, dan terukur | Semua ikon line memakai atribut `stroke-width=1.6` di viewBox 24 (`main.go:1767-1804`), tetapi dirender pada 12px (pill/badge, `:1043`,`:1081`), 14px (chev, `:1075`), 16px (chip KPI, `:1051`), 18px (chip lg, `:1052`), 20px (topbar/nav, `:950`,`:1115`), 22px (tombol tengah, `:955`, di-override 1.8). Stroke **efektif** = 1.6 × ukuran/24 = **0,80px sampai 1,47px** (tengah 1,65px) — rasio 2×. Itulah yang mata owner baca sebagai "asal tempel": ikon kecil terlihat pudar/tipis, ikon nav terlihat tebal. Probe lama mengukur `strokeSet` dari computed style elemen SVG (["1.6px","1px"] di probe-results.json) lalu **tidak pernah meng-assert-nya**; laporan-detail.md tetap mengklaim "satu stroke 1.6 semua ikon". Klaim itu salah secara visual. Ikon inline lain bahkan stroke 2 (`main.go:796,1212,1368,1432`). |
| Teks W1.520 L960 mepet tepi | Ya | Kartu utility 4 kolom di 390px: lebar kartu ±82px, padding 7px (`main.go:858`), jadi napas teks maksimum 7px sebelum teks menyentuh border — dan teks detail listrik `W1.520 L960` (`main.go:2250`) menghabiskan hampir seluruh lebar dalam. Probe lama hanya memeriksa `scrollWidth > clientWidth` (terpotong/tidak), bukan jarak ke tepi, jadi "clipped=0" lolos sementara teks tetap mepet. Di 360px lebih sempit lagi. |
| Kontradiksi badge "Anggaran belum diatur" vs ring 81% | Ya, ini cacat kejujuran data | Ring 81% adalah persen **disetujui dari total permintaan** (`main.go:2212` `pct=actual/(actual+pendAmt)`), tetapi satu-satunya penjelasan ada di `aria-label` (`:2233`) dan komentar kode (`:2207-2209`). Yang terlihat mata: badge "Anggaran belum diatur" + ring 81% tanpa label, persis pola referensi di mana ring = persen anggaran ("74% … of Rp 25.000.000 budget", badge "Within Budget"). Pengguna wajar membaca 81% sebagai persen anggaran yang kata badge-nya belum diatur. Label "disetujui" sengaja dikeluarkan dari ring kemarin demi "persis referensi" (laporan-detail.md §2) — meniru bentuk referensi membuang makna yang membuat bentuk itu jujur. |
| Palet belum sistematis | Ya | Token memang ada (`main.go:707-735`), tetapi isinya 11 kategori chip × (latar+tinta) + navy + emas + merah tren murni `#E30613` + success/warning/danger + warna meter. Di satu layar Beranda tampil ±9 latar chip berbeda (util teal, tunggu oranye, stok navy, poc ungu, listrik kuning, air biru, gas oranye-merah, solar hijau, solid navy/emas) — pelangi pastel yang disalin dari referensi tanpa sistem warna brand ESS (biru tua/emas Sari Roti) yang mengikatnya. Referensi terlihat tenang karena satu keluarga teal mendominasi dan pastelnya sekeluarga; di sini tiap kartu berteriak hue sendiri-sendiri dengan bobot sama. |

Akar masalah bersama: **gate lama mengukur ketiadaan cacat teknis (terpotong, overflow,
tinggi ≤844), bukan rasa yang dikritik owner**, dan gate tinggi ≤844 justru memaksa
pemadatan yang membuat rasa kaku. "43/43 PASS" dan "owner tidak puas" bisa sama-sama
benar karena yang diukur bukan yang dirasakan.

## 2. Kriteria lulus per kritik owner (semua di-assert probe-rasa.mjs)

Angka di bawah adalah lantai/rasio, bukan resep desain: tim desain bebas memilih
komposisi (mis. utility 2×2, ring diganti batang, sapaan tanpa warna aksen) asal
kriteria terukur ini lulus di 390px dan 360px, terang dan gelap.

### 2.1 Rasa kaku / clone mentah → sistem, bukan tempelan
- Padding kartu di skala spacing 4/8/12/16/24px (±1), tanpa nilai 6/7/10px acak.
- Radius kartu/chip/tab ≤3 nilai berbeda di Beranda.
- Ukuran font Beranda ≤6 tingkat; famili font ≤2.
- Tinggi Beranda 390px **boleh scroll**: ≤1200px (360px ≤1300px). Gate lama ≤844
  DICABUT sebagai syarat lulus — memaksa muat satu layar adalah penyebab kekakuan.
  Konten terakhir tidak tertutup bottom nav (jarak scroll akhir ≥ tinggi nav).
- Overflow horizontal 0; tidak ada teks terpotong (390 + 360, terang + gelap).

### 2.2 Sapaan mendominasi → hierarki data di atas sapaan
- Sapaan 15–18px, blok sapaan ≤64px.
- **Sapaan ≤ angka utama** (KPI/utility/biaya terkecil). Ini inti kritiknya: bukan
  sapaan harus kecil, melainkan angka tidak boleh kalah dari sapaan.
- Sapaan tidak boleh sekaligus > judul blok +3px DAN berwarna bukan `--ink`.
- Judul blok 14–15px; angka utama 17–21px; rasio angka:label ≥1,35; label/sub ≥12px.

### 2.3 Ikon satu set → stroke efektif konsisten
- Ukuran render ikon fungsional Beranda+topbar+bottom nav ≤4 tingkat.
- **Stroke efektif** (atribut × lebar render/viewBox) semua ikon 1,05–1,55px dan
  rasio maks/min ≤1,4. Konsekuensi jujur: atribut stroke harus diskala per tingkat
  ukuran, atau ukuran ikon diseragamkan — atribut sama di semua ukuran TIDAK lulus.
- Ikon stroke-only (`fill=none`), `stroke-linecap=round` di semua ikon fungsional.
- Ring/sparkline/chart dikecualikan eksplisit sebagai data-viz, bukan ikon.

### 2.4 Napas teks → tidak mepet tepi
- Jarak minimum teks (rect Range teks sebenarnya) ke tepi kartu utility/KPI
  **≥10px di kedua sisi**, 390px dan 360px — termasuk baris detail listrik
  (W/L) apa pun format barunya.
- Padding horizontal kartu blok (biaya, utility) ≥12px.
- Catatan untuk tim: 4 kolom di 360px hampir pasti tidak bisa memenuhi ≥10px
  dengan label ≥12px; 2×2 atau detail dua baris adalah jalan keluar yang sah.

### 2.5 Ring vs anggaran → tidak ada persen tanpa makna terlihat
- Bila badge "Anggaran belum diatur" tampil, maka **salah satu**: ring persen tidak
  tampil, ATAU caption terlihat (bukan aria saja) di kartu yang sama menyatakan
  makna persennya, mis. "81% disetujui dari total permintaan" / "bukan % anggaran".
- Probe memeriksa teks terlihat kartu biaya; `aria-label` saja tidak dihitung lulus.

### 2.6 Palet sistematis → token yang mengikat, bukan pelangi
- Keluarga hue (ember 30°, netral dikecualikan) di Beranda ≤6.
- Latar chip ikon ≤6 warna; tinta ikon chip ≤6 warna.
- Semua warna teks/latar elemen Beranda berasal dari token `:root` (termasuk tema
  gelap); warna literal di luar token = FAIL.
- Kontras teks WCAG AA: ≥4,5 (teks kecil), ≥3 (teks besar), terang dan gelap.

## 3. Prediksi statis atas v1.4.1 (belum hasil run — staging mati)

Dari kode + probe-results.json, probe baru diperkirakan GAGAL pada v1.4.1 di:
sapaan 17 > angka utama 15; rasio angka:label 15/12,5 = 1,20 < 1,35; napas teks
≤7px < 10px; 6 tingkat ukuran ikon; stroke efektif 0,80–1,65px rasio ±2,1;
ring 81% tanpa caption terlihat saat anggaran belum diatur; latar chip ±9 warna;
padding 6/7/10px di luar skala. Integrator wajib membuktikan prediksi ini dengan
run nyata sebelum redesign (baseline) dan sesudahnya (bukti lulus) — prediksi
statis bukan bukti, sesuai role Reality Checker.

## 4. Pemetaan skill/role → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan di QA ini | Bukti |
|---|---|---|---|
| Reality Checker (agency-agents/testing/testing-reality-checker.md) | Default NEEDS WORK; tolak klaim tanpa bukti; cross-check laporan vs artefak | Verdict NEEDS WORK walau probe lama 43/43; klaim "satu stroke 1.6" di laporan-detail.md dinyatakan salah visual dengan hitungan stroke efektif | §1 tabel; probe-results.json `strokeSet` tanpa assert di detail-probe.mjs |
| no-slop-ui (SKILL.md:32-37) | Hierarki tipografi jelas; spacing skala 4/8/12/16/24/32 konsisten; ikon 16–20px monokrom/subtle, tanpa latar dekoratif | Kriteria rasio angka:label, padding di skala, ≤4 tingkat ukuran ikon, chip ≤6 warna | §2.1–2.3, §2.6; assert di probe-rasa.mjs |
| hallmark (SKILL.md Floor 1, 8) | Setiap warna/font lewat token `:root`; jangan metrik karangan | Assert warna non-token = FAIL; ring persen tanpa label terlihat = FAIL (metrik yang maknanya karangan di mata pengguna) | §2.5–2.6; assert token + caption di probe-rasa.mjs |
| Referensi owner 209977_3_e246.png | Pola: sapaan besar diimbangi angka sama besar; ring persen selalu berlabel anggaran; pastel sekeluarga di bawah satu warna dominan; ruang napas lega, halaman boleh panjang | Kriteria sapaan ≤ angka, caption ring wajib, hue ≤6, gate tinggi dilonggarkan ke ≤1200 | §1, §2.1–2.2, §2.5–2.6 |

## 5. Cara integrator menjalankan

```bash
# staging lokal saja, JANGAN produksi; akun QA staging pola probe lama
ESS_BASE=http://127.0.0.1:3333 node qa/rasa/probe-rasa.mjs
# env opsional: ESS_PASS, ESS_NIK_OPERATOR (900001), ESS_NIK_MANAGEMENT (900005)
```

Keluar 1 bila ada FAIL, mencetak daftar GAGAL, menulis `probe-rasa-results.json`
dan screenshot `rasa-beranda-*.png` di `qa/rasa/`. Cakupan: operator + management
390px terang, operator 360px terang + gelap. `node --check probe-rasa.mjs` lolos
saat QA ini ditulis; run terhadap staging belum dilakukan (staging mati).

## 6. Syarat verdict berubah jadi LOLOS

1. Probe-rasa lulus penuh (exit 0) terhadap staging build baru, hasil JSON dilampirkan.
2. Screenshot berdampingan referensi vs build baru 390px dilihat Luna/owner —
   probe mengukur lantai rasa, bukan menggantikan mata owner.
3. Tidak ada regresi probe lama yang masih relevan (terpotong, overflow, tab,
   popover) kecuali gate tinggi ≤844 yang dicabut di §2.1.
