{ lib, ... }:
{
  imports = [ ../../modules/nixriot.nix ];

  nixriot = {
    enable = true;
    user = "user";
    hostName = "nixriot";
    desktop.enable = true;
    apps = true;
    office = false;
  };

  home-manager.users.user = import ../../home;

  fileSystems."/" = {
    device = "none";
    fsType = "tmpfs";
  };

  boot.loader.grub.enable = false;
  boot.loader.systemd-boot.enable = false;
  boot.loader.efi.canTouchEfiVariables = false;
}
