{ pkgs }:
pkgs.rustPlatform.buildRustPackage {
  pname = "mpv-music";
  version = "0.30.0";

  src = pkgs.fetchCrate {
    pname = "mpv-music";
    version = "0.30.0";
    hash = "sha256-+Ny3TNFCy9aeCtdDW9vHSRYdCIfNKgtrrp9vh0/roL8=";
  };

  cargoHash = "sha256-et0iCVqNGA5ekSvknG4CKWZRWLT65pFnfFe17YLO8qo=";

  nativeBuildInputs = [ pkgs.makeWrapper ];

  doCheck = false;

  postFixup = ''
    wrapProgram $out/bin/mpv-music \
      --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.mpv ]}
  '';

  meta = {
    description = "TUI music player wrapper for mpv";
    homepage = "https://github.com/FurqanHun/mpv-music";
    license = pkgs.lib.licenses.mit;
    mainProgram = "mpv-music";
    platforms = pkgs.lib.platforms.unix;
  };
}
