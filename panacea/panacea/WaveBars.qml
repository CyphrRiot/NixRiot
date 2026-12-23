pragma ComponentBehavior: Bound
import QtQuick

//
//
Item {
    id: wave

    property color barColor: "#ffffff"
    property bool  active: true
    property int   barCount: 7
    property real  gap: 2
    property string style: "bars"
    property real cellHeight: 3
    property real cellGap: 1
    readonly property int maxCells: Math.max(1,
        Math.floor((wave.height + wave.cellGap) / (wave.cellHeight + wave.cellGap)))

    property var levels: []

    onActiveChanged: active ? CavaSource.acquire() : CavaSource.release()
    Component.onDestruction: if (active) CavaSource.release()

    function resample(src) {
        var n = src.length;
        if (n === 0) return;
        var a = [];
        for (var i = 0; i < wave.barCount; i++) {
            var from = Math.floor(i * n / wave.barCount);
            var to   = Math.max(from + 1, Math.floor((i + 1) * n / wave.barCount));
            var sum = 0;
            for (var j = from; j < to; j++) sum += src[j];
            a.push(sum / (to - from));
        }
        wave.levels = a;
    }

    Connections {
        target: CavaSource
        enabled: wave.active && CavaSource.hasCava
        function onLevelsChanged() { wave.resample(CavaSource.levels); }
    }

    Component.onCompleted: {
        var a = [];
        for (var i = 0; i < barCount; i++) a.push(0.2);
        levels = a;
        if (active) CavaSource.acquire();
        if (CavaSource.hasCava) resample(CavaSource.levels);
    }

    Timer {
        interval: 33
        running: wave.active && !CavaSource.hasCava
        repeat: true
        onTriggered: {
            var a = [];
            var t = Date.now() / 260;
            for (var i = 0; i < wave.barCount; i++) {
                var v = 0.45 + 0.34 * Math.sin(t + i * 0.85)
                             + 0.18 * Math.sin(t * 1.7 + i * 1.9);
                a.push(Math.max(0.08, Math.min(1, v)));
            }
            wave.levels = a;
        }
    }

    Timer {
        interval: 33
        running: !wave.active
        repeat: true
        onTriggered: {
            var a = [];
            var changed = false;
            for (var i = 0; i < wave.levels.length; i++) {
                var v = Math.max(0.08, wave.levels[i] * 0.92);
                if (Math.abs(v - wave.levels[i]) > 0.001) changed = true;
                a.push(v);
            }
            if (changed) wave.levels = a;
        }
    }

    readonly property real barWidth: Math.max(1, Math.floor((wave.width - wave.gap * (wave.barCount - 1)) / wave.barCount))

    Row {
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.verticalCenter: parent.verticalCenter
        width: wave.barCount * wave.barWidth + wave.gap * (wave.barCount - 1)
        height: wave.height
        spacing: wave.gap

        Repeater {
            model: wave.barCount

            Item {
                id: bar
                required property int index
                readonly property real lvl: Math.min(1, Math.max(0, wave.levels[index] || 0.06))
                readonly property int lit: Math.min(wave.maxCells, Math.round(bar.lvl * wave.maxCells))

                width: wave.barWidth
                height: wave.height

                Rectangle {
                    visible: wave.style !== "led"
                    width: parent.width
                    radius: width / 2
                    color: wave.barColor
                    opacity: 0.55 + 0.45 * height / Math.max(1, wave.height)
                    height: Math.max(2, Math.pow(bar.lvl, 0.6) * wave.height)
                    anchors.verticalCenter: parent.verticalCenter

                    Behavior on height {
                        NumberAnimation { duration: 90; easing.type: Easing.OutCubic }
                    }
                    Behavior on opacity {
                        NumberAnimation { duration: 150; easing.type: Easing.OutCubic }
                    }
                }

                Repeater {
                    model: wave.style === "led" ? wave.maxCells : 0

                    Rectangle {
                        required property int index
                        visible: index < bar.lit
                        y: bar.height - (index + 1) * (wave.cellHeight + wave.cellGap) + wave.cellGap
                        width: bar.width
                        height: wave.cellHeight
                        radius: 1
                        color: wave.barColor
                        opacity: index === bar.lit - 1 ? 0.95 : 0.45
                    }
                }
            }
        }
    }
}
