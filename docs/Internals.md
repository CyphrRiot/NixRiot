# NixRiot internals

Maintainer and agent notes. The user-facing manual is `../README.md`; the
project history and parity table are in `Design.md`. This file is the durable
record of how the system works and why, so it survives a clone.

Last updated: 2026-11-24.

## Decisions, and why

1. **NixOS, not Arch or CachyOS.** Reproducibility and supply-chain
   defensibility are the point. The README intro carries the history.
2. **Panacea is carried in-repo, not a flake input.** First-party copies under
   `panacea/`, no sync tooling. Every deliberate change from upstream goes in
   `panacea/LOCAL-CHANGES.md`. Upstream work is **ported by hand, never merged**:
   our copy is a translated one, so a merge would conflict across roughly 194
   files and hand the Russian comments back. `panacea/UPSTREAM` records the
   reviewed revision and moves only once a revision has been read, so nothing is
   reviewed twice and skipped work stays visible in *Not yet changed*.
   Panacea tracks Hyprland and Quickshell closely, and nixpkgs unstable carries
   the pair it was written against. Do not pair a stable nixpkgs with an
   unstable Panacea without testing the two together; pin a newer nixpkgs or
   override the package instead.
3. **One flake, with the machine's files inside it.** The installer writes
   `hosts/installed/local.nix` (username, plus any `nixriot` overrides) and
   generates `hosts/installed/hardware-configuration.nix`. Updates preserve
   exactly those two files. A separate per-machine flake was tried and reverted:
   it broke installs and bought nothing.
4. **The live image is an installer, not a desktop.** tty1 autologins as `nixos`
   and runs the installer; the serial console (ttyS0) gives a plain shell. The
   installer runs **only on tty1**; `iso/configuration.nix` guards on `$(tty)`.
   Without that guard every getty runs a copy, and two installers can both reach
   the target disk.
5. **Network is required.** The image is a netinstall: flake inputs plus a
   pre-seed list ship inside it, everything else comes from `cache.nixos.org`.
   There is no offline image. The installer will not touch a disk until
   `cache.nixos.org` answers, and it offers `nmtui` when it does not.
6. **The pre-seed list is about distribution size, not install speed.** The ISO
   must stay under GitHub's 2 GiB per-asset limit. Pre-seeding trades a download
   for an xz-decompress plus a copy, so it does not obviously speed up an
   install, and for our own derivations it trades a build for a copy.
7. **UEFI only.** systemd-boot, Secure Boot off. BIOS is not supported.
8. **No greeter.** `nixriot.autologin` logs the user in; the lock screen is the
   gate. SDDM theme work was dropped for this reason.
9. **Music is Gapless (binary `g4music`) and mpv-music/play-music.** The pill
   reads MPRIS and nothing else; `mpd` speaks no MPRIS, so `mpd`/`rmpc` were
   removed. Images open in the pill's own viewer (`panacea-media.desktop`),
   video in `mpv` with `mpvScripts.mpris` and uosc; audio MIME types are left
   unset so Gapless wins from its own desktop entry. Media Player uses the
   "Media Player" desktop entry shadowing mpv's upstream one.
10. **Mullvad ships with its CLI.** The pill's VPN panel (`nixriot vpn`)
    reports NetworkManager profiles and detects tunnel interfaces (`wg*`,
    `tun*`, names starting with `mullvad`, ...), controls Mullvad directly,
    and lists other clients for launching.
11. **Lock and the password vault need PAM `swaylock`.**
    `security.pam.services.swaylock` is set in `modules/desktop/panacea.nix`;
    `lock.qml` and `shell.qml` both use `PamContext { config: "swaylock" }`.
12. **No default password, no default username.** The installer asks for both.
13. **GlyphRiot is installed by default** and can be disabled with
    `nixriot.crypto.glyphriot = false;`. Fingerprint is first-class and
    runtime-gated since 4.24: `fprintd` runs on desktops, the reader page is
    hidden until detected, and the PAM gate reads the marker and lid. Legacy
    `nixriot.fingerprint.{enable,pam,tod}` remain for non-desktop/TOD hosts
    (`pam` is superseded by the runtime marker).
14. **Zed is not installed.** If it is wanted, it is a one-line option plus a
    writable `~/.config/zed/settings.json` so Panacea's `palette.sh` can theme
    it. Helix and OpenCode are the defaults.
15. **The screen locks itself after fifteen minutes idle.** Upstream Panacea
    ships a manual lock only; this is OpenRiot's behaviour restored
    (`xautolock -time 10`), raised to 15 minutes.
    `panacea/hypr/hypridle.conf` locks through `nixriot shell lock` at
    900s, `hypr/lua/autostart.lua` starts `hypridle`, and Coffee mode still
    wins: it holds a `systemd-inhibit` for `idle`, which hypridle honours at
    its default `ignore_systemd_inhibit`.
    Display-off is deliberately absent: Hyprland 0.56 replaced the `dpms`
    dispatcher with Lua `hl.dpms`, so there is no version-independent command.
16. **Closing the lid is logind's business.** NixRiot does not bind the lid
    switch at all: upstream bound it to a lock, which locked a machine that was
    still in use on an external display. logind's own rule does what is wanted:
    more than one connected display counts as docked and
    `HandleLidSwitchDocked` is `ignore`, so a clamshell lid does not suspend,
    and `modules/nixriot.nix` states the three values explicitly so a logind
    default change cannot alter it. The lock happens on the way into suspend,
    from hypridle's `before_sleep_cmd`.
17. **Night light is a hyprsunset toggle, off by default.** Ported from upstream
    `2d68047`. `nixriot nightlight` (`source/nightlight`) owns the filter
    (`on [K]`, `off` -> `identity`, `status`, `reapply` after sleep, 4000K like
    OpenRiot); `shell.qml` owns the state, the
    schedule and the settings; `SetDisplay.qml` and `ControlsView.qml` expose
    it, and `SUPER+N` toggles it. The daemon starts bare at 6000K
    (`hypr/hyprsunset.conf`) instead of being forced to 5000K at boot, so the
    screen is neutral until you ask. `hyprsunset` applies the filter through
    CTM, so screenshots and recordings carry it.
18. **Fingerprint is implemented as a runtime feature (4.24+); the design below
    is the original decision and remains the rationale.** `services.fprintd`
    runs on desktops, `pam_exec` gate (shell builtins only) sits before
    `pam_fprintd` on login/sudo/polkit-1/sddm/swaylock, marker
    `/var/lib/nixriot/fingerprint-auth` is toggled by `panacea-root fingerprint
    on|off`, and **Settings → Security → Fingerprint** (last tab) appears only
    when a reader is detected. Old `nixriot.fingerprint.{enable,pam,tod}`
    options stay for non-desktop/TOD hosts. The original Omarchy-inspired plan:
    - Detect the reader from sysfs, before fprintd exists. Match USB vendor IDs
      (`27c6` Goodix, `138a` Validity, `06cb` Synaptics, `08ff` AuthenTec,
      `1c7a` EgisTec, `147e` Upek) plus a vendor-independent product string
      (`*fingerprint*`, `*biometric*`, `elan:arm-m4`, `fpc *`). Reject a vendor
      match when a kernel driver is bound to any of the device's interfaces:
      libfprint drives readers from userspace, so a bound driver means the
      vendor ID is shared with a webcam bridge or a touchpad. `usbfs` is the
      exception, since libusb claims an interface through it. Elan and STMicro
      are left out of the vendor list on purpose for the same reason.
    - Invite once, by notification, when a reader is present and nothing is
      enrolled.
    - Leave PAM to nixpkgs, which installs `pam_fprintd` with
      `control = "sufficient"` and exposes `security.pam.services.<name>.fprintAuth`.
    - Add the gate. With PAM on and the lid shut the reader is unreachable, so
      `pam_fprintd` waits for a finger that cannot arrive and only then falls
      through to the password. Omarchy puts
      `auth [success=1 default=ignore] pam_exec.so quiet
      /usr/bin/omarchy-hw-laptop-closed` immediately before it, which skips
      exactly that one rule; its helper reads `/proc/acpi/button/lid/*/state`
      and falls back to the `SW_LID` bit in `/sys/class/input/*/capabilities/sw`.
      **nixpkgs has no equivalent**, so anything that turns `fprintAuth` on must
      carry the gate itself. `security.pam.services.<name>.rules` and its
      per-rule `order` are how to place it without editing PAM files.
19. **Panacea's config is refreshed on every rebuild.** It used to be copied only
    when `~/.config/<tree>` was absent, which meant a fix under `panacea/` (a
    keybinding, a cursor, a script) reached a fresh install and nobody else. An
    upgrade rebuilt the system and left the desktop alone. `home/panacea.nix`
    now rsyncs each tree with `--delete` on every activation, so upgrading does
    what it says. What is not ours to ship is excluded: `hypr/custom/` (the
    override layer Panacea sources last, and where a user's own changes belong),
    `settings.json`, `clipboard_pins.json` and `.whatsnew` under `panacea/`, and
    `wallpaper.conf` and `hyprpaper.conf`, which `nixriot themes` writes as the
    wallpaper state. `foot/` and `fastfetch/` are refreshed whole because
    `palette.sh` regenerates their theming later in the same activation. rsync is
    called by store path so activation does not depend on PATH.
20. **Crypto holdings are not displayed yet.** OpenRiot's `~/.config/crypto.toml`
    held coins, amounts and an optional API key, and its polybar module showed
    prices from CoinGecko when that file existed, refreshing on click. NixRiot
    ships the wallets but nothing reads holdings, so the feature was lost in the
    port. It maps onto the pill as it stands: a `scripts/crypto.sh` that parses
    the file and prints JSON, a `Process` in `shell.qml` polling it the way the
    weather widget polls `nixriot weather`, one glyph and the total in the collapsed
    pill shown only when the file exists, and a page listing each holding that
    opens when that glyph is clicked. The file stays the user's: never shipped,
    never in the ISO, and back in `.gitignore` with a comment explaining why.
21. **`hl.get_monitors()` returns userdata, not tables.** The monitor objects
    cannot be walked with `pairs()`, so every key has to be probed by name. The
    refresh rate is `refresh_rate` (snake_case), not `refreshRate`; the same
    value also sits at `mode.refresh_rate`. `lua/monitors.lua` compares the live
    mode against the saved one so it does not re-apply a mode that is already
    set, and a wrong field name makes that comparison silently fail: every load
    then looks like a change and forces a modeset, which is the black frame at
    the end of every update.
22. **The vault store is authenticated.** `nixriot vault` writes
    `~/.local/share/panacea/vault.enc` with GPG symmetric AES-256, so the MDC
    rejects a modified file instead of decrypting attacker-chosen JSON. The
    password arrives through a 600-mode temp file (`--passphrase-file`), never
    argv, and `--batch --no-tty --pinentry-mode loopback` keeps GPG away from
    pinentry and the agent; that last part regressed in the past, so
    `make test-vault` puts a failing `pinentry` first in `PATH` and fails if it
    is ever invoked. Stores written by older releases are still read through the
    old `openssl enc` path and are rewritten as GPG on the next save.

## Verified package facts

Checked against nixpkgs. Do not re-add removed packages, and use these names.

| Package | Status |
|---|---|
| `lollypop` | present, 1.4.40; MPRIS; the music app |
| `mpvScripts.mpris` | present (mpv-mpris 1.3); makes video appear in the pill |
| `zed-editor` | present, 1.27.0; not installed. There is no `zed` package |
| `mpd`, `rmpc` | present, but removed from the system (no MPRIS) |
| `kora-icon-theme` | present; pulls `breeze-icons.dev` and Qt dev outputs |
| `mullvad` / `mullvad-vpn` | the CLI+daemon, and the Electron GUI |
| `intel-npu-driver`, `level-zero` | present; `nixriot.npu` wires them up |
| `kate` | **not shipped**: use `kdePackages.kate` if ever readded |
| `noto-fonts-cjk` | **split**: `noto-fonts-cjk-sans`, `noto-fonts-cjk-serif` |
| `noto-fonts-emoji` | **renamed**: `noto-fonts-color-emoji` |
| `noto-fonts-extra` | **gone**: use `noto-fonts-lgc-plus` |
| `gnome-disks` | **renamed**: `gnome-disk-utility` |
| `opencode` | present, 2.5.1, MIT |
| `gurk-rs` | present, 0.10.2; the `signal` alias, no launcher entry |
| `quickshell` | present, 0.3.2 |
| `zeroad`, `frozen-bubble` | **removed from nixpkgs** |

## Installer

- `installer/default.nix` builds the `nixriot-install` script. Run it with
  `sudo nixriot-install`.
- Prompt order: username, hostname, password, network, disk, `ERASE`, LUKS
  twice, install,
  reboot. It creates a 512M ESP labeled `BOOT` and the rest as LUKS2 `nixos`,
  `mkfs.ext4` on the mapped volume, and mounts the ESP with
  `fmask=0077,dmask=0077`.
- The passphrase is captured once into a temp keyfile and reused for
  `luksFormat` and `open`, so there are two prompts, not three. The account
  password is collected up front and applied at the end with `chpasswd`.
- It copies `/etc/nixriot` to `/mnt/etc/nixriot`, runs `nixos-generate-config
  --root /mnt --dir /mnt/etc/nixriot/hosts/installed`, writes `local.nix`, and
  runs `nixos-install --root /mnt --flake /mnt/etc/nixriot#installed`.
- Everything is teed to `/tmp/nixriot-install.log` **in the guest**. When an
  install looks stuck, read that file over the serial console before guessing.
- Environment: `NIXRIOT_USER`, `NIXRIOT_HOSTNAME`, `NIXRIOT_DISK`,
  `NIXRIOT_PASSPHRASE`, `NIXRIOT_PASSWORD`, `NIXRIOT_FLAKE`, `NIXRIOT_OFFLINE`,
  `NIXRIOT_REBOOT`. Setting `NIXRIOT_DISK` makes the whole run unattended;
  `NIXRIOT_HOSTNAME` falls back to `nixriot`.

## Update path

- `modules/update.nix` installs `nixriot-update` and two systemd units.
- `nixriot-update-check.timer`: `OnBootSec=5min`, `OnUnitActiveSec=4h`,
  `RandomizedDelaySec=10min`, `Persistent=false`. It compares
  `/etc/nixriot/VERSION` with `VERSION` on main, takes the one-line subject from
  the matching changelog section, and writes `/var/lib/nixriot/status.json`. It
  fails soft.
- **`VERSION` is the trigger, not the commit.** A commit pushed to main without
  a version bump is invisible: the check sees the same version and reports
  nothing. `make bump` exists for that, committing a new `VERSION`, its notes and
  the tag, without building an ISO or creating a release. The tag marks the
  version and the release marks the artifact, so `make release` afterwards
  publishes that same version instead of bumping past it. A hand-run
  `nixriot-update apply` fetches main at HEAD whatever the version, which is how
  unreleased work gets onto a machine during testing; it needs
  `NIXRIOT_VERIFY=0`, because HEAD carries no signature.
- `nixriot-update.service` is a privileged oneshot, startable by `wheel` through
  a polkit rule. `apply`:
  - clones upstream into a temp dir,
  - verifies the release tag `v<version>` against `allowed_signers`, taken from
    the tree that is running, and checks that tag out; `main` is only a pointer,
  - `rsync -a --delete` into `/etc/nixriot`, **excluding
    `hosts/installed/local.nix` and `hosts/installed/hardware-configuration.nix`**,
  - writes the new revision to `/etc/nixriot-revision`,
  - `nixos-rebuild switch --flake /etc/nixriot#installed`,
  - writes `/var/lib/nixriot/release-notes.txt` from the changelog sections
    above the installed version, falling back to `git log` subjects only if the
    changelog is unreadable or the old version is unknown.
- A failed check exits before anything is copied, so the machine keeps the tree
  it is running. `sudo env NIXRIOT_VERIFY=0 nixriot-update apply` skips the
  signature, for putting unreleased work on a machine during testing. Upgrades
  from releases older than signing need no special step: the updater that runs is
  the one already on the machine, and the key arrives with the tree that
  introduces verification.
- `/etc/nixriot-revision` is a real file, written by the installer and the
  updater. It is not derived from the flake: the machine's tree is evaluated as
  a path input, which has no `self.rev`. On the ISO,
  `environment.etc."nixriot-image-revision"` carries the build-time revision and
  the installer copies it into place.
- `nixriot update check|apply` is the adapter between Panacea's update UI and
  `nixriot-update`: `check` fetches VERSION and the changelog directly, and
  `apply` starts the service and reports its progress.

## Releases

- `VERSION` is the single source of truth: two parts, `5.0`, `5.01`, `5.02`,
  continuing through `5.10`, then a deliberate `6.0`. Minor is the normal
  release, major is deliberate, and there is no patch level. After a major
  release, the minor is padded to two digits so `5.01` cannot be confused with
  `5.10`.
- `CHANGELOG.md` holds short hand-written notes, newest first, one `## <version>`
  heading per release matching `VERSION`. Work in progress goes under
  `## Unreleased`.
- The installed system reads its own copies, `/etc/nixriot/VERSION` and
  `/etc/nixriot/CHANGELOG.md`, so no stamp file is involved: an update replaces
  both files with the tree.
- `nixriot-update check` fetches both from
  `raw.githubusercontent.com/<repo>/main` and compares the versions. It does not
  use the GitHub API, so there is no rate limit and no commit-hash comparison. A
  commit that does not bump `VERSION` is not offered to anyone.
- `status.json` keeps its shape, so the pill shows `5.0 -> 5.01`: `installed`
  and `available` carry versions, and `subject` is the first bullet of the new
  version's entry.
- The notes a machine shows are the changelog sections *above* its own version,
  sliced by `nixriot-update apply` and written to
  `/var/lib/nixriot/release-notes.txt`. The shell reads that file and tracks
  what it has shown in `~/.config/panacea/.whatsnew-seen`, so a reload mid-update
  cannot lose the notes. If the changelog is missing or the installed version
  is unknown, the notes fall back to commit subjects from the clone.
- Release tags are signed, with `git tag -s` and `gpg.format=ssh`, so the key is
  an SSH one and no GPG or agent is involved. `make` uses `SIGNKEY`, which
  defaults to `~/.ssh/nixriot.pub`. `allowed_signers` in the tree holds the
  matching public key, and its principal is a label: git authorises by key only.
- Publishing (bump, guards, editor prompt, tag, ISO build, `SHA256SUMS`,
  `gh release create`) is `make release` and `make publish`. The mechanics and
  the rules are in `AGENTS.md` under Releasing.

### Making a release

1. `make update` refreshes `flake.lock` to the newest nixpkgs and commits it.
2. `make local` builds and activates the working tree on this machine, using a
   candidate copy in `/tmp` with the machine's own files overlaid, and you test
   it.
3. `make ship` bumps `VERSION`, commits, tags, and pushes `main` and the tag.
   No ISO. `make bump` is the same without the push.
4. `make release` builds the ISO and publishes the GitHub release. Run it after
   `ship`, or on its own for everything. On an already-tagged version it
   resumes by publishing instead of bumping.

`make publish` re-runs only the ISO build and upload.

## Root helper

- `modules/desktop/panacea-root.nix` builds `panacea-root` and `bootos.sh`
  into one package and puts it in `systemPackages`, so the helper is
  root-owned, in the store, and reachable at
  `/run/current-system/sw/bin/panacea-root`. Nothing privileged runs from
  `$HOME` any more.
- The same module generates the polkit action `org.panacea.root` with
  `exec.path` set to the helper's store path, and `shell.qml` resolves the
  `sw/bin` symlink with `readlink -f` before calling `pkexec`, so the program
  path and the annotate always agree whichever way polkit compares them.
- `panacea-root` derives `LIB` from its own path instead of the hardcoded
  `/usr/local/lib/panacea`, so one file serves both this system and upstream.
- Locale setting goes through `panacea-root` to the packaged
  `nixriot locale set`; on NixOS `/etc/locale.conf` is a store symlink and
  `locale-gen` does not exist, so system-locale changes remain limited to
  locales already available, while the shell language setting is independent.

## Testing in QEMU

```
qemu-system-x86_64 -enable-kvm -machine q35 -cpu host -smp 4 -m 8G \
  -drive if=pflash,format=raw,readonly=on,file=<OVMF_CODE.fd> \
  -drive if=pflash,format=raw,file=<copy of OVMF_VARS.fd> \
  -vga std -display gtk \
  -chardev socket,id=ser,path=<vm>/serial,server=on,wait=off,logfile=<vm>/serial.log \
  -serial chardev:ser \
  -cdrom result/iso/NixRiot.iso -boot order=d,menu=on \
  -drive file=<vm>/disk.qcow2,if=virtio,format=qcow2 \
  -netdev user,id=n0 -device virtio-net-pci,netdev=n0
```

- Run the window under XWayland: `GDK_BACKEND=x11` with `-display gtk`. On
  native Wayland the gtk client repaints only when it gains or loses focus, so
  typing looks dead until you flick focus away and back; under X11 it repaints on
  every keystroke. The window class tells you which you got: `qemu` is the
  native Wayland client, `Qemu-system-x86_64` is the X11 one. `gtk,gl=on` fails
  outright (`GtkGLArea console lacks DMABUF support`). `-display sdl` is worse
  than either: it produced no host window at all, and the guest ran headless
  with nothing on screen to say so.
- The gtk window often comes up smaller than the guest's console, so text runs
  off the right edge and looks like a broken install. `View -> Zoom to Fit` in
  the window scales it; the setting is not remembered between runs.
- Copy `OVMF_VARS.fd` out of the store before use and `chmod u+w` the copy: the
  store's copy is read-only, and QEMU exits with `Permission denied` on it.
- Keep VM files under `~/vms`, never `/tmp`: `/tmp` is tmpfs, and a qcow2 there
  consumes RAM until the backing store fails with EIO inside the guest.
- `cache=unsafe` and a fresh qcow2 per run make installs noticeably faster.
- The serial console is a `bash` shell (ttyS0); the installer runs on tty1. Use
  it to read the guest's install log:
  `printf 'cat /tmp/nixriot-install.log\n' | socat -u - UNIX-CONNECT:<serial socket>`
  Pace the input: the guest's tty drops bytes if the command arrives too fast.

## Known risks

- Panacea tracks Hyprland and Quickshell closely. nixpkgs carries Quickshell
  0.3.2. Panacea's QML imports `QtMultimedia`; without it on the QML import path
  (`modules/desktop/panacea.nix`) the shell refuses to load. `QML2_IMPORT_PATH`
  and `QML_IMPORT_PATH` are both set for `qtmultimedia`.
- `QtWebEngine` was deliberately removed. Panacea reaches it only through
  `Loader { source: "IslandWebView.qml" }`, so the shell loads without it and
  only the chat page breaks. Verified by running the shell headlessly.
- **The ISO carries the repo**, so any repo change needs an ISO rebuild before an
  installed system can see it.
- Panacea's scripts assume Arch paths in a few places; audit each feature as it
  is exercised. `palette.sh` rewrites `~/.config/{fastfetch,foot,fish,zed,btop,…}`
  at run time, so those files must stay writable copies, never Home Manager
  store symlinks.
- `hardware.firmware` is `mkForce`d to a trimmed list in `modules/nixriot.nix`;
  anything that adds firmware must be appended there.
- Cosmetic `buildEnv` collisions exist for `gvfs` and `bitcoind` (duplicates).

## Hardening backlog

Proposed, not applied. Each is self-contained; the reason it waits is written
down so a later session does not have to re-derive it.

- **Sysctls.** `boot.kernel.sysctl` in `modules/security/hardening.nix` holds
  four entries. Add, in the same block:

  ```nix
  "kernel.yama.ptrace_scope" = 1;
  "kernel.unprivileged_bpf_disabled" = 1;
  "kernel.perf_event_paranoid" = 3;
  "vm.unprivileged_userfaultfd" = 0;
  "kernel.kexec_load_disabled" = 1;
  "dev.tty.ldisc_autoload" = 0;
  "net.ipv4.tcp_rfc1337" = 1;
  "net.ipv6.conf.all.accept_redirects" = 0;
  "fs.protected_fifos" = 2;
  ```

  Costs: `ptrace_scope` stops `gdb -p` and `strace -p` on processes you do not
  own, `unprivileged_bpf_disabled` and `perf_event_paranoid` stop unprivileged
  `bpftrace` and `perf`, `kexec_load_disabled` removes the kexec reboot. The
  rest are invisible. `fs.protected_regular` is the same class and is not in the
  list.
- **AppArmor** is off and `lsm=` does not include it. Wanted eventually; the
  profiles for the shell and Firefox are the part that breaks things.
- **`nixriot-update.service`** is unsandboxed root. The additions are
  `PrivateTmp`, `ProtectSystem=strict` with `ReadWritePaths`,
  `ProtectHome=read-only` and `NoNewPrivileges`. The update path is already
  authenticated by the signed tag, so this is blast radius, not correctness.
- **Bluetooth** runs `bt-agent -c NoInputNoOutput`, which accepts pairing
  without asking. Wanted: a mode that requires confirmation. Deliberate tradeoff
  today.
- **Live image** ships empty `root` and `nixos` passwords, passwordless sudo and
  `PermitRootLogin yes`. Accepted as the installer's posture.

## Fish completions are off

`programs.fish.generateCompletions` defaults to **true** and, for every package
in the profile, creates a `<package>_fish-completions` derivation with
`runCommandLocal` (`nixos/modules/programs/fish.nix`). `runCommandLocal` is
never substituted from a binary cache, so every install built hundreds of tiny
derivations locally, one after another, and looked hung on whichever one was
running. It was seen on `kora-icon-theme_fish-completions`, which is confusing
because kora itself is pre-seeded and already in the store.

`modules/apps/shell.nix` sets `programs.fish.generateCompletions = false;`. The
cost is completions derived from man pages, and we ship no man pages.
