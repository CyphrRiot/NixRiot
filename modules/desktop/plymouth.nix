{ config, lib, pkgs, ... }:
let
  cfg = config.nixriot;

  upstreamTheme = "${pkgs.plymouth}/share/plymouth/themes/script";

  # Standalone theme, like the early NixRiot and ArchRiot splash. It draws the
  # passphrase prompt itself instead of relying on Plymouth's stock script
  # dialog, which could stay invisible until Escape. The lock, entry and bullet
  # images are borrowed from Plymouth's script theme.
  themeScript = ''
    Window.SetBackgroundTopColor(0, 0, 0);
    Window.SetBackgroundBottomColor(0, 0, 0);

    nixriot.image = Image("nixriot-splash.png");
    nixriot.sprite = Sprite();
    nixriot.sprite.SetPosition(Window.GetX(), Window.GetY(), -1000);
    nixriot.sprite.SetOpacity(1);
    nixriot.fit_width = -1;
    nixriot.fit_height = -1;

    fun nixriot_fit_splash ()
      {
        local w = Window.GetWidth();
        local h = Window.GetHeight();
        if (w <= 0 || h <= 0)
          return;
        if (w == nixriot.fit_width && h == nixriot.fit_height)
          return;
        nixriot.sprite.SetImage(nixriot.image.Scale(w, h));
        nixriot.sprite.SetX(Window.GetX());
        nixriot.sprite.SetY(Window.GetY());
        nixriot.fit_width = w;
        nixriot.fit_height = h;
      }

    nixriot.lock_image = Image("lock.png");
    nixriot.entry_image = Image("entry.png");
    nixriot.bullet_image = Image("bullet.png");

    nixriot.entry_scale = 1.5;
    nixriot.entry_width = nixriot.entry_image.GetWidth() * nixriot.entry_scale;
    nixriot.entry_height = nixriot.entry_image.GetHeight();
    nixriot.lock_height = nixriot.entry_height * 0.8;
    nixriot.lock_width = nixriot.lock_image.GetWidth() * nixriot.lock_height / nixriot.lock_image.GetHeight();
    nixriot.scaled_entry = nixriot.entry_image.Scale(nixriot.entry_width, nixriot.entry_height);
    nixriot.scaled_lock = nixriot.lock_image.Scale(nixriot.lock_width, nixriot.lock_height);

    nixriot.entry = Sprite(nixriot.scaled_entry);
    nixriot.lock = Sprite(nixriot.scaled_lock);
    nixriot.entry.SetOpacity(0);
    nixriot.lock.SetOpacity(0);

    nixriot.bullet_sprites = [];
    nixriot.prompt_active = 0;
    nixriot.prompt_bullets = 0;

    fun nixriot_layout_prompt ()
      {
        local w = Window.GetWidth();
        local h = Window.GetHeight();
        if (w <= 0 || h <= 0)
          return;

        nixriot.entry_x = Window.GetX() + w / 2 - nixriot.entry_width / 2;
        nixriot.entry_y = Window.GetY() + h * 0.82;
        nixriot.lock_x = nixriot.entry_x - nixriot.lock_width - 15;
        nixriot.lock_y = nixriot.entry_y + nixriot.entry_height / 2 - nixriot.lock_height / 2;

        nixriot.entry.SetPosition(nixriot.entry_x, nixriot.entry_y, 10001);
        nixriot.lock.SetPosition(nixriot.lock_x, nixriot.lock_y, 10001);

        for (index = 0; nixriot.bullet_sprites[index]; index++)
          {
            if (index < nixriot.prompt_bullets)
              {
                nixriot.bullet_sprites[index].SetPosition(
                    nixriot.entry_x + 30 + index * 13,
                    nixriot.entry_y + nixriot.entry_height / 2 - 3.5,
                    10002);
                nixriot.bullet_sprites[index].SetOpacity(1);
              }
            else
              {
                nixriot.bullet_sprites[index].SetOpacity(0);
              }
          }
      }

    fun nixriot_show_prompt (bullets)
      {
        nixriot.prompt_active = 1;
        nixriot.prompt_bullets = bullets;
        for (index = 0; index < bullets; index++)
          {
            if (!nixriot.bullet_sprites[index])
              {
                nixriot.bullet_sprites[index] = Sprite(nixriot.bullet_image.Scale(7, 7));
                nixriot.bullet_sprites[index].SetPosition(0, 0, 10002);
              }
          }
        nixriot.entry.SetOpacity(1);
        nixriot.lock.SetOpacity(1);
        nixriot_layout_prompt();
      }

    fun nixriot_hide_prompt ()
      {
        nixriot.prompt_active = 0;
        nixriot.prompt_bullets = 0;
        nixriot.entry.SetOpacity(0);
        nixriot.lock.SetOpacity(0);
        for (index = 0; nixriot.bullet_sprites[index]; index++)
          nixriot.bullet_sprites[index].SetOpacity(0);
      }

    fun nixriot_normal_callback ()
      {
        nixriot_hide_prompt();
      }

    fun nixriot_password_callback (prompt, bullets)
      {
        nixriot_show_prompt(bullets);
      }

    fun nixriot_refresh_callback ()
      {
        nixriot_fit_splash();
        if (nixriot.prompt_active)
          nixriot_layout_prompt();
      }

    Plymouth.SetDisplayNormalFunction(nixriot_normal_callback);
    Plymouth.SetDisplayPasswordFunction(nixriot_password_callback);
    Plymouth.SetRefreshFunction(nixriot_refresh_callback);
  '';

  nixriotTheme = pkgs.runCommand "plymouth-theme-nixriot" { } ''
    dir="$out/share/plymouth/themes/nixriot"
    mkdir -p "$dir"
    cp ${upstreamTheme}/*.png "$dir/"
    cp ${./plymouth/nixriot-splash.png} "$dir/nixriot-splash.png"

    cat > "$dir/nixriot.script" <<'NIXRIOT_SCRIPT'
    ${themeScript}
    NIXRIOT_SCRIPT

    cat > "$dir/nixriot.plymouth" <<EOF
    [Plymouth Theme]
    Name=NixRiot
    Description=NixRiot boot splash
    ModuleName=script

    [script]
    ImageDir=$dir
    ScriptFile=$dir/nixriot.script
    ConsoleLogBackgroundColor=0x00000000
    EOF
  '';

  escapeLuksName = name: lib.replaceStrings [ "/" ] [ "-" ] name;
in
{
  config = lib.mkIf (cfg.enable && cfg.desktop.enable && cfg.plymouth) {
    boot.plymouth = {
      enable = true;
      theme = "nixriot";
      themePackages = [ nixriotTheme ];
      logo = cfg.plymouthLogo;
    };

    boot.initrd.systemd = {
      paths.systemd-ask-password-plymouth = {
        wantedBy = [ "sysinit.target" "cryptsetup-pre.target" ];
        before = [ "cryptsetup-pre.target" ];
      };
      services = lib.mapAttrs' (
        name: _:
        lib.nameValuePair "systemd-cryptsetup@${escapeLuksName name}" {
          overrideStrategy = "asDropin";
          wants = [
            "plymouth-start.service"
            "systemd-ask-password-plymouth.path"
            "systemd-ask-password-plymouth.service"
          ];
          after = [
            "plymouth-start.service"
            "systemd-ask-password-plymouth.path"
            "systemd-ask-password-plymouth.service"
          ];
        }
      ) config.boot.initrd.luks.devices // {
        plymouth-start = {
          wantedBy = [ "sysinit.target" "cryptsetup-pre.target" ];
          before = [
            "cryptsetup-pre.target"
            "cryptsetup.target"
            "systemd-ask-password-plymouth.path"
            "systemd-ask-password-plymouth.service"
          ];
        };
        systemd-ask-password-plymouth = {
          wantedBy = [ "sysinit.target" "cryptsetup-pre.target" ];
          before = [ "cryptsetup-pre.target" ];
        };
      };
    };

    boot.kernelParams = [ "quiet" ];
    boot.consoleLogLevel = lib.mkForce 3;
  };
}
