pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Hyprland

//
// Hyprland compositor adapter. NixRiot ships Hyprland only.
Singleton {
    id: comp

    readonly property bool isHyprland:
        String(Quickshell.env("HYPRLAND_INSTANCE_SIGNATURE") || "").length > 0 ||
        /hyprland/i.test(String(Quickshell.env("XDG_CURRENT_DESKTOP") || ""))

    readonly property bool usingLua: comp.isHyprland && Hyprland.usingLua

    readonly property bool hasBlur: comp.isHyprland
    readonly property bool hasVibrance: comp.isHyprland

    // [{ id, idx, name, output, focused }]
    readonly property var workspaces: comp._hyprWorkspaces

    readonly property int focusedWorkspace:
        Hyprland.focusedWorkspace ? Hyprland.focusedWorkspace.id : 1

    readonly property var focusedMonitor: comp._hyprMonitor
    readonly property var toplevels: comp._hyprToplevels
    readonly property bool isFullscreen: comp._hyprFullscreen
    readonly property string activeClass: comp._hyprActiveClass

    property string keyboardLayoutName: "English (US)"
    readonly property string keyboardLayout: comp.layoutLabel(comp.keyboardLayoutName)
    property string keyboardLayoutMap: ""
    function layoutLabel(name) {
        var full = String(name || "").trim();
        if (!full) return "";
        try {
            var map = JSON.parse(comp.keyboardLayoutMap || "{}");
            for (var key in map)
                if (key.toLowerCase() === full.toLowerCase() && String(map[key]).length)
                    return String(map[key]).toUpperCase().slice(0, 3);
        } catch (e) {}
        var shortCode = full.match(/\(([a-z]{2,3})\)/i);
        if (shortCode) return shortCode[1].toUpperCase();
        var codes = { english: "US", russian: "RU", turkish: "TR", german: "DE",
                      french: "FR", spanish: "ES", ukrainian: "UA" };
        for (var language in codes)
            if (full.toLowerCase().indexOf(language) >= 0) return codes[language];
        return full.slice(0, 2).toUpperCase();
    }

    // ==================================================================

    function focusWorkspace(id) {
        if (comp.usingLua) Hyprland.dispatch("hl.dsp.focus({ workspace = " + id + " })");
        else               Hyprland.dispatch("workspace " + id);
    }

    Process { id: pCompFallback }

    function exec(cmd) {
        var s = String(cmd);
        if (comp.usingLua) {
            var safe = s.replace(/\\/g, "\\\\").replace(/'/g, "\\'");
            Hyprland.dispatch("hl.dsp.exec_cmd('" + safe + "')");
        } else if (comp.isHyprland) {
            Hyprland.dispatch("exec " + s);
        } else {
            pCompFallback.command = ["sh", "-c", s + " &"];
            pCompFallback.running = false;
            pCompFallback.running = true;
        }
    }

    function closeActive() {
        pHyprClose.running = false;
        pHyprClose.running = true;
    }

    function switchLayout() {
        pSwitchLayout.running = false;
        pSwitchLayout.running = true;
    }

    function exit() {
        pHyprExit.running = false;
        pHyprExit.running = true;
    }

    function refresh() {
        Hyprland.refreshWorkspaces();
        Hyprland.refreshToplevels();
    }

    // ==================================================================

    property int _hyprRevision: 0
    property bool _hyprFullscreen: false
    property string _hyprActiveClass: ""

    readonly property var _hyprWorkspaces: {
        comp._hyprRevision;
        var out = [];
        if (!comp.isHyprland) return out;
        var all = Hyprland.workspaces ? Hyprland.workspaces.values : [];
        for (var i = 0; i < all.length; i++) {
            var w = all[i];
            if (!w) continue;
            out.push({
                id: w.id, idx: w.id,
                name: String(w.name || w.id || ""),
                output: w.monitor ? String(w.monitor.name || "") : "",
                focused: Hyprland.focusedWorkspace && Hyprland.focusedWorkspace.id === w.id
            });
        }
        return out;
    }

    readonly property var _hyprMonitor: {
        comp._hyprRevision;
        if (!comp.isHyprland) return null;
        var m = Hyprland.focusedMonitor;
        if (!m) return null;
        return {
            name: String(m.name || ""),
            x: m.x, y: m.y, width: m.width, height: m.height,
            screen: m.screen || null
        };
    }

    readonly property var _hyprToplevels: {
        comp._hyprRevision;
        var out = [];
        if (!comp.isHyprland) return out;
        var all = Hyprland.toplevels ? Hyprland.toplevels.values : [];
        for (var i = 0; i < all.length; i++) {
            var t = all[i];
            if (!t) continue;
            var o = t.lastIpcObject;
            if (!o || !o.at || !o.size) continue;
            if (o.hidden || o.workspace === undefined) continue;
            out.push({
                wayland: t.wayland,
                geo: {
                    x: o.at[0], y: o.at[1], w: o.size[0], h: o.size[1],
                    ws: o.workspace.id,
                    cls: String(o.initialClass || o.class || "")
                }
            });
        }
        return out;
    }

    Process {
        id: pHyprClose
        command: ["sh", "-c",
            "out=$(hyprctl dispatch 'hl.dsp.window.close()' 2>&1); " +
            "case \"$out\" in ok*) ;; *) hyprctl dispatch killactive ;; esac"]
    }

    Process {
        id: pSwitchLayout
        command: ["hyprctl", "switchxkblayout", "next"]
    }

    Process {
        id: pHyprExit
        command: ["sh", "-c",
            "out=$(hyprctl dispatch 'hl.dsp.exit()' 2>&1); " +
            "case \"$out\" in ok*) ;; *) hyprctl dispatch exit ;; esac"]
    }

    Process {
        id: pHyprLayout
        command: ["sh", "-c",
            "hyprctl devices -j 2>/dev/null | jq -r '.keyboards[]|select(.main==true)|.active_keymap' | head -1"]
        running: comp.isHyprland
        stdout: SplitParser {
            onRead: line => {
                var s = line.trim();
                if (s.length) comp.keyboardLayoutName = s;
            }
        }
    }

    Process {
        id: pHyprActive
        command: ["sh", "-c", "hyprctl activewindow -j 2>/dev/null"]
        running: comp.isHyprland
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    var obj = JSON.parse(text);
                    if (obj) {
                        comp._hyprFullscreen = !!(obj.fullscreen);
                        comp._hyprActiveClass = String(obj.initialClass || obj.class || "");
                    } else {
                        comp._hyprFullscreen = false;
                        comp._hyprActiveClass = "";
                    }
                } catch (e) {}
            }
        }
    }

    Connections {
        target: Hyprland
        enabled: comp.isHyprland
        function onRawEvent(ev) {
            comp._hyprRevision++;
            var n = String(ev.name);
            if (n === "activelayout") {
                pHyprLayout.running = false;
                pHyprLayout.running = true;
            } else if (n === "fullscreen" || n === "activewindow" || n === "activewindowv2"
                       || n === "closewindow" || n === "openwindow") {
                pHyprActive.running = false;
                pHyprActive.running = true;
            }
        }
    }
}
