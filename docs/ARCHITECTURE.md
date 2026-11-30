# Architecture

```
cmd/obr/                 entry point
internal/cli/            sub-commands (scan, backup, restore, list, check, prune, dest, schedule, status, undo, kit, install)
internal/tui/            Bubble Tea v2 interface (screen stack: menu → destination → … → summary)
internal/i18n/           translations: Hungarian source text is the key, en.go maps it to English (default)
internal/inventory/      survey: catalog apps, Omarchy seed diffs, replayable state, packages,
                         git projects, system, personal files, unknown data
internal/catalog/        embedded app catalog (catalog.toml) + user decisions (overrides.toml)
internal/backup/         one backup run: data snapshot + meta snapshot, report, inventory check, restore kit, retention, status
internal/restore/        restore: candidates, preflight, ordered steps, journal, undo
internal/engine/         restic/rclone wrapper, destinations (local drive, SFTP, SMB), drive list
internal/merge/          three-way merge (git merge-file), path fixups
internal/helper/         `obr helper` – the only code that runs as root (allowlist based)
internal/sys/            machine facts: paths, Omarchy version, hardware fingerprint (incl. monitors), pacman,
                         other package managers, GitHub releases, ufw rules
internal/manifest/       manifest.json (description of one backup)
internal/config/         ~/.config/obr/config.toml (destinations, schedule, retention, language), stored secrets
internal/runner/         running external commands + a recording fake for tests
test/integration/        full backup → restore round trip with real restic
```

## Data model

Every run creates two restic snapshots that share a `run-<id>` tag.

| Snapshot | Tags | Content | Notes |
|---|---|---|---|
| Data | `obr-data` | The selected home-relative paths | The backup runs from the home folder, so the snapshot tree is `/.config/…`. `restore <snap>:/ --target <new home>` therefore works for any user name. |
| Meta | `obr-meta`, `src-<host>`, `user-<user>` | `manifest.json`, `report.txt` (what is not in the backup), `seeds/` (the `/etc/skel` versions at backup time, used for three-way merges), `dconf.ini`, `system.tar` (system files collected by the root helper) | A run is complete only when its meta snapshot exists. |

The destination layout is `<destination>/omarchy-backup/`:

| Path | Content |
|---|---|
| `repo/` | The restic repository. |
| `kit/` | `obr`, `restic`, `rclone`, `restore.sh`, `install.sh`. |
| `README.txt`, `LEIRAS.txt` | Plain-text instructions in English and Hungarian. They contain no secrets. |

`obr` picks the parent snapshot itself (`--parent` = the newest `obr-data`). Restic cannot find it on its own because every run has its own tag.

**Retention.** Every backup runs with `--host obr`, so the policy (default `--keep-last 3`, config `[retention]`) counts the runs of all machines together. It is evaluated on the meta snapshots; the data snapshot of a forgotten run goes with it (`--prune`).

## Survey

- The **catalog** (`internal/catalog/catalog.toml`) describes known applications:
  - paths and excludes;
  - secret parts, shown as separate items;
  - requirements, packages and post-restore commands;
  - English labels (`label_en`, `note_en`, `secret_label_en`).
- **Seeds.** Every `/etc/skel` file is compared with the user's copy. Only modified and user-only files are backed up, grouped by folder (for example `seed:.config/hypr`).
- **Replay** covers state that is re-created rather than copied:
  - the theme, own themes (as a git URL or as files) and the font;
  - Hyprland and flag toggles, and dconf;
  - web apps (`Exec=omarchy-launch-webapp`) and other launchers.
- **Packages.** `pacman -Qe`, minus `omarchy-pkg-defaults`, the hardware pool (`omarchy-other.packages`) and the ISO pacstrap set, is what the user installed. Hardware-specific packages get a tag.
- **Git projects.** If the tree is clean and pushed (no unpushed commits on any local branch, no stash), only untracked files are backed up and the project is cloned again on restore. Otherwise the whole tree is backed up, without heavy folders.
- **Kept by name only** (`manifest.ToolPackages`, `Releases`, `Models`): flatpak, `npm -g`, `pipx`, `uv tool`, `cargo install`; catalog `[[release]]` programs (version from `--version`, the file is excluded from the data snapshot); Hugging Face cache entries `models--ORG--NAME` (repo and revision). After the backup `backup.Verify` checks that each can still be downloaded (`pacman -Si`, `yay -Si --aur`, `git ls-remote`, GitHub and Hugging Face APIs).
- **Machine-specific** (category `hardware`): every item with a hardware tag except Bluetooth, plus `monitors.lua` (its own seed item, tag `monitors`) and WirePlumber (`same-board`). `monitors` and `same-board` are *soft* tags: on other hardware the item is offered but not selected. GPU tags stay hard.
- **System:**
  - units (`*.wants` symlinks created after installation) and the user's own unit files and drop-ins in `~/.config/systemd/user` (not `*.wants`, not obr's own `obr-backup.*`);
  - linger (`/var/lib/systemd/linger/<user>`), the crontab entries (`crontab -l`), ufw rules (the `### tuple ###` lines of `/etc/ufw/user*.rules`, kept as `sys.UFWRule`), Docker container names (for the checklist only);
  - groups and `localectl` / `timedatectl` settings;
  - NetworkManager connections, Bluetooth pairings and printers;
  - `/etc` files changed after installation, except those on the deny list.
- **Other.** Every `~/.config/*`, `~/.local/share/*`, `~/.local/state/*`, `~/.local/*` and `~/.*` entry that nothing covers and that is not on the catalog's `[[skip]]` list.
- **Skip list.** `[[skip]]` entries in the catalog (path + reason) are never offered; the existing ones are measured and listed in the report.
- **Comparison.** The latest local manifest (`~/.local/state/obr/last-<destination>.json`) is used to mark new and changed items and to keep the previous selection.
- **Pending decisions.** New items in *Other* and new personal folders of `large_item_gb` (default 1 GB) or more go to `Inventory.Pending`; large folders start unselected. The TUI asks about them before the tree; `always`/`never` marks go to `overrides.toml`.

## Restore steps

Each step's state is written to `~/.local/state/obr/restore-<ts>/journal.json`, which `obr undo` uses.

1. **preflight:** `omarchy-snapshot create`, and optionally `omarchy-update-system-pkgs`.
2. **packages:** `omarchy-pkg-add` / `omarchy-pkg-aur-add`, only for packages that are missing and available; then the missing flatpak / npm / pipx / uv / cargo programs with their own manager.
3. **keyring:** stop gnome-keyring, replace the file, start it again.
4. **system:**
   - system units: `systemctl enable --now`; then `usermod -aG`, `localectl`, `timedatectl`, `hostnamectl`;
   - `sudo obr helper apply < system.tar` (allowlist; Bluetooth only onto the same adapter; an SDDM autologin file gets `User=` set to the user running the restore);
   - firewall: each saved ufw rule is re-added with `sudo ufw …` (ufw skips existing rules). Rules come from the `### tuple ###` lines of `/etc/ufw/user*.rules`; the files themselves are never restored.
5. **git:** clone, or `git pull` when the project is already there. With `Options.SavedVersion` (TUI `v`, CLI `--versions saved`) the branch is reset to the backed-up commit. `Candidates` uses `git ls-remote` to say when the remote moved on.
6. **files:**
   - items marked `replace` are moved to `undo/` first;
   - a dry run (`-vv`) lists the files that would be overwritten, and they are copied to `undo/`;
   - then `restic restore --overwrite if-changed` runs.
7. **seeds:**
   - if the default did not change, the user's version is restored;
   - otherwise `git merge-file` merges the two;
   - on a conflict the user decides, and the other version is kept as `*.obr-uj-alap-*` / `*.obr-sajat-*`;
   - a change in the JSON schema version always asks.
8. **replay:** `omarchy-theme-set`, `omarchy-font-set`, `omarchy-hyprland-toggle`, `omarchy-toggle`, `dconf load`, `omarchy-webapp-install`.
9. **recipes:** project installers, run through `tea.ExecProcess` with visible output.
10. **post:** GitHub-release programs (newest or saved release), Hugging Face models (`hf download`), then the catalog's `post_restore` commands (for example `gh auth setup-git`).
11. **migrations:** the selected Omarchy migrations run against a temporary `OMARCHY_MIGRATION_STATE`. The real markers are never touched.
12. **fixups:**
    - old home → new home, `/run/user/<uid>`, symlinks;
    - git credential helper paths;
    - `update-desktop-database`, `hyprctl reload`.
13. **services:** runs last, because it needs the restored files with fixed paths:
    - `systemctl --user daemon-reload` (own unit files and drop-ins from `~/.config/systemd/user` came back in **files**; `*.wants` links and obr's own `obr-backup.*` units are not backed up);
    - `loginctl enable-linger` (without sudo first, with sudo if polkit refuses);
    - `systemctl --user enable --now` for the user units enabled after installation;
    - crontab: only the missing entries are appended (`crontab -`), old home paths rewritten;
    - the manual checklist (Tailscale, Claude Code login, Sunshine pairing, browsers, Docker containers that are not backed up, and the user's own `restore_notes` from `config.toml`).

Before sudo asks for the password, the confirmation lists what it is needed for (`restore.RootNeeds`).

## Root helper

`sudo -n <absolute path of obr> helper <verb>`:

- `collect [--nm] [--bt MAC] [--printers] [--etc REL]...`: writes a tar stream to stdout.
- `apply …`: reads a tar stream from stdin and writes only allowlisted paths.
  - NetworkManager, Bluetooth and printer files get mode 0600 and are owned by root.
  - Bluetooth pairings are written only when `--bt-from` equals `--bt`.
- `snapshot-create` / `snapshot-delete`: a read-only btrfs snapshot of `/home` at `/home/.obr-snapshot`, used for consistent backups.

Changed `/etc` files are backed up by default (with sudo) and are not selected by default on restore. The deny list is `inventory.EtcDeny`. The helper's tests check that denied files are rejected.

## Translations

The user-facing strings are written in Hungarian in the source and wrapped in `i18n.T(...)`. Package-level errors use `i18n.Err(...)`, which translates when the error is printed. `internal/i18n/en.go` maps every string to English, and `TestEveryKeyTranslated` fails when a translation is missing or the printf verbs differ.

## Status and reminders

`backup.SaveError` / `ClearError` record the outcome of each run in `~/.local/state/obr/last-error-<destination>.json`. `backup.GetStatus` combines it with the last manifest; the main menu and `obr status [--notify]` warn when the last run failed or no backup succeeded for `remind_after_days` (default 3). `obr schedule enable` installs `obr-backup.{service,timer}` and a daily `obr-watch.{service,timer}` that runs `obr status --notify`.
