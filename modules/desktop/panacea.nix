{ config, lib, pkgs, ... }:
let
  qmlImportPath = lib.makeSearchPath "lib/qt-6/qml" [
    pkgs.qt6.qtmultimedia
  ];
in
{
  config = lib.mkIf (config.nixriot.enable && config.nixriot.desktop.enable) {
    programs.hyprland.enable = true;
    hardware.graphics.enable = true;
    services.xserver.enable = true;

    services.displayManager.sddm.enable = true;
    services.displayManager.sddm.wayland.enable = true;

    xdg.portal.enable = true;
    xdg.portal.extraPortals = with pkgs; [
      xdg-desktop-portal-hyprland
      xdg-desktop-portal-gtk
    ];
    xdg.portal.config = {
      common.default = [ "gtk" ];
      hyprland.default = [ "hyprland" "gtk" ];
    };

    security.polkit.enable = true;
    security.polkit.extraConfig = ''
      polkit.addRule(function(action, subject) {
        if (action.id == "org.freedesktop.policykit.exec" &&
            action.lookup("program") == "/run/current-system/sw/bin/timedatectl" &&
            subject.isInGroup("wheel")) {
          return polkit.Result.YES;
        }
        if ((action.id == "org.freedesktop.timedate1.set-timezone" ||
             action.id == "org.freedesktop.timedate1.set-time" ||
             action.id == "org.freedesktop.timedate1.set-ntp") &&
            subject.isInGroup("wheel")) {
          return polkit.Result.YES;
        }
      });
    '';
    security.rtkit.enable = true;
    security.pam.services.swaylock = { };
    services.gnome.gnome-keyring.enable = true;
    programs.dconf.enable = true;

    hardware.bluetooth.enable = true;
    services.upower.enable = true;
    services.power-profiles-daemon.enable = true;
    services.libinput.enable = true;

    services.udisks2.enable = true;
    services.gvfs.enable = true;

    services.pipewire = {
      enable = true;
      alsa.enable = true;
      pulse.enable = true;
    };

    networking.networkmanager.enable = true;

    services.mullvad-vpn = {
      enable = config.nixriot.mullvad;
      gui.enable = config.nixriot.mullvad;
    };

    environment.sessionVariables = {
      NIXOS_OZONE_WL = "1";
      QML2_IMPORT_PATH = qmlImportPath;
      QML_IMPORT_PATH = qmlImportPath;
      QT_PLUGIN_PATH = lib.makeSearchPath "lib/qt-6/plugins" [
        pkgs.qt6.qtimageformats
        pkgs.qt6.qtbase
      ];
    };

    environment.systemPackages = with pkgs; [
      quickshell
      hyprland
      hyprpaper
      hyprsunset
      hypridle
      foot
      fish
      grim
      slurp
      wl-clipboard
      cliphist
      wf-recorder
      cava
      libnotify
      brightnessctl
      playerctl
      pavucontrol
      networkmanagerapplet
      bluez
      bluez-tools
      upower
      power-profiles-daemon
      swappy
      jq
      gnome-keyring

      ddcutil
      wireplumber
      xdg-utils
      glib
      gsettings-desktop-schemas
      pciutils
      util-linux
      file
      openssl
      python3

      qt6.qtmultimedia
      qt6.qtdeclarative
      qt6.qtimageformats

      udisks2
      udiskie
      gvfs
    ] ++ lib.optionals config.nixriot.ocr [ tesseract ]
      ++ lib.optionals config.nixriot.apps [ mpvpaper ];

    systemd.user.services.bt-agent = {
      description = "Bluetooth pairing agent";
      wantedBy = [ "default.target" ];
      serviceConfig = {
        ExecStart = "${pkgs.bluez-tools}/bin/bt-agent -c NoInputNoOutput";
        Restart = "always";
      };
    };

    systemd.user.services.nixriot-audio-default = {
      description = "Restore the chosen audio output after the card has probed";
      after = [ "wireplumber.service" ];
      wantedBy = [ "default.target" ];
      serviceConfig = {
        Type = "oneshot";
        ExecStart = "${pkgs.writeShellScript "nixriot-audio-default" ''
          set -u
          state="$HOME/.local/state/wireplumber/default-nodes"
          [ -r "$state" ] || exit 0
          sink=$(sed -n 's/^default\.configured\.audio\.sink=//p' "$state" | head -1)
          [ -n "$sink" ] || exit 0
          i=0
          while [ "$i" -lt 30 ]; do
            id=$(${pkgs.pipewire}/bin/pw-dump 2>/dev/null \
              | ${pkgs.jq}/bin/jq -r --arg n "$sink" \
                '.[] | select(.type == "PipeWire:Interface:Node" and .info.props["node.name"] == $n) | .id' \
              | head -1)
            if [ -n "$id" ]; then
              ${pkgs.wireplumber}/bin/wpctl set-default "$id" >/dev/null 2>&1 || true
              exit 0
            fi
            i=$((i + 1))
            sleep 0.5
          done
          exit 0
        ''}";
      };
    };
  };
}
