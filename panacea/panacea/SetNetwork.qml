pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import Quickshell
import Quickshell.Io

ColumnLayout {
    id: page

    property var sys

    property string dev: ""
    property string devType: ""
    property string devState: ""
    property string connName: ""
    property string addr: ""
    property string gateway: ""
    property string dns: ""
    property int    signal: -1
    property bool   radioOn: false
    property var    networks: []
    property var    saved: []
    property string pending: ""
    property string notice: ""

    readonly property string us: "\u001f"

    Layout.fillWidth: true
    spacing: 12

    Component.onCompleted: page.read()

    Timer {
        id: poll
        interval: 5000
        repeat: true
        running: page.pending.length === 0
        onTriggered: page.read()
    }

    function q(s) {
        return "'" + String(s).replace(/'/g, "'\\''") + "'";
    }

    function read() {
        pRead.running = false;
        pRead.running = true;
    }

    function act(cmd, label) {
        page.pending = label;
        page.notice = "";
        pAct.command = ["sh", "-c", cmd];
        pAct.running = false;
        pAct.running = true;
    }

    function join(ssid, security) {
        if (security.length > 0) {
            pTerm.command = ["sh", "-c", "setsid -f foot nmtui-connect " + page.q(ssid)];
            pTerm.running = false;
            pTerm.running = true;
            page.notice = "nmtui opened for " + ssid;
            return;
        }
        page.act("nmcli device wifi connect " + page.q(ssid), "Connecting to " + ssid);
    }

    Process {
        id: pRead
        command: ["sh", "-c",
            "US=$(printf '\\037'); " +
            "dev=$(nmcli -t -f DEVICE,TYPE device 2>/dev/null | awk -F: '($2==\"wifi\"||$2==\"ethernet\"){print $1; exit}'); " +
            "printf 'dev\\037%s\\n' \"$dev\"; " +
            "[ -n \"$dev\" ] || exit 0; " +
            "printf 'type\\037%s\\n' \"$(nmcli -t -f DEVICE,TYPE device | awk -F: -v d=\"$dev\" '$1==d{print $2; exit}')\"; " +
            "printf 'state\\037%s\\n' \"$(nmcli -t -f GENERAL.STATE device show \"$dev\" | cut -d: -f2- | head -1)\"; " +
            "printf 'conn\\037%s\\n' \"$(nmcli -t -f GENERAL.CONNECTION device show \"$dev\" | cut -d: -f2- | head -1)\"; " +
            "printf 'addr\\037%s\\n' \"$(nmcli -t -f IP4.ADDRESS device show \"$dev\" | head -1 | cut -d: -f2-)\"; " +
            "printf 'gw\\037%s\\n' \"$(nmcli -t -f IP4.GATEWAY device show \"$dev\" | head -1 | cut -d: -f2-)\"; " +
            "printf 'dns\\037%s\\n' \"$(nmcli -t -f IP4.DNS device show \"$dev\" | cut -d: -f2- | paste -sd, - | sed 's/,/, /g')\"; " +
            "printf 'radio\\037%s\\n' \"$(nmcli -t -f WIFI general | cut -d: -f1)\"; " +
            "printf 'sig\\037%s\\n' \"$(nmcli -t -f IN-USE,SIGNAL dev wifi list | awk -F: '$1==\"*\"{print $2; exit}')\"; " +
            "nmcli -t -f IN-USE,SSID,SIGNAL,SECURITY dev wifi list 2>/dev/null | awk -F: -v US=\"$US\" '{" +
            "  inuse=$1; sec=$NF; sig=$(NF-1); ssid=$2; " +
            "  for(i=3;i<=NF-2;i++) ssid=ssid\":\"$i; " +
            "  gsub(/\\\\:/,\":\",ssid); " +
            "  if (ssid==\"\") next; " +
            "  print \"net\" US ssid US sig US sec US inuse }'; " +
            "nmcli -t -f NAME,TYPE,DEVICE,AUTOCONNECT connection show 2>/dev/null | awk -F: -v US=\"$US\" '{" +
            "  au=$NF; dv=$(NF-1); ty=$(NF-2); nm=$1; " +
            "  for(i=2;i<=NF-3;i++) nm=nm\":\"$i; " +
            "  gsub(/\\\\:/,\":\",nm); " +
            "  if (ty==\"loopback\") next; " +
            "  print \"saved\" US nm US ty US dv US au }'"]
        stdout: StdioCollector {
            onStreamFinished: {
                var nets = [], sav = [], seen = {};
                var lines = text.split("\n");
                for (var i = 0; i < lines.length; i++) {
                    if (!lines[i].length) continue;
                    var f = lines[i].split(page.us);
                    var k = f[0];
                    if (k === "dev") page.dev = f[1] || "";
                    else if (k === "type") page.devType = f[1] || "";
                    else if (k === "state") page.devState = f[1] || "";
                    else if (k === "conn") page.connName = f[1] || "";
                    else if (k === "addr") page.addr = f[1] || "";
                    else if (k === "gw") page.gateway = f[1] || "";
                    else if (k === "dns") page.dns = f[1] || "";
                    else if (k === "radio") page.radioOn = (f[1] === "enabled");
                    else if (k === "sig") page.signal = parseInt(f[1] || "-1", 10);
                    else if (k === "net") {
                        nets.push({ ssid: f[1] || "",
                                    signal: parseInt(f[2], 10) || 0,
                                    security: f[3] || "",
                                    inuse: f[4] === "*" });
                    }
                    else if (k === "saved") {
                        sav.push({ name: f[1] || "", type: f[2] || "",
                                   device: f[3] || "", autoconnect: f[4] === "yes" });
                    }
                }
                nets.sort(function (a, b) { return b.signal - a.signal; });
                var uniq = [];
                for (var j = 0; j < nets.length; j++) {
                    if (seen[nets[j].ssid] !== undefined) continue;
                    seen[nets[j].ssid] = true;
                    uniq.push(nets[j]);
                }
                page.networks = uniq;
                page.saved = sav;
                page.pending = "";
            }
        }
    }

    Process {
        id: pAct
        stdout: StdioCollector {
            onStreamFinished: {
                if (text.length > 0) page.notice = text.trim();
                page.read();
            }
        }
    }

    Process { id: pTerm }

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

        SetLabel { sys: page.sys; text: page.sys.tr("This connection") }

        Fact { k: page.sys.tr("Network"); v: page.connName }
        Fact { k: page.sys.tr("Device");  v: page.dev + (page.devType.length ? " (" + page.devType + ")" : "") }
        Fact { k: page.sys.tr("Signal");  v: page.signal >= 0 ? page.signal + "%" : "" }
        Fact { k: page.sys.tr("Address"); v: page.addr }
        Fact { k: page.sys.tr("Gateway"); v: page.gateway }
        Fact { k: page.sys.tr("DNS");     v: page.dns }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Wi-Fi") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Wi-Fi radio")
            sub: page.sys.tr("Turning this off disconnects every wireless network, including this one.")
            on: page.radioOn
            onToggled: v => page.act("nmcli radio wifi " + (v ? "on" : "off"),
                                     v ? page.sys.tr("Turning Wi-Fi on") : page.sys.tr("Turning Wi-Fi off"))
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Available networks") }

        Text {
            Layout.fillWidth: true
            visible: page.networks.length === 0
            text: page.sys.tr("No networks found.")
            color: page.sys.colMuted
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
        }

        Repeater {
            model: page.networks

            RowLayout {
                id: netRow
                required property var modelData

                Layout.fillWidth: true
                spacing: 12

                Text {
                    Layout.fillWidth: true
                    text: netRow.modelData.ssid
                    color: netRow.modelData.inuse ? page.sys.colOn : page.sys.colFg
                    elide: Text.ElideRight
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
                }
                Text {
                    text: netRow.modelData.security.length ? netRow.modelData.security : page.sys.tr("Open")
                    color: page.sys.colMuted
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 5 }
                }
                Text {
                    text: netRow.modelData.signal + "%"
                    color: page.sys.colMuted
                    font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
                }
                SetButton {
                    sys: page.sys
                    primary: !netRow.modelData.inuse
                    enabled: page.pending.length === 0
                    text: netRow.modelData.inuse ? page.sys.tr("Connected") : page.sys.tr("Join")
                    onClicked: page.join(netRow.modelData.ssid, netRow.modelData.security)
                }
            }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Saved networks") }

        Repeater {
            model: page.saved

            ColumnLayout {
                id: savedRow
                required property var modelData

                readonly property bool isActive: savedRow.modelData.device.length > 0

                Layout.fillWidth: true
                spacing: 8

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 12

                    Text {
                        Layout.fillWidth: true
                        text: savedRow.modelData.name
                        color: savedRow.isActive ? page.sys.colOn : page.sys.colFg
                        elide: Text.ElideRight
                        font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 3 }
                    }
                    SetButton {
                        sys: page.sys
                        enabled: page.pending.length === 0
                        text: savedRow.isActive ? page.sys.tr("Disconnect") : page.sys.tr("Connect")
                        onClicked: savedRow.isActive
                                   ? page.act("nmcli connection down " + page.q(savedRow.modelData.name),
                                              page.sys.tr("Disconnecting"))
                                   : page.act("nmcli connection up " + page.q(savedRow.modelData.name),
                                              page.sys.tr("Connecting"))
                    }
                    SetButton {
                        sys: page.sys
                        visible: savedRow.modelData.type === "802-11-wireless"
                              || savedRow.modelData.type === "802-3-ethernet"
                        enabled: page.pending.length === 0
                        text: page.sys.tr("Forget")
                        onClicked: page.act("nmcli connection delete " + page.q(savedRow.modelData.name),
                                            page.sys.tr("Forgetting") + " " + savedRow.modelData.name)
                    }
                }

                SetToggle {
                    sys: page.sys
                    label: page.sys.tr("Connect automatically")
                    on: savedRow.modelData.autoconnect
                    onToggled: v => page.act("nmcli connection modify " + page.q(savedRow.modelData.name)
                                             + " connection.autoconnect " + (v ? "yes" : "no"),
                                             page.sys.tr("Saving"))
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
