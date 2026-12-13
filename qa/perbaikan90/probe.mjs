import fs from 'fs';
let chromium;
for (const p of ['playwright-core','/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch(e){}
}
const BASE='http://127.0.0.1:18090', PASS='QaStaging90x';
const OUT='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/perbaikan90/shots';
fs.mkdirSync(OUT,{recursive:true});
const R=[]; const check=(id,name,ok,detail='')=>{R.push({id,name,status:ok?'PASS':'FAIL',detail:String(detail).slice(0,300)});console.log(ok?'PASS':'FAIL',id,name,detail)};
const browser=await chromium.launch({executablePath:process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell',args:['--no-sandbox']});
async function login(user,width=390,dark=false){
  const ctx=await browser.newContext({viewport:{width,height:844},colorScheme:dark?'dark':'light'});
  const page=await ctx.newPage();
  const errs=[]; page.on('console',m=>{if(m.type()==='error')errs.push(m.text())}); page.on('pageerror',e=>errs.push(String(e)));
  await page.goto(BASE+'/',{waitUntil:'networkidle'});
  await page.fill('input[type="text"],input[name="username"],#username',user).catch(async()=>{await page.locator('input').first().fill(user)});
  await page.locator('input[type="password"]').first().fill(PASS);
  await page.locator('button[type="submit"],button:has-text("Masuk"),button:has-text("Login")').first().click();
  await page.waitForTimeout(1800);
  if(dark){await page.evaluate(()=>{localStorage.setItem('ess-theme','dark')});await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(1500);}
  return {ctx,page,errs};
}
const overflow=page=>page.evaluate(()=>Math.max(document.documentElement.scrollWidth,document.body.scrollWidth)-innerWidth);

// --- admin terang 390 ---
let {ctx,page,errs}=await login('administrator');
await page.screenshot({path:OUT+'/beranda-390-terang.png'});
check('NAV-01','urutan nav', await page.evaluate(()=>[...document.querySelectorAll('#bottomNav button')].map(b=>b.querySelector('span:last-child').textContent.trim()).join('|'))==='Beranda|Monitoring|Input|Lainnya|Profil',
  await page.evaluate(()=>[...document.querySelectorAll('#bottomNav button')].map(b=>b.querySelector('span:last-child').textContent.trim()).join('|')));
check('TOP-01','tanpa hamburger & avatar atas', await page.evaluate(()=>!document.getElementById('menuBtn')&&!document.getElementById('profileBtn')));
check('TOP-02','nama penuh', await page.evaluate(()=>document.querySelector('.topbar .brand b')?.textContent)==='Engineering Smart System');
check('HERO-01','hero tanpa pill meter', await page.evaluate(()=>!document.getElementById('opPill')&&document.getElementById('heroSub').textContent==='Ini keadaan plant Banjarmasin hari ini.'));
const bodyText=await page.evaluate(()=>document.body.innerText);
check('LBL-01','nol teks Terlambat di Beranda', !/terlambat/i.test(bodyText));
check('OVF-01','overflow beranda 390 = 0', (await overflow(page))<=0, await overflow(page));
// garis kuning geometri tiap slot
for(const route of ['beranda','monitoring']){
  await page.evaluate(r=>{location.hash='#'+r},route); await page.waitForTimeout(900);
  const g=await page.evaluate(()=>{const b=document.querySelector('#bottomNav button.active');if(!b)return null;
    const cs=getComputedStyle(b,'::before');const r=b.getBoundingClientRect();
    return {label:b.querySelector('span:last-child').textContent.trim(),left:cs.left,width:cs.width,slotW:r.width}});
  check('LINE-'+route,'garis aktif '+route, !!g, JSON.stringify(g));
}
// monitoring ringkasan default
check('MON-01','tab ringkasan aktif & section lain hidden', await page.evaluate(()=>
  document.querySelector('#monTabs [data-mon="ringkasan"]').getAttribute('aria-pressed')==='true'&&
  !document.getElementById('monRingkasan').hidden&&document.getElementById('monUtility').hidden&&document.getElementById('monKalibrasi').hidden));
check('MON-02','ringkasan ada diagram+angka', await page.evaluate(()=>
  !!document.querySelector('#monRingChart svg')&&document.querySelectorAll('#monRingSum .sumtile').length===4));
await page.screenshot({path:OUT+'/monitoring-ringkasan-390-terang.png'});
for(const tab of ['utility','kalibrasi','sparepart']){
  await page.click(`#monTabs [data-mon="${tab}"]`); await page.waitForTimeout(900);
  const vis=await page.evaluate(t=>{const ids=['monRingkasan','monUtility','monKalibrasi','monSparepart'];
    return ids.filter(id=>!document.getElementById(id).hidden).join(',')+' hash='+location.hash},tab);
  check('MON-'+tab,'tab '+tab+' menyaring', vis.startsWith('mon'+tab[0].toUpperCase()+tab.slice(1)), vis);
  await page.screenshot({path:`${OUT}/monitoring-${tab}-390-terang.png`});
}
check('MON-03','kalibrasi maks 5 baris + Lewat jadwal', await page.evaluate(async()=>{
  document.querySelector('#monTabs [data-mon="kalibrasi"]').click();await new Promise(r=>setTimeout(r,600));
  return document.querySelectorAll('#monCalList .row').length<=5 && /Lewat jadwal/.test(document.getElementById('monKalibrasi').innerText) && !/terlambat/i.test(document.getElementById('monKalibrasi').innerText)}));
// deep link lama
await page.goto(BASE+'/#monitoring?tab=utility',{waitUntil:'networkidle'}); await page.waitForTimeout(1200);
check('MON-04','deep-link lama tab=utility', await page.evaluate(()=>!document.getElementById('monUtility').hidden));
// profil dari navbar
await page.click('#navProfile'); await page.waitForTimeout(700);
check('PROF-01','panel profil terbuka dari navbar', await page.evaluate(()=>
  !document.getElementById('popPanel').hidden&&document.getElementById('navProfile').getAttribute('aria-expanded')==='true'&&document.getElementById('navProfile').classList.contains('active')));
await page.screenshot({path:OUT+'/profil-390-terang.png'});
await page.keyboard.press('Escape'); await page.waitForTimeout(400);
check('PROF-02','Escape menutup + fokus kembali', await page.evaluate(()=>
  document.getElementById('popPanel').hidden&&document.activeElement.id==='navProfile'));
// stok nama panjang
await page.evaluate(()=>{location.hash='#sparepart'}); await page.waitForTimeout(1200);
await page.screenshot({path:OUT+'/stok-390-terang.png'});
check('STOK-01','overflow stok 0 + nama utuh', (await overflow(page))<=0 &&
  await page.evaluate(()=>document.body.innerText.includes('WORMGEAR')&&getComputedStyle(document.querySelector('table.stocktbl .col-nama')).overflowWrap==='break-word'));
// laporan
await page.evaluate(()=>{location.hash='#laporan'}); await page.waitForTimeout(1500);
await page.screenshot({path:OUT+'/laporan-390-terang.png',fullPage:true});
const lap=await page.evaluate(()=>document.body.innerText);
check('LAP-01','laporan komposisi+pangsa+kelengkapan', /Komposisi biaya per meter/.test(lap)&&/Pangsa/.test(lap)&&/Kelengkapan tercatat/.test(lap));
check('LAP-02','laporan sparepart top + pangsa', /Sparepart disetujui bulan ini/.test(lap)&&/% dari total/.test(lap));
check('LAP-03','overflow laporan 0', (await overflow(page))<=0, await overflow(page));
// badge
check('BADGE-01','badge tampil angka/99+', await page.evaluate(()=>{const d=document.getElementById('bellDot');
  return d.hidden||/^\d+$|^99\+$/.test(d.textContent)}), await page.evaluate(()=>document.getElementById('bellDot').textContent+' hidden='+document.getElementById('bellDot').hidden));
check('ERR-01','tanpa error konsol', errs.length===0, errs.slice(0,3).join(' | '));
await ctx.close();

// --- gelap 390 + 320 ---
let d=await login('administrator',390,true);
await d.page.screenshot({path:OUT+'/beranda-390-gelap.png'});
await d.page.evaluate(()=>{location.hash='#monitoring'}); await d.page.waitForTimeout(1200);
await d.page.screenshot({path:OUT+'/monitoring-ringkasan-390-gelap.png'});
check('DARK-01','overflow gelap 0', (await overflow(d.page))<=0);
await d.ctx.close();
let s=await login('administrator',320,false);
await s.page.screenshot({path:OUT+'/beranda-320-terang.png'});
check('W320-01','overflow 320 = 0, brand utuh', (await overflow(s.page))<=0 &&
  await s.page.evaluate(()=>document.querySelector('.topbar .brand b').textContent==='Engineering Smart System'), await overflow(s.page));
await s.page.evaluate(()=>{location.hash='#sparepart'}); await s.page.waitForTimeout(1000);
await s.page.screenshot({path:OUT+'/stok-320-terang.png'});
check('W320-02','overflow stok 320 = 0', (await overflow(s.page))<=0, await overflow(s.page));
await s.ctx.close();

// --- role konsistensi ---
for(const [user,label] of [['operator1','operator'],['sparepart1','sparepart'],['manager1','management']]){
  let r=await login(user);
  const nav=await r.page.evaluate(()=>[...document.querySelectorAll('#bottomNav button')].map(b=>b.querySelector('span:last-child').textContent.trim()).join('|'));
  check('ROLE-'+label,'nav identik '+label, nav==='Beranda|Monitoring|Input|Lainnya|Profil', nav);
  await r.page.screenshot({path:`${OUT}/beranda-${label}-390-terang.png`});
  await r.ctx.close();
}
await browser.close();
fs.writeFileSync('/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/perbaikan90/results.json',JSON.stringify(R,null,2));
const fail=R.filter(x=>x.status==='FAIL').length;
console.log(`TOTAL ${R.length-fail}/${R.length} PASS, ${fail} FAIL`);
process.exit(fail?1:0);
