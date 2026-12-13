// QA Integrator ESS v1 — alur penuh administrator nyata, server lokal terisolasi.
// Password dibaca dari qa/admin-credential.txt, tidak pernah dicetak.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE='http://127.0.0.1:3329';
const QA='/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/';
const SH=QA+'v1-final/';
fs.mkdirSync(SH,{recursive:true});
const cred=fs.readFileSync(QA+'admin-credential.txt','utf8');
const ADMIN_PW=(cred.match(/^password:\s*(.+)$/m)||[])[1].trim();
const SHELL=process.env.HOME+'/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const results=[];const errors=[];
function check(name,ok,detail=''){results.push({name,ok:!!ok,detail:String(detail).slice(0,400)});console.log((ok?'PASS':'FAIL')+' | '+name+(detail?' | '+String(detail).slice(0,220):''))}
async function api(path,method='GET',body,token,raw){
  const r=await fetch(BASE+path,{method,headers:{...(raw?{'Content-Type':'text/csv'}:{'Content-Type':'application/json'}),...(token?{Authorization:'Bearer '+token}:{})},
    body:body!==undefined?(typeof body==='string'?body:JSON.stringify(body)):undefined});
  const t=await r.text();let j;try{j=JSON.parse(t)}catch{j=t}
  return{status:r.status,body:j,raw:t};
}
const browser=await chromium.launch({executablePath:SHELL});
function watch(page){page.on('console',m=>{if(m.type()==='error')errors.push(m.text())});
  page.on('pageerror',e=>errors.push('pageerror:'+e));
  page.on('response',r=>{if(r.status()>=400)errors.push('HTTP '+r.status()+' '+r.url())});
  page.on('dialog',d=>d.accept());}
const shot=async(page,n,full)=>{await page.waitForTimeout(700);await page.screenshot({path:SH+n+'.png',fullPage:!!full});console.log('SHOT',n)};
const txt=async(page,sel)=>page.evaluate(s=>{const e=document.querySelector(s);return e?e.innerText:''},sel);

// ---------- API: kosong jujur + demo ditolak ----------
let r=await api('/api/health');check('health v1.0.0',r.status===200&&r.body.version==='v1.0.0',JSON.stringify(r.body));
r=await api('/api/login','POST',{username:'admin@ess.demo',password:'Admin123!'});
check('akun demo ditolak 401',r.status===401,'status '+r.status);
r=await api('/api/login','POST',{username:'administrator',password:ADMIN_PW});
check('login administrator (kredensial laporan)',r.status===200&&r.body.role==='admin'&&r.body.role_label==='Administrator','role '+r.body.role+'/'+r.body.role_label);
const TOK=r.body.token;
for(const [path,label] of [['/api/utility','utility'],['/api/poc','poc'],['/api/materials','materials'],['/api/sparepart/issue','issues']]){
  r=await api(path,'GET',undefined,TOK);check('awal kosong jujur: '+label,Array.isArray(r.body)&&r.body.length===0,'len '+(r.body||[]).length);}
r=await api('/api/config','GET',undefined,TOK);
check('config: faktor gas belum ditetapkan',r.body.gas_factor_kg_per_m3===null&&r.body.gas_factor_set===false);
const gasMeter=r.body.meters.find(m=>m.id===2);
check('meter LPG M3 billing Kg initial null',gasMeter.unit==='M3'&&gasMeter.billing_unit==='Kg'&&gasMeter.initial===null,JSON.stringify(gasMeter));
r=await api('/api/users','GET',undefined,TOK);
check('users: hanya administrator, tanpa pass_hash',r.body.length===1&&r.body[0].username==='administrator'&&!JSON.stringify(r.body).includes('pass_hash'));

// ---------- UI 390px ----------
const ctx=await browser.newContext({viewport:{width:390,height:844},deviceScaleFactor:2,timezoneId:'Asia/Makassar',acceptDownloads:true});
const page=await ctx.newPage();watch(page);
await page.clock.install();await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page.goto(BASE,{waitUntil:'networkidle'});
check('login username tampil',await page.evaluate(()=>!!document.querySelector('#username')));
await shot(page,'01-login-390');
await page.fill('#username','administrator');await page.fill('#pass',ADMIN_PW);
await page.click('#loginBtn');await page.waitForTimeout(1200);
check('UI login -> Beranda',await page.evaluate(()=>document.body.classList.contains('logged')));
let home=await txt(page,'[data-screen="beranda"]');
check('Beranda kosong jujur',home.includes('Belum diisi')&&home.includes('Belum ada permintaan')&&home.includes('1 dari 3'),home.replace(/\n/g,' ').slice(0,200));
check('kartu Pengelolaan Administrator tampil',await page.evaluate(()=>!document.querySelector('#adminCard').hidden));
await shot(page,'02-beranda-kosong-390',true);

// Pengaturan: faktor gas uji + baseline gas
await page.click('#adminCard [data-go="pengaturan"]');await page.waitForTimeout(900);
check('pengaturan: faktor belum ditetapkan jujur',(await txt(page,'#gasFactorState')).includes('belum ditetapkan'));
await shot(page,'03-pengaturan-awal-390',true);
await page.fill('#setGasFactor','2');
await page.fill('#setGasSource','Faktor uji QA lokal integrator 12 Des 2026, bukan faktor nyata');
await page.click('#setBtn');await page.waitForTimeout(1200);
check('faktor gas uji tersimpan',(await txt(page,'#setMsg')).includes('tersimpan'),await txt(page,'#setMsg'));
check('state faktor tampil + sumber',(await txt(page,'#gasFactorState')).includes('2 kg per m³'));
await page.selectOption('#setMeter','2');await page.waitForTimeout(300);
await page.fill('#setInitial','1000');
await page.fill('#setInitialSource','Baseline uji QA lokal integrator 12 Des 2026');
await page.click('#initialBtn');await page.waitForTimeout(1200);
check('baseline gas tersimpan',(await txt(page,'#initialMsg')).includes('tersimpan'),await txt(page,'#initialMsg'));
await shot(page,'04-pengaturan-faktor-390',true);

// Utility gas: 1005 - 1000 = 5 m3 x 2 = 10 kg x 19279 = Rp192.790
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(700);
await page.selectOption('#meter','2');await page.waitForTimeout(300);
check('hint gas faktor+harga',(await txt(page,'#gasHint')).includes('2 kg/m³'));
await page.fill('#uvalue','1005');await page.click('#previewBtn');await page.waitForTimeout(900);
let prev=await txt(page,'#uPreview');
check('pratinjau gas 5 m³ -> 10 kg -> Rp192.790',prev.includes('5 m³')&&prev.includes('10 kg')&&prev.includes('Rp192.790'),prev.replace(/\n/g,' '));
await shot(page,'05-utility-gas-pratinjau-390',true);
await page.click('#saveUBtn');await page.waitForTimeout(1300);
check('gas tersimpan + pesan kg/biaya',(await txt(page,'#uMsg')).includes('10 kg'),await txt(page,'#uMsg'));

// Utility Air: reading pertama = BASELINE
await page.selectOption('#meter','1');await page.fill('#uvalue','500');
await page.click('#previewBtn');await page.waitForTimeout(900);
prev=await txt(page,'#uPreview');
check('pratinjau BASELINE air',prev.includes('Baseline')&&prev.includes('pemakaian hari ini 0'),prev.replace(/\n/g,' ').slice(0,220));
await page.click('#saveUBtn');await page.waitForTimeout(1300);
check('baseline air tersimpan',(await txt(page,'#uMsg')).includes('tersimpan'),await txt(page,'#uMsg'));
await shot(page,'06-utility-390',true);

// POC
await page.click('#bottomNav [data-nav="poc"]');await page.waitForTimeout(600);
await page.fill('#pcs','100.676');await page.fill('#weight','0,45');
await page.click('#savePBtn');await page.waitForTimeout(1300);
check('POC tersimpan 100.676 pcs / ton',(await txt(page,'#pMsg')).includes('100.676'),await txt(page,'#pMsg'));
await shot(page,'07-poc-390',true);

// Sparepart kosong jujur dulu
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(600);
check('sparepart kosong jujur',(await txt(page,'#stockTable')).includes('Belum ada material'));
await shot(page,'08-sparepart-kosong-390',true);

// Import material contoh -> stok
await page.evaluate(()=>{location.hash='#import'});await page.waitForTimeout(800);
await page.selectOption('#impKind','materials');
const tplDl=page.waitForEvent('download');await page.click('#tplBtn');const tpl=await tplDl;
await tpl.saveAs(SH+'template-import-materials.csv');
check('unduh template material',fs.readFileSync(SH+'template-import-materials.csv','utf8').includes('code;name;unit;stock;last_price'));
await page.setInputFiles('#impFile',{name:'material-qa.csv',mimeType:'text/csv',
  buffer:Buffer.from('code;name;unit;stock;last_price\r\nQA-001;Bearing QA uji;Pcs;10;50000\r\nQA-002;Belt QA uji;Pcs;4;125000\r\n')});
await page.waitForTimeout(700);
check('pratinjau import material',(await txt(page,'#impPreview')).includes('2 baris data'));
await page.click('#impBtn');await page.waitForTimeout(1500);
check('import material 2 sukses',(await txt(page,'#impResult')).includes('2 sukses'),await txt(page,'#impResult'));
await shot(page,'09-import-material-390',true);

// Import utility contoh (kemarin LWBP) + import ulang idempoten via API
await page.selectOption('#impKind','utility');await page.waitForTimeout(300);
await page.setInputFiles('#impFile',{name:'utility-qa.csv',mimeType:'text/csv',
  buffer:Buffer.from('date;meter_id;value;previous\r\n2026-12-11;5;10000;9000\r\n2026-12-11;2;1000;995\r\n')});
await page.waitForTimeout(700);await page.click('#impBtn');await page.waitForTimeout(1500);
check('import utility 2 sukses',(await txt(page,'#impResult')).includes('2 sukses'),await txt(page,'#impResult'));
r=await api('/api/import/utility','POST','date;meter_id;value;previous\n2026-12-11;5;10000;9000\n',TOK,true);
check('import ulang idempoten dilewati',r.body.dilewati===1&&r.body.sukses===0,JSON.stringify(r.body));
// Import POC kemarin
await page.selectOption('#impKind','poc');await page.waitForTimeout(300);
await page.setInputFiles('#impFile',{name:'poc-qa.csv',mimeType:'text/csv',
  buffer:Buffer.from('date;pcs;weight\r\n2026-12-11;99000;0,45\r\n')});
await page.waitForTimeout(700);await page.click('#impBtn');await page.waitForTimeout(1500);
check('import POC 1 sukses',(await txt(page,'#impResult')).includes('1 sukses'),await txt(page,'#impResult'));
await shot(page,'10-import-390',true);

// Pengguna: buat Operator + Admin Sparepart
await page.evaluate(()=>{location.hash='#pengguna'});await page.waitForTimeout(1000);
check('daftar pengguna administrator',(await txt(page,'#usersList')).includes('administrator'));
async function buatUser(name,username,role,pw){
  await page.fill('#nuName',name);await page.fill('#nuUsername',username);
  await page.selectOption('#nuRole',role);await page.fill('#nuPass',pw);await page.fill('#nuPass2',pw);
  await page.click('#nuBtn');await page.waitForTimeout(1400);
  return txt(page,'#nuMsg');}
let msg=await buatUser('Operator QA','operator.qa','operator','OperatorQA123');
check('buat user Operator',msg.includes('dibuat')&&msg.includes('Operator'),msg);
msg=await buatUser('Sparepart QA','sparepart.qa','sparepart','SparepartQA123');
check('buat user Admin Sparepart',msg.includes('dibuat'),msg);
check('daftar 3 pengguna + peran',(await txt(page,'#usersList')).includes('Admin Sparepart'));
await shot(page,'11-pengguna-390',true);

// Good Issue sebagai administrator
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(800);
check('stok material tampil',(await txt(page,'#stockTable')).includes('Bearing QA uji'));
await page.fill('#qty','2');await page.fill('#reason','Penggantian bearing uji QA');
await page.fill('#job','WO-QA-001');await page.click('#issueBtn');await page.waitForTimeout(1400);
check('Good Issue terkirim menunggu',(await txt(page,'#sMsg')).includes('Menunggu persetujuan'),await txt(page,'#sMsg'));
check('permintaan sendiri tidak bisa approve UI',(await txt(page,'#sHistory')).includes('Permintaan sendiri'));
await shot(page,'12-sparepart-390',true);

// Laporan + export CSV/XLSX/PDF harian
await page.click('#bottomNav [data-nav="laporan"]');await page.waitForTimeout(800);
await shot(page,'13-laporan-390',true);
async function unduh(sel,name){
  await page.evaluate(q=>document.querySelector(q).scrollIntoView({block:'center'}),sel);
  await page.waitForTimeout(400);
  const dlp=page.waitForEvent('download');await page.click(sel);const dl=await dlp;
  const path=SH+name;await dl.saveAs(path);await page.waitForTimeout(600);
  return{path,msg:await txt(page,'#expMsg')};}
let d=await unduh('#expCsv','export-harian.csv');
let csv=fs.readFileSync(d.path,'utf8');
check('export CSV harian isi gas+biaya',csv.includes('LPG Usage')&&csv.includes('Rp192.790')&&csv.includes('POC'),csv.slice(0,260).replace(/\n/g,' | '));
d=await unduh('#expXlsx','export-harian.xlsx');
let xb=fs.readFileSync(d.path);
check('export XLSX magic zip + ukuran',xb[0]===0x50&&xb[1]===0x4b&&xb.length>1000,xb.length+' byte');
d=await unduh('#expPdf','export-harian.pdf');
let pdf=fs.readFileSync(d.path,'utf8');
check('export PDF header + isi',pdf.startsWith('%PDF')&&pdf.includes('Laporan Harian ESS'),pdf.length+' byte');
await page.click('#perMonthly');await page.waitForTimeout(400);
d=await unduh('#expCsv','export-bulanan.csv');
csv=fs.readFileSync(d.path,'utf8');
check('export CSV bulanan',csv.includes('Laporan Bulanan ESS')&&csv.includes('Tren biaya harian'),csv.slice(0,200).replace(/\n/g,' | '));
await page.click('#perDaily');await page.waitForTimeout(300);
// laporan harian per tanggal UI
await page.click('#repBtn');await page.waitForTimeout(1000);
check('laporan harian UI total tanpa... gas terhitung',(await txt(page,'#rOut')).includes('Total biaya utility'),(await txt(page,'#rOut')).replace(/\n/g,' ').slice(0,220));

// Koreksi gas 1005 -> 1006 (6 m3 = 12 kg = Rp231.348) + audit
await page.click('#bottomNav [data-nav="utility"]');await page.waitForTimeout(800);
await page.evaluate(()=>{const rows=[...document.querySelectorAll('#uHistory .row')];
  const row=rows.find(x=>x.innerText.includes('Gas LPG'));row.querySelector('[data-correct-u]').click()});
await page.waitForTimeout(700);
check('dialog koreksi terbuka',await page.evaluate(()=>document.querySelector('#dlg').open));
await page.fill('#dlgVal','1006');await page.fill('#dlgReason','Salah baca digit terakhir saat input QA');
await shot(page,'14-koreksi-dialog-390');
await page.click('#dlgOk');await page.waitForTimeout(1500);
check('koreksi tersimpan',(await txt(page,'#uMsg')).includes('Koreksi'),await txt(page,'#uMsg'));
r=await api('/api/utility','GET',undefined,TOK);
const gasToday=r.body.find(x=>x.meter_id===2&&x.date==='2026-12-12');
check('hasil koreksi 6 m³=12 kg=Rp231.348',gasToday.usage===6&&gasToday.usage_kg===12&&gasToday.cost===231348,JSON.stringify(gasToday));
await page.evaluate(()=>{location.hash='#audit'});await page.waitForTimeout(1000);
await page.fill('#auditSearch','koreksi_reading');await page.waitForTimeout(500);
check('audit koreksi tampil + alasan',(await txt(page,'#auditList')).includes('koreksi_reading')&&(await txt(page,'#auditList')).includes('Salah baca'));
await shot(page,'15-audit-390',true);
r=await api('/api/audit?limit=50','GET',undefined,TOK);
const kor=r.body.find(x=>x.action==='koreksi_reading');
check('audit before/after koreksi',!!kor&&kor.before&&kor.after&&kor.actor==='administrator');
check('audit faktor+import+user tercatat',['set_faktor_gas','import_materials','buat_user'].every(a=>r.body.some(x=>x.action===a)));

// Beranda akhir 390
await page.click('#bottomNav [data-nav="beranda"]');await page.waitForTimeout(900);
home=await txt(page,'[data-screen="beranda"]');
check('Beranda gas 12 kg tampil',home.includes('12')&&home.includes('kg'),home.replace(/\n/g,' ').slice(0,260));
await shot(page,'16-beranda-390',true);
const overflow=await page.evaluate(()=>({sw:document.documentElement.scrollWidth,iw:window.innerWidth}));
check('overflow 390',overflow.sw<=overflow.iw,JSON.stringify(overflow));

// Logout -> login Admin Sparepart approve Good Issue
await page.click('.topbar [data-logout]');await page.waitForTimeout(700);
await page.fill('#username','sparepart.qa');await page.fill('#pass','SparepartQA123');
await page.click('#loginBtn');await page.waitForTimeout(1200);
check('login Admin Sparepart, tanpa kartu admin',await page.evaluate(()=>document.body.classList.contains('logged')&&document.querySelector('#adminCard').hidden));
await page.click('#bottomNav [data-nav="sparepart"]');await page.waitForTimeout(800);
await page.click('#sHistory [data-approve]');await page.waitForTimeout(1500);
check('approve Good Issue + sisa stok 8',(await txt(page,'#sMsg')).includes('Sisa stok sekarang 8'),await txt(page,'#sMsg'));
await shot(page,'17-sparepart-approve-390',true);
await page.click('.topbar [data-logout]');await page.waitForTimeout(700);

// Login Operator: tanpa admin, API 403
await page.fill('#username','operator.qa');await page.fill('#pass','OperatorQA123');
await page.click('#loginBtn');await page.waitForTimeout(1200);
check('login Operator tanpa kartu admin',await page.evaluate(()=>document.body.classList.contains('logged')&&document.querySelector('#adminCard').hidden));
await page.evaluate(()=>{location.hash='#pengguna'});await page.waitForTimeout(700);
check('Operator diarahkan dari layar admin',await page.evaluate(()=>document.querySelector('[data-screen="beranda"]').classList.contains('active')));
await shot(page,'18-beranda-operator-390',true);
r=await api('/api/login','POST',{username:'operator.qa',password:'OperatorQA123'});
const OTOK=r.body.token;
r=await api('/api/users','GET',undefined,OTOK);check('Operator GET users 403',r.status===403,'status '+r.status);
r=await api('/api/config/gas-factor','PUT',{factor_kg_per_m3:9,source:'coba operator'},OTOK);
check('Operator set faktor 403',r.status===403,'status '+r.status);
r=await api('/api/import/utility','POST','date;meter_id;value\n2026-12-10;1;1\n',OTOK,true);
check('Operator import 403',r.status===403,'status '+r.status);
await ctx.close();

// ---------- Desktop ----------
const ctx2=await browser.newContext({viewport:{width:1280,height:900},timezoneId:'Asia/Makassar',acceptDownloads:true});
const dp=await ctx2.newPage();watch(dp);
await dp.clock.install();await dp.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await dp.goto(BASE,{waitUntil:'networkidle'});
await dp.fill('#username','administrator');await dp.fill('#pass',ADMIN_PW);
await dp.click('#loginBtn');await dp.waitForTimeout(1300);
const sideCount=await dp.evaluate(()=>document.querySelectorAll('#sideNav [data-nav]').length);
check('desktop sidenav 9 item Administrator',sideCount===9,'count '+sideCount);
await shot(dp,'19-beranda-desktop',true);
await dp.click('#sideNav [data-nav="pengguna"]');await dp.waitForTimeout(1100);
await shot(dp,'20-pengguna-desktop',true);
await dp.click('#sideNav [data-nav="laporan"]');await dp.waitForTimeout(800);
await shot(dp,'21-laporan-desktop',true);
const dov=await dp.evaluate(()=>({sw:document.documentElement.scrollWidth,iw:window.innerWidth}));
check('overflow desktop',dov.sw<=dov.iw,JSON.stringify(dov));
await ctx2.close();
await browser.close();

check('console/page/HTTP error 0',errors.length===0,errors.join(' ;; '));
const fail=results.filter(x=>!x.ok);
fs.writeFileSync(SH+'test-results.json',JSON.stringify({total:results.length,pass:results.length-fail.length,fail:fail.length,errors,results},null,2));
console.log(`\nTOTAL ${results.length} PASS ${results.length-fail.length} FAIL ${fail.length} consoleErrors ${errors.length}`);
process.exit(fail.length?1:0);
