# Unified helpers and cleanup plan

Status: working plan, 2026-12-24

This document covers the consolidation of NixRiot's desktop helper scripts into
one Go binary, removal of dead features such as voxtype, and the migration from
Crush to OpenCode as the default coding agent. It is a plan, not a record of
completed work.

## 1. Goals and principles

NixRiot currently ships a large collection of shell and Python fragments under
the Panacea tree. Most of them started as glue for a single QML button or
Hyprland bind. They work, but the split creates avoidable risk and maintenance:
PATH assumptions, shell quoting, `jq` parsing, secrets in argument lists,
predictable temporary names, and dozens of separate entry points.

The target state has one small, testable desktop helper binary:

- **One binary, one owner.** A single Go binary named `panacea` owns user-level
  desktop helper logic. The root helper stays separate as `panacea-root`.
- **Nix owns the environment.** Nix builds the binary, wraps its PATH for
  external tools, installs units, and owns service definitions. Runtime logic
  does not depend on an implicit login shell or `/usr/bin`.
- **No shell interpolation for internal logic.** Go invokes external tools with
  `exec.CommandContext` and argument arrays. `sh -c` is reserved for a real
  external shell contract, not routine dispatch.
- **Stable machine output.** Subcommands write machine-readable output to
  stdout and human errors to stderr, with meaningful exit codes. Existing QML
  contracts are preserved during migration, then tightened to JSON.
- **Secrets never enter argv.** Passwords, account numbers, and tokens cross
  stdin, a protected file, or a helper call. They are never echoed in process
  listings or debug output.
- **State has proper locations.** Runtime state belongs in
  `$XDG_RUNTIME_DIR/panacea`, cache in `$XDG_CACHE_HOME/panacea`. Do not create
  predictable files under `/tmp`.
- **No big-bang rewrite.** One domain at a time, with old scripts removed only
  after live parity is verified.
- **Privilege stays separated.** `panacea-root` remains a fixed-subcommand
  helper behind polkit. The user binary never becomes root.

## 2. Current inventory

### 2.1 Totals

There are **52 shell scripts and 8 Python files, about 6,150 lines**, spread
across four locations.

| Location | Shell | Python | Approx lines | Notes |
|---|---:|---:|---:|---|
| `panacea/panacea/scripts/` | 42 | 6 | 5,143 | main QML helper set |
| `panacea/panacea/scripts/tests/` | 0 | 1 | 52 | `test_happ_control.py` |
| `panacea/hypr/scripts/` | 6 | 0 | 609 | wallpaper and Hyprland helpers |
| `panacea/bin/` | 3 | 1 | 295 | legacy binaries and volume/brightness helpers |
| `scripts/` | 1 | 0 | 53 | `update-crush.sh` |

The most common external commands found in the scripts are `jq` (62 uses),
`nmcli` (37), `hyprctl` (24), `date` (24), `timeout` (20), `stat` (19), `python3`
(16), `systemctl` (15), `rsync`/`mount` (14 each), `mktemp` (13), `lsblk` (13),
`hyprsunset` (13), `pactl` (12), `curl` (12), `ffmpeg` (11), `wf-recorder` (9),
`udisksctl` (9), `ffprobe` (9), `ddcutil` (7), `wl-copy` (5), `reboot` (5),
`notify-send` (5), `grim` (5), `busctl` (4), `tesseract` (3), `slurp` (3),
`hypridle` (3), `gpg` (2), `cava` (2), `brightnessctl` (2), plus `umount`,
`pkexec`, `git`, `flock`, and `readlink`.

### 2.2 Shell scripts in `panacea/panacea/scripts/`

| Script | Lines | Current role | Proposed subcommand | Phase |
|---|---:|---|---|---:|
| `openmedia.sh` | 13 | Open media file/URL | `panacea media open` | 1 |
| `restart.sh` | 15 | Restart shell outside service cgroup | `panacea shell restart` | 4 |
| `capture.sh` | 17 | Key capture submap toggle | `panacea keymap capture` | 4 |
| `genlid.sh` | 20 | Render lid switch config | `panacea config lid` | 2 |
| `smart_close.sh` | 26 | Close Panacea overlay before window | `panacea smart-close` | 1 |
| `captive.sh` | 28 | Captive portal probe | `panacea captive` | 1 |
| `start.sh` | 28 | Start Quickshell session/import env | `panacea shell start` | 4 |
| `desktop_hidden.sh` | 30 | Detect desktop hidden | `panacea desktop hidden` | 1 |
| `power.sh` | 30 | Power profile get/set | `panacea power profile` | 1 |
| `lock.sh` | 32 | Launch QML lock screen | `panacea shell lock` | 4 |
| `monitors.sh` | 34 | Apply monitor config | `panacea monitors apply` | 2 |
| `browser.sh` | 41 | Browser profile list/action | `panacea browser profiles` | 3 |
| `genbinds.sh` | 45 | Render Hyprland binds Lua | `panacea config binds` | 2 |
| `genmonitors.sh` | 47 | Render monitor config | `panacea config monitors` | 2 |
| `shot.sh` | 48 | Screenshot freeze/region/save | `panacea screenshot` | 3 |
| `props.sh` | 53 | Property dump/inspection | `panacea props` | 1 |
| `genlook.sh` | 54 | Render look Lua | `panacea config look` | 2 |
| `geninput.sh` | 55 | Render keyboard input config | `panacea config input` | 2 |
| `voxtype.sh` | 64 | Voice-to-text adapter | DELETE with voxtype | 0 |
| `focusapp.sh` | 65 | Focus application window | `panacea focus-app` | 1 |
| `vault.sh` | 66 | Encrypted vault load/save/wipe | `panacea vault` | 3 |
| `weather.sh` | 71 | Current weather | `panacea weather current` | 1 |
| `sysload.sh` | 73 | CPU/memory/GPU/disk poll | `panacea sysload` | 1 |
| `nightlight.sh` | 74 | Hyprsunset night light | `panacea nightlight` | 1 |
| `genidle.sh` | 77 | Render hypridle config | `panacea config idle` | 2 |
| `themes.sh` | 77 | Wallpaper theme list | `panacea themes list` | 3 |
| `thumbs.sh` | 83 | Wallpaper thumbnails | `panacea themes thumbs` | 3 |
| `media.sh` | 86 | Media cut/metadata helper | `panacea media` | 3 |
| `locale.sh` | 87 | System locale list/get/set | `panacea locale` | 2 |
| `update.sh` | 87 | Panacea update adapter | `panacea update` | 3 |
| `personaliso.sh` | 102 | Build personal NixRiot ISO | `panacea image personal` | 4 |
| `audio_streams.sh` | 112 | Per-app audio streams | `panacea audio streams` | 1 |
| `vibrance.sh` | 112 | Hyprland vibrance control | `panacea vibrance` | 1 |
| `ocr.sh` | 113 | OCR selection/capture | `panacea ocr` | 3 |
| `bootos.sh` | 126 | Boot menu OS detection/action | `panacea bootos` | 4 |
| `agents.sh` | 147 | Agent usage summary | `panacea agents` | 3 |
| `weather_forecast.sh` | 172 | Weather forecast/cache | `panacea weather forecast` | 1 |
| `brightness.sh` | 174 | Backlight/ddc detect/get/set | `panacea brightness` | 1 |
| `record.sh` | 248 | Screen recording start/stop/pause | `panacea record` | 1 |
| `backup.sh` | 400 | Home mirror, verify, restore | `panacea backup` | 3 |
| `wifi.sh` | 445 | NetworkManager Wi-Fi control | `panacea wifi` | 3 |
| `files.sh` | 610 | File manager backend | `panacea files` | 3 |

### 2.3 Python files

| File | Lines | Current role | Proposed replacement | Phase |
|---|---:|---|---|---:|
| `battery-info.py` | 42 | Battery details and history | `panacea battery info` | 1 |
| `quick-file.py` | 59 | Non-destructive file actions | `panacea files quick` | 3 |
| `happ_control.py` | 78 | Happ tray VPN control | `panacea vpn happ` | 3 |
| `shotcrop.py` | 161 | PPM crop and PNG encode | `panacea screenshot crop` | 3 |
| `vpn.py` | 255 | NetworkManager/Mullvad VPN | `panacea vpn` | 3 |
| `browser_pw.py` | 261 | Browser saved-password inventory | `panacea browser passwords` | 3 |
| `panacea/bin/amd_s2idle.py` | 145 | AMD s2idle diagnostics | `panacea power s2idle` | 4 |
| `scripts/tests/test_happ_control.py` | 52 | Happ control test | Go test in VPN package | 3 |

`voxtype.config.toml` is an obsolete config asset and should be removed with
voxtype.

### 2.4 Shell scripts in `panacea/hypr/scripts/`

| Script | Lines | Current role | Proposed subcommand | Phase |
|---|---:|---|---|---:|
| `start_zen_bg.sh` | 17 | Start Zen static background | `panacea themes zen-bg` | 3 |
| `suspend_if_away.sh` | 27 | Skip suspend when away lock active | `panacea shell suspend-if-away` | 4 |
| `pack_workspaces.sh` | 31 | Pack workspaces | `panacea workspaces pack` | 4 |
| `switch_theme.sh` | 133 | Wallpaper/palette switch | `panacea themes switch` | 3 |
| `live_wallpaper.sh` | 151 | Live video wallpaper control | `panacea themes live` | 3 |
| `palette.sh` | 250 | Palette generation from wallpaper | `panacea themes palette` | 3 |

### 2.5 Legacy binaries and repo scripts

| File | Lines | Current role | Proposed replacement | Phase |
|---|---:|---|---|---:|
| `panacea/bin/battery_mode.sh` | 82 | Battery saver theme/mode | `panacea power battery-mode` | 4 |
| `panacea/bin/smart_brightness.sh` | 11 | Relative brightness steps | `panacea brightness smart-step` | 1 |
| `panacea/bin/smart_volume.sh` | 57 | Relative volume/mute | `panacea audio smart-step` | 1 |
| `scripts/update-crush.sh` | 53 | Bump pinned Crush tarball | DELETE with Crush removal | 0 |

## 3. Problems found

- Most logic is shell plus `jq`, which makes complex data paths hard to test and
  easy to break with quoting.
- QML constructs shell command strings such as
  `root.scriptDir + "/weather.sh \"$1\" ..."` instead of calling a typed helper.
- Several operations pass values that could become secrets or troublesome
  arguments through process lists.
- Scripts create temporary files with predictable names under `/tmp` and
  `/run/user`.
- PATH setup is inconsistent: some scripts reset PATH to `/usr/bin` and similar
  legacy locations, while NixOS binaries live under `/run/current-system/sw/bin`.
- `panacea/hypr/hyprland.conf` keeps legacy keybind lines that duplicate Lua
  definitions and can drift.
- voxtype is half-removed: config copy, keybinds, shell IPC, QML state, and UI
  strings remain although no `voxtype` package is installed.
- Crush is a custom pinned prebuilt with its own update script and Makefile
  targets, duplicating what nixpkgs already owns.
- Generated config helpers and scripts repeat settings parsing and file writes.
- The `panacea/panacea/scripts/` tree is copied wholesale into the user config,
  so dead scripts keep shipping even after their package or feature is gone.

## 4. Target architecture

### 4.1 Binary and package

Create a Go module at `tools/panacea/`:

```text
tools/panacea/
  go.mod
  cmd/panacea/main.go
  internal/
    app/          command dispatch, output helpers, exit codes
    settings/     settings.json schema loading and atomic writes
    execx/        external command wrappers with timeouts and clean env
    runtime/      XDG runtime/cache paths and locks
    weather/      Open-Meteo ECMWF current and forecast
    record/       wf-recorder state, audio mixing, geometry
    sysload/      /proc, hwmon, GPU, disk
    screenshot/   freeze frame, crop, PNG encoding
    config/       Lua/conf renderers for Hyprland/Panacea
    audio/        PipeWire/PulseAudio helpers
    brightness/   backlight and ddcutil
    power/        power profiles and battery helpers
    vpn/          NetworkManager and Mullvad adapters
    wifi/         NetworkManager Wi-Fi helpers
    files/        file actions and metadata
    backup/       mirror, verify, restore
    themes/       wallpapers, palette, live wallpaper
    agents/       coding-agent usage summary
    update/       update adapter
    vault/        GPG symmetric vault
```

Package it with `buildGoModule` (or `stdenv.mkDerivation` if the module stays
external-dependency free), `CGO_ENABLED=0`, and `-ldflags="-s -w"` for a small
static binary. The Go toolchain exists only in the build closure; runtime has
no Go, Python, `jq`, or bash interpreter dependency from this binary.

Wrap the binary with the external tools it actually invokes:

```nix
makeWrapper ${panacea}/bin/panacea $out/bin/panacea \
  --prefix PATH : ${lib.makeBinPath [
    hyprland hyprctl hyprpaper hyprsunset hypridle
    pipewire pulseaudio wireplumber
    networkmanager wpa_supplicant mullvad
    wf-recorder grim slurp ffmpeg
    wl-clipboard libnotify tesseract
    coreutils util-linux jq
  ]}
```

Exact package list is trimmed per command later so the wrapper stays honest.

### 4.2 CLI contract

Use grouped subcommands:

```text
panacea weather current
panacea weather forecast
panacea record start|stop|pause|status|mics
panacea sysload
panacea audio list|streams|smart-step|mute
panacea brightness detect|get|set|smart-step
panacea power profile|battery-info|battery-mode
panacea nightlight on|off|get
panacea vibrance get|set
panacea screenshot [--freeze|--crop|--clipboard]
panacea config binds|idle|input|lid|look|monitors|locale
panacea wifi status|scan|connect|disconnect|forget
panacea vpn list|status|toggle|geo|mullvad-info|mullvad-relays|next-relay|happ
panacea files ...
panacea backup mirror|verify|restore
panacea themes list|thumbs|switch|palette|live|zen-bg
panacea agents
panacea update check|apply
panacea shell start|restart|lock|suspend-if-away
panacea bootos
panacea image personal
```

Rules:

- Preserve existing stdout formats while callers are still being migrated.
  Weather, VPN, and agents output are consumed by QML JSON/key-value parsers.
- Put errors on stderr and return non-zero for real failures. Do not print
  `err=...` with exit 0 unless an existing QML contract requires it; migrate
  those callers deliberately.
- Accept settings via direct file reads, not shell expansion. Environment
  overrides use a small explicit prefix, for example `PANACEA_CONFIG_DIR`.
- Log with a consistent prefix only when requested; normal commands stay quiet.
- All commands have a context timeout and never leave orphan processes.
- Use JSON for new consumers. Convert QML consumers domain by domain rather
  than maintaining two output dialects forever.

### 4.3 State, cache, and secrets

- Runtime state: `$XDG_RUNTIME_DIR/panacea/<domain>.json`. Fall back to a
  per-user directory with mode 0700, never `/tmp/panacea`.
- Cache: `$XDG_CACHE_HOME/panacea/`. Weather cache gets a hash-based filename
  including units and language, never a raw city string.
- File writes are atomic: write a sibling temporary file, set mode, rename.
- Read secrets from settings or stdin; never include them in argv, logs, or
  notifications.
- Existing `settings.json` keys remain readable; migrations write through the
  same Go settings loader and preserve unknown keys.

### 4.4 Call sites

QML should not build shell command lines. Add one shell property pointing at the
helper, for example `root.helper = "/run/current-system/sw/bin/panacea"`, and
call `[root.helper, "weather", "current", ...]`. Hyprland binds call the binary
with explicit subcommands. Systemd units reference the absolute store path.

`panacea-root` remains a separate root-owned executable with fixed subcommands
and the existing polkit path.

## 5. Migration phases

Each phase ends with a live parity check and a grep proving old call sites are
gone. Delete a script only after its replacement has passed.

### Phase 0: scaffold and dead-code removal

- Create Go module, Nix package, wrapper PATH, version flag, and `go test ./...`.
- Remove voxtype completely (see section 6).
- Remove legacy duplicate binds from `panacea/hypr/hyprland.conf` after
  verifying `hyprland.lua`/Lua keybindings are the live source.

Exit criteria: binary builds, `panacea --version` works, no voxtype references,
shell starts with unchanged bindings.

### Phase 1: small hot tools

Migrate `sysload`, `weather`, `weather_forecast`, `record`, `audio_streams`,
`brightness`, `smart_brightness`, `power`, `nightlight`, `vibrance`, `props`,
`captive`, `desktop_hidden`, `focusapp`, `smart_close`, `media`,
`openmedia`, `battery-info`, `thumbs`.

Exit criteria: all QML callers invoke `panacea`; old files deleted; weather
shows Overcast for the high cloud test; record Full Screen and Selection work;
volume and brightness keys work; CPU polling has no shell process churn.

### Phase 2: config renderers

Migrate `genbinds`, `genidle`, `geninput`, `genlid`, `genlook`,
`genmonitors`, `monitors`, and `locale` into `panacea config` / `panacea locale`
with Go templates or direct string builders. Remove `jq` from these paths.

Exit criteria: generated Lua/Hyprland files are byte-identical to current
output for the same settings; Settings changes apply live; no `jq` calls remain
in config generation.

### Phase 3: large domains and Python ports

Migrate `vpn.py`, `happ_control.py`, `shotcrop.py` and `shot.sh`,
`quick-file.py`, `browser_pw.py`, `browser.sh`, `wifi.sh`, `files.sh`,
`backup.sh`, `vault.sh`, `ocr.sh`, `agents.sh`, `update.sh`, and the
`panacea/hypr/scripts/` wallpaper/palette group.

Exit criteria: one Go package per domain with unit tests; existing tests ported
to `go test`; VPN, Wi-Fi, file manager, backup, vault, screenshot, OCR and
wallpaper flows verified live; Python files removed.

### Phase 4: lifecycle and privileged boundaries

Migrate `start.sh`, `restart.sh`, `lock.sh`, `bootos.sh`, `personaliso.sh`,
`update-crush.sh` (delete with Crush), `battery_mode.sh`,
`smart_volume.sh`, `amd_s2idle.py`.

Exit criteria: systemd user unit starts shell through `panacea shell start`;
restart helper still escapes the shell cgroup cleanly; personal ISO and boot
menu workflows verified; no shell scripts left in shipped config for these
domains.

### Phase 5: delete the script tree

- Stop copying `panacea/panacea/scripts/` in `home/panacea.nix`; keep only QML,
  assets, and config templates that are actually runtime data.
- Remove `root.scriptDir` call patterns and script-specific PATH defaults.
- Remove `python3` from the shell runtime closure if nothing else needs it.
- Remove `jq` from shell runtime where Go owns parsing.
- Update README, `docs/Internals.md`, tests, and release notes.

Exit criteria: repo has no desktop logic shell scripts left; only Nix,
systemd, small QML helpers, and `panacea-root` remain.

## 6. Voxtype removal

Voxtype is dead wiring. Remove:

- `panacea/panacea/scripts/voxtype.sh`
- `panacea/panacea/scripts/voxtype.config.toml`
- `home/panacea.nix` activation that copies `config.toml` to
  `~/.config/voxtype/config.toml`
- `panacea/hypr/lua/keybindings.lua` Right Alt voice binds and the
  `voxDictate` override handling
- `panacea/hypr/hyprland.conf` legacy `voxtype.sh` bind lines
- `shell.qml` `voxState`, `voxActive`, `voxGuard`, `voxCapsule`, and IPC
  `voxListening`/`voxTranscribing`/`voxDone`/`voxUnavailable`
- `SetKeys.qml` `voxDictate` row and `shell.qml` `defaultBinds.voxDictate`
- `Translations.qml` voxtype strings and `SetUpdate.qml` voice-model status text
- README/Keybindings rows mentioning Right Alt voice to text
- `panacea/LOCAL-CHANGES.md` references if the file is kept

Verification: `rg -i voxtype` returns nothing in active code; Right Alt has no
bound action; shell starts with no QML errors; existing settings entries for
`voxDictate` are ignored harmlessly.

## 7. Crush to OpenCode migration

### 7.1 Current Crush wiring

Crush is touched in:

- Package and modules: `modules/pkgs/crush.nix`, `home/crush.nix`,
  `modules/apps/editors.nix`, `modules/nixriot.nix`,
  `hosts/installed/default.nix`, `modules/features.nix`, `SetInstalls.qml`
- Launcher and binds: `home/launcher.nix`, `panacea/hypr/lua/programs.lua`,
  `keybindings.lua`, `SetKeys.qml`, `shell.qml` defaults, `settings.json`
- Update machinery: `Makefile`, `scripts/update-crush.sh`, release targets
- Usage/docs: `agents.sh`, README, `docs/Design.md`, `docs/Internals.md`,
  `CHANGELOG.md`

### 7.2 Target state

- Add `panacea` package's coding-agent slot as `nixriot.opencode`, installed by
  default on installed hosts like Crush was.
- Use nixpkgs `opencode` by default (cached, source-built, no custom pin
  script). If a newer upstream version becomes essential, pin the upstream
  flake in one explicit input and document the tradeoff; do not reintroduce a
  hand-written download bump script.
- Remove `modules/pkgs/crush.nix`, `home/crush.nix`, the custom Crush option,
  `scripts/update-crush.sh`, and all `make crush` hooks.
- Replace launcher desktop entry `applications/crush.desktop` with an OpenCode
  entry; keep the default coding-agent shortcut under `SUPER + C` initially so
  muscle memory survives, with bind id renamed `opencode` and migration from
  old `crush` settings where practical.
- Update `programs.lua` (`programs.opencode = "foot -e opencode"`), `SetKeys`,
  `defaultBinds`, and `settings.json`.
- Replace the `crush` feature key with `opencode` in `modules/features.nix`,
  `SetInstalls.qml`, and host defaults. Decide migration policy for old
  `features.nix` files containing `crush = true` and old `settings.json`
  `bind_crush`: map them once or leave ignored; document the choice.
- Update `agents.sh` so OpenCode is the default coding-agent entry and remove
  Crush-specific usage handling unless Crush is still installed as a third
  party package.
- Update README, `docs/Design.md`, `docs/Internals.md`, release voice ledger if
  a Crush line is retired, and changelog notes.

Verification: fresh install has `opencode` and no `crush`; Installs lists
OpenCode and removes Crush; `SUPER + C` launches OpenCode; launcher entry
appears; `make ship`/`make release` no longer call Crush updater; docs have no
stale default claims.

## 8. Other cleanup targets

- Keep `panacea-root` separate and audit its remaining fixed subcommands.
- Remove the legacy `weatherKey` scrub from `personaliso.sh` only after
  documenting that old settings files may still contain the key; keeping the
  scrub as legacy privacy hygiene is acceptable.
- Remove stale generated bind/config files from shipped config if they are
  always regenerated.
- Consolidate duplicate helpers such as relative volume/brightness stepping
  and PATH bootstrapping into `internal/`.
- Replace remaining Python-only tests with Go tests under the corresponding
  `internal/` package.
- Once `panacea` binary exists, delete `panacea/panacea/scripts/__pycache__`
  tracking noise and any unused test assets.

## 9. Risks and non-goals

- Do not rewrite everything in one commit. Each migrated command needs a
  before/after live check.
- Do not merge `panacea-root` into the user binary.
- Do not hide privileged operations behind a user helper; keep polkit and
  systemd boundaries explicit.
- External tools remain external. The Go binary orchestrates audio, networking,
  recording, OCR, and Hyprland rather than reimplementing them.
- Go is not heavy at runtime: expect a stripped static binary in the single
  digit megabytes, with the Go toolchain only in build closure. Revisit Rust
  only if binary size becomes a measured problem.
- Preserve user data: settings, alarms, vault, backups, wallpapers, and update
  state must survive every migration.

## 10. Open decisions and tracking

- [ ] Confirm helper binary name: `panacea` versus `nixriot-helper`.
- [ ] Confirm whether old `crush` feature/key settings are mapped or ignored.
- [ ] Confirm OpenCode source: nixpkgs `opencode` default; upstream pin only if
      version lag becomes blocking.
- [ ] Confirm `SUPER + C` remains the OpenCode binding.
- [ ] Remove voxtype wiring in Phase 0.
- [ ] Add `tools/panacea` scaffold and Nix package.
- [ ] Migrate Phase 1 domains.
- [ ] Migrate Phase 2 config renderers.
- [ ] Migrate Phase 3 domains and Python ports.
- [ ] Migrate Phase 4 lifecycle scripts.
- [ ] Delete script tree and update README/Internals.
