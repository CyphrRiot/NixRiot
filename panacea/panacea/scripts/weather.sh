#!/bin/bash
#
#   weather.sh KEY CITY UNITS LANG
#
#   UNITS  metric | imperial
#
#

KEY="$1"
CITY="$2"
UNITS="${3:-metric}"
LANG_="${4:-en}"

fail() { printf 'err=%s\n' "$1"; exit 0; }

[ -n "$CITY" ] || fail "no-city"

command -v curl >/dev/null 2>&1 || fail "no-curl"
command -v jq   >/dev/null 2>&1 || fail "no-jq"

city_name="${CITY%%,*}"
geo=$(curl -sS --connect-timeout 5 --max-time 10 --get \
    --data-urlencode "name=$city_name" \
    --data-urlencode "count=1" \
    --data-urlencode "language=$LANG_" \
    --data-urlencode "format=json" \
    "https://geocoding-api.open-meteo.com/v1/search" 2>/dev/null)

lat=$(printf '%s' "$geo" | jq -r '.results[0].latitude // empty' 2>/dev/null)
lon=$(printf '%s' "$geo" | jq -r '.results[0].longitude // empty' 2>/dev/null)
res_name=$(printf '%s' "$geo" | jq -r '.results[0].name // empty' 2>/dev/null)

[ -n "$lat" ] && [ -n "$lon" ] || fail "no-such-city"
[ -n "$res_name" ] || res_name="$city_name"

temp_unit=""
[ "$UNITS" = "imperial" ] && { temp_unit="&temperature_unit=fahrenheit&wind_speed_unit=mph"; }

m_body=$(curl -sS --connect-timeout 5 --max-time 12 \
    "https://api.open-meteo.com/v1/forecast?latitude=$lat&longitude=$lon&current=temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,surface_pressure,wind_speed_10m,cloud_cover&models=ecmwf_ifs025$temp_unit" 2>/dev/null)

[ -n "$m_body" ] || fail "network"

wcode=$(printf '%s' "$m_body" | jq -r '.current.weather_code // 0' 2>/dev/null)

case "$wcode" in
    0) cond="Clear";  icon="01d"; desc="clear sky" ;;
    1) cond="Clouds"; icon="02d"; desc="mainly clear" ;;
    2) cond="Clouds"; icon="03d"; desc="partly cloudy" ;;
    3) cond="Clouds"; icon="04d"; desc="overcast" ;;
    45|48) cond="Fog"; icon="50d"; desc="fog" ;;
    51|53|55) cond="Drizzle"; icon="09d"; desc="drizzle" ;;
    61|63|65) cond="Rain"; icon="10d"; desc="rain" ;;
    71|73|75|77) cond="Snow"; icon="13d"; desc="snow" ;;
    80|81|82) cond="Rain"; icon="09d"; desc="rain showers" ;;
    85|86) cond="Snow"; icon="13d"; desc="snow showers" ;;
    95|96|99) cond="Thunderstorm"; icon="11d"; desc="thunderstorm" ;;
    *) cond="Clouds"; icon="03d"; desc="cloudy" ;;
esac

printf '%s' "$m_body" | jq -r --arg cond "$cond" --arg desc "$desc" --arg icon "$icon" --arg city "$res_name" '
    "temp="     + ((.current.temperature_2m        // 0) | round | tostring),
    "feels="    + ((.current.apparent_temperature  // 0) | round | tostring),
    "humidity=" + ((.current.relative_humidity_2m  // 0) | round | tostring),
    "pressure=" + ((.current.surface_pressure      // 0) | round | tostring),
    "wind="     + ((.current.wind_speed_10m        // 0) * 10 | round / 10 | tostring),
    "clouds="   + ((.current.cloud_cover           // 0) | round | tostring),
    "cond="     + $cond,
    "desc="     + $desc,
    "icon="     + $icon,
    "city="     + $city
' 2>/dev/null || fail "bad-answer"
