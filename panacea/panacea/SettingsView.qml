pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import Quickshell

//
Item {
    id: view

    property var sys
    property int tab: 0

    focus: true

    function visibleGroups() {
        var out = [];
        for (var i = 0; i < groups.length; i++)
            if (groupMatches(groups[i])) out.push(i);
        return out;
    }
    function stepGroup(d) {
        var v = visibleGroups();
        if (!v.length) return;
        var cur = 0;
        for (var i = 0; i < v.length; i++)
            if (groups[v[i]].id === activeGroup.id) cur = i;
        var n = Math.max(0, Math.min(v.length - 1, cur + d));
        if (n !== cur) goGroup(groups[v[n]]);
    }
    function stepPage(d) {
        var pages = groupPages;
        if (!pages.length) return;
        var cur = 0;
        for (var i = 0; i < pages.length; i++)
            if (pages[i].index === tab) cur = i;
        var n = Math.max(0, Math.min(pages.length - 1, cur + d));
        if (n !== cur) go(pages[n].index);
    }

    Keys.onUpPressed:    stepGroup(-1)
    Keys.onDownPressed:  stepGroup(1)
    Keys.onLeftPressed:  stepPage(-1)
    Keys.onRightPressed: stepPage(1)
    Keys.onEscapePressed: view.sys.collapse()

    function focusables(item) {
        var out = [];
        function walk(it) {
            if (!it) return;
            if (it.activeFocusOnTab === true && it.visible && it.enabled !== false)
                out.push(it);
            var kids = it.children;
            if (kids)
                for (var i = 0; i < kids.length; i++) walk(kids[i]);
        }
        walk(item);
        return out;
    }

    function scrollToFocus(it) {
        if (!it) return;
        var p = it.mapToItem(pageCol, 0, 0);
        var top = p.y;
        var bottom = p.y + it.height;
        var min = 0;
        var max = Math.max(0, scroll.contentHeight - scroll.height);
        if (top < scroll.contentY + 12)
            scroll.contentY = Math.max(min, Math.min(max, top - 12));
        else if (bottom > scroll.contentY + scroll.height - 12)
            scroll.contentY = Math.max(min, Math.min(max, bottom - scroll.height + 12));
    }

    function moveFocus(d) {
        var list = focusables(pageLoader.item);
        if (!list.length) return;
        var cur = -1;
        for (var i = 0; i < list.length; i++)
            if (list[i].activeFocus) cur = i;
        var n = cur < 0 ? (d > 0 ? 0 : list.length - 1)
                        : (cur + d + list.length) % list.length;
        list[n].forceActiveFocus();
        scrollToFocus(list[n]);
    }

    Keys.onTabPressed: event => { moveFocus(1); event.accepted = true; }
    Keys.onBacktabPressed: event => { moveFocus(-1); event.accepted = true; }

    implicitWidth: 980
    // Report the active page's own height so the island can grow to fit it.
    // chromeHeight is the arrow row, the tab row, and the two 12px gaps above
    // the scrolling page area; the page itself is measured by pageCol.
    readonly property real chromeHeight: (28 + 12) + (32 + 12)
    implicitHeight: Math.max(320, chromeHeight + pageCol.implicitHeight)

    // Center).
    readonly property var sections: [
        { id: "bar",     title: view.sys.tr("Bar"),              g: 0xF12E1, page: "SetBarIsland.qml",
          sub: view.sys.tr("Where the pill sits, its size, and how it unfolds."),
          keys: "notch island pill bar height width position cpu gpu load temperature" },
        { id: "media",   title: view.sys.tr("Media"),          g: 0xF0387, page: "SetMedia.qml",
          sub: view.sys.tr("The player, cover art, and what the pill shows while playing."),
          keys: "player music cover" },
        { id: "clock",   title: view.sys.tr("Clock"),            g: 0xF0150, page: "SetClock.qml",
          sub: view.sys.tr("Time format, time zone, and the date line."),
          keys: "clock time date timezone" },
        { id: "look",    title: view.sys.tr("Look"),           g: 0xF03D8, page: "SetAppearance.qml",
          sub: view.sys.tr("Widgets, fonts, colours, and desktop effects."),
          keys: "theme nothing font size sounds audio haptics" },
        { id: "weather", title: view.sys.tr("Weather"),        g: 0xF0590, page: "SetWeather.qml",
          sub: view.sys.tr("Provider, location, and units for the weather widget."),
          keys: "weather temperature city openweather api key celsius fahrenheit" },
        { id: "motion",  title: view.sys.tr("Motion"),         g: 0xF15B6, page: "SetMotion.qml",
          sub: view.sys.tr("Animation speed and how the shell moves."),
          keys: "animation speed bounce mascot character eyes cursor" },
        { id: "launch",  title: view.sys.tr("Launcher"),       g: 0xF0349, page: "SetLauncher.qml",
          sub: view.sys.tr("App search and the sources it includes."),
          keys: "launcher launchpad grid folders apps search" },
        { id: "notif",   title: view.sys.tr("Notifications"),  g: 0xF009A, page: "SetNotifications.qml",
          sub: view.sys.tr("How many cards stay on screen, and for how long."),
          keys: "notifications dnd toast" },
        { id: "cc",      title: view.sys.tr("Quick Settings"), g: 0xF062E, page: "SetControlCenter.qml",
          sub: view.sys.tr("Quick Settings tiles and their arrangement."),
          keys: "quick settings tiles layout wifi bluetooth" },
        { id: "lock",    title: view.sys.tr("Lock Screen"),    g: 0xF033E, page: "SetLock.qml",
          sub: view.sys.tr("Lock screen content and idle behaviour."),
          keys: "lock screen blur idle" },
        { id: "ssh",     title: view.sys.tr("Remote Access"),  g: 0xF048B, page: "SetSsh.qml",
          sub: view.sys.tr("The SSH server: off unless the machine config turns it on."),
          keys: "ssh remote access server 22 authorized keys" },
        { id: "installs", title: view.sys.tr("Installs"),      g: 0xF01DA, page: "SetInstalls.qml",
          sub: view.sys.tr("Optional apps you can add or remove."),
          keys: "install apps office games transmission monero bitcoin libreoffice claude" },
        { id: "backup",  title: view.sys.tr("Backup"),         g: 0xF006F, page: "SetBackup.qml",
          sub: view.sys.tr("Mirror your home folder to a drive and restore it."),
          keys: "backup restore rsync drive mirror sync" },
        { id: "iso",     title: view.sys.tr("Image"),          g: 0xF02CA, page: "SetPersonalIso.qml",
          sub: view.sys.tr("Build an installer image with this machine's setup."),
          keys: "iso image own personal settings installer usb remaster" },
        { id: "display", title: view.sys.tr("Display"),        g: 0xF0379, page: "SetDisplay.qml",
          sub: view.sys.tr("Resolution, refresh rate, scale and layout of connected displays."),
          keys: "display monitor resolution refresh scale layout placement detect island" },
        { id: "input",   title: view.sys.tr("Input"),           g: 0xF037D, page: "SetInput.qml",
          sub: view.sys.tr("Mouse speed and acceleration."),
          keys: "mouse keyboard layouts xkb pointer cursor sensitivity speed accel acceleration raw input flat" },
        { id: "bt",      title: view.sys.tr("Bluetooth"),      g: 0xF00AF, page: "SetBluetooth.qml",
          sub: view.sys.tr("Adapter, paired devices, and the pairing window."),
          keys: "bluetooth bt adapter pairing pair unpair forget trust keyboard mouse headset" },
        { id: "power",   title: view.sys.tr("Power"),          g: 0xF0425, page: "SetPower.qml",
          sub: view.sys.tr("Power profile, battery, charging limits and lid behaviour."),
          keys: "power battery charge threshold lid suspend hibernate profile saver performance balanced" },
        { id: "fingerprint", title: view.sys.tr("Fingerprint"), g: 0xF033E, page: "SetFingerprint.qml",
          sub: view.sys.tr("Enroll a finger and use it for login, sudo and admin prompts."),
          keys: "fingerprint fprintd biometric touch reader enroll unlock login sudo" },
        { id: "windows", title: view.sys.tr("Windows"),        g: 0xF0614, page: "SetWindows.qml",
          sub: view.sys.tr("Gaps, borders, corners, opacity, blur and shadows."),
          keys: "windows gaps border size rounding corners opacity blur shadow tearing layout focus resize cursor" },
        { id: "net",     title: view.sys.tr("Networking"),     g: 0xF05A9, page: "SetNetwork.qml",
          sub: view.sys.tr("Wireless networks in range and saved networks."),
          keys: "network networking wifi wireless ssid signal security dns gateway address ip connect disconnect forget" },
        { id: "mullvad", title: "Mullvad", g: 0xF0582, page: "SetMullvad.qml",
          sub: view.sys.tr("Account, location and connection options for the Mullvad daemon."),
          keys: "mullvad vpn account relay location auto-connect lockdown lan wireguard" },
        { id: "update",  title: view.sys.tr("Update"),         g: 0xF0450, page: "SetUpdate.qml",
          sub: view.sys.tr("Check for a newer release and install it."),
          keys: "update upgrade version check release" },
        { id: "system",  title: view.sys.tr("About"),          g: 0xF0493, page: "SetSystem.qml",
          sub: view.sys.tr("Hardware, CPU, memory and temperatures."),
          keys: "about system cpu ram temperature" },
        { id: "kernel",  title: view.sys.tr("Kernel"),         g: 0xF01A0, page: "SetKernel.qml",
          sub: view.sys.tr("The Linux branch updates use: newest 7.x or long-term 6.18."),
          keys: "kernel linux latest lts stable version" }
    ]

    // Each navigation entry contains a few related pages. Page ids stay stable
    // so links from notifications and IPC still open the intended page.
    readonly property var groups: [
        { id: "island", title: view.sys.tr("Island"), g: 0xF12E1, pages: ["bar", "media", "clock"] },
        { id: "appearance", title: view.sys.tr("Appearance"), g: 0xF03D8, pages: ["look", "windows", "motion", "weather"] },
        { id: "controls", title: view.sys.tr("Controls"), g: 0xF062E, pages: ["cc", "launch", "notif"] },
        { id: "devices", title: view.sys.tr("Devices"), g: 0xF0379, pages: ["display", "input", "bt", "power"] },
        { id: "network", title: view.sys.tr("Network"), g: 0xF05A9, pages: ["net", "mullvad"] },
        { id: "security", title: view.sys.tr("Security"), g: 0xF033E, pages: ["lock", "ssh", "fingerprint"] },
        { id: "maintenance", title: view.sys.tr("Maintenance"), g: 0xF0450, pages: ["update", "installs", "backup", "iso"] },
        { id: "system", title: view.sys.tr("System"), g: 0xF0493, pages: ["system", "kernel"] }
    ]

    function sectionAvailable(s) {
        if (s.id === "fingerprint") return Boolean(view.sys && view.sys.hasFingerprint);
        return true;
    }
    function groupForPage(pageId) {
        for (var i = 0; i < groups.length; i++)
            if (groups[i].pages.indexOf(pageId) >= 0) return groups[i];
        return groups[0];
    }
    function pagesForGroup(group) {
        var result = [];
        for (var i = 0; i < group.pages.length; i++)
            for (var j = 0; j < sections.length; j++)
                if (sections[j].id === group.pages[i] && sectionAvailable(sections[j]))
                    result.push({ index: j, title: sections[j].title });
        return result;
    }
    function groupMatches(group) {
        if (!view.query.length) return true;
        if (group.title.toLowerCase().indexOf(view.query.toLowerCase()) >= 0) return true;
        var pages = pagesForGroup(group);
        for (var i = 0; i < pages.length; i++)
            if (view.matches(sections[pages[i].index])) return true;
        return false;
    }
    function goGroup(group) {
        var pages = pagesForGroup(group);
        for (var i = 0; i < pages.length; i++)
            if (view.matches(sections[pages[i].index])) { view.go(pages[i].index); return; }
        if (pages.length) view.go(pages[0].index);
    }

    readonly property var section: sections[Math.max(0, Math.min(sections.length - 1, tab))]
    readonly property var activeGroup: groupForPage(section.id)
    readonly property var groupPages: pagesForGroup(activeGroup)

    function goToSection(id) {
        if (!id) return;
        for (var i = 0; i < view.sections.length; i++) {
            if (view.sections[i].id === id && view.sectionAvailable(view.sections[i])) { view.go(i); break; }
        }
        view.sys.settingsSection = "";
    }
    Component.onCompleted: {
        view.goToSection(view.sys.settingsSection)
        view.forceActiveFocus()
    }
    Connections {
        target: view.sys
        function onSettingsSectionChanged() { view.goToSection(view.sys.settingsSection); }
    }

    property var hist: [0]
    property int histAt: 0
    function go(i) {
        if (i === view.tab) return;
        var h = view.hist.slice(0, view.histAt + 1);
        h.push(i);
        view.hist = h;
        view.histAt = h.length - 1;
        view.tab = i;
        if (view.sys) view.sys.settingsTab = i;
    }
    function back()    { if (canBack)    { view.histAt--; view.tab = view.hist[view.histAt]; if (view.sys) view.sys.settingsTab = view.tab; } }
    function forward() { if (canForward) { view.histAt++; view.tab = view.hist[view.histAt]; if (view.sys) view.sys.settingsTab = view.tab; } }
    readonly property bool canBack:    histAt > 0
    readonly property bool canForward: histAt < hist.length - 1

    property string query: ""
    function matches(s) {
        if (view.query.length === 0) return true;
        var q = view.query.toLowerCase();
        return s.title.toLowerCase().indexOf(q) >= 0 || s.keys.toLowerCase().indexOf(q) >= 0;
    }

    RowLayout {
        anchors.fill: parent
        spacing: 0

        ColumnLayout {
            readonly property real navW: {
                var m = 0;
                for (var i = 0; i < view.groups.length; i++)
                    m = Math.max(m, navMetric.advanceWidth(view.groups[i].title));
                return Math.max(196, Math.min(300, Math.ceil(m * 1.25) + 64));
            }
            FontMetrics {
                id: navMetric
                font.family: view.sys.fontBody
                font.pixelSize: view.sys.fontSize - 1
            }

            Layout.fillWidth: false
            Layout.preferredWidth: navW
            Layout.minimumWidth: navW
            Layout.maximumWidth: navW
            Layout.fillHeight: true
            spacing: 10

            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: 36
                radius: 12
                color: Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b,
                               searchInput.activeFocus ? 0.12 : 0.07)
                Behavior on color { ColorAnimation { duration: view.sys.animFade } }

                Text {
                    id: searchIcon
                    anchors.left: parent.left
                    anchors.leftMargin: 11
                    anchors.verticalCenter: parent.verticalCenter
                    text: String.fromCodePoint(0xF0349)
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
                }

                TextInput {
                    id: searchInput
                    anchors.left: searchIcon.right
                    anchors.leftMargin: 8
                    anchors.right: parent.right
                    anchors.rightMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    color: view.sys.colFg
                    clip: true
                    selectByMouse: true
                    selectionColor: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.4)
                    font { family: view.sys.fontBody; pixelSize: view.sys.fontSize - 2 }
                    onTextChanged: view.query = text
                    onAccepted: {
                        for (var i = 0; i < view.sections.length; i++)
                            if (view.sectionAvailable(view.sections[i]) && view.matches(view.sections[i])) { view.go(i); break; }
                    }
                    Keys.onEscapePressed: { text = ""; focus = false; }

                    Text {
                        anchors.fill: parent
                        verticalAlignment: Text.AlignVCenter
                        visible: searchInput.text.length === 0
                        text: view.sys.tr("Search Settings")
                        color: view.sys.colMuted
                        font: searchInput.font
                    }
                }
            }

            ListView {
                id: nav
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                spacing: 2
                model: view.groups
                boundsBehavior: Flickable.StopAtBounds
                ScrollBar.vertical: SetScroll { sys: view.sys }

                WheelHandler {
                    acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
                    onWheel: event => {
                        var d = event.angleDelta.y !== 0 ? event.angleDelta.y : event.angleDelta.x;
                        var max = Math.max(0, nav.contentHeight - nav.height);
                        nav.contentY = Math.max(0, Math.min(max, nav.contentY - d));
                    }
                }

                delegate: Rectangle {
                    id: navItem
                    required property int index
                    required property var modelData
                    readonly property bool active: view.activeGroup.id === navItem.modelData.id
                    readonly property bool shown: view.groupMatches(navItem.modelData)

                    width: nav.width
                    height: shown ? 42 : 0
                    visible: shown
                    radius: 13
                    color: navItem.active
                           ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.16)
                           : (navMa.containsMouse
                              ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.07)
                              : "transparent")
                    border.width: 1
                    border.color: navItem.activeFocus
                                  ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.85)
                                  : navItem.active
                                  ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.35)
                                  : "transparent"
                    Behavior on color { ColorAnimation { duration: view.sys.animFade } }
                    Behavior on border.color { ColorAnimation { duration: view.sys.animFade } }

                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 7
                        anchors.rightMargin: 10
                        spacing: 10

                        Rectangle {
                            Layout.preferredWidth: 28
                            Layout.preferredHeight: 28
                            radius: 9
                            color: Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.08)

                            Text {
                                anchors.centerIn: parent
                                text: String.fromCodePoint(navItem.modelData.g)
                                color: navItem.active ? view.sys.colOn : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 1 }
                            }
                        }

                        Text {
                            Layout.fillWidth: true
                            text: navItem.modelData.title
                            color: navItem.active ? view.sys.colFg : view.sys.colMuted
                            elide: Text.ElideRight
                            font { family: view.sys.fontBody; pixelSize: view.sys.fontSize - 1 }
                        }
                    }

                    MouseArea {
                        id: navMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.goGroup(navItem.modelData)
                    }
                }
            }
        }

        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.leftMargin: 18
            spacing: 12

            RowLayout {
                Layout.fillWidth: true
                spacing: 8

                Repeater {
                    model: [{ g: 0xF004D, fwd: false }, { g: 0xF0054, fwd: true }]
                    Rectangle {
                        id: navArrow
                        required property var modelData
                        readonly property bool armed: navArrow.modelData.fwd ? view.canForward : view.canBack

                        Layout.preferredWidth: 34
                        Layout.preferredHeight: 28
                        radius: 9
                        opacity: navArrow.armed ? 1 : 0.35
                        color: arrowMa.containsMouse && navArrow.armed
                               ? Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.12)
                               : Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.06)
                        Behavior on color { ColorAnimation { duration: view.sys.animFade } }

                        Text {
                            anchors.centerIn: parent
                            text: String.fromCodePoint(navArrow.modelData.g)
                            color: view.sys.colFg
                            font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                        }

                        MouseArea {
                            id: arrowMa
                            anchors.fill: parent
                            hoverEnabled: true
                            enabled: navArrow.armed
                            cursorShape: Qt.PointingHandCursor
                            onClicked: navArrow.modelData.fwd ? view.forward() : view.back()
                        }
                    }
                }

                Item { Layout.fillWidth: true }
            }

            // Page choices stay close to the content instead of filling the
            // sidebar with one navigation item per small settings page.
            RowLayout {
                Layout.fillWidth: true
                spacing: 6
                Repeater {
                    model: view.groupPages
                    Rectangle {
                        id: pageTab
                        required property var modelData
                        readonly property bool selected: view.tab === modelData.index
                        activeFocusOnTab: true
                        Keys.onReturnPressed: view.go(pageTab.modelData.index)
                        Keys.onEnterPressed: view.go(pageTab.modelData.index)
                        Layout.preferredWidth: Math.max(96, pageTabLabel.implicitWidth + 24)
                        Layout.preferredHeight: 32
                        radius: 10
                        color: pageTab.activeFocus
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.3)
                               : selected ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.18)
                                        : Qt.rgba(view.sys.colFg.r, view.sys.colFg.g, view.sys.colFg.b, 0.06)
                        Text {
                            id: pageTabLabel
                            anchors.centerIn: parent
                            text: pageTab.modelData.title
                            color: pageTab.selected ? view.sys.colFg : view.sys.colMuted
                            font { family: view.sys.fontBody; pixelSize: view.sys.fontSize - 2 }
                        }
                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: view.go(pageTab.modelData.index)
                        }
                    }
                }
                Item { Layout.fillWidth: true }
            }

            Flickable {
                id: scroll
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                contentWidth: width
                contentHeight: pageCol.implicitHeight
                boundsBehavior: Flickable.StopAtBounds
                flickDeceleration: 3000
                ScrollBar.vertical: SetScroll { sys: view.sys }

                WheelHandler {
                    acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
                    onWheel: event => {
                        var d = event.angleDelta.y !== 0 ? event.angleDelta.y : event.angleDelta.x;
                        var max = Math.max(0, scroll.contentHeight - scroll.height);
                        scroll.contentY = Math.max(0, Math.min(max, scroll.contentY - d));
                    }
                }

                ColumnLayout {
                    id: pageCol
                    width: scroll.width - 12
                    spacing: 12

                    SetHeader {
                        sys: view.sys
                        glyph: String.fromCodePoint(view.section.g)
                        title: view.section.title
                        sub: view.section.sub
                    }

                    Loader {
                        id: pageLoader
                        Layout.fillWidth: true

                        function reload() { setSource(view.section.page, { sys: view.sys }); }
                        Component.onCompleted: reload()

                        Connections {
                            target: view
                            function onTabChanged() { pageLoader.reload(); }
                        }
                    }

                    Item { Layout.preferredHeight: 8 }
                }
            }
        }
    }

    onTabChanged: scroll.contentY = 0
}
