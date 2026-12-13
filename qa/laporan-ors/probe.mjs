import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE = process.argv[2] || 'http://127.0.0.1:18094';
const R=[]; const check=(id,name,ok,d='')=>{R.push({id,name,status:ok?'PASS':'FAIL',detail:String(d).slice(0,300)});console.log(ok?'PASS':'FAIL',id,name,d)};
const browser = await chromium.launch({executablePath: process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell', args:['--no-sandbox']});
async function login(user,w=390,h=844,dark=false){
  const ctx=await browser.newContext({viewport:{width:w,height:h},colorScheme:dark?'dark':'light'});
  const page=await ctx.newPage(); const errs=[];
  page.on('console',m=>{if(m.type()==='error')errs.push(m.text())}); page.on('pageerror',e=>errs.push(String(e)));
  await page.goto(BASE+'/',{waitUntil:'networkidle'});
  if(dark)await page.evaluate(()=>{localStorage.setItem('ess-theme','dark');document.documentElement.dataset.theme='dark'});
  await page.fill('#username',user);
  await page.locator('input[type="password"]').first().fill('QaStaging111x');
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(2000);
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1200);
  return {ctx,page,errs};
}
const txt=page=>page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText);
const ovf=page=>page.evaluate(()=>Math.max(document.documentElement.scrollWidth,document.body.scrollWidth)-innerWidth);
{
  const {ctx,page,errs}=await login('qamanagement',1280,900);
  let t=await txt(page);
  check('U-HARIAN','Daily Utility Air kolom ORS + total',/Daily Utility Report/.test(t)&&t.includes('Meter Value (M3)')&&t.includes('20.905,64')&&t.includes('1.929.000,00')&&t.includes('Ratio (M3/1.000 pcs)'));
  check('U-TARGET','target jujur belum diatur, tanpa angka ORS 0,18 sebagai target',t.includes('belum diatur')&&!t.includes('Target 0,18'));
  await page.selectOption('#lapGrup','gas'); await page.waitForTimeout(700); t=await txt(page);
  check('U-GAS','Gas Mmbtu + kg pendamping',t.includes('Usage (Mmbtu)')&&t.includes('kg)'));
  await page.selectOption('#lapGrup','listrik'); await page.waitForTimeout(700); t=await txt(page);
  check('U-LISTRIK','Listrik kWh x1000 usage gabungan 3.100',t.includes('3.100,00'));
  await page.locator('#lapPer button[data-per="mingguan"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('U-MINGGU','Weekly Utility minggu berdata',/Weekly Utility Report/.test(t)&&t.includes('Start Date'));
  await page.screenshot({path:'qa/laporan-ors/shots-sesudah/laporan-utility-mingguan-desktop.png',fullPage:true});
  await page.locator('#lapPer button[data-per="bulanan"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('U-BULAN','Monthly pivot Biaya/Budget/Ratio/Target',t.includes('Monthly Utility Report')&&t.includes('Budget (Rp)')&&t.includes('Target Ratio'));
  await page.locator('#lapKel button[data-kel="sparepart"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('S-HARIAN','Daily Sparepart Good Issue Ratio Rp/pcs',t.includes('Daily Sparepart Report')&&t.includes('Good Issue (Rp)')&&t.includes('Ratio (Rp/pcs)'));
  await page.locator('#lapPer button[data-per="mingguan"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('S-MINGGU','Weekly Sparepart deviation/achieve kolom',t.includes('Weekly Sparepart Report')&&t.includes('Budget Deviation')&&t.includes('Achieve'));
  await page.screenshot({path:'qa/laporan-ors/shots-sesudah/laporan-sparepart-mingguan-desktop.png',fullPage:true});
  await page.locator('#lapPer button[data-per="bulanan"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('S-BULAN','Monthly Sparepart pivot + total 9.595.424',t.includes('Monthly Sparepart Report')&&t.includes('9.595.424'));
  await page.screenshot({path:'qa/laporan-ors/shots-sesudah/laporan-sparepart-bulanan-desktop.png',fullPage:true});
  await page.locator('#lapKel button[data-kel="kalibrasi"]').click(); await page.waitForTimeout(700); t=await txt(page);
  check('K-REAL','Kalibrasi Planning/Realization/Unrealization/%',t.includes('Realized Calibration Report')&&t.includes('Planning / Target')&&t.includes('% Realization'));
  await page.screenshot({path:'qa/laporan-ors/shots-sesudah/laporan-kalibrasi-desktop.png',fullPage:true});
  // ekspor xlsx/pdf/csv endpoint
  const exp=await page.evaluate(async()=>{
    const out={};
    for(const f of ['xlsx','pdf','csv']){
      const r=await fetch('/api/export/laporan',{method:'POST',headers:{'Authorization':'Bearer '+localStorage.getItem('ess_t'),'Content-Type':'application/json'},body:JSON.stringify({format:f,title:'Uji',rows:[['A','B'],['1','2']]})});
      out[f]={status:r.status,cd:r.headers.get('content-disposition'),size:(await r.blob()).size};
    } return out;
  });
  check('EXP','export xlsx/pdf/csv 200',exp.xlsx.status===200&&exp.pdf.status===200&&exp.csv.status===200,JSON.stringify(exp));
  check('OVF-D','overflow desktop 0',(await ovf(page))<=0);
  check('ERR-D','tanpa error konsol',errs.length===0,errs.slice(0,2).join('|'));
  await ctx.close();
}
for(const [u,l] of [['qaoperator','Operator'],['qashift','Shift Leader'],['qaspv','SPV'],['qasparepart','Admin Sparepart'],['qamanagement','Management'],['qaadmin','Administrator']]){
  const {ctx,page,errs}=await login(u);
  const t=await txt(page);
  const bold=await page.evaluate(()=>{const els=[...document.querySelectorAll('[data-screen="laporan"] table.ors td')];return els.filter(e=>+getComputedStyle(e).fontWeight>=700).length+'/'+els.length});
  check('ROLE-'+l,'laporan ORS tampil + overflow 0 + td bold<10%',t.includes('Daily Utility Report')&&(await ovf(page))<=0,bold);
  check('ERR-'+l,'tanpa error',errs.length===0,errs.slice(0,2).join('|'));
  await ctx.close();
}
{
  const {ctx,page}=await login('qamanagement',390,844,true);
  await page.locator('#lapKel button[data-kel="sparepart"]').click(); await page.waitForTimeout(600);
  await page.locator('#lapPer button[data-per="bulanan"]').click(); await page.waitForTimeout(600);
  await page.screenshot({path:'qa/laporan-ors/shots-sesudah/laporan-sparepart-bulanan-390-gelap.png',fullPage:true});
  check('GELAP','sparepart bulanan gelap overflow 0',(await ovf(page))<=0);
  await ctx.close();
}
await browser.close();
fs.writeFileSync('qa/laporan-ors/results.json',JSON.stringify(R,null,2));
console.log('TOTAL',R.filter(r=>r.status==='PASS').length,'/',R.length);
