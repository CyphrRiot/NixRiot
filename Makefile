SHELL := bash

.PHONY: check check-syntax check-qml build iso switch local sync update fmt test-backup test-vault bump ship ship-major release release-major do-release publish

VERSION_FILE = VERSION
CHANGELOG = CHANGELOG.md
EDITOR ?= hx
# The tag marks the version; the release marks the artifact. So bump tags and
# stops, and PUBLISH=0 only skips the ISO build and the GitHub release.
PUBLISH ?= 1
SIGNKEY ?= $(HOME)/.ssh/nixriot.pub
SECKEY ?= $(HOME)/.ssh/nixriot

check:
	nix flake check

# Nix parses the modules, not what they generate: the fish config, the shell
# scripts and the Lua are all written as strings, so a syntax error in them
# builds cleanly and only breaks the running shell. Render the generated fish
# config and parse everything the way its own interpreter would.
check-syntax:
	@set -euo pipefail; \
	  user=$$(nix eval --json .#nixosConfigurations.installed.config.home-manager.users \
	            --apply 'builtins.attrNames' | tail -1 | tr -d '[]"'); \
	  cfg=$$(nix build --no-link --print-out-paths \
	          ".#nixosConfigurations.installed.config.home-manager.users.$$user.xdg.configFile.\"fish/config.fish\".source"); \
	  fish -n "$$cfg"; \
	  echo "fish config: ok"; \
	  n=0; \
	  for f in $$(find panacea -name '*.sh'); do bash -n "$$f" || exit 1; n=$$((n+1)); done; \
	  echo "shell scripts: ok ($$n)"; \
	  if command -v luac >/dev/null 2>&1; then \
	    m=0; for f in $$(find panacea -name '*.lua'); do luac -p "$$f" || exit 1; m=$$((m+1)); done; \
	    echo "lua: ok ($$m)"; \
	  else \
	    echo "lua: skipped (luac not installed)"; \
	  fi

# Load every Qt-only QML component offscreen and fail on missing types or
# properties. qmllint cannot resolve the QtQuick.Shapes module, so a property
# like LinearGradient.angle passed it and only failed once the desktop was
# already switched to it. Components that import Quickshell are skipped: their
# plugin does not load outside quickshell itself.
check-qml:
	@set -uo pipefail; \
	  src=panacea/panacea; \
	  tmp=$$(mktemp -d); \
	  trap 'rm -rf "$$tmp"' EXIT; \
	  cp -a "$$src"/. "$$tmp"/; \
	  export QML2_IMPORT_PATH=/run/current-system/sw/lib/qt-6/qml; \
	  export QML_IMPORT_PATH="$$QML2_IMPORT_PATH"; \
	  printf '%s\n' \
	    'import QtQuick' \
	    'QtObject {' \
	    '    property color colBg: "#000000"' \
	    '    property color colFg: "#e5d1c5"' \
	    '    property color colOn: "#50c9c3"' \
	    '    property color colMuted: "#8a706b"' \
	    '    property color colLine: "#333333"' \
	    '    property color colHover: "#222222"' \
	    '    property color colCrit: "#f7768e"' \
	    '    property string fontFam: "sans-serif"' \
	    '    property int fontSize: 13' \
	    '    property real mutedAlpha: 0.7' \
	    '    property var cfg: QtObject { property bool featWidgets: false; property bool featPlayer: false; property var alarms: [] }' \
	    '    property var screen: null' \
	    '    function tr(s) { return s }' \
	    '    function playSound(n) {}' \
	    '}' > "$$tmp/Stub.qml"; \
	  n=0; bad=0; skipped=0; \
	  for f in "$$tmp"/*.qml; do \
	    name=$$(basename "$$f" .qml); \
	    case "$$name" in main|Stub|lock|shell) continue ;; esac; \
	    case "$$name" in [[:upper:]]*) ;; *) continue ;; esac; \
	    if rg -q '^import Quickshell' "$$f" 2>/dev/null || grep -q '^import Quickshell' "$$f"; then \
	      skipped=$$((skipped+1)); continue; \
	    fi; \
	    if rg -q 'property var sys|required property var sys' "$$f" 2>/dev/null; then \
	      bind='  C.'"$$name"' { sys: parent.stub }'; \
	    else \
	      bind='  C.'"$$name"' { }'; \
	    fi; \
	    printf 'import QtQuick\nimport "file://%s" as C\nWindow { width: 400; height: 300; visible: true\n  property var stub: Stub {}\n%s\n}\n' "$$tmp" "$$bind" > "$$tmp/main.qml"; \
	    out=$$(QT_QPA_PLATFORM=offscreen timeout 25 qmlscene "$$tmp/main.qml" 2>&1 || true); \
	    if printf '%s' "$$out" | grep -q 'quickshell'; then \
	      skipped=$$((skipped+1)); continue; \
	    fi; \
	    n=$$((n+1)); \
	    if printf '%s' "$$out" | grep -qE 'is not installed|unavailable|non-existent property|is not a type|Expected'; then \
	      printf '%s\n' "$$out" | grep -E 'is not installed|unavailable|non-existent property|is not a type|Expected' | head -3; \
	      bad=$$((bad+1)); \
	    fi; \
	  done; \
	  if [ "$$bad" -gt 0 ]; then echo "qml: $$bad of $$n components failed to load"; exit 1; fi; \
	  echo "qml: ok ($$n checked, $$skipped skipped for Quickshell)"

build:
	nix build .#nixosConfigurations.nixriot.config.system.build.toplevel

iso:
	nix build .#iso

switch:
	sudo nixos-rebuild switch --flake .#nixriot

# Build and activate the working tree on this machine. Syncs the tree into
# /etc/nixriot first (via the sync dependency), so the feature installer and
# any local nixos-rebuild build from the same code.
local: check-syntax sync
	@set -euo pipefail; \
	  dst=/tmp/nixriot-candidate; \
	  rm -rf "$$dst"; \
	  mkdir -p "$$dst"; \
	  rsync -a --exclude .git "$(CURDIR)/" "$$dst/"; \
	  cp /etc/nixriot/hosts/installed/local.nix \
	     /etc/nixriot/hosts/installed/hardware-configuration.nix "$$dst/hosts/installed/"; \
	  if [ -f /etc/nixriot/hosts/installed/features.nix ]; then \
	    cp /etc/nixriot/hosts/installed/features.nix "$$dst/hosts/installed/"; \
	  fi; \
	  sudo nixos-rebuild switch --flake "$$dst#installed"; \
	  if systemctl --user cat panacea-shell.service >/dev/null 2>&1; then \
	    "/run/current-system/sw/bin/nixriot" shell restart >/dev/null 2>&1 || true; \
	  fi; \
	  for i in 1 2 3 4 5 6 7 8 9 10; do \
	    systemctl --user is-active --quiet panacea-shell.service && break; \
	    sleep 1; \
	  done; \
	  if ! systemctl --user is-active --quiet panacea-shell.service; then \
	    systemctl --user reset-failed panacea-shell.service || true; \
	    printf '\n'; \
	    printf '*** panacea-shell is not running after the switch.\n'; \
	    printf '*** QML error:\n'; \
	    journalctl --user -u panacea-shell.service -n 40 --no-pager \
	      | grep -iE 'caused by|Failed to load' || true; \
	    printf '\n*** Roll back with: sudo nixos-rebuild switch --rollback\n'; \
	    exit 1; \
	  fi

# Sync the working tree into /etc/nixriot, machine files preserved. This is
# what the update path does from a release, but from the repo, so unreleased
# fixes reach the installed system's feature installer on this machine. It
# diverges from upstream until the next release.
sync:
	@set -euo pipefail; \
	  sudo rsync -a --delete --exclude .git \
	    --exclude hosts/installed/local.nix \
	    --exclude hosts/installed/features.nix \
	    --exclude hosts/installed/hardware-configuration.nix \
	    "$(CURDIR)/" /etc/nixriot/

update:
	@set -euo pipefail; \
	  oldpkg=$$(git show HEAD:flake.lock | jq -r '.nodes.nixpkgs.locked.lastModified'); \
	  oldhm=$$(git show HEAD:flake.lock | jq -r '.nodes."home-manager".locked.lastModified'); \
	  nix flake update nixpkgs home-manager; \
	  newpkg=$$(jq -r '.nodes.nixpkgs.locked.lastModified' flake.lock); \
	  newhm=$$(jq -r '.nodes."home-manager".locked.lastModified' flake.lock); \
	  git add flake.lock; \
	  if git diff --cached --quiet; then \
	    echo "nixpkgs is already up to date"; \
	    exit 0; \
	  fi; \
	  note=""; \
	  if [ "$$oldpkg" != "$$newpkg" ]; then \
	    note="nixpkgs from $$(date -u -d @$$oldpkg +%F) to $$(date -u -d @$$newpkg +%F)"; \
	  fi; \
	  if [ "$$oldhm" != "$$newhm" ]; then \
	    hm="home-manager from $$(date -u -d @$$oldhm +%F) to $$(date -u -d @$$newhm +%F)"; \
	    if [ -n "$$note" ]; then note="$$note, $$hm"; else note="$$hm"; fi; \
	  fi; \
	  if [ -n "$$note" ]; then \
	    line="- Every package moved: $$note. Updates after a pin change download and rebuild far more than usual, so give this one longer than the last few."; \
	    awk -v line="$$line" 'function emit() { sub(/\n+$$/, "", buf); print buf; print ""; print line; print ""; buf = "" } /^## Unreleased$$/ { insec = 1; print; next } insec { if (/^## /) { emit(); insec = 0; print; next } if (/^- Every package moved: /) next; buf = buf $$0 "\n"; next } { print } END { if (insec) emit() }' CHANGELOG.md > CHANGELOG.md.new; \
	    mv CHANGELOG.md.new CHANGELOG.md; \
	    git add CHANGELOG.md; \
	  fi; \
	  git commit -m "Update nixpkgs"; \
	  prev=$$(git show HEAD~1:flake.lock | jq -r '.nodes.nixpkgs.locked.rev'); \
	  cur=$$(jq -r '.nodes.nixpkgs.locked.rev' flake.lock); \
	  echo; \
	  echo "nixpkgs: $$prev -> $$cur"; \
	  echo "https://github.com/NixOS/nixpkgs/compare/$$prev...$$cur"

fmt:
	nix fmt

# Exercise the backup script end to end in /tmp. NIXRIOT_BACKUP_TEST=1 makes the
# script skip the mount, encryption and space guards, so it runs against a
# scratch directory instead of a real drive.
test-backup:
	@set -euo pipefail; \
	  t=$$(mktemp -d /tmp/nixriot-backup-test.XXXXXX); \
	  trap 'rm -rf "$$t"' EXIT; \
	  mkdir -p "$$t/src/sub" "$$t/dst/home"; \
	  head -c 33554432 /dev/urandom > "$$t/src/big.bin"; \
	  printf 'one\n' > "$$t/src/one.txt"; \
	  printf 'two\n' > "$$t/src/sub/two.txt"; \
	  printf 'stale\n' > "$$t/dst/home/stale.txt"; \
	  run() { HOME="$$t/src" NIXRIOT_BACKUP_TEST=1 bash panacea/panacea/scripts/backup.sh "$$@"; }; \
	  echo "== first run"; \
	  run backup "$$t/dst" > "$$t/first.out"; cat "$$t/first.out"; \
	  rg -q '^PLAN files=3 bytes=[0-9]+ deletes=1 free=' "$$t/first.out"; \
	  rg -q '^DONE ok' "$$t/first.out"; \
	  test -f "$$t/dst/home/one.txt" && test -f "$$t/dst/home/sub/two.txt"; \
	  test -f "$$t/dst/home/big.bin" && test ! -e "$$t/dst/home/stale.txt"; \
	  test -f "$$t/dst/system/manifest.txt"; \
	  echo "== second run, nothing changed"; \
	  run backup "$$t/dst" > "$$t/second.out"; cat "$$t/second.out"; \
	  rg -q '^PLAN files=0 bytes=0 deletes=0' "$$t/second.out"; \
	  rg -q '^DONE ok' "$$t/second.out"; \
	  echo "== a new file"; \
	  printf 'three\n' > "$$t/src/three.txt"; \
	  run backup "$$t/dst" > "$$t/third.out"; \
	  test -f "$$t/dst/home/three.txt" && rg -q '^DONE ok' "$$t/third.out"; \
	  echo "== verify"; \
	  run verify "$$t/dst" > "$$t/verify.out"; cat "$$t/verify.out"; \
	  rg -q '^DONE ok' "$$t/verify.out"; \
	  echo "== an unmounted directory is not a drive"; \
	  HOME="$$t/src" bash panacea/panacea/scripts/backup.sh status "$$t/dst" > "$$t/status.out"; \
	  cat "$$t/status.out"; \
	  rg -qx 'mounted=no' "$$t/status.out"; \
	  echo "== cancel through a scope"; \
	  head -c 268435456 /dev/urandom > "$$t/src/huge.bin"; \
	  systemd-run --user --scope --collect --quiet --unit=panacea-backup-test \
	    env HOME="$$t/src" NIXRIOT_BACKUP_TEST=1 NIXRIOT_BACKUP_BWLIMIT=10000 \
	    bash panacea/panacea/scripts/backup.sh backup "$$t/dst" > "$$t/cancel.out" 2>&1 & \
	  sleep 3; \
	  systemctl --user kill --signal=SIGTERM panacea-backup-test.scope || true; \
	  wait || true; \
	  for _ in 1 2 3 4 5 6 7 8 9 10; do \
	    pgrep -f "[r]sync .*nixriot-backup-test" >/dev/null || break; \
	    sleep 0.5; \
	  done; \
	  if pgrep -f "[r]sync .*nixriot-backup-test" >/dev/null; then \
	    echo "FAIL: rsync survived the cancel"; exit 1; \
	  fi; \
	  cat "$$t/cancel.out"; \
	  rg -q '^DONE cancelled' "$$t/cancel.out"; \
	  echo "== test-backup: OK"

# Exercise the vault end to end in a scratch HOME. A failing pinentry is first
# in PATH, so the test proves the GPG calls never reach pinentry or the agent.
test-vault:
	@set -euo pipefail; \
	  t=$$(mktemp -d /tmp/nixriot-vault-test.XXXXXX); \
	  trap 'rm -rf "$$t"' EXIT; \
	  mkdir -p "$$t/home/.gnupg" "$$t/run" "$$t/fake"; \
	  printf '#!/bin/sh\necho invoked >> "%s/marker"\nexit 1\n' "$$t" > "$$t/fake/pinentry"; \
	  chmod +x "$$t/fake/pinentry"; \
	  printf 'pinentry-program %s/pinentry\n' "$$t/fake" > "$$t/home/.gnupg/gpg-agent.conf"; \
	  chmod 700 "$$t/home/.gnupg"; \
	  home="$$t/home"; \
	  store="$$home/.local/share/panacea/vault.enc"; \
	  (cd source && CGO_ENABLED=0 go build -o "$$t/nixriot" .); \
	  v="$$t/nixriot"; \
	  run() { HOME="$$home" XDG_RUNTIME_DIR="$$t/run" DISPLAY= WAYLAND_DISPLAY= GPG_TTY= \
	          PATH="$$t/fake:$$PATH" "$$v" vault "$$@"; }; \
	  echo "== save and load"; \
	  printf 'pw\n[{"id":"1","label":"x"}]\n' | run save; \
	  test "$$(printf 'pw\n' | run load)" = '[{"id":"1","label":"x"}]'; \
	  test ! -e "$$t/marker" || { echo "FAIL: pinentry was invoked"; exit 1; }; \
	  echo "== wrong password"; \
	  if printf 'wrong\n' | run load >/dev/null 2>&1; then \
	    echo "FAIL: a wrong password opened the vault"; exit 1; \
	  fi; \
	  echo "== tampered store"; \
	  cp "$$store" "$$t/good"; \
	  printf '\000' | dd of="$$store" bs=1 seek=40 conv=notrunc status=none; \
	  if printf 'pw\n' | run load >/dev/null 2>&1; then \
	    echo "FAIL: a tampered store opened"; exit 1; \
	  fi; \
	  cp "$$t/good" "$$store"; \
	  echo "== legacy openssl store"; \
	  printf pw > "$$t/pwfile"; \
	  printf '[{"id":"old"}]' | openssl enc -aes-256-cbc -pbkdf2 -iter 240000 \
	    -salt -out "$$store" -pass file:"$$t/pwfile"; \
	  test "$$(printf 'pw\n' | run load)" = '[{"id":"old"}]'; \
	  echo "== wipe"; \
	  run wipe; \
	  test ! -e "$$store"; \
	  test ! -e "$$t/marker" || { echo "FAIL: pinentry was invoked"; exit 1; }; \
	  echo "== test-vault: OK"

# Bump the version, commit and tag it, so installed machines see the update,
# without building an ISO or creating a GitHub release. 'make release' then
# publishes that same version.
bump:
	@$(MAKE) --no-print-directory do-release BUMP=minor PUBLISH=0

# Bump and publish to installed machines without building an ISO or creating a
# GitHub release. The version and tag are the whole change: machines compare
# VERSION with main, so pushing both is the release.
ship: check-syntax
	@$(MAKE) --no-print-directory do-release BUMP=minor PUBLISH=0
	git push origin main
	git push origin "v$$(cat VERSION)"

# Ship a deliberate major release without building the ISO or creating a GitHub
# release; the tag and push are the whole update.
ship-major: check-syntax
	@$(MAKE) --no-print-directory do-release BUMP=major PUBLISH=0
	git push origin main
	git push origin "v$$(cat VERSION)"

release:
	@$(MAKE) --no-print-directory do-release BUMP=minor

release-major:
	@$(MAKE) --no-print-directory do-release BUMP=major

do-release:
	@set -euo pipefail; \
	  old=$$(cat $(VERSION_FILE)); \
	  tmp=$$(mktemp -d); \
	  trap 'rm -rf "$$tmp"' EXIT; \
	  cp $(VERSION_FILE) $(CHANGELOG) README.md "$$tmp/"; \
	  major=$${old%%.*}; \
	  minor=$${old#*.}; \
	  if [ -n "$$(git tag -l "v$$old")" ]; then \
	    if [ "$(PUBLISH)" = 1 ] && gh auth status >/dev/null 2>&1 && ! gh release view "v$$old" >/dev/null 2>&1; then \
	      echo "v$$old is tagged but not published. Publishing it now."; \
	      $(MAKE) --no-print-directory do-publish; \
	      exit 0; \
	    fi; \
	    section=Unreleased; \
	    case "$(BUMP)" in \
	      minor) minor_num=$$((10#$${minor:-0} + 1)); \
	             new="$$major.$$(printf '%02d' "$$minor_num")" ;; \
	      major) new="$$((major + 1)).0" ;; \
	      *) echo "usage: make release | make release-major"; exit 1 ;; \
	    esac; \
	  else \
	    section="$$old"; \
	    new="$$old"; \
	    echo "v$$old has no tag yet: releasing it as it stands."; \
	  fi; \
	  notes() { \
	    awk -v h="## $$section" \
	      '$$0 == h { f = 1; next } /^## / { f = 0 } f && /^- / { print }' $(CHANGELOG); \
	  }; \
	  if [ -z "$$(notes)" ]; then \
	    line=$$(awk -v h="## $$section" '$$0 == h { print NR + 1; exit }' $(CHANGELOG)); \
	    echo "No notes under '## $$section'. Write bullets under it in $(CHANGELOG) (line $$line)."; \
	    $(EDITOR) $(CHANGELOG) || echo "The editor exited with an error."; \
	  fi; \
	  [ -n "$$(notes)" ] || { \
	    echo "Still nothing under '## $$section'. Nothing released."; \
	    echo "Add bullets under '## $$section' in $(CHANGELOG), then run make release again."; \
	    exit 1; \
	  }; \
	  if [ "$$section" = "Unreleased" ]; then \
	    if [ "$(PUBLISH)" = 1 ]; then echo "Releasing $$old -> $$new"; else echo "Bumping $$old -> $$new"; fi; \
	    awk -v new="## $$new" \
	      '/^## Unreleased/ { print "## Unreleased"; print ""; print new; next } { print }' \
	      $(CHANGELOG) > $(CHANGELOG).tmp; \
	    mv $(CHANGELOG).tmp $(CHANGELOG); \
	    printf '%s\n' "$$new" > $(VERSION_FILE); \
	  fi; \
	  sed -i "s|badge/version-[0-9.]*-|badge/version-$$new-|" README.md; \
	  if [ "$(PUBLISH)" = 1 ]; then msg="Release $$new"; else msg="Version $$new"; fi; \
	  if [ -n "$$(git status --porcelain)" ]; then \
	    git add -A; \
	    echo; \
	    git --no-pager diff --cached --stat; \
	    echo; \
	    read -r -p "Commit everything as '$$msg'? [Y/n] " commit_answer; \
	    case "$$commit_answer" in \
	      ""|y|Y) ;; \
	      *) \
	        git reset -q; \
	        cp "$$tmp/$(VERSION_FILE)" $(VERSION_FILE); \
	        cp "$$tmp/$(CHANGELOG)" $(CHANGELOG); \
	        cp "$$tmp/README.md" README.md; \
	        echo "Nothing committed or tagged. The release files were put back."; \
	        exit 0; \
	        ;; \
	    esac; \
	    git commit -q -m "$$msg"; \
	  fi; \
	  git -c gpg.format=ssh -c user.signingkey=$(SIGNKEY) tag -s "v$$new" -m "NixRiot v$$new"; \
	  echo "Tagged v$$new."; \
	  if [ "$(PUBLISH)" = 1 ]; then \
	    $(MAKE) --no-print-directory do-publish; \
	  else \
	    echo "No ISO built. 'make release' publishes v$$new when it is wanted."; \
	  fi

publish:
	@$(MAKE) --no-print-directory do-publish

do-publish:
	@set -euo pipefail; \
	  ver=$$(cat $(VERSION_FILE)); \
	  gh auth status >/dev/null 2>&1 || { \
	    echo "gh is not authenticated. Run 'gh auth login' first."; \
	    exit 1; \
	  }; \
	  [ -z "$$(git status --porcelain)" ] || { \
	    echo "The working tree is dirty. Commit or stash before publishing v$$ver."; \
	    git status --short; \
	    exit 1; \
	  }; \
	  tag=$$(git rev-parse "v$$ver^{commit}" 2>/dev/null || true); \
	  [ "$$tag" = "$$(git rev-parse HEAD)" ] || { \
	    echo "HEAD is not the commit tagged v$$ver. Check out the tag before publishing."; \
	    exit 1; \
	  }; \
	  echo "Publishing v$$ver at commit $$tag."; \
	  echo "Building the ISO for v$$ver. This takes a few minutes."; \
	  nix build .#iso; \
	  sha256sum result/iso/NixRiot.iso | sed 's| result/iso/|  |' > SHA256SUMS; \
	  rm -f SHA256SUMS.sig; \
	  ssh-keygen -Y sign -f $(SECKEY) -n file SHA256SUMS; \
	  notes() { \
	    awk -v h="## $$ver" '$$0 == h { f = 1; next } /^## / { f = 0 } f' $(CHANGELOG); \
	  }; \
	  echo; \
	  echo "About to publish v$$ver to github.com/CyphrRiot/NixRiot:"; \
	  echo "  result/iso/NixRiot.iso  ($$(du -h result/iso/NixRiot.iso | cut -f1))"; \
	  echo "  SHA256SUMS"; \
	  echo "  SHA256SUMS.sig"; \
	  echo; \
	  releases=$$(gh release list --limit 200 --json tagName -q '.[].tagName' | sort -V || true); \
	  keep_newest=$$(printf '%s\n' "$$releases" | grep -vxF "v$$ver" | tail -n 1 || true); \
	  stale=$$(printf '%s\n' "$$releases" | grep -vxF "v$$ver" | grep -vxF "$$keep_newest" || true); \
	  if [ -n "$$stale" ]; then \
	    echo "Old releases that will be deleted (v$$ver and $$keep_newest are kept):"; \
	    echo "$$stale" | sed 's/^/  /'; \
	    echo; \
	  fi; \
	  read -r -p "Push main and the tag, create the release, and delete the old ones? [Y/n] " answer; \
	  case "$$answer" in n|N) echo "Nothing published. Re-run 'make publish' when ready."; exit 0 ;; *) ;; esac; \
	  git push origin main; \
	  git push origin "v$$ver"; \
	if gh release view "v$$ver" >/dev/null 2>&1; then \
		gh release upload "v$$ver" result/iso/NixRiot.iso SHA256SUMS SHA256SUMS.sig --clobber; \
		gh release edit "v$$ver" --title "NixRiot v$$ver" --notes-file <(notes); \
	else \
		gh release create "v$$ver" --title "NixRiot v$$ver" --notes-file <(notes) \
			result/iso/NixRiot.iso SHA256SUMS SHA256SUMS.sig; \
	fi; \
	  gh release edit "v$$ver" --draft=false >/dev/null; \
	  for f in NixRiot.iso SHA256SUMS SHA256SUMS.sig; do \
	    gh release view "v$$ver" --json assets --jq '.assets[].name' | rg -qx "$$f" || { \
	      echo "v$$ver is missing $$f, or is still a draft."; \
	      exit 1; \
	    }; \
	  done; \
	  echo "Published v$$ver."; \
	  if [ -n "$$stale" ]; then \
	    echo "$$stale" | while read -r old; do gh release delete "$$old" --yes; done; \
	  fi
