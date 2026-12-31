{ config, lib, pkgs, panaceaSrc, ... }:
let
  # The scripts carry Arch shebangs (#!/bin/bash), which do not exist on NixOS.
  # Patch every interpreter at build time so Hyprland and activation run them
  # directly.
  patchedPanacea = pkgs.runCommand "panacea-patched" {
    nativeBuildInputs = [ pkgs.bash pkgs.python3 ];
  } ''
    mkdir -p $out
    cp -r ${panaceaSrc}/. $out/
    chmod -R u+w $out
    patchShebangs $out
  '';

  # Ship the config trees on every rebuild rather than only when absent, so a fix
  # under hypr/ or panacea/ reaches an installed machine instead of being copied
  # once at first login and never again. What is not ours to ship is excluded:
  # hypr/custom/ is the override layer Panacea sources last, settings.json is
  # written by the pill, and wallpaper.conf and hyprpaper.conf are the wallpaper
  # state that nixriot themes writes at run time.
  #
  # rsync by absolute path: activation should not depend on what happens to be in
  # PATH.
  refresh = name: extraExcludes: ''
    run mkdir -p "$HOME/.config"
    run ${pkgs.rsync}/bin/rsync -a --checksum --delete ${lib.concatStringsSep " " (map (e: "--exclude ${e}") extraExcludes)} \
      ${patchedPanacea}/${name}/ "$HOME/.config/${name}/"
    run chmod -R u+w "$HOME/.config/${name}"
  '';

  # First launch needs a wallpaper before the pill or nixriot themes has
  # written the state files. These are copied only when absent, so a chosen
  # wallpaper still survives every rebuild.
  expandHome = builtins.replaceStrings [ "~" ] [ config.home.homeDirectory ];
  defaultWallpaper = pkgs.writeText "nixriot-wallpaper.conf"
    (expandHome (builtins.readFile "${panaceaSrc}/hypr/wallpaper.conf"));
  defaultHyprpaper = pkgs.writeText "nixriot-hyprpaper.conf"
    (expandHome (builtins.readFile "${panaceaSrc}/hypr/hyprpaper.conf"));

  # Panacea ships its desktop entries with an @HOME@ placeholder that upstream's
  # install.sh substitutes. Generate them here rather than copying verbatim,
  # which would leave a literal @HOME@ in every Exec line.
  # "open some/relative/file.gif" hands the pill a relative path, which becomes
  # file://relative and fails to load. Resolve it against the caller's directory
  # before the IPC call.
  mediaOpen = pkgs.writeShellScript "panacea-media-open" ''
    exec ${pkgs.quickshell}/bin/qs -c "${config.home.homeDirectory}/.config/panacea" \
      ipc call pill media "$(realpath -- "$1")"
  '';

  mediaDesktop = {
    text = ''
      [Desktop Entry]
      Type=Application
      Version=1.0
      Name=NixRiot Viewer
      Comment=Images and video in the dynamic island, with trim and crop
      Exec=${mediaOpen} %f
      Icon=${config.home.homeDirectory}/.config/panacea/assets/logo-128.png
      Terminal=false
      Categories=Graphics;
      MimeType=image/png;image/jpeg;image/gif;image/webp;image/bmp;image/tiff;image/svg+xml;video/mp4;video/webm;video/x-matroska;video/quicktime;
    '';
  };

  filesOpen = pkgs.writeShellScript "panacea-files-open" ''
    exec ${pkgs.quickshell}/bin/qs -c "${config.home.homeDirectory}/.config/panacea" \
      ipc call pill filesAt "$(realpath -- "''${1:-$HOME}")"
  '';

  filesDesktop = {
    text = ''
      [Desktop Entry]
      Type=Application
      Version=1.0
      Name=NixRiot Files
      Comment=The file manager built into the shell
      Exec=${filesOpen} %f
      Icon=${config.home.homeDirectory}/.config/panacea/assets/logo-128.png
      Terminal=false
      Categories=System;FileManager;
      MimeType=inode/directory;
    '';
  };

  footclientBin = pkgs.writeShellScriptBin "footclient" ''
    uid=$(${pkgs.coreutils}/bin/id -u)
    sock="''${XDG_RUNTIME_DIR:-/run/user/$uid}/foot-''${WAYLAND_DISPLAY:-wayland-1}.sock"
    server="${pkgs.foot}/bin/foot"
    client="${pkgs.foot}/bin/footclient"
    new_server=0
    old_server=0
    for pid in $(${pkgs.procps}/bin/pgrep -u "$uid" -x foot 2>/dev/null || true); do
      exe=$(${pkgs.coreutils}/bin/readlink -f "/proc/$pid/exe" 2>/dev/null || true)
      cmd=$(${pkgs.coreutils}/bin/tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)
      case "$cmd" in
        *--server*)
          if [ "$exe" = "$server" ]; then new_server=1; else old_server=1; fi
          ;;
      esac
    done
    if [ "$new_server" = 0 ] && [ -n "''${WAYLAND_DISPLAY:-}" ] \
       && { [ "$old_server" = 1 ] || [ ! -S "$sock" ]; }; then
      ${pkgs.coreutils}/bin/rm -f "$sock"
      ${pkgs.util-linux}/bin/setsid -f "$server" --server="$sock" </dev/null >/dev/null 2>&1
      i=0
      while [ ! -S "$sock" ] && [ "$i" -lt 40 ]; do
        ${pkgs.coreutils}/bin/sleep 0.05
        i=$((i + 1))
      done
    fi
    exec "$client" "$@"
  '';
in
{
  home.packages = [ footclientBin ];

  xdg.dataFile = {
    "applications/panacea-media.desktop" = mediaDesktop;
    "applications/panacea-files.desktop" = filesDesktop;
  };

  home.activation.panaceaConfig = lib.hm.dag.entryAfter [ "writeBoundary" ] ''
    ${refresh "panacea" [ "settings.json" "clipboard_pins.json" ".whatsnew-seen" ".run_history" ]}
    ${refresh "hypr" [ "custom" "wallpaper.conf" "hyprpaper.conf" "hypridle.conf" "lua/binds_data.lua" "lua/monitors_data.lua" "lua/input_data.lua" "lua/look_data.lua" "lua/lid_data.lua" ]}
    ${refresh "foot" []}
    ${refresh "fastfetch" []}
    ${refresh "btop" []}

    if [ ! -e "$HOME/.config/hypr/wallpaper.conf" ]; then
      run cp ${defaultWallpaper} "$HOME/.config/hypr/wallpaper.conf"
    fi
    if [ ! -e "$HOME/.config/hypr/hyprpaper.conf" ]; then
      run cp ${defaultHyprpaper} "$HOME/.config/hypr/hyprpaper.conf"
    fi

    cur_wall=$(sed -n 's/^[$]wallpaper *= *//p' "$HOME/.config/hypr/wallpaper.conf" 2>/dev/null | head -1)
    rest_wall=$(printf '%s' "$cur_wall" | sed 's/^~//')
    case "$cur_wall" in "~"*) cur_wall="$HOME$rest_wall" ;; esac
    if [ -n "$cur_wall" ] && [ ! -f "$cur_wall" ]; then
      run cp ${defaultWallpaper} "$HOME/.config/hypr/wallpaper.conf"
      run cp ${defaultHyprpaper} "$HOME/.config/hypr/hyprpaper.conf"
    fi

    run chmod -R u+x "$HOME/.config/panacea/scripts" "$HOME/.config/hypr/scripts" 2>/dev/null || true

    if [ ! -e "$HOME/.nanorc" ] && [ -f ${panaceaSrc}/nano/nanorc ]; then
      run cp ${panaceaSrc}/nano/nanorc "$HOME/.nanorc"
    fi

    if [ ! -e "$HOME/.tmux.conf" ] && [ -f ${./tmux.conf} ]; then
      run cp ${./tmux.conf} "$HOME/.tmux.conf"
    fi

    run mkdir -p "$HOME/Recordings"
    run mkdir -p "$HOME/.config/libreoffice/4/user"
    if [ ! -e "$HOME/.config/libreoffice/4/user/registrymodifications.xcu" ]; then
      run cp ${./libreoffice/registrymodifications.xcu} "$HOME/.config/libreoffice/4/user/registrymodifications.xcu"
    fi

    run mkdir -p "$HOME/.local/bin"
    run rm -f "$HOME/.local/bin/smart_brightness.sh" "$HOME/.local/bin/battery_mode.sh" "$HOME/.local/bin/amd_s2idle.py" "$HOME/.local/bin/notify" "$HOME/.local/bin/smart_volume.sh"

    run mkdir -p "$HOME/.config/quickshell"
    if [ ! -e "$HOME/.config/quickshell/panacea" ]; then
      run ln -sfn "$HOME/.config/panacea" "$HOME/.config/quickshell/panacea"
    fi

    if [ -x /run/current-system/sw/bin/nixriot ] && [ -f "$HOME/.config/panacea/settings.json" ]; then
      run /run/current-system/sw/bin/nixriot config monitors >/dev/null 2>&1 || true
    fi
    if [ -x /run/current-system/sw/bin/nixriot ] && [ -f "$HOME/.config/panacea/settings.json" ]; then
      run /run/current-system/sw/bin/nixriot config binds >/dev/null 2>&1 || true
    fi
    if [ -x /run/current-system/sw/bin/nixriot ] && [ -f "$HOME/.config/panacea/settings.json" ]; then
      run /run/current-system/sw/bin/nixriot config input >/dev/null 2>&1 || true
    fi
    if [ -x /run/current-system/sw/bin/nixriot ] && [ -f "$HOME/.config/panacea/settings.json" ]; then
      run /run/current-system/sw/bin/nixriot config idle --reload >/dev/null 2>&1 || true
    fi

    if [ -x /run/current-system/sw/bin/nixriot ] && [ -f "$HOME/.config/panacea/settings.json" ]; then
      run /run/current-system/sw/bin/nixriot config lid >/dev/null 2>&1 || true
    fi

    run mkdir -p "$HOME/.config/systemd/user"
    run cp "$HOME/.config/panacea/panacea-shell.service" "$HOME/.config/systemd/user/panacea-shell.service"

    if [ -x "$HOME/.config/hypr/scripts/palette.sh" ]; then
      run mkdir -p "$HOME/.cache/panacea"
      run "$HOME/.config/hypr/scripts/palette.sh" >"$HOME/.cache/panacea/palette.log" 2>&1 || true
    fi
  '';

  home.activation.restartPanaceaShell = lib.hm.dag.entryAfter [ "panaceaConfig" ] ''
    uid=$(id -u)
    if [ -S "/run/user/$uid/systemd/private" ]; then
      run env XDG_RUNTIME_DIR="/run/user/$uid" \
          DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$uid/bus" \
          ${pkgs.systemd}/bin/systemctl --user daemon-reload || true
      run env XDG_RUNTIME_DIR="/run/user/$uid" \
          DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$uid/bus" \
          ${pkgs.systemd}/bin/systemctl --user restart panacea-shell.service || true
    fi
  '';
}
