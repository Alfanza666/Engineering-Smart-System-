// PROBE GERBANG 5 — Aksesibilitas + CWV independen, ESS v1.7.1 PENILAIAN ULANG.
// Staging lokal sendiri (port 3373), binary existing ess-go-gerbang5, data QA terpisah.
// Tidak mengedit main.go, tidak menyentuh live.
//   node qa/audit-fix/gerbang5-probe.mjs
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const HERE = path.dirname(new URL(import.meta.url).pathname);
const ESS_DIR = path.resolve(HERE, '..', '..');
const BIN = process.env.ESS_BIN || path.join(ESS_DIR, 'ess-go-gerbang5');
const ADMIN_PW = 'Gerbang5AdminAwal9!', ADMIN_PW2 = 'Gerbang5AdminBaru9!';
const USER_PW = 'Gerbang5UserAwal9!', USER_PW2 = 'Gerbang5UserBaru9!';
const ROUTES = ['beranda','monitoring','utility-input','utility-riwayat','poc','sparepart',
  'sparepart-input','sparepart-pakai','sparepart-riwayat','peringatan','laporan',
  'kalibrasi','pengguna','import','pengaturan','audit'];
const out = { meta: {}, contrast: {}, targets: {}, names: {}, labels: {}, structure: {},
  keyboard: {}, errors: {}, reflow: {}, zoom: {}, cwv: {}, motion: {}, statusCues: {}, shots: [] };
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const prevMonth = d => { const t = new Date(d.slice(0, 7) + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() - 1); return t.toISOString().slice(0, 7); };
const TD = todayWITA(), PM = prevMonth(TD), CM = TD.slice(0, 7);

const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ess-gerbang5-'));
const cred = path.join(dir, 'cred.txt');
fs.writeFileSync(cred, 'username: administrator\npassword: ' + ADMIN_PW + '\n', { mode: 0o600 });
const PORT = 3373;
let proc, log = '';
function startServer() {
  proc = spawn(BIN, [], { env: { ...process.env, PORT: String(PORT), ESS_DATA: path.join(dir, 'data.json'), ESS_ADMIN_CREDENTIAL_FILE: cred }, stdio: ['ignore', 'pipe', 'pipe'] });
  proc.stdout.on('data', b => log += b); proc.stderr.on('data', b => log += b);
  proc.on('exit', (c, sig) => console.log('# SERVER EXIT', c, sig, log.slice(-400)));
}
startServer();
async function ensureServer() {
  try { const r = await fetch(base + '/api/health'); if (r.ok) return; } catch {}
  console.log('# server mati, restart dengan data QA yang sama');
  startServer();
  for (let i = 0; i < 80; i++) { try { const r = await fetch(base + '/api/health'); if (r.ok) return; } catch {} await new Promise(r => setTimeout(r, 250)); }
  throw new Error('server tidak bangkit');
}
const base = 'http://127.0.0.1:' + PORT;
for (let i = 0; i < 80; i++) { try { const r = await fetch(base + '/api/health'); if (r.ok) break; } catch {} await new Promise(r => setTimeout(r, 250)); }
const health = await (await fetch(base + '/api/health')).json().catch(() => ({}));
out.meta = { base, health, bin: BIN, date: TD, dataDir: 'tmp QA terpisah (dihapus OS)', tool: 'playwright-core 1.65.2 + Chromium headless (ms-playwright chromium-1255)' };
console.log('# staging', base, JSON.stringify(health));

async function api(token, method, p, body, raw) {
  const r = await fetch(base + p, { method, headers: { ...(token ? { Authorization: 'Bearer ' + token } : {}), ...(raw ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : (raw ? body : JSON.stringify(body)) });
  const text = await r.text(); let json = null; try { json = JSON.parse(text); } catch {}
  return { status: r.status, json, text };
}
let adminUiPw = ADMIN_PW;
async function loginFresh(username, pw, pw2) {
  let r = await api(null, 'POST', '/api/login', { username, password: pw });
  if (r.json?.must_change_password) {
    await api(r.json.token, 'POST', '/api/change-password', { old_password: pw, new_password: pw2 });
    r = await api(null, 'POST', '/api/login', { username, password: pw2 });
    if (username === 'administrator') adminUiPw = pw2;
  }
  return r.json?.token;
}
const adminT = await loginFresh('administrator', ADMIN_PW, ADMIN_PW2);
for (const [username, name, role] of [['920101','Operator QA','operator'],['920102','Sparepart QA','sparepart'],['920103','Manajemen QA','management']])
  await api(adminT, 'POST', '/api/users', { username, name, role, password: USER_PW });
const opT = await loginFresh('920101', USER_PW, USER_PW2);
const spT = await loginFresh('920102', USER_PW, USER_PW2);
await loginFresh('920103', USER_PW, USER_PW2);
const batch = (date, readings) => api(opT, 'POST', '/api/utility/batch', { date, time: '08:00', readings });
await batch(shift(TD,-3), [{meter_id:1,value:100},{meter_id:2,value:200},{meter_id:3,value:80},{meter_id:4,value:10},{meter_id:5,value:20}]);
await batch(shift(TD,-2), [{meter_id:1,value:108.7},{meter_id:2,value:320},{meter_id:3,value:170},{meter_id:4,value:11},{meter_id:5,value:21}]);
await batch(shift(TD,-1), [{meter_id:1,value:117},{meter_id:4,value:12},{meter_id:5,value:22}]);
await batch(TD, [{meter_id:1,value:126},{meter_id:4,value:13},{meter_id:5,value:23}]);
await api(opT, 'POST', '/api/poc', { date: shift(TD,-3), pcs: 90000, weight: 0.45 });
await api(opT, 'POST', '/api/poc', { date: shift(TD,-2), pcs: 95000, weight: 0.45 });
await api(adminT, 'POST', '/api/import/materials?preview=0',
  'code;name;unit;stock;last_price;reason\r\nGK230077;O-RING VITON;Pcs;0;5000;Stok awal opname QA\r\nQA-MENIPIS;Bearing QA;Pcs;3;20000;Stok awal opname QA\r\nQA-NORMAL;Filter QA;Pcs;50;10000;Stok awal opname QA\r\nQA-THERMO;Thermometer Digital;Pcs;10;75000;Stok awal opname QA\r\n', true);
await api(adminT, 'POST', '/api/import/tools?preview=0',
  'code;name;location;parameter;brand;range;resolution;active\r\nQA-CAL-001;Thermometer Tusuk;Produksi;Suhu;;0~10oC;0,1;aktif\r\nQA-CAL-002;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\nQA-CAL-003;Timer Digital;Produksi;Waktu;;;;aktif\r\n', true);
await api(adminT, 'POST', '/api/import/calibration?preview=0',
  'period;code;name;location;status\r\n' + PM + ';QA-CAL-001;Thermometer Tusuk;Produksi;Terjadwal\r\n' + PM + ';QA-CAL-002;Timbangan Digital;Produksi;Terjadwal\r\n' + CM + ';QA-CAL-003;Timer Digital;Produksi;Terjadwal\r\n', true);
const mats = (await api(adminT, 'GET', '/api/materials')).json;
const normal = mats.find(m => m.code === 'QA-NORMAL');
await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 2, reason: 'Ganti filter line', job_ref: 'WO-QA-1', date: TD });
const iss2 = await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 1, reason: 'Filter cadangan', job_ref: 'WO-QA-2', date: shift(TD,-1) });
if (iss2.json?.id) await api(spT, 'POST', '/api/sparepart/issue/' + iss2.json.id + '/approve', {});

const browser = await chromium.launch();
async function loginPage(username, pw, w = 390, h = 844, dark = false, extra = {}) {
  await ensureServer();
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, colorScheme: dark ? 'dark' : 'light', ...extra });
  const page = await ctx.newPage();
  page.on('pageerror', e => console.log('# pageerror', String(e).slice(0, 200)));
  await page.goto(base + '/#beranda');
  await page.evaluate(() => { try { sessionStorage.setItem('ess-splash', '1'); } catch {} });
  await page.reload();
  await page.waitForSelector('#username', { state: 'visible', timeout: 8000 });
  await page.fill('#username', username); await page.fill('#pass', pw);
  await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 });
  await page.waitForTimeout(600);
  return { ctx, page };
}
const shot = async (page, name) => { const p = path.join(HERE, 'gerbang5-a11y-ulang-' + name + '.png'); await page.screenshot({ path: p }); out.shots.push('gerbang5-a11y-ulang-' + name + '.png'); console.log('# shot', name); };

// ---------- fungsi audit di halaman ----------
const AUDIT_FN = () => {
  const parse = c => { const m = String(c).match(/[\d.]+/g); if (!m) return null;
    return { r: +m[0], g: +m[1], b: +m[2], a: m[3] === undefined ? 1 : +m[3] }; };
  const over = (fg, bg) => ({ r: fg.r*fg.a + bg.r*(1-fg.a), g: fg.g*fg.a + bg.g*(1-fg.a), b: fg.b*fg.a + bg.b*(1-fg.a), a: 1 });
  const lum = c => { const f = v => { v /= 255; return v <= 0.03928 ? v/12.92 : Math.pow((v+0.055)/1.055, 2.4); };
    return 0.2126*f(c.r) + 0.7152*f(c.g) + 0.0722*f(c.b); };
  const ratio = (a, b) => { const x = lum(a), y = lum(b); return (Math.max(x,y)+0.05)/(Math.min(x,y)+0.05); };
  const hex = c => '#' + [c.r,c.g,c.b].map(v => Math.round(v).toString(16).padStart(2,'0')).join('').toUpperCase();
  function effBg(el) {
    let layers = [], e = el, grad = false;
    while (e && e !== document.documentElement) {
      const cs = getComputedStyle(e);
      if (cs.backgroundImage && cs.backgroundImage !== 'none' && /gradient/.test(cs.backgroundImage)) grad = true;
      const bg = parse(cs.backgroundColor);
      if (bg && bg.a > 0) { layers.push(bg); if (bg.a >= 0.999) break; }
      e = e.parentElement;
    }
    let baseC = parse(getComputedStyle(document.body).backgroundColor);
    if (!baseC || baseC.a < 1) baseC = { r:255, g:255, b:255, a:1 };
    let acc = baseC;
    for (let i = layers.length - 1; i >= 0; i--) acc = over(layers[i], acc);
    return { color: acc, grad: grad && !(layers.length && layers[0].a >= 0.999) };
  }
  const visible = el => { const r = el.getBoundingClientRect(); if (r.width <= 0 || r.height <= 0) return false;
    let e = el; while (e) { const cs = getComputedStyle(e);
      if (cs.display === 'none' || cs.visibility === 'hidden' || +cs.opacity === 0) return false; e = e.parentElement; }
    return true; };
  const inHiddenScreen = el => { const s = el.closest('.screen'); return s && !s.classList.contains('active'); };
  const desc = el => (el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') +
    (typeof el.className === 'string' && el.className ? '.' + el.className.trim().split(/\s+/).slice(0,2).join('.') : ''));
  // teks
  const pairs = new Map(); let textNodes = 0, indet = 0, exemptDisabled = 0;
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let node;
  while (node = walker.nextNode()) {
    const txt = node.textContent.trim(); if (!txt) continue;
    const el = node.parentElement; if (!el || el.closest('svg,script,style,#splash,[aria-hidden="true"]')) continue;
    if (inHiddenScreen(el) || !visible(el)) continue;
    const cs = getComputedStyle(el);
    const fs = parseFloat(cs.fontSize), fw = parseInt(cs.fontWeight) || 400;
    const large = fs >= 24 || (fs >= 18.66 && fw >= 700);
    const disabled = el.closest('[disabled],[aria-disabled="true"]');
    const { color: bg, grad } = effBg(el);
    let fg = parse(cs.color); if (!fg) continue;
    let op = 1, e2 = el; while (e2) { op *= parseFloat(getComputedStyle(e2).opacity) || 1; e2 = e2.parentElement; }
    fg = over({ ...fg, a: fg.a * op }, bg);
    textNodes++;
    if (grad) { indet++; continue; }
    if (disabled) { exemptDisabled++; }
    const r = ratio(fg, bg), need = large ? 3 : 4.5;
    const key = hex(fg) + '|' + hex(bg) + '|' + fs + '|' + fw;
    const cur = pairs.get(key);
    if (!cur || r < cur.ratio) pairs.set(key, { fg: hex(fg), bg: hex(bg), size: fs, weight: fw, large, need,
      ratio: +r.toFixed(2), pass: r >= need, disabled: !!disabled, contoh: txt.slice(0, 40), el: desc(el), count: (cur?.count || 0) + 1 });
    else cur.count++;
  }
  // placeholder
  const placeholders = [];
  document.querySelectorAll('input[placeholder],textarea[placeholder]').forEach(el => {
    if (inHiddenScreen(el) || !visible(el)) return;
    const cs = getComputedStyle(el, '::placeholder'); const fg0 = parse(cs.color); if (!fg0) return;
    const { color: bg } = effBg(el); const fg = over(fg0, bg);
    placeholders.push({ el: desc(el), ph: el.getAttribute('placeholder').slice(0,30), fg: hex(fg), bg: hex(bg), ratio: +ratio(fg,bg).toFixed(2) });
  });
  // batas komponen UI (1.4.11): input/select/textarea/button ber-border
  const borders = [];
  document.querySelectorAll('input,select,textarea,button').forEach(el => {
    if (inHiddenScreen(el) || !visible(el) || el.closest('#splash')) return;
    const cs = getComputedStyle(el);
    const bw = parseFloat(cs.borderTopWidth);
    if (!(bw >= 1) || cs.borderTopStyle === 'none') return;
    const bc = parse(cs.borderTopColor); if (!bc || bc.a === 0) return;
    const parentBg = el.parentElement ? effBg(el.parentElement).color : {r:255,g:255,b:255,a:1};
    const ownBg = effBg(el).color;
    borders.push({ el: desc(el), teks: (el.innerText||el.value||el.getAttribute('aria-label')||'').trim().slice(0,30), bgSendiri: hex(ownBg), bgLuar: hex(parentBg), border: hex(over(bc, parentBg)), vsLuar: +ratio(over(bc,parentBg), parentBg).toFixed(2),
      vsDalam: +ratio(over(bc,ownBg), ownBg).toFixed(2), w: bw });
  });
  // target sentuh + nama aksesibel
  const nameOf = el => {
    const al = el.getAttribute('aria-label'); if (al && al.trim()) return { name: al.trim(), via: 'aria-label' };
    const lb = el.getAttribute('aria-labelledby');
    if (lb) { const t = lb.split(/\s+/).map(id => document.getElementById(id)?.innerText || '').join(' ').trim(); if (t) return { name: t, via: 'aria-labelledby' }; }
    const lab = (el.id && document.querySelector('label[for="' + el.id + '"]')) || el.closest('label');
    if (lab && lab.innerText.trim()) return { name: lab.innerText.trim().replace(/\s+/g,' ').slice(0,60), via: 'label' };
    const t = (el.innerText || el.value || el.getAttribute('alt') || '').trim().replace(/\s+/g,' ');
    if (t) return { name: t.slice(0,60), via: 'teks' };
    const ti = el.getAttribute('title'); if (ti) return { name: ti, via: 'title' };
    const ph = el.getAttribute('placeholder'); if (ph) return { name: ph, via: 'placeholder-saja' };
    return { name: '', via: 'KOSONG' };
  };
  const targets = [], unnamed = [];
  document.querySelectorAll('button,a[href],input,select,textarea,[role="button"],[role="tab"],[role="option"],[tabindex]').forEach(el => {
    if (inHiddenScreen(el) || el.closest('#splash,[aria-hidden="true"]')) return;
    if (el.getAttribute('tabindex') === '-1' && !/BUTTON|A|INPUT|SELECT|TEXTAREA/.test(el.tagName)) return;
    if (!visible(el)) return;
    let r = el.getBoundingClientRect();
    let effW = r.width, effH = r.height, viaLabel = false;
    if ((el.type === 'checkbox' || el.type === 'radio')) {
      const lab = el.closest('label') || (el.id && document.querySelector('label[for="' + el.id + '"]'));
      if (lab) { const lr = lab.getBoundingClientRect(); effW = Math.max(effW, lr.width); effH = Math.max(effH, lr.height); viaLabel = true; }
    }
    const cs = getComputedStyle(el);
    const inlineLink = el.tagName === 'A' && cs.display === 'inline' && el.closest('p,li,td,span,div');
    const nm = nameOf(el);
    targets.push({ el: desc(el), name: nm.name.slice(0,40), w: +effW.toFixed(1), h: +effH.toFixed(1),
      rawW: +r.width.toFixed(1), rawH: +r.height.toFixed(1), viaLabel, inlineLink: !!inlineLink,
      disabled: !!el.disabled });
    if (!nm.name || nm.via === 'placeholder-saja') unnamed.push({ el: desc(el), via: nm.via, type: el.getAttribute('type') || '' });
  });
  // label form
  const fields = [];
  document.querySelectorAll('input,select,textarea').forEach(el => {
    if (inHiddenScreen(el) || !visible(el) || el.type === 'hidden') return;
    const lab = (el.id && document.querySelector('label[for="' + el.id + '"]')) || el.closest('label');
    fields.push({ el: desc(el), type: el.getAttribute('type') || el.tagName.toLowerCase(),
      label: lab ? lab.innerText.trim().replace(/\s+/g,' ').slice(0,50) : (el.getAttribute('aria-label') || ''),
      via: lab ? 'label' : (el.getAttribute('aria-label') ? 'aria-label' : (el.getAttribute('aria-labelledby') ? 'aria-labelledby' : 'TIDAK ADA')),
      autocomplete: el.getAttribute('autocomplete') || '', inputmode: el.getAttribute('inputmode') || '',
      ariaInvalid: el.getAttribute('aria-invalid'), describedby: el.getAttribute('aria-describedby') || '' });
  });
  const imgs = [...document.querySelectorAll('img')].filter(i => !inHiddenScreen(i) && visible(i))
    .map(i => ({ alt: i.getAttribute('alt'), src: (i.getAttribute('src') || '').slice(0, 40) }));
  const headings = [...document.querySelectorAll('h1,h2,h3,h4')].filter(h => !inHiddenScreen(h) && visible(h))
    .map(h => h.tagName + ':' + h.innerText.trim().slice(0, 40));
  return {
    pairs: [...pairs.values()].sort((a,b) => a.ratio - b.ratio), textNodes, indet, exemptDisabled,
    placeholders, borders: borders.sort((a,b) => Math.min(a.vsLuar,a.vsDalam) - Math.min(b.vsLuar,b.vsDalam)).slice(0, 12),
    borderCount: borders.length,
    targets, unnamed, fields, imgs, headings,
    landmarks: { main: document.querySelectorAll('main').length, nav: document.querySelectorAll('nav').length,
      header: document.querySelectorAll('header').length },
    ariaCurrent: document.querySelectorAll('[aria-current]').length,
    posTabindex: [...document.querySelectorAll('[tabindex]')].filter(e => +e.getAttribute('tabindex') > 0).length,
    lang: document.documentElement.lang, title: document.title,
    liveRegions: [...document.querySelectorAll('[role="status"],[role="alert"],[aria-live]')].map(e => desc(e) + ':' + (e.getAttribute('role') || e.getAttribute('aria-live'))),
    overflow: document.documentElement.scrollWidth - window.innerWidth,
  };
};

// ---------- 1) kontras/target/nama/label semua rute terang+gelap ----------
for (const dark of [false, true]) {
  const theme = dark ? 'gelap' : 'terang';
  const { ctx, page } = await loginPage('administrator', adminUiPw, 390, 844, dark);
  const allPairs = new Map(); let textNodes = 0, indet = 0;
  const allTargets = [], allUnnamed = [], allFields = [], struct = {}, bordersAll = [], phAll = [];
  for (const route of ROUTES) {
    await page.evaluate(r => { location.hash = '#' + r; }, route);
    await page.waitForTimeout(420);
    const a = await page.evaluate(AUDIT_FN);
    textNodes += a.textNodes; indet += a.indet;
    for (const p of a.pairs) { const k = p.fg+p.bg+p.size+p.weight;
      if (!allPairs.has(k) || p.ratio < allPairs.get(k).ratio) allPairs.set(k, { ...p, route }); }
    for (const t of a.targets) allTargets.push({ ...t, route });
    for (const u of a.unnamed) allUnnamed.push({ ...u, route });
    for (const f of a.fields) allFields.push({ ...f, route });
    for (const b of a.borders) bordersAll.push({ ...b, route });
    for (const p of a.placeholders) phAll.push({ ...p, route });
    struct[route] = { headings: a.headings.slice(0, 6), landmarks: a.landmarks, ariaCurrent: a.ariaCurrent,
      posTabindex: a.posTabindex, lang: a.lang, title: a.title, live: a.liveRegions, imgs: a.imgs, overflow390: a.overflow };
  }
  // login screen audit (logout visual: konteks baru tanpa sesi)
  const pairs = [...allPairs.values()].sort((a,b) => a.ratio - b.ratio);
  const fails = pairs.filter(p => !p.pass && !p.disabled);
  out.contrast[theme] = { textNodes, indetGradien: indet, pasanganUnik: pairs.length,
    gagal: fails, terendah12: pairs.slice(0, 12),
    minNormal: Math.min(...pairs.filter(p => !p.large).map(p => p.ratio)),
    minBesar: pairs.some(p => p.large) ? Math.min(...pairs.filter(p => p.large).map(p => p.ratio)) : null,
    placeholder: phAll.sort((a,b) => a.ratio - b.ratio).slice(0, 8),
    batasKomponenTerendah: bordersAll.sort((a,b) => Math.min(a.vsLuar,a.vsDalam) - Math.min(b.vsLuar,b.vsDalam)).slice(0, 10),
    batasDiukur: bordersAll.length };
  const nonInline = allTargets.filter(t => !t.inlineLink);
  const byMin = [...nonInline].sort((a,b) => Math.min(a.w,a.h) - Math.min(b.w,b.h));
  out.targets[theme] = { total: allTargets.length, nonInline: nonInline.length,
    terkecil10: byMin.slice(0, 10),
    diBawah24: byMin.filter(t => t.w < 24 || t.h < 24),
    diBawah44: byMin.filter(t => t.w < 44 || t.h < 44).length,
    diBawah44Contoh: byMin.filter(t => t.w < 44 || t.h < 44).slice(0, 15),
    inlineLink: allTargets.filter(t => t.inlineLink).length };
  out.names[theme] = { tanpaNamaAtauPlaceholder: allUnnamed };
  out.labels[theme] = { totalField: allFields.length, tanpaLabel: allFields.filter(f => f.via === 'TIDAK ADA'),
    contoh: allFields.slice(0, 8) };
  out.structure[theme] = struct;
  console.log('#', theme, 'pasangan', pairs.length, 'gagal', fails.length, 'minNormal', out.contrast[theme].minNormal,
    'target<24', out.targets[theme].diBawah24.length, '<44', out.targets[theme].diBawah44,
    'tanpaNama', allUnnamed.length, 'tanpaLabel', out.labels[theme].tanpaLabel.length);
  await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(500);
  await shot(page, '390-beranda-' + theme);
  await ctx.close();
}

// ---------- login: audit + error + keyboard ----------
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } });
  const page = await ctx.newPage();
  await page.goto(base + '/');
  await page.evaluate(() => { try { sessionStorage.setItem('ess-splash', '1'); } catch {} });
  await page.reload(); await page.waitForSelector('#username', { state: 'visible' }); await page.waitForTimeout(400);
  out.contrast.loginTerang = await page.evaluate(AUDIT_FN).then(a => ({
    pairs: a.pairs.slice(0, 10), gagal: a.pairs.filter(p => !p.pass && !p.disabled),
    fields: a.fields, targets: a.targets, unnamed: a.unnamed, headings: a.headings }));
  // keyboard login dari awal
  await page.evaluate(() => { document.activeElement?.blur(); window.scrollTo(0,0); });
  const seq = [];
  for (let i = 0; i < 10; i++) {
    await page.keyboard.press('Tab'); await page.waitForTimeout(120);
    seq.push(await page.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return { el: 'BODY' };
      const cs = getComputedStyle(e); const r = e.getBoundingClientRect();
      return { el: e.tagName.toLowerCase() + (e.id ? '#' + e.id : ''), name: (e.getAttribute('aria-label') || e.innerText || e.value || '').trim().slice(0,40),
        outline: cs.outlineStyle + ' ' + cs.outlineWidth + ' ' + cs.outlineColor, shadow: cs.boxShadow.slice(0, 60),
        rect: [Math.round(r.x), Math.round(r.y), Math.round(r.width), Math.round(r.height)] }; }));
  }
  out.keyboard.login = seq;
  await shot(page, '390-login-fokus-keyboard');
  // error login salah
  await page.fill('#username', '920101'); await page.fill('#pass', 'SalahTotal9!');
  await page.click('#loginBtn'); await page.waitForTimeout(900);
  out.errors.loginSalah = await page.evaluate(() => {
    const msgs = [...document.querySelectorAll('[role="alert"],[role="status"],[aria-live]')].map(e => ({
      el: e.id || e.className, role: e.getAttribute('role'), live: e.getAttribute('aria-live'),
      text: e.innerText.trim().slice(0, 160), visible: e.getBoundingClientRect().height > 0 }));
    const u = document.getElementById('username'), p = document.getElementById('pass');
    return { msgs, usernameInvalid: u?.getAttribute('aria-invalid'), passInvalid: p?.getAttribute('aria-invalid'),
      usernameDescribedby: u?.getAttribute('aria-describedby'), passDescribedby: p?.getAttribute('aria-describedby'),
      fokus: document.activeElement?.id || document.activeElement?.tagName,
      bodyHasErrorText: /salah|tidak|gagal/i.test(document.body.innerText) };
  });
  await shot(page, '390-login-error');
  await ctx.close();
}

// ---------- keyboard beranda + sheet Escape/fokus kembali + combo ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2);
  await page.evaluate(() => { document.activeElement?.blur(); window.scrollTo(0,0); });
  const seq = [];
  for (let i = 0; i < 30; i++) {
    await page.keyboard.press('Tab'); await page.waitForTimeout(90);
    const s = await page.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return null;
      const cs = getComputedStyle(e); const r = e.getBoundingClientRect();
      return { el: e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + (typeof e.className === 'string' && e.className ? '.' + e.className.trim().split(/\s+/)[0] : ''),
        name: (e.getAttribute('aria-label') || e.innerText || '').trim().replace(/\s+/g,' ').slice(0, 45),
        outline: cs.outlineStyle + ' ' + cs.outlineWidth, shadow: cs.boxShadow !== 'none' ? cs.boxShadow.slice(0,50) : 'none',
        y: Math.round(r.y), h: Math.round(r.height), vh: window.innerHeight,
        tertutupNavBawah: r.bottom > window.innerHeight - 64 && r.top < window.innerHeight }; });
    if (s) seq.push(s);
  }
  out.keyboard.beranda30Tab = seq;
  out.keyboard.skipLink = await page.evaluate(() =>
    [...document.querySelectorAll('a')].some(a => /lewati|skip/i.test(a.innerText || '')));
  await shot(page, '390-beranda-fokus-keyboard');
  // sheet Input cepat: buka keyboard Enter, Escape, fokus kembali?
  await page.focus('#quickBtn'); await page.keyboard.press('Enter'); await page.waitForTimeout(600);
  const sheetEnter = await page.evaluate(() => { const d = document.getElementById('sheetWrap');
    return { dialogVisible: d ? d.getBoundingClientRect().height > 0 && getComputedStyle(d).display !== 'none' && getComputedStyle(d).visibility !== 'hidden' : null,
      expanded: document.getElementById('quickBtn')?.getAttribute('aria-expanded'), haspopup: document.getElementById('quickBtn')?.getAttribute('aria-haspopup') }; });
  if (!sheetEnter.dialogVisible) { await page.click('#quickBtn'); await page.waitForTimeout(600); }
  const sheetOpen = await page.evaluate(() => ({ expanded: document.getElementById('quickBtn')?.getAttribute('aria-expanded'),
    fokus: document.activeElement?.id || document.activeElement?.tagName + ':' + (document.activeElement?.innerText || '').trim().slice(0,30),
    dialog: document.getElementById('sheetWrap') ? document.getElementById('sheetWrap').getAttribute('aria-label') || 'ada-tanpa-label' : null }));
  await page.keyboard.press('Escape'); await page.waitForTimeout(500);
  const sheetClosed = await page.evaluate(() => ({ expanded: document.getElementById('quickBtn')?.getAttribute('aria-expanded'),
    fokus: document.activeElement?.id || document.activeElement?.tagName }));
  out.keyboard.sheetInputCepat = { enterKeyboard: sheetEnter, buka: sheetOpen, tutupEscape: sheetClosed };
  // panel lonceng
  await page.focus('#bellBtn'); await page.keyboard.press('Enter'); await page.waitForTimeout(600);
  const bellEnter = await page.evaluate(() => { const p = document.getElementById('popPanel');
    return { panelVisible: p ? p.getBoundingClientRect().height > 0 && getComputedStyle(p).display !== 'none' : null,
      expanded: document.getElementById('bellBtn')?.getAttribute('aria-expanded'), haspopup: document.getElementById('bellBtn')?.getAttribute('aria-haspopup') }; });
  if (!bellEnter.panelVisible) { await page.click('#bellBtn'); await page.waitForTimeout(600); }
  const bellOpen = await page.evaluate(() => ({ expanded: document.getElementById('bellBtn')?.getAttribute('aria-expanded'),
    fokus: document.activeElement?.id || document.activeElement?.tagName + ':' + (document.activeElement?.innerText || '').trim().slice(0,30) }));
  await page.keyboard.press('Escape'); await page.waitForTimeout(500);
  const bellClosed = await page.evaluate(() => ({ expanded: document.getElementById('bellBtn')?.getAttribute('aria-expanded'),
    fokus: document.activeElement?.id || document.activeElement?.tagName,
    panelVisible: (() => { const p = document.getElementById('popPanel'); return p ? p.getBoundingClientRect().height > 0 && getComputedStyle(p).display !== 'none' : null; })() }));
  out.keyboard.panelLonceng = { enterKeyboard: bellEnter, buka: bellOpen, tutupEscape: bellClosed };
  // combo sparepart-pakai keyboard
  await page.evaluate(() => { location.hash = '#sparepart-pakai'; }); await page.waitForTimeout(600);
  await page.fill('#matSearch', 'ORING'); await page.waitForTimeout(500);
  const combo0 = await page.evaluate(() => { const i = document.getElementById('matSearch');
    return { role: i.getAttribute('role'), expanded: i.getAttribute('aria-expanded'), controls: i.getAttribute('aria-controls'),
      activedesc: i.getAttribute('aria-activedescendant'), listRole: document.getElementById('matList')?.getAttribute('role'),
      options: document.querySelectorAll('#matList [role="option"]').length }; });
  await page.focus('#matSearch'); await page.keyboard.press('ArrowDown'); await page.waitForTimeout(300);
  const combo1 = await page.evaluate(() => document.getElementById('matSearch')?.getAttribute('aria-activedescendant'));
  await page.keyboard.press('Enter'); await page.waitForTimeout(500);
  const combo2 = await page.evaluate(() => ({ value: document.getElementById('matSearch')?.value,
    warn: document.getElementById('matStockWarn')?.innerText?.slice(0,120) || '',
    issueDisabled: document.getElementById('issueBtn')?.disabled,
    reason: document.getElementById('issueBtnReason')?.innerText?.slice(0,160) || '' }));
  out.keyboard.combo = { sebelum: combo0, activedescSesudahArrowDown: combo1, sesudahEnter: combo2 };
  await shot(page, '390-sparepart-pakai-stok0');
  // error form pemakaian: qty kosong lalu klik kirim (bila tidak disabled) / validasi
  out.errors.pemakaian = await page.evaluate(() => {
    const q = document.getElementById('qty');
    return { qtyLabel: q?.id, qtyInvalid: q?.getAttribute('aria-invalid'), qtyDescribedby: q?.getAttribute('aria-describedby'),
      issueDisabled: document.getElementById('issueBtn')?.disabled };
  });
  // utility-input: submit kosong / meter mundur via UI
  await page.evaluate(() => { location.hash = '#utility-input'; }); await page.waitForTimeout(600);
  const utilFields = await page.evaluate(() => [...document.querySelectorAll('.screen.active input,.screen.active select')]
    .filter(e => e.getBoundingClientRect().height > 0).map(e => e.id));
  out.errors.utilityFieldIds = utilFields;
  await page.click('#saveUBtn').catch(()=>{}); await page.waitForTimeout(900);
  out.errors.utilitySimpanKosong = await page.evaluate(() => {
    const m = document.getElementById('uMsg');
    return { msg: m?.innerText.trim().slice(0,200), role: m?.getAttribute('role'), visible: m ? m.getBoundingClientRect().height > 0 : null,
      fokus: document.activeElement?.id || document.activeElement?.tagName,
      invalidFields: [...document.querySelectorAll('.screen.active [aria-invalid="true"]')].map(e => e.id),
      describedby: [...document.querySelectorAll('.screen.active input')].map(e => e.id + ':' + (e.getAttribute('aria-describedby') || '-')).slice(0,8) }; });
  await shot(page, '390-utility-error');
  await page.evaluate(() => { location.hash = '#poc'; }); await page.waitForTimeout(600);
  const pocBtn = await page.evaluate(() => [...document.querySelectorAll('.screen.active button')].map(b => b.id + ':' + b.innerText.trim().slice(0,25)));
  out.errors.pocButtons = pocBtn;
  await page.fill('#pcs', '-5').catch(()=>{}); await page.fill('#weight', '0.45').catch(()=>{});
  await page.evaluate(() => { const b = [...document.querySelectorAll('.screen.active button')].find(x => /simpan/i.test(x.innerText)); b?.click(); });
  await page.waitForTimeout(900);
  out.errors.pocNegatif = await page.evaluate(() => {
    const m = document.getElementById('pMsg');
    return { msg: m?.innerText.trim().slice(0,200), role: m?.getAttribute('role'), visible: m ? m.getBoundingClientRect().height > 0 : null,
      fokus: document.activeElement?.id || document.activeElement?.tagName,
      pcsInvalid: document.getElementById('pcs')?.getAttribute('aria-invalid'),
      pcsDescribedby: document.getElementById('pcs')?.getAttribute('aria-describedby') }; });
  await shot(page, '390-poc-error');
  await shot(page, '390-utility-input');
  await ctx.close();
}

// ---------- status bukan warna saja ----------
{
  const { ctx, page } = await loginPage('administrator', adminUiPw);
  const cues = {};
  for (const route of ['beranda','sparepart','sparepart-riwayat','kalibrasi','peringatan']) {
    await page.evaluate(r => { location.hash = '#' + r; }, route); await page.waitForTimeout(500);
    cues[route] = await page.evaluate(() => {
      const sels = '.chip,.badge,.pill,.utrend,.alertrow .meta,[class*="status"]';
      return [...document.querySelectorAll(sels)].filter(e => !e.closest('.screen:not(.active)') && e.getBoundingClientRect().height > 0)
        .map(e => e.innerText.trim().replace(/\s+/g,' ').slice(0, 70)).filter(Boolean).slice(0, 14);
    });
  }
  out.statusCues = cues;
  await ctx.close();
}

// ---------- 320px semua rute terang+gelap + screenshot ----------
for (const dark of [false, true]) {
  const theme = dark ? 'gelap' : 'terang';
  const { ctx, page } = await loginPage('administrator', adminUiPw, 320, 700, dark);
  const rows = [];
  for (const route of [...ROUTES, 'rute-acak-xyz']) {
    await page.evaluate(r => { location.hash = '#' + r; }, route); await page.waitForTimeout(360);
    rows.push(await page.evaluate(r => ({ route: r, overflow: document.documentElement.scrollWidth - window.innerWidth,
      bodyOverflow: document.body.scrollWidth - window.innerWidth }), route));
  }
  out.reflow['320-' + theme] = rows;
  for (const route of ['beranda','utility-input','sparepart-pakai']) {
    await page.evaluate(r => { location.hash = '#' + r; }, route); await page.waitForTimeout(500);
    await shot(page, '320-' + route + '-' + theme);
  }
  console.log('# 320', theme, 'maxOverflow', Math.max(...rows.map(r => r.overflow)));
  await ctx.close();
}

// ---------- zoom 200%: (a) teks root 200% @390 (b) viewport setara 195 (c) CDP pageScale 2 ----------
{
  const { ctx, page } = await loginPage('administrator', adminUiPw, 390, 844, false);
  const rows = [];
  for (const route of ROUTES) {
    await page.evaluate(r => { location.hash = '#' + r; }, route); await page.waitForTimeout(420);
    await page.evaluate(() => { document.documentElement.style.fontSize = '200%'; });
    await page.waitForTimeout(350);
    rows.push(await page.evaluate(r => { const labs=[...document.querySelectorAll('#bottomNav button')].filter(e=>e.getBoundingClientRect().height>0).map(e=>{const b=e.getBoundingClientRect();return{t:(e.innerText||'').trim().replace(/\s+/g,' '),x:b.x,y:b.y,w:b.width,h:b.height,sw:e.scrollWidth,cw:e.clientWidth};});
      let tumpuk=0; for(let i=0;i<labs.length;i++)for(let j=i+1;j<labs.length;j++){const a=labs[i],b=labs[j];const ox=Math.min(a.x+a.w,b.x+b.w)-Math.max(a.x,b.x),oy=Math.min(a.y+a.h,b.y+b.h)-Math.max(a.y,b.y);if(ox>1&&oy>1)tumpuk++;}
      return { route: r, overflow: document.documentElement.scrollWidth - window.innerWidth,
      rootPx: getComputedStyle(document.documentElement).fontSize, navLabel: labs, navTumpuk: tumpuk }; }, route));
    if (route === 'beranda') await shot(page, '390-zoom-teks200-beranda-terang');
    if (route === 'utility-input') await shot(page, '390-zoom-teks200-utility-input-terang');
    await page.evaluate(() => { document.documentElement.style.fontSize = ''; });
  }
  out.zoom.teksRoot200 = rows;
  // CDP page scale factor 2 (zoom browser sungguhan)
  await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(500);
  const cdp = await ctx.newCDPSession(page);
  await cdp.send('Emulation.setPageScaleFactor', { pageScaleFactor: 2 });
  await page.waitForTimeout(600);
  out.zoom.pageScale2 = await page.evaluate(() => ({ innerWidth: window.innerWidth, visualScale: window.visualViewport?.scale,
    overflow: document.documentElement.scrollWidth - window.innerWidth }));
  await shot(page, '390-zoom-browser200-beranda-terang');
  await cdp.send('Emulation.setPageScaleFactor', { pageScaleFactor: 1 });
  await ctx.close();
  // viewport 195 = 390 pada zoom 200% (reflow ekstrem), gelap+terang beranda
  for (const dark of [false, true]) {
    const r2 = await loginPage('administrator', adminUiPw, 195, 700, dark);
    const rows2 = [];
    for (const route of ['beranda','utility-input','sparepart-pakai','laporan']) {
      await r2.page.evaluate(r => { location.hash = '#' + r; }, route); await r2.page.waitForTimeout(420);
      rows2.push(await r2.page.evaluate(r => ({ route: r, overflow: document.documentElement.scrollWidth - window.innerWidth }), route));
    }
    out.zoom['viewport195-' + (dark ? 'gelap' : 'terang')] = rows2;
    await r2.page.evaluate(() => { location.hash = '#beranda'; }); await r2.page.waitForTimeout(500);
    await shot(r2.page, '195-setara-zoom200-beranda-' + (dark ? 'gelap' : 'terang'));
    await r2.ctx.close();
  }
}

// ---------- reduced motion ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2, 390, 844, false, { reducedMotion: 'reduce' });
  out.motion.reduced = await page.evaluate(() => {
    const els = [...document.querySelectorAll('.screen.active *, #bottomNav *')].slice(0, 400);
    let maxTrans = 0, maxAnim = 0, contoh = '';
    for (const e of els) { const cs = getComputedStyle(e);
      const t = parseFloat(cs.transitionDuration) || 0, a = parseFloat(cs.animationDuration) || 0;
      if (t > maxTrans) { maxTrans = t; contoh = e.className; } maxAnim = Math.max(maxAnim, a); }
    return { maxTransitionDetik: maxTrans, maxAnimationDetik: maxAnim, contoh,
      mediaReduce: matchMedia('(prefers-reduced-motion: reduce)').matches };
  });
  await ctx.close();
}


// ---------- TAMBAHAN penilaian ulang: fokus gelap nyata + trap sheet + popover ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2, 390, 844, true);
  await page.evaluate(() => { document.activeElement?.blur(); window.scrollTo(0,0); });
  const seq = [];
  for (let i = 0; i < 30; i++) {
    await page.keyboard.press('Tab'); await page.waitForTimeout(90);
    const st = await page.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return null;
      const cs = getComputedStyle(e);
      const parse = c => { const m = String(c).match(/[\d.]+/g); return m ? {r:+m[0],g:+m[1],b:+m[2],a:m[3]===undefined?1:+m[3]} : null; };
      const over=(f,b)=>({r:f.r*f.a+b.r*(1-f.a),g:f.g*f.a+b.g*(1-f.a),b:f.b*f.a+b.b*(1-f.a),a:1});
      const lum=c=>{const f=v=>{v/=255;return v<=0.03928?v/12.92:Math.pow((v+0.055)/1.055,2.4);};return .2126*f(c.r)+.7152*f(c.g)+.0722*f(c.b);};
      const ratio=(a,b)=>{const x=lum(a),y=lum(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);};
      // latar efektif leluhur (di luar elemen) = latar halaman/kartu tempat outline digambar
      let layers=[], a2=e.parentElement;
      while(a2 && a2!==document.documentElement){const bg=parse(getComputedStyle(a2).backgroundColor); if(bg&&bg.a>0){layers.push(bg); if(bg.a>=.999)break;} a2=a2.parentElement;}
      let acc=parse(getComputedStyle(document.body).backgroundColor)||{r:255,g:255,b:255,a:1};
      for(let k=layers.length-1;k>=0;k--) acc=over(layers[k],acc);
      const oc=parse(cs.outlineColor);
      const hex=c=>'#'+[c.r,c.g,c.b].map(v=>Math.round(v).toString(16).padStart(2,'0')).join('').toUpperCase();
      return { el: e.tagName.toLowerCase()+(e.id?'#'+e.id:'')+(typeof e.className==='string'&&e.className?'.'+e.className.trim().split(/\s+/)[0]:''),
        name:(e.getAttribute('aria-label')||e.innerText||'').trim().replace(/\s+/g,' ').slice(0,40),
        outlineStyle: cs.outlineStyle, outlineWidth: cs.outlineWidth, outlineColor: oc?hex(oc):cs.outlineColor,
        bgLuar: hex(acc), rasioOutline: oc?+ratio(over(oc,acc),acc).toFixed(2):null, shadow: cs.boxShadow.slice(0,60) }; });
    if (st) seq.push(st);
  }
  out.keyboard.berandaGelap30Tab = seq;
  await shot(page, '390-beranda-gelap-fokus-keyboard');
  // sheet: expanded, fokus masuk, trap Tab 12x tetap di dalam, Escape kembali
  await page.evaluate(() => { location.hash = '#beranda'; window.scrollTo(0,0); }); await page.waitForTimeout(500);
  await page.focus('#quickBtn'); await page.keyboard.press('Enter'); await page.waitForTimeout(600);
  const trap = [];
  for (let i = 0; i < 12; i++) { await page.keyboard.press('Tab'); await page.waitForTimeout(90);
    trap.push(await page.evaluate(() => { const e=document.activeElement; const d=document.getElementById('sheetWrap');
      return { fokus: e?.id || e?.tagName+':'+(e?.innerText||'').trim().slice(0,25), diDalamDialog: !!(d && e && d.contains(e)) }; })); }
  const sheetState = await page.evaluate(() => ({ expanded: document.getElementById('quickBtn')?.getAttribute('aria-expanded'),
    haspopup: document.getElementById('quickBtn')?.getAttribute('aria-haspopup') }));
  await page.keyboard.press('Escape'); await page.waitForTimeout(500);
  const sheetAfter = await page.evaluate(() => ({ expanded: document.getElementById('quickBtn')?.getAttribute('aria-expanded'),
    fokus: document.activeElement?.id || document.activeElement?.tagName }));
  out.keyboard.sheetTrapGelap = { buka: sheetState, trap12Tab: trap, tutupEscape: sheetAfter };
  // popover topbar: lonceng + tombol lain ber-aria-expanded/haspopup
  out.keyboard.popoverTopbar = await page.evaluate(() =>
    [...document.querySelectorAll('header button, .topbar button, [aria-haspopup]')].filter(e=>e.getBoundingClientRect().height>0)
      .map(e=>({id:e.id||'', name:(e.getAttribute('aria-label')||e.innerText||'').trim().slice(0,35),
        expanded:e.getAttribute('aria-expanded'), haspopup:e.getAttribute('aria-haspopup')})));
  await ctx.close();
}

// ---------- CWV mobile: throttling Lighthouse-ish (CPU 4x, Slow 4G), 3 run ----------
const INIT_CWV = () => {
  window.__cwv = { lcp: null, lcpEl: '', cls: 0, shifts: [], events: [], longtasks: [] };
  try { new PerformanceObserver(l => { for (const e of l.getEntries()) {
    window.__cwv.lcp = e.startTime; window.__cwv.lcpEl = (e.element ? e.element.tagName + '.' + (e.element.className || '') : '') + ' ' + (e.url || ''); } })
    .observe({ type: 'largest-contentful-paint', buffered: true }); } catch {}
  try { new PerformanceObserver(l => { for (const e of l.getEntries()) if (!e.hadRecentInput) {
    window.__cwv.cls += e.value; window.__cwv.shifts.push({ v: +e.value.toFixed(4), t: Math.round(e.startTime), sources: (e.sources||[]).map(s2=>({node: s2.node ? (s2.node.tagName||'')+'.'+(s2.node.className||'')+'#'+(s2.node.id||'') : '?', prev: s2.previousRect, cur: s2.currentRect})).slice(0,5) }); } })
    .observe({ type: 'layout-shift', buffered: true }); } catch {}
  try { new PerformanceObserver(l => { for (const e of l.getEntries())
    window.__cwv.events.push({ name: e.name, duration: Math.round(e.duration), start: Math.round(e.startTime),
      processing: Math.round(e.processingEnd - e.processingStart), inputDelay: Math.round(e.processingStart - e.startTime) }); })
    .observe({ type: 'event', buffered: true, durationThreshold: 16 }); } catch {}
  try { new PerformanceObserver(l => { for (const e of l.getEntries()) window.__cwv.longtasks.push(Math.round(e.duration)); })
    .observe({ type: 'longtask', buffered: true }); } catch {}
};
async function throttle(ctx, page) {
  const cdp = await ctx.newCDPSession(page);
  await cdp.send('Network.enable');
  await cdp.send('Network.emulateNetworkConditions', { offline: false, latency: 150,
    downloadThroughput: 1.6 * 1024 * 1024 / 8, uploadThroughput: 750 * 1024 / 8 });
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 });
  return cdp;
}
const median = a => { const s = [...a].sort((x,y) => x-y); return s[Math.floor(s.length/2)]; };
// login load (belum login, splash dimatikan via sessionStorage agar LCP = konten login; dicatat)
out.cwv.loginRuns = [];
for (let i = 0; i < 3; i++) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true,
    userAgent: 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36' });
  await ctx.addInitScript(INIT_CWV);
  await ctx.addInitScript(() => { try { sessionStorage.setItem('ess-splash', '1'); } catch {} });
  const page = await ctx.newPage();
  await throttle(ctx, page);
  await page.goto(base + '/#beranda', { waitUntil: 'load' });
  await page.waitForSelector('#username', { state: 'visible', timeout: 15000 });
  await page.waitForTimeout(2500);
  const m = await page.evaluate(() => { const nav = performance.getEntriesByType('navigation')[0];
    const fcp = performance.getEntriesByType('paint').find(p => p.name === 'first-contentful-paint');
    return { lcpMs: window.__cwv.lcp ? Math.round(window.__cwv.lcp) : null, lcpEl: window.__cwv.lcpEl.slice(0,80),
      cls: +window.__cwv.cls.toFixed(4), shifts: window.__cwv.shifts, fcpMs: fcp ? Math.round(fcp.startTime) : null,
      ttfbMs: nav ? Math.round(nav.responseStart - nav.requestStart) : null,
      transferKB: nav ? Math.round(nav.transferSize / 1024) : null,
      resourceCount: performance.getEntriesByType('resource').length, resources: performance.getEntriesByType('resource').map(r=>({name:r.name.split('/').pop().slice(0,40), kb: Math.round((r.transferSize||0)/1024), durMs: Math.round(r.duration)})) }; });
  out.cwv.loginRuns.push(m); console.log('# CWV login run', i+1, JSON.stringify(m));
  await ctx.close();
}
// beranda reload sesudah login (sesi localStorage dipertahankan) + interaksi INP-proxy
out.cwv.berandaRuns = []; out.cwv.interaksi = [];
for (let i = 0; i < 3; i++) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true,
    userAgent: 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36' });
  await ctx.addInitScript(INIT_CWV);
  await ctx.addInitScript(() => { try { sessionStorage.setItem('ess-splash', '1'); } catch {} });
  const page = await ctx.newPage();
  await page.goto(base + '/#beranda'); await page.reload();
  await page.waitForSelector('#username', { state: 'visible' });
  await page.fill('#username', '920101'); await page.fill('#pass', USER_PW2); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi'); await page.waitForTimeout(600);
  await throttle(ctx, page);
  await page.reload({ waitUntil: 'load' });
  await page.waitForSelector('#kpiRow .kpi', { timeout: 15000 }); await page.waitForTimeout(2500);
  const m = await page.evaluate(() => { const nav = performance.getEntriesByType('navigation')[0];
    const fcp = performance.getEntriesByType('paint').find(p => p.name === 'first-contentful-paint');
    return { lcpMs: window.__cwv.lcp ? Math.round(window.__cwv.lcp) : null, lcpEl: window.__cwv.lcpEl.slice(0,80),
      cls: +window.__cwv.cls.toFixed(4), shifts: window.__cwv.shifts, fcpMs: fcp ? Math.round(fcp.startTime) : null,
      ttfbMs: nav ? Math.round(nav.responseStart - nav.requestStart) : null,
      transferKB: nav ? Math.round(nav.transferSize / 1024) : null }; });
  out.cwv.berandaRuns.push(m); console.log('# CWV beranda run', i+1, JSON.stringify(m));
  if (i === 0) {
    // interaksi: ganti periode, buka lonceng, nav ke monitoring, kembali — Event Timing
    const t0 = Date.now();
    await page.tap('#utilPeriod [data-period="month"]').catch(async () => page.click('#utilPeriod [data-period="month"]'));
    await page.waitForTimeout(700);
    await page.tap('#bellBtn').catch(async () => page.click('#bellBtn')); await page.waitForTimeout(700);
    await page.keyboard.press('Escape'); await page.waitForTimeout(400);
    await page.evaluate(() => { location.hash = '#monitoring'; }); await page.waitForTimeout(900);
    const ev = await page.evaluate(() => ({ events: window.__cwv.events, longtasks: window.__cwv.longtasks, cls: +window.__cwv.cls.toFixed(4) }));
    out.cwv.interaksi = { durasiSkenarioMs: Date.now() - t0, ...ev,
      eventTerlama: ev.events.length ? Math.max(...ev.events.map(e => e.duration)) : null };
    console.log('# CWV interaksi', JSON.stringify(out.cwv.interaksi).slice(0, 600));
  }
  await ctx.close();
}
out.cwv.ringkas = {
  kondisi: 'Chromium headless, viewport 390x844 isMobile+touch, CPU throttling 4x (CDP), jaringan Slow 4G emulasi CDP (latency 150ms, down 1,6 Mbps, up 750 Kbps), splash dimatikan (ess-splash=1), server staging lokal 127.0.0.1 (TTFB lokal, bukan internet)',
  loginLcpMedianMs: median(out.cwv.loginRuns.map(r => r.lcpMs)), loginClsMedian: median(out.cwv.loginRuns.map(r => r.cls)),
  berandaLcpMedianMs: median(out.cwv.berandaRuns.map(r => r.lcpMs)), berandaClsMedian: median(out.cwv.berandaRuns.map(r => r.cls)),
  inp: 'TIDAK terukur sebagai INP lapangan (butuh data pengguna nyata/CrUX p75); proxy lab = Event Timing duration terlama pada skenario ketuk di atas',
};

fs.writeFileSync(path.join(HERE, 'gerbang5-a11y-ulang-results.json'), JSON.stringify(out, null, 2));
console.log('# selesai, shots:', out.shots.join(', '));
await browser.close();
proc.kill('SIGKILL');
