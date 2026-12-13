# Gerbang 5 — Audit Aksesibilitas + Core Web Vitals ESS v1.7.0 (independen)

**Verdict: TIDAK LULUS.**

Tiga kegagalan terukur, bukan selera: (1) kontras teks tema gelap
**2,36:1** (syarat ≥4,5) dan indikator fokus gelap **2,59:1**
(syarat ≥3); (2) teks 200% membuat overflow 7–15px dan label nav
bawah bertumpuk/terpotong; (3) CWV mobile lab: LCP login
**4,65 detik** (buruk, >4) dan CLS Beranda sesudah login tersimpan
**0,577** (buruk, >0,25). Di luar itu fondasinya kuat: terang
lolos semua pasangan, target sentuh terkecil 43×44px, 0 field tanpa
label, 0 kontrol tanpa nama, keyboard + combo + Escape bekerja,
320px overflow 0 di 17 rute × 2 tema, status tidak pernah warna saja.

Auditor: role `testing-accessibility-auditor` (agency-agents).
Tidak mengedit `main.go`; tidak menyentuh live.

## 1. Metode dan lingkup

- Staging lokal sendiri: binary existing `ess-go-fase4`
  (md5 `b8ae9f8ff9113c45690f2ce0af8e1ad1`, health
  `{"app":"ess-go","status":"ok","version":"v1.7.0"}`) di
  `127.0.0.1:3371`, data QA terpisah di tmp (pengguna
  administrator/operator/sparepart/manajemen, utility 4 hari,
  material stok 0/menipis/normal, kalibrasi terlambat bulan lalu,
  pemakaian menunggu + disetujui). Pola seed mengikuti
  `fase4-probe.mjs`.
- Alat: Playwright-core 1.65.2 + Chromium headless
  (ms-playwright chromium-1255), probe sendiri
  `qa/audit-fix/gerbang5-probe.mjs`, hasil mentah
  `qa/audit-fix/gerbang5-a11y-results.json`. Kontras dihitung dari
  warna **ter-render** (computed style + latar efektif hasil
  komposit alpha leluhur + opasitas rantai), bukan token CSS.
- Lingkup: login + 16 rute, tema terang dan gelap, lebar
  390 (audit utama), 320 (reflow), zoom teks 200% dan zoom browser
  200%; keyboard Tab nyata; error form dipicu nyata (login salah,
  simpan utility kosong, POC −5); CWV 3 run per skenario.
- Jujur soal alat yang **tidak** dipakai: axe-core/pa11y/Lighthouse
  tidak terpasang di lingkungan ini dan tidak diunduh; audit
  otomatis diganti probe DOM sendiri + pemeriksaan manual keyboard.
  Screen reader nyata (NVDA/VoiceOver) dan forced-colors mode
  **tidak terverifikasi**. INP lapangan tidak terukur (butuh data
  pengguna nyata/CrUX p75); yang dilaporkan proxy lab Event Timing.

## 2. Kontras pasangan ter-render (WCAG 1.4.3 / 1.4.11)

762 simpul teks terlihat per tema, 50 pasangan unik
(fg×bg×ukuran×bobot) per tema, 0 pasangan tak tentu (gradien).
Tidak ada teks "besar" (≥24px, atau ≥18,66px tebal) di permukaan
yang diukur, jadi ambang 3:1 teks besar tidak terpakai; semua teks
dinilai ≥4,5. Placeholder ikut diukur. Kontrol nonaktif dikecualikan
sesuai WCAG.

| Tema | Pasangan | Gagal <4,5 | Terendah | Placeholder terendah |
|---|---|---|---|---|
| Terang | 50 | **0** | 4,88 | 5,71 |
| Gelap | 50 | **1** | **2,36** | 6,88 |
| Login terang | 4 | 0 | 5,98 | — |

Pasangan terendah terang (semua lolos): tren naik `#E30613` di
`#FFFFFF` 12px/600 = **4,88**; segmen/badge `#52657C` di `#E8EEF7`
= 5,13; teks sekunder `#52657C` di `#F2F5FA` = 5,47; meta
`#52657C` di `#FFFFFF` = 5,98; tombol Masuk putih di `#00268C`
= 12,68; judul/label `#14213D` di putih = 15,97.

Pasangan terendah gelap: **"Lihat detail" `button.link`
`#2B4BC4` di kartu `#131C2E`, 13px/600 = 2,36 — GAGAL 1.4.3
(Serious)**; berikutnya tren naik `#FF7A72` di `#131C2E` = 6,71;
putih di `#2B4BC4` = 7,23; `#A9B8CC` di `#1B2740` = 7,38; meta
`#A9B8CC` di `#131C2E` = 8,45. Jadi gelap hanya punya satu
pasangan teks gagal, tapi itu tautan tindakan nyata di Beranda.

Akarnya satu token: `--primary:#2B4BC4` tema gelap
(`main.go:1435`) dipakai sebagai warna teks `.costfoot .link`
(`main.go:1792`) dan sebagai outline fokus
`:focus-visible{outline:2px solid var(--primary)}`
(`main.go:1493`). Akibat ikutannya terukur: batas/isi tombol
segmen aktif gelap `#2B4BC4` terhadap latar halaman `#0B1220`
= **2,59 < 3** (1.4.11, batas komponen + indikator fokus);
terang setara 11,6. Perbaikan arah: token teks/tautan dan fokus
gelap yang lebih terang (mis. keluarga `#8FA8F0`-an yang mencapai
≥4,5 di `#131C2E` dan ≥3 di `#0B1220`), tanpa mengubah isi tombol
primer yang sudah 7,23 untuk teks putihnya. Angka pastinya pilihan
desainer; syaratnya dua rasio di atas.

## 3. Target sentuh, nama aksesibel, label form (2.5.8, 4.1.2, 3.3.2)

294 target interaktif terlihat terukur per tema (16 rute):

- Di bawah 24×24px (ambang AA 2.5.8): **0**.
- Terkecil: tombol segmen **"Hari ini" 43×44px** di Beranda —
  lolos AA, 1px di bawah heuristik 44×44. Berikutnya semua
  ≥44×44 (ikon topbar tepat 44×44, nav bawah 63px tinggi,
  baris antrean 64–105px, tautan `.link` min-height 44px).
- Di bawah 44 di salah satu sisi: tepat **1** dari 294.

Nama dan label: **0** kontrol tanpa nama aksesibel (nama dari
aria-label/label terkait/teks; ikon topbar bernama "Semua modul",
"Pencarian", "Perlu perhatian, 9 item", "Buka profil pengguna",
"Lihat kata sandi"); **40/40 field** berlabel `<label for>` atau
pembungkus, 0 placeholder-saja sebagai label. Login benar:
NIK `autocomplete=username inputmode=numeric`, kata sandi
`autocomplete=current-password`. Gambar terlihat ber-`alt`
(logo `alt="ESS"`). `lang="id"`, judul dokumen per rute
("Beranda — ESS" dst), satu `<main>`, H1 per rute, 0 tabindex
positif, `aria-current` tepat satu per permukaan nav
(bottom/sidebar/subnav; hitungan mentah lebih besar karena layar
tersembunyi ikut di DOM — terkonfirmasi di `main.go:2143` dst).
Tidak ada skip-link; urutan Tab menunjukkan nav bawah berada
sesudah konten dan hanya 4 kontrol topbar mendahului isi, jadi
ini rekomendasi, bukan kegagalan.

## 4. Keyboard dan fokus (2.1.1, 2.4.3, 2.4.7, 2.4.11)

- Login: Tab berurutan NIK → kata sandi → Lihat kata sandi →
  Masuk → Lupa kata sandi, tanpa bottom nav yang bisa difokus;
  outline `solid 2px` di semua perhentian.
- Beranda: 29 perhentian Tab tercatat (topbar → antrean → KPI →
  Lihat detail → segmen periode → tile utility → nav bawah →
  kembali ke topbar), **semua** ber-outline solid 2px terlihat,
  tidak ada jebakan keyboard, tidak ada fokus yang tertutup
  header/nav lengket. Warna outline terang lolos (11,6), gelap
  gagal 1.4.11 (2,59, lihat §2).
- Sheet Input cepat: Enter membuka dialog berlabel
  "Input cepat" (`aria-haspopup=dialog`), Escape menutup, fokus
  kembali ke `#quickBtn`. Kekurangan: `aria-expanded` tetap
  `false` saat terbuka dan fokus **tidak dipindah masuk** ke
  dialog (tetap di pemicu) — pengguna keyboard harus Tab menembus
  halaman untuk mencapai isi sheet (Moderate, 2.4.3/4.1.2).
- Panel lonceng: Enter membuka, Escape menutup, fokus kembali ke
  `#bellBtn`. Kekurangan: pemicu **tanpa** `aria-expanded` dan
  `aria-haspopup` sama sekali (Moderate, 4.1.2).
- Combo material (Pemakaian): `role=combobox`,
  `aria-expanded=true`, `aria-controls=matList`, listbox/option;
  ArrowDown mengisi `aria-activedescendant=matList-opt0`, Enter
  memilih "GK230077 — O-RING VITON" dan memunculkan peringatan
  stok. Lolos pola APG combobox.
- `prefers-reduced-motion: reduce`: transisi dan animasi maksimum
  terukur **0 detik** di Beranda. Lolos.

## 5. Error terhubung dan status bukan warna saja (3.3.1, 4.1.3, 1.4.1)

Error dipicu nyata, bukan dibaca dari kode:

| Skenario | Pesan | Terhubung ke field? | Fokus |
|---|---|---|---|
| Login salah | "NIK atau kata sandi salah…" `role=alert`, terlihat | **Tidak**: tanpa `aria-invalid`, tanpa `aria-describedby` | Tetap BODY |
| Simpan utility kosong | "Isi minimal satu meter dulu." `role=status` | Sebagian: field punya `aria-describedby` ke petunjuk hitung (`ucalc_*`), tanpa `aria-invalid` | Tetap tombol Simpan |
| POC −5 | "Hasil produksi harus bilangan bulat lebih dari 0 pcs." `role=status` | **Ya**: `aria-invalid=true` + `aria-describedby=pcsHint` | Di field terkait |

Pola POC adalah contoh benar yang sudah ada di produk; login dan
utility belum mengikuti pola yang sama (Moderate, 3.3.1 — pesan
tetap terumumkan lewat live region, jadi bukan penghalang total).

Status tidak pernah warna saja (1.4.1 lolos): chip selalu berteks
"Terlambat", "Menunggu", "Stok habis", "Stok menipis",
"Menunggu persetujuan", "Disetujui", "Terlambat 13 hari",
"Jatuh tempo 31 Des 2026"; tren selalu kata arah + basis
("Naik 8,4% vs kemarin (12 Des)", "Sama 0,0% vs kemarin");
peringatan stok 0 berupa kotak teks berjudul "Stok habis —
tersedia 0 pcs" plus jalan keluar, bukan sekadar merah.

## 6. Reflow 320px dan zoom 200% (1.4.10, 1.4.4)

- **320px: lolos penuh.** Overflow horizontal **0px** di
  16 rute + 404, terang dan gelap (34 kombinasi). Screenshot
  320 Beranda/Input Utility/Pemakaian dua tema utuh, label nav
  "Input" tidak terpotong.
- **Zoom browser 200%** (CDP `setPageScaleFactor=2`, viewport
  390): `visualViewport.scale=2`, overflow dokumen 0; konten
  membesar dan bisa digeser visual — perilaku zoom yang benar.
- **Teks root 200%** (`font-size:200%` di 390px, setara resize
  teks 1.4.4): **gagal di 2 dari 8 rute** — Beranda overflow
  **7px**, Input Utility overflow **15px**; 6 rute lain 0.
  Screenshot Input Utility menunjukkan akibat nyatanya: tombol
  "Simpan pembacaan" terpotong tepi kanan dan label nav bawah
  bertumpuk ("Beranda/Monitoring/Input/Laporan/Lainnya" saling
  menimpa). Ini kegagalan 1.4.4 (Serious untuk pengguna
  pembesaran teks), bukan sekadar angka.
- Viewport 195px (= 390 pada zoom 200%, di luar syarat AA yang
  berhenti di 320 CSS px) dicatat sebagai informasi: overflow
  Beranda 28px, Input Utility 60px, Pemakaian/Laporan 0.
- Viewport meta bersih: `width=device-width,initial-scale=1,
  viewport-fit=cover`, tanpa `maximum-scale`/`user-scalable=no`.

## 7. Core Web Vitals mobile terukur (lab)

Kondisi dinyatakan apa adanya: Chromium headless, viewport
390×844 `isMobile`+sentuh, CPU throttling 4× dan jaringan
Slow 4G emulasi CDP (latency 150ms, unduh 1,6 Mbps, unggah
750 Kbps) — mendekati preset mobile Lighthouse. Splash dimatikan
(`ess-splash=1`) agar yang terukur konten, bukan poster splash.
Server staging lokal, jadi TTFB bukan TTFB internet. 3 run per
skenario, median dilaporkan. Ambang "baik": LCP ≤2,5 dtk,
INP ≤200ms, CLS ≤0,1.

| Skenario | LCP (3 run) | CLS | FCP | Putusan |
|---|---|---|---|---|
| Login (belum masuk) | 4652 / 4660 / 4644 ms → median **4,65 dtk** | **0** | ±0,78 dtk | LCP **buruk** (>4), CLS baik |
| Beranda (reload, sesi tersimpan) | 936 / 840 / 848 ms → median **0,85 dtk** | **0,577** (3/3 run sama) | 0,12–0,20 dtk | LCP baik, CLS **buruk** (>0,25) |

- **Penyebab LCP login terukur**: elemen LCP adalah
  `IMG.logo-login.png` **306KB** (durasi unduh ±3,99 dtk pada
  Slow 4G), bersaing dengan `logo-horizontal.png` 163KB yang ikut
  diunduh di halaman login, 3 font variabel 72+22+40KB, dan HTML
  287KB transfer. Total sumber daya terdaftar ±900KB sebelum
  login. Arah perbaikan: logo login jauh lebih kecil (WebP/SVG/
  ukuran tampil), jangan unduh logo horizontal sebelum masuk,
  `fetchpriority=high` untuk logo bila tetap gambar.
- **Penyebab CLS Beranda terukur**: satu layout shift 0,577 pada
  ±0,83–0,90 dtk; sumbernya `DIV.grid` (390×470 di y=178)
  menghilang dan tautan bergeser — halaman pertama menggambar
  kerangka login, lalu JS memulihkan sesi dan menggantinya dengan
  Beranda. Terjadi di setiap reload/buka dingin dengan sesi
  tersimpan. Arah perbaikan: putuskan keadaan login sebelum
  paint pertama (skrip inline kecil membaca token, menyembunyikan
  kerangka login sejak awal) atau cadangkan ruang yang sama.
  Catatan jujur: run Beranda sebagian terlayani cache
  (TTFB 3–5ms), jadi LCP 0,85 dtk adalah kondisi kunjungan
  berulang; CLS-nya tetap nyata di kondisi itu.
- **INP: tidak terukur sebagai INP.** INP adalah metrik lapangan
  p75 pengguna nyata; tidak ada data CrUX/RUM untuk ESS di audit
  ini. Proxy lab (Event Timing, skenario ketuk ganti periode →
  buka lonceng → Escape → pindah Monitoring, CPU 4×): event
  terlama **56ms** (klik), longtask 66ms dan 104ms, CLS tidak
  bertambah selama interaksi. Itu sinyal interaksi ringan, bukan
  bukti INP ≤200ms di lapangan. Run pertama skenario yang sama
  mencatat event terlama 192ms (input delay 92ms) — variasi lab
  dicatat, tidak dirata-rata diam-diam.

## Verdict dan prioritas perbaikan

**TIDAK LULUS Gerbang 5 (aksesibilitas + CWV).** Perbaikan
minimum untuk lulus ulang, urut dampak:

1. **Kontras gelap** (1.4.3 + 1.4.11): "Lihat detail" 2,36 → ≥4,5;
   outline fokus/batas segmen aktif gelap 2,59 → ≥3. Satu token
   teks/fokus gelap menyelesaikan keduanya.
2. **CLS Beranda 0,577 → ≤0,1**: jangan gambar kerangka login
   sebelum sesi dipulihkan.
3. **LCP login 4,65 dtk → ≤2,5 dtk**: kecilkan/tunda logo
   (306KB + 163KB) dan beban pra-login.
4. **Teks 200%**: overflow Beranda 7px dan Input Utility 15px
   → 0, label nav bawah tidak bertumpuk (1.4.4).
5. Moderate: `aria-expanded` sheet yang jujur + fokus masuk
   dialog; `aria-expanded/haspopup` lonceng; error login/utility
   mengikuti pola POC (`aria-invalid` + `aria-describedby` +
   fokus ke field pertama salah). Target "Hari ini" 43→44px
   sekalian.

Yang sudah lolos dan jangan regresi: terang 50/50 pasangan,
320px 34/34 kombinasi overflow 0, target <24px nol, label 40/40,
nama 294/294, combo APG, Escape + fokus kembali, reduced-motion
0 detik, status berteks, placeholder ≥5,71 dua tema.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role | Aturan spesifik | Keputusan audit | Bukti |
|---|---|---|---|
| agency-agents `testing-accessibility-auditor` | Default menemukan penghalang; audit otomatis saja tidak cukup; kriteria WCAG disebut per nomor; verdict jujur, bukan teater kepatuhan | Probe DOM + keyboard nyata + error dipicu nyata; temuan diberi nomor kriteria dan severity; verdict TIDAK LULUS meski mayoritas lolos | Laporan ini §2–§7; `gerbang5-a11y-results.json` |
| `accessibility-engineering` | WCAG 2.2 AA; kontras 4,5 teks / 3 teks besar / 3 komponen UI; zoom 200%; target 2.5.8 ≥24px (44 = AAA); audit keyboard manual wajib | Kontras dihitung dari pasangan ter-render dua tema; 43×44 dinilai lolos AA, bukan digagalkan demi heuristik 44; zoom diuji tiga cara | §2 tabel rasio, §3 target, §6 zoom; screenshot `gerbang5-a11y-390-zoom-*` |
| `better-accessibility` | Nama aksesibel berisi label terlihat; error: `aria-invalid` + `aria-describedby` + fokus field pertama; dialog: fokus masuk + kembali ke pemicu; status berisyarat kedua (1.4.1); reflow 320 (1.4.10), resize teks 200% (1.4.4) | POC dinilai contoh benar, login/utility/sheet/lonceng dinilai menyimpang dari pola yang sama; status chip/tren dinilai lolos karena berteks | §4–§6; screenshot login-error, poc-error, utility-error, sparepart-pakai-stok0 |
| `core-web-vitals` | Ukur dulu dengan kondisi dinyatakan; ambang LCP ≤2,5 / INP ≤200 / CLS ≤0,1 di p75; jangan klaim metrik tanpa bukti runtime | Lab throttling dinyatakan lengkap; INP dinyatakan **tidak terukur** dan hanya proxy Event Timing dilaporkan; penyebab LCP/CLS ditunjuk dari resource + shift sources, bukan tebakan | §7 tabel 3 run + median; `cwv` di JSON hasil |

## Daftar bukti

- Probe: `qa/audit-fix/gerbang5-probe.mjs`; hasil mentah:
  `qa/audit-fix/gerbang5-a11y-results.json`.
- Screenshot `qa/audit-fix/gerbang5-a11y-*.png` (19 berkas):
  390-beranda-terang, 390-beranda-gelap, 390-login-fokus-keyboard,
  390-login-error, 390-beranda-fokus-keyboard,
  390-sparepart-pakai-stok0, 390-utility-error, 390-poc-error,
  320-beranda/utility-input/sparepart-pakai × terang/gelap,
  390-zoom-teks200-beranda-terang,
  390-zoom-teks200-utility-input-terang,
  390-zoom-browser200-beranda-terang,
  195-setara-zoom200-beranda-terang/gelap.
  Screenshot dilihat auditor: beranda gelap, 320 terang, zoom
  teks 200% utility (nav bertumpuk terlihat), login error.
- Tidak terverifikasi: screen reader nyata, forced-colors,
  axe/pa11y/Lighthouse (tidak terpasang), INP lapangan, live
  (audit staging lokal sesuai tugas; binary sama md5 dengan yang
  dilaporkan ter-deploy v1.7.0 di laporan Fase 4).
