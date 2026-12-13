import re
s = open('main.go').read()

def rep(old, new, cnt=1):
    global s
    assert old in s, 'NOT FOUND: ' + old[:120]
    s = s.replace(old, new, cnt)

# CSS v1.11 sebelum </style>; hapus CSS label tersembunyi sparkline lama
rep('.cost-sparkcol .spark-label:first-child{display:none}\n', '')
css = open('qa/sparepart-laporan/css-v1110.txt').read()
rep('</style>', css + '</style>')

# Kartu: pill tidak turun baris
rep('.costhead{display:flex;align-items:center;gap:10px;min-height:36px;margin-bottom:14px}',
    '.costhead{display:flex;align-items:center;gap:10px;min-height:36px;margin-bottom:14px;flex-wrap:nowrap}')

# HTML Laporan baru
start = s.index('      <section class="screen" data-screen="laporan">')
end = s.index('      <section class="screen" data-screen="kalibrasi">')
html = open('qa/sparepart-laporan/laporan-html-snippet.txt').read()
s = s[:start] + html + s[end:]

# renderCost baru
start = s.index('function renderCost(pend){')
end = s.index('function renderUtilBoxes(){')
s = s[:start] + open('qa/sparepart-laporan/rendercost-snippet.txt').read() + s[end:]

# renderRoleHome baru (Laporan); batas sampai renderBeranda
start = s.index('function renderRoleHome(){')
end = s.index('function renderBeranda(){')
s = s[:start] + open('qa/sparepart-laporan/laporan-js-snippet.txt').read() + s[end:]

# renderReport7 -> wrapper rincian (Ringkasan 7 hari dihapus dari Laporan)
start = s.index('var REPORT7=[],histLimit=')
end = s.index('function issueStatusLabel(r){')
s = s[:start] + """var histLimit={u:6,p:20,s:20};
function renderReport7(){ if(lapPayload)renderLapRincian(); }
""" + s[end:]

# renderRepSections -> rincian bulan terpilih
start = s.index('function renderRepSections(){')
end = s.index('/* Impor stok tim sparepart:')
s = s[:start] + """function renderRepSections(){ if(lapPayload)renderLapRincian(); else renderRoleHome(); }

""" + s[end:]

# Tab rincian listener menggantikan repTabs lama
start = s.index("Array.prototype.forEach.call(document.querySelectorAll('#repTabs button'),function(b){\n  b.addEventListener")
end = s.index('\n\n\n\n/* ===== DISIMPAN', start)
s = s[:start] + """Array.prototype.forEach.call(document.querySelectorAll('#rincianTabs button'),function(b){
  b.addEventListener('click',function(){setRincian(b.getAttribute('data-rincian'),true)})});
if($('lapMonth'))$('lapMonth').addEventListener('change',function(){
  lapMonthSel=$('lapMonth').value||today().slice(0,7);lapDirty=true;
  setUrlState('laporan',{bulan:lapMonthSel===today().slice(0,7)?null:lapMonthSel},true);
  renderRoleHome();
});""" + s[end:]

# URL state laporan
rep("laporan:{tab:['ringkasan','utility','poc','sparepart'],periode:['harian','bulanan'],tanggal:'date',bulan:'month'},",
    "laporan:{tab:['ringkasan','utility','poc','sparepart'],rincian:['harian','poc','sparepart'],tanggal:'date',bulan:'month'},")
rep("laporan:{tab:'ringkasan',periode:'harian'},", "laporan:{},")
start = s.index("  if(route==='laporan'){")
end = s.index("  if(route==='sparepart'){", start)
s = s[:start] + """  if(route==='laporan'){
    var rtab=params.rincian||({utility:'harian',poc:'poc',sparepart:'sparepart'}[params.tab]||'harian');
    setRincian(rtab,false);
    if(params.tanggal&&$('expDate'))$('expDate').value=params.tanggal;
    lapMonthSel=params.bulan||'';
    if(ME)renderRoleHome();
  }
""" + s[end:]

# Export: bulan tampil untuk bulanan, tanggal rincian untuk harian
start = s.index('/* --- Export laporan --- */')
end = s.index('enhanceDateTime();', start)
s = s[:start] + """/* --- Export laporan: bulanan = bulan yang sedang ditampilkan --- */
async function exportReport(format,btn,period){
  hideMsg('expMsg');
  var date=$('expDate')?$('expDate').value:'';
  var month=lapMonthSel||today().slice(0,7);
  if(period==='daily'&&!date){showMsg('expMsg','Tanggal laporan wajib dipilih.','warn');return}
  var label={csv:'CSV',xlsx:'Excel',pdf:'PDF'}[format];
  try{await busy('exp'+format+period,btn,'Menyiapkan…',async function(){
    var qs='period='+period+'&format='+format+(period==='daily'?'&date='+date:'&month='+month);
    var r=await fetch('/api/export/report?'+qs,{headers:{'Authorization':'Bearer '+T}});
    if(r.status===401)sessionExpired();
    if(!r.ok){var j=null;try{j=await r.json()}catch(e){}
      var er=new Error((j&&j.error)||('Laporan tidak bisa dibuat ('+r.status+')'));er.status=r.status;throw er}
    var name=(period==='daily'?'laporan-harian-'+date:'laporan-bulanan-'+month)+'.'+format;
    var cd=r.headers.get('content-disposition')||'',m=cd.match(/filename="?([^";]+)"?/);
    if(m)name=m[1];
    downloadBlob(await r.blob(),name);
    showMsg('expMsg','Laporan '+label+' terunduh: '+name+'.','ok');
  })}catch(e){showMsg('expMsg',featureMissing(e,'Unduh laporan '+label),'err')}
}
$('expCsv').addEventListener('click',function(){exportReport('csv',this,'monthly')});
$('expXlsx').addEventListener('click',function(){exportReport('xlsx',this,'monthly')});
$('expPdf').addEventListener('click',function(){exportReport('pdf',this,'monthly')});
$('expDailyCsv').addEventListener('click',function(){exportReport('csv',this,'daily')});
$('expDailyXlsx').addEventListener('click',function(){exportReport('xlsx',this,'daily')});
$('expDailyPdf').addEventListener('click',function(){exportReport('pdf',this,'daily')});
function setPrintMeta(){
  var el=$('printMeta');if(!el)return;
  var txt='Dicetak '+tgl(today())+', '+(ME?roleName(ME.role):'');
  if(lapPayload)txt+=' · '+(lapPayload.basis_label||'')+' '+((lapPayload.completeness||{}).strip||'');
  el.textContent=txt;
}
$('printBtn').addEventListener('click',function(){setPrintMeta();window.print()});
window.addEventListener('beforeprint',setPrintMeta);

""" + s[end:]
rep("$('expMonth').value=today().slice(0,7);$('expMonth').max=today().slice(0,7);\n", "")
rep("""if($('expMonth'))$('expMonth').addEventListener('change',function(){
  setUrlState('laporan',{bulan:$('expMonth').value||null},true)});
""", "")

# loadAll: tandai laporan kotor agar payload dimuat ulang sesudah data berubah
rep('  DATA.overview=null;', '  DATA.overview=null;lapDirty=true;')

# barChart: emas hanya hari ini sungguhan (bukan hari terakhir rentang lampau)
rep('var v=totals[k],h=v==null?0:Math.max(2,(v/max)*(base-top)),x=left+i*slot+(slot-bw)/2,isToday=i===n-1,cx=left+i*slot+slot/2;',
    'var v=totals[k],h=v==null?0:Math.max(2,(v/max)*(base-top)),x=left+i*slot+(slot-bw)/2,isToday=k===today(),cx=left+i*slot+slot/2;')
rep("var tab=isToday?'0':'-1';", "var tab=(isToday||i===n-1)?'0':'-1';")
rep("+(kosong?', '+kosong+' hari belum diisi':'')+'. Emas adalah hari ini.';",
    "+(kosong?', '+kosong+' hari belum diisi':'')+(days.indexOf(today())>-1?'. Emas adalah hari ini.':'.');")
rep("+(kosong?'. Tanda — adalah hari belum diisi':'')+'. Emas adalah hari ini.'};",
    "+(kosong?'. Tanda — adalah hari belum diisi':'')+(days.indexOf(today())>-1?'. Emas adalah hari ini.':'.')};")
# label sumbu barChart sebulan: tampilkan tiap 5 hari + terakhir
rep('var d=parseD(k),showLabel=n<=7||i%2===0||isToday;',
    'var d=parseD(k),showLabel=n<=7||(n<=16?i%2===0:(i%5===0||i===n-1))||isToday;')

# Rasio POC ringkasan + rincian lama: Solar tidak menggugurkan
rep("var lengkap=rowsT.length>=DATA.meters.length&&DATA.meters.length>0;",
    "var lengkap=[1,2,4,5].every(function(id){return rowsT.some(function(x){return x.meter_id===id})});")
rep("'— (baru '+rowsT.length+' dari '+DATA.meters.length+' meter tercatat hari ini)'",
    "'— (meter aliran + LPG belum lengkap hari ini; Solar tidak menggugurkan)'")

# Hero per role berbasis data nyata (hapus kalimat generik owner 22:48)
rep('<p class="hero-sub" id="heroSub">Ini keadaan plant Banjarmasin hari ini.</p>',
    '<p class="hero-sub" id="heroSub">Periksa yang belum tercatat hari ini.</p>')
rep("  var hs=$('heroSub');if(hs)hs.textContent='Ini keadaan plant Banjarmasin hari ini.';",
    """  var hs=$('heroSub');
  if(hs){
    var pocToday=DATA.poc.some(function(x){return x.date===td});
    var belumMeter=allIds.length-nToday;
    var habisStok=DATA.materials.filter(function(m){return !m.inactive&&isHabis(m)}).length;
    var roleHero=ME?ME.role:'';
    if(roleHero==='sparepart'){
      hs.textContent=pend.length?(pend.length+' permintaan pemakaian menunggu persetujuan Anda.')
        :(habisStok?('Tidak ada antrean persetujuan. '+habisStok+' material stok habis perlu barang masuk.')
          :'Tidak ada antrean persetujuan dan tidak ada stok habis.');
    }else if(roleHero==='management'){
      var ov=DATA.overview;
      hs.textContent=(ov&&ov.cost_per_1000pcs!=null)
        ?('Biaya per 1.000 pcs bulan ini '+rp(ov.cost_per_1000pcs)+' ('+(ov.ratio_days_used||0)+' hari lengkap). Penggerak dan kelengkapannya di Laporan.')
        :(belumMeter?('Utility hari ini baru '+nToday+' dari '+allIds.length+' meter tercatat. Bacaan bulan ini ada di Laporan.')
          :'Utility hari ini lengkap. Bacaan bulan ini ada di Laporan.');
    }else if(belumMeter>0){
      hs.textContent=belumMeter+' meter utility belum diisi hari ini. Mulai dari tombol Input.';
    }else if(!pocToday){
      hs.textContent='Utility hari ini lengkap. POC hari ini belum diisi.';
    }else if(pend.length){
      hs.textContent='Utility dan POC hari ini tercatat. '+pend.length+' permintaan pemakaian menunggu persetujuan.';
    }else{
      hs.textContent='Utility dan POC hari ini tercatat, tidak ada antrean persetujuan.';
    }
  }""")

# --- Audit slop copy: sub duplikat & meta-copy dihapus/diganti info tugas ---
rep('<div class="pagehead"><div><h1>Monitoring</h1><div class="sub">Utility, kalibrasi, dan sparepart dalam satu pandangan. Hanya dibaca — input lewat tombol Input.</div></div></div>',
    '<div class="pagehead"><div><h1>Monitoring</h1><div class="sub">Hanya dibaca. Input lewat tombol Input.</div></div></div>')
rep('<div class="sub">Diagram dulu, detail di tab Utility.</div>',
    '<div class="sub">Tujuh hari terakhir; hari kosong berarti belum diisi.</div>')
rep('<div class="pagehead"><div><h1>POC</h1><div class="sub">Hasil produksi hari ini.</div></div></div>',
    '<div class="pagehead"><div><h1>POC</h1><div class="sub">Pcs produksi per hari, penyebut biaya per 1.000 pcs.</div></div></div>')
rep('<div class="card"><div class="cardhead"><div><h2>Hasil produksi</h2><div class="sub">Hasil produksi hari ini.</div></div></div>',
    '<div class="card"><div class="cardhead"><div><h2>Hasil produksi</h2></div></div>')
rep('<div class="pagehead"><div><h1>Pengguna</h1><div class="sub">Akun masuk memakai NIK.</div></div></div>',
    '<div class="pagehead"><div><h1>Pengguna</h1><div class="sub">Akun per peran; masuk memakai NIK.</div></div></div>')
rep('<div class="card"><div class="cardhead"><div><h2>Daftar pengguna</h2><div class="sub">Akun masuk memakai NIK.</div></div>',
    '<div class="card"><div class="cardhead"><div><h2>Daftar pengguna</h2></div>')
rep('<div class="card"><div class="cardhead"><div><h2>Catatan</h2><div class="sub">Perubahan data dan pengelolaan akun.</div></div>',
    '<div class="card"><div class="cardhead"><div><h2>Catatan</h2><div class="sub">Terbaru di atas.</div></div>')
rep('<div class="card"><div class="cardhead"><div><h2>Angka awal meter</h2><div class="sub">Angka awal meter, anggaran sparepart, dan tarif meter. Perubahan beralasan dan tercatat.</div></div>',
    '<div class="card"><div class="cardhead"><div><h2>Angka awal meter</h2><div class="sub">Perubahan beralasan dan tercatat; tarif berlaku prospektif.</div></div>')

open('main.go', 'w').write(s)
print('frontend patch ok')
