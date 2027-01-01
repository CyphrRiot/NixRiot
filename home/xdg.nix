{ pkgs, lib, ... }:
{
  xdg.enable = true;

  xdg.userDirs = {
    enable = true;
    createDirectories = true;
    documents = "$HOME/Documents";
    download = "$HOME/Downloads";
    music = "$HOME/Music";
    pictures = "$HOME/Pictures";
    videos = "$HOME/Videos";
    desktop = "$HOME/Desktop";
    publicShare = "$HOME/Public";
    templates = "$HOME/Templates";
  };

  xdg.mimeApps = {
    enable = true;
    defaultApplications = {
      "text/html" = "firefox.desktop";
      "x-scheme-handler/http" = "firefox.desktop";
      "x-scheme-handler/https" = "firefox.desktop";
      "application/pdf" = "firefox.desktop";
      "text/markdown" = "text-editor.desktop";
      "text/x-markdown" = "text-editor.desktop";
      "text/plain" = "text-editor.desktop";
      "inode/directory" = "panacea-files.desktop";

      "image/png" = "panacea-media.desktop";
      "image/jpeg" = "panacea-media.desktop";
      "image/gif" = "panacea-media.desktop";
      "image/webp" = "panacea-media.desktop";
      "image/bmp" = "panacea-media.desktop";
      "image/tiff" = "panacea-media.desktop";
      "image/svg+xml" = "panacea-media.desktop";

      "video/mp4" = "mpv.desktop";
      "video/webm" = "mpv.desktop";
      "video/x-matroska" = "mpv.desktop";
      "video/quicktime" = "mpv.desktop";
    };
  };

  xdg.dataFile = {
    "applications/text-editor.desktop".text = ''
      [Desktop Entry]
      Type=Application
      Name=Text Editor
      Exec=env GSK_RENDERER=cairo gnome-text-editor %U
      Icon=org.gnome.TextEditor
      Terminal=false
      Categories=Utility;TextEditor;
      MimeType=text/plain;text/markdown;text/x-markdown;text/rtf;application/json;
    '';

    "applications/mpv.desktop".text = ''
      [Desktop Entry]
      Type=Application
      Name=Media Player
      TryExec=mpv
      Exec=mpv --player-operation-mode=pseudo-gui -- %U
      Icon=mpv
      Terminal=false
      Categories=AudioVideo;Audio;Video;Player;TV;
      MimeType=video/mp4;video/webm;video/x-matroska;video/quicktime;audio/mpeg;audio/flac;audio/ogg;audio/wav;audio/mp4;audio/x-m4a;
      StartupWMClass=mpv
    '';

  };

  programs.mpv = {
    enable = true;
    # yt-dlp pulls Deno (139 MiB) to run YouTube's JavaScript. Nothing here
    # plays URLs, so the support is off rather than shipped to every machine.
    package = pkgs.mpv.override {
      youtubeSupport = false;
      scripts = [ pkgs.mpvScripts.uosc ];
    };
    config = { };
  };

  xdg.configFile."mpv/mpv.conf" = {
    text = "";
    force = true;
  };
  xdg.configFile."mpv/scripts/favorite.lua" = {
    source = ./mpv/favorite.lua;
    force = true;
  };
}
