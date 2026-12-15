import pathlib, re
p = pathlib.Path('main.go'); s = p.read_text()

# --- helpers + diagnosis teks, sisip sebelum pushRegistration ---
old_reg = """async function pushRegistration(){
  if(!('serviceWorker' in navigator))return null;
  try{return await navigator.serviceWorker.ready}catch(e){return null}
}"""
new_reg = """function pushInApp(){return /WhatsApp|FBAN|FBAV|Instagram|Line\\/|MicroMessenger|; wv\\)/i.test(navigator.userAgent||'')}
function pushTimeout(promise,ms,msg){
  return Promise.race([promise,new Promise(function(_,rej){
    setTimeout(function(){var e=new Error(msg);e.name='PushTimeout';rej(e)},ms)})]);
}
/* Pesan kegagalan spesifik + langkah perbaikan. Tombol tidak boleh diam:
   setiap kondisi (izin ditolak, prompt tidak muncul, SW gagal, subscribe
   gagal, server gagal) harus berakhir dengan teks yang bisa ditindaklanjuti. */
function pushBlockReason(){
  if(location.protocol!=='https:'&&location.hostname!=='localhost'&&location.hostname!=='127.0.0.1')
    return 'Notifikasi hanya bisa dari alamat aman https://ess.alfanza.my.id. Buka alamat itu, lalu aktifkan lagi.';
  if(pushInApp())
    return 'ESS sedang dibuka di browser dalam aplikasi (mis. WhatsApp). Notifikasi tidak bisa diaktifkan dari sini. Ketuk menu titik tiga, pilih Buka di Chrome/Safari, masuk lagi, lalu aktifkan notifikasi.';
  if(pushIOS()&&!pushStandalone())
    return 'Di iPhone/iPad notifikasi hanya bisa dari ikon Layar Utama. Ketuk Bagikan, lalu Tambahkan ke Layar Utama, buka ESS dari ikon itu, baru aktifkan notifikasi.';
  if(!pushSupported())
    return 'Browser ini tidak mendukung notifikasi push. Gunakan Chrome di Android atau Safari terbaru di iPhone (dari ikon Layar Utama), lalu aktifkan lagi.';
  if(Notification.permission==='denied')
    return 'Izin notifikasi ESS sedang diblokir di browser ini, jadi permintaan izin tidak akan muncul. Buka pengaturan situs/browser untuk ess.alfanza.my.id, ubah Notifikasi menjadi Izinkan, muat ulang ESS, lalu ketuk Aktifkan notifikasi lagi.';
  return '';
}
function pushErrText(e){
  var name=(e&&e.name)||'',m=(e&&e.message)||String(e||'');
  if(name==='PushTimeout')return m;
  if(name==='NotAllowedError')
    return 'Izin notifikasi tidak diberikan atau diblokir browser. Buka pengaturan situs ess.alfanza.my.id di browser, ubah Notifikasi menjadi Izinkan, muat ulang, lalu coba lagi.';
  if(name==='AbortError')
    return 'Layanan push browser gagal dihubungi (jaringan atau layanan Google/Apple sedang bermasalah). Periksa koneksi internet, tutup-buka ESS, lalu coba lagi. Di Android pastikan Google Play Services aktif.';
  if(name==='InvalidStateError')
    return 'Langganan notifikasi lama di perangkat ini bermasalah. Ketuk Nonaktifkan bila ada, muat ulang ESS, lalu aktifkan lagi.';
  if(m.indexOf('Failed to fetch')>-1||m.indexOf('NetworkError')>-1)
    return 'Koneksi ke server ESS gagal. Periksa jaringan, lalu ketuk Aktifkan notifikasi lagi.';
  if(m.indexOf('belum siap di server')>-1)
    return 'Server ESS belum siap mengirim notifikasi. Coba lagi nanti, atau laporkan ke Administrator.';
  return 'Notifikasi belum bisa diaktifkan: '+humanErr(e)+' Coba muat ulang ESS lalu aktifkan lagi; bila tetap gagal, laporkan pesan ini ke Administrator.';
}
async function pushRegistration(){
  if(!('serviceWorker' in navigator))return null;
  /* Daftarkan eksplisit: serviceWorker.ready menggantung selamanya bila
     registrasi awal gagal, dan itulah tombol terasa tidak merespons. */
  var reg=await pushTimeout(navigator.serviceWorker.register('/sw.js'),10000,
    'Komponen notifikasi (service worker) tidak merespons. Periksa koneksi, muat ulang ESS, lalu coba lagi.');
  await pushTimeout(navigator.serviceWorker.ready,10000,
    'Komponen notifikasi (service worker) belum aktif. Tutup ESS sepenuhnya, buka lagi, lalu aktifkan notifikasi.');
  return reg;
}"""
assert old_reg in s; s = s.replace(old_reg, new_reg, 1)

# pushSubscription: jangan gantung / jangan telan diam untuk status
old_sub = """async function pushSubscription(){
  var reg=await pushRegistration();if(!reg||!reg.pushManager)return null;
  try{return await reg.pushManager.getSubscription()}catch(e){return null}
}"""
new_sub = """async function pushSubscription(){
  if(!('serviceWorker' in navigator))return null;
  var reg=await pushTimeout(navigator.serviceWorker.getRegistration(),5000,
    'Komponen notifikasi tidak merespons.');
  if(!reg||!reg.pushManager)return null;
  return await pushTimeout(reg.pushManager.getSubscription(),5000,
    'Status langganan notifikasi tidak merespons.');
}"""
assert old_sub in s; s = s.replace(old_sub, new_sub, 1)

# refreshPushUI: status spesifik, tombol TIDAK disembunyikan kecuali sudah aktif
start = s.index("async function refreshPushUI(){")
end = s.index("async function enablePush(msgId){")
new_refresh = """async function refreshPushUI(){
  var perm=('Notification' in window)?Notification.permission:'unsupported';
  var sub=null,subErr='';
  if(pushSupported()){try{sub=await pushSubscription()}catch(e){subErr=pushErrText(e)}}
  var txt,blocked=pushBlockReason();
  if(sub&&perm==='granted'){
    txt='Aktif di perangkat ini untuk akun '+(ME?(ME.name||ME.username):'')+'. Izin: diizinkan.';
  }else if(blocked){
    txt=blocked;
  }else if(subErr){
    txt=subErr;
  }else{
    txt='Belum aktif di perangkat ini. Izin: '+(perm==='granted'?'diizinkan, tinggal ketuk Aktifkan notifikasi':'belum diminta, ketuk Aktifkan notifikasi lalu pilih Izinkan')+'.';
  }
  ['P','S'].forEach(function(sfx){
    var st=$('pushStatus'+sfx);if(st)st.textContent=txt;
    var en=$('pushEnable'+sfx),dis=$('pushDisable'+sfx),te=$('pushTest'+sfx);
    /* Tombol selalu terlihat selama belum aktif: kliknya menjelaskan
       penghalangnya, bukan hilang/diam. */
    if(en)en.hidden=!!(sub&&perm==='granted');
    if(dis)dis.hidden=!sub;
    if(te)te.disabled=!sub;
  });
}
"""
s = s[:start] + new_refresh + s[end:]

# enable/disable/test: busy state + timeout + pesan spesifik tiap tahap
start = s.index("async function enablePush(msgId){")
end = s.index("function bindPushUI(sfx){")
new_actions = """function pushBusy(msgId,label){
  var sfx=msgId.slice(-1),btn=$('pushEnable'+sfx);
  showMsg(msgId,label,'warn');
  if(btn){btn.disabled=true;btn.textContent='Memproses…'}
  return function(){if(btn){btn.disabled=false;btn.textContent='Aktifkan notifikasi'}};
}
async function enablePush(msgId){
  var blocked=pushBlockReason();
  if(blocked){showMsg(msgId,blocked,'warn');refreshPushUI();return}
  var done=pushBusy(msgId,'Meminta izin notifikasi… bila muncul pertanyaan browser, pilih Izinkan.');
  try{
    var perm=await pushTimeout(Notification.requestPermission(),30000,
      'Pertanyaan izin notifikasi tidak muncul dari browser. Biasanya izin situs sedang diblokir: buka pengaturan situs ess.alfanza.my.id, ubah Notifikasi menjadi Izinkan, muat ulang ESS, lalu coba lagi.');
    if(perm==='denied'){showMsg(msgId,pushBlockReason()||'Izin notifikasi ditolak.','warn');return}
    if(perm!=='granted'){
      showMsg(msgId,'Pertanyaan izin ditutup tanpa pilihan, jadi notifikasi belum aktif. Ketuk Aktifkan notifikasi lagi lalu pilih Izinkan. Bila pertanyaan tidak muncul, buka pengaturan situs ess.alfanza.my.id dan ubah Notifikasi menjadi Izinkan.','warn');
      return;
    }
    showMsg(msgId,'Izin diberikan. Mendaftarkan perangkat ini…','warn');
    var reg=await pushRegistration();
    if(!reg||!reg.pushManager)throw new Error('Komponen notifikasi belum siap. Muat ulang ESS lalu coba lagi.');
    var key=await pushTimeout(api('/api/push/key'),10000,
      'Server ESS tidak merespons saat menyiapkan notifikasi. Periksa koneksi, lalu coba lagi.');
    var sub=await pushTimeout(reg.pushManager.getSubscription(),10000,
      'Status langganan notifikasi tidak merespons. Muat ulang ESS, lalu coba lagi.');
    if(!sub){
      sub=await pushTimeout(reg.pushManager.subscribe({userVisibleOnly:true,
        applicationServerKey:urlB64ToU8(key.public_key)}),20000,
        'Pendaftaran notifikasi ke layanan browser tidak selesai. Periksa koneksi internet, lalu coba lagi. Di Android pastikan Google Play Services aktif.');
    }
    await pushTimeout(api('/api/push/subscribe','POST',sub.toJSON()),10000,
      'Perangkat terdaftar di browser tetapi server ESS tidak merespons. Ketuk Aktifkan notifikasi lagi untuk menyelesaikan.');
    showMsg(msgId,'Notifikasi aktif di perangkat ini. Ketuk Uji notifikasi untuk memastikan.','ok');
  }catch(e){showMsg(msgId,pushErrText(e),'err')}
  finally{done();refreshPushUI()}
}
async function disablePush(msgId){
  showMsg(msgId,'Menonaktifkan notifikasi di perangkat ini…','warn');
  try{
    var sub=await pushSubscription();
    if(sub){
      try{await api('/api/push/unsubscribe','POST',{endpoint:sub.endpoint})}catch(e){}
      await pushTimeout(sub.unsubscribe(),10000,'Penonaktifan tidak merespons. Muat ulang ESS, lalu coba lagi.');
    }
    showMsg(msgId,'Notifikasi nonaktif di perangkat ini. Akun lain/perangkat lain tidak berubah.','ok');
  }catch(e){showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
async function testPush(msgId){
  showMsg(msgId,'Mengirim notifikasi uji…','warn');
  try{
    var r=await pushTimeout(api('/api/push/test','POST',{}),15000,
      'Server ESS tidak merespons saat mengirim notifikasi uji. Periksa koneksi, lalu coba lagi.');
    if(r.sent>0)showMsg(msgId,'Notifikasi uji terkirim ke '+r.sent+' perangkat akun ini. Bila tidak muncul, periksa izin notifikasi aplikasi browser di pengaturan HP.','ok');
    else showMsg(msgId,'Notifikasi uji belum terkirim ('+r.failed+' gagal, '+r.pruned+' perangkat kedaluwarsa dibersihkan). Ketuk Aktifkan notifikasi lagi.','warn');
  }catch(e){showMsg(msgId,pushErrText(e),'err')}
  refreshPushUI();
}
"""
s = s[:start] + new_actions + s[end:]

# versi v1.20.1
for a,b in [('<footer>ESS v1.20.0','<footer>ESS v1.20.1'),
            ('"ess-shell-v1.20.0"','"ess-shell-v1.20.1"'),
            ('"version": "v1.20.0"','"version": "v1.20.1"'),
            ('ESS Go v1.20.0 listening','ESS Go v1.20.1 listening')]:
    assert a in s, a; s = s.replace(a,b,1)
p.write_text(s); print('patched')
