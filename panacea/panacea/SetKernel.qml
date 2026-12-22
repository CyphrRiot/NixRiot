import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys
    property var state: ({})
    property var status: ({})
    property string running: ""

    Layout.fillWidth: true
    spacing: 12

    readonly property bool busy: status && status.busy === true && status.feature === "kernel"
    readonly property string selected: String(state.kernel || "latest")
    readonly property bool statusFresh: status && status.ts !== undefined
        && (Date.now() / 1000 - status.ts) < 60

    function parseState(text) {
        try { page.state = JSON.parse(text); } catch (e) { page.state = ({}); }
    }
    function parseStatus(text) {
        try { page.status = JSON.parse(text); } catch (e) { page.status = ({}); }
    }

    Process {
        id: pState
        command: ["sh", "-c", "cat /var/lib/nixriot/features.json 2>/dev/null || echo {}"]
        stdout: StdioCollector { onStreamFinished: page.parseState(text) }
    }
    Process {
        id: pStatus
        command: ["sh", "-c", "cat /run/nixriot-features/status.json 2>/dev/null || echo {}"]
        stdout: StdioCollector { onStreamFinished: page.parseStatus(text) }
    }
    Process {
        id: pKernel
        command: ["uname", "-r"]
        stdout: StdioCollector { onStreamFinished: page.running = String(text).trim() }
    }
    Process { id: pStart }

    Timer {
        interval: 1000
        running: true
        repeat: true
        onTriggered: {
            pState.running = false; pState.running = true;
            pStatus.running = false; pStatus.running = true;
        }
    }
    Component.onCompleted: {
        pState.running = true;
        pStatus.running = true;
        pKernel.running = true;
    }

    function setKernel(id) {
        if (id === page.selected || page.busy) return;
        pStart.command = ["systemctl", "start", "nixriot-features@kernel-" + id + ".service"];
        pStart.running = false;
        pStart.running = true;
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Kernel") }

        SetSelect {
            sys: page.sys
            label: page.sys.tr("Kernel branch")
            options: [
                { id: "latest", text: page.sys.tr("Latest (7.x)") },
                { id: "lts",    text: page.sys.tr("LTS (6.18)") }
            ]
            value: page.selected
            onPicked: id => page.setKernel(id)
        }

        Text {
            Layout.fillWidth: true
            text: page.selected === "latest"
                  ? page.sys.tr("Newest mainline kernel with the latest filesystem, GPU and hardware support. Reboot after switching.")
                  : page.sys.tr("Long-term support branch with fewer changes and years of fixes. Reboot after switching.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }

        Text {
            Layout.fillWidth: true
            visible: page.running.length > 0
            text: page.sys.tr("Running") + ": " + page.running
            color: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }

        Text {
            Layout.fillWidth: true
            visible: page.busy || (page.statusFresh && page.status.feature === "kernel")
            text: page.busy
                  ? page.sys.tr("Building the kernel, this can take a while…")
                  : page.status.step === "failed"
                    ? page.sys.tr("The switch failed. The previous kernel is still selected.")
                    : page.sys.tr("Done. Reboot to use the new kernel.")
            color: page.status.step === "failed" ? page.sys.colCrit : page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }
}
