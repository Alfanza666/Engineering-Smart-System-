#!/usr/bin/env python3
import json, os
from docx import Document
from docx.shared import Inches, Pt, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT
from docx.oxml.ns import qn

BASE = os.path.dirname(os.path.abspath(__file__))
SEBELUM = os.path.join(BASE, 'shots-sebelum')
SESUDAH = os.path.join(BASE, 'shots-sesudah')
OUT = os.path.expanduser('~/workspace/your_files/dokumentasi-ess-v1.10.0/Dokumentasi-ESS-v1.11.0.docx')

doc = Document()
for section in doc.sections:
    section.top_margin = Inches(0.6); section.bottom_margin = Inches(0.6)
    section.left_margin = Inches(0.7); section.right_margin = Inches(0.7)
style = doc.styles['Normal']; style.font.name = 'Calibri'; style.font.size = Pt(10.5)
for i, (size, color) in enumerate([(20,'00268C'),(15,'00268C'),(12,'14213D')], start=1):
    hs = doc.styles[f'Heading {i}']; hs.font.name = 'Calibri'
    hs.font.size = Pt(size); hs.font.color.rgb = RGBColor.from_string(color)

def p(text, bold=False, italic=False, size=10.5):
    par = doc.add_paragraph()
    run = par.add_run(text); run.bold = bold; run.italic = italic; run.font.size = Pt(size)
    return par

def bullets(items):
    for it in items:
        doc.add_paragraph(it, style='List Bullet')

def table(headers, rows, widths=None):
    t = doc.add_table(rows=1, cols=len(headers)); t.style = 'Light Grid Accent 1'
    t.alignment = WD_TABLE_ALIGNMENT.CENTER
    for i, h in enumerate(headers):
        cell = t.rows[0].cells[i]; cell.text = ''
        run = cell.paragraphs[0].add_run(h); run.bold = True; run.font.size = Pt(9.5)
    for row in rows:
        cells = t.add_row().cells
        for i, v in enumerate(row):
            cells[i].text = ''
            run = cells[i].paragraphs[0].add_run(str(v)); run.font.size = Pt(9.5)
    if widths:
        for row in t.rows:
            for i, w in enumerate(widths):
                row.cells[i].width = Inches(w)
    doc.add_paragraph()
    return t

def pair(before, after, caption, width=2.35):
    t = doc.add_table(rows=2, cols=2); t.alignment = WD_TABLE_ALIGNMENT.CENTER
    for i, label in enumerate(['Sebelum (v1.10.0)', 'Sesudah (v1.11.0)']):
        cell = t.rows[0].cells[i]; cell.text = ''
        run = cell.paragraphs[0].add_run(label); run.bold = True; run.font.size = Pt(9.5)
        cell.paragraphs[0].alignment = WD_ALIGN_PARAGRAPH.CENTER
    for i, path in enumerate([before, after]):
        cell = t.rows[1].cells[i]; cell.text = ''
        par = cell.paragraphs[0]; par.alignment = WD_ALIGN_PARAGRAPH.CENTER
        if os.path.exists(path):
            par.add_run().add_picture(path, width=Inches(width))
        else:
            par.add_run('(screenshot tidak ada: ' + os.path.basename(path) + ')')
    cap = doc.add_paragraph(); cap.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = cap.add_run(caption); run.italic = True; run.font.size = Pt(9)
    run.font.color.rgb = RGBColor.from_string('52657C')

# Sampul
title = doc.add_heading('Dokumentasi ESS v1.11.0', level=1)
p('Kartu Biaya Sparepart ramping + Laporan gaya ORS — semua role, mobile dan desktop', bold=True, size=12)
p('Engineering Smart System (ESS) · PT Nippon Indosari Corpindo Tbk, Plant Banjarmasin · 13 Desember 2026')
p('Live: https://ess.alfanza.my.id · Versi UI dan /api/health: v1.11.0. '
  'Dokumen ini memuat penjelasan pembelajaran ORS, keputusan rumus, tabel temuan AI slop '
  'beserta perbaikannya, dan bukti screenshot sebelum/sesudah per role serta desktop.')

doc.add_heading('1. Ringkasan perubahan', level=2)
bullets([
    'Kartu Biaya Sparepart di Beranda dirampingkan: tinggi 219,7px pada lebar 390px, tren bar harian bulan berjalan yang jumlahnya sama persis dengan angka utama, ring berlabel basis, tanpa legenda bertele-tele, tanpa persen 100% palsu.',
    'Laporan berubah nyata: satu pemilih bulan mengikat narasi bacaan Dept Head, hero biaya per 1.000 pcs, total utility tercatat, POC basis irisan, strip kelengkapan, komposisi per meter, tren sebulan, sparepart + anggaran, rincian, dan ekspor. Tab silo modul, 8 tile setara, Ringkasan 7 hari, dan jendela 14 hari dihapus.',
    'Semua akun/role merasakan perubahan yang sama: Operator, Shift Leader, SPV, Admin Sparepart, Management, dan Administrator — di mobile 390px maupun desktop. Hak data tidak diperluas; data Laporan sudah bisa diakses semua role sebelumnya, yang berubah adalah komposisinya.',
    'Hero Beranda per role dari data nyata menggantikan kalimat generik "Ini keadaan plant Banjarmasin hari ini."',
    'Audit AI slop semua halaman dilakukan dan temuannya ditutup (tabel bab 5). Logika lain dikunci, data tidak dikarang, CM/PM/WO tetap HOLD.',
])

doc.add_heading('2. Apa yang dipelajari dari reporting ORS', level=2)
p('ORS mencatat per modul dan tidak menjawab pertanyaan manajerial. Pelajaran yang diambil ESS bukan bentuk tabelnya, melainkan lima kekosongan yang harus diisi ESS:')
table(['Kekosongan di ORS', 'Pelajaran untuk Laporan ESS'], [
    ['5 tabel meter terpisah, tanpa total gabungan', 'Total adalah angka pembuka; komposisi per meter tampil sesudah total, urut biaya terbesar.'],
    ['POC tidak pernah disilangkan dengan biaya', 'Biaya per 1.000 pcs adalah angka utama Dept Head; total rupiah tanpa penyebut produksi tidak berdiri sendiri.'],
    ['Tidak ada perbandingan periode', 'Setiap angka utama berpasangan dengan delta basis setara (tanggal 1–N vs 1–N), berlabel basisnya.'],
    ['Good Issue berupa baris mentah, tanpa total/peringkat/anggaran', 'Sparepart disajikan sebagai total + peringkat 5 terbesar + pangsa + posisi terhadap anggaran. Satu baris bisa 52% total (WORMGEAR VF49, Des 2026).'],
    ['Data bolong tidak ditandai (Solar jarang terisi, Ton kosong, harga Rp1)', 'Kelengkapan adalah bagian dari angka: hari kosong = "belum diisi", bukan 0; total membawa penyebut hari tercatatnya.'],
], widths=[2.6, 4.4])
p('Aturan data ORS yang dipertahankan: LPG diinput kg langsung tanpa kolom faktor m³→kg; '
  'WBP/LWBP tampil kWh sesudah Multiply ×1.000; tarif prospektif per tanggal reading; '
  'Mmbtu dihitung kg × 0,043506105; angka format Indonesia (desimal koma, ribuan titik).')

doc.add_heading('3. Keputusan rumus: Solar tidak menggugurkan hari rasio', level=2)
p('Keputusan mengikuti Observasi ORS: hari lengkap untuk biaya per 1.000 pcs adalah hari dengan '
  'POC + meter aliran (PDAM, WBP, LWBP) + LPG terisi. Solar yang jarang terisi (Des 2026 baru '
  '1 dari 10 hari) tidak menggugurkan hari rasio; hari Solar kosong dalam basis dihitung dan '
  'disebut di layar sebagai batas bawah. Basis bulan berjalan adalah tanggal 1 sampai hari '
  'lengkap terakhir tercatat dibandingkan tanggal yang sama bulan lalu; bulan lampau dibandingkan '
  'bulan penuh vs bulan penuh. Keputusan ini dicatat juga di changelog v1.11.0.')
table(['Periode', 'Total utility tercatat', 'POC basis irisan', 'Biaya/1.000 pcs', 'Delta vs basis setara'], [
    ['Desember 2026, tanggal 1–10', 'Rp88.408.909', '879.402 pcs', 'Rp100.533', 'Total +14,0% · POC +6,0% · per pcs +7,5%; penggerak Gas LPG +Rp9,65 jt'],
    ['November 2026, bulan penuh', 'Rp263.061.521', '2.558.944 pcs', 'Rp102.801', 'Belum ada pembanding Oktober 2026 (dinyatakan terang-terangan)'],
], widths=[1.7, 1.5, 1.2, 1.1, 1.5])
p('Komposisi November 2026: Gas LPG 47,9% (6.536,25 kg = 284,37 Mmbtu), Listrik LWBP 27,6%, '
  'Solar 14,0% (tercatat 13 dari 30 hari), Listrik WBP 8,0%, Air PDAM 2,4%. '
  'Sparepart Desember 2026: Rp9.595.424, terbesar WORMGEAR VF49 Rp4.983.333 (52% dari total); '
  'anggaran bulanan belum diatur ditampilkan sebagai kalimat, bukan persen tanpa basis.')

doc.add_heading('4. Kartu Biaya Sparepart dan Laporan baru', level=2)
p('Kartu (semua role di Beranda): angka utama pengeluaran disetujui bulan berjalan, satu baris '
  'konteks basisnya, tren bar harian 1 sampai hari ini yang jumlahnya sama persis dengan angka '
  'utama, ring dengan label basis satu kata (terpakai/disetujui) atau kosong "— anggaran" bila '
  'anggaran belum diatur dan antrean kosong, angka kedua sisa/kelebihan anggaran atau antrean, '
  'dan tautan Lihat detail. Bar hari ini berwarna emas dengan label langsung "hari ini"; '
  'tidak ada legenda. Catatan jujur: ring dibuat 48px (spec menulis 56px) karena anggaran '
  'tinggi spec tidak muat bersama target wajib kartu ≤220px dan target sentuh tautan 44px; '
  'target tinggi yang dinyatakan owner diprioritaskan.')
p('Laporan (semua role): pemilih bulan + label basis yang selalu terlihat, narasi bacaan '
  '(simpulan + penggerak terbesar, termasuk catatan anomali LPG 1–2 November), hero biaya per '
  '1.000 pcs + total tercatat + POC irisan, strip kelengkapan, komposisi per meter urut biaya '
  'dengan pangsa dan delta, tren sebulan (hari kosong bertanda —, ketuk hari untuk rincian '
  'meter + POC + rasio hari itu), sparepart + anggaran + peringkat + nilai stok berlabel '
  'cakupan, rincian Harian/POC/Sparepart yang ikut bulan tampil, dan unduh CSV/Excel/PDF/Cetak '
  'yang isinya cermin layar bulan yang sedang ditampilkan. Hari kosong menjadi sel kosong di '
  'CSV/Excel dan "belum diisi" di PDF; nama berkas laporan-bulanan-YYYY-MM.')

doc.add_heading('5. Tabel temuan AI slop → perbaikan → bukti', level=2)
table(['#', 'Temuan (sebelum)', 'Perbaikan (sesudah)', 'Bukti'], [
    ['S1', 'Hero generik "Ini keadaan plant Banjarmasin hari ini." untuk semua role', 'Kalimat per role dari data nyata (meter belum diisi, antrean persetujuan, biaya/1.000 pcs)', 'Bab 6 per role; probe HERO-01, ROLE-*'],
    ['S2', 'Kartu: ring 100% palsu, caption 3 baris, tren 7 hari Rp993.158 bersaing angka utama, legenda bertele-tele, pill turun baris', 'Kartu ramping 219,7px: bar bulan berjalan = angka utama, ring berlabel basis/kosong jujur, tanpa legenda, pill kanan atas', 'Bab 6 kartu per role; probe KARTU-01..05'],
    ['S3', 'Laporan meniru silo ORS: tab per modul, 8 tile setara, jendela 7/14 hari campur, tanpa pemilih bulan, ekspor terpisah', 'Satu periode mengikat semua blok; narasi + hero + strip kelengkapan; ekspor = bulan tampil', 'Bab 6–7 laporan; probe LAP-01..10, EXP-01/02'],
    ['S4', 'Sub duplikat persis di POC, Pengguna, Catatan perubahan, Pengaturan', 'Sub duplikat dihapus/diganti info tugas', 'Bab 8 halaman POC/Pengguna/Pengaturan/Audit'],
    ['S5', 'Meta-copy UI Monitoring: "dalam satu pandangan", "Diagram dulu, detail di tab Utility."', 'Diganti info data/tugas yang bisa ditindaklanjuti', 'Bab 8 halaman Monitoring'],
    ['S6', 'Label chart bertabrakan (nilai maks menimpa label rata-rata), sumbu 7 hari rapat, emas di hari terakhir rentang lampau', 'Label rata-rata ke ujung kanan + mask label nilai; font sumbu 10px; emas hanya hari ini sungguhan', 'Bab 8 halaman Monitoring'],
    ['S7', 'CSS mati kartu lama + label tren dirender lalu disembunyikan display:none', 'Dihapus dari markup dan CSS', 'grep costfoot/spark-label = 0 di main.go'],
], widths=[0.35, 2.3, 2.5, 1.85])

doc.add_heading('6. Bukti per role — mobile 390px terang', level=2)
p('Staging memakai salinan data live 13 Desember 2026 dengan 6 akun QA per role; '
  'data live tidak disentuh selama pengujian. Setiap role: kartu Biaya Sparepart di Beranda, '
  'lalu layar pertama Laporan.')
roles = [('operator','Operator'),('shift-leader','Shift Leader'),('spv','SPV'),
         ('admin-sparepart','Admin Sparepart'),('management','Management'),('administrator','Administrator')]
for slug, label in roles:
    doc.add_heading(f'6.{roles.index((slug,label))+1} {label}', level=3)
    pair(os.path.join(SEBELUM, f'kartu-{slug}-390-terang.png'),
         os.path.join(SESUDAH, f'kartu-{slug}-390-terang.png'),
         f'Kartu Biaya Sparepart {label}, 390px terang.', width=2.5)
    pair(os.path.join(SEBELUM, f'laporan-{slug}-390-terang.png'),
         os.path.join(SESUDAH, f'laporan-{slug}-390-terang.png'),
         f'Laporan {label}, layar pertama 390px terang.', width=2.35)

doc.add_heading('7. Bukti desktop dan mode gelap', level=2)
pair(os.path.join(SEBELUM,'beranda-management-desktop-terang.png'),
     os.path.join(SESUDAH,'beranda-management-desktop-terang.png'),
     'Beranda Management desktop 1280px terang.', width=3.3)
pair(os.path.join(SEBELUM,'laporan-management-desktop-terang.png'),
     os.path.join(SESUDAH,'laporan-management-desktop-terang.png'),
     'Laporan Management desktop 1280px terang.', width=3.3)
pair(os.path.join(SEBELUM,'beranda-operator-desktop-terang.png'),
     os.path.join(SESUDAH,'beranda-operator-desktop-terang.png'),
     'Beranda Operator desktop 1280px terang.', width=3.3)
pair(os.path.join(SEBELUM,'laporan-operator-desktop-terang.png'),
     os.path.join(SESUDAH,'laporan-operator-desktop-terang.png'),
     'Laporan Operator desktop 1280px terang.', width=3.3)
pair(os.path.join(SEBELUM,'kartu-management-390-gelap.png'),
     os.path.join(SESUDAH,'kartu-management-390-gelap.png'),
     'Kartu Biaya Sparepart Management, 390px gelap.', width=2.5)
pair(os.path.join(SEBELUM,'laporan-management-390-gelap.png'),
     os.path.join(SESUDAH,'laporan-management-390-gelap.png'),
     'Laporan Management, 390px gelap.', width=2.35)
pair(os.path.join(SEBELUM,'laporan-management-desktop-gelap.png'),
     os.path.join(SESUDAH,'laporan-management-desktop-gelap.png'),
     'Laporan Management desktop 1280px gelap.', width=3.3)

doc.add_heading('8. Bukti audit halaman (390px terang)', level=2)
for slug, label in [('monitoring','Monitoring'),('poc','POC'),('pengguna','Pengguna'),
                    ('pengaturan','Pengaturan'),('audit','Catatan perubahan'),('sparepart','Stok Sparepart')]:
    pair(os.path.join(SEBELUM, f'halaman-{slug}-390-terang.png'),
         os.path.join(SESUDAH, f'halaman-{slug}-390-terang.png'),
         f'Halaman {label} sebelum/sesudah (full page, dipotong tampilan dokumen).', width=2.0)

doc.add_heading('9. Hasil probe staging', level=2)
results_path = os.path.join(BASE, 'results.json')
if os.path.exists(results_path):
    results = json.load(open(results_path))
    passed = sum(1 for r in results if r['status'] == 'PASS')
    p(f'Probe independen Playwright di staging: {passed}/{len(results)} PASS. '
      'Rincian lengkap di qa/sparepart-laporan/results.json pada repo.')
    table(['ID', 'Pemeriksaan', 'Hasil', 'Detail'],
          [[r['id'], r['name'], r['status'], r['detail']] for r in results],
          widths=[1.15, 2.5, 0.7, 2.65])
else:
    p('results.json belum tersedia saat dokumen dibuat.')

doc.add_heading('10. Cara memakai', level=2)
bullets([
    'Beranda: kartu Biaya Sparepart menunjukkan pengeluaran disetujui bulan berjalan; bar harian di bawahnya adalah rincian hariannya (ketuk/hover bar untuk nilai per hari).',
    'Laporan: pilih bulan di atas; semua angka, tren, rincian, dan unduhan mengikuti bulan itu. Label basis di bawah pemilih menjelaskan pembandingnya.',
    'Baca narasi dulu untuk simpulan, lalu strip kelengkapan untuk tahu seberapa lengkap datanya sebelum mengambil keputusan.',
    'Unduh CSV/Excel/PDF mengunduh bulan yang sedang ditampilkan; laporan harian ada di rincian Harian.',
])

os.makedirs(os.path.dirname(OUT), exist_ok=True)
doc.save(OUT)
print('DOCX written:', OUT, os.path.getsize(OUT))
