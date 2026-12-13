import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3333', PASS='UjiStruktur123!Baru9';
const OUT=new URL('.',import.meta.url).pathname;
const results=[],measures={};
const check=(n,ok,d='')=>{results.push({n,ok:!!ok,d:String(d).slice(0,300)});console.log(ok?'PASS':'FAIL',n,d)};
const browser=await chromium.launch();
async function login(nik,w=390,h=844,scheme='light'){
  const ctx=await browser.newContext({viewport:{width:w,height:h},colorScheme:scheme});
  const page=await ctx.newPage();const errors=[];
  page.on('console',m=>{if(m.type()==='error')errors.push(m.text())});
  page.on('pageerror',e=>errors.push(String(e)));page.on('dialog',d=>d.accept());
  await page.goto(BASE+'/#beranda',{waitUntil:'domcontentloaded'});
  await page.evaluate(()=>{localStorage.clear();sessionStorage.setItem('ess-splash','1')});
  await page.reload({waitUntil:'domcontentloaded'});
  await page.fill('#username',nik);await page.fill('#pass',PASS);await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi',{timeout:10000});await page.waitForTimeout(800);
  return{ctx,page,errors};
}
const MEASURE=()=>{
  const r=s=>{const e=document.querySelector(s);if(!e||e.hidden)return null;const b=e.getBoundingClientRect();return{top:Math.round(b.top+scrollY),bottom:Math.round(b.bottom+scrollY),h:Math.round(b.height),w:Math.round(b.width)}};
  const fs=s=>{const e=document.querySelector(s);return e?parseFloat(getComputedStyle(e).fontSize):null};
  const beranda=document.querySelector('[data-screen="beranda"]');
  const clipped=[...beranda.querySelectorAll('.kpi-label,.kpi-sub,.ubox-name,.ubox-big,.ubox-sub,.utrend,.cost-amt,.cost-amt2,.cost-col .cl,.seg3 button')]
    .filter(e=>e.scrollWidth>e.clientWidth+1).map(e=>e.textContent.trim()+' '+e.scrollWidth+'>'+e.clientWidth);
  const ring=document.querySelector('.ring');
  let ringInfo=null;
  if(ring){const rb=ring.getBoundingClientRect();const txt=ring.querySelector('text');
    const tb=txt.getBBox();const cx=28,cy=28,rIn=24-3;
    const corners=[[tb.x,tb.y],[tb.x+tb.width,tb.y],[tb.x,tb.y+tb.height],[tb.x+tb.width,tb.y+tb.height]];
    const maxD=Math.max(...corners.map(([x,y])=>Math.hypot(x-cx,y-cy)));
    ringInfo={w:Math.round(rb.width),text:txt.textContent,fontSize:txt.getAttribute('font-size'),texts:ring.querySelectorAll('text').length,maxCornerDist:+maxD.toFixed(1),rIn,margin:+(rIn-maxD).toFixed(1)};}
  const strokes=[...beranda.querySelectorAll('svg')].map(e=>getComputedStyle(e).strokeWidth).filter(Boolean);
  const navBtns=[...document.querySelectorAll('#bottomNav button')].map(b=>b.textContent.trim());
  const bellDots=[...document.querySelectorAll('.dot')].filter(e=>{const b=e.getBoundingClientRect();return b.width>0&&!e.hidden}).length;
  const seg=[...document.querySelectorAll('.seg3 button')].map(b=>({t:b.textContent.trim(),sw:b.scrollWidth,cw:b.clientWidth,h:Math.round(b.getBoundingClientRect().height)}));
  return{scrollH:document.documentElement.scrollHeight,overflowX:document.documentElement.scrollWidth-document.documentElement.clientWidth,
    hero:r('.hero'),kpiRow:r('#kpiRow'),cost:r('.costcard'),util:r('.utilboxes'),
    uboxes:[...document.querySelectorAll('#uboxList .ubox')].map(e=>Math.round(e.getBoundingClientRect().height)),
    fonts:{sapaan:fs('.hero h1'),judul:fs('.costhead h2'),kpi:fs('.kpi-num'),util:fs('.ubox-big'),spare:fs('.cost-amt'),label:fs('.kpi-label'),sub:fs('.ubox-sub'),tren:fs('.utrend')},
    clipped,ringInfo,seg,navBtns,bellDots,
    strokeSet:[...new Set(strokes)],
    trendText:[...document.querySelectorAll('.utrend')].map(e=>e.textContent.trim()),
    pmcmwo:(beranda.innerText.match(/Maintenance|Work Order|Overdue PM/g)||[]).length};
};
for(const[nik,name]of[['900001','operator'],['900005','management']]){
  const{ctx,page,errors}=await login(nik);
  const m=await page.evaluate(MEASURE);measures[name]=m;
  check(name+' sapaan ≤18',m.fonts.sapaan<=18,m.fonts.sapaan);
  check(name+' judul ≤14',m.fonts.judul<=14,m.fonts.judul);
  check(name+' KPI ≤17',m.fonts.kpi<=17,m.fonts.kpi);
  check(name+' utility ≤15.5',m.fonts.util<=15.5,m.fonts.util);
  check(name+' sparepart ≤15.5',m.fonts.spare<=15.5,m.fonts.spare);
  check(name+' label ≥12',m.fonts.label>=12&&m.fonts.sub>=12&&m.fonts.tren>=12,JSON.stringify(m.fonts));
  check(name+' tidak ada teks terpotong',m.clipped.length===0,m.clipped.join(';'));
  check(name+' ring teks aman margin ≥3',m.ringInfo&&m.ringInfo.margin>=3&&m.ringInfo.texts===1,JSON.stringify(m.ringInfo));
  check(name+' tab tidak terpotong sentuh ≥44',m.seg.every(x=>x.sw<=x.cw+1&&x.h>=44),JSON.stringify(m.seg));
  check(name+' blok sparepart ≤144',m.cost.h<=144,m.cost.h);
  check(name+' Beranda ≤844',m.scrollH<=844,m.scrollH);
  check(name+' ubox 96-112',m.uboxes.every(x=>x>=96&&x<=112),m.uboxes.join(','));
  check(name+' nav Laporan bukan Peringatan',m.navBtns.some(t=>/Laporan/.test(t))&&!m.navBtns.some(t=>/Peringatan/.test(t)),m.navBtns.join('|'));
  check(name+' badge satu tempat',m.bellDots<=1,m.bellDots);
  check(name+' tren tanpa kata pembanding',!m.trendText.some(t=>/kemarin|minggu lalu|bulan lalu/.test(t)),m.trendText.join('|'));
  check(name+' PM/CM/WO 0',m.pmcmwo===0,m.pmcmwo);
  check(name+' overflowX 0',m.overflowX===0,m.overflowX);
  check(name+' console error 0',errors.length===0,errors.join(';'));
  await page.screenshot({path:OUT+'beranda-'+name+'-390.png'});
  await page.screenshot({path:OUT+'beranda-'+name+'-390-full.png',fullPage:true});
  // tab minggu klik
  await page.click('.seg3 button[data-period="week"]');await page.waitForTimeout(400);
  const m2=await page.evaluate(MEASURE);
  check(name+' tab Minggu aktif tanpa potong',m2.clipped.length===0,m2.clipped.join(';'));
  // lonceng popover ada tautan peringatan
  await page.click('#bellBtn');await page.waitForTimeout(300);
  const pop=await page.evaluate(()=>document.getElementById('popPanel').innerText);
  check(name+' popover lonceng tautan peringatan',/Lihat semua peringatan/.test(pop),pop.slice(0,120));
  await page.screenshot({path:OUT+'popover-lonceng-'+name+'-390.png'});
  await ctx.close();
}
// 360px + gelap
const{ctx,page}=await login('900001',360,800,'dark');
await page.evaluate(()=>{document.documentElement.dataset.theme='dark'});
await page.waitForTimeout(400);
const m360=await page.evaluate(MEASURE);measures['360-gelap']=m360;
check('360 gelap tab tidak terpotong',m360.seg.every(x=>x.sw<=x.cw+1),JSON.stringify(m360.seg));
check('360 gelap overflowX 0',m360.overflowX===0,m360.overflowX);
check('360 gelap clipped 0',m360.clipped.length===0,m360.clipped.join(';'));
await page.screenshot({path:OUT+'beranda-operator-360-gelap.png'});
await ctx.close();
// desktop
const d=await login('900005',1280,900);
await d.page.screenshot({path:OUT+'beranda-management-desktop.png'});
await d.ctx.close();
await browser.close();
fs.writeFileSync(OUT+'probe-results.json',JSON.stringify({results,measures},null,2));
const fail=results.filter(x=>!x.ok);
console.log('TOTAL',results.length-fail.length+'/'+results.length,'PASS');
process.exit(fail.length?1:0);
