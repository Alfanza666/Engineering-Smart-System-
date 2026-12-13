// Screenshot layar utama ESS staging: 360+540, terang+gelap.
// Pakai: BASE=http://127.0.0.1:3341 PREFIX=sebelum node shots.mjs
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = process.env.BASE || 'http://127.0.0.1:3341';
const PREFIX = process.env.PREFIX || 'sesudah';
const DIR = new URL('./shots/', import.meta.url).pathname;
fs.mkdirSync(DIR, { recursive: true });
const PW = 'StagingEss2026!';
const browser = await chromium.launch({ executablePath: process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell' });
const SCREENS = [
  ['beranda', '1001'], ['peringatan', '1001'],
  ['monitoring-utility', '1001'], ['monitoring-sparepart', '1001'],
  ['utility-input', '1001'], ['poc', '1001'], ['sparepart', '1001'],
  ['sparepart-pakai', '1001'], ['sparepart-riwayat', '1004'],
  ['sparepart-input', '1004'], ['laporan', '1005'],
  ['laporan-utility', '1005'], ['laporan-sparepart', '1005'],
  ['kalibrasi', '1001'],
];
async function loginPage(ctx, user) {
  const page = await ctx.newPage();
  page.on('dialog', d => d.accept());
  await page.goto(BASE, { waitUntil: 'networkidle' });
  await page.fill('#username', user); await page.fill('#pass', PW);
  await page.click('#loginBtn');
  await page.waitForSelector('[data-screen="beranda"].active', { timeout: 15000 });
  await page.waitForTimeout(800);
  return page;
}
for (const width of [360, 540]) {
  for (const theme of ['light', 'dark']) {
    const ctx = await browser.newContext({ viewport: { width, height: 780 }, timezoneId: 'Asia/Makassar', colorScheme: theme });
    await ctx.addInitScript(t => { try { localStorage.setItem('ess-theme', t) } catch (e) {} }, theme);
    let page = await loginPage(ctx, '1001'); let curUser = '1001';
    for (const [route, user] of SCREENS) {
      if (user !== curUser) {
        await page.evaluate(() => { localStorage.removeItem('ess_t'); localStorage.removeItem('ess_me') });
        page = await loginPage(ctx, user); curUser = user;
      }
      const OLD = { 'monitoring-utility': 'monitoring', 'monitoring-sparepart': 'monitoring?tab=sparepart', 'laporan-utility': 'laporan?tab=utility', 'laporan-sparepart': 'laporan?tab=sparepart' };
      await page.evaluate(r => { location.hash = '#' + r }, PREFIX === 'sebelum' ? (OLD[route] || route) : route);
      await page.waitForTimeout(650);
      const active = await page.evaluate(() => { const s = document.querySelector('.screen.active'); return s ? s.getAttribute('data-screen') : '?' });
      await page.screenshot({ path: `${DIR}${PREFIX}-${route}-${width}-${theme}.png`, fullPage: true });
      console.log(PREFIX, route, width, theme, 'active=' + active);
    }
    // login shot
    await page.evaluate(() => { localStorage.removeItem('ess_t'); localStorage.removeItem('ess_me') });
    await page.goto(BASE, { waitUntil: 'networkidle' }); await page.waitForTimeout(600);
    await page.screenshot({ path: `${DIR}${PREFIX}-login-${width}-${theme}.png`, fullPage: true });
    await ctx.close();
  }
}
await browser.close();
console.log('shots done');
