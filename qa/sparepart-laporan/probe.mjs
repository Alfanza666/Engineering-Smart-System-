import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE = process.argv[2] || 'http://127.0.0.1:18092';
const PASS = 'QaStaging111x';
const R = [];
const check = (id,name,ok,detail='') => { R.push({id,name,status:ok?'PASS':'FAIL',detail:String(detail).slice(0,400)}); console.log(ok?'PASS':'FAIL',id,name,detail); };
const browser = await chromium.launch({executablePath: process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell', args:['--no-sandbox']});
async function login(user,width=390,height=844,dark=false){
  const ctx = await browser.newContext({viewport:{width,height}, colorScheme:dark?'dark':'light'});
  const page = await ctx.newPage();
  const errs=[]; page.on('console',m=>{if(m.type()==='error')errs.push(m.text())}); page.on('pageerror',e=>errs.push(String(e)));
  await page.goto(BASE+'/',{waitUntil:'networkidle'});
  if(dark) await page.evaluate(()=>localStorage.setItem('ess-theme','dark'));
  await page.fill('#username',user);
  await page.locator('input[type="password"]').first().fill(PASS);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(2200);
  return {ctx,page,errs};
}
const overflow = page => page.evaluate(()=>Math.max(document.documentElement.scrollWidth,document.body.scrollWidth)-innerWidth);

// Kartu + Laporan management 390 terang
{
  const {ctx,page,errs} = await login('qamanagement');
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(900);
  const card = await page.evaluate(()=>{
    const el=document.querySelector('.costcard'); const r=el.getBoundingClientRect();
    const titles=[...el.querySelectorAll('.cost-bars path title')].map(t=>t.textContent);
    const sum=titles.reduce((a,t)=>a+Number(t.split(': Rp')[1].replace(/\./g,'')),0);
    return {h:r.height, text:el.innerText, sum, titles,
      ring:el.querySelector('.ring text')?.textContent,
      ringLabel:el.querySelector('.ring-label')?.textContent,
      pill:document.getElementById('costPill').textContent,
      heroSub:document.getElementById('heroSub').textContent};
  });
  check('KARTU-01','tinggi kartu 390 <=220px', card.h<=220, card.h.toFixed(1)+'px');
  check('KARTU-02','jumlah bar = angka utama Rp9.595.424', card.sum===9595424, 'sum='+card.sum+' '+card.titles.join(' | '));
  check('KARTU-03','ring state D kosong berlabel anggaran, bukan 100%', card.ring==='—'&&card.ringLabel==='anggaran'&&card.pill==='Anggaran belum diatur', JSON.stringify(card.ring)+'/'+card.ringLabel+'/'+card.pill);
  check('KARTU-04','teks terlarang tidak ada', !/Titik berongga|Cincin emas|Total Rp993|tertinggi|hari ada pengeluaran|Menunggu persetujuan|disetujui dari total/.test(card.text), card.text.replace(/\n/g,' · '));
  check('KARTU-05','tren label bulan berjalan', /Tren harian · 1–13 Des/.test(card.text)&&/hari ini/.test(card.text));
  check('HERO-01','hero management konkret, bukan generik', /Biaya per 1\.000 pcs bulan ini Rp100\.533/.test(card.heroSub), card.heroSub);
  check('OVF-01','overflow beranda 390 = 0', (await overflow(page))<=0, await overflow(page));
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1500);
  const lap = await page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText);
  check('LAP-01','narasi Dept Head persis spec', lap.includes('Biaya per 1.000 pcs naik 7,5% menjadi Rp100.533. Total biaya utility naik 14,0% dan POC naik 6,0%; penggerak terbesar Gas LPG (+Rp9,65 jt).'));
  check('LAP-02','satu pemilih bulan + label basis terlihat', await page.evaluate(()=>!!document.getElementById('lapMonth')&&document.getElementById('lapBasis').textContent.includes('tanggal 1–10 vs tanggal 1–10 November 2026')));
  check('LAP-03','hero biaya/1000 + total + POC irisan', lap.includes('Rp100.533')&&lap.includes('Rp88.408.909')&&lap.includes('879.402 pcs')&&!lap.includes('950.744'));
  check('LAP-04','strip kelengkapan Solar', lap.includes('Utility tercatat 10 dari 10 hari · POC 11 dari 10 hari · Solar baru tercatat 1 dari 10 hari'));
  check('LAP-05','komposisi urut + pangsa', lap.indexOf('Gas LPG')<lap.indexOf('Listrik LWBP')&&lap.includes('50,3%')&&lap.includes('2.308,45 kg')&&lap.includes('100,43 Mmbtu'));
  check('LAP-06','sparepart peringkat + anggaran kalimat', lap.includes('Rp9.595.424')&&lap.includes('WORMGEAR VF49')&&lap.includes('52% dari total')&&lap.includes('Anggaran bulanan belum diatur'));
  check('LAP-07','tanpa tab silo / 7 hari / 14 hari / 8 tile', !/Ringkasan 7 hari|Hasil produksi 14 hari|Biaya utility 14 hari|Ringkasan manajemen|Kalibrasi bulan ini|Status input/.test(lap));
  check('OVF-02','overflow laporan 390 = 0', (await overflow(page))<=0, await overflow(page));
  // Ganti bulan ke November: semua blok berubah
  await page.selectOption('#lapMonth','2026-11'); await page.waitForTimeout(1500);
  const nov = await page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText);
  check('LAP-08','November dari pemilih: total/POC/ratio/komposisi/strip', nov.includes('Rp263.061.521')&&nov.includes('2.558.944 pcs')&&nov.includes('Rp102.801')&&nov.includes('47,9%')&&nov.includes('Solar baru tercatat 13 dari 30 hari')&&nov.includes('6.536,25 kg')&&nov.includes('284,37 Mmbtu'));
  check('LAP-09','November tanpa pembanding jujur', nov.includes('Belum ada pembanding Oktober 2026'));
  check('LAP-10','label unduh ikut bulan tampil', nov.includes('Unduh laporan November 2026'));
  // Ekspor CSV bulan tampil = cermin layar, hari kosong sel kosong
  const csv = await page.evaluate(async()=>{
    const r=await fetch('/api/export/report?period=monthly&month=2026-12&format=csv',{headers:{'Authorization':'Bearer '+localStorage.getItem('ess_t')}});
    return {name:r.headers.get('content-disposition'), text:await r.text()};
  });
  check('EXP-01','CSV nama laporan-bulanan + narasi + basis', /laporan-bulanan-2026-12\.csv/.test(csv.name||'')&&csv.text.includes('naik 7,5% menjadi Rp100.533')&&csv.text.includes('tanggal 1–10'));
  check('EXP-02','CSV hari kosong sel kosong, bukan Belum diisi/Rp0', !/Belum diisi/.test(csv.text)&&/2026-12-11;;/.test(csv.text), (csv.text.match(/2026-12-11[^\n]*/)||[])[0]);
  check('ERR-01','tanpa error konsol management', errs.length===0, errs.slice(0,3).join(' | '));
  await ctx.close();
}
// Semua role: kartu + laporan + hero
for (const [user,label] of [['qaoperator','Operator'],['qashift','Shift Leader'],['qaspv','SPV'],['qasparepart','Admin Sparepart'],['qamanagement','Management'],['qaadmin','Administrator']]){
  const {ctx,page,errs} = await login(user);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(800);
  const b = await page.evaluate(()=>({kartu:document.querySelector('.costcard')?.innerText||'',hero:document.getElementById('heroSub').textContent}));
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1300);
  const l = await page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText);
  check('ROLE-'+label,'kartu ramping + laporan narasi + hero per role',
    b.kartu.includes('Rp9.595.424')&&!b.kartu.includes('100%')&&l.includes('naik 7,5% menjadi Rp100.533')&&!/Ini keadaan plant/.test(b.hero),
    'hero: '+b.hero);
  check('ROLE-ERR-'+label,'tanpa error konsol '+label, errs.length===0, errs.slice(0,2).join(' | '));
  await ctx.close();
}
// 360 + gelap + desktop
{
  const {ctx,page} = await login('qaoperator',360,800,false);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(800);
  const h = await page.evaluate(()=>document.querySelector('.costcard').getBoundingClientRect().height);
  check('KARTU-360','tinggi kartu 360 <=236px + overflow 0', h<=236&&(await overflow(page))<=0, h.toFixed(1)+'px ovf='+(await overflow(page)));
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1300);
  check('LAP-360','overflow laporan 360 = 0', (await overflow(page))<=0, await overflow(page));
  await ctx.close();
}
{
  const {ctx,page} = await login('qamanagement',390,844,true);
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1300);
  check('DARK-01','laporan gelap overflow 0 + narasi terbaca', (await overflow(page))<=0&&(await page.evaluate(()=>document.getElementById('lapNarasi').textContent.includes('Rp100.533'))));
  await ctx.close();
}
{
  const {ctx,page} = await login('qamanagement',1280,900,false);
  await page.evaluate(()=>{location.hash='#beranda'}); await page.waitForTimeout(800);
  const h = await page.evaluate(()=>document.querySelector('.costcard').getBoundingClientRect().height);
  await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1300);
  const lap = await page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText);
  check('DESKTOP-01','desktop kartu + laporan sama, overflow 0', h<=240&&lap.includes('naik 7,5%')&&(await overflow(page))<=0, 'kartu '+h.toFixed(1)+'px ovf='+(await overflow(page)));
  await ctx.close();
}
await browser.close();
fs.writeFileSync('qa/sparepart-laporan/results.json', JSON.stringify(R,null,2));
const fail = R.filter(x=>x.status==='FAIL').length;
console.log(`TOTAL ${R.length-fail}/${R.length} PASS, ${fail} FAIL`);
process.exit(fail?1:0);
