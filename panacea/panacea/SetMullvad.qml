import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys
    property var info: ({})
    property var countries: []
    property string country: ""
    property string city: ""
    property string statusText: ""
    property string accountField: ""
    property string accountFull: ""
    property bool accountShown: false
    property bool busy: false
    property bool connecting: false
    property bool reloading: false
    property bool seeded: false
    property string actionOut: ""
    property string actionErr: ""

    Layout.fillWidth: true
    spacing: 12

    readonly property string state: String(info.state || "disconnected")
    readonly property bool connected: state === "connected"
    readonly property bool expired: Boolean(info.expired)
    readonly property var cityOptions: {
        for (var i = 0; i < page.countries.length; i++)
            if (page.countries[i].code === page.country)
                return page.countries[i].cities.map(function (c) { return { id: c.code, text: c.name }; });
        return [];
    }
    readonly property var countryOptions: page.countries.map(function (c) { return { id: c.code, text: c.name }; })

    function refresh() {
        if (!pInfo.running) pInfo.running = true;
    }
    Component.onCompleted: {
        page.refresh();
        pRelays.running = true;
    }

    Process {
        id: pInfo
        command: ["python3", page.sys.scriptDir + "/vpn.py", "mullvad-info"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    var d = JSON.parse(text);
                    page.info = d;
                    if (d && d.state !== "disconnected") page.connecting = false;
                    if (!page.seeded && d && d.available) {
                        page.seeded = true;
                        if (d.country) page.country = String(d.country);
                        if (d.city) page.city = String(d.city);
                    }
                } catch (e) {}
            }
        }
    }
    Process {
        id: pRelays
        command: ["python3", page.sys.scriptDir + "/vpn.py", "mullvad-relays"]
        stdout: StdioCollector {
            onStreamFinished: {
                try { page.countries = (JSON.parse(text).countries) || []; } catch (e) {}
            }
        }
    }
    Process {
        id: pAction
        stdout: StdioCollector { onStreamFinished: page.actionOut = String(text).trim() }
        stderr: StdioCollector { onStreamFinished: page.actionErr = String(text).trim() }
        onExited: (code, status) => {
            page.busy = false;
            page.reloading = false;
            if (code === 0) {
                page.statusText = "";
            } else {
                page.connecting = false;
                var msg = page.actionErr || page.actionOut || page.sys.tr("Mullvad command failed.");
                try { var j = JSON.parse(page.actionOut); if (j && j.error) msg = String(j.error); } catch (e) {}
                page.statusText = msg.split("\n")[0];
            }
            pRelays.running = false;
            pRelays.running = true;
            page.refresh();
        }
    }
    Process {
        id: pAccount
        stdinEnabled: true
        stdout: StdioCollector {
            onStreamFinished: {
                var t = String(text).trim();
                if (t.length > 0) page.statusText = t.split("\n")[0];
            }
        }
        onExited: (code, status) => {
            page.busy = false;
            page.accountField = "";
            if (code === 0) {
                page.statusText = page.sys.tr("Account updated.");
            } else if (page.statusText.length === 0) {
                page.statusText = page.sys.tr("Account command failed.");
            }
            page.refresh();
        }
    }

    Process {
        id: pReveal
        command: ["python3", page.sys.scriptDir + "/vpn.py", "mullvad-account"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    page.accountFull = String(JSON.parse(text).account || "");
                    page.accountShown = page.accountFull.length > 0;
                    if (page.accountShown) revealTimer.restart();
                } catch (e) {}
            }
        }
    }
    Timer {
        id: revealTimer
        interval: 15000
        onTriggered: { page.accountShown = false; page.accountFull = ""; }
    }

    function runCommand(cmd, msg) {
        if (page.busy) return;
        page.busy = true;
        page.actionOut = "";
        page.actionErr = "";
        if (msg) page.statusText = msg;
        pAction.command = cmd;
        pAction.running = false;
        pAction.running = true;
    }
    function runAction(args, msg) {
        page.runCommand(["mullvad"].concat(args), msg);
    }
    function toggleConnection() {
        if (page.busy) return;
        if (page.connected) {
            page.connecting = false;
            page.runAction(["disconnect"], page.sys.tr("Disconnecting…"));
        } else {
            page.connecting = true;
            page.runAction(["connect"], page.sys.tr("Connecting…"));
        }
    }
    Timer {
        id: connectingTimeout
        interval: 25000
        running: page.connecting
        onTriggered: { page.connecting = false; page.refresh(); }
    }

    Timer {
        interval: 3000
        running: page.visible
        repeat: true
        triggeredOnStart: true
        onTriggered: page.refresh()
    }

    component Dropdown: ColumnLayout {
        id: dd
        property var sys
        property string label: ""
        property var options: []
        property string value: ""
        signal picked(string id)

        Layout.fillWidth: true
        spacing: 4

        Text {
            text: dd.label
            color: dd.sys.colFg
            font { family: dd.sys.fontBody; pixelSize: dd.sys.fontSize - 2 }
        }

        Rectangle {
            id: field
            Layout.fillWidth: true
            Layout.preferredHeight: 36
            radius: 10
            color: fieldMa.containsMouse ? "#191a1c" : "#101113"
            border.width: 1
            border.color: "#2a2b2f"

            readonly property string shown: {
                for (var i = 0; i < dd.options.length; i++)
                    if (dd.options[i].id === dd.value) return dd.options[i].text;
                return dd.sys.tr("Select…");
            }

            Text {
                anchors.left: parent.left; anchors.leftMargin: 12
                anchors.verticalCenter: parent.verticalCenter
                text: field.shown
                color: dd.value.length > 0 ? dd.sys.colFg : dd.sys.colMuted
                elide: Text.ElideRight
                width: parent.width - 42
                font { family: dd.sys.fontBody; pixelSize: dd.sys.fontSize - 2 }
            }
            Text {
                anchors.right: parent.right; anchors.rightMargin: 12
                anchors.verticalCenter: parent.verticalCenter
                text: String.fromCodePoint(0xF0140)
                color: dd.sys.colMuted
                font { family: dd.sys.fontFamily || "sans-serif"; pixelSize: dd.sys.fontSize - 3 }
            }
            MouseArea {
                id: fieldMa
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                enabled: dd.options.length > 0
                onClicked: listPopup.open()
            }
        }

        Popup {
            id: listPopup
            x: field.x
            y: field.y + field.height + 4
            width: field.width
            height: Math.min(300, Math.max(40, list.contentHeight + 8))
            padding: 4
            closePolicy: Popup.CloseOnEscape | Popup.CloseOnPressOutsideParent

            background: Rectangle {
                radius: 12
                color: "#111214"
                border.width: 1
                border.color: "#2e3035"
            }

            contentItem: ListView {
                id: list
                clip: true
                model: dd.options
                spacing: 1
                boundsBehavior: Flickable.StopAtBounds

                delegate: Rectangle {
                    required property var modelData
                    readonly property bool selected: modelData.id === dd.value
                    width: list.width
                    height: 32
                    radius: 8
                    color: selected ? "#202123" : (itemMa.containsMouse ? "#191a1c" : "transparent")

                    Text {
                        anchors.fill: parent
                        anchors.leftMargin: 10
                        anchors.rightMargin: 10
                        verticalAlignment: Text.AlignVCenter
                        text: modelData.text
                        color: selected ? dd.sys.colFg : dd.sys.colMuted
                        elide: Text.ElideRight
                        font { family: dd.sys.fontBody; pixelSize: dd.sys.fontSize - 2; bold: selected }
                    }

                    MouseArea {
                        id: itemMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            dd.picked(modelData.id);
                            listPopup.close();
                        }
                    }
                }
            }
        }
    }

    Process { id: pOpenUrl }
    function openUrl(url) {
        pOpenUrl.command = ["xdg-open", url];
        pOpenUrl.running = false;
        pOpenUrl.running = true;
    }
    function openAccount() { page.openUrl("https://mullvad.net/en/account/create"); }
    function openTime() { page.openUrl("https://mullvad.net/en/account/"); }

    SetCard {
        sys: page.sys
        visible: !page.sys.hasMullvad

        SetLabel { sys: page.sys; text: page.sys.tr("Mullvad") }

        Text {
            Layout.fillWidth: true
            text: page.sys.tr("Mullvad VPN is not enabled on this machine. On mullvad.net choose Generate an Account Number; there is no need to download the Linux client. Then install Mullvad from Installs.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        RowLayout {
            spacing: 8

            SetButton {
                sys: page.sys
                text: page.sys.tr("Generate an Account Number")
                primary: true
                onClicked: page.openAccount()
            }
            SetButton {
                sys: page.sys
                text: page.sys.tr("Open Installs")
                onClicked: { if (page.sys.openSettingsAt) page.sys.openSettingsAt("installs"); }
            }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.sys.hasMullvad

        SetLabel { sys: page.sys; text: page.sys.tr("Mullvad") }

        RowLayout {
            Layout.fillWidth: true
            spacing: 12

            ColumnLayout {
                Layout.fillWidth: true
                spacing: 2
                Text {
                    Layout.fillWidth: true
                    text: page.connected ? page.sys.tr("Connected")
                          : (page.connecting || page.state === "busy") ? page.sys.tr("Connecting…") : page.sys.tr("Disconnected")
                    color: page.sys.colFg
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize; bold: true }
                }
                Text {
                    Layout.fillWidth: true
                    visible: page.connected
                    text: (page.info.location || "") + (page.info.relay ? " · " + page.info.relay : "")
                    color: page.sys.colMuted
                    elide: Text.ElideRight
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
                }
            }

            RowLayout {
                spacing: 8

                SetButton {
                    sys: page.sys
                    text: page.connecting ? page.sys.tr("Connecting…")
                          : page.connected ? page.sys.tr("Disconnect") : page.sys.tr("Connect")
                    enabled: !page.busy && !page.connecting && (!page.expired || page.connected)
                    onClicked: page.toggleConnection()
                }

                SetButton {
                    sys: page.sys
                    text: page.reloading ? page.sys.tr("Reloading…") : page.sys.tr("Reload")
                    enabled: !page.busy && !page.expired && String(page.info.country || "").length > 0
                             && String(page.info.city || "").length > 0
                    onClicked: {
                        if (page.busy) return;
                        page.reloading = true;
                        page.runCommand(
                            ["python3", page.sys.scriptDir + "/vpn.py", "mullvad-next-relay"],
                            page.sys.tr("Reloading relay…"));
                    }
                }
            }
        }

        Text {
            Layout.fillWidth: true
            visible: page.expired
            text: page.sys.tr("Account expired. No time left on this account.")
            color: page.sys.colCrit
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3; bold: true }
        }

        Text {
            Layout.fillWidth: true
            visible: page.statusText.length > 0
            text: page.statusText
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.sys.hasMullvad

        SetLabel { sys: page.sys; text: page.sys.tr("Location") }

        Dropdown {
            sys: page.sys
            label: page.sys.tr("Country")
            options: page.countryOptions
            value: page.country
            onPicked: id => { page.country = id; page.city = ""; }
        }
        Dropdown {
            sys: page.sys
            label: page.sys.tr("City")
            options: page.cityOptions
            value: page.city
            onPicked: id => { page.city = id; }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8

            SetButton {
                sys: page.sys
                text: page.sys.tr("Use this location")
                primary: true
                enabled: !page.busy && page.country.length > 0
                onClicked: {
                    var args = ["relay", "set", "location", page.country];
                    if (page.city.length > 0) args.push(page.city);
                    page.runAction(args, page.sys.tr("Setting relay location…"));
                }
            }

            SetButton {
                sys: page.sys
                text: page.sys.tr("Refresh")
                enabled: !page.busy
                onClicked: page.runAction(["relay", "update"], page.sys.tr("Updating relay list…"))
            }
        }
    }

    SetCard {
        sys: page.sys
        visible: page.sys.hasMullvad

        SetLabel { sys: page.sys; text: page.sys.tr("Options") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Auto-connect")
            sub: page.sys.tr("Connect when the daemon starts.")
            on: Boolean(page.info.autoConnect)
            enabled: !page.busy
            onToggled: v => page.runAction(["auto-connect", "set", v ? "on" : "off"])
        }
        SetToggle {
            sys: page.sys
            label: page.sys.tr("Lockdown mode")
            sub: page.sys.tr("Block traffic while disconnected from the VPN.")
            on: Boolean(page.info.lockdown)
            enabled: !page.busy
            onToggled: v => page.runAction(["lockdown-mode", "set", v ? "on" : "off"])
        }
        SetToggle {
            sys: page.sys
            label: page.sys.tr("Local network sharing")
            sub: page.sys.tr("Allow devices on the LAN while connected.")
            on: Boolean(page.info.lan)
            enabled: !page.busy
            onToggled: v => page.runAction(["lan", "set", v ? "allow" : "block"])
        }
    }

    SetCard {
        sys: page.sys
        visible: page.sys.hasMullvad

        SetLabel { sys: page.sys; text: page.sys.tr("Account") }

        ColumnLayout {
            Layout.fillWidth: true
            visible: String(page.info.account || "").length > 0
            spacing: 2

            RowLayout {
                Layout.fillWidth: true
                spacing: 8

                Text {
                    Layout.fillWidth: true
                    text: page.sys.tr("Account number") + ": "
                          + (page.accountShown && page.accountFull.length > 0
                             ? page.accountFull : String(page.info.account || ""))
                    color: page.sys.colFg
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 1; bold: true }
                }

                SetButton {
                    sys: page.sys
                    text: page.accountShown ? page.sys.tr("Hide") : page.sys.tr("Reveal")
                    onClicked: {
                        if (page.accountShown) {
                            revealTimer.stop();
                            page.accountShown = false;
                            page.accountFull = "";
                        } else {
                            pReveal.running = false;
                            pReveal.running = true;
                        }
                    }
                }
            }
            Text {
                Layout.fillWidth: true
                visible: String(page.info.expiry || "").length > 0
                text: page.sys.tr("Expires") + ": " + String(page.info.expiry || "")
                color: page.sys.colMuted
                wrapMode: Text.WordWrap
                font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            visible: String(page.info.account || "").length === 0

            SetButton {
                sys: page.sys
                text: page.sys.tr("Log in")
                primary: true
                enabled: !page.busy && page.accountField.length > 0
                onClicked: {
                    if (page.busy || page.accountField.length === 0) return;
                    page.busy = true;
                    page.statusText = page.sys.tr("Logging in…");
                    pAccount.stdinEnabled = true;
                    pAccount.command = ["mullvad", "account", "login"];
                    pAccount.running = false;
                    pAccount.running = true;
                    pAccount.write(page.accountField + "\n");
                    pAccount.stdinEnabled = false;
                }
            }
            SetButton {
                sys: page.sys
                text: page.sys.tr("Generate an Account Number")
                onClicked: page.openAccount()
            }
        }

        Text {
            Layout.fillWidth: true
            visible: String(page.info.account || "").length === 0
            text: page.sys.tr("Log in with your Mullvad account number. It is sent only to the daemon and never saved in settings.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }

        TextField {
            activeFocusOnTab: true
            Layout.fillWidth: true
            visible: String(page.info.account || "").length === 0
            placeholderText: page.sys.tr("Account number")
            echoMode: TextInput.Password
            text: page.accountField
            onTextEdited: page.accountField = text
            color: page.sys.colFg
            placeholderTextColor: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 2 }
            leftPadding: 12; rightPadding: 12; topPadding: 9; bottomPadding: 9
            background: Rectangle {
                radius: 10
                color: Qt.rgba(page.sys.colFg.r, page.sys.colFg.g, page.sys.colFg.b, 0.06)
                border.width: 1
                border.color: page.sys.colLine
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            visible: String(page.info.account || "").length > 0

            SetButton {
                sys: page.sys
                text: page.sys.tr("Log out")
                enabled: !page.busy
                onClicked: {
                    if (page.busy) return;
                    page.busy = true;
                    page.statusText = page.sys.tr("Logging out…");
                    pAccount.command = ["mullvad", "account", "logout"];
                    pAccount.running = false;
                    pAccount.running = true;
                }
            }
            SetButton {
                sys: page.sys
                text: page.sys.tr("Add time")
                primary: true
                visible: page.expired
                onClicked: page.openTime()
            }
        }
    }
}
