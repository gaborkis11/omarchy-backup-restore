package sys

import (
	"context"
	"io"
	"log"
	"strings"
	"testing"

	"github.com/gaborkis11/omarchy-backup-restore/internal/runner"
)

func TestListToolPackages(t *testing.T) {
	f := &runner.Fake{}
	f.On("flatpak list", "org.example.App\tflathub\t1.0\tuser\norg.example.Sys\tflathub\t2.0\tsystem\n", nil)
	f.On("npm ls", `{"dependencies":{"npm":{"version":"11"},"demo-cli":{"version":"1.2.3"}}}`, nil)
	f.On("pipx list", `{"venvs":{"demo-tool":{"metadata":{"main_package":{"package":"demo-tool","package_version":"0.4"}}}}}`, nil)
	f.On("uv tool list", "ruff v0.9.1\n- ruff\nhf v1.0.0\n- hf\n", nil)
	f.On("cargo install", "ripdemo v14.1.0:\n    ripdemo\n", nil)
	e := &Env{Runner: f, Log: log.New(io.Discard, "", 0)}
	got := map[string]string{}
	for _, m := range ToolManagers {
		var names []string
		for _, p := range ListToolPackages(context.Background(), e, m) {
			names = append(names, p.Name+"@"+p.Version+"/"+p.Source+"/"+p.Scope)
		}
		got[m] = strings.Join(names, ",")
	}
	want := map[string]string{
		"flatpak": "org.example.App@1.0/flathub/user,org.example.Sys@2.0/flathub/system",
		"npm":     "demo-cli@1.2.3//",
		"pipx":    "demo-tool@0.4//",
		"uv":      "hf@1.0.0//,ruff@0.9.1//",
		"cargo":   "ripdemo@14.1.0//",
	}
	for m, w := range want {
		if got[m] != w {
			t.Errorf("%s: %q, várt: %q", m, got[m], w)
		}
	}
	name, args, sudo := ToolPackage{Manager: "flatpak", Name: "org.example.Sys", Source: "flathub", Scope: "system"}.InstallArgs()
	if name != "flatpak" || !sudo || strings.Join(args, " ") != "install -y --noninteractive flathub org.example.Sys" {
		t.Errorf("flatpak telepítés: %s %v %v", name, args, sudo)
	}
}
