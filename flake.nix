{
  description = "NixRiot: NixOS + Panacea + OpenRiot features";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    # mpv-music is built from a crate inside this repo, so any nixpkgs move
    # changes its stdenv and rustc and forces a fresh Rust build on every
    # machine. This pin moves only when someone runs `nix flake update
    # nixpkgs-music`, so ordinary `make update` runs reuse the cached build.
    nixpkgs-music.url = "github:NixOS/nixpkgs/23bf3288d87fd6d46b0f2ef6e7050b770839f5d6";

    home-manager = {
      url = "github:nix-community/home-manager";
      inputs.nixpkgs.follows = "nixpkgs";
    };

  };

  outputs =
    { self, nixpkgs, home-manager, ... }@inputs:
    let
      system = "x86_64-linux";
      lib = nixpkgs.lib;
      specialArgs = {
        inherit self inputs;
        panaceaSrc = ./panacea;
      };
      mkHost = { hostModule }: lib.nixosSystem {
        inherit system specialArgs;
        modules = [
          hostModule
          home-manager.nixosModules.home-manager
          {
            home-manager.useGlobalPkgs = true;
            home-manager.useUserPackages = true;
            home-manager.extraSpecialArgs = specialArgs;
          }
        ];
      };
    in
    {
      nixosConfigurations.nixriot = mkHost {
        hostModule = ./hosts/example/configuration.nix;
      };

      nixosConfigurations.installed = mkHost {
        hostModule = ./hosts/installed/default.nix;
      };

      nixosConfigurations.live = lib.nixosSystem {
        inherit system specialArgs;
        modules = [ ./iso/configuration.nix ];
      };

      packages.${system} = {
        iso = self.nixosConfigurations.live.config.system.build.isoImage;

        mpv-music = import ./modules/pkgs/mpv-music.nix {
          pkgs = inputs.nixpkgs-music.legacyPackages.${system};
        };

        nixriot = import ./modules/pkgs/nixriot.nix {
          pkgs = inputs.nixpkgs.legacyPackages.${system};
        };

        retransmission = nixpkgs.legacyPackages.${system}.callPackage ./modules/pkgs/retransmission.nix { };
      };

      formatter.${system} = nixpkgs.legacyPackages.${system}.nixfmt-rfc-style;

      devShells.${system}.default = nixpkgs.legacyPackages.${system}.mkShell {
        packages = with nixpkgs.legacyPackages.${system}; [ gnumake git gh jq curl gnupg openssl ];
      };
    };
}
