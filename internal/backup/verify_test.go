package backup

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gaborkis11/omarchy-backup-restore/internal/manifest"
	"github.com/gaborkis11/omarchy-backup-restore/internal/runner"
	"github.com/gaborkis11/omarchy-backup-restore/internal/sys"
)

func TestVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/demo/gone") {
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("OBR_HF_API", srv.URL)
	f := &runner.Fake{}
	f.OnResult("pacman -Si", runner.Result{Stderr: []byte("error: package 'gone-pkg' was not found\n")}, &runner.ExitError{Code: 1})
	f.On("yay -Si --aur gone-aur", "", &runner.ExitError{Code: 1})
	f.On("yay -Si --aur ok-aur", "Name            : ok-aur\n", nil)
	f.On("git ls-remote https://example.invalid/gone.git", "", &runner.ExitError{Code: 128})
	f.On("git ls-remote https://example.invalid/ok.git", "abc\trefs/heads/main\n", nil)
	env := &sys.Env{Runner: f, Log: log.New(io.Discard, "", 0)}
	m := &manifest.Manifest{
		Packages: []sys.Package{{Name: "ok-pkg", Class: "user"}, {Name: "gone-pkg", Class: "user"}, {Name: "gone-aur", Class: "user", Foreign: true}, {Name: "ok-aur", Class: "user", Foreign: true}, {Name: "base", Class: "default"}},
		GitProjects: []manifest.GitProject{
			{Path: "a", Remote: "https://example.invalid/gone.git", Branch: "main", ItemID: "git:a"},
			{Path: "b", Remote: "https://example.invalid/ok.git", Branch: "main", ItemID: "git:b"},
		},
		Models: []manifest.Model{{Source: "huggingface", Repo: "demo/gone", Kind: "model"}, {Source: "huggingface", Repo: "demo/ok", Kind: "model"}},
	}
	sel := map[string]bool{"pkg:ok-pkg": true, "pkg:gone-pkg": true, "pkg:gone-aur": true, "pkg:ok-aur": true, "git:a": true, "git:b": true}
	warns := strings.Join(Verify(context.Background(), env, m, sel), "\n")
	for _, want := range []string{"gone-pkg", "gone-aur", "gone.git", "demo/gone"} {
		if !strings.Contains(warns, want) {
			t.Errorf("hiányzó figyelmeztetés: %s\n%s", want, warns)
		}
	}
	for _, bad := range []string{"ok-pkg", "ok-aur", "ok.git", "demo/ok"} {
		if strings.Contains(warns, bad) {
			t.Errorf("téves figyelmeztetés: %s\n%s", bad, warns)
		}
	}
}
