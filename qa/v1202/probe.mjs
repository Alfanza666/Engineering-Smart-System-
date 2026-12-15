let chromium;
for(const p of['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']){try{({chromium}=await import(p));break}catch(e){}}
const BASE='http://127.0.0.1:18122';
let pass=0,fail=0;
const ck=(n,c,x='')=>{c?pass++:fail++;console.log((c?'PASS ':'FAIL ')+n,String(x).slice(0,200))};
const browser=await chromium.launch();
async function openProfile(){
  const ctx=await browser.newContext({viewport:{width:390,height:844}});
  const page=await ctx.newPage();
  page.on('pageerror',e=>console.log('PAGEERROR',String(e).slice(0,160)));
  await page.goto(BASE+'/',{waitUntil:'domcontentloaded'}); await page.waitForTimeout(1000);
  await page.locator('input').first().fill('qaoperator');
  await page.locator('input[type=password]').first().fill('QaStaging111x');
  await page.locator('button[type=submit],button:has-text("Masuk")').first().click();
  await page.waitForTimeout(1400); await page.locator('button.skip').click({timeout:2500}).catch(()=>{});
  await page.waitForTimeout(700);
  await page.evaluate(()=>{openProfile()}); await page.waitForTimeout(700);
  return {ctx,page};
}
const msg=p=>p.evaluate(()=>document.getElementById('pushMsgP')?.textContent||'');
const status=p=>p.evaluate(()=>document.getElementById('pushStatusP')?.textContent||'');
const retryVis=p=>p.evaluate(()=>{const b=document.getElementById('pushRetryP');return !!b&&!b.hidden});
const KEY='BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
const stubApi=`const origApi=window.api;window.api=async(path,m,b)=>{if(path.indexOf('/api/push/')===0)return path.endsWith('/key')?{public_key:'${KEY}'}:{};return origApi(path,m,b)};`;
const fakeSub=`({endpoint:'https://fcm.googleapis.com/fcm/send/qa',options:{applicationServerKey:new Uint8Array(65).buffer},toJSON:()=>({endpoint:'https://fcm.googleapis.com/fcm/send/qa',keys:{p256dh:'${KEY}',auth:'AAAAAAAAAAAAAAAAAAAAAA'}})})`;

// 1. AbortError terus: retry terbatas (3x), pesan pendek + nama error + Coba lagi
{
  const {ctx,page}=await openProfile();
  const n=await page.evaluate(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    Notification.requestPermission=async()=>'granted';
    let calls=0; PushManager.prototype.getSubscription=async()=>null;
    PushManager.prototype.subscribe=async()=>{calls++;throw new DOMException('Registration failed - push service error','AbortError')};
    window.__calls=()=>calls; refreshPushUI(); return 0;
  });
  await page.click('#pushEnableP'); await page.waitForTimeout(6000);
  const calls=await page.evaluate(()=>window.__calls());
  ck('AbortError: dicoba ulang terbatas 3x',calls===3,calls);
  ck('AbortError: pesan 1 kalimat pendek + nama error',(await msg(page)).length<=110&&/AbortError/.test(await msg(page)),await msg(page));
  ck('AbortError: tombol Coba lagi tampil',await retryVis(page));
  await page.screenshot({path:'qa/v1202/profil-abort-390.png'});
  await ctx.close();
}
// 2. AbortError sekali lalu sukses (retry memulihkan)
{
  const {ctx,page}=await openProfile();
  await page.evaluate(`(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    Notification.requestPermission=async()=>'granted';
    let calls=0; PushManager.prototype.getSubscription=async()=>null;
    PushManager.prototype.subscribe=async()=>{calls++;if(calls===1)throw new DOMException('x','AbortError');return ${fakeSub}};
    ${stubApi} refreshPushUI();
  })()`);
  await page.click('#pushEnableP'); await page.waitForTimeout(3500);
  ck('AbortError->sukses: pesan aktif pendek',/Notifikasi aktif/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 3. Langganan lama kunci beda: dibongkar lalu subscribe ulang
{
  const {ctx,page}=await openProfile();
  const r=await page.evaluate(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    Notification.requestPermission=async()=>'granted';
    let unsub=false,subs=0;
    const old={endpoint:'https://fcm.googleapis.com/fcm/send/old',
      options:{applicationServerKey:new Uint8Array(65).fill(7).buffer},
      unsubscribe:async()=>{unsub=true;return true},toJSON:()=>({})};
    PushManager.prototype.getSubscription=async()=>unsub?null:old;
    PushManager.prototype.subscribe=async()=>{subs++;return {endpoint:'https://fcm.googleapis.com/fcm/send/new',options:{},toJSON:()=>({endpoint:'https://fcm.googleapis.com/fcm/send/new',keys:{p256dh:'x',auth:'y'}})}};
    const origApi=window.api;window.api=async(path,m,b)=>path.indexOf('/api/push/')===0?(path.endsWith('/key')?{public_key:'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA'}:{}):origApi(path,m,b);
    await enablePush('pushMsgP');
    return {unsub,subs};
  });
  ck('key beda: langganan lama dibongkar + subscribe ulang',r.unsub&&r.subs===1,JSON.stringify(r));
  ck('key beda: pesan aktif',/Notifikasi aktif/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 4. InvalidStateError lalu sukses sesudah bongkar
{
  const {ctx,page}=await openProfile();
  await page.evaluate(`(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    Notification.requestPermission=async()=>'granted';
    let calls=0,old={endpoint:'https://fcm.googleapis.com/fcm/send/old',options:{},unsubscribe:async()=>true,toJSON:()=>({})};
    PushManager.prototype.getSubscription=async()=>calls===0?null:old;
    PushManager.prototype.subscribe=async()=>{calls++;if(calls===1)throw new DOMException('x','InvalidStateError');return ${fakeSub}};
    ${stubApi} refreshPushUI();
  })()`);
  await page.click('#pushEnableP'); await page.waitForTimeout(2500);
  ck('InvalidStateError: pulih jadi aktif',/Notifikasi aktif/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 5. Izin diblokir: pesan pendek + Coba lagi
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'denied',configurable:true});refreshPushUI()});
  await page.waitForTimeout(500);
  ck('denied: status pendek',(await status(page)).length<=90,await status(page));
  await page.click('#pushEnableP'); await page.waitForTimeout(500);
  ck('denied: pesan pendek + Coba lagi',(await msg(page)).length<=90&&await retryVis(page),await msg(page));
  await ctx.close();
}
// 6. Profil tanpa penjelasan berlebih
{
  const {ctx,page}=await openProfile();
  const txt=await page.evaluate(()=>document.body.innerText);
  ck('profil: tanpa hint Otomatis/iPhone panjang',!/Otomatis mengikuti/.test(txt)&&!/Tambahkan ke Layar Utama, buka ESS dari ikon itu, baru/.test(txt));
  await ctx.close();
}
await browser.close();
console.log(`TOTAL ${pass}/${pass+fail}`);
process.exit(fail?1:0);
