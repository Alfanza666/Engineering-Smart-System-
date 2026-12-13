/* ESS service worker v1.5.0 — shell offline, data API tidak pernah di-cache. */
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
