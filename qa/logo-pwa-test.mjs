// ESS logo+tipografi+PWA+splash — uji Playwright staging lokal saja.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const QA = new URL('.', import.meta.url).pathname + 'logo-pwa/';
fs.mkdirSync(QA, { recursive: true });
const BASE = (process.env.ESS_BASE || 'http://127.0.0.1:3327').replace(/\/$/, '');
if (new URL(BASE).hostname === 'ess.alfanza.my.id') { console.error('DITOLAK live'); process.exit(2); }
const results = [], errors = [];
const check = (n, ok, d = '') => { results.push({ name: n, ok: !!ok, detail: String(d).slice(0, 300) }); console.log(ok ? 'PASS' : 'FAIL', n, d ? '— ' + String(d).slice(0, 140) : ''); };
const cred = fs.readFileSync('/tmp/ess-staging-logo/cred.txt', 'utf8');
const adminPw = cred.split('\n').find(l => l.startsWith('password:')).split(':').slice(1).join(':').trim();
const browser = await chromium.launch();
try {
  // Manifest + ikon via API
  const man = await (await fetch(BASE + '/manifest.webmanifest')).json();
  check('manifest valid + standalone + theme #00268C', man.display === 'standalone' && man.theme_color === '#00268C' && man.icons.length >= 3, man.name);
  for (const [p, want] of [['/assets/icons/icon-192.png', 192], ['/assets/icons/icon-512.png', 512], ['/assets/icons/icon-maskable-512.png', 512], ['/assets/icons/apple-touch-icon.png', 180]]) {
    const buf = Buffer.from(await (await fetch(BASE + p)).arrayBuffer());
    const w = buf.readUInt32BE(16), h = buf.readUInt32BE(20);
    check('ikon ' + p + ' ' + want + 'px', w === want && h === want, w + 'x' + h + ' ' + buf.length + 'B');
  }
  const sw = await (await fetch(BASE + '/sw.js')).text();
  check('sw.js API tidak di-cache', sw.includes("/api/") && sw.includes('ess-shell-v1.1.0'));

  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await ctx.newPage();
  page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', e => errors.push(String(e)));
  const t0 = Date.now();
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(700);
  const splashVisible = await page.evaluate(() => { const s = document.getElementById('splash'); return !!s && !s.hidden && !s.classList.contains('gone'); });
  check('splash video tampil saat buka', splashVisible);
  await page.screenshot({ path: QA + 'splash-390.png' });
  await page.waitForFunction(() => !document.getElementById('splash'), null, { timeout: 9000 });
  const splashMs = Date.now() - t0;
  check('splash selesai ~5 dtk video+fade (total ukur dari goto <=6,8)', splashMs >= 4000 && splashMs <= 6800, splashMs + 'ms');
  await page.screenshot({ path: QA + 'login-390.png' });
  const login = await page.evaluate(() => {
    const img = document.querySelector('.login-logo');
    const h2 = document.querySelector('.login-card h2');
    const cs = getComputedStyle(h2), body = getComputedStyle(document.body);
    return { logo: !!img && img.complete && img.naturalWidth > 0, h2font: cs.fontFamily, h2color: cs.color, bodyFont: body.fontFamily, bodySize: body.fontSize, tabular: body.fontVariantNumeric };
  });
  check('logo owner di login termuat', login.logo);
  check('judul Space Grotesk #00268C', /Space Grotesk/.test(login.h2font) && login.h2color === 'rgb(0, 38, 140)', login.h2font + ' ' + login.h2color);
  check('tubuh Inter 14px tabular-nums', /Inter/.test(login.bodyFont) && login.bodySize === '14px' && /tabular/.test(login.tabular), login.bodyFont + ' ' + login.bodySize + ' ' + login.tabular);
  const fonts = await page.evaluate(async () => { await Promise.all([document.fonts.load('14px Inter'),document.fonts.load('700 20px "Space Grotesk"'),document.fonts.load('12px "JetBrains Mono"')]); return { inter: document.fonts.check('14px Inter'), sg: document.fonts.check('700 20px "Space Grotesk"'), mono: document.fonts.check('12px "JetBrains Mono"') }; });
  check('3 font self-hosted termuat', fonts.inter && fonts.sg && fonts.mono, JSON.stringify(fonts));
  // login admin
  await page.fill('#username', 'administrator');
  await page.fill('#pass', adminPw);
  await page.click('#loginBtn');
  await page.waitForFunction(() => document.body.classList.contains('logged'), null, { timeout: 8000 });
  await page.waitForTimeout(900);
  await page.screenshot({ path: QA + 'beranda-390.png' });
  const home = await page.evaluate(() => {
    const img = document.querySelector('.mark-img');
    const small = [...document.querySelectorAll('body *')].filter(el => el.children.length === 0 && el.textContent.trim()).map(el => parseFloat(getComputedStyle(el).fontSize)).filter(x => x > 0);
    return { mark: !!img && img.complete && img.naturalWidth > 0, minFont: Math.min(...small), overflow: document.documentElement.scrollWidth > 391 };
  });
  check('ikon logo di header termuat', home.mark);
  check('tidak ada teks <12px di Beranda', home.minFont >= 12, 'min ' + home.minFont + 'px');
  check('tanpa overflow horizontal 390px', !home.overflow);
  // SW terdaftar + cache tanpa API
  await page.waitForTimeout(1500);
  const swState = await page.evaluate(async () => {
    const reg = await navigator.serviceWorker.getRegistration();
    const keys = await caches.keys();
    let apiCached = 0, total = 0;
    for (const k of keys) { const c = await caches.open(k); const reqs = await c.keys(); total += reqs.length; apiCached += reqs.filter(r => new URL(r.url).pathname.startsWith('/api/')).length; }
    return { registered: !!reg, keys, apiCached, total };
  });
  check('service worker terdaftar', swState.registered, swState.keys.join(','));
  check('cache shell ada, 0 URL /api/', swState.total > 0 && swState.apiCached === 0, 'total ' + swState.total);
  globalThis.__errBefore = errors.length;
  // offline shell
  await ctx.setOffline(true);
  await page.reload({ waitUntil: 'domcontentloaded' }).catch(() => {});
  await page.waitForTimeout(800);
  const offlineText = await page.evaluate(() => document.body.innerText.slice(0, 200));
  check('offline shell tampil (bukan halaman error browser)', /ESS|Masuk|offline/i.test(offlineText), offlineText.replace(/\n/g, ' ').slice(0, 80));
  await page.screenshot({ path: QA + 'offline-390.png' });
  await ctx.setOffline(false);
  await ctx.close();
  // desktop + tap-skip + reduced motion
  const ctx2 = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p2 = await ctx2.newPage();
  await p2.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await p2.waitForTimeout(500);
  await p2.screenshot({ path: QA + 'splash-desktop.png' });
  await p2.click('#splash .skip');
  await p2.waitForFunction(() => !document.getElementById('splash'), null, { timeout: 2000 });
  check('tap Lewati menutup splash', true);
  await p2.fill('#username', 'administrator'); await p2.fill('#pass', adminPw); await p2.click('#loginBtn');
  await p2.waitForFunction(() => document.body.classList.contains('logged'), null, { timeout: 8000 });
  await p2.waitForTimeout(900);
  await p2.screenshot({ path: QA + 'beranda-desktop.png' });
  const side = await p2.evaluate(() => { const img = document.querySelector('.side-logo'); return !!img && img.complete && img.naturalWidth > 0 && img.getBoundingClientRect().width > 80; });
  check('logo horizontal di sidebar desktop', side);
  await ctx2.close();
  const ctx3 = await browser.newContext({ viewport: { width: 390, height: 844 }, reducedMotion: 'reduce' });
  const p3 = await ctx3.newPage();
  await p3.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await p3.waitForTimeout(400);
  const noSplash = await p3.evaluate(() => { const s = document.getElementById('splash'); return !s || getComputedStyle(s).display === 'none'; });
  check('prefers-reduced-motion: splash tidak tampil', noSplash);
  await ctx3.close();
} finally { await browser.close(); }
check('console/page error 0 (di luar fase offline sengaja)', (globalThis.__errBefore ?? errors.length) === 0, errors.slice(0, 3).join(' | '));
const fail = results.filter(r => !r.ok);
fs.writeFileSync(QA + 'test-results.json', JSON.stringify({ total: results.length, pass: results.length - fail.length, fail: fail.length, results, errors }, null, 2));
console.log(`\n${results.length - fail.length}/${results.length} PASS`);
process.exit(fail.length ? 1 : 0);
