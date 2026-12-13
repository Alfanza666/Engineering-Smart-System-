import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
const BASE='http://127.0.0.1:3333', PASS='UjiStruktur123!Baru9';
const OUT='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/struktur';
const res=[];const check=(n,ok,d='')=>{res.push(ok);console.log(ok?'PASS':'FAIL',n,d)};
const browser=await chromium.launch();
async function login(ctx){
  const page=await ctx.newPage();
  await page.goto(BASE+'/#beranda');await page.evaluate(()=>sessionStorage.setItem('ess-splash','1'));
  await page.reload();await page.fill('#username','900005');await page.fill('#pass',PASS);await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi');await page.waitForTimeout(500);return page;
}
// Terang default -> Gelap via profil
let ctx=await browser.newContext({viewport:{width:390,height:844},colorScheme:'light'});
let page=await login(ctx);
check('default terang',await page.evaluate(()=>document.documentElement.dataset.theme)==='light');
await page.click('#profileBtn');await page.waitForTimeout(400);
check('pilihan tema tampil',await page.evaluate(()=>!!document.getElementById('themeSeg')));
await page.screenshot({path:OUT+'/profil-tema-390.png'});
await page.click('#themeSeg [data-theme-pref="dark"]');await page.waitForTimeout(500);
check('gelap berlaku',await page.evaluate(()=>document.documentElement.dataset.theme)==='dark');
await page.evaluate(()=>document.getElementById('profileBtn').click());await page.waitForTimeout(300);
await page.screenshot({path:OUT+'/beranda-gelap-390.png',fullPage:true});
await page.reload();await page.waitForSelector('#kpiRow .kpi');await page.waitForTimeout(400);
check('gelap tersimpan sesudah reload (tanpa kedip: dataset dari head)',
  await page.evaluate(()=>document.documentElement.dataset.theme)==='dark');
// kontras gelap: probe teks daun
const low=await page.evaluate(()=>{
  const vis=el=>{const r=el.getBoundingClientRect(),s=getComputedStyle(el);return r.width>0&&r.height>0&&s.display!=='none'};
  const leaves=[...document.querySelectorAll('body *')].filter(el=>vis(el)&&el.children.length===0&&el.textContent.trim());
  const parse=c=>{const m=c.match(/[\d.]+/g);return m?m.slice(0,3).map(Number):null};
  const lum=rgb=>{const f=v=>{v/=255;return v<=0.03928?v/12.92:Math.pow((v+0.055)/1.055,2.4)};return .2126*f(rgb[0])+.7152*f(rgb[1])+.0722*f(rgb[2])};
  const bgOf=el=>{let n=el;while(n){const b=getComputedStyle(n).backgroundColor;if(b&&b!=='rgba(0, 0, 0, 0)'&&b!=='transparent')return parse(b);n=n.parentElement}return[255,255,255]};
  const bad=[];
  for(const el of leaves){const s=getComputedStyle(el),fg=parse(s.color),bg=bgOf(el);if(!fg||!bg)continue;
    const ratio=(Math.max(lum(fg),lum(bg))+.05)/(Math.min(lum(fg),lum(bg))+.05);
    const px=parseFloat(s.fontSize),bold=parseInt(s.fontWeight)>=700;
    const need=(px>=24||(px>=18.66&&bold))?3:4.5;
    if(ratio<need)bad.push(el.textContent.trim().slice(0,30)+' '+ratio.toFixed(2))}
  return bad});
check('kontras AA tema gelap',low.length===0,low.slice(0,5).join('|'));
// Otomatis mengikuti perangkat gelap
await page.click('#profileBtn');await page.waitForTimeout(300);
await page.click('#themeSeg [data-theme-pref="auto"]');await page.waitForTimeout(300);
check('otomatis di perangkat terang = terang',await page.evaluate(()=>document.documentElement.dataset.theme)==='light');
await ctx.close();
ctx=await browser.newContext({viewport:{width:1440,height:900},colorScheme:'dark'});
page=await ctx.newPage();
await page.goto(BASE+'/');await page.evaluate(()=>{localStorage.setItem('ess-theme','auto');sessionStorage.setItem('ess-splash','1')});
await page.reload();await page.waitForTimeout(600);
check('otomatis di perangkat gelap = gelap (login)',await page.evaluate(()=>document.documentElement.dataset.theme)==='dark');
await page.screenshot({path:OUT+'/login-gelap-desktop.png'});
await page.fill('#username','900005');await page.fill('#pass',PASS);await page.click('#loginBtn');
await page.waitForSelector('#kpiRow .kpi');await page.waitForTimeout(500);
await page.screenshot({path:OUT+'/beranda-gelap-desktop.png',fullPage:true});
await ctx.close();await browser.close();
console.log('TOTAL',res.filter(Boolean).length+'/'+res.length);
process.exit(res.every(Boolean)?0:1);
