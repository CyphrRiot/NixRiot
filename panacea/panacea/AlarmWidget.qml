pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import Quickshell

Rectangle {
    id: alarm

    property var sys

    readonly property var list: {
        var a = (alarm.sys && alarm.sys.alarmsData
                 ? alarm.sys.alarmsData : []).slice();
        a.sort(function (x, y) { return (x.at || 0) - (y.at || 0); });
        return a;
    }

    implicitWidth: 300
    implicitHeight: col.implicitHeight + 32
    radius: 22
    readonly property color fill: alarm.sys ? alarm.sys.colBg : "#000000"
    color: alarm.fill
    border.width: 1
    border.color: alarm.sys ? alarm.sys.colPillBorder : Qt.rgba(1, 1, 1, 0.16)

    HoverHandler { id: cardHover }

    Rectangle {
        anchors.fill: parent
        radius: alarm.radius
        opacity: cardHover.hovered ? 0.30 : 0.0

        Behavior on opacity { NumberAnimation { duration: 120 } }

        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0.0; color: "#50c9c3" }
            GradientStop { position: 0.5; color: "#7aa2f7" }
            GradientStop { position: 1.0; color: "#997de1" }
        }

        Rectangle {
            anchors.fill: parent
            anchors.margins: 1
            radius: alarm.radius - 1
            color: alarm.fill
        }
    }

    ColumnLayout {
        id: col

        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.margins: 16
        spacing: 8

        RowLayout {
            Layout.fillWidth: true
            spacing: 9

            Text {
                text: String.fromCodePoint(0xF051B)
                color: alarm.sys.colOn
                font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize }
            }

            Text {
                Layout.fillWidth: true
                text: alarm.sys.tr("Alarms")
                color: alarm.sys.colFg
                font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize }
            }

            Rectangle {
                id: addBtn

                Layout.preferredWidth: 92
                Layout.preferredHeight: 24
                radius: 8
                color: addMa.containsMouse ? Qt.rgba(alarm.sys.colOn.r, alarm.sys.colOn.g, alarm.sys.colOn.b, 0.16)
                                           : Qt.rgba(1, 1, 1, 0.06)
                border.width: 1
                border.color: alarm.sys.colLine
                opacity: alarm.list.length >= 6 ? 0.5 : 1

                Text {
                    anchors.centerIn: parent
                    text: alarm.sys.tr("Set Alarm")
                    color: alarm.sys.colFg
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 4 }
                }

                MouseArea {
                    id: addMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: if (alarm.sys.openAlarmPicker) alarm.sys.openAlarmPicker()
                }
            }
        }

        Text {
            Layout.fillWidth: true
            visible: alarm.list.length === 0
            text: alarm.sys.tr("No alarms set")
            color: alarm.sys.colMuted
            font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 3 }
        }

        Repeater {
            model: alarm.list

            delegate: RowLayout {
                id: row

                required property var modelData

                Layout.fillWidth: true
                spacing: 8

                Text {
                    text: String.fromCodePoint(0xF051B)
                    color: alarm.sys.colMuted
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 3 }
                }

                Text {
                    text: alarm.sys.alarmClockText(row.modelData.at)
                    color: alarm.sys.colFg
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 2 }
                }

                Text {
                    Layout.fillWidth: true
                    text: row.modelData.title || ""
                    color: alarm.sys.colMuted
                    elide: Text.ElideRight
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 3 }
                }

                Text {
                    readonly property string mode: String(row.modelData.repeat || "none")
                    visible: mode !== "none"
                    text: String.fromCodePoint(
                              mode === "weekly" ? 0xF0A33
                            : mode === "monthly" ? 0xF00ED
                            : 0xF04E6)
                    color: alarm.sys.colMuted
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 4 }
                }

                Text {
                    id: drop
                    text: String.fromCodePoint(0xF0156)
                    color: dropMa.containsMouse ? alarm.sys.colFg : alarm.sys.colMuted
                    font { family: alarm.sys.fontFam; pixelSize: alarm.sys.fontSize - 3 }

                    MouseArea {
                        id: dropMa
                        anchors.fill: parent
                        anchors.margins: -6
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: alarm.sys.alarmRemove(row.modelData.id)
                    }
                }
            }
        }

    }
}
