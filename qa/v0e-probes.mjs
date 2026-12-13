// Probe tambahan v0e pada instance bersih port 3328 (data /tmp/ess-v0e/data2.json)
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
const B='http://127.0.0.1:3328';
async function api(p,m='GET',body,tok){const r=await fetch(B+p,{method:m,headers:{'Content-Type':'application/json',...(tok?{Authorization:'Bearer '+tok}:{})},body:body!==undefined?JSON.stringify(body):undefined});let t=await r.text();try{t=JSON.parse(t)}catch{}return{s:r.status,b:t}}
const tok=(await api('/api/login','POST',{email:'operator@ess.demo',password:'Operator123!'})).b.token;
// Backdate bersih: hari ini LPG 1130 (usage130 dari initial1000), lalu sisip kemarin 1200
console.log('hari ini LPG 1130',JSON.stringify(await api('/api/utility','POST',{meter_id:2,date:'2026-12-12',value:1130},tok)));
console.log('sisip kemarin LPG 1200 (>hari ini)',JSON.stringify(await api('/api/utility','POST',{meter_id:2,date:'2026-12-11',value:1200},tok)));
console.log('semua reading LPG',JSON.stringify((await api('/api/utility','GET',undefined,tok)).b));
// Edit/hapus/tolak ada?
for(const [m,p] of [['PUT','/api/utility'],['PATCH','/api/poc'],['DELETE','/api/sparepart/issue/1'],['POST','/api/sparepart/issue/1/reject'],['POST','/api/logout']])
 console.log(m,p,JSON.stringify(await api(p,m,{},tok)).slice(0,160));
// UI: token basi (server restart simulasi: token palsu di localStorage), hash manual, klik saat animasi, count-up awal
const SHELL=process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const browser=await chromium.launch({executablePath:SHELL});
const ctx=await browser.newContext({viewport:{width:390,height:844},timezoneId:'Asia/Makassar'});
const page=await ctx.newPage();const errs=[];page.on('pageerror',e=>errs.push(String(e)));page.on('console',m=>{if(m.type()==='error')errs.push(m.text())});
await page.clock.install();await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page.goto(B,{waitUntil:'networkidle'});
await page.evaluate(()=>{localStorage.setItem('ess_t','token-basi');localStorage.setItem('ess_me',JSON.stringify({email:'operator@ess.demo',role:'operator'}))});
await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(800);
console.log('token basi setelah reload',await page.evaluate(()=>({logged:document.body.classList.contains('logged'),loginVisible:getComputedStyle(document.querySelector('.login-screen')).display,msg:document.querySelector('#loginMsg').textContent,tokenMasihAda:!!localStorage.getItem('ess_t')})));
await page.click('#loginBtn');await page.waitForSelector('[data-screen="beranda"].active');
console.log('count-up sesaat setelah login (nilai tampil)',await page.evaluate(()=>document.querySelector('#uboxList')?.innerText.replace(/\n/g,' / ')));
await page.waitForTimeout(1200);
// hash manual diganti
await page.evaluate(()=>{location.hash='#laporan'});await page.waitForTimeout(600);
console.log('hash manual #laporan',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen));
// klik tab saat animasi masuk berjalan
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(30);
await page.click('#bottomNav [data-nav="poc"]');await page.waitForTimeout(400);
console.log('klik saat animasi 30ms',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen));
// double-submit issue loop Enter spam 5x form berbeda
let dup=0;
for(let i=0;i<5;i++){await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(300);
 await page.fill('#qty','1');await page.fill('#reason','spam'+i);await page.fill('#job','WO-SPAM'+i);await page.focus('#job');
 for(let k=0;k<5;k++)await page.keyboard.press('Enter');
 await page.waitForTimeout(900);}
const iss=(await api('/api/sparepart/issue','GET',undefined,tok)).b;
console.log('Enter spam 5 form x5',JSON.stringify(iss.map(x=>x.reason)));
console.log('console/page errors',JSON.stringify([...new Set(errs)]).slice(0,800));
await browser.close();
