{ pkgs }:
pkgs.stdenvNoCC.mkDerivation {
  pname = "crush";
  version = "1.2.0";

  src = pkgs.fetchurl {
    url = "https://github.com/charmbracelet/crush/releases/download/v1.2.0/crush_1.2.0_Linux_x86_64.tar.gz";
    hash = "sha256-VquBnK/NCVQ3zsnqQ8Zw4CHDM46qPsEzA8xXawXmMoQ=";
  };

  sourceRoot = "crush_1.2.0_Linux_x86_64";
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
