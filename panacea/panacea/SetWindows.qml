import QtQuick
import QtQuick.Layouts

ColumnLayout {
    id: page

    property var sys
    property bool detailsOpen: false

    Layout.fillWidth: true
    spacing: 12

    function hex2(percent) {
        var n = Math.max(0, Math.min(255, Math.round(percent * 2.55)));
        return ("0" + n.toString(16)).slice(-2);
    }

    function live(lua) {
        return "hyprctl eval 'hl.config(" + lua + ")'";
    }

    function activeBorderLua() {
        var s = page.sys.cfg.winBorderStyle || "gradient";
        if (s === "teal") return "\"rgba(50c9c3ee)\"";
        if (s === "grey") return "\"rgba(8a8a8aee)\"";
        return "{ colors = { \"rgba(50c9c3ee)\", \"rgba(7aa2f7ee)\", \"rgba(997de1ee)\" }, angle = "
               + Math.round(page.sys.cfg.winBorderAngle) + " }";
    }

    function inactiveBorderLua() {
        return "\"rgba(2a2a2a" + page.hex2(page.sys.cfg.winInactiveBorderOpacity) + ")\"";
    }

    function shadowColorLua() {
        return "\"rgba(000000" + page.hex2(page.sys.cfg.winShadowDarkness) + ")\"";
    }

    function set(key, value, live) {
        page.sys.cfg[key] = value;
        page.sys.saveCfg();
        if (live) page.sys.lookApply(live);
        page.sys.scheduleLookApply();
    }

    function setBorder(key, value) {
        page.sys.cfg[key] = value;
        page.sys.saveCfg();
        page.sys.lookApply(page.live("{ general = { col = { active_border = "
                                     + page.activeBorderLua() + " } } }"));
        page.sys.scheduleLookApply();
    }

    function setInactiveBorder(value) {
        page.sys.cfg.winInactiveBorderOpacity = value;
        page.sys.saveCfg();
        page.sys.lookApply(page.live("{ general = { col = { inactive_border = "
                                     + page.inactiveBorderLua() + " } } }"));
        page.sys.scheduleLookApply();
    }

    function setShadowDarkness(value) {
        page.sys.cfg.winShadowDarkness = value;
        page.sys.saveCfg();
        page.sys.lookApply(page.live("{ decoration = { shadow = { color = "
                                     + page.shadowColorLua() + " } } }"));
        page.sys.scheduleLookApply();
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Behaviour") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Focus a window that asks for it")
            sub: page.sys.tr("A window that asks for activation gets focus without a click. It is off by default, because it leaves Firefox unable to type until you click away and back. Terminals keep the behaviour through a window rule of their own.")
            on: page.sys.cfg.winFocusOnActivate
            onToggled: v => page.set("winFocusOnActivate", v,
                                     page.live("{ misc = { focus_on_activate = " + (v ? "true" : "false") + " } }"))
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Resize by dragging the border")
            on: page.sys.cfg.winResizeOnBorder
            onToggled: v => page.set("winResizeOnBorder", v,
                                     page.live("{ general = { resize_on_border = " + (v ? "true" : "false") + " } }"))
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Allow tearing")
            sub: page.sys.tr("Lets a fullscreen game present frames out of step for lower latency. Leave it off unless a game needs it.")
            on: page.sys.cfg.winTearing
            onToggled: v => page.set("winTearing", v,
                                     page.live("{ general = { allow_tearing = " + (v ? "true" : "false") + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Hide the pointer when idle")
            from: 0; to: 15; step: 1
            suffix: "s"
            value: page.sys.cfg.winCursorIdle
            onMoved: v => page.set("winCursorIdle", v,
                                   page.live("{ cursor = { inactive_timeout = " + Math.round(v) + " } }"))
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Workspaces") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Size Window")
            sub: page.sys.tr("Fit a single window on every workspace below the pill and to the right of the widgets. Multiple windows tile normally.")
            on: page.sys.cfg.ws1SizeWindow !== false
            onToggled: v => {
                page.sys.cfg.ws1SizeWindow = v;
                page.sys.saveCfg();
                page.sys.scheduleWs1Fit();
            }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Layout") }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Gaps between windows")
            from: 0; to: 12; step: 1
            value: page.sys.cfg.winGapsIn
            onMoved: v => page.set("winGapsIn", v,
                                   page.live("{ general = { gaps_in = " + Math.round(v) + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Gaps at the screen edge")
            from: 0; to: 12; step: 1
            value: page.sys.cfg.winGapsOut
            onMoved: v => page.set("winGapsOut", v,
                                   page.live("{ general = { gaps_out = " + Math.round(v) + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Border width")
            from: 0; to: 4; step: 1
            value: page.sys.cfg.winBorderSize
            onMoved: v => page.set("winBorderSize", v,
                                   page.live("{ general = { border_size = " + Math.round(v) + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Corner radius")
            from: 0; to: 24; step: 1
            value: page.sys.cfg.winRounding
            onMoved: v => page.set("winRounding", v,
                                   page.live("{ decoration = { rounding = " + Math.round(v) + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Corner smoothness")
            from: 1; to: 8; step: 0.5
            decimals: 1
            value: page.sys.cfg.winRoundingPower
            onMoved: v => page.set("winRoundingPower", v,
                                   page.live("{ decoration = { rounding_power = " + v + " } }"))
        }

        SetSelect {
            sys: page.sys
            label: page.sys.tr("Window layout")
            options: [
                { id: "dwindle",   text: page.sys.tr("Dwindle") },
                { id: "master",    text: page.sys.tr("Master") },
                { id: "scrolling", text: page.sys.tr("Scrolling") }
            ]
            value: page.sys.cfg.winLayout || "dwindle"
            onPicked: id => page.set("winLayout", id,
                                     page.live("{ general = { layout = \"" + id + "\" } }"))
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Border") }

        SetSelect {
            sys: page.sys
            label: page.sys.tr("Border style")
            options: [
                { id: "gradient", text: page.sys.tr("Gradient") },
                { id: "teal",     text: page.sys.tr("Teal") },
                { id: "grey",     text: page.sys.tr("Grey") }
            ]
            value: page.sys.cfg.winBorderStyle || "gradient"
            onPicked: id => page.setBorder("winBorderStyle", id)
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Gradient angle")
            from: 0; to: 360; step: 15
            suffix: "°"
            value: page.sys.cfg.winBorderAngle
            onMoved: v => page.setBorder("winBorderAngle", v)
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Inactive border opacity")
            from: 0; to: 100; step: 1
            suffix: "%"
            value: page.sys.cfg.winInactiveBorderOpacity
            onMoved: v => page.setInactiveBorder(v)
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Opacity") }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Active window")
            from: 0.5; to: 1.0; step: 0.01
            decimals: 2
            value: page.sys.cfg.winActiveOpacity
            onMoved: v => page.set("winActiveOpacity", v,
                                   page.live("{ decoration = { active_opacity = " + v + " } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Inactive window")
            from: 0.5; to: 1.0; step: 0.01
            decimals: 2
            value: page.sys.cfg.winInactiveOpacity
            onMoved: v => page.set("winInactiveOpacity", v,
                                   page.live("{ decoration = { inactive_opacity = " + v + " } }"))
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Blur") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Blur behind windows")
            on: page.sys.cfg.winBlur
            onToggled: v => page.set("winBlur", v,
                                     page.live("{ decoration = { blur = { enabled = " + (v ? "true" : "false") + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Blur size")
            from: 1; to: 16; step: 1
            value: page.sys.cfg.winBlurSize
            onMoved: v => page.set("winBlurSize", v,
                                   page.live("{ decoration = { blur = { size = " + Math.round(v) + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Blur passes")
            from: 1; to: 4; step: 1
            value: page.sys.cfg.winBlurPasses
            onMoved: v => page.set("winBlurPasses", v,
                                   page.live("{ decoration = { blur = { passes = " + Math.round(v) + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Vibrancy")
            from: 0; to: 1; step: 0.01
            decimals: 2
            value: page.sys.cfg.winBlurVibrancy
            onMoved: v => page.set("winBlurVibrancy", v,
                                   page.live("{ decoration = { blur = { vibrancy = " + v + " } } }"))
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Shadow") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Window shadows")
            on: page.sys.cfg.winShadow
            onToggled: v => page.set("winShadow", v,
                                     page.live("{ decoration = { shadow = { enabled = " + (v ? "true" : "false") + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Shadow range")
            from: 0; to: 24; step: 1
            value: page.sys.cfg.winShadowRange
            onMoved: v => page.set("winShadowRange", v,
                                   page.live("{ decoration = { shadow = { range = " + Math.round(v) + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Shadow strength")
            from: 1; to: 4; step: 1
            value: page.sys.cfg.winShadowPower
            onMoved: v => page.set("winShadowPower", v,
                                   page.live("{ decoration = { shadow = { render_power = " + Math.round(v) + " } } }"))
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Shadow darkness")
            from: 0; to: 100; step: 1
            suffix: "%"
            value: page.sys.cfg.winShadowDarkness
            onMoved: v => page.setShadowDarkness(v)
        }
    }

    SetCard {
        sys: page.sys

        SetButton {
            sys: page.sys
            text: page.sys.tr("Reset this page")
            onClicked: page.sys.lookReset()
        }
    }
}
