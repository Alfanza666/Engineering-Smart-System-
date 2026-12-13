// QA Reality Checker v0e — berburu bug ESS Go (BUKAN sertifikasi).
// Server lokal terisolasi http://127.0.0.1:3327, data /tmp/ess-v0e/data.json (fresh).
// Jam browser dibekukan 12 Des 2026 08:00 WITA.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3327';
const QA='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/';
const SH=QA+'v0e-shots/';
fs.mkdirSync(SH,{recursive:true});
const SHELL=process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const obs=[]; const errors=[];
const log=(name,detail)=>{const d=typeof detail==='string'?detail:JSON.stringify(detail);obs.push({name,detail:d.slice(0,1200)});console.log('OBS |',name,'|',d.slice(0,340).replace(/\n/g,' '))};
const shot=async(page,n,full)=>{await page.waitForTimeout(650);await page.screenshot({path:SH+n+'.png',fullPage:!!full});log('screenshot',n)};
async function api(path,method='GET',body,token){const r=await fetch(BASE+path,{method,headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:body!==undefined?(typeof body==='string'?body:JSON.stringify(body)):undefined});let t=await r.text();let j;try{j=JSON.parse(t)}catch{j=t}return{status:r.status,body:j,raw:t.slice(0,300)}}
async function loginApi(e,p){const r=await api('/api/login','POST',{email:e,password:p});return r.body.token}
const browser=await chromium.launch({executablePath:SHELL});
function watch(page){page.on('console',m=>{if(m.type()==='error')errors.push(m.text())});page.on('pageerror',e=>errors.push('pageerror:'+e));page.on('response',r=>{if(r.status()>=400)errors.push('HTTP '+r.status()+' '+r.url())})}
const ctx=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar',acceptDownloads:true});
const page=await ctx.newPage();watch(page);
await page.clock.install();await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page.goto(BASE,{waitUntil:'networkidle'});
log('login prefilled',await page.evaluate(()=>({email:document.querySelector('#email').value,pass:document.querySelector('#pass').value,hint:document.querySelector('.hint').innerText})));
await shot(page,'login-390');
// login kosong
await page.fill('#email','');await page.fill('#pass','');await page.click('#loginBtn');await page.waitForTimeout(400);
log('login kosong',await page.evaluate(()=>({msg:document.querySelector('#loginMsg').textContent,msgVisible:getComputedStyle(document.querySelector('#loginMsg')).display,validity:document.querySelector('#email').validationMessage,logged:document.body.classList.contains('logged')})));
// login salah + email huruf besar
await page.fill('#email','OPERATOR@ess.demo');await page.fill('#pass','Operator123!');await page.click('#loginBtn');await page.waitForTimeout(600);
log('login email HURUF BESAR',await page.evaluate(()=>document.querySelector('#loginMsg').textContent+' logged='+document.body.classList.contains('logged')));
await page.fill('#email','operator@ess.demo');await page.fill('#pass','Salah123!');await page.click('#loginBtn');await page.waitForTimeout(600);
log('login salah',await page.evaluate(()=>document.querySelector('#loginMsg').textContent));
await page.fill('#pass','Operator123!');await page.click('#loginBtn');await page.waitForSelector('[data-screen="beranda"].active');await page.waitForTimeout(1200);
log('BERANDA KOSONG teks',await page.evaluate(()=>document.querySelector('[data-screen="beranda"]').innerText.replace(/\n+/g,' | ')));
await shot(page,'beranda-kosong-390',true);
for(const s of ['utility','poc','sparepart','laporan']){await page.click(`#bottomNav [data-nav="${s}"]`);await page.waitForTimeout(500);
 log('layar kosong '+s,await page.evaluate(()=>{const a=document.querySelector('.screen.active');return a.innerText.replace(/\n+/g,' | ').slice(0,700)+' || hOverflow='+(document.documentElement.scrollWidth-document.documentElement.clientWidth)}));
 await shot(page,s+'-kosong-390',true);}
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(400);
// desktop kosong singkat
const dctx=await browser.newContext({viewport:{width:1280,height:800},timezoneId:'Asia/Makassar'});
const dpage=await dctx.newPage();watch(dpage);await dpage.clock.install();await dpage.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await dpage.goto(BASE,{waitUntil:'networkidle'});await shot(dpage,'login-desktop');
await dpage.click('#loginBtn');await dpage.waitForSelector('[data-screen="beranda"].active');await dpage.waitForTimeout(1000);
log('desktop main width',await dpage.evaluate(()=>({mainW:document.querySelector('main').getBoundingClientRect().width,win:innerWidth,sidebar:getComputedStyle(document.querySelector('.sidebar')).display,bottomNav:getComputedStyle(document.querySelector('#bottomNav')).display})));
await shot(dpage,'beranda-kosong-desktop',true);
// ---------- UTILITY UI ----------
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(400);
// preview kosong
await page.click('#previewBtn');await page.waitForTimeout(300);
log('utility preview kosong',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
// negatif via preview (tombol type=button melewati min=0)
await page.fill('#uvalue','-5');await page.click('#previewBtn');await page.waitForTimeout(500);
log('utility preview -5',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
// koma desimal ala Indonesia diketik manual
await page.click('#uvalue');await page.keyboard.press('Control+a');await page.keyboard.type('20985,33');await page.waitForTimeout(200);
log('utility ketik koma 20985,33',await page.evaluate(()=>({value:document.querySelector('#uvalue').value,valid:document.querySelector('#uvalue').validity.valid,msg:document.querySelector('#uvalue').validationMessage})));
// simpan PDAM kemarin (11 Des) 20985.33 -> usage 100
await page.selectOption('#meter','1');await page.fill('#udate','2026-12-11');await page.fill('#uvalue','20985.33');
await page.click('#previewBtn');await page.waitForTimeout(600);
log('utility preview PDAM kemarin',await page.evaluate(()=>document.querySelector('#uPreview').innerText.replace(/\n+/g,' | ')));
await page.evaluate(()=>window.scrollTo(0,document.body.scrollHeight));await page.waitForTimeout(200);
const scrollBefore=await page.evaluate(()=>scrollY);
await page.click('#saveUBtn');await page.waitForTimeout(1200);
log('utility simpan + lompat scroll',await page.evaluate((sb)=>({scrollBefore:sb,scrollAfter:scrollY,msg:document.querySelector('#uMsg').textContent,msgVisibleInViewport:(()=>{const r=document.querySelector('#uMsg').getBoundingClientRect();return r.top>=0&&r.top<innerHeight})()}),scrollBefore));
// duplikat tanggal+meter sama
await page.fill('#uvalue','20990');await page.click('#saveUBtn');await page.waitForTimeout(700);
log('utility duplikat 11Des PDAM',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
// reading turun hari ini
await page.fill('#udate','2026-12-12');await page.fill('#uvalue','20900');await page.click('#saveUBtn');await page.waitForTimeout(700);
log('utility reading turun',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
// PDAM hari ini valid usage 150 (tren naik vs 100)
await page.fill('#uvalue','21135.33');await page.click('#saveUBtn');await page.waitForTimeout(900);
log('utility PDAM hari ini',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
// tanggal masa depan LPG 20 Des
await page.selectOption('#meter','2');await page.fill('#udate','2026-12-20');await page.fill('#uvalue','1100');await page.click('#saveUBtn');await page.waitForTimeout(900);
log('utility TANGGAL MASA DEPAN 20Des LPG',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
const opTok0=await loginApi('operator@ess.demo','Operator123!');
for(const [d,v] of [['2026-12-10',5100],['2026-12-11',5200]]){const r=await api('/api/utility','POST',{meter_id:3,date:d,value:v},opTok0);log('seed Solar '+d,r.status+' '+JSON.stringify(r.body).slice(0,160));}
// Solar sangat besar hari ini -> SUSPECT?
await page.selectOption('#meter','3');await page.fill('#udate','2026-12-12');await page.fill('#uvalue','999999');await page.click('#previewBtn');await page.waitForTimeout(600);
log('utility Solar 999999 preview',await page.evaluate(()=>document.querySelector('#uPreview').innerText.replace(/\n+/g,' | ')));
await page.click('#saveUBtn');await page.waitForTimeout(900);
log('utility Solar 999999 tersimpan?',await page.evaluate(()=>document.querySelector('#uMsg').textContent));
log('kartu Solar pill (SUSPECT tapi batas 0)',await page.evaluate(()=>{const c=[...document.querySelectorAll('#meterCards .mcard')].find(x=>x.innerText.includes('Solar'));return c?c.innerText.replace(/\n+/g,' | '):'tidak ada'}));
// seed kemarin+hari ini LWBP/WBP/LPG via API untuk tren
const opTok=await loginApi('operator@ess.demo','Operator123!');
for(const [mid,date,val] of [[5,'2026-12-11',200200],[5,'2026-12-12',200500],[4,'2026-12-11',100200],[4,'2026-12-12',100300],[2,'2026-12-12',1130]]){
 const r=await api('/api/utility','POST',{meter_id:mid,date,value:val},opTok);log(`seed utility meter${mid} ${date}`,r.status+' '+JSON.stringify(r.body).slice(0,200));}
await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(1500);
log('refresh di utility: layar aktif',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen+' hash='+location.hash));
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(900);
log('BERANDA tren ubox',await page.evaluate(()=>[...document.querySelectorAll('#uboxList .ubox')].map(u=>u.innerText.replace(/\n+/g,' / ')).join(' || ')));
log('ubox meta terpotong?',await page.evaluate(()=>[...document.querySelectorAll('.ubox-meta,.ubox-sub')].map(e=>({t:e.textContent,sw:e.scrollWidth,cw:e.clientWidth,trunc:e.scrollWidth>e.clientWidth}))));
log('status hari ini (Solar sudah diisi, 4 meter beranda lengkap)',await page.evaluate(()=>document.querySelector('#checklist').innerText.replace(/\n+/g,' | ')+' sub='+document.querySelector('#checkSub').textContent));
await shot(page,'beranda-390',true);
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(700);await shot(page,'utility-390',true);
// ---------- POC UI ----------
await page.click('#bottomNav [data-nav="poc"]');await page.waitForTimeout(400);
await page.click('#savePBtn');await page.waitForTimeout(300);
log('POC kosong submit',await page.evaluate(()=>({msg:document.querySelector('#pMsg').textContent,validity:document.querySelector('#pcs').validationMessage})));
await page.fill('#pcs','-100');await page.click('#savePBtn');await page.waitForTimeout(400);
log('POC -100 via UI',await page.evaluate(()=>({msg:document.querySelector('#pMsg').textContent,valid:document.querySelector('#pcs').validity.valid,vm:document.querySelector('#pcs').validationMessage})));
await page.fill('#pcs','0');await page.click('#savePBtn');await page.waitForTimeout(900);
log('POC 0 hari ini',await page.evaluate(()=>document.querySelector('#pMsg').textContent+' || ringkasan: '+document.querySelector('#pocSummary').innerText.replace(/\n+/g,' | ')));
await page.click('#savePBtn');await page.waitForTimeout(700);
log('POC simpan lagi form sama (pcs tidak dibersihkan)',await page.evaluate(()=>({pcs:document.querySelector('#pcs').value,msg:document.querySelector('#pMsg').textContent})));
await shot(page,'poc-390',true);
// ---------- SPAREPART UI (operator) ----------
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(400);
async function issueUI(qty,reason,job,label){await page.fill('#qty',String(qty));await page.fill('#reason',reason);await page.fill('#job',job);await page.click('#issueBtn');await page.waitForTimeout(800);
 log('issue UI '+label,await page.evaluate(()=>({msg:document.querySelector('#sMsg').textContent,qtyValid:document.querySelector('#qty').validity.valid})));}
await issueUI(0,'uji qty nol','WO-0','qty=0');
await issueUI(-2,'uji qty negatif','WO-NEG','qty=-2');
await issueUI(999,'uji melebihi stok','WO-999','qty=999 stok20');
await issueUI(1.5,'bearing pecahan','WO-1.5','qty=1.5 pcs');
await issueUI(2,'   ','WO-SPASI','alasan spasi saja');
log('form issue setelah kirim (dibersihkan?)',await page.evaluate(()=>({qty:document.querySelector('#qty').value,reason:document.querySelector('#reason').value,job:document.querySelector('#job').value})));
// double submit via Enter cepat
const before=(await api('/api/sparepart/issue','GET',undefined,opTok)).body.length;
await page.fill('#qty','1');await page.fill('#reason','double enter');await page.fill('#job','WO-DBL');
await page.focus('#job');await page.keyboard.press('Enter');await page.keyboard.press('Enter');await page.keyboard.press('Enter');await page.waitForTimeout(1500);
const after=(await api('/api/sparepart/issue','GET',undefined,opTok)).body;
log('issue Enter 3x cepat',`sebelum=${before} sesudah=${after.length} doubleEnter=${after.filter(x=>x.reason==='double enter').length}`);
// alasan sangat panjang tanpa spasi
await issueUI(1,'A'.repeat(150),'WO-PANJANG','alasan 150 huruf tanpa spasi');
log('overflow sparepart alasan panjang',await page.evaluate(()=>({hOverflow:document.documentElement.scrollWidth-document.documentElement.clientWidth,bodySW:document.body.scrollWidth})));
await shot(page,'sparepart-390',true);
// operator tidak punya tombol setujui?
log('operator tombol Setujui di riwayat',await page.evaluate(()=>document.querySelectorAll('#sHistory [data-approve]').length));
// ---------- LAPORAN + CSV ----------
await page.click('#bottomNav [data-nav="laporan"]');await page.waitForTimeout(600);await shot(page,'laporan-390',true);
log('laporan teks',await page.evaluate(()=>document.querySelector('[data-screen="laporan"]').innerText.replace(/\n+/g,' | ').slice(0,900)));
const dlP=page.waitForEvent('download');await page.click('#csvBtn');const dl=await dlP;const csvPath=SH+'laporan-7-hari.csv';await dl.saveAs(csvPath);
log('CSV isi',fs.readFileSync(csvPath,'utf8'));
await page.fill('#rdate','2026-12-12');await page.click('#repBtn');await page.waitForTimeout(800);
log('laporan harian 12Des',await page.evaluate(()=>document.querySelector('#rOut').innerText.replace(/\n+/g,' | ')));
await page.fill('#rdate','2027-01-01');await page.click('#repBtn');await page.waitForTimeout(800);
log('laporan harian masa depan 2027',await page.evaluate(()=>document.querySelector('#rOut').innerText.replace(/\n+/g,' | ')+' msg='+document.querySelector('#rMsg').textContent));
// ---------- NAVIGASI / REFRESH / LOGOUT ----------
for(const s of ['utility','poc','sparepart','laporan','beranda']){await page.click(`#bottomNav [data-nav="${s}"]`);await page.waitForTimeout(60);}
await page.waitForTimeout(600);log('ganti tab cepat 60ms',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen));
await page.goBack();await page.waitForTimeout(500);
log('tombol Back browser',await page.evaluate(()=>({screen:document.querySelector('.screen.active')?.dataset.screen,hash:location.hash,logged:document.body.classList.contains('logged')})));
await page.goto(BASE+'/#sparepart',{waitUntil:'networkidle'});await page.waitForTimeout(1000);
await page.fill('#reason','draft belum terkirim');await page.fill('#job','WO-DRAFT');
await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(1200);
log('refresh tengah isi form',await page.evaluate(()=>({screen:document.querySelector('.screen.active').dataset.screen,reason:document.querySelector('#reason').value,job:document.querySelector('#job').value})));
const tokBefore=await page.evaluate(()=>localStorage.getItem('ess_t'));
await page.click('.topbar [data-logout]');await page.waitForTimeout(400);
log('logout UI',await page.evaluate(()=>({logged:document.body.classList.contains('logged'),email:document.querySelector('#email').value,pass:document.querySelector('#pass').value})));
log('token lama setelah logout dipakai API',JSON.stringify(await api('/api/meters','GET',undefined,tokBefore)).slice(0,200));
// ---------- SPAREPART login: approve ----------
await page.fill('#email','sparepart@ess.demo');await page.fill('#pass','Sparepart123!');await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');await page.waitForTimeout(1200);
log('beranda antrean (sparepart)',await page.evaluate(()=>document.querySelector('#queueList').innerText.replace(/\n+/g,' | ').slice(0,800)));
// approve dari Beranda: ambil tombol pertama (qty 0)
const apBtn=page.locator('#queueList [data-approve]').first();
await apBtn.scrollIntoViewIfNeeded();await page.waitForTimeout(500);
log('tombol Setujui antrean posisi',await page.evaluate(()=>{const b=document.querySelector('#queueList [data-approve]');const r=b.getBoundingClientRect();const el=document.elementFromPoint(r.x+r.width/2,r.y+r.height/2);return{rect:{x:Math.round(r.x),y:Math.round(r.y),w:Math.round(r.width),h:Math.round(r.height)},innerH:innerHeight,elementAtCenter:el?el.tagName+'.'+el.className+' '+el.textContent.trim().slice(0,30):null,scrollY}}));
await shot(page,'beranda-antrean-390');
try{await apBtn.click({timeout:8000})}catch(e){log('klik Setujui antrean GAGAL (di luar viewport)',String(e).slice(0,200));await page.evaluate(()=>document.querySelector('#queueList [data-approve]').click())}
await page.waitForTimeout(1500);
log('approve dari Beranda: feedback terlihat?',await page.evaluate(()=>({screen:document.querySelector('.screen.active').dataset.screen,sMsg:document.querySelector('#sMsg').textContent,sMsgVisible:(()=>{const e=document.querySelector('#sMsg');const r=e.getBoundingClientRect();return getComputedStyle(e).display!=='none'&&r.top>=0&&r.top<innerHeight&&!!e.offsetParent})(),visibleMsgs:[...document.querySelectorAll('.screen.active .msg.show')].map(e=>e.textContent),scrollY})));
// approve qty999 (stok tidak cukup) dari layar sparepart
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(600);
const issuesNow=(await api('/api/sparepart/issue','GET',undefined,opTok)).body;
log('issues state',JSON.stringify(issuesNow.map(x=>({id:x.id,qty:x.qty,status:x.status,by:x.requested_by}))));
const big=issuesNow.find(x=>x.qty===999);
await page.evaluate((id)=>document.querySelector(`#sHistory [data-approve="${id}"]`).click(),big.id);await page.waitForTimeout(1000);
log('approve qty999 stok kurang',await page.evaluate(()=>document.querySelector('#sMsg').textContent));
// self-approval: sparepart buat issue sendiri lalu setujui
await issueUI(1,'milik sendiri','WO-SELF','sparepart buat sendiri');
const selfIss=(await api('/api/sparepart/issue','GET',undefined,opTok)).body.find(x=>x.reason==='milik sendiri');
log('tombol setujui untuk issue sendiri tampil?',await page.evaluate((id)=>!!document.querySelector(`#sHistory [data-approve="${id}"]`),selfIss.id));
await page.evaluate((id)=>document.querySelector(`#sHistory [data-approve="${id}"]`).click(),selfIss.id);await page.waitForTimeout(1000);
log('self-approval klik',await page.evaluate(()=>document.querySelector('#sMsg').textContent));
await shot(page,'sparepart-sparepart-390',true);
// desktop seeded admin
await dpage.goto(BASE,{waitUntil:'networkidle'});await dpage.waitForTimeout(800);
// dpage masih login operator; logout via sidebar lalu admin
await dpage.click('.sidefoot [data-logout]');await dpage.waitForTimeout(300);
await dpage.fill('#email','admin@ess.demo');await dpage.fill('#pass','Admin123!');await dpage.click('#loginBtn');
await dpage.waitForSelector('[data-screen="beranda"].active');await dpage.waitForTimeout(1200);
for(const s of ['beranda','utility','poc','sparepart','laporan']){await dpage.click(`#sideNav [data-nav="${s}"]`);await dpage.waitForTimeout(600);
 log('desktop '+s,await dpage.evaluate(()=>({hOverflow:document.documentElement.scrollWidth-document.documentElement.clientWidth,mainW:Math.round(document.querySelector('main').getBoundingClientRect().width)})));
 await shot(dpage,s+'-desktop',true);}
// ukuran target sentuh 390 + overflow semua layar
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(600);
for(const s of ['beranda','utility','poc','sparepart','laporan']){await page.click(`#bottomNav [data-nav="${s}"]`);await page.waitForTimeout(450);
 log('390 overflow '+s,await page.evaluate(()=>document.documentElement.scrollWidth-document.documentElement.clientWidth));}
log('target sentuh <44px (beranda)',await page.evaluate(()=>{document.querySelector('#bottomNav [data-nav="beranda"]').click();return [...document.querySelectorAll('.screen.active button, .topbar button, #bottomNav button')].filter(b=>b.offsetParent).map(b=>({t:b.innerText.trim().slice(0,24)||b.getAttribute('aria-label'),h:Math.round(b.getBoundingClientRect().height),w:Math.round(b.getBoundingClientRect().width)})).filter(x=>x.h<44)}));
// ---------- API PROBES (destruktif, terakhir) ----------
const spTok=await loginApi('sparepart@ess.demo','Sparepart123!');
const adTok=await loginApi('admin@ess.demo','Admin123!');
const probes=[
 ['utility tanggal invalid',await api('/api/utility','POST',{meter_id:2,date:'bukan-tanggal',value:1200},opTok)],
 ['utility tanggal kosong',await api('/api/utility','POST',{meter_id:2,date:'',value:1200},opTok)],
 ['utility tanggal 2026-13-40',await api('/api/utility','POST',{meter_id:2,date:'2026-13-40',value:1200},opTok)],
 ['utility backdate 11Des LPG 1200 > hari ini 1130',await api('/api/utility','POST',{meter_id:2,date:'2026-12-11',value:1200},opTok)],
 ['utility value 1e308 Solar 13Des',await api('/api/utility','POST',{meter_id:3,date:'2026-12-13',value:1e308},opTok)],
 ['preview value=abc',await api('/api/utility/preview?meter_id=1&date=2026-12-13&value=abc','GET',undefined,opTok)],
 ['preview meter 999',await api('/api/utility/preview?meter_id=999&date=2026-12-13&value=1','GET',undefined,opTok)],
 ['POC negatif',await api('/api/poc','POST',{date:'2026-12-10',pcs:-500,weight:null},opTok)],
 ['POC weight negatif',await api('/api/poc','POST',{date:'2026-12-09',pcs:1000,weight:-2},opTok)],
 ['POC masa depan 2027',await api('/api/poc','POST',{date:'2027-06-01',pcs:999999999,weight:1000},opTok)],
 ['POC tanggal kosong pcs0',await api('/api/poc','POST',{date:'',pcs:0,weight:null},opTok)],
 ['POC pcs desimal 1.5 (malformed int)',await api('/api/poc','POST','{"date":"2026-12-08","pcs":1.5}',opTok)],
 ['POC JSON rusak',await api('/api/poc','POST','{rusak',opTok)],
 ['issue qty negatif',await api('/api/sparepart/issue','POST',{material_id:1,qty:-5,reason:'negatif api',job_ref:'WO-API-NEG'},opTok)],
 ['issue qty 1e9',await api('/api/sparepart/issue','POST',{material_id:1,qty:1e9,reason:'huge',job_ref:'WO-HUGE'},opTok)],
 ['issue material 999',await api('/api/sparepart/issue','POST',{material_id:999,qty:1,reason:'x',job_ref:'y'},opTok)],
 ['issue alasan spasi API',await api('/api/sparepart/issue','POST',{material_id:1,qty:1,reason:'   ',job_ref:'   '},opTok)],
 ['operator approve API',await api('/api/sparepart/issue/'+big.id+'/approve','POST',{},opTok)],
 ['report tanggal invalid',await api('/api/report/daily?date=xyz','GET',undefined,opTok)],
 ['tanpa token',await api('/api/utility')],
 ['token palsu',await api('/api/utility','GET',undefined,'palsu')],
 ['DELETE /api/utility (method salah)',await api('/api/utility','DELETE',{meter_id:4,date:'2026-12-13',value:100400},opTok)],
 ['POST /api/meters (method salah)',await api('/api/meters','POST',{},opTok)],
];
for(const [n,r] of probes)log('API '+n,r.status+' '+JSON.stringify(r.body).slice(0,260));
// approve issue negatif -> stok naik?
const negIss=(await api('/api/sparepart/issue','GET',undefined,opTok)).body.find(x=>x.reason==='negatif api');
const stockBefore=(await api('/api/materials','GET',undefined,opTok)).body.find(m=>m.id===1).stock;
const apNeg=await api('/api/sparepart/issue/'+negIss.id+'/approve','POST',{},spTok);
const stockAfter=(await api('/api/materials','GET',undefined,opTok)).body.find(m=>m.id===1).stock;
log('approve qty -5: stok',`sebelum=${stockBefore} sesudah=${stockAfter} resp=${apNeg.status} ${JSON.stringify(apNeg.body).slice(0,200)}`);
log('approve dua kali (negatif lagi)',JSON.stringify(await api('/api/sparepart/issue/'+negIss.id+'/approve','POST',{},spTok)).slice(0,200));
// GET approve (method salah) pada issue pending valid milik operator
const pend=(await api('/api/sparepart/issue','GET',undefined,opTok)).body.find(x=>x.status==='PENDING'&&x.qty===1&&x.requested_by==='operator@ess.demo');
if(pend)log('GET approve issue '+pend.id,JSON.stringify(await api('/api/sparepart/issue/'+pend.id+'/approve','GET',undefined,adTok)).slice(0,220));
// login brute force ringan: 10x salah lalu benar
for(let i=0;i<10;i++)await api('/api/login','POST',{email:'admin@ess.demo',password:'salah'+i});
log('login benar setelah 10x salah', (await api('/api/login','POST',{email:'admin@ess.demo',password:'Admin123!'})).status);
// headers
const hr=await fetch(BASE+'/');log('header halaman',JSON.stringify(Object.fromEntries(hr.headers)));
log('CONSOLE/NETWORK ERRORS',JSON.stringify([...new Set(errors)]).slice(0,1500));
fs.writeFileSync(QA+'v0e-results.json',JSON.stringify({obs,errors:[...new Set(errors)]},null,1));
await browser.close();
console.log('DONE',obs.length,'observasi');
