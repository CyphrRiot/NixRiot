#!/usr/bin/env bash
# Render hypr/hypridle.conf from the Panacea settings.
#
# Three settings drive it. lockMinutes (5 to 60) is the lock timeout.
# blankScreen says whether the display turns off on idle. featLock says
# whether the screen locks at all: a machine that never locks (a server kept
# on, say) turns it off and gets no idle lock. The suspend sits five minutes
# behind the lock, so the lock screen keeps its clock for a moment before the
# machine sleeps, and the blank sits five minutes ahead of the lock. hypridle
# owns all of them.
set -eu

cfg="${XDG_CONFIG_HOME:-$HOME/.config}/panacea/settings.json"
out="${XDG_CONFIG_HOME:-$HOME/.config}/hypr/hypridle.conf"

minutes=15
blank=true
dolock=true
if [ -r "$cfg" ] && command -v jq >/dev/null 2>&1; then
  v="$(jq -r '.lockMinutes // empty' "$cfg" 2>/dev/null || true)"
  case "$v" in
    '' | *[!0-9]*) ;;
    *) minutes="$v" ;;
  esac
  b="$(jq -r '.blankScreen' "$cfg" 2>/dev/null || true)"
  if [ "$b" = "false" ]; then blank=false; fi
  l="$(jq -r '.featLock' "$cfg" 2>/dev/null || true)"
  if [ "$l" = "false" ]; then dolock=false; fi
fi
[ "$minutes" -ge 5 ] 2>/dev/null || minutes=5
[ "$minutes" -le 60 ] 2>/dev/null || minutes=60

lock=$((minutes * 60))
blank_at=$(((minutes - 5) * 60))
[ "$blank_at" -ge 60 ] 2>/dev/null || blank_at=60
sleep_at=$(((minutes + 5) * 60))

mkdir -p "$(dirname "$out")"
cat >"$out" <<EOF
general {
    lock_cmd = \$HOME/.config/panacea/scripts/lock.sh
    before_sleep_cmd = \$HOME/.config/panacea/scripts/lock.sh
    after_sleep_cmd = \$HOME/.config/panacea/scripts/nightlight.sh reapply
    ignore_dbus_inhibit = false
}
EOF

if [ "$dolock" = true ]; then
  cat >>"$out" <<EOF

listener {
    timeout = $lock
    on-timeout = \$HOME/.config/panacea/scripts/lock.sh
}
EOF
fi

# The blank, only when asked for. The dispatch is the Lua form: the legacy
# "dpms off" is rejected by this compositor and silently does nothing.
if [ "$blank" = true ]; then
  cat >>"$out" <<EOF

listener {
    timeout = $blank_at
    on-timeout = hyprctl dispatch 'hl.dsp.dpms(off)'
    on-resume = hyprctl dispatch 'hl.dsp.dpms(on)'
}
EOF
fi

cat >>"$out" <<EOF

listener {
    timeout = $sleep_at
    on-timeout = \$HOME/.config/panacea/scripts/suspend_if_away.sh
}
EOF
