# Encrypted RAID plan

Goal: an encrypted, redundant root that a person can set up at install time,
watch from Settings, and recover from when a disk dies, without hand-writing
Nix, without remembering which mapper name belongs to which btrfs device, and
without the repository ever naming a kernel device.

The prompt for this is a recurring complaint from people running btrfs on LUKS2
with RAID1: creating the stack is ten minutes, and managing it is where the time
goes. Recovery, snapshots and scrubbing each have tooling for one layer and
nothing that understands the two together.

This file is the implementation plan, in the shape of `docs/Fingerprint.md`.

## The problem, stated precisely

The recommended stack is LUKS first, btrfs on top of the dm-crypt devices:

```
/dev/disk/by-partlabel/nixriot-p0  ->  LUKS  ->  /dev/mapper/nixroot0
/dev/disk/by-partlabel/nixriot-p1  ->  LUKS  ->  /dev/mapper/nixroot1
                                       btrfs -d raid1 -m raid1 /dev/mapper/nixroot0 /dev/mapper/nixroot1
```

That order is not a preference. btrfs heals only when it can read two
independent devices, so it has to sit above the encryption. The consequences:

1. Two LUKS headers, two keys, both opened before root mounts.
2. btrfs device numbers mean nothing to `cryptsetup`, and mapper names mean
   nothing to btrfs. Every recovery step needs both.
3. `btrfs scrub` reads decrypted data, so it cannot see corruption inside the
   LUKS layer. End to end integrity needs `dm-integrity` underneath.
4. A dead member turns the next boot into a rescue shell unless root is mounted
   with `-o degraded`, and no distribution exposes that as a temporary state.
5. Nothing reports a failing member before boot breaks. `btrfs device stats`
   holds the counters; nobody reads them.

## What existing tools do

| tool | covers | gap |
|---|---|---|
| ZFS | encryption above redundancy, snapshots, scrub, replace | not LUKS, metadata is not encrypted, needs its own boot story |
| bcachefs | the same shape, more snapshot features | experimental, not for an installer |
| Stratis | LUKS + XFS + thin provisioning | no redundancy at all |
| mdadm | RAID | knows nothing about encryption |
| btrfs-assistant, snapper, btrbk, btrfsmaintenance | subvolumes, snapshots, replication, timers | each knows one layer |
| cryptsetup, systemd-cryptenroll | headers and keys | knows nothing about btrfs |

ZFS is the honest answer to "is there a tool that does the whole thing", and it
is why this plan is not "use ZFS": NixRiot's installer, its update path and its
partition layout are all built around LUKS, and a second storage backend is a
different project. What is missing for the LUKS stack is a single owner that
joins the layers, and that is small enough to build.

## Decisions

1. **LUKS under btrfs, always.** Refuse to generate the other order.
2. **Nothing in the tree names a kernel device.** The module takes `/dev/disk/by-id`
   paths supplied by the machine file, and everything after creation addresses
   `/dev/disk/by-partlabel/nixriot-pN` or the btrfs filesystem UUID. This is what
   makes it work on 10k machines with every storage controller in existence,
   including SATA, SD and USB.
3. **The installer discovers, the machine file records.** Discovery is a runtime
   question, so it belongs in the installer; the answer is written into
   `/etc/nixriot/hosts/installed/pools.nix`, which updates preserve, exactly like
   `local.nix` and `hardware-configuration.nix`.
4. **One owner for the stack.** A CLI, `nixriot-pool`, is the only thing that
   touches two layers in one operation. Settings is a view over it.
5. **No automatic repair, no reshaping.** There is nothing to repair against if
   the fault is in the LUKS layer, and pretending otherwise is how tools get a
   reputation for eating arrays.
6. **Integrity is opt in.** `dm-integrity` under each LUKS device is the only
   way scrub can find corruption in the encrypted layer. It costs a second write
   pass; the default is off and the cost is documented where the switch is.
7. **Pools, plural.** Root is one pool; extra drives on a big machine are usually
   another. Only root carries boot wiring, so a data pool cannot make a machine
   unbootable.

## Declaration

```nix
# written by the installer, preserved by updates
nixriot.pools = {
  root = {
    raid = "raid1";                     # see the table below
    devices = [
      "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0W512345"
      "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0W512999"
    ];
    partlabelPrefix = "nixriot";        # -> nixriot-p0, nixriot-p1
    integrity = false;
    subvolumes = [ "root" "home" "nix" "snapshots" ];
  };
  data = {
    raid = "raid10";
    mount = "/data";
    devices = [ /* four or more */ ];
    partlabelPrefix = "nixdata";        # -> nixdata-p0 ..
    keyfile = true;                     # opened by the initrd key file, not a prompt
  };
};
```

`root` is the only pool that carries boot wiring. Any other pool gets a mount, a
key file and a scrub timer, which is what a four or eight disk machine actually
wants: the drives are for data, not for `/`.

From that block the module generates:

- one `boot.initrd.luks.devices.<name>` per member of `root`, addressed by
  partlabel, so every header opens before root is mounted;
- a key file in the initrd for every member after the first, so a passphrase is
  typed once however many devices there are;
- the btrfs `fileSystems` entries with `compress=zstd`, `noatime`, `subvol=`;
- for non-root pools, one mount plus the key file and timer, nothing to do with
  boot;
- a swapfile or zram decision, unchanged from what the repo does today;
- the scrub timer, and the health unit described below.

Today that is three files of hand-written config that must agree with each
other, and none of them can see the stack as a whole.

## More than two drives

The level follows the member count, and two levels are refused whatever the
count.

| members | btrfs | usable | notes |
|---|---|---|---|
| 1 | `single` | all of it | no redundancy, still encrypted |
| 2 | `raid1` | sum / 2 | the common case |
| 3 | `raid1`, metadata `raid1c3` | sum / 2 | metadata gets three copies, data two |
| 4 | `raid10` or `raid1` | sum / 2 | raid10 stripes for speed; moving it to two devices later is a reshape |
| 5 to 8+ | `raid10` | sum / 2 | `raid1` also works and keeps replace simpler |
| any | `raid5`, `raid6` | **refused** | the write hole is real and btrfs says so itself |

Three things this makes different from a pair:

1. **Usable space does not grow with disk count.** btrfs `raid1` keeps two
   copies, distributed, so eight drives give about half their total, same as two.
   Settings must say this before someone buys four drives expecting double, and
   the installer must warn when members are different sizes, since the smallest
   constrains the rest.
2. **One prompt, not n prompts.** Two devices means typing the passphrase twice;
   eight means eight. The first member is unlocked with the passphrase and the
   initrd key file opens the others, which is why the key file is in the
   declaration from the start rather than added later. TPM enrolment has the same
   shape: one `systemd-cryptenroll` per header, so either automate it in `enroll`
   or enrol only the first device and let the key file cover the rest.
3. **The CLI is per pool.** With more than one pool, every command takes a name:
   `nixriot-pool data status`, `nixriot-pool root replace --with …`. The rescue
   shell asks `nixriot-pool list` first when the name is not remembered.

Scrub scales too, so the timer scrubs one device at a time rather than the whole
pool at once.

## CLI surface

`nixriot-pool`, written as a `writeShellScriptBin` in Nix rather than a loose
script, per repo rules. No command takes a kernel device name; the operator
passes `by-id` paths and the tool derives labels.

| command | behaviour |
|---|---|
| `list` | pool names and their member counts, for a rescue shell that does not remember the name |
| `<pool> status` | one table: member, partlabel, LUKS state, btrfs devid, error counters, missing or present. The command to run in a rescue shell |
| `<pool> unlock` | opens every header, so a rescue shell does not need the mapper-to-devid mapping remembered |
| `<pool> mount-degraded` | mounts with `-o degraded` for this boot only, prints what is missing and what to do next |
| `<pool> replace --with /dev/disk/by-id/...` | partitions the new disk, formats a header with the existing key file, opens it, `btrfs replace start`, closes, updates `pools.nix`, prints the rebuild command |
| `<pool> scrub` | runs `btrfs scrub`, reports corrected and uncorrectable counts, exits non-zero on uncorrectable |
| `<pool> keyfile` | writes the 0600 initrd key file; reads the passphrase from the terminal, never from argv |
| `<pool> enroll` | adds a TPM slot with `systemd-cryptenroll` |

Every command refuses to act when the stack is not in the state it assumes,
because the failure mode of guessing here is an unbootable machine. Every
command that changes something also refuses to run against a pool the boot
process depends on unless `root` is the name given, so a mistyped pool cannot
take the machine down.

## Settings

A Devices section, in the shape `docs/Fingerprint.md` proposes for fingerprints:
read-only by default, actions through the existing `panacea-root` helper and its
polkit action, so no user-writable script is ever executed as root.

| section | shown | actions |
|---|---|---|
| Members | device by label, LUKS state, btrfs devid, error counters | none |
| Health | last scrub date and result, missing members | Scrub now |
| Encryption | headers present, TPM slot enrolled or not | Open all, Enrol this machine |
| Recovery | only when a member is missing | Mount degraded, Replace member |

Two rules: every destructive action needs a typed confirmation, and the page
must be fully readable while degraded, because that is when it gets opened.

## Installer

One added step. It enumerates disks with
`lsblk -o NAME,TYPE,SIZE,ROTA,TRAN,MODEL,SERIAL`, skips removable and loop
devices, offers the rest, and:

- one disk: single device, LUKS, btrfs `single`;
- two disks: RAID1, warning when they are different sizes, since the smallest
  constrains usable space;
- three or four: `raid1` (three) or the choice of `raid1` and `raid10` (four),
  with metadata `raid1c3` from three members up;
- five or more: `raid10`, and it states plainly that usable space does not grow
  past half of the total however many are added;
- more than one pool: after root is settled, it offers a second pool for the
  remaining disks, with no boot wiring, so a big machine ends up with `/` on a
  pair and `/data` on the rest.

It writes `pools.nix`, creates GPT partlabels `<prefix>-pN`, and the rest of the
install proceeds as today. The passphrase entry is unchanged, so the existing
cryptsetup step and its verification stay where they are; the key file that saves
typing it n times is generated after the first format.

## Recovery playbooks

Each of these should exist as a `nixriot-pool` command and as a short section in
the README, because they are what people actually search for.

- **One member dead, machine boots to rescue.** `nixriot-pool list`, then
  `nixriot-pool root unlock`, `nixriot-pool root mount-degraded`, replace the
  disk, `nixriot-pool root replace`, rebuild, drop the degraded mount.
- **Machine boots normally but a member is missing.** The health unit has already
  notified; `nixriot-pool root status` shows which; the same replace flow applies.
- **Forgotten which mapper is which.** `status` prints partlabel, mapper and
  devid on one line, which is the whole reason it exists.
- **A data pool with one dead member.** Identical flow with the other name, and
  no boot involvement at all, which is the point of separating the pools.
- **Suspected corruption.** `scrub` reports corrected counts; if uncorrectable
  and integrity is off, the honest answer is that the LUKS layer cannot be
  checked and the plan is restore from the snapshot.

## Health monitoring

A systemd unit, hourly, reading `btrfs device stats` and `cryptsetup status`,
raising an island notification through the same path as the Bluetooth low
battery toast. This is the gap that matters most: a disk dies, nothing says
anything, and the next reboot is a rescue shell. Silence is the bug.

## Testing

Two layers, cheap one first.

1. **Parsers, no privileges.** Capture `lsblk`, `cryptsetup status`,
   `btrfs filesystem show` and `btrfs device stats` output from real machines
   into fixtures, and test the parser plus the devid to partlabel to `by-id`
   mapping against them. The logic lives here, and this runs in a second.
2. **The stack, on loop devices.** Real LUKS, real btrfs, no hardware: files in
   `/tmp`, `losetup`, format, create. The matrix is what matters, and it is
   cheap: one device, a pair, three with metadata `raid1c3`, and four as
   `raid10`. For each, `losetup -d` one device and assert that `status` reports
   it missing, that `mount-degraded` mounts, that `replace` restores, and that
   `scrub` is clean afterwards. Undo is `rm /tmp/*.img`.
3. **The boot path, in QEMU.** The existing recipe in `Internals.md`, two
   virtual disks, install, then `echo 1 > /sys/block/vdb/device/delete` in the
   guest to simulate a dead member. This is the only way to test the initrd
   opening both headers, and a broken initrd is a machine that will not start.

Wrapped as `make test-pool` and `make test-pool-qemu`, inline recipes, no loose
scripts. No part of this ships on "it looks right".

## Rollout

1. `list`, `status`, `unlock` and the health unit, which are read-only and useful
   on existing single-disk machines.
2. The declaration and installer question, so new installs can create a pair, or
   root plus a data pool.
3. `mount-degraded` and `replace`, after the read paths are proven.
4. The Settings page, once the CLI has been used on real hardware enough to know
   which buttons are wanted.

Existing machines gain nothing until they reinstall, and nothing breaks: the
pools block is absent, and the module does what it does today.

## Impact on existing machines

What NixRiot creates today, from the installer:

```
mkfs.fat -F 32            ESP
cryptsetup luksFormat     LUKS2, label nixriot      (installer/default.nix:256)
mkfs.ext4 -F              ext4, label nixroot-root  (installer/default.nix:275)
```

One disk, LUKS2, ext4. There is no btrfs and no RAID anywhere in a current
install.

**The impact is none, by construction.** The module is inert without a
`nixriot.pools` block, and no existing machine has one, so the generated config
is byte for byte what it is today. No migration runs, no kernel module is added,
nothing rebuilds differently.

Three caveats, each of which is a task rather than a note:

1. **There is no migration path, only a reinstall.** LUKS2+ext4 to LUKS2+btrfs
   RAID1 is a new filesystem: backup, reinstall, restore. `btrfs-convert` exists
   and should not be offered, because the failure mode is somebody's only disk.
   The plan is that existing machines keep ext4 and are not touched.
2. **`pools.nix` has to join the preserved files.** `modules/update.nix:100-103`
   preserves exactly `local.nix`, `features.nix` and
   `hardware-configuration.nix` through the `rsync --delete`. Add `pools.nix` to
   that list in the same commit that introduces the file, or the first update
   after somebody creates a pool deletes their pool definition and the next
   rebuild either fails or silently drops a device. This needs a test, because
   it is a data-loss bug rather than a cosmetic one.
3. **The health unit must not assume btrfs.** `btrfs device stats` means nothing
   on ext4, so monitoring needs two modes: LUKS header state and device presence
   for everybody, btrfs counters where there is a btrfs pool. Otherwise the most
   useful part of this work reaches only new installs.

## Should new installs move to btrfs?

Separate question from the redundancy work, and it should be decided on its own
merits. Today's answer is ext4, for the good reason that it is boring.

**What btrfs would buy NixRiot specifically:**

- **Checksums**, so silent corruption is detected rather than copied into every
  backup. ext4 cannot tell you a file went bad.
- **Snapshots of `/` and `/home` before an update.** NixOS generations roll back
  the system, not your data. A snapshot immediately before `nixos-rebuild` is the
  thing that makes "the update broke my setup" a thirty second fix, and it is the
  feature most likely to matter to the people running this.
- **Compression.** The install closure is over 10 GiB, mostly nixpkgs paths that
  compress well. `compress=zstd` is a real saving on write-once data, and it
  should be measured on a real closure rather than assumed.
- **Subvolumes**, which give `/`, `/home`, `/nix` and `snapshots` separate
  lifetimes without a partition table, and make the snapshot story possible at
  all.
- **A path to redundancy** without a different filesystem, which is the whole
  point of the rest of this document.

**What ext4 keeps:**

- Twelve years of boring. Every recovery tool knows it, every live CD mounts it,
  nothing is experimental.
- No copy-on-write fragmentation, which matters for VM images, databases and
  anything that rewrites files in place.
- No swap file caveats. On btrfs a swap file must be created without COW and
  cannot live on a RAID profile, which is a footgun the installer currently does
  not have to think about.
- Simpler backups. `rsync --delete` across btrfs subvolumes has rules; ext4 does
  not.

**The middle path, and my recommendation:** move to btrfs as the single-disk
default **only after** snapshots, scrub and the health unit exist and have run on
this machine and mini for a release cycle. btrfs without those configured is a
more complicated ext4 with more ways to go wrong; btrfs with them is a system
that notices bad disks and can undo a bad update. The order matters more than the
decision.

Two specific things worth measuring before committing: the real compression ratio
on a full closure, and the snapshot retention policy that keeps a comfortable
margin on the smallest supported disk (10 GiB machines exist).

If that decision goes ahead, it stays a single opinionated layout rather than a
user-facing choice, and it should land with `nixos-rebuild`-time snapshots and a
documented rollback command, not as a filesystem swap with the features left
unconfigured.

## Out of scope

Reshaping, growing a pool in place, adding a member to an existing btrfs without
a replace, LVM on top, ZFS import, deduplication, and encrypted swap beyond what
the repo already does.

## Open questions

- **ext4 to btrfs as the default for new installs:** the case and the conditions
  are in the section above. Decide after snapshots, scrub and health exist and
  have run for a release cycle, and measure compression and snapshot retention
  first.
- **Snapshot retention on the smallest supported disk.** 10 GiB machines exist,
  and a snapshot policy that assumes a 2 TB drive will fill them in a week.
- **TPM enrolment:** convenient, and it moves the threat model from "someone with
  the disk" to "someone with the machine". Decision needed, not a default.
- **Second ESP:** mirroring the boot partition across two disks is possible and
  buys a machine that still boots with either disk removed. Worth it on a pair,
  but it is a second change to the installer and should be decided separately.
- **`integrity = true` as the default for new pools:** correctness argues yes,
  throughput argues no. Measure on real hardware before choosing.
- **`raid10` for root:** faster, and more delicate to recover than `raid1`. The
  installer should probably still offer `raid1` as the default at four members,
  with `raid10` as the deliberate choice.
