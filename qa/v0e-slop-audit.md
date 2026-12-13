# Audit Slop ESS Go v0d → Spesifikasi Perbaikan v0e

- Tanggal: 12 Des 2026. Peran: UI Designer + UX Architect (agency-agents `design/design-ui-designer.md`, `design/design-ux-architect.md`).
- Objek: `const htmlPage` di `main.go:157–1092` (CSS `main.go:164–428`, markup `430–622`, JS render `623–1079`), live v0d.
- Bukti visual: `qa/v0d-{login,beranda,utility,poc,sparepart,laporan}-390.png`, `v0d-beranda-390-full.png`, `v0d-beranda-desktop.png`. Referensi bahasa desain: `~/workspace/user/files/208280_0_m9nh.webp` (v0 claymorphism).
- Aturan terkunci owner (tidak dinegosiasi di audit ini): claymorphism seperti v0; biru tua `#0A2A8F` primary; emas `#E9B44C` aksen; merah HANYA panah tren.
- **Waiver tercatat:** hallmark Floor #9/#11 dan no-slop-ui melarang eyebrow tracked-capitals, radius 20px+, pill, shadow dramatis, dan kartu-di-dalam-kartu. Clay + struktur v0 adalah perintah eksplisit owner, jadi larangan itu **tidak** dipakai untuk menghapus clay/kicker/kotak-utility. Yang dipakai dari skill tersebut adalah aturan konsistensinya: token tunggal, satu radius per tingkat nesting, tanpa literal warna di luar `:root`, tanpa `transition:all`, hierarki terbaca, copy fungsional. Impeccable: *"The brief wins. Honor pinned aesthetics…"* dan mode **Operate** (scanability + konsistensi di atas ekspresi).
- Catatan akar masalah: spesifikasi di `qa/v0d-design-review.md:163–199` (kicker bukan tracked-capitals, `.ubox` pastel tanpa border, radius bertingkat 24→20→18→16→14) **tidak terimplementasi** di `main.go` v0d — kicker masih uppercase tracked (`main.go:234`), ubox putih-di-atas-putih berborder (`main.go:257`), radius menyebar. Sebagian slop di bawah adalah selisih spec↔kode itu.

## Diagnosis satu kalimat

Beranda sudah clay, tetapi sistemnya belum ada: 10 ukuran font, 6 radius, kartu layar form menempel tanpa jarak, teks penting terpotong ellipsis di kotak Utility, keadaan kosong mengisi mayoritas Beranda, dan layar Utility/POC/Sparepart/Laporan masih form polos generik yang ditaruh di dalam cangkang clay — sehingga keseluruhan terbaca "template AI", bukan produk plant yang dirancang.

## Token wajib v0e (ganti, bukan tambah)

Frontend wajib mengganti blok `:root` (`main.go:174–189`) menjadi token berikut dan menghapus semua nilai literal di luar blok ini. Tidak ada ukuran/radius/spacing baru di luar daftar ini.

```css
:root{
  --bg:#E9EDF6; --card:#FDFEFE; --ink:#1A1D21; --muted:#5B6570; --line:#DCE5E8;
  --surface:#E1E8F5; --field:#F4F6FC;
  --primary:#0A2A8F; --primary-dark:#061D66; --primary-ink:#FFFFFF;
  --gold:#E9B44C; --gold-soft:#FBF0D3; --gold-ink:#7A5510; --trend-red:#E30613;
  --accent-soft:#E3E9FA; --accent-ink:#0A2A8F;
  --success:#1E7A46; --success-ink:#14532F; --success-soft:#E4F2E9;
  --warning:#B7791F; --warning-ink:#6B4A00; --warning-soft:#FBF3DC;
  --danger:#B3261E; --danger-ink:#8F1D16; --danger-soft:#FBECEA;
  /* tipografi: 6 ukuran saja, 3 berat saja (800 hanya logo .mark) */
  --t-xs:11px; --t-sm:12px; --t-body:14px; --t-title:16px; --t-page:20px; --t-hero:24px;
  /* radius: satu per tingkat nesting */
  --r-card:24px; --r-inner:18px; --r-field:14px; --r-chip:999px;
  /* spacing: kelipatan 4 */
  --s-1:4px; --s-2:8px; --s-3:12px; --s-4:16px; --s-6:24px;
  --clay:8px 10px 22px rgba(110,132,143,.20),-6px -6px 16px rgba(255,255,255,.85),inset 2px 2px 4px rgba(255,255,255,.95),inset -3px -4px 7px rgba(110,132,143,.13);
  --clay-sm:5px 6px 13px rgba(110,132,143,.17),-4px -4px 10px rgba(255,255,255,.85),inset 2px 2px 3px rgba(255,255,255,.95),inset -2px -3px 5px rgba(110,132,143,.12);
  --clay-in:inset 3px 3px 7px rgba(110,132,143,.16),inset -3px -3px 7px rgba(255,255,255,.95),2px 3px 7px rgba(110,132,143,.08);
  --clay-primary:6px 8px 18px rgba(10,42,143,.30),-4px -4px 10px rgba(255,255,255,.55),inset 2px 2px 4px rgba(255,255,255,.45),inset -3px -4px 7px rgba(4,18,74,.38);
  color-scheme:light;
}
```

Perubahan dari v0d: `--muted` `#66707A`→`#5B6570` (kontras di atas `--bg` naik dari 4,3:1 ke ≥4,5:1 untuk teks kecil footer/subjudul); `--r/--r-sm` dihapus diganti 4 token radius; token tipe/spacing baru. Semua `font-size` 10/12.5/13/13.5/15px dan `border-radius` 16/20/28/99px di CSS wajib dipetakan ke token terdekat (rincian per temuan).

---

## Temuan (urut dari paling merusak kesan profesional)

### S-01 — Beranda: teks kotak Utility terpotong ellipsis di semua keadaan
- Layar/elemen: Beranda, 4 `.ubox` (`main.go:256–262`, render `845–869`).
- Masalah: di `v0d-beranda-390.png` keempat kotak menampilkan `—`, `—`, `Belum ada …`, bar kosong, `Tarif Rp1.0…` — lima baris, tiga di antaranya tidak membawa informasi. Di desktop (`v0d-beranda-desktop.png`) meta tetap terpotong: `Reading 2…`. Penyebab: `.ubox-sub/.ubox-meta{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}` pada font 10px (`main.go:261–262`) menampung kalimat panjang dari `main.go:853–854,858` ("Belum ada input hari ini", "Tarif Rp…/kWh · Batas harian …"). Ini slop paling terlihat: data utama produk tidak terbaca.
- Perbaikan persis:
  - Hapus baris sub dan meta dari kotak. Struktur kotak menjadi 4 baris saja: nama → nilai+satuan → tren → bar. Tarif/batas/reading pindah ke layar Utility (sudah ada di `.mcard-meta`, `main.go:947`).
  - Keadaan belum diisi: nilai `—` diganti teks `Belum diisi` (`font-size:var(--t-sm);font-weight:600;color:var(--warning-ink)`), tren dan bar disembunyikan (`display:none`), kotak diberi latar `var(--warning-soft)`. Tidak ada bar kosong, tidak ada ellipsis.
  - `.ubox{padding:10px 8px}`; `.ubox-name{font-size:var(--t-sm);font-weight:600}` (dari 10px/700); `.ubox-big{font-size:17px}` mobile, `var(--t-page)` desktop; `.utrend{font-size:var(--t-xs)}`. Hapus `nowrap/ellipsis` dari `.ubox-*`; tambahkan `min-height:96px` agar 4 kotak sama tinggi tanpa baris hantu.
  - `aria-label` tetap memuat kalimat lengkap (sudah ada via `tr.aria`, `main.go:864`).

### S-02 — Utility/POC/Sparepart/Laporan: kartu menempel tanpa jarak
- Layar/elemen: semua layar selain Beranda; `.card` (`main.go:230`), markup `520–616`.
- Masalah: jarak antar-kartu hanya ada di `.grid{gap:14px}` (`main.go:229`) yang hanya dipakai Beranda. Di layar lain kartu adalah saudara langsung tanpa margin — di `v0d-poc-390.png` dan `v0d-sparepart-390.png` kartu form dan kartu riwayat menempel, shadow clay menyatu jadi satu gumpalan putih. Ini inkonsistensi spacing paling kasat mata antar-layar.
- Perbaikan persis: `.screen{display:none}.screen.active{display:grid;gap:var(--s-4);align-content:start}` dan hapus ketergantungan pada `.grid` untuk jarak (`.grid{gap:var(--s-4)}` tetap untuk isi Beranda). `.alert{margin:0}` (sekarang `margin:0 0 14px`, `main.go:319`). Verifikasi: jarak visual antar-kartu = 16px di semua layar.

### S-03 — Desktop: konten terjebak kolom 480px, sidebar datar transparan
- Layar/elemen: ≥1024px; `main{max-width:480px}` (`main.go:222`), media desktop `main.go:390–427`, `.side` (`main.go:391`).
- Masalah: `v0d-beranda-desktop.png` menunjukkan kolom konten sempit di tengah-kanan, ±40% layar lavender kosong, semua kartu `grid-column:span 12` (`main.go:410–414`) sehingga grid 12 kolom tidak pernah dipakai, sidebar tanpa permukaan (teks melayang di latar), judul brand patah dua baris ("Engineering Smart / System"), dan chip tanggal menduplikasi tanggal di subjudul sapaan. Desktop terbaca sebagai mobile yang diperbesar — ciri slop.
- Perbaikan persis:
  - `main{max-width:480px}` hanya di bawah 1024px. Desktop: `main{max-width:960px;padding:24px 28px 40px}`.
  - Grid desktop: `.utilboxes{grid-column:span 12}`, `.costcard{span 7}`, `.statuscard{span 5}`, `.chartcard{span 7}`, `.queuecard{span 5}`, `.quickcard{span 12}`.
  - `.side{background:var(--card);border-radius:0 var(--r-card) var(--r-card) 0;box-shadow:var(--clay)}` — sidebar ikut bahasa clay, bukan transparan.
  - `.side .brand b{font-size:var(--t-body);white-space:normal}` dengan `.mark{width:36px;height:36px}` di sidebar agar "Engineering Smart System" muat ≤2 baris rapi; atau singkat menjadi "ESS" + subjudul "Plant Banjarmasin". Pilih yang kedua.
  - Hapus `.datechip` dari markup (`main.go:475`) dan CSS (`main.go:228,407`): tanggal sudah ada di `#todayLabel`. Satu fakta, satu tempat.

### S-04 — Beranda: keadaan kosong mendominasi, 6 kartu besar untuk ±3 fakta
- Layar/elemen: Beranda (`main.go:477–514`, render `878–914`).
- Masalah: `v0d-beranda-390-full.png`: kartu Biaya Sparepart berisi `Rp0`, `Rp0`, `Belum ditetapkan`, bar kosong, dan paragraf penjelasan 3 baris; kartu Tren berisi satu kalimat kosong; kartu Persetujuan berisi satu kalimat kosong; kartu Aksi Cepat menduplikasi bottom-nav + tombol Status. Mayoritas tinggi layar adalah wadah kosong — persis "kartu kosong mendominasi" dan pola metric-card-grid yang dilarang no-slop-ui/impeccable bila tanpa data.
- Perbaikan persis:
  - Kartu Tren dan Persetujuan: bila kosong, render sebagai satu baris ringkas di dalam kartu Status (bukan kartu sendiri), atau sembunyikan kartu (`hidden`) sampai ada data. Aturan: kartu hanya tampil bila punya ≥1 angka/baris nyata.
  - Biaya Sparepart: hapus progress bar kosong dan paragraf `main.go:882–883`. Tampilkan dua angka saja (`Menunggu`, `Disetujui`) sebagai `.kv`; bar hanya dirender bila budget ditetapkan. Kalimat "Progress muncul setelah…" dihapus permanen (lihat S-14).
  - Hapus kartu Aksi Cepat (`main.go:505–513`) seluruhnya: 4 tujuannya sudah ada di bottom-nav/sidebar dan tombol Isi/Lihat di Status. Beranda menjadi: sapaan → Utility → Status → Biaya Sparepart → (Tren/Persetujuan hanya bila berdata).

### S-05 — Laporan: tabel kaku, tanggal & angka patah dua baris, kolom Total duplikat
- Layar/elemen: Laporan, `table.rep` (`main.go:342–347`, render `988–991`), juga tabel Stok material (`1006–1008`).
- Masalah: `v0d-laporan-390.png`: kolom Tanggal patah ("10 Des / 2026"), `100.000 pcs` patah, baris total patah, hairline datar di dalam kartu clay, dan kolom **Total identik** dengan Biaya utility di setiap baris plus catatan permintaan maaf di bawahnya (`main.go:602`). Tabel 5 kolom Stok material akan lebih sempit lagi.
- Perbaikan persis:
  - Hapus kolom Total dari tabel dan CSV (`main.go:988–991,1067`) sampai Good Issue punya tanggal; hapus catatan `main.go:602`. Tiga kolom: Tanggal | Biaya utility | POC.
  - Tanggal ringkas satu baris: format `12 Des` (tahun hanya di judul kartu "Biaya per hari — Des 2026"), `white-space:nowrap` pada `td:first-child`.
  - `table.rep{font-size:var(--t-body)}`, `th{font-size:var(--t-xs);font-weight:600;color:var(--muted);text-transform:none;letter-spacing:0;padding:0 8px 8px}`, `td{padding:10px 8px}`, angka `text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap`, satuan pcs dipindah ke header (`POC (pcs)`) agar sel hanya angka.
  - Baris total: `background:var(--field);border-radius:var(--r-field)` pada sel pertama/terakhir, bukan hanya bold + hairline.
  - Stok material: ganti tabel 5 kolom menjadi daftar `.row` (nama+kode di kiri, stok+harga di kanan) memakai pola riwayat yang sudah ada (`main.go:330–334`).

### S-06 — Layar form: form polos generik, tombol tidak seragam, ruang mati
- Layar/elemen: Utility/POC/Sparepart/Laporan form (`main.go:520–616`), `.btn` (`main.go:243`), `.actions` (`main.go:250`).
- Masalah: satu kartu putih besar berisi tumpukan label+input tanpa pengelompokan, lalu tombol lebar-seadanya rata kiri ("Simpan POC" pendek, "Kirim permintaan" panjang, "Pratinjau"+"Simpan reading" tak sama lebar) dengan ruang putih mati di kanan dan di bawah. Tidak ada ikon, tidak ada ringkasan konteks — form ini bisa milik aplikasi apa pun.
- Perbaikan persis:
  - `.actions{display:grid;grid-template-columns:1fr 1fr;gap:var(--s-2)}` bila dua tombol (Utility); satu tombol = `width:100%` (`.btn.block`) di semua form. Tinggi tombol 48px seragam.
  - Setiap kartu form diawali kepala kartu yang sama dengan Beranda: kicker kalimat biasa + judul + sub satu baris (lihat S-09), mis. Utility: "Input harian / Reading meter / Pratinjau dulu, baru simpan." Judul halaman `.page-head` lalu dihapus agar tidak dobel (S-09).
  - Kelompokkan field dengan jarak: `.field{margin:0 0 var(--s-4)}`, label `font-size:var(--t-sm);font-weight:600;margin:0 0 6px`. Info-line di bawah select menjadi chip ringkas: `display:inline-flex;background:var(--accent-soft);color:var(--accent-ink);border-radius:var(--r-chip);padding:4px 10px;font-size:var(--t-sm);margin-top:8px`.

### S-07 — Tipografi: 10 ukuran, semua judul 700, sapaan berat
- Layar/elemen: global (`main.go:192,226,231–234,237–238,274–283,311–318`).
- Masalah: ukuran terpakai 10/11/12/12.5/13/13.5/14/15/16/20px; berat 500/600/700/800 campur tanpa sistem. Sapaan 20px/700 dan semua h2/h3 700 membuat hierarki datar-keras, berlawanan dengan referensi v0 (sapaan ringan, label kecil tenang, angka yang menonjol). Input 16px melawan label 13px dan body 14px.
- Perbaikan persis (pemetaan wajib):
  - Sapaan `.head h1{font-size:var(--t-hero);font-weight:600;letter-spacing:-.01em}`; `.page-head h2` dihapus (S-06/S-09).
  - `.card h2{font-size:var(--t-title);font-weight:600}`, `.card h3` disamakan ke h2 (semua kepala kartu satu gaya; ganti markup h3→h2 di `544,548,554,569,591,592,598,606`).
  - Body/kv/row/tabel `var(--t-body)`; sub/meta/caption/info `var(--t-sm)`; kicker/pill/nav-label `var(--t-xs)`. Hapus 12.5/13.5/15px di mana pun (`.login-brand span`, `.info-line`, `.msg`, `.logout`, `.total-row`).
  - Berat: 400 teks, 600 label/judul/angka penting, 700 hanya angka besar `.ubox-big/.mcard-big` dan tombol primary. `.mark` tetap 800.
  - Input tetap 16px (mencegah zoom iOS) tetapi label naik ke `var(--t-sm)`/600 sehingga lompatan terbaca disengaja.

### S-08 — Radius & permukaan tidak konsisten; putih-di-atas-putih
- Layar/elemen: global (`main.go:183,197,206–210,217,230,243,257,283,288,311,349,354–358`).
- Masalah: radius terpakai 14/16/18(komentar)/20/24/28/99/999px. `.ubox` dan `.quick button` putih `#FDFEFE` di atas kartu putih yang sama, dibedakan hanya border putih 80% + shadow — terbaca kotor, bukan clay bertingkat seperti v0 (mini-kartu pastel di atas nampan). `.mcard` radius 20 vs `.card` 24 tanpa alasan; login 28; topbar 20; bottomnav 24.
- Perbaikan persis: petakan semua ke token S-Token: kartu/login/topbar/bottomnav `var(--r-card)`; ubox/mcard/quick/btn `var(--r-inner)`; input/select/msg/alert/preview `var(--r-field)`; pill/progress/badge `var(--r-chip)`. `.ubox,.quick button{background:var(--field);border:0}` (pastel di atas nampan putih, sesuai spec v0d yang tak terimplementasi); `.btn.secondary{background:var(--field);border:0}`. Border `1px solid rgba(255,255,255,.8)` dihapus dari semua permukaan clay (shadow sudah membentuk tepi); dipertahankan hanya pada `.mcard[aria-pressed=true]` sebagai ring `box-shadow:var(--clay),0 0 0 2px var(--primary)`.

### S-09 — Kepala kartu tiga lapis berulang & tidak konsisten antar-layar
- Layar/elemen: Beranda kicker+h2+sub (`main.go:479–506,234`), layar lain h3 telanjang (`544–606`), `.page-head` (`237–239`).
- Masalah: "UTILITY / Utility hari ini / Pemakaian hari ini terhadap batas harian" mengulang kata yang sama tiga kali; enam kartu Beranda memakai pola yang sama persis (ritme template). Layar lain tidak punya pola itu sama sekali, jadi produk terasa dibuat dua orang.
- Perbaikan persis:
  - `.kicker{font-size:var(--t-xs);font-weight:600;letter-spacing:0;text-transform:none;color:var(--muted)}` (kalimat biasa — sesuai spec v0d `qa/v0d-design-review.md:163` dan hallmark Floor #9; clay tetap dari permukaan, bukan dari huruf kapital).
  - Satu kepala kartu = judul + maksimal satu sub yang menambah informasi. Hapus kicker yang mengulang judul (Utility, Sparepart, Tren, Jalan pintas); pertahankan hanya bila beda makna (mis. "Persetujuan" → judul "Good Issue menunggu" cukup sendiri). Hasil: kebanyakan kartu tinggal h2+sub.
  - Terapkan kepala yang sama di semua kartu semua layar; hapus `.page-head/.page-sub` dan ganti dengan kepala kartu pertama di tiap layar.

### S-10 — Warna liar: merah di luar panah tren, hijau/amber pelangi, literal hex
- Layar/elemen: `.bar.red/.amber/.green` (`main.go:290`), `.alert` (`319`), garis batas grafik (`772–773`), meta suspect (`863`), SVG literal (`747,751–754,774–775`), inline style (`1028–1029`).
- Masalah: owner menetapkan merah hanya panah tren, tetapi merah muncul sebagai pill bahaya, alert, garis batas putus-putus + labelnya, dan teks "Perlu dicek". `.bar.red` sebenarnya biru primary (nama menyesatkan), `.bar.amber` literal `#EDB333` di luar token (melanggar hallmark Floor #1), progress hijau/amber/biru berganti makna. Warna SVG ditulis literal di JS.
- Perbaikan persis:
  - Ganti nama kelas: `.bar.normal{background:var(--primary)} .bar.near{background:var(--gold)} .bar.over{background:var(--trend-red)}` — merah hanya untuk lewat-batas dan panah tren (dua sinyal bahaya yang sama; bila owner mau merah murni panah, `.bar.over` memakai `var(--gold)` + pill teks "Lewat batas"). Keputusan default audit: merah = sinyal bahaya tunggal yang konsisten, bukan dekorasi.
  - Garis batas grafik: `stroke:var(--gold)` putus-putus + label `fill:var(--gold-ink)`; caption diperbarui ("Garis emas putus-putus = batas harian…", `main.go:546`).
  - Semua hex di JS/SVG diganti konstanta token yang dibaca dari CSS: `var C={primary:'#0A2A8F',gold:'#E9B44C',ink:'#1A1D21',muted:'#5B6570',line:'#DCE5E8'}` dideklarasikan sekali di atas `barChart` (`main.go:737`) dengan komentar "cermin token :root".
  - Inline style `main.go:1028–1029` → kelas `.note-danger{margin:10px 0 0;color:var(--danger-ink);font-size:var(--t-sm)}`.

### S-11 — Bottom-nav: tombol tengah tanpa label, ikon Utility tak terbaca, badge menimpa ikon
- Layar/elemen: `.bottomnav` (`main.go:354–361`, render `666–673`).
- Masalah: POC di tengah hanya ikon kubus tanpa label (pengguna baru harus menebak); ikon Utility berupa busur setengah yang terbaca seperti lengkungan kosong; badge angka menimpa ikon kunci Sparepart; label 11px; nav melayang menutupi isi di belakangnya (terlihat di screenshot penuh). Referensi v0 memang punya tombol tengah, tetapi item lain berlabel dan ikonnya jelas.
- Perbaikan persis:
  - Tombol tengah diberi label "POC" di bawah ikon seperti item lain: struktur sama, hanya latar primary + `margin-top:-18px`, `width:56px;height:56px;border-radius:var(--r-inner)`, label `font-size:var(--t-xs);color:#fff`.
  - Ikon Utility diganti gauge utuh (lingkaran + jarum) atau tetes+petir; stroke 2, ukuran 20px seragam semua ikon nav. Ikon quick-action dihapus bersama kartunya (S-04).
  - Badge: `top:2px;right:calc(50% - 20px)` + `border:2px solid var(--card)` agar tidak menyatu dengan ikon.
  - `main{padding-bottom:104px}` mobile agar baris terakhir tidak tertutup nav; label nav naik ke `var(--t-xs)`/600 (tetap) dengan `min-height:52px` target sentuh.

### S-12 — Topbar & brand berulang; "Keluar" tanpa affordance
- Layar/elemen: `.topbar` (`main.go:217,462–467`), `.logout` (`221`), login brand (`434–435`).
- Masalah: setiap layar membuka dengan pil clay besar berisi logo+nama aplikasi+peran+Keluar teks polos — ±76px tinggi sebelum isi, mengulang identitas yang sudah ada di nav, dan "Keluar" tidak terlihat bisa ditekan (tanpa latar/border/ikon).
- Perbaikan persis: topbar diringkas menjadi baris tanpa kartu: `background:transparent;box-shadow:none;border:0;padding:4px 2px;margin-bottom:var(--s-3)`, mark 32px, nama aplikasi `var(--t-body)`/600 satu baris, peran dihapus (sudah di sidebar/footer), "Keluar" menjadi `.btn secondary small` (`min-height:40px;padding:0 14px`). Sticky dipertahankan hanya bila tanpa latar clay (`position:sticky;top:0;background:var(--bg)`).

### S-13 — Login: akun demo + kata sandi terisi, ruang kosong, hierarki lemah
- Layar/elemen: Login (`main.go:204–213,432–449`).
- Masalah: `v0d-login-390.png` — kartu melayang di tengah lautan kosong, judul "Masuk" 16px hampir sama dengan label, email+kata sandi **sudah terisi** dari markup (`main.go:441,443`), dan hint memajang tiga akun demo. Untuk kesan profesional (dan keamanan) ini yang pertama harus hilang sebelum dipakai rutin.
- Perbaikan persis:
  - Hapus `value=` dari kedua input; ganti `placeholder="nama@perusahaan"` dan `placeholder="Kata sandi"`. Hapus `.hint` akun demo dari markup; bila demo masih perlu, tampilkan hanya di lingkungan demo lewat flag, bukan di HTML produksi.
  - `.login-card h2{font-size:var(--t-page);font-weight:600}`, sub `var(--t-sm)`, padding kartu `var(--s-6)`, radius `var(--r-card)`.
  - Tambahkan tombol lihat/sembunyi kata sandi (ikon mata 20px, target 44px, `aria-label`) di dalam field; `.login-screen{padding:var(--s-4)}` dan brand sejajar kiri dengan kartu (sudah) tetapi mark 44px.

### S-14 — Copy: Inggris teknis, kalimat minta maaf sistem, fakta dobel
- Layar/elemen: markup+JS (`main.go:438,484,519,532,574,602,662,724,833,853,883,914,965,986,1043`).
- Masalah: "Reading", "Good Issue", "Store Location 4000", "budget", "Progress", "Input", "vs", "OK", "LPG Usage", "Simpan reading", "0 dari 3 input selesai". Kalimat penjelasan kekurangan data dipajang ke pengguna ("Progress muncul setelah budget…", "Kolom Total sama dengan… karena…", "dihitung dari semua permintaan… karena tidak mencatat tanggal", "Batas harian belum ditetapkan — verifikasi ORS"). Tanggal tampil dobel (input `12/12/2026` + "Dipilih: 12 Des 2026"). Ini copy hasil generate, bukan bahasa produk.
- Perbaikan persis (bahasa-indonesia: kalimat lugas, istilah repo-natural dipertahankan hanya yang memang istilah plant):
  - `Reading` → `Angka meter`; "Simpan reading" → "Simpan angka meter"; "Reading harian per meter" → "Angka meter harian. Pratinjau dulu, baru simpan."; "Reading terakhir/sebelumnya/saat ini" → "Angka terakhir/sebelumnya/saat ini".
  - `Good Issue` dipertahankan (istilah ORS plant) tetapi `Store Location 4000` → `Gudang 4000`; `budget` → `anggaran`; `Progress` → `Kemajuan`; `input` (kata benda) → `isian` ("0 dari 3 isian selesai"); `vs` → `dibanding`; pill `OK` → `Normal`.
  - Hapus semua kalimat minta-maaf di atas dari UI; keterbatasan data dicatat di dokumentasi internal, bukan di layar operator. `limitNote` tanpa batas → tampilkan `Batas belum ditetapkan` saja (tanpa "verifikasi ORS").
  - Hapus baris "Dipilih: …" (`main.go:526,559,609` + `dateLabel` `1074–1076`); format tanggal input mengikuti locale perangkat, satu tampilan cukup.
  - Nama meter dari data ("LPG Usage", "Solar Usage") dipetakan di tampilan: `Gas LPG`, `Solar` (pola `HOME_METER_LABEL` `main.go:785` diperluas ke semua layar), tanpa mengubah data backend.

### S-15 — Format angka & uang tidak satu bahasa
- Layar/elemen: `rp/rpShort/rpJuta/rpRibu/rpTarif` (`main.go:629–633`), render POC/Beranda (`879–881,969`), input POC (`561–563`).
- Masalah: dalam satu produk tampil `Rp963.950`, `Rp35 ribu`, `Rp0 (0 permintaan)`, `100.000 pcs`, tetapi input menampilkan `100000` dan `2500` mentah; berat per pcs 2500 kg menghasilkan "setara 250.000 ton" tanpa peringatan kewajaran di ringkasan. Angka adalah isi utama ESS; ketidakseragaman format terbaca slop data.
- Perbaikan persis:
  - Satu format uang di layar: `rp()` penuh dengan pemisah ribuan. `rpShort/rpRibu` hanya untuk label grafik (ruang sempit) — hapus dari kv/ringkasan (`main.go:969` → `rp(per)`).
  - `Rp0 (0 permintaan)` → `Belum ada permintaan`; nilai nol pada kv ditampilkan `—` bila memang belum ada data, `Rp0` hanya bila nol adalah hasil hitung nyata.
  - Input angka besar diberi pemformatan saat blur (100.000) atau minimal `inputmode` + helper teks hasil format di bawah field; satuan selalu menempel pada angka (`100.000 pcs`, `50 kg`) dengan `tabular-nums`.

### S-16 — Elemen datar di dalam clay: garis keras, tabel hairline, pratinjau berborder biru
- Layar/elemen: `.preview{border-top:2px solid var(--primary)}` (`main.go:336`), divider `.check/.queue/.row li` (`273,322,330`), `.hint` border-top (`213`), `.sidefoot` (`400`).
- Masalah: garis lurus keras 2px biru di atas pratinjau (terlihat jelas di Utility/Laporan) dan hairline abu di semua daftar memotong bahasa clay yang serba lembut; daftar riwayat terbaca seperti tabel HTML lama di dalam kartu clay.
- Perbaikan persis:
  - `.preview{border:0;background:var(--field);border-radius:var(--r-inner);padding:var(--s-4);margin-top:var(--s-4)}` — pratinjau menjadi nampan pastel, bukan potongan bergaris.
  - Divider daftar: `border-top:1px solid var(--line)` dipertahankan hanya antar-baris (bukan di atas baris pertama — sudah), tetapi inset mengikuti padding kartu: `margin:0 2px` pada `li` agar garis tidak menyentuh tepi clay. Alternatif yang lebih clay: tiap baris riwayat menjadi chip `background:var(--field);border-radius:var(--r-field);padding:12px` dengan `gap:8px` antar-baris, tanpa garis sama sekali. Pilih chip untuk Riwayat (Utility/POC/Good Issue), garis inset untuk checklist/queue.
  - `.msg` diberi ikon status 16px (centang/seru) + `display:flex;gap:8px;align-items:flex-start;border-radius:var(--r-field);font-size:var(--t-sm)`; sekarang kotak pastel polos tanpa penanda selain warna.

### S-17 — Kontrol native bocor: panah select, ikon kalender, spinner angka
- Layar/elemen: `input,select` (`main.go:197`), markup form.
- Masalah: di screenshot, panah dropdown, ikon kalender, dan spinner naik-turun POC tampil gaya browser mentah di atas field clay — detail kecil yang langsung membocorkan "form HTML biasa".
- Perbaikan persis:
  - `select{appearance:none;background-image:url("data:image/svg+xml,…chevron…");background-repeat:no-repeat;background-position:right 14px center;background-size:16px;padding-right:40px}` dengan chevron stroke `var(--muted)`.
  - `input[type=number]::-webkit-outer-spin-button,input[type=number]::-webkit-inner-spin-button{-webkit-appearance:none;margin:0}` + `input[type=number]{-moz-appearance:textfield;appearance:textfield}`.
  - Ikon kalender: `input[type=date]::-webkit-calendar-picker-indicator{opacity:.55;cursor:pointer}` agar menyatu dengan palet.
  - Fokus: ganti `outline:2px solid` keras (`main.go:198`) menjadi `border-color:transparent;box-shadow:var(--clay-in),0 0 0 3px var(--accent-soft)`; `:focus-visible` global tetap untuk tombol/link.

### S-18 — Keadaan kosong membingungkan & tidak memberi jalan keluar
- Layar/elemen: `.empty` (`main.go:335`), render `738,763,869,907,914,965,1062`.
- Masalah: teks kosong rata kiri abu-abu di dalam kartu besar ("Grafik muncul setelah ada biaya minimal 2 hari.", "Tidak ada antrean persetujuan.", "Belum ada POC hari ini.") tanpa ikon, tanpa tindakan, dan sebagian menjelaskan cara kerja sistem alih-alih keadaan pengguna.
- Perbaikan persis: pola kosong tunggal `.empty{display:grid;justify-items:center;gap:6px;text-align:center;padding:var(--s-6) var(--s-4);color:var(--muted);font-size:var(--t-sm)}` + ikon garis 24px `var(--muted)` + satu kalimat keadaan + satu tombol tindakan bila relevan (mis. POC kosong → tombol "Isi POC hari ini" yang fokus ke field pcs; antrean kosong → tanpa tombol, kalimat "Tidak ada permintaan menunggu."). Kartu yang seluruhnya kosong mengikuti S-04 (ringkas/sembunyi).

### S-19 — Status & pill: makna warna campur, teks kecil, target sentuh link
- Layar/elemen: `.pill` (`main.go:283–287`), `.link{min-height:32px}` (`236`), `.state` (`275`), checklist (`892–902`).
- Masalah: pill "Belum lengkap/Belum diisi/Menunggu" semua amber yang sama padahal maknanya beda (belum dikerjakan vs menunggu orang lain); ikon checklist `!` untuk belum-isi terbaca sebagai error; link "Lihat semua/Proses" target 32px di bawah minimum 44px; pill + tombol Isi/Lihat bertumpuk dua baris membuat baris checklist tinggi dan timpang.
- Perbaikan persis:
  - Semantik tetap: belum dikerjakan = `warning-soft`; menunggu persetujuan = `accent-soft` (biru muda, bukan amber); selesai = `success-soft`; lewat batas/perlu dicek = `danger-soft`. `.pill.wait{background:var(--accent-soft);color:var(--accent-ink)}`.
  - Ikon belum-isi: lingkaran kosong (bukan `!`); `!` hanya untuk lewat batas.
  - `.link{min-height:44px;padding:0 4px;display:inline-flex;align-items:center}`.
  - Baris checklist satu baris aksi: pill di kanan atas sejajar judul, tombol di bawahnya hanya bila perlu tindakan (Isi); "Lihat" untuk yang selesai dihapus (seluruh baris menjadi tombol ke layar terkait, `cursor:pointer` + chevron 16px).

### S-20 — Grafik: batang datar tajam, tanpa skala, emas tanpa makna
- Layar/elemen: `barChart/trendChart` (`main.go:737–779`), `.chart/.days` (`292–296`).
- Masalah: batang radius 3px datar di dalam dunia clay radius besar; hari ini emas tanpa legenda; garis rata-rata putus-putus abu tanpa label; tidak ada nilai sumbu sehingga tinggi batang tidak bisa dibaca; label hari 11px.
- Perbaikan persis: batang `rx="8"`, lebar maks 34, warna `var(--primary)` dengan hari ini `var(--gold)` + label nilai di atasnya (sudah) + caption menyebut "Batang emas = hari ini". Garis rata-rata diberi label teks kecil "Rata-rata" di ujung kiri. Tren garis: titik `r="4"` isi putih stroke primary 2px (bukan emas penuh), area bawah garis `fill:var(--accent-soft);opacity:.5`. `.days{font-size:var(--t-xs)}` tetap, hari ini bold primary.

### S-21 — Motion & press state tidak merata
- Layar/elemen: motion (`main.go:363–386`), hover (`385–388`).
- Masalah: stagger hanya di Beranda; layar form muncul tanpa transisi isi; `.link/.logout/.meter-row` tanpa press state; hover mengubah border ubox ke `--line` (hampir tak terlihat). Owner meminta smooth/interaktif seperti v0/Code XR — sekarang terasa hanya di Beranda.
- Perbaikan persis: `.screen.active .card{animation:rise 280ms ease-out both}` dengan delay bertingkat `nth-child(2){40ms}(3){80ms}` dan penanda `.done` yang sama seperti stagger Beranda agar tidak berulang; press `transform:scale(.98)` ditambah ke `.link,.logout,.rowact button`; hover ubox/mcard: `box-shadow:var(--clay)` (naik satu tingkat), bukan border. Semua tetap transform/opacity, `prefers-reduced-motion` sudah benar (`main.go:202`).

### S-22 — Footer, judul dokumen, dan detail browser belum ikut desain
- Layar/elemen: `footer` (`main.go:362,617`), `<title>` (`162`), scrollbar/caret.
- Masalah: footer mengulang subjudul login persis ("ESS Plant Banjarmasin · Utility, POC, dan Sparepart harian.") di setiap layar; judul tab "ESS: Engineering Smart System" kaku. Impeccable craft-floor: permukaan browser (selection, caret, scrollbar, focus) adalah sinyal termurah bahwa halaman dirancang — selection sudah ditangani (`main.go:193`), sisanya belum.
- Perbaikan persis: footer dihapus di mobile (nav sudah menutup bawah), di desktop menjadi `ESS · Plant Banjarmasin` saja `var(--t-xs)`. `<title>ESS — Plant Banjarmasin</title>`. Tambah `input{caret-color:var(--primary)}` dan scrollbar tipis `::-webkit-scrollbar{width:10px}` thumb `var(--surface)` radius chip.

---

## Pemetaan skill → aturan → keputusan

| Kelompok perbaikan | Skill | Aturan spesifik | Keputusan di audit ini |
|---|---|---|---|
| Token tunggal, radius bertingkat (S-07, S-08, S-10) | hallmark | Floor #1 warna/font hanya lewat token `:root`; #11 satu radius per tingkat nesting; tanpa literal di luar token | Blok token wajib di atas; `#EDB333` dan hex SVG dihapus/dicerminkan; 4 radius saja |
| Kicker & kepala kartu (S-09) | hallmark + no-slop-ui | Floor #9 label bukan tracked-capitals; banned-patterns: eyebrow + uppercase letter-spacing di mana-mana | Kicker menjadi kalimat biasa 11px/600, dihapus bila mengulang judul; clay dipertahankan lewat permukaan (waiver tercatat) |
| Kartu kosong & duplikasi (S-04, S-18) | no-slop-ui + impeccable | Banned: metric-card grid sebagai default, dead space; craft-floor: kartu adalah wadah malas, kartu bersarang selalu salah, hero-metric template | Kartu tanpa data diringkas/disembunyikan; Aksi Cepat dihapus; ubox pastel di nampan sebagai pengecualian struktur v0 yang dimitigasi beda rona |
| Hierarki & tipografi (S-07, S-19) | impeccable (Operate) + UI Designer | Mode Operate: scanability & konsistensi di atas ekspresi; craft-floor: langkah ukuran/berat harus jelas, kontras ≥4,5:1 | 6 ukuran, 3 berat, sapaan 24/600, `--muted` digelapkan, target sentuh ≥44px |
| Spacing & layout desktop (S-02, S-03, S-06) | UX Architect + no-slop-ui | Fondasi CSS: skala spacing 4px, container capped & centred, grid yang benar-benar dipakai; spacing konsisten 4/8/12/16/24/32 | Gap kartu 16px semua layar; desktop 960px + grid 7/5; sidebar clay |
| Copy & bahasa (S-13, S-14, S-15) | bahasa-indonesia + impeccable clarify | Kalimat lugas repo-natural, hindari kalke/nominalisasi; kontrol menamai tindakannya, error menamai masalah + pemulihan | Reading→Angka meter, budget→anggaran, kalimat minta-maaf sistem dihapus, satu format uang |
| Keadaan & permukaan browser (S-16–S-18, S-20–S-22) | impeccable craft-floor | States: hover/disabled/loading/error/empty harus dirancang; browser surfaces ikut palet; shadow ber-offset lembut | Pola kosong tunggal + tindakan, kontrol native ditata, grafik berlegenda, caret/scrollbar/focus satu bahasa |
| Konsistensi komponen (S-06, S-11, S-12, S-19) | UI Designer | Design system first: komponen reusable, states lengkap, WCAG AA, touch target 44px | Satu kepala kartu, satu pola tombol (penuh/dua sama lebar), nav berlabel semua, semantik pill tetap |

## Urutan pengerjaan Frontend (satu batch, lalu screenshot ulang)

1. Token + pemetaan font/radius (S-07, S-08) — fondasi, menyentuh semua layar.
2. Gap kartu + kepala kartu tunggal + tombol seragam (S-02, S-06, S-09).
3. Beranda: ubox tanpa ellipsis + kartu kosong diringkas + Aksi Cepat dihapus (S-01, S-04).
4. Laporan: tabel 3 kolom + stok jadi daftar (S-05).
5. Desktop 960px + grid + sidebar clay (S-03).
6. Copy + format angka + login bersih (S-13, S-14, S-15).
7. Sisanya: nav, topbar, warna liar, permukaan datar, kontrol native, kosong, pill, grafik, motion, footer (S-10–S-12, S-16–S-22).

## Gerbang terima (QA Reality Checker)

- Screenshot 390px semua layar + desktop Beranda/Utility: tidak ada teks ellipsis (`…`) di mana pun; jarak antar-kartu 16px terlihat; tidak ada kartu yang isinya hanya kalimat kosong.
- `grep` CSS: tidak ada `font-size` di luar token, tidak ada hex di luar `:root` (kecuali cermin token JS `C`), tidak ada `border-radius` literal selain token.
- Semua target sentuh ≥44px; label nav lengkap termasuk POC; login tanpa value terisi dan tanpa hint demo.
- Merah hanya pada panah tren + sinyal lewat-batas; emas hanya aksen (logo, hari ini di grafik, garis batas, pill mendekati batas).
