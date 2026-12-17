pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import QtQuick.Effects

// Compact desktop player. Fixed geometry keeps metadata steady during playback.
Rectangle {
    id: card
    property var sys
    readonly property var player: sys ? sys.player : null
    readonly property bool playing: player ? player.isPlaying : false
    readonly property bool hasTrack: player && String(player.trackTitle || "").trim().length > 0
    property real position: 0
    readonly property real duration: player ? Math.max(0, player.length) : 0
    readonly property real progress: duration > 0 ? Math.max(0, Math.min(1, position / duration)) : 0
    readonly property string album: player ? String(player.trackAlbum || "").trim() : ""
    readonly property bool isAlbum: album.length > 0
        && album.toLowerCase() !== String(player.trackTitle || "").trim().toLowerCase()
    readonly property int  platter: 82
    readonly property int  recordSize: Math.round(platter * (isAlbum ? 0.95 : 0.5))
    implicitWidth: 300
    implicitHeight: 180
    radius: 22
    readonly property color fill: card.sys
        ? Qt.rgba(card.sys.colBg.r, card.sys.colBg.g, card.sys.colBg.b, card.sys.cfg.glassAlpha)
        : Qt.rgba(0, 0, 0, 0.93)
    color: card.fill
    border.width: 1
    border.color: card.sys ? card.sys.colPillBorder : Qt.rgba(1, 1, 1, 0.16)

    HoverHandler { id: cardHover }

    Rectangle {
        anchors.fill: parent
        radius: card.radius
        opacity: cardHover.hovered ? 0.30 : 0.12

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
            radius: card.radius - 1
            color: card.fill
        }
    }

    Timer {
        interval: 500; repeat: true
        running: card.visible && card.player !== null
        triggeredOnStart: true
        onTriggered: {
            if (card.player) {
                card.player.positionChanged();
                card.position = card.player.position || 0;
            }
        }
    }
    Connections {
        target: card.player
        ignoreUnknownSignals: true
        function onTrackTitleChanged() { card.position = 0; }
    }
    function time(sec) {
        var n = Math.max(0, Math.floor(sec || 0));
        return Math.floor(n / 60) + ":" + (n % 60 < 10 ? "0" : "") + (n % 60);
    }
    component Action: Rectangle {
        id: button
        property string glyph: ""
        property bool available: false
        property bool primary: false
        signal triggered()
        implicitWidth: primary ? 94 : 80
        implicitHeight: 30
        radius: 10
        color: primary ? (hit.containsMouse ? "#eeeeef" : "#d8d8da")
                       : (hit.containsMouse ? "#3b3b3e" : "#262629")
        opacity: available ? 1 : 0.35
        Text {
            anchors.centerIn: parent
            text: button.glyph
            color: button.primary ? "#19191b" : "#f0f0f0"
            font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 15 }
        }
        MouseArea {
            id: hit
            anchors.fill: parent
            hoverEnabled: true
            enabled: button.available
            cursorShape: Qt.PointingHandCursor
            onClicked: button.triggered()
        }
    }

    Item {
        id: record
        x: 14; y: 39; width: card.platter; height: card.platter
        RotationAnimation on rotation {
            from: 0; to: 360; duration: 12000
            loops: Animation.Infinite
            running: card.visible
            paused: !card.playing
        }
        Rectangle {
            anchors.fill: parent
            radius: width / 2
            color: "#111113"
            border.color: "#3a3a3d"; border.width: 1
            Repeater {
                model: 4
                Rectangle {
                    required property int index
                    anchors.centerIn: parent
                    width: parent.width - 10 - index * 7
                    height: width; radius: width / 2
                    color: "transparent"
                    border.color: Qt.rgba(1, 1, 1, 0.07)
                    border.width: 1
                }
            }
            Rectangle {
                id: label
                anchors.centerIn: parent
                width: card.recordSize
                height: width
                radius: width / 2
                color: "#39393c"
                border.color: "#57575a"; border.width: 1
                Image {
                    id: art
                    anchors.fill: parent; anchors.margins: 2
                    source: card.sys ? card.sys.mediaArt : ""
                    fillMode: Image.PreserveAspectCrop
                    asynchronous: true
                    visible: false; layer.enabled: true
                }
                Item {
                    id: artMask
                    anchors.fill: art
                    visible: false; layer.enabled: true
                    Rectangle { anchors.fill: parent; radius: width / 2; color: "white" }
                }
                MultiEffect {
                    anchors.fill: art
                    source: art; maskEnabled: true; maskSource: artMask
                    visible: art.status === Image.Ready
                }
                Text {
                    anchors.centerIn: parent
                    visible: art.status !== Image.Ready
                    text: "󰝚"; color: "#b0b0b4"
                    font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 22 }
                }
                Rectangle {
                    anchors.centerIn: parent
                    width: 5; height: 5; radius: 2.5
                    color: "#171719"; border.color: "#dedede"; border.width: 1
                }
            }
        }
    }

    Rectangle { x: 16; y: 17; width: 5; height: 5; radius: 3; color: card.playing ? "#e84343" : "#77777b" }
    Text {
        x: 28; y: 12; width: 164; height: 14
        text: card.playing ? "NOW PLAYING" : (card.hasTrack ? "PAUSED" : "MUSIC")
        color: "#a8a8ad"
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 9; bold: true; letterSpacing: 1.2 }
        elide: Text.ElideRight
    }
    Text {
        anchors.right: parent.right; anchors.rightMargin: 16; y: 12
        text: card.isAlbum ? "33⅓ RPM" : "45 RPM"; color: "#66666c"
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 9; letterSpacing: 0.5 }
    }
    Rectangle { x: 15; y: 30; width: card.width - 30; height: 1; color: Qt.rgba(1, 1, 1, 0.08) }
    Text {
        x: 110; y: 40; width: card.width - 126; height: 22
        text: card.hasTrack ? card.player.trackTitle : (card.sys ? card.sys.tr("No media") : "No media")
        color: "#f5f5f5"; elide: Text.ElideRight
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 14; bold: true }
    }
    Text {
        x: 110; y: 63; width: card.width - 126; height: 17
        text: card.hasTrack ? (card.player.trackArtist || "") : (card.sys ? card.sys.tr("Start player") : "Start playing")
        color: "#a1a1a6"; elide: Text.ElideRight
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 10 }
    }
    Rectangle {
        id: progressTrack
        x: 110; y: 91; width: card.width - 126; height: 3; radius: 1.5
        color: "#3a3a3e"
        Rectangle { width: parent.width * card.progress; height: parent.height; radius: 1.5; color: "#e84343" }
    }
    Text {
        x: 110; y: 101; text: card.time(card.position); color: "#99999e"
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 9 }
    }
    Text {
        anchors.right: parent.right; anchors.rightMargin: 16; y: 101
        text: card.time(card.duration); color: "#99999e"
        font { family: card.sys ? card.sys.fontFam : "sans-serif"; pixelSize: 9 }
    }
    RowLayout {
        x: 14; y: 137; width: card.width - 28; height: 30
        spacing: 6
        Action { Layout.fillWidth: true; glyph: "󰒮"; available: card.player && card.player.canGoPrevious; onTriggered: card.player.previous() }
        Action { Layout.fillWidth: true; primary: true; glyph: card.playing ? "󰏤" : "󰐊"; available: card.player && card.player.canTogglePlaying; onTriggered: card.player.togglePlaying() }
        Action { Layout.fillWidth: true; glyph: "󰒭"; available: card.player && card.player.canGoNext; onTriggered: card.player.next() }
    }
}
