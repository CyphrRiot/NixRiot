import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys
    property var prints: []
    property bool markerOn: false
    property bool busy: false
    property string statusText: ""
    property string pendingFinger: ""
    property int enrollSteps: 0
    property bool enrollCompleted: false

    Layout.fillWidth: true
    spacing: 12

    readonly property var fingers: [
        { id: "right-index-finger",  text: page.sys.tr("Right index finger") },
        { id: "right-middle-finger", text: page.sys.tr("Right middle finger") },
        { id: "right-ring-finger",   text: page.sys.tr("Right ring finger") },
        { id: "right-little-finger", text: page.sys.tr("Right little finger") },
        { id: "right-thumb",         text: page.sys.tr("Right thumb") },
        { id: "left-index-finger",   text: page.sys.tr("Left index finger") },
        { id: "left-middle-finger",  text: page.sys.tr("Left middle finger") },
        { id: "left-ring-finger",    text: page.sys.tr("Left ring finger") },
        { id: "left-little-finger",  text: page.sys.tr("Left little finger") },
        { id: "left-thumb",          text: page.sys.tr("Left thumb") }
    ]

    function labelFor(id) {
        for (var i = 0; i < page.fingers.length; i++)
            if (page.fingers[i].id === id) return page.fingers[i].text;
        return String(id);
    }

    function nextFinger() {
        for (var i = 0; i < page.fingers.length; i++) {
            var id = page.fingers[i].id, used = false;
            for (var j = 0; j < page.prints.length; j++)
                if (page.prints[j] === id) used = true;
            if (!used) return id;
        }
        return "";
    }

    function refresh() {
        pList.running = false;
        pList.running = true;
        pMarker.running = false;
        pMarker.running = true;
    }

    Component.onCompleted: page.refresh()

    Process {
        id: pList
        command: ["sh", "-c", "fprintd-list \"$USER\" 2>/dev/null || true"]
        stdout: StdioCollector {
            onStreamFinished: {
                var out = [];
                var lines = String(text).split("\n");
                for (var i = 0; i < lines.length; i++) {
                    var m = /#[0-9]+:\s*([A-Za-z0-9_-]+)/.exec(lines[i]);
                    if (m && out.indexOf(m[1]) < 0) out.push(m[1]);
                }
                page.prints = out;
                if (out.length === 0 && page.markerOn) page.setMarker(false);
            }
        }
    }

    Process {
        id: pMarker
        command: ["sh", "-c", "[ -f /var/lib/nixriot/fingerprint-auth ] && echo on || echo off"]
        stdout: StdioCollector {
            onStreamFinished: page.markerOn = String(text).trim() === "on"
        }
    }

    Process {
        id: pEnroll
        onExited: (code, status) => {
            page.busy = false;
            page.pendingFinger = "";
            if (page.enrollCompleted) {
                page.statusText = page.sys.tr("Fingerprint added.");
            } else {
                page.statusText = page.sys.tr("Enrollment failed. Try again.");
            }
            page.refresh();
        }
        stdout: SplitParser {
            onRead: line => {
                var s = String(line);
                if (s.indexOf("enroll-stage-passed") >= 0) {
                    page.enrollSteps++;
                    page.statusText = page.sys.tr("Touch the reader, then lift, then touch again (about 10 times)");
                } else if (s.indexOf("enroll-completed") >= 0) {
                    page.enrollCompleted = true;
                    page.statusText = page.sys.tr("Fingerprint added.");
                } else if (s.indexOf("enroll-duplicate") >= 0) {
                    page.statusText = page.sys.tr("That finger is already enrolled.");
                } else if (s.indexOf("enroll-failed") >= 0) {
                    page.enrollCompleted = false;
                    page.statusText = page.sys.tr("Enrollment failed. Try again.");
                }
            }
        }
    }

    Process {
        id: pDelete
        onExited: (code, status) => {
            page.busy = false;
            page.statusText = code === 0 ? page.sys.tr("Fingerprint removed.") : "";
            page.refresh();
        }
    }

    Process {
        id: pRoot
        onExited: (code, status) => {
            page.busy = false;
            page.statusText = code === 0 ? "" : page.sys.tr("Could not change fingerprint unlock.");
            page.refresh();
        }
    }

    function enroll(id) {
        if (!id || page.busy) return;
        page.busy = true;
        page.pendingFinger = id;
        page.enrollSteps = 0;
        page.enrollCompleted = false;
        page.statusText = page.sys.tr("Touch the reader.");
        pEnroll.command = ["fprintd-enroll", "-f", id, Quickshell.env("USER") || "user"];
        pEnroll.running = false;
        pEnroll.running = true;
    }

    function remove(id) {
        if (page.busy) return;
        page.busy = true;
        page.statusText = page.sys.tr("Removing…");
        pDelete.command = ["fprintd-delete", "-f", id, Quickshell.env("USER") || "user"];
        pDelete.running = false;
        pDelete.running = true;
    }

    function setMarker(on) {
        if (page.busy) return;
        page.busy = true;
        pRoot.command = page.sys.rootCmd(["fingerprint", on ? "on" : "off"]);
        pRoot.running = false;
        pRoot.running = true;
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Fingerprint") }

        Text {
            Layout.fillWidth: true
            visible: !page.sys.hasFingerprint
            text: page.sys.tr("No fingerprint reader detected.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        Text {
            Layout.fillWidth: true
            visible: page.sys.hasFingerprint && !page.sys.hasFprintDevice
            text: page.sys.tr("Reader found, but fprintd has no driver for it. Some Goodix and Elan readers need a TOD driver (nixriot.fingerprint.tod).")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        Text {
            Layout.fillWidth: true
            visible: page.sys.hasFingerprint && page.sys.hasFprintDevice && page.prints.length === 0 && !page.busy
            text: page.sys.tr("No fingerprints enrolled yet.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        Repeater {
            model: page.prints

            RowLayout {
                required property var modelData

                Layout.fillWidth: true
                spacing: 12

                Text {
                    Layout.fillWidth: true
                    text: page.labelFor(modelData)
                    color: page.sys.colFg
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 1 }
                }

                SetButton {
                    sys: page.sys
                    text: page.sys.tr("Remove")
                    enabled: !page.busy
                    onClicked: page.remove(modelData)
                }
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            visible: page.sys.hasFingerprint && page.sys.hasFprintDevice

            SetButton {
                sys: page.sys
                text: page.busy
                      ? page.sys.tr("Working…")
                      : (page.prints.length === 0 ? page.sys.tr("Add fingerprint") : page.sys.tr("Add another"))
                primary: page.prints.length === 0
                enabled: !page.busy && page.nextFinger().length > 0
                onClicked: page.enroll(page.nextFinger())
            }

            SetButton {
                sys: page.sys
                visible: page.busy
                text: page.sys.tr("Cancel")
                onClicked: {
                    pEnroll.running = false;
                    pDelete.running = false;
                    page.busy = false;
                    page.statusText = "";
                }
            }
        }

        Text {
            Layout.fillWidth: true
            visible: page.statusText.length > 0
            text: page.statusText
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.sys.hasFingerprint && page.sys.hasFprintDevice

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Use fingerprint for login and sudo")
            sub: page.sys.tr("Password always remains the fallback. Closed lid skips the reader.")
            on: page.markerOn
            enabled: page.prints.length > 0 && !page.busy
            onToggled: v => { page.statusText = ""; page.setMarker(v); }
        }
    }
}
