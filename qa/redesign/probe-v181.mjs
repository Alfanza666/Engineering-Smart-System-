// Probe QA ESS v1.8.1 (Hana/Reality Checker) — gerbang sesudah gerbang-akhir-hana.md.
// Menguji yang probe v1.8.0 lewatkan: clipping INTERNAL per elemen (bukan cuma
// scrollWidth dokumen), angka Rp/POC pecah di tengah token, label grafik
// tumpang tindih (bounding box), chip ikon modul tidak semua biru sama, dan
// regresi logika (meter mundur, POC negatif, notifikasi per role, kebasian).
//
// Cara jalan:
//   Staging lokal (penuh, termasuk POST validasi):
//     python3 seed-staging.py /tmp/ess-v181/data.json
//     PORT=3210 ESS_DATA=/tmp/ess-v181/data.json <biner-ess> &
//     node probe-v181.mjs                     # ESS_BASE default http://127.0.0.1:3210
//   Live / non-localhost (READ-ONLY, tanpa login data nyata):
//     ESS_BASE=https://ess.alfanza.my.id node probe-v181.mjs
//     -> hanya cek tanpa login (token chip terender, proxy CSS tabel, clipping
//        halaman login); cek login/logika di-SKIP, bukan dianggap PASS.
//        Login ke non-localhost hanya bila ESS_ALLOW_LOGIN=1 + ESS_USER/ESS_PASS
//        akun QA eksplisit; POST mutasi tetap DITOLAK di non-localhost.
// Env lain: ESS_WIDTHS=320,360,390,540 ESS_ROUTES=a,b ESS_UI_USER=administrator
//   ESS_SPOT=0 / ESS_LOGIC=0 hanya untuk run terarah (gerbang akhir: keduanya on)
//   ESS_MIN_CHIP_COLORS=4 ESS_NOTIF_EXPECT=invariant ESS_SHOTS=/tmp/shots
//   ESS_OUT=/tmp/hasil.json ESS_CHROMIUM=/path/chrome ESS_PW_MODULE=/path/playwright-core
// Exit: 0 hijau penuh, 1 ada FAIL (RED), 2 tidak bisa jalan, 3 hijau tapi
// tidak lengkap (ada SKIP read-only) — jangan sertifikasi dari exit 3.
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const BASE = (process.env.ESS_BASE || 'http://127.0.0.1:3210').replace(/\/$/, '');
const host = new URL(BASE).hostname;
const isLocal = ['127.0.0.1', 'localhost', '::1'].includes(host);
const READONLY = !isLocal || process.env.ESS_READONLY === '1';
const WIDTHS = (process.env.ESS_WIDTHS || '320,360,390,540').split(',').map(Number);
const UI_USER = process.env.ESS_UI_USER || 'administrator';
const PASS_FROM_ENV = !!process.env.ESS_PASS;
// Kata sandi seed staging (sudah ada di seed-staging.py/probe.mjs); hanya
// dipakai default di localhost, tidak pernah dicoba ke live.
const PW = process.env.ESS_PASS || 'StagingEss2026!';
const MIN_CHIP_COLORS = Number(process.env.ESS_MIN_CHIP_COLORS || 4);
const ROUTE_WAIT = Number(process.env.ESS_ROUTE_WAIT || 350);
const ALL_ROUTES = ['beranda', 'monitoring-utility', 'monitoring-sparepart',
  'utility-input', 'utility-riwayat', 'poc', 'poc-riwayat', 'sparepart',
  'sparepart-input', 'sparepart-penyesuaian', 'riwayat-barang-masuk',
  'sparepart-pakai', 'sparepart-riwayat', 'peringatan', 'laporan',
  'laporan-utility', 'laporan-poc', 'laporan-sparepart', 'kalibrasi',
  'pengguna', 'pengguna-baru', 'pengguna-impor', 'import', 'pengaturan',
  'pengaturan-meter', 'pengaturan-anggaran', 'pengaturan-tarif', 'audit',
  'tidak-ditemukan'];
const ROUTES = process.env.ESS_ROUTES ? process.env.ESS_ROUTES.split(',') : ALL_ROUTES;
const SPOT_ROUTES = ['beranda', 'monitoring-utility', 'laporan',
  'laporan-utility', 'laporan-poc', 'laporan-sparepart'];
const CHIP_TOKENS = ['listrik', 'air', 'gas', 'solar', 'util', 'tunggu',
  'stok', 'poc', 'warn', 'kritis', 'ok', 'netral'];

const results = [], jsErrors = [];
let incomplete = false;
function check(name, ok, detail = '') {
  results.push({ name, status: ok ? 'PASS' : 'FAIL', detail });
  console.log(ok ? 'PASS' : 'FAIL', name, detail);
}
function skip(name, why) {
  incomplete = true;
  results.push({ name, status: 'SKIP', detail: why });
  console.log('SKIP', name, why);
}
function info(msg) { console.log('INFO', msg); }

// ---------- fungsi ukur di browser (mandiri, tanpa closure) ----------
// Clipping internal: elemen terlihat yang isinya terpotong overflow hidden/clip
// atau meluber keluar viewport. Kontainer scroll yang disengaja (overflow
// auto/scroll, mis. .segnav) dan field form bukan clipping.
function measureClipping(rootSel) {
  const root = document.querySelector(rootSel) || document.body;
  const scopes = [root, document.querySelector('.topbar'),
    document.getElementById('bottomNav')].filter(Boolean);
  const out = [], seen = new Set();
  const label = el => (el.tagName.toLowerCase() +
    (el.id ? '#' + el.id : '') +
    (el.className && typeof el.className === 'string'
      ? '.' + el.className.trim().split(/\s+/).slice(0, 3).join('.') : '') +
    ' "' + (el.innerText || el.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 42) + '"');
  for (const scope of scopes) {
    for (const el of [scope, ...scope.querySelectorAll('*')]) {
      if (seen.has(el) || el.namespaceURI.includes('svg')) continue;
      seen.add(el);
      if (['INPUT', 'TEXTAREA', 'SELECT', 'OPTION', 'SCRIPT', 'STYLE'].includes(el.tagName)) continue;
      if (el.closest('.segnav')) continue; // pil filter: scroll horizontal disengaja
      const cs = getComputedStyle(el), r = el.getBoundingClientRect();
      if (cs.display === 'none' || cs.visibility === 'hidden' || r.width === 0 || r.height === 0) continue;
      const numeric = /Rp\s?\d|\d{1,3}(?:\.\d{3})+/.test(el.innerText || '');
      if (el.scrollWidth > el.clientWidth + 1 && ['hidden', 'clip'].includes(cs.overflowX) &&
          !(cs.textOverflow === 'ellipsis' && !numeric)) {
        out.push({ kind: 'clip-x', el: label(el), scrollW: el.scrollWidth, clientW: el.clientWidth });
      } else if (r.right > innerWidth + 1 && r.left < innerWidth && cs.position !== 'fixed') {
        out.push({ kind: 'luber-viewport', el: label(el), right: Math.round(r.right), innerW: innerWidth });
      }
      if (el.scrollHeight > el.clientHeight + 1 && ['hidden', 'clip'].includes(cs.overflowY) &&
          cs.webkitLineClamp === 'none' && el !== root) {
        out.push({ kind: 'clip-y', el: label(el), scrollH: el.scrollHeight, clientH: el.clientHeight });
      }
    }
  }
  return out.slice(0, 40);
}
// Angka pecah tengah token: Range atas token Rp…/ribuan; >1 baris = pecah.
// Plus kata pada label UI pendek (th, tombol/nav, pil, judul) yang pecah
// tengah kata, mis. "(PCS)" atau "Monitorin/g" di nav bawah 320px.
function measureNumericSplit(rootSel) {
  const root = document.querySelector(rootSel) || document.body;
  const scopes = [root, document.getElementById('bottomNav')].filter(Boolean);
  const out = [], seenNode = new Set();
  const NUM = /Rp\s?\d[\d.]*(?:,\d+)?|\d{1,3}(?:\.\d{3})+(?:,\d+)?/g;
  for (const scope of scopes) {
  const walker = document.createTreeWalker(scope, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    if (seenNode.has(node)) continue;
    seenNode.add(node);
    const parent = node.parentElement;
    if (!parent || parent.namespaceURI.includes('svg')) continue;
    if (['SCRIPT', 'STYLE', 'TEXTAREA'].includes(parent.tagName)) continue;
    const pr = parent.getBoundingClientRect();
    if (pr.width === 0 || pr.height === 0) continue;
    const text = node.nodeValue, inTh = !!parent.closest('th');
    const inLabel = inTh || !!parent.closest(
      'button, .pill, label, h1, h2, h3, .kpi-label, .hero-label');
    const tokens = [], seenTok = new Set();
    const add = (idx, tok) => {
      const k = idx + ':' + tok;
      if (!seenTok.has(k)) { seenTok.add(k); tokens.push([idx, tok]); }
    };
    for (const m of text.matchAll(NUM)) add(m.index, m[0]);
    if (inLabel) for (const m of text.matchAll(/\S{4,}/g)) add(m.index, m[0]);
    for (const [idx, tok] of tokens) {
      const range = document.createRange();
      range.setStart(node, idx); range.setEnd(node, idx + tok.length);
      const tops = [...range.getClientRects()].filter(r => r.width > 0)
        .map(r => Math.round(r.top));
      const lines = new Set(tops.filter((t, i) => i === 0 || Math.abs(t - tops[0]) > 3)).size;
      if (tops.length > 1 && lines > 1) {
        out.push({ token: tok, inTh, context: (parent.innerText || '').trim().replace(/\s+/g, ' ').slice(0, 60) });
      }
    }
  }
  }
  return out.slice(0, 40);
}
// Label grafik: bounding box teks SVG tidak boleh tumpang tindih / keluar SVG.
function measureChartLabels(rootSel) {
  const root = document.querySelector(rootSel) || document.body;
  const pairs = [], outside = [];
  let charts = 0, labels = 0;
  for (const svg of root.querySelectorAll('svg')) {
    const texts = [...svg.querySelectorAll('text')].filter(t => t.textContent.trim());
    if (!texts.length) continue;
    charts++;
    const sr = svg.getBoundingClientRect();
    const boxes = texts.map(t => ({ t: t.textContent.trim(), r: t.getBoundingClientRect() }));
    labels += boxes.length;
    for (const b of boxes) {
      if (b.r.left < sr.left - 1.5 || b.r.right > sr.right + 1.5 ||
          b.r.top < sr.top - 1.5 || b.r.bottom > sr.bottom + 1.5) {
        outside.push({ label: b.t, svg: svg.id || svg.getAttribute('data-chart') || 'svg' });
      }
    }
    for (let i = 0; i < boxes.length; i++) for (let j = i + 1; j < boxes.length; j++) {
      const a = boxes[i].r, b = boxes[j].r;
      const ox = Math.min(a.right, b.right) - Math.max(a.left, b.left);
      const oy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
      if (ox > 2 && oy > 2) pairs.push({ a: boxes[i].t, b: boxes[j].t, ox: Math.round(ox), oy: Math.round(oy) });
    }
  }
  return { charts, labels, pairs: pairs.slice(0, 20), outside: outside.slice(0, 20) };
}

// ---------- Playwright ----------
async function loadChromium() {
  const candidates = [process.env.ESS_PW_MODULE, 'playwright-core',
    '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs'].filter(Boolean);
  for (const c of candidates) {
    try { return (await import(c)).chromium; } catch (e) { /* coba berikutnya */ }
  }
  throw new Error('playwright-core tidak ditemukan; set ESS_PW_MODULE');
}
// Chromium tidak membaca env proxy sendiri; teruskan https_proxy/ESS_PROXY
// (ESS_PROXY=off untuk mematikan). Kredensial proxy tidak pernah dicetak.
function proxyOpt() {
  const raw = process.env.ESS_PROXY ?? process.env.https_proxy ?? process.env.HTTPS_PROXY;
  if (!raw || raw === 'off') return undefined;
  try {
    const u = new URL(raw);
    return { server: u.protocol + '//' + u.host,
      username: decodeURIComponent(u.username) || undefined,
      password: decodeURIComponent(u.password) || undefined,
      bypass: '127.0.0.1,localhost,::1' };
  } catch (e) { return undefined; }
}
function chromiumPath() {
  if (process.env.ESS_CHROMIUM) return process.env.ESS_CHROMIUM;
  const dir = path.join(process.env.HOME, '.cache/ms-playwright');
  try {
    const hit = fs.readdirSync(dir).filter(d => d.startsWith('chromium_headless_shell-')).sort().pop();
    if (hit) return path.join(dir, hit, 'chrome-headless-shell-linux64/chrome-headless-shell');
  } catch (e) { /* pakai default Playwright */ }
  return undefined;
}

// ---------- API ----------
async function apiLogin(user) {
  const r = await fetch(BASE + '/api/login', { method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username: user, password: PW }) });
  const j = await r.json().catch(() => null);
  return { status: r.status, token: j && j.token, me: j && (j.me || j.user) };
}
async function api(token, p, method = 'GET', body) {
  const r = await fetch(BASE + p, { method,
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
    body: body ? JSON.stringify(body) : undefined });
  return { status: r.status, j: await r.json().catch(() => null) };
}

async function loginUi(ctx, user) {
  const page = await ctx.newPage();
  page.on('pageerror', e => jsErrors.push(user + ': ' + e));
  page.on('console', m => { if (m.type() === 'error') jsErrors.push(user + ' console: ' + m.text()); });
  page.on('dialog', d => d.accept());
  await page.goto(BASE, { waitUntil: 'networkidle' });
  await page.fill('#username', user);
  await page.fill('#pass', PW);
  await page.click('#loginBtn');
  await page.waitForSelector('[data-screen="beranda"].active', { timeout: 15000 });
  await page.waitForTimeout(900);
  return page;
}
// Muat ulang di lebar baru (grafik tidak terender ulang saat resize) lalu
// pastikan beranda aktif; retry sekali dengan goto bila reload macet.
async function reloadBeranda(page, width) {
  await page.setViewportSize({ width, height: 780 });
  for (let attempt = 0; attempt < 2; attempt++) {
    if (attempt === 0) await page.reload({ waitUntil: 'domcontentloaded' }).catch(() => {});
    else await page.goto(BASE + '/?probe-w=' + width + '#beranda',
      { waitUntil: 'domcontentloaded' }).catch(() => {});
    try {
      await page.waitForFunction(() => {
        const s = document.querySelector('[data-screen="beranda"].active');
        const login = document.getElementById('loginScreen');
        return !!s && (!login || getComputedStyle(login).display === 'none');
      }, null, { timeout: 15000 });
      await page.waitForTimeout(700);
      return;
    } catch (e) { /* coba cara kedua */ }
  }
  const state = await page.evaluate(() => ({ hash: location.hash,
    active: document.querySelector('.screen.active')?.getAttribute('data-screen') }));
  throw new Error('beranda tidak aktif sesudah reload ' + width + 'px: ' + JSON.stringify(state));
}
async function goRoute(page, route) {
  await page.evaluate(r => { location.hash = '#' + r; }, route);
  await page.waitForTimeout(ROUTE_WAIT);
  return page.evaluate(() => {
    const s = document.querySelector('.screen.active');
    return s ? s.getAttribute('data-screen') : '?';
  });
}

const shotsDir = process.env.ESS_SHOTS;
let shotCount = 0;
async function maybeShot(page, name) {
  if (!shotsDir || shotCount >= 12) return;
  fs.mkdirSync(shotsDir, { recursive: true });
  const f = path.join(shotsDir, name.replace(/[^\w.-]+/g, '_') + '.png');
  if (fs.existsSync(f)) return;
  await page.screenshot({ path: f }).catch(() => {});
  shotCount++;
}

// Sapu rute x lebar: agregat per lebar per kategori, contoh pelanggar dicatat.
async function sweep(page, user, routes, widths, tag) {
  const agg = {}; // width -> {clip:[], split:[], chart:[], chartRoutes:0, mismatch:[]}
  for (const w of widths) {
    agg[w] = { clip: [], split: [], chart: [], chartRoutes: 0, mismatch: [] };
    await reloadBeranda(page, w); // grafik terender ulang di lebar ini
    for (const route of routes) {
      const active = await goRoute(page, route);
      if (active !== route) agg[w].mismatch.push(route + '->' + active);
      const clip = await page.evaluate(measureClipping, '.screen.active');
      const split = await page.evaluate(measureNumericSplit, '.screen.active');
      const chart = await page.evaluate(measureChartLabels, '.screen.active');
      if (chart.charts) agg[w].chartRoutes++;
      for (const c of clip) agg[w].clip.push({ route, ...c });
      for (const s of split) agg[w].split.push({ route, ...s });
      for (const p of chart.pairs) agg[w].chart.push({ route, ...p });
      for (const o of chart.outside) agg[w].chart.push({ route, outside: o.label });
      if (clip.length || split.length || chart.pairs.length || chart.outside.length) {
        await maybeShot(page, `${tag}-${user}-${w}-${route}`);
      }
    }
  }
  for (const w of widths) {
    const a = agg[w];
    check(`[${tag} ${user}] clipping internal ${w}px semua rute (${routes.length} rute)`,
      a.clip.length === 0 && a.mismatch.length === 0,
      a.clip.length || a.mismatch.length
        ? `pelanggar=${a.clip.length} mismatch=${a.mismatch.join(',')} contoh=${JSON.stringify(a.clip.slice(0, 4))}`
        : '0 pelanggar');
    check(`[${tag} ${user}] angka tidak pecah tengah ${w}px`,
      a.split.length === 0,
      a.split.length ? `pecah=${a.split.length} contoh=${JSON.stringify(a.split.slice(0, 4))}` : '0 token pecah');
    check(`[${tag} ${user}] label grafik tidak tumpang tindih ${w}px`,
      a.chart.length === 0 && a.chartRoutes > 0,
      a.chart.length ? `tabrakan=${a.chart.length} contoh=${JSON.stringify(a.chart.slice(0, 4))}`
        : `grafik terukur di ${a.chartRoutes} rute, 0 tabrakan`);
  }
  return agg;
}

async function main() {
  info(`BASE=${BASE} mode=${READONLY ? 'READ-ONLY' : 'staging-penuh'} lebar=${WIDTHS.join('/')}`);
  let health;
  try {
    health = await (await fetch(BASE + '/api/health')).json();
  } catch (e) {
    console.error('TIDAK BISA JALAN: /api/health gagal:', e.message);
    process.exit(2);
  }
  info(`health=${JSON.stringify(health)}`);

  const chromium = await loadChromium();
  const browser = await chromium.launch({ executablePath: chromiumPath(), proxy: proxyOpt() });

  // HTML terlayani diambil sekali (GET read-only) untuk proxy CSS + fallback.
  const html = await (await fetch(BASE + '/')).text();
  // Buka halaman tanpa login. Di VM ini Chromium tidak selalu bisa menjangkau
  // host live (tunnel proxy gagal) walau GET Node bisa; untuk non-localhost
  // fallback-nya render HTML hasil GET itu secara lokal (CSS inline satu
  // berkas, jadi token/clipping login tetap terukur) dan dilabeli apa adanya.
  // Di localhost kegagalan goto adalah error keras, tidak ditutupi fallback.
  let unauthMode = 'goto';
  async function openUnauth(ctx, width) {
    const page = await ctx.newPage();
    if (width) await page.setViewportSize({ width, height: 780 });
    if (unauthMode === 'setContent') {
      await page.setContent(html, { waitUntil: 'domcontentloaded' });
      await page.waitForTimeout(400);
      return page;
    }
    try {
      await page.goto(BASE, { waitUntil: 'networkidle', timeout: 20000 });
      return page;
    } catch (e) {
      if (isLocal) throw e;
      unauthMode = 'setContent';
      info('browser tidak menjangkau host live (' + String(e).split('\n')[0].slice(0, 90) +
        '); fallback render lokal HTML live hasil GET');
      await page.close().catch(() => {});
      const fresh = await ctx.newPage();
      if (width) await fresh.setViewportSize({ width, height: 780 });
      await fresh.setContent(html, { waitUntil: 'domcontentloaded' });
      await fresh.waitForTimeout(400);
      return fresh;
    }
  }

  // --- 1. Tanpa login: token chip terender (light+dark) + clipping login ---
  for (const scheme of ['light', 'dark']) {
    const ctx = await browser.newContext({ viewport: { width: 390, height: 780 },
      colorScheme: scheme, timezoneId: 'Asia/Makassar' });
    const page = await openUnauth(ctx);
    const tokens = await page.evaluate(names => {
      const cs = getComputedStyle(document.documentElement), out = {};
      for (const n of names) out[n] = cs.getPropertyValue('--chip-' + n).trim().toLowerCase();
      return out;
    }, CHIP_TOKENS);
    const distinct = new Set(Object.values(tokens).filter(Boolean));
    check(`chip ikon modul tidak semua sama (${scheme}, token terender)`,
      distinct.size >= MIN_CHIP_COLORS,
      `warna chip berbeda=${distinct.size}/${CHIP_TOKENS.length} (min ${MIN_CHIP_COLORS}) nilai=${[...distinct].join(' ')}`);
    await ctx.close();
  }
  {
    const ctx = await browser.newContext({ viewport: { width: WIDTHS[0], height: 780 },
      timezoneId: 'Asia/Makassar' });
    for (const w of WIDTHS) {
      const page = await openUnauth(ctx, w);
      await page.waitForTimeout(300);
      const clip = await page.evaluate(measureClipping, '#loginScreen');
      const split = await page.evaluate(measureNumericSplit, '#loginScreen');
      check(`clipping halaman login ${w}px`, clip.length === 0 && split.length === 0,
        clip.length || split.length ? JSON.stringify([...clip, ...split].slice(0, 4)) : '0 pelanggar');
      await page.close();
    }
    await ctx.close();
  }
  // Proxy CSS tabel hanya menentukan bila pengukuran login tidak tersedia:
  // overflow-wrap:anywhere pada sel laporan = angka Rp boleh pecah tengah
  // (akar temuan gerbang Hana). Bila login tersedia, ukuran nyata yang bicara.
  const anywhere = /table\.rep[^{]*\{[^}]*overflow-wrap:\s*anywhere/.test(html);

  const mayLogin = isLocal || (process.env.ESS_ALLOW_LOGIN === '1' && PASS_FROM_ENV);
  if (!mayLogin) {
    check('sel laporan tidak mengizinkan angka pecah tengah (proxy CSS, tanpa login)',
      !anywhere, anywhere
        ? 'table.rep overflow-wrap:anywhere masih ada di CSS terlayani'
        : 'overflow-wrap:anywhere tidak ada pada table.rep');
    skip('clipping/angka/grafik/ikon semua rute (login)',
      'non-localhost tanpa ESS_ALLOW_LOGIN=1 + akun QA eksplisit; tidak login data nyata');
    skip('regresi logika (meter mundur/POC negatif/notifikasi/kebasian)',
      'read-only non-localhost; POST validasi tidak dikirim ke live');
  } else {
    info(`proxy CSS table.rep overflow-wrap:anywhere=${anywhere} (info; ukuran nyata menentukan)`);

    // --- 2. Regresi logika (POST hanya localhost) ---
    if (!isLocal) {
      skip('regresi logika POST (meter mundur/POC negatif)',
        'mutasi ditolak di non-localhost walau login QA diizinkan');
    } else if (process.env.ESS_LOGIC === '0') {
      skip('regresi logika', 'ESS_LOGIC=0 (run terarah, bukan gerbang akhir)');
    } else {
      const expectRaw = process.env.ESS_NOTIF_EXPECT ||
        'administrator:1000,1001:1000,1002:998,1003:998,1004:994,1005:1000';
      const expect = expectRaw === 'invariant' ? {} : Object.fromEntries(
        expectRaw.split(',').map(s => { const [u, n] = s.split(':'); return [u, Number(n)]; }));
      for (const u of ['administrator', '1001', '1002', '1003', '1004', '1005']) {
        const { token } = await apiLogin(u);
        const r = token && await api(token, '/api/notifications');
        const count = r && r.j && r.j.count;
        const items = r && r.j && Array.isArray(r.j.items) ? r.j.items.length : null;
        const exactOk = expect[u] === undefined || count === expect[u];
        check(`notifikasi per role ${u}`, !!token && exactOk && count === items,
          `count=${count} items=${items}${expect[u] !== undefined ? ' harap=' + expect[u] : ''}`);
      }
      const { token } = await apiLogin('1001');
      const fresh = await api(token, '/api/data-freshness');
      check('kebasian tampil (API stale)', JSON.stringify(fresh.j).includes('stale'),
        JSON.stringify(fresh.j).slice(0, 160));
      const today = new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
      const mundur = await api(token, '/api/utility/batch', 'POST',
        { date: today, readings: [{ meter_id: 5, value: 1 }] });
      check('meter mundur ditolak', mundur.status >= 400,
        `status=${mundur.status} ${JSON.stringify(mundur.j).slice(0, 140)}`);
      const pocNeg = await api(token, '/api/poc', 'POST', { date: today, pcs: -5 });
      check('POC negatif ditolak', pocNeg.status >= 400, `status=${pocNeg.status}`);
    }

    // --- 3. Sapu UI login: semua rute x semua lebar (admin) ---
    const ctx = await browser.newContext({ viewport: { width: 390, height: 780 },
      timezoneId: 'Asia/Makassar' });
    let page;
    try {
      page = await loginUi(ctx, UI_USER);
    } catch (e) {
      console.error(`TIDAK BISA JALAN: login UI ${UI_USER} gagal:`, e.message.split('\n')[0]);
      await browser.close();
      process.exit(2);
    }
    await sweep(page, UI_USER, ROUTES, WIDTHS, 'utama');

    // Ikon modul di sheet Semua modul: warna chip + keunikan glyph.
    await reloadBeranda(page, 390);
    await page.click('#moreBtn');
    await page.waitForTimeout(500);
    const mods = await page.evaluate(() =>
      [...document.querySelectorAll('#sheetWrap .modrow[data-mod]')].map(m => {
        const c = m.querySelector('.kpi-ic'), cs = c && getComputedStyle(c);
        return { mod: m.getAttribute('data-mod'),
          bg: cs && cs.backgroundColor, fg: cs && cs.color,
          glyph: c ? c.innerHTML.replace(/\s+/g, ' ') : '' };
      }));
    const chipColors = new Set(mods.map(m => m.bg + '|' + m.fg));
    check('chip ikon modul tidak semua biru sama (sheet Semua modul)',
      mods.length > 0 && chipColors.size >= MIN_CHIP_COLORS,
      `modul=${mods.length} kombinasi chip berbeda=${chipColors.size} (min ${MIN_CHIP_COLORS})`);
    const glyphCount = {};
    for (const m of mods) glyphCount[m.glyph] = (glyphCount[m.glyph] || 0) + 1;
    const maxGlyph = Math.max(0, ...Object.values(glyphCount));
    const dupMods = mods.filter(m => glyphCount[m.glyph] > 2).map(m => m.mod);
    check('glyph ikon modul unik (maks 2 modul per glyph)',
      mods.length > 0 && maxGlyph <= 2,
      `glyph berbeda=${Object.keys(glyphCount).length}/${mods.length} maks per glyph=${maxGlyph}` +
      (dupMods.length ? ' duplikat=' + dupMods.join(',') : ''));
    await page.keyboard.press('Escape');
    await ctx.close();

    // --- 4. Spot role angka besar (Management/operator) + kebasian UI ---
    if (isLocal && process.env.ESS_SPOT === '0') {
      skip('spot role + kebasian UI', 'ESS_SPOT=0 (run terarah, bukan gerbang akhir)');
    } else if (isLocal) {
      for (const u of ['1005', '1001']) {
        if (u === UI_USER) continue;
        const c2 = await browser.newContext({ viewport: { width: 360, height: 780 },
          timezoneId: 'Asia/Makassar' });
        const p2 = await loginUi(c2, u);
        await sweep(p2, u, SPOT_ROUTES, WIDTHS.filter(w => w <= 390), 'spot');
        if (u === '1001') {
          await goRoute(p2, 'beranda');
          const txt = await p2.locator('[data-screen="beranda"]').innerText();
          await goRoute(p2, 'monitoring-utility');
          const txt2 = await p2.locator('[data-screen="monitoring-utility"]').innerText();
          check('kebasian tampil (UI operator)',
            /terlambat|Belum lengkap/.test(txt) && /Data terakhir|terlambat|Belum/.test(txt2),
            (txt.split('\n').slice(0, 6).join('|') + ' // ' +
             txt2.split('\n').slice(0, 6).join('|')).slice(0, 220));
        }
        await c2.close();
      }
    } else {
      skip('spot role + kebasian UI', 'akun multi-role hanya staging lokal');
    }
    check('tanpa error JS selama sapu', jsErrors.length === 0,
      jsErrors.slice(0, 5).join(' | ') || '0 error');
  }

  await browser.close();
  const fail = results.filter(r => r.status === 'FAIL');
  const pass = results.filter(r => r.status === 'PASS');
  const out = process.env.ESS_OUT ||
    path.join(path.dirname(fileURLToPath(import.meta.url)), 'probe-v181-results.json');
  fs.writeFileSync(out, JSON.stringify({ base: BASE, readonly: READONLY, unauthMode,
    health, total: results.length, pass: pass.length, fail: fail.length,
    skip: results.length - pass.length - fail.length, results, jsErrors }, null, 1));
  console.log(`\nPROBE-V181 ${pass.length} PASS, ${fail.length} FAIL, ` +
    `${results.length - pass.length - fail.length} SKIP dari ${results.length} cek -> ${out}`);
  if (fail.length) { console.log('VERDICT: RED (NEEDS WORK)'); process.exit(1); }
  if (incomplete) { console.log('VERDICT: HIJAU TIDAK LENGKAP (exit 3, jangan sertifikasi)'); process.exit(3); }
  console.log('VERDICT: GREEN penuh');
  process.exit(0);
}
main().catch(e => { console.error('TIDAK BISA JALAN:', e); process.exit(2); });
