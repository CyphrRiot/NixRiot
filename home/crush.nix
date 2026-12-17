{ pkgs, lib, osConfig, ... }:
let
  crush = import ../modules/pkgs/crush.nix { inherit pkgs; };
in
{
  home.packages = lib.optionals (osConfig.nixriot.apps && osConfig.nixriot.crush) [ crush ];
}
