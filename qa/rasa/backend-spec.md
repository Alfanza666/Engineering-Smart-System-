# ESS — Backend/Logic Spec: Ring Biaya Sparepart, Data QA Staging, Titik Regresi

- Tanggal: 13 Des 2026 (WITA)
- Versi ditelaah: v1.4.1 (`main.go:677` meta `ess-version`, live https://ess.alfanza.my.id)
- Kode ditelaah: `ess-go/main.go` (6.342 baris, md5 `84d05ec23cecae8ae3b980d09884790f` saat telaah)
- Kepemilikan: dokumen ini saja. `main.go` TIDAK diedit oleh worker ini; semua
  rekomendasi di bawah untuk integrator.
- Data live TIDAK diubah dan TIDAK diakses tulis oleh telaah ini.

## Pemetaan skill → aturan → keputusan → bukti

| Skill/role (file dibaca) | Aturan spesifik | Keputusan dalam spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| Backend Architect (`custom-skills/agency-agents/engineering/engineering-backend-architect.md`) | "API Contract Governance": kontrak harus eksplisit, tidak ambigu; "Data/Schema Engineering": skema adalah sumber kebenaran | Persen di UI wajib punya definisi tertulis (pembilang/penyebut/periode) yang sama persis dengan kode; anggaran yang belum ada di skema tidak boleh disiratkan ada oleh visual | `Config` hanya berisi `meter_initial` (`main.go:48-51`), tidak ada field anggaran sama sekali |
| Backend Architect (idem) | "Ensure System Reliability": idempotency untuk setiap operasi; kegagalan harus terprediksi | Seed/probe QA wajib idempoten atau reset-total per run; run kedua tidak boleh mengubah angka screenshot | Seed tidak idempoten (`qa/astra/seed-staging.mjs:70-84` selalu membuat issue baru), probe memutasi DB yang sama (`qa/astra/astra-probe.mjs:271,300-304`) |
| Security Architect (`custom-skills/agency-agents/security/security-architect.md`) | "Default deny", "least privilege", "defense in depth": otorisasi ditegakkan server-side, UI hanya lapisan tambahan | Perbaikan UI ring tidak boleh menyentuh gerbang role backend; menyembunyikan tombol bukan pengganti 403 | `requireRole(w,u,"sparepart")` di `main.go:6062` (penyesuaian) dan `main.go:6121` (barang masuk); UI `isSparepart()` `main.go:1829` hanya kosmetik |
| AppSec Engineer (`custom-skills/agency-agents/security/security-appsec-engineer.md`) | "Broken access control" + "business logic flaws" (race/TOCTOU) adalah fokus review; setiap temuan wajib remediation konkret | Duplikat utility harus tetap atomik di bawah satu lock; staging QA tidak boleh bisa diarahkan ke live (guard loopback) | Batch utility: lock `main.go:5824`, validasi-semua-dulu `main.go:5832-5867`, simpan sesudahnya `main.go:5868-5892`; BASE loopback `qa/astra/seed-staging.mjs:5` |

---

## 1. Ring Biaya Sparepart: 81% itu persen apa?

### 1.1 Di mana dihitung

Semuanya di frontend tertanam, fungsi `renderCost(pend)` `main.go:2200-2243`,
dipanggil dari `renderBeranda` di `main.go:2325` dengan `pend = pendingList()`
(`main.go:2318`).

- Pengeluaran disetujui bulan berjalan:
  `apprMonth` = issue `APPROVED` dengan `(x.date).slice(0,7) === bulan ini`
  (`main.go:2203`), dijumlah ke `actual` (`main.go:2204`).
- Menunggu: `pendAmt` = jumlah `amount` semua issue `PENDING`
  (`main.go:2205`), di mana `pendingList()` memfilter **hanya status, tanpa
  filter bulan** (`main.go:1890`).
- Persen ring: `total = actual + pendAmt; pct = total>0 ? Math.round(actual/total*100) : 0`
  (`main.go:2212`). Busur ring digambar dari `pct` di `main.go:2213,2233-2237`.
- Badge: `pill.hidden=false; pill.innerHTML = ikon segitiga + 'Anggaran belum diatur'`
  (`main.go:2210-2211`), elemennya `#costPill` di `main.go:1309` (awal `hidden`).

### 1.2 Artinya: persen DISETUJUI, bukan persen anggaran

81% pada data QA = Rp650.000 / (Rp650.000 + Rp150.000) = 81,25% → dibulatkan 81.
Itu **porsi nilai permintaan yang sudah disetujui terhadap (disetujui +
menunggu)**. Bukan realisasi terhadap anggaran — anggaran memang tidak ada:
tidak ada field anggaran di `Config` (`main.go:48-51`), tidak ada endpoint
pengaturan anggaran, tidak ada konstanta anggaran di kode. Komentar di
`main.go:2207-2209` mengakui ini secara eksplisit ("sisa/persen anggaran tidak
dikarang… Ring = persen disetujui").

### 1.3 Kontradiksi persisnya

Ada tiga lapis kontradiksi, semuanya terlihat pengguna:

1. **Visual vs badge (utama).** Badge "Anggaran belum diatur"
   (`main.go:2211`) duduk satu kartu dengan ring persen besar tanpa label
   (`main.go:2233-2237`: hanya angka `81%` di tengah ring, tanpa kata
   penjelas yang terlihat). Ring persen di kartu "Biaya Sparepart" secara
   konvensional dibaca sebagai "realisasi anggaran". Jadi kartu sekaligus
   berkata "anggaran belum ada" dan menampilkan gauge yang menyiratkan
   anggaran ada dan terpakai 81%. Satu-satunya penjelasan benar hanya ada di
   `aria-label` (`main.go:2233`, tidak terlihat) dan komentar kode
   (`main.go:2207-2209`, tidak terlihat). Pengguna awam tidak punya cara
   mengetahui 81% itu persen disetujui.
2. **Label aria/komentar vs penyebut sebenarnya.** Komentar
   (`main.go:2208-2209`) dan aria-label (`main.go:2233`) mengklaim penyebut
   adalah "total permintaan **bulan ini**". Kenyataannya `actual` memang
   bulan ini (`main.go:2203`), tetapi `pendAmt` adalah **semua** pending
   lintas bulan (`main.go:1890` + `2205`). Pending dari bulan lalu ikut
   menekan persen bulan ini, dan kolom kanan "Menunggu Rp…"
   (`main.go:2238-2240`) juga lintas bulan padahal kepala kartu berlabel
   bulan berjalan (`main.go:2206`, `#costMonth`). Selain itu issue `REJECTED`
   (status sah, `main.go:6250`) tidak masuk penyebut, jadi "total permintaan"
   pun tidak harfiah: yang benar "disetujui + menunggu".
3. **Badge tanpa kondisi.** Badge ditampilkan **tanpa syarat** setiap render
   (`main.go:2210-2211` tidak membaca konfigurasi apa pun). Hari ini itu
   kebetulan benar (anggaran memang belum ada di skema), tetapi begitu
   anggaran kelak ditambahkan, badge akan tetap berbohong sampai ada yang
   ingat mengubah baris ini. Badge juga memakai ikon segitiga peringatan
   untuk keadaan yang sebenarnya netral-informatif, bukan kesalahan pengguna.

Kasus tepi terkait: bila `total === 0`, `pct = 0` (`main.go:2212`) — ring
kosong "0%" yang terbaca sebagai "belum ada yang disetujui", padahal artinya
"belum ada permintaan sama sekali". Dua keadaan berbeda, satu tampilan.

### 1.4 Rekomendasi perbaikan logika (tidak kontradiktif)

Prinsip: **satu kartu, satu definisi persen, label terlihat mata.**
Anggaran belum ditetapkan ⇒ tidak ada persen anggaran dalam bentuk apa pun.

**Opsi A — tanpa ring (direkomendasikan).**
- Hapus SVG ring dari `main.go:2233-2237`; `.costgrid` (`main.go:1083`)
  menjadi 2 kolom `1fr 1fr` (Pengeluaran | Menunggu). Kartu jadi lebih
  pendek dan tidak ada lagi gauge yang menyiratkan anggaran.
- Badge tetap, tetapi tanpa ikon segitiga (keadaan informatif, bukan
  peringatan): teks "Anggaran belum diatur" saja. Bila owner ingin ajakan
  bertindak, itu keputusan produk terpisah — jangan diselipkan sebagai
  peringatan permanen.
- `pct`/`total`/`C2`/`off` (`main.go:2212-2213`) ikut dihapus (dead code),
  bukan ditinggalkan.

**Opsi B — ring persen disetujui, berlabel jelas (bila owner ingin ring tetap).**
- Label terlihat wajib, bukan hanya aria: teks kecil di bawah/di dalam ring,
  mis. "81%" + "disetujui" (atau caption di bawah grid: "81% nilai permintaan
  bulan ini sudah disetujui"). Tanpa label terlihat, opsi ini ditolak —
  itu persis kontradiksi sekarang.
- Penyebut harus dibuat jujur terhadap labelnya, pilih salah satu dan tulis
  di kode + aria dengan kata yang sama:
  - (B1) Samakan periode: turunkan `pendMonth` di dalam `renderCost` saja
    (filter `PENDING` + bulan berjalan, meniru pola `main.go:2203`), pakai
    untuk `pendAmt`, jumlah permintaan, dan penyebut. Label: "…dari
    disetujui + menunggu bulan ini". Konsekuensi yang harus disadari:
    pending bulan lalu hilang dari kartu ini (tetap tampil di KPI Good Issue
    dan Peringatan, yang memakai `pendingList()` global — jangan ubah
    `pendingList()` `main.go:1890`, turunkan lokal saja).
  - (B2) Pertahankan lintas bulan, ganti label: kolom kanan "Menunggu
    (semua bulan)", caption "81% dari disetujui bulan ini + semua yang
    menunggu". Jujur, tetapi definisi campuran ini sulit dijelaskan ke
    pengguna; B1 lebih bersih.
- `total === 0` ⇒ ring disembunyikan atau tampil "—", bukan "0%".

**Kelak bila anggaran benar-benar ditetapkan (di luar perbaikan UI ini):**
jangan mengarang dari frontend. Urutan yang benar: tambah field anggaran di
`Config` (`main.go:48-51`, mis. `sparepart_budget_monthly` nullable) +
endpoint pengaturan khusus Administrator dengan audit + persist atomik
mengikuti pola `snapshot()/persistOrRollback` yang sudah ada; frontend
membaca nilai itu; `budget == null/0` ⇒ perilaku Opsi A/B di atas persis;
`budget > 0` ⇒ badge diganti "dari anggaran RpX", ring = `actual/budget`
(busur visual di-cap 100%, teks tetap persen sebenarnya bila >100%).
Sampai backend itu ada, badge tidak boleh bergantung pada tebakan frontend.

**Uji penerimaan §1** (staging deterministik §2): (a) tidak ada teks "%"
tanpa label terlihat di kartu; (b) aria-label menyebut definisi yang sama
dengan label terlihat; (c) fixture pending bulan lalu tidak mengubah persen
bulan ini (B1) atau labelnya mengaku lintas bulan (B2); (d) fixture kosong
tidak menampilkan "0%"; (e) angka Pengeluaran/Menunggu tidak berubah dari
sebelum perbaikan pada fixture yang sama.

---

## 2. Data QA staging tidak konsisten: Rp660.000 vs Rp650.000

### 2.1 Akar masalah: staging bersama yang dimutasi probe, tanpa reset

Seed resmi staging saat ini: `qa/astra/seed-staging.mjs` (server lokal
`127.0.0.1:3333`, `ESS_DATA=/tmp/ess-astra-staging/data.json`, baris 1-5).
Hitungan fixture segar dari seed itu:

| Issue seed (`seed-staging.mjs:70-73`) | Nilai | Status akhir |
|---|---|---|
| Baut QA M8 ×20 @Rp5.000 (harga `seed-staging.mjs:43`) | Rp100.000 | APPROVED |
| Oli QA ×4 @Rp45.000 (`:44`) | Rp180.000 | APPROVED |
| Bearing QA ×2 @Rp150.000 (`:42`) | Rp300.000 | APPROVED |
| Baut QA ×10 @Rp5.000 | Rp50.000 | APPROVED |
| Bearing QA ×1 @Rp150.000 | Rp150.000 | PENDING |
| **Total segar** | **Disetujui Rp630.000, menunggu Rp150.000** | ring 630/780 = 81% |

Tetapi probe regresi `qa/astra/astra-probe.mjs` **memutasi database staging
yang sama sesudah screenshot** (komentarnya sendiri di baris 271: "Regresi
API (mutasi staging, sesudah screenshot)"): ia membuat Good Issue Baut qty 2
lalu menyetujuinya (baris 300-304) = **+Rp10.000 disetujui per run probe**,
plus Barang Masuk qty 5 (baris 298, mengubah stok). Screenshot diambil
sebelum mutasi dalam run yang sama, jadi run berikutnya memotret keadaan
+Rp10.000. Jejaknya persis terlihat di artefak:

- Seed segar: Rp630.000 (hitungan di atas).
- `qa/astra/probe-results.json:83` — Rp640.000 (sesudah 1× mutasi probe).
- `qa/slop-audit/slop-gate-results.json:23` — Rp650.000 (sesudah 2×).
- `qa/detail/design-spec.md:215` — Rp660.000 (sesudah 3×).

Jadi 650 vs 660 bukan bug aplikasi dan bukan data live berubah; itu staging
yang sama difoto pada jumlah run probe yang berbeda. Ring tetap 81% di
ketiganya (640/790, 650/800, 660/810 semua membulat ke 81), yang membuat
pergeseran ini mudah lolos dari mata.

Faktor penguat non-determinisme lain:

1. **Seed tidak idempoten.** User ditangani idempoten (409 → reset password,
   `seed-staging.mjs:28`) dan material dilewati bila sudah ≥4 (`:40`), tetapi
   issue (`:75-84`) selalu dibuat baru setiap seed dijalankan ulang:
   seed kedua menambah lagi Rp630.000 disetujui + Rp150.000 menunggu dan
   menggerus stok. Utility duplikat ditolak 409 dan hanya di-log (`:60-63`),
   jadi sebagian fixture diam-diam basi, sebagian berlipat.
2. **Tanggal relatif terhadap hari run** (`seed-staging.mjs:16-18,54-73`:
   offset −5…0 hari dari hari ini WITA). Di awal bulan, issue offset −5 jatuh
   di bulan sebelumnya dan hilang dari `actual` bulan berjalan
   (`main.go:2203`) — angka kartu berubah hanya karena kalender.
3. **Banyak probe berbagi satu DB** di port 3333 yang sama
   (`qa/astra/astra-probe.mjs:5`, `qa/detail/detail-probe.mjs:3`,
   `qa/slop-audit/fix-test.mjs:2,5`); `fix-test.mjs:86-88` bahkan menyetujui
   antrean pending pertama yang ditemukannya. Tidak ada pemilik tunggal
   keadaan staging, tidak ada penanda run.
4. **Tidak ada label "data QA" pada screenshot/laporan**, sehingga angka
   staging mudah terbaca sebagai angka live dan dibandingkan antar-screenshot
   seolah-olah seharusnya sama.

### 2.2 Cara membuat staging deterministik + berlabel jelas

Tanpa mengubah data live, tanpa mengubah perilaku aplikasi live:

1. **Reset total per run, bukan seed di atas sisa.** Setiap run QA memakai
   direktori data baru, mis. `ESS_DATA=/tmp/ess-qa-<run-id>/data.json` +
   `ESS_ADMIN_CREDENTIAL_FILE` di direktori yang sama (pola env sudah ada:
   `main.go:300-303`, `main.go:3680`), server di port bebas, seed sekali,
   buang direktori sesudahnya. Ini membuat seed yang tidak idempoten pun
   deterministik karena selalu mulai dari kosong. Jangan pernah menunjuk
   `ESS_DATA` ke berkas data live.
2. **Pisahkan fase foto dan fase mutasi.** Screenshot/assert visual hanya
   pada keadaan hasil seed; uji mutasi (approve, stock-in, duplikat) jalan
   sesudahnya **dan** keadaan sesudah mutasi tidak pernah difoto sebagai
   "keadaan awal" run berikutnya — karena run berikutnya reset total (poin 1),
   ini otomatis. Bila satu run butuh foto sebelum+sesudah mutasi, labeli
   keduanya eksplisit (`-sebelum`, `-sesudah-approve`).
3. **Assert invarian fixture sebelum screenshot (gate, bukan harapan).**
   Probe memeriksa lewat API: disetujui bulan ini = Rp630.000, menunggu =
   Rp150.000/1 permintaan, material = 4 (1 stok kosong), POC hari ini =
   48.250 — sesuai tabel §2.1. Bila tidak cocok, run **gagal sebelum foto**
   dengan pesan "fixture tidak deterministik", bukan menghasilkan screenshot
   yang angkanya bergeser diam-diam. Nilai harapan ditulis satu tempat
   (manifest fixture) dan dirujuk seed + probe + laporan.
4. **Jaga batas bulan.** Assert semua tanggal issue seed berada di bulan
   berjalan; bila run jatuh di 5 hari pertama bulan, geser offset seed
   (atau nyatakan nilai harapan bulan-ini yang berbeda di manifest).
   Alternatif backend (hanya bila integrator menyetujui): env
   `ESS_QA_TODAY` untuk membekukan "hari ini" khusus staging, default mati,
   tidak pernah diset di live — ini menyentuh `todayWITA()` (`main.go:229`)
   dan semua pemanggilnya, jadi perlakukan sebagai perubahan backend
   tersendiri dengan uji regresi, bukan tambalan probe.
5. **Label QA yang tidak bisa lepas.** (a) Nama berkas + caption laporan:
   `DATA QA STAGING (bukan live) — run <id> — seed qa/astra/seed-staging.mjs`.
   (b) Overlay label pada screenshot oleh probe sebelum jepret (injeksi DOM
   di sisi probe saja; UI live tidak diubah). (c) Akun QA sudah ber-NIK
   900001-900006 dan bernama "QA …" (`seed-staging.mjs:21-24`) — pertahankan,
   jangan pakai nama/NIK karyawan asli di fixture. (d) Material berkode
   `QA-BRG-*` (`seed-staging.mjs:42-45`) — pertahankan pola ini untuk fixture
   baru agar asal-usul angka selalu terbaca.
6. **Guard anti-live di setiap skrip QA.** Pertahankan BASE loopback
   hardcoded (`seed-staging.mjs:5`) dan tambah assert di awal skrip: host
   harus `127.0.0.1`/`localhost`, abort bila bukan. Kredensial QA di skrip
   seed adalah kredensial staging sekali pakai — jangan pernah menyamakan
   dengan kredensial live, dan jangan menyalinnya ke laporan.
7. **Satu pemilik staging per run.** Run paralel memakai port + direktori
   data masing-masing; tidak ada lagi "server 3333 bersama" yang keadaannya
   milik siapa saja yang terakhir menjalankan probe.

**Uji penerimaan §2:** dua run berurutan dari reset total menghasilkan
screenshot dengan angka kartu identik (Rp630.000 / Rp150.000 / 81% atau
definisi baru §1.4) dan invarian fixture lolos di kedua run; run ketiga yang
sengaja dimutasi lalu difoto tanpa reset harus **gagal gate** poin 3.

---

## 3. Yang tidak boleh tersentuh perbaikan UI: titik rawan regresi

Perbaikan §1 murni di `renderCost` (`main.go:2200-2243`) + CSS `.costgrid`
(`main.go:1083`). Berikut pagar yang harus tetap utuh; integrator wajib
menjalankan uji di kolom kanan pada staging deterministik §2 sebelum deploy.

| Pagar | Titik rawan `file:baris` | Kenapa rawan saat edit UI | Uji regresi wajib |
|---|---|---|---|
| **Permission Barang Masuk & Penyesuaian hanya Admin Sparepart** | Backend: `main.go:6062` (`stock-adjust`), `main.go:6121` (`stock-in`, termasuk GET riwayat), gerbang umum `requireRole` `main.go:3489-3497`, role dibaca segar dari store di `auth()` `main.go:392-414`. UI: `isSparepart()` `main.go:1829`, kartu terkunci `main.go:1420-1422`, tampil/sembunyi `main.go:1951,3201-3202`, riwayat hanya dimuat untuk sparepart `main.go:1960` | Edit Beranda sering menyentuh `renderBeranda`/`loadData` yang sama (`main.go:1951-1960,2320-2325`); godaan "samakan tampilan untuk semua role" bisa melonggarkan UI, dan refactor handler bisa menjatuhkan `requireRole`. Administrator pun harus ditolak (komentar `main.go:6119-6120`) — ini aturan owner, bukan bug | API: operator, spv, management, **dan admin** POST `/api/sparepart/stock-in` + `/stock-adjust` → 403; sparepart → 201/200. UI: non-sparepart melihat kartu "Khusus Admin Sparepart", bukan form |
| **Duplikat utility 409 atomik (batch)** | Handler `main.go:5798-5896`: lock `main.go:5824`, validasi semua reading dulu (termasuk duplikat dalam batch `main.go:5836-5841` dan duplikat tersimpan via `calc` `main.go:5843-5853`), tolak semua bila ada error `main.go:5855-5867` (409 + `code:UTILITY_DUPLICATE`), simpan+audit+antrean ORS hanya sesudah lolos `main.go:5868-5892`, rollback persist `main.go:5890`. Jalur tunggal: `writeCalcError` `main.go:4641-4656`. Frontend menangani 409 di `main.go:2641-2647` | "Menyederhanakan" simpan per-meter dari UI, atau memindah validasi sesudah append, merusak atomisitas: sebagian tersimpan, sebagian 409. Catatan: respons error batch selalu membawa `code:UTILITY_DUPLICATE` walau status 400 non-duplikat (`main.go:5856-5863`) — frontend memeriksa `code` ATAU 409 (`main.go:2647`); jangan ubah salah satu sisi tanpa sisi lain | Batch berisi 1 duplikat + 1 valid → 409, **0** tersimpan (cek GET utility), antrean ORS tidak bertambah; batch valid penuh → 201 semua; input tunggal duplikat → 409 terstruktur dengan info existing/koreksi |
| **Sinkronisasi ORS backend (antrean, bukan UI)** | Tipe+kontrak `main.go:3577-3593` ("backend saja, TIDAK ditampilkan di UI operator"), `enqueueOrs` `main.go:3597-3603` wajib dalam transaksi snapshot/persist yang sama dengan inputnya (komentar `main.go:3595-3596`). Titik enqueue: utility batch `main.go:5886`, utility tunggal `main.go:5791`, koreksi utility `main.go:5183`, POC `main.go:5962`, koreksi POC `main.go:5244`, good issue `main.go:6043`, penyesuaian `main.go:6099`, barang masuk `main.go:6197`. Baca/tandai khusus admin: `main.go:5660-5678`, `main.go:5679-5721` | Refactor handler untuk kebutuhan UI bisa memisahkan enqueue dari persist (input tersimpan tanpa antrean = data ORS hilang diam-diam, atau sebaliknya). Menampilkan status antrean di UI operator melanggar koreksi owner 12 Des 21:31 (`main.go:3577-3580`) | Setiap input/koreksi di atas menambah tepat 1 record `pending` dengan payload utuh; kegagalan persist me-rollback input+antrean bersama; non-admin GET `/api/ors-queue` → 403; tidak ada elemen UI operator yang menyebut antrean ORS |
| **Akun NIK** | Login menerima `username` (=NIK) ternormalisasi lowercase+trim, fallback field email lama `main.go:5527-5529`; rate-limit 5 gagal/15 menit `main.go:5535-5550`; buat akun admin-saja + validasi NIK min 3 tanpa spasi + `MustChange:true` `main.go:4749-4797` (validasi `main.go:4773-4774`, duplikat 409 `main.go:4781-4782`); import NIK idempoten (yang sudah ada dilewati) `main.go:4867,4899-4911`; gerbang wajib ganti kata sandi awal di `auth()` `main.go:405-408`; UI label NIK `main.go:1267-1270,1597-1598`, validasi klien `main.go:2875` | Mengganti label/placeholder login saat poles UI bisa menggeser `id`/field yang dibaca handler login frontend; melonggarkan validasi klien tanpa backend (atau sebaliknya) membuat NIK yang diterima UI ditolak server. `User.Email` sebenarnya menyimpan username/NIK (`main.go:34,409`) — jangan "merapikan" nama field ini tanpa migrasi sesi+akun | Login NIK benar/salah, NIK dengan huruf besar/spasi tepi tetap masuk (normalisasi), akun baru wajib ganti kata sandi sebelum akses lain (403 selain change-password/logout), import NIK yang sama dua kali → kedua dilewati, 5× sandi salah → 429 |
| **Tema Terang/Gelap/Otomatis** | Anti-kedip sebelum CSS `main.go:692-700` (baca `localStorage ess-theme`, set `data-theme`+`data-themePref`+meta theme-color); variabel gelap `main.go:740`, logo gelap `main.go:766-767`; logika runtime `main.go:3140-3163` (`applyTheme` me-render ulang Beranda `main.go:3148` agar warna chart/ring segar); segmen pilihan `main.go:3168-3177` | Warna ring/kartu biaya memakai variabel JS `C.line/C.primary/C.ink/C.gold` (`main.go:2234-2236,2223-2225`) yang disegarkan saat tema berubah; hardcode warna baru di kartu (mis. label ring Opsi B) akan patah di salah satu tema. Menghapus render ulang `main.go:3148` membuat ring/sparkline basi warnanya | Ganti tema di Beranda tanpa reload: kartu biaya, ring (bila Opsi B), sparkline, badge terbaca di terang+gelap; reload mempertahankan pilihan; mode Otomatis mengikuti perubahan sistem; tidak ada kedip tema salah saat muat |

Catatan lintas-pagar: `main.go` adalah monolit satu berkas (HTML+CSS+JS+Go).
Setiap edit UI berada di berkas yang sama dengan handler backend di atas —
diff integrator wajib ditinjau per-hunk untuk memastikan tidak ada hunk di
luar `renderCost`/CSS kartu biaya, atau hunk luar itu disengaja dan diuji
dengan tabel ini.

---

## Ringkasan keputusan untuk integrator

1. 81% = persen **disetujui** (`main.go:2212`), bukan anggaran; badge
   "Anggaran belum diatur" (`main.go:2211`) benar isinya tetapi kontradiktif
   berdampingan dengan ring tanpa label. Pilih Opsi A (tanpa ring,
   direkomendasikan) atau Opsi B1 (ring berlabel terlihat + penyebut
   seperiode). Jangan pertahankan keadaan sekarang.
2. Rp650.000 vs Rp660.000 = staging bersama yang dimutasi probe
   (+Rp10.000/run, `qa/astra/astra-probe.mjs:300-304`) tanpa reset; fixture
   segar yang benar Rp630.000/Rp150.000. Terapkan reset-total per run +
   gate invarian + label QA (§2.2). Data live tidak disentuh.
3. Lima pagar §3 (permission Admin Sparepart, 409 atomik, antrean ORS,
   akun NIK, tema) diuji ulang apa adanya sesudah perbaikan UI; diff di luar
   `renderCost`/`.costgrid` harus disengaja dan terbukti uji.
