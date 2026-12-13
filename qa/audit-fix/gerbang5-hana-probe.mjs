// HANA GERBANG 5 — probe independen hitung-ulang (angka BERBEDA dari probe
// Gerbang 1/2/Fase4) + celah tambahan matriks (M5, restore, H2 nonaktif).
// ESS_BIN=$PWD/ess-go-fase4 node qa/audit-fix/gerbang5-hana-probe.mjs
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn } from 'node:child_process';
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path';
const HERE = path.dirname(new URL(import.meta.url).pathname);
const BIN = process.env.ESS_BIN;
const ADMIN_PW='HanaG5!Admin9', INIT_PW='HanaAwal123!', USER_PW='HanaUji123!Baru9';
const results=[]; const check=(id,n,ok,d='')=>{results.push({id,ok:!!ok});console.log(ok?'PASS':'FAIL',id,n,d?'— '+String(d).slice(0,320):'');};
const todayWITA=()=>new Date(Date.now()+8*3600e3).toISOString().slice(0,10);
const shift=(d,n)=>{const t=new Date(d+'T00:00:00Z');t.setUTCDate(t.getUTCDate()+n);return t.toISOString().slice(0,10);};
const TD=todayWITA(),YD=shift(TD,-1),MONTH=TD.slice(0,7);
const near=(a,b,tol=1)=>typeof a==='number'&&Math.abs(a-b)<=tol;
let portSeq=3400+Math.floor(Math.random()*400);
async function startServer(tag){const port=portSeq++;const dir=fs.mkdtempSync(path.join(os.tmpdir(),'ess-g5-'+tag+'-'));
 const cred=path.join(dir,'cred.txt');fs.writeFileSync(cred,'username: administrator\npassword: '+ADMIN_PW+'\n',{mode:0o600});
 const proc=spawn(BIN,[],{env:{...process.env,PORT:String(port),ESS_DATA:path.join(dir,'data.json'),ESS_ADMIN_CREDENTIAL_FILE:cred},stdio:['ignore','pipe','pipe']});
 const base='http://127.0.0.1:'+port;
 for(let i=0;i<60;i++){try{const r=await fetch(base+'/api/health');if(r.ok){const h=await r.json();console.log('# staging',tag,base,'versi',h.version);return{proc,base,version:h.version};}}catch{}await new Promise(r=>setTimeout(r,250));}
 proc.kill('SIGKILL');throw new Error('server tidak naik');}
async function api(base,token,method,p,body,raw){const r=await fetch(base+p,{method,headers:{...(token?{Authorization:'Bearer '+token}:{}),...(raw?{}:{'Content-Type':'application/json'})},body:body===undefined?undefined:(raw?body:JSON.stringify(body))});
 const text=await r.text();let json=null;try{json=JSON.parse(text);}catch{}return{status:r.status,json,text};}
const loginApi=async(base,u,pw)=>{const r=await api(base,null,'POST','/api/login',{username:u,password:pw});if(r.status!==200)throw new Error('login '+u+' '+r.status+' '+r.text.slice(0,160));return r.json;};
async function makeUser(base,adminTok,nik,role){const r=await api(base,adminTok,'POST','/api/users',{username:nik,name:'Hana G5 '+nik,role,password:INIT_PW});
 if(r.status>=300)throw new Error('buat user '+r.status+' '+r.text.slice(0,160));
 const s=await loginApi(base,nik,INIT_PW);
 if(s.must_change_password){await api(base,s.token,'POST','/api/change-password',{old_password:INIT_PW,new_password:USER_PW});return loginApi(base,nik,USER_PW);}return s;}

const stop=async s=>{s.proc.kill('SIGKILL');await new Promise(r=>{s.proc.once('exit',r);setTimeout(r,2000);});};
const browser=await chromium.launch();
try{
 // ===== A: hitung ulang total 5 meter, POC, donut, Beranda Bulan=Laporan
 const A=await startServer('a');
 try{
  const admin=await loginApi(A.base,'administrator',ADMIN_PW);
  const op=await makeUser(A.base,admin.token,'930001','operator');
  const sp=await makeUser(A.base,admin.token,'930002','sparepart');
  const meters=(await api(A.base,admin.token,'GET','/api/meters')).json;
  const tarif=Object.fromEntries(meters.map(m=>[m.id,m.tariff]));
  console.log('# tarif tampil',JSON.stringify(tarif));
  for(const [mid,v] of [[4,50],[5,80],[1,1000]]){
    const r=await api(A.base,op.token,'POST','/api/utility',{meter_id:mid,date:YD,value:v});
    if(r.status>=300)throw new Error('baseline '+mid+' '+r.text.slice(0,140));}
  const batch=await api(A.base,op.token,'POST','/api/utility/batch',{date:TD,readings:[
    {meter_id:4,value:52.5},{meter_id:5,value:81.2},{meter_id:1,value:1012.4},
    {meter_id:2,value:37},{meter_id:3,value:55}]});
  // hitung Hana sendiri: WBP 2,5x1000 kWh, LWBP 1,2x1000, PDAM 12,4, Gas 37, Solar 55
  const exp=2500*tarif[4]+1200*tarif[5]+12.4*tarif[1]+37*tarif[2]+55*tarif[3];
  check('G5-1','total utility 5 meter hitung-ulang = Rp'+Math.round(exp).toLocaleString('id-ID'),
    batch.status<300&&near(batch.json?.total_cost,exp),'batch='+batch.status+' total_cost='+batch.json?.total_cost+' diharapkan='+exp);
  const monthly=(await api(A.base,admin.token,'GET','/api/report/monthly?month='+MONTH)).json||{};
  check('G5-2','laporan bulanan total = hitung-ulang (baseline kemarin 0)',
    near(monthly.total_utility_cost,exp),'monthly='+monthly.total_utility_cost);
  const rep=Object.fromEntries((monthly.meters||[]).map(m=>[m.meter_id,m.usage]));
  check('G5-3','laporan per meter: Listrik 3.700 kWh, Air 12,4, Gas 37, Solar 55',
    near(rep[4]+rep[5],3700)&&near(rep[1],12.4,0.01)&&near(rep[2],37)&&near(rep[3],55),JSON.stringify(rep));
  await api(A.base,op.token,'POST','/api/poc',{date:MONTH+'-01',pcs:1111});
  await api(A.base,op.token,'POST','/api/poc',{date:TD,pcs:2222});
  const monthly2=(await api(A.base,admin.token,'GET','/api/report/monthly?month='+MONTH)).json||{};
  const ov=(await api(A.base,admin.token,'GET','/api/overview')).json||{};
  check('G5-4','POC bulanan 1111+2222=3333 di laporan+overview',
    monthly2.poc_total_pcs===3333&&ov.poc_month===3333,'laporan='+monthly2.poc_total_pcs+' overview='+ov.poc_month);
  // donut: harga 3000, disetujui 7=21.000, menunggu 3=9.000 -> 70%
  await api(A.base,admin.token,'POST','/api/import/materials',
    'code;name;unit;stock;last_price;reason\nQA-G5-MAT;Material G5;Pcs;50;3000;Stok awal opname QA\n',true);
  const mat=((await api(A.base,admin.token,'GET','/api/materials')).json||[]).find(m=>m.code==='QA-G5-MAT');
  const r7=await api(A.base,op.token,'POST','/api/sparepart/issue',{material_id:mat.id,qty:7,reason:'G5 donut disetujui',job_ref:'QA-G5',date:TD});
  await api(A.base,sp.token,'POST','/api/sparepart/issue/'+r7.json.id+'/approve',{});
  await api(A.base,op.token,'POST','/api/sparepart/issue',{material_id:mat.id,qty:3,reason:'G5 donut menunggu',job_ref:'QA-G5',date:TD});
  const ctx=await browser.newContext({viewport:{width:390,height:844},timezoneId:'Asia/Makassar'});
  const page=await ctx.newPage();page.on('dialog',d=>d.accept());
  await page.goto(A.base+'/#beranda',{waitUntil:'domcontentloaded'});
  await page.evaluate(()=>{localStorage.clear();sessionStorage.setItem('ess-splash','1');});
  await page.reload({waitUntil:'domcontentloaded'});
  await page.fill('#username','930001');await page.fill('#pass',USER_PW);await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi',{timeout:10000});await page.waitForTimeout(800);
  await page.click('#utilPeriod button[data-period="month"]');await page.waitForTimeout(700);
  const ubox=await page.evaluate(()=>document.getElementById('uboxList')?.innerText||'');
  check('G5-5','Beranda Bulan = Laporan (3.700 / 12,4 / 37 / 55 tampil)',
    /3\.700/.test(ubox)&&/12,4/.test(ubox)&&/\b37\b/.test(ubox)&&/\b55\b/.test(ubox),ubox.replace(/\n/g,' | ').slice(0,300));
  const cost=await page.evaluate(()=>(document.getElementById('costBody')?.innerText||'')+' | '+(document.querySelector('#costBody .ring')?.getAttribute('aria-label')||''));
  const pctHana=Math.round(21000/(21000+9000)*100);
  check('G5-6','donut dari data tampil: 21.000/(21.000+9.000)='+pctHana+'% basis permintaan',
    new RegExp(pctHana+'\\s*%').test(cost)&&/21\.000/.test(cost)&&/9\.000/.test(cost)&&/dari permintaan/i.test(cost),
    cost.replace(/\n/g,' | ').slice(0,300));
  await page.screenshot({path:path.join(HERE,'gerbang5-hana-beranda-390.png')});
  await ctx.close();
 }finally{await stop(A);}

 // ===== B: celah tambahan matriks M5/restore/H2-nonaktif
 const B=await startServer('b');
 try{
  const admin=await loginApi(B.base,'administrator',ADMIN_PW);
  const op=await makeUser(B.base,admin.token,'930011','operator');
  // M5 identik: Solar 10,10,10 tiga hari berurutan
  for(const d of [shift(TD,-3),shift(TD,-2),shift(TD,-1)])
    await api(B.base,op.token,'POST','/api/utility',{meter_id:3,date:d,value:10});
  let readings=(await api(B.base,admin.token,'GET','/api/utility')).json||[];
  const solar=readings.filter(r=>r.meter_id===3).sort((a,b)=>a.date<b.date?-1:1);
  check('G5-7','M5 identik 3 hari: hari ke-3 ditandai (SUSPECT/IDENTICAL_REPEAT), bukan Normal',
    solar.length===3&&(solar[2].status==='SUSPECT'||/IDENTICAL/.test(solar[2].anomaly||'')),
    JSON.stringify(solar.map(r=>({d:r.date,st:r.status,an:r.anomaly}))));
  // M5 lonjakan import: Gas 10,10,10 lalu import 100
  for(const d of [shift(TD,-3),shift(TD,-2),shift(TD,-1)])
    await api(B.base,op.token,'POST','/api/utility',{meter_id:2,date:d,value:10});
  const impGas=await api(B.base,admin.token,'POST','/api/import/utility',
    'date;meter;value\n'+TD+';Gas LPG;100\n',true);
  readings=(await api(B.base,admin.token,'GET','/api/utility')).json||[];
  const gasToday=readings.find(r=>r.meter_id===2&&r.date===TD);
  check('G5-8','M5 lonjakan via import ditandai SUSPECT/SPIKE',
    !!gasToday&&(gasToday.status==='SUSPECT'||/SPIKE/.test(gasToday.anomaly||'')),
    'import='+impGas.status+' '+impGas.text.slice(0,120)+' gas='+JSON.stringify(gasToday&&{st:gasToday.status,an:gasToday.anomaly,usage:gasToday.usage}));
  // restore POC -5 ditolak, data utuh
  await api(B.base,op.token,'POST','/api/poc',{date:TD,pcs:500});
  const backup=(await api(B.base,admin.token,'GET','/api/backup')).json;
  const mutated=JSON.parse(JSON.stringify(backup));
  if(Array.isArray(mutated.pocs)&&mutated.pocs.length)mutated.pocs[0].pcs=-5;
  else if(Array.isArray(mutated.POCs)&&mutated.POCs.length)mutated.POCs[0].pcs=-5;
  const rst=await api(B.base,admin.token,'POST','/api/restore',mutated);
  const pocAfter=(await api(B.base,admin.token,'GET','/api/report/monthly?month='+MONTH)).json||{};
  check('G5-9','restore POC -5 ditolak 4xx, POC lama utuh (500)',
    rst.status>=400&&rst.status<500&&pocAfter.poc_total_pcs===500,
    'restore='+rst.status+' '+rst.text.slice(0,140)+' poc='+pocAfter.poc_total_pcs);
  // restore reading negatif ditolak
  const mut2=JSON.parse(JSON.stringify(backup));
  const rdArr=mut2.readings||mut2.Readings;
  if(rdArr&&rdArr.length){rdArr[0].usage=-99;rdArr[0].cost=-99;}
  const rst2=await api(B.base,admin.token,'POST','/api/restore',mut2);
  check('G5-10','restore reading usage/cost negatif ditolak 4xx',
    rst2.status>=400&&rst2.status<500,'restore='+rst2.status+' '+rst2.text.slice(0,140));
 }finally{await stop(B);}
 // ===== C: H3 reset meter, H6 reset sandi beralasan, H2 alat nonaktif
 const C=await startServer('c');
 try{
  const admin=await loginApi(C.base,'administrator',ADMIN_PW);
  const op=await makeUser(C.base,admin.token,'930021','operator');
  await api(C.base,op.token,'POST','/api/utility',{meter_id:1,date:YD,value:466.3});
  const opReset=await api(C.base,op.token,'POST','/api/utility',{meter_id:1,date:TD,value:100,meter_reset:true,reset_reason:'Meter diganti QA'});
  check('G5-11','H3 reset meter oleh operator ditolak 403',opReset.status===403,'status='+opReset.status+' '+opReset.text.slice(0,140));
  const noReason=await api(C.base,admin.token,'POST','/api/utility',{meter_id:1,date:TD,value:100,meter_reset:true});
  const okReset=await api(C.base,admin.token,'POST','/api/utility',{meter_id:1,date:TD,value:100,meter_reset:true,reset_reason:'Meter diganti QA G5',reset_initial:90});
  const rd=((await api(C.base,admin.token,'GET','/api/utility')).json||[]).find(r=>r.meter_id===1&&r.date===TD);
  check('G5-12','H3 reset sah admin beralasan: usage 10 (>=0), tanpa alasan ditolak',
    noReason.status>=400&&okReset.status<300&&rd&&near(rd.usage,10),
    'tanpa-alasan='+noReason.status+' sah='+okReset.status+' usage='+(rd&&rd.usage)+' status='+(rd&&rd.status));
  const rstNoReason=await api(C.base,admin.token,'POST','/api/users/930021/reset-password',{password:'SandiBaru123!'});
  const rstOk=await api(C.base,admin.token,'POST','/api/users/930021/reset-password',{password:'SandiBaru123!',reason:'Lupa sandi QA G5'});
  const audit=(await api(C.base,admin.token,'GET','/api/audit?limit=500')).json;
  const auditArr=Array.isArray(audit)?audit:(audit.items||audit.audit||[]);
  const rstAudit=auditArr.find(a=>/reset/.test(a.action||'')&&/Lupa sandi QA G5/.test(JSON.stringify(a)));
  check('G5-13','H6 reset sandi tanpa alasan ditolak; beralasan diterima+audit tanpa sandi',
    rstNoReason.status>=400&&rstOk.status<300&&!!rstAudit&&!/SandiBaru123/.test(JSON.stringify(rstAudit)),
    'tanpa='+rstNoReason.status+' beralasan='+rstOk.status+' audit='+(rstAudit?rstAudit.action:'tidak ada'));
  // H2: alat nonaktif jatuh tempo tidak masuk notifikasi
  const PM=(()=>{const t=new Date(MONTH+'-01T00:00:00Z');t.setUTCMonth(t.getUTCMonth()-1);return t.toISOString().slice(0,7);})();
  await api(C.base,admin.token,'POST','/api/import/tools','code;name;active\nQA-CAL-OFF;Alat QA nonaktif;tidak\nQA-CAL-ON;Alat QA aktif;ya\n',true);
  await api(C.base,admin.token,'POST','/api/import/calibration',
    'period;code;name;department;status\n'+PM+';QA-CAL-OFF;Alat QA nonaktif;Produksi;This Month\n'+PM+';QA-CAL-ON;Alat QA aktif;Produksi;This Month\n',true);
  const notif=(await api(C.base,admin.token,'GET','/api/notifications')).json||{};
  const items=notif.items||[];
  const calItems=items.filter(i=>/kalibrasi/.test(i.kind||''));
  check('G5-14','H2 alat nonaktif keluar notifikasi; aktif terlambat tetap masuk; count=items',
    notif.count===items.length&&calItems.some(i=>JSON.stringify(i).includes('QA-CAL-ON'))&&!calItems.some(i=>JSON.stringify(i).includes('QA-CAL-OFF')),
    'count='+notif.count+' items='+items.length+' kalibrasi='+JSON.stringify(calItems).slice(0,240));
 }finally{await stop(C);}
}finally{await browser.close().catch(()=>{});}
const fails=results.filter(r=>!r.ok);
console.log('=== GERBANG5 HANA PROBE: '+(results.length-fails.length)+'/'+results.length+' PASS ===');
fs.writeFileSync(path.join(HERE,'gerbang5-hana-probe-results.json'),JSON.stringify({binary:BIN,date_wita:TD,results},null,2));
process.exit(fails.length?1:0);
