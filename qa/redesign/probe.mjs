// Probe IA baru + regresi logika ESS redesign v1.8.0 (staging lokal saja).
// BASE=http://127.0.0.1:3342 node probe.mjs
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = process.env.BASE || 'http://127.0.0.1:3342';
if (!/127\.0\.0\.1|localhost/.test(BASE)) { console.error('DITOLAK: bukan localhost'); process.exit(2); }
const PW = 'StagingEss2026!';
const results = [], errors = [];
function check(name, ok, detail = '') { results.push({ name, ok: !!ok, detail }); console.log(ok ? 'PASS' : 'FAIL', name, detail); }
async function api(user, path, method = 'GET', body) {
  const lr = await fetch(BASE + '/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: user, password: PW }) });
  const lj = await lr.json();
  const r = await fetch(BASE + path, { method, headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + lj.token }, body: body ? JSON.stringify(body) : undefined });
  let j = null; try { j = await r.json() } catch (e) {}
  return { status: r.status, j, me: lj.me || lj.user };
}
// --- logika tidak berubah: notifikasi 1000/994, validasi, kebasian ---
for (const [u, want] of [['administrator', 1000], ['1001', 1000], ['1002', 998], ['1003', 998], ['1004', 994], ['1005', 1000]]) {
  const r = await api(u, '/api/notifications');
  check('notifikasi ' + u + '=' + want, r.j && r.j.count === want, 'count=' + (r.j && r.j.count));
}
const fresh = await api('1001', '/api/data-freshness');
check('kebasian tampil (stale)', JSON.stringify(fresh.j).includes('stale'), JSON.stringify(fresh.j).slice(0, 160));
const today = new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
// meter mundur ditolak (preview/batch): nilai kecil dari terakhir
const mundur = await api('1001', '/api/utility/batch', 'POST', { date: today, readings: [{ meter_id: 5, value: 1 }] });
check('meter mundur ditolak', mundur.status >= 400, 'status=' + mundur.status + ' ' + JSON.stringify(mundur.j).slice(0, 140));
const pocNeg = await api('1001', '/api/poc', 'POST', { date: today, pcs: -5 });
check('POC negatif ditolak', pocNeg.status >= 400, 'status=' + pocNeg.status);
const dupDate = new Date(Date.now() + 8 * 3600e3 - 3 * 86400e3).toISOString().slice(0, 10);
const dup = await api('1001', '/api/utility/batch', 'POST', { date: dupDate, readings: [{ meter_id: 5, value: 9999 }] });
check('duplikat tanggal ditolak', dup.status >= 400, 'status=' + dup.status + ' ' + JSON.stringify(dup.j).slice(0, 160));
const ov = await api('1005', '/api/overview');
check('overview angka kunci ada', ov.j && ov.j.utility_month > 0, 'utility_month=' + (ov.j && ov.j.utility_month));

const browser = await chromium.launch({ executablePath: process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell' });
async function login(ctx, user) {
  const page = await ctx.newPage();
  page.on('pageerror', e => errors.push(user + ': ' + e));
  page.on('console', m => { if (m.type() === 'error') errors.push(user + ' console: ' + m.text()) });
  page.on('dialog', d => d.accept());
  await page.goto(BASE, { waitUntil: 'networkidle' });
  await page.fill('#username', user); await page.fill('#pass', PW);
  await page.click('#loginBtn');
  await page.waitForSelector('[data-screen="beranda"].active', { timeout: 15000 });
  await page.waitForTimeout(900);
  return page;
}
async function go(page, route) {
  await page.evaluate(r => { location.hash = '#' + r }, route);
  await page.waitForTimeout(600);
  return page.evaluate(() => { const s = document.querySelector('.screen.active'); return s ? s.getAttribute('data-screen') : '?' });
}
const ctx = await browser.newContext({ viewport: { width: 360, height: 780 }, timezoneId: 'Asia/Makassar' });
let page = await login(ctx, '1001');
// Beranda operator: satu baris perhatian, hero, tanpa donut/biaya, badge 99+
let txt = await page.locator('[data-screen="beranda"]').innerText();
check('beranda baris perhatian total persis', /1\.000 item perlu perhatian/.test(txt), txt.split('\n').slice(0, 8).join('|'));
check('beranda hero operator', txt.includes('Kelengkapan input hari ini') && txt.includes('0/5'));
check('beranda operator tanpa donut/biaya sparepart', !txt.includes('Biaya sparepart') && await page.locator('[data-screen="beranda"] .ring').count() === 0);
check('badge lonceng 99+', (await page.locator('#bellDot').innerText()) === '99+');
check('tanpa hamburger', await page.locator('#menuBtn').count() === 0);
check('attn satu baris (tinggi<=64)', await page.evaluate(() => document.getElementById('attnLine').offsetHeight) <= 64,
  'h=' + await page.evaluate(() => document.getElementById('attnLine').offsetHeight));
// lonceng -> halaman peringatan, kelompok
await page.click('#bellBtn'); await page.waitForTimeout(600);
check('lonceng ke #peringatan', await page.evaluate(() => location.hash) === '#peringatan');
txt = await page.locator('[data-screen="peringatan"]').innerText();
check('peringatan total+kelompok', txt.includes('1.000 item menunggu') && txt.includes('Perlu tindakan') && txt.includes('Pengingat'));
check('kode kalibrasi maks 3 +N', txt.includes('+5 kode lain'));
// pantau nol form/input affordance
for (const r of ['monitoring-utility', 'monitoring-sparepart', 'sparepart', 'kalibrasi', 'laporan', 'laporan-utility', 'laporan-poc', 'laporan-sparepart', 'utility-riwayat', 'poc-riwayat', 'sparepart-riwayat']) {
  const active = await go(page, r);
  const forms = await page.evaluate(() => document.querySelectorAll('.screen.active form').length);
  const inputBtns = await page.evaluate(() => [...document.querySelectorAll('.screen.active [data-go]')]
    .filter(b => /utility-input|sparepart-input|sparepart-penyesuaian|sparepart-pakai|^poc$/.test(b.getAttribute('data-go'))).length);
  check('pantau ' + r + ' aktif+tanpa form input', active === r && (r === 'laporan-utility' ? forms <= 1 : forms === 0) && inputBtns === 0,
    'active=' + active + ' forms=' + forms + ' inputBtns=' + inputBtns);
  const ovf = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  check('overflow 360 ' + r, ovf <= 0, 'ovf=' + ovf);
}
// stok: ringkasan satu baris, chip tidak berulang di filter habis
await go(page, 'sparepart?filter=habis');
txt = await page.locator('[data-screen="sparepart"]').innerText();
check('stok ringkasan satu baris', /990 material · 982 stok habis/.test(txt), txt.split('\n').slice(0, 6).join('|'));
check('chip Stok habis tidak berulang', await page.locator('#stockTable .pill').count() === 0,
  'pills=' + await page.locator('#stockTable .pill').count());
// alias lama
check('alias #monitoring', await go(page, 'monitoring') === 'monitoring-utility');
check('alias #monitoring?tab=sparepart', await go(page, 'monitoring?tab=sparepart') === 'monitoring-sparepart');
check('alias #utility', await go(page, 'utility') === 'monitoring-utility');
check('alias #laporan?tab=poc', await go(page, 'laporan?tab=poc') === 'laporan-poc');
// sorotan nav: stok -> Lainnya, input poc -> Input
await go(page, 'sparepart');
check('nav Stok sorot Lainnya', await page.evaluate(() => document.getElementById('moreBtn').classList.contains('active')));
await go(page, 'poc');
check('nav Input POC sorot Input', await page.evaluate(() => document.getElementById('quickBtn').classList.contains('active')));
// redaksi pembacaan terakhir
await go(page, 'utility-input?tanggal=' + dupDate);
txt = await page.locator('[data-screen="utility-input"]').innerText();
check('redaksi Pembacaan terakhir terkunci', txt.includes('Pembacaan terakhir') && txt.includes('Koreksi di Riwayat Utility') && !txt.includes('Sudah tercatat'));
// grafik ketuk + keyboard + tabel utuh
await go(page, 'laporan-utility');
const det1 = await page.locator('#repUtilDetail').innerText();
await page.evaluate(() => { const s = document.querySelector('#repUtilChart svg'); s.focus(); s.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true })) });
await page.waitForTimeout(400);
const det2 = await page.locator('#repUtilDetail').innerText();
check('grafik keyboard panah ganti hari', det1 !== det2, det1.split('\n')[0] + ' -> ' + det2.split('\n')[0]);
const tblOvf = await page.evaluate(() => { const t = document.querySelector('#reportTable table'); return t ? t.scrollWidth - t.clientWidth : 999 });
check('tabel laporan 360 tanpa geser', tblOvf <= 0, 'ovf=' + tblOvf);
txt = await page.locator('[data-screen="laporan-utility"]').innerText();
check('hari kosong Belum diisi bukan Rp0', txt.includes('Belum diisi'));
// unduh sheet hanya laporan
await go(page, 'laporan');
await page.click('#expOpen'); await page.waitForTimeout(500);
check('sheet unduh terbuka', await page.locator('#expCard').isVisible() && (await page.locator('.sheet').innerText()).includes('Unduh Excel'));
await page.click('#sheetClose'); await page.waitForTimeout(400);
// semua modul label terpisah
await page.click('#moreBtn'); await page.waitForTimeout(500);
txt = await page.locator('.sheet').innerText();
check('semua modul label IA', ['Monitoring Utility', 'Monitoring Sparepart', 'Riwayat POC', 'Laporan Sparepart'].every(x => txt.includes(x))
  && !txt.includes('Input Stok'), txt.split('\n').slice(0, 20).join('|'));
await page.keyboard.press('Escape');
// Management: nav tanpa Input, hero biaya
await page.evaluate(() => { localStorage.removeItem('ess_t'); localStorage.removeItem('ess_me') });
page = await login(ctx, '1005');
check('management tanpa tombol Input', await page.locator('#quickBtn').count() === 0);
check('management nav Stok ada', await page.locator('#bottomNav [data-nav="sparepart"]').count() === 1);
txt = await page.locator('[data-screen="beranda"]').innerText();
check('hero management biaya', /Biaya per 1\.000 pcs|Biaya utility bulan ini/.test(txt), txt.split('\n').slice(0, 10).join('|'));
await go(page, 'sparepart');
check('nav management Stok tersorot', await page.evaluate(() => document.querySelector('#bottomNav [data-nav="sparepart"]').classList.contains('active')));
// Admin Sparepart: hero antrean, donut laporan sparepart ramping, barang masuk terpisah
await page.evaluate(() => { localStorage.removeItem('ess_t'); localStorage.removeItem('ess_me') });
page = await login(ctx, '1004');
txt = await page.locator('[data-screen="beranda"]').innerText();
check('hero admin sparepart antrean', txt.includes('Antrean persetujuan') && txt.includes('2'), txt.split('\n').slice(0, 10).join('|'));
check('beranda sparepart tanpa utility', !txt.includes('Pemakaian utility'));
await go(page, 'laporan-sparepart');
const ringW = await page.evaluate(() => { const r = document.querySelector('.ring'); return r ? r.getBoundingClientRect().width : 0 });
txt = await page.locator('[data-screen="laporan-sparepart"]').innerText();
check('donut laporan sparepart <=96 + basis', ringW > 0 && ringW <= 96 && txt.includes('bukan pemakaian anggaran'), 'w=' + ringW);
await go(page, 'sparepart-input');
check('barang masuk satu form', await page.evaluate(() => document.querySelectorAll('.screen.active form').length) === 1);
await go(page, 'sparepart-penyesuaian');
check('penyesuaian halaman sendiri', await page.evaluate(() => document.querySelectorAll('.screen.active form').length) === 1);
await go(page, 'riwayat-barang-masuk');
txt = await page.locator('[data-screen="riwayat-barang-masuk"]').innerText();
check('riwayat barang masuk isi', txt.includes('Barang masuk tercatat'));
// riwayat pemakaian: Disetujui + impor lama
await go(page, 'sparepart-riwayat?status=disetujui');
txt = await page.locator('[data-screen="sparepart-riwayat"]').innerText();
check('kamus Disetujui + impor lama', txt.includes('Disetujui') && txt.includes('impor data lama') && !txt.includes('approved_by') && !/\bORS\b/.test(txt));
// Administrator: pengguna/pengaturan terpisah
await page.evaluate(() => { localStorage.removeItem('ess_t'); localStorage.removeItem('ess_me') });
page = await login(ctx, 'administrator');
for (const r of ['pengguna', 'pengguna-baru', 'pengguna-impor', 'pengaturan', 'pengaturan-meter', 'pengaturan-anggaran', 'pengaturan-tarif', 'audit', 'import']) {
  check('admin rute ' + r, await go(page, r) === r);
}
check('tanpa error JS', errors.length === 0, errors.slice(0, 5).join(' | '));
await browser.close();
const fail = results.filter(r => !r.ok);
fs.writeFileSync(new URL('./probe-results.json', import.meta.url).pathname, JSON.stringify({ total: results.length, pass: results.length - fail.length, fail: fail.length, results, errors }, null, 1));
console.log(`\nPROBE ${results.length - fail.length}/${results.length} PASS`);
process.exit(fail.length ? 1 : 0);
