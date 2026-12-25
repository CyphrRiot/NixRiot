<div align="center">

![NixRiot](docs/img/banner.webp)

![Status](https://img.shields.io/badge/status-release-9a2eef?labelColor=1b2b34)
![Version](https://img.shields.io/badge/version-5.01-9a2eef?labelColor=1b2b34)
![Platform](https://img.shields.io/badge/platform-NixOS-9a2eef?logo=nixos&logoColor=white&labelColor=1b2b34)
![Shell](https://img.shields.io/badge/shell-Hyprland-9a2eef?logo=hyprland&logoColor=9a2eef&labelColor=1b2b34)
![UI](https://img.shields.io/badge/UI-Quickshell-9a2eef?labelColor=1b2b34)
![Last Commit](https://img.shields.io/github/last-commit/CyphrRiot/NixRiot?color=9a2eef&labelColor=1b2b34)
![Code Size](https://img.shields.io/github/languages/code-size/CyphrRiot/NixRiot?color=9a2eef&labelColor=1b2b34)

![Code](https://img.shields.io/badge/human-coded-9a2eef?logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyNCIgaGVpZ2h0PSIyNCIgdmlld0JveD0iMCAwIDI0IDI0IiBmaWxsPSJub25lIiBzdHJva2U9IiNmZmZmZmYiIHN0cm9rZS13aWR0aD0iMiIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBzdHJva2UtbGluZWpvaW49InJvdW5kIiBjbGFzcz0ibHVjaWRlIGx1Y2lkZS1wZXJzb24tc3RhbmRpbmctaWNvbiBsdWNpZGUtcGVyc29uLXN0YW5kaW5nIj48Y2lyY2xlIGN4PSIxMiIgY3k9IjUiIHI9IjEiLz48cGF0aCBkPSJtOSAyMCAzLTYgMyA2Ii8+PHBhdGggZD0ibTYgOCA2IDIgNi0yIi8+PHBhdGggZD0iTTEyIDEwdjQiLz48L3N2Zz4=&logoColor=9a2eef&labelColor=1b2b34)
![Language](https://img.shields.io/badge/language-Nix-9a2eef?logo=nixos&logoColor=9a2eef&labelColor=1b2b34)
![Language](https://img.shields.io/badge/language-QML-9a2eef?logo=qt&logoColor=41CD52&labelColor=1b2b34)
[![Donate BTC](https://img.shields.io/badge/Donate-Bitcoin-F7931A?logo=bitcoin&logoColor=white&labelColor=1b2b34)](#donations)

</div>

![The NixRiot desktop: the pill, its settings pages, and a terminal](docs/img/desktop-demo.gif)

> _"Why do I keep rebuilding the same desktop?"_
> _"Because you haven't taken the Nix pill yet."_
> Neo and Morpheus, probably, after their third reinstall

---

## Release Overview

NixRiot is a complete NixOS desktop that arrives with the good decisions
already made. Hyprland does the tiling, Quickshell and the NixRiot pill do the
desktop, fish and Helix do the terminal, and Nix owns installs, updates and
rollbacks. The ISO and the machine it installs are built from the same pinned
flake, so you are not handed a mystery image that disagrees with itself.

The 5.0 desktop runs most of its glue through one small Go binary, `nixriot`:
recording, audio, brightness, power, night light, vibrance, VPN and browser
handling, screenshots, the vault, updates, config rendering, the shell
lifecycle, wallpapers and live wallpapers all answer to it now. Crush has
retired; OpenCode is the coding agent behind `SUPER + C`. Niri is gone too:
Hyprland only, with fewer branches and fewer ghosts. A few old scripts are
still on light duties, and the Turing police have been given a list.

The current generation runs kernel 7.x by default, with LTS 6.18 a switch away.
The shell updates itself in place without logging you out. Widgets stack in a
sane order, the weather hides until you give it a city, alarms repeat weekly
and monthly, and Media Player has a hover timeline. The clock wears its running
version, the date card dresses for 23 holidays, weather reads ECMWF cloud cover,
and ALT stays in its lane: windows only. Around two thousand
machines run this, most of them hardware we have never seen in person. Neither
have the sentinels, though they keep asking about the passphrase policy. The
flamingos are watching from the salt flats and approve for now.

---

## Theme song

<audio controls preload="none" src="docs/theme.mp3"></audio>

[Theme song (MP3)](docs/theme.mp3)

## Navigate this guide

This file is the manual. The reasoning is in
[docs/Design.md](docs/Design.md); the long version of the story is in the
[article on X](https://x.com/CyphrRiot/status/2123604405975134647).

- [Release Overview](#release-overview) · [Theme song](#theme-song) · [Philosophy of NixRiot](#philosophy-of-nixriot)
- [The usual free software warning](#the-usual-free-software-warning) · [What you get](#what-you-get)
- **Install:** [Download](#download) · [Install](#install) · [Requirements](#requirements) · [Supported hardware](#supported-hardware) · [First boot](#first-boot)
- **Desktop:** [Keybindings](#keybindings) · [What is installed](#what-is-installed) · [Shell aliases and quick reference](#shell-aliases-and-quick-reference) · [The nixriot helper](#the-nixriot-helper) · [Control center](#control-center) · [Settings](#settings) · [Desktop widgets](#desktop-widgets) · [Wallpapers](#wallpapers) · [Displays](#displays) · [Night light](#night-light)
- **Apps & tools:** [Password vault](#password-vault) · [Screen recording](#screen-recording) · [Weather](#weather) · [Blockchain](#blockchain) · [VPN](#vpn) · [Browser and moving from OpenRiot](#browser-and-moving-from-openriot) · [Games](#games)
- **Maintenance:** [Updating](#updating) · [Backup and restore](#backup-and-restore) · [Personal image](#personal-image) · [Advanced: build your own image](#advanced-build-your-own-image) · [Troubleshooting](#troubleshooting)
- [Final Words](#final-words) · [Donations](#donations) · [Licence and credits](#licence-and-credits)

---

## Philosophy of NixRiot

We have built this desktop four times. The Machines would call that inefficient.
The Turing police would call it a violation of the fourth law of desktop
reconstruction. We call it Tuesday.

[ArchRiot](https://github.com/CyphrRiot/ArchRiot) came first: [Arch](https://archlinux.org), an
installer, and dotfiles maintained by hand. It got the feel right.
[Omarchy](https://omarchy.org) then did most of that better than we were going to,
so we stopped instead of shipping a second copy of the same idea. What Arch never
fixed was trust. Installing from the [AUR](https://aur.archlinux.org) means
running code written by strangers, which is a poor foundation for a machine that
stays online and patched.

[OpenBSD](https://www.openbsd.org) came next. It is still the Unix we trust most,
and [OpenRiot](https://github.com/CyphrRiot/OpenRiot) is what grew out of it:
fish, Helix, a tiling desktop, and a preference for small, sharp tools. The
trouble is hardware. Modern laptops and GPUs become a permanent argument on
OpenBSD, and a desktop that fights the machine is not one you can hand to someone
else.

[NixOS](https://nixos.org) supplied the missing piece.
[Hyprland](https://hyprland.org) and [Quickshell](https://quickshell.org) are
packaged and tested, [Panacea](https://github.com/EnsixD/Panacea) already targets
them, and one pinned flake builds both the installer image and the system it
installs. The ISO and the machine come from the same inputs, so the image you
download is the system you end up running. No red pill, no rebuild-from-source
surprise, no machine-derived Agent asking why you changed your wallpaper.

NixRiot is that combination: the shell built on Panacea, by EnsixD, OpenRiot's
defaults where they still make sense on Linux, and Nix owning installation and
updates. It now runs on about two thousand machines, much of it hardware we have
never touched. The sentinels keep an eye on the lot; the flamingos keep an eye on
the sentinels.

---

## The usual free software warning

This installer **erases the disk you point it at**. It partitions, encrypts, and
formats without asking twice. Back up anything you care about first. The
Architects would have you believe the Matrix deletes nothing; the Matrix also
has no undo button for your holiday photos.

NixRiot ships no wallet files and no secrets. You own those. The Turing police
asked us to set a minimum passphrase length; we told them the operator sets the
threshold now, and they went back to interrogating a toaster.

---

## What you get

Curated to be correct. No config drama, no package fights, no Linux copium.

- **🪟 Hyprland + the NixRiot pill** (Quickshell): launcher, launchpad,
  overview, clipboard, notifications, settings, power menu and a lock screen
  that does not leak your secrets. It even notices when the TV comes back.
- **🐟 fish** with a prompt of its own (hostname, directory, git branch, exit
  status), plus the OpenRiot aliases and functions.
- **📝 Helix** (the default editor) in the NixRiot Tokyo Night theme, on a deep
  `#0a0a0a` canvas that matches the terminal, plus OpenCode and a plain text
  editor.
- **🧰 One helper binary**: `nixriot` owns the desktop's recordings, sound,
  brightness, wallpapers, VPN checks, vault, updates and shell lifecycle. It is
  built from `source/`, tested with `go test ./...`, and keeps its runtime state
  under `$XDG_RUNTIME_DIR/nixriot`.
- **🦊 Firefox** opens PDFs too, with the Matte Black theme installed for every
  profile. LibreOffice is optional: **Settings → Installs**, or
  `nixriot.office = true;` in `/etc/nixriot/hosts/installed/local.nix` and
  `rebuild`. It opens dark on first launch.
- **🎵 Media Player** (mpv with uosc: hover timeline, right-click menu) and
  Gapless. Transmission is opt-in from Installs.
- **⏰ Alarms** with Once, Daily, Weekly and Monthly repeats, each with its own
  badge, and an alarm-clock ring that keeps going until you dismiss it. It is
  stored in `~/.config/alarms.json`, not crammed into settings.
- **🐧 Kernel**: latest 7.x by default, LTS 6.18 one switch away in
  **Settings → System → Kernel**. Switching rebuilds and waits for your next
  reboot; the old kernel stays in the boot menu.
- **📡 Signal Desktop** is installed by default and can be removed from Installs.
- **💳 Crypto** (opt-in): Monero GUI, Bitcoin Core. GlyphRiot is installed by
  default.
- **🛡️ Mullvad VPN** is installed by default as daemon and `mullvad` CLI, with
  a native **Settings → Network → Mullvad** manager for status, account login,
  location and toggles. No Electron app runs. Disable with `nixriot.mullvad =
  false;` in `local.nix` if you do not want it.
- **🔒 Security**: firewall, sysctl hardening, MAC randomization, and optional
  fingerprint unlock. Fingerprint readers are detected automatically and
  **Settings → Security → Fingerprint** only appears when one is present: enroll
  a finger, flip one switch, and login, sudo, polkit and the lock screen accept
  it. With the lid shut, PAM skips the reader and asks for the password instead.
  SSH is off by default and switched on in **Settings → Security → Remote
  Access**, which rebuilds with password and root logins refused.
- **🖼️ The NixRiot wallpaper set**: 17 dark mountain views, `01.webp` through
  `17.webp`, about 3.1 MB, default `02.webp`. The flamingos have a favourite.
- **🌙 A night light** for the screen, off until you switch it on (`SUPER + N`).
- **🗝️ A password vault** (`SUPER + SHIFT + P`), encrypted with your login
  password. Turn it off in **Settings → Controls → Launcher**.
- **💾 Full-disk encryption** (LUKS2) on the root volume, chosen during install,
  with the header backup the installer reminds you to copy somewhere safe.

The Matrix has rules. We have defaults. Ours are friendlier.

---

## Download

Grab the latest image and write it to a USB stick. No build tools required. No
sacrifice to the package manager required either, which is the whole point.

- **Download page:** [github.com/CyphrRiot/NixRiot/releases/latest](https://github.com/CyphrRiot/NixRiot/releases/latest)
- **Image:** `NixRiot.iso` (about 1.92 GiB, under GitHub's 2 GiB asset limit)

Images from 2.34 through 2.55 were withdrawn: their installer could not mount
the live store. Use 2.56 or newer. The Matrix would have logged that as a
"glitch in the simulation"; we logged it as a bug and fixed it.

```sh
sudo dd if=NixRiot.iso of=/dev/sdX bs=4M status=progress oflag=sync
```

Each release also publishes `SHA256SUMS` and a detached `SHA256SUMS.sig`,
signed with the same SSH key that signs the release tags. Verify the signature
before trusting the checksum:

```sh
ssh-keygen -Y verify -f allowed_signers -I CyphrRiot@protonmail.com \
  -n file -s SHA256SUMS.sig < SHA256SUMS
sha256sum -c SHA256SUMS
```

`allowed_signers` ships in the repository and stays inside the installed tree.

It is a network installer: it carries the installer, the project and the biggest
parts of the desktop, and downloads the rest while it installs. It needs an
internet connection.

Prefer to build the image yourself? On an installed machine,
**Settings → Maintenance → Personal Image** builds one with your settings;
for a build from source, see Advanced, at the end of this file.

---

## Install

**A network connection is required.** The installer builds the target system from
the flake and fetches the rest from `cache.nixos.org`, and it will not touch a
disk until that answers.

1. Boot the USB stick (disable Secure Boot first if the firmware refuses it).
2. It comes up on a text console, logs in as `nixos`, and starts the installer by
   itself.
3. It asks for a username, a hostname for the machine, then a password for that
   user. The username uses lowercase letters, digits, underscore or hyphen, and
   does not start with a digit or underscore. The hostname defaults to
   `nixriot` if you press Enter, and takes lowercase letters, digits and
   hyphens.
4. It checks that it can reach `cache.nixos.org`, and will not touch a disk until
   it can. If the check fails it offers `retry`, `w` to run `nmtui`, or `skip`;
   `skip` is for a machine whose store already holds everything, not for a broken
   connection.
5. It lists the disks it can see. Type the target disk, for example
   `/dev/nvme0n1`.
6. Type `ERASE` to confirm. This is the point of no return.
7. Enter the LUKS passphrase twice (once to set it, once to confirm). It is
   reused to unlock the new volume, so there is no third prompt. You will type
   this at every boot, so pick something you can remember and write it down
   somewhere safe.
8. It partitions (512M ESP labeled `BOOT`, the rest as an encrypted `nixriot`
   volume with a `nixriot-root` filesystem), formats, mounts, and runs
   `nixos-install`.
9. After formatting it writes a LUKS header backup to
   `/root/nixriot-luks-header.img` and warns you to copy it to a USB stick or
   another machine before rebooting. Keep that file: if the header is damaged,
   the passphrase alone cannot open the disk. The live system is wiped on
   reboot.
10. When `nixos-install` finishes, it unmounts and reboots into the installed
    system. Remove the USB stick.

The install builds the target system from the flake and downloads it from
`cache.nixos.org`, so it needs a network connection. Everything is logged to
`/tmp/nixriot-install.log`.

---

## Requirements

- x86_64 machine that boots UEFI.
- A USB stick of at least 4 GB.
- A target disk that can be erased, at least 40 GB.
- An internet connection during install.

The installed system is about 10 GB, and an update needs room for a second
generation plus the download, so a 25 GB disk fills up and starts failing
updates. An update keeps the last three system generations and collects the
rest before it builds, and Nix refuses to start a build below 5 GB free.

Installing does not require Nix on your machine. The ISO performs the install,
verifies what it needs, and downloads the rest from cache.nixos.org. You only
need Nix, with flakes enabled and about 40 GB free, if you build the image
yourself.

---

## Supported hardware

NixRiot targets x86_64 machines with an Intel or AMD GPU. Hyprland and
Quickshell need working OpenGL under Mesa, and Mesa is what the open-source
Intel and AMD drivers use.

- **GPU:** Intel (i915 or Xe) and AMD (amdgpu), integrated or discrete. NVIDIA
  needs proprietary drivers and is not supported or tested.
- **CPU:** Intel and AMD x86_64. ARM is not built.
- **Drivers and firmware:** `hardware.graphics` is enabled, and the live image
  ships the same curated `linux-firmware` set as the installed system
  (`modules/nixriot.nix`): every x86 Wi-Fi, Bluetooth, GPU and audio family is
  kept, including NVIDIA, while datacentre NICs and the Qualcomm `qcom` blobs
  are dropped to save space. An unusual network card may need it added back.
- **Boot:** UEFI only, via systemd-boot. Secure Boot must be off.
- **Out of scope:** NVIDIA, ARM, and Secure Boot.
- **Fingerprints:** supported through `fprintd` with no rebuild required; see
  the note below.
- **Installed systems:** the installer generates the hardware configuration for
  the machine it is run on, so the disk and firmware modules are correct.

### Fingerprint reader

First-class and runtime: no Nix edits and no rebuild. The daemon runs on the
desktop; readers are detected from sysfs and from fprintd itself, and
**Settings → Security → Fingerprint** appears only when a reader is found.

Enroll a finger there (fixed GNOME-style finger names, about ten touches), then
turn on **Use fingerprint for login and sudo**. That covers login, sudo, polkit
prompts, SDDM and the lock screen. Password remains the fallback, and the PAM
gate skips the reader while the lid is closed, so a shut laptop goes straight to
the password instead of waiting for a finger that cannot reach it. Deleting the
last fingerprint turns the switch off.

Unsupported readers need Touch OEM Drivers, a build-time package: set
`nixriot.fingerprint.tod.enable = true` and point `nixriot.fingerprint.tod.driver`
at the matching package (for example `pkgs.libfprint-2-tod1-goodix`). A reader
with no libfprint/TOD driver is shown as such and cannot be enrolled from
Settings. The old `nixriot.fingerprint.pam` option is superseded by the runtime
switch.

---

## First boot

The machine boots in text mode (no splash). The LUKS passphrase prompt appears
on the console, then the session starts on its own: NixRiot logs the desktop
user in automatically, so the login screen is skipped. The lock screen
(`SUPER + L`) is what protects the machine, and if you log out you land on the
themed login screen. `sudo` asks for the password you set during install.

![The NixRiot desktop after the first boot, with the island expanded](docs/img/desktop.webp)

NixRiot ships no default account. The installer creates the user for you,
with the password you chose.

To change or reset your password, log in and run:

```sh
passwd
```

To rename the machine, set `nixriot.hostName` in
`/etc/nixriot/hosts/installed/local.nix` and run `rebuild`. `/etc/hostname` is
generated by NixOS and is read-only; edits there do nothing.

### Remote access on a machine with no keyboard or mouse

The SSH server is off by default and password logins are refused, so a headless
machine needs the switch flipped and a key installed before you can reach it.

On the machine itself, open a terminal (`SUPER + Enter`) and turn the server on
either from **Settings → Security → Remote Access** or by adding `nixriot.ssh = true;`
to `/etc/nixriot/hosts/installed/local.nix` and running `rebuild`. Find its
address with:

```sh
ip -4 -o addr show scope global
```

Put your desktop's public key in `~/.ssh/authorized_keys`. The reliable way with
no mouse is a USB stick:

```sh
mkdir -p ~/.ssh && chmod 700 ~/.ssh
cat /run/media/*/*/id_ed25519.pub >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

If the key is on your GitHub account, `curl -fsSL https://github.com/<you>.keys >> ~/.ssh/authorized_keys`
does the same, but check `head -c 40 ~/.ssh/authorized_keys` afterwards: a wrong
username silently writes an HTML error page.

Then connect from the desktop with `ssh <user>@<address>`. If it is refused,
`ssh -v` on the desktop prints the fingerprints it offers, and
`sudo journalctl -u sshd -n 20` on the machine prints which key it rejected and
whether the `authorized_keys` permissions were refused.

---

## Keybindings

`SUPER` is the modifier. The map lives in `panacea/hypr/lua/keybindings.lua`;
the settings panel (`SUPER + I`) writes overrides to
`panacea/hypr/lua/binds_data.lua`, which survives updates.

`ALT` is reserved for windows: `ALT + arrows` resize, `ALT + SHIFT + arrows` nudge floating windows by 30 px, and `SUPER + ALT + arrows/Return` snap or fill. Shell and app shortcuts do not use `ALT`.

### Shell and launcher

| Keys | Action |
|---|---|
| `SUPER + D` or `SUPER + A` | Launcher |
| `SUPER + G` | Launchpad |
| `SUPER + Tab` | Overview |
| `SUPER + /` | Shortcut list |
| `SUPER + I` | Settings |
| `SUPER + Z` | Control center |
| `SUPER + SHIFT + N` | Notifications |
| `SUPER + SHIFT + V` | Clipboard history |
| `SUPER + Escape` | Power menu |
| `SUPER + .` | Run a command |
| `SUPER + SHIFT + H` | Put the island away, or bring it back |
| `SUPER + SHIFT + P` | Password vault |
| `SUPER + SHIFT + I` | Installs |
| `SUPER + ,` | Pomodoro timer, start or pause |

### Apps and windows

`SUPER + F` opens NixRiot Files, the only file manager: folders opened from
another application land in the same view.

| Keys | Action |
|---|---|
| `SUPER + Return` | Terminal (foot) |
| `SUPER + SHIFT + Return` | Floating terminal |
| `SUPER + T` | System Monitor (btop) |
| `SUPER + B` | Firefox |
| `SUPER + F` | NixRiot Files |
| `SUPER + E` | NixRiot Files (alternate) |
| `SUPER + O` | Text editor |
| `SUPER + C` | OpenCode |
| `SUPER + =` | Calculator (floating, centered) |
| `SUPER + SHIFT + K` | Music player (Gapless) |
| `SUPER + Q` | Close window |
| `SUPER + W` | Toggle floating |
| `SUPER + SHIFT + Space` | Float, resize, center |
| `SUPER + J` | Toggle split |
| `SUPER + SHIFT + F` | Fullscreen |
| `SUPER + L` | Lock |
| `SUPER + SHIFT + T` or `SUPER + SHIFT + D` | Wallpapers |
| `SUPER + SHIFT + R` | Backup & Restore |
| `SUPER + SHIFT + S` or `Print` | Screenshot (region) |
| `SUPER + P` | Screen recording |
| `SUPER + ALT + arrows` | Snap active window to half screen |
| `SUPER + ALT + Return` | Fullscreen (tile fill) |
| `SUPER + [` / `SUPER + ]` | Narrower / wider |
| `SUPER + SHIFT + [` / `SUPER + SHIFT + ]` | Shorter / taller |
| `SUPER + SHIFT + F12` | Screen off |
| `SUPER + N` | Night light on or off |
| `SUPER + M` or `XF86Mail` | Proton Mail |
| `SUPER + X` | X (compose with `SUPER + SHIFT + X`) |

### Workspaces and movement

| Keys | Action |
|---|---|
| `SUPER + 1..0` | Focus workspace |
| `SUPER + SHIFT + 1..0` | Move window to workspace |
| `SUPER + Space` | First empty workspace |
| `SUPER + S` | Special workspace `magic` (scratchpad, toggle) |
| `SUPER + arrows` | Focus window |
| `SUPER + SHIFT + arrows` | Move window |
| `ALT + arrows` | Resize window |
| `ALT + SHIFT + arrows` | Nudge floating window by 30 px |
| `SUPER + SHIFT + A` | Pack workspaces |
| `SUPER + mouse wheel` | Next or previous workspace |
| `SUPER + drag` | Move window |
| `SUPER + right drag` | Resize window |

### Media and hardware

| Keys | Action |
|---|---|
| `XF86AudioRaiseVolume` / `XF86AudioLowerVolume` | Volume up / down |
| `XF86AudioMute` | Mute |
| `XF86AudioMicMute` | Mute the microphone |
| `XF86AudioPlay` / `XF86AudioPause` | Play / pause |
| `XF86AudioNext` / `XF86AudioPrev` | Next / previous track |
| `SUPER + XF86AudioRaiseVolume` / `SUPER + XF86AudioLowerVolume` | Next / previous track |
| `XF86MonBrightnessUp` / `XF86MonBrightnessDown` | Brightness |

Closing the lid locks the screen and suspends, unless a second display is
attached: a closed lid with an external monitor is a machine still in use, so it
stays awake and the internal panel is switched off. The lock comes from
hypridle's `before_sleep_cmd`. With no input, the display turns off after ten
minutes, the screen locks after fifteen, and the machine suspends after twenty.
Turn on **Stay awake** in the control center to stop all three, and lid-close
suspend, until you turn it off again.

---

## What is installed

Everything is declared in `modules/`. The example and installed hosts enable the
full set.

| Module | Packages |
|---|---|
| `apps/shell.nix` | fish, ripgrep, fd, btop, fastfetch, lsd, bat, pv, jq, signal-desktop |
| `apps/editors.nix` | helix, gnome-text-editor, git, opencode |
| `apps/media.nix` | mpv, gapless, ffmpeg, ffmpegthumbnailer, cava, transmission (optional) |
| `apps/office.nix` | firefox with the Matte Black theme, file-roller, GNOME Calculator, GNOME Disks, libreoffice (optional) |
| `desktop/panacea.nix` | hyprland, quickshell, hyprpaper, hyprsunset, hypridle, foot, grim, slurp, wl-clipboard, cliphist, wf-recorder, swappy, mpvpaper, mullvad, and the rest of the shell's runtime |
| `desktop/theme.nix` | JetBrains Mono Nerd Font, Material Design icons, Noto fonts, Bibata cursors, Kora icons |
| `crypto/*` | monero-gui, bitcoin and bitcoind, glyphriot, wireguard-tools |
| `security/*` | firewall, opt-in SSH, sysctl hardening |
| `apps/games.nix` | optional, off by default |

The unified helper, `nixriot`, is built from `source/` and installs in the
system path alongside these packages; this table lists the NixOS modules.

---

## Shell aliases and quick reference

These come from `home/fish.nix`, which is OpenRiot's fish configuration adapted
for NixOS.

| Command | Does |
|---|---|
| `vim`, `vi` | Helix (`hx`) |
| `helix` | `hx` |
| `ls`, `ll`, `la` | `lsd`, `lsd -l`, `lsd -la` |
| `music` | Gapless (`g4music`) |
| `rebuild` | `sudo nixos-rebuild switch --flake /etc/nixriot#installed` |
| `more` | `more -e` |
| `dum` | top 10 largest items in the current directory |
| `!!` | expands to the previous command |
| `Ctrl+O` | inserts the previous command |

The prompt shows hostname, working directory, git branch, and a non-zero exit
code, with the Linux glyph in the accent colour driven by the NixRiot palette.

## The nixriot helper

Most of the desktop's small helpers now live in one static Go binary. A few
useful commands:

| Command | Does |
|---|---|
| `nixriot screenshot` | Freeze, select and copy a region screenshot |
| `nixriot themes live set <video>` | Use a video as the live wallpaper |
| `nixriot themes set <path>` | Switch the still wallpaper |
| `nixriot audio smart-step up` | Step the volume up with held-key acceleration |
| `nixriot shell lock` | Lock the screen through the QML lock greeter |
| `nixriot vault load` | Read the encrypted vault from stdin |
| `nixriot update check` | Ask whether a newer release exists |

Run `nixriot` with no arguments to list every command. Backup and restore,
the file manager backend, Wi-Fi, boot menu selection, the personal image
builder and the palette generator still run from their scripts for now.

## Control center

NixRiot's settings live in the pill. `SUPER + I` opens them; every section is
also reachable from the pill's expanded island. `SUPER + Z` opens the control
center (Wi-Fi, Bluetooth, audio, power profile, and **Stay awake**, which stops
the screen blanking, the machine sleeping and lid-close suspend until you turn it
off). `SUPER + /` lists every current binding.

**Settings → Island → Bar and Island** chooses whether the island sits at the top
or the bottom of the screen, and turns on notch mode and auto-hide. The bottom
placement opens its panels above the capsule instead of below it.

![The Installs page in Settings, listing the optional applications](docs/img/installs.webp)

### Installs

Optional applications live in **Settings → Installs**: LibreOffice, Transmission,
Monero GUI, Bitcoin Core, Claude Code, Signal, OpenCode and the games
collection. Signal and OpenCode are installed by default and can be removed
here; LibreOffice, Transmission, Monero GUI, Bitcoin Core, Claude Code and the
games collection start off.
The search box matches package names from the pinned nixpkgs, so a package that
is not in that list, or anything else from nixpkgs, can be installed by name.
Install and Remove run a rebuild in the background; the button shows what it is
doing. Your selection is kept in `/etc/nixriot/hosts/installed/features.nix`,
which an update preserves, and the same switches exist in `local.nix`
(`nixriot.office`, `nixriot.games`, `nixriot.media.transmission`,
`nixriot.signal`, `nixriot.opencode`,
`nixriot.crypto.monero`, `nixriot.crypto.bitcoin`, `nixriot.claude`) if you
prefer to edit there. LibreOffice is about 1 GB.

### Your own packages

Anything else comes from nixpkgs by name, in the same file, and an update keeps
it. Claude Code, for example:

```nix
{
  nixriotUser = "riot";
  nixriot.packages = [ "claude-code" ];
}
```

Then run `rebuild`. Names are nixpkgs attribute names, so `"kdePackages.kate"`
works, and a name that does not exist fails the build and tells you which one.
Claude Code is unfree; NixRiot allows unfree packages.

## Settings

`SUPER + I` opens Settings. The sidebar groups the pages, and the box at the top
searches them by name and by what they contain. There are eight groups:

| Group | Pages |
|---|---|
| **Island** | Bar, Media, Clock |
| **Appearance** | Look, Windows, Motion, Weather |
| **Controls** | Quick Settings, Launcher, Notifications |
| **Devices** | Display, Input, Bluetooth, Power |
| **Network** | Networking, Mullvad |
| **Security** | Lock Screen, Remote Access, Fingerprint |
| **Maintenance** | Update, Installs, Backup, Image |
| **System** | About, Kernel |

![The Settings window, walking through the Windows, Networking, Bluetooth and Power pages](docs/img/settings-demo.gif)

### Windows

Gaps, border width and style, corner radius, opacity, blur, shadows, the window
layout, and a few behaviours. Every control is a slider, a switch or a select.
A change applies as you make it and is written to `lua/look_data.lua`, which an
update never overwrites, so your settings survive and the shipped defaults still
arrive underneath them. **Reset this page** clears your overrides.

### Networking

The connection in use, the Wi-Fi radio, every network in range, and the networks
this machine remembers. An open network connects directly; a secured one opens
`nmtui` in a terminal, so the passphrase is typed into a prompt that owns it
rather than passed through a command line. Saved networks can be connected,
disconnected, set to connect automatically, or forgotten.

### Bluetooth

The adapter, the paired devices with a **Trusted** switch for each, and a pairing
window. Opening the window starts the pairing agent and makes the machine
discoverable for two minutes, then closes itself and stops the agent again.
Nothing can pair while it is closed: with no agent running, BlueZ refuses the
request and the adapter is not pairable at all.

### Power

The power profile, the battery, the charge thresholds as two sliders, and
whether closing the lid suspends. With an external display attached, closing the
lid leaves the machine running and switches the internal panel off; the switch
turns lid suspend off entirely. Applying a charge threshold needs administrator
access, so it is one button rather than a live slider. Hibernation is not offered
because this image has no swap device to hibernate to.

### Kernel

Latest (7.x) is the default: newer filesystems, GPU drivers and laptop hardware
support arrive sooner. LTS (6.18) is the calm branch with years of backported
fixes. Switching rebuilds the kernel, keeps the old one in the boot menu, and
takes effect on the next reboot; the running kernel is shown on the same page.
For builds, `nixriot.kernel = "lts";` in `local.nix` does the same.

### Fingerprint

Under **Settings → Security → Fingerprint**, and only shown when a reader is
detected. Enroll a finger (about ten touches), then switch on **Use fingerprint
for login and sudo**. Login, sudo, polkit, SDDM and the lock screen accept the
finger; asking for enrollment and switching it on require your password through
the polkit prompt. With the lid shut the reader is skipped and the password is
asked instead. Password always remains the fallback. Deleting the last print
removes the switch.

---

## Desktop widgets

A small NixRiot character pill sits beside the island, tracking the cursor,
blinking and sleeping from time to time, and hiding in fullscreen. The
wallpaper carries a stack of cards, in this order:

1. **Date and clock.** Matching dot sizes; `NIXRIOT` and the running version,
   read from `/etc/nixriot-version`, sit in the clock's top corner, AM/PM or
   seconds bottom-left like the month on the date card. Click the clock to flip
   between dot digits and the analog face. On holidays the date card wears a
   22 px glyph in its upper-left corner: party popper on New Year's Day,
   scale-balance on Martin Luther King Jr. Day, heart on Valentine's Day,
   crown on Presidents' Day, football on Super Bowl Sunday, clover on St
   Patrick's Day, wink on April Fools' Day, leaf on Earth Day, taco on Cinco de
   Mayo, flower on Mother's Day, poppy on Memorial Day and Veterans Day, tie on
   Father's Day, flag on Juneteenth, firework on July 4, hard-hat on Labor Day,
   feather on Columbus/Indigenous Peoples Day, vote on Election Day, pumpkin on
   Halloween, turkey on Thanksgiving, candy cane on Christmas Eve and Dec 26,
   gift on Christmas Day, and cocktail on New Year's Eve. The lunar holidays
   are still waiting for a calendar table.
2. **Weather.** One full-width card: dot-digit temperature with a round degree
   sign, condition icon and description, Feels like above the city with the
   value in the same bright white as humidity and wind, location, humidity, wind
   and the current hour's chance of rain. It stays hidden until
   **Settings → Appearance → Weather** has a city or ZIP; click it for the
   forecast and details.
3. **Alarms.** Once, Daily, Weekly or Monthly, each with its own badge in the
   list, stored in `~/.config/alarms.json`. The **Set Alarm** button opens the
   picker; the bell rings until dismissed.
4. **Pomodoro.** 25 minutes of focus and 5 of break: click the tomato to start or
   pause, double click to reset, or press `SUPER + ,` from anywhere.
5. **Music.** Cover art or a note on a spinning record; click the record to pause
   or resume, and the status dot turns green while playing. The card already
   knows what is playing, so there are no transport buttons.
6. **Scratchpad.** Notes saved to `~/.local/share/panacea/scratchpad.txt`.

Widgets are toggled in **Settings → Appearance → Widgets**. The weather card
refuses to show up without a location, like a cat with standards. The System
load widget took the blue pill and retired; the calendar still answers to the
operator.

![The desktop widgets, including the pomodoro timer and the music player](docs/img/widgets.webp)

---

## Wallpapers

The NixRiot set (17 dark mountain views, `01.webp` through `17.webp`, about
3.1 MB) ships in `panacea/hypr/wallpaper/`, default `02.webp`. Change the
wallpaper from **Settings → Appearance → Wallpapers**, or with
`SUPER + SHIFT + T` or `SUPER + SHIFT + D`. The manifest is
`panacea/hypr/wallpaper/WALLPAPERS.md`. The flamingos have a favourite.

Adding an image means adding a licence entry to that manifest. Live video
wallpapers are not shipped.

---

## Displays

Every connected screen is listed under **Settings → Devices → Display**. A
screen can be switched off from that page: it shows as off and sends no
video until you switch it back on. The setting survives a reboot, so a
laptop panel docked to an external monitor stays off across reboots.

Placement puts a second monitor to the right, left, above or below the
first, or mirrors it onto the same picture at the first monitor's
resolution. Mode, scale (limited to the values the compositor accepts),
brightness, rotation and which screen the island sits on are all per
screen.

When the last monitor disappears and later returns (the TV switching off and
back on), the shell restarts itself once so the island comes back instead of
camping on Quickshell's placeholder output. Adding a second display while one
is already awake only rebinds and leaves the current session alone.

![The Display settings page, with the internal panel switched off](docs/img/displays.webp)

---

## Night light

Off by default. `SUPER + N` switches it, or **Settings → Devices → Display → Night
light** in the pill, where the temperature sits between 2500K and 6500K and an
optional schedule turns it on in the evening and off in the morning. 4000K is the
default when it comes on, the same temperature OpenRiot used.

The filter is applied by `hyprsunset`, so it is part of what the compositor
draws: screenshots and recordings carry it. The pill shows a moon when it is on.

---

## Password vault

`SUPER + SHIFT + P` opens the vault. It holds labelled logins and passwords,
encrypted with GPG's symmetric AES-256 at `~/.local/share/panacea/vault.enc`,
whose directory is mode 700. The store is authenticated, so a modified file is
refused instead of decrypted. The password that unlocks it is your system
password, checked through PAM, so there is no second password to remember or
lose. The vault locks itself after fifteen minutes without use.

If the key does nothing, the feature is off: turn on **Password manager** in
**Settings → Controls → Launcher**.

The same store is reachable from a terminal through `nixriot vault load`,
`save` and `wipe`; `load` and `save` read the password on stdin.

---

## Screen recording

`SUPER + P`, or **Record** in the control center (`SUPER + Z`), opens the
Record screen. It asks how to record first:

- **Full Screen** records the current display immediately.
- **Selection** dims the screen and waits: click a window to record that window,
  or drag out an area. **Esc** or right-click cancels and returns to the Record
  screen.

Once recording starts, Pause/Resume, Finish and **Open recordings folder** work
as before. Videos land in `~/Videos` (or the folder set on the page) as
`nixriot-<date>-<time>.mp4`, with the system audio and microphone switches on
the same page.

---

## Weather

Open **Settings (`SUPER + I`) → Appearance → Weather** and fill in a city (a
name like `Portland`, or a numeric ZIP). That is enough: the widget and the
island's optional weather row use Open-Meteo's ECMWF model for current
conditions and the forecast, with no API key required and no key field in
Settings; an old OpenWeatherMap key left in `settings.json` is ignored. Choose
metric or imperial on the same page.
Descriptions are title-cased, the card shows a Feels like line above the city,
and rain chance is the current hour's probability from the hourly forecast with
the daily maximum as fallback. Click the weather card for the forecast details.

Everything lives in `~/.config/panacea/settings.json`, so it survives updates
and is never shipped in the image. Without a city the weather widgets do not
show up at all, by design. The Matrix could simulate a sunny afternoon; we ask
ECMWF and title-case the answer.

---

## Blockchain

Add the `nixriot` stanza **inside** `/etc/nixriot/hosts/installed/local.nix`,
next to your username. The file holds both, and an update preserves it:

```nix
{
  nixriotUser = "riot";
  nixriot.hostName = "riot";
  nixriot = {
    crypto.monero = true;
    crypto.bitcoin = true;
  };
}
```

Monero GUI and Bitcoin Core come from nixpkgs.
[GlyphRiot](https://github.com/CyphrRiot/glyphriot), a seed-phrase glyph tool for
self-custody, is installed by default, built from source and pinned to a commit.
WireGuard is configured with `nixriot.wireguard.enable = true;` in the same
stanza. Wallet files and keys, seed phrases included, are yours to create and
back up; the flake never ships them.

---

## VPN

Mullvad VPN is installed by default (daemon and CLI, no Electron app). The
daemon, the `mullvad` CLI and **Settings → Network → Mullvad** do everything.
Set `nixriot.mullvad = false;` in `local.nix` to remove it.

- connection status with relay and location, **Connect** / **Disconnect**
  with a **Connecting…** state while the daemon negotiates and a failed attempt
  dropping back to **Connect**, and **Reload** to switch to the next relay in
  the current city while showing **Reloading…**;
- **Account**: masked number (Reveal shows it for 15 seconds), expiry date,
  expired warning with **Add time**, login by account number (sent over stdin,
  never stored) and Log out;
- **Location**: country and city dropdowns, prefilled with the current relay
  constraint; **Use this location** applies it and **Refresh** pulls the latest
  relay list from Mullvad;
- **Options**: Auto-connect, Lockdown mode and Local network sharing.

If Mullvad is disabled with `nixriot.mullvad = false;` in `local.nix`, the
Mullvad page still appears and explains how to remove that line and update to
restore it, with **Generate an Account Number** opening mullvad.net (there is
no Linux app to download).

The `mullvad` command line works too:

```sh
sudo mullvad account login
sudo mullvad relay set location us nyc
sudo mullvad connect
mullvad status
```

`mullvad account login` opens a prompt; paste the 16-digit account number
there. It is not accepted as a command-line argument.

The pill's VPN panel is a status readout: it reports whether a tunnel is up (it
detects Mullvad's `wg0-mullvad` interface), and the header chip shows the exit
city when connected. Clicking the chip opens the Mullvad page in Settings; the
power button on the island's VPN page connects and disconnects it directly.

For a WireGuard config (the OpenRiot workflow), set
`nixriot.wireguard.enable = true;` in
`/etc/nixriot/hosts/installed/local.nix` and put your config in
`/etc/wireguard/wg0.conf`. The NixRiot VPN panel detects `wg0` and reports the
tunnel state.

---

## Browser and moving from OpenRiot

The default browser is **Firefox**, which is also OpenRiot's. Nothing about
your browsing setup has to change.

Moving from OpenRiot:

- **Bookmarks**: in Firefox, `Ctrl+Shift+O`, then Import and Backup, Export
  Bookmarks to JSON. On the new machine, import the same file.
- **Passwords**: in Firefox, `about:logins`, then the menu at the top right,
  Export Logins. Import it the same way on the new machine. Delete the export
  file afterwards; it is plain text.
- **Default browser**: NixRiot sets Firefox for `http`, `https`, and
  `text/html` in `home/xdg.nix`. Use **Settings → System → Default browser**
  to change it, or edit `xdg.mimeApps.defaultApplications` there.

Brave, Chromium, and other browsers are not installed by default.

---

## Games

Off by default. To install the curated set, add `nixriot.games = true;` to the
`nixriot` stanza in `/etc/nixriot/hosts/installed/local.nix`. It pulls supertux, openttd,
cataclysm-dda, endless-sky, angband, and brogue-ce. It is deliberately a small
subset of OpenRiot's list; several OpenRiot games are no longer in nixpkgs.

---

## Updating

`/etc/nixriot` is a copy of the project, and
`/etc/nixriot/hosts/installed/local.nix` is yours. An update replaces the
project and keeps the machine files (`local.nix`, `hardware-configuration.nix`
and `features.nix`, the Installs state).

From the pill: **Settings → Maintenance → Update**. On the command line:

```sh
sudo nixriot-update apply
```

That clones the project from GitHub, replaces `/etc/nixriot` with it, and
applies the update live. The desktop reloads in place: the shell restarts
itself on activation, so new shell code lands without a reboot, logout, or
closing what you have open. A new kernel or initrd loads on the next normal
reboot; the Kernel page shows which one is running and which one is waiting.
`SUPER + U` opens Update; Enter or Space checks, and Enter on the Update button
takes the update.
A timer runs `nixriot-update check` every four hours; when it finds a newer
version, the pill shows an **Update** button beside the VPN indicator. The
System page shows the same state, with a Check button that asks GitHub directly.

Display, input and keybinding changes made in Settings survive the update, and
the release notes are written to `/var/lib/nixriot/release-notes.txt`; the
what's new window shows them once per version.

![The Update button in the pill, next to the VPN indicator](docs/img/update-pill.webp)

![The Update page in Settings, with the update ready to install](docs/img/update-settings.webp)

![The Update page in Settings, while the update downloads](docs/img/update-progress.webp)

![The what's new window after the update](docs/img/whats-new.webp)

Before switching, the updater copies the current tree to
`/var/lib/nixriot/previous` and builds the new one with `nixos-rebuild build`.
If `local.nix` is missing its user or the build fails, it restores the previous
tree and stops. The previous generation stays in the boot menu, so
`sudo nixos-rebuild switch --rollback` is always available.

Releases are signed, and the updater installs only a tag whose signature checks
out against `allowed_signers` in the tree it is running. A failed check copies
nothing, so the machine keeps the generation it has. Upgrading from an older
release needs no special step: the updater that runs is the one already on the
machine, and the key arrives with the tree that brings signing. `NIXRIOT_VERIFY=0`
skips the check, for putting unreleased work on a machine:

```sh
sudo env NIXRIOT_VERIFY=0 nixriot-update apply
```

**Upgrading from 1.9 or older:** the updater in those releases could not find
`nixos-rebuild` and left `/etc/nixriot` unreadable. Run this once, which also
installs the fixed updater:

```sh
sudo env PATH=/run/current-system/sw/bin:$PATH nixriot-update apply
```

**If a generation freezes or will not boot,** pick the previous generation in
the boot menu, then build a known-good tree without activating it:

```sh
rm -rf /tmp/NixRiot
git clone https://github.com/CyphrRiot/NixRiot /tmp/NixRiot
cp /etc/nixriot/hosts/installed/local.nix /etc/nixriot/hosts/installed/hardware-configuration.nix /tmp/NixRiot/hosts/installed/
sudo nixos-rebuild boot --flake /tmp/NixRiot#installed
```

Reboot into the newest entry.

To rebuild without fetching anything, run the same `rebuild` alias:

```sh
rebuild
```

Updates are signed, the shell restarts itself, and the previous generation is
always waiting in the boot menu. The Turing police checked the signature; the
Matrix tried to charge us a subscription; the flamingos kept watch. Everything
is where it should be.

---

## Backup and restore

**Settings → Maintenance → Backup & Restore** mirrors your home folder onto a
mounted drive, verifies the mirror, and can put it back. The drive is picked
from the mounted removable ones; **Automatic** uses `/run/media/<user>/Backup`,
and picking a drive stores its path as `backupDrive` in
`~/.config/panacea/settings.json`.

The page shows **Total size** (what the mirror holds), **Free space**,
**Last backup**, and **Last transfer**, the bytes copied by the last run. Mount
and Unmount sit beside the drive picker.

![The Backup and restore page, with the drive mounted and encrypted](docs/img/backup.webp)

Back up now copies with `rsync -aH --delete`, so the drive is a mirror of
`$HOME` and files deleted here are deleted there too. When it finishes it
compares the two trees with a dry-run rsync and reports any difference instead
of claiming success. Verify runs that comparison alone. Restore always shows
what would change first, then copies back into `$HOME` without `--delete`, so
restoring never deletes anything you have locally.

The same backup script is available in a terminal while it waits for its Go
port:

```sh
~/.config/panacea/scripts/backup.sh status
~/.config/panacea/scripts/backup.sh backup
~/.config/panacea/scripts/backup.sh verify
~/.config/panacea/scripts/backup.sh restore
```

The drive must be encrypted, checked through `lsblk`, so a plain stick cannot
be mistaken for the backup. Besides the mirror, the drive gets a `system/`
directory holding `/etc/nixriot`, `nixos-version`, `lsblk -f`, `blkid`,
`efibootmgr -v` and `/etc/fstab`, which is what a rebuild needs to come back.

To restore a machine: install NixRiot from the ISO, copy `system/nixriot` over
`/etc/nixriot`, run `rebuild`, then restore your home folder.


`nix flake update` there moves the packages forward, but it only edits the copy:
the next `nixriot-update apply` replaces the whole tree, `flake.lock` included,
so the change is discarded.

Package versions come from the flake's `nixpkgs` input, not from `/etc/nixriot`.
To move them for everyone, run `nix flake update nixpkgs` in a clone of this
repository, commit the new `flake.lock`, and release; installed machines pick it
up with the next update, run from **Settings → Maintenance → Update** or with
`sudo nixriot-update apply`.

Never install or upgrade system packages with `nix profile` or `nix-env`. They
land outside the flake, survive updates unpredictably, and cannot be reproduced.

`nixriot update check` and `nixriot update apply` drive the update pill and
`nixriot-update.service`; the root service still owns the tree replacement and
rebuild. The upstream Panacea updater rewrote the config tree and would fight
the flake.

---

## Personal image

**Settings → Maintenance → Personal Image** builds an installer ISO from this
machine's tree, so a fresh install already has your setup. It carries the
username and hostname from `hosts/installed/local.nix`, the Installs selection
from `features.nix` (Claude, LibreOffice, the games collection and any package
you added by name), and your NixRiot settings from
`~/.config/panacea/settings.json`.

API keys are removed from the copy before the build: `aiKey`, `weatherKey`,
`vpnPreferredClient` and `updNotifiedVer`. Hardware, passwords, SSH keys, the
vault and application data are not carried. The `hardware-configuration.nix`
inside the image is replaced when the installer runs `nixos-generate-config`.

![The Personal Image page in Settings, building an image](docs/img/personal-iso.webp)

The image lands in `~/Downloads` as `NixRiot-<hostname>-<date>.iso`, with a
`.sha256` beside it. Building needs about 8 GB free in `/nix`, 3 GB where the
file is saved, and network access for anything this machine does not already
have cached; expect 20 to 60 minutes. The result is unsigned and is not the
official release.

Booting it asks only for the target disk, the LUKS passphrase and the user
password: the baked username and hostname are reused. Set `NIXRIOT_USER` or
`NIXRIOT_HOSTNAME` at the installer to override them, and use
`NIXRIOT_DISK`, `NIXRIOT_PASSPHRASE` and `NIXRIOT_PASSWORD` for an unattended
install as usual.

The same build from a terminal while it waits for its Go port:

```sh
~/.config/panacea/scripts/personaliso.sh start
```

---

## Advanced: build your own image

To build the image yourself, on any machine running Nix with flakes enabled:

```sh
git clone git@github.com:CyphrRiot/NixRiot.git
cd NixRiot
nix build .#iso
```

The image lands at `result/iso/NixRiot.iso`. It is a hybrid image, so `dd` it to
a USB stick as in Download. Building needs about 40 GB of free space and network
access for the first `nix flake lock`.

The live image is not built from the desktop's kernel pin: an installer meets
unknown hardware, so it runs the newest kernel in the flake while installed
systems keep the pinned one.

`make release` and `make bump` need the dev shell: run `nix develop` first, then
`make release`.

Publishing keeps the current release and the newest existing one, and deletes
the older releases (their tags stay). The list is printed before the
confirmation prompt, and `make publish` prunes the same way.

---

## Troubleshooting

Anything not covered here belongs in a [GitHub
issue](https://github.com/CyphrRiot/NixRiot/issues). If it came from an install,
attach the log.

- **The install failed partway.** Re-run `sudo nixriot-install`; it wipes and
  starts over.
- **No network during install.** The installer refuses to touch a disk until
  `cache.nixos.org` answers. Press `w` at the prompt to run `nmtui`.
- **The install failed and you want to report it.** The entire run is in
  `/tmp/nixriot-install.log` inside the live system. Send it with:

  ```sh
  curl --data-binary @/tmp/nixriot-install.log https://paste.rs
  ```

  That prints a URL on stdout; put it in the issue.

- **The time zone cannot be changed from NixRiot.** The pill runs
  `timedatectl set-timezone` directly. On a generation that still manages
  `/etc/localtime`, that path points into the read-only Nix store and
  `timedatectl` fails with `Read-only file system`. NixRiot sets
  `time.timeZone = null` so `timedatectl` owns the file, and a polkit rule
  allows `wheel` to run `timedatectl`. On an older generation, set it by hand:
  `sudo ln -sfn /etc/zoneinfo/Region/City /etc/localtime`. A rebuild from a tree
  that still sets `time.timeZone = "UTC"` will undo the change.
- **The passphrase prompt did not appear until a key was pressed.** Fixed: the
  boot log used to bury the prompt under kernel messages. On 1.44 or newer it
  appears on its own. If it does not, report the laptop model.
- **The installer stops after `LoaderDevicePartUUID` or `New USB device strings`.**
  The `LoaderDevicePartUUID` lines are harmless noise from the GPT generator,
  which GRUB does not set; the stall itself is usually a bad USB write. Rewrite
  the whole device, not a partition:

  ```sh
  sudo dd if=NixRiot.iso of=/dev/sdX bs=4M status=progress conv=fsync
  sync
  ```

  Verify the ISO signature with `ssh-keygen -Y verify` as in Download, and the
  checksum with `sha256sum -c SHA256SUMS`, then boot UEFI with Secure Boot off,
  and try a second stick before blaming the machine.

---

<a id="final-words"></a>

## Final Words

> _"The blue pill builds a normal Linux desktop. The red pill builds NixRiot.
> The flamingos take neither; they stand on one leg in the salt flats and judge
> both options. The Turing police arrived to inspect the passphrase policy and
> left arguing about whether a four-word phrase is a person. The Matrix wanted a
> subscription and a cloud account. We gave it a pinned flake, a signed tag, and
> a shell that restarts itself without asking permission."_
> The NixRiot Crew

NixRiot is still small, still hand-built, and still runs on a couple of thousand
machines we have mostly never met. If something breaks, the previous generation
is in the boot menu and the updater will not install an unsigned tree. Take the
pill. Keep a backup. Trust the flamingos.

---

## Donations

NixRiot was built by one person. If it saved you time, consider donating
(in Bitcoin):

`bc1q77vh5x2ujgzjesc8s877hsvuzgx8z8m20flww8`

---

## Licence and credits

NixRiot's own code is MIT. Panacea is MIT. OpenRiot is MIT. Wallpapers, fonts,
and bundled assets keep their original authors' terms.

- [NixOS](https://nixos.org)
- [Panacea](https://github.com/EnsixD/Panacea) by EnsixD: the shell NixRiot's desktop is built on, adopted and heavily modified
- [OpenRiot](https://github.com/CyphrRiot/OpenRiot)
