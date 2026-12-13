// HANA — PROBE GERBANG 1 (Fase 1 P0 data tidak sah) — Reality Checker, default NEEDS WORK.
// TDD RED: probe ini WAJIB GAGAL di v1.4.2 (dibuktikan 13 Des 2026, lihat
// hana-gerbang1-results.json + log di laporan). Hijau penuh = syarat lolos Gerbang 1,
// bukan bukti cukup sendirian (screenshot 390px tetap ditinjau Hana manual).
//
// Kasus audit persis yang diuji:
//  G1-1 meter kumulatif 466,3 -> 100 tertolak KLIEN (tanpa request preview/batch)
//       dan SERVER (POST /api/utility, /batch, GET /preview semua 4xx, tidak tersimpan)
//  G1-2 POC -5 tertolak klien (tanpa POST /api/poc), server, dan import CSV
//  G1-3 jadwal kalibrasi bulan lalu (Nov) tampil "Terlambat" di bulan berjalan (Des)
//       di Beranda/Peringatan/Kalibrasi + angka lonceng = jumlah ITEM (2), bukan grup (1)
//  G1-4 data utility berhenti >1 hari -> peringatan tampil di BERANDA (bukan hanya lonceng)
//  G1-5 sandi awal dipaksa ganti: dialog tidak bisa ditutup/dilewati, API 403 sebelum ganti
//  G1-6 sapaan pukul 10.45 WITA = "Selamat pagi"
//
// Cara jalan (staging lokal, data QA terpisah per skenario, TIDAK menyentuh live):
//   node qa/audit-fix/hana-gerbang1.mjs                 # binary default ess-go-rasa (v1.4.2)
//   ESS_BIN=/path/ke/binary-baru node qa/audit-fix/hana-gerbang1.mjs
// Probe men-spawn binary sendiri di port 3341-3343 dengan ESS_DATA di /tmp,
// lalu mematikannya. Exit 1 bila ada FAIL (RED), 0 bila semua PASS.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const HERE = path.dirname(new URL(import.meta.url).pathname);
const ESS_DIR = path.resolve(HERE, '..', '..');
const BIN = process.env.ESS_BIN
  || (fs.existsSync(path.join(ESS_DIR, 'ess-go-rasa')) ? path.join(ESS_DIR, 'ess-go-rasa')
      : path.join(ESS_DIR, 'ess-go'));
const ADMIN_PW = 'HanaGerbang1!Admin9';
const INIT_PW = 'HanaAwal123!';
const USER_PW = 'HanaUji123!Baru9';

const results = [];
const check = (id, n, ok, d = '') => {
  results.push({ id, n, ok: !!ok, d: String(d).slice(0, 400) });
  console.log(ok ? 'PASS' : 'FAIL', id, n, d ? '— ' + d : '');
};

// ---------- tanggal WITA ----------
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const prevMonth = d => { const t = new Date(d.slice(0, 7) + '-01T00:00:00Z'); t.setUTCMonth(t.getUTCMonth() - 1); return t.toISOString().slice(0, 7); };
const TD = todayWITA(), YD = shift(TD, -1), PM = prevMonth(TD);

// ---------- server staging per skenario ----------
let portSeq = 3341;
async function startServer(tag) {
  const port = portSeq++;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ess-hana-g1-' + tag + '-'));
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
// buat operator QA + ganti sandi awal via API (kecuali skenario G1-5 yang diuji UI-nya)
async function makeOperator(base, adminTok, nik, changePw = true) {
  let r = await api(base, adminTok, 'POST', '/api/users', { username: nik, name: 'Hana QA ' + nik, role: 'operator', password: INIT_PW });
  if (r.status >= 300) throw new Error('buat user ' + nik + ' ' + r.status + ' ' + r.text.slice(0, 200));
  const sess = await loginApi(base, nik, INIT_PW);
  if (changePw && sess.must_change_password) {
    const c = await api(base, sess.token, 'POST', '/api/change-password', { old_password: INIT_PW, new_password: USER_PW });
    if (c.status >= 300) throw new Error('ganti pw ' + nik + ' ' + c.status + ' ' + c.text.slice(0, 200));
    return loginApi(base, nik, USER_PW);
  }
  return sess;
}

const browser = await chromium.launch();
async function loginUi(base, nik, pw, { clock = null, waitKpi = true } = {}) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, timezoneId: 'Asia/Makassar' });
  const page = await ctx.newPage();
  const errors = [], reqs = [];
  page.on('pageerror', e => errors.push(String(e)));
  page.on('dialog', d => d.accept());
  page.on('request', r => reqs.push(r.method() + ' ' + new URL(r.url()).pathname));
  if (clock) await page.clock.setFixedTime(clock);
  await page.goto(base + '/#beranda', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => { localStorage.clear(); sessionStorage.setItem('ess-splash', '1'); });
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.fill('#username', nik); await page.fill('#pass', pw); await page.click('#loginBtn');
  if (waitKpi) await page.waitForSelector('#kpiRow .kpi', { timeout: 10000 });
  await page.waitForTimeout(800);
  return { ctx, page, errors, reqs };
}
const go = async (page, hash) => { await page.evaluate(h => { location.hash = h; }, hash); await page.waitForTimeout(700); };
const shot = async (page, name) => page.screenshot({ path: path.join(HERE, name + '.png') }).catch(() => {});

let versionSeen = '';
try {
  // =====================================================================
  // SKENARIO A: G1-5 sandi awal, G1-1 meter mundur, G1-2 POC -5, G1-6 sapaan
  // =====================================================================
  const A = await startServer('a'); versionSeen = A.version;
  try {
    const admin = await loginApi(A.base, 'administrator', ADMIN_PW);

    // ---- G1-5: sandi awal dipaksa ganti ----
    const fresh = await makeOperator(A.base, admin.token, '910005', false);
    check('G1-5a', 'login sandi awal mengembalikan must_change_password=true',
      fresh.must_change_password === true, 'must_change=' + fresh.must_change_password);
    const blocked = await api(A.base, fresh.token, 'GET', '/api/utility');
    check('G1-5b', 'API selain ganti-sandi ditolak 403 sebelum sandi diganti',
      blocked.status === 403, 'GET /api/utility -> ' + blocked.status + ' ' + blocked.text.slice(0, 120));
    {
      const { ctx, page } = await loginUi(A.base, '910005', INIT_PW, { waitKpi: false });
      await page.waitForTimeout(900);
      const dlg = await page.evaluate(() => {
        const d = document.getElementById('dlg');
        return { open: !!(d && d.open), text: d ? d.innerText.slice(0, 160) : '',
                 cancelHidden: document.getElementById('dlgCancel')?.hidden };
      });
      check('G1-5c', 'dialog "Wajib ganti kata sandi" tampil saat login pertama, tombol batal disembunyikan',
        dlg.open && /Wajib ganti kata sandi/.test(dlg.text) && dlg.cancelHidden === true, JSON.stringify(dlg));
      await page.keyboard.press('Escape'); await page.waitForTimeout(400);
      await go(page, 'beranda');
      const still = await page.evaluate(() => !!document.getElementById('dlg')?.open);
      check('G1-5d', 'dialog tidak bisa dilewati dengan Escape / pindah layar', still === true, 'dlg.open=' + still);
      await shot(page, 'hana-g1-sandi-awal-390');
      // bila dialog berhasil dilewati (FAIL di atas), muat ulang agar dialog
      // muncul lagi, lalu ganti lewat UI -> dialog tutup, Beranda bisa diakses
      if (!still) {
        await page.reload({ waitUntil: 'domcontentloaded' });
        await page.waitForTimeout(1200);
      }
      const oldVal = await page.evaluate(() => document.getElementById('dlgOldPw')?.value || '');
      if (!oldVal) await page.fill('#dlgOldPw', INIT_PW); // sesudah reload kolom sandi awal kosong
      await page.fill('#dlgNewPw', USER_PW); await page.fill('#dlgNewPw2', USER_PW);
      await page.click('#dlgOk'); await page.waitForTimeout(1200);
      const after = await page.evaluate(() => ({
        open: !!document.getElementById('dlg')?.open,
        kpi: document.querySelectorAll('#kpiRow .kpi').length }));
      check('G1-5e', 'sesudah ganti sandi di UI dialog tutup dan Beranda termuat',
        after.open === false && after.kpi === 4, JSON.stringify(after));
      await ctx.close();
    }

    // ---- seed meter 1 (PDAM) kemarin = 466,3 (baseline audit) ----
    const op = await makeOperator(A.base, admin.token, '910001');
    const seed = await api(A.base, op.token, 'POST', '/api/utility', { meter_id: 1, date: YD, value: 466.3 });
    if (seed.status >= 300) throw new Error('seed 466,3 gagal ' + seed.status + ' ' + seed.text.slice(0, 200));

    // ---- G1-1 server: 466,3 -> 100 ----
    const sPost = await api(A.base, op.token, 'POST', '/api/utility', { meter_id: 1, date: TD, value: 100 });
    check('G1-1a', 'SERVER POST /api/utility meter 466,3->100 ditolak 4xx',
      sPost.status >= 400 && sPost.status < 500, 'status=' + sPost.status + ' ' + sPost.text.slice(0, 160));
    const sBatch = await api(A.base, op.token, 'POST', '/api/utility/batch',
      { date: TD, readings: [{ meter_id: 1, value: 100 }] });
    check('G1-1b', 'SERVER POST /api/utility/batch meter mundur ditolak 4xx (atomik, tidak ada tersimpan)',
      sBatch.status >= 400 && sBatch.status < 500, 'status=' + sBatch.status + ' ' + sBatch.text.slice(0, 160));
    const sPrev = await api(A.base, op.token, 'GET', '/api/utility/preview?meter_id=1&date=' + TD + '&value=100');
    check('G1-1c', 'SERVER GET /api/utility/preview meter mundur ditolak 4xx',
      sPrev.status >= 400 && sPrev.status < 500, 'status=' + sPrev.status + ' ' + sPrev.text.slice(0, 160));
    const readings = (await api(A.base, op.token, 'GET', '/api/utility')).json || [];
    check('G1-1d', 'tidak ada reading meter 1 tanggal hari ini yang tersimpan dari percobaan mundur',
      !readings.some(r => r.meter_id === 1 && r.date === TD),
      'readings meter1: ' + readings.filter(r => r.meter_id === 1).map(r => r.date + '=' + r.value).join(','));

    // ---- G1-1 klien: isi 100 di form, simpan -> tidak boleh ada request utility ----
    {
      const { ctx, page, reqs } = await loginUi(A.base, '910001', USER_PW);
      await go(page, 'utility-input');
      await page.fill('#u_1', '100');
      await page.waitForTimeout(300);
      const calcTxt = await page.evaluate(() => document.getElementById('ucalc_1')?.innerText || '');
      reqs.length = 0;
      await page.click('#saveUBtn'); await page.waitForTimeout(1200);
      const sent = reqs.filter(r => /\/api\/utility/.test(r));
      const msg = await page.evaluate(() => (document.getElementById('uMsg')?.innerText || '').trim());
      check('G1-1e', 'KLIEN memblokir meter mundur SEBELUM request (0 request /api/utility saat Simpan)',
        sent.length === 0, 'request terkirim: ' + (sent.join(' | ') || 'tidak ada') + '; calc="' + calcTxt + '"');
      check('G1-1f', 'KLIEN menampilkan pesan penolakan yang jelas di form',
        /lebih kecil|mundur|periksa/i.test(msg + ' ' + calcTxt), 'uMsg="' + msg + '" calc="' + calcTxt + '"');
      await shot(page, 'hana-g1-meter-mundur-390');
      await ctx.close();
    }

    // ---- G1-2: POC -5 ----
    const pPost = await api(A.base, op.token, 'POST', '/api/poc', { date: TD, pcs: -5 });
    check('G1-2a', 'SERVER POST /api/poc pcs=-5 ditolak 4xx',
      pPost.status >= 400 && pPost.status < 500, 'status=' + pPost.status + ' ' + pPost.text.slice(0, 160));
    const pImp = await api(A.base, admin.token, 'POST', '/api/import/poc',
      'date;pcs\n' + TD + ';-5\n', true);
    const pocs = (await api(A.base, op.token, 'GET', '/api/poc')).json || [];
    check('G1-2b', 'IMPORT POC -5 tidak tersimpan (baris gagal/dilewati)',
      !pocs.some(p => p.date === TD), 'import status=' + pImp.status + ' ' + pImp.text.slice(0, 200));
    {
      const { ctx, page, reqs } = await loginUi(A.base, '910001', USER_PW);
      await go(page, 'poc');
      await page.fill('#pcs', '-5');
      reqs.length = 0;
      await page.click('#savePBtn'); await page.waitForTimeout(1000);
      const sent = reqs.filter(r => /POST \/api\/poc/.test(r));
      const msg = await page.evaluate(() => (document.getElementById('pMsg')?.innerText || '').trim());
      check('G1-2c', 'KLIEN memblokir POC -5 sebelum request + pesan jelas',
        sent.length === 0 && /lebih dari 0|bilangan/i.test(msg),
        'request: ' + (sent.join(' | ') || 'tidak ada') + '; pMsg="' + msg + '"');
      await shot(page, 'hana-g1-poc-negatif-390');
      await ctx.close();
    }

    // ---- G1-6: sapaan 10.45 WITA = pagi ----
    {
      const { ctx, page } = await loginUi(A.base, '910001', USER_PW,
        { clock: new Date(TD + 'T10:45:00+08:00') });
      const greet = await page.evaluate(() => document.getElementById('greetTitle')?.innerText || '');
      check('G1-6', 'sapaan pukul 10.45 WITA adalah "Selamat pagi"',
        /^Selamat pagi/.test(greet.trim()), 'greetTitle="' + greet.trim() + '"');
      await shot(page, 'hana-g1-sapaan-1045-390');
      await ctx.close();
    }
  } finally { stopServer(A); }

  // =====================================================================
  // SKENARIO B: G1-3 kalibrasi bulan lalu Terlambat + lonceng = jumlah item
  // Semua meter hari ini terisi (tidak ada alert lain) -> satu-satunya
  // sumber notifikasi adalah 2 jadwal bulan lalu.
  // =====================================================================
  const B = await startServer('b');
  try {
    const admin = await loginApi(B.base, 'administrator', ADMIN_PW);
    const op = await makeOperator(B.base, admin.token, '910002');
    const fill = [
      [4, YD, 100], [5, YD, 200], [1, YD, 466.3],
      [4, TD, 101], [5, TD, 201], [1, TD, 475], [2, TD, 120], [3, TD, 90],
    ];
    for (const [mid, date, value] of fill) {
      const r = await api(B.base, op.token, 'POST', '/api/utility', { meter_id: mid, date, value });
      if (r.status >= 300) throw new Error('seed B meter ' + mid + ' ' + r.status + ' ' + r.text.slice(0, 160));
    }
    const csv = 'period;code;name;location;status\n'
      + PM + ';QA-CAL-001;Timbangan QA Satu;Produksi;This Month\n'
      + PM + ';QA-CAL-002;Timer QA Dua;Produksi;This Month\n';
    const imp = await api(B.base, admin.token, 'POST', '/api/import/calibration', csv, true);
    if (imp.status >= 300) throw new Error('import kalibrasi ' + imp.status + ' ' + imp.text.slice(0, 200));
    console.log('# jadwal bulan lalu diimpor, periode', PM, '(hari ini', TD + ')');

    const { ctx, page } = await loginUi(B.base, '910002', USER_PW);
    const home = await page.evaluate(() => ({
      bell: document.getElementById('bellDot')?.innerText.trim(),
      bellHidden: document.getElementById('bellDot')?.hidden,
      alertHidden: document.getElementById('alertCard')?.hidden,
      alertText: document.getElementById('alertList')?.innerText || '',
    }));
    check('G1-3a', 'angka lonceng = jumlah ITEM terlambat (2), bukan jumlah grup (1/0)',
      home.bell === '2' && home.bellHidden === false, JSON.stringify(home));
    check('G1-3b', 'Beranda menampilkan peringatan kalibrasi "Terlambat" untuk jadwal bulan lalu',
      home.alertHidden === false && /terlambat/i.test(home.alertText),
      'alertCard.hidden=' + home.alertHidden + ' teks="' + home.alertText.replace(/\n/g, ' | ').slice(0, 200) + '"');
    await shot(page, 'hana-g1-kalibrasi-terlambat-beranda-390');
    await go(page, 'peringatan');
    const per = await page.evaluate(() => document.getElementById('alertPageList')?.innerText || '');
    check('G1-3c', 'halaman Peringatan menyebut Terlambat + kedua kode alat bulan lalu',
      /terlambat/i.test(per) && per.includes('QA-CAL-001') && per.includes('QA-CAL-002'),
      'teks="' + per.replace(/\n/g, ' | ').slice(0, 300) + '"');
    await go(page, 'kalibrasi');
    const cal = await page.evaluate(() => document.getElementById('calSched')?.innerText || '');
    check('G1-3d', 'layar Kalibrasi menandai jadwal bulan lalu sebagai Terlambat (bukan "This Month")',
      /terlambat/i.test(cal) && !/This Month/.test(cal),
      'teks="' + cal.replace(/\n/g, ' | ').slice(0, 300) + '"');
    await shot(page, 'hana-g1-kalibrasi-terlambat-390');
    await ctx.close();
  } finally { stopServer(B); }

  // =====================================================================
  // SKENARIO C: G1-4 data berhenti >1 hari -> peringatan di Beranda
  // Reading terakhir H-3 untuk semua meter, tidak ada data kemarin/hari ini.
  // =====================================================================
  const C = await startServer('c');
  try {
    const admin = await loginApi(C.base, 'administrator', ADMIN_PW);
    const op = await makeOperator(C.base, admin.token, '910003');
    const h3 = shift(TD, -3);
    for (const [mid, value] of [[4, 100], [5, 200], [1, 466.3], [2, 120], [3, 90]]) {
      const r = await api(C.base, op.token, 'POST', '/api/utility', { meter_id: mid, date: h3, value });
      if (r.status >= 300) throw new Error('seed C meter ' + mid + ' ' + r.status + ' ' + r.text.slice(0, 160));
    }
    console.log('# data terakhir', h3, 'hari ini', TD, '(berhenti 3 hari)');
    const { ctx, page } = await loginUi(C.base, '910003', USER_PW);
    const home = await page.evaluate(() => ({
      bell: document.getElementById('bellDot')?.innerText.trim(),
      alertHidden: document.getElementById('alertCard')?.hidden,
      alertText: document.getElementById('alertList')?.innerText || '',
      berandaText: document.querySelector('[data-screen="beranda"]')?.innerText || '',
    }));
    check('G1-4a', 'BERANDA menampilkan kartu Peringatan saat data berhenti >1 hari',
      home.alertHidden === false, 'alertCard.hidden=' + home.alertHidden + ' bell=' + home.bell);
    check('G1-4b', 'peringatan Beranda menyebut data belum/terakhir diisi (bukan diam)',
      /belum diisi|terakhir|terhenti|tidak ada data/i.test(home.alertText),
      'teks="' + home.alertText.replace(/\n/g, ' | ').slice(0, 250) + '"');
    await shot(page, 'hana-g1-data-berhenti-beranda-390');
    await ctx.close();
  } finally { stopServer(C); }
} finally {
  await browser.close().catch(() => {});
}

const fails = results.filter(r => !r.ok);
const summary = {
  probe: 'hana-gerbang1', binary: BIN, version: versionSeen, date_wita: TD,
  total: results.length, pass: results.length - fails.length, fail: fails.length,
  verdict: fails.length ? 'NEEDS WORK (RED)' : 'SEMUA LULUS (tetap perlu tinjauan screenshot Hana)',
  results,
};
fs.writeFileSync(path.join(HERE, 'hana-gerbang1-results.json'), JSON.stringify(summary, null, 2));
console.log('\n=== HANA GERBANG 1:', summary.pass + '/' + summary.total, 'PASS,', summary.fail, 'FAIL —', summary.verdict, '===');
if (fails.length) console.log('GAGAL:', fails.map(f => f.id).join(', '));
process.exit(fails.length ? 1 : 0);
