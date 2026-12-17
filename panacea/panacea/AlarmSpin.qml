pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts

RowLayout {
    id: spin

    property var sys
    property int value: 0
    property int maxValue: 59
    property int minValue: 0

    signal stepped(int v)

    spacing: 8

    Rectangle {
        Layout.preferredWidth: 30
        Layout.preferredHeight: 34
        radius: 8
        color: minusMa.containsMouse ? Qt.rgba(1, 1, 1, 0.12) : Qt.rgba(1, 1, 1, 0.05)
        border.width: 1
        border.color: spin.sys.colLine

        Text {
            anchors.centerIn: parent
            text: "\u2212"
            color: spin.sys.colMuted
            font { family: spin.sys.fontFam; pixelSize: spin.sys.fontSize }
        }

        MouseArea {
            id: minusMa
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: spin.stepped(spin.value <= spin.minValue ? spin.maxValue : spin.value - 1)
        }
    }

    Text {
        Layout.preferredWidth: 38
        horizontalAlignment: Text.AlignHCenter
        text: spin.value < 10 ? "0" + spin.value : String(spin.value)
        color: spin.sys.colFg
        font { family: spin.sys.fontFam; pixelSize: spin.sys.fontSize + 10 }
    }

    Rectangle {
        Layout.preferredWidth: 30
        Layout.preferredHeight: 34
        radius: 8
        color: plusMa.containsMouse ? Qt.rgba(1, 1, 1, 0.12) : Qt.rgba(1, 1, 1, 0.05)
        border.width: 1
        border.color: spin.sys.colLine

        Text {
            anchors.centerIn: parent
            text: "+"
            color: spin.sys.colMuted
            font { family: spin.sys.fontFam; pixelSize: spin.sys.fontSize }
        }

        MouseArea {
            id: plusMa
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: spin.stepped(spin.value >= spin.maxValue ? spin.minValue : spin.value + 1)
        }
    }
}
