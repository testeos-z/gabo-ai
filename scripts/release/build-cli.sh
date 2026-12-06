#!/usr/bin/env bash
# Builds the gabo CLI release (I0037 T6a, S12, S13, D7, D8): one archive per
# platform gabo_<version>_<os>_<arch>.tar.gz for linux and darwin on amd64 and
# arm64, each holding the binary gabo at its root; one checksums.txt in
# sha256sum form; and checksums.txt.minisig only when MINISIGN_SECRET_KEY is set.
# Windows is not built: the installer and selfupdate need no extra code for it.
#
# usage: scripts/release/build-cli.sh <x.y.z> <outdir>
# env:   MINISIGN_SECRET_KEY  path to the minisign secret key file (optional).
#                             The script never creates it; minisign reads it.
#        MINISIGN_PASSWORD    its password (optional, empty for an unencrypted key).
set -euo pipefail

die() {
  echo "build-cli.sh: $*" >&2
  exit 1
}

version="${1:-}"
outdir="${2:-}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "version must be x.y.z, got '$version'"
[[ -n "$outdir" ]] || die "usage: build-cli.sh <x.y.z> <outdir>"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
mkdir -p "$outdir"
outdir="$(cd "$outdir" && pwd)"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$@"
  else
    shasum -a 256 "$@"
  fi
}

names=()
for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${platform%/*}"
  arch="${platform#*/}"
  name="gabo_${version}_${os}_${arch}.tar.gz"
  bindir="$stage/${os}_${arch}"
  mkdir -p "$bindir"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go -C "$root/apps/cli" build -trimpath \
    -ldflags "-s -w -X main.buildVersion=$version" -o "$bindir/gabo" ./cmd/gabo
  tar -C "$bindir" -czf "$outdir/$name" gabo
  names+=("$name")
done

(cd "$outdir" && sha256_of "${names[@]}" > checksums.txt)

rm -f "$outdir/checksums.txt.minisig"
if [[ -n "${MINISIGN_SECRET_KEY:-}" ]]; then
  command -v minisign >/dev/null 2>&1 || die "MINISIGN_SECRET_KEY is set but minisign is not installed"
  [[ -f "$MINISIGN_SECRET_KEY" ]] || die "MINISIGN_SECRET_KEY is not a file"
  printf '%s\n' "${MINISIGN_PASSWORD:-}" | minisign -S -s "$MINISIGN_SECRET_KEY" \
    -m "$outdir/checksums.txt" -x "$outdir/checksums.txt.minisig" -t "gabo $version"
fi

echo "built gabo $version: ${names[*]}"
