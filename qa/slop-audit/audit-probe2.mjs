// Probe 2: ukuran elemen kunci, dead tap, overlay persisten, desktop melar, nama panjang, dark, 360px.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const OUT = new URL('.', import.meta.url).pathname + 'before-qa/';
const BASE = 'http://127.0.0.1:3332', PASS = 'UjiFeedback123!Baru9';
const R = {};
const browser = await chromium.launch();
async function login(ctx, nik, pass = PASS) {
  const page = await ctx.newPage();
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' }); await page.waitForTimeout(500);
  const skip = page.locator('#splash .skip'); if (await skip.count()) await skip.click().catch(() => {});
  await page.waitForFunction(() => !document.getElementById('splash'), null, { timeout: 8000 }).catch(() => {});
  await page.fill('#username', nik); await page.fill('#pass', pass); await page.click('#loginBtn');
  await page.waitForFunction(() => document.body.classList.contains('logged'), null, { timeout: 8000 });
  await page.waitForTimeout(1000); return page;
}
const rects = (page, sels) => page.evaluate((sels) => {
  const out = {};
  for (const [k, sel] of Object.entries(sels)) {
    out[k] = [...document.querySelectorAll(sel)].filter(e => e.getBoundingClientRect().width > 0).slice(0, 8).map(e => {
      const r = e.getBoundingClientRect(), s = getComputedStyle(e);
      return { t: (e.innerText || e.getAttribute('aria-label') || '').trim().replace(/\s+/g, ' ').slice(0, 45),
        x: Math.round(r.x), y: Math.round(r.y), w: Math.round(r.width), h: Math.round(r.height),
        radius: s.borderTopLeftRadius, pad: s.padding, font: s.fontSize, bg: s.backgroundColor, shadow: s.boxShadow.slice(0, 70) };
    });
  }
  out._doc = { scrollH: document.documentElement.scrollHeight, innerW: innerWidth, innerH: innerHeight };
  // elemen tertinggi di halaman (pemburu layout melar)
  out._tallest = [...document.querySelectorAll('body *')].map(e => ({ e, r: e.getBoundingClientRect() }))
    .filter(x => x.r.height > 600 && x.r.width > 30)
    .sort((a, b) => b.r.height - a.r.height).slice(0, 10)
    .map(x => ({ tag: x.e.tagName, cls: x.e.className.toString().slice(0, 50), t: (x.e.innerText || '').trim().replace(/\s+/g, ' ').slice(0, 45), w: Math.round(x.r.width), h: Math.round(x.r.height) }));
  return out;
}, sels);

// mobile operator: ukuran + dead tap
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900001');
  R.beranda390 = await rects(page, { header: 'header, .topbar', kpiTile: '.kpi, .tile, [class*=kpi]', card: '.card', bottomNav: '#bottomNav, .bottomnav, nav', centerBtn: '#quickBtn', greet: '#greetTitle', donut: 'svg', pill: '.pill, .badge, [class*=pill]' });
  const before = await page.evaluate(() => location.hash + '|' + document.body.innerText.length);
  for (const [name, sel] of [['search', 'button[aria-label*=Pencarian i], .iconbtn'], ['bell', 'button[aria-label*=notif i]'], ['kpiTile', '.kpi, .tile']]) {
    const loc = page.locator(sel).first();
    if (await loc.count()) {
      await loc.click().catch(() => {}); await page.waitForTimeout(700);
      R['tap-' + name] = await page.evaluate(() => ({ hash: location.hash, sheet: !!document.querySelector('.sheet'), dialog: document.body.innerText.split('\n').filter(Boolean).slice(0, 6) }));
      await page.screenshot({ path: OUT + 'tap-' + name + '-390.png' });
      await page.keyboard.press('Escape'); await page.waitForTimeout(300);
      const close = page.locator('#sheetClose'); if (await close.count()) await close.click().catch(() => {});
      await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(400);
    }
  }
  // profil overlay persisten lintas layar?
  await page.click('#profileBtn'); await page.waitForTimeout(500);
  R.profileOpen = await page.evaluate(() => document.body.innerText.includes('Ubah kata sandi'));
  await page.evaluate(() => { location.hash = '#utility'; }); await page.waitForTimeout(700);
  R.profileAfterNavUtility = await page.evaluate(() => {
    const els = [...document.querySelectorAll('body *')].filter(e => e.children.length === 0 && e.textContent.trim() === 'Ubah kata sandi');
    return els.map(e => { const r = e.getBoundingClientRect(); return { visible: r.width > 0 && getComputedStyle(e).visibility !== 'hidden', y: Math.round(r.y) }; });
  });
  await page.screenshot({ path: OUT + 'profil-persisten-utility-390.png' });
  // klik di luar profil menutup?
  await page.mouse.click(30, 200); await page.waitForTimeout(500);
  R.profileAfterOutsideClick = await page.evaluate(() => [...document.querySelectorAll('body *')].some(e => e.children.length === 0 && e.textContent.trim() === 'Ubah kata sandi' && e.getBoundingClientRect().width > 0));
  await ctx.close();
}
// login ukuran
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 });
  const page = await ctx.newPage();
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' }); await page.waitForTimeout(400);
  R.splash390 = await rects(page, { video: '#splash video', splash: '#splash', skip: '#splash .skip' });
  const skip = page.locator('#splash .skip'); if (await skip.count()) await skip.click();
  await page.waitForTimeout(700);
  R.login390 = await rects(page, { logo: '.login-logo', card: '.login-card', input: '.login-card input', btn: '#loginBtn', eye: '.login-card button:not(#loginBtn)' });
  // tab focus outline
  await page.keyboard.press('Tab'); await page.waitForTimeout(200);
  R.focus1 = await page.evaluate(() => { const e = document.activeElement, s = getComputedStyle(e);
    return { tag: e.tagName, id: e.id, outline: s.outline, boxShadow: s.boxShadow.slice(0, 80) }; });
  await page.screenshot({ path: OUT + 'login-focus-390.png' });
  await ctx.close();
}
// desktop melar: pengguna, audit, utility, sparepart + lebar konten beranda
for (const [role, nik, screens] of [['administrator', '900006', ['pengguna', 'audit', 'beranda']], ['operator', '900001', ['utility', 'sparepart', 'beranda']]]) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, nik);
  for (const s of screens) {
    await page.evaluate(n => { location.hash = '#' + n; }, s); await page.waitForTimeout(800);
    R[`desktop-${role}-${s}`] = await rects(page, { sidebar: 'aside, .sidebar, .side', main: 'main, .main, .content, .screen.active', card: '.screen.active .card', inputCepat: '#sideQuick' });
  }
  await ctx.close();
}
// nama panjang (akun uji baru di staging salinan)
{
  const cred = fs.readFileSync('/tmp/ess-slop-audit/cred.txt', 'utf8');
  const adminPw = cred.split('\n').find(l => l.startsWith('password:')).split(':').slice(1).join(':').trim();
  const loginRes = await (await fetch(BASE + '/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: 'administrator', password: adminPw }) })).json();
  const mk = await fetch(BASE + '/api/users', { method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + loginRes.token },
    body: JSON.stringify({ username: '900099', name: 'Muhammad Rizky Ramadhan Pratama Wijaya Kusuma', role: 'operator', password: PASS }) });
  R.longNameCreate = mk.status;
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await ctx.newPage();
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' }); await page.waitForTimeout(400);
  const skip = page.locator('#splash .skip'); if (await skip.count()) await skip.click().catch(() => {});
  await page.waitForTimeout(600);
  await page.fill('#username', '900099'); await page.fill('#pass', PASS); await page.click('#loginBtn');
  await page.waitForTimeout(1200);
  R.longNameFirstLoginText = await page.evaluate(() => document.body.innerText.split('\n').filter(Boolean).slice(0, 15));
  await page.screenshot({ path: OUT + 'nama-panjang-login-pertama-390.png' });
  // bila wajib ganti sandi, selesaikan
  const inputs = page.locator('input[type=password]');
  if (await inputs.count() >= 2 && !(await page.evaluate(() => document.body.classList.contains('logged')))) {
    await inputs.nth(0).fill(PASS); await inputs.nth(1).fill(PASS + 'X9');
    const btn = page.locator('button').filter({ hasText: /simpan|ganti|ubah/i }).first();
    if (await btn.count()) await btn.click(); await page.waitForTimeout(1000);
  }
  await page.waitForTimeout(800);
  await page.screenshot({ path: OUT + 'beranda-nama-panjang-390.png' });
  R.longName = await rects(page, { greet: '#greetTitle', header: 'header, .topbar' });
  await ctx.close();
}
// 360px + dark mode
{
  const ctx = await browser.newContext({ viewport: { width: 360, height: 740 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900001');
  await page.screenshot({ path: OUT + 'beranda-operator-360.png' });
  R.beranda360 = await page.evaluate(() => ({ overflowX: document.documentElement.scrollWidth - innerWidth, scrollH: document.documentElement.scrollHeight }));
  await ctx.close();
  const ctx2 = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, colorScheme: 'dark', timezoneId: 'Asia/Makassar' });
  const p2 = await login(ctx2, '900001');
  await p2.screenshot({ path: OUT + 'beranda-operator-dark-390.png' });
  R.dark = await p2.evaluate(() => ({ bodyBg: getComputedStyle(document.body).backgroundColor }));
  await ctx2.close();
}
await browser.close();
fs.writeFileSync(OUT + '../metrics2.json', JSON.stringify(R, null, 2));
console.log(JSON.stringify(R, null, 1).slice(0, 9000));
