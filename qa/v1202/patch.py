import pathlib, re
root = pathlib.Path.home()/"workspace/goals/engineering-smart-system-build/ess-go"
p = root/"main.go"; s = p.read_text()
sec = (root/"qa/v1202/push-section.js").read_text()
start = s.index("/* Notifikasi Web Push:")
end = s.index("function openProfile(trigger){")
s = s[:start] + sec + s[end:]

def rep(old, new, n=1):
    global s
    assert old in s, old[:90]
    s = s.replace(old, new, n)

# Pengaturan: buang penjelasan panjang, tambah Coba lagi, status pendek
rep('<p class="sub" id="pushStatusS">Memeriksa dukungan notifikasi di perangkat ini…</p>',
    '<p class="sub" id="pushStatusS">Memeriksa…</p>')
m = re.search(r'\s*<p class="hint">Notifikasi masuk walau ESS tertutup:.*?</p>', s, re.S)
assert m; s = s[:m.start()] + s[m.end():]
rep('<button class="btn small" type="button" id="pushEnableS">Aktifkan notifikasi</button>',
    '<button class="btn small" type="button" id="pushEnableS">Aktifkan notifikasi</button>\n'
    '            <button class="btn small" type="button" id="pushRetryS" hidden>Coba lagi</button>')

# Profil: buang hint berlebih, iPhone hanya bila iOS, tambah Coba lagi
rep("    +'<p class=\"hint\">Otomatis mengikuti perangkat.</p></div>'\n", "    +'</div>'\n")
rep("    +'<p class=\"hint\" id=\"pushStatusP\">Memeriksa dukungan notifikasi…</p>'\n"
    "    +'<p class=\"hint\">Di iPhone/iPad: ketuk Bagikan, lalu Tambahkan ke Layar Utama, buka ESS dari ikon itu, baru aktifkan notifikasi di sini.</p>'\n",
    "    +'<p class=\"hint\" id=\"pushStatusP\">Memeriksa…</p>'\n"
    "    +(pushIOS()?'<p class=\"hint\">iPhone: buka ESS dari ikon Layar Utama.</p>':'')\n")
rep("    +'<div class=\"btnrow mt12\"><button class=\"btn small\" type=\"button\" id=\"pushEnableP\">Aktifkan notifikasi</button>'\n",
    "    +'<div class=\"btnrow mt12\"><button class=\"btn small\" type=\"button\" id=\"pushEnableP\">Aktifkan notifikasi</button>'\n"
    "    +'<button class=\"btn small\" type=\"button\" id=\"pushRetryP\" hidden>Coba lagi</button>'\n")

# Endpoint diagnosa: catat nama error client ke log server (tanpa endpoint/keys)
rep('\tmux.HandleFunc("/api/export/eg001", eg001Handler)',
    '\tmux.HandleFunc("/api/push/diag", func(w http.ResponseWriter, r *http.Request) {\n'
    '\t\tif !method(w, r, "POST") {\n\t\t\treturn\n\t\t}\n'
    '\t\tu, ok := auth(w, r)\n\t\tif !ok {\n\t\t\treturn\n\t\t}\n'
    '\t\tvar in struct {\n\t\t\tName    string `json:"name"`\n\t\t\tMessage string `json:"message"`\n\t\t}\n'
    '\t\tif !decode(w, r, &in) {\n\t\t\treturn\n\t\t}\n'
    '\t\tname := strings.TrimSpace(in.Name)\n'
    '\t\tif len(name) > 60 {\n\t\t\tname = name[:60]\n\t\t}\n'
    '\t\tmsg := strings.TrimSpace(in.Message)\n'
    '\t\tif len(msg) > 300 {\n\t\t\tmsg = msg[:300]\n\t\t}\n'
    '\t\tlog.Printf("ESS push diag: akun=%s error=%s pesan=%q", u.Email, name, msg)\n'
    '\t\twriteJSON(w, 200, map[string]string{"status": "ok"})\n'
    '\t})\n'
    '\tmux.HandleFunc("/api/export/eg001", eg001Handler)')

# Versi v1.20.2 (footer, health, log, cache SW)
assert s.count("v1.20.1") == 4, s.count("v1.20.1")
s = s.replace("v1.20.1", "v1.20.2")
p.write_text(s)
print("patched ok")
