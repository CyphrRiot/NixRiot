{ modulesPath, lib, pkgs, inputs, ... }:
let
  nixriot-install = import ../installer { inherit pkgs; };

  installerSession = (pkgs.writeShellScriptBin "nixriot-installer-session" ''
    if [ "$(tty 2>/dev/null)" != "/dev/tty1" ]; then
      exec ${pkgs.bashInteractive}/bin/bash -l
    fi
    /run/wrappers/bin/sudo ${nixriot-install}/bin/nixriot-install
    status=$?
    echo
    echo "The installer exited with status $status without rebooting."
    echo "Dropping to a shell."
    exec ${pkgs.bashInteractive}/bin/bash -l
  '') // {
    shellPath = "/bin/nixriot-installer-session";
  };
in
{
  imports = [
    "${modulesPath}/installer/cd-dvd/installation-cd-base.nix"
    ../modules/nixriot.nix
  ];

  nixriot = {
    enable = true;
    user = "nixos";
    desktop.enable = false;
    apps = false;
  };

  users.users.nixos = {
    shell = installerSession;
    extraGroups = [
      "wheel"
      "networkmanager"
      "video"
      "audio"
      "input"
      "uinput"
    ];
  };

  boot.plymouth.enable = lib.mkForce false;
  # The ISO mounts its store with `loop`, so the module has to be in the initrd.
  # This overrides modules/nixriot.nix, which loads the display drivers there for
  # the installed system's LUKS prompt; the installer console is text.
  boot.initrd.kernelModules = lib.mkForce [ "loop" "overlay" ];
  # tty0 only. The last console= on the line becomes /dev/console, so adding
  # ttyS0 here sends userspace console output to a serial port that most
  # machines do not have, and the screen stops at the last kernel message.
  # The boot menu keeps its own "Serial console" entry for the machines that
  # do have one.
  boot.kernelParams = lib.mkForce [ "console=tty0" ];
  boot.consoleLogLevel = lib.mkForce 7;

  # The live image runs the same kernel as the installed system, so the
  # installer needs only one kernel and one initrd in the store.

  # The installer image carries every filesystem it might have to handle, and
  # zfs is one of them. nixpkgs marks zfs broken on kernels newer than 6.18, so
  # the out-of-tree module has to go for the image to build at all.
  boot.supportedFilesystems = lib.mkForce [
    "btrfs"
    "cifs"
    "ext2"
    "ext3"
    "ext4"
    "f2fs"
    "iso9660"
    "ntfs"
    "overlay"
    "squashfs"
    "tmpfs"
    "vfat"
    "xfs"
  ];

  environment.etc."nixriot".source = lib.cleanSource ../.;

  # Netinstall with a head start: the flake inputs are carried so the flake
  # evaluates offline, and the heaviest parts of the installed system are
  # pre-seeded so nixos-install downloads less. Anything not listed here comes
  # from cache.nixos.org. The machine inherits this flake's nixpkgs pin, so the
  # pre-seeded store paths are byte-identical to the ones the install wants.
  isoImage.storeContents = [
    inputs.nixpkgs.outPath
    inputs.home-manager.outPath

    pkgs.mesa
    pkgs.firefox
    pkgs.qt6.qtdeclarative
    pkgs.qt6.qtmultimedia
    pkgs.helix
    pkgs.gvfs
    pkgs.hyprland
    pkgs.quickshell
    pkgs.transmission_4-gtk
    pkgs.mpv
    # mpv-music is built locally and is not on cache.nixos.org, so the
    # installer must not have to fetch its crates from the network.
    (import ../modules/pkgs/mpv-music.nix {
      pkgs = inputs.nixpkgs-music.legacyPackages.${pkgs.stdenv.hostPlatform.system};
    })
    pkgs.gnome-text-editor
    pkgs.foot
    pkgs.fish
    pkgs.git
    pkgs.kora-icon-theme
    pkgs.bibata-cursors
  ];

  image.baseName = lib.mkForce "NixRiot";

  # Better ratio than zstd -19; slower build.
  isoImage.squashfsCompression = lib.mkForce "xz -Xdict-size 100%";

  environment.systemPackages = with pkgs; [
    git
    gptfdisk
    parted
    dosfstools
    e2fsprogs
    cryptsetup
    util-linux
    nixriot-install
  ];

  boot.loader.grub.memtest86.enable = lib.mkForce false;
}
