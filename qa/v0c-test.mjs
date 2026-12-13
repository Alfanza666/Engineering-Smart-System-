// QA Reality Check v0c — ESS Beranda (Hana)
// Playwright-core (headless shell) vs server lokal http://127.0.0.1:3322
// Data: /tmp/ess-v0c-qa.json (fresh) + seed kemarin via API (11 Des):
//   LWBP usage 200, WBP usage 200, PDAM usage 100; LPG tanpa kemarin.
// Jam dibekukan 12 Des 2026 08:00 WITA => "hari ini" = 12 Des, "kemarin" = 11 Des.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';

const BASE = 'http://127.0.0.1:3322';
const QA = '/home/hatch/workspace/goals/engineering-smart-system-build/ess-go/qa/';
const SHELL = process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';
const results = [];
const step = (name, ok, detail = '') => { results.push({ name, ok, detail: String(detail).slice(0, 500) }); console.log((ok ? 'PASS' : 'FAIL'), '|', name, detail ? '| ' + String(detail).slice(0, 300) : ''); };

const browser = await chromium.launch({ executablePath: SHELL });
const errors = [];

// ---------- Konteks 390px ----------
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar' });
const page = await ctx.newPage();
page.on('console', m => { if (m.type() === 'error') errors.push(m.text() + ' @' + JSON.stringify(m.location())); });
page.on('pageerror', e => errors.push(String(e)));
page.on('response', r => { if (r.status() >= 400) errors.push('HTTP ' + r.status() + ' ' + r.url()); });
await page.clock.install();
await page.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page.goto(BASE, { waitUntil: 'networkidle' });

step('login tampil', await page.locator('#loginTitle').isVisible());
await page.screenshot({ path: QA + 'v0c-login-390.png' });
await page.fill('#email', 'operator@ess.demo');
await page.fill('#pass', 'Operator123!');
await page.click('#loginBtn');
await page.waitForSelector('[data-screen="beranda"].active');
await page.waitForTimeout(1500); // animasi masuk + count-up selesai

// ---------- Ukur grid 4 kolom (390px) ----------
const measure = await page.evaluate(() => {
  const q = s => Array.from(document.querySelectorAll(s));
  const box = el => { const r = el.getBoundingClientRect(); return { x: Math.round(r.x), y: Math.round(r.y), w: Math.round(r.width), h: Math.round(r.height) }; };
  const cs = el => getComputedStyle(el);
  const tiles = q('#tiles .tile'), uboxes = q('#uboxList .ubox');
  const cardK = document.querySelector('.kpis'), cardU = document.querySelector('.utilboxes');
  const oneRow = arr => arr.length === 4 && new Set(arr.map(b => Math.round(b.getBoundingClientRect().y))).size === 1;
  return {
    tiles: tiles.map(box), uboxes: uboxes.map(box),
    tilesOneRow: oneRow(tiles), uboxOneRow: oneRow(uboxes),
    tileGap: tiles.length === 4 ? Math.round(tiles[1].getBoundingClientRect().x - tiles[0].getBoundingClientRect().right) : null,
    uboxGap: uboxes.length === 4 ? Math.round(uboxes[1].getBoundingClientRect().x - uboxes[0].getBoundingClientRect().right) : null,
    cardPadK: cardK ? cs(cardK).padding : null, cardPadU: cardU ? cs(cardU).padding : null,
    tileLabelFs: tiles[0] ? cs(tiles[0].querySelector('.label')).fontSize : null,
    tileValueFs: tiles[0] ? cs(tiles[0].querySelector('.value')).fontSize : null,
    uboxNameFs: uboxes[0] ? cs(uboxes[0].querySelector('.ubox-name')).fontSize : null,
    uboxBigFs: uboxes[0] ? cs(uboxes[0].querySelector('.ubox-big')).fontSize : null,
    tileLabelTxt: tiles.map(t => t.querySelector('.label').textContent),
    tileNoteTxt: tiles.map(t => t.querySelector('.note').textContent.trim()),
    uboxNameTxt: uboxes.map(u => u.querySelector('.ubox-name').textContent),
    uboxTrendTxt: uboxes.map(u => { const t = u.querySelector('.utrend'); return t ? t.textContent.trim() : null; }),
    uboxTrendLines: uboxes.map(u => { const t = u.querySelector('.utrend'); return t ? Math.round(t.getBoundingClientRect().height / 13) : null; }),
    uboxMetaTrunc: uboxes.map(u => { const m = u.querySelector('.ubox-meta'); return m ? (m.scrollWidth > m.clientWidth) : null; }),
    uboxTrendCls: uboxes.map(u => { const t = u.querySelector('.utrend'); return t ? t.className : null; }),
    uboxTrendColor: uboxes.map(u => { const t = u.querySelector('.utrend'); return t ? cs(t).color : null; }),
    uboxAria: uboxes.map(u => u.getAttribute('aria-label')),
    tileHasTrend: tiles.map(t => !!t.querySelector('.utrend')),
    datelineVisible: (() => { const d = document.querySelector('#dateLine'); if (!d) return 'no-el'; const r = d.getBoundingClientRect(); return r.height > 0 && cs(d).display !== 'none' ? d.textContent : 'hidden/empty'; })(),
    headMarginB: cs(document.querySelector('.head')).marginBottom,
    gridGap: cs(document.querySelector('.grid')).gap,
    mainMaxW: cs(document.querySelector('main')).maxWidth,
    mainPadB: cs(document.querySelector('main')).paddingBottom,
    mainW: Math.round(document.querySelector('main').getBoundingClientRect().width),
    hOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    tilesGrid: cs(document.querySelector('#tiles')).gridTemplateColumns,
    uboxGrid: cs(document.querySelector('#uboxList')).gridTemplateColumns,
    quickBtn: (() => { const b = document.querySelector('.quick button'); if (!b) return null; const r = b.getBoundingClientRect(); return { h: Math.round(r.height), fs: cs(b).fontSize, gap: cs(document.querySelector('.quick')).gap, iconW: Math.round(b.querySelector('svg').getBoundingClientRect().width) }; })(),
    solarOnBeranda: document.querySelector('[data-screen="beranda"]').innerText.includes('Solar'),
    berandaText: document.querySelector('[data-screen="beranda"]').innerText,
  };
});
console.log(JSON.stringify(measure, null, 1));
step('KPI 4 kolom 1 baris di 390px', measure.tilesOneRow, JSON.stringify(measure.tiles.map(t => t.x + '+' + t.w)));
step('Utility 4 kolom 1 baris di 390px', measure.uboxOneRow, JSON.stringify(measure.uboxes.map(t => t.x + '+' + t.w)));
step('lebar kolom KPI >=75px', measure.tiles.every(t => t.w >= 75), 'min=' + Math.min(...measure.tiles.map(t => t.w)));
step('lebar kolom Utility >=75px', measure.uboxes.every(t => t.w >= 75), 'min=' + Math.min(...measure.uboxes.map(t => t.w)));
step('gap antar-tile 6-8px', measure.tileGap >= 6 && measure.tileGap <= 8 && measure.uboxGap >= 6 && measure.uboxGap <= 8, `tile=${measure.tileGap} ubox=${measure.uboxGap}`);
step('padding kartu KPI/Utility 10-12px', /^(10|11|12)px/.test(measure.cardPadK) && /^(10|11|12)px/.test(measure.cardPadU), `kpi=${measure.cardPadK} util=${measure.cardPadU}`);
step('label KPI 10px, angka KPI 15px', measure.tileLabelFs === '10px' && measure.tileValueFs === '15px', `${measure.tileLabelFs}/${measure.tileValueFs}`);
step('label utility 10px, nilai 14px', measure.uboxNameFs === '10px' && measure.uboxBigFs === '14px', `${measure.uboxNameFs}/${measure.uboxBigFs}`);
step('tinggi tile KPI ±68px (spek §2.2)', measure.tiles.every(t => t.h >= 60 && t.h <= 76), JSON.stringify(measure.tiles.map(t => t.h)) + ' — target spek tidak tercapai, lihat F-01');
step('tinggi tile utility ±96px', measure.uboxes.every(t => t.h >= 88 && t.h <= 104), JSON.stringify(measure.uboxes.map(t => t.h)));
step('kolom sama lebar = minmax(0,1fr) bekerja', (() => { const w = measure.uboxes.map(t => t.w); const w2 = measure.tiles.map(t => t.w); return Math.max(...w) - Math.min(...w) <= 1 && Math.max(...w2) - Math.min(...w2) <= 1; })(), 'ubox=' + JSON.stringify(measure.uboxes.map(t => t.w)) + ' tile=' + JSON.stringify(measure.tiles.map(t => t.w)));
step('tren 1 baris (nowrap §3.2)', measure.uboxTrendLines.every(n => n === 1), 'baris tren=' + JSON.stringify(measure.uboxTrendLines) + ' — "↑ 10% vs kemarin" 86px > kolom 65px, lihat F-02');
step('meta utility 1 baris (ellipsis)', measure.uboxMetaTrunc.every(v => v === true), JSON.stringify(measure.uboxMetaTrunc));
step('label KPI super pendek (PM/CM)', measure.tileLabelTxt[0] === 'PM' && measure.tileLabelTxt[1] === 'CM', JSON.stringify(measure.tileLabelTxt));
step('label utility pendek (LWBP/WBP/Air PDAM/Gas LPG)', JSON.stringify(measure.uboxNameTxt) === JSON.stringify(['LWBP', 'WBP', 'Air PDAM', 'Gas LPG']), JSON.stringify(measure.uboxNameTxt));
step('tile KPI tanpa baris tren', measure.tileHasTrend.every(v => !v));
step('tidak ada Solar di Beranda', !measure.solarOnBeranda);
step('dateline di atas sapaan dihapus/digabung', measure.datelineVisible === 'hidden/empty' || measure.datelineVisible === 'no-el', String(measure.datelineVisible));
step('head margin bawah 10px', measure.headMarginB === '10px', measure.headMarginB);
step('gap antar-section 8px di mobile', measure.gridGap === '8px', measure.gridGap);
step('main max-width 480px', measure.mainMaxW === '480px', measure.mainMaxW);
step('quick action 44px/16px/12px gap 6px', measure.quickBtn && measure.quickBtn.h === 44 && measure.quickBtn.fs === '12px' && measure.quickBtn.iconW === 16, JSON.stringify(measure.quickBtn));
step('tidak ada overflow horizontal', measure.hOverflow <= 0, String(measure.hOverflow));
step('KPI berisi — + Segera hadir', measure.berandaText.includes('Segera hadir'));
step('tidak ada "tanpa shift"/"trial" di Beranda', !/trial/i.test(measure.berandaText) && !measure.berandaText.includes('tanpa shift'));

// Tren staging: belum ada reading hari ini -> semua "—" tanpa panah
step('tren kosong (belum input hari ini): semua "—" tanpa panah', measure.uboxTrendTxt.every(t => t === '—'), JSON.stringify(measure.uboxTrendTxt));
step('aria-label tile tren ada (naik/turun/dibelakang)', measure.uboxAria.every(a => a && /naik|turun|sama|belum ada/i.test(a)), JSON.stringify(measure.uboxAria));
await page.screenshot({ path: QA + 'v0c-beranda-390.png' });
await page.screenshot({ path: QA + 'v0c-beranda-390-full.png', fullPage: true });

// ---------- Klik ubox SELAMA animasi masuk ----------
// Reload: login tersimpan di localStorage -> beranda render ulang + stagger.
// Klik via evaluate SEGERA setelah ubox muncul (tanpa menunggu stabil ala
// Playwright, yang justru menunggu animasi selesai) + catat opacity saat klik.
await page.reload({ waitUntil: 'domcontentloaded' });
await page.waitForSelector('#uboxList .ubox', { state: 'attached' });
const clickMid = await page.evaluate(() => {
  const u = document.querySelector('#uboxList .ubox');
  const tile = document.querySelector('#tiles .tile');
  const op = tile ? getComputedStyle(tile).opacity : null;
  u.click();
  return { opacityAtClick: op, t: performance.now() };
});
await page.waitForTimeout(400);
const afterClick = await page.evaluate(() => ({ screen: document.querySelector('.screen.active')?.getAttribute('data-screen'), meter: document.querySelector('#meter')?.value }));
step('klik ubox selama animasi masuk -> pindah ke Utility', afterClick.screen === 'utility' && parseFloat(clickMid.opacityAtClick) < 1, `screen=${afterClick.screen} meter=${afterClick.meter} opacityTileSaatKlik=${clickMid.opacityAtClick}`);
await page.screenshot({ path: QA + 'v0c-utility-390.png' });

// ---------- Alur input Utility hari ini via UI (4 meter) ----------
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

// ---------- Beranda: cek tren merah ----------
// Kembali ke Beranda; stagger ulang TIDAK boleh (cek opacity tile 60ms setelah nav).
await page.click('#bottomNav [data-nav="beranda"]');
await page.waitForTimeout(60);
const midReturn = await page.evaluate(() => {
  const t = document.querySelector('#tiles .tile');
  return t ? getComputedStyle(t).opacity : null;
});
await page.waitForTimeout(1500); // count-up 500ms selesai
const trend = await page.evaluate(() => {
  const uboxes = Array.from(document.querySelectorAll('#uboxList .ubox'));
  return uboxes.map(u => {
    const t = u.querySelector('.utrend');
    const big = u.querySelector('.ubox-big');
    return { name: u.querySelector('.ubox-name').textContent, trend: t ? t.textContent.trim() : null, cls: t ? t.className : null, color: t ? getComputedStyle(t).color : null, big: big ? big.textContent.trim() : null, aria: u.getAttribute('aria-label'), h: Math.round(u.getBoundingClientRect().height), trendLines: t ? Math.round(t.getBoundingClientRect().height / 13) : null };
  });
});
console.log('TREND:', JSON.stringify(trend, null, 1));
const byName = Object.fromEntries(trend.map(t => [t.name, t]));
step('tren LWBP naik: ↑ merah + persen bertanda + vs kemarin', byName['LWBP'] && /^↑ \+10% vs kemarin$/.test(byName['LWBP'].trend) && byName['LWBP'].color === 'rgb(227, 6, 19)', JSON.stringify(byName['LWBP']));
step('tren LWBP persen BERTANDA +', byName['LWBP'] && byName['LWBP'].trend.includes('+10%'), byName['LWBP']?.trend);
step('tren WBP turun: ↓ merah + persen bertanda − + vs kemarin', byName['WBP'] && /^↓ −10% vs kemarin$/.test(byName['WBP'].trend) && byName['WBP'].color === 'rgb(227, 6, 19)', JSON.stringify(byName['WBP']));
step('tren WBP TIDAK hijau', byName['WBP'] && byName['WBP'].color !== 'rgb(30, 122, 70)', byName['WBP']?.color);
step('tren Air PDAM sama: — 0% vs kemarin (abu, tanpa panah)', byName['Air PDAM'] && byName['Air PDAM'].trend === '— 0% vs kemarin' && byName['Air PDAM'].cls.includes('flat'), JSON.stringify(byName['Air PDAM']));
step('tren Gas LPG tanpa kemarin: — tanpa panah', byName['Gas LPG'] && byName['Gas LPG'].trend === '—' && byName['Gas LPG'].cls.includes('none'), JSON.stringify(byName['Gas LPG']));
step('tren 1 baris SETELAH ada data (nowrap §3.2)', trend.every(t => t.trendLines === 1), 'baris tren=' + JSON.stringify(trend.map(t => t.trendLines)) + ' — teks 86px > kolom 65px, lihat F-02');
step('tinggi tile utility ±96px SETELAH ada data', trend.every(t => t.h >= 88 && t.h <= 104), 'h=' + JSON.stringify(trend.map(t => t.h)) + ' — dipengaruhi wrap tren (F-02)');
step('aria-label tren menyebut naik/turun/sama/belum ada', trend.every(t => t.aria && /naik|turun|sama|belum ada/i.test(t.aria)), JSON.stringify(trend.map(t => t.aria)));
step('nilai akhir count-up persis data (220/180/100/50)', ['220', '180', '100', '50'].every((v, i) => trend[i].big.startsWith(v)), JSON.stringify(trend.map(t => t.big)));
step('stagger TIDAK ulang saat kembali dari layar lain', midReturn === '1' || midReturn === null, 'opacity tile 60ms stlh kembali=' + midReturn);
await page.screenshot({ path: QA + 'v0c-beranda-tren-390.png' });

// ---------- Motion: transisi layar + press state (statis) ----------
const motion = await page.evaluate(() => {
  const s = getComputedStyle(document.querySelector('.screen.active'));
  const btn = document.querySelector('.btn');
  return { screenAnim: s.animationName + ' ' + s.animationDuration, btnTransition: getComputedStyle(btn).transition, hasTranslateX: !!document.querySelector('style,link') };
});
console.log('MOTION:', JSON.stringify(motion));
step('transisi layar 240ms (bukan instan)', motion.screenAnim.includes('240') || motion.screenAnim.includes('0.24'), motion.screenAnim);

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
await page.screenshot({ path: QA + 'v0c-poc-390.png' });

// ---------- Good Issue + approve ----------
// Operator buat permintaan; operator TIDAK boleh approve (tombol tidak ada).
await page.click('#bottomNav [data-nav="sparepart"]');
await page.waitForTimeout(500);
await page.selectOption('#mat', '1');
await page.fill('#qty', '2');
await page.fill('#reason', 'penggantian bearing slicer');
await page.fill('#job', 'WO-2026-001');
await page.click('#issueBtn');
await page.waitForTimeout(900);
const sMsg = await page.locator('#sMsg').innerText();
step('Good Issue terkirim', sMsg.includes('terkirim') || sMsg.includes('tersimpan') || sMsg.includes('berhasil'), sMsg.replace(/\n/g, ' | ').slice(0, 200));
await page.screenshot({ path: QA + 'v0c-sparepart-390.png' });
await page.click('#bottomNav [data-nav="beranda"]');
await page.waitForTimeout(1200);
const queueTxt = await page.locator('#queueList').innerText();
const approveAsOperator = await page.locator('#queueList [data-approve]').count();
step('antrean Beranda tampilkan Good Issue baru', queueTxt.includes('Bearing SLS'), queueTxt.replace(/\n/g, ' | ').slice(0, 300));
step('operator TIDAK melihat tombol Setujui (peran)', approveAsOperator === 0, 'tombol approve operator=' + approveAsOperator);

// Login ulang sebagai Admin Sparepart -> approve dari Beranda.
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
const csvPath = QA + 'v0c-laporan.csv';
await download.saveAs(csvPath);
const csv = fs.readFileSync(csvPath, 'utf8');
step('CSV terunduh + berisi data 12 Des', csv.includes('2026-12-12') && csv.length > 50, csv.split('\n').slice(0, 3).join(' | '));
await page.fill('#rdate', '2026-12-12');
await page.click('#repBtn');
await page.waitForTimeout(900);
const rOut = await page.locator('#rOut').innerText();
step('Lihat laporan per tanggal tampil', rOut.length > 20, rOut.replace(/\n/g, ' | ').slice(0, 300));
await page.screenshot({ path: QA + 'v0c-laporan-390.png' });

// ---------- prefers-reduced-motion ----------
const ctx2 = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, timezoneId: 'Asia/Makassar', reducedMotion: 'reduce' });
const page2 = await ctx2.newPage();
await page2.clock.install();
await page2.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await page2.goto(BASE, { waitUntil: 'networkidle' });
await page2.fill('#email', 'operator@ess.demo');
await page2.fill('#pass', 'Operator123!');
await page2.click('#loginBtn');
await page2.waitForSelector('[data-screen="beranda"].active');
await page2.waitForTimeout(300);
const rm = await page2.evaluate(() => {
  const t = document.querySelector('#uboxList .ubox .ubox-big');
  const tile = document.querySelector('#tiles .tile');
  return { big: t ? t.textContent.trim() : null, tileAnim: tile ? getComputedStyle(tile).animationName : null, tileOpacity: tile ? getComputedStyle(tile).opacity : null };
});
step('reduced-motion: angka langsung nilai akhir (tanpa count-up)', rm.big && rm.big.startsWith('220'), JSON.stringify(rm));
step('reduced-motion: animasi dimatikan', rm.tileAnim === 'none' || rm.tileOpacity === '1', JSON.stringify(rm));
await ctx2.close();

// ---------- Desktop 1280px ----------
const ctxD = await browser.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1, timezoneId: 'Asia/Makassar' });
const pageD = await ctxD.newPage();
await pageD.clock.install();
await pageD.clock.setFixedTime(new Date('2026-12-12T08:00:00+08:00'));
await pageD.goto(BASE, { waitUntil: 'networkidle' });
await pageD.fill('#email', 'operator@ess.demo');
await pageD.fill('#pass', 'Operator123!');
await pageD.click('#loginBtn');
await pageD.waitForSelector('[data-screen="beranda"].active');
await pageD.waitForTimeout(1500);
const desk = await pageD.evaluate(() => {
  const tiles = Array.from(document.querySelectorAll('#tiles .tile'));
  const uboxes = Array.from(document.querySelectorAll('#uboxList .ubox'));
  const main = document.querySelector('main');
  return {
    mainW: Math.round(main.getBoundingClientRect().width),
    mainMaxW: getComputedStyle(main).maxWidth,
    tilesOneRow: new Set(tiles.map(t => Math.round(t.getBoundingClientRect().y))).size === 1,
    uboxOneRow: new Set(uboxes.map(t => Math.round(t.getBoundingClientRect().y))).size === 1,
    tileW: Math.round(tiles[0].getBoundingClientRect().width),
    tileValueFs: getComputedStyle(tiles[0].querySelector('.value')).fontSize,
    uboxBigFs: getComputedStyle(uboxes[0].querySelector('.ubox-big')).fontSize,
    sideNavVisible: getComputedStyle(document.querySelector('#sideNav')).display !== 'none',
    bottomNavVisible: getComputedStyle(document.querySelector('#bottomNav')).display !== 'none',
    docOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    cardOverflow: Array.from(document.querySelectorAll('.grid > *')).map(el => ({ c: el.className, sw: el.scrollWidth, cw: el.clientWidth })),
  };
});
console.log('DESKTOP:', JSON.stringify(desk));
step('desktop: konten max 480px di tengah', desk.mainW <= 500, `mainW=${desk.mainW} maxW=${desk.mainMaxW}`);
step('desktop: tidak ada overflow konten kartu (span 12)', desk.cardOverflow.every(o => o.sw <= o.cw + 1) && desk.docOverflow <= 0, JSON.stringify(desk.cardOverflow) + ' doc=' + desk.docOverflow);
step('desktop: KPI 4 kolom 1 baris', desk.tilesOneRow, 'tileW=' + desk.tileW);
step('desktop: Utility 4 kolom 1 baris', desk.uboxOneRow);
await pageD.screenshot({ path: QA + 'v0c-beranda-desktop.png' });
await ctxD.close();

// ---------- Error konsol ----------
step('tanpa error konsol/pageerror', errors.length === 0, errors.slice(0, 5).join(' ;; '));

await browser.close();
const pass = results.filter(r => r.ok).length, fail = results.filter(r => !r.ok).length;
console.log(`\nTOTAL: ${pass} PASS / ${fail} FAIL dari ${results.length}`);
fs.writeFileSync(QA + 'v0c-test-results.json', JSON.stringify({ date: '2026-12-12', base: BASE, pass, fail, total: results.length, results }, null, 2));
process.exit(fail > 0 ? 1 : 0);
