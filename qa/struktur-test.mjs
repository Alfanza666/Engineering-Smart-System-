import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3333', PASS='UjiStruktur123!Baru9';
const OUT='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/struktur';
const results=[]; const check=(n,ok,d='')=>{results.push({n,ok:!!ok,d:String(d).slice(0,180)});console.log(ok?'PASS':'FAIL',n,d)};
const browser=await chromium.launch();
async function login(nik,w=390,h=844){
  const ctx=await browser.newContext({viewport:{width:w,height:h},acceptDownloads:true});
  const page=await ctx.newPage(); const errors=[];
  page.on('console',m=>{if(m.type()==='error')errors.push(m.text())});
  page.on('pageerror',e=>errors.push(String(e))); page.on('dialog',d=>d.accept());
  await page.goto(BASE+'/#beranda',{waitUntil:'domcontentloaded'});
  await page.evaluate(()=>{localStorage.clear();sessionStorage.setItem('ess-splash','1')});
  await page.reload({waitUntil:'domcontentloaded'});
  await page.fill('#username',nik); await page.fill('#pass',PASS); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi',{timeout:10000}); await page.waitForTimeout(500);
  return{ctx,page,errors};
}
async function shot(page,name){await page.screenshot({path:OUT+'/'+name+'.png',fullPage:true})}
async function go(page,hash){await page.evaluate(h=>{location.hash=h},hash);await page.waitForTimeout(450)}

// Operator
const op=await login('900001');
{
  const nav=await op.page.evaluate(()=>[...document.querySelectorAll('#bottomNav button')].map(b=>b.textContent.trim()));
  check('nav Beranda Monitoring Input Peringatan Lainnya',JSON.stringify(nav.map(x=>x.replace(/[0-9]+$/,'')))===JSON.stringify(['Beranda','Monitoring','Input','Peringatan','Lainnya']),nav.join('|'));
  const kpiBox=await op.page.evaluate(()=>{const ks=[...document.querySelectorAll('#kpiRow .kpi')];return{top:ks.map(k=>Math.round(k.getBoundingClientRect().top)),n:ks.length}});
  check('KPI 4 sejajar satu baris',kpiBox.n===4&&new Set(kpiBox.top).size===1,JSON.stringify(kpiBox));
  const fonts=await op.page.evaluate(()=>{const g=s=>parseFloat(getComputedStyle(document.querySelector(s)).fontSize);
    return{hero:g('#greetTitle'),kpi:g('.kpi-num'),body:parseFloat(getComputedStyle(document.body).fontSize)}});
  check('font hero<=20 kpi<=20 body>=14',fonts.hero<=20&&fonts.kpi<=20&&fonts.body>=14,JSON.stringify(fonts));
  await shot(op.page,'beranda-operator-390');
  // quick action
  await op.page.click('#quickBtn'); await op.page.waitForTimeout(400);
  const quick=await op.page.evaluate(()=>[...document.querySelectorAll('[data-quick]')].map(b=>b.textContent.trim().slice(0,30)));
  check('quick action 2 item utility+pemakaian',quick.length===2,quick.join('|'));
  await shot(op.page,'quick-action-390');
  await op.page.click('[data-quick="utility-input"]'); await op.page.waitForTimeout(500);
  check('quick -> Input Utility',await op.page.evaluate(()=>location.hash)==='#utility-input');
  // duplikat: tanggal kemarin sudah lengkap sebagian -> banner + field disabled
  const y=new Date(Date.now()-864e5).toISOString().slice(0,10);
  await op.page.fill('#udate',y); await op.page.waitForTimeout(400);
  const dup=await op.page.evaluate(()=>({msg:document.getElementById('uDupMsg').textContent,dis:document.getElementById('u_1').disabled}));
  check('duplikat banner + field terkunci',/sudah tercatat/.test(dup.msg)&&dup.dis,dup.msg.slice(0,80));
  await shot(op.page,'input-utility-duplikat-390');
  await go(op.page,'#monitoring'); await shot(op.page,'monitoring-utility-390');
  await op.page.click('#monTabs [data-mon="sparepart"]'); await op.page.waitForTimeout(400);
  await shot(op.page,'monitoring-sparepart-390');
  await go(op.page,'#utility-riwayat'); await shot(op.page,'riwayat-utility-390');
  await go(op.page,'#sparepart'); await shot(op.page,'stok-390');
  await go(op.page,'#sparepart-pakai'); await shot(op.page,'pemakaian-390');
  await go(op.page,'#sparepart-riwayat'); await shot(op.page,'riwayat-pemakaian-390');
  await go(op.page,'#sparepart-input'); await op.page.waitForTimeout(300);
  const locked=await op.page.evaluate(()=>({locked:!document.getElementById('stockInLocked').hidden,form:document.getElementById('stockInCard').hidden}));
  check('Input Stok terkunci operator',locked.locked&&locked.form,JSON.stringify(locked));
  await shot(op.page,'input-stok-terkunci-390');
  await go(op.page,'#peringatan'); await shot(op.page,'peringatan-390');
  await go(op.page,'#laporan'); await shot(op.page,'laporan-ringkasan-390');
  for(const sec of ['utility','poc','sparepart']){
    await op.page.click(`#repTabs [data-rep="${sec}"]`); await op.page.waitForTimeout(350);
    const vis=await op.page.evaluate(s=>!document.getElementById('repPanel-'+s).hidden,sec);
    check('laporan section '+sec,vis);
    await shot(op.page,'laporan-'+sec+'-390');
  }
  const overflow=await op.page.evaluate(()=>document.documentElement.scrollWidth-innerWidth);
  check('tanpa overflow horizontal',overflow<=0,'overflow='+overflow);
  check('console error operator 0',op.errors.length===0,op.errors.join('|'));
}
// Management overview
const mg=await login('900005');
{
  const ov=await mg.page.evaluate(()=>({hidden:document.getElementById('overviewCard').hidden,
    tiles:document.querySelectorAll('#ovGrid .ovtile').length,
    meters:document.querySelectorAll('#ovMeters tbody tr').length,
    text:document.getElementById('overviewCard').innerText.slice(0,300)}));
  check('overview management lengkap',!ov.hidden&&ov.tiles>=8&&ov.meters===5,JSON.stringify(ov).slice(0,160));
  await shot(mg.page,'beranda-management-390');
  check('console error management 0',mg.errors.length===0,mg.errors.join('|'));
}
// Admin Sparepart input stok
const sp=await login('900004');
{
  await go(sp.page,'#sparepart-input');
  const vis=await sp.page.evaluate(()=>!document.getElementById('stockInCard').hidden);
  check('Input Stok tampil Admin Sparepart',vis);
  await shot(sp.page,'input-stok-admin-390');
}
// Desktop beranda + monitoring
const dk=await login('900005',1440,900);
await shot(dk.page,'beranda-management-desktop');
await go(dk.page,'#monitoring'); await shot(dk.page,'monitoring-desktop');
await go(dk.page,'#laporan'); await shot(dk.page,'laporan-desktop');
const side=await dk.page.evaluate(()=>document.getElementById('sideNav').innerText);
check('sidebar grouping halaman terpisah',/Input Utility/.test(side)&&/Input Stok/.test(side)===false&&/Riwayat Pemakaian/.test(side),side.replace(/\n/g,'|').slice(0,160));
await browser.close();
fs.writeFileSync(OUT+'/test-results.json',JSON.stringify(results,null,2));
const fail=results.filter(r=>!r.ok);
console.log('TOTAL',results.length-fail.length+'/'+results.length);
process.exit(fail.length?1:0);
