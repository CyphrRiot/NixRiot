# NixRiot releases

## Unreleased

## 5.30

> 🧠 Johnny Mnemonic carried 320 GB in his head and still needed a download. Retransmission now sits behind the Installs switch: pinned to a commit, built locally once, and blocking the peers that deserve it.

- Settings → Installs now lists Retransmission instead of Transmission, with the subtitle `Transmission fork. Takes 5-15 mins to build.`, and keeps the old `transmission` feature key so existing `transmission = true` machines stay installed and switch over.

- Retransmission is a local package pinned to upstream commit `8ea1dbda6c9f244aec1facfb626de2c8fcce969b`; it builds the GTK4 client, daemon, CLI, utilities, and rebuilt web client, and is also exposed as the flake package `retransmission`. `make update` leaves the pin alone, so bumps are deliberate.

- The blocklist works in Retransmission, which replaces the old `transmission_4-gtk` package when the feature is installed. The first install builds locally, about 5-15 minutes depending on CPU; later switches reuse the cached Nix store build.

- Existing Transmission processes are not killed. Close Transmission and open Retransmission; it reads the same `~/.config/transmission` settings and torrents, and `retransmission` now matches the Installs page in Settings search.

## 5.29

> 🎧 The Awesome Mix finally got a favorites button. Play a track, press `f` to stamp it into the list, then let `play-music --favorites` or `--coding` take the mix for a spin; `--shuffle` is welcome to scramble it, and the old hand-written override has left the cassette deck.

- `play-music` now supports `--favorites` and `--coding`, both work with `--shuffle`, and pressing `f` in mpv saves the current track to the favorites list.

- `play-music --favorites` reads `~/.local/share/mpv/favorites.tsv`, while `--coding` reads `~/.local/share/mpv/coding.tsv`; missing paths are skipped, empty lists report an error, and directory playback, album ordering, replaygain, `--art`, and MPRIS are unchanged.

- The new `~/.config/mpv/scripts/favorite.lua` saves timestamp, artist, album, title, and path from `f`, ignores duplicate favorites, and confirms with an OSD message.

- Home Manager removes the old hand-written `~/.config/fish/functions/play-music.fish` override during activation, and the managed `favorite.lua` replaces any existing copy, so mini and every other machine use the same function.

## 5.28

> 🟠 Leeloo Dallas multipass. Every lone window now shares the same fitted frame on every workspace, `SUPER + W` bounces between fit and tiled and back again, and fullscreen comes home to the fit. `SUPER + SHIFT + Enter` keeps its floating terminal centered and floating like a tiny fifth element, untouched by the frame.

- The `Size Window` fit now works on every workspace: `SUPER + W` toggles a lone fitted window between the fit and normal tiled, fullscreen restores the fit on exit, and `SUPER + SHIFT + Enter` stays centered and floating.

- Settings → Windows now calls the card `Workspaces`: a single normal window on any normal workspace gets the fit below the pill and right of the widgets, while multiple windows on that workspace tile normally and other workspaces keep their own fit. Fitted windows are tracked per workspace, and moving a window between workspaces refreshes both.

- `SUPER + W` on a lone fitted window now unfloats it to normal tiled, and pressing `SUPER + W` again floats it straight back into the fitted frame instead of the 50% by 75% centered fallback. Workspaces with multiple windows keep the centered float behavior, and terminal, Transmission and every other normal app behave the same.

- `SUPER + SHIFT + F` fullscreen keeps the fit state and restores the fitted frame when fullscreen exits.

- `SUPER + SHIFT + Enter` (`nixriot-float-term`) is excluded from the fit and the single-window count, so it stays centered and floating; `SUPER + W` recenters it instead of unfloating it.

## 5.27

> 🚀 HAL had one job: keep the old logs out of the pod bay. The shell now sweeps dead Quickshell runtime directories on startup, so a full runtime tmpfs can no longer silence the pill and its shortcuts.

- NixRiot now prunes orphaned Quickshell instance logs and stale runtime links when the shell starts, so repeated shell restarts cannot fill `/run/user/<uid>` and break pill shortcuts.

- Dead Quickshell `by-id` directories and their `log.qslog` files are removed, along with stale `by-pid`, `by-path` and `by-shell` entries; live Quickshell instances and their logs are left untouched.

- `SUPER + I`, `SUPER + U` and the other pill shortcuts no longer fail after old Quickshell logs fill the runtime tmpfs and make the IPC socket unreachable.

## 5.26

> 🔎 Enhance. Enhance. Workspace 1 now frames its lone window below the pill and beside the widgets with a clean 5 px margin, and keeps its cool when the pill hides or returns. A flamingo stood beside the tape measure and declared the spacing immaculate.

- Workspace 1 now has a `Size Window` option, on by default, that fits the lone window below the pill and to the right of the widgets; the empty Scratchpad now says `Super+S or click to type`.

- Settings → Windows gains a Workspace 1 card with the `Size Window` toggle. With it on, a single normal window on workspace 1 is floated into the free area with 5 px gaps from the pill, the widget column, and the screen edges, recalculating for the current display, pill height, widget visibility, and hidden or visible pill.

- Opening a second window on workspace 1 releases the fit so both windows tile normally; closing back to one window puts the remaining window back in the fitted frame. Turning the option off, resetting the Windows page, changing workspaces, or fullscreening the window also releases it.

- The Scratchpad placeholder in both the wallpaper widget and the full-screen overlay now says `Super+S or click to type` instead of `Tap to write notes…`.

## 5.25

> 🤖 Hasta la vista, dead leftovers. The pacman notices, Turkish dictionary, dunst stop and magic-workspace animations are gone; the video player has Previous and Next, and the scratchpad widget grows to a ceiling and scrolls.

- The Files video player now has Previous Video and Next Video controls, the Scratchpad widget expands for long notes up to 360 px, and the remaining Panacea leftovers are cleared out.

- While viewing a video, `Shift + Left` and `Shift + Right`, or the new `Previous Video` and `Next Video` chips, move through videos in the same folder, skipping images and wrapping at the ends; each new video starts playing with fresh trim marks, and plain Left/Right still seeks five seconds.

- The wallpaper Scratchpad card now grows from 140 px up to 360 px as wrapped text needs space, then scrolls inside the existing viewer instead of staying fixed or growing off the screen.

- Removed the dead Panacea leftovers: the pacman/kept-edits notices, dunst startup stop, `PANACEA_WEBENGINE_READY` handling, special-workspace animations, Turkish interface dictionary and SDDM dictionary, stale `LOCAL-CHANGES.md` notes, and the unused `isEn` flag.

- The SDDM greeter now keeps its generated accent and background state under `/var/lib/nixriot/greeter`, owned by the desktop user, and its fallback login name is `user` instead of the upstream author's `ensi`.

- New enterprise Wi-Fi profiles are named `NixRiot: SSID`; existing `Panacea: SSID` profiles still connect, and Forgetting a network removes both names.

## 5.24

> 📝 The polaroids moved off the wallpaper and onto the whole screen. The note opens in the middle, saves itself, and shares the same ink with the widget.

- `SUPER + S` now opens a full-screen Scratchpad overlay with a centered note card, sharing the same note as the wallpaper widget.

- The overlay loads and saves `~/.local/share/panacea/scratchpad.txt`, flushes pending edits on close, and syncs the text back into the widget; Esc or clicking outside closes it, and the card keeps copy, clear and character count controls.

- The old `SUPER + S` special-workspace binding is now reused for the Scratchpad in keybindings, Settings, defaults, settings.json and the README shortcut table.

## 5.23

> 🪟 Toggling a window loose now gives it a room of its own: half the width, three quarters of the height, dead center. Toggle again and it goes back to its chair.

- `SUPER + W` now floats the active window centered at 50% of monitor width and 75% of monitor height; pressing it again unfloats the window back into its normal tiled place.

## 5.22

> 🗂️ The recordings climbed above System on the sidebar ladder. Nobody told them, they just moved.

- `Recordings` now sits above `System` in the Files sidebar instead of below Videos.

## 5.21

> 📹 The recordings finally got their own room instead of camping in Videos. The sidebar now has a key to the door.

- Screen recordings now save to `~/Recordings` by default, with a one-time migration from `~/Videos`; the Record page and the `nixriot record` fallback use the new path, and existing files in `~/Videos` stay where they are.

- The Files sidebar now shows a built-in `Recordings` entry, and activation creates the folder so it appears before the first recording.

## 5.20

> 🔴 Trash used to keep its secrets in grey. Now it turns red when something is inside, and the pinned folders sit above it where navigation belongs.

- Pinned folders now sit above Trash in the Files sidebar, and Trash's glyph and item count turn the critical color whenever the bin is not empty.

## 5.19

> 📌 The sidebar stopped being a fixed menu and started taking requests. A pin holds one folder, remembers it through a reboot, and lets go on a right-click.

- Folders shown in Files can now be pinned to the left sidebar from the right-click menu, and pinned rows can be removed the same way; the list is saved in `settings.json` and survives restarts.

- Pinned entries sit below the built-in places with a pin glyph, skip directories already in the sidebar, and right-clicking a pinned row opens the normal folder menu with Remove from Sidebar added.

## 5.18

> 📐 The filing cabinet was six feet wide and knee high, so the papers lived in a mailbox. Now it stands tall and narrow like a cabinet should.

- The Files page is narrower and taller: 960 px wide instead of 78% of the screen, and 88% of screen height instead of the content-capped 72% stage, so a folder with many files shows about four more rows at once.

- The optional File manager as a window opens with the same 960-wide, 88%-tall proportions.

## 5.17

> 🫥 Nobody ever showed up to the magic workspace, so the workspace and its doorknob left without a forwarding address.

- Spotify is gone from NixRiot: the floating 800x600 window rule and its hidden `special:magic` assignment are removed, and the audio mixer no longer carries an unused Spotify stream icon.

- `SUPER + S` no longer toggles the empty `magic` special workspace: the binding is removed from Hyprland, the Settings keyboard list, the default key map, `settings.json`, and the README shortcut table.

## 5.16

> 🌀 The Spacing Guild folded every glyph into the same box and every label onto the same pixel. Windows travelers now get Rufus, with DD mode waiting if ISO mode folds wrong.

- The Files sidebar and list view now line up their glyphs and labels, and the README recommends Rufus with a DD mode fallback for Windows.

- The Files sidebar gives places and disks the same glyph size, fixed icon column and spacing, and moves the Trash count after its label; list rows center file glyphs in a fixed column so filenames start on the same pixel.

- The README now tells Windows users to write the ISO with Rufus, using DD Image mode if the USB stick will not boot in ISO Image mode.

## 5.15

> 🐇 The Bridge of Death now asks before a nixpkgs update; Telegram takes the seat Claude left, Installs says Removing while it removes, and the feature installer lives through its own switch.

- Long updates now ask for confirmation, the Installs page says Removing while removing, and the feature switch no longer kills itself.

- The Update panel compares the local nixpkgs pin with the remote one and, when they differ, shows a warning that the rebuild can take 10+ minutes on this machine and much longer on older systems. Cancel stops there; only Continue starts the update.

- The Installs progress header now says `Removing <name>` for removals instead of `Installing <name>`.

- Optional Installs now offers Telegram instead of Claude Code: `nixriot.telegram` installs Telegram Desktop, an existing `telegram-desktop` package entry counts as installed, removing it clears that old package entry, and the README now documents Telegram in its place.

- `nixriot-features@` now survives the switch that installs or removes a feature: it is no longer stopped as a changed unit during its own rebuild, and any stale switch transient unit is stopped before it starts, so the state files update instead of rolling back.

## 5.14

> 🖥️ The old server kept its windows, the new server took the grid, and the failed build finally printed its own name instead of hiding behind a red shrug.

> 🎭 Remember, remember, the 96 percent. The boot tree grows its branches, Firefox slips on a Guy Fawkes mask, and the disk alarm stops shouting at ninety.

- Update failures now show the real build error, and terminal launches survive an in-place foot update.

- The updater records the first build or switch error in `/var/lib/nixriot/update-error.txt`, `nixriot update apply` passes it through, and the Update panel prints it instead of hiding behind "The installer failed".

- `footclient` now handles a `foot --server` left over from an older generation: it starts a fresh server from the new foot binary on a clean socket and leaves existing terminal windows running, so `SUPER + ENTER` and `SUPER + SHIFT + ENTER` keep working after updates that bump foot.

- Installed systems now boot through bootvine: a live tree of systemd jobs on the console from the initrd through the switch to the real root, with failed units explaining themselves from their last journal lines, a LUKS passphrase prompt drawn over the tree, and the tree returning for hibernation resume and shutdown. The installer ISO keeps its plain text console.

- The Files disk meter counts used space against the whole filesystem again, and the danger color now waits until 96% instead of firing just past 90%.

- SUPER + D gains a Firefox private row: monochrome Firefox glyph in front, Guy Fawkes mask behind the name, `firefox --private-window` underneath; searching private or incognito finds it.

- The README version badge now reads the latest GitHub tag on its own, and `make ship` no longer rewrites a static version string by hand.

- Nixpkgs moved from 2026-12-16 to 2026-12-26 and home-manager from 2026-12-24 to 2026-12-27. Updates after a pin change download and rebuild far more than usual, so give this one longer than the last few.

## 5.12

> 📼 Tracking adjusted. The picture stopped rolling at the split, and the tape label finally points at the player that is actually installed.

- Gapless lines up under the NixRiot GTK4 theme again: both top bars share one height and blend into the blurred album backdrop, and the album view no longer sits inside a black rectangle with a visible seam.

- SUPER + SHIFT + K opens Gapless again. The music shortcut was still pointing at Lollypop, which left the desktop in an earlier release.

## 5.11

> 🏍️ The opening line finally escaped the CHANGELOG and rode into the Update dialog on a red motorcycle. The change bullets trail behind it, exactly where they belong.

- The Update dialog now shows the release epigraph above the change bullets, so the first line of a release is visible instead of staying hidden in the changelog.

## 5.10

> 📖 The Hitchhiker's Guide remembers the opening line now. The Update dialog stopped throwing the epigraph overboard, so the first clever sentence arrives with the changes.

- The Update dialog now includes the release epigraph, with the leading `>` marker stripped, so the opening line appears above the change bullets instead of being skipped.

## 5.09

> 🖖 Red alert is for photon torpedoes, not Saturday. The date card can finally spell the weekend's name, in a calmer colour.

- The date card now spells the weekday out in full, so Saturday is not abbreviated, and weekends use the same muted colour as every other day instead of bright red.

## 5.08

> 🧁 The Enrichment Center reminds you that the installer now brings its own crates. The cake was never on crates.io anyway.

- The installer ISO pre-seeds mpv-music in its store, so a fresh install no longer builds it or fetches crates from static.crates.io; a slow or blocked crates.io connection can no longer stop the install.

## 5.07

> 🕹️ A strange game. The live image picked 7.3.9 and got EIO. The only winning move is 6.18.

- The installer ISO and installed systems are back on the Linux 6.18 LTS kernel: the live image had inherited 7.3.9, which returned EIO reading store files during initrd activation and left `/sysroot/etc/os-release` missing.

- The latest-kernel option is gone from Settings and the feature state until 7.3.9 has actually been tested: both the ISO and installed systems now pin `pkgs.linuxPackages`, old `kernel` choices are ignored and cleaned up, and the About page still shows the running kernel.

## 5.06

- The mpv config migration builds again: the managed `mpv.conf` is now emitted as an empty file instead of leaving home-manager's `xdg.configFile` without a source, so 5.05's filter removal installs cleanly.

## 5.05

> 🎚️ The equalizer has left the stage. Every song now plays as recorded, without the bonus bass that broke a few of them on the way out.

- mpv no longer applies the tone-curve equalizer by default, so tracks that choked on the filter play cleanly; the `a` EQ toggle in `mpv-music` is gone too. A Media Player or `mpv-music` session that was already open needs one restart to drop the old filter.

## 5.04

> 🔐 The construct finished loading before the door asked for the key. This time the keypad is actually on the screen.

- The boot splash is enabled by default again with a standalone Plymouth theme: the full-screen NixRiot artwork stays visible and the lock, entry box, and password bullets are drawn below it instead of inside Plymouth's stock dialog.

- The initrd now starts Plymouth and its ask-password agent before `systemd-cryptsetup` asks for the LUKS passphrase, so the prompt appears on the splash without pressing Escape; the console prompt remains the fallback if Plymouth fails to start.

## 5.03

- The launcher no longer offers to reboot into other operating systems: `bootos.sh` and its root helper subcommand are gone, since NixRiot owns the disk and boots systemd-boot.

## 5.02

> 🥄 There is no spoon, and there is no files.sh. The file manager's helper walked straight into the Go binary, clipboard in hand, while the Turing police closed one more shell.

- The file manager backend is now `nixriot files`, and `files.sh` is gone: listing, apps and open-with, mkdir and rename, copy and move with conflict modes and progress, extraction, trash, and drive listing, mount, unmount, eject and automount all live in the Go binary.

- The shell now calls the file backend directly with argument arrays, so file names no longer take a detour through a shell, and the copy progress path no longer writes a predictable temp error file.

## 5.01

> 🛰️ The idle daemon had been asleep at the switch, and the record kept spinning to a paused song. One quiet rebuild brought both back in line.

- Idle locking is fixed: rebuilding now reloads hypridle with the new config, finds the Hyprland socket when activation has no instance signature, and falls back to the installed `hyprctl` when `PATH` is minimal. No more stale daemon pointing at deleted scripts and letting the screen blank without locking.

- The music widget record now stops spinning when playback is paused and resumes from the same angle.

- A `play-music` or `mpv-music` session that was already running before the 5.0 update keeps its old input bindings in memory and can still call the removed `smart_volume.sh` helper. Quit and relaunch it once; the new session loads the `nixriot audio smart-step` bindings.

- Version numbering after 5.0 now pads the minor to two digits, so the next releases are 5.01, 5.02 through 5.10, not 5.1 through 5.10.

## 5.0

> 🕶️ The script rack has been unplugged and wheeled into the Matrix. One small binary walked out wearing all their badges, and the Turing police are still checking its papers.

- NixRiot 5.0 consolidates the desktop helpers into one Go binary, `nixriot`, moves the coding agent from Crush to OpenCode, and clears out the dead feature attic.

- `nixriot` now owns recording, app volume and stepped volume keys, brightness, power profiles, night light, vibrance, file and media properties, captive portals, window focusing and smart close, battery history, VPN and Mullvad control, browser profiles, screenshots, the vault, updates, locale, config rendering, key capture, idle suspend, the shell lifecycle, wallpapers and live wallpapers. The shell calls it with argument arrays, runtime and cache state live under the XDG directories, and the Go packages ship with tests.

- Crush is gone and OpenCode is the coding agent under `SUPER + C`. OpenCode comes from nixpkgs through `nixriot.opencode`, the launcher and Installs page know it, old Crush feature and keybinding choices migrate to OpenCode, and the custom tarball, update script and `make crush` hooks have left the building.

- Dead weight is gone: the never-working island quick-file drop panel, the Agents page and its scanner, the OCR button and `nixriot.ocr` option, the browser password scanner, Happ VPN control, unused helpers (`pack_workspaces.sh`, `start_zen_bg.sh`, `battery_mode.sh`, `amd_s2idle.py`, `notify`), migrated forwarders and stale Python caches. Activation prunes the old `~/.local/bin` copies too.

- The shell lifecycle now belongs to `nixriot shell start|restart|lock|suspend-if-away`. The service unit refreshes on rebuild, the lock screen keeps its own wallpaper background and duplicate-lock check, idle suspend reads battery, AC and Hyprland monitor state directly, and key capture resets the Hyprland submap and cancels the pill.

- Wallpapers are all Go now: `nixriot themes` lists and warms thumbnails, adds, deduplicates and deletes custom images, writes old and new `hyprpaper.conf` formats, refreshes the SDDM background, and runs live video wallpapers per monitor with cached posters. Lock backgrounds use the quoted ffmpeg scale filter, so their commas stay where they belong.

- Sound, power and display helpers got the same treatment: recording, app streams, brightness, power profiles, night light, vibrance, battery history and media trim/crop/probe call the binary directly. `pactl` now ships with the desktop, so app streams and the recorder microphone picker actually show what is playing, and the vibrance slider follows the first enabled monitor instead of card zero.

- Security and network plumbing moved to Go without changing the locks: the vault still uses GPG AES-256 with the legacy openssl fallback and atomic saves, the passphrase crosses a 0600 file under the runtime directory, updates check GitHub and drive systemd directly, and VPN handling speaks to NetworkManager and Mullvad without Python. Screenshots freeze, crop and write PNGs in Go, locale updates call `locale` directly, and browser selection now finds Firefox through `XDG_DATA_DIRS`.

- Config rendering and settings got a mop: binds, idle, input, lid, look and monitor files render from Go, legacy bind keys migrate, input has only pointer speed, raw input and reset, Clock lost the two dead date formats, the orphaned Info, raw Keyboard and old VPN controls are gone, and the Niri branches are deleted because NixRiot is Hyprland only.

- The NixRiot character now has its own small pill beside the island, with cursor gaze, blinking, sleep and fullscreen hiding. The Launchpad dropped its hidden-entry scan, and a fresh machine no longer prints a missing alarms file warning.

- Six scripts remain on the payroll for now: backup, the file manager backend, Wi-Fi, boot menu, personal image and palette. Everything else answers to `nixriot`. The Matrix offered a subscription; we kept the source and the receipts.

## 4.44

> 🛠️ One binary walked out of the server room. The retired shell scripts left a forwarding address; Panacea kept the credit line.

- NixRiot now has a single Go helper, `nixriot`, built from `source/`; `sysload` and `weather current|forecast` are its first commands, with the shell calling it directly instead of three shell scripts. Weather's 15-minute cache moved to `$XDG_CACHE_HOME/nixriot/weather` with 0600 files, and both commands have tests.

- Voxtype is gone for real: the script, config copy, Right Alt binds, shell IPC, capsule, Settings row, translations and README row are removed. Nothing was installed, so nothing was lost.

- The date card now covers 23 holidays, adding Martin Luther King Jr. Day, Presidents' Day, Super Bowl Sunday, Labor Day, Columbus/Indigenous Peoples Day and Election Day; Christmas Eve and Dec 26 use the candy cane while Christmas Day gets the gift. README's holiday count and list match.

- The collapsed pill is a rounded rectangle by default at 12 px instead of a 19 px capsule, with a one-time migration for stored 0 values. CPU, memory and GPU percentages are padded to three digits so 8% to 10% no longer nudges the glyphs or clock.

- User-facing Panacea labels now say NixRiot: notification app names, app menu entries, SDDM theme, polkit prompts, fastfetch, the file manager title and Settings labels and translations. Panacea and EnsixD keep the About/Update attribution, credits, code paths, service names and panacea-root unchanged.

## 4.43

> 🎬 The recorder now asks before it rolls: the whole screen, or a window/area you choose yourself.

- Screen recording now opens the Record screen with two choices, **Full Screen** and **Selection**, instead of starting immediately. **Full Screen** records the current display right away; **Selection** dims the screen where clicking a window records that window and dragging draws a custom area, with Esc or right-click returning to the Record screen. Pause, Finish and recordings folder behave as before. New recordings are saved as nixriot-<date>-<time>.mp4.

## 4.42

> 🎁 No API key under the tree this year, just a tiny holiday badge in the corner and a floating window that knows how to nudge.

- The date card now wears a holiday glyph in its upper-left corner, 22 px and clear of the edge: 17 dates across the year from party-popper on New Year's Day to candy cane on Christmas (Dec 24-26), with the Easter rabbit, Halloween pumpkin, Thanksgiving turkey, and even a taco for Cinco de Mayo. Lunar holidays stay out until someone hands us a calendar table.

- ALT has one job and it is windows: ALT + SHIFT + arrows nudges the active floating window by 30 px, with key repeat, in the keybinding settings and default binds; resize stays on ALT + arrows and half-screen snaps on SUPER + ALT + arrows. The power menu default is back to SUPER + Escape, so ALT no longer moonlights as a delete key.

- Settings → Appearance → Weather no longer asks for an OpenWeatherMap key, and weatherKey is gone from the shell config; a city alone drives Open-Meteo's ECMWF current conditions and forecast. Old keys sitting in settings.json are ignored, the Appearance hint now asks for a city, and the weather request path is one provider shorter.

## 4.41

> 🧥 The thermometer reports the number. The wind reports how it feels, and now the card does too.

- The weather card now shows a Feels like line above the city name, with the temperature value in the same bright white as humidity and wind while the label stays muted. The thermometer number is no longer the only opinion in the card.

## 4.40

> 🪪 The clock checked its badge this morning. It is official now.

- The digital clock's nameplate now shows the running NixRiot version next to NIXRIOT, read from /etc/nixriot-version, so the widget matches the release the machine is actually on; if the version file is missing it falls back to plain NIXRIOT. The clock is no longer coy about which timeline it is in.

## 4.39

> ☁️ The clouds were real all along. The old forecast model owes them an apology.

- Weather now asks Open-Meteo for its ECMWF model for both the current reading and the forecast, instead of letting the OpenWeatherMap key branch call a 25,000-foot overcast Clear Sky. The high cloud deck over the valley finally gets a name.

- RAIN in the weather widget is now the current hour's precipitation chance from the hourly forecast instead of today's daily maximum; the daily maximum stays as the fallback. The next hour no longer has to share a percentage with the whole day.

- The degree symbol on the weather card has moved up to the top of the dot-matrix numbers, where it belongs, instead of loitering halfway down the temperature.

- Crush moved from 1.2.0 to 1.2.1.

## 4.38

> 🖤 Tokyo Night, but the lights are off in the server room.

- Helix now wears the NixRiot Tokyo Night theme: the same familiar syntax colours and statusline accents on a deep `#0a0a0a` canvas that matches Text Editor and the terminal, so the editor no longer looks like a billboard in a blackout. The server room finally matches the rest of the desk.

- Clicking Connect in the Mullvad page now keeps the button on **Connecting…** and disabled while the daemon negotiates the tunnel, then flips to **Disconnect**; a failed attempt drops back to **Connect** instead of holding the button hostage for 25 seconds. The daemon negotiates, the button waits, nobody clicks twice. The tunnel remains yours.

- Plugging in a second monitor no longer restarts panacea-shell and clears the table: the monitor-return restart fires only when the newly added output is the only monitor left, so the TV still comes back from zero outputs while a second display just rebinds. The shell has learned the difference between a rescue and a crowd.

- The Mullvad opt-out card now tells the truth: remove `nixriot.mullvad = false;` from local.nix and update, with **Generate an Account Number** still on hand. The misleading **Open Installs** button and the leftover mullvad feature plumbing are gone; Installs is for apps, not half-remembered VPN toggles.

- Every package moved: home-manager from 2026-12-23 to 2026-12-24. Updates after a pin change download and rebuild far more than usual, so give this one longer than the last few.

## 4.37

> 📺 The monitor came back online. Neo did not have to climb down the rabbit hole to turn the pill back on.

- A monitor coming back now restarts the shell automatically instead of leaving the pill as an invisible guest on Quickshell's placeholder output. Hyprland's `monitoradded` event is the trigger, with an 800 ms delay and a 2 s boot grace so ordinary startup cannot loop; `monitorremoved` no longer needs a counter or a FALLBACK guess. Proven live by creating and removing a headless output: the shell PID changed once, layers came back, and the desk stayed on the same monitor the whole time.
- Clicking Connect in the Mullvad page now says **Connecting…** and disables itself while the daemon negotiates the tunnel, instead of looking like the click went into the void; a stuck attempt clears after 25 seconds and a real failure shows the daemon's own message. **Reload** does the same with **Reloading…** while it hops to the next relay in the current city. The Oracle sees all states; it just forgot to render two of them.

- Crush moved from 1.1.0 to 1.2.0.

## 4.36

> 🛰️ Mullvad is no longer a guest. It lives here now.

- Mullvad is installed by default on every NixRiot machine: daemon and `mullvad` CLI, no Electron, no opt-in toggle in Installs. The native Settings → Network → Mullvad manager is there from first boot; existing account, relay, Auto-connect and Lockdown state is picked up where the daemon left it. Set `nixriot.mullvad = false;` in `local.nix` if you want it gone. The Agents keep a spare key under the mat.

## 4.35

> 🕶️ The Matrix does not need an Electron window to keep your tunnel alive.

- Mullvad is now a native part of NixRiot, no Electron anywhere. The GUI package is gone; the daemon and `mullvad` CLI stay, and **Settings → Network → Mullvad** does the job: status, connect and disconnect, account with masked number and 15-second Reveal, expiry and expired warnings with Add time, country/city dropdowns prefilled from the current constraint, Auto-connect, Lockdown mode, LAN sharing, Refresh to pull the latest relay list and Reload to hop to the next relay in the current city.
- The generic VPN settings page is gone; the Network group is just Networking and Mullvad. If Mullvad is not enabled yet, the page still appears and tells you to Generate an Account Number on mullvad.net (no Linux app download needed) and points to Installs. The island VPN chip opens the Mullvad page and its power button still controls the daemon directly.
- Mullvad actions no longer leave "Setting relay location…" on screen forever, relay failures surface the daemon's real message, and an account with no time left is flagged in red with Connect and Reload disabled until time is added. The Agents checked the tunnel from their side; it is clean.

## 4.34

> 🎧 The Matrix reloaded the shell and forgot your headphones. No more.

- Picking an output in the island now writes the choice into WirePlumber's memory as well as the shell's, so when panacea-shell goes through its reboot ritual or an update reruns the simulation, playback stays in your headphones instead of briefly escaping through the laptop speakers. Headphones survive shell restarts, updates and the next boot. The Agents had nothing to do with it.

## 4.33

> 🌫️ If a track plays in a browser tab and nobody hears it, does it show up in the pill?

- Paused browser tabs no longer pretend to be music. Firefox was publishing an MPRIS entry for a paused X post, and the shell's fallback picked it up as "now playing"; browser players are now ignored while paused, so the X thread stays in the browser where it belongs. An actually playing browser video still shows.
- The music widget disappears entirely when there is no track instead of hanging around saying "No media" and "Start player". It returns the moment a player has a title, playing or paused, and folds away when the metadata goes. The flamingos prefer an empty deck to a card full of apologies.

## 4.32

> ⬛ Silence is golden, and blank.

- The island's waveforms now use the same LED columns as the widget: the seek strip in the expanded media card and the tiny wave in the collapsed pill both draw stacked 4×3 blocks with a bright top cell.
- No music means no dots. LED columns can now light zero cells, so when playback stops or sits in silence the visualizer fades to completely blank instead of leaving a row of stray pixels behind. The flamingos salute the empty space.

## 4.31

> 💡 Thirty-two tiny equalizers walk into a bar. None of them are bars anymore.

- The music widget visualizer is now a proper LED meter: 32 columns of stacked 4×3 pixel blocks, dim lower cells and a bright top cell, 5 levels tall, white and wide-gapped. `WaveBars` gained a `style` switch so the island's mini wave keeps its plain bars while the widget gets the LED columns. The flamingos are calling it the studio console look.

## 4.30

> 🩹 A hand-written mpv.conf walked into a managed one.

- The new mpv tone curve now force-manages ~/.config/mpv/mpv.conf, so updating a machine that had its own hand-written mpv.conf (like mini after testing the equalizer) no longer fails the home-manager activation and aborts the switch. The managed file wins and brings the same +2 dB low shelf and +1.5 dB high shelf, plus the a toggle in mpv-music. The flamingos call that a migration with extra bass.

## 4.29

> 🎧 The title scrolls, the lines sing, the bass is polite.

- Long track titles in the island's media card no longer wrap into three lines and shove the controls around. Newlines from stream metadata become spaces, the title stays one line and gently scrolls like a music player when it is too long, and the artist stays a single elided line.
- The widget visualizer became thin white lines: 32 two-pixel bars with wide gaps, centred with integer widths so nothing clips off the right edge, in the island's full foreground colour instead of the dim grey, sitting clear of the platter and bottom edge.
- Audio has a mild tone curve for everything mpv plays: +2 dB at 100 Hz and +1.5 dB at 8 kHz, written to mpv.conf for Media Player, mpv-music and play-music. Press a in mpv-music to toggle the chain on and off. The flamingos describe the result as warm, not muddy.

## 4.28

> 🎚️ Now you can watch the music too.

- The music widget grew a visualizer along its bottom edge, the same cava-driven wave bars the island uses, 28 white bars dancing across the card while a track plays and settling when paused. The card is a little taller to give it room. The flamingos have been staring at it for an hour.

## 4.27

> ⚪ White is a colour too.

- Home-manager moved from 2026-12-16 to 2026-12-23, refreshing the user-level modules and config plumbing. Nixpkgs, the kernel and system packages did not move, so this update is small and quick.
- The music widget's progress bar traded its harsh alarm red for a clean white fill, which fits the card much better than the old siren.

## 4.26

> 📐 Alignment is a lifestyle choice.

- The weather widget finally lines up: temperature and degree centred in the left half, icon and condition centred in the right half, location centred below the temperature, and humidity, wind and rain chance sitting on the right of the bottom row. The temperature sits a little lower so it looks vertically centred instead of perching.
- Date and clock cards got a typography pass: the weekday above the date, the month below it, NIXRIOT above the time and AM/PM below it are all centred now. The dot figures are a touch smaller so 10:04 has breathing room instead of touching both edges, while the weekday and AM/PM are slightly larger.
- The alarm got a new 16-second digital alarm clock ring instead of the short bell, and the repeat loop now matches its length so it plays through before starting again rather than cutting itself off.

## 4.25

> 📺 The TV went to bed. The pill woke up on its own this time.

- When every monitor disappears and comes back, the shell now checks Hyprland's live monitor list and restarts itself once if it was left stranded on Qt's placeholder screen. The mini PC behind the TV survives another night of the screen going to sleep; the flamingos can stop standing in front of the HDMI cable.

## 4.24

> 🫆 Your finger is now a password. The password is still a password, because we are not monsters.

- Fingerprint readers are first-class now: plug one in and **Settings → Security → Fingerprint** appears by itself, last tab in Security. No Nix edits, no rebuild. Unplug it and the page politely vanishes.
- Enrollment is right there: about ten touches, plain instructions ("Touch the reader, then lift, then touch again"), live progress, Remove per finger, and Add another. One switch, **Use fingerprint for login and sudo**, covers login, sudo, polkit, SDDM and the lock screen. Password is always the fallback.
- The PAM gate is smarter than the lid: shut the laptop and fingerprint is skipped, straight to the password, because the reader behind a closed lid cannot answer. Delete the last print and the switch turns itself off. Readers libfprint does not know say so instead of pretending.
- Polkit prompts raised from Settings now appear as a centred overlay instead of replacing the Settings page, so authenticating to enroll a finger no longer looks like a crash. The current Settings page survives the round trip.
- The README caught up: fingerprint docs, the Security grouping, the current widgets and weather, and a lot more Matrix, Turing police and flamingos.

## 4.23

> ☀️ A rounder sun and better-mannered capitals.

- Weather descriptions are title-cased now: Clear Sky, Partly Cloudy, Rain Showers, instead of the API's sleepy lowercase. The widget and Weather Details both say it nicely.
- The weather widget uses the crisp font icons instead of dot-matrix bitmaps, so every condition matches Weather Details, and Clear Sky got a round bright sun with dotted rays rather than a spiky star. The pill follows the same mapping.
- The temperature degree sign is a proper round glyph again, a bit larger and sitting higher next to the dot digits, and the weather card got extra bottom padding plus a little more height so RAIN no longer rests on the border.

## 4.22

> 🌤️ One widget to weather them all. 🎵

- The date and clock cards finally match: same dot size, NIXRIOT tucked into the top corner like the weekday and AM/PM sitting at the bottom left like the month. No more lopsided centre row.
- Weather is now one full-width widget instead of two half-cards and a system-rings panel nobody asked for. Temperature uses the big dot digits with a proper round degree sign, the cloud icon is larger, and Humidity, Wind and Rain chance sit along the bottom with the location. Rain chance comes from the forecast.
- No city or ZIP means no weather widgets at all, instead of two cards of polite dashes and a system monitor in disguise.
- The music widget's record is clickable to pause and unpause, the playing dot is now green instead of alarm-red, the fallback music glyph is bigger and no longer skewered by the spindle hole, and the 45 RPM label is 20% larger and perfectly centred on an even pixel size. The flamingos have strong opinions about turntable alignment.

## 4.21

> 🔑 Your disk, your passphrase.

- The installer no longer refuses a short LUKS passphrase. It still says plainly when a passphrase is shorter than 12 characters or not several words, but the warning does not stop the install; empty and mismatched entries are still rejected. The operator sets the threshold, and the flamingos have updated their password manager.

## 4.20

> 🪟 Less clutter, more focus, same flamingos.

- The music widget lost its giant transport buttons and the bright-as-a-headlight Play button. Prev, Play and Next are gone from the card; the widget already tells you what is playing, and the card is 44 pixels shorter because of it.
- Desktop widgets now stack in a sensible order: date and time, weather, alarms, pomodoro, music, then the scratchpad. Everything else keeps its spot.
- Hovering or clicking widgets no longer steals keyboard focus from the floating window you are working in. The widget layer asks for no keyboard focus until you start typing in the scratchpad.
- The LUKS installer is back to cryptsetup's full calibrated argon2id memory cost (1 GiB) instead of the pinned 256 MiB that weaker installs got. New installs are memory-hard again; the header backup stays.

## 4.19

> 🐚 New shell, same desktop, finally loaded.

- Updates now restart the desktop shell themselves instead of leaving the old one running until the next reboot. A pill update or nixriot-update apply picks up new shell code straight away, no logout and no TV unplugging required. The flamingos were wondering why the new curtains were still in the box.

## 4.17

> 🐧 Seven is the new six, or six is the safe seven. Pick your fighter.

- NixRiot now defaults to the newest mainline kernel, 7.x, for faster filesystems, newer GPU drivers and newer laptop hardware support. At the moment that is 7.3.9, and 7.4 hops in on the next package update.
- There is a Kernel setting under Settings, System, with Latest (7.x) and LTS (6.18) to choose between. Switching rebuilds the kernel and asks for a reboot; the running kernel is shown right there.
- Switching branches no longer trips over the feature writer forgetting to quote strings in features.nix. LTS is now actually written as LTS, and the previous kernel stays selected when a rebuild fails for real. The flamingos picked Latest and are already rereading their filesystem benchmarks.

## 4.16

> ⏰ Wake me up when September ends. Or every Thursday. Your call.

- Alarms can now repeat weekly and monthly, not just daily and once. Pick the day and time, then choose Once, Daily, Weekly or Monthly from the four chips at the bottom of the picker. Weekly keeps the same weekday and clock time; monthly keeps the same date of the month.
- A monthly alarm on the 31st rings on the last day of shorter months (February 28 or 29, April 30) and hops back to the 31st when a long month returns. Missed occurrences while the machine was off are skipped to the next future one, so you do not wake to a pile of stale alarms.
- Each repeating alarm wears its own badge in the widget: repeat arrows for daily, a weekly glyph, and a calendar page for monthly. Once stays badge-free.
- The picker's repeat chips got their own row above Cancel and Confirm, and the time row got a little more breathing room, so PM no longer leans past the border. The flamingos are firmly against alarms before 10 AM and are reviewing their legal options.

## 4.15

> 🌗 It was dark all along, you just needed a fresh pair of eyes.

- Updates now restart the GTK portal if it is running, so file dialogs and other GTK popups stop showing yesterday's theme until the next reboot. The flamingos noticed immediately and have been admiring their dark reflections ever since.

## 4.14

> ⏰ Rise and shine, without the ice pick.

- The alarm has a proper alarm clock ring now instead of a six-second high-pitched screech with a twenty-second silence in between. It is a real alarm bell that loops steadily until you get up and dismiss it. The flamingos hit snooze four times and are not sorry.

## 4.13

> ⏰ Alarms have their own drawer now.

- Alarms moved out of settings.json into ~/.config/alarms.json, where user data belongs. Resetting your settings no longer wipes your alarm clock, and existing alarms are packed up and moved over on the first start. The flamingos set theirs for 6 AM and went back to sleep.

## 4.12

> ⌨️ No mouse, no problem.

- Super+U followed by Enter or Space now checks for an update, and if there is one, the same Enter takes the Update button. The Update page picks the right button to focus and moves to Update by itself when a check finds something. Mouse optional, coffee still required.

## 4.11

> 📺 The TV came back, and so did the pill.

- If every display disappears and comes back, the shell now finds the new screen again instead of staying invisible on Qt's placeholder output until someone restarts it. The mini PC behind a TV no longer loses its pill when the TV is switched off and on.
- Touchpad taps are off by default. A bug in libinput 1.33.0 could abort the whole compositor when palm detection and a tap overlapped on a ThinkPad T14, and the tap state machine is the thing that crashes. Click the buttons, or wait for a fixed libinput. The flamingos 🦩 recommend two-finger scroll and a firm press.

## 4.10

> 📝 Words, finally polite.

- Every Settings page has a plain-English subtitle now. "Version, and installing a newer one" became "Check for a newer release and install it", and a dozen others lost their riddles. The shells are no longer cryptic.

## 4.9

> 🎛️ A calm little dashboard.

- The pill shows CPU and memory as two tidy glyphs with percentages: a processor and a memory chip, full-size, each in its own fixed lane. No temperatures, no GPU clutter, and no jitter when the numbers grow a digit. The flamingos are zen about it.

## 4.8

> 🎞️ A little polish on the moving pictures.

- Media Player now uses uosc, a one-megabyte Lua script that gives mpv a modern hover bar with a real timeline, and a right-click menu for playlist, chapters, audio and subtitles. No new runtime, no Deno, no yt-dlp, and the grim reaper of 2 GB closures stays retired. Hover the bottom of a playing video and see for yourself.

## 4.7

> 🦩 The search box waddled home to the top.

- Super+D puts the launcher back where the pill lives: the pill steps aside while you search, the card takes its place at the top of the screen, and the pill returns the moment you pick an app or press Esc.
- Every search starts fresh. Type sig, close it, open it again, and the box is empty instead of holding onto last time's clue. The flamingos call that closure.
- App rows are all cut from the same cloth now. The bit under the name is gone, so no more wondering why Transmission gets a subtitle and the terminal gets none.
- mpv stops calling itself "mpv Media Player" in the launcher and the Open With list. It is plain Media Player now, which is what the rest of the desktop calls it.

## 4.6

> 🖼️ Three more horizons.

- Three new dark mountain wallpapers join the set as 15, 16 and 17. Seventeen images now, still under four megabytes.
- Super+D starts with an empty search box again, instead of remembering what was typed the last time the centred launcher was opened.

## 4.5

> ⌨️ Every key is back on the cheat sheet.

- The shortcuts sheet shows every binding again. It had gone blank because a settings change stopped falling back to the shipped defaults for keys that were never customised.
- The shortcuts sheet also has a proper outline now instead of a borderless dark card.

## 4.4

> 🩹 Small things that were quietly broken.

- Thumbnails in the wallpaper view and the lock screen background now refresh when a wallpaper is replaced, even when the new file lands with the same name and the same store timestamp. Previously the picker kept showing the old previews after a wallpaper update.
- Moving the pill between the top and the bottom of the screen no longer leaves it stretched from one edge to the other. The position picker restarts the shell so the island is rebuilt for the chosen edge.
- If a newer release removes the wallpaper a machine had selected, the desktop falls back to the default wallpaper on the next activation instead of coming up with nothing.

## 4.3

> 📦 Less to unpack.

- Updates stop downloading the whole repo history. The updater now grabs only the current tree and the release tag it is about to verify, which cuts every update's download from tens of megabytes to a few.

## 4.2

> 🌄 A fresh sky above the same watcher.

- The wallpaper collection is back to fourteen images. Twelve new dark mountain scenes replace the old repeats, and the two favourites from the previous set stay. The whole set is a fifth of the size it was, so updates carry much less wallpaper.
- If your wallpaper was one of the removed ones, pick a new one from the wallpaper view; your current choice is kept per machine, so it only changes when you choose.

## 4.1

> 🎯 Dead centre.

- Super+D opens a launcher card in the middle of the screen now, like OpenRiot had, instead of folding out of the pill. Bigger type, eight rows, Esc or a click outside closes it. The launchpad is also loaded on first open instead of at startup, which saves memory until you use it.
- The flamingos 🦩 approve of the new centre-stage perch.

## 4.0

> 🪶 Lighter while it sits.

- The shell is quieter at rest. Wifi status refreshes once a minute instead of every fifteen seconds while the island is closed, the VPN poll backs off when there is no VPN or the island is closed, the fullscreen check listens to Hyprland events instead of asking every five seconds, the wired-network probe runs every thirty seconds instead of every three, and the clock only recomputes when the minute changes. Idle CPU halves.
- The shell is lighter too. The launchpad is no longer preloaded at startup, which costs about 17 MB until it is first opened.
- The wifi status script asks NetworkManager twice instead of six times, cutting each refresh from 115 ms to 47 ms.
- play-music orders albums by their release year now, so an artist plays in chronological order instead of alphabetically by folder name.

## 3.36

> 🔊 Every press counts.

- Rapid volume key presses no longer cancel each other. Volume is now moved in 2.5% steps relative to where it is, and the script runs one press at a time, so holding or tapping the keys lands every step instead of losing most of them.

## 3.35

> 📀 One album at a time.

- play-music now takes an artist folder, not just a single album. It walks the subfolders, plays each album in full, tracks in order, and albums in folder order. Folders with no track tags still work and sort by name.

## 3.34

> 🙏 Standing on a shell.

- Credits are clearer. The README, the About page and the Update view now say the shell started as Panacea, by EnsixD, and has been heavily modified since.
- Local builds stopped copying the Crush transcripts into the build directory, so a local rebuild is about 600 MB lighter on disk.

## 3.33

> 🎨 No more ghost cover art.

- The now playing widget no longer keeps the last album art after playback stops. It says No media and shows nothing, instead of No media over an old cover.
- Volume changes go in 2.5% steps instead of 5%, in the volume keys and in the music player alike, speeding up to 5% and 10% while a key is held.

## 3.32

> 🧵 The label finally fits.

- The Pack workspaces row in the island no longer cuts off its description; the text wraps and the row grows to fit.

## 3.31

> 🧽 Nothing left to chat about.

- The chat tab is gone for good. Its page, its script, the file picker it used to attach files and the agent-event feed behind it have all been removed, along with the API fields in Launcher settings. Agents in the launcher stay where they are.
- The launcher no longer carries the disabled Ask AI entry or its script.
- Hardening: the kernel ignores IPv6 redirects, keeps a stricter perf policy, locks kexec until reboot, no longer autoloads line-discipline modules from a tty, drops packets aimed at TIME_WAIT sockets and protects FIFOs in /tmp. Next boot also stops merging slab caches and refuses to load seventeen unused protocol modules (DCCP, SCTP, TIPC, the old LAN stacks, CAN, ATM, FireWire).
- The Bluetooth pairing agent can no longer linger. Connecting outside the two-minute pairing window starts it for that connect only, and it stops when the connect finishes or after two minutes at most.
- Wifi status polling stopped forcing a fresh scan on every tick, so the network list settles instead of churning.
- Switching themes writes the wallpaper config through a temporary file and renames it, so hyprpaper can no longer catch an empty config and leave a black background.
- A dozen dead leftovers are gone: the unused QML components, the old installer's manifest helper and the chat page's co-conspirators.

## 3.30

> 🧹 A tidy flake, and a smaller demo.

- The flake got lighter to read. The host configurations share one helper instead of copying six lines each, a package output nobody used is gone, and the values the flake handed to the desktop setup are read from the system configuration directly.
- Updating now moves nixpkgs and home-manager on their own. The music player's compiler pin only moves when asked for, which is what keeps its four-minute build off every update.
- The example configuration used by `make build` no longer turns on a Bitcoin node, a Monero wallet or Transmission. Those are options, not defaults.
- Crush updates land in both the local build and the update command, and each bump writes its own line here.

## 3.29

> 🦀 The crab stopped rebuilding.

- Updates stopped recompiling the music player. Every package move used to change the compiler it was built with, so each machine spent four minutes building mpv-music from scratch. Its toolchain is pinned separately now, and it is reused until someone deliberately moves that pin.
- The alarm hour spinner wraps both ways: 12 plus one is 1, and 1 minus one is 12, like the minutes already did.
- The changelog writes its own line when Crush moves to a new release, so a bump no longer ships without a note.

## 3.28

> 🧘 The pill stopped fidgeting.

- The clock in the pill holds still while the CPU percentage changes. The load readout grows by a character when it goes from 8% to 12%, and the whole row used to re-centre around it, shifting the time, the day and the workspace sideways every few seconds. Each of those now sits in a fixed-width slot.
- The pill samples the load every ten seconds instead of every five, and the island every three instead of every two. Same numbers, a third as many process spawns, and nothing twitching between them.
- Every package moved: nixpkgs from 2026-12-13 to 2026-12-16, home-manager from 2026-12-15 to 2026-12-16. Updates after a pin change download and rebuild far more than usual, so give this one longer than the last few.

## 3.27

> 🧹 The widgets were wearing a coat of paint nobody ordered.

- The desktop widgets are their own colour again: solid desktop background, no wash of colour over the top. A rim was being drawn across every card at rest instead of only under the pointer, and with a translucent card underneath it the whole thing read as a lighter blue-grey, worst of all on a bright wallpaper.
- The alarm spinner has room to breathe: the minus and plus buttons no longer touch the numbers.
- The Glass opacity slider now only governs the pill, the island and the big panels. The widgets do not follow it any more, because they were never meant to be glass.

## 3.26

> 🔋 Two batteries' worth of honesty: one in the panel, one in the setting.

- The Bluetooth page shows each device's charge next to its name, right where you already look for that device. It appears only when the device reports it, so the mouse shows a percentage and the keyboard, which says nothing, does not.
- How glassy everything is became one setting instead of a hardcoded number. Settings has a Glass opacity slider, so a bright wallpaper can be tamed on one machine without changing the other.
- The default is a little darker than what shipped in 3.25. If a machine already saved a value, the slider there wins, so the default only reaches machines that never touched it.

## 3.25

> 🪟 Not glass, but you can see through it, and that is the point.

- The pill, the island, the widgets and the bigger panels are one material now. Each is the desktop background at ninety percent, so a bright wallpaper shows faintly through and the edges come from what is behind them instead of from a line drawn round them.
- The widgets keep a thinner glass than the pill on purpose, since they sit on the wallpaper rather than over your windows, and they now carry the same one-pixel edge as the pill whether you hover or not.
- Settings, the run dialog and the update notes joined them, so opening one of those no longer drops you back onto a black rectangle.

## 3.24

> 🔔 The alarm went off. So did the styling.

- The alarm popups wear the same border as the windows now: a 2px diagonal gradient in the desktop's teal, blue and purple, with a slightly lifted background behind it. The popup that rings pulses while it waits for you.
- Confirm is the gradient itself rather than a tinted box, so the primary action is obvious at a glance.
- The shell picks up a shipped unit file when it restarts, not only when you log in. That is what stopped the pill coming back after a crash on 3.21.
- make local now restarts the shell after the switch, so QML edits appear on screen instead of waiting for the next login.

## 3.23

> 🔁 Restarting something only helps if it reads the new instructions.

- The desktop shell picks up systemd's updated unit file when it starts, not only when you log in. Before this, a shell that crashed after an update came back using the settings from before that update, which is how the pill failed to return at all on 3.21. A restart now fixes things instead of needing a logout.

## 3.22

> 🧯 A crash mid-update used to leave a lump in the road that nothing could drive over.

- A machine that was interrupted in the middle of an update now cleans up after itself. The half-finished swap left a temporary directory behind, and every later update then refused to run, saying it could not overwrite a directory with a directory. That leftover is removed at boot now, so the next start heals it.
- If your updates are already failing with that message, remove it once by hand and everything after that works: sudo rm -rf /.bin.tmp

## 3.21

> 🔌 The pill stayed dark because it was looking for a library that had moved.

- The desktop shell comes back after an update again. It held the path to one of Qt's libraries from the moment you logged in, so after an update moved that library the pill could not restart, and stayed gone until you logged out. It now reads the path from the running system every time.
- The shell also sweeps up any leftover drive-watching processes when it starts, instead of leaving one behind per restart.

## 3.20

> 🧹 The install went on a diet. Nothing you use got eaten.

- The install is about 380 MB smaller. A pin that put the whole of nixpkgs' source code inside every machine is gone, and so is the video player that was quietly dragging in a JavaScript runtime and a YouTube downloader with it.
- Celluloid is gone, and video files open in mpv instead. It looked small and was not: it pulled yt-dlp, which pulled Deno, 170 MB of runtime for watching streams nobody here opens.
- mpv itself no longer carries YouTube support. Two lines of config replace it if that ever changes.

## 3.19

> 📻 The player was quiet on every frequency the island listens to.

- The terminal player shows up in the island and the music widget now. It runs its own plain mpv, which had no MPRIS bridge, so the island had nothing to listen to and stayed empty while music played. The bridge is handed over explicitly, so the island gets the track, the artist and the cover while it plays.
- music starts unshuffled. The player's own default is shuffle on, which made picking an album play it in random order, so the setting now says no explicitly.

## 3.18

> 🎧 A crate arrived. It plays records, and it did not bring TeX.

- Music in the terminal is a real player now. music opens mpv-music, which indexes your whole library in a couple of seconds and gives you folders, tracks, playlists, tag search, radio and stream URLs in one screen, with the current track, album and progress drawn underneath. play-music is untouched and still plays a folder in track order.
- Your keys still work. d and u change the volume through the same smart script, n skips, and the angle brackets seek, because mpv-music hands its mpv the same input file play-music uses, rather than mpv's built-in deinterlace toggle.
- Shuffle and ReplayGain are its own settings now, so albums level out the same way they do on the desktop.
- Built from the crate source rather than a prebuilt binary. It compiles once per machine, about four minutes, and then never bothers you again.
- The picker is a folder browser: pressing Enter on an artist plays that folder straight away, which is either exactly what you wanted or startling, depending on the day. Use Track Mode when you want one song.

## 3.17

> 📦 The big one was not the update. It was one editor nobody opened.

- Apostrophe is opt-in now, and it is why the last update was enormous. The markdown editor carries 2.5 GB of TeX Live, plus webkit and a spelling engine, for 3.6 GB on every machine with apps enabled. Nobody asked for a LaTeX toolchain. Machines that want it can switch it on in Installs, and markdown files open in Text Editor by default.
- Updates that move every package now say so in their own notes. A release that bumps nixpkgs rebuilds and refetches far more than one that changes a line of text, so it announces itself instead of just taking twenty minutes.
- Panacea Files is what opens a folder from another app again. The desktop entry for it was never installed, so double-clicking a directory in Firefox or a file manager did nothing at all.
- The Display settings actually write a monitor file. The script that does it had been truncated by a translation pass long ago, so it failed to parse and both Apply and Reset did nothing at all.

## 3.16

> 🔀 Shuffle is a button, not a default. The alphabet is not a track list.

- play-music plays an album in track order now. mpv expands a folder in whatever order the filesystem hands over and has no sort option at all, so the playlist is sorted by the track tags before playback and each album plays as it was pressed.
- The terminal output is quieter. The redrawn status line and progress bar are gone, and each track prints one line with its title instead of a file path.
- Alarms fire through a restart or a resume. The old one-shot timer could be spent and never re-armed, which is how a 2:30 PM alarm stayed silent, so a thirty second check now catches anything due, at worst half a minute late.
- Updates work out their own disk space. The installer used to demand a flat 6 GiB free, which a small disk cannot offer even when the update would fit, so a healthy machine was told to free space it did not have. It measures the running system now and asks for one more copy of that, and quotes both numbers if it really is too tight.

## 3.15

- The volume keys in play-music survive updates again. The keybind file sat outside the directory the installer refreshes, so every update quietly deleted it and d fell back to deinterlace.

## 3.14

> 🔁 Same song, same volume. Different song, also the same volume.

- The record in the music widget shows the album artwork filling the disc again. Covers that were not square used to sit letterboxed inside it, with black bars down each side.
- play-music honours the ReplayGain tags in your files, so shuffling no longer swings from inaudible to deafening between albums. It is per track rather than per album, because shuffle crosses albums.

## 3.13

> ⏰ Red LED numerals, and no snooze button. The machine will wake you, and it will not negotiate.

- Alarms are a desktop widget now. Set Alarm takes a title of up to twenty characters and a time up to sixty days ahead, and the widget lists what is coming as 07:30 AM Make Breakfast. Six at most, each with an X to remove it.
- When one is due it takes over the middle of the screen with the alarm sound from the freedesktop theme, repeated every twenty seconds until you confirm. There is no snooze, on purpose. Confirm clears it and re-arms for the next one.
- Repeat daily keeps an alarm rather than deleting it, and moves it to the same time tomorrow. That uses a calendar day rather than twenty-four hours, so a daylight saving change does not shift it by an hour. The widget marks those rows with a small loop.
- An alarm that came due while the machine was off fires on the next login instead of being lost.
- Dropdown lists were ninety-five percent transparent, which made every one of them unreadable over what sat behind. They have a solid background now, on every settings page and in the alarm picker.

## 3.12

> 🔑 The installer has opinions about passphrases now. It will not let you lock the door with a toothpick.

- The installer refuses a weak disk passphrase. Under 12 characters, or under 20 with fewer than three words, and it says why and asks again. The passphrase is the only thing standing between the disk and the world: the LUKS header is strong, but argon2id only buys a few bits of brute-force resistance and a short password hands them straight back.
- Unattended installs get a warning instead of a wall. NIXRIOT_PASSPHRASE still accepts any value, so automation and test runs are unaffected, but a weak one now prints the reason.
- Words are counted, not symbols. correct horse battery staple passes; Tr0ub4dor&3 does not. Four random words beat one clever substitution, and the check is honest about that.

## 3.11

- No user-visible changes. This version was published by a bump that renamed the 3.10 heading, so what actually shipped is under 3.10 below.

## 3.10

> 📼 Be kind, rewind. Not here. A release that verifies can still be an old one, so the updater has stopped playing tapes backwards.

- Celluloid is the video player, and it takes over from Media Player. Double-clicking a video now opens a real window with a playlist, chapters and subtitles instead of mpv in disguise. Same engine underneath, so your mpv settings and the picture quality carry over untouched.
- The updater refuses to walk a machine backwards. A release tag that verifies can still be an old one, because only tags are signed and the version number comes from the main branch. Installing an older version now takes a deliberate flag, which closes the one path where a signed rollback could quietly undo a security fix.

## 3.9

> 💿 The flock has opinions about records now.

- The music widget finally knows the difference between a single and an album. A track from an album gets a big record filling the platter and reads 33⅓ RPM; a single gets a small one and reads 45 RPM, which is what a 7 inch actually spins at. It reads the album tag the player reports, so tagged files do the right thing with no setting to find.
- play-music plays an album folder in order, and the widget follows the tags from there: play-music ~/Music/"Artist"/"Album". Its volume keys move the system volume rather than mpv's own, so the level you set is the level you keep instead of resetting to full on every track.
- Cover art in play-music is off by default and available with --art. The terminal art mode clears the screen and eats the track name, which is not what anyone asked for at 2am.

## 3.8

> 🎧 The flock can hear you now.

- play-music plays an audio folder straight from the terminal, with the cover art drawn in the terminal itself. play-music ~/Music/Favorites keeps the running order, play-music --shuffle ~/Music shuffles the whole library, and play-music --no-art turns the artwork off again. Gapless has not gone anywhere: music still opens it.
- Inside play-music, u and d turn the volume up and down, n and the right arrow skip forward, the left arrow goes back, space pauses, and q quits. The transport keys on your keyboard work too, because it answers the same player control Gapless uses.
- The clock widget now starts as the dot-matrix digital face instead of the analog one. Nothing changes if you already picked a style, since your choice is remembered and yours to keep.
- The clock no longer has hands unless you ask for them. The flock says it is about time.
- final update... it's always sunny in mpv-delphia

## 3.6

> 🎧 The flock can hear you now.

- play-music plays an audio folder straight from the terminal. play-music ~/Music/Favorites keeps the running order, play-music --shuffle ~/Music shuffles the whole library, and play-music --help says so. Gapless has not gone anywhere: music still opens it.
- It is mpv underneath, so no window appears, the volume keys keep doing system volume, and the transport keys on your keyboard drive it through the same player control Gapless uses.

## 3.5

> ⌨️ The mouse has been demoted from requirement to preference.

- Settings is fully keyboard-driven: Up and Down move between groups, Left and Right between pages, Tab and Shift + Tab through every control, Space or Enter to act, the arrows inside a slider or a picker, and Escape to leave. Sliders outline themselves so you can see where you are, the dropdowns answer to the arrows, and the text fields finally join the chain instead of hiding behind the mouse.
- The mouse still works. We are not monsters.
- No keybindings were harmed. Every combination you already know still does what it did, and the flock remains on the moon.

## 3.4

> 🫥 The pill knows how to step aside now.

- SUPER + H hides the pill until you hover the screen edge, and pressing it again pins it back. It flips the same Auto-hide switch that lives in Settings → Island → Bar, so the key and the switch stay in step, and the choice survives a restart.
- Workspace packing works again. It was bound to SUPER + SHIFT + A, which Stay awake already owned, so one of the two silently never fired. It now has SUPER + SHIFT + G, and a row of its own in the control center beside Stay awake, so you no longer have to remember a key for it.
- A shortcut changed by an update now reaches you. Older versions saved every combination into your settings file, including the ones you had never touched, which pinned them: the backup shortcut moved in 2.13 and machines that had opened the panel never noticed. Only combinations you actually change are kept now, and Reset in the binding panel clears the old ones.

## 3.3

> 🔵 Bluetooth learned to explain itself.

- Bluetooth can reset the adapter and reconnect every trusted device from one page, so a wedged controller no longer means opening a terminal. Both actions cover every device you have marked trusted.
- A failed connection now says why instead of nothing. A device that will not answer is reported as exactly that, with the advice to wake it or charge it, which is the only thing that actually helps when a keyboard has gone quiet.

## 3.2

> 🎛️ Four new pages, one quieter sidebar.

The settings grew up. Everything you can change about windows, networks, Bluetooth and power now lives in one place, the sidebar gave up five groups that held a single page each, and the whole lot survives an update instead of being wiped by one.

- Settings gained four pages: Windows, Networking, Bluetooth and Power. The sidebar went from eleven groups to eight, and no page moved out of reach: every shortcut, link and search entry still lands where it did.
- Windows gathers gaps, border width and style, corner radius, opacity, blur, shadows, the window layout and a few behaviours, all as sliders, switches and selects. They are saved to a file an update never overwrites, so your tweaks survive and upstream's defaults still arrive underneath them.
- Networking shows the connection in use, the Wi-Fi radio, every network in range with a Join button, and your saved networks with connect, disconnect and forget. Joining a secured network hands off to nmtui, so a passphrase never travels through the shell where ps could read it.
- Bluetooth lists the adapter and your paired devices, with a Trusted switch for each. New devices pair inside a two-minute window that closes itself: the pairing agent runs only while it is open, so nothing can pair without you.
- Power has the profile, the battery, charge thresholds as two sliders, and a switch for whether closing the lid suspends. It says plainly that hibernation is unavailable here rather than offering a switch that cannot work.
- Firefox can be typed into again. A window that asked for activation was given focus without the keyboard, so the URL bar needed a click away and back. Terminals keep that behaviour through a window rule of their own.
- Closing the lid still keeps the machine running when an external display is attached, and that now has a switch.
- NixRiot has a theme song, and the manual plays it: a real player on the website, and a theme-song anchor you can point people at --> https://nixriot.org/#theme-song
- The installer image stopped pre-loading four packages the installed system no longer uses, so it is a little smaller on the way down.
- The signal alias is gone. It pointed at gurk, which has not been installed for a while, so all it ever did was print an error.

## 3.1

> 🦩 Three point oh. The flock has been busy.

This is the long version of where the fork arrived: a machine you install once, trust, and then live in. The desktop is the island, the island is the desktop, and the parts that used to wake up and close your apps now know better.

- Updates are signed, and a signature that does not check out is refused. Release checksums carry the same signature, and the updater's verification is the gate, so a rebuild stops asking for your password.
- The installer pins the LUKS cipher, key size, hash and argon2id cost, and writes a header backup you are told to carry off the live system before you reboot.
- The island lives on the edge you pick, top or bottom, and stays there. Super + Shift + H puts it away and brings it back, it stays visible while it is open, and you can drag it where you want it.
- Moving the island between the top and the bottom no longer swallows the whole screen. It used to leave the desktop unclickable until the shell was restarted; the Turing police call that entrapment. 🕵️
- The password vault is encrypted and authenticated, so a tampered store is refused instead of decrypted, and a password you copy never lands in the clipboard history.
- Panacea's privileged helper only runs the packaged tool, the battery charge threshold actually changes, and the SSH server is off until you switch it on.
- The screen locks when you say and blanks when you say. A laptop sleeps on idle; a desktop or a mini never does.
- The audio output you chose comes back after a reboot, headphones included.
- System Monitor is btop again, wearing the system palette.
- Markdown opens in Apostrophe, one document at a time, and plain text and config files still open in the text editor.
- Gapless replaced Lollypop, keeps playing after you close its window, and shows up in the island like it belongs there.
- The desktop widgets wear the pill's black and light up with the active window's gradient when you hover them.
- The widgets keep a pomodoro that tells you when focus or break is up, a clock that tells the actual time, and a music player that no longer dresses like a stranger.
- Fish found its OpenRiot colours again: teal prompt, near-white command, muted parameters, cyan selection.
- GTK4 applications are actually black now, after a stray color-scheme line had been failing to parse on every launch.
- The floating terminal is transparent like the rest, opens at half the screen wide and three quarters tall, and arrives focused and ready to type.
- The launcher opens with Super + D, searches with Brave, and hides the internal entries that were never apps.
- The boot screen tells the truth: no Escape key for the LUKS prompt, the graphics driver loads in the initrd, and systemd-oomd no longer kills browsers while RAM is still free.
- An update keeps the last three system generations and collects the rest, so a small disk stops filling up.
- The What's new screen is this changelog, read straight off the release you installed.

## 2.94

> 🖱️ The desktop hands your clicks back.

- Moving the island between the top and the bottom no longer swallows the whole screen. It used to leave the desktop unclickable until the shell was restarted; the Turing police call that entrapment. 🕵️
- Opening a second Markdown file replaces the one in the window instead of spawning another. One document at a time, like a grown-up editor.

## 2.93

> 🖋️ Markdown found a home.

- Markdown files open in Apostrophe now: a distraction-free editor that matches the desktop instead of melting your eyes. Plain text and config files still go to the old editor.
- GTK4 applications are actually black now. A stray color-scheme line had been failing to parse on every launch, and the window colour never reached the widgets. Both fixed.

## 2.92

> 🎛️ btop stopped dressing like a stranger.

- btop wears the system palette now: the coral accent, the teal trio, the blue-grey base. Its stock colours never matched anything, and it showed.
- The rest of the flock (widgets, clock, terminals) nods in recognition. 🦩

## 2.91

> 🎨 The desktop grew a personality, and the flamingos approved.

- The desktop widgets moved out of the grey and into the pill's black, and they light up with the active window's gradient when you hover. The music player no longer dresses like a stranger.
- The digital clock on the desktop tells the real time now. It used to freeze mid-sentence and sulk; no red pill was involved, it just kept asking the wrong machine.
- The floating terminal finally got the transparency memo; it was the last terminal left in opaque. 🫥
- The pill holds one width now, so the CPU readout can flap around without dragging the whole thing for a walk.

## 2.90

- The desktop widgets are the pill's colour now, and light up with the active window's gradient border when you hover them. The music player matches.
- The terminal transparency setting reaches the floating terminal too; it only matched the plain foot windows before.
- The pill keeps one fixed width. The CPU readout no longer makes it grow and shrink as the number changes.

## 2.89

- The screen now blanks on idle. It never did: the idle command used the old dispatch form this compositor rejects, so the blank quietly did nothing.
- Settings → Security → Lock Screen gains a "Blank the screen" toggle, and turning the Lock Screen off now stops the idle lock too, for a machine that never locks.
- A machine with no battery, a desktop or a mini, no longer sleeps on idle. The check read "no power adapter" as "on battery".

## 2.88

- You choose when the screen locks. Settings → Security → Lock Screen has a "Lock after" slider, 5 to 60 minutes; changing it rewrites hypridle.conf and restarts the idle daemon. The machine still suspends five minutes after it locks, so the lock screen and its clock stay for a moment before sleep.

## 2.87

- Packages are updated: fastfetch 2.72.0, firefox 162.0, ollama 0.40.21, transmission 4.1.5, freerdp 3.34.0, mesa 26.3.2, nss 3.134, ntfs3g 2026.11.30, resvg 0.51.0, tomlplusplus 3.5.1, udiskie 2.8.2, vips 8.19.0, wireplumber 0.5.20.

## 2.86

- Packages are updated: linux 6.18.67, firefox 161.0.1, zed-editor 1.31.0, ollama 0.40.19, noto-fonts 2026.12.01, unifont 18.0.02, libcloudproviders 0.4.2, matio 1.6.0, colord and level-zero.
- The floating terminal (Super + Shift + Enter) opens at 50% of the screen width and 75% of its height, instead of a fixed size that looked small on a large display.
- Restarting the desktop shell no longer closes the applications it launched.

## 2.85

- The kernel now carries the fixes for the two TCP/IP privilege-escalation bugs, CVE-2026-143204 and CVE-2026-143466. A local account is enough to reach root with them, and turning off user namespaces does not stop them. Reboot to run the new kernel.
- fastfetch shows the local address again: the WiFi adapter when it is up, the wired one otherwise, and never the VPN tunnel.

## 2.84

- Updated patched
- fastfetch shows local ip address
- Charm's Crush now at v1.0 💘

## 2.82

- Security patches
- Transmission update
- One extra 🦩 for good measure

## 2.81

- Pomodoro timer now waits for input before it continues

## 2.80

- security patch

## 2.79

- tmux for all
- reasonable tmux config settings

## 2.78

- tmux for the masses

## 2.77

- Files drag-n-drop 
- Paste into folder fix

## 2.76

- Security patches and bug fixes in NixOS

## 2.75

- Pomodoro shows a notification when focus or break time is up, and it stays until you dismiss it.

## 2.74

- The file manager can drag and drop: drag a file or folder onto another folder to move it there, or onto empty space to copy it in.
- Gapless keeps playing after you close its window.

## 2.73

> 🦩 The Flamingo edition.

- In the file manager, Enter now finishes a rename instead of opening the file, Page Up and Page Down move a screen at a time, Home and End jump to the ends of the list, and F5 refreshes the folder.
- Super + Alt and an arrow key snap the active window to that half of the screen; Super + Alt + Enter fills it. Snapping used to leave the window floating.
- A new terminal opens focused and ready to type, instead of behind the window it was launched from.
- Super + U opens the Update page.

## 2.72

> Trust, but verify: the install list.

- Installs no longer offers to install Signal, Crush AI or Mullvad on a machine that already has them. The page was reading a state file older than those switches, so an app that shipped in the base system showed up as missing. The running configuration now tops up that file on every switch, leaving any choice you made yourself alone.

## 2.71

> Small release, sharp edges filed off.

- The fastfetch header is no longer one flat colour. Your user name, the `@` and the machine name are painted separately, in the same teal, grey and violet the shell prompt uses, so a glance tells you who and where you are.
- The mark above it is the NixRiot logo, in colour, sized so the floating terminal does not wrap it.

## 2.70

- Text no longer falls back to the wrong font: Noto, DejaVu, Liberation, Unifont and the X core fonts are all installed again, with the default families set explicitly.

## 2.69

- fastfetch shows the NixRiot mark instead of the NixOS logo.

## 2.68

- Fix Gapless Music Player size
- Play music in the background after Music Player (gapless) closes

## 2.67

- Stay awake has a shortcut, SUPER + SHIFT + A, and appears in Settings under Keys.

## 2.66

- Settings can be used without a mouse: Up and Down move through the sidebar, Left and Right through the page tabs, and Tab reaches the switches, sliders and buttons on the page.

## 2.65

- The machine no longer suspends on idle when it is on power with an external display attached. The lock screen and the screen blank still happen.

## 2.64

- The installer is the netinstall again, and the unused offline-image scaffolding is gone.

## 2.63

- The chosen audio output is restored at login, so headphones stay selected across reboots.

## 2.62

- System Monitor is btop again, and Mission Center is gone.
- Lollypop is replaced by g4music, which plays the same library and still shows in the island and the widgets, and opens as a centred floating window.
- The NixOS and Nix manuals are no longer installed.
- The boot menu waits one second instead of five.
- Signal, Crush and Mullvad are opt-in from Installs instead of installed by default. Existing machines keep them.
- Transmission is opt-in from Installs as well.
- PDFs open in Firefox; the separate PDF viewer is gone.
- Backup still uses rsync. rclone and restic are no longer installed.
- The Yazi shortcut and the unused zoxide and fzf tools are gone.
- The installer configures the network when it is missing instead of offering to skip.
- Chinese, Japanese and Korean fonts are no longer installed.

## 2.61

- The system no longer runs systemd-oomd, which was killing browsers when zram filled while RAM was still free, and the kernel now kills the task that asked for the memory instead.

## 2.60

- The update notes wait until the update has finished, instead of opening over a rebuild that is still running.

## 2.59

- An update keeps the last three system generations and collects the rest before it builds, so small disks stop filling up.

## 2.58

- The app launcher hides internal entries: btop++, Quickshell, Xwayland, Portal and the NetworkManager applet.
- Firmware and disconnected boot entries no longer appear in the launcher, and choosing a boot entry whose disk is gone is refused instead of rebooting into nothing.
- Open With in Files lists the installed applications again, including Zathura and Firefox, instead of only the NixRiot shortcuts.

## 2.57

- Mission Center replaces the terminal system monitor in the app launcher, with per-app CPU, memory, disk and GPU usage and a process list.

## 2.56

- The installer image boots again. Its initrd was missing the loop module that mounts the live store, which broke every ISO since 2.34.

## 2.55

- Latest packages

## 2.54

- GNOME Disks is installed, for partitioning and formatting drives.

## 2.53

- `SUPER + =` opens GNOME Calculator as a centered floating window.

## 2.52

- Clicking the VPN chip in the island opens the selected VPN app instead of disconnecting it.
- The bar stays visible by default while the island is open.
- Settings → Maintenance → Personal Image builds an installer ISO with this machine's account, Installs selection and Panacea settings.

## 2.51

- Correct "Total Size" in Backup & Restore settings tab

## 2.50

- Firefox opens with the Matte Black theme, installed for every profile.
- The SSH server is off by default. Settings → Security → Remote Access switches it on or off, which rebuilds the system; password and root logins are refused.
- Settings → Security holds Lock Screen and Remote Access, and Update and Backup & Restore share the Maintenance group.
- Settings labels are Title Case throughout.
- The demo GIF is new, and First boot shows the desktop.

## 2.48

- Crush + Packages update 

## 2.47

- Deleting on a phone or a gvfs mount deletes permanently instead of moving to trash. The Files app now shows "Deleting: <name>" while the delete is in flight.
- New installs label the encrypted disk "nixriot" and the root filesystem "nixriot-root".
- The README documents the Display page, with a screenshot.
- The widgets screenshot is the native size.

## 2.46

- You can turn a monitor on or off from Settings → Display, and a disabled screen shows as off until you enable it again.
- The placement picker on a second monitor can mirror it onto the first monitor's content.
- The Backup page can unmount the drive, not just mount it.

## 2.45

- Fix back failures due to .gvfs iphone or android mounted filesystem

## 2.44

- Better info in collapsed pill (update icon)

## 2.43

- Installing a second optional package from the Installs page works again; the installer no longer fails the build with a syntax error.
- Installing optional packages no longer asks for a password.
- Searching Installs with a full package name shows the variants, not just the exact match.
- Packages are updated to the latest pinned nixpkgs.

## 2.42

> _"The menu got quieter, the editor stopped flickering, and the boot screen went back to being honest about the password."_

- Text Editor handles Markdown, no longer flickers while scrolling, and appears once in the menu.
- The app menu drops Signal TUI, Proton Mail and X. Files gets its own entry, and a Code shortcut appears in its sidebar when `~/Code` exists.
- btop++ is now System Monitor.
- The Files window grows to fit its sidebar and mounted drives, so the last row is no longer cut off.
- The desktop widgets have a pomodoro timer: 25 minutes of focus, 5 of break, and SUPER + comma starts or pauses it.
- The boot splash is off again. The LUKS prompt shows on the console without pressing Escape.
- The display Scale picker only offers values the compositor accepts.
- The update check no longer fails a rebuild when the changelog fetch is cut short.
- GlyphRiot is installed by default; gurk is CLI-only.
- Crush is updated to 0.102.

## 2.41

- Always update packages
- Always update crush binary if new

## 2.40

- Fix Plymouth boot so you do not have to hit ESC for the LUKS password
- Fix Scale in monitors so it's not brittle

## 2.39

> _"Small mercies: the right half fits, the password prompt comes back, and the Done card knows when to leave."_

- Fix Text Editor rendering issues for GTK apps
- Add .md file support
- SUPER + ALT + Right puts the window on the right half without clipping the edges.
- After a password prompt, the pill returns to the page you were on instead of collapsing.
- Updates no longer ask for a password; the signature is the gate.
- Release checksums are signed now, with the same key as the release tag.
- Installs lists your own packages, so anything added from search is removable from the page.
- A finished install says Done for half a minute, not forever.
- The installer ISO drops GPU firmware it does not boot, so the image fits the GitHub limit again.
- Fix size of Files window to expand if external connections (smb, usb, etc)

## 2.35

## 2.34

> _"The menu learned to say less, and the toolbox got exactly one job."_

- GlyphRiot is installed by default and no longer lives in Installs.
- The app menu is leaner: Signal TUI, Proton Mail and X are gone. 🦩
- A Files entry sits in the menu and opens the Files view directly.
- btop++ is now System Monitor.
- Panacea files and editor are not competing for your attention in the launcher.

## 2.32

> _"The toolbox got quieter and the seed phrase got its own namespace."_

- GlyphRiot is installed by default, not tucked away in Installs; it is on PATH as glyphriot.
- The app menu is leaner: Signal TUI, Proton Mail and X are gone. 🦩
- gurk is CLI-only. If you want it, type gurk in a terminal.
- Settings → Installs still handles LibreOffice, games, Transmission, Monero, Bitcoin and Claude Code.

## 2.30

> _"The boot screen came back, the tomato started ticking, and the releases learned to sign their own work."_

- The graphics driver now loads in the initrd, so the LUKS prompt and the boot splash can use the GPU instead of leaving you a black screen and an Escape key.
- The desktop widgets traded the day progress bar for a pomodoro timer: 25 minutes of focus, 5 of break, a white tomato that starts, pauses and resets. SUPER + comma toggles it.
- The Sound card lists the real outputs as icons, headphones, speakers and Bluetooth, and no longer dresses up idle HDMI ports as speakers.
- Release checksums are signed now, with the same key as the release tag, and the README shows the one command that checks it.
- The config sync compares file contents instead of size and timestamp, so a fix that happens to be the same length actually reaches your machine.
- The manual covers the password vault, moving the island to the bottom, and installing packages from the Installs page.

## 2.28

- Security updates

## 2.27

- Update icon on expanded pill goes to "Update" not "System" now

## 2.26

- Fix HDMI "audio" cruft

## 2.25

- Fix Update bug

## 2.24

- Update gets special treatment

## 2.23

- Switch between Speakers and Headphones in the island, like a boss

## 2.22

- Added an audio selection
- Fixed resolution / monitor bugs

## 2.21

- The password vault's encrypted store is now authenticated, so a modified file is refused instead of decrypted.
- Backup Now refuses to run when the drive is not mounted, instead of silently writing into a local folder.
- The control center's Sound card has Speaker and Headphones buttons, so switching output is one click.
- The installer pins the LUKS cipher, key size, hash and argon2id cost, and writes a header backup that must be copied off the live system before reboot.

## 2.20

- Fish options such as `--command` now render in their own shade instead of matching every other argument.
- The website has a new banner, and links to it now show a proper preview.
- The manual covers the password vault, moving the island to the bottom, and package search in Installs.

## 2.19

- Fix pill at bottom
- Fix fish command colors

## 2.18

> _"The prompt found its colours again, and the island learned to live at the bottom of the screen without disappearing."_

- **Fish colours are readable again.** The prompt is back to OpenRiot teal, commands are near-white, parameters are a muted shade, and the selection is cyan instead of the accent red. The red search and bracket backgrounds are gone.
- **The island works at the bottom.** Moving the pill to the bottom no longer leaves the expanded panel at zero height. The detached panel now measures the space above the capsule instead of the space below it, so it opens where it should.

## 2.17

> _"The page went dark on its own, and the screen finally learned to sleep. A window can now move over to share the desk with the widgets."_

- **LibreOffice opens dark on the first launch.** The desktop installs `gnome-themes-extra`, so `Adwaita-dark` actually exists when GTK asks for it, and the bundled LibreOffice profile writes the dark scheme's `AppBackground` and `FontColor` instead of leaving them unset. Existing profiles are left alone; the fix seeds a new one.
- **The screen sleeps.** Hyprland turns the display off after ten minutes and suspends after twenty, locking first on the way down. "Stay awake" still wins: it holds a `systemd-inhibit` for idle, sleep, and the lid, and hypridle honours it.
- **A window can take the right half.** `SUPER + ALT + Right` makes the active window floating, sizes it to half the monitor width and full height, and pins it to the right edge, leaving the left half of the desk visible for the widgets.
- **Rebuilds stop blanking the screen.** The activation refresh no longer overwrites the generated monitor, keybinding, and input files, so a rebuild does not re-apply the display mode and drop the picture for a frame.
- **The what's-new marker survives a rebuild.** The activation refresh no longer wipes `.whatsnew-seen`, so the window appears once per release instead of every time the system activates.

## 2.16

- Settings → Installs can search nixpkgs by name, install a package with two clicks, and remove it again.
- `SUPER + SHIFT + I` opens Installs directly.

## 2.15

- Packages refreshed to the 21 November nixpkgs: crush 0.101, Firefox 160.0.1, LibreOffice 26.8.3, the 6.18.64 kernel, and restic 0.20.

## 2.14

- The file manager and the media viewer fit the panel instead of running past its bottom: the file list scrolls to the end, and a right-click near the bottom opens where it can be seen
- Fixed Backup issue
- New Desktop video

## 2.13

- The screen no longer blanks at the end of an update: a config reload no longer drops the display to 60 Hz and back.
- Your display and keyboard settings survive an update instead of being reset to the defaults.
- The keybinding and keyboard generators only reload the compositor when what they generate actually changed.
- The Settings window grows to fit the page you are on instead of cutting it off.
- Backup moved to `SUPER + SHIFT + R`, in the shape of the other island shortcuts.
- The "what's new" window is looked for on a timer, so it appears even when the file watch does not fire.
- A backup verifies the files it copied, instead of demanding that the whole home folder match a system that is still running.

## 2.12

- Fixed Backup & Restore bugs

## 2.11

- The screen no longer blanks at the end of an update: the compositor and the shell stop re-applying a display mode that is already set.
- The "what's new" window after an update appears again, and it no longer depends on the updater finishing cleanly.
- A backup says how much it will copy and how much it will delete before it starts, and refuses to run when the drive is too full.
- `SUPER + ALT + B` opens Backup, and the island chip opens it too while a backup runs.
- The island only sits on the top or bottom edge; the left and right positions were broken and are gone.

## 2.10

- The island shows a backup while it runs, with the percentage, and clicking it opens the page.
- The Backup page keeps showing progress when you leave it and come back, and its Cancel button works.

## 2.9

- Vault passwords no longer reach the clipboard history.
- Panacea's system settings can ask for a password now, so the battery charge threshold actually changes.
- Panacea's privileged helper no longer installs files as root when asked.
- The island's edge is a setting: Top, Left, Right or Bottom in Settings → Bar and island.
- Settings → Backup and restore mirrors your home folder to a mounted drive you pick, verifies it, and puts it back.

## 2.8

- The default wallpaper is `02.webp`.
- The battery charge threshold works now, and Panacea's system settings run a root-owned helper instead of a script in your home folder.

## 2.7

- Fix HDMI + Laptop Lid issues

## 2.6

- Claude Code can be installed from Settings → Installs, like LibreOffice.

## 2.5

- Reorder windows so the 🦩 doesn't lose them

## 2.4

- Updates are signed, and an update is refused if the signature does not check out.
- You can add your own packages by name in the machine file, and updates keep them.
- The wallpaper picker lists the set in order, and stops showing old thumbnails after the set changes.

## 2.3

- `SUPER + SHIFT + H` puts the island away, and brings it back. 🦩

## 2.2

- `SUPER + .` opens a prompt that runs a shell command.

## 2.1

- Fixed timezone issue
- Removed SUPER+SHIFT+M which is evil
- Something about a Flamingo 🦩

## 2.0

The release where the installer stops freezing where it used to, and where
updating stops closing what you have open.

- Updating no longer restarts the desktop shell, which was closing Signal and Firefox.
- The installer no longer sends console output to a serial port, which froze the screen on some laptops.
- The island is a capsule with a gap by default instead of a notch; turn Notch mode on in Settings → Bar and island for the old shape.
- Six new wallpapers; the default is now `04.webp`.
- `SUPER + SHIFT + M` no longer quits the desktop.

## How to write these

Two-part versions: `1.0`, then `1.1`, then `2.0`. A minor bump is the normal
release; a major bump is a deliberate decision. There is no patch level, so
fixes ship as the next minor.

Newest first. One `## <version>` heading per release, matching `VERSION`. The
updater hands the installed system every section above its own version and
nothing else, so the wording here is exactly what a person reads on the pill's
"What's new" screen. Keep the prose in this section and the bullets in theirs:
the extractor drops headings, and anything above the first heading is ignored.

- Write bullets under `## Unreleased` as you work, not at release time.
- One line per change, in plain language: what a person will notice, not the
  file that changed.
- No commit hashes, no internal names, no refactors nobody can see.
- Add a `### Fixed` heading only when a release mixes fixes with changes.
- `make release` will not run while `## Unreleased` is empty, and it renames that
  heading to the new version for you. Never edit `VERSION` by hand.
- The updater stops at this heading, so keep release sections above it.
