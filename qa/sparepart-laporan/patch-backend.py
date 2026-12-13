import re, sys
p = 'main.go'
s = open(p).read()
orig = s

# 1) ratioPer1000: Solar tidak menggugurkan hari rasio (Observasi ORS 5.2)
old_ratio = re.search(r'// ratioPer1000:.*?\n\}\n', s, re.S).group(0)
new_ratio = '''// ratioPer1000: biaya/1.000 pcs dari hari irisan POC + meter aliran
// (PDAM/WBP/LWBP) + LPG. Solar yang jarang terisi TIDAK menggugurkan hari
// rasio (keputusan Observasi ORS §5.2, dicatat di changelog v1.11.0);
// hari Solar kosong dalam basis dihitung terpisah agar total berlabel
// batas bawah, bukan diam-diam dianggap lengkap.
func ratioPer1000(from, to string) (cost float64, pcs, days int, first, last string) {
	cost, pcs, days, first, last, _ = ratioPer1000Basis(from, to)
	return
}
func ratioPer1000Basis(from, to string) (cost float64, pcs, days int, first, last string, solarMissing int) {
	byDate := map[string]map[int]bool{}
	costByDate := map[string]float64{}
	for _, rd := range store.Readings {
		if rd.Date >= from && rd.Date <= to {
			if byDate[rd.Date] == nil {
				byDate[rd.Date] = map[int]bool{}
			}
			byDate[rd.Date][rd.MeterID] = true
			costByDate[rd.Date] += costVal(rd)
		}
	}
	for _, pc := range store.POCs {
		if pc.Date < from || pc.Date > to || pc.PCS <= 0 {
			continue
		}
		m := byDate[pc.Date]
		if !(m[1] && m[2] && m[4] && m[5]) {
			continue
		}
		cost += costByDate[pc.Date]
		pcs += pc.PCS
		days++
		if !m[3] {
			solarMissing++
		}
		if first == "" || pc.Date < first {
			first = pc.Date
		}
		if pc.Date > last {
			last = pc.Date
		}
	}
	return round(cost), pcs, days, first, last, solarMissing
}

var bulanPanjangID = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func monthLabelID(month string) string {
	if len(month) != 7 {
		return month
	}
	m, err := strconv.Atoi(month[5:7])
	if err != nil || m < 1 || m > 12 {
		return month
	}
	return bulanPanjangID[m-1] + " " + month[:4]
}
func pct1ID(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Abs(v), 'f', 1, 64), ".", ",", 1) + "%"
}
func deltaKataID(d *float64) string {
	if d == nil {
		return ""
	}
	if *d > 0.049 {
		return "naik " + pct1ID(*d)
	}
	if *d < -0.049 {
		return "turun " + pct1ID(*d)
	}
	return "tetap (0,0%)"
}
func rpSingkatID(v float64) string {
	a := math.Abs(v)
	if a >= 1e6 {
		return "Rp" + strings.Replace(strconv.FormatFloat(a/1e6, 'f', 2, 64), ".", ",", 1) + " jt"
	}
	if a >= 1e3 {
		return "Rp" + fmtNum(math.Round(a/1e3)) + " rb"
	}
	return fmtRp(a)
}
'''
s = s.replace(old_ratio, new_ratio, 1)

# 2) Label basis rasio di overview + buildReport lama diganti di bawah;
#    overview: teks "5 meter + POC" -> basis baru.
s = s.replace('ratioLabel := fmt.Sprintf("%d hari lengkap (5 meter + POC)", rDays)',
              'ratioLabel := fmt.Sprintf("%d hari lengkap (meter aliran + LPG + POC; Solar tidak menggugurkan)", rDays)')

open(p, 'w').write(s)
print('ratio patch ok, delta bytes', len(s) - len(orig))
