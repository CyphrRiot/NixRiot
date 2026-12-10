{ pkgs }:
pkgs.stdenvNoCC.mkDerivation {
  pname = "crush";
  version = "1.0.0";

  src = pkgs.fetchurl {
    url = "https://github.com/charmbracelet/crush/releases/download/v1.0.0/crush_1.0.0_Linux_x86_64.tar.gz";
    hash = "sha256-D0tcc34ICm2F2sx7lHUjGYcytUPInZi2hr96HV2ruZ4=";
  };

  sourceRoot = "crush_1.0.0_Linux_x86_64";
  installPhase = ''
    install -Dm755 crush $out/bin/crush
  '';

  meta = {
    description = "Charmbracelet Crush, prebuilt";
    homepage = "https://github.com/charmbracelet/crush";
    license = pkgs.lib.licenses.fsl11Mit;
    mainProgram = "crush";
    platforms = [ "x86_64-linux" ];
  };
}
