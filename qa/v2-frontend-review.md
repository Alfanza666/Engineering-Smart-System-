# ESS Go v2 — Rencana Frontend (respons penolakan owner atas v1)

Status: rencana implementasi saja. `main.go` tidak diubah oleh dokumen ini.
Batasan yang dipertahankan: satu `htmlPage` vanilla JS/CSS di `main.go:157`,
tanpa framework/bundler baru, API tidak berubah:
`POST /api/login`, `GET /api/meters`, `GET /api/materials`,
`GET|POST /api/utility`, `GET /api/utility/preview`, `GET|POST /api/poc`,
`GET|POST /api/sparepart/issue`, `POST /api/sparepart/issue/{id}/approve`,
`GET /api/report/daily?date=`.

## 1. Akar masalah v1 (terbukti di kode)

| Keluhan owner | Akar di kode | Perbaikan v2 |
|---|---|---|
| Satu scroll panjang | Tab hanya anchor `#utility/#poc/#sparepart/#laporan` (`main.go:273-276`) dan keempat `<section class="card">` selalu tampil bersamaan (`main.go:280,300,317,336`) | Routing hash per modul; hanya satu view tampil (§2) |
| Dropdown meter terpotong "tarif Rp20.000/r" | Satu `<option>` memuat nama + satuan + tarif (`main.go:402`); lebar select mobile 390px tidak cukup | Option pendek saja; tarif pindah ke kotak info terpisah di bawah select (§4) |
| Tanggal tampil `12/09/2026` | `tgl()` memformat `DD/MM/YYYY` (`main.go:361`); input `type=date` (`main.go:286,305,341`) tampil mengikuti locale browser | `tgl()` → "10 Des 2026" + teks pendamping Indonesia di bawah tiap input tanggal (§5) |
| Tidak ada dashboard | Setelah login langsung form Utility; tidak ada view Beranda, `loadHistory()` memuat semua riwayat sekaligus (`main.go:411`) | View Beranda default dari data API hari ini (§3) |

## 2. Routing tab/hash per modul

- Rute: `#/beranda` (default setelah login), `#/utility`, `#/poc`,
  `#/sparepart`, `#/laporan`. Hash lama `#utility` dsb. dipetakan ke rute baru
  agar tautan lama tidak rusak; hash tak dikenal → `#/beranda`.
- Markup: tiap modul jadi `<section class="card view" data-view="utility" hidden>`
  dst., ditambah section Beranda baru. CSS cukup `.view[hidden]{display:none}`
  (sudah ada aturan `[hidden]` global, pertahankan).
- JS: satu fungsi `route()` membaca `location.hash`, menyembunyikan semua
  `.view`, menampilkan satu view target, memasang `aria-current="page"` pada
  tab aktif, `window.scrollTo(0,0)`, dan memindahkan fokus ke `<h2>` view
  (`tabindex="-1"`) supaya pengguna keyboard/screen reader tahu halaman berganti.
  Daftarkan di `hashchange` dan panggil sekali setelah login/restore sesi.
- Tab: tetap sticky di atas, 5 item (Beranda, Utility, POC, Sparepart, Laporan),
  `min-height:48px`, `overflow-x:auto` di 390px, tab aktif bergaris bawah emas
  + teks tebal (bukan warna saja). Label "Laporan" (bukan "Laporan harian")
  agar kelima tab muat tanpa terpotong di 390px; judul section tetap
  "Laporan harian".
- Muat data per view (lazy), bukan semua di awal: cache sederhana
  `state={meters:null,materials:null,utility:null,poc:null,issues:null}`;
  `loadView(name)` hanya fetch yang belum ada. Setelah POST utility/POC/issue
  atau approve berhasil, kosongkan cache terkait (`utility`/`poc`/`issues`
  + ringkasan Beranda) lalu muat ulang view aktif. Ini menggantikan pola
  `loadHistory()` memuat tiga riwayat sekaligus (`main.go:411-445`).
- State form tidak hilang saat pindah tab (DOM tidak dibongkar, hanya
  disembunyikan). Logout: kembali ke login dan reset hash ke `#/beranda`.

## 3. Beranda dari data API (tanpa angka karangan)

Sumber: `GET /api/report/daily?date=<hari ini>` (utility + POC hari ini),
`GET /api/meters` (total meter), `GET /api/sparepart/issue` (antrean pending).
Fetch paralel dengan `Promise.allSettled` agar satu endpoint gagal tidak
mengosongkan seluruh Beranda; bagian yang gagal menampilkan pesan error jujur
+ tombol "Coba lagi".

Isi Beranda, urut dari atas:

1. Sapaan ringkas + tanggal hari ini format Indonesia: "Rabu, 10 Des 2026"
   (nama hari dari array Indonesia, bukan locale browser).
2. Kartu ringkasan 2 kolom di mobile (`grid-template-columns:1fr 1fr`):
   - "Meter terisi hari ini": `x dari 5` (utility hari ini ÷ total meter).
     Bila belum lengkap, teks pendamping menyebut meter yang belum diisi,
     mis. "Belum diisi: Solar Usage, Listrik WBP".
   - "Biaya utility hari ini": jumlah `cost` utility hari ini (`rp()`).
   - "Hasil produksi hari ini": `pcs` (+ ton bila ada) atau "Belum diisi".
   - "Menunggu persetujuan": jumlah issue `PENDING`; bila peran
     sparepart/admin dan jumlah > 0, kartu jadi tautan ke `#/sparepart`.
   - Peringatan hanya bila ada: reading `SUSPECT` hari ini → baris
     "Ada reading yang perlu dicek" + tautan ke `#/utility`.
3. Aksi cepat: tiga tombol besar "Isi utility", "Isi POC", "Minta sparepart"
   → hash rute masing-masing. Ini menjawab kebutuhan harian tanpa scroll.
4. Aktivitas terakhir: maks. 5 baris gabungan utility/POC/issue terbaru
   (tanggal format Indonesia, nama, nilai ringkas, badge status yang sudah ada).
   Kosong → "Belum ada aktivitas. Mulai dari Isi utility di atas."
5. Keadaan kosong hari ini ditampilkan apa adanya ("Belum diisi"), bukan
   angka contoh. Badge "Trial, data demo" di header dipertahankan.

## 4. Dropdown pendek + info tarif terpisah

- Option meter hanya nama + satuan: `PDAM Produksi (m³)`, `LPG Usage (kg)`,
  `Solar Usage (Liter)`, `Listrik WBP (kWh)`, `Listrik LWBP (kWh)`
  (ganti baris `main.go:402`). Tidak ada tarif di dalam option, jadi tidak
  ada lagi teks terpotong di 390px.
- Di bawah select, kotak info `#meterInfo` (`aria-live="polite"`, latar
  `--preview-bg`, teks 14px) yang diperbarui saat `change` dan saat masters
  selesai dimuat: "Tarif Rp20.000 per m³". Bila riwayat utility sudah
  termuat, tambah "Reading terakhir 20.985,33 m³ pada 9 Des 2026" dari
  reading terbaru meter itu; bila belum ada, jangan tampilkan baris itu.
- Pola sama untuk material (akar sama di `main.go:404`): option hanya
  `Bearing SLS (BRG-001)`; kotak info `#matInfo` di bawahnya:
  "Stok 20 Pcs · Harga terakhir Rp150.000".
- Simpan `state.meters`/`state.materials` dari `loadMasters()` agar info box
  tidak fetch ulang tiap ganti pilihan.

## 5. Tanggal Indonesia "10 Des 2026"

- Ganti isi `tgl()` (`main.go:361`) saja — semua pemanggil (riwayat, pratinjau,
  pesan sukses, laporan) ikut berubah, nol perubahan di tempat lain:

```js
var BULAN=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'];
function tgl(s){if(!s)return'-';var p=s.split('-');
  return p.length===3?Number(p[2])+' '+BULAN[Number(p[1])-1]+' '+p[0]:s}
```

  Parse string `YYYY-MM-DD` manual (bukan `new Date(s)`) agar tidak bergeser
  zona waktu. Nilai kirim ke API tetap ISO dari input `type=date`, tidak berubah.
- Tampilan input `type=date` mengikuti locale browser dan tidak bisa dipaksa
  dari CSS/JS. Karena itu tiap input tanggal (`udate`, `pdate`, `rdate`)
  diberi teks pendamping kecil di bawahnya, diperbarui saat `input`:
  "Terpilih: 10 Des 2026". Dengan begitu owner selalu melihat format
  Indonesia meski picker browser menampilkan format lain.
- Contoh hasil yang wajib lolos cek: `2026-12-10` → "10 Des 2026",
  `2026-09-12` → "12 Sep 2026" (bukan lagi `12/09/2026`).

## 6. Copy UI

Register profesional, netral, lugas; istilah teknis mengikuti pemakaian repo
(reading, Good Issue, POC dipertahankan karena itu istilah kerja di plant).
Tanpa label parenthetical teknis, tanpa JSON mentah, tanpa basa-basi.

| Tempat | Copy v2 |
|---|---|
| Tab | Beranda · Utility · POC · Sparepart · Laporan |
| Judul Beranda | Beranda — sub: "Ringkasan input hari ini, <tanggal Indonesia>." |
| Kartu ringkasan | "Meter terisi hari ini" / "Biaya utility hari ini" / "Hasil produksi hari ini" / "Menunggu persetujuan" |
| Belum diisi | "Belum diisi" + "Belum diisi: <daftar meter>" |
| Aksi cepat | "Isi utility" · "Isi POC" · "Minta sparepart" |
| Info meter | "Tarif Rp20.000 per m³" |
| Info material | "Stok 20 Pcs · Harga terakhir Rp150.000" |
| Pendamping tanggal | "Terpilih: 10 Des 2026" |
| Kosong aktivitas | "Belum ada aktivitas. Mulai dari Isi utility di atas." |
| Gagal muat Beranda | "Ringkasan belum bisa dimuat. Periksa jaringan, lalu coba lagi." + tombol "Coba lagi" |
| Sub Utility | "Isi reading harian per meter. Lihat pratinjau dulu sebelum menyimpan." (pertahankan, sudah lugas) |
| Sub Sparepart | "Permintaan pengambilan dari Store Location 4000. Harga terisi dari harga terakhir, lalu menunggu persetujuan Admin Sparepart." |

Pesan error/sukses yang sudah manusiawi (`humanErr`, `main.go:366-380`)
dipertahankan; hanya format tanggal di dalamnya yang ikut `tgl()` baru.

## 7. CSS yang berubah (semua di dalam `<style>` yang ada)

- `.tabs a[aria-current="page"]{color:var(--ink);border-bottom-color:var(--gold);font-weight:700}`
- `.stat-grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}` +
  `.stat{background:var(--bg);border:1px solid var(--line);border-radius:var(--radius-s);padding:12px}`
  dengan angka `font-variant-numeric:tabular-nums`, label 13px `--muted`.
- `.info-box{background:var(--preview-bg);border:1px solid var(--line);border-radius:var(--radius-s);padding:10px 12px;font-size:14px;margin:-8px 0 16px}`
- `.date-echo{color:var(--muted);font-size:13px;margin-top:4px}`
- `.quick{display:grid;grid-template-columns:1fr;gap:8px}` → 3 kolom ≥720px;
  tombol min-height 48px.
- Pertahankan: palet navy/gold yang ada, `:focus-visible`, target sentuh
  48px, tabel jadi kartu di ≤640px, `prefers-reduced-motion`, `overflow-x:clip`.
  Tidak ada warna/font baru, tidak ada hero, tidak ada gradien.

## 8. Urutan implementasi untuk integrator

1. Markup: tambah section Beranda + `data-view`/`hidden` pada 4 section lama,
   tab ke-5, kotak info `#meterInfo`/`#matInfo`, teks pendamping tanggal.
2. JS: `tgl()` baru + `BULAN`; `route()` + `hashchange`; cache `state` +
   `loadView()` menggantikan `loadHistory()`; `renderBeranda()`;
   option pendek + update info box; pendamping tanggal.
3. CSS §7. Tidak menyentuh handler API/Go di luar `htmlPage`.
4. Uji fungsi nyata: login → Beranda; isi utility (pratinjau → simpan) →
   Beranda berubah; POC; issue → approve sebagai peran lain; laporan.
5. Screenshot mobile 390px tiap rute (Beranda, Utility dengan dropdown
   tertutup + info tarif terlihat, POC, Sparepart, Laporan) dan desktop.

Kriteria lolos: satu modul tampil per rute (tidak ada scroll antar-modul),
dropdown terbaca penuh di 390px, semua tanggal tampil "10 Des 2026",
Beranda menampilkan angka dari API hari itu (atau "Belum diisi" yang jujur),
nol error konsol.

## 9. Pemetaan skill/role → aturan spesifik → keputusan → bukti wajib

| Sumber | Aturan spesifik | Keputusan di rencana ini | Bukti yang wajib dihasilkan integrator |
|---|---|---|---|
| Role Frontend Developer (`engineering-frontend-developer.md`) | "Default requirement: accessibility compliance and mobile-first responsive design"; WCAG 2.1 AA, ARIA, keyboard navigation | Tab `aria-current="page"`, fokus pindah ke `<h2>` view saat rute berganti, info box `aria-live="polite"`, target 48px, aktif tidak ditandai warna saja | Screenshot 390px tiap rute + cek tab keyboard; baris `route()` di diff `main.go` |
| Role Frontend Developer | Performance-first: bundle kecil, lazy loading, Core Web Vitals | Tetap vanilla satu file (tanpa framework), data dimuat per view + cache `state`, bukan tiga riwayat sekaligus seperti `main.go:411` | Diff menunjukkan `loadView()`/cache; tidak ada dependensi baru di `go.mod` |
| Role Frontend Developer | "Proper error handling and user feedback systems" | Beranda `Promise.allSettled`: bagian gagal = pesan jujur + "Coba lagi", bukan halaman kosong/JSON mentah | Screenshot Beranda saat API dimatikan sebagian; log uji fungsi |
| Skill bahasa-indonesia (`SKILL.md`) | Default `netral + profesional + repo-natural + prose_style:lugas`; gaya hanya mengubah prosa, identifier/API tidak diubah | Copy §6 lugas profesional; istilah repo (reading, Good Issue, POC) dipertahankan; nilai API tetap ISO | Tabel copy terpasang di UI (screenshot); payload API tidak berubah di log uji |
| Skill bahasa-indonesia (`references/core.md`) | "Terapkan format angka, tanggal, dan satuan Indonesia hanya pada prosa manusia. Jangan mengubah literal program atau format mesin." | `tgl()` → "10 Des 2026" hanya untuk tampilan; input/API tetap `YYYY-MM-DD`; angka tetap `toLocaleString('id-ID')` | Cek `2026-12-10`→"10 Des 2026" di screenshot riwayat/laporan; request API tetap ISO |
| Skill bahasa-indonesia (`references/core.md`) | Hindari kalke/nominalisasi berat ("melakukan pengecekan" → "mengecek"); mulai dari hasil, tanpa penutup generik | Copy pendek langsung: "Belum diisi", "Isi utility", "Tarif Rp20.000 per m³"; tanpa label parenthetical teknis | Screenshot copy final tiap view |
| Skill bahasa-indonesia (`references/core.md`) | Jangan menebak wilayah/sapaan dari lokasi pengguna | Register netral profesional, tanpa sapaan regional/Banjar di UI plant | Copy §6 tanpa partikel regional |

Catatan: dokumen ini rencana; bukti di kolom kanan belum ada dan menjadi
syarat integrator sebelum v2 dinyatakan selesai.
