#!/usr/bin/env bash
#
#
#
set -u

CFG="$HOME/.config/panacea/settings.json"
OUT="$HOME/.config/hypr/lua/lid_data.lua"

[ -f "$CFG" ] || exit 1
command -v jq >/dev/null 2>&1 || exit 1

mkdir -p "$(dirname "$OUT")"
tmp="$OUT.new"

suspend=$(jq -r 'if has("lidSuspend") then .lidSuspend else true end' "$CFG" 2>/dev/null)
[ "$suspend" = "true" ] || suspend="false"

printf 'return { suspend = %s }\n' "$suspend" > "$tmp"
mv -f "$tmp" "$OUT"
