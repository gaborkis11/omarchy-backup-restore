// Package integration runs a full backup → restore round trip against fixture
// homes with the real restic binary and a recording fake for everything that
// would touch the real system (pacman, systemctl, omarchy-*, sudo…).
package integration

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gaborkis11/omarchy-backup-restore/internal/backup"
	"github.com/gaborkis11/omarchy-backup-restore/internal/catalog"
	"github.com/gaborkis11/omarchy-backup-restore/internal/config"
	"github.com/gaborkis11/omarchy-backup-restore/internal/engine"
	"github.com/gaborkis11/omarchy-backup-restore/internal/inventory"
	"github.com/gaborkis11/omarchy-backup-restore/internal/manifest"
	"github.com/gaborkis11/omarchy-backup-restore/internal/restore"
	"github.com/gaborkis11/omarchy-backup-restore/internal/runner"
	"github.com/gaborkis11/omarchy-backup-restore/internal/sys"
)

type fx struct {
	t      *testing.T
	root   string
	restic string
	fake   *runner.Fake
}

func write(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("hiányzik: %s", p)
	}
	return string(b)
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func findRestic() string {
	home, _ := os.UserHomeDir()
	for _, c := range []string{os.Getenv("OBR_TEST_RESTIC"), filepath.Join(home, ".local/share/obr/bin/restic")} {
		if c != "" && exists(c) {
			return c
		}
	}
	p, _ := exec.LookPath("restic")
	return p
}

func newFx(t *testing.T) *fx {
	restic := findRestic()
	if restic == "" {
		t.Skip("restic nem található (make tools)")
	}
	f := &fx{t: t, root: t.TempDir(), restic: restic, fake: &runner.Fake{}}
	real := &runner.Exec{}
	f.fake.Fallback = func(c runner.Cmd) (runner.Result, error) {
		switch c.Name {
		case restic, "git", "sync":
			return real.Run(context.Background(), c)
		}
		return runner.Result{}, nil
	}
	notFound := &runner.ExitError{Code: 1}
	f.fake.On("pacman -Qqe", "zed\nbase\nnvidia-container-toolkit\n", nil)
	f.fake.On("pacman -Qqm", "", nil)
	f.fake.On("pacman -Qi", "Name            : zed\nVersion         : 1.0\nProvides        : None\n\nName            : base\nVersion         : 3\nProvides        : None\n\nName            : nvidia-container-toolkit\nVersion         : 1\nProvides        : None\n\n", nil)
	f.fake.On("pacman -T", "", notFound) // nothing installed on the target
	f.fake.On("pacman -Qo", "", notFound)
	f.fake.On("omarchy-pkg-defaults", "base\n", nil)
	f.fake.On("omarchy-version", "4.5.0-3", nil)
	f.fake.On("omarchy-font-current", "JetBrainsMono Nerd Font", nil)
	f.fake.On("id -nG", "olduser wheel docker", nil)
	f.fake.On("localectl status", "System Locale: LANG=en_US.UTF-8\n    VC Keymap: hu\n   X11 Layout: hu\n", nil)
	f.fake.On("timedatectl show", "Europe/Budapest", nil)
	f.fake.On("dconf dump", "[org/gnome/desktop/interface]\ncolor-scheme='prefer-dark'\n", nil)
	f.fake.On("pgrep", "", notFound)
	f.fake.On("bluetoothctl", "", notFound)
	f.fake.On("nmcli", "", notFound)
	f.fake.On("lpstat", "", notFound)
	f.fake.On("findmnt", "", notFound)
	f.fake.On("df", "", notFound)
	return f
}

func (f *fx) p(rel string) string { return filepath.Join(f.root, rel) }

func (f *fx) env(home string) *sys.Env {
	return &sys.Env{
		Home: home, User: filepath.Base(home), UID: 1000, GID: 1000,
		OmarchyPath: f.p("omarchy"), SkelDir: f.p("skel"), EtcDir: f.p("etc"),
		RuntimeDir: f.p("run"), StateDir: filepath.Join(home, ".local/state/obr"),
		ConfigDir: filepath.Join(home, ".config/obr"), BinDir: filepath.Join(home, ".local/share/obr/bin"),
		Runner: f.fake, Log: log.New(io.Discard, "", 0),
	}
}

func (f *fx) setup() (homeA, homeB string) {
	t := f.t
	_ = os.MkdirAll(f.p("run"), 0o700)
	// Omarchy install tree
	write(t, f.p("omarchy/bin/.keep"), "")
	write(t, f.p("omarchy/default/hypr/toggles/bar-glassy.lua"), "-- glassy\n")
	write(t, f.p("omarchy/migrations/100.sh"), "echo old\n")
	write(t, f.p("omarchy/migrations/200.sh"), "# Fix the bar\nsed -i s/a/b/ ~/.config/omarchy/shell.json\n")
	// skel
	write(t, f.p("skel/.config/hypr/hyprland.lua"), "require(\"default\")\nrequire(\"hypr.monitors\")\n")
	write(t, f.p("skel/.config/hypr/monitors.lua"), "-- monitors\n")
	write(t, f.p("skel/.config/omarchy/shell.json"), "{\"version\":1,\"bar\":{}}\n")
	write(t, f.p("skel/.bashrc"), "source omarchy\n")
	write(t, f.p("skel/.local/share/applications/WhatsApp.desktop"), "[Desktop Entry]\nName=WhatsApp\nExec=omarchy-launch-webapp https://web.whatsapp.com/\n")
	write(t, f.p("skel/.local/state/omarchy/toggles/hypr/flags.lua"), "-- flags\n")
	write(t, f.p("skel/.local/state/omarchy/migrations/100.sh"), "")
	write(t, f.p("skel/.local/state/omarchy/migrations/200.sh"), "")
	// /etc fixture: installed a day ago, cronie enabled later
	write(t, f.p("etc/machine-id"), "abc\n")
	old := time.Now().Add(-48 * time.Hour)
	_ = os.Chtimes(f.p("etc/machine-id"), old, old)
	_ = os.MkdirAll(f.p("etc/systemd/system/multi-user.target.wants"), 0o755)
	_ = os.Symlink("/usr/lib/systemd/system/cronie.service", f.p("etc/systemd/system/multi-user.target.wants/cronie.service"))

	homeA = f.p("home/olduser")
	w := func(rel, c string) { write(t, filepath.Join(homeA, rel), c) }
	w(".config/hypr/hyprland.lua", "require(\"default\")\nrequire(\"hypr.monitors\")\nrequire(\"hypr.snap\")\n")
	w(".config/hypr/monitors.lua", "-- monitors\nhl.monitor({ output = \"DP-1\" })\n")
	w(".config/hypr/snap.lua", "-- snap zones\n")
	w(".config/omarchy/shell.json", "{\"version\":1,\"bar\":{\"glassy\":true}}\n")
	w(".bashrc", "source omarchy\nexport FOO=1\n")
	w(".config/google-chrome/Default/Preferences", "{}")
	w(".config/google-chrome/Default/Cookies", "secret-cookies")
	w(".config/google-chrome/Default/Cache/data_0", "cache!")
	w(".config/chrome-flags.conf", "--password-store=gnome-libsecret\n")
	w(".local/share/keyrings/Default_keyring.keyring", "[keyring]\n")
	w(".local/share/applications/WhatsApp.desktop", "[Desktop Entry]\nName=WhatsApp\nExec=omarchy-launch-webapp https://web.whatsapp.com/\n")
	w(".local/share/applications/MyApp.desktop", "[Desktop Entry]\nName=MyApp\nExec=omarchy-launch-webapp https://my.example/\nIcon=myapp\n")
	w(".local/share/icons/hicolor/256x256/apps/myapp.png", "PNG")
	w(".local/share/applications/tool.desktop", "[Desktop Entry]\nName=Tool\nExec="+homeA+"/Applications/tool/run.sh\n")
	w(".local/state/omarchy/current/theme.name", "starship\n")
	w(".local/state/omarchy/toggles/hypr/bar-glassy.lua", "-- glassy\n")
	w(".local/state/omarchy/toggles/hypr/flags.lua", "-- flags\n")
	w(".local/state/omarchy/migrations/100.sh", "")
	w("Documents/notes.txt", "hello")
	w(".config/unknownapp/settings.ini", "x=1")
	w(".cache/big/junk.bin", "junk")
	w("Applications/proj/main.go", "package main\n")
	w("Applications/proj/venv/lib/huge.so", "venv")
	_ = os.MkdirAll(filepath.Join(homeA, ".config/systemd/user"), 0o755)
	// own user unit + drop-in + enabled link, obr's own timer (must stay out)
	w(".config/systemd/user/my-host.service", "[Service]\nExecStart=%h/.local/bin/my-host\n[Install]\nWantedBy=default.target\n")
	w(".config/systemd/user/app-demo.service.d/restart.conf", "[Service]\nRestart=always\n")
	w(".config/systemd/user/obr-backup.timer", "[Timer]\nOnCalendar=daily\n")
	_ = os.MkdirAll(filepath.Join(homeA, ".config/systemd/user/default.target.wants"), 0o755)
	_ = os.Symlink(filepath.Join(homeA, ".config/systemd/user/my-host.service"), filepath.Join(homeA, ".config/systemd/user/default.target.wants/my-host.service"))
	write(t, f.p("var/lib/systemd/linger/olduser"), "")
	write(t, f.p("etc/ufw/user.rules"), "*filter\n### tuple ### allow udp 5000 0.0.0.0/0 any 0.0.0.0/0 in_wg0 comment=64656d6f\n")
	write(t, f.p("etc/ufw/user6.rules"), "### tuple ### allow udp 5000 ::/0 any ::/0 in_wg0 comment=64656d6f\n")
	write(t, f.p("etc/sddm.conf.d/50-autologin.conf"), "[Autologin]\nUser=olduser\n")
	f.fake.On("crontab -l", "# nightly\n0 3 * * * "+homeA+"/bin/job.sh\n", nil)
	f.fake.On("docker ps", "demo-db\n", nil)
	f.fake.On("npm ls", `{"dependencies":{"npm":{"version":"11"},"demo-cli":{"version":"1.2.3"}}}`, nil)
	w(".cache/huggingface/hub/models--demo-org--tiny-model/refs/main", "abc123\n")
	w(".cache/huggingface/hub/models--demo-org--tiny-model/blobs/x", "weights")
	w(".cache/huggingface/hub/app_models/m/model.bin", "weights")
	if out, err := exec.Command("git", "-C", filepath.Join(homeA, "Applications/proj"), "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}

	// fresh target home = copy of skel
	homeB = f.p("home/newuser")
	if out, err := exec.Command("cp", "-a", f.p("skel")+"/.", homeB).CombinedOutput(); err != nil {
		_ = os.MkdirAll(homeB, 0o755)
		if out2, err2 := exec.Command("cp", "-a", f.p("skel")+"/.", homeB+"/").CombinedOutput(); err2 != nil {
			t.Fatalf("cp skel: %v %s %s", err, out, out2)
		}
	}
	return homeA, homeB
}

func (f *fx) location(env *sys.Env) *engine.Location {
	loc, err := engine.Resolve(context.Background(), env.Runner, config.Destination{Name: "test", Type: config.Local, Path: f.p("drive")},
		engine.Credentials{RepoPassword: "correct horse battery"}, f.restic, "")
	if err != nil {
		f.t.Fatal(err)
	}
	return loc
}

func TestRoundTrip(t *testing.T) {
	f := newFx(t)
	homeA, homeB := f.setup()
	ctx := context.Background()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}

	// ── scan + backup on the "old" machine ──
	envA := f.env(homeA)
	inv, err := (&inventory.Scanner{Env: envA, Catalog: cat}).Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mustItem := func(id string) *inventory.Item {
		it := inv.ByID(id)
		if it == nil {
			var ids []string
			for _, x := range inv.Items {
				ids = append(ids, x.ID)
			}
			t.Fatalf("hiányzó tétel: %s (van: %s)", id, strings.Join(ids, ", "))
		}
		return it
	}
	mustItem("seed:.config/hypr")
	mustItem("seed:.config/omarchy")
	mustItem("seed:.bashrc")
	mustItem("app:google-chrome")
	mustItem("secret:google-chrome")
	mustItem("secret:keyring")
	mustItem("webapp:MyApp")
	mustItem("launcher:tool.desktop")
	mustItem("replay:theme")
	mustItem("replay:toggles")
	mustItem("replay:dconf")
	mustItem("pkg:zed")
	nv := mustItem("pkg:nvidia-container-toolkit")
	if nv.Hardware != "nvidia" || nv.Category != "hardware" {
		t.Errorf("nvidia csomag: címke %q, kategória %q", nv.Hardware, nv.Category)
	}
	if mon := mustItem("seed:.config/hypr/monitors.lua"); mon.Category != "hardware" || mon.Hardware != "monitors" {
		t.Errorf("monitors.lua: %+v", mon)
	}
	mustItem("files:Documents")
	mustItem("other:.config/unknownapp")
	mustItem("git:Applications/proj")
	mustItem("sys:units")
	if uf := mustItem("sys:user-unit-files"); strings.Join(uf.Paths, ",") != ".config/systemd/user/app-demo.service.d/restart.conf,.config/systemd/user/my-host.service" {
		t.Errorf("unitfájlok: %v", uf.Paths)
	}
	if uu := mustItem("sys:user-units"); !strings.Contains(uu.Label, "my-host.service") {
		t.Errorf("felhasználói szolgáltatások: %s", uu.Label)
	}
	mustItem("sys:linger")
	mustItem("tools:npm")
	if hf := mustItem("models:huggingface"); !strings.Contains(hf.Label, "demo-org/tiny-model") || !strings.Contains(hf.Detail, "app_models") {
		t.Errorf("HF tétel: %s / %s", hf.Label, hf.Detail)
	}
	mustItem("sys:crontab")
	mustItem("sys:ufw")
	if it := mustItem("etc:sddm.conf.d/50-autologin.conf"); !it.Selected {
		t.Error("a módosított /etc fájlnak alapból a mentésben a helye")
	}
	if len(inv.System.UFW) != 1 || len(inv.System.DockerContainers) != 1 {
		t.Errorf("ufw: %+v, docker: %v", inv.System.UFW, inv.System.DockerContainers)
	}
	if inv.ByID("webapp:WhatsApp") != nil {
		t.Error("a gyári WhatsApp webappot nem kellene menteni")
	}
	if it := inv.ByID("seed:.config/hypr"); len(it.Paths) != 2 {
		t.Errorf("hypr seed utak: %v (hyprland.lua + snap.lua kell)", it.Paths)
	}
	for _, it := range inv.Items {
		for _, p := range it.Paths {
			if strings.HasPrefix(p, ".cache") && it.Selected {
				t.Errorf("gyorsítótár a mentésben: %s (%s)", p, it.ID)
			}
		}
	}

	loc := f.location(envA)
	res, err := backup.Run(ctx, envA, inv, loc, backup.Options{DestName: "test", SkipCheck: false, Notes: []string{"Restore the demo database first."}}, nil)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if res.DataSnapshot == "" || res.MetaSnapshot == "" {
		t.Fatalf("hiányzó snapshot: %+v", res)
	}
	rpt := read(t, res.ReportPath)
	if !strings.Contains(rpt, "~/.cache") || !strings.Contains(rpt, "Cache") && !strings.Contains(rpt, "Gyorsítótár") {
		t.Errorf("a jelentésből hiányzik a kihagyott gyorsítótár:\n%s", rpt)
	}
	foundCache := false
	for _, e := range res.LeftOut {
		if e.Label == "~/.cache" && e.Size > 0 {
			foundCache = true
		}
	}
	if !foundCache {
		t.Errorf("kimaradt tételek: %+v", res.LeftOut)
	}
	if !exists(filepath.Join(loc.Base, "kit/restore.sh")) || !exists(filepath.Join(loc.Base, "LEIRAS.txt")) {
		t.Error("a kit nem jött létre")
	}

	// second backup: incremental + new item detection
	write(t, filepath.Join(homeA, ".config/newapp/conf"), "new")
	prev := backup.LoadLast(envA, "test")
	if prev == nil {
		t.Fatal("az utolsó manifest nincs elmentve")
	}
	inv2, err := (&inventory.Scanner{Env: envA, Catalog: cat, Prev: prev}).Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if inv2.Status["other:.config/newapp"] != "new" {
		t.Errorf("az új mappa nincs „új\"-ként jelölve: %v", inv2.Status)
	}
	res2, err := backup.Run(ctx, envA, inv2, loc, backup.Options{DestName: "test", SkipCheck: true, Notes: []string{"Restore the demo database first."}}, nil)
	if err != nil {
		t.Fatalf("második backup: %v", err)
	}
	if res2.Backups != 2 {
		t.Errorf("a célhelyen lévő mentések száma: %d", res2.Backups)
	}
	if res2.Manifest.Stats.FilesUnchanged == 0 {
		t.Errorf("a második mentés nem növekményes: %+v", res2.Manifest.Stats)
	}

	// ── restore on the "new" machine (different user, newer default for shell.json) ──
	write(t, f.p("skel/.config/omarchy/shell.json"), "{\"version\":1,\"bar\":{},\"dock\":true}\n")
	write(t, filepath.Join(homeB, ".config/omarchy/shell.json"), "{\"version\":1,\"bar\":{},\"dock\":true}\n")
	envB := f.env(homeB)
	locB := f.location(envB)
	backups, err := restore.ListBackups(ctx, locB)
	if err != nil || len(backups) != 2 {
		t.Fatalf("mentések: %v %d", err, len(backups))
	}
	src, err := restore.Load(ctx, envB, locB, backups[0])
	if err != nil {
		t.Fatal(err)
	}
	f.fake.On("pacman -Si", "Name            : zed\nVersion         : 1.1\n\n", nil)
	cands := restore.Candidates(ctx, envB, src)
	sel := map[string]bool{}
	for _, c := range cands {
		if c.ID == "pkg:zed" && (!strings.Contains(c.Reason, "1.0") || !strings.Contains(c.Reason, "1.1")) {
			t.Errorf("verzió-tájékoztatás: %q", c.Reason)
		}
		if c.ID == "pkg:nvidia-container-toolkit" {
			continue // hardware gate depends on the test machine
		}
		if c.Available {
			sel[c.ID] = true
		}
	}
	pending := restore.PendingMigrations(envB, src)
	if len(pending) != 1 || pending[0].Name != "200.sh" || !pending[0].TouchesConfig {
		t.Errorf("függő migrációk: %+v", pending)
	}
	if needs := strings.Join(restore.RootNeeds(src, sel), ","); !strings.Contains(needs, "ufw") {
		t.Errorf("sudo-igények: %s", needs)
	}
	// the new machine has no crontab and no global npm programs yet
	f.fake.On("crontab -l", "", &runner.ExitError{Code: 1})
	f.fake.On("npm ls", `{"dependencies":{"npm":{"version":"11"}}}`, nil)
	conflicts := 0
	rep, err := restore.Run(ctx, envB, src, restore.Options{
		Selected: sel, Snapshot: true, Migrations: []string{"200.sh"},
		Resolver: func(c restore.Conflict) restore.Resolution { conflicts++; return restore.KeepMine },
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range rep.Warnings {
		t.Logf("figyelmeztetés: %s", w)
	}

	// files
	if got := read(t, filepath.Join(homeB, ".config/hypr/snap.lua")); got != "-- snap zones\n" {
		t.Errorf("snap.lua: %q", got)
	}
	if got := read(t, filepath.Join(homeB, ".config/hypr/hyprland.lua")); !strings.Contains(got, "hypr.snap") {
		t.Errorf("hyprland.lua nem tartalmazza a snap sort: %q", got)
	}
	// shell.json: user changed bar, Omarchy added dock → clean 3-way merge
	if got := read(t, filepath.Join(homeB, ".config/omarchy/shell.json")); !strings.Contains(got, "glassy") {
		t.Errorf("shell.json: %q", got)
	}
	if !strings.Contains(read(t, filepath.Join(homeB, ".bashrc")), "FOO=1") {
		t.Error(".bashrc nem állt vissza")
	}
	if read(t, filepath.Join(homeB, ".config/google-chrome/Default/Cookies")) != "secret-cookies" {
		t.Error("Chrome sütik hiányoznak")
	}
	if exists(filepath.Join(homeB, ".config/google-chrome/Default/Cache/data_0")) {
		t.Error("a Chrome gyorsítótára is visszajött")
	}
	if !exists(filepath.Join(homeB, ".local/share/keyrings/Default_keyring.keyring")) {
		t.Error("kulcstartó hiányzik")
	}
	if read(t, filepath.Join(homeB, "Documents/notes.txt")) != "hello" {
		t.Error("személyes fájl hiányzik")
	}
	if !exists(filepath.Join(homeB, ".config/unknownapp/settings.ini")) || !exists(filepath.Join(homeB, ".config/newapp/conf")) {
		t.Error("„Egyéb\" tételek hiányoznak")
	}
	if !exists(filepath.Join(homeB, "Applications/proj/main.go")) || exists(filepath.Join(homeB, "Applications/proj/venv")) {
		t.Error("git-projekt: main.go kell, venv nem")
	}
	if exists(filepath.Join(homeB, ".cache/big")) {
		t.Error("gyorsítótár visszajött")
	}
	// path fixup in the custom launcher
	if got := read(t, filepath.Join(homeB, ".local/share/applications/tool.desktop")); !strings.Contains(got, homeB+"/Applications/tool/run.sh") {
		t.Errorf("útvonal-javítás: %q", got)
	}

	if !strings.Contains(read(t, filepath.Join(homeB, ".config/hypr/monitors.lua")), "DP-1") {
		t.Error("a monitorelrendezés (ugyanaz a gép) nem állt vissza")
	}
	// own unit files are back, obr's own timer is not
	if !strings.Contains(read(t, filepath.Join(homeB, ".config/systemd/user/my-host.service")), "my-host") ||
		!exists(filepath.Join(homeB, ".config/systemd/user/app-demo.service.d/restart.conf")) {
		t.Error("a saját unitfájlok nem álltak vissza")
	}
	if exists(filepath.Join(homeB, ".config/systemd/user/obr-backup.timer")) {
		t.Error("az obr saját időzítője nem kerülhet vissza")
	}
	// order: files → daemon-reload → enable; crontab gets the new home
	all := f.fake.Commands()
	idx := func(want string) int {
		for i, c := range all {
			if strings.Contains(c, want) {
				return i
			}
		}
		return -1
	}
	reload, enable := idx("systemctl --user daemon-reload"), idx("systemctl --user enable --now my-host.service")
	if reload < 0 || enable < reload {
		t.Errorf("sorrend: daemon-reload %d, enable %d", reload, enable)
	}
	var cron string
	for _, c := range f.fake.Calls {
		if c.Name == "crontab" && len(c.Args) == 1 && c.Args[0] == "-" && c.Stdin != nil {
			b, _ := io.ReadAll(c.Stdin)
			cron = string(b)
		}
	}
	if cron != "0 3 * * * "+homeB+"/bin/job.sh\n" {
		t.Errorf("crontab: %q", cron)
	}
	manual := strings.Join(rep.Manual, "\n")
	if !strings.Contains(manual+strings.Join(f.fake.Commands(), "\n"), "download demo-org/tiny-model --revision abc123") {
		t.Error("a HF modell letöltése hiányzik (parancs vagy teendő)")
	}
	for _, want := range []string{"demo-db", "Restore the demo database first.", "crontab -l"} {
		if !strings.Contains(manual, want) {
			t.Errorf("a teendőlistából hiányzik: %q\n%s", want, manual)
		}
	}

	// replayed commands
	cmds := strings.Join(f.fake.Commands(), "\n")
	for _, want := range []string{
		"omarchy-pkg-add zed",
		"omarchy-snapshot create",
		"omarchy-theme-set starship",
		"omarchy-hyprland-toggle bar-glassy on",
		"omarchy-webapp-install MyApp https://my.example/ myapp",
		"dconf load /",
		"sudo systemctl enable --now cronie.service",
		"omarchy-migrate",
		"loginctl enable-linger newuser",
		"npm install -g demo-cli",
		"sudo ufw allow in on wg0 proto udp from any to any port 5000 comment demo",
	} {
		if !strings.Contains(cmds, want) {
			t.Errorf("hiányzó parancs: %q", want)
		}
	}
	if strings.Contains(cmds, "omarchy-webapp-install WhatsApp") {
		t.Error("a gyári webappot nem kellene újra létrehozni")
	}
	if strings.Contains(cmds, "omarchy-hyprland-toggle flags") {
		t.Error("a gyári flags kapcsolót nem kellene visszajátszani")
	}

	// undo puts the original Omarchy default shell.json back
	n, err := restore.Undo(envB, src.WorkDir)
	if err != nil || n == 0 {
		t.Fatalf("undo: %v %d", err, n)
	}
	if got := read(t, filepath.Join(homeB, ".config/omarchy/shell.json")); strings.Contains(got, "glassy") {
		t.Errorf("undo után a shell.json: %q", got)
	}
}

func TestWrongPassword(t *testing.T) {
	f := newFx(t)
	homeA, _ := f.setup()
	envA := f.env(homeA)
	loc := f.location(envA)
	if err := loc.Repo.Init(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad, err := engine.Resolve(context.Background(), envA.Runner, config.Destination{Name: "test", Type: config.Local, Path: f.p("drive")},
		engine.Credentials{RepoPassword: "wrong"}, f.restic, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = bad.Repo.Snapshots(context.Background())
	if err != engine.ErrBadPass {
		t.Fatalf("hibás jelszóra várt hiba, kaptuk: %v", err)
	}
	var buf bytes.Buffer
	_ = buf
}

func TestPendingLargeAndUnknown(t *testing.T) {
	f := newFx(t)
	homeA, _ := f.setup()
	write(t, filepath.Join(homeA, "Games/big.bin"), strings.Repeat("x", 4096))
	ctx := context.Background()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	env := f.env(homeA)
	scan := func(ov *catalog.Overrides, prev *manifest.Manifest) *inventory.Inventory {
		inv, err := (&inventory.Scanner{Env: env, Catalog: cat, Override: ov, Prev: prev, LargeItem: 1024}).Scan(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return inv
	}
	inv := scan(nil, nil)
	pending := strings.Join(inv.Pending, ",")
	if !strings.Contains(pending, "files:Games") || !strings.Contains(pending, "other:.config/unknownapp") {
		t.Errorf("döntésre vár: %s", pending)
	}
	if strings.Contains(pending, "files:Documents") {
		t.Error("a kis személyes mappára nem kell rákérdezni")
	}
	if it := inv.ByID("files:Games"); it == nil || it.Selected {
		t.Errorf("a nagy mappa alapból nem lehet kijelölve: %+v", it)
	}
	if it := inv.ByID("files:Documents"); it == nil || !it.Selected {
		t.Error("a kis mappa alapból kijelölt")
	}
	// a remembered "never" removes it, "always" selects it without asking
	ov := &catalog.Overrides{}
	ov.Set("Games", "never")
	ov.Set(".config/unknownapp", "always")
	inv = scan(ov, nil)
	if inv.ByID("files:Games") != nil {
		t.Error("„soha” után nem kellene felajánlani")
	}
	if it := inv.ByID("other:.config/unknownapp"); it == nil || !it.Selected || strings.Contains(strings.Join(inv.Pending, ","), "unknownapp") {
		t.Errorf("„mindig”: %+v, döntésre vár: %v", it, inv.Pending)
	}
	// decided in an earlier backup: no question, the old choice stays
	prev := &manifest.Manifest{Items: []manifest.Item{{ID: "files:Games", Selected: true}, {ID: "other:.config/unknownapp", Selected: false}}}
	inv = scan(nil, prev)
	if strings.Contains(strings.Join(inv.Pending, ","), "Games") {
		t.Errorf("korábban eldöntött tétel újra kérdés: %v", inv.Pending)
	}
	if it := inv.ByID("files:Games"); it == nil || !it.Selected {
		t.Error("a korábbi döntés (mentsd) nem maradt meg")
	}
}

func TestGitVersionChoice(t *testing.T) {
	f := newFx(t)
	homeA, homeB := f.setup()
	ctx := context.Background()
	gitc := func(dir string, args ...string) {
		t.Helper()
		full := append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "init.defaultBranch=main", "-C", dir}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	bare := f.p("remote/proj.git")
	_ = os.MkdirAll(bare, 0o755)
	gitc(bare, "init", "-q", "--bare")
	proj := filepath.Join(homeA, "Applications/remoteproj")
	_ = os.MkdirAll(filepath.Dir(proj), 0o755)
	gitc(filepath.Dir(proj), "clone", "-q", bare, proj)
	write(t, filepath.Join(proj, "app.txt"), "v1\n")
	gitc(proj, "add", ".")
	gitc(proj, "commit", "-q", "-m", "v1")
	gitc(proj, "push", "-q", "origin", "HEAD:main")

	cat, _ := catalog.Load()
	envA := f.env(homeA)
	inv, err := (&inventory.Scanner{Env: envA, Catalog: cat}).Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if it := inv.ByID("git:Applications/remoteproj"); it == nil || !strings.Contains(it.Label, bare) {
		t.Fatalf("tiszta git-projekt: %+v", it)
	}
	loc := f.location(envA)
	if _, err := backup.Run(ctx, envA, inv, loc, backup.Options{DestName: "test", SkipCheck: true}, nil); err != nil {
		t.Fatal(err)
	}
	// the project moves on after the backup
	other := f.p("other-clone")
	gitc(f.root, "clone", "-q", bare, other)
	write(t, filepath.Join(other, "app.txt"), "v2\n")
	gitc(other, "commit", "-q", "-am", "v2")
	gitc(other, "push", "-q", "origin", "HEAD:main")

	envB := f.env(homeB)
	locB := f.location(envB)
	backups, _ := restore.ListBackups(ctx, locB)
	src, err := restore.Load(ctx, envB, locB, backups[0])
	if err != nil {
		t.Fatal(err)
	}
	var cand *restore.Candidate
	for _, c := range restore.Candidates(ctx, envB, src) {
		if c.ID == "git:Applications/remoteproj" {
			cand = c
		}
	}
	if cand == nil || !cand.Newer || !strings.Contains(cand.Reason, "v") {
		t.Fatalf("újabb verzió jelzése: %+v", cand)
	}
	if _, err := restore.Run(ctx, envB, src, restore.Options{
		Selected: map[string]bool{cand.ID: true}, SavedVersion: map[string]bool{cand.ID: true},
	}, nil); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(homeB, "Applications/remoteproj/app.txt")); got != "v1\n" {
		t.Errorf("a mentett verziónak kellett volna visszajönnie: %q", got)
	}

	// a stash makes the project "full backup": it exists only here
	write(t, filepath.Join(proj, "app.txt"), "wip\n")
	gitc(proj, "stash", "-q")
	inv, _ = (&inventory.Scanner{Env: envA, Catalog: cat}).Scan(ctx)
	if it := inv.ByID("git:Applications/remoteproj"); it == nil || !strings.Contains(it.Detail, "stash") {
		t.Errorf("stash esetén teljes mentés kell: %+v", it)
	}
}

func tgz(t *testing.T, name, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	_ = tw.WriteHeader(&tar.Header{Name: "pkg/" + name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte(body))
	_ = tw.Close()
	_ = zw.Close()
	return buf.Bytes()
}

func TestReleaseBinaries(t *testing.T) {
	f := newFx(t)
	homeA, homeB := f.setup()
	ctx := context.Background()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := func(tag, file string) {
			fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":"demo-tool-linux-x86_64.tar.gz","browser_download_url":%q}]}`, tag, srv.URL+"/dl/"+file)
		}
		switch r.URL.Path {
		case "/repos/demo/tool/releases/latest":
			rel("v1.1.0", "new.tgz")
		case "/repos/demo/tool/releases/tags/v1.0.0":
			rel("v1.0.0", "old.tgz")
		case "/dl/new.tgz":
			_, _ = w.Write(tgz(t, "demo-tool", "new\n"))
		case "/dl/old.tgz":
			_, _ = w.Write(tgz(t, "demo-tool", "old\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("OBR_GITHUB_API", srv.URL)

	bin := filepath.Join(homeA, ".local/bin/demo-tool")
	write(t, bin, "old\n")
	f.fake.On(bin+" --version", "demo-tool 1.0.0\n", nil)
	cat, _ := catalog.Load()
	cat.Releases = append(cat.Releases, catalog.ReleaseApp{ID: "demo-tool", Path: "~/.local/bin/demo-tool", Repo: "demo/tool", Asset: `linux-x86_64\.tar\.gz$`})
	envA := f.env(homeA)
	inv, err := (&inventory.Scanner{Env: envA, Catalog: cat}).Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	it := inv.ByID("release:demo-tool")
	if it == nil || !strings.Contains(it.Label, "1.0.0") {
		t.Fatalf("GitHub-kiadás tétel: %+v", it)
	}
	if _, excl := backup.Plan(envA, inv); !strings.Contains(strings.Join(excl, "\n"), bin) {
		t.Error("a letölthető program nem kerülhet a fájlmentésbe")
	}
	loc := f.location(envA)
	if _, err := backup.Run(ctx, envA, inv, loc, backup.Options{DestName: "test", SkipCheck: true}, nil); err != nil {
		t.Fatal(err)
	}
	envB := f.env(homeB)
	locB := f.location(envB)
	backups, _ := restore.ListBackups(ctx, locB)
	src, err := restore.Load(ctx, envB, locB, backups[0])
	if err != nil {
		t.Fatal(err)
	}
	var cand *restore.Candidate
	for _, c := range restore.Candidates(ctx, envB, src) {
		if c.ID == "release:demo-tool" {
			cand = c
		}
	}
	if cand == nil || !cand.Newer || cand.RemoteCommit != "v1.1.0" {
		t.Fatalf("újabb kiadás jelzése: %+v", cand)
	}
	sel := map[string]bool{cand.ID: true}
	if _, err := restore.Run(ctx, envB, src, restore.Options{Selected: sel, SavedVersion: sel}, nil); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(homeB, ".local/bin/demo-tool")
	if got := read(t, dst); got != "old\n" {
		t.Errorf("a mentett kiadás kellett volna: %q", got)
	}
	if st, _ := os.Stat(dst); st == nil || st.Mode().Perm()&0o100 == 0 {
		t.Error("a letöltött program nem futtatható")
	}
}

func TestChangePassword(t *testing.T) {
	f := newFx(t)
	homeA, _ := f.setup()
	ctx := context.Background()
	env := f.env(homeA)
	loc := f.location(env)
	if err := loc.Repo.Init(ctx); err != nil {
		t.Fatal(err)
	}
	if err := loc.Repo.KeyAdd(ctx, f.p("run"), "recovery key 12345"); err != nil {
		t.Fatal(err)
	}
	if err := loc.Repo.ChangePassword(ctx, "brand new secret"); err != nil {
		t.Fatalf("jelszócsere: %v", err)
	}
	// the same Repo keeps working with the new password
	if _, err := loc.Repo.Snapshots(ctx); err != nil {
		t.Fatalf("a csere után nem nyílik: %v", err)
	}
	open := func(pw string) error {
		l, err := engine.Resolve(ctx, env.Runner, config.Destination{Name: "test", Type: config.Local, Path: f.p("drive")},
			engine.Credentials{RepoPassword: pw}, f.restic, "")
		if err != nil {
			return err
		}
		_, err = l.Repo.Snapshots(ctx)
		return err
	}
	if err := open("brand new secret"); err != nil {
		t.Errorf("az új jelszóval nem nyílik: %v", err)
	}
	if err := open("correct horse battery"); err != engine.ErrBadPass {
		t.Errorf("a régi jelszónak már nem szabad működnie: %v", err)
	}
	if err := open("recovery key 12345"); err != nil {
		t.Errorf("a helyreállító kulcsnak működnie kell: %v", err)
	}
	for _, c := range f.fake.Calls {
		if strings.Contains(strings.Join(c.Args, " "), "brand new secret") {
			t.Error("a jelszó nem kerülhet a parancssorba")
		}
	}
}
