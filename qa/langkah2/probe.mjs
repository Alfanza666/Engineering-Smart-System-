// Probe QA/HANA + Finish Gate — ESS Langkah 2 (staging saja, JANGAN produksi).
// Siap jalan begitu staging Langkah 2 hidup:
//   BASE_URL=http://127.0.0.1:PORT QA_USER=1001 QA_PASS='...' QA_MUTATE=1 \
//   QA_ROLE_USERS='operator:1001,spv:1002,adminsp:1003,management:1005,administrator:administrator' \
//   EXPECT_NOTIF='1001:1000,1005:1000' node qa/langkah2/probe.mjs
// QA_MUTATE=1 hanya di staging ber-seed QA: menguji penolakan meter mundur /
// POC negatif / duplikat (ketiganya wajib DITOLAK server; bila diterima = FAIL
// dan data staging berubah — itu memang temuan regresi logika).
// Keluar: results.json + shots/*.png di folder script ini. Exit 1 bila ada FAIL.
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const BASE = (process.env.BASE_URL || '').replace(/\/$/, '');
const QA_USER = process.env.QA_USER || '';
const QA_PASS = process.env.QA_PASS || '';
if (!BASE || !QA_USER || !QA_PASS) {
  console.error('WAJIB: BASE_URL, QA_USER, QA_PASS (akun QA staging). Contoh di kepala file.');
  process.exit(2);
}
if (/ess\.alfanza\.my\.id/.test(BASE) && process.env.ALLOW_PROD !== '1') {
  console.error('DITOLAK: BASE_URL menunjuk produksi. Probe ini hanya untuk staging.');
  process.exit(2);
}
const MUTATE = process.env.QA_MUTATE === '1';
const ROLE_USERS = Object.fromEntries((process.env.QA_ROLE_USERS || '')
  .split(',').map(s => s.trim()).filter(Boolean).map(s => s.split(':').map(x => x.trim())));
const EXPECT_NOTIF = Object.fromEntries((process.env.EXPECT_NOTIF || '')
  .split(',').map(s => s.trim()).filter(Boolean).map(s => s.split(':').map(x => x.trim())));
const EXPECT_SECTIONS = (process.env.EXPECT_SECTIONS || 'Utility,Sparepart,POC')
  .split(',').map(s => s.trim()).filter(Boolean);

let chromium;
for (const p of ['playwright-core',
  '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs',
  '/home/hatch/workspace/qa-board/pw/node_modules/playwright-core/index.mjs']) {
  try { ({ chromium } = await import(p)); break; } catch (e) { /* coba berikutnya */ }
}
if (!chromium) { console.error('playwright-core tidak ditemukan'); process.exit(2); }
const SHELL = process.env.PW_CHROMIUM ||
  process.env.HOME + '/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell';

const results = [], consoleErrors = [];
function check(id, name, ok, detail = '', sev = 'FAIL') {
  const status = ok ? 'PASS' : sev; // sev: FAIL | WARN | MANUAL
  results.push({ id, name, status, detail: String(detail).slice(0, 400) });
  console.log(status, id, name, detail ? '— ' + String(detail).slice(0, 200) : '');
  return !!ok;
}
const todayWITA = new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const daysAgo = n => new Date(Date.now() + 8 * 3600e3 - n * 86400e3).toISOString().slice(0, 10);

async function api(user, p, method = 'GET', body) {
  const lr = await fetch(BASE + '/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username: user, password: QA_PASS }) });
  const lj = await lr.json().catch(() => ({}));
  if (!lj.token) return { status: lr.status, j: lj, loginFail: true };
  const r = await fetch(BASE + p, { method, headers: { 'Content-Type': 'application/json',
    Authorization: 'Bearer ' + lj.token }, body: body ? JSON.stringify(body) : undefined });
  let j = null; try { j = await r.json(); } catch (e) { /* bukan JSON */ }
  return { status: r.status, j, me: lj.me || lj.user };
}

/* ============ 1. LOGIKA TIDAK BERUBAH (API, sebelum UI) ============ */
const health = await fetch(BASE + '/api/health').then(r => r.status).catch(() => 0);
check('LOG-00', 'staging hidup /api/health', health === 200, 'status=' + health);

// Notifikasi per role: angka persis bila EXPECT_NOTIF diberi; tanpa itu,
// minimal semua role login berhasil + count numerik + tidak semua identik
// membabi buta bila seed memang membedakan role (WARN, bukan FAIL).
const notifCounts = {};
const usersToCheck = Object.keys(EXPECT_NOTIF).length ? Object.keys(EXPECT_NOTIF)
  : [...new Set([QA_USER, ...Object.values(ROLE_USERS)])];
for (const u of usersToCheck) {
  const r = await api(u, '/api/notifications');
  const count = r.j && (r.j.count ?? (Array.isArray(r.j.items) ? r.j.items.length : undefined));
  notifCounts[u] = count;
  if (EXPECT_NOTIF[u] !== undefined)
    check('LOG-NOTIF-' + u, `notifikasi ${u} = ${EXPECT_NOTIF[u]} (angka kunci terkunci)`,
      count === Number(EXPECT_NOTIF[u]), 'count=' + count);
  else
    check('LOG-NOTIF-' + u, `notifikasi ${u} terbaca numerik`, Number.isFinite(count), 'count=' + count);
}
if (!Object.keys(EXPECT_NOTIF).length && usersToCheck.length > 1)
  check('LOG-NOTIF-ROLE', 'notifikasi berbeda antar-role sesuai seed (isi EXPECT_NOTIF untuk kunci persis)',
    new Set(Object.values(notifCounts)).size > 1, JSON.stringify(notifCounts), 'WARN');

// Kebasian jujur: freshness menyebut status basi/umur data, bukan diam.
const fresh = await api(QA_USER, '/api/data-freshness');
check('LOG-BASI', 'kebasian data tampil (stale/umur) di /api/data-freshness',
  fresh.j && /stale|basi|age|umur|last/i.test(JSON.stringify(fresh.j)),
  JSON.stringify(fresh.j).slice(0, 180));

// Angka kunci overview: ada, numerik, tidak NaN/negatif mustahil.
const ov = await api(QA_USER, '/api/overview');
const ovNums = ov.j ? Object.entries(ov.j).filter(([, v]) => typeof v === 'number') : [];
check('LOG-ANGKA', 'overview angka kunci numerik & masuk akal',
  ovNums.length >= 3 && ovNums.every(([, v]) => Number.isFinite(v)),
  ovNums.slice(0, 8).map(([k, v]) => k + '=' + v).join(' '));

if (MUTATE) {
  const mundur = await api(QA_USER, '/api/utility/batch', 'POST',
    { date: todayWITA, readings: [{ meter_id: 5, value: 1 }] });
  check('LOG-MUNDUR', 'meter mundur DITOLAK server', mundur.status >= 400,
    'status=' + mundur.status + ' ' + JSON.stringify(mundur.j).slice(0, 140));
  const pocNeg = await api(QA_USER, '/api/poc', 'POST', { date: todayWITA, pcs: -5 });
  check('LOG-POCNEG', 'POC negatif DITOLAK server', pocNeg.status >= 400, 'status=' + pocNeg.status);
  const dup = await api(QA_USER, '/api/utility/batch', 'POST',
    { date: daysAgo(3), readings: [{ meter_id: 5, value: 999999 }] });
  check('LOG-DUP', 'duplikat tanggal utility DITOLAK (koreksi lewat Riwayat)', dup.status >= 400,
    'status=' + dup.status + ' ' + JSON.stringify(dup.j).slice(0, 140));
} else {
  check('LOG-MUTATE', 'uji penolakan meter mundur/POC negatif/duplikat dilewati — set QA_MUTATE=1 di staging seed QA',
    false, 'belum dijalankan', 'MANUAL');
}

/* ============ 2. UI (Playwright, recon setelah networkidle) ============ */
const browser = await chromium.launch(fs.existsSync(SHELL) ? { executablePath: SHELL } : {});
async function login(user, width = 390, height = 844, theme = 'light') {
  const ctx = await browser.newContext({ viewport: { width, height }, timezoneId: 'Asia/Makassar',
    colorScheme: theme === 'dark' ? 'dark' : 'light' });
  await ctx.addInitScript(t => { try { localStorage.setItem('ess-theme', t); } catch (e) {} }, theme);
  const page = await ctx.newPage();
  page.on('pageerror', e => consoleErrors.push(user + ': ' + e.message));
  page.on('console', m => { if (m.type() === 'error') consoleErrors.push(user + ' console: ' + m.text()); });
  page.on('dialog', d => d.accept());
  await page.goto(BASE, { waitUntil: 'networkidle' });
  await page.fill('#username', user); await page.fill('#pass', QA_PASS);
  await page.click('#loginBtn');
  await page.waitForSelector('[data-screen="beranda"].active, main', { timeout: 15000 });
  await page.waitForTimeout(900); // gambar hero termuat sebelum screenshot (aturan owner)
  return { ctx, page };
}
async function go(page, route) {
  await page.evaluate(r => { location.hash = '#' + r; }, route);
  await page.waitForTimeout(650);
  return page.evaluate(() => {
    const s = document.querySelector('.screen.active');
    return s ? s.getAttribute('data-screen') : location.hash;
  });
}
const activeText = page => page.evaluate(() => {
  const s = document.querySelector('.screen.active') || document.querySelector('main');
  return s ? s.innerText : '';
});
const shot = async (page, name) => {
  fs.mkdirSync(path.join(HERE, 'shots'), { recursive: true });
  await page.screenshot({ path: path.join(HERE, 'shots', name + '.png'), fullPage: true });
};

const { page } = await login(QA_USER, 390, 844, 'light');
await shot(page, 'beranda-390-terang');

/* --- 2a. Beranda ≥90% struktur referensi: skor 20 butir terukur --- */
const beranda = await page.evaluate(() => {
  const s = document.querySelector('[data-screen="beranda"]') || document.body;
  const txt = s.innerText || '';
  const vis = el => !!el && el.getBoundingClientRect().height > 0;
  const hero = s.querySelector('.herocard,[class*="hero"],[data-hero]');
  const heroBg = hero ? getComputedStyle(hero).backgroundImage : '';
  const heroImg = hero && hero.querySelector('img');
  const metricCards = s.querySelectorAll('.kpi,[class*="metric"],[data-metric]').length;
  const panels = s.querySelectorAll('.card,section,[data-panel]').length;
  const attn = document.getElementById('attnLine') ||
    [...s.querySelectorAll('a,button')].find(e => /perlu perhatian/i.test(e.innerText || ''));
  const donut = s.querySelector('.ring,svg[class*="donut"],[class*="donut"]');
  const bigZero = [...s.querySelectorAll('*')].some(e => {
    const t = (e.innerText || '').trim();
    return /^Rp\s?0$/.test(t) && parseFloat(getComputedStyle(e).fontSize) >= 28;
  });
  const coloredIcons = [...s.querySelectorAll('svg')].filter(sv => {
    const f = sv.getAttribute('fill') || getComputedStyle(sv).fill;
    return f && f !== 'none' && f !== 'currentColor';
  }).length;
  const search = document.querySelector('input[type="search"],[placeholder*="Cari" i],[aria-label*="Cari" i]');
  const quick = document.querySelector('#quickBtn,#sideQuick,[aria-label*="Input cepat" i],[data-quick]');
  const order = [hero, s.querySelector('.kpi,[class*="metric"]'), attn]
    .map(e => e ? e.getBoundingClientRect().top + scrollY : -1);
  return {
    txt: txt.slice(0, 3000), hero: vis(hero),
    heroFoto: /url\(/.test(heroBg) || !!(heroImg && heroImg.naturalWidth > 0),
    heroGradasi: /gradient/.test(heroBg) || !!(hero && hero.querySelector('[class*="grad"],[class*="overlay"]')),
    metricCards, panels, attnH: attn ? attn.getBoundingClientRect().height : 0,
    attnAda: vis(attn), donut: !!donut, bigZero, coloredIcons,
    search: vis(search), quick: vis(quick),
    urutanHeroMetrik: order[0] >= 0 && order[1] > order[0],
    biayaRamping: !/Biaya sparepart/i.test(txt) ||
      (txt.match(/Biaya sparepart[\s\S]{0,220}/) || [''])[0].split('\n').filter(Boolean).length <= 5,
    tanpaDonat100: !donut || !/100\s*%/.test(txt),
    tanpaOrphan: !/disetujui Rp[\d.]+ · menunggu \d+ permintaan · Riwayat/.test(txt),
    fokusRole: /hari ini|kelengkapan|keadaan|plant|utility/i.test(txt),
    attnSatuBaris: !attn || attn.getBoundingClientRect().height <= 72,
    badgeBukanRaksasa: !/\b1\.?000\+?\b/.test((document.querySelector('#bellDot') || {}).innerText || ''),
    minFont: Math.min(...[...s.querySelectorAll('p,span,button,a,td,th,li')]
      .filter(e => (e.innerText || '').trim() && vis(e))
      .map(e => parseFloat(getComputedStyle(e).fontSize)).filter(n => n > 0), 99),
  };
});
const struktur = [
  ['hero konteks plant ada', beranda.hero], ['hero foto plant termuat', beranda.heroFoto],
  ['hero gradasi keterbacaan teks', beranda.heroGradasi],
  ['urutan hero → metrik', beranda.urutanHeroMetrik],
  ['grid metrik ≥3', beranda.metricCards >= 3], ['panel ≥2', beranda.panels >= 2],
  ['perhatian ringkas ada', beranda.attnAda], ['perhatian satu baris ≤72px', beranda.attnSatuBaris],
  ['badge bukan angka raksasa 1000', beranda.badgeBukanRaksasa],
  ['pencarian ada', beranda.search], ['aksi cepat (quick action) ada', beranda.quick],
  ['ikon terisi berwarna ≥3', beranda.coloredIcons >= 3],
  ['angka nol bukan pahlawan layar', !beranda.bigZero],
  ['tanpa donut 100%', beranda.tanpaDonat100], ['kartu biaya ramping ≤5 baris', beranda.biayaRamping],
  ['tanpa baris yatim sparepart', beranda.tanpaOrphan],
  ['fokus keadaan plant/role terbaca', beranda.fokusRole],
  ['font terbaca ≥11px', beranda.minFont >= 11],
  ['tanpa tombol generik Lihat Laporan dominan', !/^\s*Lihat Laporan\s*$/m.test(beranda.txt)],
  ['tanpa daftar perhatian 1000 item di Beranda',
    (beranda.txt.match(/Stok habis|Terlambat|Jatuh tempo/g) || []).length <= 6],
];
const skor = struktur.filter(([, ok]) => ok).length;
check('BERANDA-90', `struktur Beranda vs referensi ${skor}/20 = ${Math.round(skor / 20 * 100)}% (gate ≥90% = ≥18)`,
  skor >= 18, struktur.filter(([, ok]) => !ok).map(([n]) => 'kurang: ' + n).join('; ') || 'semua butir ada');
// Hitungan perhatian Beranda = notifikasi API user yang sama (satu sumber).
if (Number.isFinite(notifCounts[QA_USER])) {
  const m = beranda.txt.replace(/\./g, '').match(/(\d+)\s*(item\s*)?perlu perhatian/i);
  check('BERANDA-ATTN-SAMA', 'hitungan perhatian Beranda = notifikasi API (tidak duplikasi beda angka)',
    !!m && Number(m[1]) === notifCounts[QA_USER],
    'beranda=' + (m && m[1]) + ' api=' + notifCounts[QA_USER]);
}

/* --- 2b. Navigasi: Profil kiri + Lainnya, TANPA notifikasi di nav --- */
const nav = await page.evaluate(() => {
  const bar = document.querySelector('#bottomNav,.bottomnav,nav[aria-label*="Modul" i]');
  const items = bar ? [...bar.querySelectorAll('button,a')].map(b => ({
    label: (b.innerText || b.getAttribute('aria-label') || '').trim().split('\n').pop(),
    aria: b.getAttribute('aria-label') || '', current: b.getAttribute('aria-current'),
    active: b.classList.contains('active'), x: b.getBoundingClientRect().x,
  })) : [];
  const side = document.querySelector('#sideNav,.sidenav,.sidebar');
  const sideLabels = side ? [...side.querySelectorAll('button,a')].map(b => (b.innerText || '').trim()) : [];
  return { items, sideLabels };
});
const labels = nav.items.map(i => i.label);
check('NAV-PROFIL-KIRI', 'item nav pertama (paling kiri) = Profil',
  /profil/i.test(labels[0] || '') || /profil/i.test(nav.items[0]?.aria || ''), 'urutan=' + labels.join(' | '));
check('NAV-LAINNYA', 'nav memuat Lainnya', labels.some(l => /lainnya/i.test(l)), labels.join(' | '));
check('NAV-TANPA-NOTIF', 'tidak ada item Notifikasi/Peringatan/Perlu perhatian di nav bawah & sidebar',
  ![...labels, ...nav.sideLabels].some(l => /notifikasi|peringatan|perlu perhatian/i.test(l)),
  'bawah=' + labels.join('|') + ' samping=' + nav.sideLabels.join('|'));
check('NAV-ARIA-CURRENT', 'item aktif nav ber-aria-current="page"',
  nav.items.some(i => i.current === 'page'), JSON.stringify(nav.items.map(i => [i.label, i.current])));
// Sorotan mengikuti route (penanda 2.4): buka Stok, yang aktif bukan Monitoring.
await go(page, 'sparepart');
const navStok = await page.evaluate(() => [...document.querySelectorAll('#bottomNav button,#bottomNav a,.bottomnav button')]
  .filter(b => b.classList.contains('active') || b.getAttribute('aria-current') === 'page')
  .map(b => (b.innerText || '').trim()));
check('NAV-SOROT-STOK', 'di Stok sorotan nav = Stok/Lainnya, bukan Monitoring',
  navStok.length > 0 && !navStok.some(l => /monitoring/i.test(l)), 'aktif=' + navStok.join('|'));

/* --- 2c. Monitoring gabungan 3 seksi, hanya baca --- */
let monRoute = await go(page, 'monitoring');
if (!/monitoring/.test(monRoute)) monRoute = await go(page, 'monitoring-utility');
await shot(page, 'monitoring-390-terang');
const mon = await page.evaluate((sections) => {
  const s = document.querySelector('.screen.active') || document.body;
  const txt = s.innerText || '';
  const heads = [...s.querySelectorAll('h1,h2,h3,[data-section]')]
    .map(h => (h.innerText || h.getAttribute('data-section') || '').trim()).filter(Boolean);
  const found = sections.filter(n => heads.some(h => new RegExp(n, 'i').test(h)) ||
    new RegExp('(^|\\n)\\s*' + n + '\\b', 'i').test(txt));
  return { txt: txt.slice(0, 4000), heads, found,
    forms: s.querySelectorAll('form').length,
    inputBtns: [...s.querySelectorAll('[data-go],a,button')]
      .filter(b => /utility-input|sparepart-input|sparepart-penyesuaian|sparepart-pakai/.test(b.getAttribute('data-go') || '')).length,
    chipsTerlambat: (txt.match(/Terlambat/g) || []).length,
    dashKosong: (txt.match(/^\s*—\s*$/gm) || []).length,
    emptyJujur: /belum ada pembacaan|belum diisi|pembacaan terakhir/i.test(txt),
    segTabs: s.querySelectorAll('.seg button,[role="tab"]').length };
}, EXPECT_SECTIONS);
check('MON-3SEKSI', `Monitoring satu halaman memuat 3 seksi (${EXPECT_SECTIONS.join('/')})`,
  mon.found.length >= 3, 'ditemukan=' + mon.found.join(',') + ' headings=' + mon.heads.slice(0, 8).join('|'));
check('MON-BACA', 'Monitoring hanya baca: tanpa form & tombol input di dalam halaman',
  mon.forms === 0 && mon.inputBtns === 0, 'forms=' + mon.forms + ' inputBtns=' + mon.inputBtns);
check('MON-TANPA-TABTUMPUK', 'tanpa tab geser bertumpuk (≤1 lapis segmen, ideal 0)',
  mon.segTabs <= 3, 'segTabs=' + mon.segTabs);
check('MON-CHIP', 'chip Terlambat tidak berulang di tiap baris (status bersama diangkat sekali)',
  mon.chipsTerlambat <= 2, 'kemunculan Terlambat=' + mon.chipsTerlambat);
check('MON-KOSONG', 'keadaan kosong ditata + jujur (bukan "—" sebagai isi utama)',
  mon.dashKosong === 0 && mon.emptyJujur, 'dash=' + mon.dashKosong + ' emptyJujur=' + mon.emptyJujur);

/* --- 2d. Stok: tabel + kelas + buffer + nonaktif + import --- */
await go(page, 'sparepart');
await shot(page, 'stok-390-terang');
const stok = await page.evaluate(() => {
  const s = document.querySelector('.screen.active') || document.body;
  const txt = s.innerText || '';
  const table = s.querySelector('table');
  const heads = table ? [...table.querySelectorAll('th')].map(th => th.innerText.trim()) : [];
  const rows = table ? table.querySelectorAll('tbody tr').length : 0;
  const numCells = table ? [...table.querySelectorAll('td')].slice(0, 40) : [];
  return { txt: txt.slice(0, 3000), heads, rows, adaTabel: !!table,
    tabular: numCells.some(td => /tabular-nums/.test(getComputedStyle(td).fontVariantNumeric)),
    ringkasanSatuBaris: /\d[\d.]* material/.test(txt),
    kartuBerulang: (txt.match(/Stok habis/g) || []).length,
    cari: !!s.querySelector('input[type="search"],[placeholder*="Cari" i]'),
    filterNonaktif: /nonaktif/i.test(txt),
    importBtn: [...s.querySelectorAll('button,a')].some(b => /impor|import/i.test(b.innerText || '')),
    segTabs: s.querySelectorAll('.seg button,[role="tab"]').length };
});
check('STOK-TABEL', 'Stok berupa tabel (bukan kartu bertumpuk) dengan baris data',
  stok.adaTabel && stok.rows > 0, 'heads=' + stok.heads.join('|') + ' rows=' + stok.rows);
check('STOK-KELAS', 'kolom Kelas ada di tabel Stok', stok.heads.some(h => /kelas/i.test(h)), stok.heads.join('|'));
check('STOK-BUFFER', 'kolom Buffer/stok minimum ada di tabel Stok',
  stok.heads.some(h => /buffer|minimum|min\.?\s*stok/i.test(h)), stok.heads.join('|'));
check('STOK-NONAKTIF', 'status/filter Nonaktif tersedia di Stok', stok.filterNonaktif,
  'heads=' + stok.heads.join('|'));
check('STOK-TABULAR', 'angka tabel tabular-nums rata kanan', stok.tabular, '');
check('STOK-RINGKAS', 'ringkasan satu baris, chip Stok habis tidak berulang per baris',
  stok.ringkasanSatuBaris && stok.kartuBerulang <= 3, 'Stok habis x' + stok.kartuBerulang);
check('STOK-CARI', 'pencarian material ada; satu lapis kontrol (tanpa tab+filter bertumpuk)',
  stok.cari && stok.segTabs <= 4, 'cari=' + stok.cari + ' segTabs=' + stok.segTabs);
// Import: hak role — admin/administrator melihat, operator tidak (cek dua arah bila akun diberi).
if (ROLE_USERS.administrator || ROLE_USERS.admin) {
  const { ctx, page: ap } = await login(ROLE_USERS.administrator || ROLE_USERS.admin, 390, 844, 'light');
  await go(ap, 'sparepart');
  const admImport = await ap.evaluate(() => /impor|import/i.test(
    (document.querySelector('.screen.active') || document.body).innerText));
  check('STOK-IMPORT-ADMIN', 'Import material tersedia untuk Administrator dari Stok', admImport, '');
  await ctx.close();
} else check('STOK-IMPORT-ADMIN', 'Import admin belum diuji — isi QA_ROLE_USERS administrator:...', false, '', 'MANUAL');
check('STOK-IMPORT-ROLE', 'Import tidak ditawarkan ke role tanpa hak (user QA utama)',
  ROLE_USERS.operator && QA_USER === ROLE_USERS.operator ? !stok.importBtn : true,
  'importBtnTerlihat=' + stok.importBtn, ROLE_USERS.operator ? 'FAIL' : 'WARN');

/* --- 2e. Laporan + Input Utility (penanda 5–8) --- */
await go(page, 'laporan-utility');
await shot(page, 'laporan-390-terang');
const lap = await page.evaluate(() => {
  const s = document.querySelector('.screen.active') || document.body;
  const txt = s.innerText || '';
  const chartBtns = [...s.querySelectorAll('button,[tabindex="0"]')]
    .filter(b => /\d{1,2}\s*(jan|feb|mar|apr|mei|jun|jul|agu|sep|okt|nov|des)|tidak ada data|belum diisi/i
      .test(b.getAttribute('aria-label') || b.innerText || '')).length;
  return { txt: txt.slice(0, 2500), chartBtns,
    tabel: !!s.querySelector('table'),
    headerKapital: [...s.querySelectorAll('th')].some(th =>
      th.innerText.trim().length > 3 && th.innerText.trim() === th.innerText.trim().toUpperCase()),
    unduhExcel: /unduh excel/i.test(txt) || /unduh/i.test(document.body.innerText) };
});
check('LAP-TABEL', 'Laporan bertabel, header sentence case (bukan kapital berjarak)',
  lap.tabel && !lap.headerKapital, '');
check('LAP-GRAFIK', 'grafik bisa diketuk/difokus per hari (target berlabel tanggal/nilai)',
  lap.chartBtns >= 7, 'targetHari=' + lap.chartBtns);
check('LAP-UNDUH', 'aksi utama verb-first "Unduh Excel" tersedia', lap.unduhExcel, '', 'WARN');

await go(page, 'utility-input');
const inp = await page.evaluate(() => {
  const s = document.querySelector('.screen.active') || document.body;
  const txt = s.innerText || '';
  const save = [...s.querySelectorAll('button')].find(b => /simpan/i.test(b.innerText || ''));
  const fields = [...s.querySelectorAll('input')].filter(i => i.offsetParent);
  const last = fields[fields.length - 1];
  let tertutup = false;
  if (save && last) {
    last.scrollIntoView({ block: 'center' });
    const r = last.getBoundingClientRect();
    const el = document.elementFromPoint(r.left + r.width / 2, Math.min(r.top + 6, innerHeight - 2));
    tertutup = !!el && el !== last && !last.contains(el) && save.contains(el);
  }
  return { txt: txt.slice(0, 2500), tertutup,
    redaksi: /pembacaan terakhir/i.test(txt) && !/sudah tercatat/i.test(txt),
    statusJujur: !/^\s*Lengkap\s*$/m.test(txt) || fields.every(f => f.value !== ''),
    belumLengkap: /belum lengkap/i.test(txt) };
});
check('INP-REDAKSI', 'redaksi operator "Pembacaan terakhir … (terkunci)", bukan "Sudah tercatat"',
  inp.redaksi, inp.txt.split('\n').slice(0, 6).join('|'));
check('INP-STATUS', 'status Lengkap hanya bila field hari ini terisi (bukan chip hijau menyesatkan)',
  inp.statusJujur, 'belumLengkapTampil=' + inp.belumLengkap);
check('INP-SIMPAN', 'tombol Simpan tidak menutupi field terbawah', !inp.tertutup, '');

/* --- 2f. Overflow 320/390/540/1280 × terang/gelap + kontras + a11y --- */
const ROUTES = ['beranda', 'monitoring', 'sparepart', 'laporan-utility', 'utility-input'];
for (const theme of ['light', 'dark']) {
  for (const w of [320, 390, 540, 1280]) {
    const { ctx, page: p } = await login(QA_USER, w, w >= 1280 ? 900 : 844, theme);
    for (const r of ROUTES) {
      await go(p, r);
      const ovf = await p.evaluate(() => Math.max(
        document.documentElement.scrollWidth - document.documentElement.clientWidth,
        document.body.scrollWidth - document.body.clientWidth));
      check(`OVF-${w}-${theme}-${r}`, `tanpa overflow horizontal ${r} @${w}px ${theme}`, ovf <= 0, 'ovf=' + ovf + 'px');
    }
    if (w === 390 || w === 1280) { await go(p, 'beranda'); await shot(p, `beranda-${w}-${theme}`); }
    await ctx.close();
  }
}
// Kontras pasangan ter-render (better-accessibility 1.4.3/1.4.11) + target sentuh + nama aksesibel.
for (const theme of ['light', 'dark']) {
  const { ctx, page: p } = await login(QA_USER, 390, 844, theme);
  const a11y = await p.evaluate(() => {
    const lum = c => { const [r, g, b] = c.match(/[\d.]+/g).slice(0, 3).map(Number)
      .map(v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); });
      return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
    const bgOf = el => { let e = el; while (e) { const bg = getComputedStyle(e).backgroundColor;
      if (bg && !/rgba\(0, 0, 0, 0\)|transparent/.test(bg)) return bg; e = e.parentElement; }
      return 'rgb(255,255,255)'; };
    const ratio = el => { const cs = getComputedStyle(el);
      const L1 = lum(cs.color), L2 = lum(bgOf(el));
      return (Math.max(L1, L2) + 0.05) / (Math.min(L1, L2) + 0.05); };
    const texts = [...document.querySelectorAll('.screen.active p,.screen.active span,.screen.active td,.screen.active button,.screen.active a')]
      .filter(e => (e.innerText || '').trim() && e.getBoundingClientRect().height > 0).slice(0, 120);
    const gagal = texts.map(e => ({ t: e.innerText.trim().slice(0, 30), r: +ratio(e).toFixed(2),
        besar: parseFloat(getComputedStyle(e).fontSize) >= 24 ||
          (parseFloat(getComputedStyle(e).fontSize) >= 18.67 && +getComputedStyle(e).fontWeight >= 700) }))
      .filter(x => x.r < (x.besar ? 3 : 4.5));
    const iconBtns = [...document.querySelectorAll('button')].filter(b =>
      !(b.innerText || '').trim() && b.getBoundingClientRect().height > 0);
    const tanpaNama = iconBtns.filter(b => !(b.getAttribute('aria-label') || '').trim()).length;
    const kecil = [...document.querySelectorAll('#bottomNav button,.bottomnav button')]
      .filter(b => b.getBoundingClientRect().height < 24 || b.getBoundingClientRect().width < 24).length;
    return { gagal: gagal.slice(0, 6), tanpaNama, kecil,
      viewportMeta: (document.querySelector('meta[name="viewport"]') || {}).content || '' };
  });
  check('A11Y-KONTRAS-' + theme, `kontras teks Beranda ${theme} ≥4.5:1 (besar ≥3:1)`,
    a11y.gagal.length === 0, JSON.stringify(a11y.gagal));
  check('A11Y-NAMA-' + theme, `tombol ikon ber-aria-label (${theme})`, a11y.tanpaNama === 0,
    'tanpaNama=' + a11y.tanpaNama);
  check('A11Y-TARGET-' + theme, `target sentuh nav ≥24px WCAG 2.5.8 (${theme}; aim 44px dicek manual di shot)`,
    a11y.kecil === 0, 'terlaluKecil=' + a11y.kecil);
  check('A11Y-ZOOM-' + theme, 'viewport tidak melarang zoom (1.4.4/1.4.10)',
    !/maximum-scale=1|user-scalable=no/.test(a11y.viewportMeta), a11y.viewportMeta);
  await ctx.close();
}
// Fokus keyboard terlihat + reduced-motion dihormati.
{
  const { ctx, page: p } = await login(QA_USER, 1280, 900, 'light');
  await p.keyboard.press('Tab'); await p.keyboard.press('Tab'); await p.keyboard.press('Tab');
  const fokus = await p.evaluate(() => { const e = document.activeElement; if (!e) return 'none';
    const cs = getComputedStyle(e);
    return e.tagName + ' outline=' + cs.outlineStyle + '/' + cs.outlineWidth + ' shadow=' + cs.boxShadow.slice(0, 40); });
  check('A11Y-FOKUS', 'fokus keyboard terlihat (outline/shadow bukan none)', !/outline=none\/0px shadow=none/.test(fokus), fokus, 'WARN');
  await ctx.close();
  const ctx2 = await browser.newContext({ viewport: { width: 390, height: 844 }, reducedMotion: 'reduce' });
  const p2 = await ctx2.newPage();
  await p2.goto(BASE, { waitUntil: 'networkidle' });
  const dur = await p2.evaluate(() => Math.max(0, ...[...document.querySelectorAll('*')].slice(0, 200)
    .map(e => parseFloat(getComputedStyle(e).transitionDuration) || 0)));
  check('A11Y-MOTION', 'prefers-reduced-motion: transisi dimatikan/dipangkas', dur <= 0.01, 'maxDur=' + dur + 's', 'WARN');
  await ctx2.close();
}

check('LOG-CONSOLE', 'tanpa error console/pageerror selama probe', consoleErrors.length === 0,
  consoleErrors.slice(0, 4).join(' | '));
await browser.close();

const ringkas = { base: BASE, waktu: new Date().toISOString(), mutate: MUTATE,
  pass: results.filter(r => r.status === 'PASS').length,
  fail: results.filter(r => r.status === 'FAIL').length,
  warn: results.filter(r => r.status === 'WARN').length,
  manual: results.filter(r => r.status === 'MANUAL').length, results };
fs.writeFileSync(path.join(HERE, 'results.json'), JSON.stringify(ringkas, null, 2));
console.log(`\nRINGKASAN: PASS ${ringkas.pass} · FAIL ${ringkas.fail} · WARN ${ringkas.warn} · MANUAL ${ringkas.manual}`);
console.log('Bukti: ' + path.join(HERE, 'results.json') + ' + shots/');
process.exit(ringkas.fail ? 1 : 0);
