import http from 'http'; import crypto from 'crypto';
const BASE='http://127.0.0.1:18120', PASS='QaStaging111x';
let pass=0,fail=0; const ck=(n,c,x='')=>{c?pass++:fail++;console.log((c?'PASS ':'FAIL ')+n,x)};
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function api(p,m='GET',t='',b){const r=await fetch(BASE+p,{method:m,headers:{'Content-Type':'application/json',...(t?{Authorization:'Bearer '+t}:{})},body:b!==undefined?JSON.stringify(b):undefined});const txt=await r.text();let j=null;try{j=JSON.parse(txt)}catch(e){}return{status:r.status,j,txt}}
const login=async u=>(await api('/api/login','POST','',{username:u,password:PASS})).j?.token;
const b64u=b=>Buffer.from(b).toString('base64url');
const ua={},received=[];
function makeUA(name){const e=crypto.createECDH('prime256v1');e.generateKeys();const auth=crypto.randomBytes(16);ua[name]={e,auth};
 return{endpoint:`http://127.0.0.1:18199/push/${name}`,keys:{p256dh:b64u(e.getPublicKey()),auth:b64u(auth)}}}
function decrypt(name,body){const{e,auth}=ua[name];const salt=body.subarray(0,16),asPub=body.subarray(21,86),ct=body.subarray(86);
 const shared=e.computeSecret(asPub);const prkKey=crypto.createHmac('sha256',auth).update(shared).digest();
 const expand=(prk,info,len)=>{let out=Buffer.alloc(0),t=Buffer.alloc(0);for(let i=1;out.length<len;i++){t=crypto.createHmac('sha256',prk).update(Buffer.concat([t,info,Buffer.from([i])])).digest();out=Buffer.concat([out,t])}return out.subarray(0,len)};
 const ikm=expand(prkKey,Buffer.concat([Buffer.from('WebPush: info\0'),e.getPublicKey(),asPub]),32);
 const prk=crypto.createHmac('sha256',salt).update(ikm).digest();
 const cek=expand(prk,Buffer.from('Content-Encoding: aes128gcm\0'),16),nonce=expand(prk,Buffer.from('Content-Encoding: nonce\0'),12);
 const d=crypto.createDecipheriv('aes-128-gcm',cek,nonce);d.setAuthTag(ct.subarray(ct.length-16));
 const plain=Buffer.concat([d.update(ct.subarray(0,ct.length-16)),d.final()]);
 return JSON.parse(plain.subarray(0,plain.length-1).toString())}
const mock=http.createServer((req,res)=>{const ch=[];req.on('data',c=>ch.push(c));req.on('end',()=>{const name=req.url.split('/').pop();
 let payload=null;try{payload=decrypt(name,Buffer.concat(ch))}catch(e){}
 received.push({name,payload});res.writeHead(201);res.end()})});
await new Promise(r=>mock.listen(18199,'127.0.0.1',r));
const tok={};for(const u of['qaoperator','qashift','qaspv','qasparepart','qaadmin'])tok[u]=await login(u);
for(const u of Object.keys(tok)){const r=await api('/api/push/subscribe','POST',tok[u],makeUA(u));ck('subscribe '+u,r.status===200)}
const m0=(await api('/api/materials','GET',tok.qaoperator)).j[0];
received.length=0;
let r=await api('/api/sparepart/issue','POST',tok.qaoperator,{material_id:m0.id,qty:1,reason:'Uji push L1L2',job_ref:'WO-PUSH',date:'2026-12-14',time:'11:00',machine:'KOMPRESOR',line:'Utility'});
const id=r.j.id; await sleep(900);
ck('push buat -> shift+admin saja',JSON.stringify(received.map(x=>x.name).sort())===JSON.stringify(['qaadmin','qashift']),received.map(x=>x.name+':'+x.payload?.title).join(' | '));
received.length=0;
await api('/api/sparepart/issue/'+id+'/approve','POST',tok.qashift,{}); await sleep(900);
ck('push L1 -> spv+admin+operator',JSON.stringify(received.map(x=>x.name).sort())===JSON.stringify(['qaadmin','qaoperator','qaspv']),received.map(x=>x.name+':'+x.payload?.title).join(' | '));
received.length=0;
await api('/api/sparepart/issue/'+id+'/approve','POST',tok.qaspv,{}); await sleep(900);
ck('push L2 -> operator saja',JSON.stringify(received.map(x=>x.name))===JSON.stringify(['qaoperator']),received.map(x=>x.name+':'+x.payload?.title).join(' | '));
console.log(`\n${pass}/${pass+fail} PASS`); mock.close(); process.exit(fail?1:0);
