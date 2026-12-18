#!/bin/bash
# Volume in even steps, accelerating while a key is held.
#
# Base step is 2.5%. Hyprland calls the script again and again while the key is
# held, so we measure the pause between calls: if they come back to back, the
# step grows.
#
# The change is relative (2.5%+), so concurrent presses each apply their own
# step instead of reading, rounding and writing the same value.

SINK="@DEFAULT_AUDIO_SINK@"

exec 9>"${XDG_RUNTIME_DIR:-/tmp}/panacea-vol.lock"
flock 9

STATE="${XDG_RUNTIME_DIR:-/tmp}/panacea-vol.streak"
GAP_MS=280          # a longer pause counts as the hold being released

now_ms() { date +%s%3N; }

# --- work out the length of the current run of presses
streak=0
if [ -f "$STATE" ]; then
    read -r last prev_streak < "$STATE" 2>/dev/null
    if [ -n "$last" ] && [ $(( $(now_ms) - last )) -lt $GAP_MS ]; then
        streak=$(( prev_streak + 1 ))
    fi
fi
echo "$(now_ms) $streak" > "$STATE"

# --- the step grows as the key is held
if   [ "$streak" -lt 4 ];  then STEP=2.5
elif [ "$streak" -lt 10 ]; then STEP=5
else                            STEP=10
fi

case "$1" in
    up)
        wpctl set-volume "$SINK" "${STEP}%+"
        # raising the volume clears mute, otherwise it is unclear why it is quiet
        wpctl set-mute "$SINK" 0
        ;;
    down)
        wpctl set-volume "$SINK" "${STEP}%-"
        ;;
    mute)
        wpctl set-mute "$SINK" toggle
        ;;
    *)
        echo "usage: smart_volume.sh up|down|mute" >&2
        exit 1
        ;;
esac

# The pill shows the level itself: it watches Pipewire and draws the bar, and
# it does so in every mode. There is no separate power-saving indicator any
# more.
