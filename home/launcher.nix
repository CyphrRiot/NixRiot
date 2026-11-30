{ config, lib, nixriotSignal ? true, nixriotCrush ? true, ... }:
let
  hiddenFile = name: {
    text = ''
      [Desktop Entry]
      Type=Application
      Name=${name}
      NoDisplay=true
    '';
  };

  appFile =
    { name, exec, icon ? null, categories ? "Utility;" }:
    {
      text = ''
        [Desktop Entry]
        Type=Application
        Name=${name}
        Exec=${exec}
        Categories=${categories}
        Terminal=false
        ${if icon != null then "Icon=${icon}" else ""}
      '';
    };
in
{
  xdg.dataFile = {
    "applications/footclient.desktop" = hiddenFile "Foot Client";
    "applications/foot-server.desktop" = hiddenFile "Foot Server";
    "applications/foot.desktop" = appFile {
      name = "Terminal";
      exec = "footclient";
      icon = "foot";
      categories = "System;TerminalEmulator;";
    };
    "applications/org.gnome.TextEditor.desktop" = hiddenFile "Text Editor";
    "applications/nm-connection-editor.desktop" = hiddenFile "Advanced Network Configuration";
    "applications/org.pulseaudio.pavucontrol.desktop" = hiddenFile "Volume Control";
    "applications/xterm.desktop" = hiddenFile "XTerm";
    "applications/nixos-manual.desktop" = hiddenFile "NixOS Manual";
    "applications/org.quickshell.desktop" = hiddenFile "Quickshell";
    "applications/org.freedesktop.Xwayland.desktop" = hiddenFile "Xwayland";
    "applications/xdg-desktop-portal-gtk.desktop" = hiddenFile "Portal";
    "applications/nm-applet.desktop" = hiddenFile "NetworkManager Applet";

    "applications/Helix.desktop" = appFile {
      name = "Helix";
      exec = "footclient -e hx";
      icon = "helix";
      categories = "Utility;TextEditor;";
    };
    "applications/btop.desktop" = appFile {
      name = "System Monitor";
      exec = "footclient -e btop";
      icon = "btop";
      categories = "System;Monitor;";
    };
    "applications/files.desktop" = appFile {
      name = "Files";
      exec = "qs -c \"${config.home.homeDirectory}/.config/panacea\" ipc call pill files";
      categories = "System;FileManager;";
    };
  }
  // lib.optionalAttrs nixriotCrush {
    "applications/crush.desktop" = appFile {
      name = "Crush AI";
      exec = "footclient -e crush";
      categories = "Utility;Development;";
    };
  }
  // lib.optionalAttrs nixriotSignal {
    "applications/signal.desktop" = appFile {
      name = "Signal";
      exec = "signal-desktop";
      icon = "signal-desktop";
      categories = "Network;Chat;";
    };
  };
}
