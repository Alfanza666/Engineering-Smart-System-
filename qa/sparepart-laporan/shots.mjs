import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs','/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE = process.argv[2] || 'http://127.0.0.1:18091';
const OUT = process.argv[3];
const PASS = 'QaStaging111x';
fs.mkdirSync(OUT, {recursive:true});
const browser = await chromium.launch({executablePath: process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell', args:['--no-sandbox']});
async function login(user, width=390, height=844, dark=false){
  const ctx = await browser.newContext({viewport:{width,height}, colorScheme: dark?'dark':'light'});
  const page = await ctx.newPage();
  const errs=[]; page.on('console',m=>{if(m.type()==='error')errs.push(m.text())}); page.on('pageerror',e=>errs.push(String(e)));
  await page.goto(BASE+'/', {waitUntil:'networkidle'});
  if(dark) await page.evaluate(()=>localStorage.setItem('ess-theme','dark'));
  await page.fill('#username', user);
  await page.locator('input[type="password"]').first().fill(PASS);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(2200);
  return {ctx,page,errs};
}
async function shot(page, name, full=false){
  await page.waitForTimeout(500);
  await page.screenshot({path: OUT+'/'+name+'.png', fullPage: full});
  console.log('shot', name);
}
const roles = [['qaoperator','operator'],['qashift','shift-leader'],['qaspv','spv'],['qasparepart','admin-sparepart'],['qamanagement','management'],['qaadmin','administrator']];
// Per role: Beranda (kartu) + Laporan, 390 terang
for (const [user,label] of roles){
  const {ctx,page} = await login(user);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(900);
  const card = page.locator('.costcard');
  await card.scrollIntoViewIfNeeded(); await page.waitForTimeout(400);
  await card.screenshot({path: OUT+`/kartu-${label}-390-terang.png`}); console.log('shot kartu',label);
  await shot(page, `beranda-${label}-390-terang`);
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1400);
  await shot(page, `laporan-${label}-390-terang`);
  await shot(page, `laporan-${label}-390-terang-full`, true);
  await ctx.close();
}
// Gelap 390 management + operator kartu/laporan
for (const [user,label] of [['qamanagement','management'],['qaoperator','operator']]){
  const {ctx,page} = await login(user,390,844,true);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(900);
  await page.locator('.costcard').scrollIntoViewIfNeeded(); await page.waitForTimeout(400);
  await page.locator('.costcard').screenshot({path: OUT+`/kartu-${label}-390-gelap.png`});
  await shot(page, `beranda-${label}-390-gelap`);
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1400);
  await shot(page, `laporan-${label}-390-gelap`);
  await ctx.close();
}
// Desktop 1280 terang+gelap: management & operator, beranda + laporan
for (const [user,label] of [['qamanagement','management'],['qaoperator','operator'],['qasparepart','admin-sparepart']]){
  const {ctx,page} = await login(user,1280,900,false);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(900);
  await shot(page, `beranda-${label}-desktop-terang`);
  await page.locator('.costcard').scrollIntoViewIfNeeded(); await page.waitForTimeout(300);
  await page.locator('.costcard').screenshot({path: OUT+`/kartu-${label}-desktop-terang.png`});
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1400);
  await shot(page, `laporan-${label}-desktop-terang`);
  await shot(page, `laporan-${label}-desktop-terang-full`, true);
  await ctx.close();
}
{
  const {ctx,page} = await login('qamanagement',1280,900,true);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(900);
  await shot(page, 'beranda-management-desktop-gelap');
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1400);
  await shot(page, 'laporan-management-desktop-gelap');
  await ctx.close();
}
// Audit semua halaman: administrator 390 terang fullpage tiap rute
const routes = ['beranda','monitoring','utility-input','utility-riwayat','poc','sparepart','sparepart-input','sparepart-pakai','sparepart-riwayat','peringatan','laporan','kalibrasi','pengguna','import','pengaturan','audit'];
{
  const {ctx,page,errs} = await login('qaadmin');
  for (const r of routes){
    await page.evaluate(x=>{location.hash='#'+x}, r); await page.waitForTimeout(1100);
    await shot(page, 'halaman-'+r+'-390-terang', true);
  }
  console.log('console errors admin audit:', JSON.stringify(errs.slice(0,10)));
  await ctx.close();
}
await browser.close();
console.log('DONE', OUT);
