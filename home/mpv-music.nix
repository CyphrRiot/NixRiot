{ config, ... }:
{
  # mpv-music reads this at startup and passes mpv_args straight to mpv. The
  # input conf is the same one play-music uses, so d/u run smart_volume.sh
  # rather than mpv's built-in deinterlace toggle.
  xdg.configFile."mpv-music/config.toml".text = ''
    mpv_args = ["--input-conf=${config.home.homeDirectory}/.config/panacea/mpv-music.conf"]
  '';
}
