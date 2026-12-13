import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const QA=new URL('.',import.meta.url).pathname+'transform/';
fs.mkdirSync(QA,{recursive:true});
const cred=fs.readFileSync('/tmp/ess-staging/cred.txt','utf8');
const adminPw=cred.split('\n').find(l=>l.startsWith('password:')).split(':').slice(1).join(':').trim();
const BASE='http://127.0.0.1:3325';
const results=[];const errors=[];
function check(name,ok,detail=''){results.push({name,ok:!!ok,detail});console.log((ok?'PASS':'FAIL'),name,detail)}
const browser=await chromium.launch({executablePath:process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell'});
async function login(ctx,user,pw){
  const page=await ctx.newPage();
  page.on('pageerror',e=>errors.push(user+': '+String(e)));
  page.on('console',m=>{if(m.type()==='error')errors.push(user+' console: '+m.text())});
  page.on('dialog',d=>d.accept());
  await page.goto(BASE,{waitUntil:'networkidle'});
  await page.fill('#username',user);await page.fill('#pass',pw);
  await page.click('#loginBtn');
  await page.waitForSelector('[data-screen="beranda"].active',{timeout:10000});
  await page.waitForTimeout(900);
  return page;
}
const mob=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar'});
const page=await login(mob,'administrator',adminPw);
check('login admin',true);
let txt=await page.locator('[data-screen="beranda"]').innerText();
check('beranda KPI',txt.includes('Utility tercatat'),txt.slice(0,200).replace(/\n/g,'|'));
check('beranda tanpa PM/WO',!/Active Maintenance|Overdue PM|WO Completion|Maintenance Workload/.test(txt));
check('beranda biaya sparepart ring',txt.includes('Biaya Sparepart')&&txt.includes('disetujui'));
check('utility period tabs',await page.locator('#utilPeriod button').count()===3);
await page.screenshot({path:QA+'beranda-390.png',fullPage:true});
await page.click('#utilPeriod button[data-period="month"]');await page.waitForTimeout(500);
txt=await page.locator('#uboxList').innerText();
check('utility bulan ini data ORS',/Listrik/.test(txt)&&/Gas LPG/.test(txt),txt.replace(/\n/g,'|').slice(0,220));
await page.screenshot({path:QA+'beranda-bulan-390.png',fullPage:true});
// notifikasi + pencarian
await page.click('#bellBtn');await page.waitForTimeout(400);
check('notifikasi panel',await page.locator('#popPanel').isVisible());
await page.screenshot({path:QA+'notifikasi-390.png'});
await page.click('#searchBtn');await page.waitForTimeout(300);
await page.fill('#globalSearch','bearing');await page.waitForTimeout(400);
check('pencarian global', (await page.locator('#searchOut').innerText()).length>0, await page.locator('#searchOut').innerText().then(t=>t.slice(0,120)));
await page.keyboard.press('Escape');await page.mouse.click(20,120);
// utility terpadu: isi gas+solar tanggal 2026-12-11 (belum ada)
await page.evaluate(()=>{location.hash='#utility'});await page.waitForTimeout(700);
check('utility form terpadu 5 field',await page.locator('[data-uinput]').count()===5);
await page.fill('#udate','2026-12-11');await page.waitForTimeout(400);
await page.fill('#u_2','210,5');await page.fill('#u_3','120');await page.waitForTimeout(300);
check('calc gas langsung', (await page.locator('#ucalc_2').innerText()).includes('Mmbtu'), await page.locator('#ucalc_2').innerText());
await page.screenshot({path:QA+'utility-390.png',fullPage:true});
await page.click('#previewBtn');await page.waitForTimeout(900);
check('pratinjau terpadu', (await page.locator('#uPreview').innerText()).includes('Total biaya'), await page.locator('#uPreview').innerText().then(t=>t.replace(/\n/g,'|').slice(0,200)));
await page.click('#saveUBtn');await page.waitForTimeout(1200);
check('simpan terpadu 2 meter', (await page.locator('#uMsg').innerText()).includes('2 meter'), await page.locator('#uMsg').innerText());
await page.screenshot({path:QA+'utility-simpan-390.png',fullPage:true});
// POC
await page.evaluate(()=>{location.hash='#poc'});await page.waitForTimeout(600);
await page.screenshot({path:QA+'poc-390.png',fullPage:true});
// Sparepart sebagai admin: stock-in TIDAK tampil
await page.evaluate(()=>{location.hash='#sparepart'});await page.waitForTimeout(700);
check('admin tidak lihat barang masuk',await page.locator('#stockInCard').isHidden());
await page.screenshot({path:QA+'sparepart-admin-390.png',fullPage:true});
// laporan + export
await page.evaluate(()=>{location.hash='#laporan'});await page.waitForTimeout(700);
await page.fill('#rdate','2026-12-10');await page.click('#repBtn');await page.waitForTimeout(900);
txt=await page.locator('#rOut').innerText();
check('laporan 10 Des ORS',txt.includes('100.676')||txt.includes('189,37'),txt.replace(/\n/g,'|').slice(0,220));
await page.screenshot({path:QA+'laporan-390.png',fullPage:true});
for(const scr of ['kalibrasi','pengguna','import','pengaturan','audit']){
  await page.evaluate(s=>{location.hash='#'+s},scr);await page.waitForTimeout(800);
  const overflow=await page.evaluate(()=>document.documentElement.scrollWidth>document.documentElement.clientWidth+1);
  check('halaman '+scr+' tanpa overflow',!overflow);
  await page.screenshot({path:QA+scr+'-390.png',fullPage:true});
}
// operator: stock-in tidak tampil
const mob2=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar'});
const op=await login(mob2,'operator','UjiTransformasi123!');
await op.evaluate(()=>{location.hash='#sparepart'});await op.waitForTimeout(700);
check('operator tidak lihat barang masuk',await op.locator('#stockInCard').isHidden());
// sparepart: stock-in tampil + berfungsi
const mob3=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar'});
const sp=await login(mob3,'sparepart','UjiTransformasi123!');
await sp.evaluate(()=>{location.hash='#sparepart'});await sp.waitForTimeout(800);
check('sparepart lihat barang masuk',await sp.locator('#stockInCard').isVisible());
await sp.fill('#siQty','3');await sp.waitForTimeout(300);
check('preview stok masuk',(await sp.locator('#siPreview').innerText()).includes('Stok menjadi'),await sp.locator('#siPreview').innerText());
await sp.screenshot({path:QA+'sparepart-barangmasuk-390.png',fullPage:true});
await sp.click('#stockInBtn');await sp.waitForTimeout(1200);
check('simpan barang masuk',(await sp.locator('#siMsg').innerText()).includes('tersimpan'),await sp.locator('#siMsg').innerText());
// desktop sidebar collapsible
const desk=await browser.newContext({viewport:{width:1440,height:900},timezoneId:'Asia/Makassar'});
const dp=await login(desk,'administrator',adminPw);
check('sidebar grouping', (await dp.locator('#sideNav').innerText()).includes('OPERASIONAL'));
await dp.screenshot({path:QA+'beranda-desktop.png',fullPage:true});
await dp.click('#collapseBtn');await dp.waitForTimeout(400);
check('sidebar collapsed',await dp.evaluate(()=>document.querySelector('.side').classList.contains('collapsed')));
await dp.screenshot({path:QA+'beranda-desktop-collapsed.png'});
await dp.evaluate(()=>{location.hash='#utility'});await dp.waitForTimeout(700);
await dp.screenshot({path:QA+'utility-desktop.png',fullPage:true});
await dp.evaluate(()=>{location.hash='#sparepart'});await dp.waitForTimeout(700);
await dp.screenshot({path:QA+'sparepart-desktop.png',fullPage:true});
check('console/page error 0',errors.length===0,errors.join(' ; ').slice(0,300));
fs.writeFileSync(QA+'test-results.json',JSON.stringify({results,errors},null,2));
const fail=results.filter(r=>!r.ok);
console.log('TOTAL',results.length-fail.length+'/'+results.length,'PASS');
await browser.close();
process.exit(fail.length?1:0);
