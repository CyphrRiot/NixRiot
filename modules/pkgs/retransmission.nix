{
  lib,
  stdenv,
  fetchFromGitHub,
  buildNpmPackage,
  cmake,
  pkg-config,
  python3,
  gettext,
  openssl,
  curl,
  libevent,
  systemdLibs,
  zlib,
  libarchive,
  dht,
  fast-float,
  fmt,
  libpsl,
  miniupnpc,
  libnatpmp,
  sigslot,
  simdutf,
  yyjson,
  gtkmm4,
  wrapGAppsHook4,
}:

let
  inherit (lib) optionals;

  version = "4.2.0-dev-unstable-2027-01-01";
  rev = "8ea1dbda6c9f244aec1facfb626de2c8fcce969b";

  src = fetchFromGitHub {
    owner = "retransmission";
    repo = "retransmission";
    inherit rev;
    hash = "sha256-TvgvVPLklFLV6vAWICI4xJlNVV4E6vocNIasA5oFsno=";
    fetchSubmodules = true;
  };

  web = buildNpmPackage {
    pname = "retransmission-web";
    inherit version src;
    sourceRoot = "${src.name}/web";
    npmDepsHash = "sha256-OB6aFsEErGbsRc0tJNcokRyGKEnlSTMFTKw3ervxCYo=";

    installPhase = ''
      runHook preInstall

      cp -r public_html "$out"

      runHook postInstall
    '';
  };
in
stdenv.mkDerivation {
  pname = "retransmission";
  inherit version src;

  strictDeps = true;
  __structuredAttrs = true;
  doCheck = false;

  postPatch = ''
    rm -rf web/public_html
    cp -r ${web} web/public_html
    printf '%s\n' '${rev}' > REVISION
  '';

  cmakeFlags = [
    "-DENABLE_CLI=ON"
    "-DENABLE_DAEMON=ON"
    "-DENABLE_GTK=ON"
    "-DENABLE_QT=OFF"
    "-DENABLE_UTILS=ON"
    "-DENABLE_TESTS=OFF"
    "-DRUN_CLANG_TIDY=OFF"
    "-DINSTALL_TRANSMISSION_SYMLINKS=OFF"
    "-DUSE_GTK_VERSION=4"
    "-DWITH_CRYPTO=openssl"
    "-DUSE_SYSTEM_SMALL=OFF"
  ];

  nativeBuildInputs = [
    pkg-config
    cmake
    python3
    gettext
    wrapGAppsHook4
  ];

  buildInputs = [
    curl
    dht
    fast-float
    fmt
    libarchive
    libevent
    libnatpmp
    libpsl
    miniupnpc
    openssl
    sigslot
    simdutf
    yyjson
    zlib
    gtkmm4
  ]
  ++ optionals stdenv.hostPlatform.isLinux [ systemdLibs ];

  passthru = {
    inherit web;
  };

  meta = {
    description = "Fast, easy and free BitTorrent client";
    homepage = "https://retransmission.org";
    license = with lib.licenses; [
      gpl2Plus
      mit
    ];
    mainProgram = "retransmission-gtk";
    platforms = lib.platforms.unix;
  };
}
