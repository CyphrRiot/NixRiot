{ config, lib, pkgs, ... }:
{
  imports = [
    ./hardware-configuration.nix
    ../../modules/nixriot.nix
  ];

  nixriot = {
    enable = true;
    hostName = "nixriot";
    user = "user";
    desktop.enable = true;
    crypto = {
      monero = false;
      bitcoin = false;
    };
    media.transmission = false;
    games = false;
  };

  users.users.user = {
    isNormalUser = true;
    group = "users";
    homeMode = "0750";
    extraGroups = [
      "wheel"
      "networkmanager"
      "video"
      "audio"
      "input"
      "uinput"
    ];
  };

  security.sudo.wheelNeedsPassword = true;

  home-manager.users.user = import ../../home;

  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;

  fileSystems."/" = {
    device = "/dev/disk/by-label/nixos";
    fsType = "ext4";
  };

  fileSystems."/boot" = {
    device = "/dev/disk/by-label/BOOT";
    fsType = "vfat";
    options = [ "fmask=0077" "dmask=0077" ];
  };

  swapDevices = [ ];
}
