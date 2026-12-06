package selfupdate

import (
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The release signing key of gabo (minisign Ed25519, key id 98492F1F9C85DDA3) is pinned
// in the binary and in install.sh, and both hold the same line.
func TestReleasePublicKeyIsPinned(t *testing.T) {
	k, err := parsePublicKey(ReleasePublicKey)
	if err != nil {
		t.Fatalf("ReleasePublicKey does not parse: %v", err)
	}
	var rev [8]byte
	for i := range rev {
		rev[i] = k.id[7-i]
	}
	if got := strings.ToUpper(hex.EncodeToString(rev[:])); got != "98492F1F9C85DDA3" {
		t.Errorf("key id = %s, want 98492F1F9C85DDA3", got)
	}
}

func TestInstallScriptPinsTheSameKey(t *testing.T) {
	b, err := os.ReadFile("../../../../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^PINNED_PUBKEY='([^']*)'`).FindSubmatch(b)
	if m == nil {
		t.Fatal("install.sh: no PINNED_PUBKEY line")
	}
	if string(m[1]) != ReleasePublicKey {
		t.Errorf("install.sh PINNED_PUBKEY = %q, want %q", m[1], ReleasePublicKey)
	}
}
