// Uji fungsi alur utama ESS sesudah perbaikan slop — staging lokal saja.
// Jalankan: node qa/slop-audit/fix-test.mjs   (server 127.0.0.1:3333, data seed QA)
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = 'http://127.0.0.1:3333';
const PASS = 'UjiFeedback123!Baru9';
const results = [];
const check = (n, ok, d='') => { results.push({n, ok:!!ok, d:String(d).slice(0,200)}); console.log(ok?'PASS':'FAIL', n, d); };
const browser = await chromium.launch();
async function login(nik) {
  const ctx = await browser.newContext({ viewport:{width:390,height:844}, acceptDownloads:true });
  const page = await ctx.newPage();
  const errors = [];
  page.on('console', m => { if (m.type()==='error') errors.push(m.text()); });
  page.on('pageerror', e => errors.push(String(e)));
  page.on('dialog', d => d.accept());
  await page.goto(BASE+'/#beranda', {waitUntil:'domcontentloaded'});
  await page.evaluate(() => { localStorage.clear(); sessionStorage.setItem('ess-splash','1'); });
  await page.reload({waitUntil:'domcontentloaded'});
  await page.fill('#username', nik); await page.fill('#pass', PASS); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', {timeout:10000}); await page.waitForTimeout(400);
  return {ctx, page, errors};
}
// 1. login 6 role
const roles = [['operator','900001'],['spv','900002'],['shiftleader','900003'],['sparepart','900004'],['management','900005'],['administrator','900006']];
const sessions = {};
for (const [role, nik] of roles) {
  sessions[role] = await login(nik);
  const greet = await sessions[role].page.textContent('#greetTitle');
  check('login '+role, /QA/.test(greet), greet);
}
// 2. utility simpan (operator): WBP/LWBP/Air/Solar hari ini (gas sudah tercatat)
{
  const {page, errors} = sessions.operator;
  await page.evaluate(() => { location.hash='#utility'; }); await page.waitForTimeout(500);
  await page.fill('#u_4','1150'); await page.fill('#u_5','1180');
  await page.fill('#u_1','1150'); await page.fill('#u_3','130');
  const cons = await page.textContent('#ucons_1');
  check('konsumsi listrik terhitung', /kWh/.test(cons), cons.trim());
  await page.click('#saveUBtn'); await page.waitForTimeout(1500);
  const msg = await page.textContent('#uMsg').catch(()=> '');
  const body = await page.evaluate(() => document.body.innerText);
  check('utility tersimpan', /tersimpan|Tersimpan/i.test(msg+body), msg.trim().slice(0,120));
  check('console error utility 0', errors.length===0, errors.join('|'));
}
// 3. POC simpan
{
  const {page} = sessions.operator;
  await page.evaluate(() => { location.hash='#poc'; }); await page.waitForTimeout(400);
  await page.fill('#pcs','100676'); await page.fill('#weight','0,45');
  await page.click('#savePBtn'); await page.waitForTimeout(1200);
  const body = await page.evaluate(() => document.body.innerText);
  check('POC tersimpan', /100\.676/.test(body));
}
// 4. Good Issue searchable + kirim (operator)
{
  const {page} = sessions.operator;
  await page.evaluate(() => { location.hash='#sparepart'; }); await page.waitForTimeout(500);
  const stockInHidden = await page.evaluate(() => document.getElementById('stockInCard').hidden);
  check('Barang Masuk tersembunyi untuk operator', stockInHidden===true);
  await page.fill('#matSearch','bearing'); await page.waitForTimeout(600);
  const listVisible = await page.evaluate(() => !document.getElementById('matList').hidden);
  check('pencarian material tampil', listVisible);
  await page.click('#matList .combo-item'); await page.waitForTimeout(300);
  await page.fill('#qty','2'); await page.fill('#reason','Penggantian bearing slicer'); await page.fill('#job','WO-2026-001');
  const total = await page.textContent('#matTotal');
  check('total nilai terhitung', /300\.000/.test(total), total);
  await page.click('#issueBtn'); await page.waitForTimeout(1500);
  const msg = await page.textContent('#sMsg');
  check('Good Issue terkirim', /terkirim/.test(msg), msg.trim().slice(0,120));
  // API Barang Masuk ditolak operator
  const status = await page.evaluate(async () => {
    const r = await fetch('/api/sparepart/stock-in', {method:'POST',
      headers:{'Content-Type':'application/json','Authorization':'Bearer '+localStorage.getItem('ess_t')},
      body: JSON.stringify({material_id:1,qty:1,date:new Date().toISOString().slice(0,10)})});
    return r.status; });
  check('API Barang Masuk ditolak non-Admin-Sparepart', status===403, 'status='+status);
}
// 5. Admin Sparepart: setujui + Barang Masuk
{
  const {page, errors} = sessions.sparepart;
  await page.reload({waitUntil:'domcontentloaded'}); await page.waitForTimeout(800);
  await page.evaluate(() => { location.hash='#sparepart'; }); await page.waitForTimeout(600);
  const stockInVisible = await page.evaluate(() => !document.getElementById('stockInCard').hidden);
  check('Barang Masuk tampil untuk Admin Sparepart', stockInVisible);
  const approve = page.locator('[data-screen=sparepart] [data-approve]').first();
  check('antrean persetujuan ada', await approve.count()>0);
  await approve.click(); await page.waitForTimeout(1500);
  await page.fill('#siMatSearch','bearing'); await page.waitForTimeout(600);
  await page.click('#siMatList .combo-item'); await page.waitForTimeout(300);
  await page.fill('#siQty','5');
  await page.click('#stockInBtn'); await page.waitForTimeout(1500);
  const msg = await page.textContent('#siMsg');
  check('Barang Masuk tersimpan', /tersimpan/.test(msg), msg.trim().slice(0,120));
  check('console error sparepart 0', errors.length===0, errors.join('|'));
}
// 6. Laporan + unduh Excel (management)
{
  const {page, errors} = sessions.management;
  await page.reload({waitUntil:'domcontentloaded'}); await page.waitForTimeout(800);
  await page.evaluate(() => { location.hash='#laporan'; }); await page.waitForTimeout(500);
  const body = await page.evaluate(() => document.body.innerText);
  check('laporan tampil', /Total biaya utility/.test(body));
  const dl = page.waitForEvent('download', {timeout:8000}).catch(()=>null);
  await page.click('#expXlsx');
  const download = await dl;
  check('unduh Excel laporan', !!download, download ? await download.suggestedFilename() : 'tidak ada unduhan');
  check('console error management 0', errors.length===0, errors.join('|'));
}
// 7. management tidak bisa input utility
{
  const {page} = sessions.management;
  await page.evaluate(() => { location.hash='#utility'; }); await page.waitForTimeout(500);
  const st = await page.evaluate(() => ({
    stickyHidden: document.getElementById('uSticky').hidden,
    inputDisabled: document.querySelector('[data-uinput]').disabled }));
  check('management mode pantau utility', st.stickyHidden && st.inputDisabled, JSON.stringify(st));
}
for (const s of Object.values(sessions)) await s.ctx.close();
await browser.close();
fs.writeFileSync(new URL('.', import.meta.url).pathname + 'fix-test-results.json', JSON.stringify(results,null,2));
const failed = results.filter(r=>!r.ok);
console.log(failed.length ? '\nGAGAL '+failed.length : '\nSEMUA LULUS ('+results.length+')');
process.exit(failed.length?1:0);
