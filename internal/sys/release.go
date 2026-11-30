package sys

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// GitHubAPI is the API base (tests point it at a local server).
func GitHubAPI() string {
	if u := os.Getenv("OBR_GITHUB_API"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://api.github.com"
}

// Release is one GitHub release with its downloadable files.
type Release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var httpClient = &http.Client{Timeout: 60 * time.Second}

// FetchRelease returns the latest release of owner/name, or the one with tag.
func FetchRelease(ctx context.Context, repo, tag string) (*Release, error) {
	u := GitHubAPI() + "/repos/" + repo + "/releases/latest"
	if tag != "" {
		u = GitHubAPI() + "/repos/" + repo + "/releases/tags/" + tag
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "obr")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", repo, resp.StatusCode)
	}
	var r Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// VersionRe finds a version number in a program's --version output.
var VersionRe = regexp.MustCompile(`v?[0-9]+\.[0-9]+(\.[0-9]+)?([-+][0-9A-Za-z.]+)?`)

// SameVersion compares a tag ("v1.2.3") with a version ("1.2.3").
func SameVersion(tag, version string) bool {
	return tag != "" && version != "" && strings.TrimPrefix(tag, "v") == strings.TrimPrefix(version, "v")
}

// InstallReleaseAsset downloads the asset matching pattern from r and puts
// the program (binary: its name inside an archive) at dst with mode 0755.
func InstallReleaseAsset(ctx context.Context, r *Release, pattern, binary, dst string) error {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	var url, name string
	for _, a := range r.Assets {
		if re.MatchString(a.Name) {
			url, name = a.URL, a.Name
			break
		}
	}
	if url == "" {
		return fmt.Errorf("%s: no asset matches %q", r.Tag, pattern)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "obr")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", name, resp.StatusCode)
	}
	body := io.LimitReader(resp.Body, 512<<20)
	if strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz") {
		zr, err := gzip.NewReader(body)
		if err != nil {
			return err
		}
		tr := tar.NewReader(zr)
		for {
			h, err := tr.Next()
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("%s: %s not found in the archive", name, binary)
			}
			if err != nil {
				return err
			}
			if h.Typeflag == tar.TypeReg && path.Base(h.Name) == binary {
				return writeExecutable(dst, tr)
			}
		}
	}
	if strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".tar.xz") || strings.HasSuffix(name, ".tar.zst") {
		return fmt.Errorf("%s: unsupported archive", name)
	}
	return writeExecutable(dst, body)
}

func writeExecutable(dst string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".obr-tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
