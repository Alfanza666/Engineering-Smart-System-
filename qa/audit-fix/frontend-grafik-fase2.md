# Spec Patch Frontend + Grafik Fase 2 — ESS Go v1.5.0 (H5, M2, M6, M7)

Role: Frontend Developer (agency-agents/engineering) + Grafik.
Sasaran integrator: `main.go` (6.994 baris), UI satu file di `const htmlPage`
(mulai baris 963). Dokumen ini spec siap tempel; penulis tidak mengedit `main.go`.
Semua nomor baris = v1.5.0 saat audit 13 Des 2026.
Aturan tempel: snippet JS di dokumen ini tanpa template literal dan tanpa
interpolasi kurung kurawal dolar, karena `htmlPage` adalah raw string Go.
Rumus terverifikasi tidak diubah (gas kg × tarif, Mmbtu kg × 0,043506105,
listrik selisih × 1.000, rasio biaya/1.000 pcs). CM/PM/WO tetap HOLD.
Data tidak diarang: nilai belum ditetapkan tampil sebagai belum ditetapkan,
bukan 0. Tanggal/jam WITA (Asia/Makassar) lewat `today()`/`witaParts()`
existing (2036–2044). Copy Bahasa Indonesia.
Fase ini fungsi + kejujuran data. Poles visual menyeluruh = Fase 4, tidak
dikerjakan di sini; syarat visual Fase 2 hanya: tidak overflow di 390px,
target sentuh ≥44px, fokus terlihat, status tidak hanya dibedakan warna.

Catatan definisi: `matriks-temuan.md` menandai H5/M2/M6/M7 BLOCKED-DEFINISI.
Definisi kerja Fase 2 dari koordinator (13 Des 2026) yang dipakai dokumen ini:
H5 mekanisme stok/harga belum ditetapkan + persetujuan tercatat stok kurang;
M2 perbandingan setara + hari kosong jujur + grafik/tabel konsisten;
M6 import pratinjau→konfirmasi + template nama meter + audit manusiawi;
M7 Pengaturan anggaran + tarif semua meter, angka awal hanya flow meter.
Hana tetap menulis uji penutupnya; spec ini tidak menyatakan temuan tertutup.

## 1. Tujuan

1. H5 — Stok 0 yang belum pernah ditetapkan tidak lagi tampil "Habis/Rp0";
   Admin Sparepart bisa menetapkan stok awal + harga dengan alasan tercatat;
   pemakaian saat stok 0/kurang/belum ditetapkan melewati peringatan eksplisit
   dan persetujuan tercatat, bukan blokir diam-diam dan bukan lolos diam-diam;
   nilai stok hanya menjumlah yang benar-benar bisa dinilai.
2. M2 — Semua perbandingan bulan memakai basis setara tanggal-ke-tanggal
   (contoh 13 Des: 1–13 Des vs 1–13 Nov) dan labelnya menyebut rentang itu;
   hari kosong ditandai "Belum ada data", tidak digambar/ditulis Rp0;
   judul kartu, aria-label grafik, caption, dan tooltip menyebut rentang dan
   basis yang sama; biaya/1.000 pcs satu basis di semua tempat (hari lengkap);
   setiap tabel Laporan jumlah header = jumlah sel per baris.
3. M6 — Import: pilih berkas → pratinjau tabel diterima/ditolak/duplikat →
   konfirmasi eksplisit → hasil server; template memakai nama meter manusiawi,
   bukan kode angka ajaib; Catatan perubahan menampilkan label manusiawi dan
   sebelum→sesudah yang terbaca, bukan JSON mentah/istilah mesin.
4. M7 — Pengaturan (Administrator) bisa mengatur anggaran + tarif + batas
   harian untuk kelima meter termasuk Gas LPG dan Solar; anggaran sparepart
   bulanan bisa diatur dan dipakai kartu Biaya Sparepart secara jujur;
   angka awal meter hanya untuk flow meter (Air PDAM, Listrik WBP, LWBP).

## 2. Temuan / akar masalah (hasil grep/baca kode, bukan asumsi)

### H5 — 0 ambigu: belum ditetapkan = habis = Rp0

- `Material.Stock`/`LastPrice` float64 non-nullable (119–128): tidak ada
  penanda "sudah ditetapkan". Import material stok/harga kosong → 0
  (4555–4562); Good Issue import membuat material baru stok 0 (4664).
- UI membaca 0 sebagai fakta: daftar stok `rp(m.last_price)` + pill Habis
  (2801–2805), combo material "Stok 0 … Rp0" (3718–3720), `matInfo`
  harga Rp0 (2307–2314), `siMatInfo`/`siPreview` nilai masuk Rp0 (3636–3645),
  KPI stok habis menghitung semua stock<=0 (2541), peringatan stok habis
  per material (2500–2502).
- Nilai stok menjumlah `stock*last_price` tanpa menyebut yang tidak bisa
  dinilai (3798–3803, 3808–3811, 3856–3857; backend overview 5560–5565).
- Pemakaian melebihi stok tersedia diblokir total di UI (matInfo menonaktifkan
  tombol 2313; submit menolak 3101–3102) dan server menolak buat permintaan
  (6681–6684) serta persetujuan "stok tidak cukup" (6915–6920). Tidak ada
  jalur peringatan + persetujuan tercatat, jadi pemakaian nyata saat stok
  sistem 0 (karena stok awal belum ditetapkan) tidak bisa dicatat sama sekali.
- Form yang ada: barang masuk (1734–1756, harga boleh kosong 1747–1748) dan
  penyesuaian stok beralasan (1758–1775). Tidak ada form penetapan stok
  awal + harga sebagai satu tindakan beralasan; penyesuaian tidak menyentuh
  harga, barang masuk mengasumsikan stok lama sudah benar.

### M2 — Basis perbandingan tidak setara, hari kosong jadi Rp0, label tidak konsisten

- `periodDates('month')` (2435–2441): bulan ini 1–hari ini vs bulan lalu
  1–akhir bulan penuh. Kotak utility labelnya hanya "bulan lalu"
  (trendHtml/trendAria 2449–2464, renderUtilBoxes 2628–2645).
- Overview: delta biaya utility + sparepart vs `utility_prev_month`/
  `sparepart_prev_month` sebulan penuh (2656–2662; backend 5451–5462,
  5573–5579), label "dari bulan lalu" tanpa rentang.
- Tabel meter overview: header 3 kolom (Meter, Bulan ini, Biaya) tetapi baris
  4 sel (usage, cost, prev_month_cost tanpa header) (2669–2671). Nama meter
  mentah dari server ("LPG Usage") bukan label UI "Gas LPG".
- `barChart` aria-label terkunci "7 hari" (2351) padahal dipanggil untuk
  14 hari (2672–2679, judul kartu 1840 "Biaya utility 14 hari"); caption
  tidak menyebut rentang/basis rata-rata (2368). Hari tanpa data: totals 0 →
  batang setinggi 2px + tooltip Rp0 (2360–2361), rata-rata hanya hari
  berdata tetapi tidak dinyatakan (2345–2346).
- `trendChart`: titik hari kosong dibuang lalu garis menyambung melompati
  kekosongan seolah kontinu (2375, 2384–2385); aria tidak menyebut hari kosong.
- Sparkline biaya sparepart: hari kosong digambar 0 (2578–2588); satu hari
  berdata tampil "Belum ada pengeluaran 7 hari" (2590); aria tanpa nilai/rentang.
- Laporan 7 hari: judul "Biaya per hari, Des 2026" dari bulan hari terakhir
  (2766) padahal rentang 7 hari bisa lintas bulan; hari kosong disaring
  hilang dari tabel (2769–2774); hari POC saja tampil biaya Rp0.
- Tabel POC 14 hari: hari kosong disaring hilang (3852), biaya Rp0 bila hanya
  POC, ambang lengkap terkunci angka 5 (3845) bukan jumlah meter; caption
  "5 meter lengkap" (3848).
- Biaya/1.000 pcs beda basis: overview hanya hari lengkap sebulan
  (backend 5532–5556, label tile 2661 tanpa periode), ringkasan POC hari ini
  menjumlah biaya meter apa pun yang sudah masuk walau belum lengkap
  (2742–2753). Dua angka bernama sama, basis berbeda.
- Export bulanan bulan berjalan: tren sampai akhir bulan termasuk hari depan
  Rp0 dan pembanding bulan lalu penuh (backend 4944–4960, monthRange
  4774–4783). Ini wilayah backend; kontrak perbaikannya di §4.6, UI tidak
  boleh mengklaim export sudah setara sebelum backend berubah.

### M6 — Import tanpa pratinjau keputusan, template kode ajaib, audit istilah mesin

- Pratinjau CSV hanya 5 baris mentah pertama tanpa klasifikasi
  diterima/ditolak/duplikat (3465–3478). XLSX: `impRows=1` lalu boleh import
  buta, rincian "tampil setelah import" (3460–3464). Konfirmasi hanya
  `window.confirm` generik tanpa hitungan (3483).
- Template utility/utility-usage memakai `meter_id` angka (3437, 3440) dan
  teks bantuan "Meter: 1 Air, 2 Gas, 3 Solar, 4 WBP, 5 LWBP" (1948).
  Backend utility sebenarnya menerima nama meter persis master
  (4430–4442: "PDAM Produksi", "LPG Usage", …) bukan label UI; utility-usage
  hanya meter_id (4592).
- Template issues/tools header-nya kalimat koma, bukan header kolom yang bisa
  diparse (3441–3442), tidak cocok dengan IMP_HEADERS (3444).
- Audit UI mengabaikan before/after sama sekali (3412–3426). Peta label tidak
  menutup action backend nyata: `stock_in` (6848) vs peta `barang_masuk`,
  `set_initial_meter` (5227) vs peta `atur_angka_awal`, `import_utility` dst
  (4764) vs peta `import`, `user_disable` dst (5347), `restore_backup`
  (6037), `recalc_anomaly` (5701) — semua jatuh ke fallback underscore→spasi
  (3395–3404). Entity `meter:2`, `material:123`, `import:utility` tampil
  mentah/nomor (3405–3411). Pencarian audit memakai JSON.stringify mentah
  (3414) — bisa mencocokkan isi hash/field mesin.

### M7 — Pengaturan hanya angka awal; tarif/anggaran terkunci di kode

- Layar Pengaturan hanya form angka awal (1967–1984). Tarif terkunci di
  master meter Go (215–219); `applySettings` hanya mengambil tarif gas
  (2319–2320). `LIMITS` batas harian semua 0 terkunci di JS (2316).
  Anggaran sparepart: catatan "belum diatur" permanen di renderCost
  (2572–2574, 2603), tidak ada tempat mengaturnya. Config backend hanya
  meter_initial + sumber (52–55, 5139–5152).
- Angka awal: dropdown menyaring hanya Gas (3365), Solar ikut tampil padahal
  backend menolak meter pemakaian langsung id 2 dan 3 (5170–5173) — pengguna
  memilih Solar, mengisi, lalu ditolak server. Flow meter = Air PDAM (1),
  Listrik WBP (4), Listrik LWBP (5) sesuai Type master (215–219).
- `meterStatus` membandingkan batas dengan `t.usage` mentah (2326–2328):
  untuk WBP/LWBP usage mentah belum ×1.000, jadi begitu batas harian diatur
  dalam kWh perbandingannya salah skala. Harus `usageDisp`.

## 3. Keputusan

D1. **Penanda ditetapkan, bukan menebak dari 0.** Kontrak API material tambah
`stock_known` dan `price_known` (boolean). UI: `true` = nilai fakta (0 berarti
habis / harga Rp0 ditetapkan); `false` = belum ditetapkan. Selama server lama
belum mengirim field itu, UI memperlakukan nilai bukan-0 sebagai diketahui dan
0 sebagai belum ditetapkan — itu pembacaan jujur atas ambiguitas existing,
bukan karangan. Migrasi backend (§4.6) menetapkan penanda dari bukti transaksi,
sisanya tetap belum ditetapkan sampai Admin Sparepart menetapkan.

D2. **Nilai stok = nilai yang bisa dinilai + sisa yang belum.** Hanya material
stok diketahui >0 dan harga diketahui yang dijumlah. Tile selalu menyebut
cakupan: "dari X material, Y belum bisa dinilai". Defisit (stok negatif hasil
persetujuan tercatat) tidak mengurangi nilai stok dan ditampilkan terpisah.

D3. **Stok kurang: peringatan + persetujuan tercatat, stok boleh defisit.**
Peminta melihat peringatan dan wajib mencentang pengakuan + alasan khusus;
permintaan tetap PENDING bertanda stok kurang. Penyetuju (Admin Sparepart,
bukan peminta sendiri — aturan existing dipertahankan) melihat defisit persis,
wajib mencentang + alasan persetujuan; stok sesudah boleh negatif dan tampil
"Defisit", supaya selisih wajib direkonsiliasi lewat barang masuk/penyesuaian,
bukan ditutup diam-diam ke 0. Tanpa centang/alasan: tidak terkirim (UI) dan
ditolak (server, §4.6). Ini menggantikan blokir total existing.

D4. **Basis setara tanggal-ke-tanggal, dihitung UI dari data yang sudah
dimuat.** Jendela pembanding = tanggal 1 s.d. min(hari ini, hari terakhir
bulan lalu) di kedua bulan (31 Mar vs Feb → 1–28 Mar vs 1–28 Feb). Nilai utama
tile tetap bulan berjalan 1–hari ini; persen delta dihitung dari jendela
setara dan labelnya menyebut kedua rentang + cakupan hari tercatat
(mis. "Naik 5,0% · 1–13 Des vs 1–13 Nov 2026 · tercatat 13/13 vs 11/13 hari").
Tanpa data pembanding / pembanding 0: tidak ada persen, teks
"Belum ada pembanding 1–13 Nov 2026". Minggu: 7 hari vs 7 hari sebelumnya
dengan rentang tanggal, bukan "minggu lalu" saja. Hari ini vs kemarin tetap.

D5. **Hari kosong ≠ Rp0, di semua grafik dan tabel.** Model hari:
`cost: null` bila tidak ada reading, atau ada reading berbiaya null
(belum bisa dihitung). Batang kosong = slot bergaris putus-putus tanpa isi +
tooltip "Belum ada data"; garis tren putus di hari kosong; sparkline putus;
tabel menampilkan semua hari dalam rentang dengan sel "Belum ada data".
Rata-rata grafik = rata-rata hari tercatat, dan caption/aria menyatakannya
beserta jumlah hari kosong. Rp0 hanya bila reading ada dan biayanya memang 0
(mis. angka awal/baseline).

D6. **Satu basis biaya/1.000 pcs: hari lengkap.** Hari lengkap = semua meter
tercatat + POC >0 pada hari yang sama (rumus existing overview dipertahankan).
Overview: bulan berjalan, label periode + jumlah hari lengkap. Ringkasan POC:
hari ini hanya bila hari ini lengkap, selain itu "—" + "baru X dari Y meter
tercatat hari ini". Tabel POC per hari sama. Tidak ada lagi rasio dari biaya
sebagian meter.

D7. **Import dua tahap dengan pratinjau server (dry-run), tanpa import buta.**
Pilih berkas → UI mengirim ke endpoint import yang sama dengan `?dry_run=1`
→ tabel pratinjau diterima/ditolak/duplikat per baris → tombol konfirmasi
menyebut hitungan diterima → kirim ulang tanpa dry-run → hasil server tabel
yang sama. Dry-run belum tersedia (404/405) = tombol import tetap nonaktif
dan pesan jujur; berkas tidak diimport. Berlaku CSV dan XLSX sama.
Server tetap otoritas validasi/duplikat; UI tidak mengarang klasifikasi.

D8. **Template nama manusiawi, kode lama tetap diterima server.** Template dan
teks bantuan hanya nama meter label UI (Air PDAM, Gas LPG, Solar, Listrik WBP,
Listrik LWBP) dan header Bahasa Indonesia. Server menerima alias label UI +
nama master lama + `meter_id` lama (kompatibilitas berkas lama), tetapi UI
tidak pernah menampilkan kode angka itu lagi.

D9. **Audit: label + sebelum→sesudah whitelist.** UI memetakan semua action
backend nyata ke Bahasa Indonesia, entity ke nama benda, dan merender diff
hanya field whitelist dengan format manusiawi. Field sensitif
(pass/password/hash/token) tidak pernah dirender dan tidak ikut pencarian.
JSON mentah tidak tampil ke pengguna.

D10. **Pengaturan Administrator, beralasan, berlaku ke depan.** Tarif, batas
harian, anggaran per meter, anggaran sparepart: kosong = belum ditetapkan
(bukan 0); perubahan wajib alasan/sumber, tercatat audit sebelum→sesudah,
dan tarif baru hanya untuk pencatatan berikutnya — biaya tercatat lama tidak
dihitung ulang diam-diam. Angka awal hanya flow meter; Gas LPG dan Solar
dijelaskan sebagai pemakaian langsung tanpa angka awal.

D11. **Motion: tidak ada animasi baru untuk angka/grafik Fase 2.** Pratinjau,
peringatan, dan hasil import muncul langsung (state indication lewat teks +
pill, bukan gerak). Dialog persetujuan memakai dialog existing. Press state
existing dipertahankan; `prefers-reduced-motion` global existing (1095)
tetap berlaku. Alasan: frekuensi tinggi + data harus terbaca persis; animasi
count-up/grafik beranimasi berisiko menyembunyikan nilai akhir.

## 4. Spesifikasi patch siap tempel

Urutan tempel: §4.0 helper+CSS → §4.1 H5 → §4.2 M2 → §4.3 M6 → §4.4 M7.
Kontrak backend yang wajib menyertai ada di §4.6; UI di bawah sudah jujur
bila kontrak belum ada (field absen = belum ditetapkan, endpoint 404 =
pesan belum tersedia + tidak ada perubahan lokal), tetapi gerbang Fase 2
tidak lolos sebelum kontrak §4.6 hijau.

### 4.0 Helper bersama + CSS minimal

Tempel sesudah `shiftDay`/`last7Dates` (2050–2051). Helper ini dipakai
H5/M2/M7; jangan duplikasi hitungan di render masing-masing.

```js
/* ===== Fase 2: helper kejujuran data (H5/M2/M7) ===== */
function reservedQty(mid){return DATA.issues.filter(function(x){return x.material_id===mid&&x.status==='PENDING'}).reduce(function(a,x){return a+x.qty},0)}
function stockKnown(m){return !!m&&(m.stock_known===true||(m.stock_known===undefined&&Number(m.stock)!==0))}
function priceKnown(m){return !!m&&(m.price_known===true||(m.price_known===undefined&&Number(m.last_price)!==0))}
function stockState(m){
  var res=reservedQty(m.id);
  if(!stockKnown(m))return{key:'unknown',label:'Stok belum ditetapkan',cls:'wait',avail:null,res:res};
  var avail=m.stock-res;
  if(m.stock<0)return{key:'deficit',label:'Defisit '+num(-m.stock)+' '+m.unit,cls:'bad',avail:avail,res:res};
  if(m.stock===0)return{key:'empty',label:'Habis',cls:'bad',avail:avail,res:res};
  if(avail<=0)return{key:'reserved',label:'Sudah dipesan semua',cls:'warn',avail:avail,res:res};
  if(avail<=5)return{key:'low',label:'Stok menipis',cls:'warn',avail:avail,res:res};
  return{key:'ok',label:'',cls:'ok',avail:avail,res:res};
}
function stockText(m){return stockKnown(m)?num(m.stock)+' '+m.unit:'Belum ditetapkan'}
function priceText(m){return priceKnown(m)?rp(m.last_price):'Harga belum ditetapkan'}
function stockStats2(){
  var empty=0,deficit=0,low=0,unknown=0,priceUnknown=0,value=0,valued=0,unvalued=0;
  DATA.materials.forEach(function(m){
    var st=stockState(m);
    if(st.key==='unknown')unknown++;
    else if(st.key==='deficit')deficit++;
    else if(st.key==='empty')empty++;
    else if(st.key==='low'||st.key==='reserved')low++;
    if(!priceKnown(m))priceUnknown++;
    if(stockKnown(m)&&m.stock>0&&priceKnown(m)){value+=m.stock*m.last_price;valued++}
    else if(!stockKnown(m)||(m.stock>0&&!priceKnown(m)))unvalued++;
  });
  return{empty:empty,deficit:deficit,low:low,unknown:unknown,priceUnknown:priceUnknown,
    value:value,valued:valued,unvalued:unvalued,total:DATA.materials.length,pend:pendingList().length};
}
function valueSub(st){return st.unvalued?('dari '+num(st.valued)+' material, '+num(st.unvalued)+' belum bisa dinilai'):('dari '+num(st.valued)+' material')}
function rangeLabel(from,to){
  if(from.slice(0,7)===to.slice(0,7))return (+from.split('-')[2])+'–'+tgl(to);
  return tglShort(from)+' '+from.split('-')[0]+'–'+tgl(to);
}
function equalMonthBasis(){
  var td=today(),d=parseD(td),prevLast=new Date(d.getFullYear(),d.getMonth(),0);
  var day=Math.min(d.getDate(),prevLast.getDate());
  function ds(y,m,dd){return fmtD(new Date(y,m,dd))}
  var curFrom=ds(d.getFullYear(),d.getMonth(),1),curTo=ds(d.getFullYear(),d.getMonth(),day);
  var prevFrom=ds(prevLast.getFullYear(),prevLast.getMonth(),1),prevTo=ds(prevLast.getFullYear(),prevLast.getMonth(),day);
  return{curFrom:curFrom,curTo:curTo,prevFrom:prevFrom,prevTo:prevTo,days:day,
    label:rangeLabel(curFrom,curTo)+' vs '+rangeLabel(prevFrom,prevTo)};
}
function dayUtility(dt){
  var rows=DATA.utility.filter(function(r){return r.date===dt});
  if(!rows.length)return{date:dt,cost:null,meters:0,unknownCost:false};
  var seen={},unknown=false,cost=0;
  rows.forEach(function(r){seen[r.meter_id]=1;if(r.cost==null)unknown=true;else cost+=Number(r.cost)||0});
  return{date:dt,cost:unknown?null:cost,meters:Object.keys(seen).length,unknownCost:unknown};
}
function utilityCostRange(from,to){
  var cost=0,days=0,complete=0,unknown=0,d=from,guard=0;
  while(d<=to&&guard<400){var du=dayUtility(d);
    if(du.meters>0)days++;
    if(du.meters>=DATA.meters.length&&DATA.meters.length)complete++;
    if(du.unknownCost)unknown++;else if(du.cost!=null)cost+=du.cost;
    d=shiftDay(d,1);guard++}
  return{cost:cost,days:days,complete:complete,unknown:unknown};
}
function approvedRange(from,to){
  var rows=DATA.issues.filter(function(x){return x.status==='APPROVED'&&x.date>=from&&x.date<=to});
  var seen={};rows.forEach(function(x){seen[x.date]=1});
  return{amount:rows.reduce(function(a,x){return a+x.amount},0),count:rows.length,days:Object.keys(seen).length};
}
function ratio1000Range(from,to){
  var cost=0,pcs=0,days=0,d=from,guard=0;
  while(d<=to&&guard<400){
    var du=dayUtility(d),poc=DATA.poc.filter(function(x){return x.date===d})[0];
    if(poc&&poc.pcs>0&&du.cost!=null&&DATA.meters.length&&du.meters>=DATA.meters.length){cost+=du.cost;pcs+=poc.pcs;days++}
    d=shiftDay(d,1);guard++}
  return{value:pcs>0?cost/(pcs/1000):null,days:days,pcs:pcs,cost:cost};
}
function deltaBasisText(cur,prev,basis,curDays,prevDays){
  var cov='tercatat '+curDays+'/'+basis.days+' vs '+prevDays+'/'+basis.days+' hari';
  if(prev==null||!prev)return 'Belum ada pembanding '+rangeLabel(basis.prevFrom,basis.prevTo);
  var d=(cur-prev)/prev*100;
  var word=d>0?'Naik ':d<0?'Turun ':'Sama ';
  return word+Math.abs(d).toLocaleString('id-ID',{minimumFractionDigits:1,maximumFractionDigits:1})+'% · '+basis.label+' · '+cov;
}
```

Catatan integrator: `stockStats()` lama (3798–3804) diganti `stockStats2()`
di semua pemanggil (3809, 3814, 3856) lalu fungsi lama dihapus (dead code).
`pendingList` adalah function declaration (2217), aman dipanggil helper.

CSS tempel sesudah `.repwrap` (1230). Hanya anti-overflow + target sentuh,
bukan poles visual:

```css
/* Fase 2: anti-overflow 390, status terbaca tanpa warna saja */
.stockrow .rowside{max-width:48%}
.stockrow .pill{white-space:normal;text-align:center;line-height:1.25}
.warnbox{border:1px solid var(--warning-ink);background:var(--warning-soft);color:var(--warning-ink);border-radius:var(--r-field);padding:12px;margin:0 0 var(--s-3);font-size:var(--t-sm);overflow-wrap:anywhere}
.warnbox label{display:flex;gap:10px;align-items:flex-start;font-weight:600;margin:10px 0 0;min-height:44px}
.warnbox input[type=checkbox]{width:22px;height:22px;flex:none;margin-top:2px}
.impchips{display:flex;flex-wrap:wrap;gap:8px;margin:0 0 var(--s-3)}
.impchips button{min-height:44px;padding:0 14px;border-radius:999px;border:1px solid var(--line);background:var(--card);color:var(--ink);font-weight:600}
.impchips button[aria-pressed=true]{background:var(--primary);color:var(--primary-ink)}
table.rep td.wrapcell{white-space:normal;overflow-wrap:anywhere;min-width:140px}
.auditdiff{margin:6px 0 0;padding:0;list-style:none;font-size:var(--t-sm);color:var(--muted)}
.auditdiff li{overflow-wrap:anywhere;padding:2px 0}
.setgrid{display:grid;grid-template-columns:1fr;gap:0 var(--s-3)}
@media(min-width:640px){.setgrid{grid-template-columns:1fr 1fr}.setgrid .full{grid-column:1/-1}}
```

Periksa nama token `--warning-ink/--warning-soft` memang dipakai `.msg.warn`
(1148); jangan buat token baru di Fase 2.

### 4.1 H5 — Stok/harga belum ditetapkan, form penetapan, persetujuan tercatat

#### 4.1.1 Tampilan stok jujur di semua permukaan

Ganti blok daftar stok di `renderHistory` (2801–2805):

```js
  var stockQ=(($('stockSearch')||{}).value||'').toLowerCase();var stockList=DATA.materials.filter(function(m){return!stockQ||(m.code+' '+m.name).toLowerCase().indexOf(stockQ)>-1});
  $('stockTable').innerHTML=stockList.length?stockList.slice(0,100).map(function(m){
    var st=stockState(m);
    var pill=st.label?'<span class="pill '+st.cls+'">'+esc(st.label)+'</span>':'';
    var meta=esc(m.code)+(st.res?', dipesan '+num(st.res)+' '+esc(m.unit):'')
      +(stockKnown(m)&&st.avail!=null?', tersedia '+num(st.avail)+' '+esc(m.unit):'');
    return'<div class="row stockrow"><div class="main"><strong>'+esc(m.name)+'</strong><div class="meta">'+meta+'</div></div>'
      +'<div class="rowside"><div class="amt">'+esc(stockText(m))+'</div><div class="meta">'+esc(priceText(m))+'</div>'+pill+'</div></div>'}).join('')
    :'<p class="empty">'+(stockQ?'Tidak ada material cocok dengan "'+esc($('stockSearch').value.trim())+'".':'Belum ada material tercatat.')+'</p>';
```

Ganti chip combo di `makeCombo` (3717–3720) agar pencarian material di ketiga
form sama jujurnya:

```js
      var st=stockState(m);
      var stokChip=stockKnown(m)?('Stok '+num(st.avail)+' '+m.unit):'Stok belum ditetapkan';
      return'<button type="button" class="combo-item'+(i===selIdx?' sel':'')+'" data-combo="'+m.id+'" role="option"><b>'+esc(m.name)+'</b>'
        +'<span class="combo-chips"><i>'+esc(m.code)+'</i><i class="'+(st.key==='ok'?'':'bad')+'">'+esc(stokChip)+'</i><i>'+esc(priceText(m))+'</i></span></button>'}).join('');
```

Ganti `matInfo` (2300–2314) dan tambah kotak peringatan di form pemakaian.
HTML: sisipkan sebelum `<div class="actions">` form issue (1812):

```html
            <div class="warnbox" id="issueStockWarn" hidden>
              <p id="issueStockWarnText" style="margin:0"></p>
              <label for="issueStockAck"><input id="issueStockAck" type="checkbox">
                <span>Saya paham stok tercatat tidak mencukupi dan permintaan ini memerlukan persetujuan tercatat Admin Sparepart.</span></label>
              <div class="field" style="margin:10px 0 0"><label for="issueStockReason">Alasan tetap mengambil walau stok kurang</label>
                <input id="issueStockReason" type="text" maxlength="300" placeholder="Contoh: barang fisik ada di rak, stok sistem belum ditetapkan"></div>
            </div>
```

```js
function issueStockShortage(m,qty){
  if(!m)return null;
  var st=stockState(m);
  if(!stockKnown(m))return{kind:'unknown',text:'Stok '+m.name+' belum ditetapkan, jadi kecukupan stok belum bisa dipastikan.'};
  if(isFinite(qty)&&qty>0&&qty>st.avail)return{kind:'short',text:'Jumlah '+num(qty)+' '+m.unit+' melebihi stok tersedia '+num(st.avail)+' '+m.unit+' (stok '+num(m.stock)+', sudah dipesan '+num(st.res)+'). Sesudah disetujui stok menjadi '+num(m.stock-qty)+' '+m.unit+'.'};
  if(st.avail<=0)return{kind:'short',text:'Stok tersedia '+m.name+' saat ini '+num(st.avail)+' '+m.unit+'.'};
  return null;
}
function matInfo(){
  var m=selectedMat(),qty=parseID(($('qty')||{}).value||'');
  var warn=$('issueStockWarn');
  if(!m){if($('matUnit'))$('matUnit').value='—';
    if($('matTotal'))$('matTotal').textContent='—';
    if(warn)warn.hidden=true;
    if($('matInfo'))$('matInfo').textContent=DATA.materials.length?'Ketik minimal 2 huruf, lalu pilih material.':'Belum ada material tercatat.';
    return}
  var st=stockState(m);
  $('matUnit').value=m.unit;
  $('matTotal').textContent=isFinite(qty)&&qty>0?(priceKnown(m)?rp(qty*m.last_price):'Harga belum ditetapkan'):'—';
  var info=m.name+', kode '+m.code+', '+priceText(m).toLowerCase()+'. '
    +(stockKnown(m)?('Stok tersedia '+num(st.avail)+' '+m.unit+(st.res?', sudah dipesan '+num(st.res)+' '+m.unit:'')+'.'):'Stok belum ditetapkan.');
  if(isFinite(qty)&&qty>0&&stockKnown(m))info+=qty>st.avail?' Jumlah melebihi stok tersedia.':' Sesudah pemakaian tersisa '+num(st.avail-qty)+' '+m.unit+'.';
  $('matInfo').textContent=info;
  var short=issueStockShortage(m,qty);
  if(warn){warn.hidden=!short;if(short)$('issueStockWarnText').textContent=short.text}
  if($('issueBtn'))$('issueBtn').disabled=false;
}
```

Tombol kirim tidak lagi dinonaktifkan karena stok (keputusan D3); yang
memblokir adalah centang + alasan khusus belum terisi, divalidasi saat submit
dan difokuskan. Ganti validasi stok di submit issue (3100–3102) dan payload
(3106):

```js
  var short=issueStockShortage(mat,qty);
  if(short){
    if(!$('issueStockAck').checked){showMsg('sMsg','Centang pengakuan stok kurang dulu, agar persetujuannya tercatat.','warn');$('issueStockAck').focus();return}
    if($('issueStockReason').value.trim().length<10){showMsg('sMsg','Alasan tetap mengambil walau stok kurang wajib diisi, minimal 10 karakter.','warn');$('issueStockReason').focus();return}
  }
```

```js
      var x=await api('/api/sparepart/issue','POST',{material_id:mat.id,qty:qty,reason:$('reason').value.trim(),job_ref:$('job').value.trim(),note:$('issueNote').value.trim(),date:$('issueDate').value||today(),
        stock_ack:!!short,stock_ack_reason:short?$('issueStockReason').value.trim():''});
      showMsg('sMsg','Permintaan '+x.material+' sebanyak '+num(x.qty)+' terkirim'+(priceKnown(mat)?(', nilai '+rp(x.amount)):', nilai belum bisa dihitung karena harga belum ditetapkan')+'. Menunggu persetujuan Admin Sparepart'+(short?' dengan catatan stok kurang':'')+'.','ok');
      $('qty').value='';$('reason').value='';$('job').value='';$('issueNote').value='';
      $('issueStockAck').checked=false;$('issueStockReason').value='';saveDraft()});
```

#### 4.1.2 Persetujuan tercatat saat stok 0/kurang

Riwayat pemakaian (2796–2798): tambah pill bila `x.stock_warning` dan baris
meta persetujuan bila `x.stock_override_reason`. Sisipkan ke string row:

```js
    var warnPill=r.stock_warning?'<span class="pill warn">Stok kurang</span>':'';
    var overMeta=r.stock_override_reason?'<div class="meta">Disetujui walau stok kurang oleh '+esc(r.approved_by||'')+': '+esc(r.stock_override_reason)+'</div>':'';
```

lalu `overMeta` sesudah meta peminta dan `warnPill` sebelum `statusPill(r.status)`.
Antrean persetujuan di Beranda memakai row yang sama? Periksa pemanggil
`approveButtons` (2423–2428) — pill yang sama wajib tampil di antrean;
integrator menempel `warnPill` di kedua render row issue.

Ganti `processIssue` (2807–2819): penolakan tetap confirm biasa; persetujuan
dengan kekurangan membuka dialog centang + alasan (dialog existing
`openDialog`, fokus otomatis ke field pertama, Escape = batal, tidak ada
animasi baru):

```js
async function processIssue(btn,action){
  var id=btn.getAttribute('data-'+action);
  var iss=DATA.issues.filter(function(x){return x.id===+id})[0];
  var onHome=!!btn.closest('#queueList');
  function done(r){
    var txt=action==='approve'?('Permintaan '+r.material+' disetujui. Sisa stok sekarang '+num(r.stock_after)+'.'):('Permintaan '+r.material+' ditolak.');
    return loadAll().then(function(){showMsg(onHome?'homeMsg':'sMsg',txt,'ok')});
  }
  if(action==='reject'){
    if(iss&&!window.confirm('Tolak permintaan '+iss.material+' sebanyak '+num(iss.qty)+'?'))return;
    try{var r0=await busy('issue'+id,btn,'Menolak…',function(){return api('/api/sparepart/issue/'+id+'/reject','POST',{})});await done(r0)}
    catch(e){showMsg(onHome?'homeMsg':'sMsg',humanErr(e),'err')}
    return;
  }
  var mat=iss?DATA.materials.filter(function(m){return m.id===iss.material_id})[0]:null;
  /* Permintaan ini sendiri ikut reserved; kecukupan persetujuan dihitung
     terhadap stok fisik, bukan tersedia sesudah reservasi dirinya. */
  var fisikKurang=mat&&(!stockKnown(mat)||iss.qty>mat.stock);
  if(!fisikKurang){
    if(iss&&!window.confirm('Setujui permintaan '+iss.material+' sebanyak '+num(iss.qty)+'? Stok akan berkurang.'))return;
    try{var r1=await busy('issue'+id,btn,'Menyetujui…',function(){return api('/api/sparepart/issue/'+id+'/approve','POST',{})});await done(r1)}
    catch(e){showMsg(onHome?'homeMsg':'sMsg',humanErr(e),'err')}
    return;
  }
  var sisa=stockKnown(mat)?num(mat.stock-iss.qty)+' '+mat.unit:'belum bisa dipastikan';
  openDialog({title:'Setujui walau stok kurang',okLabel:'Setujui dan catat',
    sub:iss.material+', diminta '+num(iss.qty)+' '+mat.unit+'. '
      +(stockKnown(mat)?('Stok tercatat '+num(mat.stock)+' '+mat.unit+', sesudah disetujui menjadi '+sisa+'.'):'Stok material ini belum ditetapkan.')
      +(iss.stock_ack_reason?(' Alasan peminta: '+iss.stock_ack_reason):''),
    fields:'<div class="warnbox"><label for="dlgStockAck"><input id="dlgStockAck" type="checkbox">'
      +'<span>Saya menyetujui pemakaian ini walau stok tercatat kurang, dan persetujuan ini tercatat atas nama saya.</span></label></div>'
      +'<div class="field"><label for="dlgStockReason">Alasan persetujuan (wajib)</label>'
      +'<textarea id="dlgStockReason" maxlength="300" placeholder="Contoh: barang fisik terverifikasi di rak B2"></textarea></div>',
    onSubmit:async function(){
      if(!$('dlgStockAck').checked)throw new Error('Centang persetujuan stok kurang dulu.');
      var reason=$('dlgStockReason').value.trim();
      if(reason.length<10)throw new Error('Alasan persetujuan wajib diisi, minimal 10 karakter.');
      var r=await api('/api/sparepart/issue/'+id+'/approve','POST',{stock_override:true,stock_override_reason:reason});
      closeDialog();await done(r);
    }});
}
```

Catatan: `busy` di dalam dialog sudah
ditangani submit dialog existing (3166–3170).

#### 4.1.3 Form penetapan stok awal + harga (Admin Sparepart, beralasan)

HTML: sisipkan di dalam `#stockInCard` sesudah form penyesuaian, sebelum
"Riwayat barang masuk" (1776). Seluruh kartu sudah khusus Admin Sparepart
(2279, 3648); form baru mewarisi gerbang itu + server 403 (§4.6).

```html
          <h2 class="subhead">Stok awal dan harga</h2>
          <p class="sub mb12">Untuk material yang stok atau harganya belum ditetapkan. Penetapan tercatat dengan alasan.</p>
          <form id="stockBaseForm" novalidate>
            <div class="grid2">
              <div class="field full"><label for="baseMatSearch">Kode / Nama Material <span class="req">*</span></label>
                <div class="combo"><input id="baseMatSearch" type="search" autocomplete="off" placeholder="Ketik kode atau nama material">
                <div class="combo-list" id="baseMatList" hidden></div></div>
                <p class="hint" id="baseMatInfo">Ketik minimal 2 huruf, lalu pilih material.</p></div>
              <div class="field"><label for="baseStock">Stok awal hasil hitung fisik</label>
                <input id="baseStock" type="text" inputmode="decimal" autocomplete="off" placeholder="Kosongkan bila stok tidak diubah">
                <p class="hint">Isi 0 bila hasil hitung fisik memang habis.</p></div>
              <div class="field"><label for="basePrice">Harga satuan, Rp</label>
                <input id="basePrice" type="text" inputmode="decimal" autocomplete="off" placeholder="Kosongkan bila harga tidak diubah">
                <p class="hint">Isi 0 hanya bila harga memang Rp0.</p></div>
              <div class="field full"><label for="baseReason">Alasan dan sumber penetapan <span class="req">*</span></label>
                <input id="baseReason" type="text" maxlength="300" placeholder="Contoh: opname 13 Des 2026, harga dari PO terakhir"></div>
            </div>
            <p class="stockin-note" id="basePreview" aria-live="polite"></p>
            <div class="actions"><button class="btn block" type="submit" id="stockBaseBtn">Simpan penetapan</button></div>
            <div class="msg" id="baseMsg" role="status" aria-live="polite"></div>
          </form>
```

JS tempel sesudah handler `stockAdjForm` (3797). Kosong ≠ 0 dibedakan persis:

```js
var selectedBaseMatId=null;
function baseMat(){return DATA.materials.filter(function(x){return x.id===selectedBaseMatId})[0]||null}
function basePreview(){
  var m=baseMat(),el=$('basePreview');if(!el)return;
  if($('baseMatInfo'))$('baseMatInfo').textContent=m?(m.name+', kode '+m.code+', stok '+stockText(m)+', '+priceText(m).toLowerCase()+'.'):'Ketik minimal 2 huruf, lalu pilih material.';
  if(!m){el.textContent='';return}
  var sRaw=$('baseStock').value.trim(),pRaw=$('basePrice').value.trim();
  var s=sRaw?parseID(sRaw):null,p=pRaw?parseID(pRaw):null;
  el.textContent='Sebelum: stok '+stockText(m)+', '+priceText(m).toLowerCase()
    +'. Sesudah: stok '+(s===null?stockText(m):(isFinite(s)?num(s)+' '+m.unit:'tidak valid'))
    +', harga '+(p===null?priceText(m).toLowerCase():(isFinite(p)?rp(p):'tidak valid'))+'.';
}
makeCombo('baseMatSearch','baseMatList',function(m){selectedBaseMatId=m.id;basePreview();if($('baseStock'))$('baseStock').focus()});
['baseStock','basePrice'].forEach(function(id){if($(id))$(id).addEventListener('input',basePreview)});
if($('stockBaseForm'))$('stockBaseForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('baseMsg');
  if(!isSparepart()){showMsg('baseMsg','Penetapan stok awal dan harga hanya untuk Admin Sparepart.','err');return}
  var m=baseMat();
  if(!m){showMsg('baseMsg','Pilih material dulu dari hasil pencarian kode/nama.','warn');return}
  var sRaw=$('baseStock').value.trim(),pRaw=$('basePrice').value.trim();
  var s=sRaw?parseID(sRaw):null,p=pRaw?parseID(pRaw):null;
  if(s===null&&p===null){showMsg('baseMsg','Isi stok awal, harga satuan, atau keduanya.','warn');return}
  if(s!==null&&(!isFinite(s)||s<0)){showMsg('baseMsg','Stok awal harus angka tidak negatif.','warn');return}
  if(p!==null&&(!isFinite(p)||p<0)){showMsg('baseMsg','Harga satuan harus angka tidak negatif.','warn');return}
  if(m.unit==='Pcs'&&s!==null&&Math.floor(s)!==s){showMsg('baseMsg','Stok untuk satuan Pcs harus bilangan bulat.','warn');return}
  var reason=$('baseReason').value.trim();
  if(reason.length<10){showMsg('baseMsg','Alasan dan sumber penetapan wajib diisi, minimal 10 karakter.','warn');$('baseReason').focus();return}
  if(!window.confirm('Tetapkan '+m.name+'?\nStok: '+stockText(m)+' menjadi '+(s===null?stockText(m):num(s)+' '+m.unit)
    +'\nHarga: '+priceText(m)+' menjadi '+(p===null?priceText(m):rp(p))+'\nAlasan: '+reason))return;
  try{await busy('stockbase',$('stockBaseBtn'),'Menyimpan…',async function(){
      await api('/api/sparepart/materials/'+m.id+'/baseline','PUT',{stock:s,price:p,reason:reason});
      showMsg('baseMsg','Penetapan '+m.name+' tersimpan dan tercatat.','ok');
      $('baseStock').value='';$('basePrice').value='';$('baseReason').value=''});
    await loadAll();basePreview();
  }catch(e){showMsg('baseMsg',featureMissing(e,'Penetapan stok awal dan harga'),'err')}});
```

Barang masuk + penyesuaian menyelaraskan penanda:
- `siMatInfo` (3636): ganti `stok '+num(m.stock)…harga '+rp(m.last_price)`
  menjadi `stok '+stockText(m)+', '+priceText(m).toLowerCase()`.
- `siPreview` (3644–3645): bila harga kosong dan harga belum ditetapkan,
  teks `Stok menjadi X, nilai masuk belum bisa dihitung karena harga belum
  ditetapkan.`; bila stok belum ditetapkan, `Stok tercatat menjadi X sesudah
  barang masuk ini (stok sebelumnya belum ditetapkan).` Jangan tampil Rp0.
- Submit barang masuk (3666–3669): bila stok/harga belum ditetapkan dan
  `siNote` <5 karakter → tolak sebaris "Catatan wajib diisi karena stok/harga
  material ini belum ditetapkan." Confirm menyebut keadaan belum ditetapkan.
- `adjMatInfo` (3777): `stok sekarang '+stockText(m)`. Confirm penyesuaian
  (3790) dari `stockText(m)`. Penyesuaian menetapkan `stock_known=true`
  di server (§4.6) karena hasil opname adalah fakta, termasuk 0.

#### 4.1.4 Tile, KPI, peringatan, nilai stok

Ganti `renderStockSummary` (3808–3812), `renderMonitoringSpare`
(3813–3826), tile sparepart laporan (3853–3857), KPI stok (2541, 2549–2551),
peringatan stok (2500–2502), tile Nilai stok overview (2663):

```js
function renderStockSummary(){
  var st=stockStats2();
  sumTiles($('stockSum'),[['Material',num(st.total),'Gudang 4000'],
    ['Stok habis',num(st.empty+st.deficit),st.deficit?('termasuk '+num(st.deficit)+' defisit'):'terverifikasi kosong'],
    ['Belum ditetapkan',num(st.unknown),'stok belum ditetapkan'],
    ['Nilai stok diketahui',rp(st.value),valueSub(st)]]);
}
function renderMonitoringSpare(){
  var st=stockStats2();
  sumTiles($('monSpareSum'),[['Material',num(st.total),'Gudang 4000'],
    ['Stok habis',num(st.empty+st.deficit),st.deficit?('termasuk '+num(st.deficit)+' defisit'):'terverifikasi kosong'],
    ['Stok menipis',num(st.low),'tersedia 5 atau kurang'],
    ['Belum ditetapkan',num(st.unknown),'perlu penetapan Admin Sparepart']]);
  var rows=DATA.materials.filter(function(m){var s=stockState(m);return s.key!=='ok'}).slice(0,12);
  var el=$('monSpareList');if(!el)return;
  el.innerHTML=rows.length?rows.map(function(m){var s=stockState(m);
    return'<div class="row stockrow"><div class="main"><strong>'+esc(m.name)+'</strong><div class="meta">'+esc(m.code)+'</div></div>'
      +'<div class="rowside"><div class="amt">'+esc(stockText(m))+'</div>'
      +(s.label?'<span class="pill '+s.cls+'">'+esc(s.label)+'</span>':'')+'</div></div>'}).join('')
    :'<p class="empty">Tidak ada stok kosong, menipis, defisit, atau belum ditetapkan.</p>';
}
```

Subjudul kartu monitoring (1659) ganti "Kosong, menipis, defisit, dan belum
ditetapkan, Gudang 4000". Tile laporan sparepart: `['Belum ditetapkan',
num(stockStats2().unknown),'stok belum ditetapkan']` menggantikan Stok kosong,
dan `['Nilai stok diketahui',rp(stockStats2().value),valueSub(stockStats2())]`
— integrator menghitung `var st2=stockStats2()` sekali, bukan tiga kali.
Overview: `['Nilai stok diketahui',rp(stockStats2().value),
valueSub(stockStats2())]` (abaikan `o.stock_value` lama; backend §4.6
menyelaraskan overview agar konsumen API lain tidak beda angka).
KPI: `var stK=stockStats2(); habis=stK.empty+stK.deficit`, sub
`stK.unknown?(stK.unknown+' belum ditetapkan'):('dari '+num(stK.total))`,
aria menyebut keduanya. Peringatan: material habis/defisit tetap per item;
belum ditetapkan satu item agregat hanya untuk Admin Sparepart/Administrator:

```js
  DATA.materials.filter(function(m){var s=stockState(m);return !m.inactive&&(s.key==='empty'||s.key==='deficit')}).forEach(function(m){
    var s=stockState(m);
    out.push({kind:'stok',icon:'package',cls:'cat-stok',title:(s.key==='deficit'?'Stok defisit: ':'Stok habis: ')+m.name,
      meta:m.code+', perlu barang masuk atau penyesuaian dari Admin Sparepart',go:'sparepart'})});
  var belumStok=DATA.materials.filter(function(m){return !m.inactive&&!stockKnown(m)}).length;
  if(belumStok&&(isSparepart()||isAdmin()))out.push({kind:'stok_belum',icon:'package',cls:'cat-warn',
    title:belumStok+' material stoknya belum ditetapkan',
    meta:'Tetapkan stok awal dan harga di Input Stok, dengan alasan',go:'sparepart-input'});
```

Peringatan agregat ini mengubah hitungan lonceng; backend notifikasi wajib
menghitung item yang sama persis (§4.6) agar angka lonceng = jumlah item.

### 4.2 M2 — Perbandingan setara, hari kosong jujur, grafik + tabel konsisten

#### 4.2.1 Basis periode kotak utility

Ganti `periodDates` (2435–2441). Bulan memakai jendela setara §3 D4;
minggu 7 vs 7 hari; label selalu rentang tanggal:

```js
function periodDates(kind){
  var td=today();
  if(kind==='today')return{from:td,to:td,prevFrom:shiftDay(td,-1),prevTo:shiftDay(td,-1),
    label:'kemarin ('+tglShort(shiftDay(td,-1))+')',days:1};
  if(kind==='week'){var from=shiftDay(td,-6),pf=shiftDay(td,-13),pt=shiftDay(td,-7);
    return{from:from,to:td,prevFrom:pf,prevTo:pt,days:7,
      label:rangeLabel(from,td)+' vs '+rangeLabel(pf,pt)}}
  var b=equalMonthBasis();
  return{from:b.curFrom,to:b.curTo,prevFrom:b.prevFrom,prevTo:b.prevTo,label:b.label,days:b.days};
}
```

Konsekuensi yang disengaja: kotak utility mode Bulan menampilkan pemakaian
jendela setara (1–13 Des), bukan bulan berjalan penuh bila tanggal capped
(31 Mar → 1–28 Mar). Judul periode di UI wajib menyebut itu. Periksa markup
`#utilPeriod` dan tambah elemen keterangan `#utilPeriodNote` di bawahnya;
`renderUtilBoxes` mengisinya: mode bulan `Perbandingan setara: `+pd.label,
mode minggu sama, mode hari ini kosong. `trendHtml`/`trendAria` menerima
label rentang itu apa adanya (tidak ada lagi "bulan lalu" telanjang);
`showLabel` di kotak utility tetap false karena keterangan periode sudah
tampil sekali di kartu, tetapi aria-label kotak wajib memuat `pd.label`
(tambah `', '+pd.label` pada aria di 2642). Cakupan hari per grup: hitung
hari tercatat grup di kedua jendela dan tambahkan ke aria, contoh
"tercatat 13/13 vs 11/13 hari". Helper kecil di renderUtilBoxes:

```js
  function groupDays(ids,from,to){var seen={};DATA.utility.forEach(function(r){
    if(ids.indexOf(r.meter_id)>-1&&r.date>=from&&r.date<=to)seen[r.date]=1});return Object.keys(seen).length}
```

#### 4.2.2 Grafik batang: judul/alt/caption satu rentang, hari kosong bukan Rp0

Ganti `barChart(days,totals)` (2344–2369) menjadi `barChart(days,opts)`
dengan `opts.title` wajib dari pemanggil dan nilai hari dari `dayUtility`.
Pemanggil overview (2672–2680) dan judul kartu (1840, beri id `ovChartTitle`):

```js
function barChart(days,title){
  var vals=days.map(function(k){return dayUtility(k)});
  var present=vals.filter(function(v){return v.cost!=null});
  var empty=vals.length-present.length;
  var max=present.length?Math.max.apply(null,present.map(function(v){return v.cost})):0;
  var avg=present.length?present.reduce(function(a,v){return a+v.cost},0)/present.length:0;
  var hi=present.slice().sort(function(a,b){return b.cost-a.cost})[0]||null;
  var W=560,H=190,base=150,top=26,left=64,right=28,n=days.length,slot=(W-left-right)/n,bw=Math.min(36,slot*0.55);
  function Y(v){return base-(max?(v/max)*(base-top):0)}
  var aria=title+(hi?(', tertinggi '+tgl(hi.date)+' '+rp(hi.cost)+', rata-rata hari tercatat '+rp(avg)):', belum ada data biaya')
    +(empty?(', '+empty+' hari belum ada data'):'');
  var s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="'+esc(aria)+'">';
  [0,0.5,1].forEach(function(f){
    var v=max*f,y=Y(v);
    s+='<line class="gridline" x1="'+left+'" y1="'+y.toFixed(1)+'" x2="'+(W-right)+'" y2="'+y.toFixed(1)+'" stroke-dasharray="3 4"/>';
    s+='<text x="'+(left-8)+'" y="'+(y+4).toFixed(1)+'" text-anchor="end" font-size="12" fill="'+C.muted+'">'+rpShort(v)+'</text>';
  });
  if(avg>0){var avgY=Y(avg);
    s+='<line x1="'+left+'" y1="'+avgY.toFixed(1)+'" x2="'+(W-right)+'" y2="'+avgY.toFixed(1)+'" stroke="'+C.gold+'" stroke-width="1.65" stroke-dasharray="6 4"/>';
    s+='<text x="'+(W-right-4)+'" y="'+Math.max(12,avgY-6).toFixed(1)+'" text-anchor="end" font-size="12" font-weight="700" fill="'+C.goldInk+'">Rata-rata '+rpShort(avg)+'</text>';}
  days.forEach(function(k,i){
    var v=vals[i],x=(left+i*slot+(slot-bw)/2).toFixed(1),isToday=k===today();
    if(v.cost==null){
      s+='<rect data-tip="'+esc(tgl(k)+': belum ada data')+'" x="'+x+'" y="'+(base-10)+'" width="'+bw.toFixed(1)+'" height="10" rx="3" fill="none" stroke="'+C.muted+'" stroke-dasharray="3 3"><title>'+tgl(k)+': belum ada data</title></rect>';
    }else{
      var h=Math.max(2,(max?(v.cost/max)*(base-top):2)),y=(base-h).toFixed(1);
      s+='<rect data-tip="'+esc(tgl(k)+': '+rp(v.cost)+(v.meters<DATA.meters.length?(', baru '+v.meters+' dari '+DATA.meters.length+' meter'):''))+'" x="'+x+'" y="'+y+'" width="'+bw.toFixed(1)+'" height="'+h.toFixed(1)+'" rx="7" fill="'+(isToday?C.gold:C.primary)+'"><title>'+tgl(k)+': '+rp(v.cost)+'</title></rect>';
      if(v.cost>0&&(isToday||(hi&&k===hi.date)))s+='<text x="'+(left+i*slot+slot/2).toFixed(1)+'" y="'+Math.max(14,base-h-7).toFixed(1)+'" text-anchor="middle" font-size="13" font-weight="800" fill="'+C.ink+'">'+rpShort(v.cost)+'</text>';
    }
    var labelIdx=[0,Math.round((n-1)/4),Math.round((n-1)/2),Math.round(3*(n-1)/4),n-1];
    if(labelIdx.indexOf(i)>-1)s+='<text x="'+(left+i*slot+slot/2).toFixed(1)+'" y="'+(base+20)+'" text-anchor="middle" font-size="12" font-weight="'+(isToday?'800':'500')+'" fill="'+(isToday?C.primary:C.muted)+'">'+tglShort(k)+'</text>';
  });
  s+='<line x1="'+left+'" y1="'+base+'" x2="'+(W-right)+'" y2="'+base+'" stroke="'+C.line+'" stroke-width="1"/></svg>';
  var caption='Emas adalah hari ini. Rata-rata dari '+present.length+' hari tercatat'
    +(empty?(', '+empty+' hari belum ada data (batang bergaris putus-putus, bukan Rp0)'):'')+'.';
  return{svg:s,caption:caption,present:present.length,empty:empty};
}
```

Pemanggil overview ganti 2672–2680 (tidak lagi memakai `o.days30` yang
mengisi hari kosong 0; dihitung dari DATA.utility yang sama dengan tabel):

```js
  var days14=[];for(var i14=13;i14>=0;i14--)days14.push(shiftDay(today(),-i14));
  var chartTitle='Biaya utility 14 hari terakhir ('+rangeLabel(days14[0],days14[13])+')';
  if($('ovChartTitle'))$('ovChartTitle').textContent=chartTitle;
  var ch14=barChart(days14,chartTitle);
  if(ch14.present>=2){$('ovChart').innerHTML=ch14.svg;$('ovCaption').textContent=ch14.caption}
  else{$('ovChart').innerHTML='<p class="empty">Data biaya belum cukup untuk grafik: baru '+ch14.present+' hari tercatat dari 14 hari.</p>';$('ovCaption').textContent=''}
```

Sumbu Y mulai 0 (existing dipertahankan), skala sama untuk semua batang,
label sumbu satuan Rp ringkas; itu aturan chart-designer §5.

#### 4.2.3 Grafik tren meter: garis putus di hari kosong

Di `trendChart` (2370–2408): pertahankan skala/label existing, ganti
pembentukan `pts`/`line`/`area` (2375, 2384–2385, 2395–2396) dan aria
(2386). Titik per hari eksplisit null, segmen hanya hari berurutan:

```js
  var byDay=days.map(function(dt){var r=DATA.utility.filter(function(x){return x.meter_id===mid&&x.date===dt})[0];
    return r?{date:dt,usage:(mid===GAS_ID?gasKgOf(r):usageDisp(m,r))}:null});
  var pts=byDay.filter(Boolean);
  var kosong=days.length-pts.length;
  if(pts.length<2)return'<p class="empty">Data belum cukup untuk tren: baru '+pts.length+' hari tercatat dari 7 hari.</p>';
```

```js
  var segments=[],curSeg=[];
  byDay.forEach(function(p){if(p)curSeg.push(p);else{if(curSeg.length)segments.push(curSeg);curSeg=[]}});
  if(curSeg.length)segments.push(curSeg);
  function segPath(seg){return seg.map(function(p,i){return(i===0?'M':'L')+X(p.date).toFixed(1)+' '+Y(p.usage).toFixed(1)}).join(' ')}
```

Render: area hanya segmen ≥2 titik, garis per segmen, titik tunggal tetap
titik. Aria: `'Tren pemakaian '+label+' 7 hari terakhir ('+rangeLabel(days[0],days[6])+'), tertinggi …, rata-rata hari tercatat …'+(kosong?', '+kosong+' hari belum ada data, garis terputus':'')`.
Judul kartu `trendTitle` (2736) menjadi
`'Tren 7 hari, '+label+' ('+rangeLabel(shiftDay(today(),-6),today())+')'`
dan tambah caption `#trendCaption` di bawah `#trendBox` (1652):
`Rata-rata dari X hari tercatat` + hari kosong bila ada. `trendChart`
mengembalikan `{svg,caption}` seperti barChart; pemanggil menyesuaikan.
Tooltip titik existing dipertahankan; hari kosong tidak punya titik/tooltip
palsu, label tanggalnya tetap tampil muted.

Sparkline `renderCost` (2578–2591): nilai hari dari `dayUtility(dt).cost`
(null = kosong), segmen polyline terputus, titik untuk hari tunggal,
aria `'Tren pengeluaran sparepart 7 hari terakhir ('+range+'), total hari
tercatat '+rp(total)+(kosong?', '+kosong+' hari belum ada data':'')`.
Teks kosong hanya bila 0 hari tercatat: "Belum ada pengeluaran tercatat
7 hari terakhir". Label kecil tetap "7 hari terakhir" + rentang di aria
dan title. Perhatian: sparkline existing berbasis Good Issue disetujui,
bukan utility — jangan campur basis; labelnya wajib "Pengeluaran sparepart
7 hari terakhir" agar tidak tertukar grafik biaya utility.

#### 4.2.4 Overview: delta setara, tabel header = sel, rasio satu basis

Ganti fungsi `delta` + tiles (2656–2667) dan tabel meter (2668–2671).
Nilai utama bulan berjalan dihitung UI agar satu sumber dengan delta:

```js
  var basis=equalMonthBasis(),td=today(),mStart=td.slice(0,8)+'01';
  var utilMTD=utilityCostRange(mStart,td),utilCur=utilityCostRange(basis.curFrom,basis.curTo),utilPrev=utilityCostRange(basis.prevFrom,basis.prevTo);
  var spMTD=approvedRange(mStart,td),spCur=approvedRange(basis.curFrom,basis.curTo),spPrev=approvedRange(basis.prevFrom,basis.prevTo);
  var ratio=ratio1000Range(mStart,td);
  var stOv=stockStats2();
  var tiles=[
    ['Biaya utility hari ini',dayUtility(td).cost==null?'Belum ada data':rp(dayUtility(td).cost),o.meters_today+' dari '+o.meters_total+' meter terisi'],
    ['Biaya utility bulan ini',rp(utilMTD.cost),deltaBasisText(utilCur.cost,utilPrev.cost,basis,utilCur.days,utilPrev.days)],
    ['POC bulan ini',num(o.poc_month)+' pcs','Hari ini '+(o.poc_today?num(o.poc_today)+' pcs':'belum diisi')],
    ['Biaya per 1.000 pcs',ratio.value==null?'—':rp(ratio.value),ratio.days+' hari lengkap, '+rangeLabel(mStart,td)],
    ['Sparepart disetujui',rp(spMTD.amount),deltaBasisText(spCur.amount,spPrev.amount,basis,spCur.days,spPrev.days)],
    ['Nilai stok diketahui',rp(stOv.value),valueSub(stOv)],
    ['Kalibrasi bulan ini',num(o.calibration_month||0)+' alat','jadwal tercatat'],
    ['Status input',o.meters_today+'/'+o.meters_total+' meter',o.poc_today?'POC terisi':'POC belum diisi']];
```

Catatan: `utilMTD.cost` mengecualikan hari berbiaya null; bila
`utilMTD.unknown>0` sub tile wajib ditambah `', '+unknown+' hari biaya belum
bisa dihitung'` dan delta disembunyikan (teks itu menggantikan delta).
Integrator menerapkan cabang itu, bukan menampilkan persen dari biaya parsial.

Tabel meter: 4 header, 4 sel, label UI, basis di header + caption:

```js
  var meterRowsHtml=DATA.meters.map(function(m){
    function sumRange(from,to){var usage=0,cost=0,days=0,seen={};
      DATA.utility.forEach(function(r){if(r.meter_id!==m.id||r.date<from||r.date>to)return;
        usage+=m.id===GAS_ID?(gasKgOf(r)||0):usageDisp(m,r);
        if(r.cost!=null)cost+=Number(r.cost)||0;seen[r.date]=1});
      days=Object.keys(seen).length;return{usage:usage,cost:cost,days:days}}
    var cur=sumRange(basis.curFrom,basis.curTo),prev=sumRange(basis.prevFrom,basis.prevTo);
    return'<tr><td>'+esc(meterLabel(m.id,m.name))+'</td>'
      +'<td class="n">'+(cur.days?num(cur.usage)+' '+esc(unitLabel(m.unit)):'Belum ada data')+'</td>'
      +'<td class="n">'+(cur.days?rp(cur.cost):'—')+'</td>'
      +'<td class="n">'+(prev.days?rp(prev.cost):'Belum ada data')+'</td></tr>'});
  $('ovMeters').innerHTML='<div class="repwrap" tabindex="0" aria-label="Tabel biaya per meter, dapat digeser mendatar"><table class="rep"><thead><tr>'
    +'<th>Meter</th><th class="n">Pemakaian '+esc(rangeLabel(basis.curFrom,basis.curTo))+'</th>'
    +'<th class="n">Biaya '+esc(rangeLabel(basis.curFrom,basis.curTo))+'</th>'
    +'<th class="n">Biaya '+esc(rangeLabel(basis.prevFrom,basis.prevTo))+'</th></tr></thead><tbody>'
    +meterRowsHtml.join('')+'</tbody></table></div>'
    +'<p class="caption">Perbandingan setara '+esc(basis.label)+'. Hari tanpa catatan tidak dihitung Rp0.</p>';
```

Di 390px tabel 4 kolom angka boleh geser mendatar di dalam `.repwrap`
(existing overflow-x auto 1230) asal halaman tidak overflow; `tabindex=0`
agar bisa digeser keyboard. Header panjang membungkus, bukan memotong:
tambah CSS `table.rep th{white-space:normal}` pada blok Fase 2 §4.0.

#### 4.2.5 Laporan 7 hari + POC 14 hari + ringkasan POC

Ganti `renderReport7` (2756–2775): semua 7 hari tampil, judul rentang,
total menyebut cakupan, kolom keterangan meter tercatat:

```js
function renderReport7(){
  var days=last7Dates();
  REPORT7=days.map(function(dt){
    var du=dayUtility(dt);
    var poc=DATA.poc.filter(function(x){return x.date===dt})[0];
    return{date:dt,cost:du.cost,meters:du.meters,pcs:poc?poc.pcs:null};
  });
  var recorded=REPORT7.filter(function(r){return r.cost!=null});
  var totCost=recorded.reduce(function(a,r){return a+r.cost},0);
  var totPcs=REPORT7.reduce(function(a,r){return a+(r.pcs||0)},0);
  var pocDays=REPORT7.filter(function(r){return r.pcs!=null}).length;
  var totIssue=pendingList().reduce(function(a,x){return a+x.amount},0);
  $('repTitle').textContent='Biaya per hari, 7 hari terakhir ('+rangeLabel(days[0],days[6])+')';
  $('reportSummary').innerHTML='<dl class="kv"><dt>Total biaya utility, '+recorded.length+' dari 7 hari tercatat</dt><dd>'+rp(totCost)+'</dd>'
    +'<dt>Total POC, '+pocDays+' dari 7 hari tercatat</dt><dd>'+num(totPcs)+' pcs</dd>'
    +'<dt>Good Issue menunggu</dt><dd>'+(totIssue?rp(totIssue):'Tidak ada')+'</dd></dl>';
  $('reportTable').innerHTML='<div class="repwrap" tabindex="0" aria-label="Tabel biaya per hari, dapat digeser mendatar"><table class="rep"><thead><tr>'
    +'<th>Tanggal</th><th class="n">Biaya utility</th><th class="n">POC, pcs</th><th>Keterangan</th></tr></thead><tbody>'
    +REPORT7.map(function(r){return'<tr><td>'+tglShort(r.date)+'</td>'
      +'<td class="n">'+(r.cost==null?'Belum ada data':rp(r.cost))+'</td>'
      +'<td class="n">'+(r.pcs==null?'—':num(r.pcs))+'</td>'
      +'<td>'+(r.meters?r.meters+' dari '+DATA.meters.length+' meter':'Belum ada data')+'</td></tr>'}).join('')
    +'<tr class="total"><td>Total hari tercatat</td><td class="n">'+rp(totCost)+'</td><td class="n">'+num(totPcs)+'</td><td>'+recorded.length+' dari 7 hari</td></tr>'
    +'</tbody></table></div>';
}
```

Judul kartu ringkasan (1855–1856) ganti sub "Tujuh hari terakhir." menjadi
id `reportSummarySub` diisi rentang yang sama. Header tabel = 4, sel = 4,
termasuk baris total.

Tabel POC di `renderRepSections` (3838–3851): semua 14 hari, ambang
`DATA.meters.length`, biaya null jujur, caption basis:

```js
    var rows=days.map(function(dt){
      var poc=DATA.poc.filter(function(x){return x.date===dt})[0];
      var du=dayUtility(dt);
      var ratio=poc&&poc.pcs>0&&du.cost!=null&&DATA.meters.length&&du.meters>=DATA.meters.length?du.cost/(poc.pcs/1000):null;
      return{date:dt,pcs:poc?poc.pcs:null,cost:du.cost,meters:du.meters,ratio:ratio};
    });
    pocEl.innerHTML='<div class="repwrap" tabindex="0" aria-label="Tabel hasil produksi 14 hari, dapat digeser mendatar"><table class="rep"><thead><tr><th>Tanggal</th><th class="n">POC, pcs</th><th class="n">Biaya utility</th><th class="n">Rp/1.000 pcs</th></tr></thead><tbody>'
      +rows.map(function(r){return'<tr><td>'+tglShort(r.date)+'</td><td class="n">'+(r.pcs==null?'—':num(r.pcs))+'</td>'
        +'<td class="n">'+(r.cost==null?'Belum ada data':rp(r.cost))+'</td>'
        +'<td class="n">'+(r.ratio==null?'—':rp(r.ratio))+'</td></tr>'}).join('')
      +'</tbody></table></div><p class="caption">Rasio hanya dari hari lengkap: semua '+DATA.meters.length+' meter dan POC tercatat pada hari yang sama. Hari kosong ditandai, bukan Rp0.</p>';
```

Judul kartu POC (1882) tambah rentang dinamis id `repPocTitle`:
`Hasil produksi 14 hari terakhir (30 Nov–13 Des 2026)`.

Ringkasan POC `renderPocSummary` (2742–2754): rasio hari ini hanya hari
lengkap (D6):

```js
  var duT=dayUtility(td);
  var per=pT.pcs>0&&duT.cost!=null&&DATA.meters.length&&duT.meters>=DATA.meters.length?duT.cost/(pT.pcs/1000):null;
  var perText=per==null?('— (baru '+duT.meters+' dari '+DATA.meters.length+' meter tercatat hari ini)'):rp(per);
```

dan baris `<dt>Biaya per 1.000 pcs, hari lengkap</dt><dd>'+perText+'</dd>`.
Hapus `costT` lama (2746) yang menjumlah meter sebagian.

Kartu Biaya Sparepart Beranda: label bulan (2571) tambah basis
`'1–'+tgl(td)` di sub "bulan ini" (2599): ganti `bulan ini` menjadi
`rangeLabel(td.slice(0,8)+'01',td)`. Anggaran di §4.4.3.

### 4.3 M6 — Import pratinjau→konfirmasi, template nama meter, audit manusiawi

#### 4.3.1 Alur import tiga langkah

Markup import (1935–1965): ganti sub judul menjadi
"1. Pilih jenis dan berkas. 2. Periksa pratinjau. 3. Konfirmasi import.
Baris duplikat dilewati, tidak ditimpa." Tabel isi template (1947–1955)
ganti baris Utility/Pemakaian tanpa kode angka:

```html
            <tr><td>Utility, angka meter</td><td class="wrap">Tanggal, meter, angka meter, angka sebelumnya. Meter diisi nama: Air PDAM, Listrik WBP, atau Listrik LWBP.</td></tr>
            <tr><td>Pemakaian gas dan solar</td><td class="wrap">Tanggal, meter, pemakaian, satuan. Meter diisi nama: Gas LPG (kg) atau Solar (Liter).</td></tr>
            <tr><td>Material</td><td class="wrap">Kode, nama, satuan, stok, harga terakhir. Stok atau harga boleh dikosongkan bila belum ditetapkan; kosong tidak berarti 0.</td></tr>
```

Tombol import awal nonaktif + label langkah: `id="impBtn"` tambah
`disabled` dan teks awal "Periksa pratinjau dulu". Di bawah `#impPreview`
tambah `<div id="impConfirmNote" class="hint" aria-live="polite"></div>`.

Ganti template + header (3436–3445). Contoh baris adalah contoh format,
pesan unduh existing sudah menyuruh menggantinya; tanggal contoh jangan
dianggap data:

```js
var IMP_TEMPLATES={
  utility:'tanggal;meter;angka_meter;angka_sebelumnya\r\n2026-12-01;Air PDAM;20885,33;20737,33\r\n2026-12-01;Listrik LWBP;12345,6;\r\n',
  poc:'tanggal;hasil_produksi_pcs;berat_per_pcs_kg\r\n2026-12-01;100676;0,45\r\n',
  materials:'kode;nama;satuan;stok;harga_terakhir\r\nCONTOH-001;Nama material contoh (ganti atau hapus baris ini);Pcs;;\r\n',
  'utility-usage':'tanggal;meter;pemakaian;satuan\r\n2026-12-01;Gas LPG;258,69;kg\r\n2026-12-01;Solar;210;Liter\r\n',
  issues:'tanggal;kode;nama;jumlah;satuan;harga;nilai\r\n2026-12-01;CONTOH-001;Contoh;1;Pcs;1000;1000\r\n',
  tools:'kode;nama;lokasi;parameter;merek;rentang;resolusi;status\r\nAUP-14001;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\n',
  calibration:'periode;kode;nama;lokasi;status;tanggal_jatuh_tempo\r\n2026-12;AUP-14049;Timer OHP WB;Produksi;;\r\n'};
var IMP_LABEL={utility:'Utility angka meter',poc:'POC',materials:'Material','utility-usage':'Pemakaian gas dan solar',issues:'Riwayat pemakaian sparepart',tools:'Alat kalibrasi',calibration:'Jadwal kalibrasi'};
```

`IMP_HEADERS` lama dihapus; validasi header jadi tanggung jawab dry-run
server agar CSV/XLSX satu otoritas dan tidak ada dua aturan yang drift.

Ganti state + handler berkas + submit (3451–3506) dengan alur dry-run.
Status server dipetakan satu kali: sukses→Diterima, dilewati→Duplikat,
gagal→Ditolak. Tabel pratinjau dan hasil memakai renderer yang sama;
header dibangun dari array yang sama dengan selnya:

```js
var impPreviewState=null,impFilter='semua';
function impStatusLabel(s){return{sukses:'Diterima',dilewati:'Duplikat',gagal:'Ditolak'}[s]||s}
function impStatusCls(s){return s==='sukses'?'ok':(s==='dilewati'?'wait':'bad')}
function renderImpTable(el,rows,title){
  var shown=rows.filter(function(x){return impFilter==='semua'||x.status===impFilter});
  var head=['Baris','Isi','Status','Keterangan'];
  var body=shown.slice(0,100).map(function(x){
    var cells=[x.row!=null?x.row:'—',x.summary||x.detail||'',impStatusLabel(x.status),x.detail||''];
    return'<tr><td>'+esc(cells[0])+'</td><td class="wrapcell">'+esc(cells[1])+'</td>'
      +'<td><span class="pill '+impStatusCls(x.status)+'">'+esc(cells[2])+'</span></td>'
      +'<td class="wrapcell">'+esc(cells[3])+'</td></tr>'}).join('');
  el.innerHTML='<h2 class="subhead">'+esc(title)+'</h2>'
    +'<div class="impchips" role="group" aria-label="Saring hasil import">'
    +[['semua','Semua'],['sukses','Diterima'],['gagal','Ditolak'],['dilewati','Duplikat']].map(function(f){
      return'<button type="button" data-impfilter="'+f[0]+'" aria-pressed="'+(impFilter===f[0])+'">'+f[1]+'</button>'}).join('')
    +'</div>'
    +(shown.length?'<div class="repwrap" tabindex="0" aria-label="Tabel hasil import, dapat digeser mendatar"><table class="rep"><thead><tr>'
      +head.map(function(h){return'<th>'+esc(h)+'</th>'}).join('')+'</tr></thead><tbody>'+body+'</tbody></table></div>'
      +(shown.length>100?'<p class="caption">Menampilkan 100 baris pertama dari '+shown.length+' baris pada saringan ini. Hitungan ringkasan tetap untuk semua baris.</p>':'')
      :'<p class="empty">Tidak ada baris pada saringan ini.</p>');
  Array.prototype.forEach.call(el.querySelectorAll('[data-impfilter]'),function(b){
    b.addEventListener('click',function(){impFilter=b.getAttribute('data-impfilter');
      renderImpTable(el,rows,title)})});
}
function impReset(){impPreviewState=null;impFilter='semua';$('impPreview').innerHTML='';$('impResult').innerHTML='';
  $('impConfirmNote').textContent='';var b=$('impBtn');b.disabled=true;b.textContent='Periksa pratinjau dulu'}
async function impSend(kind,f,dry){
  var isXlsx=/\.xlsx$/i.test(f.name);
  var r=await fetch('/api/import/'+kind+(dry?'?dry_run=1':''),{method:'POST',
    headers:{'Authorization':'Bearer '+T,'Content-Type':isXlsx?'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet':'text/csv'},
    body:f});
  var j=null;try{j=await r.json()}catch(e){}
  if(r.status===401)sessionExpired();
  if(!r.ok){var er=new Error((j&&j.error)||('Import gagal ('+r.status+')'));er.status=r.status;throw er}
  return j;
}
$('impKind').addEventListener('change',function(){hideMsg('impMsg');impReset();$('impFile').value=''});
$('impFile').addEventListener('change',async function(){
  hideMsg('impMsg');impReset();
  var kind=$('impKind').value,f=$('impFile').files[0];
  if(!f)return;
  if(!/\.(csv|xlsx)$/i.test(f.name)){showMsg('impMsg','Berkas harus CSV (.csv) atau Excel (.xlsx).','warn');return}
  if(f.size>10*1024*1024){showMsg('impMsg','Berkas lebih dari 10 MB. Pecah berkasnya, lalu import bertahap.','warn');return}
  $('impPreview').innerHTML='<p class="empty" role="status">Memeriksa berkas '+esc(f.name)+'…</p>';
  try{
    var j=await impSend(kind,f,true);
    var rows=(j&&j.results)||[];
    impPreviewState={kind:kind,name:f.name,size:f.size,sukses:j.sukses||0,dilewati:j.dilewati||0,gagal:j.gagal||0};
    renderImpTable($('impPreview'),rows,'Pratinjau '+IMP_LABEL[kind]+': '+impPreviewState.sukses+' diterima, '
      +impPreviewState.gagal+' ditolak, '+impPreviewState.dilewati+' duplikat');
    $('impConfirmNote').textContent='Belum ada data yang disimpan. Periksa baris ditolak dan duplikat, lalu konfirmasi untuk menyimpan '+impPreviewState.sukses+' baris diterima.';
    var b=$('impBtn');b.disabled=impPreviewState.sukses===0;
    b.textContent=impPreviewState.sukses?('Konfirmasi import '+impPreviewState.sukses+' baris diterima'):'Tidak ada baris yang bisa diimport';
    if(!impPreviewState.sukses)showMsg('impMsg','Tidak ada baris diterima. Perbaiki berkas sesuai keterangan pratinjau, lalu pilih berkas lagi.','warn');
  }catch(e){
    $('impPreview').innerHTML='';
    showMsg('impMsg',featureMissing(e,'Pratinjau import')+' Berkas tidak diimport.','err');
  }
});
$('importForm').addEventListener('submit',async function(ev){ev.preventDefault();hideMsg('impMsg');
  var kind=$('impKind').value,f=$('impFile').files[0];
  if(!f||!impPreviewState||impPreviewState.kind!==kind||impPreviewState.name!==f.name||impPreviewState.size!==f.size){
    showMsg('impMsg','Pilih berkas dan periksa pratinjaunya dulu. Berkas yang berubah harus diperiksa ulang.','warn');return}
  if(!window.confirm('Import '+impPreviewState.sukses+' baris diterima dari '+f.name+'?\n'
    +impPreviewState.gagal+' baris ditolak dan '+impPreviewState.dilewati+' baris duplikat tidak disimpan.'))return;
  try{await busy('import',$('impBtn'),'Mengimport…',async function(){
    var j=await impSend(kind,f,false);
    var rows=(j&&j.results)||[];
    impFilter='semua';
    renderImpTable($('impResult'),rows,'Hasil import '+IMP_LABEL[kind]+': '+(j.sukses||0)+' diterima, '
      +(j.gagal||0)+' ditolak, '+(j.dilewati||0)+' duplikat');
    var beda=(j.sukses||0)!==impPreviewState.sukses||(j.gagal||0)!==impPreviewState.gagal||(j.dilewati||0)!==impPreviewState.dilewati;
    showMsg('impMsg','Import '+IMP_LABEL[kind]+' selesai.'+(beda?' Hasil server berbeda dari pratinjau karena data berubah di antara keduanya; hasil server yang berlaku.':' Periksa hasil per baris di bawah.'),'ok');
    impPreviewState=null;$('impBtn').disabled=true;$('impBtn').textContent='Periksa pratinjau dulu';
    $('impConfirmNote').textContent='';
  });await loadAll();
  }catch(e){showMsg('impMsg',featureMissing(e,'Import data'),'err')}});
```

`busy` existing menonaktifkan tombol selama proses (2079–2083); sesudah
selesai tombol tetap nonaktif karena state dibersihkan — integrator
memastikan `busy` tidak menghidupkan ulang tombol yang sengaja dinonaktifkan
(periksa implementasinya; bila ia restore disabled lama, set ulang sesudah
`await busy` seperti di atas sudah dilakukan di dalam callback, tambahkan
sekali lagi sesudahnya bila perlu).

Import NIK di layar Pengguna bukan cakupan M6; jangan diubah di Fase 2
selain tidak boleh regresi.

#### 4.3.2 Audit label manusiawi + sebelum→sesudah

Ganti `auditLabel`/`auditEntity`/`renderAudit` (3395–3426). Peta menutup
action nyata backend (grep `audit(`): buat_reading, koreksi_reading,
buat_poc, koreksi_poc, buat_issue, setujui_good_issue, tolak_good_issue,
stock_in, penyesuaian_stok, penetapan_stok_awal (baru §4.6),
setujui_stok_kurang (baru), import_*, set_initial_meter,
set_tarif_meter/set_batas_meter/set_anggaran (baru M7), buat_user,
user_disable/enable/reset-password, import_user, ganti_kata_sandi,
buat_administrator_awal, migrasi_v1_hapus_demo, restore_backup,
recalc_anomaly, ors_queue_*.

```js
function auditLabel(a){
  var map={ganti_kata_sandi:'Kata sandi diganti',buat_user:'Pengguna dibuat',
    buat_reading:'Pembacaan utility dicatat',koreksi_reading:'Pembacaan utility dikoreksi',
    buat_poc:'POC dicatat',koreksi_poc:'POC dikoreksi',
    buat_issue:'Permintaan pemakaian dibuat',setujui_good_issue:'Pemakaian disetujui',
    tolak_good_issue:'Pemakaian ditolak',setujui_stok_kurang:'Pemakaian disetujui walau stok kurang',
    stock_in:'Barang masuk dicatat',barang_masuk:'Barang masuk dicatat',
    penyesuaian_stok:'Stok disesuaikan',penetapan_stok_awal:'Stok awal dan harga ditetapkan',
    reset_kata_sandi:'Kata sandi direset',nonaktifkan_user:'Pengguna dinonaktifkan',
    aktifkan_user:'Pengguna diaktifkan',set_initial_meter:'Angka awal meter diatur',
    atur_angka_awal:'Angka awal meter diatur',set_tarif_meter:'Tarif meter diatur',
    set_batas_meter:'Batas harian meter diatur',set_anggaran_meter:'Anggaran meter diatur',
    set_anggaran_sparepart:'Anggaran sparepart diatur',
    buat_administrator_awal:'Administrator awal dibuat',import_user:'Pengguna diimport',
    migrasi_v1_hapus_demo:'Data contoh lama dibersihkan',restore_backup:'Data dipulihkan dari cadangan',
    recalc_anomaly:'Pemeriksaan anomali dihitung ulang',login:'Pengguna masuk',store:'Data awal disiapkan'};
  if(map[a])return map[a];
  if(String(a).indexOf('import_')===0){
    var kind=String(a).slice(7);
    return 'Data diimport: '+(IMP_LABEL[kind]||kind.replace(/_/g,' '));
  }
  if(String(a).indexOf('user_')===0){
    var act=String(a).slice(5);
    return{disable:'Pengguna dinonaktifkan',enable:'Pengguna diaktifkan',
      'reset-password':'Kata sandi pengguna direset'}[act]||'Pengguna diubah';
  }
  if(String(a).indexOf('ors_queue_')===0)return 'Antrean sinkronisasi diperbarui';
  return 'Perubahan data';
}
function auditEntity(e){
  var s=String(e||''),m=s.match(/^(user|reading|poc|issue|material|meter|import):(.+)$/);
  if(!m)return s==='store'?'Seluruh data':'';
  if(m[1]==='user'){var u=(DATA.users||[]).filter(function(x){return x.username===m[2]})[0];
    return 'Pengguna '+(u?(u.name||m[2]):m[2])}
  if(m[1]==='meter'){var mt=DATA.meters.filter(function(x){return String(x.id)===m[2]})[0];
    return mt?meterLabel(mt.id,mt.name):'Meter'}
  if(m[1]==='material'){
    var mat=DATA.materials.filter(function(x){return String(x.id)===m[2]||x.code===m[2]})[0];
    return mat?('Material '+mat.name+' ('+mat.code+')'):'Material '+m[2]}
  if(m[1]==='import')return IMP_LABEL[m[2]]||'Import data';
  return{reading:'Pembacaan utility',poc:'POC',issue:'Pemakaian sparepart'}[m[1]]||'';
}
var AUDIT_FIELDS={stock:'Stok',stok:'Stok',stok_sebelum:'Stok sebelum',stok_sesudah:'Stok sesudah',
  last_price:'Harga satuan',price:'Harga satuan',harga:'Harga satuan',amount:'Nilai',qty:'Jumlah',
  value:'Angka meter',usage:'Pemakaian',pcs:'Hasil produksi (pcs)',weight:'Berat per pcs (kg)',
  tariff:'Tarif',daily_limit:'Batas harian',monthly_budget:'Anggaran bulanan',budget:'Anggaran',
  initial:'Angka awal',status:'Status',role:'Peran',active:'Aktif',name:'Nama',code:'Kode',
  unit:'Satuan',date:'Tanggal',reason:'Alasan',sukses:'Diterima',dilewati:'Duplikat',gagal:'Ditolak',
  stock_known:'Stok ditetapkan',price_known:'Harga ditetapkan',suspect:'Perlu dicek'};
function auditVal(key,v){
  if(v===null||v===undefined||v==='')return 'belum ditetapkan';
  if(typeof v==='boolean')return v?'ya':'tidak';
  if(key==='role')return roleName(v);
  if(key==='status')return{OK:'Normal',BASELINE:'Angka awal',SUSPECT:'Perlu dicek',PENDING:'Menunggu',APPROVED:'Disetujui',REJECTED:'Ditolak',RESET:'Meter diganti'}[v]||String(v);
  if(['last_price','price','harga','amount','tariff','monthly_budget','budget'].indexOf(key)>-1&&isFinite(v))return rp(v);
  if(key==='date'&&validDateStr(String(v)))return tgl(String(v));
  if(typeof v==='number')return num(v);
  return String(v);
}
function auditDiffLines(x){
  var before=(x.before&&typeof x.before==='object')?x.before:null;
  var after=(x.after&&typeof x.after==='object')?x.after:null;
  if(!before&&!after){
    if(x.before!=null||x.after!=null)return['Nilai: '+auditVal('value',x.before)+' → '+auditVal('value',x.after)];
    return[];
  }
  var keys={};[before,after].forEach(function(o){if(o)Object.keys(o).forEach(function(k){keys[k]=1})});
  var lines=[];
  Object.keys(keys).forEach(function(k){
    if(!(k in AUDIT_FIELDS))return;
    if(/pass|hash|token|secret/i.test(k))return;
    var bv=before?before[k]:undefined,av=after?after[k]:undefined;
    if(JSON.stringify(bv)===JSON.stringify(av))return;
    lines.push(AUDIT_FIELDS[k]+': '+(before?auditVal(k,bv):'baru')+' → '+auditVal(k,av));
  });
  return lines;
}
function renderAudit(){
  var q=($('auditSearch').value||'').toLowerCase();
  var list=(DATA.audit||[]).map(function(x){
    var diff=auditDiffLines(x);
    var text=[auditLabel(x.action),auditEntity(x.entity),x.reason||'',x.actor||''].concat(diff).join(' ');
    return{x:x,diff:diff,text:text};
  }).filter(function(r){return !q||r.text.toLowerCase().indexOf(q)>-1});
  $('auditList').innerHTML=list.length?list.slice(0,25).map(function(r){
    var x=r.x,reason=String(x.reason||'');
    if(/mock|demo|keadaan awal/i.test(reason))reason='';
    var actor=x.actor||'—';
    var au=(DATA.users||[]).filter(function(u){return u.username===actor})[0];
    if(au)actor=au.name||actor;
    var shown=r.diff.slice(0,4);
    return'<div class="row"><div class="main"><strong>'+esc(auditLabel(x.action))+'</strong>'
      +'<div class="meta">'+esc([auditEntity(x.entity),reason].filter(Boolean).join(', '))+'</div>'
      +(shown.length?'<ul class="auditdiff">'+shown.map(function(l){return'<li>'+esc(l)+'</li>'}).join('')
        +(r.diff.length>4?'<li>dan '+(r.diff.length-4)+' perubahan lain</li>':'')+'</ul>':'')
      +'<div class="meta">Oleh '+esc(actor)+'</div></div>'
      +'<div class="rowside"><div class="meta">'+esc(auditWhen(x))+'</div></div></div>'}).join('')
    :'<p class="empty">'+(q?'Tidak ada catatan cocok dengan "'+esc($('auditSearch').value.trim())+'".':'Belum ada catatan perubahan.')+'</p>';
}
```

`auditWhen` existing (3391–3393) sudah WITA; pertahankan. Before/after
berupa angka (set_initial_meter lama: before angka, after angka/null)
tertangani cabang non-objek. Material pada stock_in: before objek material,
after objek StockIn — diff whitelist menampilkan stok/harga/jumlah yang
berubah, bukan seluruh JSON.

### 4.4 M7 — Pengaturan anggaran + tarif semua meter, angka awal flow meter

#### 4.4.1 Markup Pengaturan: tiga kartu

Ganti isi section pengaturan (1967–1984). Layar ini khusus Administrator
(ADMIN_SCREENS 2160, go() 2263); form di bawah mewarisi gerbang itu.
Angka awal existing dipertahankan, dipindah jadi kartu ketiga:

```html
      <section class="screen" data-screen="pengaturan">
        <div class="card"><div class="cardhead"><div><h2>Anggaran dan tarif meter</h2><div class="sub">Untuk kelima meter, termasuk Gas LPG dan Solar. Kosong berarti belum ditetapkan.</div></div>
          <button class="btn secondary small" type="button" id="setReload">Muat ulang</button></div>
          <div class="msg" id="setMsg" role="status" aria-live="polite"></div>
          <form id="meterSetForm" novalidate>
            <div class="setgrid">
              <div class="field full"><label for="cfgMeter">Meter</label><select id="cfgMeter"></select>
                <p class="hint" id="cfgMeterState" aria-live="polite"></p></div>
              <div class="field"><label for="cfgTariff">Tarif, Rp per satuan</label>
                <input id="cfgTariff" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 1.553,67">
                <p class="hint" id="cfgTariffHint"></p></div>
              <div class="field"><label for="cfgDailyLimit">Batas harian pemakaian</label>
                <input id="cfgDailyLimit" type="text" inputmode="decimal" autocomplete="off" placeholder="Kosongkan bila belum ditetapkan">
                <p class="hint" id="cfgLimitHint"></p></div>
              <div class="field"><label for="cfgMonthlyBudget">Anggaran biaya bulanan, Rp</label>
                <input id="cfgMonthlyBudget" type="text" inputmode="decimal" autocomplete="off" placeholder="Kosongkan bila belum ditetapkan"></div>
              <div class="field"><label for="cfgReason">Alasan dan sumber perubahan <span class="req">*</span></label>
                <input id="cfgReason" type="text" maxlength="300" placeholder="Contoh: tarif PLN Januari 2027"></div>
            </div>
            <p class="hint">Tarif baru berlaku untuk pencatatan berikutnya. Biaya yang sudah tercatat tidak dihitung ulang.</p>
            <div class="actions mt12"><button class="btn block" type="submit" id="cfgBtn">Simpan pengaturan meter</button></div>
            <div class="msg" id="cfgMsg" role="status" aria-live="polite"></div>
          </form></div>
        <div class="card"><div class="cardhead"><div><h2>Anggaran sparepart bulanan</h2><div class="sub">Dipakai kartu Biaya Sparepart di Beranda. Kosong berarti belum diatur.</div></div></div>
          <form id="budgetForm" novalidate>
            <div class="setgrid">
              <div class="field"><label for="cfgSpareBudget">Anggaran per bulan, Rp</label>
                <input id="cfgSpareBudget" type="text" inputmode="decimal" autocomplete="off" placeholder="Kosongkan bila belum diatur">
                <p class="hint" id="cfgSpareState" aria-live="polite"></p></div>
              <div class="field"><label for="cfgSpareReason">Alasan dan sumber perubahan <span class="req">*</span></label>
                <input id="cfgSpareReason" type="text" maxlength="300" placeholder="Contoh: anggaran Teknik 2027"></div>
            </div>
            <div class="actions mt12"><button class="btn block" type="submit" id="budgetBtn">Simpan anggaran sparepart</button></div>
            <div class="msg" id="budgetMsg" role="status" aria-live="polite"></div>
          </form></div>
        <div class="card"><div class="cardhead"><div><h2>Angka awal meter</h2><div class="sub">Hanya flow meter: Air PDAM, Listrik WBP, Listrik LWBP.</div></div></div>
        <p class="sub mb12">Gas LPG dan Solar dicatat sebagai pemakaian langsung, jadi tidak memakai angka awal. Tanpa angka awal, pembacaan pertama flow meter menjadi titik awal dengan pemakaian nol.</p>
          <form id="initialForm" novalidate>
            <div class="grid2">
              <div class="field"><label for="setMeter">Meter</label><select id="setMeter"></select>
                <p class="hint" id="initialState"></p></div>
              <div class="field"><label for="setInitial">Angka awal meter</label>
                <input id="setInitial" type="text" inputmode="decimal" placeholder="0,00"></div>
              <div class="field full"><label for="setInitialSource">Sumber angka awal</label>
                <input id="setInitialSource" type="text" maxlength="200" placeholder="Dari mana angka ini diambil"></div>
            </div>
            <div class="actions mt12"><button class="btn block" type="submit" id="initialBtn">Simpan angka awal</button></div>
            <div class="msg" id="initialMsg" role="status" aria-live="polite"></div>
          </form></div>
      </section>
```

#### 4.4.2 JS Pengaturan + applySettings dari config

Ganti `applySettings` (2319–2320): LIMITS dan anggaran berasal dari config,
bukan terkunci. Bentuk config §4.6: `meters[].tariff/daily_limit/
monthly_budget`, `sparepart_monthly_budget` (null = belum ditetapkan).

```js
function applySettings(){
  var meters=(DATA.settings&&DATA.settings.meters)||DATA.meters;
  meters.forEach(function(m){
    if(m.id===GAS_ID&&isFinite(m.tariff)&&m.tariff>0)GAS_PRICE=m.tariff;
    LIMITS[m.id]={v:(m.daily_limit!=null&&isFinite(m.daily_limit)&&m.daily_limit>0)?Number(m.daily_limit):0,
      u:unitLabel(m.billing_unit||m.unit)};
  });
  DATA.spareBudget=(DATA.settings&&DATA.settings.sparepart_monthly_budget!=null)
    ?Number(DATA.settings.sparepart_monthly_budget):null;
}
```

Perbaiki skala batas di `meterStatus` (2326–2327):

```js
  var usageForLimit=m.id===GAS_ID?(gasKgOf(t)||0):usageDisp(m,t);
```

Ganti `loadSettings` (3361–3369) + tambah handler form baru sesudah handler
initialForm (3384). Dropdown angka awal hanya flow meter berdasarkan
`type`, bukan daftar id terkunci; dropdown tarif/anggaran kelima meter:

```js
function cfgMeterObj(){
  var mid=+$('cfgMeter').value;
  var list=(DATA.settings&&DATA.settings.meters)||DATA.meters;
  return list.filter(function(x){return x.id===mid})[0]||null;
}
function cfgMeterState(){
  var m=cfgMeterObj();if(!m)return;
  var unit=unitLabel(m.billing_unit||m.unit);
  $('cfgMeterState').textContent=meterLabel(m.id,m.name)+': tarif '+(m.tariff!=null?rpTarif(m.tariff)+'/'+unit:'belum ditetapkan')
    +', batas harian '+(m.daily_limit!=null?num(m.daily_limit)+' '+unit:'belum ditetapkan')
    +', anggaran bulanan '+(m.monthly_budget!=null?rp(m.monthly_budget):'belum ditetapkan')+'.';
  $('cfgTariff').value=m.tariff!=null?fmtInput(m.tariff):'';
  $('cfgDailyLimit').value=m.daily_limit!=null?fmtInput(m.daily_limit):'';
  $('cfgMonthlyBudget').value=m.monthly_budget!=null?fmtInput(m.monthly_budget):'';
  $('cfgTariffHint').textContent='Satuan tarif '+meterLabel(m.id,m.name)+': Rp per '+unit+'.';
  $('cfgLimitHint').textContent='Dalam '+unit+' per hari. Kosongkan untuk menghapus penetapan batas.';
}
function cfgSpareState(){
  var b=DATA.spareBudget;
  $('cfgSpareState').textContent=b!=null?('Anggaran saat ini '+rp(b)+' per bulan.'):'Anggaran sparepart belum diatur.';
  $('cfgSpareBudget').value=b!=null?fmtInput(b):'';
}
async function loadSettings(fill){
  try{DATA.settings=await api('/api/config');applySettings();hideMsg('setMsg')}
  catch(e){if(fill)showMsg('setMsg',featureMissing(e,'Pengaturan'),'err');return}
  var all=(DATA.settings&&DATA.settings.meters)||DATA.meters;
  var keepCfg=$('cfgMeter').value;
  $('cfgMeter').innerHTML=all.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
  if(keepCfg&&all.some(function(m){return String(m.id)===keepCfg}))$('cfgMeter').value=keepCfg;
  cfgMeterState();cfgSpareState();
  var flow=all.filter(function(m){return m.type==='Flow Meter'});
  var keep=$('setMeter').value;
  $('setMeter').innerHTML=flow.map(function(m){return'<option value="'+m.id+'">'+esc(meterLabel(m.id,m.name))+'</option>'}).join('');
  if(keep&&flow.some(function(m){return String(m.id)===keep}))$('setMeter').value=keep;
  initialStateText();
}
$('cfgMeter').addEventListener('change',cfgMeterState);
function cfgNum(id,label,allowZero){
  var raw=$(id).value.trim();
  if(!raw)return null;
  var v=parseID(raw);
  if(!isFinite(v)||v<0||(!allowZero&&v===0))throw new Error(label+(allowZero?' harus angka tidak negatif, atau kosongkan.':' harus lebih dari 0, atau kosongkan bila belum ditetapkan.'));
  return v;
}
if($('meterSetForm'))$('meterSetForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('cfgMsg');
  var m=cfgMeterObj();if(!m){showMsg('cfgMsg','Pilih meter dulu.','warn');return}
  var tariff,limit,budget;
  try{tariff=cfgNum('cfgTariff','Tarif',false);limit=cfgNum('cfgDailyLimit','Batas harian',false);
    budget=cfgNum('cfgMonthlyBudget','Anggaran bulanan',false)}
  catch(e){showMsg('cfgMsg',e.message,'warn');return}
  if(tariff===null){showMsg('cfgMsg','Tarif wajib diisi. Tarif kosong tidak berarti Rp0.','warn');$('cfgTariff').focus();return}
  var reason=$('cfgReason').value.trim();
  if(reason.length<5){showMsg('cfgMsg','Alasan dan sumber perubahan wajib diisi, minimal 5 karakter.','warn');$('cfgReason').focus();return}
  var unit=unitLabel(m.billing_unit||m.unit);
  if(!window.confirm('Simpan pengaturan '+meterLabel(m.id,m.name)+'?\nTarif '+rpTarif(tariff)+'/'+unit
    +'\nBatas harian '+(limit===null?'belum ditetapkan':num(limit)+' '+unit)
    +'\nAnggaran bulanan '+(budget===null?'belum ditetapkan':rp(budget))
    +'\nTarif baru hanya untuk pencatatan berikutnya.\nAlasan: '+reason))return;
  try{await busy('cfgmeter',$('cfgBtn'),'Menyimpan…',async function(){
      await api('/api/config/meters/'+m.id,'PUT',{tariff:tariff,daily_limit:limit,monthly_budget:budget,reason:reason});
      showMsg('cfgMsg','Pengaturan '+meterLabel(m.id,m.name)+' tersimpan dan tercatat.','ok');
      $('cfgReason').value=''});
    await loadSettings(true);await loadAll();
  }catch(e){showMsg('cfgMsg',featureMissing(e,'Pengaturan meter'),'err')}});
if($('budgetForm'))$('budgetForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('budgetMsg');
  var budget;
  try{budget=cfgNum('cfgSpareBudget','Anggaran sparepart',false)}
  catch(e){showMsg('budgetMsg',e.message,'warn');return}
  var reason=$('cfgSpareReason').value.trim();
  if(reason.length<5){showMsg('budgetMsg','Alasan dan sumber perubahan wajib diisi, minimal 5 karakter.','warn');$('cfgSpareReason').focus();return}
  if(!window.confirm('Simpan anggaran sparepart '+(budget===null?'belum diatur (penetapan dihapus)':rp(budget)+' per bulan')+'?\nAlasan: '+reason))return;
  try{await busy('cfgbudget',$('budgetBtn'),'Menyimpan…',async function(){
      await api('/api/config/sparepart-budget','PUT',{monthly_budget:budget,reason:reason});
      showMsg('budgetMsg','Anggaran sparepart tersimpan dan tercatat.','ok');
      $('cfgSpareReason').value=''});
    await loadSettings(true);await loadAll();
  }catch(e){showMsg('budgetMsg',featureMissing(e,'Anggaran sparepart'),'err')}});
```

`initialStateText` (3352–3360) dipertahankan; ia membaca dari
`DATA.settings.meters`. Handler initialForm existing dipertahankan persis
(sumber wajib, confirm, PUT initial). Satu perbaikan: sesudah simpan angka
awal, `loadAll` existing sudah dipanggil (3381).

Anggaran per meter ditampilkan di mana? Minimal jujur: kartu meter
Monitoring meta menambah, bila anggaran ditetapkan, biaya bulan berjalan
terhadap anggaran. Di `renderUtility` meta (2720–2724) integrator
menambah: `anggaranText(m)` = anggaran null ? '' : ', biaya bulan ini
'+rp(biayaMTD meter)+' dari anggaran '+rp(m.monthly_budget)+' ('+persen+'%)'.
Biaya MTD per meter dari DATA.utility bulan berjalan. Tanpa anggaran,
tidak ada persen karangan. Batas harian yang sudah diatur tampil lewat
`limitLine`/progress existing begitu LIMITS terisi dari config.

#### 4.4.3 Kartu Biaya Sparepart memakai anggaran yang diatur

Di `renderCost` (2564–2610): ganti blok pill/ring/note (2572–2603).
Basis: disetujui bulan berjalan 1–hari ini vs anggaran sebulan penuh,
label menyebut itu; ambang pill dari spec astra §3.4.1 (<85 dalam,
85–100 mendekati, >100 lewat):

```js
  var budget=(DATA.spareBudget!=null&&DATA.spareBudget>0)?DATA.spareBudget:null;
  var pill=$('costPill');
  var pct,ringCap,note;
  if(budget){
    pct=Math.round(actual/budget*100);
    ringCap='dari anggaran '+rp(budget)+' terpakai, '+rangeLabel(month+'-01',td);
    note=actual<=budget?('Sisa anggaran '+rp(budget-actual)+' untuk sisa bulan ini.')
      :('Lewat anggaran '+rp(actual-budget)+' pada '+rangeLabel(month+'-01',td)+'.');
    if(pill){pill.hidden=false;
      pill.className='pill '+(pct>100?'bad':(pct>=85?'warn':'ok'));
      pill.textContent=pct>100?'Lewat anggaran':(pct>=85?'Mendekati batas':'Dalam anggaran')}
  }else{
    var totalReq=actual+pendAmt;
    pct=totalReq>0?Math.round(actual/totalReq*100):0;
    ringCap=totalReq>0?'dari permintaan bulan ini disetujui':'belum ada permintaan bulan ini';
    note='Anggaran bulanan belum diatur.';
    if(pill)pill.hidden=true;
  }
```

Ring memakai `pct` di atas dengan clamp visual 0–100 untuk dashoffset,
teks tengah tetap persen sebenarnya (boleh >100). Aria ring:
budget ? pct+' persen anggaran sparepart terpakai' : teks existing.
`costnote` (2603) diganti `note`. Kolom Menunggu tetap tampil apa adanya;
sisa anggaran tidak menggantikan angka menunggu.

### 4.5 Aksesibilitas + 390px (berlaku semua patch di atas)

- Setiap field baru punya `<label for>`; hint terhubung teks, bukan placeholder
  saja. Kotak peringatan stok: teks + centang berlabel, fokus dipindah ke
  centang/alasan yang kurang saat submit gagal.
- Dialog persetujuan stok kurang memakai `<dialog>` existing: fokus awal
  field pertama, Escape membatalkan (bukan menyetujui), tombol Batal selalu
  ada. Tidak ada persetujuan lewat klik di luar dialog.
- Status selalu teks pill, bukan warna saja (Habis/Defisit/Belum ditetapkan/
  Diterima/Ditolak/Duplikat/Dalam anggaran). Kontras memakai token ink/soft
  existing; tidak ada warna baru Fase 2.
- Grafik `role=img` + aria-label rentang+basis+nilai kunci; data yang sama
  tersedia sebagai tabel Laporan (alternatif tabel untuk grafik).
- Tabel lebar: `.repwrap` geser mendatar + `tabindex=0` + aria-label;
  halaman sendiri tidak overflow (`overflow-x:clip` existing 1078 bukan
  alasan membiarkan konten terpotong — uji §7 memeriksa scrollWidth).
- Target sentuh: tombol saring import, centang (label 44px), tombol form
  existing ≥44px (1134, 1140). Input font 16px existing (1086) mencegah
  zoom paksa iOS; pertahankan.
- Tidak ada animasi baru (D11); perubahan state terbaca dari teks/pill.
  `prefers-reduced-motion` existing mematikan transisi global.

### 4.6 Kontrak backend wajib (integrator/backend, bukan snippet UI)

UI di atas tidak lengkap tanpa kontrak ini. Ini syarat gerbang, bukan
opsional; backend spec Fase 2 yang merinci implementasi Go-nya.

1. Material: tambah `stock_known`, `price_known`. Migrasi: price_known =
   last_price>0 atau pernah ditetapkan; stock_known = stock!=0 atau ada
   bukti barang masuk/penyesuaian/pemakaian disetujui. Import material
   stok/harga kosong → known=false; terisi (termasuk 0 eksplisit) → true.
   Good Issue import membuat material baru → keduanya false kecuali harga
   baris terisi. Barang masuk menetapkan stock_known=true dan, bila harga
   dikirim, price_known=true. Penyesuaian menetapkan stock_known=true.
2. `PUT /api/sparepart/materials/{id}/baseline` khusus sparepart:
   `{stock:number|null, price:number|null, reason}` reason ≥10, minimal satu
   nilai, Pcs bulat, audit `penetapan_stok_awal` before/after material.
   Null = tidak diubah, 0 = ditetapkan nol.
3. Issue: terima `stock_ack`, `stock_ack_reason`; server menghitung sendiri
   kekurangan (stok belum ditetapkan atau qty > tersedia) dan menolak 400
   bila kurang tanpa ack+alasan ≥10. Simpan `stock_warning`,
   `stock_ack_reason`. Approve terima `stock_override`,
   `stock_override_reason`; bila qty > stok fisik atau stok belum ditetapkan,
   wajib override+alasan ≥10, stok sesudah boleh negatif, simpan
   `stock_override_reason`, audit `setujui_stok_kurang` before/after issue
   + stok sebelum/sesudah. Aturan bukan-peminta-sendiri tetap.
   Nilai permintaan bila harga belum ditetapkan: amount tidak dikarang 0
   sebagai fakta — kontrak memilih `amount:null` + `price_known:false`
   pada issue, UI renderCost/riwayat menampilkan "belum bisa dihitung"
   untuk yang null. Integrator menyesuaikan render `rp(x.amount)` menjadi
   `x.amount==null?'Belum bisa dihitung':rp(x.amount)` di riwayat/antrean/
   laporan; total hanya menjumlah amount non-null dan menyebut jumlah
   yang belum bisa dihitung bila ada.
4. Overview/notifikasi selaras UI: stock_value hanya material bisa dinilai
   + field cakupan; delta overview tidak dipakai UI lagi tetapi API tidak
   boleh tetap mengklaim basis sebulan penuh tanpa label — tambah field
   basis setara atau tandai field lama deprecated di respons. Notifikasi
   stok: habis/defisit per material + satu agregat belum ditetapkan untuk
   sparepart/admin, count == len(items).
5. Import dry-run: `POST /api/import/{kind}?dry_run=1` menjalankan validasi
   + klasifikasi yang sama persis tanpa persist/audit, respons sama dengan
   import nyata `{kind,sukses,dilewati,gagal,results:[{row,status,summary,
   detail}]}`; summary manusiawi (nama meter/material + tanggal), detail
   alasan manusiawi. Import nyata sesudah dry-run idempoten seperti existing.
6. Import nama meter: terima header Bahasa Indonesia template baru
   (tanggal/meter/angka_meter/angka_sebelumnya/pemakaian/satuan/
   hasil_produksi_pcs/berat_per_pcs_kg/kode/nama/harga_terakhir/jumlah/
   nilai/lokasi/parameter/merek/rentang/resolusi/status/periode/
   tanggal_jatuh_tempo) dan alias lama. Nama meter diterima: label UI
   (Air PDAM, Gas LPG, Solar, Listrik WBP, Listrik LWBP), nama master
   (PDAM Produksi, LPG Usage, Solar Usage), singkatan WBP/LWBP/LPG,
   case-insensitive; `meter_id` lama tetap diterima. Utility-usage juga
   menerima nama, bukan hanya id. Nama tidak dikenal → baris gagal dengan
   detail menyebut nama yang ditulis dan pilihan nama yang sah.
7. Config: GET /api/config tambah `meters[].daily_limit`,
   `meters[].monthly_budget` (null bila belum), `sparepart_monthly_budget`
   (null bila belum); tariff existing tetap. `PUT /api/config/meters/{id}`
   admin `{tariff,daily_limit,monthly_budget,reason}`: tariff >0 wajib,
   limit/budget null atau >0, reason ≥5, audit set_tarif_meter/
   set_batas_meter/set_anggaran_meter before/after, tarif berlaku pencatatan
   berikutnya tanpa hitung ulang biaya lama. `PUT /api/config/sparepart-budget`
   admin `{monthly_budget,reason}` audit set_anggaran_sparepart.
   Master meter hardcoded (215–219) menjadi nilai awal config, bukan
   kebenaran permanen yang menimpa pengaturan tersimpan saat restart.
8. Export bulanan bulan berjalan: tren berhenti di hari ini (WITA), hari
   kosong "belum ada data" bukan Rp0, pembanding bulan lalu basis setara
   tanggal-ke-tanggal dengan label rentang di judul/baris; bulan lampau
   penuh vs bulan sebelumnya penuh tetap sah dan dilabeli penuh.
9. Audit: action baru sesuai §4.3.2; before/after tidak pernah memuat
   pass_hash/sandi/token (sanitasi di server juga, bukan hanya UI).

## 5. Bukti — pemetaan skill/role → aturan spesifik → keputusan → bukti

| Skill/role | Aturan spesifik dari skill | Keputusan di spec ini | Bukti yang bisa dicek |
|---|---|---|---|
| Frontend Developer (agency-agents/engineering/engineering-frontend-developer.md) | Responsive mobile-first + aksesibilitas adalah default requirement; komponen fokus, state loading/empty/error ditangani | Patch per fungsi existing, state belum ditetapkan/kosong/ditolak eksplisit, anti-overflow 390 (§4.5) | Anchor baris per patch §4.1–4.4; uji U-390 §7 |
| frontend-ui-engineering | Empty/error state bermakna, bukan layar kosong; label form + aria; fokus berpindah saat konten berubah; warna bukan satu-satunya penanda state; verifikasi 320/768/1024/1440 | Pill berteks, label semua field baru, fokus ke centang/alasan yang kurang, pratinjau import state kosong/ditolak jelas | §4.1.1, §4.3.1, §4.5; grep existing label form 1738–1772 |
| frontend-design | Tulis dari sudut pengguna, nama benda dengan bahasa yang dipahami; kegagalan/kekosongan adalah arahan, bukan mood; error spesifik, tidak samar | "Stok belum ditetapkan", "Belum ada data", template nama meter, audit label manusiawi; error menyebut langkah berikutnya | §3 D1/D5/D8/D9; copy §4.1–4.4 |
| web-design-engineer | Jangan mulai dari hampa: pakai design system/token existing; jangan karang statistik; kapasitas layout dicek sebelum build | Token/pill/dialog/tabel existing dipakai ulang, nol token/warna baru; angka belum ditetapkan tidak dikarang; tabel lebar geser di wadahnya | CSS §4.0 hanya token existing (1148); §4.5 |
| animate | Animasi harus punya tujuan; feedback/state indication; transform+opacity saja; reduced-motion varian lebih lembut | Tidak ada animasi baru untuk angka/grafik/pratinjau; state lewat teks+pill; dialog existing; reduced-motion global existing | Keputusan D11; grep transition existing 1095, 1506 |
| better-motion | Frekuensi menentukan gerak; menu/form sering dipakai tidak dianimasikan; setiap perubahan state juga meninggalkan penanda statis warna/ikon/label | Form stok/import/pengaturan tanpa gerak masuk; pill+teks adalah penanda statis; press state existing dipertahankan | D11; §4.5; press existing 1345, 1506 |
| emil-design-eng | Jangan animasikan aksi berulang/keyboard; tombol harus terasa responsif; jangan ease-in untuk UI; detail tak terlihat menumpuk jadi mutu | Submit/konfirmasi langsung tanpa animasi penunda; busy state existing; detail kejujuran label di semua permukaan kecil (combo, tooltip, aria) | §4.1.1 combo, §4.2 tooltip/aria; busy existing 2079 |
| accessibility | WCAG: teks alternatif grafik, kontras, target ≥44px, fokus terlihat dan tidak tertutup, semua fungsi keyboard, label terprogram | aria-label grafik rentang+basis, alternatif tabel Laporan, tabindex wadah tabel, label form, dialog Escape=batal | §4.2.2–4.2.5, §4.5; target existing 1134/1140 |
| vercel-react-best-practices | Turunkan state saat render, jangan effect untuk turunan; hindari kerja berulang di loop; satu sumber data | Basis/delta/nilai stok dihitung dari DATA yang sudah dimuat, tanpa fetch tambahan per render; helper satu tempat §4.0; catatan hitung sekali di §4.1.4 | Helper §4.0; loadAll existing 2285–2297 |
| chart-designer | Judul deskriptif, sumbu berlabel satuan, skala konsisten, batang mulai 0, warna bertujuan ≤7, alt text | Judul=aria=caption satu rentang; sumbu Rp mulai 0; emas=hari ini, putus-putus=kosong, dinyatakan di caption | §4.2.2; sumbu existing 2352–2357 dipertahankan |
| d3-viz | Validasi data sebelum visualisasi; SVG role=img + title/desc/aria; sediakan alternatif tabel; responsif ke wadah | Model hari null divalidasi sebelum gambar; garis putus di data hilang; viewBox existing responsif; tabel Laporan alternatifnya | §3 D5, §4.2.2–4.2.3; chart svg width 100% existing 1193 |

Bukti audit existing (grep 13 Des 2026, v1.5.0): htmlPage 963; Material
119–128; LIMITS 2316; periodDates 2435–2441; barChart aria 2351 vs pemanggil
14 hari 2672–2679; tabel overview 2669–2671; import pratinjau 3460–3478;
template meter_id 3437/3440; audit render 3412–3426; Pengaturan 1967–1984;
dropdown angka awal 3365 vs penolakan backend 5170–5173; meterStatus skala
2326–2328. Semua dikutip di §2 dengan barisnya.

## 6. Risiko & yang belum terverifikasi

1. **Kontrak backend §4.6 belum ada.** Tanpa stock_known/price_known, UI
   memperlakukan 0 sebagai belum ditetapkan — benar secara jujur, tetapi
   material yang memang habis akan tampil belum ditetapkan sampai backend
   + migrasi jalan. Tanpa dry-run, import sengaja terkunci. Gerbang Fase 2
   tidak boleh dinyatakan lolos dari patch UI saja.
2. **Defisit stok adalah keputusan produk (D3).** Alternatifnya blokir
   persetujuan sampai stok ditetapkan. Spec memilih defisit tercatat karena
   tugas Fase 2 meminta peringatan + persetujuan tercatat; koordinator/owner
   bisa membalik keputusan ini sebelum integrasi, tetapi tidak boleh ada
   keadaan tengah: lolos tanpa catatan.
3. **Amount null pada issue harga belum ditetapkan** (§4.6.3) menyentuh
   banyak render `rp(x.amount)` dan total. Integrator wajib grep semua
   pemakai amount dan membuktikan tidak ada "RpNaN"/total diam-diam kurang.
4. **Cakupan hari tercatat pada delta** dihitung dari hari dengan minimal
   satu reading (utility) / satu pemakaian disetujui (sparepart). Itu
   transparansi, bukan koreksi statistik; persen tetap bisa bias bila
   cakupan timpang — karena itu cakupan selalu ditampilkan bersama persen.
5. **Data DATA.utility/materials dimuat penuh di klien** (existing). Helper
   range mengiterasi per hari; rentang di spec ≤31 hari, aman. Bila data
   bertahun-tahun, loadAll existing adalah risiko lama di luar Fase 2.
6. **Belum diuji visual.** Penulis tidak menjalankan browser/screenshot;
   klaim 390px adalah syarat uji §7 untuk integrator + Hana, bukan bukti
   selesai. Screenshot 390 tiap layar terdampak wajib dilihat Luna/Hana.
7. **Export** (§4.6.8) di luar snippet UI; label UI tidak boleh mengklaim
   export setara sebelum backend berubah dan diuji file hasilnya.

## 7. Langkah berikut / gerbang

Urutan integrator: kontrak backend §4.6 (atau bersamaan, satu branch) →
§4.0 → H5 → M2 → M6 → M7 → grep dead code (`stockStats(` lama, `IMP_HEADERS`,
`delta(` overview lama, `costT` POC lama harus nol) → staging data QA
terpisah → skenario uji di bawah hijau + screenshot 390 ditinjau Hana →
deploy backup → verifikasi eksternal login + Beranda + satu alur per temuan.
"API health OK" bukan bukti selesai.

### 7.1 Skenario uji UI (staging, data QA, jam dibekukan 13 Des 2026 WITA bila perlu)

| ID | Skenario | Hasil wajib |
|---|---|---|
| U-H5-1 | Material stok 0/harga 0 belum ditetapkan: buka Stok, combo pemakaian, Input Stok | "Belum ditetapkan"/"Harga belum ditetapkan" + pill; tidak ada "Habis"/Rp0; nilai stok menyebut belum bisa dinilai |
| U-H5-2 | Admin Sparepart menetapkan stok 0 + harga 0 dengan alasan ≥10; ulangi tanpa alasan | Tanpa alasan ditolak sebaris; dengan alasan tersimpan, tampil Habis + Rp0, audit "Stok awal dan harga ditetapkan" sebelum→sesudah |
| U-H5-3 | Operator meminta qty > tersedia: tanpa centang; centang tanpa alasan; lengkap | Dua pertama tidak terkirim + fokus ke field kurang; lengkap terkirim PENDING pill Stok kurang |
| U-H5-4 | Admin Sparepart lain menyetujui permintaan U-H5-3: dialog tanpa centang; lengkap | Tanpa centang/alasan tidak tersimpan; lengkap stok defisit tampil, riwayat memuat penyetuju + alasan, audit setujui stok kurang |
| U-H5-5 | Peran operator membuka Input Stok; administrator mencoba penetapan | Form penetapan tidak tampil/403 server; tidak ada perubahan data |
| U-M2-1 | Data Des 1–13 + Nov 1–30: kotak utility Bulan, overview | Label "1–13 Des vs 1–13 Nov 2026" + cakupan hari; persen dihitung hanya jendela itu (hitung manual cocok) |
| U-M2-2 | Tanggal dibekukan 31 Mar, data Feb 1–28 | Basis "1–28 Mar vs 1–28 Feb"; tidak ada klaim 31 vs 28 hari |
| U-M2-3 | 14 hari dengan 3 hari kosong: grafik overview | Judul=aria=caption rentang sama; 3 slot putus-putus tooltip Belum ada data; rata-rata hari tercatat dinyatakan |
| U-M2-4 | Tren meter 7 hari, hari ke-4 kosong | Garis terputus di hari kosong; aria menyebut 1 hari belum ada data; judul rentang sama |
| U-M2-5 | Laporan 7 hari + POC 14 hari ada hari kosong | Semua hari tampil; sel kosong "Belum ada data"/"—"; header=sel tiap baris termasuk total (cek DOM) |
| U-M2-6 | Hari ini POC ada, baru 3/5 meter; bulan ini ada hari lengkap | Ringkasan POC rasio "— baru 3 dari 5 meter"; overview rasio dari hari lengkap + label periode |
| U-M2-7 | Tabel meter overview | 4 header, 4 sel/baris, nama Gas LPG (bukan LPG Usage), caption basis setara |
| U-M6-1 | Import CSV campuran sah/duplikat/salah nama meter | Pratinjau tabel Diterima/Ditolak/Duplikat + hitungan; belum ada data tersimpan sebelum konfirmasi (cek API) |
| U-M6-2 | Import XLSX yang sama | Pratinjau yang sama seperti CSV; tidak ada import buta |
| U-M6-3 | Dry-run dimatikan (404) lalu pilih berkas | Pesan pratinjau belum tersedia, tombol nonaktif, data tidak berubah |
| U-M6-4 | Unduh semua template | Nama meter manusiawi, tidak ada meter_id/angka kode meter; header issues/tools bisa diparse; stok/harga material contoh kosong |
| U-M6-5 | Import berkas lama meter_id + nama master | Tetap diterima (kompatibilitas), hasil summary nama manusiawi |
| U-M6-6 | Catatan perubahan: penetapan stok, import, tarif, koreksi | Label Bahasa Indonesia + sebelum→sesudah terbaca; tidak ada JSON/underscore/hash tampil atau cocok pencarian |
| U-M7-1 | Pengaturan sebagai Administrator | Kelima meter ada di tarif/anggaran termasuk Gas LPG + Solar; angka awal hanya Air PDAM/WBP/LWBP + penjelasan gas/solar |
| U-M7-2 | Ubah tarif Gas LPG + batas harian WBP dengan alasan; muat ulang | Nilai persisten sesudah reload/restart staging; audit sebelum→sesudah; biaya lama tidak berubah, pencatatan baru memakai tarif baru |
| U-M7-3 | Batas harian WBP diatur, pemakaian hari ini melewati | Status lewat batas memakai kWh sesudah ×1.000 (bukan usage mentah) |
| U-M7-4 | Anggaran sparepart diatur lalu dikosongkan | Kartu Beranda: sisa/persen/pill ambang 85/100 saat diatur; kembali "belum diatur" tanpa sisa karangan saat dikosongkan |
| U-M7-5 | Operator membuka Pengaturan lewat hash langsung | Dialihkan Beranda + pesan khusus Administrator (existing), tidak ada form tampil |
| U-390 | Semua layar terdampak di 390px + 320px: Stok, Input Stok, Pemakaian, dialog stok kurang, Laporan, Import, Pengaturan, Audit | scrollWidth ≤ clientWidth halaman; tabel hanya geser di wadahnya; pill/label tidak terpotong; screenshot ditinjau Hana |
| U-A11Y | Keyboard saja: form penetapan, dialog persetujuan, saring import, wadah tabel | Semua tercapai Tab, fokus terlihat, Escape dialog = batal, aria-pressed saring benar |
| U-REG | Alur lama: input utility, POC, barang masuk, penyesuaian, koreksi, export | Tidak regresi; rumus gas/listrik/rasio sama seperti sebelum patch pada data yang sama |

Gerbang 2 lolos hanya bila: kontrak §4.6 hijau di API, U-H5/M2/M6/M7/390/
A11Y/REG hijau di staging, screenshot 390 ditinjau Hana, dan definisi
H5/M2/M6/M7 di matriks diperbarui dari BLOCKED-DEFINISI menjadi definisi
koordinator §1 dokumen ini.
