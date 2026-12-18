pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys

    property string adapterName: ""
    property string adapterAddress: ""
    property bool   powered: false
    property bool   discoverable: false
    property var    paired: []
    property var    known: []
    property string pending: ""
    property string notice: ""
    property string doneMsg: ""

    property bool pairingOpen: false
    property int  pairingLeft: 0
    readonly property int pairingWindow: 120

    readonly property string us: "\u001f"

    Layout.fillWidth: true
    spacing: 12

    Component.onCompleted: page.read()

    Timer {
        id: poll
        interval: 5000
        repeat: true
        running: page.pending.length === 0 && !page.pairingOpen
        onTriggered: page.read()
    }

    Timer {
        id: pairClock
        interval: 1000
        repeat: true
        running: page.pairingOpen
        onTriggered: {
            page.pairingLeft -= 1;
            if (page.pairingLeft <= 0) page.closePairing();
        }
    }

    function q(s) {
        return "'" + String(s).replace(/'/g, "'\\''") + "'";
    }

    function read() {
        pRead.running = false;
        pRead.running = true;
    }

    function act(cmd, label, done) {
        page.pending = label;
        page.notice = "";
        page.doneMsg = done || "";
        pAct.command = ["sh", "-c", "{ " + cmd + " ; } 2>&1"];
        pAct.running = false;
        pAct.running = true;
    }

    function explain(t) {
        if (t.indexOf("Host is down") >= 0 || t.indexOf("br-connection-create-socket") >= 0)
            return page.sys.tr("The device did not answer. Wake it, and charge it if it is a keyboard or mouse.");
        if (t.indexOf("le-connection-abort-by-local") >= 0)
            return page.sys.tr("The device is asleep or refused the connection. Press a button on it or move it.");
        if (t.indexOf("Already Connected") >= 0)
            return page.sys.tr("It is already connected.");
        if (t.indexOf("org.bluez.Error") >= 0)
            return page.sys.tr("The connection was refused. Wake the device and try again.");
        return t;
    }

    function trustedMacs() {
        return "for m in $(bluetoothctl devices Trusted 2>/dev/null | awk '{print $2}'); do ";
    }

    function reconnectAll() {
        page.act(page.trustedMacs() + "bluetoothctl connect \"$m\" >/dev/null 2>&1; done",
                 page.sys.tr("Reconnecting"),
                 page.sys.tr("Reconnected every trusted device."));
    }

    function resetAdapter() {
        page.act("bluetoothctl power off >/dev/null 2>&1; sleep 3; bluetoothctl power on >/dev/null 2>&1; sleep 3; "
                 + page.trustedMacs() + "bluetoothctl connect \"$m\" >/dev/null 2>&1; done",
                 page.sys.tr("Resetting the adapter"),
                 page.sys.tr("Adapter reset and trusted devices reconnected."));
    }

    function scan() {
        pScan.command = ["sh", "-c", "bluetoothctl --timeout 10 scan on"];
        pScan.running = false;
        pScan.running = true;
    }

    function openPairing() {
        page.pairingOpen = true;
        page.pairingLeft = page.pairingWindow;
        page.act("systemctl --user start bt-agent; bluetoothctl discoverable on",
                 page.sys.tr("New devices can pair for two minutes"));
        page.scan();
    }

    function closePairing() {
        page.pairingOpen = false;
        page.pairingLeft = 0;
        page.act("bluetoothctl discoverable off; systemctl --user stop bt-agent",
                 page.sys.tr("Pairing closed"));
    }

    function connectDevice(mac) {
        if (!page.pairingOpen) page.act("systemctl --user start bt-agent; timeout 20 bluetoothctl connect " + page.q(mac) + "; systemctl --user stop bt-agent",
                                        page.sys.tr("Connecting"));
        else page.act("bluetoothctl connect " + page.q(mac), page.sys.tr("Connecting"));
    }

    function forgetDevice(mac, name) {
        page.act("bluetoothctl disconnect " + page.q(mac) + "; bluetoothctl remove " + page.q(mac),
                 page.sys.tr("Forgetting") + " " + name);
    }

    Process {
        id: pRead
        command: ["sh", "-c",
            "US=$(printf '\\037'); " +
            "show=$(bluetoothctl show 2>/dev/null); " +
            "printf 'name\\037%s\\n' \"$(printf '%s\\n' \"$show\" | sed -n 's/^[[:space:]]*Name: //p' | head -1)\"; " +
            "printf 'powered\\037%s\\n' \"$(printf '%s\\n' \"$show\" | sed -n 's/^[[:space:]]*Powered: //p' | head -1)\"; " +
            "printf 'discoverable\\037%s\\n' \"$(printf '%s\\n' \"$show\" | sed -n 's/^[[:space:]]*Discoverable: //p' | head -1)\"; " +
            "printf 'address\\037%s\\n' \"$(bluetoothctl list 2>/dev/null | awk 'NR==1{print $2}')\"; " +
            "bluetoothctl devices Paired 2>/dev/null | awk -v US=\"$US\" '{" +
            "  n=\"\"; for(i=3;i<=NF;i++) n=n (i>3?\" \":\"\") $i; print \"paired\" US $2 US n }'; " +
            "bluetoothctl devices Connected 2>/dev/null | awk -v US=\"$US\" '{ print \"conn\" US $2 }'; " +
            "bluetoothctl devices 2>/dev/null | awk -v US=\"$US\" '{" +
            "  n=\"\"; for(i=3;i<=NF;i++) n=n (i>3?\" \":\"\") $i; print \"known\" US $2 US n }'; " +
            "for m in $(bluetoothctl devices Paired 2>/dev/null | awk '{print $2}'); do " +
            "tr=$(bluetoothctl info \"$m\" 2>/dev/null | sed -n 's/^[[:space:]]*Trusted: //p' | head -1); " +
            "rs=$(bluetoothctl info \"$m\" 2>/dev/null | sed -n 's/^[[:space:]]*RSSI: //p' | head -1); " +
            "bt=$(bluetoothctl info \"$m\" 2>/dev/null | sed -n 's/^[[:space:]]*Battery Percentage: .*(\\([0-9]*\\)).*/\\1/p' | head -1); " +
            "printf 'meta\\037%s\\037%s\\037%s\\037%s\\n' \"$m\" \"${tr:-no}\" \"$rs\" \"$bt\"; done"]
        stdout: StdioCollector {
            onStreamFinished: {
                var pr = [], kn = [], conn = {}, meta = {};
                var lines = text.split("\n");
                for (var i = 0; i < lines.length; i++) {
                    if (!lines[i].length) continue;
                    var f = lines[i].split(page.us);
                    var k = f[0];
                    if (k === "name") page.adapterName = f[1] || "";
                    else if (k === "address") page.adapterAddress = f[1] || "";
                    else if (k === "powered") page.powered = (f[1] === "yes");
                    else if (k === "discoverable") page.discoverable = (f[1] === "yes");
                    else if (k === "paired") pr.push({ mac: f[1], name: f[2] || f[1] });
                    else if (k === "conn") conn[f[1]] = true;
                    else if (k === "known") kn.push({ mac: f[1], name: f[2] || f[1] });
                    else if (k === "meta") meta[f[1]] = { trusted: f[2] === "yes", rssi: f[3] || "", battery: f[4] || "" };
                }
                for (var j = 0; j < pr.length; j++) {
                    pr[j].connected = conn[pr[j].mac] === true;
                    var m = meta[pr[j].mac];
                    pr[j].trusted = m ? m.trusted : false;
                    pr[j].rssi = m ? m.rssi : "";
                    pr[j].battery = m ? m.battery : "";
                }
                var found = [];
                for (var x = 0; x < kn.length; x++) {
                    if (conn[kn[x].mac] === true) continue;
                    var isPaired = false;
                    for (var y = 0; y < pr.length; y++) if (pr[y].mac === kn[x].mac) isPaired = true;
                    if (isPaired) continue;
                    kn[x].rssi = meta[kn[x].mac] ? meta[kn[x].mac].rssi : "";
                    found.push(kn[x]);
                }
                page.paired = pr;
                page.known = found;
                page.pending = "";
            }
        }
    }

    Process {
        id: pAct
        stdout: StdioCollector {
            onStreamFinished: {
                var t = text.trim();
                page.notice = t.length > 0 ? page.explain(t) : page.doneMsg;
                page.read();
            }
        }
    }

    Process {
        id: pScan
        onRunningChanged: if (!running) page.read();
    }

    component Fact: RowLayout {
        id: fact
        property string k: ""
        property string v: ""

        Layout.fillWidth: true
        visible: v.length > 0
        spacing: 12

        Text {
            text: fact.k
            color: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }
        Text {
            Layout.fillWidth: true
            horizontalAlignment: Text.AlignRight
            text: fact.v
            color: page.sys.colFg
            elide: Text.ElideRight
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Adapter") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Bluetooth")
            on: page.powered
            onToggled: v => page.act("bluetoothctl power " + (v ? "on" : "off"),
                                     v ? page.sys.tr("Turning Bluetooth on") : page.sys.tr("Turning Bluetooth off"))
        }

        Fact { k: page.sys.tr("Name");    v: page.adapterName }
        Fact { k: page.sys.tr("Address"); v: page.adapterAddress }

        SetButton {
            sys: page.sys
            enabled: page.pending.length === 0
            text: page.sys.tr("Reconnect trusted devices")
            onClicked: page.reconnectAll()
        }

        SetButton {
            sys: page.sys
            enabled: page.pending.length === 0
            text: page.sys.tr("Reset the adapter")
            onClicked: page.resetAdapter()
        }

        Text {
            Layout.fillWidth: true
            text: page.sys.tr("Resetting turns Bluetooth off and on again, so every wireless device drops for a few seconds and the trusted ones are reconnected. If a device still will not answer, wake it or charge it: nothing on this machine can do that for you.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Pairing") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Allow new devices")
            sub: page.pairingOpen
                 ? page.sys.tr("Open for another ") + page.pairingLeft + page.sys.tr(" seconds. Pairing is accepted without a prompt, so keep this short.")
                 : page.sys.tr("Off, and it turns itself off. The pairing agent only runs inside this window, so nothing can pair without you opening it.")
            on: page.pairingOpen
            onToggled: v => v ? page.openPairing() : page.closePairing()
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Paired devices") }

        Text {
            Layout.fillWidth: true
            visible: page.paired.length === 0
            text: page.sys.tr("Nothing is paired yet.")
            color: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        Repeater {
            model: page.paired

            ColumnLayout {
                id: devRow
                required property var modelData

                Layout.fillWidth: true
                spacing: 8

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 12

                    Text {
                        Layout.fillWidth: true
                        text: devRow.modelData.name
                        color: devRow.modelData.connected ? page.sys.colOn : page.sys.colFg
                        elide: Text.ElideRight
                        font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
                    }
                    Text {
                        visible: String(devRow.modelData.battery || "").length > 0
                        text: "󰥉 " + devRow.modelData.battery + "%"
                        color: Number(devRow.modelData.battery || "0") <= 20 ? page.sys.colCrit : page.sys.colMuted
                        font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
                    }
                    Text {
                        visible: devRow.modelData.rssi.length > 0
                        text: devRow.modelData.rssi + " dBm"
                        color: page.sys.colMuted
                        font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 5 }
                    }
                    SetButton {
                        sys: page.sys
                        enabled: page.pending.length === 0
                        text: devRow.modelData.connected ? page.sys.tr("Disconnect") : page.sys.tr("Connect")
                        onClicked: devRow.modelData.connected
                                   ? page.act("bluetoothctl disconnect " + page.q(devRow.modelData.mac),
                                              page.sys.tr("Disconnecting"))
                                   : page.connectDevice(devRow.modelData.mac)
                    }
                    SetButton {
                        sys: page.sys
                        enabled: page.pending.length === 0
                        text: page.sys.tr("Forget")
                        onClicked: page.forgetDevice(devRow.modelData.mac, devRow.modelData.name)
                    }
                }

                SetToggle {
                    sys: page.sys
                    label: page.sys.tr("Trusted")
                    sub: devRow.modelData.name + " " + page.sys.tr("may connect on its own. Off means you connect it by hand each time.")
                    on: devRow.modelData.trusted
                    onToggled: v => page.act("bluetoothctl " + (v ? "trust " : "untrust ") + page.q(devRow.modelData.mac),
                                             page.sys.tr("Saving"))
                }
            }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Other devices") }

        Text {
            Layout.fillWidth: true
            visible: page.known.length === 0
            text: page.pairingOpen ? page.sys.tr("Searching. Devices appear as they answer.")
                                   : page.sys.tr("Open the pairing window to search for new devices.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        SetButton {
            sys: page.sys
            primary: true
            visible: !page.pairingOpen
            text: page.sys.tr("Open the pairing window")
            onClicked: page.openPairing()
        }

        SetButton {
            sys: page.sys
            visible: page.pairingOpen
            enabled: page.pending.length === 0
            text: page.sys.tr("Scan again")
            onClicked: page.scan()
        }

        Repeater {
            model: page.known

            RowLayout {
                id: foundRow
                required property var modelData

                Layout.fillWidth: true
                spacing: 12

                Text {
                    Layout.fillWidth: true
                    text: foundRow.modelData.name
                    color: page.sys.colFg
                    elide: Text.ElideRight
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
                }
                Text {
                    visible: foundRow.modelData.rssi.length > 0
                    text: foundRow.modelData.rssi + " dBm"
                    color: page.sys.colMuted
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 5 }
                }
                SetButton {
                    sys: page.sys
                    primary: true
                    enabled: page.pending.length === 0 && page.pairingOpen
                    text: page.sys.tr("Pair")
                    onClicked: page.act("bluetoothctl pair " + page.q(foundRow.modelData.mac)
                                        + "; bluetoothctl trust " + page.q(foundRow.modelData.mac),
                                        page.sys.tr("Pairing") + " " + foundRow.modelData.name)
                }
            }
        }
    }

    SetCard {
        sys: page.sys

        Text {
            Layout.fillWidth: true
            visible: page.pending.length > 0 || page.notice.length > 0
            text: page.pending.length > 0 ? page.pending : page.notice
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
    }
}
