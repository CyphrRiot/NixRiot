import QtQuick
import QtQuick.Layouts
import Quickshell

Item {
    id: view

    property var sys
    property var entry: ({})

    property bool cardIn: false

    Component.onCompleted: view.cardIn = true

    signal confirmed()

    Rectangle {
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.45)
    }

    Rectangle {
        id: card

        anchors.centerIn: parent
        width: 420
        height: col.implicitHeight + 56
        radius: 24
        color: Qt.tint(view.sys.colBg, Qt.rgba(1, 1, 1, 0.055))
        opacity: view.cardIn ? 1 : 0
        scale: view.cardIn ? 1 : 0.97

        Behavior on opacity { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }
        Behavior on scale { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }

        GradientRim {
            anchors.fill: parent
            radius: card.radius
            thickness: 2
        }

        ColumnLayout {
            id: col

            anchors.centerIn: parent
            width: parent.width - 48
            spacing: 12

            Text {
                id: bell

                Layout.alignment: Qt.AlignHCenter
                text: String.fromCodePoint(0xF051B)
                color: view.sys.colOn
                font { family: view.sys.fontFam; pixelSize: 46 }

                SequentialAnimation on scale {
                    running: view.visible
                    loops: Animation.Infinite
                    NumberAnimation { from: 1.0; to: 1.06; duration: 900; easing.type: Easing.InOutSine }
                    NumberAnimation { from: 1.06; to: 1.0; duration: 900; easing.type: Easing.InOutSine }
                }
            }

            Text {
                Layout.alignment: Qt.AlignHCenter
                text: view.sys.tr("Alarm")
                color: view.sys.colMuted
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
            }

            Text {
                Layout.fillWidth: true
                horizontalAlignment: Text.AlignHCenter
                text: view.entry.title || ""
                color: view.sys.colFg
                elide: Text.ElideRight
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 8 }
            }

            Text {
                Layout.fillWidth: true
                horizontalAlignment: Text.AlignHCenter
                text: view.sys.alarmClockText(view.entry.at)
                color: view.sys.colFg
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 4 }
            }

            Rectangle {
                id: confirmBtn

                Layout.alignment: Qt.AlignHCenter
                Layout.preferredWidth: 240
                Layout.preferredHeight: 44
                radius: 12
                color: confirmMa.containsMouse ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.30)
                                               : Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.20)
                border.width: confirmBtn.activeFocus ? 1 : 0
                border.color: view.sys.colOn

                activeFocusOnTab: true
                focus: true

                Keys.onReturnPressed: view.confirmed()
                Keys.onEnterPressed: view.confirmed()
                Keys.onSpacePressed: view.confirmed()

                Text {
                    anchors.centerIn: parent
                    text: view.sys.tr("Confirm Alarm")
                    color: view.sys.colFg
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 1 }
                }

                MouseArea {
                    id: confirmMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.confirmed()
                }
            }
        }
    }
}
