pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell

Item {
    id: view

    property var sys

    signal confirmed(string title, double at, string repeat)
    signal cancelled()

    Keys.onReturnPressed: view.submit()
    Keys.onEnterPressed: view.submit()
    Keys.onEscapePressed: view.cancelled()

    // Start ten minutes ahead so Confirm is usable the moment the picker opens,
    // with the minute floored to a multiple of five.
    readonly property var initial: new Date(Date.now() + 10 * 60000)

    property int hour: {
        var h = view.initial.getHours() % 12;
        return h === 0 ? 12 : h;
    }
    property int minute: Math.floor(view.initial.getMinutes() / 5) * 5
    property bool pm: view.initial.getHours() >= 12
    property string repeat: "none"
    property string title: ""

    property bool cardIn: false

    Component.onCompleted: view.cardIn = true
    property string dayValue: "0"

    readonly property int dayOffset: Number(view.dayValue || "0")

    function timestamp() {
        var d = new Date();
        d.setDate(d.getDate() + view.dayOffset);
        var h24 = view.hour % 12;
        if (view.pm) h24 += 12;
        d.setHours(h24, view.minute, 0, 0);
        return d.getTime();
    }

    function future() { return view.timestamp() > Date.now() + 5000; }

    function submit() {
        if (view.future()) view.confirmed(view.title, view.timestamp(), view.repeat);
    }

    function dayLabel(offset) {
        if (offset === 0) return view.sys.tr("Today");
        if (offset === 1) return view.sys.tr("Tomorrow");
        var d = new Date();
        d.setDate(d.getDate() + offset);
        var wd = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"][d.getDay()];
        var mo = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"][d.getMonth()];
        return wd + " " + d.getDate() + " " + mo;
    }

    function dayOptions() {
        var out = [];
        for (var i = 0; i <= 60; i++) out.push({ id: String(i), text: view.dayLabel(i) });
        return out;
    }

    Rectangle {
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.45)

        MouseArea {
            anchors.fill: parent
            onClicked: view.cancelled()
        }
    }

    Rectangle {
        id: card

        anchors.centerIn: parent
        width: 430
        height: body.implicitHeight + 40
        radius: 22
        color: Qt.tint(view.sys.colBg, Qt.rgba(1, 1, 1, 0.055))
        opacity: view.cardIn ? 1 : 0
        scale: view.cardIn ? 1 : 0.97

        GradientRim {
            anchors.fill: parent
            radius: card.radius
            thickness: 2
        }

        Behavior on height { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }
        Behavior on opacity { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }
        Behavior on scale { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }

        ColumnLayout {
            id: body

            anchors.fill: parent
            anchors.margins: 20
            spacing: 12

            RowLayout {
                Layout.fillWidth: true

                Text {
                    text: String.fromCodePoint(0xF051B)
                    color: view.sys.colOn
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 2 }
                }
                Text {
                    Layout.fillWidth: true
                    text: view.sys.tr("Set Alarm")
                    color: view.sys.colFg
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 2 }
                }
                Text {
                    text: view.title.length + "/20"
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                }
            }

            Rectangle {
                Layout.fillWidth: true
                Layout.leftMargin: -20
                Layout.rightMargin: -20
                Layout.preferredHeight: 1
                color: view.sys.colLine
            }

            TextField {
                id: titleField

                Layout.fillWidth: true
                Layout.preferredHeight: 36
                placeholderText: view.sys.tr("Title, 20 characters")
                text: view.title
                maximumLength: 20
                activeFocusOnTab: true
                focus: true
                color: view.sys.colFg
                placeholderTextColor: view.sys.colMuted
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 1 }
                selectByMouse: true
                onTextEdited: view.title = text

                background: Rectangle {
                    radius: 10
                    color: Qt.rgba(1, 1, 1, 0.06)
                    border.width: titleField.activeFocus ? 2 : 1
                    border.color: titleField.activeFocus ? view.sys.colOn : view.sys.colLine
                }
            }

            Text {
                Layout.fillWidth: true
                Layout.topMargin: 2
                text: view.sys.tr("Time").toUpperCase()
                color: view.sys.colMuted
                font {
                    family: view.sys.fontFam
                    pixelSize: view.sys.fontSize - 4
                    letterSpacing: 1
                }
            }

            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 62
                radius: 14
                color: Qt.rgba(1, 1, 1, 0.04)
                border.width: 1
                border.color: view.sys.colLine

                RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 10
                        anchors.rightMargin: 10
                        anchors.topMargin: 8
                        anchors.bottomMargin: 8
                        spacing: 6

                    AlarmSpin {
                        sys: view.sys
                        value: view.hour
                        minValue: 1
                        maxValue: 12
                        onStepped: v => view.hour = v
                    }

                    Text {
                        text: ":"
                        color: view.sys.colMuted
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 8 }
                    }

                    AlarmSpin {
                        sys: view.sys
                        value: view.minute
                        maxValue: 59
                        onStepped: v => view.minute = v
                    }

                    Item { Layout.fillWidth: true }

                    RowLayout {
                        spacing: 4

                        Repeater {
                            model: [false, true]

                            delegate: Rectangle {
                                required property var modelData

                                Layout.preferredWidth: 46
                                Layout.preferredHeight: 32
                                radius: 8
                                color: modelData === view.pm
                                       ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.22)
                                       : Qt.rgba(1, 1, 1, 0.05)
                                border.width: 1
                                border.color: modelData === view.pm ? view.sys.colOn : view.sys.colLine

                                Text {
                                    anchors.centerIn: parent
                                    text: modelData ? "PM" : "AM"
                                    color: modelData === view.pm ? view.sys.colFg : view.sys.colMuted
                                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
                                }

                                MouseArea {
                                    anchors.fill: parent
                                    cursorShape: Qt.PointingHandCursor
                                    onClicked: view.pm = modelData
                                }
                            }
                        }
                    }
                }
            }

            SetPick {
                id: datePick
                sys: view.sys
                Layout.fillWidth: true
                label: view.sys.tr("Date")
                options: view.dayOptions()
                value: view.dayValue
                onPicked: id => view.dayValue = String(id)
            }

            Text {
                Layout.fillWidth: true
                visible: !view.future()
                text: view.sys.tr("That time has already passed. Pick a later time or another day.")
                color: "#c65a47"
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
            }

            Item { Layout.fillHeight: true }

            RowLayout {
                Layout.fillWidth: true
                spacing: 6

                Repeater {
                    model: [
                        { id: "none", label: view.sys.tr("Once") },
                        { id: "daily", label: view.sys.tr("Daily") },
                        { id: "weekly", label: view.sys.tr("Weekly") },
                        { id: "monthly", label: view.sys.tr("Monthly") }
                    ]

                    Rectangle {
                        required property var modelData
                        readonly property bool selected: view.repeat === modelData.id

                        Layout.fillWidth: true
                        Layout.preferredHeight: 36
                        radius: 10
                        color: selected
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.22)
                               : Qt.rgba(1, 1, 1, 0.05)
                        border.width: 1
                        border.color: selected ? view.sys.colOn : view.sys.colLine
                        activeFocusOnTab: true
                        Keys.onReturnPressed: view.repeat = modelData.id
                        Keys.onEnterPressed: view.repeat = modelData.id
                        Keys.onSpacePressed: view.repeat = modelData.id

                        Text {
                            id: repLabel
                            anchors.centerIn: parent
                            text: modelData.label
                            color: selected ? view.sys.colFg : view.sys.colMuted
                            font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                        }

                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: view.repeat = modelData.id
                        }
                    }
                }
            }

            RowLayout {
                Layout.fillWidth: true
                spacing: 8

                Item { Layout.fillWidth: true }

                Rectangle {
                    id: cancelBtn

                    Layout.preferredWidth: 96
                    Layout.preferredHeight: 36
                    radius: 10
                    color: cancelMa.containsMouse ? Qt.rgba(1, 1, 1, 0.12) : Qt.rgba(1, 1, 1, 0.05)
                    border.width: 1
                    border.color: view.sys.colLine
                    activeFocusOnTab: true
                    Keys.onReturnPressed: view.cancelled()
                    Keys.onEnterPressed: view.cancelled()

                    Text {
                        anchors.centerIn: parent
                        text: view.sys.tr("Cancel")
                        color: view.sys.colMuted
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
                    }

                    MouseArea {
                        id: cancelMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.cancelled()
                    }
                }

                Item {
                    id: okBtn

                    Layout.preferredWidth: 96
                    Layout.preferredHeight: 36
                    opacity: view.future() ? (okMa.containsMouse ? 1.0 : 0.92) : 0.45

                    GradientFill {
                        anchors.fill: parent
                        radius: 10
                        visible: view.future()
                    }

                    Rectangle {
                        anchors.fill: parent
                        radius: 10
                        visible: !view.future()
                        color: Qt.rgba(1, 1, 1, 0.04)
                        border.width: 1
                        border.color: view.sys.colLine
                    }

                    Text {
                        anchors.centerIn: parent
                        text: view.sys.tr("Confirm")
                        color: view.future() ? view.sys.colBg : view.sys.colFg
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
                    }

                    MouseArea {
                        id: okMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.submit()
                    }
                }
            }
        }
    }
}
