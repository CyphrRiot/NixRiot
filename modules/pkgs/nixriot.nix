{ pkgs }:
let
  version = pkgs.lib.removeSuffix "\n" (builtins.readFile ../../VERSION);
in
pkgs.buildGoModule {
  pname = "nixriot";
  inherit version;

  src = ../../source;
  vendorHash = null;
  env.CGO_ENABLED = "0";

  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  meta = {
    description = "NixRiot desktop helper";
    homepage = "https://github.com/CyphrRiot/NixRiot";
    license = pkgs.lib.licenses.mit;
    mainProgram = "nixriot";
  };
}
