import fs from 'fs';
const BASE='http://127.0.0.1:18120', PASS='QaStaging111x';
let pass=0,fail=0;
const ck=(n,c,x='')=>{c?pass++:fail++;console.log((c?'PASS ':'FAIL ')+n,x)};
async function api(path,method='GET',token='',body){
  const r=await fetch(BASE+path,{method,headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},
    body:body!==undefined?JSON.stringify(body):undefined});
  const txt=await r.text(); let j=null; try{j=JSON.parse(txt)}catch(e){}
  return {status:r.status,j,txt,headers:r.headers};
}
const login=async u=>(await api('/api/login','POST','',{username:u,password:PASS})).j?.token;
const health=await api('/api/health');
ck('health v1.20.0',health.j.version==='v1.20.0',JSON.stringify(health.j));
const users=['qaoperator','qashift','qaspv','qasparepart','qamanagement','qaadmin'];
const tok={}; for(const u of users) tok[u]=await login(u);
ck('login 6 akun',Object.values(tok).every(Boolean));
const mats=(await api('/api/materials','GET',tok.qaoperator)).j;
const m0=mats[0];
const stock0=(await api('/api/materials','GET',tok.qaadmin)).j.find(m=>m.id===m0.id).stock;

// Operator buat -> menunggu L1
let r=await api('/api/sparepart/issue','POST',tok.qaoperator,{material_id:m0.id,qty:2,reason:'Ganti uji L1L2',job_ref:'WO-V120',date:'2026-12-14',time:'10:00',machine:'KOMPRESOR',line:'Utility'});
ck('operator buat PENDING L1',r.status===201&&r.j.status==='PENDING',JSON.stringify(r.j).slice(0,160));
const iss=r.j;
// SPV tidak bisa lompat L1, Admin Sparepart tidak bisa, operator sendiri tidak bisa approve
for(const u of ['qaspv','qasparepart','qaoperator','qamanagement']){
  const x=await api('/api/sparepart/issue/'+iss.id+'/approve','POST',tok[u],{});
  ck('approve L1 oleh '+u+' 403',x.status===403,x.status+' '+JSON.stringify(x.j));
}
// Lonceng L1: shift+admin+pengaju; bukan spv/sparepart/management
for(const [u,want] of [['qashift',true],['qaadmin',true],['qaoperator',true],['qaspv',false],['qasparepart',false],['qamanagement',false]]){
  const n=await api('/api/notifications','GET',tok[u]);
  const ada=(n.j.items||[]).some(i=>i.kind==='persetujuan'&&String(i.ref)===String(iss.id));
  ck('lonceng L1 '+u+'=' + want,ada===want);
}
// L1 setujui
r=await api('/api/sparepart/issue/'+iss.id+'/approve','POST',tok.qashift,{});
ck('L1 setujui -> PENDING_L2 + kode',r.status===200&&r.j.status==='PENDING_L2'&&/^EG001-20261214-\d+-L1-[A-Z0-9]{6}$/.test(r.j.l1_code||''),JSON.stringify([r.j.status,r.j.l1_code,r.j.l1_by_name]));
const l1code=r.j.l1_code;
let st=(await api('/api/materials','GET',tok.qaadmin)).j.find(m=>m.id===m0.id).stock;
ck('stok belum terpotong setelah L1',st===stock0,stock0+'->'+st);
// Verifikasi L1 sah, belum sah penuh
let v=await api('/api/verifikasi/'+l1code);
ck('verifikasi L1 sah belum penuh',v.j.sah===true&&v.j.sah_penuh===false&&v.j.penyetuju==='QA Shift Leader',JSON.stringify(v.j));
// Shift tidak bisa L2
r=await api('/api/sparepart/issue/'+iss.id+'/approve','POST',tok.qashift,{});
ck('approve L2 oleh shift 403',r.status===403,JSON.stringify(r.j));
// Lonceng L2: spv+admin+pengaju; bukan shift
for(const [u,want] of [['qaspv',true],['qaadmin',true],['qaoperator',true],['qashift',false]]){
  const n=await api('/api/notifications','GET',tok[u]);
  const ada=(n.j.items||[]).some(i=>i.kind==='persetujuan'&&String(i.ref)===String(iss.id));
  ck('lonceng L2 '+u+'=' + want,ada===want);
}
// L2 setujui -> stok terpotong, kode beda
r=await api('/api/sparepart/issue/'+iss.id+'/approve','POST',tok.qaspv,{});
ck('L2 setujui -> APPROVED + kode beda',r.status===200&&r.j.status==='APPROVED'&&/^EG001-20261214-\d+-L2-[A-Z0-9]{6}$/.test(r.j.l2_code||'')&&r.j.l2_code!==l1code,JSON.stringify([r.j.status,r.j.l2_code,r.j.stock_after]));
const l2code=r.j.l2_code;
st=(await api('/api/materials','GET',tok.qaadmin)).j.find(m=>m.id===m0.id).stock;
ck('stok terpotong setelah L2',st===stock0-2,stock0+'->'+st);
v=await api('/api/verifikasi/'+l2code);
ck('verifikasi L2 sah penuh',v.j.sah===true&&v.j.sah_penuh===true&&v.j.penyetuju==='QA SPV',JSON.stringify(v.j));
const page=await fetch(BASE+'/verifikasi/'+l2code); const ptxt=await page.text();
ck('halaman verifikasi Sah + kode',page.status===200&&ptxt.includes('Sah')&&ptxt.includes(l2code));
v=await api('/api/verifikasi/EG001-20261214-999-L2-XXXXXX');
ck('kode palsu tidak sah',v.j.sah===false,JSON.stringify(v.j));
// Tolak L1
r=await api('/api/sparepart/issue','POST',tok.qaoperator,{material_id:m0.id,qty:1,reason:'Uji tolak L1',job_ref:'WO-V120',date:'2026-12-14',time:'10:10',machine:'KOMPRESOR',line:'Utility'});
const issR1=r.j;
r=await api('/api/sparepart/issue/'+issR1.id+'/reject','POST',tok.qashift,{});
ck('tolak L1 tercatat tahap 1',r.status===200&&r.j.status==='REJECTED'&&r.j.reject_stage===1,JSON.stringify([r.j.status,r.j.reject_stage]));
// Tolak L2
r=await api('/api/sparepart/issue','POST',tok.qaoperator,{material_id:m0.id,qty:1,reason:'Uji tolak L2',job_ref:'WO-V120',date:'2026-12-14',time:'10:20',machine:'KOMPRESOR',line:'Utility'});
const issR2=r.j;
await api('/api/sparepart/issue/'+issR2.id+'/approve','POST',tok.qashift,{});
r=await api('/api/sparepart/issue/'+issR2.id+'/reject','POST',tok.qaspv,{});
ck('tolak L2 tercatat tahap 2',r.status===200&&r.j.status==='REJECTED'&&r.j.reject_stage===2,JSON.stringify([r.j.status,r.j.reject_stage]));
st=(await api('/api/materials','GET',tok.qaadmin)).j.find(m=>m.id===m0.id).stock;
ck('stok tidak terpotong penolakan',st===stock0-2,String(st));
// SCM ikut L1->L2
r=await api('/api/sparepart/issue','POST',tok.qasparepart,{material_id:m0.id,qty:1,reason:'SCM uji L1L2',job_ref:'WO-SCM',date:'2026-12-14',time:'10:30',machine:'KOMPRESOR',line:'Utility',user_party:'SCM'});
ck('SCM buat menunggu L1',r.status===201&&r.j.status==='PENDING',JSON.stringify(r.j).slice(0,140));
const issScm=r.j;
await api('/api/sparepart/issue/'+issScm.id+'/approve','POST',tok.qashift,{});
r=await api('/api/sparepart/issue/'+issScm.id+'/approve','POST',tok.qaspv,{});
ck('SCM disetujui L1+L2',r.status===200&&r.j.status==='APPROVED'&&!!r.j.l1_code&&!!r.j.l2_code,JSON.stringify([r.j.l1_code,r.j.l2_code]));
// EG-001 export berisi sheet Verifikasi QR + 4 gambar QR (2 transaksi x L1/L2)
const eg=await fetch(BASE+'/api/export/eg001?date=2026-12-14',{headers:{Authorization:'Bearer '+tok.qaadmin}});
const buf=Buffer.from(await eg.arrayBuffer());
fs.writeFileSync('qa/v120/FORM_EG-001_2026-12-14-contoh.xlsx',buf);
ck('export EG-001 200 xlsx',eg.status===200&&buf.length>5000,eg.status+' '+buf.length+'B transaksi='+eg.headers.get('x-form-eg001-transaksi'));
fs.writeFileSync('qa/v120/codes.json',JSON.stringify({l1code,l2code,scm_l1:r.j.l1_code,scm_l2:r.j.l2_code},null,2));
console.log(`\n${pass}/${pass+fail} PASS`);
process.exit(fail?1:0);
