// PROBE FASE 4 — UI menyeluruh H1/M4/L1/L2/L3 + syarat Gerbang 3.
// Staging lokal sendiri (port 3361), data QA terpisah, tidak menyentuh live.
//   ESS_BIN=$PWD/ess-go-fase4 node qa/audit-fix/fase4-probe.mjs [--shots]
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const HERE = path.dirname(new URL(import.meta.url).pathname);
const ESS_DIR = path.resolve(HERE, '..', '..');
const BIN = process.env.ESS_BIN || path.join(ESS_DIR, 'ess-go-fase4');
const SHOTS = process.argv.includes('--shots');
const SHOT_DIR = path.join(HERE, 'fase4-shots');
if (SHOTS) fs.mkdirSync(SHOT_DIR, { recursive: true });
const ADMIN_PW = 'Fase4AdminAwal9!';
const ADMIN_PW2 = 'Fase4AdminBaru9!';
const USER_PW = 'Fase4UserAwal9!';
const USER_PW2 = 'Fase4UserBaru9!';

const results = [];
const check = (id, n, ok, d = '') => {
  results.push({ id, n, ok: !!ok, d: String(d).slice(0, 500) });
  console.log(ok ? 'PASS' : 'FAIL', id, n, d ? '— ' + String(d).slice(0, 220) : '');
};
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const prevMonth = d => { const t = new Date(d.slice(0, 7) + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() - 1); return t.toISOString().slice(0, 7); };
const TD = todayWITA(), PM = prevMonth(TD), CM = TD.slice(0, 7);

const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ess-fase4-'));
const cred = path.join(dir, 'cred.txt');
fs.writeFileSync(cred, 'username: administrator\npassword: ' + ADMIN_PW + '\n', { mode: 0o600 });
const PORT = 3361;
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
for (const [username, name, role] of [['920101', 'Operator QA', 'operator'], ['920102', 'Sparepart QA', 'sparepart'], ['920103', 'Manajemen QA', 'management']]) {
  const r = await api(adminT, 'POST', '/api/users', { username, name, role, password: USER_PW });
  if (r.status >= 300) console.log('# buat user', username, r.status, r.text.slice(0, 200));
}
const opT = await loginFresh('920101', USER_PW, USER_PW2);
const spT = await loginFresh('920102', USER_PW, USER_PW2);
const mgT = await loginFresh('920103', USER_PW, USER_PW2);

// seed utility parsial: gas+solar berhenti TD-2, POC berhenti TD-2
const batch = (date, readings) => api(opT, 'POST', '/api/utility/batch', { date, time: '08:00', readings });
await batch(shift(TD, -3), [
  { meter_id: 1, value: 100 }, { meter_id: 2, value: 200 }, { meter_id: 3, value: 80 },
  { meter_id: 4, value: 10 }, { meter_id: 5, value: 20 }]);
await batch(shift(TD, -2), [
  { meter_id: 1, value: 108.7 }, { meter_id: 2, value: 320 }, { meter_id: 3, value: 170 },
  { meter_id: 4, value: 11 }, { meter_id: 5, value: 21 }]);
await batch(shift(TD, -1), [
  { meter_id: 1, value: 117 }, { meter_id: 4, value: 12 }, { meter_id: 5, value: 22 }]);
await batch(TD, [
  { meter_id: 1, value: 126 }, { meter_id: 4, value: 13 }, { meter_id: 5, value: 23 }]);
await api(opT, 'POST', '/api/poc', { date: shift(TD, -3), pcs: 90000, weight: 0.45 });
await api(opT, 'POST', '/api/poc', { date: shift(TD, -2), pcs: 95000, weight: 0.45 });

// material: O-RING stok 0, menipis, normal, Thermometer (L2), Cooler1 (L2)
const matsCsv = 'code;name;unit;stock;last_price;reason\r\n'
  + 'GK230077;O-RING VITON;Pcs;0;5000;Stok awal opname QA\r\n'
  + 'QA-MENIPIS;Bearing QA;Pcs;3;20000;Stok awal opname QA\r\n'
  + 'QA-NORMAL;Filter QA;Pcs;50;10000;Stok awal opname QA\r\n'
  + 'QA-THERMO;Thermometer Digital;Pcs;10;75000;Stok awal opname QA\r\n'
  + 'QA-COOLER;Cooler1 Unit;Unit;7;100000;Stok awal opname QA\r\n';
let r = await api(adminT, 'POST', '/api/import/materials?preview=0', matsCsv, true);
console.log('# impor material', r.status, JSON.stringify(r.json).slice(0, 200));
await api(adminT, 'POST', '/api/import/tools?preview=0',
  'code;name;location;parameter;brand;range;resolution;active\r\n'
  + 'QA-CAL-001;Thermometer Tusuk;Produksi;Suhu;;0~10oC;0,1;aktif\r\n'
  + 'QA-CAL-002;Timbangan Digital;Produksi;Berat;;60Kg;0,01;aktif\r\n'
  + 'QA-CAL-003;Timer Digital;Produksi;Waktu;;;;aktif\r\n', true);
await api(adminT, 'POST', '/api/import/calibration?preview=0',
  'period;code;name;location;status\r\n'
  + PM + ';QA-CAL-001;Thermometer Tusuk;Produksi;Terjadwal\r\n'
  + PM + ';QA-CAL-002;Timbangan Digital;Produksi;Terjadwal\r\n'
  + CM + ';QA-CAL-003;Timer Digital;Produksi;Terjadwal\r\n', true);
const mats = (await api(adminT, 'GET', '/api/materials')).json;
const normal = mats.find(m => m.code === 'QA-NORMAL');
const iss1 = await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 2, reason: 'Ganti filter line', job_ref: 'WO-QA-1', date: TD });
const iss2 = await api(opT, 'POST', '/api/sparepart/issue', { material_id: normal.id, qty: 1, reason: 'Filter cadangan', job_ref: 'WO-QA-2', date: shift(TD, -1) });
if (iss2.json?.id) await api(spT, 'POST', '/api/sparepart/issue/' + iss2.json.id + '/approve', {});
console.log('# issue pending', iss1.status, 'approved', iss2.status);

const browser = await chromium.launch();
async function loginPage(username, pw, w = 390, h = 844, dark = false) {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, colorScheme: dark ? 'dark' : 'light' });
  const page = await ctx.newPage();
  page.on('pageerror', e => console.log('# pageerror', String(e).slice(0, 200)));
  await page.goto(base + '/#beranda');
  await page.evaluate(() => { try { sessionStorage.setItem('ess-splash', '1'); } catch {} });
  await page.reload();
  await page.waitForSelector('#username', { state: 'visible', timeout: 8000 });
  await page.fill('#username', username);
  await page.fill('#pass', pw);
  await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 });
  await page.waitForTimeout(600);
  return { ctx, page };
}
const shot = async (page, name) => { if (SHOTS) await page.screenshot({ path: path.join(SHOT_DIR, name + '.png') }); };

// ---------- antrean/badge/panel/peringatan/notifications sama ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2);
  const ui = await page.evaluate(() => {
    const rows = [...document.querySelectorAll('#alertList .alertrow')];
    return {
      bell: document.getElementById('bellDot')?.textContent,
      chip: document.getElementById('alertCount')?.textContent,
      rows: rows.length,
      text: document.getElementById('alertList')?.innerText || '',
      queueTop: (() => { const g = document.getElementById('greetTitle').getBoundingClientRect();
        const a = document.getElementById('alertCard').getBoundingClientRect();
        const k = document.getElementById('kpiRow').getBoundingClientRect();
        return { greetBottom: g.bottom, alertTop: a.top, alertBottom: a.bottom, kpiTop: k.top }; })(),
    };
  });
  const notif = await api(opT, 'GET', '/api/notifications');
  const bellN = parseInt(ui.bell, 10);
  check('Q-1', 'badge lonceng = chip item = /api/notifications count (operator)',
    bellN === notif.json.count && ui.chip === bellN + ' item',
    `bell=${ui.bell} chip=${ui.chip} notif=${notif.json.count} kinds=${notif.json.items.map(i => i.kind).join(',')}`);
  check('Q-2', 'antrean maks 4 baris grup di bawah sapaan, sebelum KPI',
    ui.rows <= 5 && ui.queueTop.alertTop >= ui.queueTop.greetBottom - 4 && ui.queueTop.alertBottom <= ui.queueTop.kpiTop + 4,
    JSON.stringify(ui.queueTop) + ' rows=' + ui.rows);
  check('Q-3', 'antrean memuat kalibrasi terlambat + input terlambat (operator, Gerbang 1)',
    /kalibrasi terlambat/.test(ui.text) && /input terlambat/.test(ui.text), ui.text.replace(/\n/g, ' | ').slice(0, 300));
  await page.click('#bellBtn');
  await page.waitForTimeout(400);
  const panel = await page.evaluate(() => document.getElementById('popPanel')?.innerText || '');
  check('Q-4', 'panel lonceng kepala "{N} item menunggu tindakan" + Lihat semua perhatian',
    panel.includes(bellN + ' item menunggu tindakan') && panel.includes('Lihat semua perhatian'),
    panel.replace(/\n/g, ' | ').slice(0, 250));
  await page.evaluate(() => { location.hash = '#peringatan'; });
  await page.waitForTimeout(500);
  const pageRows = await page.evaluate(() => document.querySelectorAll('#alertPageList .alertrow').length);
  check('Q-5', 'halaman Perlu perhatian semua grup (>= baris Beranda)', pageRows >= ui.rows - 1, 'rows=' + pageRows);
  await shot(page, '390-peringatan');
  await page.evaluate(() => { location.hash = '#beranda'; });
  await page.waitForTimeout(500);
  await shot(page, '390-beranda');
  const tile = await page.evaluate(() => [...document.querySelectorAll('#uboxList .ubox')].map(b => {
    const big = b.querySelector('.ubox-big'), tr = b.querySelector('.utrend');
    const cs = getComputedStyle(tr);
    return { w: b.getBoundingClientRect().width, big: big.innerText.replace(/\n/g, ' '),
      bigH: big.getBoundingClientRect().height, trendH: tr.getBoundingClientRect().height,
      trendLH: parseFloat(cs.lineHeight) || 15, trend: tr.innerText.replace(/\n/g, ' ') };
  }));
  check('T-1', 'tile utility 390: 2 kolom (bukan 4 sebaris), satuan utuh, tren maks 2 baris',
    tile.length === 4 && tile.every(t => t.w > 140) && tile.every(t => t.trendH <= t.trendLH * 2 + 2),
    JSON.stringify(tile).slice(0, 400));
  check('T-2', 'tren kata arah + basis terlihat',
    tile.some(t => /Naik|Turun|Sama|belum ada pembanding/.test(t.trend)) && tile.every(t => /vs /.test(t.trend) || !t.trend),
    tile.map(t => t.trend).join(' ;; '));
  const cost = await page.evaluate(() => document.getElementById('costBody')?.innerText || '');
  check('G-1', 'donut basis permintaan + bulan + catatan bukan anggaran',
    /dari permintaan bulan ini disetujui/.test(cost) && /bukan pemakaian anggaran/.test(cost),
    cost.replace(/\n/g, ' | ').slice(0, 300));
  await ctx.close();
}

// ---------- overflow semua rute x lebar x tema ----------
const ROUTES = ['beranda', 'monitoring', 'utility-input', 'utility-riwayat', 'poc', 'sparepart',
  'sparepart-input', 'sparepart-pakai', 'sparepart-riwayat', 'peringatan', 'laporan',
  'kalibrasi', 'pengguna', 'import', 'pengaturan', 'audit'];
for (const dark of [false, true]) {
  for (const w of [320, 390, 540, 1280]) {
    const { ctx, page } = await loginPage('administrator', adminUiPw, w, 844, dark);
    const bad = [];
    for (const route of ROUTES) {
      await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
      await page.waitForTimeout(350);
      const ov = await page.evaluate(() => ({
        sw: document.documentElement.scrollWidth, iw: window.innerWidth,
        bw: document.body.scrollWidth }));
      if (ov.sw > ov.iw + 1 || ov.bw > ov.iw + 1) bad.push(route + ':' + ov.sw + '/' + ov.bw + '>' + ov.iw);
    }
    await page.evaluate(() => { location.hash = '#rute-acak-xyz'; });
    await page.waitForTimeout(350);
    const ov404 = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    if (ov404 > 1) bad.push('404:' + ov404);
    check('H1-' + (dark ? 'gelap' : 'terang') + '-' + w,
      'overflow horizontal 0 di 16 rute + 404 @' + w + (dark ? ' gelap' : ' terang'),
      bad.length === 0, bad.join(' '));
    if (w === 390) {
      for (const route of ['beranda', 'monitoring', 'utility-input', 'sparepart', 'sparepart-pakai', 'sparepart-riwayat', 'laporan', 'kalibrasi', 'import', 'audit']) {
        await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
        await page.waitForTimeout(450);
        await shot(page, '390-' + (dark ? 'gelap-' : '') + route);
      }
      await page.evaluate(() => { location.hash = '#beranda'; });
      await page.waitForTimeout(400);
      await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
      await page.waitForTimeout(400);
      const nav = await page.evaluate(() => {
        const n = document.getElementById('bottomNav').getBoundingClientRect();
        const label = [...document.querySelectorAll('#bottomNav span')].find(s => s.textContent === 'Input');
        const lr = label?.getBoundingClientRect();
        return { navTop: n.top, navH: n.height, labelBottom: lr?.bottom, vh: window.innerHeight,
          padBottom: parseFloat(getComputedStyle(document.querySelector('main')).paddingBottom) };
      });
      check('L3-nav-' + (dark ? 'gelap' : 'terang'), 'label Input utuh di dalam nav + padding bawah >= nav',
        nav.labelBottom <= nav.vh && nav.padBottom >= nav.navH, JSON.stringify(nav));
      await shot(page, '390-' + (dark ? 'gelap-' : '') + 'beranda-bawah');
    }
    await ctx.close();
  }
}

// ---------- M4 pencarian ----------
{
  const { ctx, page } = await loginPage('920101', USER_PW2);
  await page.evaluate(() => { location.hash = '#sparepart-pakai'; });
  await page.waitForTimeout(500);
  for (const q of ['ORING', 'O-RING', 'o ring', 'GK230077']) {
    await page.fill('#matSearch', q);
    await page.waitForTimeout(400);
    const found = await page.evaluate(() => document.getElementById('matList')?.innerText || '');
    check('M4-' + q, 'combo menemukan O-RING untuk "' + q + '" + chip Stok habis',
      /O-RING/.test(found) && /Stok habis — tersedia 0/.test(found), found.replace(/\n/g, ' | ').slice(0, 200));
  }
  await page.fill('#matSearch', 'ORING');
  await page.waitForTimeout(400);
  await page.click('#matList [data-combo]');
  await page.waitForTimeout(400);
  const warn = await page.evaluate(() => ({
    warn: document.getElementById('matStockWarn')?.innerText || '',
    warnHidden: document.getElementById('matStockWarn')?.hidden,
    reason: document.getElementById('issueBtnReason')?.innerText || '' }));
  check('M4-stok0', 'pilih stok 0 -> kotak peringatan + jalan keluar',
    !warn.warnHidden && /Stok habis — tersedia 0/.test(warn.warn) && /Lihat stok material lain/.test(warn.warn),
    JSON.stringify(warn).slice(0, 300));
  await page.fill('#qty', '1');
  await page.waitForTimeout(300);
  const blocked = await page.evaluate(() => ({
    disabled: document.getElementById('issueBtn')?.disabled,
    reason: document.getElementById('issueBtnReason')?.innerText || '' }));
  check('M4-kirim', 'kirim nonaktif beralasan tertulis + tautan isi alasan',
    blocked.disabled && /nonaktif/.test(blocked.reason) && /Isi alasan persetujuan khusus/.test(blocked.reason),
    JSON.stringify(blocked));
  await page.evaluate(() => { location.hash = '#sparepart'; });
  await page.waitForTimeout(500);
  await page.fill('#stockSearch', 'zzzqqq');
  await page.waitForTimeout(400);
  const empty = await page.evaluate(() => document.getElementById('stockTable')?.innerText || '');
  check('M4-kosong', 'empty kata kunci menyebut q + Hapus pencarian',
    /Tidak ada hasil untuk 'zzzqqq'/.test(empty) && /Hapus pencarian/.test(empty), empty.slice(0, 200));
  await page.click('#stockTable [data-hapus-cari]');
  await page.waitForTimeout(400);
  const restored = await page.evaluate(() => ({
    q: document.getElementById('stockSearch').value,
    focus: document.activeElement?.id,
    rows: document.querySelectorAll('#stockTable .row').length }));
  check('M4-hapus', 'Hapus pencarian kembalikan daftar + fokus', restored.q === '' && restored.focus === 'stockSearch' && restored.rows > 0, JSON.stringify(restored));
  await page.click('#stockFilterSeg [data-sf="habis"]');
  await page.waitForTimeout(400);
  const habisTxt = await page.evaluate(() => document.getElementById('stockTable')?.innerText || '');
  check('M4-filter', 'filter habis hanya stok habis + URL filter=habis',
    /O-RING/.test(habisTxt) && !/Filter QA/.test(habisTxt) && page.url().includes('filter=habis'), habisTxt.slice(0, 200) + ' ' + page.url());
  await page.click('#stockFilterSeg [data-sf="semua"]');
  await page.waitForTimeout(300);
  await page.fill('#stockSearch', 'thermometer');
  await page.waitForTimeout(400);
  const thermo = await page.evaluate(() => document.getElementById('stockTable')?.innerText || '');
  check('L2-1', 'L2 Thermometer tampil Termometer, cari ejaan asli ketemu',
    /Termometer Digital/.test(thermo), thermo.slice(0, 200));
  const induk = (await api(adminT, 'GET', '/api/materials')).json.find(m => m.code === 'QA-THERMO');
  check('L2-2', 'data induk tidak berubah (Thermometer Digital)', induk.name === 'Thermometer Digital', induk.name);
  await page.evaluate(() => { location.hash = '#sparepart-riwayat'; });
  await page.waitForTimeout(500);
  const hist = await page.evaluate(() => document.getElementById('sHistory')?.innerText || '');
  check('M4-riwayat', 'riwayat bertanggal + Menunggu persetujuan/Disetujui + tanpa ORS',
    /Menunggu persetujuan/.test(hist) && /Disetujui/.test(hist) && !/\bORS\b/.test(hist)
    && /\d{1,2} (Jan|Feb|Mar|Apr|Mei|Jun|Jul|Agu|Sep|Okt|Nov|Des)/.test(hist),
    hist.replace(/\n/g, ' | ').slice(0, 350));
  await page.click('#issueStatusSeg [data-ist="menunggu"]');
  await page.waitForTimeout(400);
  const histF = await page.evaluate(() => document.getElementById('sHistory')?.innerText || '');
  check('M4-riwayat-filter', 'filter menunggu + URL status=menunggu',
    /Menunggu persetujuan/.test(histF) && page.url().includes('status=menunggu'),
    histF.replace(/\n/g, ' | ').slice(0, 250));
  await ctx.close();
}

// ---------- L3: 404, URL state Back/refresh, nav aktif ----------
{
  const { ctx, page } = await loginPage('administrator', adminUiPw);
  await page.evaluate(() => { location.hash = '#tidak-ada-rute-ini'; });
  await page.waitForTimeout(500);
  const nf = await page.evaluate(() => ({
    hash: location.hash,
    msg: document.getElementById('notFoundMsg')?.textContent || '',
    current: document.querySelectorAll('[aria-current]').length,
    visible: !!document.querySelector('[data-screen="tidak-ditemukan"].active') }));
  check('L3-404', '404 hash dipertahankan + disebut + nol aria-current',
    nf.visible && nf.hash === '#tidak-ada-rute-ini' && nf.msg.includes('#tidak-ada-rute-ini') && nf.current === 0,
    JSON.stringify(nf));
  await shot(page, '390-404');
  await page.evaluate(() => { location.hash = '#beranda'; });
  await page.waitForTimeout(500);
  await page.click('#utilPeriod [data-period="month"]');
  await page.waitForTimeout(400);
  const urlBulan = page.url();
  await page.goBack();
  await page.waitForTimeout(500);
  const backState = await page.evaluate(() => ({
    hash: location.hash,
    pressed: document.querySelector('#utilPeriod [aria-pressed="true"]')?.getAttribute('data-period') }));
  await page.goForward();
  await page.waitForTimeout(500);
  const fwdState = await page.evaluate(() => document.querySelector('#utilPeriod [aria-pressed="true"]')?.getAttribute('data-period'));
  await page.reload();
  await page.waitForTimeout(1200);
  const refreshState = await page.evaluate(() => ({
    hash: location.hash,
    pressed: document.querySelector('#utilPeriod [aria-pressed="true"]')?.getAttribute('data-period') }));
  check('L3-url', 'periode di URL bertahan Back/Forward/refresh',
    urlBulan.includes('periode=bulan') && backState.pressed === 'today' && fwdState === 'month'
    && refreshState.hash.includes('periode=bulan') && refreshState.pressed === 'month',
    JSON.stringify({ urlBulan, backState, fwdState, refreshState }));
  const navBad = [];
  for (const route of ROUTES) {
    await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
    await page.waitForTimeout(300);
    const counts = await page.evaluate(() => ({
      bottom: document.querySelectorAll('#bottomNav [aria-current]').length,
      side: document.querySelectorAll('#sideNav [aria-current]').length }));
    if (counts.bottom !== 1 || counts.side !== 1) navBad.push(route + ':' + JSON.stringify(counts));
  }
  check('L3-nav-aktif', 'nav aktif tepat satu (bottom+sidebar) di 16 rute', navBad.length === 0, navBad.join(' '));
  await ctx.close();
}

// ---------- permission tanpa dead-end ----------
{
  const { ctx, page } = await loginPage('920103', USER_PW2);
  await page.evaluate(() => { location.hash = '#sparepart-pakai'; });
  await page.waitForTimeout(500);
  const mg = await page.evaluate(() => ({
    locked: !document.getElementById('issueLocked')?.hidden,
    form: document.getElementById('issueCard')?.hidden,
    subnavInput: [...document.querySelectorAll('.subnav [data-go="sparepart-input"]')].every(b => b.hidden) }));
  check('P-1', 'Management Pemakaian: kartu terkunci + jalan keluar, tab Input Stok sembunyi',
    mg.locked && mg.form && mg.subnavInput, JSON.stringify(mg));
  await page.evaluate(() => { location.hash = '#utility-input'; });
  await page.waitForTimeout(500);
  const mg2 = await page.evaluate(() => ({
    locked: !document.getElementById('utilityLocked')?.hidden,
    form: document.getElementById('utilityForm')?.hidden }));
  check('P-2', 'Management Input Utility: kartu terkunci, bukan form mati', mg2.locked && mg2.form, JSON.stringify(mg2));
  await page.evaluate(() => { location.hash = '#pengguna'; });
  await page.waitForTimeout(600);
  const mg3 = await page.evaluate(() => ({
    hash: location.hash, msg: document.getElementById('homeMsg')?.innerText || '' }));
  check('P-3', 'rute sistem non-admin -> Beranda + pesan khusus Administrator',
    mg3.hash.startsWith('#beranda') && /khusus Administrator/.test(mg3.msg), JSON.stringify(mg3));
  await ctx.close();
}
{
  const { ctx, page } = await loginPage('920102', USER_PW2);
  await page.click('#quickBtn');
  await page.waitForTimeout(500);
  const quick = await page.evaluate(() => document.querySelector('.sheet')?.innerText || '');
  check('P-4', 'Input cepat Admin Sparepart: Barang masuk + menunggu + penyesuaian',
    /Barang masuk/.test(quick) && /menunggu persetujuan/.test(quick) && /Penyesuaian stok/.test(quick),
    quick.replace(/\n/g, ' | ').slice(0, 300));
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  const exp = await page.evaluate(() => document.getElementById('quickBtn')?.getAttribute('aria-expanded'));
  check('P-5', 'sheet tutup -> aria-expanded false', exp === 'false', String(exp));
  await ctx.close();
}

// ---------- login tanpa nav + keyboard Tab + splash ----------
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } });
  const page = await ctx.newPage();
  await page.goto(base + '/');
  await page.waitForTimeout(800);
  const splash1 = await page.evaluate(() => {
    const sp = document.getElementById('splash');
    return { ada: !!sp && getComputedStyle(sp).display !== 'none' && sp.getBoundingClientRect().height > 0,
      cls: sp?.className || '' };
  });
  await page.mouse.click(195, 400);
  await page.waitForTimeout(600);
  const splash2 = await page.evaluate(() => {
    const sp = document.getElementById('splash');
    return !sp || getComputedStyle(sp).display === 'none' || sp.getBoundingClientRect().height === 0
      || getComputedStyle(sp).opacity === '0' || sp.hidden;
  });
  check('L3-splash', 'splash berakhir ketukan pertama', splash2, JSON.stringify(splash1));
  await page.waitForSelector('#username', { state: 'visible', timeout: 8000 });
  const navLogin = await page.evaluate(() => {
    const n = document.getElementById('bottomNav');
    return { display: n ? getComputedStyle(n).display : 'tidak ada',
      focusable: n ? [...n.querySelectorAll('button')].filter(b => b.offsetParent !== null).length : 0 };
  });
  check('L3-login-nav', 'login tanpa bottom nav tampil/fokus', navLogin.focusable === 0, JSON.stringify(navLogin));
  await shot(page, '390-login');
  await page.focus('#username');
  const tabSeq = [];
  for (let i = 0; i < 8; i++) {
    await page.keyboard.press('Tab');
    tabSeq.push(await page.evaluate(() => document.activeElement?.id || document.activeElement?.textContent?.trim().slice(0, 20) || document.activeElement?.tagName));
  }
  check('K-1', 'keyboard Tab login berurutan tanpa nav', !tabSeq.some(t => /Beranda|Lainnya/.test(t || '')), tabSeq.join(' > '));
  await ctx.close();
}
{
  const { ctx, page } = await loginPage('920101', USER_PW2);
  await page.evaluate(() => { location.hash = '#utility-input'; });
  await page.waitForTimeout(600);
  await page.focus('#udate');
  const seq = [];
  for (let i = 0; i < 10; i++) {
    await page.keyboard.press('Tab');
    seq.push(await page.evaluate(() => document.activeElement?.id || document.activeElement?.tagName));
  }
  check('K-2', 'keyboard Tab form utility bergerak maju', seq.filter(Boolean).length >= 8, seq.join(' > '));
  await ctx.close();
}

// ---------- L1 grep layar + ekspor ----------
{
  const { ctx, page } = await loginPage('administrator', adminUiPw);
  const terlarang = /\b(Good Issue|Management|Import|Export|Kosong stok|Mmbtu|This Month)\b/;
  const hits = [];
  for (const route of ROUTES) {
    await page.evaluate(r2 => { location.hash = '#' + r2; }, route);
    await page.waitForTimeout(300);
    const txt = await page.evaluate(() => document.querySelector('.screen.active')?.innerText || '');
    const m = txt.match(terlarang);
    if (m) hits.push(route + ':' + m[0]);
  }
  check('L1-1', '0 istilah terlarang tampil di 16 rute', hits.length === 0, hits.join(' '));
  await ctx.close();
  const exp = await api(adminT, 'GET', '/api/export/report?period=daily&format=csv&date=' + TD);
  check('L1-2', 'ekspor harian nama/satuan/status tampil (Air PDAM, MMBtu, tanpa BELUM_DIISI/Mmbtu)',
    /Air PDAM/.test(exp.text) && /MMBtu/.test(exp.text) && !/BELUM_DIISI|Mmbtu|PDAM Produksi/.test(exp.text),
    exp.text.slice(0, 300).replace(/\n/g, ' | '));
}

// ---------- kontras pasangan terender ----------
{
  for (const dark of [false, true]) {
    const { ctx, page } = await loginPage('administrator', adminUiPw, 390, 844, dark);
    const ratios = await page.evaluate(() => {
      function lum(c) {
        const m = c.match(/[\d.]+/g).map(Number);
        const f = v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
        return 0.2126 * f(m[0]) + 0.7152 * f(m[1]) + 0.0722 * f(m[2]);
      }
      function ratio(fg, bg) { const a = lum(fg), b = lum(bg); return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05); }
      function bgOf(el) {
        let e = el;
        while (e) { const bg = getComputedStyle(e).backgroundColor;
          if (bg && !/rgba\(0, 0, 0, 0\)|transparent/.test(bg)) return bg; e = e.parentElement; }
        return 'rgb(255,255,255)';
      }
      const sels = ['#greetTitle', '.alertrow b', '.alertrow .meta', '.kpi .l', '.sub', '#bottomNav button'];
      return sels.map(sel => {
        const el = document.querySelector(sel);
        if (!el) return sel + ':tidak ada';
        const cs = getComputedStyle(el);
        return sel + '=' + ratio(cs.color, bgOf(el)).toFixed(2);
      });
    });
    const min = Math.min(...ratios.map(r2 => parseFloat(r2.split('=')[1]) || 99));
    check('C-' + (dark ? 'gelap' : 'terang'), 'kontras teks terender >= 4,5 (' + (dark ? 'gelap' : 'terang') + ')',
      min >= 4.5, ratios.join(' '));
    await ctx.close();
  }
}

// ---------- logo dua tema sama lebar (sidebar desktop) ----------
{
  const widths = {};
  for (const dark of [false, true]) {
    const { ctx, page } = await loginPage('administrator', adminUiPw, 1280, 900, dark);
    widths[dark ? 'gelap' : 'terang'] = await page.evaluate(() => {
      const imgs = [...document.querySelectorAll('#sideNav img, .sidebar img, aside img')].filter(i => i.offsetParent !== null);
      return imgs.map(i => Math.round(i.getBoundingClientRect().width));
    });
    await shot(page, 'desktop-' + (dark ? 'gelap-' : '') + 'beranda');
    await ctx.close();
  }
  const t = widths.terang?.[0], g = widths.gelap?.[0];
  check('B-1', 'logo sidebar terang/gelap sama lebar (selisih <=4px)',
    t && g && Math.abs(t - g) <= 4, JSON.stringify(widths));
}

await browser.close();
proc.kill('SIGKILL');
const pass = results.filter(r2 => r2.ok).length;
console.log('\n=== FASE 4 PROBE: ' + pass + '/' + results.length + ' PASS ===');
fs.writeFileSync(path.join(HERE, 'fase4-probe-results.json'),
  JSON.stringify({ version: health.version, date: TD, pass, total: results.length, results }, null, 2));
process.exit(pass === results.length ? 0 : 1);
