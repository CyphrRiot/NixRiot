{ lib, config, pkgs, self, ... }:
let
  cfg = config.nixriot;
  nixriot = import ./pkgs/nixriot.nix { inherit pkgs; };
  fingerprintGate = pkgs.writeShellScript "nixriot-fingerprint-gate" ''
    #!${pkgs.runtimeShell}
    [ -e /var/lib/nixriot/fingerprint-auth ] || exit 0
    for f in /proc/acpi/button/lid/*/state; do
      [ -r "$f" ] || continue
      state=""
      IFS= read -r state < "$f" || true
      case "$state" in
        *open*) ;;
        *) exit 0 ;;
      esac
    done
    exit 1
  '';
in
{
  imports = [
    ./desktop/panacea.nix
    ./desktop/theme.nix
    ./desktop/sddm.nix
    ./desktop/plymouth.nix
    ./desktop/panacea-root.nix
    ./update.nix
    ./features.nix
    ./apps/shell.nix
    ./apps/editors.nix
    ./apps/media.nix
    ./apps/office.nix
    ./apps/games.nix
    ./crypto/monero.nix
    ./crypto/bitcoin.nix
    ./crypto/glyphriot.nix
    ./crypto/wireguard.nix
    ./security/hardening.nix
    ./security/backup.nix
  ];

  options.nixriot = {
    enable = lib.mkEnableOption "the NixRiot system profile";

    hostName = lib.mkOption {
      type = lib.types.str;
      default = "nixriot";
      description = "Hostname for the installed system.";
    };

    user = lib.mkOption {
      type = lib.types.str;
      default = "user";
      description = "Primary desktop user.";
    };

    desktop.enable = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Enable the NixRiot desktop.";
    };

    crypto = {
      monero = lib.mkEnableOption "the Monero GUI wallet";
      bitcoin = lib.mkEnableOption "Bitcoin Core and Bitcoin Qt";
    };

    media.transmission = lib.mkEnableOption "the Transmission BitTorrent client";

    games = lib.mkEnableOption "the curated OpenRiot game collection";

    apps = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = ''
        Install the desktop application set (shell and CLI tools, editors,
        media, office, backup). Turn off for the live installer image, which
        only needs the desktop and the installer. Everything here rides in the
        ISO, which is close to GitHub's 2 GiB asset limit.
      '';
    };

    ocr = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = ''
        Install tesseract for the screenshot text feature. It pulls about a
        gigabyte of language data, so it is off by default.
      '';
    };

    packages = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      description = ''
        Extra packages from nixpkgs, by attribute name, for example
        `[ "claude-code" ]` or `[ "kdePackages.kate" ]`. Set this in
        hosts/installed/local.nix, which updates preserve.
      '';
    };

    office = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = ''
        Install LibreOffice, about 1 GB of closure. Off by default; the rest
        of the office set (zathura, file-roller) is always installed.
      '';
    };

    claude = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = ''
        Install Claude Code, the command-line agent from Anthropic. Off by
        default; the package is unfree.
      '';
    };

    npu = lib.mkEnableOption "Intel NPU support (driver, firmware, Level Zero)";

    apostrophe = lib.mkEnableOption "the Apostrophe markdown editor, which pulls in about 2.5 GB of TeX Live";

    plymouth = lib.mkEnableOption "the NixRiot boot splash (Plymouth)";

    kernel = lib.mkOption {
      type = lib.types.enum [ "lts" "latest" ];
      default = "latest";
      description = ''
        Linux kernel branch: "latest" tracks mainline 7.x, "lts" stays on the
        NixOS default long-term branch (6.18).
      '';
    };

    autologin = lib.mkEnableOption "automatic login into the desktop session";

    ssh = lib.mkEnableOption "the OpenSSH server";

    signal = lib.mkEnableOption "Signal Desktop";

    crush = lib.mkEnableOption "the Crush AI assistant";

    mullvad = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Install the Mullvad daemon and CLI (no GUI); set false to omit it.";
    };

    plymouthLogo = lib.mkOption {
      type = lib.types.path;
      default = ../panacea/panacea/assets/logo-256.png;
      description = ''
        PNG drawn as the Plymouth logo on the splash. Defaults to the Panacea
        mark; point it at another square PNG to change it.
      '';
    };

    fingerprint = {
      enable = lib.mkEnableOption "fingerprint reader support (fprintd)";

      pam = lib.mkOption {
        type = lib.types.bool;
        default = false;
        description = ''
          Add fingerprint auth to login, sudo and polkit. Leave this off until
          `fprintd-enroll` and `fprintd-verify` succeed with the reader, so a
          reader that does not work cannot interfere with password login.
        '';
      };

      tod = {
        enable = lib.mkEnableOption "Touch OEM Driver support for readers that need it";

        driver = lib.mkOption {
          type = lib.types.nullOr lib.types.package;
          default = null;
          description = ''
            ToD driver package for the reader, for example
            `pkgs.libfprint-2-tod1-goodix`. Required when `tod.enable` is set.
          '';
        };
      };
    };
  };

  config = lib.mkIf cfg.enable {
    nixpkgs.config.allowUnfree = true;

    system.stateVersion = "26.05";

    system.nixos.distroName = "NixRiot";

    environment.etc."nixriot-version".text = config.system.nixos.label + "\n";

    documentation.enable = false;
    documentation.man.enable = false;
    documentation.nixos.enable = false;
    documentation.info.enable = false;
    documentation.doc.enable = false;

    fonts.enableDefaultPackages = false;
    boot.loader.timeout = lib.mkOverride 10 1;

    nix.settings.auto-optimise-store = true;
    nix.settings.min-free = 5 * 1024 * 1024 * 1024;
    nix.settings.max-free = 15 * 1024 * 1024 * 1024;

    # NixOS pins nixpkgs in /etc/nix/registry.json for flake-built systems,
    # which puts the whole nixpkgs source tree (209 MiB) in every install just
    # so `nix run nixpkgs#...` can reuse it. Nothing here needs that.
    nixpkgs.flake.setFlakeRegistry = false;
    nixpkgs.flake.setNixPath = false;

    system.activationScripts.binbash = ''
      ln -sfn ${pkgs.bashInteractive}/bin/bash /bin/bash
    '';

    # An activation killed part way through leaves /.bin.tmp as a real
    # directory, and every later switch then fails with
    # "cannot overwrite non-directory '/bin' with directory '/.bin.tmp'".
    systemd.tmpfiles.rules = [ "R /.bin.tmp" ];

    boot.consoleLogLevel = 4;
    boot.zfs.forceImportRoot = false;

    # Compressed RAM swap keeps cold pages out of the way without a disk
    # swapfile. The dirty caps stop a large copy, such as an rsync from a USB
    # disk, from accumulating unflushed writes until the whole session stalls.
    zramSwap = {
      enable = true;
      memoryPercent = 50;
      algorithm = "zstd";
      priority = 100;
    };

    # systemd-oomd reads zram usage as swap usage, so it kills the largest
    # cgroup while RAM is still free. The kernel killer with
    # oom_kill_allocating_task is the behaviour ArchRiot settled on.
    systemd.oomd.enable = false;

    # The switch rewrites the user D-Bus configuration every generation, and the
    # reload that follows drops the session bus under running apps, which is
    # enough to abort Chromium and Electron programs. Defer it to the next login.
    systemd.user.services.dbus-broker = {
      reloadIfChanged = lib.mkForce false;
      restartIfChanged = lib.mkForce false;
    };

    boot.kernelPackages = lib.mkDefault (
      if cfg.kernel == "latest" then pkgs.linuxPackages_latest else pkgs.linuxPackages);

    boot.kernelParams = [ "quiet" "fbcon=nodefer" "amdgpu.dcdebugmask=0x410" "i915.enable_psr=0" "i915.enable_fbc=0" "i915.enable_dc=0" "xe.enable_psr=0" ];

    # The passphrase prompt is written to the console the initrd runs on. On
    # some Intel panels the firmware framebuffer ignores the partial updates the
    # console makes, so the prompt stays invisible until a key forces a redraw.
    # Loading the display driver here puts the initrd console on the GPU.
    # Lunar Lake uses xe; older Intel panels need i915; AMD needs amdgpu.
    boot.initrd.kernelModules = [ "i915" "xe" "amdgpu" ];

    boot.kernel.sysctl = {
      "vm.dirty_background_bytes" = 67108864;
      "vm.dirty_bytes" = 268435456;
      "vm.oom_kill_allocating_task" = 1;
      "vm.vfs_cache_pressure" = 200;
    };

    # The graphical-desktop profile turns this on by default; it pulls
    # speech-dispatcher and about 270 MB of mbrola voices.
    services.speechd.enable = false;

    # Lid handling belongs to the session, not logind. logind starts before the
    # graphical session and suspends the moment it sees a closed lid, which
    # hangs a reboot started with the lid shut. This is not the same as
    # "docked": logind has no concept of connected displays, so an external
    # monitor never made it ignore the lid. The desktop now decides: see
    # panacea/hypr/lua/lid.lua, which suspends when the lid is closed without an
    # external display and leaves the machine awake when one is attached.
    services.logind.settings.Login = {
      HandleLidSwitch = "ignore";
      HandleLidSwitchExternalPower = "ignore";
      HandleLidSwitchDocked = "ignore";
    };

    # Ship only the firmware a laptop can use. Dropped: whole-ARM-SoC qcom,
    # server NICs (mellanox, netronome, dpaa2, qed, liquidio, cxgb4, bnx2x,
    # sfc, qlogic) and the Marvell Prestera switch ASIC. Kept: every x86
    # Wi-Fi/BT/GPU/audio family, NVIDIA included.
    hardware.enableAllFirmware = lib.mkForce false;
    hardware.enableRedistributableFirmware = lib.mkForce false;
    hardware.wirelessRegulatoryDatabase = true;
    hardware.firmware = lib.mkForce ([
      (pkgs.linux-firmware.overrideAttrs (old: {
        postInstall = (old.postInstall or "") + ''
          rm -rf $out/lib/firmware/qcom \
                 $out/lib/firmware/mellanox \
                 $out/lib/firmware/netronome \
                 $out/lib/firmware/dpaa2 \
                 $out/lib/firmware/qed \
                 $out/lib/firmware/liquidio \
                 $out/lib/firmware/cxgb4 \
                 $out/lib/firmware/bnx2x \
                 $out/lib/firmware/sfc \
                 $out/lib/firmware/qlogic \
                 $out/lib/firmware/mrvl/prestera
          # qcom holds the Adreno blobs that root-level symlinks point into, so
          # drop the symlinks the removals left dangling.
          find $out/lib/firmware -xtype l -delete
        '';
      }))
      pkgs.sof-firmware
      pkgs.alsa-firmware
      pkgs.rtl8761b-firmware
      pkgs.ipw2200-firmware
      pkgs.rt5677-firmware
      pkgs.zd1211fw
      pkgs.rtl8192su-firmware
    ] ++ lib.optionals cfg.npu [ pkgs.intel-npu-driver.firmware ]);

    # mkDefault, not a plain assignment: on a machine with an Intel NPU,
    # nixos-generate-config writes `hardware.cpu.intel.npu.enable = true;` into
    # the generated hardware-configuration.nix, and two plain definitions of one
    # option is a hard error that stops nixos-install. A virtual machine has no
    # NPU device, which is why this only ever failed on real hardware.
    hardware.cpu.intel.npu.enable = lib.mkDefault cfg.npu;

    networking.hostName = cfg.hostName;
    system.nixos.label = lib.removeSuffix "\n" (builtins.readFile ../VERSION);
    # Null lets /etc/localtime be set at run time (the pill uses timedatectl).
    # A fixed value here would overwrite it on every rebuild and update.
    time.timeZone = null;
    i18n.defaultLocale = "en_US.UTF-8";

    users.users.${cfg.user} = lib.mkIf cfg.desktop.enable {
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

    security.sudo.wheelNeedsPassword = lib.mkIf cfg.desktop.enable true;

    programs.ssh.startAgent = true;
    services.gnome.gcr-ssh-agent.enable = lib.mkForce false;

    nix.settings.experimental-features = [ "nix-command" "flakes" ];

    services.displayManager.autoLogin = lib.mkIf cfg.autologin {
      enable = true;
      user = cfg.user;
    };

    environment.etc."nixriot-image-revision".text = self.rev or self.dirtyRev or "unknown";

    services.fprintd.enable = lib.mkIf (cfg.desktop.enable || cfg.fingerprint.enable) true;
    services.fprintd.tod.enable =
      lib.mkIf (cfg.fingerprint.enable && cfg.fingerprint.tod.enable) true;
    services.fprintd.tod.driver =
      lib.mkIf (cfg.fingerprint.enable && cfg.fingerprint.tod.enable)
        cfg.fingerprint.tod.driver;

    security.pam.services = lib.genAttrs [ "login" "sudo" "polkit-1" "sddm" "swaylock" ] (name: {
      fprintAuth = true;
      rules.auth.fprintGate = {
        order = 11350;
        control = "[success=1 default=ignore]";
        modulePath = "${pkgs.pam}/lib/security/pam_exec.so";
        args = [ "quiet" "${fingerprintGate}" ];
      };
    });

    environment.systemPackages = (with pkgs; [
      git
      curl
      gnupg
      rsync
      unzip
      zip
      xz
      fprintd
    ]) ++ [ nixriot ] ++ (map (name: lib.getAttrFromPath (lib.splitString "." name) pkgs) cfg.packages);

    assertions = [
      {
        assertion = lib.all (name: lib.hasAttrByPath (lib.splitString "." name) pkgs) cfg.packages;
        message = ''nixriot.packages names something that is not in nixpkgs: ${lib.concatStringsSep ", " (builtins.filter (name: !lib.hasAttrByPath (lib.splitString "." name) pkgs) cfg.packages)}'';
      }
    ];
  };
}
