import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3210', QA=new URL('.',import.meta.url).pathname;
const results=[]; const step=(name,ok,detail='')=>{results.push({name,ok,detail});console.log((ok?'PASS':'FAIL'),name,detail)};
const browser=await chromium.launch({executablePath:process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell'});
const ctx=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar'});
const page=await ctx.newPage();
await page.goto(BASE,{waitUntil:'networkidle'});
step('login tampil', await page.locator('#loginTitle').isVisible());
await page.screenshot({path:QA+'v2-login-390.png'});
await page.click('#loginBtn'); await page.waitForSelector('[data-screen="beranda"].active');
await page.waitForTimeout(600);
step('beranda aktif setelah login', true);
step('bottom nav 5 item', await page.locator('#bottomNav button').count()===5);
await page.screenshot({path:QA+'v2-beranda-390.png'});
// Utility: tanggal kemarin agar tidak bentrok data demo hari ini? data lokal kosong, pakai hari ini
await page.click('#bottomNav [data-nav="utility"]'); await page.waitForTimeout(300);
step('layar utility saja aktif', await page.locator('.screen.active').count()===1);
const meterText=await page.locator('#meter').inputValue();
const meterInfo=await page.locator('#meterInfo').innerText();
step('info tarif terpisah', /tarif/.test(meterInfo), meterInfo);
const dateLabel=await page.locator('#udateLabel').innerText();
step('label tanggal Indonesia', /Dipilih: \d+ (Jan|Feb|Mar|Apr|Mei|Jun|Jul|Agu|Sep|Okt|Nov|Des) \d{4}/.test(dateLabel), dateLabel);
await page.fill('#uvalue','20985.33'); await page.click('#previewBtn');
await page.waitForSelector('#uPreview.show');
const prev=await page.locator('#uPreview').innerText();
step('pratinjau 100 m3 Rp2.000.000', prev.includes('100')&&prev.includes('Rp2.000.000'), prev.replace(/\n/g,' | '));
await page.screenshot({path:QA+'v2-utility-390.png'});
await page.click('#saveUBtn'); await page.waitForTimeout(800);
step('utility tersimpan', (await page.locator('#uMsg').innerText()).includes('tersimpan'));
// POC
await page.click('#bottomNav [data-nav="poc"]'); await page.fill('#pcs','100676'); await page.click('#savePBtn'); await page.waitForTimeout(800);
step('POC tersimpan', (await page.locator('#pMsg').innerText()).includes('100.676'));
// Sparepart issue
await page.click('#bottomNav [data-nav="sparepart"]'); await page.fill('#qty','2');
await page.fill('#reason','Penggantian bearing slicer'); await page.fill('#job','WO-2026-001');
await page.click('#issueBtn'); await page.waitForTimeout(800);
step('Good Issue PENDING', (await page.locator('#sMsg').innerText()).toLowerCase().includes('menunggu persetujuan'));
step('badge antrean di nav', await page.locator('#bottomNav .dot').count()>=1);
// Laporan
await page.click('#bottomNav [data-nav="laporan"]'); await page.click('#repBtn'); await page.waitForTimeout(600);
const rep=await page.locator('#rOut').innerText();
step('laporan total Rp2.000.000', rep.includes('Rp2.000.000'), rep.replace(/\n/g,' | '));
// Logout, login sparepart, approve
await page.click('.topbar [data-logout]'); await page.waitForSelector('#loginTitle');
await page.fill('#email','sparepart@ess.demo'); await page.fill('#pass','Sparepart123!');
await page.click('#loginBtn'); await page.waitForSelector('[data-screen="beranda"].active'); await page.waitForTimeout(500);
await page.click('#bottomNav [data-nav="sparepart"]'); await page.waitForTimeout(400);
step('tombol Setujui tampil', await page.locator('[data-approve]').count()===1);
await page.screenshot({path:QA+'v2-approve-390.png'});
await page.click('[data-approve]'); await page.waitForTimeout(900);
step('approve berhasil stok 18', (await page.locator('#sMsg').innerText()).includes('Sisa stok sekarang 18'), await page.locator('#sMsg').innerText());
// Desktop
const ctx2=await browser.newContext({viewport:{width:1280,height:900},timezoneId:'Asia/Makassar'});
const p2=await ctx2.newPage(); await p2.goto(BASE,{waitUntil:'networkidle'});
await p2.evaluate(()=>localStorage.clear()); await p2.reload({waitUntil:'networkidle'});
await p2.click('#loginBtn'); await p2.waitForSelector('[data-screen="beranda"].active'); await p2.waitForTimeout(600);
step('sidebar desktop tampil', await p2.locator('.sidebar').isVisible());
await p2.screenshot({path:QA+'v2-beranda-desktop.png'});
await p2.click('#sideNav [data-nav="utility"]'); await p2.waitForTimeout(400);
await p2.screenshot({path:QA+'v2-utility-desktop.png'});
const html=await (await fetch(BASE)).text();
step('tanpa shift 0 di HTML', !html.includes('tanpa shift'));
step('tanpa JSON pre', !html.includes('<pre'));
fs.writeFileSync(QA+'v2-test-results.json',JSON.stringify({base:BASE,results,pass:results.filter(r=>r.ok).length,total:results.length},null,2));
await browser.close();
console.log(results.filter(r=>r.ok).length+'/'+results.length+' PASS');
process.exit(results.every(r=>r.ok)?0:1);
