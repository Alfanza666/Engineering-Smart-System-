# ESS Beranda v0d — review desain claymorphism

Status: token siap tempel untuk integrator. File ini tidak mengubah HTML live.
Acuan visual: `~/workspace/user/files/208280_0_m9nh.webp` (v0) — latar putih
kehijauan sangat muda, kartu putih membulat besar, bayangan difus lembut,
chip ikon pastel (teal/merah muda/biru/hijau), nav bawah putih dengan tombol
tengah menonjol. Warna teal v0 **tidak** ditiru; merah Sari Roti `#E30613`
tetap hanya aksen (tombol utama, tombol tengah nav, ikon aktif, panah tren).

Keputusan lingkup owner yang mengikat implementasi:

1. Section **Perawatan & Work Order dihapus sepenuhnya** dari Beranda
   (sekarang `v0c-htmlPage.html:333`, `.card.kpis` + `.tiles`). Beranda mulai
   langsung dari Utility; jangan ganti dengan placeholder/kartu kosong.
2. Claymorphism seperti v0: permukaan pastel, radius besar, bayangan luar
   berlapis + highlight inset atas + bayangan inset bawah.
3. Empat kotak Utility sejajar rapat, `gap:6px`, tidak pecah/overflow di 390px.

## 1. Token + CSS siap tempel

Tempel blok `:root` menggantikan token warna/radius lama
(`v0c-htmlPage.html:17-24`), lalu tempel aturan komponen **setelah** aturan
lama yang sejenis (atau gantikan aturan lama itu). Semua warna komponen lewat
token; tidak ada literal warna di luar blok token.

```css
:root{
  /* Permukaan pastel clay — latar mint sangat muda seperti v0 */
  --bg:#EDF3F0; --card:#FCFEFD; --card-2:#F3F8F5;
  --ink:#1A1D21; --muted:#5F6B66; --line:rgba(31,45,40,.08);
  --surface:#E7EFEA;
  --primary:#E30613; --primary-dark:#B30510; --primary-ink:#FFFFFF;
  --accent-soft:#FDECEC; --accent-ink:#8F040D;
  --success:#1E7A46; --success-ink:#14532F; --success-soft:#E0F1E6;
  --warning:#B7791F; --warning-ink:#6B4A00; --warning-soft:#FBF0D2;
  --danger:#B3261E; --danger-ink:#8F1D16; --danger-soft:#FBE7E3;
  /* Pastel per kotak Utility / kartu meter (rotasi 4 warna v0, dilembutkan) */
  --pastel-1:#FFF3D2; --pastel-1b:#FFFBEC; /* LWBP — kuning */
  --pastel-2:#FFE9E2; --pastel-2b:#FFF7F3; /* WBP — koral muda */
  --pastel-3:#E0EFFB; --pastel-3b:#F2F8FE; /* Air PDAM — biru */
  --pastel-4:#E1F2E5; --pastel-4b:#F3FAF4; /* Gas LPG — hijau */
  /* Radius per tingkat nesting: luar besar, dalam lebih kecil */
  --r-card:24px; --r-mcard:20px; --r-ubox:18px; --r-btn:16px;
  --r-input:14px; --r-pill:999px; --r-nav:24px; --r-center:18px;
  /* Shadow stack clay: luar berlapis + inset highlight atas + inset bawah */
  --clay-card:
    0 1px 2px rgba(31,45,40,.05),
    0 10px 20px -8px rgba(31,45,40,.14),
    0 22px 36px -20px rgba(31,45,40,.16),
    inset 0 1px 0 rgba(255,255,255,.95),
    inset 0 -3px 7px rgba(31,45,40,.055);
  --clay-raised:
    0 2px 3px rgba(31,45,40,.06),
    0 10px 16px -8px rgba(31,45,40,.20),
    inset 0 2px 2px rgba(255,255,255,.90),
    inset 0 -4px 7px rgba(31,45,40,.09);
  --clay-pressed:
    0 1px 2px rgba(31,45,40,.08),
    inset 0 2px 5px rgba(31,45,40,.14),
    inset 0 -1px 2px rgba(255,255,255,.75);
  --clay-btn:
    0 3px 6px -2px rgba(227,6,19,.38),
    0 12px 20px -10px rgba(227,6,19,.45),
    inset 0 1px 1px rgba(255,255,255,.45),
    inset 0 -4px 7px rgba(120,2,9,.34);
  --clay-btn-2:
    0 2px 5px -2px rgba(31,45,40,.14),
    inset 0 1px 0 rgba(255,255,255,.95),
    inset 0 -3px 6px rgba(31,45,40,.08);
  --clay-inset:
    inset 0 2px 5px rgba(31,45,40,.11),
    inset 0 -1px 0 rgba(255,255,255,.90),
    0 1px 0 rgba(255,255,255,.80);
  --clay-nav:
    0 -6px 18px -8px rgba(31,45,40,.16),
    inset 0 1px 0 rgba(255,255,255,.95);
  --clay-center:
    0 6px 14px -4px rgba(227,6,19,.50),
    inset 0 1px 1px rgba(255,255,255,.50),
    inset 0 -5px 8px rgba(120,2,9,.36);
  --clay-pill:
    0 1px 2px rgba(31,45,40,.08),
    inset 0 1px 0 rgba(255,255,255,.85),
    inset 0 -2px 4px rgba(31,45,40,.07);
  color-scheme:light;
}

/* Kartu section: permukaan gradasi material 2–3% (bukan dekorasi),
   tanpa border keras — tepi dibentuk highlight inset + bayangan luar. */
.card{
  background:linear-gradient(180deg,var(--card),var(--card-2));
  border:0;border-radius:var(--r-card);padding:14px;box-shadow:var(--clay-card);
}
/* Wadah Utility = nampan putih elevasi rendah; kotak pastel di dalamnya
   yang terangkat. Beda rona + beda radius + tanpa border di keduanya
   menjaga hierarki nesting tetap terbaca (struktur v0 dipertahankan). */
.card.utilboxes{padding:10px}
.uboxes{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:6px}
.ubox{
  display:block;width:100%;min-width:0;text-align:left;color:var(--ink);
  border:0;border-radius:var(--r-ubox);padding:8px;cursor:pointer;
  background:linear-gradient(180deg,var(--pastel-1b),var(--pastel-1));
  box-shadow:var(--clay-raised);
  transition:transform 120ms ease-out,box-shadow 150ms ease-out;
}
.ubox:nth-child(2){background:linear-gradient(180deg,var(--pastel-2b),var(--pastel-2))}
.ubox:nth-child(3){background:linear-gradient(180deg,var(--pastel-3b),var(--pastel-3))}
.ubox:nth-child(4){background:linear-gradient(180deg,var(--pastel-4b),var(--pastel-4))}
.ubox:active{transform:scale(.97);box-shadow:var(--clay-pressed)}
/* Teks tren merah tua agar terbaca di pastel; merah terang hanya panah/fill. */
.utrend.up,.utrend.down{color:var(--accent-ink)}

.btn{
  border:0;border-radius:var(--r-btn);background:var(--primary);
  color:var(--primary-ink);box-shadow:var(--clay-btn);
  transition:transform 120ms ease-out,box-shadow 150ms ease-out,background-color 150ms;
}
.btn:hover{background:var(--primary-dark)}
.btn:active{transform:scale(.98);box-shadow:var(--clay-pressed)}
.btn.secondary{background:var(--card);color:var(--ink);box-shadow:var(--clay-btn-2)}
.btn.secondary:hover{background:var(--surface)}
.btn:disabled{opacity:.55;box-shadow:var(--clay-btn-2)}

.mcard{
  display:block;width:100%;text-align:left;color:var(--ink);cursor:pointer;
  border:0;border-radius:var(--r-mcard);padding:14px;
  background:linear-gradient(180deg,var(--pastel-3b),var(--pastel-3));
  box-shadow:var(--clay-raised);
  transition:transform 120ms ease-out,box-shadow 150ms ease-out;
}
.mcard:nth-child(4n+1){background:linear-gradient(180deg,var(--pastel-1b),var(--pastel-1))}
.mcard:nth-child(4n+2){background:linear-gradient(180deg,var(--pastel-2b),var(--pastel-2))}
.mcard:nth-child(4n){background:linear-gradient(180deg,var(--pastel-4b),var(--pastel-4))}
.mcard:active{transform:scale(.99);box-shadow:var(--clay-pressed)}
/* Terpilih: cincin merah lembut di luar stack clay, bukan border keras. */
.mcard[aria-pressed="true"]{box-shadow:0 0 0 2px var(--primary),var(--clay-raised)}

input,select{
  border:0;border-radius:var(--r-input);background:var(--surface);
  box-shadow:var(--clay-inset); /* cekung: kebalikan kartu yang terangkat */
}
input:focus,select:focus{outline:2px solid var(--primary);outline-offset:1px}

.pill{
  border-radius:var(--r-pill);padding:3px 8px;box-shadow:var(--clay-pill);
}
/* .pill.done/.ok/.todo/.wait/.warn/.bad/.neutral: warna lama dipertahankan. */

.bottomnav{
  background:linear-gradient(180deg,var(--card),var(--card-2));
  border-top:0;border-radius:var(--r-nav) var(--r-nav) 0 0;
  box-shadow:var(--clay-nav);
}
.bottomnav button{border-radius:14px}
.bottomnav button.active{color:var(--accent-ink);background:var(--accent-soft);
  box-shadow:var(--clay-pill)}
.bottomnav button.center{
  width:52px;height:52px;margin-top:-20px;border-radius:var(--r-center);
  background:var(--primary);color:var(--primary-ink);box-shadow:var(--clay-center);
}
.bottomnav button.center:active{transform:scale(.95);box-shadow:var(--clay-pressed)}

/* Kicker tracked-capitals lama dihapus gayanya: label kalimat biasa. */
.kicker{font-size:12px;font-weight:600;letter-spacing:0;text-transform:none;
  color:var(--muted)}
```

Catatan tempel:

- `--r:12px` lama boleh dihapus setelah semua pemakai pindah ke token radius
  per komponen di atas; `.login-card`, `.quick button`, `.msg`, `.alert`,
  `.skel` ikut `--r-card`/`--r-btn`/`--clay-card`/`--clay-raised`/`--clay-pill`
  agar tidak ada sisa permukaan datar berborder.
- `main` padding bawah tetap ≥96px: tombol tengah nav naik 20px di atas bar.
- Hover hanya mengubah warna/bayangan, tidak mengangkat elemen; transform
  hanya pada `:active` (press state) dan animasi masuk yang sudah ada.
- `:focus-visible` lama (`v0c-htmlPage.html:36`) dipertahankan apa adanya —
  outline tidak boleh tertelan shadow stack.

## 2. Hitungan 390px — empat kotak Utility tidak pecah

- Lebar layar 390 − padding `main` 14×2 = 362.
- Kartu Utility padding 10×2, tanpa border → ruang dalam 342.
- Tiga celah × 6 = 18 → tiap kotak (342−18)/4 = **81px**.
- Padding `.ubox` 8×2 → konten 65px: nama 10px (“Air PDAM”, “Gas LPG”),
  nilai 14px tabular, sub/meta ellipsis yang sudah ada muat tanpa wrap paksa.
- Syarat yang tidak boleh dilonggarkan integrator: `repeat(4,minmax(0,1fr))`
  + `gap:6px` (sudah benar di `v0c-htmlPage.html:103`), `min-width:0` pada
  `.ubox`, `overflow-x:clip` pada `html,body` (baris 28) agar blur bayangan
  clay tidak memicu scroll horizontal. Bayangan tidak memakan layout.
- Di ≥1024px aturan lama (gap 8px, padding lebih besar) tetap berlaku.

## 3. Pemetaan skill → aturan → keputusan → bukti

| Skill / role | Aturan spesifik (file:baris) | Keputusan di v0d | Bukti yang bisa dicek |
|---|---|---|---|
| agency-agents UI Designer | Token system dulu, komponen sesudahnya (`design-ui-designer.md:58`); touch target ≥44px (`design-ui-designer.md:321`); kontras 4.5:1 (`design-ui-designer.md:315`) | Semua radius/shadow/pastel jadi token `--r-*`, `--clay-*`, `--pastel-*` sebelum aturan komponen; `.btn`/input/nav tetap ≥44–52px; teks tren/link memakai `--accent-ink #8F040D`, bukan merah terang di atas pastel | Blok `:root` §1; `.bottomnav button.center` 52px; `.utrend` memakai `--accent-ink` |
| hallmark | Warna/font hanya lewat token `:root` (`hallmark/SKILL.md:20`); jangan `transition:all` (`:21`); `overflow-x:clip` (`:23`); track `minmax(0,1fr)` (`:24`); `:focus-visible` instan (`:25`); label bukan tracked capitals (`:28`); bukan kartu di dalam kartu (`:30`); satu radius per tingkat nesting (`:136`) | Literal warna hanya di blok token; transisi menyebut properti satu-satu (transform/box-shadow/background-color); wadah Utility nampan putih elevasi rendah, kotak pastel terangkat di dalamnya (pengecualian struktur v0, dimitigasi beda rona/radius/tanpa border); radius bertingkat 24→20→18→16→14; gaya `.kicker` uppercase dihapus | §1: tidak ada hex di luar `:root`; `.ubox` pastel `--r-ubox:18px` di dalam `.card` putih `--r-card:24px`, keduanya `border:0`; `.kicker` `text-transform:none` |
| no-slop-ui | Skill tidak boleh mengalahkan kebutuhan produk/desain yang sudah ditetapkan, jelaskan trade-off (`no-slop-ui/SKILL.md:22`); warna proyek yang ada dipakai dulu (`:41`); batas normalnya radius kartu 8–12px (`:30`), tanpa radius 20px+ di mana-mana (`:82`), tanpa bayangan dramatis blur 24px+ (`:93`) | **Waiver tercatat:** claymorphism adalah perintah eksplisit owner + acuan v0, jadi radius 18–24px dan shadow berlapis dipakai — tetapi dibatasi: hanya permukaan clay yang membesar, alpha bayangan ≤0,20 dengan spread negatif, merah proyek `#E30613` dipertahankan, tanpa gradasi ungu-biru/dekoratif (gradasi material 2–3% satu rona saja) | §1 token `--clay-*` (alpha & spread); catatan waiver ini; `--primary:#E30613` tidak berubah |
| impeccable | “The brief wins” — estetika yang dipatok brief dihormati walau bertabrakan dengan pola umum (`impeccable/SKILL.md:28`); mode Operate: keterbacaan pindai & konsistensi di atas ekspresi (`:38`); verifikasi dengan melihat render pada ukuran kirim (`:16`) | Clay diterapkan sebagai material permukaan saja; hierarki, ukuran teks, dan urutan Beranda tidak diubah selain penghapusan Perawatan & WO; gate integrator: screenshot 390px dibandingkan berdampingan dengan referensi v0 sebelum dinyatakan selesai | Urutan section §1/keputusan lingkup; syarat screenshot 390px di baris ini + hitungan §2 |
| bahasa-indonesia | Prosa Indonesia jelas dan literal untuk instruksi presisi (`bahasa-indonesia/SKILL.md:32`); gaya tidak mengubah fakta/format keluaran (`:31`); aturan inti dibaca dulu (`:13` → `references/core.md`) | Review dan komentar CSS berbahasa Indonesia lugas; identifier, selector, dan nilai token tidak diterjemahkan; label UI tetap kalimat biasa (“Utility hari ini”), tanpa label teknis parenthetical | Seluruh dokumen ini; komentar di blok CSS §1 |

## 4. Yang sengaja tidak dilakukan

- Tidak mengedit HTML/CSS live, JS, atau section lain — integrator yang
  menempel token dan menghapus `.card.kpis` beserta render `.tiles`-nya.
- Tidak menambah warna brand baru: pastel hanya permukaan, merah hanya aksen.
- Tidak mengklaim lolos visual: bukti selesai tetap screenshot mobile 390px
  berdampingan dengan referensi v0 + uji tap kotak Utility, tombol, dan nav.
