# NixRiot Design

Why NixRiot exists, and what it kept from the desktops before it. The manual is
`../README.md`; the durable internals (decisions, installer contract, update
mechanics, verified package facts, known risks) are in `Internals.md`.

Status: living document. Last updated 2026-12-13.

## Why this exists

NixRiot is the fourth desktop we have built, and the first one whose foundation
we trust.

- **ArchRiot** was an Arch installer with hand-maintained dotfiles. It taught us
  what the desktop should feel like.
- **Omarchy** then covered much of that ground, so we stopped rather than
  duplicate it. What we could not fix on Arch was trust: the AUR means running
  code from strangers, and that is not a defensible default for a desktop you
  have to keep patched.
- **OpenBSD** came next and remains the Unix we trust most, but hardware support
  is narrow and a modern GPU desktop on it is a permanent fight. OpenRiot also
  has a documented Hyprland migration proposal (`docs/Hyprland.md` in the
  OpenRiot tree), blocked on packaging the Hyprland stack in ports and rewriting
  several thousand lines of X11 integration.
- **NixOS** already ships Hyprland, Quickshell, Wayland and the whole graphics
  stack, packaged and tested. Panacea already targets Hyprland.

So NixRiot keeps OpenRiot's taste, drops the OpenBSD-specific plumbing, and lets
Nix own installation and updates. The point is reproducibility: the desktop, the
installer and the update path are all the same pinned inputs.

## Relationship to the parents

| Project | Role in NixRiot |
|---|---|
| **NixOS** (unstable, pinned in `flake.lock`) | Base system, package set, kernel, bootloader, installer tooling |
| **Panacea** | Desktop shell: Hyprland, Quickshell pill, wallpapers, keybindings, palette |
| **OpenRiot** | Feature list, visual language, fish/Helix/Crush defaults, crypto and media tooling, XDG layout |

Panacea's config trees are carried under `panacea/` and every deliberate
difference is recorded in `panacea/LOCAL-CHANGES.md`. Upstream is the reference,
not a build-time dependency.

NixRiot does not fork OpenRiot. It reuses the platform-neutral parts (fish,
Helix, fastfetch, wallpapers, cursors, icons) and reimplements the rest
declaratively.

## Feature parity

"Port" means reimplemented declaratively. "Reuse" means the existing config or
asset is carried. "Optional" means it ships as an opt-in module, off by default.

| OpenRiot feature | NixRiot | Notes |
|---|---|---|
| i3 tiling | **Replaced** | Hyprland via Panacea |
| Polybar | **Replaced** | Panacea pill (Quickshell) |
| Rofi launcher | **Replaced** | Panacea launcher and launchpad, with a curated app list |
| Dunst notifications | **Replaced** | Panacea notification daemon |
| i3lock | **Replaced** | Panacea lock screen, via PAM `swaylock` |
| picom, feh, maim | **Replaced** | Hyprland compositor, hyprpaper, grim/slurp |
| picom rounded corners | **Replaced** | Hyprland `rounding = 8`, matching OpenRiot's radius |
| File manager | **Replaced** | Panacea Files, inside the island, with drag and drop |
| Text editor | **Port** | `gnome-text-editor` for text and config; Markdown opens in Apostrophe |
| fish + prompt | **Port** | Own `fish_prompt` in `home/fish.nix`, coloured from the palette |
| Helix | **Reuse** | nixpkgs `helix` |
| tmux | **Reuse** | nixpkgs `tmux`, with a status-less config |
| Crush | **Port** | nixpkgs `crush`; **Optional** (`nixriot.crush`) |
| fastfetch + motd | **Reuse** | Home Manager, with the NixRiot mark and the local address |
| Bibata cursor, Kora icons | **Reuse** | Packaged assets |
| Nerd Fonts | **Reuse** | nixpkgs fonts |
| Wallpaper sets | **Own** | NixRiot set, `panacea/hypr/wallpaper`, 37 images |
| Screenshots | **Port** | `grim`, `slurp`, `wl-clipboard`, `swappy` |
| Screen recording | **Port** | `wf-recorder` |
| Clipboard history | **Port** | `cliphist` |
| Music player | **Replaced** | Gapless (`g4music`, MPRIS), because the pill reads MPRIS and mpd does not |
| Video | **Port** | mpv with `mpvScripts.mpris`, so the pill sees it |
| System monitor | **Port** | `btop`, themed from the system palette |
| Monero GUI, Bitcoin Core | **Port** | nixpkgs; **Optional** |
| WireGuard | **Port** | `networking.wireguard`, under `nixriot.crypto` |
| Mullvad | **Port** | daemon plus the GUI; **Optional** (`nixriot.mullvad`) |
| Transmission | **Port** | nixpkgs `transmission_4-gtk`; **Optional** |
| Signal | **Port** | Signal Desktop; **Optional** (`nixriot.signal`) |
| LibreOffice, Firefox | **Port** | nixpkgs; LibreOffice is **Optional**, Firefox ships with the Matte Black theme |
| GlyphRiot | **Own** | The seed-phrase glyph tool, `modules/pkgs/glyphriot.nix`, on by default |
| Backup and restore | **Port** | `backup.sh` mirrors the home folder with `rsync` |
| SSH hardening | **Port** | NixOS options; **Optional** (`nixriot.ssh`) |
| XDG user directories | **Port** | Home Manager |
| Crypto config (`crypto.toml`) | **Replaced** | `nixriot.crypto.*` options in `local.nix` |
| Control center | **Replaced** | Panacea settings and quick settings |
| Games bundle | **Optional** | Curated subset, opt-in module |
| Night light | **Port** | `hyprsunset`, off by default, 4000K and `SUPER+N` as OpenRiot used |
| Idle lock | **Port** | `hypridle`: lock after a configurable 5 to 60 minutes, screen blank before it, suspend after it, and a machine with no battery never suspends |

NixRiot also has things OpenRiot did not: a password vault unlocked through PAM,
signed release updates with the update pill, package installs from Settings, a
what's-new window after a release, an installer that builds the target system
from the same flake, per-machine display and monitor configuration, a personal
image built from your own settings, optional OCR, and fingerprint support that
is off until you ask for it.

## Dropped, and why

| Item | Reason |
|---|---|
| `pkg_add` installer and OpenBSD firmware | NixOS has no equivalent and does not need one |
| Xenodm, Xenocara, X11 hardening | The Wayland stack replaces X11 |
| OpenBSD version tracking | NixOS channels and flake locks replace it |
| `openriot` Go installer paths | Nix modules replace imperative installs |
| GRUB and its theme | NixRiot boots with systemd-boot |
| SDDM theme | Autologin means there is no greeter to theme |
| 3D printing (PrusaSlicer, OrcaSlicer) | Cut; not part of the desktop |
| mpd and rmpc | No MPRIS, so the pill and the media keys could not see them |
| yt-dlp | Pulled in a 139 MB Deno runtime for a feature nothing needed |
| QtWebEngine | 419 MB of Chromium for one lazy chat page in the pill |
| Lollypop | Replaced by Gapless, which reads the same library and speaks MPRIS |
| Mission Center | Replaced by btop, which is smaller and already themed |
| Zathura | PDFs open in Firefox; a separate viewer was one more thing to keep |
| Yazi, zoxide, fzf, gurk | Unused; the file manager and the shell cover them |
| rclone, restic | Backup is `rsync`; Proton Drive sync went with rclone |
| The NixOS and Nix manuals | Weight in the image for reference nobody opens offline |
| Chinese, Japanese and Korean fonts | Cut from the base image; add them per machine |
| Zed | Available (`zed-editor`) but not installed; Helix and the terminal are the defaults |

## Non-goals

- Replacing Panacea upstream. NixRiot packages it, it does not fork it.
- Replacing OpenRiot on OpenBSD. NixRiot is the Linux sibling, not a port.
- NVIDIA, ARM, or Secure Boot.
- Being a general-purpose distribution. It is one desktop, deliberately.
