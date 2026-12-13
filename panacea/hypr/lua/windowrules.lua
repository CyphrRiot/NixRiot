hl.window_rule({
    name  = "suppress-maximize-events",
    match = { class = ".*" },
    suppress_event = "maximize",
})

hl.window_rule({
    name  = "fix-xwayland-drags",
    match = {
        class      = "^$",
        title      = "^$",
        xwayland   = true,
        float      = true,
        fullscreen = false,
        pin        = false,
    },
    no_focus = true,
})

hl.window_rule({
    name  = "move-hyprland-run",
    match = { class = "hyprland-run" },
    move  = "20 monitor_h-120",
    float = true,
})

hl.window_rule({
    name  = "no-gaps-f1",
    match = { float = false, workspace = "f[1]" },
    border_size = 0,
    rounding    = 0,
})

hl.window_rule({
    name  = "blueberry",
    match = { class = "blueberry.py" },
    float = true,
    size  = "400 500",
    move  = "(monitor_w-410) 35",
})

hl.window_rule({
    name  = "calculator",
    match = { class = "org.gnome.Calculator" },
    float = true,
    size  = "380 520",
    center = true,
})

-- GTK4 on the Intel GPU leaves blinking damage behind while scrolling with the
-- compositor blur enabled; the window paints correctly on its own.
hl.window_rule({
    name  = "text-editor-no-blur",
    match = { class = "org.gnome.TextEditor" },
    no_blur = true,
    opacity = "1.0 1.0",
})

hl.window_rule({
    name  = "file-dialogs",
    match = { title = "^(Apri file|Open File|Salva come|Save As|Sfoglia|Library)$" },
    float = true,
    size  = "800 500",
    center = true,
})

hl.window_rule({
    name  = "g4music",
    match = { class = "^com\\.github\\.neithern\\.g4music$" },
    float = true,
    size  = "monitor_w*0.70 monitor_h*0.80",
    center = true,
})

hl.window_rule({
    name = "portal-gtk",
    match = { class = "xdg-desktop-portal-gtk" },
    float = true,
    size = "900 600",
    center = true,
})

hl.window_rule({
    name = "text-editor-opaque",
    match = { class = "^(org\\.gnome\\.TextEditor|gnome-text-editor)$" },
    opacity = 1.0,
})

hl.window_rule({
    name  = "floating-terminal",
    match = { class = "nixriot-float-term" },
    float = true,
    size  = "monitor_w*0.50 monitor_h*0.75",
    center = true,
})

hl.window_rule({
    name  = "spotify",
    match = { class = "^(Spotify|spotify)$" },
    float = true,
    size  = "800 600",
    center = true,
    workspace = "special:magic silent",
})

-- The terminal now tiles like an ordinary window: the first fills the screen,
-- the second sits beside it (dwindle layout). The old rule forced it to float
-- at 850x650 in the centre.

-- "Terminal Cascade" was removed: it floated already-open terminals on every
-- new window and broke normal tiling.

-- Terminal transparency. The value is written by the shell (the Appearance
-- slider) into lua/term_data.lua; the file may be absent, in which case the
-- rule simply does not exist and the terminal stays opaque.
--
-- Via a compositor rule rather than alpha in foot.ini: foot itself only reads
-- its config at startup, so the slider would change nothing in windows that are
-- already open. A rule applies immediately, to all of them at once.
local ok_term, term = pcall(require, "lua.term_data")
if ok_term and term and term.opacity and term.opacity < 1 then
    hl.window_rule({
        name    = "panacea-term-opacity",
        match   = { class = "^(footclient|foot|nixriot-float-term)$" },
        opacity = term.opacity,
    })
end

hl.window_rule({
    name    = "panacea-term-focus",
    match   = { class = "^(footclient|foot|nixriot-float-term)$" },
    focus_on_activate = true,
})
