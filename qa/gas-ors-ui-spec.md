# Spesifikasi Perubahan UI — Gas LPG Persis ORS (input usage kg langsung)

Tanggal: 12 Des 2026 · Peran: Frontend Developer + UI Designer (agency-agents)
Sumber kebenaran: `main.go`, `htmlPage` mulai `main.go:645` saat cek ulang 12 Des 2026 ±11.30 WITA. Catatan: backend gas-ORS sedang dikerjakan bersamaan oleh agen lain sehingga nomor baris bisa bergeser; nama fungsi/elemen/id di tiap baris spec adalah jangkar utama, nomor baris adalah posisi saat cek ulang.
Dokumen ini HANYA spesifikasi. `main.go` tidak diubah oleh penulis spec ini.

## 1. Keputusan owner yang diterapkan (tidak ditawar di spec ini)

1. Gas LPG diinput sebagai **pemakaian (usage) kg langsung**, persis ORS. Bukan angka meter, bukan m³.
2. Tarif gas **Rp19.279/kg** (sudah ada: `GAS_PRICE=19279`, `main.go:1238`; seed meter `main.go:187` (sudah `Unit:"Kg", Type:"Usage"` hasil pekerjaan backend bersamaan)).
3. Pratinjau gas menampilkan **kg → biaya + Mmbtu**, dengan faktor energi **0,043506105 Mmbtu per kg**.
   - Rumus: `biaya = kg × 19.279` · `Mmbtu = kg × 0,043506105`.
   - Contoh cek: 258,69 kg → biaya Rp4.987.285 (4.987.284,51 dibulatkan) · 11,25 Mmbtu (11,2546…).
4. Kotak Beranda Gas LPG menampilkan **kg + tren merah** (naik maupun turun merah, sesuai pola ESS).
5. **Semua teks m³ dan faktor gas untuk Gas LPG dihapus dari UI.** Pengecualian: Air PDAM tetap m³ (meter 1 memang m³) — yang dihapus hanya m³ milik gas.
6. **Pengaturan tanpa faktor gas** — form faktor konversi dihapus total, bukan disembunyikan.

Di luar cakupan spec UI ini (dependensi backend, wajib dikerjakan integrator/backend agar UI tidak bohong):
API preview/simpan/koreksi meter 2 harus menerima usage kg langsung dan menghitung `cost = kg × 19279` tanpa gerbang faktor. Saat cek ulang, backend bersamaan sudah memasukkan seed gas kg/Usage (`main.go:187`), kolom ekspor Mmbtu (`main.go:3023`, `main.go:3097`), dan `gas_note` ORS (`main.go:3304`); integrator wajib memastikan kontrak preview/simpan/koreksi final cocok dengan payload UI §3.2/§3.7 dan tidak ada lagi teks faktor/m³ gas di ekspor sebelum rilis.

## 2. Aturan tampilan yang berlaku di semua layar

- Satuan gas di mana pun: **`kg`**. Tidak ada `m³`, `kg/m³`, `faktor konversi`, `faktor gas`, `belum ditetapkan`, `belum terhitung`, `belum bisa dihitung`, atau `(tanpa biaya gas)` untuk gas di UI sesudah perubahan.
- Tarif selalu ditulis **`Rp19.279/kg`** (hasil `rp(GAS_PRICE)+'/kg'` yang sudah ada; jangan hardcode teks baru yang bisa menyimpang dari `GAS_PRICE`).
- Angka format Indonesia lewat helper yang sudah ada: `num()` (maks. 2 desimal, `main.go:1253`) dan `rp()`. Mmbtu ditampilkan 2 desimal: contoh `11,25 Mmbtu`. Konstanta baru satu-satunya: `GAS_MMBTU_PER_KG=0.043506105` di samping `GAS_PRICE` (`main.go:1238`).
- Tidak ada komponen visual baru. Pakai ulang kelas yang sudah ada: `.ubox/.ubox-big/.ubox-sub/.utrend` (Beranda), `.chip` (`#meterInfo`), `.hint` (`#gasHint`), `.preview` + `dl.kv` (pratinjau), `.mcard`, `.row`, `.pill`. Warna tren tetap token `--trend-red:#E30613` (`main.go:662`) lewat `.utrend.up,.utrend.down{color:var(--trend-red)}` (`main.go:755`) — CSS tren **tidak diubah**.
- Label gas tidak memakai parenthetical teknis. Contoh label final: `Pemakaian gas hari ini (kg)`, bukan `Usage (kg)` / `Angka meter gas (m³)`.

## 3. Perubahan per elemen (file:baris saat ini → hasil akhir)

### 3.1 Helper JS gas — sederhanakan, jangan tinggalkan jalur faktor

| Lokasi saat ini | Perubahan persis |
|---|---|
| `main.go:1238` `var GAS_ID=2,GAS_PRICE=19279;` | Tambah konstanta: `var GAS_ID=2,GAS_PRICE=19279,GAS_MMBTU_PER_KG=0.043506105;` |
| `main.go:1241-1243` `gasFactor()` | **Hapus fungsi.** Tidak ada pembaca `gas_factor_kg_per_m3` di UI lagi. |
| `main.go:1244-1246` komentar faktor saat reading dibuat | **Hapus**, ganti komentar singkat: gas = usage kg langsung ala ORS, biaya kg×tarif, Mmbtu kg×0,043506105. |
| `main.go:1247` `gasKgOf(r)` | **Hapus** (atau jadikan `return Number(r.usage)` bila integrator ingin diff kecil — tapi nama `gasKgOf` yang mengimplikasikan konversi harus hilang; semua pemanggil di §3.3–3.8 membaca `r.usage` langsung sebagai kg). |
| `main.go:1249` `gasCostKnown(r)` | **Hapus** beserta semua pemanggilnya (§3.8). Biaya gas selalu diketahui. |
| `main.go:1257` `unitLabel()` peta `M3:'m³'` | **Pertahankan** — masih dipakai Air PDAM. Yang dilarang hanya memakai `m³` untuk meter 2. |
| `main.go:1384` `LIMITS` meter 2 `{v:0,u:'kg'}` | Sudah benar, tidak diubah. |
| `main.go:1387-1388` `applySettings()` | Pertahankan (tarif dari server menimpa `GAS_PRICE`), tapi tidak lagi bergantung pada faktor. |
| `main.go:1394-1395` `meterStatus()` cabang gas `usageForLimit=kg0==null?0:kg0` | Ganti jadi `usageForLimit=t.usage` untuk semua meter (gas usage sudah kg). Cabang khusus gas dihapus. |
| `main.go:1430` `trendChart()` titik gas `gasKgOf(r)!=null?gasKgOf(r):r.usage` | Sederhanakan jadi `r.usage` (kg). |
| `main.go:1443` tooltip tren `num(p.usage)+' '+unitLabel(m.unit)` | Untuk gas harus `kg`, bukan `unitLabel(m.unit)` yang masih bisa mengembalikan `m³` dari data meter lama: pakai `(mid===GAS_ID?'kg':unitLabel(m.unit))`. |
| `main.go:1448-1459` `dayTrend()` | Logika persen dari `t.usage` vs `prior.usage` sudah benar begitu usage = kg. Tidak diubah, kecuali pastikan tidak ada sisa pembanding m³. Tren merah datang dari CSS `main.go:755`, bukan dari sini. |

### 3.2 Form Utility (input) — `main.go:1006-1025`, `meterInfo()` `main.go:1365-1378`

HTML statis tidak berubah strukturnya; yang berubah teks dinamis saat meter terpilih = Gas LPG:

| Elemen | Saat ini | Hasil akhir saat Gas LPG dipilih |
|---|---|---|
| `#meterInfo` chip (`main.go:1012`, diisi `main.go:1368`) | `Satuan m³ · harga Rp19.279/kg` | **`Satuan kg · tarif Rp19.279/kg`** |
| `#uvalueLabel` (`main.go:1014`, diisi `main.go:1369`) | `Angka meter gas saat ini (m³)` | **`Pemakaian gas hari ini (kg)`** |
| `#uvalue` placeholder (`main.go:1015`) | `Contoh: 20.985,33` (angka meter) | Saat gas: **`Contoh: 258,69`** (di-set dari `meterInfo()`); meter lain kembali ke placeholder angka meter. |
| `#gasHint` (`main.go:1017`, diisi `main.go:1370-1373`) | Peringatan faktor belum ditetapkan / penjelasan konversi m³→kg | Tetap tampil (`hidden=false`) tapi isinya satu kalimat ORS: **`Isi pemakaian gas hari ini dalam kg, sama seperti di ORS. Biaya dihitung Rp19.279 per kg.`** Kelas selalu `hint` (tidak pernah `hint warn` untuk gas). |
| `#saveUBtn` (`main.go:1020`) | `Simpan angka meter` | Saat gas: **`Simpan pemakaian gas`**; meter lain tetap `Simpan angka meter` (di-set dari `meterInfo()`). |
| `#previewBtn` (`main.go:1019`) | `Pratinjau` | Tidak berubah. |
| Judul kartu (`main.go:1008`) `Angka meter` + sub `Pratinjau dulu, baru simpan.` | — | Tidak berubah (judul generik untuk semua meter; label field yang membedakan gas). |

Cabang `else` di `meterInfo()` (`main.go:1374-1377`) wajib mengembalikan label, placeholder, dan teks tombol ke versi angka meter, supaya berpindah meter tidak meninggalkan teks gas.

Validasi & handler (`utilityInput()` `main.go:1712-1720`, preview `main.go:1721-1724`, simpan `main.go:1725-1739`):

- `main.go:1715` pesan kosong/bukan angka: saat gas → **`Pemakaian gas wajib diisi dengan angka kg, contoh 258,69.`** Meter lain tetap pesan angka meter.
- `main.go:1716` negatif: saat gas → **`Pemakaian gas tidak boleh negatif.`** Nilai `0` tetap diterima (hari tanpa pemakaian), sama seperti perilaku `v<0` saat ini.
- `main.go:1718` duplikat tanggal: tidak berubah (`Data tanggal itu sudah ada untuk meter ini.`).
- Payload yang dikirim UI untuk gas adalah usage kg; bentuk field persisnya mengikuti kontrak backend baru (dependensi §1) — UI tidak lagi mengirim nilai yang ditafsirkan sebagai angka meter m³.
- `main.go:1730` konfirmasi anomali: satuan gas `m³` → **`kg`**, teks menjadi `Pemakaian 258,69 kg jauh di atas biasanya (biaya Rp4.987.285). Tetap simpan?`
- `main.go:1734-1736` pesan sukses: cabang gas diganti total menjadi **`Pemakaian Gas LPG tanggal <tgl> tersimpan: 258,69 kg, biaya Rp4.987.285, setara 11,25 Mmbtu.`** Frasa `biaya gas belum dihitung karena faktor konversi belum ditetapkan` dan pola `= … kg` dihapus.

### 3.3 Pratinjau — `renderPreview()` `main.go:1662-1689`

Untuk gas, isi `#uPreview` persis (urutan baris `dl.kv`):

```
Pratinjau: Gas LPG · 12 Des 2026        (atau "Tersimpan: …" sesudah simpan)
Pemakaian gas        258,69 kg
Tarif                Rp19.279/kg
Perkiraan biaya      Rp4.987.285
Setara energi        11,25 Mmbtu
Status               <pill status>
Batas harian        <pill batas>
```

Perubahan baris demi baris:

- `main.go:1664` `usageLim` gas: `gasKgOf(x)||0` → `x.usage`.
- `main.go:1666-1667` pill `Batas kg belum bisa dinilai` untuk gas: **hapus cabang ini**; gas dinilai batas seperti meter lain (`Batas belum ditetapkan` / `Dalam batas` / dst. dari `main.go:1668-1671`).
- `main.go:1672` `unit=isGas?'m³':…`, `kg=gasKgOf(x)`, `f=…gasFactor()`: ganti — gas memakai `unit='kg'`, tanpa variabel faktor.
- `main.go:1673-1675` `gasRows` (baris `Pemakaian (kg)` + `Faktor konversi … kg/m³` / `Belum ditetapkan`): **hapus**, diganti baris `Tarif` dan `Setara energi` di atas. Baris `Pemakaian` generik (`main.go:1679`) untuk gas berlabel `Pemakaian gas` bernilai `258,69 kg` (tanpa pengali `multiply`).
- `main.go:1677-1678` baris `Angka sebelumnya` / `Angka saat ini`: **tidak ditampilkan untuk gas** (tidak ada angka meter gas). Meter lain tetap.
- `main.go:1681` `Perkiraan biaya`: selalu `rp(kg × GAS_PRICE)` untuk gas; cabang `Belum bisa dihitung` dihapus.
- `main.go:1684` catatan merah faktor belum ditetapkan: **hapus**. Catatan baseline (`main.go:1685`) juga tidak berlaku untuk gas (tidak ada baseline gas, lihat §3.9); catatan SUSPECT (`main.go:1686`) dan lewat batas (`main.go:1687`) tetap.

### 3.4 Kotak Beranda Gas LPG — `renderBeranda()` `main.go:1491-1506`

- `main.go:1496-1498` cabang gas diganti total. Hasil akhir kotak (urutan elemen sama seperti kotak lain):
  - `.ubox-name`: `Gas LPG` (dari `HOME_METER_LABEL`, `main.go:1447`, tidak berubah).
  - `.ubox-big`: **`258,69 <small>kg</small>`** — selalu kg, tidak ada cabang `m³` / `kg belum terhitung`.
  - `.ubox-sub`: **`Rp4.987.285`** (biaya hari ini). Teks `riwayat ORS (kg)` dan `<usage> m³` dihapus; riwayat ORS dan isian baru tampil sama persis karena sama-sama kg.
  - `.utrend`: persen vs hari tercatat sebelumnya dari `dayTrend()` (`main.go:1448-1459`), **merah untuk naik dan turun** (`.utrend.up/.down` → `--trend-red`, `main.go:755`). Contoh: `↑ +12,4% kemarin` berwarna merah; `↓ −8,1% kemarin` juga merah. Kelas `flat/none` tetap abu (`main.go:756`).
  - Progress batas + label `Perlu dicek` (`main.go:1504-1505`): tidak berubah. Label `Angka awal (baseline)` tidak pernah muncul untuk gas.
- Keadaan belum diisi (`main.go:1494`, `.ubox.miss` + `Belum diisi`): tidak berubah.
- `aria-label` kotak: pertahankan `tr.aria` dan tambahkan nilai kg + biaya agar pembaca layar mendapat angka yang sama dengan visual, contoh: `Gas LPG, 258,69 kg, biaya Rp4.987.285, naik 12,4 persen dibanding kemarin`. (Saat ini `aria-label` hanya berisi tren, `main.go:1500`.)
- Count-up `.ubox-big` (`main.go:1806-1819`) tetap jalan karena format `angka + <small>kg</small>` sama seperti sebelumnya.

### 3.5 Kartu "Meter hari ini" — `renderUtility()` `main.go:1549-1583`

- `main.go:1558` keadaan belum diisi, meta gas: `m³ · harga Rp19.279/kg` → **`kg · tarif Rp19.279/kg`**. Bila ada data terakhir, `Angka terakhir <tgl>, <value> m³` untuk gas → **`Pemakaian terakhir <tgl>, 258,69 kg`**.
- `main.go:1559-1565` cabang gas terisi diganti:
  - `big`: **`258,69 <small>kg</small>`** (cabang `m³` dihapus).
  - `sub`: `limitLine(st)` seperti meter lain; teks `Faktor konversi belum ditetapkan, biaya gas belum dihitung` dan cabang baseline gas dihapus.
  - `meta`: **`Pemakaian 258,69 kg · Biaya hari ini Rp4.987.285 (Rp19.279/kg) · 11,25 Mmbtu`**. Pola `Angka meter … m³ · pemakaian … m³ = … kg` dan pembeda `Riwayat ORS, …` dihapus.
- Tren 7 hari gas (`main.go:1577-1579` + `trendChart` §3.1): titik-titik kg, tooltip `12 Des 2026: 258,69 kg`.

### 3.6 Riwayat utility — `renderHistory()` `main.go:1621-1629`

- `main.go:1624-1626` cabang gas: `amt` selalu **`258,69 kg`**; `meta2` selalu **`Rp4.987.285 · 11,25 Mmbtu`**. Teks `faktor konversi belum ditetapkan`, `<usage> m³ · …`, dan `riwayat ORS · …` dihapus.
- `main.go:1628` meta baris: untuk gas selalu **`12 Des 2026 · pemakaian ORS`** diganti menjadi netral **`12 Des 2026 · pemakaian gas`** (+ `· oleh <nama>` bila ada). Pola `angka meter <value> m³` tidak pernah muncul untuk gas. Meter lain tidak berubah.
- Keadaan kosong `Belum ada angka meter utility.` (`main.go:1629`): tidak berubah (generik semua meter).

### 3.7 Koreksi gas — `correctUtility()` `main.go:1842-1860`

- `main.go:1844` `unit` gas: `'m³'` → **`'kg'`**.
- Judul dialog (`main.go:1845`): saat gas **`Koreksi pemakaian gas`**; meter lain tetap `Koreksi angka meter`.
- Sub dialog (`main.go:1846`): saat gas **`Gas LPG · 12 Des 2026 · pemakaian sekarang 258,69 kg. Koreksi tercatat di audit log.`** (nilai dari usage kg, bukan `r.value` angka meter).
- Label field (`main.go:1847`): saat gas **`Pemakaian gas yang benar (kg)`**, nilai awal = usage kg saat ini format Indonesia (koma desimal, pola `String(...).replace('.',',')` yang sudah ada di `main.go:1848`).
- Validasi (`main.go:1853`): saat gas pesan **`Pemakaian gas yang benar wajib diisi dengan angka kg yang wajar.`**
- Alasan koreksi wajib (`main.go:1849-1850`, `1830`) dan pesan sukses (`main.go:1858`): tidak berubah.

### 3.8 Laporan harian per tanggal — handler `main.go:1768-1788`

- `main.go:1776` `gasUnknown` dan `main.go:1784` sufiks `(tanpa biaya gas)`: **hapus**. Baris total selalu `Total biaya utility`.
- `main.go:1779-1781` cabang gas: `meta` = **`pemakaian 258,69 kg · 11,25 Mmbtu`**; `amt` = **`Rp4.987.285`**. Teks `pemakaian … m³`, `faktor konversi belum ditetapkan`, `= … kg`, `(riwayat ORS)`, dan `belum terhitung` dihapus.
- Ringkasan 7 hari (`renderReport7()` `main.go:1599-1617`) dan grafik biaya Beranda (`main.go:1533-1537`) tidak menyebut satuan gas; tidak diubah, tapi totalnya kini selalu termasuk biaya gas.

### 3.9 Pengaturan — tanpa faktor gas

HTML (`main.go:1183-1212`):

- `main.go:1184` sub judul: `Faktor konversi gas dan angka awal (baseline) meter.` → **`Angka awal (baseline) meter.`**
- `main.go:1187-1197` seluruh `<form id="settingsForm">` (field `#setGasFactor` `main.go:1189-1191`, field `#setGasSource` `main.go:1192-1193`, hint penjelasan m³/faktor `main.go:1195`, tombol `Simpan faktor gas` `#setBtn` `main.go:1196`): **hapus total dari DOM**, bukan `hidden`.
- Kartu baseline (`main.go:1198-1211`) tetap, dengan satu perubahan: **Gas LPG dikeluarkan dari pilihan `#setMeter`** karena usage kg langsung tidak punya angka awal. Teks bantu baseline (`main.go:1199`) tidak berubah.
- Pintasan Beranda (`main.go:996`): `Faktor gas dan baseline meter` → **`Baseline meter`**.

JS (`main.go:1955-2010`):

- Komentar `main.go:1955-1956` dan `main.go:1796-1797`: hapus penyebutan `/api/config/gas-factor` dari kontrak UI.
- `loadSettings()` (`main.go:1967-1985`): hapus semua sentuhan `#setBtn` (`main.go:1968-1969`), `#gasFactorState` (`main.go:1970`, `1957-1959`), `#setGasFactor`/`#setGasSource` (`main.go:1978-1979`), dan pemanggilan `gasFactor()` (`main.go:1980`). Fungsi tinggal memuat daftar meter baseline (tanpa gas) + `initialStateText()`. Pesan gagal muat tetap `Pengaturan belum tersedia di server. Data tidak diubah.` lewat `featureMissing`.
- Handler `settingsForm` submit (`main.go:1988-1998`): **hapus seluruhnya**, termasuk validasi faktor/sumber, dialog konfirmasi `Simpan faktor gas: …`, dan panggilan `PUT /api/config/gas-factor`.
- `initialStateText()` (`main.go:1958-1966`): tidak berubah selain tidak pernah menerima meter gas.
- `#setReload` (`main.go:1986`) dan form baseline (`main.go:1999-2010`): tidak berubah.

### 3.10 Import ORS — teks template `main.go:1151-1182`

- `main.go:1163` baris format Utility: `2 Gas LPG (m³)` → **`2 Gas LPG (kg)`**, dan kalimatnya disesuaikan agar tidak menyuruh mengisi angka meter gas: `date;meter_id;value;previous — meter_id: 1 Air PDAM, 2 Gas LPG (pemakaian kg), 3 Solar, 4 Listrik WBP, 5 Listrik LWBP. previous = angka meter sebelum baris pertama, boleh kosong (tidak berlaku untuk Gas LPG)`.
- `main.go:1157` opsi `Utility pemakaian ORS (LPG kg / Solar Liter)` dan `main.go:1166` baris `Utility pemakaian … LPG kg, Solar Liter (riwayat ORS)`: sudah kg, tidak berubah.
- Template CSV contoh (`main.go:2045`, `utility-usage` dengan `258,69;kg`): sudah benar, tidak berubah.

### 3.11 Yang sengaja TIDAK diubah

- Nama meter `Gas LPG` di semua tempat (`METER_LABEL` `main.go:1258`, `HOME_METER_LABEL` `main.go:1447`).
- Air PDAM tetap m³ di chip, kartu, riwayat, pratinjau, koreksi, dan `unitLabel`.
- Solar (Liter), WBP/LWBP (kWh), POC (kg per pcs `main.go:1050` — itu berat produk, bukan gas), seluruh CSS clay/ubox/tren, navigasi, dan urutan 4 kotak Beranda `[5,4,1,2]` (`main.go:1447`).

## 4. Kriteria terima (bisa dicek integrator/QA)

1. `grep` di wilayah `htmlPage` (`main.go:645` s.d. akhir template): nol kemunculan `faktor` (selain komentar baru §3.1 bila memakai kata itu — lebih baik nol), nol `kg/m³`, nol `belum ditetapkan`/`belum terhitung`/`belum bisa dihitung` yang merujuk gas, dan setiap `m³` yang tersisa terbukti milik Air PDAM.
2. Pilih Gas LPG di form Utility → chip `Satuan kg · tarif Rp19.279/kg`, label `Pemakaian gas hari ini (kg)`, placeholder `Contoh: 258,69`, hint ORS §3.2, tombol `Simpan pemakaian gas`. Pindah ke meter lain → semua kembali ke versi angka meter.
3. Isi `258,69` → Pratinjau menampilkan persis blok §3.3 dengan `Rp4.987.285` dan `11,25 Mmbtu`, tanpa baris angka sebelumnya/saat ini dan tanpa baris faktor.
4. Simpan → pesan sukses §3.2; kotak Beranda Gas LPG `258,69 kg` + `Rp4.987.285` + tren persen merah (naik dan turun sama-sama `--trend-red`); kartu Meter hari ini, riwayat, dan laporan harian menampilkan kg + biaya + Mmbtu sesuai §3.5/3.6/3.8.
5. Pengaturan: tidak ada field/tombol/teks faktor gas di DOM; sub judul `Angka awal (baseline) meter.`; pilihan baseline tidak memuat Gas LPG; pintasan Beranda bertuliskan `Baseline meter`.
6. Koreksi baris gas membuka dialog `Koreksi pemakaian gas` dengan nilai kg saat ini (§3.7).
7. Screenshot mobile 390px (Beranda + Utility gas terpilih + Pratinjau + Pengaturan) dilihat reviewer sebelum dinyatakan selesai; tidak ada teks terpotong di kotak 4 kolom Beranda dengan nilai kg 3 digit + biaya 7 digit.

## 5. Pemetaan skill → aturan → keputusan

| Skill / role (file yang dibaca) | Aturan spesifik | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| agency-agents Frontend Developer (`~/workspace/custom-skills/agency-agents/engineering/engineering-frontend-developer.md`) | Accessibility & mobile-first sebagai syarat default; semantic HTML + ARIA; state/error harus jelas | Label field gas eksplisit terhubung `for/id` yang sudah ada; `aria-label` kotak Beranda ditambah kg+biaya (§3.4); pesan validasi/sukses menyebut satuan kg (§3.2); kriteria screenshot 390px (§4.7) | §3.2, §3.4, §4.2, §4.7 spec ini; implementasi dibuktikan screenshot + grep §4.1 |
| agency-agents UI Designer (`~/workspace/custom-skills/agency-agents/design/design-ui-designer.md`) | Design system first; konsistensi komponen/token; handoff spec presisi untuk developer | Nol komponen/warna baru; pakai ulang `.ubox/.chip/.hint/.preview dl.kv/.mcard/.row` dan token `--trend-red` yang sudah ada; spec ditulis per elemen dengan teks final persis | §2, §3.1–3.11 (setiap baris menyebut kelas/token lama); CSS tren `main.go:662,755` dinyatakan tidak diubah |
| bahasa-indonesia (`~/workspace/custom-skills/bahasa-indonesia/SKILL.md` + `references/core.md`) | Bahasa Indonesia jelas/alami, istilah teknis repo-natural, hindari kalke/nominalisasi berat; angka format Indonesia | Copy final lugas: `Pemakaian gas hari ini (kg)`, `Isi pemakaian gas hari ini dalam kg, sama seperti di ORS.`; istilah `Mmbtu`/`tarif` dipertahankan apa adanya; desimal koma + ribuan titik (`258,69`, `Rp19.279`, `11,25 Mmbtu`) | Teks final di §3.2–3.10; contoh hitung §1 |
| no-slop-ui (`~/workspace/custom-skills/no-slop-ui/SKILL.md`) | Fungsional, jujur, bersih; pakai warna/sistem proyek yang sudah ada; tanpa copy dekoratif dan tanpa elemen pengisi | Hint gas satu kalimat faktual, bukan slogan; sub kotak Beranda diganti biaya nyata (bukan label asal-usul `riwayat ORS`); form faktor dihapus total, bukan disembunyikan; tidak ada kartu/grafik baru | §2, §3.4, §3.9; kriteria grep §4.1 |

Catatan gerbang bukti: tabel di atas memetakan aturan ke keputusan spec. Bukti implementasi (file:baris sesudah edit, hasil grep §4.1, screenshot 390px §4.7) wajib dilampirkan integrator pada laporan implementasi — spec ini sendiri bukan bukti implementasi.
