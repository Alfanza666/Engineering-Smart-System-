#!/usr/bin/env python3
"""Import form kertas utility Des 2026 (foto owner 16 Des 04:46 WITA) ke data ESS.
Idempotent. Pakai: import-form-kertas.py <data.json>
Kompresor EG-030 SKIP (owner 04:48). Angka ambigu TIDAK diinput:
KWH/KVAR 13-14 Des, semua End 15 Des (kosong di kertas)."""
import json, sys, copy
path = sys.argv[1]
d = json.load(open(path))
NOW = "2026-12-16T04:55:00+08:00"
def nid():
    i = d["next_id"]; d["next_id"] += 1; return i
def audit(action, entity, reason, after):
    d.setdefault("audit", []).append({"id": nid(), "at": NOW, "actor": "administrator",
        "action": action, "entity": entity, "reason": reason, "after": after})
# buang data probe QA staging (bukan data kertas)
d["readings"] = [r for r in d["readings"] if not str(r.get("created_by","")).startswith("qa")]
d["utility_points"] = [p for p in d.get("utility_points", []) if not str(p.get("created_by","")).startswith("qa")]

OP = lambda day: "Ghiyats?" if day <= 5 else ("Danu" if day <= 11 else "Adit")
# Gas: (line,start,end,pressure) end None = kosong 15 Des
GAS = [("B",51348.26,51369.12,4.9),("B",51369.12,51388.31,2.6),("A",51388.31,51412.44,4.3),
("A",51412.44,51436.30,3),("B",51436.30,51459.67,4.4),("B",51459.67,51479.68,2.8),
("A",51479.68,51508.48,5.2),("A",51508.48,51529.55,3.1),("A",51529.55,51555.09,0.5),
("B",51555.09,51574.02,3.8),("B",51574.02,51596.95,1),("A",51596.95,51617.68,3.5),
("A",51617.68,51639.37,1.9),("B",51639.37,51668.36,1.0),("B",51668.36,None,1.6)]
PDAM_END = [20819.06,20828.97,20842.15,20851.43,20857.44,20866.04,20873.52,20885.33,20895.58,20905.64,20917.49,20922.96,20933.13,20942.89]
LWBP_END = [2285.73,2288.12,2290.55,2293.17,2295.60,2298.42,2301.23,2303.96,2306.68,2309.27,2311.91,2314.41,2317.03,2319.81]
WBP_END = [462.00,462.49,462.98,463.09,463.57,464.10,464.66,465.25,465.79,466.30,466.82,467.31,467.81,468.33]
CUCI = [(1058,1059),(1059,1061),(1061,1064),(1064,1064),(1064,1065),(1065,1066),(1066,1067),(1067,1068),(1068,1069),(1069,1071),(1071,1071),(1071,1072),(1072,1073),(1073,1074)]
KWH = [(2744.78,2747.73),(2747.73,2750.61),(2750.61,2753.53),(2753.53,2756.27),(2756.27,2759.25),(2759.25,2762.53),(2762.53,2765.89),(2765.89,2769.21),(2769.21,2772.47),(2772.47,2775.57),(2775.57,2778.79),(2778.79,2781.73)]
KVAR = [(645.78,646.39),(646.39,646.99),(646.99,647.60),(647.60,648.19),(648.19,648.86),(648.86,649.48),(649.48,650.10),(650.10,650.72),(650.72,651.37),(651.37,652.00),(652.00,652.63),(652.63,653.24)]
WWTP = [(3472,3472),(3472,3472),(3472,3472),(3472,3477),(3477,3483),(3483,3484),(3484,3490),(3490,3494),(3494,3498),(3498,3502),(3502,3507),(3507,3511),(3511,3513),(3513,3518)]
META = {1:("PDAM Produksi","M3",20000,1),2:("LPG Usage","M3",19279,1),4:("Listrik WBP","Kwh",1553.67,1000),5:("Listrik LWBP","Kwh",1035.78,1000)}
def find(mid,date):
    return next((r for r in d["readings"] if r["meter_id"]==mid and r["date"]==date), None)
def upsert_reading(mid, day, end):
    date = f"2026-12-{day:02d}"; name,unit,tariff,mult = META[mid]
    prev = find(mid, f"2026-12-{day-1:02d}")
    start = prev["value"] if prev else None
    r = find(mid, date)
    if r is None:
        r = {"id": nid(), "meter_id": mid, "name": name, "unit": unit, "date": date,
             "cost_status":"ok","status":"OK","created_by":"administrator","origin":"FORM_KERTAS"}
        d["readings"].append(r); created=True
    else: created=False
    if mid == 2:
        line, gstart, gend, pres = GAS[day-1]
        r.update(gas_line=line, gas_tabung=10, gas_pressure_bar=pres,
                 gas_kondisi_a=(["ok"]*10 if line=="A" else (["x"]+["-"]*9 if day==8 else ["-"]*10)),
                 gas_kondisi_b=(["ok"]*10 if line=="B" else ["-"]*10),
                 gas_paraf_op=OP(day))
        if created:
            delta = round(gend-gstart,4); kg = round(delta*1.8315*5.462,4)
            r.update(previous=gstart, value=gend, meter_awal=gstart, meter_akhir=gend,
                     delta_m3=delta, faktor1=1.8315, faktor2=5.462, usage=kg, usage_kg=kg,
                     usage_mmbtu=round(kg*0.043506105,4), cost=round(kg*tariff,2))
    else:
        if start is not None: r["previous"] = start
        r["value"] = end
        if start is not None:
            usage = round((end-start)*mult,4); r["usage"]=usage; r["cost"]=round(usage*tariff,2)
    return r, created
log=[]
for day in range(1,15):
    for mid,ends in [(1,PDAM_END),(5,LWBP_END),(4,WBP_END)]:
        r,c = upsert_reading(mid,day,ends[day-1])
        if c: log.append(f"reading baru {r['date']} meter{mid}={ends[day-1]}")
    r,c = upsert_reading(2,day,GAS[day-1][2])
    if c: log.append(f"reading baru {r['date']} gas={GAS[day-1][2]} kg={r['usage']}")
# koreksi LWBP 5 Des ikut kertas (2295,60; ESS lama 2295,68) sudah via upsert di atas
def upsert_point(point, day, awal, akhir, extra=None):
    date=f"2026-12-{day:02d}"
    p = next((x for x in d["utility_points"] if x["point"]==point and x["date"]==date), None)
    if p: return p,False
    used = round(akhir-awal,4)
    p = {"id":nid(),"date":date,"point":point,"meter_awal":awal,"meter_akhir":akhir,"used":used,
         "operator":OP(day),"created_by":"administrator","created_at":NOW}
    if point=="cuci-krat": p["cost"]=round(used*20000,2)
    if extra: p.update(extra)
    d["utility_points"].append(p); return p,True
for day in range(1,15):
    for point,rows,extra in [("cuci-krat",CUCI,None),("wwtp",WWTP,{"visual":2})]:
        a,b = rows[day-1]
        e = dict(extra) if extra else None
        if point=="wwtp": e["flowrate_m3_day"]=round(b-a,4)
        p,c = upsert_point(point,day,a,b,e)
        if c: log.append(f"point baru {p['date']} {point} {a}->{b}")
for day in range(1,13):  # KWH/KVAR 13-14 ambigu, skip
    for point,rows in [("kwh",KWH),("kvar",KVAR)]:
        a,b=rows[day-1]; p,c=upsert_point(point,day,a,b)
        if c: log.append(f"point baru {p['date']} {point} {a}->{b}")
d["readings"].sort(key=lambda r:(r["date"],r["meter_id"]))
d["utility_points"].sort(key=lambda p:(p["date"],p["point"]))
audit("import_form_kertas","utility:2026-12","Form kertas Des 2026 foto owner 16 Des; kompresor skip; ambigu tidak diinput",{"baru":log})
json.dump(d, open(path,"w"), ensure_ascii=False)
print("\n".join(log)); print(f"TOTAL baru {len(log)}; readings={len(d['readings'])} points={len(d['utility_points'])}")
