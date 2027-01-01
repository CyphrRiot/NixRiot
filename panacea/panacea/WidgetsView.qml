pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import QtQuick.Effects
import Quickshell
import Quickshell.Io

//
Item {
    id: view

    property var sys
    property bool scratchpadActive: false
    property bool scratchpadSyncing: false
    function dismissScratchpad() {
        scratchEdit.focus = false;
        scratchpadActive = false;
        if (saveDebounce.running) {
            saveDebounce.stop();
            if (!scratchMkdir.running) scratchMkdir.running = true;
        }
    }
    function syncScratchpad(t) {
        var s = String(t || "");
        if (scratchEdit.text === s) return;
        view.scratchpadSyncing = true;
        scratchEdit.text = s;
        view.scratchpadSyncing = false;
    }

    readonly property real col: 144
    readonly property real gap: 12
    readonly property real fullW: view.col * 2 + view.gap

    implicitWidth: view.fullW
    implicitHeight: stack.implicitHeight

    readonly property string clockMode: (view.sys && view.sys.cfg && view.sys.cfg.widgetClockMode) || "digital"
    readonly property bool hasWeather: Boolean(view.sys && view.sys.cfg && String(view.sys.cfg.weatherCity || "").trim().length > 0)
    readonly property string rainChance: {
        var f = view.sys ? view.sys.weatherForecastData : null;
        var h = f && f.hourly && f.hourly.length ? f.hourly[0] : null;
        var d = f && f.daily && f.daily.length ? f.daily[0] : null;
        if (h && h.pop !== undefined) return String(h.pop) + "%";
        return d && d.pop !== undefined ? String(d.pop) + "%" : "--%";
    }

    // Material Design Icons codepoints for holiday corner glyphs.
    function easterDate(year) {
        var a = year % 19;
        var b = Math.floor(year / 100);
        var c = year % 100;
        var d = Math.floor(b / 4);
        var e = b % 4;
        var f = Math.floor((b + 8) / 25);
        var g = Math.floor((b - f + 1) / 3);
        var h = (19 * a + b - d - g + 15) % 30;
        var i = Math.floor(c / 4);
        var k = c % 4;
        var l = (32 + 2 * e + 2 * i - h - k) % 7;
        var m = Math.floor((a + 11 * h + 22 * l) / 451);
        return {
            month: Math.floor((h + l - 7 * m + 114) / 31),
            day: ((h + l - 7 * m + 114) % 31) + 1
        };
    }

    readonly property string holidayGlyph: {
        var _ = view.sys && view.sys.dayNum;
        var now = new Date();
        var month = now.getMonth() + 1;
        var day = now.getDate();
        var wd = now.getDay();

        if (month === 1 && day === 1) return String.fromCodePoint(0xF1056);   // party-popper
        if (month === 1 && wd === 1 && day >= 15 && day <= 21) return String.fromCodePoint(0xF05D1);  // scale-balance
        if (month === 2 && day === 14) return String.fromCodePoint(0xF02D1);  // heart
        if (month === 2 && wd === 1 && day >= 15 && day <= 21) return String.fromCodePoint(0xF01A5);  // crown
        if (month === 2 && wd === 0 && day >= 8 && day <= 14) return String.fromCodePoint(0xF025D);   // football
        if (month === 3 && day === 17) return String.fromCodePoint(0xF0816);  // clover
        if (month === 4 && day === 1) return String.fromCodePoint(0xF0C78);   // emoticon-wink
        if (month === 4 && day === 22) return String.fromCodePoint(0xF032A);  // leaf
        if (month === 5 && day === 5) return String.fromCodePoint(0xF0762);   // taco
        if (month === 5 && wd === 0 && day >= 8 && day <= 14) return String.fromCodePoint(0xF024A);  // flower
        if (month === 5 && wd === 1 && day >= 25) return String.fromCodePoint(0xF0D08);              // flower-poppy
        if (month === 6 && wd === 0 && day >= 15 && day <= 21) return String.fromCodePoint(0xF0519); // tie
        if (month === 6 && day === 19) return String.fromCodePoint(0xF023B);  // flag
        if (month === 7 && day === 4) return String.fromCodePoint(0xF0E30);   // firework
        if (month === 9 && wd === 1 && day >= 1 && day <= 7) return String.fromCodePoint(0xF096F);   // hard-hat
        if (month === 10 && wd === 1 && day >= 8 && day <= 14) return String.fromCodePoint(0xF06D3); // feather
        if (month === 10 && day === 31) return String.fromCodePoint(0xF0BBF); // pumpkin
        if (month === 11 && wd === 2 && day >= 2 && day <= 8) return String.fromCodePoint(0xF0A1F);  // vote
        if (month === 11 && day === 11) return String.fromCodePoint(0xF0D08); // flower-poppy
        if (month === 11 && wd === 4 && day >= 22 && day <= 28) return String.fromCodePoint(0xF171B); // turkey
        if (month === 12 && day === 24) return String.fromCodePoint(0xF010A); // candycane
        if (month === 12 && day === 25) return String.fromCodePoint(0xF0E44); // gift
        if (month === 12 && day === 31) return String.fromCodePoint(0xF0356); // glass-cocktail

        var easter = easterDate(now.getFullYear());
        if (month === easter.month && day === easter.day) return String.fromCodePoint(0xF0907); // rabbit
        return "";
    }

    readonly property bool is12: view.sys && view.sys.cfg ? Boolean(view.sys.cfg.clock12) : false

    readonly property int curHour: (view.sys && view.sys.timeHour !== undefined) ? view.sys.timeHour : (new Date()).getHours()
    readonly property int curMin: (view.sys && view.sys.timeMinute !== undefined) ? view.sys.timeMinute : (new Date()).getMinutes()
    readonly property int curMonth: { var _ = (view.sys && view.sys.dayNum); return (new Date()).getMonth(); }

    readonly property int curDayOfYear: {
        var _ = (view.sys && view.sys.dayNum);
        var now = new Date();
        var start = new Date(now.getFullYear(), 0, 1);
        return Math.floor((now - start) / (1000 * 60 * 60 * 24));
    }
    readonly property int totalDaysInYear: {
        var _ = (view.sys && view.sys.dayNum);
        var now = new Date();
        var start = new Date(now.getFullYear(), 0, 1);
        var end = new Date(now.getFullYear() + 1, 0, 1);
        return Math.max(1, Math.round((end - start) / (1000 * 60 * 60 * 24)));
    }

    readonly property int dayPct: Math.min(100, Math.max(0, Math.floor((curHour * 60 + curMin) / 1440 * 100)))
    readonly property int yearPct: Math.min(100, Math.max(0, Math.floor(curDayOfYear / totalDaysInYear * 100)))

    readonly property int remainDayMins: Math.max(0, 1440 - (curHour * 60 + curMin))
    readonly property string remainDayText: Math.floor(remainDayMins / 60) + "h " + (remainDayMins % 60) + "m"
    readonly property int remainYearDays: Math.max(0, totalDaysInYear - curDayOfYear)

    property real pulseOpacity: 1.0
    SequentialAnimation on pulseOpacity {
        loops: Animation.Infinite
        running: view.visible
        NumberAnimation { to: 0.30; duration: 750; easing.type: Easing.InOutQuad }
        NumberAnimation { to: 1.0; duration: 750; easing.type: Easing.InOutQuad }
    }

    component Card: Rectangle {
        id: card
        property bool hover: false

        readonly property color fill: view.sys ? view.sys.colBg : "#000000"

        radius: 22
        color: card.fill
        border.width: 1
        border.color: view.sys ? view.sys.colPillBorder : Qt.rgba(1, 1, 1, 0.16)

        Rectangle {
            anchors.fill: parent
            radius: card.radius
            opacity: card.hover ? 0.30 : 0.0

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
    }

    component Num: Item {
        id: num
        property string value: ""
        property real size: 14
        property real gapRatio: 0.22
        property color color: view.sys ? view.sys.colFg : "#ffffff"

        implicitWidth:  dots.implicitWidth
        implicitHeight: dots.implicitHeight

        DotText {
            id: dots
            value: num.value
            size: num.size
            gapRatio: num.gapRatio
            color: num.color
        }
    }

    component WIcon: Item {
        id: wico
        property real size: 20
        property color color: view.sys ? view.sys.colFg : "#ffffff"
        readonly property string glyph: {
            var k = String(view.sys ? view.sys.weatherIcon : "").slice(0, 2);
            return String.fromCodePoint(
                  k === "01" ? 0xF05A8
                : k === "02" ? 0xF0595
                : (k === "03" || k === "04") ? 0xF0590
                : (k === "09" || k === "10") ? 0xF0597
                : k === "11" ? 0xF0593
                : k === "13" ? 0xF0598
                : k === "50" ? 0xF0591
                             : 0xF0590);
        }

        implicitWidth: wText.implicitWidth
        implicitHeight: wText.implicitHeight

        Text {
            id: wText
            text: wico.glyph
            color: wico.color
            font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: wico.size }
        }
    }

    component Caption: Text {
        color: view.sys ? view.sys.colMuted : "#888888"
        elide: Text.ElideRight
        font {
            family: view.sys ? view.sys.fontFam : "sans-serif"
            pixelSize: 9
            capitalization: Font.AllUppercase
            letterSpacing: 1.1
        }
    }

    ColumnLayout {
        id: stack
        width: view.fullW
        spacing: view.gap

        RowLayout {
            Layout.preferredWidth: view.fullW
            spacing: view.gap

            Card {
                id: dateCard
                Layout.preferredWidth: view.col
                Layout.preferredHeight: 140
                hover: dateMa.containsMouse
                Behavior on color { ColorAnimation { duration: 120 } }
                Behavior on border.color { ColorAnimation { duration: 120 } }

                Num {
                    anchors.centerIn: parent
                    value: view.sys ? view.sys.dayNum : ""
                    size: 34
                    gapRatio: 0.14
                    color: view.sys ? view.sys.colFg : "#ffffff"
                }

                Text {
                    anchors.left: parent.left
                    anchors.top: parent.top
                    anchors.leftMargin: 14
                    anchors.topMargin: 10
                    visible: view.holidayGlyph.length > 0
                    text: view.holidayGlyph
                    color: view.sys ? view.sys.colFg : "#ffffff"
                    font { family: "Material Design Icons"; pixelSize: 22 }
                }

                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.top: parent.top
                    anchors.topMargin: 13
                    text: view.sys ? view.sys.dayLong : ""
                    color: view.sys ? view.sys.colMuted : "#888888"
                    font {
                        family: view.sys ? view.sys.fontFam : "sans-serif"
                        pixelSize: 13
                        bold: true
                    }
                }

                Caption {
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.bottom: parent.bottom
                    anchors.bottomMargin: 13
                    width: parent.width - 32
                    horizontalAlignment: Text.AlignHCenter
                    color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.85) : "#dddddd"
                    text: view.sys ? view.sys.monthText : ""
                }

                MouseArea {
                    id: dateMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                }
            }

            Card {
                id: clockCard
                Layout.preferredWidth: view.col
                Layout.preferredHeight: 140
                hover: clockMa.containsMouse
                Behavior on color { ColorAnimation { duration: 120 } }
                Behavior on border.color { ColorAnimation { duration: 120 } }

                Item {
                    anchors.fill: parent
                    visible: view.clockMode === "analog"

                    Canvas {
                        id: clockCanvas
                        anchors.fill: parent

                        Connections {
                            target: view.sys
                            function onTimeSecondChanged() { clockCanvas.requestPaint(); }
                            function onTimeTextChanged() { clockCanvas.requestPaint(); }
                            function onTimeHourChanged() { clockCanvas.requestPaint(); }
                        }

                        Connections {
                            target: view
                            function onIs12Changed() { clockCanvas.requestPaint(); }
                        }

                        Timer {
                            interval: 1000
                            running: view.visible && view.clockMode === "analog"
                            repeat: true
                            triggeredOnStart: true
                            onTriggered: clockCanvas.requestPaint()
                        }

                        onPaint: {
                            var ctx = getContext("2d");
                            ctx.reset();
                            var cx = width / 2;
                            var cy = height / 2;
                            var r = Math.min(cx, cy) - 16;

                            var is12 = view.is12;

                            if (is12) {
                                for (var i = 0; i < 12; i++) {
                                    var ang = i * (Math.PI / 6) - Math.PI / 2;
                                    var x = cx + Math.cos(ang) * r;
                                    var y = cy + Math.sin(ang) * r;
                                    ctx.beginPath();
                                    if (i % 3 === 0) {
                                        ctx.arc(x, y, 2.0, 0, Math.PI * 2);
                                        ctx.fillStyle = "#ffffff";
                                    } else {
                                        ctx.arc(x, y, 1.3, 0, Math.PI * 2);
                                        ctx.fillStyle = "rgba(255, 255, 255, 0.35)";
                                    }
                                    ctx.fill();
                                }
                            } else {
                                for (var j = 0; j < 24; j++) {
                                    var ang24 = j * (Math.PI / 12) - Math.PI / 2;
                                    var x24 = cx + Math.cos(ang24) * r;
                                    var y24 = cy + Math.sin(ang24) * r;
                                    ctx.beginPath();
                                    if (j % 6 === 0) {
                                        ctx.arc(x24, y24, 2.0, 0, Math.PI * 2);
                                        ctx.fillStyle = "#ffffff";
                                    } else if (j % 2 === 0) {
                                        ctx.arc(x24, y24, 1.4, 0, Math.PI * 2);
                                        ctx.fillStyle = "rgba(255, 255, 255, 0.50)";
                                    } else {
                                        ctx.arc(x24, y24, 1.0, 0, Math.PI * 2);
                                        ctx.fillStyle = "rgba(255, 255, 255, 0.25)";
                                    }
                                    ctx.fill();
                                }
                            }

                            var h = (view.sys && view.sys.timeHour !== undefined) ? view.sys.timeHour : (new Date()).getHours();
                            var m = (view.sys && view.sys.timeMinute !== undefined) ? view.sys.timeMinute : (new Date()).getMinutes();
                            var s = (view.sys && view.sys.timeSecond !== undefined) ? view.sys.timeSecond : (new Date()).getSeconds();

                            var hAng = is12
                                ? (((h % 12) + m / 60 + s / 3600) * (Math.PI / 6) - Math.PI / 2)
                                : ((h + m / 60 + s / 3600) * (Math.PI / 12) - Math.PI / 2);

                            ctx.beginPath();
                            ctx.lineWidth = 3.6;
                            ctx.lineCap = "round";
                            ctx.strokeStyle = "#ffffff";
                            ctx.moveTo(cx + Math.cos(hAng) * 3, cy + Math.sin(hAng) * 3);
                            ctx.lineTo(cx + Math.cos(hAng) * (r * 0.50), cy + Math.sin(hAng) * (r * 0.50));
                            ctx.stroke();

                            var mAng = (m + s / 60) * (Math.PI / 30) - Math.PI / 2;
                            ctx.beginPath();
                            ctx.lineWidth = 2.0;
                            ctx.lineCap = "round";
                            ctx.strokeStyle = "rgba(255, 255, 255, 0.95)";
                            ctx.moveTo(cx + Math.cos(mAng) * 3, cy + Math.sin(mAng) * 3);
                            ctx.lineTo(cx + Math.cos(mAng) * (r * 0.78), cy + Math.sin(mAng) * (r * 0.78));
                            ctx.stroke();

                            var sAng = s * (Math.PI / 30) - Math.PI / 2;
                            ctx.beginPath();
                            ctx.lineWidth = 1.2;
                            ctx.lineCap = "round";
                            ctx.strokeStyle = view.sys ? String(view.sys.colCrit) : "#d71921";
                            ctx.moveTo(cx - Math.cos(sAng) * (r * 0.18), cy - Math.sin(sAng) * (r * 0.18));
                            ctx.lineTo(cx + Math.cos(sAng) * (r * 0.82), cy + Math.sin(sAng) * (r * 0.82));
                            ctx.stroke();

                            ctx.beginPath();
                            ctx.arc(cx, cy, 3.8, 0, Math.PI * 2);
                            ctx.fillStyle = "#141414";
                            ctx.fill();
                            ctx.lineWidth = 1.0;
                            ctx.strokeStyle = "rgba(255, 255, 255, 0.25)";
                            ctx.stroke();

                            ctx.beginPath();
                            ctx.arc(cx, cy, 1.8, 0, Math.PI * 2);
                            ctx.fillStyle = view.sys ? String(view.sys.colCrit) : "#d71921";
                            ctx.fill();
                        }
                    }
                }

                Caption {
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.top: parent.top
                    anchors.topMargin: 13
                    visible: view.clockMode !== "analog"
                    text: view.sys && view.sys.installedVersion ? "NIXRIOT v" + view.sys.installedVersion : "NIXRIOT"
                    color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.4) : "#666666"
                }

                Num {
                    anchors.centerIn: parent
                    visible: view.clockMode !== "analog"
                    value: {
                        if (!view.sys) return "";
                        if (view.is12) {
                            var h = view.sys.timeHour % 12;
                            if (h === 0) h = 12;
                            return h + ":" + ("0" + view.sys.timeMinute).slice(-2);
                        }
                        return view.sys.timeText;
                    }
                    size: 34
                    gapRatio: 0.14
                    color: view.sys ? view.sys.colFg : "#ffffff"
                }

                Caption {
                    anchors.horizontalCenter: parent.horizontalCenter
                    anchors.bottom: parent.bottom
                    anchors.bottomMargin: 13
                    width: parent.width - 32
                    horizontalAlignment: Text.AlignHCenter
                    visible: view.clockMode !== "analog"
                    text: {
                        if (view.is12)
                            return (view.sys.timeHour >= 12 ? "PM" : "AM")
                                + (view.sys && view.sys.clockSeconds ? " · " + view.sys.timeSecond : "");
                        return view.sys && view.sys.clockSeconds ? view.sys.timeSecond : "LOCAL";
                    }
                    color: view.sys ? view.sys.colMuted : "#888888"
                    font.pixelSize: 11
                }

                MouseArea {
                    id: clockMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        if (view.sys && view.sys.cfg) {
                            view.sys.cfg.widgetClockMode = (view.clockMode === "analog" ? "digital" : "analog");
                            view.sys.saveCfg();
                        }
                    }
                }
            }
        }

        Card {
            id: weatherCard
            visible: view.hasWeather
            Layout.preferredWidth: view.fullW
            Layout.preferredHeight: 116
            hover: weatherMa.containsMouse
            Behavior on color { ColorAnimation { duration: 120 } }
            Behavior on border.color { ColorAnimation { duration: 120 } }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 14
                anchors.bottomMargin: 18
                spacing: 8

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 0

                    Item {
                        Layout.fillWidth: true
                        Layout.preferredHeight: 40

                        RowLayout {
                            anchors.centerIn: parent
                            anchors.verticalCenterOffset: 3
                            spacing: 1

                            Num {
                                value: (view.sys && view.sys.weatherReady) ? view.sys.weatherTemp : "--"
                                size: 34
                                gapRatio: 0.14
                                color: view.sys ? view.sys.colFg : "#ffffff"
                            }

                            Text {
                                Layout.alignment: Qt.AlignTop
                                Layout.topMargin: -6
                                text: "°"
                                color: view.sys ? view.sys.colFg : "#ffffff"
                                font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 28 }
                            }
                        }
                    }

                    Item {
                        Layout.fillWidth: true
                        Layout.preferredHeight: 40

                        RowLayout {
                            anchors.centerIn: parent
                            spacing: 6

                            WIcon {
                                size: 36
                                color: view.sys ? view.sys.colFg : "#ffffff"
                            }

                            Text {
                                Layout.maximumWidth: 94
                                text: (view.sys && view.sys.weatherReady) ? view.sys.weatherDesc : "—"
                                color: view.sys ? view.sys.colFg : "#ffffff"
                                elide: Text.ElideRight
                                font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 12 }
                            }
                        }
                    }
                }

                Item { Layout.fillHeight: true }

                Item {
                    Layout.fillWidth: true
                    Layout.preferredHeight: 28

                    ColumnLayout {
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.horizontalCenterOffset: -parent.width / 4
                        anchors.verticalCenter: parent.verticalCenter
                        width: parent.width / 2 - 12
                        spacing: 1

                        RowLayout {
                            Layout.alignment: Qt.AlignHCenter
                            spacing: 4
                            visible: view.sys && view.sys.weatherReady

                            Caption {
                                text: view.sys ? view.sys.tr("Feels like") : ""
                                elide: Text.ElideRight
                                font.pixelSize: 8
                            }

                            Caption {
                                text: view.sys ? view.sys.weatherFeels + "°" : ""
                                color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.75) : "#ffffff"
                                font.pixelSize: 8
                            }
                        }

                        Caption {
                            Layout.fillWidth: true
                            horizontalAlignment: Text.AlignHCenter
                            text: (view.sys && view.sys.weatherReady)
                                  ? view.sys.weatherPlace : (view.sys ? view.sys.tr("No data") : "--")
                            elide: Text.ElideRight
                            font.pixelSize: 10
                        }
                    }

                    RowLayout {
                        anchors.right: parent.right
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 14

                        ColumnLayout {
                            spacing: 0
                            Text {
                                Layout.alignment: Qt.AlignHCenter
                                text: (view.sys && view.sys.weatherReady) ? (view.sys.weatherHumidity + "%") : "--"
                                color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.75) : "#ffffff"
                                font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 11 }
                            }
                            Caption {
                                Layout.alignment: Qt.AlignHCenter
                                text: view.sys ? view.sys.tr("Humidity") : "HUMIDITY"
                                font.pixelSize: 7
                            }
                        }

                        ColumnLayout {
                            spacing: 0
                            Text {
                                Layout.alignment: Qt.AlignHCenter
                                text: (view.sys && view.sys.weatherReady) ? String(view.sys.weatherWind) : "--"
                                color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.75) : "#ffffff"
                                font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 11 }
                            }
                            Caption {
                                Layout.alignment: Qt.AlignHCenter
                                text: (view.sys ? view.sys.tr("Wind") : "WIND") + " " + (view.sys ? view.sys.weatherWindUnit : "")
                                font.pixelSize: 7
                            }
                        }

                        ColumnLayout {
                            spacing: 0
                            Text {
                                Layout.alignment: Qt.AlignHCenter
                                text: view.rainChance
                                color: view.sys ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.75) : "#ffffff"
                                font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 11 }
                            }
                            Caption {
                                Layout.alignment: Qt.AlignHCenter
                                text: view.sys ? view.sys.tr("Rain") : "RAIN"
                                font.pixelSize: 7
                            }
                        }
                    }
                }
            }

            MouseArea {
                id: weatherMa
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: { if (view.sys) view.sys.openWeatherDetails(); }
            }
        }

        AlarmWidget {
            Layout.preferredWidth: view.fullW
            Layout.preferredHeight: implicitHeight
            visible: view.sys && view.sys.cfg && view.sys.cfg.featWidgets
            sys: view.sys
        }

        Card {
            id: progressCard
            visible: !view.sys || !view.sys.cfg || view.sys.cfg.featPomodoro !== false
            Layout.preferredWidth: view.fullW
            Layout.preferredHeight: 72
            hover: progMa.containsMouse
            Behavior on color { ColorAnimation { duration: 120 } }
            Behavior on border.color { ColorAnimation { duration: 120 } }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 14
                anchors.topMargin: 10
                anchors.bottomMargin: 10
                spacing: 8

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 8

                    Image {
                        source: "assets/tomato.svg"
                        sourceSize.width: 18
                        sourceSize.height: 18
                        Layout.alignment: Qt.AlignVCenter
                        opacity: view.sys.pomoRunning ? 1.0 : 0.85
                    }

                    Caption {
                        Layout.fillWidth: true
                        text: view.sys.pomoLabel
                        font.bold: true
                        font.pixelSize: 9
                        font.letterSpacing: 1.2
                        color: view.sys.colMuted
                    }

                    Num {
                        value: view.sys.pomoClock
                        size: 13
                        gapRatio: 0.15
                        color: view.sys.pomoMode === "break" ? view.sys.colOk : view.sys.colFg
                    }
                }

                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: 6
                    radius: 3
                    color: Qt.rgba(1, 1, 1, 0.12)

                    Rectangle {
                        height: parent.height
                        radius: parent.radius
                        width: parent.width * view.sys.pomoFrac
                        color: view.sys.pomoMode === "break" ? view.sys.colOk : view.sys.colOn
                        Behavior on width { NumberAnimation { duration: 250 } }
                    }
                }

                RowLayout {
                    Layout.fillWidth: true

                    Text {
                        Layout.fillWidth: true
                        text: view.sys.pomoHint
                        color: view.sys.colMuted
                        elide: Text.ElideRight
                        font { family: view.sys.fontFam; pixelSize: 10 }
                    }

                    Caption {
                        text: view.sys.pomoWorkMin + "/" + view.sys.pomoBreakMin
                        font.pixelSize: 8
                        color: Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.4)
                    }
                }
            }

            MouseArea {
                id: progMa
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                acceptedButtons: Qt.LeftButton | Qt.RightButton
                onClicked: mouse => {
                    if (mouse.button === Qt.RightButton) view.sys.pomoReset();
                    else clickDelay.restart();
                }
                onDoubleClicked: {
                    clickDelay.stop();
                    view.sys.pomoReset();
                }
            }

            Timer {
                id: clickDelay
                interval: 250
                onTriggered: view.sys.pomoToggle()
            }
        }

        MusicWidget {
            Layout.preferredWidth: view.fullW
            Layout.preferredHeight: implicitHeight
            visible: view.sys && view.sys.cfg && view.sys.cfg.widgetMusic !== false
                     && view.sys.mediaActive
            sys: view.sys
        }

        Card {
            id: scratchCard
            visible: (view.sys && view.sys.cfg && view.sys.cfg.widgetScratchpad !== false)
            Layout.preferredWidth: view.fullW
            Layout.preferredHeight: Math.max(140, Math.min(360,
                (scratchEdit ? scratchEdit.implicitHeight : 0) + 50))
            hover: scratchMa.containsMouse || view.scratchpadActive
            Behavior on color { ColorAnimation { duration: 120 } }
            Behavior on border.color { ColorAnimation { duration: 120 } }

            readonly property string dataDir:
                (Quickshell.env("XDG_DATA_HOME") || (Quickshell.env("HOME") + "/.local/share")) + "/panacea"
            readonly property string dataPath: dataDir + "/scratchpad.txt"

            Process {
                id: scratchMkdir
                command: ["mkdir", "-p", scratchCard.dataDir]
                onExited: (code, status) => {
                    if (code === 0) scratchFile.setText(scratchEdit.text);
                    else console.warn("ScratchPad: cannot create notes directory")
                }
            }

            FileView {
                id: scratchFile
                path: scratchCard.dataPath
                printErrors: false
                watchChanges: true
                onFileChanged: if (!scratchEdit.activeFocus) reload()
                onLoaded: {
                    var t = text();
                    if (t !== scratchEdit.text && !scratchEdit.activeFocus) {
                        scratchEdit.text = t;
                    }
                }
            }

            Timer {
                id: saveDebounce
                interval: 350
                repeat: false
                onTriggered: {
                    if (!scratchMkdir.running) scratchMkdir.running = true;
                }
            }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 12
                spacing: 6

                RowLayout {
                    Layout.fillWidth: true
                    Layout.minimumHeight: 20
                    Layout.preferredHeight: 20
                    Layout.maximumHeight: 20
                    spacing: 6

                    Rectangle {
                        width: 6; height: 6; radius: 3
                        color: view.scratchpadActive ? (view.sys ? view.sys.colCrit : "#d71921")
                                                     : (view.sys ? Qt.rgba(view.sys.colMuted.r, view.sys.colMuted.g, view.sys.colMuted.b, 0.4) : "#555555")
                        Behavior on color { ColorAnimation { duration: 200 } }
                    }

                    Caption {
                        text: "SCRATCHPAD"
                        font.bold: true
                        font.pixelSize: 8
                        font.letterSpacing: 1.1
                    }

                    Item { Layout.fillWidth: true }

                    Text {
                        visible: scratchEdit.text.length > 0
                        text: "󰆏"
                        color: copyMa.containsMouse ? (view.sys ? view.sys.colFg : "#ffffff") : (view.sys ? view.sys.colMuted : "#888888")
                        font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 11 }
                        MouseArea {
                            id: copyMa
                            anchors.fill: parent
                            anchors.margins: -4
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                if (view.sys) {
                                    view.sys.runDetached(["sh", "-c", "printf '%s' \"$1\" | wl-copy", "_", scratchEdit.text]);
                                    view.sys.playSound("screenshot");
                                }
                            }
                        }
                    }

                    Text {
                        visible: scratchEdit.text.length > 0
                        text: "×"
                        color: clearMa.containsMouse ? (view.sys ? view.sys.colCrit : "#d71921") : (view.sys ? view.sys.colMuted : "#888888")
                        font { family: view.sys ? view.sys.fontFam : "sans-serif"; pixelSize: 13; bold: true }
                        MouseArea {
                            id: clearMa
                            anchors.fill: parent
                            anchors.margins: -4
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                scratchEdit.text = "";
                                saveDebounce.restart();
                            }
                        }
                    }

                    Caption {
                        text: scratchEdit.text.length + " " + (view.sys ? view.sys.tr("chars") : "chars")
                        font.pixelSize: 8
                    }
                }

                Item {
                    Layout.fillWidth: true
                    Layout.fillHeight: true

                    TapHandler {
                        acceptedButtons: Qt.LeftButton
                        onPressedChanged: {
                            if (pressed) {
                                view.scratchpadActive = true;
                                Qt.callLater(function() { scratchEdit.forceActiveFocus(); });
                            }
                        }
                    }

                    Flickable {
                        id: flick
                        anchors.fill: parent
                        contentWidth: width
                        contentHeight: scratchEdit.implicitHeight
                        clip: true

                        TextEdit {
                            id: scratchEdit
                            width: flick.width
                            height: Math.max(flick.height, implicitHeight)
                            wrapMode: TextEdit.Wrap
                            textFormat: TextEdit.PlainText
                            selectByMouse: true
                            selectionColor: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.4)
                            selectedTextColor: "#ffffff"
                            color: view.sys ? view.sys.colFg : "#ffffff"
                            font {
                                family: view.sys ? view.sys.fontFam : "monospace"
                                pixelSize: 11
                            }

                            onActiveFocusChanged: {
                                view.scratchpadActive = activeFocus;
                            }

                            onTextChanged: {
                                if (!view.scratchpadSyncing) saveDebounce.restart();
                            }

                            Keys.onEscapePressed: {
                                view.dismissScratchpad();
                            }
                        }
                    }

                    Text {
                        anchors.left: parent.left
                        anchors.top: parent.top
                        text: view.sys ? view.sys.tr("Super+S or click to type") : "Super+S or click to type"
                        color: view.sys ? Qt.rgba(view.sys.colMuted.r, view.sys.colMuted.g, view.sys.colMuted.b, 0.6) : "#666666"
                        visible: scratchEdit.text.length === 0 && !scratchEdit.activeFocus
                        font {
                            family: view.sys ? view.sys.fontFam : "sans-serif"
                            pixelSize: 11
                        }
                    }

                    MouseArea {
                        id: editClickArea
                        anchors.fill: parent
                        z: -1
                        cursorShape: Qt.IBeamCursor
                        onClicked: {
                            scratchEdit.forceActiveFocus();
                        }
                    }
                }
            }

            MouseArea {
                id: scratchMa
                anchors.fill: parent
                hoverEnabled: true
                z: -2
                cursorShape: Qt.IBeamCursor
                onClicked: {
                    scratchEdit.forceActiveFocus();
                }
            }
        }
    }
}
