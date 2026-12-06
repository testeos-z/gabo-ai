#!/bin/sh
# install.sh: install the gabo CLI from a signed release (I0037 T7, S14, S15).
#
#   curl -fsSL <raw url>/install.sh | sh
#   sh install.sh [--version <x.y.z>]
#
# It downloads checksums.txt and its minisign signature, verifies the signature
# against the key pinned below, downloads the archive for this platform, checks
# its SHA-256 against checksums.txt, checks that the binary reports the version,
# and only then installs it. Any failure exits non-zero and installs nothing.
#
# env: GABO_VERSION      release to install (x.y.z, or v-prefixed); default: the latest
#      GABO_INSTALL_DIR  install directory; default: $HOME/.local/bin
#      GABO_RELEASE_URL  release download base; default: the GitHub releases
# needs: curl, tar, minisign, and sha256sum or shasum -a 256
set -eu

# The minisign public key (the base64 line of minisign.pub) of the gabo release
# signing key (Ed25519, key id 98492F1F9C85DDA3), held by the owner. Empty, this script
# refuses to install anything.
PINNED_PUBKEY='RWSj3YWcHy9JmMLUk2+BIQFxB8DALdoqWSTmMROKDyFYhroXdl2pDbAw'

RELEASE_BASE_DEFAULT="https://github.com/testeos-z/gabo-ai/releases/download"
LATEST_URL="https://github.com/testeos-z/gabo-ai/releases/latest"
TAG_DIR="apps/cli/v"

die() {
  echo "install.sh: $*" >&2
  exit 1
}

version="${GABO_VERSION:-}"
while [ $# -gt 0 ]; do
  case "$1" in
    --version)
      [ $# -ge 2 ] || die "--version needs a value"
      version=$2
      shift 2
      ;;
    --version=*)
      version=${1#--version=}
      shift
      ;;
    -h | --help)
      echo "usage: sh install.sh [--version <x.y.z>]"
      exit 0
      ;;
    *) die "unknown argument: $1" ;;
  esac
done
version=${version#v}

uname_s=$(uname -s)
uname_m=$(uname -m)
unsupported="unsupported platform $uname_s/$uname_m: gabo ships for linux and darwin on amd64 and arm64"
case "$uname_s" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) die "$unsupported; nothing installed" ;;
esac
case "$uname_m" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) die "$unsupported; nothing installed" ;;
esac

[ -n "$PINNED_PUBKEY" ] || die "this install.sh pins no release signing key yet, so no release can be verified; nothing installed"
for tool in curl tar minisign; do
  command -v "$tool" >/dev/null 2>&1 || die "$tool is required: it verifies the release signature; nothing installed"
done
if command -v sha256sum >/dev/null 2>&1; then
  sha256_file() { sha256sum "$1" | awk '{print $1}'; }
elif command -v shasum >/dev/null 2>&1; then
  sha256_file() { shasum -a 256 "$1" | awk '{print $1}'; }
else
  die "sha256sum or shasum -a 256 is required; nothing installed"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

if [ -z "$version" ]; then
  final=$(curl -fsSIL -o /dev/null -w '%{url_effective}' "$LATEST_URL") ||
    die "cannot reach $LATEST_URL to find the latest release; pin one with --version"
  tag=${final##*/tag/}
  case "$tag" in
    apps%2Fcli%2Fv*) version=${tag#apps%2Fcli%2Fv} ;;
    apps/cli/v*) version=${tag#apps/cli/v} ;;
    *) die "the latest release is not a CLI release; pin one with --version" ;;
  esac
fi
printf '%s' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || die "version must be x.y.z, got '$version'"

base="${GABO_RELEASE_URL:-$RELEASE_BASE_DEFAULT}"
dir="$base/$TAG_DIR$version"
fetch() { curl -fsSL -o "$2" "$1" || die "download failed: $1"; }

fetch "$dir/checksums.txt" "$tmp/checksums.txt"
fetch "$dir/checksums.txt.minisig" "$tmp/checksums.txt.minisig"
minisign -V -P "$PINNED_PUBKEY" -m "$tmp/checksums.txt" -x "$tmp/checksums.txt.minisig" >/dev/null ||
  die "checksums.txt does not verify against the pinned release key (signature mismatch); nothing installed"

archive="gabo_${version}_${os}_${arch}.tar.gz"
expected=$(awk -v name="$archive" '{ f = $2; sub(/^\*/, "", f); if (f == name) { print $1; exit } }' "$tmp/checksums.txt")
[ -n "$expected" ] || die "checksums.txt has no entry for $archive; nothing installed"
fetch "$dir/$archive" "$tmp/$archive"
[ "$(sha256_file "$tmp/$archive")" = "$expected" ] || die "SHA-256 of $archive does not match checksums.txt; nothing installed"

mkdir "$tmp/extract"
tar -xzf "$tmp/$archive" -C "$tmp/extract" || die "cannot extract $archive; nothing installed"
[ -f "$tmp/extract/gabo" ] || die "$archive holds no gabo binary; nothing installed"
chmod 755 "$tmp/extract/gabo"
reported=$("$tmp/extract/gabo" version 2>&1) || die "the gabo in $archive does not run: $reported; nothing installed"
version_re=$(printf '%s' "$version" | sed 's/\./\\./g')
printf '%s' "$reported" | grep -Eq "(^|[^0-9.])v?${version_re}([^0-9.]|$)" || die "the gabo in $archive reports '$reported', not $version; nothing installed"

dest="${GABO_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dest" || die "cannot create $dest; nothing installed"
cp "$tmp/extract/gabo" "$dest/.gabo.$$.tmp" && mv -f "$dest/.gabo.$$.tmp" "$dest/gabo" ||
  die "cannot install into $dest; nothing installed"

echo "installed gabo $version to $dest/gabo"
case ":$PATH:" in
  *":$dest:"*) ;;
  *) echo "add $dest to your PATH to run gabo" ;;
esac
