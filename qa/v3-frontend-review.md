# ESS v3 — Catatan Implementasi Frontend

Worker: Frontend. Berkas ini catatan untuk integrator; `main.go` tidak diubah worker ini.
Sumber yang dibaca: role `engineering-frontend-developer.md`, skill `bahasa-indonesia/SKILL.md`
+ `references/core.md`, dan `main.go` baris 157–699 (HTML/CSS/JS tertanam + handler API).

Scope layar: **Beranda, Utility, POC, Sparepart, Laporan**. Label modul persis `Utility`,
tanpa keterangan tambahan dalam kurung. Semua angka di layar berasal dari API; tidak ada
angka contoh yang ditampilkan seolah data nyata, dan tidak ada JSON mentah di UI.

## 1. Kontrak API yang dipakai (dari main.go)

| Kebutuhan | Panggilan | Field yang dipakai UI |
|---|---|---|
| Masuk | `POST /api/login` `{email,password}` | `token`, `email`, `role` (`admin`/`operator`/`sparepart`) |
| Daftar meter | `GET /api/meters` | `id`, `name`, `unit`, `tariff` |
| Daftar material | `GET /api/materials` | `id`, `code`, `name`, `stock`, `unit`, `last_price` |
| Riwayat utility | `GET /api/utility` | `meter_id`, `name`, `date`, `value`, `previous`, `usage`, `unit`, `cost`, `status` (`OK`/`SUSPECT`) |
| Pratinjau utility | `GET /api/utility/preview?meter_id=&date=&value=` | sama seperti baris utility, belum tersimpan |
| Simpan utility | `POST /api/utility` `{meter_id,date,value}` | baris tersimpan (201) |
| POC | `GET`/`POST /api/poc` `{date,pcs,weight}` | `date`, `pcs`, `ton` (boleh `null`), `warning` (boleh `null`) |
| Good Issue | `GET`/`POST /api/sparepart/issue` `{material_id,qty,reason,job_ref}` | `id`, `material`, `qty`, `amount`, `reason`, `job_ref`, `status` (`PENDING`/`APPROVED`), `requested_by`, `approved_by` |
| Setujui | `POST /api/sparepart/issue/{id}/approve` | baris issue + `stock_after` |
| Laporan | `GET /api/report/daily?date=` | `date`, `utility[]`, `poc` (boleh `null`), `warnings[]` |

Aturan server yang harus tercermin di UI, bukan dilawan: duplikat tanggal ditolak,
angka meter yang turun ditolak, persetujuan oleh peminta sendiri ditolak, hanya
`sparepart`/`admin` yang bisa menyetujui, stok kurang ditolak. Pesan server diterjemahkan
lewat `humanErr()` (main.go:431) — jangan tampilkan pesan mentah server ke pengguna.

## 2. Struktur DOM per layar

Pertahankan id yang sudah ada agar handler lama tidak putus; elemen baru ditandai `(baru)`.
Shell: `aside.sidebar` (desktop) + `header.topbar` + `nav#bottomNav` (mobile) +
`main` berisi lima `section.screen[data-screen]`. Satu layar aktif pada satu waktu lewat
`go()` (main.go:458); hash `#beranda|#utility|#poc|#sparepart|laporan`.

### Beranda (`data-screen="beranda"`, main.go:313)

```
section.screen
├─ .page-head        h2#greet, p#todayLabel (hari, tanggal, Plant Banjarmasin)
├─ .attn#attn        satu hal paling mendesak + tombol tindakan utama
├─ .card (baru)      h3 "Status hari ini" + ul#todayChecklist + p#todayProgress
├─ .stats#stats      4 tombol ringkasan (biaya utility, POC, utility terakhir, antrean)
├─ .card             h3 "Input cepat" + .quick (4 tombol data-go)
└─ .card.hist        h3 "Aktivitas terakhir" + #activity (daftar .row)
```

Urutan ini disengaja: yang belum beres dulu, angka ringkasan kedua, jalan pintas ketiga.
Checklist tidak digabung ke `.attn` supaya status lengkap tetap terlihat saat semua beres.

### Utility (`data-screen="utility"`, main.go:329)

```
section.screen
├─ .page-head        h2 "Utility", p penjelasan satu kalimat
├─ .card
│  ├─ h3 "Meter" + #meterList (baru, daftar kartu meter dari data, §3)
│  ├─ form#utilityForm
│  │  ├─ select#meter (tetap ada, tersinkron dengan #meterList) + p#meterInfo
│  │  ├─ input#udate[type=date] + p#udateLabel
│  │  ├─ input#uvalue + p bantuan format angka
│  │  ├─ .actions: button#previewBtn, button#saveUBtn[type=submit]
│  │  ├─ .msg#uMsg[role=status]
│  │  └─ .preview#uPreview (hasil pratinjau / tersimpan, dl.kv)
│  └─ #utilityChart (baru, grafik mini SVG meter terpilih, §4)
└─ .card.hist        h3 "Riwayat utility" + #uHistory
```

### POC (`data-screen="poc"`, main.go:353)

```
section.screen
├─ .page-head        h2 "POC", p penjelasan pcs dan ton
├─ .card > form#pocForm
│  ├─ input#pdate[type=date] + p#pdateLabel
│  ├─ input#pcs, input#weight (opsional, label menyebut opsional)
│  ├─ button#savePBtn, .msg#pMsg[role=status]
└─ .card.hist        h3 "Riwayat POC" + #pHistory
```

### Sparepart (`data-screen="sparepart"`, main.go:373)

```
section.screen
├─ .page-head        h2 "Sparepart", p menyebut Store Location 4000 dan persetujuan
├─ .card > form#issueForm
│  ├─ select#mat + p#matInfo (kode, stok, harga terakhir)
│  ├─ input#qty, input#reason, input#job
│  ├─ button#issueBtn, .msg#sMsg[role=status]
└─ .card.hist        h3 "Riwayat Good Issue" + #sHistory
                     (baris PENDING + button[data-approve] bila berhak)
```

### Laporan (`data-screen="laporan"`, main.go:395)

```
section.screen
├─ .page-head        h2 "Laporan harian", p penjelasan
└─ .card > form#reportForm
   ├─ input#rdate[type=date] + p#rdateLabel
   ├─ button#repBtn, .msg#rMsg[role=status]
   └─ #rOut          ringkasan dl.kv (POC, total biaya) + daftar baris utility
```

Layar masuk tetap gerbang sebelum shell. Di v3 hapus nilai awal email/kata sandi dan
daftar akun awal dari kartu masuk; yang tersisa hanya label, kolom, tombol `Masuk`,
dan pesan kesalahan. Aplikasi harus terbaca sebagai alat kerja Plant Banjarmasin.

## 3. Render daftar meter dari data

Sumber: `DATA.meters` dari `GET /api/meters`, digabung `DATA.utility` yang sudah dimuat
`loadAll()` (main.go:471). Jangan tulis nama meter di HTML.

1. Untuk tiap meter, ambil baris utility dengan `meter_id === meter.id`
   (cadangan: `name === meter.name` bila `meter_id` kosong), urutkan `date` menurun.
2. Turunkan: baris terakhir (tanggal, pemakaian, biaya, status), dan apakah ada baris
   bertanggal `today()`.
3. Render satu kartu per meter ke `#meterList`: nama meter, satuan + tarif
   (`unitLabel()`, `rpTarif()`), pemakaian terakhir atau `Belum ada data`,
   label status `Sudah diisi hari ini` / `Belum diisi hari ini`.
4. Kartu adalah `<button type="button">`, bukan `div` klik. Klik kartu: set
   `select#meter.value`, panggil `meterInfo()`, gambar ulang grafik (§4), tandai kartu
   aktif (`aria-pressed="true"`), lalu fokus ke `#uvalue`.
5. `select#meter` tetap dirender dari data yang sama (main.go:475) dan tetap bisa
   dipakai; perubahan select menyinkronkan kartu aktif dan grafik. Dua jalan, satu state:
   nilai `select#meter` adalah sumber kebenaran meter terpilih.
6. Semua teks dari API lewat `esc()` (main.go:420); `id` dipaksa angka (`+m.id`)
   sebelum masuk atribut.
7. Keadaan kosong: `DATA.meters` kosong → tampilkan `Belum ada meter terdaftar.
   Hubungi Admin.` dan nonaktifkan tombol pratinjau/simpan. Jangan biarkan select kosong
   tanpa penjelasan.
8. Setelah `loadAll()` ulang (mis. sesudah simpan), pertahankan meter terpilih:
   simpan `const keep = $('meter').value` sebelum render opsi, pulihkan sesudahnya.
   Hal yang sama untuk `select#mat`. Tanpa ini pilihan pengguna melompat ke meter
   pertama dan pratinjau yang tampil tidak cocok dengan meter terpilih.

## 4. Grafik mini SVG dari riwayat utility

Tanpa pustaka grafik; SVG dibangun sebagai string lalu dimasukkan ke `#utilityChart`.

- **Satu meter, satu satuan.** Grafik hanya untuk meter terpilih. Jangan gabung meter
  bersatuan beda (kWh, m³, kg) dalam satu sumbu — angkanya tidak sebanding.
- Data: baris utility meter terpilih, urut tanggal menaik, ambil 7 terakhir.
  Nilai yang digambar: `usage`, bukan `value` kumulatif.
- Geometri: `viewBox="0 0 320 110"`, padding kiri 8, kanan 8, atas 14, bawah 22.
  Skala y dari 0 sampai `max(usage)`; bila max 0, pakai 1 agar tidak membagi nol.
  Batang (`rect`) lebih mudah dibaca di layar kecil daripada garis untuk data harian
  yang jarang; lebar batang = lebar plot / jumlah titik, sisakan celah 4px.
- Baris `SUSPECT` memakai warna peringatan **dan** tetap disebut di daftar data
  pendamping; warna bukan satu-satunya penanda.
- Label: tanggal singkat (`tgl()` tanpa tahun, mis. `9 Des`) di bawah batang pertama
  dan terakhir saja agar tidak bertumpuk; nilai pemakaian terakhir ditulis sebagai
  teks di judul kartu, mis. `Pemakaian 7 hari terakhir — 1.240 kWh`.
- Aksesibilitas: `role="img"` + `<title>` dan `<desc>` di dalam SVG yang menyebut meter,
  rentang tanggal, dan nilai terbesar. Di bawahnya sediakan daftar teks ringkas
  (tanggal: pemakaian + satuan) yang bisa dibaca pembaca layar; daftar ini juga jadi
  cadangan bila SVG gagal digambar.
- Keadaan data kurang: 0 titik → `Belum ada riwayat untuk meter ini.` (tanpa SVG kosong);
  1 titik → satu batang tetap digambar, judul menyebut `1 data terakhir`.
- Gambar ulang saat: meter berubah, `loadAll()` selesai, dan sesudah simpan berhasil.
  Jangan gambar ulang saat mengetik angka meter — grafik adalah riwayat, bukan pratinjau.

## 5. Checklist status hari ini (Beranda)

Diturunkan dari data yang sudah dimuat, tanpa panggilan API tambahan:

| Item | Selesai bila | Tombol bila belum |
|---|---|---|
| Satu item per meter: `Utility — {nama meter}` | ada baris utility meter itu bertanggal hari ini | `Isi` → layar Utility, meter itu terpilih, fokus `#uvalue` |
| `POC hari ini` | ada baris POC bertanggal hari ini | `Isi` → layar POC |
| `Good Issue menunggu persetujuan` | hanya tampil bila `pendingCount() > 0` | `Lihat` → layar Sparepart |

- Tiap item: penanda status berupa teks `Selesai` / `Belum diisi`, bukan hanya ikon
  atau warna. Item selesai tidak punya tombol.
- Baris ringkasan: `{selesai} dari {total} input hari ini selesai`, total = jumlah meter
  + 1 (POC). Antrean Good Issue tidak masuk hitungan ini karena bukan input harian.
- Bila `DATA.meters` kosong atau data gagal dimuat, checklist menampilkan
  `Status hari ini belum bisa dimuat.` — jangan tampilkan semua selesai.
- `.attn` mengambil item belum selesai pertama sebagai judul; bila semua selesai,
  judulnya `Semua input hari ini lengkap`. Checklist dan `.attn` membaca turunan yang
  sama agar tidak bertentangan.

## 6. Copy Bahasa Indonesia lugas

Register profesional, kalimat pendek, istilah kerja plant dipertahankan (`Utility`,
`POC`, `Good Issue`, `Store Location 4000`) karena itu nama yang dipakai di lapangan.
Hindari label teknis dalam kurung dan kalimat nominalisasi berat.

| Tempat | Copy v3 |
|---|---|
| Judul Utility | `Utility` — sub: `Catat angka meter harian. Lihat pratinjau dulu, baru simpan.` |
| Label angka | `Angka meter saat ini` (bantuan: `Tulis angka yang terbaca di meter.`) |
| Tombol | `Lihat pratinjau`, `Simpan`, `Simpan POC`, `Kirim permintaan`, `Setujui`, `Lihat laporan`, `Masuk`, `Keluar` |
| Status | `OK`, `Perlu dicek`, `Menunggu persetujuan`, `Disetujui`, `Sudah diisi hari ini`, `Belum diisi hari ini` |
| Sukses utility | `Tersimpan. {meter} {tanggal}: pemakaian {usage} {satuan}, biaya {Rp}.` |
| Sukses POC | `POC {tanggal} tersimpan: {pcs} pcs.` + bila ton kosong: `Ton belum terhitung karena berat per pcs kosong.` |
| Sukses Good Issue | `Permintaan terkirim. Menunggu persetujuan Admin Sparepart.` |
| Kosong | `Belum ada reading utility.` / `Belum ada data POC.` / `Belum ada permintaan Good Issue.` |
| Kesalahan | kalimat sebab + tindakan, mis. `Angka meter lebih kecil dari sebelumnya. Periksa lagi angkanya.` |

Pesan yang sedang bekerja memakai kata kerja berjalan: `Memeriksa…`, `Menghitung…`,
`Menyimpan…`, `Mengirim…`, `Memuat…` (pola `busy()`, main.go:445). Peringatan server
di laporan (`warnings[]`) jangan ditampilkan apa adanya; petakan ke kalimat lugas,
mis. `POC sudah diisi, reading utility tanggal ini belum ada.`

## 7. Format Rp, angka, dan tanggal

Pertahankan helper yang ada dan pakai konsisten di semua layar:

- `rp(v)` (main.go:422): `Rp` + ribuan titik, tanpa desimal — `Rp1.240.000`.
  Untuk biaya, nilai Good Issue, harga terakhir.
- `rpTarif(v)` (main.go:423): desimal koma hanya bila tarif memang pecahan —
  `Rp1.699,53/kWh`. Jaga dari `null`: kembalikan `-`, jangan sampai `NaN`.
- `num(v)` (main.go:421): `id-ID`, maks 2 desimal — `20.985,33`. Pcs selalu bulat;
  ton maks 2 desimal; stok mengikuti satuan material.
- Satuan lewat `unitLabel()`: `M3` → `m³`, `Kg` → `kg`, `Kwh` → `kWh`.
- `tgl(s)` (main.go:427): `10 Des 2026`; Beranda menambah hari: `Kamis, 10 Des 2026`.
  Nilai `input[type=date]` tetap `YYYY-MM-DD`; yang diformat hanya teks tampilan
  (`#udateLabel` dan sejenisnya).
- Contoh di placeholder harus bisa diketik apa adanya. `input[type=number]` di banyak
  peramban menolak koma desimal, jadi placeholder `20985,33` menyesatkan: pakai
  `Contoh: 20985.33`, atau ganti kolom menjadi `inputmode="decimal"` teks dan ubah
  koma menjadi titik sebelum kirim. Pilih satu, uji di peramban ponsel.
- `today()` (main.go:428) memakai tanggal perangkat. Bila jam ponsel salah, status
  hari ini ikut salah — terima sebagai batasan, jangan diam-diam memakai tanggal lain
  di sebagian layar.

## 8. Aksesibilitas

- Semantik: satu `h1` di shell/masuk, `h2` per layar, `h3` per kartu; `nav` berlabel
  `Modul ESS`; tombol navigasi aktif diberi `aria-current="page"`, bukan hanya kelas.
- `go()` memindahkan fokus ke `h2` layar tujuan (`tabindex="-1"`) agar pembaca layar
  dan keyboard tidak tertinggal di layar lama; `window.scrollTo(0,0)` saja tidak cukup.
- Setiap kolom punya `label for`; teks bantuan (`#meterInfo`, `#matInfo`, label tanggal)
  dihubungkan dengan `aria-describedby`.
- Pesan hasil memakai `role="status"` + `aria-live="polite"` (sudah ada); kesalahan
  masuk memakai `role="alert"`. Saat tombol sibuk: `disabled` + `aria-busy="true"`.
- Target sentuh minimal 44px (tombol utama 50px, navigasi bawah 60px — pertahankan).
  Fokus terlihat: outline emas 3px yang sudah ada jangan dihapus.
- Kontras: teks emas hanya di atas navy; di latar terang pakai `--gold-d`. Status
  selalu berteks (§5, §6), tidak mengandalkan warna.
- `prefers-reduced-motion` sudah mematikan animasi layar; grafik SVG tidak beranimasi.
- Tombol setujui berlabel lengkap: `aria-label="Setujui Good Issue {material}"`.
  Bila peminta adalah pengguna sendiri, tombol tidak ditampilkan; ganti teks
  `Menunggu Admin Sparepart lain.` — server memang menolak persetujuan sendiri.
- Di 390px: tidak ada gulir mendatar, daftar `.row` tetap dua kolom (isi + nilai),
  navigasi bawah lima item berlabel teks, bukan ikon saja.

## 9. Risiko JS yang harus ditangani integrator

1. **`loadAll()` berurutan dan rapuh** (main.go:471): lima `await` berurutan; satu gagal
   membuat seluruh layar kosong. `DATA.meters`/`materials` juga tidak dijaga `|| []`
   seperti tiga daftar lain. Perbaiki: jalankan paralel (`Promise.all`), jaga semua
   daftar dengan `|| []`, dan bila gagal tampilkan pesan + tombol `Coba lagi`,
   bukan shell kosong. Sesi kedaluwarsa (401) harus membersihkan token dan kembali
   ke layar masuk, bukan hanya menyembunyikan shell.
2. **Listener menumpuk**: `buildNav()` dipanggil tiap `loadAll()` dan memasang listener
   baru ke tombol `[data-go]` statis di Input cepat (main.go:456). Pakai delegasi event
   di `document` untuk `[data-nav]`/`[data-go]`/`[data-approve]`, pasang sekali.
3. **Pilihan select hilang** sesudah simpan: lihat §3 butir 8.
4. **Pratinjau basi**: mengubah meter/tanggal/angka sudah menyembunyikan pratinjau
   (main.go:572); pertahankan, dan pastikan klik kartu meter juga memicunya.
   Simpan tanpa pratinjau tetap boleh, tetapi hasil simpan ditampilkan sebagai
   ringkasan tersimpan (sudah ada di `renderPreview(x, true)`).
5. **Dua tombol, satu form**: pratinjau dan simpan bisa berjalan bersamaan karena
   `busy()` hanya menonaktifkan tombol yang diklik. Nonaktifkan keduanya selama
   salah satu berjalan.
6. **Nilai kosong jadi `NaN`**: `cost`/`amount`/`tariff` kosong membuat total `NaN`.
   Jumlahkan dengan `Number(x.cost) || 0`; `rp`/`num`/`rpTarif` kembalikan `-` untuk
   bukan angka.
7. **Aktivitas terakhir tidak terurut**: baris Good Issue diberi kunci tanggal tetap
   sehingga selalu di atas (main.go:512). Urutkan gabungan berdasarkan tanggal/id
   sebenarnya, atau kelompokkan per jenis dengan judul kecil. Jangan tampilkan urutan
   yang mengklaim terbaru padahal bukan.
8. **Hash tanpa `hashchange`**: tombol kembali peramban mengubah hash tetapi layar
   tidak ikut. Tambahkan listener `hashchange` yang memanggil `go()`.
9. **Validasi angka di klien**: `min="0"` tidak menghentikan ketikan manual. Tolak
   sebelum kirim: angka meter kosong/negatif, `qty <= 0`, `pcs < 0`, `weight <= 0`
   bila diisi — dengan pesan lugas, server tetap penjaga terakhir.
10. **Token di `localStorage`**: diterima untuk aplikasi internal ini, tetapi jangan
    pernah menulis token/kata sandi ke DOM, log, atau pesan kesalahan. Keluar harus
    menghapus keduanya (sudah ada, main.go:543).
11. **String HTML dari data**: semua interpolasi nama/alasan/referensi lewat `esc()`;
    atribut id dari angka yang dipaksa `+id`. Nama material dan alasan adalah teks
    bebas dari pengguna — ini jalur injeksi utama di UI ini.

## 10. Pemetaan role + skill → aturan → keputusan

| Sumber | Aturan spesifik | Keputusan di v3 | Bukti yang bisa dicek |
|---|---|---|---|
| Role Frontend Developer — "Default requirement: Ensure accessibility compliance and mobile-first responsive design" | Aksesibilitas dan mobile-first adalah syarat bawaan, bukan tambahan | Navigasi bawah berlabel teks di mobile, sidebar di desktop; fokus pindah ke judul layar; status berteks | Screenshot 390px lima layar + uji keyboard (Tab sampai semua tombol) |
| Role Frontend Developer — "Follow WCAG 2.1 AA… proper ARIA labels and semantic HTML… keyboard navigation" | ARIA dan HTML semantik, bisa dioperasikan keyboard | Kartu meter dan ringkasan adalah `<button>`; `aria-current`, `aria-pressed`, `aria-describedby`, grafik `role="img"` + daftar teks | Inspeksi DOM; navigasi tanpa mouse menyelesaikan input utility |
| Role Frontend Developer — "proper error handling and user feedback systems" | Kesalahan dan umpan balik harus jelas | `humanErr()` untuk semua kegagalan, pesan sukses menyebut nilai tersimpan, keadaan kosong berteks, gagal muat ada tombol coba lagi | Uji: kata sandi salah, duplikat tanggal, angka turun, jaringan putus |
| Role Frontend Developer — "Optimize bundle sizes… performance" | Ringan, tanpa beban berlebih | Tetap satu berkas HTML tertanam, tanpa pustaka grafik/framework; grafik SVG string; muat data paralel | Ukuran halaman dan waktu muat di jaringan plant; tidak ada permintaan CDN |
| Role Frontend Developer — "Zero console errors in production" | Nol error konsol | Jaga `null`/`NaN`, delegasi event, listener tidak menumpuk (§9) | Konsol bersih saat masuk, pindah lima layar, simpan, setujui |
| Skill bahasa-indonesia — register profesional, `prose_style: lugas` | Langsung, hangat, tidak kaku; kalimat literal untuk peringatan | Copy tabel §6; pesan kesalahan sebab + tindakan | Baca semua label/pesan di lima layar, tidak ada kalimat kaku hasil terjemahan |
| Skill bahasa-indonesia (core) — istilah teknis `repo-natural` | Ikuti istilah dominan di lapangan/repo, jangan terjemahkan paksa | `Utility`, `POC`, `Good Issue`, `Store Location 4000` dipertahankan; label modul persis `Utility` | Label navigasi dan judul layar |
| Skill bahasa-indonesia (core) — hindari kalke/nominalisasi | `mengecek`, bukan `melakukan pengecekan`; pecah kalimat berat | Subjudul satu kalimat pendek per layar; tombol kata kerja (`Simpan`, `Setujui`) | Tabel copy §6 diterapkan apa adanya |
| Skill bahasa-indonesia (core) — format angka/tanggal Indonesia pada prosa manusia | Ribuan titik, desimal koma, tanggal Indonesia; literal mesin tidak diubah | `rp`/`num`/`tgl` di semua tampilan; nilai input tanggal tetap `YYYY-MM-DD` | Contoh tampil: `Rp1.240.000`, `20.985,33`, `10 Des 2026` |
| Skill bahasa-indonesia (core) — gaya tidak mengubah fakta/keamanan | Peringatan dan konsekuensi tetap gamblang | Status `Perlu dicek` dan alasan penolakan server disampaikan utuh, tidak dilembutkan | Uji reading melonjak (`SUSPECT`) dan persetujuan sendiri |

## 11. Urutan kerja integrator

1. Perbaiki §9 butir 1–3 dan 6 dulu (muat data, delegasi event, pilihan select, `NaN`) —
   fondasi sebelum tampilan baru, agar tidak ada regresi alur yang sudah jalan.
2. Tambah `#meterList`, `#utilityChart`, `#todayChecklist` beserta render-nya (§3–§5).
3. Terapkan copy §6 dan format §7; hapus nilai awal akun di layar masuk.
4. Aksesibilitas §8, lalu uji nyata: masuk, isi utility (pratinjau + simpan), POC,
   Good Issue + setujui sebagai peran lain, laporan — di 390px dan desktop,
   screenshot dilihat sebelum dinyatakan selesai.
