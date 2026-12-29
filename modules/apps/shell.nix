{ config, lib, pkgs, ... }:
{
  config = lib.mkIf (config.nixriot.enable && config.nixriot.apps) {
    programs.fish.enable = true;
    programs.fish.generateCompletions = false;
    users.defaultUserShell = pkgs.fish;

    environment.systemPackages = with pkgs; [
      fish
      ripgrep
      fd
      btop
      fastfetch
      lsd
      bat
      pv
      jq
      tmux
    ] ++ lib.optionals config.nixriot.signal [
      pkgs.signal-desktop
    ] ++ lib.optionals config.nixriot.telegram [
      pkgs.telegram-desktop
    ];
  };
}
