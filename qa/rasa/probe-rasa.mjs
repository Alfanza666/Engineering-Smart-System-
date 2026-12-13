// Probe "rasa" Beranda ESS — kritik owner 13 Des 2026 10:20 WITA.
// Mengukur yang dikritik owner, bukan sekadar "tidak terpotong":
// hierarki sapaan vs angka, napas teks ke tepi kartu, konsistensi ikon
// (stroke EFEKTIF setelah diskala viewBox), kontradiksi ring vs badge
// anggaran, palet sebagai sistem, kontras, overflow, tinggi Beranda.
//
// Jalankan integrator terhadap staging lokal (JANGAN produksi):
//   ESS_BASE=http://127.0.0.1:3333 node qa/rasa/probe-rasa.mjs
// Env opsional: ESS_PASS (default pola probe lama, akun QA staging),
//   ESS_NIK_OPERATOR=900001 ESS_NIK_MANAGEMENT=900005
// Keluar 1 bila ada FAIL. Hasil: probe-rasa-results.json + screenshot di folder ini.
import { chromium } from '/home/hatch/workspace/alfanz-workforce-v1/node_modules/playwright-core/index.mjs';
import fs from 'fs';

const BASE = process.env.ESS_BASE || 'http://127.0.0.1:3333';
const PASS = process.env.ESS_PASS || 'UjiStruktur123!Baru9';
const OUT = new URL('.', import.meta.url).pathname;
const results = [], measures = {};
const check = (n, ok, d = '') => { results.push({ n, ok: !!ok, d: String(d).slice(0, 400) }); console.log(ok ? 'PASS' : 'FAIL', n, d); };

const browser = await chromium.launch();
async function login(nik, w = 390, h = 844, scheme = 'light') {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, colorScheme: scheme });
  const page = await ctx.newPage(); const errors = [];
  page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', e => errors.push(String(e))); page.on('dialog', d => d.accept());
  await page.goto(BASE + '/#beranda', { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => { localStorage.clear(); sessionStorage.setItem('ess-splash', '1'); });
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.fill('#username', nik); await page.fill('#pass', PASS); await page.click('#loginBtn');
  await page.waitForSelector('#kpiRow .kpi, [data-screen="beranda"] .kpi', { timeout: 10000 });
  await page.waitForTimeout(800);
  return { ctx, page, errors };
}

// Semua pengukuran geometri/warna di dalam halaman. Selektor utama mengikuti
// struktur v1.4.1; fallback teks supaya probe tetap jalan setelah redesign.
const MEASURE = () => {
  const beranda = document.querySelector('[data-screen="beranda"]');
  const vis = e => { if (!e) return false; const b = e.getBoundingClientRect(), s = getComputedStyle(e);
    return b.width > 0 && b.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
  const q = s => { const e = beranda.querySelector(s); return vis(e) ? e : null; };
  const qa = s => [...beranda.querySelectorAll(s)].filter(vis);
  const fs = e => e ? parseFloat(getComputedStyle(e).fontSize) : null;
  const rect = e => { const b = e.getBoundingClientRect();
    return { top: Math.round(b.top + scrollY), bottom: Math.round(b.bottom + scrollY),
             left: Math.round(b.left), right: Math.round(b.right),
             h: Math.round(b.height), w: Math.round(b.width) }; };
  // Rect teks SEBENARNYA (Range), bukan kotak elemen: inilah jarak napas ke tepi.
  const textRect = e => { const r = document.createRange(); r.selectNodeContents(e);
    const b = r.getBoundingClientRect(); return b.width ? b : e.getBoundingClientRect(); };

  const sapaan = q('.hero h1') || q('h1');
  const judul = qa('.costhead h2,.utilhead h2,.card h2');
  const angkaKpi = qa('.kpi-num'), angkaUtil = qa('.ubox-big'), angkaCost = qa('.cost-amt,.cost-amt2');
  const label = qa('.kpi-label,.ubox-name,.cost-col .cl');
  const sub = qa('.kpi-sub,.ubox-sub,.utrend,.cost-col .cs,.costhead .sub');
  const fonts = {
    sapaan: fs(sapaan),
    sapaanColor: sapaan ? getComputedStyle(sapaan).color : null,
    sapaanWeight: sapaan ? getComputedStyle(sapaan).fontWeight : null,
    judul: judul.length ? Math.max(...judul.map(fs)) : null,
    angkaKpi: angkaKpi.length ? Math.min(...angkaKpi.map(fs)) : null,
    angkaUtil: angkaUtil.length ? Math.min(...angkaUtil.map(fs)) : null,
    angkaCost: angkaCost.length ? Math.min(...angkaCost.map(fs)) : null,
    labelMin: label.length ? Math.min(...label.map(fs)) : null,
    subMin: sub.length ? Math.min(...sub.map(fs)) : null,
  };
  fonts.angkaUtama = Math.min(...[fonts.angkaKpi, fonts.angkaUtil, fonts.angkaCost].filter(x => x != null));
  const ink = getComputedStyle(document.documentElement).getPropertyValue('--ink').trim();
  const inkRgb = (() => { const hex = ink.match(/^#([0-9a-f]{6})$/i); if (!hex) return null;
    const n = parseInt(hex[1], 16); return `rgb(${n >> 16 & 255}, ${n >> 8 & 255}, ${n & 255})`; })();
  fonts.sapaanIsInk = !!sapaan && getComputedStyle(sapaan).color === inkRgb;

  // --- Napas teks di kartu utility + KPI: jarak minimum teks ke tepi kartu.
  const napas = [];
  for (const card of qa('#uboxList .ubox, #kpiRow .kpi')) {
    const cb = card.getBoundingClientRect();
    for (const t of card.querySelectorAll('.ubox-name,.ubox-big,.ubox-sub,.utrend,.kpi-label,.kpi-num,.kpi-sub')) {
      if (!vis(t) || !t.textContent.trim()) continue;
      const tb = textRect(t);
      napas.push({ teks: t.textContent.trim().slice(0, 28),
        kiri: +(tb.left - cb.left).toFixed(1), kanan: +(cb.right - tb.right).toFixed(1) });
    }
  }
  const napasMin = napas.length ? Math.min(...napas.map(x => Math.min(x.kiri, x.kanan))) : null;
  const napasSempit = napas.filter(x => Math.min(x.kiri, x.kanan) < 10)
    .map(x => `${x.teks} kiri=${x.kiri} kanan=${x.kanan}`);

  // --- Ikon fungsional: stroke EFEKTIF = stroke-width atribut x (lebar render / viewBox).
  // Atribut sama (1.6) di ukuran render 12..22px = ketebalan visual 0,8..1,5px.
  // Ring/sparkline/chart adalah data-viz, bukan ikon: dikecualikan eksplisit.
  const isDataViz = svg => svg.classList.contains('ring') || svg.closest('.spark-wrap,.chart,.costfoot');
  const icons = [];
  for (const svg of [...document.querySelectorAll('[data-screen="beranda"] svg, .topbar svg, #bottomNav svg')].filter(vis)) {
    if (isDataViz(svg)) continue;
    const b = svg.getBoundingClientRect();
    const vb = (svg.getAttribute('viewBox') || '0 0 24 24').split(/\s+/).map(Number);
    const attr = parseFloat(svg.getAttribute('stroke-width') || getComputedStyle(svg).strokeWidth) || null;
    const skala = vb[2] ? b.width / vb[2] : 1;
    icons.push({ w: +b.width.toFixed(1), h: +b.height.toFixed(1), attr,
      efektif: attr ? +(attr * skala).toFixed(2) : null,
      fill: svg.getAttribute('fill'), cap: svg.getAttribute('stroke-linecap'),
      join: svg.getAttribute('stroke-linejoin'),
      konteks: (svg.closest('[class]')?.className?.baseVal ?? svg.closest('[class]')?.className ?? '').toString().slice(0, 40) });
  }
  const eff = icons.map(i => i.efektif).filter(x => x != null);
  const iconSizes = [...new Set(icons.map(i => Math.round(i.w)))].sort((a, b) => a - b);

  // --- Ring vs badge anggaran: makna persen harus terbaca TANPA aria-label.
  const cost = q('.costcard');
  const costText = cost ? cost.innerText.replace(/\s+/g, ' ').trim() : '';
  const ring = cost ? cost.querySelector('.ring, svg[role="img"]') : null;
  const ringPct = ring ? (ring.textContent.match(/\d+(?:[.,]\d+)?\s*%/) || [null])[0] : null;
  const anggaranBelum = /anggaran belum diatur/i.test(costText);
  const captionJelas = /(disetujui|terpakai|terealisasi)[^.]{0,60}(permintaan|total)|dari total permintaan|bukan (persen|%|persentase) anggaran/i.test(costText);

  // --- Teks terpotong: scrollWidth + teks yang keluar dari kartu induknya.
  const clipped = [];
  for (const e of qa('.kpi-label,.kpi-sub,.kpi-num,.ubox-name,.ubox-big,.ubox-sub,.utrend,.cost-amt,.cost-amt2,.cost-col .cl,.cost-col .cs,.seg3 button,.hero h1,.costhead h2,.utilhead h2')) {
    if (e.scrollWidth > e.clientWidth + 1) clipped.push(`${e.textContent.trim().slice(0, 28)} ${e.scrollWidth}>${e.clientWidth}`);
  }

  // --- Palet sebagai sistem: keluarga hue + warna di luar token :root.
  const parseRGB = s => { const m = s.match(/rgba?\(([^)]+)\)/); if (!m) return null;
    const p = m[1].split(',').map(Number); return { r: p[0], g: p[1], b: p[2], a: p[3] ?? 1 }; };
  const hueFam = c => { const { r, g, b } = c, mx = Math.max(r, g, b), mn = Math.min(r, g, b);
    if (mx === 0 || (mx - mn) / mx < 0.18) return null; // netral
    let h = mx === r ? ((g - b) / (mx - mn)) % 6 : mx === g ? (b - r) / (mx - mn) + 2 : (r - g) / (mx - mn) + 4;
    h = ((h * 60) + 360) % 360; return Math.floor(h / 30) * 30; }; // ember 30 derajat
  const tokenVals = new Set();
  for (const sheet of document.styleSheets) { let rules; try { rules = sheet.cssRules; } catch { continue; }
    for (const rule of rules) { if (!rule.style) continue;
      for (const prop of rule.style) if (prop.startsWith('--')) {
        const v = rule.style.getPropertyValue(prop).trim();
        const hex = v.match(/^#([0-9a-f]{6})$/i);
        if (hex) { const n = parseInt(hex[1], 16); tokenVals.add(`${n >> 16 & 255},${n >> 8 & 255},${n & 255}`); }
        const rgb = parseRGB(v); if (rgb) tokenVals.add(`${rgb.r},${rgb.g},${rgb.b}`);
      } } }
  // Token tema aktif (dark menimpa light) ikut dihitung dari computed style.
  const rootCS = getComputedStyle(document.documentElement);
  for (const sheet of document.styleSheets) { let rules; try { rules = sheet.cssRules; } catch { continue; }
    for (const rule of rules) { if (!rule.style) continue;
      for (const prop of rule.style) if (prop.startsWith('--')) {
        const v = rootCS.getPropertyValue(prop).trim();
        const hex = v.match(/^#([0-9a-f]{6})$/i);
        if (hex) { const n = parseInt(hex[1], 16); tokenVals.add(`${n >> 16 & 255},${n >> 8 & 255},${n & 255}`); }
      } } }
  const hues = new Set(), chipBg = new Set(), iconInk = new Set(), nonToken = new Set();
  for (const e of qa('.kpi,.ubox,.costcard,.utilboxes,.hero,.seg3 button,.cost-badge,.op-pill')) {
    const s = getComputedStyle(e);
    for (const col of [s.color, s.backgroundColor]) { const c = parseRGB(col);
      if (!c || c.a === 0) continue; const f = hueFam(c); if (f != null) hues.add(f);
      if (!tokenVals.has(`${c.r},${c.g},${c.b}`)) nonToken.add(col); }
  }
  for (const chip of qa('.kpi-ic,.uicon')) { const s = getComputedStyle(chip);
    chipBg.add(s.backgroundColor); iconInk.add(s.color);
    const c = parseRGB(s.backgroundColor); if (c) { const f = hueFam(c); if (f != null) hues.add(f); }
    const ci = parseRGB(s.color); if (ci) { const f = hueFam(ci); if (f != null) hues.add(f); } }

  // --- Kontras WCAG teks vs latar efektif (naik ke ancestor).
  const lum = c => { const f = v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
    return 0.2126 * f(c.r) + 0.7152 * f(c.g) + 0.0722 * f(c.b); };
  const bgOf = e => { let n = e; while (n) { const c = parseRGB(getComputedStyle(n).backgroundColor);
      if (c && c.a > 0) return c; n = n.parentElement; } return { r: 255, g: 255, b: 255 }; };
  const kontrasBuruk = [];
  for (const e of qa('.hero h1,.hero-top .crumb,.kpi-label,.kpi-num,.kpi-sub,.costhead h2,.costhead .sub,.cost-badge,.cost-col .cl,.cost-amt,.cost-amt2,.cost-col .cs,.utilhead h2,.ubox-name,.ubox-big,.ubox-sub,.utrend,.seg3 button,.op-pill')) {
    if (!e.textContent.trim()) continue;
    const s = getComputedStyle(e), fg = parseRGB(s.color), bg = bgOf(e);
    if (!fg) continue;
    const ratio = (Math.max(lum(fg), lum(bg)) + 0.05) / (Math.min(lum(fg), lum(bg)) + 0.05);
    const besar = parseFloat(s.fontSize) >= 24 || (parseFloat(s.fontSize) >= 18.66 && +s.fontWeight >= 700);
    const min = besar ? 3 : 4.5;
    if (ratio < min) kontrasBuruk.push(`${e.textContent.trim().slice(0, 24)} ${ratio.toFixed(2)}<${min}`);
  }

  // --- Sistem spacing/radius/tipografi (proksi terukur "kaku clone mentah").
  const skala = [0, 4, 8, 12, 16, 24, 32];
  const offScale = [];
  for (const e of qa('.kpi,.ubox,.costcard,.utilboxes,.alertcard')) {
    const s = getComputedStyle(e);
    for (const p of ['paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft']) {
      const v = parseFloat(s[p]);
      if (!skala.some(x => Math.abs(x - v) <= 1)) offScale.push(`${e.className} ${p}=${v}`);
    }
  }
  const radii = [...new Set(qa('.kpi,.ubox,.costcard,.utilboxes,.kpi-ic,.seg3').map(e => getComputedStyle(e).borderTopLeftRadius))];
  const fontSizes = [...new Set(qa('.hero h1,.kpi-label,.kpi-num,.kpi-sub,.costhead h2,.cost-amt,.ubox-name,.ubox-big,.ubox-sub,.utrend')
    .map(e => parseFloat(getComputedStyle(e).fontSize)))].sort((a, b) => a - b);
  const families = [...new Set(qa('.hero h1,.kpi-num,.ubox-big,.cost-amt,.kpi-label')
    .map(e => getComputedStyle(e).fontFamily.split(',')[0].replace(/["']/g, '').trim()))];

  const nav = document.querySelector('#bottomNav');
  const lastCard = qa('.utilboxes,.alertcard,.costcard').sort((a, b) => rect(b).bottom - rect(a).bottom)[0];
  return {
    scrollH: document.documentElement.scrollHeight,
    overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    hero: sapaan ? rect(sapaan.closest('.hero') || sapaan) : null,
    fonts, inkToken: ink, napasMin, napasSempit, napas,
    icons, iconSizes,
    effMin: eff.length ? Math.min(...eff) : null, effMax: eff.length ? Math.max(...eff) : null,
    costText: costText.slice(0, 240), ringPct, anggaranBelum, captionJelas,
    clipped, hues: [...hues].sort((a, b) => a - b), chipBg: [...chipBg], iconInk: [...iconInk],
    nonToken: [...nonToken], kontrasBuruk, offScale, radii, fontSizes, families,
    navH: nav && vis(nav) ? Math.round(nav.getBoundingClientRect().height) : 0,
    lastBottom: lastCard ? rect(lastCard).bottom : null,
    uboxW: qa('#uboxList .ubox').map(e => Math.round(e.getBoundingClientRect().width)),
    cardPadX: qa('.costcard,.utilboxes').map(e => parseFloat(getComputedStyle(e).paddingLeft)),
  };
};

function assertRasa(name, m, { tinggiMaks = 1200 } = {}) {
  const f = m.fonts;
  // 1) Hierarki: sapaan tidak mendominasi angka (kritik owner), bukan sekadar dikecilkan.
  check(`${name} sapaan 15-18px`, f.sapaan >= 15 && f.sapaan <= 18, f.sapaan);
  check(`${name} sapaan <= angka utama`, f.sapaan <= f.angkaUtama, `sapaan=${f.sapaan} angka=${f.angkaUtama}`);
  check(`${name} sapaan tidak > judul+3 sambil berwarna aksen`,
    !(f.sapaan > f.judul + 3 && !f.sapaanIsInk),
    `sapaan=${f.sapaan} judul=${f.judul} warna=${f.sapaanColor} ink=${f.sapaanIsInk}`);
  check(`${name} judul blok 14-15px`, f.judul >= 14 && f.judul <= 15, f.judul);
  check(`${name} angka utama 17-21px`, f.angkaUtama >= 17 && f.angkaUtama <= 21,
    `kpi=${f.angkaKpi} util=${f.angkaUtil} cost=${f.angkaCost}`);
  check(`${name} rasio angka:label >=1,35`, f.angkaUtama / f.labelMin >= 1.35,
    `${f.angkaUtama}/${f.labelMin}=${(f.angkaUtama / f.labelMin).toFixed(2)}`);
  check(`${name} label/sub >=12px`, f.labelMin >= 12 && f.subMin >= 12, `label=${f.labelMin} sub=${f.subMin}`);
  check(`${name} blok sapaan <=64px`, m.hero && m.hero.h <= 64, m.hero && m.hero.h);
  // 2) Napas teks ke tepi kartu (W1.520 L960 mepet tepi).
  check(`${name} napas teks kartu >=10px dua sisi`, m.napasMin >= 10,
    `min=${m.napasMin} sempit=[${m.napasSempit.join('; ')}]`);
  check(`${name} padding horizontal kartu blok >=12px`, m.cardPadX.every(x => x >= 12), m.cardPadX.join(','));
  // 3) Ikon satu set: ukuran bertingkat terbatas + stroke efektif konsisten.
  check(`${name} ukuran ikon <=4 tingkat`, m.iconSizes.length <= 4, m.iconSizes.join(','));
  check(`${name} stroke efektif ikon 1,05-1,55px`, m.effMin >= 1.05 && m.effMax <= 1.55,
    `min=${m.effMin} maks=${m.effMax} n=${m.icons.length}`);
  check(`${name} rasio stroke efektif maks/min <=1,4`, m.effMax / m.effMin <= 1.4,
    `${m.effMax}/${m.effMin}=${(m.effMax / m.effMin).toFixed(2)}`);
  check(`${name} ikon stroke-only cap/join round`,
    m.icons.every(i => (i.fill === 'none' || i.fill == null) && i.cap === 'round'),
    JSON.stringify(m.icons.filter(i => i.fill !== 'none' && i.fill != null || i.cap !== 'round').slice(0, 4)));
  // 4) Ring vs anggaran: tidak boleh kontradiksi / persen tanpa label terlihat.
  check(`${name} ring persen berlabel terlihat atau tidak tampil saat anggaran belum diatur`,
    !m.ringPct || m.captionJelas || !m.anggaranBelum,
    `ring=${m.ringPct} belumDiatur=${m.anggaranBelum} captionJelas=${m.captionJelas} teks="${m.costText}"`);
  // 5) Palet sistematis.
  check(`${name} keluarga hue Beranda <=6`, m.hues.length <= 6, m.hues.join(','));
  check(`${name} latar chip ikon <=6 warna`, m.chipBg.length <= 6, m.chipBg.join(' | '));
  check(`${name} tinta ikon chip <=6 warna`, m.iconInk.length <= 6, m.iconInk.join(' | '));
  check(`${name} warna teks/latar dari token :root`, m.nonToken.length === 0, m.nonToken.join(' | '));
  // 6) Sistem, bukan tempelan: skala spacing, radius, ukuran font, famili.
  check(`${name} padding kartu di skala 4/8/12/16/24`, m.offScale.length === 0, m.offScale.join('; '));
  check(`${name} radius <=3 nilai`, m.radii.length <= 3, m.radii.join(','));
  check(`${name} ukuran font Beranda <=6 tingkat`, m.fontSizes.length <= 6, m.fontSizes.join(','));
  check(`${name} famili font <=2`, m.families.length <= 2, m.families.join(' | '));
  // 7) Dasar yang tidak boleh regresi.
  check(`${name} tidak ada teks terpotong`, m.clipped.length === 0, m.clipped.join('; '));
  check(`${name} overflowX 0`, m.overflowX === 0, m.overflowX);
  check(`${name} kontras teks WCAG AA`, m.kontrasBuruk.length === 0, m.kontrasBuruk.join('; '));
  check(`${name} tinggi Beranda <=${tinggiMaks} (boleh scroll, jangan dipadatkan)`,
    m.scrollH <= tinggiMaks, m.scrollH);
  check(`${name} konten terakhir tidak tertutup bottom nav`,
    m.lastBottom == null || m.scrollH - m.lastBottom >= m.navH,
    `scrollH=${m.scrollH} lastBottom=${m.lastBottom} navH=${m.navH}`);
}

for (const [nik, name] of [[process.env.ESS_NIK_OPERATOR || '900001', 'operator'],
                           [process.env.ESS_NIK_MANAGEMENT || '900005', 'management']]) {
  const { ctx, page, errors } = await login(nik);
  const m = await page.evaluate(MEASURE); measures[name + '-390'] = m;
  assertRasa(name + ' 390', m);
  check(name + ' console error 0', errors.length === 0, errors.join(';'));
  await page.screenshot({ path: OUT + 'rasa-beranda-' + name + '-390.png' });
  await page.screenshot({ path: OUT + 'rasa-beranda-' + name + '-390-full.png', fullPage: true });
  await ctx.close();
}
// 360px terang + gelap: lebar tersempit yang masih dipakai + kontras tema gelap.
for (const scheme of ['light', 'dark']) {
  const { ctx, page, errors } = await login(process.env.ESS_NIK_OPERATOR || '900001', 360, 800, scheme);
  if (scheme === 'dark') { await page.evaluate(() => { document.documentElement.dataset.theme = 'dark'; }); await page.waitForTimeout(400); }
  const m = await page.evaluate(MEASURE); measures['operator-360-' + scheme] = m;
  assertRasa(`operator 360 ${scheme}`, m, { tinggiMaks: 1300 });
  check(`operator 360 ${scheme} console error 0`, errors.length === 0, errors.join(';'));
  await page.screenshot({ path: OUT + `rasa-beranda-operator-360-${scheme}.png` });
  await ctx.close();
}
await browser.close();
fs.writeFileSync(OUT + 'probe-rasa-results.json', JSON.stringify({ results, measures }, null, 2));
const fail = results.filter(x => !x.ok);
console.log('TOTAL', results.length - fail.length + '/' + results.length, 'PASS');
if (fail.length) console.log('GAGAL:\n' + fail.map(x => '- ' + x.n + ' :: ' + x.d).join('\n'));
process.exit(fail.length ? 1 : 0);
