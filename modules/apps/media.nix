{ config, lib, pkgs, ... }:
{
  config = lib.mkIf (config.nixriot.enable && config.nixriot.apps) {
    environment.systemPackages = with pkgs; [
      (mpv.override { youtubeSupport = false; })
      gapless
      ffmpeg
      ffmpegthumbnailer
      cava
      sound-theme-freedesktop
    ] ++ lib.optionals config.nixriot.media.transmission [
      pkgs.transmission_4-gtk
    ] ++ [ (import ../pkgs/mpv-music.nix { inherit pkgs; }) ];

    systemd.tmpfiles.rules = [
      "d /home/${config.nixriot.user}/Music 0750 ${config.nixriot.user} users -"
    ];

    environment.sessionVariables.XDG_DATA_DIRS = [
      "${pkgs.gapless}/share/gsettings-schemas/${pkgs.gapless.name}"
    ];
  };
}
