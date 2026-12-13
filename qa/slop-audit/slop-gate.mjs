// Gate visual ESS — gagal (exit 1) bila slop terukur kembali.
// Jalankan: BASE=http://127.0.0.1:3333 node qa/slop-audit/slop-gate.mjs
// Ambang dari audit Hana §7: teks 12px <=25%, kontras >=4.5, pill <=6/layar,
// eyebrow=0, overflow=0, dead tap=0, target sentuh utama >=44px.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = process.env.BASE || 'http://127.0.0.1:3333';
if (!/127\.0\.0\.1|localhost/.test(BASE)) { console.error('Gate hanya untuk staging lokal'); process.exit(2); }
const PASS = process.env.ESS_QA_PASS || 'UjiStruktur123!Baru9';
const OUT = new URL('.', import.meta.url).pathname;
const SHOTS = process.env.SHOTS || '';
if (SHOTS) fs.mkdirSync(SHOTS, { recursive: true });

const PROBE = () => {
  const vis = el => { const r = el.getBoundingClientRect(), s = getComputedStyle(el);
    return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none' && +s.opacity > 0; };
  const all = [...document.querySelectorAll('body *')].filter(vis);
  const leaves = all.filter(el => el.children.length === 0 && el.textContent.trim());
  const sizes = {}; leaves.forEach(el => { const f = getComputedStyle(el).fontSize; sizes[f] = (sizes[f]||0)+1; });
  const small12 = leaves.filter(el => parseFloat(getComputedStyle(el).fontSize) <= 12).length;
  const parseRgb = c => { const m = c.match(/[\d.]+/g); return m ? m.slice(0,3).map(Number) : null; };
  const lum = rgb => { const f = v => { v/=255; return v<=0.03928 ? v/12.92 : Math.pow((v+0.055)/1.055,2.4); };
    return 0.2126*f(rgb[0])+0.7152*f(rgb[1])+0.0722*f(rgb[2]); };
  const bgOf = el => { let n = el; while (n) { const b = getComputedStyle(n).backgroundColor;
    if (b && b !== 'rgba(0, 0, 0, 0)' && b !== 'transparent') return parseRgb(b); n = n.parentElement; } return [255,255,255]; };
  const lowContrast = [];
  for (const el of leaves) {
    const s = getComputedStyle(el), fg = parseRgb(s.color), bg = bgOf(el);
    if (!fg || !bg) continue;
    const ratio = (Math.max(lum(fg),lum(bg))+0.05)/(Math.min(lum(fg),lum(bg))+0.05);
    const px = parseFloat(s.fontSize), bold = parseInt(s.fontWeight) >= 700;
    const need = (px >= 24 || (px >= 18.66 && bold)) ? 3 : 4.5;
    if (ratio < need) lowContrast.push({ t: el.textContent.trim().slice(0,40), ratio: +ratio.toFixed(2), px });
  }
  let pills = 0; const eyebrows = [];
  for (const el of all) {
    const s = getComputedStyle(el), r = el.getBoundingClientRect();
    const rad = parseFloat(s.borderTopLeftRadius);
    const segCtl = el.closest && el.closest('.segnav,.subnav,.seg3,.seg,.bottomnav');
    if (!segCtl && (rad >= 999 || (r.height > 0 && r.height <= 44 && rad >= r.height/2 && el.children.length <= 2 && el.textContent.trim()))) pills++;
    if (el.children.length === 0 && el.textContent.trim() && s.textTransform === 'uppercase' && parseFloat(s.letterSpacing) > 0.3)
      eyebrows.push(el.textContent.trim().slice(0,40));
  }
  const targets = all.filter(el => el.matches('button,a,input,select,textarea'))
    .map(el => { const r = el.getBoundingClientRect();
      return { t: (el.innerText||el.value||el.getAttribute('aria-label')||el.tagName).trim().replace(/\s+/g,' ').slice(0,40),
        w: Math.round(r.width), h: Math.round(r.height) }; });
  const tiny = targets.filter(t => t.h < 44);
  const inputFonts = [...document.querySelectorAll('input,select,textarea')].filter(vis)
    .map(el => getComputedStyle(el).fontFamily.split(',')[0].replace(/"/g,''));
  return {
    textLeaves: leaves.length, sizes, pct12: leaves.length ? +(100*small12/leaves.length).toFixed(1) : 0,
    lowContrast, pills, eyebrows,
    overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    scrollH: document.documentElement.scrollHeight,
    tinyTargets: tiny, inputFonts: [...new Set(inputFonts)],
    bodyText: document.body.innerText.slice(0, 4000),
  };
};

const browser = await chromium.launch();
const results = { base: BASE, screens: {}, failures: [] };
const fail = (screen, msg) => results.failures.push(screen + ': ' + msg);

async function login(page, nik) {
  await page.goto(BASE + '/#beranda', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => { sessionStorage.setItem('ess-splash','1'); localStorage.clear(); sessionStorage.setItem('ess-splash','1'); });
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.fill('#username', nik); await page.fill('#pass', PASS);
  await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 });
  await page.waitForTimeout(400);
}
async function probe(page, name) {
  await page.waitForTimeout(350);
  const m = await page.evaluate(PROBE);
  results.screens[name] = m;
  if (m.pct12 > 25) fail(name, 'teks <=12px ' + m.pct12 + '% > 25%');
  if (m.lowContrast.length) fail(name, 'kontras <4.5: ' + JSON.stringify(m.lowContrast.slice(0,5)));
  if (m.pills > 6) fail(name, 'pill ' + m.pills + ' > 6');
  if (m.eyebrows.length) fail(name, 'eyebrow ' + JSON.stringify(m.eyebrows));
  if (m.overflowX > 0) fail(name, 'overflowX ' + m.overflowX);
  if (m.tinyTargets.length) fail(name, 'target <44px tinggi: ' + JSON.stringify(m.tinyTargets.slice(0,6)));
  if (m.inputFonts.some(f => /Arial/.test(f))) fail(name, 'font input Arial');
  for (const w of ['All modules','Overview','More','Close','baseline','ORS','Contoh:','Segera hadir','Disimpan sampai ready'])
    if (new RegExp('(^|\\W)' + w.replace(/[.*+?^${}()|[\]\\]/g,'\\$&') + '(\\W|$)').test(m.bodyText)) fail(name, 'copy terlarang: ' + w);
  if (SHOTS) await page.screenshot({ path: SHOTS + name + '.png', fullPage: true });
  return m;
}

const roles = [['operator','900001'],['spv','900002'],['shift-leader','900003'],['admin-sparepart','900004'],['management','900005'],['administrator','900006']];
for (const [role, nik] of roles) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } });
  const page = await ctx.newPage();
  const errors = []; page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', e => errors.push(String(e)));
  await login(page, nik);
  await probe(page, 'beranda-' + role + '-390');
  if (role === 'operator' || role === 'administrator' || role === 'management' || role === 'admin-sparepart') {
    for (const scr of ['monitoring','utility-input','utility-riwayat','poc','sparepart','sparepart-input','sparepart-pakai','sparepart-riwayat','peringatan','laporan','kalibrasi']) {
      await page.evaluate(s => { location.hash = '#' + s; }, scr);
      await probe(page, scr + '-' + role + '-390');
    }
  }
  if (role === 'administrator') {
    for (const scr of ['pengguna','import','pengaturan','audit']) {
      await page.evaluate(s => { location.hash = '#' + s; }, scr);
      await probe(page, scr + '-administrator-390');
    }
  }
  if (errors.length) fail(role, 'console error: ' + errors.join(' | '));
  await ctx.close();
}
// interaksi: search bukan dead tap, popover menutup saat navigasi, More/Quick
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } });
  const page = await ctx.newPage();
  await login(page, '900001');
  await page.click('#searchBtn'); await page.waitForTimeout(300);
  const searchOpen = await page.evaluate(() => !document.getElementById('popPanel').hidden && !!document.getElementById('globalSearch'));
  if (!searchOpen) fail('interaksi', 'search dead tap');
  if (SHOTS) await page.screenshot({ path: SHOTS + 'pencarian-390.png' });
  await page.fill('#globalSearch', 'bear'); await page.waitForTimeout(300);
  await page.click('#profileBtn'); await page.waitForTimeout(300);
  await page.evaluate(() => { location.hash = '#utility-input'; }); await page.waitForTimeout(400);
  const popClosed = await page.evaluate(() => document.getElementById('popPanel').hidden);
  if (!popClosed) fail('interaksi', 'popover profil tidak menutup saat navigasi');
  await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(300);
  await page.click('#moreBtn'); await page.waitForTimeout(300);
  await probe(page, 'lainnya-operator-390');
  await page.keyboard.press('Escape');
  await page.click('#quickBtn'); await page.waitForTimeout(300);
  await probe(page, 'input-cepat-operator-390');
  await ctx.close();
}
// desktop: layar berbaris tidak melar
for (const [role, nik, screens] of [['administrator','900006',['beranda','pengguna','audit','monitoring']],['operator','900001',['beranda','monitoring','sparepart']]]) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const page = await ctx.newPage();
  await login(page, nik);
  for (const scr of screens) {
    await page.evaluate(s => { location.hash = '#' + s; }, scr);
    const m = await probe(page, scr + '-' + role + '-desktop');
    if (m.scrollH > 2700) fail(scr + '-' + role + '-desktop', 'scrollHeight ' + m.scrollH + ' > 3 viewport');
  }
  await ctx.close();
}
await browser.close();
fs.writeFileSync(OUT + 'slop-gate-results.json', JSON.stringify(results, null, 2));
for (const [k, v] of Object.entries(results.screens))
  console.log(k, '| teks', v.textLeaves, '| <=12px', v.pct12 + '%', '| pill', v.pills, '| kontrasGagal', v.lowContrast.length, '| scrollH', v.scrollH);
if (results.failures.length) { console.error('\nGATE GAGAL:\n' + results.failures.join('\n')); process.exit(1); }
console.log('\nGATE LULUS');
