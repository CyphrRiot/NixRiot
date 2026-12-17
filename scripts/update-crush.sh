#!/usr/bin/env bash
# Bump the pinned Crush prebuilt to the latest GitHub release.
#
# NixRiot pins Crush to a tarball plus its hash, so `nix flake update` never
# moves it. Run this before a release, then build: the version, URL, sourceRoot
# and hash in modules/pkgs/crush.nix are rewritten in place.
set -euo pipefail

repo="charmbracelet/crush"
root="$(cd "$(dirname "$0")/.." && pwd)"
file="$root/modules/pkgs/crush.nix"
changelog="$root/CHANGELOG.md"

tag="$(curl -fsSL "https://api.github.com/repos/$repo/releases/latest" | jq -r .tag_name)"
ver="${tag#v}"
[ -n "$ver" ] || { echo "could not read the latest release tag" >&2; exit 1; }

current="$(sed -n 's/.*version = "\(.*\)";.*/\1/p' "$file")"
if [ "$current" = "$ver" ]; then
  echo "crush $current (already up to date)"
  exit 0
fi

url="https://github.com/$repo/releases/download/$tag/crush_${ver}_Linux_x86_64.tar.gz"
hash="$(nix store prefetch-file --json --hash-type sha256 "$url" | jq -r .hash)"
[ -n "$hash" ] || { echo "could not fetch $url" >&2; exit 1; }

sed -i \
    -e "s/version = \".*\";/version = \"$ver\";/" \
    -e "s|download/v[^/]*/crush_[^/]*_Linux_x86_64.tar.gz|download/$tag/crush_${ver}_Linux_x86_64.tar.gz|" \
    -e "s|hash = \".*\";|hash = \"$hash\";|" \
    -e "s|sourceRoot = \"crush_[^\"]*\";|sourceRoot = \"crush_${ver}_Linux_x86_64\";|" \
    "$file"

# One changelog line per release, replaced rather than stacked on a second run.
if [ -f "$changelog" ]; then
  line="- Crush moved from $current to $ver."
  awk -v line="$line" '
    function emit() { sub(/\n+$/, "", buf); print buf; print ""; print line; print ""; buf = "" }
    /^## Unreleased$/ { insec = 1; print; next }
    insec {
      if (/^## /) { emit(); insec = 0; print; next }
      if (/^- Crush moved from /) next
      buf = buf $0 "\n"; next
    }
    { print }
    END { if (insec) emit() }
  ' "$changelog" > "$changelog.new"
  mv "$changelog.new" "$changelog"
fi

echo "crush $ver"
echo "  $hash"
