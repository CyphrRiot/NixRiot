#!/usr/bin/env bash
# Render hypr/hypridle.conf from the Panacea settings.
#
# The lock timeout is the setting (lockMinutes, 5 to 60). The screen blank
# stays fixed at ten minutes and is not tied to the lock; the suspend sits
# five minutes behind the lock, so the lock screen keeps its clock for a
# moment before the machine sleeps. hypridle owns all three.
set -eu

cfg="${XDG_CONFIG_HOME:-$HOME/.config}/panacea/settings.json"
out="${XDG_CONFIG_HOME:-$HOME/.config}/hypr/hypridle.conf"

minutes=15
if [ -r "$cfg" ] && command -v jq >/dev/null 2>&1; then
  v="$(jq -r '.lockMinutes // empty' "$cfg" 2>/dev/null || true)"
  case "$v" in
    '' | *[!0-9]*) ;;
    *) minutes="$v" ;;
  esac
fi
[ "$minutes" -ge 5 ] 2>/dev/null || minutes=5
[ "$minutes" -le 60 ] 2>/dev/null || minutes=60

lock=$((minutes * 60))
sleep_at=$(((minutes + 5) * 60))

mkdir -p "$(dirname "$out")"
cat >"$out" <<EOF
general {
    lock_cmd = \$HOME/.config/panacea/scripts/lock.sh
    before_sleep_cmd = \$HOME/.config/panacea/scripts/lock.sh
    after_sleep_cmd = \$HOME/.config/panacea/scripts/nightlight.sh reapply
    ignore_dbus_inhibit = false
}

listener {
    timeout = $lock
    on-timeout = \$HOME/.config/panacea/scripts/lock.sh
}

listener {
    timeout = 600
    on-timeout = hyprctl dispatch dpms off
    on-resume = hyprctl dispatch dpms on
}

listener {
    timeout = $sleep_at
    on-timeout = \$HOME/.config/panacea/scripts/suspend_if_away.sh
}
EOF
