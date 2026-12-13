// Probe Astra ESS v1.4.0 — gate terukur Beranda (qa/astra-qa-plan.md §3)
// + regresi fungsi §5. HANYA staging lokal 127.0.0.1:3333 (seed qa/astra/seed-staging.mjs).
// Jalankan: node qa/astra/astra-probe.mjs  -> qa/astra/probe-results.json + screenshot
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = 'http://127.0.0.1:3333', PASS = 'UjiStruktur123!Baru9';
const OUT = new URL('.', import.meta.url).pathname;
const results = [], measures = {};
const check = (n, ok, d = '') => { results.push({ n, ok: !!ok, d: String(d).slice(0, 300) }); console.log(ok ? 'PASS' : 'FAIL', n, d); };
const browser = await chromium.launch();

async function login(nik, w = 390, h = 844, scheme = 'light') {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, colorScheme: scheme, acceptDownloads: true });
  const page = await ctx.newPage(); const errors = [];
  page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', e => errors.push(String(e))); page.on('dialog', d => d.accept());
  await page.goto(BASE + '/#beranda', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => { localStorage.clear(); sessionStorage.setItem('ess-splash', '1'); });
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.fill('#username', nik); await page.fill('#pass', PASS); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 }); await page.waitForTimeout(700);
  return { ctx, page, errors };
}
const go = async (page, hash) => { await page.evaluate(h => { location.hash = h; }, hash); await page.waitForTimeout(500); };
const shot = async (page, name, full = false) => page.screenshot({ path: OUT + name + '.png', fullPage: full });

const MEASURE = () => {
  const r = s => { const e = document.querySelector(s); if (!e || e.hidden) return null;
    const b = e.getBoundingClientRect(); return { top: Math.round(b.top + scrollY), bottom: Math.round(b.bottom + scrollY), h: Math.round(b.height), w: Math.round(b.width) }; };
  const beranda = document.querySelector('[data-screen="beranda"]');
  const text = beranda.innerText;
  const count = re => (text.match(re) || []).length;
  const vis = el => { const b = el.getBoundingClientRect(), s = getComputedStyle(el);
    return b.width > 0 && b.height > 0 && s.display !== 'none' && s.visibility !== 'hidden'; };
  const badges = [...document.querySelectorAll('.dot')].filter(vis)
    .map(e => ({ t: e.textContent, h: Math.round(e.getBoundingClientRect().height) }));
  const kpis = [...document.querySelectorAll('#kpiRow .kpi')].map(e => Math.round(e.getBoundingClientRect().height));
  const uboxes = [...document.querySelectorAll('#uboxList .ubox')].map(e => Math.round(e.getBoundingClientRect().height));
  const clipped = [...beranda.querySelectorAll('.kpi-label,.kpi-sub,.ubox-name,.ubox-big,.ubox-sub,.utrend,.cost-amt,.cost-amt2')]
    .filter(e => e.scrollWidth > e.clientWidth + 1).map(e => e.textContent.trim() + ' ' + e.scrollWidth + '>' + e.clientWidth);
  return {
    scrollH: document.documentElement.scrollHeight,
    overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    topbar: r('.topbar'), hero: r('.hero'), kpiRow: r('#kpiRow'), kpis,
    cost: r('.costcard'), util: r('.utilboxes'), uboxes, alert: r('#alertCard'),
    navH: Math.round(document.getElementById('bottomNav').getBoundingClientRect().height),
    centerCirc: (() => { const e = document.querySelector('#quickBtn .circ'); return e ? Math.round(e.getBoundingClientRect().width) : 0; })(),
    badges, clipped,
    sections: {
      kpi: !!document.querySelector('#kpiRow .kpi'), cost: !!document.querySelector('.costcard'),
      util: !!document.querySelector('.utilboxes'),
      alertVisible: !document.getElementById('alertCard').hidden,
      overviewInBeranda: !!beranda.querySelector('#overviewCard'),
      perluPerhatian: /Perlu perhatian/.test(text),
      goodIssueSection: /Good Issue menunggu/.test(text),
      ringkasanMgmt: /Ringkasan Management/.test(text),
      chart7: /Biaya utility 7 hari/.test(text),
      pmcmwo: (text.match(/Maintenance|Work Order|Overdue PM/g) || []).length,
    },
    repeat: {
      belumDiisi: count(/belum diisi/gi), menunggu: count(/menunggu/gi),
      stokKosong: count(/stok kosong/gi), nominalMenunggu: count(/Rp150\.000/g),
      belumLengkap: count(/belum lengkap/gi),
    },
    format: {
      rpSingkat: count(/Rp[\d.,]+\s?(rb|jt|M)\b/g), rpSpasi: count(/Rp\s\d/g),
      persenKoma: count(/\d,\d%/g), trenTandaGanda: count(/[↑↓]\s*[+−-]/g),
    },
    text: text.slice(0, 1500),
  };
};
const CONTRAST = () => {
  const vis = el => { const b = el.getBoundingClientRect(), s = getComputedStyle(el);
    return b.width > 0 && b.height > 0 && s.display !== 'none' && s.visibility !== 'hidden'; };
  const parse = c => { const m = c.match(/[\d.]+/g); return m ? m.slice(0, 3).map(Number) : null; };
  const lum = rgb => { const f = v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
    return .2126 * f(rgb[0]) + .7152 * f(rgb[1]) + .0722 * f(rgb[2]); };
  const bgOf = el => { let n = el; while (n) { const b = getComputedStyle(n).backgroundColor;
    if (b && b !== 'rgba(0, 0, 0, 0)' && b !== 'transparent') return parse(b); n = n.parentElement; } return [255, 255, 255]; };
  const bad = [];
  for (const el of [...document.querySelectorAll('body *')].filter(e => vis(e) && e.children.length === 0 && e.textContent.trim())) {
    const s = getComputedStyle(el), fg = parse(s.color), bg = bgOf(el);
    if (!fg || !bg) continue;
    const ratio = (Math.max(lum(fg), lum(bg)) + .05) / (Math.min(lum(fg), lum(bg)) + .05);
    const px = parseFloat(s.fontSize), bold = parseInt(s.fontWeight) >= 700;
    const need = (px >= 24 || (px >= 18.66 && bold)) ? 3 : 4.5;
    if (ratio < need) bad.push(el.textContent.trim().slice(0, 30) + ' ' + ratio.toFixed(2) + ' ' + px + 'px');
  }
  return bad;
};

// ---------- Operator terang ----------
const op = await login('900001');
{
  const m = await op.page.evaluate(MEASURE); measures.operator = m;
  check('scrollH operator <=1250', m.scrollH <= 1250, 'scrollH=' + m.scrollH);
  check('satu layar pertama: utility utuh di atas nav', m.util.bottom <= 844 - m.navH, 'utilBottom=' + m.util.bottom + ' navTop=' + (844 - m.navH));
  check('topbar <=56, sapaan <=92', m.topbar.h <= 56 && m.hero.h <= 92, 'topbar=' + m.topbar.h + ' hero=' + m.hero.h);
  check('KPI 4 sejajar tinggi 84-108', m.kpis.length === 4 && m.kpis.every(h => h >= 84 && h <= 108), m.kpis.join(','));
  check('kartu sparepart <=200', m.cost.h <= 200, 'cost=' + m.cost.h);
  check('kotak utility 92-120 sama rata', m.uboxes.length === 4 && m.uboxes.every(h => h >= 92 && h <= 120), m.uboxes.join(','));
  check('overflowX 0', m.overflowX === 0, 'overflow=' + m.overflowX);
  check('badge angka <=2 diameter <=18', m.badges.length <= 2 && m.badges.every(b => b.h <= 18), JSON.stringify(m.badges));
  check('nav <=72, lingkaran Input 48', m.navH <= 72 && m.centerCirc === 48, 'nav=' + m.navH + ' circ=' + m.centerCirc);
  check('seksi inti 3, tanpa overview/perlu perhatian/Good Issue terpisah/chart7',
    m.sections.kpi && m.sections.cost && m.sections.util && !m.sections.overviewInBeranda &&
    !m.sections.perluPerhatian && !m.sections.goodIssueSection && !m.sections.ringkasanMgmt && !m.sections.chart7,
    JSON.stringify(m.sections));
  check('PM/CM/WO di Beranda 0', m.sections.pmcmwo === 0);
  check('pengulangan fakta maks 1 (menunggu/stok kosong/nominal)',
    m.repeat.menunggu <= 1 && m.repeat.stokKosong <= 1 && m.repeat.nominalMenunggu <= 1, JSON.stringify(m.repeat));
  check('format Rp satu gaya, tanpa singkatan/spasi/tanda tren ganda',
    m.format.rpSingkat === 0 && m.format.rpSpasi === 0 && m.format.trenTandaGanda === 0, JSON.stringify(m.format));
  check('tidak ada teks KPI/utility terpotong', m.clipped.length === 0, m.clipped.join(' | '));
  const bad = await op.page.evaluate(CONTRAST);
  check('kontras AA terang Beranda', bad.length === 0, bad.slice(0, 5).join(' | '));
  await shot(op.page, 'beranda-operator-390');
  await shot(op.page, 'beranda-operator-390-full', true);
  // ikon chip dekat: klip KPI + utility
  const clip = await op.page.evaluate(() => {
    const a = document.querySelector('#kpiRow').getBoundingClientRect();
    const b = document.querySelector('.utilboxes').getBoundingClientRect();
    return { x: 0, y: Math.max(0, a.top - 6), width: 390, height: Math.min(844, b.bottom + 6) - Math.max(0, a.top - 6) };
  });
  await op.page.screenshot({ path: OUT + 'ikon-chip-dekat.png', clip });
  // nav tidak menutupi: elementFromPoint di seg periode + Lihat detail, 3 posisi scroll
  const navProbe = await op.page.evaluate(async () => {
    const out = [];
    const targets = [document.querySelector('#utilPeriod [data-period="today"]'),
      document.querySelector('.costfoot .link')];
    for (const y of [0, 200, 100000]) {
      scrollTo(0, y); await new Promise(r => setTimeout(r, 120));
      for (const t of targets) {
        const b = t.getBoundingClientRect();
        if (b.bottom < 0 || b.top > innerHeight) { out.push('di luar layar'); continue; }
        const el = document.elementFromPoint(b.left + b.width / 2, b.top + b.height / 2);
        out.push(el === t || t.contains(el) ? 'ok' : 'tertutup:' + (el ? el.className : 'null'));
      }
    }
    scrollTo(0, 100000); await new Promise(r => setTimeout(r, 120));
    const last = document.querySelector('.utilboxes').getBoundingClientRect();
    const nav = document.getElementById('bottomNav').getBoundingClientRect();
    out.push('kartuTerakhirDiAtasNav=' + (last.bottom <= nav.top + 1));
    scrollTo(0, 0);
    return out;
  });
  measures.navProbe = navProbe;
  check('nav tidak menutupi tab/detail (elementFromPoint 3 posisi)', navProbe.every(x => x === 'ok' || x === 'di luar layar' || x.endsWith('=true')), navProbe.join(' '));
  // segmented periode berfungsi
  const before = await op.page.evaluate(() => document.querySelector('#uboxList').innerText);
  await op.page.click('#utilPeriod [data-period="week"]'); await op.page.waitForTimeout(400);
  const week = await op.page.evaluate(() => document.querySelector('#uboxList').innerText);
  await op.page.click('#utilPeriod [data-period="month"]'); await op.page.waitForTimeout(400);
  const month = await op.page.evaluate(() => document.querySelector('#uboxList').innerText);
  await op.page.click('#utilPeriod [data-period="today"]'); await op.page.waitForTimeout(400);
  check('segmented Hari/Minggu/Bulan mengubah angka', before !== week && /5\.020|3\.080/.test(week), week.replace(/\n/g, ' ').slice(0, 90));
  // quick action + sheet Lainnya (chip ikon)
  await op.page.click('#quickBtn'); await op.page.waitForTimeout(400);
  const quick = await op.page.evaluate(() => [...document.querySelectorAll('[data-quick]')].map(b => b.textContent.trim().slice(0, 24)));
  check('quick action 2 item', quick.length === 2, quick.join(' | '));
  await shot(op.page, 'quick-action-390');
  await op.page.click('#sheetClose'); await op.page.waitForTimeout(300);
  await op.page.click('#moreBtn'); await op.page.waitForTimeout(400);
  await shot(op.page, 'sheet-lainnya-390');
  await op.page.click('#sheetClose'); await op.page.waitForTimeout(300);
  // KPI tujuan
  await op.page.click('#kpiRow .kpi[data-go="sparepart"]'); await op.page.waitForTimeout(500);
  check('KPI Stok kosong -> Stok', await op.page.evaluate(() => location.hash) === '#sparepart');
  await go(op.page, '#beranda');
  check('console error operator 0', op.errors.length === 0, op.errors.join(' | '));
}

// ---------- Operator gelap + tema ----------
{
  await op.page.click('#profileBtn'); await op.page.waitForTimeout(400);
  await shot(op.page, 'profil-tema-390');
  await op.page.click('#themeSeg [data-theme-pref="dark"]'); await op.page.waitForTimeout(500);
  check('tema gelap berlaku', await op.page.evaluate(() => document.documentElement.dataset.theme) === 'dark');
  await op.page.evaluate(() => document.getElementById('profileBtn').click()); await op.page.waitForTimeout(400);
  const bad = await op.page.evaluate(CONTRAST);
  check('kontras AA gelap Beranda', bad.length === 0, bad.slice(0, 5).join(' | '));
  const m = await op.page.evaluate(MEASURE); measures.operatorGelap = { scrollH: m.scrollH, overflowX: m.overflowX };
  check('gelap scrollH/overflow sama', m.scrollH <= 1250 && m.overflowX === 0, 'scrollH=' + m.scrollH);
  await shot(op.page, 'beranda-operator-gelap-390');
  await shot(op.page, 'beranda-operator-gelap-390-full', true);
  await op.page.reload({ waitUntil: 'domcontentloaded' });
  await op.page.waitForSelector('#kpiRow .kpi'); await op.page.waitForTimeout(600);
  check('tema gelap tersimpan sesudah reload', await op.page.evaluate(() => document.documentElement.dataset.theme) === 'dark');
  await op.page.click('#profileBtn'); await op.page.waitForTimeout(300);
  await op.page.click('#themeSeg [data-theme-pref="auto"]'); await op.page.waitForTimeout(400);
  check('otomatis di perangkat terang = terang', await op.page.evaluate(() => document.documentElement.dataset.theme) === 'light');
  await op.page.evaluate(() => document.getElementById('profileBtn').click()); await op.page.waitForTimeout(300);
}

// ---------- Management: Beranda ringkas, overview di Laporan ----------
const mg = await login('900005');
{
  const m = await mg.page.evaluate(MEASURE); measures.management = m;
  check('scrollH management <=1450', m.scrollH <= 1450, 'scrollH=' + m.scrollH);
  check('management tanpa Ringkasan Management di Beranda', !m.sections.ringkasanMgmt && !m.sections.overviewInBeranda);
  await shot(mg.page, 'beranda-management-390');
  await shot(mg.page, 'beranda-management-390-full', true);
  await go(mg.page, '#laporan');
  const ov = await mg.page.evaluate(() => ({ hidden: document.getElementById('overviewCard').hidden,
    tiles: document.querySelectorAll('#ovGrid .ovtile').length,
    meters: document.querySelectorAll('#ovMeters tbody tr').length,
    inLaporan: !!document.querySelector('[data-screen="laporan"] #overviewCard') }));
  measures.overviewLaporan = ov;
  check('overview management lengkap di Laporan Ringkasan', !ov.hidden && ov.tiles >= 8 && ov.meters === 5 && ov.inLaporan, JSON.stringify(ov));
  await shot(mg.page, 'laporan-ringkasan-management-390', true);
  for (const sec of ['utility', 'poc', 'sparepart']) {
    await mg.page.click(`#repTabs [data-rep="${sec}"]`); await mg.page.waitForTimeout(400);
    check('laporan bagian ' + sec, await mg.page.evaluate(s => !document.getElementById('repPanel-' + s).hidden, sec));
    await shot(mg.page, 'laporan-' + sec + '-390');
  }
  check('console error management 0', mg.errors.length === 0, mg.errors.join(' | '));
}

// ---------- Admin Sparepart + Input Stok gate UI ----------
const sp = await login('900004');
{
  const m = await sp.page.evaluate(MEASURE); measures.adminSparepart = { scrollH: m.scrollH };
  check('scrollH admin sparepart <=1250', m.scrollH <= 1250, 'scrollH=' + m.scrollH);
  await shot(sp.page, 'beranda-admin-sparepart-390');
  await go(sp.page, '#sparepart-input');
  check('Input Stok tampil Admin Sparepart', await sp.page.evaluate(() => !document.getElementById('stockInCard').hidden));
  await shot(sp.page, 'input-stok-admin-390');
  check('console error admin sparepart 0', sp.errors.length === 0, sp.errors.join(' | '));
}
await go(op.page, '#sparepart-input');
{
  const locked = await op.page.evaluate(() => ({ locked: !document.getElementById('stockInLocked').hidden, form: document.getElementById('stockInCard').hidden }));
  check('Input Stok terkunci operator (UI)', locked.locked && locked.form, JSON.stringify(locked));
  await shot(op.page, 'input-stok-terkunci-390');
}
// Input utility duplikat UI
await go(op.page, '#utility-input');
{
  const y = new Date(Date.now() + 8 * 3600e3 - 864e5).toISOString().slice(0, 10);
  await op.page.fill('#udate', y); await op.page.waitForTimeout(500);
  const dup = await op.page.evaluate(() => ({ msg: document.getElementById('uDupMsg').textContent, dis: document.getElementById('u_1').disabled }));
  check('duplikat utility banner + field terkunci', /sudah tercatat/.test(dup.msg) && dup.dis, dup.msg.slice(0, 90));
  await shot(op.page, 'input-utility-duplikat-390');
}
// Peringatan halaman
await go(op.page, '#peringatan'); await shot(op.page, 'peringatan-390');

// ---------- Desktop ----------
const dk = await login('900005', 1440, 900);
{
  const m = await dk.page.evaluate(() => ({ scrollH: document.documentElement.scrollHeight,
    overflow: document.documentElement.scrollWidth - innerWidth }));
  measures.desktop = m;
  check('desktop overflow 0, scrollH <=3 viewport', m.overflow === 0 && m.scrollH <= 2700, JSON.stringify(m));
  await shot(dk.page, 'beranda-management-desktop');
  await go(dk.page, '#monitoring'); await shot(dk.page, 'monitoring-desktop');
  await go(dk.page, '#laporan'); await shot(dk.page, 'laporan-desktop');
  check('console error desktop 0', dk.errors.length === 0, dk.errors.join(' | '));
}
// Login terang/gelap
{
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, colorScheme: 'dark' });
  const page = await ctx.newPage();
  await page.goto(BASE + '/'); await page.evaluate(() => { localStorage.setItem('ess-theme', 'auto'); sessionStorage.setItem('ess-splash', '1'); });
  await page.reload(); await page.waitForTimeout(600);
  check('otomatis perangkat gelap = gelap (login)', await page.evaluate(() => document.documentElement.dataset.theme) === 'dark');
  await shot(page, 'login-gelap-390');
  await ctx.close();
}

// ---------- Regresi API (mutasi staging, sesudah screenshot) ----------
async function apiLogin(u, pw) {
  const r = await fetch(BASE + '/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: u, password: pw }) });
  return { status: r.status, json: await r.json().catch(() => null) };
}
async function api(tok, method, p, body) {
  const r = await fetch(BASE + p, { method, headers: { Authorization: 'Bearer ' + tok, 'Content-Type': 'application/json' }, body: body === undefined ? undefined : JSON.stringify(body) });
  return { status: r.status, json: await r.json().catch(() => null) };
}
{
  const wrong = await apiLogin('900001', 'salah-sandi-123');
  check('login sandi salah ditolak', wrong.status === 401 || wrong.status === 400, 'status=' + wrong.status);
  const opS = await apiLogin('900001', PASS), spS = await apiLogin('900004', PASS);
  const td = new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
  const dup = await api(opS.json.token, 'POST', '/api/utility', { meter_id: 1, date: td, value: 1400 });
  check('API duplikat utility 409 UTILITY_DUPLICATE', dup.status === 409 && dup.json && dup.json.code === 'UTILITY_DUPLICATE',
    'status=' + dup.status + ' code=' + (dup.json && dup.json.code));
  const batch = await api(opS.json.token, 'POST', '/api/utility/batch',
    { date: td, readings: [{ meter_id: 1, value: 1400 }, { meter_id: 2, value: 210 }] });
  const after = await api(opS.json.token, 'GET', '/api/utility');
  const gasToday = (after.json || []).filter(r => r.meter_id === 2 && r.date === td);
  check('API batch berisi duplikat atomik 0 tersimpan', batch.status === 409 && gasToday.length === 1 && (gasToday[0].usage === 200 || gasToday[0].usage_kg === 200),
    'status=' + batch.status + ' gasHariIni=' + JSON.stringify(gasToday.map(r => r.usage)));
  const mats = (await api(opS.json.token, 'GET', '/api/materials')).json || [];
  const baut = mats.find(m => m.code === 'QA-BRG-002');
  const stockInOp = await api(opS.json.token, 'POST', '/api/sparepart/stock-in', { material_id: baut.id, qty: 1, note: 'QA probe', date: td });
  check('API Barang Masuk operator 403', stockInOp.status === 403, 'status=' + stockInOp.status);
  const stockInSp = await api(spS.json.token, 'POST', '/api/sparepart/stock-in', { material_id: baut.id, qty: 5, note: 'QA probe', date: td });
  check('API Barang Masuk Admin Sparepart 201', stockInSp.status === 201, 'status=' + stockInSp.status);
  const issue = await api(opS.json.token, 'POST', '/api/sparepart/issue',
    { material_id: baut.id, qty: 2, reason: 'QA probe Good Issue', job_ref: 'QA', note: '', date: td });
  check('API Good Issue dibuat menunggu', issue.status === 201 && issue.json && issue.json.status === 'PENDING', 'status=' + issue.status);
  const stockBefore = ((await api(spS.json.token, 'GET', '/api/materials')).json || []).find(m => m.id === baut.id).stock;
  const appr = await api(spS.json.token, 'POST', `/api/sparepart/issue/${issue.json.id}/approve`, {});
  const stockAfter = ((await api(spS.json.token, 'GET', '/api/materials')).json || []).find(m => m.id === baut.id).stock;
  check('API Good Issue disetujui stok berkurang', appr.status === 200 && stockAfter === stockBefore - 2,
    'approve=' + appr.status + ' stok ' + stockBefore + '->' + stockAfter);
}

await browser.close();
fs.writeFileSync(OUT + 'probe-results.json', JSON.stringify({ measures, results }, null, 2));
const fail = results.filter(r => !r.ok);
console.log('TOTAL', results.length - fail.length + '/' + results.length);
process.exit(fail.length ? 1 : 0);
