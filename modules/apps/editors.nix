{ config, lib, pkgs, ... }:
let
  crush = import ../pkgs/crush.nix { inherit pkgs; };
  apostrophe = pkgs.apostrophe.overrideAttrs (old: {
    patches = (old.patches or []) ++ [ ./apostrophe-single-window.patch ];
  });
in
{
  config = lib.mkIf (config.nixriot.enable && config.nixriot.apps) {
    environment.systemPackages = with pkgs; [
      helix
      gnome-text-editor
      git
    ] ++ lib.optionals config.nixriot.apostrophe [ apostrophe ]
      ++ lib.optionals config.nixriot.crush [ crush ]
      ++ lib.optionals config.nixriot.claude [ claude-code ];
  };
}
