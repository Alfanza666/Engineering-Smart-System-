import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE='http://127.0.0.1:18098'; const PASS='QaStaging111x';
let pass=0,fail=0; const R=[];
const ck=(n,c,x='')=>{c?pass++:fail++;R.push((c?'PASS ':'FAIL ')+n+' '+x);console.log((c?'PASS ':'FAIL ')+n,x)};
const browser=await chromium.launch();
// Mobile terang
let ctx=await browser.newContext({viewport:{width:390,height:844}});
let pg=await ctx.newPage();
await pg.goto(BASE,{waitUntil:'domcontentloaded'}); await pg.waitForTimeout(800);
ck('login mobile: splash TIDAK tampil sebelum login', await pg.locator('#splash:not([hidden])').count()===0);
await pg.screenshot({path:'qa/v115/shots/login-mobile-tanpa-splash.png'});
await pg.fill('#username','qaoperator'); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
await pg.waitForSelector('#splash:not([hidden])',{timeout:5000}); await pg.waitForTimeout(1800);
let info=await pg.evaluate(()=>{const v=document.getElementById('splashVideo');return{src:v.getAttribute('src'),muted:v.muted,vol:v.volume,vert:document.getElementById('splash').classList.contains('vert'),dur:v.duration}});
ck('setelah login mobile: vertikal terang', info.src.includes('splash-v-light')&&info.vert,JSON.stringify(info));
ck('tanpa suara: muted+volume0', info.muted&&info.vol===0);
await pg.screenshot({path:'qa/v115/shots/splash-mobile-terang.png'});
await pg.click('#splash .skip'); await pg.waitForTimeout(700);
ck('lewati: splash hilang, Beranda tampil', await pg.locator('#splash').count()===0);
await pg.reload({waitUntil:'domcontentloaded'}); await pg.waitForTimeout(1200);
ck('reload sesi sama: splash tidak ulang', await pg.locator('#splash:not([hidden])').count()===0);
await ctx.close();
// Mobile gelap
ctx=await browser.newContext({viewport:{width:390,height:844},colorScheme:'dark'});
pg=await ctx.newPage(); await pg.goto(BASE,{waitUntil:'domcontentloaded'});
await pg.fill('#username','qaoperator'); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
await pg.waitForSelector('#splash:not([hidden])'); await pg.waitForTimeout(1800);
info=await pg.evaluate(()=>document.getElementById('splashVideo').getAttribute('src'));
ck('mobile gelap: vertikal gelap', info.includes('splash-v-dark'),info);
await pg.screenshot({path:'qa/v115/shots/splash-mobile-gelap.png'});
await ctx.close();
// Desktop terang horizontal dipercepat
ctx=await browser.newContext({viewport:{width:1280,height:800}});
pg=await ctx.newPage(); await pg.goto(BASE,{waitUntil:'domcontentloaded'}); await pg.waitForTimeout(600);
ck('login desktop: splash tidak tampil', await pg.locator('#splash:not([hidden])').count()===0);
await pg.fill('#username','qaadmin'); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
await pg.waitForSelector('#splash:not([hidden])'); await pg.waitForTimeout(1500);
info=await pg.evaluate(()=>{const v=document.getElementById('splashVideo');return{src:v.getAttribute('src'),vert:document.getElementById('splash').classList.contains('vert'),dur:v.duration,muted:v.muted}});
ck('desktop: horizontal lama, durasi dipercepat ~3,7d', info.src.endsWith('splash-light.mp4')&&!info.vert&&info.dur<4&&info.muted,JSON.stringify(info));
await pg.screenshot({path:'qa/v115/shots/splash-desktop-terang.png'});
await pg.waitForTimeout(3500);
ck('desktop: selesai sendiri ke Beranda', await pg.locator('#splash').count()===0);
await ctx.close();
// Reduced motion
ctx=await browser.newContext({viewport:{width:390,height:844},reducedMotion:'reduce'});
pg=await ctx.newPage(); await pg.goto(BASE,{waitUntil:'domcontentloaded'});
await pg.fill('#username','qaoperator'); await pg.fill('#pass',PASS); await pg.click('#loginBtn');
await pg.waitForTimeout(1500);
ck('reduced-motion: splash dilewati', await pg.locator('#splash:not([hidden])').count()===0);
await ctx.close();
await browser.close();
fs.writeFileSync('qa/v115/results.json',JSON.stringify({pass,fail,results:R},null,1));
console.log(`TOTAL ${pass} PASS ${fail} FAIL`); process.exit(fail?1:0);
