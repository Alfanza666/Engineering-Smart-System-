// ESS feedback owner — uji Playwright Reality Checker (Hana, default NEEDS WORK).
// Pola mengikuti qa/transform-test.mjs: playwright-core lokal, check() -> test-results.json,
// screenshot 390px + desktop ke qa/feedback/, exit 1 bila ada FAIL.
//
// JALANKAN HANYA DI STAGING LOKAL (akun uji dibuat/direset, data uji ditulis):
//   ESS_BASE=http://127.0.0.1:3325 ESS_ADMIN_PASS='...' node qa/feedback-test.mjs
// Env opsional:
//   ESS_ADMIN_USER   (default administrator)
//   ESS_ADMIN_CRED_FILE (file kredensial staging berisi baris "password: ...",
//                        default /tmp/ess-staging/cred.txt bila ada)
//   ESS_TEST_PASS    kata sandi akun uji (default UjiFeedback123!)
//   ESS_REF          gambar referensi beranda (default ~/workspace/user/files/209977_0_iyy1.png)
//   ESS_REF_UTILITY  gambar 3 referensi form utility owner (WAJIB disediakan integrator;
//                    tanpa ini cek berdampingan form utility = FAIL bukti hilang)
//   ESS_ALLOW_REMOTE=1  izinkan base non-localhost (TETAP menolak ess.alfanza.my.id)
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
import os from 'os';
import path from 'path';

const QA = new URL('.', import.meta.url).pathname + 'feedback/';
fs.mkdirSync(QA, { recursive: true });
const BASE = (process.env.ESS_BASE || 'http://127.0.0.1:3325').replace(/\/$/, '');
const host = new URL(BASE).hostname;
if (host === 'ess.alfanza.my.id') { console.error('DITOLAK: jangan uji tulis di live ess.alfanza.my.id'); process.exit(2); }
if (!['127.0.0.1', 'localhost', '::1'].includes(host) && process.env.ESS_ALLOW_REMOTE !== '1') {
  console.error('DITOLAK: base bukan localhost. Set ESS_ALLOW_REMOTE=1 hanya untuk staging non-produksi.'); process.exit(2);
}
const ADMIN_USER = process.env.ESS_ADMIN_USER || 'administrator';
let adminPw = process.env.ESS_ADMIN_PASS || '';
if (!adminPw) {
  const credFile = process.env.ESS_ADMIN_CRED_FILE || '/tmp/ess-staging/cred.txt';
  if (fs.existsSync(credFile)) {
    const line = fs.readFileSync(credFile, 'utf8').split('\n').find(l => l.startsWith('password:'));
    if (line) adminPw = line.split(':').slice(1).join(':').trim();
  }
}
if (!adminPw) { console.error('ESS_ADMIN_PASS / file kredensial staging tidak ada'); process.exit(2); }
const TEST_PASS = process.env.ESS_TEST_PASS || 'UjiFeedback123!';
const TEST_PASS_FINAL = TEST_PASS + 'Baru9';
const REF = process.env.ESS_REF || path.join(os.homedir(), 'workspace/user/files/209977_0_iyy1.png');
const REF_UTILITY = process.env.ESS_REF_UTILITY || '';

// Role wajib feedback owner. candidates = nilai role yang dicoba ke API buat akun,
// urut dari yang paling mungkin; yang diterima dicatat sebagai bukti kontrak role.
const ROLES = [
  { key: 'operator', label: /operator/i, name: 'QA Operator', nik: '900001', candidates: ['operator'] },
  { key: 'spv', label: /\bspv\b|supervisor/i, name: 'QA SPV', nik: '900002', candidates: ['spv', 'supervisor', 'SPV'] },
  { key: 'shift-leader', label: /shift\s*leader/i, name: 'QA Shift Leader', nik: '900003', candidates: ['shift_leader', 'shift leader', 'shiftleader', 'Shift Leader'] },
  { key: 'admin-sparepart', label: /admin\s*sparepart/i, name: 'QA Admin Sparepart', nik: '900004', candidates: ['sparepart', 'admin sparepart', 'admin_sparepart'] },
  { key: 'management', label: /management|manajemen/i, name: 'QA Management', nik: '900005', candidates: ['management', 'manajemen', 'Management'] },
  { key: 'administrator', label: /administrator/i, name: 'QA Administrator', nik: '900006', candidates: ['administrator', 'admin'] },
];

const results = []; const errors = []; const evidence = { base: BASE, roles: {}, apiMatrix: {}, screenshots: [] };
function check(name, ok, detail = '') {
  results.push({ name, ok: !!ok, detail: String(detail).slice(0, 400) });
  console.log((ok ? 'PASS' : 'FAIL'), name, detail ? '— ' + String(detail).slice(0, 160) : '');
}
async function step(name, fn) {
  try { return await fn(); }
  catch (e) { check(name, false, 'exception: ' + (e && e.message ? e.message.split('\n')[0] : e)); return null; }
}

// ---------- API helper ----------
async function api(token, method, p, body, raw) {
  const r = await fetch(BASE + p, {
    method,
    headers: { ...(token ? { Authorization: 'Bearer ' + token } : {}), ...(raw ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : (raw ? body : JSON.stringify(body)),
  });
  const text = await r.text();
  let json = null; try { json = JSON.parse(text); } catch { /* bukan JSON */ }
  return { status: r.status, json, text };
}
async function apiLogin(username, password) {
  const r = await api(null, 'POST', '/api/login', { username, password });
  return r.status === 200 && r.json && r.json.token ? { token: r.json.token, me: r.json } : null;
}
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shiftDay = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const rpFmt = n => 'Rp' + Math.round(n).toLocaleString('id-ID');

// ---------- Provisioning akun uji per role (login NIK) ----------
const admin = await apiLogin(ADMIN_USER, adminPw);
check('FB-00 login API Administrator staging', !!admin, admin ? 'role=' + admin.me.role : 'gagal, cek ESS_ADMIN_PASS');
if (!admin) { fs.writeFileSync(QA + 'test-results.json', JSON.stringify({ results, errors, evidence }, null, 2)); process.exit(1); }

for (const role of ROLES) {
  let accepted = null;
  for (const cand of role.candidates) {
    const r = await api(admin.token, 'POST', '/api/users',
      { username: role.nik, name: role.name, role: cand, password: TEST_PASS });
    if (r.status === 201) { accepted = cand; break; }
    if (r.status === 409) { // akun uji sudah ada: reset kata sandi, role lama dipertahankan
      const rr = await api(admin.token, 'POST', `/api/users/${role.nik}/reset-password`, { password: TEST_PASS });
      if (rr.status === 200) { accepted = '(sudah ada, reset pw; kandidat ' + cand + ')'; break; }
    }
  }
  role.acceptedRole = accepted;
  let sess = accepted ? await apiLogin(role.nik, TEST_PASS) : null;
  if (sess && sess.me.must_change_password) {
    await api(sess.token, 'POST', '/api/change-password', { old_password: TEST_PASS, new_password: TEST_PASS_FINAL });
    sess = await apiLogin(role.nik, TEST_PASS_FINAL);
  }
  role.token = sess && sess.token; role.me = sess && sess.me;
  evidence.roles[role.key] = { nik: role.nik, acceptedRole: accepted, apiRole: sess ? sess.me.role : null, apiName: sess ? sess.me.name : null };
  check(`FB-01 akun+login NIK role ${role.key}`, !!sess,
    sess ? `nik=${role.nik} role_api=${sess.me.role} nama=${sess.me.name}` : 'API menolak semua kandidat role: ' + role.candidates.join(','));
  if (sess) check(`FB-01b label role ${role.key} benar`, role.label.test(String(sess.me.role_label || sess.me.role || '')),
    'role_label=' + (sess.me.role_label || sess.me.role));
}

// ---------- Seed data uji minimal (hanya bila staging kosong) ----------
await step('FB-02 seed material uji', async () => {
  const mats = (await api(admin.token, 'GET', '/api/materials')).json || [];
  if (Array.isArray(mats) && mats.length < 3) {
    const csv = 'code;name;unit;stock;last_price\n' +
      'QA-BRG-001;Bearing QA 6204;Pcs;20;150000\n' +
      'QA-BRG-002;Baut QA M8;Pcs;100;5000\n' +
      'QA-BRG-003;Oli QA Hidrolik;Liter;50;45000\n';
    const r = await api(admin.token, 'POST', '/api/import/materials', csv, true);
    check('FB-02 seed material uji via import', r.status < 300, 'status=' + r.status);
  } else check('FB-02 material staging cukup', true, 'jumlah=' + (mats || []).length);
});
const materials = (await api(admin.token, 'GET', '/api/materials')).json || [];
const mat = materials.find(m => m.stock > 2 && m.last_price > 0) || materials[0] || null;
evidence.materialUji = mat ? { id: mat.id, code: mat.code, name: mat.name, unit: mat.unit, stock: mat.stock, price: mat.last_price } : null;

// Chart butuh data: bila utility <2 hari berdata, isi gas 3 hari terakhir sbg operator.
await step('FB-03 seed utility untuk chart', async () => {
  const op = ROLES[0];
  const rows = (await api(admin.token, 'GET', '/api/utility')).json || [];
  const days = new Set(rows.map(r => r.date));
  if (days.size >= 2 || !op.token) { check('FB-03 data chart cukup', days.size >= 2, 'hari berdata=' + days.size); return; }
  let ok = 0;
  for (let i = 2; i >= 0; i--) {
    const d = shiftDay(todayWITA(), -i);
    if (!rows.some(r => r.meter_id === 2 && r.date === d)) {
      const r = await api(op.token, 'POST', '/api/utility', { meter_id: 2, date: d, value: 180 + i * 7 });
      if (r.status === 201) ok++;
    }
  }
  check('FB-03 seed utility gas 3 hari', ok > 0, 'tersimpan=' + ok);
});

// ---------- API: Input Barang Masuk hanya Admin Sparepart ----------
if (mat) {
  for (const role of ROLES) {
    if (!role.token) { check(`FB-04 API stock-in role ${role.key}`, false, 'tidak ada sesi (role belum ada)'); continue; }
    const r = await api(role.token, 'POST', '/api/sparepart/stock-in',
      { material_id: mat.id, qty: 1, note: 'QA feedback stock-in ' + role.key, date: todayWITA() });
    evidence.apiMatrix['stock-in:' + role.key] = r.status;
    const expect = role.key === 'admin-sparepart' ? 201 : 403;
    check(`FB-04 API stock-in ${role.key} = ${expect}`, r.status === expect, 'status=' + r.status);
  }
  // Matriks hak lain dicatat sebagai bukti (keputusan hak SPV/Shift/Management belum
  // ditetapkan owner; QA tidak mengarang ekspektasi, integrator wajib konfirmasi).
  for (const role of ROLES) {
    if (!role.token) continue;
    const u = await api(role.token, 'POST', '/api/utility/preview?meter_id=2&date=' + todayWITA() + '&value=1');
    const users = await api(role.token, 'GET', '/api/users');
    evidence.apiMatrix['utility-preview:' + role.key] = u.status;
    evidence.apiMatrix['users-list:' + role.key] = users.status;
    check(`FB-04b API daftar pengguna ${role.key} ${role.key === 'administrator' ? 'boleh' : '403'}`,
      role.key === 'administrator' ? users.status === 200 : users.status === 403, 'status=' + users.status);
  }
}

// ---------- Browser ----------
const browser = await chromium.launch({
  executablePath: process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell',
});
async function shot(page, name, fullPage = true) {
  await page.waitForTimeout(350);
  await page.screenshot({ path: QA + name, fullPage });
  evidence.screenshots.push(name);
}
async function loginUI(ctx, username, password, tag) {
  const page = await ctx.newPage();
  page.on('pageerror', e => errors.push(tag + ': ' + String(e)));
  page.on('console', m => { if (m.type() === 'error') errors.push(tag + ' console: ' + m.text()); });
  page.on('dialog', d => d.accept());
  await page.goto(BASE, { waitUntil: 'networkidle' });
  const userField = page.locator('#username, input[autocomplete="username"], input[name="nik"], #nik').first();
  await userField.fill(username);
  await page.locator('#pass, input[type="password"]').first().fill(password);
  await page.locator('#loginBtn, button[type="submit"]').first().click();
  await page.waitForSelector('[data-screen="beranda"].active, .screen.active, main', { timeout: 10000 });
  await page.waitForTimeout(900);
  return page;
}
const visibleText = page => page.evaluate(() => document.body.innerText || '');
async function clickText(page, re, scope) {
  const loc = (scope || page).locator('button, a, [role="button"], [data-nav], [data-go]').filter({ hasText: re });
  const n = await loc.count();
  for (let i = 0; i < n; i++) if (await loc.nth(i).isVisible()) { await loc.nth(i).click(); await page.waitForTimeout(600); return true; }
  return false;
}
const overflow = page => page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth + 1);

// Login tiap role: screenshot 390 + desktop, nama + role tampil.
const pages390 = {};
for (const role of ROLES) {
  if (!role.token) { check(`FB-05 UI login ${role.key} 390px`, false, 'role belum bisa dibuat, UI tidak teruji'); continue; }
  await step(`FB-05 UI login ${role.key}`, async () => {
    const mob = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
    const page = await loginUI(mob, role.nik, TEST_PASS_FINAL, role.key + '-390');
    pages390[role.key] = page;
    const txt = await visibleText(page);
    check(`FB-05 UI login NIK ${role.key} 390px`, txt.length > 50);
    check(`FB-05b nama tampil ${role.key} (390px, tanpa buka profil)`, txt.includes(role.name),
      txt.includes(role.name) ? '' : 'nama hanya di profil/sidebar = tidak terlihat di mobile');
    check(`FB-05c label role tampil ${role.key}`, role.label.test(txt));
    check(`FB-05d tanpa overflow horizontal ${role.key} 390px`, !(await overflow(page)));
    await shot(page, `beranda-${role.key}-390.png`);
    const desk = await browser.newContext({ viewport: { width: 1440, height: 900 }, timezoneId: 'Asia/Makassar' });
    const dp = await loginUI(desk, role.nik, TEST_PASS_FINAL, role.key + '-desktop');
    check(`FB-05e nama tampil ${role.key} desktop`, (await visibleText(dp)).includes(role.name));
    await shot(dp, `beranda-${role.key}-desktop.png`);
    await desk.close();
  });
}

const op = pages390['operator'];
if (op) {
  // Nav bar tengah = quick action.
  await step('FB-06 nav tengah quick action', async () => {
    const nav = op.locator('#bottomNav, .bottomnav, nav').filter({ has: op.locator('button') }).last();
    const btns = nav.locator('button');
    const count = await btns.count();
    const labels = [];
    for (let i = 0; i < count; i++) labels.push((await btns.nth(i).innerText()).replace(/\s+/g, ' ').trim());
    evidence.bottomNavOperator = labels;
    check('FB-06 bottom nav tampil 390px', count >= 3, labels.join(' | '));
    const mid = btns.nth(Math.floor(count / 2));
    const midLabel = labels[Math.floor(count / 2)] || '';
    await mid.click(); await op.waitForTimeout(700);
    const txt = await visibleText(op);
    const hasUtil = /input utility/i.test(txt);
    const hasSpare = /input (penggunaan|pemakaian) sparepart/i.test(txt);
    check('FB-06b tombol tengah membuka quick action (Input Utility + Input Penggunaan Sparepart)',
      hasUtil && hasSpare, `tengah="${midLabel}" utility=${hasUtil} sparepart=${hasSpare}`);
    await shot(op, 'quick-action-operator-390.png', false);
    // Quick action -> form utility
    if (hasUtil && await clickText(op, /input utility/i)) {
      check('FB-06c quick action Input Utility membuka form utility',
        /utility/i.test(await visibleText(op)) && await op.locator('[data-screen="utility"] [data-uinput]').first().isVisible());
      await shot(op, 'utility-operator-390.png');
    } else check('FB-06c quick action Input Utility membuka form utility', false, 'aksi tidak ditemukan');
  });

  // Form utility pola gambar 3: seksi bernomor, badge lengkap, panel konsumsi, simpan semua.
  await step('FB-07 form utility pola gambar 3', async () => {
    await op.evaluate(() => { location.hash = '#utility'; }); await op.waitForTimeout(800);
    const form = op.locator('[data-screen="utility"], main').first();
    const txt = await form.innerText();
    const numbered = (txt.match(/(^|\n)\s*[1-9]\s*[.)]\s+\S/g) || []).length;
    check('FB-07 seksi utility bernomor (>=3)', numbered >= 3, 'terdeteksi=' + numbered);
    check('FB-07b badge kelengkapan utility', /lengkap|\d+\s*\/\s*\d+\s*(meter|terisi|lengkap)|terisi\s*\d+/i.test(txt),
      'cari pola n/n atau "lengkap"');
    // Isi tanggal kosong terdekat (<=14 hari ke belakang) dari API agar simpan semua nyata.
    const rows = (await api(admin.token, 'GET', '/api/utility')).json || [];
    let date = todayWITA();
    for (let i = 0; i <= 14; i++) { const d = shiftDay(todayWITA(), -i); if (!rows.some(r => r.date === d)) { date = d; break; } date = d; }
    evidence.utilityTestDate = date;
    if (await op.locator('#udate').count()) { await op.fill('#udate', date); await op.waitForTimeout(500); }
    const inputs = op.locator('[data-uinput]:not([disabled])');
    const nIn = await inputs.count();
    let filled = 0;
    for (let i = 0; i < nIn; i++) {
      const mid = await inputs.nth(i).getAttribute('data-uinput');
      const last = rows.filter(r => r.meter_id === +mid && r.date < date).sort((a, b) => a.date < b.date ? 1 : -1)[0];
      const val = mid === '2' ? '190,5' : mid === '3' ? '120' : String(Math.round(((last ? last.value : 1000) + 10) * 100) / 100).replace('.', ',');
      await inputs.nth(i).fill(val); filled++;
    }
    await op.waitForTimeout(600);
    const txt2 = await form.innerText();
    check('FB-07c panel konsumsi/biaya tampil setelah isi', /pemakaian|konsumsi/i.test(txt2) && /Rp[\d.]+/.test(txt2),
      'field terisi=' + filled);
    check('FB-07d badge berubah setelah isi (lengkap/n-n)', /lengkap|\d+\s*\/\s*\d+/i.test(txt2));
    await shot(op, 'utility-terisi-operator-390.png');
    const saveBtn = op.locator('#saveUBtn, button').filter({ hasText: /simpan semua/i }).first();
    check('FB-07e tombol Simpan semua ada', await saveBtn.isVisible().catch(() => false));
    if (filled && await saveBtn.isVisible().catch(() => false)) {
      await saveBtn.click(); await op.waitForTimeout(1800);
      const after = (await api(admin.token, 'GET', '/api/utility')).json || [];
      const saved = after.filter(r => r.date === date).length;
      check('FB-07f simpan semua tersimpan di API', saved >= filled, `tanggal=${date} terisi=${filled} tersimpan=${saved}`);
      await shot(op, 'utility-tersimpan-operator-390.png');
    }
  });

  // More -> sheet All modules, menu belum ada diburamkan/digembok tidak bisa dibuka.
  await step('FB-08 More sheet All modules', async () => {
    await op.evaluate(() => { location.hash = '#beranda'; }); await op.waitForTimeout(600);
    const opened = await clickText(op, /^(more|lainnya|semua|menu)$/i) || await clickText(op, /more|lainnya/i);
    check('FB-08 tombol More ada di nav', opened);
    if (!opened) return;
    const txt = await visibleText(op);
    check('FB-08b sheet All modules / Semua modul', /all modules|semua modul/i.test(txt));
    const locked = op.locator('[aria-disabled="true"], .locked, [data-locked], button:disabled').filter({ hasText: /.+/ });
    const nLocked = await locked.count();
    let blurOrDim = false, lockMark = /segera|belum tersedia|terkunci|🔒/i.test(txt);
    if (nLocked) {
      blurOrDim = await locked.first().evaluate(el => {
        const cs = getComputedStyle(el);
        const childBlur = [...el.querySelectorAll('*')].some(c => /blur/.test(getComputedStyle(c).filter));
        return /blur/.test(cs.filter) || childBlur || parseFloat(cs.opacity) < 0.85 || el.getAttribute('aria-disabled') === 'true' || el.disabled;
      });
    }
    check('FB-08c menu belum ada diburamkan/digembok', nLocked > 0 && (blurOrDim || lockMark),
      `item terkunci=${nLocked} blur/redup=${blurOrDim} tanda=${lockMark}`);
    await shot(op, 'more-all-modules-operator-390.png', false);
    if (nLocked) {
      const before = await op.evaluate(() => location.hash);
      await locked.first().click({ force: true }).catch(() => {});
      await op.waitForTimeout(600);
      check('FB-08d menu terkunci tidak bisa dibuka', (await op.evaluate(() => location.hash)) === before,
        'hash tetap ' + before);
    }
    await op.keyboard.press('Escape'); await op.waitForTimeout(300);
  });

  // Form pemakaian sparepart: searchable, satuan terkunci, total otomatis.
  await step('FB-09 form pemakaian sparepart', async () => {
    await op.evaluate(() => { location.hash = '#sparepart'; }); await op.waitForTimeout(900);
    const txt0 = await visibleText(op);
    check('FB-09 Input Barang Masuk TIDAK tampil untuk operator', !/input barang masuk/i.test(txt0));
    await shot(op, 'sparepart-operator-390.png');
    if (!mat) { check('FB-09b material uji tersedia', false, 'staging tanpa material'); return; }
    const search = op.locator('#matSearch, [data-screen="sparepart"] input[placeholder*="material" i]').first();
    const hasSearch = await search.isVisible().catch(() => false);
    check('FB-09b material searchable (input ketik kode/nama)', hasSearch,
      hasSearch ? '' : 'hanya <select> polos = tidak searchable');
    let selected = false;
    if (hasSearch) {
      const codeFrag = String(mat.code);
      await search.fill(codeFrag); await op.waitForTimeout(700);
      const opts = op.locator('[role="option"], .option, [data-material-option], datalist option, select option');
      const optTexts = await opts.allInnerTexts().catch(() => []);
      const visibleOpts = optTexts.filter(t => t.toLowerCase().includes(codeFrag.toLowerCase()));
      check('FB-09c ketik kode memfilter material', visibleOpts.length > 0 && visibleOpts.length < materials.length,
        `fragmen=${codeFrag} cocok=${visibleOpts.length}/${materials.length}`);
      const nameFrag = String(mat.name).split(' ')[0];
      await search.fill(nameFrag); await op.waitForTimeout(700);
      check('FB-09d ketik nama memfilter material', /./.test(await visibleText(op)) &&
        (await visibleText(op)).toLowerCase().includes(nameFrag.toLowerCase()), 'fragmen=' + nameFrag);
      selected = await clickText(op, new RegExp(mat.code.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'i'));
      if (!selected) { await search.fill(mat.code); await op.waitForTimeout(500); await op.keyboard.press('Enter'); selected = true; }
    }
    if (!selected && await op.locator('#mat').count()) { // fallback agar cek berikutnya tetap jalan
      await op.selectOption('#mat', String(mat.id)); await op.waitForTimeout(500);
      check('FB-09e material terpilih (fallback select)', true, mat.code);
    } else check('FB-09e material terpilih dari hasil filter', selected, mat.code);
    // Satuan terkunci mengikuti material
    const unitInfo = await op.evaluate(unit => {
      const els = [...document.querySelectorAll('input, select, [data-unit], .unit, .chip, span')];
      const hit = els.filter(e => (e.value === unit || (e.textContent || '').trim() === unit) && e.offsetParent !== null);
      return hit.map(e => ({ tag: e.tagName, readonly: !!e.readOnly, disabled: !!e.disabled, id: e.id || '' }));
    }, mat.unit);
    const lockedUnit = unitInfo.some(u => u.tag !== 'INPUT' && u.tag !== 'SELECT' || u.readonly || u.disabled);
    check('FB-09f satuan tampil & terkunci mengikuti material (' + mat.unit + ')', lockedUnit,
      JSON.stringify(unitInfo).slice(0, 160));
    // Total otomatis qty x harga
    const qty = op.locator('#qty, input[name="qty"], input[placeholder*="jumlah" i]').first();
    await qty.fill('2'); await op.waitForTimeout(700);
    const expectTotal = rpFmt(2 * mat.last_price);
    const txt = await visibleText(op);
    check('FB-09g total otomatis qty x harga tampil sebelum kirim', txt.includes(expectTotal),
      'harap ' + expectTotal + ' (2 x ' + rpFmt(mat.last_price) + ')');
    await shot(op, 'sparepart-terisi-operator-390.png');
    if (await op.locator('#reason').count()) await op.fill('#reason', 'QA feedback pemakaian');
    if (await op.locator('#job').count()) await op.fill('#job', 'QA-FEEDBACK');
    const submit = op.locator('#issueBtn, button[type="submit"]').filter({ hasText: /kirim|simpan|ajukan/i }).first();
    if (await submit.isVisible().catch(() => false)) {
      await submit.click(); await op.waitForTimeout(1600);
      const issues = (await api(admin.token, 'GET', '/api/sparepart/issue')).json || [];
      const mine = issues.filter(x => x.material_id === mat.id && x.qty === 2).slice(-1)[0];
      check('FB-09h pemakaian tersimpan, amount = qty x harga',
        !!mine && Math.round(mine.amount) === Math.round(2 * mat.last_price),
        mine ? 'amount=' + mine.amount : 'tidak ditemukan di API');
    }
  });

  // Chart label + tooltip (tap/hover, bukan hanya <title> native).
  await step('FB-10 chart label & tooltip', async () => {
    await op.evaluate(() => { location.hash = '#beranda'; }); await op.waitForTimeout(900);
    let chart = op.locator('#chartBox svg').first();
    if (!(await chart.count())) chart = op.locator('.chartcard svg, .chart svg').first();
    check('FB-10 chart tampil di beranda', await chart.isVisible().catch(() => false));
    if (!(await chart.isVisible().catch(() => false))) return;
    const svgText = await chart.evaluate(el => el.textContent || '');
    const valueLabels = (svgText.match(/Rp[\d.,]+[a-z]*/gi) || []).length;
    const titleCount = await chart.locator('title').count();
    check('FB-10b label nilai chart terlihat (>=2, bukan hanya hari ini)', valueLabels >= 2,
      `label Rp=${valueLabels} <title>=${titleCount}`);
    const bar = chart.locator('rect, circle').first();
    await bar.hover().catch(() => {}); await bar.click({ force: true }).catch(() => {});
    await op.waitForTimeout(700);
    const tip = op.locator('[role="tooltip"], .tooltip, [data-tooltip]:visible, .chart-tip').first();
    const tipVisible = await tip.isVisible().catch(() => false);
    const tipText = tipVisible ? await tip.innerText() : '';
    check('FB-10c tooltip chart tampil saat hover/tap berisi tanggal+nilai',
      tipVisible && /\d/.test(tipText), tipVisible ? tipText.slice(0, 80) : 'hanya <title> native (tidak muncul saat tap mobile)');
    await shot(op, 'chart-operator-390.png');
  });
}

// Admin Sparepart melihat Input Barang Masuk; Administrator tidak.
for (const key of ['admin-sparepart', 'administrator']) {
  const page = pages390[key];
  if (!page) { check(`FB-11 menu barang masuk ${key}`, false, 'halaman role tidak ada'); continue; }
  await step(`FB-11 menu barang masuk ${key}`, async () => {
    await page.evaluate(() => { location.hash = '#sparepart'; }); await page.waitForTimeout(900);
    const seen = /input barang masuk/i.test(await visibleText(page));
    check(`FB-11 Input Barang Masuk ${key === 'admin-sparepart' ? 'tampil' : 'TIDAK tampil'} untuk ${key}`,
      key === 'admin-sparepart' ? seen : !seen);
    await shot(page, `sparepart-${key}-390.png`);
  });
}

// Buat akun dari Administrator mudah ditemukan + login NIK nama tampil.
await step('FB-12 buat akun dari Administrator', async () => {
  const page = pages390['administrator'];
  if (!page) { check('FB-12 halaman Administrator', false, 'role administrator UI tidak ada'); return; }
  await page.evaluate(() => { location.hash = '#beranda'; }); await page.waitForTimeout(700);
  let taps = 0, found = false;
  // Jalur nyata pengguna mobile: More/nav -> Pengguna -> Buat pengguna/akun.
  if (await clickText(page, /more|lainnya/i)) taps++;
  if (await clickText(page, /^(users|pengguna)$/i, page.locator('#sheetRoot'))) taps++;
  await page.waitForTimeout(700);
  found = /buat (pengguna|akun)|tambah (pengguna|akun)/i.test(await visibleText(page));
  if (!found) { // catat jalur hash sebagai bukti sulit ditemukan, tetap lanjutkan uji form
    await page.evaluate(() => { location.hash = '#pengguna'; }); await page.waitForTimeout(800);
    found = /buat (pengguna|akun)/i.test(await visibleText(page));
    check('FB-12 buat akun mudah ditemukan dari nav mobile (<=3 ketuk)', false,
      'tidak tercapai lewat nav; hanya via hash #pengguna');
  } else check('FB-12 buat akun mudah ditemukan dari nav mobile (<=3 ketuk)', taps <= 3, 'ketuk=' + taps);
  await shot(page, 'pengguna-administrator-390.png');
  const formTxt = await visibleText(page);
  check('FB-12b field akun berlabel NIK', /\bNIK\b/.test(formTxt), 'label saat ini: ' + (formTxt.match(/username|nik/i) || ['-'])[0]);
  const roleOpts = await page.locator('#nuRole option, select[name="role"] option').allInnerTexts().catch(() => []);
  evidence.roleOptionsUI = roleOpts;
  check('FB-12c pilihan role lengkap 6', ROLES.every(r => roleOpts.some(o => r.label.test(o))),
    'opsi=' + roleOpts.join(', '));
  // Buat akun nyata lewat UI bila field dikenali.
  const nikBaru = '9001' + String(Date.now()).slice(-4);
  const nameF = page.locator('#nuName, input[name="name"]').first();
  const nikF = page.locator('#nuUsername, #nuNik, input[name="nik"], input[name="username"]').first();
  if (await nameF.isVisible().catch(() => false) && await nikF.isVisible().catch(() => false)) {
    await nameF.scrollIntoViewIfNeeded(); await op.waitForTimeout(400);
    await nameF.fill('QA Akun Baru', { timeout: 8000 }); await nikF.fill(nikBaru, { timeout: 8000 });
    const pwF = page.locator('#nuPass').first();
    await pwF.fill(TEST_PASS);
    const pw2 = page.locator('#nuPass2'); if (await pw2.count()) await pw2.fill(TEST_PASS);
    const nuBtn = page.locator('#nuBtn').first(); await nuBtn.scrollIntoViewIfNeeded(); await page.waitForTimeout(400); await nuBtn.click();
    await page.waitForTimeout(1500);
    let sess = await apiLogin(nikBaru, TEST_PASS);
    if (sess && sess.me.must_change_password) {
      await api(sess.token, 'POST', '/api/change-password', { old_password: TEST_PASS, new_password: TEST_PASS_FINAL });
      sess = await apiLogin(nikBaru, TEST_PASS_FINAL);
    }
    check('FB-12d akun baru bisa login NIK', !!sess, 'nik=' + nikBaru);
    if (sess) {
      const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, timezoneId: 'Asia/Makassar' });
      const np = await loginUI(ctx, nikBaru, TEST_PASS_FINAL, 'akun-baru');
      check('FB-12e nama akun baru tampil setelah login', (await visibleText(np)).includes('QA Akun Baru'));
      await shot(np, 'akun-baru-390.png');
      await ctx.close();
    }
    const dup = await api(admin.token, 'POST', '/api/users',
      { username: nikBaru, name: 'Duplikat', role: 'operator', password: TEST_PASS });
    check('FB-12f NIK duplikat ditolak 409', dup.status === 409, 'status=' + dup.status);
  } else check('FB-12d form buat akun dikenali', false, 'field nama/NIK tidak ditemukan');
});

// Side-by-side referensi vs hasil (beranda + form utility gambar 3).
async function sideBySide(refPath, shotName, outName, label) {
  if (!refPath || !fs.existsSync(refPath)) { check(label, false, 'referensi tidak ada: ' + (refPath || '(env kosong)')); return; }
  const ctx = await browser.newContext({ viewport: { width: 860, height: 900 } });
  const page = await ctx.newPage();
  const img = p => 'file://' + p;
  await page.setContent(`<body style="margin:0;font-family:sans-serif;display:flex;gap:12px;background:#eee">
    <figure style="margin:0"><figcaption>Referensi owner</figcaption><img src="${img(refPath)}" style="width:410px"></figure>
    <figure style="margin:0"><figcaption>Hasil ESS 390px</figcaption><img src="${img(QA + shotName)}" style="width:410px"></figure></body>`);
  await page.waitForTimeout(900);
  await page.screenshot({ path: QA + outName, fullPage: true });
  evidence.screenshots.push(outName);
  check(label, true, outName);
  await ctx.close();
}
await step('FB-13 side-by-side beranda', () =>
  sideBySide(REF, 'beranda-operator-390.png', 'side-by-side-beranda-390.png', 'FB-13 berdampingan referensi beranda vs hasil'));
await step('FB-13b side-by-side utility gambar 3', () =>
  sideBySide(REF_UTILITY, 'utility-terisi-operator-390.png', 'side-by-side-utility-390.png', 'FB-13b berdampingan gambar 3 vs form utility'));

check('FB-14 console/page error 0', errors.length === 0, errors.join(' ; ').slice(0, 300));
evidence.summary = { pass: results.filter(r => r.ok).length, total: results.length };
fs.writeFileSync(QA + 'test-results.json', JSON.stringify({ results, errors, evidence }, null, 2));
console.log('TOTAL', evidence.summary.pass + '/' + evidence.summary.total, 'PASS');
console.log('Verdict Hana:', evidence.summary.pass === evidence.summary.total ? 'LOLOS (tetap verifikasi visual manual)' : 'NEEDS WORK');
await browser.close();
process.exit(evidence.summary.pass === evidence.summary.total ? 0 : 1);
