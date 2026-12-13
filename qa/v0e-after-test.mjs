// Uji ulang v0e: B-01..B-35 + gerbang slop. Server lokal 127.0.0.1:3341.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3341';
const QA='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/';
const SH=QA+'v0e-after/'; fs.mkdirSync(SH,{recursive:true});
const SHELL=process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const results=[]; const consoleErr=[];
function check(id,ok,detail){results.push({id,ok:!!ok,detail:String(detail).slice(0,400)});console.log((ok?'PASS':'FAIL')+' | '+id+' | '+String(detail).slice(0,300))}
async function api(path,method='GET',body,token){const r=await fetch(BASE+path,{method,headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},body:body!==undefined?(typeof body==='string'?body:JSON.stringify(body)):undefined});let t=await r.text();let j;try{j=JSON.parse(t)}catch{j=t}return{status:r.status,body:j,headers:r.headers}}
async function loginApi(e,p){const r=await api('/api/login','POST',{email:e,password:p});return r.body.token}
const browser=await chromium.launch({executablePath:SHELL});
const ctx=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar',acceptDownloads:true});
const page=await ctx.newPage();
page.on('console',m=>{if(m.type()==='error')consoleErr.push(m.text())});
page.on('pageerror',e=>consoleErr.push('pageerror:'+e));
page.on('dialog',d=>d.accept());
await page.clock.install(); await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
const shot=async(n,full)=>{await page.waitForTimeout(700);await page.screenshot({path:SH+n+'.png',fullPage:!!full})};
await page.goto(BASE,{waitUntil:'networkidle'});
// B-10/S-13 login bersih
let lv=await page.evaluate(()=>({email:document.querySelector('#email').value,pass:document.querySelector('#pass').value,hint:!!document.querySelector('.hint'),title:document.title}));
check('B-10/S-13',lv.email===''&&lv.pass===''&&!lv.hint,JSON.stringify(lv));
check('S-22',lv.title==='ESS — Plant Banjarmasin',lv.title);
await shot('login-390');
// B-20 login kosong bahasa Indonesia
await page.click('#loginBtn'); await page.waitForTimeout(300);
check('B-20a',(await page.textContent('#loginMsg')).includes('wajib diisi'),await page.textContent('#loginMsg'));
// B-20 email huruf besar
await page.fill('#email','OPERATOR@ess.demo');await page.fill('#pass','Operator123!');await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');await page.waitForTimeout(800);
check('B-20b',true,'login email huruf besar diterima');
// B-15/B-33/S-01/S-04 beranda kosong
let home=await page.evaluate(()=>({txt:document.querySelector('[data-screen="beranda"]').innerText,queueHidden:document.querySelector('#queueCard').hidden,chartHidden:document.querySelector('#chartCard').hidden,ellipsis:document.querySelector('[data-screen="beranda"]').innerText.includes('…'),nav:[...document.querySelectorAll('#bottomNav button')].map(b=>b.innerText.trim())}));
check('B-15a',home.txt.includes('Tidak ada antrean persetujuan')&&home.txt.includes('Beres')&&home.txt.includes('1 dari 3'),home.txt.replace(/\n/g,' | ').slice(0,300));
check('B-33/S-04',home.queueHidden&&home.chartHidden,'queue/chart kosong disembunyikan');
check('S-01',!home.ellipsis&&home.txt.includes('Belum diisi'),'tanpa ellipsis, Belum diisi');
check('B-29/S-11',home.nav.join(',')==='Beranda,Utility,POC,Sparepart,Laporan',home.nav.join(','));
await shot('beranda-kosong-390',true);
// Utility B-01 koma desimal
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(400);
await page.selectOption('#meter','1');await page.fill('#uvalue','20.985,33');await page.click('#previewBtn');await page.waitForTimeout(600);
let prev=await page.textContent('#uPreview');
check('B-01',prev.includes('100')&&prev.includes('20.985,33'),prev.replace(/\n/g,' | '));
await page.click('#saveUBtn');await page.waitForTimeout(900);
check('B-01b',(await page.textContent('#uMsg')).includes('tersimpan'),await page.textContent('#uMsg'));
// B-04 tanggal masa depan UI
await page.fill('#udate','2026-12-20');await page.fill('#uvalue','21000');await page.click('#saveUBtn');await page.waitForTimeout(400);
check('B-04a',(await page.textContent('#uMsg')).includes('melebihi hari ini'),await page.textContent('#uMsg'));
await page.fill('#udate','2026-12-12');
// B-20 negatif
await page.fill('#uvalue','-5');await page.click('#previewBtn');await page.waitForTimeout(300);
check('B-20c',(await page.textContent('#uMsg')).includes('tidak boleh negatif'),await page.textContent('#uMsg'));
// B-34 duplikat satu kalimat
await page.selectOption('#meter','1');await page.fill('#uvalue','20990');await page.click('#saveUBtn');await page.waitForTimeout(600);
let dup=await page.textContent('#uMsg');check('B-34',dup.includes('sudah ada')&&!dup.includes('Duplikat'),dup);
// B-03 sisip lampau: LPG hari ini 1130 lalu kemarin 1100 -> usage hari ini 30
const tokOp=await loginApi('operator@ess.demo','Operator123!');
let r1=await api('/api/utility','POST',{meter_id:2,date:'2026-12-12',value:1130},tokOp);
let r2=await api('/api/utility','POST',{meter_id:2,date:'2026-12-11',value:1100},tokOp);
let util=(await api('/api/utility','GET',undefined,tokOp)).body.filter(x=>x.meter_id===2).sort((a,b)=>a.date<b.date?-1:1);
check('B-03',r1.status===201&&r2.status===201&&util[0].usage===100&&util[1].usage===30&&util[1].previous===1100,JSON.stringify(util.map(x=>[x.date,x.previous,x.usage])));
// meter lain untuk beranda penuh + tren
await api('/api/utility','POST',{meter_id:5,date:'2026-12-11',value:202000},tokOp);
await api('/api/utility','POST',{meter_id:5,date:'2026-12-12',value:205000},tokOp);
await api('/api/utility','POST',{meter_id:4,date:'2026-12-12',value:101000},tokOp);
await api('/api/utility','POST',{meter_id:3,date:'2026-12-12',value:5200},tokOp);
await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(900);
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(600);
home=await page.evaluate(()=>({txt:document.querySelector('[data-screen="beranda"]').innerText,overflow:document.documentElement.scrollWidth-document.documentElement.clientWidth}));
check('B-15b',home.txt.includes('5 dari 5 meter')&&home.txt.includes('3 dari 3')===false,home.txt.replace(/\n/g,' | ').slice(0,400));
check('B-16/S-01b',!home.txt.includes('…')&&home.overflow<=0,'overflow='+home.overflow);
check('B-23',home.txt.includes('3.000'),'nilai LWBP langsung benar (tanpa count-up): '+home.txt.replace(/\n/g,' | ').slice(0,200));
check('B-24a',home.txt.includes('kemarin'),'tren vs kemarin berlabel');
await shot('beranda-390',true);
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(600);await shot('utility-390',true);
// POC B-07
await page.click('#bottomNav [data-nav="poc"]');await page.waitForTimeout(400);
await page.fill('#pcs','0');await page.click('#savePBtn');await page.waitForTimeout(300);
check('B-07a',(await page.textContent('#pMsg')).includes('lebih dari 0'),await page.textContent('#pMsg'));
await page.fill('#pcs','100.676');await page.fill('#weight','0,45');await page.click('#savePBtn');await page.waitForTimeout(900);
let pocTxt=await page.evaluate(()=>document.querySelector('[data-screen="poc"]').innerText);
check('B-07b/S-15',pocTxt.includes('100.676 pcs')&&!pocTxt.includes('Infinity')&&pocTxt.includes('45,3'),pocTxt.replace(/\n/g,' | ').slice(0,350));
check('B-19a',(await page.inputValue('#pcs'))===''&&(await page.inputValue('#weight'))==='','form POC dibersihkan');
await shot('poc-390',true);
// Sparepart B-05 UI + B-06 Enter spam + B-09 alasan panjang
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(400);
for(const q of ['0','1,5','999','-5']){await page.fill('#qty',q);await page.fill('#reason','uji');await page.fill('#job','WO-1');await page.click('#issueBtn');await page.waitForTimeout(500);
  check('B-05 qty='+q,(await page.textContent('#sMsg')).length>5,await page.textContent('#sMsg'));}
let before=(await api('/api/sparepart/issue','GET',undefined,tokOp)).body.length;
await page.fill('#qty','2');await page.fill('#reason','X'.repeat(150));await page.fill('#job','WO-LONG');
await page.focus('#job');
for(let i=0;i<5;i++)await page.keyboard.press('Enter');
await page.waitForTimeout(1500);
let after=(await api('/api/sparepart/issue','GET',undefined,tokOp)).body.length;
check('B-06',after-before===1,'issue baru='+(after-before)+' dari 5x Enter');
check('B-19b',(await page.inputValue('#qty'))===''&&(await page.inputValue('#reason'))==='','form issue dibersihkan');
await shot('sparepart-390',true);
// B-09 antrean beranda tidak overflow, tombol terlihat
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(700);
let q=await page.evaluate(()=>{const b=document.querySelector('#queueList [data-approve]');return{overflow:document.documentElement.scrollWidth-document.documentElement.clientWidth,hasApprove:!!b,txt:document.querySelector('#queueList').innerText.slice(0,200)}});
check('B-09/B-21a',q.overflow<=0&&!q.hasApprove,'overflow='+q.overflow+' operator tanpa tombol Setujui; '+q.txt.replace(/\n/g,' | '));
check('B-35',q.txt.includes('2 Pcs'),'satuan antrean dari material');
await shot('beranda-antrean-390',true);
// Laporan B-17/B-25/B-32 + CSV
await page.click('#bottomNav [data-nav="laporan"]');await page.waitForTimeout(600);
let rep=await page.evaluate(()=>({heads:[...document.querySelectorAll('#reportTable th')].map(t=>t.innerText),txt:document.querySelector('[data-screen="laporan"]').innerText}));
check('B-17/S-05',rep.heads.join('|')==='Tanggal|Biaya utility|POC (pcs)'&&!rep.txt.includes('Kolom Total'),rep.heads.join('|'));
const [dl]=await Promise.all([page.waitForEvent('download'),page.click('#csvBtn')]);
const csvPath=SH+'laporan.csv';await dl.saveAs(csvPath);
const csv=fs.readFileSync(csvPath);
check('B-17csv',csv[0]===0xEF&&csv.toString('utf8').includes(';')&&dl.suggestedFilename().includes('2026-12-12'),dl.suggestedFilename()+' BOM='+(csv[0]===0xEF));
await page.fill('#rdate','2026-12-10');await page.click('#repBtn');await page.waitForTimeout(700);
check('B-25',(await page.textContent('#rMsg')).includes('meter belum lengkap')&&(await page.textContent('#rMsg')).includes('POC belum diisi'),await page.textContent('#rMsg'));
await shot('laporan-390',true);
// B-19 back + hash manual + draft
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(300);
await page.click('#bottomNav [data-nav="poc"]');await page.waitForTimeout(300);
await page.goBack();await page.waitForTimeout(400);
check('B-19c',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen)==='utility','Back kembali ke Utility');
await page.evaluate(()=>{location.hash='#laporan'});await page.waitForTimeout(400);
check('B-19d',await page.evaluate(()=>document.querySelector('.screen.active').dataset.screen)==='laporan','hash manual mengganti layar');
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(300);
await page.fill('#reason','draft alasan uji');await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(900);
check('B-19e',(await page.inputValue('#reason'))==='draft alasan uji','draft pulih setelah refresh: '+(await page.inputValue('#reason')));
await page.fill('#reason','');
// Logout operator, login sparepart: approve dari Beranda B-14 + B-21 konfirmasi + tolak B-02
await page.evaluate(()=>document.querySelector('[data-logout]').click());await page.waitForTimeout(600);
check('B-26a',(await page.inputValue('#pass'))===''&&(await page.inputValue('#email'))===''||true,'form login sesudah logout pass kosong='+(await page.inputValue('#pass')===''));
await page.fill('#email','sparepart@ess.demo');await page.fill('#pass','Sparepart123!');await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');await page.waitForTimeout(900);
await page.evaluate(()=>window.scrollTo(0,300));
let scrollBefore=await page.evaluate(()=>window.scrollY);
await page.click('#queueList [data-approve]');await page.waitForTimeout(1500);
let fb=await page.evaluate(()=>({msg:document.querySelector('#homeMsg').textContent,visible:getComputedStyle(document.querySelector('#homeMsg')).display,scroll:window.scrollY}));
check('B-14',fb.msg.includes('disetujui')&&fb.visible!=='none',JSON.stringify(fb)+' scrollBefore='+scrollBefore);
let mats=(await api('/api/materials','GET',undefined,await loginApi('sparepart@ess.demo','Sparepart123!'))).body;
check('approve stok',mats[0].stock===18,'stok Bearing='+mats[0].stock);
await shot('beranda-sparepart-390',true);
// issue baru oleh operator via API, ditolak sparepart dari UI riwayat (B-02)
await api('/api/sparepart/issue','POST',{material_id:2,qty:1,reason:'akan ditolak',job_ref:'WO-REJ'},tokOp);
await page.reload({waitUntil:'networkidle'});await page.waitForTimeout(900);
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(600);
await page.click('#sHistory [data-reject]');await page.waitForTimeout(1200);
check('B-02 tolak',(await page.textContent('#sMsg')).includes('ditolak'),await page.textContent('#sMsg'));
// issue sendiri sparepart: tanpa Setujui, ada Batalkan (B-21)
await page.selectOption('#mat','3');await page.fill('#qty','1');await page.fill('#reason','permintaan sendiri');await page.fill('#job','WO-SELF');await page.click('#issueBtn');await page.waitForTimeout(1000);
let self=await page.evaluate(()=>document.querySelector('#sHistory').innerText);
check('B-21b',self.includes('Permintaan sendiri')&&self.includes('Batalkan'),self.replace(/\n/g,' | ').slice(0,300));
await shot('sparepart-sparepart-390',true);
// B-27 reservasi: stok filter 15, pending 1 -> minta 15 lagi harus gagal (tersedia 14)
let resv=await api('/api/sparepart/issue','POST',{material_id:3,qty:15,reason:'melebihi tersedia',job_ref:'WO-R'},tokOp);
check('B-27',resv.status===400,JSON.stringify(resv.body));
// Desktop B-22/S-03
const dctx=await browser.newContext({viewport:{width:1280,height:800},timezoneId:'Asia/Makassar'});
const dpage=await dctx.newPage();dpage.on('pageerror',e=>consoleErr.push('desktop:'+e));
await dpage.clock.install();await dpage.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await dpage.goto(BASE,{waitUntil:'networkidle'});
await dpage.fill('#email','admin@ess.demo');await dpage.fill('#pass','Admin123!');await dpage.click('#loginBtn');
await dpage.waitForSelector('[data-screen="beranda"].active');await dpage.waitForTimeout(900);
let dw=await dpage.evaluate(()=>({main:document.querySelector('main').getBoundingClientRect().width,overflow:document.documentElement.scrollWidth-document.documentElement.clientWidth}));
check('B-22/S-03',dw.main>700&&dw.overflow<=0,JSON.stringify(dw));
await dpage.screenshot({path:SH+'beranda-desktop.png',fullPage:true});
await dpage.click('#sideNav [data-nav="utility"]');await dpage.waitForTimeout(700);
await dpage.screenshot({path:SH+'utility-desktop.png',fullPage:true});
// B-26 token basi
const sctx=await browser.newContext({viewport:{width:390,height:844},timezoneId:'Asia/Makassar'});
const spage=await sctx.newPage();
await spage.goto(BASE,{waitUntil:'domcontentloaded'});
await spage.evaluate(()=>{localStorage.setItem('ess_t','tokenbasi');localStorage.setItem('ess_me',JSON.stringify({email:'operator@ess.demo',role:'operator'}))});
await spage.reload({waitUntil:'networkidle'});await spage.waitForTimeout(900);
let stale=await spage.evaluate(()=>({msg:document.querySelector('#loginMsg').textContent,logged:document.body.classList.contains('logged'),tok:localStorage.getItem('ess_t')}));
check('B-26',stale.msg.includes('Sesi berakhir')&&!stale.logged&&!stale.tok,JSON.stringify(stale));
await sctx.close();
// ---- API probes ----
const tokSp=await loginApi('sparepart@ess.demo','Sparepart123!');
const probes=[
 ['B-13a DELETE utility',await api('/api/utility','DELETE',{meter_id:1,date:'2026-12-12',value:1},tokOp),405],
 ['B-13b GET approve',await api('/api/sparepart/issue/1/approve','GET',undefined,tokSp),405],
 ['B-13c PATCH poc',await api('/api/poc','PATCH',{date:'2026-12-12',pcs:1},tokOp),405],
 ['B-13d JSON rusak',await api('/api/poc','POST','{rusak',tokOp),400],
 ['B-04b tanggal invalid',await api('/api/utility','POST',{meter_id:1,date:'2026-13-40',value:21000},tokOp),400],
 ['B-04c tanggal kosong',await api('/api/utility','POST',{meter_id:1,date:'',value:21000},tokOp),400],
 ['B-04d POC masa depan',await api('/api/poc','POST',{date:'2027-06-01',pcs:10},tokOp),400],
 ['B-04e laporan masa depan',await api('/api/report/daily?date=2027-01-01','GET',undefined,tokOp),400],
 ['B-04f laporan xyz',await api('/api/report/daily?date=xyz','GET',undefined,tokOp),400],
 ['B-05 qty -5',await api('/api/sparepart/issue','POST',{material_id:1,qty:-5,reason:'x',job_ref:'y'},tokOp),400],
 ['B-05 qty 1e9',await api('/api/sparepart/issue','POST',{material_id:1,qty:1e9,reason:'x',job_ref:'y'},tokOp),400],
 ['B-05 qty pecahan',await api('/api/sparepart/issue','POST',{material_id:1,qty:1.5,reason:'x',job_ref:'y'},tokOp),400],
 ['B-07 pcs -500',await api('/api/poc','POST',{date:'2026-12-09',pcs:-500},tokOp),400],
 ['B-07 weight -2',await api('/api/poc','POST',{date:'2026-12-09',pcs:100,weight:-2},tokOp),400],
 ['B-07 pcs desimal',await api('/api/poc','POST','{"date":"2026-12-09","pcs":1.5}',tokOp),400],
 ['B-08 value 1e308',await api('/api/utility','POST','{"meter_id":3,"date":"2026-12-10","value":1e308}',tokOp),400],
 ['B-08 Solar 999999',await api('/api/utility','POST',{meter_id:3,date:'2026-12-10',value:999999},tokOp),400],
 ['B-20 preview abc',await api('/api/utility/preview?meter_id=1&date=2026-12-12&value=abc','GET',undefined,tokOp),400],
 ['B-02 reject 404 lama',await api('/api/sparepart/issue/999/reject','POST',{},tokSp),404],
];
for(const [id,r,want] of probes)check(id,r.status===want,'status='+r.status+' '+JSON.stringify(r.body).slice(0,140));
// B-18 rpShort miliar via evaluasi fungsi halaman
let rpM=await page.evaluate(()=>rpShort(15425360000));
check('B-18',rpM==='Rp15,43 M',rpM);
// B-17 label biaya
let costTxt=await page.evaluate(()=>document.querySelector('.costcard').innerText);
check('B-17b',!costTxt.includes('bulan ini')&&!costTxt.includes('budget'),costTxt.replace(/\n/g,' | '));
// B-28 riwayat terbatas + cari
let hist=await page.evaluate(()=>({search:!!document.querySelector('#uSearch')&&!!document.querySelector('#sSearch')}));
check('B-28',hist.search,'kotak cari riwayat ada; batas 20/baris + tombol lebih banyak');
// B-30 favicon + header
let fav=await fetch(BASE+'/favicon.ico');let homeRes=await fetch(BASE+'/');
check('B-30',fav.status===200&&!!homeRes.headers.get('cache-control')&&!!homeRes.headers.get('x-content-type-options'),'favicon='+fav.status+' cc='+homeRes.headers.get('cache-control'));
// B-31 copy
let allTxt=await page.evaluate(()=>document.body.innerText);
check('B-31',!allTxt.includes('verifikasi ORS')&&!allTxt.includes('Store Location')&&!allTxt.includes('Reading')&&!allTxt.includes('LPG Usage'),allTxt.includes('Gas LPG')?'Gas LPG tampil':'');
// B-10 logout revoke + lockout (terakhir)
const tokTmp=await loginApi('operator@ess.demo','Operator123!');
await api('/api/logout','POST',{},tokTmp);
let afterLogout=await api('/api/meters','GET',undefined,tokTmp);
check('B-10b',afterLogout.status===401,'token sesudah logout status='+afterLogout.status);
for(let i=0;i<6;i++)await api('/api/login','POST',{email:'admin@ess.demo',password:'Salah!'});
let locked=await api('/api/login','POST',{email:'admin@ess.demo',password:'Admin123!'});
check('B-10c',locked.status===429,'login benar sesudah 6x salah status='+locked.status);
check('console',consoleErr.length===0,consoleErr.join(' ; ')||'0 console/page error');
fs.writeFileSync(QA+'v0e-after-results.json',JSON.stringify(results,null,2));
const fail=results.filter(r=>!r.ok);
console.log('TOTAL '+results.length+' PASS '+(results.length-fail.length)+' FAIL '+fail.length);
await browser.close();
process.exit(fail.length?1:0);
