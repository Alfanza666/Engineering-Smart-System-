/* ESS service worker v1.17.0 — shell offline, data API tidak pernah di-cache. */
var CACHE = 'ess-shell-v1.5.0';
var SHELL = [
  '/',
  '/manifest.webmanifest',
  '/assets/icons/icon-192.png',
  '/assets/icons/icon-512.png',
  '/assets/icons/icon-maskable-512.png',
  '/assets/icons/apple-touch-icon.png',
  '/assets/icons/logo-horizontal.png',
  '/assets/icons/logo-login.png',
  '/assets/fonts/inter-latin-var.woff2',
  '/assets/fonts/space-grotesk-latin-var.woff2',
  '/assets/fonts/jetbrains-mono-latin-var.woff2'
];
self.addEventListener('install', function (e) {
  e.waitUntil(caches.open(CACHE).then(function (c) { return c.addAll(SHELL); }).then(function () { return self.skipWaiting(); }));
});
self.addEventListener('activate', function (e) {
  e.waitUntil(caches.keys().then(function (keys) {
    return Promise.all(keys.filter(function (k) { return k !== CACHE; }).map(function (k) { return caches.delete(k); }));
  }).then(function () { return self.clients.claim(); }));
});
self.addEventListener('fetch', function (e) {
  var url = new URL(e.request.url);
  if (url.origin !== self.location.origin) return;
  /* API: network-only. Data operasional tidak boleh basi. */
  if (url.pathname.indexOf('/api/') === 0) return;
  if (e.request.method !== 'GET') return;
  /* Navigasi: network-first agar operator tidak nyangkut versi lama,
     fallback shell cache saat offline. */
  if (e.request.mode === 'navigate') {
    e.respondWith(fetch(e.request).then(function (res) {
      var copy = res.clone();
      caches.open(CACHE).then(function (c) { c.put('/', copy); });
      return res;
    }).catch(function () {
      return caches.match('/').then(function (hit) {
        return hit || new Response('<!doctype html><html lang="id"><meta charset="utf-8"><title>ESS — Offline</title><body style="font-family:sans-serif;padding:24px;color:#00268C"><h1>ESS sedang offline</h1><p>Koneksi ke server tidak tersedia. Data terakhir tidak ditampilkan agar tidak menyesatkan. Periksa jaringan lalu muat ulang.</p></body></html>', { status: 503, headers: { 'Content-Type': 'text/html; charset=utf-8' } });
      });
    }));
    return;
  }
  /* Aset statis: cache-first, isi cache saat pertama diambil (termasuk splash). */
  e.respondWith(caches.match(e.request).then(function (hit) {
    return hit || fetch(e.request).then(function (res) {
      if (res.ok) { var copy = res.clone(); caches.open(CACHE).then(function (c) { c.put(e.request, copy); }); }
      return res;
    });
  }));
});

/* Web Push v1.17.0: selalu tampilkan notifikasi (syarat userVisibleOnly),
   klik membuka deep-link ESS yang sudah terbuka atau jendela baru. */
self.addEventListener('push', function (e) {
  var data = {};
  try { data = e.data ? e.data.json() : {}; } catch (err) {
    data = { title: 'ESS Plant Banjarmasin', body: e.data ? e.data.text() : '' };
  }
  var title = data.title || 'ESS Plant Banjarmasin';
  var options = {
    body: data.body || '',
    icon: '/assets/icons/icon-192.png',
    badge: '/assets/icons/icon-192.png',
    tag: data.tag || 'ess-notifikasi',
    renotify: true,
    data: { url: data.url || '/#beranda' }
  };
  e.waitUntil(self.registration.showNotification(title, options));
});
self.addEventListener('notificationclick', function (e) {
  e.notification.close();
  var target = (e.notification.data && e.notification.data.url) || '/#beranda';
  var targetUrl = new URL(target, self.location.origin).href;
  e.waitUntil(clients.matchAll({ type: 'window', includeUncontrolled: true }).then(function (list) {
    for (var i = 0; i < list.length; i++) {
      var client = list[i];
      if (new URL(client.url).origin === self.location.origin && 'focus' in client) {
        if ('navigate' in client) client.navigate(targetUrl);
        return client.focus();
      }
    }
    if (clients.openWindow) return clients.openWindow(targetUrl);
  }));
});
/* Langganan berganti oleh browser: daftar ulang dengan kunci yang sama.
   Pengikatan ke akun terjadi saat ESS dibuka (sync di halaman); di sini
   cukup pastikan langganan perangkat tidak hilang. */
self.addEventListener('pushsubscriptionchange', function (e) {
  e.waitUntil(
    fetch('/api/push/key').then(function (r) { return r.json(); }).then(function (j) {
      var pad = '='.repeat((4 - j.public_key.length % 4) % 4);
      var b64 = (j.public_key + pad).replace(/-/g, '+').replace(/_/g, '/');
      var raw = atob(b64), key = new Uint8Array(raw.length);
      for (var i = 0; i < raw.length; i++) key[i] = raw.charCodeAt(i);
      return self.registration.pushManager.subscribe({
        userVisibleOnly: true, applicationServerKey: key
      });
    }).catch(function () { /* dibuka lagi, halaman akan sinkron ulang */ })
  );
});
