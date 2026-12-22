{ pkgs, lib, ... }:
{
  gtk = {
    enable = true;
    theme = {
      name = "Adwaita-dark";
      package = pkgs.gnome-themes-extra;
    };
    iconTheme.name = "kora";
    cursorTheme = {
      name = "Bibata-Modern-Ice";
      size = 24;
    };
    font = {
      name = "JetBrainsMono Nerd Font";
      size = 11;
    };
    gtk3.extraConfig = {
      gtk-application-prefer-dark-theme = 1;
    };
    gtk4.extraConfig = {
      gtk-application-prefer-dark-theme = 1;
    };
    gtk3.extraCss = builtins.readFile ./gtk/gtk-3.0.css;
    gtk4.extraCss = builtins.readFile ./gtk/gtk-4.0.css;
  };

  xdg.dataFile = {
    "gtksourceview-5/styles/tokyo-night.xml".source = ./text-editor/tokyo-night.xml;
    "gtksourceview-5/styles/cypherriot.xml".source = ./text-editor/cypherriot.xml;
  };

  dconf.enable = true;
  dconf.settings = {
    "org/gnome/desktop/interface" = {
      color-scheme = "prefer-dark";
      gtk-theme = "Adwaita-dark";
      monospace-font-name = "JetBrainsMono Nerd Font 12";
    };
    "com/github/neithern/g4music" = {
      play-background = true;
      color-scheme = lib.hm.gvariant.mkUint32 4;
      sort-mode = lib.hm.gvariant.mkUint32 0;
      monitor-changes = true;
    };
    "org/gnome/TextEditor" = {
      style-scheme = "tokyo-night";
      style-variant = "dark";
    };
  };

  home.activation.restartXdgPortal = lib.hm.dag.entryAfter [ "writeBoundary" ] ''
    uid=$(id -u)
    if [ -S "/run/user/$uid/systemd/private" ]; then
      run env XDG_RUNTIME_DIR="/run/user/$uid" \
          DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$uid/bus" \
          ${pkgs.systemd}/bin/systemctl --user try-restart xdg-desktop-portal-gtk.service || true
    fi
  '';
}
