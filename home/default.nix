{ osConfig, ... }:
{
  imports = [
    ./fish.nix
    ./helix.nix
    ./crush.nix
    ./xdg.nix
    ./gtk.nix
    ./panacea.nix
    ./mpv-music.nix
    ./launcher.nix
  ];

  home.username = osConfig.nixriot.user;
  home.homeDirectory = "/home/${osConfig.nixriot.user}";
  home.stateVersion = "26.05";
}
