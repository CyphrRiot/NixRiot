{ config, lib, pkgs, ... }:
{
  config = lib.mkIf config.nixriot.enable {
    networking.firewall.enable = true;

    services.openssh.enable = config.nixriot.ssh;
    services.openssh.settings.PasswordAuthentication = false;
    services.openssh.settings.PermitRootLogin = "no";

    networking.networkmanager.wifi.macAddress = "random";
    networking.networkmanager.ethernet.macAddress = "random";

    boot.kernel.sysctl = {
      "kernel.kptr_restrict" = 2;
      "kernel.dmesg_restrict" = 1;
      "kernel.perf_event_paranoid" = 3;
      "kernel.kexec_load_disabled" = 1;
      "dev.tty.ldisc_autoload" = 0;
      "net.ipv4.conf.all.rp_filter" = 1;
      "net.ipv4.tcp_syncookies" = 1;
      "net.ipv4.tcp_rfc1337" = 1;
      "net.ipv6.conf.all.accept_redirects" = 0;
      "net.ipv6.conf.default.accept_redirects" = 0;
      "fs.protected_fifos" = 2;
    };

    boot.kernelParams = [ "slab_nomerge" ];

    boot.blacklistedKernelModules = [
      "dccp" "sctp" "rds" "tipc"
      "n-hdlc" "ax25" "netrom" "x25" "rose"
      "decnet" "econet" "af_802154" "ipx" "appletalk"
      "can" "atm" "firewire-core"
    ];
  };
}
