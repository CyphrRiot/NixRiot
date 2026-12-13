{ config, lib, pkgs, ... }:
let
  crush = import ../pkgs/crush.nix { inherit pkgs; };
in
{
  config = lib.mkIf (config.nixriot.enable && config.nixriot.apps) {
    environment.systemPackages = with pkgs; [
      helix
      gnome-text-editor
      apostrophe
      git
    ] ++ lib.optionals config.nixriot.crush [ crush ]
      ++ lib.optionals config.nixriot.claude [ claude-code ];
  };
}
