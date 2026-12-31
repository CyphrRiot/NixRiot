pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import Quickshell
import Quickshell.Io

Item {
    id: view
    property var sys
    property bool pickerMode: false
    signal filePicked(string path)
    property bool windowMode: false
    property int  windowId: 0

    function leave() {
        if (view.pickerMode) return;
        if (view.windowMode) view.sys.closeFilesWindow(view.windowId);
        else                 view.sys.collapse();
    }

    implicitHeight: col.implicitHeight

    property string dir: ""
    property int current: 0
    property string filter: ""
    property string sortBy: "name"
    property bool   sortDesc: false
    property bool   foldersFirst: true
    property string status: ""

    readonly property string mode: view.sys.cfg.filesMode === "grid" ? "grid" : "list"
    function setMode(m) {
        if (view.mode === m) return;
        view.sys.cfg.filesMode = m;
        view.sys.saveCfg();
    }
    readonly property int gridCell: 118
    readonly property int gridCols: Math.max(1, Math.floor(view.width > 0
                                                           ? view.width / view.gridCell : 1))

    property string openWithFile: ""

    readonly property var    clipPaths: view.sys.filesClipPaths
    readonly property string clipMode: view.sys.filesClipMode

    property var    selectedPaths: []
    readonly property int selectedCount: selectedPaths.length
    property int    anchorIndex: -1

    property bool   menuOpen: false
    property string menuPath: ""
    property bool   menuIsDir: false
    property string menuKind: "folder"   // "file" | "folder" | "trash"
    property real   menuX: 0
    property real   menuY: 0

    property string dialogMode: ""      // "rename" | "mkdir"

    property real listOpacity: 1
    property real listShift: 0
    Behavior on listShift { NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
    property int  navDir: 1

    ListModel { id: entries }
    ListModel { id: rawEntries }
    ListModel { id: places }
    ListModel { id: disks }
    ListModel { id: removables }
    ListModel { id: apps }

    readonly property string nixriot: "/run/current-system/sw/bin/nixriot"

    focus: true
    Component.onCompleted: {
        if (!view.dir.length && view.sys.filesStartDir.length) {
            view.dir = view.sys.filesStartDir;
            view.sys.filesStartDir = "";
        }
        if (!view.dir.length) view.dir = view.sys.filesDir;
        forceActiveFocus();
        loadPlaces();
        reload();
    }

    Process {
        id: pList
        stdout: SplitParser {
            onRead: line => {
                var p = line.trim().split("|");
                if (p.length < 5) return;
                rawEntries.append({
                    eType: p[0], eName: p[1],
                    eSize: parseInt(p[2]) || 0,
                    eTime: parseInt(p[3]) || 0,
                    eMime: p[4]
                });
            }
        }
        onRunningChanged: if (!running) view.applyFilter()
    }

    Process {
        id: pPlaces
        command: [view.nixriot, "files", "places"]
        stdout: SplitParser {
            onRead: line => {
                var p = line.trim().split("|");
                if (p.length < 3) return;
                places.append({ pKey: p[0], pPath: p[1], pLabel: p[2] });
            }
        }
        onRunningChanged: if (!running) view.appendPinnedPlaces()
    }

    Process {
        id: pApps
        stdout: SplitParser {
            onRead: line => {
                var p = line.trim().split("|");
                if (p.length < 3) return;
                apps.append({ aFile: p[0], aName: p[1], aIcon: p[2] });
            }
        }
    }

    property var opQueue: []

    Process {
        id: pAction
        onRunningChanged: {
            if (running) return;
            if (view.opQueue.length > 0) {
                var q = view.opQueue.slice();
                var next = q.shift();
                view.opQueue = q;
                view.startOp(next.args, next.note);
                return;
            }
            view.refresh();
            view.countTrash();
            view.selfChange = true;
            view.sys.filesChanged();
            view.selfChange = false;
        }
    }
    property bool selfChange: false
    Connections {
        target: view.sys
        ignoreUnknownSignals: true
        function onFilesChanged() {
            if (view.selfChange || pAction.running) return;
            view.refresh();
            view.countTrash();
        }
    }

    property int trashCount: 0
    readonly property string trashDir:
        (Quickshell.env("XDG_DATA_HOME") || (Quickshell.env("HOME") + "/.local/share"))
        + "/Trash/files"
    readonly property bool inTrash: view.dir === view.trashDir

    Process {
        id: pTrashCount
        command: [view.nixriot, "files", "trashcount"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: view.trashCount = parseInt(text.trim()) || 0
        }
    }

    Process {
        id: pDisks
        command: [view.nixriot, "files", "disks"]
        stdout: StdioCollector {
            onStreamFinished: {
                var lines = text.split("\n");
                var d = [], r = [];
                for (var i = 0; i < lines.length; i++) {
                    var p = lines[i].split("|");
                    if (p.length < 6) continue;
                    var row = {
                        dPath: p[1], dLabel: p[2],
                        dSize: parseFloat(p[3]) || 0,
                        dUsed: parseFloat(p[4]) || 0,
                        dDev: p[5]
                    };
                    if (p[0] === "removable") r.push(row); else d.push(row);
                }
                view.syncDisks(disks, d);
                view.syncDisks(removables, r);
            }
        }
    }

    Process {
        id: pMount
        property string targetDev: ""
        command: [view.nixriot, "files", "mountdisk", targetDev]
        stdout: StdioCollector {
            onStreamFinished: {
                var mp = text.trim();
                view.reloadDisks();
                if (mp.length > 0) {
                    view.go(mp);
                }
            }
        }
    }
    function mountDisk(dev) {
        if (!dev || dev.length === 0) return;
        pMount.targetDev = dev;
        pMount.running = false;
        pMount.running = true;
    }

    Process {
        id: pEject
        property string targetItem: ""
        property string targetLabel: ""
        command: [view.nixriot, "files", "ejectdisk", targetItem]
        stdout: StdioCollector {
            onStreamFinished: {
                var t = String(text).trim();
                view.reloadDisks();
                if (t.indexOf("ERROR busy") >= 0) {
                    view.say(view.sys.tr("Drive is busy — close files opened from it"));
                    return;
                }
                if (t.indexOf("ERROR") >= 0) {
                    view.say(view.sys.tr("Couldn't eject the drive"));
                    return;
                }
                view.say(view.sys.tr("Safe to remove: ") + pEject.targetLabel);
                if (pEject.targetItem.length > 0 && view.dir.indexOf(pEject.targetItem) === 0)
                    view.go(Quickshell.env("HOME"));
            }
        }
    }
    function ejectDisk(dev, path, label) {
        closeMenu();
        if (view.sys.fileOpActive) {
            view.say(view.sys.tr("Wait for copying to finish"));
            return;
        }
        pEject.targetItem = path && path.length > 0 ? path : dev;
        pEject.targetLabel = label || "";
        view.say(view.sys.tr("Ejecting…"));
        pEject.running = false;
        pEject.running = true;
    }
    function unmountDisk(path) {
        closeMenu();
        run([view.nixriot, "files", "unmountdisk", path],
            view.sys.tr("Disconnected"));
        if (view.dir.indexOf(path) === 0) view.go(Quickshell.env("HOME"));
        diskRefresh.restart();
    }
    Timer { id: diskRefresh; interval: 600; onTriggered: view.reloadDisks() }

    property string menuDiskDev: ""
    property string menuDiskPath: ""
    property string menuDiskLabel: ""
    property bool   menuDiskRemovable: false
    function openDiskMenu(row, removable, x, y) {
        view.menuDiskDev = row.dDev;
        view.menuDiskPath = row.dPath || "";
        view.menuDiskLabel = row.dLabel;
        view.menuDiskRemovable = removable;
        view.openMenu("", false, x, y, "disk");
    }

    function syncDisks(model, rows) {
        if (model.count !== rows.length) {
            model.clear();
            for (var i = 0; i < rows.length; i++) model.append(rows[i]);
            return;
        }
        for (var j = 0; j < rows.length; j++) {
            var cur = model.get(j);
            if (cur.dDev !== rows[j].dDev || cur.dPath !== rows[j].dPath || cur.dLabel !== rows[j].dLabel) {
                model.set(j, rows[j]);
                continue;
            }
            if (cur.dUsed !== rows[j].dUsed) model.setProperty(j, "dUsed", rows[j].dUsed);
            if (cur.dSize !== rows[j].dSize) model.setProperty(j, "dSize", rows[j].dSize);
        }
    }
    function reloadDisks() { pDisks.running = false; pDisks.running = true; }
    Timer {
        interval: 6000
        running: true
        repeat: true
        triggeredOnStart: true
        onTriggered: view.reloadDisks()
    }
    Connections {
        target: view.sys
        ignoreUnknownSignals: true
        function onDisksChanged() { view.reloadDisks(); }
    }

    function human(b) {
        if (!b || b <= 0) return "";
        var u = ["B", "KB", "MB", "GB", "TB"];
        var i = 0;
        while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
        return (b >= 100 || i < 2 ? Math.round(b) : b.toFixed(1)) + " " + u[i];
    }
    function countTrash() { pTrashCount.running = false; pTrashCount.running = true; }

    function emptyTrash() {
        closeMenu();
        runLong([view.nixriot, "files", "emptytrash"],
                 undefined, view.sys.tr("Emptying trash"));
    }

    function loadPlaces() {
        places.clear();
        pPlaces.running = false;
        pPlaces.running = true;
    }

    property bool   silentReload: false
    property string keepName: ""
    property real   keepY: 0
    property string focusName: ""

    function reload() {
        view.silentReload = false;
        rawEntries.clear();
        entries.clear();
        view.listOpacity = 0;
        view.listShift = 22 * view.navDir;
        view._list();
    }
    function refresh() {
        if (pList.running) return;
        view.silentReload = true;
        view.keepName = (view.current >= 0 && view.current < entries.count)
                        ? entries.get(view.current).eName : "";
        view.keepY = view.mode === "grid" ? grid.contentY : list.contentY;
        rawEntries.clear();
        view._list();
    }
    function _list() {
        pList.command = [view.nixriot, "files", "list", view.dir,
                         view.sys.cfg.filesHidden ? "hidden" : ""];
        pList.running = false;
        pList.running = true;
        view.sys.filesDir = view.dir;
    }

    function applyFilter() {
        var silent = view.silentReload;
        view.silentReload = false;
        var keep = silent ? view.keepName : "";
        entries.clear();
        view.listOpacity = 1;
        view.listShift = 0;
        var f = view.filter.toLowerCase();
        var rows = [];
        for (var i = 0; i < rawEntries.count; i++) {
            var e = rawEntries.get(i);
            if (f.length && e.eName.toLowerCase().indexOf(f) < 0) continue;
            rows.push({ eType: e.eType, eName: e.eName, eSize: e.eSize,
                        eTime: e.eTime, eMime: e.eMime });
        }
        rows.sort(view.compare);
        for (var j = 0; j < rows.length; j++) entries.append(rows[j]);

        var want = view.focusName.length ? view.focusName : keep;
        var idx = 0;
        if (want.length) {
            for (var k = 0; k < rows.length; k++) if (rows[k].eName === want) { idx = k; break; }
        }
        if (silent) {
            var names = {};
            for (var n = 0; n < rows.length; n++) names[view.fullPath(rows[n].eName)] = true;
            var sel = view.selectedPaths.filter(function (x) { return names[x]; });
            if (sel.length !== view.selectedPaths.length) view.selectedPaths = sel;
            var fl = view.mode === "grid" ? grid : list;
            fl.contentY = Math.max(0, Math.min(view.keepY, fl.contentHeight - fl.height));
        } else {
            view.clearSelection();
        }
        view.current = idx;
        if (view.focusName.length) {
            view.selectSingle(view.fullPath(view.focusName), idx);
            view.focusName = "";
        }
    }

    function compare(a, b) {
        if (view.foldersFirst && a.eType !== b.eType)
            return a.eType === "d" ? -1 : 1;

        var r = 0;
        if (view.sortBy === "time") r = a.eTime - b.eTime;
        else if (view.sortBy === "size") r = a.eSize - b.eSize;
        else if (view.sortBy === "type") {
            var ea = view.extOf(a), eb = view.extOf(b);
            r = ea < eb ? -1 : ea > eb ? 1 : 0;
        }
        if (r === 0) {
            var na = a.eName.toLowerCase(), nb = b.eName.toLowerCase();
            r = na < nb ? -1 : na > nb ? 1 : 0;
            if (view.sortBy !== "name") return r;
        }
        return view.sortDesc ? -r : r;
    }
    function extOf(e) {
        if (e.eType === "d") return "";
        var i = e.eName.lastIndexOf(".");
        return i > 0 ? e.eName.substring(i + 1).toLowerCase() : "";
    }
    function setSort(k) {
        if (view.sortBy === k) view.sortDesc = !view.sortDesc;
        else { view.sortBy = k; view.sortDesc = (k === "time" || k === "size"); }
        view.applyFilter();
    }

    function timeText(e) {
        if (!e.eTime) return "";
        var d = new Date(e.eTime * 1000);
        var now = new Date();
        var fmt = d.getFullYear() === now.getFullYear() ? "d MMM, hh:mm" : "d MMM yyyy";
        return Qt.formatDateTime(d, fmt);
    }

    function go(path) {
        view.navDir = path.length < view.dir.length ? -1 : 1;
        view.filter = "";
        view.dir = path;
        view.openWithFile = "";
        view.reload();
    }
    function up() {
        if (view.dir === "/") return;
        var p = view.dir.replace(/\/+$/, "");
        var i = p.lastIndexOf("/");
        go(i <= 0 ? "/" : p.slice(0, i));
    }

    function isMedia(e) {
        var m = String(e.eMime);
        return m.indexOf("image/") === 0 || m.indexOf("video/") === 0;
    }

    function activate(i) {
        if (i < 0 || i >= entries.count) return;
        var e = entries.get(i);
        var full = (view.dir === "/" ? "" : view.dir) + "/" + e.eName;
        if (e.eType === "d") { go(full); return; }
        if (view.pickerMode) { view.filePicked(full); return; }
        if (view.sys.wallpaperPickMode) {
            var m = String(e.eMime);
            if (m.indexOf("image/") === 0) { view.sys.finishWallpaperPick(full); return; }
        }
        if (view.isMedia(e)) { view.sys.openMedia(full); return; }
        view.openWithFile = full;
        apps.clear();
        pApps.command = [view.nixriot, "files", "apps", full];
        pApps.running = false;
        pApps.running = true;
    }

    function openWith(desktopFile) {
        if (!view.openWithFile.length) return;
        view.sys.openFileWith(view.openWithFile, desktopFile || "");
        view.openWithFile = "";
        view.leave();
    }

    function trashCurrent() {
        if (view.current < 0 || view.current >= entries.count) return;
        var e = entries.get(view.current);
        var full = (view.dir === "/" ? "" : view.dir) + "/" + e.eName;
        runLong([view.nixriot, "files", "trash", full],
                undefined, view.sys.tr("Deleting: ") + e.eName);
    }
    Timer { id: statusClear; interval: 2600; onTriggered: view.status = "" }

    function say(msg) { view.status = msg; statusClear.restart(); }

    function fullPath(name) {
        return (view.dir === "/" ? "" : view.dir) + "/" + name;
    }
    function currentPath() {
        if (view.current < 0 || view.current >= entries.count) return "";
        return view.fullPath(entries.get(view.current).eName);
    }
    function baseName(p) { return String(p).split("/").pop(); }

    function placeLabel(key, fallback) {
        switch (key) {
            case "home":      return view.sys.tr("Home");
            case "downloads": return view.sys.tr("Downloads");
            case "documents": return view.sys.tr("Documents");
            case "pictures":  return view.sys.tr("Pictures");
            case "videos":    return view.sys.tr("Videos");
            case "recordings": return view.sys.tr("Recordings");
            case "music":     return view.sys.tr("Music");
            case "desktop":   return view.sys.tr("Desktop");
            case "trash":     return view.sys.tr("Trash");
            case "root":      return view.sys.tr("System");
        }
        return fallback;
    }

    function pinnedPaths() {
        var raw = String(view.sys.cfg.filesPinned || "[]");
        var arr = [];
        try { arr = JSON.parse(raw); } catch (e) { arr = []; }
        if (!Array.isArray(arr)) return [];
        var out = [];
        for (var i = 0; i < arr.length; i++) {
            var p = String(arr[i] || "");
            if (p.length && out.indexOf(p) === -1) out.push(p);
        }
        return out;
    }
    function savePinned(arr) {
        view.sys.cfg.filesPinned = JSON.stringify(arr);
        view.sys.saveCfg();
    }
    function isPinned(path) {
        return view.pinnedPaths().indexOf(String(path)) !== -1;
    }
    function sidebarHasPath(path) {
        var p = String(path);
        for (var i = 0; i < places.count; i++) {
            if (String(places.get(i).pPath) === p) return true;
        }
        return false;
    }
    function appendPinnedPlaces() {
        var pins = view.pinnedPaths();
        for (var i = 0; i < pins.length; i++) {
            var p = pins[i];
            if (view.sidebarHasPath(p)) continue;
            var at = places.count;
            for (var j = 0; j < places.count; j++) {
                if (String(places.get(j).pKey) === "trash") { at = j; break; }
            }
            places.insert(at, { pKey: "pin", pPath: p, pLabel: view.baseName(p) || p });
        }
    }
    function pinPath(path) {
        var p = String(path || "");
        if (p.charAt(0) !== "/" || view.sidebarHasPath(p)) return;
        var arr = view.pinnedPaths();
        arr.push(p);
        view.savePinned(arr);
        view.loadPlaces();
    }
    function unpinPath(path) {
        var p = String(path || "");
        var arr = view.pinnedPaths();
        var out = [];
        for (var i = 0; i < arr.length; i++) {
            if (arr[i] !== p) out.push(arr[i]);
        }
        view.savePinned(out);
        view.loadPlaces();
    }

    function startOp(args, note) {
        pAction.command = args;
        pAction.running = true;
        if (note !== undefined) view.say(note);
    }
    function run(args, note) {
        if (pAction.running) {
            var q = view.opQueue.slice();
            q.push({ args: args, note: note });
            view.opQueue = q;
            if (note !== undefined) view.say(note);
            return;
        }
        view.startOp(args, note);
    }

    function runLong(args, note, label) {
        view.sys.runFileOp(args, label);
        if (note !== undefined) view.say(note);
    }

    function openMenu(path, isDir, x, y, kind) {
        view.menuPath = path;
        view.menuIsDir = isDir;
        view.menuKind = kind !== undefined ? kind : (path.length ? "file" : "folder");
        view.menuX = Math.max(0, x);
        view.menuY = Math.max(0, y);
        view.menuOpen = true;
    }
    function closeMenu() { view.menuOpen = false; }

    function doOpen(path) {
        if (!path.length) return;
        closeMenu();
        for (var i = 0; i < entries.count; i++) {
            if (view.fullPath(entries.get(i).eName) === path) { view.activate(i); return; }
        }
    }
    function doOpenWith(path) {
        if (!path.length) return;
        closeMenu();
        view.openWithFile = path;
        apps.clear();
        pApps.command = [view.nixriot, "files", "apps", path];
        pApps.running = false;
        pApps.running = true;
    }
    function isSelected(path) {
        return view.selectedPaths.indexOf(path) !== -1;
    }
    function toggleSelection(path, idx) {
        var copy = view.selectedPaths.slice();
        var i = copy.indexOf(path);
        if (i !== -1) copy.splice(i, 1);
        else copy.push(path);
        view.selectedPaths = copy;
        if (idx !== undefined) view.anchorIndex = idx;
    }
    function selectSingle(path, idx) {
        view.selectedPaths = [path];
        if (idx !== undefined) view.anchorIndex = idx;
    }
    function selectRange(targetIdx) {
        if (view.anchorIndex < 0) view.anchorIndex = view.current;
        var start = Math.min(view.anchorIndex, targetIdx);
        var end = Math.max(view.anchorIndex, targetIdx);
        var res = [];
        for (var i = start; i <= end; i++) {
            if (i >= 0 && i < entries.count) {
                res.push(view.fullPath(entries.get(i).eName));
            }
        }
        view.selectedPaths = res;
    }
    function selectAll() {
        var res = [];
        for (var i = 0; i < entries.count; i++) {
            res.push(view.fullPath(entries.get(i).eName));
        }
        view.selectedPaths = res;
    }
    function clearSelection() {
        view.selectedPaths = [];
        view.anchorIndex = -1;
    }
    function updateSelectionByRect(rx, ry, rw, rh) {
        var rectX2 = rx + rw;
        var rectY2 = ry + rh;
        var matched = [];

        if (view.mode === "list") {
            var rowH = 42;
            var scrollY = list.contentY;
            for (var i = 0; i < entries.count; i++) {
                var itemY = i * rowH - scrollY;
                var itemY2 = itemY + rowH;
                if (itemY2 >= ry && itemY <= rectY2) {
                    matched.push(view.fullPath(entries.get(i).eName));
                }
            }
        } else {
            var cols = view.gridCols;
            var cellW = grid.cellWidth;
            var cellH = grid.cellHeight;
            var scrollY = grid.contentY;
            for (var j = 0; j < entries.count; j++) {
                var colIdx = j % cols;
                var rowIdx = Math.floor(j / cols);
                var itemX = colIdx * cellW;
                var itemX2 = itemX + cellW;
                var itemY = rowIdx * cellH - scrollY;
                var itemY2 = itemY + cellH;

                if (itemX2 >= rx && itemX <= rectX2 && itemY2 >= ry && itemY <= rectY2) {
                    matched.push(view.fullPath(entries.get(j).eName));
                }
            }
        }
        view.selectedPaths = matched;
    }

    function isArchive(path) {
        if (!path) return false;
        var l = String(path).toLowerCase();
        return l.endsWith(".zip") || l.endsWith(".tar.gz") || l.endsWith(".tgz")
            || l.endsWith(".tar.xz") || l.endsWith(".txz") || l.endsWith(".tar.bz2")
            || l.endsWith(".tbz2") || l.endsWith(".tar.zst") || l.endsWith(".tar")
            || l.endsWith(".7z") || l.endsWith(".rar") || l.endsWith(".gz")
            || l.endsWith(".xz") || l.endsWith(".zst") || l.endsWith(".bz2")
            || l.endsWith(".iso");
    }
    function archiveFolderName(path) {
        var name = view.baseName(path);
        name = name.replace(/\.(tar\.(gz|xz|bz2|zst)|tgz|txz|tbz2|zip|7z|rar|iso|gz|xz|zst|bz2)$/i, "");
        return name || "extracted";
    }
    function hasArchiveSelected() {
        for (var i = 0; i < view.selectedPaths.length; i++) {
            if (view.isArchive(view.selectedPaths[i])) return true;
        }
        return false;
    }
    function doExtractHere(path) {
        closeMenu();
        runLong([view.nixriot, "files", "extract", path, view.dir],
                view.sys.tr("Extracted: ") + view.baseName(path),
                view.baseName(path));
    }
    function doExtractToFolder(path) {
        closeMenu();
        var folder = view.dir + "/" + view.archiveFolderName(path);
        runLong([view.nixriot, "files", "extract", path, folder],
                view.sys.tr("Extracted to ") + view.archiveFolderName(path) + "/",
                view.baseName(path));
    }
    function doExtractAllSelected(toSubfolders) {
        closeMenu();
        var paths = view.selectedPaths.filter(view.isArchive);
        if (!paths.length && view.isArchive(view.menuPath)) paths = [view.menuPath];
        if (!paths.length) return;
        for (var i = 0; i < paths.length; i++) {
            var p = paths[i];
            var dst = toSubfolders ? (view.dir + "/" + view.archiveFolderName(p)) : view.dir;
            view.runLong([view.nixriot, "files", "extract", p, dst],
                         view.sys.tr("Extracted: ") + view.baseName(p),
                         view.baseName(p));
        }
    }

    function doCopy(path) {
        var targets = (view.selectedCount > 0 && (path === "" || view.isSelected(path)))
                    ? view.selectedPaths.slice()
                    : (path ? [path] : []);
        if (!targets.length) return;
        view.sys.setFilesClip(targets, "copy");
        closeMenu();
        if (targets.length === 1) {
            view.say(view.sys.tr("Copied: ") + view.baseName(targets[0]));
        } else {
            view.say(view.sys.tr("Files copied: ") + targets.length);
        }
    }
    function doCut(path) {
        var targets = (view.selectedCount > 0 && (path === "" || view.isSelected(path)))
                    ? view.selectedPaths.slice()
                    : (path ? [path] : []);
        if (!targets.length) return;
        view.sys.setFilesClip(targets, "cut");
        closeMenu();
        if (targets.length === 1) {
            view.say(view.sys.tr("Cut: ") + view.baseName(targets[0]));
        } else {
            view.say(view.sys.tr("Files cut: ") + targets.length);
        }
    }
    function doPaste(dest) {
        if (!view.clipPaths.length) return;
        closeMenu();
        var move = view.clipMode === "cut";
        view.dropX = 0; view.dropY = 0;
        view.transfer(view.clipPaths.slice(), dest || view.dir, move);
        if (move) view.sys.setFilesClip([], "");
    }
    function doCopyPath(path) {
        var targets = (view.selectedCount > 0 && (path === "" || view.isSelected(path)))
                    ? view.selectedPaths.slice()
                    : (path ? [path] : []);
        if (!targets.length) return;
        closeMenu();
        var text = targets.join("\n");
        run(["sh", "-c", "printf '%s' \"$1\" | wl-copy", "_", text],
            view.sys.tr("Path copied"));
    }
    function doTrash(path) {
        var targets = (view.selectedCount > 0 && (path === "" || view.isSelected(path)))
                    ? view.selectedPaths.slice()
                    : (path ? [path] : []);
        if (!targets.length) return;
        closeMenu();
        var cmd = [view.nixriot, "files", "trash"].concat(targets);
        var label = targets.length === 1 ? view.baseName(targets[0])
                                         : (targets.length + " " + view.sys.tr("files"));
        runLong(cmd, undefined, view.sys.tr("Deleting: ") + label);
        view.clearSelection();
    }

    property bool  propsOpen: false
    property var   propsData: ({})
    property string propsPath: ""
    function showProps(path) {
        closeMenu();
        view.propsPath = path;
        view.propsData = ({});
        pProps.command = ["/run/current-system/sw/bin/nixriot", "props", path];
        pProps.running = true;
        view.propsOpen = true;
    }
    Process {
        id: pProps
        stdout: StdioCollector {
            onStreamFinished: {
                var o = {};
                var lines = text.split("\n");
                for (var i = 0; i < lines.length; i++) {
                    var t = lines[i].split("\t");
                    if (t.length >= 2) o[t[0]] = t.slice(1).join("\t");
                }
                view.propsData = o;
            }
        }
    }
    function fmtDuration(sec) {
        var s = Math.floor(parseFloat(sec) || 0);
        var h = Math.floor(s / 3600); s -= h * 3600;
        var m = Math.floor(s / 60); s -= m * 60;
        var p2 = function (n) { return n < 10 ? "0" + n : "" + n; };
        return (h > 0 ? h + ":" + p2(m) : m) + ":" + p2(s);
    }
    function startRename(path) {
        closeMenu();
        view.menuPath = path;
        view.dialogMode = "rename";
        dialogField.text = view.baseName(path);
        dialogField.selectAll();
        dialogFocus.restart();
    }
    function startMkdir() {
        closeMenu();
        view.dialogMode = "mkdir";
        dialogField.text = view.sys.tr("New folder");
        dialogField.selectAll();
        dialogFocus.restart();
    }
    function confirmDialog() {
        var name = dialogField.text.trim();
        var mode = view.dialogMode;
        view.dialogMode = "";
        view.forceActiveFocus();
        if (!name.length) return;
        view.focusName = name;
        if (mode === "rename")
            run([view.nixriot, "files", "rename", view.menuPath, name],
                view.sys.tr("Renamed"));
        else if (mode === "mkdir")
            run([view.nixriot, "files", "mkdir", view.dir, name],
                view.sys.tr("Folder created"));
    }
    function cancelDialog() {
        view.dialogMode = "";
        view.forceActiveFocus();
    }
    Timer { id: dialogFocus; interval: 40; onTriggered: dialogField.forceActiveFocus() }

    Keys.onEscapePressed: {
        if (view.dialogMode.length) { view.cancelDialog(); return; }
        if (view.menuOpen) { view.closeMenu(); return; }
        if (view.selectedCount > 0) { view.clearSelection(); return; }
        if (view.openWithFile.length) { view.openWithFile = ""; return; }
        if (view.filter.length) { view.filter = ""; applyFilter(); return; }
        view.leave();
    }
    function step(delta) {
        var n = entries.count;
        if (n === 0) return;
        view.current = Math.max(0, Math.min(n - 1, view.current + delta));
    }
    function pageStep(dir) {
        if (view.mode === "grid") {
            var rows = Math.max(1, Math.floor(grid.height / grid.cellHeight));
            view.step(dir * rows * view.gridCols);
        } else {
            view.step(dir * Math.max(1, Math.floor(list.height / 42)));
        }
    }
    Keys.onUpPressed: {
        if (view.dialogMode.length) return;
        view.openWithFile.length ? appList.step(-1)
                                 : view.step(view.mode === "grid" ? -view.gridCols : -1);
    }
    Keys.onDownPressed: {
        if (view.dialogMode.length) return;
        view.openWithFile.length ? appList.step(1)
                                 : view.step(view.mode === "grid" ? view.gridCols : 1);
    }
    Keys.onLeftPressed: {
        if (view.dialogMode.length) return;
        if (view.mode === "grid") view.step(-1);
    }
    Keys.onRightPressed: {
        if (view.dialogMode.length) return;
        if (view.mode === "grid") view.step(1);
    }
    Keys.onReturnPressed: {
        if (view.dialogMode.length) return;
        view.openWithFile.length ? view.openWith(appList.currentFile())
                                 : view.activate(view.current);
    }
    Keys.onEnterPressed: {
        if (view.dialogMode.length) return;
        view.openWithFile.length ? view.openWith(appList.currentFile())
                                 : view.activate(view.current);
    }
    Keys.onPressed: event => {
        if (event.key === Qt.Key_PageUp)   { if (!view.dialogMode.length) view.pageStep(-1); event.accepted = true; return; }
        if (event.key === Qt.Key_PageDown) { if (!view.dialogMode.length) view.pageStep(1);  event.accepted = true; return; }
        if (event.key === Qt.Key_Home)     { if (!view.dialogMode.length) view.current = 0;   event.accepted = true; return; }
        if (event.key === Qt.Key_End)      { if (!view.dialogMode.length) view.current = Math.max(0, entries.count - 1); event.accepted = true; return; }
        if (event.key === Qt.Key_Backspace) {
            if (view.filter.length) {
                view.filter = view.filter.slice(0, -1);
                applyFilter();
            } else {
                view.up();
            }
            event.accepted = true;
            return;
        }
        if (event.key === Qt.Key_Delete) {
            if (view.selectedCount > 0) {
                view.doTrash("");
            } else {
                view.trashCurrent();
            }
            event.accepted = true;
            return;
        }
        if (event.modifiers & Qt.ControlModifier) {
            if (event.key === Qt.Key_A) { view.selectAll(); event.accepted = true; return; }
            var p = view.selectedCount > 0 ? "" : view.currentPath();
            if (event.key === Qt.Key_C) { view.doCopy(p); event.accepted = true; return; }
            if (event.key === Qt.Key_X) { view.doCut(p); event.accepted = true; return; }
            if (event.key === Qt.Key_V) { view.doPaste(); event.accepted = true; return; }
            if (event.key === Qt.Key_N) { view.startMkdir(); event.accepted = true; return; }
            return;
        }
        if (event.key === Qt.Key_F2) {
            var r = view.currentPath();
            if (r.length) view.startRename(r);
            event.accepted = true;
            return;
        }
        if (event.key === Qt.Key_F5) {
            view.refresh();
            event.accepted = true;
            return;
        }
        if (event.text.length === 1 && event.text >= " ") {
            view.filter += event.text;
            applyFilter();
            event.accepted = true;
        }
    }

    function iconFor(e) {
        if (e.eType === "d") return String.fromCodePoint(0xF024B);   // folder
        var m = String(e.eMime);
        if (m.indexOf("image/") === 0) return String.fromCodePoint(0xF021F);
        if (m.indexOf("video/") === 0) return String.fromCodePoint(0xF022B);
        if (m.indexOf("audio/") === 0) return String.fromCodePoint(0xF0388);
        if (m === "application/pdf") return String.fromCodePoint(0xF0226);
        if (m.indexOf("text/") === 0) return String.fromCodePoint(0xF0219);
        if (m.indexOf("zip") >= 0 || m.indexOf("tar") >= 0 || m.indexOf("compress") >= 0)
            return String.fromCodePoint(0xF05C0);
        return String.fromCodePoint(0xF0224);                        // generic file
    }

    function sizeText(e) {
        if (e.eType === "d") return "";
        var s = e.eSize;
        if (s < 1024) return s + " B";
        if (s < 1024 * 1024) return (s / 1024).toFixed(0) + " KB";
        if (s < 1024 * 1024 * 1024) return (s / 1048576).toFixed(1) + " MB";
        return (s / 1073741824).toFixed(2) + " GB";
    }

    component MenuItem: Rectangle {
        id: menuitem

        property string glyph: ""
        property string label: ""
        property bool danger: false
        property bool enabledItem: true
        signal chosen()

        width: parent ? parent.width : 0
        height: 34
        radius: 9
        color: itemMa.containsMouse && enabledItem
               ? (danger ? Qt.rgba(0.94, 0.27, 0.27, 0.18) : view.sys.colHover)
               : "transparent"
        opacity: enabledItem ? 1 : 0.35
        Behavior on color { ColorAnimation { duration: 110 } }

        Row {
            anchors.verticalCenter: parent.verticalCenter
            anchors.left: parent.left
            anchors.leftMargin: 11
            spacing: 10

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: menuitem.glyph
                color: menuitem.danger ? view.sys.colCrit : view.sys.colMuted
                font { family: view.sys.fontFam; pixelSize: 14 }
            }
            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: menuitem.label
                color: menuitem.danger ? view.sys.colCrit : view.sys.colFg
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2 }
            }
        }

        MouseArea {
            id: itemMa
            anchors.fill: parent
            hoverEnabled: true
            enabled: parent.enabledItem
            cursorShape: Qt.PointingHandCursor
            onClicked: parent.chosen()
        }
    }

    component DiskSection: ColumnLayout {
        id: sec
        property string title: ""
        property var items: null
        property bool removable: false

        Layout.fillWidth: true
        Layout.topMargin: 8
        spacing: 3
        visible: items && items.count > 0

        Text {
            Layout.leftMargin: 10
            Layout.bottomMargin: 2
            text: sec.title
            color: Qt.rgba(1, 1, 1, 0.32)
            font {
                family: view.sys.fontFam; pixelSize: view.sys.fontSize - 5
                bold: true; capitalization: Font.AllUppercase; letterSpacing: 1
            }
        }

        Repeater {
            model: sec.items

            Rectangle {
                id: disk
                required property var model
                readonly property bool mounted: disk.model.dPath && disk.model.dPath.length > 0
                readonly property bool active: mounted && view.dir === disk.model.dPath
                readonly property real frac: (mounted && disk.model.dSize > 0)
                                             ? disk.model.dUsed / disk.model.dSize : 0
                readonly property int pct: Math.round(disk.frac * 100)

                Layout.fillWidth: true
                Layout.preferredHeight: disk.model.dSize > 0 ? 58 : 34
                radius: 12
                color: diskMa.containsMouse ? view.sys.colHover
                     : (disk.active ? Qt.rgba(1, 1, 1, 0.07) : "transparent")
                Behavior on color { ColorAnimation { duration: 130 } }

                ColumnLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 10
                    anchors.rightMargin: 10
                    anchors.topMargin: 5
                    anchors.bottomMargin: 5
                    spacing: 3

                    RowLayout {
                        Layout.fillWidth: true
                        spacing: 9
                        Glyph {
                            Layout.preferredWidth: 20
                            Layout.preferredHeight: 20
                            Layout.alignment: Qt.AlignVCenter
                            glyph: String.fromCodePoint(
                                      disk.model.dDev === "mtp" ? 0xF011C
                                    : sec.removable ? 0xF129B
                                                    : 0xF02CA)
                            color: disk.active ? view.sys.colOn : (disk.mounted ? view.sys.colMuted : Qt.rgba(1, 1, 1, 0.35))
                            fontFam: view.sys.fontFam
                            size: 16
                        }
                        Text {
                            Layout.fillWidth: true
                            Layout.alignment: Qt.AlignVCenter
                            text: disk.model.dLabel
                            color: disk.active ? view.sys.colFg : (disk.mounted ? view.sys.colFg : Qt.rgba(1, 1, 1, 0.65))
                            elide: Text.ElideRight
                            font {
                                family: view.sys.fontFam
                                pixelSize: view.sys.fontSize - 2
                                bold: disk.active
                            }
                        }
                        Rectangle {
                            visible: sec.removable && disk.mounted && (diskMa.containsMouse || ejectMa.containsMouse)
                            Layout.preferredWidth: 20
                            Layout.preferredHeight: 20
                            radius: 5
                            color: ejectMa.containsMouse ? Qt.rgba(1, 1, 1, 0.16) : "transparent"
                            Behavior on color { ColorAnimation { duration: 120 } }
                            Text {
                                anchors.centerIn: parent
                                text: "⏏"
                                color: ejectMa.containsMouse ? view.sys.colCrit : Qt.rgba(1, 1, 1, 0.65)
                                font { family: view.sys.fontFam; pixelSize: 12; bold: true }
                            }
                            MouseArea {
                                id: ejectMa
                                anchors.fill: parent
                                hoverEnabled: true
                                cursorShape: Qt.PointingHandCursor
                                onClicked: view.ejectDisk(disk.model.dDev, disk.model.dPath, disk.model.dLabel)
                            }
                        }
                        Text {
                            visible: disk.mounted && disk.model.dSize > 0 && !(sec.removable && diskMa.containsMouse)
                            text: disk.pct + "%"
                            color: disk.pct >= 96 ? view.sys.colCrit
                                                  : Qt.rgba(1, 1, 1, 0.42)
                            font {
                                family: view.sys.fontFam
                                pixelSize: view.sys.fontSize - 6
                                bold: true
                            }
                        }
                    }

                    Text {
                        Layout.fillWidth: true
                        visible: disk.model.dSize > 0
                        text: disk.mounted
                              ? (view.human(disk.model.dUsed) + " / " + view.human(disk.model.dSize))
                              : (view.human(disk.model.dSize) + " • " + view.sys.tr("Connect"))
                        color: disk.mounted ? Qt.rgba(1, 1, 1, 0.28) : view.sys.colOn
                        elide: Text.ElideRight
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 7 }
                    }

                    Rectangle {
                        visible: disk.mounted && disk.model.dSize > 0
                        Layout.fillWidth: true
                        Layout.preferredHeight: 3
                        radius: 2
                        color: Qt.rgba(1, 1, 1, 0.10)
                        Rectangle {
                            width: parent.width * Math.max(0, Math.min(1, disk.frac))
                            height: parent.height
                            radius: 2
                            color: disk.pct >= 96 ? view.sys.colCrit : view.sys.colOn
                            Behavior on width { NumberAnimation { duration: 240 } }
                        }
                    }
                }

                MouseArea {
                    id: diskMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    acceptedButtons: Qt.LeftButton | Qt.RightButton
                    onClicked: mouse => {
                        if (mouse.button === Qt.RightButton) {
                            var mp = mapToItem(view, mouse.x, mouse.y);
                            view.openDiskMenu(disk.model, sec.removable, mp.x, mp.y);
                            return;
                        }
                        if (disk.mounted) {
                            view.go(disk.model.dPath);
                        } else {
                            view.mountDisk(disk.model.dDev);
                        }
                    }
                }
            }
        }
    }

    Rectangle {
        z: 1
        width: 1
        x: 190 + 7
        y: col.y + headSep.y + headSep.height
        height: Math.max(0, view.height - y)
        color: Qt.rgba(1, 1, 1, 0.14)
        visible: !view.openWithFile.length && height > 0
    }

    ColumnLayout {
        id: col
        width: parent.width
        // Fill the page the loader gave us: the list takes what the header and the
        // status line leave, and scrolls. Sizing the column to its own content made
        // the page taller than the panel, and the rows past the panel's bottom were
        // unreachable.
        height: view.height
        spacing: 12

        RowLayout {
            Layout.fillWidth: true
            // The list is the part that gives up height when the panel is short;
            // this keeps the header and the search field at their own size.
            Layout.minimumHeight: 40
            spacing: 10

            Rectangle {
                Layout.preferredWidth: 40; Layout.preferredHeight: 40
                radius: 13
                color: upMa.containsMouse ? view.sys.colHover : Qt.rgba(1, 1, 1, 0.05)
                border.color: view.sys.colLine
                border.width: 1
                Behavior on color { ColorAnimation { duration: 140 } }

                Glyph {
                    anchors.fill: parent
                    glyph: String.fromCodePoint(0xF0143)   // chevron-up
                    color: view.sys.colFg
                    fontFam: view.sys.fontFam
                    size: view.sys.iconSize - 2
                }
                MouseArea {
                    id: upMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.up()
                }
            }

            ColumnLayout {
                Layout.fillWidth: true
                spacing: 0
                Text {
                    text: view.dir === Quickshell.env("HOME")
                          ? view.sys.tr("Home") : view.dir.split("/").pop() || "/"
                    color: view.sys.colFg
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 5; bold: true }
                }
                Text {
                    Layout.fillWidth: true
                    text: view.status.length ? view.status : view.dir
                    color: view.status.length ? view.sys.colOn : view.sys.colMuted
                    elide: Text.ElideMiddle
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                }
            }

            Rectangle {
                Layout.preferredWidth: 260
                Layout.preferredHeight: 38
                radius: 19
                color: Qt.rgba(1, 1, 1, 0.06)
                border.color: view.filter.length ? view.sys.colOn : view.sys.colLine
                border.width: 1
                Behavior on border.color { ColorAnimation { duration: 150 } }

                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 11
                    anchors.rightMargin: 11
                    spacing: 7
                    Text {
                        text: String.fromCodePoint(0xF0349)   // magnify
                        color: view.sys.colMuted
                        font { family: view.sys.fontFam; pixelSize: 13 }
                    }
                    Text {
                        Layout.fillWidth: true
                        text: view.filter.length ? view.filter : view.sys.tr("Just type")
                        color: view.filter.length ? view.sys.colFg : Qt.rgba(1, 1, 1, 0.30)
                        elide: Text.ElideRight
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 1 }
                    }
                }
            }

            Rectangle {
                Layout.preferredWidth: 76
                Layout.preferredHeight: 38
                radius: 19
                color: Qt.rgba(1, 1, 1, 0.06)
                border.color: view.sys.colLine
                border.width: 1

                Row {
                    anchors.centerIn: parent
                    spacing: 2

                    Repeater {
                        model: [
                            { id: "list", g: 0xF0279 },   // md-format_list_bulleted
                            { id: "grid", g: 0xF0A0E }    // md-view_grid_outline
                        ]

                        Rectangle {
                            required property var modelData
                            readonly property bool on: view.mode === modelData.id

                            width: 34; height: 30
                            radius: 15
                            color: on ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                                view.sys.colOn.b, 0.25)
                                 : (modeMa.containsMouse ? Qt.rgba(1, 1, 1, 0.08)
                                                         : "transparent")
                            Behavior on color { ColorAnimation { duration: 130 } }

                            Glyph {
                                anchors.centerIn: parent
                                glyph: String.fromCodePoint(parent.modelData.g)
                                color: parent.on ? view.sys.colOn : view.sys.colMuted
                                fontFam: view.sys.fontFam
                                size: 15
                            }

                            MouseArea {
                                id: modeMa
                                anchors.fill: parent
                                hoverEnabled: true
                                cursorShape: Qt.PointingHandCursor
                                onClicked: view.setMode(parent.modelData.id)
                            }
                        }
                    }
                }
            }
        }

        Rectangle {
            id: headSep
            Layout.fillWidth: true
            Layout.preferredHeight: 1
            color: view.sys.colLine
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 14
            visible: !view.openWithFile.length

            ColumnLayout {
                id: placesCol
                Layout.preferredWidth: 190
                Layout.maximumWidth: 190
                Layout.minimumWidth: 190
                Layout.alignment: Qt.AlignTop
                spacing: 3

                Repeater {
                    model: places
                    Rectangle {
                        id: place
                        required property var model
                        readonly property bool active: view.dir === place.model.pPath

                        Layout.fillWidth: true
                        Layout.preferredHeight: 38
                        radius: 12
                        color: placeMa.containsMouse ? view.sys.colHover
                             : (place.active ? Qt.rgba(1, 1, 1, 0.07) : "transparent")
                        Behavior on color { ColorAnimation { duration: 130 } }

                        RowLayout {
                            anchors.fill: parent
                            anchors.leftMargin: 10
                            spacing: 9
                            Glyph {
                                Layout.preferredWidth: 20
                                Layout.preferredHeight: 20
                                Layout.alignment: Qt.AlignVCenter
                                glyph: String.fromCodePoint(
                                          place.model.pKey === "home" ? 0xF02DC
                                        : place.model.pKey === "downloads" ? 0xF0179
                                        : place.model.pKey === "pictures" ? 0xF021F
                                        : place.model.pKey === "videos" ? 0xF022B
                                        : place.model.pKey === "recordings" ? 0xF022B
                                        : place.model.pKey === "music" ? 0xF0388
                                        : place.model.pKey === "documents" ? 0xF0219
                                        : place.model.pKey === "trash" ? 0xF0A79
                                        : place.model.pKey === "root" ? 0xF02CA
                                        : place.model.pKey === "pin" ? 0xF0403
                                                                     : 0xF024B)
                                color: (place.model.pKey === "trash" && view.trashCount > 0)
                                       ? view.sys.colCrit
                                       : (place.active ? view.sys.colOn : view.sys.colMuted)
                                fontFam: view.sys.fontFam
                                size: 16
                            }
                            Text {
                                Layout.fillWidth: true
                                Layout.alignment: Qt.AlignVCenter
                                text: view.placeLabel(place.model.pKey, place.model.pLabel)
                                color: place.active ? view.sys.colFg : view.sys.colMuted
                                elide: Text.ElideRight
                                font {
                                    family: view.sys.fontFam
                                    pixelSize: view.sys.fontSize - 1
                                    bold: place.active
                                }
                            }
                            Text {
                                visible: place.model.pKey === "trash" && view.trashCount > 0
                                Layout.alignment: Qt.AlignVCenter
                                text: String(view.trashCount)
                                color: (place.model.pKey === "trash" && view.trashCount > 0)
                                       ? view.sys.colCrit : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                            }
                        }
                        MouseArea {
                            id: placeMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            acceptedButtons: Qt.LeftButton | Qt.RightButton
                            onClicked: mouse => {
                                if (mouse.button === Qt.RightButton) {
                                    var p = mapToItem(view, mouse.x, mouse.y);
                                    if (place.model.pKey === "trash") {
                                        view.openMenu("", true, p.x, p.y, "trash");
                                    } else if (place.model.pKey === "pin") {
                                        view.clearSelection();
                                        view.openMenu(place.model.pPath, true, p.x, p.y);
                                    }
                                    return;
                                }
                                view.go(place.model.pPath);
                            }
                        }
                    }
                }

                DiskSection {
                    title: view.sys.tr("Disks")
                    items: disks
                }
                DiskSection {
                    title: view.sys.tr("Removable")
                    items: removables
                    removable: true
                }
            }

            Item { Layout.preferredWidth: 1 }

            ColumnLayout {
                Layout.fillWidth: true
                Layout.minimumWidth: 380
                spacing: 1

                RowLayout {
                    Layout.fillWidth: true
                    Layout.bottomMargin: 4
                    spacing: 6

                    component SortBtn: Rectangle {
                        id: sortbtn
                        
                        property string key: ""
                        property string label: ""
                        readonly property bool on: view.sortBy === key

                        Layout.preferredHeight: 26
                        Layout.preferredWidth: sortTxt.implicitWidth + (on ? 30 : 18)
                        radius: 9
                        color: on ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                            view.sys.colOn.b, 0.20)
                             : (sortMa.containsMouse ? Qt.rgba(1, 1, 1, 0.10) : "transparent")
                        Behavior on color { ColorAnimation { duration: 140 } }
                        Behavior on Layout.preferredWidth { NumberAnimation { duration: 140 } }

                        RowLayout {
                            anchors.centerIn: parent
                            spacing: 4
                            Text {
                                id: sortTxt
                                text: sortbtn.label
                                color: sortbtn.on ? view.sys.colFg : view.sys.colMuted
                                font {
                                    family: view.sys.fontFam
                                    pixelSize: view.sys.fontSize - 4
                                    bold: sortbtn.on
                                }
                            }
                            Text {
                                visible: sortbtn.on
                                text: view.sortDesc ? "󰄼" : "󰄿"
                                color: view.sys.colOn
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                            }
                        }
                        MouseArea {
                            id: sortMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: view.setSort(parent.key)
                        }
                    }

                    Text {
                        text: view.sys.tr("Sort")
                        color: Qt.rgba(1, 1, 1, 0.30)
                        font {
                            family: view.sys.fontFam; pixelSize: view.sys.fontSize - 5
                            bold: true; capitalization: Font.AllUppercase; letterSpacing: 1
                        }
                    }
                    SortBtn { key: "name"; label: view.sys.tr("Name") }
                    SortBtn { key: "time"; label: view.sys.tr("Date") }
                    SortBtn { key: "size"; label: view.sys.tr("Size") }
                    SortBtn { key: "type"; label: view.sys.tr("Type") }

                    Item { Layout.fillWidth: true }

                    Rectangle {
                        Layout.preferredHeight: 26
                        Layout.preferredWidth: hidTxt.implicitWidth + 26
                        radius: 9
                        color: view.sys.cfg.filesHidden
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.18)
                             : (hidMa.containsMouse ? Qt.rgba(1, 1, 1, 0.10) : "transparent")
                        Behavior on color { ColorAnimation { duration: 140 } }

                        RowLayout {
                            anchors.centerIn: parent
                            spacing: 5
                            Text {
                                text: String.fromCodePoint(
                                          view.sys.cfg.filesHidden ? 0xF06D0 : 0xF06D1)
                                color: view.sys.cfg.filesHidden ? view.sys.colOn : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                            }
                            Text {
                                id: hidTxt
                                text: view.sys.tr("Hidden")
                                color: view.sys.cfg.filesHidden ? view.sys.colFg : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                            }
                        }
                        MouseArea {
                            id: hidMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                view.sys.cfg.filesHidden = !view.sys.cfg.filesHidden;
                                view.sys.saveCfg();
                                view.refresh();
                            }
                        }
                    }

                    Rectangle {
                        Layout.preferredHeight: 26
                        Layout.preferredWidth: ffTxt.implicitWidth + 26
                        radius: 9
                        color: view.foldersFirst
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.18)
                             : (ffMa.containsMouse ? Qt.rgba(1, 1, 1, 0.10) : "transparent")
                        Behavior on color { ColorAnimation { duration: 140 } }

                        RowLayout {
                            anchors.centerIn: parent
                            spacing: 5
                            Text {
                                text: String.fromCodePoint(0xF024B)
                                color: view.foldersFirst ? view.sys.colOn : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                            }
                            Text {
                                id: ffTxt
                                text: view.sys.tr("Folders first")
                                color: view.foldersFirst ? view.sys.colFg : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                            }
                        }
                        MouseArea {
                            id: ffMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                view.foldersFirst = !view.foldersFirst;
                                view.applyFilter();
                            }
                        }
                    }
                }

                opacity: view.listOpacity
                transform: Translate { x: view.listShift }
                Behavior on opacity { NumberAnimation { duration: 150 } }

                ListView {
                    id: list
                    visible: view.mode === "list"
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    Layout.preferredHeight: view.windowMode ? 0 : placesCol.implicitHeight
                    Layout.minimumHeight: 120
                    clip: true
                    model: entries
                    currentIndex: view.current
                    highlightMoveDuration: 130
                    onCurrentIndexChanged: positionViewAtIndex(currentIndex, ListView.Contain)

                    Rectangle {
                        id: listRubberBand
                        z: 90
                        visible: false
                        color: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.18)
                        border.color: view.sys.colOn
                        border.width: 1
                        radius: 4
                    }

                    //
                    interactive: false

                    WheelHandler {
                        acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
                        onWheel: function (ev) {
                            var step = ev.pixelDelta.y !== 0 ? ev.pixelDelta.y
                                     : ev.angleDelta.y;
                            if (step === 0) return;
                            var max = Math.max(0, list.contentHeight - list.height);
                            list.contentY = Math.max(0, Math.min(max, list.contentY - step));
                        }
                    }

                    MouseArea {
                        id: listBgMa
                        anchors.fill: parent
                        z: -1
                        acceptedButtons: Qt.LeftButton | Qt.RightButton
                        hoverEnabled: true

                        property real startX: 0
                        property real startY: 0
                        property bool selecting: false

                        onPressed: mouse => {
                            if (mouse.button === Qt.LeftButton) {
                                startX = mouse.x;
                                startY = mouse.y;
                                selecting = true;
                                if (!(mouse.modifiers & Qt.ControlModifier)) {
                                    view.clearSelection();
                                }
                            }
                        }

                        onPositionChanged: mouse => {
                            if (!selecting || mouse.buttons !== Qt.LeftButton) return;
                            var rx = Math.min(startX, mouse.x);
                            var ry = Math.min(startY, mouse.y);
                            var rw = Math.abs(mouse.x - startX);
                            var rh = Math.abs(mouse.y - startY);

                            if (rw > 5 || rh > 5) {
                                listRubberBand.x = rx;
                                listRubberBand.y = ry;
                                listRubberBand.width = rw;
                                listRubberBand.height = rh;
                                listRubberBand.visible = true;

                                view.updateSelectionByRect(rx, ry, rw, rh);
                            }
                        }

                        onReleased: mouse => {
                            if (selecting) {
                                selecting = false;
                                listRubberBand.visible = false;
                            }
                        }

                        onClicked: mouse => {
                            if (mouse.button === Qt.RightButton) {
                                var p = mapToItem(view, mouse.x, mouse.y);
                                view.openMenu("", true, p.x, p.y);
                            } else if (mouse.button === Qt.LeftButton) {
                                if (listRubberBand.width <= 5 && listRubberBand.height <= 5) {
                                    view.clearSelection();
                                }
                            }
                        }
                    }

                    delegate: Rectangle {
                        id: row
                        required property int index
                        required property var model

                        width: ListView.view.width
                        height: 42
                        radius: 12
                        readonly property bool dropTarget:
                            row.model.eType === "d" && rowDrop.containsDrag
                        readonly property bool isSelected:
                            view.isSelected(view.fullPath(row.model.eName))

                        color: row.dropTarget
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.28)
                             : row.isSelected
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.20)
                             : index === view.current ? Qt.rgba(1, 1, 1, 0.09)
                             : (rowMa.containsMouse ? Qt.rgba(1, 1, 1, 0.05) : "transparent")
                        Behavior on color { ColorAnimation { duration: 120 } }
                        border.color: row.dropTarget ? view.sys.colOn
                                    : row.isSelected ? view.sys.colOn
                                    : "transparent"
                        border.width: (row.dropTarget || row.isSelected) ? 1 : 0

                        DropArea {
                            id: rowDrop
                            anchors.fill: parent
                            keys: ["text/uri-list"]
                            enabled: row.model.eType === "d"
                            onDropped: drop => {
                                var p = view.mapFromItem(row, drop.x, drop.y);
                                view.takeDrop(drop, view.fullPath(row.model.eName), p.x, p.y);
                            }
                        }

                        RowLayout {
                            anchors.fill: parent
                            anchors.leftMargin: 11
                            anchors.rightMargin: 11
                            spacing: 10

                            Glyph {
                                Layout.preferredWidth: 22
                                Layout.preferredHeight: 22
                                Layout.alignment: Qt.AlignVCenter
                                glyph: view.iconFor(row.model)
                                color: row.model.eType === "d" ? view.sys.colOn : view.sys.colMuted
                                fontFam: view.sys.fontFam
                                size: 19
                            }
                            Text {
                                Layout.fillWidth: true
                                Layout.alignment: Qt.AlignVCenter
                                text: row.model.eName
                                color: view.sys.colFg
                                elide: Text.ElideMiddle
                                font {
                                    family: view.sys.fontFam
                                    pixelSize: view.sys.fontSize
                                    bold: row.index === view.current || row.isSelected
                                }
                            }
                            Text {
                                text: view.timeText(row.model)
                                color: Qt.rgba(1, 1, 1, 0.26)
                                horizontalAlignment: Text.AlignRight
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
                            }
                            Text {
                                Layout.preferredWidth: 62
                                text: view.sizeText(row.model)
                                color: Qt.rgba(1, 1, 1, 0.32)
                                horizontalAlignment: Text.AlignRight
                                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                            }
                        }

                        MouseArea {
                            id: rowMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            acceptedButtons: Qt.LeftButton | Qt.RightButton

                            property bool dragging: false
                            property real pressX: 0
                            property real pressY: 0

                            onPressed: mouse => { pressX = mouse.x; pressY = mouse.y; }
                            onReleased: dragging = false
                            onPositionChanged: mouse => {
                                if (dragging || !pressed || mouse.buttons !== Qt.LeftButton) return;
                                if (Math.abs(mouse.x - pressX) < 12
                                    && Math.abs(mouse.y - pressY) < 12) return;
                                view.current = row.index;
                                dragging = true;
                                var p = view.fullPath(row.model.eName);
                                if (!view.isSelected(p)) view.selectSingle(p, row.index);
                                view.startFileDrag(view.selectedPaths.length ? view.selectedPaths.slice() : [p]);
                            }

                            onClicked: mouse => {
                                if (rowMa.dragging) return;
                                var p = view.fullPath(row.model.eName);
                                view.current = row.index;
                                view.forceActiveFocus();
                                if (mouse.button === Qt.RightButton) {
                                    if (!view.isSelected(p)) {
                                        view.selectSingle(p, row.index);
                                    }
                                    var pos = mapToItem(view, mouse.x, mouse.y);
                                    view.openMenu(p, row.model.eType === "d", pos.x, pos.y);
                                    return;
                                }
                                if (mouse.modifiers & Qt.ControlModifier) {
                                    view.toggleSelection(p, row.index);
                                } else if (mouse.modifiers & Qt.ShiftModifier) {
                                    view.selectRange(row.index);
                                } else {
                                    view.selectSingle(p, row.index);
                                }
                            }
                            onDoubleClicked: view.activate(row.index)
                        }
                    }
                }

                //
                GridView {
                    id: grid
                    visible: view.mode === "grid"
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    Layout.preferredHeight: view.windowMode ? 0 : placesCol.implicitHeight
                    Layout.minimumHeight: 120
                    clip: true
                    model: entries
                    currentIndex: view.current
                    onCurrentIndexChanged: positionViewAtIndex(currentIndex, GridView.Contain)

                    cellWidth: Math.floor(width / view.gridCols)
                    cellHeight: 104

                    interactive: false
                    WheelHandler {
                        acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
                        onWheel: function (ev) {
                            var step = ev.pixelDelta.y !== 0 ? ev.pixelDelta.y
                                     : ev.angleDelta.y;
                            if (step === 0) return;
                            var max = Math.max(0, grid.contentHeight - grid.height);
                            grid.contentY = Math.max(0, Math.min(max, grid.contentY - step));
                        }
                    }

                    Rectangle {
                        id: gridRubberBand
                        z: 90
                        visible: false
                        color: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.18)
                        border.color: view.sys.colOn
                        border.width: 1
                        radius: 4
                    }

                    MouseArea {
                        id: gridBgMa
                        anchors.fill: parent
                        z: -1
                        acceptedButtons: Qt.LeftButton | Qt.RightButton
                        hoverEnabled: true

                        property real startX: 0
                        property real startY: 0
                        property bool selecting: false

                        onPressed: mouse => {
                            if (mouse.button === Qt.LeftButton) {
                                startX = mouse.x;
                                startY = mouse.y;
                                selecting = true;
                                if (!(mouse.modifiers & Qt.ControlModifier)) {
                                    view.clearSelection();
                                }
                            }
                        }

                        onPositionChanged: mouse => {
                            if (!selecting || mouse.buttons !== Qt.LeftButton) return;
                            var rx = Math.min(startX, mouse.x);
                            var ry = Math.min(startY, mouse.y);
                            var rw = Math.abs(mouse.x - startX);
                            var rh = Math.abs(mouse.y - startY);

                            if (rw > 5 || rh > 5) {
                                gridRubberBand.x = rx;
                                gridRubberBand.y = ry;
                                gridRubberBand.width = rw;
                                gridRubberBand.height = rh;
                                gridRubberBand.visible = true;

                                view.updateSelectionByRect(rx, ry, rw, rh);
                            }
                        }

                        onReleased: mouse => {
                            if (selecting) {
                                selecting = false;
                                gridRubberBand.visible = false;
                            }
                        }

                        onClicked: mouse => {
                            if (mouse.button === Qt.RightButton) {
                                var p = mapToItem(view, mouse.x, mouse.y);
                                view.openMenu("", true, p.x, p.y);
                            } else if (mouse.button === Qt.LeftButton) {
                                if (gridRubberBand.width <= 5 && gridRubberBand.height <= 5) {
                                    view.clearSelection();
                                }
                            }
                        }
                    }

                    delegate: Rectangle {
                        id: tile
                        required property int index
                        required property var model

                        width: grid.cellWidth - 6
                        height: grid.cellHeight - 6
                        radius: 14
                        readonly property bool dropTarget:
                            tile.model.eType === "d" && tileDrop.containsDrag
                        readonly property bool isSelected:
                            view.isSelected(view.fullPath(tile.model.eName))

                        color: tile.dropTarget
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.28)
                             : tile.isSelected
                               ? Qt.rgba(view.sys.colOn.r, view.sys.colOn.g,
                                         view.sys.colOn.b, 0.20)
                             : index === view.current ? Qt.rgba(1, 1, 1, 0.09)
                             : (tileMa.containsMouse ? Qt.rgba(1, 1, 1, 0.05) : "transparent")
                        Behavior on color { ColorAnimation { duration: 120 } }
                        border.color: tile.dropTarget ? view.sys.colOn
                                    : tile.isSelected ? view.sys.colOn
                                    : "transparent"
                        border.width: (tile.dropTarget || tile.isSelected) ? 1 : 0

                        DropArea {
                            id: tileDrop
                            anchors.fill: parent
                            keys: ["text/uri-list"]
                            enabled: tile.model.eType === "d"
                            onDropped: drop => {
                                var p = view.mapFromItem(tile, drop.x, drop.y);
                                view.takeDrop(drop, view.fullPath(tile.model.eName), p.x, p.y);
                            }
                        }

                        ColumnLayout {
                            anchors.fill: parent
                            anchors.topMargin: 12
                            anchors.bottomMargin: 8
                            anchors.leftMargin: 6
                            anchors.rightMargin: 6
                            spacing: 6

                            Text {
                                Layout.alignment: Qt.AlignHCenter
                                text: view.iconFor(tile.model)
                                color: tile.model.eType === "d" ? view.sys.colOn
                                                                : view.sys.colMuted
                                font { family: view.sys.fontFam; pixelSize: 34 }
                            }
                            Text {
                                Layout.fillWidth: true
                                Layout.fillHeight: true
                                text: tile.model.eName
                                color: view.sys.colFg
                                horizontalAlignment: Text.AlignHCenter
                                wrapMode: Text.Wrap
                                maximumLineCount: 2
                                elide: Text.ElideRight
                                font {
                                    family: view.sys.fontFam
                                    pixelSize: view.sys.fontSize - 4
                                    bold: tile.index === view.current || tile.isSelected
                                }
                            }
                        }

                        MouseArea {
                            id: tileMa
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            acceptedButtons: Qt.LeftButton | Qt.RightButton

                            property bool dragging: false
                            property real pressX: 0
                            property real pressY: 0

                            onPressed: mouse => { pressX = mouse.x; pressY = mouse.y; }
                            onReleased: dragging = false
                            onPositionChanged: mouse => {
                                if (dragging || !pressed || mouse.buttons !== Qt.LeftButton) return;
                                if (Math.abs(mouse.x - pressX) < 12
                                    && Math.abs(mouse.y - pressY) < 12) return;
                                view.current = tile.index;
                                dragging = true;
                                var p = view.fullPath(tile.model.eName);
                                if (!view.isSelected(p)) view.selectSingle(p, tile.index);
                                view.startFileDrag(view.selectedPaths.length ? view.selectedPaths.slice() : [p]);
                            }

                            onClicked: mouse => {
                                if (tileMa.dragging) return;
                                var p = view.fullPath(tile.model.eName);
                                view.current = tile.index;
                                view.forceActiveFocus();
                                if (mouse.button === Qt.RightButton) {
                                    if (!view.isSelected(p)) {
                                        view.selectSingle(p, tile.index);
                                    }
                                    var pos = mapToItem(view, mouse.x, mouse.y);
                                    view.openMenu(p, tile.model.eType === "d", pos.x, pos.y);
                                    return;
                                }
                                if (mouse.modifiers & Qt.ControlModifier) {
                                    view.toggleSelection(p, tile.index);
                                } else if (mouse.modifiers & Qt.ShiftModifier) {
                                    view.selectRange(tile.index);
                                } else {
                                    view.selectSingle(p, tile.index);
                                }
                            }
                            onDoubleClicked: view.activate(tile.index)
                        }
                    }
                }

                Text {
                    Layout.fillWidth: true
                    Layout.minimumHeight: 20
                    visible: entries.count === 0
                    text: view.filter.length ? view.sys.tr("Nothing found")
                                             : view.sys.tr("Empty")
                    color: view.sys.colMuted
                    horizontalAlignment: Text.AlignHCenter
                    font { family: view.sys.fontFam; pixelSize: 11 }
                }
            }
        }

        ColumnLayout {
            id: appList
            Layout.fillWidth: true
            Layout.maximumWidth: 520
            Layout.alignment: Qt.AlignHCenter
            spacing: 3
            visible: view.openWithFile.length > 0

            property int index: 0
            onVisibleChanged: if (visible) appList.index = 0

            function currentFile() {
                if (apps.count === 0) return "";
                var i = Math.max(0, Math.min(apps.count - 1, appList.index));
                return apps.get(i).aFile;
            }
            function step(d) {
                if (apps.count === 0) return;
                appList.index = Math.max(0, Math.min(apps.count - 1, appList.index + d));
            }

            RowLayout {
                Layout.fillWidth: true
                spacing: 9
                Text {
                    text: String.fromCodePoint(0xF0770)
                    color: view.sys.colOn
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 0
                    Text {
                        text: view.sys.tr("Open with")
                        color: view.sys.colFg
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 1; bold: true }
                    }
                    Text {
                        Layout.fillWidth: true
                        text: view.openWithFile.split("/").pop()
                        color: view.sys.colMuted
                        elide: Text.ElideMiddle
                        font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 5 }
                    }
                }
                Rectangle {
                    Layout.preferredWidth: 28; Layout.preferredHeight: 28
                    radius: 14
                    color: backMa.containsMouse ? view.sys.colHover : "transparent"
                    Text {
                        anchors.centerIn: parent
                        text: "×"
                        color: view.sys.colFg
                        font { family: view.sys.fontFam; pixelSize: 16 }
                    }
                    MouseArea {
                        id: backMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.openWithFile = ""
                    }
                }
            }

            ListView {
                Layout.fillWidth: true
                Layout.preferredHeight: Math.min(apps.count * 44, 520)
                clip: true
                model: apps

                delegate: Rectangle {
                    id: appRow
                    required property int index
                    required property var model

                    width: ListView.view.width
                    height: 44
                    radius: 12
                    color: appRow.index === appList.index ? Qt.rgba(1, 1, 1, 0.11)
                         : (appMa.containsMouse ? view.sys.colHover : "transparent")
                    Behavior on color { ColorAnimation { duration: 120 } }

                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 11
                        anchors.rightMargin: 11
                        spacing: 10

                        Image {
                            Layout.preferredWidth: 24
                            Layout.preferredHeight: 24
                            source: appRow.model.aIcon.length
                                    ? Quickshell.iconPath(appRow.model.aIcon, true) : ""
                            fillMode: Image.PreserveAspectFit
                            smooth: true
                            visible: status === Image.Ready
                        }
                        Text {
                            Layout.fillWidth: true
                            text: appRow.model.aName
                            color: view.sys.colFg
                            elide: Text.ElideRight
                            font {
                                family: view.sys.fontFam
                                pixelSize: view.sys.fontSize
                                bold: appRow.index === appList.index
                            }
                        }
                        Text {
                            visible: appRow.index === 0
                            text: view.sys.tr("default")
                            color: view.sys.colMuted
                            font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 6 }
                        }
                    }

                    MouseArea {
                        id: appMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onEntered: appList.index = appRow.index
                        onClicked: view.openWith(appRow.model.aFile)
                    }
                }
            }

            Text {
                Layout.fillWidth: true
                visible: apps.count === 0
                text: view.sys.tr("No matching apps")
                color: view.sys.colMuted
                horizontalAlignment: Text.AlignHCenter
                font { family: view.sys.fontFam; pixelSize: 11 }
            }
        }

    }

    property var dropUrls: []
    property real dropX: 0
    property real dropY: 0
    property bool dropMenu: false
    property string dropDir: ""
    property string dropHover: ""

    function pathsOf(urls) {
        var out = [];
        for (var i = 0; i < urls.length; i++) {
            var u = String(urls[i]);
            if (u.indexOf("file://") === 0) u = u.substring(7);
            out.push(decodeURIComponent(u));
        }
        return out;
    }
    property bool dropMove: false
    property var  dropConflicts: []
    property bool dropAsk: false

    function dirOf(p) {
        var s = String(p).replace(/\/+$/, "");
        var i = s.lastIndexOf("/");
        return i <= 0 ? "/" : s.substring(0, i);
    }
    function dropTargetDir() {
        return view.dropDir.length ? view.dropDir : view.dir;
    }

    function dropCancel() {
        view.dropMenu = false;
        view.dropAsk = false;
        view.dropUrls = [];
        view.dropDir = "";
        view.dropConflicts = [];
        view.pendPaths = [];
    }

    Process {
        id: pConflicts
        stdout: StdioCollector {
            onStreamFinished: {
                var names = String(text).trim().split("\n").filter(function (x) {
                    return x.length > 0;
                });
                if (names.length === 0) { view.dropRun("keepboth"); return; }
                if (view.dropX <= 6 && view.dropY <= 6) {
                    view.dropX = (view.width - 236) / 2;
                    view.dropY = view.height / 3;
                }
                view.dropConflicts = names;
                view.dropAsk = true;
            }
        }
    }

    property var  pendPaths: []
    property string pendDest: ""
    function transfer(paths, dest, move) {
        var out = [];
        for (var i = 0; i < paths.length; i++) {
            var p = String(paths[i]).replace(/\/+$/, "");
            if (p === dest) continue;
            if (move && view.dirOf(p) === dest) continue;
            if (dest.indexOf(p + "/") === 0) {
                view.say(view.sys.tr("Can't put a folder inside itself"));
                continue;
            }
            out.push(p);
        }
        if (!out.length) return;
        view.pendPaths = out;
        view.pendDest = dest;
        view.dropMove = move;
        pConflicts.running = false;
        pConflicts.command = [view.nixriot, "files", "conflicts", dest].concat(out);
        pConflicts.running = true;
    }

    function dropRun(mode) {
        var paths = view.pendPaths;
        view.dropAsk = false;
        view.dropConflicts = [];
        if (!paths.length) return;
        var op = view.dropMove ? "move" : "copy";
        var label = (view.dropMove ? view.sys.tr("Moving: ") : view.sys.tr("Copying: "))
                  + (paths.length === 1 ? view.baseName(paths[0])
                                        : view.sys.tr("Files: ") + paths.length);
        var args = [view.nixriot, "files", op, view.pendDest, mode].concat(paths);
        view.runLong(args, undefined, label);
        view.pendPaths = [];
    }

    function takeDrop(drop, targetDir, px, py) {
        if (!drop.hasUrls || drop.urls.length === 0) return;
        drop.accept(Qt.CopyAction);
        var paths = view.pathsOf(drop.urls);
        var dest = targetDir.length ? targetDir : view.dir;
        var local = true;
        for (var i = 0; i < paths.length; i++)
            if (view.dirOf(paths[i]) !== view.dir) { local = false; break; }
        if (local && dest === view.dir) return;
        view.dropX = Math.max(6, Math.min(px, view.width - 240));
        view.dropY = Math.max(6, Math.min(py, view.height - 150));
        view.transfer(paths, dest, local);
    }

    Item {
        id: fileDrag
        width: 1; height: 1; visible: false
        property string uri: ""
        Drag.dragType: Drag.Automatic
        Drag.supportedActions: Qt.CopyAction | Qt.MoveAction
        Drag.proposedAction: Qt.CopyAction
        Drag.mimeData: ({ "text/uri-list": fileDrag.uri,
                          "text/plain": decodeURI(fileDrag.uri.replace(/file:\/\//g, "")) })

        Binding {
            target: view.sys
            property: "fileDragActive"
            value: fileDrag.Drag.active
            when: view.sys !== null
        }
    }
    Timer { id: fileDragStart; interval: 90; onTriggered: fileDrag.Drag.active = true }
    function startFileDrag(paths) {
        var list = Array.isArray(paths) ? paths : [paths];
        fileDrag.uri = list.map(function (p) {
            return "file://" + String(p).split("/").map(encodeURIComponent).join("/");
        }).join("\r\n");
        if (view.windowMode) { fileDrag.Drag.active = true; return; }
        view.sys.collapse();
        fileDragStart.restart();
    }

    DropArea {
        id: dropZone
        z: -1
        anchors.fill: parent
        keys: ["text/uri-list"]
        onDropped: drop => {
            var p = view.mapFromItem(dropZone, drop.x, drop.y);
            view.takeDrop(drop, "", p.x, p.y);
        }
    }

    Rectangle {
        z: 6
        anchors.fill: parent
        visible: dropZone.containsDrag
        color: "transparent"
        border.color: Qt.rgba(view.sys.colOn.r, view.sys.colOn.g, view.sys.colOn.b, 0.55)
        border.width: 2
        radius: 14
    }

    MouseArea {
        z: 94
        anchors.fill: parent
        visible: view.dropAsk
        onClicked: view.dropCancel()
    }
    Rectangle {
        z: 95
        visible: view.dropAsk
        x: view.dropX
        y: view.dropY
        width: 236
        height: askCol.implicitHeight + 12
        radius: 12
        color: Qt.rgba(0.06, 0.06, 0.07, 0.99)
        border.color: view.sys.colLine
        border.width: 1

        ColumnLayout {
            id: askCol
            anchors.fill: parent
            anchors.margins: 6
            spacing: 2

            Text {
                Layout.fillWidth: true
                Layout.leftMargin: 10
                Layout.topMargin: 6
                Layout.bottomMargin: 2
                text: view.dropConflicts.length === 1
                      ? view.sys.tr("Already there: ") + view.dropConflicts[0]
                      : view.sys.tr("Names already taken: ") + view.dropConflicts.length
                color: view.sys.colMuted
                elide: Text.ElideMiddle
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 4 }
            }

            Repeater {
                model: [
                    { t: view.sys.tr("Replace"),     g: 0xF0450, m: "overwrite" },
                    { t: view.sys.tr("Keep both"), g: 0xF018F, m: "keepboth" },
                    { t: view.sys.tr("Skip"),   g: 0xF0156, m: "skip" }
                ]
                Rectangle {
                    id: askItem
                    required property var modelData
                    Layout.fillWidth: true
                    Layout.preferredHeight: 32
                    radius: 9
                    color: askItemMa.containsMouse ? view.sys.colHover : "transparent"
                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 10
                        spacing: 9
                        Text {
                            text: String.fromCodePoint(askItem.modelData.g)
                            color: askItem.modelData.m === "overwrite"
                                   ? view.sys.colCrit : view.sys.colMuted
                            font { family: view.sys.fontFam; pixelSize: 14 }
                        }
                        Text {
                            Layout.fillWidth: true
                            text: askItem.modelData.t
                            color: view.sys.colFg
                            font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
                        }
                    }
                    MouseArea {
                        id: askItemMa
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.dropRun(askItem.modelData.m)
                    }
                }
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        z: 90
        visible: view.menuOpen
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        onClicked: view.closeMenu()
    }

    Rectangle {
        id: menu
        z: 91
        visible: view.menuOpen
        x: Math.max(0, Math.min(view.menuX, view.width - width))
        // Fitted here and not where the menu is opened: how tall it is depends on
        // which items are shown. The fixed 250 the caller reserved cut the menu
        // off at the bottom of the panel for every case but the shortest.
        y: Math.max(0, Math.min(view.menuY, view.height - height))
        width: 220
        height: menuCol.implicitHeight + 12
        radius: 14
        color: Qt.rgba(0.04, 0.04, 0.05, 0.98)
        border.color: view.sys.colLine
        border.width: 1

        opacity: view.menuOpen ? 1 : 0
        scale: view.menuOpen ? 1 : 0.94
        transformOrigin: Item.TopLeft
        Behavior on opacity { NumberAnimation { duration: 120 } }
        Behavior on scale { NumberAnimation { duration: 140; easing.type: Easing.OutBack } }

        ColumnLayout {
            id: menuCol
            anchors.fill: parent
            anchors.margins: 6
            spacing: 1

            MenuItem {
                visible: view.menuKind === "disk"
                glyph: String.fromCodePoint(0xF0770)
                label: view.menuDiskPath.length ? view.sys.tr("Open") : view.sys.tr("Connect")
                onChosen: {
                    view.closeMenu();
                    if (view.menuDiskPath.length) view.go(view.menuDiskPath);
                    else view.mountDisk(view.menuDiskDev);
                }
            }
            MenuItem {
                visible: view.menuKind === "disk" && view.menuDiskPath.length > 0
                glyph: String.fromCodePoint(0xF0219)
                label: view.sys.tr("Copy path")
                onChosen: { view.menuPath = view.menuDiskPath; view.doCopyPath(view.menuDiskPath); }
            }
            MenuItem {
                visible: view.menuKind === "disk" && view.menuDiskPath.length > 0
                         && view.menuDiskPath !== "/" && view.menuDiskDev !== "mtp"
                         && view.menuDiskDev !== "gvfs"
                glyph: String.fromCodePoint(0xF0384)
                label: view.sys.tr("Unmount")
                onChosen: view.unmountDisk(view.menuDiskPath)
            }
            MenuItem {
                visible: view.menuKind === "disk" && view.menuDiskRemovable
                glyph: "⏏"
                label: view.sys.tr("Safely eject")
                danger: true
                onChosen: view.ejectDisk(view.menuDiskDev, view.menuDiskPath, view.menuDiskLabel)
            }

            MenuItem {
                visible: view.menuPath.length > 0 && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF0770)
                label: view.menuIsDir ? view.sys.tr("Open folder") : view.sys.tr("Open")
                onChosen: view.doOpen(view.menuPath)
            }
            MenuItem {
                visible: view.menuIsDir && view.menuPath.length > 0 && view.selectedCount <= 1
                         && view.menuKind !== "trash" && view.menuKind !== "disk"
                         && !view.sidebarHasPath(view.menuPath)
                glyph: String.fromCodePoint(0xF0403)
                label: view.sys.tr("Pin to Sidebar")
                onChosen: { view.closeMenu(); view.pinPath(view.menuPath); }
            }
            MenuItem {
                visible: view.isPinned(view.menuPath)
                         && view.menuKind !== "trash" && view.menuKind !== "disk"
                glyph: String.fromCodePoint(0xF0404)
                label: view.sys.tr("Remove from Sidebar")
                onChosen: { view.closeMenu(); view.unpinPath(view.menuPath); }
            }
            MenuItem {
                visible: view.menuPath.length > 0 && !view.menuIsDir && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF03CB)
                label: view.sys.tr("Open with…")
                onChosen: view.doOpenWith(view.menuPath)
            }

            MenuItem {
                visible: view.menuPath.length > 0 && !view.menuIsDir && view.isArchive(view.menuPath) && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF05C0)
                label: view.sys.tr("Extract here")
                onChosen: view.doExtractHere(view.menuPath)
            }
            MenuItem {
                visible: view.menuPath.length > 0 && !view.menuIsDir && view.isArchive(view.menuPath) && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF024B)
                label: view.sys.tr("Extract to ") + view.archiveFolderName(view.menuPath) + "/"
                onChosen: view.doExtractToFolder(view.menuPath)
            }
            MenuItem {
                visible: view.selectedCount > 1 && view.hasArchiveSelected()
                glyph: String.fromCodePoint(0xF05C0)
                label: view.sys.tr("Extract archives to folders")
                onChosen: view.doExtractAllSelected(true)
            }

            Rectangle {
                visible: view.menuKind !== "disk" && view.menuKind !== "trash" && (view.menuPath.length > 0 || view.selectedCount > 0)
                Layout.fillWidth: true
                Layout.preferredHeight: 1
                Layout.topMargin: 3
                Layout.bottomMargin: 3
                color: view.sys.colLine
            }

            MenuItem {
                visible: view.menuKind !== "disk" && view.menuKind !== "trash" && (view.menuPath.length > 0 || view.selectedCount > 0)
                glyph: String.fromCodePoint(0xF018F)
                label: view.selectedCount > 1 ? (view.sys.tr("Copy (") + view.selectedCount + ")")
                                             : view.sys.tr("Copy")
                onChosen: view.doCopy(view.menuPath)
            }
            MenuItem {
                visible: view.menuKind !== "disk" && view.menuKind !== "trash" && (view.menuPath.length > 0 || view.selectedCount > 0)
                glyph: String.fromCodePoint(0xF0190)
                label: view.selectedCount > 1 ? (view.sys.tr("Cut (") + view.selectedCount + ")")
                                             : view.sys.tr("Cut")
                onChosen: view.doCut(view.menuPath)
            }
            MenuItem {
                visible: view.menuKind !== "trash" && view.menuKind !== "disk"
                glyph: String.fromCodePoint(0xF0192)
                label: view.clipPaths.length > 1 ? (view.sys.tr("Paste (") + view.clipPaths.length + ")")
                                                : view.sys.tr("Paste")
                enabledItem: view.clipPaths.length > 0
                onChosen: view.doPaste(view.menuIsDir ? view.menuPath : "")
            }
            MenuItem {
                visible: view.menuPath.length > 0 && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF03EB)
                label: view.sys.tr("Rename")
                onChosen: view.startRename(view.menuPath)
            }
            MenuItem {
                visible: view.menuKind !== "disk" && view.menuKind !== "trash" && (view.menuPath.length > 0 || view.selectedCount > 0)
                glyph: String.fromCodePoint(0xF0219)
                label: view.sys.tr("Copy path")
                onChosen: view.doCopyPath(view.menuPath)
            }
            MenuItem {
                visible: view.menuPath.length > 0 && view.menuKind !== "trash" && view.selectedCount <= 1
                glyph: String.fromCodePoint(0xF02FD)
                label: view.sys.tr("Properties")
                onChosen: view.showProps(view.menuPath)
            }

            Rectangle {
                visible: view.menuKind !== "trash" && view.menuKind !== "disk"
                Layout.fillWidth: true
                Layout.preferredHeight: 1
                Layout.topMargin: 3
                Layout.bottomMargin: 3
                color: view.sys.colLine
            }

            MenuItem {
                visible: view.menuKind !== "trash" && view.menuKind !== "disk"
                glyph: String.fromCodePoint(0xF0257)
                label: view.sys.tr("New folder")
                onChosen: view.startMkdir()
            }
            MenuItem {
                visible: view.menuKind !== "trash" && view.menuKind !== "disk"
                glyph: String.fromCodePoint(0xF0450)
                label: view.sys.tr("Refresh")
                onChosen: { view.closeMenu(); view.refresh(); }
            }
            MenuItem {
                visible: view.menuKind === "trash"
                glyph: String.fromCodePoint(0xF0A79)
                label: view.sys.tr("Empty trash")
                danger: true
                enabledItem: view.trashCount > 0
                onChosen: view.emptyTrash()
            }
            MenuItem {
                visible: view.menuKind !== "disk" && view.menuKind !== "trash" && (view.menuPath.length > 0 || view.selectedCount > 0)
                glyph: String.fromCodePoint(0xF0A79)
                label: view.selectedCount > 1 ? (view.sys.tr("Move to trash (") + view.selectedCount + ")")
                                             : view.sys.tr("Move to trash")
                danger: true
                onChosen: view.doTrash(view.menuPath)
            }
        }
    }

    Rectangle {
        id: multiActionBar
        z: 88
        visible: view.selectedCount > 1
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 10
        anchors.horizontalCenter: parent.horizontalCenter
        width: Math.min(view.width - 24, multiRow.implicitWidth + 32)
        height: 42
        radius: 21
        color: Qt.rgba(0.06, 0.06, 0.08, 0.96)
        border.color: view.sys.colLine
        border.width: 1

        RowLayout {
            id: multiRow
            anchors.fill: parent
            anchors.leftMargin: 14
            anchors.rightMargin: 10
            spacing: 8

            Text {
                text: view.selectedCount + " " + view.sys.tr("selected")
                color: view.sys.colFg
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 2; bold: true }
            }

            Rectangle {
                Layout.preferredWidth: 1
                Layout.preferredHeight: 18
                color: view.sys.colLine
            }

            Rectangle {
                width: 30; height: 30; radius: 15
                color: btnCopyMa.containsMouse ? view.sys.colHover : "transparent"
                Text {
                    anchors.centerIn: parent
                    text: String.fromCodePoint(0xF018F)
                    color: view.sys.colFg
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                MouseArea {
                    id: btnCopyMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.doCopy(view.selectedPaths[0])
                }
            }

            Rectangle {
                width: 30; height: 30; radius: 15
                color: btnCutMa.containsMouse ? view.sys.colHover : "transparent"
                Text {
                    anchors.centerIn: parent
                    text: String.fromCodePoint(0xF0190)
                    color: view.sys.colFg
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                MouseArea {
                    id: btnCutMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.doCut(view.selectedPaths[0])
                }
            }

            Rectangle {
                visible: view.hasArchiveSelected()
                width: 30; height: 30; radius: 15
                color: btnExtMa.containsMouse ? view.sys.colHover : "transparent"
                Text {
                    anchors.centerIn: parent
                    text: String.fromCodePoint(0xF05C0)
                    color: view.sys.colOn
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                MouseArea {
                    id: btnExtMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.doExtractAllSelected(true)
                }
            }

            Rectangle {
                width: 30; height: 30; radius: 15
                color: btnTrashMa.containsMouse ? Qt.rgba(0.94, 0.27, 0.27, 0.18) : "transparent"
                Text {
                    anchors.centerIn: parent
                    text: String.fromCodePoint(0xF0A79)
                    color: view.sys.colCrit
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                MouseArea {
                    id: btnTrashMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.doTrash("")
                }
            }

            Rectangle {
                width: 26; height: 26; radius: 13
                color: btnCloseMa.containsMouse ? view.sys.colHover : "transparent"
                Text {
                    anchors.centerIn: parent
                    text: "✕"
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: 12 }
                }
                MouseArea {
                    id: btnCloseMa
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.clearSelection()
                }
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        z: 95
        visible: view.dialogMode.length > 0
        onClicked: view.cancelDialog()
    }

    Rectangle {
        z: 96
        visible: view.dialogMode.length > 0
        anchors.horizontalCenter: parent.horizontalCenter
        y: Math.max(20, view.height / 2 - height)
        width: 420
        height: 64
        radius: 32
        color: Qt.rgba(0.04, 0.04, 0.05, 0.98)
        border.color: view.sys.colOn
        border.width: 1

        scale: view.dialogMode.length > 0 ? 1 : 0.94
        Behavior on scale { NumberAnimation { duration: 150; easing.type: Easing.OutBack } }

        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 20
            anchors.rightMargin: 14
            spacing: 12

            Text {
                text: String.fromCodePoint(view.dialogMode === "mkdir" ? 0xF0257 : 0xF03EB)
                color: view.sys.colOn
                font { family: view.sys.fontFam; pixelSize: 18 }
            }
            TextField {
                id: dialogField
                Layout.fillWidth: true
                color: view.sys.colFg
                placeholderTextColor: view.sys.colMuted
                placeholderText: view.sys.tr("Name")
                background: null
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize }
                onAccepted: view.confirmDialog()
                Keys.onEscapePressed: view.cancelDialog()
            }
            Rectangle {
                Layout.preferredWidth: 40; Layout.preferredHeight: 40
                radius: 20
                color: dialogField.text.trim().length ? view.sys.colOn : Qt.rgba(1, 1, 1, 0.10)
                Behavior on color { ColorAnimation { duration: 150 } }
                Text {
                    anchors.centerIn: parent
                    text: String.fromCodePoint(0xF012C)
                    color: view.sys.fgOn(parent.color)
                    font { family: view.sys.fontFam; pixelSize: 15 }
                }
                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: view.confirmDialog()
                }
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        z: 97
        visible: view.propsOpen
        onClicked: view.propsOpen = false
    }
    Rectangle {
        id: propsPanel
        z: 98
        visible: view.propsOpen
        anchors.centerIn: parent
        width: 440
        implicitHeight: propsCol.implicitHeight + 36
        radius: 20
        color: Qt.rgba(0.04, 0.04, 0.05, 0.98)
        border.color: view.sys.colLine
        border.width: 1
        scale: view.propsOpen ? 1 : 0.94
        opacity: view.propsOpen ? 1 : 0
        Behavior on scale { NumberAnimation { duration: 150; easing.type: Easing.OutCubic } }
        Behavior on opacity { NumberAnimation { duration: 150 } }

        readonly property bool isDir: String(view.propsData.kind || "") === "inode/directory"

        component PropRow: RowLayout {
            id: proprow

            property string k: ""
            property string v: ""
            visible: v.length > 0
            Layout.fillWidth: true
            spacing: 12
            Text {
                Layout.preferredWidth: 130
                text: proprow.k
                color: view.sys.colMuted
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
            }
            Text {
                Layout.fillWidth: true
                text: proprow.v
                color: view.sys.colFg
                wrapMode: Text.WrapAnywhere
                font { family: view.sys.fontFam; pixelSize: view.sys.fontSize - 3 }
            }
        }

        ColumnLayout {
            id: propsCol
            anchors.fill: parent
            anchors.margins: 18
            spacing: 7

            RowLayout {
                Layout.fillWidth: true
                spacing: 11
                Rectangle {
                    Layout.preferredWidth: 40; Layout.preferredHeight: 40
                    radius: 11
                    color: Qt.rgba(1, 1, 1, 0.08)
                    Glyph {
                        anchors.fill: parent
                        glyph: String.fromCodePoint(propsPanel.isDir ? 0xF024B : 0xF0224)
                        color: view.sys.colOn
                        fontFam: view.sys.fontFam
                        size: view.sys.iconSize
                    }
                }
                Text {
                    Layout.fillWidth: true
                    text: String(view.propsData.name || "")
                    color: view.sys.colFg
                    elide: Text.ElideMiddle
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize; bold: true }
                }
                Text {
                    text: "×"
                    color: view.sys.colMuted
                    font { family: view.sys.fontFam; pixelSize: view.sys.fontSize + 6 }
                    MouseArea {
                        anchors.fill: parent; anchors.margins: -8
                        cursorShape: Qt.PointingHandCursor
                        onClicked: view.propsOpen = false
                    }
                }
            }

            Rectangle {
                Layout.fillWidth: true; Layout.preferredHeight: 1
                Layout.topMargin: 4; Layout.bottomMargin: 4
                color: view.sys.colLine
            }

            PropRow { k: view.sys.tr("Type");        v: String(view.propsData.kind || "") }
            PropRow { k: view.sys.tr("Contains");     v: propsPanel.isDir ? (String(view.propsData.items || "") + " " + view.sys.tr("items")) : "" }
            PropRow { k: view.sys.tr("Size");     v: String(view.propsData.size_human || "")
                                                       + (view.propsData.size_bytes ? "  (" + view.propsData.size_bytes + " " + view.sys.tr("bytes") + ")" : "") }
            PropRow { k: view.sys.tr("Resolution"); v: String(view.propsData.resolution || "") }
            PropRow { k: view.sys.tr("Duration"); v: view.propsData.duration ? view.fmtDuration(view.propsData.duration) : "" }
            PropRow { k: view.sys.tr("Modified");    v: String(view.propsData.modified || "") }
            PropRow { k: view.sys.tr("Created");     v: String(view.propsData.created || "") }
            PropRow { k: view.sys.tr("Permissions");      v: String(view.propsData.perms || "") }
            PropRow { k: view.sys.tr("Owner");   v: String(view.propsData.owner || "") }
            PropRow { k: view.sys.tr("Path");       v: String(view.propsData.path || "") }
        }
    }
}
