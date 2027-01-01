{ pkgs, lib, panaceaSrc, ... }:
{
  home.packages = with pkgs; [
    fish
    ripgrep
    fd
    btop
    fastfetch
    lsd
    bat
  ];

  home.sessionVariables = {
    EDITOR = "hx";
    VISUAL = "hx";
    PAGER = "less";
  };

  xdg.configFile."fish/config.fish".source = pkgs.writeText "nixriot-fish-config.fish" ''
    # =============================================================================
    # NixRiot Fish Shell Configuration
    # Adapted from OpenRiot for NixOS
    # =============================================================================

    # Disable core dumps
    ulimit -c 0

    # =============================================================================
    # History Configuration (many concurrent terminals)
    # =============================================================================
    # Prevent corruption with many concurrent terminals
    set -U fish_history_limit 10000
    set -U fish_history_size 10000

    # Strip null bytes that corrupt the history parser (crashes, bad pipes)
    set -l __fish_hist_file $HOME/.local/share/fish/fish_history
    if test -s $__fish_hist_file
        tr -d '\000' <$__fish_hist_file >$__fish_hist_file.tmp
        mv $__fish_hist_file.tmp $__fish_hist_file
    end

    # Set UTF-8 locale
    set -gx LANG en_US.UTF-8
    set -gx LC_ALL en_US.UTF-8

    # XDG directories -- ensure history persists
    set -gx XDG_DATA_HOME $HOME/.local/share
    if not test -d $XDG_DATA_HOME/fish
        mkdir -p $XDG_DATA_HOME/fish
    end

    if not set -q XDG_RUNTIME_DIR
        set -gx XDG_RUNTIME_DIR /run/user/(id -u)
    end

    # No greeting -- use fastfetch instead
    set -g fish_greeting ""

    # Show motd then fastfetch (interactive shells only; sshd already prints motd)
    if status is-interactive
        if test -z "$SSH_CONNECTION"
            if test -f /etc/motd
                cat /etc/motd
            end
        end
        fastfetch
    end

    # =============================================================================
    # Path Configuration
    # =============================================================================

    fish_add_path --prepend $HOME/.local/bin

    # Go workspace
    set -gx GOPATH "$HOME/.go"
    set -gx GOMODCACHE "$HOME/.go/pkg/mod"
    fish_add_path $GOPATH/bin

    # =============================================================================
    # Git Prompt Configuration
    # =============================================================================

    set -g __fish_git_prompt_showdirtystate yes
    set -g __fish_git_prompt_showstashstate yes
    set -g __fish_git_prompt_showuntrackedfiles yes
    set -g __fish_git_prompt_showupstream yes
    set -g __fish_git_prompt_color_branch 8BB85A
    set -g __fish_git_prompt_color_upstream_ahead 9ECE6A
    set -g __fish_git_prompt_color_upstream_behind red
    set -g __fish_git_prompt_color_dirtystate 565f89
    set -g __fish_git_prompt_char_dirtystate "●"
    set -g __fish_git_prompt_char_stagedstate "→"
    set -g __fish_git_prompt_char_untrackedfiles "☡"
    set -g __fish_git_prompt_char_stashstate "↩"
    set -g __fish_git_prompt_char_upstream_ahead "+"
    set -g __fish_git_prompt_char_upstream_behind -
    set -g __fish_git_prompt_char_upstream_equal ""

    # =============================================================================
    # Enhanced Prompt Function
    # =============================================================================

    set -q nixriot_icon_color; or set -g nixriot_icon_color 50c9c3
    set -q nixriot_host_color; or set -g nixriot_host_color 96deda
    set -q nixriot_path_color; or set -g nixriot_path_color 7dcfff
    set -q nixriot_prompt_color; or set -g nixriot_prompt_color 50c9c3

    function fish_prompt
        set -l last_status $status
        set -l host (hostname -s 2>/dev/null; or echo unknown)

        set -l icon $nixriot_icon_color
        set -l host_color $nixriot_host_color
        set -l path_color $nixriot_path_color
        set -l prompt_color $nixriot_prompt_color

        if test -n "$TMUX"
          set_color $nixriot_host_color
          printf "tmux:%s " (tmux display-message -p '#S' 2>/dev/null)
          set_color normal
        end

        set_color $icon
        printf '\uf313  '
        set_color $host_color
        printf "%s " $host
        set_color $path_color
        printf "%s" (string replace $HOME "~" (pwd))
        if command git rev-parse --git-dir >/dev/null 2>&1
            printf "%s" (__fish_git_prompt)
        end
        if test $last_status -ne 0
            set_color red
            printf " [%d]" $last_status
            set_color normal
        end
        set_color $prompt_color
        printf " ❯ "
        set_color normal
    end

    function fish_right_prompt
        # Disabled -- uncomment to enable
        # printf "%s" (date "+%H:%M:%S")
    end

    # Control terminal title
    function fish_title
        printf '%s' (string replace $HOME "~" (pwd))
    end

    # =============================================================================
    # Aliases & Functions
    # =============================================================================

    # Vim/Vi aliases to helix (only if vim is not installed)
    if not type -q vim
        alias vim='hx'
        alias vi='hx'
    end

    alias helix='hx'

    # Directory listing with lsd (better ls)
    alias ls='lsd'
    alias ll='lsd -l'
    alias la='lsd -la'

    # Music
    alias music='mpv-music'

    # Rebuild after editing /etc/nixriot/hosts/installed/local.nix
    alias rebuild='sudo nixos-rebuild switch --flake /etc/nixriot#installed'

    # Disk usage -- top 10 largest items by size
    function dum
        du -sm * | sort -nr | head -10
    end

    function play-music --description 'Play an audio folder, in order or shuffled'
        set -l shuffle 0
        set -l art 0
        set -l favorites 0
        set -l coding 0
        set -l dirs
        for a in $argv
            switch $a
                case --shuffle -s
                    set shuffle 1
                case --favorites
                    set favorites 1
                case --coding
                    set coding 1
                case --art
                    set art 1
                case --no-art
                    set art 0
                case -h --help
                    echo 'usage: play-music [--shuffle] [--art] [--favorites|--coding] <folder>'
                    return 0
                case '*'
                    set -a dirs $a
            end
        end
        set -l list_mode 0
        set -l listfile ""
        if test $favorites -eq 1 -o $coding -eq 1
            set list_mode 1
            set listfile "$HOME/.local/share/mpv/favorites.tsv"
            test $coding -eq 1; and set listfile "$HOME/.local/share/mpv/coding.tsv"
            if not test -s "$listfile"
                echo "no tracks in $listfile" >&2
                return 1
            end
        else if test (count $dirs) -eq 0
            echo 'usage: play-music [--shuffle] [--art] [--favorites|--coding] <folder>' >&2
            return 1
        end
        set -l opts --volume=100 --replaygain=track --term-osd=no
        set -a opts --term-playing-msg="\$"'{media-title}'
        set -a opts --script=${pkgs.mpvScripts.mpris}/share/mpv/scripts/mpris.so
        if test $art -eq 1
            set -a opts --vo=tct
            set -a opts --video-scale-x=0.35 --video-scale-y=0.35
        else
            set -a opts --no-video
        end
        test -f "$HOME/.config/panacea/mpv-music.conf"; and set -a opts --input-conf="$HOME/.config/panacea/mpv-music.conf"
        if test $list_mode -eq 1
            set -l queue "$HOME/.cache/play-music-queue.m3u"
            mkdir -p (dirname "$queue")
            awk -F '\t' '{print $NF}' "$listfile" | while read p
                if test -f "$p"
                    echo "$p"
                end
            end > "$queue"
            if not test -s "$queue"
                echo "no playable tracks in $listfile" >&2
                return 1
            end
            set -a opts --playlist="$queue"
            if test $shuffle -eq 1
                set -a opts --shuffle
            end
        else if test $shuffle -eq 1
            set -a opts --directory-mode=recursive --shuffle
        else
            # mpv expands a folder in readdir order and has no sort option, so
            # order albums by their track tags before handing it a playlist.
            set -l raw (mktemp)
            for d in $dirs
                for album in (for f in $d/**/*.mp3 $d/**/*.flac
                                  test -f $f; and dirname $f
                              end | sort -u)
                    set -l files $album/*.mp3 $album/*.flac
                    set -l y (ffprobe -v error -show_entries format_tags=date \
                                -of default=nw=1:nk=1 "$files[1]" 2>/dev/null | string sub -l4)
                    string match -qr '^\d{4}$' -- "$y"; or set y 0000
                    for f in $files
                        test -f $f; or continue
                        set -l n (ffprobe -v error -show_entries format_tags=track \
                                    -of default=nw=1:nk=1 "$f" 2>/dev/null | string split / | head -n1)
                        string match -qr '^\d+$' -- "$n"; or set n 0
                        set n (string replace -r '^0+(?=\d)' "" -- "$n")
                        printf '%s|%s|%04d|%s\n' "$y" "$album" "$n" "$f" >> $raw
                    end
                end
            end
            set -l m3u (mktemp)
            echo '#EXTM3U' > $m3u
            for line in (sort $raw)
                echo (string split -f4 '|' -- "$line") >> $m3u
            end
            rm -f $raw
            set dirs
            set -a opts --playlist="$m3u"
        end
        mpv $opts $dirs
    end

    # =============================================================================
    # Abbreviations & Bindings
    # =============================================================================

    abbr -a -g !! --position anywhere 'commandline -t -- (history | head -n 1)'

    # Ctrl+O for !!
    bind \co 'commandline -i (history | head -1)'
  '';

  # Older local overrides of play-music shadowed the managed definition.
  home.activation.playMusicCleanup = lib.hm.dag.entryAfter [ "writeBoundary" ] ''
    run rm -f "$HOME/.config/fish/functions/play-music.fish"
  '';

  # Panacea's theme colors and key bindings must stay writable files, because
  # palette.sh rewrites conf.d/theme_colors.fish when the theme changes.
  home.activation.panaceaFishTheme = lib.hm.dag.entryAfter [ "writeBoundary" ] ''
    run mkdir -p "$HOME/.config/fish/conf.d"
    for f in ${panaceaSrc}/fish/conf.d/*.fish; do
      [ -e "$f" ] || continue
      dest="$HOME/.config/fish/conf.d/$(basename "$f")"
      [ -e "$dest" ] && continue
      run cp "$f" "$dest"
    done
    run chmod -R u+w "$HOME/.config/fish/conf.d" 2>/dev/null || true
  '';
}
