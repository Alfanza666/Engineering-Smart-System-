// HANA — PROBE GERBANG 2 (Fase 2 data/laporan jujur) — Reality Checker,
// default NEEDS WORK. TDD RED: probe ini WAJIB GAGAL di v1.5.0 (bukti:
// hana-gerbang2-v150.log + hana-gerbang2-results.json). Hijau penuh =
// syarat lolos Gerbang 2, bukan bukti cukup sendirian (screenshot 390px
// tetap ditinjau Hana manual).
//
// Kasus audit Fase 2 yang diuji (definisi dari tugas koordinator 13 Des 2026;
// matriks-temuan.md lama masih menandai H5/M2/M6/M7 BLOCKED-DEFINISI):
//  H5 stok 0: permintaan/approve tertolak, stok tidak negatif;
//     pengeluaran tanpa persetujuan tercatat (import Good Issue tanpa
//     approver) tidak menjadi APPROVED; stok awal + perubahan harga wajib
//     beralasan dan tercatat audit sebelum/sesudah; harga belum valid
//     (0/kosong) tidak masuk nilai stok, terflag, dan tidak menimpa harga
//     valid yang sudah ada.
//  M2 perbandingan bulan berjalan memakai basis setara (tanggal yang sama
//     bulan lalu) dan terlabel eksplisit di API + UI; hari kosong tampil
//     "belum diisi"/null, bukan nol (API, ekspor CSV, days30).
//  M6 import pratinjau tidak menyimpan; laporan per baris menyebut
//     ditolak/duplikat; audit import memuat sebelum/sesudah; UI pratinjau
//     menampilkan status per baris sebelum import dijalankan.
//  M7 anggaran sparepart + tarif meter (termasuk Gas LPG) bisa diatur role
//     berhak (Administrator), operator ditolak 403, alasan wajib, audit
//     sebelum/sesudah; histori biaya lama tidak berubah sesudah tarif
//     berubah, biaya baru memakai tarif baru; donut Beranda beralih basis
//     ke anggaran bila anggaran diatur.
//  REG rumus total utility 5 meter, POC bulanan, Beranda tab Bulan =
//     Laporan bulanan, donut basis permintaan jujur saat anggaran belum
//     diatur.
//
// Kontrak yang probe harapkan dari implementasi Fase 2 (integrator bebas
// memilih di antara kandidat yang disebut; probe menerima semuanya):
//  - Pratinjau import: POST /api/import/{kind}?preview=1 (atau dry_run=1)
//    -> 200 {preview:true, results:[{row,status,detail}], ...} TANPA
//    menyimpan dan tanpa entri audit baru.
//  - Alasan stok awal import material: kolom CSV reason/alasan ATAU query
//    ?reason=...; tanpa alasan baris stok>0/harga>0 ditolak/dilewati.
//  - Anggaran: PUT|POST /api/config/budget {amount|monthly_budget|
//    sparepart_budget_monthly, reason} atau PUT /api/config dengan field
//    anggaran; terbaca kembali di GET /api/config.
//  - Tarif: PUT|POST /api/config/meters/{id}/tariff {tariff, reason} atau
//    /api/config/tariffs/{id}; terbaca di GET /api/meters|/api/config.
//  - Basis setara: field prev_*_same_period / comparison + label teks
//    "periode yang sama"/rentang tanggal eksplisit di API dan UI.
//
// Cara jalan (staging lokal, data QA terpisah per skenario, TIDAK
// menyentuh produksi/data live):
//   node qa/audit-fix/hana-gerbang2.mjs              # build main.go bila
//        go tersedia, selain itu binary ess-go-fase1 (v1.5.0) existing
//   ESS_BIN=/path/ke/binary-baru node qa/audit-fix/hana-gerbang2.mjs
// Probe men-spawn binary sendiri di port 3351-3354 dengan ESS_DATA di /tmp,
// lalu mematikannya. Endpoint yang belum ada menghasilkan FAIL yang jelas
// (status + jalur yang dicoba), bukan crash. Exit 1 bila ada FAIL (RED).
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn, execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const HERE = path.dirname(new URL(import.meta.url).pathname);
const ESS_DIR = path.resolve(HERE, '..', '..');
const ADMIN_PW = 'HanaGerbang2!Admin9';
const INIT_PW = 'HanaAwal123!';
const USER_PW = 'HanaUji123!Baru9';

function resolveBinary() {
  if (process.env.ESS_BIN) return { bin: process.env.ESS_BIN, how: 'ESS_BIN' };
  try {
    execFileSync('go', ['version'], { stdio: 'pipe' });
    const out = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'ess-hana-g2-build-')), 'ess-go-g2');
    execFileSync('go', ['build', '-o', out, '.'], { cwd: ESS_DIR, stdio: 'pipe' });
    return { bin: out, how: 'go build main.go -> ' + out };
  } catch (e) {
    for (const name of ['ess-go-fase1', 'ess-go-rasa', 'ess-go']) {
      const p = path.join(ESS_DIR, name);
      if (fs.existsSync(p)) return { bin: p, how: 'binary existing ' + name + ' (go tidak tersedia di PATH)' };
    }
    throw new Error('tidak ada binary ESS dan go tidak tersedia: ' + e.message);
  }
}
const { bin: BIN, how: BIN_HOW } = resolveBinary();
console.log('# binary:', BIN, '(' + BIN_HOW + ')');

const results = [];
const check = (id, n, ok, d = '') => {
  results.push({ id, n, ok: !!ok, d: String(d).slice(0, 500) });
  console.log(ok ? 'PASS' : 'FAIL', id, n, d ? '— ' + String(d).slice(0, 300) : '');
};
// attempt: kegagalan tak terduga (endpoint belum ada, selector belum ada)
// menjadi FAIL terbaca untuk cek itu, bukan crash seluruh probe.
async function attempt(id, n, fn) {
  try { const [ok, d] = await fn(); check(id, n, ok, d); }
  catch (e) { check(id, n, false, 'pengecualian: ' + (e && e.message ? e.message : e)); }
}

// ---------- tanggal WITA ----------
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const TD = todayWITA(), YD = shift(TD, -1);
const MONTH = TD.slice(0, 7), DAY = +TD.slice(8, 10);
const prevMonthOf = m => { const t = new Date(m + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() - 1); return t.toISOString().slice(0, 7); };
const daysInMonth = m => { const t = new Date(m + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() + 1); t.setUTCDate(0); return t.getUTCDate(); };
const PM = prevMonthOf(MONTH);
const dstr = (m, d) => m + '-' + String(d).padStart(2, '0');
const near = (a, b, tol = 1) => typeof a === 'number' && Math.abs(a - b) <= tol;

// ---------- server staging per skenario ----------
let portSeq = 3351;
async function startServer(tag) {
  const port = portSeq++;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ess-hana-g2-' + tag + '-'));
  const cred = path.join(dir, 'cred.txt');
  fs.writeFileSync(cred, 'username: administrator\npassword: ' + ADMIN_PW + '\n', { mode: 0o600 });
  const proc = spawn(BIN, [], {
    env: { ...process.env, PORT: String(port), ESS_DATA: path.join(dir, 'data.json'), ESS_ADMIN_CREDENTIAL_FILE: cred },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let log = '';
  proc.stdout.on('data', b => log += b); proc.stderr.on('data', b => log += b);
  const base = 'http://127.0.0.1:' + port;
  for (let i = 0; i < 60; i++) {
    try { const r = await fetch(base + '/api/health'); if (r.ok) {
      const h = await r.json().catch(() => ({}));
      console.log('# staging', tag, base, 'versi', h.version || '?', 'data', dir);
      return { proc, base, dir, version: h.version || '' };
    } } catch {}
    await new Promise(r => setTimeout(r, 250));
  }
  proc.kill('SIGKILL');
  throw new Error('server ' + tag + ' tidak naik. log: ' + log.slice(-500));
}
const stopServer = s => { try { s.proc.kill('SIGKILL'); } catch {} };

async function api(base, token, method, p, body, raw) {
  const r = await fetch(base + p, { method,
    headers: { ...(token ? { Authorization: 'Bearer ' + token } : {}), ...(raw ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : (raw ? body : JSON.stringify(body)) });
  const text = await r.text(); let json = null; try { json = JSON.parse(text); } catch {}
  return { status: r.status, json, text };
}
const loginApi = async (base, u, pw) => {
  const r = await api(base, null, 'POST', '/api/login', { username: u, password: pw });
  if (r.status !== 200) throw new Error('login ' + u + ' ' + r.status + ' ' + r.text.slice(0, 200));
  return r.json;
};
async function makeUser(base, adminTok, nik, role) {
  const r = await api(base, adminTok, 'POST', '/api/users', { username: nik, name: 'Hana QA ' + nik, role, password: INIT_PW });
  if (r.status >= 300) throw new Error('buat user ' + nik + ' ' + r.status + ' ' + r.text.slice(0, 200));
  const sess = await loginApi(base, nik, INIT_PW);
  if (sess.must_change_password) {
    const c = await api(base, sess.token, 'POST', '/api/change-password', { old_password: INIT_PW, new_password: USER_PW });
    if (c.status >= 300) throw new Error('ganti pw ' + nik + ' ' + c.status + ' ' + c.text.slice(0, 200));
    return loginApi(base, nik, USER_PW);
  }
  return sess;
}
const materials = async (base, tok) => (await api(base, tok, 'GET', '/api/materials')).json || [];
const matByCode = async (base, tok, code) => (await materials(base, tok)).find(m => m.code === code) || null;
const issues = async (base, tok) => (await api(base, tok, 'GET', '/api/sparepart/issue')).json || [];
const auditList = async (base, tok) => {
  const j = (await api(base, tok, 'GET', '/api/audit?limit=500')).json;
  return Array.isArray(j) ? j : (j && (j.items || j.audit)) || [];
};
// import material beralasan (kolom reason) — jalan di v1.5.0 (kolom diabaikan)
// dan di kontrak Fase 2.
const importMaterialsReasoned = (base, tok, rows) => api(base, tok, 'POST', '/api/import/materials',
  'code;name;unit;stock;last_price;reason\n' + rows.map(r => [...r, 'Stok awal QA opname gudang'].join(';')).join('\n') + '\n', true);

// pencarian fleksibel field kontrak baru di JSON bersarang
function deepFind(obj, keyRe, valOk, pathSoFar = '') {
  if (!obj || typeof obj !== 'object') return null;
  for (const [k, v] of Object.entries(obj)) {
    const p = pathSoFar ? pathSoFar + '.' + k : k;
    if (keyRe.test(k) && valOk(v)) return { path: p, value: v };
    if (v && typeof v === 'object') { const f = deepFind(v, keyRe, valOk, p); if (f) return f; }
  }
  return null;
}
const deepStrings = (obj, acc = []) => {
  if (typeof obj === 'string') acc.push(obj);
  else if (obj && typeof obj === 'object') for (const v of Object.values(obj)) deepStrings(v, acc);
  return acc;
};

const browser = await chromium.launch();
async function loginUi(base, nik, pw) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, timezoneId: 'Asia/Makassar' });
  const page = await ctx.newPage();
  const errors = [], reqs = [];
  page.on('pageerror', e => errors.push(String(e)));
  page.on('dialog', d => d.accept());
  page.on('request', r => reqs.push(r.method() + ' ' + new URL(r.url()).pathname + new URL(r.url()).search));
  await page.goto(base + '/#beranda', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => { localStorage.clear(); sessionStorage.setItem('ess-splash', '1'); });
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.fill('#username', nik); await page.fill('#pass', pw); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 });
  await page.waitForTimeout(800);
  return { ctx, page, errors, reqs };
}
const go = async (page, hash) => { await page.evaluate(h => { location.hash = h; }, hash); await page.waitForTimeout(800); };
const shot = async (page, name) => page.screenshot({ path: path.join(HERE, name + '.png') }).catch(() => {});

let versionSeen = '';
try {
  // =====================================================================
  // SKENARIO A: H5 (stok/persetujuan/harga) + M6 (import pratinjau/audit)
  // =====================================================================
  const A = await startServer('a'); versionSeen = A.version;
  try {
    const admin = await loginApi(A.base, 'administrator', ADMIN_PW);
    const op = await makeUser(A.base, admin.token, '920001', 'operator');
    const sp = await makeUser(A.base, admin.token, '920002', 'sparepart');
    const seed = await importMaterialsReasoned(A.base, admin.token, [
      ['QA-H5-OK', 'Material QA OK', 'Pcs', 10, 1000],
      ['QA-H5-ZERO', 'Material QA stok nol', 'Pcs', 0, 1000],
      ['QA-H5-NOPRICE', 'Material QA tanpa harga', 'Pcs', 5, 0],
      ['QA-H5-IMP', 'Material QA import issue', 'Pcs', 3, 1000],
      ['QA-H5-PRICE', 'Material QA harga', 'Pcs', 10, 1000],
    ]);
    if (seed.status >= 300) throw new Error('seed material A gagal ' + seed.status + ' ' + seed.text.slice(0, 200));

    // ---- H5-1: permintaan dari stok 0 tertolak, tidak ada antrean ----
    const zero = await matByCode(A.base, admin.token, 'QA-H5-ZERO');
    const reqZero = await api(A.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: zero.id, qty: 1, reason: 'Uji stok nol', job_ref: 'QA-H5', date: TD });
    const zeroIssues = (await issues(A.base, admin.token)).filter(i => i.material_id === zero.id);
    check('H5-1', 'permintaan pengeluaran dari stok 0 ditolak 4xx dan tidak masuk antrean',
      reqZero.status >= 400 && reqZero.status < 500 && zeroIssues.length === 0,
      'status=' + reqZero.status + ' ' + reqZero.text.slice(0, 140) + '; issue stok-nol=' + zeroIssues.length);

    // ---- H5-2: approve saat stok 0 tertolak (invarian, bukan mekanisme) ----
    const okMat = await matByCode(A.base, admin.token, 'QA-H5-OK');
    const req6 = await api(A.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: okMat.id, qty: 6, reason: 'Uji approve stok nol', job_ref: 'QA-H5', date: TD });
    if (req6.status >= 300) throw new Error('buat permintaan qty6 gagal ' + req6.text.slice(0, 160));
    const adj = await api(A.base, sp.token, 'POST', '/api/sparepart/stock-adjust',
      { material_id: okMat.id, new_stock: 0, reason: 'Opname QA stok kosong' });
    const appr = await api(A.base, sp.token, 'POST', '/api/sparepart/issue/' + req6.json.id + '/approve', {});
    const afterMat = await matByCode(A.base, admin.token, 'QA-H5-OK');
    const afterIss = (await issues(A.base, admin.token)).find(i => i.id === req6.json.id);
    const adjustBlocked = adj.status >= 400 && afterMat.stock >= 6;
    const approveBlocked = appr.status >= 400 && appr.status < 500 && afterIss.status === 'PENDING' && afterMat.stock === 0;
    check('H5-2', 'approve saat stok 0 tertolak: permintaan tetap PENDING, stok tidak negatif (atau opname di bawah pesanan tertolak)',
      (adjustBlocked || approveBlocked) && afterMat.stock >= 0,
      'adjust=' + adj.status + ' approve=' + appr.status + ' ' + appr.text.slice(0, 120) +
      '; status=' + afterIss.status + ' stok=' + afterMat.stock);

    // ---- H5-3: import Good Issue tanpa approver tidak jadi APPROVED ----
    const impIss = await api(A.base, admin.token, 'POST', '/api/import/issues',
      'date;code;name;unit;qty;price;amount\n' + TD + ';QA-H5-IMP;Material QA import issue;Pcs;2;1000;2000\n', true);
    const impMat = await matByCode(A.base, admin.token, 'QA-H5-IMP');
    const impRows = (await issues(A.base, admin.token)).filter(i => i.material_id === impMat.id);
    const fakeApproved = impRows.filter(i => i.status === 'APPROVED');
    check('H5-3', 'pengeluaran tanpa persetujuan tercatat (import tanpa approver) tidak menjadi APPROVED',
      fakeApproved.length === 0,
      'import=' + impIss.status + ' ' + impIss.text.slice(0, 160) + '; issue=' +
      JSON.stringify(impRows.map(i => ({ status: i.status, approved_by: i.approved_by || '', origin: i.origin || '' }))) +
      ' stok=' + impMat.stock);

    // ---- H5-4: stok awal wajib beralasan + audit sebelum/sesudah ----
    const noReason = await api(A.base, admin.token, 'POST', '/api/import/materials',
      'code;name;unit;stock;last_price\nQA-H5-NOREASON;Material QA tanpa alasan;Pcs;7;2000\n', true);
    const noReasonMat = await matByCode(A.base, admin.token, 'QA-H5-NOREASON');
    check('H5-4a', 'stok awal/harga import TANPA alasan ditolak (material tidak tercipta)',
      !noReasonMat, 'import=' + noReason.status + ' ' + noReason.text.slice(0, 180) +
      '; material=' + JSON.stringify(noReasonMat));
    let reasoned = await importMaterialsReasoned(A.base, admin.token,
      [['QA-H5-REASONED', 'Material QA beralasan', 'Pcs', 7, 2000]]);
    let reasonedMat = await matByCode(A.base, admin.token, 'QA-H5-REASONED');
    let reasonPath = 'kolom reason';
    if (!reasonedMat) { // kontrak alternatif: query ?reason=
      reasoned = await api(A.base, admin.token, 'POST',
        '/api/import/materials?reason=' + encodeURIComponent('Stok awal QA opname gudang'),
        'code;name;unit;stock;last_price\nQA-H5-REASONED;Material QA beralasan;Pcs;7;2000\n', true);
      reasonedMat = await matByCode(A.base, admin.token, 'QA-H5-REASONED');
      reasonPath = 'query ?reason=';
    }
    check('H5-4b', 'stok awal/harga import BERALASAN diterima (stok 7, harga 2000)',
      !!reasonedMat && reasonedMat.stock === 7 && reasonedMat.last_price === 2000,
      'jalur=' + reasonPath + ' import=' + reasoned.status + '; material=' + JSON.stringify(reasonedMat));
    const auditA = await auditList(A.base, admin.token);
    const stockAudit = auditA.find(e => JSON.stringify(e).includes('QA-H5-REASONED') &&
      /opname/i.test(e.reason || '') && e.before != null && e.after != null &&
      JSON.stringify(e.after).includes('7') && JSON.stringify(e.after).includes('2000'));
    check('H5-4c', 'audit stok awal memuat alasan + sebelum/sesudah (stok & harga)',
      !!stockAudit, stockAudit ? JSON.stringify(stockAudit).slice(0, 300)
        : 'entri audit menyebut QA-H5-REASONED: ' +
          auditA.filter(e => JSON.stringify(e).includes('QA-H5-REASONED')).length +
          '; audit import terakhir: ' + JSON.stringify(auditA.find(e => /import/.test(e.action || '')) || null).slice(0, 300));

    // ---- H5-5: perubahan harga wajib beralasan + audit ----
    const priceMat = await matByCode(A.base, admin.token, 'QA-H5-PRICE');
    const priceNoReason = await api(A.base, sp.token, 'POST', '/api/sparepart/stock-in',
      { material_id: priceMat.id, qty: 1, price: 9999, note: '', date: TD });
    const priceAfterNoReason = await matByCode(A.base, admin.token, 'QA-H5-PRICE');
    check('H5-5a', 'perubahan harga TANPA alasan ditolak / harga tidak berubah dari 1000',
      priceAfterNoReason.last_price === 1000,
      'stock-in=' + priceNoReason.status + ' ' + priceNoReason.text.slice(0, 140) +
      '; harga sekarang=' + priceAfterNoReason.last_price);
    const priceReasoned = await api(A.base, sp.token, 'POST', '/api/sparepart/stock-in',
      { material_id: priceMat.id, qty: 1, price: 1500, note: 'Harga PO QA-123', reason: 'Harga PO QA-123', date: TD });
    const priceAfterReasoned = await matByCode(A.base, admin.token, 'QA-H5-PRICE');
    const auditA2 = await auditList(A.base, admin.token);
    const priceAudit = auditA2.find(e => /PO QA-123/.test(JSON.stringify(e)) &&
      e.before != null && e.after != null &&
      JSON.stringify(e.before).includes(String(priceAfterNoReason.last_price)) &&
      JSON.stringify(e.after).includes('1500'));
    check('H5-5b', 'perubahan harga BERALASAN diterima (1500) + audit sebelum/sesudah + alasan',
      priceReasoned.status < 300 && priceAfterReasoned.last_price === 1500 && !!priceAudit,
      'stock-in=' + priceReasoned.status + ' harga=' + priceAfterReasoned.last_price +
      '; audit=' + (priceAudit ? JSON.stringify(priceAudit).slice(0, 260) : 'tidak ditemukan'));

    // ---- H5-6: harga belum valid tidak masuk nilai stok, terflag ----
    const allMats = await materials(A.base, admin.token);
    const expectedValue = allMats.filter(m => m.stock > 0 && m.last_price > 0)
      .reduce((a, m) => a + m.stock * m.last_price, 0);
    const ov = (await api(A.base, admin.token, 'GET', '/api/overview')).json || {};
    check('H5-6a', 'nilai stok hanya dari harga valid (stok 5 harga 0 tidak menambah nilai)',
      near(ov.stock_value, expectedValue),
      'overview.stock_value=' + ov.stock_value + ' diharapkan=' + expectedValue +
      ' (material harga-0 stok=' + (allMats.find(m => m.code === 'QA-H5-NOPRICE') || {}).stock + ')');
    const noPriceMat = allMats.find(m => m.code === 'QA-H5-NOPRICE') || {};
    const flagField = deepFind(ov, /invalid_price|price_invalid|harga.*(belum|tidak)|excluded/i, v => v === true || (typeof v === 'number' && v >= 1));
    const matFlag = noPriceMat.price_valid === false || noPriceMat.harga_valid === false ||
      /belum|tidak valid/i.test(String(noPriceMat.price_status || noPriceMat.harga_status || ''));
    check('H5-6b', 'harga belum valid terflag eksplisit (field material/overview), bukan diam-diam Rp0',
      matFlag || !!flagField,
      'material=' + JSON.stringify(noPriceMat) + '; flag overview=' + JSON.stringify(flagField));
    const priceZero = await api(A.base, sp.token, 'POST', '/api/sparepart/stock-in',
      { material_id: priceMat.id, qty: 1, price: 0, note: 'Uji harga nol QA', reason: 'Uji harga nol QA', date: TD });
    const priceAfterZero = await matByCode(A.base, admin.token, 'QA-H5-PRICE');
    check('H5-6c', 'barang masuk harga 0 tidak menimpa harga valid terakhir (tetap 1500)',
      priceAfterZero.last_price === 1500,
      'stock-in=' + priceZero.status + ' ' + priceZero.text.slice(0, 140) + '; harga=' + priceAfterZero.last_price);

    // ---- M6: pratinjau import tidak menyimpan + laporan baris + audit ----
    const auditBeforePreview = (await auditList(A.base, admin.token)).length;
    const previewCsv = 'code;name;unit;stock;last_price;reason\n'
      + 'QA-M6-NEW;Material QA pratinjau;Pcs;1;1000;Stok awal QA opname gudang\n'
      + 'QA-H5-OK;Material QA duplikat;Pcs;1;1000;Stok awal QA opname gudang\n'
      + 'QA-M6-BAD;Material QA rusak;Pcs;-1;1000;Stok awal QA opname gudang\n';
    const preview = await api(A.base, admin.token, 'POST', '/api/import/materials?preview=1', previewCsv, true);
    const pj = preview.json || {};
    const isPreview = pj.preview === true || pj.dry_run === true || pj.mode === 'preview' || pj.pratinjau === true;
    check('M6-1a', 'endpoint pratinjau import ada: POST /api/import/materials?preview=1 -> 200 mode pratinjau + hasil per baris',
      preview.status === 200 && isPreview && Array.isArray(pj.results) && pj.results.length === 3,
      'status=' + preview.status + ' preview-flag=' + isPreview + ' body=' + preview.text.slice(0, 260));
    const previewSaved = await matByCode(A.base, admin.token, 'QA-M6-NEW');
    const auditAfterPreview = (await auditList(A.base, admin.token)).length;
    check('M6-1b', 'pratinjau import TIDAK menyimpan (material baru tidak ada, audit tidak bertambah)',
      !previewSaved && auditAfterPreview === auditBeforePreview,
      'material QA-M6-NEW=' + JSON.stringify(previewSaved) +
      '; audit sebelum=' + auditBeforePreview + ' sesudah=' + auditAfterPreview);
    const rows = Array.isArray(pj.results) ? pj.results : [];
    const dupRow = rows.find(r => /duplikat|sudah ada/i.test(String(r.detail || '')));
    const badRow = rows.find(r => r.status === 'gagal');
    check('M6-2', 'laporan pratinjau per baris menyebut duplikat dan baris ditolak/gagal beserta sebab',
      !!dupRow && !!badRow && String(badRow.detail || '').length > 3,
      'results=' + JSON.stringify(rows).slice(0, 360));
    const auditA3 = await auditList(A.base, admin.token);
    const importAuditOk = auditA3.some(e => /import/.test(e.action || '') && e.before != null && e.after != null &&
      /(stock|stok|last_price|harga|code|kode)/i.test(JSON.stringify(e.after)));
    check('M6-3', 'audit import memuat sebelum/sesudah yang bisa ditelusuri (bukan hanya hitungan sukses/dilewati/gagal)',
      importAuditOk,
      'audit import: ' + JSON.stringify(auditA3.filter(e => /import/.test(e.action || '')).slice(0, 2)).slice(0, 420));

    await attempt('M6-4', 'UI import: pratinjau menampilkan status per baris (duplikat/gagal) sebelum import, tanpa menyimpan', async () => {
      const { ctx, page, reqs } = await loginUi(A.base, 'administrator', ADMIN_PW);
      try {
        await go(page, 'import');
        await page.selectOption('#impKind', 'materials');
        reqs.length = 0;
        const uiCsv = previewCsv.replaceAll('QA-M6-NEW', 'QA-M6-UI-NEW').replaceAll('QA-M6-BAD', 'QA-M6-UI-BAD');
        await page.setInputFiles('#impFile', { name: 'qa-m6.csv', mimeType: 'text/csv', buffer: Buffer.from(uiCsv) });
        await page.waitForTimeout(1500);
        const txt = await page.evaluate(() => (document.getElementById('impPreview')?.innerText || '') +
          ' | ' + (document.getElementById('impResult')?.innerText || ''));
        const savedUi = await matByCode(A.base, admin.token, 'QA-M6-UI-NEW');
        const importReqs = reqs.filter(r => /\/api\/import\//.test(r));
        const ok = /duplikat|sudah ada/i.test(txt) && /gagal|ditolak|tidak valid/i.test(txt) && !savedUi;
        await shot(page, 'hana-g2-import-pratinjau-390');
        return [ok, 'pratinjau="' + txt.replace(/\n/g, ' | ').slice(0, 300) + '"; request import=' +
          (importReqs.join(' | ') || 'tidak ada') + '; tersimpan=' + !!savedUi];
      } finally { await ctx.close(); }
    });
  } catch (e) { check('SETUP-A', 'skenario A (H5+M6) selesai tanpa pengecualian setup', false, e.message); }
  finally { stopServer(A); }

  // =====================================================================
  // SKENARIO B: M2 basis setara + hari kosong bukan nol
  // Solar: bulan lalu tgl 1..DAY = 10 L/hari, sisa bulan lalu 100 L/hari;
  // bulan ini tgl 1 + hari ini = 20 L. Basis setara bulan lalu =
  // 10*DAY L; basis penuh bulan lalu jauh lebih besar.
  // =====================================================================
  const B = await startServer('b');
  try {
    const admin = await loginApi(B.base, 'administrator', ADMIN_PW);
    const spv = await makeUser(B.base, admin.token, '920010', 'spv');
    const prevDays = daysInMonth(PM);
    const seedSolar = async (date, value) => {
      const r = await api(B.base, spv.token, 'POST', '/api/utility', { meter_id: 3, date, value });
      if (r.status >= 300) throw new Error('seed solar ' + date + ' ' + r.status + ' ' + r.text.slice(0, 140));
    };
    for (let d = 1; d <= Math.min(DAY, prevDays); d++) await seedSolar(dstr(PM, d), 10);
    for (let d = DAY + 1; d <= prevDays; d++) await seedSolar(dstr(PM, d), 100);
    if (DAY > 1) await seedSolar(dstr(MONTH, 1), 20);
    await seedSolar(TD, 20);
    const tariffSolar = 15500;
    const expectedPrevSame = 10 * Math.min(DAY, prevDays) * tariffSolar;
    const expectedCurrent = (DAY > 1 ? 40 : 20) * tariffSolar;
    const emptyDate = DAY > 2 ? dstr(MONTH, 2) : shift(TD, 1).slice(0, 7) === MONTH ? shift(TD, 1) : dstr(MONTH, 2);
    console.log('# M2 bulan ini', MONTH, 'hari ke-' + DAY, 'bulan lalu', PM,
      'basis setara diharapkan Rp' + expectedPrevSame, 'bulan ini Rp' + expectedCurrent, 'hari kosong', emptyDate);

    const ov = (await api(B.base, spv.token, 'GET', '/api/overview')).json || {};
    const sameField = deepFind(ov, /prev.*(same|setara|periode)|same.*prev|setara/i, v => near(v, expectedPrevSame));
    const labelApi = deepStrings(ov).some(s => /periode yang sama|tanggal yang sama|basis setara/i.test(s) ||
      new RegExp('1\\s*[–-]\\s*' + DAY).test(s));
    const prevRedefined = near(ov.utility_prev_month, expectedPrevSame) && labelApi;
    check('M2-1', 'API overview: pembanding bulan lalu basis setara (tgl 1–' + DAY + ' vs 1–' + DAY + ') + label basis',
      (!!sameField && labelApi) || prevRedefined,
      'utility_month=' + ov.utility_month + ' (diharapkan ' + expectedCurrent + ') utility_prev_month=' +
      ov.utility_prev_month + ' basis-setara diharapkan=' + expectedPrevSame +
      '; field setara=' + JSON.stringify(sameField) + ' label=' + labelApi);
    const monthly = (await api(B.base, spv.token, 'GET', '/api/report/monthly?month=' + MONTH)).json || {};
    const monthlySame = deepFind(monthly, /prev.*(same|setara|periode)|same.*prev|setara/i, v => near(v, expectedPrevSame));
    const monthlyLabel = deepStrings(monthly).some(s => /periode yang sama|tanggal yang sama|basis setara/i.test(s));
    check('M2-2', 'laporan bulanan bulan berjalan: pembanding basis setara terlabel, bukan bulan lalu penuh',
      !!monthlySame && monthlyLabel,
      'total=' + monthly.total_utility_cost + ' prev_month_total=' + monthly.prev_month_total_utility_cost +
      ' basis-setara diharapkan=' + expectedPrevSame + '; field=' + JSON.stringify(monthlySame) + ' label=' + monthlyLabel);
    const trend = Array.isArray(monthly.trend_daily) ? monthly.trend_daily : [];
    const emptyTrend = trend.find(t => t.date === emptyDate);
    check('M2-3', 'hari kosong di tren laporan bulanan bukan nol (null/belum diisi)',
      !!emptyTrend && (emptyTrend.cost === null || /belum/i.test(String(emptyTrend.status || ''))),
      'trend ' + emptyDate + '=' + JSON.stringify(emptyTrend));
    const csv = await api(B.base, spv.token, 'GET', '/api/export/report?period=monthly&month=' + MONTH + '&format=csv');
    const csvLine = csv.text.split(/\r?\n/).find(l => l.includes(emptyDate)) || '';
    check('M2-4', 'ekspor CSV bulanan: hari kosong tertulis belum diisi/kosong, bukan Rp0',
      !!csvLine && !/Rp0(?![\d.])/.test(csvLine) && /belum|;{2}/.test(csvLine),
      'baris ' + emptyDate + ': "' + csvLine.slice(0, 200) + '"');
    const days30 = Array.isArray(ov.days30) ? ov.days30 : [];
    const empty30 = days30.find(t => t.date === emptyDate);
    check('M2-5', 'days30 overview: hari kosong utility_cost/POC null atau berstatus belum diisi, bukan 0',
      !!empty30 && (empty30.utility_cost === null || /belum/i.test(String(empty30.status || ''))) &&
        (empty30.poc === null || empty30.poc === undefined || /belum/i.test(String(empty30.poc_status || empty30.status || ''))),
      'days30 ' + emptyDate + '=' + JSON.stringify(empty30));

    await attempt('M2-6', 'UI: label basis setara tampil (Beranda Bulan / Ringkasan), bukan "dari bulan lalu" parsial-vs-penuh', async () => {
      const { ctx, page } = await loginUi(B.base, '920010', USER_PW);
      try {
        await page.click('#utilPeriod button[data-period="month"]');
        await page.waitForTimeout(700);
        const beranda = await page.evaluate(() => (document.querySelector('[data-screen="beranda"]')?.innerText || '') +
          ' | ' + [...document.querySelectorAll('#uboxList .ubox')].map(b => b.getAttribute('aria-label') || '').join(' | '));
        await go(page, 'laporan');
        const laporan = await page.evaluate(() => document.querySelector('[data-screen="laporan"]')?.innerText || '');
        const all = beranda + '\n' + laporan;
        const ok = /periode yang sama|tanggal yang sama|basis setara/i.test(all) ||
          new RegExp('1\\s*[–-]\\s*' + DAY + '[^\\n]{0,40}(vs|dibanding|banding)', 'i').test(all);
        await shot(page, 'hana-g2-basis-setara-390');
        return [ok, 'teks pembanding: "' + (all.match(/[^\n]*(bulan lalu|periode yang sama|tanggal yang sama)[^\n]*/gi) || []).slice(0, 4).join(' | ').slice(0, 320) + '"'];
      } finally { await ctx.close(); }
    });
  } catch (e) { check('SETUP-B', 'skenario B (M2) selesai tanpa pengecualian setup', false, e.message); }
  finally { stopServer(B); }

  // =====================================================================
  // SKENARIO C: M7 anggaran + tarif (Gas LPG) + histori + donut anggaran
  // =====================================================================
  const C = await startServer('c');
  try {
    const admin = await loginApi(C.base, 'administrator', ADMIN_PW);
    const op = await makeUser(C.base, admin.token, '920020', 'operator');
    const sp = await makeUser(C.base, admin.token, '920021', 'sparepart');
    // histori gas tarif lama 19.279: H-2 dan H-1 masing-masing 10 kg
    for (const d of [shift(TD, -2), YD]) {
      const r = await api(C.base, op.token, 'POST', '/api/utility', { meter_id: 2, date: d, value: 10 });
      if (r.status >= 300) throw new Error('seed gas ' + d + ' ' + r.text.slice(0, 140));
    }
    const seedMat = await importMaterialsReasoned(C.base, admin.token,
      [['QA-M7-MAT', 'Material QA anggaran', 'Pcs', 100, 1000]]);
    if (seedMat.status >= 300) throw new Error('seed material C gagal ' + seedMat.text.slice(0, 160));
    const m7mat = await matByCode(C.base, admin.token, 'QA-M7-MAT');
    const reqA = await api(C.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: m7mat.id, qty: 25, reason: 'Uji anggaran disetujui', job_ref: 'QA-M7', date: TD });
    const apprA = await api(C.base, sp.token, 'POST', '/api/sparepart/issue/' + reqA.json.id + '/approve', {});
    const reqP = await api(C.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: m7mat.id, qty: 25, reason: 'Uji anggaran menunggu', job_ref: 'QA-M7', date: TD });
    if (apprA.status >= 300 || reqP.status >= 300) throw new Error('seed issue C gagal approve=' + apprA.status + ' pending=' + reqP.status);

    const budgetCandidates = [
      ['PUT', '/api/config/budget', { amount: 100000, monthly_budget: 100000, sparepart_budget_monthly: 100000, reason: 'Anggaran QA disetujui owner' }],
      ['POST', '/api/config/budget', { amount: 100000, monthly_budget: 100000, sparepart_budget_monthly: 100000, reason: 'Anggaran QA disetujui owner' }],
      ['PUT', '/api/config', { sparepart_budget_monthly: 100000, budget_monthly: 100000, anggaran_sparepart_bulanan: 100000, reason: 'Anggaran QA disetujui owner' }],
    ];
    const tariffCandidates = [
      ['PUT', '/api/config/meters/2/tariff', { tariff: 20000, reason: 'Tarif gas QA SK baru' }],
      ['POST', '/api/config/meters/2/tariff', { tariff: 20000, reason: 'Tarif gas QA SK baru' }],
      ['PUT', '/api/config/tariffs/2', { tariff: 20000, reason: 'Tarif gas QA SK baru' }],
    ];
    const tryCandidates = async (tok, cands) => {
      const tried = [];
      for (const [m, p, body] of cands) {
        const r = await api(C.base, tok, m, p, body);
        tried.push(m + ' ' + p + '->' + r.status);
        if (r.status !== 404 && r.status !== 405) return { r, tried, used: [m, p, body] };
      }
      return { r: null, tried, used: null };
    };

    // operator + tanpa alasan harus ditolak SEBELUM perubahan sah
    const opBudget = await tryCandidates(op.token, budgetCandidates);
    const opTariff = await tryCandidates(op.token, tariffCandidates);
    check('M7-1', 'operator ditolak 403 mengatur anggaran dan tarif (endpoint ada, bukan 404)',
      !!opBudget.r && opBudget.r.status === 403 && !!opTariff.r && opTariff.r.status === 403,
      'anggaran operator: ' + opBudget.tried.join(', ') + '; tarif operator: ' + opTariff.tried.join(', '));

    const budgetSet = await tryCandidates(admin.token, budgetCandidates);
    const cfgAfterBudget = (await api(C.base, admin.token, 'GET', '/api/config')).json || {};
    const budgetField = deepFind(cfgAfterBudget, /budget|anggaran/i, v => near(v, 100000));
    check('M7-2', 'Administrator bisa mengatur anggaran sparepart bulanan Rp100.000 dan terbaca di /api/config',
      !!budgetSet.r && budgetSet.r.status < 300 && !!budgetField,
      'dicoba: ' + budgetSet.tried.join(', ') + '; field=' + JSON.stringify(budgetField) +
      ' config=' + JSON.stringify(cfgAfterBudget).slice(0, 240));

    const tariffSet = await tryCandidates(admin.token, tariffCandidates);
    const metersAfter = (await api(C.base, admin.token, 'GET', '/api/meters')).json || [];
    const gasMeter = (Array.isArray(metersAfter) ? metersAfter : []).find(m => m.id === 2) || {};
    check('M7-3', 'Administrator bisa mengatur tarif Gas LPG menjadi Rp20.000/kg dan terbaca di /api/meters',
      !!tariffSet.r && tariffSet.r.status < 300 && near(gasMeter.tariff, 20000),
      'dicoba: ' + tariffSet.tried.join(', ') + '; gas=' + JSON.stringify(gasMeter));
    const auditC = await auditList(C.base, admin.token);
    const budgetAudit = auditC.find(e => /anggaran|budget/i.test(JSON.stringify(e)) && e.before != null && e.after != null && /owner/i.test(e.reason || ''));
    const tariffAudit = auditC.find(e => /tarif/i.test(JSON.stringify(e)) && e.before != null && e.after != null && /SK baru/i.test(e.reason || ''));
    check('M7-4', 'perubahan anggaran + tarif tercatat audit beralasan dengan sebelum/sesudah',
      !!budgetAudit && !!tariffAudit,
      'audit anggaran=' + (budgetAudit ? 'ada' : 'tidak ada') + ' tarif=' + (tariffAudit ? 'ada' : 'tidak ada') +
      '; audit terbaru: ' + JSON.stringify(auditC.slice(0, 3)).slice(0, 320));

    // histori: biaya lama tetap 10x19.279, biaya hari ini tarif baru
    const gasToday = await api(C.base, op.token, 'POST', '/api/utility', { meter_id: 2, date: TD, value: 10 });
    const readings = (await api(C.base, admin.token, 'GET', '/api/utility')).json || [];
    const gasOld = readings.filter(r => r.meter_id === 2 && r.date < TD);
    const gasNew = readings.find(r => r.meter_id === 2 && r.date === TD);
    check('M7-5', 'histori biaya gas tidak berubah sesudah tarif berubah; biaya baru memakai tarif baru',
      gasOld.length === 2 && gasOld.every(r => near(r.cost, 192790)) && !!gasNew && near(gasNew.cost, 200000),
      'lama=' + JSON.stringify(gasOld.map(r => ({ date: r.date, cost: r.cost }))) +
      ' baru=' + JSON.stringify(gasNew && { date: gasNew.date, cost: gasNew.cost }) +
      ' post hari ini=' + gasToday.status);

    await attempt('M7-6', 'UI Pengaturan: pilihan tarif memuat Gas LPG dan ada pengaturan anggaran + tarif', async () => {
      const { ctx, page } = await loginUi(C.base, 'administrator', ADMIN_PW);
      try {
        await go(page, 'pengaturan');
        const info = await page.evaluate(() => {
          const scr = document.querySelector('[data-screen="pengaturan"]');
          const opts = [...scr.querySelectorAll('select option')].map(o => o.textContent.trim());
          return { text: scr.innerText || '', opts };
        });
        const ok = /anggaran/i.test(info.text) && /tarif/i.test(info.text) &&
          info.opts.some(o => /gas|lpg/i.test(o));
        await shot(page, 'hana-g2-pengaturan-tarif-390');
        return [ok, 'opsi select=' + JSON.stringify(info.opts) + '; teks="' +
          info.text.replace(/\n/g, ' | ').slice(0, 280) + '"'];
      } finally { await ctx.close(); }
    });
    await attempt('M7-7', 'donut Beranda beralih basis ke anggaran: 25% dari anggaran Rp100.000 (disetujui Rp25.000)', async () => {
      const { ctx, page } = await loginUi(C.base, '920020', USER_PW);
      try {
        const txt = await page.evaluate(() => (document.getElementById('costBody')?.innerText || '') + ' | ' +
          (document.querySelector('#costBody .ring')?.getAttribute('aria-label') || ''));
        const ok = /25\s*%/.test(txt) && /anggaran/i.test(txt) && !/dari permintaan/i.test(txt);
        await shot(page, 'hana-g2-donut-anggaran-390');
        return [ok, 'costBody="' + txt.replace(/\n/g, ' | ').slice(0, 320) + '"'];
      } finally { await ctx.close(); }
    });
  } catch (e) { check('SETUP-C', 'skenario C (M7) selesai tanpa pengecualian setup', false, e.message); }
  finally { stopServer(C); }

  // =====================================================================
  // SKENARIO D: REGRESI rumus total 5 meter, POC bulanan,
  // Beranda Bulan = Laporan, donut basis permintaan (anggaran belum diatur)
  // =====================================================================
  const D = await startServer('d');
  try {
    const admin = await loginApi(D.base, 'administrator', ADMIN_PW);
    const op = await makeUser(D.base, admin.token, '920030', 'operator');
    const sp = await makeUser(D.base, admin.token, '920031', 'sparepart');
    // baseline kemarin meter aliran; hari ini 5 meter sekaligus (batch)
    for (const [mid, v] of [[4, 100], [5, 200], [1, 466.3]]) {
      const r = await api(D.base, op.token, 'POST', '/api/utility', { meter_id: mid, date: YD, value: v });
      if (r.status >= 300) throw new Error('baseline meter ' + mid + ' ' + r.text.slice(0, 140));
    }
    const batch = await api(D.base, op.token, 'POST', '/api/utility/batch', { date: TD, readings: [
      { meter_id: 4, value: 101 }, { meter_id: 5, value: 201 }, { meter_id: 1, value: 475 },
      { meter_id: 2, value: 120 }, { meter_id: 3, value: 90 }] });
    const expectedTotal = 1 * 1000 * 1553.67 + 1 * 1000 * 1035.78 + 8.7 * 20000 + 120 * 19279 + 90 * 15500;
    check('REG-1', 'rumus total utility 5 meter: WBP+LWBP (x1000) + PDAM + Gas kg + Solar = Rp' + expectedTotal.toLocaleString('id-ID'),
      batch.status < 300 && near(batch.json && batch.json.total_cost, expectedTotal),
      'batch=' + batch.status + ' total_cost=' + (batch.json && batch.json.total_cost) +
      ' diharapkan=' + expectedTotal);
    const monthly = (await api(D.base, admin.token, 'GET', '/api/report/monthly?month=' + MONTH)).json || {};
    check('REG-2', 'total laporan bulanan = total batch hari ini (baseline kemarin biaya 0)',
      near(monthly.total_utility_cost, expectedTotal),
      'monthly.total_utility_cost=' + monthly.total_utility_cost + ' diharapkan=' + expectedTotal);
    if (DAY > 1) {
      const p1 = await api(D.base, op.token, 'POST', '/api/poc', { date: dstr(MONTH, 1), pcs: 1000 });
      if (p1.status >= 300) throw new Error('seed POC tgl1 ' + p1.text.slice(0, 140));
    }
    const pToday = await api(D.base, op.token, 'POST', '/api/poc', { date: TD, pcs: 2000 });
    if (pToday.status >= 300) throw new Error('seed POC hari ini ' + pToday.text.slice(0, 140));
    const expectedPoc = DAY > 1 ? 3000 : 2000;
    const monthly2 = (await api(D.base, admin.token, 'GET', '/api/report/monthly?month=' + MONTH)).json || {};
    const ovD = (await api(D.base, admin.token, 'GET', '/api/overview')).json || {};
    check('REG-3', 'POC bulanan: laporan + overview = ' + expectedPoc + ' pcs',
      monthly2.poc_total_pcs === expectedPoc && ovD.poc_month === expectedPoc,
      'laporan poc_total_pcs=' + monthly2.poc_total_pcs + ' overview poc_month=' + ovD.poc_month);
    // donut basis permintaan: disetujui 30.000, menunggu 10.000 -> 75%
    await importMaterialsReasoned(D.base, admin.token, [['QA-REG-MAT', 'Material QA regresi', 'Pcs', 100, 1000]]);
    const regMat = await matByCode(D.base, admin.token, 'QA-REG-MAT');
    const r30 = await api(D.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: regMat.id, qty: 30, reason: 'Regresi donut disetujui', job_ref: 'QA-REG', date: TD });
    await api(D.base, sp.token, 'POST', '/api/sparepart/issue/' + r30.json.id + '/approve', {});
    await api(D.base, op.token, 'POST', '/api/sparepart/issue',
      { material_id: regMat.id, qty: 10, reason: 'Regresi donut menunggu', job_ref: 'QA-REG', date: TD });

    await attempt('REG-4', 'Beranda tab Bulan = Laporan bulanan (Listrik 2.000 kWh, Air 8,7, Gas 120, Solar 90)', async () => {
      const { ctx, page } = await loginUi(D.base, '920030', USER_PW);
      try {
        await page.click('#utilPeriod button[data-period="month"]');
        await page.waitForTimeout(700);
        const txt = await page.evaluate(() => document.getElementById('uboxList')?.innerText || '');
        const repMeters = Object.fromEntries((monthly2.meters || []).map(m => [m.meter_id, m.usage]));
        const reportOk = near(repMeters[4] + repMeters[5], 2000) && near(repMeters[1], 8.7, 0.01) &&
          near(repMeters[2], 120) && near(repMeters[3], 90);
        const uiOk = /2\.000/.test(txt) && /8,7/.test(txt) && /120/.test(txt) && /90/.test(txt);
        await shot(page, 'hana-g2-beranda-bulan-390');
        return [reportOk && uiOk, 'ubox Bulan="' + txt.replace(/\n/g, ' | ').slice(0, 300) +
          '"; laporan per meter=' + JSON.stringify(repMeters)];
      } finally { await ctx.close(); }
    });
    await attempt('REG-5', 'donut basis jujur saat anggaran belum diatur: 75% dari permintaan bulan ini disetujui', async () => {
      const { ctx, page } = await loginUi(D.base, '920030', USER_PW);
      try {
        const txt = await page.evaluate(() => (document.getElementById('costBody')?.innerText || '') + ' | ' +
          (document.querySelector('#costBody .ring')?.getAttribute('aria-label') || ''));
        const ok = /75\s*%/.test(txt) && /dari permintaan bulan ini disetujui/i.test(txt);
        await shot(page, 'hana-g2-donut-permintaan-390');
        return [ok, 'costBody="' + txt.replace(/\n/g, ' | ').slice(0, 320) + '"'];
      } finally { await ctx.close(); }
    });
  } catch (e) { check('SETUP-D', 'skenario D (regresi) selesai tanpa pengecualian setup', false, e.message); }
  finally { stopServer(D); }
} finally {
  await browser.close().catch(() => {});
}

const fails = results.filter(r => !r.ok);
const summary = {
  probe: 'hana-gerbang2', binary: BIN, binary_how: BIN_HOW, version: versionSeen, date_wita: TD,
  total: results.length, pass: results.length - fails.length, fail: fails.length,
  verdict: fails.length ? 'NEEDS WORK (RED)' : 'SEMUA LULUS (tetap perlu tinjauan screenshot Hana)',
  results,
};
fs.writeFileSync(path.join(HERE, 'hana-gerbang2-results.json'), JSON.stringify(summary, null, 2));
console.log('\n=== HANA GERBANG 2:', summary.pass + '/' + summary.total, 'PASS,', summary.fail, 'FAIL —', summary.verdict, '===');
if (fails.length) console.log('GAGAL:', fails.map(f => f.id).join(', '));
process.exit(fails.length ? 1 : 0);
