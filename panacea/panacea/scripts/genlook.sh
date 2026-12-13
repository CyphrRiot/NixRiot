#!/usr/bin/env bash
#
#
#
set -u

CFG="$HOME/.config/panacea/settings.json"
OUT="$HOME/.config/hypr/lua/look_data.lua"

[ -f "$CFG" ] || exit 1
command -v jq >/dev/null 2>&1 || exit 1

mkdir -p "$(dirname "$OUT")"
tmp="$OUT.new"

jq -r '
  def emit($name; $key; $default):
    (if (has($key) and .[$key] != $default) then
       "    " + $name + " = " +
       (if (.[$key] | type) == "string" then "\"" + .[$key] + "\""
        else (.[$key] | tostring) end) + ",\n"
     else "" end);
  "return {\n"
  + emit("gaps_in"; "winGapsIn"; 0)
  + emit("gaps_out"; "winGapsOut"; 0)
  + emit("border_size"; "winBorderSize"; 1)
  + emit("rounding"; "winRounding"; 8)
  + emit("rounding_power"; "winRoundingPower"; 4)
  + emit("active_opacity"; "winActiveOpacity"; 0.95)
  + emit("inactive_opacity"; "winInactiveOpacity"; 0.9)
  + emit("blur_enabled"; "winBlur"; true)
  + emit("blur_size"; "winBlurSize"; 6)
  + emit("blur_passes"; "winBlurPasses"; 2)
  + emit("blur_vibrancy"; "winBlurVibrancy"; 0.17)
  + emit("shadow_enabled"; "winShadow"; false)
  + emit("shadow_range"; "winShadowRange"; 4)
  + emit("shadow_render_power"; "winShadowPower"; 3)
  + emit("shadow_darkness"; "winShadowDarkness"; 93)
  + emit("border_style"; "winBorderStyle"; "gradient")
  + emit("border_angle"; "winBorderAngle"; 45)
  + emit("inactive_border_opacity"; "winInactiveBorderOpacity"; 67)
  + emit("layout"; "winLayout"; "dwindle")
  + emit("focus_on_activate"; "winFocusOnActivate"; true)
  + emit("resize_on_border"; "winResizeOnBorder"; true)
  + emit("allow_tearing"; "winTearing"; false)
  + emit("cursor_inactive_timeout"; "winCursorIdle"; 5)
  + "}\n"
' "$CFG" > "$tmp"

if rg -q "^    " "$tmp"; then
    mv -f "$tmp" "$OUT"
else
    rm -f "$tmp" "$OUT"
fi
