# ESS v1.19.1 — Alasan buffer & klasifikasi opsional
Owner 14 Des 15:41 WITA: alasan ganti klasifikasi jangan diminta, ribet.
- Dialog Atur: label "Alasan (opsional)", placeholder "Boleh dikosongkan", validasi klien min 5 karakter dihapus.
- Backend buffer + movement-class: reason kosong/tidak dikirim diterima, >300 karakter ditolak 400.
- Audit tetap: actor, at, before, after (terbukti staging audit id 1344-1346).
- Probe staging: buffer tanpa alasan 200, klasifikasi tanpa alasan 200, alasan kosong 200, alasan 301 karakter 400, operator 403/403.
- Deploy berurutan sesudah v1.19.0 EG-001 live, backup ess-go.bak-v1191-pre + data, md5 data live tidak berubah, health eksternal v1.19.1, homepage 200 memuat "Alasan (opsional)".
- Panduan Tim Sparepart diperbarui v1.19.1 DOCX+PDF.
