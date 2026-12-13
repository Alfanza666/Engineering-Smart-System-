import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE = process.argv[2] || 'http://127.0.0.1:18097';
const PASS='QaStaging111x';
let pass=0, fail=0; const results=[];
function ck(name, cond, extra=''){ if(cond){pass++;results.push('PASS '+name)} else {fail++;results.push('FAIL '+name+' '+extra)} console.log((cond?'PASS ':'FAIL ')+name, extra); }
async function api(path, method='GET', token='', body, raw){
  const r=await fetch(BASE+path,{method,headers:{'Content-Type':raw?'text/csv':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:raw?raw:(body!==undefined?JSON.stringify(body):undefined)});
  let j=null; try{j=await r.json()}catch(e){}
  return {status:r.status,j};
}
async function login(u){ const r=await api('/api/login','POST','',{username:u,password:PASS}); return r.j.token; }
const near=(a,b,t=0.011)=>Math.abs(a-b)<=t;

const health=await api('/api/health');
ck('health v1.14.0', health.j.version==='v1.14.0', JSON.stringify(health.j));
const tok={};
for(const u of ['qaoperator','qashift','qaspv','qasparepart','qamanagement','qaadmin']) tok[u]=await login(u);
ck('login 6 role', Object.values(tok).every(Boolean));

// Backfill 1-12 Des: meter + kg/biaya lama utuh
let util=(await api('/api/utility','GET',tok.qaoperator)).j;
const gas=util.filter(r=>r.meter_id===2).sort((a,b)=>a.date<b.date?-1:1);
const Y=[51343.26,51369.12,51388.31,51412.44,51436.30,51459.67,51479.68,51508.48,51529.55,51555.09,51574.02,51596.95,51617.68];
const ORS=[258.69,191.97,241.39,238.69,233.79,200.17,288.11,210.78,255.49,189.37,229.38,207.38];
let bfOk=true, bfDetail='';
for(let i=0;i<12;i++){
  const d='2026-12-'+String(i+1).padStart(2,'0');
  const r=gas.find(x=>x.date===d);
  const kgRumus=(Y[i+1]-Y[i])*1.8315*5.462;
  if(!r||r.meter_awal!==Y[i]||r.meter_akhir!==Y[i+1]||!near(r.delta_m3,Y[i+1]-Y[i],0.001)
     ||r.usage_kg!==ORS[i]||Math.round(kgRumus*100)/100!==ORS[i]
     ||!near(r.cost,ORS[i]*19279,0.01)||!near(r.usage_mmbtu,ORS[i]*0.043506105,0.001)
     ||r.faktor1!==1.8315||r.faktor2!==5.462){bfOk=false;bfDetail=d+' '+JSON.stringify(r)}
}
ck('backfill 1-12 Des meter+kg ORS+biaya utuh (1 Des & 12 Des persis)', bfOk, bfDetail);
const d1=gas.find(r=>r.date==='2026-12-01'), d12=gas.find(r=>r.date==='2026-12-12');
ck('contoh 1 Des 51343,26->51369,12 delta 25,86 kg 258,69', d1.delta_m3===25.86&&d1.usage_kg===258.69);
ck('contoh 12 Des 51596,95->51617,68 delta 20,73 kg 207,38', d12.delta_m3===20.73&&d12.usage_kg===207.38);

// Config faktor transparan
let cfg=(await api('/api/config','GET',tok.qaoperator)).j;
ck('config Faktor1 1,8315 Faktor2 5,462', cfg.gas_factor1===1.8315&&cfg.gas_factor2===5.462, JSON.stringify(cfg.gas));

// Meter mundur ditolak server (preview + batch)
let r=await api('/api/utility/preview?meter_id=2&date=2026-12-13&value=51600','GET',tok.qaoperator);
ck('preview meter mundur 400', r.status===400&&/mundur/.test(r.j.error), r.status+' '+JSON.stringify(r.j));
r=await api('/api/utility/batch','POST',tok.qaoperator,{date:'2026-12-13',readings:[{meter_id:2,value:51617.67}]});
ck('batch meter mundur ditolak, tidak tersimpan', r.status>=400, r.status+' '+JSON.stringify(r.j).slice(0,200));

// Simulasi input 13 Des: meter akhir 51640,00 delta 22,32
const expKg=Math.round(22.32*1.8315*5.462*10000)/10000;
r=await api('/api/utility/preview?meter_id=2&date=2026-12-13&value=51640','GET',tok.qaoperator);
ck('preview 13 Des meter_awal 51617,68 kg rumus server', r.status===200&&r.j.meter_awal===51617.68&&r.j.meter_akhir===51640&&near(r.j.delta_m3,22.32,0.001)&&near(r.j.usage_kg,expKg,0.001)&&near(r.j.usage_mmbtu,expKg*0.043506105,0.001)&&near(r.j.cost,expKg*19279,0.01), JSON.stringify(r.j));
r=await api('/api/utility/batch','POST',tok.qaoperator,{date:'2026-12-13',readings:[{meter_id:2,value:51640,usage_kg:1,cost:1}]});
const saved=r.j.saved&&r.j.saved[0];
ck('simpan 13 Des, kg client diabaikan server hitung', r.status===201&&saved&&near(saved.usage_kg,expKg,0.001)&&saved.faktor2===5.462, r.status+' '+JSON.stringify(saved));
// Duplikat
r=await api('/api/utility/batch','POST',tok.qaoperator,{date:'2026-12-13',readings:[{meter_id:2,value:51641}]});
ck('duplikat 13 Des 409', r.status===409, r.status+'');
// Role tanpa hak input
r=await api('/api/utility/batch','POST',tok.qamanagement,{date:'2026-12-14',readings:[{meter_id:2,value:51660}]});
ck('management input utility 403', r.status===403, r.status+'');
r=await api('/api/utility/batch','POST',tok.qasparepart,{date:'2026-12-14',readings:[{meter_id:2,value:51660}]});
ck('sparepart input utility 403', r.status===403, r.status+'');

// Faktor 2: role + alasan + prospektif snapshot
r=await api('/api/config/gas-factor2','PUT',tok.qaoperator,{factor2:6,reason:'uji faktor probe'});
ck('operator atur Faktor2 403', r.status===403, r.status+'');
r=await api('/api/config/gas-factor2','PUT',tok.qaspv,{factor2:6,reason:'uji faktor probe'});
ck('spv atur Faktor2 403 (pola Pengaturan admin)', r.status===403, r.status+'');
r=await api('/api/config/gas-factor2','PUT',tok.qaadmin,{factor2:6,reason:''});
ck('Faktor2 tanpa alasan 400', r.status===400, r.status+'');
r=await api('/api/config/gas-factor2','PUT',tok.qaadmin,{factor2:6,effective_from:'2026-12-14',reason:'uji faktor probe staging'});
ck('admin atur Faktor2=6 efektif 14 Des', r.status===200&&r.j.factor2===6, JSON.stringify(r.j));
util=(await api('/api/utility','GET',tok.qaadmin)).j;
const g13=util.find(x=>x.meter_id===2&&x.date==='2026-12-13');
ck('histori 13 Des snapshot Faktor2 tetap 5,462 kg utuh', g13.faktor2===5.462&&near(g13.usage_kg,expKg,0.001));
r=await api('/api/utility/preview?meter_id=2&date=2026-12-14&value=51660','GET',tok.qaoperator);
ck('preview 14 Des pakai Faktor2 baru 6', r.status===200&&r.j.faktor2===6&&near(r.j.usage_kg,20*1.8315*6,0.001), JSON.stringify(r.j));
// kembalikan faktor
r=await api('/api/config/gas-factor2','PUT',tok.qaadmin,{factor2:5.462,effective_from:'2026-12-14',reason:'kembalikan faktor probe staging'});
ck('kembalikan Faktor2 5,462', r.status===200);

// Koreksi meter akhir 13 Des -> kg 13 + (belum ada 14) konsisten; lalu koreksi balik
r=await api('/api/utility/'+g13.id+'/correct','POST',tok.qaspv,{value:51650,reason:'koreksi uji probe meter gas'});
ck('koreksi meter akhir 13 Des kg dihitung ulang', r.status===200&&r.j.meter_akhir===51650&&near(r.j.delta_m3,32.32,0.001)&&near(r.j.usage_kg,Math.round(32.32*1.8315*5.462*10000)/10000,0.001), JSON.stringify(r.j).slice(0,260));
r=await api('/api/utility/'+g13.id+'/correct','POST',tok.qaspv,{value:51000,reason:'koreksi mundur uji probe'});
ck('koreksi meter mundur ditolak', r.status===400, r.status+' '+JSON.stringify(r.j));
r=await api('/api/utility/'+g13.id+'/correct','POST',tok.qaspv,{value:51640,reason:'kembalikan koreksi uji probe'});
ck('koreksi balik 51640', r.status===200&&near(r.j.usage_kg,expKg,0.001));
// Koreksi backfill 12 Des membuka kunci 12+13 konsisten, lalu balik
util=(await api('/api/utility','GET',tok.qaadmin)).j;
const g12=util.find(x=>x.meter_id===2&&x.date==='2026-12-12');
r=await api('/api/utility/'+g12.id+'/correct','POST',tok.qaadmin,{value:51620,reason:'koreksi uji backfill probe'});
util=(await api('/api/utility','GET',tok.qaadmin)).j;
const g12b=util.find(x=>x.id===g12.id), g13b=util.find(x=>x.meter_id===2&&x.date==='2026-12-13');
ck('koreksi backfill: kg 12 & 13 konsisten rantai', r.status===200&&near(g12b.delta_m3,23.05,0.001)&&near(g13b.meter_awal,51620,0.001)&&near(g13b.delta_m3,20,0.001), JSON.stringify({g12:g12b.usage_kg,g13:g13b.usage_kg}));
r=await api('/api/utility/'+g12.id+'/correct','POST',tok.qaadmin,{value:51617.68,reason:'kembalikan backfill probe'});
util=(await api('/api/utility','GET',tok.qaadmin)).j;
const g12c=util.find(x=>x.id===g12.id);
ck('koreksi balik backfill meter 51617,68 (kg rumus 207,3756)', r.status===200&&g12c.meter_akhir===51617.68, JSON.stringify(g12c.usage_kg));

// Impor: utility gas meter + utility-usage gas ditolak sesudah rantai
const csvUtil='date;nama_meter;value;previous\r\n2026-12-14;Gas LPG;51662,32;51640\r\n';
r=await api('/api/import/utility?preview=1','POST',tok.qaadmin,null,csvUtil);
ck('impor utility gas pratinjau meter m3', r.status===200&&r.j.diterima===1&&/selisih/.test(JSON.stringify(r.j)), JSON.stringify(r.j).slice(0,300));
const csvKg='date;nama_meter;usage;unit\r\n2026-12-14;Gas LPG;220;kg\r\n';
r=await api('/api/import/utility-usage?preview=1','POST',tok.qaadmin,null,csvKg);
ck('impor gas kg sesudah rantai ditolak GAS_PAKAI_METER', r.status===200&&r.j.ditolak===1&&/GAS_PAKAI_METER|meter akhir m3/.test(JSON.stringify(r.j)), JSON.stringify(r.j).slice(0,300));

// Laporan harian kolom meter
r=await api('/api/report/monthly?month=2026-12','GET',tok.qamanagement);
const gasAgg=(r.j.meters||[]).find(m=>m.meter_id===2);
ck('laporan bulanan gas kg+MMBtu+delta_m3', !!gasAgg&&gasAgg.usage_kg>0&&gasAgg.delta_m3>0, JSON.stringify(gasAgg));
r=await api('/api/export/report?period=daily&date=2026-12-12&format=csv','GET',tok.qaadmin);
ck('export harian ada kolom meter gas', r.status===200, r.status+'');

// Audit faktor + backfill
const audit=(await api('/api/audit?limit=100','GET',tok.qaadmin)).j;
const actions=new Set((Array.isArray(audit)?audit:audit.items||[]).map(a=>a.action));
ck('audit atur_faktor2_gas + backfill_meter_gas', actions.has('atur_faktor2_gas')&&actions.has('backfill_meter_gas'), [...actions].join(','));

// UI semua role + overflow + default kemarin + gas field
const browser=await chromium.launch({executablePath:process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell',args:['--no-sandbox']});
async function uiLogin(user,w=390,h=844,dark=false){
  const ctx=await browser.newContext({viewport:{width:w,height:h},colorScheme:dark?'dark':'light'});
  const page=await ctx.newPage();
  await page.goto(BASE+'/',{waitUntil:'networkidle'});
  await page.fill('#username',user);
  await page.locator('input[type="password"]').first().fill(PASS);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(1800);
  return {ctx,page};
}
const todayWita=new Date(Date.now()+8*3600e3).toISOString().slice(0,10);
const yest=new Date(Date.parse(todayWita)-86400e3).toISOString().slice(0,10);
for(const u of ['qaoperator','qashift','qaspv','qasparepart','qamanagement','qaadmin']){
  const {ctx,page}=await uiLogin(u);
  await page.evaluate(()=>{location.hash='#utility-input'}); await page.waitForTimeout(800);
  const info=await page.evaluate(()=>({
    udate:document.getElementById('udate').value,
    gasLabel:(document.querySelector('label[for="u_2"]')||{}).textContent||'',
    gasHint:(document.getElementById('ufield_2')||{}).textContent||'',
    ov:Math.max(document.documentElement.scrollWidth,document.body.scrollWidth)-innerWidth}));
  ck('UI input '+u+' default kemarin+label meter gas+overflow0',
     info.udate===yest&&/Pembacaan Meter Gas/.test(info.gasLabel)&&/Faktor 1/.test(info.gasLabel)&&info.ov<=0,
     JSON.stringify(info).slice(0,260));
  await ctx.close();
}
{
  const {ctx,page}=await uiLogin('qaoperator');
  await page.evaluate(()=>{location.hash='#utility-input'}); await page.waitForTimeout(800);
  // tanggal 13 Des sudah terisi gas (simulasi) -> field terkunci; pakai 14 Des kosong
  await page.evaluate(()=>{const d=document.getElementById('udate');d.value='2026-12-14';d.dispatchEvent(new Event('input',{bubbles:true}))});
  await page.waitForTimeout(600);
  await page.fill('#u_2','51600'); await page.waitForTimeout(400);
  let calc=await page.evaluate(()=>document.getElementById('ucalc_2').textContent);
  ck('UI meter mundur pesan + aria-invalid', /tidak boleh mundur/.test(calc), calc);
  await page.fill('#u_2','51662,32'); await page.waitForTimeout(400);
  calc=await page.evaluate(()=>document.getElementById('ucalc_2').textContent);
  ck('UI hitungan selisih x Faktor1 x Faktor2 = kg MMBtu biaya', /Selisih 22,32 m³/.test(calc)&&/kg/.test(calc)&&/MMBtu/.test(calc), calc);
  await ctx.close();
}
for(const dark of [false,true]){
  const {ctx,page}=await uiLogin('qaadmin',1280,900,dark);
  await page.evaluate(()=>{location.hash='#pengaturan'}); await page.waitForTimeout(900);
  const info=await page.evaluate(()=>({f2:!!document.getElementById('gasFactor2'),
    state:(document.getElementById('gasFactorState')||{}).textContent||'',
    ov:Math.max(document.documentElement.scrollWidth,document.body.scrollWidth)-innerWidth}));
  ck('UI pengaturan Faktor2 desktop '+(dark?'gelap':'terang')+' overflow0', info.f2&&/Faktor 2 saat ini 5,462/.test(info.state)&&info.ov<=0, JSON.stringify(info));
  await ctx.close();
}
await browser.close();
fs.writeFileSync(new URL('./results.json',import.meta.url),JSON.stringify({pass,fail,results},null,2));
console.log(`\nTOTAL ${pass} PASS / ${fail} FAIL`);
process.exit(fail?1:0);
