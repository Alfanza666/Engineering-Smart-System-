#!/usr/bin/env python3
"""Uji decode independen untuk qr_proto.go memakai zxing-cpp.

Menjalankan biner prototipe untuk payload di setiap batas kapasitas
byte mode EC level M versi 1-6, lalu membuktikan hasil decode persis
sama dengan payload. segno dipakai hanya sebagai pembanding encoder
kedua (matriks boleh beda bila pilihan mask berbeda; yang wajib sama
adalah hasil decode-nya).

Pakai: QR_PROTO_BIN=/tmp/qr_proto /tmp/qrvenv/bin/python qr_decode_test.py
"""
import os
import subprocess
import sys
import tempfile

import segno
import zxingcpp
from PIL import Image

BIN = os.environ.get("QR_PROTO_BIN", "/tmp/qr_proto")
URL60 = "https://ess.alfanza.my.id/verifikasi?id=EG001-20261214-00012"

# Kapasitas byte EC M: V1=14 V2=26 V3=42 V4=62 V5=84 V6=106.
# Uji nilai pas di batas dan satu byte di atasnya (naik versi).
CASES = [URL60]
for n in (1, 14, 15, 26, 27, 42, 43, 62, 63, 84, 85, 106):
    base = "https://ess.alfanza.my.id/v?id="
    payload = (base + "0123456789" * 12)[:n] if n >= len(base) else "A" * n
    CASES.append(payload)


def decode(path):
    results = zxingcpp.read_barcodes(Image.open(path))
    return [r.text for r in results]


def main():
    failures = 0
    with tempfile.TemporaryDirectory() as tmp:
        for payload in CASES:
            out = os.path.join(tmp, "qr.png")
            proc = subprocess.run([BIN, payload, out], capture_output=True, text=True)
            if proc.returncode != 0:
                print(f"FAIL len={len(payload)} encoder error: {proc.stderr.strip()}")
                failures += 1
                continue
            info = proc.stdout.strip()
            decoded = decode(out)
            ok = decoded == [payload]
            # Pembanding segno: encode lalu decode juga harus persis.
            seg = segno.make(payload, error="m", mode="byte", boost_error=False)
            seg_path = os.path.join(tmp, "segno.png")
            seg.save(seg_path, scale=12, border=4)
            seg_ok = decode(seg_path) == [payload]
            status = "OK  " if ok and seg_ok else "FAIL"
            if not (ok and seg_ok):
                failures += 1
            print(f"{status} len={len(payload):3d} {info.split('berkas=')[0].strip()} "
                  f"decode_persis={ok} segno_decode_persis={seg_ok} hasil={decoded!r}")

        # 107 byte harus ditolak (di atas kapasitas versi 6-M).
        proc = subprocess.run([BIN, "A" * 107, os.path.join(tmp, "x.png")],
                              capture_output=True, text=True)
        rejected = proc.returncode != 0
        print(f"{'OK  ' if rejected else 'FAIL'} len=107 ditolak={rejected} pesan={proc.stderr.strip()!r}")
        if not rejected:
            failures += 1

    print("SEMUA LULUS" if failures == 0 else f"{failures} KEGAGALAN")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
