pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls

ColumnLayout {
    id: pick

    property var sys
    property string label: ""
    property var options: []
    property string value: ""
    property bool open: false
    property bool searchable: false
    property string query: ""
    property int visibleRows: 7
    signal picked(string id)

    function idOf(o)   { return (o && o.id !== undefined) ? o.id : o; }
    function textOf(o) { return (o && o.text !== undefined) ? o.text : o; }
    function textFor(id) {
        for (var i = 0; i < pick.options.length; i++)
            if (idOf(pick.options[i]) === id) return textOf(pick.options[i]);
        return id;
    }

    property int cursor: 0

    function optionIndex() {
        for (var i = 0; i < pick.options.length; i++)
            if (idOf(pick.options[i]) === pick.value) return i;
        return 0;
    }
    function step(d) {
        var i = pick.optionIndex() + d;
        if (i < 0 || i >= pick.options.length) return;
        pick.picked(pick.idOf(pick.options[i]));
    }
    function stepCursor(d) {
        if (!pick.open) { pick.open = true; pick.cursor = pick.optionIndex(); return; }
        var n = pick.cursor + d;
        pick.cursor = Math.max(0, Math.min(pick.filteredOptions.length - 1, n));
    }
    function activate() {
        if (!pick.open) { pick.open = true; pick.cursor = pick.optionIndex(); return; }
        if (pick.cursor >= 0 && pick.cursor < pick.filteredOptions.length) {
            pick.picked(pick.idOf(pick.filteredOptions[pick.cursor]));
            pick.open = false;
        }
    }
    readonly property var filteredOptions: {
        if (!pick.searchable || !pick.query.length) return pick.options;
        var q = pick.query.toLowerCase();
        return pick.options.filter(o => String(pick.textOf(o)).toLowerCase().indexOf(q) >= 0
                                        || String(pick.idOf(o)).toLowerCase().indexOf(q) >= 0);
    }
    onOpenChanged: if (!open) { query = ""; searchField.clear(); }

    Layout.fillWidth: true
    spacing: 8

    RowLayout {
        Layout.fillWidth: true
        spacing: 12

        Text {
            Layout.fillWidth: true
            text: pick.label
            color: pick.sys.colFg
            elide: Text.ElideRight
            font { family: pick.sys.fontBody; pixelSize: pick.sys.fontSize - 1 }
        }

        Rectangle {
            id: head
            Layout.preferredWidth: Math.min(260, Math.max(140, curText.implicitWidth + 44))
            Layout.preferredHeight: 30
            radius: 10
            border.width: headMa.activeFocus ? 2 : 0
            border.color: pick.sys.colOn
            color: headMa.containsMouse || pick.open
                   ? Qt.rgba(pick.sys.colFg.r, pick.sys.colFg.g, pick.sys.colFg.b, 0.12)
                   : Qt.rgba(pick.sys.colFg.r, pick.sys.colFg.g, pick.sys.colFg.b, 0.07)
            Behavior on color { ColorAnimation { duration: pick.sys.animFade } }

            Text {
                id: curText
                anchors.left: parent.left
                anchors.leftMargin: 12
                anchors.right: chev.left
                anchors.rightMargin: 6
                anchors.verticalCenter: parent.verticalCenter
                text: pick.textFor(pick.value)
                color: pick.sys.colFg
                elide: Text.ElideRight
                font { family: pick.sys.fontBody; pixelSize: pick.sys.fontSize - 3 }
            }

            Text {
                id: chev
                anchors.right: parent.right
                anchors.rightMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                text: String.fromCodePoint(pick.open ? 0xF0143 : 0xF0140)
                color: pick.sys.colMuted
                font { family: pick.sys.fontFam; pixelSize: pick.sys.fontSize - 2 }
            }

            MouseArea {
                id: headMa
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                activeFocusOnTab: true
                onClicked: pick.open = !pick.open
                Keys.onDownPressed:  pick.stepCursor(1)
                Keys.onUpPressed:    pick.stepCursor(-1)
                Keys.onLeftPressed:  pick.step(-1)
                Keys.onRightPressed: pick.step(1)
                Keys.onReturnPressed: pick.activate()
                Keys.onEnterPressed:  pick.activate()
                Keys.onSpacePressed:  pick.activate()
                Keys.onEscapePressed: pick.open = false
            }
        }
    }

    Rectangle {
        Layout.fillWidth: true
        Layout.preferredHeight: pick.open
            ? Math.min(pick.visibleRows, Math.max(1, pick.filteredOptions.length)) * 28 + 12
              + (pick.searchable ? 38 : 0) : 0
        clip: true
        visible: Layout.preferredHeight > 0
        radius: 12
        color: pick.sys.colBg
        border.width: 1
        border.color: pick.sys.colLine
        Behavior on Layout.preferredHeight {
            NumberAnimation { duration: pick.sys.animFade; easing.type: Easing.OutCubic }
        }

        TextField {
            id: searchField
            visible: pick.searchable
            anchors.top: parent.top
            anchors.left: parent.left
            anchors.right: parent.right
            anchors.margins: 6
            height: 30
            placeholderText: pick.sys.tr("Search language or code")
            onTextEdited: pick.query = text
            color: pick.sys.colFg
            placeholderTextColor: pick.sys.colMuted
            background: null
            font { family: pick.sys.fontBody; pixelSize: pick.sys.fontSize - 3 }
        }

        ListView {
            id: list
            anchors.fill: parent
            anchors.margins: 6
            anchors.topMargin: pick.searchable ? 38 : 6
            clip: true
            model: pick.filteredOptions
            boundsBehavior: Flickable.StopAtBounds
            currentIndex: -1

            delegate: Rectangle {
                id: opt
                required property var modelData
                readonly property string oid: pick.idOf(opt.modelData)

                width: list.width
                height: 28
                radius: 8
                color: pick.value === opt.oid
                       ? Qt.rgba(pick.sys.colOn.r, pick.sys.colOn.g, pick.sys.colOn.b, 0.25)
                       : (pick.open && index === pick.cursor
                          ? Qt.rgba(pick.sys.colOn.r, pick.sys.colOn.g, pick.sys.colOn.b, 0.18)
                          : (optMa.containsMouse
                             ? Qt.rgba(pick.sys.colFg.r, pick.sys.colFg.g, pick.sys.colFg.b, 0.08)
                             : "transparent"))

                Text {
                    anchors.fill: parent
                    anchors.leftMargin: 10
                    anchors.rightMargin: 10
                    verticalAlignment: Text.AlignVCenter
                    text: pick.textOf(opt.modelData)
                    color: pick.value === opt.oid ? pick.sys.colFg : pick.sys.colMuted
                    elide: Text.ElideRight
                    font { family: pick.sys.fontBody; pixelSize: pick.sys.fontSize - 3 }
                }

                MouseArea {
                    id: optMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: { pick.picked(opt.oid); pick.open = false; }
                }
            }
        }
    }
}
