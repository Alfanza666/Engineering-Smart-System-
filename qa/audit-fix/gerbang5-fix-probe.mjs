// PROBE PERBAIKAN GERBANG 5 — ESS v1.7.1.
// Clipping internal semua rute x lebar x tema, Input Utility format
// Indonesia, ikon/caption/WBP, KPI/antrean, a11y (kontras gelap, teks
// 200%, sheet/lonceng, error), CWV lab Slow 4G CPU 4x (metode sama
// dengan gerbang5-probe.mjs). Staging lokal, data QA terpisah.
//   ESS_BIN=$PWD/ess-go-gerbang5 node qa/audit-fix/gerbang5-fix-probe.mjs [--shots]
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const HERE = path.dirname(new URL(import.meta.url).pathname);
const ESS_DIR = path.resolve(HERE, '..', '..');
const BIN = process.env.ESS_BIN || path.join(ESS_DIR, 'ess-go-gerbang5');
const SHOTS = process.argv.includes('--shots');
const SHOT_DIR = path.join(HERE, 'gerbang5-fix-shots');
if (SHOTS) fs.mkdirSync(SHOT_DIR, { recursive: true });
const ADMIN_PW = 'G5FixAdminAwal9!', ADMIN_PW2 = 'G5FixAdminBaru9!';
const USER_PW = 'G5FixUserAwal9!', USER_PW2 = 'G5FixUserBaru9!';
const ROUTES = ['beranda','monitoring','utility-input','utility-riwayat','poc','sparepart',
  'sparepart-input','sparepart-pakai','sparepart-riwayat','peringatan','laporan',
  'kalibrasi','pengguna','import','pengaturan','audit'];
const results = [];
const check = (id, n, ok, d = '') => {
  results.push({ id, n, ok: !!ok, d: String(d).slice(0, 800) });
  console.log(ok ? 'PASS' : 'FAIL', id, n, d ? '— ' + String(d).slice(0, 300) : '');
};
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const prevMonth = d => { const t = new Date(d.slice(0, 7) + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() - 1); return t.toISOString().slice(0, 7); };
const TD = todayWITA(), PM = prevMonth(TD), CM = TD.slice(0, 7);

const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ess-g5fix-'));
const cred = path.join(dir, 'cred.txt');
fs.writeFileSync(cred, 'username: administrator\npassword: ' + ADMIN_PW + '\n', { mode: 0o600 });
const PORT = 3385;
const proc = spawn(BIN, [], { env: { ...process.env, PORT: String(PORT), ESS_DATA: path.join(dir, 'data.json'), ESS_ADMIN_CREDENTIAL_FILE: cred }, stdio: ['ignore', 'pipe', 'pipe'] });
let log = ''; proc.stdout.on('data', b => log += b); proc.stderr.on('data', b => log += b);
const base = 'http://127.0.0.1:' + PORT;
for (let i = 0; i < 80; i++) {
  try { const r = await fetch(base + '/api/health'); if (r.ok) break; } catch {}
  await new Promise(r => setTimeout(r, 250));
}
const health = await (await fetch(base + '/api/health')).json().catch(() => ({}));
console.log('# staging', base, 'versi', health.version, 'data', dir);
check('V-1', 'health versi v1.7.1', health.version === 'v1.7.1', JSON.stringify(health));

// gzip + logo kecil terukur byte
{
  const gz = await fetch(base + '/', { headers: { 'Accept-Encoding': 'gzip' } });
  await gz.arrayBuffer(); // fetch mendekompresi; ukuran kawat dari Content-Length
  const gzLen = Number(gz.headers.get('content-length') || 0);
  const plain = await (await fetch(base + '/', { headers: { 'Accept-Encoding': 'identity' } })).arrayBuffer();
  check('CWV-0a', 'HTML gzip jauh lebih kecil dari polos',
    gz.headers.get('content-encoding') === 'gzip' && gzLen > 0 && gzLen < plain.byteLength / 3,
    'gzip ' + Math.round(gzLen / 1024) + 'KB vs polos ' + Math.round(plain.byteLength / 1024) + 'KB');
  for (const [name, max] of [['logo-login-360.png', 120], ['logo-dark-360.png', 120], ['logo-horizontal-336.png', 90]]) {
    const r = await fetch(base + '/assets/icons/' + name);
    const b = await r.arrayBuffer();
    check('CWV-0b-' + name, 'logo varian tampil <= ' + max + 'KB', r.ok && b.byteLength / 1024 <= max,
      Math.round(b.byteLength / 1024) + 'KB');
  }
}

async function api(token, method, p, body, raw) {
  const r = await fetch(base + p, { method,
    headers: { ...(token ? { Authorization: 'Bearer ' + token } : {}), ...(raw ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : (raw ? body : JSON.stringify(body)) });
  const text = await r.text(); let json = null; try { json = JSON.parse(text); } catch {}
  return { status: r.status, json, text };
}
let adminUiPw = ADMIN_PW;
async function loginFresh(username, pw, pw2) {
  let r = await api(null, 'POST', '/api/login', { username, password: pw });
  if (r.json?.must_change_password) {
    const t = r.json.token;
    await api(t, 'POST', '/api/change-password', { old_password: pw, new_password: pw2 });
    r = await api(null, 'POST', '/api/login', { username, password: pw2 });
    if (username === 'administrator') adminUiPw = pw2;
  }
  return r.json?.token;
}
const adminT = await loginFresh('administrator', ADMIN_PW, ADMIN_PW2);
for (const [username, name, role] of [['920101', 'Operator QA', 'operator'], ['920102', 'Sparepart QA', 'sparepart'], ['920103', 'Manajemen QA', 'management']])
  await api(adminT, 'POST', '/api/users', { username, name, role, password: USER_PW });
const opT = await loginFresh('920101', USER_PW, USER_PW2);
const spT = await loginFresh('920102', USER_PW, USER_PW2);
await loginFresh('920103', USER_PW, USER_PW2);
// seed sama kelas gerbang5: gas+solar+POC berhenti TD-2 (antrean 3 input terlambat)
const batch = (date, readings) => api(opT, 'POST', '/api/utility/batch', { date, time: '08:00', readings });
await batch(shift(TD, -3), [
  { meter_id: 1, value: 100 }, { meter_id: 2, value: 10 }, { meter_id: 3, value: 20 },
  { meter_id: 4, value: 100 }, { meter_id: 5, value: 200 }]);
await batch(shift(TD, -2), [
  { meter_id: 1, value: 108.7 }, { meter_id: 2, value: 11 }, { meter_id: 3, value: 21 },
  { meter_id: 4, value: 101 }, { meter_id: 5, value: 201 }]);
await batch(shift(TD, -1), [{ meter_id: 1, value: 117 }, { meter_id: 4, value: 102 }, { meter_id: 5, value: 202 }]);
await batch(TD, [{ meter_id: 1, value: 126 }, { meter_id: 4, value: 103 }, { meter_id: 5, value: 203 }]);
await api(opT, 'POST', '/api/poc', { date: shift(TD, -3), pcs: 90000, weight: 0.45 });
await api(opT, 'POST', '/api/poc', { date: shift(TD, -2), pcs: 95000, weight: 0.45 });
await api(adminT, 'POST', '/api/import/materials?preview=0',
  'code;name;unit;stock;last_price;reason\r\nGK230077;O-RING VITON;Pcs;0;5000;Stok awal opname QA\r\nQA-MENIPIS;Bearing QA;Pcs;3;20000;Stok awal opname QA\r\nQA-NORMAL;Filter QA;Pcs;50;10000;Stok awal opname QA\r\nQA-THERMO;Thermometer Digital;Pcs;10;75000;Stok awal opname QA\r\n', true);
await api(adminT, 'POST', '/api/import/tools?preview=0',
  'code;name;location;parameter;brand;range;resolution;active\r\nQA-CAL-001;Thermometer Tusuk;Produksi;Suhu;;0~10oC;0,1;aktif\r\nQA-CAL-002;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\nQA-CAL-003;Timer Digital;Produksi;Waktu;;;;aktif\r\n', true);
await api(adminT, 'POST', '/api/import/calibration?preview=0',
  'period;code;name;location;status\r\n' + PM + ';QA-CAL-001;Thermometer Tusuk;Produksi;Terjadwal\r\n' + PM + ';QA-CAL-002;Timbangan Digital;Produksi;Terjadwal\r\n' + CM + ';QA-CAL-003;Timer Digital;Produksi;Terjadwal\r\n', true);
const mats = (await api(adminT, 'GET', '/api/materials')).json;
const normal = mats.find(m => m.code === 'QA-NORMAL');
await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 2, reason: 'Ganti filter line', job_ref: 'WO-QA-1', date: TD });
const iss2 = await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 1, reason: 'Filter cadangan', job_ref: 'WO-QA-2', date: shift(TD, -1) });
if (iss2.json?.id) await api(spT, 'POST', '/api/sparepart/issue/' + iss2.json.id + '/approve', {});

const browser = await chromium.launch();
async function loginPage(username, pw, w = 390, h = 844, dark = false, extra = {}) {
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
  await page.waitForTimeout(500);
  return { ctx, page };
}
const shot = async (page, name) => {
  if (!SHOTS) return;
  await page.screenshot({ path: path.join(SHOT_DIR, name + '.png') });
  console.log('# shot', name);
};

// ---------- 1. clipping internal semua rute x lebar x tema ----------
const CLIP_FN = () => {
  const bad = [];
  const docOverflow = document.documentElement.scrollWidth - document.documentElement.clientWidth;
  const active = document.querySelector('.screen.active');
  const roots = [active, document.querySelector('.topbar'), document.querySelector('.sidebar'),
    document.getElementById('bottomNav')].filter(Boolean);
  const seen = new Set();
  for (const root of roots) {
    const els = root.querySelectorAll('h1,h2,h3,p,span,b,strong,label,button,a,td,th,li,div,section');
    for (const el of els) {
      if (seen.has(el)) continue; seen.add(el);
      const r = el.getBoundingClientRect();
      if (r.width <= 0 || r.height <= 0) continue;
      const cs = getComputedStyle(el);
      if (cs.display === 'none' || cs.visibility === 'hidden') continue;
      if (el.closest('.repwrap,.segnav,.subnav,.combo-list,.sheet,.pop')) continue;
      if (cs.overflowX === 'auto' || cs.overflowX === 'scroll' || cs.overflowX === 'hidden') continue;
      if (cs.textOverflow === 'ellipsis') continue;
      const directText = [...el.childNodes].some(n => n.nodeType === 3 && n.textContent.trim());
      const isBox = /^(SECTION|DIV)$/.test(el.tagName) && /card|kpi|ubox|hero|grid/.test(el.className || '');
      if (!directText && !isBox) continue;
      if (el.scrollWidth > el.clientWidth + 1) {
        bad.push((el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + '.' +
          String(el.className || '').trim().split(/\s+/).slice(0, 2).join('.')) +
          ' cw' + el.clientWidth + '/sw' + el.scrollWidth + ' "' +
          el.textContent.trim().slice(0, 40) + '"');
        if (bad.length >= 6) break;
      }
      if (r.left < -1 || r.right > innerWidth + 1) {
        // elemen di dalam wadah gulir horizontal sah sudah disaring di atas
        bad.push('luar-viewport ' + el.tagName.toLowerCase() + '.' +
          String(el.className || '').trim().split(/\s+/)[0] +
          ' x' + Math.round(r.left) + '..' + Math.round(r.right) + '/' + innerWidth +
          ' "' + el.textContent.trim().slice(0, 30) + '"');
        if (bad.length >= 6) break;
      }
    }
    if (bad.length >= 6) break;
  }
  return { docOverflow, bad };
};
for (const dark of [false, true]) {
  for (const w of [320, 390, 540, 1024, 1280, 1440]) {
    const { ctx, page } = await loginPage('administrator', adminUiPw, w, w >= 1024 ? 900 : 844, dark);
    const fails = [];
    for (const route of [...ROUTES, 'tidak-ada-xyz']) {
      await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
      await page.waitForTimeout(220);
      const m = await page.evaluate(CLIP_FN);
      if (m.docOverflow > 0 || m.bad.length)
        fails.push(route + ' docOv' + m.docOverflow + ' ' + m.bad.join(' ; '));
    }
    check('CLIP-' + (dark ? 'gelap' : 'terang') + '-' + w,
      'nol clipping internal + overflow dokumen 0, 16 rute+404 @' + w + (dark ? ' gelap' : ' terang'),
      fails.length === 0, fails.slice(0, 3).join(' | '));
    if (w === 1280) {
      await page.evaluate(() => { location.hash = '#beranda'; });
      await page.waitForTimeout(400);
      await shot(page, 'desktop1280-beranda' + (dark ? '-gelap' : ''));
    }
    await ctx.close();
  }
}
// sapaan tidak menimpa tanggal, judul Biaya utuh (desktop)
{
  const { ctx, page } = await loginPage('administrator', adminUiPw, 1280, 900, false);
  const m = await page.evaluate(() => {
    const g = document.getElementById('greetTitle'), c = document.getElementById('crumbDate');
    const h = document.querySelector('.costcard h2');
    const gr = g.getBoundingClientRect(), cr = c.getBoundingClientRect();
    return { greetCw: g.clientWidth, greetSw: g.scrollWidth, greetW: Math.round(gr.width),
      tumpang: !(gr.bottom <= cr.top + 1 || cr.bottom <= gr.top + 1),
      biayaCw: h.clientWidth, biayaSw: h.scrollWidth, biayaTxt: h.textContent };
  });
  check('CLIP-sapaan', 'sapaan desktop utuh tidak menimpa tanggal, judul Biaya utuh',
    m.greetSw <= m.greetCw + 1 && m.greetW > 200 && !m.tumpang && m.biayaSw <= m.biayaCw + 1,
    JSON.stringify(m));
  await ctx.close();
}

// ---------- 2-4. Beranda 390: densitas, KPI, ikon, caption, WBP ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2, 390, 844, false);
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.waitForTimeout(300);
  const m = await page.evaluate(() => {
    const txt = s => document.querySelector(s)?.innerText || '';
    const uboxTop = document.querySelector('#uboxList .ubox')?.getBoundingClientRect().top;
    const utilHeadTop = document.querySelector('.utilboxes')?.getBoundingClientRect().top;
    const cap = document.querySelector('.costcap');
    const capLines = cap ? Math.round(cap.getBoundingClientRect().height /
      parseFloat(getComputedStyle(cap).lineHeight)) : 99;
    const tiles = [...document.querySelectorAll('#uboxList .ubox')].map(b => ({
      name: b.querySelector('.ubox-name')?.textContent,
      icon: b.querySelector('svg')?.innerHTML.slice(0, 120),
      text: b.innerText.replace(/\n/g, ' | ') }));
    return {
      antrean: txt('#alertList').replace(/\n/g, ' | ').slice(0, 300),
      kpi: txt('#kpiRow').replace(/\n/g, ' | '),
      uboxTop: Math.round(uboxTop), utilHeadTop: Math.round(utilHeadTop),
      capText: cap?.textContent || '', capLines,
      tiles,
      listrik: tiles.find(t => t.name === 'Listrik')?.text || '',
    };
  });
  console.log('# beranda390', JSON.stringify(m).slice(0, 900));
  check('DENS-1', 'tile utility terlihat di lipatan pertama 390x844 (di atas nav 64px)',
    m.uboxTop < 844 - 64, 'uboxTop=' + m.uboxTop + ' utilCardTop=' + m.utilHeadTop);
  check('KPI-1', 'KPI tidak mengulang antrean (tanpa tile Pemakaian/Stok habis)',
    !/Pemakaian\s*\n?\s*1/.test(m.kpi) && !m.kpi.includes('Stok habis') &&
    m.kpi.includes('utility hari ini') && m.kpi.includes('disetujui'), m.kpi.slice(0, 200));
  const antreanTelat = (m.antrean.match(/(\d+) input terlambat/) || [])[1];
  const kpiTelat = (m.kpi.match(/(\d+) input terlambat/) || [])[1];
  check('KPI-2', 'angka input terlambat KPI = antrean', !!antreanTelat && antreanTelat === kpiTelat,
    'antrean=' + antreanTelat + ' kpi=' + kpiTelat);
  const air = m.tiles.find(t => t.name === 'Air PDAM'), gas = m.tiles.find(t => t.name === 'Gas LPG');
  check('IKON-1', 'ikon Gas LPG (api) berbeda dari Air PDAM (tetes)',
    !!air && !!gas && air.icon !== gas.icon, 'air=' + (air?.icon || '').slice(0, 60) + ' gas=' + (gas?.icon || '').slice(0, 60));
  check('CAP-1', 'caption donut maks 2 baris di bawah ring', m.capLines <= 2 && m.capText.length > 5,
    m.capLines + ' baris: ' + m.capText);
  check('WBP-1', 'sub Listrik WBP/LWBP utuh, bukan W-1.000',
    /WBP/.test(m.listrik) && /LWBP/.test(m.listrik) && !/\bW-\d/.test(m.listrik), m.listrik.slice(0, 160));
  await shot(page, '390-beranda');
  await page.evaluate(() => {
    const el = document.querySelector('.utilboxes');
    window.scrollTo(0, el.getBoundingClientRect().top + window.scrollY - 60);
  });
  await page.waitForTimeout(300);
  await shot(page, '390-beranda-bawah');
  await ctx.close();
}

// ---------- 2. Input Utility ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2, 390, 844, false);
  await page.evaluate(() => { location.hash = '#utility-input'; });
  await page.waitForTimeout(600);
  const m = await page.evaluate((td) => {
    const [y, mo, d] = td.split('-');
    const ud = document.getElementById('udate'), ut = document.getElementById('utime');
    const quick = document.getElementById('quickBtn');
    const mon = document.querySelector('#bottomNav [data-nav="monitoring"]');
    return {
      udateTampil: ud.value, // .value ISO menurut kontrak kode
      udateRaw: ud.getAttribute('value') || ud.defaultValue,
      udateText: (() => { const c = ud.cloneNode(); return null; })(),
      udateDisplay: ud.type === 'text' ? (document.querySelector('#udate')?.value) : '',
      // teks yang benar-benar terlihat operator:
      visibleDate: (() => {
        const desc = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value');
        return desc.get.call(ud);
      })(),
      visibleTime: (() => {
        const desc = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value');
        return desc.get.call(ut);
      })(),
      harap: d + '/' + mo + '/' + y,
      pickBtn: !!document.querySelector('#udate')?.closest('.datewrap')?.querySelector('.pickbtn'),
      quickCurrent: quick?.getAttribute('aria-current'), quickActive: quick?.classList.contains('active'),
      monCurrent: mon?.getAttribute('aria-current'),
      lihatRiwayat: [...document.querySelectorAll('[data-screen="utility-input"] button')]
        .filter(b => b.textContent.trim() === 'Lihat riwayat').length,
      tabRiwayat: [...document.querySelectorAll('[data-screen="utility-input"] .subnav button')]
        .some(b => b.textContent.includes('Riwayat')),
    };
  }, TD);
  check('UTIL-1', 'tanggal tampil format Indonesia dd/mm/yyyy, .value tetap ISO',
    m.visibleDate === m.harap && m.udateTampil === TD, JSON.stringify(m));
  check('UTIL-2', 'jam tampil HH.mm (24 jam), picker tetap ada',
    /^\d{2}\.\d{2}$/.test(m.visibleTime) && m.pickBtn, JSON.stringify(m));
  check('UTIL-3', 'nav aktif Input Utility = tombol tengah Input, bukan Monitoring',
    m.quickCurrent === 'page' && m.quickActive && !m.monCurrent, JSON.stringify(m));
  check('UTIL-4', 'duplikasi Lihat riwayat dihapus, tab Riwayat tetap',
    m.lihatRiwayat === 0 && m.tabRiwayat, JSON.stringify(m));
  // bilah aksi tidak menimpa bantuan di akhir gulir
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
  await page.waitForTimeout(400);
  const overlap = await page.evaluate(() => {
    const bar = document.getElementById('uSticky').getBoundingClientRect();
    const note = document.querySelector('.info-note').getBoundingClientRect();
    const prev = document.getElementById('previewBtn').getBoundingClientRect();
    const nav = document.getElementById('bottomNav').getBoundingClientRect();
    const inter = (a, b) => !(a.bottom <= b.top || b.bottom <= a.top || a.right <= b.left || b.right <= a.left);
    return { barTop: Math.round(bar.top), barBottom: Math.round(bar.bottom),
      noteBottom: Math.round(note.bottom), prevTop: Math.round(prev.top), prevBottom: Math.round(prev.bottom),
      navTop: Math.round(nav.top), noteVsBar: inter(note, bar), prevVsBar: inter(prev, bar),
      prevVsNav: inter(prev, nav) };
  });
  check('UTIL-5', 'bilah aksi tidak menimpa bantuan/pratinjau di akhir gulir',
    !overlap.noteVsBar && !overlap.prevVsBar && !overlap.prevVsNav, JSON.stringify(overlap));
  await shot(page, '390-utility-input-bawah');
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.waitForTimeout(300);
  await shot(page, '390-utility-input');
  // error utility kosong: aria-invalid + describedby + fokus
  await page.evaluate(() => {
    document.querySelectorAll('[data-uinput]').forEach(i => { if (!i.disabled) i.value = ''; });
    window.scrollTo(0, document.documentElement.scrollHeight);
  });
  await page.click('#saveUBtn');
  await page.waitForTimeout(500);
  const err = await page.evaluate(() => {
    const a = document.activeElement;
    return { id: a?.id, invalid: a?.getAttribute('aria-invalid'),
      describedby: a?.getAttribute('aria-describedby'),
      msg: document.getElementById('uMsg')?.textContent };
  });
  check('A11Y-err-util', 'error utility kosong: aria-invalid+describedby+fokus field pertama',
    err.invalid === 'true' && /uMsg/.test(err.describedby || '') && /^u_\d+$/.test(err.id || ''),
    JSON.stringify(err));
  await ctx.close();
}

// ---------- 5. a11y ----------
{
  // kontras gelap Lihat detail + fokus + segmen aktif
  const { ctx, page } = await loginPage('administrator', adminUiPw, 390, 844, true);
  const m = await page.evaluate(() => {
    const parse = c => c.match(/[\d.]+/g).map(Number);
    const lum = c => { const [r, g, b] = parse(c).map(v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); });
      return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
    const ratio = (a, b) => { const x = lum(a), y = lum(b); return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05); };
    const bgOf = el => { let e = el; while (e) { const bg = getComputedStyle(e).backgroundColor;
      if (bg && !/rgba\(0, 0, 0, 0\)|transparent/.test(bg)) return bg; e = e.parentElement; } return 'rgb(255,255,255)'; };
    const link = document.querySelector('.costfoot .link');
    const seg = document.querySelector('#utilPeriod button[aria-pressed="true"]');
    const segWrap = document.getElementById('utilPeriod');
    link.focus();
    const cs = getComputedStyle(link);
    return {
      linkRatio: +ratio(cs.color, bgOf(link)).toFixed(2), linkColor: cs.color,
      focusRatioCard: +ratio(cs.outlineColor, bgOf(link)).toFixed(2),
      focusRatioBg: +ratio(cs.outlineColor, getComputedStyle(document.body).backgroundColor).toFixed(2),
      outline: cs.outlineStyle + ' ' + cs.outlineWidth + ' ' + cs.outlineColor,
      segRatio: +ratio(getComputedStyle(seg).backgroundColor, bgOf(segWrap)).toFixed(2),
      segTextRatio: +ratio(getComputedStyle(seg).color, getComputedStyle(seg).backgroundColor).toFixed(2),
      hariW: Math.round(document.querySelector('#utilPeriod [data-period="today"]').getBoundingClientRect().width),
    };
  });
  check('A11Y-kontras-gelap', 'teks Lihat detail gelap >=4,5', m.linkRatio >= 4.5, JSON.stringify(m));
  check('A11Y-fokus-gelap', 'indikator fokus gelap >=3 terhadap kartu dan latar',
    m.focusRatioCard >= 3 && m.focusRatioBg >= 3, JSON.stringify(m));
  check('A11Y-segmen-gelap', 'batas segmen aktif gelap >=3, teksnya >=4,5, target Hari >=44',
    m.segRatio >= 3 && m.segTextRatio >= 4.5 && m.hariW >= 44, JSON.stringify(m));
  await shot(page, '390-beranda-gelap');
  await ctx.close();
}
{
  // teks root 200%: overflow 0 + nav tidak bertumpuk (semua rute)
  const { ctx, page } = await loginPage('administrator', adminUiPw, 390, 844, false);
  const fails = [];
  for (const route of ROUTES) {
    await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
    await page.waitForTimeout(200);
    const m = await page.evaluate(() => {
      document.documentElement.style.fontSize = '200%';
      const ov = document.documentElement.scrollWidth - document.documentElement.clientWidth;
      const labels = [...document.querySelectorAll('#bottomNav button span')].map(s => s.getBoundingClientRect());
      let tumpang = false;
      for (let i = 0; i < labels.length; i++) for (let j = i + 1; j < labels.length; j++) {
        const a = labels[i], b = labels[j];
        if (!(a.right <= b.left + 1 || b.right <= a.left + 1 || a.bottom <= b.top + 1 || b.bottom <= a.top + 1)) tumpang = true;
      }
      const bad = [];
      if (ov > 0) for (const el of document.querySelectorAll('.screen.active *,.topbar *,#bottomNav *')) {
        const r = el.getBoundingClientRect();
        if (r.width > 0 && (r.right > innerWidth + 1 || r.left < -1))
          bad.push(el.tagName + '.' + String(el.className || '').split(' ')[0] + '#' + (el.id || '') +
            ' x' + Math.round(r.left) + '..' + Math.round(r.right) + ' "' + el.textContent.trim().slice(0, 30) + '"');
        if (bad.length >= 5) break;
      }
      document.documentElement.style.fontSize = '';
      return { ov, tumpang, bad };
    });
    if (m.ov > 0 || m.tumpang) fails.push(route + ' ov' + m.ov + (m.tumpang ? ' nav-tumpang' : '') + ' ' + (m.bad || []).join(' ; '));
  }
  check('A11Y-teks200', 'teks root 200% overflow 0 + label nav tidak bertumpuk, 16 rute',
    fails.length === 0, fails.join(' | '));
  await ctx.close();
}
{
  // sheet + lonceng aria-expanded dan fokus
  const { ctx, page } = await loginPage('920101', USER_PW2, 390, 844, false);
  await page.focus('#quickBtn');
  await page.keyboard.press('Enter');
  await page.waitForTimeout(500);
  let m = await page.evaluate(() => ({
    expanded: document.getElementById('quickBtn').getAttribute('aria-expanded'),
    focusInSheet: !!document.activeElement?.closest('.sheet'),
    focusId: document.activeElement?.className || document.activeElement?.id,
  }));
  check('A11Y-sheet', 'sheet terbuka: aria-expanded true + fokus masuk dialog',
    m.expanded === 'true' && m.focusInSheet, JSON.stringify(m));
  await page.keyboard.press('Escape');
  await page.waitForTimeout(400);
  m = await page.evaluate(() => ({
    expanded: document.getElementById('quickBtn').getAttribute('aria-expanded'),
    focus: document.activeElement?.id,
  }));
  check('A11Y-sheet-tutup', 'sheet Escape: expanded false + fokus kembali pemicu',
    m.expanded === 'false' && m.focus === 'quickBtn', JSON.stringify(m));
  await page.focus('#bellBtn');
  await page.keyboard.press('Enter');
  await page.waitForTimeout(500);
  m = await page.evaluate(() => ({
    expanded: document.getElementById('bellBtn').getAttribute('aria-expanded'),
    haspopup: document.getElementById('bellBtn').getAttribute('aria-haspopup'),
    focusInPop: !!document.activeElement?.closest('#popPanel'),
  }));
  check('A11Y-lonceng', 'lonceng: aria-expanded/haspopup + fokus masuk panel',
    m.expanded === 'true' && !!m.haspopup && m.focusInPop, JSON.stringify(m));
  await page.keyboard.press('Escape');
  await page.waitForTimeout(400);
  m = await page.evaluate(() => ({
    expanded: document.getElementById('bellBtn').getAttribute('aria-expanded'),
    focus: document.activeElement?.id,
  }));
  check('A11Y-lonceng-tutup', 'lonceng Escape: expanded false + fokus kembali',
    m.expanded === 'false' && m.focus === 'bellBtn', JSON.stringify(m));
  await ctx.close();
}
{
  // error login
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } });
  const page = await ctx.newPage();
  await page.goto(base + '/#beranda');
  await page.evaluate(() => sessionStorage.setItem('ess-splash', '1'));
  await page.reload();
  await page.waitForSelector('#username', { state: 'visible' });
  await page.fill('#username', '920101'); await page.fill('#pass', 'salah-total-123');
  await page.click('#loginBtn');
  await page.waitForTimeout(900);
  const m = await page.evaluate(() => ({
    userInvalid: document.getElementById('username').getAttribute('aria-invalid'),
    passInvalid: document.getElementById('pass').getAttribute('aria-invalid'),
    userDesc: document.getElementById('username').getAttribute('aria-describedby'),
    passDesc: document.getElementById('pass').getAttribute('aria-describedby'),
    focus: document.activeElement?.id,
    msg: document.getElementById('loginMsg').textContent,
  }));
  check('A11Y-err-login', 'error login: aria-invalid+describedby kedua field + fokus',
    m.userInvalid === 'true' && m.passInvalid === 'true' &&
    m.userDesc === 'loginMsg' && m.passDesc === 'loginMsg' && !!m.focus && m.focus !== '',
    JSON.stringify(m));
  await shot(page, '390-login-error');
  await ctx.close();
}

// ---------- 6. CWV lab (metode gerbang5-probe) ----------
const INIT_CWV = () => {
  window.__cwv = { lcp: null, lcpEl: '', cls: 0, shifts: [], events: [], longtasks: [] };
  try { new PerformanceObserver(l => { for (const e of l.getEntries()) {
    window.__cwv.lcp = e.startTime;
    window.__cwv.lcpEl = (e.element ? e.element.tagName + '.' + (e.element.className || '') : '') + ' ' + (e.url || ''); } })
    .observe({ type: 'largest-contentful-paint', buffered: true }); } catch {}
  try { new PerformanceObserver(l => { for (const e of l.getEntries()) if (!e.hadRecentInput) {
    window.__cwv.cls += e.value;
    window.__cwv.shifts.push({ v: +e.value.toFixed(4), t: Math.round(e.startTime) }); } })
    .observe({ type: 'layout-shift', buffered: true }); } catch {}
  try { new PerformanceObserver(l => { for (const e of l.getEntries())
    window.__cwv.events.push({ name: e.name, duration: Math.round(e.duration) }); })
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
const median = a => { const s = [...a].sort((x, y) => x - y); return s[Math.floor(s.length / 2)]; };
const cwv = { loginRuns: [], berandaRuns: [], interaksi: null };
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
  const m = await page.evaluate(() => {
    const nav = performance.getEntriesByType('navigation')[0];
    const fcp = performance.getEntriesByType('paint').find(p => p.name === 'first-contentful-paint');
    return { lcpMs: window.__cwv.lcp ? Math.round(window.__cwv.lcp) : null, lcpEl: window.__cwv.lcpEl.slice(0, 90),
      cls: +window.__cwv.cls.toFixed(4), shifts: window.__cwv.shifts,
      fcpMs: fcp ? Math.round(fcp.startTime) : null,
      transferKB: nav ? Math.round(nav.transferSize / 1024) : null,
      resources: performance.getEntriesByType('resource').map(r => ({
        name: r.name.split('/').pop().slice(0, 40), kb: Math.round((r.transferSize || 0) / 1024),
        durMs: Math.round(r.duration) })) };
  });
  cwv.loginRuns.push(m); console.log('# CWV login run', i + 1, JSON.stringify(m));
  await ctx.close();
}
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
  const m = await page.evaluate(() => {
    const nav = performance.getEntriesByType('navigation')[0];
    const fcp = performance.getEntriesByType('paint').find(p => p.name === 'first-contentful-paint');
    return { lcpMs: window.__cwv.lcp ? Math.round(window.__cwv.lcp) : null, lcpEl: window.__cwv.lcpEl.slice(0, 90),
      cls: +window.__cwv.cls.toFixed(4), shifts: window.__cwv.shifts,
      fcpMs: fcp ? Math.round(fcp.startTime) : null,
      transferKB: nav ? Math.round(nav.transferSize / 1024) : null };
  });
  cwv.berandaRuns.push(m); console.log('# CWV beranda run', i + 1, JSON.stringify(m));
  if (i === 0) {
    await page.tap('#utilPeriod [data-period="month"]').catch(async () => page.click('#utilPeriod [data-period="month"]'));
    await page.waitForTimeout(700);
    await page.tap('#bellBtn').catch(async () => page.click('#bellBtn')); await page.waitForTimeout(700);
    await page.keyboard.press('Escape'); await page.waitForTimeout(400);
    await page.evaluate(() => { location.hash = '#monitoring'; }); await page.waitForTimeout(900);
    cwv.interaksi = await page.evaluate(() => ({
      events: window.__cwv.events, longtasks: window.__cwv.longtasks,
      cls: +window.__cwv.cls.toFixed(4),
      eventTerlama: window.__cwv.events.length ? Math.max(...window.__cwv.events.map(e => e.duration)) : null,
      catatan: 'proxy lab Event Timing, BUKAN INP lapangan (butuh CrUX/RUM p75)' }));
    console.log('# CWV interaksi (proxy INP)', JSON.stringify(cwv.interaksi));
  }
  await ctx.close();
}
cwv.loginLcpMedianMs = median(cwv.loginRuns.map(r => r.lcpMs));
cwv.loginClsMedian = median(cwv.loginRuns.map(r => r.cls));
cwv.berandaLcpMedianMs = median(cwv.berandaRuns.map(r => r.lcpMs));
cwv.berandaClsMedian = median(cwv.berandaRuns.map(r => r.cls));
check('CWV-LCP-login', 'LCP login lab Slow4G CPU4x median <=2500ms', cwv.loginLcpMedianMs <= 2500,
  'median ' + cwv.loginLcpMedianMs + 'ms runs ' + cwv.loginRuns.map(r => r.lcpMs).join('/'));
check('CWV-CLS-login', 'CLS login <=0,1', cwv.loginClsMedian <= 0.1, 'median ' + cwv.loginClsMedian);
check('CWV-CLS-beranda', 'CLS Beranda reload sesi tersimpan <=0,1', cwv.berandaClsMedian <= 0.1,
  'median ' + cwv.berandaClsMedian + ' runs ' + cwv.berandaRuns.map(r => r.cls).join('/'));
check('CWV-LCP-beranda', 'LCP Beranda reload lab median <=2500ms', cwv.berandaLcpMedianMs <= 2500,
  'median ' + cwv.berandaLcpMedianMs + 'ms runs ' + cwv.berandaRuns.map(r => r.lcpMs).join('/'));

await browser.close();
proc.kill('SIGKILL');
const pass = results.filter(r => r.ok).length;
console.log('\n=== GERBANG5 FIX PROBE: ' + pass + '/' + results.length + ' PASS ===');
fs.writeFileSync(path.join(HERE, 'gerbang5-fix-results.json'),
  JSON.stringify({ version: health.version, date: TD, pass, total: results.length, results, cwv }, null, 2));
process.exit(pass === results.length ? 0 : 1);
