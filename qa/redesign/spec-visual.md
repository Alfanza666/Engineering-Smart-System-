# Spesifikasi Visual ESS — Redesign IA & Visual (Fase Spesifikasi)

- **Tanggal:** 13 Des 2026 · **Basis:** ESS v1.7.2 · **Status:** spesifikasi, belum kode. Logika/angka/validasi dikunci (mandat owner).
- **Role:** UI Designer + Brand Guardian + Tipografi (agency-agents).
- **Mandat:** `~/workspace/user/files/Prompt_Redesign_IA_Visual_ESS_gabungan_5_drkh.md`
- **Referensi owner:** `~/workspace/user/files/209977_3_e246.png` — dibaca sebagai acuan hierarki & rasa (Soft Industrial Premium), **bukan** untuk disalin metrik, bahasa, warna teal, atau modulnya (CM/PM/WO di referensi tetap HOLD di ESS).

## 0. Pembacaan referensi owner (pola → keputusan ESS)

| Pola di referensi | Keputusan ESS |
|---|---|
| Sapaan + konteks plant + status operasional di kepala layar, satu fokus | Kepala Beranda: tanggal, sapaan nama, chip status shift/plant; di bawahnya **satu** indikator utama per role |
| Kartu putih di latar sangat pucat, bayangan lembut, radius besar konsisten | Diadopsi, radius dibatasi per tingkat kartu (§4), bukan 20px+ di semua elemen |
| Ikon berwarna khas per kartu di chip pastel berbeda | Diadopsi sebagai sistem ikon per modul (§6); hue chip diturunkan dari palet Sari Roti + status, bukan pelangi acak |
| Angka besar, label kecil di atas, delta kecil berwarna di bawah | Diadopsi jadi skala tipografi (§7); delta hanya bila datanya nyata |
| Kartu biaya: donut ringkas di tengah, angka realisasi & sisa mengapit, sparkline tipis | Diadopsi dan dirampingkan lebih jauh (§5) |
| Tab pil (Today/This Week/This Month) dengan pil aktif terisi | Diadopsi jadi komponen tab tunggal (§10) |
| Navigasi bawah 5 titik, aksi tengah menonjol (tombol lingkaran) | Input cepat = tombol tengah menonjol; hamburger dihapus (kritik auditor) |
| Foto plant memudar di kepala | **Tidak** memakai foto stok; konteks plant dibawa teks + pita brand (§11). Foto hanya bila aset plant asli dari owner |
| Warna teal dominan | **Ditolak**: dasar ESS adalah biru Sari Roti (§2) |

## 1. Prinsip visual (mengikat semua layar)

1. **Satu fokus per layar.** Satu elemen terbesar; sisanya jelas lebih kecil/ringan. Bila dua elemen sama besar, hierarki belum diputuskan.
2. **Putih adalah ruang, bukan sekadar latar kartu.** Napas spasi yang membedakan kelompok, bukan garis dan bukan kartu tambahan.
3. **Warna punya satu arti** (§2). Aksen kuning/merah adalah sinyal, bukan dekorasi.
4. **Kartu dibedakan bobotnya** menurut kepentingan (§4). Daftar panjang bukan tumpukan kartu.
5. **Tidak ada metrik karangan.** Keadaan kosong ditampilkan anggun (§8), bukan diisi angka contoh.
6. **Token dulu.** Tidak ada hex/font literal di komponen; semua lewat token semantik (§2, §7).

## 2. Token warna Sari Roti — peran tiap warna

Nilai dasar diambil dari token yang sudah hidup di kode ESS (`#00268C` biru, `#E30613` merah, keluarga kuning `#E9B44C/#F2CE84`, netral `#1D2C52/#52657C/#F2F5FA`, gelap `#0B1220`) — redesign menata **perannya**, bukan mengganti brand. Kontras di bawah **diukur** (WCAG relative luminance), bukan diperkirakan.

### 2.1 Peran (satu warna, satu arti)

| Warna | Peran tunggal | Dipakai untuk | Dilarang untuk |
|---|---|---|---|
| **Biru Sari Roti** `#00268C` | Dasar & aksi utama | Tombol primer (satu per layar), tab aktif, tautan, ikon modul netral, pita brand login, seri grafik utama | Latar layar penuh, teks keterangan kecil di atas abu |
| **Putih** `#FFFFFF` + latar pucat `#F2F5FA` | Ruang | Latar aplikasi pucat; permukaan kartu putih; ruang kosong antar kelompok | — |
| **Kuning** (teks `#B45309`, isian `#E9B44C`, latar lembut `#FBF0D3`) | Perhatian / penanda hari ini | Chip "perlu input", penanda hari ini di grafik, garis aksen brand tipis (3px), status menunggu | Tombol, dekorasi kartu, teks kuning terang di putih (kontras 1,89:1 — gagal) |
| **Merah** `#E30613` (latar lembut `#FBECEA`, teks di atasnya `#7A1F1A`) | Bahaya / kritis (+ mikro-aksen logo) | Stok habis kritis, kalibrasi lewat jatuh tempo, badge notifikasi, aksi Keluar/hapus, titik aksen logo | Aksen dekoratif, grafik seri kedua, tombol primer |
| **Hijau** (teks `#0F6B3A`, latar `#E4F2E9`) | Berhasil / dalam batas | Status tercatat, dalam anggaran, delta membaik | Ikon modul, dekorasi |
| **Netral tinta** `#1D2C52` / sekunder `#52657C` | Teks | Judul & angka (`#1D2C52`), keterangan (`#52657C`) | — |

**Anggaran aksen (Brand Guardian):** kuning + merah bersama ≤ ±5% luas permukaan layar mana pun. Bila sebuah layar terasa "berwarna", aksennya kebanyakan. Aksen harus **berulang dengan arti yang sama** di semua layar (kuning selalu perhatian/hari-ini; merah selalu bahaya) — tidak ada hue baru per layar.

### 2.2 Token semantik (komponen hanya mereferensi token ini)

```css
:root{
  --bg-app:#F2F5FA;            --bg-surface:#FFFFFF;      --bg-surface-2:#E8EEF7;
  --text-primary:#1D2C52;      --text-secondary:#52657C;  --border:#E2E9F2;
  --accent:#00268C;            --accent-soft:#E3E9FA;     --on-accent:#FFFFFF;
  --attention:#B45309;         --attention-fill:#E9B44C;  --attention-soft:#FBF0D3;
  --danger:#E30613;            --danger-soft:#FBECEA;     --danger-text:#7A1F1A;
  --success:#0F6B3A;           --success-soft:#E4F2E9;
}
[data-theme="dark"]{
  --bg-app:#0B1220;            --bg-surface:#131E33;      --bg-surface-2:#1B2A45;
  --text-primary:#E3E9FA;      --text-secondary:#B9CBF7;  --border:#24365A;
  --accent:#8FA8F0;            --accent-soft:#1B2A45;     --on-accent:#0B1220;
  --attention:#F2CE84;         --attention-fill:#E9B44C;  --attention-soft:#3A2F14;
  --danger:#FF8A80;            --danger-soft:#3A1712;     --danger-text:#FFB4AB;
  --success:#7BD8A4;           --success-soft:#123324;
}
```

Aturan token: primitif dinamai hue (`--blue-800`), semantik dinamai peran (`--accent`, `--danger-soft`); komponen tidak pernah memakai primitif atau hex literal. Token dipakai hanya dalam perannya (token border tidak jadi warna teks). Ramp gelap **bukan** ramp terang dibalik: aksen diturunkan kromanya dan diterangkan (`#8FA8F0`), lalu tiap pasangan diukur ulang.

### 2.3 Kontras terukur (gerbang implementasi)

| Pasangan | Rasio | Syarat |
|---|---|---|
| `#00268C` di putih / putih di `#00268C` | 12,68:1 | teks ≥4,5 ✓ |
| `#1D2C52` di putih | 13,69:1 | ✓ |
| `#52657C` di putih / di `#F2F5FA` | 5,98 / 5,47:1 | ✓ (keterangan 12–13px tetap lolos) |
| `#E30613` di putih | 4,88:1 | ✓ teks normal |
| `#B45309` di putih (teks kuning) | 5,02:1 | ✓ — `#E9B44C` di putih 1,89:1 **hanya isian/garis, tidak pernah teks** |
| `#7A1F1A` di `#FBECEA` · `#3A2F14` di `#FBF0D3` · `#0F6B3A` di `#E4F2E9` | 8,97 · 11,59 · 5,71:1 | ✓ chip status |
| Gelap: `#E3E9FA`, `#8FA8F0`, `#FF8A80`, `#F2CE84` di `#0B1220` | 15,43 · 8,05 · 8,20 · 12,43:1 | ✓ |

Warna tidak pernah satu-satunya pembawa arti: status selalu chip berisi teks (+ ikon bila kritis).

## 3. Ritme spasi — antar kelompok ≥ 2× dalam kelompok

Skala dasar 4px: `4 / 8 / 12 / 16 / 24 / 32 / 48`. Aturan pengelompokan yang mengikat:

- **Dalam kelompok** (label↔angka, ikon↔label, antar sub-kartu sejenis): gap **8px** (rapat: 4px untuk label–angka).
- **Antar kelompok** (antar seksi/kartu berbeda kepentingan): **24px** (= 3× dalam kelompok; minimum yang diizinkan 16px = 2×).
- **Antar bab layar** (kepala → fokus → sekunder): **32px**.
- Padding kartu mengikuti bobot (§4): fokus 20px, standar 16px, ringkas 12px. Radius luar = radius dalam + padding pada permukaan bersarang.
- Gutter halaman: 16px (360px), 20px (≥540px); semua konten menempel pada tepi kiri/kanan yang sama — tidak ada elemen melayang di tengah tanpa alasan.
- Kelompok dibedakan **spasi dulu, latar kedua, garis terakhir**. Garis pemisah hanya di dalam daftar panjang dan tabel.
- Target sentuh ≥44×44px; antar kontrol berbingkai ≥12px; kontrol tanpa bingkai (ikon/teks) ≥24px antar glif terlihat.
- Konten tidak boleh tertutup chrome tetap: inset bawah = tinggi nav bawah + safe-area; `scroll-padding` untuk header lengket.

Contoh Beranda: kepala →(32) kartu fokus →(24) baris perhatian satu baris →(24) seksi utility (judul→grid 12; antar sub-kartu 8) →(24) kartu biaya ramping. Spasi seragam 16px di mana-mana = ditolak (itulah cacat sekarang).

## 4. Kartu dibedakan bobotnya (5 tingkat)

| Tingkat | Untuk | Permukaan | Radius | Bayangan | Padding |
|---|---|---|---|---|---|
| **L1 Fokus** (1 per layar) | Indikator utama role di Beranda; angka utama Laporan | Putih + aksen biru tipis (garis kiri 3px atau chip ikon biru terisi) | 20px | Lembut 1 lapis `0 8px 24px rgb(0 38 140/.08)` | 20px |
| **L2 Standar** | Seksi utility, biaya, tren | Putih, border `--border` 1px | 16px | `0 2px 8px rgb(29 44 82/.06)` | 16px |
| **L3 Ringkas** | Sub-kartu utility (listrik/air/gas/solar), KPI sekunder | `--bg-surface-2` atau putih tanpa bayangan, border 1px | 12px | tidak ada | 12px |
| **L4 Baris** | Baris material stok, baris riwayat, baris menu modul | Tanpa kartu: baris di permukaan L2, pemisah hairline | 0 | tidak ada | 12px vertikal |
| **L0 Latar** | — | `--bg-app` | — | — | — |

Larangan: kartu di dalam kartu selevel (sub-kartu L3 di dalam L2 boleh, L2 di dalam L2 tidak); semua kartu putih membulat berbobot sama; bayangan dramatis/glow; radius >20px; gradien dekoratif; kaca (glassmorphism). Satu tombol terisi biru per layar — sisanya netral berbingkai atau teks.

## 5. Donut Biaya sparepart — ramping

Kritik yang ditutup: donut 100% adalah elemen terbesar untuk informasi paling sepele; legenda + paragraf + sparkline membuat kartu membengkak.

- **Ukuran:** donut Ø **88px** (360px) / 96px (≥540px), ketebalan cincin 10px, ujung membulat. Tidak pernah lebih besar dari angka rupiah di sampingnya secara visual.
- **Tata letak satu baris:** [Realisasi: label 12px + angka 20px tabular + "dari anggaran Rp…" 12px] · [donut + % di tengah 16px/600] · [Sisa: label + angka]. Di 360px: donut kiri 88px, dua angka bertumpuk kanan. Tinggi kartu total **≤160px**.
- **Tanpa** paragraf penjelasan, **tanpa** legenda terpisah (label sudah di angka), **tanpa** sparkline di kartu ini (tren tinggal di Laporan/Monitoring). Chip status satu: "Dalam anggaran" (hijau) / "Melebihi anggaran" (merah) — teks, bukan hanya warna.
- **Kasus degenerat:** bila hanya satu segmen / 100% / anggaran belum ada, donut **diganti bilah kemajuan ramping** (tinggi 6px, radius 3px, isian biru; merah bila >100%) + angka %. Donut hanya bila ≥2 segmen yang benar-benar membedakan informasi.
- Operator tidak melihat kartu biaya perusahaan (per role, sesuai mandat IA); kartu ini hanya untuk role yang berhak.
- Aksesibilitas: donut `role="img"` + label teks ("Realisasi 74% dari anggaran"); angka persen selalu teks terlihat, tidak hanya di dalam cincin.

## 6. Ikon khas per modul — tidak berulang

Satu pustaka ikon (Lucide, SVG `currentColor`), satu gaya per tingkat hierarki: outline sebagai bawaan, terisi hanya untuk keadaan aktif nav. Stroke mengikuti bobot teks pendamping (1,5px @400 → 2px @600), ukuran token 20px (baris/menu) / 24px (kartu fokus) / 16px (chip). Chip ikon pastel 40×40 radius 12px hanya di menu modul & kartu fokus — bukan di setiap baris daftar. Tanpa emoji sebagai ikon. Ikon dekoratif di samping teks `aria-hidden`; tombol ikon-saja wajib label aksesibel.

| Modul / layar | Ikon (Lucide) | Chip | Catatan pembeda |
|---|---|---|---|
| Beranda | `house` | biru lembut | aktif = terisi |
| Monitoring Utility | `gauge` | biru lembut | meteran, bukan grafik |
| Monitoring Stok | `package-search` | biru lembut | pantau + cari |
| Input Utility | `clipboard-pen-line` | kuning lembut | kerja/input, dibedakan dari pantau |
| Input Pemakaian Sparepart | `package-minus` | kuning lembut | barang keluar |
| Input POC | `flask-conical` | kuning lembut | uji/lab |
| Input Stok (Barang Masuk) | `package-plus` | kuning lembut | barang masuk |
| Penyesuaian Stok | `scale` | kuning lembut | timbang/koreksi, bukan kubus lagi |
| Riwayat Utility | `calendar-clock` | netral | waktu pembacaan |
| Riwayat Pemakaian | `receipt-text` | netral | catatan pemakaian — **beda** dari Riwayat Utility |
| Riwayat Barang Masuk | `package-check` | netral | penerimaan |
| Laporan | `file-chart-column` | biru lembut | dokumen + grafik |
| Kalibrasi | `crosshair` | merah lembut bila lewat tempo, netral bila aman | ketepatan alat |
| Notifikasi | `bell` | — | badge merah hanya bila ada isi nyata |
| Perlu perhatian | `triangle-alert` | merah/kuning sesuai tingkat | bukan lonceng kedua |
| Semua modul | `layout-grid` | — | menggantikan hamburger |
| Profil | `circle-user-round` | — | |
| Input cepat (tengah nav) | `plus` | lingkaran biru terisi 56px | satu aksi primer global |
| Utility: Listrik / Air / Gas / Solar | `zap` / `droplets` / `flame` / `fuel` | pastel sehue status | khas per komoditas, seperti referensi |
| Biaya sparepart | `wallet` | biru lembut | |

Nama ikon diverifikasi terhadap versi Lucide yang terpasang saat implementasi; bila nama tidak ada, pengganti harus tetap unik per modul dan dicatat di laporan fase — **tidak boleh** kembali ke kubus/jam yang sama untuk dua modul. Baris menu modul: ikon + nama + keterangan singkat satu baris 13px (menutup kritik "ruang kosong besar di kanan, tanpa keterangan").

## 7. Skala tipografi

Satu keluarga sans yang sudah dipakai ESS (tidak mengganti typeface tanpa keputusan owner); bobot hanya 400/500/600/700. Ukuran dalam `rem`, line-height unitless.

| Peran | Ukuran/bobot | Line-height | Pakai |
|---|---|---|---|
| Angka fokus | 34px / 700, tabular, tracking −0,02em | 1,1 | Indikator utama Beranda, angka utama Laporan (satu per layar) |
| Judul layar | 22px / 700 | 1,2 | Kepala halaman |
| Angka kartu | 20px / 600, tabular | 1,15 | Realisasi/sisa biaya, nilai utility |
| Judul seksi | 16px / 600 | 1,3 | "Utility hari ini", "Biaya sparepart" |
| Isi / label form | 15–16px / 400–500 | 1,5 | Teks utama; **input 16px** (anti-zoom iOS) |
| Keterangan | **12–13px / 400–500** | 1,45 | Delta, satuan, "dari anggaran…", keterangan menu — lantai mutlak 12px |
| Chip/badge | 12px / 600 | 1,2 | Status; kalimat biasa (sentence case), bukan kapital ber-tracking |

Aturan: semua angka yang berubah/berdampingan (KPI, rupiah, meter, kolom tabel angka) `font-variant-numeric: tabular-nums`; satuan (kWh, m³, L, kg) 13px sekunder menempel setelah angka, tidak sebesar angka. Di bawah 18px bobot ≥400. Judul memakai `text-wrap: balance`, paragraf `pretty`. Tanpa label eyebrow kapital; tanpa teks <12px di mana pun. Redaksi pembacaan terkunci mengikuti mandat: "Pembacaan terakhir 4 Des: 463,09 kWh (terkunci, koreksi lewat Riwayat)" — keterangan 13px di bawah field, bukan teks misterius.

## 8. Keadaan kosong yang anggun

Kritik yang ditutup: tiga kartu "—" memakan tempat; sub-kartu setengah kosong saat data terlambat.

- **Tidak ada kartu berisi "—" seukuran kartu berisi data.** Indikator tanpa data menyusut jadi baris ringkas L4: ikon redup + "Belum ada pembacaan hari ini" + aksi "Input sekarang" (bila role berhak). Ruang yang bebas dipakai fokus utama.
- Pola kosong standar (satu pola, semua layar): ikon modul 24px `--text-secondary` di chip netral, judul 15px/600 satu baris, penjelasan 13px maks 2 baris yang **mengajar** (apa yang akan muncul & dari mana), satu aksi bila ada jalan keluar. Tanpa ilustrasi besar, tanpa kartu L1 untuk kekosongan.
- Data basi ≠ kosong: kejujuran visual data basi yang sudah bagus **dipertahankan** — chip kuning "Data 4 Des · belum diperbarui" + angka tetap tampil redup, bukan disembunyikan.
- Daftar stok semua habis: status cukup di ringkasan satu baris + filter; chip "Stok habis" tidak diulang di tiap baris (mandat). Baris tetap ringkas: nama, kode 12px, stok tabular kanan.
- Badge angka raksasa (1000) tidak ditampilkan mentah sebagai urgensi: ringkasan perhatian satu baris mengelompokkan per jenis ("982 stok habis · 12 input menunggu · 3 kalibrasi") dan menaut ke notifikasi; badge lonceng boleh "99+".

## 9. Dialog & sheet yang rapi

- **Sheet bawah** (Semua modul, Perlu perhatian, Profil): radius atas 20px, pegangan (grabber) 36×4px, tinggi maks 88dvh, scrim `rgb(11 18 32/.48)` menutup penuh — layar belakang **tidak mengintip terpotong** di atas sheet. `overscroll-behavior: contain`.
- **Dialog tengah** hanya untuk konfirmasi destruktif/keputusan singkat: radius 16px, lebar maks 400px, inset 16px dari tepi.
- Kepala sheet/dialog: judul 16px/600 kiri, tombol tutup `x` kanan dengan target 44×44px. Fokus terperangkap di dalam, `Esc`/ketuk scrim menutup, fokus kembali ke pemicu.
- **Cacat chevron ditutup secara struktural:** baris tautan = flex; teks `min-width:0` boleh membungkus, chevron `chevron-right` 20px `flex:none` sejajar tengah — chevron tidak pernah membesar/menyempit mengikuti teks. Baris "Lihat semua perhatian" satu baris teks 15px/600 + chevron 20px.
- Bahaya vs pengingat dibedakan lebih dari chip: ikon + latar lembut sehue status di baris kritis; pengingat baris netral.
- Profil: avatar inisial di lingkaran biru lembut dengan teks biru (bukan tempelan), nama 16px/600, role + plant 13px; "Ubah kata sandi" baris netral; **Keluar** dipisah spasi 24px, teks merah, tanpa bobot tombol primer.
- Form dalam sheet/halaman input: satu tugas per layar; Barang Masuk dan Penyesuaian **halaman terpisah** (mandat IA); tombol simpan lengket di bawah dengan inset aman dan tidak menutupi field terbawah (inset konten = tinggi tombol + 16px); field kosong menampilkan placeholder, bukan "0" yang terlihat seperti nilai nyata; ring fokus mengikuti bentuk kontrol (avatar lingkaran → ring lingkaran).

## 10. Tab konsisten terang/gelap

Satu komponen tab untuk semua layar (periode Laporan, filter status, dsb.) — tab bertumpuk pantau+input dihapus oleh mandat IA; yang tersisa adalah tab filter/periode dalam satu tugas.

- Bentuk: wadah pil `--bg-surface-2` radius 999px padding 4px; tab aktif pil terisi `--accent` teks `--on-accent` 14px/600; tab nonaktif teks `--text-secondary` 14px/500. Tinggi 40px (target sentuh ≥44px lewat padding vertikal wadah).
- Gelap: wadah `--bg-surface-2` gelap, tab aktif `--accent` gelap (`#8FA8F0`) teks `--on-accent` gelap (`#0B1220`) — pasangan terukur 8,05:1; tidak ada tab yang hilang batasnya di salah satu tema.
- Transisi hanya warna/opasitas 150ms; hormati `prefers-reduced-motion`. `role="tablist/tab"`, `aria-selected`, fokus terlihat seketika.
- Tab tidak pernah terpotong diam-diam: bila melebihi lebar, wadah bisa digeser dengan tab berikutnya mengintip 16–32px sebagai petunjuk; label tidak dipotong ellipsis.
- Tabel Laporan utuh tanpa geser horizontal di 360px: kolom angka tabular rata kanan, kolom keterangan boleh membungkus; unduh = aksi sekunder berbingkai, bukan tombol primer.

## 11. Login dengan konteks Plant Banjarmasin

- Kepala: pita biru Sari Roti `#00268C` (satu-satunya permukaan biru penuh), logo ESS resmi apa adanya (tidak digambar ulang, tidak diwarnai ulang, ruang kosong di sekeliling ≥ tinggi huruf logo), garis aksen kuning 3px di bawah pita + titik merah kecil hanya sebagai bagian logo/aksen brand.
- Badan halaman menyebut konteks secara eksplisit: "Engineering Smart System" 22px/700, di bawahnya **"PT Nippon Indosari Corpindo Tbk · Plant Banjarmasin"** 14px sekunder, dan satu baris fungsi "Monitoring utility, sparepart, dan kalibrasi plant" 13px. Bukan formulir generik tanpa identitas.
- Form: label di atas field (NIK, Kata sandi), input 16px, tombol "Masuk" satu-satunya tombol terisi biru, galat di dekat field dengan teks merah + ikon. Versi aplikasi 12px di kaki. Tema gelap mengikuti token §2.2 (pita tetap biru tua, teks tetap lolos kontras).
- Splash singkat dengan "Lewati" yang sudah benar dipertahankan.

## 12. Gerbang bukti fase implementasi (dari mandat)

Screenshot berdampingan sebelum/sesudah tiap layar utama di 360px & 540px, terang & gelap; angka kunci/validasi/notifikasi per role/kebasian terbukti tidak berubah; UI Finish Gate Reviewer + Reality Checker memberi verdict terhadap referensi. Spesifikasi ini dinilai dulu sebelum kode produksi disentuh.

## 13. Pemetaan skill → aturan → keputusan (gerbang bukti)

| Skill/role | Aturan spesifik | Keputusan di spec ini |
|---|---|---|
| UI Designer (role) | Design system & token dulu; WCAG AA bawaan; handoff terukur | Token semantik §2.2, skala §7, gerbang kontras §2.3 sebelum layar |
| Brand Guardian (role) | Konsistensi brand di semua titik sentuh; logo tidak diubah; sistem warna+tipografi terdokumentasi | Anggaran aksen ≤5%, satu arti per warna §2.1, login §11, logo apa adanya |
| ui-ux-pro-max (+pro-rules) | Kontras 4,5:1; target ≥44px; ikon SVG satu keluarga, stroke konsisten, tanpa emoji; token semantik per tema; ritme 4/8 | §2.3, §3, §6, §10; checklist pra-serah jadi gerbang §12 |
| design-taste-frontend | Tepi kiri/kanan sama rata; satu ide per layar; tidak mengarang fakta | §1.1, §3 gutter; aturan hero/foto landing **ditolak** untuk aplikasi operasional (bukan halaman pemasaran) |
| hallmark | Floor: semua warna/font lewat token; tanpa kartu-dalam-kartu, emoji-ikon, eyebrow kapital; fokus terlihat; reduced-motion | §1.6, §4 larangan, §7 chip sentence-case, §9–10 fokus/motion; pengundian tema **ditolak** — brand terkunci owner |
| no-slop-ui | Warna proyek yang ada dulu; bayangan maks lembut; tanpa gradien/glass/pil di mana-mana; spasi 4/8/12/16/24/32 | §2 nilai eksisting dipertahankan, §4 bayangan dibatasi; radius 8–12px-nya **dikalahkan referensi owner** (soft premium 16–20px) dengan batas tegas per tingkat |
| better-layout | Antar kelompok ≥2× dalam kelompok; satu aksi primer per layar; petunjuk konten tersembunyi; urutan = kepentingan | §3 (8 vs 24 vs 32), §4 satu tombol terisi, §10 tab mengintip |
| better-ui | Radius luar = dalam + padding; bayangan untuk elevasi, border untuk struktur; stroke ikon = bobot teks; `currentColor`; overscroll contain | §3–4, §6, §9 |
| better-colors | Ramp & peran, primitif vs semantik; satu warna satu arti; satu aksi terisi; kontras diukur bukan ditaksir; gelap bukan balikan terang | §2 seluruhnya, termasuk pengukuran nyata dan penolakan teks `#E9B44C` |
| brandkit | Satu palet dominan; aksen berulang lintas panel; tanpa pelangi acak/glow ungu-biru | §2.1 anggaran & pengulangan aksen; bagian generasi gambar/logo **tidak dipakai** (logo owner sudah ada) |
| brand-guidelines | Metode: warna & tipografi brand diterapkan konsisten | Hanya metodenya; palet/font Anthropic **ditolak** — brand ESS adalah Sari Roti |
| better-typography | Skala semantik; tabular untuk angka berubah; lantai caption 12–13px; input 16px mobile; line-height per peran; bobot ≥400 di <18px | §7 seluruhnya |

## Rekonsiliasi gerbang K1–K15 (mengikat, 13 Des 2026)

Ruling `gerbang-spec.md` K1–K15 menang atas konflik antar-spec. §3 contoh urutan Beranda + §5 donut di Beranda GUGUR oleh K1/K6: donut ramping §5 hanya di Laporan Sparepart, degenerat = kalimat bukan bilah; urutan sapaan → baris perhatian → hero → sekunder. §8 contoh isi baris perhatian + angka contoh kalah dari IA §4.1 (K2). §9 Perlu perhatian = halaman, bukan sheet (K5); aturan sheet untuk Semua modul/Profil/Input cepat/unduh. §10 pil: semantik filter `aria-pressed`, target tiap pil ≥48px (K12). §6 ikon dilengkapi semua rute IA dengan label persis (K11). Management tanpa tombol Input tengah (K10). Delta kata+basis, merah hanya bahaya (K15).
Keputusan lain K1–K15 mengikuti teks ruling apa adanya; tidak ada dua
jawaban untuk satu layar.
