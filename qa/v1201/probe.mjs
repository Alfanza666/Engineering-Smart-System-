let chromium;
for(const p of['playwright-core','/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']){try{({chromium}=await import(p));break}catch(e){}}
const BASE='http://127.0.0.1:18121';
let pass=0,fail=0;
const ck=(n,c,x='')=>{c?pass++:fail++;console.log((c?'PASS ':'FAIL ')+n,String(x).slice(0,220))};
const browser=await chromium.launch();
async function openProfile(opts={}){
  const ctx=await browser.newContext({viewport:{width:390,height:844},...opts});
  const page=await ctx.newPage();
  const errs=[]; page.on('pageerror',e=>errs.push(String(e)));
  await page.goto(BASE+'/',{waitUntil:'domcontentloaded'}); await page.waitForTimeout(1200);
  await page.fill('#loginUser','qaoperator').catch(async()=>{await page.locator('input').first().fill('qaoperator')});
  await page.locator('input[type=password]').first().fill('QaStaging111x');
  await page.locator('button[type=submit],button:has-text("Masuk")').first().click();
  await page.waitForTimeout(1500); await page.locator('button.skip').click({timeout:3000}).catch(()=>{}); await page.waitForTimeout(800);
  await page.evaluate(()=>{openProfile()});
  await page.waitForTimeout(800);
  return {ctx,page,errs};
}
const msg=page=>page.evaluate(()=>document.getElementById('pushMsgP')?.textContent||'');
const status=page=>page.evaluate(()=>document.getElementById('pushStatusP')?.textContent||'');
const btnVisible=page=>page.evaluate(()=>{const b=document.getElementById('pushEnableP');return !!b&&!b.hidden});

// 1. Izin situs ditolak (Chrome Android): tombol tetap terlihat, klik = langkah perbaikan
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'denied',configurable:true});refreshPushUI()});
  await page.waitForTimeout(600);
  ck('denied: tombol tetap terlihat',await btnVisible(page));
  ck('denied: status menyebut diblokir + gembok',/diblokir di Chrome/.test(await status(page))&&/gembok/.test(await status(page)),await status(page));
  await page.click('#pushEnableP'); await page.waitForTimeout(600);
  ck('denied: klik memberi langkah Android',/Pengaturan Android > Aplikasi > Chrome > Notifikasi/.test(await msg(page)),await msg(page));
  await page.screenshot({path:'qa/v1201/profil-denied-390.png'});
  await ctx.close();
}
// 2. Prompt ditutup tanpa pilihan (default)
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'default',configurable:true});
    Notification.requestPermission=async()=>'default';refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(800);
  ck('dismissed: pesan jelas',/ditutup tanpa pilihan/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 3. Prompt tidak pernah muncul (requestPermission menggantung) -> timeout, tombol busy lalu pulih
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'default',configurable:true});
    Notification.requestPermission=()=>new Promise(()=>{});
    const orig=window.pushTimeout; window.pushTimeout=(p,ms,m)=>orig(p,600,m);refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(250);
  const busy=await page.evaluate(()=>{const b=document.getElementById('pushEnableP');return b.disabled&&/Memproses/.test(b.textContent)});
  ck('hang: tombol busy Memproses',busy);
  await page.waitForTimeout(1200);
  ck('hang: timeout memberi langkah gembok',/tidak muncul dari Chrome/.test(await msg(page)),await msg(page));
  const restored=await page.evaluate(()=>{const b=document.getElementById('pushEnableP');return !b.disabled&&/Aktifkan/.test(b.textContent)});
  ck('hang: tombol pulih',restored);
  await ctx.close();
}
// 4. Service worker register gagal (dulu: ready menggantung, diam)
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'default',configurable:true});
    Notification.requestPermission=async()=>'granted';
    navigator.serviceWorker.register=async()=>{throw new DOMException('sw fail','AbortError')};refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(1200);
  ck('SW gagal: pesan layanan push + Play Services',/layanan push|Play Services/i.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 5. subscribe AbortError (FCM tidak terjangkau)
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'default',configurable:true});
    Notification.requestPermission=async()=>'granted';
    PushManager.prototype.getSubscription=async()=>null;
    PushManager.prototype.subscribe=async()=>{throw new DOMException('fcm','AbortError')};refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(1500);
  ck('subscribe AbortError: pesan jaringan/Play Services',/Play Services/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 6. Browser dalam aplikasi WhatsApp
{
  const {ctx,page}=await openProfile({userAgent:'Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/120 Mobile Safari/537.36 WhatsApp/2.24'});
  await page.waitForTimeout(400);
  ck('WA in-app: tombol terlihat',await btnVisible(page));
  await page.click('#pushEnableP'); await page.waitForTimeout(600);
  ck('WA in-app: pesan buka di Chrome',/browser dalam aplikasi/.test(await msg(page))&&/Buka di Chrome/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 7. Tidak didukung (tanpa PushManager)
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{delete window.PushManager;refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(600);
  ck('unsupported: pesan gunakan Chrome',/tidak mendukung|browser dalam|iPhone/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 8. Jalur sukses (stub subscribe + api): pesan aktif + hint notifikasi Chrome Android
{
  const {ctx,page}=await openProfile();
  await page.evaluate(()=>{Object.defineProperty(Notification,'permission',{get:()=>'default',configurable:true});
    Notification.requestPermission=async()=>'granted';
    PushManager.prototype.getSubscription=async()=>null;
    PushManager.prototype.subscribe=async()=>({endpoint:'https://fcm.googleapis.com/fcm/send/qa',toJSON:()=>({endpoint:'https://fcm.googleapis.com/fcm/send/qa',keys:{p256dh:'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',auth:'AAAAAAAAAAAAAAAAAAAAAA'}})});
    const origApi=window.api; window.api=async(path,m,b)=>{if(path.indexOf('/api/push/')===0)return path.endsWith('/key')?{public_key:'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA'}:{};return origApi(path,m,b)};
    refreshPushUI()});
  await page.waitForTimeout(400);
  await page.click('#pushEnableP'); await page.waitForTimeout(1500);
  ck('sukses: pesan aktif + hint Android Chrome',/Notifikasi aktif/.test(await msg(page))&&/Aplikasi > Chrome > Notifikasi/.test(await msg(page)),await msg(page));
  await ctx.close();
}
// 9. BUG OWNER: izin granted, subscription tidak ada -> otomatis dibuat+terdaftar, UI aktif
{
  const {ctx,page}=await openProfile();
  const posted=await page.evaluate(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    let sub=null,posts=[];
    PushManager.prototype.getSubscription=async()=>sub;
    PushManager.prototype.subscribe=async()=>{sub={endpoint:'https://fcm.googleapis.com/fcm/send/auto',toJSON:()=>({endpoint:'https://fcm.googleapis.com/fcm/send/auto',keys:{p256dh:'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',auth:'AAAAAAAAAAAAAAAAAAAAAA'}})};return sub};
    const origApi=window.api; window.api=async(path,m,b)=>{if(path.indexOf('/api/push/')===0){posts.push(path);return path.endsWith('/key')?{public_key:'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA'}:{}}return origApi(path,m,b)};
    await syncPushSubscription();
    return posts;
  });
  await page.waitForTimeout(600);
  ck('granted tanpa sub: subscribe+daftar otomatis ke server',posted.includes('/api/push/subscribe'),JSON.stringify(posted));
  ck('granted tanpa sub: UI tampil Aktif',/Aktif di perangkat ini/.test(await status(page)),await status(page));
  ck('granted tanpa sub: tombol Aktifkan hilang',!(await btnVisible(page)));
  await ctx.close();
}
// 10. granted, auto-repair gagal (subscribe AbortError): status menampilkan alasan, tombol tetap ada
{
  const {ctx,page}=await openProfile();
  await page.evaluate(async()=>{
    Object.defineProperty(Notification,'permission',{get:()=>'granted',configurable:true});
    PushManager.prototype.getSubscription=async()=>null;
    PushManager.prototype.subscribe=async()=>{throw new DOMException('fcm','AbortError')};
    await syncPushSubscription();
  });
  await page.waitForTimeout(600);
  ck('granted auto-repair gagal: status alasan jelas',/sudah diberikan, tetapi pendaftaran/.test(await status(page))&&/Play Services/.test(await status(page)),await status(page));
  ck('granted auto-repair gagal: tombol tetap terlihat',await btnVisible(page));
  await ctx.close();
}
await browser.close();
console.log(`TOTAL ${pass}/${pass+fail}`);
process.exit(fail?1:0);
