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
      "text/markdown" = "org.gnome.gitlab.somas.Apostrophe.desktop";
      "text/x-markdown" = "org.gnome.gitlab.somas.Apostrophe.desktop";
      "text/plain" = "text-editor.desktop";
      "inode/directory" = "panacea-files.desktop";

      "image/png" = "panacea-media.desktop";
      "image/jpeg" = "panacea-media.desktop";
      "image/gif" = "panacea-media.desktop";
      "image/webp" = "panacea-media.desktop";
      "image/bmp" = "panacea-media.desktop";
      "image/tiff" = "panacea-media.desktop";
      "image/svg+xml" = "panacea-media.desktop";

      "video/mp4" = "io.github.celluloid_player.Celluloid.desktop";
      "video/webm" = "io.github.celluloid_player.Celluloid.desktop";
      "video/x-matroska" = "io.github.celluloid_player.Celluloid.desktop";
      "video/quicktime" = "io.github.celluloid_player.Celluloid.desktop";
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

  };

  # Home-manager writes xdg.dataFile entries but never removes the ones it stops
  # managing, so the old Media Player entry outlives the switch that replaced it
  # with Celluloid, and the launcher keeps offering mpv.
  home.activation.removeStaleMpvEntry =
    lib.hm.dag.entryAfter [ "writeBoundary" ] ''
      run rm -f "$HOME/.local/share/applications/mpv.desktop"
    '';

  programs.mpv = {
    enable = true;
    scripts = [ pkgs.mpvScripts.mpris ];
  };
}
