#!/usr/bin/env python3
"""Impor ORS 11-13 Des 2026 (dibaca Luna 14 Des 03:46-03:52 WITA).
Idempoten: meter+tanggal / POC tanggal / kalibrasi periode+kode yang
sudah ada dilewati; nilai berbeda = konflik, batal tanpa menulis.
Pola existing: PDAM/WBP/LWBP flow meter value=angka meter, usage=selisih
(WBP/LWBP biaya usage x1000 x tarif); LPG/Solar usage_only.
POC 12 Des = 0 di ORS tidak diimpor: ESS menolak POC <= 0.
Good Issue Des tidak diimpor ulang (15 entri sama).
Kalibrasi Des 4 alat sudah ada, dilewati.
Inkonsistensi dicatat: LWBP disebut turun 2.312,02 (10 Des) ke 2.311,91
(11 Des), tetapi usage 11 Des 2,64 dan meter ESS 10 Des 2.309,27 cocok
persis (2.309,27+2,64=2.311,91); angka 2.312,02 tidak dipakai/dikoreksi.
"""
import json, sys, datetime
path = sys.argv[1]
apply = '--apply' in sys.argv
d = json.load(open(path))
def r2(x): return round(x + 1e-9, 2)
# (date, meter_id, name, unit, value, usage_expected, kind, tariff, multiply)
rows = [
 ('2026-12-11',1,'PDAM Produksi','M3',20917.49,11.85,'flow',20000,1),
 ('2026-12-11',2,'LPG Usage','Kg',229.38,229.38,'lpg',19279,1),
 ('2026-12-11',3,'Solar Usage','Liter',0,0,'solar',15500,1),
 ('2026-12-11',4,'Listrik WBP','Kwh',466.82,0.52,'flow',1553.67,1000),
 ('2026-12-11',5,'Listrik LWBP','Kwh',2311.91,2.64,'flow',1035.78,1000),
 ('2026-12-12',1,'PDAM Produksi','M3',20922.96,5.47,'flow',20000,1),
 ('2026-12-12',2,'LPG Usage','Kg',207.38,207.38,'lpg',19279,1),
 # Solar 12 Des kosong di ORS: tidak ada baris.
 ('2026-12-12',4,'Listrik WBP','Kwh',467.31,0.49,'flow',1553.67,1000),
 ('2026-12-12',5,'Listrik LWBP','Kwh',2314.41,2.50,'flow',1035.78,1000),
 ('2026-12-13',3,'Solar Usage','Liter',22.05,22.05,'solar',15500,1),
]
added, skipped, conflicts = [], [], []
readings = d['readings']
for date, mid, name, unit, value, usage_exp, kind, tariff, mult in rows:
    exist = [r for r in readings if r['meter_id']==mid and r['date']==date]
    if exist:
        if abs(exist[0]['value']-value) < 1e-9:
            skipped.append(f"{date} meter{mid} sudah ada sama")
        else:
            conflicts.append(f"{date} meter{mid} ESS={exist[0]['value']} ORS={value}")
        continue
    if kind == 'flow':
        prev_rows = [r for r in readings if r['meter_id']==mid and r['date']<date]
        prev = max(prev_rows, key=lambda r:r['date'])['value'] if prev_rows else 0
        usage = r2(value-prev)
        if abs(usage-usage_exp) > 0.005:
            conflicts.append(f"{date} meter{mid} usage hitung {usage} != ORS {usage_exp} (prev {prev})")
            continue
    else:
        prev, usage = 0, value
    rec = {'id': d['next_id'], 'meter_id': mid, 'name': name, 'unit': unit,
           'date': date, 'previous': prev, 'value': value, 'usage': usage,
           'cost_status': 'ok', 'cost': r2(usage*mult*tariff),
           'status': 'OK', 'created_by': 'administrator'}
    if kind == 'lpg':
        rec.update({'usage_kg': value, 'legacy_kg': True, 'usage_only': True, 'origin': 'ORS_IMPORT'})
        # urutan field mengikuti pola lama tidak penting untuk JSON
    if kind == 'solar':
        rec.update({'usage_only': True, 'origin': 'ORS_IMPORT'})
    d['next_id'] += 1
    readings.append(rec)
    added.append(f"{date} {name} value={value} usage={usage} cost={rec['cost']}")
# POC 11 Des
poc_exist = [p for p in d['pocs'] if p['date']=='2026-12-11']
if poc_exist:
    if poc_exist[0]['pcs'] == 71342:
        skipped.append('POC 2026-12-11 71342 sudah ada sama')
    else:
        conflicts.append(f"POC 2026-12-11 ESS={poc_exist[0]['pcs']} ORS=71342")
else:
    d['pocs'].append({'id': d['next_id'], 'date': '2026-12-11', 'pcs': 71342,
                      'weight': None, 'ton': None, 'created_by': 'administrator'})
    d['next_id'] += 1
    added.append('POC 2026-12-11 71342')
skipped.append('POC 2026-12-12 = 0 di ORS, tidak diimpor (ESS menolak POC <= 0)')
skipped.append('Solar 2026-12-12 kosong di ORS, tidak diimpor')
skipped.append('Good Issue Des 15 entri sama, tidak diimpor ulang')
# Kalibrasi Des 2026
cal = [('AUP-14049','Timer OHP WB'),('AUP-14046','Timer Mixer 2'),
       ('AUP-14047','Timer Mixer 3'),('AUP-14045','Timer Mixer 1')]
sched = d.setdefault('calibration_schedule', [])
for code, name in cal:
    exist = [c for c in sched if c.get('period')=='2026-12' and c.get('code')==code]
    if exist:
        skipped.append(f"Kalibrasi 2026-12 {code} {exist[0].get('name')} sudah ada")
    else:
        sched.append({'id': d['next_id'], 'period': '2026-12', 'code': code,
                      'name': name, 'location': 'Produksi',
                      'status': 'This Month', 'origin': 'ORS_IMPORT'})
        d['next_id'] += 1
        added.append(f'Kalibrasi 2026-12 {code} {name}')
print('DITAMBAH', len(added)); [print(' +', a) for a in added]
print('DILEWATI', len(skipped)); [print(' =', a) for a in skipped]
print('KONFLIK', len(conflicts)); [print(' !', a) for a in conflicts]
if conflicts:
    print('BATAL: konflik, tidak menulis'); sys.exit(2)
if added and apply:
    now = datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=8))).strftime('%Y-%m-%dT%H:%M:%S+08:00')
    d.setdefault('audit', []).append({
        'id': d['next_id'], 'at': now, 'actor': 'administrator',
        'action': 'import_utility', 'entity': 'import:utility',
        'reason': 'Impor ORS 11-13 Des 2026 dibaca Luna 14 Des 03:46-03:52 WITA; '
                  'POC 12 Des 0 dan Solar 12 Des kosong tidak diimpor; Good Issue tidak diulang; '
                  'inkonsistensi LWBP 2.312,02 dicatat, meter/usage ORS dipakai apa adanya',
        'after': {'ditambah': added, 'dilewati': skipped}})
    d['next_id'] += 1
    json.dump(d, open(path, 'w'))
    print('TERTULIS', path)
elif added:
    print('DRY-RUN, pakai --apply untuk menulis')
else:
    print('IDEMPOTEN: tidak ada yang ditambah')
