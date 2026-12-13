# ESS v3 — Design Review (UI/Design)

Scope: **Beranda, Utility, POC, Sparepart, Laporan** saja. PM/CM/WO tidak disentuh, tidak ditambah ke nav.
Acuan: screenshot `qa/v2-beranda-390.png`, CSS/HTML `main.go:157+` (dibaca, tidak diedit).
Mode: aplikasi operasional harian di HP 390px — padat, tenang, cepat dipindai. Bukan landing page.

## 1. Diagnosis v2 (kenapa ditolak owner, terkonfirmasi di kode)

| Masalah | Bukti |
|---|---|
| Tipografi kasar: hampir semua teks besar + tebal sekaligus, hierarki datar | body 16px/1.5 (`main.go:168`), judul 22px (`:193`), nilai stat 21px/750 (`:221`), tombol 650 — tidak ada yang benar-benar "kecil", jadi tidak ada yang menonjol secara terkendali |
| Kartu hitam "Perlu perhatian" mendominasi ±1/3 layar pertama | `.attn` navy penuh + padding 18px (`:214`), judul 19px, dua tombol flex:1 yang membungkus jadi dua baris raksasa |
| Tombol raksasa | `.btn` min-height 50px, padding 11/18px (`:202`); di `.attn .actions` keduanya `flex:1` sehingga label panjang membungkus 2 baris |
| Empty state berulang | "Rp0", "Belum ada" ×2, "0" sebagai nilai stat 21px + sub-teks "belum ada…" di bawahnya — kekosongan diteriakkan 4 kali |
| Input cepat terpotong bottom nav | `.quick button` padding 16px (`:224`) + judul & sub-judul kartu memakan tinggi; konten terakhir tidak punya ruang napas yang terlihat di atas nav 60px (`:242`) |
| Beranda kosong amatir | Urutan: sapaan besar → kartu hitam → daftar kosong → input cepat. Tidak ada data nyata (daftar meter, tren) yang mengisi layar secara profesional |

Akar masalah: v2 memakai skala landing page (teks besar, kartu hero, tombol besar) untuk alat kerja harian. v3 membaliknya: skala alat kerja.

## 2. Token v3

### Palet — navy/emas hemat
- `--navy:#090D16` hanya untuk: latar header ringkas, teks utama tombol primer, teks judul. **Tidak ada lagi kartu navy besar di beranda.**
- `--gold:#C6A15B` hanya untuk: garis mark ESS di header, indikator aktif bottom nav (2px), ring `:focus-visible`, satu seri grafik mini. Bukan isian tombol besar, bukan latar badge.
- `--bg:#F2F3F5`, `--surface:#FFFFFF`, `--ink:#171C26`, `--muted:#667085`, `--line:#E3E7EE`.
- Semantik pucat saja: ok `#166534`/`#E7F4EC`, warn `#92400E`/`#FDF0DC`, bad `#B42318`/`#FDECEA` — dipakai sebagai pill status kecil, bukan blok warna.
- Semua warna lewat token `:root`; tidak ada literal warna di luar blok token. Tanpa gradasi, tanpa glow, tanpa glassmorphism.
- Radius: kartu 10px, kontrol/tombol/input 8px, pill status 6px. Bayangan: tidak ada; cukup border 1px `--line` (maksimal `0 1px 2px rgba(9,13,22,.06)` bila perlu memisahkan dari bg).

### Tipografi — skala px tertutup, hanya 6 ukuran
Font: `system-ui,-apple-system,Roboto,sans-serif` (buang "Segoe UI" dari stack v2).

| Peran | Ukuran/line-height | Bobot |
|---|---|---|
| Judul halaman | 17/22px | 650 |
| Judul seksi / nama baris | 14/20px | 600 |
| Body / label baris | 14/20px | 400–500 |
| Nilai angka (KPI, usage, nominal) | 15/20px, `tabular-nums` | 600 |
| Meta / keterangan | 12.5/17px, `--muted` | 400 |
| Label kecil KPI / pill / nav | 11.5/15px | 500–600 |
| Input | 16px (khusus input, cegah auto-zoom iOS) | 400 |
| Tombol | 14/20px | 600 |

Aturan keras: tidak ada teks >17px di seluruh aplikasi; tidak ada bobot 750/800 kecuali mark "ESS" 12px; label tidak memakai huruf kapital ber-tracking (bukan eyebrow); satu keluarga font.

### Spacing — grid 4px
- Gutter halaman 16px; jarak antar seksi 16px; padding kartu 14px; gap antar elemen sebaris 8px; gap grid 10px.
- Baris daftar: padding 10px 0, tinggi minimum 48px, pemisah 1px `--line`.
- Target sentuh minimum 44px untuk semua elemen interaktif — dicapai lewat tinggi baris/tombol 44px, bukan padding membengkak.

### Komponen dasar
- Tombol primer: tinggi 44px, padding 0 16px, latar `--navy`, teks putih 14px/600, radius 8px. Lebar mengikuti isi; `block` hanya untuk submit form.
- Tombol sekunder: tinggi 44px, latar surface, border 1px `--line`, teks `--ink`.
- Tombol teks (aksi baris, mis. "Isi", "Lihat"): tinggi sentuh 44px, teks 13.5px/600 warna navy, tanpa kotak.
- Label tombol dilarang membungkus 2 baris: label dipendekkan ("Isi reading", bukan "Isi reading utility") atau tombol tidak di-flex sama rata.
- Input/select: tinggi 44px, padding 10px 12px, border 1px `--line`, radius 8px; label 13px/600 di atas, jarak label–input 4px, jarak antar field 12px.
- Ikon: 18–20px, stroke 1.8, monokrom `--muted` (aktif: navy). Tanpa latar dekoratif, tanpa emoji.
- Transisi hanya `background-color`/`color` 120ms ease; tanpa `transition:all`, tanpa transform hover; `prefers-reduced-motion` mematikan animasi; `:focus-visible` outline 2px gold offset 2px, muncul seketika.

## 3. Header ringkas (semua layar)
- Tinggi total 52px, sticky, latar navy: mark ESS 28×28px (border gold 1.5px, teks 11px), judul satu baris 14px/600 "ESS · Plant Banjarmasin", kanan tombol teks "Keluar" 13.5px (area sentuh 44px, tanpa kotak border).
- Tidak ada sub-judul baris kedua, tidak ada badge. Sapaan "Halo, Operator" 22px dihapus dari beranda.
- Desktop ≥900px: sidebar navy tetap, lebar 232px, item nav 44px/14px, indikator aktif garis gold 3px kiri — skala tipografi sama dengan mobile.

## 4. Beranda v3 — layout padat profesional (390px, urutan atas→bawah)

1. **Baris judul** (±36px): kiri "Beranda" 17px/650; kanan tanggal 12.5px muted ("Kamis, 10 Des 2026"). Tanpa paragraf pembuka.
2. **Checklist status hari ini** — menggantikan kartu hitam. Satu kartu putih, judul seksi 14px/600 "Status hari ini", 3 baris 48px:
   - Utility — pill warn "Belum diisi" / ok "Selesai" + meta "x dari y meter" + aksi teks "Isi"/"Lihat".
   - POC — pill sama + meta pcs bila ada + aksi "Isi"/"Lihat".
   - Sparepart — meta "n menunggu persetujuan" (atau "tidak ada antrean") + aksi "Lihat".
   - Ikon status 18px di kiri (centang/jam), bukan titik dekoratif. Inilah satu-satunya tempat kata "belum diisi" muncul.
3. **Strip ringkasan** — satu kartu, 3 kolom sama lebar, pemisah vertikal 1px: "Biaya utility" / "POC" / "Menunggu". Nilai 15px/600 tabular; label 11.5px muted di bawah nilai. Data kosong = "—", **bukan** "Rp0"/"Belum ada"/"0" besar.
4. **Daftar meter** — judul seksi "Meter utility" + aksi teks "Semua" ke Utility. Baris per meter dari data master nyata (`DATA.meters`, maks 5): nama 14px/500, meta 12.5px (satuan · tarif, atau reading terakhir + tanggal), kanan usage terakhir 15px/600 + satuan, atau "—" bila belum ada reading. Daftar ini membuat beranda tetap berisi profesional walau hari ini belum ada input.
5. **Grafik mini SVG** — judul "Biaya utility 7 hari". Batang harian dari agregasi nyata `DATA.utility` per tanggal: tinggi plot 72px, lebar penuh kartu, batang navy, batang hari ini gold, 2 garis grid `--line`, label tanggal 11px muted, label nilai maksimum 11px. Tanpa gradasi, tanpa animasi masuk, `role="img"` + `aria-label` ringkasan. **Bila data <2 hari: grafik tidak digambar** (dilarang grafik palsu/pengisi) — diganti empty state 1 baris (lihat §6).
6. **Input cepat** — judul seksi saja, tanpa sub-paragraf. Grid 2×2 tile tinggi 56px, padding 12px, ikon 18px + label 13.5px/600 satu baris: "Reading utility", "Hasil produksi", "Good Issue", "Laporan harian".
7. **Aktivitas terakhir** — maks 5 baris ringkas (judul 14px/500, meta 12.5px, nominal/status kanan). Kosong = 1 baris empty state.

Anggaran tinggi layar pertama (390×844): header 52 + judul 36 + checklist ±176 + strip ±68 + awal daftar meter terlihat tanpa scroll. Tidak ada satu blok pun yang mendominasi.

## 5. Layar lain (skala sama, tanpa pengecualian)
- **Utility**: form dalam satu kartu; Meter & Tanggal berdampingan ≥640px, bertumpuk di 390px; info meter 12.5px muted; aksi sebaris: "Pratinjau" sekunder lebar isi + "Simpan reading" primer; pratinjau = daftar kv 14px dengan garis atas gold 2px (satu-satunya aksen gold di layar ini). Riwayat = baris daftar §2.
- **POC**: pola form sama; riwayat baris: pcs 14px/600, meta tanggal, kanan ton atau "—" (bukan "Belum ada").
- **Sparepart**: pola sama; status Good Issue pill kecil; tombol setuju/tolak = tombol teks/kompak 44px, bukan tombol besar bertumpuk.
- **Laporan**: pemilih tanggal + tombol "Lihat laporan" sebaris (input flex:1, tombol lebar isi); hasil = baris per meter + baris total 15px/650 dengan pemisah atas 1px; kosong = 1 baris.
- Semua layar: judul 17px + keterangan maks 1 baris 13px muted; tidak ada hero, tidak ada kartu hitam, tidak ada grid kartu metrik.

## 6. Empty state — aturan 1 baris
- Satu baris teks 13px muted, padding 12px 14px, di dalam kartu seksi yang sudah ada. Tanpa ikon besar, tanpa ilustrasi, tanpa tombol raksasa, tanpa kartu di dalam kartu.
- Kekosongan hanya dinyatakan **sekali per layar**, di tempat paling relevan (checklist di beranda). KPI kosong = "—". Dilarang mengulang "Belum ada…" di KPI + daftar + aktivitas bersamaan.
- Copy baku: "Belum ada aktivitas hari ini." / "Belum ada reading pada tanggal ini." / "Grafik muncul setelah ada reading minimal 2 hari." — faktual, tanpa copy dekoratif.

## 7. Bottom nav & ruang scroll
- Bottom nav: tinggi 56px + `env(safe-area-inset-bottom)`, ikon 20px, label 11px/500, aktif navy + indikator gold 2px di atas; badge antrean hanya bila angka nyata >0.
- `main{padding:14px 16px calc(56px + env(safe-area-inset-bottom) + 24px)}` dan `scroll-padding-bottom` sama — konten terakhir selalu punya 24px ruang napas terlihat di atas nav; Input cepat/aktivitas tidak pernah terpotong.
- `overflow-x:clip` di html+body; track grid gambar/data `minmax(0,1fr)`.

## 8. Pemetaan skill/role → aturan spesifik → keputusan v3

| Sumber | Aturan spesifik | Keputusan di v3 | Bukti cek |
|---|---|---|---|
| Role UI Designer (`design-ui-designer.md`) | Design token dulu; skala tipe 12–36px & spacing 4px; WCAG AA; target sentuh 44px | Token §2 dipakai utuh; skala dipersempit ke 11.5–17px untuk alat kerja; semua target ≥44px | §2; screenshot 390px: tidak ada teks >17px |
| Role UX Architect (`design-ux-architect.md`) | Fondasi CSS variabel, hierarki visual H1>H2>body, mobile-first, nav utama 5–7 | 5 modul tetap; hierarki 17/14/12.5; token semantik, bukan hex tersebar. Toggle tema bawaan role **tidak** diambil: di luar scope, header navy sudah jadi identitas | §2–§3, §7 |
| Hallmark (`hallmark/SKILL.md`) | Floor: warna/font lewat token; tanpa `transition:all`; tanpa eyebrow/kapital ber-tracking; tanpa metrik karangan; tanpa kartu-dalam-kartu/emoji-ikon; fokus terlihat; reduced-motion | Semua diterapkan §2/§6; grafik hanya dari data nyata; label sentence-case. Aturan hero/body≥16px Hallmark **diwaive sadar**: ini app-screen operasional yang ditolak owner justru karena terlalu besar; 16px dipertahankan hanya di input | §2, §4.5, §6 |
| no-slop-ui (`no-slop-ui/SKILL.md`) | Normal seperti Linear/Stripe: kartu radius 8–12px, border 1px, bayangan tipis; tipe body 14–16px; spacing 4/8/12/16/24/32; tanpa hero di dashboard, tanpa grid kartu metrik default, tanpa grafik palsu, tanpa eyebrow, tanpa stack Segoe UI | Radius 10/8px, tanpa bayangan; strip ringkasan 3 kolom dalam 1 kartu (bukan grid kartu metrik); grafik dilarang bila data <2 hari; stack font diganti | §2, §4.3, §4.5 |
| impeccable (`impeccable/SKILL.md`) | Mode **Operate**: keterpindaian, konsistensi, ekspektasi native mengalahkan ekspresi; brand hidup di detail presisi; verifikasi dengan melihat render pada ukuran kirim | Beranda = checklist + daftar + strip yang bisa dipindai 3 detik; navy/emas jadi detail (mark, indikator, 1 batang grafik), bukan blok; wajib screenshot 390px sebelum serah | §4; gerbang §9 |
| web-design-engineer (`web-design-engineer/SKILL.md`) | Baca kode > screenshot untuk token; deklarasikan sistem sebelum kode; kepadatan informasi dikalibrasi ke jarak pandang; target sentuh ≥44px; keadaan kosong dirancang, bukan sisa | Token diekstrak dari `main.go:165–242` lalu diskalakan ulang; kepadatan tinggi untuk HP 10cm; empty state §6 dirancang eksplisit. Rasio judul/body ≥2.5× **tidak** dipakai: itu resep landing, akan mengulang kegagalan v2 | §1, §2, §6 |

## 9. Gerbang terima v3 (untuk implementer & QA)
1. Screenshot 390px kelima layar dilihat langsung: tidak ada teks >17px, tidak ada kartu navy besar, tidak ada tombol 2 baris.
2. Beranda kosong (belum ada input): kata "belum" muncul hanya di checklist + maks 1 baris aktivitas; tidak ada "Rp0"/"Belum ada" sebagai nilai besar.
3. Scroll sampai bawah: 24px ruang kosong terlihat antara kartu terakhir dan bottom nav.
4. Grafik: dengan data ≥2 hari tampil batang nyata; dengan <2 hari tampil 1 baris teks, bukan grafik kosong/palsu.
5. Uji fungsi nyata: login, isi reading, POC, Good Issue, laporan — tetap jalan; perubahan murni presentasi + agregasi grafik dari data yang sudah ada.
