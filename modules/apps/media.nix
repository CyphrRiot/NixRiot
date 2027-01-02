{ config, lib, pkgs, inputs, ... }:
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
      (pkgs.callPackage ../pkgs/retransmission.nix { })
    ] ++ [ (import ../pkgs/mpv-music.nix {
      pkgs = inputs.nixpkgs-music.legacyPackages.${pkgs.stdenv.hostPlatform.system};
    }) ];

    systemd.tmpfiles.rules = [
      "d /home/${config.nixriot.user}/Music 0750 ${config.nixriot.user} users -"
    ];

    environment.sessionVariables.XDG_DATA_DIRS = [
      "${pkgs.gapless}/share/gsettings-schemas/${pkgs.gapless.name}"
    ];
  };
}
