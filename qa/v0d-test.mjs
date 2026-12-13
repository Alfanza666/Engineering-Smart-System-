// QA Reality Check v0d — ESS Beranda (Hana, Reality Checker)
// Playwright-core (headless shell) vs server lokal http://127.0.0.1:3323
// Data: /tmp/ess-v0d-qa.json (fresh) + seed kemarin via API (11 Des 2026):
//   LWBP 200200 (usage 200), WBP 100200 (usage 200), PDAM 20985.33 (usage 100); LPG tanpa kemarin.
// Jam dibekukan 12 Des 2026 08:00 WITA => "hari ini" = 12 Des, "kemarin" = 11 Des.
// Fokus v0d: (1) section Perawatan & Work Order DIHAPUS dari Beranda,
// (2) claymorphism terukur (radius kartu >=20px, box-shadow inset).
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';

const BASE = 'http://127.0.0.1:3323';
const QA = '/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/';
const SHELL = process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const results = [];
const step = (name, ok, detail = '') => { results.push({ name, ok, detail: String(detail).slice(0, 600) }); console.log((ok ? 'PASS' : 'FAIL'), '|', name, detail ? '| ' + String(detail).slice(0, 320) : ''); };

const browser = await chromium.launch({ executablePath: SHELL });
const errors = [];
let expect401 = false; // login salah sengaja -> 401 /api/login adalah hasil yang diharapkan, bukan error konsol
const watch = page => {
  page.on('console', m => { if (m.type() === 'error' && !(expect401 && /401|login/i.test(m.text()))) errors.push(m.text() + ' @' + JSON.stringify(m.location())); });
  page.on('pageerror', e => errors.push(String(e)));
  page.on('response', r => { if (r.status() >= 400 && !(expect401 && r.status() === 401 && r.url().includes('/api/login'))) errors.push('HTTP ' + r.status() + ' ' + r.url()); });
};

// ---------- Konteks 390px ----------
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
const page = await ctx.newPage();
watch(page);
await page.clock.install();
await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page.goto(BASE, { waitUntil: 'networkidle' });

step('login tampil', await page.locator('#loginTitle').isVisible());
await page.screenshot({ path: QA + 'v0d-login-390.png' });

// Login salah ditolak
expect401 = true;
await page.fill('#email', 'operator@ess.demo');
await page.fill('#pass', 'SalahPassword!');
await page.click('#loginBtn');
await page.waitForTimeout(900);
const wrong = await page.evaluate(() => ({
  loginVisible: !!document.querySelector('#loginTitle') && getComputedStyle(document.querySelector('.login-screen')).display !== 'none',
  berandaActive: !!document.querySelector('[data-screen="beranda"].active'),
  bodyText: document.body.innerText.slice(0, 400),
}));
expect401 = false;
step('login salah ditolak (tetap di login, Beranda tidak aktif)', wrong.loginVisible && !wrong.berandaActive, wrong.bodyText.replace(/\n/g, ' | ').slice(0, 250));

// Login operator benar
await page.fill('#email', 'operator@ess.demo');
await page.fill('#pass', 'Operator123!');
await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');
await page.waitForTimeout(1500); // animasi masuk + count-up selesai

// ---------- Ukur Beranda 390px: penghapusan Perawatan, urutan, clay ----------
const measure = await page.evaluate(() => {
  const q = s => Array.from(document.querySelectorAll(s));
  const box = el => { const r = el.getBoundingClientRect(); return { x: Math.round(r.x), y: Math.round(r.y), w: Math.round(r.width), h: Math.round(r.height) }; };
  const cs = el => getComputedStyle(el);
  const beranda = document.querySelector('[data-screen="beranda"]');
  const uboxes = q('#uboxList .ubox');
  const cards = q('[data-screen="beranda"] .grid > .card');
  const clayOf = el => el ? { radius: cs(el).borderTopLeftRadius, shadow: cs(el).boxShadow, hasInset: cs(el).boxShadow.includes('inset') } : null;
  const order = [];
  const greet = document.querySelector('#greetTitle');
  if (greet) order.push({ key: 'sapaan', y: Math.round(greet.getBoundingClientRect().y + window.scrollY), txt: greet.textContent });
  cards.forEach(c => order.push({ key: c.className.replace('card ', ''), y: Math.round(c.getBoundingClientRect().y + window.scrollY), txt: (c.querySelector('h2') || {}).textContent || '' }));
  return {
    berandaText: beranda.innerText,
    greetTxt: greet ? greet.textContent : null,
    order,
    cardClasses: cards.map(c => c.className),
    cardHeads: cards.map(c => (c.querySelector('h2') || {}).textContent || ''),
    uboxes: uboxes.map(box),
    uboxOneRow: uboxes.length === 4 && new Set(uboxes.map(b => Math.round(b.getBoundingClientRect().y))).size === 1,
    uboxGap: uboxes.length === 4 ? Math.round(uboxes[1].getBoundingClientRect().x - uboxes[0].getBoundingClientRect().right) : null,
    uboxNameTxt: uboxes.map(u => u.querySelector('.ubox-name').textContent),
    uboxTrendTxt: uboxes.map(u => { const t = u.querySelector('.utrend'); return t ? t.textContent.trim() : null; }),
    uboxAria: uboxes.map(u => u.getAttribute('aria-label')),
    clayCard: clayOf(cards[0]),
    clayAllCards: cards.map(clayOf),
    clayUbox: clayOf(uboxes[0]),
    clayTopbar: clayOf(document.querySelector('.topbar')),
    clayQuick: clayOf(document.querySelector('.quick button')),
    clayBottomNav: clayOf(document.querySelector('#bottomNav')),
    bodyBg: cs(document.body).backgroundColor,
    hOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    mainMaxW: cs(document.querySelector('main')).maxWidth,
    solarOnBeranda: beranda.innerText.includes('Solar'),
  };
});
console.log(JSON.stringify({ ...measure, berandaText: measure.berandaText.slice(0, 800) }, null, 1));

// Penghapusan Perawatan & Work Order
step('Beranda TANPA teks "Perawatan"', !/perawatan/i.test(measure.berandaText));
step('Beranda TANPA teks "Segera hadir"', !/segera hadir/i.test(measure.berandaText));
step('Beranda TANPA tile PM/CM/WO', !/\b(PM|CM|WO)\b/.test(measure.berandaText), 'teks awal: ' + measure.berandaText.replace(/\n/g, ' | ').slice(0, 200));
step('Beranda TANPA "Work Order"', !/work order/i.test(measure.berandaText));
step('tidak ada elemen #tiles (KPI lama) di Beranda', await page.locator('[data-screen="beranda"] #tiles').count() === 0);
step('tidak ada Solar di Beranda', !measure.solarOnBeranda);

// Urutan: sapaan -> Utility -> Biaya Sparepart -> status -> grafik -> antrean -> aksi cepat
const keys = measure.order.map(o => o.key);
const expectedOrder = ['sapaan', 'utilboxes', 'costcard', 'statuscard', 'chartcard', 'queuecard', 'quickcard'];
step('urutan section Beranda persis spek', JSON.stringify(keys) === JSON.stringify(expectedOrder), JSON.stringify(measure.order));
step('urutan y menaik (visual top->bottom)', measure.order.every((o, i) => i === 0 || o.y > measure.order[i - 1].y), JSON.stringify(measure.order.map(o => o.y)));
step('sapaan tampil pertama', !!measure.greetTxt && /selamat/i.test(measure.greetTxt), measure.greetTxt);
step('kartu kedua = Biaya Sparepart', measure.cardHeads[1] === 'Biaya Sparepart', JSON.stringify(measure.cardHeads));

// 4 kotak Utility sejajar 1 baris gap rapat
step('Utility 4 kotak 1 baris di 390px', measure.uboxOneRow, JSON.stringify(measure.uboxes.map(t => t.x + '+' + t.w)));
step('gap antar-kotak Utility rapat 6-8px', measure.uboxGap >= 6 && measure.uboxGap <= 8, 'gap=' + measure.uboxGap);
step('lebar kolom Utility >=70px', measure.uboxes.every(t => t.w >= 70), 'min=' + Math.min(...measure.uboxes.map(t => t.w)));
step('label utility (LWBP/WBP/Air PDAM/Gas LPG)', JSON.stringify(measure.uboxNameTxt) === JSON.stringify(['LWBP', 'WBP', 'Air PDAM', 'Gas LPG']), JSON.stringify(measure.uboxNameTxt));
step('tren kosong (belum input hari ini): semua "—" tanpa panah', measure.uboxTrendTxt.every(t => t === '—'), JSON.stringify(measure.uboxTrendTxt));

// Claymorphism terukur
const radiusNum = c => c ? parseFloat(c.radius) : 0;
step('clay: border-radius kartu (.card) >=20px', radiusNum(measure.clayCard) >= 20, 'radius=' + measure.clayCard?.radius);
step('clay: SEMUA kartu Beranda radius >=20px', measure.clayAllCards.every(c => radiusNum(c) >= 20), JSON.stringify(measure.clayAllCards.map(c => c.radius)));
step('clay: box-shadow kartu mengandung inset', measure.clayCard?.hasInset === true, measure.clayCard?.shadow);
step('clay: SEMUA kartu box-shadow inset', measure.clayAllCards.every(c => c.hasInset), measure.clayAllCards.map(c => c.hasInset).join(','));
step('clay: kotak Utility box-shadow inset', measure.clayUbox?.hasInset === true, `radius=${measure.clayUbox?.radius} shadow=${measure.clayUbox?.shadow}`);
step('clay: radius kotak Utility >=20px', radiusNum(measure.clayUbox) >= 20, 'radius ubox=' + measure.clayUbox?.radius + ' (token --r-sm)');
step('clay: topbar + aksi cepat + bottomnav inset', [measure.clayTopbar, measure.clayQuick, measure.clayBottomNav].every(c => c && c.hasInset),
  `topbar r=${measure.clayTopbar?.radius} quick r=${measure.clayQuick?.radius} nav r=${measure.clayBottomNav?.radius}`);
step('tidak ada overflow horizontal 390px', measure.hOverflow <= 0, String(measure.hOverflow));
await page.screenshot({ path: QA + 'v0d-beranda-390.png' });
await page.screenshot({ path: QA + 'v0d-beranda-390-full.png', fullPage: true });

// ---------- Alur input Utility hari ini via UI (4 meter) ----------
await page.click('#bottomNav [data-nav="utility"]');
await page.waitForTimeout(600);
async function inputUtility(meterId, date, value, expectUsage) {
  await page.selectOption('#meter', String(meterId));
  await page.fill('#udate', date);
  await page.fill('#uvalue', String(value));
  await page.click('#previewBtn');
  await page.waitForSelector('#uPreview.show', { timeout: 5000 });
  const prev = await page.locator('#uPreview').innerText();
  const okPrev = prev.includes(String(expectUsage));
  await page.click('#saveUBtn');
  await page.waitForTimeout(900);
  const msg = await page.locator('#uMsg').innerText();
  return { okPrev, prev: prev.replace(/\n/g, ' | ').slice(0, 200), msg: msg.replace(/\n/g, ' | ').slice(0, 200), saved: msg.includes('tersimpan') };
}
const r5 = await inputUtility(5, '2026-12-12', '200420', '220');
step('Utility LWBP preview+simpan (usage 220)', r5.saved && r5.okPrev, r5.msg + ' || ' + r5.prev);
const r4 = await inputUtility(4, '2026-12-12', '100380', '180');
step('Utility WBP preview+simpan (usage 180)', r4.saved && r4.okPrev, r4.msg);
const r1 = await inputUtility(1, '2026-12-12', '21085.33', '100');
step('Utility PDAM preview+simpan (usage 100)', r1.saved && r1.okPrev, r1.msg);
const r2 = await inputUtility(2, '2026-12-12', '1050', '50');
step('Utility LPG preview+simpan (usage 50)', r2.saved && r2.okPrev, r2.msg);
await page.screenshot({ path: QA + 'v0d-utility-390.png' });

// ---------- Beranda: tren merah naik/turun ----------
await page.click('#bottomNav [data-nav="beranda"]');
await page.waitForTimeout(1600); // count-up selesai
const trend = await page.evaluate(() => Array.from(document.querySelectorAll('#uboxList .ubox')).map(u => {
  const t = u.querySelector('.utrend'), big = u.querySelector('.ubox-big');
  return { name: u.querySelector('.ubox-name').textContent, trend: t ? t.textContent.trim() : null, cls: t ? t.className : null, color: t ? getComputedStyle(t).color : null, big: big ? big.textContent.trim() : null, aria: u.getAttribute('aria-label'), h: Math.round(u.getBoundingClientRect().height), trendH: t ? Math.round(t.getBoundingClientRect().height) : null, trendLines: t ? Math.round(t.getBoundingClientRect().height / 13) : null };
}));
console.log('TREND:', JSON.stringify(trend, null, 1));
const byName = Object.fromEntries(trend.map(t => [t.name, t]));
step('tren LWBP naik: ↑ merah +10%', byName['LWBP'] && /^↑ \+10%$/.test(byName['LWBP'].trend) && byName['LWBP'].color === 'rgb(227, 6, 19)', JSON.stringify(byName['LWBP']));
step('tren WBP turun: ↓ merah −10% (bukan hijau)', byName['WBP'] && /^↓ −10%$/.test(byName['WBP'].trend) && byName['WBP'].color === 'rgb(227, 6, 19)', JSON.stringify(byName['WBP']));
step('tren Air PDAM sama: — 0%', byName['Air PDAM'] && byName['Air PDAM'].trend === '— 0%', JSON.stringify(byName['Air PDAM']));
step('tren Gas LPG tanpa kemarin: — tanpa panah', byName['Gas LPG'] && byName['Gas LPG'].trend === '—', JSON.stringify(byName['Gas LPG']));
step('tren 1 baris setelah ada data', trend.every(t => t.trendLines === 1), 'baris=' + JSON.stringify(trend.map(t => t.trendLines)) + ' h=' + JSON.stringify(trend.map(t => t.h)));
step('nilai akhir count-up persis data (220/180/100/50)', ['220', '180', '100', '50'].every((v, i) => trend[i].big.startsWith(v)), JSON.stringify(trend.map(t => t.big)));
step('aria-label tren menyebut naik/turun/sama/belum ada', trend.every(t => t.aria && /naik|turun|sama|belum ada/i.test(t.aria)), JSON.stringify(trend.map(t => t.aria)));
const overflowAfter = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
step('overflow horizontal 0 setelah data masuk', overflowAfter <= 0, String(overflowAfter));
await page.screenshot({ path: QA + 'v0d-beranda-tren-390.png' });
await page.screenshot({ path: QA + 'v0d-beranda-tren-390-full.png', fullPage: true });

// ---------- POC ----------
await page.click('#bottomNav [data-nav="poc"]');
await page.waitForTimeout(500);
await page.fill('#pdate', '2026-12-12');
await page.fill('#pcs', '100000');
await page.fill('#weight', '2500');
await page.click('#savePBtn');
await page.waitForTimeout(900);
const pMsg = await page.locator('#pMsg').innerText();
step('POC simpan', pMsg.includes('tersimpan'), pMsg.replace(/\n/g, ' | ').slice(0, 200));
await page.screenshot({ path: QA + 'v0d-poc-390.png' });

// ---------- Good Issue + approve ----------
await page.click('#bottomNav [data-nav="sparepart"]');
await page.waitForTimeout(500);
await page.selectOption('#mat', '1');
await page.fill('#qty', '2');
await page.fill('#reason', 'penggantian bearing slicer');
await page.fill('#job', 'WO-2026-001');
await page.click('#issueBtn');
await page.waitForTimeout(900);
const sMsg = await page.locator('#sMsg').innerText();
step('Good Issue terkirim', /terkirim|tersimpan|berhasil/.test(sMsg), sMsg.replace(/\n/g, ' | ').slice(0, 200));
await page.screenshot({ path: QA + 'v0d-sparepart-390.png' });
await page.click('#bottomNav [data-nav="beranda"]');
await page.waitForTimeout(1200);
const queueTxt = await page.locator('#queueList').innerText();
const approveAsOperator = await page.locator('#queueList [data-approve]').count();
step('antrean Beranda tampilkan Good Issue baru', queueTxt.includes('Bearing SLS'), queueTxt.replace(/\n/g, ' | ').slice(0, 300));
step('operator TIDAK melihat tombol Setujui (peran)', approveAsOperator === 0, 'tombol approve operator=' + approveAsOperator);

await page.locator('.topbar [data-logout]').click();
await page.waitForTimeout(500);
await page.fill('#email', 'sparepart@ess.demo');
await page.fill('#pass', 'Sparepart123!');
await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');
await page.waitForTimeout(1200);
const approveBtn = page.locator('#queueList [data-approve]').first();
step('sparepart melihat tombol Setujui', (await approveBtn.count()) === 1);
await approveBtn.click();
await page.waitForTimeout(1200);
const queueAfter = await page.locator('#queueList').innerText();
step('Good Issue disetujui (hilang dari antrean)', !queueAfter.includes('Bearing SLS'), queueAfter.replace(/\n/g, ' | ').slice(0, 200));

// ---------- Laporan + CSV ----------
await page.click('#bottomNav [data-nav="laporan"]');
await page.waitForTimeout(800);
const repTxt = await page.locator('[data-screen="laporan"]').innerText();
step('Laporan tampil (ringkasan 7 hari + tabel)', repTxt.includes('Ringkasan 7 hari') && repTxt.includes('Biaya per hari'), repTxt.replace(/\n/g, ' | ').slice(0, 300));
const dl = page.waitForEvent('download', { timeout: 8000 });
await page.click('#csvBtn');
const download = await dl;
const csvPath = QA + 'v0d-laporan.csv';
await download.saveAs(csvPath);
const csv = fs.readFileSync(csvPath, 'utf8');
step('CSV terunduh + berisi data 12 Des', csv.includes('2026-12-12') && csv.length > 50, csv.split('\n').slice(0, 3).join(' | '));
await page.fill('#rdate', '2026-12-12');
await page.click('#repBtn');
await page.waitForTimeout(900);
const rOut = await page.locator('#rOut').innerText();
step('Lihat laporan per tanggal tampil', rOut.length > 20, rOut.replace(/\n/g, ' | ').slice(0, 300));
await page.screenshot({ path: QA + 'v0d-laporan-390.png' });

// ---------- Desktop 1280px ----------
const ctxD = await browser.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1, timezoneId: 'Asia/Makassar' });
const pageD = await ctxD.newPage();
watch(pageD);
await pageD.clock.install();
await pageD.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await pageD.goto(BASE, { waitUntil: 'networkidle' });
await pageD.fill('#email', 'operator@ess.demo');
await pageD.fill('#pass', 'Operator123!');
await pageD.click('#loginBtn');
await pageD.waitForSelector('[data-screen="beranda"].active');
await pageD.waitForTimeout(1600);
const desk = await pageD.evaluate(() => {
  const uboxes = Array.from(document.querySelectorAll('#uboxList .ubox'));
  const cards = Array.from(document.querySelectorAll('[data-screen="beranda"] .grid > .card'));
  const beranda = document.querySelector('[data-screen="beranda"]');
  const main = document.querySelector('main');
  return {
    mainW: Math.round(main.getBoundingClientRect().width),
    mainMaxW: getComputedStyle(main).maxWidth,
    uboxOneRow: uboxes.length === 4 && new Set(uboxes.map(t => Math.round(t.getBoundingClientRect().y))).size === 1,
    uboxW: uboxes.map(t => Math.round(t.getBoundingClientRect().width)),
    uboxGap: Math.round(uboxes[1].getBoundingClientRect().x - uboxes[0].getBoundingClientRect().right),
    cardHeads: cards.map(c => (c.querySelector('h2') || {}).textContent || ''),
    clayRadius: cards.map(c => getComputedStyle(c).borderTopLeftRadius),
    clayInset: cards.map(c => getComputedStyle(c).boxShadow.includes('inset')),
    uboxRadius: getComputedStyle(uboxes[0]).borderTopLeftRadius,
    trendTxt: uboxes.map(u => u.querySelector('.utrend')?.textContent.trim()),
    hasPerawatan: /perawatan|segera hadir|work order/i.test(beranda.innerText),
    docOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    cardOverflow: cards.map(el => ({ c: el.className, sw: el.scrollWidth, cw: el.clientWidth })),
  };
});
console.log('DESKTOP:', JSON.stringify(desk));
step('desktop: TANPA Perawatan/Segera hadir/Work Order', !desk.hasPerawatan);
step('desktop: urutan kartu sama (Utility->Biaya Sparepart->...)', JSON.stringify(desk.cardHeads) === JSON.stringify(['Utility hari ini', 'Biaya Sparepart', 'Status hari ini', 'Biaya utility 7 hari', 'Good Issue menunggu', 'Aksi cepat']), JSON.stringify(desk.cardHeads));
step('desktop: Utility 4 kotak 1 baris gap rapat', desk.uboxOneRow && desk.uboxGap >= 6 && desk.uboxGap <= 8, `w=${JSON.stringify(desk.uboxW)} gap=${desk.uboxGap}`);
step('desktop: clay kartu radius >=20px + inset', desk.clayRadius.every(r => parseFloat(r) >= 20) && desk.clayInset.every(Boolean), `radius=${JSON.stringify(desk.clayRadius)} uboxRadius=${desk.uboxRadius}`);
step('desktop: tren tampil (naik/turun)', /↑/.test(desk.trendTxt[0] || '') && /↓/.test(desk.trendTxt[1] || ''), JSON.stringify(desk.trendTxt));
step('desktop: overflow 0', desk.docOverflow <= 0 && desk.cardOverflow.every(o => o.sw <= o.cw + 1), 'doc=' + desk.docOverflow + ' ' + JSON.stringify(desk.cardOverflow));
await pageD.screenshot({ path: QA + 'v0d-beranda-desktop.png' });
await pageD.screenshot({ path: QA + 'v0d-beranda-desktop-full.png', fullPage: true });
await ctxD.close();

// ---------- Error konsol ----------
step('tanpa error konsol/pageerror (401 login salah dikecualikan, disengaja)', errors.length === 0, errors.slice(0, 5).join(' ;; '));

await browser.close();
const pass = results.filter(r => r.ok).length, fail = results.filter(r => !r.ok).length;
console.log(`\nTOTAL: ${pass} PASS / ${fail} FAIL dari ${results.length}`);
fs.writeFileSync(QA + 'v0d-test-results.json', JSON.stringify({ date: '2026-12-12', base: BASE, pass, fail, total: results.length, measure: { order: measure.order, uboxes: measure.uboxes, uboxGap: measure.uboxGap, clayCard: measure.clayCard, clayUbox: measure.clayUbox, bodyBg: measure.bodyBg }, trend, desk, results }, null, 2));
process.exit(fail > 0 ? 1 : 0);
