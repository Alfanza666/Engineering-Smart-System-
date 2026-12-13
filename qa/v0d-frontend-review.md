# ESS Beranda v0d — Frontend Review

File kerja: `qa/v0d-htmlPage.html` (salinan `v0c-htmlPage.html`, 1078 → 934 baris).
`main.go` TIDAK disentuh — integrasi oleh koordinator.
Role dibaca: `agency-agents/engineering/engineering-frontend-developer.md`.
Referensi visual: `~/workspace/user/files/208280_0_m9nh.webp` (v0: latar pastel
mint-abu sangat muda, kartu putih membulat besar, shadow lembut berlapis,
bottom nav putih dengan tombol tengah menonjol).

## 1. Section KPI modul berikutnya dihapus sepenuhnya

- Markup `<section class="card kpis">` + skeleton `#tiles` dihapus dari Beranda.
- JS render 4 tile PM/CM/WO Aktif/WO Selesai di `renderBeranda()` dihapus;
  `'tiles'` dicabut dari daftar stagger `.done`.
- CSS `.kpis/.tiles/.tile/.tile-ic` (mobile + desktop ≥1024px + selector
  stagger `.tiles .tile…`) dihapus; komentar terkait dihapus, termasuk blok
  komentar pemetaan v0c di ekor file yang menyebut section itu (diganti
  catatan v0d singkat di ekor file).
- Urutan Beranda sekarang: sapaan (`v0d-htmlPage.html:315`) → Utility
  4 kotak (`:321`) → Biaya Sparepart (`:326`) → Status hari ini (`:331`) →
  grafik (`:337`) → antrean (`:343`) → Aksi cepat (`:348`).
- Dipertahankan: `.uboxes` grid 4 kolom `gap:6px` (`:99`), label
  LWBP/WBP/Air PDAM/Gas LPG (`:628`), tren merah dua arah vs kemarin
  (`.utrend.up,.utrend.down{color:var(--primary)}` `:109`).

## 2. Claymorphism

Token di `:root` (`v0d-htmlPage.html:26-30`):

- `--r:24px` (kartu), `--r-sm:18px` (kotak kecil/tombol).
- `--clay`: shadow luar lembut dua arah (gelap kanan-bawah + terang
  kiri-atas) + `inset` highlight putih di atas + `inset` shadow lembut
  di bawah.
- `--clay-sm`: versi kecil untuk `.ubox`, `.btn.secondary`, `.quick button`,
  `.topbar`, `.msg`, `.alert`, `.state`, `.datechip`, nav aktif desktop.
- `--clay-in`: cekung untuk `input/select` (`:40`), `.progress`, `.skel`,
  `.bottomnav button.active`.
- `--clay-red`: clay merah untuk `.btn` utama (`:86`), `.mark`,
  tombol tengah bottom nav (`:201`), badge dot.
- Permukaan: `--bg:#E8EEF0` (pastel, lebih berwarna dari kartu
  `--card:#FDFEFE`) agar clay terbaca; `--field:#F4F8F8` untuk isian form.

Penerapan (bukti baris):

| Elemen | Radius | Shadow | Baris |
|---|---|---|---|
| `.card` | 24px (`--r`) | `--clay` | :73 |
| `.ubox` | 18px (`--r-sm`) | `--clay-sm` | :100 |
| `.btn` / `.btn.secondary` | 18px | `--clay-red` / `--clay-sm` | :86, :89 |
| `.mcard` | 20px | `--clay` (+ ring saat terpilih) | :154-155 |
| `input,select` | 16px | `--clay-in` (cekung) | :40 |
| `.pill` | 999px | inset highlight+shade | :126 |
| `.login-card` | 28px | `--clay` | :53 |
| `.topbar` | 20px, sticky `top:10px` | `--clay-sm` | :60 |
| `.bottomnav` | 24px, melayang `left/right:12px` | `--clay` | :197 |
| tombol tengah nav | 18px, 52px, `margin-top:-22px` | `--clay-red` | :201 |
| `.quick button` | 18px | `--clay-sm` | :193 |

Merah `#E30613` tetap hanya aksen (`--primary`, tidak berubah): tombol
utama, tombol tengah, tren, ikon, status aktif. Gap antar-section dinaikkan
8px → 14px (`.grid`) supaya shadow clay tidak bertumpuk; gap 4 kotak
Utility tetap 6px sesuai perintah.

Dipertahankan: motion halus (screenIn/rise/stagger/count-up/skeleton),
press state `:active{transform:scale(.98)}` (`:227`),
`prefers-reduced-motion` (`:45`), Bahasa Indonesia, seluruh fungsi/API JS.

## Pemetaan skill → aturan → keputusan → bukti

### agency-agents Frontend Developer
- Aturan: mobile-first + aksesibilitas (ARIA, target sentuh, kontras) dan
  micro-interaction halus tanpa mengorbankan performa.
  Keputusan: target sentuh dinaikkan seperlunya (`.btn` 46px, input 46px,
  `.quick button` 48px, tombol tengah 52px); `aria-label` section Utility
  dan urutan DOM dipertahankan; shadow murni CSS token, tanpa aset/JS baru.
  Bukti: `:40`, `:86`, `:193`, `:201`, `:321`.

### bahasa-indonesia (SKILL.md)
- Aturan: prosa/copy Indonesia lugas dan alami; istilah teknis seperlunya;
  gaya tidak mengubah fakta/kode di luar target tugas.
  Keputusan: tidak ada copy baru yang mengarang fitur; label lama
  ("Utility hari ini", "Biaya Sparepart", "vs kemarin") dipertahankan persis;
  komentar kode ditulis Indonesia lugas.
  Bukti: `:321-348` (judul section), komentar kepala file `:10-17`;
  grep kata terlarang = 0 (lihat Verifikasi).

### no-slop-ui v0.8.0 (SKILL.md)
- Aturan: skill adalah lapisan mutu visual dan TIDAK boleh menimpa
  kebutuhan produk/desain yang diperintahkan owner (Activation Boundary).
  Keputusan: perintah claymorphism owner MENANG atas aturan default skill
  "kartu radius 8–12px, shadow maks 0 2px 8px, tanpa radius 20px+,
  tanpa shadow dramatis, tanpa pill di mana-mana" — penyimpangan tercatat
  terbuka di sini, bukan diam-diam.
  Bukti: token clay `:26-30`; radius 24/18px `:73`,`:100`.
- Aturan yang tetap dipatuhi: tanpa glassmorphism/blur, tanpa gradient
  dekoratif, tanpa transform saat hover, tanpa font stack terlarang,
  warna dari token yang ada, satu font sans sistem.
  Keputusan: latar pastel solid (bukan gradient), topbar/bottomnav solid
  (bukan kaca blur), hover hanya warna/border, `"Segoe UI"` dicabut dari
  font stack, pill hanya untuk status (bukan tombol).
  Bukti: `--bg` solid `:19`; hover `:229-232`; font stack `:35`;
  `.pill` status `:126` vs `.btn` radius 18px `:86`.

## Verifikasi (dijalankan, bukan klaim)

- Ekstrak 1 blok `<script>` → `node --check` **OK**.
- `grep -ci "perawatan\|segera hadir\|tanpa shift\|trial"` = **0**.
- Backtick di file = **0** (aman untuk raw string Go).
- Sisa `.kpis/.tiles/.tile-ic/'tiles'` = **0**.
- Diff JS v0c→v0d hanya: penghapusan render KPI, `'tiles'` dari stagger,
  dan penyederhanaan komentar — tidak ada perubahan fungsi/API lain.
- BELUM diverifikasi di sini: screenshot mobile 390px + uji fungsi nyata
  (tugas QA/koordinator setelah integrasi ke `main.go`).
