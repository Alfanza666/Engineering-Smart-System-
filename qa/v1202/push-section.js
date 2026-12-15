/* Notifikasi Web Push per perangkat. Pesan pendek: satu kalimat +
   tombol Coba lagi (owner 15 Des 13:16 WITA). */
function pushSupported(){return 'serviceWorker' in navigator&&'PushManager' in window&&'Notification' in window}
function pushIOS(){return /iPad|iPhone|iPod/.test(navigator.userAgent)||
  (navigator.platform==='MacIntel'&&navigator.maxTouchPoints>1)}
function pushStandalone(){return (window.matchMedia&&window.matchMedia('(display-mode: standalone)').matches)||navigator.standalone===true}
function urlB64ToU8(s){
  var pad='='.repeat((4-s.length%4)%4),b64=(s+pad).replace(/-/g,'+').replace(/_/g,'/');
  var raw=atob(b64),out=new Uint8Array(raw.length);
  for(var i=0;i<raw.length;i++)out[i]=raw.charCodeAt(i);
  return out;
}
function pushInApp(){return /WhatsApp|FBAN|FBAV|Instagram|Line\/|MicroMessenger|; wv\)/i.test(navigator.userAgent||'')}
function pushTimeout(promise,ms,msg){
  return Promise.race([promise,new Promise(function(_,rej){
    setTimeout(function(){var e=new Error(msg);e.name='PushTimeout';rej(e)},ms)})]);
}
function pushSleep(ms){return new Promise(function(r){setTimeout(r,ms)})}
var _pushFailed=false,_pushSyncErr='',_pushSyncing=false,_pushEnsure=null;
function pushBlockReason(){
  if(location.protocol!=='https:'&&location.hostname!=='localhost'&&location.hostname!=='127.0.0.1')
    return 'Buka https://ess.alfanza.my.id lalu coba lagi.';
  if(pushInApp())return 'Buka ESS di Chrome, bukan browser dalam aplikasi.';
  if(pushIOS()&&!pushStandalone())return 'iPhone: buka ESS dari ikon Layar Utama.';
  if(!pushSupported())return 'Browser ini tidak mendukung notifikasi.';
  if(Notification.permission==='denied')
    return 'Izin diblokir: gembok di alamat > Izin > Notifikasi > Izinkan.';
  return '';
}
function pushErrText(e){
  var name=(e&&e.name)||'',m=(e&&e.message)||String(e||''),code=name?' ('+name+')':'';
  if(name==='PushTimeout')return m;
  if(name==='NotAllowedError')return 'Izin ditolak: gembok di alamat > Izin > Notifikasi > Izinkan.';
  if(name==='AbortError')return 'Layanan push gagal dihubungi, periksa internet dan Play Services.'+code;
  if(name==='InvalidStateError')return 'Langganan lama bermasalah, ketuk Coba lagi.'+code;
  if(m.indexOf('Failed to fetch')>-1||m.indexOf('NetworkError')>-1)return 'Koneksi ke server ESS gagal.';
  if(m.indexOf('belum siap di server')>-1)return 'Server notifikasi belum siap, coba lagi nanti.';
  return 'Notifikasi belum bisa diaktifkan.'+code;
}
function pushDiag(e){
  try{api('/api/push/diag','POST',{name:(e&&e.name)||'Error',
    message:String((e&&e.message)||e||'').slice(0,300)}).catch(function(){})}catch(_){}
}
async function pushRegistration(){
  if(!('serviceWorker' in navigator))return null;
  var reg=await pushTimeout(
    navigator.serviceWorker.register('/sw.js',{updateViaCache:'none'}),10000,
    'Komponen notifikasi tidak merespons, coba lagi.');
  await pushTimeout(navigator.serviceWorker.ready,10000,
    'Komponen notifikasi belum siap, coba lagi.');
  if(reg.update)reg.update().catch(function(){});
  return reg;
}
async function pushSubscription(){
  if(!('serviceWorker' in navigator))return null;
  var reg=await pushTimeout(navigator.serviceWorker.getRegistration(),5000,
    'Komponen notifikasi tidak merespons, coba lagi.');
  if(!reg||!reg.pushManager)return null;
  return await pushTimeout(reg.pushManager.getSubscription(),5000,
    'Status notifikasi tidak merespons, coba lagi.');
}
function pushKeySame(sub,keyBytes){
  try{
    var cur=sub&&sub.options&&sub.options.applicationServerKey;
    if(!cur)return true; /* browser lama tidak mengekspos: jangan bongkar */
    var a=new Uint8Array(cur);
    if(a.length!==keyBytes.length)return false;
    for(var i=0;i<a.length;i++)if(a[i]!==keyBytes[i])return false;
    return true;
  }catch(_){return true}
}
async function pushSubscribeOnce(reg,keyBytes){
  return await pushTimeout(reg.pushManager.subscribe(
    {userVisibleOnly:true,applicationServerKey:keyBytes}),20000,
    'Pendaftaran notifikasi tidak selesai, coba lagi.');
}
/* Satu jalur subscribe untuk tombol + sinkron otomatis (anti-race):
   langganan lama berkunci beda dibongkar, InvalidStateError dibongkar
   lalu ulang, AbortError diulang terbatas sesudah update SW. */
function ensurePushSubscription(){
  if(_pushEnsure)return _pushEnsure;
  _pushEnsure=(async function(){
    var reg=await pushRegistration();
    if(!reg||!reg.pushManager)throw new Error('Komponen notifikasi belum siap, coba lagi.');
    var key=await pushTimeout(api('/api/push/key'),10000,
      'Server ESS tidak merespons, coba lagi.');
    var keyBytes=urlB64ToU8(key.public_key);
    var sub=await pushTimeout(reg.pushManager.getSubscription(),10000,
      'Status notifikasi tidak merespons, coba lagi.');
    if(sub&&!pushKeySame(sub,keyBytes)){
      await pushTimeout(sub.unsubscribe(),10000,'Langganan lama tidak bisa dibongkar, coba lagi.');
      sub=null;
    }
    var lastErr=null;
    for(var attempt=0;attempt<3&&!sub;attempt++){
      try{sub=await pushSubscribeOnce(reg,keyBytes)}
      catch(e){
        lastErr=e;
        if(e&&e.name==='InvalidStateError'){
          var old=await reg.pushManager.getSubscription().catch(function(){return null});
          if(old)await old.unsubscribe().catch(function(){});
          continue;
        }
        if(e&&e.name==='AbortError'&&attempt<2){
          if(reg.update)await reg.update().catch(function(){});
          await pushSleep(1200*(attempt+1));
          continue;
        }
        throw e;
      }
    }
    if(!sub)throw lastErr||new Error('Pendaftaran notifikasi gagal, coba lagi.');
    await pushTimeout(api('/api/push/subscribe','POST',sub.toJSON()),10000,
      'Server ESS tidak merespons, coba lagi.');
    return sub;
  })();
  _pushEnsure.then(function(){_pushEnsure=null},function(){_pushEnsure=null});
  return _pushEnsure;
}
async function refreshPushUI(){
  var perm=('Notification' in window)?Notification.permission:'unsupported';
  var sub=null,subErr='';
  if(pushSupported()){try{sub=await pushSubscription()}catch(e){subErr=pushErrText(e)}}
  var active=!!(sub&&perm==='granted'),blocked=pushBlockReason(),txt;
  if(active)txt='Aktif di perangkat ini.';
  else if(blocked)txt=blocked;
  else if(subErr)txt=subErr;
  else if(_pushSyncing)txt='Mendaftarkan perangkat…';
  else if(_pushSyncErr)txt=_pushSyncErr;
  else txt='Belum aktif di perangkat ini.';
  ['P','S'].forEach(function(sfx){
    var st=$('pushStatus'+sfx);if(st)st.textContent=txt;
    var en=$('pushEnable'+sfx),re=$('pushRetry'+sfx),
        dis=$('pushDisable'+sfx),te=$('pushTest'+sfx);
    if(en)en.hidden=active||_pushFailed;
    if(re)re.hidden=active||!_pushFailed;
    if(dis)dis.hidden=!sub;
    if(te)te.disabled=!sub;
  });
}
function pushBusy(msgId){
  var sfx=msgId.slice(-1),btn=$('pushEnable'+sfx),re=$('pushRetry'+sfx);
  showMsg(msgId,'Memproses…','warn');
  [btn,re].forEach(function(b){if(b){b.disabled=true;b.textContent='Memproses…'}});
  return function(){
    if(btn){btn.disabled=false;btn.textContent='Aktifkan notifikasi'}
    if(re){re.disabled=false;re.textContent='Coba lagi'}};
}
async function enablePush(msgId){
  var blocked=pushBlockReason();
  if(blocked){_pushFailed=true;showMsg(msgId,blocked,'warn');refreshPushUI();return}
  var done=pushBusy(msgId);
  try{
    var perm=await pushTimeout(Notification.requestPermission(),30000,
      'Izin tidak muncul: gembok di alamat > Izin > Notifikasi > Izinkan.');
    if(perm!=='granted'){
      _pushFailed=true;
      showMsg(msgId,perm==='denied'?pushBlockReason():
        'Izin belum dipilih, ketuk Coba lagi lalu pilih Izinkan.','warn');
      return;
    }
    await ensurePushSubscription();
    _pushFailed=false;_pushSyncErr='';
    showMsg(msgId,'Notifikasi aktif di perangkat ini.','ok');
  }catch(e){_pushFailed=true;pushDiag(e);showMsg(msgId,pushErrText(e),'err')}
  finally{done();refreshPushUI()}
}
async function disablePush(msgId){
  showMsg(msgId,'Memproses…','warn');
  try{
    var sub=await pushSubscription();
    if(sub){
      try{await api('/api/push/unsubscribe','POST',{endpoint:sub.endpoint})}catch(e){}
      await pushTimeout(sub.unsubscribe(),10000,'Penonaktifan tidak merespons, coba lagi.');
    }
    _pushFailed=false;
    showMsg(msgId,'Notifikasi nonaktif di perangkat ini.','ok');
  }catch(e){showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
async function testPush(msgId){
  showMsg(msgId,'Mengirim uji…','warn');
  try{
    var r=await pushTimeout(api('/api/push/test','POST',{}),15000,
      'Server ESS tidak merespons, coba lagi.');
    if(r.sent>0)showMsg(msgId,'Notifikasi uji terkirim.','ok');
    else{_pushFailed=true;showMsg(msgId,'Uji belum terkirim, ketuk Coba lagi.','warn')}
  }catch(e){_pushFailed=true;showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
function bindPushUI(sfx){
  var en=$('pushEnable'+sfx),re=$('pushRetry'+sfx),
      dis=$('pushDisable'+sfx),te=$('pushTest'+sfx);
  if(en&&!en._pushBound){en._pushBound=1;en.addEventListener('click',function(){enablePush('pushMsg'+sfx)})}
  if(re&&!re._pushBound){re._pushBound=1;re.addEventListener('click',function(){enablePush('pushMsg'+sfx)})}
  if(dis&&!dis._pushBound){dis._pushBound=1;dis.addEventListener('click',function(){disablePush('pushMsg'+sfx)})}
  if(te&&!te._pushBound){te._pushBound=1;te.addEventListener('click',function(){testPush('pushMsg'+sfx)})}
}
bindPushUI('S');
/* Izin sudah granted: daftarkan perangkat otomatis saat ESS dibuka.
   Gagal = pesan pendek + tombol Coba lagi, tidak diam. */
async function syncPushSubscription(){
  if(_pushSyncing||!pushSupported()||Notification.permission!=='granted')return;
  _pushSyncing=true;_pushSyncErr='';
  try{await ensurePushSubscription();_pushFailed=false}
  catch(e){_pushFailed=true;_pushSyncErr=pushErrText(e);pushDiag(e)}
  finally{_pushSyncing=false;refreshPushUI()}
}
