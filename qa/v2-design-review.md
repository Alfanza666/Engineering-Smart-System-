# ESS Go v2 — Review & Keputusan Desain UI

Peran: UI Designer + UX Architect (agency-agents). Mode permukaan: **Operate** (dashboard kerja), bukan landing page.
Bukti v1 yang ditinjau: `ess-go-dashboard-390.png` (390px).

## 1. Diagnosis v1 (dari screenshot)

| Masalah | Bukti di screenshot | Akibat |
|---|---|---|
| Satu scroll panjang, semua modul ditumpuk | Utility → POC → Sparepart → Laporan harian dalam satu halaman; nav teks kecil melayang di tengah scroll | Tidak terasa aplikasi; operator harus scroll jauh, posisi modul tidak bisa diprediksi |
| Dropdown terpotong | `PDAM Produksi, m³, tarif Rp20.000/r…`, `Bearing SLS (BRG-001), stok 20 Pcs, \|…` | Info penting (tarif, stok, harga) justru yang hilang |
| Tanggal membingungkan | Input `12/09/2026`, hasil tersimpan `09/12/2026` | Format MM/DD di input vs DD/MM di output; rawan salah hari/bulan |
| Header memakan layar | Judul + subjudul + badge + email + peran + tombol Keluar bertumpuk vertikal | Layar pertama habis sebelum form pertama |
| Riwayat = daftar label-nilai longgar | Tiap riwayat mengulang label per baris, tanpa struktur tabel/daftar padat | Sulit memindai, halaman makin panjang |
| Kartu di dalam kartu | Kartu modul berisi panel krem “Tersimpan…” dan panel riwayat | Hierarki kabur, terasa seperti dokumen, bukan aplikasi |

Yang dipertahankan dari v1: palet navy/emas, copy Bahasa Indonesia yang lugas, pesan sukses yang menyebut nilai tersimpan, status berwarna (OK / Menunggu persetujuan).

## 2. Keputusan v2

### 2.1 Navigasi — satu layar per modul

- **Mobile (<768px): bottom tab bar tetap** (`position: fixed`, tinggi 64px + `env(safe-area-inset-bottom)`), 5 tab: **Beranda, Utility, POC, Sparepart, Laporan**. Ikon garis 20px monokrom + label 11px di bawahnya. Tab aktif: teks/ikon emas `#C6A15B` + garis indikator 2px di atas tab; tab nonaktif abu `#8A93A3`. Tanpa badge kecuali ada data nyata (mis. jumlah Good Issue menunggu persetujuan).
- **Desktop (≥1024px): sidebar kiri tetap 248px** latar navy `#090D16`, berisi logo/teks “ESS”, nama plant, 5 menu yang sama (ikon + label 14px, tinggi baris 44px, menu aktif latar `#141B2A` + teks emas), dan di bawah: email operator, peran, tombol Keluar. Konten di kanan maks 960px, padding 32px.
- **Tablet (768–1023px):** sidebar menyusut jadi rail ikon 72px; bottom bar hilang.
- Tiap modul = layar sendiri (route/hash sendiri, mis. `#/utility`). Berpindah tab mengganti isi layar, bukan scroll ke jangkar. Judul layar = nama modul; tombol kembali tidak diperlukan karena tab selalu terlihat.
- Konten diberi `padding-bottom: 88px` di mobile agar tidak tertutup bottom bar.

### 2.2 Header

- Mobile: header ringkas tetap di atas, tinggi 56px, latar navy: kiri “ESS” + titik emas, kanan nama layar aktif; baris kedua tidak ada. Email/peran/Keluar pindah ke menu akun di Beranda (dan sidebar di desktop), bukan menumpuk di header.
- Badge “Trial, data demo” tetap ada tapi sebagai teks kecil 12px di Beranda dan login, bukan pill emas besar di header.
- Desktop: top bar tipis di area konten (56px, border-bottom 1px) berisi judul layar + tanggal hari ini format panjang; aksi utama layar di kanan bila ada.

### 2.3 Beranda (ringkasan, bukan tumpukan form)

Satu layar, urutan atas→bawah:

1. Sapaan singkat + tanggal panjang: “Rabu, 9 Desember 2026” + teks kecil “Trial, data demo — jangan isi data asli.”
2. Daftar status hari ini (bukan grid kartu metrik): 4 baris daftar, tiap baris = nama modul, ringkasan satu baris, status, chevron; ketuk = pindah ke modul itu.
   - Utility — “PDAM Produksi · 100 m³ · Rp2.000.000” — status OK / Belum diisi
   - POC — “100.676 pcs” — status OK / Belum diisi
   - Sparepart — “1 permintaan menunggu persetujuan” — hanya tampil bila ada
   - Laporan — “Lihat laporan hari ini”
3. Bila modul belum diisi hari ini, barisnya menampilkan “Belum diisi hari ini” dan menjadi aksi utama visual (teks lebih gelap, bukan banner warna-warni).

Tidak ada hero, tidak ada grafik pengisi, tidak ada angka yang tidak berasal dari data tersimpan.

### 2.4 Layar modul (pola sama untuk Utility, POC, Sparepart, Laporan)

1. Judul layar 20px semibold + satu kalimat penjelasan 14px abu (maks 1 baris di desktop, 2 baris mobile).
2. Form dalam satu kartu; label di atas field; field tinggi 48px, font 16px (mencegah auto-zoom mobile), radius 8px, border 1px `#D8DDE6`, fokus border emas + ring 2px.
3. Aksi utama satu tombol solid navy (teks putih) lebar penuh di mobile; aksi sekunder (Lihat pratinjau) tombol outline di samping/di atasnya. Satu gaya tombol primer di seluruh aplikasi.
4. Hasil simpan: panel sukses hijau muda satu blok (bukan kartu di dalam kartu: tanpa border ganda/shadow, cukup latar `#EAF6EE` + teks), menyebut nilai dan tanggal format panjang.
5. Riwayat di bawah form sebagai daftar padat: baris per catatan, kolom utama kiri (tanggal panjang + nama), nilai kanan rata kanan dengan angka tabular, status sebagai teks berwarna kecil. Di desktop boleh jadi tabel 1px border dengan header sentence-case 13px. Maks 7 catatan terakhir + teks “Menampilkan 7 catatan terakhir” bila terpotong.

### 2.5 Perbaikan dropdown terpotong

- Opsi dropdown hanya berisi nama pendek: `PDAM Produksi`, `Bearing SLS (BRG-001)`. Tarif, satuan, stok, harga **keluar dari opsi** menjadi baris info di bawah field yang berubah mengikuti pilihan: “Satuan m³ · tarif Rp20.000/m³” / “Stok 20 Pcs · harga terakhir Rp150.000”.
- Select lebar penuh, `text-overflow` tidak dijadikan solusi; nama material panjang dibiarkan tampil penuh karena tidak lagi bersaing dengan metadata.
- Bila daftar material panjang (>15), ganti select dengan field pencarian + daftar hasil; untuk trial, select pendek cukup.

### 2.6 Perbaikan tanggal

- Input tanggal tetap native, tetapi di bawahnya selalu tampil pratinjau format panjang Bahasa Indonesia: “Rabu, 9 Desember 2026”, diperbarui saat tanggal berubah. Ini menghilangkan ambiguitas 12/09 vs 09/12 tanpa bergantung pada locale browser.
- Semua output (sukses, riwayat, laporan) memakai format yang sama: `9 Desember 2026` (atau `9 Des 2026` di kolom sempit). Format angka `09/12/2026` dilarang di UI.
- Default tanggal = hari ini (WITA).

### 2.7 Login

- Satu kartu terpusat maks 400px di latar navy; di mobile kartu memenuhi lebar dengan padding 16px, tanpa header aplikasi.
- Isi: “ESS” + “Engineering Smart System”, subjudul “Departemen Engineering, Plant Banjarmasin”, field Email, field Kata sandi, tombol Masuk solid emas (teks navy) lebar penuh 48px, teks kecil “Trial, data demo — jangan isi data asli.”
- Error login: panel merah muda di atas tombol dengan kalimat jelas, bukan hanya border merah. State loading: tombol nonaktif + teks “Memproses…”.

### 2.8 Token visual (satu-satunya sumber warna/font)

```css
:root{
  --navy:#090D16;        /* sidebar, header, tombol primer */
  --navy-2:#141B2A;      /* permukaan di atas navy, menu aktif */
  --gold:#C6A15B;        /* aksen: tab aktif, fokus, tombol login */
  --bg:#F6F7F9; --surface:#FFFFFF; --border:#D8DDE6;
  --text:#161B26; --muted:#5B6472;
  --ok:#1E7B3C; --ok-bg:#EAF6EE; --warn:#9A6700; --warn-bg:#FBF3E2;
  --err:#B42318; --err-bg:#FDECEA;
  --font:system-ui,-apple-system,sans-serif;
}
```

- Kontras terhitung: emas di atas navy 8,0:1; putih di atas navy 19,4:1; teks abu `#5B6472` di atas putih 6,0:1 — semua lolos WCAG AA untuk teks normal (≥4,5:1).
- Emas hanya aksen (indikator aktif, fokus, satu tombol login), tidak untuk teks isi di latar terang.
- Tanpa gradasi, tanpa glassmorphism, tanpa emoji sebagai ikon; ikon = SVG garis 20px monokrom.

### 2.9 Kartu, spacing, tipografi

- Kartu: radius 12px, border 1px `--border`, shadow maks `0 2px 8px rgba(0,0,0,.08)`, padding 16px mobile / 24px desktop. Tidak ada kartu di dalam kartu; sub-panel memakai latar datar tanpa border+shadow.
- Spacing hanya skala 4/8/12/16/24/32px. Padding layar mobile 16px, jarak antar blok 16px, jarak label→field 6px, antar field 16px.
- Tipografi: judul layar 20px/600, judul blok 16px/600, isi & field 16px mobile (14px desktop untuk teks pendukung), label 14px/500, teks kecil 12–13px. Angka memakai `font-variant-numeric: tabular-nums`. Label sentence-case, tanpa huruf kapital berjarak (eyebrow) dan tanpa label teknis dalam kurung.
- Target sentuh min 44px (tab, tombol, baris daftar Beranda 56px). Transisi hanya warna/opacity 120–180ms; hormati `prefers-reduced-motion`. `overflow-x: clip` di `html` dan `body`.

### 2.10 State yang wajib ada di tiap layar

Loading (skeleton/teks “Memuat…”, bukan layar kosong), kosong (“Belum ada catatan. Isi form di atas untuk mulai.”), error (pesan + tombol Coba lagi), sukses simpan, tombol nonaktif saat mengirim. Fokus keyboard terlihat (`:focus-visible` ring emas 2px) di semua elemen interaktif.

## 3. Pemetaan skill → aturan spesifik → keputusan

| Skill / role | Aturan spesifik (kutipan dari file yang dibaca) | Keputusan v2 yang dihasilkan |
|---|---|---|
| agency-agents UI Designer | “Establish component foundations before creating individual screens” | Token + pola kartu/form/tab ditetapkan dulu (§2.8–2.9), baru layar modul memakai pola yang sama (§2.4) |
| agency-agents UI Designer | “Touch Targets: 44px minimum size for interactive elements”; “Color Contrast: 4.5:1 ratio for normal text” | Tab/tombol/baris ≥44px; kontras emas-navy 8,0:1 dan abu-putih 6,0:1 dihitung, bukan dikira (§2.8) |
| agency-agents UX Architect | “Primary Navigation: 5-7 main sections maximum” | Tepat 5 tujuan: Beranda, Utility, POC, Sparepart, Laporan (§2.1) |
| agency-agents UX Architect | “Mobile: Full width with 16px padding”; “Foundation-First Approach” | Padding layar mobile 16px; CSS variables sebagai fondasi sebelum komponen (§2.8) |
| hallmark | Floor 1: “Every colour and every font goes through a token declared at `:root`” | Semua warna/font lewat token §2.8, tidak ada hex lepas di komponen |
| hallmark | “one idea per screen”; Floor 11: “Never … a card inside a card, an emoji as an icon” | Satu layar per modul (§2.1); panel hasil/riwayat datar tanpa kartu bersarang; ikon SVG garis (§2.4, §2.8) |
| hallmark | Floor 9: “never a label in tracked capitals”; Floor 6: “Every interactive element has `:focus-visible`”; Floor 4: “`overflow-x: clip` on both `html` and `body`” | Label sentence-case; ring fokus emas; anti geser horizontal (§2.9–2.10) |
| no-slop-ui | “Sidebar: 240–260px fixed, solid background, 1px border-right”; “Cards: 8–12px radius max … shadow max `0 2px 8px rgba(0,0,0,0.08)`” | Sidebar desktop 248px solid navy; kartu radius 12px shadow sesuai batas (§2.1, §2.9) |
| no-slop-ui | “No metric-card grid as the default dashboard layout”; “No hero sections inside internal dashboards”; “No fake charts” | Beranda = daftar status 4 baris yang bisa diketuk, bukan grid metrik/hero/grafik (§2.3) |
| no-slop-ui | “Spacing: 4/8/12/16/24/32px scale”; “Labels above fields”; “Transitions: 100–200ms ease. Opacity or colour only”; “Use existing project colours first” | Skala spacing & label di atas field (§2.4, §2.9); transisi warna 120–180ms; palet navy/emas proyek dipertahankan |
| impeccable | Mode Operate: “Scanability, consistency, native expectations, and the real usage scene outrank expression. Brand lives in precise details.” | Bottom tab + pola layar konsisten dipilih mengalahkan gaya ekspresif; brand tampil di aksen emas presisi (§2.1, §2.8) |
| impeccable | “The brief wins. Honor pinned … palettes”; “Verify by looking at the rendered result at the sizes it ships at” | Palet terkunci `#090D16/#C6A15B` tidak diganti tema katalog; v2 wajib dicek screenshot 390px + desktop sebelum diserahkan |
| web-design-engineer | “Declare the Design System Before Writing Code”; “No filler content — every element must earn its place”; “Touch targets ≥ 44px”; “Complete state coverage: default / hover / active / focus / disabled / loading / empty / error” | Dokumen ini adalah deklarasi sistemnya; badge/email keluar dari header mobile; state lengkap di §2.10 |
| web-design-engineer (ditolak sebagian) | “The bar is ‘stunning,’ not ‘functional’” + kontras tipe 4–6× | **Tidak dipakai**: bertentangan dengan mode Operate impeccable + no-slop untuk dashboard kerja; keterbacaan operator menang atas efek visual |

Catatan font: web-design-engineer melarang system-ui sebagai *display*; di sini system-ui hanya font isi/form aplikasi Go satu file tanpa CDN (sesuai no-slop-ui “Plain HTML dashboards … No external CDN dependencies unless absolutely necessary”), bukan huruf display.

## 4. Kriteria lolos v2 (untuk QA)

1. Screenshot 390px: bottom tab terlihat, satu modul per layar, tidak ada scroll menembus modul lain, konten tidak tertutup tab.
2. Dropdown meter/material tampil utuh; tarif/stok/harga terbaca di baris info bawah field.
3. Tanggal tampil format panjang di pratinjau, pesan sukses, riwayat, dan laporan; tidak ada `DD/MM/YYYY` di UI.
4. Login, Beranda, dan 4 layar modul teruji fungsi nyata (simpan + riwayat berubah), bukan hanya tampil.
5. Desktop ≥1024px: sidebar 248px, konten maks 960px, tidak ada bottom bar.
