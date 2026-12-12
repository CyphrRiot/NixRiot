#!/usr/bin/env bash
set -u

# A machine with no battery at all is mains powered: a desktop or a mini. It
# has no lid and no reason to sleep on idle, and the AC check below would
# misread "no AC adapter file" as "on battery", so it never suspends.
has_bat=0
for d in /sys/class/power_supply/*; do
  [ "$(cat "$d/type" 2>/dev/null)" = "Battery" ] && { has_bat=1; break; }
done
[ "$has_bat" = 1 ] || exit 0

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
