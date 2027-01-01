pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

Item {
    id: view

    property var sys
    property bool open: false
    property bool syncing: false
    signal closed(string text)

    readonly property string dataDir:
        (Quickshell.env("XDG_DATA_HOME") || (Quickshell.env("HOME") + "/.local/share")) + "/panacea"
    readonly property string dataPath: dataDir + "/scratchpad.txt"

    anchors.fill: parent

    function close() { view.sys.closeScratchpad(); }
    function flushSave() {
        saveDebounce.stop();
        pMkdir.running = false;
        pMkdir.running = true;
    }

    onOpenChanged: {
        if (view.open) {
            var t = scratchFile.text();
            view.syncing = true;
            edit.text = t;
            view.syncing = false;
            edit.cursorPosition = edit.text.length;
            Qt.callLater(function() { edit.forceActiveFocus(); });
        } else {
            view.flushSave();
            view.closed(edit.text);
        }
    }

    Timer {
        id: saveDebounce
        interval: 350
        repeat: false
        onTriggered: view.flushSave()
    }

    Process {
        id: pMkdir
        command: ["mkdir", "-p", view.dataDir]
        onExited: (code, status) => {
            if (code === 0) scratchFile.setText(edit.text);
        }
    }

    FileView {
        id: scratchFile
        path: view.dataPath
        printErrors: false
        watchChanges: true
        onFileChanged: if (!edit.activeFocus) reload()
        onLoaded: {
            var t = text();
            if (t === edit.text) return;
            view.syncing = true;
            edit.text = t;
            view.syncing = false;
            if (view.open) edit.cursorPosition = edit.text.length;
        }
    }

    Rectangle {
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.45)

        MouseArea {
            anchors.fill: parent
            onClicked: view.close()
        }
    }

    Rectangle {
        id: card
        anchors.centerIn: parent
        width: Math.round(parent.width * 0.5)
        height: Math.round(parent.height * 0.5)
        radius: 20
        color: view.sys.colGlass
        border.width: 1
        border.color: Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.14)

        ColumnLayout {
            anchors.fill: parent
            anchors.margins: 14
            spacing: 8

            RowLayout {
                Layout.fillWidth: true
                Layout.minimumHeight: 20
                Layout.preferredHeight: 20
                Layout.maximumHeight: 20
                spacing: 6

                Rectangle {
                    width: 6; height: 6; radius: 3
                    color: view.sys.colCrit
                }

                Text {
                    text: "SCRATCHPAD"
                    color: view.sys.colFg
                    font {
                        family: view.sys.fontFam
                        pixelSize: view.sys.fontSize - 6
                        bold: true
                        letterSpacing: 1.1
                    }
                }

                Text {
                    text: "ESC to exit"
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 6 }
                }

                Item { Layout.fillWidth: true }

                Text {
                    visible: edit.text.length > 0
                    text: "󰆏"
                    color: copyMa.containsMouse ? view.sys.colFg : view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                    MouseArea {
                        id: copyMa
                        anchors.fill: parent
                        anchors.margins: -4
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            view.sys.runDetached(["sh", "-c", "printf '%s' \"$1\" | wl-copy", "_", edit.text]);
                            view.sys.playSound("screenshot");
                        }
                    }
                }

                Text {
                    visible: edit.text.length > 0
                    text: "×"
                    color: clearMa.containsMouse ? view.sys.colCrit : view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2; bold: true }
                    MouseArea {
                        id: clearMa
                        anchors.fill: parent
                        anchors.margins: -4
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            edit.text = "";
                            saveDebounce.restart();
                        }
                    }
                }

                Text {
                    text: edit.text.length + " " + view.sys.tr("chars")
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 6 }
                }
            }

            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 1
                color: view.sys.colLine
            }

            Item {
                Layout.fillWidth: true
                Layout.fillHeight: true

                Flickable {
                    id: flick
                    anchors.fill: parent
                    contentWidth: width
                    contentHeight: edit.implicitHeight
                    clip: true

                    TextEdit {
                        id: edit
                        width: flick.width
                        height: Math.max(flick.height, implicitHeight)
                        wrapMode: TextEdit.Wrap
                        textFormat: TextEdit.PlainText
                        selectByMouse: true
                        selectionColor: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.4)
                        selectedTextColor: "#ffffff"
                        color: view.sys.colFg
                        font {
                            family: view.sys.fontFam
                            pixelSize: view.sys.fontSize
                        }

                        onTextChanged: if (!view.syncing) saveDebounce.restart()
                        Keys.onEscapePressed: view.close()
                    }
                }

                Text {
                    anchors.left: parent.left
                    anchors.top: parent.top
                    text: view.sys.tr("Super+S or click to type")
                    color: Qt.rgba(view.sys.colMuted.r, view.sys.colMuted.g, view.sys.colMuted.b, 0.6)
                    visible: edit.text.length === 0 && !edit.activeFocus
                    font {
                        family: view.sys.fontFam
                        pixelSize: view.sys.fontSize
                    }
                }
            }
        }
    }
}
