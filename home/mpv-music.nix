{ config, pkgs, ... }:
{
  # mpv-music reads this at startup and passes mpv_args straight to mpv. The
  # input conf is the same one play-music uses, so d/u run
  # `nixriot audio smart-step` rather than mpv's built-in deinterlace toggle.
  #
  # mpv-music runs plain `mpv` from PATH, which is not home-manager's wrapped
  # mpv-with-scripts, so the MPRIS bridge has to be named here or the island and
  # the music widget never see the player.
  xdg.configFile."mpv-music/config.toml".text = ''
    shuffle = false
    mpv_args = [
      "--input-conf=${config.home.homeDirectory}/.config/panacea/mpv-music.conf",
      "--script=${pkgs.mpvScripts.mpris}/share/mpv/scripts/mpris.so",
    ]
  '';
}
