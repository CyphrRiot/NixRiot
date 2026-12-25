package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDisks(t *testing.T) {
	env := newTestEnv(t)
	lsblkJSON := `{"blockdevices":[
 {"path":"/dev/sda","kname":"sda","type":"disk","rm":false,"hotplug":false,"tran":"sata","subsystems":"block:scsi","size":1000,"fstype":null,"label":null,"mountpoint":null,"pkname":null,"model":"RootDisk","children":[
  {"path":"/dev/sda2","kname":"sda2","type":"part","rm":false,"hotplug":false,"tran":null,"subsystems":"block:scsi","size":1000,"fstype":"ext4","label":null,"mountpoint":"/","pkname":"sda","model":null}
 ]},
 {"path":"/dev/sdc","kname":"sdc","type":"disk","rm":false,"hotplug":false,"tran":"usb","subsystems":"block:usb","size":2000,"fstype":null,"label":null,"mountpoint":null,"pkname":null,"model":"CardReader","children":[
  {"path":"/dev/sdc1","kname":"sdc1","type":"part","rm":false,"hotplug":false,"tran":null,"subsystems":"block:usb","size":2000,"fstype":"vfat","label":"SDCARD","mountpoint":null,"pkname":"sdc","model":null}
 ]},
 {"path":"/dev/zram0","kname":"zram0","type":"disk","rm":false,"hotplug":false,"tran":null,"subsystems":"block","size":100,"fstype":"swap","label":null,"mountpoint":"[SWAP]","pkname":null,"model":null},
 {"path":"/dev/loop0","kname":"loop0","type":"loop","rm":false,"hotplug":false,"tran":null,"subsystems":"block","size":100,"fstype":"ext4","label":null,"mountpoint":null,"pkname":null,"model":null}
]}`
	jsonPath := filepath.Join(env.root, "lsblk.json")
	writeFile(t, jsonPath, lsblkJSON, 0644)
	t.Setenv("FAKE_LSBLK_JSON", jsonPath)
	writeTool(t, env.bin, "df", `printf 'SOURCE TARGET SIZE USED\n/dev/sda2 / 1000 400\n/dev/sdb1 /run/media/u/USB 500 100\n/dev/loop0 /snap/foo 10 1\n'`)
	writeTool(t, env.bin, "lsblk", `
if [ "$1" = "-d" ] && [ "$3" = "LABEL" ]; then
  case "$4" in /dev/sdb1) echo USB ;; *) echo "" ;; esac
  exit 0
fi
if [ "$1" = "-d" ] && [ "$3" = "RM,HOTPLUG,TRAN,SUBSYSTEMS" ]; then
  case "$4" in
    /dev/sda2) echo "0 0 sata block:scsi" ;;
    /dev/sdb1|/dev/sdb) echo "1 1 usb block:usb" ;;
    *) echo "0 0 sata block:scsi" ;;
  esac
  exit 0
fi
if [ "$1" = "-no" ] && [ "$2" = "PKNAME" ]; then
  case "$3" in /dev/sdb1) echo sdb ;; *) echo "" ;; esac
  exit 0
fi
if [ "$1" = "-J" ] && [ "$2" = "-b" ]; then
  cat "$FAKE_LSBLK_JSON"
  exit 0
fi
exit 1
`)
	writeTool(t, env.bin, "gio", `
printf 'Volume(0): Phone\n  GProxyVolumeMonitorMTP\n  unix-device: "/dev/bus/usb/001/002"\nVolume(1): Mounted Phone\n  GProxyVolumeMonitorMTP\n  unix-device: "/dev/bus/usb/001/003"\n  Mount(1): /run/user/1000/gvfs/mtp:host\n'
`)
	gvfsDir := filepath.Join(env.root, "gvfs")
	mtpDir := filepath.Join(env.root, "mtpdir")
	for _, d := range []string{
		gvfsDir, mtpDir,
		filepath.Join(gvfsDir, "plain_name"),
		filepath.Join(gvfsDir, "smb:host=server%2Cshare"),
	} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(gvfsDir, "fileonly"), "x", 0644)
	procPath := filepath.Join(env.root, "mounts")
	mounts := "mtpfs1 " + mtpDir + " fuse.mtpfs rw 0 0\n" +
		"gvfsd-fuse " + gvfsDir + " fuse.gvfsd-fuse rw 0 0\n"
	writeFile(t, procPath, mounts, 0644)
	oldProc := procMountsPath
	procMountsPath = procPath
	t.Cleanup(func() { procMountsPath = oldProc })

	out, err := captureRun(t, "disks")
	if err != nil {
		t.Fatal(err)
	}
	mptName := filepath.Base(mtpDir)
	want := strings.Join([]string{
		"disk|/|System|1000|400|/dev/sda2",
		"removable|/run/media/u/USB|USB|500|100|/dev/sdb1",
		"removable||SDCARD|2000|0|/dev/sdc1",
		"removable|" + mtpDir + "|" + mptName + "|0|0|mtp",
		"removable|" + filepath.Join(gvfsDir, "plain_name") + "|plain name|0|0|gvfs",
		"removable|" + filepath.Join(gvfsDir, "smb:host=server%2Cshare") + "|server|0|0|gvfs",
		"removable||Phone|0|0|mtp:/dev/bus/usb/001/002",
	}, "\n") + "\n"
	if out != want {
		t.Fatalf("disks output:\n%s\nwant:\n%s", out, want)
	}
}

func setupDriveTools(t *testing.T, env *testEnv) string {
	t.Helper()
	logPath := filepath.Join(env.root, "fs.log")
	t.Setenv("FAKE_FS_LOG", logPath)
	writeTool(t, env.bin, "findmnt", `
printf 'findmnt %s\n' "$*" >> "$FAKE_FS_LOG"
case "$*" in
  *TARGET*)
    if [ -n "${FAKE_FINDMNT_TARGET:-}" ]; then printf '%s\n' "$FAKE_FINDMNT_TARGET"; fi
    ;;
  *SOURCE*)
    if [ -n "${FAKE_FINDMNT_SOURCE:-}" ]; then printf '%s\n' "$FAKE_FINDMNT_SOURCE"; fi
    ;;
esac
exit 0
`)
	writeTool(t, env.bin, "udisksctl", `
printf 'udisksctl %s\n' "$*" >> "$FAKE_FS_LOG"
if [ "$1" = "mount" ] && [ "$2" = "-b" ] && [ -n "${FAKE_UDISKS_MOUNT:-}" ]; then
  printf 'Mounted %s at %s.\n' "$3" "$FAKE_UDISKS_MOUNT"
  exit 0
fi
if [ "$1" = "unmount" ] && [ -n "${FAKE_UDISKS_FAIL:-}" ]; then
  case "$3" in *"$FAKE_UDISKS_FAIL"*) exit 1 ;; esac
fi
exit 0
`)
	writeTool(t, env.bin, "gio", `
printf 'gio %s\n' "$*" >> "$FAKE_FS_LOG"
if [ "$1" = "mount" ] && [ "$2" = "-e" ] && [ "${FAKE_GIO_EJECT_FAIL:-0}" = "1" ]; then exit 1; fi
if [ "$1" = "mount" ] && [ "$2" = "-u" ] && [ "${FAKE_GIO_UNMOUNT_FAIL:-0}" = "1" ]; then exit 1; fi
exit 0
`)
	writeTool(t, env.bin, "lsblk", `
printf 'lsblk %s\n' "$*" >> "$FAKE_FS_LOG"
case "$*" in
  *"-no PKNAME"*) printf '%s\n' "${FAKE_LSBLK_PKNAME:-}" ;;
  *"-lnpo NAME,MOUNTPOINT"*) printf '/dev/sdb1\n/dev/sdb1 /run/media/u/USB\n' ;;
esac
exit 0
`)
	writeTool(t, env.bin, "umount", `
printf 'umount %s\n' "$*" >> "$FAKE_FS_LOG"
exit 1
`)
	writeTool(t, env.bin, "fuser", `
printf 'fuser %s\n' "$*" >> "$FAKE_FS_LOG"
printf '123 456\n'
exit 1
`)
	oldBlock := blockDeviceCheck
	blockDeviceCheck = func(p string) bool { return strings.HasPrefix(p, "/dev/") }
	t.Cleanup(func() { blockDeviceCheck = oldBlock })
	return logPath
}

func readLog(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestMountUnmountEject(t *testing.T) {
	t.Run("mountdisk findmnt", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		mp := filepath.Join(env.root, "mnt")
		if err := os.MkdirAll(mp, 0755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_FINDMNT_TARGET", mp)
		out, err := captureRun(t, "mountdisk", "/dev/sdb1")
		if err != nil || out != mp+"\n" {
			t.Fatalf("mountdisk = %q, %v", out, err)
		}
		if !strings.Contains(readLog(logPath), "findmnt -n -o TARGET /dev/sdb1") {
			t.Fatalf("log = %q", readLog(logPath))
		}
	})

	t.Run("mountdisk udisks", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		mp := filepath.Join(env.root, "mnt2")
		if err := os.MkdirAll(mp, 0755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_UDISKS_MOUNT", mp)
		out, err := captureRun(t, "mountdisk", "/dev/sdb1")
		if err != nil || out != mp+"\n" {
			t.Fatalf("mountdisk = %q, %v", out, err)
		}
		if !strings.Contains(readLog(logPath), "udisksctl mount -b /dev/sdb1") {
			t.Fatalf("log = %q", readLog(logPath))
		}
	})

	t.Run("mountdisk mtp", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		gvfs := filepath.Join(env.root, "gvfs")
		mp := filepath.Join(gvfs, "mtp:phone")
		if err := os.MkdirAll(mp, 0755); err != nil {
			t.Fatal(err)
		}
		oldGlob := gvfsMtpGlob
		gvfsMtpGlob = filepath.Join(gvfs, "mtp:*")
		t.Cleanup(func() { gvfsMtpGlob = oldGlob })
		out, err := captureRun(t, "mountdisk", "mtp:phone")
		if err != nil || out != mp+"\n" {
			t.Fatalf("mountdisk mtp = %q, %v", out, err)
		}
		if !strings.Contains(readLog(logPath), "gio mount -d phone") {
			t.Fatalf("log = %q", readLog(logPath))
		}
	})

	t.Run("mountdisk missing dev", func(t *testing.T) {
		env := newTestEnv(t)
		setupDriveTools(t, env)
		if _, err := captureRun(t, "mountdisk"); exitCode(err) != 1 {
			t.Fatalf("mountdisk missing dev exit = %d", exitCode(err))
		}
	})

	t.Run("unmountdisk path and block", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		mp := filepath.Join(env.root, "mnt")
		if err := os.MkdirAll(mp, 0755); err != nil {
			t.Fatal(err)
		}
		if _, err := captureRun(t, "unmountdisk", mp); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(readLog(logPath), "udisksctl unmount -p "+mp) {
			t.Fatalf("log = %q", readLog(logPath))
		}
		if err := os.WriteFile(logPath, nil, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := captureRun(t, "unmountdisk", "/dev/sdb1"); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(readLog(logPath), "udisksctl unmount -b /dev/sdb1") {
			t.Fatalf("log = %q", readLog(logPath))
		}
	})

	t.Run("unmountdisk fallback", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		mp := filepath.Join(env.root, "mnt")
		if err := os.MkdirAll(mp, 0755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_UDISKS_FAIL", mp)
		t.Setenv("FAKE_FINDMNT_SOURCE", "/dev/sdb1")
		if _, err := captureRun(t, "unmountdisk", mp); err != nil {
			t.Fatal(err)
		}
		logData := readLog(logPath)
		if !strings.Contains(logData, "udisksctl unmount -p "+mp) ||
			!strings.Contains(logData, "findmnt -n -o SOURCE "+mp) ||
			!strings.Contains(logData, "udisksctl unmount -b /dev/sdb1") {
			t.Fatalf("log = %q", logData)
		}
	})

	t.Run("ejectdisk block", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		t.Setenv("FAKE_LSBLK_PKNAME", "sdb")
		out, err := captureRun(t, "ejectdisk", "/dev/sdb1")
		if err != nil || out != "OK\n" {
			t.Fatalf("eject = %q, %v", out, err)
		}
		logData := readLog(logPath)
		if !strings.Contains(logData, "udisksctl unmount -b /dev/sdb1") ||
			!strings.Contains(logData, "udisksctl power-off -b /dev/sdb") {
			t.Fatalf("log = %q", logData)
		}
	})

	t.Run("ejectdisk busy", func(t *testing.T) {
		env := newTestEnv(t)
		setupDriveTools(t, env)
		t.Setenv("FAKE_LSBLK_PKNAME", "sdb")
		t.Setenv("FAKE_UDISKS_FAIL", "/dev/sdb1")
		out, err := captureRun(t, "ejectdisk", "/dev/sdb1")
		if exitCode(err) != 1 || out != "ERROR busy 2\n" {
			t.Fatalf("eject busy = %q, exit %d", out, exitCode(err))
		}
	})

	t.Run("ejectdisk gio fallback", func(t *testing.T) {
		env := newTestEnv(t)
		logPath := setupDriveTools(t, env)
		out, err := captureRun(t, "ejectdisk", "/media/phone")
		if err != nil || out != "OK\n" {
			t.Fatalf("eject gio = %q, %v", out, err)
		}
		if !strings.Contains(readLog(logPath), "gio mount -e /media/phone") {
			t.Fatalf("log = %q", readLog(logPath))
		}
		if err := os.WriteFile(logPath, nil, 0644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_GIO_EJECT_FAIL", "1")
		t.Setenv("FAKE_GIO_UNMOUNT_FAIL", "1")
		out, err = captureRun(t, "ejectdisk", "/media/phone")
		if exitCode(err) != 1 || out != "ERROR fail\n" {
			t.Fatalf("eject fail = %q, exit %d", out, exitCode(err))
		}
	})
}

func TestAutomount(t *testing.T) {
	env := newTestEnv(t)
	autoJSON := `{"blockdevices":[
 {"path":"/dev/sda","type":"disk","fstype":null,"mountpoint":null,"rm":false,"hotplug":false,"tran":"sata","children":[
  {"path":"/dev/sda1","type":"part","fstype":"ext4","mountpoint":"/","rm":false,"hotplug":false,"tran":null}
 ]},
 {"path":"/dev/sdb","type":"disk","fstype":null,"mountpoint":null,"rm":true,"hotplug":true,"tran":"usb","children":[
  {"path":"/dev/sdb1","type":"part","fstype":"vfat","mountpoint":null,"rm":true,"hotplug":true,"tran":null},
  {"path":"/dev/sdb2","type":"part","fstype":"crypto_LUKS","mountpoint":null,"rm":true,"hotplug":true,"tran":null},
  {"path":"/dev/sdb3","type":"part","fstype":"ext4","mountpoint":"/run/media/u/USB","rm":true,"hotplug":true,"tran":null}
 ]},
 {"path":"/dev/mmcblk0","type":"disk","fstype":null,"mountpoint":null,"rm":false,"hotplug":false,"tran":"mmc","children":[
  {"path":"/dev/mmcblk0p1","type":"part","fstype":"vfat","mountpoint":null,"rm":false,"hotplug":false,"tran":null}
 ]},
 {"path":"/dev/sdc","type":"disk","fstype":null,"mountpoint":null,"rm":false,"hotplug":false,"tran":"sata","children":[
  {"path":"/dev/sdc1","type":"part","fstype":"vfat","mountpoint":null,"rm":false,"hotplug":false,"tran":null}
 ]}
]}`
	jsonPath := filepath.Join(env.root, "auto.json")
	writeFile(t, jsonPath, autoJSON, 0644)
	t.Setenv("FAKE_AUTO_JSON", jsonPath)
	logPath := filepath.Join(env.root, "auto.log")
	t.Setenv("FAKE_AUTO_LOG", logPath)
	writeTool(t, env.bin, "lsblk", `cat "$FAKE_AUTO_JSON"`)
	writeTool(t, env.bin, "udisksctl", `printf 'udisksctl %s\n' "$*" >> "$FAKE_AUTO_LOG"`)
	if _, err := captureRun(t, "automount"); err != nil {
		t.Fatal(err)
	}
	want := "udisksctl mount -b /dev/sdb1 --no-user-interaction\n" +
		"udisksctl mount -b /dev/mmcblk0p1 --no-user-interaction\n"
	if got := readLog(logPath); got != want {
		t.Fatalf("automount log:\n%s\nwant:\n%s", got, want)
	}
}

func TestParseUdisksMount(t *testing.T) {
	if got := parseUdisksMount("Mounted /dev/sdb1 at /run/media/u/Card.\n"); got != "/run/media/u/Card" {
		t.Fatalf("parseUdisksMount = %q", got)
	}
	if got := parseUdisksMount("Error mounting /dev/sdb1\n"); got != "" {
		t.Fatalf("parseUdisksMount error = %q", got)
	}
}
