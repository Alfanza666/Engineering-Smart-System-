// Seed staging lokal ESS Astra — HANYA localhost, data QA (bukan live).
// Server fresh: ESS_DATA=/tmp/ess-astra-staging/data.json
//   ESS_ADMIN_CREDENTIAL_FILE=/tmp/ess-astra-staging/cred.txt PORT=3333 ./ess-astra
// Lalu: node qa/astra/seed-staging.mjs
const BASE = 'http://127.0.0.1:3333';
const PASS = 'UjiStruktur123!Baru9', INIT = 'UjiStruktur123!';
async function api(token, method, p, body, raw) {
  const r = await fetch(BASE + p, { method,
    headers: { ...(token ? { Authorization: 'Bearer ' + token } : {}), ...(raw ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : (raw ? body : JSON.stringify(body)) });
  const text = await r.text(); let json = null; try { json = JSON.parse(text); } catch {}
  return { status: r.status, json, text };
}
const login = async (u, pw) => { const r = await api(null, 'POST', '/api/login', { username: u, password: pw });
  if (r.status !== 200) throw new Error('login ' + u + ' ' + r.status + ' ' + r.text); return r.json; };
const todayWITA = () => new Date(Date.now() + 8 * 3600e3).toISOString().slice(0, 10);
const shift = (d, n) => { const t = new Date(d + 'T00:00:00Z'); t.setUTCDate(t.getUTCDate() + n); return t.toISOString().slice(0, 10); };
const td = todayWITA();

const admin = await login('administrator', PASS);
const ROLES = [
  ['900001', 'Alif QA', 'operator'], ['900002', 'QA SPV', 'spv'],
  ['900003', 'QA Shift Leader', 'shiftleader'], ['900004', 'QA Admin Sparepart', 'sparepart'],
  ['900005', 'QA Management', 'management'], ['900006', 'QA Administrator', 'admin']];
const tok = {};
for (const [nik, name, role] of ROLES) {
  let r = await api(admin.token, 'POST', '/api/users', { username: nik, name, role, password: INIT });
  if (r.status === 409) r = await api(admin.token, 'POST', `/api/users/${nik}/reset-password`, { password: INIT });
  if (r.status >= 300) throw new Error('buat user ' + nik + ' ' + r.status + ' ' + r.text);
  let sess = await login(nik, INIT);
  if (sess.must_change_password) {
    const c = await api(sess.token, 'POST', '/api/change-password', { old_password: INIT, new_password: PASS });
    if (c.status >= 300) throw new Error('ganti pw ' + nik + ' ' + c.status + ' ' + c.text);
    sess = await login(nik, PASS);
  }
  tok[role] = sess.token; console.log('user', nik, role, sess.role);
}
// Material QA: 4 material, 1 stok kosong
let mats = (await api(admin.token, 'GET', '/api/materials')).json || [];
if (mats.length < 4) {
  const csv = 'code;name;unit;stock;last_price\n' +
    'QA-BRG-001;Bearing QA 6204;Pcs;20;150000\n' +
    'QA-BRG-002;Baut QA M8;Pcs;100;5000\n' +
    'QA-BRG-003;Oli QA Hidrolik;Liter;50;45000\n' +
    'QA-BRG-004;Filter QA Udara;Pcs;0;75000\n';
  const r = await api(admin.token, 'POST', '/api/import/materials', csv, true);
  console.log('import material', r.status, r.text.slice(0, 120));
  mats = (await api(admin.token, 'GET', '/api/materials')).json || [];
}
console.log('material', mats.map(m => m.code + ':' + m.stock).join(' '));
const byCode = c => mats.find(m => m.code === c);

// Utility: baseline H-2, kemarin, hari ini (listrik/air kumulatif, gas/solar pemakaian)
const readings = [
  // [meter, offsetHari, nilai]
  [4, -2, 100], [5, -2, 200], [1, -2, 1000],
  [4, -1, 101.56], [5, -1, 200.98], [1, -1, 1188], [2, -1, 191], [3, -1, 1280],
  [4, 0, 103.08], [5, 0, 201.94], [1, 0, 1374], [2, 0, 200], [3, 0, 1240],
];
for (const [mid, off, val] of readings) {
  const r = await api(tok.operator, 'POST', '/api/utility', { meter_id: mid, date: shift(td, off), value: val });
  console.log('utility meter', mid, shift(td, off), r.status, r.status >= 300 ? r.text.slice(0, 140) : '');
}
// POC hari ini + kemarin
for (const [off, pcs] of [[-1, 47250], [0, 48250]]) {
  const r = await api(tok.operator, 'POST', '/api/poc', { date: shift(td, off), pcs, weight: 0.045 });
  console.log('poc', shift(td, off), r.status, r.status >= 300 ? r.text.slice(0, 140) : '');
}
// Good Issue disetujui (sparkline) + 1 menunggu
const issues = [
  ['QA-BRG-002', 20, -5, true], ['QA-BRG-003', 4, -3, true],
  ['QA-BRG-001', 2, -1, true], ['QA-BRG-002', 10, 0, true],
  ['QA-BRG-001', 1, 0, false],
];
for (const [code, qty, off, approve] of issues) {
  const m = byCode(code);
  const r = await api(tok.operator, 'POST', '/api/sparepart/issue',
    { material_id: m.id, qty, reason: 'QA Astra pemakaian', job_ref: 'QA', note: '', date: shift(td, off) });
  console.log('issue', code, qty, shift(td, off), r.status, r.status >= 300 ? r.text.slice(0, 160) : 'id=' + (r.json && r.json.id));
  if (approve && r.json && r.json.id) {
    const a = await api(tok.sparepart, 'POST', `/api/sparepart/issue/${r.json.id}/approve`, {});
    console.log('  approve', a.status, a.status >= 300 ? a.text.slice(0, 140) : '');
  }
}
console.log('SEED SELESAI', td);
