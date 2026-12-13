# Audit AI Slop ESS v1.1.0 — QA Reality Checker (Hana)

**Verdict: NEEDS WORK. Rating jujur: D+ (mobile), F (desktop layar berbaris).**
Owner benar: slop-nya banyak, dan sebagian bukan soal selera — ada layar desktop
yang rusak layout-nya, tombol mati, dan overlay yang tidak menutup. Audit ini
menemukan **80 temuan** (11 Kritis/Tinggi di §2, sisanya per layar di §4).
Kalau laporan ini terasa "kejam", itu karena gate sebelumnya terlalu lunak.

- Tanggal: 12 Des 2026 malam WITA. Peran: agency-agents Reality Checker
  (`testing/testing-reality-checker.md` — default "NEEDS WORK", "never certify
  production ready without complete screenshot evidence", "zero issues found"
  adalah red flag, automatic-fail: broken journey, inkonsistensi antar-perangkat,
  elemen interaktif mati).
- Objek: `main.go` v1.1.0 (logo/PWA, live ess.alfanza.my.id) — **tidak diubah,
  tidak di-deploy**. md5 main.go saat audit: `1a59723f98377ee4f200a54d877ad1c9`.
- Staging: binary `ess-go-logo-pwa` (dibangun 8 detik setelah main.go terakhir
  diubah; `go` tidak tersedia di VM ini jadi tidak build ulang) di
  `127.0.0.1:3332`, data salinan `/tmp/ess-staging-logo/ess-data.json` →
  `/tmp/ess-slop-audit/ess-data.json`. Health: `{"version":"v1.1.0"}`.
- Cakupan: 6 role (Operator, SPV, Shift Leader, Admin Sparepart, Management,
  Administrator) × Beranda 390px; semua 10 layar (beranda, utility, poc,
  sparepart, laporan, kalibrasi, pengguna, import, pengaturan, audit) 390px;
  sheet Quick/More, profil, notifikasi, pencarian; desktop 1440×900 operator/
  administrator/management/SPV; splash, login, login-error, wajib ganti sandi,
  nama panjang, 360px, dark-mode. **43 layar terprobe terukur, 91 file screenshot**
  di `qa/slop-audit/before-qa/`, angka mentah `qa/slop-audit/metrics.json` +
  `metrics2.json`, skrip `audit-probe.mjs` + `audit-probe2.mjs` (bisa diulang).
- Batasan jujur: data staging salinan itu kurus (3 material, 8 reading, 0 POC,
  0 Good Issue) sehingga empty state lebih dominan daripada live yang datanya
  lebih kaya. Itu bukan alasan membatalkan temuan: empty state adalah keadaan
  nyata hari pertama operator, dan justru di situlah slop paling terlihat.
  Temuan layout desktop, tipografi, copy, dan dead tap tidak tergantung data.

## 1. Checklist aturan yang dipakai (dikutip, bukan disebut)

| Sumber | Aturan spesifik |
|---|---|
| Hallmark Floor 1 | Setiap warna/font lewat token `:root`; tidak ada literal warna/`font-family` di luar blok token |
| Hallmark Floor 2 | Jangan `transition: all`; jangan animasikan width/height/top/left |
| Hallmark Floor 4 | `overflow-x: clip` html+body; jangan `hidden`, jangan `100vw` |
| Hallmark Floor 6 | Setiap elemen interaktif punya `:focus-visible` yang muncul seketika |
| Hallmark Floor 7 | Setiap animasi punya fallback `prefers-reduced-motion` |
| Hallmark Floor 8 | Jangan metrik/logo/angka karangan |
| Hallmark Floor 9 | Jangan eyebrow; jangan label tracked-capitals/small-caps — label = font tubuh, lebih kecil, sentence/lower case, tanpa tracking |
| Hallmark Floor 10 | Jangan meta string titik-tengah, panah menempel teks, titik status dekoratif |
| Hallmark Floor 11 | Jangan gradien ungu-biru, kartu-di-dalam-kartu, emoji sebagai ikon |
| Hallmark F15 | Satu gaya tombol primer, satu lebar kontainer, satu radius per level nesting |
| Hallmark §6 | Body ≥16px; label jangan mono kecuali mono adalah materialnya; 8 state tiap kontrol |
| no-slop-ui Standard | Kartu radius 8–12px, border 1px, shadow maks `0 2px 8px rgba(0,0,0,.08)`; tombol solid radius 6–10, tanpa pill/gradien; body 14–16px satu sans; spacing skala 4/8/12/16/24/32 konsisten; transisi 100–200ms opacity/warna; ikon 16–20px monokrom tanpa latar dekoratif; sidebar 240–260px solid border-right 1px |
| no-slop-ui Hard Rules | Tanpa glassmorphism, gradien dekoratif, radius 20px+ di mana-mana, eyebrow, hero di dashboard internal, copy dekoratif, metric-card grid sebagai default, chart palsu pengisi ruang, transform hover, status dot `::before`, badge nav tanpa data nyata, pill di mana-mana, shadow dramatis 24px+ blur, alignment campur |
| impeccable Operate | Keterpindaian, konsistensi, harapan native, konteks pakai nyata mengalahkan ekspresi; brand hidup di detail presisi |
| impeccable craft-floor | Kontras body/placeholder ≥4.5:1, teks besar ≥3:1; spacing terbaca dari computed value; satu momen gerak terarah, bukan efek tersebar/entrance identik tiap seksi; state hover/disabled/loading/error/empty + fokus keyboard; copy = bahasa produk, kontrol menamai aksinya |
| impeccable Refuse | Kartu sama-ukuran ikon+judul+teks sebagai struktur; nested card selalu salah; hero-metric template; eyebrow = ban; nomor seksi 01/02/03 kecuali urutan membawa informasi; glass/blur dekoratif; bar di satu sisi kotak membulat; sparkline/ring/rounded-rectangle shadow lembut menggantikan konten; mono sebagai kostum "teknis"; glyph/emoji menggantikan sistem ikon — ikon satu stroke & bobot konsisten |
| Referensi owner | 209977 (beranda: kartu putih rapat, chip ikon pastel, tile KPI rapat, badge, angka besar proporsional), 209989 (form utility bernomor, panel konsumsi), 209990 (detail transaksi), 209987 (all modules). Referensi = pola kepadatan & proporsi, bukan lisensi menyalin label Inggrisnya |

Catatan waiver lama: clay/radius besar/pill diklaim "keputusan owner dari
referensi". Audit ini **tidak** menuntut menghapus clay. Yang dituntut: clay
yang konsisten, rapat, dan terbaca seperti referensi — bukan clay sebagai
alibi untuk semua pelanggaran lain. Waiver yang menelan aturan dibahas di §6.

## 2. Temuan paling merusak (Kritis/Tinggi)

**K-01 — Desktop rusak: setiap baris riwayat jadi sidebar 248×900px.**
CSS desktop `main.go:910` `.side{display:flex;width:248px;…;position:sticky;
height:100dvh}` tabrakan nama dengan `.row .side` (`main.go:865`) yang dipakai
semua baris riwayat/pengguna/audit (`main.go:2201,2206,2213,2220,2625,2738`…).
Hasil terukur 1440×900: Pengguna scrollHeight **8.840px**, Audit **24.569px**
(27 viewport), Utility **9.685px**, Sparepart **4.157px**; pill "Aktif" melar
jadi kolom hijau setinggi layar, tombol Reset/Nonaktifkan jadi blok raksasa.
Bukti: `pengguna-administrator-desktop.png`, `audit-administrator-desktop.png`,
`utility-operator-desktop.png`. Ini automatic-fail Reality Checker
(cross-device inconsistency + broken journey) dan bukti screenshot desktop
layar-layar ini tidak pernah benar-benar dilihat sebelum deploy.
Aturan: impeccable Operate (konsistensi), Reality Checker automatic-fail.

**K-02 — Tombol pencarian di header adalah dead tap.**
Ketuk ikon kaca pembesar 42×42px di Beranda: tidak ada sheet, tidak ada input,
hash tidak berubah, screenshot sesudah identik byte-per-byte dengan sebelum
(sha sama). Bukti: `tap-search-390.png` = `beranda-operator-390.png`.
Transform-report mengklaim "pencarian global (modul+material)" — di mobile
klaim itu tidak terbukti. Aturan: Reality Checker (elemen interaktif mati =
automatic-fail), impeccable (kontrol menamai aksinya — ini tidak melakukan apa-apa).

**K-03 — Menu profil tidak menutup saat pindah layar.**
Buka avatar → "Ubah kata sandi / Keluar", lalu pindah ke Utility/Sparepart:
popover tetap melayang di y≈643 menutupi form dan dropdown pencarian material.
Bukti: `profil-persisten-utility-390.png`, `sparepart-cari-operator-390.png`,
`utility-terisi-operator-390.png`. Klik di luar memang menutup; navigasi tidak.
Aturan: impeccable states, no-slop (modal/sheet sederhana yang berperilaku benar).

**K-04 — 69% teks aplikasi berukuran 12px dan mayoritasnya abu-abu.**
Dari 3.212 elemen teks terukur di 43 layar: **12px = 2.203 (69%)**, 14px = 667,
16px = 173. Warna teks terbanyak bukan tinta `#14213D` (1.141) melainkan muted
`rgb(100,116,139)` (1.387). Beranda operator: 76 dari 95 elemen teks 12px;
Utility: 94 dari 134. Ini akar kesan "slop" yang paling terasa: aplikasi
operasional yang dibaca sekilas di plant justru berbisik 12px abu-abu di
mana-mana — label, isi, sub, meta, tombol kecil, nav, semua satu ukuran.
Aturan: hallmark §6 body ≥16 / no-slop body 14–16 dengan hierarki jelas;
impeccable Operate scanability. Spec feedback sendiri menetapkan label 13px,
isi 16px, caption 12px — implementasi meratakan semuanya ke 12px.

**K-05 — Tile KPI mobile 85×194px: label patah 3 baris, isi 63px lebar.**
Empat tile dipaksa 4 kolom di 390px. Tiap tile 85px lebar, padding 12/10,
label 12px dalam kolom 63px: "Utility / tercatat / hari ini", "Good / Issue /
menunggu", sub "Meter / belum / lengkap". Tile setinggi 194px untuk satu angka
kecil. Spec feedback §6.2.6 memerintahkan **2×2 di mobile**, 4 sejajar di
desktop — implementasi melanggar spec-nya sendiri dan tidak ada gate yang
menangkap. Referensi owner tile-nya lebar dengan label ≤2 baris.
Bukti: `beranda-operator-390.png`, metrics2 `beranda390.kpiTile`.
Aturan: impeccable Refuse (kartu sama-ukuran sebagai struktur), no-slop
(metric-card grid default), hallmark (hierarki harus selamat squint test).

**K-06 — Satu fakta diulang lima kali di Beranda.**
"Meter belum diisi" muncul sebagai: pill "Isian belum lengkap" → banner biru
"Operator: isi Utility…" → tile KPI 1/5 → kartu Perlu perhatian → kartu Status
hari ini (+ progress bar). Beranda operator 2.349px (2,8 viewport), admin
3.306px (3,9 viewport), untuk ±4 fakta. Kartu Biaya Sparepart 337px berisi
Rp0 + ring 0% + "Budget belum ditetapkan"; kartu Kalibrasi 171px berisi
kalimat kosong. Aturan: no-slop (chart/kartu pengisi ruang, copy dekoratif),
impeccable Refuse (ring/sparkline menggantikan konten), hallmark Floor 8
semangatnya: jangan tampilkan wadah untuk angka yang tidak ada.

**K-07 — Bahasa UI campur Inggris persis dari gambar referensi.**
Sheet More seluruhnya Inggris: "All modules, Close, Dashboard, Preventive,
Corrective, Work orders, Assets, Spare parts, Utilities, Handover, Reports,
Notifications, Users, Settings" + grup tracked-caps "OVERVIEW / ENGINEERING
OPERATIONS / ANALYTICS AND CONTROL / SYSTEM" (12px, letter-spacing 0,84px).
Beranda: "Overview Management", "More", "Good Issue" di mana-mana; breadcrumb
"Utility Monitoring › Input Pembacaan Utility"; banner admin menyuruh
"(More > Users)". Operator plant berbahasa Indonesia disuruh menghafal menu
Inggris modul yang bahkan belum ada. Bukti: `more-operator-390.png`.
Aturan: hallmark Floor 9 (tracked caps), impeccable copy bahasa produk,
skill bahasa-indonesia yang diklaim dipakai.

**K-08 — Eyebrow tracked-caps + mono kostum di mana-mana.**
Terukur: "KONSUMSI" ×4 di Utility (12px, ls 0,6px), "ISIAN HARIAN" (POC),
"RINGKASAN" (Laporan), "ADMINISTRATOR" (ls 1,44px di desktop) di Pengguna/
Import/Pengaturan/Audit, "OPERASIONAL/MONITORING/ADMINISTRATOR" sidebar,
"BIAYA UTILITY HARI INI" dll di Overview, "KHUSUS ADMIN SPAREPART" mono.
Label-label ini memakai JetBrains Mono — mono bukan untuk kode di sini,
mono sebagai kostum "teknis". Aturan: hallmark Floor 9 (ban, bukan waiver),
impeccable Refuse (eyebrow ban; mono kostum), no-slop Hard Rules.

**K-09 — Kontras di bawah 4.5:1 pada teks yang harus dibaca.**
Terukur: "KONSUMSI" + petunjuk panel + "7,83 Mmbtu · Biaya…" = **3,92:1**
(muted di atas `rgb(227,233,250)`), ×4 panel Utility; role header
"Operator · Plant Banjarmasin" **4,27:1**; tab "Minggu ini/Bulan ini" 4,48:1;
tombol desktop "+ Input cepat" teks abu-abu `rgb(100,116,139)` di atas navy
`#00268C` = **2,66:1** (`.nav button` menimpa `.btn`; terlihat jelas di crop
sidebar). Beranda SPV/Management/Admin: 13–17 elemen <4.5:1. Placeholder
input abu-abu muda di atas `rgb(246,248,252)` juga di bawah ambang secara visual.
Aturan: impeccable craft-floor kontras ≥4.5:1 body/placeholder.

**K-10 — Pill di mana-mana: 18–25 elemen pill per layar.**
Beranda operator 18, Utility 25, SPV/Management 19 elemen radius 999px/≥setengah
tinggi: status, badge, tab, chip kode/stok/satuan/harga, "Tercatat", "Utility",
"Belum lengkap", "Beres", "Segera" ×7. Spec feedback berjanji "badge satu-satunya
pill" — implementasi sebaliknya. Aturan: no-slop (pill buttons everywhere),
impeccable Refuse.

**K-11 — Splash 5,7 detik untuk membuka aplikasi kerja harian.**
Video horizontal 390×219px di tengah, 312px kosong di atas + 313px di bawah
(74% viewport kosong), tombol Lewati pill navy transparan di pojok. Terukur
sampai login interaktif 5.742ms (390) / 5.720ms (desktop) — melewati
automatic-fail Reality Checker ">3 detik load" yang ditulis QA plan sendiri
(LP-54: interaktif ≤3.000ms). Operator yang membuka ESS tiap hari membayar
5 detik dekorasi tiap sesi. Bukti: `splash-390.png`, `splash-desktop.png`.


## 3. Temuan global terukur (semua layar)

- **G-01 Radius 7 nilai**: 10, 12, 14, 18, 20, 24, 99/999px + 50% (agregat
  terukur: 12px×501, 14px×387, 999px×342, 18px×234, 10px×167, 50%×64, 20px×25).
  Token `--r-*` ada, tapi literal 10/12/6/20/24/99px tetap hidup di CSS.
  Kartu 18px, tile 18px, field 12px, chip 10px, nav 20px, sheet 24px,
  login 18px — tidak ada satu radius per level yang bisa dijelaskan.
  (hallmark F15; no-slop radius 8–12 / tombol 6–10)
- **G-02 Shadow clay bertumpuk + dramatis**: `--clay`, `--clay-sm`, `--clay-in`,
  `--clay-primary` plus literal `0 16px 40px rgba(10,42,143,.18)` ×2,
  `0 8px 20px …/.35`, `0 10px 28px …/.30`, `0 6px 16px …/.28` di tombol primer.
  Setiap kartu melayang; tidak ada permukaan datar untuk kontras hierarki.
  (no-slop shadow maks `0 2px 8px .08`, tanpa glow/dramatic; impeccable depth)
- **G-03 Gap di luar skala**: gap terukur 2, 4, 5, 6, 7, 8, 10, 11, 12, 16px
  (11px×132, 7px, 5px, 2px×125). Spacing literal CSS: 6px×18, 10px×8, 2px×8,
  11px, 14px, 18px… Skala 4/8/12/16/24 yang diklaim spec tidak ditegakkan.
  Padding kartu pun beda: 16px vs 12px (Pemakaian Utility) tanpa alasan.
  (no-slop spacing konsisten)
- **G-04 Target sentuh <44px**: header pencarian/notifikasi/avatar 42×42;
  tab periode 52×36, 72×36, 60×36; tombol "Isi" 41×44; "Lihat"/"Close" 36–41px
  lebar; tombol ciutkan sidebar desktop 34×42. Beranda 9 dari 25 target <44px
  di salah satu sisi. (impeccable Operate; pedoman sentuh 44px)
- **G-05 Ikon tidak satu sistem**: ukuran terukur 13, 14, 16, 17, 18, 20, 24px;
  stroke-width 2 / 2,4 / 2,5 / 3. Makna ikon bertabrakan: Utility = ikon jam
  (bukan gauge/petir), POC = kotak (sama dengan sparepart di tempat lain),
  Sparepart = kunci pas (sama dengan Corrective di More), Kalibrasi = centang
  lingkaran. Chip pastel 34×34 radius 10 dengan ikon 17–18px di tile, 20px di
  nav, 13px di pill "Segera hadir". (impeccable: ikon satu stroke/bobot;
  no-slop ikon 16–20 monokrom tanpa latar dekoratif)
- **G-06 Warna di luar palet + literal di luar token**: CSS tersaji memuat
  33 hex berbeda; di luar blok token masih ada `#fff`×7, `#999`, `#ccc`, `#bbb`,
  `#333`, `#000`, `#2E7FD9` (biru chart), `#E0653A` (oranye), `#0A2A8F` (biru
  lama berdampingan dengan `#00268C` — dua biru primer sekaligus, shadow masih
  `rgba(10,42,143,…)`). Merah `#E30613` dipakai badge notifikasi + tren +
  status, padahal aturan owner: merah hanya sinyal tren/kritis. Emas dipakai
  ring avatar, titik aktif nav, batang chart hari ini, chip — aksen jadi dekorasi.
  (hallmark Floor 1; no-slop colour priority)
- **G-07 Meta titik-tengah di mana-mana**: "Operator · Plant Banjarmasin",
  "Masuk sebagai QA Operator · Operator. Ini yang terjadi…", "Des 2026 · Good
  Issue disetujui", "Tren 7 hari · tertinggi Rp0", "NIK 900001 · Operator",
  "12 Des 2026 · 23:33 WITA", "7,83 Mmbtu · Biaya…", "Jadwal bulan ini 0 alat ·
  master terimport 0 alat". (hallmark Floor 10)
- **G-08 Titik status dekoratif**: titik emas di pill "Isian belum lengkap",
  titik emas penanda nav aktif, lingkaran kosong "○" di Status hari ini,
  badge merah "1" yang isinya ternyata "4 meter belum diisi" (angka badge ≠
  isi notifikasi). (hallmark Floor 10; no-slop status dot & badge data nyata)
- **G-09 Inline style & `100vw`**: 54 `style="` di HTML statis, 8–23 elemen
  inline-styled terukur per layar (Utility 21–23). CSS memuat `100vw` ×2.
  `:focus-visible` hanya 1 aturan untuk seluruh aplikasi; fokus input terlihat
  sebagai ring 3px sangat muda `rgb(227,233,250)` tanpa outline.
  (hallmark Floor 1/4/6)
- **G-10 Gerak tersebar**: keyframes screenIn, rise, skelPulse, fadeIn, sheetUp;
  kartu Beranda rise 280ms berurutan tiap buka layar, count-up angka, sheet
  220ms, splash video 5 detik. Bukan satu momen terarah — entrance identik di
  setiap seksi, persis yang dilarang craft-floor. Transisi mencampur
  transform+shadow+background 120–380ms, di luar 100–200ms no-slop.
- **G-11 Heading tidak konsisten**: sapaan H1 24px Space Grotesk; judul layar
  form H2 22px; judul kartu H2 16px; "Laporan"/"Pengguna"/"Audit log" H2 16px
  (seukuran judul kartu, di bawah eyebrow 12px); angka KPI 22px, Overview 21px,
  konsumsi 26px, Rp0 24px. Space Grotesk untuk semua judul termasuk label
  operasional kecil membuat hierarki terasa poster, bukan alat kerja.
  (hallmark heads satu bobot/warna + skala jelas; impeccable type)
- **G-12 Kartu bersarang visual**: Overview Management = kartu berisi 5 mini-kartu
  berborder; panel KONSUMSI = kotak membulat di dalam kartu seksi; Pengaturan =
  kartu di dalam kartu (terukur nested=1); dropdown material berisi chip-chip;
  profil/notifikasi = kartu melayang di atas kartu. (hallmark Floor 11;
  impeccable nested cards always wrong)
- **G-13 Bar aksen satu sisi**: tiap seksi Utility punya garis vertikal berwarna
  di tepi kiri kotak membulat (kuning/biru/oranye/hijau). (impeccable Refuse:
  bar down one side of a rounded box, any colour or state)
- **G-14 Empty state berulang sebagai isi utama**: "Belum ada isian hari ini ·
  Batas belum ditetapkan" ×4 identik di Utility; "Tidak ada antrean",
  "Menunggu persetujuan: tidak ada", "Tidak ada antrean persetujuan",
  "Belum ada POC hari ini" + "Belum ada data POC", "Belum ada jadwal…" +
  "Belum ada master alat…", "Segera" ×7. Empty state tidak memberi jalan keluar
  selain mengulang kekosongan. (impeccable states; no-slop fake filler)
- **G-15 Copy menjelaskan UI-nya sendiri**: "Operator: isi Utility… lewat tombol
  Input di tengah bawah", "Tombol tengah ini nantinya untuk scan barcode.
  Sementara untuk input harian", "Batang emas = hari ini. Garis emas
  putus-putus = rata-rata… Arahkan/ketuk batang untuk nilai persis",
  "Isi angka di samping, hasil hitung tampil di sini" (di mobile tidak ada
  "di samping"), "Modul itu belum tersedia. Disimpan sampai ready."
  (impeccable copy; no-slop decorative copy)
- **G-16 Label teknis/parenthetical**: "Pembacaan WBP * (kWh)", "(m³)", "(kg)",
  "(Liter)", "Harga Satuan (Rp)", "Total (Rp)", "Penyesuaian Stok (Opname)",
  "Angka awal meter (baseline)", "Sumber angka awal (wajib)", "Hasil produksi
  (pcs)", "Berat per pcs (kg, opsional)", "NIK (untuk login)", "Utility (angka
  meter)", "Production Output (POC)", "Pemakaian (Good Issue)".
  (AGENTS.md: label parenthetical teknis = otomatis ditolak)
- **G-17 Placeholder terpotong & contoh membingungkan**: "Ketik kode atau nama
  material, contoh:" terpotong di 390px (contohnya hilang); "Contoh: ekspor ORS
  11 Des 2026, d…" terpotong; placeholder "Contoh: 1.010" sama untuk WBP, LWBP,
  dan Air sekaligus; "Sebelumnya: 1.010 kWh · 9 Des 2026" identik untuk dua
  meter berbeda — terlihat seperti data karangan. (hallmark Floor 8 semangat;
  impeccable real copy at every breakpoint)
- **G-18 Scroll panjang untuk tugas harian**: Utility 4.525px (5,4 viewport)
  untuk 5 field; Sparepart admin 3.635px (4,3); Pengguna 2.562px; Audit
  2.957px; Beranda admin 3.306px. Tugas operator harian terkubur di bawah
  riwayat, ringkasan, dan kartu kosong. (impeccable Operate; no-slop mobile
  bukan satu scroll panjang tanpa struktur)

## 4. Temuan per layar

### Splash & Login (`splash-390.png`, `login-390.png`, `login-error-390.png`)
- S-01 Logo login 300×152px di y=146, kartu baru mulai y=314: sepertiga layar
  pertama logo. Gear+E terbaca "CSS" sekilas (huruf E menyatu gear) — di
  sidebar desktop makin jelas terbaca CSS. Logo owner memang begitu bentuknya,
  tapi ukuran raksasa memperparah salah baca.
- S-02 Kartu login radius 18, padding 24, input 48px latar sangat muda, tombol
  46px dengan shadow biru `0 6px 16px rgba(10,42,143,.28)` (glow), footer
  "ESS v1.1.0 · Plant Banjarmasin" 12px — versi teknis untuk operator.
- S-03 Subjudul login mengulang label: "Angka meter utility, POC, dan Good
  Issue sparepart harian. Masuk memakai NIK Anda." + label NIK + placeholder
  "NIK karyawan". Tiga kali NIK dalam satu kartu.
- S-04 Error login: kotak merah muda besar di bawah tombol, teks 2 baris —
  mendorong footer; tidak ada penanda field mana yang salah.
- S-05 Wajib ganti sandi (`nama-panjang-login-pertama-390.png`): shell aplikasi
  + bottom nav terlihat di belakang backdrop ungu-abu, kartu melayang dengan
  ruang kosong ±200px atas/bawah, tombol tidak full-width. Terlihat seperti
  modal nyasar, bukan langkah wajib yang tegas.

### Beranda semua role (`beranda-*-390.png`, `-full`)
- B-01 Header 65px: logo 36px + "ESS" + role patah dua baris ("Operator ·
  Plant / Banjarmasin") karena tiga tombol 42px berebut ruang; Management
  "Management / Dept Head · Plant Banjarmasin" patah juga. Nama pengguna tidak
  tampil di mobile — hanya inisial avatar bering emas.
- B-02 Sapaan 24px + tanggal 12px + subjudul redundan (K-07/G-07) + pill status
  + banner instruksi: ±300px sebelum data pertama. Hero di dashboard internal.
  (no-slop: no hero sections inside internal dashboards)
- B-03 Tile KPI: lihat K-05. Ikon chip pastel empat warna (biru/krem/hijau/
  hijau) tanpa makna warna yang konsisten; angka "—" POC tampil sebagai garis
  tebal mengambang; tile tidak punya chevron/affordance padahal bisa diketuk.
- B-04 Biaya Sparepart: ring 0% ±104px kosong, pill hijau "Tercatat" untuk Rp0,
  sparkline tren Rp0 garis datar di dasar kartu, "Lihat detail →" panah menempel
  teks. (hallmark Floor 10; impeccable ring menggantikan konten)
- B-05 Pemakaian Utility: 4 kotak mini lagi di dalam kartu (struktur sama
  diulang), tab periode pill 36px, "Belum diisi" ×3 + tren merah "-9,7% vs
  kemarin" untuk Gas — merah untuk penurunan pemakaian yang justru bagus?
  Makna warna tren tidak konsisten dengan aturan "merah = kritis".
- B-06 Chart Biaya utility 7 hari: 3 batang pertama Rp0 tak terlihat, label
  sumbu 12px, "Rata-rata Rp4,09 jt" menimpa garis grid, batang hari ini emas,
  paragraf penjelasan 3 baris di bawah chart. Di desktop 30 hari: batang hanya
  menumpuk di tepi kanan, 80% area chart kosong, label "Rp3,4" terpotong.
  (`beranda-administrator-desktop.png`)
- B-07 Status hari ini: baris Utility/POC/Sparepart dengan lingkaran kosong,
  pill status + tombol "Isi" 41px bertumpuk di kanan, progress bar — informasi
  yang sama dengan Perlu perhatian tepat di atasnya.
- B-08 Role SPV/Shift Leader/Management/Admin mendapat kartu "Overview
  Management" tambahan (685px di desktop) berisi mini-kartu tracked-caps
  "BIAYA UTILITY HARI INI Rp3.470.220 / 1 dari 5 meter terisi" — angka yang
  sama dengan tile KPI dan kartu Biaya di bawahnya. Beranda admin 139 baris
  teks, 107 di antaranya 12px.
- B-09 Banner peran berbeda-beda tapi sama-sama instruksi meta: "SPV: pantau
  biaya, status isian, dan tren utility plant." / "Management / Dept Head:
  mode pantau. Ringkasan eksekutif di bawah, tanpa input data." — aplikasi
  menjelaskan dirinya, bukan menampilkan pekerjaan.

### Utility (`utility-operator-390.png`, `-full`, `utility-terisi-operator-390.png`)
- U-01 Breadcrumb Inggris + judul 22px + subjudul + tombol "Riwayat Pembacaan"
  pill di bawah judul (di referensi owner tombol itu sejajar judul kanan).
- U-02 Kartu Tanggal/Waktu + "Dicatat oleh QA Operator · Operator" — fakta
  yang sudah ada di header, diulang.
- U-03 Empat seksi bernomor "1. Listrik … 4. Solar" (nomor seksi dekoratif,
  impeccable Refuse) masing-masing kartu sendiri dengan bar warna kiri (G-13),
  pill "Belum Lengkap", panel KONSUMSI bersarang berisi "—" + petunjuk salah
  arah "di samping" (G-15). Total 5,4 viewport untuk 5 angka.
- U-04 "Meter hari ini" + "Tren 7 hari" + "Riwayat Pembacaan" di bawah form:
  riwayat baris-baris "180 kg 7,83 Mmbtu · Rp3.470.220 Normal Koreksi" —
  status pill "Normal/Baseline" teknis, tombol Koreksi tiap baris.
- U-05 Setelah isi 12345, panel konsumsi tertutup popover profil (K-03) —
  umpan balik hitungan yang jadi janji form tidak terlihat.

### POC (`poc-operator-390.png`)
- P-01 Eyebrow mono "ISIAN HARIAN" + judul "POC" + empty card "Belum ada POC
  hari ini" + tombol "Isi POC hari ini" yang hanya menggulir ke form tepat di
  bawahnya. Dua kartu untuk satu form 3 field, lalu kartu Riwayat kosong lagi.
- P-02 Label parenthetical "(pcs)", "(kg, opsional)"; placeholder "Contoh:
  100.676" dan "Kosongkan bila belum tahu, contoh: 0,45" — contoh tanpa konteks
  satuan produksi plant.

### Sparepart (`sparepart-operator-390.png`, `sparepart-cari-operator-390.png`, `sparepart-admin-sparepart-390.png`)
- SP-01 Subjudul "Good Issue Gudang 4000, menunggu persetujuan Admin Sparepart"
  — untuk Admin Sparepart sendiri kalimat ini salah alamat (dia yang menyetujui,
  tapi form yang sama tampil pertama, bukan antrean persetujuan).
- SP-02 Field "Jenis Transaksi: Pemakaian (Good Issue)" tampil seperti dropdown
  nonaktif abu-abu — dead field yang tidak bisa diubah tapi memakan satu baris
  penuh. Nama Material/Satuan/Harga/Total empat field abu-abu "terisi otomatis"
  berurutan: form terlihat mayoritas terkunci.
- SP-03 Dropdown pencarian: nama material + 4 chip pill (kode/stok/satuan/harga)
  dalam satu opsi; tertutup popover profil (K-03). Placeholder terpotong (G-17).
- SP-04 Admin Sparepart: form pemakaian + Barang Masuk + Penyesuaian Stok
  (Opname) + riwayat + stok material dalam satu scroll 3.635px; eyebrow mono
  "KHUSUS ADMIN SPAREPART". Tiga tugas berbeda tanpa pemisah navigasi.
- SP-05 Riwayat/stok baris dengan pill "Tersedia", harga "Rp150.000" — di
  desktop baris-baris ini yang melar 900px (K-01).

### Laporan (`laporan-operator-390.png`, `laporan-management-390.png`)
- L-01 Eyebrow "RINGKASAN" + judul "Laporan" 16px + ringkasan 3 baris, lalu
  kartu tabel "Biaya per hari — Des 2026" berisi Rp0/Rp0/Rp0 dan kolom POC
  "—" berulang, total row abu-abu. Tabel yang sama persis dengan chart Beranda.
- L-02 "Unduh laporan: Pilih periode, lalu format berkasnya." + segmented
  Harian/Bulanan + tanggal + tombol CSV/Excel/PDF/Cetak — empat tombol format
  sejajar tanpa hierarki mana yang utama.
- L-03 Laporan untuk Operator, Management, Administrator identik persis —
  tidak ada perbedaan peran yang terasa, padahal Management dijanjikan
  "ringkasan eksekutif".

### Kalibrasi (`kalibrasi-operator-390.png`)
- KA-01 Satu kartu setengah layar: "Jadwal 0 entri · master alat terimport 0
  dari 154 alat ORS. Master tools lengkap 154 alat menunggu ekspor ORS owner;
  yang tampil adalah data terimport." — catatan internal tim bocor ke UI
  operator, menyebut ORS dan owner. Dua empty state di bawahnya, sisa layar
  kosong sampai bottom nav. Layar ini seharusnya tidak tampil sebelum ada data.

### Pengguna (`pengguna-administrator-390.png`, `-desktop`)
- PG-01 Eyebrow "ADMINISTRATOR" + "Muat ulang" pill + daftar kartu pengguna:
  tiap pengguna kartu sendiri dengan pill Aktif + tombol Reset kata sandi +
  Nonaktifkan (merah muda) selalu tampil — aksi destruktif sejajar aksi biasa,
  tanpa menu. 8 pengguna = 2.562px scroll sebelum form Buat akun.
- PG-02 Form buat akun + import NIK massal di bawah daftar; teks bantuan import
  memuat skema mentah "kolom nik;nama;role;password_awal. Role: operator,
  shiftleader, spv, sparepart, management, administrator." — nama role internal
  sebagai instruksi pengguna.
- PG-03 Desktop: K-01, halaman 8.840px.

### Import ORS (`import-administrator-390.png`)
- IM-01 Tabel "Format template" kolom sempit: teks patah di tengah kata
  ("previo-us", "last-price" terbelah), skema mentah "date;meter_id;value;
  previous — meter_id: 1 Air PDAM, 2 Gas LPG…" dan "code;name;unit;stock;
  last_price — atau file Export Excel ORS langsung (Material No, Description,
  Unit, Unit Price, Store Location, Active)". Ini dokumentasi developer yang
  ditempel jadi UI.
- IM-02 Judul "Import data ORS" + opsi "Material (master sparepart ORS)",
  "Utility pemakaian ORS", "Good Issue riwayat ORS" — ORS di mana-mana,
  padahal koreksi owner: tidak ada tulisan ORS di UI operator (admin pun
  manusia, bukan pipeline).

### Pengaturan (`pengaturan-administrator-390.png`)
- PN-01 Paragraf pembuka memuat konstanta mentah: "tarif Rp19.279/kg, laporan
  Mmbtu = kg × 0,043506105" (9 desimal). Kalimat yang sama tentang baseline
  diulang tiga kali dalam satu kartu bersarang.
- PN-02 Placeholder terpotong (G-17); label "(baseline)", "(wajib)".

### Audit log (`audit-administrator-390.png`, `-desktop`)
- AU-01 Isi log mentah: "ganti_kata_sandi / user:90019034 / oleh 90019034",
  "buat_user", "buat_reading / reading:42", dan entri "store · akun demo dan
  data mock dihapus; keadaan awal kosong jujur kecuali master meter dan
  Administrator" — catatan migrasi developer tampil sebagai data audit.
- AU-02 Desktop: K-01, 24.569px untuk 26 entri.

### Quick sheet & More sheet (`quick-operator-390.png`, `more-operator-390.png`)
- Q-01 Quick: judul "Input cepat" + paragraf meta (G-15) + kartu-kartu besar
  setengah kosong; "Scan Barcode / Segera hadir 🔒" abu-abu blur dengan
  `aria-disabled` tapi tetap bisa diketuk untuk memunculkan pesan "Disimpan
  sampai ready" — fitur belum ada dipajang sebagai menu utama. Tombol "Tutup"
  teks kecil 41px, bukan target 44px yang jelas.
- Q-02 More: lihat K-07. Baris terkunci teksnya diburamkan (filter blur)
  sehingga tidak terbaca tapi tetap memakan ruang; 7 baris "Segera" dari 15
  baris menu — hampir separuh navigasi adalah janji kosong. Sheet menutupi
  layar tapi bottom nav tetap terlihat bertumpuk di bawahnya.
- Q-03 Ikon More tidak konsisten makna: Preventive=jam (sama dengan Utility di
  bottom nav), Corrective=kunci (sama Sparepart), Work orders=dokumen,
  Assets=rumah, Handover=panah tukar. (G-05)

### Profil, notifikasi, pencarian (`profil-operator-390.png`, `tap-bell-390.png`, `tap-search-390.png`)
- PR-01 Popover profil muncul di tengah-bawah layar menutupi KPI, berisi nama +
  role (sudah di header) + dua tombol raksasa "Ubah kata sandi"/"Keluar"
  setinggi ±56px dengan ruang kosong besar. Tidak menempel ke avatar.
- PR-02 Notifikasi: badge "1" tapi isi "4 meter belum diisi"; popover di bawah
  menutupi kartu, pill "Utility" sebagai satu-satunya aksi. Satu notifikasi
  untuk empat masalah, diulang lagi di Perlu perhatian dan Status.
- PR-03 Pencarian: dead tap (K-02).

### Desktop (`beranda-operator-desktop.png`, `utility-operator-desktop.png`, dll)
- D-01 Selain K-01: konten maks 960px di x=364 pada 1440 — 116px kosong kiri
  (antara sidebar dan konten) + 116px kanan; sidebar radius kanan 18px
  melayang dengan shadow, bukan solid border-right (no-slop). Logo sidebar
  terbaca "CSS | ENGINEERING SMART SYSTEM" tracked-caps dua baris.
- D-02 Kartu "Perlu perhatian" desktop menyempit jadi kolom 61×410px (grid
  collapse) di samping Status 367px — teksnya pasti patah per kata.
- D-03 Tombol "+ Input cepat" abu-abu di navy 2,66:1 (K-09); grup nav
  tracked-caps; footer sidebar nama+role+Keluar 12px.
- D-04 Quick sheet desktop muncul sebagai sheet bawah mobile di layar lebar.
- D-05 Dark mode: `prefers-color-scheme: dark` tidak mengubah aplikasi sama
  sekali (body tetap `rgb(239,243,249)`) — hanya splash yang punya varian
  gelap. Inkonsisten: splash gelap → aplikasi terang menyilaukan.
  (`beranda-operator-dark-390.png`)
- D-06 360px: tidak overflow horizontal (bagus), tapi Beranda makin panjang
  2.427px dan tile KPI makin sempit dari 85px. (`beranda-operator-360.png`)

### Yang sudah benar (agar adil)
- Tidak ada overflow horizontal di 390/360/desktop; tidak ada teks ellipsis
  terpotong terukur di DOM (truncated=0) — masalahnya patah baris, bukan potong.
- Input 16px (anti-zoom iOS), target utama form ≥46px, eye-toggle 44×44.
- Font self-hosted, logo owner asli, tidak ada metrik maintenance karangan,
  badge persetujuan dari data nyata, reduced-motion mematikan splash.
- Alur fungsi utama (login, utility, sparepart searchable) bekerja di staging.
  Slop di sini bukan karena fungsi mati — tapi karena permukaan tidak pernah
  digerbang seketat fungsi.


## 5. Perbandingan dengan referensi owner (kenapa "sudah mirip" itu keliru)

Referensi 209977 memang punya pill, chip pastel, donut, sparkline. Yang membuat
referensi terbaca rapi bukan elemennya, tapi **proporsi dan kepadatan**: tile
lebar dengan label 2 baris dan angka dominan, satu kartu biaya dengan ring
kecil di tengah tiga angka, utility 4 kotak sejajar berisi nilai+tren, lalu
workload dan alert — semua dalam satu layar panjang yang padat informasi.
Implementasi menyalin **kosakata permukaan** (pastel, pill, ring, sparkline,
sheet All modules) tapi membuang proporsinya: tile menyempit 85px, label jadi
12px abu-abu 3 baris, ring membesar untuk 0%, dan fakta yang sama diulang di
5 wadah. Hasilnya bukan "versi kita dari referensi", tapi referensi yang
dicairkan. Gate lama membandingkan keberadaan elemen (ada tile? ada ring? ada
sheet?) — bukan ukuran, kepadatan, dan jumlah pengulangan. Di situlah slop
lolos sambil membawa screenshot berdampingan.

## 6. AKAR: kenapa slop ini lolos gate sebelumnya

Ini bagian terpenting. Skill disebut, tabel pemetaan ditulis — dan tetap lolos.
Bukti dari dokumen tim sendiri:

1. **Pemetaan skill berhenti di spec, tidak pernah jadi cek terukur.**
   `feedback-design-spec.md:267-289`, `transform-design-spec.md:982-1013`,
   `logo-pwa-design-spec.md:136-152` semuanya memuat tabel skill → aturan →
   keputusan yang rapi. Tapi skrip uji yang menentukan lolos
   (`feedback-test.mjs`, `transform-test.mjs`, `logo-pwa-test.mjs`) hanya
   memeriksa fungsi + overflow horizontal + (logo-pwa) font minimum 12px dan
   warna judul. Pencarian di ketiga skrip: tidak ada cek kontras, target
   sentuh, radius/shadow inventory, pill count, eyebrow, nested card, ikon,
   truncasi, dead tap, atau kepadatan. Aturan yang tidak punya cek otomatis
   atau cek visual bernama = aturan yang tidak ada.

2. **PASS fungsional dijual sebagai PASS visual.**
   `transform-report.md:44` "26/26 PASS" lalu §Pemetaan skill diringkas satu
   bullet: "hallmark/no-slop-ui/impeccable (dibaca worker UI) → token/kartu/
   tombol/form konsisten, tanpa slop → spec 1.389 baris → screenshot".
   Itu persis pola yang dilarang gerbang bukti skill AGENTS.md: menyebut skill
   bukan bukti. Reality Checker di laporan yang sama direduksi jadi
   "screenshot yang dilihat integrator" — integrator menilai pekerjaannya
   sendiri, tidak ada verdict Hana independen yang tertulis. Logo-pwa 22/22
   PASS untuk scope logo/font/PWA lalu diperlakukan sebagai aplikasi selesai,
   padahal LP-54 sendiri (interaktif ≤3 dtk) dilanggar splash 5,7 dtk dan
   tidak ada yang mengukur ulang setelah deploy.

3. **Waiver menelan aturan, dan tidak pernah dihitung.**
   Radius 22/18px vs no-slop 8–12: waiver "clay owner". KPI grid: waiver.
   Pill: waiver "hanya status/tab" (lalu jadi 18–25 per layar). Body 14 vs
   hallmark 16: waiver. Tracked-caps: waiver logo-pwa "label-kode 11–12px"
   (lalu jadi KONSUMSI/ADMINISTRATOR/ISIAN HARIAN di mana-mana). Shadow
   dramatis tombol tengah: waiver. Badge 10px di spec feedback §2.1 bahkan
   bertabrakan dengan aturan min-12px berikutnya. Hallmark: lebih dari tiga
   waiver = house style yang harus diakui; tim mengumpulkan ±7 waiver tanpa
   pernah menjumlahkannya, jadi setiap pelanggaran terlihat "sudah disetujui"
   padahal owner tidak pernah menyetujui hasil akhirnya.

4. **Spec yang bagus pun tidak diverifikasi terhadap kode.**
   Spec feedback: tile 2×2 mobile (implementasi 4 kolom 85px), label 13px/isi
   16px (implementasi 12px di mana-mana), "badge satu-satunya pill"
   (implementasi 18–25 pill), ikon chip 40×40 radius 12 (implementasi 34×34
   radius 10), tombol tengah tanpa label + ikon petir emas (implementasi "+"
   emas tanpa label — affordance hilang). Audit v0e lama sudah mencatat pola
   yang sama persis: "spesifikasi v0d tidak terimplementasi di main.go —
   kicker masih uppercase tracked, radius menyebar" (`v0e-slop-audit.md:8`).
   Penyakitnya bukan kurang spec; penyakitnya spec tidak pernah di-diff
   terhadap hasil render.

5. **Screenshot diambil, bukan dibaca.**
   Desktop hanya pernah di-screenshot Beranda + Login. Layar Pengguna/Audit/
   Utility desktop yang melar 900px per baris (K-01) tidak mungkin lolos kalau
   satu saja screenshot desktop layar berbaris dilihat manusia. Side-by-side
   dengan referensi dibuat sebagai file, tapi tidak ada catatan pengukuran
   proporsi (lebar tile, baris label, tinggi kartu) dari perbandingan itu.
   Screenshot jadi lampiran, bukan bukti yang dibaca.

6. **Setiap ronde menambah, tidak pernah menghapus.**
   Transform menambah Overview, banner peran, Perlu perhatian, Status, chart,
   Kalibrasi di Beranda; feedback menambah quick sheet, More sheet, profil,
   notifikasi; logo-pwa menambah splash 5 detik. Tidak ada ronde yang
   bertugas menghapus duplikasi. Hasilnya K-06: lima wadah untuk satu fakta.
   Skill impeccable/no-slop justru memerintahkan distill — tidak ada worker
   yang ditugasi distill.

7. **Copy disalin dari gambar, bukan ditulis untuk operator.**
   Label Inggris More/Overview/breadcrumb adalah salinan literal referensi
   209987/209977. Skill bahasa-indonesia diklaim di tabel pemetaan transform
   ("copy Indonesia"), tapi tidak ada lint copy yang menangkap "All modules"
   atau label parenthetical yang oleh AGENTS.md sendiri dinyatakan otomatis
   ditolak. Catatan internal (ORS, baseline, konstanta Mmbtu, skema import,
   log migrasi) bocor ke UI karena tidak ada gate copy sama sekali.

8. **Data uji kaya menutupi keadaan kosong nyata.**
   Suite men-seed data sehingga Beranda terlihat berisi; keadaan hari-pertama
   operator (0 POC, 0 Good Issue, budget belum ditetapkan, kalibrasi kosong)
   tidak pernah jadi skenario gate. Padahal di keadaan itulah kartu kosong,
   ring 0%, dan empty state berulang mendominasi (K-06, G-14).

9. **Nama kelas global tanpa namespace.**
   `.side` untuk sidebar dan `.row .side` untuk kolom baris adalah tabrakan
   yang menunggu terjadi di file tunggal 5.700 baris. Tidak ada cek regresi
   visual desktop per layar, jadi tabrakan ini hidup sampai owner yang
   menemukan slop-nya sendiri.

Kesimpulan akar: **cara kerja lama menggerbang fungsi dengan angka dan
menggerbang desain dengan kata-kata.** Selama itu tidak dibalik — desain juga
diangka-kan — ronde berikutnya akan menghasilkan spec 1.400 baris lagi dan
slop yang sama dengan warna berbeda.

## 7. Perubahan cara kerja konkret (agar tidak terulang)

1. **Gate visual terukur wajib hijau sebelum deploy**, sebagai skrip yang
   gagal (exit 1), bukan checklist prosa. Ambang minimum dari audit ini:
   teks <14px hanya label/badge dan ≤25% elemen teks per layar; kontras semua
   teks ≥4.5:1 (placeholder termasuk); target sentuh ≥44×44; radius terpakai
   ≤4 nilai; pill ≤6 per layar; eyebrow tracked-caps = 0; nested card = 0;
   ikon 2 ukuran & 1 stroke-width; gap hanya skala 4/8/12/16/24; scrollHeight
   desktop tiap layar ≤3 viewport; dead tap = 0 (setiap tombol diklik di uji
   dan harus mengubah DOM/hash). Skrip probe audit ini
   (`audit-probe.mjs`/`audit-probe2.mjs`) adalah titik awalnya — jadikan
   `qa/slop-gate.mjs` permanen.
2. **Matriks screenshot yang wajib dilihat manusia bernama**: 10 layar ×
   {390, desktop} × {data kosong, data terisi} + sheet/overlay, ditandatangani
   peninjau yang **bukan integrator**. Screenshot desktop layar berbaris
   (Pengguna/Audit/Utility/Sparepart) tidak boleh absen lagi.
3. **Verdict Hana independen tertulis** sebelum deploy, terpisah dari laporan
   integrator, default NEEDS WORK, dengan daftar temuan tersisa. "Screenshot
   dilihat integrator" dilarang sebagai bukti gate.
4. **Anggaran waiver: maks 3, tercatat di satu tempat, terlihat owner.**
   Waiver ke-4 memaksa keputusan owner eksplisit, bukan catatan spec.
   Waiver lama (radius, pill, tracked-caps, body 14, shadow) diaudit ulang
   terhadap hasil render, bukan diterima sebagai preseden.
5. **Diff spec ↔ render**: setiap angka di spec (tile 2×2, label 13px, chip
   40px, badge satu-satunya pill) jadi assertion di skrip gate. Spec tanpa
   assertion dianggap belum ditulis.
6. **Lint copy**: daftar kata terlarang di UI (All modules, Overview, Close,
   More, baseline, ORS di layar operator, label parenthetical teknis, nama
   role internal, skema `a;b;c`) — grep di HTML tersaji, gagal bila ditemukan
   di luar daftar pengecualian yang disetujui owner (Good Issue/POC mungkin
   dipertahankan sebagai istilah plant, tapi diputuskan sadar, bukan kebocoran).
7. **Satu fakta satu tempat**: ronde perbaikan berikutnya wajib mulai dari
   penghapusan (banner peran, duplikasi Beranda, kartu kosong, menu Segera)
   sebelum menambah apa pun. Target terukur: Beranda operator ≤1,8 viewport,
   Utility ≤3 viewport.
8. **Jalankan sloplint hallmark** (`node <hallmark>/scripts/sloplint.mjs
   --render`) sebagai bagian gate; FAIL diperbaiki, REFLEX diperbaiki atau
   di-waive tercatat. Selama ini skill hallmark dipasang tapi alat ukurnya
   tidak pernah dijalankan.
9. **Namespace kelas**: larang nama generik global (`.side`, `.main`, `.row`
   tanpa awalan komponen) di CSS baru; tabrakan `.side` adalah bukti biayanya.
10. **Klaim PASS harus menyebut scope-nya**: "22/22 PASS (logo/PWA)" tidak
    boleh diringkas jadi "selesai". Laporan ke owner memisahkan verdict fungsi
    dan verdict visual, masing-masing dengan buktinya.

## 8. Urutan perbaikan yang disarankan (untuk tim, bukan dikerjakan di audit ini)

P0: tabrakan `.side` desktop (K-01), dead tap pencarian (K-02), popover profil
persisten (K-03), kontras tombol Input cepat + panel KONSUMSI (K-09).
P1: skala tipografi (12px bukan default), tile KPI 2×2, hapus duplikasi
Beranda + kartu kosong, bahasa Indonesia untuk More/Overview/breadcrumb,
eyebrow/mono dihapus, pill dikurangi ke status saja.
P2: splash dipersingkat/dihapus untuk sesi berikutnya, chart tanpa paragraf
penjelasan, copy teknis (ORS/baseline/skema/log mentah) dibersihkan,
radius/shadow/gap dikunci ke token, ikon satu sistem, dark mode diputuskan
sadar (ada penuh atau tidak ada sama sekali).

## 9. Indeks bukti

- Screenshot: `qa/slop-audit/before-qa/` (91 PNG termasuk lembar kontak: splash/login/beranda 6 role/
  semua layar 390 + desktop/sheet/profil/notifikasi/tap/nama panjang/360/dark;
  `_contact-*.png` lembar kontak untuk membaca cepat).
- Angka mentah: `qa/slop-audit/metrics.json` (43 layar), `metrics2.json`
  (ukuran elemen, dead tap, desktop melar), `served.html` (HTML/CSS tersaji).
- Skrip ulangan: `qa/slop-audit/audit-probe.mjs`, `audit-probe2.mjs`
  (staging lokal 127.0.0.1:3332 saja; menolak bukan-localhost secara desain
  pemakaian — jangan arahkan ke live).
- Dokumen lama yang dikutip: `qa/feedback-design-spec.md`,
  `qa/feedback-qa-plan.md`, `qa/transform-design-spec.md`,
  `qa/transform-qa-plan.md`, `qa/transform-report.md`,
  `qa/logo-pwa-design-spec.md`, `qa/logo-pwa-frontend-spec.md`,
  `qa/logo-pwa-qa-plan.md`, `qa/v0e-slop-audit.md`.
- `main.go` tidak diubah; tidak ada deploy; akun uji tambahan hanya di salinan
  data staging `/tmp/ess-slop-audit/`.

**Verdict akhir Hana: NEEDS WORK.** Bukan karena ESS tidak bekerja — fungsinya
bekerja — tapi karena permukaannya belum pernah digerbang dengan standar yang
sama seperti fungsinya, dan owner yang akhirnya menjadi QA visual-nya.
