import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE='http://127.0.0.1:18117', PASS='QaStaging111x';
let pass=0,fail=0; const R=[];
const ck=(n,c,x='')=>{c?pass++:fail++;R.push((c?'PASS ':'FAIL ')+n+' '+x);console.log((c?'PASS ':'FAIL ')+n,x)};
const browser=await chromium.launch();
async function ui(user,opts={}){
  const ctx=await browser.newContext({viewport:opts.viewport||{width:390,height:844},
    colorScheme:opts.dark?'dark':'light',reducedMotion:'reduce'});
  const pg=await ctx.newPage(); const errs=[]; pg.on('pageerror',e=>errs.push(String(e)));
  await pg.goto(BASE,{waitUntil:'domcontentloaded'});
  // S27 login tanpa sub
  if(user==='qaadmin'){
    const lt=await pg.evaluate(()=>document.body.innerText);
    ck('S27 login tanpa sub NIK berulang', !/Masuk dengan NIK karyawan/.test(lt));
  }
  await pg.fill('#username',user); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
  await pg.waitForTimeout(1600);
  return {ctx,pg,errs};
}
async function go(pg,hash){await pg.evaluate(h=>{location.hash=h},hash);await pg.waitForTimeout(650);
  return pg.evaluate(()=>document.querySelector('.screen.active')?.innerText||'')}
const TERLARANG=/H\+1|s\.d\. kemarin|Input besok|data induk|belum diatur owner|approved_by|pola laporan ORS|Buffer stock|prospektif|bawaan Excel|tarif bawaan ORS|Good Issue ORS|Diminta ORS|persetujuan tidak tercatat|Filter Data|Utility Group|Export to|Daily Utility Report|Weekly .* Report|Monthly .* Report|Budget belum diatur|Target belum diatur|Perlu dilihat|Meter terisi 0\/5|hari ini belum diisi|POC hari ini belum/;
const ROUTES=['beranda','monitoring','utility-input','utility-riwayat','poc','sparepart','sparepart-input','sparepart-pakai','sparepart-riwayat','sparepart-baru','peringatan','laporan','kalibrasi','pengguna','import','pengaturan','audit'];
for(const user of ['qaadmin','qaoperator']){
  const {ctx,pg,errs}=await ui(user);
  for(const r of ROUTES){
    const txt=await go(pg,'#'+r);
    ck(`${user} #${r}: istilah terlarang nol`, !TERLARANG.test(txt), (txt.match(TERLARANG)||[])[0]||'');
    const ov=await pg.evaluate(()=>document.documentElement.scrollWidth-window.innerWidth);
    if(ov>0) ck(`${user} #${r}: overflow`, false, 'overflow='+ov);
  }
  ck(`${user}: tanpa pageerror semua rute`, errs.length===0, errs.join('|'));
  await ctx.close();
}
// Detail per temuan (operator + admin)
{
  const {ctx,pg}=await ui('qaoperator');
  let txt=await go(pg,'#beranda');
  const ubox=await pg.evaluate(()=>[...document.querySelectorAll('.ubox')].map(b=>b.innerText.replace(/\n/g,' | ')));
  ck('S4 angka besar —, sub terakhir+nilai', ubox.every(t=>/\| — \|/.test(t))&&ubox.some(t=>/Solar/.test(t)&&/13 Des/.test(t)&&/22,05 Liter/.test(t)), ubox.join(' ;; '));
  ck('S6 antrean tanpa pill/kode, judul Peringatan', await pg.evaluate(()=>{
    const card=document.querySelector('#alertCard');
    return card.querySelector('h2').innerText==='Peringatan'&&!card.querySelector('.pill')&&!/AUP-/.test(card.innerText)&&!/perlu perhatian/.test(card.innerText)}));
  ck('S7 Biaya: pill anggaran sekali, tanpa ring, tanpa Menunggu 0', await pg.evaluate(()=>{
    const c=document.querySelector('#costBody').closest('.card');
    return (c.innerText.match(/Anggaran belum diatur/g)||[]).length===1&&!c.querySelector('.ring')&&!/Menunggu\s*\n?0 permintaan/.test(c.innerText)}),
    await pg.evaluate(()=>document.querySelector('#costBody').innerText.replace(/\n/g,' | ')));
  ck('S20 KPI tanpa aman/kosong, kalibrasi 8 lewat', await pg.evaluate(()=>{
    const k=document.querySelector('#kpiRow').innerText; return !/✓ aman|✓ kosong|▲/.test(k)&&/Kalibrasi\s*\n8\s*\nlewat jadwal/.test(k)}),
    await pg.evaluate(()=>document.querySelector('#kpiRow').innerText.replace(/\n/g,' | ')));
  // S5 input Solar opsional
  txt=await go(pg,'#utility-input');
  ck('S5 Solar tanpa *, placeholder opsional, badge tersembunyi', await pg.evaluate(()=>{
    const inp=document.querySelector('#u_3'),lab=document.querySelector('label[for="u_3"]');
    const badge=document.querySelector('#ubadge_4');
    return inp&&!inp.hasAttribute('aria-required')&&!/\*/.test(lab.innerText)
      &&inp.placeholder==='Isi bila ada pemakaian'&&badge.hidden===true}),
    await pg.evaluate(()=>document.querySelector('#ufield_3')?.innerText.replace(/\n/g,' | ')||''));
  ck('S5 banner dobel ringkas', /Solar 13 Des 2026 sudah tercatat — koreksi lewat Riwayat Utility/.test(txt), txt.slice(0,300));
  // S8 monitoring ringkasan
  txt=await go(pg,'#monitoring');
  ck('S8 tile kemarin, tanpa Perlu dilihat/caption', /Biaya utility kemarin/.test(txt)&&/Meter terisi kemarin/.test(txt)&&!/Perlu dilihat/.test(txt)
    &&await pg.evaluate(()=>!document.querySelector('#monRingCaption')?.innerText), txt.slice(0,400));
  await pg.locator('#monTabs button[data-mon="sparepart"]').click(); await pg.waitForTimeout(600);
  txt=await pg.evaluate(()=>document.querySelector('.screen.active').innerText);
  ck('S21 monitoring sparepart tanpa tile ulang/sering diganti', !/sering diganti/.test(txt)&&await pg.evaluate(()=>document.querySelector('#monSpareSum').hidden), txt.slice(0,300));
  // S19 riwayat
  txt=await go(pg,'#sparepart-riwayat');
  ck('S19 riwayat pemakaian tanpa pill Tercatat/ORS', !/\bTercatat\b/.test(txt)&&!/ORS/.test(txt));
  txt=await go(pg,'#utility-riwayat');
  ck('S19 riwayat utility tanpa pill Normal', await pg.evaluate(()=>
    ![...document.querySelectorAll('#uHistory .pill')].some(p=>p.innerText==='Normal')));
  txt=await go(pg,'#poc');
  ck('S22 POC tanpa — ton berulang', await pg.evaluate(()=>
    ![...document.querySelectorAll('#pHistory .amt')].some(a=>a.innerText.trim()==='—')));
  // S28 input cepat
  await pg.evaluate(()=>{document.querySelector('#quickBtn')?.click()}); await pg.waitForTimeout(500);
  const sheet=await pg.evaluate(()=>document.querySelector('#sheetRoot')?.innerText||'');
  ck('S28 input cepat tanpa sub pengulang', !/Listrik, air, gas|Hasil produksi hari ini|Permintaan Gudang|Tanpa kode material/.test(sheet), sheet.replace(/\n/g,' | '));
  await pg.keyboard.press('Escape');
  // S12 sheet lainnya eyebrow sentence case (CSS)
  await pg.evaluate(()=>{document.querySelector('#moreBtn')?.click()}); await pg.waitForTimeout(500);
  ck('S12 grup sheet bukan uppercase', await pg.evaluate(()=>{
    const g=document.querySelector('#sheetRoot .group'); if(!g)return false;
    return getComputedStyle(g).textTransform!=='uppercase'}));
  await pg.keyboard.press('Escape');
  await ctx.close();
}
{
  const {ctx,pg}=await ui('qaadmin');
  let txt=await go(pg,'#sparepart');
  ck('S10 Gudang 4000 sekali, sel —, tanpa manual kelas', (txt.match(/Gudang 4000/g)||[]).length===1
    &&!/Kelas otomatis dari/.test(txt)&&await pg.evaluate(()=>
      ![...document.querySelectorAll('#stockTable td')].some(td=>/belum diatur|belum ditetapkan/.test(td.innerText))),
    'gudang='+(txt.match(/Gudang 4000/g)||[]).length);
  txt=await go(pg,'#kalibrasi');
  ck('S11 kalibrasi tanpa data induk', !/data induk/.test(txt));
  txt=await go(pg,'#laporan');
  ck('S14/S15/S24 laporan Indonesia, target sekali', /Laporan Utility Harian/.test(txt)&&/Grup utility/.test(txt)
    &&/Ekspor Excel/.test(txt)&&/Target belum ditetapkan/.test(txt)&&!/owner/.test(txt), txt.slice(0,300));
  txt=await go(pg,'#import');
  ck('S17 impor ringkas, penyetuju wajib', /penyetuju wajib/.test(txt)&&/Maksimal 10 MB\./.test(txt)
    &&!/Pratinjau dulu, data masuk|Nama kolom di berkas/.test(txt));
  txt=await go(pg,'#pengaturan');
  ck('S18 pengaturan tanpa asal-usul/prospektif', !/Excel|ORS|prospektif|histori tidak dihitung|biaya lama tidak/.test(txt), txt.slice(0,300));
  txt=await go(pg,'#pengguna');
  ck('S13 pengguna penjelasan NIK dihapus', !/Akun per peran|Pengguna masuk dengan NIK|NIK dipakai untuk masuk/.test(txt));
  await ctx.close();
}
await browser.close();
fs.writeFileSync('qa/v116/results-slop.json',JSON.stringify({pass,fail,results:R},null,1));
console.log(`TOTAL ${pass} PASS ${fail} FAIL`);
process.exit(fail?1:0);
