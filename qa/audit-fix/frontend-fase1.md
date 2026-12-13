# Spec Patch Frontend Fase 1 — ESS (H3, H4, M1, M3, H6)

Peran: Frontend Developer (`~/workspace/custom-skills/agency-agents/engineering/engineering-frontend-developer.md`).
Sasaran integrator: `const htmlPage` di `main.go:671` (UI satu file, JS vanilla, string Go raw — **snippet di spec ini tanpa backtick dan tanpa `${}`** agar aman ditempel).
Spec ini tidak mengubah `main.go`. Nomor baris = `main.go` per 13 Des 2026.

## 1. Ringkasan

Lima perbaikan, semua di lapisan UI, tanpa dependensi library baru:

| ID | Inti patch | Fungsi/selector existing yang diubah |
|---|---|---|
| H3 | Meter mundur / angka negatif / tidak terbaca → pesan sebaris + cara perbaiki + tombol Simpan & Pratinjau nonaktif; placeholder bukan nilai; legenda `*`; Waktu WITA diperbarui saat form dibuka & dikirim; satuan + faktor ×1.000 eksplisit | `renderUFields()` 2519, `uSectionState()` 2561, `uCalc()` 2582, `utilityInputs()` 2611, `#saveUBtn`, `#previewBtn`, `#utime` 1368 |
| H4 | Kartu meter & kotak utility menampilkan tanggal data terakhir + umur; Beranda memberi peringatan keterlambatan; label status/satuan/nama meter satu kamus | `renderUtility()` 2340 (`#meterCards`), `renderUtilBoxes()` 2252 (`#uboxList`), `renderKpis()` 2181, `alertsData()` 2142, `berandaAlerts()` 2161, `meterStatus()` 1999, `statusPill()` 1768 |
| M1 | Sapaan dari jam WITA (Asia/Makassar), batas pagi <11, siang 11–15, sore 15–19, malam ≥19 | `renderBeranda()` 2317–2321 (`#greetTitle`), `today()` 1729 |
| M3 | POC negatif/nol/bukan bilangan bulat → blokir Simpan sebaris; POC masuk Input cepat | `#pocForm` submit 2660, `#pcs`, `#weight`, `#savePBtn`, `openQuick()` 1858 |
| H6 | Layar penuh paksa ganti sandi (bukan dialog yang bisa di-Esc); tautan Lupa kata sandi + jalur reset Administrator di login | `forceChangePassword()` 2811, `openDialog()` 2732, `#loginForm` 1274, handler login 2492, init 3104–3108 |

## 2. Bukti kondisi existing (hasil grep, bukan asumsi)

- **H3 belum memblokir.** `uCalc()` 2590–2591 hanya menulis teks `Angka lebih kecil dari pembacaan sebelumnya…` ke `#ucalc_<mid>`. `utilityInputs()` 2611–2627 tidak memeriksa mundur sama sekali — submit lanjut ke preview, dan jalur SUSPECT 2645–2646 masih bisa diloloskan lewat `window.confirm`. `#saveUBtn` hanya dinonaktifkan bila semua meter dobel (2556). Jadi angka mundur **bisa tersimpan** dari klien.
- **Pesan sebaris berpotensi tak ter-style.** CSS `.ufield .calc` (1134) tidak pernah cocok: field yang dirender `renderUFields()` berkelas `field nomargin` (2535), bukan `ufield`. Kelas `.field.invalid` + `.field .err` (997–999) sudah ada tapi tidak dipakai di form utility.
- **Placeholder menyerupai nilai.** Semua meter `placeholder="0,00"` (2533–2536) — terbaca seperti angka yang sudah terisi.
- **Legenda `*` tidak ada.** `<span class="req">*</span>` dipakai di label utility (2535) dan beberapa form lain, tanpa penjelasan arti dan tanpa `aria-required`.
- **Waktu basi & tidak terkirim.** `#utime` diisi sekali saat halaman dimuat (3102, jam perangkat), tidak diperbarui saat form dibuka/dikirim, dan payload batch 2649 hanya `{date, readings}` — waktu tidak pernah sampai server.
- **Faktor ×1.000 tersembunyi.** `multOf()` 1994 dan `uSectionState()` 2578 menghitung `(v-last.value)*multOf(m)`; teks calc 2593 hanya menampilkan hasil akhir `Pemakaian X kWh`, tanpa selisih dan tanpa faktor. Meter WBP/LWBP `Multiply: 1000` di seed backend (210–211).
- **H4 tanggal terakhir setengah tampil.** Kartu meter saat kosong menampilkan `Angka terakhir <tgl>, <nilai>` (2349) tanpa umur data; saat terisi hari ini tidak ada tanggal sama sekali. Kotak utility Beranda hanya `Belum diisi` (2271). `berandaAlerts()` 2161–2165 menyaring keluar kind `missing`, jadi keterlambatan tidak pernah muncul di Beranda (hanya lonceng).
- **Label tidak seragam.** Nama: `Air PDAM/Gas LPG` (`METER_LABEL` 1719) vs `Air/Gas` (`renderUtilBoxes` 2256–2261) vs `W·/L·` (2258). Satuan: `Liter` (`unitLabel` 1718) vs `L` (2262). Status: `Belum diisi` / `belum diisi` / `Belum lengkap` / `Perlu dicek` tersebar tanpa kamus.
- **M1 salah batas + zona perangkat.** 2319: `h<10` pagi (harusnya <11) dari `new Date().getHours()` perangkat; `today()` 1729 juga tanggal perangkat — perangkat di luar WITA menggeser sapaan dan tanggal data.
- **M3 blokir hanya di submit.** Handler 2663 menolak `pcs<=0` setelah tombol ditekan; tidak ada validasi sebaris, `#savePBtn` tidak pernah nonaktif, `#pcsHint` 2659 hanya menampilkan angka terbaca. `openQuick()` 1861–1862 hanya Utility + Pemakaian sparepart, POC tidak ada.
- **H6 bisa dilewati.** `forceChangePassword()` 2811 memakai dialog bersama `#dlg`; `dlgCancel.hidden=true` (2827) menyembunyikan tombol Batal, tetapi Esc native `<dialog>` tetap menutupnya (tidak ada handler `cancel`), dan `setLoggedIn(true)` sebelum dialog (2498) membuat aplikasi tampil di belakang. Reload membuka lagi (3106) tetapi sesudah `go()` menampilkan layar. Login (1274–1282) tidak punya jalur lupa sandi sama sekali.
- **Modalitas gerak existing sehat, jangan dirombak.** `prefers-reduced-motion` global sudah ada (803), transisi 120ms konsisten, press `scale(.99)` pada kartu (1053). Patch ini tidak menambah animasi baru untuk validasi (diketik berkali-kali sehari).

## 3. Pemetaan skill → aturan spesifik → keputusan → bukti

| Skill | Aturan spesifik | Keputusan di spec ini | Bukti yang bisa dicek sesudah integrasi |
|---|---|---|---|
| accessibility (WCAG 2.2) | Error handling 3.3.1/3.3.3: `role="alert"`/`aria-live`, `aria-invalid="true"`, fokus ke error pertama saat submit; jangan andalkan warna saja (1.4.1); label terprogram 3.3.2 | Pesan sebaris teks (bukan hanya border merah) + `aria-invalid` + `aria-describedby` ke `#ucalc_<mid>`/`#pcsHint`; `utilityInputs()` memfokus field salah pertama; legenda `*` teks + `aria-required` | DOM: input mundur punya `aria-invalid="true"`; Tab/Enter submit memindah fokus ke field itu |
| frontend-ui-engineering | Error/empty state bermakna; label form terasosiasi; fokus berpindah saat konten berubah (dialog); jangan andalkan warna | Pesan menyebut nilai sebelumnya + tanggal + cara perbaiki; layar ganti sandi memfokus field pertama; kartu kosong menyebut tanggal terakhir, bukan sekadar `—` | Screenshot 390px form mundur + kartu terlambat; fokus awal layar H6 di field sandi awal |
| animate | Gerbang frekuensi: 100+/hari & keyboard = tanpa animasi; tujuan harus bernama (feedback/state); `transform`/`opacity` saja; reduced-motion ikut sejak awal | Validasi sebaris **instan tanpa animasi** (state indication lewat teks); satu-satunya gerak baru: press tombol Simpan `scale(.97)` 120ms (feedback), nonaktif tidak ikut menekan | CSS baru hanya `transform`/`opacity`; matikan gerak di OS → tidak ada perubahan perilaku |
| better-motion | Press scale eksak, tombol nonaktif tidak pernah menekan (`:not(:disabled):active`); konvensi proyek yang konsisten adalah preferensi, bukan temuan; status animasi wajib punya petunjuk statis | Pertahankan `scale(.99)` kartu existing (konvensi proyek), tambah `.btn:not(:disabled):active{transform:scale(.97)}`; status salah selalu punya teks statis, bukan kedip | Grep CSS: tidak ada `:active` tanpa `:not(:disabled)` pada `.btn` |
| emil-design-eng | Tombol harus terasa responsif: `scale(0.97)` saat `:active`, transisi properti eksplisit bukan `all`, 100–160ms | `.btn` transisi `background-color 120ms,transform 120ms` (token durasi proyek), press `.97` | Grep: tidak ada `transition:all` baru |
| agency-agents Frontend Developer | WCAG 2.1 AA + mobile-first sebagai syarat bawaan; umpan balik error yang benar | Semua patch diuji pada lebar 390px dulu; target sentuh existing (≥44px) tidak dikecilkan | Screenshot 390px tiap keadaan di §6 |


## 4. Spec patch siap tempel

Urutan tempel: 4.0 helper bersama → 4.1 H3 → 4.2 H4 → 4.3 M1 → 4.4 M3 → 4.5 H6. Semua snippet mempertahankan gaya existing (`var`, fungsi global, `esc()`, `num()`, `tgl()`).

### 4.0 Helper bersama — tempel sesudah `today()`/`shiftDay()` (1730)

```js
/* Waktu plant selalu WITA, bukan zona perangkat. */
function witaParts(){
  try{
    var p=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Makassar',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(new Date());
    var o={};p.forEach(function(x){o[x.type]=x.value});
    return{date:o.year+'-'+o.month+'-'+o.day,time:o.hour+':'+o.minute,hour:+o.hour};
  }catch(e){var d=new Date();return{date:fmtD(d),time:('0'+d.getHours()).slice(-2)+':'+('0'+d.getMinutes()).slice(-2),hour:d.getHours()}}
}
function stampUTime(){var t=$('utime');if(t&&!t.disabled)t.value=witaParts().time}
function ageDays(dateStr){return Math.round((parseD(today())-parseD(dateStr))/86400000)}
function ageLabel(dateStr){
  var n=ageDays(dateStr);
  if(n<=0)return'hari ini';if(n===1)return'kemarin';return n+' hari lalu';
}
function lastOfMeter(mid){
  return DATA.utility.filter(function(r){return r.meter_id===mid})
    .sort(function(a,b){return a.date<b.date?1:-1})[0]||null;
}
```

Ganti `today()` 1729 menjadi `function today(){return witaParts().date}` dan hapus pengisian `#utime` sekali-jalan di 3102 (diganti `stampUTime()` di 4.1). Catatan regresi: `today()` dipakai di seluruh aplikasi — ini disengaja (tanggal plant = WITA), wajib masuk daftar uji §6.

CSS baru — tempel sesudah `.req{...}` (1208). Memperbaiki selector `.calc` yang tidak pernah cocok (1134) tanpa menghapus aturan lama:

```css
.calc{font-size:var(--t-sm);font-weight:600;margin-top:6px;min-height:18px}
.calc.bad{color:var(--danger-ink)}
.req-legend{font-size:var(--t-sm);color:var(--muted);margin:8px 0 0}
.btn{transition:background-color 120ms,transform 120ms}
.btn:not(:disabled):active{transform:scale(.97)}
.stale-note{color:var(--warning-ink);font-weight:600}
```

### 4.1 H3 — Input Utility (`#utilityForm`, `renderUFields`, `uCalc`, `utilityInputs`)

**(a) Legenda `*` + Waktu.** Di markup form (1365–1371) ubah label Tanggal/Waktu dan tambah legenda di bawah `#uRecorder`:

```html
<div class="field nomargin"><label for="udate">Tanggal <span class="req" aria-hidden="true">*</span></label><input id="udate" type="date" aria-required="true"></div>
<div class="field nomargin"><label for="utime">Waktu <span class="req" aria-hidden="true">*</span></label><input id="utime" type="time" aria-required="true"></div>
```
```html
<p class="hint mt8" id="uRecorder"></p>
<p class="req-legend"><span class="req" aria-hidden="true">*</span> wajib diisi. Waktu terisi otomatis (WITA) saat form dibuka dan saat disimpan.</p>
```

Info-note 1373–1374 diganti agar faktor eksplisit sejak awal:

```html
<span>Listrik: pemakaian = selisih angka meter × 1.000 kWh. Air: selisih angka meter m³. Gas dicatat langsung dalam kg, Solar dalam Liter. Angka meter tidak boleh lebih kecil dari sebelumnya.</span>
```

**(b) Placeholder bukan nilai + label faktor + `aria-describedby`.** Di `renderUFields()` ganti blok `var ph='0,00'; return ...` (2533–2537):

```js
      var isUsage=(mid===GAS_ID||mid===3);
      var ph=isUsage?('Pemakaian hari ini, '+unitLabel(m.unit)):'Angka yang terbaca di meter';
      var faktor=multOf(m)>1?(' <span class="hint">(selisih × '+num(multOf(m))+' '+unitLabel(m.unit)+')</span>'):'';
      return'<div class="field nomargin" id="ufield_'+mid+'"><label for="u_'+mid+'">'+uFieldLabel(mid)+', '+unitLabel(m.unit)+' <span class="req" aria-hidden="true">*</span>'+faktor+'</label>'
        +'<input id="u_'+mid+'" data-uinput="'+mid+'" type="text" inputmode="decimal" autocomplete="off" placeholder="'+ph+'" aria-required="true" aria-describedby="ucalc_'+mid+'" value="'+esc(keep[mid]||'')+'"'+(existing?' disabled':'')+'>'
        +'<p class="hint">'+esc(prev)+'</p><div class="calc" id="ucalc_'+mid+'"></div></div>';
```

(`isUsage` sudah dideklarasikan di 2529 — hapus deklarasi ganda bila integrator menempel utuh; cukup pakai yang existing.)

**(c) `uSectionState()` membawa rincian hitung.** Pada cabang meter baca (2576–2580) simpan `prev`, `raw`, `mult` agar teks calc bisa menunjukkan rumus:

```js
      if(last&&!last.usage_only){var raw=v-last.value,usage=raw*multOf(m);
        if(usage<0)bad=true;
        parts.push({mid:mid,usage:usage,cost:usage*m.tariff,prev:last.value,prevDate:last.date,raw:raw,mult:multOf(m),value:v});totalCost+=usage*m.tariff}
```

**(d) Validasi sebaris + blokir Simpan.** Tambah fungsi baru sesudah `uSectionState()`; panggil di akhir `uCalc()` dan di akhir `renderUFields()` (sesudah penetapan `saveBtn.disabled` 2556, agar tidak tertimpa):

```js
function uValidate(){
  var badIds=[];
  UORDER.forEach(function(mid){
    var inp=$('u_'+mid);if(!inp||inp.disabled||!inp.value.trim())return;
    var v=parseID(inp.value),date=$('udate').value||today();
    var last=(mid===GAS_ID||mid===3)?null:lastReading(mid,date);
    var mundur=!!(last&&!last.usage_only&&isFinite(v)&&v<last.value);
    var salah=!isFinite(v)||v<0||mundur;
    var wrap=$('ufield_'+mid),calc=$('ucalc_'+mid);
    if(wrap)wrap.classList.toggle('invalid',salah);
    if(salah){inp.setAttribute('aria-invalid','true');badIds.push(mid)}else inp.removeAttribute('aria-invalid');
    if(calc)calc.classList.toggle('bad',salah);
    if(mundur&&calc)calc.textContent='Angka lebih kecil dari sebelumnya ('+num(last.value)+' '+uUnit(mid)+', '+tgl(last.date)+'). Periksa angka di meter. Bila meter diganti atau direset, hubungi Administrator — angka ini tidak bisa disimpan.';
    else if(salah&&calc)calc.textContent='Isi dengan angka tidak negatif, contoh 1.234,56.';
  });
  var blokir=badIds.length>0;
  if(canInput()){
    var sb=$('saveUBtn');if(sb&&!sb.dataset.dupLock)sb.disabled=blokir;
    var pb=$('previewBtn');if(pb)pb.disabled=blokir;
  }
  return badIds;
}
```

Agar kunci dobel existing (2556) tidak bertabrakan dengan blokir validasi, ubah 2556 menjadi:

```js
  var saveBtn=$('saveUBtn');
  if(saveBtn&&canInput()){var dupLock=dupNames.length>=DATA.meters.length&&DATA.meters.length>0;
    if(dupLock)saveBtn.dataset.dupLock='1';else delete saveBtn.dataset.dupLock;
    saveBtn.disabled=dupLock}
  uValidate();
```

Di `uCalc()`, teks pemakaian dibuat eksplisit rumus + faktor (ganti cabang `el.textContent=part.baseline?...` 2592–2593), lalu panggil `uValidate()` di akhir fungsi:

```js
    el.textContent=part.baseline?'Angka awal, pemakaian dihitung dari angka berikutnya.'
      :(part.mult>1
        ?('Pemakaian ('+num(part.value)+' − '+num(part.prev)+') × '+num(part.mult)+' = '+num(part.usage)+' '+uUnit(id)+', Biaya '+rp(part.cost))
        :('Pemakaian '+num(part.usage)+' '+uUnit(id)+', Biaya '+rp(part.cost)+(id===GAS_ID?', '+num(part.usage*GAS_MMBTU)+' Mmbtu':'')));
```

Perhatian urutan: `uCalc()` menulis teks calc lebih dulu, `uValidate()` menimpa teks yang salah — panggil `uValidate()` sebagai baris terakhir `uCalc()`. Handler `input` existing (2547–2548) tidak berubah.

**(e) Blokir keras di submit + Waktu saat kirim.** Di `utilityInputs()` sesudah pemeriksaan `!isFinite(v)||v<0` (2617) tambah:

```js
    var lastU=(mid===GAS_ID||mid===3)?null:lastReading(mid,date);
    if(lastU&&!lastU.usage_only&&v<lastU.value){
      showMsg('uMsg',meterLabel(mid)+' lebih kecil dari sebelumnya ('+num(lastU.value)+' '+uUnit(mid)+', '+tgl(lastU.date)+'). Periksa angka di meter; bila meter diganti atau direset, hubungi Administrator.','warn');
      uValidate();inp.focus();return null}
```

Di handler submit `#utilityForm` (2641) baris pertama sesudah `ev.preventDefault();hideMsg('uMsg');` tambah `stampUTime();`. Payload batch 2649 menjadi `{date:inputs[0].date,time:$('utime').value,readings:[...]}` — **dependensi backend**: integrator wajib memastikan handler `/api/utility/batch` menerima `time` (atau mengabaikan field tak dikenal dengan aman) sebelum menempel bagian payload; stempel UI tetap jalan tanpa itu.

**(f) Waktu saat form dibuka.** Di `go()` (1934) sesudah baris `if(name==='audit')loadAudit();` tambah:

```js
  if(name==='utility-input')stampUTime();
```

Hasil H3: mengetik angka mundur → pesan sebaris merah berisi nilai+tanggal sebelumnya dan cara perbaiki, field berbingkai salah, `#saveUBtn` + `#previewBtn` nonaktif sampai diperbaiki; Enter/submit paksa tetap tertolak dan fokus pindah ke field salah.


### 4.2 H4 — Tanggal terakhir + umur, peringatan keterlambatan, kamus label

**Definisi tunggal:** *Terlambat* = belum ada data hari ini **dan** (data terakhir berumur ≥2 hari **atau** belum pernah ada data). Data kemarin + hari ini belum diisi = `Belum diisi hari ini` (keadaan pagi yang normal), bukan peringatan merah.

**(a) Kamus label (satu-satunya ejaan yang boleh tampil):**

| Konsep | Label baku | Menggantikan |
|---|---|---|
| Belum ada data hari ini, data terakhir kemarin | `Belum diisi hari ini` | `Belum diisi`, `belum diisi`, `hari ini` (KPI POC) |
| Belum ada data hari ini, data terakhir ≥2 hari / tidak ada | `Terlambat` | — (baru) |
| Anomali backend | `Perlu dicek` | tetap |
| Di atas batas | `Lewat batas` | tetap |
| ≥80% batas | `Mendekati batas` | tetap |
| Pembacaan pertama | `Angka awal` | tetap |
| Sehat | `Normal` | tetap |
| Nama meter | `Air PDAM`, `Gas LPG`, `Solar`, `Listrik WBP`, `Listrik LWBP` (`METER_LABEL` 1719) | `Air`, `Gas`, `W·`, `L·` |
| Satuan | `kWh`, `m³`, `kg`, `Liter`, `pcs` | `L` untuk Solar |

`statusPill()` 1768 dan `meterStatus()` 1999 sudah memakai ejaan baku — jangan diubah; patch menyelaraskan pemanggil lain ke kamus ini.

**(b) Kartu meter `#meterCards` (`renderUtility` 2340).** Ganti penetapan `meta` di ketiga cabang agar selalu memuat tanggal data terakhir + umur:

```js
    var lastAny=lastOfMeter(m.id);
    var tglTerakhir=lastAny?('Data terakhir '+tgl(lastAny.date)+' ('+ageLabel(lastAny.date)+')'):'Belum pernah ada data';
    if(st.state==='miss'){
      big='—';sub=st.limit>0?'Batas harian '+num(st.limit)+' '+st.limitUnit:'';
      var terlambat=!lastAny||ageDays(lastAny.date)>=2;
      meta=tglTerakhir+(lastAny?(', '+(m.id===GAS_ID?num(gasKgOf(lastAny))+' kg':num(lastAny.value)+' '+unitLabel(m.unit))):'');
      pill='<span class="pill '+(terlambat?'bad':'wait')+'">'+(terlambat?'Terlambat':'Belum diisi hari ini')+'</span>';
    }else if(m.id===GAS_ID){
      ...existing...
      meta=tglTerakhir+', '+num(gasMmbtuOf(st.today))+' Mmbtu, biaya '+rp(effCost(st.today));
    }else{
      ...existing...
      meta=tglTerakhir+', '+(st.today.usage_only?'pemakaian tercatat '+num(st.usage)+' '+unitLabel(m.unit):'angka meter '+num(st.today.value)+' '+unitLabel(m.unit))+', biaya '+rp(st.today.cost);
    }
```

Dua penyesuaian wajib menyertai: (1) baris `var pill=st.state==='miss'?'':...` (2358) menjadi `if(st.state!=='miss')pill='<span class="pill '+st.pillCls+'">'+esc(st.label)+'</span>';` dengan `pill` dideklarasikan `var pill=''` sebelum cabang — kartu kosong kini berpill juga (sebelumnya tanpa status). (2) `aria-label` tombol kartu: tambah `aria-label="'+esc(meterLabel(m.id,m.name)+', '+st.label+', '+tglTerakhir)+'"` agar pembaca layar menerima tanggal+umur yang sama dengan visual.

**(c) Kotak utility Beranda (`renderUtilBoxes` 2252).** Selaraskan nama/satuan dan tampilkan keterlambatan:

```js
  var groups=[
    {ids:[4,5],name:'Listrik',icon:'zap',cls:'cat-listrik',unit:'kWh',
     detail:function(cur){var w=usageInRange([4],pd.from,pd.to),l=usageInRange([5],pd.from,pd.to);
       return {text:'WBP '+(w==null?'—':num(w))+'\nLWBP '+(l==null?'—':num(l)),
               aria:'Listrik WBP '+(w==null?'belum diisi hari ini':num(w)+' kWh')+', Listrik LWBP '+(l==null?'belum diisi hari ini':num(l)+' kWh')}}},
    {ids:[1],name:'Air PDAM',icon:'droplets',cls:'cat-air',unit:'m³'},
    {ids:[2],name:'Gas LPG',icon:'flame',cls:'cat-gas',unit:'kg', ...existing detail...},
    {ids:[3],name:'Solar',icon:'fuel',cls:'cat-solar',unit:'Liter'}];
```

Pada cabang `cur==null` (2271), ganti teks statis dengan umur data terakhir kelompok itu:

```js
    if(cur==null){
      var lasts=g.ids.map(lastOfMeter).filter(Boolean).sort(function(a,b){return a.date<b.date?1:-1});
      var lt=lasts[0]||null,terlambat=!lt||ageDays(lt.date)>=2;
      detailHtml='<span class="ubox-sub '+(terlambat?'bad':'warn')+'">'+(terlambat?'Terlambat':'Belum diisi hari ini')+'</span>'
        +'<span class="ubox-sub">'+(lt?('Terakhir '+tglShort(lt.date)+', '+ageLabel(lt.date)):'Belum pernah ada data')+'</span>';
      detailAria=(terlambat?'terlambat':'belum diisi hari ini')+', '+(lt?('data terakhir '+tgl(lt.date)+', '+ageLabel(lt.date)):'belum pernah ada data');
    }
```

Hapus `unitAria:'Liter'` lama (2262) karena `unit` kini sudah `Liter`; aria existing memakai `g.unitAria||g.unit` sehingga tetap benar.

**(d) KPI Beranda (`renderKpis` 2181).** Sub-label utility menyebut keterlambatan, POC memakai kamus:

```js
  var stale=DATA.meters.filter(function(m){
    if(DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===today()}))return false;
    var l=lastOfMeter(m.id);return !l||ageDays(l.date)>=2});
  // kpis[0].sub: belum?(stale.length?stale.length+' terlambat':belum+' belum diisi hari ini'):'lengkap'
  // kpis[0].aria: tambah (stale.length?', '+stale.length+' terlambat':'')
  // kpis[3] POC: sub pocToday?'pcs':'belum diisi hari ini'
```

**(e) Peringatan keterlambatan Beranda.** Di `alertsData()` (2142) sesudah push `missing` tambah kind baru; `berandaAlerts()` memasukkannya ke urutan tampil (sebelumnya `missing` sengaja disaring — yang disaring tetap `missing` biasa, yang tampil hanya `stale`):

```js
  var staleMeters=DATA.meters.filter(function(m){
    if(DATA.utility.some(function(r){return r.meter_id===m.id&&r.date===td}))return false;
    var l=lastOfMeter(m.id);return !l||ageDays(l.date)>=2});
  if(staleMeters.length)out.push({kind:'stale',icon:'triangle',cls:'cat-warn',
    title:staleMeters.length+' meter terlambat diisi',
    meta:staleMeters.map(function(m){var l=lastOfMeter(m.id);
      return meterLabel(m.id,m.name)+(l?' (terakhir '+tglShort(l.date)+', '+ageLabel(l.date)+')':' (belum pernah ada data)')}).join(', '),
    go:'utility-input'});
```
```js
function berandaAlerts(list){
  var order={stale:0,over:1,suspect:2,cal:3};
  return list.filter(function(a){return a.kind in order})
    .sort(function(a,b){return order[a.kind]-order[b.kind]}).slice(0,2);
}
```

Lonceng (`#bellDot`) otomatis ikut karena menghitung `alertsData()` utuh (2177) — jumlah notifikasi = jumlah peringatan, sesuai gerbang Fase 1.

### 4.3 M1 — Sapaan WITA (`renderBeranda` 2317–2321)

Ganti dua baris pertama fungsi:

```js
function renderBeranda(){
  var td=today(),h=witaParts().hour;
  var salam=h<11?'Selamat pagi':(h<15?'Selamat siang':(h<19?'Selamat sore':'Selamat malam'));
```

Batas persis permintaan: 00–10 pagi, 11–14 siang, 15–18 sore, 19–23 malam. `crumbDate` existing memakai `HARI[d.getDay()]` dari perangkat — ganti `d` menjadi `parseD(td)` agar hari mengikuti tanggal WITA: `$('crumbDate').textContent=HARI[parseD(td).getDay()]+', '+tgl(td);` dan hapus `var d=new Date()`.

### 4.4 M3 — POC negatif terblokir sebaris + masuk Input cepat

**(a) Markup form POC (1397–1408):** label + legenda sama seperti H3, hint menjadi daerah pesan:

```html
<div class="field"><label for="pdate">Tanggal <span class="req" aria-hidden="true">*</span></label><input id="pdate" type="date" aria-required="true"></div>
<div class="field"><label for="pcs">Hasil produksi, pcs <span class="req" aria-hidden="true">*</span></label>
  <input id="pcs" type="text" inputmode="numeric" autocomplete="off" placeholder="Jumlah pcs hari ini" aria-required="true" aria-describedby="pcsHint"></div>
<div class="field full"><label for="weight">Berat per pcs, kg (boleh dikosongkan)</label>
  <input id="weight" type="text" inputmode="decimal" autocomplete="off" placeholder="Boleh dikosongkan" aria-describedby="pcsHint"></div>
<p class="req-legend"><span class="req" aria-hidden="true">*</span> wajib diisi.</p>
<p class="info-line" id="pcsHint" aria-live="polite"></p>
```

**(b) Validasi sebaris.** Ganti handler `input` `#pcs` (2659) dan tambah pendengar `#weight`/`#pdate`:

```js
function pocValidate(){
  var raw=$('pcs').value.trim(),pcs=parseID(raw,true);
  var wRaw=$('weight').value.trim(),w=wRaw?parseID(wRaw):null;
  var hint=$('pcsHint'),salahPcs=false,salahW=false,msg='';
  if(raw&&(!isFinite(pcs)||pcs<=0||Math.floor(pcs)!==pcs)){
    salahPcs=true;msg='Hasil produksi harus bilangan bulat lebih dari 0 pcs. Periksa angka hasil produksi hari ini.'}
  if(wRaw&&(!isFinite(w)||w<=0)){
    salahW=true;if(!msg)msg='Berat per pcs harus lebih dari 0 kg, atau kosongkan.'}
  if(salahPcs)$('pcs').setAttribute('aria-invalid','true');else $('pcs').removeAttribute('aria-invalid');
  if(salahW)$('weight').setAttribute('aria-invalid','true');else $('weight').removeAttribute('aria-invalid');
  hint.textContent=msg||(isFinite(pcs)&&pcs>0?('Terbaca: '+num(pcs)+' pcs'):'');
  hint.className='info-line'+(msg?' stale-note':'');
  var sb=$('savePBtn');if(sb)sb.disabled=salahPcs||salahW||!raw;
  return !(salahPcs||salahW);
}
['pcs','weight'].forEach(function(id){$(id).addEventListener('input',pocValidate)});
```

Panggil `pocValidate()` sekali saat init (sesudah `restoreDraft()` 3103) agar draft negatif lama langsung terblokir, dan di awal handler submit `#pocForm` (2660) sebagai blokir keras: `if(!pocValidate()){showMsg('pMsg','Periksa isian POC yang ditandai.','warn');return}` — pemeriksaan existing 2663–2665 dipertahankan sebagai lapis kedua. Sesudah simpan sukses dan field dikosongkan (2669), panggil `pocValidate()` agar tombol kembali nonaktif sampai isian baru.

Catatan: `#savePBtn` nonaktif saat `#pcs` kosong adalah perubahan perilaku yang disengaja (sebelumnya klik → pesan). Pesan tetap tersedia lewat hint begitu pengguna mengetik.

**(c) POC di Input cepat (`openQuick` 1858).** Sisipkan sesudah baris utility (1861), sebelum sparepart:

```js
  if(canInput())btns+=qb('poc','factory','cat-poc','Input POC','Hasil produksi hari ini, pcs');
```

Fokus sesudah navigasi: handler klik existing memfokus input pertama layar aktif (= `#pdate`). Tambah kasus khusus sejajar `stockin` (1869):

```js
      if(t==='poc'){go('poc');setTimeout(function(){var f=$('pcs');if(f)f.focus()},150);return}
```

Ikon `factory` dan kelas `cat-poc` sudah ada (1830, 1827) — tidak ada aset baru. Peran tanpa `canInput()` tidak melihat tombol POC, konsisten dengan kartu form POC yang disembunyikan di `setLoggedIn()` 1958.


### 4.5 H6 — Layar paksa ganti sandi + lupa sandi di login

Prinsip: pengguna `must_change` tidak pernah melihat aplikasi sebelum sandi diganti — bukan dialog di atas aplikasi. Tidak ada jalur sandi mandiri lewat email (backend tidak punya), jadi lupa sandi diarahkan jujur ke reset Administrator (fitur existing `data-reset` 2844, endpoint `/api/users/{username}/reset-password`).

**(a) Markup layar baru.** Tempel sesudah `</div>` penutup `#loginScreen` (1284), sebelum `<div class="app shell">`:

```html
<div class="login-screen" id="forcePwScreen" hidden>
  <div class="login-wrap">
    <img class="logo-img login-logo" src="/assets/icons/logo-login.png" alt="ESS — Engineering Smart System" width="880" height="446">
    <section class="login-card" aria-labelledby="forcePwTitle">
      <h2 id="forcePwTitle">Wajib ganti kata sandi</h2>
      <p class="sub">Ini login pertama dengan kata sandi awal dari Administrator. Buat kata sandi baru Anda sendiri, minimal 10 karakter, untuk melanjutkan.</p>
      <form id="forcePwForm" novalidate>
        <div class="field"><label for="fpOld">Kata sandi awal</label>
          <input id="fpOld" type="password" autocomplete="current-password"></div>
        <div class="field"><label for="fpNew">Kata sandi baru</label>
          <input id="fpNew" type="password" autocomplete="new-password" placeholder="Minimal 10 karakter" aria-describedby="fpHint"></div>
        <div class="field"><label for="fpNew2">Ulangi kata sandi baru</label>
          <input id="fpNew2" type="password" autocomplete="new-password" placeholder="Ketik ulang kata sandi baru"></div>
        <p class="hint" id="fpHint">Kata sandi baru tidak boleh sama dengan kata sandi awal.</p>
        <button class="btn block" id="forcePwBtn" type="submit">Simpan kata sandi baru</button>
        <div class="msg" id="forcePwMsg" role="alert"></div>
      </form>
    </section>
  </div>
</div>
```

CSS pendamping (sesudah aturan `.login-screen` existing): `#forcePwScreen[hidden]{display:none}` — pastikan atribut `hidden` menang atas display `.login-screen`; bila `.login-screen` existing sudah menghormati `[hidden]`, baris ini tidak perlu (integrator cek sekali).

**(b) Logika.** Ganti isi `forceChangePassword()` 2811–2828 seluruhnya (nama fungsi dipertahankan agar pemanggil 2499 & 3106 tidak berubah):

```js
function forceChangePassword(oldPw){
  document.body.classList.remove('logged');
  $('forcePwScreen').hidden=false;
  $('fpOld').value=oldPw||'';
  hideMsg('forcePwMsg');
  setTimeout(function(){var f=oldPw?$('fpNew'):$('fpOld');if(f)f.focus()},60);
}
$('forcePwForm').addEventListener('submit',async function(ev){
  ev.preventDefault();hideMsg('forcePwMsg');
  var np=$('fpNew').value;
  if(np.length<10){showMsg('forcePwMsg','Kata sandi baru minimal 10 karakter.','warn');$('fpNew').focus();return}
  if(np!==$('fpNew2').value){showMsg('forcePwMsg','Ulangi kata sandi baru tidak sama.','warn');$('fpNew2').focus();return}
  if(np===$('fpOld').value){showMsg('forcePwMsg','Kata sandi baru tidak boleh sama dengan kata sandi awal.','warn');$('fpNew').focus();return}
  try{await busy('forcepw',$('forcePwBtn'),'Menyimpan…',async function(){
    await api('/api/change-password','POST',{old_password:$('fpOld').value,new_password:np});
    ME.must_change=false;localStorage.setItem('ess_me',JSON.stringify(ME));
    $('fpOld').value='';$('fpNew').value='';$('fpNew2').value='';
    $('forcePwScreen').hidden=true;setLoggedIn(true);
    await loadAll();go('beranda');
    showMsg('homeMsg','Kata sandi berhasil diganti. Selamat datang, '+(ME.name||ME.username)+'.','ok')});
  }catch(e){showMsg('forcePwMsg',humanErr(e),'err')}});
```

Dua penyesuaian pemanggil wajib:
- Handler login 2498: `setLoggedIn(true)` hanya bila tidak wajib ganti — menjadi `if(ME.must_change){forceChangePassword(oldPw)}else{setLoggedIn(true);await loadAll();go('beranda')}`.
- Init 3104–3108: bila `ME.must_change`, jangan `setLoggedIn(true)`/`go()` dulu — menjadi `if(ME.must_change){forceChangePassword('')}else{setLoggedIn(true);go(...);loadAll()...}` mempertahankan cabang existing lain.

`changePasswordDialog()` 2796 (ganti sandi sukarela dari profil) tidak diubah. Dialog `#dlg` tidak lagi dipakai untuk paksa — Esc tidak relevan karena tidak ada dialog, dan aplikasi tidak ter-render sebagai `logged` di belakang layar.

**(c) Lupa kata sandi di login.** Di `#loginForm` sesudah `#loginBtn` (1280), sebelum `#loginMsg`:

```html
<button class="link" type="button" id="forgotBtn" aria-expanded="false" aria-controls="forgotPanel">Lupa kata sandi?</button>
<div id="forgotPanel" hidden>
  <p class="hint">Kata sandi direset oleh Administrator. Sampaikan NIK Anda kepada Administrator, lalu masuk dengan kata sandi baru dari beliau. Kata sandi baru wajib diganti lagi saat login pertama.</p>
</div>
```
```js
$('forgotBtn').addEventListener('click',function(){
  var p=$('forgotPanel'),buka=p.hidden;
  p.hidden=!buka;$('forgotBtn').setAttribute('aria-expanded',String(buka));
});
```

Tanpa animasi buka/tutup (aksi sesekali, tetapi panel teks sederhana — instan lebih jujur dan bebas gerak). Bila login gagal karena sandi salah, pesan existing `humanErr` tetap; integrator boleh membuka panel otomatis pada kegagalan pertama — opsional, bukan syarat gerbang.

## 5. Urutan integrasi & dependensi

1. 4.0 helper + CSS → 4.3 M1 (kecil, membuktikan `witaParts`) → 4.1 H3 → 4.4 M3 → 4.2 H4 → 4.5 H6.
2. Dependensi backend (di luar spec ini, jangan dikarang di klien): penolakan server untuk meter mundur & POC ≤0 (gerbang Fase 1 menuntut klien+server), penerimaan field `time` pada `/api/utility/batch`, dan penegakan `must_change` di server (existing 406 `wajib ganti kata sandi awal dulu` — verifikasi cakupannya).
3. Tidak ada perubahan token warna, font, ikon, atau struktur navigasi. Kelas baru hanya `.calc`, `.calc.bad`, `.req-legend`, `.stale-note` memakai token existing.
4. `main.go` tidak diubah oleh spec ini; integrator menempel, lalu `gofmt` tidak relevan untuk isi raw string — periksa tidak ada backtick/`${}` yang ikut tertempel.

## 6. Uji penerimaan (bukti untuk gerbang 1)

Jalankan di staging, lebar 390px + desktop, catat screenshot tiap baris:

| # | Skenario | Lulus bila |
|---|---|---|
| H3-1 | Input WBP lebih kecil dari sebelumnya | Pesan sebaris menyebut nilai+tanggal sebelumnya + cara perbaiki; Simpan & Pratinjau nonaktif; `aria-invalid="true"` |
| H3-2 | Perbaiki angka menjadi ≥ sebelumnya | Pesan berubah jadi rumus `(baru − lama) × 1.000 = … kWh`; tombol aktif lagi |
| H3-3 | Gas/Solar diisi negatif atau huruf | Terblokir sebaris sama seperti H3-1 |
| H3-4 | Enter paksa saat ada angka mundur (tombol nonaktif dilewati via DevTools) | Submit tertolak, fokus ke field salah, tidak ada request batch terkirim |
| H3-5 | Buka form, tunggu 2 menit, simpan | `#utime` = jam WITA saat dibuka, lalu terstempel ulang saat kirim |
| H3-6 | Lihat form kosong | Placeholder berupa petunjuk teks (bukan `0,00`), legenda `* wajib diisi` tampil |
| H4-1 | Meter tanpa data hari ini, terakhir kemarin | Kartu: pill `Belum diisi hari ini`, meta `Data terakhir <tgl> (kemarin)`; tanpa peringatan Beranda |
| H4-2 | Meter terakhir ≥2 hari lalu / belum pernah | Pill `Terlambat`; Beranda menampilkan peringatan keterlambatan; jumlah lonceng = jumlah peringatan |
| H4-3 | Semua meter terisi hari ini | Kartu menampilkan `Data terakhir <tgl> (hari ini)`; tidak ada peringatan stale |
| H4-4 | Sapu label Beranda+Monitoring | Hanya ejaan kamus §4.2(a); Solar `Liter`, Air `Air PDAM`, Gas `Gas LPG`, `WBP/LWBP` utuh |
| M1-1 | Jam perangkat disetel zona lain / jam 10:59 & 11:00 WITA | Sapaan mengikuti WITA; 10:59 pagi, 11:00 siang, 15:00 sore, 19:00 malam |
| M3-1 | POC `-5`, `0`, `12,5` | Simpan nonaktif + pesan cara perbaiki; tidak ada request terkirim |
| M3-2 | POC valid, lalu Input cepat | Simpan aktif; Input cepat memuat Input POC (peran penginput), ketuk → layar POC fokus di `#pcs` |
| H6-1 | Login akun kata sandi awal | Layar penuh Wajib ganti kata sandi; aplikasi tidak tampil; Esc tidak melewati; reload tetap di layar itu |
| H6-2 | Sandi baru <10 / tidak sama / sama dengan awal | Pesan spesifik + fokus ke field salah; belum masuk aplikasi |
| H6-3 | Ganti sandi berhasil | Masuk Beranda, pesan selamat datang, login berikutnya normal |
| H6-4 | Ketuk Lupa kata sandi di login | Panel reset Administrator tampil, `aria-expanded` berubah |
| A11y | Tab menyeluruh form utility+POC+login; `prefers-reduced-motion` aktif | Urutan fokus logis, fokus terlihat, tidak ada animasi validasi, perilaku sama |

## 7. Risiko & yang belum terverifikasi

- **Belum dijalankan di browser.** Spec ini hasil baca kode + grep; snippet belum ditempel/dieksekusi. Integrator wajib menjalankan §6 di staging sebelum deploy (gerbang UI owner: screenshot 390px dilihat + uji fungsi nyata).
- **`today()` menjadi WITA** berdampak ke semua layar (riwayat, laporan, batas tanggal). Benar secara domain plant, tetapi uji regresi tanggal di sekitar tengah malam wajib.
- **Field `time` pada batch** belum dipastikan diterima backend; jangan tempel bagian payload sebelum spec backend mengonfirmasi.
- **`hidden` vs `.login-screen`** perlu cek satu baris CSS existing agar layar H6 tidak tampil sekilas saat muat.
- **Ambang Terlambat ≥2 hari** adalah keputusan spec ini dari bunyi gerbang "data >1 hari peringatan"; bila owner menghendaki peringatan sejak belum diisi hari ini pada jam tertentu, ubah satu konstanta di tiga tempat (`renderUtility`, `renderUtilBoxes`, `alertsData`/`renderKpis`) — pertimbangkan mengekstrak `isStale(mid)` saat integrasi agar tidak divergen.
- **POC kosong menonaktifkan Simpan** mengubah kebiasaan klik-lalu-pesan; disengaja demi blokir sebaris, pantau keluhan operator.
- Di luar cakupan Fase 1 (jangan diselipkan): rombak visual, animasi baru, CM/PM/WO, perubahan rumus tarif/faktor.
