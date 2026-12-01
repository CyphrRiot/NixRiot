#!/usr/bin/env bash
set -u

ac=0
for f in /sys/class/power_supply/{AC,ACPI,ADP}*/online; do
  [ -r "$f" ] || continue
  [ "$(cat "$f")" = 1 ] && { ac=1; break; }
done

[ "$ac" = 1 ] || exec systemctl suspend

if command -v hyprctl >/dev/null 2>&1 && command -v jq >/dev/null 2>&1; then
  hyprctl monitors -j 2>/dev/null |
    jq -e 'any(.[]; .disabled == false and (.name | test("^(eDP|LVDS|DSI)") | not))' \
    >/dev/null 2>&1 && exit 0
fi

exec systemctl suspend
