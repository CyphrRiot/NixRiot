{ config, lib, self, ... }:
{
  imports = [ ./configuration.nix ];

  image.baseName = lib.mkOverride 10 "NixRiot-Offline";

  isoImage.storeContents = lib.mkForce (
    [ config.system.build.toplevel ]
    ++ [ self.nixosConfigurations.seed.config.system.build.toplevel ]
  );

  isoImage.squashfsCompression = lib.mkOverride 10 "xz -Xdict-size 100% -Xbcj x86 -b 1M";

  environment.etc."nixriot-offline".text = "1";
}
