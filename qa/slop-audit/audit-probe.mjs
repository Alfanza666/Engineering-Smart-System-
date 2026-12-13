// Audit AI slop ESS v1.1.0 — Hana/QA Reality Checker. Staging lokal saja, read-mostly.
// Jalankan: node qa/slop-audit/audit-probe.mjs   (server di 127.0.0.1:3332)
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const OUT = new URL('.', import.meta.url).pathname + 'before-qa/';
fs.mkdirSync(OUT, { recursive: true });
const BASE = 'http://127.0.0.1:3332';
const PASS = 'UjiFeedback123!Baru9';
const ROLES = [['operator','900001'],['spv','900002'],['shift-leader','900003'],['admin-sparepart','900004'],['management','900005'],['administrator','900006']];
const metrics = { base: BASE, screens: {}, interactions: {}, staticCss: {} };

// --- analisis CSS statis dari HTML yang disajikan ---
{
  const html = await (await fetch(BASE + '/')).text();
  const css = (html.match(/<style[^>]*>([\s\S]*?)<\/style>/g) || []).join('\n');
  const count = (re) => { const m = {}; for (const x of css.matchAll(re)) m[x[1] || x[0]] = (m[x[1] || x[0]] || 0) + 1; return Object.entries(m).sort((a,b)=>b[1]-a[1]); };
  metrics.staticCss = {
    htmlBytes: html.length, cssBytes: css.length,
    hexColors: count(/#[0-9a-fA-F]{3,8}\b/g),
    fontSizes: count(/font-size:\s*([^;}\s]+)/g),
    radii: count(/border-radius:\s*([^;}]+)/g),
    shadows: count(/box-shadow:\s*([^;}]+)/g),
    fontFamilies: count(/font-family:\s*([^;}]+)/g),
    transitions: count(/transition:\s*([^;}]+)/g),
    gradients: (css.match(/gradient\(/g) || []).length,
    keyframes: [...css.matchAll(/@keyframes\s+([\w-]+)/g)].map(m => m[1]),
    animations: count(/animation:\s*([^;}]+)/g),
    important: (css.match(/!important/g) || []).length,
    focusVisible: (css.match(/:focus-visible/g) || []).length,
    focusAny: (css.match(/:focus\b/g) || []).length,
    overflowX: count(/overflow-x:\s*([^;}]+)/g),
    vw100: (css.match(/100vw/g) || []).length,
    uppercase: (css.match(/text-transform:\s*uppercase/g) || []).length,
    letterSpacing: count(/letter-spacing:\s*([^;}]+)/g),
    inlineStyleInHtml: (html.match(/style="/g) || []).length,
    rootTokens: (css.match(/--[\w-]+\s*:/g) || []).length,
    varUses: (css.match(/var\(--/g) || []).length,
    literalPxSpacing: count(/(?:margin|padding|gap)(?:-[a-z]+)?:\s*([^;}]+)/g).slice(0, 40),
  };
  fs.writeFileSync(OUT + '../served.html', html);
}

// --- probe terukur per layar (jalan di browser) ---
const PROBE = () => {
  const vis = el => { const r = el.getBoundingClientRect(), s = getComputedStyle(el);
    return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none' && +s.opacity > 0; };
  const label = el => (el.innerText || el.value || el.getAttribute('aria-label') || el.tagName).trim().replace(/\s+/g,' ').slice(0,60);
  const all = [...document.querySelectorAll('body *')].filter(vis);
  const leaves = all.filter(el => el.children.length === 0 && el.textContent.trim());
  const fsizes = {}; leaves.forEach(el => { const f = getComputedStyle(el).fontSize; fsizes[f] = (fsizes[f]||0)+1; });
  const small = leaves.filter(el => parseFloat(getComputedStyle(el).fontSize) < 14)
    .map(el => ({ t: label(el), px: getComputedStyle(el).fontSize, ff: getComputedStyle(el).fontFamily.split(',')[0], ls: getComputedStyle(el).letterSpacing, tt: getComputedStyle(el).textTransform, color: getComputedStyle(el).color }));
  const heads = all.filter(el => /^H[123]$/.test(el.tagName)).map(el => ({ t: label(el), tag: el.tagName, px: getComputedStyle(el).fontSize, ff: getComputedStyle(el).fontFamily.split(',')[0], color: getComputedStyle(el).color, w: Math.round(el.getBoundingClientRect().width), h: Math.round(el.getBoundingClientRect().height) }));
  const targets = all.filter(el => el.matches('button,a,input,select,textarea,[role=button]'))
    .map(el => { const r = el.getBoundingClientRect(); return { t: label(el), tag: el.tagName, cls: el.className.toString().slice(0,40), w: Math.round(r.width), h: Math.round(r.height) }; });
  const tinyTargets = targets.filter(t => t.h < 44 || t.w < 44);
  const truncated = all.filter(el => (el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 2)
      && ['hidden','ellipsis'].includes(getComputedStyle(el).overflowX) || getComputedStyle(el).textOverflow === 'ellipsis' && el.scrollWidth > el.clientWidth + 1)
    .map(el => ({ t: label(el), sw: el.scrollWidth, cw: el.clientWidth, sh: el.scrollHeight, ch: el.clientHeight, cls: el.className.toString().slice(0,40) })).slice(0, 30);
  const colors = {}, bgs = {}, radii = {}, shadows = {}, gaps = {}, iconSizes = {}, strokes = {};
  let pills = 0, gradients = 0, mono = [], eyebrows = [], inlineStyled = 0;
  for (const el of all) {
    const s = getComputedStyle(el), r = el.getBoundingClientRect();
    if (el.children.length === 0 && el.textContent.trim()) colors[s.color] = (colors[s.color]||0)+1;
    if (s.backgroundColor !== 'rgba(0, 0, 0, 0)') bgs[s.backgroundColor] = (bgs[s.backgroundColor]||0)+1;
    if (s.backgroundImage.includes('gradient')) gradients++;
    const rad = s.borderTopLeftRadius; if (rad !== '0px') radii[rad] = (radii[rad]||0)+1;
    if (parseFloat(rad) >= 999 || (parseFloat(rad) >= r.height/2 && r.height > 0 && r.height <= 60 && el.children.length <= 2 && el.textContent.trim())) pills++;
    if (s.boxShadow !== 'none') shadows[s.boxShadow] = (shadows[s.boxShadow]||0)+1;
    if (s.display.includes('flex') || s.display.includes('grid')) { const g = s.rowGap + '/' + s.columnGap; if (g !== 'normal/normal') gaps[g] = (gaps[g]||0)+1; }
    if (el.tagName === 'svg') { const k = Math.round(r.width) + 'x' + Math.round(r.height); iconSizes[k] = (iconSizes[k]||0)+1;
      const sw = el.getAttribute('stroke-width'); if (sw) strokes[sw] = (strokes[sw]||0)+1; }
    if (el.getAttribute && el.getAttribute('style')) inlineStyled++;
    if (el.children.length === 0 && el.textContent.trim()) {
      if (/Mono|mono/.test(s.fontFamily)) mono.push({ t: label(el), px: s.fontSize });
      if (s.textTransform === 'uppercase' && parseFloat(s.letterSpacing) > 0.3) eyebrows.push({ t: label(el), px: s.fontSize, ls: s.letterSpacing });
    }
  }
  // kontras leaf text vs bg efektif
  const parseRgb = c => { const m = c.match(/[\d.]+/g); return m ? m.slice(0,3).map(Number) : null; };
  const lum = rgb => { const f = v => { v /= 255; return v <= 0.03928 ? v/12.92 : Math.pow((v+0.055)/1.055, 2.4); };
    return 0.2126*f(rgb[0]) + 0.7152*f(rgb[1]) + 0.0722*f(rgb[2]); };
  const lowContrast = [];
  for (const el of leaves) {
    let bg = null, n = el;
    while (n && n !== document.body) { const b = getComputedStyle(n).backgroundColor;
      if (b !== 'rgba(0, 0, 0, 0)' && !b.endsWith(', 0)')) { bg = b; break; } n = n.parentElement; }
    if (!bg) bg = 'rgb(255, 255, 255)';
    const fg = parseRgb(getComputedStyle(el).color), bgc = parseRgb(bg); if (!fg || !bgc) continue;
    const ratio = (Math.max(lum(fg), lum(bgc)) + 0.05) / (Math.min(lum(fg), lum(bgc)) + 0.05);
    const px = parseFloat(getComputedStyle(el).fontSize);
    if (ratio < 4.5) lowContrast.push({ t: label(el), ratio: +ratio.toFixed(2), px, fg: getComputedStyle(el).color, bg });
  }
  const cards = all.filter(el => el.classList && el.classList.contains('card'));
  const nestedCards = cards.filter(el => el.parentElement && el.parentElement.closest('.card')).map(el => label(el));
  const texts = document.body.innerText.split('\n').map(s => s.trim()).filter(Boolean);
  const paren = texts.filter(t => /\([^)]{2,}\)/.test(t)).slice(0, 25);
  const english = texts.filter(t => /\b(Overview|Management|Dashboard|All modules|Close|More|Reports|Users|Settings|Notifications|Preventive|Corrective|Work orders|Assets|Spare parts|Utilities|Handover|Engineering Operations|Analytics and Control|System|Good Issue|baseline|Opname|Import|Audit log|ready|Segera hadir)\b/.test(t)).slice(0, 30);
  const empties = texts.filter(t => /belum ada|belum tercatat|tidak ada|kosong|belum tersedia|segara|segera/i.test(t)).slice(0, 25);
  const chartTexts = [...document.querySelectorAll('svg text')].filter(vis).map(el => ({ t: el.textContent.trim().slice(0,30), px: getComputedStyle(el).fontSize }));
  const anims = document.getAnimations().map(a => ({ name: a.animationName || a.id || '?', dur: a.effect && a.effect.getTiming().duration, iter: a.effect && a.effect.getTiming().iterations }));
  return {
    url: location.hash, scrollH: document.documentElement.scrollHeight, innerH: innerHeight,
    overflowX: document.documentElement.scrollWidth - innerWidth,
    fontSizes: fsizes, smallTextCount: small.length, smallText: small.slice(0, 40),
    heads, targetCount: targets.length, tinyTargetCount: tinyTargets.length, tinyTargets: tinyTargets.slice(0, 40),
    truncated, textColors: colors, bgColors: bgs, radii, shadows, gaps, iconSizes, strokes,
    pills, gradients, monoCount: mono.length, mono: mono.slice(0, 25), eyebrows: eyebrows.slice(0, 25),
    lowContrastCount: lowContrast.length, lowContrast: lowContrast.sort((a,b)=>a.ratio-b.ratio).slice(0, 30),
    cardCount: cards.length, nestedCards, paren, english, empties, chartTexts: chartTexts.slice(0, 40),
    anims, inlineStyled, visibleTextLines: texts.length,
    firstViewportText: texts.slice(0, 18),
  };
};

const browser = await chromium.launch();
async function login(ctx, nik) {
  const page = await ctx.newPage();
  page.on('pageerror', e => (metrics.errors ||= []).push(String(e).slice(0, 200)));
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(600);
  const skip = page.locator('#splash .skip');
  if (await skip.count()) { await skip.click().catch(() => {}); }
  await page.waitForFunction(() => !document.getElementById('splash'), null, { timeout: 8000 }).catch(() => {});
  await page.fill('#username', nik); await page.fill('#pass', PASS);
  await page.click('#loginBtn');
  await page.waitForFunction(() => document.body.classList.contains('logged'), null, { timeout: 8000 });
  await page.waitForTimeout(1100);
  await page.evaluate(() => Promise.all([...document.images].map(i => i.complete ? 1 : new Promise(r => { i.onload = i.onerror = r; }))));
  return page;
}
async function shot(page, name, full = false) {
  await page.waitForTimeout(450);
  await page.screenshot({ path: OUT + name + '.png', fullPage: full });
  console.log('shot', name);
}
async function probeScreen(page, key, name, full = true) {
  await page.evaluate(n => { location.hash = '#' + n; }, name);
  await page.waitForTimeout(800);
  metrics.screens[key] = await page.evaluate(PROBE);
  fs.writeFileSync(OUT + '../metrics.json', JSON.stringify(metrics, null, 2));
  await shot(page, key);
  if (full) await shot(page, key + '-full', true);
}

// --- splash + login (mobile & desktop, konteks segar) ---
for (const [tag, vp] of [['390', { width: 390, height: 844 }], ['desktop', { width: 1440, height: 900 }]]) {
  const ctx = await browser.newContext({ viewport: vp, deviceScaleFactor: tag === '390' ? 2 : 1, timezoneId: 'Asia/Makassar' });
  const page = await ctx.newPage();
  const t0 = Date.now();
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(900);
  await shot(page, 'splash-' + tag);
  metrics.screens['splash-' + tag] = await page.evaluate(PROBE);
  await page.waitForFunction(() => !document.getElementById('splash'), null, { timeout: 9000 }).catch(() => {});
  metrics.interactions['splashMs-' + tag] = Date.now() - t0;
  await page.waitForTimeout(500);
  await shot(page, 'login-' + tag);
  metrics.screens['login-' + tag] = await page.evaluate(PROBE);
  // login salah: pesan error
  await page.fill('#username', '900001'); await page.fill('#pass', 'salah123'); await page.click('#loginBtn');
  await page.waitForTimeout(900);
  await shot(page, 'login-error-' + tag);
  metrics.interactions['loginErrorText-' + tag] = await page.evaluate(() => document.body.innerText.split('\n').filter(Boolean).slice(0, 20));
  await ctx.close();
}

// --- beranda semua role mobile ---
for (const [role, nik] of ROLES) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, nik);
  metrics.screens['beranda-' + role + '-390'] = await page.evaluate(PROBE);
  await shot(page, 'beranda-' + role + '-390');
  await shot(page, 'beranda-' + role + '-390-full', true);
  await ctx.close();
}

// --- semua layar operator mobile + sheet + interaksi ---
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900001');
  for (const s of ['utility','poc','sparepart','laporan','kalibrasi']) await probeScreen(page, s + '-operator-390', s);
  // admin screen sebagai operator (harus ditolak/dialihkan)
  await probeScreen(page, 'pengguna-sebagai-operator-390', 'pengguna', false);
  // quick sheet
  await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(500);
  await page.click('#quickBtn'); await page.waitForTimeout(600);
  metrics.screens['quick-operator-390'] = await page.evaluate(PROBE);
  await shot(page, 'quick-operator-390');
  const locked = page.locator('[data-quick-locked]');
  if (await locked.count()) { await locked.click({force:true}); await page.waitForTimeout(500); await shot(page, 'quick-scan-terkunci-390');
    metrics.interactions.quickLockedMsg = await page.evaluate(() => (document.getElementById('quickMsg') || {}).textContent); }
  await page.click('#sheetClose'); await page.waitForTimeout(400);
  // more sheet + modul terkunci
  await page.click('#moreBtn'); await page.waitForTimeout(600);
  metrics.screens['more-operator-390'] = await page.evaluate(PROBE);
  await shot(page, 'more-operator-390');
  await shot(page, 'more-operator-390-full', true);
  const modLocked = page.locator('.modrow.locked').first();
  if (await modLocked.count()) { await modLocked.click({force:true}); await page.waitForTimeout(500);
    metrics.interactions.moreLockedMsg = await page.evaluate(() => (document.getElementById('moreMsg') || {}).textContent);
    await shot(page, 'more-modul-terkunci-390'); }
  await page.click('#sheetClose'); await page.waitForTimeout(400);
  // profil
  const pb = page.locator('#profileBtn');
  if (await pb.count()) { await pb.click().catch(() => {}); await page.waitForTimeout(700);
    await shot(page, 'profil-operator-390'); metrics.screens['profil-operator-390'] = await page.evaluate(PROBE); }
  // sparepart: cari material
  await page.evaluate(() => { location.hash = '#sparepart'; }); await page.waitForTimeout(700);
  const search = page.locator('#matSearch, input[placeholder*="Cari" i]').first();
  if (await search.count()) { await search.fill('Bearing'); await page.waitForTimeout(800);
    await shot(page, 'sparepart-cari-operator-390'); metrics.screens['sparepart-cari-operator-390'] = await page.evaluate(PROBE);
    const opt = page.locator('.mat-opt, [data-mat]').first();
    if (await opt.count()) { await opt.click().catch(() => {}); await page.waitForTimeout(600);
      await shot(page, 'sparepart-terpilih-operator-390'); metrics.screens['sparepart-terpilih-operator-390'] = await page.evaluate(PROBE); } }
  // utility: isi satu angka, lihat panel konsumsi
  await page.evaluate(() => { location.hash = '#utility'; }); await page.waitForTimeout(700);
  const firstNum = page.locator('.screen.active input[type=number], .screen.active input[inputmode]').first();
  if (await firstNum.count()) { await firstNum.fill('12345'); await page.waitForTimeout(700);
    await shot(page, 'utility-terisi-operator-390'); metrics.screens['utility-terisi-operator-390'] = await page.evaluate(PROBE); }
  await ctx.close();
}

// --- admin sparepart: sparepart (barang masuk/opname) mobile ---
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900004');
  await probeScreen(page, 'sparepart-admin-sparepart-390', 'sparepart');
  await ctx.close();
}

// --- administrator: semua layar admin mobile ---
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900006');
  for (const s of ['pengguna','import','pengaturan','audit','laporan','kalibrasi']) await probeScreen(page, s + '-administrator-390', s);
  await ctx.close();
}

// --- management mobile laporan ---
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, '900005');
  await probeScreen(page, 'laporan-management-390', 'laporan');
  await page.click('#quickBtn').catch(() => {}); await page.waitForTimeout(600);
  await shot(page, 'quick-management-390');
  await ctx.close();
}

// --- desktop: operator semua layar utama, administrator layar admin, management beranda ---
for (const [role, nik, screens] of [
  ['operator','900001',['beranda','utility','poc','sparepart','laporan','kalibrasi']],
  ['administrator','900006',['beranda','pengguna','import','pengaturan','audit']],
  ['management','900005',['beranda','laporan']],
  ['spv','900002',['beranda']],
]) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, timezoneId: 'Asia/Makassar' });
  const page = await login(ctx, nik);
  for (const s of screens) await probeScreen(page, s + '-' + role + '-desktop', s, s === 'beranda');
  if (role === 'operator') {
    await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(500);
    const sq = page.locator('#sideQuick');
    if (await sq.count()) { await sq.click(); await page.waitForTimeout(600); await shot(page, 'quick-operator-desktop'); }
  }
  await ctx.close();
}

await browser.close();
fs.writeFileSync(OUT + '../metrics.json', JSON.stringify(metrics, null, 2));
console.log('SELESAI', Object.keys(metrics.screens).length, 'layar terprobe');
