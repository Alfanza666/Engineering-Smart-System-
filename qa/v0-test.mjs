import { chromium } from '/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs';
import fs from 'fs';
const BASE = 'http://127.0.0.1:3310', QA = new URL('.', import.meta.url).pathname;
const results = [];
const step = (name, ok, detail = '') => { results.push({ name, ok: !!ok, detail: String(detail).slice(0, 400) }); console.log((ok ? 'PASS' : 'FAIL'), name, String(detail).slice(0, 200)); };
const browser = await chromium.launch({ executablePath: process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell' });
const errors = [];
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
const page = await ctx.newPage();
page.on('console', m => { if (m.type() === 'error' && !m.text().includes('401')) errors.push(m.text()); });
page.on('pageerror', e => errors.push(String(e)));
await page.goto(BASE, { waitUntil: 'networkidle' });
await page.evaluate(() => localStorage.clear());
await page.reload({ waitUntil: 'networkidle' });

// --- 1. Login ---
step('login tampil', await page.locator('#loginTitle').isVisible());
await page.screenshot({ path: QA + 'v0-login-390.png' });
await page.fill('#pass', 'salah'); await page.click('#loginBtn'); await page.waitForTimeout(700);
const loginMsg = await page.locator('#loginMsg').innerText().catch(() => '');
step('login salah ditolak', /salah/i.test(loginMsg), loginMsg);
step('beranda belum tampil setelah login salah', (await page.locator('[data-screen="beranda"].active').count()) === 0);
await page.fill('#email', 'operator@ess.demo'); await page.fill('#pass', 'Operator123!');
await page.click('#loginBtn'); await page.waitForSelector('[data-screen="beranda"].active', { timeout: 10000 }); await page.waitForTimeout(800);
step('login operator berhasil, beranda aktif', await page.locator('[data-screen="beranda"].active').count() === 1);
const greet = await page.locator('#greetTitle').innerText();
step('sapaan berbahasa Indonesia + nama peran', /Selamat (pagi|siang|sore|malam),/.test(greet), greet);

// --- 2. Urutan Beranda ---
const headings = await page.locator('[data-screen="beranda"] h1, [data-screen="beranda"] h2').allInnerTexts();
const expected = ['Perawatan & Work Order', 'Utility hari ini', 'Biaya Sparepart', 'Status hari ini', 'Biaya utility 7 hari', 'Good Issue menunggu', 'Aksi cepat'];
const headOnly = headings.slice(1); // h1 sapaan pertama
step('urutan seksi Beranda = v0 (7 seksi)', JSON.stringify(headOnly) === JSON.stringify(expected), headings.join(' | '));
// KPI
const tiles = page.locator('#tiles .tile');
step('KPI 4 kartu', (await tiles.count()) === 4);
const tileVals = await page.locator('#tiles .tile .value').allInnerTexts();
const tileNotes = await page.locator('#tiles .tile .note').allInnerTexts();
step('KPI angka "—" semua (tanpa data palsu)', tileVals.every(v => v.trim() === '—'), tileVals.join(','));
step('KPI bertanda "Segera hadir"', tileNotes.every(n => n.includes('Segera hadir')), tileNotes.join(' | '));
const tileLabels = await page.locator('#tiles .tile .label').allInnerTexts();
step('KPI label PM/CM/WO', /PM Terjadwal/.test(tileLabels.join()) && /CM Terbuka/.test(tileLabels.join()) && /WO Aktif/.test(tileLabels.join()) && /WO Selesai/.test(tileLabels.join()), tileLabels.join(','));
// Utility boxes
const uboxes = page.locator('#uboxList .ubox');
step('Utility 4 kotak', (await uboxes.count()) === 4);
const uboxNames = await page.locator('#uboxList .ubox-name').allInnerTexts();
step('Utility = LWBP/WBP/Air PDAM/Gas LPG', JSON.stringify(uboxNames) === JSON.stringify(['Listrik LWBP', 'Listrik WBP', 'Air (PDAM)', 'Gas (LPG)']), uboxNames.join(','));
const berandaText = await page.locator('[data-screen="beranda"]').innerText();
const solarCtx = (berandaText.match(/.{0,60}Solar.{0,60}/i) || [''])[0];
step('Solar TIDAK di Beranda', !/solar/i.test(berandaText), solarCtx.replace(/\n/g, ' | '));
step('bottom nav 5 item', (await page.locator('#bottomNav button').count()) === 5, (await page.locator('#bottomNav button').allInnerTexts()).join(','));
const overflow390 = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
step('overflow horizontal 0 di 390px', overflow390 <= 0, String(overflow390));
await page.screenshot({ path: QA + 'v0-beranda-390.png', fullPage: true });
await page.evaluate(() => window.scrollTo(0, 0));

// --- 3. Alur fungsi: Utility (PDAM) ---
await page.click('#bottomNav [data-nav="utility"]'); await page.waitForTimeout(400);
step('layar Utility aktif', (await page.locator('[data-screen="utility"].active').count()) === 1);
const meterOpts = await page.locator('#meter option').allInnerTexts();
step('modul Utility memuat 5 meter incl Solar', meterOpts.length === 5 && /Solar/.test(meterOpts.join()), meterOpts.join(' | '));
await page.selectOption('#meter', '1'); // Air (PDAM)
await page.fill('#uvalue', '20985.33');
await page.click('#previewBtn'); await page.waitForSelector('#uPreview.show', { timeout: 5000 }).catch(() => null);
const prevTxt = await page.locator('#uPreview').innerText();
step('preview Utility tampil (angka + Rp)', /Rp/.test(prevTxt) && /\d/.test(prevTxt), prevTxt.replace(/\n/g, ' | '));
await page.screenshot({ path: QA + 'v0-utility-390.png' });
await page.click('#saveUBtn'); await page.waitForTimeout(900);
const uMsg = await page.locator('#uMsg').innerText();
step('Utility PDAM tersimpan', /tersimpan/i.test(uMsg), uMsg);
// Beranda berubah setelah simpan?
await page.click('#bottomNav [data-nav="beranda"]'); await page.waitForTimeout(600);
const uboxAfter = await page.locator('#uboxList').innerText();
step('kotak Air PDAM terisi setelah simpan (bukan "—")', /Air \(PDAM\)/.test(uboxAfter) && !/Belum ada reading hari ini/.test(uboxAfter.split('Air (PDAM)')[1]?.split('\n').slice(0, 3).join(' ') || ''), uboxAfter.replace(/\n/g, ' | ').slice(0, 300));
// POC
await page.click('#bottomNav [data-nav="poc"]'); await page.waitForTimeout(300);
await page.fill('#pcs', '100676'); await page.click('#savePBtn'); await page.waitForTimeout(900);
const pMsg = await page.locator('#pMsg').innerText();
step('POC tersimpan', /100\.676/.test(pMsg), pMsg);
// Good Issue
await page.click('#bottomNav [data-nav="sparepart"]'); await page.waitForTimeout(300);
await page.fill('#qty', '2'); await page.fill('#reason', 'Penggantian bearing slicer'); await page.fill('#job', 'WO-2026-001');
await page.click('#issueBtn'); await page.waitForTimeout(900);
const sMsg = await page.locator('#sMsg').innerText();
step('Good Issue menunggu persetujuan', /menunggu persetujuan/i.test(sMsg), sMsg);
// Laporan + CSV
await page.click('#bottomNav [data-nav="laporan"]'); await page.waitForTimeout(300);
await page.click('#repBtn'); await page.waitForTimeout(800);
const rOut = await page.locator('#rOut').innerText();
step('laporan harian tampil', rOut.length > 20 && /Rp/.test(rOut), rOut.replace(/\n/g, ' | ').slice(0, 300));
const dlPromise = page.waitForEvent('download', { timeout: 5000 }).catch(() => null);
await page.click('#csvBtn');
const dl = await dlPromise;
step('CSV laporan terunduh', !!dl && /csv/i.test(dl ? dl.suggestedFilename() : ''), dl ? dl.suggestedFilename() : 'tidak ada download');

// --- Approve sebagai sparepart ---
await page.click('.topbar [data-logout]').catch(() => page.click('[data-logout]'));
await page.waitForSelector('#loginTitle', { timeout: 5000 }); await page.waitForTimeout(300);
await page.fill('#email', 'sparepart@ess.demo'); await page.fill('#pass', 'Sparepart123!');
await page.click('#loginBtn'); await page.waitForSelector('[data-screen="beranda"].active', { timeout: 10000 }); await page.waitForTimeout(600);
await page.click('#bottomNav [data-nav="sparepart"]'); await page.waitForTimeout(500);
const approveCount = await page.locator('[data-screen="sparepart"].active [data-approve]').count();
step('tombol Setujui tampil (sparepart)', approveCount >= 1, String(approveCount));
await page.locator('[data-screen="sparepart"].active [data-approve]').first().scrollIntoViewIfNeeded(); await page.waitForTimeout(300);
await page.screenshot({ path: QA + 'v0-approve-390.png' });
await page.locator('[data-screen="sparepart"].active [data-approve]').first().click(); await page.waitForTimeout(1000);
const sMsg2 = await page.locator('#sMsg').innerText();
step('approve berhasil, stok berkurang', /disetujui/i.test(sMsg2) || /Sisa stok/i.test(sMsg2), sMsg2);

// --- 4. Cek larangan & kualitas (HTML tersaji + render) ---
const html = await (await fetch(BASE)).text();
step('tanpa "tanpa shift"', !html.toLowerCase().includes('tanpa shift'));
step('tanpa "trial"', !/trial/i.test(html));
step('tanpa JSON <pre> mentah', !html.includes('<pre'));
step('tanpa data palsu "Alex"/"2024" di HTML', !html.includes('Alex') && !html.includes('2024'));
const fullText = await page.evaluate(() => document.body.innerText);
step('tanpa "tanpa shift" di teks render', !/tanpa shift/i.test(fullText));
const primaryBg = await page.evaluate(() => { const b = document.querySelector('.btn'); return b ? getComputedStyle(b).backgroundColor : 'none'; });
step('warna primer merah Sari Roti #E30613', primaryBg === 'rgb(227, 6, 19)', primaryBg);
const bodyBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
step('latar putih bersih', bodyBg === 'rgb(255, 255, 255)', bodyBg);
step('console error 0 (mobile)', errors.length === 0, errors.join('; '));

// --- Desktop ---
const ctx2 = await browser.newContext({ viewport: { width: 1280, height: 900 }, timezoneId: 'Asia/Makassar' });
const p2 = await ctx2.newPage();
p2.on('console', m => { if (m.type() === 'error' && !m.text().includes('401')) errors.push('desktop: ' + m.text()); });
p2.on('pageerror', e => errors.push('desktop: ' + String(e)));
await p2.goto(BASE, { waitUntil: 'networkidle' });
await p2.evaluate(() => localStorage.clear()); await p2.reload({ waitUntil: 'networkidle' });
await p2.click('#loginBtn'); await p2.waitForSelector('[data-screen="beranda"].active', { timeout: 10000 }); await p2.waitForTimeout(600);
step('sidebar desktop tampil', await p2.locator('.sidebar').isVisible());
const overflowDesk = await p2.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
step('overflow horizontal 0 di desktop', overflowDesk <= 0, String(overflowDesk));
await p2.screenshot({ path: QA + 'v0-beranda-desktop.png', fullPage: true });
step('console error 0 (total)', errors.length === 0, errors.join('; '));

fs.writeFileSync(QA + 'v0-test-results.json', JSON.stringify({ base: BASE, results, pass: results.filter(r => r.ok).length, total: results.length, consoleErrors: errors }, null, 2));
await browser.close();
console.log(results.filter(r => r.ok).length + '/' + results.length + ' PASS');
process.exit(results.every(r => r.ok) ? 0 : 1);
