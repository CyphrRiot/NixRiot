pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls

ColumnLayout {
    id: page

    property var sys

    Layout.fillWidth: true
    spacing: 12

    SetCard {
        sys: page.sys

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Search apps")
            sub: page.sys.tr("The list of installed apps on Super+A.")
            on: page.sys.cfg.featLauncher
            onToggled: v => { page.sys.cfg.featLauncher = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Launchpad")
            sub: page.sys.tr("Every app as a full-screen grid, with folders. Drop an app on another to make a folder.")
            on: page.sys.cfg.featLaunchpad
            onToggled: v => { page.sys.cfg.featLaunchpad = v; page.sys.saveCfg(); }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Neighbouring pages") }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Clipboard")
            on: page.sys.cfg.featClipboard
            onToggled: v => { page.sys.cfg.featClipboard = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Password manager")
            on: page.sys.cfg.featVault
            onToggled: v => { page.sys.cfg.featVault = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Offer to save passwords from the clipboard")
            sub: page.sys.tr("A copied password can be tucked into the vault with one button.")
            on: page.sys.cfg.vaultCapture
            onToggled: v => { page.sys.cfg.vaultCapture = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("File manager")
            on: page.sys.cfg.featFiles
            onToggled: v => { page.sys.cfg.featFiles = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("File manager as a window")
            sub: page.sys.tr("Opens as a Hyprland window instead of an island page.")
            on: page.sys.cfg.filesWindow
            onToggled: v => { page.sys.cfg.filesWindow = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Calendar")
            on: page.sys.cfg.featCalendar
            onToggled: v => { page.sys.cfg.featCalendar = v; page.sys.saveCfg(); }
        }

        SetToggle {
            sys: page.sys
            label: page.sys.tr("Wallpapers")
            on: page.sys.cfg.featThemes
            onToggled: v => { page.sys.cfg.featThemes = v; page.sys.saveCfg(); }
        }
    }

    SetCard {
        sys: page.sys

        SetLabel { sys: page.sys; text: page.sys.tr("Web search and AI") }
        Text {
            Layout.fillWidth: true
            text: page.sys.tr("Any query can go to a search engine via the last row of the list. If you connect an AI, a query starting with “?” goes to it and a short answer appears right in the launcher.")
            color: page.sys.colMuted
            wrapMode: Text.WordWrap
            font { family: page.sys.fontBody; pixelSize: page.sys.fontSize - 4 }
        }
        SetPick {
            sys: page.sys
            label: page.sys.tr("Search engine")
            options: [
                { id: "duckduckgo", text: "DuckDuckGo" },
                { id: "google", text: "Google" },
                { id: "bing", text: "Bing" },
                { id: "brave", text: "Brave" },
                { id: "yandex", text: "Yandex" }
            ]
            value: page.sys.cfg.searchEngine
            onPicked: id => { page.sys.cfg.searchEngine = id; page.sys.saveCfg(); }
        }
    }

}
