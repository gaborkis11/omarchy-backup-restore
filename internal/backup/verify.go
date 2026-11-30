package backup

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gaborkis11/omarchy-backup-restore/internal/i18n"
	"github.com/gaborkis11/omarchy-backup-restore/internal/manifest"
	"github.com/gaborkis11/omarchy-backup-restore/internal/sys"
)

var pacmanMissingRe = regexp.MustCompile(`package '([^']+)' was not found`)

// HFAPI is the Hugging Face API base (tests point it at a local server).
func HFAPI() string {
	if u := os.Getenv("OBR_HF_API"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://huggingface.co"
}

// Verify checks that everything the backup keeps only by name can still be
// downloaded: repository and AUR packages, git remotes, GitHub releases and
// Hugging Face models. It returns one warning per problem.
func Verify(ctx context.Context, env *sys.Env, m *manifest.Manifest, selected map[string]bool) []string {
	var warns []string
	warn := func(f string, a ...any) { warns = append(warns, fmt.Sprintf(f, a...)) }

	var repo, aurMissing []string
	aurChecked := 0
	for _, p := range m.Packages {
		if p.Class != "user" || !selected["pkg:"+p.Name] {
			continue
		}
		if p.Foreign {
			aurChecked++
			if !sys.AURAvailable(ctx, env, p.Name) {
				aurMissing = append(aurMissing, p.Name)
			}
			continue
		}
		repo = append(repo, p.Name)
	}
	switch {
	case aurChecked > 1 && len(aurMissing) == aurChecked:
		// all of them at once: no network or no yay, not a real answer
		warn("%s", i18n.T("Az AUR nem érhető el (nincs hálózat vagy yay), az AUR-csomagok nem ellenőrizhetők."))
	default:
		for _, n := range aurMissing {
			warn(i18n.T("Az AUR-ban már nincs meg: %s (új gépen nem telepíthető; érdemes a programot külön menteni)."), n)
		}
	}
	if len(repo) > 0 {
		res, err := env.Run(ctx, "pacman", append([]string{"-Si"}, repo...)...)
		if err != nil {
			for _, mm := range pacmanMissingRe.FindAllStringSubmatch(string(res.Stderr), -1) {
				warn(i18n.T("A tárolókban már nincs meg: %s (új gépen nem telepíthető)."), mm[1])
			}
		}
	}
	for _, g := range m.GitProjects {
		if g.Full || g.Remote == "" || !selected[g.ItemID] {
			continue
		}
		if sys.GitRemoteHead(ctx, env, g.Remote, g.Branch) == "" {
			warn(i18n.T("A git-projekt távoli tárolója nem érhető el: %s (%s). Ha megszűnt, mentsd egészben."), g.Path, g.Remote)
		}
	}
	for _, rb := range m.Releases {
		if _, err := sys.FetchRelease(ctx, rb.Repo, ""); err != nil {
			warn(i18n.T("A GitHub-kiadás nem érhető el: %s (%v)."), rb.Repo, err)
		}
	}
	client := &http.Client{Timeout: 15 * time.Second}
	for _, md := range m.Models {
		if md.Source != "huggingface" {
			continue
		}
		kind := md.Kind + "s"
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, HFAPI()+"/api/"+kind+"/"+md.Repo, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "obr")
		resp, err := client.Do(req)
		if err != nil {
			warn(i18n.T("A Hugging Face modell nem ellenőrizhető: %s (%v)."), md.Repo, err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			warn(i18n.T("A Hugging Face modell már nincs meg: %s."), md.Repo)
		}
	}
	return warns
}
