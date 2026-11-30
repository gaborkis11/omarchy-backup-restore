package sys

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
)

// ToolPackage is a program installed by a package manager other than
// pacman/AUR (flatpak, npm -g, pipx, uv tool, cargo install). Only the name
// goes into the backup; a restore installs it again.
type ToolPackage struct {
	Manager string `json:"manager"`
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Source  string `json:"source,omitempty"` // flatpak: remote (e.g. flathub)
	Scope   string `json:"scope,omitempty"`  // flatpak: user | system
}

// ToolManagers in display order.
var ToolManagers = []string{"flatpak", "npm", "pipx", "uv", "cargo"}

// ToolManagerName is the user-facing name of a manager.
func ToolManagerName(m string) string {
	switch m {
	case "npm":
		return "npm -g"
	case "uv":
		return "uv tool"
	case "cargo":
		return "cargo install"
	}
	return m
}

// ListToolPackages asks one manager for its installed programs (nil when the
// manager is missing or reports nothing).
func ListToolPackages(ctx context.Context, e *Env, manager string) []ToolPackage {
	var out []ToolPackage
	add := func(name, version, source, scope string) {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, ToolPackage{Manager: manager, Name: name, Version: strings.TrimPrefix(strings.TrimSpace(version), "v"), Source: source, Scope: scope})
		}
	}
	switch manager {
	case "flatpak":
		s, err := e.Out(ctx, "flatpak", "list", "--app", "--columns=application,origin,version,installation")
		if err != nil {
			return nil
		}
		for _, l := range strings.Split(s, "\n") {
			f := strings.Split(l, "\t")
			if len(f) >= 4 {
				add(f[0], f[2], f[1], f[3])
			}
		}
	case "npm":
		s, err := e.Out(ctx, "npm", "ls", "-g", "--depth=0", "--json")
		if err != nil && s == "" {
			return nil
		}
		var v struct {
			Dependencies map[string]struct {
				Version string `json:"version"`
			} `json:"dependencies"`
		}
		if json.Unmarshal([]byte(s), &v) != nil {
			return nil
		}
		for n, d := range v.Dependencies {
			if n != "npm" && n != "corepack" { // come with node itself
				add(n, d.Version, "", "")
			}
		}
	case "pipx":
		s, err := e.Out(ctx, "pipx", "list", "--json")
		if err != nil {
			return nil
		}
		var v struct {
			Venvs map[string]struct {
				Metadata struct {
					Main struct {
						Package string `json:"package"`
						Version string `json:"package_version"`
					} `json:"main_package"`
				} `json:"metadata"`
			} `json:"venvs"`
		}
		if json.Unmarshal([]byte(s), &v) != nil {
			return nil
		}
		for n, d := range v.Venvs {
			name := d.Metadata.Main.Package
			if name == "" {
				name = n
			}
			add(name, d.Metadata.Main.Version, "", "")
		}
	case "uv", "cargo":
		args := []string{"tool", "list"}
		if manager == "cargo" {
			args = []string{"install", "--list"}
		}
		s, err := e.Out(ctx, manager, args...)
		if err != nil {
			return nil
		}
		// "name v1.2.3" (uv) / "name v1.2.3:" (cargo); binaries are indented or "- " lines
		for _, l := range strings.Split(s, "\n") {
			if l == "" || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "-") {
				continue
			}
			f := strings.Fields(strings.TrimSuffix(strings.TrimSpace(l), ":"))
			if len(f) >= 2 && strings.HasPrefix(f[1], "v") {
				add(f[0], f[1], "", "")
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// InstallArgs is the command that installs the package again (latest version).
func (p ToolPackage) InstallArgs() (name string, args []string, sudo bool) {
	switch p.Manager {
	case "flatpak":
		args = []string{"install", "-y", "--noninteractive"}
		if p.Scope == "user" {
			args = append(args, "--user")
		} else {
			sudo = true
		}
		if p.Source != "" {
			args = append(args, p.Source)
		}
		return "flatpak", append(args, p.Name), sudo
	case "npm":
		return "npm", []string{"install", "-g", p.Name}, false
	case "pipx":
		return "pipx", []string{"install", p.Name}, false
	case "uv":
		return "uv", []string{"tool", "install", p.Name}, false
	case "cargo":
		return "cargo", []string{"install", "--locked", p.Name}, false
	}
	return "", nil, false
}
