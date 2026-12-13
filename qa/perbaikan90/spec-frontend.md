# ESS — Spec Implementasi Frontend Perbaikan 90 (Mandat Owner 13 Des 2026)

> Peran: UX/UI ESS. Basis: kode saat ini `ess-go/main.go` (11.560 baris, dibaca, **tidak diedit** oleh spec ini).
> Sifat: **refinement, bukan redesign** — identitas visual v1.9.0 (biru `--brand:#0B4EA2`, kuning aksen `#F5B301`, kartu putih, ikon terisi berwarna, Inter + Space Grotesk) dipertahankan; yang diubah hanya yang dimandatkan owner.
> Implementator: kerjakan persis urutan §12, buktikan dengan checklist §13. Setiap keputusan di bawah membawa pemetaan skill → aturan spesifik → keputusan → bukti yang bisa dicek (§14).

---

## 1. Ringkasan mandat → keputusan

| # | Mandat owner | Keputusan spec | § |
|---|---|---|---|
| 1 | Nav kiri Beranda, Monitoring; tengah Input; kanan Lainnya + Profil | Urutan bottom nav final: **Beranda · Monitoring · [Input] · Lainnya · Profil** (5 slot, semua role, semua lebar mobile) | §3 |
| 2 | Hapus label "Terlambat" | Nol teks terlihat "Terlambat/terlambat" di UI; informasi diganti fakta netral (tanggal + "N hari lalu" / "Lewat jadwal"); status internal & parameter URL lama tetap | §4 |
| 3 | Badge notifikasi profesional | Badge lonceng: pill merah solid, angka tabular, cap `99+`, ring 2px warna permukaan topbar, posisi optik tetap, aria-label menyebut jumlah | §5 |
| 4 | Hapus hamburger, logo ke ujung, "Engineering Smart System" penuh font rapi | `#menuBtn` dihapus total; logo + nama penuh rata tepi kiri topbar; satu baris di ≥360px, dua baris rapi di 320px, tidak pernah terpotong/ellipsis | §6 |
| 5 | Hero hapus catatan meter belum diisi | `#opPill` dihapus dari DOM + JS; `heroSub` statis; info meter tetap di KPI + Peringatan | §7 |
| 6 | Stok nama panjang tidak terpotong rapi | Mobile ≤640px: baris stok jadi kartu 2-baris (nama lebar penuh, wrap per kata); tabel desktop tidak berubah | §8 |
| 7 | Garis kuning navbar sejajar | Garis aktif terpusat matematis di tiap slot (`left:50%` + `translateX(-50%)`), lebar & tinggi identik untuk 5 slot termasuk Input & Profil | §3.3 |
| 8 | Monitoring submenu per section; awal diagram/angka ditonjolkan; detail halaman masing-masing | Tab Ringkasan/Utility/Kalibrasi/Sparepart yang benar-benar menyaring section (bukan scroll); tiap tab: angka/diagram besar dulu, maks 5 baris, CTA ke halaman detail yang sudah ada | §9 |
| 9 | Profil navbar berfungsi, profil atas hilang | Avatar topbar dihapus; Profil di bottom nav membuka panel profil langsung (bukan memicu tombol atas); panel jadi bottom-sheet di mobile | §10 |
| 10 | Konsisten tiap role | Kerangka nav/topbar/hero/monitoring identik untuk 6 role; yang beda hanya isi sheet Input & daftar modul Lainnya sesuai hak | §11 |

**Di luar scope (jangan disentuh):** logika backend, rumus, status internal `TERLAMBAT`, hak akses per role, isi form input, PM/CM/WO (tetap HOLD), data stok/buffer/harga (tidak mengarang).

---

## 2. Keadaan saat ini (bukti dari kode)

| Hal | Saat ini | Lokasi `main.go` |
|---|---|---|
| Urutan bottom nav | Profil · Lainnya · Input · Beranda · Monitoring (terbalik dari mandat baru) | `buildNav()` ±3319–3327 |
| Garis kuning aktif | `left:6px;transform:none;width:44px` — tetap dari tepi kiri slot, jadi tidak terpusat dan beda posisi relatif di 320 vs 430px; aturan lama `left:50%` (±2104) tertimpa aturan ±2245 | ±2245 |
| Profil bawah | Hanya `navProfile.click() → $('profileBtn').click()`; kalau tombol atas dihapus, profil bawah mati. `markNav()` tidak pernah menandai Profil aktif | ±3330, `markNav()` ±3399–3422 |
| Hamburger | `#menuBtn` di topbar membuka sheet "Semua modul" yang sama dengan Lainnya (duplikat pintu) | ±2445, ±3284, ±3331 |
| Brand topbar | Ikon 32px + **"ESS"** / "Plant Banjarmasin"; sub hilang ≤430px, ikon hilang ≤360px | ±2446–2447, ±2025–2026, ±2180–2182 |
| Badge lonceng | `.dot` min 16×16, `top:3px;right:3px`, ring `2px solid var(--bg)` padahal topbar berlatar `var(--card)` → ring terlihat kotor; tanpa cap angka; font `--t-micro` tanpa tabular | ±1825, ±2184, `renderAlerts()` ±3910 |
| Hero | `#opPill` menampilkan "● N meter utility belum diisi" / "4 meter utility lengkap"; `heroSub` berubah "— utility lengkap" | ±2457, `renderBeranda()` ±4142–4147 |
| Label Terlambat | Pill di antrean perhatian (2 grup), ubox utility, mcard monitoring, KPI sub, tile + pill kalibrasi monitoring, filter kalibrasi, sub "Sudah, belum, dan terlambat." | ±3823, ±3833, ±4074, ±4170, ±3940, ±5757, ±5765, ±2783, ±2508 |
| Stok mobile | `table-layout:fixed`, kolom Nama hanya 23% (±75px di 390px) + `overflow-wrap:anywhere` dari `table.rep td` (±2295) menimpa `overflow-wrap:normal` (±2282) → nama panjang patah di tengah kata, tombol Nonaktifkan menumpuk di sel nama | ±2285–2299, render ±4344–4362 |
| Monitoring | Tab Utility/Kalibrasi/Sparepart hanya `scrollIntoView`; ketiga section selalu tampil bertumpuk; `PARAM_SPEC.monitoring.tab` hanya `['utility','sparepart']` (kalibrasi tidak bisa di-deep-link) | ±2485–2527, ±3352, ±5795–5801 |
| Role | `canInput` = admin/administrator/operator/spv/shiftleader; `canIssue` + sparepart; management tidak menginput. Sheet Input untuk management = keadaan kosong + 2 tombol | ±3140–3142, `openQuick()` ±3258–3300 |

Token yang dipakai spec ini (sudah ada, jangan buat token baru kecuali disebut): `--brand #0B4EA2`, `--brand-2 #1F7AC2`, `--slate #475569`, `--card`, `--line`, `--t-micro .6875rem`, `--t-label .75rem`, `--t-sm .8125rem`, `--t-body .875rem`, `--font-body` Inter, `--font-display` "Space Grotesk" (±1409–1476, ±2146–2172).

---

## 3. Bottom navigation — urutan, slot, garis kuning

### 3.1 Urutan & isi slot (final, tidak nego)

```
[ Beranda ] [ Monitoring ] [  ⬤ Input  ] [ Lainnya ] [ Profil ]
   house       gauge         zap (circ)     ellipsis    avatar inisial
```

- DOM order = visual order (tanpa `order`/`row-reverse`): tulis ulang string `innerHTML` di `buildNav()` persis urutan di atas. Beranda `data-nav="beranda"` ikon `ICONS.beranda`, Monitoring `data-nav="monitoring"` ikon `ICONS.utility` (gauge), Input `#quickBtn.center` lingkaran `--brand-2` ikon zap kuning `#FFD23F` (pertahankan ±2177–2178), Lainnya `#moreBtn` ikon `ICON2.more`, Profil `#navProfile` `.nav-ava` inisial 24px.
- Label teks selalu tampil di bawah ikon (11px / `.6875rem`, `white-space:nowrap` — label terpanjang "Monitoring" muat di slot 64px pada 320px; **hapus** `overflow-wrap:anywhere` pada `.bottomnav button span` ±2100 yang membuat label bisa patah).
- Grid tetap `repeat(5,minmax(0,1fr))`, tinggi `64px + safe-area`, tiap tombol `min-height:56px`, area sentuh ≥44×44. Input tetap menonjol `-12px` dengan lingkaran 48px (pertahankan ±2019, ±1659).
- Desktop ≥1024px: bottom nav tetap disembunyikan, sidebar yang berlaku (±2327). Urutan sidebar tidak diubah kecuali §11.

### 3.2 Keadaan aktif (`markNav`)

- `NAV_PARENT` (±3349) dipertahankan apa adanya: `utility-input/poc/sparepart-input/sparepart-pakai → input`, sisanya selain beranda/monitoring `→ lainnya`. Itu sudah benar untuk urutan baru.
- Tambah: Profil **tidak pernah** jadi `active` karena rute (profil adalah panel, bukan halaman) — tetapi saat panel profil terbuka, Profil mendapat gaya aktif visual (warna `--brand`, label 700, garis kuning) + `aria-expanded="true"`. Saat panel tutup, gaya itu lepas dan slot rute aktif kembali bergaris. Ini membuat garis kuning selalu tepat satu dan selalu sejajar (§3.3).
- Lainnya & Input: pertahankan logika `active` + `aria-current="page"` yang sudah ada (±3405–3412), samakan untuk Beranda/Monitoring.

### 3.3 Garis kuning sejajar (perbaikan akar masalah)

Akar masalah: `left:6px` tetap (±2245) — di slot 78px (390px) garis 44px mulai di 6px (pusat garis 28px, pusat slot 39px → meleset 11px); di slot 64px (320px) meleset 4px. Karena itu terlihat "tidak sejajar" dan beda-beda per slot/perangkat.

Ganti **satu-satunya** aturan garis (hapus aturan ±1657, ±2104, ±2245 yang saling menimpa; sisakan satu blok di akhir cascade):

```css
.bottomnav button{position:relative}
.bottomnav button.active::before{
  content:'';position:absolute;top:0;left:50%;transform:translateX(-50%);
  width:44px;max-width:62%;height:3px;border-radius:0 0 3px 3px;background:#F5B301;
}
.bottomnav button.center.active .circ{box-shadow:0 0 0 3px #F5B301,0 4px 10px rgba(0,38,140,.28)}
```

- Berlaku identik untuk kelima slot, termasuk Input (garis di tepi atas nav, sejajar garis slot lain — lingkaran Input yang menonjol ke atas tidak menggeser garis karena `top:0` terhadap tombol, bukan lingkaran) dan Profil saat panel terbuka.
- Verifikasi geometri: pusat garis = pusat slot ±0,5px di 320/360/390/430px untuk tiap slot aktif bergantian (ukur dengan `getBoundingClientRect` di QA, §13).
- Sidebar desktop: pertahankan `box-shadow:inset 3px 0 0 #F5B301` pada `.sidenav button.active` — bahasa aksen yang sama, arah vertikal.

> Skill: **better-layout** "Align to shared edges" + "Order by importance / visual order = DOM order"; **ui-ux-pro-max** prioritas 9 Navigation "Bottom nav ≤5, predictable" dan prioritas 2 Touch "min 44×44, 8px+ spacing"; **better-ui** "exact values" (satu nilai garis, bukan tiga aturan bertumpuk) + "one icon library / currentColor, fill = active".

---

## 4. Hapus label "Terlambat" (semua permukaan terlihat)

Prinsip: kata **"Terlambat"/"terlambat" tidak tampil lagi di UI mana pun** (pill, judul, sub, tile, filter, aria-label, tooltip). Informasi tidak hilang — diganti fakta netral yang lebih berguna: tanggal terakhir / tanggal jatuh tempo + selisih hari. Status internal `computed_status==='TERLAMBAT'`, `kind:'input_terlambat'/'kalibrasi_terlambat'`, dan parameter URL `filter=terlambat` **tetap** (kompatibilitas tautan lama & backend); yang berubah hanya teks tampil.

| Lokasi | Sekarang | Menjadi |
|---|---|---|
| Antrean perhatian, grup input (±3823) | pill `Terlambat`, judul "N input terlambat diisi" | pill dihapus; judul **"N input belum diisi"**; meta tetap "nama · terakhir lengkap {tgl}" (sudah faktual) |
| Antrean perhatian, grup kalibrasi (±3833) | pill `Terlambat`, judul "N alat kalibrasi terlambat" | pill dihapus; judul **"N alat kalibrasi lewat jadwal"**; meta "Periode {periode} · jatuh tempo {tgl terawal}" |
| Ubox utility Beranda (±4074) | sub `Terlambat` (merah) / `Belum diisi` | selalu **"Belum diisi"**; warna: merah `--c-stok` bila ≥2 hari, kuning `--c-warn` bila hari ini — warna membawa urgensi, kata tetap netral. `detailAria` ±4075: "belum diisi, data terakhir {tgl} ({ageLabel})" |
| MCard Monitoring utility (±4170) | pill `Terlambat` / `Belum diisi hari ini` | pill **"Belum diisi"** (`wait` bila hari ini, `bad` bila ≥2 hari — kelas warna dipertahankan, teks disamakan) |
| KPI Kalibrasi Beranda (±3940) | sub "N terlambat" | sub **"N lewat jadwal"** (kelas `bad` tetap) |
| Tile kalibrasi Monitoring (±5757) | tile `Terlambat` / "perlu ditindaklanjuti" | tile **"Lewat jadwal"** / sub "perlu ditindaklanjuti" atau "tidak ada" |
| Baris kalibrasi Monitoring (±5765) | pill `Terlambat N hari` | pill **"Lewat jadwal · N hari"** (kelas `bad` tetap); baris jatuh tempo tidak berubah |
| Halaman Kalibrasi: filter (±2783), pill baris (±4950), ringkasan (±4942), keadaan kosong (±4956) | chip `Terlambat`, pill `Terlambat N hari`, "N terlambat", "Tidak ada alat terlambat." | chip **"Lewat jadwal"** (`data-calf="terlambat"` tetap), pill "Lewat jadwal · N hari", "N lewat jadwal", "Tidak ada alat yang lewat jadwal." |
| Sub kartu kalibrasi Monitoring (±2508) | "Sudah, belum, dan terlambat." | **"Sudah, belum, dan yang lewat jadwal."** |
| Keadaan kosong Monitoring (±5766) | "Tidak ada kalibrasi terlambat atau jatuh tempo." | **"Tidak ada kalibrasi yang lewat jadwal atau jatuh tempo."** |
| Notifikasi backend tampil (±539–565) | "kalibrasi terlambat N hari", "input terlambat diisi" | "kalibrasi lewat jadwal N hari", "input belum diisi" — samakan bahasa di semua pintu |

- Jangan mengganti dengan sinonim menghakimi lain ("Telat", "Keterlambatan"). Dua istilah final saja: **"Belum diisi"** (input) dan **"Lewat jadwal"** (kalibrasi).
- Bukti selesai: `grep -in "terlambat" main.go` hanya menyisakan identifier internal (`TERLAMBAT`, `input_terlambat`, `filter=terlambat`, komentar) — nol string tampil; screenshot Beranda/Monitoring/Kalibrasi dengan data lewat jadwal.

> Skill: **impeccable** mode Operate ("scanability, consistency… brand lives in precise details") + perintah `clarify` (UX copy); **ui-ux-pro-max** prioritas 8 Forms & Feedback "error clarity" — fakta (tanggal, selisih hari) lebih jelas daripada label penilaian; **better-typography** "natural case" (teks disimpan apa adanya, bukan diteriakkan).

---

## 5. Badge notifikasi profesional (lonceng topbar)

Keadaan sekarang (±1825, ±2184, ±3910): badge 16px, ring warna `--bg` di atas topbar `--card` (ring kotor), angka tanpa cap & tanpa tabular, posisi `top:3px;right:3px` terhadap tombol 44px membuat badge menempel tepi tombol, bukan bahu ikon.

Spesifikasi final (satu blok CSS, hapus aturan `.dot` lama yang bertumpuk ±1661/±1825/±2020–2021 untuk konteks lonceng):

```css
#bellBtn{position:relative}
#bellBtn .dot{
  position:absolute;top:4px;right:4px;            /* bahu ikon 22px di tombol 44px */
  min-width:18px;height:18px;padding:0 5px;
  display:grid;place-items:center;
  background:#D92D20;color:#fff;                    /* merah solid, bukan --trend-red tema */
  font-size:.6875rem;font-weight:700;line-height:1;
  font-variant-numeric:tabular-nums;white-space:nowrap;
  border-radius:999px;border:2px solid var(--card); /* ring = warna permukaan topbar */
  pointer-events:none;
}
#bellBtn .dot[hidden]{display:none}
```

- **Isi:** `q.total` dari `attentionQueue()` (sumber sama dengan antrean Beranda & panel lonceng — satu angka, tiga pintu, tidak boleh beda). Cap tampilan: `>99` → `99+`. `0` → `hidden` (tidak ada badge kosong/“0”).
- **Dark mode:** ring tetap `var(--card)` (mengikuti permukaan), merah tetap `#D92D20` dengan teks putih (kontras ≥4,5:1 untuk teks 11px bold di atas merah ini; verifikasi di QA). Jangan pakai `--trend-red` yang berubah per tema (±1412/±1447) untuk badge — badge harus stabil dikenali.
- **Aksesibilitas:** badge `aria-hidden="true"` (angka dibacakan lewat label tombol); `aria-label` lonceng tetap diperbarui `renderAlerts()`: "Perlu perhatian, N item" / "Perlu perhatian" bila 0 (±3911, pertahankan, tambahkan cap tidak berlaku di aria — sebut angka sebenarnya).
- **Gerak:** tidak ada animasi denyut/goyang. Satu-satunya umpan balik: perubahan angka. Hormati `prefers-reduced-motion` (sudah global).
- **Konsistensi:** badge yang sama persis dipakai bila kelak ada badge di slot Lainnya/Profil — jangan buat varian kedua. Sidebar `.badge` (±233x, kuning lembut) adalah pola berbeda untuk hitungan di menu samping; samakan radius/font tabular, warna boleh tetap lembut karena konteksnya bukan alarm.
- Bukti: screenshot 390px keadaan 0 / 3 / 12 / 120 item (data uji), badge tidak menggeser ikon, tidak terpotong tepi topbar, ring bersih di terang & gelap.

> Skill: **better-ui** "exact values, optional polish" + "shadows for elevation, borders for structure" (ring 2px = pemisah struktur dari ikon); **better-typography** "tabular numbers on changing values" + "nowrap on badges"; **ui-ux-pro-max** prioritas 1 Accessibility (kontras 4,5:1, label ikon) & prioritas 2 (tanpa hover-only, umpan balik seketika).

---

## 6. Topbar: tanpa hamburger, logo ke ujung, nama penuh

### 6.1 Struktur final

```html
<div class="topbar">
  <div class="brand">
    <img class="mark-img" src="icon-192" alt="" width="32" height="32">
    <b>Engineering Smart System</b>
  </div>
  <div class="hdr-actions">
    <button id="searchBtn" …>…</button>
    <button id="bellBtn" …>…<span class="dot" id="bellDot" hidden aria-hidden="true"></span></button>
    <!-- profileBtn DIHAPUS (§10) -->
  </div>
</div>
```

- **Hamburger `#menuBtn` dihapus total**: elemen (±2445), binding (±3331), referensi di `closeSheet()` (±3251) dan `openMore()` (±3284 — `sheetTrigger` selalu `$('moreBtn')`). Pintu "Semua modul" satu-satunya = Lainnya di bottom nav (mobile) / sidebar (desktop). Tidak ada fungsi yang hilang.
- **Logo ke ujung:** `.topbar` padding inline mengikuti margin konten (12px; 8px di ≤380px — pertahankan ±2180/±2301), brand mulai persis di tepi padding itu, tanpa tombol sebelum logo. Ikon 32×32 radius 9px `flex:none` (pertahankan ±1482). Hapus aturan yang menyembunyikan ikon ≤360px dan sub ≤430px (±2025–2026) — tidak relevan lagi.
- **Nama penuh:** teks **"Engineering Smart System"** menggantikan "ESS" + "Plant Banjarmasin" (±2447). Sub plant dihapus dari topbar (sudah ada di hero & profil). `alt` ikon dikosongkan (`alt=""`, dekoratif karena nama tertulis di sebelahnya).

### 6.2 Tipografi nama (font rapi)

```css
.topbar{height:52px;display:flex;align-items:center;gap:10px}
.topbar .brand{display:flex;align-items:center;gap:10px;flex:1;min-width:0}
.topbar .brand b{
  font-family:var(--font-display); /* Space Grotesk — sama dengan h1/h2 */
  font-size:.9375rem;font-weight:650;letter-spacing:-.01em;line-height:1.15;
  color:var(--brand);white-space:nowrap;
}
@media(max-width:359px){
  .topbar .brand b{font-size:.875rem;white-space:normal;text-wrap:balance;max-width:11ch}
}
```

- ≥360px: satu baris utuh. Hitungan: ikon 32 + gap 10 + teks ±168px (15px Space Grotesk 650) + aksi 44×2 + padding 24 ≈ 322px — muat di 360/390/430 tanpa menyentuh tombol.
- 320px: nama membungkus **dua baris seimbang** ("Engineering Smart" / "System") dengan `text-wrap:balance`, tinggi topbar tumbuh (`min-height:52px`, bukan `height` kaku) — tidak ellipsis, tidak terpotong, tidak mengecil di bawah 14px. Ini satu-satunya pengecualian wrap; uji visual wajib di 320px.
- Warna `--brand` terang; dark mode `--brand` sudah terang (#7FA0EE, ±2150) — kontras di atas `--card` gelap terverifikasi di QA.
- Tombol cari & lonceng tetap 44×44 ikon 22px; jarak antar tombol 0 dengan hit-area tidak tumpang tindih (pertahankan `.hdr-actions` ±1821), ikon stroke 1,65 konsisten.

> Skill: **better-layout** "Order by importance" (identitas di tepi awal), "Plan for growth and clipping" (nama panjang tidak boleh terpotong — wrap seimbang, bukan ellipsis), "Content bleeds, controls float" (topbar sticky, `scroll-padding` sudah 56px); **better-typography** "letter-spacing by size" (−0,01em di ≥15px display), "text-wrap:balance untuk heading pendek", lantai ukuran UI 12–14px; **impeccable** `typeset` + brief wins (nama penuh adalah brief owner, bukan pilihan gaya); **ui-ux-pro-max** prioritas 9 (satu pintu per tujuan — hamburger duplikat Lainnya dihapus).

---

## 7. Hero Beranda: tanpa catatan meter

- Hapus elemen `<span class="op-pill" id="opPill">` dari hero (±2457) dan seluruh blok JS yang mengisinya di `renderBeranda()` (±4142–4147), termasuk cabang yang mengubah `heroSub` menjadi "… — utility lengkap."
- Hero final: baris tanggal (`#crumbDate`), `h1` sapaan + nama depan, `heroSub` **statis** "Ini keadaan plant Banjarmasin hari ini." Tinggi hero menyusut alami; jangan ganti dengan pill/catatan lain.
- Informasi meter belum diisi **tidak hilang**: tetap di KPI "Utility belum diisi" (±3944), ubox per meter (§4), antrean Peringatan Operasional, dan badge lonceng (§5). Hero kembali jadi sapaan, bukan papan status kedua.
- CSS `.op-pill` (±2190–2192) dihapus agar tidak jadi dead code.
- Bukti: screenshot Beranda keadaan meter belum lengkap & lengkap — hero identik di kedua keadaan.

> Skill: **impeccable** `distill` (strip to essence) + mode Operate (satu sumber status per layar); **better-layout** "One primary action per view" & grouping (status berkelompok di KPI/peringatan, bukan menempel di sapaan); **ui-ux-pro-max** prioritas 8 "progressive disclosure / overwhelm upfront" dihindari.

---

## 8. Stok: nama material panjang terbaca utuh

### 8.1 Masalah akar

Di ≤640px tabel stok `table-layout:fixed` dengan Nama 23% (±2288–2291) → ±75px di 390px, ±64px di 320px. `table.rep td{overflow-wrap:anywhere}` (±2295) menimpa `td.wrap{overflow-wrap:normal}` (±2282) karena urutan cascade, sehingga nama seperti "BEARING BALL 6205 ZZ SKF" patah di tengah kata ("BEARI/NG…"), baris jadi sangat tinggi, dan tombol Nonaktifkan (`.aksi-mobile`) ikut menumpuk di sel sempit itu. Nama adalah identitas utama material — kolom tersempit justru untuk isi terpanjang: terbalik.

### 8.2 Keputusan: mobile jadi daftar kartu, desktop tetap tabel

Satu DOM yang sama (tabel semantik dipertahankan untuk pembaca layar & desktop), ditata ulang dengan CSS grid di ≤640px. Jangan render dua DOM (duplikasi id/aksi & risiko beda data).

Struktur sel yang dibutuhkan dari render (±4344–4362): beri kelas eksplisit per sel — `col-kode`, `col-nama` (pengganti `wrap`), `col-satuan`, `col-stok`, `col-buffer`, `col-harga`, `col-nilai`, `col-kelas`, `col-aksi`. Teks nama tetap `namaTampil(m.name)` utuh, tanpa pemotongan di JS.

```css
@media(max-width:640px){
  table.stocktbl,table.stocktbl tbody{display:block;width:100%}
  table.stocktbl thead{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
  table.stocktbl tr{
    display:grid;gap:2px 12px;padding:12px 2px;
    grid-template-columns:minmax(0,1fr) auto;
    grid-template-areas:"nama kelas" "kode stok" "aksi buffer";
    border-bottom:1px solid var(--line);
  }
  table.stocktbl td{display:block;border:0;padding:0;overflow:visible;white-space:normal}
  table.stocktbl .col-nama{grid-area:nama;font-size:.875rem;font-weight:650;line-height:1.35;
    overflow-wrap:break-word;hyphens:auto}              /* patah per kata, tidak pernah ellipsis */
  table.stocktbl .col-kode{grid-area:kode;color:var(--slate);font-size:.75rem;
    font-variant-numeric:tabular-nums;overflow-wrap:break-word}
  table.stocktbl .col-kelas{grid-area:kelas;justify-self:end;align-self:start}
  table.stocktbl .col-stok{grid-area:stok;justify-self:end;text-align:right;
    font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}
  table.stocktbl .col-buffer{grid-area:buffer;justify-self:end;text-align:right;
    color:var(--slate);font-size:.75rem;font-variant-numeric:tabular-nums}
  table.stocktbl .col-buffer::before{content:'Buffer '}
  table.stocktbl .col-aksi{grid-area:aksi;justify-self:start}
  table.stocktbl .col-satuan,.col-harga,.col-nilai{display:none} /* seperti sekarang */
}
```

- **Nama mendapat lebar penuh baris pertama** (dikurangi chip Kelas di kanan): nama 40+ karakter membungkus 2 baris rapi per kata di 390px, 2–3 baris di 320px. Tidak ada `text-overflow:ellipsis`, tidak ada `line-clamp`, tidak ada `overflow-wrap:anywhere` pada nama/kode (hanya `break-word` untuk token tunggal yang benar-benar lebih lebar dari baris, mis. kode tanpa spasi).
- Baris kedua: kode (meta, slate) kiri ↔ stok tebal kanan. Baris ketiga: aksi (bila berhak) kiri ↔ "Buffer N" kanan. Tanpa aksi (role tanpa hak kelola), area aksi kosong dan baris tetap rapi — grid area tetap, tidak melompat.
- Satuan tetap menyatu di teks stok ("10 pcs", seperti `stokTxt` sekarang); harga/nilai tetap tersembunyi di mobile (keputusan lama dipertahankan), tampil di ≥641px.
- Hapus aturan lama yang bertabrakan: lebar persen kolom ±2288–2291, `.aksi-mobile` (tombol cukup sekali di `col-aksi`; hapus duplikasi tombol di sel nama ±4356), dan pastikan `table.rep td{overflow-wrap:anywhere}` (±2295) tidak lagi mengenai `stocktbl` (beri pengecualian `table.stocktbl td{overflow-wrap:break-word}` sesudahnya dalam cascade).
- Chip Kelas (Fast/Slow/Critical) `white-space:nowrap` dipertahankan (±2279); tombol aksi min-height 44px di mobile (naikkan dari `.stockact` 32px ±2300 khusus konteks ini — target sentuh).
- Pola yang sama berlaku untuk daftar stok ringkas di Monitoring (`renderMonitoringSpare` ±5645) dan hasil pencarian material: nama `overflow-wrap:break-word`, bukan `anywhere` (perbaiki `.row .main strong` ±1631 menjadi `break-word`).
- Bukti: data uji nama terpanjang nyata dari master (ambil 3 nama terpanjang `DATA.materials`) di 320/390px — terbaca utuh, tidak patah tengah kata, stok & kelas tidak terdorong keluar.

> Skill: **better-layout** "Plan for growth and clipping" + tabel deteksi `minmax(0,1fr)`/`min-width:0` untuk anak flex/grid berisi teks panjang; "Order by importance — identifying content leads, metadata trails" (nama dulu, kode meta, angka kanan); **better-typography** "Wrap deliberately" (`break-word` untuk token panjang, `nowrap` untuk badge/angka) & "Truncate with a way back" — di sini dipilih tidak memotong sama sekali karena nama adalah identitas; **ui-ux-pro-max** prioritas 5 Layout & Responsive (tanpa scroll horizontal, mobile-first) & prioritas 2 (target sentuh 44px); **impeccable** `adapt` (perangkat kecil) + `harden` (kasus tepi data panjang).

---

## 9. Monitoring: submenu per section, angka/diagram dulu, detail di halamannya

### 9.1 Masalah akar

Tab sekarang hanya menggulir halaman yang memuat ketiga section sekaligus (±5795–5801); pengguna tetap harus melewati semua isi, tab tidak menyaring apa pun, dan `tab=kalibrasi` tidak valid di URL (±3352). Awal halaman langsung daftar meter, bukan ringkasan angka/diagram.

### 9.2 Arsitektur informasi final

Empat tab submenu (segmented `.segnav` yang sudah ada, gaya dipertahankan): **Ringkasan · Utility · Kalibrasi · Sparepart**. Satu tab aktif = satu section terlihat (`hidden` pada section lain). Deep-link `#monitoring?tab=ringkasan|utility|kalibrasi|sparepart`, default `ringkasan`.

| Tab | Awal section (ditonjolkan) | Isi ringkas (maks) | CTA detail → halaman yang sudah ada |
|---|---|---|---|
| **Ringkasan** (default) | Diagram tren biaya utility 7 hari (pakai `trendBox`/bar chart yang ada) + 4 angka besar: Biaya utility hari ini, Meter terisi `n/5`, Kalibrasi lewat jadwal, Material stok habis | 3 baris "perlu dilihat" teratas dari `attentionQueue()` | Tiap angka adalah tombol ke tab terkait; "Lihat semua perhatian" → `peringatan` |
| **Utility** | 5 mcard meter (angka pemakaian besar, pill status §4) + diagram tren dengan pemilih 7/14/30 hari (pertahankan ±2496–2500) | Daftar meter saja, tanpa riwayat panjang | "Riwayat pemakaian" → `utility-riwayat`; "Input utility" → `utility-input` (hanya role berhak input, §11) |
| **Kalibrasi** | 4 tile angka: Sudah · Belum · Lewat jadwal · Jatuh tempo (pertahankan `monCalSum`, teks §4) | Maks 5 baris terdekat (lewat jadwal dulu, lalu jatuh tempo) | "Lihat jadwal" → `kalibrasi` (halaman penuh + filter) |
| **Sparepart** | 4 tile angka: Material · Stok habis · Stok menipis · Pemakaian menunggu (pertahankan `monSpareSum`) | "Sering diganti" maks 5 baris + "Stok perlu perhatian" maks 5 baris | "Lihat stok" → `sparepart`; "Riwayat pemakaian" → `sparepart-riwayat` |

Aturan isi: Monitoring **hanya membaca** (subjudul halaman dipertahankan ±2484). Tidak ada form, tidak ada aksi ubah data di Monitoring; semua tindakan di halaman detail. Angka besar memakai skala yang ada: tile `.sumtile .v` 750 tabular, mcard-big 1rem–1,125rem; diagram tidak lebih tinggi dari ±180px di mobile agar angka & CTA terlihat tanpa gulir jauh.

### 9.3 Perilaku tab (implementasi)

- Tambah tombol tab `data-mon="ringkasan"` di `#monTabs` (±2485) dan section `#monRingkasan`; section lama `#monUtility/#monKalibrasi/#monSparepart` dipertahankan.
- Klik tab: set `aria-pressed`, tampilkan section target saja (`hidden`), `setUrlState('monitoring',{tab},true)`, gulir ke atas section (bukan `scrollIntoView` ke tengah halaman). Ganti handler ±5795–5801 seluruhnya.
- `PARAM_SPEC.monitoring.tab` → `['ringkasan','utility','kalibrasi','sparepart']`, `PARAM_DEFAULT.monitoring.tab='ringkasan'` (±3352, ±3358). Tautan lama `#monitoring?tab=utility` tetap bekerja; `#monitoring` polos membuka Ringkasan.
- `applyUrlState('monitoring')` (±3430) menerapkan tab dari URL (tombol Back/Forward memulihkan tab) lalu `renderMonitoringAll()`.
- Render malas per tab: diagram tren hanya dirender saat tab Ringkasan/Utility terlihat (hindari SVG lebar 0 saat `hidden`); `renderFreq()` hanya saat tab Sparepart dibuka pertama kali / rentang berubah.
- Keadaan kosong tiap tab tetap informatif satu baris + CTA (pola `.empty` yang ada), bukan section kosong tanpa penjelasan.
- Submenu tidak menempel (sticky) — topbar sudah sticky; dua chrome menempel memakan layar 390px. Tab cukup di awal halaman.

> Skill: **better-layout** "One primary action per view" + "Prefer a short view that links deeper over one long view that shows everything" (persis mandat: ringkas di Monitoring, detail di halaman masing-masing); "Order by importance" (angka/diagram sebelum daftar); **ui-ux-pro-max** prioritas 9 Navigation (deep linking, back behavior dapat diprediksi), prioritas 10 Charts & Data (legenda/keterangan diagram, tidak mengandalkan warna saja — pertahankan caption tren yang ada), prioritas 8 progressive disclosure; **impeccable** mode Operate (scanability di atas ekspresi) + `layout` (hierarki & ritme section).

---

## 10. Profil: dari navbar, bukan dari atas

### 10.1 Perubahan struktur

- **Hapus avatar topbar** `#profileBtn` + `#avatarInit` (±2451) dan CSS `.avatar` yang hanya untuk itu (±1826–1827, ±2183). Topbar kanan tinggal Cari + Lonceng (§6).
- **Profil bottom nav membuka panel langsung.** Refaktor handler profil (±5395–5412) menjadi `function openProfile(trigger)`; `#navProfile` memanggil `openProfile($('navProfile'))`. Hapus rantai `navProfile → profileBtn.click()` (±3330) — tidak ada lagi ketergantungan pada elemen yang dihapus.
- Isi panel tidak berubah: nama, role + "Plant Banjarmasin", pilihan tema Terang/Gelap/Otomatis, Ubah kata sandi, Keluar, versi ESS. Inisial di `.nav-ava` dihitung sama seperti sekarang (±3321).

### 10.2 Perilaku panel dari bawah

- Mobile ≤1023px: panel profil tampil sebagai **bottom sheet** menempel di atas bottom nav (bukan popover kanan-atas `.pop` yang jauh dari pemicu di bawah): `position:fixed;left:12px;right:12px;bottom:calc(76px + env(safe-area-inset-bottom))`, radius 18px, bayangan `--shadow-pop`, animasi naik 180–240ms ease-out yang sudah ada (`essSheet`), `overscroll-behavior:contain`.
- Panel lonceng & pencarian tetap popover atas (pemici di topbar) — panel mengikuti pemicunya, itu yang membuatnya terasa "berfungsi".
- `aria-expanded` pada `#navProfile` disinkronkan di `syncPopExpanded()` (tambah pasangan `['navProfile','profile']`, hapus `profileBtn`); klik di luar panel mengabaikan `#navProfile` (ganti referensi di handler ±5324); Escape menutup dan fokus kembali ke `#navProfile` (`closePop(true)` dengan `popTrigger` yang benar).
- Saat panel profil terbuka, slot Profil bergaya aktif + garis kuning (§3.2); menutup panel mengembalikan garis ke slot rute aktif.
- Desktop ≥1024px: tidak ada bottom nav/topbar; profil diakses dari kaki sidebar (`.sidefoot` nama + role + Keluar, ±2440) — jadikan blok nama/role itu tombol yang membuka `openProfile()` yang sama (tema & ubah kata sandi ikut tersedia di desktop, tidak hilang karena topbar disembunyikan).
- Bukti: ketuk Profil dari tiap rute utama → panel muncul dari bawah, tema bisa diganti, Keluar bekerja, ketuk lagi/Escape/ketuk luar menutup, fokus kembali; tidak ada avatar di topbar pada screenshot mana pun.

> Skill: **ui-ux-pro-max** prioritas 9 (pola navigasi dapat diprediksi, satu pintu profil), prioritas 2 (umpan balik sentuh, target 44px), prioritas 1 (aria-expanded, fokus kembali); **better-ui** "Contain scroll inside overlays" (`overscroll-behavior:contain`) + radius konsentris sheet; **better-layout** "controls distinct from content" & kedekatan pemicu–panel (spatial continuity); **impeccable** `polish` (keadaan panel: buka/tutup/fokus) — polish tidak mengalahkan interaksi yang rusak, dan di sini interaksinya yang diperbaiki dulu.

---

## 11. Konsistensi tiap role

Role yang ada: `administrator/admin`, `operator`, `sparepart` (Admin Sparepart), `spv`, `shiftleader`, `management` (±3140–3142, `roleLabel` ±585x). Aturan: **kerangka identik, isi menyesuaikan hak** — tidak ada role yang melihat urutan nav berbeda, slot hilang, atau label berbeda (otot memori & pelatihan satu kali untuk semua).

| Elemen | Semua role (identik) | Beda per role (hanya isi) |
|---|---|---|
| Bottom nav | 5 slot, urutan §3, label, ikon, garis kuning, tinggi | Inisial Profil = nama pengguna |
| Topbar | Logo + "Engineering Smart System", Cari, Lonceng + badge | Angka badge mengikuti antrean role itu (`attentionQueue` sudah menyaring: sparepart tidak melihat grup input, operator/SL/SPV hanya persetujuan miliknya ±3801–3847) |
| Hero | Tanggal, sapaan, sub statis (§7) | Nama depan pengguna |
| Sheet Input (tengah) | Judul "Input cepat", pola baris yang sama | Isi: operator/SL/SPV/admin → Input utility, Input POC, Pemakaian sparepart; sparepart → Barang masuk, Pemakaian menunggu, Pemakaian, Penyesuaian stok; management → keadaan kosong "Peran Anda tidak menginput data." + tombol Monitoring/Laporan (pertahankan `openQuick` ±3258–3300). Slot Input **tidak disembunyikan** untuk management |
| Sheet Lainnya | Grup & pola baris sama, modul aktif ditandai | Modul Sistem hanya admin; Input Stok hanya sparepart (`MODULE_GROUPS` level ±3220–3226 dipertahankan) |
| Monitoring | 4 tab, urutan, angka/diagram dulu (§9) | CTA "Input utility" hanya role `canInput()`; CTA lain (riwayat, jadwal, stok) untuk semua. Data yang tampil mengikuti hak baca yang sudah ada — spec ini tidak mengubah hak |
| Stok | Tata kartu mobile §8 sama | Tombol Aktifkan/Nonaktifkan hanya `isSparepart()\|\|isAdmin()` (pertahankan); tanpa hak, area aksi kosong tanpa menggeser tata letak |
| Profil | Panel & isi sama (§10) | Nama + label role pengguna |
| Label status | "Belum diisi" / "Lewat jadwal" untuk semua (§4) | — |

- Sidebar desktop mengikuti prinsip sama: grup Ringkasan/Utility/Sparepart/Operasional untuk semua, grup Sistem hanya admin, tombol Input cepat hanya yang berhak (pertahankan `buildNav` ±3334–3343); urutan grup tidak diubah per role.
- Tidak ada gaya khusus per role (warna/tema sama). Perbedaan role tidak pernah ditandai dengan menggeser/menghilangkan chrome.
- Bukti: screenshot 390px Beranda + Monitoring untuk minimal 3 role wakil (operator, sparepart, management) berdampingan — kerangka pixel-identik, isi sheet Input berbeda sesuai tabel.

> Skill: **impeccable** mode Operate ("consistency… patterns the visitor already knows earn their place") + brief wins; **ui-ux-pro-max** prioritas 4 Style Selection (konsistensi, ikon SVG satu bahasa) & prioritas 9 (navigasi dapat diprediksi lintas konteks); **better-layout** "Align to shared edges" (kerangka tidak melompat antar role) & "Hint at hidden content" (modul yang tidak berhak tidak ditampilkan, bukan ditampilkan terkunci tanpa penjelasan — pola yang sudah ada dipertahankan).

---

## 12. Urutan implementasi (satu berkas `main.go`, tanpa regresi)

Kerjakan berurutan; tiap langkah bisa diverifikasi sendiri sebelum lanjut. Jangan menulis ulang cascade CSS — tambahkan satu blok perbaikan bertanggal di akhir `<style>` dan hapus aturan lama yang disebut eksplisit (dead code dibuang, bukan ditimpa diam-diam).

1. **Nav & garis kuning** (§3): urutan `buildNav()`, label nowrap, satu aturan `::before` terpusat, hapus aturan garis lama ±1657/±2104/±2245, gaya aktif Profil saat panel terbuka.
2. **Topbar** (§6): hapus `#menuBtn` + semua referensinya, brand nama penuh + CSS tipografi, hapus aturan sembunyi ikon/sub lama.
3. **Profil** (§10): hapus `#profileBtn`, refaktor `openProfile(trigger)`, sheet bawah mobile, sinkron aria/fokus/klik-luar, kaki sidebar desktop jadi pemicu.
4. **Badge** (§5): satu blok CSS badge, cap `99+`, `aria-hidden`, label tombol tetap.
5. **Hero** (§7): hapus `#opPill` + JS + CSS `.op-pill`, sub statis.
6. **Label Terlambat** (§4): ganti semua teks tampil sesuai tabel (termasuk notifikasi backend ±539–565); identifier internal tidak disentuh.
7. **Stok mobile** (§8): kelas sel eksplisit, grid kartu ≤640px, hapus lebar persen & `.aksi-mobile`, `break-word` menggantikan `anywhere` pada nama.
8. **Monitoring** (§9): tab Ringkasan + section, handler tab menyaring (bukan scroll), `PARAM_SPEC/DEFAULT`, render malas diagram/freq, CTA detail per tab, maks 5 baris ringkas.
9. **Sapuan akhir:** grep `menuBtn|profileBtn|opPill` = 0; grep teks tampil "terlambat" = 0 (§4); changelog + versi UI naik (semver patch/minor sesuai kebiasaan ESS), `changelog.txt` diperbarui.

Yang **tidak** boleh berubah selama implementasi: rute & parameter lama (selain penambahan `tab=ringkasan/kalibrasi`), hak role, rumus/status internal, isi form, data. Tautan lama `#monitoring?tab=utility`, `#kalibrasi?filter=terlambat`, `#sparepart?filter=habis` wajib tetap membuka tampilan yang sama.

---

## 13. Kriteria terima & bukti QA

Lebar uji: **320, 360, 390, 430, 1024px**, tema terang + gelap, `prefers-reduced-motion` sekali. Screenshot mobile 390px wajib dilihat penilai sebelum dinyatakan selesai.

- [ ] Urutan nav Beranda–Monitoring–Input–Lainnya–Profil di semua rute & role; DOM order = visual order.
- [ ] Garis kuning: pusat garis = pusat slot ±0,5px untuk kelima slot (termasuk Input & Profil-saat-panel-terbuka) di 320/390/430px; hanya satu garis terlihat setiap saat.
- [ ] Tidak ada hamburger; logo menempel tepi kiri; "Engineering Smart System" utuh satu baris ≥360px, dua baris seimbang di 320px, tanpa ellipsis di lebar mana pun.
- [ ] Badge: 0 tersembunyi; 3/12 tampil utuh; 120 tampil `99+`; ring bersih terang/gelap; angka = total antrean Beranda = total panel lonceng; aria-label menyebut angka sebenarnya.
- [ ] Hero identik saat meter lengkap & belum lengkap; tidak ada pill/catatan meter di hero.
- [ ] Nol teks "Terlambat" terlihat di Beranda, Monitoring (4 tab), Kalibrasi, ubox, antrean, panel lonceng; pengganti "Belum diisi"/"Lewat jadwal" + tanggal/selisih hari tampil.
- [ ] Stok: 3 nama material terpanjang terbaca utuh di 320/390px tanpa patah tengah kata/ellipsis; stok, buffer, kelas, aksi tidak keluar layar; tidak ada scroll horizontal; desktop ≥641px tabel seperti semula.
- [ ] Monitoring: 4 tab menyaring section (satu terlihat), default Ringkasan dengan diagram + angka besar di awal; tiap tab CTA membuka halaman detail yang benar; Back/Forward memulihkan tab; tautan lama `?tab=utility` tetap bekerja.
- [ ] Profil: ketuk Profil membuka sheet dari bawah di mobile, tema/ubah kata sandi/keluar berfungsi, Escape/klik luar/ketuk ulang menutup, fokus kembali ke Profil; tidak ada avatar topbar; desktop profil dari kaki sidebar berfungsi.
- [ ] Konsistensi role: screenshot operator/sparepart/management berdampingan — kerangka identik, isi Input/Lainnya sesuai hak (§11).
- [ ] Regresi: login, input utility, pemakaian sparepart, persetujuan, laporan — alur utama tetap jalan; tidak ada error konsol baru.

---

## 14. Pemetaan skill → aturan → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spec | Bukti yang dicek |
|---|---|---|---|
| ui-ux-pro-max | Prioritas 9: bottom nav ≤5, deep linking, back dapat diprediksi | 5 slot tetap (§3); tab Monitoring ber-URL + Back memulihkan tab (§9) | Screenshot nav; uji Back/Forward tab |
| ui-ux-pro-max | Prioritas 2: target sentuh ≥44×44, tanpa hover-only | Slot nav 56px, tombol topbar/aksi stok 44px (§3, §6, §8) | Ukur hit-area di 390px |
| ui-ux-pro-max | Prioritas 1: kontras 4,5:1, label untuk tombol ikon | Badge merah/teks putih + aria-label berangka (§5); nama brand kontras terang/gelap (§6) | Cek kontras + pembaca layar label lonceng |
| ui-ux-pro-max | Prioritas 10: diagram tidak mengandalkan warna saja | Caption tren dipertahankan, angka besar mendampingi diagram (§9) | Screenshot tab Ringkasan |
| better-layout | Align to shared edges; order by importance; visual = DOM order | Garis kuning terpusat matematis (§3.3); urutan nav = DOM (§3.1); nama stok memimpin baris (§8) | Pengukuran pusat garis ±0,5px |
| better-layout | One primary action / short view links deeper | Monitoring ringkas + CTA detail (§9); hero tanpa status kedua (§7) | 4 tab, maks 5 baris, CTA benar |
| better-layout | Plan for growth & clipping; `minmax(0,1fr)` | Nama brand wrap seimbang di 320px (§6); nama stok lebar penuh (§8) | Screenshot 320px topbar & stok |
| better-ui | Exact values; satu detail satu cara | Satu aturan garis, satu gaya badge, hapus aturan bertumpuk (§3.3, §5, §12) | Grep aturan lama = 0 |
| better-ui | Overscroll contain di overlay; ikon currentColor, fill = aktif | Sheet profil `overscroll-behavior:contain` (§10); ikon nav terisi berwarna dipertahankan (§3) | Gulir sheet tidak menggulir halaman |
| better-typography | Tabular numbers; nowrap badge; letter-spacing per ukuran; balance untuk judul pendek | Badge & angka stok/monitoring tabular (§5, §8, §9); nama brand −0,01em + balance 320px (§6) | Angka tidak bergeser saat berubah |
| better-typography | Wrap deliberately; truncate hanya dengan jalan kembali | Nama stok `break-word`, tanpa ellipsis/clamp (§8) | Nama terpanjang utuh 320/390px |
| impeccable | Mode Operate: scanability, consistency, presisi detail | Kerangka identik tiap role (§11); angka/diagram dulu (§9) | Screenshot 3 role berdampingan |
| impeccable | `clarify` copy, `distill`, `adapt`, `polish`; brief wins; refinement preserves | "Belum diisi/Lewat jadwal" (§4); hero distill (§7); stok adapt mobile (§8); profil polish interaksi (§10); identitas v1.9.0 dipertahankan (§1) | Grep "terlambat" tampil = 0; screenshot sebelum/sesudah |

*Catatan kejujuran: spec ini ditulis dari pembacaan kode `main.go` saat ini; belum ada implementasi/screenshot hasil — bukti pada kolom kanan adalah syarat untuk implementator, bukan klaim sudah terpenuhi.*
