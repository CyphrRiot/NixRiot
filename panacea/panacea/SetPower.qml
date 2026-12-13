pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys

    property bool hasBattery: false
    property bool hasLid: false

    property int chargeStart: 90
    property int chargeEnd: 95
    property bool chargeLoaded: false

    Layout.fillWidth: true
    spacing: 12

    Component.onCompleted: { page.read(); page.syncCharge(); }

    function syncCharge() {
        var d = page.sys.batteryDetails;
        if (d && d.name) {
            page.chargeStart = d.start;
            page.chargeEnd = d.end;
            page.chargeLoaded = true;
        }
    }

    function read() {
        pProbe.running = false;
        pProbe.running = true;
    }

    Connections {
        target: page.sys
        function onBatteryDetailsChanged() { page.syncCharge(); }
    }

    Process {
        id: pProbe
        command: ["sh", "-c",
            "for f in /sys/class/power_supply/*/type; do " +
            "  if [ \"$(cat $f 2>/dev/null)\" = Battery ]; then echo battery; break; fi; " +
            "done; " +
            "ls /proc/acpi/button/lid/*/state >/dev/null 2>&1 && echo lid"]
        stdout: StdioCollector {
            onStreamFinished: {
                page.hasBattery = text.indexOf("battery") >= 0;
                page.hasLid = text.indexOf("lid") >= 0;
            }
        }
    }

    function idleText() {
        if (!page.sys.cfg.featLock) return page.sys.tr("The lock screen is off, so nothing happens on idle");
        var lock = page.sys.cfg.lockMinutes;
        return page.sys.tr("Blank at ") + Math.max(0, lock - 5) + page.sys.tr(" min, lock at ") + lock
             + page.sys.tr(" min, suspend at ") + (lock + 5) + page.sys.tr(" min");
    }

    component Fact: RowLayout {
        id: fact
        property string k: ""
        property string v: ""

        Layout.fillWidth: true
        visible: v.length > 0
        spacing: 12

        Text {
            text: fact.k
            color: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }
        Text {
            Layout.fillWidth: true
            horizontalAlignment: Text.AlignRight
            text: fact.v
            color: page.sys.colFg
            elide: Text.ElideRight
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Profile") }

        SetSelect {
            sys: page.sys
            label: page.sys.tr("Power profile")
            options: [
                { id: "power-saver", text: page.sys.tr("Power saver") },
                { id: "balanced",    text: page.sys.tr("Balanced") },
                { id: "performance", text: page.sys.tr("Performance") }
            ]
            value: page.sys.powerProfile || "balanced"
            onPicked: id => page.sys.setPowerProfile(id)
        }

        Text {
            Layout.fillWidth: true
            text: page.sys.powerProfile === "power-saver"
                  ? page.sys.tr("Power saver reduces energy use.")
                  : page.sys.powerProfile === "performance"
                    ? page.sys.tr("Performance prioritizes speed.")
                    : page.sys.tr("Balanced trades off performance and energy use.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.hasBattery

        SetLabel { sys: page.sys; text: page.sys.tr("Battery") }

        Fact { k: page.sys.tr("Charge");   v: page.sys.batteryPct >= 0 ? page.sys.batteryPct + "%" : "" }
        Fact { k: page.sys.tr("State");    v: page.sys.batteryCharging ? page.sys.tr("Charging")
                                             : page.sys.acOnline ? page.sys.tr("Plugged in")
                                             : page.sys.tr("On battery") }
        Fact { k: page.sys.tr("Health");   v: page.sys.batteryHealth > 0
                                             ? Math.round(page.sys.batteryHealth) + "%" : "" }
        Fact { k: page.sys.tr("Cycles");   v: page.sys.batteryDetails && page.sys.batteryDetails.cycle !== undefined
                                             ? String(page.sys.batteryDetails.cycle) : "" }
    }

    SetCard {
        sys: page.sys
        visible: page.hasBattery && page.chargeLoaded

        SetLabel { sys: page.sys; text: page.sys.tr("Charging") }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Start charging at")
            from: 10; to: 99; step: 1
            suffix: "%"
            value: page.chargeStart
            onMoved: v => {
                page.chargeStart = Math.round(v);
                if (page.chargeStart >= page.chargeEnd) page.chargeEnd = Math.min(100, page.chargeStart + 1);
            }
        }

        SetSlider {
            sys: page.sys
            label: page.sys.tr("Stop charging at")
            from: 11; to: 100; step: 1
            suffix: "%"
            value: page.chargeEnd
            onMoved: v => {
                page.chargeEnd = Math.round(v);
                if (page.chargeEnd <= page.chargeStart) page.chargeStart = Math.max(10, page.chargeEnd - 1);
            }
        }

        SetButton {
            sys: page.sys
            primary: true
            text: page.sys.tr("Apply thresholds")
            onClicked: page.sys.setBatteryThreshold(page.chargeStart, page.chargeEnd)
        }

        Text {
            Layout.fillWidth: true
            text: page.sys.tr("Charging stops at the second value and starts again at the first. Applying needs administrator access; the firmware may ignore it on some batteries.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.hasLid

        SetLabel { sys: page.sys; text: page.sys.tr("Lid") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Suspend when the lid closes")
            sub: page.sys.tr("With an external display attached, the internal panel is switched off instead and the machine keeps running.")
            on: page.sys.cfg.lidSuspend
            onToggled: v => page.sys.setLidSuspend(v)
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Sleep") }

        Fact { k: page.sys.tr("On idle"); v: page.idleText() }

        Fact { k: page.sys.tr("Hibernation"); v: page.sys.tr("Not available: this machine has no swap device to save to") }

        Text {
            Layout.fillWidth: true
            text: page.sys.tr("The idle times are set in Security → Lock Screen.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }
}
