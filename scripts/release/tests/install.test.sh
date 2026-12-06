#!/bin/sh
# install.test.sh: offline tests of install.sh (I0037 T7, S14, S15).
# The release is a local directory in the T6a layout (archives, checksums.txt and
# checksums.txt.minisig under apps/cli/v<version>). A fake minisign and a fake
# uname sit first on PATH, so no release key is needed.
# usage: sh scripts/release/tests/install.test.sh
set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fails=0
pass() { echo "ok   $1"; }
fail() { echo "FAIL $1: $2"; fails=$((fails + 1)); }

sha() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

[ -f "$root/install.sh" ] || { fail "install.sh" "missing at $root/install.sh"; exit 1; }

# Fake tools first on PATH. uname reports FAKE_OS and FAKE_ARCH; minisign accepts
# only a signature file holding "fake-sig <sha256 of the signed file>" under FAKE_PUBKEY.
bin="$work/bin"
mkdir -p "$bin"
real_uname=$(command -v uname)
cat > "$bin/uname" <<EOF
#!/bin/sh
case "\$1" in
  -s) echo "\$FAKE_OS" ;;
  -m) echo "\$FAKE_ARCH" ;;
  *) "$real_uname" "\$@" ;;
esac
EOF
cat > "$bin/minisign" <<'EOF'
#!/bin/sh
# minisign -V -P <key> -m <message> -x <signature>
[ "$1" = -V ] || exit 2
key= msg= sig=
shift
while [ $# -gt 0 ]; do
  case "$1" in
    -P) key=$2 ;;
    -m) msg=$2 ;;
    -x) sig=$2 ;;
    *) exit 2 ;;
  esac
  shift 2
done
[ "$key" = "$FAKE_PUBKEY" ] || { echo "minisign: wrong public key" >&2; exit 1; }
want="fake-sig $(sha256sum "$msg" | cut -d' ' -f1)"
[ "$(head -n 1 "$sig" 2>/dev/null)" = "$want" ] || { echo "Signature verification failed" >&2; exit 1; }
exit 0
EOF
chmod 755 "$bin/uname" "$bin/minisign"

pinned="RWTESTONLYKEYNOTREAL0000000000000000000000000000000000="
inst="$work/install.sh"
sed "s|^PINNED_PUBKEY=.*|PINNED_PUBKEY='$pinned'|" "$root/install.sh" > "$inst"

# make_release <tag dir> <version> <os/arch>...: archives with a fake gabo that
# prints "gabo <version>", checksums.txt, and the fake signature.
make_release() {
  dir=$1; ver=$2; shift 2
  mkdir -p "$dir"
  names=""
  for p in "$@"; do
    os=${p%/*}; arch=${p#*/}
    stage="$work/stage-$ver-$os-$arch"
    mkdir -p "$stage"
    printf '#!/bin/sh\necho "gabo %s"\n' "$ver" > "$stage/gabo"
    chmod 755 "$stage/gabo"
    name="gabo_${ver}_${os}_${arch}.tar.gz"
    tar -C "$stage" -czf "$dir/$name" gabo
    names="$names $name"
  done
  (cd "$dir" && sha256sum $names > checksums.txt)
  printf 'fake-sig %s\n' "$(sha "$dir/checksums.txt")" > "$dir/checksums.txt.minisig"
}

# resign <tag dir>: refreshes the fake signature after checksums.txt changed.
resign() { printf 'fake-sig %s\n' "$(sha "$1/checksums.txt")" > "$1/checksums.txt.minisig"; }

# run <release base> <os> <arch> <install dir> [installer args...]
run() {
  base=$1; os=$2; arch=$3; dest=$4; shift 4
  FAKE_OS=$os FAKE_ARCH=$arch FAKE_PUBKEY=$pinned GABO_RELEASE_URL="file://$base" \
    GABO_INSTALL_DIR=$dest PATH="$bin:$PATH" HOME="$work/home" sh "$inst" "$@" 2>&1
}

nothing_in() { [ -z "$(ls -A "$1" 2>/dev/null)" ]; }

rel="$work/release"
make_release "$rel/apps/cli/v0.10.0" 0.10.0 linux/amd64 darwin/arm64

# S14: install for the platform, version pin by flag, gabo version reports it.
dest="$work/dest-ok"
out=$(run "$rel" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -eq 0 ] && [ -x "$dest/gabo" ] && [ "$("$dest/gabo" version)" = "gabo 0.10.0" ]; then
  pass "installs linux/amd64 and gabo version prints 0.10.0"
else
  fail "installs linux/amd64" "rc=$rc out=$out"
fi

# S14: version pin by environment variable.
dest="$work/dest-env"
out=$(GABO_VERSION=0.10.0 FAKE_OS=Linux FAKE_ARCH=x86_64 FAKE_PUBKEY=$pinned GABO_RELEASE_URL="file://$rel" \
  GABO_INSTALL_DIR=$dest PATH="$bin:$PATH" HOME="$work/home" sh "$inst" 2>&1); rc=$?
if [ $rc -eq 0 ] && [ -x "$dest/gabo" ]; then pass "GABO_VERSION pins the release"; else fail "GABO_VERSION pins" "rc=$rc out=$out"; fi

# S14: darwin/arm64 maps to its own archive name.
dest="$work/dest-darwin"
out=$(run "$rel" Darwin arm64 "$dest" --version 0.10.0); rc=$?
if [ $rc -eq 0 ] && [ -x "$dest/gabo" ]; then pass "darwin/arm64 installs"; else fail "darwin/arm64 installs" "rc=$rc out=$out"; fi

# S14: an archive that does not match its checksum installs nothing.
bad="$work/rel-corrupt"; cp -R "$rel" "$bad"
printf 'x' >> "$bad/apps/cli/v0.10.0/gabo_0.10.0_linux_amd64.tar.gz"
dest="$work/dest-corrupt"
out=$(run "$bad" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then
  case "$out" in *"does not match"*) pass "corrupted archive refused, nothing installed" ;; *) fail "corrupted archive" "message: $out" ;; esac
else
  fail "corrupted archive" "rc=$rc out=$out"
fi

# S14: a checksum changed under a valid signature: refused by the checksum.
bad="$work/rel-sum"; cp -R "$rel" "$bad"
sed 's/^[0-9a-f]\{64\}  gabo_0.10.0_linux_amd64/0000000000000000000000000000000000000000000000000000000000000000  gabo_0.10.0_linux_amd64/' \
  "$rel/apps/cli/v0.10.0/checksums.txt" > "$bad/apps/cli/v0.10.0/checksums.txt"
resign "$bad/apps/cli/v0.10.0"
dest="$work/dest-sum"
out=$(run "$bad" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then pass "checksum mismatch refused"; else fail "checksum mismatch" "rc=$rc out=$out"; fi

# S14: a checksums file that changed without a new signature is refused by the signature.
bad="$work/rel-sig"; cp -R "$rel" "$bad"
sed 's/^[0-9a-f]\{64\}  gabo_0.10.0_linux_amd64/0000000000000000000000000000000000000000000000000000000000000000  gabo_0.10.0_linux_amd64/' \
  "$rel/apps/cli/v0.10.0/checksums.txt" > "$bad/apps/cli/v0.10.0/checksums.txt"
dest="$work/dest-sig"
out=$(run "$bad" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then
  case "$out" in *ignature*) pass "signature mismatch refused" ;; *) fail "signature mismatch" "message: $out" ;; esac
else
  fail "signature mismatch" "rc=$rc out=$out"
fi

# S14: a binary that does not report the pinned version installs nothing.
wrong="$work/rel-wrong"; mkdir -p "$wrong/apps/cli/v0.10.0"
stage="$work/stage-wrong"; mkdir -p "$stage"
printf '#!/bin/sh\necho "gabo 0.6.0"\n' > "$stage/gabo"; chmod 755 "$stage/gabo"
tar -C "$stage" -czf "$wrong/apps/cli/v0.10.0/gabo_0.10.0_linux_amd64.tar.gz" gabo
(cd "$wrong/apps/cli/v0.10.0" && sha256sum gabo_0.10.0_linux_amd64.tar.gz > checksums.txt)
resign "$wrong/apps/cli/v0.10.0"
dest="$work/dest-wrong"
out=$(run "$wrong" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then pass "wrong reported version refused"; else fail "wrong reported version" "rc=$rc out=$out"; fi

# S14: a binary reporting a longer version that contains the pin is still refused.
wrong2="$work/rel-wrong2"; mkdir -p "$wrong2/apps/cli/v0.10.0"
stage="$work/stage-wrong2"; mkdir -p "$stage"
printf '#!/bin/sh\necho "gabo 10.10.0"\n' > "$stage/gabo"; chmod 755 "$stage/gabo"
tar -C "$stage" -czf "$wrong2/apps/cli/v0.10.0/gabo_0.10.0_linux_amd64.tar.gz" gabo
(cd "$wrong2/apps/cli/v0.10.0" && sha256sum gabo_0.10.0_linux_amd64.tar.gz > checksums.txt)
resign "$wrong2/apps/cli/v0.10.0"
dest="$work/dest-wrong2"
out=$(run "$wrong2" Linux x86_64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then pass "substring version refused"; else fail "substring version" "rc=$rc out=$out"; fi

# S14: unsupported platform is named and nothing installs.
dest="$work/dest-bsd"
out=$(run "$rel" FreeBSD amd64 "$dest" --version 0.10.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then
  case "$out" in *FreeBSD*) pass "unsupported platform named" ;; *) fail "unsupported platform" "message: $out" ;; esac
else
  fail "unsupported platform" "rc=$rc out=$out"
fi

# S14: a version with no release is refused and nothing installs.
dest="$work/dest-missing"
out=$(run "$rel" Linux x86_64 "$dest" --version 0.9.0); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then pass "missing release refused"; else fail "missing release" "rc=$rc out=$out"; fi

# S14: no pinned key means no install (the shipped script pins none yet).
dest="$work/dest-nokey"
out=$(FAKE_OS=Linux FAKE_ARCH=x86_64 GABO_RELEASE_URL="file://$rel" GABO_INSTALL_DIR=$dest PATH="$bin:$PATH" \
  HOME="$work/home" sh "$root/install.sh" --version 0.10.0 2>&1); rc=$?
if [ $rc -ne 0 ] && [ ! -e "$dest/gabo" ]; then pass "no pinned key refused"; else fail "no pinned key" "rc=$rc out=$out"; fi

if [ "$fails" -eq 0 ]; then echo "all install tests passed"; exit 0; fi
echo "$fails install test(s) failed"
exit 1
