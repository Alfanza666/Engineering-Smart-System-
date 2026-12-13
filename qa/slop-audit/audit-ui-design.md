# Audit AI Slop ESS — UI/Design

- Tanggal: 12 Des 2026 malam WITA. Auditor: peran UI Designer + UX Architect (agency-agents).
- Objek: ESS Go v1.1.0 (binary `ess-go-logo-pwa`, sama dengan live https://ess.alfanza.my.id), staging lokal port 3331, salinan data `/tmp/ess-staging-logo/ess-data.json`. `main.go` TIDAK diubah, tidak ada deploy.
- Bukti: 86 screenshot di `qa/slop-audit/before/` — 6 role (Operator, SPV, Shift Leader, Admin Sparepart, Management, Administrator) × layar relevan 390px full-page + viewport, admin/operator/management desktop 1280px, login, splash, More sheet, quick action, popover search/bell/avatar. Semua screenshot dilihat sendiri dan dibandingkan dengan referensi owner (209977 dashboard, 209989 input utility, 209990 transaksi, 209987 More sheet).
- Catatan artefak: pada screenshot full-page, bottomnav `position:fixed` muncul di tengah halaman — itu artefak Playwright, bukan temuan. Temuan di bawah hanya yang nyata di viewport/kode.
- Data staging memang tipis (8 reading, 3 material, 0 POC, 0 issue, kalibrasi 0). Itu disengaja dipakai: empty state adalah layar yang owner lihat setiap hari di awal bulan, dan di situlah slop paling telanjang.

## Vonis

Owner benar. Ini bukan "kurang rapi" — ini pola AI-default yang ditumpuk tiga lapis: (1) bahasa clay/pill/shadow di semua permukaan tanpa hierarki, (2) komponen referensi ditiru bentuknya tapi bukan kepadatannya, sehingga di 390px teks membungkus 3–4 baris di kartu sempit, (3) CSS hasil tambal-sulam berlapis (`.bottomnav` didefinisikan 3×, `.req` berubah warna di tengah file, `.stickybar{position:static}`) sehingga tidak ada satu sistem — ada tiga sistem yang saling menimpa. Yang paling merusak kepercayaan: layar mengarang status ("Tercatat", donut 0%, "Beres", badge merah 1) dan mengulang informasi yang sama 3–4 kali dalam satu layar (role disebut 3×, "belum diisi" 9× di Beranda) sementara informasi yang dibutuhkan (meter mana, berapa) tenggelam.

Jumlah temuan: 58 (8 Kritis, 27 Mayor, 23 Minor). Tidak ada gradien dan tidak ada glassmorphism — dua hal itu bersih. Sisanya hampir semua pola terlarang ada.

## Pemetaan skill → aturan → temuan (gerbang bukti)

| Skill/role | Aturan spesifik (kutipan) | Temuan yang melanggar |
|---|---|---|
| hallmark Floor 1 | "Every colour and every font goes through a token declared at `:root`. No literal colour or `font-family` past the token block." | F-51 (warna literal `#2E7FD9`,`#E0653A`,`#fff`,`#999` di luar token), F-52 (Arial 16px di 58 input) |
| hallmark Floor 9 | "Never an eyebrow, and never a label in tracked capitals or small caps" | F-02 (`.kicker` uppercase mono di 7 layar), F-40 (`.navgroup`, `.sheet .group`, `.clabel`, `.ovtile .l` uppercase tracked) |
| hallmark Floor 10 | "Never middle-dot-joined meta strings… or decorative status dots." | F-03 (meta `·` di mana-mana), F-04 (dot `.op-pill i`, dot emas `::after` nav aktif) |
| hallmark Floor 11 | "Never… a card inside a card, an emoji as an icon" | F-05 (kartu di dalam kartu: meter, riwayat, pengguna, stok, ovtile) |
| hallmark Floor 13 | "About 80 words on any one screen" | F-06 (Beranda ±230 kata; Utility ±300 kata) |
| no-slop-ui Hard Rules | "No pill buttons everywhere", "No oversized rounded corners (20px+ everywhere)", "No dramatic box shadows (24px+ blur)", "No transform animations on hover", "No status dots", "No eyebrow labels", "No hero sections inside internal dashboards", "No metric-card grid as the default dashboard layout", "No fake charts that exist to fill space", "No decorative copy" | F-07 pill 55 elemen radius 999px; F-08 radius 18/14/12 + sheet 24px; F-09 shadow blur 24–40px; F-10 `scale(.98)` di semua tombol; F-11 hero sapaan; F-12 KPI grid 4 kartu; F-13 donut 0% + sparkline Rp0 |
| no-slop-ui Standard | "Cards: 8–12px radius max, subtle 1px border, shadow max `0 2px 8px rgba(0,0,0,0.08)`. Buttons: 6–10px radius max. Icons: 16–20px, monochrome or subtle colour, no decorative backgrounds. Spacing: 4/8/12/16/24/32px scale." | F-07/F-08/F-09, F-14 (chip ikon pastel 34px di tiap KPI), F-15 (spacing liar 6/10/11/13/15/22px) |
| no-slop-ui banned | "Tabs with sliding pill indicator → Underline or border indicator only"; "Modal with slide-in / scale animation"; "Entrance animations on page load"; "Uppercase + letter-spacing labels everywhere"; "Random colour combinations"; "`Segoe UI`, `Trebuchet MS`, `Arial`" | F-16 (seg3 pill), F-17 (sheet slide-up + stagger rise tiap layar), F-52 Arial |
| impeccable craft-floor Refuse | "Same-size cards of icon plus heading plus text as the page structure. Cards are the lazy container; nested cards are always wrong."; "The hero-metric template: big number, small label, supporting stats, accent."; "A kicker or eyebrow above a heading… This one is a ban"; "Sparklines, progress rings… standing in for content"; "Glass and blur as decoration" | F-05, F-12, F-02, F-13, F-18 (blur nama modul terkunci) |
| impeccable craft-floor Verify | "Contrast: body and placeholder text ≥4.5:1"; "States: hover, disabled, loading, error, empty"; "Copy: Controls name their action; errors name the problem and the recovery" | F-19 (muted di bg 4,27:1), F-20 (empty state tanpa aksi), F-21 (copy tutorial/developer) |
| impeccable Operate mode | "Scanability, consistency, native expectations… outrank expression. Brand lives in precise details." | F-22 (inkonsistensi antar modul/role), F-23 (bahasa campur ID/EN) |
| agency UI Designer | "Design System First… Create reusable patterns that prevent design debt"; "95%+ consistency"; "Touch Targets: 44px minimum"; "WCAG AA 4.5:1" | F-24 (3 lapis CSS saling timpa), F-25 (target <44px: iconbtn 42px, seg3 36px, link padding 4px) |
| agency UX Architect | "Primary Navigation: 5-7 main sections maximum"; "Visual Weight: H1 > H2 > H3 > Body"; "Forms: Clear labels, validation feedback" | F-26 (judul layar tidak konsisten: ada yang H1 24px, ada yang H2 16px di dalam kartu, ada yang 22px) |
| Brief owner | kartu bersarang, gradien acak, glassmorphism, blob, ikon warna acak, whitespace berlebihan, heading raksasa, pill berlebihan, animasi gratuitous, layout tak konsisten antar modul; merah hanya tren/kritis; #00268C/emas | F-05, F-14, F-27 (merah badge bell + dot), F-28 (whitespace login/kalibrasi/chart kosong) |
| Referensi owner 209977 | KPI 4 kolom padat: label 2 baris maks, angka besar, delta 1 baris, chevron; utility box label+angka+delta dalam 1 kartu rata; bottom nav rata, FAB lingkaran teal menonjol | F-29 (KPI ESS label 3 baris + sub 3 baris, tanpa chevron, tinggi tak rata rasa) |
| Referensi owner 209989 | seksi utility bernomor, badge "Input Lengkap ✓", kotak konsumsi tint di kanan sejajar input, tombol Reset + Simpan sebaris | F-30 (kotak konsumsi full-width kosong di mobile, teks "di samping" padahal di bawah) |
| Referensi owner 209990 | form transaksi 2 kolom label di atas, total hijau tint, lampiran di bawah | F-31 (form sparepart 1 kolom panjang, tanpa total, tanpa lampiran, field readonly abu-abu berlapis) |
| Referensi owner 209987 | More sheet gelap, grup uppercase, baris rapat, item aktif teal | F-32 (sheet ESS putih, baris longgar 48px+, tanpa status aktif, teks blur) |

Waiver yang tercatat di kode (`main.go:691-693`: "clay/radius besar/pill adalah bahasa desain v0 yang dikunci owner") — audit ini tidak menghapus waiver itu, tapi waiver bahasa desain bukan waiver kepadatan, hierarki, dan kejujuran status. Clay yang padat dan konsisten tetap clay; yang sekarang clay yang longgar dan berulang.

## Temuan global (semua layar)

### F-01 KRITIS — Splash video 5,6 detik sebelum login
Bukti: `login-splash-390.png` (layar krem kosong — video/poster tidak tampil di headless; di HP owner pun ini 5 detik menunggu sebelum bisa mengetik NIK). Kode: `#splash` + `setTimeout(finish,5600)`.
Kenapa slop: animasi gratuitous (brief owner); no-slop "Entrance animations on page load → No animation, or simple opacity fade"; impeccable Operate: scanability/task outrank expression. Aplikasi input meter harian dibuka tiap shift — 5,6 dtk × tiap buka adalah pajak permanen demi logo bergerak.
Perbaikan: hapus splash video. Maksimum: logo statis fade 150ms sambil shell dimuat, atau langsung login. Kalau owner tetap mau brand moment: hanya saat install pertama (localStorage permanen, bukan sessionStorage), maks 1,2 dtk, tap di mana saja untuk skip.

### F-02 KRITIS — Eyebrow/kicker uppercase mono di 7 layar
Bukti: `operator-poc-390.png` "ISIAN HARIAN", `operator-laporan-390.png` "RINGKASAN", `admin-pengguna/import/pengaturan/audit-390.png` "ADMINISTRATOR". Kode: `.kicker{text-transform:uppercase;letter-spacing:.12em}` + font JetBrains Mono.
Kenapa slop: hallmark Floor 9 + impeccable "A kicker or eyebrow above a heading. This one is a ban, not a default: no brief earns it back." Ini tanda tangan AI paling dikenal. "ADMINISTRATOR" di atas "Pengguna" juga informasi nol — user sudah tahu dia admin dari topbar.
Perbaikan: hapus semua `.kicker`. Judul layar jadi satu-satunya heading. JetBrains Mono hanya untuk kode material/NIK, bukan label.

### F-03 MAYOR — Meta string middle-dot di mana-mana
Bukti: semua screenshot ("Operator · Plant Banjarmasin", "Des 2026 · Good Issue disetujui", "12 Des 2026 · pemakaian harian · oleh 900001").
Kenapa slop: hallmark Floor 10 "Never middle-dot-joined meta strings".
Perbaikan: satu fakta per baris atau pemisah koma dalam kalimat. Role+plant cukup sekali di topbar (lihat F-33).

### F-04 MINOR — Status dot dekoratif
Bukti: dot di `.op-pill`, dot emas 4px di bawah label nav aktif (`operator-beranda-390-viewport.png`).
Kenapa slop: hallmark Floor 10; no-slop "No status dots via ::before pseudo-elements".
Perbaikan: pill tanpa dot (teks+warna cukup); nav aktif cukup warna + bobot font.

### F-05 KRITIS — Kartu di dalam kartu di semua modul
Bukti: Utility "Meter hari ini" berisi 5 `.mcard` di dalam `.card` (`operator-utility-390.png`); Riwayat berisi `.row` berborder di dalam `.card`; Pengguna berisi kartu user di dalam kartu (`admin-pengguna-390.png`); Stok material sama; Overview Management berisi 5 `.ovtile` di dalam `.card`; Biaya Sparepart berisi ring+grid di dalam kartu. Probe: radius 18px ×42 elemen, 14px ×35, 12px ×178 — tiga lapis radius bersarang.
Kenapa slop: hallmark Floor 11 "Never… a card inside a card"; impeccable "nested cards are always wrong"; brief owner "kartu bersarang" nomor satu.
Perbaikan konkret: satu permukaan per seksi. Daftar (riwayat, pengguna, stok) = baris dipisah `border-top:1px var(--line)`, padding 12px 0, tanpa border keliling/radius/shadow per baris. Tile overview = grid tanpa kotak: label 12px muted, angka 20px, pisah garis vertikal 1px. Meter hari ini = tabel/baris, bukan 5 kartu.

### F-06 MAYOR — Kepadatan kata: layar operasional terasa seperti brosur
Bukti: Beranda ±230 kata sebelum scroll habis; Utility ±300 kata; Pengaturan subjudul 3 baris berisi rumus "Mmbtu = kg × 0,043506105" (`admin-pengaturan-390.png`).
Kenapa slop: hallmark Floor 13 "About 80 words on any one screen"; no-slop "No decorative copy".
Perbaikan: potong subjudul jadi maks 6 kata atau hapus; rumus/tarif pindah ke hint di bawah field terkait; banner peran (F-21) hapus.

### F-07 MAYOR — Pill di mana-mana
Bukti: probe 55 elemen `border-radius:999px` dalam satu DOM admin; pill status, chip, badge-complete, op-pill, seg3, progress, dot, avatar ring. Di Beranda saja terlihat 8+ pill.
Kenapa slop: no-slop "No pill buttons everywhere… 6–10px border-radius max"; brief "pill berlebihan".
Perbaikan: status = teks berwarna 12px semibold tanpa latar pill, atau radius 6px. Pill hanya untuk filter segmen. Progress bar radius 3px.

### F-08 MAYOR — Radius besar seragam 18/14/12 + sheet 24px
Bukti: semua kartu 18px, inner 14px, field 12px, sheet 24px, bottomnav 20px atas.
Kenapa slop: no-slop "Cards: 8–12px radius max", "No oversized rounded corners (20px+ everywhere)". (Waiver clay owner dicatat — tapi 18px di kartu selebar 358px membuat sudut terasa balon, dan referensi owner sendiri radiusnya lebih kecil relatif terhadap kepadatan isinya.)
Perbaikan: kartu 14px, inner/baris 10px, field 10px, sheet 16px, bottomnav 0 (rata bawah, lihat F-34). Satu skala, bukan tiga.

### F-09 MAYOR — Shadow dramatis berlapis
Bukti: `--clay:0 8px 24px rgba(10,42,143,.07)`, pop/combo `0 16px 40px`, chart-tip `0 10px 28px`, FAB `0 8px 20px .35`, tombol primary `0 6px 16px .28` di setiap tombol biru.
Kenapa slop: no-slop "shadow max 0 2px 8px rgba(0,0,0,0.08)", "No dramatic box shadows (24px+ blur)", "No coloured glows".
Perbaikan: kartu `0 1px 2px rgba(16,24,40,.06)` + border 1px; tombol primary tanpa shadow; popover `0 8px 24px rgba(16,24,40,.12)` satu-satunya shadow besar.

### F-10 MINOR — Animasi transform di semua elemen
Bukti: `scale(.98)` pada btn/ubox/mcard/bottomnav/nav/link/rowact/seg/adminlinks/quickbtn; `screenIn translateY(6px)` + stagger `rise` kartu 280ms delay 40/80/120ms setiap ganti layar; sheet slide-up 220ms.
Kenapa slop: no-slop "No transform animations on hover", "Transitions: 100–200ms ease. Opacity or colour only"; brief "animasi gratuitous". Stagger tiap navigasi membuat aplikasi terasa lambat padahal datanya lokal.
Perbaikan: transisi hanya `background-color 120ms`; hapus stagger dan screenIn; sheet fade 150ms. Press state cukup warna lebih gelap (owner memang suka press state interaktif — warna, bukan scale di semua benda).

### F-11 MAYOR — Hero sapaan di dashboard internal
Bukti: "Selamat malam, QA" 24px Space Grotesk + tanggal + subjudul + pill status + banner peran = ±40% viewport pertama sebelum data (`operator-beranda-390-viewport.png`).
Kenapa slop: no-slop "No hero sections inside internal dashboards → Standard page header, h1 + subtitle only". Referensi owner memang ada sapaan, tapi di referensi sapaan itu 1 baris + pill sejajar kanan + KPI langsung di bawahnya; di ESS sapaan ditumpuk 5 elemen vertikal.
Perbaikan: satu baris: "Selamat malam, {nama}" 20px + pill status kanan sejajar; hapus tanggal (sudah ada di HP) atau gabung ke subjudul 1 baris; banner peran hapus (F-21).

### F-12 MAYOR — Metric-card grid sebagai default + hero-metric
Bukti: 4 KPI sama besar di semua role; Overview Management 5 tile angka besar label kecil.
Kenapa slop: no-slop "No metric-card grid as the default dashboard layout"; impeccable "The hero-metric template: big number, small label, supporting stats, accent" + "Same-size cards of icon plus heading plus text".
Perbaikan: Beranda operator = daftar tugas hari ini dulu (yang belum diisi), angka ringkasan jadi baris teks. KPI yang dipertahankan maks 2 yang actionable.

### F-13 KRITIS — Chart/ring pengisi ruang saat data kosong/nol
Bukti: donut "0% disetujui" 104px (`operator-beranda-390.png`), sparkline "Tren 7 hari · tertinggi Rp0" garis datar emas, progress bar kosong di 5 kartu meter, chart tren kosong setinggi ±180px dengan caption menjelaskan garis yang tidak ada (`operator-utility-390.png`).
Kenapa slop: no-slop "No fake charts that exist to fill space"; impeccable "Sparklines, progress rings… standing in for content".
Perbaikan: budget belum ditetapkan → jangan gambar ring; tulis satu baris "Budget bulanan belum ditetapkan — atur di Pengaturan" (admin) / sembunyikan kartu (non-admin). Data <2 hari → chart diganti teks 1 baris, bukan kotak kosong 180px.

### F-14 MAYOR — Chip ikon pastel warna-warni
Bukti: KPI chip biru/emas/hijau/hijau; utility box chip emas/biru/oranye/hijau; quick action chip biru/emas/hijau. Warna tidak membawa arti konsisten (emas = Good Issue menunggu, juga = Listrik, juga = Input Sparepart).
Kenapa slop: no-slop "Icons: monochrome or subtle colour, no decorative backgrounds"; brief "ikon warna acak". Referensi owner memang pastel, tapi di referensi tiap warna terikat ke meter yang sama di semua layar; di ESS warna berpindah arti antar layar.
Perbaikan: satu peta warna tetap per entitas (Listrik=emas, Air=biru, Gas=oranye, Solar=hijau) dipakai di Beranda+Utility+quick; KPI non-meter ikon monokrom `var(--primary)` tanpa chip latar.

### F-15 MINOR — Spacing di luar skala
Bukti: padding 6/10/11/13/15/22px, gap 6px, margin 10px di banyak kelas; token `--s-*` ada tapi dilanggar di CSS lapis transform/feedback.
Kenapa slop: no-slop "Spacing: 4/8/12/16/24/32px scale. Consistent. No random gaps"; UI Designer "8-point spacing system".
Perbaikan: semua padding/gap/margin ke kelipatan 4 dari token; gap antar kartu 12px (sekarang 16px membuat layar makin panjang).

### F-16 MINOR — Segmented pill + seg ganda
Bukti: `.seg3` pill "Hari ini/Minggu ini/Bulan ini"; `.seg` radius 14 dengan tombol radius 12 di Laporan.
Kenapa slop: no-slop "Tabs with sliding pill indicator → Underline or border indicator only". Dua komponen segmen berbeda bentuk untuk fungsi sama = inkonsistensi.
Perbaikan: satu komponen: teks 13px, aktif = underline 2px `var(--primary)` + semibold.

### F-17 MINOR — Sheet/modal animasi + grab handle dekoratif
Bukti: `.sheet` slide-up + `.grab` 44×5px; dialog radius 18.
Kenapa slop: no-slop "Modal with slide-in / scale animation → simple fade".
Perbaikan: fade 150ms; grab handle hanya kalau sheet benar-benar bisa di-drag (sekarang tidak).

### F-18 MAYOR — Blur teks modul terkunci
Bukti: `operator-more-sheet-390.png` — Preventive/Corrective/Work orders/Assets/Handover diburamkan `filter:blur(1.6px)` sampai tidak terbaca, plus gembok + "Segera" ×5.
Kenapa slop: impeccable "Glass and blur as decoration"; UI Designer WCAG AA — teks yang sengaja dibuat tidak terbaca. Juga jualan fitur yang belum ada memenuhi 40% sheet.
Perbaikan: nama modul terbaca penuh warna muted, satu label "Segera" kecil; atau sembunyikan modul belum ada dari role yang tidak membutuhkannya. Maks 2 item "segera", bukan 5.

### F-19 MAYOR — Kontras teks muted gagal AA di latar
Bukti: `--muted #64748B` di `--bg #EFF3F9` = 4,27:1 (di kartu putih 4,76:1 lolos tipis). Subjudul, tanggal, caption di atas bg semua di bawah 4,5:1. Placeholder input abu-abu di field `#F6F8FC` lebih rendah lagi.
Kenapa slop: impeccable "body and placeholder text ≥4.5:1"; UI Designer WCAG AA.
Perbaikan: `--muted:#52657C` (≥5:1 di bg) atau teks sekunder selalu di atas kartu putih.

### F-20 MAYOR — Empty state pasif tanpa aksi
Bukti: "Belum ada jadwal kalibrasi terimport." / "Belum ada master alat terimport." / "Belum ada permintaan Good Issue." / "Tren muncul setelah…" — semua teks tengah, whitespace besar, tanpa tombol (`operator-kalibrasi-390.png`, `operator-sparepart-390.png`).
Kenapa slop: impeccable Verify "States: … empty"; UI Designer deliverable "Empty States: No data messaging and guidance".
Perbaikan: empty state 1 baris kiri + aksi relevan ("Import data ORS" untuk admin; untuk operator cukup 1 baris, jangan kartu setinggi 160px).

### F-21 KRITIS — Copy tutorial/developer bocor ke UI produksi
Bukti: banner peran di Beranda semua role ("Operator: isi Utility dan penggunaan sparepart lewat tombol Input di tengah bawah."), quick action "Tombol tengah ini nantinya untuk scan barcode. Sementara untuk input harian." + tombol Scan Barcode terkunci "Segera hadir", More sheet "Modul itu belum tersedia. Disimpan sampai ready.", Pengaturan rumus Mmbtu, Import "date;meter_id;value;previous — meter_id: 1 Air PDAM…" sebagai tabel.
Kenapa slop: no-slop "No decorative copy"; impeccable "Copy: the product's own language. Controls name their action". Ini catatan pengembangan yang ditampilkan ke operator pabrik setiap hari.
Perbaikan: hapus banner peran (atau tampil sekali, bisa ditutup, simpan di localStorage); hapus tombol scan terkunci; format import jadi contoh file yang bisa diunduh, bukan paragraf.

### F-22 MAYOR — Inkonsistensi antar modul
Bukti: judul layar 3 gaya (H1 24px Beranda/Utility/Sparepart; H2 16px di kartu POC/Laporan/Pengguna; 22px `.pagehead`); breadcrumb hanya di Utility+Sparepart; tombol "Muat ulang" hanya di Kalibrasi/Pengguna/Pengaturan/Audit; search riwayat labelnya beda-beda ("Cari riwayat", "Cari audit log", "Cari stok"); kartu Biaya Sparepart tampil untuk Operator/Admin Sparepart tapi Overview Management untuk SPV/Shift Leader/Management/Admin — struktur Beranda beda per role tanpa alasan visual.
Kenapa slop: UI Designer "95%+ consistency… interfaces fail through visual fragmentation"; UX Architect visual weight H1>H2>H3.
Perbaikan: satu template layar: breadcrumb (opsional, semua atau tidak), H1 20px, subjudul maks 1 baris, konten. Satu pola search. Satu struktur Beranda, isi menyesuaikan role.

### F-23 MAYOR — Bahasa campur Indonesia/Inggris
Bukti: More sheet full Inggris ("All modules, Overview, Dashboard, Spare parts, Utilities, Reports, Users, Settings, Close") vs aplikasi Indonesia; bottomnav "More" vs "Beranda/Utility/Sparepart"; "Overview Management", "Good Issue", "Input cepat" vs "All modules"; audit log `ganti_kata_sandi`, `buat_user`, `user:90019034` mentah (`admin-audit-390.png`).
Kenapa slop: impeccable "Copy: the product's own language"; bahasa-indonesia skill (copy UI Indonesia). Referensi More sheet memang Inggris karena itu mockup v0 — meniru bahasanya adalah meniru mockup, bukan kebutuhan user Banjarmasin.
Perbaikan: semua label Indonesia: "Semua modul, Ringkasan, Beranda, Sparepart, Utility, Laporan, Pengguna, Pengaturan, Tutup, Lainnya". Audit log tampilkan kalimat manusia: "Kata sandi diganti — QA Akun Baru, oleh QA Administrator".

### F-24 KRITIS — CSS tiga lapis saling menimpa (akar slop)
Bukti: `.bottomnav` didefinisikan di baris ±887 (floating radius 18), ditimpa ±1045 (rata bawah radius 20 atas), ditimpa lagi ±1108 (active transparan + dot emas + FAB emas). `.req` merah → emas. `.seg3 button` font-size ditulis 2× dalam satu rule. `.stickybar{position:static}` — namanya sticky, perilakunya tidak; tombol simpan Utility tidak menempel. 54 inline `style=""` di JS template.
Kenapa slop: UI Designer "Design System First… prevent design debt"; UX Architect "component hierarchies that prevent CSS conflicts".
Perbaikan: satu file token+komponen, hapus definisi lama (dead code), bukan menimpa. Ini prasyarat semua perbaikan lain — tanpa ini perbaikan berikutnya akan jadi lapis keempat.

### F-25 MINOR — Target sentuh <44px
Bukti: `.iconbtn` 42×42, `.seg3 button` min-height 36px, `.link` padding 0 4px, `.eyebtn` 44px (lolos), chip/pill status bukan tombol tapi terlihat seperti tombol.
Kenapa slop: UI Designer "Touch Targets: 44px minimum".
Perbaikan: iconbtn 44×44; segmen min-height 44px; pill status jangan berbentuk tombol.

### F-26 MINOR — Hierarki judul terbalik
Bukti: di POC/Laporan/Pengguna judul layar 16px di dalam kartu, sama ukuran dengan judul kartu lain; di Beranda sapaan 24px lebih besar dari semua angka kecuali KPI.
Kenapa slop: UX Architect "H1: Primary page title, largest text".
Perbaikan: H1 layar 20px/700 semua layar; judul seksi 15px/600; angka KPI 20px.

### F-27 MAYOR — Merah di luar tren/kritis
Bukti: badge bell merah `var(--trend-red)` angka 1 di semua layar semua role; dot notifikasi; logo titik merah (itu aset owner, bukan temuan). Brief: "merah hanya tren/kritis". Badge 1 itu isinya "4 meter belum diisi" — bukan kritis, dan permanen menyala selama isian belum lengkap sehingga berhenti jadi sinyal.
Perbaikan: badge `var(--primary)`; merah hanya SUSPECT/lewat batas/tren naik.

### F-28 MAYOR — Whitespace berlebihan
Bukti: login mobile ±35% layar kosong atas-bawah (`login-390.png`), login desktop kartu kecil di tengah lautan kosong (`login-desktop.png`), kalibrasi 2 kartu kosong, chart kosong, konsumsi kosong.
Kenapa slop: no-slop banned "Dead space to look expensive → Consistent 24–32px padding"; brief "whitespace berlebihan".
Perbaikan: login logo maks lebar 200px, kartu mulai ±15% dari atas; empty state ringkas (F-20).

### F-29 KRITIS — KPI 4 kolom di 390px: teks membungkus 3–4 baris
Bukti: `operator-beranda-390-viewport.png` — "Utility tercatat hari ini" 3 baris, "Meter belum lengkap" 3 baris, kartu setinggi ±190px untuk satu angka "1/5". Referensi owner KPI label maks 2 baris karena labelnya pendek ("Active Maintenance", "Overdue PM") dan subnya 1 baris delta.
Kenapa slop: meniru grid referensi tanpa meniru kepadatan copy-nya; impeccable "Run the real copy at every breakpoint and fix what overflows".
Perbaikan konkret: label maks 2 kata ("Utility hari ini", "Antrean GI", "Stok kosong", "POC hari ini"), sub maks 3 kata, min-height 96px, atau grid 2×2 di <480px. Angka 22px tetap.

### F-30 MAYOR — Kotak konsumsi mobile kosong + copy salah arah
Bukti: `operator-utility-390.png` — 4 kotak "KONSUMSI — Isi angka di samping, hasil hitung tampil di sini." Padahal di mobile kotak ada di bawah input, bukan di samping. Label uppercase tracked (F-02). Kotak setinggi ±90px untuk em-dash.
Kenapa slop: referensi 209989 kotak konsumsi sejajar input di kanan; di mobile ESS jadi blok kosong full-width ×4 = ±360px scroll sia-sia.
Perbaikan: konsumsi jadi satu baris di bawah input: "Konsumsi: —" 14px; saat terisi "180 kg · 7,83 Mmbtu · Rp3.470.220" semibold. Hapus kotak tint di mobile, pertahankan di ≥640px.

### F-31 MAYOR — Form sparepart tidak seperti referensi transaksi
Bukti: `operator-sparepart-390.png` vs 209990: referensi 2 kolom rapat, total hijau, lampiran; ESS 1 kolom 9 field vertikal, dua field readonly abu-abu ("Pemakaian (Good Issue)", "Terisi otomatis setelah material dipilih") memakan 2×48px untuk informasi nol, placeholder terpotong "Ketik kode atau nama material, contoh:" (contohnya tidak muat), tanpa total nilai, tanpa satuan terlihat sebelum pilih material.
Perbaikan: Jenis transaksi jadi teks statis 1 baris; Nama Material tampil sebagai teks di bawah combo setelah dipilih (bukan field readonly); placeholder "Kode atau nama material"; tambah baris total "Nilai: Rp…" saat qty+material terisi.

### F-32 MAYOR — More sheet menyimpang dari referensi + tanpa status aktif
Bukti: `operator-more-sheet-390.png` vs 209987: referensi gelap rapat item aktif berwarna; ESS putih longgar, tidak ada penanda layar aktif, grup uppercase Inggris, 5 item blur.
Perbaikan: baris 44px, label Indonesia, item aktif latar `var(--accent-soft)` + semibold, grup sentence-case 12px muted tanpa tracking, item terkunci terbaca (F-18).

### F-33 KRITIS — Identitas user diulang 3×, nama terpotong jadi "QA"
Bukti: topbar "ESS / Operator · Plant Banjarmasin" membungkus 2 baris; sapaan "Selamat malam, QA" (kata pertama nama); subjudul "Masuk sebagai QA Operator · Operator. Ini yang terjadi di plant hari ini."; avatar "QO". Role disebut di topbar, subjudul, banner peran — 3×. Nama asli user dengan nama depan pendek akan selalu terlihat seperti bug.
Kenapa slop: impeccable Operate scanability; copy mengulang = hierarki gagal.
Perbaikan: topbar 1 baris: logo mark + "ESS" + kanan search/bell/avatar; sapaan pakai nama lengkap atau tanpa nama ("Selamat malam"); hapus subjudul "Masuk sebagai…"; role+plant hanya di popover avatar.

### F-34 MAYOR — Bottomnav: FAB emas di biru + label hilang + dot
Bukti: FAB lingkaran biru ikon `+` emas tanpa label (label "Input" di-`display:none` lapis CSS ketiga), menonjol -26px menutupi konten; nav aktif dot emas 4px; "More" Inggris.
Kenapa slop: referensi FAB teal ikon petir dengan label di bawah nav rata; ESS meniru bentuk tapi menghilangkan label sehingga tombol terpenting tidak bernama (aria-label ada, visual tidak).
Perbaikan: FAB 56px ikon putih + label "Input" 12px di bawahnya di dalam bar; atau bar rata 64px tanpa tonjolan. "More" → "Lainnya".

### F-35 MINOR — Ikon duplikat/bertukar arti
Bukti: POC = ikon box (sama dengan Spare parts di More); Sparepart nav = wrench; Kalibrasi = clock (sama dengan Preventive terkunci) tapi di More Kalibrasi = check-circle; Work orders = ikon audit; Handover = swap (sama dengan Keluar); Utility nav = gauge, di More = zap.
Kenapa slop: impeccable "Icons are drawn… in one consistent stroke and weight" + satu ikon satu arti; UI Designer konsistensi komponen.
Perbaikan: peta ikon tunggal: Beranda home, Utility gauge, POC chart, Sparepart box, Laporan file-text, Kalibrasi check-circle, Pengguna users, Import download, Pengaturan sliders, Audit list. Pakai di nav+More+quick.

### F-36 MINOR — Placeholder "Contoh:" di semua field + nilai contoh menipu
Bukti: "Contoh: 1.010" di WBP, LWBP, Air (angka yang sama, kebetulan sama dengan angka sebelumnya); "Contoh: 100.676" POC; "Contoh: 20.737,33" baseline; placeholder terpotong di Pengaturan "Contoh: ekspor ORS 11 Des 2026, d…".
Kenapa slop: impeccable contrast placeholder + copy; contoh yang sama dengan data sebelumnya mengundang salah isi (operator bisa mengira sudah terisi).
Perbaikan: placeholder format saja ("0,00") atau kosong; angka sebelumnya sudah tampil sebagai hint di bawah field.

### F-37 MINOR — Format tanggal/waktu native AS
Bukti: `12/12/2026`, `11:40 PM` di form Utility/POC/Sparepart/Laporan. User Indonesia, plant 24 jam.
Perbaikan: tampilkan `12 Des 2026` dan `23.40` (input tetap native di belakang, atau text input terformat). Minimal `lang="id"` di html agar picker native berbahasa Indonesia.

### F-38 MAYOR — Beranda mengulang "belum diisi" 9×
Bukti: pill "Isian belum lengkap", KPI "Meter belum lengkap", KPI POC "Belum diisi", utility box "Belum diisi" ×3 + "WBP — | LWBP — Belum diisi", Perlu perhatian "4 meter belum diisi", Status hari ini "Belum lengkap"+"Belum diisi". Satu fakta, sembilan pengulangan, satu layar.
Kenapa slop: hierarki informasi gagal; impeccable Operate scanability.
Perbaikan: satu seksi "Belum diisi hari ini" berisi daftar meter + tombol Isi; hapus Perlu perhatian ATAU Status hari ini (keduanya menyampaikan hal sama); utility box tanpa label "Belum diisi" per kotak (angka em-dash cukup).

### F-39 MAYOR — Status mengarang: "Tercatat", "Beres", pill hijau untuk nol
Bukti: Biaya Sparepart pill "Tercatat" padahal Rp0 dan budget belum ditetapkan; Status Sparepart "Beres — Tidak ada antrean persetujuan" untuk operator yang memang tidak menyetujui; KPI stok kosong 0 chip hijau.
Kenapa slop: hallmark Floor 8 semangatnya "Never an invented metric"; status yang selalu hijau melatih user mengabaikan status.
Perbaikan: pill hanya bila ada keadaan yang perlu dibedakan; Rp0 tanpa budget = tanpa pill.

### F-40 MINOR — Label uppercase tracked menyebar
Bukti: `.navgroup` desktop "OPERASIONAL/MONITORING/ADMINISTRATOR", `.sheet .group`, `.clabel` "KONSUMSI", `.ovtile .l` "BIAYA UTILITY HARI INI" membungkus 2 baris.
Kenapa slop: hallmark Floor 9; no-slop "Uppercase + letter-spacing labels everywhere".
Perbaikan: sentence case 12px semibold muted, tanpa letter-spacing.

### F-41 MAYOR — Desktop: sidebar mengambang, blok user di luar sidebar
Bukti: `admin-beranda-desktop.png` — sidebar kartu putih radius kanan 18px berhenti di tengah layar, nama user + tombol Keluar berada di bawah sidebar di atas latar abu-abu, terlepas dari panelnya. Logo sidebar kecil + tombol collapse chevron tanpa label.
Kenapa slop: no-slop "Sidebar: 240–260px fixed, solid background, 1px border-right. No floating shells, no rounded outer corners"; banned "Floating detached sidebar with rounded outer shell".
Perbaikan: sidebar full-height 248px, border-right 1px, radius 0, blok user di dalam bawah sidebar.

### F-42 MAYOR — Desktop: grid kartu menyisakan lubang + kolom sempit
Bukti: Biaya Sparepart span 7 dengan separuh kanan kosong (`operator-beranda-desktop.png`); Perlu perhatian + Status hari ini terjepit kolom sempit teks membungkus per kata ("Perlu / perhatia…"); Overview tile ke-5 yatim di baris sendiri (`admin-beranda-desktop.png`).
Kenapa slop: layout desktop adalah mobile yang diregangkan, bukan dirancang; impeccable "responsive composition".
Perbaikan: desktop grid eksplisit per seksi; tile overview 5 kolom atau 3+2 rata; kartu status span penuh di bawah.

### F-43 MAYOR — Chart desktop label terpotong
Bukti: `admin-beranda-desktop.png` sumbu x "12 De…" terpotong kanan, label batang "Rp3,4…" terpotong, label "Rata-rata Rp4,09 jt" menimpa gridline. Chart 30 hari dengan data 4 hari = 26 batang kosong, ruang kosong 70% chart.
Kenapa slop: impeccable "fix what overflows"; no-slop fake chart.
Perbaikan: padding kanan chart 24px, label terakhir anchor end; rentang chart mengikuti data tersedia (7 hari bila data <14 hari).

### F-44 MINOR — Chart mobile caption menjelaskan chart, bukan data
Bukti: "Batang emas = hari ini. Garis emas putus-putus = rata-rata hari berdata Rp4,09 jt. Tertinggi 9 Des Rp5,53 jt. Arahkan/ketuk batang untuk nilai persis." 4 baris caption untuk chart 7 batang yang labelnya sudah terbaca.
Perbaikan: caption maks 1 baris: "Emas = hari ini · rata-rata Rp4,09 jt".

### F-45 MAYOR — Tabel laporan: baris Rp0 + kolom POC em-dash permanen
Bukti: `operator-laporan-390.png` 3 baris Rp0, kolom POC "—" semua, total row tint; tombol CSV/Excel/PDF/Cetak 4 tombol sama rata tanpa hierarki (`admin-laporan-desktop.png`).
Kenapa slop: kepadatan data rendah disajikan sebagai tabel penuh; impeccable Operate.
Perbaikan: sembunyikan hari tanpa data atau gabung "6–8 Des: belum ada data"; satu tombol utama "Unduh Excel", sisanya menu/teks.

### F-46 MAYOR — Pengguna: kartu user raksasa, aksi destruktif menonjol
Bukti: `admin-pengguna-390.png` tiap user kartu ±150px berisi nama, NIK·role, pill Aktif, tombol Reset + Nonaktifkan (merah muda) selalu terlihat. 8 user = scroll ±1.200px untuk daftar sederhana. Tidak ada search.
Perbaikan: baris 56px: nama + NIK·role + status teks; aksi di menu ⋯ per baris; Nonaktifkan konfirmasi dialog, bukan tombol merah permanen.

### F-47 MINOR — Import: tabel format jadi paragraf
Bukti: `admin-import-390.png` kolom "Kolom (pemisah titik koma)" berisi paragraf membungkus 8 baris per jenis.
Perbaikan: contoh header dalam `<code>` 1 baris yang bisa disalin + tombol unduh template (sudah ada?) sebagai aksi utama.

### F-48 MINOR — Pengaturan: baseline terkubur di bawah penjelasan
Bukti: subjudul rumus 3 baris + kartu di dalam kartu + hint berulang "Angka meter pertama yang diisi menjadi baseline" disebut 2×.
Perbaikan: hapus subjudul rumus; satu hint.

### F-49 MINOR — Audit log bahasa mesin
Bukti: F-23. Juga "oleh 900001" NIK mentah di riwayat utility, bukan nama.
Perbaikan: tampilkan nama; NIK sebagai teks sekunder bila perlu.

### F-50 MINOR — Kalibrasi: dua kartu kosong + "Muat ulang" tanpa guna
Bukti: `operator-kalibrasi-390.png` — penjelasan 4 baris soal 154 alat yang belum terimport ditampilkan ke operator yang tidak bisa mengimport.
Perbaikan: untuk non-admin 1 baris "Jadwal kalibrasi belum tersedia"; penjelasan import hanya untuk admin + tombol Import.

### F-51 MINOR — Warna literal di luar token
Bukti: `.usec.blue{border-left-color:#2E7FD9}`, `.usec.red{#E0653A}` (oranye baru, bukan token), `color:#fff` seg3, print `#999/#333/#bbb`, splash `#F5F5F4/#101216`.
Kenapa slop: hallmark Floor 1.
Perbaikan: token `--meter-air`, `--meter-gas` di `:root`; semua literal pindah ke token.

### F-52 MAYOR — Font input Arial + mono generik
Bukti: probe computed-style: Arial 16px ×58 elemen (input/select/textarea tidak mewarisi font body), monospace generik ×8. Tiga font dimuat (Inter, Space Grotesk, JetBrains Mono) tapi field — elemen yang paling sering dibaca operator — tampil Arial.
Kenapa slop: no-slop banned Arial; hallmark Floor 1 font lewat token.
Perbaikan: `input,select,textarea,button{font-family:var(--font-body)}`.

### F-53 MINOR — Skala tipografi liar
Bukti: probe ukuran terpakai 12/14/15/16/17/20/21/22/24/26/28px, bobot 400/500/600/700/800 semua dipakai; `--t-xs` dan `--t-sm` sama-sama 12px (token duplikat); judul Space Grotesk tapi angka KPI Inter 800 — dua suara display bertabrakan.
Kenapa slop: UI Designer typography scale 12/14/16/18/20/24/30.
Perbaikan: skala 12/13/14/16/20/24; bobot 400/600/700; angka besar satu font (Inter tabular atau Space Grotesk, pilih satu).

### F-54 MINOR — Border-left 4px berwarna di seksi utility
Bukti: `.usec{border-left:4px solid}` emas/biru/oranye/hijau.
Kenapa slop: impeccable Refuse "A bar down one side of a rounded box (a one-sided border…) any colour or state".
Perbaikan: chip ikon berwarna (sudah ada) cukup; border keliling 1px seragam. (Referensi memang punya aksen kiri — tapi di referensi aksen itu tipis dan seksi tidak juga ber-shadow; di ESS border+shadow+chip = tiga penanda untuk satu hal.)

### F-55 MINOR — Quick action: kartu besar untuk 2 aksi + 1 terkunci
Bukti: `operator-quick-action-390.png` grid 2 kolom kartu min-height 112px, chip ikon, judul, deskripsi; operator hanya 2 aksi + scan terkunci.
Kenapa slop: impeccable "Same-size cards of icon plus heading plus text"; F-21 copy.
Perbaikan: daftar baris 56px ikon+label; hapus scan terkunci dan paragraf penjelasan.

### F-56 MINOR — Popover search/bell/avatar tidak konsisten
Bukti: `mgmt-searchBtn.png`, `mgmt-bellBtn.png`, `mgmt-profileBtn.png` — popover `.pop` radius 18 shadow 40px blur, judul 16px; bell isinya duplikat kartu Perlu perhatian; search tanpa hasil/empty state yang jelas.
Perbaikan: satu komponen popover radius 12 shadow ringan; bell hanya bila isinya beda dari Beranda, kalau sama hapus bell.

### F-57 MINOR — Management tetap disodori form Utility nonaktif
Bukti: probe — role Management membuka Utility: 5 input meter `disabled`, tanggal/waktu tetap aktif, tombol simpan tetap ada. Banner bilang "tanpa input data" tapi layarnya form input.
Kenapa slop: UX Architect information architecture per role; impeccable states disabled harus jelas alasannya.
Perbaikan: Management di Utility = tampilan baca (angka hari ini + tren), bukan form mati. Sama untuk POC/Sparepart.

### F-58 MINOR — Login: logo raksasa, versi + plant di footer
Bukti: `login-390.png` logo lebar ±300px mendominasi, "ESS v1.1.0 · Plant Banjarmasin" di bawah kartu.
Kenapa slop: heading raksasa versi logo; versi aplikasi tidak dibutuhkan operator di layar login.
Perbaikan: logo maks 180px; versi pindah ke popover avatar/pengaturan.

## Yang BUKAN slop (jujur, jangan dibongkar)

- Tidak ada gradien, glassmorphism, blob. Palet biru #00268C/emas konsisten, merah tren benar di utility box.
- Token warna/spacing/radius ada di `:root` — fondasinya ada, yang rusak disiplin pemakaiannya.
- Ikon SVG stroke konsisten 2px (arti ikon yang duplikat, bukan gaya gambarnya).
- Fokus `:focus-visible` ada, `prefers-reduced-motion` dihormati, tabular-nums untuk angka, label form di atas field.
- Chart batang 7 hari labelnya terbaca dan jujur (tidak mengarang data).

## Urutan perbaikan yang disarankan

1. F-24 bersihkan CSS jadi satu lapis (prasyarat; tanpa ini semua perbaikan jadi tambalan keempat).
2. F-01 hapus splash, F-02 hapus kicker, F-21 hapus copy tutorial/banner/scan terkunci, F-33 identitas 1× — empat penghapusan, dampak terbesar, risiko terkecil.
3. F-29/F-38/F-13 kepadatan Beranda: KPI label pendek, satu seksi belum-diisi, ring/chart kosong dihapus.
4. F-05 daftar tanpa kartu-bersarang (riwayat, pengguna, stok, meter, overview).
5. F-07/F-08/F-09/F-10 turunkan pill/radius/shadow/animasi ke skala no-slop (dalam waiver clay: clay padat, bukan clay balon).
6. F-23 bahasa Indonesia menyeluruh + audit log manusia; F-52 font input; F-19 kontras muted.
7. F-41/F-42/F-43 desktop: sidebar full-height, grid tanpa lubang, label chart tidak terpotong.
8. Sisanya Minor dalam satu sapuan komponen.

## Bukti

- Screenshot: `qa/slop-audit/before/` (86 file). Kunci: `login-390.png`, `login-splash-390.png`, `operator-beranda-390-viewport.png`, `operator-utility-390.png`, `operator-more-sheet-390.png`, `operator-quick-action-390.png`, `admin-pengguna-390.png`, `admin-audit-390.png`, `admin-beranda-desktop.png`, `operator-beranda-desktop.png`, `management-beranda-390.png`, `spv/shiftleader/sparepart-beranda-390.png`.
- Probe computed-style (admin, DOM penuh): radius 999px ×55, 18px ×42, 14px ×35, 12px ×178; Arial 16px ×58; ukuran font 11 nilai; shadow blur maks 40px; gradien 0.
- Kontras terhitung: muted/bg 4,27:1 (gagal AA), muted/kartu 4,76:1, gold-ink/soft 5,9:1, emas/primary 6,7:1.
- Staging audit port 3331 dari salinan data; `main.go` tidak diubah; tidak ada deploy.
