local base = {
    gaps_in = 0,
    gaps_out = 0,
    border_size = 1,
    rounding = 8,
    rounding_power = 4.0,
    active_opacity = 0.95,
    inactive_opacity = 0.90,
    shadow_enabled = false,
    shadow_range = 4,
    shadow_render_power = 3,
    blur_enabled = true,
    blur_size = 6,
    blur_passes = 2,
    blur_vibrancy = 0.17,
    layout = "dwindle",
    focus_on_activate = false,
    resize_on_border = true,
    allow_tearing = false,
    cursor_inactive_timeout = 5,
    border_style = "gradient",
    border_angle = 45,
    inactive_border_opacity = 67,
    shadow_darkness = 93,
}

local ok, over = pcall(require, "lua.look_data")
if ok and type(over) == "table" then
    for k, v in pairs(over) do base[k] = v end
end

local styles = {
    -- OpenRiot's cyan to blue to purple window border.
    gradient = { colors = { "rgba(50c9c3ee)", "rgba(7aa2f7ee)", "rgba(997de1ee)" }, angle = base.border_angle },
    teal     = "rgba(50c9c3ee)",
    grey     = "rgba(8a8a8aee)",
}

local function alpha(percent)
    return string.format("%02x", math.floor(percent * 2.55 + 0.5))
end

base.active_border = styles[base.border_style] or styles.gradient
base.inactive_border = "rgba(2a2a2a" .. alpha(base.inactive_border_opacity) .. ")"
base.shadow_color = "rgba(000000" .. alpha(base.shadow_darkness) .. ")"

return base
