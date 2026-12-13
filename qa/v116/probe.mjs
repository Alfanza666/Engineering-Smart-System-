import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE='http://127.0.0.1:18117', SOLAR='http://127.0.0.1:18118', PASS='QaStaging111x';
let pass=0,fail=0; const R=[];
const ck=(n,c,x='')=>{c?pass++:fail++;R.push((c?'PASS ':'FAIL ')+n+' '+x);console.log((c?'PASS ':'FAIL ')+n,x)};
async function api(base,path,method='GET',token='',body){
  const r=await fetch(base+path,{method,headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},
    body:body!==undefined?JSON.stringify(body):undefined});
  let j=null; try{j=await r.json()}catch(e){}
  return {status:r.status,j};
}
const login=async(base,u)=>(await api(base,'/api/login','POST','',{username:u,password:PASS})).j?.token;

const health=await api(BASE,'/api/health');
ck('health v1.16.0', health.j.version==='v1.16.0', JSON.stringify(health.j));
const users=['qaoperator','qashift','qaspv','qasparepart','qamanagement','qaadmin'];
const tok={}; for(const u of users) tok[u]=await login(BASE,u);
ck('login 6 role', Object.values(tok).every(Boolean));

// Skenario normal (14 Des): kemarin 13 kosong utk non-Solar, Solar terakhir 13
let notif=await api(BASE,'/api/notifications','GET',tok.qaoperator);
let inp=notif.j.items.filter(i=>i.kind==='input_terlambat');
ck('notifikasi: 5 input belum diisi (4 meter+POC), tanpa Solar',
  inp.length===5 && !inp.some(i=>/Solar/.test(i.title)), JSON.stringify(inp.map(i=>i.title)));
ck('notifikasi: judul ringkas tanpa label lama',
  inp.every(i=>!/s\.d\.|H\+1|besok/.test(i.title+i.meta)), JSON.stringify(inp));
let fresh=await api(BASE,'/api/data-freshness','GET',tok.qaoperator);
let solar=fresh.j.items.find(i=>i.meter_id===3);
ck('freshness Solar stale=false, terakhir 2026-12-13', solar.stale===false&&solar.last_date==='2026-12-13', JSON.stringify(solar));
ck('freshness stale_count=5 (Solar tidak dihitung)', fresh.j.stale_count===5, 'stale_count='+fresh.j.stale_count);
let daily=await api(BASE,'/api/report/daily?date=2026-12-14','GET',tok.qaoperator);
ck('laporan harian: peringatan tanpa Solar', !JSON.stringify(daily.j.warnings).includes('Solar'), JSON.stringify(daily.j.warnings));

// Skenario Solar kosong kemarin (terakhir[^0-9]*4 Des), meter lain+POC lengkap 13 Des
const stok=await login(SOLAR,'qaoperator');
notif=await api(SOLAR,'/api/notifications','GET',stok);
inp=notif.j.items.filter(i=>i.kind==='input_terlambat');
ck('Solar kosong kemarin: NOL notifikasi input', inp.length===0, JSON.stringify(notif.j.items.map(i=>i.title)));
fresh=await api(SOLAR,'/api/data-freshness','GET',stok);
solar=fresh.j.items.find(i=>i.meter_id===3);
ck('Solar kosong: stale=false walau terakhir 2026-12-04', solar.stale===false&&solar.last_date==='2026-12-04', JSON.stringify(solar));
ck('Solar kosong: stale_count=0', fresh.j.stale_count===0, 'stale_count='+fresh.j.stale_count);
daily=await api(SOLAR,'/api/report/daily?date=2026-12-13','GET',stok);
ck('Solar kosong: laporan 13 Des tanpa peringatan meter', !(daily.j.warnings||[]).some(w=>/meter/.test(w)), JSON.stringify(daily.j.warnings));

// UI semua role Beranda + label terlarang nol + Solar netral
const browser=await chromium.launch();
async function ui(base,user,opts={}){
  const ctx=await browser.newContext({viewport:opts.viewport||{width:390,height:844},
    colorScheme:opts.dark?'dark':'light',reducedMotion:'reduce'});
  const pg=await ctx.newPage(); const errs=[]; pg.on('pageerror',e=>errs.push(String(e)));
  await pg.goto(base,{waitUntil:'domcontentloaded'});
  await pg.fill('#username',user); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
  await pg.waitForTimeout(1600);
  return {ctx,pg,errs};
}
const TERLARANG=/H\+1|s\.d\. kemarin|Input besok|belum diisi s\.d/;
for(const u of users){
  const {ctx,pg,errs}=await ui(BASE,u);
  const txt=await pg.evaluate(()=>document.body.innerText);
  const ubox=await pg.evaluate(()=>[...document.querySelectorAll('.ubox')].map(b=>b.innerText.replace(/\n/g,' | ')));
  ck(`Beranda ${u}: label lama nol`, !TERLARANG.test(txt));
  ck(`Beranda ${u}: kotak Solar netral terakhir[^0-9]*13 Des`, ubox.some(t=>/Solar/.test(t)&&/22,05/.test(t)&&/terakhir[^0-9]*13 Des/.test(t)&&!/Kosong|Belum|besok/.test(t)), ubox.join(' ;; '));
  ck(`Beranda ${u}: meter lain Kemarin kosong`, ubox.filter(t=>/Kemarin kosong/.test(t)).length===3, ubox.join(' ;; '));
  const kpi=await pg.evaluate(()=>document.querySelector('#kpiRow')?.innerText.replace(/\n/g,' | ')||'');
  if(u!=='qasparepart') ck(`KPI ${u}: 3 kemarin kosong`, /Utility belum diisi/.test(kpi)&&/\b3\b/.test(kpi)&&/kemarin kosong/.test(kpi), kpi);
  const overflow=await pg.evaluate(()=>document.documentElement.scrollWidth-window.innerWidth);
  ck(`Beranda ${u}: overflow 0, tanpa pageerror`, overflow<=0&&errs.length===0, 'overflow='+overflow+' '+errs.join('|'));
  await ctx.close();
}
// Monitoring + input + peringatan operator
{
  const {ctx,pg}=await ui(BASE,'qaoperator');
  await pg.evaluate(()=>{location.hash='#monitoring'}); await pg.waitForTimeout(700);
  await pg.locator('#monTabs button[data-mon="utility"]').click(); await pg.waitForTimeout(500);
  const cards=await pg.evaluate(()=>[...document.querySelectorAll('.mcard')].map(b=>b.innerText.replace(/\n/g,' | ')));
  ck('Monitoring: kartu Solar tanpa pill peringatan', cards.some(t=>/Solar/.test(t)&&/terakhir[^0-9]*13 Des/.test(t)&&!/Kemarin kosong|Belum diisi/.test(t)), cards.join(' ;; '));
  ck('Monitoring: 4 meter lain pill Kemarin kosong', cards.filter(t=>/Kemarin kosong/.test(t)).length===4, cards.join(' ;; '));
  await pg.locator('.mcard[data-meter="3"]').click(); await pg.waitForTimeout(500);
  const trend=await pg.evaluate(()=>document.querySelector('#trendBox')?.innerText||'');
  ck('Monitoring tren Solar: tanpa Belum diisi', !/Belum diisi/.test(trend), trend.slice(0,200));
  await pg.evaluate(()=>{location.hash='#utility-input'}); await pg.waitForTimeout(700);
  const sub=await pg.evaluate(()=>document.querySelector('[data-screen="utility-input"] .sub')?.innerText||'');
  ck('Input Utility: sub ringkas tanpa label lama', !TERLARANG.test(sub)&&/kemarin/.test(sub), sub);
  await pg.evaluate(()=>{location.hash='#peringatan'}); await pg.waitForTimeout(700);
  const txt=await pg.evaluate(()=>document.body.innerText);
  ck('Peringatan: 5 input belum diisi, tanpa Solar/label lama',
    /5 input belum diisi/.test(txt)&&!TERLARANG.test(txt), '');
  await ctx.close();
}
// UI skenario Solar kosong: Beranda KPI 0 + antrean tanpa input + Solar terakhir[^0-9]*4 Des
{
  const {ctx,pg}=await ui(SOLAR,'qaoperator');
  const txt=await pg.evaluate(()=>document.body.innerText);
  const ubox=await pg.evaluate(()=>[...document.querySelectorAll('.ubox')].map(b=>b.innerText.replace(/\n/g,' | ')));
  const kpi=await pg.evaluate(()=>document.querySelector('#kpiRow')?.innerText.replace(/\n/g,' | ')||'');
  ck('Solar kosong UI: kotak Solar netral terakhir[^0-9]*4 Des', ubox.some(t=>/Solar/.test(t)&&/terakhir[^0-9]*4 Des/.test(t)&&!/Kosong|Belum/.test(t)), ubox.join(' ;; '));
  ck('Solar kosong UI: KPI 0 tanpa sub dekoratif', /Utility belum diisi \| 0/.test(kpi)&&!/kemarin lengkap|aman|kosong/.test(kpi), kpi);
  ck('Solar kosong UI: antrean tanpa input belum diisi', !/input belum diisi/.test(txt)&&!TERLARANG.test(txt));
  await ctx.close();
}
// Desktop terang+gelap overflow
for(const dark of [false,true]){
  const {ctx,pg,errs}=await ui(BASE,'qaoperator',{viewport:{width:1280,height:900},dark});
  const overflow=await pg.evaluate(()=>document.documentElement.scrollWidth-window.innerWidth);
  const txt=await pg.evaluate(()=>document.body.innerText);
  ck(`Desktop ${dark?'gelap':'terang'}: overflow 0, label lama nol`, overflow<=0&&!TERLARANG.test(txt)&&errs.length===0,'overflow='+overflow);
  await ctx.close();
}
await browser.close();
fs.writeFileSync('qa/v116/results.json',JSON.stringify({pass,fail,results:R},null,1));
console.log(`TOTAL ${pass} PASS ${fail} FAIL`);
process.exit(fail?1:0);
